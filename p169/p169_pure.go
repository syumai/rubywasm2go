package p169

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p159"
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
					h = Fn12727(m, x, z)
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
			C = Fn12721(m, B)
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
					k = Fn12727(m, H, J)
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
			N = Fn12721(m, L)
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
					o = Fn12727(m, T, V)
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
			Z = Fn12722(m, p)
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
func Fn50(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, v, w, x, y, z, A, k, B, C, D, E, F, G, H int32
	var l, I, J, d, e, K, n, o, L, N, O, P, Q, f, R, S int32
	var T, g, c, p, U, V, W, X, Y, Z, aa, q, ab, ac, r, ad int32
	var h, ae, s, af, ag, ah, ai, aj, ak, al, am, an, i, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, t, ay, az, aA, aB, aC int32
	_ = af
	j = 0
	u = m.G1
	if u == 2 {
		goto a
	}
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
	e = k
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = A
	goto b
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + t
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = e
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + t
	m.StepsLeft = b
	return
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
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	e = d
	goto f
g:
	o = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	g = 25372774
	c = e
	p = o
l:
	U = m.G1
	if U == 2 {
		goto m
	}
	q = o
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	h = p
p:
	ae = m.G1
	s = 0
	if base.B2i32(ae == s)|base.B2i32(q == s) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = R
	c = S
	p = T
	goto l
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	goto t
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto n
o:
	ac = m.G0
	r = ac - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ad
	goto p
q:
	m.StepsLeft = b - 1
	af = Fn12426(m, h, g, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto u
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn12513(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, d, w, x, y, e, f, g, z, A, B, C int32
	var D, E, F, G, n, o, H, I, J, K, L, h, N, O, P, i int32
	var c, j, Q, R, S, T, U, V, W, p, X, Y, q, Z, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, l, as, at, au int32
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	n = 0
d:
	if base.B2i32(z == 0)|base.B2i32(n == 0) != 0 {
		goto e
	}
f:
	al = m.G1
	if al == 0 {
		goto g
	}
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
	g = y
	goto b
h:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	n = G
	goto d
e:
	o = 0
	H = m.G1
	if H == 2 {
		goto i
	}
	i = e
	c = f
	j = o
j:
	Q = m.G1
	if Q == 2 {
		goto k
	}
	p = o
l:
	X = m.G1
	if X == 0 {
		goto m
	}
n:
	Y = m.G1
	q = 0
	if base.B2i32(Y == q)|base.B2i32(p == q) != 0 {
		goto o
	}
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
r:
	ak = m.G1
	if ak == 1 {
		goto h
	}
	goto f
i:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = N
	c = O
	j = P
	goto j
s:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
	goto r
k:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto n
o:
	m.StepsLeft = b - 1
	Fn123(m, i, c, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, d, v, w, x, e, f, g, y, z, A, B int32
	var C, D, E, F, n, G, H, I, J, K, h, L, N, O, i, c int32
	var j, P, Q, R, S, T, U, V, o, W, X, p, Y, Z, aa, ab int32
	var ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var l, ar, as, at int32
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	n = 0
d:
	if base.B2i32(y == 0)|base.B2i32(n == 0) != 0 {
		goto e
	}
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = v
	f = w
	g = x
	goto b
h:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	G = m.G1
	if G == 2 {
		goto i
	}
	i = e
	c = f
	j = 1
j:
	P = m.G1
	if P == 2 {
		goto k
	}
	o = 0
l:
	W = m.G1
	if W == 0 {
		goto m
	}
n:
	X = m.G1
	p = 0
	if base.B2i32(X == p)|base.B2i32(o == p) != 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 1 {
		goto h
	}
	goto f
i:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = L
	c = N
	j = O
	goto j
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	goto r
k:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto n
o:
	m.StepsLeft = b - 1
	Fn123(m, i, c, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 1
	m.StepsLeft = b - 1
	Fn222(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == i {
		goto g
	}
	goto a
	goto a
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 0
	m.StepsLeft = b - 1
	Fn222(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn259(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, f, x, y, g, z, A, B, C, D, E, F, h, G, H, I int32
	var J int64
	i = m.G1
	if i == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	x = m.G1
	if x|d == 0 {
		goto f
	}
	y = m.G1
	g = 0
	if base.B2i32(y == g)|base.B2i32(f == g) != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto c
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 8
	m.StepsLeft = b
	return
d:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	J = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn258(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	goto a
	goto a
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8963(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8967(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8971(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, j, k, B, C, c, l, n, D, o, E, f, p, q, F int32
	var g, r, s, G, h, t, u, v, H, I, w, b, J, K, L, N int32
	var x, O, P, Q, R, y, S, T, i, z, A int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	if e < 0 {
		j = -1
		if e == j {
			k = 1
		} else {
			k = j
		}
		b = k
	} else {
		if l1 == l0+1 {
			B = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[4])))
			b = 0 - B
		} else {
			C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
			c = int32(*(*int8)(unsafe.Add(a, uint32(C|e<<8)+uint32(_consts[3]))))
			if c < 0 {
				l = -1
				if c == l {
					n = 2
				} else {
					n = l
				}
				b = n
			} else {
				if l1 == l0+2 {
					D = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[4])))
					if c == 4 {
						o = -5
					} else {
						o = 1 - D
					}
					b = o
				} else {
					E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
					f = int32(*(*int8)(unsafe.Add(a, uint32(E|c<<8)+uint32(_consts[3]))))
					if f < 0 {
						p = -1
						if f == p {
							q = 3
						} else {
							q = p
						}
						b = q
					} else {
						if l1 == l0+3 {
							b = -4
						} else {
							F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
							g = int32(*(*int8)(unsafe.Add(a, uint32(F|f<<8)+uint32(_consts[3]))))
							if g < 0 {
								r = -1
								if g == r {
									s = 4
								} else {
									s = r
								}
								b = s
							} else {
								if l1 == l0+4 {
									b = -3
								} else {
									G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
									h = int32(*(*int8)(unsafe.Add(a, uint32(G|g<<8)+uint32(_consts[3]))))
									if h < 0 {
										t = -1
										if h == t {
											u = 5
										} else {
											u = t
										}
										b = u
									} else {
										v = l0 + 5
										if l1 == v {
											b = -2
										} else {
											H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
											I = int32(*(*uint8)(unsafe.Add(a, uint32(H|h<<8)+uint32(_consts[3]))))
											if I == 255 {
												w = 6
											} else {
												w = -1
											}
											b = w
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	switch b - 1 {
	case 0:
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return J
	case 1:
		K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return K&63 | L&31<<6
	case 2:
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		x = 63
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return N&x | (O&x<<6 | P&15<<12)
	default:
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if 254 <= uint32(i) {
			if i == 254 {
				z = -2
			} else {
				z = -1
			}
			A = z
		} else {
			A = i
		}
		return A
	case 5:
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		y = 63
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		return Q<<16&983040 | R&y<<10 | (S<<6&960 | T&y) + 65536
	}
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, f, s, t, u, v, w, x int32
	var y, g, z, A, d, B, h, i, C, D, E, F, G, H, I, J int32
	var K, j, L, N, O int32
	_ = C
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	f = l1
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	d = f
f:
	B = m.G1
	h = 0
	if base.B2i32(B == h)|base.B2i32(g == h) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	f = r
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	d = A
	goto f
g:
	i = 1
	m.StepsLeft = b - 1
	C = Fn6020(m, d, c, i)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == i {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8963(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8967(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8971(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn494(m, c, d, 25319198)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn520(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn494(m, c, d, 25166055)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn474(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn520(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn547(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var f, y, z, d, A, B, C, e, g, D, E, F, G, H, h, I int32
	var J, K, L, N int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	d = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + h
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + h
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn500(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	d = y
	goto f
g:
	if d <= -2 {
		goto i
	}
	C = base.I32_rem_u_s(d+1, int32(7))
	e = C
j:
	if e != 0 {
		goto k
	}
	g = 7
l:
	m.StepsLeft = b
	return g
i:
	B = base.I32_rem_u_s(-2-d, int32(7))
	e = 6 - B
	goto j
k:
	g = e
	goto l
}
func Fn548(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var e, w, x, d, y, z, A, B, C, D, E, F, f, G, H, I int32
	var J, K int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	e = 0
d:
	if base.B2i32(o == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	d = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + f
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn500(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	d = w
	goto f
g:
	if !(d <= -2) {
		A = base.I32_rem_u_s(d+1, int32(7))
		m.StepsLeft = b
		return A
	}
	z = base.I32_rem_u_s(-2-d, int32(7))
	m.StepsLeft = b
	return 6 - z
}
func Fn615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn642(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn632(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, e int32
	var A, f, B, C, d, D, E, g, F, h, G, i, j, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	A = m.G1
	f = 0
	if base.B2i32(A == f)|base.B2i32(e == f) != 0 {
		goto f
	}
	d = c
g:
	D = m.G1
	if base.B2i32(D == 0)|base.B2i32(e == 1) != 0 {
		goto h
	}
	h = d
i:
	G = m.G1
	if G == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
a:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	m.StepsLeft = b
	return 0
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto e
f:
	m.StepsLeft = b - 1
	B = Fn640(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		i = c
		j = 0
		goto a
	}
	d = B
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn6014(m, d)
	a = m.M
	b = m.StepsLeft
	g = 1
	F = m.G1
	if F == g {
		i = d
		j = g
		goto a
	}
	h = E
	goto i
j:
	m.StepsLeft = b
	return h
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, s, e, f, g, h, t, u int32
	var v, w, x, y, z, A, i, B, C, D, E, F, G, H, d, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l2
	h = l3
c:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(t == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 16
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = p
	f = q
	g = r
	h = s
	goto c
g:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 16
	m.StepsLeft = b
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	i = A
	goto e
f:
	m.StepsLeft = b - 1
	Fn651(m, e, f, g, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 42)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 61)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 60)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 76)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 62)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn750(m, c, d, 71)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aE, p, aF, q, aG, O, r, aH, B, e, P, Q, R, S, C, T int32
	var U, V, D, W, X, aI, j, k, Y, Z, s, c, aJ, t, aK, u int32
	var aL, aa, v, aM, E, f, ab, ac, ad, ae, F, af, ag, ah, G, ai int32
	var aj, aN, l, g, ak, al, H, h, I, n, am, J, an, ao, w, x int32
	var ap, aq, aO, ar, d, aP, y, aQ, z, aR, as, A, aS, K, i, at int32
	var au, av, aw, L, ax, ay, az, N, aA, aB, aT, o, aC, aD int32
	if l1&3 == 0 {
		e = l1
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aE == 0 {
		goto i
	}
	p = l1 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aF == 0 {
		j = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aG == 0 {
		j = q
		goto b
	}
	O = 3
	r = l1 + O
	if r&O == 0 {
		e = r
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aH == 0 {
		j = r
		goto b
	}
	B = l1 + 4
	if B&3 != 0 {
		j = B
		goto b
	}
	e = B
a:
	P = e - 5
	Q = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 4
	S = P + R
	C = Q + R
	T = *(*int32)(unsafe.Add(b, uint32(C)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = C
		goto j
	}
	V = S
	D = C
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = 1
	X = V + W
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aI != 0 {
		V = X
		D = D + W
		goto k
	}
	j = X
b:
	k = j - l1
l:
	if k == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if Y != Z {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = k
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l1
	m.StepsLeft = a
	return 1
i:
	k = 0
	goto l
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25166365
	*(*int32)(unsafe.Add(b, uint32(l0))) = 7
	m.StepsLeft = a
	return 0
n:
	s = Y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(s+4)))
	if c&3 == 0 {
		f = c
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aJ == 0 {
		goto q
	}
	t = c + 1
	if t&3 == 0 {
		f = t
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aK == 0 {
		l = t
		goto d
	}
	u = c + 2
	if u&3 == 0 {
		f = u
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aL == 0 {
		l = u
		goto d
	}
	aa = 3
	v = c + aa
	if v&aa == 0 {
		f = v
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aM == 0 {
		l = v
		goto d
	}
	E = c + 4
	if E&3 != 0 {
		l = E
		goto d
	}
	f = E
c:
	ab = f - 5
	ac = f - 4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 4
	ae = ab + ad
	F = ac + ad
	af = *(*int32)(unsafe.Add(b, uint32(F)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = F
		goto r
	}
	ah = ae
	G = F
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	aj = ah + ai
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aN != 0 {
		ah = aj
		G = G + ai
		goto s
	}
	l = aj
d:
	g = l - c
t:
	if uint32(k) <= uint32(g) {
		goto h
	}
	if g == 0 {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak == 0 {
		goto v
	}
	al = 1
	H = c + al
	h = l1
	I = g - al
	n = ak
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n != am {
		w = h
		x = n
		goto g
	}
	if am == 0 {
		w = h
		x = n
		goto g
	}
	if I == 0 {
		w = h
		x = n
		goto g
	}
	J = 1
	an = h + J
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ao != 0 {
		H = H + J
		h = an
		I = I - J
		n = ao
		goto w
	}
	w = an
	x = 0
g:
	ap = w
	aq = x
x:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	ar = aq - aO
y:
	if ar != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = d
	if d&3 == 0 {
		i = d
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aP == 0 {
		goto z
	}
	y = d + 1
	if y&3 == 0 {
		i = y
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aQ == 0 {
		o = y
		goto f
	}
	z = d + 2
	if z&3 == 0 {
		i = z
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aR == 0 {
		o = z
		goto f
	}
	as = 3
	A = d + as
	if A&as == 0 {
		i = A
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aS == 0 {
		o = A
		goto f
	}
	K = d + 4
	if K&3 != 0 {
		o = K
		goto f
	}
	i = K
e:
	at = i - 5
	au = i - 4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 4
	aw = at + av
	L = au + av
	ax = *(*int32)(unsafe.Add(b, uint32(L)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = L
		goto A
	}
	az = aw
	N = L
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	aB = az + aA
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aT != 0 {
		az = aB
		N = N + aA
		goto B
	}
	o = aB
f:
	aC = o - d
C:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = k - g
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l1 + g
	*(*int32)(unsafe.Add(b, uint32(l0)+200)) = aC
	m.StepsLeft = a
	return 1
h:
	aD = s + 8
	if aD != Z {
		s = aD
		goto p
	}
	goto o
q:
	g = 0
	goto t
u:
	ar = 0
	goto y
v:
	ap = l1
	aq = 0
	goto x
z:
	aC = 0
	goto C
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8963(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8967(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8971(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, o, p, c, h, i, q, d, j, k, l, r, s int32
	var n int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	if l1 == l0+1 {
		o = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[7])))
		return 0 - o
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(p|b<<8)+uint32(_consts[6]))))
	if c < 0 {
		h = -1
		if c == h {
			i = 2
		} else {
			i = h
		}
		return i
	}
	if l1 == l0+2 {
		return -3
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(q|c<<8)+uint32(_consts[6]))))
	if d < 0 {
		j = -1
		if d == j {
			k = 3
		} else {
			k = j
		}
		return k
	}
	l = l0 + 3
	if l1 == l {
		return -2
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r|d<<8)+uint32(_consts[6]))))
	if s == 255 {
		n = 4
	} else {
		n = -1
	}
	return n
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8963(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8968(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8972(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, f, g, h, q, c, i, j, r, d, k, l, n, s, t int32
	var o, e int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))))
	if b < 0 {
		goto b
	}
	h = -2
	if l0+1 == l1 {
		e = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(q|b<<8)+uint32(_consts[8]))))
	if c < 0 {
		goto c
	}
	if l1 == l0+2 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(r|c<<8)+uint32(_consts[8]))))
	if d < 0 {
		goto e
	}
	n = l0 + 3
	if n == l1 {
		e = h
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s|d<<8)+uint32(_consts[8]))))
	if t == 255 {
		goto f
	}
	o = -1
g:
	e = o
a:
	return e
b:
	f = -1
	if b == f {
		goto h
	}
	g = f
i:
	return g
h:
	g = 1
	goto i
c:
	i = -1
	if c == i {
		goto j
	}
	j = i
k:
	return j
j:
	j = 2
	goto k
d:
	return -3
e:
	k = -1
	if d == k {
		goto l
	}
	l = k
m:
	return l
l:
	l = 3
	goto m
f:
	o = 4
	goto g
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8968(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8972(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8963(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8967(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8971(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, d, q, r, s, t, u, v, w, e int32
	var x, y, z, c, A, f, B, C, g, D, E, F, G, H, I, h int32
	var J, K, L, N, O int32
	i = m.G1
	if i == 2 {
		goto a
	}
	d = l0
b:
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	x = m.G1
	if x == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	f = 0
	if base.B2i32(A == f)|base.B2i32(e == f) != 0 {
		goto g
	}
	g = c
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = p
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + h
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + h
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = z & 31
	goto f
g:
	m.StepsLeft = b - 1
	B = Fn1048(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto j
	}
	g = B
	goto h
i:
	m.StepsLeft = b
	return g
}
func Fn1357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = d
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn1336(m, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7990(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, x, Y, Z, i, o, aa, ab, ac, ad, ae, af int32
	var ag, ah, y, d, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, p int32
	var j, z, A, B, as, at, au, av, aw, ax, ay, q, az, k, C, aA int32
	var aB, D, E, aC, F, aD, c, l, r, f, G, H, aE, s, g, I int32
	var t, n, u, v, aF, J, aG, aH, w, aI, aJ, K, aK, L, N, aL int32
	var O, P, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, Q, aV, R, aW int32
	var aX, aY, aZ, a0, a1, a2, S, a3, a4, a5 int32
	T = m.G1
	if T == 2 {
		goto c
	}
	i = l0
	o = l1
d:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto e
	}
	y = 0
f:
	if base.B2i32(aa == 0)|base.B2i32(y == 0) != 0 {
		goto g
	}
	R = i
h:
	aW = m.G1
	if aW == 0 {
		goto i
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
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = Y
	o = Z
	goto d
j:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto f
g:
	d = 0
	ai = m.G1
	if ai == 2 {
		goto k
	}
	p = i
	j = o
	z = d
	A = d
	B = d
l:
	as = m.G1
	if as == 2 {
		goto m
	}
	q = d
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	c = j
	l = d
	r = z
	f = A
	G = B
	H = d
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	n = c
	u = f
	v = G
r:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(q == J) != 0 {
		goto s
	}
	w = n
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	L = v
v:
	N = L
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto j
	}
	R = Q
	goto h
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = an
	j = ao
	z = ar
	A = ap
	B = aq
	goto l
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = P
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	Q = 0
	goto a
m:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	q = ay
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	C = k + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aA&32 != 0 {
		goto y
	}
	D = C
z:
	E = k + 12
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	F = j + 4
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	c = aD
	l = D
	r = k
	f = aC
	G = E
	H = F
	goto p
y:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aB
	goto z
q:
	if c != 0 {
		goto A
	}
	s = f
	g = l
B:
	m.StepsLeft = b - 1
	I = Fn12690(m, g, 10, s)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto C
	}
	t = s
D:
	*(*int32)(unsafe.Add(a, uint32(H))) = c + t
	n = g - l
	u = t
	v = g
	goto r
A:
	if f <= c {
		N = 0
		goto w
	}
	s = f - c
	g = c + l
	goto B
C:
	t = I - g + 1
	goto D
s:
	m.StepsLeft = b - 1
	aG = Fn9621(m, r, n, u)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		O = n
		P = 0
		goto b
	}
	w = aG
	goto t
u:
	m.StepsLeft = b - 1
	aJ = Fn7781(m, p, w)
	a = m.M
	b = m.StepsLeft
	K = 1
	aK = m.G1
	if aK == K {
		O = w
		P = K
		goto b
	}
	L = aJ
	goto v
x:
	Q = N
	goto a
i:
	m.StepsLeft = b
	return R
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, p, c, k, d, l, e, n, f, h, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = 3
	j = g + l2<<(uint(i)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = j
	p = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = p + base.B2i32(uint32(j) < uint32(g)) + int32(uint32(l2)>>29)
	c = int32(uint32(g)>>(uint(i)%32)) & 63
	if uint32(c+l2) < 64 {
		f = 0
		h = c
	} else {
		k = l0 + 28
		d = 64 - c
		if d != 0 {
			base.MemoryCopy(m, k+c, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1469(m, l0, k)
		b = m.M
		a = m.StepsLeft
		l = 0
		if uint32(l2) <= uint32(c^127) {
			f = d
			h = l
		} else {
			e = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn1469(m, l0, l1+e)
				b = m.M
				a = m.StepsLeft
				n = e - -64
				if uint32(e+127) < uint32(l2) {
					e = n
					continue
				}
				break
				break
			}
			f = n
			h = l
		}
	}
	o = l2 - f
	if o != 0 {
		base.MemoryCopy(m, l0+h+28, l1+f, o)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, e, r, s, t, u, v, w int32
	var x, y, g, d, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	e = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	d = 1
	m.StepsLeft = b - 1
	z = Fn1621(m, c, e, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == d {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn1586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 1
	h = 0
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, e, h, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 0
	h = 1
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, e, e, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, h, e, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	h = 0
	e = 1
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, h, e, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 1
	h = 0
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, e, e, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, h, e, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	h = 1
	e = 0
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, h, e, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, e, r, s, t, u, v, w int32
	var x, y, g, d, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	e = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	d = 0
	m.StepsLeft = b - 1
	z = Fn1621(m, c, e, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 0
	h = 1
	m.StepsLeft = b - 1
	A = Fn1621(m, c, d, e, h, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1637(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, k, bb, aw, l, bc, bd, be, bf, bg int32
	var n, bh, bi, bj, bk, bl, g, ax, ay, az, aA, bm, bn, bo, bp, bq int32
	var br, bs, y, bt, bu, aB, bv, bw, bx, z, c, A, B, by, C, bz int32
	var aC, bA, U, bB, bC, aD, bD, V, bE, W, bF, bG, bH, X, aE, bI int32
	var bJ, bK, Y, Z, aa, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU int32
	var bV, p, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, h, aF, aG int32
	var aH, aI, b6, b7, b8, b9, ca, cb, cc, D, cd, ce, aJ, cf, cg, ch int32
	var E, d, F, G, ci, H, cj, aK, ck, ab, cl, cm, aL, cn, ac, co int32
	var ad, cp, cq, cr, ae, aM, cs, ct, cu, af, ag, ah, cv, cw, cx, cy int32
	var cz, cA, r, cB, cC, cD, aN, cE, cF, s, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN, cO, cP, i, aO, aP, aQ, aR, cQ, cR, cS, cT, cU, cV int32
	var cW, I, cX, cY, aS, cZ, c0, c1, J, e, K, L, c2, N, c3, aT int32
	var c4, ai, c5, c6, aU, c7, aj, c8, ak, c9, da, db, al, aV, dc, dd int32
	var de, am, an, ao, df, dg, dh, di, dj, dk, u, dl, dm, dn, do, dp int32
	var v, dq, dr, ds, dt, du, w, dv, dw, dx, dy, dz, j, aW, aX, aY int32
	var aZ, dA, dB, dC, dD, dE, dF, dG, O, dH, dI, a0, dJ, dK, dL, P int32
	var f, Q, R, dM, S, dN, a1, dO, ap, dP, dQ, a2, dR, aq, dS, ar int32
	var dT, dU, dV, as, a3, dW, dX, dY, at, au, av, dZ, d0, d1, d2, d3 int32
	var d4, x, d5, d6, d7, d8, T, d9, ea, eb, ec, ed int32
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = 0
k:
	bb = m.G1
	aw = 0
	if base.B2i32(bb == aw)|base.B2i32(k == aw) != 0 {
		goto l
	}
m:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = T
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto k
l:
	l = 0
	bc = m.G1
	if bc == 2 {
		goto t
	}
	g = 26319144
	ax = l
	ay = l
	az = l
	aA = l
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	y = l
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = ax
	c = ay
	A = az
	B = aA
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	C = z
A:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(y == aC) != 0 {
		goto B
	}
C:
	U = C
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	V = U
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	X = g
	aE = V
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(y == 2) != 0 {
		goto I
	}
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
f:
	bU = m.G1
	if bU == 1 {
		T = 0
		goto a
	}
	goto m
t:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = bh
	ax = bl
	ay = bi
	az = bj
	aA = bk
	goto u
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aa
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto f
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	y = bs
	goto w
x:
	bu = m.G0
	aB = bu - 16
	m.G0 = aB
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bx
	c = aB
	A = bv
	B = bw
	goto y
z:
	if z != 0 {
		U = z
		goto D
	}
	C = c + 12
	goto A
B:
	m.StepsLeft = b - 1
	Fn11467(m, C)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = g
		Z = C
		aa = 0
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	bC = Fn10480(m, B, A)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		Y = g
		Z = U
		aa = aD
		goto b
	}
	V = bC
	goto F
G:
	W = V + 12
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
		bH = *(*int32)(unsafe.Add(a, _consts[10]))
		X = bH
		aE = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == 0 {
		goto L
	}
M:
	m.G0 = c + 16
	goto f
L:
	m.StepsLeft = b - 1
	Fn11471(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto M
I:
	m.StepsLeft = b - 1
	Fn5066(m, X, 25289849, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Y = X
		Z = aE
		aa = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto N
	}
	h = 26319236
	aF = p
	aG = p
	aH = p
	aI = p
O:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	D = p
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	E = aF
	d = aG
	F = aH
	G = aI
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	H = E
U:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(D == aK) != 0 {
		goto V
	}
W:
	ab = H
X:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	ac = ab
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = h
	aM = ac
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(D == 2) != 0 {
		goto ac
	}
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
g:
	aN = 1
	cE = m.G1
	if cE == aN {
		T = aN
		goto a
	}
	goto o
N:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = b1
	aF = b5
	aG = b2
	aH = b3
	aI = b4
	goto O
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	goto g
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto Q
R:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ch
	d = aJ
	F = cf
	G = cg
	goto S
T:
	if E != 0 {
		ab = E
		goto X
	}
	H = d + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn11467(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		af = h
		ag = H
		ah = 0
		goto c
	}
	goto W
Y:
	m.StepsLeft = b - 1
	cm = Fn10480(m, G, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cn = m.G1
	if cn == aL {
		af = h
		ag = ab
		ah = aL
		goto c
	}
	ac = cm
	goto Z
aa:
	ad = ac + 12
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cp != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = G
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
		cr = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = cr
		aM = ad
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if cq == 0 {
		goto af
	}
ag:
	m.G0 = d + 16
	goto g
af:
	m.StepsLeft = b - 1
	Fn11471(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn5066(m, ae, 25289849, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = ae
		ag = aM
		ah = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto ah
	}
	i = 26319328
	aO = s
	aP = s
	aQ = s
	aR = s
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	I = s
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	J = aO
	e = aP
	K = aQ
	L = aR
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	N = J
ao:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(I == aT) != 0 {
		goto ap
	}
aq:
	ai = N
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	aj = ai
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	al = i
	aV = aj
av:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
h:
	do = m.G1
	if do == 1 {
		T = 2
		goto a
	}
	goto q
ah:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cL
	aO = cP
	aP = cM
	aQ = cN
	aR = cO
	goto ai
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	I = cW
	goto ak
al:
	cY = m.G0
	aS = cY - 16
	m.G0 = aS
	cZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = c1
	e = aS
	K = cZ
	L = c0
	goto am
an:
	if J != 0 {
		ai = J
		goto ar
	}
	N = e + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11467(m, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		am = i
		an = N
		ao = 0
		goto d
	}
	goto aq
as:
	m.StepsLeft = b - 1
	c6 = Fn10480(m, L, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		am = i
		an = ai
		ao = aU
		goto d
	}
	aj = c6
	goto at
au:
	ak = aj + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = L
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		al = db
		aV = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da == 0 {
		goto az
	}
aA:
	m.G0 = e + 16
	goto h
az:
	m.StepsLeft = b - 1
	Fn11471(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5066(m, al, 25289849, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		am = al
		an = aV
		ao = 2
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = 0
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	j = 26319420
	aW = v
	aX = v
	aY = v
	aZ = v
aC:
	dA = m.G1
	if dA == 2 {
		goto aD
	}
	O = v
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	P = aW
	f = aX
	Q = aY
	R = aZ
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	S = P
aI:
	dN = m.G1
	a1 = 0
	if base.B2i32(dN == a1)|base.B2i32(O == a1) != 0 {
		goto aJ
	}
aK:
	ap = S
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(O == 1) != 0 {
		goto aM
	}
	aq = ap
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	as = j
	a3 = aq
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(O == 2) != 0 {
		goto aQ
	}
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
i:
	d8 = m.G1
	if d8 == 1 {
		T = 3
		goto a
	}
	goto s
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = dv
	aW = dz
	aX = dw
	aY = dx
	aZ = dy
	goto aC
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = av
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aD:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	O = dG
	goto aE
aF:
	dI = m.G0
	a0 = dI - 16
	m.G0 = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dL
	f = a0
	Q = dJ
	R = dK
	goto aG
aH:
	if P != 0 {
		ap = P
		goto aL
	}
	S = f + 12
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11467(m, S)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		at = j
		au = S
		av = 0
		goto e
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	dQ = Fn10480(m, R, Q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dR = m.G1
	if dR == a2 {
		at = j
		au = ap
		av = a2
		goto e
	}
	aq = dQ
	goto aN
aO:
	ar = aq + 12
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dT != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = R
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
		dV = *(*int32)(unsafe.Add(a, _consts[10]))
		as = dV
		a3 = ar
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	if dU == 0 {
		goto aT
	}
aU:
	m.G0 = f + 16
	goto i
aT:
	m.StepsLeft = b - 1
	Fn11471(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, as, 25289849, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		at = as
		au = a3
		av = 2
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1638(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, k, bb, aw, l, bc, bd, be, bf, bg int32
	var n, bh, bi, bj, bk, bl, g, ax, ay, az, aA, bm, bn, bo, bp, bq int32
	var br, bs, y, bt, bu, aB, bv, bw, bx, z, c, A, B, by, C, bz int32
	var aC, bA, U, bB, bC, aD, bD, V, bE, W, bF, bG, bH, X, aE, bI int32
	var bJ, bK, Y, Z, aa, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU int32
	var bV, p, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, h, aF, aG int32
	var aH, aI, b6, b7, b8, b9, ca, cb, cc, D, cd, ce, aJ, cf, cg, ch int32
	var E, d, F, G, ci, H, cj, aK, ck, ab, cl, cm, aL, cn, ac, co int32
	var ad, cp, cq, cr, ae, aM, cs, ct, cu, af, ag, ah, cv, cw, cx, cy int32
	var cz, cA, r, cB, cC, cD, aN, cE, cF, s, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN, cO, cP, i, aO, aP, aQ, aR, cQ, cR, cS, cT, cU, cV int32
	var cW, I, cX, cY, aS, cZ, c0, c1, J, e, K, L, c2, N, c3, aT int32
	var c4, ai, c5, c6, aU, c7, aj, c8, ak, c9, da, db, al, aV, dc, dd int32
	var de, am, an, ao, df, dg, dh, di, dj, dk, u, dl, dm, dn, do, dp int32
	var v, dq, dr, ds, dt, du, w, dv, dw, dx, dy, dz, j, aW, aX, aY int32
	var aZ, dA, dB, dC, dD, dE, dF, dG, O, dH, dI, a0, dJ, dK, dL, P int32
	var f, Q, R, dM, S, dN, a1, dO, ap, dP, dQ, a2, dR, aq, dS, ar int32
	var dT, dU, dV, as, a3, dW, dX, dY, at, au, av, dZ, d0, d1, d2, d3 int32
	var d4, x, d5, d6, d7, d8, T, d9, ea, eb, ec, ed int32
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = 0
k:
	bb = m.G1
	aw = 0
	if base.B2i32(bb == aw)|base.B2i32(k == aw) != 0 {
		goto l
	}
m:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = T
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto k
l:
	l = 0
	bc = m.G1
	if bc == 2 {
		goto t
	}
	g = 26496456
	ax = l
	ay = l
	az = l
	aA = l
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	y = l
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = ax
	c = ay
	A = az
	B = aA
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	C = z
A:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(y == aC) != 0 {
		goto B
	}
C:
	U = C
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	V = U
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	X = g
	aE = V
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(y == 2) != 0 {
		goto I
	}
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
f:
	bU = m.G1
	if bU == 1 {
		T = 0
		goto a
	}
	goto m
t:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = bh
	ax = bl
	ay = bi
	az = bj
	aA = bk
	goto u
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aa
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto f
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	y = bs
	goto w
x:
	bu = m.G0
	aB = bu - 16
	m.G0 = aB
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bx
	c = aB
	A = bv
	B = bw
	goto y
z:
	if z != 0 {
		U = z
		goto D
	}
	C = c + 12
	goto A
B:
	m.StepsLeft = b - 1
	Fn11467(m, C)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = g
		Z = C
		aa = 0
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	bC = Fn10480(m, B, A)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		Y = g
		Z = U
		aa = aD
		goto b
	}
	V = bC
	goto F
G:
	W = V + 12
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
		bH = *(*int32)(unsafe.Add(a, _consts[10]))
		X = bH
		aE = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == 0 {
		goto L
	}
M:
	m.G0 = c + 16
	goto f
L:
	m.StepsLeft = b - 1
	Fn11471(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto M
I:
	m.StepsLeft = b - 1
	Fn5066(m, X, 25289849, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Y = X
		Z = aE
		aa = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto N
	}
	h = 26496548
	aF = p
	aG = p
	aH = p
	aI = p
O:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	D = p
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	E = aF
	d = aG
	F = aH
	G = aI
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	H = E
U:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(D == aK) != 0 {
		goto V
	}
W:
	ab = H
X:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	ac = ab
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = h
	aM = ac
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(D == 2) != 0 {
		goto ac
	}
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
g:
	aN = 1
	cE = m.G1
	if cE == aN {
		T = aN
		goto a
	}
	goto o
N:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = b1
	aF = b5
	aG = b2
	aH = b3
	aI = b4
	goto O
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	goto g
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto Q
R:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ch
	d = aJ
	F = cf
	G = cg
	goto S
T:
	if E != 0 {
		ab = E
		goto X
	}
	H = d + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn11467(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		af = h
		ag = H
		ah = 0
		goto c
	}
	goto W
Y:
	m.StepsLeft = b - 1
	cm = Fn10480(m, G, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cn = m.G1
	if cn == aL {
		af = h
		ag = ab
		ah = aL
		goto c
	}
	ac = cm
	goto Z
aa:
	ad = ac + 12
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cp != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = G
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
		cr = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = cr
		aM = ad
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if cq == 0 {
		goto af
	}
ag:
	m.G0 = d + 16
	goto g
af:
	m.StepsLeft = b - 1
	Fn11471(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn5066(m, ae, 25289849, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = ae
		ag = aM
		ah = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto ah
	}
	i = 26496640
	aO = s
	aP = s
	aQ = s
	aR = s
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	I = s
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	J = aO
	e = aP
	K = aQ
	L = aR
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	N = J
ao:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(I == aT) != 0 {
		goto ap
	}
aq:
	ai = N
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	aj = ai
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	al = i
	aV = aj
av:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
h:
	do = m.G1
	if do == 1 {
		T = 2
		goto a
	}
	goto q
ah:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cL
	aO = cP
	aP = cM
	aQ = cN
	aR = cO
	goto ai
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	I = cW
	goto ak
al:
	cY = m.G0
	aS = cY - 16
	m.G0 = aS
	cZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = c1
	e = aS
	K = cZ
	L = c0
	goto am
an:
	if J != 0 {
		ai = J
		goto ar
	}
	N = e + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11467(m, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		am = i
		an = N
		ao = 0
		goto d
	}
	goto aq
as:
	m.StepsLeft = b - 1
	c6 = Fn10480(m, L, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		am = i
		an = ai
		ao = aU
		goto d
	}
	aj = c6
	goto at
au:
	ak = aj + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = L
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		al = db
		aV = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da == 0 {
		goto az
	}
aA:
	m.G0 = e + 16
	goto h
az:
	m.StepsLeft = b - 1
	Fn11471(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5066(m, al, 25289849, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		am = al
		an = aV
		ao = 2
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = 0
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	j = 26496732
	aW = v
	aX = v
	aY = v
	aZ = v
aC:
	dA = m.G1
	if dA == 2 {
		goto aD
	}
	O = v
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	P = aW
	f = aX
	Q = aY
	R = aZ
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	S = P
aI:
	dN = m.G1
	a1 = 0
	if base.B2i32(dN == a1)|base.B2i32(O == a1) != 0 {
		goto aJ
	}
aK:
	ap = S
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(O == 1) != 0 {
		goto aM
	}
	aq = ap
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	as = j
	a3 = aq
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(O == 2) != 0 {
		goto aQ
	}
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
i:
	d8 = m.G1
	if d8 == 1 {
		T = 3
		goto a
	}
	goto s
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = dv
	aW = dz
	aX = dw
	aY = dx
	aZ = dy
	goto aC
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = av
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aD:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	O = dG
	goto aE
aF:
	dI = m.G0
	a0 = dI - 16
	m.G0 = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dL
	f = a0
	Q = dJ
	R = dK
	goto aG
aH:
	if P != 0 {
		ap = P
		goto aL
	}
	S = f + 12
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11467(m, S)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		at = j
		au = S
		av = 0
		goto e
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	dQ = Fn10480(m, R, Q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dR = m.G1
	if dR == a2 {
		at = j
		au = ap
		av = a2
		goto e
	}
	aq = dQ
	goto aN
aO:
	ar = aq + 12
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dT != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = R
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
		dV = *(*int32)(unsafe.Add(a, _consts[10]))
		as = dV
		a3 = ar
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	if dU == 0 {
		goto aT
	}
aU:
	m.G0 = f + 16
	goto i
aT:
	m.StepsLeft = b - 1
	Fn11471(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, as, 25289849, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		at = as
		au = a3
		av = 2
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, c, t, u, d, e, f, b, g, h, v, i, j, k, w, l int32
	var n, o, p, q, r int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = 63
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = s&c | (t&c<<6 | u&15<<12)
	e = int32(uint32(l3) >> 8)
	if l3&33554432 != 0 {
		f = d + e - 181650
		b = 10
		g = base.I32_div_u_s(f, b)
		h = 48
		v = f - g*b | h
		*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(v)
		i = g + 50
		j = 126
		k = base.I32_div_u_s(i, j)
		w = i - k*j - 127
		*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(w)
		l = k + 1
		n = base.I32_div_u_s(l, b)
		p = l - n*b | h
		q = n + 129
		r = 4
	} else {
		o = d + e - 24055
		p = o
		q = int32(uint32(o) >> 8)
		r = 2
	}
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(p)
	return r
}
func Fn1666(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, k, bb, aw, l, bc, bd, be, bf, bg int32
	var n, bh, bi, bj, bk, bl, g, ax, ay, az, aA, bm, bn, bo, bp, bq int32
	var br, bs, y, bt, bu, aB, bv, bw, bx, z, c, A, B, by, C, bz int32
	var aC, bA, U, bB, bC, aD, bD, V, bE, W, bF, bG, bH, X, aE, bI int32
	var bJ, bK, Y, Z, aa, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU int32
	var bV, p, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, h, aF, aG int32
	var aH, aI, b6, b7, b8, b9, ca, cb, cc, D, cd, ce, aJ, cf, cg, ch int32
	var E, d, F, G, ci, H, cj, aK, ck, ab, cl, cm, aL, cn, ac, co int32
	var ad, cp, cq, cr, ae, aM, cs, ct, cu, af, ag, ah, cv, cw, cx, cy int32
	var cz, cA, r, cB, cC, cD, aN, cE, cF, s, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN, cO, cP, i, aO, aP, aQ, aR, cQ, cR, cS, cT, cU, cV int32
	var cW, I, cX, cY, aS, cZ, c0, c1, J, e, K, L, c2, N, c3, aT int32
	var c4, ai, c5, c6, aU, c7, aj, c8, ak, c9, da, db, al, aV, dc, dd int32
	var de, am, an, ao, df, dg, dh, di, dj, dk, u, dl, dm, dn, do, dp int32
	var v, dq, dr, ds, dt, du, w, dv, dw, dx, dy, dz, j, aW, aX, aY int32
	var aZ, dA, dB, dC, dD, dE, dF, dG, O, dH, dI, a0, dJ, dK, dL, P int32
	var f, Q, R, dM, S, dN, a1, dO, ap, dP, dQ, a2, dR, aq, dS, ar int32
	var dT, dU, dV, as, a3, dW, dX, dY, at, au, av, dZ, d0, d1, d2, d3 int32
	var d4, x, d5, d6, d7, d8, T, d9, ea, eb, ec, ed int32
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = 0
k:
	bb = m.G1
	aw = 0
	if base.B2i32(bb == aw)|base.B2i32(k == aw) != 0 {
		goto l
	}
m:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = T
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto k
l:
	l = 0
	bc = m.G1
	if bc == 2 {
		goto t
	}
	g = 27213424
	ax = l
	ay = l
	az = l
	aA = l
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	y = l
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = ax
	c = ay
	A = az
	B = aA
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	C = z
A:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(y == aC) != 0 {
		goto B
	}
C:
	U = C
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	V = U
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	X = g
	aE = V
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(y == 2) != 0 {
		goto I
	}
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
f:
	bU = m.G1
	if bU == 1 {
		T = 0
		goto a
	}
	goto m
t:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = bh
	ax = bl
	ay = bi
	az = bj
	aA = bk
	goto u
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aa
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto f
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	y = bs
	goto w
x:
	bu = m.G0
	aB = bu - 16
	m.G0 = aB
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bx
	c = aB
	A = bv
	B = bw
	goto y
z:
	if z != 0 {
		U = z
		goto D
	}
	C = c + 12
	goto A
B:
	m.StepsLeft = b - 1
	Fn11467(m, C)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = g
		Z = C
		aa = 0
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	bC = Fn10480(m, B, A)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		Y = g
		Z = U
		aa = aD
		goto b
	}
	V = bC
	goto F
G:
	W = V + 12
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
		bH = *(*int32)(unsafe.Add(a, _consts[10]))
		X = bH
		aE = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == 0 {
		goto L
	}
M:
	m.G0 = c + 16
	goto f
L:
	m.StepsLeft = b - 1
	Fn11471(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto M
I:
	m.StepsLeft = b - 1
	Fn5066(m, X, 25289849, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Y = X
		Z = aE
		aa = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto N
	}
	h = 27213516
	aF = p
	aG = p
	aH = p
	aI = p
O:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	D = p
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	E = aF
	d = aG
	F = aH
	G = aI
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	H = E
U:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(D == aK) != 0 {
		goto V
	}
W:
	ab = H
X:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	ac = ab
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = h
	aM = ac
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(D == 2) != 0 {
		goto ac
	}
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
g:
	aN = 1
	cE = m.G1
	if cE == aN {
		T = aN
		goto a
	}
	goto o
N:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = b1
	aF = b5
	aG = b2
	aH = b3
	aI = b4
	goto O
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	goto g
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto Q
R:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ch
	d = aJ
	F = cf
	G = cg
	goto S
T:
	if E != 0 {
		ab = E
		goto X
	}
	H = d + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn11467(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		af = h
		ag = H
		ah = 0
		goto c
	}
	goto W
Y:
	m.StepsLeft = b - 1
	cm = Fn10480(m, G, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cn = m.G1
	if cn == aL {
		af = h
		ag = ab
		ah = aL
		goto c
	}
	ac = cm
	goto Z
aa:
	ad = ac + 12
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cp != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = G
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
		cr = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = cr
		aM = ad
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if cq == 0 {
		goto af
	}
ag:
	m.G0 = d + 16
	goto g
af:
	m.StepsLeft = b - 1
	Fn11471(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn5066(m, ae, 25289849, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = ae
		ag = aM
		ah = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto ah
	}
	i = 27213608
	aO = s
	aP = s
	aQ = s
	aR = s
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	I = s
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	J = aO
	e = aP
	K = aQ
	L = aR
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	N = J
ao:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(I == aT) != 0 {
		goto ap
	}
aq:
	ai = N
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	aj = ai
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	al = i
	aV = aj
av:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
h:
	do = m.G1
	if do == 1 {
		T = 2
		goto a
	}
	goto q
ah:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cL
	aO = cP
	aP = cM
	aQ = cN
	aR = cO
	goto ai
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	I = cW
	goto ak
al:
	cY = m.G0
	aS = cY - 16
	m.G0 = aS
	cZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = c1
	e = aS
	K = cZ
	L = c0
	goto am
an:
	if J != 0 {
		ai = J
		goto ar
	}
	N = e + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11467(m, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		am = i
		an = N
		ao = 0
		goto d
	}
	goto aq
as:
	m.StepsLeft = b - 1
	c6 = Fn10480(m, L, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		am = i
		an = ai
		ao = aU
		goto d
	}
	aj = c6
	goto at
au:
	ak = aj + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = L
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		al = db
		aV = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da == 0 {
		goto az
	}
aA:
	m.G0 = e + 16
	goto h
az:
	m.StepsLeft = b - 1
	Fn11471(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5066(m, al, 25289849, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		am = al
		an = aV
		ao = 2
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = 0
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	j = 27213700
	aW = v
	aX = v
	aY = v
	aZ = v
aC:
	dA = m.G1
	if dA == 2 {
		goto aD
	}
	O = v
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	P = aW
	f = aX
	Q = aY
	R = aZ
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	S = P
aI:
	dN = m.G1
	a1 = 0
	if base.B2i32(dN == a1)|base.B2i32(O == a1) != 0 {
		goto aJ
	}
aK:
	ap = S
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(O == 1) != 0 {
		goto aM
	}
	aq = ap
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	as = j
	a3 = aq
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(O == 2) != 0 {
		goto aQ
	}
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
i:
	d8 = m.G1
	if d8 == 1 {
		T = 3
		goto a
	}
	goto s
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = dv
	aW = dz
	aX = dw
	aY = dx
	aZ = dy
	goto aC
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = av
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aD:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	O = dG
	goto aE
aF:
	dI = m.G0
	a0 = dI - 16
	m.G0 = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dL
	f = a0
	Q = dJ
	R = dK
	goto aG
aH:
	if P != 0 {
		ap = P
		goto aL
	}
	S = f + 12
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11467(m, S)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		at = j
		au = S
		av = 0
		goto e
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	dQ = Fn10480(m, R, Q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dR = m.G1
	if dR == a2 {
		at = j
		au = ap
		av = a2
		goto e
	}
	aq = dQ
	goto aN
aO:
	ar = aq + 12
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dT != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = R
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
		dV = *(*int32)(unsafe.Add(a, _consts[10]))
		as = dV
		a3 = ar
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	if dU == 0 {
		goto aT
	}
aU:
	m.G0 = f + 16
	goto i
aT:
	m.StepsLeft = b - 1
	Fn11471(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, as, 25289849, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		at = as
		au = a3
		av = 2
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1667(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, k, bb, aw, l, bc, bd, be, bf, bg int32
	var n, bh, bi, bj, bk, bl, g, ax, ay, az, aA, bm, bn, bo, bp, bq int32
	var br, bs, y, bt, bu, aB, bv, bw, bx, z, c, A, B, by, C, bz int32
	var aC, bA, U, bB, bC, aD, bD, V, bE, W, bF, bG, bH, X, aE, bI int32
	var bJ, bK, Y, Z, aa, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU int32
	var bV, p, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, h, aF, aG int32
	var aH, aI, b6, b7, b8, b9, ca, cb, cc, D, cd, ce, aJ, cf, cg, ch int32
	var E, d, F, G, ci, H, cj, aK, ck, ab, cl, cm, aL, cn, ac, co int32
	var ad, cp, cq, cr, ae, aM, cs, ct, cu, af, ag, ah, cv, cw, cx, cy int32
	var cz, cA, r, cB, cC, cD, aN, cE, cF, s, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN, cO, cP, i, aO, aP, aQ, aR, cQ, cR, cS, cT, cU, cV int32
	var cW, I, cX, cY, aS, cZ, c0, c1, J, e, K, L, c2, N, c3, aT int32
	var c4, ai, c5, c6, aU, c7, aj, c8, ak, c9, da, db, al, aV, dc, dd int32
	var de, am, an, ao, df, dg, dh, di, dj, dk, u, dl, dm, dn, do, dp int32
	var v, dq, dr, ds, dt, du, w, dv, dw, dx, dy, dz, j, aW, aX, aY int32
	var aZ, dA, dB, dC, dD, dE, dF, dG, O, dH, dI, a0, dJ, dK, dL, P int32
	var f, Q, R, dM, S, dN, a1, dO, ap, dP, dQ, a2, dR, aq, dS, ar int32
	var dT, dU, dV, as, a3, dW, dX, dY, at, au, av, dZ, d0, d1, d2, d3 int32
	var d4, x, d5, d6, d7, d8, T, d9, ea, eb, ec, ed int32
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = 0
k:
	bb = m.G1
	aw = 0
	if base.B2i32(bb == aw)|base.B2i32(k == aw) != 0 {
		goto l
	}
m:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = T
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto k
l:
	l = 0
	bc = m.G1
	if bc == 2 {
		goto t
	}
	g = 27357708
	ax = l
	ay = l
	az = l
	aA = l
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	y = l
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = ax
	c = ay
	A = az
	B = aA
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	C = z
A:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(y == aC) != 0 {
		goto B
	}
C:
	U = C
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	V = U
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	X = g
	aE = V
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(y == 2) != 0 {
		goto I
	}
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
f:
	bU = m.G1
	if bU == 1 {
		T = 0
		goto a
	}
	goto m
t:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = bh
	ax = bl
	ay = bi
	az = bj
	aA = bk
	goto u
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aa
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto f
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	y = bs
	goto w
x:
	bu = m.G0
	aB = bu - 16
	m.G0 = aB
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bx
	c = aB
	A = bv
	B = bw
	goto y
z:
	if z != 0 {
		U = z
		goto D
	}
	C = c + 12
	goto A
B:
	m.StepsLeft = b - 1
	Fn11467(m, C)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = g
		Z = C
		aa = 0
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	bC = Fn10480(m, B, A)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		Y = g
		Z = U
		aa = aD
		goto b
	}
	V = bC
	goto F
G:
	W = V + 12
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
		bH = *(*int32)(unsafe.Add(a, _consts[10]))
		X = bH
		aE = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == 0 {
		goto L
	}
M:
	m.G0 = c + 16
	goto f
L:
	m.StepsLeft = b - 1
	Fn11471(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto M
I:
	m.StepsLeft = b - 1
	Fn5066(m, X, 25289849, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Y = X
		Z = aE
		aa = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto N
	}
	h = 27357800
	aF = p
	aG = p
	aH = p
	aI = p
O:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	D = p
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	E = aF
	d = aG
	F = aH
	G = aI
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	H = E
U:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(D == aK) != 0 {
		goto V
	}
W:
	ab = H
X:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	ac = ab
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = h
	aM = ac
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(D == 2) != 0 {
		goto ac
	}
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
g:
	aN = 1
	cE = m.G1
	if cE == aN {
		T = aN
		goto a
	}
	goto o
N:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = b1
	aF = b5
	aG = b2
	aH = b3
	aI = b4
	goto O
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	goto g
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto Q
R:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ch
	d = aJ
	F = cf
	G = cg
	goto S
T:
	if E != 0 {
		ab = E
		goto X
	}
	H = d + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn11467(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		af = h
		ag = H
		ah = 0
		goto c
	}
	goto W
Y:
	m.StepsLeft = b - 1
	cm = Fn10480(m, G, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cn = m.G1
	if cn == aL {
		af = h
		ag = ab
		ah = aL
		goto c
	}
	ac = cm
	goto Z
aa:
	ad = ac + 12
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cp != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = G
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
		cr = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = cr
		aM = ad
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if cq == 0 {
		goto af
	}
ag:
	m.G0 = d + 16
	goto g
af:
	m.StepsLeft = b - 1
	Fn11471(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn5066(m, ae, 25289849, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = ae
		ag = aM
		ah = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto ah
	}
	i = 27357892
	aO = s
	aP = s
	aQ = s
	aR = s
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	I = s
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	J = aO
	e = aP
	K = aQ
	L = aR
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	N = J
ao:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(I == aT) != 0 {
		goto ap
	}
aq:
	ai = N
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	aj = ai
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	al = i
	aV = aj
av:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
h:
	do = m.G1
	if do == 1 {
		T = 2
		goto a
	}
	goto q
ah:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cL
	aO = cP
	aP = cM
	aQ = cN
	aR = cO
	goto ai
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	I = cW
	goto ak
al:
	cY = m.G0
	aS = cY - 16
	m.G0 = aS
	cZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = c1
	e = aS
	K = cZ
	L = c0
	goto am
an:
	if J != 0 {
		ai = J
		goto ar
	}
	N = e + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11467(m, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		am = i
		an = N
		ao = 0
		goto d
	}
	goto aq
as:
	m.StepsLeft = b - 1
	c6 = Fn10480(m, L, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		am = i
		an = ai
		ao = aU
		goto d
	}
	aj = c6
	goto at
au:
	ak = aj + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = L
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		al = db
		aV = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da == 0 {
		goto az
	}
aA:
	m.G0 = e + 16
	goto h
az:
	m.StepsLeft = b - 1
	Fn11471(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5066(m, al, 25289849, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		am = al
		an = aV
		ao = 2
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = 0
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	j = 27357984
	aW = v
	aX = v
	aY = v
	aZ = v
aC:
	dA = m.G1
	if dA == 2 {
		goto aD
	}
	O = v
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	P = aW
	f = aX
	Q = aY
	R = aZ
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	S = P
aI:
	dN = m.G1
	a1 = 0
	if base.B2i32(dN == a1)|base.B2i32(O == a1) != 0 {
		goto aJ
	}
aK:
	ap = S
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(O == 1) != 0 {
		goto aM
	}
	aq = ap
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	as = j
	a3 = aq
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(O == 2) != 0 {
		goto aQ
	}
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
i:
	d8 = m.G1
	if d8 == 1 {
		T = 3
		goto a
	}
	goto s
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = dv
	aW = dz
	aX = dw
	aY = dx
	aZ = dy
	goto aC
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = av
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aD:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	O = dG
	goto aE
aF:
	dI = m.G0
	a0 = dI - 16
	m.G0 = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dL
	f = a0
	Q = dJ
	R = dK
	goto aG
aH:
	if P != 0 {
		ap = P
		goto aL
	}
	S = f + 12
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11467(m, S)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		at = j
		au = S
		av = 0
		goto e
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	dQ = Fn10480(m, R, Q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dR = m.G1
	if dR == a2 {
		at = j
		au = ap
		av = a2
		goto e
	}
	aq = dQ
	goto aN
aO:
	ar = aq + 12
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dT != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = R
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
		dV = *(*int32)(unsafe.Add(a, _consts[10]))
		as = dV
		a3 = ar
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	if dU == 0 {
		goto aT
	}
aU:
	m.G0 = f + 16
	goto i
aT:
	m.StepsLeft = b - 1
	Fn11471(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, as, 25289849, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		at = as
		au = a3
		av = 2
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = d
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5729(m, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn1933(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, o int32
	var L, p, N, q, f, O, P, Q, R, S, d, T, U, V, W, X int32
	var Y, g, h, i, j, r, s, Z, aa, ab, ac, ad, ae, af, t, ag int32
	var ah, k, u, l, n, ai, v, aj, ak, al, am, an, ao, ap, aq, ar int32
	var e, as, at, au, av, aw, ax, ay, az, aA, w, aB, aC, aD, aE, aF int32
	_ = aj
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	o = 0
f:
	L = m.G1
	if L == 0 {
		goto g
	}
h:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(o == q) != 0 {
		goto i
	}
a:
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
	c = D
	goto d
j:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + w
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + w
	m.StepsLeft = b
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p | 8
	goto h
i:
	f = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	g = 1236
	h = c
	i = 1216
	j = c
	r = f
	s = f
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	t = f
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	l = r
	n = s
p:
	ai = m.G1
	v = 0
	if base.B2i32(ai == v)|base.B2i32(t == v) != 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		goto j
	}
	goto a
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = T
	h = U
	i = V
	j = W
	r = Y
	s = X
	goto l
t:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 24
	goto b
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = af
	goto n
o:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	m.StepsLeft = b - 1
	u = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	l = u
	n = k
	goto p
q:
	m.StepsLeft = b - 1
	aj = Fn5283(m, l, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto t
	}
	goto r
s:
	m.G0 = n + 16
	goto b
}
func Fn1939(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, o int32
	var L, p, N, q, f, O, P, Q, R, S, d, T, U, V, W, X int32
	var Y, g, h, i, j, r, s, Z, aa, ab, ac, ad, ae, af, t, ag int32
	var ah, k, u, l, n, ai, v, aj, ak, al, am, an, ao, ap, aq, ar int32
	var e, as, at, au, av, aw, ax, ay, az, aA, w, aB, aC, aD, aE, aF int32
	_ = aj
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	o = 0
f:
	L = m.G1
	if L == 0 {
		goto g
	}
h:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(o == q) != 0 {
		goto i
	}
a:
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
	c = D
	goto d
j:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + w
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + w
	m.StepsLeft = b
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p | 8
	goto h
i:
	f = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	g = 1238
	h = c
	i = 1216
	j = c
	r = f
	s = f
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	t = f
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	l = r
	n = s
p:
	ai = m.G1
	v = 0
	if base.B2i32(ai == v)|base.B2i32(t == v) != 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		goto j
	}
	goto a
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = T
	h = U
	i = V
	j = W
	r = Y
	s = X
	goto l
t:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 24
	goto b
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = af
	goto n
o:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	m.StepsLeft = b - 1
	u = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	l = u
	n = k
	goto p
q:
	m.StepsLeft = b - 1
	aj = Fn5283(m, l, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto t
	}
	goto r
s:
	m.G0 = n + 16
	goto b
}
func Fn1976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, o, p, f, q, r, c, g, s, t, u, v, w int32
	var x, y, h, z, A, d, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N int32
	e = 0
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	g = e
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	h = e
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	d = g
f:
	B = m.G1
	i = 0
	if base.B2i32(B == i)|base.B2i32(h == i) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	g = r
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = y
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = A
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 2
}
func Fn2085(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, l int32
	var af, u, v, ag, ah, ai, aj, ak, w, al, am, d, x, an, ao, ap int32
	var aq, ar, as, at, n, au, av, o, aw, y, ax, ay, az, p, aA, z int32
	var aB, A, B, aC, aD, aE, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN int32
	var q, aO, f, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, e, D, E int32
	var F, aY, aZ, a0, a1, a2, a3, a4, G, a5, a6, H, I, r, h, J int32
	var K, a7, L, i, s, a8, j, a9, ba, bb, t, bc, bd, be, bf, bg int32
	var bh, bi, k, bj, bk, bl, N, bm, O, P, bn, bo, bp, bq, br, Q int32
	var bs, bt, bu, bv, bw int32
	R = m.G1
	if R == 2 {
		goto e
	}
	c = l0
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	l = 0
h:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(l == u) != 0 {
		goto i
	}
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	q = c
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
n:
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
	c = X
	goto f
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = P
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + Q
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = O
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + Q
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
	l = ae
	goto h
i:
	v = 0
	ag = m.G1
	if ag == 2 {
		goto o
	}
	d = c
	x = v
p:
	an = m.G1
	if an == 2 {
		goto q
	}
	n = v
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	o = x
t:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(n == y) != 0 {
		goto u
	}
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	p = d
x:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
c:
	aL = m.G1
	if aL == 1 {
		O = c
		P = 0
		goto b
	}
	goto j
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = al
	x = am
	goto p
d:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = B
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	goto c
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	n = at
	goto r
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	o = av
	goto t
u:
	m.StepsLeft = b - 1
	Fn5699(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		A = d
		B = 0
		goto d
	}
	goto v
w:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = az
	goto x
y:
	m.StepsLeft = b - 1
	Fn5699(m, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	aB = m.G1
	if aB == z {
		A = p
		B = z
		goto d
	}
	goto c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aN
	goto l
m:
	f = 0
	aP = m.G1
	if aP == 2 {
		goto z
	}
	e = q
	D = f
	E = f
	F = f
A:
	aY = m.G1
	if aY == 2 {
		goto B
	}
	G = f
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	H = e
	I = E
	r = F
E:
	h = H
	J = D
	K = I
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	i = J
	s = K
H:
	a8 = m.G1
	j = 0
	a9 = m.G1
	if base.B2i32(i&base.B2i32(a8 == j) == j)&(base.B2i32(a9 == j)|base.B2i32(G == j)) != 0 {
		goto I
	}
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
a:
	N = 1
	bm = m.G1
	if bm == N {
		O = q
		P = N
		goto b
	}
	goto n
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = aU
	D = aX
	E = aV
	F = aW
	goto A
L:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto a
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	G = a4
	goto C
D:
	a6 = base.B2i32(e == 0)
	if e == 0 {
		goto a
	}
	H = 0
	I = a6
	r = e + 4
	goto E
G:
	L = *(*int32)(unsafe.Add(a, uint32(h+r)))
	i = base.B2i32(L == 2)
	s = L
	goto H
I:
	m.StepsLeft = b - 1
	Fn5699(m, s)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto L
	}
	goto J
K:
	t = h + 4
	bc = base.B2i32(t != 1024)
	if t != 1024 {
		h = t
		J = i
		K = bc
		goto F
	}
	goto a
	goto a
}
func Fn2107(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, z, A, d, B, C, D, E, F, G, H, I int32
	var l, g, J, K, L, N, O, h, P, Q, R, b, n, o, S, T int32
	var U, V, W, X, Y, p, Z, aa, q, i, e, ab, ac, ad, r, ae int32
	var af, f, j, ag, ah, ai, aj, ak, al, am, an, ao, k, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE int32
	var t int64
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(B == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
g:
	at = m.G1
	if at == 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = A
	goto c
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + s
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = d
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + s
	m.StepsLeft = c
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto e
f:
	g = 0
	J = m.G1
	if J == 2 {
		goto k
	}
	b = d
	n = g
	o = g
l:
	S = m.G1
	if S == 2 {
		goto m
	}
	p = g
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	q = n
	i = o
p:
	e = q
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = m.G1
	if ab == 0 {
		goto r
	}
s:
	ad = m.G1
	r = 0
	if base.B2i32(ad == r)|base.B2i32(p == r) != 0 {
		goto t
	}
u:
	af = m.G1
	if af == 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
a:
	as = m.G1
	if as == 1 {
		goto j
	}
	goto g
k:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = P
	n = Q
	o = R
	goto l
y:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
	goto a
m:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	p = Y
	goto n
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = aa
	i = b + 8
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac == e+8 {
		goto z
	}
A:
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto A
t:
	m.StepsLeft = c - 1
	Fn1980(m, e)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto u
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == i {
		goto w
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	e = j
	goto q
x:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+356)) = 8589934594
	au = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = au
	goto i
}
func Fn2193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn2194(m, c, d, 3)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn2234(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, F, G, e, H, I, J, K, L, N, O, n int32
	var P, Q, o, h, R, S, T, U, V, i, W, X, Y, d, p, q int32
	var Z, aa, ab, ac, ad, ae, af, r, ag, s, ah, f, g, ai, t, j int32
	var aj, ak, c, al, k, u, am, v, w, an, ao, ap, aq, ar, as, l int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, z, aD, aE, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto b
	}
	e = l0
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	n = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	y = e
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	goto c
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + z
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + z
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
	n = O
	goto e
f:
	m.StepsLeft = b
	return 6110001
g:
	h = 0
	R = m.G1
	if R == 2 {
		goto k
	}
	d = e
	p = h
	q = h
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	r = h
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	f = p
	g = q
p:
	ai = m.G1
	t = 0
	if base.B2i32(ai == t)|base.B2i32(r == t) != 0 {
		goto q
	}
	c = f
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto j
	}
	y = x
	goto h
k:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = W
	p = X
	q = Y
	goto l
t:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	x = 0
	goto a
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	r = af
	goto n
o:
	s = d >> 31
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ah
	g = s ^ d - s
	goto p
q:
	j = 1
	m.StepsLeft = b - 1
	aj = Fn4204(m, f, j, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == j {
		goto t
	}
	c = aj
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&16384 != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	v = k
	w = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	if d < 0 {
		goto w
	}
x:
	x = c
	goto a
u:
	u = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	w = g
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = v & -8193
	goto x
i:
	m.StepsLeft = b
	return y
}
func Fn2235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, F, G, e, H, I, J, K, L, N, O, n int32
	var P, Q, o, h, R, S, T, U, V, i, W, X, Y, d, p, q int32
	var Z, aa, ab, ac, ad, ae, af, r, ag, s, ah, f, g, ai, t, j int32
	var aj, ak, c, al, k, u, am, v, w, an, ao, ap, aq, ar, as, l int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, z, aD, aE, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto b
	}
	e = l0
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	n = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	y = e
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	goto c
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + z
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + z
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
	n = O
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	h = 0
	R = m.G1
	if R == 2 {
		goto k
	}
	d = e
	p = h
	q = h
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	r = h
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	f = p
	g = q
p:
	ai = m.G1
	t = 0
	if base.B2i32(ai == t)|base.B2i32(r == t) != 0 {
		goto q
	}
	c = f
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto j
	}
	y = x
	goto h
k:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = W
	p = X
	q = Y
	goto l
t:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	x = 0
	goto a
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	r = af
	goto n
o:
	s = d >> 31
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ah
	g = s ^ d - s
	goto p
q:
	j = 1
	m.StepsLeft = b - 1
	aj = Fn4204(m, f, j, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == j {
		goto t
	}
	c = aj
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&16384 != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	v = k
	w = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	if d < 0 {
		goto w
	}
x:
	x = c
	goto a
u:
	u = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	w = g
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = v & -8193
	goto x
i:
	m.StepsLeft = b
	return y
}
func Fn2278(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, s, t, f, u, v, w, x, y, z, A int32
	var g, B, C, D, d, h, i, e, E, j, F, G, k, H, I, J int32
	var K, L, N, l, O, P, Q, R, S int32
	c = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	f = c
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	g = c
d:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	d = 0
	h = D
f:
	if h != 0 {
		goto g
	}
	i = 1
h:
	e = 0
	E = m.G1
	if base.B2i32(E == e)|base.B2i32(g == e) != 0 {
		goto i
	}
	j = e
j:
	if j != 0 {
		goto k
	}
	k = d
l:
	H = m.G1
	if H == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	f = t
	goto b
n:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = N + l
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + l
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = A
	goto d
e:
	d = f
	h = c
	goto f
g:
	i = B
	goto h
i:
	j = i
	goto j
k:
	m.StepsLeft = b - 1
	F = Fn2277(m)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto n
	}
	k = F
	goto l
m:
	m.StepsLeft = b
	return k
}
func Fn2309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, aA, aB, aC, aD, e, aE, o, aF, p, aG, P, q, aH, B, f int32
	var Q, R, S, T, C, U, V, W, D, X, Y, aI, j, Z, aa, aJ int32
	var c, E, r, ab, F, G, H, s, ac, t, u, aK, v, aL, w, aM int32
	var ad, x, aN, I, g, ae, af, ag, ah, J, ai, aj, ak, K, al, am int32
	var aO, k, an, l, h, aP, y, aQ, z, aR, A, aS, L, i, ao, ap int32
	var aq, ar, N, as, at, au, O, av, aw, aT, n, ax, ay, aU, az int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = l0 + 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(d-2))))
	if aA != 0 {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(d-3))))
	if aB != 0 {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(d-4))))
	if aC != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(d-5))))
	if aD == 0 {
		goto k
	}
h:
	d = d - 1
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	e = d - 1
	if e&3 == 0 {
		f = e
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aE == 0 {
		goto l
	}
	o = e + 1
	if o&3 == 0 {
		f = o
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aF == 0 {
		j = o
		goto c
	}
	p = e + 2
	if p&3 == 0 {
		f = p
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aG == 0 {
		j = p
		goto c
	}
	P = 3
	q = e + P
	if q&P == 0 {
		f = q
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aH == 0 {
		j = q
		goto c
	}
	B = e + 4
	if B&3 != 0 {
		j = B
		goto c
	}
	f = B
b:
	Q = f - 5
	R = f - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = Q + S
	C = R + S
	U = *(*int32)(unsafe.Add(b, uint32(C)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = C
		goto m
	}
	W = T
	D = C
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	Y = W + X
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aI != 0 {
		W = Y
		D = D + X
		goto n
	}
	j = Y
c:
	Z = j - e
o:
	aa = d + Z&1073741823
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aJ == 0 {
		goto a
	}
	c = aa
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if r == 0 {
		t = E
		u = r
		goto i
	}
	if E != r {
		t = E
		u = r
		goto i
	}
	ab = 1
	F = c + ab
	G = l1 + ab
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if s == 0 {
		t = H
		u = s
		goto i
	}
	ac = 1
	if H == s {
		F = F + ac
		G = G + ac
		goto q
	}
	t = H
	u = s
i:
	if c&3 == 0 {
		g = c
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aK == 0 {
		goto r
	}
	v = c + 1
	if v&3 == 0 {
		g = v
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aL == 0 {
		k = v
		goto e
	}
	w = c + 2
	if w&3 == 0 {
		g = w
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aM == 0 {
		k = w
		goto e
	}
	ad = 3
	x = c + ad
	if x&ad == 0 {
		g = x
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aN == 0 {
		k = x
		goto e
	}
	I = c + 4
	if I&3 != 0 {
		k = I
		goto e
	}
	g = I
d:
	ae = g - 5
	af = g - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 4
	ah = ae + ag
	J = af + ag
	ai = *(*int32)(unsafe.Add(b, uint32(J)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = J
		goto s
	}
	ak = ah
	K = J
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	am = ak + al
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aO != 0 {
		ak = am
		K = K + al
		goto t
	}
	k = am
e:
	an = k - c
u:
	l = c + an&1073741823
	h = l + 1
	if u-t == 0 {
		goto v
	}
	if h&3 == 0 {
		i = h
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aP == 0 {
		goto w
	}
	y = l + 2
	if y&3 == 0 {
		i = y
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aQ == 0 {
		n = y
		goto g
	}
	az = 3
	z = l + az
	if z&az == 0 {
		i = z
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aR == 0 {
		n = z
		goto g
	}
	A = l + 4
	if A&3 == 0 {
		i = A
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aS == 0 {
		n = A
		goto g
	}
	L = l + 5
	if L&3 != 0 {
		n = L
		goto g
	}
	i = L
f:
	ao = i - 5
	ap = i - 4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 4
	ar = ao + aq
	N = ap + aq
	as = *(*int32)(unsafe.Add(b, uint32(N)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = N
		goto x
	}
	au = ar
	O = N
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 1
	aw = au + av
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aT != 0 {
		au = aw
		O = O + av
		goto y
	}
	n = aw
g:
	ax = n - h
z:
	ay = h + ax&1073741823
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+1)))
	if aU != 0 {
		c = ay + 1
		goto p
	}
	goto a
l:
	Z = 0
	goto o
r:
	an = 0
	goto u
v:
	m.StepsLeft = a
	return h
w:
	ax = 0
	goto z
}
func Fn2419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, H, h, I int32
	var J, K int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = d
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn2290(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	if g != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b
		return B
	}
	m.StepsLeft = b
	return 0
}
func Fn2437(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, r, s, d, t, u, v, w, x, y, z int32
	var f, A, B, g, C, c, h, i, D, j, E, F, G, H, I, J int32
	var K, L, N, k, O, P, Q, R, S int32
	e = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	d = l0
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	f = e
d:
	A = m.G1
	B = m.G1
	if B != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	c = g
	h = base.B2i32(C&144 == 0)
f:
	if h != 0 {
		goto g
	}
	i = 1
h:
	if i != 0 {
		goto i
	}
j:
	G = m.G1
	if G == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = s
	goto b
m:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = N + k
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + k
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	c = d
	h = e
	goto f
g:
	i = A
	goto h
i:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(f == j) != 0 {
		goto n
	}
o:
	F = m.G1
	if F == 0 {
		goto p
	}
	goto j
n:
	m.StepsLeft = b - 1
	Fn2346(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto m
	}
	goto o
p:
	m.StepsLeft = b
	return
k:
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(H)
	goto l
}
func Fn2464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, d, r, s, t, u, v, w int32
	var x, y, g, e, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	z = Fn2350(m, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn2472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, d, r, e, s, t, u, v int32
	var w, x, y, z, g, A, B, h, C, D, E, F, G, H, I, i int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	if r != 0 {
		goto c
	}
	e = d - 1
d:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto e
	}
	g = 0
f:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto g
	}
	h = c
h:
	C = m.G1
	if C == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	d = q
	goto b
c:
	e = d
	goto d
e:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto f
g:
	m.StepsLeft = b - 1
	A = Fn2468(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto j
	}
	h = A
	goto h
i:
	m.StepsLeft = b
	return h
}
func Fn2737(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, r, s, t, u, v, w, d int32
	var x, y, z, e, f, A, B, C, g, D, E, F, G, H, h, I int32
	var J, K, L, N int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
b:
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	x = m.G1
	if x == 0 {
		goto e
	}
f:
	z = m.G1
	e = 0
	if base.B2i32(z == e)|base.B2i32(d == e) != 0 {
		goto g
	}
h:
	B = m.G1
	if B == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto b
j:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + h
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + h
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 787
	goto f
g:
	f = 0
	m.StepsLeft = b - 1
	Fn2343(m, c, 25291225, f)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto j
	}
	goto h
i:
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if 0 <= C {
		goto k
	}
	g = 787
l:
	m.StepsLeft = b
	return g
k:
	g = 1
	goto l
}
func Fn2757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, o, p, q, r, c, s, t, u, v, w, x, y int32
	var f, z, A, B, g, h, d, C, i, D, E, F, G, H, I, J int32
	var K, j, L, N, O, P, Q int32
	e = 0
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	f = e
d:
	z = m.G1
	A = m.G1
	if A != 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	g = base.B2i32(B&144 == 0)
f:
	if g != 0 {
		goto g
	}
	h = 1
h:
	d = 0
	C = m.G1
	if base.B2i32(C == d)|base.B2i32(f == d) != 0 {
		goto i
	}
	i = d
j:
	if i != 0 {
		goto k
	}
l:
	E = m.G1
	if E == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto b
n:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + j
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + j
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = e
	goto f
g:
	h = z
	goto h
i:
	i = h
	goto j
k:
	m.StepsLeft = b - 1
	Fn2346(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto n
	}
	goto l
m:
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(F)
	m.StepsLeft = b
	return c
}
func Fn2825(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, y, e, z, A, B, C, D, E, F, f, G, H, I int32
	var J, K int32
	var L, N int64
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + f
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	Fn2450(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int64(*(*uint32)(unsafe.Add(a, uint32(y)+36)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+116))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	A = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.StepsLeft = b
	return L*(N-1) + base.I64_extend_i32_s(z-A)
}
func Fn2830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, n, o, p, q, f, r, s, t, u, v, w, x int32
	var g, y, c, z, A, B, d, C, h, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	_ = D
	e = 0
	j = m.G1
	if j == 2 {
		goto b
	}
	f = e
c:
	r = m.G1
	if r == 2 {
		goto d
	}
	g = e
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	d = f
g:
	C = m.G1
	h = 0
	if base.B2i32(C == h)|base.B2i32(g == h) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = q
	goto c
i:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = x
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z == 0 {
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B < 2 {
		goto a
	}
	d = c
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn2727(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn2887(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var g, h, b, d, i, j, k, e, t, l, n, o, f, p, u, q int32
	var r, s, v, w int32
	g = 5
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if uint32(g) <= uint32(h) {
		b = g
	} else {
		b = h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*int16)(unsafe.Add(a, uint32(i)+38)))
	if j <= 98 {
		k = 99
		*(*uint16)(unsafe.Add(a, uint32(i)+38)) = uint16(k)
		e = k
	} else {
		e = j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t != 0 {
		l = e - 10
	} else {
		l = e
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = b << 1
	if n != 0 {
		base.MemoryCopy(m, d+2, int32(27715168), n)
	} else {
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if uint32(b) < uint32(o) {
		f = b<<1 + d + 2
		p = b
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			u = 23
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
			q = p + 1
			r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
			if uint32(q) < uint32(r) {
				f = f + 2
				p = q
				continue
			}
			break
			break
		}
		s = r
	} else {
		s = o
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if v != 0 {
		w = 0
		*(*uint16)(unsafe.Add(a, uint32(d+s<<1))) = uint16(w)
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, j, k, d, h, l, i, n, b, c int32
	e = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(f) < 192 {
		b = f
		c = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))))
	if l1 < 2 {
		b = g
		c = e
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j&192 != 128 {
		b = g
		c = e
		goto a
	}
	k = 4
	if k <= l1 {
		goto b
	}
	d = l1
c:
	h = j&63 | g<<6
	if l1 == 2 {
		b = h
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l&192 != 128 {
		goto d
	}
	i = l&63 | h<<6
	if l1 == 3 {
		b = i
		c = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if n&192 != 128 {
		goto e
	}
	b = n&63 | i<<6
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return c
b:
	d = k
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 2
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return 3
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, l, n, o, c, p, q, h, r, s, t, d, e, f, i, u int32
	var v, j, k int32
	g = 0
	if g < l1 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n+l3<<1))))
	c = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l+c<<1))))
	if p != o {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = 2
	r = *(*int32)(unsafe.Add(a, uint32(q+l3<<(uint(h)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<(uint(h)%32))))
	d = r
	e = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == i {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
	if u != v {
		goto a
	}
g:
	j = 1
	d = d + j
	e = e + j
	goto e
a:
	k = c + 1
	if k != l1 {
		c = k
		goto d
	}
	goto c
f:
	if f != 0 {
		goto g
	}
	m.StepsLeft = b
	return 1
}
func Fn3324(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var i, c, f, o, j, k, l, p, g, e, h, n, q, r, b, s int32
	i = 0
	c = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 2 <= uint32(f-173) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c = s
	goto b
d:
	m.StepsLeft = d
	return b
c:
	if f == 176 {
		goto e
	}
	j = f
f:
	k = j & 255
	switch k - 154 {
	case 0, 1, 2:
		b = i
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto h
	default:
	}
	if k == 118 {
		b = i
		goto a
	}
g:
	b = 1
a:
	goto d
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = o
	goto f
h:
	l = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if p&32 != 0 {
		b = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g == 0 {
		b = l
		goto a
	}
	e = 0
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if h < e {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n == 0 {
		b = e
		goto a
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	if q <= h {
		b = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n+h*12)+4)))
	m.StepsLeft = d
	return base.B2i32(r&15 == 0)
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, h, q, e, i, r, j, k, s, t, f, u, g, v int32
	var w int32
	var l, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p - 168 {
	case 0, 2:
		goto d
	default:
	}
a:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = d + 24
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == r {
		goto f
	}
	j = i - 1
	if j != 0 {
		e = e + 48
		i = j
		goto e
	}
b:
	k = 2
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		g = k
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = t
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == s {
		goto a
	}
	o = n - 1
	if o != 0 {
		f = f + 4
		n = o
		goto g
	}
	g = k
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	w = v | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	goto a
f:
	g = 1
	goto c
}
func Fn3385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, d int32
	var w, x, y, z, e, A, B, f, C, D, E, F, G, H, g, I int32
	var J, K, L, N int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	w = m.G1
	if w == 0 {
		goto e
	}
f:
	z = m.G1
	e = 0
	if base.B2i32(z == e)|base.B2i32(d == e) != 0 {
		goto g
	}
	f = c
h:
	C = m.G1
	if C == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
j:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + g
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + g
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	y = Fn3209(m, x)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(y)
	goto f
g:
	m.StepsLeft = b - 1
	A = Fn3384(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto j
	}
	f = A
	goto h
i:
	m.StepsLeft = b
	return f
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, h, i, j, k, q, l, f, n, r, o, c int32
	var p, g, d, s int64
	e = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if h&88 != 0 {
		goto c
	}
d:
	c = 1
a:
	m.StepsLeft = b
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if i&3 == 0 {
		c = e
		goto a
	}
	if i&1 != 0 {
		goto e
	}
	j = h & 8
f:
	if j != 0 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	if k == q {
		d = 1
		goto b
	}
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if l < 2 {
		d = p
		goto b
	}
	f = l0 + 508
	n = l - 1
	g = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == r {
		goto h
	}
	o = n - 1
	if o != 0 {
		f = f + 4
		n = o
		g = g + 1
		goto g
	}
	d = p
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	if s&d != 0 {
		c = e
		goto a
	}
	goto d
e:
	j = 0
	goto f
h:
	d = int64(1) << (uint(g) % 64)
	goto b
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 0
	m.StepsLeft = b - 1
	Fn3522(m, d, e, f, i, 25404393)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, d, i, e, f, g, j, q, r, k, l, n, c, s, t, o int32
	var p int32
	if l1 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n == 0 {
		goto a
	}
	c = n
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto e
	}
	o = c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 24
	m.StepsLeft = b
	return 0
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	m.StepsLeft = b
	return 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == 0 {
		goto a
	}
	d = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto b
	}
	e = i
	f = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == j {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	if q != r {
		goto b
	}
j:
	k = 1
	e = e + k
	f = f + k
	goto h
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l != 0 {
		d = l
		goto g
	}
	goto a
i:
	if g != 0 {
		goto j
	}
	c = d
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = t
	goto f
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, o, i, p, q, r, b, j, s, t, u, k, v, d, w int32
	var f, x, l, y, z, n, g, A, B, C, D, E, F, I, G, c int32
	var J, h int32
	H = m.G0
	e = H - 16
	m.G0 = e
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	i = o & 255
	if 0 <= o {
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		h = 1
	} else {
		p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
		q = p & 255
		if 0 <= p {
			*(*int32)(unsafe.Add(a, uint32(l1))) = i<<7&16256 | q
			h = 2
		} else {
			r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
			if 0 <= r {
				*(*int32)(unsafe.Add(a, uint32(l1))) = q<<7&16256 | i<<14&2080768 | r
				h = 3
			} else {
				b = e + 8
				j = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
				if 0 <= j {
					*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(j) & 255
					c = 1
				} else {
					s = 255
					t = j & s
					u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
					k = u & s
					if 0 <= u {
						*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(t<<7&16256 | k)
						c = 2
					} else {
						v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
						d = (v&127 | t<<14) & 2080895
						if 0 <= v {
							*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(d | k<<7&16256)
							c = 3
						} else {
							w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
							f = (k<<14 | w&127) & 2080895
							if 0 <= w {
								*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(f | d<<7)
								c = 4
							} else {
								x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
								l = x | d<<14
								y = base.I32_extend8_s(x)
								if 0 <= y {
									*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l|f<<7) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
									c = 5
								} else {
									z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
									n = z&255 | f<<14
									g = f | d<<7
									if 0 <= z {
										*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(n|l<<7&266354560) | base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
										c = 6
									} else {
										A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
										B = A&255 | l<<14
										if 0 <= A {
											C = 7
											*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(B&-266354561|n<<(uint(C)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(g)>>11))<<32
											c = C
										} else {
											D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
											E = D&255 | n<<14
											F = B & 2080895
											if 0 <= D {
												*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(E&-266354561|F<<7) | base.I64_extend_i32_u(int32(uint32(g)>>4))<<32
												c = 8
											} else {
												I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
												G = 15
												*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(E<<8&532709120|(I|F<<(uint(G)%32))) | base.I64_extend_i32_u(int32(uint32(y)>>3)&G|g<<4)<<32
												c = 9
											}
										}
									}
								}
							}
						}
					}
				}
				J = *(*int32)(unsafe.Add(a, uint32(e)+8))
				*(*int32)(unsafe.Add(a, uint32(l1))) = J & 2147483647
				h = c
			}
		}
	}
	m.G0 = e + 16
	return h
}
func Fn3834(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, d, e, r, f, s, t, u, v int32
	var w, x, y, z, i, A, B, C, D, E, F, G, g, H, I, J int32
	var K, h int64
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	h = l1
	e = l3
c:
	r = m.G1
	if r != 0 {
		goto d
	}
	f = d + 44
e:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto f
	}
	i = 0
g:
	if base.B2i32(s == 0)|base.B2i32(i == 0) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 16
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int64)(unsafe.Add(a, uint32(c)+4))
	d = p
	h = K
	e = q
	goto c
i:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 16
	m.StepsLeft = b
	return
d:
	f = d
	goto e
f:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	i = z
	goto g
h:
	m.StepsLeft = b - 1
	Fn3717(m, f, e, h)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn4071(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn4217(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, i, r, f, j, k, s, l, n, o, g, h, p, t, q int32
	var c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&16384 == 0 {
		goto d
	}
	f = 1
	j = d & 16744448
	if j == 0 {
		c = f
		goto a
	}
	k = l0 + 12
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	if s == 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return c
b:
	c = 1
	goto a
c:
	h = g<<2 + o - 4
	p = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t != 0 {
		goto g
	}
	q = p - 1
	if q != 0 {
		h = h - 4
		p = q
		goto f
	}
	goto b
e:
	if j == 32768 {
		c = f
		goto a
	}
	n = int32(uint32(d)>>15) & 511
	if n == 0 {
		c = f
		goto a
	}
	o = k
	g = n
	goto c
h:
	l = 1
	if e != l {
		o = i
		g = e
		goto c
	}
	c = l
	goto a
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if r == 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
}
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn4271(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn4272(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn4271(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4271(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4271(m, c, d, 3)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4288(m, c, d, 47)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4288(m, c, d, 3697)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4340(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ac, ad, ae, af, ag, ah, ai, t, aj, ak, al, am, an, ao, ap int32
	var F, aq, ar, G, H, I, c, J, K, as, L, h, at, au, av, aw int32
	var ax, i, ay, az, aA, aB, d, N, O, j, aC, aD, aE, aF, aG, aH int32
	var aI, k, aJ, aK, P, l, e, aL, f, aM, Q, R, aN, aO, u, aP int32
	var n, S, aQ, aR, o, p, aS, aT, T, aU, U, q, V, W, aV, X int32
	var Y, v, aW, aX, w, aY, aZ, a0, a1, x, y, z, A, a2, a3, a4 int32
	var a5, a6, a7, r, a8, a9, ba, bb, bc, bd, B, be, Z, C, D, aa int32
	var bf, g, bg, bh, s, bi, bj, bk, bl, bm, bn, ab, bo, bp, bq, br int32
	var bs int32
	_ = aZ
	E = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	t = l0
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	F = E
i:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto j
	}
	G = t + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	c = H
	J = base.B2i32(H == I)
k:
	if J != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = ai
	goto g
p:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ab
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ab
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = ap
	goto i
j:
	c = t
	J = E
	goto k
l:
	K = aq
	goto m
n:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(F == L) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
t:
	goto o
q:
	h = 0
	at = m.G1
	if at == 2 {
		goto u
	}
	d = c
	N = h
	O = h
	j = h
v:
	aC = m.G1
	if aC == 2 {
		goto w
	}
	k = h
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	l = N
	e = O
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	f = l
B:
	aM = m.G1
	Q = 0
	if base.B2i32(aM == Q)|base.B2i32(k == Q) != 0 {
		goto C
	}
	u = d
D:
	aP = m.G1
	if aP == 0 {
		q = u
		V = f
		W = j
		goto E
	}
	n = u
	S = f
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	o = S
	p = j
H:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	U = n
J:
	q = U
	V = o
	W = p
E:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	Y = V
	v = W
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	w = Y
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
d:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		goto p
	}
	goto r
u:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ay
	N = aB
	O = az
	j = aA
	goto v
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto e
w:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto x
y:
	aK = m.G0
	P = aK - 16
	m.G0 = P
	l = 0
	e = P
	goto z
A:
	if l != 0 {
		n = d
		S = l
		goto F
	}
	f = e + 12
	goto B
C:
	R = 1
	m.StepsLeft = b - 1
	aN = Fn12533(m, d, f, 28749332, 28749336, R)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == R {
		x = d
		y = f
		z = j
		A = 0
		goto b
	}
	u = aN
	goto D
G:
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	o = e + 12
	p = aR
	goto H
I:
	m.StepsLeft = b - 1
	aT = Fn12560(m, n, o, 28749332, p)
	a = m.M
	b = m.StepsLeft
	T = 1
	aU = m.G1
	if aU == T {
		x = n
		y = o
		z = p
		A = T
		goto b
	}
	U = aT
	goto J
K:
	X = -1
	Y = X
	v = base.B2i32(q != X)
	goto L
M:
	if v != 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[17]))
		w = aX
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	goto d
O:
	m.StepsLeft = b - 1
	aZ = Fn12524(m, q, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		x = q
		y = w
		z = v
		A = 2
		goto b
	}
	goto d
P:
	m.G0 = e + 16
	goto e
s:
	bd = m.G0
	B = bd - 16
	m.G0 = B
	if c == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	if be != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn12724(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = B + 16
	goto t
Q:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if Z == 0 {
		goto R
	}
	g = Z
S:
	if g == 0 {
		s = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	if bg != 0 {
		s = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn5730(m, bh, c)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	bi = Fn5612(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5730(m, bi, c)
	a = m.M
	b = m.StepsLeft
	goto c
R:
	m.StepsLeft = b - 1
	C = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	D = 0
	if C == D {
		s = D
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if aa == 0 {
		s = D
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	g = bf
	goto S
}
func Fn4356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var e, x, y, d, z, A, f, B, C, D, E, F, g, G, H, I int32
	var J, K int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	d = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + g
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn4338(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	d = x
	goto f
g:
	if d == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if A != 0 {
		goto j
	}
	f = 0
k:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b
	return 0
j:
	f = 6
	goto k
}
func Fn4376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, f, w, x, y, d, z, g, A, B int32
	var C, h, i, D, E, F, G, H, j, I, J, e, c, K, L, N int32
	var O, P, Q, R, k, S, T, l, U, n, V, W, X, Y, Z, aa int32
	var ab, ac, o, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = 0
b:
	w = m.G1
	if w == 0 {
		goto c
	}
d:
	C = m.G1
	h = 0
	if base.B2i32(C == h)|base.B2i32(f == h) != 0 {
		goto e
	}
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = v
	goto b
c:
	if l3 != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y&31 != 28 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	if z&12 == 4 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn5830(m, d, 80)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	g = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	Fn5733(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5733(m, g)
	a = m.M
	b = m.StepsLeft
	goto l
e:
	i = 0
	D = m.G1
	if D == 2 {
		goto m
	}
	e = 25236214
	c = i
n:
	K = m.G1
	if K == 2 {
		goto o
	}
	k = i
p:
	S = m.G1
	if S == 0 {
		goto q
	}
r:
	U = m.G1
	n = 0
	if base.B2i32(U == n)|base.B2i32(k == n) != 0 {
		goto s
	}
t:
	W = m.G1
	if W == 0 {
		goto u
	}
v:
	ag = m.G1
	if ag == 1 {
		goto h
	}
	goto f
m:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = I
	c = J
	goto n
w:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 8
	goto v
o:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto p
q:
	T = m.G0
	l = T - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	goto r
s:
	m.StepsLeft = b - 1
	Fn5094(m, e, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto w
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5097(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, f, x, y, g, z, A, B, C, D, E, F, h, G, H, I int32
	i = m.G1
	if i == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	x = m.G1
	if x == 0 {
		goto f
	}
g:
	y = m.G1
	g = 0
	if base.B2i32(y == g)|base.B2i32(f == g) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 8
	m.StepsLeft = b
	return
d:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto e
f:
	switch c {
	case 0, 10:
		goto a
	default:
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn4389(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn4396(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, f, o, p, c, d, q, r, s, t, u, v int32
	var w, x, g, e, y, z, A, B, C, D, E, F, h, G, H, I int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(q == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = o
	d = p
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 8
	m.StepsLeft = b
	return 0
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
	e = 0
	m.StepsLeft = b - 1
	Fn10946(m, d, c, 7, e, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn4514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4516(m, c, d, 2138, 3745)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4516(m, c, d, 2188, 3729)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn8938(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn4672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, i, S, T, U, V, W, X, Y, o int32
	var Z, A, e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, g, d int32
	var B, C, p, ak, al, am, an, ao, ap, aq, j, ar, as, D, at, au int32
	var q, c, av, k, aw, E, ax, ay, l, az, aA, n, aB, aC, F, aD int32
	var r, aE, aF, aG, s, t, u, aH, G, aI, aJ, aK, v, w, x, y int32
	var z, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, aV, H, aW, aX int32
	var I, aY, aZ, a0, a1, a2, J, a3, a4, a5, a6, a7 int32
	_ = aI
	K = m.G1
	if K == 2 {
		goto e
	}
	i = l1
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	o = 0
h:
	Z = m.G1
	A = 0
	if base.B2i32(Z == A)|base.B2i32(o == A) != 0 {
		goto i
	}
j:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 1) != 0 {
		goto k
	}
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = R
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + J
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + J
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
	o = Y
	goto h
i:
	e = 0
	aa = m.G1
	if aa == 2 {
		goto n
	}
	g = 25241458
	d = e
	B = e
	C = e
	p = e
o:
	ak = m.G1
	if ak == 2 {
		goto p
	}
	j = e
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	q = B
	c = C
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	k = q
u:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(j == E) != 0 {
		goto v
	}
	l = k
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	n = p
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	r = d
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	s = g
	t = r
	u = l
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
d:
	aU = m.G1
	if aU == 1 {
		I = 0
		goto b
	}
	goto j
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = af
	d = aj
	B = ag
	C = ah
	p = ai
	goto o
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	goto d
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto q
r:
	as = m.G0
	D = as - 16
	m.G0 = D
	m.StepsLeft = b - 1
	at = Fn11007(m)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = base.B2i32(au&-3 == 0)
	c = D
	goto s
t:
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	k = c + 8
	goto u
v:
	m.StepsLeft = b - 1
	ax = Fn11129(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = g
		w = d
		x = k
		y = p
		z = 0
		goto a
	}
	l = ax
	goto w
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aA
	goto y
z:
	m.StepsLeft = b - 1
	aC = Fn5074(m, 0, l, n, g, d)
	a = m.M
	b = m.StepsLeft
	F = 1
	aD = m.G1
	if aD == F {
		v = g
		w = d
		x = l
		y = n
		z = F
		goto a
	}
	r = aC
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	s = aF
	t = aG
	u = c + 12
	goto C
D:
	G = 1
	m.StepsLeft = b - 1
	aI = Fn10984(m, s, t, G, u)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == G {
		v = s
		w = t
		x = u
		y = n
		z = 2
		goto a
	}
	goto c
E:
	m.G0 = c + 16
	goto d
k:
	m.StepsLeft = b - 1
	Fn4652(m, 28476192, i, 25241607)
	a = m.M
	b = m.StepsLeft
	H = 1
	aW = m.G1
	if aW == H {
		I = H
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return i
}
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, B, Y, Z, n, f, aa, ab, ac, ad, ae, af int32
	var ag, ah, C, D, ai, aj, ak, al, am, o, an, ao, ap, E, c, F int32
	var aq, ar, as, at, au, av, aw, g, ax, ay, G, e, h, az, H, I int32
	var aA, J, K, i, p, aB, L, aC, aD, d, aE, N, aF, q, O, j int32
	var r, aG, s, t, aH, aI, k, aJ, P, aK, aL, u, l, aM, v, aN int32
	var aO, aP, w, x, y, z, aQ, aR, aS, aT, aU, aV, A, aW, aX, aY int32
	var Q, aZ, R, a0, a1, a2, a3, a4, a5, a6, S, a7, a8, a9 int32
	T = m.G1
	if T == 2 {
		goto f
	}
	n = l0
	f = l1
g:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto h
	}
	C = 0
i:
	if base.B2i32(aa == 0)|base.B2i32(C == 0) != 0 {
		goto j
	}
	R = n
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = Y
	f = Z
	goto g
m:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	m.StepsLeft = b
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
	D = 0
	ai = m.G1
	if ai == 2 {
		goto n
	}
	E = f
	c = f
	F = D
o:
	aq = m.G1
	if aq == 2 {
		goto p
	}
	g = D
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	e = E
	h = F
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	p = h
u:
	aB = m.G1
	L = 0
	if base.B2i32(aB == L)|base.B2i32(g == L) != 0 {
		goto v
	}
	d = p
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	O = c
y:
	j = O
	r = d
c:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	s = j
	t = r
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	k = s
C:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	u = k
	l = t
d:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	v = e
H:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G1
	if aZ == 1 {
		goto m
	}
	R = Q
	goto k
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = an
	c = ap
	F = ao
	goto o
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = z
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	Q = 0
	goto e
p:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	g = aw
	goto q
r:
	ay = m.G0
	G = ay - 32
	m.G0 = G
	e = G
	h = base.B2i32(c == 0)
	goto s
t:
	if h != 0 {
		i = h
		goto b
	}
	H = c & 3
	if H != 0 {
		i = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = base.B2i32(I&31 != 12)
	if I&31 != 12 {
		i = aA
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = base.B2i32(J&-2 == 27750912)
	if J&-2 == 27750912 {
		j = c
		r = K
		goto c
	}
	i = K
b:
	p = i
	goto u
v:
	m.StepsLeft = b - 1
	aC = Fn4596(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		w = e
		x = c
		y = p
		z = 0
		goto a
	}
	d = aC
	goto w
x:
	if d < 0 {
		s = c
		t = d
		goto A
	}
	N = 2
	if d == 2147483647 {
		j = N
		r = d
		goto c
	}
	if 255 < uint32(d) {
		u = N
		l = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	q = Fn4024(m, aF, d)
	a = m.M
	b = m.StepsLeft
	if q == 2 {
		u = q
		l = d
		goto d
	}
	O = q
	goto y
z:
	m.G0 = e + 32
	Q = j
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aI
	goto C
D:
	m.StepsLeft = b - 1
	Fn5066(m, k, 25388030, e)
	a = m.M
	b = m.StepsLeft
	P = 1
	aK = m.G1
	if aK == P {
		w = e
		x = k
		y = t
		z = P
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	v = e + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn5096(m, 25184023, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		w = v
		x = u
		y = l
		z = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return R
}
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, C, R, S, k, x, T, U, V, W, X, Y int32
	var Z, aa, D, y, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, z int32
	var c, f, l, A, al, am, an, ao, ap, aq, ar, g, as, E, at, au int32
	var d, av, aw, F, ax, n, ay, az, o, aA, h, aB, aC, aD, p, aE int32
	var aF, aG, q, aH, aI, i, aJ, G, B, r, aK, H, aL, aM, aN, s int32
	var t, u, v, w, aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, I, aX int32
	var J, aY, aZ, a0, a1, a2, a3, a4, K, a5, a6, a7 int32
	_ = aL
	L = m.G1
	if L == 2 {
		goto e
	}
	k = l0
	x = l1
f:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto g
	}
	D = 0
h:
	if base.B2i32(T == 0)|base.B2i32(D == 0) != 0 {
		goto i
	}
	J = k
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = R
	x = S
	goto f
l:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	m.StepsLeft = b
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = aa
	goto h
i:
	y = 0
	ab = m.G1
	if ab == 2 {
		goto m
	}
	z = k
	c = x
	f = 6
	l = y
	A = y
n:
	al = m.G1
	if al == 2 {
		goto o
	}
	g = y
p:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(g == E) != 0 {
		goto q
	}
	d = A
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	n = f
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	o = l
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	h = o
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	p = c
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	q = p
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	i = q
a:
	aJ = m.G1
	if aJ != 0 {
		goto D
	}
	G = 2340
E:
	B = h
	r = G
c:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G1
	if aX == 1 {
		goto l
	}
	J = I
	goto j
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = ag
	c = ak
	f = ah
	l = ai
	A = aj
	goto n
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = w
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	I = 0
	goto d
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = ar
	goto p
q:
	m.StepsLeft = b - 1
	at = Fn3995(m)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = c
		t = f
		u = l
		v = A
		w = 0
		goto b
	}
	d = at
	goto r
s:
	m.StepsLeft = b - 1
	aw = Fn6212(m, c, d, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	ax = m.G1
	if ax == F {
		s = c
		t = f
		u = l
		v = d
		w = F
		goto b
	}
	n = aw
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn5276(m)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(az == 0)
	goto v
w:
	if o == 0 {
		B = o
		r = 2338
		goto c
	}
	h = base.B2i32(c == 0)
	goto x
y:
	if h != 0 {
		i = c
		goto a
	}
	if c&3 != 0 {
		i = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 6 {
		i = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = aD
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn11009(m, p, 141)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = p
		t = n
		u = h
		v = d
		w = 2
		goto b
	}
	q = aF
	goto B
C:
	aI = base.B2i32(q == 0)
	if q == 0 {
		i = aI
		goto a
	}
	B = h
	r = 2339
	goto c
D:
	G = i
	goto E
F:
	H = 0
	m.StepsLeft = b - 1
	aL = Fn11070(m, z, 3169, H, H, r, n)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = r
		t = n
		u = B
		v = d
		w = 3
		goto b
	}
	goto G
H:
	I = d
	goto d
k:
	m.StepsLeft = b
	return J
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, C, R, S, k, y, T, U, V, W, X, Y int32
	var Z, aa, D, l, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, z int32
	var c, f, n, A, al, am, an, ao, ap, aq, ar, g, as, E, at, au int32
	var d, av, aw, F, ax, o, ay, az, p, aA, h, aB, aC, aD, q, aE int32
	var aF, aG, r, aH, aI, i, aJ, G, B, s, aK, H, aL, aM, aN, t int32
	var u, v, w, x, aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, I, aX int32
	var J, aY, aZ, a0, a1, a2, a3, a4, K, a5, a6, a7 int32
	_ = aL
	L = m.G1
	if L == 2 {
		goto e
	}
	k = l0
	y = l1
f:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto g
	}
	D = 0
h:
	if base.B2i32(T == 0)|base.B2i32(D == 0) != 0 {
		goto i
	}
	J = k
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = R
	y = S
	goto f
l:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	m.StepsLeft = b
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = aa
	goto h
i:
	l = 0
	ab = m.G1
	if ab == 2 {
		goto m
	}
	z = k
	c = y
	f = l
	n = l
	A = l
n:
	al = m.G1
	if al == 2 {
		goto o
	}
	g = l
p:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(g == E) != 0 {
		goto q
	}
	d = A
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	o = f
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	p = n
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	h = p
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	q = c
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	r = q
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	i = r
a:
	aJ = m.G1
	if aJ != 0 {
		goto D
	}
	G = 2340
E:
	B = h
	s = G
c:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G1
	if aX == 1 {
		goto l
	}
	J = I
	goto j
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = ag
	c = ak
	f = ah
	n = ai
	A = aj
	goto n
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = x
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	I = 0
	goto d
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = ar
	goto p
q:
	m.StepsLeft = b - 1
	at = Fn3995(m)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = c
		u = f
		v = n
		w = A
		x = 0
		goto b
	}
	d = at
	goto r
s:
	m.StepsLeft = b - 1
	aw = Fn6212(m, c, d, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	ax = m.G1
	if ax == F {
		t = c
		u = f
		v = n
		w = d
		x = F
		goto b
	}
	o = aw
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn5276(m)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(az == 0)
	goto v
w:
	if p == 0 {
		B = p
		s = 2338
		goto c
	}
	h = base.B2i32(c == 0)
	goto x
y:
	if h != 0 {
		i = c
		goto a
	}
	if c&3 != 0 {
		i = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 6 {
		i = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = aD
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn11009(m, q, 141)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		t = q
		u = o
		v = h
		w = d
		x = 2
		goto b
	}
	r = aF
	goto B
C:
	aI = base.B2i32(r == 0)
	if r == 0 {
		i = aI
		goto a
	}
	B = h
	s = 2339
	goto c
D:
	G = i
	goto E
F:
	H = 0
	m.StepsLeft = b - 1
	aL = Fn11070(m, z, 3169, H, H, s, o)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		t = s
		u = o
		v = B
		w = d
		x = 3
		goto b
	}
	goto G
H:
	I = d
	goto d
k:
	m.StepsLeft = b
	return J
}
func Fn4834(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, d, r, s, t, u, v, w int32
	var x, g, y, z, e, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	r = m.G1
	if r == 2 {
		goto d
	}
	g = 0
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	e = d
g:
	A = m.G1
	h = 0
	if base.B2i32(A == h)|base.B2i32(g == h) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	d = q
	goto c
i:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = x
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = z
	goto g
h:
	m.StepsLeft = b - 1
	Fn5698(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4857(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, e, t, u, v, w, x, y, z, h int32
	var A, c, d, f, B, C, D, E, i, F, g, G, j, H, I, J int32
	var K, L, N, O, k, P, Q, R, S, T int32
	l = m.G1
	if l == 2 {
		goto b
	}
	e = l1
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	g = e
g:
	G = m.G1
	j = 0
	if base.B2i32(G == j)|base.B2i32(h == j) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	e = s
	goto c
k:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + k
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + k
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	d = *(*int32)(unsafe.Add(a, uint32(c+76)))
	f = c + 48
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11123(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+228))) = f
	C = *(*int32)(unsafe.Add(a, uint32(d+16)))
	D = *(*int32)(unsafe.Add(a, uint32(C+36)))
	if D != d {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn9357(m)
	a = m.M
	b = m.StepsLeft
	if E <= 0 {
		goto a
	}
	i = c - -64
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F | 8
a:
	g = c
	goto g
h:
	m.StepsLeft = b - 1
	Fn4847(m, g)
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
func Fn4858(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, d, s, t, u, v, w, x, y, e int32
	var z, f, g, A, c, B, h, C, i, D, E, F, G, H, I, J int32
	var K, j, L, N, O, P, Q int32
	k = m.G1
	if k == 2 {
		goto a
	}
	d = l0
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	e = 0
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	c = d
f:
	B = m.G1
	h = 0
	if base.B2i32(B == h)|base.B2i32(e == h) != 0 {
		goto g
	}
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = r
	goto b
j:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + j
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + j
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = 8
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	A = *(*int32)(unsafe.Add(a, uint32(f+g)))
	c = A
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if C == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = m.G1
	if E == 1 {
		goto j
	}
	goto h
k:
	i = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = i
	*(*int32)(unsafe.Add(a, _consts[25])) = i
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, D)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn4870(m, f, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, g, x, y, h, e, z, A, B, C, D, E int32
	var F, i, G, H, c, I, j, J, K, L, N, O, k, P, Q, d int32
	var f, R, S, T, U, V, W, X, Y, l, Z, aa, n, ab, ac, ad int32
	var ae, af, ag, ah, o, ai, aj, ak, p, al, q, am, an, ao, ap, aq int32
	var ar, as, r, at, au, av int32
	s = m.G1
	if s == 2 {
		goto b
	}
	h = l0
	e = l1
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	i = 0
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	c = h
g:
	I = m.G1
	j = 0
	if base.B2i32(I == j)|base.B2i32(i == j) != 0 {
		goto h
	}
	q = c
i:
	am = m.G1
	if am == 0 {
		goto j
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
	h = x
	e = y
	goto c
k:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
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
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	c = H
	goto g
h:
	J = m.G1
	if J == 2 {
		goto l
	}
	d = e
	f = c
m:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto n
	}
	l = 0
o:
	if base.B2i32(R == 0)|base.B2i32(l == 0) != 0 {
		goto p
	}
	n = d
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = m.G1
	if al == 1 {
		goto k
	}
	q = p
	goto i
l:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = P
	f = Q
	goto m
s:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	p = 0
	goto a
n:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto o
p:
	m.StepsLeft = b - 1
	Z = Fn10673(m, d, f, 2)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto s
	}
	n = Z
	goto q
r:
	p = n
	goto a
j:
	m.StepsLeft = b
	return q
}
func Fn5015(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, d int32
	var z, f, A, B, e, C, g, D, h, i, E, F, G, H, I, j int32
	var J, K, L, N, O int32
	k = m.G1
	if k == 2 {
		goto c
	}
	c = l0
d:
	s = m.G1
	if s == 2 {
		goto e
	}
	d = 0
f:
	z = m.G1
	f = 0
	if base.B2i32(z == f)|base.B2i32(d == f) != 0 {
		goto g
	}
h:
	B = m.G1
	if B != 0 {
		goto i
	}
	e = c + 4
j:
	C = m.G1
	if base.B2i32(C == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto d
b:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + j
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + j
	m.StepsLeft = b
	return
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto f
g:
	m.StepsLeft = b - 1
	Fn5706(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		h = c
		i = 0
		goto b
	}
	goto h
i:
	e = c
	goto j
k:
	m.StepsLeft = b - 1
	Fn5706(m, e)
	a = m.M
	b = m.StepsLeft
	g = 1
	D = m.G1
	if D == g {
		h = e
		i = g
		goto b
	}
	goto a
	goto a
}
func Fn5067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, i, K, L, N, j, c, r, O, P, Q int32
	var R, S, T, U, s, V, W, f, X, g, Y, t, h, Z, k, d int32
	var u, v, w, x, l, y, z, A, n, B, C, aa, e, D, o, ab int32
	var E, ac, ad, ae, af, ag, ah, ai, aj, p, ak, al, am int32
	_ = ac
	q = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	j = l0
	c = l1
	r = q
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	s = q
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = r
i:
	ab = m.G1
	E = 0
	if base.B2i32(ab == E)|base.B2i32(s == E) != 0 {
		goto j
	}
c:
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = K
	c = L
	r = N
	goto e
k:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = U
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto l
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		e = g
		goto b
	}
	t = 3
	h = c + t
	if h&t == 0 {
		d = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		e = h
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
a:
	u = d - 5
	v = d - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	l = v + w
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = l
		goto m
	}
	A = x
	n = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa != 0 {
		A = C
		n = n + B
		goto n
	}
	e = C
b:
	D = e - c
o:
	o = D
	goto i
l:
	D = 0
	goto o
j:
	m.StepsLeft = b - 1
	ac = Fn9549(m, j, c, o)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto k
	}
	goto c
	goto c
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, d, x, y, z, e, f, g, A, B, C, D int32
	var E, F, G, H, o, I, J, K, L, N, h, O, P, Q, c, i int32
	var j, R, S, T, U, V, W, X, k, Y, p, Z, aa, ab, q, ac int32
	var ad, r, ae, af, ag, ah, ai, aj, l, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, n, av, aw, ax int32
	_ = ab
	s = m.G1
	if s == 2 {
		goto c
	}
	e = l0
	f = l1
	g = l2
d:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(A == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = x
	f = y
	g = z
	goto d
j:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return 0
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto f
g:
	I = m.G1
	if I == 2 {
		goto k
	}
	c = g
	i = e
	j = f
l:
	R = m.G1
	if R == 2 {
		goto m
	}
	k = 0
n:
	Y = m.G1
	p = 0
	if base.B2i32(Y == p)|base.B2i32(k == p) != 0 {
		goto o
	}
p:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	ad = m.G1
	if ad == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	an = m.G1
	if an == 1 {
		goto j
	}
	goto h
k:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = O
	i = P
	j = Q
	goto l
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	goto a
m:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	k = X
	goto n
o:
	m.StepsLeft = b - 1
	Fn10689(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		r = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	ab = Fn10693(m, c, i, j)
	a = m.M
	b = m.StepsLeft
	q = 1
	ac = m.G1
	if ac == q {
		r = q
		goto b
	}
	goto r
i:
	m.StepsLeft = b
	return 0
}
func Fn5197(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, f, P, Q, R, S, T, U, V, g int32
	var W, r, h, X, Y, Z, aa, ab, i, ac, ad, ae, c, s, t, af int32
	var ag, ah, ai, aj, ak, al, j, am, an, u, ao, ap, aq, d, e, ar int32
	var k, l, as, v, at, au, n, av, aw, w, ax, x, ay, y, z, az int32
	var aA, aB, aC, aD, aE, o, aF, aG, aH, A, aI, p, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, aX, aY, B, aZ, a0 int32
	var a1, a2, a3, a4, a5, C, a6, a7, a8, a9, ba, D, bb, bc, E, F int32
	var bd, be, bf, bg, bh, G, bi, bj, bk, bl, bm int32
	H = m.G1
	if H == 2 {
		goto d
	}
	f = l0
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	g = 0
g:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(g == r) != 0 {
		goto h
	}
	p = f
i:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + G
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = E
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + G
	m.StepsLeft = b
	return
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto g
h:
	h = 0
	X = m.G1
	if X == 2 {
		goto m
	}
	c = f
	s = h
	t = h
n:
	af = m.G1
	if af == 2 {
		goto o
	}
	j = h
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	d = s
	e = t
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	l = c
t:
	as = m.G1
	v = 0
	if base.B2i32(as == v)|base.B2i32(j == v) != 0 {
		goto u
	}
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	n = l
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	x = e
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		E = f
		F = 0
		goto a
	}
	p = A
	goto i
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = ac
	s = ae
	t = ad
	goto n
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	A = 0
	goto b
o:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	j = al
	goto p
q:
	an = m.G0
	u = an - 16
	m.G0 = u
	m.StepsLeft = b - 1
	ao = Fn5332(m)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	aq = Fn5332(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	d = u
	e = ap
	goto r
s:
	if e != 0 {
		n = c
		goto x
	}
	if c != 0 {
		goto B
	}
	k = 25404393
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = k
	goto t
B:
	k = c
	goto C
u:
	m.StepsLeft = b - 1
	Fn5096(m, 25342513, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		y = l
		z = 0
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	aw = Fn5192(m, e, n)
	a = m.M
	b = m.StepsLeft
	w = 1
	ax = m.G1
	if ax == w {
		y = n
		z = w
		goto c
	}
	x = aw
	goto z
A:
	m.G0 = d + 16
	A = x
	goto b
j:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	q = p
E:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto F
	}
	B = 0
G:
	if base.B2i32(aR == 0)|base.B2i32(B == 0) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
K:
	D = 1
	bb = m.G1
	if bb == D {
		E = p
		F = D
		goto a
	}
	goto k
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto E
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + C
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + C
	goto K
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	B = aY
	goto G
H:
	m.StepsLeft = b - 1
	Fn5264(m, q, 6, 10)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5199(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, d int32
	var C, g, D, E, e, F, G, H, I, J, K, L, N, f, O, P int32
	var Q, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac, i, ad int32
	var ae, af, ag, ah, j, ai, aj, k, l, ak, al, am, an, ao, n, ap int32
	var aq, ar, as, at int32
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
	d = 0
e:
	C = m.G1
	g = 0
	if base.B2i32(C == g)|base.B2i32(d == g) != 0 {
		goto f
	}
	e = c
g:
	F = m.G1
	if base.B2i32(F == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	m.StepsLeft = b
	return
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
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + n
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + n
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto e
f:
	m.StepsLeft = b - 1
	D = Fn5200(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		k = c
		l = 0
		goto a
	}
	e = D
	goto g
h:
	G = m.G1
	if G == 2 {
		goto k
	}
	f = e
l:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto m
	}
	h = 0
n:
	if base.B2i32(O == 0)|base.B2i32(h == 0) != 0 {
		goto o
	}
p:
	X = m.G1
	if X == 0 {
		goto q
	}
r:
	j = 1
	ai = m.G1
	if ai == j {
		k = e
		l = j
		goto a
	}
	goto i
k:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto l
s:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + i
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + i
	goto r
m:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto n
o:
	m.StepsLeft = b - 1
	Fn5264(m, f, 6, 10)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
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
func Fn5218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, e, w, x, y, z, A, B, C, f int32
	var D, E, g, F, G, c, H, h, I, J, K, L, N, O, P, d int32
	var Q, R, S, T, U, V, W, X, i, Y, Z, j, aa, ab, ac, ad int32
	var ae, af, k, ag, ah, ai, aj, ak, l, al, n, am, an, ao, ap, aq int32
	var ar, o, as, at, au, av, aw int32
	p = m.G1
	if p == 2 {
		goto b
	}
	e = l0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	f = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	c = e
g:
	H = m.G1
	h = 0
	if base.B2i32(H == h)|base.B2i32(f == h) != 0 {
		goto h
	}
	n = c
i:
	am = m.G1
	if am == 0 {
		goto j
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
	e = v
	goto c
k:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + o
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + o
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
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = 16
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	G = *(*int32)(unsafe.Add(a, uint32(F-g)))
	c = G
	goto g
h:
	I = m.G1
	if I == 2 {
		goto l
	}
	d = c
m:
	Q = m.G1
	R = m.G1
	if R == 2 {
		goto n
	}
	i = 0
o:
	if base.B2i32(Q == 0)|base.B2i32(i == 0) != 0 {
		goto p
	}
	j = d
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = m.G1
	if al == 1 {
		goto k
	}
	n = l
	goto i
l:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto m
s:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + k
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + k
	l = 0
	goto a
n:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i = X
	goto o
p:
	m.StepsLeft = b - 1
	Y = Fn7652(m, d, 20, 25239057, 3393)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	j = Y
	goto q
r:
	l = j
	goto a
j:
	m.StepsLeft = b
	return n
}
func Fn5257(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, c, N, O, P, Q, R, S, T, e int32
	var U, p, f, V, W, X, Y, Z, g, aa, ab, ac, d, q, r, ad int32
	var ae, af, ag, ah, ai, aj, s, ak, al, h, t, i, j, am, u, an int32
	var ao, v, ap, aq, ar, as, at, au, av, k, aw, ax, ay, w, az, l int32
	var aA, aB, aC, aD, aE, aF, aG, aH, n, aI, aJ, aK, aL, aM, aN, aO int32
	var o, aP, aQ, x, aR, aS, y, aT, aU, z, aV, aW, aX, aY, aZ, A int32
	var a0, a1, a2, a3, a4, B, a5, a6, C, D, a7, a8, a9, ba, bb, E int32
	var bc, bd, be, bf, bg int32
	F = m.G1
	if F == 2 {
		goto d
	}
	c = l0
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	e = 0
g:
	U = m.G1
	p = 0
	if base.B2i32(U == p)|base.B2i32(e == p) != 0 {
		goto h
	}
	l = c
i:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	c = L
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = D
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + E
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + E
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto g
h:
	f = 0
	V = m.G1
	if V == 2 {
		goto m
	}
	d = c
	q = f
	r = f
n:
	ad = m.G1
	if ad == 2 {
		goto o
	}
	s = f
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	i = q
	j = r
r:
	am = m.G1
	u = 0
	if base.B2i32(am == u)|base.B2i32(s == u) != 0 {
		goto s
	}
	v = d
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		C = c
		D = 0
		goto a
	}
	l = w
	goto i
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aa
	q = ac
	r = ab
	goto n
v:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	w = 0
	goto b
o:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto p
q:
	al = m.G0
	h = al - 16
	m.G0 = h
	m.StepsLeft = b - 1
	t = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	i = t
	j = h
	goto r
s:
	m.StepsLeft = b - 1
	an = Fn5255(m, i, d)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto v
	}
	v = an
	goto t
u:
	m.G0 = j + 16
	w = v
	goto b
j:
	aB = m.G1
	if aB == 2 {
		goto w
	}
	n = l
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	o = 0
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	aQ = m.G1
	x = 0
	if base.B2i32(aQ == x)|base.B2i32(o == x) != 0 {
		goto C
	}
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
H:
	B = 1
	a5 = m.G1
	if a5 == B {
		C = l
		D = B
		goto a
	}
	goto k
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = aH
	goto x
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = z
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + A
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + A
	goto H
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	o = aO
	goto z
A:
	m.StepsLeft = b - 1
	Fn12571(m)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn12650(m)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		z = 0
		goto c
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn12449(m, n)
	a = m.M
	b = m.StepsLeft
	y = 1
	aT = m.G1
	if aT == y {
		z = y
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5263(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var n, o, h, i, d, f, p, q, j, r, s, g, e, t, k, b int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = n + o<<2
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(i) < uint32(h) {
		goto d
	}
e:
	b = 0
a:
	if b != 0 {
		goto f
	}
	l = l0 + 76
g:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c
	return u
d:
	d = i
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+16)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p&128 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(q+j)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+84))))
	switch s&31 - j {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	k = d + 28
	if uint32(k) < uint32(h) {
		d = k
		goto h
	}
	goto e
j:
	g = f - 12
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t&31 == 26 {
		goto b
	}
	b = g
	goto a
i:
	b = f - 12
	goto a
c:
	if e&1 == 0 {
		b = g
		goto a
	}
	goto b
f:
	l = b
	goto g
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10633(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10634(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn4014(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn5471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, i, K, L, N, j, c, r, O, P, Q int32
	var R, S, T, U, s, V, W, f, X, g, Y, t, h, Z, k, d int32
	var u, v, w, x, l, y, z, A, n, B, C, aa, e, D, o, ab int32
	var E, ac, ad, ae, af, ag, ah, ai, aj, p, ak, al, am int32
	_ = ac
	q = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	j = l0
	c = l1
	r = q
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	s = q
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = r
i:
	ab = m.G1
	E = 0
	if base.B2i32(ab == E)|base.B2i32(s == E) != 0 {
		goto j
	}
c:
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = K
	c = L
	r = N
	goto e
k:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = U
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto l
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		e = g
		goto b
	}
	t = 3
	h = c + t
	if h&t == 0 {
		d = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		e = h
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
a:
	u = d - 5
	v = d - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	l = v + w
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = l
		goto m
	}
	A = x
	n = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa != 0 {
		A = C
		n = n + B
		goto n
	}
	e = C
b:
	D = e - c
o:
	o = D
	goto i
l:
	D = 0
	goto o
j:
	m.StepsLeft = b - 1
	ac = Fn9549(m, j, c, o)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto k
	}
	goto c
	goto c
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, A, B, g, C, h, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5582(m, d, 4)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	g = A
	goto f
g:
	h = 0
	if h <= g {
		goto i
	}
	i = h
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn5476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, A, B, g, C, h, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5583(m, d, 4)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	g = A
	goto f
g:
	h = 0
	if h <= g {
		goto i
	}
	i = h
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, A, B, g, C, h, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5582(m, d, 2)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	g = A
	goto f
g:
	h = 0
	if h <= g {
		goto i
	}
	i = h
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn5479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, A, B, g, C, h, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn5583(m, d, 2)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	g = A
	goto f
g:
	h = 0
	if h <= g {
		goto i
	}
	i = h
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn5481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, e, r, s, c, d, t, u, v, w, x, y int32
	var z, A, f, g, B, C, h, D, i, j, E, F, G, H, I, J int32
	var k, K, L, N int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(t == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	D = m.G1
	if D == 0 {
		goto g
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
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = r
	d = s
	goto b
h:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 8
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = A
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	B = Fn5582(m, d, g)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == g {
		goto h
	}
	h = B
	goto f
g:
	i = 0
	if i <= h {
		goto i
	}
	j = i
j:
	m.StepsLeft = b
	return j
i:
	j = 6
	goto j
}
func Fn5482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, e, r, s, c, d, t, u, v, w, x, y int32
	var z, A, f, g, B, C, h, D, i, j, E, F, G, H, I, J int32
	var k, K, L, N int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(t == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	D = m.G1
	if D == 0 {
		goto g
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
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = r
	d = s
	goto b
h:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 8
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = A
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	B = Fn5583(m, d, g)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == g {
		goto h
	}
	h = B
	goto f
g:
	i = 0
	if i <= h {
		goto i
	}
	j = i
j:
	m.StepsLeft = b
	return j
i:
	j = 6
	goto j
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn5585(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn5585(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn5510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, f, u, v, g, d, w, x, y, z, A, B int32
	var C, h, D, i, j, k, E, F, e, c, G, l, H, I, n, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto b
	}
	g = l0
	d = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	h = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	c = g
g:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(h == l) != 0 {
		goto h
	}
	n = c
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
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = u
	d = v
	goto c
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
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
	h = C
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	if j < i {
		e = i
		goto a
	}
	k = j & 16777215
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if E <= k {
		e = 0
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[33])))
	e = F
a:
	c = e
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5438(m, d, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto k
	}
	n = H
	goto i
j:
	m.StepsLeft = b
	return n
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn5457(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn5671(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, f, h, g, i, q, c, r, d, s, t, j, u, v, w int32
	var x, k, y, l, z, n, o, A, B, C, e int32
	b = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	if l0 == b {
		e = b
		goto a
	}
	if l0&3 != 0 {
		e = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	if h == 0 {
		goto c
	}
	c = h
d:
	if c != 0 {
		goto e
	}
f:
	d = c
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 1 {
		goto g
	}
h:
	if d == 0 {
		goto i
	}
	k = d + 328
j:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = y
k:
	n = l
l:
	o = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if A == o {
		e = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	e = base.B2i32(n != C)
a:
	m.G0 = f + 16
	return e
m:
	z = *(*int32)(unsafe.Add(a, uint32(c+328)))
	n = z
	goto l
c:
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		d = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if i == 0 {
		d = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c = q
	goto d
e:
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	if r == 0 {
		goto m
	}
	goto f
g:
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	j = t + 616
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		k = j
		goto j
	}
	goto h
i:
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v+32)))
	x = *(*int32)(unsafe.Add(a, uint32(w+328)))
	l = x
	goto k
}
func Fn5693(m *base.Module, l0 int32) int32 {
	c := m.M
	var k, f, l, a, b, n, g, h, e, i, j, d int32
	k = *(*int32)(unsafe.Add(c, uint32(l0+108)))
	if uint32(k) < 4 {
		d = -1
		goto a
	}
	f = l0 + 104
	l = m.G0
	*(*int32)(unsafe.Add(c, uint32(f))) = l - 4
	a = *(*int32)(unsafe.Add(c, uint32(f)))
	b = *(*int32)(unsafe.Add(c, uint32(l0+100)))
	n = base.B2i32(uint32(b) <= uint32(a))
	if n == 0 {
		goto b
	}
	g = (a-b)>>2 + 1
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0+108)))
	e = int32(uint32(h) >> 2)
	if e != 0 {
		goto d
	}
e:
	if uint32(b) <= uint32(a) {
		goto f
	}
	j = (b - a) >> 2
g:
	d = (e + 1073739776 - j) << 2
a:
	return d
b:
	g = (b - a) >> 2
	goto c
d:
	i = 0
	if uint32(h) < 8196 {
		d = i
		goto a
	}
	if uint32(e-2048) < uint32(g) {
		d = i
		goto a
	}
	goto e
f:
	j = (a-b)>>2 + 1
	goto g
}
func Fn5724(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, o, B, C, g, c, D, E, F, G, H, I int32
	var J, p, K, L, N, q, r, O, P, Q, R, S, e, T, U, V int32
	var W, h, i, j, s, X, Y, Z, aa, ab, ac, ad, t, ae, af, d int32
	var k, l, ag, u, n, ah, ai, aj, ak, al, am, an, ao, ap, f, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, v, aA, aB, aC int32
	_ = ah
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	c = l1
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	p = 0
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(p == q) != 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = B
	c = C
	goto d
j:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto f
g:
	if c == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if L == 0 {
		goto a
	}
	goto h
i:
	r = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	h = c
	i = 2831
	j = g
	s = r
l:
	X = m.G1
	if X == 2 {
		goto m
	}
	t = r
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	k = i
	l = s
p:
	ag = m.G1
	u = 0
	if base.B2i32(ag == u)|base.B2i32(t == u) != 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = m.G1
	if at == 1 {
		goto j
	}
	goto a
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = T
	i = U
	j = V
	s = W
	goto l
t:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	goto b
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = ad
	goto n
o:
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = d + 8
	l = d
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ah = Fn9434(m, h, 4453, n, k, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto b
}
func Fn5726(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, o, B, C, g, c, D, E, F, G, H, I int32
	var J, p, K, L, N, q, r, O, P, Q, R, S, e, T, U, V int32
	var W, h, i, j, s, X, Y, Z, aa, ab, ac, ad, t, ae, af, d int32
	var k, l, ag, u, n, ah, ai, aj, ak, al, am, an, ao, ap, f, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, v, aA, aB, aC int32
	_ = ah
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	c = l1
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	p = 0
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(p == q) != 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = B
	c = C
	goto d
j:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto f
g:
	if c == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if L == 0 {
		goto a
	}
	goto h
i:
	r = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	h = c
	i = 2832
	j = g
	s = r
l:
	X = m.G1
	if X == 2 {
		goto m
	}
	t = r
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	k = i
	l = s
p:
	ag = m.G1
	u = 0
	if base.B2i32(ag == u)|base.B2i32(t == u) != 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = m.G1
	if at == 1 {
		goto j
	}
	goto a
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = T
	i = U
	j = V
	s = W
	goto l
t:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	goto b
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = ad
	goto n
o:
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = d + 8
	l = d
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ah = Fn9434(m, h, 4453, n, k, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto b
}
func Fn5808(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 1
	m.StepsLeft = b - 1
	Fn5804(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == i {
		goto g
	}
	goto a
	goto a
}
func Fn5827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn5825(m, c, d, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, e, g, f, h, t, b, u, c, v, w, i, x, y, z int32
	var A, j, B, k, C, l, n, o, p, D, E, q, F, r int32
	d = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if v == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B
j:
	l = k
k:
	n = 16
	o = l + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	D = p & 65519
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(D)
	if p&n != 0 {
		goto l
	}
	r = 0
m:
	m.G0 = e + 16
	return r
n:
	C = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = C
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = t
	goto c
d:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u == 0 {
		goto n
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	i = w + 616
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		j = i
		goto i
	}
	goto g
h:
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, uint32(y+32)))
	A = *(*int32)(unsafe.Add(a, uint32(z+328)))
	k = A
	goto j
l:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	q = E + 608
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F - 1
	r = 6
	goto m
}
func Fn5861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, d, q, r, s, t, u, v, w, e int32
	var x, y, z, A, c, B, f, C, D, g, E, F, G, H, I, J int32
	var h, K, L, N, O, P int32
	i = m.G1
	if i == 2 {
		goto a
	}
	d = l0
b:
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	x = m.G1
	if x == 0 {
		goto e
	}
	c = d
f:
	B = m.G1
	f = 0
	if base.B2i32(B == f)|base.B2i32(e == f) != 0 {
		goto g
	}
	g = c
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = p
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + h
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + h
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = *(*int32)(unsafe.Add(a, uint32(y+16)))
	A = *(*int32)(unsafe.Add(a, uint32(z-12)))
	c = A
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn5791(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto j
	}
	g = C
	goto h
i:
	m.StepsLeft = b
	return g
}
func Fn5862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, g, e, s, t, h, i, f, j, u, b, v, c, w, x int32
	var k, y, z, A, B, l, C, n, D, o, p, E, q, F int32
	d = 0
	r = m.G0
	g = 16
	e = r - g
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(s+g)))
	h = *(*int32)(unsafe.Add(a, uint32(t-12)))
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i == d {
		goto b
	}
	b = i
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if w == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	l = c + 328
i:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = C
j:
	o = n
k:
	p = o + 16
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if h&-3 != 0 {
		goto l
	}
	q = 0
m:
	F = E&49151 | q
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(F)
	m.G0 = e + 16
	return h
n:
	D = *(*int32)(unsafe.Add(a, uint32(b+328)))
	o = D
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if j == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+12)))
	b = u
	goto c
d:
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	if v == 0 {
		goto n
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	k = x + 616
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y != 0 {
		l = k
		goto i
	}
	goto g
h:
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	A = *(*int32)(unsafe.Add(a, uint32(z+32)))
	B = *(*int32)(unsafe.Add(a, uint32(A+328)))
	n = B
	goto j
l:
	q = 16384
	goto m
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, d, C, D, E, e, f, o, F, G, H, I int32
	var J, K, L, p, N, O, g, P, q, Q, R, S, T, U, h, V int32
	var W, X, r, c, i, Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah int32
	var j, ai, t, k, aj, u, ak, al, am, an, v, w, ao, ap, aq, ar int32
	var as, at, l, au, av, aw, ax, ay, az, aA, aB, aC, aD, n, aE, aF int32
	var aG int32
	x = m.G1
	if x == 2 {
		goto c
	}
	e = l0
	f = l1
	o = l2
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	p = 0
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	g = o
h:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = C
	f = D
	o = E
	goto d
k:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	p = L
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = O
	goto h
i:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	r = g
	c = e
	i = f
m:
	Y = m.G1
	if Y == 2 {
		goto n
	}
	s = 0
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	j = r
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	k = j
s:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(s == u) != 0 {
		goto t
	}
a:
	al = m.G1
	if al == 0 {
		goto u
	}
b:
	ax = m.G1
	if ax == 1 {
		goto k
	}
	goto j
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = V
	c = W
	i = X
	goto m
v:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	goto b
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = ae
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn10016(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+78))))
	j = ah & 2
	goto q
r:
	if j != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if t == 0 {
		goto a
	}
	k = t
	goto s
t:
	m.StepsLeft = b - 1
	Fn6223(m, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto v
	}
	goto a
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+77))))
	if am == 1 {
		goto w
	}
x:
	if i == 0 {
		goto y
	}
z:
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(c+36)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+72))))
	if v == 65535 {
		goto A
	}
	w = v<<2 + 4
B:
	m.StepsLeft = b - 1
	Fn5830(m, an, w)
	a = m.M
	b = m.StepsLeft
	goto x
A:
	w = 262140
	goto B
y:
	m.StepsLeft = b - 1
	Fn5830(m, c, 80)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, o, B, C, d, e, D, E, F, G, H, I int32
	var J, p, K, L, q, r, N, O, P, Q, R, f, S, T, U, V int32
	var h, i, j, s, W, X, Y, Z, aa, ab, ac, t, ad, ae, c, k int32
	var l, af, u, n, ag, ah, ai, aj, ak, al, am, an, ao, g, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, v, az, aA, aB int32
	_ = ag
	w = m.G1
	if w == 2 {
		goto b
	}
	d = l0
	e = l1
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	p = 0
e:
	K = m.G1
	if K == 0 {
		goto f
	}
g:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(p == q) != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = B
	e = C
	goto c
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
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
	p = J
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	goto g
h:
	r = 0
	N = m.G1
	if N == 2 {
		goto k
	}
	h = d
	i = 2885
	j = e
	s = r
l:
	W = m.G1
	if W == 2 {
		goto m
	}
	t = r
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	k = i
	l = s
p:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(t == u) != 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto j
	}
	goto i
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = S
	i = T
	j = U
	s = V
	goto l
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	goto a
m:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = ac
	goto n
o:
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ag = Fn9434(m, h, 4453, n, k, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn5965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var f, x, y, d, z, e, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	d = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn5964(m, c, 2908)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	d = x
	goto f
g:
	e = 1
	m.StepsLeft = b
	return (d&1073741823|int32(uint32(d)>>(uint(e)%32))&1073741824)<<(uint(e)%32) | e
}
func Fn5983(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai, aj, ak, al, am int32
	var x, an, ao, i, ap, y, j, aq, ar, as, at, au, d, av, aw, ax int32
	var ay, az, aA, e, k, l, z, A, B, aB, aC, aD, aE, aF, aG, aH int32
	var q, aI, aJ, n, C, D, aK, aL, aM, o, h, r, aN, E, F, aO int32
	var aP, c, aQ, aR, G, f, s, p, t, aS, H, I, J, K, aT, L int32
	var N, O, P, Q, aU, R, aV, aW, S, T, U, V, W, aX, aY, aZ int32
	var a0, a1, a2, g, a3, a4, a5, X, a6, u, a7, a8, a9, ba, bb, bc int32
	var Y, bd, be, bf, bg, bh int32
	v = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	w = v
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = v
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	i = w
i:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(x == y) != 0 {
		goto j
	}
	u = i
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
m:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + Y
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = i
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + Y
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	ao = *(*int32)(unsafe.Add(a, _consts[37]))
	i = ao
	goto i
j:
	j = 0
	aq = m.G1
	if aq == 2 {
		goto n
	}
	e = i
	k = 8
	l = 40
	z = j
	A = j
	B = j
o:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	q = j
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	o = z
	h = A
	r = B
s:
	aN = m.G1
	E = 0
	if base.B2i32(aN == E)|base.B2i32(q == E) != 0 {
		goto t
	}
	c = l
u:
	aQ = m.G1
	aR = m.G1
	if aR != 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		s = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		s = f
		goto a
	}
	if f&127002 == 53274 {
		s = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	I = f
	J = G
	K = h
w:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	L = I
	N = J
	O = K
	P = base.B2i32(aT&64 == 0)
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
	aW = m.G1
	if aW == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		goto m
	}
	u = X
	goto k
n:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = av
	k = aA
	l = aw
	z = ax
	A = ay
	B = az
	goto o
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = W
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 24
	X = 0
	goto b
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	q = aH
	goto q
r:
	aJ = m.G0
	n = aJ - 16
	m.G0 = n
	m.StepsLeft = b - 1
	C = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	D = 12
	aK = *(*int32)(unsafe.Add(a, uint32(C+28)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+D)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+328)))
	o = n
	h = aM
	r = n + D
	goto s
t:
	F = 1
	m.StepsLeft = b - 1
	aO = Fn5629(m, h, e, k, F, l, r)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == F {
		S = e
		T = k
		U = l
		V = h
		W = 0
		goto c
	}
	c = aO
	goto u
v:
	L = e
	N = k
	O = h
	P = e
	goto x
a:
	p = int32(uint32(G-12) >> 2)
	t = 127
	aS = base.B2i32(uint32(p) < uint32(t))
	if uint32(p) < uint32(t) {
		goto D
	}
	H = t
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H<<19 | 1610612736
	I = s
	J = p
	K = aS
	goto w
D:
	H = p
	goto E
y:
	Q = aQ
	goto z
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
G:
	goto B
F:
	m.StepsLeft = b - 1
	Fn5630(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aV = m.G1
	if aV == R {
		S = L
		T = N
		U = c
		V = O
		W = R
		goto c
	}
	goto G
C:
	m.G0 = o + 16
	X = c
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(u+12))) = 2
	m.StepsLeft = b
	return u
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn6003(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn6033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, g, A, B, h, C, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	A = Fn6003(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	h = A
	goto f
g:
	if h != 0 {
		goto i
	}
	i = 0
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, p, q, d, e, f, r, s, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, g, I int32
	var J, K int32
	_ = z
	i = m.G1
	if i == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(r == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = o
	e = p
	f = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn6020(m, f, d, e)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn6155(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn6071(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn6155(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = d
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn6182(m, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn6124(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, d, t, u, v, w, x, y, z, e int32
	var A, f, B, C, c, D, E, g, F, h, G, i, j, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto b
	}
	d = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	A = m.G1
	f = 0
	if base.B2i32(A == f)|base.B2i32(e == f) != 0 {
		goto f
	}
	c = d
g:
	D = m.G1
	if base.B2i32(D == 0)|base.B2i32(e == 1) != 0 {
		goto h
	}
	h = c
i:
	G = m.G1
	if G == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = s
	goto c
a:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	m.StepsLeft = b
	return 0
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto e
f:
	m.StepsLeft = b - 1
	B = Fn6058(m)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		i = d
		j = 0
		goto a
	}
	c = B
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn6014(m, c)
	a = m.M
	b = m.StepsLeft
	g = 1
	F = m.G1
	if F == g {
		i = c
		j = g
		goto a
	}
	h = E
	goto i
j:
	m.StepsLeft = b
	return h
}
func Fn6130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, d, t, u, v, w, x, y, z, e int32
	var A, f, B, C, c, D, E, g, F, h, G, i, j, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto b
	}
	d = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	A = m.G1
	f = 0
	if base.B2i32(A == f)|base.B2i32(e == f) != 0 {
		goto f
	}
	c = d
g:
	D = m.G1
	if base.B2i32(D == 0)|base.B2i32(e == 1) != 0 {
		goto h
	}
	h = c
i:
	G = m.G1
	if G == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = s
	goto c
a:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	m.StepsLeft = b
	return 0
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto e
f:
	m.StepsLeft = b - 1
	B = Fn6058(m)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		i = d
		j = 0
		goto a
	}
	c = B
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn6093(m, c)
	a = m.M
	b = m.StepsLeft
	g = 1
	F = m.G1
	if F == g {
		i = c
		j = g
		goto a
	}
	h = E
	goto i
j:
	m.StepsLeft = b
	return h
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, p, q, d, e, f, r, s, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, g, I int32
	var J, K int32
	_ = z
	i = m.G1
	if i == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(r == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = o
	e = p
	f = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn6020(m, f, e, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, X, Y, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, aj, ak int32
	var E, al, am, F, an, ao, B, ap, G, e, aq, ar, as, at, au, f int32
	var av, aw, ax, ay, az, g, H, I, J, o, aA, aB, aC, aD, aE, aF int32
	var aG, h, aH, K, L, p, i, d, aI, aJ, q, aK, N, O, aL, aM int32
	var c, aN, aO, r, aP, aQ, P, aR, j, aS, Q, aT, k, s, t, aU int32
	var u, aV, aW, aX, C, aY, aZ, a0, R, a1, a2, S, T, U, V, a3 int32
	var v, w, x, y, z, A, a4, a5, a6, a7, a8, a9, l, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, W, bk, bl, bm, bn, bo int32
	D = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	n = l0
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	E = D
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	F = D
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	B = n
k:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(E == G) != 0 {
		goto l
	}
c:
	be = m.G1
	if be == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto e
n:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + W
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = B
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + W
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	E = ak
	goto g
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	F = base.B2i32(am != 1)
	goto i
j:
	if F != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	B = ao
	goto k
l:
	e = 0
	aq = m.G1
	if aq == 2 {
		goto o
	}
	g = B
	H = e
	I = e
	J = e
	o = e
p:
	aA = m.G1
	if aA == 2 {
		goto q
	}
	h = e
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	p = H
	i = I
	d = J
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	q = g
v:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(h == N) != 0 {
		goto w
	}
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	c = q
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	r = p
B:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	j = r
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	k = i
	s = d
	t = o
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	u = j
H:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	aX = m.G1
	if aX == 0 {
		goto b
	}
	C = u
K:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	R = C
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	S = R
O:
	T = c
	U = S
	V = s
P:
	a3 = m.G1
	if a3 == 0 {
		goto Q
	}
b:
	bd = m.G1
	if bd == 1 {
		goto n
	}
	goto c
o:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = av
	H = az
	I = aw
	J = ax
	o = ay
	goto p
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = A
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	goto b
q:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	h = aG
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = int32(uint32(K) >> 25)
	p = K
	i = base.B2i32(L == 127)
	d = L
	goto t
u:
	if i != 0 {
		c = g
		goto z
	}
	if d != 0 {
		T = g
		U = p
		V = d
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	q = aJ
	goto v
w:
	O = 0
	m.StepsLeft = b - 1
	Fn5066(m, q, 25172166, O)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		v = q
		w = p
		x = i
		y = d
		z = o
		A = O
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	r = aO
	goto B
C:
	m.StepsLeft = b - 1
	aQ = Fn10676(m, c, r)
	a = m.M
	b = m.StepsLeft
	P = 1
	aR = m.G1
	if aR == P {
		v = c
		w = r
		x = i
		y = d
		z = o
		A = P
		goto a
	}
	j = aQ
	goto D
E:
	Q = j >> 1
	aT = *(*int32)(unsafe.Add(a, _consts[39]))
	k = aT
	s = Q
	t = base.B2i32(uint32(Q) < 128)
	goto F
G:
	if t != 0 {
		C = j
		goto K
	}
	u = j | 1 - 2
	goto H
I:
	m.StepsLeft = b - 1
	Fn10697(m, c, k, u)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = c
		w = u
		x = k
		y = s
		z = t
		A = 2
		goto a
	}
	goto J
L:
	m.StepsLeft = b - 1
	aZ = Fn10678(m, c, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = c
		w = C
		x = k
		y = s
		z = t
		A = 3
		goto a
	}
	R = aZ
	goto M
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	S = a2
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(T))) = U&33554431 | V<<25 - 33554432
	goto b
m:
	m.StepsLeft = b
	return 2
}
func Fn6171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn6195(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return base.B2i32(g&-3 == 0)
}
func Fn6207(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, w, x, c, y, z, A, B, C, D, E int32
	var g, F, G, h, H, i, j, I, J, K, L, N, k, O, P, e int32
	var d, Q, R, S, T, U, V, W, l, X, Y, n, Z, o, aa, ab int32
	var ac, ad, ae, af, ag, ah, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, q, au, av, aw, ax, ay int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	g = f
d:
	F = m.G1
	G = m.G1
	if G != 0 {
		goto e
	}
	h = base.B2i32(uint32(c) < 17)
f:
	if base.B2i32(F == 0)&h == 0 {
		goto g
	}
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = x
	goto b
j:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + q
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + q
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
	g = E
	goto d
e:
	h = f
	goto f
g:
	H = m.G1
	i = 0
	if base.B2i32(H == i)|base.B2i32(g == i) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	goto h
k:
	j = 0
	I = m.G1
	if I == 2 {
		goto n
	}
	e = 25272728
	d = j
o:
	Q = m.G1
	if Q == 2 {
		goto p
	}
	l = j
q:
	X = m.G1
	if X == 0 {
		goto r
	}
s:
	Z = m.G1
	o = 0
	if base.B2i32(Z == o)|base.B2i32(l == o) != 0 {
		goto t
	}
u:
	ab = m.G1
	if ab == 0 {
		goto v
	}
w:
	al = m.G1
	if al == 1 {
		goto j
	}
	goto l
n:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = O
	d = P
	goto o
x:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	goto w
p:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto q
r:
	Y = m.G0
	n = Y - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	goto s
t:
	m.StepsLeft = b - 1
	Fn5094(m, e, d)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5097(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[41])))
	m.StepsLeft = b
	return ao
}
func Fn6271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, a7, a8, a9, ba, bb, bc, C, bd, be, bf, bg, bh, bi, bj, ab int32
	var bk, ac, q, bl, ad, r, bm, bn, bo, bp, bq, s, br, bs, bt, bu int32
	var c, ae, f, af, bv, bw, bx, by, bz, bA, bB, D, bC, g, e, bD int32
	var bE, ag, ah, E, k, l, bF, t, F, G, bG, ai, bH, bI, aj, bJ int32
	var ak, H, bK, al, am, I, u, J, K, bL, n, v, w, x, bM, an int32
	var bN, bO, ao, ap, aq, ar, as, bP, bQ, bR, bS, bT, bU, y, bV, bW int32
	var bX, at, bY, L, bZ, au, N, o, av, aw, O, ax, b0, ay, az, P int32
	var Q, aA, aB, R, b1, aC, aD, S, T, z, aE, aF, aG, aH, aI, h int32
	var aJ, b2, d, b3, b4, b5, b6, b7, aK, b8, b9, ca, cb, cc, cd, U int32
	var V, aL, aM, aN, W, aO, ce, aP, cf, cg, aQ, aR, i, X, A, aS int32
	var aT, aU, aV, aW, j, aX, ch, p, ci, cj, ck, aY, cl, cm, cn, co int32
	var Y, Z, aZ, a0, a1, aa, a2, cp, cq, a3, a4, B, cr, cs, ct, cu int32
	var cv, a5, cw, cx, cy, cz, cA int32
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	C = l0
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	ab = 0
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	q = C
l:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto m
	}
	L = q
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
p:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + a5
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = q
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + a5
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
	ab = bj
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != 0 {
		q = ac
		goto l
	}
	m.StepsLeft = b
	return 8
m:
	r = 0
	bm = m.G1
	if bm == 2 {
		goto q
	}
	c = q
	ae = r
	f = r
	af = r
r:
	bv = m.G1
	if bv == 2 {
		goto s
	}
	D = r
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	g = ae
	e = af
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	E = g
	k = f
	l = e
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	G = E
z:
	bG = m.G1
	ai = 0
	if base.B2i32(bG == ai)|base.B2i32(D == ai) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	aj = G
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	al = c
	am = aj
F:
	I = al
	u = am
	J = k
	K = l
d:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	n = I
	v = u
	w = J
	x = K
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		goto p
	}
	L = at
	goto n
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = br
	ae = bs
	f = bu
	af = bt
	goto r
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aq
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	at = 0
	goto e
s:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	D = bB
	goto t
u:
	g = 0
	e = base.B2i32(c == 2)
	goto v
w:
	if e != 0 {
		I = c
		u = g
		J = f
		K = e
		goto d
	}
	if c == 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	if c&3 != 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	E = ah
	k = ag
	l = ah
	goto x
y:
	t = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27866028 {
		aj = t
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto K
	}
	G = F
	goto z
A:
	m.StepsLeft = b - 1
	Fn5106(m, l, 27866028)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ao = c
		ap = G
		aq = k
		ar = l
		as = 0
		goto f
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = c + 20
	H = k & 1
	if H != 0 {
		I = H
		u = ak
		J = k
		K = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = H
	am = bK
	goto F
G:
	at = u
	goto e
H:
	m.StepsLeft = b - 1
	Fn5107(m, n, 25306512)
	a = m.M
	b = m.StepsLeft
	an = 1
	bN = m.G1
	if bN == an {
		ao = n
		ap = v
		aq = w
		ar = x
		as = an
		goto f
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = 0
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == au {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if av == aw {
		goto M
	}
	O = av
	ax = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ay = ax + b0
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az != aw {
		O = az
		ax = ay + 20
		goto N
	}
	P = ay + 68
O:
	Q = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA != 0 {
		goto P
	}
	S = P
Q:
	if Q == 0 {
		i = S
		goto a
	}
	T = S + 16
	z = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if z <= 0 {
		i = T
		goto a
	}
	aE = z & 3
	aF = 4
	aG = *(*int32)(unsafe.Add(a, uint32(Q+aF)))
	aH = 0
	if uint32(aF) <= uint32(z) {
		goto R
	}
	aL = T
	aM = aH
S:
	aN = aL
	W = aG + aM<<2
	aO = aE
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	aP = 8
	cf = *(*int32)(unsafe.Add(a, uint32(ce+aP)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aP)))
	aQ = aN + cg + 45
	aR = aO - 1
	if aR != 0 {
		aN = aQ
		W = W + 4
		aO = aR
		goto T
	}
	i = aQ
a:
	if N == 0 {
		B = i
		goto c
	}
	X = i + 16
	A = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if A <= 0 {
		B = X
		goto c
	}
	aS = A & 3
	aT = 4
	aU = *(*int32)(unsafe.Add(a, uint32(N+aT)))
	aV = 0
	if uint32(aT) <= uint32(A) {
		goto U
	}
	aZ = X
	a0 = aV
V:
	a1 = aZ
	aa = aU + a0<<2
	a2 = aS
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	a3 = a1 + cq + 17
	a4 = a2 - 1
	if a4 != 0 {
		a1 = a3
		aa = aa + 4
		a2 = a4
		goto W
	}
	B = a3
c:
	m.StepsLeft = b
	return B + 8
L:
	i = 32
	goto a
M:
	P = 48
	goto O
P:
	aB = P
	R = aA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aC = aB + b1<<2 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD != 0 {
		aB = aC
		R = aD
		goto X
	}
	S = aC
	goto Q
R:
	aI = T
	h = aG
	aJ = aH
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = 8
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+d)))
	aK = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(h+aK)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+d)))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+d)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+d)))
	U = b4 + (b7 + (ca + (aI + cd))) + 180
	V = aJ + aK
	if z&2147483644 != V {
		aI = U
		h = h + 16
		aJ = V
		goto Y
	}
	if aE == 0 {
		i = U
		goto a
	}
	aL = U
	aM = V
	goto S
U:
	aW = X
	j = aU
	aX = aV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j+12)))
	p = 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch+p)))
	cj = *(*int32)(unsafe.Add(a, uint32(j+p)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+p)))
	aY = 4
	cl = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+p)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+p)))
	Y = ci + (ck + (cm + (aW + co))) + 68
	Z = aX + aY
	if A&2147483644 != Z {
		aW = Y
		j = j + 16
		aX = Z
		goto Z
	}
	if aS == 0 {
		B = Y
		goto c
	}
	aZ = Y
	a0 = Z
	goto V
}
func Fn6300(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, d int32
	var w, x, e, y, z, f, A, B, C, D, E, F, g, G, H, I int32
	var J, K int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	w = m.G1
	if base.B2i32(w == 0)&(c&1) != 0 {
		goto e
	}
	x = m.G1
	e = 0
	if base.B2i32(x == e)|base.B2i32(d == e) != 0 {
		goto f
	}
	f = c
g:
	A = m.G1
	if A == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
i:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + g
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + g
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b
	return c >> 1
f:
	m.StepsLeft = b - 1
	y = Fn7437(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	f = y
	goto g
h:
	m.StepsLeft = b
	return f
}
func Fn6315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, C, h, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
	h = c
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(f+24)))
		c = z
		goto f
	}
	m.StepsLeft = b
	return 2
g:
	m.StepsLeft = b - 1
	B = Fn7620(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto j
	}
	h = B
	goto h
i:
	m.StepsLeft = b
	return h
}
func Fn6542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, f, r, s, c, g, t, u, v, w, x int32
	var y, z, h, A, B, d, C, i, D, E, j, F, G, H, I, J int32
	var K, L, k, N, O, P int32
	e = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	g = e
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	h = e
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	d = g
f:
	C = m.G1
	i = 0
	if base.B2i32(C == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	j = c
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = r
	g = s
	goto b
j:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 4
	L = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	d = B
	goto f
g:
	m.StepsLeft = b - 1
	D = Fn6560(m, c, d)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto j
	}
	j = D
	goto h
i:
	m.StepsLeft = b
	return j
}
func Fn6864(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, g, p, q, r, s, h, i, j, t, e, k, d, u int32
	var v, l, w, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if f == 0 {
		} else {
			c = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				p = *(*int32)(unsafe.Add(a, uint32(g+24)))
				q = *(*int32)(unsafe.Add(a, uint32(c+12)))
				r = *(*int32)(unsafe.Add(a, uint32(l0)))
				s = *(*int32)(unsafe.Add(a, uint32(c+4)))
				h = 1
				i = (q+(r-s))<<(uint(h)%32) | h
				*(*int32)(unsafe.Add(a, uint32(p))) = i
				j = c + 8
				t = *(*int32)(unsafe.Add(a, uint32(j)))
				if 2 <= uint32(t) {
					e = g
					k = 1
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						d = *(*int32)(unsafe.Add(a, uint32(e+4)))
						if d != 0 {
							u = *(*int32)(unsafe.Add(a, uint32(d)))
							if u&-2 != 2 {
								e = d
								continue
							}
						} else {
						}
						v = *(*int32)(unsafe.Add(a, uint32(d+24)))
						*(*int32)(unsafe.Add(a, uint32(v))) = i
						l = k + 1
						w = *(*int32)(unsafe.Add(a, uint32(j)))
						if uint32(l) < uint32(w) {
							e = d
							k = l
							continue
						}
						break
						break
					}
				} else {
				}
				n = *(*int32)(unsafe.Add(a, uint32(c+16)))
				m.StepsLeft = b - 1
				Fn5830(m, c, 20)
				a = m.M
				b = m.StepsLeft
				if n != 0 {
					c = n
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn7154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, d, r, e, s, t, u, v int32
	var w, x, y, z, g, A, B, h, C, D, E, F, G, H, I, i int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	if r != 0 {
		goto c
	}
	e = d - 1
d:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto e
	}
	g = 0
f:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto g
	}
	h = c
h:
	C = m.G1
	if C == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	d = q
	goto b
c:
	e = d
	goto d
e:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto f
g:
	m.StepsLeft = b - 1
	A = Fn7152(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto j
	}
	h = A
	goto h
i:
	m.StepsLeft = b
	return h
}
func Fn7183(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, l, ab, ac, ad, ae, af, ag, ah, v int32
	var ai, D, aj, ak, n, al, o, am, an, ao, ap, aq, p, ar, as, at int32
	var au, d, w, x, E, av, aw, ax, ay, az, aA, aB, e, aC, aD, F int32
	var f, aE, G, aF, aG, c, aH, q, aI, aJ, H, aK, y, aL, aM, r int32
	var I, z, J, aN, K, aO, aP, L, g, s, aQ, aR, aS, t, aT, N int32
	var A, B, aU, aV, aW, C, aX, aY, aZ, a0, h, i, j, k, a1, a2 int32
	var a3, a4, a5, a6, u, a7, a8, a9, O, P, ba, Q, bb, R, S, bc int32
	var bd, be, bf, bg, T, bh, bi, bj, bk, bl int32
	_ = aY
	U = m.G1
	if U == 2 {
		goto d
	}
	l = l0
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	v = 0
g:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto h
	}
	n = l
i:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(v == 1) != 0 {
		goto j
	}
	Q = n
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto e
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = S
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + T
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = R
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + T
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
	v = ah
	goto g
h:
	m.StepsLeft = b - 1
	aj = Fn7133(m, l)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		R = l
		S = 0
		goto b
	}
	n = aj
	goto i
j:
	o = 0
	am = m.G1
	if am == 2 {
		goto m
	}
	d = n
	w = o
	x = o
	E = o
n:
	av = m.G1
	if av == 2 {
		goto o
	}
	e = o
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	f = E
r:
	aE = m.G1
	G = 0
	if base.B2i32(aE == G)|base.B2i32(e == G) != 0 {
		goto s
	}
	c = x
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	q = w
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	y = q
x:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto y
	}
	r = base.B2i32(y == 0)
z:
	if r != 0 {
		goto A
	}
	I = 1
B:
	if I != 0 {
		goto C
	}
	A = d
	B = r
D:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	C = A
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 1
	ba = m.G1
	if ba == P {
		R = n
		S = P
		goto b
	}
	Q = O
	goto k
m:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = ar
	w = au
	x = at
	E = as
	goto n
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = k
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	O = 0
	goto c
o:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto p
q:
	aD = m.G0
	F = aD - 16
	m.G0 = F
	f = F
	goto r
s:
	m.StepsLeft = b - 1
	aF = Fn6042(m)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = d
		i = w
		j = x
		k = 0
		goto a
	}
	c = aF
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	q = f + 12
	goto v
w:
	m.StepsLeft = b - 1
	aJ = Fn11119(m, d, q)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		h = d
		i = q
		j = c
		k = H
		goto a
	}
	y = aJ
	goto x
y:
	r = y
	goto z
A:
	I = aL
	goto B
C:
	z = d
	J = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto K
	}
	g = z
	s = J
L:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	t = s
N:
	aT = m.G1
	if t != 0 {
		goto O
	}
	N = 1
P:
	if N == 0 {
		z = g
		J = t
		goto J
	}
	A = g
	B = t
	goto D
K:
	K = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if aO&32 != 0 {
		goto Q
	}
	L = 0
R:
	g = L
	s = f + 12
	goto L
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(K+104)))
	L = aP
	goto R
M:
	m.StepsLeft = b - 1
	aR = Fn11119(m, g, s)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = g
		i = s
		j = c
		k = 2
		goto a
	}
	t = aR
	goto N
O:
	N = aT
	goto P
E:
	m.StepsLeft = b - 1
	aV = Fn6031(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = A
		i = B
		j = c
		k = 3
		goto a
	}
	C = aV
	goto F
G:
	m.StepsLeft = b - 1
	aY = Fn6017(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = C
		i = B
		j = c
		k = 4
		goto a
	}
	goto H
I:
	m.G0 = f + 16
	O = C
	goto c
l:
	m.StepsLeft = b
	return Q
}
func Fn7187(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, e int32
	var A, f, B, C, d, D, E, g, F, h, G, i, j, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	A = m.G1
	f = 0
	if base.B2i32(A == f)|base.B2i32(e == f) != 0 {
		goto f
	}
	d = c
g:
	D = m.G1
	if base.B2i32(D == 0)|base.B2i32(e == 1) != 0 {
		goto h
	}
	h = d
i:
	G = m.G1
	if G == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
a:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	m.StepsLeft = b
	return 0
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto e
f:
	m.StepsLeft = b - 1
	B = Fn7133(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		i = c
		j = 0
		goto a
	}
	d = B
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn7211(m, d)
	a = m.M
	b = m.StepsLeft
	g = 1
	F = m.G1
	if F == g {
		i = d
		j = g
		goto a
	}
	h = E
	goto i
j:
	m.StepsLeft = b
	return h
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn7213(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn7213(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn7208(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, x, y, e, z, A, f, B, C, D, E, F, G, g, H, I int32
	var J, K, L int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = G + g
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn7133(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	e = x
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = *(*int32)(unsafe.Add(a, uint32(A+80)))
	if f != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(f+4)))
		m.StepsLeft = b
		return B
	}
	m.StepsLeft = b
	return 2
}
func Fn7247(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, e int32
	var z, f, A, g, B, d, C, h, i, D, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	e = 0
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	d = c
f:
	C = m.G1
	h = 0
	if base.B2i32(C == h)|base.B2i32(e == h) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto b
k:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&32768 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = A
m:
	if g == l1 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	d = B
	goto f
l:
	g = int32(uint32(f)>>16) & 15
	goto m
g:
	i = 0
	m.StepsLeft = b - 1
	Fn5066(m, d, 25222572, i)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto k
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7348(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7455(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7445(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7603(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, z, A, g, B, h, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn7603(m, c, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	g = z
	goto f
g:
	if g != 0 {
		goto i
	}
	h = 2
j:
	m.StepsLeft = b
	return h
i:
	h = 1
	goto j
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, d, i, N, O, P, Q, R, S int32
	var T, U, r, s, V, W, X, Y, Z, j, aa, ab, ac, e, c, t int32
	var ad, ae, af, ag, ah, ai, aj, k, ak, f, al, am, g, an, u, v int32
	var ao, ap, l, aq, ar, h, n, o, as, at, w, au, x, av, y, z int32
	var A, B, aw, ax, ay, az, aA, aB, p, aC, aD, aE, C, aF, D, aG int32
	var aH, aI, aJ, aK, aL, aM, E, aN, aO, aP int32
	F = m.G1
	if F == 2 {
		goto c
	}
	d = l0
	i = l1
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(N == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
	D = d
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = K
	i = L
	goto d
j:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	r = U
	goto f
g:
	s = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	e = d
	c = i
	t = s
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	k = s
n:
	ak = m.G1
	if ak != 0 {
		goto o
	}
	f = base.B2i32(0 < e)
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	g = e
r:
	an = m.G1
	u = 0
	if base.B2i32(an == u)|base.B2i32(k == u) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	l = g
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	h = l
	n = c
	o = f
x:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	x = h
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = m.G1
	if aF == 1 {
		goto j
	}
	D = C
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = aa
	c = ab
	t = ac
	goto l
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = B
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	C = 0
	goto a
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto n
o:
	f = t
	goto p
q:
	if f != 0 {
		l = e
		goto v
	}
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	g = am
	goto r
s:
	v = 0
	m.StepsLeft = b - 1
	Fn5066(m, g, 25189591, v)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = c
		A = f
		B = v
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	h = l - 1
	n = ar
	o = c + 4
	goto x
y:
	m.StepsLeft = b - 1
	at = Fn9382(m, h, o, n, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	au = m.G1
	if au == w {
		y = h
		z = n
		A = o
		B = w
		goto b
	}
	x = at
	goto z
A:
	C = x
	goto a
i:
	m.StepsLeft = b
	return D
}
func Fn7708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7628(m, d, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn7671(m, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn7742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, g, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	g = 0
	h = 1
	m.StepsLeft = b - 1
	A = Fn7660(m, d, g, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn8082(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var f, z, A, c, B, g, h, C, D, i, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	d = 0
	k = m.G1
	if k == 2 {
		goto a
	}
	e = d
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	f = d
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	c = e
f:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto g
	}
	i = c
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	c = A
	goto f
g:
	h = 0
	m.StepsLeft = b - 1
	C = Fn8083(m, c, h)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto j
	}
	i = C
	goto h
i:
	m.StepsLeft = b
	return i
}
func Fn8085(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var f, z, A, c, B, g, h, C, D, i, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	d = 0
	k = m.G1
	if k == 2 {
		goto a
	}
	e = d
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	f = d
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	c = e
f:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto g
	}
	i = c
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	c = A
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	C = Fn8083(m, c, h)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == h {
		goto j
	}
	i = C
	goto h
i:
	m.StepsLeft = b
	return i
}
func Fn8087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn8086(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn8110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn8111(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn8114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn8111(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn8127(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, r, s, t, u, v, w, e int32
	var x, y, d, z, f, A, B, g, C, D, E, F, G, H, h, I int32
	var J, K, L, N int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
b:
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	x = m.G1
	if x == 0 {
		goto e
	}
	d = c
f:
	z = m.G1
	f = 0
	if base.B2i32(z == f)|base.B2i32(e == f) != 0 {
		goto g
	}
	g = d
h:
	C = m.G1
	if C == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto b
j:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + h
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + h
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	if c != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(c+8)))
		d = y
		goto f
	}
	m.StepsLeft = b
	return 2
g:
	m.StepsLeft = b - 1
	A = Fn8128(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto j
	}
	g = A
	goto h
i:
	m.StepsLeft = b
	return g
}
func Fn8224(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q, n int32
	var R, o, p, S, q, h, T, U, V, W, X, i, Y, Z, aa, e int32
	var r, s, ab, ac, ad, ae, af, ag, ah, t, ai, u, aj, f, g, ak int32
	var v, j, al, am, c, an, k, w, ao, x, y, ap, aq, ar, as, at int32
	var au, l, av, aw, ax, z, ay, A, az, aA, aB, aC, aD, aE, B, aF int32
	var aG, aH, aI, aJ int32
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	n = 0
e:
	R = m.G1
	o = 0
	if base.B2i32(R == o)&base.B2i32(o <= d+1073741824) != 0 {
		goto f
	}
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(n == q) != 0 {
		goto g
	}
	A = d
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto c
j:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + B
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + B
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto e
f:
	p = 1
	m.StepsLeft = b
	return d<<(uint(p)%32) | p
g:
	h = 0
	T = m.G1
	if T == 2 {
		goto k
	}
	e = d
	r = h
	s = h
l:
	ab = m.G1
	if ab == 2 {
		goto m
	}
	t = h
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	f = r
	g = s
p:
	ak = m.G1
	v = 0
	if base.B2i32(ak == v)|base.B2i32(t == v) != 0 {
		goto q
	}
	c = f
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G1
	if ay == 1 {
		goto j
	}
	A = z
	goto h
k:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = Y
	r = Z
	s = aa
	goto l
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	z = 0
	goto a
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	t = ah
	goto n
o:
	u = e >> 31
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	f = aj
	g = u ^ e - u
	goto p
q:
	j = 1
	m.StepsLeft = b - 1
	al = Fn4204(m, f, j, j)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == j {
		goto t
	}
	c = al
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&16384 != 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	x = k
	y = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = y
	if e < 0 {
		goto w
	}
x:
	z = c
	goto a
u:
	w = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
	y = g
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = x & -8193
	goto x
i:
	m.StepsLeft = b
	return A
}
func Fn8257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, T, U, V, W, t, X, Y, c, u, Z, aa, ab, ac, ad int32
	var ae, af, v, ag, ah, f, ai, g, aj, w, h, ak, j, d, x, y int32
	var z, A, k, B, C, D, l, E, F, al, e, G, n, am, H, I int32
	var an, ao, ap, aq, ar, o, as, at, au, i, p, J, av, aw, ax, ay int32
	var az, aA, aB, K, aC, aD, q, aE, L, N, aF, aG, O, aH, aI, aJ int32
	var aK, aL, aM, aN, r, aO, aP, aQ, P, aR, Q, aS, aT, aU, aV, aW int32
	var aX, aY, R, aZ, a0, a1 int32
	s = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	u = s
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	v = s
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	n = u
i:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(v == H) != 0 {
		goto j
	}
	Q = c
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = X
	u = Y
	goto e
m:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	v = af
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto n
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		e = g
		goto b
	}
	w = 3
	h = c + w
	if h&w == 0 {
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	x = d - 5
	y = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	k = y + z
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = k
		goto o
	}
	D = A
	l = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al != 0 {
		D = F
		l = l + E
		goto p
	}
	e = F
b:
	G = e - c
q:
	n = G
	goto i
n:
	G = 0
	goto q
j:
	I = 0
	an = m.G1
	if an == 2 {
		goto r
	}
	i = c
	p = n
	J = I
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	K = I
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	q = J
w:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(K == L) != 0 {
		goto x
	}
	O = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		goto m
	}
	Q = P
	goto k
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = as
	p = at
	J = au
	goto s
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	P = 0
	goto c
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	q = aD
	goto w
x:
	N = 0
	m.StepsLeft = b - 1
	aF = Fn9535(m, q, i, p, N)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto A
	}
	O = aF
	goto y
z:
	P = O
	goto c
l:
	m.StepsLeft = b
	return Q
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn9354(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn8321(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn8298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, F, G, e, H, I, J, K, L, N, O, n int32
	var P, Q, o, h, R, S, T, U, V, i, W, X, Y, d, p, q int32
	var Z, aa, ab, ac, ad, ae, af, r, ag, s, ah, f, g, ai, t, j int32
	var aj, ak, c, al, k, u, am, v, w, an, ao, ap, aq, ar, as, l int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, z, aD, aE, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto b
	}
	e = l0
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	n = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	y = e
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	goto c
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + z
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + z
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
	n = O
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	h = 0
	R = m.G1
	if R == 2 {
		goto k
	}
	d = e
	p = h
	q = h
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	r = h
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	f = p
	g = q
p:
	ai = m.G1
	t = 0
	if base.B2i32(ai == t)|base.B2i32(r == t) != 0 {
		goto q
	}
	c = f
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto j
	}
	y = x
	goto h
k:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = W
	p = X
	q = Y
	goto l
t:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	x = 0
	goto a
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	r = af
	goto n
o:
	s = d >> 31
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ah
	g = s ^ d - s
	goto p
q:
	j = 1
	m.StepsLeft = b - 1
	aj = Fn4204(m, f, j, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == j {
		goto t
	}
	c = aj
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&16384 != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	v = k
	w = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	if d < 0 {
		goto w
	}
x:
	x = c
	goto a
u:
	u = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	w = g
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = v & -8193
	goto x
i:
	m.StepsLeft = b
	return y
}
func Fn8300(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, D, E, F, G, H, I, h int32
	var J, K, i, j, L, N, O, P, Q, k, R, S, e, l, T, U int32
	var V, W, X, Y, Z, n, aa, ab, f, ac, o, g, ad, ae, c, af int32
	var p, ag, q, ah, ai, aj, ak, al, am, r, an, ao, ap, s, aq, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	h = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	K = m.G1
	i = 0
	if base.B2i32(K == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	t = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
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
	d = B
	goto c
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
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
	h = I
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	j = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	e = d
	l = j
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	f = l
p:
	ac = m.G1
	o = 0
	if base.B2i32(ac == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	c = f
r:
	af = m.G1
	if af == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	t = s
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = R
	l = S
	goto l
t:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	s = 0
	goto a
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ab
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	ad = Fn4204(m, f, g, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == g {
		goto t
	}
	c = ad
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	q = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	s = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = p&-16744449 | 32768
	q = e
	goto v
i:
	m.StepsLeft = b
	return t
}
func Fn8301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, D, E, F, G, H, I, h int32
	var J, K, i, j, L, N, O, P, Q, k, R, S, e, l, T, U int32
	var V, W, X, Y, Z, n, aa, ab, f, ac, o, g, ad, ae, c, af int32
	var p, ag, q, ah, ai, aj, ak, al, am, r, an, ao, ap, s, aq, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	h = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	K = m.G1
	i = 0
	if base.B2i32(K == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	t = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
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
	d = B
	goto c
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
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
	h = I
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	j = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	e = d
	l = j
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	f = l
p:
	ac = m.G1
	o = 0
	if base.B2i32(ac == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	c = f
r:
	af = m.G1
	if af == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	t = s
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = R
	l = S
	goto l
t:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	s = 0
	goto a
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ab
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	ad = Fn4204(m, f, g, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == g {
		goto t
	}
	c = ad
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	q = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	s = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = p&-16744449 | 32768
	q = e
	goto v
i:
	m.StepsLeft = b
	return t
}
func Fn8302(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, D, E, F, G, H, I, h int32
	var J, K, i, j, L, N, O, P, Q, k, R, S, e, l, T, U int32
	var V, W, X, Y, Z, n, aa, ab, f, ac, o, g, ad, ae, c, af int32
	var p, ag, q, ah, ai, aj, ak, al, am, r, an, ao, ap, s, aq, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	h = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	K = m.G1
	i = 0
	if base.B2i32(K == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	t = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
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
	d = B
	goto c
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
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
	h = I
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	j = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	e = d
	l = j
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	f = l
p:
	ac = m.G1
	o = 0
	if base.B2i32(ac == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	c = f
r:
	af = m.G1
	if af == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	t = s
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = R
	l = S
	goto l
t:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	s = 0
	goto a
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ab
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	ad = Fn4204(m, f, g, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == g {
		goto t
	}
	c = ad
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	q = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	s = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = p&-16744449 | 32768
	q = e
	goto v
i:
	m.StepsLeft = b
	return t
}
func Fn8303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, D, E, F, G, H, I, h int32
	var J, K, i, j, L, N, O, P, Q, k, R, S, e, l, T, U int32
	var V, W, X, Y, Z, n, aa, ab, f, ac, o, g, ad, ae, c, af int32
	var p, ag, q, ah, ai, aj, ak, al, am, r, an, ao, ap, s, aq, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	h = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	K = m.G1
	i = 0
	if base.B2i32(K == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	t = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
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
	d = B
	goto c
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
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
	h = I
	goto e
f:
	m.StepsLeft = b
	return 1
g:
	j = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	e = d
	l = j
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	f = l
p:
	ac = m.G1
	o = 0
	if base.B2i32(ac == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	c = f
r:
	af = m.G1
	if af == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	t = s
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = R
	l = S
	goto l
t:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	s = 0
	goto a
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	f = ab
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	ad = Fn4204(m, f, g, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == g {
		goto t
	}
	c = ad
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	q = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	s = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = p&-16744449 | 32768
	q = e
	goto v
i:
	m.StepsLeft = b
	return t
}
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, d, E, F, G, H, I, J, K, e int32
	var L, N, k, O, P, Q, R, S, T, U, c, V, f, W, X, Y int32
	var Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, ak, n, al, am int32
	var an, ao, ap, aq, ar, as, g, at, au, av, aw, ax, o, ay, az, p int32
	var q, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, h, aJ, aK, aL, i int32
	var j, aM, s, aN, aO, aP, aQ, aR, aS, aT, aU, t, aV, aW, aX, u int32
	var aY, aZ, v, a0, a1, a2, a3, a4, w, a5, a6, a7, a8, a9 int32
	_ = ae
	x = m.G1
	if x == 2 {
		goto c
	}
	d = l1
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	e = 0
f:
	L = m.G1
	if L != 0 {
	}
	N = m.G1
	k = 0
	if base.B2i32(N == k)|base.B2i32(e == k) != 0 {
		goto g
	}
h:
	ar = m.G1
	if ar != 0 {
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = D
	goto d
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = v
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + w
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + w
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	c = d
m:
	V = m.G1
	f = 0
	W = m.G1
	X = m.G1
	if X == 2 {
		goto n
	}
	l = 0
o:
	if base.B2i32(base.B2i32(V == f)&(c&1) == f)&(base.B2i32(W == f)|base.B2i32(l == 0)) != 0 {
		goto p
	}
b:
	aq = m.G1
	if aq == 1 {
		v = 0
		goto a
	}
	goto h
q:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + n
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + n
	goto b
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	c = U
	goto m
n:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = ad
	goto o
p:
	m.StepsLeft = b - 1
	ae = Fn7462(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto q
	}
	goto b
i:
	g = 0
	at = m.G1
	if at == 2 {
		goto r
	}
	p = g
	q = g
s:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	r = g
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	i = p
	j = q
w:
	aM = m.G1
	s = 0
	if base.B2i32(aM == s)|base.B2i32(r == s) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
A:
	u = 1
	aY = m.G1
	if aY == u {
		v = u
		goto a
	}
	goto j
r:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = az
	q = ay
	goto s
B:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	goto A
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = aG
	goto u
v:
	aI = m.G0
	h = aI - 16
	m.G0 = h
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aK = Fn5285(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aL = Fn9964(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	i = aJ
	j = h
	goto w
x:
	m.StepsLeft = b - 1
	Fn5066(m, i, 25266841, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, d, E, F, G, H, I, J, K, e int32
	var L, N, k, O, P, Q, R, S, T, U, c, V, f, W, X, Y int32
	var Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, ak, n, al, am int32
	var an, ao, ap, aq, ar, as, g, at, au, av, aw, ax, o, ay, az, p int32
	var q, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, h, aJ, aK, aL, i int32
	var j, aM, s, aN, aO, aP, aQ, aR, aS, aT, aU, t, aV, aW, aX, u int32
	var aY, aZ, v, a0, a1, a2, a3, a4, w, a5, a6, a7, a8, a9 int32
	_ = ae
	x = m.G1
	if x == 2 {
		goto c
	}
	d = l1
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	e = 0
f:
	L = m.G1
	if L != 0 {
	}
	N = m.G1
	k = 0
	if base.B2i32(N == k)|base.B2i32(e == k) != 0 {
		goto g
	}
h:
	ar = m.G1
	if ar != 0 {
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = D
	goto d
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = v
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + w
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + w
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	c = d
m:
	V = m.G1
	f = 0
	W = m.G1
	X = m.G1
	if X == 2 {
		goto n
	}
	l = 0
o:
	if base.B2i32(base.B2i32(V == f)&(c&1) == f)&(base.B2i32(W == f)|base.B2i32(l == 0)) != 0 {
		goto p
	}
b:
	aq = m.G1
	if aq == 1 {
		v = 0
		goto a
	}
	goto h
q:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + n
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + n
	goto b
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	c = U
	goto m
n:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = ad
	goto o
p:
	m.StepsLeft = b - 1
	ae = Fn7462(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto q
	}
	goto b
i:
	g = 0
	at = m.G1
	if at == 2 {
		goto r
	}
	p = g
	q = g
s:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	r = g
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	i = p
	j = q
w:
	aM = m.G1
	s = 0
	if base.B2i32(aM == s)|base.B2i32(r == s) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
A:
	u = 1
	aY = m.G1
	if aY == u {
		v = u
		goto a
	}
	goto j
r:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = az
	q = ay
	goto s
B:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	goto A
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = aG
	goto u
v:
	aI = m.G0
	h = aI - 16
	m.G0 = h
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aK = Fn5285(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aL = Fn9964(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	i = aJ
	j = h
	goto w
x:
	m.StepsLeft = b - 1
	Fn5066(m, i, 25266841, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, i, K, L, N, j, c, r, O, P, Q int32
	var R, S, T, U, s, V, W, f, X, g, Y, t, h, Z, k, d int32
	var u, v, w, x, l, y, z, A, n, B, C, aa, e, D, o, ab int32
	var E, ac, ad, ae, af, ag, ah, ai, aj, p, ak, al, am int32
	_ = ac
	q = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	j = l0
	c = l1
	r = q
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	s = q
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = r
i:
	ab = m.G1
	E = 0
	if base.B2i32(ab == E)|base.B2i32(s == E) != 0 {
		goto j
	}
c:
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = K
	c = L
	r = N
	goto e
k:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = U
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto l
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		e = g
		goto b
	}
	t = 3
	h = c + t
	if h&t == 0 {
		d = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		e = h
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
a:
	u = d - 5
	v = d - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	l = v + w
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = l
		goto m
	}
	A = x
	n = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa != 0 {
		A = C
		n = n + B
		goto n
	}
	e = C
b:
	D = e - c
o:
	o = D
	goto i
l:
	D = 0
	goto o
j:
	m.StepsLeft = b - 1
	ac = Fn9549(m, j, c, o)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto k
	}
	goto c
	goto c
}
func Fn8384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn8385(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn8388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, w, T, U, g, l, V, W, X, Y, Z, aa int32
	var ab, ac, x, y, ad, ae, af, ag, ah, n, ai, aj, ak, d, e, z int32
	var al, am, an, ao, ap, aq, ar, h, as, A, f, at, i, o, au, B int32
	var av, aw, c, ax, C, ay, az, D, aA, aB, j, aC, aD, E, aE, F int32
	var p, aF, aG, G, aH, q, aI, H, I, aJ, aK, aL, J, k, aM, r int32
	var s, t, u, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, K, aW, L int32
	var aX, aY, aZ, a0, a1, a2, a3, N, a4, a5, a6 int32
	O = m.G1
	if O == 2 {
		goto f
	}
	g = l0
	l = l1
g:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto h
	}
	x = 0
i:
	if base.B2i32(V == 0)|base.B2i32(x == 0) != 0 {
		goto j
	}
	L = g
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = T
	l = U
	goto g
m:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	m.StepsLeft = b
	return 0
h:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = ac
	goto i
j:
	y = 0
	ad = m.G1
	if ad == 2 {
		goto n
	}
	d = g
	e = l
	z = y
o:
	al = m.G1
	if al == 2 {
		goto p
	}
	h = y
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	i = d
	o = z
s:
	au = m.G1
	B = 0
	if base.B2i32(au == B)|base.B2i32(h == B) != 0 {
		goto t
	}
	c = i
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	j = o
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	p = e
y:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	q = p
A:
	aI = m.G1
	if q != 0 {
		goto B
	}
	H = 1
C:
	if H == 0 {
		k = c
		goto b
	}
	I = q
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	J = c
F:
	k = J
b:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		goto m
	}
	L = K
	goto k
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = ai
	e = ak
	z = aj
	goto o
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = u
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	K = 0
	goto d
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	h = ar
	goto q
r:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	f = d + 4
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	i = at
	o = f
	goto s
e:
	switch d {
	case 0:
		f = 28510228
		goto a
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if d&1 != 0 {
		goto J
	}
	A = 28511708
K:
	f = A
	goto a
I:
	f = 28510224
	goto a
H:
	f = 28510220
	goto a
J:
	A = 28510156
	goto K
t:
	m.StepsLeft = b - 1
	av = Fn10601(m, i)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = i
		s = e
		t = o
		u = 0
		goto c
	}
	c = av
	goto u
v:
	C = c + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay&32 != 0 {
		goto L
	}
	D = C
M:
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	aB = Fn12690(m, D, 0, aA)
	a = m.M
	b = m.StepsLeft
	j = aB
	goto w
L:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	D = az
	goto M
x:
	if j != 0 {
		I = e
		goto D
	}
	m.StepsLeft = b - 1
	aD = Fn11466(m)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto N
	}
	F = e
O:
	p = F
	goto y
N:
	if e == 0 {
		k = c
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	aE = base.B2i32(E != 1)
	if E != 1 {
		k = c
		goto b
	}
	F = aE
	goto O
z:
	m.StepsLeft = b - 1
	aG = Fn9525(m, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	aH = m.G1
	if aH == G {
		r = c
		s = p
		t = j
		u = G
		goto c
	}
	q = aG
	goto A
B:
	H = aI
	goto C
E:
	m.StepsLeft = b - 1
	aK = Fn9671(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		r = c
		s = I
		t = j
		u = 2
		goto c
	}
	J = aK
	goto F
G:
	K = k
	goto d
l:
	m.StepsLeft = b
	return L
}
func Fn8408(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, c, q, r, s, d, e, f, t, u, v, w int32
	var x, y, z, A, h, i, B, C, j, D, E, F, G, H, I, J int32
	var g, K, L, N int32
	k = m.G1
	if k == 2 {
		goto a
	}
	d = l0
	e = l2
	f = l3
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(t == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	j = d
f:
	D = m.G1
	if D == 0 {
		goto g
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
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = q
	e = s
	f = r
	goto b
h:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 12
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	B = Fn8463(m, e, f, i)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto h
	}
	j = B
	goto f
g:
	m.StepsLeft = b
	return j
}
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, c, q, r, s, d, e, f, t, u, v, w int32
	var x, y, z, A, h, i, B, C, j, D, E, F, G, H, I, J int32
	var g, K, L, N int32
	k = m.G1
	if k == 2 {
		goto a
	}
	d = l0
	e = l2
	f = l3
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(t == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	j = d
f:
	D = m.G1
	if D == 0 {
		goto g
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
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = q
	e = s
	f = r
	goto b
h:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 12
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto d
e:
	i = 1
	m.StepsLeft = b - 1
	B = Fn8463(m, e, f, i)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == i {
		goto h
	}
	j = B
	goto f
g:
	m.StepsLeft = b
	return j
}
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, aa, ab, x, ac, ad, ae, af, ag, ah, ai, G int32
	var aj, ak, al, am, i, an, H, d, ao, ap, aq, ar, as, e, at, au int32
	var av, aw, ax, j, I, J, k, l, ay, az, aA, aB, aC, aD, aE, f int32
	var aF, aG, y, K, g, z, aH, L, N, aI, aJ, c, aK, aL, O, aM int32
	var n, aN, o, A, P, Q, aO, p, B, aP, C, D, q, r, aQ, aR int32
	var aS, E, F, aT, aU, aV, aW, R, aX, s, t, u, v, w, aY, aZ int32
	var a0, a1, a2, a3, h, a4, a5, a6, S, a7, T, a8, a9, ba, bb, bc int32
	var bd, U, be, bf, bg, bh, bi int32
	V = m.G1
	if V == 2 {
		goto d
	}
	x = l0
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	G = 0
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	i = x
i:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(G == H) != 0 {
		goto j
	}
	T = i
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	x = ab
	goto e
m:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + U
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = i
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + U
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = ai
	goto g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(x+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	am = *(*int32)(unsafe.Add(a, uint32(al-20)))
	i = am
	goto i
j:
	d = 0
	ao = m.G1
	if ao == 2 {
		goto n
	}
	j = i
	I = d
	J = d
	k = d
	l = d
o:
	ay = m.G1
	if ay == 2 {
		goto p
	}
	f = d
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	g = I
	z = J
s:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	c = j
u:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	n = l
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	p = g
	B = k
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	q = p
	r = B
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
E:
	E = q
	F = r
b:
	aT = m.G1
	if aT == 0 {
		goto F
	}
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	R = c
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		goto m
	}
	T = S
	goto k
n:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = at
	I = ax
	J = au
	k = av
	l = aw
	goto o
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	S = 0
	goto c
p:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto q
r:
	aG = m.G0
	y = aG - 16
	m.G0 = y
	m.StepsLeft = b - 1
	K = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = K
	g = K
	z = y
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aI = Fn8359(m, g, j, N)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		s = j
		t = g
		u = k
		v = l
		w = N
		goto a
	}
	c = aI
	goto u
v:
	m.StepsLeft = b - 1
	aL = Fn8405(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aM = m.G1
	if aM == O {
		s = c
		t = g
		u = k
		v = l
		w = O
		goto a
	}
	n = aL
	goto w
x:
	o = c + 12
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	P = c + 16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = A
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = o
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	p = base.B2i32(aO != 1)
	B = A
	goto y
z:
	if p != 0 {
		E = p
		F = B
		goto b
	}
	C = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		E = C
		F = D
		goto b
	}
	q = C
	r = D
	goto A
B:
	m.StepsLeft = b - 1
	Fn8344(m, r)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = c
		t = q
		u = r
		v = n
		w = 2
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn5830(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn8390(m, n)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		s = c
		t = E
		u = F
		v = n
		w = 3
		goto a
	}
	R = aV
	goto I
J:
	m.G0 = z + 16
	S = R
	goto c
l:
	m.StepsLeft = b
	return T
}
func Fn8478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, d, q, r, s, t, u, v, w, e int32
	var x, y, z, A, c, B, f, C, D, g, E, F, G, H, I, J int32
	var h, K, L, N, O, P int32
	i = m.G1
	if i == 2 {
		goto a
	}
	d = l0
b:
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	x = m.G1
	if x == 0 {
		goto e
	}
	c = d
f:
	B = m.G1
	f = 0
	if base.B2i32(B == f)|base.B2i32(e == f) != 0 {
		goto g
	}
	g = c
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = p
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + h
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + h
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = *(*int32)(unsafe.Add(a, uint32(y+16)))
	A = *(*int32)(unsafe.Add(a, uint32(z-20)))
	c = A
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn8390(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto j
	}
	g = C
	goto h
i:
	m.StepsLeft = b
	return g
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn8435(m, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn8625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, O, P, f, Q, R, S, T, U, V, W, j int32
	var X, y, k, Y, Z, aa, ab, ac, l, ad, ae, af, n, z, o, ag int32
	var ah, ai, aj, ak, al, am, g, an, ao, d, h, p, ap, A, B, aq int32
	var ar, e, as, i, at, q, r, au, C, av, aw, c, ax, ay, az, aA int32
	var aB, s, aC, t, u, v, aD, aE, aF, aG, aH, aI, w, aJ, aK, aL int32
	var D, aM, x, aN, aO, E, aP, aQ, F, G, aR, aS, aT, aU, aV, H int32
	var aW, aX, aY, aZ, a0 int32
	_ = aO
	I = m.G1
	if I == 2 {
		goto f
	}
	f = l0
g:
	Q = m.G1
	if Q == 2 {
		goto h
	}
	j = 0
i:
	X = m.G1
	y = 0
	if base.B2i32(X == y)|base.B2i32(j == y) != 0 {
		goto j
	}
	x = f
k:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	f = P
	goto g
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = G
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + H
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = F
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + H
	m.StepsLeft = b
	return 0
h:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = W
	goto i
j:
	k = 0
	Y = m.G1
	if Y == 2 {
		goto o
	}
	n = f
	z = k
	o = k
p:
	ag = m.G1
	if ag == 2 {
		goto q
	}
	g = k
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	h = n
	p = z
t:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(g == A) != 0 {
		goto u
	}
	e = h
v:
	as = m.G1
	if as != 0 {
		goto w
	}
	i = base.B2i32(e&1 == 0)
x:
	at = m.G1
	if at == 0 {
		goto y
	}
	r = e
z:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	aw = m.G1
	if aw == 0 {
		goto C
	}
	c = r
D:
	ax = m.G1
	if ax == 0 {
		goto E
	}
F:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	aB = m.G1
	if aB == 0 {
		goto I
	}
	s = c
c:
	aC = m.G1
	if aC == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G1
	if aM == 1 {
		F = f
		G = 0
		goto b
	}
	x = D
	goto k
o:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = ad
	z = af
	o = ae
	goto p
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	D = 0
	goto d
q:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto r
s:
	ao = m.G0
	d = ao - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	h = d + 8 | 1
	p = d
	goto t
u:
	B = 1
	m.StepsLeft = b - 1
	aq = Fn9482(m, 28476744, h, B)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == B {
		t = h
		u = o
		v = 0
		goto a
	}
	e = aq
	goto v
w:
	i = o
	goto x
y:
	if i != 0 {
		c = e
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e&-2)))
	if q&255 == 14 {
		s = q
		goto c
	}
	r = q
	goto z
A:
	m.StepsLeft = b - 1
	Fn5096(m, 25236944, 0)
	a = m.M
	b = m.StepsLeft
	C = 1
	av = m.G1
	if av == C {
		t = r
		u = i
		v = C
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 == 20 {
		s = c
		goto c
	}
e:
	goto F
G:
	m.StepsLeft = b - 1
	Fn5096(m, 25236944, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = c
		u = i
		v = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = p + 16
	D = s
	goto d
l:
	m.StepsLeft = b - 1
	aO = Fn11064(m, x)
	a = m.M
	b = m.StepsLeft
	E = 1
	aP = m.G1
	if aP == E {
		F = x
		G = E
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return 0
}
func Fn8628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, e, s, t, u, v, w, x, y, d int32
	var c, z, f, A, B, C, D, g, E, h, F, i, G, H, I, J int32
	var K, j, L, N, O, P, Q int32
	_ = A
	k = m.G1
	if k == 2 {
		goto b
	}
	e = l0
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	d = 0
e:
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = m.G1
	f = 0
	if base.B2i32(z == f)|base.B2i32(d == f) != 0 {
		goto g
	}
h:
	C = m.G1
	if base.B2i32(C == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	h = c
j:
	F = m.G1
	if F == 0 {
		c = h
		goto f
	}
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto c
a:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + j
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + j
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
	d = y
	goto e
g:
	m.StepsLeft = b - 1
	A = Fn11064(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		i = 0
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4278(m, c, 3)
	a = m.M
	b = m.StepsLeft
	g = 1
	E = m.G1
	if E == g {
		i = g
		goto a
	}
	h = D
	goto j
}
func Fn8634(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, e, s, t, u, v, w, x, y, d int32
	var c, z, f, A, B, C, D, g, E, h, F, i, G, H, I, J int32
	var K, j, L, N, O, P, Q int32
	_ = A
	k = m.G1
	if k == 2 {
		goto b
	}
	e = l0
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	d = 0
e:
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = m.G1
	f = 0
	if base.B2i32(z == f)|base.B2i32(d == f) != 0 {
		goto g
	}
h:
	C = m.G1
	if base.B2i32(C == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	h = c
j:
	F = m.G1
	if F == 0 {
		c = h
		goto f
	}
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto c
a:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + j
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + j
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
	d = y
	goto e
g:
	m.StepsLeft = b - 1
	A = Fn11064(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		i = 0
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4283(m, c, 3)
	a = m.M
	b = m.StepsLeft
	g = 1
	E = m.G1
	if E == g {
		i = g
		goto a
	}
	h = D
	goto j
}
func Fn8645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q, n int32
	var R, o, p, S, q, h, T, U, V, W, X, i, Y, Z, aa, e int32
	var r, s, ab, ac, ad, ae, af, ag, ah, t, ai, u, aj, f, g, ak int32
	var v, j, al, am, c, an, k, w, ao, x, y, ap, aq, ar, as, at int32
	var au, l, av, aw, ax, z, ay, A, az, aA, aB, aC, aD, aE, B, aF int32
	var aG, aH, aI, aJ int32
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	n = 0
e:
	R = m.G1
	o = 0
	if base.B2i32(R == o)&base.B2i32(o <= d+1073741824) != 0 {
		goto f
	}
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(n == q) != 0 {
		goto g
	}
	A = d
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto c
j:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + B
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + B
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto e
f:
	p = 1
	m.StepsLeft = b
	return d<<(uint(p)%32) | p
g:
	h = 0
	T = m.G1
	if T == 2 {
		goto k
	}
	e = d
	r = h
	s = h
l:
	ab = m.G1
	if ab == 2 {
		goto m
	}
	t = h
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	f = r
	g = s
p:
	ak = m.G1
	v = 0
	if base.B2i32(ak == v)|base.B2i32(t == v) != 0 {
		goto q
	}
	c = f
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G1
	if ay == 1 {
		goto j
	}
	A = z
	goto h
k:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = Y
	r = Z
	s = aa
	goto l
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	z = 0
	goto a
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	t = ah
	goto n
o:
	u = e >> 31
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	f = aj
	g = u ^ e - u
	goto p
q:
	j = 1
	m.StepsLeft = b - 1
	al = Fn4204(m, f, j, j)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == j {
		goto t
	}
	c = al
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&16384 != 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	x = k
	y = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = y
	if e < 0 {
		goto w
	}
x:
	z = c
	goto a
u:
	w = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
	y = g
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = x & -8193
	goto x
i:
	m.StepsLeft = b
	return A
}
func Fn8656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	var l, n, d, o, e, p, q, r, f, s, h, i, t, u, v, g int32
	var w, c, b, x, j, k, y int32
	l = 0
	n = l1 >> 31
	d = l1 ^ n - n
	if l0 != 0 {
		goto b
	}
	y = d
c:
	m.StepsLeft = a
	return y
b:
	o = l0 >> 31
	e = l0 ^ o - o
	if l1 == 0 {
		goto d
	}
	if (e|d)&1 == 0 {
		goto e
	}
	t = e
	u = d
	v = l
f:
	g = t
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	if g&w == 0 {
		g = int32(uint32(g) >> (uint(w) % 32))
		goto g
	}
	c = g
	b = u
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	if b&x == 0 {
		b = int32(uint32(b) >> (uint(x) % 32))
		goto a
	}
	if uint32(c) < uint32(b) {
		goto h
	}
	j = b
i:
	if uint32(b) < uint32(c) {
		goto j
	}
	k = b - c
k:
	if k != 0 {
		c = j
		b = k
		goto a
	}
	y = j << (uint(v) % 32)
	goto c
d:
	m.StepsLeft = a
	return e
e:
	p = e
	q = d
	r = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 1
	s = r + f
	h = int32(uint32(q) >> (uint(f) % 32))
	i = int32(uint32(p) >> (uint(f) % 32))
	if (h|i)&f == 0 {
		p = i
		q = h
		r = s
		goto l
	}
	t = i
	u = h
	v = s
	goto f
h:
	j = c
	goto i
j:
	k = c - b
	goto k
}
func Fn8752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn8753(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn8813(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, L, N, O, P, Q, R, S, B, T, U, V, W, X, Y, Z int32
	var C, aa, ab, o, h, ac, D, i, ad, ae, af, ag, ah, e, ai, aj int32
	var ak, al, am, f, d, E, F, p, an, ao, ap, aq, ar, as, at, j int32
	var au, av, G, aw, ax, q, c, ay, k, az, H, aA, aB, l, aC, aD int32
	var n, aE, aF, I, aG, r, aH, aI, aJ, s, t, u, aK, J, aL, aM int32
	var aN, v, w, x, y, z, aO, aP, aQ, aR, aS, aT, g, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, a7, a8 int32
	_ = aL
	A = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	B = A
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	C = A
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	h = B
i:
	ac = m.G1
	D = 0
	if base.B2i32(ac == D)|base.B2i32(C == D) != 0 {
		goto j
	}
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	B = S
	goto e
n:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + K
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = h
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + K
	m.StepsLeft = b
	return
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = Z
	goto g
h:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	h = o
	goto i
j:
	i = 0
	ad = m.G1
	if ad == 2 {
		goto o
	}
	f = 25208711
	d = h
	E = i
	F = i
	p = i
p:
	an = m.G1
	if an == 2 {
		goto q
	}
	j = i
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	q = E
	c = F
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	k = q
v:
	az = m.G1
	H = 0
	if base.B2i32(az == H)|base.B2i32(j == H) != 0 {
		goto w
	}
	l = k
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	n = p
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	r = d
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	s = f
	t = r
	u = l
D:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
b:
	aN = m.G1
	if aN == 0 {
		goto F
	}
c:
	aX = m.G1
	if aX == 1 {
		goto n
	}
	goto k
o:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ai
	d = am
	E = aj
	F = ak
	p = al
	goto p
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	goto c
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto r
s:
	av = m.G0
	G = av - 16
	m.G0 = G
	m.StepsLeft = b - 1
	aw = Fn11007(m)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = base.B2i32(ax == 2)
	c = G
	goto t
u:
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	k = c + 8
	goto v
w:
	m.StepsLeft = b - 1
	aA = Fn11129(m, k)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = f
		w = d
		x = k
		y = p
		z = 0
		goto a
	}
	l = aA
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aD
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn5074(m, 0, l, n, f, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		v = f
		w = d
		x = l
		y = n
		z = I
		goto a
	}
	r = aF
	goto B
C:
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	s = aI
	t = aJ
	u = c + 12
	goto D
E:
	J = 1
	m.StepsLeft = b - 1
	aL = Fn10984(m, s, t, J, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == J {
		v = s
		w = t
		x = u
		y = n
		z = 2
		goto a
	}
	goto b
F:
	m.G0 = c + 16
	goto c
l:
	m.G0 = h + 16
	goto m
}
func Fn8825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn7654(m, d, 6, 25221607, 25221344)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn8916(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, z, i, j, A, d, h, B, k, l, C, s, n, t, D int32
	var E, u, v, e, o, F, p, q, w, G, H, x, y, f, r, I int32
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	switch z - 5 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		f = g
	case 3, 4:
		goto h
	case 5:
		goto i
	}
a:
	m.StepsLeft = a
	return f
c:
	I = *(*int32)(unsafe.Add(b, uint32(c+r)))
	c = I
	goto e
j:
	m.StepsLeft = a
	return 3
g:
	x = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if base.I32_popcnt(x) != 1 {
		f = g
		goto a
	}
	y = base.I32_ctz(x)
	if uint32(y-1) < 4 {
		goto k
	}
	if y != 0 {
		f = g
		goto a
	}
	f = 2
	goto a
f:
	H = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if H == 0 {
		f = g
		goto a
	}
	r = 8
	goto c
i:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if G&128 != 0 {
		goto j
	}
	r = 20
	goto c
h:
	i = c
	j = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(i+4)))
	d = A
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	switch B - 5 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		e = h
	case 3, 4:
		goto p
	case 5:
		goto q
	}
b:
	p = e
r:
	if uint32(j) < uint32(p) {
		goto s
	}
	q = j
t:
	w = *(*int32)(unsafe.Add(b, uint32(i+8)))
	if w != 0 {
		i = w
		j = q
		goto l
	}
	f = q
	goto a
d:
	F = *(*int32)(unsafe.Add(b, uint32(d+o)))
	d = F
	goto m
u:
	p = 3
	goto r
o:
	u = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if base.I32_popcnt(u) != 1 {
		e = h
		goto b
	}
	v = base.I32_ctz(u)
	if uint32(v-1) < 4 {
		goto v
	}
	if v != 0 {
		e = h
		goto b
	}
	e = 2
	goto b
n:
	E = *(*int32)(unsafe.Add(b, uint32(d+16)))
	if E == 0 {
		e = h
		goto b
	}
	o = 8
	goto d
q:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d+4))))
	if D&128 != 0 {
		goto u
	}
	o = 20
	goto d
p:
	k = d
	l = h
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(k+4)))
	m.StepsLeft = a - 1
	s = Fn8916(m, C)
	b = m.M
	a = m.StepsLeft
	if uint32(l) < uint32(s) {
		goto x
	}
	n = l
y:
	t = *(*int32)(unsafe.Add(b, uint32(k+8)))
	if t != 0 {
		k = t
		l = n
		goto w
	}
	e = n
	goto b
x:
	n = s
	goto y
v:
	o = 24
	goto d
s:
	q = p
	goto t
k:
	r = 24
	goto c
}
func Fn8921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, f, u, l, n, o, d, v, p, g, h, w, q int32
	var r, s, t, x, e int32
	i = -5
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	c = k + j
	if c < 0 {
		e = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	l = 1
	if uint32(f) <= uint32(l) {
		goto c
	}
	n = f
d:
	o = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = o << 1
	if uint32(d) < uint32(c) {
		o = d
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 2147483647
	if uint32(p) <= uint32(d) {
		goto f
	}
	g = d
g:
	m.StepsLeft = b - 1
	h = Fn12727(m, v, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = w
	r = h
h:
	*(*int32)(unsafe.Add(a, uint32(q+r))) = l1
	s = 0
	t = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(x) {
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	e = s
a:
	m.StepsLeft = b
	return e
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = k
	r = u
	goto h
c:
	n = l
	goto d
f:
	g = p
	goto g
}
func Fn8922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, f, u, l, n, o, d, v, p, g, h, w, q int32
	var r, s, t, x, e int32
	i = -5
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	c = k + j
	if c < 0 {
		e = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	l = 1
	if uint32(f) <= uint32(l) {
		goto c
	}
	n = f
d:
	o = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = o << 1
	if uint32(d) < uint32(c) {
		o = d
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 2147483647
	if uint32(p) <= uint32(d) {
		goto f
	}
	g = d
g:
	m.StepsLeft = b - 1
	h = Fn12727(m, v, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = w
	r = h
h:
	*(*int32)(unsafe.Add(a, uint32(q+r))) = l1
	s = 0
	t = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(x) {
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	e = s
a:
	m.StepsLeft = b
	return e
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = k
	r = u
	goto h
c:
	n = l
	goto d
f:
	g = p
	goto g
}
func Fn8923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, j, c, f, u, k, l, n, d, v, o, g, h, w, p int32
	var q, r, s, x, e int32
	t = l1
	i = -5
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = j + 2
	if c < 0 {
		e = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	k = 1
	if uint32(f) <= uint32(k) {
		goto c
	}
	l = f
d:
	n = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = n << 1
	if uint32(d) < uint32(c) {
		n = d
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 2147483647
	if uint32(o) <= uint32(d) {
		goto f
	}
	g = d
g:
	m.StepsLeft = b - 1
	h = Fn12727(m, v, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = w
	q = h
h:
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(t)
	r = 0
	s = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(c) <= uint32(x) {
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	e = r
a:
	m.StepsLeft = b
	return e
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = j
	q = u
	goto h
c:
	l = k
	goto d
f:
	g = o
	goto g
}
func Fn8926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, f, u, l, n, o, d, v, p, g, h, w, q int32
	var r, s, t, x, e int32
	i = -5
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	c = k + j
	if c < 0 {
		e = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	l = 1
	if uint32(f) <= uint32(l) {
		goto c
	}
	n = f
d:
	o = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = o << 1
	if uint32(d) < uint32(c) {
		o = d
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 2147483647
	if uint32(p) <= uint32(d) {
		goto f
	}
	g = d
g:
	m.StepsLeft = b - 1
	h = Fn12727(m, v, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = w
	r = h
h:
	*(*int32)(unsafe.Add(a, uint32(q+r))) = l1
	s = 0
	t = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(x) {
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	e = s
a:
	m.StepsLeft = b
	return e
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = k
	r = u
	goto h
c:
	n = l
	goto d
f:
	g = p
	goto g
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 0
	m.StepsLeft = b - 1
	Fn9109(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, p, q, d, e, f, r, s, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, g, G, H, I int32
	i = m.G1
	if i == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(r == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = o
	e = p
	f = q
	goto c
g:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 12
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
	goto e
f:
	m.StepsLeft = b - 1
	Fn9109(m, d, e, f, -1)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn9155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var e, l, f, c, g, n, h, o, p, q int32
	var i, r, v, d, w, x, y, j, s, t, z, u, k int64
	e = 0
	i = *(*int64)(unsafe.Add(b, uint32(l0)))
	if l2 == e {
		k = i
		goto a
	}
	l = l2 & 3
	if 4 <= uint32(l2) {
		goto b
	}
	s = i
	n = e
c:
	h = l1 + n
	t = s
	o = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int64(*(*uint8)(unsafe.Add(b, uint32(h))))
	u = (t ^ z) * 1099511628211
	p = 1
	q = o - p
	if q != 0 {
		h = h + p
		t = u
		o = q
		goto d
	}
	k = u
a:
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
b:
	r = i
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l1 + f
	v = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = 1099511628211
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	y = int64(*(*uint8)(unsafe.Add(b, uint32(c+3))))
	j = ((((r^v)*d^w)*d^x)*d ^ y) * d
	g = f + 4
	if l2&-4 != g {
		r = j
		f = g
		goto e
	}
	if l == 0 {
		k = j
		goto a
	}
	s = j
	n = g
	goto c
}
func Fn9160(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, k, x, y, c, l, z, A, B, C, D int32
	var E, F, n, G, H, f, I, o, J, K, L, g, N, p, h, i int32
	var q, O, d, P, Q, e, R, S, T, U, V, W, X, r, Y, Z int32
	var aa int32
	j = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	l = j
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	n = j
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	f = l
h:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(n == o) != 0 {
		goto i
	}
j:
	K = m.G1
	if K == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = x
	l = y
	goto d
m:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	f = H
	goto h
i:
	m.StepsLeft = b - 1
	Fn8002(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto m
	}
	goto j
k:
	L = m.G0
	g = L - 16
	m.G0 = g
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	if N != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn12724(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto l
n:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if p == 0 {
		goto o
	}
	d = p
p:
	if d == 0 {
		e = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if P != 0 {
		e = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5730(m, Q, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	R = Fn5612(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5730(m, R, c)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	h = Fn11124(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	i = 0
	if h == i {
		e = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if q == 0 {
		e = i
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d = O
	goto p
}
func Fn9187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn9227(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return base.B2i32(g != 2)
}
func Fn9233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn9234(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return base.B2i32(g != 2)
}
func Fn9254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, z, A, g, B, h, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn9263(m, c, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	g = z
	goto f
g:
	if g&-3 != 0 {
		goto i
	}
	h = 6
j:
	m.StepsLeft = b
	return h
i:
	h = 0
	goto j
}
func Fn9359(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, o, p, q, r, s, e, t, u, v, w, x, y, z int32
	var f, A, g, h, c, B, i, j, C, D, E, F, G, H, I, k int32
	var J, K, L, N, O int32
	_ = C
	d = 0
	l = m.G1
	if l == 2 {
		goto b
	}
	e = d
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	f = d
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	c = e
g:
	B = m.G1
	i = 0
	if base.B2i32(B == i)|base.B2i32(f == i) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	e = s
	goto c
i:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + k
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + k
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto e
f:
	g = l0 + 260
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	c = h
	goto g
h:
	j = 0
	m.StepsLeft = b - 1
	C = Fn9360(m, c, j)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn9362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn9398(m, c, 27867776, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn9406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn9398(m, c, 27867784, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn9428(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn9544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, v, w, x, i, y, z, c, j, A, B, C, D, E int32
	var F, G, k, H, l, d, e, I, n, f, J, o, p, g, K, q int32
	var L, N, r, O, P, Q, R, S, T, U, s, V, W, X int32
	h = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	j = h
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	k = h
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	g = j
h:
	K = m.G1
	q = 0
	if base.B2i32(K == q)|base.B2i32(k == q) != 0 {
		goto i
	}
	r = c
j:
	O = m.G1
	if O == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = y
	j = z
	goto d
l:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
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
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	d = c + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if I&8220 != 0 {
		goto n
	}
	o = e
o:
	p = o
p:
	g = p
	goto h
b:
	switch c {
	case 0:
		d = 28510228
		goto a
	default:
	case 2:
		goto q
	case 6:
		goto r
	}
	if c&1 != 0 {
		goto s
	}
	l = 28511708
t:
	d = l
	goto a
r:
	d = 28510224
	goto a
q:
	d = 28510220
	goto a
s:
	l = 28510156
	goto t
m:
	p = 0
	goto p
n:
	n = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(n+20)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if J&8220 != 0 {
		n = f
		goto u
	}
	o = f
	goto o
i:
	m.StepsLeft = b - 1
	L = Fn9541(m, g, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto l
	}
	r = L
	goto j
k:
	m.StepsLeft = b
	return r
}
func Fn9560(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, s, t, c, u, v, w, x, y, z, A int32
	var g, B, C, D, h, i, d, E, j, e, F, G, k, H, I, J int32
	var K, L, N, l, O, P, Q, R, S int32
	f = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	c = l0
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	g = f
d:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	h = D & 8
f:
	if h != 0 {
		goto g
	}
	i = 1
h:
	d = 0
	E = m.G1
	if base.B2i32(E == d)|base.B2i32(g == d) != 0 {
		goto i
	}
	j = d
j:
	if j != 0 {
		goto k
	}
	k = c
l:
	H = m.G1
	if H == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto b
n:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = N + l
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + l
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = A
	goto d
e:
	h = f
	goto f
g:
	i = B
	goto h
i:
	j = i
	goto j
k:
	e = 0
	m.StepsLeft = b - 1
	F = Fn9511(m, e, c, e)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto n
	}
	k = F
	goto l
m:
	m.StepsLeft = b
	return k
}
func Fn9694(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, G, H, I, J, o, K, L, c, p, N, O, P, Q, R int32
	var S, T, q, U, V, f, W, g, X, r, h, Y, i, d, s, t int32
	var u, v, j, w, x, y, k, z, A, Z, e, B, l, aa, C, ab int32
	var ac, D, ad, ae, af, ag, ah, ai, aj, E, ak, al, am int32
	n = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	p = n
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	q = n
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	l = p
h:
	aa = m.G1
	C = 0
	if base.B2i32(aa == C)|base.B2i32(q == C) != 0 {
		goto i
	}
	D = c
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = K
	p = L
	goto d
l:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 8
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	q = T
	goto f
g:
	if c&3 == 0 {
		d = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto m
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if W == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		e = g
		goto b
	}
	r = 3
	h = c + r
	if h&r == 0 {
		d = h
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		e = h
		goto b
	}
	i = c + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	s = d - 5
	t = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	j = t + u
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = j
		goto n
	}
	y = v
	k = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z != 0 {
		y = A
		k = k + z
		goto o
	}
	e = A
b:
	B = e - c
p:
	l = B
	goto h
m:
	B = 0
	goto p
i:
	m.StepsLeft = b - 1
	ab = Fn9693(m, c, l)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto l
	}
	D = ab
	goto j
k:
	m.StepsLeft = b
	return D
}
func Fn9714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, c, r, s, t, u, v, w, x, d int32
	var y, e, z, A, B, f, C, g, D, h, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	j = m.G1
	if j == 2 {
		goto b
	}
	c = l0
c:
	r = m.G1
	if r == 2 {
		goto d
	}
	d = 0
e:
	y = m.G1
	e = 0
	if base.B2i32(y == e)|base.B2i32(d == e) != 0 {
		goto f
	}
g:
	A = m.G1
	if base.B2i32(A == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
	g = c
i:
	D = m.G1
	if D == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q
	goto c
a:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return 0
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto e
f:
	m.StepsLeft = b - 1
	Fn9548(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		h = 0
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	B = Fn9655(m, c)
	a = m.M
	b = m.StepsLeft
	f = 1
	C = m.G1
	if C == f {
		h = f
		goto a
	}
	g = B
	goto i
j:
	m.StepsLeft = b
	return g
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, f, B, C, D, g, h, i, E, F, G, H int32
	var I, J, K, L, r, s, N, O, P, Q, R, c, S, T, U, V int32
	var W, j, k, l, n, t, X, Y, Z, aa, ab, ac, ad, u, ae, af int32
	var d, o, p, ag, v, ah, ai, aj, ak, al, am, an, ao, e, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, q, az, aA, aB int32
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
	h = l1
	i = l2
c:
	E = m.G1
	F = m.G1
	if F == 2 {
		goto d
	}
	r = 0
e:
	if base.B2i32(E == 0)|base.B2i32(r == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = B
	h = C
	i = D
	goto c
h:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	r = L
	goto e
f:
	s = 0
	N = m.G1
	if N == 2 {
		goto i
	}
	j = g
	k = h
	l = 3
	n = 1
	t = s
j:
	X = m.G1
	if X == 2 {
		goto k
	}
	u = s
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	o = l
	p = t
n:
	ag = m.G1
	v = 0
	if base.B2i32(ag == v)|base.B2i32(u == v) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
a:
	as = m.G1
	if as == 1 {
		goto h
	}
	goto g
i:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = S
	k = T
	l = U
	n = V
	t = W
	goto j
r:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
	goto a
k:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	u = ad
	goto l
m:
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	o = d + 8
	p = d
	goto n
o:
	m.StepsLeft = b - 1
	Fn10946(m, j, k, 9, o, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto r
	}
	goto p
q:
	m.G0 = p + 16
	goto a
}
func Fn9910(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, aj, ak, h, al, am, an, ao, ap, aq, ar, p int32
	var as, z, A, at, au, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE int32
	var aF, aG, q, aH, B, aI, C, aJ, i, aK, j, aL, aM, D, E, F int32
	var k, aN, G, aO, aP, l, r, aQ, H, aR, aS, g, aT, aU, s, aV int32
	var I, aW, aX, J, K, aY, aZ, a0, a1, a2, L, a3, a4, a5, a6, a7 int32
	var N, a8, n, a9, t, ba, bb, bc, bd, be, u, bf, bg, bh, e, O int32
	var P, bi, bj, bk, bl, bm, bn, bo, v, bp, Q, bq, R, br, o, f int32
	var bs, S, bt, bu, d, bv, bw, bx, T, w, by, U, bz, bA, V, W int32
	var X, Y, bB, bC, bD, bE, bF, bG, x, bH, bI, bJ, y, Z, bK, aa int32
	var bL, ab, ac, bM, bN, bO, bP, bQ, ad, bR, bS, bT, bU, bV int32
	ae = m.G1
	if ae == 2 {
		goto h
	}
	h = l0
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	p = 0
k:
	as = m.G1
	z = 0
	if base.B2i32(as == z)|base.B2i32(p == z) != 0 {
		goto l
	}
	n = h
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	aa = n
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto i
d:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ac
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ad
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ad
	m.StepsLeft = b
	return 0
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto k
l:
	A = 0
	at = m.G1
	if at == 2 {
		goto q
	}
	c = h
r:
	aA = m.G1
	if aA == 2 {
		goto s
	}
	q = A
t:
	aH = m.G1
	if aH != 0 {
		goto u
	}
	B = base.B2i32(c == 0)
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
x:
	aQ = m.G1
	H = 0
	if base.B2i32(aQ == H)|base.B2i32(q == H) != 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	g = c
a:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	s = g
C:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = m.G1
	if a8 == 1 {
		ab = h
		ac = 0
		goto d
	}
	n = N
	goto m
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	c = az
	goto r
f:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + L
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = J
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + L
	N = 0
	goto e
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = aG
	goto t
u:
	B = A
	goto v
w:
	if B != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&31 != 2 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if aJ&32 == 0 {
		goto G
	}
	D = c
	E = C
H:
	if E&65536 != 0 {
		goto I
	}
	F = 96
J:
	k = *(*int32)(unsafe.Add(a, uint32(F+D)))
	aN = base.B2i32(k == 2)
	if k == 2 {
		g = aN
		goto a
	}
	G = k + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if aO&1 == 0 {
		goto K
	}
	l = G
L:
	if l == 0 {
		g = l
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if r == 2 {
		g = r
		goto a
	}
	N = r
	goto e
b:
	goto x
G:
	i = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK&8223 != 8194 {
		g = i
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn7608(m, i)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j+94))))
	if aL&32 == 0 {
		i = j
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	D = j
	E = aM
	goto H
I:
	F = 104
	goto J
K:
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	l = aP
	goto L
y:
	m.StepsLeft = b - 1
	Fn5069(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		J = c
		K = 0
		goto f
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aU = *(*int32)(unsafe.Add(a, _consts[45]))
	s = aU
	goto C
D:
	m.StepsLeft = b - 1
	Fn5066(m, s, 25185958, 0)
	a = m.M
	b = m.StepsLeft
	I = 1
	aW = m.G1
	if aW == I {
		J = s
		K = I
		goto f
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = 0
	ba = m.G1
	if ba == 2 {
		goto N
	}
	e = n
	O = t
	P = t
O:
	bi = m.G1
	if bi == 2 {
		goto P
	}
	v = t
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	o = O
	f = P
S:
	bs = m.G1
	S = 0
	if base.B2i32(bs == S)|base.B2i32(v == S) != 0 {
		goto T
	}
	d = o
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	w = e
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(v == 1) != 0 {
		goto X
	}
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	bK = m.G1
	if bK == Z {
		ab = n
		ac = Z
		goto d
	}
	aa = y
	goto o
N:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bf
	O = bh
	P = bg
	goto O
g:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Y
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	y = 0
	goto c
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto Q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&8192 != 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	R = bq
ab:
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	o = br
	f = R
	goto S
aa:
	R = int32(uint32(Q)>>15) & 127
	goto ab
T:
	m.StepsLeft = b - 1
	bt = Fn3994(m, o, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		W = e
		X = o
		Y = 0
		goto g
	}
	d = bt
	goto U
V:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bw&32 != 0 {
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+20)))
	T = bx
ad:
	w = T
	goto W
ac:
	T = e + 12
	goto ad
X:
	m.StepsLeft = b - 1
	Fn3998(m, d, 0, f, w, d)
	a = m.M
	b = m.StepsLeft
	U = 1
	bz = m.G1
	if bz == U {
		W = w
		X = d
		Y = U
		goto g
	}
	goto Y
Z:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		y = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V&-4161537 | f<<15
	y = d
	goto c
p:
	m.StepsLeft = b
	return aa
}
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	_ = A
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	A = Fn9957(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9916(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, T, U, V, W, t, X, Y, c, u, Z, aa, ab, ac, ad int32
	var ae, af, v, ag, ah, f, ai, g, aj, w, h, ak, j, d, x, y int32
	var z, A, k, B, C, D, l, E, F, al, e, G, n, am, H, I int32
	var an, ao, ap, aq, ar, o, as, at, au, i, p, J, av, aw, ax, ay int32
	var az, aA, aB, K, aC, aD, q, aE, L, N, aF, aG, O, aH, aI, aJ int32
	var aK, aL, aM, aN, r, aO, aP, aQ, P, aR, Q, aS, aT, aU, aV, aW int32
	var aX, aY, R, aZ, a0, a1 int32
	s = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	u = s
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	v = s
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	n = u
i:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(v == H) != 0 {
		goto j
	}
	Q = c
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = X
	u = Y
	goto e
m:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	v = af
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto n
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		e = g
		goto b
	}
	w = 3
	h = c + w
	if h&w == 0 {
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	x = d - 5
	y = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	k = y + z
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = k
		goto o
	}
	D = A
	l = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al != 0 {
		D = F
		l = l + E
		goto p
	}
	e = F
b:
	G = e - c
q:
	n = G
	goto i
n:
	G = 0
	goto q
j:
	I = 0
	an = m.G1
	if an == 2 {
		goto r
	}
	i = c
	p = n
	J = I
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	K = I
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	q = J
w:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(K == L) != 0 {
		goto x
	}
	O = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		goto m
	}
	Q = P
	goto k
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = as
	p = at
	J = au
	goto s
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	P = 0
	goto c
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	q = aD
	goto w
x:
	N = 0
	m.StepsLeft = b - 1
	aF = Fn9535(m, q, i, p, N)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto A
	}
	O = aF
	goto y
z:
	P = O
	goto c
l:
	m.StepsLeft = b
	return Q
}
func Fn9923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, C, D, n, E, F, d, g, G, H, I, J, K, L int32
	var N, O, o, p, P, Q, R, S, T, h, U, V, W, c, i, q int32
	var X, Y, Z, aa, ab, ac, ad, r, ae, af, e, f, j, ag, s, t int32
	var ah, ai, k, aj, ak, al, u, am, v, an, ao, ap, aq, ar, as, l int32
	var at, au, av, w, aw, x, ax, ay, az, aA, aB, aC, aD, y, aE, aF int32
	var aG int32
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	g = l1
c:
	G = m.G1
	H = m.G1
	if H == 2 {
		goto d
	}
	o = 0
e:
	if base.B2i32(G == 0)|base.B2i32(o == 0) != 0 {
		goto f
	}
	x = d
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = E
	g = F
	goto c
i:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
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
	o = O
	goto e
f:
	p = 0
	P = m.G1
	if P == 2 {
		goto j
	}
	c = d
	i = g
	q = p
k:
	X = m.G1
	if X == 2 {
		goto l
	}
	r = p
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	f = i
	j = q
o:
	ag = m.G1
	s = 0
	if base.B2i32(ag == s)|base.B2i32(r == s) != 0 {
		goto p
	}
	k = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto i
	}
	x = w
	goto g
j:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = U
	i = V
	q = W
	goto k
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = t
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	w = 0
	goto a
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto m
n:
	af = m.G0
	e = af - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	f = e + 12
	j = e
	goto o
p:
	t = 0
	m.StepsLeft = b - 1
	ah = Fn9920(m, c, f, t)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto s
	}
	k = ah
	goto q
r:
	if k < 0 {
		goto t
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if ak&4064 != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+20)))
	u = al
v:
	am = *(*int32)(unsafe.Add(a, uint32(u+k<<2)))
	v = am
w:
	m.G0 = j + 16
	w = v
	goto a
t:
	v = 2
	goto w
u:
	u = c + 16
	goto v
h:
	m.StepsLeft = b
	return x
}
func Fn9942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn9954(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 1
	m.StepsLeft = b - 1
	z = Fn9954(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == g {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, j, w, x, d, e, k, l, n, o, p, f, q, r, g, s int32
	var t, h, u, v, y, i int32
	c = 0
	j = l0 + 20
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if w&1 == c {
		goto b
	}
	d = j
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e <= 0 {
		i = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = 2
	n = k + e<<(uint(l)%32)
	o = 1
	p = e - o
	f = p & l1
	q = *(*int32)(unsafe.Add(a, uint32(n+f<<(uint(l)%32))))
	if int32(uint32(q)>>(uint(o)%32)) != l1 {
		goto d
	}
	v = f
e:
	y = *(*int32)(unsafe.Add(a, uint32(k+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	i = 1
a:
	m.StepsLeft = b
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	d = x
	goto c
d:
	r = f
	g = 1
	s = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&1 == 0 {
		i = c
		goto a
	}
	t = 1
	h = (r + g) & p
	u = *(*int32)(unsafe.Add(a, uint32(n+h<<2)))
	if l1 != int32(uint32(u)>>(uint(t)%32)) {
		r = h
		g = g + t
		s = u
		goto f
	}
	v = h
	goto e
}
func Fn10170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10201(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, T, U, g, V, W, X, Y, Z, aa, ab, p int32
	var ac, v, h, ad, ae, af, ag, ah, i, ai, aj, ak, al, c, d, f int32
	var w, am, an, ao, ap, aq, ar, as, q, at, e, au, av, x, y, z int32
	var j, k, aw, r, A, ax, B, ay, az, aA, C, aB, D, l, n, aC int32
	var aD, s, aE, E, aF, aG, F, G, H, I, aH, aI, aJ, aK, aL, aM int32
	var o, aN, aO, aP, J, aQ, t, aR, u, aS, aT, K, L, aU, aV, aW int32
	var aX, aY, N, aZ, a0, a1, a2, a3 int32
	_ = aS
	O = m.G1
	if O == 2 {
		goto f
	}
	g = l0
g:
	V = m.G1
	if V == 2 {
		goto h
	}
	p = 0
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(p == v) != 0 {
		goto j
	}
	t = g
k:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
b:
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + N
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + N
	m.StepsLeft = b
	return
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto i
j:
	h = 0
	ad = m.G1
	if ad == 2 {
		goto m
	}
	c = g
	d = 27874368
	f = h
	w = h
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	q = h
p:
	at = m.G1
	if at != 0 {
		goto q
	}
	e = base.B2i32(c == 0)
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	z = h
	j = f
	k = e
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
v:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(q == B) != 0 {
		goto w
	}
x:
	az = m.G1
	if az == 0 {
		goto y
	}
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	l = j
	n = k
a:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	s = d
C:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = m.G1
	if aQ == 1 {
		K = g
		L = 0
		goto c
	}
	t = J
	goto k
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ai
	d = aj
	f = al
	w = ak
	goto n
e:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = I
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	J = 0
	goto d
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	q = as
	goto p
q:
	e = w
	goto r
s:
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
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto t
u:
	r = z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if A != 0 {
		r = A
		goto G
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5106(m, k, d)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto e
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	C = c + 20
	if j&1 != 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aB
I:
	J = D
	goto d
H:
	D = C
	goto I
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aD
	goto C
D:
	m.StepsLeft = b - 1
	Fn5107(m, c, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aF = m.G1
	if aF == E {
		F = s
		G = l
		H = n
		I = E
		goto e
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = 1
	m.StepsLeft = b - 1
	aS = Fn10061(m, t, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == u {
		K = t
		L = u
		goto c
	}
	goto b
	goto b
}
func Fn10212(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, R, S, g, T, U, V, W, X, Y, Z, aa int32
	var s, h, ab, ac, ad, ae, af, i, ag, ah, ai, aj, c, d, f, t int32
	var ak, al, am, an, ao, ap, aq, p, ar, e, as, at, u, v, w, j int32
	var k, au, q, x, av, y, aw, ax, ay, z, az, A, l, n, aA, aB int32
	var r, aC, B, aD, aE, C, D, E, F, aF, aG, aH, aI, aJ, aK, o int32
	var aL, aM, aN, G, aO, H, aP, I, J, aQ, aR, aS, aT, aU, K, aV int32
	var aW, aX, aY, aZ int32
	L = m.G1
	if L == 2 {
		goto d
	}
	g = l0
e:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto f
	}
	s = 0
g:
	if base.B2i32(T == 0)|base.B2i32(s == 0) != 0 {
		goto h
	}
	H = g
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
	goto e
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + K
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = g
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + K
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aa
	goto g
h:
	h = 0
	ab = m.G1
	if ab == 2 {
		goto l
	}
	c = g
	d = 27874368
	f = h
	t = h
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	p = h
o:
	ar = m.G1
	if ar != 0 {
		goto p
	}
	e = base.B2i32(c == 0)
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	w = h
	j = f
	k = e
s:
	au = m.G1
	if au == 0 {
		goto t
	}
u:
	av = m.G1
	y = 0
	if base.B2i32(av == y)|base.B2i32(p == y) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	l = j
	n = k
a:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	r = d
B:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	H = G
	goto i
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ag
	d = ah
	f = aj
	t = ai
	goto m
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = F
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	G = 0
	goto b
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = aq
	goto o
p:
	e = t
	goto q
r:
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
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		l = f
		n = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = u & -2
	w = v
	j = u
	k = v
	goto s
t:
	q = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == q {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto F
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5106(m, k, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		C = d
		D = j
		E = k
		F = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = c + 20
	if j&1 != 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	A = az
H:
	G = A
	goto b
G:
	A = z
	goto H
A:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aB
	goto B
C:
	m.StepsLeft = b - 1
	Fn5107(m, c, r)
	a = m.M
	b = m.StepsLeft
	B = 1
	aD = m.G1
	if aD == B {
		C = r
		D = l
		E = n
		F = B
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+160))))
	J = 3
	m.StepsLeft = b
	return int32(uint32(I&16)>>4) | base.B2i32(I&J == J)
}
func Fn10228(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var f, z, A, g, c, B, h, i, C, D, E, F, G, H, j, I int32
	var J, K, L, N int32
	d = 0
	k = m.G1
	if k == 2 {
		goto b
	}
	e = d
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	f = d
e:
	z = m.G1
	if z == 0 {
		goto f
	}
	c = e
g:
	B = m.G1
	h = 0
	if base.B2i32(B == h)|base.B2i32(f == h) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto c
i:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + j
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + j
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
	f = y
	goto e
f:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(A+560)))
	if g&-3 == 0 {
		goto a
	}
	c = g
	goto g
h:
	i = 0
	m.StepsLeft = b - 1
	Fn5974(m, c, 4720, i)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10280(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, g, S, T, U, V, W, X, Y, Z int32
	var s, h, aa, ab, ac, ad, ae, i, af, ag, ah, ai, c, d, f, t int32
	var aj, ak, al, am, an, ao, ap, p, aq, e, ar, as, u, v, w, j int32
	var k, at, q, x, au, y, av, aw, ax, z, ay, A, l, n, az, aA int32
	var r, aB, B, aC, aD, C, D, E, F, aE, aF, aG, aH, aI, aJ, o int32
	var aK, aL, aM, G, aN, H, aO, aP, I, aQ, aR, aS, aT, aU, J, aV int32
	var aW, aX, aY, aZ int32
	K = m.G1
	if K == 2 {
		goto d
	}
	g = l0
e:
	S = m.G1
	T = m.G1
	if T == 2 {
		goto f
	}
	s = 0
g:
	if base.B2i32(S == 0)|base.B2i32(s == 0) != 0 {
		goto h
	}
	H = g
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = R
	goto e
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + J
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = g
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + J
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
	s = Z
	goto g
h:
	h = 0
	aa = m.G1
	if aa == 2 {
		goto l
	}
	c = g
	d = 27874368
	f = h
	t = h
m:
	aj = m.G1
	if aj == 2 {
		goto n
	}
	p = h
o:
	aq = m.G1
	if aq != 0 {
		goto p
	}
	e = base.B2i32(c == 0)
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	w = h
	j = f
	k = e
s:
	at = m.G1
	if at == 0 {
		goto t
	}
u:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(p == y) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	l = j
	n = k
a:
	az = m.G1
	if az == 0 {
		goto A
	}
	r = d
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		goto k
	}
	H = G
	goto i
l:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = af
	d = ag
	f = ai
	t = ah
	goto m
c:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = F
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	G = 0
	goto b
n:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = ap
	goto o
p:
	e = t
	goto q
r:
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
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		l = f
		n = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = u & -2
	w = v
	j = u
	k = v
	goto s
t:
	q = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == q {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto F
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5106(m, k, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		C = d
		D = j
		E = k
		F = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = c + 20
	if j&1 != 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ay
H:
	G = A
	goto b
G:
	A = z
	goto H
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aA
	goto B
C:
	m.StepsLeft = b - 1
	Fn5107(m, c, r)
	a = m.M
	b = m.StepsLeft
	B = 1
	aC = m.G1
	if aC == B {
		C = r
		D = l
		E = n
		F = B
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H+160))))
	if aP&3 != 0 {
		goto I
	}
	I = 0
J:
	m.StepsLeft = b
	return I
I:
	I = 6
	goto J
}
func Fn10281(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y int32
	var s, h, Z, aa, ab, ac, ad, i, ae, af, ag, ah, c, d, f, t int32
	var ai, aj, ak, al, am, an, ao, p, ap, e, aq, ar, u, v, w, j int32
	var k, as, q, x, at, y, au, av, aw, z, ax, A, l, n, ay, az int32
	var r, aA, B, aB, aC, C, D, E, F, aD, aE, aF, aG, aH, aI, o int32
	var aJ, aK, aL, G, aM, H, aN, aO, aP, aQ, aR, aS, aT, I, aU, aV int32
	var aW, aX, aY int32
	J = m.G1
	if J == 2 {
		goto d
	}
	g = l0
e:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto f
	}
	s = 0
g:
	if base.B2i32(R == 0)|base.B2i32(s == 0) != 0 {
		goto h
	}
	H = g
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto e
k:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + I
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = g
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + I
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = Y
	goto g
h:
	h = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	c = g
	d = 27874368
	f = h
	t = h
m:
	ai = m.G1
	if ai == 2 {
		goto n
	}
	p = h
o:
	ap = m.G1
	if ap != 0 {
		goto p
	}
	e = base.B2i32(c == 0)
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	w = h
	j = f
	k = e
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	y = 0
	if base.B2i32(at == y)|base.B2i32(p == y) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	l = j
	n = k
a:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	r = d
B:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto k
	}
	H = G
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ae
	d = af
	f = ah
	t = ag
	goto m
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
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	G = 0
	goto b
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	p = ao
	goto o
p:
	e = t
	goto q
r:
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
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		l = f
		n = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = u & -2
	w = v
	j = u
	k = v
	goto s
t:
	q = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == q {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto F
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5106(m, k, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = d
		D = j
		E = k
		F = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = c + 20
	if j&1 != 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ax
H:
	G = A
	goto b
G:
	A = z
	goto H
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	r = az
	goto B
C:
	m.StepsLeft = b - 1
	Fn5107(m, c, r)
	a = m.M
	b = m.StepsLeft
	B = 1
	aB = m.G1
	if aB == B {
		C = r
		D = l
		E = n
		F = B
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(H+160))))
	m.StepsLeft = b
	return aO << 26 >> 31 & 6
}
func Fn10283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y int32
	var s, h, Z, aa, ab, ac, ad, i, ae, af, ag, ah, c, d, f, t int32
	var ai, aj, ak, al, am, an, ao, p, ap, e, aq, ar, u, v, w, j int32
	var k, as, q, x, at, y, au, av, aw, z, ax, A, l, n, ay, az int32
	var r, aA, B, aB, aC, C, D, E, F, aD, aE, aF, aG, aH, aI, o int32
	var aJ, aK, aL, G, aM, H, aN, aO, aP, aQ, aR, aS, aT, I, aU, aV int32
	var aW, aX, aY int32
	J = m.G1
	if J == 2 {
		goto d
	}
	g = l0
e:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto f
	}
	s = 0
g:
	if base.B2i32(R == 0)|base.B2i32(s == 0) != 0 {
		goto h
	}
	H = g
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto e
k:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + I
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = g
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + I
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = Y
	goto g
h:
	h = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	c = g
	d = 27874368
	f = h
	t = h
m:
	ai = m.G1
	if ai == 2 {
		goto n
	}
	p = h
o:
	ap = m.G1
	if ap != 0 {
		goto p
	}
	e = base.B2i32(c == 0)
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	w = h
	j = f
	k = e
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	y = 0
	if base.B2i32(at == y)|base.B2i32(p == y) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	l = j
	n = k
a:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	r = d
B:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto k
	}
	H = G
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ae
	d = af
	f = ah
	t = ag
	goto m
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
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	G = 0
	goto b
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	p = ao
	goto o
p:
	e = t
	goto q
r:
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
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		l = f
		n = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = u & -2
	w = v
	j = u
	k = v
	goto s
t:
	q = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == q {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto F
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5106(m, k, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = d
		D = j
		E = k
		F = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = c + 20
	if j&1 != 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ax
H:
	G = A
	goto b
G:
	A = z
	goto H
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	r = az
	goto B
C:
	m.StepsLeft = b - 1
	Fn5107(m, c, r)
	a = m.M
	b = m.StepsLeft
	B = 1
	aB = m.G1
	if aB == B {
		C = r
		D = l
		E = n
		F = B
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(H+160))))
	m.StepsLeft = b
	return aO << 25 >> 31 & 6
}
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn11430(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn11432(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, q, ab, ac, ad, ae, af, ag, ah, ai int32
	var C, e, aj, ak, al, am, an, f, ao, ap, aq, ar, as, c, g, h int32
	var D, E, at, au, av, aw, ax, ay, az, r, aA, aB, F, d, i, aC int32
	var aD, G, H, u, j, k, aE, s, v, w, aF, I, aG, aH, J, aI int32
	var K, aJ, t, aK, l, n, o, aL, L, aM, aN, N, O, P, aO, aP int32
	var aQ, x, aR, aS, aT, y, z, A, B, aU, aV, aW, aX, aY, aZ, p int32
	var a0, a1, a2, Q, a3, R, a4, a5, S, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd, be, bf int32
	U = m.G1
	if U == 2 {
		goto d
	}
	q = l0
e:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto f
	}
	C = 0
g:
	if base.B2i32(ab == 0)|base.B2i32(C == 0) != 0 {
		goto h
	}
	R = q
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = q
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + T
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = ai
	goto g
h:
	e = 0
	aj = m.G1
	if aj == 2 {
		goto l
	}
	c = q
	g = e
	h = e
	D = e
	E = e
m:
	at = m.G1
	if at == 2 {
		goto n
	}
	r = e
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	d = D
	i = E
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	u = g
	j = h
	k = d
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	w = u
u:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(r == I) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	J = w
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	l = J
	n = j
	o = k
a:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	N = l
	O = n
	P = o
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	x = N
F:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		goto k
	}
	R = Q
	goto i
l:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ao
	g = ap
	h = as
	D = aq
	E = ar
	goto m
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	Q = 0
	goto c
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = az
	goto o
p:
	aB = m.G0
	F = aB - 16
	m.G0 = F
	d = base.B2i32(c == 0)
	i = F
	goto q
r:
	if d != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	if c&3 != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		l = g
		n = h
		o = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	u = H
	j = G
	k = H
	goto s
t:
	s = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27870816 {
		J = s
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if v != 0 {
		s = v
		goto J
	}
	w = v
	goto u
v:
	m.StepsLeft = b - 1
	Fn5106(m, k, 27870816)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		y = w
		z = j
		A = k
		B = 0
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = c + 20
	if j&1 == 0 {
		goto K
	}
	t = K
L:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(t+28))))
	if aK&14336 == 6144 {
		N = t
		O = j
		P = k
		goto D
	}
	m.G0 = i + 16
	Q = t
	goto c
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	t = aJ
	goto L
A:
	m.StepsLeft = b - 1
	Fn5107(m, c, 25267278)
	a = m.M
	b = m.StepsLeft
	L = 1
	aM = m.G1
	if aM == L {
		y = l
		z = n
		A = o
		B = L
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aQ = Fn7609(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	x = aP
	goto F
G:
	m.StepsLeft = b - 1
	Fn5066(m, x, 25386648, i)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		y = x
		z = O
		A = P
		B = 2
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(R+28))))
	if a5&14336 == 2048 {
		goto M
	}
	S = 0
N:
	m.StepsLeft = b
	return S
M:
	S = 6
	goto N
}
func Fn10476(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, E, F, r, G, H, I, J, K, L, N int32
	var s, O, P, f, Q, t, g, R, S, T, U, V, d, W, X, Y int32
	var Z, h, i, j, u, aa, ab, ac, ad, ae, af, ag, v, ah, ai, c int32
	var k, l, aj, w, n, ak, al, am, an, ao, ap, aq, ar, as, e, at int32
	var au, av, aw, ax, o, ay, p, az, x, aA, aB, aC, aD, aE, y, aF int32
	var aG, aH, aI, aJ int32
	_ = ak
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	r = q
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	s = q
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	f = r
g:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(s == t) != 0 {
		goto h
	}
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	r = F
	goto c
l:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + y
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = f
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + y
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
	s = N
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	f = P
	goto g
h:
	g = 0
	R = m.G1
	if R == 2 {
		goto m
	}
	h = f
	i = 4901
	j = g
	u = g
n:
	aa = m.G1
	if aa == 2 {
		goto o
	}
	v = g
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	k = i
	l = u
r:
	aj = m.G1
	w = 0
	if base.B2i32(aj == w)|base.B2i32(v == w) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto l
	}
	goto i
m:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = W
	i = X
	j = Y
	u = Z
	goto n
v:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = n
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	goto a
o:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = ag
	goto p
q:
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto r
s:
	n = 0
	m.StepsLeft = b - 1
	ak = Fn9434(m, h, 4453, n, k, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto v
	}
	goto t
u:
	m.G0 = l + 16
	goto a
j:
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	ay = *(*int32)(unsafe.Add(a, uint32(o+20)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(p) {
		goto w
	}
	x = 0
x:
	m.StepsLeft = b - 1
	Fn5830(m, ay, int32(int64(x)+int64(int32(12)<<(uint(p)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5830(m, o, 24)
	a = m.M
	b = m.StepsLeft
	goto k
w:
	az = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[48])))
	x = az << 2
	goto x
}
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn10509(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn10583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10584(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn10600(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, P, Q, d, R, S, T, U, V, W, X, k int32
	var Y, t, e, Z, aa, ab, ac, ad, f, ae, af, ag, ah, g, l, n int32
	var o, ai, aj, ak, al, am, an, ao, p, ap, aq, h, ar, u, v, as int32
	var at, c, au, av, aw, ax, q, r, s, ay, az, w, aA, x, aB, y int32
	var z, A, B, C, aC, aD, aE, aF, aG, aH, i, aI, aJ, aK, D, aL int32
	var j, aM, aN, E, aO, F, aP, G, H, aQ, aR, aS, aT, aU, I, aV int32
	var aW, aX, aY, aZ int32
	J = m.G1
	if J == 2 {
		goto d
	}
	d = l0
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	k = 0
g:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(k == t) != 0 {
		goto h
	}
	j = d
i:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	F = j
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto e
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + I
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + I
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
	k = X
	goto g
h:
	e = 0
	Z = m.G1
	if Z == 2 {
		goto m
	}
	g = d
	l = e
	n = e
	o = e
n:
	ai = m.G1
	if ai == 2 {
		goto o
	}
	p = e
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
	h = g
r:
	ar = m.G1
	u = 0
	if base.B2i32(ar == u)|base.B2i32(p == u) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	c = h
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	q = l
	r = n
	s = o
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	x = c
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		G = d
		H = 0
		goto a
	}
	j = D
	goto i
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ae
	l = ah
	n = af
	o = ag
	goto n
c:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	D = 0
	goto b
o:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	p = ao
	goto p
q:
	if g != 0 {
		c = g
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	h = aq
	goto r
s:
	v = 0
	m.StepsLeft = b - 1
	Fn5066(m, h, 25235251, v)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		y = h
		z = l
		A = n
		B = o
		C = v
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	aw = Fn12708(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn4609(m)
	a = m.M
	b = m.StepsLeft
	q = aw
	r = ax
	s = av
	goto x
y:
	m.StepsLeft = b - 1
	az = Fn9504(m, s, c, q, r)
	a = m.M
	b = m.StepsLeft
	w = 1
	aA = m.G1
	if aA == w {
		y = c
		z = q
		A = r
		B = s
		C = w
		goto c
	}
	x = az
	goto z
A:
	D = x
	goto b
j:
	m.StepsLeft = b - 1
	aN = Fn10597(m, j)
	a = m.M
	b = m.StepsLeft
	E = 1
	aO = m.G1
	if aO == E {
		G = j
		H = E
		goto a
	}
	F = aN
	goto k
l:
	m.StepsLeft = b
	return F
}
func Fn10604(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var f, z, A, c, B, g, h, C, D, i, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	d = 0
	k = m.G1
	if k == 2 {
		goto b
	}
	e = d
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	f = d
e:
	z = m.G1
	if z == 0 {
		goto f
	}
	c = e
g:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto h
	}
i:
	D = m.G1
	if D == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto c
k:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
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
	f = y
	goto e
f:
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	c = A
	goto g
h:
	h = 0
	m.StepsLeft = b - 1
	Fn10024(m, c, 4945, h)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto k
	}
	goto i
j:
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	E = *(*int32)(unsafe.Add(a, uint32(i+12)))
	m.StepsLeft = b - 1
	Fn5733(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5733(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
	goto a
}
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, f, r, s, c, g, t, u, v, w, x, y int32
	var z, h, A, i, B, d, e, C, j, D, E, F, G, H, I, J int32
	var K, k, L, N, O int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	g = l1
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	d = c
	e = g
f:
	C = m.G1
	j = 0
	if base.B2i32(C == j)|base.B2i32(h == j) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = r
	g = s
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(i+24)))
	d = i
	e = B
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn10668(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10673(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn10677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10673(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn10678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10679(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn10696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn10693(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, p, q, d, e, f, r, s, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	_ = z
	i = m.G1
	if i == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(r == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = o
	e = p
	f = q
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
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
	goto e
f:
	m.StepsLeft = b - 1
	z = Fn10693(m, d, e, f)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn10741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 1
	h = 0
	m.StepsLeft = b - 1
	A = Fn10742(m, c, d, e, e, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 0
	h = 1
	m.StepsLeft = b - 1
	A = Fn10742(m, c, d, e, h, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, h, e, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	h = 1
	e = 0
	m.StepsLeft = b - 1
	A = Fn10742(m, c, d, h, e, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, e, r, s, t, u, v, w int32
	var x, y, g, d, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	e = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	d = 1
	m.StepsLeft = b - 1
	z = Fn10742(m, c, e, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == d {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn10746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 1
	h = 0
	m.StepsLeft = b - 1
	A = Fn10742(m, c, d, e, h, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 1
	h = 0
	m.StepsLeft = b - 1
	A = Fn10763(m, c, d, e, e, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == e {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, c, d, s, t, u, v, w, x int32
	var y, z, g, e, h, A, B, i, C, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(s == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
	goto d
e:
	e = 0
	h = 1
	m.StepsLeft = b - 1
	A = Fn10763(m, c, d, e, h, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == h {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, c, e, r, s, t, u, v, w int32
	var x, y, g, d, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = p
	e = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	d = 1
	m.StepsLeft = b - 1
	z = Fn10763(m, c, e, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == d {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn10769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, e, f, c, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, H, g, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	e = l0
	f = l1
	c = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = p
	f = q
	c = r
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	i = 1
	m.StepsLeft = b - 1
	Fn10770(m, c, e, f, i, 255)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == i {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return c
}
func Fn10772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, e, f, c, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, H, g, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	e = l0
	f = l1
	c = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = p
	f = q
	c = r
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn10770(m, c, e, f, i, 255)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return c
}
func Fn10773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, e, f, c, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, H, g, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	e = l0
	f = l1
	c = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = p
	f = q
	c = r
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	i = 256
	m.StepsLeft = b - 1
	Fn10770(m, c, e, f, i, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return c
}
func Fn10795(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, d int32
	var z, f, A, B, e, C, g, D, h, i, E, F, G, H, I, j int32
	var J, K, L, N, O int32
	k = m.G1
	if k == 2 {
		goto c
	}
	c = l0
d:
	s = m.G1
	if s == 2 {
		goto e
	}
	d = 0
f:
	z = m.G1
	f = 0
	if base.B2i32(z == f)|base.B2i32(d == f) != 0 {
		goto g
	}
h:
	B = m.G1
	if B != 0 {
		goto i
	}
	e = c + 4
j:
	C = m.G1
	if base.B2i32(C == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto d
b:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + j
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + j
	m.StepsLeft = b
	return
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto f
g:
	m.StepsLeft = b - 1
	Fn5706(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		h = c
		i = 0
		goto b
	}
	goto h
i:
	e = c
	goto j
k:
	m.StepsLeft = b - 1
	Fn5706(m, e)
	a = m.M
	b = m.StepsLeft
	g = 1
	D = m.G1
	if D == g {
		h = e
		i = g
		goto b
	}
	goto a
	goto a
}
func Fn10824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10828(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, H, I, J, K, u, L, N, O, P, Q, R, S int32
	var v, T, U, w, x, q, V, y, r, W, X, Y, Z, aa, k, ab int32
	var ac, ad, ae, e, l, z, n, af, ag, ah, ai, aj, ak, al, f, am int32
	var an, ao, ap, aq, j, ar, as, A, at, au, c, av, aw, ax, o, ay int32
	var az, B, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, s, C, aJ, aK int32
	var aL, aM, g, h, i, aN, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, D, a3, a4, a5, a6, a7 int32
	_, _ = aE, aH
	t = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	u = t
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	v = t
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	q = u
g:
	V = m.G1
	y = 0
	if base.B2i32(V == y)|base.B2i32(v == y) != 0 {
		goto h
	}
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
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
	u = K
	goto c
k:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + D
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + D
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	v = S
	goto e
f:
	U = m.G0
	w = U - 16
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	q = x
	goto g
h:
	r = 0
	W = m.G1
	if W == 2 {
		goto l
	}
	e = q
	l = 1
	z = r
	n = r
m:
	af = m.G1
	if af == 2 {
		goto n
	}
	f = r
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	j = z
q:
	ar = m.G1
	if ar|l == 0 {
		goto r
	}
	as = m.G1
	A = 0
	if base.B2i32(as == A)|base.B2i32(f == A) != 0 {
		goto s
	}
	c = n
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	o = l
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	d = o
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	s = d
	C = c
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
G:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
K:
	aW = m.G1
	if aW == 1 {
		goto k
	}
	goto i
l:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = ab
	l = ae
	z = ac
	n = ad
	goto m
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = i
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	goto K
n:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	f = al
	goto o
p:
	an = 2
	*(*uint8)(unsafe.Add(a, uint32(e+84))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+212)))
	j = aq
	goto q
r:
	s = j
	C = n
	goto E
s:
	m.StepsLeft = b - 1
	at = Fn11417(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = l
		h = n
		i = 0
		goto a
	}
	c = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	ax = Fn7608(m, aw)
	a = m.M
	b = m.StepsLeft
	o = ax
	goto v
w:
	m.StepsLeft = b - 1
	az = Fn7621(m, o)
	a = m.M
	b = m.StepsLeft
	B = 1
	aA = m.G1
	if aA == B {
		g = o
		h = c
		i = B
		goto a
	}
	d = az
	goto x
y:
	m.StepsLeft = b - 1
	Fn7611(m, d, j)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		g = d
		h = c
		i = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn10692(m, d, 3537, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		g = d
		h = c
		i = 3
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	aH = Fn10692(m, d, 3553, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = d
		h = c
		i = 4
		goto a
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e+76))) = s
	goto G
H:
	m.StepsLeft = b - 1
	Fn10824(m, e, 6)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = s
		h = C
		i = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, e, L, N, O, P, Q, R, S, p int32
	var T, U, l, g, V, q, W, r, X, n, Y, s, d, f, Z, t int32
	var aa, ab, h, ac, u, ad, ae, c, i, j, af, v, ag, w, x, ah int32
	var ai, aj, ak, al, y, am, an, o, k, ao, ap, aq, ar, as, at, au int32
	var z, av, aw, A, ax, B, ay, az, aA, aB, aC, aD, aE, aF, C, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, D, aR, aS, aT, aU, aV int32
	E = m.G1
	if E == 2 {
		goto d
	}
	e = l0
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	p = 0
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	j = e
i:
	af = m.G1
	if j != 0 {
		goto j
	}
	v = 1
k:
	if v != 0 {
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
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto e
o:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + D
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + D
	m.StepsLeft = b
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto g
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&2 == 0 {
		goto p
	}
	s = e
q:
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if f == d {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(Z)>>12)&31 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		c = d
	case 5:
		goto t
	}
a:
	i = c
b:
	j = i
	goto i
p:
	l = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if g == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(V)>>12)&31 - 1 {
	case 0:
		c = g
		goto a
	default:
	case 5:
		goto v
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l-4)))
	n = X & -4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y&2 == 0 {
		l = n
		goto u
	}
	s = n
	goto q
v:
	q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if W&15 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if r != 0 {
		c = r
		goto a
	}
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if h == 0 {
		c = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(uint32(ac)>>12)&31 - 1 {
	case 0:
		goto w
	default:
		c = d
		goto a
	case 5:
		goto x
	}
r:
	i = f
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa&15 != 0 {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t+12)))
	i = ab
	goto b
w:
	c = h
	goto a
x:
	u = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ad&15 != 0 {
		c = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u+12)))
	i = ae
	goto b
j:
	v = af
	goto k
l:
	ag = m.G1
	w = 0
	if base.B2i32(ag == w)|base.B2i32(p == w) != 0 {
		goto y
	}
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	goto m
y:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto B
	}
	o = 25272573
	k = x
C:
	ao = m.G1
	if ao == 2 {
		goto D
	}
	z = x
E:
	av = m.G1
	if av == 0 {
		goto F
	}
G:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(z == B) != 0 {
		goto H
	}
I:
	az = m.G1
	if az == 0 {
		goto J
	}
K:
	aJ = m.G1
	if aJ == 1 {
		goto o
	}
	goto z
B:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = am
	k = an
	goto C
L:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	goto K
D:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto E
F:
	aw = m.G0
	A = aw - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	goto G
H:
	m.StepsLeft = b - 1
	Fn5094(m, o, k)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto L
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5097(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return j
}
func Fn10859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn10875(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn10871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn10872(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn10917(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, g, o, h, p, q, i, r, f, j, k, s, l, t int32
	var u, n int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c <= e {
		goto a
	}
	if c != 1 {
		goto b
	}
	j = e
c:
	k = 12
	s = *(*int32)(unsafe.Add(a, uint32(l0+k+j*k)))
	l = s + 4
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == 10 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 10
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 12
	m.StepsLeft = b - 1
	Fn5830(m, l0, u*n+n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	d = l0 + 24
	g = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-12)))
	h = o + 4
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 10 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q + 4
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 10 {
		goto g
	}
h:
	f = g + 2
	if c&2147483646 != f {
		d = d + 24
		g = f
		goto d
	}
	if c&1 == 0 {
		goto a
	}
	j = f
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = 10
	goto h
}
func Fn10938(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, o, p, f, q, r, c, g, s, t, u, v, w int32
	var x, y, h, z, A, d, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N int32
	_ = C
	e = 0
	k = m.G1
	if k == 2 {
		goto b
	}
	c = l0
	g = e
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	h = e
e:
	z = m.G1
	if z == 0 {
		goto f
	}
	d = g
g:
	B = m.G1
	i = 0
	if base.B2i32(B == i)|base.B2i32(h == i) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = q
	g = r
	goto c
i:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 8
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
	goto e
f:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	d = A + 628
	goto g
h:
	m.StepsLeft = b - 1
	C = Fn9431(m, d, c, 5018, c)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn10989(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, c, p, q, r, d, e, f, s, t, u, v int32
	var w, x, y, z, h, i, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
	e = q
	f = r
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	i = 0
	m.StepsLeft = b - 1
	Fn11006(m, d, e, f, i)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn11039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, g, z, A, h, B, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	z = Fn10967(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	h = z
	goto f
g:
	m.StepsLeft = b
	return h
}
func Fn11084(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, T, U, V, W, t, X, Y, c, u, Z, aa, ab, ac, ad int32
	var ae, af, v, ag, ah, f, ai, g, aj, w, h, ak, j, d, x, y int32
	var z, A, k, B, C, D, l, E, F, al, e, G, n, am, H, I int32
	var an, ao, ap, aq, ar, o, as, at, au, i, p, J, av, aw, ax, ay int32
	var az, aA, aB, K, aC, aD, q, aE, L, N, aF, aG, O, aH, aI, aJ int32
	var aK, aL, aM, aN, r, aO, aP, aQ, P, aR, Q, aS, aT, aU, aV, aW int32
	var aX, aY, R, aZ, a0, a1 int32
	s = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	u = s
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	v = s
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	n = u
i:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(v == H) != 0 {
		goto j
	}
	Q = c
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = X
	u = Y
	goto e
m:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	v = af
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto n
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		e = g
		goto b
	}
	w = 3
	h = c + w
	if h&w == 0 {
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	x = d - 5
	y = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	k = y + z
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = k
		goto o
	}
	D = A
	l = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al != 0 {
		D = F
		l = l + E
		goto p
	}
	e = F
b:
	G = e - c
q:
	n = G
	goto i
n:
	G = 0
	goto q
j:
	I = 0
	an = m.G1
	if an == 2 {
		goto r
	}
	i = c
	p = n
	J = I
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	K = I
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	q = J
w:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(K == L) != 0 {
		goto x
	}
	O = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		goto m
	}
	Q = P
	goto k
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = as
	p = at
	J = au
	goto s
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	P = 0
	goto c
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	q = aD
	goto w
x:
	N = 0
	m.StepsLeft = b - 1
	aF = Fn9535(m, q, i, p, N)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto A
	}
	O = aF
	goto y
z:
	P = O
	goto c
l:
	m.StepsLeft = b
	return Q
}
func Fn11165(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, V, W, X, Y, Z, aa, ab, D, ac, ad, ae, af, ag, ah, ai int32
	var E, aj, ak, F, G, p, al, H, I, f, am, an, ao, ap, aq, g int32
	var ar, as, at, au, c, d, J, K, av, aw, ax, ay, az, aA, aB, h int32
	var aC, aD, q, L, N, aE, aF, O, i, P, j, aG, aH, aI, e, r int32
	var k, aJ, s, t, u, v, w, aK, Q, aL, aM, R, l, aN, n, aO int32
	var aP, S, aQ, x, aR, aS, T, aT, aU, y, z, A, B, aV, aW, aX int32
	var aY, aZ, a0, o, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, U, bb int32
	var bc, bd, be, bf int32
	C = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	D = C
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	E = C
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	p = D
h:
	al = m.G1
	H = 0
	if base.B2i32(al == H)|base.B2i32(E == H) != 0 {
		goto i
	}
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = ab
	goto d
l:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + U
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = p
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + U
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	E = ai
	goto f
g:
	ak = m.G0
	F = ak - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	p = G
	goto h
i:
	I = 2
	f = 0
	am = m.G1
	if am == I {
		goto m
	}
	c = p
	d = I
	J = f
	K = f
n:
	av = m.G1
	if av == 2 {
		goto o
	}
	h = f
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	i = J
	P = f
	j = K
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	v = i
	w = j
t:
	aK = m.G1
	Q = 0
	if base.B2i32(aK == Q)|base.B2i32(h == Q) != 0 {
		goto u
	}
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	R = v
	l = w
x:
	aN = m.G1
	if aN != 0 {
		goto y
	}
	n = c + 76
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	x = d
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
H:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto j
m:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ar
	d = as
	J = au
	K = at
	goto n
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	goto H
o:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto p
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = aD + 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = q + 28
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aE&2 != 0 {
		q = N
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L-4)))
	O = aF & -4
	i = base.B2i32(O == 0)
	P = O
	j = N
	goto r
s:
	if i != 0 {
		t = i
		u = j
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = aH + aI<<2
	r = j - 44
	if uint32(e) <= uint32(r) {
		t = e
		u = r
		goto b
	}
	k = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if P == aJ {
		R = e
		l = k
		goto x
	}
	s = k + 28
	if uint32(s) < uint32(e) {
		k = s
		goto J
	}
	t = e
	u = s
b:
	v = t
	w = u
	goto t
u:
	m.StepsLeft = b - 1
	Fn10852(m, 25245444, d, 2)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		y = d
		z = v
		A = w
		B = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n = R
	goto z
A:
	m.StepsLeft = b - 1
	aP = Fn11094(m, d, l, 2)
	a = m.M
	b = m.StepsLeft
	S = 1
	aQ = m.G1
	if aQ == S {
		y = d
		z = n
		A = l
		B = S
		goto a
	}
	x = aP
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	goto D
E:
	T = 2
	m.StepsLeft = b - 1
	Fn10824(m, c, T)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		y = x
		z = n
		A = l
		B = T
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, d, i, N, O, P, Q, R, S int32
	var T, U, r, s, V, W, X, Y, Z, j, aa, ab, ac, e, c, t int32
	var ad, ae, af, ag, ah, ai, aj, k, ak, f, al, am, g, an, u, v int32
	var ao, ap, l, aq, ar, h, n, o, as, at, w, au, x, av, y, z int32
	var A, B, aw, ax, ay, az, aA, aB, p, aC, aD, aE, C, aF, D, aG int32
	var aH, aI, aJ, aK, aL, aM, E, aN, aO, aP int32
	F = m.G1
	if F == 2 {
		goto c
	}
	d = l0
	i = l1
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(N == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
	D = d
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = K
	i = L
	goto d
j:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	r = U
	goto f
g:
	s = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	e = d
	c = i
	t = s
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	k = s
n:
	ak = m.G1
	if ak != 0 {
		goto o
	}
	f = base.B2i32(0 < e)
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	g = e
r:
	an = m.G1
	u = 0
	if base.B2i32(an == u)|base.B2i32(k == u) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	l = g
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	h = l
	n = c
	o = f
x:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	x = h
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = m.G1
	if aF == 1 {
		goto j
	}
	D = C
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = aa
	c = ab
	t = ac
	goto l
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = B
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	C = 0
	goto a
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto n
o:
	f = t
	goto p
q:
	if f != 0 {
		l = e
		goto v
	}
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	g = am
	goto r
s:
	v = 0
	m.StepsLeft = b - 1
	Fn5066(m, g, 25189591, v)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = c
		A = f
		B = v
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	h = l - 1
	n = ar
	o = c + 4
	goto x
y:
	m.StepsLeft = b - 1
	at = Fn9382(m, h, o, n, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	au = m.G1
	if au == w {
		y = h
		z = n
		A = o
		B = w
		goto b
	}
	x = at
	goto z
A:
	C = x
	goto a
i:
	m.StepsLeft = b
	return D
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, s, Q, R, S, t, u, v, T, U, V, W int32
	var X, Y, Z, aa, B, w, ab, ac, ad, ae, af, i, ag, ah, ai, aj int32
	var c, d, C, D, ak, al, am, an, ao, ap, aq, e, ar, as, E, x int32
	var f, at, au, F, y, av, G, z, aw, ax, g, ay, az, aA, H, aB int32
	var j, aC, aD, k, aE, aF, aG, l, aH, aI, aJ, h, aK, n, o, p int32
	var q, aL, aM, aN, aO, aP, aQ, r, aR, aS, aT, I, aU, J, aV, aW int32
	var aX, aY, aZ, a0, a1, A, a2, a3, a4 int32
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l0
	u = l1
	v = l2
e:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto f
	}
	B = 0
g:
	if base.B2i32(T == 0)|base.B2i32(B == 0) != 0 {
		goto h
	}
	J = t
i:
	aV = m.G1
	if aV == 0 {
		goto j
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
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	S = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = Q
	u = R
	v = S
	goto e
k:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = v
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aa
	goto g
h:
	w = 0
	ab = m.G1
	if ab == 2 {
		goto l
	}
	c = u
	d = v
	C = w
	D = w
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	e = w
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	x = C
	f = D
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	y = x
s:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(e == G) != 0 {
		goto t
	}
	g = y
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	j = c
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	k = d
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	l = j
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	h = l
a:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = m.G1
	if aU == 1 {
		goto k
	}
	J = I
	goto i
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ag
	d = aj
	C = ah
	D = ai
	goto m
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = q
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	I = 0
	goto c
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto o
p:
	as = m.G0
	E = as - 16
	m.G0 = E
	x = base.B2i32(c == 0)
	f = E
	goto q
r:
	if x != 0 {
		h = c
		goto a
	}
	if c&3 != 0 {
		h = c
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	F = au & 1
	if F != 0 {
		h = c
		goto a
	}
	y = F
	goto s
t:
	z = 0
	m.StepsLeft = b - 1
	aw = Fn8392(m, c, 4011, z, z)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		n = c
		o = d
		p = y
		q = z
		goto b
	}
	g = aw
	goto u
v:
	if g == 0 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto w
x:
	m.StepsLeft = b - 1
	aA = Fn9397(m, 25386295, f)
	a = m.M
	b = m.StepsLeft
	H = 1
	aB = m.G1
	if aB == H {
		n = c
		o = d
		p = g
		q = H
		goto b
	}
	j = aA
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, _consts[50]))
	k = aD
	goto A
B:
	m.StepsLeft = b - 1
	aF = Fn5070(m, k, j)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		n = j
		o = k
		p = g
		q = 2
		goto b
	}
	l = aF
	goto C
D:
	m.StepsLeft = b - 1
	Fn5240(m, l)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		n = l
		o = k
		p = g
		q = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = f + 16
	I = h
	goto c
j:
	m.StepsLeft = b
	return J
}
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l3
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = p
	e = r
	f = q
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn11382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l3
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.T0[d].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn11405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, p, q, h, r, s, i, t, u, c, d, j, v, k, e, f int32
	var l, w, x, n, o int32
	g = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	if p != q {
		goto a
	}
	h = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if r != s {
		goto a
	}
	i = 16
	t = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	if t != u {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != v {
		goto a
	}
	if d <= 0 {
		goto c
	}
	k = 8
	e = j + k
	f = c + k
	l = d
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != x {
		goto a
	}
	n = 4
	o = l - 1
	if o != 0 {
		e = e + n
		f = f + n
		l = o
		goto d
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
	goto a
}
func Fn11487(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, f, r, s, c, g, t, u, v, w, x int32
	var y, z, h, A, B, d, C, i, j, D, E, F, G, H, I, J int32
	var K, k, L, N, O int32
	_ = D
	e = 0
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
	g = e
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	h = e
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	d = g
g:
	C = m.G1
	i = 0
	if base.B2i32(C == i)|base.B2i32(h == i) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 8
	q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = r
	g = s
	goto c
i:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 8
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = B
	goto g
h:
	j = 0
	m.StepsLeft = b - 1
	D = Fn11485(m, c, d, j, 10)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn11493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, e int32
	var y, f, z, c, A, g, B, h, C, D, E, F, G, H, I, J int32
	var i, K, L, N, O, P int32
	j = m.G1
	if j == 2 {
		goto a
	}
	d = l0
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	e = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = d
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + i
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = z
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if B == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12570(m, 25326942, 25299016, 117, 25222753)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = m.G1
	if D == 1 {
		goto j
	}
	goto h
k:
	h = 28650696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, _consts[27])) = 28749008
	*(*int32)(unsafe.Add(a, _consts[28])) = 28650704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	m.StepsLeft = b - 1
	Fn12749(m, C)
	a = m.M
	b = m.StepsLeft
	goto l
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, p, q, d, e, f, r, s, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, g, H, I int32
	var J int32
	_ = z
	i = m.G1
	if i == 2 {
		goto b
	}
	d = l0
	e = l1
	f = l2
c:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(r == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = o
	e = p
	f = q
	goto c
g:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 12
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
	goto e
f:
	m.StepsLeft = b - 1
	z = Fn11551(m, d, e, f)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn11590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, p, C, D, f, g, E, F, G, H, I, J int32
	var K, q, L, N, h, O, r, s, P, Q, R, S, T, d, U, V int32
	var W, X, i, j, k, t, Y, Z, aa, ab, ac, ad, ae, u, af, ag int32
	var c, l, n, ah, v, o, ai, aj, ak, al, am, an, ao, ap, aq, e int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, w, aB, aC, aD int32
	_ = ai
	x = m.G1
	if x == 2 {
		goto b
	}
	f = l0
	g = l1
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	q = 0
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	h = f
g:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(q == r) != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = C
	g = D
	goto c
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	h = N
	goto g
h:
	s = 0
	P = m.G1
	if P == 2 {
		goto k
	}
	i = h
	j = 5291
	k = g
	t = s
l:
	Y = m.G1
	if Y == 2 {
		goto m
	}
	u = s
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	l = j
	n = t
p:
	ah = m.G1
	v = 0
	if base.B2i32(ah == v)|base.B2i32(u == v) != 0 {
		goto q
	}
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	au = m.G1
	if au == 1 {
		goto j
	}
	goto i
k:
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
	i = U
	j = V
	k = W
	t = X
	goto l
t:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = o
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	goto a
m:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	u = ae
	goto n
o:
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	l = c + 8
	n = c
	goto p
q:
	o = 0
	m.StepsLeft = b - 1
	ai = Fn9434(m, i, 4453, o, l, o)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto t
	}
	goto r
s:
	m.G0 = n + 16
	goto a
}
func Fn11595(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11605(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11618(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, d, c, r, s, t, u, v, w int32
	var x, g, y, e, z, h, A, B, C, D, E, F, G, i, H, I int32
	var J int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
	c = l1
c:
	r = m.G1
	if r == 2 {
		goto d
	}
	g = 0
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	e = c
g:
	z = m.G1
	h = 0
	if base.B2i32(z == h)|base.B2i32(g == h) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = p
	c = q
	goto c
i:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = x
	goto e
f:
	e = c<<1 ^ c>>31
	goto g
h:
	m.StepsLeft = b - 1
	Fn11617(m, d, e)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn11642(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11665(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11686(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11689(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11696(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11700(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11881(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11940(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11951(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11961(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12199(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, i, f, b, d, c, j, k, e, l, n int32
	h = 0
	i = l1 - l0
	if uint32(i) <= uint32(l1) {
		goto b
	}
	f = h
c:
	b = 0
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == l2 {
		n = l2
		goto e
	}
	if b == f {
		goto f
	}
	c = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	j = c - 48
	if uint32(j&255) <= 9 {
		e = j
		goto a
	}
	if uint32((c-97)&255) <= 5 {
		goto g
	}
	if 6 <= uint32((c-65)&255) {
		goto h
	}
	k = c - 55
i:
	e = k
a:
	l = b + 1
	if uint32(e) < uint32(l3) {
		b = l
		d = e + l3*d
		goto d
	}
	n = l - 1
e:
	*(*int32)(unsafe.Add(g, uint32(l4))) = n
	m.StepsLeft = a
	return d
b:
	f = i
	goto c
f:
	*(*int32)(unsafe.Add(g, uint32(l4))) = f
	m.StepsLeft = a
	return d
g:
	e = c - 87
	goto a
h:
	k = -1
	goto i
}
func Fn12242(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn12252(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn12253(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12264(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var f, y, z, c, A, g, h, B, C, D, E, F, G, H, I, i int32
	var J, K, L, N, O int32
	_ = B
	d = 0
	j = m.G1
	if j == 2 {
		goto a
	}
	e = d
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = d
d:
	y = m.G1
	if y == 0 {
		goto e
	}
	c = e
f:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(f == g) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
	goto b
j:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = I + i
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + i
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	B = Fn12666(m, 25393537, 33, h, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == h {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, B, U, V, k, l, W, X, Y, Z, aa, ab int32
	var ac, ad, C, x, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f int32
	var g, D, y, z, ao, ap, aq, ar, as, at, au, h, av, aw, E, c int32
	var ax, F, ay, az, d, aA, n, aB, aC, G, aD, i, aE, H, aF, aG int32
	var I, aH, o, p, q, aI, aJ, aK, aL, aM, A, r, aN, J, aO, aP int32
	var aQ, aR, s, t, u, v, w, aS, aT, aU, aV, aW, aX, j, aY, aZ int32
	var a0, K, a1, L, a2, N, a3, a4, a5, a6, a7, a8, O, a9, ba, bb int32
	P = m.G1
	if P == 2 {
		goto c
	}
	k = l0
	l = l1
d:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto e
	}
	C = 0
f:
	if base.B2i32(W == 0)|base.B2i32(C == 0) != 0 {
		goto g
	}
	L = k
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	V = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = U
	l = V
	goto d
j:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = ad
	goto f
g:
	x = 0
	ae = m.G1
	if ae == 2 {
		goto k
	}
	f = k
	g = l
	D = l
	y = x
	z = x
l:
	ao = m.G1
	if ao == 2 {
		goto m
	}
	h = x
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	c = D
p:
	ax = m.G1
	F = 0
	if base.B2i32(ax == F)|base.B2i32(h == F) != 0 {
		goto q
	}
	d = y
r:
	aA = m.G1
	if aA != 0 {
		goto s
	}
	n = c + 12
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	i = g
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	o = f
	p = i
	q = n
x:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	A = o
	r = d
B:
	aN = m.G1
	if A != 0 {
		goto C
	}
	J = 1
D:
	if J != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		goto j
	}
	L = K
	goto h
k:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	g = an
	D = ak
	y = al
	z = am
	goto l
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	K = 0
	goto b
m:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto n
o:
	aw = m.G0
	E = aw - 16
	m.G0 = E
	c = E
	goto p
q:
	m.StepsLeft = b - 1
	ay = Fn11854(m)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = f
		t = g
		u = y
		v = z
		w = 0
		goto a
	}
	d = ay
	goto r
s:
	n = z
	goto t
u:
	m.StepsLeft = b - 1
	aC = Fn12309(m, f, g, d, n)
	a = m.M
	b = m.StepsLeft
	G = 1
	aD = m.G1
	if aD == G {
		s = f
		t = g
		u = d
		v = n
		w = G
		goto a
	}
	i = aC
	goto v
w:
	H = i + 16
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aF&32 != 0 {
		goto H
	}
	I = H
I:
	aH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	o = I
	p = aH
	q = c + 4
	goto x
H:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aG
	goto I
y:
	m.StepsLeft = b - 1
	Fn12321(m, q, o, p, d, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		s = o
		t = p
		u = d
		v = q
		w = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn11855(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = base.B2i32(aM == 0)
	r = aL
	goto B
C:
	J = aN
	goto D
E:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	goto F
J:
	m.StepsLeft = b - 1
	Fn5240(m, r)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = A
		t = p
		u = r
		v = q
		w = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = c + 16
	K = r
	goto b
i:
	if L&-3 != 0 {
		goto M
	}
	N = 6
N:
	m.StepsLeft = b
	return N
M:
	N = 0
	goto N
}
func Fn12302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, y, f, z, A, g, B, h, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(r == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	B = m.G1
	if B == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
h:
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
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn12301(m, c, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto h
	}
	g = z
	goto f
g:
	if g&-3 != 0 {
		goto i
	}
	h = 6
j:
	m.StepsLeft = b
	return h
i:
	h = 0
	goto j
}
func Fn12353(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, a5, a6, a7, a8, a9, ba, k, bb, aw, l, bc, bd, be, bf, bg int32
	var n, bh, bi, bj, bk, bl, g, ax, ay, az, aA, bm, bn, bo, bp, bq int32
	var br, bs, y, bt, bu, aB, bv, bw, bx, z, c, A, B, by, C, bz int32
	var aC, bA, U, bB, bC, aD, bD, V, bE, W, bF, bG, bH, X, aE, bI int32
	var bJ, bK, Y, Z, aa, bL, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU int32
	var bV, p, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, h, aF, aG int32
	var aH, aI, b6, b7, b8, b9, ca, cb, cc, D, cd, ce, aJ, cf, cg, ch int32
	var E, d, F, G, ci, H, cj, aK, ck, ab, cl, cm, aL, cn, ac, co int32
	var ad, cp, cq, cr, ae, aM, cs, ct, cu, af, ag, ah, cv, cw, cx, cy int32
	var cz, cA, r, cB, cC, cD, aN, cE, cF, s, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN, cO, cP, i, aO, aP, aQ, aR, cQ, cR, cS, cT, cU, cV int32
	var cW, I, cX, cY, aS, cZ, c0, c1, J, e, K, L, c2, N, c3, aT int32
	var c4, ai, c5, c6, aU, c7, aj, c8, ak, c9, da, db, al, aV, dc, dd int32
	var de, am, an, ao, df, dg, dh, di, dj, dk, u, dl, dm, dn, do, dp int32
	var v, dq, dr, ds, dt, du, w, dv, dw, dx, dy, dz, j, aW, aX, aY int32
	var aZ, dA, dB, dC, dD, dE, dF, dG, O, dH, dI, a0, dJ, dK, dL, P int32
	var f, Q, R, dM, S, dN, a1, dO, ap, dP, dQ, a2, dR, aq, dS, ar int32
	var dT, dU, dV, as, a3, dW, dX, dY, at, au, av, dZ, d0, d1, d2, d3 int32
	var d4, x, d5, d6, d7, d8, T, d9, ea, eb, ec, ed int32
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = 0
k:
	bb = m.G1
	aw = 0
	if base.B2i32(bb == aw)|base.B2i32(k == aw) != 0 {
		goto l
	}
m:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = T
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto k
l:
	l = 0
	bc = m.G1
	if bc == 2 {
		goto t
	}
	g = 28366464
	ax = l
	ay = l
	az = l
	aA = l
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	y = l
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	z = ax
	c = ay
	A = az
	B = aA
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	C = z
A:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(y == aC) != 0 {
		goto B
	}
C:
	U = C
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	V = U
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	X = g
	aE = V
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(y == 2) != 0 {
		goto I
	}
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
f:
	bU = m.G1
	if bU == 1 {
		T = 0
		goto a
	}
	goto m
t:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = bh
	ax = bl
	ay = bi
	az = bj
	aA = bk
	goto u
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aa
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto f
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	y = bs
	goto w
x:
	bu = m.G0
	aB = bu - 16
	m.G0 = aB
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bx
	c = aB
	A = bv
	B = bw
	goto y
z:
	if z != 0 {
		U = z
		goto D
	}
	C = c + 12
	goto A
B:
	m.StepsLeft = b - 1
	Fn11467(m, C)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = g
		Z = C
		aa = 0
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	bC = Fn10480(m, B, A)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		Y = g
		Z = U
		aa = aD
		goto b
	}
	V = bC
	goto F
G:
	W = V + 12
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
		bH = *(*int32)(unsafe.Add(a, _consts[10]))
		X = bH
		aE = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == 0 {
		goto L
	}
M:
	m.G0 = c + 16
	goto f
L:
	m.StepsLeft = b - 1
	Fn11471(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto M
I:
	m.StepsLeft = b - 1
	Fn5066(m, X, 25289849, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Y = X
		Z = aE
		aa = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto N
	}
	h = 28366556
	aF = p
	aG = p
	aH = p
	aI = p
O:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	D = p
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	E = aF
	d = aG
	F = aH
	G = aI
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	H = E
U:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(D == aK) != 0 {
		goto V
	}
W:
	ab = H
X:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	ac = ab
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = h
	aM = ac
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(D == 2) != 0 {
		goto ac
	}
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
g:
	aN = 1
	cE = m.G1
	if cE == aN {
		T = aN
		goto a
	}
	goto o
N:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = b1
	aF = b5
	aG = b2
	aH = b3
	aI = b4
	goto O
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	goto g
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto Q
R:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ch
	d = aJ
	F = cf
	G = cg
	goto S
T:
	if E != 0 {
		ab = E
		goto X
	}
	H = d + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn11467(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		af = h
		ag = H
		ah = 0
		goto c
	}
	goto W
Y:
	m.StepsLeft = b - 1
	cm = Fn10480(m, G, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cn = m.G1
	if cn == aL {
		af = h
		ag = ab
		ah = aL
		goto c
	}
	ac = cm
	goto Z
aa:
	ad = ac + 12
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cp != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = G
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
		cr = *(*int32)(unsafe.Add(a, _consts[10]))
		ae = cr
		aM = ad
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	if cq == 0 {
		goto af
	}
ag:
	m.G0 = d + 16
	goto g
af:
	m.StepsLeft = b - 1
	Fn11471(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn5066(m, ae, 25289849, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = ae
		ag = aM
		ah = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto ah
	}
	i = 28366648
	aO = s
	aP = s
	aQ = s
	aR = s
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	I = s
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	J = aO
	e = aP
	K = aQ
	L = aR
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	N = J
ao:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(I == aT) != 0 {
		goto ap
	}
aq:
	ai = N
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	aj = ai
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	al = i
	aV = aj
av:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
h:
	do = m.G1
	if do == 1 {
		T = 2
		goto a
	}
	goto q
ah:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cL
	aO = cP
	aP = cM
	aQ = cN
	aR = cO
	goto ai
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	I = cW
	goto ak
al:
	cY = m.G0
	aS = cY - 16
	m.G0 = aS
	cZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = c1
	e = aS
	K = cZ
	L = c0
	goto am
an:
	if J != 0 {
		ai = J
		goto ar
	}
	N = e + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11467(m, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		am = i
		an = N
		ao = 0
		goto d
	}
	goto aq
as:
	m.StepsLeft = b - 1
	c6 = Fn10480(m, L, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		am = i
		an = ai
		ao = aU
		goto d
	}
	aj = c6
	goto at
au:
	ak = aj + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = L
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
		db = *(*int32)(unsafe.Add(a, _consts[10]))
		al = db
		aV = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da == 0 {
		goto az
	}
aA:
	m.G0 = e + 16
	goto h
az:
	m.StepsLeft = b - 1
	Fn11471(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5066(m, al, 25289849, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		am = al
		an = aV
		ao = 2
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = 0
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	j = 28366740
	aW = v
	aX = v
	aY = v
	aZ = v
aC:
	dA = m.G1
	if dA == 2 {
		goto aD
	}
	O = v
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	P = aW
	f = aX
	Q = aY
	R = aZ
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	S = P
aI:
	dN = m.G1
	a1 = 0
	if base.B2i32(dN == a1)|base.B2i32(O == a1) != 0 {
		goto aJ
	}
aK:
	ap = S
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(O == 1) != 0 {
		goto aM
	}
	aq = ap
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	as = j
	a3 = aq
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(O == 2) != 0 {
		goto aQ
	}
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
i:
	d8 = m.G1
	if d8 == 1 {
		T = 3
		goto a
	}
	goto s
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = dv
	aW = dz
	aX = dw
	aY = dx
	aZ = dy
	goto aC
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = av
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aD:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	O = dG
	goto aE
aF:
	dI = m.G0
	a0 = dI - 16
	m.G0 = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dL
	f = a0
	Q = dJ
	R = dK
	goto aG
aH:
	if P != 0 {
		ap = P
		goto aL
	}
	S = f + 12
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11467(m, S)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		at = j
		au = S
		av = 0
		goto e
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	dQ = Fn10480(m, R, Q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dR = m.G1
	if dR == a2 {
		at = j
		au = ap
		av = a2
		goto e
	}
	aq = dQ
	goto aN
aO:
	ar = aq + 12
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dT != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = R
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
		dV = *(*int32)(unsafe.Add(a, _consts[10]))
		as = dV
		a3 = ar
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	if dU == 0 {
		goto aT
	}
aU:
	m.G0 = f + 16
	goto i
aT:
	m.StepsLeft = b - 1
	Fn11471(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, as, 25289849, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		at = as
		au = a3
		av = 2
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, b, i, p, C, D, E, j, F, q, G, H, I, J, k int32
	var K, L, N, O, P, Q, R, r, S, T, U, V, W, X, Y, s int32
	var Z, t, d, l, aa, ab, u, ac, ad, ae, v, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, w, ap, aq, ar, as, at, g, x, n, e, y int32
	var z, au, av, aw, ax, A, ay, az, h, o, aA, aB, aC, aD, aE, aF int32
	f = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = f
	p = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	E = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	j = E
i:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F == 0 {
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	m.G1 = q
	G = dynamicOffset(m.G2)
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(J) < uint32(H) {
		goto j
	}
	k = 0
	K = m.G1
	if K == 2 {
		goto k
	}
	r = k
l:
	S = m.G1
	if S == 2 {
		goto m
	}
	s = k
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	d = r
	l = k
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	u = l
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
t:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(s == v) != 0 {
		goto u
	}
v:
	ag = m.G1
	if ag == 0 {
		goto w
	}
x:
	ah = m.G1
	if ah == 0 {
		goto y
	}
d:
	aj = m.G1
	if aj == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = b + 16
	m.StepsLeft = c
	return j
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, C, D)
	a = m.M
	c = m.StepsLeft
	j = p
	goto i
c:
	goto A
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aF
	p = j
	goto g
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if aE == 0 {
		goto c
	}
	goto e
a:
	m.G1 = 2
	m.G2 = o
	aA = dynamicOffset(m.G2)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if uint32(aD) < uint32(aB) {
		goto C
	}
	goto e
b:
	if g != 0 {
		o = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x != 0 {
		o = x
		goto a
	}
	n = b + 15
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e == 0 {
		goto D
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = z
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))))
	if ax == z {
		goto E
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = uint8(ay)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(az)
	h = e + 12
f:
	if h == 0 {
		goto B
	}
	o = h
	goto a
k:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto l
F:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + w
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + w
	g = 0
	goto b
m:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = Y
	goto n
o:
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	d = t
	l = base.B2i32(t == 0)
	goto p
q:
	if l != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	u = ab - 1
	goto r
s:
	switch u {
	case 0:
		goto x
	default:
	case 2:
		goto G
	}
	goto t
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	g = d
	goto b
u:
	m.StepsLeft = c - 1
	Fn12570(m, 25373412, 25299016, 220, 25282607)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto F
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = ai
	goto d
z:
	g = d
	goto b
D:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(y)
	h = y
	goto f
E:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(A)
	h = 0
	goto f
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, i, e, j, k int32
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if b == 0 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
		return c
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = d
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))))
	if i == d {
		e = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
		return 0
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	return b + 12
}
func Fn12389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, s, t, u, f, v, w, x, y int32
	var z, A, B, g, C, D, E, F, G, H, I, h, J, K, c, d int32
	var L, i, N, O, P, Q, R, S, T, U, j, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	_ = N
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	switch k {
	case 0:
		goto a
	case 1:
		goto b
	default:
	case 3:
		goto c
	}
	f = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	g = f
e:
	C = m.G1
	if C == 2 {
		goto f
	}
	h = f
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	d = g
i:
	L = m.G1
	i = 0
	if base.B2i32(L == i)|base.B2i32(h == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l0 + 98312
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[25])) = l0
	m.G1 = 1
	m.G2 = l0
	aa = dynamicOffset(m.G2)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(ad) < uint32(ab) {
		goto n
	}
	m.StepsLeft = b
	return -1
c:
	m.G1 = 0
	q = dynamicOffset(m.G2)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(t) < uint32(r) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	m.StepsLeft = b
	return u
b:
	m.G1 = 0
	l = dynamicOffset(m.G2)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(p) < uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = 2
		e = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = e
		m.StepsLeft = b
		return e
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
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
p:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = U + j
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + j
	goto m
f:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	h = I
	goto g
h:
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 108
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25241541
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25299016
	*(*int32)(unsafe.Add(a, uint32(c))) = 25373412
	d = c
	goto i
j:
	m.StepsLeft = b - 1
	N = Fn12660(m, 28479104, 25402416, d)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto p
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn12513(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12396(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, b, h, u, v, d, w, x int32
	var y, z, A, B, C, D, i, E, j, F, e, G, k, H, I, J int32
	var K, L, N, O, l, P, Q, R int32
	f = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	b = l0
	h = f
c:
	u = m.G0
	v = m.G1
	if v != 0 {
		goto d
	}
	d = u
e:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto f
	}
	i = f
g:
	if base.B2i32(w == 0)|base.B2i32(i == 0) != 0 {
		goto h
	}
	k = b
i:
	H = m.G1
	if H == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = c
	return 0
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = s
	h = t
	goto c
d:
	d = h
	goto e
f:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	switch E {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
	m.StepsLeft = c - 1
	Fn12570(m, 25373412, 25299016, 108, 25241541)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = m.G1
	if G == 1 {
		goto k
	}
	k = e
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b + 98312
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	m.StepsLeft = c - 1
	Fn12749(m, b)
	a = m.M
	c = m.StepsLeft
	e = -1
	goto a
n:
	m.StepsLeft = c - 1
	Fn12752(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	e = F
	goto a
m:
	m.StepsLeft = c - 1
	Fn12752(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	j = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = j
	e = j
	goto a
j:
	m.G0 = d
	m.StepsLeft = c
	return k
}
func Fn12452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = Fn12453(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}
func Fn12464(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var e, x, y, d, z, f, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	d = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn12483(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	d = x
	goto f
g:
	if d == 0 {
		goto i
	}
	if d == 76 {
		goto j
	}
	f = d
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.StepsLeft = b
	return -1
i:
	m.StepsLeft = b
	return 0
j:
	f = 8
	goto k
}
func Fn12465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var e, x, y, d, z, f, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	d = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn12496(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	d = x
	goto f
g:
	if d == 0 {
		goto i
	}
	if d == 76 {
		goto j
	}
	f = d
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.StepsLeft = b
	return -1
i:
	m.StepsLeft = b
	return 0
j:
	f = 28
	goto k
}
func Fn12477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Environ_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Environ_sizes_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Clock_res_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_filestat_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12487(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, c, p, q, r, s, t, u, v, w int32
	var f, x, y, g, z, A, B, C, D, E, F, h, G, H, I int32
	var J, d int64
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 12
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int64)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = J
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 12
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto d
e:
	m.StepsLeft = b - 1
	x = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, c, d)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	g = x
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_prestat_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_renumber(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Fd_tell(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = m.Wasi_snapshot_preview1.Random_get(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g & 65535
}
func Fn12572(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, d int32
	var A, B, f, C, D, E, F, G, H, I, J, K, e, L, N, O int32
	var P, Q, R, S, T, g, U, V, W, X, Y, Z, aa, h, ab, ac int32
	var ad, ae, af, i, ag, ah, j, ai, aj, ak, al, am, k, an, ao, ap int32
	var aq, ar int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	d = 0
e:
	A = m.G1
	if A != 0 {
	}
	B = m.G1
	f = 0
	if base.B2i32(B == f)|base.B2i32(d == f) != 0 {
		goto f
	}
g:
	D = m.G1
	if base.B2i32(D == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + k
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + k
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = z
	goto e
f:
	m.StepsLeft = b - 1
	Fn12650(m)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		j = 0
		goto a
	}
	goto g
h:
	E = m.G1
	if E == 2 {
		goto k
	}
	e = c
l:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto m
	}
	g = 0
n:
	if base.B2i32(L == 0)|base.B2i32(g == 0) != 0 {
		goto o
	}
p:
	V = m.G1
	if V == 0 {
		goto q
	}
r:
	i = 1
	ag = m.G1
	if ag == i {
		j = i
		goto a
	}
	goto i
k:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto l
s:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + h
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + h
	goto r
m:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = T
	goto n
o:
	m.StepsLeft = b - 1
	Fn12510(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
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
func Fn12585(m *base.Module, l0 int32) int64 {
	b := m.M
	var S, f, g, j, z, h, A, k, c, l, n, o, B, C, D, p int32
	var E, a, T, F, d, e, q, r, G, H, I, s, J, K, t, u int32
	var v, U, w, L, N, V int32
	var O, i, x, P, Q, y, R, W, X, Y int64
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 12 <= uint32(g) {
		goto e
	}
	k = g
	i = O
f:
	c = f + 12
	l = 0
	if uint64(i-2) <= 136 {
		goto g
	}
	x = i - 100
	P = 400
	Q = base.I64_div_s(x, P)
	y = x - Q*P
	E = base.I32_wrap_i64(y)
	if y < 0 {
		goto h
	}
	a = E
i:
	if a == 0 {
		goto j
	}
	if 200 <= a {
		goto k
	}
	T = base.B2i32(99 < a)
	if 99 < a {
		goto l
	}
	F = a
m:
	d = T
	e = F
a:
	if e != 0 {
		goto n
	}
	q = d
	r = 0
o:
	if c != 0 {
		s = r
		J = q
		K = l
		goto b
	}
	t = r
	u = q
	v = l
c:
	R = x*31536000 + base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(Q))*97)-t)*86400 + 946771200
p:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	w = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[56])))
	if U != 0 {
		goto q
	}
	L = w
r:
	if 1 < k {
		goto s
	}
	N = w
t:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V-1)*86400 + W*3600 + X*60)
e:
	j = 12
	z = base.I32_div_s(g, j)
	h = g - z*j
	if h < 0 {
		goto u
	}
	A = h
v:
	k = A
	i = base.I64_extend_i32_s(z+h>>31) + O
	goto f
u:
	A = h + j
	goto v
g:
	n = base.I32_wrap_i64(i)
	o = (n - 68) >> 2
	if n&3 == 0 {
		goto w
	}
	if c == 0 {
		p = o
		goto d
	}
	C = o
	D = 0
x:
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	p = C
d:
	R = base.I64_extend_i32_s(n*31536000 + p*86400 + 2087447296)
	goto p
w:
	B = o - 1
	if c == 0 {
		p = B
		goto d
	}
	C = B
	D = 1
	goto x
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	u = J
	v = K
	goto c
n:
	G = int32(uint32(e) >> 2)
	H = 0
	I = base.B2i32(e&3 == H)
	if c == H {
		t = I
		u = d
		v = G
		goto c
	}
	s = I
	J = d
	K = G
	goto b
h:
	a = E + 400
	goto i
j:
	q = l
	r = 1
	goto o
k:
	if !(300 <= uint32(a)) {
		d = 2
		e = a - 200
		goto a
	}
	d = 3
	e = a - 300
	goto a
l:
	F = a - 100
	goto m
q:
	L = w + 86400
	goto r
s:
	N = L
	goto t
}
func Fn12677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn12685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, d, p, q, r, c, e, f, s, t, u, v int32
	var w, x, y, z, h, A, B, i, C, D, E, F, G, H, I, g int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	i = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = p
	e = q
	f = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 12
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
e:
	m.StepsLeft = b - 1
	A = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	i = A
	goto f
g:
	m.StepsLeft = b
	return i
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
