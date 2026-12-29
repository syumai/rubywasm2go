package p153

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p143"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, s, t, f, u, ac, v, w, x, g, y, ad, z, A, h, B int32
	var ae, C, D, i, E, af, F, G, H, j, I, ag, J, K, k, L int32
	var ah, ai, aj, N, O, ak, d, al, c, am, l, P, Q, R, S, T int32
	var n, U, V, W, o, X, an, p, q, Y, ao int32
	var ap, r, e, Z, aa int64
	_ = al
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if s < 0 {
		t = ab
	} else {
		t = s
	}
	if t != 0 {
		ap = 10
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		if f != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if ac+10 <= u {
				h = f
			} else {
				v = f
				w = u
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					x = w << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
					m.StepsLeft = b - 1
					g = Fn9850(m, v, x)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = g
					y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if y < ad+10 {
						v = g
						w = y
						continue
					}
					break
					break
				}
				h = g
			}
		} else {
			z = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
			m.StepsLeft = b - 1
			A = Fn9847(m, z)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = A
			h = A
		}
		B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + 1
		*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(ap)
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		if C < 0 {
			D = ae
		} else {
			D = C
		}
		r = base.I64_extend_i32_u(D)
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		if i != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if af+10 <= E {
				k = i
			} else {
				F = i
				G = E
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					H = G << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
					m.StepsLeft = b - 1
					j = Fn9850(m, F, H)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = j
					I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if I < ag+10 {
						F = j
						G = I
						continue
					}
					break
					break
				}
				k = j
			}
		} else {
			J = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
			m.StepsLeft = b - 1
			K = Fn9847(m, J)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = K
			k = K
		}
		if 128 <= uint64(r) {
			e = r
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L + 1
				ah = *(*int32)(unsafe.Add(a, uint32(l0)))
				ai = base.I32_wrap_i64(e) | 128
				*(*uint8)(unsafe.Add(a, uint32(L+ah))) = uint8(ai)
				Z = int64(uint64(e) >> 7)
				if 16383 < uint64(e) {
					e = Z
					continue
				}
				break
				break
			}
			aj = *(*int32)(unsafe.Add(a, uint32(l0)))
			aa = Z
			N = aj
		} else {
			aa = r
			N = k
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + 1
		*(*uint8)(unsafe.Add(a, uint32(N+O))) = uint8(aa)
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		al = base.B2i32(d < 0)
		if d < 0 {
			c = ak
		} else {
			c = d
		}
		am = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l != 0 {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if Q+c <= P {
				p = l
				q = Q
			} else {
				R = l
				S = P
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					T = S << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
					m.StepsLeft = b - 1
					n = Fn9850(m, R, T)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = n
					U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if U < V+c {
						R = n
						S = U
						continue
					}
					break
					break
				}
				p = n
				q = V
			}
		} else {
			W = 128
			if c <= W {
				o = W
			} else {
				o = c
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
			m.StepsLeft = b - 1
			X = Fn9847(m, o)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = X
			an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			p = X
			q = an
		}
		if c != 0 {
			if d < 0 {
				Y = am
			} else {
				Y = l1
			}
			base.MemoryCopy(m, p+q, Y, c)
		} else {
		}
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn75(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, r, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, s, j, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var k, l, e, t, u, ad, ae, af, ag, ah, ai, aj, v, ak, al, n int32
	var w, am, an, ao, o, p, ap, x, aq, ar, y, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, z, aC, f, aD, A, aE, aF, g, aG, aH int32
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
	l = 24
	e = 17186300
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(w+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn4473(m, o, k, l, e)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aE&1 == 0 {
		goto t
	}
	g = A
u:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	m.StepsLeft = b
	return f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aF
	goto u
}
func Fn80(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, f, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, e, aC, A, aD, aE, g, aF, aG int32
	var aH, aI, aJ, aK, aL, B, aM, aN, aO int32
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
	e = i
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
	l = 384
	f = 17197424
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
	y = f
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
	e = z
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
	f = Z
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, o, k, l, f)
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
	A = e + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int32)(unsafe.Add(a, uint32(g)+316)) = e
	aF = *(*int32)(unsafe.Add(a, uint32(g)+308))
	*(*int32)(unsafe.Add(a, uint32(g)+308)) = aF + 1
	m.StepsLeft = b
	return e
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn134(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, g, h, J, K, L, N, O int32
	var P, Q, R, s, i, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var j, k, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, l int32
	var w, al, am, an, n, o, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, p, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	h = q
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
	f = h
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
	g = H
	h = I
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
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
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
	i = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	j = g
	k = 48
	e = 17197488
	t = i
	u = i
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	n = t
	o = u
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
	j = X
	k = Y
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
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
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = an
	o = l
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, n, j, k, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = o + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aD&1 == 0 {
		goto t
	}
	p = A
u:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 100
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	p = aE
	goto u
}
func Fn190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn7938(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, r, ae, af, ag, s, k, l, ah, ai, aj, ak int32
	var al, am, an, t, ao, ap, G, aq, H, u, ar, as, at, au, av, n int32
	var aw, ax, ay, az, v, w, x, y, aA, aB, aC, aD, aE, aF, aG, z int32
	var aH, I, aI, aJ, c, aK, J, aL, aM, K, A, aN, L, aO, aP, N int32
	var O, P, aQ, aR, aS, aT, aU, aV, o, aW, aX, aY, Q, aZ, B, a0 int32
	var R, a1, a2, a3, a4, a5, C, a6, a7, a8, D, d, S, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, bh, p, bi, T, bj, bk, U, bl, bm, g int32
	var bn, bo, V, bp, f, bq, br, bs, q, bt, bu, bv, bw, bx, by, h int32
	var i, j, bz, bA, bB, bC, bD, bE, E, bF, bG, bH, W, bI, bJ, X int32
	var Y, bK, bL, bM, bN, bO, bP, F, bQ, bR, bS int32
	_ = bu
	Z = m.G1
	if Z == 2 {
		goto e
	}
	s = l0
	k = l1
	l = l2
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = 0
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(t == H) != 0 {
		goto k
	}
	B = k
l:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 1) != 0 {
		goto m
	}
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = ae
	k = af
	l = ag
	goto f
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = an
	goto h
i:
	ap = m.G0
	G = ap - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	goto j
k:
	u = 0
	ar = m.G1
	if ar == 2 {
		goto p
	}
	v = k
	w = l
	x = u
	y = u
q:
	aA = m.G1
	if aA == 2 {
		goto r
	}
	z = u
s:
	aH = m.G1
	I = 0
	if base.B2i32(aH == I)|base.B2i32(z == I) != 0 {
		goto t
	}
	c = y
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	A = x
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		X = k
		Y = 0
		goto b
	}
	B = Q
	goto l
p:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = aw
	w = az
	x = ax
	y = ay
	goto q
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	Q = 0
	goto c
r:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	z = aG
	goto s
t:
	m.StepsLeft = b - 1
	aI = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		N = x
		O = y
		P = 0
		goto d
	}
	c = aI
	goto u
v:
	J = c + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&32 != 0 {
		goto A
	}
	K = J
B:
	A = K
	goto w
A:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aM
	goto B
x:
	m.StepsLeft = b - 1
	Fn7444(m, c, A, v, w)
	a = m.M
	b = m.StepsLeft
	L = 1
	aO = m.G1
	if aO == L {
		N = A
		O = c
		P = L
		goto d
	}
	goto y
z:
	Q = c
	goto c
m:
	R = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	D = s
	d = B
	S = R
D:
	a9 = m.G1
	if a9 == 2 {
		goto E
	}
	e = R
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	p = S
H:
	bi = m.G1
	T = 0
	if base.B2i32(bi == T)|base.B2i32(e == T) != 0 {
		goto I
	}
	U = p
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	g = U
L:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	f = d
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	q = g
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	by = m.G1
	if by == 0 {
		goto U
	}
V:
	W = 1
	bI = m.G1
	if bI == W {
		X = B
		Y = W
		goto b
	}
	goto n
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = a6
	d = a8
	S = a7
	goto D
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = j
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	goto V
E:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto F
G:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	p = bh
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn3596(m, d, p)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = d
		i = p
		j = 0
		goto a
	}
	U = bj
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	g = bm
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn3996(m, g, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	bp = m.G1
	if bp == V {
		h = d
		i = g
		j = V
		goto a
	}
	f = bo
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn190(m, 18693852, 16797560)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		h = f
		i = g
		j = 2
		goto a
	}
	q = br
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn8499(m, f, q, D)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = f
		i = q
		j = 3
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4121(m, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = f
		i = q
		j = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn224(m *base.Module, l0 int32) int32 {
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
	l = 36
	e = 17200020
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, o, k, l, e)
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
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, f, j, k, z, A, B int32
	var C, D, E, F, l, G, H, g, h, c, I, n, o, p, J, K int32
	var L, N, q, O, P, Q, R, S, T, i, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	c = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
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
	f = w
	j = y
	k = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	l = F
	goto d
e:
	H = m.G0
	g = H - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn520(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == p {
		goto j
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*int16)(unsafe.Add(a, uint32(L)+12)))
	m.G0 = c + 16
	q = 1
	m.StepsLeft = b
	return N<<(uint(q)%32) | q
}
func Fn505(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, f, j, k, z, A, B int32
	var C, D, E, F, l, G, H, g, h, c, I, n, o, p, J, K int32
	var L, N, q, O, P, Q, R, S, T, i, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	c = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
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
	f = w
	j = y
	k = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	l = F
	goto d
e:
	H = m.G0
	g = H - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn520(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == p {
		goto j
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	m.G0 = c + 16
	if N != 0 {
		goto k
	}
	q = 6
l:
	m.StepsLeft = b
	return q
k:
	q = 0
	goto l
}
func Fn569(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, d, g, J, K, L, N, O int32
	var P, Q, h, R, l, n, S, T, U, V, W, X, Y, b, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, p, ah, ai, q, r, aj, s, ak, al int32
	var t, e, am, an, ao, ap, aq, ar, u, as, at, au, av, aw, v, ax int32
	var f, ay, az, i, aA, w, aB, x, aC, aD, y, z, A, aE, aF, aG int32
	var aH, aI, aJ, B, aK, aL, aM int32
	_ = aB
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	d = l0
	g = j
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	h = j
g:
	R = m.G1
	l = 0
	if base.B2i32(R == l)|base.B2i32(h == l) != 0 {
		goto h
	}
	f = d
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = g
k:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = H
	g = I
	goto e
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	m.StepsLeft = c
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
	n = 0
	S = m.G1
	if S == 2 {
		goto o
	}
	b = d
p:
	Z = m.G1
	if Z == 2 {
		goto q
	}
	o = n
r:
	ag = m.G1
	if ag != 0 {
		goto s
	}
	p = base.B2i32(b == 0)
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
v:
	aj = m.G1
	s = 0
	if base.B2i32(aj == s)|base.B2i32(o == s) != 0 {
		goto w
	}
	t = b
x:
	e = t
a:
	am = m.G1
	if am == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = m.G1
	if ax == 1 {
		y = d
		z = g
		A = 0
		goto b
	}
	f = v
	goto i
o:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	b = Y
	goto p
z:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + u
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	v = 0
	goto c
q:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
	goto r
s:
	p = n
	goto t
u:
	if p != 0 {
		e = b
		goto a
	}
	if b&3 != 0 {
		e = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	q = ai & 31
	if int32(1)<<(uint(q)%32)&1098768 != 0 {
		goto A
	}
	r = 0
B:
	if r != 0 {
		e = b
		goto a
	}
	goto v
A:
	r = base.B2i32(uint32(q) <= 20)
	goto B
w:
	m.StepsLeft = c - 1
	ak = Fn6063(m, b, 2)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto z
	}
	t = ak
	goto x
y:
	v = e
	goto c
j:
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	i = az
	goto k
l:
	w = 0
	m.StepsLeft = c - 1
	aB = Fn8624(m, f, i, w, w)
	a = m.M
	c = m.StepsLeft
	x = 1
	aC = m.G1
	if aC == x {
		y = f
		z = i
		A = x
		goto b
	}
	goto m
n:
	m.StepsLeft = c
	return f
}
func Fn583(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, k int32
	var Z, q, e, f, aa, r, l, ab, s, t, g, ac, u, ad, ae, n int32
	var af, o, v, h, ag, w, ah, ai, aj, ak, al, x, am, an, i, y int32
	var ao, ap, aq, ar, as, at, au, z, av, aw, j, ax, A, p, ay, az int32
	var d, aA, B, aB, C, aC, aD, aE, aF, aG, aH, D, aI, aJ, aK, E int32
	var F, aL, G, aM, H, I, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV int32
	var aW int32
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	k = 0
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	g = c
j:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto k
	}
	n = g
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = n
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	G = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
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
	c = R
	goto f
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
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
	k = Y
	goto h
i:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto r
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aa&8220 != 0 {
		goto s
	}
	s = f
t:
	t = s
u:
	g = t
	goto j
c:
	switch c {
	case 0:
		e = 18723972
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
	q = 18725468
y:
	e = q
	goto a
w:
	e = 18723968
	goto a
v:
	e = 18723964
	goto a
x:
	q = 18723900
	goto y
r:
	t = 0
	goto u
s:
	r = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&8220 != 0 {
		r = l
		goto z
	}
	s = l
	goto t
k:
	m.StepsLeft = b - 1
	ad = Fn586(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = g
		I = 0
		goto b
	}
	n = ad
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(o) <= 1073741823) {
		h = o
		goto n
	}
	v = 1
	m.StepsLeft = b
	return o<<(uint(v)%32) | v
o:
	w = 0
	ah = m.G1
	if ah == 2 {
		goto A
	}
	i = h
	y = w
B:
	ao = m.G1
	if ao == 2 {
		goto C
	}
	z = w
D:
	av = m.G1
	if av == 0 {
		goto E
	}
	j = y
F:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto G
	}
	d = j
H:
	aA = m.G1
	if aA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 1
	aL = m.G1
	if aL == F {
		H = h
		I = F
		goto b
	}
	G = E
	goto p
A:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = am
	y = an
	goto B
J:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	E = 0
	goto d
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	j = aw
	goto F
G:
	p = 1
	m.StepsLeft = b - 1
	ay = Fn3251(m, j, p, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == p {
		goto J
	}
	d = ay
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	C = 1
L:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = C
	E = d
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = B&-16744449 | 32768
	C = i
	goto L
q:
	m.StepsLeft = b
	return G
}
func Fn584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, k int32
	var Z, q, e, f, aa, r, l, ab, s, t, g, ac, u, ad, ae, n int32
	var af, o, v, h, ag, w, ah, ai, aj, ak, al, x, am, an, i, y int32
	var ao, ap, aq, ar, as, at, au, z, av, aw, j, ax, A, p, ay, az int32
	var d, aA, B, aB, C, aC, aD, aE, aF, aG, aH, D, aI, aJ, aK, E int32
	var F, aL, G, aM, H, I, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV int32
	var aW int32
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	k = 0
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	g = c
j:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto k
	}
	n = g
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = n
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	G = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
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
	c = R
	goto f
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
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
	k = Y
	goto h
i:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto r
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aa&8220 != 0 {
		goto s
	}
	s = f
t:
	t = s
u:
	g = t
	goto j
c:
	switch c {
	case 0:
		e = 18723972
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
	q = 18725468
y:
	e = q
	goto a
w:
	e = 18723968
	goto a
v:
	e = 18723964
	goto a
x:
	q = 18723900
	goto y
r:
	t = 0
	goto u
s:
	r = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&8220 != 0 {
		r = l
		goto z
	}
	s = l
	goto t
k:
	m.StepsLeft = b - 1
	ad = Fn586(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = g
		I = 0
		goto b
	}
	n = ad
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if !(uint32(o) <= 1073741823) {
		h = o
		goto n
	}
	v = 1
	m.StepsLeft = b
	return o<<(uint(v)%32) | v
o:
	w = 0
	ah = m.G1
	if ah == 2 {
		goto A
	}
	i = h
	y = w
B:
	ao = m.G1
	if ao == 2 {
		goto C
	}
	z = w
D:
	av = m.G1
	if av == 0 {
		goto E
	}
	j = y
F:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto G
	}
	d = j
H:
	aA = m.G1
	if aA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 1
	aL = m.G1
	if aL == F {
		H = h
		I = F
		goto b
	}
	G = E
	goto p
A:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = am
	y = an
	goto B
J:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	E = 0
	goto d
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	j = aw
	goto F
G:
	p = 1
	m.StepsLeft = b - 1
	ay = Fn3251(m, j, p, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == p {
		goto J
	}
	d = ay
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	C = 1
L:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = C
	E = d
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = B&-16744449 | 32768
	C = i
	goto L
q:
	m.StepsLeft = b
	return G
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var i, b, j, k, u, g, l, n, o, p, v, q, w, x, r, e int32
	var f, s, t, y, h, c int32
	i = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	if j < i {
		c = b
		goto a
	}
	k = l0 + 1
	if l1 != k {
		goto c
	}
	p = i
d:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[6])))
	q = p - v
	if q != 1 {
		e = q
		goto b
	}
	c = b
a:
	m.StepsLeft = d
	return c
b:
	if e < 2 {
		c = b
		goto a
	}
	if uint32(l1) <= uint32(k) {
		c = b
		goto a
	}
	f = 0
	s = b
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t = l0 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	h = y | s<<8
	if e <= f+2 {
		c = h
		goto a
	}
	if uint32(t+2) < uint32(l1) {
		f = f + 1
		s = h
		goto e
	}
	c = h
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w|g<<8)+uint32(_consts[5]))))
	if x == 255 {
		goto g
	}
	r = -1
h:
	e = r
	goto b
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(u|j<<8)+uint32(_consts[5]))))
	if g < 0 {
		goto i
	}
	o = l0 + 2
	if o != l1 {
		goto f
	}
	p = 1
	goto d
i:
	l = -1
	if g == l {
		goto j
	}
	n = l
k:
	e = n
	goto b
j:
	n = 2
	goto k
g:
	r = 3
	goto h
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, q, d, r, e, f, g, h, j, k, s, t, i, l, n, u int32
	var v, w, o, c, p int32
	b = l0
	if b&16711680 != 0 {
		q = int32(uint32(b) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
		d = 1
	} else {
		d = 0
	}
	if b&65280 != 0 {
		r = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(r)
		e = d + 1
	} else {
		e = d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(b)
	f = e + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	if h < 0 {
		j = -1
		if h == j {
			k = 1
		} else {
			k = j
		}
		c = k
	} else {
		if e == 0 {
			s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[6])))
			c = 0 - s
		} else {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			i = int32(*(*int8)(unsafe.Add(a, uint32(t|h<<8)+uint32(_consts[5]))))
			if i < 0 {
				l = -1
				if i == l {
					n = 2
				} else {
					n = l
				}
				c = n
			} else {
				if f == 2 {
					u = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[6])))
					c = 1 - u
				} else {
					v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v|i<<8)+uint32(_consts[5]))))
					if w == 255 {
						o = 3
					} else {
						o = -1
					}
					c = o
				}
			}
		}
	}
	if c != f {
		p = -400
	} else {
		p = f
	}
	return p
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[7]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9848(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[9]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn4537(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn4447(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4537(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn657(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, I, J, h, K, L, N, O, P, Q, R, i int32
	var S, r, c, T, s, t, U, V, W, X, Y, e, Z, aa, ab, ac int32
	var j, k, f, u, ad, ae, af, ag, ah, ai, aj, v, ak, al, d, l int32
	var n, am, w, o, an, ao, x, ap, aq, ar, as, at, au, av, g, aw int32
	var ax, ay, y, az, p, aA, aB, q, aC, z, aD, aE, A, B, aF, aG int32
	var aH, aI, aJ, C, aK, aL, aM, aN, aO int32
	D = m.G1
	if D == 2 {
		goto d
	}
	h = l0
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	i = 0
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	c = h
i:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(i == s) != 0 {
		goto j
	}
	p = c
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	q = p
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
a:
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
	h = J
	goto e
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + C
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + C
	m.StepsLeft = b
	return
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
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r == 0 {
		goto a
	}
	c = r
	goto i
j:
	t = 0
	U = m.G1
	if U == 2 {
		goto q
	}
	j = c
	k = 473
	f = c
	u = t
r:
	ad = m.G1
	if ad == 2 {
		goto s
	}
	v = t
t:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	l = k
	n = u
v:
	am = m.G1
	w = 0
	if base.B2i32(am == w)|base.B2i32(v == w) != 0 {
		goto w
	}
	x = f
x:
	ap = m.G1
	if ap == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = m.G1
	if az == 1 {
		A = c
		B = 0
		goto b
	}
	p = y
	goto k
q:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = Z
	k = aa
	f = ab
	u = ac
	goto r
z:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	y = 0
	goto c
s:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto t
u:
	al = m.G0
	d = al - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	l = d + 8
	n = d
	goto v
w:
	o = 0
	m.StepsLeft = b - 1
	an = Fn7478(m, j, 4157, o, l, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto z
	}
	x = an
	goto x
y:
	m.G0 = n + 16
	y = x
	goto c
l:
	if p == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	q = aB
	goto m
n:
	m.StepsLeft = b - 1
	Fn3992(m, q, 16841690, 0)
	a = m.M
	b = m.StepsLeft
	z = 1
	aD = m.G1
	if aD == z {
		A = q
		B = z
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, C, D, E, F, G, h, H, I, J, e, i, v, K, L, N int32
	var O, P, Q, R, w, S, T, c, U, j, k, l, V, x, y, W int32
	var X, Y, Z, aa, f, ab, ac, ad, ae, n, o, p, z, af, ag, ah int32
	var ai, aj, ak, al, A, am, an, d, q, r, ao, B, s, ap, aq, ar int32
	var as, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, t, aJ, aK, aL int32
	_ = ap
	u = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	e = l0
	i = l1
	v = u
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	w = u
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	j = e
	k = i
	l = v
g:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(w == x) != 0 {
		goto h
	}
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = H
	i = I
	v = J
	goto c
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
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
	w = R
	goto e
f:
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = U
	k = c + 8
	l = c
	goto g
h:
	y = 0
	W = m.G1
	if W == 2 {
		goto m
	}
	n = j
	o = 474
	p = k
	z = y
n:
	af = m.G1
	if af == 2 {
		goto o
	}
	A = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = o
	r = z
r:
	ao = m.G1
	B = 0
	if base.B2i32(ao == B)|base.B2i32(A == B) != 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	goto i
m:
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
	n = ab
	o = ac
	p = ad
	z = ae
	goto n
v:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	goto a
o:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto p
q:
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	q = d + 8
	r = d
	goto r
s:
	s = 0
	m.StepsLeft = b - 1
	ap = Fn7478(m, n, 4157, s, q, s)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto v
	}
	goto t
u:
	m.G0 = r + 16
	goto a
j:
	m.G0 = l + 16
	goto k
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, l, K, L, h, e, N, O, P, Q, R, S int32
	var T, i, U, n, V, W, d, X, o, p, j, Y, q, Z, aa, ab int32
	var ac, ad, r, ae, af, f, s, ag, ah, ai, aj, ak, al, am, t, an int32
	var ao, g, ap, u, k, aq, ar, c, as, v, at, w, au, av, aw, ax int32
	var ay, az, x, aA, aB, aC, y, z, aD, A, aE, B, C, D, aF, aG int32
	var aH, aI, aJ, aK, E, aL, aM, aN int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
	e = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	i = 0
f:
	U = m.G1
	n = 0
	if base.B2i32(U == n)|base.B2i32(i == n) != 0 {
		goto g
	}
	d = e
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	j = h
j:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	A = j
l:
	aE = m.G1
	if aE == 0 {
		goto m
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
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = K
	e = L
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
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
	i = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn4502(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		B = h
		C = e
		D = 0
		goto a
	}
	d = V
	goto h
i:
	o = base.B2i32(1073741823 < uint32(d))
	if o != 0 {
		j = o
		goto j
	}
	p = 1
	m.StepsLeft = b
	return d<<(uint(p)%32) | p
k:
	q = 0
	Z = m.G1
	if Z == 2 {
		goto n
	}
	f = d
	s = q
o:
	ag = m.G1
	if ag == 2 {
		goto p
	}
	t = q
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	g = s
s:
	ap = m.G1
	u = 0
	if base.B2i32(ap == u)|base.B2i32(t == u) != 0 {
		goto t
	}
	c = g
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = 1
	aD = m.G1
	if aD == z {
		B = j
		C = d
		D = z
		goto a
	}
	A = y
	goto l
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = ae
	s = af
	goto o
w:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	y = 0
	goto b
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	t = am
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	g = ao
	goto s
t:
	k = 1
	m.StepsLeft = b - 1
	aq = Fn3251(m, g, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == k {
		goto w
	}
	c = aq
	goto u
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&16384 != 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	w = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	y = c
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = v&-16744449 | 32768
	w = f
	goto y
m:
	m.StepsLeft = b
	return A
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, j, f, d, w, x, y, z int32
	var A, B, C, k, D, E, c, g, h, F, l, G, H, n, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	f = l1
	d = l2
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
	h = f
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	I = m.G1
	if I == 0 {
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
	j = t
	f = u
	d = v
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
	*(*int32)(unsafe.Add(a, uint32(i))) = g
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
	k = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = c
	h = c + 8
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn9092(m, 509, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, f, r, s, g, d, t, u, v, w, x, y int32
	var z, h, A, B, c, e, C, i, D, E, j, F, G, H, I, J int32
	var K, L, k, N, O, P int32
	l = m.G1
	if l == 2 {
		goto a
	}
	g = l0
	d = l4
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
	e = g
f:
	C = m.G1
	i = 0
	if base.B2i32(C == i)|base.B2i32(h == i) != 0 {
		goto g
	}
	j = d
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
	g = r
	d = s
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
	*(*int32)(unsafe.Add(a, uint32(k))) = e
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
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = c
	goto f
g:
	m.StepsLeft = b - 1
	D = Fn9092(m, 510, e)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto j
	}
	j = D
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, j, f, d, w, x, y, z int32
	var A, B, C, k, D, E, c, g, h, F, l, G, H, n, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	f = l1
	d = l2
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
	h = f
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	I = m.G1
	if I == 0 {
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
	j = t
	f = u
	d = v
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
	*(*int32)(unsafe.Add(a, uint32(i))) = g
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
	k = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = c
	h = c + 8
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn9092(m, 511, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
}
func Fn751(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 4
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 3
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn756(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 6
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 4
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn759(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 4
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, x, c, g, h, j, y int32
	var z, A, B, C, D, E, k, F, l, d, G, n, o, H, I, J int32
	var K, L, N, O, P, Q, f, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	g = l1
	h = l2
	j = i
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	k = i
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	d = j
g:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(k == n) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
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
	c = u
	g = v
	h = w
	j = x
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
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if l == 0 {
		goto a
	}
	d = l
	goto g
h:
	o = 1
	m.StepsLeft = b - 1
	Fn855(m, c, g, d, o, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == o {
		goto k
	}
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = J
	m.StepsLeft = b - 1
	Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, d, r, s, t, u, c, g, h, e, v, w int32
	var x, y, z, A, B, C, j, D, E, i, F, k, G, H, I, J int32
	var K, L, N, O, f, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	g = l1
	h = l2
	e = l3
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	i = e
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)&base.B2i32(k <= i) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 16
	q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = r
	g = s
	h = t
	e = u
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
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 16
	m.StepsLeft = b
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
	m.StepsLeft = b - 1
	D = Fn939(m, c, g, h, e)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	i = D
	goto f
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	H = G&63487 | i<<11&2048
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(H)
	goto h
}
func Fn1022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, V, W, g, X, Y, Z, aa, ab, ac, ad, r int32
	var ae, v, h, af, ag, ah, ai, aj, i, ak, al, am, an, c, d, f int32
	var w, ao, ap, aq, ar, as, at, au, s, av, e, aw, ax, x, y, z int32
	var j, k, ay, t, A, az, B, aA, aB, aC, C, aD, D, l, n, aE int32
	var aF, u, aG, E, aH, aI, F, G, H, I, aJ, aK, aL, aM, aN, aO int32
	var o, aP, aQ, aR, J, aS, p, aT, aU, q, aV, K, aW, aX, L, aY int32
	var aZ, N, O, a0, a1, a2, a3, a4, P, a5, a6, a7, a8, a9 int32
	Q = m.G1
	if Q == 2 {
		goto e
	}
	g = l0
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	r = 0
h:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(r == v) != 0 {
		goto i
	}
	p = g
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	q = p
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	L = q
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = W
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + P
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = N
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + P
	m.StepsLeft = b
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto h
i:
	h = 0
	af = m.G1
	if af == 2 {
		goto r
	}
	c = g
	d = 17316220
	f = h
	w = h
s:
	ao = m.G1
	if ao == 2 {
		goto t
	}
	s = h
u:
	av = m.G1
	if av != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
A:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(s == B) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	l = j
	n = k
a:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	u = d
H:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
J:
	aI = m.G1
	if aI == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		N = g
		O = 0
		goto b
	}
	p = J
	goto j
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ak
	d = al
	f = an
	w = am
	goto s
d:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	J = 0
	goto c
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto u
v:
	e = w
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
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	t = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if A != 0 {
		t = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aD
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aF
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		F = u
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p != 0 {
		L = p
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	q = aU
	goto l
m:
	m.StepsLeft = b - 1
	Fn3992(m, q, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aW = m.G1
	if aW == K {
		N = q
		O = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return aZ
}
func Fn1036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, v, h, ae, af, ag, ah, ai, i, aj, ak, al, am, c, d, f int32
	var w, an, ao, ap, aq, ar, as, at, q, au, e, av, aw, x, y, z int32
	var j, k, ax, r, A, ay, B, az, aA, aB, C, aC, D, l, n, aD int32
	var aE, s, aF, E, aG, aH, F, G, H, I, aI, aJ, aK, aL, aM, aN int32
	var o, aO, aP, aQ, J, aR, t, aS, aT, u, aU, K, aV, aW, aX, L int32
	var N, aY, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	p = 0
h:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(p == v) != 0 {
		goto i
	}
	t = g
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	u = t
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + O
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto h
i:
	h = 0
	ae = m.G1
	if ae == 2 {
		goto r
	}
	c = g
	d = 17316220
	f = h
	w = h
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	q = h
u:
	au = m.G1
	if au != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	ay = m.G1
	B = 0
	if base.B2i32(ay == B)|base.B2i32(q == B) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	l = j
	n = k
a:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	s = d
H:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		L = g
		N = 0
		goto b
	}
	t = J
	goto j
r:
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
	c = aj
	d = ak
	f = am
	w = al
	goto s
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	J = 0
	goto c
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto u
v:
	e = w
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	r = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if A != 0 {
		r = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aC
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aE
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, c, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aG = m.G1
	if aG == E {
		F = s
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t != 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aT
	goto l
m:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aV = m.G1
	if aV == K {
		L = u
		N = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 1
}
func Fn1041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, v, h, ae, af, ag, ah, ai, i, aj, ak, al, am, c, d, f int32
	var w, an, ao, ap, aq, ar, as, at, q, au, e, av, aw, x, y, z int32
	var j, k, ax, r, A, ay, B, az, aA, aB, C, aC, D, l, n, aD int32
	var aE, s, aF, E, aG, aH, F, G, H, I, aI, aJ, aK, aL, aM, aN int32
	var o, aO, aP, aQ, J, aR, t, aS, aT, u, aU, K, aV, aW, aX, L int32
	var N, aY, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	p = 0
h:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(p == v) != 0 {
		goto i
	}
	t = g
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	u = t
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + O
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto h
i:
	h = 0
	ae = m.G1
	if ae == 2 {
		goto r
	}
	c = g
	d = 17316220
	f = h
	w = h
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	q = h
u:
	au = m.G1
	if au != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	ay = m.G1
	B = 0
	if base.B2i32(ay == B)|base.B2i32(q == B) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	l = j
	n = k
a:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	s = d
H:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		L = g
		N = 0
		goto b
	}
	t = J
	goto j
r:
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
	c = aj
	d = ak
	f = am
	w = al
	goto s
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	J = 0
	goto c
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto u
v:
	e = w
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	r = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if A != 0 {
		r = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aC
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aE
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, c, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aG = m.G1
	if aG == E {
		F = s
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t != 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aT
	goto l
m:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aV = m.G1
	if aV == K {
		L = u
		N = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 6
}
func Fn1057(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, v, h, ae, af, ag, ah, ai, i, aj, ak, al, am, c, d, f int32
	var w, an, ao, ap, aq, ar, as, at, q, au, e, av, aw, x, y, z int32
	var j, k, ax, r, A, ay, B, az, aA, aB, C, aC, D, l, n, aD int32
	var aE, s, aF, E, aG, aH, F, G, H, I, aI, aJ, aK, aL, aM, aN int32
	var o, aO, aP, aQ, J, aR, t, aS, aT, u, aU, K, aV, aW, aX, L int32
	var N, aY, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	p = 0
h:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(p == v) != 0 {
		goto i
	}
	t = g
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	u = t
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + O
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto h
i:
	h = 0
	ae = m.G1
	if ae == 2 {
		goto r
	}
	c = g
	d = 17316220
	f = h
	w = h
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	q = h
u:
	au = m.G1
	if au != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	ay = m.G1
	B = 0
	if base.B2i32(ay == B)|base.B2i32(q == B) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	l = j
	n = k
a:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	s = d
H:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		L = g
		N = 0
		goto b
	}
	t = J
	goto j
r:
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
	c = aj
	d = ak
	f = am
	w = al
	goto s
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	J = 0
	goto c
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto u
v:
	e = w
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	r = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if A != 0 {
		r = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aC
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aE
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, c, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aG = m.G1
	if aG == E {
		F = s
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t != 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aT
	goto l
m:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aV = m.G1
	if aV == K {
		L = u
		N = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 0
}
func Fn1058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, v, h, ae, af, ag, ah, ai, i, aj, ak, al, am, c, d, f int32
	var w, an, ao, ap, aq, ar, as, at, q, au, e, av, aw, x, y, z int32
	var j, k, ax, r, A, ay, B, az, aA, aB, C, aC, D, l, n, aD int32
	var aE, s, aF, E, aG, aH, F, G, H, I, aI, aJ, aK, aL, aM, aN int32
	var o, aO, aP, aQ, J, aR, t, aS, aT, u, aU, K, aV, aW, aX, L int32
	var N, aY, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	p = 0
h:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(p == v) != 0 {
		goto i
	}
	t = g
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	u = t
l:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + O
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto h
i:
	h = 0
	ae = m.G1
	if ae == 2 {
		goto r
	}
	c = g
	d = 17316220
	f = h
	w = h
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	q = h
u:
	au = m.G1
	if au != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	ay = m.G1
	B = 0
	if base.B2i32(ay == B)|base.B2i32(q == B) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	l = j
	n = k
a:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	s = d
H:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		L = g
		N = 0
		goto b
	}
	t = J
	goto j
r:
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
	c = aj
	d = ak
	f = am
	w = al
	goto s
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	J = 0
	goto c
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto u
v:
	e = w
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	r = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if A != 0 {
		r = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aC
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aE
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, c, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aG = m.G1
	if aG == E {
		F = s
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t != 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aT
	goto l
m:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aV = m.G1
	if aV == K {
		L = u
		N = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 2
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, d, f, g, h, A, B int32
	var C, D, E, F, G, k, H, l, n, i, j, I, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, e, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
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
	i = g
	j = h
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = d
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
	d = w
	f = x
	g = y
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
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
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
	l = -3
	n = 0
	i = base.B2i32(g&l != n)
	j = base.B2i32(h&l != n)
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	J = Fn1132(m, d, f, i, j, p)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == p {
		goto j
	}
	q = J
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, d, f, g, h, A, B int32
	var C, D, E, F, G, k, H, l, n, i, j, I, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, e, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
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
	i = g
	j = h
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = d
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
	d = w
	f = x
	g = y
	h = z
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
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
	l = -3
	n = 0
	i = base.B2i32(g&l != n)
	j = base.B2i32(h&l != n)
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	J = Fn1132(m, d, f, i, j, p)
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
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, z, A, B, b int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = base.I32_extend8_s(c)
	if d <= e {
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(h)
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = i
	} else {
		if c&224 == 192 {
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			l = int32(uint32(k)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(l)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			b = n&63 | o<<6
		} else {
			if c&240 == 224 {
				p = 0
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				s = int32(uint32(q)>>2) ^ 32 | r<<4
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(s)
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				b = t ^ -128 | u<<6
			} else {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				f = 4
				g = 2
				w = int32(uint32(v)>>(uint(f)%32))&3 | e<<(uint(g)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				z = int32(uint32(x)>>(uint(g)%32))&15 | y<<(uint(f)%32)
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(z)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				b = A&63 | B<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(b)
	return 4
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, z, A, B, b int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(d)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = base.I32_extend8_s(c)
	if d <= e {
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(h)
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = i
	} else {
		if c&224 == 192 {
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			l = int32(uint32(k)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(l)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			b = n&63 | o<<6
		} else {
			if c&240 == 224 {
				p = 0
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(p)
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				s = int32(uint32(q)>>2) ^ 32 | r<<4
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(s)
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				b = t ^ -128 | u<<6
			} else {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				f = 4
				g = 2
				w = int32(uint32(v)>>(uint(f)%32))&3 | e<<(uint(g)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				z = int32(uint32(x)>>(uint(g)%32))&15 | y<<(uint(f)%32)
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(z)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				b = A&63 | B<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	return 4
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, d, e, s, t, f int32
	var g, u, b int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
a:
	b = 7
b:
	return b
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if t != 0 {
		goto a
	}
	f = 15
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((g-1)&255) < 16 {
		b = f
		goto b
	}
	if g != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((u+32)&255) < 248 {
		b = f
		goto b
	}
	goto a
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 0 {
		goto a
	}
	d = 15
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((e-1)&255) < 16 {
		b = d
		goto b
	}
	if e != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 248 <= uint32((s+32)&255) {
		goto a
	}
	b = d
	goto b
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 255 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if n != 254 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if p != 0 {
		goto a
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	return 10
f:
	if c != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if j != 254 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if k != 255 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	return 10
}
func Fn1306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, aw, ax, o, ay, az, aA, aB, aC, aD, aE, y int32
	var aF, N, p, aG, aH, aI, aJ, aK, z, aL, aM, aN, c, h, O, aO int32
	var aP, aQ, aR, aS, aT, aU, i, aV, e, aW, aX, P, Q, R, f, g int32
	var aY, A, S, aZ, T, a0, a1, a2, U, a3, j, V, k, l, a4, W int32
	var a5, a6, X, B, C, a7, a8, q, a9, ba, bb, Y, Z, aa, bc, bd int32
	var D, be, bf, bg, r, s, t, u, bh, bi, bj, bk, bl, bm, E, bn int32
	var bo, bp, ab, bq, F, br, G, ac, v, bs, H, bt, bu, bv, bw, bx int32
	var I, by, bz, bA, n, ad, ae, bB, bC, bD, bE, bF, bG, bH, af, bI int32
	var ag, bJ, w, x, bK, ah, J, bL, bM, d, bN, K, ai, bO, aj, ak int32
	var bP, bQ, bR, bS, bT, bU, L, bV, bW, bX, al, am, bY, an, bZ, ao int32
	var ap, b0, b1, b2, b3, b4, aq, b5, b6, b7, b8, b9 int32
	ar = m.G1
	if ar == 2 {
		goto f
	}
	o = l0
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	y = 0
i:
	aF = m.G1
	N = 0
	if base.B2i32(aF == N)|base.B2i32(y == N) != 0 {
		goto j
	}
	F = o
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	v = F
m:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(y == 1) != 0 {
		goto n
	}
	an = v
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	o = ax
	goto g
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aq
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ao
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aq
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	y = aE
	goto i
j:
	p = 0
	aG = m.G1
	if aG == 2 {
		goto q
	}
	c = o
	h = p
	O = p
r:
	aO = m.G1
	if aO == 2 {
		goto s
	}
	i = p
t:
	aV = m.G1
	if aV != 0 {
		goto u
	}
	e = base.B2i32(c == 0)
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	R = p
	f = h
	g = e
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
z:
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(i == T) != 0 {
		goto A
	}
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	k = f
	l = g
b:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	X = c
	B = k
	C = l
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	q = X
K:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	Y = q
	Z = B
	aa = C
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	D = Y
Q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		ao = o
		ap = 0
		goto c
	}
	F = ab
	goto k
q:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aL
	h = aN
	O = aM
	goto r
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	ab = 0
	goto d
s:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto t
u:
	e = O
	goto v
w:
	if e != 0 {
		k = h
		l = e
		goto b
	}
	if c&3 != 0 {
		k = h
		l = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		k = h
		l = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = P & -2
	R = Q
	f = P
	g = Q
	goto x
y:
	A = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17923536 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if S != 0 {
		A = S
		goto U
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn4018(m, g, 17923536)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	U = c + 20
	if f&1 == 0 {
		goto V
	}
	j = U
W:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V&1 == 0 {
		X = j
		B = f
		C = g
		goto I
	}
	if V&64 != 0 {
		Y = j
		Z = f
		aa = g
		goto O
	}
	ab = j
	goto d
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	j = a3
	goto W
F:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16879150)
	a = m.M
	b = m.StepsLeft
	W = 1
	a5 = m.G1
	if a5 == W {
		r = c
		s = k
		t = l
		u = W
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	q = a8
	goto K
L:
	m.StepsLeft = b - 1
	Fn3992(m, q, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		r = q
		s = B
		t = C
		u = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bd = *(*int32)(unsafe.Add(a, _consts[18]))
	D = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3992(m, D, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = D
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(F)+120))
	if !(0 <= G+1073741824) {
		v = G
		goto m
	}
	ac = 1
	m.StepsLeft = b
	return G<<(uint(ac)%32) | ac
n:
	H = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	n = v
	ad = H
	ae = H
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	af = H
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	w = ad
	x = ae
ac:
	bK = m.G1
	ah = 0
	if base.B2i32(bK == ah)|base.B2i32(af == ah) != 0 {
		goto ad
	}
	d = w
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = 1
	bY = m.G1
	if bY == am {
		ao = v
		ap = am
		goto c
	}
	an = al
	goto o
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = by
	ad = bz
	ae = bA
	goto Y
ag:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	al = 0
	goto e
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	af = bH
	goto aa
ab:
	ag = n >> 31
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	w = bJ
	x = ag ^ n - ag
	goto ac
ad:
	J = 1
	m.StepsLeft = b - 1
	bL = Fn3251(m, w, J, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == J {
		goto ag
	}
	d = bL
	goto ae
af:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&16384 != 0 {
		goto ah
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = x
	aj = K
	ak = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ak
	if n < 0 {
		goto aj
	}
ak:
	al = d
	goto e
ah:
	ai = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = ai
	ak = x
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = aj & -8193
	goto ak
p:
	m.StepsLeft = b
	return an
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, l, R, S, T, f, n, g, U, V, W, X int32
	var Y, Z, aa, o, ab, x, ac, ad, d, ae, af, y, z, ag, h, ah int32
	var ai, aj, ak, al, i, am, an, ao, ap, p, A, B, C, aq, ar, as int32
	var at, au, av, aw, D, ax, ay, q, e, az, c, aA, aB, aC, aD, aE int32
	var aF, E, aG, aH, r, aI, F, aJ, s, aK, j, t, u, v, aL, G int32
	var H, aM, aN, aO, aP, aQ, aR, aS, aT, k, aU, aV, aW, I, aX, aY int32
	var J, K, aZ, a0, a1, a2, a3, a4, w, a5, a6, a7 int32
	L = m.G1
	if L == 2 {
		goto d
	}
	f = l0
	n = l1
	g = l2
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	o = 0
g:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(o == x) != 0 {
		goto h
	}
	d = g
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	y = base.B2i32(d == 2)
k:
	if y != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
o:
	aY = m.G1
	if aY == 0 {
		goto p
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
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = R
	n = S
	g = T
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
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
	o = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn1382(m, f, n, g)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		J = g
		K = 0
		goto b
	}
	d = ac
	goto i
j:
	y = f
	goto k
l:
	z = ae
	goto m
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	goto o
q:
	h = 0
	ah = m.G1
	if ah == 2 {
		goto s
	}
	p = d
	A = h
	B = h
	C = h
t:
	aq = m.G1
	if aq == 2 {
		goto u
	}
	D = h
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	t = A
	u = B
	v = C
x:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(D == G) != 0 {
		goto y
	}
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
c:
	I = 1
	aX = m.G1
	if aX == I {
		J = d
		K = I
		goto b
	}
	goto r
s:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = am
	A = an
	B = ap
	C = ao
	goto t
B:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = H
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	goto c
u:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	D = aw
	goto v
w:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	az = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c = az
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto D
	}
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&2147418113 == 1717960705 {
		goto F
	}
	E = c + 28
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(E) < uint32(aG+aH<<2) {
		c = E
		goto C
	}
	j = 0
a:
	t = j
	u = e
	v = q
	goto x
G:
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI&2 != 0 {
		j = r
		goto a
	}
	F = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F-4)))
	s = aJ & -4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aK&2 == 0 {
		F = s
		goto H
	}
	j = s
	goto a
D:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB != 0 {
		goto G
	}
	goto E
F:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	j = aF
	goto a
y:
	H = 0
	m.StepsLeft = b - 1
	Fn8652(m, u, t, H, p)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto B
	}
	goto z
A:
	m.G0 = v + 16
	goto c
p:
	m.StepsLeft = b
	return d
}
func Fn1345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, at, au, av, aw, ax, K, ay, az, n, x, aA, aB, aC, aD, aE int32
	var aF, aG, y, aH, L, o, aI, aJ, aK, aL, aM, z, aN, aO, aP, c int32
	var g, N, aQ, aR, aS, aT, aU, aV, aW, h, aX, d, aY, aZ, O, P int32
	var Q, e, f, a0, A, R, a1, S, a2, a3, a4, T, a5, i, U, j int32
	var k, a6, V, a7, a8, W, B, C, a9, ba, p, bb, bc, bd, X, Y int32
	var Z, be, bf, D, bg, bh, bi, q, r, s, t, bj, bk, bl, bm, bn int32
	var bo, E, bp, bq, br, aa, bs, u, bt, ab, bu, ac, v, bv, ad, bw int32
	var bx, by, bz, bA, ae, bB, bC, w, af, bD, bE, bF, bG, bH, bI, bJ int32
	var ag, bK, bL, ah, l, bM, bN, F, ai, bO, G, aj, H, bP, ak, bQ int32
	var bR, I, bS, bT, bU, bV, bW, bX, bY, al, bZ, b0, b1, am, an, b2 int32
	var ao, b3, ap, aq, ar, b4, b5, b6, b7, b8, b9, as, ca, cb, cc int32
	J = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	n = l0
	x = J
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	y = J
j:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(y == L) != 0 {
		goto k
	}
	u = x
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	v = n
n:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(y == 1) != 0 {
		goto o
	}
	ao = v
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = ay
	x = az
	goto h
c:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	m.StepsLeft = b
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = aG
	goto j
k:
	o = 0
	aI = m.G1
	if aI == 2 {
		goto r
	}
	c = n
	g = o
	N = o
s:
	aQ = m.G1
	if aQ == 2 {
		goto t
	}
	h = o
u:
	aX = m.G1
	if aX != 0 {
		goto v
	}
	d = base.B2i32(c == 0)
w:
	aY = m.G1
	if aY == 0 {
		goto x
	}
	Q = o
	e = g
	f = d
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
A:
	a1 = m.G1
	S = 0
	if base.B2i32(a1 == S)|base.B2i32(h == S) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	j = e
	k = f
b:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	W = c
	B = j
	C = k
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	p = W
L:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	X = p
	Y = B
	Z = C
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	D = X
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		ap = n
		aq = x
		ar = 0
		goto c
	}
	u = aa
	goto l
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aN
	g = aP
	N = aO
	goto s
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	aa = 0
	goto d
t:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = aW
	goto u
v:
	d = N
	goto w
x:
	if d != 0 {
		j = g
		k = d
		goto b
	}
	if c&3 != 0 {
		j = g
		k = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		j = g
		k = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = O & -2
	Q = P
	e = O
	f = P
	goto y
z:
	A = Q
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17923536 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if R != 0 {
		A = R
		goto V
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, f, 17923536)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = c
		r = e
		s = f
		t = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	T = c + 20
	if e&1 == 0 {
		goto W
	}
	i = T
X:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&1 == 0 {
		W = i
		B = e
		C = f
		goto J
	}
	if U&64 != 0 {
		X = i
		Y = e
		Z = f
		goto P
	}
	aa = i
	goto d
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	i = a5
	goto X
G:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16879150)
	a = m.M
	b = m.StepsLeft
	V = 1
	a7 = m.G1
	if a7 == V {
		q = c
		r = j
		s = k
		t = V
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	p = ba
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, p, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = p
		r = B
		s = C
		t = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	D = bf
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, D, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		q = D
		r = Y
		s = Z
		t = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if ab == 0 {
		goto Y
	}
	ac = ab
Z:
	v = ac
	goto n
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+132))
	ac = bu
	goto Z
o:
	ad = 0
	bw = m.G1
	if bw == 2 {
		goto aa
	}
	w = v
	af = ad
ab:
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	ag = ad
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	l = af
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	H = w
ah:
	bP = m.G1
	ak = 0
	if base.B2i32(bP == ak)|base.B2i32(ag == ak) != 0 {
		goto ai
	}
aj:
	bR = m.G1
	if bR == 0 {
		goto ak
	}
	I = H
e:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 1
	b2 = m.G1
	if b2 == an {
		ap = v
		aq = u
		ar = an
		goto c
	}
	ao = am
	goto p
aa:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = bB
	af = bC
	goto ab
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	am = 0
	goto f
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ag = bJ
	goto ad
ae:
	bL = m.G0
	ah = bL - 16
	m.G0 = ah
	l = ah
	goto af
ag:
	if w == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w+68)))
	F = bN & 16777215
	ai = base.B2i32(255 < uint32(F))
	if ai == 0 {
		goto ao
	}
	aj = ai
ap:
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	H = aj
	goto ah
an:
	I = 2
	goto e
ao:
	bO = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	G = Fn3086(m, bO, F)
	a = m.M
	b = m.StepsLeft
	if G != 2 {
		I = G
		goto e
	}
	aj = G
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn4012(m, 16795137, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.G0 = l + 16
	am = I
	goto f
q:
	m.StepsLeft = b
	return ao
}
func Fn1390(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, x, y, z, g, A, B, C, c, p, q, D, E, F int32
	var G, H, I, J, r, K, L, h, N, O, P, i, j, Q, s, R int32
	var S, T, U, k, V, t, l, n, u, W, d, X, Y, e, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, ah, ai int32
	_ = R
	f = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	c = l0
	p = f
	q = f
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	r = f
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	h = q
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	i = p
	j = h
k:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(r == s) != 0 {
		goto l
	}
c:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = A
	p = C
	q = B
	goto e
o:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	m.StepsLeft = b
	return
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = J
	goto g
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.B2i32(L&1 == 0)
	goto i
j:
	if h != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = P
	j = c + 20
	goto k
l:
	m.StepsLeft = b - 1
	R = m.T0[i].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	goto c
m:
	U = m.G0
	k = U - 16
	m.G0 = k
	if c == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if V != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9848(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	goto n
p:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == 0 {
		goto q
	}
	d = t
r:
	if d == 0 {
		e = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if X != 0 {
		e = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn4537(m, Y, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	Z = Fn4447(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, Z, c)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		e = n
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if u == 0 {
		e = n
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+12)))
	d = W
	goto r
}
func Fn1407(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int32
	var f, A, g, h, e, B, i, C, D, E, j, F, G, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	d = 0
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
	f = d
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	h = d
	e = d
g:
	B = m.G1
	if B == 0 {
		goto h
	}
i:
	E = m.G1
	j = 0
	if base.B2i32(E == j)|base.B2i32(f == j) != 0 {
		goto j
	}
a:
	G = m.G1
	if G == 0 {
		goto k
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
l:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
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
	f = z
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.B2i32(g&4 == 0)
	e = g
	goto g
h:
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 2 {
		goto m
	}
	if e&512 != 0 {
		goto a
	}
n:
	goto i
m:
	if e&512 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == D {
		goto n
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn1377(m, c, 2)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 2
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, c, f, d, x, y, z int32
	var A, B, C, D, g, E, F, j, k, G, l, H, I, n, J, K int32
	var o, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	f = l1
	d = l2
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = i
e:
	E = m.G1
	F = m.G1
	if F != 0 {
		goto f
	}
	j = base.B2i32(c == 10)
g:
	if j != 0 {
		goto h
	}
	k = 1
i:
	if k != 0 {
		goto j
	}
k:
	K = m.G1
	if K == 0 {
		goto l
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
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = u
	f = v
	d = w
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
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
	g = D
	goto e
f:
	j = i
	goto g
h:
	k = E
	goto i
j:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(g == l) != 0 {
		goto m
	}
n:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	goto k
m:
	m.StepsLeft = b - 1
	Fn1458(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		o = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn1458(m, d, f)
	a = m.M
	b = m.StepsLeft
	n = 1
	J = m.G1
	if J == n {
		o = n
		goto a
	}
	goto p
l:
	m.StepsLeft = b
	return 0
}
func Fn1474(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, D, E, F, q, G, H, h, i, I, J, K, L, N, O int32
	var P, Q, r, j, R, S, T, U, V, d, W, X, Y, Z, aa, k int32
	var l, g, s, t, ab, ac, ad, ae, af, ag, ah, u, ai, aj, n, v int32
	var ak, al, am, o, p, an, w, ao, ap, x, aq, ar, as, at, au, av int32
	var aw, e, ax, ay, az, y, aA, f, aB, z, aC, aD, b, aE, aF, aG int32
	var aH, aI, aJ, aK, A, aL, aM, aN int32
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	i = 0
c:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto d
	}
	r = 0
e:
	if base.B2i32(I == 0)|base.B2i32(r == 0) != 0 {
		goto f
	}
	f = i
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = G
	i = H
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
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = c
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	r = Q
	goto e
f:
	j = 0
	R = m.G1
	if R == 2 {
		goto j
	}
	k = h
	l = 104
	g = 17923796
	s = j
	t = j
k:
	ab = m.G1
	if ab == 2 {
		goto l
	}
	u = j
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	o = s
	p = t
o:
	an = m.G1
	w = 0
	if base.B2i32(an == w)|base.B2i32(u == w) != 0 {
		goto p
	}
	x = g
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto i
	}
	f = y
	goto g
j:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = W
	l = X
	g = Y
	s = aa
	t = Z
	goto k
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 20
	y = 0
	goto a
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto m
n:
	aj = m.G0
	n = aj - 16
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v+28)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	am = *(*int32)(unsafe.Add(a, uint32(al+328)))
	o = am
	p = n
	goto o
p:
	m.StepsLeft = c - 1
	ao = Fn4473(m, o, k, l, g)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto s
	}
	x = ao
	goto q
r:
	m.G0 = p + 16
	y = x
	goto a
h:
	z = f + 20
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aC&1 == 0 {
		goto t
	}
	b = z
u:
	base.MemoryFill(m, b, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	m.StepsLeft = c
	return f
t:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	b = aD
	goto u
}
func Fn1532(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, A, B, C, D, E, F, g, G, H, I, J, K, L, N, O int32
	var p, i, P, Q, R, S, T, d, U, V, W, X, Y, j, k, h int32
	var q, r, Z, aa, ab, ac, ad, ae, af, s, ag, ah, l, t, ai, aj int32
	var ak, n, o, al, u, am, an, v, ao, ap, aq, ar, as, at, au, e int32
	var av, aw, ax, w, ay, f, az, x, aA, aB, b, aC, aD, aE, aF, aG int32
	var y, aH, aI, aJ, aK, aL int32
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
c:
	G = m.G1
	H = m.G1
	if H == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(G == 0)|base.B2i32(p == 0) != 0 {
		goto f
	}
	f = g
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = F
	goto c
i:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + y
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = g
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + y
	m.StepsLeft = c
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
	i = 0
	P = m.G1
	if P == 2 {
		goto j
	}
	j = g
	k = 396
	h = 17923924
	q = i
	r = i
k:
	Z = m.G1
	if Z == 2 {
		goto l
	}
	s = i
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	n = q
	o = r
o:
	al = m.G1
	u = 0
	if base.B2i32(al == u)|base.B2i32(s == u) != 0 {
		goto p
	}
	v = h
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G1
	if ay == 1 {
		goto i
	}
	f = w
	goto g
j:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = U
	k = V
	h = W
	q = Y
	r = X
	goto k
s:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 20
	w = 0
	goto a
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto m
n:
	ah = m.G0
	l = ah - 16
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	ai = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+328)))
	n = ak
	o = l
	goto o
p:
	m.StepsLeft = c - 1
	am = Fn4473(m, n, j, k, h)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto s
	}
	v = am
	goto q
r:
	m.G0 = o + 16
	w = v
	goto a
h:
	x = f + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aA&1 == 0 {
		goto t
	}
	b = x
u:
	base.MemoryFill(m, b, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	m.StepsLeft = c
	return f
t:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	b = aB
	goto u
}
func Fn1610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, q, r, s, t, d, u, v, w, e, f, l, x, y, z int32
	var A, B, C, D, n, E, F, c, G, g, h, i, H, o, I, J int32
	var K, L, N, O, P, Q, R, j, S, T, U int32
	_ = I
	k = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	e = l0
	f = l1
	l = k
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	n = k
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = e
	h = f
	i = l
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(n == o) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = u
	f = v
	l = w
	goto b
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	n = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	g = c + 8
	h = c + 4
	i = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn1559(m, 1109, g, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto h
i:
	m.G0 = i + 16
	goto j
}
func Fn1704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, k, A, B, l, c, C, D, E, F, G, H int32
	var I, n, J, K, d, o, p, e, L, q, N, O, P, Q, R, g int32
	var S, T, U, h, f, r, V, s, W, X, Y, Z, aa, ab, ac, ad int32
	var t, ae, af, i, ag, ah, ai, aj, ak, al, am, j, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, u, ay, az, aA int32
	v = m.G1
	if v == 2 {
		goto b
	}
	l = l0
	c = l1
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	e = l
g:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(n == q) != 0 {
		goto h
	}
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = A
	c = B
	goto c
k:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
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
	n = I
	goto e
f:
	K = m.G0
	d = K - 16
	m.G0 = d
	o = 1000000
	p = base.I32_div_s(c, o)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(p)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (c - p*o) * 1000
	e = d
	goto g
h:
	N = m.G1
	if N == 2 {
		goto l
	}
	h = e
	f = 0
	r = 0
m:
	V = m.G1
	if V != 0 {
		goto n
	}
	s = 0
o:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto p
	}
	t = 0
q:
	if base.B2i32(W == 0)|base.B2i32(t == 0) != 0 {
		goto r
	}
	i = f
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto k
	}
	goto i
u:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = S
	f = T
	r = U
	goto m
n:
	s = r
	goto o
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = ad
	goto q
r:
	m.StepsLeft = b - 1
	ae = Fn9695(m, h, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto u
	}
	i = ae
	goto s
t:
	if i != 0 {
		goto v
	}
w:
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[21])) = i
	goto w
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, l, H, I, n, f, J, K, L, N, O, P int32
	var Q, o, R, S, p, c, T, q, g, U, V, W, X, Y, h, Z int32
	var aa, ab, e, r, s, ac, ad, ae, af, ag, ah, ai, t, aj, ak, u int32
	var i, d, al, j, am, v, w, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, x, aJ int32
	var aK, aL int32
	var y, z, A, aM, B, aN, aO int64
	_ = an
	C = m.G1
	if C == 2 {
		goto c
	}
	n = l0
	f = l1
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	o = 0
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	c = n
h:
	T = m.G1
	q = 0
	if base.B2i32(T == q)|base.B2i32(o == q) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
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
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = H
	f = I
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
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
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
	o = Q
	goto f
g:
	S = m.G0
	p = S - 16
	m.G0 = p
	c = p
	goto h
i:
	g = 0
	U = m.G1
	if U == 2 {
		goto m
	}
	e = c
	r = g
	s = g
n:
	ac = m.G1
	if ac == 2 {
		goto o
	}
	t = g
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	i = r
	d = s
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = i
t:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(t == v) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
a:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	goto j
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = Z
	r = ab
	s = aa
	goto n
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	goto b
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = ai
	goto p
q:
	ak = m.G0
	u = ak - 16
	m.G0 = u
	i = base.B2i32(e == 0)
	d = u
	goto r
s:
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	j = d + 8
	goto t
u:
	w = 0
	m.StepsLeft = b - 1
	an = Fn9709(m, w, 1000, j)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto y
	}
	goto v
w:
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	aq = base.I32_div_u_s(base.I32_wrap_i64(y-A*z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aq)
	goto a
x:
	m.G0 = d + 16
	goto b
k:
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	B = 1000
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = base.I64_div_s(aN, B)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i64_s(aM*B+aO+210866760000000), float64(8.64e+07))
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
}
func Fn1707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, l, H, I, n, f, J, K, L, N, O, P int32
	var Q, o, R, S, p, c, T, q, g, U, V, W, X, Y, h, Z int32
	var aa, ab, e, r, s, ac, ad, ae, af, ag, ah, ai, t, aj, ak, u int32
	var i, d, al, j, am, v, w, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, x, aJ int32
	var aK, aL int32
	var y, z, A, aM, B, aN, aO int64
	_ = an
	C = m.G1
	if C == 2 {
		goto c
	}
	n = l0
	f = l1
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	o = 0
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	c = n
h:
	T = m.G1
	q = 0
	if base.B2i32(T == q)|base.B2i32(o == q) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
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
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = H
	f = I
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
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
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
	o = Q
	goto f
g:
	S = m.G0
	p = S - 16
	m.G0 = p
	c = p
	goto h
i:
	g = 0
	U = m.G1
	if U == 2 {
		goto m
	}
	e = c
	r = g
	s = g
n:
	ac = m.G1
	if ac == 2 {
		goto o
	}
	t = g
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	i = r
	d = s
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = i
t:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(t == v) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
a:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	goto j
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = Z
	r = ab
	s = aa
	goto n
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	goto b
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = ai
	goto p
q:
	ak = m.G0
	u = ak - 16
	m.G0 = u
	i = base.B2i32(e == 0)
	d = u
	goto r
s:
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	j = d + 8
	goto t
u:
	w = 0
	m.StepsLeft = b - 1
	an = Fn9709(m, w, 1000, j)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto y
	}
	goto v
w:
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	aq = base.I32_div_u_s(base.I32_wrap_i64(y-A*z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aq)
	goto a
x:
	m.G0 = d + 16
	goto b
k:
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	B = 1000
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = base.I64_div_s(aN, B)
	*(*int64)(unsafe.Add(a, uint32(f))) = aM*B + aO + 210866760000000
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
}
func Fn1818(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, S, T, U, V, W, n, X, Y, Z, e, o, p, aa, ab, ac int32
	var ad, ae, af, ag, x, ah, ai, y, aj, q, z, A, ak, B, r, al int32
	var am, an, ao, ap, g, aq, ar, as, at, h, d, C, D, au, av, aw int32
	var ax, ay, az, aA, s, aB, aC, i, b, aD, aE, j, aF, E, aG, F int32
	var aH, aI, aJ, aK, aL, G, t, aM, aN, f, aO, H, aP, aQ, I, aR int32
	var J, aS, aT, K, aU, L, N, u, aV, aW, aX, aY, O, P, Q, aZ int32
	var a0, a1, a2, a3, a4, k, a5, a6, a7, l, a8, R, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, v, bi, bj, bk int32
	w = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	e = l0
	o = w
	p = 8
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	x = w
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(y)+16)))
	q = y
	z = base.B2i32(aj < 0)
i:
	if z != 0 {
		goto j
	}
	A = 1
k:
	if A != 0 {
		goto l
	}
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e = X
	o = Z
	p = Y
	goto e
o:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = c
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = ag
	goto g
h:
	q = o
	z = o
	goto i
j:
	A = ah
	goto k
l:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(x == B) != 0 {
		goto p
	}
	R = e
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	goto m
p:
	r = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	h = e
	d = p
	C = r
	D = r
t:
	au = m.G1
	if au == 2 {
		goto u
	}
	s = r
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	i = C
	b = D
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	j = h
z:
	aF = m.G1
	if j != 0 {
		goto A
	}
	E = 1
B:
	if E != 0 {
		goto C
	}
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
b:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	t = j
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	f = i
I:
	aO = m.G1
	if f != 0 {
		goto J
	}
	H = 1
K:
	if H != 0 {
		goto L
	}
	K = f
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	N = K
O:
	u = N
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto o
	}
	R = l
	goto q
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	C = at
	D = as
	goto t
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
u:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	s = aA
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto x
y:
	if i != 0 {
		t = h
		goto G
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto z
A:
	E = aF
	goto B
C:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(s == F) != 0 {
		goto R
	}
S:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto D
R:
	m.StepsLeft = c - 1
	Fn1729(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		O = j
		P = i
		Q = 0
		goto c
	}
	goto S
E:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
F:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	l = G
	goto a
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto I
J:
	H = aO
	goto K
L:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto T
	}
	J = f
U:
	aS = m.G1
	if aS == 0 {
		goto V
	}
	K = J
	goto M
T:
	m.StepsLeft = c - 1
	aQ = Fn1725(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	I = 1
	aR = m.G1
	if aR == I {
		O = t
		P = f
		Q = I
		goto c
	}
	J = aQ
	goto U
V:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = aT
	goto P
N:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = L
	goto O
Q:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if u == 0 {
		goto W
	}
	if d != 0 {
		goto X
	}
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
W:
	l = 0
	goto a
X:
	base.MemoryFill(m, u, int32(0), d)
	goto Y
r:
	m.StepsLeft = c
	return R
n:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = c
	return bb
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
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
	o = c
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
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn1739(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn1920(m *base.Module, l0 int32, l1 int32) int32 {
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
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[22]))))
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
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aj)+uint32(_consts[22]))))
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
	aL = 16945209
	aM = m.G0
	g = aM - 32
	n = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	A = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	if A == 0 {
		goto p
	}
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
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
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[22]))))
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
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[25]))))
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
	B = 16945210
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
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV)+uint32(_consts[22]))))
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
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aa, ab, ac, ad, ae, h, af, ag, ah, ai, u, v, i, H, aj int32
	var ak, al, am, an, ao, ap, I, aq, ar, w, j, as, J, x, at, au int32
	var av, aw, ax, c, ay, az, aA, aB, aC, d, y, K, L, k, aD, aE int32
	var aF, aG, aH, aI, aJ, l, aK, aL, N, e, n, aM, f, aN, O, P int32
	var aO, aP, z, aQ, o, Q, aR, aS, p, q, aT, aU, R, aV, S, r int32
	var T, U, aW, V, A, B, aX, aY, s, aZ, a0, a1, W, X, a2, C int32
	var D, E, F, a3, a4, a5, a6, a7, a8, g, a9, ba, bb, Y, bc, Z int32
	var bd, be, bf, bg, bh, bi, bj, t, bk, bl, bm int32
	G = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	u = l0
	v = l1
	i = l2
	H = G
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	I = G
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	j = H
h:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(I == J) != 0 {
		goto i
	}
	Z = i
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = af
	v = ag
	i = ah
	H = ai
	goto d
l:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = ap
	goto f
g:
	ar = m.G0
	w = ar - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = w
	goto h
i:
	x = 0
	at = m.G1
	if at == 2 {
		goto m
	}
	d = u
	y = v
	K = j
	L = x
	k = x
n:
	aD = m.G1
	if aD == 2 {
		goto o
	}
	l = x
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	e = K
	n = L
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	f = n
t:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(l == O) != 0 {
		goto u
	}
	z = d
v:
	aQ = m.G1
	if aQ == 0 {
		r = z
		T = f
		U = k
		goto w
	}
	o = z
	Q = f
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	p = Q
	q = k
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	S = o
B:
	r = S
	T = p
	U = q
w:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	A = T
	B = U
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	s = A
F:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	W = s
H:
	X = W
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		goto l
	}
	Z = Y
	goto j
m:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ay
	y = aC
	K = az
	L = aA
	k = aB
	goto n
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto b
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto p
q:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	e = N
	n = 0
	goto r
s:
	if n != 0 {
		o = d
		Q = n
		goto x
	}
	f = e + 12
	goto t
u:
	P = 1
	m.StepsLeft = b - 1
	aO = Fn9728(m, d, f, 18889364, 18889368, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == P {
		C = d
		D = f
		E = k
		F = 0
		goto a
	}
	z = aO
	goto v
y:
	aS = *(*int32)(unsafe.Add(a, _consts[26]))
	p = e + 12
	q = aS
	goto z
A:
	m.StepsLeft = b - 1
	aU = Fn9747(m, o, p, 18889364, q)
	a = m.M
	b = m.StepsLeft
	R = 1
	aV = m.G1
	if aV == R {
		C = o
		D = p
		E = q
		F = R
		goto a
	}
	S = aU
	goto B
C:
	V = -1
	A = V
	B = base.B2i32(r != V)
	goto D
E:
	if B != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[27]))
		s = aY
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 44
	X = A
	goto I
G:
	m.StepsLeft = b - 1
	a0 = Fn9718(m, r, s, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = r
		D = s
		E = B
		F = 2
		goto a
	}
	W = a0
	goto H
J:
	m.G0 = e + 16
	Y = X
	goto b
k:
	m.G0 = j + 16
	m.StepsLeft = b
	return Z
}
func Fn1962(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, h, w, x, e, i, y, z, A, B, C int32
	var D, E, f, F, j, G, c, d, H, k, I, J, K, L, l, n int32
	var N, o, O, p, P, Q, R, S, T, U, q, V, W, X int32
	var Y int64
	g = 0
	r = m.G1
	if r == 2 {
		goto c
	}
	e = l0
	i = g
d:
	y = m.G1
	if y == 2 {
		goto e
	}
	f = g
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	c = e
	d = i
h:
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(f == k) != 0 {
		goto i
	}
j:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Y = *(*int64)(unsafe.Add(a, uint32(L)+16))
	l = base.B2i32(Y != 0)
l:
	if l != 0 {
		goto m
	}
	n = 1
n:
	if n != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = w
	i = x
	goto d
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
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
	f = E
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)+72))
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c = G
	d = j
	goto h
i:
	m.StepsLeft = b - 1
	Fn1718(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		p = 0
		goto a
	}
	goto j
k:
	l = d
	goto l
m:
	n = J
	goto n
o:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
b:
	goto p
q:
	m.StepsLeft = b - 1
	Fn1780(m, c)
	a = m.M
	b = m.StepsLeft
	o = 1
	O = m.G1
	if O == o {
		p = o
		goto a
	}
	goto b
	goto b
}
func Fn1975(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, D, h, E, i, F, o, j, G, k, f, p, q, r, s, l int32
	var t, u, v, n, w, x, H, g, y, z, d, A, I, J, K, L int32
	var N, B, O, P, Q, R, S, T, U, V, W, X, Y, Z, C, aa int32
	var ab, c int32
	b = 0
	if l0&3 == b {
		f = l0
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D == 0 {
		goto d
	}
	h = l0 + 1
	if h&3 == 0 {
		f = h
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 0 {
		g = h
		goto c
	}
	i = l0 + 2
	if i&3 == 0 {
		f = i
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 0 {
		g = i
		goto c
	}
	o = 3
	j = l0 + o
	if j&o == 0 {
		f = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		g = j
		goto c
	}
	k = l0 + 4
	if k&3 != 0 {
		g = k
		goto c
	}
	f = k
b:
	p = f - 5
	q = f - 4
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto e
	}
	v = s
	n = l
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto f
	}
	g = x
c:
	y = g - l0
g:
	z = y & 1073741823
	if uint32(z) < 12 {
		c = b
		goto a
	}
	d = l0 + z
	A = d - 12
	I = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if I^27949|(J^106) != 0 {
		c = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if K != 57 {
		c = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[22]))))
	if N&8 == 0 {
		c = b
		goto a
	}
	B = 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d-B))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[22]))))
	if P&B == 0 {
		c = b
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d-7))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[22]))))
	if R&8 == 0 {
		c = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[22]))))
	if T&8 == 0 {
		c = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d-5))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[22]))))
	if V&8 == 0 {
		c = b
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[22]))))
	if X&8 == 0 {
		c = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))))
	if Z&8 == 0 {
		c = b
		goto a
	}
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d-C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))))
	c = int32(uint32(ab)>>3) & C
a:
	m.StepsLeft = e
	return c
d:
	y = 0
	goto g
}
func Fn2076(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var k, w, l, x, d, c, n, y, o, z, A, B, f, p, g, q int32
	var C, r int32
	var h, s, D, e, E, F, G, i, t, u, H, v, j int64
	k = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x == 0 {
		goto c
	}
	h = int64(*(*uint16)(unsafe.Add(a, uint32(l)+24)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if d <= 0 {
		j = h
		goto a
	}
	if 4 <= uint32(d) {
		goto d
	}
	p = k
	t = h
e:
	g = p<<2 + l0 + 120
	q = d & 3
	u = t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int64(*(*uint16)(unsafe.Add(a, uint32(C)+24)))
	v = (H + 1) * u
	r = q - 1
	if r != 0 {
		g = g + 4
		q = r
		u = v
		goto f
	}
	j = v
a:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return -1
d:
	c = l0 + 132
	n = k
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	e = 1
	o = 4
	z = *(*int32)(unsafe.Add(a, uint32(c-o)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(c-8)))
	F = int64(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	B = *(*int32)(unsafe.Add(a, uint32(c-12)))
	G = int64(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	i = (D + e) * ((E + e) * ((F + e) * ((G + e) * s)))
	f = n + o
	if d&124 != f {
		c = c + 16
		n = f
		s = i
		goto g
	}
	if d&3 == 0 {
		j = i
		goto a
	}
	p = f
	t = i
	goto e
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, D, E, F, j, G, H, I, s, k, l, J, K, L, N int32
	var O, P, Q, t, R, S, n, f, T, u, o, U, V, W, X, Y int32
	var d, Z, aa, ab, ac, ad, g, h, p, i, v, ae, af, ag, ah, ai int32
	var aj, ak, w, al, am, x, b, y, an, z, q, ao, A, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, r, aL, aM, aN int32
	B = m.G1
	if B == 2 {
		goto c
	}
	s = l0
	k = l2
	l = l3
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	t = 0
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	f = s
h:
	T = m.G1
	u = 0
	if base.B2i32(T == u)|base.B2i32(t == u) != 0 {
		goto i
	}
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	s = G
	k = H
	l = I
	goto d
l:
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
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	m.StepsLeft = c
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	t = Q
	goto f
g:
	S = m.G0
	n = S - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	f = n
	goto h
i:
	o = 0
	U = m.G1
	if U == 2 {
		goto m
	}
	g = k
	h = l
	p = 16819573
	i = f
	v = o
n:
	ae = m.G1
	if ae == 2 {
		goto o
	}
	w = o
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	b = v
	y = o
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	q = g
t:
	ao = m.G1
	A = 0
	if base.B2i32(ao == A)|base.B2i32(w == A) != 0 {
		goto u
	}
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
a:
	at = m.G1
	if at == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aD = m.G1
	if aD == 1 {
		goto l
	}
	goto j
m:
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
	g = Z
	h = aa
	p = ab
	i = ac
	v = ad
	goto n
y:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
	goto b
o:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	w = ak
	goto p
q:
	am = m.G0
	x = am - 32
	m.G0 = x
	b = x
	y = base.B2i32(g <= 0)
	goto r
s:
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	Fn1672(m, q, p, i)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto y
	}
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ar))) = uint8(as)
	goto a
x:
	m.G0 = b + 32
	goto b
k:
	m.G0 = f + 16
	m.StepsLeft = c
	return 0
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, f, g, h, k, z int32
	var A, B, C, D, E, F, l, G, n, H, d, i, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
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
	d = f
	i = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = *(*int32)(unsafe.Add(a, uint32(n)+48))
	d = n
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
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
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, f, g, h, k, z int32
	var A, B, C, D, E, F, l, G, n, H, d, i, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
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
	d = f
	i = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = *(*int32)(unsafe.Add(a, uint32(n)+56))
	d = n
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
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
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, f, g, h, k, z int32
	var A, B, C, D, E, F, l, G, n, H, d, i, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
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
	d = f
	i = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = *(*int32)(unsafe.Add(a, uint32(n)+68))
	d = n
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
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
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if k|F == 0 {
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
	D = Fn2209(m, b, d)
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
func Fn2287(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, b, h, y, z, A, B, C int32
	var D, E, i, F, G, d, H, j, I, k, l, e, J, n, K, L int32
	var o, p, N, O, P, Q, R, S, T, q, U, V, W int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	b = l0
	h = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	i = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = h
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	e = d
h:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto i
	}
	o = e
j:
	p = o
k:
	N = m.G1
	if N == 0 {
		goto l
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
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = w
	h = x
	goto b
m:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 8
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
	i = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = G
	goto f
g:
	if d != 0 {
		p = d
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if j == 0 {
		goto n
	}
	l = j
o:
	e = l
	goto h
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	k = I | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(k)
	l = k
	goto o
i:
	m.StepsLeft = c - 1
	K = Fn1844(m, b)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto m
	}
	o = K
	goto j
l:
	m.StepsLeft = c
	return p
}
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, N, i, j, O, P, k, Q, l, v, w, x, d, g, R int32
	var n, o, S, T, p, U, q, y, z, V, A, B, W, X, C, D int32
	var E, Y, F, e, h, Z, r, s, aa, ab, t, ac, u, G, H, ad int32
	var I, J, ae, af, K, L int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	c = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto j
	}
	i = f & -4
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = i
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 168 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != 0 {
		c = L
		goto i
	}
	goto h
j:
	if f&1 == 0 {
		j = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if N != l1 {
		j = f
		goto d
	}
	i = f&-4 | 2
	goto k
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q <= 0 {
		goto a
	}
	l = 8
	v = k
	w = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+v)))
	if x != 0 {
		goto q
	}
r:
	D = w + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < Y {
		l = l + 16
		v = E
		w = D
		goto p
	}
	goto a
l:
	if l2 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j & -2097153
	goto a
q:
	d = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto t
	}
	n = g & -4
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = n
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch S - 168 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2348(m, X, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		d = C
		goto s
	}
	goto r
t:
	if g&1 == 0 {
		o = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if R != l1 {
		o = g
		goto e
	}
	n = g&-4 | 2
	goto u
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U <= 0 {
		goto b
	}
	q = 8
	y = p
	z = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+y)))
	m.StepsLeft = b - 1
	Fn2348(m, V, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if A < W {
		q = q + 16
		y = B
		z = A
		goto x
	}
	goto b
v:
	if l2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if T != l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o & -2097153
	goto b
n:
	e = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto z
	}
	r = h & -4
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	s = r
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aa - 168 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn2348(m, af, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		e = K
		goto y
	}
	goto o
z:
	if h&1 == 0 {
		s = h
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Z != l1 {
		s = h
		goto f
	}
	r = h&-4 | 2
	goto A
C:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac <= 0 {
		goto c
	}
	u = 8
	G = t
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u+G)))
	m.StepsLeft = b - 1
	Fn2348(m, ad, l1, l2)
	a = m.M
	b = m.StepsLeft
	I = H + 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if I < ae {
		u = u + 16
		G = J
		H = I
		goto D
	}
	goto c
B:
	if l2 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ab != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s & -2097153
	goto c
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, h, s, t, d, c, u, v, w, x, y int32
	var z, A, i, B, C, j, D, E, F, G, e, f, H, k, I, J int32
	var K, L, N, O, P, Q, l, R, S, T int32
	g = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	d = l0
	c = l1
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	i = g
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	j = g
g:
	D = m.G1
	if D == 0 {
		goto h
	}
	e = d
	f = c
i:
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(i == k) != 0 {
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
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = s
	c = t
	goto c
l:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = base.B2i32(C != 172)
	goto g
h:
	if j != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if E&1 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = G
	f = F
	goto i
j:
	m.StepsLeft = b - 1
	Fn2490(m, e, f)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, o, e, b, p, q, r, s, t, u, g, v, w, x, y, z int32
	var A, B, C, D, E, h, i, d int32
	var j, F, k, l, n int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = l0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	e = l0
	b = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p != o {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if q != r {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if s&64 == 0 {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = 513
	if u&g != g {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if j&F == j {
		d = e
		goto b
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	n = k & l
	if n != l {
		goto c
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if w < v {
		goto c
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if y < x {
		goto c
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if A < z {
		goto c
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c
	return d
f:
	d = h
	goto b
a:
	h = b + 56
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		e = h
		b = i
		goto e
	}
	goto f
c:
	if k != n {
		goto a
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if B < C {
		goto a
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if E <= D {
		d = e
		goto b
	}
	goto a
	goto a
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, j, D, f, E, F, G, H, I, J, K, k int32
	var L, N, g, O, P, d, l, n, Q, o, p, R, S, T, U, V int32
	var q, W, c, X, Y, Z, aa, ab, ac, ad, r, ae, af, ag, s, t int32
	var h, ah, u, ai, aj, ak, al, am, an, ao, ap, aq, v, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, w, aE, aF, aG int32
	var aH, x, aI, e, aJ, i int64
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	x = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = 0
e:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int64)(unsafe.Add(a, uint32(O)+40))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	d = g
	e = aI
	l = base.B2i32(P&144 == 0)
g:
	if l != 0 {
		goto h
	}
	n = 1
i:
	if n != 0 {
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
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int64)(unsafe.Add(a, uint32(j)+4))
	f = D
	x = aH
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
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	k = K
	goto e
f:
	d = f
	e = x
	l = l1
	goto g
h:
	n = L
	goto i
j:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(k == o) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	goto k
o:
	p = 0
	R = m.G1
	if R == 2 {
		goto r
	}
	c = d
	i = e
s:
	X = m.G1
	if X == 2 {
		goto t
	}
	r = p
u:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	s = base.B2i32(ag&144 == 0)
w:
	if s != 0 {
		goto x
	}
	t = 1
y:
	h = 0
	ah = m.G1
	if base.B2i32(ah == h)|base.B2i32(r == h) != 0 {
		goto z
	}
	u = h
A:
	if u != 0 {
		goto B
	}
C:
	aj = m.G1
	if aj == 0 {
		goto D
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
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+4))
	c = W
	i = aJ
	goto s
E:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	goto a
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto u
v:
	s = p
	goto w
x:
	t = ae
	goto y
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	Fn1729(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto E
	}
	goto C
D:
	ak = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	goto a
q:
	m.StepsLeft = b
	return
l:
	ax = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto m
}
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, j, D, f, E, F, G, H, I, J, K, k int32
	var L, N, g, O, P, d, l, n, Q, o, p, R, S, T, U, V int32
	var q, W, c, X, Y, Z, aa, ab, ac, ad, r, ae, af, ag, s, t int32
	var h, ah, u, ai, aj, ak, al, am, an, ao, ap, aq, v, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, w, aE, aF, aG int32
	var aH, x, aI, e, aJ, i int64
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	x = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = 0
e:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int64)(unsafe.Add(a, uint32(O)+104))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	d = g
	e = aI
	l = base.B2i32(P&144 == 0)
g:
	if l != 0 {
		goto h
	}
	n = 1
i:
	if n != 0 {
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
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int64)(unsafe.Add(a, uint32(j)+4))
	f = D
	x = aH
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
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	k = K
	goto e
f:
	d = f
	e = x
	l = l1
	goto g
h:
	n = L
	goto i
j:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(k == o) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	goto k
o:
	p = 0
	R = m.G1
	if R == 2 {
		goto r
	}
	c = d
	i = e
s:
	X = m.G1
	if X == 2 {
		goto t
	}
	r = p
u:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	s = base.B2i32(ag&144 == 0)
w:
	if s != 0 {
		goto x
	}
	t = 1
y:
	h = 0
	ah = m.G1
	if base.B2i32(ah == h)|base.B2i32(r == h) != 0 {
		goto z
	}
	u = h
A:
	if u != 0 {
		goto B
	}
C:
	aj = m.G1
	if aj == 0 {
		goto D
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
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+4))
	c = W
	i = aJ
	goto s
E:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	goto a
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto u
v:
	s = p
	goto w
x:
	t = ae
	goto y
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	Fn1729(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto E
	}
	goto C
D:
	ak = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	goto a
q:
	m.StepsLeft = b
	return
l:
	ax = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto m
}
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, j, D, f, E, F, G, H, I, J, K, k int32
	var L, N, g, O, P, d, l, n, Q, o, p, R, S, T, U, V int32
	var q, W, c, X, Y, Z, aa, ab, ac, ad, r, ae, af, ag, s, t int32
	var h, ah, u, ai, aj, ak, al, am, an, ao, ap, aq, v, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, w, aE, aF, aG int32
	var aH, x, aI, e, aJ, i int64
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	x = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = 0
e:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int64)(unsafe.Add(a, uint32(O)+112))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	d = g
	e = aI
	l = base.B2i32(P&144 == 0)
g:
	if l != 0 {
		goto h
	}
	n = 1
i:
	if n != 0 {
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
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int64)(unsafe.Add(a, uint32(j)+4))
	f = D
	x = aH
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
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	k = K
	goto e
f:
	d = f
	e = x
	l = l1
	goto g
h:
	n = L
	goto i
j:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(k == o) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	goto k
o:
	p = 0
	R = m.G1
	if R == 2 {
		goto r
	}
	c = d
	i = e
s:
	X = m.G1
	if X == 2 {
		goto t
	}
	r = p
u:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	s = base.B2i32(ag&144 == 0)
w:
	if s != 0 {
		goto x
	}
	t = 1
y:
	h = 0
	ah = m.G1
	if base.B2i32(ah == h)|base.B2i32(r == h) != 0 {
		goto z
	}
	u = h
A:
	if u != 0 {
		goto B
	}
C:
	aj = m.G1
	if aj == 0 {
		goto D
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
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+4))
	c = W
	i = aJ
	goto s
E:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	goto a
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto u
v:
	s = p
	goto w
x:
	t = ae
	goto y
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	Fn1729(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto E
	}
	goto C
D:
	ak = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	goto a
q:
	m.StepsLeft = b
	return
l:
	ax = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto m
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, V, W, X, Y, u, Z, aa, e, v, ab, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, n, y, z, al, A, o, am, an, ao, ap int32
	var aq, g, ar, as, at, au, h, d, B, C, av, aw, ax, ay, az, aA int32
	var aB, p, aC, aD, i, b, aE, aF, j, aG, D, aH, E, aI, aJ, aK int32
	var aL, aM, F, q, aN, aO, f, aP, G, aQ, aR, H, aS, I, aT, aU int32
	var J, aV, K, L, r, aW, aX, aY, aZ, N, O, P, a0, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, l, a9, s, ba, Q, bb, bc, R, t, bd int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm int32
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	w = 0
g:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(ak < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bd = m.G1
	if t != 0 {
		goto q
	}
	S = 1
r:
	if S == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Z
	v = aa
	goto e
u:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = n
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = ah
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ai
	goto k
l:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(w == A) != 0 {
		goto v
	}
	s = e
w:
	ba = m.G1
	if ba == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
v:
	o = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	h = e
	d = 24
	B = o
	C = o
y:
	av = m.G1
	if av == 2 {
		goto z
	}
	p = o
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	i = B
	b = C
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	j = h
E:
	aG = m.G1
	if j != 0 {
		goto F
	}
	D = 1
G:
	if D != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
b:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	q = j
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	f = i
N:
	aP = m.G1
	if f != 0 {
		goto O
	}
	G = 1
P:
	if G != 0 {
		goto Q
	}
	J = f
R:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	L = J
T:
	r = L
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a9 = m.G1
	if a9 == 1 {
		goto u
	}
	s = l
	goto w
x:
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
	h = ar
	d = as
	B = au
	C = at
	goto y
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	l = 0
	goto a
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	p = aB
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aD
	goto C
D:
	if i != 0 {
		q = h
		goto L
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aF&144 == 0)
	goto E
F:
	D = aG
	goto G
H:
	aH = m.G1
	E = 0
	if base.B2i32(aH == E)|base.B2i32(p == E) != 0 {
		goto W
	}
X:
	aJ = m.G1
	if aJ == 0 {
		goto b
	}
	goto I
W:
	m.StepsLeft = c - 1
	Fn1729(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto X
J:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	goto b
K:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aO)
	goto N
O:
	G = aP
	goto P
Q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(p == 1) != 0 {
		goto Y
	}
	I = f
Z:
	aT = m.G1
	if aT == 0 {
		goto aa
	}
	J = I
	goto R
Y:
	m.StepsLeft = c - 1
	aR = Fn1725(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aS = m.G1
	if aS == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aR
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aU
	goto U
S:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto T
V:
	aX = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if r == 0 {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aZ
	goto a
ab:
	l = 0
	goto a
ac:
	base.MemoryFill(m, r, int32(0), d)
	goto ad
n:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bc
	goto o
q:
	S = bd
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
	goto t
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, W, X, u, Y, Z, e, v, aa, ab, ac, ad, ae, af int32
	var ag, w, ah, ai, x, aj, n, y, z, ak, A, o, al, am, an, ao int32
	var ap, g, aq, ar, as, at, h, d, B, C, au, av, aw, ax, ay, az int32
	var aA, p, aB, aC, i, b, aD, aE, j, aF, D, aG, E, aH, aI, aJ int32
	var aK, aL, F, q, aM, aN, f, aO, G, aP, aQ, H, aR, I, aS, aT int32
	var J, aU, K, L, r, aV, aW, aX, aY, N, O, P, aZ, a0, a1, a2 int32
	var a3, a4, k, a5, a6, a7, l, a8, s, a9, Q, ba, bb, R, t, bc int32
	var bd, be, bf, bg, bh, bi, S, bj, bk, bl int32
	var bm int64
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	w = 0
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(aj < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Y
	v = Z
	goto e
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = ag
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ah
	goto k
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(w == A) != 0 {
		goto t
	}
	s = e
u:
	a9 = m.G1
	if a9 == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
t:
	o = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	h = e
	d = 24
	B = o
	C = o
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	p = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	i = B
	b = C
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = h
C:
	aF = m.G1
	if j != 0 {
		goto D
	}
	D = 1
E:
	if D != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = j
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	f = i
L:
	aO = m.G1
	if f != 0 {
		goto M
	}
	G = 1
N:
	if G != 0 {
		goto O
	}
	J = f
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	L = J
R:
	r = L
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	s = l
	goto u
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	B = at
	C = as
	goto w
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto A
B:
	if i != 0 {
		q = h
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto C
D:
	D = aF
	goto E
F:
	aG = m.G1
	E = 0
	if base.B2i32(aG == E)|base.B2i32(p == E) != 0 {
		goto U
	}
V:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto G
U:
	m.StepsLeft = c - 1
	Fn1729(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto V
H:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto L
M:
	G = aO
	goto N
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	I = f
X:
	aS = m.G1
	if aS == 0 {
		goto Y
	}
	J = I
	goto P
W:
	m.StepsLeft = c - 1
	aQ = Fn1725(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aQ
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aT
	goto S
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto R
T:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if r == 0 {
		goto Z
	}
	if d != 0 {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
Z:
	l = 0
	goto a
aa:
	base.MemoryFill(m, r, int32(0), d)
	goto ab
n:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bb
	goto o
q:
	bm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	goto r
}
func Fn2700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, W, X, u, Y, Z, e, v, aa, ab, ac, ad, ae, af int32
	var ag, w, ah, ai, x, aj, n, y, z, ak, A, o, al, am, an, ao int32
	var ap, g, aq, ar, as, at, h, d, B, C, au, av, aw, ax, ay, az int32
	var aA, p, aB, aC, i, b, aD, aE, j, aF, D, aG, E, aH, aI, aJ int32
	var aK, aL, F, q, aM, aN, f, aO, G, aP, aQ, H, aR, I, aS, aT int32
	var J, aU, K, L, r, aV, aW, aX, aY, N, O, P, aZ, a0, a1, a2 int32
	var a3, a4, k, a5, a6, a7, l, a8, s, a9, Q, ba, bb, R, t, bc int32
	var bd, be, bf, bg, bh, bi, S, bj, bk, bl int32
	var bm int64
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	w = 0
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(aj < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Y
	v = Z
	goto e
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = ag
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ah
	goto k
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(w == A) != 0 {
		goto t
	}
	s = e
u:
	a9 = m.G1
	if a9 == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
t:
	o = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	h = e
	d = 24
	B = o
	C = o
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	p = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	i = B
	b = C
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = h
C:
	aF = m.G1
	if j != 0 {
		goto D
	}
	D = 1
E:
	if D != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = j
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	f = i
L:
	aO = m.G1
	if f != 0 {
		goto M
	}
	G = 1
N:
	if G != 0 {
		goto O
	}
	J = f
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	L = J
R:
	r = L
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	s = l
	goto u
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	B = at
	C = as
	goto w
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto A
B:
	if i != 0 {
		q = h
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto C
D:
	D = aF
	goto E
F:
	aG = m.G1
	E = 0
	if base.B2i32(aG == E)|base.B2i32(p == E) != 0 {
		goto U
	}
V:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto G
U:
	m.StepsLeft = c - 1
	Fn1729(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto V
H:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto L
M:
	G = aO
	goto N
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	I = f
X:
	aS = m.G1
	if aS == 0 {
		goto Y
	}
	J = I
	goto P
W:
	m.StepsLeft = c - 1
	aQ = Fn1725(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aQ
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aT
	goto S
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto R
T:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if r == 0 {
		goto Z
	}
	if d != 0 {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
Z:
	l = 0
	goto a
aa:
	base.MemoryFill(m, r, int32(0), d)
	goto ab
n:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bb
	goto o
q:
	bm = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bm + 1
	goto r
}
func Fn2989(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, as, at, L, r, N, c, h, au, av, O, s, P, aw, ax, t int32
	var Q, ay, R, az, aA, aB, aC, u, S, aD, aE, T, aF, aG, aH, aI int32
	var aJ, i, v, w, U, aK, V, aL, aM, aN, aO, x, W, d, j, aP int32
	var aQ, X, y, Y, aR, aS, z, Z, aT, aa, aU, aV, aW, aX, A, ab int32
	var aY, aZ, ac, a0, a1, a2, a3, a4, k, B, ad, a5, e, l, a6, a7 int32
	var ae, C, af, a8, a9, D, ag, ba, ah, bb, bc, bd, be, E, ai, bf int32
	var bg, aj, bh, bi, bj, bk, bl, n, F, f, o, bm, bn, ak, G, al int32
	var bo, bp, H, am, bq, an, br, bs, bt, bu, I, ao, bv, bw, ap, bx int32
	var by, bz, bA, bB, p, J, q, bC, bD, K, aq, bE, ar, bF, bG, bH int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch as {
	case 0, 4, 9:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a6 {
	case 0, 4, 9:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	bj = Fn2989(m, bi, l1)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	m.StepsLeft = b - 1
	bl = Fn2989(m, bk, l1)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto f
	}
	n = 1
a:
	F = n
l:
	if F == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l1
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bm {
	case 0, 4, 9:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	bz = Fn2989(m, by, l1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	bB = Fn2989(m, bA, l1)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto h
	}
	p = 1
b:
	J = p
m:
	if J != 0 {
		goto g
	}
	q = 1
c:
	m.StepsLeft = b
	return q
g:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bC - 4 {
	case 0, 5:
		goto y
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < bD {
		goto z
	}
i:
	m.StepsLeft = b
	return 0
A:
	x = l0 + 40
	W = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aP {
	case 0, 4, 9:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	a2 = Fn2989(m, a1, l1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	a4 = Fn2989(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto j
	}
	k = 1
d:
	B = k
n:
	if B == 0 {
		goto g
	}
	ad = W + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad < a5 {
		x = x + 4
		W = ad
		goto B
	}
	q = V
	goto c
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	m.StepsLeft = b
	return base.B2i32(0 < aO)
r:
	V = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aL <= 0 {
		q = V
		goto c
	}
	goto A
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if at <= 0 {
		q = g
		goto c
	}
	L = g
	r = l0 + 40
	N = g
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	switch au {
	case 0, 4, 9:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aH = Fn2989(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	aJ = Fn2989(m, aI, l1)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto k
	}
	i = 1
e:
	v = i
o:
	if v != 0 {
		goto J
	}
	w = L
K:
	U = N + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U < aK {
		L = w
		r = r + 4
		N = U
		goto F
	}
	q = w
	goto c
k:
	m.StepsLeft = b - 1
	Fn2990(m, c)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto o
L:
	u = c + 40
	S = h
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	aE = Fn2989(m, aD, l1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto k
	}
	T = S + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if T < aF {
		u = u + 4
		S = T
		goto M
	}
	i = R
	goto e
G:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	v = base.B2i32(0 < aC)
	goto o
I:
	R = 1
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az <= 0 {
		i = R
		goto e
	}
	goto L
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av <= 0 {
		i = h
		goto e
	}
	O = h
	s = c + 40
	P = h
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ax = Fn2989(m, aw, l1)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto O
	}
	t = O
P:
	Q = P + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Q < ay {
		O = t
		s = s + 4
		P = Q
		goto N
	}
	i = t
	goto e
O:
	t = 1
	goto P
J:
	w = 1
	goto K
j:
	m.StepsLeft = b - 1
	Fn2990(m, d)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto n
Q:
	A = d + 40
	ab = j
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	aZ = Fn2989(m, aY, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto j
	}
	ac = ab + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac < a0 {
		A = A + 4
		ab = ac
		goto R
	}
	k = aa
	goto d
C:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	B = base.B2i32(0 < aX)
	goto n
E:
	aa = 1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aU <= 0 {
		k = aa
		goto d
	}
	goto Q
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aQ <= 0 {
		k = j
		goto d
	}
	X = j
	y = d + 40
	Y = j
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	aS = Fn2989(m, aR, l1)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto T
	}
	z = X
U:
	Z = Y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Z < aT {
		X = z
		y = y + 4
		Y = Z
		goto S
	}
	k = z
	goto d
T:
	z = 1
	goto U
f:
	m.StepsLeft = b - 1
	Fn2990(m, e)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto l
V:
	E = e + 40
	ai = l
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	bg = Fn2989(m, bf, l1)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto f
	}
	aj = ai + 1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aj < bh {
		E = E + 4
		ai = aj
		goto W
	}
	n = ah
	goto a
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	F = base.B2i32(0 < be)
	goto l
u:
	ah = 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bb <= 0 {
		n = ah
		goto a
	}
	goto V
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if a7 <= 0 {
		n = l
		goto a
	}
	ae = l
	C = e + 40
	af = l
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	a9 = Fn2989(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto Y
	}
	D = ae
Z:
	ag = af + 1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ag < ba {
		ae = D
		C = C + 4
		af = ag
		goto X
	}
	n = D
	goto a
Y:
	D = 1
	goto Z
h:
	m.StepsLeft = b - 1
	Fn2990(m, f)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto m
aa:
	I = f + 40
	ao = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bw = Fn2989(m, bv, l1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto h
	}
	ap = ao + 1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ap < bx {
		I = I + 4
		ao = ap
		goto ab
	}
	p = an
	goto b
v:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	J = base.B2i32(0 < bu)
	goto m
x:
	an = 1
	br = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if br <= 0 {
		p = an
		goto b
	}
	goto aa
w:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bn <= 0 {
		p = o
		goto b
	}
	ak = o
	G = f + 40
	al = o
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	bp = Fn2989(m, bo, l1)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto ad
	}
	H = ak
ae:
	am = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if am < bq {
		ak = H
		G = G + 4
		al = am
		goto ac
	}
	p = H
	goto b
ad:
	H = 1
	goto ae
y:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = 0
	goto i
z:
	K = l0 + 40
	aq = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn2990(m, bE)
	a = m.M
	b = m.StepsLeft
	ar = aq + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ar < bF {
		K = K + 4
		aq = ar
		goto af
	}
	goto i
	goto i
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, f, g, k, y, z, A int32
	var B, C, D, E, l, F, G, c, d, h, H, n, o, I, J, p int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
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
	d = g
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = d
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
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	g = w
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
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	d = c + 12
	h = c
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	I = Fn3083(m, o, d, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == o {
		goto j
	}
	p = I
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, e, L, N, O, P, Q, R, S, p int32
	var T, q, U, f, r, g, V, s, j, W, X, Y, Z, aa, k, ab int32
	var ac, ad, d, t, u, ae, af, ag, ah, ai, aj, ak, v, al, w, am int32
	var h, i, an, x, l, ao, ap, c, aq, n, y, ar, z, A, as, at int32
	var au, av, aw, ax, o, ay, az, aA, B, aB, C, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM int32
	E = m.G1
	if E == 2 {
		goto b
	}
	e = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	g = e
g:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto h
	}
	C = g
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto c
k:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + D
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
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
	p = S
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&8192 != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+12)))
	f = U
m:
	if 0 <= f+1073741824 {
		goto n
	}
	g = f
	goto g
l:
	f = int32(uint32(q)>>15) & 127
	goto m
n:
	r = 1
	m.StepsLeft = b
	return f<<(uint(r)%32) | r
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto o
	}
	d = g
	t = j
	u = j
p:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	v = j
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	h = t
	i = u
t:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(v == x) != 0 {
		goto u
	}
	c = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto k
	}
	C = B
	goto i
o:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ab
	t = ac
	u = ad
	goto p
x:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	B = 0
	goto a
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto r
s:
	w = d >> 31
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	h = am
	i = w ^ d - w
	goto t
u:
	l = 1
	m.StepsLeft = b - 1
	ao = Fn3251(m, h, l, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == l {
		goto x
	}
	c = ao
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&16384 != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	z = n
	A = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto A
	}
B:
	B = c
	goto a
y:
	y = n&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = i
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto B
j:
	m.StepsLeft = b
	return C
}
func Fn3161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, e, L, N, O, P, Q, R, S, p int32
	var T, q, U, f, r, g, V, s, j, W, X, Y, Z, aa, k, ab int32
	var ac, ad, d, t, u, ae, af, ag, ah, ai, aj, ak, v, al, w, am int32
	var h, i, an, x, l, ao, ap, c, aq, n, y, ar, z, A, as, at int32
	var au, av, aw, ax, o, ay, az, aA, B, aB, C, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM int32
	E = m.G1
	if E == 2 {
		goto b
	}
	e = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	g = e
g:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto h
	}
	C = g
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto c
k:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + D
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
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
	p = S
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&8192 != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+12)))
	f = U
m:
	if 0 <= f+1073741824 {
		goto n
	}
	g = f
	goto g
l:
	f = int32(uint32(q)>>15) & 127
	goto m
n:
	r = 1
	m.StepsLeft = b
	return f<<(uint(r)%32) | r
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto o
	}
	d = g
	t = j
	u = j
p:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	v = j
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	h = t
	i = u
t:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(v == x) != 0 {
		goto u
	}
	c = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto k
	}
	C = B
	goto i
o:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ab
	t = ac
	u = ad
	goto p
x:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	B = 0
	goto a
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto r
s:
	w = d >> 31
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	h = am
	i = w ^ d - w
	goto t
u:
	l = 1
	m.StepsLeft = b - 1
	ao = Fn3251(m, h, l, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == l {
		goto x
	}
	c = ao
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&16384 != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	z = n
	A = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto A
	}
B:
	B = c
	goto a
y:
	y = n&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = i
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto B
j:
	m.StepsLeft = b
	return C
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, h, J, K, L, i, j, k, N, O, P, Q int32
	var R, S, T, l, U, s, V, W, e, X, t, Y, Z, aa, ab, ac int32
	var n, ad, ae, af, c, o, u, ag, ah, ai, aj, ak, al, am, v, an int32
	var d, ao, w, x, ap, aq, f, ar, y, as, at, g, au, av, aw, ax int32
	var ay, az, p, aA, aB, aC, q, z, aD, A, aE, B, C, D, aF, aG int32
	var aH, aI, aJ, aK, r, aL, aM, aN int32
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
	j = l1
	k = l2
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = 0
g:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(l == s) != 0 {
		goto h
	}
	e = i
i:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	A = e
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = J
	j = K
	k = L
	goto e
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	m.StepsLeft = b
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	m.StepsLeft = b - 1
	V = Fn7931(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		C = i
		D = 0
		goto c
	}
	e = V
	goto i
j:
	t = 0
	Y = m.G1
	if Y == 2 {
		goto m
	}
	c = j
	o = e
	u = t
n:
	ag = m.G1
	if ag == 2 {
		goto o
	}
	v = t
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	d = u
r:
	ao = m.G1
	w = 0
	if base.B2i32(ao == w)|base.B2i32(v == w) != 0 {
		goto s
	}
	f = c
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = 1
	aD = m.G1
	if aD == z {
		C = e
		D = z
		goto c
	}
	A = q
	goto k
m:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = ad
	o = ae
	u = af
	goto n
v:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	q = 0
	goto a
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	v = am
	goto p
q:
	if c != 0 {
		d = 0
		goto r
	}
	q = 1
	goto a
s:
	x = 0
	m.StepsLeft = b - 1
	ap = Fn8617(m, c, o, x)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto v
	}
	f = ap
	goto t
u:
	if f == 0 {
		g = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if y == 0 {
		g = d
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if as&15 == 7 {
		g = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	g = int32(uint32(at)>>20) & 1
b:
	q = g
	goto a
l:
	if A != 0 {
		goto w
	}
	B = 0
x:
	m.StepsLeft = b
	return B
w:
	B = 6
	goto x
}
func Fn3244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, f, t, u, g, c, v, w, x, y, z, A int32
	var B, h, C, i, D, j, E, d, e, F, k, G, H, l, I, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	c = l1
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	h = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	d = g
	e = c
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(h == k) != 0 {
		goto g
	}
	l = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = t
	c = u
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
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	h = B
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&8192 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = D
l:
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	d = E
	e = j
	goto f
k:
	j = int32(uint32(i)>>15) & 127
	goto l
g:
	m.StepsLeft = b - 1
	G = Fn3062(m, d, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	l = G
	goto h
i:
	m.StepsLeft = b
	return l
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, e, D, E, F, f, c, k, G, H, I, J int32
	var K, L, N, l, O, P, n, g, o, Q, p, R, h, S, q, T int32
	var U, V, W, X, r, Y, Z, d, i, aa, ab, ac, ad, ae, af, ag int32
	var ah, s, t, ai, aj, u, ak, al, am, an, ao, ap, aq, v, ar, as int32
	var at, w, au, x, av, aw, ax, ay, az, aA, aB, j, aC, aD, aE int32
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	c = l1
	k = l2
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	l = 0
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	h = k
g:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(l == q) != 0 {
		goto h
	}
	x = c
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = D
	c = E
	k = F
	goto c
k:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	m.StepsLeft = b
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	l = N
	goto e
f:
	P = m.G0
	n = 16
	g = P - n
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	p = *(*int32)(unsafe.Add(a, uint32(Q+n)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R | 4096
	h = g
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	d = f
	i = c
m:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto n
	}
	s = 0
o:
	if base.B2i32(aa == 0)|base.B2i32(s == 0) != 0 {
		goto p
	}
	u = d
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	au = m.G1
	if au == 1 {
		goto k
	}
	x = w
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = Y
	i = Z
	goto m
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	w = 0
	goto a
n:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto o
p:
	t = 0
	m.StepsLeft = b - 1
	ai = Fn8696(m, d, i, t)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto s
	}
	u = ai
	goto q
r:
	w = u
	goto a
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return x
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, f, g, d, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, o, J int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	d = l2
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
	h = d
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = u
	g = v
	d = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	h = H
	i = G
	goto f
g:
	o = 0
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32))(m, g, o, f, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, v, w, x, y, z, c, A, B, C, D, i, d, j, r, E int32
	var F, G, H, I, J, K, s, L, N, O, k, l, P, t, Q, R int32
	var S, T, U, e, V, W, X, Y, f, n, o, p, Z, aa, ab, ac int32
	var ad, ae, af, ag, u, ah, ai, aj, ak, al, am, an, ao, ap, g, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, h, aB, aC, aD int32
	_ = ah
	q = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	i = l0
	d = l1
	j = l2
	r = q
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	s = q
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	k = j
	l = r
g:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(s == t) != 0 {
		goto h
	}
i:
	au = m.G1
	if au == 0 {
		goto j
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
	i = A
	d = B
	j = C
	r = D
	goto c
k:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	s = K
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	l = int32(uint32(N)>>18) & 3
	goto g
h:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	f = k
	n = i
	o = d
	p = l
m:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(Z == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
q:
	aj = m.G1
	if aj == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	at = m.G1
	if at == 1 {
		goto k
	}
	goto i
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = V
	n = W
	o = X
	p = Y
	goto m
r:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	goto a
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = ag
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn8705(m, f, n, o, p, f)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto r
	}
	goto q
j:
	m.StepsLeft = b
	return 0
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, u, h, c, v, w, x, y, z int32
	var A, B, i, C, j, D, d, k, E, F, G, e, H, l, I, J int32
	var K, L, N, O, P, Q, n, R, S, T int32
	f = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	h = l0
	c = l2
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	i = f
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	d = h
	k = f
g:
	E = m.G1
	if E == 0 {
		goto h
	}
	e = d
i:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(i == l) != 0 {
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
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = t
	c = u
	goto c
l:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	i = B
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d = j
	k = base.B2i32(D&15 != 11)
	goto g
h:
	if k != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	e = G
	goto i
j:
	m.StepsLeft = b - 1
	Fn8662(m, c, e)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn3458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, u, v, f, w, x, y, c, j, k, z, A, B int32
	var C, D, E, F, l, G, H, d, g, h, I, n, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = e
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = j
	h = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	q = c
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
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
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
	l = F
	goto d
e:
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d + 12
	h = d
	goto f
g:
	o = 1
	p = 0
	m.StepsLeft = b - 1
	J = Fn3450(m, o, g, c, p, 1832)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == o {
		goto j
	}
	q = J
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, k, aj, ak, al, am, r, l, s, t, an, ao int32
	var ap, aq, ar, as, at, u, au, J, v, av, aw, ax, ay, az, w, aA int32
	var aB, aC, h, K, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, aM int32
	var x, y, aN, O, P, aO, aP, Q, aQ, aR, aS, aT, aU, aV, aW, z int32
	var aX, aY, aZ, R, a0, A, a1, S, B, a2, a3, a4, a5, a6, d, a7 int32
	var a8, a9, ba, bb, bc, e, n, f, i, o, T, bd, be, bf, bg, bh int32
	var bi, bj, p, bk, bl, U, V, c, C, bm, W, bn, j, bo, X, Y int32
	var bp, bq, D, br, E, bs, Z, bt, aa, bu, bv, F, bw, bx, by, G int32
	var H, I, bz, bA, bB, bC, bD, bE, g, bF, bG, bH, ab, bI, ac, ad int32
	var bJ, bK, bL, bM, bN, bO, q, bP, bQ, bR int32
	ae = m.G1
	if ae == 2 {
		goto e
	}
	r = l0
	l = l1
	s = l2
	t = l3
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	u = 0
h:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(u == J) != 0 {
		goto i
	}
	A = l
j:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = aj
	l = ak
	s = al
	t = am
	goto f
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	u = at
	goto h
i:
	v = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	h = l
	K = v
	L = v
n:
	aD = m.G1
	if aD == 2 {
		goto o
	}
	N = v
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	x = K
	y = L
r:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(N == O) != 0 {
		goto s
	}
	Q = h
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		ac = l
		ad = 0
		goto b
	}
	A = R
	goto j
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h = aA
	K = aC
	L = aB
	goto n
v:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	R = 0
	goto c
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn9839(m, h)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	x = aL
	y = aM
	goto r
s:
	P = 0
	m.StepsLeft = b - 1
	aO = Fn7937(m, h, x, y, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	Q = aO
	goto t
u:
	R = Q
	goto c
k:
	S = 2
	B = 0
	a2 = m.G1
	if a2 == S {
		goto w
	}
	e = r
	n = A
	f = s
	i = t
	o = S
	T = B
x:
	bd = m.G1
	if bd == 2 {
		goto y
	}
	p = B
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	c = T
	C = B
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	W = C
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	j = f
F:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(p == X) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		Z = j
		goto I
	}
	D = j
J:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
L:
	Z = D
I:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	aa = Z
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	F = e
P:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
R:
	by = m.G1
	if by == 0 {
		goto S
	}
d:
	ab = 1
	bI = m.G1
	if bI == ab {
		ac = A
		ad = ab
		goto b
	}
	goto l
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = a7
	n = a8
	f = a9
	i = ba
	o = bb
	T = bc
	goto x
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = I
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	goto d
y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = bj
	goto z
A:
	bl = m.G0
	U = 16
	V = bl - U
	m.G0 = V
	c = V
	C = base.B2i32(uint32(i-U) <= 4294967277)
	goto B
C:
	if C != 0 {
		aa = f
		goto N
	}
	W = base.B2i32(f == 409)
	goto D
E:
	if W != 0 {
		D = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	j = c + 4
	goto F
G:
	Y = 1
	m.StepsLeft = b - 1
	Fn8682(m, e, n, Y, j, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == Y {
		G = e
		H = j
		I = 0
		goto a
	}
	goto H
K:
	E = 1
	m.StepsLeft = b - 1
	Fn8682(m, e, n, 8, E, o)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == E {
		G = e
		H = D
		I = E
		goto a
	}
	goto L
M:
	m.G0 = c + 16
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	F = bv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3992(m, F, 16946546, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		G = F
		H = aa
		I = 2
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3569(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, h, s, t, c, i, u, d, v, w, x int32
	var y, z, A, B, C, j, D, E, e, F, k, G, H, f, I, J int32
	var K, L, N, O, l, P, Q, R int32
	g = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	i = g
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	d = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = g
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	e = c
i:
	F = m.G1
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = s
	i = t
	goto c
d:
	d = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	e = D
	goto i
j:
	if e < 0 {
		f = d
		goto a
	}
	k = e & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G <= k {
		f = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[32])))
	f = H
a:
	m.StepsLeft = b
	return f
}
func Fn3590(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, c, h, w, d, x, y, z int32
	var A, B, C, D, E, i, F, G, e, H, j, k, l, I, J, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	h = f
b:
	w = m.G1
	if w != 0 {
		goto c
	}
	d = 0
d:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto e
	}
	i = f
f:
	if base.B2i32(x == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	e = c
h:
	H = m.G1
	if H == 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	h = v
	goto b
c:
	d = h
	goto d
e:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	i = E
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	e = F
	goto h
i:
	j = 0
	if j < e {
		goto k
	}
	k = j
l:
	l = k & 16777215
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if l < I {
		goto m
	}
	n = d
n:
	m.StepsLeft = b
	return n
k:
	k = e
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l<<4)+uint32(_consts[32])))
	n = J
	goto n
}
func Fn3614(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, h, s, t, d, i, u, e, v, w, x int32
	var y, z, A, B, C, j, D, E, f, F, k, G, H, g, I, J int32
	var K, L, N, O, l, P, Q, R int32
	c = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	d = c
	i = c
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	e = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = c
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	f = d
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = t
	i = s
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
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
d:
	e = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn3613(m)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	f = D
	goto i
j:
	if f < 0 {
		g = e
		goto a
	}
	k = f & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G <= k {
		g = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[32])))
	g = H
a:
	m.StepsLeft = b
	return g
}
func Fn3618(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var e, D, h, E, F, d, G, i, j, H, I, f, J, k, K, l int32
	var n, L, N, O, P, Q, o, R, S, T, U, V int32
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
	e = g
f:
	D = m.G1
	if D != 0 {
		goto g
	}
	h = base.B2i32(c != 2)
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	d = c
j:
	G = m.G1
	i = 0
	if base.B2i32(G == i)|base.B2i32(e == i) != 0 {
		goto k
	}
l:
	I = m.G1
	if I == 0 {
		goto m
	}
	f = d
n:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
a:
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
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + o
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + o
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
	e = C
	goto f
g:
	h = g
	goto h
i:
	if h != 0 {
		f = c
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	d = F
	goto j
k:
	j = 0
	m.StepsLeft = b - 1
	Fn3992(m, d, 16850047, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		l = d
		n = j
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn3619(m, 18716516, f, 16851434)
	a = m.M
	b = m.StepsLeft
	k = 1
	K = m.G1
	if K == k {
		l = f
		n = k
		goto b
	}
	goto a
	goto a
}
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, G, H, I, J, K, l, L, N, O, e, f, u, P, Q, R int32
	var S, T, U, V, v, W, g, X, Y, Z, w, n, aa, ab, ac, ad int32
	var ae, h, af, ag, ah, ai, d, i, x, o, aj, ak, al, am, an, ao int32
	var ap, p, aq, ar, j, as, y, at, au, c, av, q, aw, ax, z, ay int32
	var az, A, aA, B, C, D, aB, aC, aD, aE, aF, aG, k, aH, aI, aJ int32
	var r, aK, E, F, aL, aM, aN, aO, aP, aQ, aR, s, aS, aT, aU int32
	t = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	e = l0
	f = l1
	u = t
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	v = t
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	g = 2
i:
	X = m.G1
	if X == 0 {
		goto j
	}
k:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(v == w) != 0 {
		goto l
	}
	E = g
m:
	F = E
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = L
	f = N
	u = O
	goto e
p:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	m.StepsLeft = b
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	v = V
	goto g
h:
	g = u
	goto i
j:
	switch e {
	case 0:
		F = g
		goto n
	case 1:
		goto q
	default:
	}
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b
	return Y
l:
	n = 0
	aa = m.G1
	if aa == 2 {
		goto r
	}
	d = e
	i = f
	x = n
	o = n
s:
	aj = m.G1
	if aj == 2 {
		goto t
	}
	p = n
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	j = x
w:
	as = m.G1
	y = 0
	if base.B2i32(as == y)|base.B2i32(p == y) != 0 {
		goto x
	}
	c = j
y:
	av = m.G1
	if av != 0 {
		goto z
	}
	q = base.B2i32(d <= 0)
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
a:
	aA = m.G1
	if aA == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		goto p
	}
	E = r
	goto m
r:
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
	o = ah
	goto s
c:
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
	r = 0
	goto b
t:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = ap
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[28]))
	j = ar
	goto w
x:
	m.StepsLeft = b - 1
	at = Fn3062(m, j, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = j
		C = o
		D = 0
		goto c
	}
	c = at
	goto y
z:
	q = o
	goto A
B:
	if q != 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn3066(m, c, 0, d, i, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ay = m.G1
	if ay == z {
		B = c
		C = q
		D = z
		goto c
	}
	goto E
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A&-4161537 | d<<15
	r = c
	goto b
G:
	r = c
	goto b
o:
	m.StepsLeft = b
	return F
}
func Fn3681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, af, H, ag, ah, r, h, ai, aj, ak, al, am, an int32
	var ao, s, ap, I, i, aq, ar, as, at, au, j, av, aw, ax, ay, t int32
	var u, v, w, az, aA, aB, aC, aD, aE, aF, aG, J, K, aH, aI, f int32
	var aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, aS, L, aT, l, aU, n int32
	var aV, aW, aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, x, o, y, p int32
	var z, N, a6, a7, a8, a9, ba, bb, bc, A, bd, be, c, B, q, C int32
	var g, bf, O, D, bg, P, Q, bh, bi, E, bj, R, F, G, bk, bl int32
	var S, bm, bn, T, U, V, W, bo, bp, bq, br, bs, bt, e, bu, bv int32
	var bw, X, bx, by, bz, Y, Z, bA, bB, bC, bD, bE, bF, aa, bG, bH int32
	var bI int32
	_ = bl
	ab = m.G1
	if ab == 2 {
		goto e
	}
	r = l0
	h = l1
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	s = 0
h:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(s == I) != 0 {
		goto i
	}
	l = h
j:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(s == 1) != 0 {
		goto k
	}
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = ag
	h = ah
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = Z
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = ao
	goto h
i:
	i = 0
	aq = m.G1
	if aq == 2 {
		goto n
	}
	t = h
	u = i
	v = i
	w = i
o:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto p
	}
	J = i
q:
	if base.B2i32(az == 0)|base.B2i32(J == 0) != 0 {
		goto r
	}
	f = w
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		Y = h
		Z = 0
		goto a
	}
	l = L
	goto j
n:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = av
	u = aw
	v = ax
	w = ay
	goto o
u:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	L = 0
	goto b
p:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = aG
	goto q
r:
	K = 0
	m.StepsLeft = b - 1
	aH = Fn4462(m, K, 20506, 16)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto u
	}
	f = aH
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = v
	*(*int32)(unsafe.Add(a, uint32(f+8))) = u
	*(*int32)(unsafe.Add(a, uint32(f+4))) = t
	L = f
	goto b
k:
	n = 0
	aV = m.G1
	if aV == 2 {
		goto v
	}
	x = r
	o = 3169
	y = n
	p = 2018
	z = l
	N = n
w:
	a6 = m.G1
	if a6 == 2 {
		goto x
	}
	A = n
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	q = x
	C = y
	g = N
A:
	bf = m.G1
	if q != 0 {
		goto B
	}
	O = 1
C:
	D = 0
	bg = m.G1
	if base.B2i32(bg == D)|base.B2i32(A == D) != 0 {
		goto D
	}
	P = D
E:
	if P != 0 {
		goto F
	}
	E = C
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	F = q
	G = o
I:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(A == 1) != 0 {
		goto J
	}
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bx = m.G1
	if bx == X {
		Y = l
		Z = X
		goto a
	}
	goto l
v:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = a0
	o = a1
	y = a2
	p = a3
	z = a4
	N = a5
	goto w
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = W
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	goto c
x:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	A = bc
	goto y
z:
	be = m.G0
	c = be - 32
	m.G0 = c
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	q = base.B2i32(p == B)
	C = B
	g = c
	goto A
B:
	O = bf
	goto C
D:
	P = O
	goto E
F:
	Q = 0
	m.StepsLeft = b - 1
	bh = Fn6412(m, p, z, Q, -1)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		T = q
		U = o
		V = C
		W = Q
		goto d
	}
	E = bh
	goto G
H:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = R
	F = g + 8
	G = R
	goto I
J:
	m.StepsLeft = b - 1
	bl = Fn8783(m, 4742, F, E, G)
	a = m.M
	b = m.StepsLeft
	S = 1
	bm = m.G1
	if bm == S {
		T = F
		U = G
		V = E
		W = S
		goto d
	}
	goto K
L:
	m.G0 = g + 32
	goto c
m:
	bz = *(*int32)(unsafe.Add(a, uint32(l+8)))
	m.StepsLeft = b
	return bz
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, h, ah, ai, aj, ak, n, o, p, q, al, am int32
	var an, ao, ap, aq, ar, r, as, F, c, at, au, av, aw, ax, e, ay int32
	var az, aA, aB, aC, s, t, G, H, I, aD, aE, aF, aG, aH, aI, aJ int32
	var u, aK, aL, J, v, w, aM, K, L, N, O, d, x, y, z, P int32
	var aN, Q, aO, A, R, i, B, C, f, D, aP, S, T, aQ, aR, j int32
	var aS, k, aT, U, aU, V, aV, W, X, aW, aX, aY, aZ, a0, a1, g int32
	var a2, a3, a4, Y, a5, E, a6, a7, Z, a8, a9, aa, ab, ba, bb, bc int32
	var bd, be, bf, l, bg, bh, bi int32
	_ = a7
	ac = m.G1
	if ac == 2 {
		goto e
	}
	n = l0
	o = l1
	p = l2
	q = l3
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	r = 0
h:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(r == F) != 0 {
		goto i
	}
	E = n
j:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(r == 1) != 0 {
		goto k
	}
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	n = ah
	o = ai
	p = aj
	q = ak
	goto f
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ab
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	r = ar
	goto h
i:
	c = 0
	at = m.G1
	if at == 2 {
		goto n
	}
	s = p
	t = q
	G = c
	H = c
	I = c
o:
	aD = m.G1
	if aD == 2 {
		goto p
	}
	u = c
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	O = c
	d = G
	x = H
	y = c
	z = I
	P = c
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	D = d
u:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(u == S) != 0 {
		goto v
	}
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	j = D
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	V = j
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		aa = n
		ab = 0
		goto b
	}
	E = Y
	goto j
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = ay
	t = az
	G = aA
	H = aC
	I = aB
	goto o
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	Y = 0
	goto c
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto q
r:
	aL = m.G0
	J = 16
	v = aL - J
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aM+J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	d = K
	x = w
	y = N
	z = v
	P = L
	goto s
t:
	if O != 0 {
		f = d
		goto a
	}
	if y == 1145307137 {
		f = d
		goto a
	}
	if P&2 == 0 {
		goto C
	}
	i = d
	B = y
D:
	if B == 858980353 {
		f = i
		goto a
	}
	if B == 1145307137 {
		f = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if C != 0 {
		j = C
		goto y
	}
	f = C
a:
	D = f
	goto u
C:
	Q = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	A = aO & -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R&2 == 0 {
		Q = A
		goto E
	}
	i = A
	B = R & 2147418113
	goto D
v:
	T = 0
	m.StepsLeft = b - 1
	Fn8613(m, 16845341, 2, T)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		W = D
		X = T
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = 0
	m.StepsLeft = b - 1
	aT = Fn8775(m, x, j, s, t, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	U = 1
	aU = m.G1
	if aU == U {
		W = j
		X = U
		goto d
	}
	V = aT
	goto A
B:
	m.G0 = z + 16
	Y = V
	goto c
k:
	m.StepsLeft = b - 1
	a7 = Fn3076(m, o, E)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		aa = E
		ab = Z
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return 2
}
func Fn3786(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, r, s, H, I, J int32
	var K, L, N, O, t, P, Q, R, d, j, S, u, k, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, v, w, ak, al, x, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, y, aw, p, ax, ay, az, aA, aB, aC, aD, q, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	r = h
	s = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = r
	j = s
g:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(t == u) != 0 {
		goto h
	}
	p = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	r = F
	s = G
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
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	t = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = R
	j = Q
	goto g
h:
	k = 0
	T = m.G1
	if T == 2 {
		goto l
	}
	f = d
	l = j
	n = k
	o = k
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	v = k
o:
	if base.B2i32(ac == 0)|base.B2i32(v == 0) != 0 {
		goto p
	}
	x = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	p = y
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	y = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto o
p:
	w = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, w)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == w {
		goto s
	}
	x = ak
	goto q
r:
	y = x
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b
	return p
}
func Fn3895(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ap, aq, ar, as, at, I, au, av, l, n, aw, ax, ay, az, aA int32
	var aB, aC, o, aD, J, y, aE, aF, aG, aH, aI, aJ, aK, K, aL, aM int32
	var aN, aO, aP, aQ, aR, L, aS, aT, z, N, aU, aV, A, O, aW, P int32
	var aX, Q, R, aY, aZ, a0, a1, a2, a3, a4, a5, S, a6, a7, a8, a9 int32
	var ba, bb, bc, T, bd, be, bf, bg, bh, bi, bj, U, bk, bl, bm, bn int32
	var bo, bp, bq, V, br, bs, p, bt, W, X, bu, bv, Y, bw, bx, by int32
	var bz, bA, bB, Z, bC, bD, bE, bF, bG, aa, ab, bH, B, bI, q, bJ int32
	var bK, bL, bM, bN, r, bO, bP, bQ, bR, c, d, ac, g, bS, bT, bU int32
	var bV, bW, bX, bY, h, bZ, e, b0, b1, ad, ae, af, i, f, b2, C int32
	var ag, b3, ah, b4, b5, b6, ai, b7, D, s, b8, b9, aj, ca, cb, j int32
	var k, cc, cd, ce, ak, al, cf, cg, E, ch, ci, cj, t, u, v, w int32
	var ck, cl, cm, cn, co, cp, x, cq, cr, cs, am, ct, an, cu, F, G int32
	var cv, cw, cx, cy, cz, cA, ao, cB, cC, cD int32
	H = 0
	ap = m.G1
	if ap == 2 {
		goto h
	}
	l = l0
	n = H
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	o = H
k:
	aD = m.G1
	J = 0
	if base.B2i32(aD == J)|base.B2i32(o == J) != 0 {
		goto l
	}
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	B = n
o:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 2) != 0 {
		goto p
	}
	an = l
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = au
	n = av
	goto i
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = F
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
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
	o = aC
	goto k
l:
	y = 0
	aE = m.G1
	if aE == 2 {
		goto s
	}
	K = y
t:
	aL = m.G1
	if aL == 2 {
		goto u
	}
	L = y
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	A = K
	O = y
x:
	aW = m.G1
	if O != 0 {
		goto y
	}
	P = 1
z:
	if P != 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
e:
	bb = m.G1
	if bb == 1 {
		F = n
		G = 0
		goto b
	}
	goto m
s:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = aK
	goto t
D:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + S
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = A
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + S
	goto e
u:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	L = aR
	goto v
w:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	aU = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	aV = Fn8587(m, aU)
	a = m.M
	b = m.StepsLeft
	A = z
	O = aV
	goto x
y:
	P = aW
	goto z
A:
	aX = m.G1
	Q = 0
	if base.B2i32(aX == Q)|base.B2i32(L == Q) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	goto B
E:
	R = 0
	m.StepsLeft = b - 1
	Fn8613(m, 16845341, 2, R)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto D
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = A + 16
	goto e
n:
	T = 0
	bd = m.G1
	if bd == 2 {
		goto H
	}
	U = T
I:
	bk = m.G1
	if bk == 2 {
		goto J
	}
	V = T
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	p = U
M:
	bt = m.G1
	W = 0
	if base.B2i32(bt == W)|base.B2i32(V == W) != 0 {
		goto N
	}
	Y = p
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = 1
	bH = m.G1
	if bH == ab {
		F = n
		G = ab
		goto b
	}
	B = aa
	goto o
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bj
	goto I
Q:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = X
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Z
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + Z
	aa = 0
	goto f
J:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto K
L:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	p = bs
	goto M
N:
	X = 0
	m.StepsLeft = b - 1
	bu = Fn6415(m, p, X)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto Q
	}
	Y = bu
	goto O
P:
	aa = Y
	goto f
p:
	q = 0
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	c = l
	d = B
	ac = q
	g = q
S:
	bS = m.G1
	if bS == 2 {
		goto T
	}
	h = q
U:
	bZ = m.G1
	if bZ != 0 {
		goto V
	}
	e = base.B2i32(c == 0)
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	af = q
	i = e
	f = g
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
aa:
	b3 = m.G1
	ah = 0
	if base.B2i32(b3 == ah)|base.B2i32(h == ah) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	s = i
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	j = s
	k = f
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto al
	}
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	ak = j
	al = k
ao:
	cf = m.G1
	if cf == 0 {
		goto ap
	}
	E = c
aq:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 3) != 0 {
		goto ar
	}
as:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ct = m.G1
	if ct == 1 {
		F = B
		G = 2
		goto b
	}
	an = am
	goto q
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = bO
	d = bP
	ac = bQ
	g = bR
	goto S
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = w
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	am = 0
	goto g
T:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto U
V:
	e = ac
	goto W
X:
	if e != 0 {
		j = e
		k = g
		goto d
	}
	if c&3 != 0 {
		j = e
		k = g
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 12 {
		j = e
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	af = ae
	i = ae
	f = ad
	goto Y
Z:
	C = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17965588 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ag != 0 {
		C = ag
		goto au
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4018(m, i, 17965588)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		t = c
		u = i
		v = f
		w = 0
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ai = c + 20
	if f&1 == 0 {
		goto av
	}
	D = ai
aw:
	if D == 0 {
		ak = i
		al = f
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	s = base.B2i32(d == 0)
	goto ag
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	D = b7
	goto aw
ah:
	if s != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4466(m, c, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ca = m.G1
	if ca == aj {
		t = c
		u = s
		v = f
		w = aj
		goto a
	}
	goto c
ak:
	am = c
	goto g
al:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16829979)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		t = c
		u = j
		v = k
		w = 2
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	E = cg
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3992(m, E, 16829967, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		t = E
		u = ak
		v = al
		w = 3
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return an
}
func Fn3898(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, D, j, E, F, c, k, G, H, I, J, K int32
	var L, N, f, O, P, g, Q, l, R, S, T, U, V, n, W, X int32
	var d, h, Y, Z, aa, ab, ac, ad, ae, af, o, p, ag, ah, q, ai int32
	var aj, ak, al, am, an, ao, r, ap, aq, ar, s, as, e, at, t, au int32
	var u, av, v, aw, w, x, ax, ay, az, aA, aB, aC, y, aD, aE, aF int32
	i = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	k = i
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	f = i
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	g = k
h:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto i
	}
	e = c
j:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	v = e
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = E
	k = F
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto f
g:
	P = *(*int32)(unsafe.Add(a, _consts[35]))
	g = P
	goto h
i:
	R = m.G1
	if R == 2 {
		goto n
	}
	d = c
	h = g
o:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto p
	}
	o = 0
q:
	if base.B2i32(Y == 0)|base.B2i32(o == 0) != 0 {
		goto r
	}
	q = d
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	e = s
	goto j
n:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = W
	h = X
	goto o
u:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	s = 0
	goto b
p:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
	goto q
r:
	p = 0
	m.StepsLeft = b - 1
	ag = Fn6439(m, d, h, p)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	q = ag
	goto s
t:
	s = q
	goto b
k:
	t = 0
	m.StepsLeft = b - 1
	au = Fn8624(m, e, 3425, t, t)
	a = m.M
	b = m.StepsLeft
	u = 1
	av = m.G1
	if av == u {
		w = e
		x = u
		goto a
	}
	v = au
	goto l
m:
	m.StepsLeft = b
	return v
}
func Fn3899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, g, h, J, K, L, N, O int32
	var P, Q, R, s, i, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var j, k, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, l int32
	var w, al, am, an, n, o, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, p, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	h = q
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
	f = h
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
	g = H
	h = I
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
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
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
	i = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	j = g
	k = 12
	e = 17965652
	t = i
	u = i
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	n = t
	o = u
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
	j = X
	k = Y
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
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
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = an
	o = l
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, n, j, k, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = o + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aD&1 == 0 {
		goto t
	}
	p = A
u:
	*(*int64)(unsafe.Add(a, uint32(p))) = 42949672970
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 2
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	p = aE
	goto u
}
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, g, V, W, X, Y, l, n, o, p, Z, aa int32
	var ab, ac, ad, ae, af, C, ag, q, r, ah, D, E, ai, aj, ak, al int32
	var am, d, an, ao, ap, aq, ar, as, s, h, t, i, u, F, at, au int32
	var av, aw, ax, ay, az, v, aA, aB, c, w, j, x, f, aC, G, y int32
	var aD, H, I, aE, aF, z, aG, J, A, B, aH, aI, K, aJ, aK, L int32
	var N, O, P, aL, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, k, a2, a3, a4 int32
	_ = aI
	Q = m.G1
	if Q == 2 {
		goto c
	}
	l = l0
	n = l1
	o = l2
	p = l3
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	C = 0
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	q = o
	r = p
h:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(C == D) != 0 {
		goto i
	}
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = V
	n = W
	o = X
	p = Y
	goto d
l:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	C = af
	goto f
g:
	q = o - 1
	r = p + 4
	goto h
i:
	E = 0
	ai = m.G1
	if ai == 2 {
		goto m
	}
	s = n
	h = 3169
	t = r
	i = 2183
	u = l
	F = E
n:
	at = m.G1
	if at == 2 {
		goto o
	}
	v = E
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	j = s
	x = t
	f = F
r:
	aC = m.G1
	if j != 0 {
		goto s
	}
	G = 1
t:
	y = 0
	aD = m.G1
	if base.B2i32(aD == y)|base.B2i32(v == y) != 0 {
		goto u
	}
	H = y
v:
	if H != 0 {
		goto w
	}
	z = x
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	A = j
	B = h
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(v == 1) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aU = m.G1
	if aU == 1 {
		goto l
	}
	goto j
m:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = an
	h = ao
	t = ap
	i = aq
	u = ar
	F = as
	goto n
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	goto a
o:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = az
	goto p
q:
	aB = m.G0
	c = aB - 32
	m.G0 = c
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	j = base.B2i32(i == w)
	x = w
	f = c
	goto r
s:
	G = aC
	goto t
u:
	H = G
	goto v
w:
	I = 0
	m.StepsLeft = b - 1
	aE = Fn6412(m, i, u, I, -1)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		L = j
		N = h
		O = x
		P = I
		goto b
	}
	z = aE
	goto x
y:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	A = f + 8
	B = J
	goto z
A:
	m.StepsLeft = b - 1
	aI = Fn8783(m, 4742, A, z, B)
	a = m.M
	b = m.StepsLeft
	K = 1
	aJ = m.G1
	if aJ == K {
		L = A
		N = B
		O = z
		P = K
		goto b
	}
	goto B
C:
	m.G0 = f + 32
	goto a
k:
	m.StepsLeft = b
	return 2
}
func Fn3950(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, l, v, w, c, f, x, y, z, A, B int32
	var C, D, d, E, n, F, G, e, H, o, I, J, g, K, L, h int32
	var i, j, N, O, P, Q, R, S, p, T, U, V int32
	k = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
	f = k
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	d = k
f:
	E = m.G1
	n = 0
	if base.B2i32(E == n)|base.B2i32(d == n) != 0 {
		goto g
	}
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	e = c + 4
j:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	g = c + 8
n:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = v
	f = w
	goto d
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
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
	d = D
	goto f
g:
	m.StepsLeft = b - 1
	Fn4519(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = c
		i = f
		j = 0
		goto a
	}
	goto h
i:
	e = f
	goto j
k:
	m.StepsLeft = b - 1
	Fn4519(m, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	I = m.G1
	if I == o {
		h = c
		i = e
		j = o
		goto a
	}
	goto l
m:
	g = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn4519(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = g
		i = e
		j = 2
		goto a
	}
	goto b
	goto b
}
func Fn4018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, h, s, t, d, i, u, v, w, x, y int32
	var z, A, j, B, C, c, D, E, F, e, f, G, k, H, I, J int32
	var K, L, N, O, P, l, Q, R, S int32
	g = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	d = l0
	i = g
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	j = g
d:
	B = m.G1
	if B == 0 {
		goto e
	}
	e = d
	f = i
f:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(j == k) != 0 {
		goto g
	}
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = s
	i = t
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
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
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
	j = A
	goto d
e:
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	e = F
	f = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn3992(m, e, 16962160, f)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4027(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, av, aw, ax, ay, az, R, aA, aB, p, G, aC, aD, aE, aF, aG int32
	var aH, aI, H, aJ, S, aK, aL, aM, aN, aO, T, aP, aQ, q, I, aR int32
	var aS, aT, aU, aV, aW, aX, aY, U, aZ, a0, V, a1, a2, a3, a4, a5 int32
	var a6, a7, W, a8, a9, ba, X, bb, d, bc, bd, be, J, Y, Z, K int32
	var bf, aa, bg, r, bh, bi, bj, bk, bl, s, bm, bn, bo, bp, c, g int32
	var ab, h, bq, br, bs, bt, bu, bv, bw, i, bx, f, by, bz, ac, ad int32
	var L, t, u, bA, v, N, O, bB, ae, bC, bD, af, bE, ag, bF, P int32
	var ah, bG, j, k, l, bH, ai, bI, bJ, aj, bK, e, bL, bM, bN, bO int32
	var ak, bP, al, am, w, n, bQ, o, x, y, z, bR, bS, bT, A, B int32
	var C, D, E, bU, bV, bW, bX, bY, bZ, F, b0, b1, b2, an, ao, b3 int32
	var ap, aq, b4, ar, as, at, b5, b6, b7, b8, b9, ca, au, cb, cc, cd int32
	Q = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	p = l0
	G = Q
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	H = Q
k:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(H == S) != 0 {
		goto l
	}
	d = p
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	K = G
o:
	bf = m.G1
	aa = 0
	if K&base.B2i32(bf == aa) == aa {
		goto p
	}
	aq = d
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = aA
	G = aB
	goto i
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = at
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	H = aI
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto s
	}
	q = p
	I = 3537
t:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto u
	}
	U = 0
v:
	if base.B2i32(aR == 0)|base.B2i32(U == 0) != 0 {
		goto w
	}
	V = q
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G1
	if bb == 1 {
		ar = p
		as = G
		at = 0
		goto e
	}
	d = X
	goto m
s:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	q = aP
	I = aQ
	goto t
z:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	X = 0
	goto f
u:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = aY
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn8484(m, q, I, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto z
	}
	V = aZ
	goto x
y:
	X = V
	goto f
n:
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&31 != 12 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = be & -2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 18089976 {
		Z = 1
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if Y != 0 {
		J = Y
		goto A
	}
b:
	Z = 0
B:
	K = base.B2i32(Z == 0)
	goto o
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(H == 1) != 0 {
		goto C
	}
	ap = d
D:
	aq = ap
	goto q
C:
	r = 0
	bh = m.G1
	if bh == 2 {
		goto E
	}
	c = d
	g = r
	ab = r
	h = r
F:
	bq = m.G1
	if bq == 2 {
		goto G
	}
	i = r
H:
	bx = m.G1
	if bx != 0 {
		goto I
	}
	f = base.B2i32(c == 0)
J:
	by = m.G1
	if by == 0 {
		goto K
	}
	L = g
	t = f
	u = h
L:
	bA = m.G1
	if bA == 0 {
		goto M
	}
	O = L
N:
	bB = m.G1
	ae = 0
	if base.B2i32(bB == ae)|base.B2i32(i == ae) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	af = O
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	j = af
	k = t
	l = u
T:
	bH = m.G1
	if j != 0 {
		goto U
	}
	ai = 1
V:
	if ai == 0 {
		w = c
		n = j
		goto c
	}
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto W
	}
	e = j
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
Z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 2) != 0 {
		goto aa
	}
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	al = c
	am = e
ad:
	w = al
	n = am
c:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
	o = w
	x = n
	y = k
	z = l
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = 1
	b3 = m.G1
	if b3 == ao {
		ar = d
		as = K
		at = ao
		goto e
	}
	ap = an
	goto D
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bm
	g = bp
	ab = bn
	h = bo
	goto F
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	an = 0
	goto g
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto H
I:
	f = ab
	goto J
K:
	if f != 0 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	if c&3 != 0 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&31 != 12 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	L = ad
	t = ad
	u = ac
	goto L
M:
	v = L
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18089976 {
		af = v
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if N != 0 {
		v = N
		goto ai
	}
	O = N
	goto N
O:
	m.StepsLeft = b - 1
	Fn4018(m, t, 18089976)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		A = c
		B = O
		C = t
		D = u
		E = 0
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ag = c + 20
	if u&1 == 0 {
		goto aj
	}
	P = ag
ak:
	ah = P + 4
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = bG
	k = P
	l = ah
	goto T
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	P = bF
	goto ak
U:
	ai = bH
	goto V
W:
	m.StepsLeft = b - 1
	bJ = Fn9053(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bK = m.G1
	if bK == aj {
		A = c
		B = j
		C = k
		D = l
		E = aj
		goto a
	}
	e = bJ
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if e == 0 {
		w = c
		n = e
		goto c
	}
	if e&3 != 0 {
		w = c
		n = e
		goto c
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		A = c
		B = e
		C = k
		D = l
		E = 2
		goto a
	}
	goto ab
ac:
	ak = k + 4
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ak
	am = bP
	goto ad
ae:
	an = n
	goto g
af:
	m.StepsLeft = b - 1
	Fn4019(m, o, 16890445)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		A = o
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return aq
}
func Fn4065(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, g, h, J, K, L, N, O int32
	var P, Q, R, s, i, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var j, k, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, l int32
	var w, al, am, an, n, o, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, p, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	h = q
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
	f = h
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
	g = H
	h = I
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
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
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
	i = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	j = g
	k = 12
	e = 17966320
	t = i
	u = i
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	n = t
	o = u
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
	j = X
	k = Y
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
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
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = an
	o = l
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, n, j, k, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = o + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aD&1 == 0 {
		goto t
	}
	p = A
u:
	*(*int64)(unsafe.Add(a, uint32(p))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 2
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	p = aE
	goto u
}
func Fn4111(m *base.Module, l0 int32) {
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
	ae = *(*int32)(unsafe.Add(a, _consts[37]))
	if ae == d {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = af
	e = ag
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
	aA = Fn4449(m)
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
	Fn4450(m, k, 16784132, c)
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
	Fn4451(m)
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
	Fn9848(m, d-24)
	a = m.M
	b = m.StepsLeft
H:
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	goto H
}
func Fn4117(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, f, t, u, v, c, d, j, w, x, y int32
	var z, A, B, C, k, D, E, e, g, F, l, n, G, H, I, J int32
	var K, L, N, O, h, P, Q, R int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	c = l0
	d = l1
	j = i
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = i
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = t
	d = u
	j = v
	goto b
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 12
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	E = m.G0
	e = E - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	g = e
	goto f
g:
	n = 0
	m.StepsLeft = b - 1
	Fn4118(m, c, d, 2, n)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto k
	}
	goto h
i:
	m.G0 = g + 16
	goto j
}
func Fn4201(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, g, h, J, K, L, N, O int32
	var P, Q, R, s, i, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var j, k, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, l int32
	var w, al, am, an, n, o, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, p, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	h = q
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
	f = h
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
	g = H
	h = I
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
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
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
	i = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	j = g
	k = 20
	e = 17966800
	t = i
	u = i
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	n = t
	o = u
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
	j = X
	k = Y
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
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
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = an
	o = l
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, n, j, k, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = o + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aD&1 == 0 {
		goto t
	}
	p = A
u:
	*(*int64)(unsafe.Add(a, uint32(p))) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	p = aE
	goto u
}
func Fn4215(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ac, ad, ae, af, ag, E, ah, ai, q, F, aj, ak, al, am, an int32
	var ao, ap, r, aq, ar, G, s, H, as, at, t, I, au, J, u, av int32
	var K, c, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, L, N, O int32
	var v, h, aG, aH, aI, aJ, aK, aL, aM, i, aN, aO, P, aP, aQ, e int32
	var j, k, aR, Q, aS, R, aT, aU, w, aV, l, aW, S, n, aX, aY int32
	var T, aZ, f, a0, U, V, x, y, a1, a2, a3, W, a4, X, a5, z int32
	var A, B, C, a6, a7, a8, a9, ba, bb, g, bc, bd, be, Y, bf, o int32
	var bg, D, bh, bi, bj, Z, aa, bk, bl, bm, bn, bo, bp, ab, bq, br int32
	var bs int32
	_ = bh
	p = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	q = l0
	F = p
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = p
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	t = F
	I = p
i:
	au = m.G1
	if I != 0 {
		goto j
	}
	J = 1
k:
	u = 0
	av = m.G1
	if base.B2i32(av == u)|base.B2i32(r == u) != 0 {
		goto l
	}
	K = u
m:
	if K != 0 {
		goto n
	}
	o = t
o:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = ah
	F = ai
	goto e
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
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
	r = ap
	goto g
h:
	ar = m.G0
	G = 16
	s = ar - G
	m.G0 = s
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	as = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	at = Fn8587(m, as)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + G
	t = 2
	I = base.B2i32(at != 0)
	goto i
j:
	J = au
	goto k
l:
	K = J
	goto m
n:
	c = 0
	aw = m.G1
	if aw == 2 {
		goto s
	}
	L = c
	N = c
	O = c
	v = c
	h = c
t:
	aG = m.G1
	if aG == 2 {
		goto u
	}
	i = c
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	e = L
	j = N
	k = O
x:
	aR = m.G1
	if j != 0 {
		goto y
	}
	Q = 1
z:
	if Q != 0 {
		goto A
	}
	l = e
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	n = j
D:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	f = l
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	x = n
	y = h
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	W = v
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
L:
	X = f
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
		Z = t
		aa = 0
		goto b
	}
	o = Y
	goto o
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = aB
	N = aC
	O = aD
	v = aF
	h = aE
	goto t
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	Y = 0
	goto c
u:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	i = aM
	goto v
w:
	aO = m.G0
	P = aO - 16
	m.G0 = P
	aP = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	aQ = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	e = aP
	j = base.B2i32(aQ == 0)
	k = P
	goto x
y:
	Q = aR
	goto z
A:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(i == R) != 0 {
		goto O
	}
	w = e
P:
	aV = m.G1
	if aV == 0 {
		X = w
		goto M
	}
	l = w
	goto B
O:
	m.StepsLeft = b - 1
	aT = Fn4462(m, e, 8199, 24)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = e
		A = j
		B = h
		C = 0
		goto a
	}
	w = aT
	goto P
C:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	n = S
	goto D
E:
	m.StepsLeft = b - 1
	aY = Fn4461(m, n, l, 7, 24)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		z = l
		A = n
		B = h
		C = T
		goto a
	}
	f = aY
	goto F
G:
	U = f + 20
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = f + 12
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	x = U
	y = V
	goto H
I:
	m.StepsLeft = b - 1
	a2 = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		z = f
		A = x
		B = y
		C = 2
		goto a
	}
	W = a2
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	goto L
N:
	m.G0 = k + 16
	Y = X
	goto c
p:
	D = 1
	m.StepsLeft = b - 1
	bh = Fn4234(m, q, 2363, o, D)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == D {
		Z = o
		aa = D
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return o
}
func Fn4252(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, G, H, I, J, i, K, L, N, c, t, u, O, P, Q int32
	var R, S, T, U, v, V, W, X, Y, f, j, k, Z, w, x, aa int32
	var ab, ac, ad, ae, l, af, ag, ah, d, e, n, ai, aj, ak, al, am int32
	var an, ao, o, ap, aq, y, ar, as, z, at, au, p, av, g, aw, ax int32
	var A, ay, B, az, C, D, aA, aB, aC, aD, aE, aF, q, aG, aH, aI int32
	var r, aJ, E, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, aT int32
	h = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	t = h
	u = h
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	v = h
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	f = c
	j = t
	k = u
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(v == w) != 0 {
		goto i
	}
	E = f
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = K
	t = N
	u = L
	goto d
l:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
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
	v = U
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = Y
	j = X
	k = W
	goto h
i:
	x = 0
	aa = m.G1
	if aa == 2 {
		goto m
	}
	d = k
	e = j
	n = f
n:
	ai = m.G1
	if ai == 2 {
		goto o
	}
	o = x
p:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto q
	}
	y = base.B2i32(d == -2)
r:
	if ap|y == 0 {
		goto s
	}
t:
	as = m.G1
	z = 0
	if base.B2i32(as == z)|base.B2i32(o == z) != 0 {
		goto u
	}
	p = d
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	g = p
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	B = g
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = m.G1
	if aJ == 1 {
		goto l
	}
	E = r
	goto j
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = af
	e = ag
	n = ah
	goto n
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	r = 0
	goto a
o:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto p
q:
	y = x
	goto r
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar != 47 {
		g = d
		goto x
	}
	goto t
u:
	m.StepsLeft = b - 1
	at = Fn9742(m, e, n)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = d
		D = 0
		goto b
	}
	p = at
	goto v
w:
	r = p
	goto a
y:
	m.StepsLeft = b - 1
	ax = Fn9719(m, g, e)
	a = m.M
	b = m.StepsLeft
	A = 1
	ay = m.G1
	if ay == A {
		C = g
		D = A
		goto b
	}
	B = ax
	goto z
A:
	r = B
	goto a
k:
	m.StepsLeft = b
	return E
}
func Fn4261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, n, G, d, g, H, o, I, J, h, K int32
	var L, p, N, O, P, Q, R, S, i, T, U, V int32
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
	d = j
	g = k
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	h = d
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
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = v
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
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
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
	n = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = n
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G
	g = n
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn9684(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	h = I
	goto h
i:
	if h != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	p = L
l:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	m.StepsLeft = b
	return h
k:
	p = g
	goto l
}
func Fn4263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, d, e, g, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, f, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	e = l1
	g = l2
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
	h = e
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	e = v
	g = w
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn4240(m, d, g, i, h)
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
	return o ^ 1
}
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, e, s, t, u, f, c, j, v, w, x, y int32
	var z, A, B, k, C, D, g, h, d, E, l, F, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	_ = F
	n = m.G1
	if n == 2 {
		goto a
	}
	f = l0
	c = l1
	j = l2
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	k = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	h = f
	d = j
f:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(k == l) != 0 {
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
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = s
	c = t
	j = u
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
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto d
e:
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	h = g + 12
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn4147(m, 2378, c, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ai = Fn7566(m, c, r, l)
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
	al = Fn3076(m, k, s)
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
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 16384 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4293(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, f, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, G, H, d, g, h, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = e
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = c
	g = j
	h = k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	j = w
	k = v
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
	l = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = H
	g = G
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9736(m, h, g, d)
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
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 32768 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, k, l, n, J int32
	var K, L, N, O, P, o, Q, R, S int32
	var T int64
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	T = *(*int64)(unsafe.Add(a, uint32(c)+48))
	m.G0 = c + 144
	if T == 0 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, e, w, x, y, i, d, j, z, A, B int32
	var C, D, E, F, k, G, H, l, c, f, I, n, J, K, o, L int32
	var N, p, q, O, P, Q, R, S, T, g, U, V, W int32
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
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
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
	H = m.G0
	l = H - 144
	m.G0 = l
	c = l
	f = 0
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn4288(m, d, c)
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
	if N != 0 {
		goto m
	}
	p = 6
n:
	q = p
	goto l
m:
	p = 0
	goto n
}
func Fn4335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 4096 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 49152 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 24576 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 8192 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, f, d, v, w, x, y, z, A int32
	var B, g, C, D, h, c, E, i, F, G, j, H, I, k, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	g = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	c = f
f:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = t
	d = u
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
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
e:
	D = m.G0
	h = D - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	j = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	k = 0
	if k <= j {
		goto k
	}
	l = k
l:
	m.StepsLeft = b
	return l
k:
	l = I << 20 >> 31 & 6
	goto l
}
func Fn4341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, f, d, v, w, x, y, z, A int32
	var B, g, C, D, h, c, E, i, F, G, j, H, I, k, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	g = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	c = f
f:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = t
	d = u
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
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
e:
	D = m.G0
	h = D - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	j = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	k = 0
	if k <= j {
		goto k
	}
	l = k
l:
	m.StepsLeft = b
	return l
k:
	l = I << 21 >> 31 & 6
	goto l
}
func Fn4342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, f, d, v, w, x, y, z, A int32
	var B, g, C, D, h, c, E, i, F, G, j, H, I, k, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	g = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	c = f
f:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = t
	d = u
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
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
e:
	D = m.G0
	h = D - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn4288(m, d, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	j = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	k = 0
	if k <= j {
		goto k
	}
	l = k
l:
	m.StepsLeft = b
	return l
k:
	l = I << 22 >> 31 & 6
	goto l
}
func Fn4499(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, F, G, H, I, J, K, b, L, N, O, P, Q, R, S int32
	var p, T, q, U, r, V, s, h, W, X, Y, Z, aa, i, ab, ac int32
	var ad, e, t, u, ae, af, ag, ah, ai, aj, ak, v, al, w, am, f int32
	var g, an, x, j, ao, ap, d, aq, k, y, ar, z, A, as, at, au int32
	var av, aw, ax, l, ay, az, aA, B, aB, n, aC, C, aD, aE, aF, aG int32
	var aH, aI, D, aJ, aK, aL, aM, aN int32
	o = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	b = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = o
e:
	T = m.G1
	if T != 0 {
		goto f
	}
	q = base.B2i32(b == 0)
g:
	U = m.G1
	if U == 0 {
		goto h
	}
i:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto j
	}
	n = b
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	C = n
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	b = K
	goto c
o:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + D
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + D
	m.StepsLeft = c
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto e
f:
	q = o
	goto g
h:
	if q|b&3 == 0 {
		C = b
		goto m
	}
	if !(0 <= b+1073741824) {
		goto i
	}
	r = 1
	m.StepsLeft = c
	return b<<(uint(r)%32) | r
j:
	h = 0
	W = m.G1
	if W == 2 {
		goto p
	}
	e = b
	t = h
	u = h
q:
	ae = m.G1
	if ae == 2 {
		goto r
	}
	v = h
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	f = t
	g = u
u:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(v == x) != 0 {
		goto v
	}
	d = f
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto o
	}
	n = B
	goto k
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = ab
	t = ac
	u = ad
	goto q
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	B = 0
	goto a
r:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto s
t:
	w = e >> 31
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	f = am
	g = w ^ e - w
	goto u
v:
	j = 1
	m.StepsLeft = c - 1
	ao = Fn3251(m, f, j, j)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == j {
		goto y
	}
	d = ao
	goto w
x:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k&16384 != 0 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	z = k
	A = 1
A:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = A
	if e < 0 {
		goto B
	}
C:
	B = d
	goto a
z:
	y = k&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	z = y
	A = g
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = z & -8193
	goto C
l:
	m.StepsLeft = c
	return n
n:
	m.StepsLeft = c
	return C | 1
}
func Fn4529(m *base.Module, l0 int32) {
	a := m.M
	var e, p, f, i, g, j, q, c, r, d, s, t, k, u, v, w int32
	var x, l, y, n, z, h, b, A, B, C, D, E, o int32
	e = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i == e {
		goto d
	}
	c = i
e:
	if c != 0 {
		goto f
	}
g:
	d = c
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if s == 1 {
		goto h
	}
i:
	if d == 0 {
		goto j
	}
	l = d + 328
k:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
l:
	h = n
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if C == h {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if D&128 == 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E&31 != 30 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = f + 16
	return
n:
	z = *(*int32)(unsafe.Add(a, uint32(c+328)))
	h = z
	goto m
d:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if j == 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = q
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r == 0 {
		goto n
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	k = t + 616
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u != 0 {
		l = k
		goto k
	}
	goto i
j:
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v+32)))
	x = *(*int32)(unsafe.Add(a, uint32(w+328)))
	n = x
	goto l
}
func Fn4547(m *base.Module, l0 int32) {
	a := m.M
	var p, d, q, r, b, s, f, c, g, h, i, j, t, u, k, e int32
	var v, l, n, o int32
	var w int64
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	} else {
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	w = *(*int64)(unsafe.Add(a, uint32(b+8)))
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f = base.I32_wrap_i64(int64(uint64(w*base.I64_extend_i32_u(l0-s)) >> 48))
	c = int32(1) << (uint(f) % 32)
	g = b + int32(uint32(f)>>5)<<2
	h = g + 1340
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if c&i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(c) | int64(i))
		j = b + 28
		t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		u = t | 16
		*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
		k = *(*int32)(unsafe.Add(a, uint32(b+36)))
		e = k + 512
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
		l = g + 1596
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if n&c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = n & int32(int64(c)^int64(int32(-1)))
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if o == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k+512))) = o - 1
			}
		}
	}
	m.G0 = d + 16
	return
}
func Fn4598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, d, u, v, w, x, g, c, k, l, y int32
	var z, A, B, C, D, E, n, F, G, H, I, h, i, j, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	f = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	g = l0
	c = l1
	k = f
	l = f
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	n = f
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	h = c
	i = k
	j = l
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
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
	g = u
	c = v
	k = x
	l = w
	goto c
i:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	n = E
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = I
	i = H
	j = G
	goto g
h:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, j, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4820(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn4733(m, f, 2746, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn4733(m, f, 2762, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn4847(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn4733(m, f, 2764, h)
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
func Fn4855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, h, u, v, i, c, w, x, y, z, A, B int32
	var C, j, D, d, E, k, e, f, g, F, l, G, H, n, I, J int32
	var K, L, N, O, P, o, Q, R, S int32
	p = m.G1
	if p == 2 {
		goto b
	}
	i = l0
	c = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	j = 0
e:
	D = m.G1
	if D != 0 {
		goto f
	}
	d = base.B2i32(c == 0)
g:
	E = m.G1
	if E == 0 {
		goto h
	}
	g = d
i:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(j == l) != 0 {
		goto j
	}
k:
	H = m.G1
	if H == 0 {
		goto l
	}
	n = g
m:
	I = m.G1
	if I == 0 {
		goto n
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
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = u
	c = v
	goto c
o:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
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
	j = C
	goto e
f:
	d = i
	goto g
h:
	if d != 0 {
		f = d
		goto a
	}
	k = c & 3
	if k != 0 {
		f = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&31 == 8 {
		n = e
		goto m
	}
	f = e
a:
	g = f
	goto i
j:
	m.StepsLeft = b - 1
	Fn3995(m, c, 8)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto o
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return n << 18 >> 31 & 6
}
func Fn4891(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, d, e, D, E, F, G, H int32
	var I, J, f, K, k, L, N, c, O, P, l, g, n, Q, R, h int32
	var S, o, T, U, p, V, q, r, W, s, t, u, X, Y, Z, aa int32
	var ab, ac, v, ad, ae, af int32
	i = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	d = l0
	e = i
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	f = i
e:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(f == k) != 0 {
		goto f
	}
	c = d
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	h = e
i:
	S = m.G1
	o = 0
	if h&base.B2i32(S == o) == o {
		goto j
	}
	r = c
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = B
	e = C
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 8
	m.StepsLeft = b
	return 0
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn4806(m)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		s = d
		t = e
		u = 0
		goto a
	}
	c = L
	goto g
h:
	P = m.G0
	l = 16
	g = P - l
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	Q = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b - 1
	R = Fn8587(m, Q)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + l
	h = base.B2i32(base.B2i32(R != 0) == 0)
	goto i
j:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
	q = c
n:
	r = q
	goto k
m:
	m.StepsLeft = b - 1
	U = Fn4897(m, c)
	a = m.M
	b = m.StepsLeft
	p = 1
	V = m.G1
	if V == p {
		s = c
		t = h
		u = p
		goto a
	}
	q = U
	goto n
l:
	m.StepsLeft = b
	return r
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, c, t, u, v, w, g, d, e, j, x int32
	var y, z, A, B, C, D, k, E, F, h, G, l, H, I, n, J int32
	var K, L, N, O, P, Q, f, R, S, T int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	d = l1
	e = l2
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
	h = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = t
	d = u
	e = v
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
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn3122(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto h
i:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(e+4))) = g
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, L, N, O, P, Q, i, R, S, T, j, k, v, U, V, W int32
	var X, Y, Z, aa, w, ab, ac, d, l, n, ad, x, y, o, ae, af int32
	var ag, ah, ai, e, aj, ak, al, am, an, b, p, f, z, A, ao, ap int32
	var aq, ar, as, at, au, q, av, B, C, D, aw, E, r, h, ax, F int32
	var ay, az, s, aA, G, aB, aC, H, I, J, K, aD, aE, aF, aG, aH int32
	var aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV int32
	var aW int32
	u = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	j = l0
	k = l2
	v = u
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	w = u
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	l = j
	n = v
h:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(w == x) != 0 {
		goto i
	}
j:
	aN = m.G1
	if aN == 0 {
		goto k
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
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = R
	k = S
	v = T
	goto d
l:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	m.StepsLeft = c
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aa
	goto f
g:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = d + 8
	n = d
	goto h
i:
	y = 2
	o = 0
	ae = m.G1
	if ae == y {
		goto m
	}
	b = k
	p = l
	f = y
	z = o
	A = o
n:
	ao = m.G1
	if ao == 2 {
		goto o
	}
	q = o
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	r = z
	h = A
r:
	ax = m.G1
	F = 0
	if base.B2i32(ax == F)|base.B2i32(q == F) != 0 {
		goto s
	}
	s = r
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aM = m.G1
	if aM == 1 {
		goto l
	}
	goto j
m:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = aj
	p = ak
	f = al
	z = an
	A = am
	goto n
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = K
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	goto a
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = 0
	D = base.B2i32(B&8192 == C)
	if D == C {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = aw
y:
	r = D
	h = E
	goto r
x:
	E = int32(uint32(B)>>15) & 127
	goto y
s:
	m.StepsLeft = c - 1
	ay = Fn3077(m, b, f)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		J = r
		K = 0
		goto b
	}
	s = ay
	goto t
u:
	m.StepsLeft = c - 1
	Fn3066(m, b, h, f, p, s)
	a = m.M
	c = m.StepsLeft
	G = 1
	aB = m.G1
	if aB == G {
		J = s
		K = G
		goto b
	}
	goto v
w:
	H = f + h
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I&-4161537 | H<<15
	goto a
k:
	m.G0 = n + 16
	m.StepsLeft = c
	return 0
}
func Fn4921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, e, r, s, t, h, f, c, u, v, w, x int32
	var y, z, A, i, B, C, d, D, j, E, F, k, G, H, I, J int32
	var K, L, N, g, O, P, Q int32
	l = m.G1
	if l == 2 {
		goto a
	}
	h = l0
	f = l1
	c = l2
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	i = 0
d:
	B = m.G1
	if B == 0 {
		goto e
	}
	d = h
f:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(i == j) != 0 {
		goto g
	}
	k = d
h:
	G = m.G1
	if G == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 12
	q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = r
	f = s
	c = t
	goto b
j:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 12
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
	i = A
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = C
	goto f
g:
	m.StepsLeft = b - 1
	E = Fn3122(m, f, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto j
	}
	k = E
	goto h
i:
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 6
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, f, c, i, w, x, y int32
	var z, A, B, C, j, D, d, E, F, k, G, H, I, l, n, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	c = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D != 0 {
		goto e
	}
	d = 6
f:
	E = m.G1
	if E == 0 {
		goto g
	}
h:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(j == k) != 0 {
		goto i
	}
j:
	H = m.G1
	if H == 0 {
		goto k
	}
	l = d
l:
	n = l
m:
	J = m.G1
	if J == 0 {
		goto n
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
	c = u
	i = v
	goto b
o:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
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
	j = C
	goto d
e:
	d = i
	goto f
g:
	if l2 != 0 {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	goto h
i:
	m.StepsLeft = b - 1
	Fn4733(m, f, 2778, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto o
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I
	goto l
n:
	m.StepsLeft = b
	return n
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ab, ac, ad, ae, af, k, ag, ah, ai, aj, s, t, u, v, ak int32
	var al, am, an, ao, ap, aq, ar, B, h, as, at, au, av, aw, d, ax int32
	var ay, az, aA, aB, aC, e, l, n, C, D, E, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, o, F, G, aM, aN, aO, p, i, x, aP, H int32
	var I, aQ, aR, c, aS, aT, J, f, y, q, z, aU, K, L, N, O int32
	var aV, P, Q, R, S, T, aW, U, aX, aY, V, W, X, Y, Z, aZ int32
	var a0, a1, a2, a3, a4, g, a5, a6, a7, aa, a8, j, a9, ba, bb, bc int32
	var bd, be, bf, r, bg, bh, bi int32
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
	j = v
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
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	h = 0
	as = m.G1
	if as == 2 {
		goto l
	}
	e = h
	l = 20506
	n = 16
	C = h
	D = h
	E = h
m:
	aD = m.G1
	if aD == 2 {
		goto n
	}
	w = h
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	p = C
	i = D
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
		y = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		y = f
		goto a
	}
	if f&127002 == 53274 {
		y = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	L = f
	N = J
	O = i
u:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	j = aa
	goto i
l:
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
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	G = 12
	aM = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+G)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	p = o
	i = aO
	x = o + G
	goto q
r:
	I = 1
	m.StepsLeft = b - 1
	aQ = Fn4459(m, i, e, l, I, n, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == I {
		V = e
		W = l
		X = n
		Y = i
		Z = 0
		goto c
	}
	c = aQ
	goto s
t:
	P = e
	Q = l
	R = i
	S = e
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
	Fn4460(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(j+12))) = u
	*(*int32)(unsafe.Add(a, uint32(j+8))) = t
	*(*int32)(unsafe.Add(a, uint32(j+4))) = s
	m.StepsLeft = b
	return j
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, v, e, f, g, h, i int32
	var w, x, y, z, A, B, C, D, j, E, F, k, G, H, I, J int32
	var K, L, N, d, O, P, Q int32
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = l2
	g = l3
	h = l4
	i = l5
b:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(w == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = e
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 20
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = r
	f = v
	g = s
	h = t
	i = u
	goto b
h:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 20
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
	j = D
	goto d
e:
	m.StepsLeft = b - 1
	E = Fn4968(m, f, g, h, i)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto h
	}
	k = E
	goto f
g:
	m.StepsLeft = b
	return k
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, v, e, f, g, h, i int32
	var w, x, y, z, A, B, C, D, j, E, F, k, G, H, I, J int32
	var K, L, N, d, O, P, Q int32
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = l2
	g = l3
	h = l4
	i = l5
b:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(w == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = e
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 20
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = r
	f = v
	g = s
	h = t
	i = u
	goto b
h:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 20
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
	j = D
	goto d
e:
	m.StepsLeft = b - 1
	E = Fn4970(m, f, g, h, i)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto h
	}
	k = E
	goto f
g:
	m.StepsLeft = b
	return k
}
func Fn4995(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, o, p, q, r, s, g, t, u, v, w, x, y, z int32
	var h, A, B, c, C, i, D, j, E, F, e, G, d, H, I, J int32
	var K, L, N, O, k, P, Q, R, S, T int32
	f = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	g = f
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	h = f
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	c = g
f:
	C = m.G1
	if c != 0 {
		goto g
	}
	i = 1
h:
	if i != 0 {
		goto i
	}
	d = c
j:
	H = m.G1
	if H == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = s
	goto b
l:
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
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + k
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
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	c = B
	goto f
g:
	i = C
	goto h
i:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(h == j) != 0 {
		goto m
	}
	e = c
n:
	G = m.G1
	if G == 0 {
		goto o
	}
p:
	d = e
	goto j
m:
	m.StepsLeft = b - 1
	E = Fn7938(m, 16915720, 25)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	e = E
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[41])) = e
	goto p
k:
	if d&1 == 0 {
		m.StepsLeft = b - 1
		I = Fn7944(m, d)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return I
	}
	m.StepsLeft = b
	return d<<8 | 14
}
func Fn5012(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, c, h, x, y, z, A, B int32
	var C, D, i, E, F, d, G, H, e, I, j, k, J, K, l, L int32
	var n, o, N, O, P, Q, R, S, p, T, U, V int32
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	h = f
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	i = f
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	e = c
h:
	I = m.G1
	j = 0
	if base.B2i32(I == j)|base.B2i32(i == j) != 0 {
		goto i
	}
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	l = e
l:
	L = m.G1
	if L == 0 {
		goto m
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
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = v
	h = w
	goto b
n:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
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
	i = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = F
	goto f
g:
	if d != 0 {
		l = c
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	e = H
	goto h
i:
	k = 0
	m.StepsLeft = b - 1
	Fn3992(m, e, 16848342, k)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if n != 0 {
		goto o
	}
	o = l
p:
	m.StepsLeft = b
	return o
o:
	o = n
	goto p
}
func Fn5153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, x, y, z, A, i, B, C, c, e, D, E, F, G, H int32
	var I, J, f, K, j, L, N, d, O, P, k, Q, l, R, S, T int32
	var U, V, W, X, n, Y, Z, aa, ab, ac, ad, ae, o, af, ag, g int32
	var ah, p, q, ai, aj, ak, al, am, an, ao, r, ap, aq, ar, as, at int32
	var s, au, av, aw, t, u, ax, ay, az, aA, aB, aC, v, aD, aE, aF int32
	h = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	c = l0
	e = h
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	f = h
e:
	K = m.G1
	j = 0
	if base.B2i32(K == j)|base.B2i32(f == j) != 0 {
		goto f
	}
	d = c
g:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto h
	}
	k = base.B2i32(d != 2)
i:
	if base.B2i32(O == 0)&k == 0 {
		goto j
	}
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = B
	e = C
	goto c
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	m.StepsLeft = b
	return 0
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn5152(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		t = c
		u = 0
		goto a
	}
	d = L
	goto g
h:
	k = e
	goto i
j:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	goto k
m:
	l = 0
	R = m.G1
	if R == 2 {
		goto p
	}
	n = l
q:
	Y = m.G1
	if Y == 2 {
		goto r
	}
	o = l
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	g = n
u:
	ah = m.G1
	p = 0
	if base.B2i32(ah == p)|base.B2i32(o == p) != 0 {
		goto v
	}
w:
	aj = m.G1
	if aj == 0 {
		goto x
	}
y:
	s = 1
	au = m.G1
	if au == s {
		t = d
		u = s
		goto a
	}
	goto n
p:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto q
z:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + r
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + r
	goto y
r:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = ae
	goto s
t:
	ag = *(*int32)(unsafe.Add(a, _consts[42]))
	g = ag
	goto u
v:
	q = 0
	m.StepsLeft = b - 1
	Fn3992(m, g, 16902398, q)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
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
l:
	m.StepsLeft = b
	return d
}
func Fn5154(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, T, U, V, W, X, w, Y, Z, i, n, aa, ab, ac, ad, ae int32
	var af, ag, o, ah, x, y, ai, aj, ak, al, am, an, ao, c, ap, aq int32
	var ar, as, at, au, av, d, aw, p, ax, ay, z, A, B, q, az, C int32
	var aA, aB, h, aC, j, aD, aE, D, aF, r, aG, e, aH, aI, aJ, E int32
	var aK, aL, k, aM, aN, aO, s, aP, aQ, aR, aS, t, aT, aU, aV, f int32
	var g, aW, aX, aY, aZ, a0, F, a1, a2, a3, a4, a5, G, a6, l, a7 int32
	var a8, H, a9, I, ba, bb, bc, bd, be, bf, bg, J, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, bp, u, bq, L, N, br, bs, bt, bu, bv, bw int32
	var bx, O, by, bz, bA, bB, bC, P, bD, bE, bF, Q, R, bG, bH, bI int32
	var bJ, bK, bL, S, bM, bN, bO int32
	v = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	i = l0
	n = v
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	o = v
h:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(o == x) != 0 {
		goto i
	}
	l = i
j:
	a7 = m.G1
	a8 = m.G1
	if a8 != 0 {
		goto k
	}
	H = base.B2i32(l != 2)
l:
	if base.B2i32(a7 == 0)&H == 0 {
		goto m
	}
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = Y
	n = Z
	goto f
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto h
i:
	y = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	c = i
q:
	ap = m.G1
	if ap == 2 {
		goto r
	}
	d = y
s:
	aw = m.G1
	if aw != 0 {
		goto t
	}
	p = base.B2i32(c == 0)
u:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto v
	}
	if p != 0 {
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
	A = base.B2i32(z&16415 != 16389)
w:
	if A != 0 {
		goto x
	}
	B = 1
y:
	q = 0
	az = m.G1
	if base.B2i32(az == q)|base.B2i32(d == q) != 0 {
		goto z
	}
	C = q
A:
	if C != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
	}
	j = c
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	r = j
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
	e = r
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	E = e
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
	k = E
N:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
P:
	aO = m.G1
	if aO == 0 {
		goto Q
	}
	s = k
R:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
T:
	aR = m.G1
	if aR == 0 {
		goto U
	}
	t = s
V:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
X:
	aV = m.G1
	if aV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		Q = i
		R = 0
		goto c
	}
	l = G
	goto j
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	c = ao
	goto q
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = g
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + F
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + F
	G = 0
	goto d
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	d = av
	goto s
t:
	p = y
	goto u
v:
	A = p
	goto w
x:
	B = ax
	goto y
z:
	C = B
	goto A
B:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = c
		g = 0
		goto a
	}
	goto C
D:
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		E = h
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aC < 0 {
		s = h
		goto R
	}
	j = h
	goto E
F:
	m.StepsLeft = b - 1
	aE = Fn5048(m, j)
	a = m.M
	b = m.StepsLeft
	D = 1
	aF = m.G1
	if aF == D {
		f = j
		g = D
		goto a
	}
	r = aE
	goto G
H:
	G = r
	goto d
I:
	m.StepsLeft = b - 1
	Fn4102(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		f = e
		g = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	k = aL
	goto N
O:
	m.StepsLeft = b - 1
	Fn3992(m, k, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		f = k
		g = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn8087(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		f = s
		g = 4
		goto a
	}
	goto T
U:
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	t = aS
	goto V
W:
	m.StepsLeft = b - 1
	Fn3992(m, t, 17968272, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		f = t
		g = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = n
	goto l
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(o == 1) != 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	goto n
Z:
	I = 0
	ba = m.G1
	if ba == 2 {
		goto ac
	}
	J = I
ad:
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	K = I
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	u = J
ah:
	bq = m.G1
	L = 0
	if base.B2i32(bq == L)|base.B2i32(K == L) != 0 {
		goto ai
	}
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
al:
	P = 1
	bD = m.G1
	if bD == P {
		Q = l
		R = P
		goto c
	}
	goto aa
ac:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	J = bg
	goto ad
am:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = N
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + O
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = u
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + O
	goto al
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = bn
	goto af
ag:
	bp = *(*int32)(unsafe.Add(a, _consts[42]))
	u = bp
	goto ah
ai:
	N = 0
	m.StepsLeft = b - 1
	Fn3992(m, u, 16902398, N)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return l
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, g, t, u, c, d, v, w, x, y, z, A int32
	var B, h, C, D, e, i, E, F, j, G, H, k, f, I, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	h = 0
d:
	C = m.G1
	if C != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	i = base.B2i32(c&1 == 0)
f:
	E = m.G1
	if i|E != 0 {
		goto g
	}
	f = c >> 1
h:
	I = m.G1
	if I == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
	d = u
	goto b
k:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	h = B
	goto d
e:
	e = d
	i = l1
	goto f
g:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(h == j) != 0 {
		goto l
	}
	k = c
m:
	f = k
	goto h
l:
	m.StepsLeft = b - 1
	G = Fn5900(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto k
	}
	k = G
	goto m
i:
	l = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	goto j
}
func Fn5246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, f, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, G, H, d, g, h, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = e
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = c
	g = j
	h = k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	j = w
	k = v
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
	l = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = H
	g = G
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn5149(m, h, g, d)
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
func Fn5270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, G, H, I, d, g, h, J, n, o, K int32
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
	d = c
	g = j
	h = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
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
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = I
	g = H
	h = G
	goto f
g:
	o = 0
	m.StepsLeft = b - 1
	K = Fn8101(m, h, g, d, o)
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
func Fn5295(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, f, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, G, H, d, g, h, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = e
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = c
	g = j
	h = k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	j = w
	k = v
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
	l = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = H
	g = G
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn5265(m, h, g, d)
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
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, A, ak, al, am, l, B, C, an, ao, ap, aq int32
	var ar, as, at, D, au, N, av, aw, n, ax, o, ay, az, aA, aB, aC int32
	var p, aD, aE, aF, aG, c, e, O, f, aH, aI, aJ, aK, aL, aM, aN int32
	var g, aO, d, aP, aQ, P, Q, E, q, h, aR, r, F, G, aS, R int32
	var aT, aU, S, aV, T, U, aW, V, s, H, aX, aY, W, aZ, t, a0 int32
	var I, J, i, j, k, a1, a2, a3, X, Y, Z, a4, a5, K, a6, a7 int32
	var a8, u, v, w, x, y, a9, ba, bb, bc, bd, be, z, bf, bg, bh int32
	var aa, ab, bi, ac, bj, ad, ae, bk, bl, bm, bn, bo, bp, L, bq, br int32
	var bs int32
	af = m.G1
	if af == 2 {
		goto e
	}
	l = l0
	B = l1
	C = l2
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	D = 0
h:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(D == N) != 0 {
		goto i
	}
	n = l
j:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(D == 1) != 0 {
		goto k
	}
	ac = n
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	al = *(*int32)(unsafe.Add(a, uint32(A)+4))
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	l = ak
	B = al
	C = am
	goto f
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = C
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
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
	m.StepsLeft = b - 1
	av = Fn5318(m, l, B, C)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		ad = l
		ae = 0
		goto c
	}
	n = av
	goto j
k:
	o = 0
	ay = m.G1
	if ay == 2 {
		goto n
	}
	c = n
	e = o
	O = o
	f = o
o:
	aH = m.G1
	if aH == 2 {
		goto p
	}
	g = o
q:
	aO = m.G1
	if aO != 0 {
		goto r
	}
	d = base.B2i32(c == 0)
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	E = e
	q = d
	h = f
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	G = E
w:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(g == R) != 0 {
		goto x
	}
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
	S = G
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	s = S
	H = q
C:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	t = H
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	i = s
	j = t
	k = h
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	X = i
	Y = j
	Z = k
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	K = c
L:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	bi = m.G1
	if bi == ab {
		ad = n
		ae = ab
		goto c
	}
	ac = aa
	goto l
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = aD
	e = aE
	O = aG
	f = aF
	goto o
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	aa = 0
	goto d
p:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto q
r:
	d = O
	goto s
t:
	if d != 0 {
		i = e
		j = d
		k = f
		goto b
	}
	if c&3 != 0 {
		i = e
		j = d
		k = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		i = e
		j = d
		k = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	E = Q
	q = Q
	h = P
	goto u
v:
	r = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17968496 {
		S = r
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if F != 0 {
		r = F
		goto P
	}
	G = F
	goto w
x:
	m.StepsLeft = b - 1
	Fn4018(m, q, 17968496)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		u = c
		v = G
		w = q
		x = h
		y = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	T = c + 20
	U = h & 1
	if U != 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	V = aW
R:
	s = V
	H = U
	goto C
Q:
	V = T
	goto R
D:
	m.StepsLeft = b - 1
	aY = Fn5320(m, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	aZ = m.G1
	if aZ == W {
		u = c
		v = s
		w = H
		x = h
		y = W
		goto a
	}
	t = aY
	goto E
F:
	I = t + 16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		X = I
		Y = t
		Z = J
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	aa = c
	goto d
G:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16829774)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = c
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
	K = a5
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, K, 16984287, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		u = K
		v = X
		w = Y
		x = Z
		y = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b
	return ac
}
func Fn5339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, c, p, q, G, H, I int32
	var J, K, L, N, r, O, P, Q, R, d, h, i, S, s, T, U int32
	var V, W, X, j, Y, Z, aa, e, k, l, ab, ac, ad, ae, af, ag int32
	var ah, ai, t, u, aj, ak, v, al, am, an, ao, ap, aq, ar, n, as int32
	var at, au, w, av, x, aw, ax, ay, az, aA, aB, aC, o, aD, aE, aF int32
	f = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	p = f
	q = f
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	r = f
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	d = c
	h = p
	i = q
g:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(r == s) != 0 {
		goto h
	}
	x = d
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = D
	p = F
	q = E
	goto c
k:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
	m.StepsLeft = b
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	r = N
	goto e
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = R
	h = Q
	i = P
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	e = i
	k = h
	l = d
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	t = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(t == 0) != 0 {
		goto p
	}
	v = e
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	x = w
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = Y
	k = Z
	l = aa
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	w = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = ai
	goto o
p:
	u = 0
	m.StepsLeft = b - 1
	aj = Fn8101(m, e, k, l, u)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto s
	}
	v = aj
	goto q
r:
	w = v
	goto a
j:
	m.StepsLeft = b
	return x
}
func Fn5405(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, s, t, d, u, v, w, x, y, z, A int32
	var e, B, f, c, h, C, D, E, i, F, G, H, j, I, k, J int32
	var K, L, N, O, l, P, Q, R, S, T int32
	g = 0
	n = m.G1
	if n == 2 {
		goto d
	}
	d = l0
e:
	u = m.G1
	if u == 2 {
		goto f
	}
	e = g
g:
	B = m.G1
	if B == 0 {
		goto h
	}
	c = d
	h = g
i:
	C = m.G1
	if C == 0 {
		goto j
	}
k:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(e == i) != 0 {
		goto l
	}
m:
	G = m.G1
	if G == 0 {
		goto n
	}
a:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
d:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = t
	goto e
c:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + l
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + l
	m.StepsLeft = b
	return
f:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 2 {
		goto b
	}
	c = f
	h = base.B2i32(f == 0)
	goto i
j:
	if h != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&31 != 5 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4513(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = 0
		goto c
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn4510(m, c)
	a = m.M
	b = m.StepsLeft
	j = 1
	I = m.G1
	if I == j {
		k = j
		goto c
	}
	goto b
	goto b
}
func Fn5652(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, d, s, t, u, v, w, x, y, z int32
	var e, A, B, f, C, D, c, g, E, h, F, i, G, H, I, J int32
	var K, j, L, N, O, P, Q int32
	k = m.G1
	if k == 2 {
		goto b
	}
	d = l0
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(s == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	f = d
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = r
	goto c
i:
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
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + j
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
	A = Fn5662(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto i
	}
	f = A
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c = *(*int32)(unsafe.Add(a, uint32(D+28)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	if g&31 == 5 {
		i = c
		goto j
	}
a:
	if g&8192 != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+20)))
	h = E
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
j:
	m.StepsLeft = b
	return i
k:
	h = c + 12
	goto l
}
func Fn5700(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, e, P, Q, R, S, T, U, V, i int32
	var W, r, X, Y, j, Z, aa, k, s, f, ab, l, ac, ad, ae, af int32
	var ag, n, ah, ai, aj, d, t, u, ak, al, am, an, ao, ap, aq, v int32
	var ar, w, as, g, h, at, x, o, au, av, c, aw, p, y, ax, z int32
	var A, ay, az, aA, aB, aC, aD, q, aE, aF, aG, B, C, aH, D, aI int32
	var E, F, aJ, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS int32
	H = m.G1
	if H == 2 {
		goto c
	}
	e = l0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = 0
f:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(i == r) != 0 {
		goto g
	}
	j = e
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	f = j
j:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	D = f
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + G
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + G
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
	goto f
g:
	m.StepsLeft = b - 1
	X = Fn5662(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		E = e
		F = 0
		goto a
	}
	j = X
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	if !(0 <= k+1073741824) {
		f = k
		goto j
	}
	s = 1
	m.StepsLeft = b
	return k<<(uint(s)%32) | s
k:
	l = 0
	ac = m.G1
	if ac == 2 {
		goto n
	}
	d = f
	t = l
	u = l
o:
	ak = m.G1
	if ak == 2 {
		goto p
	}
	v = l
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	g = t
	h = u
s:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(v == x) != 0 {
		goto t
	}
	c = g
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aH = m.G1
	if aH == C {
		E = f
		F = C
		goto a
	}
	D = B
	goto l
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = ah
	t = ai
	u = aj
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
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	B = 0
	goto b
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto q
r:
	w = d >> 31
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	g = as
	h = w ^ d - w
	goto s
t:
	o = 1
	m.StepsLeft = b - 1
	au = Fn3251(m, g, o, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == o {
		goto w
	}
	c = au
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	z = p
	A = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto z
	}
A:
	B = c
	goto b
x:
	y = p&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = h
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto A
m:
	m.StepsLeft = b
	return D
}
func Fn5709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, e, t, u, v, j, c, k, w, x, y int32
	var z, A, B, C, l, D, E, f, d, g, F, n, G, H, I, J int32
	var K, L, N, O, h, P, Q, R int32
	var S int64
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	c = l1
	k = i
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = i
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	d = j
	g = k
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
	j = t
	c = u
	k = v
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 12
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
	f = E - 16
	m.G0 = f
	d = f
	g = f + 8
	goto f
g:
	m.StepsLeft = b - 1
	Fn5665(m, g, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[44])) = S
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn5714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, e, P, Q, R, S, T, U, V, i int32
	var W, r, X, Y, j, Z, aa, k, s, f, ab, l, ac, ad, ae, af int32
	var ag, n, ah, ai, aj, d, t, u, ak, al, am, an, ao, ap, aq, v int32
	var ar, w, as, g, h, at, x, o, au, av, c, aw, p, y, ax, z int32
	var A, ay, az, aA, aB, aC, aD, q, aE, aF, aG, B, C, aH, D, aI int32
	var E, F, aJ, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS int32
	H = m.G1
	if H == 2 {
		goto c
	}
	e = l0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = 0
f:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(i == r) != 0 {
		goto g
	}
	j = e
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	f = j
j:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	D = f
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + G
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + G
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
	goto f
g:
	m.StepsLeft = b - 1
	X = Fn5662(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		E = e
		F = 0
		goto a
	}
	j = X
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = *(*int32)(unsafe.Add(a, uint32(aa+40)))
	if !(0 <= k+1073741824) {
		f = k
		goto j
	}
	s = 1
	m.StepsLeft = b
	return k<<(uint(s)%32) | s
k:
	l = 0
	ac = m.G1
	if ac == 2 {
		goto n
	}
	d = f
	t = l
	u = l
o:
	ak = m.G1
	if ak == 2 {
		goto p
	}
	v = l
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	g = t
	h = u
s:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(v == x) != 0 {
		goto t
	}
	c = g
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aH = m.G1
	if aH == C {
		E = f
		F = C
		goto a
	}
	D = B
	goto l
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = ah
	t = ai
	u = aj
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
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	B = 0
	goto b
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto q
r:
	w = d >> 31
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	g = as
	h = w ^ d - w
	goto s
t:
	o = 1
	m.StepsLeft = b - 1
	au = Fn3251(m, g, o, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == o {
		goto w
	}
	c = au
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	z = p
	A = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto z
	}
A:
	B = c
	goto b
x:
	y = p&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = h
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto A
m:
	m.StepsLeft = b
	return D
}
func Fn5720(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, N, O, P, Q, R, j, S, T, U, e, k, l, V, W, X int32
	var Y, Z, aa, ab, n, ac, x, ad, ae, f, af, o, ag, ah, ai, aj int32
	var ak, p, al, am, an, c, y, z, ao, ap, aq, ar, as, at, au, q int32
	var av, aw, A, B, ax, ay, az, r, d, aA, aB, aC, s, aD, t, aE int32
	var g, aF, C, aG, aH, h, aI, aJ, D, u, aK, aL, E, aM, aN, aO int32
	var F, G, aP, aQ, aR, aS, aT, aU, v, aV, aW, aX, H, I, aY, J int32
	var aZ, a0, K, L, a1, a2, a3, a4, a5, a6, w, a7, a8, a9 int32
	_ = aL
	i = 0
	N = m.G1
	if N == 2 {
		goto f
	}
	e = l0
	k = i
	l = i
g:
	V = m.G1
	if V == 2 {
		goto h
	}
	n = i
i:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(n == x) != 0 {
		goto j
	}
	f = k
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	J = l
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = S
	k = U
	l = T
	goto g
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = L
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	m.StepsLeft = b
	return 0
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto i
j:
	m.StepsLeft = b - 1
	ad = Fn3354(m)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		K = k
		L = 0
		goto a
	}
	f = ad
	goto k
l:
	o = 0
	ag = m.G1
	if ag == 2 {
		goto o
	}
	c = f
	y = o
	z = o
p:
	ao = m.G1
	if ao == 2 {
		goto q
	}
	q = o
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	r = y
	d = z
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	s = r
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	g = s
x:
	aF = m.G1
	C = 0
	if base.B2i32(aF == C)|base.B2i32(q == C) != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	D = g
B:
	u = D
b:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 1) != 0 {
		goto C
	}
c:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = 1
	aY = m.G1
	if aY == I {
		K = f
		L = I
		goto a
	}
	J = H
	goto m
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = al
	y = am
	z = an
	goto p
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	H = 0
	goto d
q:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto r
s:
	aw = m.G0
	A = 16
	B = aw - A
	m.G0 = B
	ax = *(*int32)(unsafe.Add(a, uint32(c+A)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	az = Fn3060(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(az&-3 == 0)
	d = B
	goto t
u:
	if r == 0 {
		goto E
	}
F:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	s = base.B2i32(aC == 0)
	goto v
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aB == 0 {
		goto c
	}
	goto F
w:
	if s != 0 {
		g = d + 12
		goto x
	}
	t = c + 56
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	u = t
	goto b
y:
	m.StepsLeft = b - 1
	Fn9084(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		F = g
		G = 0
		goto e
	}
	goto z
A:
	h = c + 56
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aJ != 0 {
		u = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn9087(m, d+12)
	a = m.M
	b = m.StepsLeft
	D = h
	goto B
C:
	m.StepsLeft = b - 1
	aL = Fn4149(m, 3205, c, 3206, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aM = m.G1
	if aM == E {
		F = u
		G = E
		goto e
	}
	goto c
D:
	aO = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.G0 = d + 16
	H = aO
	goto d
n:
	if e != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return J
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	goto H
}
func Fn5728(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ac, ad, ae, af, ag, E, ah, ai, e, o, aj, ak, al, am, an int32
	var ao, ap, f, aq, F, p, ar, as, at, au, av, G, aw, ax, H, I int32
	var ay, az, aA, aB, aC, aD, aE, J, aF, aG, K, aH, g, h, aI, aJ int32
	var L, i, aK, N, aL, aM, O, q, aN, aO, aP, aQ, aR, aS, aT, P int32
	var aU, aV, aW, Q, aX, j, aY, r, aZ, a0, a1, a2, a3, s, a4, a5 int32
	var a6, k, R, S, a7, a8, a9, ba, bb, bc, bd, t, be, bf, c, u int32
	var bg, bh, l, d, v, bi, T, bj, bk, w, bl, n, x, bm, bn, U int32
	var bo, V, bp, W, X, Y, bq, br, bs, bt, bu, bv, y, bw, bx, by int32
	var Z, aa, bz, z, bA, bB, A, B, C, bC, bD, bE, bF, bG, bH, ab int32
	var bI, bJ, bK int32
	D = 0
	ac = m.G1
	if ac == 2 {
		goto g
	}
	e = l0
	o = D
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	f = D
j:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(f == F) != 0 {
		goto k
	}
	j = o
l:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
	z = e
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = ah
	o = ai
	goto h
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	m.StepsLeft = b
	return
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = ap
	goto j
k:
	p = 0
	ar = m.G1
	if ar == 2 {
		goto p
	}
	H = p
	I = p
q:
	ay = m.G1
	if ay == 2 {
		goto r
	}
	J = p
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	g = H
	h = I
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	i = g
w:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(J == N) != 0 {
		goto x
	}
	O = i
y:
	q = O
c:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G1
	if aX == 1 {
		A = e
		B = o
		C = 0
		goto a
	}
	j = Q
	goto l
p:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aw
	I = ax
	goto q
A:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = h
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	Q = 0
	goto d
r:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto s
t:
	aG = m.G0
	K = aG - 16
	m.G0 = K
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	g = aH
	h = K
	goto u
v:
	if g == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if aJ == 0 {
		q = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	i = L
	goto w
B:
	q = 18708096
	goto c
x:
	m.StepsLeft = b - 1
	aL = Fn8864(m, i)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto A
	}
	O = aL
	goto y
z:
	m.G0 = h + 16
	Q = q
	goto d
m:
	r = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	k = e
	R = r
	S = r
D:
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	t = r
F:
	be = m.G1
	if be == 0 {
		goto G
	}
	l = k
	d = R
	v = S
H:
	bi = m.G1
	T = 0
	if base.B2i32(bi == T)|base.B2i32(t == T) != 0 {
		goto I
	}
	w = l
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	n = w
	x = v
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(t == 1) != 0 {
		goto M
	}
	V = n
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bz = m.G1
	if bz == aa {
		A = e
		B = j
		C = aa
		goto a
	}
	z = Z
	goto n
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = a4
	R = a6
	S = a5
	goto D
f:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	Z = 0
	goto e
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	t = bd
	goto F
G:
	bf = m.G0
	c = bf - 32
	m.G0 = c
	m.StepsLeft = b - 1
	u = Fn9839(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bh)
	l = c + 4
	d = c
	v = u
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn7528(m, l)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		W = l
		X = v
		Y = 0
		goto f
	}
	w = bj
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	n = d + 4
	x = d + 30
	goto L
M:
	m.StepsLeft = b - 1
	bn = Fn7512(m, 18725424, n, x)
	a = m.M
	b = m.StepsLeft
	U = 1
	bo = m.G1
	if bo == U {
		W = n
		X = x
		Y = U
		goto f
	}
	V = bn
	goto N
O:
	m.G0 = d + 32
	Z = V
	goto e
o:
	m.StepsLeft = b - 1
	Fn5729(m, j, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		A = z
		B = j
		C = 2
		goto a
	}
	goto b
	goto b
}
func Fn5831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, y, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, z, ae, af, ag, f, q, ah, ai, h, aj, ak, al, am, an, i int32
	var ao, ap, aq, A, B, C, ar, as, at, au, av, aw, ax, r, ay, az int32
	var s, D, aA, j, k, t, aB, E, aC, aD, c, aE, u, aF, aG, aH int32
	var F, aI, aJ, G, H, I, aK, aL, aM, aN, aO, aP, l, aQ, aR, aS int32
	var J, K, aT, L, aU, N, aV, aW, aX, aY, aZ, a0, O, a1, a2, a3 int32
	var a4, v, a5, d, a6, n, o, a7, a8, a9, ba, e, w, bb, x, P float64
	Q = m.G1
	if Q == 2 {
		goto f
	}
	g = l0
	v = float64(0)
g:
	W = m.G1
	if W == 2 {
		goto h
	}
	p = 0
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	d = v
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	w = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	L = g
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = *(*float64)(unsafe.Add(a, uint32(y)+4))
	g = V
	v = a4
	goto g
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*float64)(unsafe.Add(a, uint32(O)+4)) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	p = ac
	goto i
j:
	m.StepsLeft = b - 1
	a5 = Fn6116(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		P = v
		N = 0
		goto c
	}
	d = a5
	goto k
l:
	ag = m.G0
	f = ag - 16
	m.G0 = f
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(q) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(q) {
		e = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn9767(m, d, f)
	a = m.M
	b = m.StepsLeft
	n = *(*float64)(unsafe.Add(a, uint32(f)+8))
	o = *(*float64)(unsafe.Add(a, uint32(f)))
	switch ah&3 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	a7 = Fn9766(m, o, n)
	a = m.M
	b = m.StepsLeft
	e = a7
a:
	m.G0 = f + 16
	w = e
	goto m
q:
	if uint32(q) < 1044816030 {
		e = float64(1)
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn9766(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	e = a6
	goto a
t:
	m.StepsLeft = b - 1
	ba = Fn9768(m, o, n, 1)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto a
s:
	m.StepsLeft = b - 1
	a9 = Fn9766(m, o, n)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(a9)
	goto a
r:
	m.StepsLeft = b - 1
	a8 = Fn9768(m, o, n, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(a8)
	goto a
n:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto u
	}
	x = w
	A = h
	B = h
	C = h
v:
	ar = m.G1
	if ar == 2 {
		goto w
	}
	r = h
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	j = A
	k = B
	t = C
z:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(r == E) != 0 {
		goto A
	}
	c = j
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	u = k
D:
	aF = m.G1
	if aF == 0 {
		goto E
	}
F:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
b:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aT = m.G1
	if aT == K {
		P = w
		N = K
		goto c
	}
	L = J
	goto o
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	bb = *(*float64)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = bb
	A = aq
	B = ao
	C = ap
	goto v
e:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	J = 0
	goto d
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto x
y:
	az = m.G0
	s = az - 16
	m.G0 = s
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	aA = *(*int32)(unsafe.Add(a, _consts[48]))
	j = D
	k = aA
	t = s
	goto z
A:
	m.StepsLeft = b - 1
	aC = Fn4461(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		G = j
		H = k
		I = 0
		goto e
	}
	c = aC
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = x
	u = base.B2i32(c == 0)
	goto D
E:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&8 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		G = c
		H = u
		I = F
		goto e
	}
	goto b
H:
	m.G0 = t + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn5832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, o, W, X, p, q, Y, Z, aa, ab, ac, ad int32
	var ae, r, af, B, ag, ah, ai, f, s, aj, ak, g, al, am, an, ao int32
	var ap, h, aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, t int32
	var aA, aB, u, F, aC, i, j, v, aD, G, aE, aF, c, aG, w, aH int32
	var aI, aJ, H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, aU, L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, x, a3 int32
	var a4, a5 int32
	var a6, y, a7, d, a8, l, n, a9, ba, bb, bc, e, z, bd, A, Q float64
	R = m.G1
	if R == 2 {
		goto f
	}
	p = l0
	q = l1
	y = float64(0)
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	r = 0
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(r == B) != 0 {
		goto j
	}
	d = y
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	z = d
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = W
	q = X
	y = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn6116(m, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		Q = y
		P = 0
		goto c
	}
	d = a7
	goto k
l:
	ai = m.G0
	f = ai - 16
	m.G0 = f
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(s) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(s) {
		e = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn9767(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	switch aj&3 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	a9 = Fn9766(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = a9
a:
	m.G0 = f + 16
	z = e
	goto m
q:
	if uint32(s) < 1044816030 {
		e = float64(1)
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn9766(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	e = a8
	goto a
t:
	m.StepsLeft = b - 1
	bc = Fn9768(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = bc
	goto a
s:
	m.StepsLeft = b - 1
	bb = Fn9766(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bb)
	goto a
r:
	m.StepsLeft = b - 1
	ba = Fn9768(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(ba)
	goto a
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto u
	}
	A = z
	C = g
	D = g
	E = g
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	t = g
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	i = C
	j = D
	v = E
z:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto A
	}
	c = i
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	w = j
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
b:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		Q = z
		P = N
		goto c
	}
	O = L
	goto o
u:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = bd
	C = as
	D = aq
	E = ar
	goto v
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto x
y:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	i = F
	j = aC
	v = u
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn4461(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	c = aE
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = A
	w = base.B2i32(c == 0)
	goto D
E:
	if w != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&8 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = c
		J = w
		K = H
		goto e
	}
	goto b
H:
	m.G0 = v + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn5833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, x, Y, d, Z, aa, ab, ac, ad, ae, af, k int32
	var ag, y, ah, ai, aj, e, ak, al, am, an, ao, f, ap, aq, ar, z int32
	var A, B, as, at, au, av, aw, ax, ay, l, az, aA, n, C, aB, g int32
	var h, o, aC, D, aD, aE, c, aF, p, aG, aH, aI, E, aJ, aK, F int32
	var G, H, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT, I, J, aU, K int32
	var aV, L, aW, aX, aY, aZ, a0, a1, N, a2, a3, a4 int32
	var a5, q, a6, r, j, s, O, P, Q, a7, R, t, u, a8, v, S float64
	var w int64
	T = m.G1
	if T == 2 {
		goto f
	}
	d = l0
	q = float64(0)
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	k = 0
i:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(k == y) != 0 {
		goto j
	}
	r = q
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	u = r
m:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	K = d
o:
	aV = m.G1
	if aV == 0 {
		goto p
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
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*float64)(unsafe.Add(a, uint32(x)+4))
	d = Y
	q = a5
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = L
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*float64)(unsafe.Add(a, uint32(N)+4)) = S
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	m.StepsLeft = b
	return 0
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = af
	goto i
j:
	m.StepsLeft = b - 1
	a6 = Fn6116(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		S = q
		L = 0
		goto b
	}
	r = a6
	goto k
l:
	j = base.F64_abs(r)
	w = base.I64_reinterpret_f64(j)
	if uint64(w) <= 4604418530035630079 {
		goto q
	}
	if uint64(w) <= 4649454526309335039 {
		goto r
	}
	m.StepsLeft = b - 1
	a7 = Fn9770(m, j)
	a = m.M
	b = m.StepsLeft
	R = a7
s:
	t = R
c:
	u = t
	goto m
q:
	if uint64(w) < 4490088828488384512 {
		R = float64(1)
		goto s
	}
	m.StepsLeft = b - 1
	s = Fn9777(m, j)
	a = m.M
	b = m.StepsLeft
	O = float64(1)
	P = base.F64_add(s, O)
	t = base.F64_add(base.F64_div(base.F64_mul(s, s), base.F64_add(P, P)), O)
	goto c
r:
	m.StepsLeft = b - 1
	Q = Fn9776(m, j)
	a = m.M
	b = m.StepsLeft
	t = base.F64_mul(base.F64_add(Q, base.F64_div(float64(1), Q)), float64(0.5))
	goto c
n:
	e = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	v = u
	z = e
	A = e
	B = e
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	l = e
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	g = z
	h = A
	o = B
y:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(l == D) != 0 {
		goto z
	}
	c = g
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	p = h
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
a:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aU = m.G1
	if aU == J {
		S = u
		L = J
		goto b
	}
	K = I
	goto o
t:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = *(*float64)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = a8
	z = ar
	A = ap
	B = aq
	goto u
e:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = H
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	I = 0
	goto d
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto w
x:
	aA = m.G0
	n = aA - 16
	m.G0 = n
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	g = C
	h = aB
	o = n
	goto y
z:
	m.StepsLeft = b - 1
	aD = Fn4461(m, g, h, 4, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = g
		G = h
		H = 0
		goto e
	}
	c = aD
	goto A
B:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = v
	p = base.B2i32(c == 0)
	goto C
D:
	if p != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aH&8 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aJ = m.G1
	if aJ == E {
		F = c
		G = p
		H = E
		goto e
	}
	goto a
G:
	m.G0 = o + 16
	I = c
	goto d
p:
	m.StepsLeft = b
	return K
}
func Fn5834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, j, Z, aa, k, l, ab, ac, ad, ae, af, ag int32
	var ah, n, ai, A, aj, ak, al, d, am, an, ao, ap, aq, e, ar, as int32
	var at, B, C, D, au, av, aw, ax, ay, az, aA, o, aB, aC, p, E int32
	var aD, f, g, q, aE, F, aF, aG, c, aH, r, aI, aJ, aK, G, aL int32
	var aM, H, I, J, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV, K, L int32
	var aW, N, aX, O, aY, aZ, a0, a1, a2, a3, s, a4, a5, a6 int32
	var a7, t, a8, u, i, v, P, Q, R, a9, S, w, x, ba, y, T float64
	var z int64
	U = m.G1
	if U == 2 {
		goto f
	}
	k = l0
	l = l1
	t = float64(0)
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	n = 0
i:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(n == A) != 0 {
		goto j
	}
	u = t
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	x = u
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	N = k
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = Z
	l = aa
	t = a7
	goto g
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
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
	n = ah
	goto i
j:
	m.StepsLeft = b - 1
	a8 = Fn6116(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		T = t
		O = 0
		goto b
	}
	u = a8
	goto k
l:
	i = base.F64_abs(u)
	z = base.I64_reinterpret_f64(i)
	if uint64(z) <= 4604418530035630079 {
		goto q
	}
	if uint64(z) <= 4649454526309335039 {
		goto r
	}
	m.StepsLeft = b - 1
	a9 = Fn9770(m, i)
	a = m.M
	b = m.StepsLeft
	S = a9
s:
	w = S
c:
	x = w
	goto m
q:
	if uint64(z) < 4490088828488384512 {
		S = float64(1)
		goto s
	}
	m.StepsLeft = b - 1
	v = Fn9777(m, i)
	a = m.M
	b = m.StepsLeft
	P = float64(1)
	Q = base.F64_add(v, P)
	w = base.F64_add(base.F64_div(base.F64_mul(v, v), base.F64_add(Q, Q)), P)
	goto c
r:
	m.StepsLeft = b - 1
	R = Fn9776(m, i)
	a = m.M
	b = m.StepsLeft
	w = base.F64_mul(base.F64_add(R, base.F64_div(float64(1), R)), float64(0.5))
	goto c
n:
	d = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	y = x
	B = d
	C = d
	D = d
u:
	au = m.G1
	if au == 2 {
		goto v
	}
	o = d
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	f = B
	g = C
	q = D
y:
	aE = m.G1
	F = 0
	if base.B2i32(aE == F)|base.B2i32(o == F) != 0 {
		goto z
	}
	c = f
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	r = g
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
a:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 1
	aW = m.G1
	if aW == L {
		T = x
		O = L
		goto b
	}
	N = K
	goto o
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ba = *(*float64)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = ba
	B = at
	C = ar
	D = as
	goto u
e:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	K = 0
	goto d
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto w
x:
	aC = m.G0
	p = aC - 16
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	f = E
	g = aD
	q = p
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn4461(m, f, g, 4, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		H = f
		I = g
		J = 0
		goto e
	}
	c = aF
	goto A
B:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = y
	r = base.B2i32(c == 0)
	goto C
D:
	if r != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aJ&8 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	aL = m.G1
	if aL == G {
		H = c
		I = r
		J = G
		goto e
	}
	goto a
G:
	m.G0 = q + 16
	K = c
	goto d
p:
	m.StepsLeft = b
	return N
}
func Fn5835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, o, an, ao, p, q, ap, aq, ar, as, at, au int32
	var av, r, aw, G, ax, ay, f, H, I, az, i, aA, aB, aC, aD, aE int32
	var j, aF, aG, aH, J, K, L, aI, aJ, aK, aL, aM, aN, aO, s, aP int32
	var aQ, t, N, aR, k, l, u, aS, O, aT, aU, c, aV, v, aW, aX int32
	var aY, P, aZ, a0, Q, R, S, a1, a2, a3, a4, a5, a6, n, a7, a8 int32
	var a9, T, U, ba, V, bb, W, bc, bd, be, bf, bg, bh, w, bi, bj int32
	var bk int32
	var bl, x, bm, e, bn, bo, bp, X, Y, Z, bq, br, g, y, bs, bt float64
	var bu, bv, bw, z, aa, A, ab, h, ac, ad, ae, af, ag, d, B, bx float64
	var C, ah float64
	var D, E, by, F int64
	ai = m.G1
	if ai == 2 {
		goto g
	}
	p = l0
	q = l1
	x = float64(0)
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	r = 0
j:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(r == G) != 0 {
		goto k
	}
	e = x
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	B = e
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	V = p
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = an
	q = ao
	x = bl
	goto h
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = ah
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return 0
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto j
k:
	m.StepsLeft = b - 1
	bm = Fn6116(m, q)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		ah = x
		W = 0
		goto c
	}
	e = bm
	goto l
m:
	D = base.I64_reinterpret_f64(e)
	f = base.I32_wrap_i64(int64(uint64(D)>>52)) & 2047
	if uint32(f-969) < 63 {
		goto r
	}
	if uint32(f) < 969 {
		goto s
	}
	if uint32(f) < 1033 {
		H = 0
		goto d
	}
	if D == -4503599627370496 {
		goto t
	}
	if f == 2047 {
		goto u
	}
	if D < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bo = Fn9775(m, 0)
	a = m.M
	b = m.StepsLeft
	d = bo
a:
	B = d
	goto n
d:
	bp = *(*float64)(unsafe.Add(a, _consts[49]))
	X = *(*float64)(unsafe.Add(a, _consts[50]))
	Y = base.F64_add(base.F64_mul(e, bp), X)
	Z = base.F64_sub(Y, X)
	bq = *(*float64)(unsafe.Add(a, _consts[51]))
	br = *(*float64)(unsafe.Add(a, _consts[52]))
	g = base.F64_add(base.F64_mul(Z, bq), base.F64_add(base.F64_mul(Z, br), e))
	y = base.F64_mul(g, g)
	bs = *(*float64)(unsafe.Add(a, _consts[53]))
	bt = *(*float64)(unsafe.Add(a, _consts[54]))
	bu = *(*float64)(unsafe.Add(a, _consts[55]))
	bv = *(*float64)(unsafe.Add(a, _consts[56]))
	E = base.I64_reinterpret_f64(Y)
	I = base.I32_wrap_i64(E) << 4 & 2032
	bw = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	z = base.F64_add(base.F64_mul(base.F64_mul(y, y), base.F64_add(base.F64_mul(g, bs), bt)), base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(g, bu), bv)), base.F64_add(bw, g)))
	by = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	F = by + E<<45
	if H == 0 {
		goto w
	}
	ag = base.F64_reinterpret_i64(F)
	d = base.F64_add(base.F64_mul(ag, z), ag)
	goto a
r:
	H = f
	goto d
s:
	d = float64(1)
	goto a
t:
	d = float64(0)
	goto a
u:
	d = base.F64_add(e, float64(1))
	goto a
v:
	m.StepsLeft = b - 1
	bn = Fn9774(m, 0)
	a = m.M
	b = m.StepsLeft
	d = bn
	goto a
w:
	if E&2147483648 == 0 {
		goto x
	}
	A = base.F64_reinterpret_i64(F + 4602678819172646912)
	ab = base.F64_mul(A, z)
	h = base.F64_add(ab, A)
	if base.F64_lt(h, float64(1)) != 0 {
		goto y
	}
	ae = h
z:
	af = base.F64_mul(ae, float64(2.2250738585072014e-308))
A:
	d = af
	goto a
x:
	aa = base.F64_reinterpret_i64(F - 4544132024016830464)
	af = base.F64_mul(base.F64_add(base.F64_mul(aa, z), aa), float64(5.486124068793689e+303))
	goto A
y:
	ac = float64(1)
	ad = base.F64_add(h, ac)
	ae = base.F64_add(base.F64_add(ad, base.F64_add(base.F64_add(ab, base.F64_sub(A, h)), base.F64_add(h, base.F64_sub(ac, ad)))), float64(-1))
	goto z
o:
	i = 0
	aA = m.G1
	if aA == 2 {
		goto B
	}
	C = B
	J = i
	K = i
	L = i
C:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	s = i
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	k = J
	l = K
	u = L
G:
	aS = m.G1
	O = 0
	if base.B2i32(aS == O)|base.B2i32(s == O) != 0 {
		goto H
	}
	c = k
I:
	aV = m.G1
	if aV == 0 {
		goto J
	}
	v = l
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
M:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto N
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = 1
	ba = m.G1
	if ba == U {
		ah = B
		W = U
		goto c
	}
	V = T
	goto p
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aE)))
	bx = *(*float64)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = bx
	J = aH
	K = aF
	L = aG
	goto C
f:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*float64)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	T = 0
	goto e
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = aO
	goto E
F:
	aQ = m.G0
	t = aQ - 16
	m.G0 = t
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	aR = *(*int32)(unsafe.Add(a, _consts[48]))
	k = N
	l = aR
	u = t
	goto G
H:
	m.StepsLeft = b - 1
	aT = Fn4461(m, k, l, 4, 20)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Q = k
		R = l
		S = 0
		goto f
	}
	c = aT
	goto I
J:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = C
	v = base.B2i32(c == 0)
	goto K
L:
	if v != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aX&8 != 0 {
		goto b
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aZ = m.G1
	if aZ == P {
		Q = c
		R = v
		S = P
		goto f
	}
	goto b
O:
	m.G0 = u + 16
	T = c
	goto e
q:
	m.StepsLeft = b
	return V
}
func Fn5837(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, y, V, g, W, X, Y, Z, aa, ab, ac, p int32
	var ad, z, ae, af, ag, f, q, ah, ai, h, aj, ak, al, am, an, i int32
	var ao, ap, aq, A, B, C, ar, as, at, au, av, aw, ax, r, ay, az int32
	var s, D, aA, j, k, t, aB, E, aC, aD, c, aE, u, aF, aG, aH int32
	var F, aI, aJ, G, H, I, aK, aL, aM, aN, aO, aP, l, aQ, aR, aS int32
	var J, K, aT, L, aU, N, aV, aW, aX, aY, aZ, a0, O, a1, a2, a3 int32
	var a4, v, a5, d, a6, n, o, a7, a8, a9, ba, e, w, bb, x, P float64
	Q = m.G1
	if Q == 2 {
		goto f
	}
	g = l0
	v = float64(0)
g:
	W = m.G1
	if W == 2 {
		goto h
	}
	p = 0
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	d = v
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	w = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	L = g
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = *(*float64)(unsafe.Add(a, uint32(y)+4))
	g = V
	v = a4
	goto g
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*float64)(unsafe.Add(a, uint32(O)+4)) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	p = ac
	goto i
j:
	m.StepsLeft = b - 1
	a5 = Fn6116(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		P = v
		N = 0
		goto c
	}
	d = a5
	goto k
l:
	ag = m.G0
	f = ag - 16
	m.G0 = f
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(q) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(q) {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn9767(m, d, f)
	a = m.M
	b = m.StepsLeft
	n = *(*float64)(unsafe.Add(a, uint32(f)+8))
	o = *(*float64)(unsafe.Add(a, uint32(f)))
	switch ah&3 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	m.StepsLeft = b - 1
	a7 = Fn9768(m, o, n, 1)
	a = m.M
	b = m.StepsLeft
	e = a7
a:
	m.G0 = f + 16
	w = e
	goto m
q:
	if uint32(q) < 1045430272 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn9768(m, d, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	e = a6
	goto a
r:
	e = base.F64_sub(d, d)
	goto a
u:
	m.StepsLeft = b - 1
	ba = Fn9766(m, o, n)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(ba)
	goto a
t:
	m.StepsLeft = b - 1
	a9 = Fn9768(m, o, n, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(a9)
	goto a
s:
	m.StepsLeft = b - 1
	a8 = Fn9766(m, o, n)
	a = m.M
	b = m.StepsLeft
	e = a8
	goto a
n:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto v
	}
	x = w
	A = h
	B = h
	C = h
w:
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = h
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	j = A
	k = B
	t = C
A:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(r == E) != 0 {
		goto B
	}
	c = j
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	u = k
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
G:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto H
	}
b:
	aJ = m.G1
	if aJ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aT = m.G1
	if aT == K {
		P = w
		N = K
		goto c
	}
	L = J
	goto o
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	bb = *(*float64)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = bb
	A = aq
	B = ao
	C = ap
	goto w
e:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	J = 0
	goto d
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto y
z:
	az = m.G0
	s = az - 16
	m.G0 = s
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	aA = *(*int32)(unsafe.Add(a, _consts[48]))
	j = D
	k = aA
	t = s
	goto A
B:
	m.StepsLeft = b - 1
	aC = Fn4461(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		G = j
		H = k
		I = 0
		goto e
	}
	c = aC
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = x
	u = base.B2i32(c == 0)
	goto E
F:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&8 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		G = c
		H = u
		I = F
		goto e
	}
	goto b
I:
	m.G0 = t + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn5838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, o, W, X, p, q, Y, Z, aa, ab, ac, ad int32
	var ae, r, af, B, ag, ah, ai, f, s, aj, ak, g, al, am, an, ao int32
	var ap, h, aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, t int32
	var aA, aB, u, F, aC, i, j, v, aD, G, aE, aF, c, aG, w, aH int32
	var aI, aJ, H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, aU, L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, x, a3 int32
	var a4, a5 int32
	var a6, y, a7, d, a8, l, n, a9, ba, bb, bc, e, z, bd, A, Q float64
	R = m.G1
	if R == 2 {
		goto f
	}
	p = l0
	q = l1
	y = float64(0)
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	r = 0
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(r == B) != 0 {
		goto j
	}
	d = y
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	z = d
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = W
	q = X
	y = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn6116(m, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		Q = y
		P = 0
		goto c
	}
	d = a7
	goto k
l:
	ai = m.G0
	f = ai - 16
	m.G0 = f
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(s) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(s) {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn9767(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	switch aj&3 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	m.StepsLeft = b - 1
	a9 = Fn9768(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = a9
a:
	m.G0 = f + 16
	z = e
	goto m
q:
	if uint32(s) < 1045430272 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn9768(m, d, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	e = a8
	goto a
r:
	e = base.F64_sub(d, d)
	goto a
u:
	m.StepsLeft = b - 1
	bc = Fn9766(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bc)
	goto a
t:
	m.StepsLeft = b - 1
	bb = Fn9768(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bb)
	goto a
s:
	m.StepsLeft = b - 1
	ba = Fn9766(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto a
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	A = z
	C = g
	D = g
	E = g
w:
	at = m.G1
	if at == 2 {
		goto x
	}
	t = g
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	i = C
	j = D
	v = E
A:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto B
	}
	c = i
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	w = j
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
G:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		Q = z
		P = N
		goto c
	}
	O = L
	goto o
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = bd
	C = as
	D = aq
	E = ar
	goto w
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto y
z:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	i = F
	j = aC
	v = u
	goto A
B:
	m.StepsLeft = b - 1
	aE = Fn4461(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	c = aE
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = A
	w = base.B2i32(c == 0)
	goto E
F:
	if w != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&8 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = c
		J = w
		K = H
		goto e
	}
	goto b
I:
	m.G0 = v + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn5839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, y, W, f, X, Y, Z, aa, ab, ac, ad, n int32
	var ae, z, af, ag, ah, g, ai, aj, ak, al, am, h, an, ao, ap, A int32
	var B, C, aq, ar, as, at, au, av, aw, o, ax, ay, p, D, az, i int32
	var j, q, aA, E, aB, aC, c, aD, r, aE, aF, aG, F, aH, aI, G int32
	var H, I, aJ, aK, aL, aM, aN, aO, k, aP, aQ, aR, J, K, aS, L int32
	var aT, N, aU, aV, aW, aX, aY, aZ, O, a0, a1, a2 int32
	var a3, s, a4, e, l, t, d, a5, P, u, v, a6, w, Q float64
	var x int64
	R = m.G1
	if R == 2 {
		goto f
	}
	f = l0
	s = float64(0)
g:
	X = m.G1
	if X == 2 {
		goto h
	}
	n = 0
i:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(n == z) != 0 {
		goto j
	}
	e = s
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	v = e
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	L = f
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	a3 = *(*float64)(unsafe.Add(a, uint32(y)+4))
	f = W
	s = a3
	goto g
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*float64)(unsafe.Add(a, uint32(O)+4)) = Q
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return 0
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto i
j:
	m.StepsLeft = b - 1
	a4 = Fn6116(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		Q = s
		N = 0
		goto b
	}
	e = a4
	goto k
l:
	l = base.F64_copysign(float64(0.5), e)
	t = base.F64_abs(e)
	x = base.I64_reinterpret_f64(t)
	if uint64(x) <= 4649454526309335039 {
		goto q
	}
	m.StepsLeft = b - 1
	a5 = Fn9770(m, t)
	a = m.M
	b = m.StepsLeft
	P = base.F64_mul(base.F64_add(l, l), a5)
r:
	u = P
c:
	v = u
	goto m
q:
	m.StepsLeft = b - 1
	d = Fn9777(m, t)
	a = m.M
	b = m.StepsLeft
	if !(uint64(x) <= 4607182418800017407) {
		u = base.F64_mul(l, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
		goto c
	}
	if uint64(x) < 4490088828488384512 {
		P = e
		goto r
	}
	u = base.F64_mul(l, base.F64_sub(base.F64_add(d, d), base.F64_div(base.F64_mul(d, d), base.F64_add(d, float64(1)))))
	goto c
n:
	g = 0
	ai = m.G1
	if ai == 2 {
		goto s
	}
	w = v
	A = g
	B = g
	C = g
t:
	aq = m.G1
	if aq == 2 {
		goto u
	}
	o = g
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	i = A
	j = B
	q = C
x:
	aA = m.G1
	E = 0
	if base.B2i32(aA == E)|base.B2i32(o == E) != 0 {
		goto y
	}
	c = i
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	r = j
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
a:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aS = m.G1
	if aS == K {
		Q = v
		N = K
		goto b
	}
	L = J
	goto o
s:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = *(*float64)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = a6
	A = ap
	B = an
	C = ao
	goto t
e:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*float64)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	J = 0
	goto d
u:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	o = aw
	goto v
w:
	ay = m.G0
	p = ay - 16
	m.G0 = p
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	i = D
	j = az
	q = p
	goto x
y:
	m.StepsLeft = b - 1
	aB = Fn4461(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		G = i
		H = j
		I = 0
		goto e
	}
	c = aB
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = w
	r = base.B2i32(c == 0)
	goto B
C:
	if r != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aF&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aH = m.G1
	if aH == F {
		G = c
		H = r
		I = F
		goto e
	}
	goto a
F:
	m.G0 = q + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn5840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, l, X, Y, n, o, Z, aa, ab, ac, ad, ae int32
	var af, p, ag, B, ah, ai, aj, f, ak, al, am, an, ao, g, ap, aq int32
	var ar, C, D, E, as, at, au, av, aw, ax, ay, q, az, aA, r, F int32
	var aB, h, i, s, aC, G, aD, aE, c, aF, t, aG, aH, aI, H, aJ int32
	var aK, I, J, K, aL, aM, aN, aO, aP, aQ, j, aR, aS, aT, L, N int32
	var aU, O, aV, P, aW, aX, aY, aZ, a0, a1, u, a2, a3, a4 int32
	var a5, v, a6, e, k, w, d, a7, Q, x, y, a8, z, R float64
	var A int64
	S = m.G1
	if S == 2 {
		goto f
	}
	n = l0
	o = l1
	v = float64(0)
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	p = 0
i:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(p == B) != 0 {
		goto j
	}
	e = v
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	y = e
m:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	O = n
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = X
	o = Y
	v = a5
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = b
	return 0
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto i
j:
	m.StepsLeft = b - 1
	a6 = Fn6116(m, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		R = v
		P = 0
		goto b
	}
	e = a6
	goto k
l:
	k = base.F64_copysign(float64(0.5), e)
	w = base.F64_abs(e)
	A = base.I64_reinterpret_f64(w)
	if uint64(A) <= 4649454526309335039 {
		goto q
	}
	m.StepsLeft = b - 1
	a7 = Fn9770(m, w)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_mul(base.F64_add(k, k), a7)
r:
	x = Q
c:
	y = x
	goto m
q:
	m.StepsLeft = b - 1
	d = Fn9777(m, w)
	a = m.M
	b = m.StepsLeft
	if !(uint64(A) <= 4607182418800017407) {
		x = base.F64_mul(k, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
		goto c
	}
	if uint64(A) < 4490088828488384512 {
		Q = e
		goto r
	}
	x = base.F64_mul(k, base.F64_sub(base.F64_add(d, d), base.F64_div(base.F64_mul(d, d), base.F64_add(d, float64(1)))))
	goto c
n:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto s
	}
	z = y
	C = f
	D = f
	E = f
t:
	as = m.G1
	if as == 2 {
		goto u
	}
	q = f
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	h = C
	i = D
	s = E
x:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(q == G) != 0 {
		goto y
	}
	c = h
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	t = i
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
D:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
a:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aU = m.G1
	if aU == N {
		R = y
		P = N
		goto b
	}
	O = L
	goto o
s:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = *(*float64)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = a8
	C = ar
	D = ap
	E = aq
	goto t
e:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	L = 0
	goto d
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	q = ay
	goto v
w:
	aA = m.G0
	r = aA - 16
	m.G0 = r
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	h = F
	i = aB
	s = r
	goto x
y:
	m.StepsLeft = b - 1
	aD = Fn4461(m, h, i, 4, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = h
		J = i
		K = 0
		goto e
	}
	c = aD
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = z
	t = base.B2i32(c == 0)
	goto B
C:
	if t != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aH&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aJ = m.G1
	if aJ == H {
		I = c
		J = t
		K = H
		goto e
	}
	goto a
F:
	m.G0 = s + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn5844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, p, af, ag, q, r, ah, ai, aj, ak, al, am int32
	var an, s, ao, E, ap, aq, h, i, F, ar, j, as, at, au, av, aw int32
	var k, ax, ay, az, G, H, I, aA, aB, aC, aD, aE, aF, aG, t, aH int32
	var aI, u, J, aJ, l, n, v, aK, K, aL, aM, f, aN, w, aO, aP int32
	var aQ, L, aR, aS, N, O, P, aT, aU, aV, aW, aX, aY, o, aZ, a0 int32
	var a1, Q, R, a2, S, a3, T, a4, a5, a6, a7, a8, a9, x, ba, bb int32
	var bc int32
	var bd, y, be, c, g, d, z, e, U, V, bf, bg, W, X, A, B float64
	var C, bh, D, Y float64
	var Z int64
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = l0
	r = l1
	y = float64(0)
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	s = 0
k:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(s == E) != 0 {
		goto l
	}
	c = y
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	C = c
o:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	S = q
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*float64)(unsafe.Add(a, uint32(p)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = af
	r = ag
	y = bd
	goto i
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	s = an
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn6116(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		Y = y
		T = 0
		goto c
	}
	c = be
	goto m
n:
	Z = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto s
	}
	if uint32(h) <= 1071382527 {
		goto t
	}
	g = base.F64_abs(c)
	if uint32(h) <= 1072889855 {
		goto u
	}
	if uint32(h) <= 1073971199 {
		goto v
	}
	d = base.F64_div(float64(-1), g)
	i = 3
a:
	z = base.F64_mul(d, d)
	e = base.F64_mul(z, z)
	U = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	V = base.F64_mul(z, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto w
	}
	F = i << 3
	bf = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	bg = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	W = base.F64_sub(bf, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(U, V)), bg), d))
	if Z < 0 {
		goto x
	}
	X = W
y:
	A = X
d:
	B = A
e:
	C = B
	goto o
s:
	if base.F64_ne(c, c) != 0 {
		A = c
		goto d
	}
	B = base.F64_copysign(float64(1.5707963267948966), c)
	goto e
t:
	if 1044381696 <= uint32(h) {
		d = c
		i = -1
		goto a
	}
	A = c
	goto d
u:
	if !(uint32(h) <= 1072037887) {
		d = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		i = 1
		goto a
	}
	d = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	i = 0
	goto a
v:
	d = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	i = 2
	goto a
w:
	B = base.F64_sub(d, base.F64_mul(d, base.F64_add(U, V)))
	goto e
x:
	X = base.F64_neg(W)
	goto y
p:
	j = 0
	as = m.G1
	if as == 2 {
		goto z
	}
	D = C
	G = j
	H = j
	I = j
A:
	aA = m.G1
	if aA == 2 {
		goto B
	}
	t = j
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	l = G
	n = H
	v = I
E:
	aK = m.G1
	K = 0
	if base.B2i32(aK == K)|base.B2i32(t == K) != 0 {
		goto F
	}
	f = l
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	w = n
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
K:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto L
	}
b:
	aS = m.G1
	if aS == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = 1
	a2 = m.G1
	if a2 == R {
		Y = C
		T = R
		goto c
	}
	S = Q
	goto q
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = *(*float64)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = bh
	G = az
	H = ax
	I = ay
	goto A
g:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*float64)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	Q = 0
	goto f
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	t = aG
	goto C
D:
	aI = m.G0
	u = aI - 16
	m.G0 = u
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	aJ = *(*int32)(unsafe.Add(a, _consts[48]))
	l = J
	n = aJ
	v = u
	goto E
F:
	m.StepsLeft = b - 1
	aL = Fn4461(m, l, n, 4, 20)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		N = l
		O = n
		P = 0
		goto g
	}
	f = aL
	goto G
H:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = D
	w = base.B2i32(f == 0)
	goto I
J:
	if w != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aP&8 != 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	L = 1
	aR = m.G1
	if aR == L {
		N = f
		O = w
		P = L
		goto g
	}
	goto b
M:
	m.G0 = v + 16
	Q = f
	goto f
r:
	m.StepsLeft = b
	return S
}
func Fn5849(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var al, am, an, ao, ap, s, aq, ar, t, u, as, at, au, av, aw, ax int32
	var ay, v, az, J, aA, aB, j, K, w, e, aC, k, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK, L, N, O, aL, aM, aN, aO, aP, aQ, aR, x int32
	var aS, aT, y, P, aU, n, o, z, aV, Q, aW, aX, f, aY, A, aZ int32
	var a0, a1, R, a2, a3, S, T, U, a4, a5, a6, a7, a8, a9, p, ba int32
	var bb, bc, V, W, bd, X, be, Y, bf, bg, bh, bi, bj, bk, B, bl int32
	var bm, bn int32
	var bo, C, bp, b, Z, q, r, aa, c, D, ab, g, ac, ad, ae, i float64
	var af, ag, E, ah, ai, aj, F, h, G, bq, H, ak float64
	var I int64
	al = m.G1
	if al == 2 {
		goto i
	}
	t = l0
	u = l1
	C = float64(0)
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	v = 0
l:
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(v == J) != 0 {
		goto m
	}
	b = C
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	G = b
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
	X = t
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*float64)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aq
	u = ar
	C = bo
	goto j
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = ak
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = d
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	v = ay
	goto l
m:
	m.StepsLeft = d - 1
	bp = Fn6116(m, u)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		ak = C
		Y = 0
		goto c
	}
	b = bp
	goto n
o:
	I = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(I)>>32)) & 2147483647
	if 1078159482 <= uint32(j) {
		goto t
	}
	if uint32(j) < 1071001155 {
		goto u
	}
	if 1072734897 < uint32(j) {
		goto d
	}
	if 0 <= I {
		goto v
	}
	q = float64(-1.9082149292705877e-10)
	w = -1
	r = base.F64_add(b, float64(0.6931471803691238))
e:
	aa = base.F64_sub(r, q)
	c = aa
	D = base.F64_sub(base.F64_sub(r, aa), q)
	e = w
w:
	ab = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, ab)
	ac = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ad = base.F64_sub(float64(3), base.F64_mul(ac, ab))
	ae = base.F64_mul(g, base.F64_div(base.F64_sub(ac, ad), base.F64_sub(float64(6), base.F64_mul(c, ad))))
	if e == 0 {
		goto x
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(ae, D)), D), g)
	switch e + 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	ag = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if 57 <= uint32(e) {
		goto A
	}
	ai = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if uint32(e) <= 19 {
		goto B
	}
	aj = base.F64_add(base.F64_sub(c, base.F64_add(i, ai)), float64(1))
C:
	F = base.F64_mul(aj, ag)
f:
	h = F
a:
	G = h
	goto p
u:
	if uint32(j) < 1016070144 {
		F = b
		goto f
	}
	c = b
	D = float64(0)
	e = 0
	goto w
d:
	K = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	Z = base.F64_convert_i32_s(K)
	q = base.F64_mul(Z, float64(1.9082149292705877e-10))
	w = K
	r = base.F64_add(b, base.F64_mul(Z, float64(-0.6931471803691238)))
	goto e
t:
	if base.F64_ne(b, b) != 0 {
		F = b
		goto f
	}
	if I < 0 {
		goto D
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto d
	}
	h = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
D:
	h = float64(-1)
	goto a
v:
	q = float64(1.9082149292705877e-10)
	w = 1
	r = base.F64_add(b, float64(-0.6931471803691238))
	goto e
x:
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, ae), g))
	goto a
z:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto E
	}
	af = base.F64_sub(c, i)
	h = base.F64_add(base.F64_add(af, af), float64(1))
	goto a
y:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, i), float64(0.5)), float64(-0.5))
	goto a
E:
	h = base.F64_mul(base.F64_sub(i, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
A:
	E = base.F64_add(base.F64_sub(c, i), float64(1))
	if e == 1024 {
		goto F
	}
	ah = base.F64_mul(E, ag)
G:
	h = base.F64_add(ah, float64(-1))
	goto a
F:
	ah = base.F64_mul(base.F64_add(E, E), float64(8.98846567431158e+307))
	goto G
B:
	aj = base.F64_add(base.F64_sub(float64(1), ai), base.F64_sub(c, i))
	goto C
q:
	k = 0
	aD = m.G1
	if aD == 2 {
		goto H
	}
	H = G
	L = k
	N = k
	O = k
I:
	aL = m.G1
	if aL == 2 {
		goto J
	}
	x = k
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
	n = L
	o = N
	z = O
M:
	aV = m.G1
	Q = 0
	if base.B2i32(aV == Q)|base.B2i32(x == Q) != 0 {
		goto N
	}
	f = n
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
	A = o
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
S:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 1
	bd = m.G1
	if bd == W {
		ak = G
		Y = W
		goto c
	}
	X = V
	goto r
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	bq = *(*float64)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = bq
	L = aK
	N = aI
	O = aJ
	goto I
h:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	V = 0
	goto g
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto K
L:
	aT = m.G0
	y = aT - 16
	m.G0 = y
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	aU = *(*int32)(unsafe.Add(a, _consts[48]))
	n = P
	o = aU
	z = y
	goto M
N:
	m.StepsLeft = d - 1
	aW = Fn4461(m, n, o, 4, 20)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		S = n
		T = o
		U = 0
		goto h
	}
	f = aW
	goto O
P:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = H
	A = base.B2i32(f == 0)
	goto Q
R:
	if A != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a0&8 != 0 {
		goto b
	}
	goto S
T:
	m.StepsLeft = d - 1
	Fn8430(m, f)
	a = m.M
	d = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		S = f
		T = A
		U = R
		goto h
	}
	goto b
U:
	m.G0 = z + 16
	V = f
	goto g
s:
	m.StepsLeft = d
	return X
}
func Fn5878(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, c, r, s, t, u, v, w, x, e int32
	var y, f, z, d, A, g, h, B, C, D, E, F, G, H, i, I int32
	var J, K, L, N int32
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
	e = 0
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	d = c
g:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto h
	}
i:
	C = m.G1
	if C == 0 {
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
k:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + i
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + i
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
	e = x
	goto e
f:
	if c&1 != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	if c&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 10 {
		goto a
	}
	m.StepsLeft = b
	return int32(uint32(f&8192) >> 13)
l:
	m.StepsLeft = b
	return base.B2i32(1 < c)
a:
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	d = z
	goto g
h:
	h = 0
	m.StepsLeft = b - 1
	Fn3992(m, d, 16829581, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5879(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, c, r, s, t, u, v, w, x, e int32
	var y, f, z, d, A, g, h, B, C, D, E, F, G, H, i, I int32
	var J, K, L, N int32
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
	e = 0
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	d = c
g:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto h
	}
i:
	C = m.G1
	if C == 0 {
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
k:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + i
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + i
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
	e = x
	goto e
f:
	if c&1 != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	if c&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 10 {
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(f&8192 == 0)
l:
	m.StepsLeft = b
	return int32(uint32(c) >> 31)
a:
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	d = z
	goto g
h:
	h = 0
	m.StepsLeft = b - 1
	Fn3992(m, d, 16829581, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5923(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, I, J, K, L, N, t, O, P, g, u, Q, R, S, T, U int32
	var V, W, v, X, Y, l, h, Z, w, n, aa, ab, ac, ad, ae, e int32
	var af, ag, ah, ai, aj, ak, d, i, o, j, x, y, al, am, an, ao int32
	var ap, aq, ar, z, as, at, A, k, b, au, B, av, C, p, q, D int32
	var aw, E, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, f, aJ int32
	var aK, aL, aM, aN, F, G, aO, r, aP, aQ, aR, aS, aT, aU, aV, H int32
	var aW, aX, aY int32
	var aZ float64
	_ = ax
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	g = l0
	u = s
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	v = s
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	h = u
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(v == w) != 0 {
		goto i
	}
j:
	aN = m.G1
	if aN == 0 {
		goto k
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
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = O
	u = P
	goto d
l:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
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
	v = W
	goto f
g:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	aZ = *(*float64)(unsafe.Add(a, uint32(l1+12)))
	*(*float64)(unsafe.Add(a, uint32(l))) = aZ
	h = l
	goto h
i:
	n = 0
	aa = m.G1
	if aa == 2 {
		goto m
	}
	d = g
	i = 24
	o = 16862891
	j = h
	x = n
	y = n
n:
	al = m.G1
	if al == 2 {
		goto o
	}
	z = n
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	k = x
	b = y
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	q = i
	D = k
t:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(z == E) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		goto w
	}
a:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto l
	}
	goto j
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = af
	i = ag
	o = ah
	j = ai
	x = ak
	y = aj
	goto n
y:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	goto b
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto p
q:
	at = m.G0
	A = at - 32
	m.G0 = A
	k = base.B2i32(d == 0)
	b = A
	goto r
s:
	if k == 0 {
		goto z
	}
	B = k
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	av = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4154
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if d != 0 {
		goto B
	}
	p = C
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = b + 4
	D = B
	goto t
z:
	if i <= 0 {
		goto a
	}
	B = -1
	goto A
B:
	p = i - 1
	goto C
u:
	m.StepsLeft = c - 1
	ax = Fn7442(m, q, o, j)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	goto v
w:
	if d == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	goto a
x:
	m.G0 = b + 32
	goto b
k:
	F = 32
	m.StepsLeft = c - 1
	G = Fn9833(m, g, F)
	a = m.M
	c = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO == F {
		goto D
	}
	r = 0
E:
	if r != 0 {
		goto F
	}
G:
	m.G0 = h + 16
	m.StepsLeft = c
	return g
D:
	r = G
	goto E
F:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aP)
	goto G
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, f, A, B, C, c, g, d, D, E, F, G int32
	var H, I, J, h, K, k, L, N, O, P, Q, R, S, e, T, U int32
	var V, W, X, Y, Z, aa, l, n, ab, ac, o, ad, ae, af, ag, ah int32
	var ai, p, aj, ak, al, am, an, q, ao, i, ap, aq, r, ar, s, as int32
	var t, u, at, au, av, aw, ax, ay, j, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	g = l1
	d = l2
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	h = 0
f:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(h == k) != 0 {
		goto g
	}
	i = d
h:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 1) != 0 {
		goto i
	}
	s = c
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = A
	g = B
	d = C
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = u
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
	goto f
g:
	L = m.G1
	if L == 2 {
		goto l
	}
	e = d
m:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto n
	}
	l = 0
o:
	if base.B2i32(T == 0)|base.B2i32(l == 0) != 0 {
		goto p
	}
	o = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G1
	if ao == 1 {
		t = d
		u = 0
		goto a
	}
	i = q
	goto h
l:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto m
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + p
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + p
	q = 0
	goto b
n:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto o
p:
	n = 1
	m.StepsLeft = b - 1
	ab = Fn6110(m, e, n)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == n {
		goto s
	}
	o = ab
	goto q
r:
	q = o
	goto b
i:
	m.StepsLeft = b - 1
	aq = Fn6015(m, c, g, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	ar = m.G1
	if ar == r {
		t = i
		u = r
		goto a
	}
	s = aq
	goto j
k:
	m.StepsLeft = b
	return s
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, f, A, B, C, c, g, d, D, E, F, G int32
	var H, I, J, h, K, k, L, N, O, P, Q, R, S, e, T, U int32
	var V, W, X, Y, Z, aa, l, n, ab, ac, o, ad, ae, af, ag, ah int32
	var ai, p, aj, ak, al, am, an, q, ao, i, ap, aq, r, ar, s, as int32
	var t, u, at, au, av, aw, ax, ay, j, az, aA, aB int32
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	g = l1
	d = l2
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	h = 0
f:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(h == k) != 0 {
		goto g
	}
	i = d
h:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 1) != 0 {
		goto i
	}
	s = c
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = A
	g = B
	d = C
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = u
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
	goto f
g:
	L = m.G1
	if L == 2 {
		goto l
	}
	e = d
m:
	T = m.G1
	U = m.G1
	if U == 2 {
		goto n
	}
	l = 0
o:
	if base.B2i32(T == 0)|base.B2i32(l == 0) != 0 {
		goto p
	}
	o = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G1
	if ao == 1 {
		t = d
		u = 0
		goto a
	}
	i = q
	goto h
l:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto m
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + p
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + p
	q = 0
	goto b
n:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto o
p:
	n = 1
	m.StepsLeft = b - 1
	ab = Fn6110(m, e, n)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == n {
		goto s
	}
	o = ab
	goto q
r:
	q = o
	goto b
i:
	m.StepsLeft = b - 1
	aq = Fn6016(m, c, g, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	ar = m.G1
	if ar == r {
		t = i
		u = r
		goto a
	}
	s = aq
	goto j
k:
	m.StepsLeft = b
	return s
}
func Fn5988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, p, K, L, e, f, N, O, P, Q, R, S int32
	var T, h, U, q, V, W, i, X, Y, r, Z, c, aa, j, k, s int32
	var ab, l, t, u, ac, v, w, x, n, o, y, ad, z, d, g, A int32
	var B, C, D, ae, af, ag, ah, ai, aj, E, ak, al, am int32
	F = m.G1
	if F == 2 {
		goto f
	}
	e = l0
	f = l1
g:
	N = m.G1
	if N == 2 {
		goto h
	}
	h = 0
i:
	U = m.G1
	q = 0
	if base.B2i32(U == q)|base.B2i32(h == q) != 0 {
		goto j
	}
	i = f
k:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	c = e
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = K
	f = L
	goto g
c:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 8
	m.StepsLeft = b
	return 0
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
	m.StepsLeft = b - 1
	V = Fn6097(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		C = f
		D = 0
		goto c
	}
	i = V
	goto k
l:
	m.StepsLeft = b - 1
	Y = Fn5959(m, e, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	Z = m.G1
	if Z == r {
		C = i
		D = r
		goto c
	}
	c = Y
	goto m
n:
	if c&1 != 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&16384 == 0 {
		goto p
	}
	l = 1
	t = j & 16744448
	if t == 0 {
		d = l
		goto a
	}
	u = c + 12
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		goto q
	}
	g = 0
b:
	A = g
r:
	if A != 0 {
		goto s
	}
	B = 6
t:
	m.StepsLeft = b
	return B
o:
	A = base.B2i32(c == 1)
	goto r
a:
	g = d
	goto b
d:
	d = 1
	goto a
e:
	o = n<<2 + x - 4
	y = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad != 0 {
		goto v
	}
	z = y - 1
	if z != 0 {
		o = o - 4
		y = z
		goto u
	}
	goto d
q:
	if t == 32768 {
		d = l
		goto a
	}
	w = int32(uint32(j)>>15) & 511
	if w == 0 {
		d = l
		goto a
	}
	x = u
	n = w
	goto e
w:
	v = 1
	if k != v {
		x = s
		n = k
		goto e
	}
	d = v
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == 0 {
		goto w
	}
	g = 0
	goto b
v:
	g = 0
	goto b
s:
	B = 0
	goto t
}
func Fn5989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, p, K, L, e, f, N, O, P, Q, R, S int32
	var T, h, U, q, V, W, i, X, Y, r, Z, c, aa, j, k, s int32
	var ab, l, t, u, ac, v, w, x, n, o, y, ad, z, d, g, A int32
	var B, C, D, ae, af, ag, ah, ai, aj, E, ak, al, am int32
	F = m.G1
	if F == 2 {
		goto f
	}
	e = l0
	f = l1
g:
	N = m.G1
	if N == 2 {
		goto h
	}
	h = 0
i:
	U = m.G1
	q = 0
	if base.B2i32(U == q)|base.B2i32(h == q) != 0 {
		goto j
	}
	i = f
k:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	c = e
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = K
	f = L
	goto g
c:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 8
	m.StepsLeft = b
	return 0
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
	m.StepsLeft = b - 1
	V = Fn6097(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		C = f
		D = 0
		goto c
	}
	i = V
	goto k
l:
	m.StepsLeft = b - 1
	Y = Fn5959(m, e, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	Z = m.G1
	if Z == r {
		C = i
		D = r
		goto c
	}
	c = Y
	goto m
n:
	if c&1 != 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&16384 == 0 {
		goto p
	}
	l = 1
	t = j & 16744448
	if t == 0 {
		d = l
		goto a
	}
	u = c + 12
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		goto q
	}
	g = 0
b:
	A = g
r:
	if A != 0 {
		goto s
	}
	B = 0
t:
	m.StepsLeft = b
	return B
o:
	A = base.B2i32(c == 1)
	goto r
a:
	g = d
	goto b
d:
	d = 1
	goto a
e:
	o = n<<2 + x - 4
	y = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad != 0 {
		goto v
	}
	z = y - 1
	if z != 0 {
		o = o - 4
		y = z
		goto u
	}
	goto d
q:
	if t == 32768 {
		d = l
		goto a
	}
	w = int32(uint32(j)>>15) & 511
	if w == 0 {
		d = l
		goto a
	}
	x = u
	n = w
	goto e
w:
	v = 1
	if k != v {
		x = s
		n = k
		goto e
	}
	d = v
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == 0 {
		goto w
	}
	g = 0
	goto b
v:
	g = 0
	goto b
s:
	B = 6
	goto t
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, q, r, s, t, b, u, v, w, x, y, z, A, e int32
	var B, f, g, h, i, C, d, D, j, k, E, F, G, H, I, J int32
	var K, l, L, N, O, P, Q int32
	n = m.G1
	if n == 2 {
		goto b
	}
	b = l0
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	e = 0
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	d = b
g:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(e == j) != 0 {
		goto h
	}
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	b = t
	goto c
k:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + l
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + l
	m.StepsLeft = c
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto e
f:
	f = 1
	if b&f != 0 {
		goto l
	}
	if b == 0 {
		goto a
	}
	if b&2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&31 != 10 {
		goto a
	}
	h = base.B2i32(g&8192 == 0)
m:
	if h != 0 {
		goto n
	}
	i = b
o:
	m.StepsLeft = c
	return i
a:
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	d = C
	goto g
l:
	h = int32(uint32(b) >> 31)
	goto m
n:
	i = f
	goto o
h:
	k = 0
	m.StepsLeft = c - 1
	Fn3992(m, d, 16829581, k)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6049(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, l, n, o, p, f, q, r, b, d, s, t, u, v, w int32
	var x, y, g, z, h, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N int32
	e = 0
	k = m.G1
	if k == 2 {
		goto b
	}
	b = l0
	d = l1
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	g = e
e:
	z = m.G1
	if z != 0 {
		goto f
	}
	h = base.B2i32(b == 0)
g:
	A = m.G1
	if A == 0 {
		goto h
	}
i:
	B = m.G1
	i = 0
	if base.B2i32(B == i)|base.B2i32(g == i) != 0 {
		goto j
	}
a:
	D = m.G1
	if D == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = q
	d = r
	goto c
l:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 8
	m.StepsLeft = c
	return 0
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto e
f:
	h = e
	goto g
h:
	if h != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn4466(m, b, d)
	a = m.M
	c = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = c
	return b
}
func Fn6054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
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
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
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
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	c = w
	j = x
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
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
	k = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn8624(m, f, 140, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, g, u, v, e, h, w, x, y, z, A, B int32
	var C, i, D, E, j, c, F, G, H, I, J, k, l, K, d, f int32
	var L, n, N, O, P, Q, R, S, T, U, V, o, W, X, Y int32
	p = m.G1
	if p == 2 {
		goto c
	}
	e = l0
	h = l1
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	i = 0
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	c = h
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	f = e
j:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(i == n) != 0 {
		goto k
	}
l:
	O = m.G1
	if O == 0 {
		goto m
	}
n:
	P = m.G1
	if P == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = u
	h = v
	goto d
q:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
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
	i = C
	goto f
g:
	E = m.G0
	j = E - 16
	m.G0 = j
	c = j
	goto h
i:
	if e != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, _consts[36]))
	if l5 == 0 {
		goto b
	}
	if l5&3 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	f = G
	goto j
b:
	switch l5 {
	case 0:
		l = 18723972
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	if l5&1 != 0 {
		goto u
	}
	k = 18725468
v:
	l = k
r:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	d = K
	goto a
t:
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	d = J
	goto a
s:
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	d = I
	goto a
u:
	k = 18723900
	goto v
k:
	m.StepsLeft = b - 1
	Fn3992(m, f, 16891955, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto q
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = c + 16
	goto p
}
func Fn6121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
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
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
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
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	c = w
	j = x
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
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
	k = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn8624(m, f, 143, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn6182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, c, v, w, x, y, j, f, g, h, z, A int32
	var B, C, D, E, F, k, G, H, l, i, n, I, J, d, K, o int32
	var L, N, p, O, P, Q, R, S, T, U, e, V, W, X int32
	q = m.G1
	if q == 2 {
		goto a
	}
	j = l0
	f = l1
	g = l2
	h = l3
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = j
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	p = d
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
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = v
	f = w
	g = x
	h = y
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
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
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
	k = F
	goto d
e:
	H = m.G0
	l = 16
	i = H - l
	m.G0 = i
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b - 1
	J = Fn8587(m, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + l
	d = base.B2i32(base.B2i32(J != 0) != 0)
	goto f
g:
	m.StepsLeft = b - 1
	L = Fn6183(m, f, g, h, d)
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
func Fn6288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, J, K, h, L, N, O, P, Q, R, S int32
	var n, T, o, p, U, q, r, V, s, d, W, t, e, X, Y, Z int32
	var aa, ab, i, ac, ad, ae, f, u, v, af, ag, ah, ai, aj, ak, al int32
	var w, am, an, x, y, ao, j, c, z, ap, aq, k, ar, A, as, at int32
	var au, av, aw, ax, ay, az, aA, l, aB, aC, aD, B, aE, C, aF, aG int32
	var aH, aI, aJ, aK, D, aL, aM, aN, aO, aP int32
	g = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	h = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	n = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = h
g:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	C = d
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
	goto c
k:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + D
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + D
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
	n = S
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 <= uint32(p) {
		goto l
	}
	q = g
m:
	r = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if 2 <= uint32(r) {
		goto n
	}
	s = g
o:
	d = q + s
	goto g
l:
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = V
	goto o
h:
	e = 0
	X = m.G1
	if X == 2 {
		goto p
	}
	f = d
	u = e
	v = e
q:
	af = m.G1
	if af == 2 {
		goto r
	}
	w = e
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	j = u
	c = v
	z = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	k = f
w:
	ar = m.G1
	A = 0
	if base.B2i32(ar == A)|base.B2i32(w == A) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aE = m.G1
	if aE == 1 {
		goto k
	}
	C = B
	goto i
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = ac
	u = ae
	v = ad
	goto q
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	B = 0
	goto a
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = al
	goto s
t:
	an = m.G0
	x = an - 16
	m.G0 = x
	y = 268369920 - f
	ao = *(*int32)(unsafe.Add(a, _consts[63]))
	j = y
	c = x
	z = base.B2i32(uint32(ao) <= uint32(y))
	goto u
v:
	if z != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn3992(m, k, 16891069, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto C
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = c + 16
	B = j<<4 | 15
	goto a
j:
	m.StepsLeft = b
	return C
}
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, q, r, h, i, c, s, t, d, j, E, F, G, k, u, H int32
	var l, v, I, w, e, x, f, g, y, J, z, n, K, A, B, L int32
	var o, C, N, D int32
	p = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	r = *(*int32)(unsafe.Add(b, uint32(p+4)))
	if r == 0 {
		x = q
		goto b
	}
	h = q
	i = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(i+12)))
	if 2 <= uint32(c) {
		goto g
	}
	if c != 1 {
		f = h
		g = i
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	d = 0
	if t == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(t+4)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j+86))))
	if E&32 != 0 {
		goto h
	}
	k = j
i:
	u = *(*int32)(unsafe.Add(b, uint32(k+8)))
	if u == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(k+24)))
	l = H
	v = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(l)))
	if l1 != I {
		goto k
	}
	e = 1
a:
	m.StepsLeft = a
	return e
c:
	if uint32(f) < 2 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if y <= 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	z = y
	n = J
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(n)))
	if l1 == K {
		goto m
	}
	A = z - 1
	if A != 0 {
		z = A
		n = n + 4
		goto l
	}
d:
	if uint32(g) < 2 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if B <= 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(g)))
	o = L
	C = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(o)))
	if l1 == N {
		goto o
	}
	D = C - 1
	if D != 0 {
		o = o + 4
		C = D
		goto n
	}
e:
	m.StepsLeft = a
	return 0
b:
	f = x
	g = 0
	goto c
g:
	s = *(*int32)(unsafe.Add(b, uint32(h+12)))
	if c != 0 {
		h = s
		i = c
		goto f
	}
	x = s
	goto b
h:
	F = *(*int32)(unsafe.Add(b, uint32(j+108)))
	G = *(*int32)(unsafe.Add(b, uint32(F+4)))
	k = G
	goto i
k:
	w = v - 1
	if w != 0 {
		l = l + 4
		v = w
		goto j
	}
	e = d
	goto a
m:
	m.StepsLeft = a
	return 1
o:
	m.StepsLeft = a
	return 1
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, d, r, s, t, c, e, f, u, v, w, x int32
	var y, z, A, h, B, i, C, j, D, k, E, F, G, H, I, J int32
	var K, g, L, N, O int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
	e = l2
	f = l3
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	h = 0
e:
	B = m.G1
	if B == 0 {
		goto f
	}
g:
	D = m.G1
	k = 0
	if base.B2i32(D == k)|base.B2i32(h == k) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 12
	q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = r
	e = t
	f = s
	goto c
i:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 12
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
	h = A
	goto e
f:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	if i&1024 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+140)))
	if i&512 != 0 {
		goto j
	}
	j = 1
k:
	if C != j {
		goto a
	}
	goto g
j:
	j = 2
	goto k
h:
	m.StepsLeft = b - 1
	Fn6376(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, A, k, f, g, h, i int32
	var B, C, D, E, F, G, H, l, I, J, n, j, o, K, L, e int32
	var N, p, O, P, q, Q, R, S, T, U, V, W, d, X, Y, Z int32
	r = m.G1
	if r == 2 {
		goto a
	}
	k = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = 0
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	e = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
		goto g
	}
	q = e
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	k = w
	f = x
	g = y
	h = z
	i = A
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
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	n = 16
	j = J - n
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + n
	e = base.B2i32(L != 0)
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn6429(m, g, h, f, i, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	q = O
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn6466(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, h, w, x, c, i, y, z, A, B, C int32
	var D, E, j, F, G, d, H, k, I, J, e, K, l, n, o, p int32
	var f, L, N, O, P, Q, R, q, S, T, U int32
	g = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	i = g
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	j = g
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = i
f:
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(j == k) != 0 {
		goto g
	}
	e = c
h:
	K = m.G1
	if K == 0 {
		goto i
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
	c = w
	i = x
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
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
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
	j = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	d = G + 0
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn6434(m, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	e = I
	goto h
i:
	l = 16
	n = (int32(uint32(e)>>(uint(l)%32)) ^ e) * -2048144789
	o = (int32(uint32(n)>>13) ^ n) * -1028477387
	p = int32(uint32(o)>>(uint(l)%32)) ^ o
	f = 1
	m.StepsLeft = b
	return (int32(uint32(p)>>(uint(f)%32))&1073741824|p&1073741823)<<(uint(f)%32) | f
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, e, g, h, j, x int32
	var i, y, z, A, B, C, D, E, F, k, l, G, H, n, I, J int32
	var K, L, N, O, P, f, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	e = l1
	g = l2
	h = 4096
b:
	if e != 0 {
		goto c
	}
	j = 16957516
d:
	x = m.G1
	if x != 0 {
		goto e
	}
	i = j
f:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto g
	}
	k = 0
h:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto i
	}
	n = d
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	e = u
	g = v
	h = w
	goto b
l:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 16
	m.StepsLeft = b
	return 0
c:
	j = e
	goto d
e:
	i = e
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
	l = 0
	m.StepsLeft = b - 1
	G = Fn6529(m, d, i, g, h, l)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto l
	}
	n = G
	goto j
k:
	m.StepsLeft = b
	return n
}
func Fn6618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, k, G, H, c, d, I, J, K, L, N, O int32
	var P, g, Q, R, S, l, h, T, n, U, V, o, W, X, Y, Z int32
	var aa, p, ab, ac, i, q, ad, ae, af, ag, ah, ai, aj, r, ak, j int32
	var al, s, t, e, u, am, an, f, ao, v, ap, aq, w, ar, as, at int32
	var au, av, aw, x, ax, ay, az, y, aA, aB, z, aC, aD, aE, aF, aG int32
	var aH, A, aI, aJ, aK int32
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	d = l1
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	g = 0
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	h = c
h:
	T = m.G1
	n = 0
	if base.B2i32(T == n)|base.B2i32(g == n) != 0 {
		goto i
	}
j:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	aB = m.G1
	if aB == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = G
	d = H
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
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
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if R != 1 {
		goto n
	}
	l = c
o:
	h = l
	goto h
n:
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = S
	goto o
i:
	m.StepsLeft = b - 1
	Fn4513(m, h)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		z = 0
		goto b
	}
	goto j
k:
	o = 0
	W = m.G1
	if W == 2 {
		goto p
	}
	i = d
	q = o
q:
	ad = m.G1
	if ad == 2 {
		goto r
	}
	r = o
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	s = i
	t = q
u:
	e = s
	u = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto w
	}
	f = u
x:
	ao = m.G1
	v = 0
	if base.B2i32(ao == v)|base.B2i32(r == v) != 0 {
		goto y
	}
z:
	aq = m.G1
	if aq == 0 {
		goto A
	}
a:
	y = 1
	aA = m.G1
	if aA == y {
		z = y
		goto b
	}
	goto l
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = ab
	q = ac
	goto q
B:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	goto a
r:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto s
t:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	al = base.B2i32(j == 0)
	if j == 0 {
		goto a
	}
	s = j
	t = al
	goto u
w:
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	f = an
	goto x
y:
	m.StepsLeft = b - 1
	Fn4513(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto B
	}
	goto z
A:
	w = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if w != 0 {
		e = w
		u = f
		goto v
	}
	goto a
m:
	m.StepsLeft = b
	return 0
}
func Fn6719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, t, R, S, u, i, T, U, V, W, X, Y int32
	var Z, v, aa, ab, j, ac, w, f, k, ad, x, g, ae, af, ag, ah int32
	var ai, d, aj, ak, al, am, an, l, h, y, n, z, ao, ap, aq, ar int32
	var as, at, au, o, av, A, p, q, r, aw, B, ax, ay, c, az, C int32
	var aA, aB, D, s, aC, E, aD, aE, F, G, H, aF, aG, aH, aI, aJ int32
	var aK, e, aL, aM, aN, I, aO, J, aP, aQ, aR, aS, aT, aU, aV, K int32
	var aW, aX, aY int32
	var aZ int64
	L = m.G1
	if L == 2 {
		goto c
	}
	u = l0
	i = l1
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	v = 0
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	f = u
	k = i
h:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(v == x) != 0 {
		goto i
	}
	J = k
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = R
	i = S
	goto d
l:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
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
	v = Z
	goto f
g:
	ab = m.G0
	j = ab - 16
	m.G0 = j
	ac = *(*int32)(unsafe.Add(a, uint32(i+20)))
	w = ac + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	f = j
	k = w
	goto h
i:
	g = 0
	ae = m.G1
	if ae == 2 {
		goto m
	}
	l = 16784350
	h = f
	y = g
	n = g
	z = g
n:
	ao = m.G1
	if ao == 2 {
		goto o
	}
	o = g
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	q = y
	r = z
r:
	aw = m.G1
	B = 0
	if base.B2i32(aw == B)|base.B2i32(o == B) != 0 {
		goto s
	}
	c = q
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	s = n
v:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aO = m.G1
	if aO == 1 {
		goto l
	}
	J = I
	goto j
m:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = aj
	h = an
	y = ak
	n = al
	z = am
	goto n
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = H
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	I = 0
	goto a
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto p
q:
	A = m.G0
	p = A - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	q = A
	r = p
	goto r
s:
	m.StepsLeft = b - 1
	ax = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		F = q
		G = n
		H = 0
		goto b
	}
	c = ax
	goto t
u:
	C = c + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aA&32 != 0 {
		goto z
	}
	D = C
A:
	s = D
	goto v
z:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aB
	goto A
w:
	m.StepsLeft = b - 1
	Fn7444(m, c, s, l, h)
	a = m.M
	b = m.StepsLeft
	E = 1
	aD = m.G1
	if aD == E {
		F = c
		G = s
		H = E
		goto b
	}
	goto x
y:
	m.G0 = r + 16
	I = c
	goto a
k:
	m.G0 = f + 16
	m.StepsLeft = b
	return J
}
func Fn6830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, f, g, k, y, z, A int32
	var B, C, D, E, l, F, G, c, d, h, H, n, o, I, J, p int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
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
	d = g
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = d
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
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	g = w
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
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	d = c + 12
	h = c
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	I = Fn6829(m, o, d, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == o {
		goto j
	}
	p = I
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn6849(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, X, Y, Z, aa, ab, i, ac, ad, ae, j, k, l, af, ag, ah int32
	var ai, aj, ak, al, n, am, F, o, an, ao, ap, aq, ar, p, as, at int32
	var au, e, G, H, av, aw, ax, ay, az, aA, aB, q, aC, aD, c, r int32
	var aE, aF, f, d, s, aG, I, aH, aI, t, aJ, g, u, aK, aL, J int32
	var aM, K, aN, L, N, O, aO, aP, aQ, aR, aS, aT, v, aU, aV, aW int32
	var P, aX, w, aY, aZ, a0, a1, a2, a3, x, a4, a5, a6, h, y, z int32
	var a7, a8, a9, ba, bb, bc, bd, A, be, Q, bf, bg, B, bh, R, bi int32
	var bj, S, T, bk, bl, bm, bn, bo, bp, C, bq, br, bs, U, bt, bu int32
	var V, W, bv, bw, bx, by, bz, bA, D, bB, bC, bD int32
	E = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	j = l0
	k = E
	l = 839950
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	n = E
h:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(n == F) != 0 {
		goto i
	}
	w = k
j:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(n == 1) != 0 {
		goto k
	}
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = ac
	k = ae
	l = ad
	goto f
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = W
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto h
i:
	o = 0
	an = m.G1
	if an == 2 {
		goto n
	}
	e = 16890075
	G = o
	H = o
o:
	av = m.G1
	if av == 2 {
		goto p
	}
	q = o
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	f = e
	d = G
	s = H
s:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(q == I) != 0 {
		goto t
	}
	t = f
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	g = t
	u = s
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	K = g
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		V = k
		W = 0
		goto a
	}
	w = P
	goto j
n:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = as
	G = au
	H = at
	goto o
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = O
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	P = 0
	goto b
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto q
r:
	aD = m.G0
	c = aD - 32
	m.G0 = c
	m.StepsLeft = b - 1
	r = Fn9839(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(aF)
	f = c + 4
	d = c
	s = r
	goto s
t:
	m.StepsLeft = b - 1
	aH = Fn7528(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		L = f
		N = s
		O = 0
		goto c
	}
	t = aH
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	g = d + 4
	u = d + 30
	goto w
x:
	m.StepsLeft = b - 1
	aL = Fn7512(m, 18725424, g, u)
	a = m.M
	b = m.StepsLeft
	J = 1
	aM = m.G1
	if aM == J {
		L = g
		N = u
		O = J
		goto c
	}
	K = aL
	goto y
z:
	m.G0 = d + 32
	P = K
	goto b
k:
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	h = w
	y = j
	z = l
B:
	a7 = m.G1
	if a7 == 2 {
		goto C
	}
	A = 0
D:
	be = m.G1
	Q = 0
	if base.B2i32(be == Q)|base.B2i32(A == Q) != 0 {
		goto E
	}
	B = h
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
J:
	U = 1
	bt = m.G1
	if bt == U {
		V = w
		W = U
		goto a
	}
	goto l
A:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h = a4
	y = a5
	z = a6
	goto B
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = T
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	goto J
C:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	A = bd
	goto D
E:
	m.StepsLeft = b - 1
	bf = Fn4031(m, h, y, z)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		S = h
		T = 0
		goto d
	}
	B = bf
	goto F
G:
	m.StepsLeft = b - 1
	Fn4121(m, B)
	a = m.M
	b = m.StepsLeft
	R = 1
	bi = m.G1
	if bi == R {
		S = B
		T = R
		goto d
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6908(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, p, q, r, s, t, c, u, v, w, x, y, z, A int32
	var f, B, C, g, h, D, i, E, F, d, G, H, j, k, I, J int32
	var K, L, N, O, l, P, Q, R, S, T int32
	var U int64
	e = 0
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
	f = e
d:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(c+12)))
	g = base.B2i32(9218868437227405311 < uint64(U&9223372036854775807))
f:
	if g != 0 {
		goto g
	}
	h = 1
h:
	if h != 0 {
		goto i
	}
	k = c
j:
	I = m.G1
	if I == 0 {
		goto k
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
l:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + l
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + l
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
	g = e
	goto f
g:
	h = B
	goto h
i:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(f == i) != 0 {
		goto m
	}
	d = c
n:
	G = m.G1
	if G != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = H
p:
	k = j
	goto j
m:
	m.StepsLeft = b - 1
	E = Fn6887(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	d = E
	goto n
o:
	j = d
	goto p
k:
	m.StepsLeft = b
	return k
}
func Fn7015(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, L, N, O, P, s, Q, t, R, S, T, U, V, W, X int32
	var u, Y, j, v, Z, d, aa, e, ab, ac, ad, ae, af, f, ag, ah int32
	var ai, w, x, y, aj, ak, al, am, an, ao, ap, k, aq, ar, l, z int32
	var as, g, h, n, at, A, au, av, c, aw, o, ax, ay, az, B, aA int32
	var aB, C, D, E, aC, aD, aE, aF, aG, aH, i, aI, aJ, aK, F, aL int32
	var G, aM, aN, aO, aP, aQ, aR, aS, H, aT, aU, aV int32
	var aW, I, J, p, aX, q float64
	var aY int64
	r = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l0
	I = float64(0)
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	u = r
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	j = t
	v = r
	p = I
i:
	Z = m.G1
	d = 0
	aa = m.G1
	if base.B2i32(v&base.B2i32(Z == d) == d)&(base.B2i32(aa == d)|base.B2i32(u == d)) != 0 {
		goto j
	}
	G = j
k:
	aM = m.G1
	if aM == 0 {
		goto l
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
	aW = *(*float64)(unsafe.Add(a, uint32(s)+4))
	t = Q
	I = aW
	goto e
m:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*float64)(unsafe.Add(a, uint32(H)+4)) = p
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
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
	u = X
	goto g
h:
	aY = *(*int64)(unsafe.Add(a, _consts[65]))
	J = base.F64_div(base.F64_convert_i64_u(aY), float64(1e+09))
	j = 2
	v = base.F64_eq(J, float64(0))
	p = J
	goto i
j:
	e = 0
	ab = m.G1
	if ab == 2 {
		goto n
	}
	q = p
	w = e
	x = e
	y = e
o:
	aj = m.G1
	if aj == 2 {
		goto p
	}
	k = e
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	g = w
	h = x
	n = y
s:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(k == A) != 0 {
		goto t
	}
	c = g
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	o = h
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
y:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
a:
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
		goto m
	}
	G = F
	goto k
n:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = *(*float64)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = aX
	w = ai
	x = ag
	y = ah
	goto o
c:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*float64)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	F = 0
	goto b
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto q
r:
	ar = m.G0
	l = ar - 16
	m.G0 = l
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	g = z
	h = as
	n = l
	goto s
t:
	m.StepsLeft = b - 1
	au = Fn4461(m, g, h, 4, 20)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		C = g
		D = h
		E = 0
		goto c
	}
	c = au
	goto u
v:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = q
	o = base.B2i32(c == 0)
	goto w
x:
	if o != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay&8 != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aA = m.G1
	if aA == B {
		C = c
		D = o
		E = B
		goto c
	}
	goto a
A:
	m.G0 = n + 16
	F = c
	goto b
l:
	m.StepsLeft = b
	return G
}
func Fn7147(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, e, h, k, l, b, n, o, z, A, B, C, D, E, F, G int32
	var d, i, p, q, r, s, t, u, j, v, H, w, x, y, f int32
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(h) <= uint32(e) {
		f = g
		goto a
	}
	k = h - e
	l = k & 7
	if uint32(e-h) <= 4294967288 {
		goto b
	}
	s = e
	t = g
c:
	u = l
	j = s
	v = t
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = H + v*997
	x = 1
	y = u - x
	if y != 0 {
		u = y
		j = j + x
		v = w
		goto d
	}
	f = w
a:
	m.StepsLeft = c
	return int32(uint32(f)>>5) + f
b:
	b = e
	n = g
	o = k & -8
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = 997
	i = z + (A+(B+(C+(D+(E+(F+(G+n*d)*d)*d)*d)*d)*d)*d)*d
	p = 8
	q = b + p
	r = o - p
	if r != 0 {
		b = q
		n = i
		o = r
		goto e
	}
	if l == 0 {
		f = i
		goto a
	}
	s = q
	t = i
	goto c
}
func Fn7148(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, F, G, H, I, t, J, K, h, i, L, N, O, P, Q int32
	var R, S, u, T, U, v, w, d, j, x, y, V, z, k, W, X int32
	var Y, Z, aa, e, ab, ac, ad, ae, l, n, o, A, af, ag, ah, ai int32
	var aj, ak, al, B, am, an, c, p, q, ao, C, r, ap, aq, ar, as int32
	var at, au, av, aw, ax, f, ay, az, aA, aB, aC, g, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, D, aM, aN, aO int32
	_ = ap
	s = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	h = l0
	i = s
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	u = s
f:
	T = m.G1
	U = m.G1
	if U != 0 {
		goto g
	}
	v = h + 68
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = v
	j = w
	x = base.B2i32(w == 0)
h:
	if x != 0 {
		goto i
	}
	y = 1
j:
	if y == 0 {
		goto a
	}
	V = m.G1
	z = 0
	if base.B2i32(V == z)|base.B2i32(u == z) != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
a:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = J
	i = K
	goto d
o:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto f
g:
	d = h
	j = i
	x = i
	goto h
i:
	y = T
	goto j
k:
	k = 0
	W = m.G1
	if W == 2 {
		goto p
	}
	l = j
	n = 3994
	o = k
	A = k
q:
	af = m.G1
	if af == 2 {
		goto r
	}
	B = k
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	p = n
	q = A
u:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(B == C) != 0 {
		goto v
	}
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto o
	}
	goto l
p:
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
	l = ab
	n = ac
	o = ad
	A = ae
	goto q
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	goto b
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	B = al
	goto s
t:
	an = m.G0
	c = an - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = c + 8
	q = c
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	ap = Fn7478(m, l, 4157, r, p, r)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto y
	}
	goto w
x:
	m.G0 = q + 16
	goto b
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if !(5 <= uint32(aE)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return
}
func Fn7247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, I, c, q, r, J, K, L int32
	var N, O, P, Q, s, R, S, T, U, d, j, k, V, t, u, W int32
	var X, Y, Z, aa, e, ab, ac, ad, ae, f, l, n, v, af, ag, ah int32
	var ai, aj, ak, al, w, am, an, o, ao, x, ap, aq, y, ar, as, at int32
	var au, av, aw, ax, g, ay, az, aA, z, aB, A, aC, aD, aE, aF, aG int32
	var aH, aI, p, aJ, aK, aL int32
	h = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	s = h
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	A = d
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = G
	q = I
	r = H
	goto c
k:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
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
	s = Q
	goto e
f:
	S = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = U
	j = T
	k = S
	goto g
h:
	u = 0
	W = m.G1
	if W == 2 {
		goto l
	}
	f = k
	l = j
	n = d
	v = u
m:
	af = m.G1
	if af == 2 {
		goto n
	}
	w = u
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	o = v
q:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(w == x) != 0 {
		goto r
	}
	y = f
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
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
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ab
	l = ac
	n = ad
	v = ae
	goto m
u:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	z = 0
	goto a
n:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = al
	goto o
p:
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	o = an
	goto q
r:
	m.StepsLeft = b - 1
	ap = Fn7526(m, o, f, l, n)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto u
	}
	y = ap
	goto s
t:
	z = y
	goto a
j:
	m.StepsLeft = b
	return A
}
func Fn7285(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 3
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == v {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn7286(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 4
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == v {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn7288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[68]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 5
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == v {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn7289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 4
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == v {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn7291(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, q, r, H, I, J int32
	var K, L, N, O, s, P, Q, R, d, j, k, S, t, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, u, v, ak, al, w, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, x, aw, y, ax, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	q = h
	r = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = c
	j = q
	k = r
g:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	ax = m.G1
	if ax == 0 {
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
	c = E
	q = G
	r = F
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
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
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
	s = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	d = c + 4
	j = R
	k = Q
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	f = k
	l = j
	n = 5
	o = d
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	y = x
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	x = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	ak = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == v {
		goto s
	}
	w = ak
	goto q
r:
	x = w
	goto a
j:
	m.StepsLeft = b
	return y
}
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, f, c, i, w, x, y int32
	var z, A, B, C, j, D, d, E, F, k, G, H, I, l, n, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	c = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D != 0 {
		goto e
	}
	d = 6
f:
	E = m.G1
	if E == 0 {
		goto g
	}
h:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(j == k) != 0 {
		goto i
	}
j:
	H = m.G1
	if H == 0 {
		goto k
	}
	l = d
l:
	n = l
m:
	J = m.G1
	if J == 0 {
		goto n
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
	c = u
	i = v
	goto b
o:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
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
	j = C
	goto d
e:
	d = i
	goto f
g:
	if l2 != 0 {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	goto h
i:
	m.StepsLeft = b - 1
	Fn7303(m, f, 4127, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto o
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I
	goto l
n:
	m.StepsLeft = b
	return n
}
func Fn7378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, p, q, r, e, s, t, u, c, d, i, v, w, x int32
	var y, z, A, B, j, C, D, f, E, k, F, G, l, H, I, J int32
	var K, L, N, O, g, P, Q, R int32
	h = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	c = l0
	d = l1
	i = h
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	j = h
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	f = i
f:
	E = m.G1
	k = 0
	if base.B2i32(E == k)|base.B2i32(j == k) != 0 {
		goto g
	}
	l = c
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = s
	d = t
	i = u
	goto b
j:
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
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = B
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	f = D
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn7497(m, f, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	l = F
	goto h
i:
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(d+4))) = 6
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn7380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, d, t, u, v, e, f, k, w, x, y int32
	var z, A, B, C, l, D, E, c, g, h, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	_ = G
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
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
	g = e
	h = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	I = m.G1
	if I == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = t
	f = u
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
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	g = c + 12
	h = c
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn7501(m, f, g)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return 0
}
func Fn7427(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, k, E, F, d, f, G, H, I, J, K int32
	var L, N, g, O, l, n, e, P, Q, R, S, T, U, V, o, W int32
	var X, Y, Z, aa, ab, ac, p, ad, ae, q, af, r, c, h, s, ag int32
	var ah, ai, aj, t, ak, al, am, an, ao, ap, aq, ar, as, at, au, u int32
	var av, aw, ax, ay, az, aA, aB, aC, i, aD, v, aE, aF, w, x, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO int32
	_, _, _, _ = af, ah, ak, ap
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	d = l0
	f = j
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	g = j
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(g == l) != 0 {
		goto g
	}
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	i = f
j:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = E
	f = F
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
	goto f
g:
	n = 16917587
	e = 0
	P = m.G1
	if P == 2 {
		goto n
	}
	o = e
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	p = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	c = o
	h = e
	s = e
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(p == t) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
b:
	aA = m.G1
	if aA == 1 {
		w = f
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto o
A:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + u
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + u
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto q
r:
	ae = m.G0
	q = ae - 32
	m.G0 = q
	af = 18725416
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	c = q
	h = r
	s = base.B2i32(r == 0)
	goto s
t:
	if s != 0 {
		goto y
	}
	if d == 6 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18081356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	ai = Fn9839(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 18081369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto u
B:
	m.StepsLeft = b - 1
	ah = Fn9668(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	goto C
v:
	m.StepsLeft = b - 1
	ak = Fn9693(m, 2, c, 4)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto A
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		goto D
	}
E:
	m.G0 = c + 32
	goto b
D:
	m.StepsLeft = b - 1
	ap = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	goto E
i:
	aC = *(*int32)(unsafe.Add(a, _consts[72]))
	i = aC
	goto j
k:
	m.StepsLeft = b - 1
	Fn4014(m, i, d, 16825294)
	a = m.M
	b = m.StepsLeft
	v = 1
	aE = m.G1
	if aE == v {
		w = i
		x = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7428(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, k, E, F, d, f, G, H, I, J, K int32
	var L, N, g, O, l, n, e, P, Q, R, S, T, U, V, o, W int32
	var X, Y, Z, aa, ab, ac, p, ad, ae, q, af, r, c, h, s, ag int32
	var ah, ai, aj, t, ak, al, am, an, ao, ap, aq, ar, as, at, au, u int32
	var av, aw, ax, ay, az, aA, aB, aC, i, aD, v, aE, aF, w, x, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO int32
	_, _, _, _ = af, ah, ak, ap
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	d = l0
	f = j
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	g = j
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(g == l) != 0 {
		goto g
	}
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	i = f
j:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = E
	f = F
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
	goto f
g:
	n = 16924938
	e = 0
	P = m.G1
	if P == 2 {
		goto n
	}
	o = e
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	p = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	c = o
	h = e
	s = e
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(p == t) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
b:
	aA = m.G1
	if aA == 1 {
		w = f
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto o
A:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + u
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + u
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto q
r:
	ae = m.G0
	q = ae - 32
	m.G0 = q
	af = 18725416
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	c = q
	h = r
	s = base.B2i32(r == 0)
	goto s
t:
	if s != 0 {
		goto y
	}
	if d == 6 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18081356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	ai = Fn9839(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 18081369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto u
B:
	m.StepsLeft = b - 1
	ah = Fn9668(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	goto C
v:
	m.StepsLeft = b - 1
	ak = Fn9693(m, 2, c, 4)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto A
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		goto D
	}
E:
	m.G0 = c + 32
	goto b
D:
	m.StepsLeft = b - 1
	ap = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	goto E
i:
	aC = *(*int32)(unsafe.Add(a, _consts[73]))
	i = aC
	goto j
k:
	m.StepsLeft = b - 1
	Fn4014(m, i, d, 16840029)
	a = m.M
	b = m.StepsLeft
	v = 1
	aE = m.G1
	if aE == v {
		w = i
		x = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7429(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, k, E, F, d, f, G, H, I, J, K int32
	var L, N, g, O, l, n, e, P, Q, R, S, T, U, V, o, W int32
	var X, Y, Z, aa, ab, ac, p, ad, ae, q, af, r, c, h, s, ag int32
	var ah, ai, aj, t, ak, al, am, an, ao, ap, aq, ar, as, at, au, u int32
	var av, aw, ax, ay, az, aA, aB, aC, i, aD, v, aE, aF, w, x, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO int32
	_, _, _, _ = af, ah, ak, ap
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	d = l0
	f = j
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	g = j
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(g == l) != 0 {
		goto g
	}
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	i = f
j:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = E
	f = F
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
	goto f
g:
	n = 16915399
	e = 0
	P = m.G1
	if P == 2 {
		goto n
	}
	o = e
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	p = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	c = o
	h = e
	s = e
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(p == t) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
b:
	aA = m.G1
	if aA == 1 {
		w = f
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto o
A:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + u
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + u
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto q
r:
	ae = m.G0
	q = ae - 32
	m.G0 = q
	af = 18725416
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	c = q
	h = r
	s = base.B2i32(r == 0)
	goto s
t:
	if s != 0 {
		goto y
	}
	if d == 6 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18081356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	ai = Fn9839(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 18081369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto u
B:
	m.StepsLeft = b - 1
	ah = Fn9668(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	goto C
v:
	m.StepsLeft = b - 1
	ak = Fn9693(m, 2, c, 4)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto A
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		goto D
	}
E:
	m.G0 = c + 32
	goto b
D:
	m.StepsLeft = b - 1
	ap = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	goto E
i:
	aC = *(*int32)(unsafe.Add(a, _consts[74]))
	i = aC
	goto j
k:
	m.StepsLeft = b - 1
	Fn4014(m, i, d, 16794044)
	a = m.M
	b = m.StepsLeft
	v = 1
	aE = m.G1
	if aE == v {
		w = i
		x = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7430(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, k, E, F, d, f, G, H, I, J, K int32
	var L, N, g, O, l, n, e, P, Q, R, S, T, U, V, o, W int32
	var X, Y, Z, aa, ab, ac, p, ad, ae, q, af, r, c, h, s, ag int32
	var ah, ai, aj, t, ak, al, am, an, ao, ap, aq, ar, as, at, au, u int32
	var av, aw, ax, ay, az, aA, aB, aC, i, aD, v, aE, aF, w, x, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO int32
	_, _, _, _ = af, ah, ak, ap
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	d = l0
	f = j
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	g = j
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(g == l) != 0 {
		goto g
	}
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	i = f
j:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = E
	f = F
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
	goto f
g:
	n = 16915828
	e = 0
	P = m.G1
	if P == 2 {
		goto n
	}
	o = e
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	p = e
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	c = o
	h = e
	s = e
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(p == t) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
b:
	aA = m.G1
	if aA == 1 {
		w = f
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto o
A:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + u
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + u
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto q
r:
	ae = m.G0
	q = ae - 32
	m.G0 = q
	af = 18725416
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	c = q
	h = r
	s = base.B2i32(r == 0)
	goto s
t:
	if s != 0 {
		goto y
	}
	if d == 6 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18081356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	ai = Fn9839(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 18081369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto u
B:
	m.StepsLeft = b - 1
	ah = Fn9668(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	goto C
v:
	m.StepsLeft = b - 1
	ak = Fn9693(m, 2, c, 4)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto A
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		goto D
	}
E:
	m.G0 = c + 32
	goto b
D:
	m.StepsLeft = b - 1
	ap = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	goto E
i:
	aC = *(*int32)(unsafe.Add(a, _consts[75]))
	i = aC
	goto j
k:
	m.StepsLeft = b - 1
	Fn4014(m, i, d, 16896931)
	a = m.M
	b = m.StepsLeft
	v = 1
	aE = m.G1
	if aE == v {
		w = i
		x = v
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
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
	o = c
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
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn7439(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, W, X, Y, k, Z, aa, ab, ac, u, v, g, E, ad int32
	var ae, af, ag, ah, ai, aj, F, ak, al, w, x, am, G, l, an, ao int32
	var ap, aq, ar, e, as, at, au, av, aw, ax, c, y, z, H, I, A int32
	var ay, az, aA, aB, aC, aD, aE, h, aF, J, K, B, i, aG, L, aH int32
	var aI, d, aJ, j, aK, aL, aM, aN, aO, N, aP, O, P, aQ, Q, aR int32
	var aS, R, n, aT, aU, aV, o, aW, aX, aY, C, aZ, a0, a1, p, q int32
	var r, s, a2, a3, a4, a5, a6, a7, f, a8, a9, ba, S, bb, T, bc int32
	var bd, be, bf, bg, bh, bi, t, bj, bk, bl int32
	D = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	u = l0
	v = l1
	g = l2
	E = D
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	F = D
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	x = E
i:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(F == G) != 0 {
		goto j
	}
	T = g
k:
	bc = m.G1
	if bc == 0 {
		goto l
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
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = Z
	v = aa
	g = ab
	E = ac
	goto e
m:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	F = aj
	goto g
h:
	al = m.G0
	w = al - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	x = w
	goto i
j:
	l = 0
	an = m.G1
	if an == 2 {
		goto n
	}
	c = u
	y = v
	z = g
	H = l
	I = l
	A = l
o:
	ay = m.G1
	if ay == 2 {
		goto p
	}
	h = l
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = H
	i = I
s:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(h == L) != 0 {
		goto t
	}
	d = B
u:
	aJ = m.G1
	if aJ != 0 {
		goto v
	}
	j = base.B2i32(c == 0)
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	O = c
A:
	P = O
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	n = P
D:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	o = n
b:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	C = o
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		goto m
	}
	T = S
	goto k
n:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	y = ax
	z = at
	H = au
	I = av
	A = aw
	goto o
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = s
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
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
	h = aE
	goto q
r:
	J = m.G0
	K = J - 16
	m.G0 = K
	B = J
	i = K
	goto s
t:
	m.StepsLeft = b - 1
	aH = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		p = c
		q = B
		r = A
		s = 0
		goto a
	}
	d = aH
	goto u
v:
	j = A
	goto w
x:
	if j != 0 {
		P = c
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL != 1 {
		o = c
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn3564(m, c)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		o = c
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	aO = Fn3597(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aP = m.G1
	if aP == N {
		p = c
		q = d
		r = j
		s = N
		goto a
	}
	O = aO
	goto A
C:
	Q = d + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aR&32 != 0 {
		goto M
	}
	R = Q
N:
	n = R
	goto D
M:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aS
	goto N
E:
	m.StepsLeft = b - 1
	Fn7444(m, d, n, y, z)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = n
		q = d
		r = j
		s = 2
		goto a
	}
	goto F
G:
	m.G0 = i + 16
	S = d
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[76]))
	C = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16816847, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		p = C
		q = d
		r = j
		s = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = x + 16
	m.StepsLeft = b
	return T
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, g, e, j, x, y int32
	var z, A, B, C, D, k, E, F, G, h, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	j = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = e
	i = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	g = u
	e = v
	j = w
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
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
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
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G
	i = F
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, g, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn7542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	H = *(*int32)(unsafe.Add(a, _consts[46]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn7526(m, h, d, g, i)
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
func Fn7543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	H = *(*int32)(unsafe.Add(a, _consts[46]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn7526(m, h, d, g, i)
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
func Fn7544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	G = *(*int32)(unsafe.Add(a, _consts[78]))
	H = *(*int32)(unsafe.Add(a, _consts[46]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn7526(m, h, d, g, i)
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
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, c, t, u, v, w, d, f, g, j, x int32
	var y, z, A, B, C, D, k, E, F, h, G, l, H, I, n, J int32
	var K, L, N, O, P, Q, e, R, S, T int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	f = l1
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
	h = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	f = u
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
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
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
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn7526(m, h, d, f, g)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, d, g, e, k, z int32
	var A, B, C, D, E, F, l, G, H, I, n, h, i, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, f, U, V, W int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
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
	h = e
	i = k
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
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
	e = x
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
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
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
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[46]))
	if e == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+68)))
	n = I & 16777215
l:
	h = n
	i = H
	goto f
k:
	n = 0
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn7551(m, i, d, g, h)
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
func Fn7567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, n, ai, aj, ak, c, o, C, al, am, an int32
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
	o = l
	C = l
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = ai
	o = ak
	C = aj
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
	aO = *(*int32)(unsafe.Add(a, _consts[79]))
	i = aO
	goto z
A:
	if i != 0 {
		k = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if !(0 <= v) {
		x = v
		j = 0
		goto B
	}
	U = v & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if U < aQ {
		goto I
	}
	w = 0
J:
	*(*int32)(unsafe.Add(a, _consts[79])) = w
	z = w
	goto d
I:
	aR = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[32])))
	w = aR
	goto J
C:
	m.StepsLeft = b - 1
	aT = Fn3613(m)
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
	aW = *(*int32)(unsafe.Add(a, _consts[31]))
	if aW <= W {
		k = 0
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[32])))
	X = aX
	goto F
G:
	z = k
	goto d
n:
	m.StepsLeft = b - 1
	ba = Fn7566(m, c, t, A)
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
func Fn7571(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, b, k, D, E, F, G, H int32
	var I, J, l, K, L, f, N, n, d, e, O, o, g, P, p, q int32
	var h, Q, r, s, R, S, t, u, T, U, V, W, X, Y, Z, v int32
	var aa, ab, ac int32
	i = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	b = l0
	k = i
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	l = i
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	f = k
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	h = f
j:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(l == r) != 0 {
		goto k
	}
	t = b
l:
	u = t
m:
	T = m.G1
	if T == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	goto d
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	m.StepsLeft = c
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	l = J
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	f = base.B2i32(L&18432 == 2048)
	goto h
i:
	if f != 0 {
		u = b
		goto m
	}
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	d = b + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if O&8220 != 0 {
		goto q
	}
	p = e
r:
	q = p
s:
	h = q
	goto j
b:
	switch b {
	case 0:
		d = 18723972
		goto a
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if b&1 != 0 {
		goto v
	}
	n = 18725468
w:
	d = n
	goto a
u:
	d = 18723968
	goto a
t:
	d = 18723964
	goto a
v:
	n = 18723900
	goto w
p:
	q = 0
	goto s
q:
	o = e
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o+20)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if P&8220 != 0 {
		o = g
		goto x
	}
	p = g
	goto r
k:
	s = 1
	m.StepsLeft = c - 1
	R = Fn7531(m, h, b, s)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == s {
		goto o
	}
	t = R
	goto l
n:
	m.StepsLeft = c
	return u
}
func Fn7580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, av, aw, ax, ay, az, A, aA, aB, aC, c, B, P, aD, aE, aF int32
	var aG, aH, aI, aJ, C, aK, aL, p, aM, q, aN, Q, r, aO, D, d int32
	var R, S, T, U, E, V, W, X, F, Y, Z, aP, g, aa, s, aQ int32
	var ab, h, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, t, ac, ad int32
	var ae, af, a1, a2, a3, a4, a5, a6, a7, u, a8, a9, ag, ah, ai, G int32
	var ba, bb, j, k, l, v, bc, aj, w, bd, ak, be, bf, n, bg, al int32
	var e, am, bh, an, x, bi, bj, ao, bk, f, bl, H, bm, ap, bn, bo int32
	var I, bp, bq, aq, br, J, K, L, N, bs, bt, bu, bv, bw, bx, o int32
	var by, bz, bA, ar, bB, y, bC, bD, as, bE, bF, at, au, bG, bH, bI int32
	var bJ, bK, bL, O, bM, bN, bO int32
	_ = bD
	z = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	B = z
	P = z
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	C = z
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	s = P
k:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(C == ab) != 0 {
		goto l
	}
	y = B
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(C == 1) != 0 {
		goto n
	}
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aA
	B = aC
	P = aB
	goto g
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = au
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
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
	C = aJ
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 0 {
		goto q
	}
	p = c + 1
	if p&3 == 0 {
		d = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		g = p
		goto b
	}
	q = c + 2
	if q&3 == 0 {
		d = q
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN == 0 {
		g = q
		goto b
	}
	Q = 3
	r = c + Q
	if r&Q == 0 {
		d = r
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		g = r
		goto b
	}
	D = c + 4
	if D&3 != 0 {
		g = D
		goto b
	}
	d = D
a:
	R = d - 5
	S = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	E = S + T
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = E
		goto r
	}
	X = U
	F = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aP != 0 {
		X = Z
		F = F + Y
		goto s
	}
	g = Z
b:
	aa = g - c
t:
	s = aa
	goto k
q:
	aa = 0
	goto t
l:
	h = 0
	aR = m.G1
	if aR == 2 {
		goto u
	}
	t = s
	ac = h
	ad = h
	ae = h
	af = h
v:
	a1 = m.G1
	if a1 == 2 {
		goto w
	}
	u = h
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	j = ac
	k = ad
	l = ae
	v = af
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	w = t
B:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(u == ak) != 0 {
		goto C
	}
	n = j
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	e = w
	am = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	x = am
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	f = x
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	H = k
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
	I = e
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
P:
	aq = f
Q:
	br = m.G1
	if br == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		at = B
		au = 0
		goto d
	}
	y = ar
	goto m
u:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = aW
	ac = a0
	ad = aX
	ae = aY
	af = aZ
	goto v
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = N
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ar = 0
	goto e
w:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto x
y:
	a9 = m.G0
	ag = a9 - 16
	m.G0 = ag
	ah = t + 17
	ai = 24
	if uint32(ai) < uint32(ah) {
		goto S
	}
	G = ai
T:
	m.StepsLeft = b - 1
	ba = Fn4578(m, G)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	j = base.B2i32(ba == 0)
	k = G
	l = ag
	v = bb
	goto z
S:
	G = ah
	goto T
A:
	if j != 0 {
		e = t
		am = j
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	w = aj
	goto B
C:
	m.StepsLeft = b - 1
	be = Fn4461(m, w, v, 5, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		J = w
		K = j
		L = k
		N = 0
		goto c
	}
	n = be
	goto D
E:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(n+16))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(n+12))) = al
	aq = n
	goto Q
G:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	x = an
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn4461(m, x, v, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		J = e
		K = x
		L = k
		N = ao
		goto c
	}
	f = bj
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	H = f + 16
	goto L
M:
	ap = 1
	m.StepsLeft = b - 1
	bn = Fn4616(m, e, ap)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ap {
		J = e
		K = f
		L = H
		N = 2
		goto c
	}
	I = bn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bq)
	goto P
R:
	m.G0 = l + 16
	ar = aq
	goto e
n:
	m.StepsLeft = b - 1
	bD = Fn7564(m, y, c, s)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		at = y
		au = as
		goto d
	}
	goto o
p:
	m.StepsLeft = b
	return y
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, f, t, u, v, c, g, d, w, x, y, z int32
	var A, B, C, h, D, j, E, F, e, G, k, H, I, l, n, J int32
	var K, L, N, O, P, i, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
	g = l1
	d = l2
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	h = 0
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(h == j) != 0 {
		goto f
	}
	e = d
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(h == 1) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = t
	g = u
	d = v
	goto c
a:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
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
	m.StepsLeft = b - 1
	E = Fn7621(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = d
		n = 0
		goto a
	}
	e = E
	goto g
h:
	m.StepsLeft = b - 1
	Fn7607(m, e, c)
	a = m.M
	b = m.StepsLeft
	k = 1
	H = m.G1
	if H == k {
		l = e
		n = k
		goto a
	}
	goto i
j:
	m.StepsLeft = b
	return e
}
func Fn7629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, c, u, v, w, x, d, g, h, e, y, z int32
	var A, B, C, D, E, j, F, G, k, i, H, l, n, I, J, o int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	h = l2
	e = l3
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	j = 0
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = e
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(j == l) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	h = w
	e = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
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
	j = E
	goto d
e:
	if e == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+68)))
	k = G & 16777215
l:
	i = k
	goto f
k:
	k = 0
	goto l
g:
	n = 0
	m.StepsLeft = b - 1
	I = Fn7630(m, d, g, h, i, n)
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
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, e int32
	var A, f, B, C, g, h, D, E, F, d, G, i, j, H, I, J int32
	var K, L, N, O, k, P, Q, R, S, T int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	e = 0
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	h = l1
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	d = c
h:
	G = m.G1
	i = 0
	if base.B2i32(G == i)|base.B2i32(e == i) != 0 {
		goto i
	}
j:
	I = m.G1
	if I == 0 {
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
	c = s
	goto b
m:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + k
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + k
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
	e = z
	goto d
e:
	f = c + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if B&32 != 0 {
		goto n
	}
	g = f
o:
	h = base.B2i32(g != l1)
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	g = C
	goto o
g:
	if h == 0 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	d = F
	goto h
p:
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l2 == E {
		goto l
	}
	goto q
i:
	j = 0
	m.StepsLeft = b - 1
	Fn3992(m, d, 16901538, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto m
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7673(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, r, K, L, d, h, N, O, P, Q, R int32
	var S, T, i, U, f, V, j, e, W, k, s, X, Y, l, t, Z int32
	var aa, n, u, ab, ac, v, g, ad, o, w, c, ae, x, af, ag, p int32
	var ah, y, ai, aj, z, ak, A, B, al, C, D, am, an, ao, ap, aq int32
	var ar, E, as, at, au int32
	q = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	d = l0
	h = q
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	i = q
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	c = d
i:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(i == x) != 0 {
		goto j
	}
	p = h
k:
	ah = m.G1
	if p != 0 {
		goto l
	}
	y = 1
m:
	if y != 0 {
		goto n
	}
	B = c
o:
	al = m.G1
	if al == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = K
	h = L
	goto e
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto g
h:
	f = 0
	V = m.G0
	j = V - 16
	if 174 < uint32(d) {
		goto q
	}
	e = d
r:
	if e == 0 {
		o = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(W) <= uint32(e) {
		o = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	s = k + 20
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if X&1 == 0 {
		goto s
	}
	l = s
t:
	t = int32(uint32(e) >> 9)
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Z) <= uint32(t) {
		g = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = *(*int32)(unsafe.Add(a, uint32(aa+t<<2)))
	if n == 0 {
		g = f
		goto c
	}
	u = n + 20
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if ab&1 != 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ac
v:
	g = v + e&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	if g == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = ad
b:
	w = o
x:
	c = w
	goto i
q:
	e = int32(uint32(d) >> 4)
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	l = Y
	goto t
u:
	v = u
	goto v
w:
	w = 0
	goto x
j:
	m.StepsLeft = b - 1
	af = Fn7671(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = h
		D = 0
		goto a
	}
	p = af
	goto k
l:
	y = ah
	goto m
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	A = c
z:
	B = A
	goto o
y:
	m.StepsLeft = b - 1
	aj = Fn7658(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		C = p
		D = z
		goto a
	}
	A = aj
	goto z
p:
	m.StepsLeft = b
	return B
}
func Fn7684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, h, u, v, d, i, w, x, y, z, A int32
	var B, C, j, D, k, e, c, f, l, E, F, n, G, H, I, J int32
	var K, L, N, O, o, P, Q, R int32
	g = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	d = l0
	i = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	j = g
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	c = d
	f = i
	l = g
g:
	E = m.G1
	if E == 0 {
		goto h
	}
i:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(j == n) != 0 {
		goto j
	}
a:
	H = m.G1
	if H == 0 {
		goto k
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
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = u
	i = v
	goto c
l:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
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
	j = C
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = e
	c = e
	f = k
	l = base.B2i32(e == 0)
	goto g
h:
	if l != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4466(m, f, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn7809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, n int32
	var al, f, am, o, an, ao, z, h, ap, p, A, aq, ar, q, B, as int32
	var at, r, C, au, av, D, i, aw, s, t, j, ax, E, F, ay, az int32
	var e, aA, G, H, aB, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, g int32
	var I, J, aK, aL, aM, aN, aO, aP, aQ, K, aR, L, aS, k, l, aT int32
	var N, w, aU, aV, d, aW, x, O, aX, P, Q, aY, aZ, a0, a1, a2 int32
	var a3, y, a4, a5, a6, R, S, a7, T, a8, U, V, a9, ba, bb, bc int32
	var bd, W, be, bf, bg, bh, bi int32
	X = m.G1
	if X == 2 {
		goto g
	}
	c = l0
h:
	ae = m.G1
	if ae == 2 {
		goto i
	}
	n = 0
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	j = c
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(n == E) != 0 {
		goto m
	}
	e = j
n:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)&base.B2i32(G <= e+1073741824) != 0 {
		goto o
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	T = e
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto h
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + W
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = U
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + W
	m.StepsLeft = b
	return 0
i:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto j
k:
	f = 0
	am = m.G0
	o = am - 16
	if c == f {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 20 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = ao
c:
	j = t
	goto l
a:
	if 44799 < uint32(c) {
		goto s
	}
	z = 8
t:
	h = int32(uint32(c) >> (uint(z) % 32))
	if h == 0 {
		s = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ap) <= uint32(h) {
		s = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	A = p + 20
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if aq&1 == 0 {
		goto u
	}
	q = A
v:
	B = int32(uint32(h) >> 9)
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(as) <= uint32(B) {
		i = f
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = *(*int32)(unsafe.Add(a, uint32(at+B<<2)))
	if r == 0 {
		i = f
		goto e
	}
	C = r + 20
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if au&1 != 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	D = av
x:
	i = D + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	if i == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	s = aw
d:
	t = s
	goto c
s:
	z = 12
	goto t
u:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	q = ar
	goto v
w:
	D = C
	goto x
y:
	t = 0
	goto c
m:
	F = 0
	m.StepsLeft = b - 1
	ay = Fn7600(m, j, F)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		U = j
		V = F
		goto b
	}
	e = ay
	goto n
o:
	H = 1
	m.StepsLeft = b
	return e<<(uint(H)%32) | H
p:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto z
	}
	g = e
	I = u
	J = u
A:
	aK = m.G1
	if aK == 2 {
		goto B
	}
	K = u
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	k = I
	l = J
E:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(K == N) != 0 {
		goto F
	}
	d = k
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = 1
	a7 = m.G1
	if a7 == S {
		U = e
		V = S
		goto b
	}
	T = R
	goto q
z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = aH
	I = aI
	J = aJ
	goto A
I:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	R = 0
	goto f
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	K = aQ
	goto C
D:
	L = g >> 31
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aS
	l = L ^ g - L
	goto E
F:
	w = 1
	m.StepsLeft = b - 1
	aU = Fn3251(m, k, w, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == w {
		goto I
	}
	d = aU
	goto G
H:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16384 != 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = l
	P = x
	Q = 1
K:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Q
	if g < 0 {
		goto L
	}
M:
	R = d
	goto f
J:
	O = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	P = O
	Q = l
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = P & -8193
	goto M
r:
	m.StepsLeft = b
	return T
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	R = Q
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn7732(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn7512(m, 18690632, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	R = Q
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn7733(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn7512(m, 18690632, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	R = Q
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn7734(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn7512(m, 18690632, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn7814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	R = Q
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn7735(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn7512(m, 18690632, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn7895(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, e, L, N, O, P, Q, R, S, p int32
	var T, q, U, f, r, g, V, s, j, W, X, Y, Z, aa, k, ab int32
	var ac, ad, d, t, u, ae, af, ag, ah, ai, aj, ak, v, al, w, am int32
	var h, i, an, x, l, ao, ap, c, aq, n, y, ar, z, A, as, at int32
	var au, av, aw, ax, o, ay, az, aA, B, aB, C, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM int32
	E = m.G1
	if E == 2 {
		goto b
	}
	e = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	g = e
g:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto h
	}
	C = g
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto c
k:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + D
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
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
	p = S
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&1040384 != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = U
m:
	if 0 <= f+1073741824 {
		goto n
	}
	g = f
	goto g
l:
	f = int32(uint32(q)>>13) & 127
	goto m
n:
	r = 1
	m.StepsLeft = b
	return f<<(uint(r)%32) | r
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto o
	}
	d = g
	t = j
	u = j
p:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	v = j
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	h = t
	i = u
t:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(v == x) != 0 {
		goto u
	}
	c = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto k
	}
	C = B
	goto i
o:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ab
	t = ac
	u = ad
	goto p
x:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	B = 0
	goto a
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto r
s:
	w = d >> 31
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	h = am
	i = w ^ d - w
	goto t
u:
	l = 1
	m.StepsLeft = b - 1
	ao = Fn3251(m, h, l, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == l {
		goto x
	}
	c = ao
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&16384 != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	z = n
	A = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto A
	}
B:
	B = c
	goto a
y:
	y = n&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = i
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto B
j:
	m.StepsLeft = b
	return C
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, e, L, N, O, P, Q, R, S, p int32
	var T, q, U, f, r, g, V, s, j, W, X, Y, Z, aa, k, ab int32
	var ac, ad, d, t, u, ae, af, ag, ah, ai, aj, ak, v, al, w, am int32
	var h, i, an, x, l, ao, ap, c, aq, n, y, ar, z, A, as, at int32
	var au, av, aw, ax, o, ay, az, aA, B, aB, C, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM int32
	E = m.G1
	if E == 2 {
		goto b
	}
	e = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	p = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	g = e
g:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto h
	}
	C = g
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto c
k:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + D
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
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
	p = S
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&1040384 != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = U
m:
	if 0 <= f+1073741824 {
		goto n
	}
	g = f
	goto g
l:
	f = int32(uint32(q)>>13) & 127
	goto m
n:
	r = 1
	m.StepsLeft = b
	return f<<(uint(r)%32) | r
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto o
	}
	d = g
	t = j
	u = j
p:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	v = j
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	h = t
	i = u
t:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(v == x) != 0 {
		goto u
	}
	c = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto k
	}
	C = B
	goto i
o:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ab
	t = ac
	u = ad
	goto p
x:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	B = 0
	goto a
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto r
s:
	w = d >> 31
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	h = am
	i = w ^ d - w
	goto t
u:
	l = 1
	m.StepsLeft = b - 1
	ao = Fn3251(m, h, l, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == l {
		goto x
	}
	c = ao
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&16384 != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	z = n
	A = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto A
	}
B:
	B = c
	goto a
y:
	y = n&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = i
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto B
j:
	m.StepsLeft = b
	return C
}
func Fn8001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, r, T, U, h, i, V, W, X, Y, Z, aa int32
	var ab, s, ac, t, ad, u, ae, k, l, af, v, d, ag, ah, ai, aj int32
	var ak, e, al, am, an, ao, ap, aq, c, f, w, x, y, z, ar, as int32
	var at, au, av, aw, ax, A, ay, B, az, aA, C, D, E, aB, aC, F int32
	var aD, n, o, p, j, G, aE, aF, H, aG, aH, I, aI, aJ, J, q int32
	var aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT, K, aU, L, aV, aW int32
	var aX, aY, aZ, a0, a1, N, a2, a3, a4 int32
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	i = l1
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	s = 0
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	k = h
	l = i
h:
	af = m.G1
	v = 0
	if base.B2i32(af == v)|base.B2i32(s == v) != 0 {
		goto i
	}
	L = k
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = T
	i = U
	goto d
l:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto f
g:
	if i&1 != 0 {
		goto m
	}
	t = i + 16
n:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if h&1 != 0 {
		goto o
	}
	u = h + 16
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	k = ae
	l = ad
	goto h
m:
	t = i&-2 + 4
	goto n
o:
	u = h&-2 + 4
	goto p
i:
	d = 0
	ag = m.G1
	if ag == 2 {
		goto q
	}
	c = k
	f = l
	w = d
	x = d
	y = d
	z = d
r:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	A = d
t:
	ay = m.G1
	if ay != 0 {
		goto u
	}
	B = c + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if az&32 != 0 {
		goto v
	}
	C = B
w:
	D = f + 16
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aB&32 != 0 {
		goto x
	}
	F = D
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = E
	o = C
	p = F
	j = 1
	G = base.B2i32(E != aD)
z:
	aE = m.G1
	if G&base.B2i32(aE == 0) != 0 {
		q = j
		goto a
	}
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(A == H) != 0 {
		goto A
	}
	I = c
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	J = j
D:
	q = J
a:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = m.G1
	if aU == 1 {
		goto l
	}
	L = K
	goto j
q:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = al
	f = am
	w = aq
	x = an
	y = ao
	z = ap
	goto r
F:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	K = 0
	goto b
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	A = ax
	goto t
u:
	n = w
	o = x
	p = y
	j = z
	G = d
	goto z
v:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aA
	goto w
x:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	F = aC
	goto y
A:
	m.StepsLeft = b - 1
	aG = Fn7638(m, c, f)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto F
	}
	I = aG
	goto B
C:
	if I == 0 {
		q = j
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn9656(m, o, p, n)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(aJ != 0)
	goto D
E:
	K = q
	goto b
k:
	m.StepsLeft = b
	return base.B2i32(L == 0)
}
func Fn8014(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, E, F, G, H, s, I, J, g, h, K, L, N, O, P int32
	var Q, R, S, t, i, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var j, k, e, u, v, ad, ae, af, ag, ah, ai, aj, w, ak, al, l int32
	var x, am, an, ao, n, o, ap, y, aq, ar, z, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, A, aC, f, aD, B, aE, aF, p, q, aG int32
	var aH, aI, aJ, aK, aL, C, aM, aN, aO int32
	r = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	h = r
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
	f = h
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
	g = I
	h = J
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
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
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
	i = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	j = g
	k = 24
	e = 18083456
	u = i
	v = i
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	w = i
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	n = u
	o = v
o:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(w == y) != 0 {
		goto p
	}
	z = e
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
	f = A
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
	j = Y
	k = Z
	e = aa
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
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
	l = al - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	am = *(*int32)(unsafe.Add(a, uint32(x+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	n = ao
	o = l
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn4473(m, n, j, k, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	z = aq
	goto q
r:
	m.G0 = o + 16
	A = z
	goto a
h:
	B = f + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aE&1 == 0 {
		goto t
	}
	p = B
u:
	q = p + 16
	*(*int32)(unsafe.Add(a, uint32(p+20))) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = q
	m.StepsLeft = b
	return f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	p = aF
	goto u
}
func Fn8081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, g, u, v, c, h, w, x, y, z, A int32
	var B, C, i, D, E, j, F, k, e, l, G, H, f, I, n, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	h = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = d
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	e = h
	l = d
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	f = c
i:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(i == n) != 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	h = v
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
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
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
	i = C
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F | 2
	k = *(*int32)(unsafe.Add(a, uint32(c+192)))
	e = k
	l = base.B2i32(k == 0)
	goto g
h:
	if l != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+196)))
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto a
	goto a
}
func Fn8123(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, u, c, h, v, w, x, y, z int32
	var A, B, i, C, D, E, j, F, k, G, d, e, H, l, I, J int32
	var K, L, N, O, P, n, Q, R, S int32
	f = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
	h = f
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	i = f
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	d = c
	e = h
g:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(i == l) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
	h = u
	goto c
i:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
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
	i = B
	goto e
f:
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	if D <= 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F | 8
	k = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+196)))
	d = G
	e = k
	goto g
h:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn8125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, c, B, C, D, E, d, g, h, o, F int32
	var G, H, I, J, K, L, p, N, O, i, e, P, j, q, Q, r int32
	var s, R, S, t, k, T, u, l, U, V, v, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af int32
	n = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	d = l0
	g = l1
	h = l2
	o = n
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = n
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	k = o
f:
	T = m.G1
	u = 0
	if base.B2i32(T == u)|base.B2i32(p == u) != 0 {
		goto g
	}
	v = d
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = B
	g = C
	h = D
	o = E
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = l
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
	m.StepsLeft = b
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = L
	goto d
e:
	O = m.G0
	i = O - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	P = *(*int32)(unsafe.Add(a, uint32(e+8)))
	j = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q = Fn8604(m, j)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto l
	}
m:
	s = j + 28
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(s) < uint32(R+S<<2) {
		j = s
		goto k
	}
	t = 0
n:
	m.G0 = i + 16
	k = t
	goto f
l:
	Q = *(*int32)(unsafe.Add(a, uint32(q+8)))
	r = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	if r != 0 {
		t = r
		goto n
	}
	goto m
g:
	l = 0
	m.StepsLeft = b - 1
	U = Fn8126(m, d, g, l, h, l, k)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	v = U
	goto h
i:
	m.StepsLeft = b
	return v
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, w, i, c, j, x, y, z, A int32
	var B, C, D, k, E, F, G, H, d, f, g, I, l, n, J, K int32
	var o, L, N, O, P, Q, R, S, h, T, U, V int32
	p = m.G1
	if p == 2 {
		goto a
	}
	i = l0
	c = l1
	j = l2
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = i
	f = c
	g = j
f:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(k == l) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = u
	c = v
	j = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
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
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	d = F
	f = H
	g = G
	goto f
g:
	n = 0
	m.StepsLeft = b - 1
	J = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, g, n)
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
func Fn8136(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, h, i, w, x, y, z, A int32
	var B, C, j, D, E, d, k, F, G, e, c, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, o, S, T, U int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	h = l0
	i = f
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = f
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	e = h
	c = i
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(j == l) != 0 {
		goto g
	}
	n = c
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
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	i = v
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
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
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
	j = C
	goto d
e:
	E = m.G0
	d = E - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	F = *(*int32)(unsafe.Add(a, uint32(k+28)))
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	e = d
	c = G
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn8114(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, aF, aG, aH, aI, L, aJ, aK, aL, v, w, N, aM, aN, aO, aP int32
	var aQ, aR, aS, O, aT, ae, P, aU, aV, aW, aX, aY, Q, aZ, a0, a1 int32
	var c, af, ag, a2, a3, a4, a5, a6, a7, a8, k, a9, ba, ah, R, l int32
	var bb, bc, ai, aj, ak, x, bd, al, be, bf, S, bg, h, am, bh, an int32
	var bi, g, n, bj, bk, ao, bl, y, bm, T, z, bn, bo, bp, ap, U int32
	var aq, bq, V, ar, br, bs, W, bt, bu, bv, A, B, C, bw, bx, by int32
	var bz, bA, bB, X, bC, bD, bE, as, bF, Y, bG, Z, bH, bI, bJ, bK int32
	var bL, o, bM, bN, bO, bP, bQ, d, p, e, at, i, bR, bS, bT, bU int32
	var bV, bW, bX, q, bY, r, bZ, b0, aa, ab, b1, au, b2, b3, j, b4 int32
	var av, b5, f, s, b6, b7, b8, aw, b9, ca, ax, cb, ac, cc, cd, D int32
	var ce, cf, cg, ay, az, ch, t, E, F, ci, cj, ck, G, H, I, J int32
	var cl, cm, cn, co, cp, cq, u, cr, cs, ct, K, aA, cu, aB, cv, aC int32
	var aD, cw, cx, cy, cz, cA, cB, ad, cC, cD, cE int32
	_ = b7
	aE = m.G1
	if aE == 2 {
		goto h
	}
	v = l0
	w = l1
	N = l2
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	O = 0
k:
	aT = m.G1
	ae = 0
	if base.B2i32(aT == ae)|base.B2i32(O == ae) != 0 {
		goto l
	}
	Y = w
m:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(O == 1) != 0 {
		goto n
	}
	aB = v
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	v = aJ
	w = aK
	N = aL
	goto i
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aD
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = N
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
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
	O = aS
	goto k
l:
	P = 0
	aU = m.G1
	if aU == 2 {
		goto q
	}
	c = w
	af = P
	ag = P
r:
	a2 = m.G1
	if a2 == 2 {
		goto s
	}
	k = P
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	R = af
	l = ag
v:
	bb = m.G1
	if bb|R == 0 {
		goto w
	}
	x = R
x:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(k == al) != 0 {
		goto y
	}
	S = c
z:
	bg = m.G1
	if bg == 0 {
		U = S
		aq = x
		goto A
	}
	h = S
	am = x
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	g = h
	n = am
d:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	y = n
E:
	bm = m.G1
	if base.B2i32(bm == 0)&base.B2i32(y == 2) != 0 {
		V = g
		ar = y
		goto F
	}
	T = g
	z = y
G:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	ap = T
I:
	U = ap
	aq = z
A:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	V = U
	ar = aq
F:
	br = m.G1
	if br == 0 {
		goto K
	}
	W = V
L:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bF = m.G1
	if bF == 1 {
		aC = w
		aD = 0
		goto f
	}
	Y = as
	goto m
q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = aZ
	af = a1
	ag = a0
	goto r
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	as = 0
	goto g
s:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto t
u:
	ba = m.G0
	ah = ba - 16
	m.G0 = ah
	R = base.B2i32(c&255 == 14)
	l = ah
	goto v
w:
	bc = base.B2i32(c == 0)
	if c == 0 {
		g = c
		n = bc
		goto d
	}
	ai = c & 3
	if ai != 0 {
		g = c
		n = ai
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 20)
	if aj&31 != 20 {
		h = c
		am = ak
		goto B
	}
	x = ak
	goto x
y:
	m.StepsLeft = b - 1
	be = Fn7931(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		A = c
		B = x
		C = 0
		goto a
	}
	S = be
	goto z
C:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = base.B2i32(an&31 != 5)
	if an&31 != 5 {
		g = h
		n = bi
		goto d
	}
	T = h
	z = h
	goto G
D:
	m.StepsLeft = b - 1
	bk = Fn6095(m, g, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bl = m.G1
	if bl == ao {
		A = g
		B = n
		C = ao
		goto a
	}
	y = bk
	goto E
H:
	m.StepsLeft = b - 1
	bo = Fn7940(m, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		A = T
		B = z
		C = 2
		goto a
	}
	ap = bo
	goto I
J:
	m.G0 = l + 16
	as = U
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	W = bs
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, W, 16860552, l)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		A = W
		B = ar
		C = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Z = 0
	bH = m.G1
	if bH == 2 {
		goto P
	}
	d = v
	p = Y
	e = N
	at = Z
	i = Z
Q:
	bR = m.G1
	if bR == 2 {
		goto R
	}
	q = Z
S:
	bY = m.G1
	if bY != 0 {
		goto T
	}
	r = base.B2i32(d == 0)
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	ab = r
W:
	b1 = m.G1
	au = 0
	if base.B2i32(b1 == au)|base.B2i32(q == au) != 0 {
		goto X
	}
	j = ab
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	f = d
	s = i
aa:
	b6 = m.G1
	if b6|s == 0 {
		goto ab
	}
	b8 = m.G1
	if f != 0 {
		goto ac
	}
	aw = 1
ad:
	if aw != 0 {
		goto ae
	}
	D = f
af:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 2) != 0 {
		goto ag
	}
	ay = D
ah:
	az = ay
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	t = az
	E = j
	F = s
e:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 3) != 0 {
		goto ak
	}
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = 1
	cu = m.G1
	if cu == aA {
		aC = Y
		aD = aA
		goto f
	}
	aB = K
	goto o
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bM
	p = bQ
	e = bN
	at = bO
	i = bP
	goto Q
c:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = J
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = I
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 20
	K = 0
	goto b
R:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	q = bX
	goto S
T:
	r = at
	goto U
V:
	if r != 0 {
		t = d
		E = r
		F = i
		goto e
	}
	if d&3 != 0 {
		t = d
		E = r
		F = i
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aa = b0 & 8
	if aa != 0 {
		t = d
		E = aa
		F = i
		goto e
	}
	ab = aa
	goto W
X:
	m.StepsLeft = b - 1
	b2 = Fn4020(m, d, 18088272)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		G = d
		H = ab
		I = i
		J = 0
		goto c
	}
	j = b2
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if p != 3249 {
		b5 = *(*int32)(unsafe.Add(a, uint32(av+48)))
		f = b5
		s = base.B2i32(e != 2)
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av+52))) = e
	K = e
	goto b
ab:
	if f == 0 {
		az = f
		goto ai
	}
	m.StepsLeft = b - 1
	b7 = Fn7976(m, f, p)
	a = m.M
	b = m.StepsLeft
	K = e
	goto b
ac:
	aw = b8
	goto ad
ae:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(q == 1) != 0 {
		goto an
	}
	ac = f
ao:
	cc = m.G1
	if cc == 0 {
		goto ap
	}
aq:
	D = ac
	goto af
an:
	m.StepsLeft = b - 1
	ca = Fn7968(m, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		G = f
		H = j
		I = s
		J = ax
		goto c
	}
	ac = ca
	goto ao
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(cd+48))) = ac
	goto aq
ag:
	m.StepsLeft = b - 1
	cf = Fn7974(m, D, p, e)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		G = D
		H = j
		I = s
		J = 2
		goto c
	}
	ay = cf
	goto ah
aj:
	K = e
	goto b
ak:
	m.StepsLeft = b - 1
	Fn4101(m, t)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = t
		H = E
		I = F
		J = 3
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return aB
}
func Fn8164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, S, T, U, V, v, W, X, g, w, Y, p, Z, aa, ab int32
	var ac, ad, ae, af, ag, x, h, ah, ai, aj, ak, al, i, am, an, ao int32
	var ap, c, d, f, y, aq, ar, as, at, au, av, aw, q, ax, e, ay int32
	var az, z, A, B, j, k, aA, r, C, aB, D, aC, aD, aE, E, aF int32
	var F, l, n, aG, aH, s, aI, G, aJ, aK, H, I, J, K, aL, aM int32
	var aN, aO, aP, aQ, o, aR, aS, aT, L, aU, t, aV, aW, N, aX, O int32
	var P, aY, aZ, a0, a1, a2, a3, Q, a4, a5, a6 int32
	u = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	w = u
e:
	Y = m.G1
	if Y != 0 {
		goto f
	}
	p = 0
g:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto h
	}
	x = u
i:
	if base.B2i32(Z == 0)|base.B2i32(x == 0) != 0 {
		goto j
	}
	t = g
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = W
	w = X
	goto e
f:
	p = w
	goto g
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = ag
	goto i
j:
	h = 0
	ah = m.G1
	if ah == 2 {
		goto n
	}
	c = g
	d = 18088272
	f = h
	y = h
o:
	aq = m.G1
	if aq == 2 {
		goto p
	}
	q = h
q:
	ax = m.G1
	if ax != 0 {
		goto r
	}
	e = base.B2i32(c == 0)
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	B = h
	j = f
	k = e
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
w:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(q == D) != 0 {
		goto x
	}
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	l = j
	n = k
a:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	s = d
D:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = m.G1
	if aU == 1 {
		goto m
	}
	t = L
	goto k
n:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = am
	d = an
	f = ap
	y = ao
	goto o
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	L = 0
	goto b
p:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	q = aw
	goto q
r:
	e = y
	goto s
t:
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
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		l = f
		n = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	j = z
	k = A
	goto u
v:
	r = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == r {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if C != 0 {
		r = C
		goto H
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4018(m, k, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		H = d
		I = j
		J = k
		K = 0
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	E = c + 20
	if j&1 != 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aF
J:
	L = F
	goto b
I:
	F = E
	goto J
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aH
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, c, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	aJ = m.G1
	if aJ == G {
		H = s
		I = l
		J = n
		K = G
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t+160))))
	N = 3
	if aW&N != N {
		goto K
	}
	P = p
L:
	m.StepsLeft = b
	return P
K:
	aX = *(*int32)(unsafe.Add(a, uint32(t+176)))
	if aX == 10 {
		goto M
	}
	O = 0
N:
	P = O
	goto L
M:
	O = 6
	goto N
}
func Fn8180(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, f, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, g, aC, A, aD, aE, e, aF, aG int32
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
	g = i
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
	l = 40
	f = 18084160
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
	y = f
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
	g = z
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
	f = Z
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, o, k, l, f)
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
	A = g + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if aD&1 == 0 {
		goto t
	}
	e = A
u:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	m.StepsLeft = b
	return g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	e = aE
	goto u
}
func Fn8182(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, f, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, g, aC, A, aD, aE, e, aF, aG int32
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
	g = i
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
	l = 16
	f = 18084288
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
	y = f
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
	g = z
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
	f = Z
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn4473(m, o, k, l, f)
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
	A = g + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if aD&1 == 0 {
		goto t
	}
	e = A
u:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	m.StepsLeft = b
	return g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	e = aE
	goto u
}
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, i, R, S, T, j, c, k, U, V, W, X int32
	var Y, Z, aa, l, ab, d, ac, v, w, ad, ae, af, ag, ah, e, ai int32
	var aj, ak, al, f, n, o, x, am, an, ao, ap, aq, ar, as, y, at int32
	var au, p, av, z, aw, ax, A, ay, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH, B, aI, q, aJ, aK, aL, aM, aN, aO, C, aP, aQ, h, r int32
	var aR, aS, aT, aU, aV, aW, aX, s, aY, D, aZ, a0, t, a1, E, a2 int32
	var a3, F, G, a4, a5, a6, a7, a8, a9, H, ba, bb, bc, I, bd, be int32
	var J, K, bf, bg, bh, bi, bj, bk, u, bl, bm, bn int32
	L = m.G1
	if L == 2 {
		goto d
	}
	j = l0
	c = l2
	k = l3
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = 0
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	d = j
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(l == v) != 0 {
		goto j
	}
	q = d
k:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
m:
	be = m.G1
	if be == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = R
	c = S
	k = T
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto g
h:
	if j != 0 {
		goto o
	}
	d = l1 - c
	goto i
j:
	w = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	f = d
	n = c
	o = k
	x = w
q:
	am = m.G1
	if am == 2 {
		goto r
	}
	y = w
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	p = x
u:
	av = m.G1
	z = 0
	if base.B2i32(av == z)|base.B2i32(y == z) != 0 {
		goto v
	}
	A = f
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		J = d
		K = 0
		goto a
	}
	q = B
	goto k
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ai
	n = aj
	o = ak
	x = al
	goto q
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	B = 0
	goto b
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = as
	goto s
t:
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	p = au
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn7526(m, p, f, n, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	A = aw
	goto w
x:
	B = A
	goto b
l:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	h = 68
	r = q
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	s = 0
C:
	aY = m.G1
	D = 0
	if base.B2i32(aY == D)|base.B2i32(s == D) != 0 {
		goto D
	}
	t = h
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
I:
	I = 1
	bd = m.G1
	if bd == I {
		J = q
		K = I
		goto a
	}
	goto m
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = aP
	r = aQ
	goto A
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto I
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	s = aX
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn4093(m, h, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		F = h
		G = 0
		goto c
	}
	t = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn4121(m, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	a2 = m.G1
	if a2 == E {
		F = t
		G = E
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8226(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, d, f, i, w, x, y int32
	var z, A, B, C, j, D, E, k, c, F, l, n, G, H, I, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	var U int64
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	f = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(j == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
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
	d = t
	f = u
	i = v
	goto b
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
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
	E = m.G0
	k = E - 16
	m.G0 = k
	c = k
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	Fn8227(m, c, f, n)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == n {
		goto k
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	J = base.I32_div_s(I, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(J)
	m.G0 = c + 16
	goto j
}
func Fn8365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, h, E, F, G, i, j, r, H, I, J int32
	var K, L, N, O, s, P, Q, c, d, k, R, t, S, T, U, V int32
	var W, e, X, Y, Z, aa, f, l, n, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, v, aj, ak, w, al, am, an, ao, ap, aq, ar, g, as int32
	var at, au, x, av, y, aw, ax, ay, az, aA, aB, aC, p, aD, aE, aF int32
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = q
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = j
	k = r
g:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	aw = m.G1
	if aw == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = E
	j = F
	r = G
	goto c
k:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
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
	s = O
	goto e
f:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = c + 12
	k = c
	goto g
h:
	S = m.G1
	if S == 2 {
		goto l
	}
	f = i
	l = 145
	n = 1
	o = d
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	y = x
	goto i
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = X
	l = Y
	n = Z
	o = aa
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	x = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	aj = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto s
	}
	w = aj
	goto q
r:
	x = w
	goto a
j:
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn8410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, k, L, N, O, c, l, s, P, Q, R int32
	var S, T, U, V, t, W, X, g, Y, h, Z, u, i, aa, n, d int32
	var v, w, x, y, o, z, A, B, p, C, D, ab, f, E, e, ac int32
	var F, ad, ae, q, af, ag, ah, ai, aj, ak, al, r, am, an, ao int32
	j = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	l = j
	s = j
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	t = j
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	e = s
i:
	ac = m.G1
	F = 0
	if base.B2i32(ac == F)|base.B2i32(t == F) != 0 {
		goto j
	}
	q = l
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = L
	l = O
	s = N
	goto e
m:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = b
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto g
h:
	if c&3 == 0 {
		d = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto n
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		f = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		f = h
		goto b
	}
	u = 3
	i = c + u
	if i&u == 0 {
		d = i
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		f = i
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	v = d - 5
	w = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto o
	}
	B = y
	p = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab != 0 {
		B = D
		p = p + C
		goto p
	}
	f = D
b:
	E = f - c
q:
	e = E + 1
	goto i
n:
	E = 0
	goto q
j:
	m.StepsLeft = b - 1
	ad = Fn4591(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto m
	}
	q = ad
	goto k
l:
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, q, c, e)
c:
	m.StepsLeft = b
	return q
}
func Fn8431(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, e, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, f, g, h, G, n, H, I, o, J int32
	var K, L, N, O, P, Q, i, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = d
	k = d
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = d
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = j
	h = k
f:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = c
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
	c = u
	j = w
	k = v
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
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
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
	l = D
	goto d
e:
	F = m.G0
	f = F - 16
	m.G0 = f
	g = f + 15
	h = f
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn8429(m, c, g, 4644)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	o = H
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
}
func Fn8516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, f, r, s, c, d, t, u, v, w, x, y int32
	var z, g, A, h, B, C, i, e, D, j, E, F, G, H, I, J int32
	var K, L, N, k, O, P, Q int32
	_ = E
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
	d = l2
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	g = 0
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	h = l1
g:
	B = m.G1
	if B == 0 {
		goto h
	}
	e = c
i:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto j
	}
a:
	G = m.G1
	if G == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	d = s
	goto c
l:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 8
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
	g = z
	goto e
f:
	h = base.B2i32(base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) == 0)
	goto g
h:
	if h != 0 {
		goto a
	}
	if c&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	C = Fn7944(m, c)
	a = m.M
	b = m.StepsLeft
	i = C
n:
	e = i
	goto i
m:
	i = c<<8 | 14
	goto n
j:
	m.StepsLeft = b - 1
	E = Fn3076(m, d, e)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn8518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, h, E, F, G, i, j, r, H, I, J int32
	var K, L, N, O, s, P, Q, c, d, k, R, t, S, T, U, V int32
	var W, e, X, Y, Z, aa, f, l, n, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, v, aj, ak, w, al, am, an, ao, ap, aq, ar, g, as int32
	var at, au, x, av, y, aw, ax, ay, az, aA, aB, aC, aD, aE, p, aF int32
	var aG, aH int32
	_ = ax
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = q
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = j
	k = r
g:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	aw = m.G1
	if aw == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = E
	j = F
	r = G
	goto c
k:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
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
	s = O
	goto e
f:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = c + 12
	k = c
	goto g
h:
	S = m.G1
	if S == 2 {
		goto l
	}
	f = i
	l = 2945
	n = 1
	o = d
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	y = x
	goto i
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = X
	l = Y
	n = Z
	o = aa
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	x = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	aj = Fn8648(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == v {
		goto s
	}
	w = aj
	goto q
r:
	x = w
	goto a
j:
	ax = 18727016
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = ay + 1
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn8530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, s, t, u, v, d, w, x, y, e, c, j, z, A, B int32
	var C, D, E, F, k, G, H, l, f, n, I, o, J, g, K, p int32
	var L, N, q, O, P, Q, R, S, T, U, h, V, W, X int32
	i = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	c = l1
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
	g = j
f:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(k == p) != 0 {
		goto g
	}
	q = c
h:
	O = m.G1
	if O == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = w
	c = x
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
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
	l = 16
	f = H - l
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n+8)))
	o = *(*int32)(unsafe.Add(a, uint32(I+l)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J | 4096
	g = f
	goto f
g:
	m.StepsLeft = b - 1
	L = Fn8531(m, e, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	q = L
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return q
}
func Fn8551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, g, r, s, c, d, t, u, v, w, x, y int32
	var z, h, A, B, e, C, D, i, f, E, j, F, G, H, I, J int32
	var K, L, N, O, k, P, Q, R int32
	_ = F
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l1
	d = l2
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
	e = c
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	f = e
i:
	E = m.G1
	j = 0
	if base.B2i32(E == j)|base.B2i32(h == j) != 0 {
		goto j
	}
a:
	H = m.G1
	if H == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 8
	q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = r
	d = s
	goto c
l:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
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
	h = z
	goto e
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = B
	goto g
h:
	if e != 0 {
		goto a
	}
	if l0&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	D = Fn7944(m, l0)
	a = m.M
	b = m.StepsLeft
	i = D
n:
	f = i
	goto i
m:
	i = l0<<8 | 14
	goto n
j:
	m.StepsLeft = b - 1
	F = Fn3076(m, d, f)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, c, d, u, v, w, x, y int32
	var z, A, h, B, i, C, D, E, j, e, F, k, G, H, I, J int32
	var K, L, N, O, P, l, Q, R, S int32
	_ = G
	f = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	d = l2
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	h = f
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	i = f
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	e = c
i:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(h == k) != 0 {
		goto j
	}
a:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = s
	d = t
	goto c
l:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto e
f:
	i = base.B2i32(base.B2i32(c&14 == 10)&base.B2i32(174 < uint32(c)) == 0)
	goto g
h:
	if i != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto a
	}
	if c&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	E = Fn7944(m, c)
	a = m.M
	b = m.StepsLeft
	j = E
n:
	e = j
	goto i
m:
	j = c<<8 | 14
	goto n
j:
	m.StepsLeft = b - 1
	G = Fn3076(m, d, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn8594(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, k, B, C, D, E, F int32
	var G, H, g, I, d, J, l, h, K, n, o, e, L, p, N, O int32
	var f, P, q, Q, R, r, s, S, T, U, V, W, X, t, Y, Z int32
	var aa int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	k = i
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	g = i
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	e = k
g:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(g == p) != 0 {
		goto h
	}
	f = e
i:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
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
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	k = A
	goto c
a:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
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
	g = H
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		goto m
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if J&8220 != 0 {
		goto n
	}
	n = d
o:
	o = n
p:
	e = o
	goto g
m:
	o = 0
	goto p
n:
	l = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+20)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if K&8220 != 0 {
		l = h
		goto q
	}
	n = h
	goto o
h:
	m.StepsLeft = b - 1
	N = Fn6067(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		r = e
		s = 0
		goto a
	}
	f = N
	goto i
j:
	m.StepsLeft = b - 1
	Fn6057(m, f, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	Q = m.G1
	if Q == q {
		r = f
		s = q
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return f
}
func Fn8621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, g, c, k, y, d, z int32
	var A, B, C, D, E, F, G, l, n, H, I, e, J, o, K, p int32
	var h, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	g = l0
	c = l1
	k = j
c:
	y = m.G1
	if y != 0 {
		goto d
	}
	d = 0
e:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto f
	}
	l = j
g:
	if base.B2i32(z == 0)|base.B2i32(l == 0) != 0 {
		goto h
	}
	e = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
b:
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
	goto c
d:
	d = k
	goto e
f:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto g
h:
	n = 0
	m.StepsLeft = b - 1
	H = Fn8617(m, g, c, n)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto k
	}
	e = H
	goto i
j:
	if e == 0 {
		h = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		h = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K&15 != 7 {
		goto l
	}
	p = 0
m:
	h = p
a:
	m.StepsLeft = b
	return h
l:
	p = e
	goto m
}
func Fn8707(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, b, d, s, t, u, v, w, x int32
	var y, g, z, e, h, A, i, B, C, D, E, F, G, H, j, I int32
	var J, K int32
	k = m.G1
	if k == 2 {
		goto b
	}
	b = l0
	d = l1
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	g = 0
e:
	z = m.G1
	if z == 0 {
		goto f
	}
g:
	A = m.G1
	i = 0
	if base.B2i32(A == i)|base.B2i32(g == i) != 0 {
		goto h
	}
a:
	m.StepsLeft = c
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
	b = q
	d = r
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
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = c
	return
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto e
f:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 2 {
		goto a
	}
	h = 8194
	if e&h == h {
		goto a
	}
	if e&131072 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = d
	goto g
h:
	m.StepsLeft = c - 1
	Fn3398(m, b, 4720, d)
	a = m.M
	c = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn8710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, g, r, s, e, c, t, u, v, w, x, y int32
	var z, A, h, f, B, C, d, D, i, E, j, F, G, H, I, J int32
	var K, k, L, N, O int32
	l = m.G1
	if l == 2 {
		goto b
	}
	e = l0
	c = l1
c:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(t == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
	d = c
g:
	D = m.G1
	if D == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 8
	q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = r
	c = s
	goto c
i:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 8
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto e
f:
	f = 0
	m.StepsLeft = b - 1
	B = Fn8668(m, e, c, f, f)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto i
	}
	d = B
	goto g
h:
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if i == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E&15 != 7 {
		j = d
		goto j
	}
a:
	j = 0
j:
	m.StepsLeft = b
	return j
}
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, c, B, C, D, E, g, h, d, i, F int32
	var G, H, I, J, K, L, j, N, o, O, P, Q, R, S, T, U int32
	var e, V, W, X, Y, Z, aa, ab, ac, p, q, ad, ae, r, af, ag int32
	var ah, ai, aj, ak, s, al, am, an, ao, ap, t, aq, k, ar, l, as int32
	var at, u, v, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	n = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	i = n
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	j = n
f:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(j == o) != 0 {
		goto g
	}
	k = i
h:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = B
	h = C
	d = D
	i = E
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	m.StepsLeft = b
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = L
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	e = d
m:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto n
	}
	p = 0
o:
	if base.B2i32(V == 0)|base.B2i32(p == 0) != 0 {
		goto p
	}
	r = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G1
	if aq == 1 {
		u = i
		v = 0
		goto a
	}
	k = t
	goto h
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto m
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	t = 0
	goto b
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto o
p:
	q = 1
	m.StepsLeft = b - 1
	ad = Fn3432(m, e, q, 10)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == q {
		goto s
	}
	r = ad
	goto q
r:
	t = r
	goto b
i:
	l = 1
	m.StepsLeft = b - 1
	Fn8753(m, k, g, h, l)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == l {
		u = k
		v = l
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return d
}
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, x, y, z, A, c, B, C, D, E, g, h, d, i, F int32
	var G, H, I, J, K, L, j, N, n, O, P, Q, R, S, T, U int32
	var e, V, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, q, af, ag int32
	var ah, ai, aj, ak, r, al, am, an, ao, ap, s, aq, k, ar, t, as int32
	var at, u, v, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	l = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	i = l
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	j = l
f:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(j == n) != 0 {
		goto g
	}
	k = i
h:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = B
	h = C
	d = D
	i = E
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	m.StepsLeft = b
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = L
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	e = d
m:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto n
	}
	o = 0
o:
	if base.B2i32(V == 0)|base.B2i32(o == 0) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G1
	if aq == 1 {
		u = i
		v = 0
		goto a
	}
	k = s
	goto h
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto m
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + r
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	s = 0
	goto b
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto o
p:
	p = 1
	m.StepsLeft = b - 1
	ad = Fn3432(m, e, p, 10)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == p {
		goto s
	}
	q = ad
	goto q
r:
	s = q
	goto b
i:
	m.StepsLeft = b - 1
	Fn8753(m, k, g, h, 2)
	a = m.M
	b = m.StepsLeft
	t = 1
	as = m.G1
	if as == t {
		u = k
		v = t
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return d
}
func Fn8749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, f, H, I, J, d, g, h, K, L, N, O int32
	var P, Q, R, i, S, p, j, T, U, V, W, X, q, Y, Z, r int32
	var s, aa, ab, ac, ad, ae, af, ag, t, ah, ai, k, u, aj, ak, e int32
	var c, al, am, an, v, ao, w, ap, aq, ar, as, at, au, av, x, aw int32
	var ax, ay, y, az, l, aA, n, aB, aC, z, aD, A, B, aE, aF, aG int32
	var aH, aI, aJ, o, aK, aL, aM int32
	C = m.G1
	if C == 2 {
		goto c
	}
	d = l0
	g = l1
	h = l2
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	i = 0
f:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(i == p) != 0 {
		goto g
	}
	l = h
h:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto i
	}
	z = d
j:
	aD = m.G1
	if aD == 0 {
		goto k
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
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = H
	g = I
	h = J
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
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
	i = R
	goto f
g:
	j = 0
	T = m.G1
	if T == 2 {
		goto l
	}
	r = j
	s = j
m:
	aa = m.G1
	if aa == 2 {
		goto n
	}
	t = j
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	e = r
	c = s
q:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	an = m.G1
	v = 0
	if base.B2i32(an == v)|base.B2i32(t == v) != 0 {
		goto t
	}
u:
	w = e
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		A = h
		B = 0
		goto a
	}
	l = y
	goto h
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = Z
	s = Y
	goto m
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	y = 0
	goto b
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto o
p:
	ai = m.G0
	k = ai - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+156)))
	e = ak
	c = k
	goto q
r:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 16908074
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	w = am
	goto v
t:
	m.StepsLeft = b - 1
	Fn4005(m, 16878869, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto x
	}
	goto u
w:
	m.G0 = c + 16
	y = w
	goto b
i:
	n = 1
	m.StepsLeft = b - 1
	aB = Fn8752(m, d, g, l, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == n {
		A = l
		B = n
		goto a
	}
	z = aB
	goto j
k:
	m.StepsLeft = b
	return z
}
func Fn8750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, f, H, I, J, d, g, h, K, L, N, O int32
	var P, Q, R, i, S, o, j, T, U, V, W, X, p, Y, Z, q int32
	var r, aa, ab, ac, ad, ae, af, ag, s, ah, ai, k, t, aj, ak, e int32
	var c, al, am, an, u, ao, v, ap, aq, ar, as, at, au, av, w, aw int32
	var ax, ay, x, az, l, aA, aB, y, aC, z, aD, A, B, aE, aF, aG int32
	var aH, aI, aJ, n, aK, aL, aM int32
	C = m.G1
	if C == 2 {
		goto c
	}
	d = l0
	g = l1
	h = l2
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	i = 0
f:
	S = m.G1
	o = 0
	if base.B2i32(S == o)|base.B2i32(i == o) != 0 {
		goto g
	}
	l = h
h:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto i
	}
	z = d
j:
	aD = m.G1
	if aD == 0 {
		goto k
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
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = H
	g = I
	h = J
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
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
	i = R
	goto f
g:
	j = 0
	T = m.G1
	if T == 2 {
		goto l
	}
	q = j
	r = j
m:
	aa = m.G1
	if aa == 2 {
		goto n
	}
	s = j
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	e = q
	c = r
q:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	an = m.G1
	u = 0
	if base.B2i32(an == u)|base.B2i32(s == u) != 0 {
		goto t
	}
u:
	v = e
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		A = h
		B = 0
		goto a
	}
	l = x
	goto h
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = Z
	r = Y
	goto m
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	x = 0
	goto b
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto o
p:
	ai = m.G0
	k = ai - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+156)))
	e = ak
	c = k
	goto q
r:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 16868520
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	v = am
	goto v
t:
	m.StepsLeft = b - 1
	Fn4005(m, 16878869, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto x
	}
	goto u
w:
	m.G0 = c + 16
	x = v
	goto b
i:
	m.StepsLeft = b - 1
	aB = Fn8752(m, d, g, l, 2)
	a = m.M
	b = m.StepsLeft
	y = 1
	aC = m.G1
	if aC == y {
		A = l
		B = y
		goto a
	}
	z = aB
	goto j
k:
	m.StepsLeft = b
	return z
}
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, e, G, H, I, f, g, h, J, K, L, N int32
	var O, P, Q, i, R, o, j, S, T, U, V, W, p, X, Y, q int32
	var r, Z, aa, ab, ac, ad, ae, af, s, ag, ah, k, t, ai, aj, d int32
	var c, ak, al, am, u, an, v, ao, ap, aq, ar, as, at, au, w, av int32
	var aw, ax, x, ay, l, az, aA, y, aB, aC, z, A, aD, aE, aF, aG int32
	var aH, aI, n, aJ, aK, aL int32
	_ = aA
	B = m.G1
	if B == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	i = 0
f:
	R = m.G1
	o = 0
	if base.B2i32(R == o)|base.B2i32(i == o) != 0 {
		goto g
	}
	l = h
h:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto i
	}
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
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = G
	g = H
	h = I
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = A
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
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
	i = Q
	goto f
g:
	j = 0
	S = m.G1
	if S == 2 {
		goto l
	}
	q = j
	r = j
m:
	Z = m.G1
	if Z == 2 {
		goto n
	}
	s = j
o:
	ag = m.G1
	if ag == 0 {
		goto p
	}
	d = q
	c = r
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
s:
	am = m.G1
	u = 0
	if base.B2i32(am == u)|base.B2i32(s == u) != 0 {
		goto t
	}
u:
	v = d
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		z = h
		A = 0
		goto a
	}
	l = x
	goto h
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = Y
	r = X
	goto m
x:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 8
	x = 0
	goto b
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto o
p:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	ai = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+156)))
	d = aj
	c = k
	goto q
r:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 16810348
		goto s
	}
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	v = al
	goto v
t:
	m.StepsLeft = b - 1
	Fn4005(m, 16878869, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto x
	}
	goto u
w:
	m.G0 = c + 16
	x = v
	goto b
i:
	m.StepsLeft = b - 1
	aA = Fn8742(m, f, g, l)
	a = m.M
	b = m.StepsLeft
	y = 1
	aB = m.G1
	if aB == y {
		z = l
		A = y
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return 2
}
func Fn8758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, v, e, f, g, h, i int32
	var w, x, y, z, A, B, C, D, j, E, F, k, G, H, I, J int32
	var K, L, N, d, O, P, Q int32
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(w == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = e
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	e = r
	f = s
	g = t
	h = u
	i = v
	goto b
h:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 20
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
	j = D
	goto d
e:
	m.StepsLeft = b - 1
	E = Fn8636(m, e, f, g, h, 10, i)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto h
	}
	k = E
	goto f
g:
	m.StepsLeft = b
	return k
}
func Fn8762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, e, f, g, h, i int32
	var x, y, z, A, B, C, D, E, j, k, F, G, l, H, I, J int32
	var K, L, N, O, d, P, Q, R int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(x == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	l = e
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 20
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = s
	f = t
	g = u
	h = v
	i = w
	goto b
h:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 20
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
	j = E
	goto d
e:
	k = 0
	m.StepsLeft = b - 1
	F = Fn8636(m, e, f, g, h, i, k)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto h
	}
	l = F
	goto f
g:
	m.StepsLeft = b
	return l
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, x, y, z, A, B, d, C, D, E, F, g, h, i, j, G int32
	var H, I, J, K, L, N, O, r, s, P, Q, R, S, T, k, U int32
	var V, W, l, n, o, X, Y, Z, aa, ab, ac, ad, t, ae, e, af int32
	var u, ag, ah, v, ai, aj, ak, al, am, an, ao, p, ap, aq, ar, w int32
	var as, c, at, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	q = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	h = l1
	i = l2
	j = q
c:
	G = m.G1
	H = m.G1
	if H == 2 {
		goto d
	}
	r = q
e:
	if base.B2i32(G == 0)|base.B2i32(r == 0) != 0 {
		goto f
	}
	c = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = C
	h = D
	i = E
	j = F
	goto c
i:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	r = O
	goto e
f:
	s = 0
	P = m.G1
	if P == 2 {
		goto j
	}
	l = 3
	n = s
	o = 16
k:
	X = m.G1
	if X == 2 {
		goto l
	}
	t = s
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	e = l
o:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(t == u) != 0 {
		goto p
	}
	v = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto i
	}
	c = w
	goto g
j:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = U
	n = V
	o = W
	goto k
s:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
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
	t = ad
	goto m
n:
	e = l<<12 | 0 | 26
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn4462(m, n, e, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto s
	}
	v = ag
	goto q
r:
	w = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	m.StepsLeft = b
	return c
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, c, x, y, z, A, d, f, g, k, B int32
	var C, D, E, F, G, H, l, I, J, n, h, o, K, L, i, N int32
	var p, q, O, P, r, Q, R, S, T, U, V, W, e, X, Y, Z int32
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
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
	i = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	k = A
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
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	n = 16
	h = J - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + n
	i = base.B2i32(L != 0)
	goto f
g:
	q = 1
	m.StepsLeft = b - 1
	O = Fn8795(m, d, f, g, q, i)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == q {
		goto j
	}
	r = O
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, c, x, y, z, A, d, f, g, k, B int32
	var C, D, E, F, G, H, l, I, J, n, h, o, K, L, i, N int32
	var p, q, O, P, r, Q, R, S, T, U, V, W, e, X, Y, Z int32
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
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
	i = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	k = A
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
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	n = 16
	h = J - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + n
	i = base.B2i32(L != 0)
	goto f
g:
	q = 1
	m.StepsLeft = b - 1
	O = Fn8796(m, g, q, d, f, i)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == q {
		goto j
	}
	r = O
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, c, x, y, z, A, d, f, g, k, B int32
	var C, D, E, F, G, H, l, I, J, n, h, o, K, L, p, i int32
	var N, q, O, P, r, Q, R, S, T, U, V, W, e, X, Y, Z int32
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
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
	i = k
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	k = A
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
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	n = 16
	h = J - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + n
	if L != 0 {
		goto k
	}
	p = 0
l:
	i = p
	goto f
k:
	p = 3
	goto l
g:
	m.StepsLeft = b - 1
	O = Fn8774(m, d, f, g, i)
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
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, c, x, y, z, A, d, f, g, k, B int32
	var C, D, E, F, G, H, l, I, J, n, h, o, K, L, i, N int32
	var p, q, O, P, r, Q, R, S, T, U, V, W, e, X, Y, Z int32
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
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
	i = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	k = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	n = 16
	h = J - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + n
	i = base.B2i32(L != 0)
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	O = Fn8796(m, g, q, d, f, i)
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
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, t, u, v, w, c, x, y, z, A, d, f, g, k, B int32
	var C, D, E, F, G, H, l, I, J, n, h, o, K, L, i, N int32
	var p, q, O, P, r, Q, R, S, T, U, V, W, e, X, Y, Z int32
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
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
	i = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	k = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	n = 16
	h = J - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn8586(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + n
	i = base.B2i32(L != 0)
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	O = Fn8795(m, d, f, g, q, i)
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
func Fn8916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, e, f, g, h, i int32
	var x, y, z, A, B, C, D, k, E, j, F, l, G, H, I, J int32
	var K, L, N, O, d, P, Q, R int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	j = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 20
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = s
	f = t
	g = u
	h = v
	i = w
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 20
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
	k = D
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e+80))) = 0
	j = i | 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn8824(m, e, f, g, h, j)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, c, x, y, z, A, d, f, g, h, B, C int32
	var D, E, F, G, H, i, I, l, J, K, j, L, N, O, P, Q int32
	var R, S, T, k, U, V, W, X, Y, Z, aa, ab, n, ac, ad, ae int32
	var af, ag, ah, ai, o, aj, ak, al, am, an, p, ao, ap, q, r, aq int32
	var ar, as, at, au, av, e, aw, ax, ay int32
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	f = l1
	g = l2
	h = l3
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	i = 0
e:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(i == l) != 0 {
		goto f
	}
	j = d
g:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(i == 1) != 0 {
		goto h
	}
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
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
	d = x
	f = y
	g = z
	h = A
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn8946(m, d, f, g, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		q = d
		r = 0
		goto a
	}
	j = J
	goto g
h:
	N = m.G1
	if N == 2 {
		goto k
	}
	k = j
l:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto m
	}
	n = 0
n:
	if base.B2i32(U == 0)|base.B2i32(n == 0) != 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
r:
	p = 1
	ao = m.G1
	if ao == p {
		q = j
		r = p
		goto a
	}
	goto i
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	k = T
	goto l
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + o
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + o
	goto r
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto n
o:
	m.StepsLeft = b - 1
	Fn4133(m, k, 6, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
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
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, d, f, g, h, w, x int32
	var y, z, A, B, C, j, D, E, i, F, k, G, H, l, I, J int32
	var K, L, N, O, P, e, Q, R, S int32
	n = m.G1
	if n == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	i = g
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(j == k) != 0 {
		goto g
	}
	l = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 16
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
	f = t
	g = u
	h = v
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
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 16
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
	j = C
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	i = E
	goto f
g:
	m.StepsLeft = b - 1
	G = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	l = G
	goto h
i:
	m.StepsLeft = b
	return l
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, j, e, g, x, y int32
	var z, A, B, C, D, k, E, F, G, h, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	j = l1
	e = l2
	g = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = j
	i = e
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	j = u
	e = v
	g = w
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
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = F
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, h, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn9186(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, h, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, i, E, F, c, G, H, I, j, J, k, K, l int32
	var n, L, N, O, P, Q, R, o, S, T, U int32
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
	i = 0
	if base.B2i32(D == i)|base.B2i32(g == i) != 0 {
		goto f
	}
	c = e
g:
	G = m.G1
	if G == 0 {
		goto h
	}
i:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	k = f
k:
	K = m.G1
	if K == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = u
	f = v
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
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
	E = Fn4591(m, 12)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = e
		n = 0
		goto a
	}
	c = E
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4398046511104
	goto i
j:
	m.StepsLeft = b - 1
	I = Fn4591(m, 1024)
	a = m.M
	b = m.StepsLeft
	j = 1
	J = m.G1
	if J == j {
		l = c
		n = j
		goto a
	}
	k = I
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b
	return c
}
func Fn9217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, e, d, z, A, B, C, D int32
	var E, F, i, G, H, j, I, J, k, l, K, L, N, O, P, Q int32
	var R, n, S, T, U, V, W, X, Y, o, Z, aa, c, f, ab, p int32
	var ac, ad, ae, af, ag, ah, ai, aj, q, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, r, az, aA, aB int32
	_ = ac
	g = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	e = l0
	d = l1
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	i = g
d:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto e
	}
	j = base.B2i32(d == 0)
f:
	if G|j == 0 {
		goto g
	}
h:
	J = m.G1
	k = 0
	if base.B2i32(J == k)|base.B2i32(i == k) != 0 {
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
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = x
	d = y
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
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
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
	i = F
	goto d
e:
	j = g
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(d) <= uint32(I) {
		goto l
	}
	goto h
i:
	l = 0
	K = m.G1
	if K == 2 {
		goto o
	}
	n = l
p:
	S = m.G1
	if S == 2 {
		goto q
	}
	o = l
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	f = n
t:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(o == p) != 0 {
		goto u
	}
v:
	ae = m.G1
	if ae == 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto j
o:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = R
	goto p
y:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + q
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + q
	goto x
q:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto r
s:
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 310
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16793404
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16908665
	*(*int32)(unsafe.Add(a, uint32(c))) = 16864136
	f = c
	goto t
u:
	m.StepsLeft = b - 1
	ac = Fn9808(m, 18692992, 17010848, f)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return as + d<<3 - 8
}
func Fn9340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, h, y, z, d, e, A, B, C, D, E int32
	var F, G, i, H, I, J, j, k, K, l, n, L, N, O, P, Q int32
	var R, S, o, T, U, V, W, X, Y, Z, p, aa, ab, c, f, ac int32
	var q, ad, ae, af, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, s, aA, aB, aC int32
	_ = ad
	g = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	e = l1
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	i = g
d:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+372)))
	j = base.B2i32(uint32(e) < uint32(J))
f:
	if j != 0 {
		goto g
	}
	k = 1
h:
	if k != 0 {
		goto i
	}
j:
	as = m.G1
	if as == 0 {
		goto k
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
	d = y
	e = z
	goto b
l:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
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
	i = G
	goto d
e:
	j = g
	goto f
g:
	k = H
	goto h
i:
	K = m.G1
	l = 0
	if base.B2i32(K == l)|base.B2i32(i == l) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	goto j
m:
	n = 0
	L = m.G1
	if L == 2 {
		goto p
	}
	o = n
q:
	T = m.G1
	if T == 2 {
		goto r
	}
	p = n
s:
	aa = m.G1
	if aa == 0 {
		goto t
	}
	f = o
u:
	ac = m.G1
	q = 0
	if base.B2i32(ac == q)|base.B2i32(p == q) != 0 {
		goto v
	}
w:
	af = m.G1
	if af == 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 1 {
		goto l
	}
	goto n
p:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	o = S
	goto q
z:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + r
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	goto y
r:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto s
t:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 375
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16799482
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16908510
	*(*int32)(unsafe.Add(a, uint32(c))) = 16864216
	f = c
	goto u
v:
	m.StepsLeft = b - 1
	ad = Fn9808(m, 18692992, 17010848, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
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
	at = *(*int32)(unsafe.Add(a, uint32(d+368)))
	m.StepsLeft = b
	return at + e<<3
}
func Fn9573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, c, d, k, y, z, A int32
	var B, C, D, E, f, F, G, g, H, l, I, J, K, h, L, n int32
	var N, o, p, O, P, Q, R, S, T, i, U, V, W int32
	j = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
	d = l1
	k = j
d:
	y = m.G1
	if y == 2 {
		goto e
	}
	f = j
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	g = k
h:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(f == l) != 0 {
		goto i
	}
j:
	J = m.G1
	if J == 0 {
		goto k
	}
	h = c
l:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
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
	d = w
	k = x
	goto d
b:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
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
	f = E
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	g = G
	goto h
i:
	m.StepsLeft = b - 1
	Fn9198(m, d, g)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		o = c
		p = 0
		goto b
	}
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = K
	goto l
m:
	m.StepsLeft = b - 1
	Fn9198(m, d, h)
	a = m.M
	b = m.StepsLeft
	n = 1
	N = m.G1
	if N == n {
		o = h
		p = n
		goto b
	}
	goto a
	goto a
}
func Fn9585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, g, y, z, A, e, d, f, B, C, D int32
	var E, F, G, H, k, I, J, l, K, n, o, L, N, O, P, Q int32
	var R, S, p, T, U, V, W, X, Y, Z, q, aa, ab, c, h, ac int32
	var r, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, i, az, aA, aB int32
	_ = ad
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	d = l1
	f = l2
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = j
d:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto e
	}
	l = base.B2i32(uint32(d) <= uint32(f))
f:
	if base.B2i32(I == 0)&l == 0 {
		goto g
	}
h:
	as = m.G1
	if as == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = y
	d = z
	f = A
	goto b
k:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	k = H
	goto d
e:
	l = j
	goto f
g:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	goto h
l:
	o = 0
	L = m.G1
	if L == 2 {
		goto o
	}
	p = o
p:
	T = m.G1
	if T == 2 {
		goto q
	}
	q = o
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
	h = p
t:
	ac = m.G1
	r = 0
	if base.B2i32(ac == r)|base.B2i32(q == r) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
x:
	aq = m.G1
	if aq == 1 {
		goto k
	}
	goto m
o:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto p
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	goto x
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = Z
	goto r
s:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16794253
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16908380
	*(*int32)(unsafe.Add(a, uint32(c))) = 16893064
	h = c
	goto t
u:
	m.StepsLeft = b - 1
	ad = Fn9808(m, 18692992, 17010848, h)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f - d
	goto j
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, e, j, k, l, n int32
	var t, u, v, o int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	if c < 0 {
		f = -1
		if c == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	if l1 == l0+1 {
		p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[86])))
		return 0 - p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	d = int32(*(*int8)(unsafe.Add(a, uint32(q|c<<8)+uint32(_consts[85]))))
	if d < 0 {
		h = -1
		if d == h {
			i = 2
		} else {
			i = h
		}
		return i
	}
	if l1 == l0+2 {
		r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[86])))
		return 1 - r
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	e = int32(*(*int8)(unsafe.Add(a, uint32(s|d<<8)+uint32(_consts[85]))))
	if e < 0 {
		j = -1
		if e == j {
			k = 3
		} else {
			k = j
		}
		return k
	}
	l = l0 + 3
	if l1 == l {
		n = 2
		t = *(*int32)(unsafe.Add(a, uint32(b<<(uint(n)%32))+uint32(_consts[86])))
		return n - t
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|e<<8)+uint32(_consts[85]))))
	if v == 255 {
		o = 4
	} else {
		o = -1
	}
	return o
}
func Fn9673(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, s, g, t, u, h, i, v, w, x, y, z int32
	var A, B, j, C, D, c, f, d, E, k, l, F, G, H, I, J int32
	var K, L, N, O, n, P, Q, R int32
	var S, T int64
	_ = F
	e = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	h = e
	i = e
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	j = e
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	f = h
	d = i
f:
	E = m.G1
	k = 0
	if base.B2i32(E == k)|base.B2i32(j == k) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	i = t
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = B
	goto d
e:
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	f = c + 8
	d = c
	goto f
g:
	l = 1
	m.StepsLeft = b - 1
	F = Fn9709(m, l, 0, f)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == l {
		goto j
	}
	goto h
i:
	S = *(*int64)(unsafe.Add(a, _consts[87]))
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return T - S
}
func Fn9704(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, t, u, g, v, w, x, h, j, d, y, z, A int32
	var B, C, D, E, k, F, G, e, f, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, i, S, T, U int32
	c = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	h = c
	j = c
	d = c
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = c
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	f = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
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
	h = x
	j = w
	d = v
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	k = E
	goto d
e:
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(d)
	f = e
	goto f
g:
	n = 0
	m.StepsLeft = b - 1
	I = Fn9695(m, f, n)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = f + 16
	if o != 0 {
		goto k
	}
	p = 0
l:
	m.StepsLeft = b
	return p
k:
	p = d
	goto l
}
func Fn9713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, e, f, g, h, v, w int32
	var x, y, z, A, B, C, j, D, E, k, F, G, H, I, J, K int32
	var L, d, N, O, P int32
	var Q, i int64
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	i = l3
	h = l4
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = e
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 24
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = r
	f = s
	g = t
	i = Q
	h = u
	goto b
h:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 4
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 24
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
	j = C
	goto d
e:
	m.StepsLeft = b - 1
	D = m.Wasi_snapshot_preview1.Fd_readdir(m, e, f, g, i, h)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto h
	}
	k = D
	goto f
g:
	m.StepsLeft = b
	return k & 65535
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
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
	o = c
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
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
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
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn9676(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn9815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, d, t, u, v, e, c, j, w, x, y int32
	var z, A, B, C, k, D, E, f, g, F, l, G, H, n, I, J int32
	var K, L, N, O, P, h, Q, R, S int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	c = l1
	j = i
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = i
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = c
h:
	I = m.G1
	if I == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = t
	c = u
	j = v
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
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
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
	k = C
	goto d
e:
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	g = f
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn9676(m, 18693232, e, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
}
