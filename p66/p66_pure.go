package p66

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p56"
	"unsafe"
)

func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, gm, gn, gp, gq, gr, h, gs, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, aV, aW, aX, aY, o, cj, aZ, ck, ad, a0, a1, gD, gE, gF int32
	var gG, gH, gI, gJ, a2, gK, ae, a3, p, a4, a5, a6, a7, a8, cl, af int32
	var v, ag, a9, ba, cm, w, gL, cn, co, ah, c, x, gM, cp, gN, gO int32
	var g, gP, cq, f, bb, cr, q, y, cs, bc, z, A, bd, ct, cu, cv int32
	var be, r, bf, B, C, bg, bh, cw, cx, cy, e, d, bi, cz, cA, cB int32
	var ai, cC, cD, cE, cF, aj, cG, ak, cH, al, cI, cJ, cK, cL, bj, D int32
	var E, bk, cM, cN, cO, cP, bl, F, G, bm, bn, cQ, cR, bo, bp, cS int32
	var cT, cU, am, cV, cW, cX, cY, an, cZ, ao, c0, ap, c1, c2, c3, c4 int32
	var bq, H, I, br, c5, c6, c7, c8, bs, J, K, bt, bu, c9, da, db int32
	var bv, bw, dc, dd, de, aq, df, dg, dh, di, ar, dj, as, dk, at, dl int32
	var dm, dn, bx, do, dp, dq, dr, n, ds, dt, du, k, by, au, bz, dv int32
	var bA, bB, dw, dx, bC, L, N, bD, dy, dz, dA, dB, bE, O, P, bF int32
	var bG, dC, dD, bH, dE, dF, dG, av, dH, dI, dJ, dK, aw, dL, ax, dM int32
	var ay, dN, dO, dP, Q, dQ, bI, dR, dS, dT, dU, bJ, R, S, bK, dV int32
	var dW, dX, dY, bL, T, U, bM, bN, dZ, d0, bO, d1, d2, d3, az, d4 int32
	var d5, d6, d7, aA, d8, aB, d9, aC, ea, eb, ec, aD, V, ed, ee, ef int32
	var eg, eh, ei, bP, W, X, bQ, ej, ek, el, em, bR, Y, Z, bS, bT int32
	var en, eo, bU, ep, eq, er, aE, es, et, eu, ev, aF, ew, aG, ex, aH int32
	var ey, ez, eA, aI, aa, eB, eC, eD, eE, eF, bV, s, bW, bX, eG, eH int32
	var eI, eJ, gQ, eK, eL, gR, eM, gS, aJ, eN, eO, eP, eQ, bY, eR, gT int32
	var gU, bZ, gV, eS, gW, gX, t, u, gY, b0, aK, eT, ab, eU, eV, eW int32
	var gZ, eX, aL, eY, g0, eZ, b1, e0, e1, e2, e3, e4, e5, g1, g2, g3 int32
	var b2, g4, e6, b3, b4, e7, g5, ac, g6, g7, aM, g8, e8, e9, fa, fb int32
	var fc, fd, g9, ha, hb, hc, hd, he, i, hf, hg, hh int32
	var fe, hi, b5, hj, ff, hk, b6, hl, fg, hm, fh, aN, fi, fj, fk, fl int64
	var fm, hn, ho, hp, hq, fn, hr, b7, hs, fo, ht, b8, hu, fp, hv, fq int64
	var aO, fr, fs, ft, fu, fv, hw, hx, hy, hz, fw, hA, b9, hB, fx, hC int64
	var ca, hD, fy, hE, fz, aP, fA, fB, fC, fD, fE, hF, hG, hH, hI, fF int64
	var hJ, cb, hK, fG, hL, cc, hM, fH, hN, fI, aQ, fJ, fK, fL, fM, fN int64
	var hO, hP, hQ, hR, hS, hT, fO, hU, hV, hW, hX, fP, hY, cd, hZ, fQ int64
	var h0, ce, h1, fR, h2, fS, aR, fT, fU, fV, fW, fX, h3, h4, h5, h6 int64
	var h7, h8, fY, h9, ia, ib, ic, fZ, id, cf, ie, f0, ig, cg, ih, f1 int64
	var ii, f2, aS, f3, f4, f5, f6, f7, ij, ik, il, im, in, io, f8, ip int64
	var iq, ir, is, f9, aT, it, ch, iu, iv, iw, ga, aU, gb, ix, gc, l int64
	var gd, ci, ge, gf, gg, gh, gi, gj, gk, gl int64
	j = 0
	gm = m.G1
	if gm == 2 {
		goto f
	}
	aV = l0
	aW = l1
	aX = l2
	aY = l3
	o = l4
	cj = j
	aZ = j
	ck = j
	ad = j
	a0 = j
	a1 = j
g:
	gD = m.G1
	if gD == 2 {
		goto h
	}
	a2 = j
i:
	gK = m.G1
	if gK == 0 {
		goto j
	}
	af = aV
	v = aW
	ag = aX
	a9 = aY
	ba = cj
	cm = j
	w = ck
k:
	gL = m.G1
	if gL == 0 {
		goto l
	}
	ah = ag
	c = aZ
	x = a0
m:
	gM = m.G1
	cp = 0
	if base.B2i32(gM == cp)|base.B2i32(a2 == cp) != 0 {
		goto n
	}
	g = ad
o:
	gP = m.G1
	if gP == 0 {
		goto p
	}
	eP = ah
	eQ = c
	bY = g
	eR = x
q:
	gT = m.G1
	if gT == 0 {
		goto r
	}
	bZ = af
s:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(a2 == 1) != 0 {
		goto t
	}
u:
	gX = m.G1
	if gX == 0 {
		goto v
	}
	t = bY
	u = a1
c:
	gY = m.G1
	if gY == 0 {
		goto w
	}
x:
	m.StepsLeft = a
	return
f:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(b, uint32(gp)))
	*(*int32)(unsafe.Add(b, uint32(gn))) = gq - 44
	gr = m.G2
	h = *(*int32)(unsafe.Add(b, uint32(gr)))
	gs = *(*int32)(unsafe.Add(b, uint32(h)))
	gt = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gu = *(*int32)(unsafe.Add(b, uint32(h)+12))
	gv = *(*int32)(unsafe.Add(b, uint32(h)+16))
	gw = *(*int32)(unsafe.Add(b, uint32(h)+20))
	gx = *(*int32)(unsafe.Add(b, uint32(h)+24))
	gy = *(*int32)(unsafe.Add(b, uint32(h)+28))
	gz = *(*int32)(unsafe.Add(b, uint32(h)+32))
	gA = *(*int32)(unsafe.Add(b, uint32(h)+36))
	gB = *(*int32)(unsafe.Add(b, uint32(h)+40))
	gC = *(*int32)(unsafe.Add(b, uint32(h)+4))
	aV = gs
	aW = gC
	aX = gt
	aY = gu
	o = gv
	cj = gw
	aZ = gx
	ck = gy
	ad = gz
	a0 = gA
	a1 = gB
	goto g
d:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(b, uint32(g9)))
	*(*int32)(unsafe.Add(b, uint32(ha))) = fd
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(b, uint32(hc)))
	*(*int32)(unsafe.Add(b, uint32(hb))) = hd + 4
	he = m.G2
	i = *(*int32)(unsafe.Add(b, uint32(he)))
	*(*int32)(unsafe.Add(b, uint32(i))) = e8
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = e9
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = a9
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(b, uint32(i)+20)) = ba
	*(*int32)(unsafe.Add(b, uint32(i)+24)) = fa
	*(*int32)(unsafe.Add(b, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(b, uint32(i)+32)) = fb
	*(*int32)(unsafe.Add(b, uint32(i)+36)) = fc
	*(*int32)(unsafe.Add(b, uint32(i)+40)) = a1
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(b, uint32(hg)))
	*(*int32)(unsafe.Add(b, uint32(hf))) = hh + 44
	m.StepsLeft = a
	return
h:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(b, uint32(gF)))
	*(*int32)(unsafe.Add(b, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(b, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(b, uint32(gI)))
	a2 = gJ
	goto i
j:
	a3 = aV
	a4 = aW
	a6 = aX
	a8 = aY
	ae = a3
	p = a4
	a5 = a6
	a7 = a8
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ae) < uint32(p) {
		a3 = p
		a4 = ae
		a6 = a7
		a8 = a5
		ae = a3
		p = a4
		a5 = a6
		a7 = a8
		goto y
	}
	cl = p - 1
	af = p
	v = ae
	ag = cl
	a9 = a5
	ba = a7
	cm = base.B2i32(67108864 <= uint32(cl))
	w = p
	goto k
l:
	if cm != 0 {
		eP = ag
		eQ = aZ
		bY = ad
		eR = a0
		goto q
	}
	cn = base.I32_clz(ag)
	co = 33 - cn
	ah = int32(9) << (uint(co) % 32)
	c = co
	x = cn
	goto m
n:
	m.StepsLeft = a - 1
	gN = Fn5554(m, ah, 4)
	b = m.M
	a = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e8 = af
		e9 = ah
		fa = c
		fb = ad
		fc = x
		fd = 0
		goto d
	}
	g = gN
	goto o
p:
	cq = 2
	f = g + int32(3)<<(uint(c)%32)<<(uint(cq)%32)
	bb = af << (uint(cq) % 32)
	if bb != 0 {
		goto z
	}
A:
	cr = 1
	q = cr << (uint(c) % 32)
	y = q - w
	cs = y << 2
	if cs != 0 {
		goto B
	}
C:
	bc = cr
	z = 1
	A = 24
	bd = 17
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z&A == 0 {
		goto E
	}
	fe = base.I64_extend_i32_u(bd)
	hi = base.I64_rem_u_s(fe*base.I64_extend_i32_u(bc), int64(3221225473))
	ct = base.I32_wrap_i64(hi)
	if z == A {
		goto F
	}
	cu = ct
	cv = z ^ A
	b5 = fe
G:
	hj = base.I64_rem_u_s(b5*b5, int64(3221225473))
	bc = cu
	z = z << 1
	A = cv
	bd = base.I32_wrap_i64(hj)
	goto D
z:
	base.MemoryCopy(m, f, ba, bb)
	goto A
B:
	base.MemoryFill(m, bb+f, int32(0), cs)
	goto C
F:
	be = 1
	r = be << (uint(x-6) % 32)
	bf = ct
	B = be
	C = r
	bg = be
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B&C == 0 {
		goto I
	}
	ff = base.I64_extend_i32_u(bf)
	hk = base.I64_rem_u_s(ff*base.I64_extend_i32_u(bg), int64(3221225473))
	bh = base.I32_wrap_i64(hk)
	if B == C {
		goto J
	}
	cw = B ^ C
	cx = bh
	b6 = ff
K:
	hl = base.I64_rem_u_s(b6*b6, int64(3221225473))
	bf = base.I32_wrap_i64(hl)
	B = B << 1
	C = cw
	bg = cx
	goto H
E:
	cu = bc
	cv = A
	b5 = base.I64_extend_i32_u(bd)
	goto G
J:
	cy = int32(4) << (uint(c) % 32)
	e = g + cy<<2
	d = 32 - x
	bi = -1073741823
	if d <= 0 {
		goto L
	}
	fg = base.I64_extend_i32_u(bh)
	hm = base.I64_rem_u_s(fg*fg, base.I64_extend_i32_u(bi))
	m.StepsLeft = a - 1
	Fn598(m, c, f, e, g, d-1, base.I32_wrap_i64(hm), bi)
	b = m.M
	a = m.StepsLeft
	cz = e
M:
	cA = 1
	cB = cA << (uint(c-cA) % 32)
	ai = c + (d ^ -1)
	cC = int32(uint32(cB) >> (uint(ai) % 32))
	if cC != 0 {
		goto N
	}
O:
	cL = 1
	bj = cL
	D = cL
	E = 26
	bk = 17
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D&E == 0 {
		goto Q
	}
	fn = base.I64_extend_i32_u(bk)
	hr = base.I64_rem_u_s(fn*base.I64_extend_i32_u(bj), int64(3489660929))
	cM = base.I32_wrap_i64(hr)
	if D == E {
		goto R
	}
	cN = cM
	cO = D ^ E
	b7 = fn
S:
	hs = base.I64_rem_u_s(b7*b7, int64(3489660929))
	bj = cN
	D = D << 1
	E = cO
	bk = base.I32_wrap_i64(hs)
	goto P
I:
	cw = C
	cx = bg
	b6 = base.I64_extend_i32_u(bf)
	goto K
L:
	cz = f
	goto M
N:
	cD = int32(1) << (uint(ai) % 32)
	cE = 2
	fh = base.I64_extend_i32_u(bh)
	aN = base.I64_extend_i32_u(bi)
	cF = -1073741824
	aj = 0
	fi = 1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = fi & 4294967295
	cG = 2
	fk = base.I64_extend_i32_u(cF)
	ak = cz + aj<<1<<(uint(ai)%32)<<(uint(cG)%32)
	cH = cD
	al = g + aj<<(uint(ai)%32)<<(uint(cG)%32)
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fl = int64(*(*uint32)(unsafe.Add(b, uint32(ak))))
	fm = int64(*(*uint32)(unsafe.Add(b, uint32(ak+cD<<(uint(cE)%32)))))
	hn = base.I64_rem_u_s(fl+fm*fk, aN)
	*(*uint32)(unsafe.Add(b, uint32(al+cB<<(uint(cE)%32)))) = uint32(hn)
	ho = base.I64_rem_u_s(fl+fm*fj, aN)
	*(*uint32)(unsafe.Add(b, uint32(al))) = uint32(ho)
	cI = 4
	cJ = cH - 1
	if cJ != 0 {
		ak = ak + cI
		cH = cJ
		al = al + cI
		goto U
	}
	hp = base.I64_rem_u_s(fh*fj, aN)
	hq = base.I64_rem_u_s(fh*fk, aN)
	cK = aj + 1
	if cK != cC {
		cF = base.I32_wrap_i64(hq)
		aj = cK
		fi = hp
		goto T
	}
	goto O
R:
	cP = 1
	bl = cM
	F = cP
	G = r
	bm = cP
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F&G == 0 {
		goto W
	}
	fo = base.I64_extend_i32_u(bl)
	ht = base.I64_rem_u_s(fo*base.I64_extend_i32_u(bm), int64(3489660929))
	bn = base.I32_wrap_i64(ht)
	if F == G {
		goto X
	}
	cQ = F ^ G
	cR = bn
	b8 = fo
Y:
	hu = base.I64_rem_u_s(b8*b8, int64(3489660929))
	bl = base.I32_wrap_i64(hu)
	F = F << 1
	G = cQ
	bm = cR
	goto V
Q:
	cN = bj
	cO = E
	b7 = base.I64_extend_i32_u(bk)
	goto S
X:
	bo = g + q<<2
	bp = -805306367
	if d <= 0 {
		goto Z
	}
	fp = base.I64_extend_i32_u(bn)
	hv = base.I64_rem_u_s(fp*fp, base.I64_extend_i32_u(bp))
	m.StepsLeft = a - 1
	Fn598(m, c, f, e, bo, d-1, base.I32_wrap_i64(hv), bp)
	b = m.M
	a = m.StepsLeft
	cS = e
aa:
	cT = 1
	cU = cT << (uint(c-cT) % 32)
	am = c + (d ^ -1)
	cV = int32(uint32(cU) >> (uint(am) % 32))
	if cV != 0 {
		goto ab
	}
ac:
	c4 = 1
	bq = c4
	H = c4
	I = 29
	br = 17
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H&I == 0 {
		goto ae
	}
	fw = base.I64_extend_i32_u(br)
	hA = base.I64_rem_u_s(fw*base.I64_extend_i32_u(bq), int64(3892314113))
	c5 = base.I32_wrap_i64(hA)
	if H == I {
		goto af
	}
	c6 = c5
	c7 = H ^ I
	b9 = fw
ag:
	hB = base.I64_rem_u_s(b9*b9, int64(3892314113))
	bq = c6
	H = H << 1
	I = c7
	br = base.I32_wrap_i64(hB)
	goto ad
W:
	cQ = G
	cR = bm
	b8 = base.I64_extend_i32_u(bl)
	goto Y
Z:
	cS = f
	goto aa
ab:
	cW = int32(1) << (uint(am) % 32)
	cX = 2
	fq = base.I64_extend_i32_u(bn)
	aO = base.I64_extend_i32_u(bp)
	cY = -805306368
	an = 0
	fr = 1
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = fr & 4294967295
	cZ = 2
	ft = base.I64_extend_i32_u(cY)
	ao = cS + an<<1<<(uint(am)%32)<<(uint(cZ)%32)
	c0 = cW
	ap = bo + an<<(uint(am)%32)<<(uint(cZ)%32)
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fu = int64(*(*uint32)(unsafe.Add(b, uint32(ao))))
	fv = int64(*(*uint32)(unsafe.Add(b, uint32(ao+cW<<(uint(cX)%32)))))
	hw = base.I64_rem_u_s(fu+fv*ft, aO)
	*(*uint32)(unsafe.Add(b, uint32(ap+cU<<(uint(cX)%32)))) = uint32(hw)
	hx = base.I64_rem_u_s(fu+fv*fs, aO)
	*(*uint32)(unsafe.Add(b, uint32(ap))) = uint32(hx)
	c1 = 4
	c2 = c0 - 1
	if c2 != 0 {
		ao = ao + c1
		c0 = c2
		ap = ap + c1
		goto ai
	}
	hy = base.I64_rem_u_s(fq*fs, aO)
	hz = base.I64_rem_u_s(fq*ft, aO)
	c3 = an + 1
	if c3 != cV {
		cY = base.I32_wrap_i64(hz)
		an = c3
		fr = hy
		goto ah
	}
	goto ac
af:
	c8 = 1
	bs = c5
	J = c8
	K = r
	bt = c8
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J&K == 0 {
		goto ak
	}
	fx = base.I64_extend_i32_u(bs)
	hC = base.I64_rem_u_s(fx*base.I64_extend_i32_u(bt), int64(3892314113))
	bu = base.I32_wrap_i64(hC)
	if J == K {
		goto al
	}
	c9 = J ^ K
	da = bu
	ca = fx
am:
	hD = base.I64_rem_u_s(ca*ca, int64(3892314113))
	bs = base.I32_wrap_i64(hD)
	J = J << 1
	K = c9
	bt = da
	goto aj
ae:
	c6 = bq
	c7 = I
	b9 = base.I64_extend_i32_u(br)
	goto ag
al:
	db = 2
	bv = g + db<<(uint(c)%32)<<(uint(db)%32)
	bw = -402653183
	if d <= 0 {
		goto an
	}
	fy = base.I64_extend_i32_u(bu)
	hE = base.I64_rem_u_s(fy*fy, base.I64_extend_i32_u(bw))
	m.StepsLeft = a - 1
	Fn598(m, c, f, e, bv, d-1, base.I32_wrap_i64(hE), bw)
	b = m.M
	a = m.StepsLeft
	dc = e
ao:
	dd = 1
	de = dd << (uint(c-dd) % 32)
	aq = c + (d ^ -1)
	df = int32(uint32(de) >> (uint(aq) % 32))
	if df != 0 {
		goto ap
	}
aq:
	bx = v + w
	do = bx << 2
	if do != 0 {
		goto ar
	}
as:
	dp = v - 1
	dq = y + dp
	dr = base.I32_div_u_s(dq, y)
	if uint32(dq) < uint32(dp) {
		t = g
		u = bx
		goto c
	}
	n = 2
	ds = g + int32(8)<<(uint(c)%32)<<(uint(n)%32)
	dt = g + int32(7)<<(uint(c)%32)<<(uint(n)%32)
	du = g + int32(6)<<(uint(c)%32)<<(uint(n)%32)
	k = g + int32(5)<<(uint(c)%32)<<(uint(n)%32)
	by = q & 2147483646
	au = j
	bz = o + 4
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dv = y * au
	if au == dr-1 {
		goto au
	}
	bA = y
av:
	bB = bA << 2
	if bB != 0 {
		goto aw
	}
ax:
	dw = (q - bA) << 2
	if dw != 0 {
		goto ay
	}
az:
	dx = 1
	bC = dx
	L = dx
	N = 24
	bD = 17
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L&N == 0 {
		goto aB
	}
	fF = base.I64_extend_i32_u(bD)
	hJ = base.I64_rem_u_s(fF*base.I64_extend_i32_u(bC), int64(3221225473))
	dy = base.I32_wrap_i64(hJ)
	if L == N {
		goto aC
	}
	dz = dy
	dA = L ^ N
	cb = fF
aD:
	hK = base.I64_rem_u_s(cb*cb, int64(3221225473))
	bC = dz
	L = L << 1
	N = dA
	bD = base.I32_wrap_i64(hK)
	goto aA
ak:
	c9 = K
	da = bt
	ca = base.I64_extend_i32_u(bs)
	goto am
an:
	dc = f
	goto ao
ap:
	dg = int32(1) << (uint(aq) % 32)
	dh = 2
	fz = base.I64_extend_i32_u(bu)
	aP = base.I64_extend_i32_u(bw)
	di = -402653184
	ar = 0
	fA = 1
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fB = fA & 4294967295
	dj = 2
	fC = base.I64_extend_i32_u(di)
	as = dc + ar<<1<<(uint(aq)%32)<<(uint(dj)%32)
	dk = dg
	at = bv + ar<<(uint(aq)%32)<<(uint(dj)%32)
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fD = int64(*(*uint32)(unsafe.Add(b, uint32(as))))
	fE = int64(*(*uint32)(unsafe.Add(b, uint32(as+dg<<(uint(dh)%32)))))
	hF = base.I64_rem_u_s(fD+fE*fC, aP)
	*(*uint32)(unsafe.Add(b, uint32(at+de<<(uint(dh)%32)))) = uint32(hF)
	hG = base.I64_rem_u_s(fD+fE*fB, aP)
	*(*uint32)(unsafe.Add(b, uint32(at))) = uint32(hG)
	dl = 4
	dm = dk - 1
	if dm != 0 {
		as = as + dl
		dk = dm
		at = at + dl
		goto aF
	}
	hH = base.I64_rem_u_s(fz*fB, aP)
	hI = base.I64_rem_u_s(fz*fC, aP)
	dn = ar + 1
	if dn != df {
		di = base.I32_wrap_i64(hI)
		ar = dn
		fA = hH
		goto aE
	}
	goto aq
ar:
	base.MemoryFill(m, o, int32(0), do)
	goto as
aG:
	t = g
	u = bx
	goto c
au:
	bA = v - dv
	goto av
aw:
	base.MemoryCopy(m, f, dv<<2+a9, bB)
	goto ax
ay:
	base.MemoryFill(m, bB+f, int32(0), dw)
	goto az
aC:
	dB = 1
	bE = dy
	O = dB
	P = r
	bF = dB
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O&P == 0 {
		goto aI
	}
	fG = base.I64_extend_i32_u(bE)
	hL = base.I64_rem_u_s(fG*base.I64_extend_i32_u(bF), int64(3221225473))
	bG = base.I32_wrap_i64(hL)
	if O == P {
		goto aJ
	}
	dC = O ^ P
	dD = bG
	cc = fG
aK:
	hM = base.I64_rem_u_s(cc*cc, int64(3221225473))
	bE = base.I32_wrap_i64(hM)
	O = O << 1
	P = dC
	bF = dD
	goto aH
aB:
	dz = bC
	dA = N
	cb = base.I64_extend_i32_u(bD)
	goto aD
aJ:
	bH = -1073741823
	if d <= 0 {
		goto aL
	}
	fH = base.I64_extend_i32_u(bG)
	hN = base.I64_rem_u_s(fH*fH, base.I64_extend_i32_u(bH))
	m.StepsLeft = a - 1
	Fn598(m, c, f, k, e, d-1, base.I32_wrap_i64(hN), bH)
	b = m.M
	a = m.StepsLeft
	dE = k
aM:
	dF = 1
	dG = dF << (uint(c-dF) % 32)
	av = c + (d ^ -1)
	dH = int32(uint32(dG) >> (uint(av) % 32))
	if dH != 0 {
		goto aN
	}
aO:
	Q = g
	dQ = by
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hS = int64(*(*uint32)(unsafe.Add(b, uint32(Q))))
	bI = Q + cy<<(uint(n)%32)
	hT = int64(*(*uint32)(unsafe.Add(b, uint32(bI))))
	fO = 3221225473
	hU = base.I64_rem_u_s(hS*hT, fO)
	*(*uint32)(unsafe.Add(b, uint32(bI))) = uint32(hU)
	dR = 4
	hV = int64(*(*uint32)(unsafe.Add(b, uint32(Q+dR))))
	dS = bI + dR
	hW = int64(*(*uint32)(unsafe.Add(b, uint32(dS))))
	hX = base.I64_rem_u_s(hV*hW, fO)
	*(*uint32)(unsafe.Add(b, uint32(dS))) = uint32(hX)
	dT = dQ - 2
	if dT != 0 {
		Q = Q + 8
		dQ = dT
		goto aP
	}
	m.StepsLeft = a - 1
	Fn599(m, c, e, du, k, 24, -1)
	b = m.M
	a = m.StepsLeft
	dU = 1
	bJ = dU
	R = dU
	S = 26
	bK = 17
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R&S == 0 {
		goto aR
	}
	fP = base.I64_extend_i32_u(bK)
	hY = base.I64_rem_u_s(fP*base.I64_extend_i32_u(bJ), int64(3489660929))
	dV = base.I32_wrap_i64(hY)
	if R == S {
		goto aS
	}
	dW = dV
	dX = R ^ S
	cd = fP
aT:
	hZ = base.I64_rem_u_s(cd*cd, int64(3489660929))
	bJ = dW
	R = R << 1
	S = dX
	bK = base.I32_wrap_i64(hZ)
	goto aQ
aI:
	dC = P
	dD = bF
	cc = base.I64_extend_i32_u(bE)
	goto aK
aL:
	dE = f
	goto aM
aN:
	dI = int32(1) << (uint(av) % 32)
	dJ = 2
	fI = base.I64_extend_i32_u(bG)
	aQ = base.I64_extend_i32_u(bH)
	dK = -1073741824
	aw = 0
	fJ = 1
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fK = fJ & 4294967295
	dL = 2
	fL = base.I64_extend_i32_u(dK)
	ax = dE + aw<<1<<(uint(av)%32)<<(uint(dL)%32)
	dM = dI
	ay = e + aw<<(uint(av)%32)<<(uint(dL)%32)
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fM = int64(*(*uint32)(unsafe.Add(b, uint32(ax))))
	fN = int64(*(*uint32)(unsafe.Add(b, uint32(ax+dI<<(uint(dJ)%32)))))
	hO = base.I64_rem_u_s(fM+fN*fL, aQ)
	*(*uint32)(unsafe.Add(b, uint32(ay+dG<<(uint(dJ)%32)))) = uint32(hO)
	hP = base.I64_rem_u_s(fM+fN*fK, aQ)
	*(*uint32)(unsafe.Add(b, uint32(ay))) = uint32(hP)
	dN = 4
	dO = dM - 1
	if dO != 0 {
		ax = ax + dN
		dM = dO
		ay = ay + dN
		goto aV
	}
	hQ = base.I64_rem_u_s(fI*fK, aQ)
	hR = base.I64_rem_u_s(fI*fL, aQ)
	dP = aw + 1
	if dP != dH {
		dK = base.I32_wrap_i64(hR)
		aw = dP
		fJ = hQ
		goto aU
	}
	goto aO
aS:
	dY = 1
	bL = dV
	T = dY
	U = r
	bM = dY
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T&U == 0 {
		goto aX
	}
	fQ = base.I64_extend_i32_u(bL)
	h0 = base.I64_rem_u_s(fQ*base.I64_extend_i32_u(bM), int64(3489660929))
	bN = base.I32_wrap_i64(h0)
	if T == U {
		goto aY
	}
	dZ = T ^ U
	d0 = bN
	ce = fQ
aZ:
	h1 = base.I64_rem_u_s(ce*ce, int64(3489660929))
	bL = base.I32_wrap_i64(h1)
	T = T << 1
	U = dZ
	bM = d0
	goto aW
aR:
	dW = bJ
	dX = S
	cd = base.I64_extend_i32_u(bK)
	goto aT
aY:
	bO = -805306367
	if d <= 0 {
		goto a0
	}
	fR = base.I64_extend_i32_u(bN)
	h2 = base.I64_rem_u_s(fR*fR, base.I64_extend_i32_u(bO))
	m.StepsLeft = a - 1
	Fn598(m, c, f, k, e, d-1, base.I32_wrap_i64(h2), bO)
	b = m.M
	a = m.StepsLeft
	d1 = k
a1:
	d2 = 1
	d3 = d2 << (uint(c-d2) % 32)
	az = c + (d ^ -1)
	d4 = int32(uint32(d3) >> (uint(az) % 32))
	if d4 != 0 {
		goto a2
	}
a3:
	aD = bo
	V = e
	ed = by
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h7 = int64(*(*uint32)(unsafe.Add(b, uint32(aD))))
	h8 = int64(*(*uint32)(unsafe.Add(b, uint32(V))))
	fY = 3489660929
	h9 = base.I64_rem_u_s(h7*h8, fY)
	*(*uint32)(unsafe.Add(b, uint32(V))) = uint32(h9)
	ee = 4
	ia = int64(*(*uint32)(unsafe.Add(b, uint32(aD+ee))))
	ef = V + ee
	ib = int64(*(*uint32)(unsafe.Add(b, uint32(ef))))
	ic = base.I64_rem_u_s(ia*ib, fY)
	*(*uint32)(unsafe.Add(b, uint32(ef))) = uint32(ic)
	eg = 8
	eh = ed - 2
	if eh != 0 {
		aD = aD + eg
		V = V + eg
		ed = eh
		goto a4
	}
	m.StepsLeft = a - 1
	Fn599(m, c, e, dt, k, 26, -1)
	b = m.M
	a = m.StepsLeft
	ei = 1
	bP = ei
	W = ei
	X = 29
	bQ = 17
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W&X == 0 {
		goto a6
	}
	fZ = base.I64_extend_i32_u(bQ)
	id = base.I64_rem_u_s(fZ*base.I64_extend_i32_u(bP), int64(3892314113))
	ej = base.I32_wrap_i64(id)
	if W == X {
		goto a7
	}
	ek = ej
	el = W ^ X
	cf = fZ
a8:
	ie = base.I64_rem_u_s(cf*cf, int64(3892314113))
	bP = ek
	W = W << 1
	X = el
	bQ = base.I32_wrap_i64(ie)
	goto a5
aX:
	dZ = U
	d0 = bM
	ce = base.I64_extend_i32_u(bL)
	goto aZ
a0:
	d1 = f
	goto a1
a2:
	d5 = int32(1) << (uint(az) % 32)
	d6 = 2
	fS = base.I64_extend_i32_u(bN)
	aR = base.I64_extend_i32_u(bO)
	d7 = -805306368
	aA = 0
	fT = 1
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fU = fT & 4294967295
	d8 = 2
	fV = base.I64_extend_i32_u(d7)
	aB = d1 + aA<<1<<(uint(az)%32)<<(uint(d8)%32)
	d9 = d5
	aC = e + aA<<(uint(az)%32)<<(uint(d8)%32)
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int64(*(*uint32)(unsafe.Add(b, uint32(aB))))
	fX = int64(*(*uint32)(unsafe.Add(b, uint32(aB+d5<<(uint(d6)%32)))))
	h3 = base.I64_rem_u_s(fW+fX*fV, aR)
	*(*uint32)(unsafe.Add(b, uint32(aC+d3<<(uint(d6)%32)))) = uint32(h3)
	h4 = base.I64_rem_u_s(fW+fX*fU, aR)
	*(*uint32)(unsafe.Add(b, uint32(aC))) = uint32(h4)
	ea = 4
	eb = d9 - 1
	if eb != 0 {
		aB = aB + ea
		d9 = eb
		aC = aC + ea
		goto ba
	}
	h5 = base.I64_rem_u_s(fS*fU, aR)
	h6 = base.I64_rem_u_s(fS*fV, aR)
	ec = aA + 1
	if ec != d4 {
		d7 = base.I32_wrap_i64(h6)
		aA = ec
		fT = h5
		goto a9
	}
	goto a3
a7:
	em = 1
	bR = ej
	Y = em
	Z = r
	bS = em
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y&Z == 0 {
		goto bc
	}
	f0 = base.I64_extend_i32_u(bR)
	ig = base.I64_rem_u_s(f0*base.I64_extend_i32_u(bS), int64(3892314113))
	bT = base.I32_wrap_i64(ig)
	if Y == Z {
		goto bd
	}
	en = Y ^ Z
	eo = bT
	cg = f0
be:
	ih = base.I64_rem_u_s(cg*cg, int64(3892314113))
	bR = base.I32_wrap_i64(ih)
	Y = Y << 1
	Z = en
	bS = eo
	goto bb
a6:
	ek = bP
	el = X
	cf = base.I64_extend_i32_u(bQ)
	goto a8
bd:
	bU = -402653183
	if d <= 0 {
		goto bf
	}
	f1 = base.I64_extend_i32_u(bT)
	ii = base.I64_rem_u_s(f1*f1, base.I64_extend_i32_u(bU))
	m.StepsLeft = a - 1
	Fn598(m, c, f, k, e, d-1, base.I32_wrap_i64(ii), bU)
	b = m.M
	a = m.StepsLeft
	ep = k
bg:
	eq = 1
	er = eq << (uint(c-eq) % 32)
	aE = c + (d ^ -1)
	es = int32(uint32(er) >> (uint(aE) % 32))
	if es != 0 {
		goto bh
	}
bi:
	aI = bv
	aa = e
	eB = by
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	in = int64(*(*uint32)(unsafe.Add(b, uint32(aI))))
	io = int64(*(*uint32)(unsafe.Add(b, uint32(aa))))
	f8 = 3892314113
	ip = base.I64_rem_u_s(in*io, f8)
	*(*uint32)(unsafe.Add(b, uint32(aa))) = uint32(ip)
	eC = 4
	iq = int64(*(*uint32)(unsafe.Add(b, uint32(aI+eC))))
	eD = aa + eC
	ir = int64(*(*uint32)(unsafe.Add(b, uint32(eD))))
	is = base.I64_rem_u_s(iq*ir, f8)
	*(*uint32)(unsafe.Add(b, uint32(eD))) = uint32(is)
	eE = 8
	eF = eB - 2
	if eF != 0 {
		aI = aI + eE
		aa = aa + eE
		eB = eF
		goto bj
	}
	m.StepsLeft = a - 1
	Fn599(m, c, e, ds, k, 29, -1)
	b = m.M
	a = m.StepsLeft
	bV = du
	s = bz
	bW = dt
	bX = ds
	eG = q
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f9 = int64(*(*uint32)(unsafe.Add(b, uint32(bW))))
	aT = 3892314113
	it = base.I64_rem_u_s(f9*1297437912, aT)
	ch = int64(*(*uint32)(unsafe.Add(b, uint32(bV))))
	iu = base.I64_rem_u_s(ch*3113851359, aT)
	iv = int64(*(*uint32)(unsafe.Add(b, uint32(bX))))
	iw = base.I64_rem_u_s(iv*3373338954, aT)
	ga = f9*13 + ch*3489660916
	aU = 3489660929
	gb = base.I64_div_u_s(ga, aU)
	ix = base.I64_rem_u_s(it+iu+iw+gb, aT)
	eH = base.I32_wrap_i64(ix)
	eI = 1000000000
	eJ = base.I32_div_u_s(eH, eI)
	gc = ga - gb*aU + base.I64_extend_i32_u(eH-eJ*eI)*aU
	l = 1000000000
	gd = base.I64_div_u_s(gc, l)
	ci = 3221225473
	ge = (gc-gd*l)*ci + ch
	gf = base.I64_div_u_s(ge, l)
	gg = base.I64_extend_i32_u(eJ)*aU + gd
	gh = base.I64_div_u_s(gg, l)
	gi = gf + (gg-gh*l)*ci
	gj = base.I64_div_u_s(gi, l)
	gk = gi - gj*l
	gl = ge - gf*l
	if gl != 0 {
		goto bl
	}
bm:
	eK = base.I32_wrap_i64(gj + gh*ci)
	if gk != 0 {
		goto bn
	}
bo:
	if eK != 0 {
		goto bp
	}
bq:
	aJ = 4
	eN = eG - 1
	if eN != 0 {
		bV = bV + aJ
		s = s + aJ
		bW = bW + aJ
		bX = bX + aJ
		eG = eN
		goto bk
	}
	eO = au + 1
	if uint32(eO) < uint32(dr) {
		au = eO
		bz = bz + (q<<(uint(n)%32) - w<<(uint(n)%32))
		goto at
	}
	goto aG
bc:
	en = Z
	eo = bS
	cg = base.I64_extend_i32_u(bR)
	goto be
bf:
	ep = f
	goto bg
bh:
	et = int32(1) << (uint(aE) % 32)
	eu = 2
	f2 = base.I64_extend_i32_u(bT)
	aS = base.I64_extend_i32_u(bU)
	ev = -402653184
	aF = 0
	f3 = 1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f4 = f3 & 4294967295
	ew = 2
	f5 = base.I64_extend_i32_u(ev)
	aG = ep + aF<<1<<(uint(aE)%32)<<(uint(ew)%32)
	ex = et
	aH = e + aF<<(uint(aE)%32)<<(uint(ew)%32)
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = int64(*(*uint32)(unsafe.Add(b, uint32(aG))))
	f7 = int64(*(*uint32)(unsafe.Add(b, uint32(aG+et<<(uint(eu)%32)))))
	ij = base.I64_rem_u_s(f6+f7*f5, aS)
	*(*uint32)(unsafe.Add(b, uint32(aH+er<<(uint(eu)%32)))) = uint32(ij)
	ik = base.I64_rem_u_s(f6+f7*f4, aS)
	*(*uint32)(unsafe.Add(b, uint32(aH))) = uint32(ik)
	ey = 4
	ez = ex - 1
	if ez != 0 {
		aG = aG + ey
		ex = ez
		aH = aH + ey
		goto bs
	}
	il = base.I64_rem_u_s(f2*f4, aS)
	im = base.I64_rem_u_s(f2*f5, aS)
	eA = aF + 1
	if eA != es {
		ev = base.I32_wrap_i64(im)
		aF = eA
		f3 = il
		goto br
	}
	goto bi
bl:
	gQ = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = gQ + base.I32_wrap_i64(gl)
	goto bm
bn:
	eL = s - 4
	gR = *(*int32)(unsafe.Add(b, uint32(eL)))
	*(*int32)(unsafe.Add(b, uint32(eL))) = gR + base.I32_wrap_i64(gk)
	goto bo
bp:
	eM = s - 8
	gS = *(*int32)(unsafe.Add(b, uint32(eM)))
	*(*int32)(unsafe.Add(b, uint32(eM))) = gS + eK
	goto bq
r:
	gU = *(*int32)(unsafe.Add(b, _consts[0]))
	bZ = gU
	goto s
t:
	m.StepsLeft = a - 1
	Fn4979(m, bZ, 16884400, 0)
	b = m.M
	a = m.StepsLeft
	eS = 1
	gW = m.G1
	if gW == eS {
		e8 = bZ
		e9 = eP
		fa = eQ
		fb = bY
		fc = eR
		fd = eS
		goto d
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b0 = 0
	aK = u - 1
	if aK < b0 {
		goto e
	}
	if aK != 0 {
		goto bt
	}
	e3 = aK
	e4 = b0
bu:
	e5 = o + e3<<2
	g1 = *(*int32)(unsafe.Add(b, uint32(e5)))
	g2 = base.I32_rem_u_s(e4+g1, int32(1000000000))
	*(*int32)(unsafe.Add(b, uint32(e5))) = g2
e:
	g3 = m.G0
	b2 = g3 - 16
	m.G0 = b2
	if t == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(b, _consts[1]))
	if g4 != 0 {
		goto bv
	}
	m.StepsLeft = a - 1
	Fn12630(m, t)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = b2 + 16
	goto x
bt:
	eT = aK
	ab = o + u<<2 - 8
	eU = b0
	eV = u & -2
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eW = ab + 4
	gZ = *(*int32)(unsafe.Add(b, uint32(eW)))
	eX = eU + gZ
	aL = 1000000000
	eY = base.I32_div_u_s(eX, aL)
	*(*int32)(unsafe.Add(b, uint32(eW))) = eX - eY*aL
	g0 = *(*int32)(unsafe.Add(b, uint32(ab)))
	eZ = eY + g0
	b1 = base.I32_div_u_s(eZ, aL)
	*(*int32)(unsafe.Add(b, uint32(ab))) = eZ - b1*aL
	e0 = 2
	e1 = eT - e0
	e2 = eV - e0
	if e2 != 0 {
		eT = e1
		ab = ab - 8
		eU = b1
		eV = e2
		goto bw
	}
	if u&1 == 0 {
		goto e
	}
	e3 = e1
	e4 = b1
	goto bu
bv:
	e6 = *(*int32)(unsafe.Add(b, _consts[2]))
	if e6 == 0 {
		goto bx
	}
	ac = e6
by:
	if ac == 0 {
		aM = ac
		goto a
	}
	g6 = *(*int32)(unsafe.Add(b, _consts[3]))
	if g6 != 0 {
		aM = ac
		goto a
	}
	g7 = *(*int32)(unsafe.Add(b, uint32(ac+328)))
	m.StepsLeft = a - 1
	Fn5640(m, g7, t)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	g8 = Fn5522(m, aM)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, g8, t)
	b = m.M
	a = m.StepsLeft
	goto b
bx:
	m.StepsLeft = a - 1
	b3 = Fn11031(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(b2)+12)) = b3
	b4 = 0
	if b3 == b4 {
		aM = b4
		goto a
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(b3+28)))
	if e7 == 0 {
		aM = b4
		goto a
	}
	g5 = *(*int32)(unsafe.Add(b, uint32(e7+12)))
	ac = g5
	goto by
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, dA, dB, dC, dD, dE, l, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, c, b, Q, h, aP, bN, bO, aQ, aR, aS, aT, aU, dR int32
	var dS, dT, dU, dV, dW, dX, J, dY, dZ, bP, d0, d, R, d1, bQ, d2 int32
	var bR, d3, d4, al, d5, d6, bS, bT, d7, p, bU, d8, bV, d9, bW, ea int32
	var eb, ec, bX, ed, bY, ee, bZ, am, A, an, r, S, s, ao, ap, ef int32
	var eg, b0, aV, eh, b1, aW, aX, t, K, ei, ej, b2, ek, aq, el, em int32
	var o, en, eo, b3, ep, eq, b4, er, aY, es, b5, aZ, T, U, ar, V int32
	var et, eu, ev, as, ew, B, b6, b7, b8, b9, ca, ex, ey, ez, cb, cc int32
	var a0, a1, eA, cd, a2, W, C, a3, X, D, eB, eC, eD, a4, eE, E int32
	var eF, ce, eG, eH, cf, a5, eI, cg, a6, at, a7, au, eJ, eK, eL, av int32
	var eM, eN, ch, ci, a8, a9, cj, ba, bb, eO, bc, eP, ck, cl, Y, cm int32
	var i, bd, H, g, eQ, cn, eR, co, cp, aw, cq, be, ax, cr, bf, bg int32
	var bh, ay, cs, az, aA, ct, F, eS, aB, eT, aC, eU, cu, aD, eV, bi int32
	var L, cv, cw, cx, cy, bj, cz, cA, cB, bk, cC, cD, eW, Z, N, eX int32
	var aE, eY, aF, eZ, cE, aG, e0, bl, O, cF, cG, cH, cI, bm, cJ, cK int32
	var cL, bn, cM, cN, e1, aa, aH, cO, bo, cP, cQ, ab, cR, e2, e3, e4 int32
	var cS, cT, cU, e5, cV, cW, cX, bp, bq, br, bs, bt, cY, bu, e6, bv int32
	var aI, bw, bx, by, bz, bA, e7, e8, cZ, c0, c1, c2, f, j, aJ, I int32
	var u, k, ac, e9, aK, c3, fa, c4, fb, bB, c5, fc, fd, fe, bC, bD int32
	var ff, c6, fg, c7, fh, fi, fj, fk, fl, fm, c8, fn, c9, fo, da, fp int32
	var db, fq, dc, dd, fr, de, df, dg, bE, bF, dh, fs, di, ft, fu, fv int32
	var fw, dj, fx, dk, dl, dm, dn, aL, aM, aN, bG, aO, fy, bH, bI, bJ int32
	var bK, bL, fz, do, dp, dq, G, v, w, x, y, fA, bM, fB, dr, z int32
	var fC, ad, ae, af, ag, ah, ai, aj, ak, fD, fE, fF, fG, fH, fI, n int32
	var fJ, fK, fL int32
	var P, fM, fN, ds, fO, fP, fQ, fR, dt, fS, fT, fU, du, fV, fW, dv int64
	var fX, fY, dw, fZ, dx, f0, dy, f1, dz, f2, f3, f4, f5, f6 int64
	q = 0
	dA = m.G1
	if dA == 2 {
		goto q
	}
	c = l0
	b = l1
	Q = l2
	h = l3
	aP = q
	bN = q
	bO = q
	aQ = q
	aR = q
	aS = q
	aT = q
	aU = q
r:
	dR = m.G1
	if dR == 2 {
		goto s
	}
	J = q
t:
	dY = m.G1
	if dY == 0 {
		goto u
	}
	d = bN
	R = bO
v:
	d1 = m.G1
	if R != 0 {
		goto w
	}
	bQ = 1
x:
	if bQ != 0 {
		goto y
	}
	bT = R
z:
	d7 = m.G1
	if d7 == 0 {
		goto A
	}
	A = aP
	an = bT
	r = aQ
	S = aR
	s = aS
	ao = aT
	ap = aU
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	aW = A
	aX = an
	t = ao
	K = ap
D:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(J == 1) != 0 {
		goto E
	}
	aq = aX
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	aZ = aW
	T = aq
	U = r
	ar = S
	V = K
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(J == 2) != 0 {
		goto I
	}
	as = aZ
J:
	ew = m.G1
	if ew == 0 {
		goto K
	}
	B = as
	b6 = T
	b7 = U
	b8 = ar
	b9 = t
	ca = V
L:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	a2 = B
	W = b6
	C = b7
	a3 = b8
	X = b9
	D = ca
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(J == 3) != 0 {
		goto O
	}
	a4 = a2
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	a6 = a4
	at = W
	a7 = a3
	au = X
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(J == 4) != 0 {
		goto S
	}
	av = a6
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	ch = av
V:
	ci = ch
	a8 = at
	a9 = C
	cj = a7
	ba = au
	bb = D
W:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	ck = ci
	cl = cj
Y:
	Y = ck
	cm = a8
	i = a9
	bd = cl
	H = ba
	g = bb
Z:
	eQ = m.G1
	if eQ != 0 {
		goto aa
	}
	if i == 0 {
		goto ab
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eR != 0 {
		goto ac
	}
	if i != 0 {
		goto ad
	}
ae:
	if g != 0 {
		bv = Y
		aI = g
		bw = i
		bx = bd
		by = s
		bz = H
		bA = g
		goto j
	}
	cV = 0
	cW = cV
	cX = cV
af:
	bp = Y
	bq = i
	br = cW
	bs = s
	bt = H
	cY = g
	bu = cX
ag:
	e6 = m.G1
	if e6 == 0 {
		goto ah
	}
	bv = bp
	aI = bu
	bw = bq
	bx = br
	by = bs
	bz = bt
	bA = cY
j:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	c0 = bx
	c1 = by
	c2 = bA
aj:
	f = bv
	j = aI
	aJ = bw
	I = c0
	u = c1
	k = bz
	ac = c2
h:
	e9 = m.G1
	if e9 == 0 {
		goto ak
	}
	dl = h
	dm = j
	dn = aJ
al:
	aL = dl
	aM = dm
	aN = dn
	bG = k
	aO = ac
k:
	fy = m.G1
	if fy == 0 {
		goto am
	}
	bH = aL
	bI = aM
	bJ = aN
	bK = bG
	bL = aO
l:
	fz = m.G1
	if fz == 0 {
		goto an
	}
	dp = bI
	dq = bJ
ao:
	G = bH
	v = dp
	w = dq
	x = bK
	y = bL
b:
	fA = m.G1
	if fA == 0 {
		goto ap
	}
aq:
	bM = G
m:
	fB = m.G1
	if fB != 0 {
		goto ar
	}
	dr = 0
as:
	z = dr
a:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 48
	dE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = dF
	b = dQ
	Q = dG
	h = dH
	aP = dI
	bN = dJ
	bO = dK
	aQ = dL
	aR = dM
	aS = dN
	aT = dO
	aU = dP
	goto r
c:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = ak
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 48
	m.StepsLeft = e
	return 0
s:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	J = dX
	goto t
u:
	dZ = m.G0
	bP = dZ + -64
	m.G0 = bP
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	d = bP
	R = d0
	goto v
w:
	bQ = d1
	goto x
y:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(J == bR) != 0 {
		goto au
	}
	al = R
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	bS = al
ax:
	bT = bS
	goto z
au:
	m.StepsLeft = e - 1
	d3 = Fn1368(m, c)
	a = m.M
	e = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = aP
		ae = R
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = 0
		goto c
	}
	al = d3
	goto av
aw:
	d6 = base.B2i32(al == 0)
	if al == 0 {
		bM = h
		goto m
	}
	bS = d6
	goto ax
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if p == 0 {
		bM = h
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU != 18 {
		bZ = *(*int32)(unsafe.Add(a, uint32(p)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = bZ
		ds = *(*int64)(unsafe.Add(a, uint32(p)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ds
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ds
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = bZ
		am = 0
		A = p
		an = am
		r = bU - 19
		S = am
		s = 1
		ao = am
		ap = am
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bV = d8 - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bV
	d9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d9
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	ea = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	fM = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fN
	eb = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bW
	bX = 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ed + bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bY + 40
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(ee == 2)
	z = bX
	goto a
C:
	switch r {
	case 0:
	case 1:
		B = A
		b6 = an
		b7 = r
		b8 = S
		b9 = ao
		ca = ap
		goto L
	default:
		f = A
		j = an
		aJ = r
		I = S
		u = s
		k = ao
		ac = ap
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fO = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = A + 40
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aV
	eh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b1 = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b0
	aW = b1
	aX = b0
	t = eg
	K = aV
	goto D
E:
	m.StepsLeft = e - 1
	ej = Fn1368(m, c)
	a = m.M
	e = m.StepsLeft
	b2 = 1
	ek = m.G1
	if ek == b2 {
		ad = aW
		ae = aX
		af = r
		ag = S
		ah = s
		ai = t
		aj = K
		ak = b2
		goto c
	}
	aq = ej
	goto F
G:
	em = base.B2i32(aq == 0)
	if aq == 0 {
		bH = h
		bI = em
		bJ = r
		bK = t
		bL = K
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+144))
	en = base.B2i32(o == 0)
	if o == 0 {
		bH = h
		bI = en
		bJ = r
		bK = t
		bL = K
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if eo == 20 {
		ep = *(*int32)(unsafe.Add(a, uint32(o)+8))
		eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
		b4 = *(*int32)(unsafe.Add(a, uint32(o)+36))
		fP = *(*int64)(unsafe.Add(a, uint32(o)+28))
		er = *(*int32)(unsafe.Add(a, uint32(o)+24))
		fQ = *(*int64)(unsafe.Add(a, uint32(o)+16))
		aY = 0
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = o + 40
		*(*int32)(unsafe.Add(a, uint32(c)+156)) = aY
		es = *(*int32)(unsafe.Add(a, uint32(c)+152))
		b5 = es + 1
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
		*(*int64)(unsafe.Add(a, uint32(d))) = fQ
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = er
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = fP
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = b4
		aZ = b5
		T = aY
		U = eq
		ar = b4
		V = ep
		goto H
	}
	b3 = 0
	bp = o
	bq = r
	br = b3
	bs = 1
	bt = t
	cY = K
	bu = b3
	goto ag
I:
	m.StepsLeft = e - 1
	eu = Fn1368(m, c)
	a = m.M
	e = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ad = aZ
		ae = T
		af = U
		ag = ar
		ah = s
		ai = t
		aj = V
		ak = 2
		goto c
	}
	as = eu
	goto J
K:
	if as != 0 {
		ci = as
		a8 = T
		a9 = U
		cj = ar
		ba = t
		bb = V
		goto W
	}
	G = h
	v = T
	w = U
	x = t
	y = V
	goto b
M:
	ey = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fR = *(*int64)(unsafe.Add(a, uint32(B)+28))
	cc = B + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = B + 40
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a1
	eA = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cd = eA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cd
	*(*int64)(unsafe.Add(a, uint32(d))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb
	a2 = cd
	W = a1
	C = ez
	a3 = cb
	X = a0
	D = ey
	goto N
O:
	m.StepsLeft = e - 1
	eC = Fn1368(m, c)
	a = m.M
	e = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ad = a2
		ae = W
		af = C
		ag = a3
		ah = s
		ai = X
		aj = D
		ak = 3
		goto c
	}
	a4 = eC
	goto P
Q:
	if a4 == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eF = base.B2i32(E == 0)
	if E == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	eG = base.B2i32(ce != 19)
	if ce != 19 {
		Y = E
		cm = eG
		i = C
		bd = eF
		H = 0
		g = D
		goto Z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fS = *(*int64)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = E + 40
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a5
	eI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cg = eI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf
	a6 = cg
	at = a5
	a7 = cf
	au = eH
	goto R
S:
	m.StepsLeft = e - 1
	eK = Fn1368(m, c)
	a = m.M
	e = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		ad = a6
		ae = at
		af = C
		ag = a7
		ah = s
		ai = au
		aj = D
		ak = 4
		goto c
	}
	av = eK
	goto T
U:
	eN = base.B2i32(av == 0)
	if av == 0 {
		G = h
		v = at
		w = C
		x = au
		y = D
		goto b
	}
	ch = eN
	goto V
X:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eP = base.B2i32(bc == 0)
	if bc == 0 {
		G = h
		v = a8
		w = a9
		x = ba
		y = bb
		goto b
	}
	ck = bc
	cl = eP
	goto Y
aa:
	cW = bd
	cX = cm
	goto af
ab:
	cn = 0
	f = Y
	j = cn
	aJ = i
	I = cn
	u = s
	k = H
	ac = g
	goto h
ac:
	co = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if co != cp {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 16886459
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	fT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fT
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16881070
	fU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fU
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e3
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aA:
	if N != 0 {
		goto aB
	}
aC:
	if aH != 0 {
		goto aD
	}
	cT = N
aE:
	cU = ab + cO
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(e5)
	if i != 0 {
		goto aF
	}
aG:
	if g != 0 {
		goto aH
	}
aI:
	bv = Y
	aI = ab
	bw = i
	bx = cU
	by = cT
	bz = H
	bA = g
	goto j
ay:
	aw = co
aJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ax == 0 {
		az = be
		aA = ax
		goto i
	}
	if be != ax {
		az = be
		aA = ax
		goto i
	}
	cr = 1
	bf = cq + cr
	bg = i + cr
aK:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ay == 0 {
		az = bh
		aA = ay
		goto i
	}
	cs = 1
	if bh == ay {
		bf = bf + cs
		bg = bg + cs
		goto aK
	}
	az = bh
	aA = ay
i:
	if aA-az == 0 {
		goto aL
	}
	cR = aw + 8
	if cp != cR {
		aw = cR
		goto aJ
	}
	goto az
aL:
	ct = aw + 4
	F = *(*int32)(unsafe.Add(a, uint32(ct)))
	if F&3 == 0 {
		L = F
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eS == 0 {
		goto aM
	}
	aB = F + 1
	if aB&3 == 0 {
		L = aB
		goto d
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eT == 0 {
		Z = aB
		goto e
	}
	aC = F + 2
	if aC&3 == 0 {
		L = aC
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eU == 0 {
		Z = aC
		goto e
	}
	cu = 3
	aD = F + cu
	if aD&cu == 0 {
		L = aD
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eV == 0 {
		Z = aD
		goto e
	}
	bi = F + 4
	if bi&3 != 0 {
		Z = bi
		goto e
	}
	L = bi
d:
	cv = L - 5
	cw = L - 4
aN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cx = 4
	cy = cv + cx
	bj = cw + cx
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	cA = -2139062144
	if (16843008-cz|cz)&cA == cA {
		cv = cy
		cw = bj
		goto aN
	}
	cB = cy
	bk = bj
aO:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cC = 1
	cD = cB + cC
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if eW != 0 {
		cB = cD
		bk = bk + cC
		goto aO
	}
	Z = cD
e:
	N = Z - F
aP:
	if g&3 == 0 {
		O = g
		goto f
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eX == 0 {
		goto aQ
	}
	aE = g + 1
	if aE&3 == 0 {
		O = aE
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eY == 0 {
		aa = aE
		goto g
	}
	aF = g + 2
	if aF&3 == 0 {
		O = aF
		goto f
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eZ == 0 {
		aa = aF
		goto g
	}
	cE = 3
	aG = g + cE
	if aG&cE == 0 {
		O = aG
		goto f
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e0 == 0 {
		aa = aG
		goto g
	}
	bl = g + 4
	if bl&3 != 0 {
		aa = bl
		goto g
	}
	O = bl
f:
	cF = O - 5
	cG = O - 4
aR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = 4
	cI = cF + cH
	bm = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = bm
		goto aR
	}
	cL = cI
	bn = bm
aS:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cM = 1
	cN = cL + cM
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if e1 != 0 {
		cL = cN
		bn = bn + cM
		goto aS
	}
	aa = cN
g:
	aH = aa - g
aT:
	cO = N + aH
	bo = 1
	cP = cO + bo
	if uint32(cP) <= uint32(bo) {
		goto aU
	}
	cQ = cP
aV:
	m.StepsLeft = e - 1
	ab = Fn12627(m, cQ)
	a = m.M
	e = m.StepsLeft
	if ab != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aM:
	N = 0
	goto aP
aQ:
	aH = 0
	goto aT
aU:
	cQ = bo
	goto aV
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	base.MemoryCopy(m, ab, e4, N)
	goto aC
aD:
	cS = ab + N
	base.MemoryCopy(m, cS, g, aH)
	cT = cS
	goto aE
aF:
	m.StepsLeft = e - 1
	Fn12630(m, i)
	a = m.M
	e = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = e - 1
	Fn12630(m, g)
	a = m.M
	e = m.StepsLeft
	goto aI
ad:
	m.StepsLeft = e - 1
	Fn12630(m, i)
	a = m.M
	e = m.StepsLeft
	goto ae
ah:
	f = bp
	j = bu
	aJ = bq
	I = br
	u = bs
	k = bt
	ac = 0
	goto h
ai:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cZ = 0
	c0 = 1
	c1 = base.B2i32(e8 == cZ)
	c2 = cZ
	goto aj
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aW
	}
	if aK == 14 {
		c3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
		du = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 10
		*(*int32)(unsafe.Add(a, uint32(b))) = 7
		fV = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
		fa = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = du
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
		c4 = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = c3
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = du
		z = c4
		goto a
	}
aW:
	switch aK - 10 {
	case 0:
		goto aX
	default:
	case 2:
		goto aY
	case 11:
		goto aZ
	}
	if Q == 0 {
		goto n
	}
	if aK != 7 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	fq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dy
	z = dc
	goto a
aY:
	da = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dx = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 19
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	fp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dx
	z = 1
	goto a
aX:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 14
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fZ
	fo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dw
	z = 1
	goto a
aZ:
	fb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fb
	fW = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fW
	bB = 1
	c5 = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if (I^-1)&base.B2i32(fc == bB) != 0 {
		bC = c5
		bD = bB
		goto o
	}
	if I == 0 {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fd != 33 {
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fe == 0 {
		bC = c5
		bD = 1
		goto o
	}
p:
	bC = I ^ 1
	bD = 0
o:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+200))
	c6 = ff - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c6
	fg = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fg
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dv
	fX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fh
	fY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fY
	fi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	fl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c7
	fm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fm + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c8 + 40
	fn = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(fn == 2)
	z = bB
	goto a
n:
	if Q == 0 {
		goto a0
	}
	if aK == 8 {
		dd = *(*int32)(unsafe.Add(a, uint32(f)+36))
		dz = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 11
		*(*int32)(unsafe.Add(a, uint32(b))) = 9
		f2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
		fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = dz
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
		de = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = dd
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dz
		z = de
		goto a
	}
a0:
	df = 0
	dg = base.B2i32(k == df) & (I ^ -1)
	if dg == df {
		goto a1
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if Q != 0 {
		goto a2
	}
	dj = 16886369
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	f6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f6
	fx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16790029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fw
	dk = 0
	dl = dg
	dm = dk
	dn = dk
	goto al
a1:
	bE = 1
	m.StepsLeft = e - 1
	bF = Fn12627(m, bE)
	a = m.M
	e = m.StepsLeft
	if bF != 0 {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dh)
		fs = *(*int32)(unsafe.Add(a, uint32(c)+200))
		di = fs - 4
		*(*int32)(unsafe.Add(a, uint32(c)+200)) = di
		ft = *(*int32)(unsafe.Add(a, uint32(di)))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = ft
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		f3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f3
		fu = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
		f4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = f4
		fv = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		z = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = bE
	v = j
	w = 0
	x = k
	y = ac
	goto b
a2:
	dj = 16886416
	goto a3
am:
	G = aL
	v = aM
	w = aN
	x = 0
	y = aO
	goto b
an:
	do = 0
	dp = do
	dq = do
	goto ao
ap:
	if x != 0 {
		goto a4
	}
a5:
	if w != 0 {
		goto a6
	}
a7:
	if y != 0 {
		goto a8
	}
a9:
	if v != 0 {
		goto ba
	}
bb:
	goto aq
a4:
	m.StepsLeft = e - 1
	Fn12630(m, x)
	a = m.M
	e = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = e - 1
	Fn12630(m, w)
	a = m.M
	e = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = e - 1
	Fn12630(m, y)
	a = m.M
	e = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = e - 1
	Fn12630(m, v)
	a = m.M
	e = m.StepsLeft
	goto bb
ar:
	dr = bM
	goto as
at:
	m.G0 = d - -64
	m.StepsLeft = e
	return z
}
func Fn1067(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, dY, dZ, d0, d1, d2, q, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var b, r, b4, a3, as, Q, R, b5, a4, ec, ed, ee, ef, eg, eh, ei int32
	var at, ej, ek, b6, el, au, c, em, b7, b8, en, b9, ca, eo, ep, av int32
	var S, a5, f, eq, aw, er, es, et, cb, cc, cd, w, a6, ce, eu, x int32
	var T, ev, U, ew, ex, ey, ez, a7, a8, ax, a9, eA, eB, eC, ay, V int32
	var W, B, C, eD, cf, eE, eF, az, eG, eH, cg, aA, aB, ch, ci, cj int32
	var ck, cl, cm, cn, eI, aC, aD, X, n, o, eJ, l, D, eK, eL, co int32
	var ba, eM, cp, eN, bb, cq, eO, cr, eP, eQ, bc, eR, bd, cs, eS, ct int32
	var cu, cv, cw, cx, cy, eT, eU, aE, aF, aG, aH, aI, eV, Y, Z, aa int32
	var ab, H, eW, I, E, J, eX, eY, aJ, cz, cA, cB, be, bf, bg, eZ int32
	var aK, bh, bi, bj, e0, e1, e2, cC, cD, cE, bk, h, bl, i, ac, e3 int32
	var bm, e4, e5, cF, y, bn, e6, cG, e7, cH, cI, e8, e9, fa, aL, bo int32
	var bp, bq, fb, fc, fd, aM, ad, K, ae, L, fe, ff, cJ, fg, aN, fh int32
	var fi, aO, br, bs, cK, cL, cM, aP, aQ, aR, aS, aT, fj, fk, cN, cO int32
	var af, bt, ag, bu, fl, g, N, aU, cP, p, bv, s, bw, bx, ah, cQ int32
	var fm, fn, cR, t, by, bz, cS, cT, bA, cU, cV, bB, cW, ai, aj, cX int32
	var cY, cZ, c0, fo, F, aV, aW, fp, fq, fr, bC, fs, c1, ft, bD, c2 int32
	var fu, fv, fw, aX, fx, c3, c4, c5, c6, fy, c7, c8, fz, G, O, ak int32
	var e, aY, bE, fA, fB, fC, fD, fE, fF, fG, z, fH, c9, fI, bF, fJ int32
	var da, db, fK, fL, dc, dd, bG, de, fM, df, fN, al, am, dg, dh, di int32
	var fO, bH, bI, bJ, dj, bK, bL, dk, an, ao, ap, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, fP, dy, dz, dA, dB, dC, dD, fQ int32
	var fR, bM, dE, dF, dG, dH, fS, fT, dI, dJ, dK, dL, dM, fU, bN, dN int32
	var fV, fW, bO, dO, bP, dP, bQ, dQ, dR, bR, bS, fX, dS, fY, fZ, f0 int32
	var f1, f2, f3, f4, dT, f5, f6, f7, f8, f9, ga, gb, dU, gc, gd, P int32
	var bT, ge, dV, gf, gg, gh, gi, gj, gk, gl, gm, dW, gn, gp, gq, gr int32
	var gs, gt, gu, A, aZ, a0, a1, a2, gv, gw, j, k, gx, dX, aq, ar int32
	var gy, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gz, gA, gB, gC, gD int32
	var gE, u, gF, gG, gH int32
	_, _ = fx, gf
	v = 0
	dY = m.G1
	if dY == 2 {
		goto v
	}
	b = l0
	r = l1
	b4 = v
	a3 = v
	as = v
	Q = v
	R = v
	b5 = v
	a4 = v
w:
	ec = m.G1
	if ec == 2 {
		goto x
	}
	at = v
y:
	ej = m.G1
	if ej == 0 {
		goto z
	}
	au = b4
	c = b5
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	av = au
	S = a3
	a5 = as
	f = a4
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	aw = av
E:
	er = m.G1
	if er == 0 {
		goto F
	}
	cb = a5
G:
	cc = aw
	cd = S
	w = cb
	a6 = Q
	ce = R
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = m.G1
	if eu == 0 {
		goto I
	}
	ay = cc
	V = cd
	W = w
	B = a6
	C = ce
J:
	eD = m.G1
	cf = 0
	if base.B2i32(eD == cf)|base.B2i32(at == cf) != 0 {
		goto K
	}
	az = ay
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	cl = az
	cm = V
	cn = W
N:
	eI = m.G1
	if eI == 0 {
		goto O
	}
P:
	aC = cl
	aD = cm
	X = cn
	n = B
	o = C
g:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	cu = aC
	cv = aD
	cw = X
	cx = n
	cy = o
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	aE = cu
	aF = cv
	aG = cw
	aH = cx
	aI = cy
h:
	eV = m.G1
	if eV == 0 {
		goto T
	}
U:
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	H = aI
d:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aK = Y
	bh = Z
	bi = aa
	bj = ab
W:
	e0 = m.G1
	if e0 == 0 {
		goto X
	}
	cC = aK
	cD = bh
	cE = bj
Y:
	bk = cC
	h = cD
	bl = bi
	i = cE
	ac = H
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e3 = m.G1
	if e3 != 0 {
		goto aa
	}
	bm = bk & 1
ab:
	e4 = m.G1
	if e4 == 0 {
		goto ac
	}
	y = bm
	bn = bl
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	aM = y
	ad = h
	K = bn
	ae = i
	L = ac
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
	aN = aM
ah:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	cK = aN
	cL = ad
	cM = ae
aj:
	aP = cK
	aQ = cL
	aR = K
	aS = cM
	aT = L
i:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	cN = aQ
al:
	cO = aP
	af = cN
	bt = aR
	ag = aS
	bu = aT
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	do = cO
	dp = af
	dq = bt
	dr = ag
	ds = bu
ao:
	dt = do
	du = dp
	dv = dq
	dw = dr
	dx = ds
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	dz = dt
	dA = du
	dB = dv
	dC = dw
	dD = dx
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	bM = dz
	dE = dA
	dF = dB
	dG = dC
	dH = dD
at:
	fS = m.G1
	if fS == 0 {
		goto au
	}
	dI = bM
	dJ = dE
	dK = dF
	dL = dG
	dM = dH
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	bO = b
	dO = r
	bP = dI
	dP = dJ
	bQ = dK
	dQ = dL
	dR = dM
	bR = c
	bS = f
ax:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(at == 2) != 0 {
		goto ay
	}
az:
	gu = m.G1
	if gu == 0 {
		goto aA
	}
	A = bO
	aZ = bP
	a0 = bQ
	a1 = bR
	a2 = bS
j:
	gv = m.G1
	if gv == 0 {
		goto aB
	}
aC:
	j = a1
	k = a2
a:
	gx = m.G1
	if gx != 0 {
		goto aD
	}
	dX = 0
aE:
	aq = j
	ar = dX
e:
	gy = m.G1
	if gy == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 36
	d2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = d3
	r = eb
	b4 = d4
	a3 = d5
	as = d6
	Q = d7
	R = d8
	b5 = d9
	a4 = ea
	goto w
k:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b3
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = b2
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 36
	m.StepsLeft = d
	return 0
x:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto y
z:
	ek = m.G0
	b6 = ek - 16
	m.G0 = b6
	el = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = base.B2i32(el == 0)
	c = b6
	goto A
B:
	if au != 0 {
		bO = b
		dO = r
		bP = au
		dP = a3
		bQ = as
		dQ = Q
		dR = R
		bR = c
		bS = a4
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b7 == 0 {
		b9 = as
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	en = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != en {
		b9 = b8
		goto o
	}
	aq = c
	ar = 1
	goto e
o:
	ca = 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(r) <= uint32(eo) {
		aq = c
		ar = ca
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = b7
	S = ep
	a5 = b9
	f = ca
	goto C
D:
	if S != 0 {
		Y = av
		Z = S
		aa = a5
		ab = Q
		H = R
		goto d
	}
	aw = base.B2i32(av == 0)
	goto E
F:
	if aw != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+100))
		cb = et
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = aw
	aD = S
	X = es
	n = Q
	o = R
	goto g
I:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = w - x
	ev = base.B2i32(2 < T)
	if 2 < T {
		aC = ev
		aD = x
		X = w
		n = a6
		o = T
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if x != U {
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
aH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(w == ew) != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto aH
	}
aG:
	if uint32(w) <= uint32(x) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if uint32(x) <= uint32(U) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if T != 0 {
		goto aI
	}
aJ:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = ex
	a8 = ey
	ax = ez
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	a9 = a8 + (ax - a7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = a9
	V = eC
	W = eA - a9
	B = c + 8
	C = eB
	goto J
aI:
	base.MemoryCopy(m, U, x, T)
	goto aJ
K:
	m.StepsLeft = d - 1
	eE = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, ay, W, B)
	a = m.M
	d = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bU = b
		bV = r
		bW = ay
		bX = V
		bY = W
		bZ = B
		b0 = C
		b1 = c
		b2 = f
		b3 = 0
		goto k
	}
	az = eE
	goto L
M:
	eH = base.B2i32(az == 0)
	if az == 0 {
		cu = eH
		cv = V
		cw = W
		cx = B
		cy = C
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = cg + aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	ch = 0
	ci = base.B2i32(cg == ch)
	if ci != ch {
		cl = ci
		cm = aA
		cn = aB
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = base.B2i32(cj == 0)
	if cj == 0 {
		cc = ck
		cd = aA
		w = aB
		a6 = B
		ce = C
		goto H
	}
	aC = ck
	aD = aA
	X = aB
	n = B
	o = C
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto P
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = X - l
	eK = base.B2i32(D < 2)
	if D < 2 {
		aE = l
		aF = D
		aG = eK
		aH = n
		aI = o
		goto h
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	co = base.B2i32(eL != 65279)
	if co == 0 {
		goto aK
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bb = base.B2i32(eN != 65534)
	if bb == 0 {
		goto aL
	}
	eP = base.B2i32(D == 2)
	if D == 2 {
		aE = l
		aF = eP
		aG = bb
		aH = n
		aI = o
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bc = eQ ^ 191
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bd = bc | (eR ^ 48111)
	if bd != 0 {
		aE = l
		aF = bd
		aG = bc
		aH = n
		aI = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cs = 3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cs
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = eS + cs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	Y = ct
	Z = bd
	aa = bc
	ab = n
	H = o
	goto d
aK:
	ba = 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + ba
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = eM + ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	Y = cp
	Z = D
	aa = co
	ab = n
	H = o
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cq
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = eO + cq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	Y = cr
	Z = D
	aa = bb
	ab = n
	H = o
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16824398
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eU
	j = c
	k = f
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto U
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eX = base.B2i32(uint32(E) <= uint32(J))
	if uint32(E) <= uint32(J) {
		be = eX
		goto q
	}
	eY = base.B2i32(uint32(I) <= uint32(E))
	if uint32(I) <= uint32(E) {
		be = eY
		goto q
	}
	aJ = I - E
	cz = 0
	cA = base.B2i32(aJ == cz)
	if cA == cz {
		goto aM
	}
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB + aJ
	bf = aJ
	bg = cA
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = base.B2i32(uint32(r) <= uint32(eZ))
	bh = bf
	bi = J
	bj = bg
	goto W
q:
	if E != I {
		bf = I
		bg = be
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	bf = I
	bg = be
	goto r
aM:
	base.MemoryCopy(m, J, E, aJ)
	goto aN
X:
	if aK != 0 {
		dt = aK
		du = bh
		dv = bi
		dw = bj
		dx = H
		goto ap
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cC = 0
	cD = e2
	cE = e1
	goto Y
aa:
	bm = bk
	goto ab
ac:
	if bm == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = cF
	bn = base.B2i32(h != cF)
	goto ad
aO:
	e5 = base.B2i32(h != i)
	if h != i {
		cO = e5
		af = h
		bt = bl
		ag = i
		bu = ac
		goto am
	}
	goto aP
ae:
	if bn == 0 {
		goto aQ
	}
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH != 0 {
		aP = y
		aQ = h
		aR = cH
		aS = i
		aT = ac
		goto i
	}
	if uint32(h) <= uint32(y) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	if uint32(i) <= uint32(h) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	cI = i - h
	if cI != 0 {
		goto aS
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = e9
	bo = fa
	bp = e8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	bq = bp + (aL - bo)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = bq
	ad = fd
	K = fb - bq
	ae = c + 12
	L = fc
	goto af
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e7 = base.B2i32(i == cG)
	if i == cG {
		aP = y
		aQ = h
		aR = e7
		aS = i
		aT = ac
		goto i
	}
	goto aR
aS:
	base.MemoryCopy(m, y, h, cI)
	goto aT
ag:
	m.StepsLeft = d - 1
	ff = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, aM, K, ae)
	a = m.M
	d = m.StepsLeft
	cJ = 1
	fg = m.G1
	if fg == cJ {
		bU = b
		bV = r
		bW = aM
		bX = ad
		bY = K
		bZ = ae
		b0 = L
		b1 = c
		b2 = f
		b3 = cJ
		goto k
	}
	aN = ff
	goto ah
ai:
	fi = base.B2i32(aN == 0)
	if aN == 0 {
		dz = fi
		dA = ad
		dB = K
		dC = ae
		dD = L
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = aO + br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if aO != 0 {
		aP = aO
		aQ = br
		aR = K
		aS = bs
		aT = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	cK = aO
	cL = br
	cM = bs
	goto aj
ak:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = fk
	goto al
an:
	if af != ag {
		goto aU
	}
	bJ = af
	dj = bt
	bK = ag
	bL = bu
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		dI = dk
		dJ = bJ
		dK = dj
		dL = bK
		dM = bL
		goto av
	}
	an = bJ
	ao = bK
	ap = bL
l:
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = base.B2i32(uint32(dm) < uint32(r))
	if uint32(dm) < uint32(r) {
		bk = dl
		h = an
		bl = dn
		i = ao
		ac = ap
		goto Z
	}
	do = dl
	dp = an
	dq = dn
	dr = ao
	ds = ap
	goto ao
aU:
	g = af
	N = ag
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aU = N - g
	cP = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch p - 1 {
	case 0:
		goto aX
	case 1, 2:
		goto aY
	default:
		e = cP
		aY = cP
		bE = p
	}
t:
	fA = base.B2i32(65535 < uint32(e))
	if 65535 < uint32(e) {
		z = bE
		goto b
	}
	fB = base.B2i32(uint32(e-57344) < 8190)
	if uint32(e-57344) < 8190 {
		z = fB
		goto b
	}
	fC = base.B2i32(uint32(e-160) < 55136)
	if uint32(e-160) < 55136 {
		z = fC
		goto b
	}
	fD = base.B2i32(e == 133)
	if e == 133 {
		z = fD
		goto b
	}
	fE = base.B2i32(uint32(e-32) < 95)
	if uint32(e-32) < 95 {
		z = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16897491
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	j = c
	k = f
	goto a
aZ:
	bJ = bH
	dj = di
	bK = bI
	bL = am
	goto aV
c:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dh = 1
	di = dg + dh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(al)
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + dh
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != bI {
		g = bH
		N = bI
		goto aW
	}
	goto aZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + aY
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH + aY
	if uint32(e) <= 127 {
		al = e
		am = z
		goto c
	}
	if uint32(e) <= 2047 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF + 1
	if fA == 0 {
		goto a1
	}
	fL = int32(uint32(e)>>18) - 16
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fL)
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc + dd
	bG = 63
	de = 128
	fM = int32(uint32(e)>>12)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fM)
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + dd
	fN = int32(uint32(e)>>6)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fN)
	al = e&bG | -128
	am = z
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + O
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG + O
	al = G
	am = ak
	goto c
m:
	if 13 < uint32(G) {
		e = G
		aY = O
		bE = ak
		goto t
	}
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto a2
	}
	e = G
	aY = O
	bE = ak
	goto t
aY:
	if uint32(aU) <= 1 {
		goto a3
	}
	bC = 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p == bC)))))
	c1 = fs << 8
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p != bC)))))
	bD = c1 | ft
	c2 = c1 & 64512
	if c2 != 55296 {
		goto a4
	}
	if uint32(aU) <= 3 {
		goto a5
	}
	aX = 2
	fx = base.B2i32(p != aX)
	if p != aX {
		goto a6
	}
	c3 = 3
a7:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+g))))
	c5 = c4 << 8
	if p != aX {
		goto a8
	}
	c6 = 2
a9:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g+c6))))
	c7 = c5 | fy
	if c4&252 != 220 {
		goto ba
	}
	G = bD<<10&1047552 | c7&1023 + 65536
	O = 4
	ak = c5
	goto m
aX:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	s = bv & 255
	bw = base.B2i32(0 <= bv)
	if 0 <= bv {
		F = s
		aV = 1
		aW = bw
		goto f
	}
	if s&224 != 192 {
		goto bb
	}
	if 1 < uint32(aU) {
		goto bc
	}
	cQ = bw
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fm == 0 {
		an = g
		ao = N
		ap = cQ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16890267
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	j = c
	k = f
	goto a
f:
	if base.B2i32(F&8386560 != 55296)&base.B2i32(uint32(F) <= 1114111) != 0 {
		G = F
		O = aV
		ak = aW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16828205
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fp
	j = c
	k = f
	goto a
n:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bz&192 != 128 {
		goto be
	}
	cS = by << 6
	cT = cS | bz&63
	if t == 2 {
		ai = cS
		aj = cT
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bA&192 != 128 {
		goto bf
	}
	cU = cT << 6
	cV = cU | bA&63
	if t == 3 {
		ai = cU
		aj = cV
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bB&192 != 128 {
		goto bg
	}
	cW = cV << 6
	ai = cW
	aj = cW | bB&63
u:
	cX = 2
	if base.B2i32(t == cX)&base.B2i32(127 < uint32(ai)) != 0 {
		F = aj
		aV = cX
		aW = t
		goto f
	}
	cY = 3
	if base.B2i32(t == cY)&base.B2i32(2047 < uint32(ai)) != 0 {
		F = aj
		aV = cY
		aW = t
		goto f
	}
	cZ = 4
	c0 = base.B2i32(t != cZ)
	if base.B2i32(c0 == 0)&base.B2i32(65535 < uint32(ai)) != 0 {
		F = aj
		aV = cZ
		aW = c0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16890544
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	j = c
	k = f
	goto a
bh:
	if s&248 == 240 {
		goto bi
	}
	cR = 0
bj:
	t = ah
	by = cR
	goto n
bc:
	t = 2
	by = s & 31
	goto n
bb:
	bx = s & 240
	if bx == 224 {
		goto bk
	}
	if s&248 != 240 {
		bM = s
		dE = g
		dF = bx
		dG = N
		dH = bw
		goto at
	}
	ah = 4
bl:
	if uint32(aU) < uint32(ah) {
		cQ = ah
		goto bd
	}
	if bx != 224 {
		goto bh
	}
	t = ah
	by = s & 15
	goto n
bk:
	ah = 3
	goto bl
bi:
	cR = s & 7
	goto bj
be:
	A = b
	aZ = 1
	a0 = bz
	a1 = c
	a2 = f
	goto j
bf:
	A = b
	aZ = 2
	a0 = bA
	a1 = c
	a2 = f
	goto j
bg:
	A = b
	aZ = 3
	a0 = bB
	a1 = c
	a2 = f
	goto j
a3:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fq == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16828329
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	j = c
	k = f
	goto a
a4:
	if c2 != 56320 {
		G = bD
		O = bC
		ak = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911761
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	j = c
	k = f
	goto a
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fv == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16826002
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	j = c
	k = f
	goto a
a6:
	c3 = aX
	goto a7
a8:
	c6 = 3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911763
	c8 = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz + c8
	j = c
	k = f
	goto a
a0:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 1
	fI = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fI)
	al = e&63 | -128
	am = z
	goto c
a1:
	fJ = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fJ)
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	db = 63
	fK = int32(uint32(e)>>6)&db | 128
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fK)
	al = e&db | -128
	am = z
	goto c
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dy) < 2147483647 {
		aq = c
		ar = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16859744
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = c
	k = f
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16824398
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	j = c
	k = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795501
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	j = c
	k = f
	goto a
aw:
	bN = 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN + bN
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW + bN
	aq = c
	ar = bN
	goto e
ay:
	dS = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	dT = dS
bn:
	f5 = m.G1
	if f5 == 2 {
		goto bo
	}
	dU = dS
bp:
	gc = m.G1
	if gc == 0 {
		goto bq
	}
	bT = dT
br:
	ge = m.G1
	dV = 0
	if base.B2i32(ge == dV)|base.B2i32(dU == dV) != 0 {
		goto bs
	}
bt:
	gh = m.G1
	if gh == 0 {
		goto bu
	}
bv:
	gt = m.G1
	if gt == 1 {
		bU = bO
		bV = dO
		bW = bP
		bX = dP
		bY = bQ
		bZ = dQ
		b0 = dR
		b1 = bR
		b2 = bS
		b3 = 2
		goto k
	}
	goto az
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dT = f4
	goto bn
bw:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dW
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bT
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dW
	goto bv
bo:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	dU = gb
	goto bp
bq:
	gd = m.G0
	P = gd - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 146
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16830027
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16909815
	*(*int32)(unsafe.Add(a, uint32(P))) = 16828909
	bT = P
	goto br
bs:
	m.StepsLeft = d - 1
	gf = Fn12569(m, 20085776, 17012994, bT)
	a = m.M
	d = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	goto bt
bu:
	m.StepsLeft = d - 1
	Fn12422(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16795433
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	gw = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ + gw
	goto aC
aD:
	dX = k
	goto aE
aF:
	m.G0 = aq + 16
	m.StepsLeft = d
	return ar
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, is, it, iu, iv, iw, ac, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var c, S, w, eV, eW, bA, eX, bB, d, iG, iH, iI, iJ, iK, iL, iM int32
	var f, iN, iO, eY, eZ, iP, bC, aQ, x, iQ, iR, e0, e1, e2, c7, c8 int32
	var iS, e3, iT, iU, bD, iV, iW, e4, e5, H, iX, e6, e7, O, T, U int32
	var iY, e8, iZ, i0, i1, i2, i3, i4, c9, i5, aR, da, e9, fa, db, aB int32
	var aC, i6, dc, fb, bE, dd, fc, de, df, i7, i8, bF, i9, dg, ja, jb int32
	var jc, jd, je, bG, jf, jg, jh, ji, Q, bH, fd, fe, jj, jk, jl, jm int32
	var jn, jo, jp, aS, jq, jr, ff, bI, js, fg, jt, bJ, aT, aU, ju, jv int32
	var bK, jw, fh, jx, jy, jz, bL, jA, jB, fi, jC, dh, jD, jE, jF, bM int32
	var aV, jG, fj, jH, jI, fk, jJ, jK, fl, di, jL, jM, jN, fm, fn, jO int32
	var jP, fo, jQ, bN, bO, bP, jR, jS, jT, jU, jV, jW, bQ, jX, jY, jZ int32
	var fp, fq, j0, dj, j1, j2, fr, fs, j3, ft, j4, P, j5, j6, j7, bR int32
	var j8, j9, fu, fv, fw, dk, bS, ka, kb, kc, bT, kd, ke, fx, Z, fy int32
	var kf, ad, ak, aD, kg, fz, kh, fA, ki, fB, dl, ae, N, kj, dm, kk int32
	var kl, km, kn, ko, dn, kp, kq, kr, V, fC, fD, ks, kt, ku, kv, kw int32
	var kx, ky, fE, kz, fF, kA, bU, do, kB, kC, fG, kD, bV, kE, fH, kF int32
	var kG, dp, kH, kI, fI, bW, fJ, kJ, dq, fK, kK, kL, fL, bX, kM, kN int32
	var kO, kP, kQ, kR, kS, dr, kT, kU, kV, ds, kW, aq, kX, kY, bY, kZ int32
	var fM, k0, bZ, aE, k1, fN, fO, b0, k2, dt, k3, k4, k5, k6, k7, du int32
	var k8, k9, la, W, fP, fQ, lb, lc, ld, le, lf, lg, lh, fR, li, fS int32
	var lj, b1, dv, lk, ll, fT, lm, b2, ln, fU, lo, lp, dw, lq, lr, fV int32
	var b3, fW, ls, dx, fX, lt, lu, fY, b4, lv, lw, lx, ly, lz, lA, lB int32
	var dy, lC, lD, lE, dz, lF, dA, lG, b5, b6, lH, b7, lI, lJ, lK, dB int32
	var lL, ar, as, fZ, B, lM, lN, aW, f0, lO, aX, lP, lQ, lR, lS, lT int32
	var aY, lU, lV, lW, lX, lY, af, f1, f2, f3, f4, lZ, l3, l4, l5, l6 int32
	var l7, l8, dC, l9, ma, f5, mb, mc, md, b8, b9, aZ, dD, me, f6, mf int32
	var mg, ca, mh, dE, mi, mj, f7, dF, mk, f8, ml, mm, f9, mn, mo, mp int32
	var ga, gb, gc, mq, mr, ms, mt, mu, mv, a0, mw, mx, my, mz, mA, mB int32
	var gd, at, cb, cc, mC, ge, dG, gf, gg, gh, mD, mE, gi, dH, cd, dI int32
	var ce, cf, cg, mF, gj, mG, mH, mI, mJ, mK, dJ, mL, mM, mN, ch, dK int32
	var gk, mO, mP, mQ, mR, mS, mT, mU, gl, mV, mW, dL, mX, gm, mY, mZ int32
	var gn, m0, m1, m2, m3, m4, m5, m6, dM, m7, m8, m9, gp, na, dN, nb int32
	var a1, gq, a2, a3, a4, nc, nd, gr, dO, dP, dQ, dR, dS, ne, gs, nf int32
	var ng, nh, ni, nj, dT, nk, nl, nm, ci, dU, gt, nn, no, np, nq, nr int32
	var ns, nt, gu, nu, nv, dV, nw, gv, nx, ny, gw, nz, nA, nB, nC, nD int32
	var nE, nF, dW, nG, nH, nI, gx, nJ, gy, cj, dX, dY, ck, cl, nK, cm int32
	var nL, nM, nN, gz, gA, gB, gC, gD, gE, nO, D, al, aa, a5, gF, cn int32
	var co, nP, nQ, cp, nR, nS, gG, gH, gI, dZ, cq, nT, nU, nV, cr, nW int32
	var nX, gJ, am, gK, nY, ab, ag, au, gL, nZ, gM, n0, gN, gO, gP, d0 int32
	var cs, d1, ct, gQ, d2, d3, n1, d4, gR, gS, v, X, K, gT, aF, cu int32
	var an, n2, n3, cv, n4, n5, gU, gV, gW, d5, d6, n6, n7, n8, cw, n9 int32
	var oa, gX, gY, R, ob, gZ, d7, d8, L, I, oc, a6, cx, g0, od, g1 int32
	var g2, oe, cy, of, g3, g4, cz, og, d9, oh, oi, oj, ok, ol, ea, om int32
	var on, oo, Y, g5, g6, op, oq, or, os, ot, ou, ov, g7, ow, g8, ox int32
	var cA, eb, oy, oz, g9, oA, cB, oB, ha, oC, oD, ec, oE, oF, hb, cC int32
	var hc, oG, ed, hd, oH, oI, he, cD, oJ, oK, oL, oM, oN, oO, oP, ee int32
	var oQ, oR, oS, ef, oT, eg, oU, cE, cF, oV, a7, oW, oX, oY, eh, oZ int32
	var a8, hf, a9, o0, hg, cG, cH, o1, ba, o2, o3, o4, o5, o6, bb, o7 int32
	var o8, o9, pa, pb, ah, hh, hi, hj, hk, pc, pd, pe, pf, pg, ph, pi int32
	var ei, pj, pk, hl, pl, pm, pn, cI, cJ, bc, ej, po, hm, pp, pq, cK int32
	var pr, ek, ps, pt, hn, el, pu, ho, pv, pw, hp, px, py, pz, hq, hr int32
	var hs, pA, pB, pC, pD, pE, pF, bd, pG, pH, pI, pJ, pK, be, ht, cL int32
	var cM, cN, av, cO, cP, pL, pM, cQ, pN, bf, pO, pP, pQ, pR, pS, bg int32
	var pT, pU, pV, pW, pX, ai, hu, hv, hw, hx, pY, pZ, p0, p1, p2, p3 int32
	var p4, em, p5, p6, hy, p7, p8, p9, cR, cS, bh, en, qa, hz, qb, qc int32
	var cT, qd, eo, qe, qf, hA, ep, qg, hB, qh, qi, hC, qj, qk, ql, hD int32
	var hE, hF, qm, qn, qo, qp, qq, qr, bi, qs, qt, qu, qv, qw, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, qx, aw, ao, aG, A, bj, bk, bl, E, qy int32
	var hO, ax, ay, cU, J, qz, hP, qA, qB, az, F, G, qC, bm, qD, hQ int32
	var qE, hR, qF, qG, qH, qI, qJ, eq, qK, qL, qM, cV, er, hS, qN, qO int32
	var qP, qQ, qR, qS, qT, hT, qU, qV, es, qW, hU, qX, qY, hV, qZ, q0 int32
	var q1, q2, q3, q4, q5, et, q6, q7, q8, hW, q9, bn, ra, bo, rb, rc int32
	var rd, eu, re, bp, ev, ew, rf, hX, rg, rh, ri, rj, rk, ex, rl, rm int32
	var rn, cW, ey, hY, ro, rp, rq, rr, rs, rt, ru, hZ, rv, rw, ez, rx int32
	var h0, ry, rz, h1, rA, rB, rC, rD, rE, rF, rG, eA, rH, rI, rJ, h2 int32
	var rK, bq, rL, br, rM, rN, rO, eB, rP, aH, eC, cX, rQ, rR, bs, h3 int32
	var rS, h4, rT, rU, rV, rW, rX, eD, rY, rZ, r0, cY, eE, h5, r1, r2 int32
	var r3, r4, r5, r6, r7, h6, r8, r9, eF, sa, h7, sb, sc, h8, sd, se int32
	var sf, sg, sh, si, sj, eG, sk, sl, sm, h9, sn, bt, so, bu, sp, sq int32
	var sr, eH, ss, bv, eI, eJ, st, ia, su, sv, sw, sx, sy, eK, sz, sA int32
	var sB, cZ, eL, ib, sC, sD, sE, sF, sG, sH, sI, ic, sJ, sK, eM, sL int32
	var id, sM, sN, ie, sO, sP, sQ, sR, sS, sT, sU, eN, sV, sW, sX, ig int32
	var sY, bw, sZ, bx, s0, s1, s2, eO, s3, eP, ih, eQ, by, eR, s4, ii int32
	var ij, aI, aJ, aK, aA, aL, aM, aN, aO, s5, e, y, g, z, t, u int32
	var h, i, s6, s7, s8, c0, aP, s9, ta, tb, tc, c1, td, ik, te, tf int32
	var tg, th, ti, c2, tj, tk, tl, tm, c3, eS, eT, il, tn, to, tp, tq int32
	var tr, ts, tt, im, tu, tv, eU, tw, in, tx, ty, io, tz, tA, tB, tC int32
	var tD, tE, tF, c4, tG, tH, tI, ip, tJ, c5, tK, tL, tM, c6, bz, tN int32
	var iq, tO, tP, tQ, tR, tS, tT, tU, tV, ir, C, tW, j, k, l, n int32
	var o, p, q, r, s, tX, tY, tZ, t0, t1, t2, aj, t3, t4, t5 int32
	_ = tO
	ap = 0
	is = m.G1
	if is == 2 {
		goto T
	}
	c = l0
	S = l1
	w = l2
	eV = ap
	eW = ap
	bA = ap
	eX = ap
	bB = ap
	d = ap
U:
	iG = m.G1
	if iG == 2 {
		goto V
	}
	f = ap
W:
	iN = m.G1
	if iN == 0 {
		goto X
	}
	bC = eV
	aQ = eW
	x = eX
Y:
	iQ = m.G1
	if iQ == 0 {
		goto Z
	}
	c8 = bC
aa:
	iS = m.G1
	e3 = 0
	if base.B2i32(iS == e3)|base.B2i32(f == e3) != 0 {
		goto ab
	}
	bD = c8
ac:
	iV = m.G1
	if iV == 0 {
		goto ad
	}
	e4 = aQ
ae:
	e5 = bD
	H = e4
af:
	iX = m.G1
	if iX == 0 {
		goto ag
	}
	O = e5
	T = bA
	U = bB
ah:
	iY = m.G1
	if iY == 0 {
		goto ai
	}
	bF = S
aj:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(f == 1) != 0 {
		goto ak
	}
	dj = bF
al:
	j1 = m.G1
	if j1 == 0 {
		goto am
	}
	fs = dj
an:
	j3 = m.G1
	if j3 == 0 {
		goto ao
	}
	ft = fs
ap:
	j4 = m.G1
	if j4 == 0 {
		goto aq
	}
	P = ft
ar:
	j5 = m.G1
	if j5 == 0 {
		goto as
	}
	bR = H
at:
	j8 = m.G1
	if j8 == 0 {
		goto au
	}
	bS = bR
av:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	bT = O
ax:
	kd = m.G1
	if kd == 0 {
		goto ay
	}
	fx = bT
az:
	Z = fx
	fy = bS
aA:
	kf = m.G1
	if kf == 0 {
		goto aB
	}
	dl = fy
	ae = T
	N = U
aC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(f == 3) != 0 {
		goto aD
	}
	aq = dl
aE:
	kX = m.G1
	if kX == 0 {
		goto aF
	}
	bY = Z
aG:
	kZ = m.G1
	if kZ == 0 {
		goto aH
	}
	bZ = bY
	aE = aq
aI:
	k1 = m.G1
	if k1 == 0 {
		goto aJ
	}
	b0 = bZ
aK:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	dA = P
aM:
	lG = m.G1
	if lG == 0 {
		e = c
		y = dA
		g = w
		z = b0
		t = aE
		u = ae
		h = N
		i = d
		goto b
	}
	b5 = dA
	b6 = b0
p:
	lH = m.G1
	if lH != 0 {
		goto aN
	}
	b7 = b5 | 2
aO:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(f == 5) != 0 {
		goto aP
	}
	dB = c
aQ:
	lL = m.G1
	if lL == 0 {
		goto aR
	}
	ar = dB
	as = b7
	fZ = b6
	B = aE
aS:
	lM = m.G1
	lN = m.G1
	if lN != 0 {
		goto aT
	}
	aW = base.B2i32(uint32(B) < 128)
aU:
	if aW != 0 {
		goto aV
	}
	f0 = 1
aW:
	if f0 != 0 {
		goto aX
	}
aY:
	mB = m.G1
	if mB == 0 {
		goto aZ
	}
	cb = aW
	cc = ae
a0:
	mC = m.G1
	if mC == 0 {
		goto a1
	}
	cd = ar
	dI = as
	ce = w
	cf = cb
	cg = cc
a2:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 7) != 0 {
		goto a3
	}
	dN = dI
a4:
	nb = m.G1
	if nb == 0 {
		cj = cd
		dX = dN
		dY = ce
		ck = cf
		cl = cg
		goto a5
	}
	a1 = cd
	gq = dN
	a2 = ce
	a3 = cf
	a4 = cg
a6:
	nc = m.G1
	if nc == 0 {
		goto a7
	}
	dO = a1
	dP = gq
	dQ = a2
	dR = a3
	dS = a4
a8:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(f == 8) != 0 {
		goto a9
	}
	gy = dP
ba:
	cj = dO
	dX = gy
	dY = dQ
	ck = dR
	cl = dS
a5:
	nK = m.G1
	if nK == 0 {
		goto bb
	}
	cm = dX
bc:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 9) != 0 {
		goto bd
	}
	gz = cj
be:
	gA = gz
	gB = cm
	gC = dY
	gD = ck
	gE = cl
bf:
	nO = m.G1
	if nO == 0 {
		goto bg
	}
	D = gA
	al = gB
	aa = gC
	a5 = gD
	gF = B
	cn = gE
	co = N
bh:
	nP = m.G1
	if nP == 0 {
		goto bi
	}
	cp = gF
bj:
	nR = m.G1
	if nR == 0 {
		goto bk
	}
	cq = cp
bl:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 10) != 0 {
		goto bm
	}
	cr = a5
bn:
	nW = m.G1
	if nW == 0 {
		goto bo
	}
	gJ = cr
bp:
	am = gJ
	gK = cq
bq:
	nY = m.G1
	if nY == 0 {
		goto br
	}
	d0 = D
	cs = al
	d1 = aa
	ct = am
	gQ = gK
	d2 = cn
	d3 = co
bs:
	n1 = m.G1
	if n1 == 0 {
		goto bt
	}
	gR = ct
	gS = gQ
bu:
	v = d0
	X = cs
	K = d1
	gT = gR
	aF = gS
	cu = d2
	an = d3
bv:
	n2 = m.G1
	if n2 == 0 {
		goto bw
	}
	cv = gT
bx:
	n4 = m.G1
	if n4 == 0 {
		goto by
	}
	d6 = cv
bz:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(f == 11) != 0 {
		goto bA
	}
	cw = d6
bB:
	n9 = m.G1
	if n9 == 0 {
		goto bC
	}
	gX = aF
bD:
	gY = cw
	R = gX
bE:
	ob = m.G1
	if ob == 0 {
		goto bF
	}
	d8 = gY
	L = cu
	I = d
bG:
	oc = m.G1
	if oc == 0 {
		goto bH
	}
	cy = d8
bI:
	of = m.G1
	if of == 0 {
		goto bJ
	}
	cz = cy
bK:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(f == 12) != 0 {
		goto bL
	}
	eg = X
bM:
	oU = m.G1
	if oU == 0 {
		e = v
		y = eg
		g = K
		z = cz
		t = R
		u = L
		h = an
		i = I
		goto b
	}
	cE = eg
	cF = cz
q:
	oV = m.G1
	if oV != 0 {
		goto bN
	}
	a7 = cE | 1
bO:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 13) != 0 {
		goto bP
	}
	eh = cF
bQ:
	oZ = m.G1
	if oZ == 0 {
		aI = v
		aJ = a7
		aK = K
		aA = eh
		aL = R
		aM = L
		aN = an
		aO = I
		goto d
	}
	a8 = a7
	hf = eh
	a9 = an
bR:
	o0 = m.G1
	if o0 == 0 {
		goto bS
	}
	cG = hf
	cH = R
bT:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(f == 14) != 0 {
		goto bU
	}
bV:
	pK = m.G1
	if pK == 0 {
		e = v
		y = a8
		g = K
		z = cG
		t = cH
		u = L
		h = a9
		i = I
		goto b
	}
	be = v
	ht = a8
	cL = K
	cM = cG
	cN = cH
	av = L
	cO = a9
	cP = I
bW:
	pL = m.G1
	if pL == 0 {
		goto bX
	}
	cQ = ht
bY:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(f == 15) != 0 {
		goto bZ
	}
b0:
	qw = m.G1
	if qw == 0 {
		e = be
		y = cQ
		g = cL
		z = cM
		t = cN
		u = av
		h = cO
		i = cP
		goto b
	}
	hG = be
	hH = cQ
	hI = cL
	hJ = cM
	hK = cN
	hL = av
	hM = cO
	hN = cP
b1:
	qx = m.G1
	if qx == 0 {
		goto b2
	}
	aw = hG
	ao = hH
	aG = hI
	A = hJ
	bj = hK
	bk = hL
	bl = hM
	E = hN
g:
	qy = m.G1
	if qy == 0 {
		goto b3
	}
	ay = bj
	cU = bk
	J = bl
b4:
	qz = m.G1
	if qz == 0 {
		goto b5
	}
	az = aw
	F = aG
	G = cU
b6:
	qC = m.G1
	if qC == 0 {
		goto b7
	}
	bm = ao
b8:
	qD = m.G1
	if bm != 0 {
		goto b9
	}
	hQ = 1
ca:
	if hQ != 0 {
		goto cb
	}
	bp = az
	ev = bm
	ew = ay
cc:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(f == 18) != 0 {
		goto cd
	}
	bq = ew
ce:
	rL = m.G1
	if rL == 0 {
		goto cf
	}
	br = ev
cg:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(f == 19) != 0 {
		goto ch
	}
	eB = bp
ci:
	rP = m.G1
	if rP == 0 {
		aI = eB
		aJ = br
		aK = F
		aA = A
		aL = bq
		aM = G
		aN = J
		aO = E
		goto d
	}
	aH = eB
	eC = br
	cX = bq
cj:
	rQ = m.G1
	rR = m.G1
	if rR != 0 {
		goto ck
	}
	bs = base.B2i32(eC == 0)
cl:
	if bs != 0 {
		goto cm
	}
	h3 = 1
cn:
	if h3 != 0 {
		goto co
	}
	bv = aH
	eI = bs
	eJ = cX
cp:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(f == 22) != 0 {
		goto cq
	}
	bw = eJ
cr:
	sZ = m.G1
	if sZ == 0 {
		goto cs
	}
	bx = eI
ct:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(f == 23) != 0 {
		goto cu
	}
	eO = bv
cv:
	s3 = m.G1
	if s3 == 0 {
		aI = eO
		aJ = bx
		aK = F
		aA = A
		aL = bw
		aM = G
		aN = J
		aO = E
		goto d
	}
	eP = eO
	ih = bx
	eQ = F
	by = bw
	eR = G
cw:
	s4 = m.G1
	if s4 == 0 {
		goto cx
	}
	ij = ih
cy:
	aI = eP
	aJ = ij
	aK = eQ
	aA = A
	aL = by
	aM = eR
	aN = J
	aO = E
d:
	s5 = m.G1
	if s5 == 0 {
		goto cz
	}
	e = aI
	y = aJ
	g = aK
	z = aA
	t = aL
	u = aM
	h = aN
	i = aO
b:
	s6 = m.G1
	if s6 == 0 {
		goto cA
	}
	c0 = y
	aP = z
cB:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(f == 24) != 0 {
		goto cC
	}
cD:
	tb = m.G1
	if tb == 0 {
		goto cE
	}
	c1 = c0
cF:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(f == 25) != 0 {
		goto cG
	}
	c5 = t
cH:
	tK = m.G1
	if tK == 0 {
		goto cI
	}
	c6 = c1
	bz = u
cJ:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(f == 26) != 0 {
		goto cK
	}
cL:
	tQ = m.G1
	if tQ == 0 {
		goto cM
	}
cN:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(f == 27) != 0 {
		goto cO
	}
cP:
	tV = m.G1
	if tV != 0 {
		goto cQ
	}
	ir = 0
cR:
	C = ir
c:
	tW = m.G1
	if tW == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 36
	iw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(ac)))
	iy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	iD = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	iE = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = ix
	S = iF
	w = iy
	eV = iz
	eW = iA
	bA = iB
	eX = iC
	bB = iD
	d = iE
	goto U
a:
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = s
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 + 4
	t2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = r
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 36
	m.StepsLeft = b
	return 0
V:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	f = iM
	goto W
X:
	iO = m.G0
	eY = iO - 96
	m.G0 = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bC = base.B2i32(uint32(iP) <= uint32(eZ))
	aQ = eZ
	x = eY
	goto Y
Z:
	if bC != 0 {
		c7 = bC
		goto r
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	e0 = iR & 64
	if e0 != 0 {
		c7 = e0
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e2 = base.B2i32(uint32(e1) < 2)
	if uint32(e1) < 2 {
		e5 = e2
		H = aQ
		goto af
	}
	c7 = e2
r:
	c8 = c7
	goto aa
ab:
	m.StepsLeft = b - 1
	iT = Fn1278(m, c)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		j = c
		k = S
		l = w
		n = c8
		o = aQ
		p = bA
		q = bB
		r = d
		s = 0
		goto a
	}
	bD = iT
	goto ac
ad:
	if bD != 0 {
		e = c
		y = S
		g = w
		z = bD
		t = aQ
		u = bA
		h = bB
		i = d
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e4 = iW
	goto ae
ag:
	e6 = H + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	O = e6
	T = e7
	U = e7 - 13
	goto ah
ai:
	switch U {
	case 0:
		goto cT
	default:
		be = c
		ht = S
		cL = w
		cM = O
		cN = H
		av = T
		cO = U
		cP = d
		goto bW
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cU
	case 54:
		D = c
		al = S
		aa = w
		a5 = O
		gF = H
		cn = T
		co = U
		goto bh
	case 64:
		P = S
		goto ar
	case 79:
		C = T
		goto c
	case 84:
		goto cV
	case 85:
		fs = S
		goto an
	case 86:
		d0 = c
		cs = S
		d1 = w
		ct = O
		gQ = H
		d2 = T
		d3 = U
		goto bs
	case 88:
		goto cW
	case 89:
		goto cX
	case 97:
		goto s
	case 101:
		goto cY
	case 102:
		ft = S
		goto ap
	case 103:
		hG = c
		hH = S
		hI = w
		hJ = O
		hK = H
		hL = T
		hM = U
		hN = d
		goto b1
	case 105:
		goto cZ
	case 107:
	}
	bF = x + 92
	goto aj
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	i2 = i1 & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(H) <= uint32(i3) {
		aR = H
		goto i
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if i4 != 10 {
		aR = H
		goto i
	}
	c9 = H - 1
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if i5 != 13 {
		aR = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c9
	aR = c9
i:
	da = 8
	e9 = x + 88
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	db = 3
	aB = aR
	aC = fa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i6)+uint32(_consts[4]))))
	if dc == -1 {
		goto c0
	}
	if da <= dc {
		goto c1
	}
	fb = da * aC
	bE = fb + dc
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(da)*base.I64_extend_i32_u(aC))>>32) == 0)&base.B2i32(uint32(fb) <= uint32(bE)) == 0 {
		goto c2
	}
c3:
	dd = aB + 1
	if db < 0 {
		aB = dd
		aC = bE
		goto t
	}
	fc = db - 1
	if fc != 0 {
		db = fc
		aB = dd
		aC = bE
		goto t
	}
	de = bE
	df = dd
u:
	*(*int32)(unsafe.Add(a, uint32(x+92))) = df - aR
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i7 + i8
	C = de
	goto c
cW:
	C = 27
	goto c
cV:
	C = 7
	goto c
cZ:
	C = 11
	goto c
cX:
	C = 12
	goto c
cY:
	C = 13
	goto c
s:
	C = 10
	goto c
cT:
	e8 = 13
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(iZ) <= uint32(O) {
		C = e8
		goto c
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if i0 != 10 {
		C = e8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H + 2
	goto s
c0:
	de = aC
	df = aB
	goto u
c1:
	de = aC
	df = aB
	goto u
c2:
	*(*int32)(unsafe.Add(a, uint32(e9))) = 1
	goto c3
ak:
	dg = 0
	ja = m.G1
	if ja == 2 {
		goto c4
	}
	Q = c
	bH = bF
	fd = dg
	fe = dg
c5:
	jj = m.G1
	if jj == 2 {
		goto c6
	}
	aS = dg
c7:
	jq = m.G1
	if jq == 0 {
		goto c8
	}
	bJ = bH
	aT = fd
	aU = fe
c9:
	ju = m.G1
	if ju == 0 {
		goto da
	}
	bK = bJ
db:
	jw = m.G1
	fh = 0
	if base.B2i32(jw == fh)|base.B2i32(aS == fh) != 0 {
		goto dc
	}
dd:
	jy = m.G1
	if jy == 0 {
		goto de
	}
	bL = bK
df:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aS == 1) != 0 {
		goto dg
	}
	dh = bL
dh:
	jD = m.G1
	if jD == 0 {
		goto di
	}
	bM = dh
	aV = aU
dj:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(aS == 2) != 0 {
		goto dk
	}
	fk = bM
dl:
	jJ = m.G1
	if jJ == 0 {
		goto dm
	}
	di = fk
dn:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(aS == 3) != 0 {
		goto do
	}
dp:
	jN = m.G1
	if jN == 0 {
		goto dq
	}
	fm = di
	fn = aV
dr:
	jO = m.G1
	if jO == 0 {
		goto ds
	}
dt:
	fo = fn
du:
	jQ = m.G1
	if jQ == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fq = 1
	j0 = m.G1
	if j0 == fq {
		j = c
		k = bF
		l = w
		n = O
		o = H
		p = T
		q = U
		r = d
		s = fq
		goto a
	}
	dj = fp
	goto al
c4:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 16
	je = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(bG)))
	jg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Q = jf
	bH = ji
	fd = jg
	fe = jh
	goto c5
h:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bP
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Q
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = bO
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	fp = 0
	goto v
c6:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	aS = jp
	goto c7
c8:
	jr = m.G0
	ff = 16
	bI = jr - ff
	m.G0 = bI
	js = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	m.StepsLeft = b - 1
	fg = Fn10467(m, js, 2, ff, bH, bI+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = fg
	jt = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = jt
	aT = bI
	aU = fg
	goto c9
da:
	if bJ != 0 {
		fm = bJ
		fn = aU
		goto dr
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	bK = jv
	goto db
dc:
	m.StepsLeft = b - 1
	Fn1297(m, Q, bK, 2)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		bN = bK
		bO = aU
		bP = 0
		goto h
	}
	goto dd
de:
	jz = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	bL = jz
	goto df
dg:
	m.StepsLeft = b - 1
	jB = Fn9437(m, 16876645, 18, bL)
	a = m.M
	b = m.StepsLeft
	fi = 1
	jC = m.G1
	if jC == fi {
		bN = bL
		bO = aU
		bP = fi
		goto h
	}
	dh = jB
	goto dh
di:
	jE = *(*int32)(unsafe.Add(a, uint32(Q)+256))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dh
	jF = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = jF
	aV = jE
	goto dj
dk:
	fj = 1
	m.StepsLeft = b - 1
	jH = Fn10772(m, aV, bM, fj, aT)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == fj {
		bN = bM
		bO = aV
		bP = 2
		goto h
	}
	fk = jH
	goto dl
dm:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+240)))
	fl = jK | 4096
	*(*uint16)(unsafe.Add(a, uint32(Q)+240)) = uint16(fl)
	di = fl
	goto dn
do:
	m.StepsLeft = b - 1
	Fn1071(m, Q, 321)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		bN = di
		bO = aV
		bP = 3
		goto h
	}
	goto dp
dq:
	fo = 0
	goto du
ds:
	jP = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = jP + fm
	goto dt
dv:
	m.G0 = aT + 16
	fp = fo
	goto v
am:
	j2 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if j2 != 0 {
		goto dw
	}
	fr = 0
dx:
	C = fr
	goto c
dw:
	fr = dj
	goto dx
ao:
	C = 8
	goto c
aq:
	C = 32
	goto c
as:
	j6 = base.B2i32(1 < uint32(P))
	if 1 < uint32(P) {
		e = c
		y = P
		g = w
		z = O
		t = j6
		u = T
		h = U
		i = d
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = base.B2i32(uint32(j7) <= uint32(O))
	goto at
au:
	if bR != 0 {
		dk = bR
		goto w
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	fu = j9 & 64
	if fu != 0 {
		dk = fu
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fw = base.B2i32(uint32(fv) < 2)
	if uint32(fv) < 2 {
		Z = O
		fy = fw
		goto aA
	}
	dk = fw
w:
	bS = dk
	goto av
aw:
	m.StepsLeft = b - 1
	kb = Fn1278(m, c)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		j = c
		k = P
		l = w
		n = O
		o = bS
		p = T
		q = U
		r = d
		s = 2
		goto a
	}
	bT = kb
	goto ax
ay:
	if bT != 0 {
		e = c
		y = P
		g = w
		z = bT
		t = bS
		u = T
		h = U
		i = d
		goto b
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fx = ke
	goto az
aB:
	ad = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aD = base.B2i32(ak == 45)
	if aD != 0 {
		dl = ak
		ae = ad
		N = aD
		goto aC
	}
	kg = base.B2i32(ak != 13)
	if ak != 13 {
		e = c
		y = kg
		g = w
		z = Z
		t = ak
		u = ad
		h = aD
		i = d
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kh = base.B2i32(uint32(fz) <= uint32(ad))
	if uint32(fz) <= uint32(ad) {
		e = c
		y = kh
		g = w
		z = Z
		t = ak
		u = ad
		h = aD
		i = d
		goto b
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ki = base.B2i32(fA != 10)
	if fA != 10 {
		e = c
		y = ki
		g = w
		z = Z
		t = ak
		u = ad
		h = aD
		i = d
		goto b
	}
	fB = Z + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fB
	e = c
	y = fB
	g = w
	z = Z
	t = ak
	u = ad
	h = aD
	i = d
	goto b
aD:
	dm = 0
	kk = m.G1
	if kk == 2 {
		goto dy
	}
	V = c
	fC = dm
	fD = dm
dz:
	ks = m.G1
	if ks == 2 {
		goto dA
	}
	fE = dm
dB:
	kz = m.G1
	if kz == 0 {
		goto dC
	}
	bU = fC
	do = fD
dD:
	kB = m.G1
	if kB == 0 {
		goto dE
	}
	bV = do
dF:
	kE = m.G1
	fH = 0
	if base.B2i32(kE == fH)|base.B2i32(fE == fH) != 0 {
		goto dG
	}
	dp = bU
dH:
	kH = m.G1
	if kH == 0 {
		goto dI
	}
	fI = dp
dJ:
	bW = fI
	fJ = bV
dK:
	kJ = m.G1
	if kJ == 0 {
		goto dL
	}
	fL = fJ
dM:
	bX = fL
j:
	kM = m.G1
	if kM == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kW = m.G1
	if kW == 1 {
		j = c
		k = P
		l = w
		n = Z
		o = dl
		p = ae
		q = N
		r = d
		s = 3
		goto a
	}
	aq = ds
	goto aE
dy:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 12
	ko = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(dn)))
	kq = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	V = kp
	fC = kr
	fD = kq
	goto dz
dO:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = V
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = bU
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 12
	ds = 0
	goto k
dA:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 4
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	fE = ky
	goto dB
dC:
	fF = *(*int32)(unsafe.Add(a, uint32(V)+40))
	kA = *(*int32)(unsafe.Add(a, uint32(V)+44))
	bU = fF
	do = base.B2i32(uint32(kA) <= uint32(fF))
	goto dD
dE:
	if do != 0 {
		goto x
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+240)))
	if kC&64 != 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(V)+32))
	kD = base.B2i32(uint32(fG) < 2)
	if uint32(fG) < 2 {
		bW = bU
		fJ = kD
		goto dK
	}
x:
	bV = -1
	goto dF
dG:
	m.StepsLeft = b - 1
	kF = Fn1278(m, V)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		goto dO
	}
	dp = kF
	goto dH
dI:
	if dp != 0 {
		bX = bV
		goto j
	}
	kI = *(*int32)(unsafe.Add(a, uint32(V)+40))
	fI = kI
	goto dJ
dL:
	dq = bW + 1
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = dq
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fK != 13 {
		bX = fK
		goto j
	}
	kK = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if uint32(kK) <= uint32(dq) {
		goto dP
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if kL != 10 {
		bX = 13
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = bW + 2
	fL = 10
	goto dM
dP:
	ds = 13
	goto k
dN:
	ds = bX
	goto k
aF:
	kY = base.B2i32(aq == -1)
	if aq == -1 {
		e = c
		y = P
		g = w
		z = kY
		t = aq
		u = ae
		h = N
		i = d
		goto b
	}
	bY = base.B2i32(aq != 92)
	goto aG
aH:
	if bY != 0 {
		ar = c
		as = P
		fZ = bY
		B = aq
		goto aS
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bZ = base.B2i32(uint32(k0) <= uint32(fM))
	aE = fM
	goto aI
aJ:
	if bZ != 0 {
		b5 = P
		b6 = bZ
		goto p
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	fO = base.B2i32(fN|32 != 117)
	if fN|32 != 117 {
		b5 = P
		b6 = fO
		goto p
	}
	b0 = fO
	goto aK
aL:
	dt = 0
	k3 = m.G1
	if k3 == 2 {
		goto dQ
	}
	W = c
	fP = dt
	fQ = dt
dR:
	lb = m.G1
	if lb == 2 {
		goto dS
	}
	fR = dt
dT:
	li = m.G1
	if li == 0 {
		goto dU
	}
	b1 = fP
	dv = fQ
dV:
	lk = m.G1
	if lk == 0 {
		goto dW
	}
	b2 = dv
dX:
	ln = m.G1
	fU = 0
	if base.B2i32(ln == fU)|base.B2i32(fR == fU) != 0 {
		goto dY
	}
	dw = b1
dZ:
	lq = m.G1
	if lq == 0 {
		goto d0
	}
	fV = dw
d1:
	b3 = fV
	fW = b2
d2:
	ls = m.G1
	if ls == 0 {
		goto d3
	}
	fY = fW
d4:
	b4 = fY
l:
	lv = m.G1
	if lv == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lF = m.G1
	if lF == 1 {
		j = c
		k = P
		l = w
		n = b0
		o = aE
		p = ae
		q = N
		r = d
		s = 4
		goto a
	}
	dA = dz
	goto aM
dQ:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 12
	k7 = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(du)))
	k9 = *(*int32)(unsafe.Add(a, uint32(du)+4))
	la = *(*int32)(unsafe.Add(a, uint32(du)+8))
	W = k8
	fP = la
	fQ = k9
	goto dR
d6:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = W
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = b1
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 12
	dz = 0
	goto m
dS:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	fR = lh
	goto dT
dU:
	fS = *(*int32)(unsafe.Add(a, uint32(W)+40))
	lj = *(*int32)(unsafe.Add(a, uint32(W)+44))
	b1 = fS
	dv = base.B2i32(uint32(lj) <= uint32(fS))
	goto dV
dW:
	if dv != 0 {
		goto y
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(W)+240)))
	if ll&64 != 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)+32))
	lm = base.B2i32(uint32(fT) < 2)
	if uint32(fT) < 2 {
		b3 = b1
		fW = lm
		goto d2
	}
y:
	b2 = -1
	goto dX
dY:
	m.StepsLeft = b - 1
	lo = Fn1278(m, W)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto d6
	}
	dw = lo
	goto dZ
d0:
	if dw != 0 {
		b4 = b2
		goto l
	}
	lr = *(*int32)(unsafe.Add(a, uint32(W)+40))
	fV = lr
	goto d1
d3:
	dx = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = dx
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fX != 13 {
		b4 = fX
		goto l
	}
	lt = *(*int32)(unsafe.Add(a, uint32(W)+44))
	if uint32(lt) <= uint32(dx) {
		goto d7
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if lu != 10 {
		b4 = 13
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = b3 + 2
	fY = 10
	goto d4
d7:
	dz = 13
	goto m
d5:
	dz = b4
	goto m
aN:
	b7 = b5
	goto aO
aP:
	m.StepsLeft = b - 1
	lJ = Fn1316(m, c, b7, w)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		j = c
		k = b7
		l = w
		n = b6
		o = aE
		p = ae
		q = N
		r = d
		s = 5
		goto a
	}
	dB = lJ
	goto aQ
aR:
	C = dB | 128
	goto c
aT:
	aW = fZ
	goto aU
aV:
	f0 = lM
	goto aW
aX:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 6) != 0 {
		goto d8
	}
d9:
	mA = m.G1
	if mA == 0 {
		e = ar
		y = as
		g = w
		z = aW
		t = B
		u = ae
		h = N
		i = d
		goto b
	}
	goto aY
d8:
	aX = 0
	lP = m.G1
	if lP == 2 {
		goto ea
	}
	af = ar
	f1 = aX
	f2 = aX
	f3 = aX
	f4 = aX
eb:
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	dC = aX
ed:
	l9 = m.G1
	if l9 == 0 {
		goto ee
	}
	b8 = f1
	b9 = f2
	aZ = f3
	dD = f4
ef:
	me = m.G1
	f6 = 0
	if base.B2i32(me == f6)|base.B2i32(dC == f6) != 0 {
		goto eg
	}
	ca = b8
eh:
	mh = m.G1
	if mh != 0 {
		goto ei
	}
	dE = base.B2i32(0 < ca)
ej:
	mi = m.G1
	if mi == 0 {
		goto ek
	}
	dF = ca
el:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(dC == 1) != 0 {
		goto em
	}
en:
	mm = m.G1
	if mm == 0 {
		goto z
	}
	f9 = dF
eo:
	mn = m.G1
	if mn == 0 {
		goto ep
	}
z:
	mp = m.G1
	if mp == 0 {
		goto eq
	}
A:
	mz = m.G1
	if mz == 1 {
		j = ar
		k = as
		l = w
		n = aW
		o = B
		p = ae
		q = N
		r = d
		s = 6
		goto a
	}
	goto d9
ea:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 20
	lT = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(aY)))
	lV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	lY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	af = lU
	f1 = lY
	f2 = lV
	f3 = lW
	f4 = lX
	goto eb
B:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = gc
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = af
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = dD
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 20
	goto A
ec:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	dC = l8
	goto ed
ee:
	ma = m.G0
	f5 = ma - 16
	m.G0 = f5
	mb = *(*int32)(unsafe.Add(a, uint32(af)+44))
	mc = *(*int32)(unsafe.Add(a, uint32(af)+156))
	md = *(*int32)(unsafe.Add(a, uint32(af)+40))
	b8 = md - 1
	b9 = mb
	aZ = f5
	dD = mc
	goto ef
eg:
	m.StepsLeft = b - 1
	mf = Fn4548(m, b8, b9, dD)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		ga = b8
		gb = b9
		gc = 0
		goto B
	}
	ca = mf
	goto eh
ei:
	dE = b9
	goto ej
ek:
	if dE != 0 {
		f9 = ca
		goto eo
	}
	mj = *(*int32)(unsafe.Add(a, uint32(af)+156))
	f7 = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	dF = f7
	goto el
em:
	m.StepsLeft = b - 1
	Fn1339(m, af, 16963691, aZ)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	ml = m.G1
	if ml == f8 {
		ga = dF
		gb = dE
		gc = f8
		goto B
	}
	goto en
ep:
	mo = *(*int32)(unsafe.Add(a, uint32(af)+40))
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = mo + f9 - 1
	goto z
eq:
	m.G0 = aZ + 16
	goto A
aZ:
	switch B - 9 {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		goto et
	case 3:
		goto eu
	case 4:
		goto ev
	default:
		gd = 0
	case 23:
		goto ew
	}
ex:
	at = gd
e:
	cb = base.B2i32(at == 0)
	cc = at
	goto a0
eu:
	gd = 102
	goto ex
ev:
	at = 114
	goto e
et:
	at = 118
	goto e
er:
	at = 116
	goto e
es:
	at = 110
	goto e
ew:
	at = 115
	goto e
a1:
	if cb != 0 {
		a1 = ar
		gq = as
		a2 = w
		a3 = cb
		a4 = cc
		goto a6
	}
	ge = 1
	dG = cc << (uint(ge) % 32)
	gf = dG | ge
	gg = *(*int32)(unsafe.Add(a, _consts[6]))
	gh = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	mD = base.B2i32(as == 0)
	if as == 0 {
		dH = mD
		goto C
	}
	mE = base.B2i32(uint32(B) < 32)
	if uint32(B) < 32 {
		dH = mE
		goto C
	}
	gi = base.B2i32(B != 127)
	if B != 127 {
		dO = gh
		dP = gi
		dQ = dG
		dR = gg
		dS = gf
		goto a8
	}
	dH = gi
C:
	cd = gh
	dI = dH
	ce = dG
	cf = gg
	cg = gf
	goto a2
a3:
	gj = 0
	mG = m.G1
	if mG == 2 {
		goto ey
	}
	ch = 16910153
	dK = 36
	gk = gj
ez:
	mO = m.G1
	if mO == 2 {
		goto eA
	}
	gl = gj
eB:
	mV = m.G1
	if mV == 0 {
		goto eC
	}
	dL = gk
eD:
	mX = m.G1
	gm = 0
	if base.B2i32(mX == gm)|base.B2i32(gl == gm) != 0 {
		goto eE
	}
	gn = ch
eF:
	m0 = m.G1
	if m0 == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	na = m.G1
	if na == 1 {
		j = cd
		k = dI
		l = ce
		n = cf
		o = B
		p = cg
		q = N
		r = d
		s = 7
		goto a
	}
	dN = gp
	goto a4
ey:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 12
	mK = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	mM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	ch = mL
	dK = mM
	gk = mN
	goto ez
eH:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ch
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dL
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 12
	gp = 0
	goto D
eA:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	gl = mU
	goto eB
eC:
	mW = *(*int32)(unsafe.Add(a, _consts[7]))
	dL = mW
	goto eD
eE:
	m.StepsLeft = b - 1
	mY = Fn9443(m, dL, ch, dK, 2)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		goto eH
	}
	gn = mY
	goto eF
eG:
	gp = gn
	goto D
a7:
	nd = base.B2i32(uint32(B) < 32)
	if uint32(B) < 32 {
		e = a1
		y = nd
		g = a2
		z = a3
		t = B
		u = a4
		h = N
		i = d
		goto b
	}
	gr = base.B2i32(B != 127)
	if B != 127 {
		gA = a1
		gB = gr
		gC = a2
		gD = a3
		gE = a4
		goto bf
	}
	e = a1
	y = gr
	g = a2
	z = a3
	t = B
	u = a4
	h = N
	i = d
	goto b
a9:
	gs = 0
	nf = m.G1
	if nf == 2 {
		goto eI
	}
	ci = 16910113
	dU = 39
	gt = gs
eJ:
	nn = m.G1
	if nn == 2 {
		goto eK
	}
	gu = gs
eL:
	nu = m.G1
	if nu == 0 {
		goto eM
	}
	dV = gt
eN:
	nw = m.G1
	gv = 0
	if base.B2i32(nw == gv)|base.B2i32(gu == gv) != 0 {
		goto eO
	}
	gw = ci
eP:
	nz = m.G1
	if nz == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nJ = m.G1
	if nJ == 1 {
		j = dO
		k = dP
		l = dQ
		n = dR
		o = B
		p = dS
		q = N
		r = d
		s = 8
		goto a
	}
	gy = gx
	goto ba
eI:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 12
	nj = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(dT)))
	nl = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	ci = nk
	dU = nl
	gt = nm
	goto eJ
eR:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ci
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = dV
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 12
	gx = 0
	goto E
eK:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	gu = nt
	goto eL
eM:
	nv = *(*int32)(unsafe.Add(a, _consts[7]))
	dV = nv
	goto eN
eO:
	m.StepsLeft = b - 1
	nx = Fn9443(m, dV, ci, dU, 2)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		goto eR
	}
	gw = nx
	goto eP
eQ:
	gx = gw
	goto E
bb:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dX
	cm = x + 16
	goto bc
bd:
	m.StepsLeft = b - 1
	nM = Fn10772(m, cj, ck, 2, cm)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		j = cj
		k = cm
		l = dY
		n = ck
		o = B
		p = cl
		q = N
		r = d
		s = 9
		goto a
	}
	gz = nM
	goto be
bg:
	C = B | 128
	goto c
bi:
	nQ = *(*int32)(unsafe.Add(a, uint32(D)+44))
	cp = base.B2i32(uint32(nQ) <= uint32(a5))
	goto bj
bk:
	if cp != 0 {
		dZ = cp
		goto F
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+240)))
	gG = nS & 64
	if gG != 0 {
		dZ = gG
		goto F
	}
	gH = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gI = base.B2i32(uint32(gH) < 2)
	if uint32(gH) < 2 {
		am = a5
		gK = gI
		goto bq
	}
	dZ = gI
F:
	cq = dZ
	goto bl
bm:
	m.StepsLeft = b - 1
	nU = Fn1278(m, D)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		j = D
		k = al
		l = aa
		n = a5
		o = cq
		p = cn
		q = co
		r = d
		s = 10
		goto a
	}
	cr = nU
	goto bn
bo:
	if cr != 0 {
		e = D
		y = al
		g = aa
		z = cr
		t = cq
		u = cn
		h = co
		i = d
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gJ = nX
	goto bp
br:
	ab = am + 1
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ab
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	au = base.B2i32(ag != 13)
	if au == 0 {
		goto eS
	}
	gO = al & 1
	if gO != 0 {
		e = D
		y = al
		g = aa
		z = gO
		t = ab
		u = ag
		h = au
		i = d
		goto b
	}
	gP = base.B2i32(ag == 45)
	if ag == 45 {
		v = D
		X = al
		K = aa
		gT = gP
		aF = ab
		cu = ag
		an = au
		goto bv
	}
	e = D
	y = al
	g = aa
	z = gP
	t = ab
	u = ag
	h = au
	i = d
	goto b
eS:
	gL = *(*int32)(unsafe.Add(a, uint32(D)+44))
	nZ = base.B2i32(uint32(gL) <= uint32(ab))
	if uint32(gL) <= uint32(ab) {
		e = D
		y = nZ
		g = aa
		z = am
		t = ab
		u = ag
		h = au
		i = d
		goto b
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	n0 = base.B2i32(gM != 10)
	if gM != 10 {
		e = D
		y = n0
		g = aa
		z = am
		t = ab
		u = ag
		h = au
		i = d
		goto b
	}
	gN = am + 2
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = gN
	e = D
	y = gN
	g = aa
	z = am
	t = ab
	u = ag
	h = au
	i = d
	goto b
bt:
	d4 = cs & 1
	if d4 != 0 {
		e = d0
		y = cs
		g = d1
		z = d4
		t = ct
		u = d2
		h = d3
		i = d
		goto b
	}
	gR = d4
	gS = ct
	goto bu
bw:
	n3 = *(*int32)(unsafe.Add(a, uint32(v)+44))
	cv = base.B2i32(uint32(n3) <= uint32(aF))
	goto bx
by:
	if cv != 0 {
		d5 = cv
		goto G
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+240)))
	gU = n5 & 64
	if gU != 0 {
		d5 = gU
		goto G
	}
	gV = *(*int32)(unsafe.Add(a, uint32(v)+32))
	gW = base.B2i32(uint32(gV) < 2)
	if uint32(gV) < 2 {
		gY = gW
		R = aF
		goto bE
	}
	d5 = gW
G:
	d6 = d5
	goto bz
bA:
	m.StepsLeft = b - 1
	n7 = Fn1278(m, v)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		j = v
		k = X
		l = K
		n = d6
		o = aF
		p = cu
		q = an
		r = d
		s = 11
		goto a
	}
	cw = n7
	goto bB
bC:
	if cw != 0 {
		e = v
		y = X
		g = K
		z = cw
		t = aF
		u = cu
		h = an
		i = d
		goto b
	}
	oa = *(*int32)(unsafe.Add(a, uint32(v)+40))
	gX = oa
	goto bD
bF:
	gZ = R + 1
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = gZ
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d7 != 63 {
		d8 = base.B2i32(d7 == 92)
		L = d7
		I = gZ
		goto bG
	}
	C = 127
	goto c
bH:
	if d8 != 0 {
		oe = *(*int32)(unsafe.Add(a, uint32(v)+44))
		cy = base.B2i32(uint32(oe) <= uint32(I))
		goto bI
	}
	a6 = 13
	cx = base.B2i32(L != a6)
	if L != a6 {
		a8 = X
		hf = a6
		a9 = cx
		goto bR
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+44))
	od = base.B2i32(uint32(g0) <= uint32(I))
	if uint32(g0) <= uint32(I) {
		aw = v
		ao = X
		aG = K
		A = a6
		bj = R
		bk = od
		bl = cx
		E = I
		goto g
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	g2 = base.B2i32(g1 != 10)
	if g1 != 10 {
		aw = v
		ao = X
		aG = K
		A = a6
		bj = R
		bk = g2
		bl = cx
		E = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = R + 2
	aw = v
	ao = X
	aG = K
	A = 10
	bj = R
	bk = g2
	bl = cx
	E = I
	goto g
bJ:
	if cy != 0 {
		cE = X
		cF = cy
		goto q
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	g4 = base.B2i32(g3|32 != 117)
	if g3|32 != 117 {
		cE = X
		cF = g4
		goto q
	}
	cz = g4
	goto bK
bL:
	d9 = 0
	oh = m.G1
	if oh == 2 {
		goto eT
	}
	Y = v
	g5 = d9
	g6 = d9
eU:
	op = m.G1
	if op == 2 {
		goto eV
	}
	g7 = d9
eW:
	ow = m.G1
	if ow == 0 {
		goto eX
	}
	cA = g5
	eb = g6
eY:
	oy = m.G1
	if oy == 0 {
		goto eZ
	}
	cB = eb
e0:
	oB = m.G1
	ha = 0
	if base.B2i32(oB == ha)|base.B2i32(g7 == ha) != 0 {
		goto e1
	}
	ec = cA
e2:
	oE = m.G1
	if oE == 0 {
		goto e3
	}
	hb = ec
e4:
	cC = hb
	hc = cB
e5:
	oG = m.G1
	if oG == 0 {
		goto e6
	}
	he = hc
e7:
	cD = he
n:
	oJ = m.G1
	if oJ == 0 {
		goto e8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	oT = m.G1
	if oT == 1 {
		j = v
		k = X
		l = K
		n = cz
		o = R
		p = L
		q = an
		r = I
		s = 12
		goto a
	}
	eg = ef
	goto bM
eT:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 12
	ol = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(ol)))
	om = *(*int32)(unsafe.Add(a, uint32(ea)))
	on = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	Y = om
	g5 = oo
	g6 = on
	goto eU
e9:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = Y
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = cA
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 12
	ef = 0
	goto o
eV:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	g7 = ov
	goto eW
eX:
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	ox = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	cA = g8
	eb = base.B2i32(uint32(ox) <= uint32(g8))
	goto eY
eZ:
	if eb != 0 {
		goto H
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+240)))
	if oz&64 != 0 {
		goto H
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	oA = base.B2i32(uint32(g9) < 2)
	if uint32(g9) < 2 {
		cC = cA
		hc = oA
		goto e5
	}
H:
	cB = -1
	goto e0
e1:
	m.StepsLeft = b - 1
	oC = Fn1278(m, Y)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto e9
	}
	ec = oC
	goto e2
e3:
	if ec != 0 {
		cD = cB
		goto n
	}
	oF = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	hb = oF
	goto e4
e6:
	ed = cC + 1
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = ed
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if hd != 13 {
		cD = hd
		goto n
	}
	oH = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	if uint32(oH) <= uint32(ed) {
		goto fa
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if oI != 10 {
		cD = 13
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = cC + 2
	he = 10
	goto e7
fa:
	ef = 13
	goto o
e8:
	ef = cD
	goto o
bN:
	a7 = cE
	goto bO
bP:
	m.StepsLeft = b - 1
	oX = Fn1316(m, v, a7, K)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		j = v
		k = a7
		l = K
		n = cF
		o = R
		p = L
		q = an
		r = I
		s = 13
		goto a
	}
	eh = oX
	goto bQ
bS:
	hg = base.B2i32(0 <= base.I32_extend8_s(L))
	if 0 <= base.I32_extend8_s(L) {
		aw = v
		ao = a8
		aG = K
		A = L
		bj = hg
		bk = L
		bl = a9
		E = I
		goto g
	}
	cG = L
	cH = hg
	goto bT
bU:
	ba = 0
	o2 = m.G1
	if o2 == 2 {
		goto fb
	}
	ah = v
	hh = ba
	hi = ba
	hj = ba
	hk = ba
fc:
	pc = m.G1
	if pc == 2 {
		goto fd
	}
	ei = ba
fe:
	pj = m.G1
	if pj == 0 {
		goto ff
	}
	cI = hh
	cJ = hi
	bc = hj
	ej = hk
fg:
	po = m.G1
	hm = 0
	if base.B2i32(po == hm)|base.B2i32(ei == hm) != 0 {
		goto fh
	}
	cK = cI
fi:
	pr = m.G1
	if pr != 0 {
		goto fj
	}
	ek = base.B2i32(0 < cK)
fk:
	ps = m.G1
	if ps == 0 {
		goto fl
	}
	el = cK
fm:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(ei == 1) != 0 {
		goto fn
	}
fo:
	pw = m.G1
	if pw == 0 {
		goto I
	}
	hp = el
fp:
	px = m.G1
	if px == 0 {
		goto fq
	}
I:
	pz = m.G1
	if pz == 0 {
		goto fr
	}
J:
	pJ = m.G1
	if pJ == 1 {
		j = v
		k = a8
		l = K
		n = cG
		o = cH
		p = L
		q = a9
		r = I
		s = 14
		goto a
	}
	goto bV
fb:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 20
	o6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	o8 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	pb = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ah = o7
	hh = pb
	hi = o8
	hj = o9
	hk = pa
	goto fc
K:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = hs
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ah
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = ej
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 20
	goto J
fd:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	ei = pi
	goto fe
ff:
	pk = m.G0
	hl = pk - 16
	m.G0 = hl
	pl = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	pm = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	pn = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	cI = pn - 1
	cJ = pl
	bc = hl
	ej = pm
	goto fg
fh:
	m.StepsLeft = b - 1
	pp = Fn4548(m, cI, cJ, ej)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		hq = cI
		hr = cJ
		hs = 0
		goto K
	}
	cK = pp
	goto fi
fj:
	ek = cJ
	goto fk
fl:
	if ek != 0 {
		hp = cK
		goto fp
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	hn = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	*(*int32)(unsafe.Add(a, uint32(bc))) = hn
	el = hn
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn1339(m, ah, 16963691, bc)
	a = m.M
	b = m.StepsLeft
	ho = 1
	pv = m.G1
	if pv == ho {
		hq = el
		hr = ek
		hs = ho
		goto K
	}
	goto fo
fq:
	py = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = py + hp - 1
	goto I
fr:
	m.G0 = bc + 16
	goto J
bX:
	pM = base.B2i32(0 <= base.I32_extend8_s(av))
	if 0 <= base.I32_extend8_s(av) {
		C = av
		goto c
	}
	cQ = pM
	goto bY
bZ:
	bf = 0
	pO = m.G1
	if pO == 2 {
		goto fs
	}
	ai = be
	hu = bf
	hv = bf
	hw = bf
	hx = bf
ft:
	pY = m.G1
	if pY == 2 {
		goto fu
	}
	em = bf
fv:
	p5 = m.G1
	if p5 == 0 {
		goto fw
	}
	cR = hu
	cS = hv
	bh = hw
	en = hx
fx:
	qa = m.G1
	hz = 0
	if base.B2i32(qa == hz)|base.B2i32(em == hz) != 0 {
		goto fy
	}
	cT = cR
fz:
	qd = m.G1
	if qd != 0 {
		goto fA
	}
	eo = base.B2i32(0 < cT)
fB:
	qe = m.G1
	if qe == 0 {
		goto fC
	}
	ep = cT
fD:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(em == 1) != 0 {
		goto fE
	}
fF:
	qi = m.G1
	if qi == 0 {
		goto L
	}
	hC = ep
fG:
	qj = m.G1
	if qj == 0 {
		goto fH
	}
L:
	ql = m.G1
	if ql == 0 {
		goto fI
	}
M:
	qv = m.G1
	if qv == 1 {
		j = be
		k = cQ
		l = cL
		n = cM
		o = cN
		p = av
		q = cO
		r = cP
		s = 15
		goto a
	}
	goto b0
fs:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 20
	pS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(bg)))
	pU = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	pX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ai = pT
	hu = pX
	hv = pU
	hw = pV
	hx = pW
	goto ft
N:
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = hF
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 4
	qr = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ai
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = en
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 20
	goto M
fu:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	em = p4
	goto fv
fw:
	p6 = m.G0
	hy = p6 - 16
	m.G0 = hy
	p7 = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	p8 = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	p9 = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	cR = p9 - 1
	cS = p7
	bh = hy
	en = p8
	goto fx
fy:
	m.StepsLeft = b - 1
	qb = Fn4548(m, cR, cS, en)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		hD = cR
		hE = cS
		hF = 0
		goto N
	}
	cT = qb
	goto fz
fA:
	eo = cS
	goto fB
fC:
	if eo != 0 {
		hC = cT
		goto fG
	}
	qf = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	hA = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	*(*int32)(unsafe.Add(a, uint32(bh))) = hA
	ep = hA
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn1339(m, ai, 16963691, bh)
	a = m.M
	b = m.StepsLeft
	hB = 1
	qh = m.G1
	if qh == hB {
		hD = ep
		hE = eo
		hF = hB
		goto N
	}
	goto fF
fH:
	qk = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = qk + hC - 1
	goto L
fI:
	m.G0 = bh + 16
	goto M
b2:
	C = 9
	goto c
b3:
	switch A - 9 {
	case 0:
		goto fJ
	case 1:
		goto fK
	case 2:
		goto fL
	case 3:
		goto fM
	case 4:
		goto fN
	default:
		hO = 0
	case 23:
		goto fO
	}
fP:
	ax = hO
f:
	ay = base.B2i32(A != 127) & base.B2i32(31 < uint32(A))
	cU = ax
	J = base.B2i32(ax == 0)
	goto b4
fM:
	hO = 102
	goto fP
fN:
	ax = 114
	goto f
fL:
	ax = 118
	goto f
fJ:
	ax = 116
	goto f
fK:
	ax = 110
	goto f
fO:
	ax = 115
	goto f
b5:
	if J != 0 {
		eP = aw
		ih = ao
		eQ = aG
		by = ay
		eR = cU
		goto cw
	}
	hP = 1
	qA = *(*int32)(unsafe.Add(a, _consts[6]))
	qB = *(*int32)(unsafe.Add(a, uint32(aw)+256))
	az = qB
	F = qA
	G = cU<<(uint(hP)%32) | hP
	goto b6
b7:
	if ay != 0 {
		aH = az
		eC = ao
		cX = ay
		goto cj
	}
	bm = base.B2i32(ao == 0)
	goto b8
b9:
	hQ = qD
	goto ca
cb:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(f == 16) != 0 {
		goto fQ
	}
	bn = ay
fR:
	ra = m.G1
	if ra == 0 {
		goto fS
	}
	bo = bm
fT:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(f == 17) != 0 {
		goto fU
	}
	eu = az
fV:
	re = m.G1
	if re == 0 {
		aI = eu
		aJ = bo
		aK = F
		aA = A
		aL = bn
		aM = G
		aN = J
		aO = E
		goto d
	}
	bp = eu
	ev = bo
	ew = bn
	goto cc
fQ:
	hR = 0
	qF = m.G1
	if qF == 2 {
		goto fW
	}
	cV = 16910153
	er = 36
	hS = hR
fX:
	qN = m.G1
	if qN == 2 {
		goto fY
	}
	hT = hR
fZ:
	qU = m.G1
	if qU == 0 {
		goto f0
	}
	es = hS
f1:
	qW = m.G1
	hU = 0
	if base.B2i32(qW == hU)|base.B2i32(hT == hU) != 0 {
		goto f2
	}
	hV = cV
f3:
	qZ = m.G1
	if qZ == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	q9 = m.G1
	if q9 == 1 {
		j = az
		k = bm
		l = F
		n = A
		o = ay
		p = G
		q = J
		r = E
		s = 16
		goto a
	}
	bn = hW
	goto fR
fW:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 12
	qJ = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(eq)))
	qL = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	cV = qK
	er = qL
	hS = qM
	goto fX
f5:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = 0
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(et))) = cV
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = es
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 12
	hW = 0
	goto O
fY:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	hT = qT
	goto fZ
f0:
	qV = *(*int32)(unsafe.Add(a, _consts[7]))
	es = qV
	goto f1
f2:
	m.StepsLeft = b - 1
	qX = Fn9443(m, es, cV, er, 2)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		goto f5
	}
	hV = qX
	goto f3
f4:
	hW = hV
	goto O
fS:
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = bn
	bo = x + 80
	goto fT
fU:
	m.StepsLeft = b - 1
	rc = Fn10772(m, az, F, 2, bo)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		j = az
		k = bo
		l = F
		n = A
		o = bn
		p = G
		q = J
		r = E
		s = 17
		goto a
	}
	eu = rc
	goto fV
cd:
	hX = 0
	rg = m.G1
	if rg == 2 {
		goto f6
	}
	cW = 16910296
	ey = 33
	hY = hX
f7:
	ro = m.G1
	if ro == 2 {
		goto f8
	}
	hZ = hX
f9:
	rv = m.G1
	if rv == 0 {
		goto ga
	}
	ez = hY
gb:
	rx = m.G1
	h0 = 0
	if base.B2i32(rx == h0)|base.B2i32(hZ == h0) != 0 {
		goto gc
	}
	h1 = cW
gd:
	rA = m.G1
	if rA == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	rK = m.G1
	if rK == 1 {
		j = bp
		k = ev
		l = F
		n = A
		o = ew
		p = G
		q = J
		r = E
		s = 18
		goto a
	}
	bq = h2
	goto ce
f6:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 12
	rk = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(ex)))
	rm = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	cW = rl
	ey = rm
	hY = rn
	goto f7
gf:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = 0
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cW
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = ez
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 12
	h2 = 0
	goto P
f8:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 4
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	hZ = ru
	goto f9
ga:
	rw = *(*int32)(unsafe.Add(a, _consts[7]))
	ez = rw
	goto gb
gc:
	m.StepsLeft = b - 1
	ry = Fn9443(m, ez, cW, ey, 2)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		goto gf
	}
	h1 = ry
	goto gd
ge:
	h2 = h1
	goto P
cf:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bq
	br = x - -64
	goto cg
ch:
	m.StepsLeft = b - 1
	rN = Fn10772(m, bp, F, 2, br)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		j = bp
		k = br
		l = F
		n = A
		o = bq
		p = G
		q = J
		r = E
		s = 19
		goto a
	}
	eB = rN
	goto ci
ck:
	bs = eC
	goto cl
cm:
	h3 = rQ
	goto cn
co:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(f == 20) != 0 {
		goto gg
	}
	bt = cX
gh:
	so = m.G1
	if so == 0 {
		goto gi
	}
	bu = bs
gj:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(f == 21) != 0 {
		goto gk
	}
	eH = aH
gl:
	ss = m.G1
	if ss == 0 {
		aI = eH
		aJ = bu
		aK = F
		aA = A
		aL = bt
		aM = G
		aN = J
		aO = E
		goto d
	}
	bv = eH
	eI = bu
	eJ = bt
	goto cp
gg:
	h4 = 0
	rT = m.G1
	if rT == 2 {
		goto gm
	}
	cY = 16910190
	eE = 39
	h5 = h4
gn:
	r1 = m.G1
	if r1 == 2 {
		goto gp
	}
	h6 = h4
gq:
	r8 = m.G1
	if r8 == 0 {
		goto gr
	}
	eF = h5
gs:
	sa = m.G1
	h7 = 0
	if base.B2i32(sa == h7)|base.B2i32(h6 == h7) != 0 {
		goto gt
	}
	h8 = cY
gu:
	sd = m.G1
	if sd == 0 {
		goto gv
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	sn = m.G1
	if sn == 1 {
		j = aH
		k = bs
		l = F
		n = A
		o = cX
		p = G
		q = J
		r = E
		s = 20
		goto a
	}
	bt = h9
	goto gh
gm:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 12
	rX = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(eD)))
	rZ = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	cY = rY
	eE = rZ
	h5 = r0
	goto gn
gw:
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = 0
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si + 4
	sj = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cY
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eF
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 12
	h9 = 0
	goto Q
gp:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	h6 = r7
	goto gq
gr:
	r9 = *(*int32)(unsafe.Add(a, _consts[7]))
	eF = r9
	goto gs
gt:
	m.StepsLeft = b - 1
	sb = Fn9443(m, eF, cY, eE, 2)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		goto gw
	}
	h8 = sb
	goto gu
gv:
	h9 = h8
	goto Q
gi:
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bt
	bu = x + 48
	goto gj
gk:
	m.StepsLeft = b - 1
	sq = Fn10772(m, aH, F, 2, bu)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		j = aH
		k = bu
		l = F
		n = A
		o = bt
		p = G
		q = J
		r = E
		s = 21
		goto a
	}
	eH = sq
	goto gl
cq:
	ia = 0
	su = m.G1
	if su == 2 {
		goto gx
	}
	cZ = 16910230
	eL = 36
	ib = ia
gy:
	sC = m.G1
	if sC == 2 {
		goto gz
	}
	ic = ia
gA:
	sJ = m.G1
	if sJ == 0 {
		goto gB
	}
	eM = ib
gC:
	sL = m.G1
	id = 0
	if base.B2i32(sL == id)|base.B2i32(ic == id) != 0 {
		goto gD
	}
	ie = cZ
gE:
	sO = m.G1
	if sO == 0 {
		goto gF
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	sY = m.G1
	if sY == 1 {
		j = bv
		k = eI
		l = F
		n = A
		o = eJ
		p = G
		q = J
		r = E
		s = 22
		goto a
	}
	bw = ig
	goto cr
gx:
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx - 12
	sy = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(sy)))
	sz = *(*int32)(unsafe.Add(a, uint32(eK)))
	sA = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	cZ = sz
	eL = sA
	ib = sB
	goto gy
gG:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = 0
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cZ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = eM
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 12
	ig = 0
	goto R
gz:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 4
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	ic = sI
	goto gA
gB:
	sK = *(*int32)(unsafe.Add(a, _consts[7]))
	eM = sK
	goto gC
gD:
	m.StepsLeft = b - 1
	sM = Fn9443(m, eM, cZ, eL, 2)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		goto gG
	}
	ie = sM
	goto gE
gF:
	ig = ie
	goto R
cs:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bw
	bx = x + 32
	goto ct
cu:
	m.StepsLeft = b - 1
	s1 = Fn10772(m, bv, F, 2, bx)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		j = bv
		k = bx
		l = F
		n = A
		o = bw
		p = G
		q = J
		r = E
		s = 23
		goto a
	}
	eO = s1
	goto cv
cx:
	ii = base.B2i32(by == 0)
	if by == 0 {
		e = eP
		y = ii
		g = eQ
		z = A
		t = by
		u = eR
		h = J
		i = E
		goto b
	}
	ij = ii
	goto cy
cz:
	C = aA & 159
	goto c
cA:
	s7 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c0 = s8 - g
	aP = s7
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn1297(m, e, aP, c0)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		j = e
		k = c0
		l = g
		n = aP
		o = t
		p = u
		q = h
		r = i
		s = 24
		goto a
	}
	goto cD
cE:
	tc = *(*int32)(unsafe.Add(a, uint32(e)+156))
	c1 = tc
	goto cF
cG:
	ik = 0
	te = m.G1
	if te == 2 {
		goto gH
	}
	c3 = 16782920
	eS = 31
	eT = c1
	il = ik
gI:
	tn = m.G1
	if tn == 2 {
		goto gJ
	}
	im = ik
gK:
	tu = m.G1
	if tu == 0 {
		goto gL
	}
	eU = il
gM:
	tw = m.G1
	in = 0
	if base.B2i32(tw == in)|base.B2i32(im == in) != 0 {
		goto gN
	}
	io = c3
gO:
	tz = m.G1
	if tz == 0 {
		goto gP
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tJ = m.G1
	if tJ == 1 {
		j = e
		k = c1
		l = g
		n = aP
		o = t
		p = u
		q = h
		r = i
		s = 25
		goto a
	}
	c5 = ip
	goto cH
gH:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 16
	ti = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = *(*int32)(unsafe.Add(a, uint32(c2)))
	tk = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	tm = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = tj
	eS = tk
	eT = tl
	il = tm
	goto gI
gQ:
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = 0
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 4
	tF = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = eU
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 16
	ip = 0
	goto S
gJ:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 4
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	im = tt
	goto gK
gL:
	tv = *(*int32)(unsafe.Add(a, _consts[7]))
	eU = tv
	goto gM
gN:
	m.StepsLeft = b - 1
	tx = Fn9412(m, eU, c3, eS, eT)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		goto gQ
	}
	io = tx
	goto gO
gP:
	ip = io
	goto S
cI:
	tL = *(*int32)(unsafe.Add(a, uint32(e)+256))
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	tM = *(*int32)(unsafe.Add(a, _consts[5]))
	c6 = tM
	bz = tL
	goto cJ
cK:
	iq = 1
	m.StepsLeft = b - 1
	tO = Fn10772(m, bz, c6, iq, x)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == iq {
		j = e
		k = c6
		l = g
		n = aP
		o = c5
		p = bz
		q = h
		r = i
		s = 26
		goto a
	}
	goto cL
cM:
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	tS = tR | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(tS)
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn1071(m, e, 321)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		j = e
		k = c6
		l = g
		n = aP
		o = c5
		p = bz
		q = h
		r = i
		s = 27
		goto a
	}
	goto cP
cQ:
	ir = bz
	goto cR
cS:
	m.G0 = x + 96
	m.StepsLeft = b
	return C
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, gn, gp, gq, gr, gs, P, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, d, ac, bl, bm, aQ, dC, dD, dE, am, dF, bn int32
	var an, bo, ao, gH, gI, gJ, gK, gL, gM, gN, k, gO, gP, dG, gQ, gR int32
	var gS, g, i, e, aR, gT, bp, gU, ct, dH, dI, dJ, gV, dK, dL, gW int32
	var gX, cu, dM, aS, bq, f, br, c, gY, gZ, dN, g0, g1, g2, g3, bs int32
	var g4, bt, g5, dO, bu, g6, cv, aw, dP, dQ, dR, dS, cw, dT, dU, dV int32
	var cx, dW, dX, g7, aT, dY, dZ, cy, g8, d0, d1, g9, bv, cz, h, ha int32
	var d2, O, d3, bw, ap, af, aa, hb, hc, bx, hd, he, d4, hf, by, hg int32
	var d5, aU, aV, hh, d6, hi, hj, hk, bz, hl, d7, cA, hm, d8, ax, bA int32
	var hn, bB, d9, ea, eb, ec, ay, aW, ed, ee, ho, ef, aX, az, hp, eg int32
	var hq, hr, hs, bC, ht, eh, cB, hu, ei, cC, bD, ej, ek, el, em, cD int32
	var cE, aA, aY, hv, en, bE, bF, hw, cF, bG, aZ, hx, hy, hz, bH, hA int32
	var eo, cG, bI, hB, ep, bJ, cH, hC, eq, er, es, cI, Q, bK, hD, et int32
	var aB, bL, hE, bM, eu, ev, ew, ex, aC, a0, ey, ez, hF, eA, a1, aD int32
	var hG, hH, hI, hJ, bN, hK, eB, cJ, hL, eC, cK, bO, eD, eE, eF, eG int32
	var cL, cM, aE, aq, hM, eH, a2, a3, hN, eI, hO, hP, hQ, bP, hR, eJ int32
	var cN, hS, eK, aF, bQ, hT, bR, eL, eM, eN, eO, aG, a4, eP, eQ, hU int32
	var eR, a5, aH, hV, hW, hX, hY, bS, hZ, eS, cO, h0, eT, cP, bT, eU int32
	var eV, eW, eX, cQ, cR, aI, aJ, h1, eY, a6, aK, h2, eZ, h3, h4, h5 int32
	var bU, h6, e0, bV, h7, cS, e1, cT, cU, cV, cW, cX, h8, cY, e2, e3 int32
	var e4, ag, ab, l, n, h9, e5, a7, ah, ia, e6, ib, ic, id, bW, ie int32
	var ig, cZ, ih, ii, bX, ij, e7, ik, il, im, e8, in, io, c0, bY, ip int32
	var iq, ir, c1, bZ, e9, fa, fb, a8, fc, aL, fd, is, fe, b0, aM, it int32
	var iu, b1, iv, iw, ix, b2, iy, ff, c2, iz, c3, fg, a9, aN, b3, ar int32
	var iA, fh, iB, iC, iD, iE, iF, fi, iG, iH, as, fj, iI, iJ, iK, iL int32
	var iM, iN, iO, fk, iP, iQ, b4, iR, fl, iS, fm, fn, c4, iT, fo, iU int32
	var iV, fp, fq, iW, iX, iY, iZ, i0, i1, i2, fr, i3, i4, i5, fs, i6 int32
	var U, i7, i8, ba, i9, ja, jb, jc, jd, c5, je, jf, jg, b5, c6, ft int32
	var jh, ji, jj, jk, jl, jm, jn, fu, jo, fv, c7, fw, fx, ai, b6, fy int32
	var fz, jp, jq, fA, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var c8, jD, jE, jF, jG, jH, fB, fC, bb, c9, ae, jI, fD, b7, at, jJ int32
	var jK, jL, au, jM, jN, fE, da, ad, db, jO, jP, fF, jQ, aj, av, jR int32
	var jS, jT, jU, jV, b8, jW, jX, jY, jZ, j0, b9, j1, j2, j3, j4, ca int32
	var bc, fG, fH, j5, j6, j7, j8, j9, ka, kb, fI, kc, kd, ke, kf, kg int32
	var kh, dc, ki, fJ, bd, cb, cc, fK, fL, kj, fM, fN, kk, kl, fO, km int32
	var dd, kn, fP, ko, be, kp, kq, kr, ks, kt, ku, cd, kv, kw, kx, ky int32
	var kz, ce, kA, fQ, kB, kC, kD, kE, kF, cf, kG, kH, kI, kJ, de, df int32
	var bf, fR, kK, kL, kM, kN, kO, kP, kQ, fS, kR, kS, dg, dh, kT, fT int32
	var kU, kV, fU, kW, kX, kY, kZ, k0, k1, k2, cg, k3, k4, k5, fV, k6 int32
	var ch, k7, k8, ci, di, ak, V, W, X, Y, k9, dj, la, lb, lc, cj int32
	var aO, ld, le, lf, R, lg, aP, lh, li, lj, lk, ll, ck, lm, dk, dl int32
	var bg, bh, cl, ln, lo, lp, fW, dm, bi, lq, dn, do, fX, fY, lr, bj int32
	var ls, fZ, dp, dq, f0, f1, dr, f2, f3, f4, ds, f5, lt, lu, f6, f7 int32
	var f8, f9, ga, gb, cm, lv, lw, dt, du, dv, gc, lx, ly, lz, gd, ge int32
	var lA, cn, lB, gf, co, gg, cp, dw, cq, dx, gh, dy, lC, gi, lD, lE int32
	var cr, dz, lF, lG, lH, gj, D, B, E, F, C, G, H, I, J, K int32
	var L, lI, lJ, lK, lL, lM, o, p, q, r, s, t, u, v, w, x int32
	var y, z, lN, lO, lP, lQ, lR, lS, S, lT, lU, lV int32
	var lW, cs, gk, gl, gm, dA, lX, j, bk, al, Z, dB, N, A int64
	_ = jr
	T = 0
	gn = m.G1
	if gn == 2 {
		goto A
	}
	d = l0
	ac = l1
	bl = l2
	bm = T
	aQ = T
	dC = T
	dD = T
	dE = T
	am = T
	dF = T
	bn = T
	an = T
	bo = T
	cs = 0
	ao = T
B:
	gH = m.G1
	if gH == 2 {
		goto C
	}
	k = T
D:
	gO = m.G1
	if gO == 0 {
		goto E
	}
	g = dC
	i = dD
	e = dE
	aR = dF
F:
	gT = m.G1
	if gT == 0 {
		goto G
	}
	aS = bm
	bq = aQ
	f = aR
	br = bn
	c = bo
	j = cs
H:
	gY = m.G1
	if gY == 0 {
		goto I
	}
J:
	gZ = m.G1
	dN = 0
	if base.B2i32(gZ == dN)|base.B2i32(k == dN) != 0 {
		goto K
	}
L:
	g1 = m.G1
	if g1 == 0 {
		goto M
	}
N:
	g2 = m.G1
	if g2 == 0 {
		goto O
	}
	bv = aS
	cz = bq
	h = br
P:
	ha = m.G1
	if bv != 0 {
		goto Q
	}
	d2 = 1
R:
	if d2 != 0 {
		goto S
	}
	e3 = ac
	e4 = bv
	ag = cz
	ab = am
	l = an
	n = ao
T:
	h9 = m.G1
	if h9 == 0 {
		goto U
	}
	a7 = e3
	ah = e4
V:
	ia = m.G1
	if a7 != 0 {
		goto W
	}
	e6 = 1
X:
	if e6 == 0 {
		cZ = a7
		goto h
	}
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(k == 9) != 0 {
		goto Y
	}
	bW = a7
Z:
	ie = m.G1
	if ie == 0 {
		goto aa
	}
	cZ = bW
h:
	ih = m.G1
	if ih == 0 {
		goto ab
	}
	bX = cZ
ac:
	ij = m.G1
	if ij == 0 {
		goto ad
	}
	bY = bX
ae:
	ip = m.G1
	if ip == 0 {
		goto af
	}
	fa = bY
	fb = ah
	a8 = h
ag:
	fc = fa
	aL = fb
	fd = ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto ai
	}
	b0 = fc
	aM = fd
aj:
	it = m.G1
	if it == 0 {
		goto ak
	}
	b1 = b0
al:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(k == 10) != 0 {
		goto am
	}
	b2 = b1
an:
	iy = m.G1
	if b2 != 0 {
		goto ao
	}
	ff = 1
ap:
	if ff == 0 {
		co = d
		gg = b2
		cp = aL
		dw = aM
		cq = e
		dx = ab
		gh = f
		dy = a8
		dB = j
		goto aq
	}
	c2 = b2
ar:
	iz = m.G1
	if iz == 0 {
		goto as
	}
	fg = aL
at:
	a9 = c2
	aN = fg
	b3 = aM
	ar = a8
i:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(k == 11) != 0 {
		goto au
	}
	U = b3
av:
	i7 = m.G1
	if i7|U == 0 {
		goto aw
	}
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(k == 12) != 0 {
		goto ax
	}
ay:
	jH = m.G1
	if jH == 0 {
		goto az
	}
	bb = a9
	c9 = aN
	ae = ab
aA:
	jI = m.G1
	if jI == 0 {
		goto aB
	}
	b7 = c9
	at = ar
	bk = j
aC:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(k == 13) != 0 {
		goto aD
	}
	au = bb
aE:
	jM = m.G1
	if jM == 0 {
		goto aF
	}
	fE = b7
aG:
	da = au
	ad = fE
	db = at
	al = bk
j:
	jO = m.G1
	if jO == 0 {
		goto aH
	}
	aj = da
	av = db
aI:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(k == 14) != 0 {
		goto aJ
	}
aK:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(k == 15) != 0 {
		goto aL
	}
aM:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(k == 16) != 0 {
		goto aN
	}
aO:
	kz = m.G1
	if kz == 0 {
		goto aP
	}
	ce = d
aQ:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(k == 17) != 0 {
		goto aR
	}
	ch = ce
aS:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(k == 18) != 0 {
		goto aT
	}
aU:
	ci = ch
	di = aj
	ak = ad
	V = U
	W = e
	X = ae
	Y = av
	Z = al
k:
	k9 = m.G1
	if k9 == 0 {
		goto aV
	}
	cj = ci
	aO = di
aW:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(k == 19) != 0 {
		goto aX
	}
	R = f
aY:
	lg = m.G1
	if lg != 0 {
		goto aZ
	}
	aP = base.B2i32(R == 0)
a0:
	lh = m.G1
	if lh == 0 {
		goto a1
	}
	bg = aP
	bh = aO
	cl = ak
a2:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(k == 20) != 0 {
		goto a3
	}
a4:
	lp = m.G1
	if lp == 0 {
		goto a5
	}
	do = bg
	fX = bh
	fY = cl
a6:
	lr = m.G1
	if lr == 0 {
		goto a7
	}
	co = do
	gg = fX
	cp = fY
	dw = V
	cq = W
	dx = X
	gh = R
	dy = Y
	dB = Z
aq:
	lC = m.G1
	if lC == 0 {
		goto a8
	}
	cr = gg
	dz = gh
a9:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(k == 21) != 0 {
		goto ba
	}
bb:
	lH = m.G1
	if lH != 0 {
		goto bc
	}
	gj = 0
bd:
	D = co
	B = gj
	E = cp
	F = dw
	C = cq
	G = dx
	H = dz
	I = dy
	J = l
	K = c
	N = dB
	L = n
b:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(k == 22) != 0 {
		goto be
	}
bf:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(k == 23) != 0 {
		goto bg
	}
bh:
	lM = m.G1
	if lM == 0 {
		goto bi
	}
bj:
	m.StepsLeft = b
	return
A:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + -64
	gs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(P)))
	gu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(P)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(P)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(P)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(P)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(P)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(P)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(P)+48))
	lW = *(*int64)(unsafe.Add(a, uint32(P)+52))
	gF = *(*int32)(unsafe.Add(a, uint32(P)+60))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = gt
	ac = gG
	bl = gu
	bm = gv
	aQ = gw
	dC = gx
	dD = gy
	dE = gz
	am = gB
	dF = gA
	bn = gC
	an = gD
	bo = gE
	cs = lW
	ao = gF
	goto B
a:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = z
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(S)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = y
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - -64
	m.StepsLeft = b
	return
C:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	k = gN
	goto D
E:
	gP = m.G0
	dG = gP - 192
	m.G0 = dG
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+276))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g = dG
	i = gQ
	e = gR
	aR = gS
	goto F
G:
	if aR != 0 {
		D = d
		B = ac
		E = bm
		F = aQ
		C = e
		G = am
		H = aR
		I = bn
		J = an
		K = bo
		N = cs
		L = ao
		goto b
	}
	if e == 0 {
		D = d
		B = ac
		E = bm
		F = aQ
		C = e
		G = am
		H = aR
		I = bn
		J = an
		K = bo
		N = cs
		L = ao
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bp == 0 {
		goto bk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ct = gU + 12
	dH = -1
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = dH + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	gV = base.B2i32(dJ != bp)
	if dJ != bp {
		ct = ct + 16
		dH = dI
		goto bl
	}
	dK = gV
	dL = dI
bm:
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	gX = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gX
	gk = 0
	if ac != 0 {
		goto bn
	}
	dA = gk
bo:
	lX = int64(*(*int32)(unsafe.Add(a, uint32(i)+184)))
	aS = base.B2i32(dA <= lX)
	bq = dK
	f = dL
	br = bp
	c = gW
	j = dA
	goto H
bk:
	dK = aQ
	dL = -32768
	goto bm
bn:
	cu = ac
	gl = gk
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = e
	gm = gl + 1
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+36))
	if dM != 0 {
		cu = dM
		gl = gm
		goto bp
	}
	dA = gm
	goto bo
I:
	if aS != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	goto J
K:
	m.StepsLeft = b - 1
	Fn2254(m, d, 16805749, g)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		o = d
		p = ac
		q = aS
		r = bq
		s = e
		t = am
		u = f
		v = br
		w = an
		x = c
		A = j
		y = ao
		z = 0
		goto a
	}
	goto L
M:
	D = d
	B = 0
	E = aS
	F = bq
	C = e
	G = am
	H = f
	I = br
	J = an
	K = c
	N = j
	L = ao
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c
	if c != 0 {
		goto bq
	}
	dZ = 0
br:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dZ
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = 16829332
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+96)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = cy
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 1410
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 1416
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 1417
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = d
	*(*uint8)(unsafe.Add(a, uint32(g)+108)) = uint8(base.B2i32(f == 1))
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d0 = g8 + f<<4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = d1
	g9 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = g9
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = g - -64
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = g + 72
	bv = base.B2i32(ac == cy)
	cz = d1
	h = g + 76
	goto P
bq:
	if c&3 == 0 {
		aw = c
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g3 == 0 {
		goto bs
	}
	bs = c + 1
	if bs&3 == 0 {
		aw = bs
		goto c
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if g4 == 0 {
		aT = bs
		goto d
	}
	bt = c + 2
	if bt&3 == 0 {
		aw = bt
		goto c
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if g5 == 0 {
		aT = bt
		goto d
	}
	dO = 3
	bu = c + dO
	if bu&dO == 0 {
		aw = bu
		goto c
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if g6 == 0 {
		aT = bu
		goto d
	}
	cv = c + 4
	if cv&3 != 0 {
		aT = cv
		goto d
	}
	aw = cv
c:
	dP = aw - 5
	dQ = aw - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 4
	dS = dP + dR
	cw = dQ + dR
	dT = *(*int32)(unsafe.Add(a, uint32(cw)))
	dU = -2139062144
	if (16843008-dT|dT)&dU == dU {
		dP = dS
		dQ = cw
		goto bt
	}
	dV = dS
	cx = cw
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 1
	dX = dV + dW
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if g7 != 0 {
		dV = dX
		cx = cx + dW
		goto bu
	}
	aT = dX
d:
	dY = aT - c
bv:
	dZ = dY & 1073741823
	goto br
bs:
	dY = 0
	goto bv
Q:
	d2 = ha
	goto R
S:
	O = ac
	d3 = bv
	bw = cz
	ap = am
	af = an
	aa = ao
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = m.G1
	if hb == 0 {
		goto bx
	}
	bx = d3
by:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(k == 1) != 0 {
		goto bz
	}
	by = bx
bA:
	hg = m.G1
	if hg == 0 {
		goto bB
	}
	aU = by
	aV = bw
bC:
	hh = m.G1
	if aV != 0 {
		goto bD
	}
	d6 = 1
bE:
	if d6 == 0 {
		cA = aU
		goto l
	}
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(k == 2) != 0 {
		goto bF
	}
	bz = aU
bG:
	hl = m.G1
	if hl == 0 {
		goto bH
	}
	cA = bz
l:
	hm = m.G1
	if hm == 0 {
		goto bI
	}
	ax = cA
	bA = aV
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	ea = ax
	eb = bA
	ec = ap
bL:
	ay = ea
	aW = eb
	ed = ec
	ee = af
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = m.G1
	if ho == 0 {
		goto bN
	}
	aX = ed
	az = ee
bO:
	hp = m.G1
	if az != 0 {
		goto bP
	}
	eg = 1
bQ:
	if eg == 0 {
		cB = aX
		goto m
	}
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(k == 3) != 0 {
		goto bR
	}
	bC = aX
bS:
	ht = m.G1
	if ht == 0 {
		goto bT
	}
	cB = bC
m:
	hu = m.G1
	if hu == 0 {
		goto bU
	}
	ek = ay
	el = aW
	em = cB
bV:
	cD = ek
	cE = el
	aA = em
	aY = az
n:
	hv = m.G1
	if hv == 0 {
		goto bW
	}
	bE = cD
	bF = cE
bX:
	hw = m.G1
	if hw == 0 {
		goto bY
	}
	bG = bE
	aZ = bF
bZ:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(k == 4) != 0 {
		goto b0
	}
	bH = bG
b1:
	hA = m.G1
	if hA == 0 {
		goto b2
	}
	cG = bH
	bI = aZ
o:
	hB = m.G1
	if hB == 0 {
		goto b3
	}
	bJ = cG
	cH = aY
b4:
	hC = m.G1
	if bJ != 0 {
		goto b5
	}
	eq = 1
b6:
	if eq != 0 {
		goto b7
	}
	cT = bJ
	cU = bI
	cV = aA
	cW = cH
	cX = aa
b8:
	h8 = m.G1
	if h8 == 0 {
		goto b9
	}
	e2 = O
ca:
	e3 = e2
	e4 = cT
	ag = cU
	ab = cV
	l = cW
	n = cX
	goto T
bx:
	hc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = hc
	goto by
bz:
	m.StepsLeft = b - 1
	he = Fn2820(m, h, bx)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hf = m.G1
	if hf == d4 {
		o = d
		p = O
		q = bx
		r = bw
		s = e
		t = ap
		u = f
		v = h
		w = af
		x = c
		A = j
		y = aa
		z = d4
		goto a
	}
	by = he
	goto bA
bB:
	if by == 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(O)+16))
		aU = d5
		aV = base.B2i32(d5 == 0)
		goto bC
	}
	D = d
	B = 0
	E = by
	F = bw
	C = e
	G = ap
	H = f
	I = h
	J = af
	K = c
	N = j
	L = aa
	goto b
bD:
	d6 = hh
	goto bE
bF:
	m.StepsLeft = b - 1
	hj = Fn2409(m, h, aU)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		o = d
		p = O
		q = aU
		r = aV
		s = e
		t = ap
		u = f
		v = h
		w = af
		x = c
		A = j
		y = aa
		z = 2
		goto a
	}
	bz = hj
	goto bG
bH:
	d7 = base.B2i32(bz == 0)
	if bz == 0 {
		cA = d7
		goto l
	}
	D = d
	B = 0
	E = d7
	F = aV
	C = e
	G = ap
	H = f
	I = h
	J = af
	K = c
	N = j
	L = aa
	goto b
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ax = d8
	bA = base.B2i32(d8 == 0)
	goto bJ
bK:
	if bA != 0 {
		cD = ax
		cE = bA
		aA = ap
		aY = af
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	d9 = base.B2i32(bB <= 0)
	if bB <= 0 {
		cD = ax
		cE = bB
		aA = d9
		aY = af
		goto n
	}
	ea = ax + 8
	eb = bB + 1
	ec = d9
	goto bL
bN:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	aX = ef
	az = base.B2i32(ef == 0)
	goto bO
bP:
	eg = hp
	goto bQ
bR:
	m.StepsLeft = b - 1
	hr = Fn2409(m, h, aX)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = O
		q = ay
		r = aW
		s = e
		t = aX
		u = f
		v = h
		w = az
		x = c
		A = j
		y = aa
		z = 3
		goto a
	}
	bC = hr
	goto bS
bT:
	eh = base.B2i32(bC == 0)
	if bC == 0 {
		cB = eh
		goto m
	}
	D = d
	B = 0
	E = ay
	F = aW
	C = e
	G = eh
	H = f
	I = h
	J = az
	K = c
	N = j
	L = aa
	goto b
bU:
	ei = ay + 16
	cC = 1
	bD = aW - cC
	ej = base.B2i32(cC < bD)
	if cC < bD {
		ay = ei
		aW = bD
		ed = ej
		ee = az
		goto bM
	}
	ek = ei
	el = bD
	em = ej
	goto bV
bW:
	en = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bE = en
	bF = base.B2i32(en == 0)
	goto bX
bY:
	if bF != 0 {
		cG = bE
		bI = bF
		goto o
	}
	cF = g + 124
	base.MemoryFill(m, cF, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = bE
	bG = cF
	aZ = cF
	goto bZ
b0:
	m.StepsLeft = b - 1
	hy = Fn2820(m, h, bG)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		o = d
		p = O
		q = bG
		r = aZ
		s = e
		t = aA
		u = f
		v = h
		w = aY
		x = c
		A = j
		y = aa
		z = 4
		goto a
	}
	bH = hy
	goto b1
b2:
	eo = base.B2i32(bH == 0)
	if bH == 0 {
		cG = eo
		bI = aZ
		goto o
	}
	D = d
	B = 0
	E = eo
	F = aZ
	C = e
	G = aA
	H = f
	I = h
	J = aY
	K = c
	N = j
	L = aa
	goto b
b3:
	ep = *(*int32)(unsafe.Add(a, uint32(O)+28))
	bJ = base.B2i32(ep == 0)
	cH = ep
	goto b4
b5:
	eq = hC
	goto b6
b7:
	er = bJ
	es = bI
	cI = aA
	Q = cH
	bK = aa
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = m.G1
	if hD == 0 {
		goto cc
	}
	aB = er
	bL = es
cd:
	hE = m.G1
	if hE == 0 {
		goto ce
	}
	ev = aB
	ew = bL
	ex = cI
cf:
	aC = ev
	a0 = ew
	ey = ex
	ez = bK
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = m.G1
	if hF == 0 {
		goto ch
	}
	a1 = ey
	aD = ez
ci:
	hG = m.G1
	if aD&base.B2i32(hG == 0) != 0 {
		cJ = a1
		goto p
	}
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(k == 5) != 0 {
		goto cj
	}
	bN = a1
ck:
	hK = m.G1
	if hK == 0 {
		goto cl
	}
	cJ = bN
p:
	hL = m.G1
	if hL == 0 {
		goto cm
	}
	eE = aC
	eF = a0
	eG = cJ
cn:
	cL = eE
	cM = eF
	aE = eG
	aq = aD
q:
	hM = m.G1
	if hM == 0 {
		goto co
	}
	a2 = cL
	a3 = cM
cp:
	hN = m.G1
	if a3 != 0 {
		goto cq
	}
	eI = 1
cr:
	if eI == 0 {
		cN = a2
		goto r
	}
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(k == 6) != 0 {
		goto cs
	}
	bP = a2
ct:
	hR = m.G1
	if hR == 0 {
		goto cu
	}
	cN = bP
r:
	hS = m.G1
	if hS == 0 {
		goto cv
	}
	aF = cN
	bQ = a3
cw:
	hT = m.G1
	if hT == 0 {
		goto cx
	}
	eM = aF
	eN = bQ
	eO = aE
cy:
	aG = eM
	a4 = eN
	eP = eO
	eQ = aq
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = m.G1
	if hU == 0 {
		goto cA
	}
	a5 = eP
	aH = eQ
cB:
	hV = m.G1
	if aH&base.B2i32(hV == 0) != 0 {
		cO = a5
		goto s
	}
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(k == 7) != 0 {
		goto cC
	}
	bS = a5
cD:
	hZ = m.G1
	if hZ == 0 {
		goto cE
	}
	cO = bS
s:
	h0 = m.G1
	if h0 == 0 {
		goto cF
	}
	eV = aG
	eW = a4
	eX = cO
cG:
	cQ = eV
	cR = eW
	aI = eX
	aJ = aH
t:
	h1 = m.G1
	if h1 == 0 {
		goto cH
	}
	a6 = cQ
	aK = cR
cI:
	h2 = m.G1
	if aK != 0 {
		goto cJ
	}
	eZ = 1
cK:
	if eZ == 0 {
		bV = a6
		goto u
	}
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(k == 8) != 0 {
		goto cL
	}
	bU = a6
cM:
	h6 = m.G1
	if h6 == 0 {
		goto cN
	}
	bV = bU
u:
	h7 = m.G1
	if h7 == 0 {
		goto cO
	}
	e1 = Q
cP:
	cT = bV
	cU = aK
	cV = aI
	cW = e1
	cX = aJ
	goto b8
cc:
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = et
	bL = base.B2i32(et == 0)
	goto cd
ce:
	if bL != 0 {
		cL = aB
		cM = bL
		aE = cI
		aq = bK
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	eu = base.B2i32(bM <= 0)
	if bM <= 0 {
		cL = aB
		cM = bM
		aE = eu
		aq = bK
		goto q
	}
	ev = aB + 8
	ew = bM + 1
	ex = eu
	goto cf
ch:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	a1 = eA
	aD = base.B2i32(eA == 0)
	goto ci
cj:
	m.StepsLeft = b - 1
	hI = Fn2409(m, h, a1)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		o = d
		p = O
		q = aC
		r = a0
		s = e
		t = a1
		u = f
		v = h
		w = Q
		x = c
		A = j
		y = aD
		z = 5
		goto a
	}
	bN = hI
	goto ck
cl:
	eB = base.B2i32(bN == 0)
	if bN == 0 {
		cJ = eB
		goto p
	}
	D = d
	B = 0
	E = aC
	F = a0
	C = e
	G = eB
	H = f
	I = h
	J = Q
	K = c
	N = j
	L = aD
	goto b
cm:
	eC = aC + 16
	cK = 1
	bO = a0 - cK
	eD = base.B2i32(cK < bO)
	if cK < bO {
		aC = eC
		a0 = bO
		ey = eD
		ez = aD
		goto cg
	}
	eE = eC
	eF = bO
	eG = eD
	goto cn
co:
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = eH
	a3 = base.B2i32(eH == 0)
	goto cp
cq:
	eI = hN
	goto cr
cs:
	m.StepsLeft = b - 1
	hP = Fn2409(m, h, a2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		o = d
		p = O
		q = a2
		r = a3
		s = e
		t = aE
		u = f
		v = h
		w = Q
		x = c
		A = j
		y = aq
		z = 6
		goto a
	}
	bP = hP
	goto ct
cu:
	eJ = base.B2i32(bP == 0)
	if bP == 0 {
		cN = eJ
		goto r
	}
	D = d
	B = 0
	E = eJ
	F = a3
	C = e
	G = aE
	H = f
	I = h
	J = Q
	K = c
	N = j
	L = aq
	goto b
cv:
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aF = eK
	bQ = base.B2i32(eK == 0)
	goto cw
cx:
	if bQ != 0 {
		cQ = aF
		cR = bQ
		aI = aE
		aJ = aq
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	eL = base.B2i32(bR <= 0)
	if bR <= 0 {
		cQ = aF
		cR = bR
		aI = eL
		aJ = aq
		goto t
	}
	eM = aF + 8
	eN = bR + 1
	eO = eL
	goto cy
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)))
	a5 = eR
	aH = base.B2i32(eR == 0)
	goto cB
cC:
	m.StepsLeft = b - 1
	hX = Fn2409(m, h, a5)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		o = d
		p = O
		q = aG
		r = a4
		s = e
		t = a5
		u = f
		v = h
		w = Q
		x = c
		A = j
		y = aH
		z = 7
		goto a
	}
	bS = hX
	goto cD
cE:
	eS = base.B2i32(bS == 0)
	if bS == 0 {
		cO = eS
		goto s
	}
	D = d
	B = 0
	E = aG
	F = a4
	C = e
	G = eS
	H = f
	I = h
	J = Q
	K = c
	N = j
	L = aH
	goto b
cF:
	eT = aG + 16
	cP = 1
	bT = a4 - cP
	eU = base.B2i32(cP < bT)
	if cP < bT {
		aG = eT
		a4 = bT
		eP = eU
		eQ = aH
		goto cz
	}
	eV = eT
	eW = bT
	eX = eU
	goto cG
cH:
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	a6 = eY
	aK = base.B2i32(eY == 0)
	goto cI
cJ:
	eZ = h2
	goto cK
cL:
	m.StepsLeft = b - 1
	h4 = Fn2409(m, h, a6)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		o = d
		p = O
		q = a6
		r = aK
		s = e
		t = aI
		u = f
		v = h
		w = Q
		x = c
		A = j
		y = aJ
		z = 8
		goto a
	}
	bU = h4
	goto cM
cN:
	e0 = base.B2i32(bU == 0)
	if bU == 0 {
		bV = e0
		goto u
	}
	D = d
	B = 0
	E = e0
	F = aK
	C = e
	G = aI
	H = f
	I = h
	J = Q
	K = c
	N = j
	L = aJ
	goto b
cO:
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cS != 0 {
		er = bV
		es = aK
		cI = aI
		Q = cS
		bK = aJ
		goto cb
	}
	e1 = cS
	goto cP
b9:
	cY = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if cY != 0 {
		O = cY
		d3 = cT
		bw = cU
		ap = cV
		af = cW
		aa = cX
		goto bw
	}
	e2 = cY
	goto ca
U:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = base.B2i32(e5 == 0)
	ah = e5
	goto V
W:
	e6 = ia
	goto X
Y:
	m.StepsLeft = b - 1
	ic = Fn2409(m, h, ah)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		o = d
		p = a7
		q = ah
		r = ag
		s = e
		t = ab
		u = f
		v = h
		w = l
		x = c
		A = j
		y = n
		z = 9
		goto a
	}
	bW = ic
	goto Z
aa:
	ig = base.B2i32(bW == 0)
	if bW == 0 {
		cZ = ig
		goto h
	}
	D = d
	B = 0
	E = ah
	F = ag
	C = e
	G = ab
	H = f
	I = h
	J = l
	K = c
	N = j
	L = n
	goto b
ab:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	bX = base.B2i32(uint32(ii) < 2)
	goto ac
ad:
	if bX == 0 {
		goto cQ
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+201)))
	if e7 != 0 {
		ci = d
		di = e7
		ak = ah
		V = ag
		W = e
		X = ab
		Y = h
		Z = j
		goto k
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(i)+35)))
	if ik&16 == 0 {
		goto e
	}
	il = *(*int32)(unsafe.Add(a, uint32(i)+428))
	if il != 0 {
		goto e
	}
	im = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if im != 0 {
		goto e
	}
	e8 = 1
	in = *(*int32)(unsafe.Add(a, uint32(i)+408))
	if in <= 0 {
		c0 = e8
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)+432))
	if io != 0 {
		c0 = e8
		goto v
	}
e:
	c0 = 0
v:
	bY = base.B2i32(c0 == 0)
	goto ae
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = e
	ci = d
	di = bX
	ak = ah
	V = ag
	W = 0
	X = ab
	Y = h
	Z = j
	goto k
af:
	if bY != 0 {
		a9 = bY
		aN = ah
		b3 = ag
		ar = h
		goto i
	}
	if f != 1 {
		goto cR
	}
	c1 = 0
cS:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e9 = base.B2i32(bZ == 0)
	if bZ == 0 {
		a9 = e9
		aN = bZ
		b3 = ag
		ar = c1
		goto i
	}
	fa = e9
	fb = bZ
	a8 = c1
	goto ag
cR:
	iq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+f<<4)))
	c1 = ir
	goto cS
ai:
	fe = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	b0 = base.B2i32(fe == 0)
	aM = fe
	goto aj
ak:
	if b0 != 0 {
		c2 = b0
		goto ar
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	b1 = iu
	goto al
am:
	m.StepsLeft = b - 1
	iw = Fn3000(m, i, b1, a8)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		o = d
		p = b1
		q = aL
		r = aM
		s = e
		t = ab
		u = f
		v = a8
		w = l
		x = c
		A = j
		y = n
		z = 10
		goto a
	}
	b2 = iw
	goto an
ao:
	ff = iy
	goto ap
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+36))
	if c3 != 0 {
		fc = c2
		aL = c3
		fd = aM
		goto ah
	}
	fg = c3
	goto at
au:
	fh = 0
	iB = m.G1
	if iB == 2 {
		goto cT
	}
	as = d
	fj = fh
cU:
	iI = m.G1
	if iI == 2 {
		goto cV
	}
	fk = fh
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	b4 = fj
cY:
	iR = m.G1
	if iR == 0 {
		goto cZ
	}
	c4 = b4
c0:
	iT = m.G1
	fo = 0
	if base.B2i32(iT == fo)|base.B2i32(fk == fo) != 0 {
		goto c1
	}
	fp = c4
c2:
	fq = fp
c3:
	iW = m.G1
	if iW == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i6 = m.G1
	if i6 == 1 {
		o = d
		p = a9
		q = aN
		r = b3
		s = e
		t = ab
		u = f
		v = ar
		w = l
		x = c
		A = j
		y = n
		z = 11
		goto a
	}
	U = fs
	goto av
cT:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(fi)))
	iH = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	as = iG
	fj = iH
	goto cU
c5:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = as
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = c4
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 8
	fs = 0
	goto w
cV:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	fk = iO
	goto cW
cX:
	iQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	b4 = iQ
	goto cY
cZ:
	if b4 != 0 {
		fq = b4
		goto c3
	}
	fl = *(*int32)(unsafe.Add(a, uint32(as)+112))
	if fl == 0 {
		goto c6
	}
	fn = fl
c7:
	c4 = fn
	goto c0
c6:
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(as)+27)))
	fm = iS | 128
	*(*uint16)(unsafe.Add(a, uint32(as)+27)) = uint16(fm)
	fn = fm
	goto c7
c1:
	m.StepsLeft = b - 1
	iU = Fn2410(m, as)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto c5
	}
	fp = iU
	goto c2
c4:
	fs = fq
	goto w
aw:
	D = d
	B = 0
	E = aN
	F = U
	C = e
	G = ab
	H = f
	I = ar
	J = l
	K = c
	N = j
	L = n
	goto b
ax:
	ba = 0
	i9 = m.G1
	if i9 == 2 {
		goto c8
	}
	b5 = d
	c6 = ba
	ft = ba
c9:
	jh = m.G1
	if jh == 2 {
		goto da
	}
	fu = ba
db:
	jo = m.G1
	if jo == 0 {
		goto dc
	}
	ai = b5
	b6 = ft
	fy = ba
	fz = ba
dd:
	jp = m.G1
	if jp == 0 {
		goto de
	}
df:
	jq = m.G1
	fA = 0
	if base.B2i32(jq == fA)|base.B2i32(fu == fA) != 0 {
		goto dg
	}
f:
	jt = m.G1
	if jt == 0 {
		goto dh
	}
x:
	jG = m.G1
	if jG == 1 {
		o = d
		p = a9
		q = aN
		r = U
		s = e
		t = ab
		u = f
		v = ar
		w = l
		x = c
		A = j
		y = n
		z = 12
		goto a
	}
	goto ay
c8:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 12
	jd = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(c5)))
	jf = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	b5 = je
	c6 = jf
	ft = jg
	goto c9
di:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = 0
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ai
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = b6
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 12
	goto x
da:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	fu = jn
	goto db
dc:
	fv = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if fv != 0 {
		goto dj
	}
	c7 = b5
dk:
	fw = *(*int32)(unsafe.Add(a, uint32(c7)+92))
	fx = int32(1) << (uint(f) % 32)
	ai = c7
	b6 = fx
	fy = fw
	fz = fw & fx
	goto dd
dj:
	c7 = fv
	goto dk
de:
	if fz != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+92)) = b6 | fy
	if f != 1 {
		goto f
	}
	goto df
dg:
	m.StepsLeft = b - 1
	jr = Fn2274(m, ai)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto di
	}
	goto f
dh:
	ju = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = b6 | ju
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+20)))
	jw = jv | c6
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(jw)
	goto x
az:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, uint32(bl)))
	bb = base.B2i32(fC == fB)
	c9 = fB
	ae = fC
	goto aA
aB:
	if bb != 0 {
		da = bb
		ad = c9
		db = ar
		al = j
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	b7 = 0
	at = fD
	bk = base.I64_extend_i32_u(fD) + 1
	goto aC
aD:
	m.StepsLeft = b - 1
	jK = Fn2210(m, i, bk)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		o = d
		p = bb
		q = b7
		r = U
		s = e
		t = ae
		u = f
		v = at
		w = l
		x = c
		A = bk
		y = n
		z = 13
		goto a
	}
	au = jK
	goto aE
aF:
	if au == 0 {
		da = au
		ad = b7
		db = at
		al = bk
		goto j
	}
	if at != 0 {
		goto dl
	}
dm:
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(au+at))) = uint8(jN)
	fE = au
	goto aG
dl:
	base.MemoryCopy(m, au, ae, at)
	goto dm
aH:
	jP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(jP+f<<4)))
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = jQ
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = fF
	aj = g + 32
	av = fF
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3010(m, d, 16976824, aj)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		o = d
		p = aj
		q = ad
		r = U
		s = e
		t = ae
		u = f
		v = av
		w = l
		x = c
		A = al
		y = n
		z = 14
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2212(m, i, ad)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		o = d
		p = aj
		q = ad
		r = U
		s = e
		t = ae
		u = f
		v = av
		w = l
		x = c
		A = al
		y = n
		z = 15
		goto a
	}
	goto aM
aN:
	b8 = 0
	jW = m.G1
	if jW == 2 {
		goto dn
	}
	ca = d
	bc = f
	fG = b8
	fH = b8
do:
	j5 = m.G1
	if j5 == 2 {
		goto dp
	}
	fI = b8
dq:
	kc = m.G1
	kd = m.G1
	if kd != 0 {
		goto dr
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ca)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+bc<<4)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	dc = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	fJ = *(*int32)(unsafe.Add(a, uint32(dc)+108))
	bd = dc
	cb = fJ
	cc = kh + 1
	fK = base.B2i32(fJ < ki)
ds:
	if fK != 0 {
		goto dt
	}
	fL = 1
du:
	if fL != 0 {
		goto dv
	}
	dd = bd
dw:
	kn = m.G1
	if kn == 0 {
		goto dx
	}
g:
	ky = m.G1
	if ky == 1 {
		o = d
		p = aj
		q = ad
		r = U
		s = e
		t = ae
		u = f
		v = av
		w = l
		x = c
		A = al
		y = n
		z = 16
		goto a
	}
	goto aO
dn:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 16
	j0 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	j2 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = j1
	bc = j2
	fG = j4
	fH = j3
	goto do
dy:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = bd
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = cb
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 16
	goto g
dp:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	fI = kb
	goto dq
dr:
	bd = ca
	cb = fG
	cc = fH
	fK = b8
	goto ds
dt:
	fL = kc
	goto du
dv:
	kj = m.G1
	fM = 0
	if base.B2i32(kj == fM)|base.B2i32(fI == fM) != 0 {
		goto dz
	}
	fO = bd
dA:
	km = m.G1
	if km == 0 {
		goto g
	}
	dd = fO
	goto dw
dz:
	fN = 1
	m.StepsLeft = b - 1
	kk = Fn2425(m, bd, 101, bc, fN, cc)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == fN {
		goto dy
	}
	fO = kk
	goto dA
dx:
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(dd)+108)) = cb + fP
	ko = *(*int32)(unsafe.Add(a, uint32(dd)+104))
	be = ko + cb*20
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be))) = 101
	goto g
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	ce = g + 16
	goto aQ
aR:
	fQ = 0
	kB = m.G1
	if kB == 2 {
		goto dB
	}
	de = i
	df = 16979542
	bf = ce
	fR = fQ
dC:
	kK = m.G1
	if kK == 2 {
		goto dD
	}
	fS = fQ
dE:
	kR = m.G1
	if kR == 0 {
		goto dF
	}
	dh = fR
dG:
	kT = m.G1
	fT = 0
	if base.B2i32(kT == fT)|base.B2i32(fS == fT) != 0 {
		goto dH
	}
	fU = bf
dI:
	kW = m.G1
	if kW == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k6 = m.G1
	if k6 == 1 {
		o = ce
		p = aj
		q = ad
		r = U
		s = e
		t = ae
		u = f
		v = av
		w = l
		x = c
		A = al
		y = n
		z = 17
		goto a
	}
	ch = fV
	goto aS
dB:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 16
	kF = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(cf)))
	kH = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	de = kG
	df = kH
	bf = kI
	fR = kJ
	goto dC
dK:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = de
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = dh
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 16
	fV = 0
	goto y
dD:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	fS = kQ
	goto dE
dF:
	kS = m.G0
	dg = kS - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = bf
	dh = dg
	goto dG
dH:
	m.StepsLeft = b - 1
	kU = Fn2272(m, de, df, bf)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto dK
	}
	fU = kU
	goto dI
dJ:
	m.G0 = dh + 16
	fV = fU
	goto y
aT:
	m.StepsLeft = b - 1
	Fn3012(m, U, f, ch, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		o = ch
		p = aj
		q = ad
		r = U
		s = e
		t = ae
		u = f
		v = av
		w = l
		x = c
		A = al
		y = n
		z = 18
		goto a
	}
	goto aU
aV:
	dj = 0
	la = int32(*(*uint8)(unsafe.Add(a, uint32(i)+201)))
	if la == dj {
		D = ci
		B = dj
		E = ak
		F = V
		C = W
		G = X
		H = f
		I = Y
		J = l
		K = c
		N = Z
		L = n
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(lb+f<<4)+12))
	cj = lc + 40
	aO = dj
	goto aW
aX:
	m.StepsLeft = b - 1
	le = Fn2487(m, cj, c, W)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		o = cj
		p = aO
		q = ak
		r = V
		s = W
		t = X
		u = f
		v = Y
		w = l
		x = c
		A = Z
		y = n
		z = 19
		goto a
	}
	R = le
	goto aY
aZ:
	aP = cj
	goto a0
a1:
	if aP != 0 {
		do = aP
		fX = aO
		fY = ak
		goto a6
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(i)+83)))
	if li != 0 {
		goto dL
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if lj != 0 {
		goto dM
	}
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(lk)
	ll = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < ll {
		goto dN
	}
dO:
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(ck)
	lm = *(*int32)(unsafe.Add(a, uint32(i)+328))
	dk = lm + 1
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if dl == ck {
		goto dP
	}
	bg = dk
	bh = ck
	cl = dl
	goto a2
dL:
	D = aP
	B = aO
	E = ak
	F = V
	C = R
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
dM:
	D = aP
	B = aO
	E = ak
	F = V
	C = R
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto dO
dP:
	D = dk
	B = ck
	E = dl
	F = V
	C = R
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
a3:
	m.StepsLeft = b - 1
	Fn2254(m, cl, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		o = bg
		p = bh
		q = cl
		r = V
		s = W
		t = X
		u = R
		v = Y
		w = l
		x = c
		A = Z
		y = n
		z = 20
		goto a
	}
	goto a4
a5:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = 7
	dm = *(*int32)(unsafe.Add(a, uint32(fW)+164))
	if dm == 0 {
		goto dQ
	}
	bi = dm
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 7
	lq = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	*(*int32)(unsafe.Add(a, uint32(bi)+40)) = lq + 1
	dn = *(*int32)(unsafe.Add(a, uint32(bi)+164))
	if dn != 0 {
		bi = dn
		goto dR
	}
	D = bg
	B = bh
	E = dn
	F = V
	C = R
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
dQ:
	D = bg
	B = bh
	E = dm
	F = V
	C = R
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
a7:
	bj = *(*int32)(unsafe.Add(a, uint32(W)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bj == ls {
		goto dS
	}
	gf = bj
dT:
	D = do
	B = 0
	E = gf
	F = V
	C = 0
	G = X
	H = R
	I = Y
	J = l
	K = c
	N = Z
	L = n
	goto b
dS:
	fZ = bj + 8
	dp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dq = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if f0 == dq {
		goto dU
	}
	f1 = f0
	dr = dp + 1
	f2 = dq
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = (f2 + f1&223) * -1640531535
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if f4 != 0 {
		f1 = f4
		dr = dr + 1
		f2 = f3
		goto dV
	}
	ds = f3
dW:
	f5 = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	if f5 != 0 {
		goto dX
	}
	f7 = bj + 12
	f8 = bj + 16
dY:
	f9 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f9 != 0 {
		goto dZ
	}
d0:
	lA = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = lA
d1:
	lB = *(*int32)(unsafe.Add(a, uint32(cn)+56))
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = lB
	*(*int32)(unsafe.Add(a, uint32(cn)+56)) = W
	gf = cn
	goto dT
dU:
	ds = dq
	goto dW
dX:
	lt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	lu = base.I32_rem_u_s(ds, lt)
	f6 = f5 + lu<<3
	f7 = f6
	f8 = f6 + 4
	goto dY
dZ:
	ga = f8
	gb = f9
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ga)))
	lv = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if ds != lv {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	dt = lw
	du = dp
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv == gc {
		goto d4
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[9]))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[9]))))
	if ly != lz {
		goto z
	}
d5:
	gd = 1
	dt = dt + gd
	du = du + gd
	goto d3
z:
	ge = gb - 1
	if ge != 0 {
		ga = cm
		gb = ge
		goto d2
	}
	goto d0
d4:
	if dv != 0 {
		goto d5
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	cn = lx
	goto d1
a8:
	gi = *(*int32)(unsafe.Add(a, uint32(cq)))
	lD = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lE
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gi
	cr = g + 48
	dz = gi
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2254(m, co, 16982995, cr)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		o = co
		p = cr
		q = cp
		r = dw
		s = cq
		t = dx
		u = dz
		v = dy
		w = l
		x = c
		A = dB
		y = n
		z = 21
		goto a
	}
	goto bb
bc:
	gj = cr
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2181(m, i, C)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		o = D
		p = B
		q = E
		r = F
		s = C
		t = G
		u = H
		v = I
		w = J
		x = K
		A = N
		y = L
		z = 22
		goto a
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2184(m, i, B)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		o = D
		p = B
		q = E
		r = F
		s = C
		t = G
		u = H
		v = I
		w = J
		x = K
		A = N
		y = L
		z = 23
		goto a
	}
	goto bh
bi:
	m.G0 = g + 192
	goto bj
}
func Fn3096(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, eL, eM, eN, eO, eP, g, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, d, Z, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, fb, fc, fd, fe, ff, fg, fh, s, fi, cx, fj, fk, fl, b, cy int32
	var cz, ag, cA, cB, cC, bJ, cD, r, aI, bK, bL, aJ, bM, aK, cE, a5 int32
	var aL, aM, bN, aN, fm, fn, cF, fo, cG, ad, a6, a7, ah, fp, ai, cH int32
	var cI, fq, cJ, cK, fr, cL, cM, cN, a8, cO, fs, cP, ft, fu, fv, cQ int32
	var cR, cS, fw, aO, a9, j, e, aa, ba, o, fx, cT, fy, cU, bO, fz int32
	var fA, bP, fB, bb, fC, cV, fD, aP, cW, cX, bQ, bR, p, fE, q, fF int32
	var cY, cZ, bc, bd, aj, c0, c1, c2, c3, c4, fG, fH, c5, fI, be, ak int32
	var al, am, aQ, fJ, c6, fK, fL, c7, fM, bS, fN, bf, fO, c8, an, c9 int32
	var da, db, bT, fP, bg, dc, dd, de, df, bU, bh, bV, bi, bj, t, u int32
	var fQ, fR, bk, fS, dg, fT, dh, di, fU, dj, dk, fV, dl, bl, bW, v int32
	var fW, bX, dm, dn, aR, ae, ao, do, dp, dq, fX, fY, dr, fZ, bm, aS int32
	var aT, f0, ds, f1, f2, f3, bY, f4, bn, f5, dt, ap, du, dv, dw, dx int32
	var f6, dy, f7, bo, aU, aq, f8, dz, f9, ga, gb, bZ, gc, bp, gd, dA int32
	var ar, dB, dC, dD, dE, b0, ge, dF, dG, bq, dH, dI, dJ, dK, dL, b1 int32
	var br, bs, bt, bu, gf, gg, aV, gh, dM, dN, dO, dP, bv, bw, bx, ab int32
	var w, x, y, gi, dQ, gj, gk, gl, aW, as, aX, gm, dR, gn, gp, gq int32
	var b2, gr, b3, gs, dS, aY, dT, dU, dV, dW, dX, gt, dY, gu, gv, f int32
	var l, by, gw, dZ, gx, gy, gz, d0, gA, d1, gB, af, gC, d2, gD, gE int32
	var gF, gG, gH, bz, gI, gJ, bA, gK, gL, gM, b4, gN, gO, d3, gP, gQ int32
	var d4, d5, d6, d7, bB, gR, gS, aZ, gT, gU, gV, d8, d9, gW, gX, gY int32
	var b5, ea, eb, gZ, ec, ed, ee, at, au, av, g0, bC, g1, g2, g3, bD int32
	var a0, a1, a2, g4, ef, g5, g6, g7, b6, g8, bE, g9, eg, aw, eh, ei int32
	var ej, ek, ax, ha, ay, hb, el, em, hc, b7, az, hd, aA, he, hf, en int32
	var eo, ep, eq, er, es, aB, aC, aD, aE, P, Q, R, S, T, U, V int32
	var W, X, Y, hg, hh, hi, et, hj, hk, eu, aF, a3, ac, a4, hl, ev int32
	var hm, hn, ho, b8, hp, ew, hq, ex, aG, ey, ez, eA, eB, eC, hr, eD int32
	var hs, ht, n, k, b9, hu, hv, hw, hx, hy, hz, hA, hB, bF, hC, eE int32
	var hD, hE, hF, hG, hH, bG, hI, hJ, bH, hK, hL, hM, ca, hN, hO, hP int32
	var hQ, hR, eF, eG, bI, eH, hS, hT, cb, hU, hV, hW, eI, hX, hY, hZ int32
	var cc, h0, eJ, aH, h1, cd, eK, h2, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, h3, h4, h5, h6, h7, h8, h, h9, ia int32
	var ib int32
	_, _, _, _ = gO, gP, hO, hQ
	i = 0
	eL = m.G1
	if eL == 2 {
		goto h
	}
	d = l0
	Z = l1
	ce = i
	cf = i
	cg = i
	ch = i
	ci = i
	cj = i
	ck = i
	cl = i
	cm = i
	cn = i
	co = i
	cp = i
	cq = i
	cr = i
	cs = i
	ct = i
	cu = i
	cv = i
	cw = i
i:
	fb = m.G1
	if fb == 2 {
		goto j
	}
	s = i
k:
	fi = m.G1
	if fi == 0 {
		goto l
	}
	b = ch
	cy = ci
	cz = cj
	ag = cp
	cA = cq
m:
	cB = ce
	cC = cf
	bJ = cg
	cD = cy
	r = cz
	aI = ck
	bK = cl
	bL = cm
	aJ = cn
	bM = co
	aK = cA
	cE = cr
	a5 = cs
	aL = ct
	aM = cu
	bN = cv
	aN = cw
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fm = m.G1
	if fm == 0 {
		goto o
	}
	ad = cB
	a6 = cC
	a7 = cD
	ah = cE
p:
	fp = m.G1
	if fp == 0 {
		goto q
	}
	aO = a6
	a9 = bJ
	j = a7
	e = bK
	aa = bL
	ba = bM
	o = bN
r:
	fx = m.G1
	if aO != 0 {
		goto s
	}
	cT = 1
t:
	if cT != 0 {
		goto u
	}
	bb = ba
v:
	fC = m.G1
	if fC == 0 {
		goto w
	}
	cW = aO
	cX = a9
x:
	bQ = cW
	bR = cX
	p = bb
y:
	fE = m.G1
	if fE != 0 {
		goto z
	}
	q = base.B2i32(j <= 0)
A:
	fF = m.G1
	if fF == 0 {
		goto B
	}
	cZ = ad
	bc = aL
	bd = aN
C:
	aj = cZ
	c0 = bQ
	c1 = bR
	c2 = aI
	c3 = aJ
	c4 = aM
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fG = m.G1
	if fG == 0 {
		goto E
	}
	be = c0
	ak = c1
	al = c2
	am = c3
	aQ = c4
F:
	fJ = m.G1
	if aQ != 0 {
		goto G
	}
	c6 = 1
H:
	if c6 != 0 {
		goto I
	}
	bf = be
J:
	fO = m.G1
	if fO == 0 {
		goto K
	}
	c9 = bf
	da = aQ
L:
	db = c9
	bT = da
M:
	fP = m.G1
	if fP == 0 {
		goto N
	}
	dd = aj
	de = db
O:
	df = dd
	bU = de
	bh = ak
	bV = al
	bi = am
	bj = bc
	t = bT
	u = bd
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	bk = df
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	bl = bk
	bW = bU
	v = bV
T:
	fW = m.G1
	if fW == 0 {
		goto U
	}
	dm = bl
	dn = bW
	aR = bj
V:
	ae = dm
	ao = dn
	do = bh
	dp = aa
	dq = bi
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fX = m.G1
	if fX == 0 {
		goto X
	}
	bm = do
	aS = dp
	aT = dq
Y:
	f0 = m.G1
	if aS != 0 {
		goto Z
	}
	ds = 1
aa:
	if ds != 0 {
		goto ab
	}
	bn = bm
ac:
	f5 = m.G1
	if f5 == 0 {
		goto ad
	}
	du = bn
	dv = aS
ae:
	dw = du
	dx = dv
af:
	f6 = m.G1
	if f6 == 0 {
		goto ag
	}
	bo = dw
	aU = dx
	aq = aT
ah:
	f8 = m.G1
	if aU != 0 {
		goto ai
	}
	dz = 1
aj:
	if dz != 0 {
		goto ak
	}
	bp = bo
al:
	gd = m.G1
	if gd == 0 {
		goto am
	}
	dC = bp
	dD = aU
an:
	dE = dC
	b0 = dD
ao:
	ge = m.G1
	if ge == 0 {
		goto ap
	}
	dI = ae
	dJ = ao
	dK = dE
aq:
	dL = dI
	b1 = dJ
	br = dK
	bs = b0
	bt = aq
	bu = aR
ar:
	gf = m.G1
	if gf == 0 {
		goto as
	}
	dO = dL
	dP = b1
at:
	bv = dO
	bw = dP
	bx = br
	ab = v
	w = bs
	x = bt
	y = bu
f:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	aW = bv
	as = bw
	aX = bx
av:
	gm = m.G1
	if aX != 0 {
		goto aw
	}
	dR = 1
ax:
	if dR != 0 {
		goto ay
	}
	b3 = aW
az:
	gs = m.G1
	if gs == 0 {
		goto aA
	}
	dT = as
	dU = aX
aB:
	dV = b3
	dW = dT
	dX = dU
aC:
	gt = m.G1
	if gt == 0 {
		goto aD
	}
	f = dV
	l = dW
	by = dX
aE:
	gw = m.G1
	if gw == 0 {
		goto aF
	}
	af = by
aG:
	gC = m.G1
	if af != 0 {
		goto aH
	}
	d2 = 1
aI:
	if d2 != 0 {
		goto aJ
	}
aK:
	gG = m.G1
	if gG == 0 {
		goto aL
	}
	bz = l
aM:
	gI = m.G1
	if gI == 0 {
		goto aN
	}
	bA = bz
aO:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(s == 6) != 0 {
		goto aP
	}
	b4 = bA
aQ:
	gN = m.G1
	if gN == 0 {
		goto aR
	}
	d5 = b4
	d6 = af
aS:
	d7 = d5
	bB = d6
aT:
	gR = m.G1
	if gR == 0 {
		goto aU
	}
	aZ = d7
aV:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(s == 7) != 0 {
		goto aW
	}
aX:
	gV = m.G1
	if gV == 0 {
		at = f
		au = aZ
		av = bB
		goto b
	}
	d8 = aZ
	d9 = bB
aY:
	gW = m.G1
	if gW == 0 {
		goto aZ
	}
	ec = f
	ed = d8
	ee = d9
a0:
	at = ec
	au = ed
	av = ee
b:
	g0 = m.G1
	if g0 == 0 {
		goto a1
	}
	bD = at
	a0 = au
	a1 = av
	a2 = ab
a2:
	g4 = m.G1
	if a2 != 0 {
		goto a3
	}
	ef = 1
a4:
	if ef != 0 {
		goto a5
	}
	bE = bD
a6:
	g9 = m.G1
	if g9 == 0 {
		goto a7
	}
	ei = bE
	ej = a2
a8:
	ek = ei
	ax = ej
a9:
	ha = m.G1
	if ha == 0 {
		goto ba
	}
	eq = ek
	er = a0
	es = a1
bb:
	aB = eq
	aC = er
	aD = es
	aE = j
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
c:
	hg = m.G1
	if hg == 0 {
		goto bc
	}
	aF = aB
	a3 = aC
	ac = aD
	a4 = aE
bd:
	hl = m.G1
	if a4 != 0 {
		goto be
	}
	ev = 1
bf:
	if ev != 0 {
		goto bg
	}
	ew = a4
bh:
	hq = m.G1
	if hq == 0 {
		goto bi
	}
	ez = aF
	eA = ew
bj:
	eB = ez
	eC = eA
bk:
	hr = m.G1
	if hr == 0 {
		goto bl
	}
	n = eB
	k = a3
	b9 = eC
bm:
	hu = m.G1
	if hu == 0 {
		goto bn
	}
	bF = b9
bo:
	hC = m.G1
	if bF != 0 {
		goto bp
	}
	eE = 1
bq:
	if eE != 0 {
		goto br
	}
bs:
	hG = m.G1
	if hG == 0 {
		goto bt
	}
	bG = bF
bu:
	hI = m.G1
	if hI == 0 {
		goto bv
	}
	bH = bG
bw:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(s == 11) != 0 {
		goto bx
	}
	ca = k
by:
	hN = m.G1
	if hN == 0 {
		goto bz
	}
	eG = bH
bA:
	bI = ca
	eH = eG
bB:
	hS = m.G1
	if hS == 0 {
		goto bC
	}
	cb = eH
bD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(s == 12) != 0 {
		goto bE
	}
bF:
	hW = m.G1
	if hW == 0 {
		aH = bI
		goto d
	}
	eI = bI
bG:
	hX = m.G1
	if hX == 0 {
		goto bH
	}
	eJ = eI
bI:
	aH = eJ
d:
	h1 = m.G1
	if h1 == 0 {
		goto bJ
	}
e:
	m.StepsLeft = c
	return
h:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 84
	eP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = eQ
	Z = fa
	ce = eR
	cf = eS
	cg = eT
	ch = eU
	ci = eV
	cj = eW
	ck = eX
	cl = eY
	cm = eZ
	cn = e0
	co = e1
	cp = e2
	cq = e3
	cr = e4
	cs = e5
	ct = e6
	cu = e7
	cv = e8
	cw = e9
	goto i
a:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = O
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = N
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 84
	m.StepsLeft = c
	return
j:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	s = fh
	goto k
l:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	fj = base.B2i32(cx <= 0)
	if cx <= 0 {
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = fl
	cy = fj
	cz = fk
	ag = d + 132
	cA = 0
	goto m
o:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if fn != 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ad = cG
	a6 = cF
	a7 = base.B2i32(cG < 0)
	ah = fo
	goto p
q:
	if a7 != 0 {
		aB = ad
		aC = a6
		aD = bJ
		aE = a7
		P = aI
		Q = bK
		R = bL
		S = aJ
		T = bM
		U = a5
		V = aL
		W = aM
		X = bN
		Y = aN
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	cH = base.B2i32(ai != 1)
	if cH == 0 {
		goto bK
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ai <= cL {
		goto bL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai + cN
	a8 = cN + 1
g:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if cO != 0 {
		goto bM
	}
	cQ = cO
	cR = 0
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = base.B2i32(cS < fw)
	a9 = cQ
	j = ai
	e = a8
	aa = cR
	ba = cS
	o = cH
	goto r
bK:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cI != 0 {
		cK = cI - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cK)
		fr = *(*int32)(unsafe.Add(a, uint32(ag+cK&255<<2)))
		a8 = fr
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = fq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	a8 = cJ
	goto g
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cL - ai
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cM + ai
	a8 = cM
	goto g
bM:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	cP = base.B2i32(fs == 0)
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cQ = cP
	cR = cP + fv
	goto bN
s:
	cT = fx
	goto t
u:
	fy = m.G1
	cU = 0
	if base.B2i32(fy == cU)|base.B2i32(s == cU) != 0 {
		goto bO
	}
	bP = ba
bP:
	fB = m.G1
	if fB == 0 {
		bQ = aO
		bR = a9
		p = bP
		goto y
	}
	bb = bP
	goto v
bO:
	bO = 0
	m.StepsLeft = c - 1
	fz = Fn2425(m, b, 35, ad, bO, bO)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		z = ad
		A = aO
		B = a9
		C = j
		D = aI
		E = e
		F = aa
		G = aJ
		H = ba
		I = a5
		J = aL
		K = aM
		L = o
		N = aN
		O = bO
		goto a
	}
	bP = fz
	goto bP
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb + 1
	cV = bb * 20
	fD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = cV + fD
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aP))) = 35
	cW = aP
	cX = cV
	goto x
z:
	q = a5
	goto A
B:
	if q != 0 {
		df = ad
		bU = bQ
		bh = bR
		bV = aI
		bi = aJ
		bj = aL
		t = aM
		u = aN
		goto P
	}
	cY = 1
	cZ = j
	bc = aa - cY
	bd = e - cY
	goto C
E:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	be = c5
	ak = aj + bd
	al = aj + bc
	am = fH
	aQ = base.B2i32(c5 < fI)
	goto F
G:
	c6 = fJ
	goto H
I:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(s == 1) != 0 {
		goto bQ
	}
	bS = be
bR:
	fN = m.G1
	if fN == 0 {
		db = bS
		bT = aQ
		goto M
	}
	bf = bS
	goto J
bQ:
	m.StepsLeft = c - 1
	fL = Fn2425(m, b, 95, am, al, ak)
	a = m.M
	c = m.StepsLeft
	c7 = 1
	fM = m.G1
	if fM == c7 {
		z = aj
		A = be
		B = ak
		C = j
		D = al
		E = e
		F = aa
		G = am
		H = p
		I = q
		J = bc
		K = aQ
		L = o
		N = bd
		O = c7
		goto a
	}
	bS = fL
	goto bR
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = c8 + bf*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = 95
	c9 = an
	da = c8
	goto L
N:
	bg = aj - 1
	dc = base.B2i32(0 < bg)
	if 0 < bg {
		aj = bg
		c0 = dc
		c1 = ak
		c2 = al
		c3 = am
		c4 = bT
		goto D
	}
	dd = bg
	de = dc
	goto O
Q:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+22)))
	bk = base.B2i32(fR == 0)
	goto R
S:
	if bk != 0 {
		bv = bk
		bw = bU
		bx = bh
		ab = bV
		w = aa
		x = bi
		y = bj
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if dg == 0 {
		goto bS
	}
	di = dg - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(di)
	fU = *(*int32)(unsafe.Add(a, uint32(ag+di&255<<2)))
	dj = fU
bT:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if dk != 0 {
		goto bU
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	dl = base.B2i32(fV == 0)
bV:
	bl = dl
	bW = dk
	v = dj
	goto T
bS:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dh = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	dj = dh
	goto bT
bU:
	dl = 0
	goto bV
U:
	if q != 0 {
		dL = bl
		b1 = bW
		br = bh
		bs = aa
		bt = bi
		bu = bj
		goto ar
	}
	bX = 1
	dm = bl + aa + j<<(uint(bX)%32) - bX
	dn = j
	aR = e - bX
	goto V
X:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bm = dr
	aS = base.B2i32(dr < fZ)
	aT = fY
	goto Y
Z:
	ds = f0
	goto aa
ab:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(s == 2) != 0 {
		goto bW
	}
	bY = bm
bX:
	f4 = m.G1
	if f4 == 0 {
		dw = bY
		dx = aS
		goto af
	}
	bn = bY
	goto ac
bW:
	m.StepsLeft = c - 1
	f2 = Fn2425(m, b, 95, aT, ae, v)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		z = ae
		A = ao
		B = bm
		C = j
		D = v
		E = e
		F = aS
		G = aT
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 2
		goto a
	}
	bY = f2
	goto bX
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = dt + bn*20
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap))) = 95
	du = ap
	dv = dt
	goto ae
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bo = dy
	aU = base.B2i32(dy < f7)
	aq = ao + aR
	goto ah
ai:
	dz = f8
	goto aj
ak:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(s == 3) != 0 {
		goto bY
	}
	bZ = bo
bZ:
	gc = m.G1
	if gc == 0 {
		dE = bZ
		b0 = aU
		goto ao
	}
	bp = bZ
	goto al
bY:
	m.StepsLeft = c - 1
	ga = Fn2425(m, b, 186, v, aq, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		z = ae
		A = ao
		B = bo
		C = j
		D = v
		E = e
		F = aU
		G = aq
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 3
		goto a
	}
	bZ = ga
	goto bZ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = dA + bp*20
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ar))) = 186
	dC = ar
	dD = dA
	goto an
ap:
	dF = 1
	dG = ae - dF
	bq = ao - dF
	dH = base.B2i32(0 < bq)
	if 0 < bq {
		ae = dG
		ao = bq
		do = dH
		dp = b0
		dq = aq
		goto W
	}
	dI = dG
	dJ = bq
	dK = dH
	goto aq
as:
	gg = base.B2i32(v == 0)
	if v == 0 {
		bv = gg
		bw = b1
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	gh = base.B2i32(7 < uint32(aV))
	if 7 < uint32(aV) {
		bv = aV
		bw = gh
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	dM = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dM)
	dN = ag + aV<<2
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = dN
	dP = dM
	goto at
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	gl = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aW = gk + (aK + gl)
	as = dQ
	aX = base.B2i32(dQ < gj)
	goto av
aw:
	dR = gm
	goto ax
ay:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(s == 4) != 0 {
		goto b0
	}
	b2 = aW
b1:
	gr = m.G1
	if gr == 0 {
		dV = b2
		dW = as
		dX = aX
		goto aC
	}
	b3 = b2
	goto az
b0:
	m.StepsLeft = c - 1
	gp = Fn2425(m, b, 166, 0, e, aW)
	a = m.M
	c = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		z = aW
		A = as
		B = aX
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 4
		goto a
	}
	b2 = gp
	goto b1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = dS + as*20
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(aY))) = 166
	dT = aY
	dU = dS
	goto aB
aD:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+83)))
	gv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = gv
	l = dY
	by = base.B2i32(gu == 0)
	goto aE
aF:
	if by != 0 {
		d8 = l
		d9 = by
		goto aY
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	gx = base.B2i32(dZ&16 == 0)
	if dZ&16 == 0 {
		at = f
		au = l
		av = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l)+380))
	if uint32(gy) <= uint32(f) {
		goto b2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(gz) <= uint32(f) {
		goto b3
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if !(uint32(f) < uint32(gA)) {
		d1 = *(*int32)(unsafe.Add(a, uint32(l)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = d1
		*(*int32)(unsafe.Add(a, uint32(l)+360)) = f
		at = f
		au = l
		av = d1
		goto b
	}
b2:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+552))
	af = base.B2i32(gB == 0)
	goto aG
b3:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	*(*int32)(unsafe.Add(a, uint32(l)+368)) = f
	at = f
	au = l
	av = d0
	goto b
aH:
	d2 = gC
	goto aI
aJ:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(s == 5) != 0 {
		goto b4
	}
b5:
	gF = m.G1
	if gF == 0 {
		at = f
		au = l
		av = af
		goto b
	}
	goto aK
b4:
	m.StepsLeft = c - 1
	Fn2185(m, l, f)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		z = f
		A = l
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 5
		goto a
	}
	goto b5
aL:
	gH = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = base.B2i32(gH == 0)
	goto aM
aN:
	if bz != 0 {
		d7 = bz
		bB = af
		goto aT
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bA = gJ
	goto aO
aP:
	m.StepsLeft = c - 1
	gL = m.T0[bA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		z = f
		A = bA
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 6
		goto a
	}
	b4 = gL
	goto aQ
aR:
	gO = 20091080
	d3 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = d3 - b4
	gP = 20091116
	gQ = *(*int32)(unsafe.Add(a, _consts[13]))
	d4 = gQ - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = d4
	d5 = d4
	d6 = d3
	goto aS
aU:
	gS = *(*int32)(unsafe.Add(a, _consts[14]))
	aZ = gS
	goto aV
aW:
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		z = f
		A = aZ
		B = bB
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 7
		goto a
	}
	goto aX
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = gX + gY*20
	ea = b5 - 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = f
	eb = b5 - 19
	gZ = 248
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(gZ)
	ec = eb
	ed = b5
	ee = ea
	goto a0
a1:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bC {
		goto b6
	}
b7:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = bC
	a0 = p + 1
	a1 = g2
	a2 = base.B2i32(bC < g3)
	goto a2
b6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(g1+bC*20-18))) = uint16(j)
	goto b7
a3:
	ef = g4
	goto a4
a5:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(s == 8) != 0 {
		goto b8
	}
	b6 = bD
b9:
	g8 = m.G1
	if g8 == 0 {
		ek = b6
		ax = a2
		goto a9
	}
	bE = b6
	goto a6
b8:
	m.StepsLeft = c - 1
	g6 = Fn2425(m, b, 39, a1, a0, 0)
	a = m.M
	c = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		z = bD
		A = a0
		B = a1
		C = j
		D = a2
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 8
		goto a
	}
	b6 = g6
	goto b9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = eg + bE*20
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aw))) = 39
	ei = aw
	ej = eg
	goto a8
ba:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+83)))
	if el == 0 {
		goto ca
	}
	b7 = 20091496
	az = el
cb:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = ay
	if o == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = base.B2i32(j <= eo)
	if j <= eo {
		aB = ep
		aC = ay
		aD = az
		aE = j
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	eq = ep
	er = ay
	es = az
	goto bb
ca:
	em = p * 20
	hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = em + hc
	az = em
	goto cb
cc:
	hd = base.B2i32(e == 0)
	if e == 0 {
		aB = b7
		aC = ay
		aD = az
		aE = hd
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	he = base.B2i32(7 < uint32(aA))
	if 7 < uint32(aA) {
		aB = aA
		aC = ay
		aD = az
		aE = he
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	hf = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hf)
	en = ag + aA<<2
	*(*int32)(unsafe.Add(a, uint32(en))) = e
	aB = aA
	aC = ay
	aD = az
	aE = en
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
	goto c
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	et = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		goto cd
	}
	eu = 0
ce:
	aF = et
	a3 = aK + hh + hi
	ac = eu
	a4 = base.B2i32(et < hj)
	goto bd
cd:
	hk = *(*int32)(unsafe.Add(a, uint32(ah)))
	eu = hk
	goto ce
be:
	ev = hl
	goto bf
bg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(s == 9) != 0 {
		goto cf
	}
	b8 = a4
cg:
	hp = m.G1
	if hp == 0 {
		eB = aF
		eC = b8
		goto bk
	}
	ew = b8
	goto bh
cf:
	m.StepsLeft = c - 1
	hn = Fn2425(m, b, 169, a3, ac, 0)
	a = m.M
	c = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		z = aF
		A = a3
		B = ac
		C = a4
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 9
		goto a
	}
	b8 = hn
	goto cg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = ex + aF*20
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aG))) = 169
	ez = aG
	eA = ex
	goto bj
bl:
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+83)))
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = ht
	k = eD
	b9 = base.B2i32(hs == 0)
	goto bm
bn:
	if b9 != 0 {
		eI = k
		goto bG
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hv&16 == 0 {
		aH = k
		goto d
	}
	hw = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(hw) <= uint32(n) {
		goto ch
	}
	hx = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(hx) <= uint32(n) {
		goto ci
	}
	hz = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(n) < uint32(hz)) {
		hA = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(n))) = hA
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = n
		aH = k
		goto d
	}
ch:
	hB = *(*int32)(unsafe.Add(a, uint32(k)+552))
	bF = base.B2i32(hB == 0)
	goto bo
ci:
	hy = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = n
	aH = k
	goto d
bp:
	eE = hC
	goto bq
br:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(s == 10) != 0 {
		goto cj
	}
ck:
	hF = m.G1
	if hF == 0 {
		aH = k
		goto d
	}
	goto bs
cj:
	m.StepsLeft = c - 1
	Fn2185(m, k, n)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		z = n
		A = k
		B = ac
		C = bF
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 10
		goto a
	}
	goto ck
bt:
	hH = *(*int32)(unsafe.Add(a, _consts[10]))
	bG = base.B2i32(hH == 0)
	goto bu
bv:
	if bG != 0 {
		bI = k
		eH = bG
		goto bB
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bH = hJ
	goto bw
bx:
	m.StepsLeft = c - 1
	hL = m.T0[bH].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		z = n
		A = k
		B = ac
		C = bH
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 11
		goto a
	}
	ca = hL
	goto by
bz:
	hO = 20091080
	hP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = hP - ca
	hQ = 20091116
	hR = *(*int32)(unsafe.Add(a, _consts[13]))
	eF = hR - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = eF
	eG = eF
	goto bA
bC:
	hT = *(*int32)(unsafe.Add(a, _consts[14]))
	cb = hT
	goto bD
bE:
	m.StepsLeft = c - 1
	m.T0[cb].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		z = n
		A = bI
		B = ac
		C = cb
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 12
		goto a
	}
	goto bF
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = hY + hZ*20
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = n
	h0 = 248
	*(*uint8)(unsafe.Add(a, uint32(cc-19))) = uint8(h0)
	eJ = cc
	goto bI
bJ:
	cd = aK + 1
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	h2 = base.B2i32(cd < eK)
	if cd < eK {
		cB = n
		cC = aH
		bJ = ac
		cD = h2
		r = r + 24
		aI = P
		bK = Q
		bL = R
		aJ = S
		bM = T
		aK = cd
		cE = ah
		a5 = U
		aL = V
		aM = W
		bN = X
		aN = Y
		goto n
	}
	goto e
	goto e
}
func Fn3212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ej, ek, el, em, en, y, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, D, d, cd, ce, ac, cf, cg, ch, aL, O, ey, ez, eA, eB, eC int32
	var eD, eE, i, eF, eG, ci, eH, bx, by, g, eI, eJ, eK, cj, aM, aN int32
	var c, ad, eL, eM, aO, eN, ck, ae, eO, eP, eQ, eR, eS, E, eT, eU int32
	var eV, eW, eX, eY, eZ, F, bz, aP, af, cl, cm, bA, e0, e1, e2, e3 int32
	var e4, e5, e6, bB, e7, e8, cn, e9, bC, aQ, fa, fb, aR, fc, co, fd int32
	var fe, bD, ff, fg, cp, fh, aS, bE, bF, fi, fj, cq, fk, fl, fm, cr int32
	var cs, ct, cu, cv, fn, fo, fp, fq, fr, fs, G, ft, fu, fv, fw, fx int32
	var fy, cw, fz, fA, aT, aU, ag, ah, fB, cx, fC, fD, cy, fE, cz, fF int32
	var fG, aV, fH, fI, ai, cA, fJ, e, cB, bG, f, fK, fL, bH, cC, fM int32
	var aj, P, ak, fN, cD, fO, cE, fP, fQ, aW, fR, cF, fS, cG, cH, cI int32
	var al, cJ, cK, cL, cM, cN, cO, am, an, ao, fT, fU, aX, bI, fV, cP int32
	var fW, ap, aY, fX, cQ, fY, bJ, fZ, f0, bK, f1, aZ, f2, cR, cS, aq int32
	var f3, cT, cU, cV, bL, a0, j, a1, f4, f5, cW, a2, f6, a3, f7, f8 int32
	var f9, ga, gb, H, gc, gd, ge, gf, gg, gh, gi, I, bM, a4, ar, cX int32
	var cY, bN, gj, gk, gl, gm, gn, gp, gq, bO, gr, gs, cZ, gt, bP, a5 int32
	var gu, gv, a6, gw, c0, gx, gy, bQ, gz, gA, c1, gB, a7, bR, bS, gC int32
	var gD, c2, gE, gF, gG, c3, c4, c5, c6, c7, gH, gI, gJ, gK, gL, gM int32
	var J, gN, gO, gP, gQ, gR, gS, c8, gT, gU, bT, c9, da, db, a8, as int32
	var z, Q, gV, gW, gX, dc, gY, dd, de, df, gZ, at, R, K, g0, dg int32
	var g1, g2, g3, bU, g4, dh, g5, di, au, dj, dk, a9, g6, g7, dl, g8 int32
	var av, S, g9, dm, ha, dn, hb, hc, bV, hd, do, he, dp, dq, aw, dr int32
	var ds, dt, du, ba, bb, x, hf, dv, bc, T, hg, bd, hh, dw, hi, hj int32
	var L, C, hk, hl, hm, u, hn, dx, ho, hp, hq, dy, hr, hs, be, ht int32
	var hu, hv, dz, bW, ax, hw, hx, hy, dA, hz, dB, dC, bX, ay, hA, hB int32
	var az, hC, hD, hE, h, hF, hG, bf, hH, hI, hJ, w, hK, hL, hM, hN int32
	var dD, bY, hO, bZ, hP, hQ, hR, aA, U, hS, hT, hU, v, hV, dE, hW int32
	var hX, hY, bg, dF, dG, dH, b0, dI, b1, hZ, bh, dJ, aB, aC, h0, h1 int32
	var aD, dK, bi, bj, h2, h3, h4, dL, bk, b2, b3, h5, h6, bl, h7, h8 int32
	var dM, dN, dO, dP, h9, dQ, b4, b5, bm, b6, ia, b7, b8, aE, V, ib int32
	var dR, bn, bo, ic, id, ie, b9, ig, ih, ii, dS, ij, dT, ik, il, im int32
	var dU, dV, in, bp, N, bq, io, ip, br, iq, ir, bs, ca, is, bt, aF int32
	var it, iu, iv, dW, iw, dX, dY, dZ, d0, d1, ix, d2, iy, aG, W, iz int32
	var d3, iA, d4, iB, iC, cb, iD, d5, iE, d6, aH, d7, d8, X, aI, iF int32
	var iG, iH, iI, d9, iJ, bu, bv, bw, ea, eb, iK, ec, iL, iM, ed, iN int32
	var cc, iO, ee, iP, aJ, iQ, ef, aK, iR, k, l, n, o, p, q, r int32
	var s, t, iS, iT, iU, iV, iW, iX, A, iY, iZ, i0 int32
	var eg, eh, Y, Z, aa, ab, ei int64
	_, _ = fj, gD
	B = 0
	ej = m.G1
	if ej == 2 {
		goto p
	}
	D = l0
	d = l1
	cd = B
	ce = B
	ac = B
	cf = B
	cg = B
	ch = B
	aL = B
	O = B
q:
	ey = m.G1
	if ey == 2 {
		goto r
	}
	i = B
s:
	eF = m.G1
	if eF == 0 {
		goto t
	}
	bx = cd
	by = ce
	g = ch
u:
	eI = m.G1
	if eI == 0 {
		goto v
	}
	aM = bx
	aN = by
	c = cf
	ad = cg
w:
	eL = m.G1
	if eL == 0 {
		goto x
	}
	aO = aM
y:
	eN = m.G1
	ck = 0
	if base.B2i32(eN == ck)|base.B2i32(i == ck) != 0 {
		goto z
	}
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	aT = D
	aU = aO
	ag = aN
	ah = ad
C:
	fB = m.G1
	if aU != 0 {
		goto D
	}
	cx = 1
E:
	if cx != 0 {
		goto F
	}
	aV = aT
G:
	fH = m.G1
	if fH == 0 {
		goto H
	}
	e = aV
	cB = aU
	bG = ag
	f = ah
I:
	fK = m.G1
	if fK == 0 {
		goto J
	}
	aj = cB
	P = bG
	ak = aL
K:
	fN = m.G1
	if aj != 0 {
		goto L
	}
	cD = 1
M:
	if cD != 0 {
		goto N
	}
	cF = aj
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	cK = cF
	cL = P
	cM = ac
	cN = O
Q:
	cO = cK
	am = cL
	an = cM
	ao = cN
R:
	fT = m.G1
	if fT == 0 {
		goto S
	}
	aX = cO
	bI = ak
T:
	fV = m.G1
	if fV == 0 {
		goto U
	}
	ap = aX
	aY = bI
V:
	fX = m.G1
	if ap != 0 {
		goto W
	}
	cQ = 1
X:
	if cQ != 0 {
		goto Y
	}
	aZ = aY
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	cT = ap
	cU = am
	cV = ao
ab:
	bL = cT
	a0 = cU
	j = aZ
	a1 = cV
h:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	a2 = bL
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
af:
	gR = m.G1
	if gR == 0 {
		goto ag
	}
	a8 = a2
	as = a0
	z = an
	Q = a1
ah:
	gV = m.G1
	if gV == 0 {
		goto ai
	}
	at = a8
	R = as
	K = Q
aj:
	g0 = m.G1
	if at != 0 {
		goto ak
	}
	dg = 1
al:
	if dg != 0 {
		goto am
	}
	dh = at
an:
	g5 = m.G1
	if g5 == 0 {
		goto ao
	}
	dj = dh
	dk = R
	a9 = K
ap:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	av = dj
	S = dk
ar:
	g9 = m.G1
	if av != 0 {
		goto as
	}
	dm = 1
at:
	if dm != 0 {
		goto au
	}
	do = av
av:
	he = m.G1
	if he == 0 {
		goto aw
	}
	ds = do
	dt = S
	du = a9
ax:
	ba = ds
	bb = dt
	x = du
d:
	hf = m.G1
	if hf == 0 {
		goto ay
	}
	bc = ba
	T = bb
az:
	hg = m.G1
	if hg == 0 {
		goto aA
	}
	L = bc
	C = z
aB:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	u = T
aD:
	hn = m.G1
	if hn == 0 {
		goto aE
	}
aF:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 8) != 0 {
		goto aG
	}
	be = L
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 9) != 0 {
		goto aI
	}
	dz = u
aJ:
	bW = be
	ax = dz
aK:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 10) != 0 {
		goto aL
	}
	dA = bW
aM:
	hz = m.G1
	if hz == 0 {
		goto aN
	}
	dC = dA
	bX = ax
	ay = C
aO:
	hA = m.G1
	if hA == 0 {
		goto aP
	}
	az = dC
aQ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 11) != 0 {
		goto aR
	}
	h = bX
aS:
	hF = m.G1
	if hF == 0 {
		goto aT
	}
	bf = az
aU:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(i == 12) != 0 {
		goto aV
	}
	w = ay
aW:
	hK = m.G1
	if hK == 0 {
		goto aX
	}
	dD = bf
	bY = w
aY:
	hO = m.G1
	if hO == 0 {
		goto aZ
	}
	aA = dD
	U = x
a0:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 13) != 0 {
		goto a1
	}
	v = bY
a2:
	hV = m.G1
	if hV != 0 {
		goto a3
	}
	if v == 0 {
		dL = aA
		bk = h
		b2 = v
		b3 = U
		goto a4
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(v))) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = dE
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	hW = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(hW)
	hX = 149
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = hY & 4194824
	bg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bg <= dE {
		bh = aA
		dJ = bg
		aB = v
		aC = U
		goto a5
	}
	dF = bg
	dG = bg + 1
a6:
	dH = dF
	b0 = v
	dI = U
	b1 = dG
a7:
	hZ = m.G1
	if hZ == 0 {
		goto a8
	}
a9:
	bh = b1
	dJ = dH
	aB = b0
	aC = dI
a5:
	h0 = m.G1
	if h0 == 0 {
		goto ba
	}
	bi = bh
	bj = dJ
bb:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 14) != 0 {
		goto bc
	}
bd:
	h4 = m.G1
	if h4 == 0 {
		b4 = bi
		b5 = bj
		bm = aB
		b6 = aC
		goto i
	}
	dL = bi
	bk = bj
	b2 = aB
	b3 = aC
a4:
	h5 = m.G1
	if h5 == 0 {
		goto be
	}
	bl = dL
bf:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 15) != 0 {
		goto bg
	}
bh:
	dM = bl
	dN = bk
	dO = b2
	dP = b3
bi:
	h9 = m.G1
	if h9 != 0 {
		goto bj
	}
	dQ = 0
bk:
	b4 = dM
	b5 = dN
	bm = dQ
	b6 = dP
i:
	ia = m.G1
	if ia == 0 {
		goto bl
	}
bm:
	b7 = b4
	b8 = b5
	aE = bm
	V = b6
j:
	ib = m.G1
	if ib == 0 {
		goto bn
	}
	bn = b7
	bo = b8
bo:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(i == 16) != 0 {
		goto bp
	}
	b9 = bn
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	bp = b9
	N = bo
	bq = aE
bs:
	io = m.G1
	if io == 0 {
		goto bt
	}
	br = bp
bu:
	iq = m.G1
	if iq == 0 {
		goto bv
	}
	bt = br
	aF = f
bw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(i == 17) != 0 {
		goto bx
	}
	dW = bt
by:
	iw = m.G1
	if iw == 0 {
		goto bz
	}
	dZ = dW
bA:
	d0 = dZ
	d1 = aF
bB:
	ix = m.G1
	if ix == 0 {
		goto bC
	}
	aG = d0
	W = d1
bD:
	iz = m.G1
	if aG != 0 {
		goto bE
	}
	d3 = 1
bF:
	if d3 != 0 {
		goto bG
	}
	d5 = aG
bH:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	d7 = d5
	d8 = W
bJ:
	X = d7
	aI = d8
b:
	iF = m.G1
	iG = m.G1
	if iG != 0 {
		goto bK
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bu = d9
	bv = iH
	bw = iI
	ea = base.B2i32(d9 < iJ)
bL:
	if ea != 0 {
		goto bM
	}
	eb = 1
bN:
	if eb != 0 {
		goto bO
	}
	cc = bu
bP:
	iO = m.G1
	if iO == 0 {
		goto bQ
	}
k:
	iQ = m.G1
	if iQ == 0 {
		goto bR
	}
bS:
	aK = N
c:
	iR = m.G1
	if iR == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 40
	en = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	er = *(*int32)(unsafe.Add(a, uint32(y)+16))
	es = *(*int32)(unsafe.Add(a, uint32(y)+20))
	et = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = eo
	d = ex
	cd = ep
	ce = eq
	ac = er
	cf = es
	cg = et
	ch = eu
	aL = ev
	O = ew
	goto q
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = t
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 40
	m.StepsLeft = b
	return 0
r:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	i = eE
	goto s
t:
	eG = m.G0
	ci = eG - 96
	m.G0 = ci
	eH = *(*int32)(unsafe.Add(a, uint32(D)+40))
	bx = eH
	by = 0
	g = ci
	goto u
v:
	if bx != 0 {
		aK = by
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = base.B2i32(cj&33554432 == 0)
	aN = cj
	c = eJ
	ad = eK
	goto w
x:
	if aM != 0 {
		e = D
		cB = aM
		bG = aN
		f = ad
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = eM
	aO = g + 32
	goto y
z:
	ae = 0
	eO = m.G1
	if eO == 2 {
		goto bU
	}
	F = D
	bz = ae
	aP = 16907218
	af = aO
	cl = ae
	cm = ae
	bA = ae
bV:
	e0 = m.G1
	if e0 == 2 {
		goto bW
	}
	bB = ae
bX:
	e7 = m.G1
	if e7 == 0 {
		goto bY
	}
	bC = cl
	aQ = cm
bZ:
	fa = m.G1
	if fa == 0 {
		goto b0
	}
	aR = bC
b1:
	fc = m.G1
	co = 0
	if base.B2i32(fc == co)|base.B2i32(bB == co) != 0 {
		goto b2
	}
	bD = af
b3:
	ff = m.G1
	if ff == 0 {
		goto b4
	}
	aS = aP
	bE = aR
	bF = bA
b5:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(bB == 1) != 0 {
		goto b6
	}
b7:
	fl = m.G1
	if fl == 0 {
		goto b8
	}
e:
	fm = m.G1
	if fm == 0 {
		goto b9
	}
l:
	fw = m.G1
	if fw == 1 {
		k = D
		l = d
		n = aO
		o = aN
		p = ac
		q = ad
		r = aL
		s = O
		t = 0
		goto a
	}
	goto A
bU:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 28
	eS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(E)))
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = eT
	bz = eZ
	aP = eU
	af = eV
	cl = eW
	cm = eX
	bA = eY
	goto bV
m:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = cv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cu
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 28
	goto l
bW:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bB = e6
	goto bX
bY:
	e8 = m.G0
	cn = e8 - 16
	m.G0 = cn
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+241)))
	bC = base.B2i32(e9 != 2)
	aQ = cn
	goto bZ
b0:
	if bC != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = af
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = fb
	goto b1
b2:
	m.StepsLeft = b - 1
	fd = Fn2272(m, aR, aP, af)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cr = aP
		cs = af
		ct = aR
		cu = bA
		cv = 0
		goto m
	}
	bD = fd
	goto b3
b4:
	fg = *(*int32)(unsafe.Add(a, uint32(F)+252))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+108))
	aS = fh
	bE = cp
	bF = fg
	goto b5
b6:
	m.StepsLeft = b - 1
	fj = Fn2988(m, bE, 192, aS, bF, 0, bD, -7)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fk = m.G1
	if fk == cq {
		cr = aS
		cs = bD
		ct = bE
		cu = bF
		cv = cq
		goto m
	}
	goto b7
b8:
	if bz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+252)) = aS
	goto e
b9:
	m.G0 = aQ + 16
	goto l
B:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aT = cw
	aU = base.B2i32(cw < fz)
	ag = fA
	ah = fy
	goto C
D:
	cx = fB
	goto E
F:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 1) != 0 {
		goto ca
	}
	cz = aT
cb:
	fF = m.G1
	if fF == 0 {
		goto cc
	}
	aV = cz
	goto G
ca:
	m.StepsLeft = b - 1
	fD = Fn2425(m, c, 10, ah, ag, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fE = m.G1
	if fE == cy {
		k = aT
		l = d
		n = aU
		o = ag
		p = ac
		q = ah
		r = aL
		s = O
		t = cy
		goto a
	}
	cz = fD
	goto cb
cc:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fG
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV + 1
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fI + aV*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fJ
	goto c
J:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bH = fL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG | 33554432
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = base.B2i32(cC < fM)
	P = cC
	ak = bH
	goto K
L:
	cD = fN
	goto M
N:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 2) != 0 {
		goto cd
	}
	aW = aj
ce:
	fR = m.G1
	if fR == 0 {
		goto cf
	}
	cF = aW
	goto O
cd:
	cE = 0
	m.StepsLeft = b - 1
	fP = Fn2425(m, c, 75, cE, ak, cE)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = e
		l = d
		n = aj
		o = P
		p = ac
		q = f
		r = ak
		s = O
		t = 2
		goto a
	}
	aW = fP
	goto ce
cf:
	cO = aW
	am = P
	an = aW + 1
	ao = O
	goto R
P:
	cG = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cI = P * 20
	al = cH + cI
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al))) = 75
	cK = cH
	cL = al
	cM = cG
	cN = cI
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aX = fU & 64
	bI = 0
	goto T
U:
	if aX != 0 {
		bL = aX
		a0 = am
		j = bI
		a1 = ao
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ap = base.B2i32(cP < fW)
	aY = cP
	goto V
W:
	cQ = fX
	goto X
Y:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 3) != 0 {
		goto cg
	}
	bK = aY
ch:
	f1 = m.G1
	if f1 == 0 {
		bL = ap
		a0 = am
		j = bK
		a1 = ao
		goto h
	}
	aZ = bK
	goto Z
cg:
	bJ = 0
	m.StepsLeft = b - 1
	fZ = Fn2425(m, c, 15, bJ, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = e
		l = d
		n = ap
		o = am
		p = an
		q = f
		r = aY
		s = ao
		t = 3
		goto a
	}
	bK = fZ
	goto ch
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cS = aZ * 20
	aq = cR + cS
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+1)) = eg
	f3 = 15
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(aq)+9)) = eg
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
	cT = cR
	cU = aq
	cV = cS
	goto ab
ac:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f5
	if j != 0 {
		goto ci
	}
	cW = 16989766
cj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cW
	a2 = g + 16
	goto ad
ci:
	cW = 17014971
	goto cj
ae:
	a3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto ck
	}
	I = e
	bM = 1
	a4 = 16907197
	ar = a2
	cX = a3
	cY = a3
	bN = a3
cl:
	gj = m.G1
	if gj == 2 {
		goto cm
	}
	bO = a3
cn:
	gr = m.G1
	if gr == 0 {
		goto co
	}
	bP = cX
	a5 = cY
cp:
	gu = m.G1
	if gu == 0 {
		goto cq
	}
	a6 = bP
cr:
	gw = m.G1
	c0 = 0
	if base.B2i32(gw == c0)|base.B2i32(bO == c0) != 0 {
		goto cs
	}
	bQ = ar
ct:
	gz = m.G1
	if gz == 0 {
		goto cu
	}
	a7 = a4
	bR = a6
	bS = bN
cv:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bO == 1) != 0 {
		goto cw
	}
cx:
	gF = m.G1
	if gF == 0 {
		goto cy
	}
f:
	gG = m.G1
	if gG == 0 {
		goto cz
	}
n:
	gQ = m.G1
	if gQ == 1 {
		k = e
		l = d
		n = a2
		o = a0
		p = an
		q = f
		r = j
		s = a1
		t = 4
		goto a
	}
	goto af
ck:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 28
	gb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	gd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = gc
	bM = gi
	a4 = gd
	ar = ge
	cX = gf
	cY = gg
	bN = gh
	goto cl
o:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = c7
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = c6
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 28
	goto n
cm:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bO = gq
	goto cn
co:
	gs = m.G0
	cZ = gs - 16
	m.G0 = cZ
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(I)+241)))
	bP = base.B2i32(gt != 2)
	a5 = cZ
	goto cp
cq:
	if bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ar
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = gv
	goto cr
cs:
	m.StepsLeft = b - 1
	gx = Fn2272(m, a6, a4, ar)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		c3 = a4
		c4 = ar
		c5 = a6
		c6 = bN
		c7 = 0
		goto o
	}
	bQ = gx
	goto ct
cu:
	gA = *(*int32)(unsafe.Add(a, uint32(I)+252))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(c1)+108))
	a7 = gB
	bR = c1
	bS = gA
	goto cv
cw:
	m.StepsLeft = b - 1
	gD = Fn2988(m, bR, 192, a7, bS, 0, bQ, -7)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gE = m.G1
	if gE == c2 {
		c3 = a7
		c4 = bQ
		c5 = bR
		c6 = bS
		c7 = c2
		goto o
	}
	goto cx
cy:
	if bM == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I)+252)) = a7
	goto f
cz:
	m.G0 = a5 + 16
	goto n
ag:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c8 = base.B2i32(gS != 139)
	if c8 == 0 {
		goto cA
	}
	bT = 1
cB:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	da = c9 + bT
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = da
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = eh
	db = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = db
	a8 = c8
	as = bT
	z = db
	Q = da
	goto ah
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bT = gU
	goto cB
ai:
	if a8 != 0 {
		dj = a8
		dk = as
		a9 = Q
		goto ap
	}
	gW = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if gX&1 == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dc == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	if gY == 0 {
		goto g
	}
	dd = as + Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dd
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q + 1
	de = dd
cC:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = as
	df = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	at = base.B2i32(df < gZ)
	R = df
	K = de
	goto aj
g:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	de = Q
	goto cC
ak:
	dg = g0
	goto al
am:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto cD
	}
	bU = at
cE:
	g4 = m.G1
	if g4 == 0 {
		ba = bU
		bb = R
		x = K
		goto d
	}
	dh = bU
	goto an
cD:
	m.StepsLeft = b - 1
	g2 = Fn2425(m, c, 76, 0, z, K)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		k = e
		l = d
		n = at
		o = R
		p = z
		q = f
		r = j
		s = K
		t = 5
		goto a
	}
	bU = g2
	goto cE
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	au = di + R*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(au))) = 76
	ba = di
	bb = au
	x = K
	goto d
aq:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(g7)
	dl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	av = base.B2i32(dl < g8)
	S = dl
	goto ar
as:
	dm = g9
	goto at
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(i == 6) != 0 {
		goto cF
	}
	bV = av
cG:
	hd = m.G1
	if hd == 0 {
		ba = bV
		bb = S
		x = a9
		goto d
	}
	do = bV
	goto av
cF:
	dn = 0
	m.StepsLeft = b - 1
	hb = Fn2425(m, c, 72, dn, z, dn)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = e
		l = d
		n = av
		o = S
		p = z
		q = f
		r = j
		s = a9
		t = 6
		goto a
	}
	bV = hb
	goto cG
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = S + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dq = S * 20
	aw = dp + dq
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(aw))) = 72
	ds = dp
	dt = aw
	du = dq
	goto ax
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bc = base.B2i32(dv == 0)
	T = dv
	goto az
aA:
	if bc != 0 {
		dC = bc
		bX = T
		ay = z
		goto aO
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+5)))
	if hh&8 != 0 {
		goto cH
	}
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	L = hj
	C = bd
	goto aB
cH:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hi = base.B2i32(uint32(dw) < 2)
	if uint32(dw) < 2 {
		b7 = hi
		b8 = T
		aE = bd
		V = x
		goto j
	}
	goto cI
aC:
	m.StepsLeft = b - 1
	hl = Fn2210(m, L, 52)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		k = e
		l = d
		n = L
		o = T
		p = C
		q = f
		r = j
		s = x
		t = 7
		goto a
	}
	u = hl
	goto aD
aE:
	dx = 0
	if u == dx {
		bW = L
		ax = dx
		goto aK
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(u))) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Y
	ho = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 545261568
	hp = 17308
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hp)
	goto aF
aG:
	dy = 0
	m.StepsLeft = b - 1
	hr = Fn3013(m, L, C, dy, dy)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		k = e
		l = d
		n = L
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 8
		goto a
	}
	be = hr
	goto aH
aI:
	m.StepsLeft = b - 1
	hu = Fn2900(m, e, 53, be, u)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = e
		l = d
		n = be
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 9
		goto a
	}
	dz = hu
	goto aJ
aL:
	m.StepsLeft = b - 1
	hx = Fn3042(m, e, 1437, C)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		k = e
		l = d
		n = bW
		o = ax
		p = C
		q = f
		r = j
		s = x
		t = 10
		goto a
	}
	dA = hx
	goto aM
aN:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = ax
	b7 = dB
	b8 = ax
	aE = C
	V = x
	goto j
aP:
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	az = hB
	goto aQ
aR:
	m.StepsLeft = b - 1
	hD = Fn2210(m, az, 52)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		k = e
		l = d
		n = az
		o = bX
		p = ay
		q = f
		r = j
		s = x
		t = 11
		goto a
	}
	h = hD
	goto aS
aT:
	if h != 0 {
		dD = az
		bY = ay
		goto aY
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = hG
	goto aU
aV:
	m.StepsLeft = b - 1
	hI = Fn2210(m, bf, 52)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = e
		l = d
		n = bf
		o = h
		p = ay
		q = f
		r = j
		s = x
		t = 12
		goto a
	}
	w = hI
	goto aW
aX:
	hL = base.B2i32(w == 0)
	if w == 0 {
		dM = hL
		dN = h
		dO = w
		dP = x
		goto bi
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(w))) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Z
	hM = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(hM)
	hN = 149
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(hN)
	dH = h
	b0 = w
	dI = x
	b1 = 1
	goto a7
aZ:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bZ
	hP = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(hP)
	hQ = 156
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bZ
	hR = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bZ
	U = hR
	goto a0
a1:
	m.StepsLeft = b - 1
	hT = Fn2210(m, U, 52)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		k = e
		l = d
		n = aA
		o = h
		p = bY
		q = f
		r = j
		s = U
		t = 13
		goto a
	}
	v = hT
	goto a2
a3:
	dF = h
	dG = aA
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = b1
	goto a9
ba:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(h1)+140))
	dK = base.B2i32(bh <= aD)
	if bh <= aD {
		b4 = dK
		b5 = aD
		bm = aB
		b6 = aC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	bi = dK
	bj = aD
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2254(m, e, 16971149, g)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		k = e
		l = d
		n = bi
		o = bj
		p = aB
		q = f
		r = j
		s = aC
		t = 14
		goto a
	}
	goto bd
be:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = h6
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2186(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = e
		l = d
		n = bl
		o = bk
		p = b2
		q = f
		r = j
		s = b3
		t = 15
		goto a
	}
	goto bh
bj:
	dQ = dO
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bm
	goto bm
bn:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	bn = g + 40
	bo = dR
	goto bo
bp:
	m.StepsLeft = b - 1
	id = Fn2912(m, e, f, bn)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		k = e
		l = d
		n = bn
		o = bo
		p = aE
		q = f
		r = j
		s = V
		t = 16
		goto a
	}
	b9 = id
	goto bq
br:
	if b9 != 0 {
		goto cJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dS
	if j != 0 {
		goto cK
	}
	dV = aE
cL:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	bp = base.B2i32(in != 8)
	N = dS
	bq = dV
	goto bs
cJ:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ih)
	ii = 182
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ii)
	aK = bo
	goto c
cK:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dT = 20091496
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+83)))
	if il != 0 {
		goto cM
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = im + j*20
cN:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = ij
	dV = dT
	goto cL
cM:
	dU = dT
	goto cN
bt:
	if bp != 0 {
		X = bp
		aI = f
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)+44))
	br = ip
	goto bu
bv:
	if br != 0 {
		d0 = br
		d1 = f
		goto bB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = ca
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = ei
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = ei
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1451
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = e
	is = base.B2i32(bs == ca)
	if bs == ca {
		X = is
		aI = bs
		goto b
	}
	bt = g + 68
	aF = bs
	goto bw
bx:
	m.StepsLeft = b - 1
	iu = Fn2409(m, bt, aF)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		k = e
		l = d
		n = bt
		o = N
		p = bq
		q = aF
		r = j
		s = V
		t = 17
		goto a
	}
	dW = iu
	goto by
bz:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		X = dY
		aI = aF
		goto b
	}
	dZ = dY
	goto bA
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aG = base.B2i32(d2 < iy)
	W = d2
	goto bD
bE:
	d3 = iz
	goto bF
bG:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(i == 18) != 0 {
		goto cO
	}
	cb = aG
cP:
	iD = m.G1
	if iD == 0 {
		X = cb
		aI = W
		goto b
	}
	d5 = cb
	goto bH
cO:
	d4 = 0
	m.StepsLeft = b - 1
	iB = Fn2425(m, c, 184, N, d4, d4)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = e
		l = d
		n = aG
		o = N
		p = bq
		q = W
		r = j
		s = V
		t = 18
		goto a
	}
	cb = iB
	goto cP
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = d6 + W*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH))) = 184
	d7 = d6
	d8 = aH
	goto bJ
bK:
	bu = d
	bv = aI
	bw = j
	ea = X
	goto bL
bM:
	eb = iF
	goto bN
bO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(i == 19) != 0 {
		goto cQ
	}
	ed = bu
cR:
	iN = m.G1
	if iN == 0 {
		goto k
	}
	cc = ed
	goto bP
cQ:
	ec = 1
	m.StepsLeft = b - 1
	iL = Fn2425(m, c, 68, bw, bv, ec)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == ec {
		k = e
		l = bu
		n = X
		o = N
		p = bq
		q = bv
		r = bw
		s = V
		t = 19
		goto a
	}
	ed = iL
	goto cR
bQ:
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cc + ee
	iP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = iP + cc*20
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 68
	goto k
bR:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ef
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ef)
	goto bS
bT:
	m.G0 = g + 96
	m.StepsLeft = b
	return aK
}
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, in, io, ip, iq, ir, j, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, bI, a3, fh, bJ int32
	var df, fi, bK, a4, fj, a5, dg, bL, fk, dh, fl, di, dj, dk, dl, dm int32
	var dn, iN, iO, iP, iQ, iR, iS, iT, do, iU, fm, fn, iV, fo, bM, au int32
	var iW, fp, fq, iX, bN, ao, dp, iY, iZ, bO, fr, bP, av, fs, i0, bQ int32
	var i1, ft, i2, i3, fu, i4, i5, bR, i6, i7, a6, i8, i9, dq, fv, fw int32
	var bS, fx, ja, fy, fz, dr, ds, dt, du, dv, dw, dx, fA, fB, fC, fD int32
	var fE, fF, dy, bT, fG, dz, dA, dB, dC, dD, a7, dE, dF, dG, dH, bU int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, jb, jc, bV, jd, fH, fI, fJ, fK int32
	var dQ, fL, fM, fN, dR, fO, fP, dS, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, dT, f0, f1, je, dU, f2, f3, f4, f5, f6, f7, f8, f9, d int32
	var W, dV, bW, aD, dW, a8, X, c, f, ag, s, ga, t, g, h, ah int32
	var n, o, u, p, q, jf, jg, bX, v, jh, bY, ji, aw, dX, gb, gc int32
	var gd, jj, ge, gf, dY, dZ, gg, e, d0, jk, ax, a9, ay, jl, jm, d1 int32
	var gh, d2, ai, jn, jo, bZ, d3, gi, gj, gk, d4, gl, d5, b0, b1, gm int32
	var ba, jp, bb, jq, gn, bc, aE, d6, b2, d7, jr, gp, js, jt, ju, bd int32
	var d8, d9, jv, gq, i, aF, ap, aq, aG, jw, gr, jx, b3, jy, aj, be int32
	var ar, gs, as, b4, gt, jz, ea, bf, eb, ec, gu, jA, gv, ed, bg, bh int32
	var gw, jB, jC, bi, gx, jD, jE, jF, gy, gz, b5, bj, b6, jG, ee, ef int32
	var eg, eh, ei, ej, ek, el, b7, b8, bk, b9, at, jH, gA, jI, gB, jJ int32
	var y, jK, jL, ca, jM, gC, em, jN, jO, jP, bl, aH, aI, ak, jQ, jR int32
	var jS, bm, jT, jU, gD, jV, gE, gF, aJ, gG, az, cb, jW, jX, cc, jY int32
	var jZ, j0, cd, j1, j2, gH, ce, gI, gJ, gK, gL, gM, gN, cf, cg, en int32
	var ch, j3, gO, eo, Y, ep, j4, gP, j5, gQ, ci, j6, j7, j8, j9, ka int32
	var gR, gS, al, cj, w, Z, aK, kb, bn, kc, kd, ke, gT, kf, ck, kg int32
	var kh, ki, gU, kj, eq, kk, kl, km, bo, kn, ko, gV, bp, gW, kp, gX int32
	var kq, gY, gZ, g0, cl, aL, g1, bq, kr, ks, cm, kt, ku, kv, cn, kw int32
	var kx, g2, co, g3, g4, g5, g6, g7, am, aa, x, ab, ac, ad, ky, kz int32
	var cp, g8, kA, kB, kC, g9, ha, hb, hc, br, cq, bs, bt, bu, bv, bw int32
	var bx, kD, hd, he, hf, cr, er, es, cs, aM, et, ct, cu, kE, kF, kG int32
	var r, kH, hg, kI, kJ, eu, hh, cv, ev, hi, kK, hj, hk, hl, ew, ex int32
	var ey, kL, kM, kN, ez, eA, eB, eC, eD, eE, eF, eG, kO, kP, hm, hn int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, by, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, kQ, ho, aN, cR, hp, aO, hq, aP, aQ, aR int32
	var eH, aS, aT, aU, aA, aV, aW, aX, aY, eI, aZ, a0, a1, aB, kR, hr int32
	var cS, cT, hs, ht, bz, bA, bB, kS, bC, eJ, hu, hv, cU, eK, hw, hx int32
	var eL, hy, cV, eM, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var kT, bD, eN, eO, eP, cW, aC, eQ, cX, an, cY, cZ, c0, c1, bE, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, kU, hL, hM, hN, hO, hP, hQ, eR, bF int32
	var bG, kV, kW, da, kX, hR, hS, eS, db, kY, kZ, k0, hT, hU, k1, hV int32
	var hW, dc, hX, hY, eT, hZ, h0, k2, eU, dd, bH, h1, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, k3, fd int32
	var h2, fe, h3, h4, h5, h6, h7, ff, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, k4, k5, k6, im, ae, af, k7, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, k8, k9, la, lb, lc, ld, k, le, lf, lg int32
	var fg, de, a2 int64
	l = 0
	in = m.G1
	if in == 2 {
		goto q
	}
	bI = l0
	a3 = l1
	fh = l
	bJ = l
	df = l
	fi = l
	bK = l
	a4 = l
	fj = l
	a5 = l
	dg = l
	bL = l
	fk = l
	dh = l
	fl = l
	di = l
	dj = l
	dk = l
	dl = l
	dm = l
	dn = l
r:
	iN = m.G1
	if iN == 2 {
		goto s
	}
	do = l
t:
	iU = m.G1
	if iU == 0 {
		goto u
	}
	fo = fh
	bM = fj
	au = fk
v:
	iW = m.G1
	if iW == 0 {
		goto w
	}
	bN = fo
	ao = fi
	dp = fl
x:
	iY = m.G1
	if iY == 0 {
		goto y
	}
	fA = bN
	fB = bJ
	fC = bK
	fD = a4
	fE = a5
	fF = bL
z:
	dy = bI
	bT = a3
	fG = fA
	dz = fB
	dA = df
	dB = ao
	dC = fC
	dD = fD
	a7 = bM
	dE = fE
	dF = dg
	dG = do
	dH = fF
	bU = au
	dI = dh
	dJ = dp
	dK = di
	dL = dj
	dM = dk
	dN = dl
	dO = dm
	dP = dn
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto B
	}
	bV = fG
C:
	jd = m.G1
	if jd == 0 {
		goto D
	}
	fH = bV
	fI = dI
	fJ = dN
E:
	fK = dy
	dQ = bT
	fL = fH
	fM = dz
	fN = dA
	dR = dB
	fO = dC
	fP = dD
	dS = a7
	fQ = dE
	fR = dF
	fS = dG
	fT = dH
	fU = bU
	fV = fI
	fW = dJ
	fX = dK
	fY = dL
	fZ = dM
	dT = fJ
	f0 = dO
	f1 = dP
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = m.G1
	if je == 0 {
		goto G
	}
	f4 = fL
	f5 = fQ
	f6 = fY
	f7 = fZ
	f8 = f0
	f9 = f1
H:
	d = fK
	W = dQ
	dV = f4
	bW = fM
	aD = fN
	dW = dR
	a8 = fO
	X = fP
	c = dS
	f = f5
	ag = fR
	s = fS
	ga = fT
	t = fU
	g = fV
	h = fW
	ah = fX
	n = f6
	o = f7
	u = dT
	p = f8
	q = f9
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto J
	}
	bX = dV
	v = ga
K:
	jh = m.G1
	if jh == 0 {
		goto L
	}
	dZ = bX
	gg = bW
	e = dW
	d0 = a8
M:
	jk = m.G1
	if jk == 0 {
		goto N
	}
	bc = W
	aE = dZ
	d6 = gg
	b2 = aD
	d7 = d0
O:
	jr = m.G1
	gp = 0
	if base.B2i32(jr == gp)|base.B2i32(s == gp) != 0 {
		goto P
	}
Q:
	jt = m.G1
	if jt == 0 {
		goto R
	}
	i = bc
	aF = aE
	ap = d6
	aq = b2
	aG = d7
d:
	jw = m.G1
	if jw == 0 {
		goto S
	}
	ek = aF
	el = ap
	b7 = aq
	b8 = aG
	bk = X
	b9 = ag
	at = ah
T:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(s == 1) != 0 {
		goto U
	}
	y = ek
V:
	jK = m.G1
	if jK == 0 {
		goto W
	}
	ca = el
X:
	jM = m.G1
	if jM == 0 {
		goto Y
	}
	bl = ca
	aH = b7
	aI = b8
	ak = b9
Z:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
	bm = bk
ab:
	jT = m.G1
	if jT == 0 {
		goto ac
	}
ad:
	jU = m.G1
	if jU == 0 {
		goto ae
	}
	gE = bl
	gF = aI
af:
	aJ = gE
	gG = aH
	az = gF
	cb = bm
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = m.G1
	if jW == 0 {
		goto ah
	}
	cc = gG
ai:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(s == 3) != 0 {
		goto aj
	}
	cd = cc
ak:
	j1 = m.G1
	if j1 == 0 {
		goto al
	}
	gK = aJ
	gL = cd
	gM = az
	gN = cb
am:
	cf = gK
	cg = gL
	en = gM
	ch = gN
i:
	j3 = m.G1
	if j3 == 0 {
		goto an
	}
	gO = cf
	eo = cg
	Y = en
	ep = ch
ao:
	j4 = m.G1
	if j4 == 0 {
		goto ap
	}
	al = gO
	cj = eo
	w = ep
	Z = ak
	aK = at
aq:
	kb = m.G1
	if kb == 0 {
		goto ar
	}
	bn = cj
as:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(s == 4) != 0 {
		goto at
	}
au:
	ke = m.G1
	if ke == 0 {
		goto av
	}
	gT = bn
aw:
	kf = m.G1
	if kf != 0 {
		goto ax
	}
	ck = c + 84
ay:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(s == 5) != 0 {
		goto az
	}
	gU = ck
aA:
	kj = m.G1
	if kj == 0 {
		goto aB
	}
	gY = al
	gZ = gU
	g0 = Z
	cl = aK
aC:
	aL = gY
	g1 = gZ
	bq = g0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = m.G1
	if kr == 0 {
		goto aE
	}
	cm = g1
aF:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(s == 6) != 0 {
		goto aG
	}
	cn = cm
aH:
	kw = m.G1
	if kw == 0 {
		goto aI
	}
	g5 = aL
	g6 = cn
	g7 = bq
aJ:
	am = g5
	aa = g6
	x = Y
	ab = w
	ac = g7
	ad = cl
c:
	ky = m.G1
	kz = m.G1
	if kz != 0 {
		goto aK
	}
	cp = base.B2i32(y == 0)
aL:
	if cp != 0 {
		goto aM
	}
	g8 = 1
aN:
	if g8 != 0 {
		goto aO
	}
aP:
	kC = m.G1
	if kC == 0 {
		goto aQ
	}
	hb = y
	hc = cp
aR:
	br = i
	cq = hb
	bs = hc
	bt = aa
	bu = x
	bv = ab
	bw = ac
	bx = ad
f:
	kD = m.G1
	if kD == 0 {
		goto aS
	}
	hf = cq
aT:
	cr = br
	er = hf
	es = bs
	cs = bt
	aM = bu
	et = bv
	ct = bw
	cu = bx
aU:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(s == 8) != 0 {
		goto aV
	}
	r = et
aW:
	kH = m.G1
	if kH == 0 {
		goto aX
	}
	ew = er
	ex = es
	ey = cs
aY:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(s == 9) != 0 {
		goto aZ
	}
a0:
	kN = m.G1
	if kN == 0 {
		goto a1
	}
a2:
	ez = cr
	eA = ew
	eB = ex
	eC = ey
	eD = aM
	eE = r
	eF = ct
	eG = cu
j:
	kO = m.G1
	if kO == 0 {
		goto a3
	}
	hn = eA
a4:
	cw = d
	cx = ez
	cy = hn
	cz = eB
	cA = eC
	cB = e
	cC = eD
	cD = eE
	cE = c
	cF = f
	cG = eF
	cH = s
	by = v
	cI = t
	cJ = g
	cK = h
	cL = eG
	cM = n
	cN = o
	cO = u
	cP = p
	cQ = q
g:
	kQ = m.G1
	if kQ != 0 {
		goto a5
	}
	ho = by
a6:
	aN = cw
	cR = cx
	hp = cz
	aO = cA
	hq = cB
	aP = cC
	aQ = cD
	aR = cE
	eH = cF
	aS = cG
	aT = cH
	aU = by
	aA = cI
	aV = cJ
	aW = cK
	aX = cL
	aY = cM
	eI = cN
	aZ = cO
	a0 = cP
	a1 = cQ
	aB = ho
a7:
	kR = m.G1
	if kR == 0 {
		goto a8
	}
	ht = hp
	bz = hq
	bA = eH
	bB = eI
a9:
	kS = m.G1
	if kS == 0 {
		goto ba
	}
	hu = aN
	hv = cR
	cU = aB
	eK = ht
	hw = aO
	hx = bz
	eL = aP
	hy = aQ
	cV = aR
	eM = bA
	hz = aS
	hA = aT
	hB = aU
	hC = aA
	hD = aV
	hE = aW
	hF = aX
	hG = aY
	hH = bB
	hI = aZ
	hJ = a0
	hK = a1
bb:
	kT = m.G1
	if kT == 0 {
		goto bc
	}
	bD = hu
	eN = hv
	eO = cU
	eP = eK
	cW = hw
	aC = hx
	eQ = eL
	cX = hy
	an = cV
	cY = eM
	cZ = hz
	c0 = hA
	c1 = hB
	bE = hC
	c2 = hD
	c3 = hE
	c4 = hF
	c5 = hG
	c6 = hH
	c7 = hI
	c8 = hJ
	c9 = hK
k:
	kU = m.G1
	if kU == 0 {
		goto bd
	}
	hN = eN
	hO = eP
	hP = eQ
be:
	hQ = hN
	eR = eO
	bF = hO
	bG = hP
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = m.G1
	if kV == 0 {
		goto bg
	}
	da = hQ
bh:
	kX = m.G1
	if kX == 0 {
		goto bi
	}
	eS = da
	db = eR
bj:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(c0 == 10) != 0 {
		goto bk
	}
bl:
	k0 = m.G1
	if k0 == 0 {
		ae = db
		af = an
		goto b
	}
	hT = eS
	hU = db
bm:
	k1 = m.G1
	if k1 == 0 {
		goto bn
	}
	hY = hT
	eT = hU
	hZ = bF
	h0 = bG
bo:
	k2 = m.G1
	if k2 == 0 {
		ae = eT
		af = an
		goto b
	}
	eU = bD
	dd = hY
	bH = eT
	h1 = hZ
	eV = cW
	eW = aC
	eX = h0
	eY = cX
	eZ = an
	e0 = cY
	e1 = cZ
	e2 = c0
	e3 = c1
	e4 = bE
	e5 = c2
	e6 = c3
	e7 = c4
	e8 = c5
	e9 = c6
	fa = c7
	fb = c8
	fc = c9
bp:
	k3 = m.G1
	if k3 == 0 {
		goto bq
	}
	fd = eU
	h2 = dd
	fe = bH
	h3 = h1
	h4 = eV
	h5 = eW
	h6 = eX
	h7 = eY
	ff = eZ
	h8 = e0
	h9 = e1
	ia = e2
	ib = e3
	ic = e4
	id = e5
	ie = e6
	ig = e7
	ih = e8
	ii = e9
	ij = fa
	ik = fb
	il = fc
br:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(ia == 11) != 0 {
		goto bs
	}
bt:
	k6 = m.G1
	if k6 != 0 {
		goto bu
	}
	im = 1
bv:
	ae = im
	af = ff
b:
	k7 = m.G1
	if k7 == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 84
	ir = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(j)))
	it = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	iw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ix = *(*int32)(unsafe.Add(a, uint32(j)+24))
	iy = *(*int32)(unsafe.Add(a, uint32(j)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	iA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	iB = *(*int32)(unsafe.Add(a, uint32(j)+40))
	iC = *(*int32)(unsafe.Add(a, uint32(j)+44))
	iD = *(*int32)(unsafe.Add(a, uint32(j)+48))
	iE = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iF = *(*int32)(unsafe.Add(a, uint32(j)+56))
	iG = *(*int32)(unsafe.Add(a, uint32(j)+60))
	iH = *(*int32)(unsafe.Add(a, uint32(j)+64))
	iI = *(*int32)(unsafe.Add(a, uint32(j)+68))
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+72))
	iK = *(*int32)(unsafe.Add(a, uint32(j)+76))
	iL = *(*int32)(unsafe.Add(a, uint32(j)+80))
	iM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bI = is
	a3 = iM
	fh = it
	bJ = iu
	df = iv
	fi = iw
	bK = ix
	a4 = iy
	fj = iz
	a5 = iA
	dg = iB
	bL = iC
	fk = iD
	dh = iE
	fl = iF
	di = iG
	dj = iH
	dk = iI
	dl = iJ
	dm = iK
	dn = iL
	goto r
a:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = V
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = U
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 84
	m.StepsLeft = b
	return 0
s:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	do = iT
	goto t
u:
	fm = m.G0
	fn = fm - 112
	m.G0 = fn
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	fo = fm
	bM = fn
	au = iV
	goto v
w:
	if au != 0 {
		fp = *(*int32)(unsafe.Add(a, uint32(au)))
		fq = *(*int32)(unsafe.Add(a, uint32(bI)))
		iX = *(*int32)(unsafe.Add(a, uint32(fq)+136))
		bN = base.B2i32(iX < fp)
		ao = fp
		dp = fq
		goto x
	}
	ae = 0
	af = bM
	goto b
y:
	if bN != 0 {
		fd = bI
		h2 = a3
		fe = bN
		h3 = bJ
		h4 = df
		h5 = ao
		h6 = bK
		h7 = a4
		ff = bM
		h8 = a5
		h9 = dg
		ia = do
		ib = bL
		ic = au
		id = dh
		ie = dp
		ig = di
		ih = dj
		ii = dk
		ij = dl
		ik = dm
		il = dn
		goto br
	}
	iZ = base.B2i32(ao <= 0)
	if ao <= 0 {
		ds = iZ
		dt = bJ
		du = bK
		dv = a4
		dw = a5
		dx = bL
		goto l
	}
	bO = ao & 3
	fr = 0
	if 4 <= uint32(ao) {
		goto bx
	}
	dq = fr
	fv = a4
	fw = a5
by:
	bS = au + dq<<4 + 17
	fx = bO
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	fy = ja & 65531
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(fy)
	fz = bS + 16
	dr = fx - 1
	if dr != 0 {
		bS = fz
		fx = dr
		goto bz
	}
	ds = fz
	dt = dr
	du = dq
	dv = fv
	dw = fw
	dx = fy
l:
	*(*int32)(unsafe.Add(a, uint32(a3)+48)) = 0
	fA = ds
	fB = dt
	fC = du
	fD = dv
	fE = dw
	fF = dx
	goto z
bx:
	bP = ao & 2147483644
	av = au + 65
	fs = fr
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bQ = 65531
	i1 = i0 & bQ
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(i1)
	ft = av - 48
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	i3 = i2 & bQ
	*(*uint16)(unsafe.Add(a, uint32(ft))) = uint16(i3)
	fu = av - 32
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	i5 = i4 & bQ
	*(*uint16)(unsafe.Add(a, uint32(fu))) = uint16(i5)
	bR = av - 16
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	i7 = i6 & bQ
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(i7)
	a6 = fs + 4
	i8 = base.B2i32(bP != a6)
	if bP != a6 {
		av = av - -64
		fs = a6
		goto bA
	}
	i9 = base.B2i32(bO == 0)
	if bO == 0 {
		ds = i9
		dt = bO
		du = a6
		dv = bP
		dw = bR
		dx = i8
		goto l
	}
	dq = a6
	fv = bP
	fw = bR
	goto by
B:
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	bV = jc
	goto C
D:
	if bV != 0 {
		eU = dy
		dd = bT
		bH = bV
		h1 = dz
		eV = dA
		eW = dB
		eX = dC
		eY = dD
		eZ = a7
		e0 = dE
		e1 = dF
		e2 = dG
		e3 = dH
		e4 = bU
		e5 = dI
		e6 = dJ
		e7 = dK
		e8 = dL
		e9 = dM
		fa = dN
		fb = dO
		fc = dP
		goto bp
	}
	fH = a7 + 48
	fI = a7 + 60
	fJ = bU + 8
	goto E
G:
	if !(dR <= 0) {
		dU = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
		f2 = 8
		f3 = 0
		f4 = f3
		f5 = dT
		f6 = dU
		f7 = f3
		f8 = dU - f2
		f9 = dU + f2
		goto H
	}
	ae = 0
	af = dS
	goto b
J:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	bX = jg & 4
	v = dV
	goto K
L:
	if bX != 0 {
		cw = d
		cx = W
		cy = bX
		cz = bW
		cA = aD
		cB = dW
		cC = a8
		cD = X
		cE = c
		cF = f
		cG = ag
		cH = s
		by = v
		cI = t
		cJ = g
		cK = h
		cL = ah
		cM = n
		cN = o
		cO = u
		cP = p
		cQ = q
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	ji = base.B2i32(bY == 0)
	if bY == 0 {
		cw = d
		cx = W
		cy = ji
		cz = bW
		cA = aD
		cB = bY
		cC = a8
		cD = X
		cE = c
		cF = f
		cG = ag
		cH = s
		by = v
		cI = t
		cJ = g
		cK = h
		cL = ah
		cM = n
		cN = o
		cO = u
		cP = p
		cQ = q
		goto g
	}
	aw = bY
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gb = base.B2i32(dX&532480 == 0)
	if dX&532480 == 0 {
		goto m
	}
	if dX&524288 != 0 {
		goto bC
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	jj = base.B2i32(gd != 114)
	if gd != 114 {
		goto m
	}
	ge = jj
	gf = aw + 12
bD:
	dY = *(*int32)(unsafe.Add(a, uint32(gf)))
	if dY != 0 {
		aw = dY
		goto bB
	}
	cw = d
	cx = W
	cy = ge
	cz = gb
	cA = aD
	cB = dY
	cC = a8
	cD = X
	cE = c
	cF = f
	cG = ag
	cH = s
	by = v
	cI = t
	cJ = g
	cK = h
	cL = ah
	cM = n
	cN = o
	cO = u
	cP = p
	cQ = q
	goto g
m:
	dZ = aw
	gg = gb
	e = aw
	d0 = 1
	goto M
bC:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	ge = gc
	gf = gc + 8
	goto bD
N:
	ax = dZ
	a9 = aD
	ay = d0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+5)))
	if jl&8 != 0 {
		b0 = ax
		b1 = a9
		goto n
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	d1 = jm - 173
	switch d1 {
	case 0:
		goto bF
	case 1:
		gj = ax
		gk = d1
		d4 = a9
		goto o
	default:
		i = W
		aF = ax
		ap = d1
		aq = a9
		aG = ay
		goto d
	}
n:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
	if gm != 0 {
		i = W
		aF = b0
		ap = gm
		aq = b1
		aG = ay
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	jp = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	bb = ay * jp
	if 0 < bb {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16922739
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + gn
	bc = c + 32
	aE = gn
	d6 = ba
	b2 = b1
	d7 = bb
	goto O
bI:
	i = W
	aF = d5
	ap = gk
	aq = d4
	aG = gl
	goto d
o:
	gl = 0 - ay
	d5 = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	if d5 != 0 {
		ax = d5
		a9 = d4
		ay = gl
		goto bE
	}
	goto bI
bF:
	gh = ax
	d2 = a9
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	jn = base.B2i32(ai == 0)
	if ai == 0 {
		i = W
		aF = ai
		ap = jn
		aq = d2
		aG = ay
		goto d
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+5)))
	if jo&8 != 0 {
		b0 = ai
		b1 = d2
		goto n
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	d3 = base.B2i32(bZ == 173)
	if bZ == 173 {
		gh = ai
		d2 = d3
		goto bJ
	}
	gi = base.B2i32(bZ != 174)
	if bZ != 174 {
		i = W
		aF = ai
		ap = gi
		aq = d3
		aG = ay
		goto d
	}
	gj = ai
	gk = gi
	d4 = d3
	goto o
bG:
	jq = base.B2i32(bb <= ba)
	if bb <= ba {
		br = W
		cq = jq
		bs = ba
		bt = b1
		bu = bb
		bv = X
		bw = ag
		bx = ah
		goto f
	}
	goto bH
P:
	m.StepsLeft = b - 1
	Fn2254(m, d, 16906956, bc)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		z = d
		A = bc
		B = aE
		C = d6
		D = b2
		E = e
		F = d7
		G = X
		H = c
		I = f
		J = ag
		K = v
		L = t
		N = g
		O = h
		P = ah
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 0
		goto a
	}
	goto Q
R:
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = e
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if d8&81920 != 0 {
		ae = aE
		af = c
		goto b
	}
	if d8&3 == 0 {
		goto bL
	}
bM:
	gq = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if gq != 0 {
		bd = gq
		goto bK
	}
	ae = aE
	af = c
	goto b
bL:
	d9 = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	jv = base.B2i32(0 < d9)
	if 0 < d9 {
		hu = jv
		hv = bc
		cU = aE
		eK = d8
		hw = b2
		hx = bd
		eL = d9
		hy = X
		cV = c
		eM = ju
		hz = ag
		hA = s
		hB = v
		hC = t
		hD = g
		hE = h
		hF = ah
		hG = n
		hH = o
		hI = u
		hJ = p
		hK = q
		goto bb
	}
	goto bM
S:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	jx = base.B2i32(gr != 60)
	if gr != 60 {
		ee = jx
		ef = ap
		eg = aq
		eh = X
		ei = ag
		ej = ah
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	jy = base.B2i32(b3 <= 0)
	if b3 <= 0 {
		ee = jy
		ef = ap
		eg = aq
		eh = X
		ei = ag
		ej = ah
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = X
	ar = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = q + ar<<4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+9)))
	b4 = as & 3
	if b4 != 0 {
		b5 = b4
		bj = be
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gt == 0 {
		goto bO
	}
	jz = base.B2i32(aj == 0)
	if aj == 0 {
		b5 = jz
		bj = be
		goto e
	}
	ea = gt
	bf = aj
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eb == ec {
		goto bQ
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[9]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[9]))))
	if gu != jA {
		b5 = bf
		bj = gu
		goto e
	}
bR:
	gv = 1
	ea = ea + gv
	bf = bf + gv
	goto bP
h:
	ek = ee
	el = ef
	b7 = eg
	b8 = 0
	bk = eh
	b9 = ei
	at = ej
	goto T
bS:
	ee = jG
	ef = b5
	eg = aj
	eh = bj
	ei = b6
	ej = as
	goto h
e:
	b6 = ar + 1
	jG = base.B2i32(b3 != b6)
	if b3 != b6 {
		be = bj
		ar = b6
		goto bN
	}
	goto bS
p:
	bh = ar + 1
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	jB = base.B2i32(uint32(gw) < 2)
	if uint32(gw) < 2 {
		cr = i
		er = jB
		es = ed
		cs = aj
		aM = bh
		et = bg
		ct = ar
		cu = as
		goto aU
	}
	jC = base.B2i32(as&256 == 0)
	if as&256 == 0 {
		ez = i
		eA = jC
		eB = ed
		eC = aj
		eD = bh
		eE = bg
		eF = ar
		eG = as
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+bh<<4)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	jD = base.B2i32(gx != 168)
	if gx != 168 {
		br = i
		cq = bi
		bs = jD
		bt = aj
		bu = bh
		bv = bg
		bw = ar
		bx = as
		goto f
	}
	jE = 168
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(jE)
	jF = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jF
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+32)))
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = gz
	br = i
	cq = gz
	bs = gy
	bt = aj
	bu = bh
	bv = bg
	bw = ar
	bx = as
	goto f
bO:
	if aj == 0 {
		ed = b4
		bg = be
		goto p
	}
	b5 = b4
	bj = be
	goto e
bQ:
	if eb != 0 {
		goto bR
	}
	ed = bf
	bg = ec
	goto p
U:
	gA = 0
	m.StepsLeft = b - 1
	jI = Fn3013(m, h, e, gA, gA)
	a = m.M
	b = m.StepsLeft
	gB = 1
	jJ = m.G1
	if jJ == gB {
		z = d
		A = i
		B = ek
		C = el
		D = b7
		E = e
		F = b8
		G = bk
		H = c
		I = f
		J = b9
		K = v
		L = t
		N = g
		O = h
		P = at
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = gB
		goto a
	}
	y = jI
	goto V
W:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	ca = jL
	goto X
Y:
	if ca != 0 {
		am = ca
		aa = b7
		x = b8
		ab = bk
		ac = b9
		ad = at
		goto c
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fg
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(g))) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	jO = 1
	*(*uint8)(unsafe.Add(a, uint32(em)+87)) = uint8(jO)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gC
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 524417
	jP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jP
	bl = em
	aH = c + 48
	aI = jN
	ak = gC
	goto Z
aa:
	m.StepsLeft = b - 1
	jR = Fn3003(m, aH, y)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		z = d
		A = i
		B = y
		C = bl
		D = aH
		E = e
		F = aI
		G = bk
		H = c
		I = f
		J = ak
		K = v
		L = t
		N = g
		O = h
		P = at
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 2
		goto a
	}
	bm = jR
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(bl)+87)) = uint8(aI)
	goto ad
ae:
	if bm != 0 {
		cf = bl
		cg = aH
		en = aI
		ch = bm
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ak)))
	jV = base.B2i32(gD <= 0)
	if gD <= 0 {
		cf = jV
		cg = aH
		en = aI
		ch = bm
		goto i
	}
	gE = ak + 8
	gF = 1
	goto af
ah:
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cc = jX
	goto ai
aj:
	m.StepsLeft = b - 1
	jZ = Fn3226(m, 0, cc, y, -1)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		z = d
		A = i
		B = y
		C = aJ
		D = cc
		E = e
		F = az
		G = cb
		H = c
		I = f
		J = ak
		K = v
		L = t
		N = g
		O = h
		P = at
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 3
		goto a
	}
	cd = jZ
	goto ak
al:
	j2 = base.B2i32(uint32(cd) < 2)
	if uint32(cd) < 2 {
		gO = aJ
		eo = j2
		Y = az
		ep = cb
		goto ao
	}
	gH = aJ + 16
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	gI = base.B2i32(az < ce)
	gJ = az + 1
	if az < ce {
		aJ = gH
		gG = ce
		az = gJ
		cb = gI
		goto ag
	}
	gK = gH
	gL = ce
	gM = gJ
	gN = gI
	goto am
an:
	am = cf
	aa = cg
	x = 0
	ab = ch
	ac = ak
	ad = at
	goto c
ap:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	j5 = base.B2i32(uint32(gP) < 2)
	if uint32(gP) < 2 {
		am = j5
		aa = eo
		x = Y
		ab = ep
		ac = ak
		ad = at
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	de = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(g))) = de
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	j7 = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+87)) = uint8(j7)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gQ
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j8
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c + 48
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+248))
	ka = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gR = j9 + ka
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 524417
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1439
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	gS = *(*int32)(unsafe.Add(a, uint32(ci)+140))
	al = ci
	cj = base.B2i32(gR <= gS)
	w = gQ
	Z = j6
	aK = gS
	goto aq
ar:
	if cj != 0 {
		gT = cj
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	bn = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn2254(m, d, 16971149, bn)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		z = d
		A = i
		B = y
		C = al
		D = bn
		E = e
		F = Y
		G = w
		H = c
		I = f
		J = Z
		K = v
		L = t
		N = g
		O = h
		P = aK
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 4
		goto a
	}
	goto au
av:
	*(*uint8)(unsafe.Add(a, uint32(al)+87)) = uint8(Z)
	am = al
	aa = bn
	x = Y
	ab = w
	ac = Z
	ad = aK
	goto c
ax:
	ck = gT
	goto ay
az:
	m.StepsLeft = b - 1
	kh = Fn2409(m, ck, e)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		z = d
		A = i
		B = y
		C = al
		D = ck
		E = e
		F = Y
		G = w
		H = c
		I = f
		J = Z
		K = v
		L = t
		N = g
		O = h
		P = aK
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 5
		goto a
	}
	gU = kh
	goto aA
aB:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kk = *(*int32)(unsafe.Add(a, uint32(eq)+248))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(eq)+248)) = kk - kl
	km = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bo = km & 32784
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bo | kn
	ko = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gV = 0
	bp = base.B2i32(ko <= gV)
	if bp == gV {
		goto bT
	}
	gW = *(*int32)(unsafe.Add(a, uint32(eq)+40))
	*(*uint8)(unsafe.Add(a, uint32(al)+87)) = uint8(Z)
	kp = base.B2i32(0 < gW)
	if 0 < gW {
		am = kp
		aa = bp
		x = Y
		ab = w
		ac = Z
		ad = bo
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	kq = base.B2i32(gX <= 0)
	if gX <= 0 {
		am = kq
		aa = bp
		x = Y
		ab = w
		ac = Z
		ad = bo
		goto c
	}
	gY = w + 8
	gZ = bp
	g0 = 0
	cl = bo
	goto aC
bT:
	*(*uint8)(unsafe.Add(a, uint32(al)+87)) = uint8(Z)
	am = al
	aa = bp
	x = Y
	ab = w
	ac = Z
	ad = bo
	goto c
aE:
	ks = *(*int32)(unsafe.Add(a, uint32(aL)))
	cm = ks
	goto aF
aG:
	m.StepsLeft = b - 1
	ku = Fn3226(m, 0, cm, e, -1)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		z = d
		A = i
		B = y
		C = aL
		D = cm
		E = e
		F = Y
		G = w
		H = c
		I = f
		J = bq
		K = v
		L = t
		N = g
		O = h
		P = cl
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 6
		goto a
	}
	cn = ku
	goto aH
aI:
	kx = base.B2i32(uint32(cn) < 2)
	if uint32(cn) < 2 {
		am = aL
		aa = kx
		x = Y
		ab = w
		ac = bq
		ad = cl
		goto c
	}
	g2 = aL + 16
	co = bq + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(w)))
	g4 = base.B2i32(co < g3)
	if co < g3 {
		aL = g2
		g1 = g4
		bq = co
		goto aD
	}
	g5 = g2
	g6 = g4
	g7 = co
	goto aJ
aK:
	cp = am
	goto aL
aM:
	g8 = ky
	goto aN
aO:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(s == 7) != 0 {
		goto bU
	}
bV:
	goto aP
bU:
	m.StepsLeft = b - 1
	Fn2186(m, h, y)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		z = d
		A = i
		B = y
		C = cp
		D = aa
		E = e
		F = x
		G = ab
		H = c
		I = f
		J = ac
		K = v
		L = t
		N = g
		O = h
		P = ad
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 7
		goto a
	}
	goto bV
aQ:
	g9 = 1
	ha = base.B2i32(x <= 0)
	if x <= 0 {
		aN = d
		cR = i
		hp = ha
		aO = aa
		hq = e
		aP = x
		aQ = ab
		aR = c
		eH = f
		aS = ac
		aT = s
		aU = v
		aA = t
		aV = g
		aW = h
		aX = ad
		aY = n
		eI = o
		aZ = u
		a0 = p
		a1 = q
		aB = g9
		goto a7
	}
	hb = g9
	hc = ha
	goto aR
aS:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	he = base.B2i32(1 < uint32(hd))
	if 1 < uint32(hd) {
		ez = br
		eA = he
		eB = bs
		eC = bt
		eD = bu
		eE = bv
		eF = bw
		eG = bx
		goto j
	}
	hf = he
	goto aT
aV:
	m.StepsLeft = b - 1
	kF = Fn2210(m, h, 52)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		z = d
		A = cr
		B = er
		C = es
		D = cs
		E = e
		F = aM
		G = et
		H = c
		I = f
		J = ct
		K = v
		L = t
		N = g
		O = h
		P = cu
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 8
		goto a
	}
	r = kF
	goto aW
aX:
	if r == 0 {
		goto bW
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(r))) = a2
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a2
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = hg
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aM
	kI = 65535
	*(*uint16)(unsafe.Add(a, uint32(r)+34)) = uint16(kI)
	kJ = 156
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(kJ)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	hh = base.B2i32(e != eu)
	if hh == hg {
		goto bX
	}
	cv = eu
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	kK = base.B2i32(hi == 114)
	if hi == 114 {
		cv = ev
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = r
	hj = ev
	hk = cv
	hl = kK
bZ:
	ew = hj
	ex = hk
	ey = hl
	goto aY
bW:
	ae = 1
	af = c
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	hj = eu
	hk = hh
	hl = cs
	goto bZ
aZ:
	m.StepsLeft = b - 1
	Fn2186(m, h, e)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		z = d
		A = cr
		B = ew
		C = ex
		D = ey
		E = e
		F = aM
		G = r
		H = c
		I = f
		J = ct
		K = v
		L = t
		N = g
		O = h
		P = cu
		Q = n
		R = o
		S = u
		T = p
		U = q
		V = 9
		goto a
	}
	goto a0
a1:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(aM)
	goto a2
a3:
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+9)))
	hm = kP | 4
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(hm)
	hn = hm
	goto a4
a5:
	ho = cy
	goto a6
a8:
	hr = eH + 16
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	cT = eI + 1
	hs = base.B2i32(cT < cS)
	if cT < cS {
		d = aN
		W = cR
		dV = aB
		bW = hs
		aD = aO
		dW = cS
		a8 = aP
		X = aQ
		c = aR
		f = hr
		ag = aS
		s = aT
		ga = aU
		t = aA
		g = aV
		h = aW
		ah = aX
		n = aY
		o = cT
		u = aZ
		p = a0
		q = a1
		goto I
	}
	ht = hs
	bz = cS
	bA = hr
	bB = cT
	goto a9
ba:
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+48))
	eJ = base.B2i32(bC == 0)
	if bC == 0 {
		bD = aN
		eN = bC
		eO = aB
		eP = eJ
		cW = aO
		aC = bz
		eQ = aP
		cX = aQ
		an = aR
		cY = bA
		cZ = aS
		c0 = aT
		c1 = aU
		bE = aA
		c2 = aV
		c3 = aW
		c4 = aX
		c5 = aY
		c6 = bB
		c7 = aZ
		c8 = a0
		c9 = a1
		goto k
	}
	if aB != 0 {
		fK = aN
		dQ = bC
		fL = aB
		fM = eJ
		fN = aO
		dR = bz
		fO = aP
		fP = aQ
		dS = aR
		fQ = bA
		fR = aS
		fS = aT
		fT = aU
		fU = aA
		fV = aV
		fW = aW
		fX = aX
		fY = aY
		fZ = bB
		dT = aZ
		f0 = a0
		f1 = a1
		goto F
	}
	bD = aN
	eN = bC
	eO = aB
	eP = eJ
	cW = aO
	aC = bz
	eQ = aP
	cX = aQ
	an = aR
	cY = bA
	cZ = aS
	c0 = aT
	c1 = aU
	bE = aA
	c2 = aV
	c3 = aW
	c4 = aX
	c5 = aY
	c6 = bB
	c7 = aZ
	c8 = a0
	c9 = a1
	goto k
bc:
	if eK&1073741824 != 0 {
		ae = cU
		af = cV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+68)) = eL
	ae = cU
	af = cV
	goto b
bd:
	hL = 0
	hM = base.B2i32(hL < aC)
	if hM != hL {
		hN = hM
		hO = bE + 17
		hP = 0
		goto be
	}
	ae = 0
	af = an
	goto b
bg:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	da = kW & 4
	goto bh
bi:
	if da != 0 {
		hT = da
		hU = eR
		goto bm
	}
	hR = 1
	hS = bG + hR
	*(*int32)(unsafe.Add(a, uint32(an))) = hS
	eS = hS
	db = hR
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn2254(m, bD, 16796203, an)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		z = bD
		A = eS
		B = db
		C = bF
		D = cW
		E = aC
		F = bG
		G = cX
		H = an
		I = cY
		J = cZ
		K = c1
		L = bE
		N = c2
		O = c3
		P = c4
		Q = c5
		R = c6
		S = c7
		T = c8
		U = c9
		V = 10
		goto a
	}
	goto bl
bn:
	hV = bF + 16
	hW = 0
	dc = bG + 1
	hX = base.B2i32(dc != aC)
	if dc != aC {
		hQ = hX
		eR = hW
		bF = hV
		bG = dc
		goto bf
	}
	hY = hX
	eT = hW
	hZ = hV
	h0 = dc
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bH)+48)) = dd
	dy = eU
	bT = bH
	fG = bH
	dz = dd
	dA = eV
	dB = eW
	dC = eX
	dD = eY
	a7 = eZ
	dE = e0
	dF = e1
	dG = e2
	dH = e3
	bU = e4
	dI = e5
	dJ = e6
	dK = e7
	dL = e8
	dM = e9
	dN = fa
	dO = fb
	dP = fc
	goto A
bs:
	m.StepsLeft = b - 1
	Fn2254(m, fd, 16872942, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		z = fd
		A = h2
		B = fe
		C = h3
		D = h4
		E = h5
		F = h6
		G = h7
		H = ff
		I = h8
		J = h9
		K = ib
		L = ic
		N = id
		O = ie
		P = ig
		Q = ih
		R = ii
		S = ij
		T = ik
		U = il
		V = 11
		goto a
	}
	goto bt
bu:
	im = fe
	goto bv
bw:
	m.G0 = af + 112
	m.StepsLeft = b
	return ae
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, gn, gp, gq, gr, gs, x, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, aj, cs, ct, a0, cu, dX, dY, dZ, d0, C, d1 int32
	var aa, D, E, gH, gI, gJ, gK, gL, gM, gN, e, gO, gP, d2, d3, d4 int32
	var gQ, b, cv, gR, d5, gS, gT, gU, d6, cw, gV, gW, d7, cx, d8, cy int32
	var cz, d9, gX, a1, gY, gZ, ea, eb, V, d, f, a2, ak, ab, y, as int32
	var at, g0, ec, ed, g1, g2, g3, g4, g5, a3, g6, g7, g8, g9, cA, cB int32
	var a4, ee, ha, hb, hc, hd, he, hf, hg, ef, hh, hi, cC, cD, hj, eg int32
	var hk, hl, hm, hn, ho, hp, hq, hr, a5, hs, ht, hu, hv, hw, a6, hx int32
	var cE, hy, hz, hA, eh, hB, a7, ei, ej, hC, au, a8, cF, av, aw, hD int32
	var ax, hE, hF, hG, hH, hI, hJ, a9, hK, hL, hM, ac, cG, ba, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, ek, hW, hX, ay, hY, el, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, bb, h8, h9, ia, em, ib, ic, cH, id, ie int32
	var cI, ig, en, eo, ep, eq, bc, ih, ii, az, bd, ij, er, ik, il, im int32
	var in, io, be, ip, iq, ir, is, cJ, cK, bf, es, it, iu, iv, iw, ix int32
	var iy, iz, et, iA, iB, cL, cM, iC, eu, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, bg, iL, iM, iN, iO, iP, ev, ew, cN, ex, iQ, ey, ez, iR, cO int32
	var aA, u, aB, t, A, iS, aC, iT, eA, iU, iV, iW, iX, iY, bh, iZ int32
	var i0, i1, ad, cP, bi, i2, i3, i4, i5, i6, i7, i8, i9, ja, eB, jb int32
	var jc, aD, jd, eC, je, jf, jg, jh, ji, jj, jk, jl, jm, bj, jn, jo int32
	var jp, jq, jr, cQ, js, eD, eE, jt, eF, eG, eH, cR, ju, bk, jv, jw int32
	var eI, jx, jy, jz, cS, eJ, bl, aE, aF, jA, eK, jB, jC, jD, jE, jF int32
	var bm, jG, jH, jI, jJ, cT, cU, bn, eL, jK, jL, jM, jN, jO, jP, jQ int32
	var eM, jR, jS, cV, cW, jT, eN, jU, jV, jW, jX, jY, jZ, j0, j1, bo int32
	var j2, j3, j4, j5, j6, j7, eO, eP, al, eQ, am, eR, eS, eT, j8, j9 int32
	var eU, ka, kb, kc, cX, eV, eW, kd, bp, cY, aG, an, ke, aH, kf, kg int32
	var kh, ki, kj, kk, bq, kl, km, kn, ae, cZ, br, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, eX, kx, ky, aI, kz, eY, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, bs, kJ, kK, kL, kM, kN, c0, kO, kP, c1, kQ, eZ, e0 int32
	var e1, e2, bt, kR, e3, bu, aJ, kS, e4, kT, kU, kV, kW, kX, bv, kY int32
	var kZ, k0, k1, c2, c3, bw, e5, k2, k3, k4, k5, k6, k7, k8, e6, k9 int32
	var la, c4, c5, lb, e7, lc, ld, le, lf, lg, lh, li, lj, bx, lk, ll int32
	var lm, ln, lo, e8, by, e9, fa, fb, fc, c6, c7, c8, W, X, Y, lp int32
	var fd, c9, bz, ao, lq, lr, bA, bB, ls, lt, lu, lv, fe, ff, da, db int32
	var bC, lw, bD, lx, ly, bE, bF, lz, lA, fg, fh, lB, fi, fj, lC, dc int32
	var ap, aq, lD, aK, lE, lF, lG, lH, lI, lJ, bG, lK, lL, lM, af, dd int32
	var bH, lN, lO, lP, lQ, lR, lS, lT, lU, lV, fk, lW, lX, aL, lY, fl int32
	var lZ, l5, l6, l7, l8, l9, ma, mb, mc, bI, md, me, mf, mg, mh, de int32
	var mi, mj, fm, mk, F, fn, bJ, aM, P, Q, R, S, T, ml, bK, mm int32
	var mn, bL, ag, mo, fo, mp, mq, mr, ms, mt, bM, mu, mv, mw, mx, df int32
	var dg, bN, fp, my, mz, mA, mB, mC, mD, mE, fq, mF, mG, dh, di, mH int32
	var fr, mI, mJ, mK, mL, mM, mN, mO, mP, bO, mQ, mR, mS, mT, mU, bP int32
	var bQ, mV, bR, mW, aN, aO, mX, fs, mY, mZ, m0, m1, m2, bS, m3, m4 int32
	var m5, m6, dj, dk, bT, ft, m7, m8, m9, na, nb, nc, nd, fu, ne, nf int32
	var dl, dm, ng, fv, nh, ni, nj, nk, nl, nm, nn, no, bU, np, nq, nr int32
	var ns, nt, dn, fw, nu, fx, fy, fz, fA, do, dp, ar, nv, aP, aQ, nw int32
	var fB, nx, ny, nz, nA, nB, bV, nC, nD, nE, nF, dq, dr, bW, fC, nG int32
	var nH, nI, nJ, nK, nL, nM, fD, nN, nO, ds, dt, nP, fE, nQ, nR, nS int32
	var nT, nU, nV, nW, nX, bX, nY, nZ, n0, n1, n2, aR, bY, aS, bZ, n3 int32
	var n4, fF, fG, n5, du, aT, b0, n6, aU, n7, n8, n9, oa, ob, oc, b1 int32
	var od, oe, of, ah, dv, b2, og, oh, oi, oj, ok, ol, om, on, oo, fH int32
	var op, oq, aV, or, fI, os, ot, ou, ov, ow, ox, oy, oz, oA, b3, oB int32
	var oC, oD, oE, oF, dw, oG, fJ, b4, fK, fL, fM, fN, oH, oI, fO, oJ int32
	var fP, b5, b6, b7, dx, oK, fQ, oL, oM, oN, oO, oP, b8, oQ, oR, oS int32
	var oT, dy, dz, b9, fR, oU, oV, oW, oX, oY, oZ, o0, fS, o1, o2, dA int32
	var dB, o3, fT, o4, o5, o6, o7, o8, o9, pa, pb, ca, pc, pd, pe, pf int32
	var ai, G, H, v, I, J, K, L, N, pg, ph, cb, pi, cc, pj, dC int32
	var pk, pl, pm, pn, po, cd, pp, pq, pr, ps, dD, dE, ce, fU, pt, pu int32
	var pv, pw, px, py, pz, fV, pA, pB, dF, dG, pC, fW, pD, pE, pF, pG int32
	var pH, pI, pJ, pK, cf, pL, pM, pN, pO, fX, pP, fY, w, cg, pQ, U int32
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, ch, p3, p4, ci int32
	var p5, p6, p7, dH, p8, p9, qa, qb, qc, fZ, f0, f1, dI, qd, qe, cj int32
	var qf, qg, aW, aX, aY, qh, qi, f2, ck, dJ, qj, qk, dK, f3, ql, qm int32
	var f4, cl, qn, dL, qo, qp, qq, qr, qs, cm, qt, qu, qv, B, f5, f6 int32
	var qw, qx, qy, qz, qA, qB, qC, cn, qD, f7, aZ, co, qE, f8, qF, f9 int32
	var qG, qH, dM, qI, dN, qJ, qK, ga, qL, gb, Z, qM, qN, qO, gc, qP int32
	var qQ, qR, qS, qT, gd, ge, qU, qV, qW, dO, dP, qX, qY, qZ, q0, q1 int32
	var q2, cp, q3, q4, q5, dQ, q6, dR, q7, cq, q8, q9, gf, gg, ra, rb int32
	var g, h, i, j, k, l, n, o, p, q, r, s, rc, rd, re, rf int32
	var rg, rh, z, ri, rj, rk int32
	var rl, gh, dS, rm, gi, dT, rn, gj, dU, ro, gk, dV, rp, gl, dW, rq int64
	var rr, rs, rt, gm, ru, cr int64
	_, _ = p9, qb
	O = 0
	gn = m.G1
	if gn == 2 {
		goto D
	}
	aj = l0
	cs = l1
	ct = l2
	a0 = l3
	cu = l4
	dX = O
	dY = O
	dZ = O
	d0 = O
	C = O
	d1 = O
	aa = O
	D = O
	E = O
E:
	gH = m.G1
	if gH == 2 {
		goto F
	}
	e = O
G:
	gO = m.G1
	if gO == 0 {
		goto H
	}
	b = dX
	cv = dY
I:
	gR = m.G1
	if gR == 0 {
		goto J
	}
	V = aj
	d = cs
	f = ct
	a2 = a0
	ak = cu
	ab = cv
	y = dZ
	as = d0
	at = d1
K:
	g0 = m.G1
	ec = 0
	if base.B2i32(g0 == ec)|base.B2i32(e == ec) != 0 {
		goto L
	}
M:
	hw = m.G1
	if hw != 0 {
		goto N
	}
	a6 = V & 1280
O:
	hx = m.G1
	if hx == 0 {
		goto P
	}
	au = V
	a8 = a6
	cF = ak
	av = ab
	aw = as
Q:
	hD = m.G1
	if hD == 0 {
		goto R
	}
	ax = cF
S:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
U:
	ic = m.G1
	if ic == 0 {
		eq = ax
		bc = av
		goto V
	}
	cH = ax
W:
	id = m.G1
	if id == 0 {
		goto X
	}
	eo = cH
	ep = av
Y:
	eq = eo
	bc = ep
V:
	ih = m.G1
	if ih == 0 {
		goto Z
	}
	az = a8
	bd = eq
aa:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 2) != 0 {
		goto ab
	}
ac:
	iP = m.G1
	if iP == 0 {
		goto ad
	}
	cO = au
	aA = az
	u = bd
	aB = bc
	t = aw
	A = aa
ae:
	iS = m.G1
	if iS == 0 {
		goto af
	}
	aC = cO
ag:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	jr = m.G1
	if jr == 0 {
		eH = aC
		cR = aA
		goto aj
	}
	cQ = aC
ak:
	js = m.G1
	if js == 0 {
		goto al
	}
	eF = cQ
	eG = aA
am:
	eH = eF
	cR = eG
aj:
	ju = m.G1
	if ju != 0 {
		goto an
	}
	bk = base.B2i32(t == 0)
ao:
	jv = m.G1
	if jv == 0 {
		goto ap
	}
	bl = bk
	aE = cR
	aF = aB
aq:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 4) != 0 {
		goto ar
	}
as:
	j6 = m.G1
	if j6 == 0 {
		goto at
	}
	eO = bl
	eP = aF
au:
	al = eO
	eQ = aE
	am = eP
	eR = C
	eS = D
	eT = E
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = m.G1
	if j8 == 0 {
		goto aw
	}
	bp = eQ
	cY = eR
	aG = eS
	an = eT
ax:
	ke = m.G1
	if ke == 0 {
		goto ay
	}
	aH = cY
az:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 5) != 0 {
		goto aA
	}
aB:
	kN = m.G1
	if kN == 0 {
		e2 = aH
		bt = aG
		goto aC
	}
	c0 = aH
aD:
	kO = m.G1
	if kO == 0 {
		goto aE
	}
	e0 = c0
	e1 = aG
aF:
	e2 = e0
	bt = e1
aC:
	kR = m.G1
	if kR == 0 {
		goto aG
	}
	bu = bp
	aJ = e2
aH:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 6) != 0 {
		goto aI
	}
aJ:
	lo = m.G1
	if lo == 0 {
		goto aK
	}
	fa = al
	fb = bu
	fc = am
aL:
	c6 = fa
	c7 = fb
	c8 = fc
	W = aJ
	X = bt
	Y = an
i:
	lp = m.G1
	if lp == 0 {
		goto aM
	}
	c9 = c6
	bz = c7
	ao = c8
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
	bA = c9
	bB = bz
aP:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(e == 7) != 0 {
		goto aQ
	}
aR:
	lu = m.G1
	if lu == 0 {
		goto aS
	}
	fe = bA
	ff = ao
aT:
	da = fe
	db = bB
	bC = ff
aU:
	lw = m.G1
	if lw != 0 {
		goto aV
	}
	bD = base.B2i32(da&16 == 0)
aW:
	lx = m.G1
	if lx == 0 {
		goto aX
	}
	bE = bD
	bF = db
aY:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(e == 8) != 0 {
		goto aZ
	}
a0:
	fg = bE
	fh = bF
a1:
	lB = m.G1
	if lB == 0 {
		goto a2
	}
	dc = fg
	ap = fh
	aq = bC
a3:
	lD = m.G1
	if lD == 0 {
		goto a4
	}
	aK = dc
a5:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 9) != 0 {
		goto a6
	}
a7:
	mh = m.G1
	if mh == 0 {
		ai = aK
		G = ap
		H = u
		v = aq
		I = t
		J = W
		K = A
		L = X
		N = Y
		goto b
	}
	de = aK
a8:
	mi = m.G1
	if mi == 0 {
		goto a9
	}
	F = de
	fn = ap
	bJ = u
	aM = aq
	P = t
	Q = W
	R = A
	S = X
	T = Y
ba:
	ml = m.G1
	if ml != 0 {
		goto bb
	}
	bK = base.B2i32(F&256 == 0)
bc:
	mm = m.G1
	if mm == 0 {
		goto bd
	}
	bL = bK
	ag = bJ
be:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(e == 10) != 0 {
		goto bf
	}
bg:
	mU = m.G1
	if mU == 0 {
		goto bh
	}
	bP = bL
	bQ = aM
bi:
	mV = m.G1
	if mV == 0 {
		goto bj
	}
	bR = bP
bk:
	mW = m.G1
	if mW == 0 {
		goto bl
	}
	aN = F
	aO = bR
bm:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 11) != 0 {
		goto bn
	}
bo:
	nt = m.G1
	if nt == 0 {
		goto bp
	}
	dn = aN
	fw = aO
bq:
	nu = m.G1
	if nu == 0 {
		goto br
	}
	fz = dn
	fA = bQ
bs:
	do = fz
	dp = fw
	ar = fA
j:
	nv = m.G1
	if nv == 0 {
		goto bt
	}
	aP = do
	aQ = dp
bu:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 12) != 0 {
		goto bv
	}
bw:
	n2 = m.G1
	if n2 == 0 {
		ai = aP
		G = aQ
		H = ag
		v = ar
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	aR = aP
	bY = aQ
	aS = ag
	bZ = ar
k:
	n3 = m.G1
	if n3 == 0 {
		goto bx
	}
	du = aR
	aT = bY
	b0 = bZ
by:
	n6 = m.G1
	if n6 == 0 {
		goto bz
	}
	aU = du
bA:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 13) != 0 {
		goto bB
	}
bC:
	oF = m.G1
	if oF == 0 {
		fM = aU
		fN = aT
		goto bD
	}
	dw = aU
bE:
	oG = m.G1
	if oG == 0 {
		goto bF
	}
	fK = dw
	fL = aT
bG:
	fM = fK
	fN = fL
bD:
	oH = m.G1
	if oH == 0 {
		goto bH
	}
	b5 = fM
	b6 = fN
	b7 = aS
	dx = b0
bI:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(e == 14) != 0 {
		goto bJ
	}
bK:
	ai = b5
	G = b6
	H = b7
	v = dx
	I = P
	J = Q
	K = R
	L = S
	N = T
b:
	pg = m.G1
	if pg == 0 {
		goto bL
	}
	cb = ai
bM:
	pi = m.G1
	if pi == 0 {
		goto bN
	}
	cc = cb
bO:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 15) != 0 {
		goto bP
	}
bQ:
	fX = cc
bR:
	pP = m.G1
	if pP == 0 {
		goto bS
	}
	w = fX
	cg = f
bT:
	pQ = m.G1
	if pQ == 0 {
		goto bU
	}
	U = cg
bV:
	pR = m.G1
	if pR == 0 {
		goto bW
	}
bX:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(e == 16) != 0 {
		goto bY
	}
bZ:
	p0 = m.G1
	if p0 == 0 {
		aW = d
		aX = U
		aY = v
		goto c
	}
l:
	p1 = m.G1
	if p1 == 0 {
		goto b0
	}
	ch = d
b1:
	p3 = m.G1
	if p3 == 0 {
		goto b2
	}
	ci = ch
b3:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(e == 17) != 0 {
		goto b4
	}
	dH = v
b5:
	p8 = m.G1
	if p8 == 0 {
		goto b6
	}
	f0 = ci
b7:
	f1 = f0
	dI = dH
b8:
	qd = m.G1
	if qd == 0 {
		goto b9
	}
	cj = f1
ca:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 18) != 0 {
		goto cb
	}
cc:
	aW = cj
	aX = U
	aY = dI
c:
	qh = m.G1
	if qh == 0 {
		goto cd
	}
	ck = w
	dJ = aW
ce:
	qj = m.G1
	if qj == 0 {
		goto cf
	}
	cl = ck
cg:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 19) != 0 {
		goto ch
	}
	dR = cl
ci:
	q7 = m.G1
	if q7 == 0 {
		gg = dR
		goto cj
	}
	cq = dR
d:
	q8 = m.G1
	if q8 == 0 {
		goto ck
	}
	gf = cq
cl:
	gg = gf
cj:
	ra = m.G1
	if ra == 0 {
		goto cm
	}
e:
	rb = m.G1
	if rb == 0 {
		goto cn
	}
co:
	m.StepsLeft = c
	return
D:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 56
	gs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	gu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(x)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(x)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(x)+48))
	gF = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aj = gt
	cs = gG
	ct = gu
	a0 = gv
	cu = gw
	dX = gx
	dY = gy
	dZ = gz
	d0 = gA
	C = gB
	d1 = gC
	aa = gD
	D = gE
	E = gF
	goto E
a:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = s
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = r
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 56
	m.StepsLeft = c
	return
F:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	e = gN
	goto G
H:
	gP = m.G0
	d2 = gP - 256
	m.G0 = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	if d3 != 0 {
		goto cp
	}
	d4 = aj
cq:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+241)))
	b = d2
	cv = base.B2i32(gQ != 2)
	goto I
cp:
	d4 = d3
	goto cq
J:
	if cv != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(d5)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+83)))
	if gT == 0 {
		goto cr
	}
	d6 = 20091496
cs:
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if gV != 0 {
		goto e
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+68)))
	d7 = 48
	cx = ct + gW*d7 + 8
	d8 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	d9 = cz & d7
	if d9 != 0 {
		a1 = d8
		goto m
	}
	if cz&1024 == 0 {
		goto ct
	}
cu:
	a1 = base.B2i32(cu&3 != 0)
m:
	gY = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+15)))
	if a1 != 0 {
		goto cv
	}
	ea = 16926455
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if gZ&4 != 0 {
		goto cx
	}
	eb = 17014971
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	V = cz
	d = cw
	f = cx
	a2 = b + 232
	ak = b + 112
	ab = a1
	y = cy
	as = d9
	at = d6
	goto K
cr:
	gU = *(*int32)(unsafe.Add(a, uint32(d5)+104))
	d6 = gU + cs*20
	goto cs
ct:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+24)))
	if gX != 0 {
		a1 = d8
		goto m
	}
	goto cu
cv:
	ea = 16928666
	goto cw
cx:
	eb = 16919183
	goto cy
L:
	ed = 0
	g1 = m.G1
	if g1 == 2 {
		goto cz
	}
	cA = a2
	cB = 16812061
	a4 = ak
	ee = ed
cA:
	ha = m.G1
	if ha == 2 {
		goto cB
	}
	ef = ed
cC:
	hh = m.G1
	if hh == 0 {
		goto cD
	}
	cD = ee
cE:
	hj = m.G1
	eg = 0
	if base.B2i32(hj == eg)|base.B2i32(ef == eg) != 0 {
		goto cF
	}
cG:
	hl = m.G1
	if hl == 0 {
		goto cH
	}
n:
	hv = m.G1
	if hv == 1 {
		g = V
		h = d
		i = f
		j = a2
		k = ak
		l = ab
		n = as
		o = C
		p = aa
		q = D
		r = E
		s = 0
		goto a
	}
	goto M
cz:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 16
	g5 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g7 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cA = g6
	cB = g7
	a4 = g8
	ee = g9
	goto cA
cI:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cA
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cD
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 16
	goto n
cB:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ef = hg
	goto cC
cD:
	hi = m.G0
	cC = hi - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = a4
	cD = cC
	goto cE
cF:
	m.StepsLeft = c - 1
	Fn2199(m, cA, cB, a4)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cI
	}
	goto cG
cH:
	m.G0 = cD + 16
	goto n
N:
	a6 = a2
	goto O
P:
	if a6 != 0 {
		F = V
		fn = a6
		bJ = ak
		aM = ab
		P = as
		Q = C
		R = aa
		S = D
		T = E
		goto ba
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+28)))
	if hz&128 != 0 {
		goto cJ
	}
cK:
	if V&131072 != 0 {
		a7 = 16915556
		goto f
	}
	if V&16384 != 0 {
		a7 = 16915589
		goto f
	}
	if V&67108928 != 0 {
		goto cL
	}
	eh = 16815223
cM:
	a7 = eh
f:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ej = ei + 7
	hC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	au = a7
	a8 = cE
	cF = ej
	av = ei
	aw = base.B2i32(uint32(ej) < uint32(hC))
	goto Q
cN:
	hB = base.B2i32(ab == 0)
	if ab == 0 {
		ai = hB
		G = cE
		H = ak
		v = ab
		I = as
		J = C
		K = aa
		L = D
		N = E
		goto b
	}
	a7 = 16915103
	goto f
cJ:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+55)))
	if hA&3 == 2 {
		goto cN
	}
	goto cK
cL:
	eh = 16815214
	goto cM
R:
	if aw != 0 {
		cH = cF
		goto W
	}
	ax = b + 232
	goto S
T:
	hF = m.G1
	if hF == 2 {
		goto cO
	}
	ac = ax
	cG = 16989716
	ba = 7
	gh = 0
cP:
	hN = m.G1
	if hN != 0 {
		goto cQ
	}
	dS = base.I64_extend_i32_s(ba)
cR:
	hO = m.G1
	hP = m.G1
	if hP == 2 {
		goto cS
	}
	ek = 0
cT:
	if base.B2i32(hO == 0)|base.B2i32(ek == 0) != 0 {
		goto cU
	}
	ay = ba
cV:
	hY = m.G1
	el = 0
	if base.B2i32(hY == el)&base.B2i32(el < ay) != 0 {
		goto cW
	}
o:
	em = 1
	ib = m.G1
	if ib == em {
		g = au
		h = d
		i = f
		j = a8
		k = ax
		l = av
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = em
		goto a
	}
	goto U
cO:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 20
	hJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	rl = *(*int64)(unsafe.Add(a, uint32(a9)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ac = hK
	cG = hM
	ba = hL
	gh = rl
	goto cP
cX:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(bb)+12)) = dS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 20
	goto o
cQ:
	dS = gh
	goto cR
cS:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	ek = hV
	goto cT
cU:
	m.StepsLeft = c - 1
	hW = Fn2204(m, ac, dS)
	a = m.M
	c = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cX
	}
	ay = hW
	goto cV
cW:
	if ay != 0 {
		goto cY
	}
cZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ay + h1
	goto o
cY:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	base.MemoryCopy(m, hZ+h0, cG, ay)
	goto cZ
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH
	ie = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cI = av + ie
	ig = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cI)+3)) = ig
	en = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(cI))) = en
	eo = en
	ep = cI
	goto Y
Z:
	ii = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii
	az = b + 232
	bd = b + 32
	goto aa
ab:
	er = 0
	ik = m.G1
	if ik == 2 {
		goto c0
	}
	cJ = az
	cK = au
	bf = bd
	es = er
c1:
	it = m.G1
	if it == 2 {
		goto c2
	}
	et = er
c3:
	iA = m.G1
	if iA == 0 {
		goto c4
	}
	cM = es
c5:
	iC = m.G1
	eu = 0
	if base.B2i32(iC == eu)|base.B2i32(et == eu) != 0 {
		goto c6
	}
c7:
	iE = m.G1
	if iE == 0 {
		goto c8
	}
p:
	iO = m.G1
	if iO == 1 {
		g = au
		h = d
		i = f
		j = az
		k = bd
		l = bc
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = 2
		goto a
	}
	goto ac
c0:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 16
	io = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	iq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(be)+8))
	is = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cJ = ip
	cK = iq
	bf = ir
	es = is
	goto c1
c9:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cM
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	goto p
c2:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	et = iz
	goto c3
c4:
	iB = m.G0
	cL = iB - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bf
	cM = cL
	goto c5
c6:
	m.StepsLeft = c - 1
	Fn2199(m, cJ, cK, bf)
	a = m.M
	c = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto c9
	}
	goto c7
c8:
	m.G0 = cM + 16
	goto p
ad:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(y)+46)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	if cN == 0 {
		goto da
	}
db:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ez = ey + 2
	iR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cO = ey
	aA = base.B2i32(uint32(ez) < uint32(iR))
	u = ew
	aB = ez
	t = cN
	A = ev
	goto ae
da:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	iQ = base.B2i32(ex&48 == 0)
	if ex&48 == 0 {
		ai = iQ
		G = az
		H = ew
		v = bc
		I = cN
		J = C
		K = ev
		L = D
		N = E
		goto b
	}
	goto db
af:
	if aA != 0 {
		cQ = cO
		goto ak
	}
	aC = b + 232
	goto ag
ah:
	eA = 2
	iU = m.G1
	if iU == eA {
		goto dc
	}
	ad = aC
	cP = 16978005
	bi = eA
	gi = 0
dd:
	i2 = m.G1
	if i2 != 0 {
		goto de
	}
	dT = base.I64_extend_i32_s(bi)
df:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto dg
	}
	eB = 0
dh:
	if base.B2i32(i3 == 0)|base.B2i32(eB == 0) != 0 {
		goto di
	}
	aD = bi
dj:
	jd = m.G1
	eC = 0
	if base.B2i32(jd == eC)&base.B2i32(eC < aD) != 0 {
		goto dk
	}
q:
	jq = m.G1
	if jq == 1 {
		g = aC
		h = d
		i = f
		j = aA
		k = u
		l = aB
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 3
		goto a
	}
	goto ai
dc:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 20
	iY = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	i0 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bh)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ad = iZ
	cP = i1
	bi = i0
	gi = rm
	goto dd
dl:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = dT
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 20
	goto q
de:
	dT = gi
	goto df
dg:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eB = ja
	goto dh
di:
	m.StepsLeft = c - 1
	jb = Fn2204(m, ad, dT)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto dl
	}
	aD = jb
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	jg = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aD + jg
	goto q
dm:
	je = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	base.MemoryCopy(m, je+jf, cP, aD)
	goto dn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aB
	eD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eE = eD + cQ
	jt = 10272
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(jt)
	eF = eE
	eG = eD
	goto am
an:
	bk = eH
	goto ao
ap:
	if bk != 0 {
		c6 = bk
		c7 = cR
		c8 = aB
		W = C
		X = D
		Y = E
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	switch eI - 65534 {
	case 0:
		cS = 16942110
		goto r
	case 1:
		goto do
	default:
	}
	jx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+base.I32_extend16_s(eI)*12)))
	cS = jz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS
	if A != 0 {
		goto dp
	}
	eJ = 16941648
dq:
	bl = b + 232
	aE = eJ
	aF = b + 16
	goto aq
do:
	cS = 16895903
	goto r
dp:
	eJ = 16963570
	goto dq
ar:
	eK = 0
	jB = m.G1
	if jB == 2 {
		goto dr
	}
	cT = bl
	cU = aE
	bn = aF
	eL = eK
ds:
	jK = m.G1
	if jK == 2 {
		goto dt
	}
	eM = eK
du:
	jR = m.G1
	if jR == 0 {
		goto dv
	}
	cW = eL
dw:
	jT = m.G1
	eN = 0
	if base.B2i32(jT == eN)|base.B2i32(eM == eN) != 0 {
		goto dx
	}
dy:
	jV = m.G1
	if jV == 0 {
		goto dz
	}
s:
	j5 = m.G1
	if j5 == 1 {
		g = bl
		h = d
		i = f
		j = aE
		k = u
		l = aF
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 4
		goto a
	}
	goto as
dr:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)))
	jH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cT = jG
	cU = jH
	bn = jI
	eL = jJ
	goto ds
dA:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cW
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 16
	goto s
dt:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto du
dv:
	jS = m.G0
	cV = jS - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bn
	cW = cV
	goto dw
dx:
	m.StepsLeft = c - 1
	Fn2199(m, cT, cU, bn)
	a = m.M
	c = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto dA
	}
	goto dy
dz:
	m.G0 = cW + 16
	goto s
at:
	j7 = base.B2i32(t == 1)
	if t == 1 {
		c6 = j7
		c7 = aE
		c8 = aF
		W = C
		X = D
		Y = E
		goto i
	}
	eO = 2
	eP = 1
	goto au
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(j9+al))))
	switch eU - 65534 {
	case 0:
		cX = 16942110
		goto t
	case 1:
		goto dB
	default:
	}
	ka = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+base.I32_extend16_s(eU)*12)))
	cX = kc
t:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eW = eV + 5
	kd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bp = cX
	cY = eV
	aG = eW
	an = base.B2i32(uint32(eW) < uint32(kd))
	goto ax
dB:
	cX = 16895903
	goto t
ay:
	if an != 0 {
		c0 = cY
		goto aD
	}
	aH = b + 232
	goto az
aA:
	kg = m.G1
	if kg == 2 {
		goto dC
	}
	ae = aH
	cZ = 16989760
	br = 5
	gj = 0
dD:
	ko = m.G1
	if ko != 0 {
		goto dE
	}
	dU = base.I64_extend_i32_s(br)
dF:
	kp = m.G1
	kq = m.G1
	if kq == 2 {
		goto dG
	}
	eX = 0
dH:
	if base.B2i32(kp == 0)|base.B2i32(eX == 0) != 0 {
		goto dI
	}
	aI = br
dJ:
	kz = m.G1
	eY = 0
	if base.B2i32(kz == eY)&base.B2i32(eY < aI) != 0 {
		goto dK
	}
u:
	kM = m.G1
	if kM == 1 {
		g = al
		h = d
		i = f
		j = bp
		k = u
		l = am
		n = t
		o = aH
		p = A
		q = aG
		r = an
		s = 5
		goto a
	}
	goto aB
dC:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(bq)))
	km = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	rn = *(*int64)(unsafe.Add(a, uint32(bq)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = kl
	cZ = kn
	br = km
	gj = rn
	goto dD
dL:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = 0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(bs)+12)) = dU
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 20
	goto u
dE:
	dU = gj
	goto dF
dG:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eX = kw
	goto dH
dI:
	m.StepsLeft = c - 1
	kx = Fn2204(m, ae, dU)
	a = m.M
	c = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dL
	}
	aI = kx
	goto dJ
dK:
	if aI != 0 {
		goto dM
	}
dN:
	kC = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aI + kC
	goto u
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	base.MemoryCopy(m, kA+kB, cZ, aI)
	goto dN
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aG
	kP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c1 = kP + c0
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(c1)+4)) = uint8(kQ)
	eZ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ
	e0 = c1
	e1 = eZ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if uint32(am) < uint32(A) {
		goto dO
	}
	e3 = 16941648
dP:
	bu = b + 232
	aJ = e3
	goto aH
dO:
	e3 = 16963570
	goto dP
aI:
	e4 = 0
	kT = m.G1
	if kT == 2 {
		goto dQ
	}
	c2 = bu
	c3 = aJ
	bw = b
	e5 = e4
dR:
	k2 = m.G1
	if k2 == 2 {
		goto dS
	}
	e6 = e4
dT:
	k9 = m.G1
	if k9 == 0 {
		goto dU
	}
	c5 = e5
dV:
	lb = m.G1
	e7 = 0
	if base.B2i32(lb == e7)|base.B2i32(e6 == e7) != 0 {
		goto dW
	}
dX:
	ld = m.G1
	if ld == 0 {
		goto dY
	}
v:
	ln = m.G1
	if ln == 1 {
		g = al
		h = d
		i = f
		j = bu
		k = u
		l = am
		n = t
		o = aJ
		p = A
		q = bt
		r = an
		s = 6
		goto a
	}
	goto aJ
dQ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 16
	kX = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(bv)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c2 = kY
	c3 = kZ
	bw = k0
	e5 = k1
	goto dR
dZ:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = c5
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	goto v
dS:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	e6 = k8
	goto dT
dU:
	la = m.G0
	c4 = la - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = bw
	c5 = c4
	goto dV
dW:
	m.StepsLeft = c - 1
	Fn2199(m, c2, c3, bw)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dZ
	}
	goto dX
dY:
	m.G0 = c5 + 16
	goto v
aK:
	e8 = al + 2
	by = am + 1
	e9 = base.B2i32(t != by)
	if t != by {
		al = e8
		eQ = e9
		am = by
		eR = aJ
		eS = bt
		eT = an
		goto av
	}
	fa = e8
	fb = e9
	fc = by
	goto aL
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+40))
	c9 = fd
	bz = base.B2i32(fd&32 == 0)
	ao = t
	goto aN
aO:
	if bz != 0 {
		da = c9
		db = bz
		bC = ao
		goto aU
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+26)))
	bA = b + 232
	bB = lr
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn3377(m, bA, u, bB, ao, ao, 16943104)
	a = m.M
	c = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		g = bA
		h = d
		i = f
		j = bB
		k = u
		l = ao
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 7
		goto a
	}
	goto aR
aS:
	lv = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fe = lv
	ff = 1
	goto aT
aV:
	bD = da
	goto aW
aX:
	if bD != 0 {
		fg = bD
		fh = db
		goto a1
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	bE = b + 232
	bF = ly
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn3377(m, bE, u, bF, t, bC, 16944078)
	a = m.M
	c = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = bE
		h = d
		i = f
		j = bF
		k = u
		l = bC
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 8
		goto a
	}
	goto a0
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fj = fi + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dc = fi
	ap = base.B2i32(uint32(fj) < uint32(lC))
	aq = fj
	goto a3
a4:
	if ap != 0 {
		de = dc
		goto a8
	}
	aK = b + 232
	goto a5
a6:
	lF = m.G1
	if lF == 2 {
		goto d0
	}
	af = aK
	dd = 16977920
	bH = 1
	gk = 0
d1:
	lN = m.G1
	if lN != 0 {
		goto d2
	}
	dV = base.I64_extend_i32_s(bH)
d3:
	lO = m.G1
	lP = m.G1
	if lP == 2 {
		goto d4
	}
	fk = 0
d5:
	if base.B2i32(lO == 0)|base.B2i32(fk == 0) != 0 {
		goto d6
	}
	aL = bH
d7:
	lY = m.G1
	fl = 0
	if base.B2i32(lY == fl)&base.B2i32(fl < aL) != 0 {
		goto d8
	}
w:
	mg = m.G1
	if mg == 1 {
		g = aK
		h = d
		i = f
		j = ap
		k = u
		l = aq
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 9
		goto a
	}
	goto a7
d0:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 20
	lJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(bG)))
	lL = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ro = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	af = lK
	dd = lM
	bH = lL
	gk = ro
	goto d1
d9:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = dV
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 20
	goto w
d2:
	dV = gk
	goto d3
d4:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	fk = lV
	goto d5
d6:
	m.StepsLeft = c - 1
	lW = Fn2204(m, af, dV)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto d9
	}
	aL = lW
	goto d7
d8:
	if aL != 0 {
		goto ea
	}
eb:
	l6 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aL + l6
	goto w
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	base.MemoryCopy(m, lZ+l5, dd, aL)
	goto eb
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	mj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fm = mj + de
	mk = 41
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(mk)
	ai = fm
	G = ap
	H = u
	v = aq
	I = t
	J = W
	K = A
	L = X
	N = Y
	goto b
bb:
	bK = fn
	goto bc
bd:
	if bK != 0 {
		aR = F
		bY = bK
		aS = bJ
		bZ = aM
		goto k
	}
	mn = base.B2i32(F&15 == 0)
	if F&15 == 0 {
		aR = F
		bY = mn
		aS = bJ
		bZ = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16895903
	bL = b + 232
	ag = b + 96
	goto be
bf:
	fo = 0
	mp = m.G1
	if mp == 2 {
		goto ec
	}
	df = bL
	dg = 16812583
	bN = ag
	fp = fo
ed:
	my = m.G1
	if my == 2 {
		goto ee
	}
	fq = fo
ef:
	mF = m.G1
	if mF == 0 {
		goto eg
	}
	di = fp
eh:
	mH = m.G1
	fr = 0
	if base.B2i32(mH == fr)|base.B2i32(fq == fr) != 0 {
		goto ei
	}
ej:
	mJ = m.G1
	if mJ == 0 {
		goto ek
	}
x:
	mT = m.G1
	if mT == 1 {
		g = F
		h = d
		i = f
		j = bL
		k = ag
		l = aM
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 10
		goto a
	}
	goto bg
ec:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 16
	mt = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(bM)))
	mv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	df = mu
	dg = mv
	bN = mw
	fp = mx
	goto ed
el:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = df
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = di
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 16
	goto x
ee:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	fq = mE
	goto ef
eg:
	mG = m.G0
	dh = mG - 16
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bN
	di = dh
	goto eh
ei:
	m.StepsLeft = c - 1
	Fn2199(m, df, dg, bN)
	a = m.M
	c = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		goto el
	}
	goto ej
ek:
	m.G0 = di + 16
	goto x
bh:
	bP = F & 5
	bQ = 61
	goto bi
bj:
	if bP != 0 {
		do = F
		dp = bP
		ar = bQ
		goto j
	}
	bR = base.B2i32(P != 48)
	goto bk
bl:
	if bR != 0 {
		dn = F
		fw = bR
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16895903
	aN = b + 232
	aO = b + 80
	goto bm
bn:
	fs = 0
	mY = m.G1
	if mY == 2 {
		goto em
	}
	dj = aN
	dk = 16815337
	bT = aO
	ft = fs
en:
	m7 = m.G1
	if m7 == 2 {
		goto eo
	}
	fu = fs
ep:
	ne = m.G1
	if ne == 0 {
		goto eq
	}
	dm = ft
er:
	ng = m.G1
	fv = 0
	if base.B2i32(ng == fv)|base.B2i32(fu == fv) != 0 {
		goto es
	}
et:
	ni = m.G1
	if ni == 0 {
		goto eu
	}
y:
	ns = m.G1
	if ns == 1 {
		g = aN
		h = d
		i = f
		j = aO
		k = ag
		l = bQ
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 11
		goto a
	}
	goto bo
em:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 16
	m2 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	dj = m3
	dk = m4
	bT = m5
	ft = m6
	goto en
ev:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dj
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dm
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	goto y
eo:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fu = nd
	goto ep
eq:
	nf = m.G0
	dl = nf - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bT
	dm = dl
	goto er
es:
	m.StepsLeft = c - 1
	Fn2199(m, dj, dk, bT)
	a = m.M
	c = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ev
	}
	goto et
eu:
	m.G0 = dm + 16
	goto y
bp:
	do = aN
	dp = aO
	ar = 60
	goto j
br:
	fx = dn & 32
	if fx != 0 {
		goto ew
	}
	fy = 60
ex:
	fz = fx
	fA = fy
	goto bs
ew:
	fy = 62
	goto ex
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = b + 232
	aQ = b - -64
	goto bu
bv:
	fB = 0
	nx = m.G1
	if nx == 2 {
		goto ey
	}
	dq = aP
	dr = 16972482
	bW = aQ
	fC = fB
ez:
	nG = m.G1
	if nG == 2 {
		goto eA
	}
	fD = fB
eB:
	nN = m.G1
	if nN == 0 {
		goto eC
	}
	dt = fC
eD:
	nP = m.G1
	fE = 0
	if base.B2i32(nP == fE)|base.B2i32(fD == fE) != 0 {
		goto eE
	}
eF:
	nR = m.G1
	if nR == 0 {
		goto eG
	}
z:
	n1 = m.G1
	if n1 == 1 {
		g = aP
		h = d
		i = f
		j = aQ
		k = ag
		l = ar
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 12
		goto a
	}
	goto bw
ey:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bV)))
	nD = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	dq = nC
	dr = nD
	bW = nE
	fC = nF
	goto ez
eH:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = 0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dq
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dt
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 16
	goto z
eA:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	fD = nM
	goto eB
eC:
	nO = m.G0
	ds = nO - 16
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = bW
	dt = ds
	goto eD
eE:
	m.StepsLeft = c - 1
	Fn2199(m, dq, dr, bW)
	a = m.M
	c = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		goto eH
	}
	goto eF
eG:
	m.G0 = dt + 16
	goto z
bx:
	n4 = base.B2i32(aR&1024 == 0)
	if aR&1024 == 0 {
		ai = n4
		G = bY
		H = aS
		v = bZ
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fG = fF + 21
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	du = fF
	aT = base.B2i32(uint32(fG) < uint32(n5))
	b0 = fG
	goto by
bz:
	if aT != 0 {
		dw = du
		goto bE
	}
	aU = b + 232
	goto bA
bB:
	n8 = m.G1
	if n8 == 2 {
		goto eI
	}
	ah = aU
	dv = 16989345
	b2 = 21
	gl = 0
eJ:
	og = m.G1
	if og != 0 {
		goto eK
	}
	dW = base.I64_extend_i32_s(b2)
eL:
	oh = m.G1
	oi = m.G1
	if oi == 2 {
		goto eM
	}
	fH = 0
eN:
	if base.B2i32(oh == 0)|base.B2i32(fH == 0) != 0 {
		goto eO
	}
	aV = b2
eP:
	or = m.G1
	fI = 0
	if base.B2i32(or == fI)&base.B2i32(fI < aV) != 0 {
		goto eQ
	}
A:
	oE = m.G1
	if oE == 1 {
		g = aU
		h = d
		i = f
		j = aT
		k = aS
		l = b0
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 13
		goto a
	}
	goto bC
eI:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 20
	oc = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(b1)))
	oe = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	rp = *(*int64)(unsafe.Add(a, uint32(b1)+12))
	of = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ah = od
	dv = of
	b2 = oe
	gl = rp
	goto eJ
eR:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = 0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(b3)+12)) = dW
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 20
	goto A
eK:
	dW = gl
	goto eL
eM:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 4
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	fH = oo
	goto eN
eO:
	m.StepsLeft = c - 1
	op = Fn2204(m, ah, dW)
	a = m.M
	c = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto eR
	}
	aV = op
	goto eP
eQ:
	if aV != 0 {
		goto eS
	}
eT:
	ou = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aV + ou
	goto A
eS:
	os = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	base.MemoryCopy(m, os+ot, dv, aV)
	goto eT
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b4 = fJ + dw
	rq = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b4)+13)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b4))) = rs
	fK = b4
	fL = fJ
	goto bG
bH:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+24))
	oJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fO
	if oI&4 != 0 {
		goto eU
	}
	fP = 16812201
eV:
	b5 = fP
	b6 = b + 232
	b7 = b + 48
	dx = fO
	goto bI
eU:
	fP = 16812112
	goto eV
bJ:
	fQ = 0
	oL = m.G1
	if oL == 2 {
		goto eW
	}
	dy = b6
	dz = b5
	b9 = b7
	fR = fQ
eX:
	oU = m.G1
	if oU == 2 {
		goto eY
	}
	fS = fQ
eZ:
	o1 = m.G1
	if o1 == 0 {
		goto e0
	}
	dB = fR
e1:
	o3 = m.G1
	fT = 0
	if base.B2i32(o3 == fT)|base.B2i32(fS == fT) != 0 {
		goto e2
	}
e3:
	o5 = m.G1
	if o5 == 0 {
		goto e4
	}
B:
	pf = m.G1
	if pf == 1 {
		g = b5
		h = d
		i = f
		j = b6
		k = b7
		l = dx
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 14
		goto a
	}
	goto bK
eW:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 16
	oP = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	oR = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	dy = oQ
	dz = oR
	b9 = oS
	fR = oT
	goto eX
e5:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dy
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dB
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 16
	goto B
eY:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	fS = o0
	goto eZ
e0:
	o2 = m.G0
	dA = o2 - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = b9
	dB = dA
	goto e1
e2:
	m.StepsLeft = c - 1
	Fn2199(m, dy, dz, b9)
	a = m.M
	c = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		goto e5
	}
	goto e3
e4:
	m.G0 = dB + 16
	goto B
bL:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cb = base.B2i32(ph&8 == 0)
	goto bM
bN:
	if cb != 0 {
		fX = cb
		goto bR
	}
	cc = b + 232
	goto bO
bP:
	dC = 0
	pk = m.G1
	if pk == 2 {
		goto e6
	}
	dD = cc
	dE = 16925511
	ce = dC
	fU = dC
e7:
	pt = m.G1
	if pt == 2 {
		goto e8
	}
	fV = dC
e9:
	pA = m.G1
	if pA == 0 {
		goto fa
	}
	dG = fU
fb:
	pC = m.G1
	fW = 0
	if base.B2i32(pC == fW)|base.B2i32(fV == fW) != 0 {
		goto fc
	}
fd:
	pE = m.G1
	if pE == 0 {
		goto fe
	}
C:
	pO = m.G1
	if pO == 1 {
		g = cc
		h = d
		i = f
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 15
		goto a
	}
	goto bQ
e6:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(cd)))
	pq = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dD = pp
	dE = pq
	ce = pr
	fU = ps
	goto e7
ff:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = 0
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dD
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dG
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 16
	goto C
e8:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	fV = pz
	goto e9
fa:
	pB = m.G0
	dF = pB - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ce
	dG = dF
	goto fb
fc:
	m.StepsLeft = c - 1
	Fn2199(m, dD, dE, ce)
	a = m.M
	c = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		goto ff
	}
	goto fd
fe:
	m.G0 = dG + 16
	goto C
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	w = fY
	cg = base.B2i32(fY == 0)
	goto bT
bU:
	if cg != 0 {
		aW = d
		aX = cg
		aY = v
		goto c
	}
	U = base.B2i32(d == 0)
	goto bV
bW:
	if U != 0 {
		goto l
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(pS) <= uint32(w) {
		goto fg
	}
	pT = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(pT) <= uint32(w) {
		goto fh
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(pV)) {
		pW = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = pW
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aW = d
		aX = U
		aY = v
		goto c
	}
fg:
	pX = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if pX == 0 {
		goto l
	}
	goto bX
fh:
	pU = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = pU
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aW = d
	aX = U
	aY = v
	goto c
bY:
	m.StepsLeft = c - 1
	Fn2185(m, d, w)
	a = m.M
	c = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		g = w
		h = d
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 16
		goto a
	}
	goto bZ
b0:
	p2 = *(*int32)(unsafe.Add(a, _consts[10]))
	ch = base.B2i32(p2 == 0)
	goto b1
b2:
	if ch != 0 {
		f1 = ch
		dI = v
		goto b8
	}
	p4 = *(*int32)(unsafe.Add(a, _consts[11]))
	ci = p4
	goto b3
b4:
	m.StepsLeft = c - 1
	p6 = m.T0[ci].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		g = w
		h = ci
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 17
		goto a
	}
	dH = p6
	goto b5
b6:
	p9 = 20091080
	qa = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = qa - dH
	qb = 20091116
	qc = *(*int32)(unsafe.Add(a, _consts[13]))
	fZ = qc - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = fZ
	f0 = fZ
	goto b7
b9:
	qe = *(*int32)(unsafe.Add(a, _consts[14]))
	cj = qe
	goto ca
cb:
	m.StepsLeft = c - 1
	m.T0[cj].(func(*base.Module, int32))(m, w)
	a = m.M
	c = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		g = w
		h = cj
		i = U
		j = G
		k = H
		l = dI
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 18
		goto a
	}
	goto cc
cd:
	qi = 249
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(qi)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ck = f2
	dJ = base.B2i32(f2 == 0)
	goto ce
cf:
	if dJ != 0 {
		cq = ck
		goto d
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(qk+ck))) = uint8(dK)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ql = base.B2i32(f3 == dK)
	if f3 == dK {
		cq = ql
		goto d
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+253)))
	f4 = qm & 4
	if f4 != 0 {
		cq = f4
		goto d
	}
	cl = b + 232
	goto cg
ch:
	dL = 0
	qo = m.G1
	if qo == 2 {
		goto fi
	}
	B = cl
	f5 = dL
	f6 = dL
	gm = 0
fj:
	qw = m.G1
	if qw == 2 {
		goto fk
	}
	cn = dL
fl:
	qD = m.G1
	if qD == 0 {
		goto fm
	}
	aZ = f5
	co = f6
	cr = gm
fn:
	qE = m.G1
	if co != 0 {
		goto fo
	}
	f8 = 1
fp:
	if f8 != 0 {
		goto fq
	}
	dN = aZ
fr:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(cn == 1) != 0 {
		goto fs
	}
	gb = dN
ft:
	Z = gb
fu:
	qM = m.G1
	qN = m.G1
	if qN != 0 {
		goto fv
	}
	if Z != 0 {
		goto fw
	}
	qS = 7
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gd = base.B2i32(qT == 0)
fx:
	if gd != 0 {
		goto fy
	}
	ge = 1
fz:
	if ge != 0 {
		goto fA
	}
fB:
	qW = m.G1
	if qW == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q6 = m.G1
	if q6 == 1 {
		g = cl
		h = dJ
		i = aX
		j = G
		k = H
		l = aY
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 19
		goto a
	}
	dR = dQ
	goto ci
fi:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 20
	qs = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(cm)))
	qu = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	B = qt
	f5 = qv
	f6 = qu
	gm = rt
	goto fj
h:
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = dP
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 4
	q2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = B
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(cp)+12)) = cr
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 20
	dQ = 0
	goto g
fk:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	cn = qC
	goto fl
fm:
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = f7
	co = base.B2i32(f7 == 0)
	cr = ru + 1
	goto fn
fo:
	f8 = qE
	goto fp
fq:
	qF = m.G1
	f9 = 0
	if base.B2i32(qF == f9)|base.B2i32(cn == f9) != 0 {
		goto fD
	}
	dM = aZ
fE:
	qI = m.G1
	if qI == 0 {
		Z = dM
		goto fu
	}
	dN = dM
	goto fr
fD:
	m.StepsLeft = c - 1
	qG = Fn2210(m, aZ, cr)
	a = m.M
	c = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		dO = aZ
		dP = 0
		goto h
	}
	dM = qG
	goto fE
fs:
	m.StepsLeft = c - 1
	qK = Fn2194(m, cr)
	a = m.M
	c = m.StepsLeft
	ga = 1
	qL = m.G1
	if qL == ga {
		dO = dN
		dP = ga
		goto h
	}
	gb = qK
	goto ft
fv:
	gd = co
	goto fx
fw:
	qO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gc = qO + 1
	if gc != 0 {
		goto fF
	}
fG:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+21)))
	qR = qQ | 4
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(qR)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
fF:
	qP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryCopy(m, Z, qP, gc)
	goto fG
fy:
	ge = qM
	goto fz
fA:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(cn == 2) != 0 {
		goto fH
	}
fI:
	goto fB
fH:
	m.StepsLeft = c - 1
	Fn2206(m, B)
	a = m.M
	c = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		dO = Z
		dP = 2
		goto h
	}
	goto fI
fC:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
ck:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gf = q9
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = gg
	goto e
cn:
	m.G0 = b + 256
	goto co
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d5, d6, d7, d8, d9, J, ea, eb, ec, ed, d, c, e, i, ee int32
	var ef, eg, eh, ei, ej, ek, bl, el, bm, h, em, bn, K, L, bo, N int32
	var bp, bq, br, bs, bt, bu, ay, bv, az, aA, bw, bx, by, bz, bA, bB int32
	var bC, aB, bD, q, bE, bF, bG, bH, O, g, aC, bI, bJ, aD, t, u int32
	var bK, bL, bM, bN, bO, bP, bQ, P, en, aE, aF, j, bR, eo, Q, bS int32
	var bT, ep, bU, eq, bV, er, bW, R, bX, es, bY, v, aG, w, bZ, b0 int32
	var b1, b2, b3, S, b4, et, aH, aI, k, b5, eu, T, b6, b7, ev, b8 int32
	var ew, b9, ex, ca, cb, cc, U, cd, ce, aJ, cf, V, W, ey, ez, cg int32
	var ch, ci, X, cj, Y, ck, Z, aa, eA, eB, cl, cm, cn, aK, co, ab int32
	var ac, eC, eD, cp, cq, cr, cs, ad, ct, ae, af, eE, eF, cu, cv, cw int32
	var ag, cx, cy, cz, cA, cB, aL, x, y, cC, cD, cE, cF, cG, cH, cI int32
	var ah, eG, aM, aN, l, cJ, eH, ai, cK, cL, eI, cM, eJ, cN, eK, cO int32
	var eL, cP, z, aO, A, cQ, cR, cS, cT, cU, aj, cV, eM, aP, aQ, n int32
	var cW, eN, ak, cX, cY, eO, cZ, eP, c0, eQ, c1, c2, c3, eR, c4, eS int32
	var c5, c6, B, c7, c8, c9, da, db, dc, dd, de, al, df, aR, aS, dg int32
	var aT, dh, am, an, ao, aU, di, dj, aV, dk, dl, dm, dn, aW, aX, o int32
	var aY, do, dp, ap, aq, dq, aZ, dr, C, ar, D, eT, ds, a0, dt, du int32
	var a1, r, a2, E, dv, dw, dx, dy, as, dz, dA, dB, dC, a3, a4, dD int32
	var eU, dE, a5, eV, dF, a6, eW, dG, dH, eX, eY, eZ, e0, e1, dI, e2 int32
	var e3, a7, dJ, e4, e5, e6, e7, e8, e9, fa, dK, fb, fc, at, fd, a8 int32
	var a9, fe, dL, ff, fg, fh, fi, fj, fk, fl, fm, dM, fn, fo, fp, fq int32
	var fr, ba, fs, bb, F, G, dN, dO, dP, dQ, dR, dS, dT, au, ft, bc int32
	var bd, p, dU, fu, av, dV, dW, fv, dX, fw, dY, fx, dZ, d0, f, fy int32
	var fz, fA, fB, fC, fD, fE, aw, fF, fG, fH int32
	var be, d1, fI, bf, bg, d2, bh, bi, H, fJ, ax, bj, d3, bk, d4, I int64
	_, _ = eR, eS
	s = 0
	d5 = m.G1
	if d5 == 2 {
		goto s
	}
	d = l0
	c = l1
	e = l4
	i = l5
t:
	ee = m.G1
	if ee == 2 {
		goto u
	}
	bl = s
v:
	el = m.G1
	if el == 0 {
		goto w
	}
	bm = s
	h = s
x:
	em = m.G1
	if em == 0 {
		goto y
	}
	a6 = i
z:
	eW = m.G1
	dG = 0
	if base.B2i32(eW == dG)|base.B2i32(bl == dG) != 0 {
		goto A
	}
B:
	fr = m.G1
	if fr == 0 {
		goto C
	}
	ba = e
i:
	fs = m.G1
	if fs == 0 {
		goto D
	}
	d0 = ba
E:
	f = d0
a:
	fy = m.G1
	if fy == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d = ea
	c = eb
	e = ec
	i = ed
	goto t
G:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a6
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	m.StepsLeft = b
	return 0
u:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bl = ek
	goto v
w:
	bm = base.B2i32(l3 == 0)
	h = c<<2 + d
	goto x
y:
	if bm != 0 {
		goto e
	}
	if l6&1024 != 0 {
		goto e
	}
	bn = 0
	if base.B2i32(i == bn)&base.B2i32(l3 == 1) == bn {
		goto H
	}
	K = l6 & 112
	if e == 1 {
		L = s
		goto j
	}
	if K == 64 {
		L = s
		goto j
	}
	L = int32(uint32(l6&16) >> 4)
j:
	switch e - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		O = K
	case 3:
		goto K
	}
f:
	if i != 0 {
		goto g
	}
	if l6&3 != 2 {
		goto g
	}
	if O == 16 {
		goto g
	}
	g = l3 * e
	if g == 0 {
		goto k
	}
	if g == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l2, g)
k:
	aC = c << 2
	if l6&128 != 0 {
		goto L
	}
	cb = aC - g
	if cb != 0 {
		goto M
	}
N:
	if l6&512 != 0 {
		goto O
	}
	cc = 1
P:
	m.StepsLeft = b
	return cc
Q:
	a6 = U
	goto z
e:
	if c == 0 {
		as = e
		goto h
	}
	c3 = 0
	eR = base.B2i32(l6&112 == 16)
	if l6&112 == 16 {
		goto R
	}
	c4 = c3
S:
	eS = base.B2i32(l6&3 == 1)
	if l6&3 == 1 {
		goto T
	}
	c5 = e
U:
	c6 = -1
	B = i & 7
	c7 = 8 - B
	if B != 0 {
		goto V
	}
	c8 = 0
W:
	c9 = 0
	da = e - int32(uint32(i)>>3) - base.B2i32(B != c9)
	db = e * (l3 - 1)
	if l6&3 == 1 {
		goto X
	}
	dc = db
Y:
	if l6&3 == 1 {
		goto Z
	}
	dd = 0
aa:
	if l6&112 == 16 {
		goto ab
	}
	de = 1
ac:
	al = dd + l2
	df = e
	aR = d
	aS = c3
	be = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = al + c4
	if da != 0 {
		goto ae
	}
	dr = dg
	C = df
	ar = aR
	D = aS
	bj = be
af:
	if B == 0 {
		r = ar
		a2 = D
		I = bj
		goto l
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	d3 = base.I64_extend_i32_u(c8&eT)<<(uint(base.I64_extend_i32_u(D))%64) | bj
	ds = D + c7
	if ds < 32 {
		goto ag
	}
	a0 = ar
	dt = D + (40 - B)
	bk = d3
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(a0))) = uint32(bk)
	d4 = int64(uint64(bk) >> 32)
	du = a0 + 4
	a1 = dt - 32
	if 63 < uint32(a1) {
		a0 = du
		dt = a1
		bk = d4
		goto ah
	}
	r = du
	a2 = a1 - 32
	I = d4
l:
	if al != dc+l2 {
		al = al + c5
		df = C
		aR = r
		aS = a2
		be = I
		goto ad
	}
	if I != 0 {
		goto ai
	}
	E = r
aj:
	if uint32(h) <= uint32(E) {
		as = C
		goto h
	}
	dv = E + 4
	dw = c<<2 + d
	if uint32(dv) < uint32(dw) {
		goto ak
	}
	dx = dv
al:
	dy = (E^-1+dx)&-4 + 4
	if dy == 0 {
		as = C
		goto h
	}
	base.MemoryFill(m, E, int32(0), dy)
	as = C
h:
	if l6&128 == 0 {
		goto am
	}
	dA = l6 & 512
	if l7 != 0 {
		goto an
	}
	if dA != 0 {
		goto ao
	}
	a5 = 1
	if c == 0 {
		f = a5
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if 0 <= eV {
		f = a5
		goto a
	}
	ba = a5
	goto i
H:
	O = l6 & 112
	goto f
K:
	if l2&3 != 0 {
		O = K
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = 16711935
	if L != 0 {
		goto ap
	}
	q = aB
aq:
	bE = l6 & 512
	if l6&128 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if bE != 0 {
		goto as
	}
	bG = 1
at:
	m.StepsLeft = b
	return bG
J:
	if l2&1 != 0 {
		O = K
		goto f
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	bv = 8
	if L != 0 {
		goto au
	}
	az = ay
av:
	aA = az & 65535
	bw = l6 & 512
	if l6&128 == 0 {
		goto aw
	}
	bx = 0
	by = base.B2i32(bw == bx) & base.B2i32(bx <= base.I32_extend16_s(az))
	if by != 0 {
		goto ax
	}
	bz = 65536 - aA
ay:
	bA = bz
	bB = by
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bB != 0 {
		goto aA
	}
	bC = -1
aB:
	m.StepsLeft = b
	return bC
I:
	bo = l6 & 512
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l6&128 == 0 {
		goto aC
	}
	bp = 0
	bq = base.B2i32(bo == bp) & base.B2i32(bp <= base.I32_extend8_s(N))
	if bq != 0 {
		goto aD
	}
	br = 256 - N
aE:
	bs = br
	bt = bq
aF:
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bt != 0 {
		goto aG
	}
	bu = -1
aH:
	m.StepsLeft = b
	return bu
aC:
	bs = N
	bt = base.B2i32(bo == 0)
	goto aF
aD:
	br = N
	goto aE
aG:
	bu = 1
	goto aH
au:
	az = ay<<(uint(bv)%32) | int32(uint32(ay)>>(uint(bv)%32))
	goto av
aw:
	bA = aA
	bB = base.B2i32(bw == 0)
	goto az
ax:
	bz = aA
	goto ay
aA:
	bC = 1
	goto aB
ap:
	q = base.I32_rotr(aB&bD, int32(8)) | base.I32_rotr(aB, int32(24))&bD
	goto aq
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0 - q
	m.StepsLeft = b
	return bH
ar:
	if bE != 0 {
		goto aI
	}
	if q < 0 {
		bH = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b
	return 1
aI:
	if q != 0 {
		goto aJ
	}
	bF = -2
aK:
	bH = bF
	goto m
aJ:
	bF = -1
	goto aK
as:
	bG = -1
	goto at
g:
	if e&3|i != 0 {
		goto e
	}
	U = int32(uint32(e)>>2) * l3
	if 1073741824 <= uint32(U) {
		goto Q
	}
	cd = 0
	if U == cd {
		goto n
	}
	ce = U << 2
	if ce == 0 {
		goto n
	}
	base.MemoryCopy(m, d, l2, ce)
n:
	aJ = int32(uint32(l6)>>4) & base.B2i32(l6&64 == cd)
	if l6&1 != 0 {
		goto aL
	}
	if aJ == 0 {
		goto b
	}
aM:
	if l3 != 1 {
		goto aN
	}
	ad = d
aO:
	ct = e + ad - 4
	if uint32(ct) <= uint32(ad) {
		goto o
	}
	ae = ad
	af = ct
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	eF = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	cu = 4
	cv = ae + cu
	cw = af - cu
	if uint32(cv) < uint32(cw) {
		ae = cv
		af = cw
		goto aP
	}
o:
	if aJ == 0 {
		goto b
	}
	if uint32(h) <= uint32(d) {
		goto b
	}
aQ:
	ag = d
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	cy = 16711935
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_rotr(cx&cy, int32(8)) | base.I32_rotr(cx, int32(24))&cy
	cz = ag + 4
	if uint32(cz) < uint32(h) {
		ag = cz
		goto aR
	}
b:
	cA = l6 & 512
	if l6&128 != 0 {
		goto aS
	}
	if cA != 0 {
		goto aT
	}
	c2 = 1
aU:
	m.StepsLeft = b
	return c2
L:
	if l6&512 != 0 {
		goto aV
	}
	R = aC - g
	bX = d + g
	es = int32(*(*int8)(unsafe.Add(a, uint32(l2+g-1))))
	if es < 0 {
		goto aW
	}
	if R != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return 1
aV:
	bI = aC - g
	if bI != 0 {
		goto aZ
	}
a0:
	bJ = -2
	if c == 0 {
		f = bJ
		goto a
	}
	aD = c + 3
	t = d
	u = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if bK != 0 {
		goto a2
	}
	bL = u + 1
	if bL != c {
		aD = aD + 3
		t = t + 4
		u = bL
		goto a1
	}
	f = bJ
	goto a
aZ:
	base.MemoryFill(m, d+g, int32(255), bI)
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - bK
	bM = u + 1
	if uint32(c) <= uint32(bM) {
		goto a3
	}
	bN = c - u
	bO = -1
	if (bN-1)&3 != 0 {
		goto a4
	}
	aF = bM
a5:
	if uint32(bN-2) < 3 {
		f = bO
		goto a
	}
	j = aF<<2 + d
	bR = c - aF
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo ^ Q
	bS = 4
	bT = j + bS
	ep = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ep ^ Q
	bU = j + 8
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eq ^ Q
	bV = j + 12
	er = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = er ^ Q
	bW = bR - bS
	if bW != 0 {
		j = j + 16
		bR = bW
		goto a6
	}
	f = bO
	goto a
a3:
	m.StepsLeft = b
	return -1
a4:
	bP = 0
	bQ = bP
	P = t + 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = en ^ -1
	aE = bQ - 1
	if bP-aD&3 != aE {
		bQ = aE
		P = P + 4
		goto a7
	}
	aF = u - aE + 1
	goto a5
aW:
	if R != 0 {
		goto a8
	}
a9:
	bY = 0
	if c == bY {
		goto c
	}
	v = d
	aG = c + 3
	w = bY
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if bZ == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - bZ
	b1 = w + 1
	if uint32(c) <= uint32(b1) {
		goto c
	}
	b2 = c - w
	if (b2-1)&3 != 0 {
		goto bc
	}
	aI = b1
bd:
	if uint32(b2-2) < 3 {
		goto c
	}
	k = d + aI<<2
	b5 = c - aI
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	T = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu ^ T
	b6 = 4
	b7 = k + b6
	ev = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ev ^ T
	b8 = k + 8
	ew = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ew ^ T
	b9 = k + 12
	ex = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ex ^ T
	ca = b5 - b6
	if ca != 0 {
		k = k + 16
		b5 = ca
		goto be
	}
c:
	m.StepsLeft = b
	return -1
a8:
	base.MemoryFill(m, bX, int32(255), R)
	goto a9
bb:
	b0 = w + 1
	if c != b0 {
		v = v + 4
		aG = aG + 3
		w = b0
		goto ba
	}
	goto c
bc:
	b3 = 0
	S = v + 4
	b4 = b3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = et ^ -1
	aH = b4 - 1
	if b3-aG&3 != aH {
		S = S + 4
		b4 = aH
		goto bf
	}
	aI = w - aH + 1
	goto bd
aX:
	base.MemoryFill(m, bX, int32(0), R)
	goto aY
M:
	base.MemoryFill(m, d+g, int32(0), cb)
	goto N
O:
	cc = -1
	goto P
aL:
	cf = h - 4
	if uint32(d) < uint32(cf) {
		goto bg
	}
bh:
	if aJ == 0 {
		goto aM
	}
	if uint32(d) < uint32(h) {
		goto aQ
	}
	goto b
bg:
	V = cf
	W = d
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(W)))
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ez
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	cg = 4
	ch = V - cg
	ci = W + cg
	if uint32(ci) < uint32(ch) {
		V = ch
		W = ci
		goto bi
	}
	goto bh
aN:
	X = d
	cj = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = e + X
	ck = Y - 4
	if uint32(X) < uint32(ck) {
		goto bk
	}
bl:
	aK = e + Y
	co = aK - 4
	if uint32(Y) < uint32(co) {
		goto bm
	}
bn:
	cs = cj + 2
	if l3&-2 != cs {
		X = aK
		cj = cs
		goto bj
	}
	if l3&1 == 0 {
		goto o
	}
	ad = aK
	goto aO
bk:
	Z = ck
	aa = X
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = eB
	*(*int32)(unsafe.Add(a, uint32(Z))) = eA
	cl = 4
	cm = Z - cl
	cn = aa + cl
	if uint32(cn) < uint32(cm) {
		Z = cm
		aa = cn
		goto bo
	}
	goto bl
bm:
	ab = co
	ac = Y
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eD
	*(*int32)(unsafe.Add(a, uint32(ab))) = eC
	cp = 4
	cq = ab - cp
	cr = ac + cp
	if uint32(cr) < uint32(cq) {
		ab = cq
		ac = cr
		goto bp
	}
	goto bn
aS:
	if cA != 0 {
		goto bq
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if 0 <= eL {
		goto br
	}
	cP = 0
	if c == cP {
		goto d
	}
	z = d
	aO = c + 3
	A = cP
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if cQ == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - cQ
	cS = A + 1
	if uint32(c) <= uint32(cS) {
		goto d
	}
	cT = c - A
	if (cT-1)&3 != 0 {
		goto bu
	}
	aQ = cS
bv:
	if uint32(cT-2) < 3 {
		goto d
	}
	n = d + aQ<<2
	cW = c - aQ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eN ^ ak
	cX = 4
	cY = n + cX
	eO = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eO ^ ak
	cZ = n + 8
	eP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eP ^ ak
	c0 = n + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = eQ ^ ak
	c1 = cW - cX
	if c1 != 0 {
		n = n + 16
		cW = c1
		goto bw
	}
d:
	m.StepsLeft = b
	return -1
bq:
	cB = -2
	if c == 0 {
		f = cB
		goto a
	}
	aL = c + 3
	x = d
	y = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC != 0 {
		goto by
	}
	cD = y + 1
	if cD != c {
		aL = aL + 3
		x = x + 4
		y = cD
		goto bx
	}
	f = cB
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - cC
	cE = y + 1
	if uint32(c) <= uint32(cE) {
		goto bz
	}
	cF = c - y
	cG = -1
	if (cF-1)&3 != 0 {
		goto bA
	}
	aN = cE
bB:
	if uint32(cF-2) < 3 {
		f = cG
		goto a
	}
	l = aN<<2 + d
	cJ = c - aN
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH ^ ai
	cK = 4
	cL = l + cK
	eI = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eI ^ ai
	cM = l + 8
	eJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eJ ^ ai
	cN = l + 12
	eK = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = eK ^ ai
	cO = cJ - cK
	if cO != 0 {
		l = l + 16
		cJ = cO
		goto bC
	}
	f = cG
	goto a
bz:
	m.StepsLeft = b
	return -1
bA:
	cH = 0
	cI = cH
	ah = x + 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG ^ -1
	aM = cI - 1
	if cH-aL&3 != aM {
		cI = aM
		ah = ah + 4
		goto bD
	}
	aN = y - aM + 1
	goto bB
br:
	m.StepsLeft = b
	return 1
bt:
	cR = A + 1
	if c != cR {
		z = z + 4
		aO = aO + 3
		A = cR
		goto bs
	}
	goto d
bu:
	cU = 0
	aj = z + 4
	cV = cU
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = eM ^ -1
	aP = cV - 1
	if cU-aO&3 != aP {
		aj = aj + 4
		cV = aP
		goto bE
	}
	aQ = A - aP + 1
	goto bv
aT:
	c2 = -1
	goto aU
R:
	c4 = e - 1
	goto S
T:
	c5 = 0 - e
	goto U
V:
	c8 = int32(int64(c6<<(uint(c7)%32)) ^ int64(c6))
	goto W
X:
	dc = c9
	goto Y
Z:
	dd = db
	goto aa
ab:
	de = -1
	goto ac
ae:
	aT = dg
	dh = 0
	am = aR
	an = aS
	d1 = be
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bf = fI<<(uint(base.I64_extend_i32_u(an))%64) | d1
	ao = an + 8
	if ao < 32 {
		goto bG
	}
	aU = an - 24
	di = 224
	if aU&di == di {
		goto bH
	}
	dj = (int32(uint32(aU)>>5) + 1) & 7
	aV = am
	dk = ao
	bg = bf
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(bg)
	dl = dk - 32
	d2 = int64(uint64(bg) >> 32)
	dm = aV + 4
	dn = dj - 1
	if dn != 0 {
		dj = dn
		aV = dm
		dk = dl
		bg = d2
		goto bI
	}
	aW = dm
	aX = dl
	bh = d2
bJ:
	if uint32(aU) < 224 {
		ap = aW
		aq = aX
		ax = bh
		goto p
	}
	o = aW
	aY = aX
	bi = bh
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(bi)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = H
	*(*int64)(unsafe.Add(a, uint32(o+16))) = H
	*(*int64)(unsafe.Add(a, uint32(o+8))) = H
	fJ = int64(uint64(bi) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(o+4))) = uint32(fJ)
	do = aY - 256
	dp = o + 32
	if 287 < aY {
		o = dp
		aY = do
		bi = H
		goto bK
	}
	ap = dp
	aq = do
	ax = H
p:
	dq = aT + de
	aZ = dh + 1
	if da != aZ {
		aT = dq
		dh = aZ
		am = ap
		an = aq
		d1 = ax
		goto bF
	}
	dr = dq
	C = aZ
	ar = ap
	D = aq
	bj = ax
	goto af
bG:
	ap = am
	aq = ao
	ax = bf
	goto p
bH:
	aW = am
	aX = ao
	bh = bf
	goto bJ
ag:
	r = ar
	a2 = ds
	I = d3
	goto l
ai:
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(I)
	E = r + 4
	goto aj
ak:
	dx = dw
	goto al
am:
	if l6&512 != 0 {
		goto bL
	}
	dz = 1
bM:
	m.StepsLeft = b
	return dz
bL:
	dz = -1
	goto bM
q:
	if c != 0 {
		ba = dF
		goto i
	}
	m.StepsLeft = b
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(dB))) = int32(int64(dC) | int64(int32(-1)<<(uint(32-l7)%32)))
	dF = as
	goto q
an:
	dB = h - 4
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dA != 0 {
		goto r
	}
	if int32(uint32(dC)>>(uint(31-l7)%32)) != 0 {
		goto r
	}
	m.StepsLeft = b
	return 1
ao:
	a3 = -2
	if c == 0 {
		f = a3
		goto a
	}
	a4 = c<<2 + d - 4
	dD = c
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eU != 0 {
		dF = a3
		goto q
	}
	dE = dD - 1
	if dE != 0 {
		a4 = a4 - 4
		dD = dE
		goto bN
	}
	f = a3
	goto a
A:
	dH = 0
	eX = m.G1
	if eX == 2 {
		goto bO
	}
	a7 = 4
	dJ = dH
bP:
	e4 = m.G1
	if e4 == 2 {
		goto bQ
	}
	dK = dH
bR:
	fb = m.G1
	if fb == 0 {
		goto bS
	}
	a8 = a7
	a9 = dJ
bT:
	fe = m.G1
	dL = 0
	if base.B2i32(fe == dL)|base.B2i32(dK == dL) != 0 {
		goto bU
	}
bV:
	fg = m.G1
	if fg == 0 {
		goto bW
	}
bX:
	fq = m.G1
	if fq == 1 {
		goto G
	}
	goto B
bO:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	a7 = e2
	dJ = e3
	goto bP
bY:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a8
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = a9
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 8
	goto bX
bQ:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	dK = fa
	goto bR
bS:
	fc = m.G0
	at = fc - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a6
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = fd
	a9 = at
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn4979(m, a8, 16960803, a9)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bY
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bb = c + 3
	F = d
	G = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	if dN != 0 {
		goto b0
	}
	dO = G + 1
	if dO != c {
		bb = bb + 3
		F = F + 4
		G = dO
		goto bZ
	}
	m.StepsLeft = b
	return -1
b0:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0 - dN
	dP = G + 1
	if uint32(c) <= uint32(dP) {
		goto b1
	}
	dQ = c - G
	dR = -1
	if (dQ-1)&3 != 0 {
		goto b2
	}
	bd = dP
b3:
	if uint32(dQ-2) < 3 {
		f = dR
		goto a
	}
	p = bd<<2 + d
	dU = c - bd
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	av = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fu ^ av
	dV = 4
	dW = p + dV
	fv = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = fv ^ av
	dX = p + 8
	fw = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = fw ^ av
	dY = p + 12
	fx = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = fx ^ av
	dZ = dU - dV
	if dZ != 0 {
		p = p + 16
		dU = dZ
		goto b4
	}
	d0 = dR
	goto E
b1:
	m.StepsLeft = b
	return -1
b2:
	dS = 0
	dT = dS
	au = F + 4
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ft ^ -1
	bc = dT - 1
	if dS-bb&3 != bc {
		dT = bc
		au = au + 4
		goto b5
	}
	bd = G - bc + 1
	goto b3
F:
	m.StepsLeft = b
	return f
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, hL, hM, hN, hO, hP, C, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, bm, w, x, el, bn, bo, s, F, em, t, q, W int32
	var u, h3, h4, h5, h6, h7, h8, h9, d, ia, ib, en, ic, aA, I, id int32
	var eo, ie, ep, ig, ih, c2, ii, X, ij, ik, il, im, in, io, eq, ip int32
	var iq, bp, c3, ir, is, it, iu, iv, iw, ix, iy, er, iz, iA, es, iB int32
	var iC, iD, iE, iF, iG, iH, et, iI, iJ, iK, eu, ev, iL, aB, iM, iN int32
	var aC, ew, iO, c4, iP, iQ, iR, iS, iT, ex, iU, iV, ey, c5, iW, iX int32
	var iY, iZ, i0, i1, i2, c6, i3, i4, bq, i5, ez, i6, i7, L, i8, i9 int32
	var c7, ja, jb, eA, jc, jd, je, eB, eC, eD, jf, jg, jh, ji, jj, jk int32
	var eE, jl, jm, jn, eF, jo, ac, jp, br, jq, jr, js, jt, ju, jv, c8 int32
	var jw, jx, jy, bs, c9, bt, jz, jA, jB, jC, jD, jE, jF, da, jG, eG int32
	var jH, jI, jJ, eH, jK, jL, eI, jM, jN, jO, jP, jQ, jR, db, jS, jT int32
	var jU, eJ, jV, eK, eL, bu, v, jW, jX, aD, jY, eM, jZ, j0, j1, dc int32
	var j2, R, j3, j4, j5, j6, j7, j8, eN, j9, ka, bv, dd, kb, kc, kd int32
	var ke, kf, kg, kh, ki, eO, kj, kk, eP, kl, km, kn, ko, kp, kq, kr int32
	var eQ, ks, kt, ku, eR, kv, aE, kw, kx, aF, eS, ky, de, kz, kA, kB int32
	var kC, kD, eT, kE, kF, eU, df, kG, kH, kI, kJ, kK, kL, kM, dg, kN int32
	var kO, bw, kP, eV, kQ, kR, N, kS, kT, dh, kU, kV, eW, kW, kX, kY int32
	var eX, eY, eZ, kZ, k0, k1, k2, k3, k4, e0, k5, k6, k7, e1, k8, ad int32
	var k9, ah, la, lb, lc, ld, le, lf, lg, lh, bx, li, lj, lk, ll, lm int32
	var ln, lo, lp, e2, lq, lr, ls, lt, lu, lv, lw, e3, lx, ly, lz, lA int32
	var lB, e4, lC, di, lD, lE, lF, lG, lH, lI, dj, lJ, lK, lL, by, dk int32
	var bz, lM, lN, lO, lP, lQ, lR, lS, dl, lT, e5, lU, lV, lW, e6, lX int32
	var lY, e7, lZ, l3, l4, l5, l6, l7, dm, l8, l9, ma, e8, mb, e9, dn int32
	var B, r, mc, do, md, me, mf, mg, mh, bA, mi, mj, mk, ml, dp, bB int32
	var fa, fb, mm, mn, mo, mp, mq, mr, ms, fc, mt, mu, dq, dr, bC, mv int32
	var fd, mw, mx, fe, my, mz, ff, mA, mB, mC, mD, mE, mF, bD, mG, mH int32
	var mI, fg, mJ, ai, mK, mL, bE, fh, mM, mN, mO, aG, mP, bF, mQ, mR int32
	var mS, mT, mU, ds, mV, mW, mX, fi, fj, fk, mY, mZ, m0, m1, m2, m3 int32
	var m4, aj, m5, m6, m7, dt, aH, ae, m8, bG, m9, fl, na, nb, bH, nc int32
	var fm, aI, du, nd, ne, fn, nf, dv, ng, dw, dx, nh, ni, nj, dy, nk int32
	var nl, fo, aJ, ak, nm, bI, nn, fp, no, np, bJ, nq, dz, nr, ns, nt int32
	var fq, nu, aK, aL, aM, aN, nv, nw, nx, ny, nz, nA, dA, nB, nC, nD int32
	var fr, nE, c, nF, nG, nH, nI, nJ, nK, fs, nL, nM, bK, dB, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, ft, fu, nV, nW, fv, nX, nY, nZ, n0, n1 int32
	var n2, n3, fw, n4, n5, n6, fx, n7, fy, n8, n9, oa, aO, ob, fz, oc int32
	var od, oe, dC, of, bL, og, oh, oi, oj, ok, ol, dD, om, on, oo, bM int32
	var dE, bN, op, oq, or, os, ot, ou, ov, dF, ow, fA, ox, oy, oz, fB int32
	var oA, oB, fC, oC, oD, oE, oF, oG, oH, dG, oI, oJ, oK, fD, oL, fE int32
	var oM, oN, aP, oO, fF, oP, oQ, oR, dH, oS, al, oT, oU, oV, oW, oX int32
	var oY, dI, oZ, o0, o1, bO, dJ, bP, o2, o3, o4, o5, o6, o7, o8, dK int32
	var o9, fG, pa, pb, pc, fH, pd, pe, fI, pf, pg, ph, pi, pj, pk, dL int32
	var pl, pm, pn, fJ, po, fK, pp, pq, aQ, pr, fL, ps, pt, pu, dM, pv int32
	var aR, pw, px, py, am, pz, pA, pB, pC, pD, pE, dN, pF, pG, pH, bQ int32
	var dO, bR, pI, pJ, pK, pL, pM, pN, pO, dP, pP, fM, pQ, pR, pS, fN int32
	var pT, pU, fO, pV, pW, pX, pY, pZ, p0, dQ, p1, p2, p3, fP, p4, dR int32
	var p5, p6, p7, fQ, p8, aS, p9, dS, qa, qb, qc, qd, qe, bS, qf, qg int32
	var qh, qi, dT, bT, fR, fS, qj, qk, ql, qm, qn, qo, qp, fT, qq, qr int32
	var dU, dV, bU, qs, fU, qt, qu, fV, qv, qw, fW, qx, qy, qz, qA, qB int32
	var qC, bV, qD, qE, qF, fX, qG, J, qH, an, qI, bW, qJ, fY, fZ, G int32
	var f0, f1, bX, Y, aT, qK, aU, qL, qM, bY, aV, qN, dW, dX, f2, f3 int32
	var dY, ao, qO, dZ, qP, qQ, qR, qS, qT, f4, qU, qV, f5, f6, qW, qX int32
	var qY, qZ, q0, q1, q2, f7, q3, q4, f8, q5, bZ, b0, q6, q7, f9, b1 int32
	var q8, ga, q9, ra, gb, d0, rb, rc, rd, re, rf, rg, rh, gc, ri, rj int32
	var rk, gd, rl, Z, rm, rn, ge, ro, gf, b2, ap, rp, b3, rq, rr, b4 int32
	var aW, aX, rs, rt, ru, b5, rv, gg, rw, gh, gi, b6, aq, b7, b8, gj int32
	var rx, gk, d1, aY, aZ, a0, a1, b9, ry, af, rz, gl, gm, gn, a2, a3 int32
	var a4, a5, a6, a7, rA, gp, ca, cb, aa, O, P, cc, rB, rC, rD, cd int32
	var rE, rF, rG, y, rH, gq, gr, gs, ce, ag, A, rI, gt, rJ, rK, rL int32
	var rM, rN, rO, rP, rQ, gu, rR, rS, cf, d2, rT, rU, rV, rW, rX, rY int32
	var rZ, gv, r0, r1, gw, r2, r3, r4, r5, r6, r7, r8, gx, r9, sa, sb int32
	var sc, sd, se, d3, sf, gy, d4, sg, d5, sh, si, sj, sk, sl, gz, sm int32
	var sn, gA, gB, so, sp, sq, sr, ss, st, su, gC, sv, sw, gD, sx, cg int32
	var ch, sy, sz, gE, ci, sA, gF, sB, sC, gG, d6, sD, sE, sF, sG, sH int32
	var sI, sJ, gH, sK, sL, sM, gI, sN, S, sO, sP, sQ, sR, gJ, ar, cj int32
	var sS, ck, sT, sU, cl, a8, a9, sV, sW, sX, cm, sY, gK, sZ, gL, gM int32
	var as, cn, co, cp, s0, gN, gO, gP, gQ, ba, d7, bb, cq, s1, gR, bc int32
	var bd, s2, gS, D, gT, z, cr, d8, be, s3, s4, d9, s5, ea, gU, gV int32
	var eb, at, s6, ec, s7, s8, s9, ta, tb, gW, tc, td, gX, gY, te, tf int32
	var tg, th, ti, tj, tk, gZ, tl, tm, g0, tn, cs, ct, to, tp, g1, cu int32
	var tq, g2, tr, ts, g3, ed, tt, tu, tv, tw, tx, ty, tz, g4, tA, tB int32
	var tC, g5, tD, T, tE, tF, tG, tH, g6, au, cv, tI, cw, tJ, tK, cx int32
	var bf, bg, tL, tM, tN, cy, tO, g7, tP, g8, g9, av, cz, cA, cB, tQ int32
	var ha, hb, hc, hd, U, ab, Q, cC, tR, tS, cD, tT, tU, tV, cE, tW int32
	var tX, tY, tZ, t0, t1, he, t2, t3, cF, ee, t4, t5, t6, t7, t8, t9 int32
	var ua, ub, hf, hg, uc, ud, hh, ue, uf, ug, uh, ui, uj, uk, hi, ul int32
	var um, un, hj, uo, K, up, hk, cG, uq, hl, ur, us, ut, uu, uv, uw int32
	var ux, uy, hm, uz, uA, cH, ef, uB, uC, uD, uE, uF, uG, uH, hn, uI int32
	var uJ, ho, uK, uL, uM, uN, uO, uP, uQ, hp, uR, uS, uT, uU, uV, uW int32
	var cI, uX, eg, eh, hq, hr, cJ, aw, uY, ei, uZ, u0, u1, u2, u3, hs int32
	var u4, u5, ht, hu, u6, u7, u8, u9, va, vb, vc, hv, vd, ve, hw, vf int32
	var cK, cL, vg, vh, hx, cM, vi, hy, vj, vk, hz, ej, vl, vm, vn, vo int32
	var vp, vq, vr, hA, vs, vt, vu, hB, vv, V, vw, vx, vy, vz, hC, ax int32
	var cN, vA, cO, vB, vC, cP, bh, bi, vD, vE, vF, cQ, vG, hD, vH, hE int32
	var hF, ay, cR, cS, cT, hG, vI, hH, cU, bj, bk, bl, cV, vJ, az, hI int32
	var hJ, hK, cW, cX, cY, cZ, c0, c1, vK, vL, vM, ek, vN, e, f, g int32
	var h, i, j, k, l, n, o, p, vO, vP, vQ, vR, vS, vT, E, vU int32
	var vV, vW int32
	_, _, _, _, _, _, _, _ = jb, jJ, kV, lW, oz, pc, pS, vL
	H = 0
	hL = m.G1
	if hL == 2 {
		goto ab
	}
	bm = l0
	w = l1
	x = l2
	el = H
	bn = H
	bo = H
	s = H
	F = H
	em = H
	t = H
	q = H
	W = H
	u = H
ac:
	h3 = m.G1
	if h3 == 2 {
		goto ad
	}
	d = H
ae:
	ia = m.G1
	if ia == 0 {
		goto af
	}
	aA = el
	I = em
ag:
	id = m.G1
	if aA != 0 {
		goto ah
	}
	eo = 1
ai:
	if eo != 0 {
		goto aj
	}
	X = aA
ak:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 1) != 0 {
		goto al
	}
	aB = bo
am:
	iM = m.G1
	iN = m.G1
	if iN != 0 {
		goto an
	}
	aC = base.B2i32(aB != 2)
ao:
	if aC != 0 {
		goto ap
	}
	ew = 1
aq:
	if ew != 0 {
		goto ar
	}
	eL = X
	bu = aC
	v = aB
as:
	jW = m.G1
	if jW == 0 {
		goto at
	}
	aD = eL
au:
	jY = m.G1
	if aD != 0 {
		goto av
	}
	eM = 1
aw:
	if eM != 0 {
		goto ax
	}
	R = aD
ay:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 5) != 0 {
		goto az
	}
	aE = W
aA:
	kw = m.G1
	kx = m.G1
	if kx != 0 {
		goto aB
	}
	aF = base.B2i32(aE != 2)
aC:
	if aF != 0 {
		goto aD
	}
	eS = 1
aE:
	if eS != 0 {
		goto aF
	}
	dn = R
	B = aF
	r = aE
aG:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 9) != 0 {
		goto aH
	}
	ai = F
aI:
	mK = m.G1
	mL = m.G1
	if mL != 0 {
		goto aJ
	}
	bE = base.B2i32(ai != 2)
aK:
	if bE != 0 {
		goto aL
	}
	fh = 1
aM:
	if fh == 0 {
		ek = ai
		goto l
	}
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	aG = bE
aO:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	c = ai
aQ:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
	fy = aG
aS:
	n8 = m.G1
	if n8 == 0 {
		goto aT
	}
	aO = fy
aU:
	ob = m.G1
	if aO != 0 {
		goto aV
	}
	fz = 1
aW:
	if fz != 0 {
		goto aX
	}
	bL = aO
aY:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
	fE = bL
a0:
	oM = m.G1
	if oM == 0 {
		goto a1
	}
	aP = fE
a2:
	oO = m.G1
	if aP != 0 {
		goto a3
	}
	fF = 1
a4:
	if fF != 0 {
		goto a5
	}
	al = aP
a6:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(d == 16) != 0 {
		goto a7
	}
	fK = w
a8:
	pp = m.G1
	if pp == 0 {
		goto a9
	}
	aQ = fK
ba:
	pr = m.G1
	if aQ != 0 {
		goto bb
	}
	fL = 1
bc:
	if fL != 0 {
		goto bd
	}
	aR = aQ
be:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(d == 18) != 0 {
		goto bf
	}
	am = al
bg:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(d == 19) != 0 {
		goto bh
	}
	dR = aR
bi:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(d == 20) != 0 {
		goto bj
	}
	fQ = dR
bk:
	p8 = m.G1
	if p8 != 0 {
		goto bl
	}
	aS = x
bm:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(d == 21) != 0 {
		goto bn
	}
	J = am
bo:
	qH = m.G1
	if qH != 0 {
		goto bp
	}
	an = base.B2i32(J == 2)
bq:
	qI = m.G1
	if qI == 0 {
		goto br
	}
	bW = aS
bs:
	qJ = m.G1
	if qJ == 0 {
		goto bt
	}
	fZ = bW
bu:
	G = fZ
	f0 = an
	f1 = v
	bX = s
	Y = t
	aT = u
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = m.G1
	if qK == 0 {
		goto bw
	}
	bY = f0
	aV = f1
bx:
	qN = m.G1
	if qN == 0 {
		goto by
	}
	dY = bY
	ao = bX
bz:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(d == 22) != 0 {
		goto bA
	}
	Z = aT
bB:
	rm = m.G1
	if rm == 0 {
		goto bC
	}
	b2 = dY
	ap = aV
bD:
	rp = m.G1
	if rp == 0 {
		goto bE
	}
	b4 = b2
	aW = ao
	aX = Y
bF:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(d == 23) != 0 {
		goto bG
	}
	b5 = b4
bH:
	rv = m.G1
	if rv == 0 {
		goto bI
	}
	gh = b5
	gi = ap
bJ:
	b6 = gh
	aq = gi
	b7 = aW
	b8 = aX
d:
	if aq != 0 {
		goto bK
	}
	gj = G + 16
bL:
	rx = m.G1
	if rx != 0 {
		goto bM
	}
	gk = gj
bN:
	d1 = b6
	aY = aq
	aZ = b7
	a0 = b8
	a1 = Z
	b9 = gk
m:
	ry = m.G1
	if ry == 0 {
		goto bO
	}
	gm = b9
	gn = d1
bP:
	a2 = gm
	a3 = gn
	a4 = aY
	a5 = aZ
	a6 = a0
	a7 = a1
c:
	rA = m.G1
	if rA != 0 {
		goto bQ
	}
	gp = J
bR:
	ca = gp
	cb = a3
	aa = a4
	O = a5
	P = a6
	cc = a7
bS:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(d == 24) != 0 {
		goto bT
	}
	cd = ca
bU:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(d == 25) != 0 {
		goto bV
	}
	y = cb
bW:
	rH = m.G1
	if rH == 0 {
		goto bX
	}
	ce = cd
	ag = J
	A = cc
bY:
	rI = m.G1
	if A != 0 {
		goto bZ
	}
	gt = 1
b0:
	if gt != 0 {
		goto b1
	}
b2:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(d == 27) != 0 {
		goto b3
	}
b4:
	sd = m.G1
	if sd == 0 {
		goto b5
	}
	d3 = ce
b6:
	sf = m.G1
	if sf == 0 {
		goto b7
	}
	d4 = d3
b8:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(d == 28) != 0 {
		goto b9
	}
	S = aa
ca:
	sO = m.G1
	if sO == 0 {
		goto cb
	}
	ar = d4
	cj = ag
cc:
	sS = m.G1
	if sS == 0 {
		goto cd
	}
	cl = cj
	a8 = S
	a9 = O
ce:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(d == 29) != 0 {
		goto cf
	}
	cm = cl
cg:
	sY = m.G1
	if sY == 0 {
		goto ch
	}
	gL = ar
	gM = cm
ci:
	as = gL
	cn = gM
	co = a8
	cp = a9
e:
	s0 = m.G1
	if s0 != 0 {
		goto cj
	}
	gN = c + 16
	if as != 0 {
		goto ck
	}
	gO = gN
cl:
	gP = gN
	gQ = gO
cm:
	ba = gP
	d7 = co
	bb = cp
	cq = gQ
n:
	s1 = m.G1
	if s1 == 0 {
		goto cn
	}
	bc = cq
	bd = d7
co:
	s2 = m.G1
	if s2 == 0 {
		goto cp
	}
	gS = bc
cq:
	D = gS
	gT = ba
	z = bd
	cr = bb
	d8 = P
	be = q
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = m.G1
	if s3 == 0 {
		goto cs
	}
	d9 = gT
ct:
	s5 = m.G1
	if s5 == 0 {
		goto cu
	}
	eb = d9
	at = d8
cv:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(d == 30) != 0 {
		goto cw
	}
	T = cr
cx:
	tE = m.G1
	if tE == 0 {
		goto cy
	}
	au = eb
	cv = be
cz:
	tI = m.G1
	if tI == 0 {
		goto cA
	}
	cx = T
	bf = at
	bg = cv
cB:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(d == 31) != 0 {
		goto cC
	}
	cy = cx
cD:
	tO = m.G1
	if tO == 0 {
		goto cE
	}
	g8 = au
	g9 = cy
cF:
	av = g8
	cz = g9
	cA = bf
	cB = bg
f:
	tQ = m.G1
	if tQ != 0 {
		goto cG
	}
	ha = D + 16
	if av != 0 {
		goto cH
	}
	hb = ha
cI:
	hc = ha
	hd = hb
cJ:
	U = hc
	ab = cA
	Q = cB
	cC = hd
o:
	tR = m.G1
	if tR == 0 {
		goto cK
	}
	cD = cC
cL:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(d == 32) != 0 {
		goto cM
	}
	cE = cD
cN:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(d == 33) != 0 {
		goto cO
	}
	K = D
cP:
	up = m.G1
	if up == 0 {
		goto cQ
	}
	cG = cE
cR:
	uq = m.G1
	if A != 0 {
		goto cS
	}
	hl = 1
cT:
	if hl != 0 {
		goto cU
	}
cV:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(d == 35) != 0 {
		goto cW
	}
cX:
	uV = m.G1
	if uV == 0 {
		goto cY
	}
	cI = cG
cZ:
	uX = m.G1
	if uX == 0 {
		goto c0
	}
	cJ = cI
	aw = ab
c1:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(d == 36) != 0 {
		goto c2
	}
	V = U
c3:
	vw = m.G1
	if vw == 0 {
		goto c4
	}
	ax = cJ
	cN = Q
c5:
	vA = m.G1
	if vA == 0 {
		goto c6
	}
	cP = V
	bh = aw
	bi = cN
c7:
	vD = m.G1
	if base.B2i32(vD == 0)|base.B2i32(d == 37) != 0 {
		goto c8
	}
	cQ = cP
c9:
	vG = m.G1
	if vG == 0 {
		goto da
	}
	hE = ax
	hF = cQ
db:
	ay = hE
	cR = hF
	cS = bh
	cT = bi
g:
	if ay != 0 {
		goto dc
	}
	hG = z + 16
dd:
	vI = m.G1
	if vI != 0 {
		goto de
	}
	hH = hG
df:
	cU = ay
	bj = cR
	bk = cS
	bl = cT
	cV = hH
p:
	vJ = m.G1
	if vJ == 0 {
		goto dg
	}
	hJ = cU
	hK = cV
dh:
	cW = K
	cX = hJ
	cY = hK
	cZ = bj
	c0 = bk
	c1 = bl
h:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(d == 38) != 0 {
		goto di
	}
dj:
	ek = c
l:
	vN = m.G1
	if vN == 0 {
		goto dk
	}
dl:
	m.StepsLeft = b
	return
ab:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 52
	hP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	hR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(C)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(C)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(C)+32))
	hY = *(*int32)(unsafe.Add(a, uint32(C)+36))
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+40))
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+44))
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bm = hQ
	w = h2
	x = hR
	el = hS
	bn = hU
	bo = hT
	s = hV
	F = hW
	em = hX
	t = hY
	q = hZ
	W = h0
	u = h1
	goto ac
a:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = p
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 4
	vT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = o
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 52
	m.StepsLeft = b
	return
ad:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	d = h9
	goto ae
af:
	ib = m.G0
	en = ib - 16
	m.G0 = en
	ic = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = ic
	I = en
	goto ag
ah:
	eo = id
	goto ai
aj:
	ie = m.G1
	ep = 0
	if base.B2i32(ie == ep)|base.B2i32(d == ep) != 0 {
		goto dm
	}
	c2 = aA
dn:
	ii = m.G1
	if ii == 0 {
		goto do
	}
dp:
	X = c2
	goto ak
dm:
	m.StepsLeft = b - 1
	ig = Fn9884(m, 16913594, 15)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = w
		f = aA
		g = bn
		h = bo
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = 0
		goto a
	}
	c2 = ig
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[22])) = c2
	goto dp
al:
	ik = m.G1
	if ik == 2 {
		goto dq
	}
	bp = w
	c3 = X
dr:
	ir = m.G1
	is = m.G1
	if is == 2 {
		goto ds
	}
	er = 0
dt:
	if base.B2i32(ir == 0)|base.B2i32(er == 0) != 0 {
		goto du
	}
	es = bp
dv:
	iB = m.G1
	if iB == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ev = 1
	iL = m.G1
	if iL == ev {
		e = w
		f = X
		g = bn
		h = bo
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = ev
		goto a
	}
	aB = eu
	goto am
dq:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 8
	io = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(eq)))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bp = ip
	c3 = iq
	goto dr
dx:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bp
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = c3
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 8
	eu = 0
	goto q
ds:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	er = iy
	goto dt
du:
	m.StepsLeft = b - 1
	iz = Fn10580(m, bp, c3, 2)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto dx
	}
	es = iz
	goto dv
dw:
	eu = es
	goto q
an:
	aC = bn
	goto ao
ap:
	ew = iM
	goto aq
ar:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 2) != 0 {
		goto dy
	}
	ac = aC
dz:
	jp = m.G1
	if jp == 0 {
		goto dA
	}
	br = aB
dB:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(d == 3) != 0 {
		goto dC
	}
	eK = X
dD:
	eL = eK
	bu = ac
	v = br
	goto as
dy:
	c4 = 0
	iP = m.G1
	if iP == 2 {
		goto dE
	}
	ey = c4
	c5 = c4
dF:
	iW = m.G1
	if iW == 2 {
		goto dG
	}
	c6 = c4
dH:
	i3 = m.G1
	if i3 == 0 {
		goto dI
	}
	bq = ey
dJ:
	i5 = m.G1
	ez = 0
	if base.B2i32(i5 == ez)|base.B2i32(c6 == ez) != 0 {
		goto dK
	}
	L = bq
dL:
	i8 = m.G1
	if i8 == 0 {
		goto dM
	}
	c7 = c5
dN:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(c6 == 1) != 0 {
		goto dO
	}
dP:
	jd = m.G1
	if jd == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jo = m.G1
	if jo == 1 {
		e = w
		f = X
		g = aC
		h = aB
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = 2
		goto a
	}
	ac = eF
	goto dz
dE:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 8
	iT = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(ex)))
	iV = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = iU
	c5 = iV
	goto dF
s:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = eD
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eB
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = eC
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 8
	eF = 0
	goto r
dG:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	c6 = i2
	goto dH
dI:
	i4 = *(*int32)(unsafe.Add(a, _consts[23]))
	bq = i4
	goto dJ
dK:
	m.StepsLeft = b - 1
	i6 = Fn5542(m, bq, 8, 40)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		eB = bq
		eC = c5
		eD = 0
		goto s
	}
	L = i6
	goto dL
dM:
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 2
	i9 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i9 | 16777216
	c7 = L + 16
	goto dN
dO:
	m.StepsLeft = b - 1
	jb = Fn9306(m, c7, 19360304, 0)
	a = m.M
	b = m.StepsLeft
	eA = 1
	jc = m.G1
	if jc == eA {
		eB = L
		eC = c7
		eD = eA
		goto s
	}
	goto dP
dQ:
	je = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = je | 32768
	m.StepsLeft = b - 1
	Fn5548(m, L)
	a = m.M
	b = m.StepsLeft
	eF = L
	goto r
dA:
	if ac == 0 {
		goto t
	}
	if ac&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
t:
	br = ac
	goto dB
dC:
	jr = m.G1
	if jr == 2 {
		goto dR
	}
	bs = w
	c9 = X
	bt = br
dS:
	jz = m.G1
	if jz == 2 {
		goto dT
	}
	da = 0
dU:
	jG = m.G1
	eG = 0
	if base.B2i32(jG == eG)|base.B2i32(da == eG) != 0 {
		goto dV
	}
dW:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(da == 1) != 0 {
		goto dX
	}
dY:
	jL = m.G1
	if jL == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jV = m.G1
	if jV == 1 {
		e = w
		f = X
		g = ac
		h = br
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = 3
		goto a
	}
	eK = eJ
	goto dD
dR:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(c8)))
	jx = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bs = jw
	c9 = jx
	bt = jy
	goto dS
v:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = eI
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bs
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = bt
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 12
	eJ = 0
	goto u
dT:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	da = jF
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn10596(m, bs)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		eI = 0
		goto v
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	jJ = Fn10600(m, bs, c9, bt)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jK = m.G1
	if jK == eH {
		eI = eH
		goto v
	}
	goto dY
dZ:
	eJ = bt
	goto u
at:
	jX = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = jX
	goto au
av:
	eM = jY
	goto aw
ax:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(d == 4) != 0 {
		goto d0
	}
	dc = aD
d1:
	j2 = m.G1
	if j2 == 0 {
		goto d2
	}
d3:
	R = dc
	goto ay
d0:
	m.StepsLeft = b - 1
	j0 = Fn9884(m, 16913568, 25)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		e = w
		f = aD
		g = bu
		h = v
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = 4
		goto a
	}
	dc = j0
	goto d1
d2:
	*(*int32)(unsafe.Add(a, _consts[24])) = dc
	goto d3
az:
	j4 = m.G1
	if j4 == 2 {
		goto d4
	}
	bv = w
	dd = R
d5:
	kb = m.G1
	kc = m.G1
	if kc == 2 {
		goto d6
	}
	eO = 0
d7:
	if base.B2i32(kb == 0)|base.B2i32(eO == 0) != 0 {
		goto d8
	}
	eP = bv
d9:
	kl = m.G1
	if kl == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kv = m.G1
	if kv == 1 {
		e = w
		f = R
		g = bu
		h = v
		i = s
		j = F
		k = t
		l = q
		n = W
		o = u
		p = 5
		goto a
	}
	aE = eR
	goto aA
d4:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 8
	j8 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(eN)))
	ka = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	bv = j9
	dd = ka
	goto d5
eb:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bv
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = dd
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 8
	eR = 0
	goto w
d6:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	eO = ki
	goto d7
d8:
	m.StepsLeft = b - 1
	kj = Fn10580(m, bv, dd, 2)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		goto eb
	}
	eP = kj
	goto d9
ea:
	eR = eP
	goto w
aB:
	aF = bu
	goto aC
aD:
	eS = kw
	goto aE
aF:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 6) != 0 {
		goto ec
	}
	ad = aF
ed:
	k9 = m.G1
	if k9 == 0 {
		goto ee
	}
	ah = aE
ef:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 7) != 0 {
		goto eg
	}
	di = ad
eh:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 8) != 0 {
		goto ei
	}
	e9 = R
ej:
	dn = e9
	B = di
	r = ah
	goto aG
ec:
	de = 0
	kz = m.G1
	if kz == 2 {
		goto ek
	}
	eU = de
	df = de
el:
	kG = m.G1
	if kG == 2 {
		goto em
	}
	dg = de
en:
	kN = m.G1
	if kN == 0 {
		goto eo
	}
	bw = eU
ep:
	kP = m.G1
	eV = 0
	if base.B2i32(kP == eV)|base.B2i32(dg == eV) != 0 {
		goto eq
	}
	N = bw
er:
	kS = m.G1
	if kS == 0 {
		goto es
	}
	dh = df
et:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(dg == 1) != 0 {
		goto eu
	}
ev:
	kX = m.G1
	if kX == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k8 = m.G1
	if k8 == 1 {
		e = w
		f = R
		g = aF
		h = v
		i = s
		j = F
		k = t
		l = q
		n = aE
		o = u
		p = 6
		goto a
	}
	ad = e1
	goto ed
ek:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 8
	kD = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(eT)))
	kF = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eU = kE
	df = kF
	goto el
y:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eZ
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = eX
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = eY
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 8
	e1 = 0
	goto x
em:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	dg = kM
	goto en
eo:
	kO = *(*int32)(unsafe.Add(a, _consts[23]))
	bw = kO
	goto ep
eq:
	m.StepsLeft = b - 1
	kQ = Fn5542(m, bw, 8, 40)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		eX = bw
		eY = df
		eZ = 0
		goto y
	}
	N = kQ
	goto er
es:
	*(*int64)(unsafe.Add(a, uint32(N+12))) = 2
	kT = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = kT | 16777216
	dh = N + 16
	goto et
eu:
	m.StepsLeft = b - 1
	kV = Fn9306(m, dh, 19360304, 0)
	a = m.M
	b = m.StepsLeft
	eW = 1
	kW = m.G1
	if kW == eW {
		eX = N
		eY = dh
		eZ = eW
		goto y
	}
	goto ev
ew:
	kY = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = kY | 32768
	m.StepsLeft = b - 1
	Fn5548(m, N)
	a = m.M
	b = m.StepsLeft
	e1 = N
	goto x
ee:
	if ad == 0 {
		goto z
	}
	if ad&3 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 0
z:
	ah = ad
	goto ef
eg:
	lb = m.G1
	if lb == 2 {
		goto ex
	}
	bx = ah
ey:
	li = m.G1
	lj = m.G1
	if lj == 2 {
		goto ez
	}
	e2 = 0
eA:
	if base.B2i32(li == 0)|base.B2i32(e2 == 0) != 0 {
		goto eB
	}
eC:
	lr = m.G1
	if lr == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lC = m.G1
	if lC == 1 {
		e = w
		f = R
		g = ad
		h = v
		i = s
		j = F
		k = t
		l = q
		n = ah
		o = u
		p = 7
		goto a
	}
	di = e4
	goto eh
ex:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	bx = lh
	goto ey
eE:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = 0
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	e3 = 4
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + e3
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = bx
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + e3
	e4 = 0
	goto A
ez:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	e2 = lp
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn8255(m, bx)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		goto eE
	}
	goto eC
eD:
	e4 = bx
	goto A
ei:
	lE = m.G1
	if lE == 2 {
		goto eF
	}
	by = w
	dk = R
	bz = ah
eG:
	lM = m.G1
	if lM == 2 {
		goto eH
	}
	dl = 0
eI:
	lT = m.G1
	e5 = 0
	if base.B2i32(lT == e5)|base.B2i32(dl == e5) != 0 {
		goto eJ
	}
eK:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(dl == 1) != 0 {
		goto eL
	}
eM:
	lY = m.G1
	if lY == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mb = m.G1
	if mb == 1 {
		e = w
		f = R
		g = di
		h = v
		i = s
		j = F
		k = t
		l = q
		n = ah
		o = u
		p = 8
		goto a
	}
	e9 = e8
	goto ej
eF:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 12
	lI = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dj)))
	lK = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	by = lJ
	dk = lK
	bz = lL
	goto eG
C:
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e7
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = by
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bz
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 12
	e8 = 0
	goto B
eH:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	dl = lS
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn10596(m, by)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		e7 = 0
		goto C
	}
	goto eK
eL:
	m.StepsLeft = b - 1
	lW = Fn10600(m, by, dk, bz)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	lX = m.G1
	if lX == e6 {
		e7 = e6
		goto C
	}
	goto eM
eN:
	e8 = bz
	goto B
aH:
	do = 0
	md = m.G1
	if md == 2 {
		goto eO
	}
	dp = v
	bB = x
	fa = do
	fb = do
eP:
	mm = m.G1
	if mm == 2 {
		goto eQ
	}
	fc = do
eR:
	mt = m.G1
	if mt == 0 {
		goto eS
	}
	dr = fa
	bC = fb
eT:
	mv = m.G1
	fd = 0
	if base.B2i32(mv == fd)|base.B2i32(fc == fd) != 0 {
		goto eU
	}
	fe = bB
eV:
	my = m.G1
	if my == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mJ = m.G1
	if mJ == 1 {
		e = w
		f = dn
		g = B
		h = v
		i = s
		j = F
		k = t
		l = q
		n = r
		o = u
		p = 9
		goto a
	}
	ai = fg
	goto aI
eO:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 16
	mh = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(bA)))
	mj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	dp = mi
	bB = mj
	fa = ml
	fb = mk
	goto eP
eX:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dp
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dr
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 16
	fg = 0
	goto D
eQ:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	fc = ms
	goto eR
eS:
	mu = m.G0
	dq = mu - 16
	m.G0 = dq
	dr = dq + 12
	bC = dq
	goto eT
eU:
	m.StepsLeft = b - 1
	mw = Fn5913(m, dp, bB, dr)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto eX
	}
	fe = mw
	goto eV
eW:
	mz = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.G0 = bC + 16
	if fe != 0 {
		goto eY
	}
	ff = 2
eZ:
	fg = ff
	goto D
eY:
	ff = mz
	goto eZ
aJ:
	bE = dn
	goto aK
aL:
	fh = mK
	goto aM
aN:
	m.StepsLeft = b - 1
	mN = Fn5201(m, x)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = w
		f = bE
		g = B
		h = v
		i = s
		j = ai
		k = t
		l = q
		n = r
		o = u
		p = 10
		goto a
	}
	aG = mN
	goto aO
aP:
	bF = 0
	mQ = m.G1
	if mQ == 2 {
		goto e0
	}
	fi = bF
	fj = bF
	fk = bF
e1:
	mY = m.G1
	if mY == 2 {
		goto e2
	}
	aj = bF
e3:
	m5 = m.G1
	if m5 == 0 {
		goto e4
	}
	dt = fi
	aH = fj
	ae = fk
e5:
	m8 = m.G1
	if m8 == 0 {
		goto e6
	}
	bG = dt
e7:
	m9 = m.G1
	fl = 0
	if base.B2i32(m9 == fl)|base.B2i32(aj == fl) != 0 {
		goto e8
	}
	bH = aH
e9:
	nc = m.G1
	if nc == 0 {
		goto fa
	}
	aI = bG
	du = bH
fb:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aj == 1) != 0 {
		goto fc
	}
	dv = du
fd:
	ng = m.G1
	if ng == 0 {
		goto fe
	}
	dx = dv
ff:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(aj == 2) != 0 {
		goto fg
	}
	dy = aI
fh:
	nk = m.G1
	if nk == 0 {
		goto fi
	}
	fo = dy
fj:
	aJ = fo
	ak = dx
i:
	nm = m.G1
	if nm != 0 {
		goto fk
	}
	bI = aJ & 1
fl:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aj == 3) != 0 {
		goto fm
	}
	bJ = bI
fn:
	nq = m.G1
	if nq != 0 {
		goto fo
	}
	dz = bJ + 32
fp:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(aj == 4) != 0 {
		goto fq
	}
	fq = ak
fr:
	nu = m.G1
	if nu == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nE = m.G1
	if nE == 1 {
		e = w
		f = aG
		g = B
		h = v
		i = s
		j = ai
		k = t
		l = q
		n = r
		o = u
		p = 11
		goto a
	}
	c = fr
	goto aQ
e0:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 12
	mU = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(ds)))
	mW = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	mX = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	fi = mV
	fj = mX
	fk = mW
	goto e1
b:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = aN
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aK
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = aM
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 12
	fr = 0
	goto E
e2:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	aj = m4
	goto e3
e4:
	m6 = *(*int32)(unsafe.Add(a, _consts[25]))
	m7 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	dt = 0
	aH = base.B2i32(m7 != 1)
	ae = m6
	goto e5
e6:
	if aH != 0 {
		aJ = dt
		ak = aH
		goto i
	}
	bG = 0
	goto e7
e8:
	m.StepsLeft = b - 1
	na = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		aK = bG
		aL = aH
		aM = ae
		aN = 0
		goto b
	}
	bH = na
	goto e9
fa:
	fm = base.B2i32(bH == 0)
	if bH == 0 {
		aJ = bG
		ak = fm
		goto i
	}
	aI = 0
	du = fm
	goto fb
fc:
	m.StepsLeft = b - 1
	ne = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	fn = 1
	nf = m.G1
	if nf == fn {
		aK = aI
		aL = du
		aM = ae
		aN = fn
		goto b
	}
	dv = ne
	goto fd
fe:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+72))))
	if dw != 0 {
		aJ = aI
		ak = dw
		goto i
	}
	dx = dw
	goto ff
fg:
	m.StepsLeft = b - 1
	ni = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		aK = aI
		aL = dx
		aM = ae
		aN = 2
		goto b
	}
	dy = ni
	goto fh
fi:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dy+73))))
	fo = nl ^ 1
	goto fj
fk:
	bI = aJ
	goto fl
fm:
	fp = 3
	m.StepsLeft = b - 1
	no = Fn4311(m, fp, ae, bI, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		aK = bI
		aL = ak
		aM = ae
		aN = fp
		goto b
	}
	bJ = no
	goto fn
fo:
	dz = ae
	goto fp
fq:
	m.StepsLeft = b - 1
	ns = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		aK = bJ
		aL = ak
		aM = dz
		aN = 4
		goto b
	}
	fq = ns
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(dz))) = fq
	fr = bJ
	goto E
aR:
	nG = m.G1
	if nG == 2 {
		goto ft
	}
	bK = c
	dB = aG
fu:
	nN = m.G1
	nO = m.G1
	if nO == 2 {
		goto fv
	}
	ft = 0
fw:
	if base.B2i32(nN == 0)|base.B2i32(ft == 0) != 0 {
		goto fx
	}
	fv = bK
fy:
	nX = m.G1
	if nX == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	n7 = m.G1
	if n7 == 1 {
		e = w
		f = aG
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 12
		goto a
	}
	fy = fx
	goto aS
ft:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 8
	nK = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(fs)))
	nM = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	bK = nL
	dB = nM
	goto fu
fA:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = fu
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bK
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dB
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 8
	fx = 0
	goto F
fv:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ft = nU
	goto fw
fx:
	fu = 0
	m.StepsLeft = b - 1
	nV = Fn4309(m, bK, dB, fu)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		goto fA
	}
	fv = nV
	goto fy
fz:
	fx = fv
	goto F
aT:
	if c == 0 {
		goto G
	}
	if c&3 != 0 {
		goto G
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n9 | 8192
G:
	oa = *(*int32)(unsafe.Add(a, _consts[27]))
	aO = oa
	goto aU
aV:
	fz = ob
	goto aW
aX:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 13) != 0 {
		goto fB
	}
	dC = aO
fC:
	of = m.G1
	if of == 0 {
		goto fD
	}
fE:
	bL = dC
	goto aY
fB:
	m.StepsLeft = b - 1
	od = Fn9884(m, 16913610, 17)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		e = w
		f = aO
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 13
		goto a
	}
	dC = od
	goto fC
fD:
	*(*int32)(unsafe.Add(a, _consts[27])) = dC
	goto fE
aZ:
	oh = m.G1
	if oh == 2 {
		goto fF
	}
	bM = c
	dE = bL
	bN = x
fG:
	op = m.G1
	if op == 2 {
		goto fH
	}
	dF = 0
fI:
	ow = m.G1
	fA = 0
	if base.B2i32(ow == fA)|base.B2i32(dF == fA) != 0 {
		goto fJ
	}
fK:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(dF == 1) != 0 {
		goto fL
	}
fM:
	oB = m.G1
	if oB == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oL = m.G1
	if oL == 1 {
		e = w
		f = bL
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 14
		goto a
	}
	fE = fD
	goto a0
fF:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 12
	ol = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(ol)))
	om = *(*int32)(unsafe.Add(a, uint32(dD)))
	on = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	bM = om
	dE = on
	bN = oo
	goto fG
I:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = fC
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bM
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bN
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 12
	fD = 0
	goto H
fH:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	dF = ov
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn10596(m, bM)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		fC = 0
		goto I
	}
	goto fK
fL:
	m.StepsLeft = b - 1
	oz = Fn10600(m, bM, dE, bN)
	a = m.M
	b = m.StepsLeft
	fB = 1
	oA = m.G1
	if oA == fB {
		fC = fB
		goto I
	}
	goto fM
fN:
	fD = bN
	goto H
a1:
	oN = *(*int32)(unsafe.Add(a, _consts[28]))
	aP = oN
	goto a2
a3:
	fF = oO
	goto a4
a5:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 15) != 0 {
		goto fO
	}
	dH = aP
fP:
	oS = m.G1
	if oS == 0 {
		goto fQ
	}
fR:
	al = dH
	goto a6
fO:
	m.StepsLeft = b - 1
	oQ = Fn9884(m, 16913553, 14)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		e = w
		f = aP
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 15
		goto a
	}
	dH = oQ
	goto fP
fQ:
	*(*int32)(unsafe.Add(a, _consts[28])) = dH
	goto fR
a7:
	oU = m.G1
	if oU == 2 {
		goto fS
	}
	bO = c
	dJ = al
	bP = w
fT:
	o2 = m.G1
	if o2 == 2 {
		goto fU
	}
	dK = 0
fV:
	o9 = m.G1
	fG = 0
	if base.B2i32(o9 == fG)|base.B2i32(dK == fG) != 0 {
		goto fW
	}
fX:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(dK == 1) != 0 {
		goto fY
	}
fZ:
	pe = m.G1
	if pe == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	po = m.G1
	if po == 1 {
		e = w
		f = al
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 16
		goto a
	}
	fK = fJ
	goto a8
fS:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 12
	oY = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = *(*int32)(unsafe.Add(a, uint32(dI)))
	o0 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	bO = oZ
	dJ = o0
	bP = o1
	goto fT
K:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = fI
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bO
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = bP
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 12
	fJ = 0
	goto J
fU:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	dK = o8
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn10596(m, bO)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		fI = 0
		goto K
	}
	goto fX
fY:
	m.StepsLeft = b - 1
	pc = Fn10600(m, bO, dJ, bP)
	a = m.M
	b = m.StepsLeft
	fH = 1
	pd = m.G1
	if pd == fH {
		fI = fH
		goto K
	}
	goto fZ
f0:
	fJ = bP
	goto J
a9:
	pq = *(*int32)(unsafe.Add(a, _consts[29]))
	aQ = pq
	goto ba
bb:
	fL = pr
	goto bc
bd:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(d == 17) != 0 {
		goto f1
	}
	dM = aQ
f2:
	pv = m.G1
	if pv == 0 {
		goto f3
	}
f4:
	aR = dM
	goto be
f1:
	m.StepsLeft = b - 1
	pt = Fn9884(m, 16913628, 18)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		e = aQ
		f = al
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 17
		goto a
	}
	dM = pt
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[29])) = dM
	goto f4
bf:
	m.StepsLeft = b - 1
	px = Fn11455(m)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		e = aR
		f = al
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 18
		goto a
	}
	am = px
	goto bg
bh:
	pA = m.G1
	if pA == 2 {
		goto f5
	}
	bQ = c
	dO = aR
	bR = am
f6:
	pI = m.G1
	if pI == 2 {
		goto f7
	}
	dP = 0
f8:
	pP = m.G1
	fM = 0
	if base.B2i32(pP == fM)|base.B2i32(dP == fM) != 0 {
		goto f9
	}
ga:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(dP == 1) != 0 {
		goto gb
	}
gc:
	pU = m.G1
	if pU == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p4 = m.G1
	if p4 == 1 {
		e = aR
		f = am
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 19
		goto a
	}
	dR = fP
	goto bi
f5:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 12
	pE = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(dN)))
	pG = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	bQ = pF
	dO = pG
	bR = pH
	goto f6
M:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = fO
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = bR
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 12
	fP = 0
	goto L
f7:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	dP = pO
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn10596(m, bQ)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		fO = 0
		goto M
	}
	goto ga
gb:
	m.StepsLeft = b - 1
	pS = Fn10600(m, bQ, dO, bR)
	a = m.M
	b = m.StepsLeft
	fN = 1
	pT = m.G1
	if pT == fN {
		fO = fN
		goto M
	}
	goto gc
gd:
	fP = bR
	goto L
bj:
	m.StepsLeft = b - 1
	p6 = Fn5930(m, v, x, c)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		e = dR
		f = am
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 20
		goto a
	}
	fQ = p6
	goto bk
bl:
	aS = fQ
	goto bm
bn:
	dS = 0
	qa = m.G1
	if qa == 2 {
		goto ge
	}
	dT = r
	bT = aS
	fR = dS
	fS = dS
gf:
	qj = m.G1
	if qj == 2 {
		goto gg
	}
	fT = dS
gh:
	qq = m.G1
	if qq == 0 {
		goto gi
	}
	dV = fR
	bU = fS
gj:
	qs = m.G1
	fU = 0
	if base.B2i32(qs == fU)|base.B2i32(fT == fU) != 0 {
		goto gk
	}
	fV = bT
gl:
	qv = m.G1
	if qv == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	qG = m.G1
	if qG == 1 {
		e = aS
		f = am
		g = B
		h = v
		i = s
		j = c
		k = t
		l = q
		n = r
		o = u
		p = 21
		goto a
	}
	J = fX
	goto bo
ge:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 16
	qe = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(qe)))
	qf = *(*int32)(unsafe.Add(a, uint32(bS)))
	qg = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	dT = qf
	bT = qg
	fR = qi
	fS = qh
	goto gf
gn:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dT
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dV
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 16
	fX = 0
	goto N
gg:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 4
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	fT = qp
	goto gh
gi:
	qr = m.G0
	dU = qr - 16
	m.G0 = dU
	dV = dU + 12
	bU = dU
	goto gj
gk:
	m.StepsLeft = b - 1
	qt = Fn5913(m, dT, bT, dV)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		goto gn
	}
	fV = qt
	goto gl
gm:
	qw = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	m.G0 = bU + 16
	if fV != 0 {
		goto gp
	}
	fW = 2
gq:
	fX = fW
	goto N
gp:
	fW = qw
	goto gq
bp:
	an = B
	goto bq
br:
	if an != 0 {
		ca = aS
		cb = an
		aa = v
		O = s
		P = t
		cc = u
		goto bS
	}
	bW = base.B2i32(J == 0)
	goto bs
bt:
	if bW != 0 {
		a2 = bW
		a3 = an
		a4 = v
		a5 = s
		a6 = t
		a7 = u
		goto c
	}
	fY = J & 3
	if fY != 0 {
		a2 = fY
		a3 = an
		a4 = v
		a5 = s
		a6 = t
		a7 = u
		goto c
	}
	fZ = J
	goto bu
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	qL = base.B2i32(aU&31 != 28)
	if aU&31 != 28 {
		a2 = G
		a3 = qL
		a4 = aU
		a5 = bX
		a6 = Y
		a7 = aT
		goto c
	}
	qM = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c == qM {
		ek = c
		goto l
	}
	bY = base.B2i32(aU&65536 == 0)
	aV = aU
	goto bx
by:
	if bY == 0 {
		goto gr
	}
	f2 = bY
	f3 = bX
gs:
	d1 = f2
	aY = aV
	aZ = f3
	a0 = Y
	a1 = aT
	b9 = G + 16
	goto m
gt:
	dY = dX
	ao = dW
	goto bz
gr:
	dW = G + 96
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX != 0 {
		goto gt
	}
	f2 = dX
	f3 = dW
	goto gs
bA:
	dZ = 0
	qP = m.G1
	if qP == 2 {
		goto gu
	}
	f5 = dZ
	f6 = dZ
gv:
	qW = m.G1
	if qW == 2 {
		goto gw
	}
	f7 = dZ
gx:
	q3 = m.G1
	if q3 == 0 {
		goto gy
	}
	bZ = f5
	b0 = f6
gz:
	q6 = m.G1
	if q6 == 0 {
		goto gA
	}
	b1 = bZ
gB:
	q8 = m.G1
	ga = 0
	if base.B2i32(q8 == ga)|base.B2i32(f7 == ga) != 0 {
		goto gC
	}
	gb = b1
gD:
	d0 = gb
O:
	rb = m.G1
	if rb == 0 {
		goto gE
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	rl = m.G1
	if rl == 1 {
		e = G
		f = J
		g = dY
		h = aV
		i = ao
		j = c
		k = Y
		l = q
		n = r
		o = aT
		p = 22
		goto a
	}
	Z = gd
	goto bB
gu:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 8
	qT = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(qT)))
	qU = *(*int32)(unsafe.Add(a, uint32(f4)))
	qV = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = qU
	f6 = qV
	goto gv
gF:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = 0
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = b1
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = b0
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 8
	gd = 0
	goto P
gw:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	f7 = q2
	goto gx
gy:
	q4 = m.G0
	f8 = q4 - 16
	m.G0 = f8
	q5 = *(*int32)(unsafe.Add(a, _consts[30]))
	bZ = q5
	b0 = f8
	goto gz
gA:
	if bZ == 0 {
		goto gG
	}
	q7 = *(*int32)(unsafe.Add(a, _consts[31]))
	if q7 == 0 {
		d0 = bZ
		goto O
	}
	m.StepsLeft = b - 1
	f9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = f9
	b1 = f9
	goto gB
gG:
	d0 = 20100960
	goto O
gC:
	m.StepsLeft = b - 1
	q9 = Fn11085(m, b1)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto gF
	}
	gb = q9
	goto gD
gE:
	m.G0 = b0 + 16
	gd = d0
	goto P
bC:
	if Z == 0 {
		goto Q
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(Z+72))))
	if rn != 0 {
		goto Q
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(Z+73))))
	if ge == 0 {
		d1 = ge
		aY = aV
		aZ = ao
		a0 = Y
		a1 = Z
		b9 = G + 16
		goto m
	}
Q:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	gf = 0
	b2 = base.B2i32(ro&1 == gf)
	ap = gf
	goto bD
bE:
	if b2 != 0 {
		b6 = b2
		aq = ap
		b7 = ao
		b8 = Y
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	rq = base.B2i32(b3 == 0)
	if b3 == 0 {
		b6 = rq
		aq = ap
		b7 = b3
		b8 = Y
		goto d
	}
	rr = *(*int32)(unsafe.Add(a, uint32(Z)))
	b4 = rr
	aW = b3
	aX = I + 12
	goto bF
bG:
	m.StepsLeft = b - 1
	rt = Fn9322(m, aW, b4, aX)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		e = G
		f = J
		g = b4
		h = ap
		i = aW
		j = c
		k = aX
		l = q
		n = r
		o = Z
		p = 23
		goto a
	}
	b5 = rt
	goto bH
bI:
	gg = base.B2i32(b5 == 0)
	if b5 == 0 {
		b6 = gg
		aq = ap
		b7 = aW
		b8 = aX
		goto d
	}
	rw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gh = gg
	gi = rw
	goto bJ
bK:
	gj = aq
	goto bL
bM:
	gk = G
	goto bN
bO:
	af = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	rz = base.B2i32(af == 0)
	if af == 0 {
		a2 = af
		a3 = rz
		a4 = aY
		a5 = aZ
		a6 = a0
		a7 = a1
		goto c
	}
	gl = base.B2i32(af&3 == 0)
	if af&3 == 0 {
		G = af
		f0 = gl
		f1 = aY
		bX = aZ
		Y = a0
		aT = a1
		goto bv
	}
	gm = af
	gn = gl
	goto bP
bQ:
	gp = a2
	goto bR
bT:
	m.StepsLeft = b - 1
	rC = Fn5201(m, ca)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		e = ca
		f = J
		g = cb
		h = aa
		i = O
		j = c
		k = P
		l = q
		n = r
		o = cc
		p = 24
		goto a
	}
	cd = rC
	goto bU
bV:
	m.StepsLeft = b - 1
	rF = Fn4340(m, c, cd)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		e = cd
		f = J
		g = cb
		h = aa
		i = O
		j = c
		k = P
		l = q
		n = r
		o = cc
		p = 25
		goto a
	}
	y = rF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(y - -64))) = x
	gq = 0
	gr = base.B2i32(x == gq)
	gs = base.B2i32(x&3 != gq)
	ce = gr
	ag = gs
	A = gr | gs
	goto bY
bZ:
	gt = rI
	goto b0
b1:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(d == 26) != 0 {
		goto gH
	}
gI:
	goto b2
gH:
	m.StepsLeft = b - 1
	Fn5546(m, y, x)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		e = ce
		f = ag
		g = y
		h = aa
		i = O
		j = c
		k = P
		l = q
		n = r
		o = A
		p = 26
		goto a
	}
	goto gI
b3:
	rM = m.G1
	if rM == 2 {
		goto gJ
	}
	cf = x
	d2 = y
gK:
	rT = m.G1
	if rT == 2 {
		goto gL
	}
	gv = 0
gM:
	r0 = m.G1
	if r0 == 0 {
		goto gN
	}
gO:
	r1 = m.G1
	gw = 0
	if base.B2i32(r1 == gw)|base.B2i32(gv == gw) != 0 {
		goto gP
	}
j:
	sc = m.G1
	if sc == 1 {
		e = ce
		f = ag
		g = y
		h = aa
		i = O
		j = c
		k = P
		l = q
		n = r
		o = A
		p = 27
		goto a
	}
	goto b4
gJ:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 8
	rQ = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = *(*int32)(unsafe.Add(a, uint32(gu)))
	rS = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	cf = rR
	d2 = rS
	goto gK
gQ:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = 0
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 4
	r8 = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cf
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = d2
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 8
	goto j
gL:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	gv = rZ
	goto gM
gN:
	switch cf {
	case 0, 10:
		goto j
	default:
	}
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn4302(m, cf, d2)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		goto gQ
	}
	goto j
b5:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	d3 = base.B2i32(se&1 == 0)
	goto b6
b7:
	if d3 == 0 {
		goto gR
	}
gS:
	ba = ag
	d7 = aa
	bb = O
	cq = c + 16
	goto n
gT:
	d4 = gy
	goto b8
gR:
	gy = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if gy != 0 {
		goto gT
	}
	goto gS
b9:
	d5 = 0
	sh = m.G1
	if sh == 2 {
		goto gU
	}
	gA = d5
	gB = d5
gV:
	so = m.G1
	if so == 2 {
		goto gW
	}
	gC = d5
gX:
	sv = m.G1
	if sv == 0 {
		goto gY
	}
	cg = gA
	ch = gB
gZ:
	sy = m.G1
	if sy == 0 {
		goto g0
	}
	ci = cg
g1:
	sA = m.G1
	gF = 0
	if base.B2i32(sA == gF)|base.B2i32(gC == gF) != 0 {
		goto g2
	}
	gG = ci
g3:
	d6 = gG
R:
	sD = m.G1
	if sD == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sN = m.G1
	if sN == 1 {
		e = d4
		f = ag
		g = y
		h = aa
		i = O
		j = c
		k = P
		l = q
		n = r
		o = A
		p = 28
		goto a
	}
	S = gI
	goto ca
gU:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 8
	sl = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(sl)))
	sm = *(*int32)(unsafe.Add(a, uint32(gz)))
	sn = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	gA = sm
	gB = sn
	goto gV
g5:
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = 0
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 4
	sJ = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ci
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = ch
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 8
	gI = 0
	goto S
gW:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 4
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	gC = su
	goto gX
gY:
	sw = m.G0
	gD = sw - 16
	m.G0 = gD
	sx = *(*int32)(unsafe.Add(a, _consts[30]))
	cg = sx
	ch = gD
	goto gZ
g0:
	if cg == 0 {
		goto g6
	}
	sz = *(*int32)(unsafe.Add(a, _consts[31]))
	if sz == 0 {
		d6 = cg
		goto R
	}
	m.StepsLeft = b - 1
	gE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = gE
	ci = gE
	goto g1
g6:
	d6 = 20100960
	goto R
g2:
	m.StepsLeft = b - 1
	sB = Fn11085(m, ci)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		goto g5
	}
	gG = sB
	goto g3
g4:
	m.G0 = ch + 16
	gI = d6
	goto S
cb:
	if S == 0 {
		goto T
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(S+72))))
	if sP != 0 {
		goto T
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	if sQ == 0 {
		ba = ag
		d7 = S
		bb = O
		cq = c + 16
		goto n
	}
T:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gJ = 0
	ar = gJ
	cj = base.B2i32(sR&1 == gJ)
	goto cc
cd:
	if cj != 0 {
		as = ar
		cn = cj
		co = S
		cp = O
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+96)))
	sT = base.B2i32(ck == 0)
	if ck == 0 {
		as = ar
		cn = ck
		co = S
		cp = sT
		goto e
	}
	sU = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = ck
	a8 = sU
	a9 = I + 12
	goto ce
cf:
	m.StepsLeft = b - 1
	sW = Fn9322(m, cl, a8, a9)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		e = ar
		f = cl
		g = y
		h = a8
		i = a9
		j = c
		k = P
		l = q
		n = r
		o = A
		p = 29
		goto a
	}
	cm = sW
	goto cg
ch:
	gK = base.B2i32(cm == 0)
	if cm == 0 {
		as = ar
		cn = gK
		co = a8
		cp = a9
		goto e
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gL = sZ
	gM = gK
	goto ci
cj:
	gP = cn
	gQ = as
	goto cm
ck:
	gO = as
	goto cl
cn:
	gR = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	bc = base.B2i32(gR == 0)
	bd = gR
	goto co
cp:
	if bc != 0 {
		cW = bc
		cX = ba
		cY = bd
		cZ = bb
		c0 = P
		c1 = q
		goto h
	}
	if x == bd {
		cW = bc
		cX = ba
		cY = bd
		cZ = bb
		c0 = P
		c1 = q
		goto h
	}
	gS = y
	goto cq
cs:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	d9 = base.B2i32(s4&1 == 0)
	goto ct
cu:
	if d9 == 0 {
		goto g7
	}
	gV = d8
g8:
	U = cr
	ab = gV
	Q = be
	cC = D + 16
	goto o
g9:
	eb = gU
	at = ea
	goto cv
g7:
	ea = D + 96
	gU = *(*int32)(unsafe.Add(a, uint32(ea)))
	if gU != 0 {
		goto g9
	}
	gV = ea
	goto g8
cw:
	ec = 0
	s7 = m.G1
	if s7 == 2 {
		goto ha
	}
	gX = ec
	gY = ec
hb:
	te = m.G1
	if te == 2 {
		goto hc
	}
	gZ = ec
hd:
	tl = m.G1
	if tl == 0 {
		goto he
	}
	cs = gX
	ct = gY
hf:
	to = m.G1
	if to == 0 {
		goto hg
	}
	cu = cs
hh:
	tq = m.G1
	g2 = 0
	if base.B2i32(tq == g2)|base.B2i32(gZ == g2) != 0 {
		goto hi
	}
	g3 = cu
hj:
	ed = g3
U:
	tt = m.G1
	if tt == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	tD = m.G1
	if tD == 1 {
		e = D
		f = eb
		g = y
		h = z
		i = cr
		j = c
		k = at
		l = be
		n = r
		o = A
		p = 30
		goto a
	}
	T = g5
	goto cx
ha:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 8
	tb = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(tb)))
	tc = *(*int32)(unsafe.Add(a, uint32(gW)))
	td = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	gX = tc
	gY = td
	goto hb
hl:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = 0
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 4
	tz = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cu
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = ct
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 8
	g5 = 0
	goto V
hc:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 4
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	gZ = tk
	goto hd
he:
	tm = m.G0
	g0 = tm - 16
	m.G0 = g0
	tn = *(*int32)(unsafe.Add(a, _consts[30]))
	cs = tn
	ct = g0
	goto hf
hg:
	if cs == 0 {
		goto hm
	}
	tp = *(*int32)(unsafe.Add(a, _consts[31]))
	if tp == 0 {
		ed = cs
		goto U
	}
	m.StepsLeft = b - 1
	g1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = g1
	cu = g1
	goto hh
hm:
	ed = 20100960
	goto U
hi:
	m.StepsLeft = b - 1
	tr = Fn11085(m, cu)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		goto hl
	}
	g3 = tr
	goto hj
hk:
	m.G0 = ct + 16
	g5 = ed
	goto V
cy:
	if T == 0 {
		goto W
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if tF != 0 {
		goto W
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if tG == 0 {
		U = T
		ab = at
		Q = be
		cC = D + 16
		goto o
	}
W:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	g6 = 0
	au = g6
	cv = base.B2i32(tH&1 == g6)
	goto cz
cA:
	if cv != 0 {
		av = au
		cz = T
		cA = at
		cB = cv
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(at)))
	tJ = base.B2i32(cw == 0)
	if cw == 0 {
		av = au
		cz = T
		cA = cw
		cB = tJ
		goto f
	}
	tK = *(*int32)(unsafe.Add(a, uint32(T)))
	cx = tK
	bf = cw
	bg = I + 12
	goto cB
cC:
	m.StepsLeft = b - 1
	tM = Fn9322(m, bf, cx, bg)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		e = D
		f = au
		g = y
		h = z
		i = cx
		j = c
		k = bf
		l = bg
		n = r
		o = A
		p = 31
		goto a
	}
	cy = tM
	goto cD
cE:
	g7 = base.B2i32(cy == 0)
	if cy == 0 {
		av = au
		cz = g7
		cA = bf
		cB = bg
		goto f
	}
	tP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g8 = tP
	g9 = g7
	goto cF
cG:
	hc = cz
	hd = av
	goto cJ
cH:
	hb = av
	goto cI
cK:
	tS = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = tS
	goto cL
cM:
	m.StepsLeft = b - 1
	tU = Fn4340(m, z, cD)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		e = D
		f = cD
		g = y
		h = z
		i = U
		j = c
		k = ab
		l = Q
		n = r
		o = A
		p = 32
		goto a
	}
	cE = tU
	goto cN
cO:
	tX = m.G1
	if tX == 2 {
		goto hn
	}
	cF = D
	ee = cE
ho:
	t4 = m.G1
	t5 = m.G1
	if t5 == 2 {
		goto hp
	}
	hf = 0
hq:
	if base.B2i32(t4 == 0)|base.B2i32(hf == 0) != 0 {
		goto hr
	}
	hh = cF
hs:
	ue = m.G1
	if ue == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	uo = m.G1
	if uo == 1 {
		e = D
		f = cE
		g = y
		h = z
		i = U
		j = c
		k = ab
		l = Q
		n = r
		o = A
		p = 33
		goto a
	}
	K = hj
	goto cP
hn:
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 - 8
	t1 = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(t1)))
	t2 = *(*int32)(unsafe.Add(a, uint32(he)))
	t3 = *(*int32)(unsafe.Add(a, uint32(he)+4))
	cF = t2
	ee = t3
	goto ho
hu:
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = hg
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 4
	uk = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cF
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = ee
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 8
	hj = 0
	goto X
hp:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 4
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	hf = ub
	goto hq
hr:
	hg = 0
	m.StepsLeft = b - 1
	uc = Fn4309(m, cF, ee, hg)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		goto hu
	}
	hh = uc
	goto hs
ht:
	hj = hh
	goto X
cQ:
	hk = K - -64
	*(*int32)(unsafe.Add(a, uint32(hk))) = x
	cG = hk
	goto cR
cS:
	hl = uq
	goto cT
cU:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(d == 34) != 0 {
		goto hv
	}
hw:
	goto cV
hv:
	m.StepsLeft = b - 1
	Fn5546(m, K, x)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		e = K
		f = cG
		g = y
		h = z
		i = U
		j = c
		k = ab
		l = Q
		n = r
		o = A
		p = 34
		goto a
	}
	goto hw
cW:
	uu = m.G1
	if uu == 2 {
		goto hx
	}
	cH = x
	ef = K
hy:
	uB = m.G1
	if uB == 2 {
		goto hz
	}
	hn = 0
hA:
	uI = m.G1
	if uI == 0 {
		goto hB
	}
hC:
	uJ = m.G1
	ho = 0
	if base.B2i32(uJ == ho)|base.B2i32(hn == ho) != 0 {
		goto hD
	}
k:
	uU = m.G1
	if uU == 1 {
		e = K
		f = cG
		g = y
		h = z
		i = U
		j = c
		k = ab
		l = Q
		n = r
		o = A
		p = 35
		goto a
	}
	goto cX
hx:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 8
	uy = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(uy)))
	uz = *(*int32)(unsafe.Add(a, uint32(hm)))
	uA = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	cH = uz
	ef = uA
	goto hy
hE:
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = 0
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 4
	uQ = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = cH
	*(*int32)(unsafe.Add(a, uint32(hp)+4)) = ef
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 8
	goto k
hz:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 4
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	hn = uH
	goto hA
hB:
	switch cH {
	case 0, 10:
		goto k
	default:
	}
	goto hC
hD:
	m.StepsLeft = b - 1
	Fn4302(m, cH, ef)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		goto hE
	}
	goto k
cY:
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	cI = base.B2i32(uW&1 == 0)
	goto cZ
c0:
	if cI == 0 {
		goto hF
	}
	hq = cI
	hr = ab
hG:
	cU = hq
	bj = U
	bk = hr
	bl = Q
	cV = z + 16
	goto p
hH:
	cJ = eh
	aw = eg
	goto c1
hF:
	eg = z + 96
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if eh != 0 {
		goto hH
	}
	hq = eh
	hr = eg
	goto hG
c2:
	ei = 0
	uZ = m.G1
	if uZ == 2 {
		goto hI
	}
	ht = ei
	hu = ei
hJ:
	u6 = m.G1
	if u6 == 2 {
		goto hK
	}
	hv = ei
hL:
	vd = m.G1
	if vd == 0 {
		goto hM
	}
	cK = ht
	cL = hu
hN:
	vg = m.G1
	if vg == 0 {
		goto hO
	}
	cM = cK
hP:
	vi = m.G1
	hy = 0
	if base.B2i32(vi == hy)|base.B2i32(hv == hy) != 0 {
		goto hQ
	}
	hz = cM
hR:
	ej = hz
Y:
	vl = m.G1
	if vl == 0 {
		goto hS
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	vv = m.G1
	if vv == 1 {
		e = K
		f = cJ
		g = y
		h = z
		i = U
		j = c
		k = aw
		l = Q
		n = r
		o = A
		p = 36
		goto a
	}
	V = hB
	goto c3
hI:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 8
	u3 = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = *(*int32)(unsafe.Add(a, uint32(hs)))
	u5 = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	ht = u4
	hu = u5
	goto hJ
hT:
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = 0
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 4
	vr = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = cM
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = cL
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + 8
	hB = 0
	goto Z
hK:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	hv = vc
	goto hL
hM:
	ve = m.G0
	hw = ve - 16
	m.G0 = hw
	vf = *(*int32)(unsafe.Add(a, _consts[30]))
	cK = vf
	cL = hw
	goto hN
hO:
	if cK == 0 {
		goto hU
	}
	vh = *(*int32)(unsafe.Add(a, _consts[31]))
	if vh == 0 {
		ej = cK
		goto Y
	}
	m.StepsLeft = b - 1
	hx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = hx
	cM = hx
	goto hP
hU:
	ej = 20100960
	goto Y
hQ:
	m.StepsLeft = b - 1
	vj = Fn11085(m, cM)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		goto hT
	}
	hz = vj
	goto hR
hS:
	m.G0 = cL + 16
	hB = ej
	goto Z
c4:
	if V == 0 {
		goto aa
	}
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(V+72))))
	if vx != 0 {
		goto aa
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(V+73))))
	if vy == 0 {
		cU = cJ
		bj = V
		bk = aw
		bl = Q
		cV = z + 16
		goto p
	}
aa:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	hC = 0
	ax = hC
	cN = base.B2i32(vz&1 == hC)
	goto c5
c6:
	if cN != 0 {
		ay = ax
		cR = V
		cS = aw
		cT = cN
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aw)))
	vB = base.B2i32(cO == 0)
	if cO == 0 {
		ay = ax
		cR = V
		cS = cO
		cT = vB
		goto g
	}
	vC = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = vC
	bh = cO
	bi = I + 12
	goto c7
c8:
	m.StepsLeft = b - 1
	vE = Fn9322(m, bh, cP, bi)
	a = m.M
	b = m.StepsLeft
	vF = m.G1
	if vF == 1 {
		e = K
		f = ax
		g = y
		h = z
		i = cP
		j = c
		k = bh
		l = bi
		n = r
		o = A
		p = 37
		goto a
	}
	cQ = vE
	goto c9
da:
	hD = base.B2i32(cQ == 0)
	if cQ == 0 {
		ay = ax
		cR = hD
		cS = bh
		cT = bi
		goto g
	}
	vH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hE = vH
	hF = hD
	goto db
dc:
	hG = ay
	goto dd
de:
	hH = z
	goto df
dg:
	az = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	if az == 0 {
		cW = K
		cX = cU
		cY = az
		cZ = bj
		c0 = bk
		c1 = bl
		goto h
	}
	hI = base.B2i32(x != az)
	if x != az {
		D = K
		gT = hI
		z = az
		cr = bj
		d8 = bk
		be = bl
		goto cr
	}
	hJ = hI
	hK = az
	goto dh
di:
	m.StepsLeft = b - 1
	vL = Fn5930(m, r, x, y)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		e = cW
		f = cX
		g = y
		h = cY
		i = cZ
		j = c
		k = c0
		l = c1
		n = r
		o = A
		p = 38
		goto a
	}
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = r
	m.G0 = I + 16
	goto dl
}
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, kt, ku, kv, kw, kx, H, ky, kz, kA, kB, kC, kD, kE, kF, kG int32
	var kH, v, u, s, gx, gy, gz, w, gA, x, t, kI, kJ, kK, kL, kM int32
	var kN, kO, d, kP, kQ, gB, gC, A, B, C, c, kR, gD, kS, bV, O int32
	var kT, gE, kU, kV, kW, kX, kY, kZ, k0, bW, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, gF, gG, k9, la, gH, lb, lc, ld, le, lf, lg, gI, lh, li int32
	var lj, lk, ll, gJ, lm, E, ln, lo, bX, lp, gK, gL, gM, aV, aW, aq int32
	var gN, lq, lr, ls, bY, lt, lu, gO, lv, bZ, lw, lx, ly, gP, lz, gQ int32
	var b0, gR, gS, gT, gU, gV, b1, b2, b3, b4, lA, b5, lB, gW, lC, ef int32
	var eg, lD, lE, aX, lF, lG, lH, lI, lJ, lK, lL, lM, b6, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, gX, lV, lW, lX, lY, lZ, l3, l4, gY, l5, l6 int32
	var l7, l8, l9, gZ, ma, g0, mb, P, ar, g1, eh, b7, ei, g2, mc, g3 int32
	var md, b8, F, me, mf, mg, mh, mi, mj, mk, ml, b9, mm, mn, mo, mp int32
	var mq, mr, ms, mt, g4, g5, mu, mv, g6, mw, mx, my, mz, mA, mB, g7 int32
	var mC, mD, mE, mF, mG, g8, mH, D, mI, g9, mJ, ca, ej, mK, ha, hb int32
	var hc, as, hd, ae, at, he, mL, mM, hf, mN, cb, cc, mO, mP, mQ, aY int32
	var mR, mS, cd, mT, mU, mV, ek, mW, ce, mX, hg, el, mY, mZ, m0, m1 int32
	var m2, aZ, m3, m4, m5, m6, m7, I, em, a0, hh, hi, m8, m9, na, nb int32
	var nc, nd, ne, en, nf, hj, hk, hl, ng, hm, eo, cf, nh, hn, ni, nj int32
	var ep, nk, ho, nl, nm, hp, hq, hr, hs, nn, no, np, nq, nr, ns, a1 int32
	var nt, nu, nv, eq, nw, ht, nx, hu, cg, ch, hv, hw, hx, hy, hz, er int32
	var es, au, af, av, ny, ci, nz, nA, nB, nC, nD, cj, nE, nF, nG, nH int32
	var ck, aw, hA, hB, nI, nJ, nK, nL, nM, nN, nO, et, nP, nQ, hC, cl int32
	var cm, nR, hD, nS, nT, V, nU, hE, hF, nV, nW, hG, eu, ev, nX, nY int32
	var hH, nZ, n0, n1, n2, hI, hJ, hK, hL, n3, n4, n5, n6, n7, n8, cn int32
	var n9, oa, ob, hM, oc, G, od, hN, hO, hP, oe, of, hQ, hR, co, a2 int32
	var ax, og, oh, oi, cp, oj, hS, ok, ew, ex, ol, om, a3, on, oo, op int32
	var oq, or, os, ot, ou, cq, ov, ow, ox, oy, oz, oA, oB, oC, hT, oD int32
	var oE, oF, oG, oH, oI, oJ, hU, oK, oL, oM, oN, oO, hV, oP, hW, oQ int32
	var ey, cr, ez, eA, eB, eC, eD, eE, eF, oR, oS, oT, eG, oU, hX, cs int32
	var eH, eI, eJ, eK, eL, eM, eN, oV, ct, oW, oX, oY, eO, oZ, W, Q int32
	var X, hY, hZ, h0, ay, az, aA, o0, h1, h2, eP, K, ag, o1, o2, o3 int32
	var a4, o4, h3, o5, o6, o7, o8, o9, pa, pb, pc, cu, pd, pe, pf, pg int32
	var ph, pi, pj, pk, h4, pl, pm, h5, pn, po, pp, pq, pr, ps, h6, pt int32
	var pu, pv, pw, px, h7, py, eQ, pz, h8, pA, cv, h9, eR, eS, pB, pC int32
	var pD, pE, pF, pG, pH, pI, cw, pJ, pK, pL, pM, pN, pO, pP, pQ, ia int32
	var pR, pS, ib, pT, pU, pV, pW, pX, pY, ic, pZ, p0, p1, p2, p3, id int32
	var p4, ie, ah, a5, p5, a6, p6, p7, p8, cx, p9, qa, qb, eT, qc, cy int32
	var cz, cA, eU, eV, eW, eX, eY, eZ, qd, qe, qf, e0, qg, cB, e1, a7 int32
	var cC, cD, cE, cF, cG, cH, qh, a8, qi, qj, qk, cI, ql, e2, qm, qn int32
	var qo, qp, qq, e3, qr, qs, qt, e4, ig, e5, qu, qv, qw, qx, qy, qz int32
	var qA, a9, qB, qC, ba, cJ, e6, qD, ih, ii, qE, qF, bb, qG, bc, qH int32
	var e7, e8, qI, ij, qJ, qK, ai, qL, qM, qN, qO, qP, bd, qQ, qR, qS int32
	var ik, qT, cK, cL, cM, qU, qV, qW, qX, qY, qZ, e9, q0, q1, q2, il int32
	var q3, be, q4, q5, cN, bf, cO, im, fa, fb, fc, fd, cP, fe, ff, q6 int32
	var cQ, q7, fg, q8, q9, ra, rb, rc, aB, rd, re, rf, rg, rh, ri, cR int32
	var cS, cT, bg, in, io, rj, rk, rl, rm, rn, ro, rp, bh, rq, ip, aC int32
	var cU, rr, rs, iq, ir, rt, bi, ru, rv, is, cV, rw, it, rx, ry, cW int32
	var rz, iu, iv, rA, rB, iw, aj, cX, rC, rD, rE, cY, bj, rF, rG, ix int32
	var rH, bk, rI, rJ, rK, rL, rM, rN, iy, rO, cZ, c0, c1, c2, rP, rQ int32
	var rR, rS, rT, rU, aD, rV, rW, rX, iz, rY, fh, rZ, iA, iB, iC, iD int32
	var iE, iF, iG, iH, fi, iI, iJ, r0, iK, bl, aE, aF, aG, aH, aI, aJ int32
	var ak, aK, aL, r1, c3, r2, r3, r4, bm, r5, c4, r6, r7, r8, bn, r9 int32
	var iL, sa, sb, sc, sd, se, fj, sf, sg, sh, c5, fk, iM, si, sj, sk int32
	var sl, sm, sn, so, iN, sp, sq, fl, sr, iO, ss, st, iP, su, sv, sw int32
	var sx, sy, sz, sA, fm, sB, sC, sD, iQ, sE, c6, sF, sG, sH, fn, sI int32
	var c7, bo, c8, iR, fo, fp, fq, fr, c9, fs, ft, sJ, da, sK, fu, sL int32
	var sM, sN, sO, sP, aM, sQ, sR, sS, sT, sU, sV, db, dc, dd, bp, iS int32
	var iT, sW, sX, sY, sZ, s0, s1, s2, bq, s3, iU, aN, de, s4, s5, iV int32
	var iW, s6, br, s7, s8, iX, df, s9, iY, ta, tb, dg, tc, iZ, i0, td int32
	var te, i1, al, dh, tf, tg, th, di, bs, ti, tj, i2, tk, bt, tl, tm int32
	var tn, to, tp, tq, i3, tr, dj, dk, dl, dm, ts, tt, tu, tv, tw, tx int32
	var aO, ty, tz, tA, i4, tB, fv, tC, i5, fw, dn, fx, fy, fz, fA, fB int32
	var do, fC, fD, tD, tE, dp, tF, i6, tG, tH, tI, tJ, tK, i7, tL, tM int32
	var dq, i8, tN, tO, tP, tQ, tR, tS, tT, i9, tU, tV, ja, bu, tW, tX int32
	var fE, jb, tY, fF, jc, fG, tZ, jd, t0, t1, fH, t2, t3, t4, t5, t6 int32
	var t7, t8, je, t9, ua, ub, jf, uc, fI, ud, jg, fJ, L, jh, Y, fK int32
	var ji, jj, Z, jk, dr, ue, R, jl, N, aa, aP, S, jm, uf, bv, ds int32
	var ug, aQ, bw, uh, dt, am, bx, by, jn, jo, fL, jp, bz, fM, jq, fN int32
	var fO, fP, fQ, bA, fR, fS, ui, fT, jr, js, uj, jt, du, uk, ul, um int32
	var dv, dw, un, uo, dx, dy, dz, fU, up, uq, ur, us, ut, uu, fV, uv int32
	var uw, ux, dA, fW, fX, uy, uz, uA, uB, uC, uD, uE, uF, ju, jv, uG int32
	var uH, jw, uI, uJ, uK, uL, uM, uN, uO, fY, uP, uQ, uR, jx, uS, bB int32
	var uT, uU, jy, jz, jA, jB, jC, jD, jE, jF, fZ, jG, jH, uV, jI, f0 int32
	var f1, f2, f3, f4, dB, f5, bC, f6, f7, uW, jJ, uX, f8, f9, uY, uZ int32
	var u0, u1, u2, u3, jK, u4, u5, ga, dC, u6, u7, u8, u9, va, vb, vc int32
	var jL, vd, ve, jM, vf, jN, vg, vh, vi, vj, vk, vl, vm, vn, jO, vo int32
	var vp, vq, vr, vs, jP, bD, dD, gb, dE, dF, dG, dH, bE, dI, dJ, vt int32
	var jQ, dK, vu, dL, vv, vw, vx, vy, vz, dM, vA, vB, vC, jR, jS, jT int32
	var vD, vE, vF, vG, vH, vI, vJ, gc, vK, vL, gd, jU, vM, dN, dO, ge int32
	var vN, jV, vO, vP, ab, vQ, gf, vR, vS, vT, jW, vU, vV, jX, jY, jZ int32
	var vW, vX, vY, vZ, v0, v1, dP, v2, v3, v4, j0, v5, bF, v6, v7, v8 int32
	var v9, wa, wb, wc, wd, dQ, we, wf, wg, wh, wi, wj, wk, wl, j1, wm int32
	var wn, wo, wp, wq, wr, ws, j2, wt, wu, wv, ww, wx, j3, wy, j4, wz int32
	var bG, bH, dR, gg, dS, j5, j6, bI, dT, dU, dV, wA, gh, dW, dX, dY int32
	var j7, dZ, gi, j8, d0, T, bJ, d1, d2, d3, d4, an, aR, aS, d5, wB int32
	var j9, d6, wC, ka, d7, gj, d8, d9, wD, ea, gk, kb, wE, kc, kd, bK int32
	var bL, ac, aT, bM, bN, bO, bP, ao, bQ, bR, wF, ke, kf, wG, gl, wH int32
	var wI, wJ, wK, wL, gm, wM, wN, wO, bS, kg, kh, wP, wQ, wR, wS, wT int32
	var wU, wV, ki, wW, kj, wX, eb, ec, wY, kk, gn, wZ, w0, ap, w1, gp int32
	var kl, w2, km, kn, w3, w4, w5, w6, w7, w8, gq, w9, xa, xb, ko, xc int32
	var kp, y, z, xd, e, f, g, h, i, j, k, l, n, o, p, xe int32
	var xf, xg, xh, xi, xj, J, xk, xl, xm int32
	var xn, q, gr, kq, aU, gs, gt, ad, gu, kr, gv, ks, xo, bT, xp, gw float64
	var ed, ee, bU, r float64
	_, _, _, _ = nY, rJ, tm, wD
	U = 0
	kt = m.G1
	if kt == 2 {
		goto M
	}
	v = l0
	u = l1
	s = l2
	gx = U
	gy = U
	gz = U
	w = U
	gA = U
	x = U
	t = U
	q = float64(0)
N:
	kI = m.G1
	if kI == 2 {
		goto O
	}
	d = U
P:
	kP = m.G1
	if kP == 0 {
		goto Q
	}
	A = gx
	B = gy
	C = gz
	c = gA
R:
	kR = m.G1
	if kR == 0 {
		goto S
	}
	bV = A
	O = B
T:
	kT = m.G1
	gE = 0
	if base.B2i32(kT == gE)|base.B2i32(d == gE) != 0 {
		goto U
	}
	E = bV
V:
	ln = m.G1
	if ln == 0 {
		goto W
	}
	bX = C
X:
	lp = m.G1
	if lp == 0 {
		goto Y
	}
	gL = u
	gM = bX
	aV = w
Z:
	aW = gL
	aq = gM
	gN = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = m.G1
	if lq == 0 {
		goto ab
	}
	bY = gN
ac:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(d == 1) != 0 {
		goto ad
	}
	bZ = bY
ae:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
	gP = bZ
ag:
	lz = m.G1
	if lz == 0 {
		goto ah
	}
	gT = aW
	gU = aq
	gV = gP
ai:
	b1 = gT
	b2 = gU
	b3 = aV
	b4 = gV
aj:
	lA = m.G1
	if lA != 0 {
		goto ak
	}
	b5 = base.B2i32(E == 0)
al:
	lB = m.G1
	if lB == 0 {
		goto am
	}
	eg = b5
an:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 3) != 0 {
		goto ao
	}
ap:
	aX = eg
i:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(d == 4) != 0 {
		goto aq
	}
	g0 = aX
ar:
	mb = m.G1
	if mb == 0 {
		y = E
		z = c
		goto b
	}
	P = g0
	ar = b1
	g1 = E
	eh = O
	b7 = b2
	ei = b3
	g2 = b4
as:
	mc = m.G1
	if mc == 0 {
		goto at
	}
	b8 = g1
	F = g2
au:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 5) != 0 {
		goto av
	}
	D = eh
aw:
	mI = m.G1
	if mI == 0 {
		goto ax
	}
	ca = b8
	ej = ei
ay:
	mK = m.G1
	if mK == 0 {
		goto az
	}
	hb = ca
	hc = b7
	as = t
aA:
	hd = ar
	ae = hb
	at = hc
	he = ej
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = m.G1
	if mL == 0 {
		goto aC
	}
	cb = hd
	cc = he
aD:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 6) != 0 {
		goto aE
	}
	aY = cc
aF:
	mR = m.G1
	if mR == 0 {
		goto aG
	}
	cd = cb
aH:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(d == 7) != 0 {
		goto aI
	}
	ek = cd
aJ:
	mW = m.G1
	if mW == 0 {
		goto aK
	}
	ce = ek
aL:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(d == 8) != 0 {
		goto aM
	}
	ht = ce
aN:
	nx = m.G1
	if nx == 0 {
		goto aO
	}
	hw = ht
	hx = ae
	hy = at
	hz = aY
aP:
	er = hw
	es = hx
	au = hy
	af = hz
	av = as
aQ:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(d == 9) != 0 {
		goto aR
	}
	G = es
aS:
	od = m.G1
	if od == 0 {
		goto aT
	}
	co = P
	a2 = er
	ax = s
aU:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 10) != 0 {
		goto aV
	}
aW:
	oi = m.G1
	if oi == 0 {
		goto aX
	}
	cp = co
aY:
	oj = m.G1
	if oj == 0 {
		goto aZ
	}
	ex = cp
a0:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(d == 11) != 0 {
		goto a1
	}
a2:
	a3 = ex
j:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(d == 12) != 0 {
		goto a3
	}
	hW = a3
a4:
	oQ = m.G1
	if oQ == 0 {
		y = G
		z = c
		goto b
	}
	ey = hW
	cr = a2
	ez = ax
	eA = G
	eB = D
	eC = au
	eD = af
	eE = F
	eF = av
a5:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	eG = eA
a7:
	oU = m.G1
	if oU == 0 {
		y = eG
		z = c
		goto b
	}
	hX = ey
	cs = cr
	eH = ez
	eI = eG
	eJ = eB
	eK = eC
	eL = eD
	eM = eE
	eN = eF
a8:
	oV = m.G1
	if oV != 0 {
		goto a9
	}
	ct = cs + 16
ba:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(d == 14) != 0 {
		goto bb
	}
	eO = eI
bc:
	oZ = m.G1
	if oZ == 0 {
		y = eO
		z = c
		goto b
	}
	W = ct
	Q = cs
	X = eH
	hY = eO
	hZ = eJ
	h0 = eK
	ay = eL
	az = eM
	aA = eN
bd:
	o0 = m.G1
	if o0 == 0 {
		goto be
	}
	eP = hY
	K = hZ
	ag = h0
bf:
	o1 = m.G1
	if o1 == 0 {
		goto bg
	}
	a4 = eP
bh:
	o4 = m.G1
	if a4 != 0 {
		goto bi
	}
	h3 = 1
bj:
	if h3 != 0 {
		goto bk
	}
	h8 = a4
bl:
	pA = m.G1
	if pA == 0 {
		goto bm
	}
	eR = h8
	eS = K
bn:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(d == 16) != 0 {
		goto bo
	}
	ie = eR
bp:
	ah = ie
	a5 = eS
c:
	p5 = m.G1
	if p5 != 0 {
		goto bq
	}
	a6 = c + 8
br:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(d == 17) != 0 {
		goto bs
	}
	cx = ah
bt:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(d == 18) != 0 {
		goto bu
	}
	eT = cx
bv:
	qc = m.G1
	if qc == 0 {
		y = eT
		z = c
		goto b
	}
	cy = W
	cz = Q
	cA = X
	eU = eT
	eV = a6
	eW = ag
	eX = ay
	eY = az
	eZ = aA
bw:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(d == 19) != 0 {
		goto bx
	}
	e0 = eU
by:
	qg = m.G1
	if qg == 0 {
		y = e0
		z = c
		goto b
	}
	cB = cy
	e1 = cz
	a7 = cA
	cC = e0
	cD = eV
	cE = eW
	cF = eX
	cG = eY
	cH = eZ
bz:
	qh = m.G1
	if qh != 0 {
		goto bA
	}
	a8 = e1 + 24
bB:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	cI = cB
bD:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(d == 21) != 0 {
		goto bE
	}
	be = a7
bF:
	q4 = m.G1
	if q4 == 0 {
		goto bG
	}
	cN = cI
	bf = a8
	cO = be
	im = cC
	fa = d
	fb = cD
	fc = cE
	fd = cF
	cP = c
	fe = cG
	ff = cH
	gr = q
bH:
	q6 = m.G1
	if q6 != 0 {
		goto bI
	}
	cQ = bf + 40
bJ:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(fa == 22) != 0 {
		goto bK
	}
	fh = cQ
bL:
	rZ = m.G1
	if rZ == 0 {
		y = fh
		z = cP
		goto b
	}
	iA = cN
	iB = bf
	iC = cO
	iD = fh
	iE = fa
	iF = fb
	iG = fc
	iH = fd
	fi = cP
	iI = fe
	iJ = ff
	kq = gr
bM:
	r0 = m.G1
	if r0 == 0 {
		goto bN
	}
	iK = iA
	bl = iB
	aE = iC
	aF = iD
	aG = iE
	aH = iF
	aI = iG
	aJ = iH
	ak = fi
	aK = iI
	aL = iJ
	aU = kq
bO:
	r1 = m.G1
	if r1 != 0 {
		goto bP
	}
	c3 = bl + 16
bQ:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(aG == 23) != 0 {
		goto bR
	}
	bm = c3
bS:
	r5 = m.G1
	if r5 != 0 {
		goto bT
	}
	c4 = bl + 32
bU:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(aG == 24) != 0 {
		goto bV
	}
	bn = c4
bW:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(aG == 25) != 0 {
		goto bX
	}
	c6 = bm
bY:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(aG == 26) != 0 {
		goto bZ
	}
	fn = aF
b0:
	sI = m.G1
	if sI == 0 {
		y = fn
		z = ak
		goto b
	}
	c7 = c6
	bo = bn
	c8 = aE
	iR = fn
	fo = aG
	fp = aH
	fq = aI
	fr = aJ
	c9 = ak
	fs = aK
	ft = aL
	gs = aU
b1:
	sJ = m.G1
	if sJ != 0 {
		goto b2
	}
	da = bo + 40
b3:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(fo == 27) != 0 {
		goto b4
	}
	fv = da
b5:
	tC = m.G1
	if tC == 0 {
		y = fv
		z = c9
		goto b
	}
	i5 = c7
	fw = bo
	dn = c8
	fx = fv
	fy = fo
	fz = fp
	fA = fq
	fB = fr
	do = c9
	fC = fs
	fD = ft
	gt = gs
b6:
	tD = m.G1
	if tD == 0 {
		goto b7
	}
	dp = i5
b8:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(fy == 28) != 0 {
		goto b9
	}
	fI = fx
ca:
	ud = m.G1
	if ud == 0 {
		y = fI
		z = do
		goto b
	}
	jg = dp
	fJ = fw
	L = dn
	jh = fI
	Y = fy
	fK = fz
	ji = fA
	jj = fB
	Z = do
	jk = fC
	dr = fD
	ad = gt
cb:
	ue = m.G1
	if ue == 0 {
		goto cc
	}
	jp = jg
	bz = fJ
	fM = L
	jq = jh
	fN = Y
	fO = fK
	fP = ji
	fQ = jj
	bA = Z
	fR = jk
	fS = dr
	gu = ad
cd:
	ui = m.G1
	if ui == 0 {
		goto ce
	}
	dx = jp
	dy = bz
	dz = fM
	fU = jq
cf:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(fN == 29) != 0 {
		goto cg
	}
	bB = dz
ch:
	uT = m.G1
	if uT == 0 {
		goto ci
	}
	jy = dx
	jz = dy
	jA = bB
	jB = fU
	jC = fN
	jD = fO
	jE = fP
	jF = fQ
	fZ = bA
	jG = fR
	jH = fS
	kr = gu
cj:
	uV = m.G1
	if uV == 0 {
		goto ck
	}
	jI = jy
	f0 = jz
	f1 = jA
	f2 = jB
	f3 = jC
	f4 = jD
	dB = jE
	f5 = jF
	bC = fZ
	f6 = jG
	f7 = jH
	gv = kr
cl:
	uW = m.G1
	if uW == 0 {
		goto cm
	}
	f9 = jI
cn:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(f3 == 30) != 0 {
		goto co
	}
cp:
	vs = m.G1
	if vs == 0 {
		goto cq
	}
	jP = f9
	bD = f0
	dD = f1
	gb = f2
	dE = f3
	dF = f4
	dG = dB
	dH = f5
	bE = bC
	dI = f6
	dJ = f7
	ks = gv
cr:
	vt = m.G1
	if vt == 0 {
		goto cs
	}
	dK = jP
	bT = ks
ct:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(dE == 31) != 0 {
		goto cu
	}
	bF = gb
cv:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(dE == 32) != 0 {
		goto cw
	}
	j4 = dK
cx:
	wz = m.G1
	if wz == 0 {
		y = bF
		z = bE
		goto b
	}
	bG = j4
	bH = bD
	dR = dD
	gg = bF
	dS = dE
	j5 = dF
	j6 = dG
	bI = dH
	dT = bE
	dU = dI
	dV = dJ
	ed = bT
cy:
	wA = m.G1
	if wA == 0 {
		goto cz
	}
	d0 = bG
	T = bH
	bJ = dR
	d1 = gg
	d2 = dS
	d3 = j5
	d4 = j6
	an = bI
	aR = dT
	aS = dU
	d5 = dV
	ee = ed
k:
	wB = m.G1
	if wB == 0 {
		goto cA
	}
	kd = bJ
cB:
	bK = d0
	bL = T
	ac = kd
	aT = d1
	bM = d2
	bN = d3
	bO = d4
	bP = an
	ao = aR
	bQ = aS
	bR = d5
	bU = ee
d:
	wF = m.G1
	ke = 0
	if base.B2i32(wF == ke)&base.B2i32(ke <= ac+1073741824) != 0 {
		goto cC
	}
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(bM == 33) != 0 {
		goto cD
	}
	kp = aT
cE:
	y = kp
	z = ao
b:
	xd = m.G1
	if xd == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 48
	kx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(H)))
	kz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(H)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(H)+28))
	kF = *(*int32)(unsafe.Add(a, uint32(H)+32))
	kG = *(*int32)(unsafe.Add(a, uint32(H)+36))
	xn = *(*float64)(unsafe.Add(a, uint32(H)+40))
	kH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = ky
	u = kH
	s = kz
	gx = kA
	gy = kB
	gz = kC
	w = kD
	gA = kE
	x = kF
	t = kG
	q = xn
	goto N
a:
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = p
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 4
	xj = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*float64)(unsafe.Add(a, uint32(J)+40)) = r
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 48
	m.StepsLeft = b
	return 0
O:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	d = kO
	goto P
Q:
	kQ = m.G0
	gB = kQ - 16
	m.G0 = gB
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	A = 0
	B = gC - 6
	C = gC
	c = gB
	goto R
S:
	switch B {
	case 0:
	default:
		jI = v
		f0 = u
		f1 = s
		f2 = A
		f3 = d
		f4 = B
		dB = C
		f5 = w
		bC = c
		f6 = x
		f7 = t
		gv = q
		goto cl
	case 46:
		y = A
		z = c
		goto b
	case 49:
		jP = v
		bD = u
		dD = s
		gb = A
		dE = d
		dF = B
		dG = C
		dH = w
		bE = c
		dI = x
		dJ = t
		ks = q
		goto cr
	case 60:
		P = v
		ar = u
		g1 = A
		eh = B
		b7 = C
		ei = w
		g2 = x
		goto as
	case 63:
		ey = v
		cr = u
		ez = s
		eA = A
		eB = B
		eC = C
		eD = w
		eE = x
		eF = t
		goto a5
	case 77:
		hX = v
		cs = u
		eH = s
		eI = A
		eJ = B
		eK = C
		eL = w
		eM = x
		eN = t
		goto a8
	case 79:
		W = v
		Q = u
		X = s
		hY = A
		hZ = B
		h0 = C
		ay = w
		az = x
		aA = t
		goto bd
	case 80, 136:
		cy = v
		cz = u
		cA = s
		eU = A
		eV = B
		eW = C
		eX = w
		eY = x
		eZ = t
		goto bw
	case 81:
		cB = v
		e1 = u
		a7 = s
		cC = A
		cD = B
		cE = C
		cF = w
		cG = x
		cH = t
		goto bz
	case 94:
		cN = v
		bf = u
		cO = s
		im = A
		fa = d
		fb = B
		fc = C
		fd = w
		cP = c
		fe = x
		ff = t
		gr = q
		goto bH
	case 102:
		iA = v
		iB = u
		iC = s
		iD = A
		iE = d
		iF = B
		iG = C
		iH = w
		fi = c
		iI = x
		iJ = t
		kq = q
		goto bM
	case 118:
		iK = v
		bl = u
		aE = s
		aF = A
		aG = d
		aH = B
		aI = C
		aJ = w
		ak = c
		aK = x
		aL = t
		aU = q
		goto bO
	case 120:
		c7 = v
		bo = u
		c8 = s
		iR = A
		fo = d
		fp = B
		fq = C
		fr = w
		c9 = c
		fs = x
		ft = t
		gs = q
		goto b1
	case 131:
		i5 = v
		fw = u
		dn = s
		fx = A
		fy = d
		fz = B
		fA = C
		fB = w
		do = c
		fC = x
		fD = t
		gt = q
		goto b6
	case 133:
		jg = v
		fJ = u
		L = s
		jh = A
		Y = d
		fK = B
		ji = C
		jj = w
		Z = c
		jk = x
		dr = t
		ad = q
		goto cb
	case 138:
		jp = v
		bz = u
		fM = s
		jq = A
		fN = d
		fO = B
		fP = C
		fQ = w
		bA = c
		fR = x
		fS = t
		gu = q
		goto cd
	case 139:
		jy = v
		jz = u
		jA = s
		jB = A
		jC = d
		jD = B
		jE = C
		jF = w
		fZ = c
		jG = x
		jH = t
		kr = q
		goto cj
	}
	gD = u + 16
	kS = *(*int32)(unsafe.Add(a, uint32(gD)))
	bV = kS
	O = gD
	goto T
U:
	kU = m.G1
	if kU == 2 {
		goto cG
	}
	bW = bV
cH:
	k1 = m.G1
	k2 = m.G1
	if k2 == 2 {
		goto cI
	}
	gF = 0
cJ:
	if base.B2i32(k1 == 0)|base.B2i32(gF == 0) != 0 {
		goto cK
	}
	gH = bW
cL:
	lb = m.G1
	if lb == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lm = m.G1
	if lm == 1 {
		e = v
		f = u
		g = s
		h = bV
		i = O
		j = C
		k = w
		l = c
		n = x
		o = t
		r = q
		p = 0
		goto a
	}
	E = gJ
	goto V
cG:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	bW = k0
	goto cH
cN:
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = gG
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	gI = 4
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + gI
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = bW
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + gI
	gJ = 0
	goto p
cI:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	gF = k8
	goto cJ
cK:
	gG = 0
	m.StepsLeft = b - 1
	k9 = Fn3907(m, gG, bW)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		goto cN
	}
	gH = k9
	goto cL
cM:
	gJ = gH
	goto p
W:
	lo = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = base.B2i32(lo == 0)
	goto X
Y:
	if bX != 0 {
		b1 = u
		b2 = bX
		b3 = w
		b4 = x
		goto aj
	}
	gK = 0
	gL = gK
	gM = gK
	aV = u + 20
	goto Z
ab:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr+aq)))
	bY = ls
	goto ac
ad:
	m.StepsLeft = b - 1
	lu = Fn6756(m, v, bY, s)
	a = m.M
	b = m.StepsLeft
	gO = 1
	lv = m.G1
	if lv == gO {
		e = v
		f = aW
		g = s
		h = E
		i = O
		j = aq
		k = aV
		l = c
		n = bY
		o = t
		r = q
		p = gO
		goto a
	}
	bZ = lu
	goto ae
af:
	m.StepsLeft = b - 1
	lx = Fn3927(m, E, bZ)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = v
		f = aW
		g = s
		h = E
		i = O
		j = aq
		k = aV
		l = c
		n = bZ
		o = t
		r = q
		p = 2
		goto a
	}
	gP = lx
	goto ag
ah:
	gQ = aq + 4
	b0 = aW + 1
	gR = *(*int32)(unsafe.Add(a, uint32(O)))
	gS = base.B2i32(uint32(b0) < uint32(gR))
	if uint32(b0) < uint32(gR) {
		aW = b0
		aq = gQ
		gN = gS
		goto aa
	}
	gT = b0
	gU = gQ
	gV = gS
	goto ai
ak:
	b5 = v
	goto al
am:
	if b5 != 0 {
		aX = b5
		goto i
	}
	gW = E & 3
	if gW != 0 {
		aX = gW
		goto i
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	ef = lC & 8
	if ef != 0 {
		aX = ef
		goto i
	}
	eg = ef
	goto an
ao:
	m.StepsLeft = b - 1
	Fn10498(m, E)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		e = eg
		f = b1
		g = s
		h = E
		i = O
		j = b2
		k = b3
		l = c
		n = b4
		o = t
		r = q
		p = 3
		goto a
	}
	goto ap
aq:
	lG = m.G1
	if lG == 2 {
		goto cO
	}
	b6 = E
cP:
	lN = m.G1
	lO = m.G1
	if lO == 2 {
		goto cQ
	}
	gX = 0
cR:
	if base.B2i32(lN == 0)|base.B2i32(gX == 0) != 0 {
		goto cS
	}
cT:
	lW = m.G1
	if lW == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ma = m.G1
	if ma == 1 {
		e = aX
		f = b1
		g = s
		h = E
		i = O
		j = b2
		k = b3
		l = c
		n = b4
		o = t
		r = q
		p = 4
		goto a
	}
	g0 = gZ
	goto ar
cO:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	b6 = lM
	goto cP
cV:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gY = 4
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + gY
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b6
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + gY
	gZ = 0
	goto q
cQ:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	gX = lU
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn8255(m, b6)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		goto cV
	}
	goto cT
cU:
	gZ = b6
	goto q
at:
	g3 = ar + 24
	md = *(*int32)(unsafe.Add(a, uint32(g3)))
	b8 = md << 1
	F = g3
	goto au
av:
	mf = m.G1
	if mf == 2 {
		goto cW
	}
	b9 = b8
cX:
	mm = m.G1
	mn = m.G1
	if mn == 2 {
		goto cY
	}
	g4 = 0
cZ:
	if base.B2i32(mm == 0)|base.B2i32(g4 == 0) != 0 {
		goto c0
	}
	g6 = b9
c1:
	mw = m.G1
	if mw == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mH = m.G1
	if mH == 1 {
		e = P
		f = ar
		g = s
		h = b8
		i = eh
		j = b7
		k = ei
		l = c
		n = F
		o = t
		r = q
		p = 5
		goto a
	}
	D = g8
	goto aw
cW:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	b9 = ml
	goto cX
c3:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = g5
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	g7 = 4
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + g7
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = b9
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + g7
	g8 = 0
	goto r
cY:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	g4 = mt
	goto cZ
c0:
	g5 = 0
	m.StepsLeft = b - 1
	mu = Fn3907(m, g5, b9)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		goto c3
	}
	g6 = mu
	goto c1
c2:
	g8 = g6
	goto r
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	g9 = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(F)))
	ca = base.B2i32(mJ == g9)
	ej = g9
	goto ay
az:
	if ca != 0 {
		er = ar
		es = ca
		au = b7
		af = ej
		av = t
		goto aQ
	}
	ha = 0
	hb = ha
	hc = ha
	as = ar + 28
	goto aA
aC:
	mM = *(*int32)(unsafe.Add(a, uint32(as)))
	hf = *(*int32)(unsafe.Add(a, uint32(ae+mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(hf+16)))
	cb = hf
	cc = mN
	goto aD
aE:
	m.StepsLeft = b - 1
	mP = Fn6756(m, P, cc, s)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = P
		f = cb
		g = s
		h = ae
		i = D
		j = at
		k = cc
		l = c
		n = F
		o = as
		r = q
		p = 6
		goto a
	}
	aY = mP
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	mS = *(*int32)(unsafe.Add(a, uint32(cb+20)))
	cd = mS
	goto aH
aI:
	m.StepsLeft = b - 1
	mU = Fn6756(m, P, cd, s)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		e = P
		f = cd
		g = s
		h = ae
		i = D
		j = at
		k = aY
		l = c
		n = F
		o = as
		r = q
		p = 7
		goto a
	}
	ek = mU
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ek
	ce = c + 8
	goto aL
aM:
	hg = 2
	el = 0
	mY = m.G1
	if mY == hg {
		goto c4
	}
	I = D
	em = ce
	a0 = hg
	hh = el
	hi = el
c5:
	m8 = m.G1
	if m8 == 2 {
		goto c6
	}
	en = el
c7:
	nf = m.G1
	if nf == 0 {
		goto c8
	}
	eo = hh
	cf = hi
c9:
	nh = m.G1
	hn = 0
	if base.B2i32(nh == hn)|base.B2i32(en == hn) != 0 {
		goto da
	}
	ep = eo
db:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(en == 1) != 0 {
		goto dc
	}
dd:
	nm = m.G1
	if nm == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	nw = m.G1
	if nw == 1 {
		e = P
		f = ce
		g = s
		h = ae
		i = D
		j = at
		k = aY
		l = c
		n = F
		o = as
		r = q
		p = 8
		goto a
	}
	ht = eq
	goto aN
c4:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 20
	m2 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m4 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	I = m3
	em = m4
	a0 = m5
	hh = m7
	hi = m6
	goto c5
s:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = hs
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = I
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = hr
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 20
	eq = 0
	goto l
c6:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	en = ne
	goto c7
c8:
	hj = *(*int32)(unsafe.Add(a, uint32(I)))
	hk = 0
	hl = base.B2i32(hj&8192 == hk)
	if hl == hk {
		goto df
	}
	ng = *(*int32)(unsafe.Add(a, uint32(I+12)))
	hm = ng
dg:
	eo = hl
	cf = hm
	goto c9
df:
	hm = int32(uint32(hj)>>15) & 127
	goto dg
da:
	m.StepsLeft = b - 1
	ni = Fn3928(m, I, a0)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		hr = eo
		hs = 0
		goto s
	}
	ep = ni
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3911(m, I, cf, a0, em, ep)
	a = m.M
	b = m.StepsLeft
	ho = 1
	nl = m.G1
	if nl == ho {
		hr = ep
		hs = ho
		goto s
	}
	goto dd
de:
	hp = a0 + cf
	hq = *(*int32)(unsafe.Add(a, uint32(I)))
	if hq&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(I+12))) = hp
		eq = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hq&-4161537 | hp<<15
	eq = I
	goto l
aO:
	hu = ae + 4
	cg = at + 1
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	hv = base.B2i32(uint32(cg) < uint32(ch))
	if uint32(cg) < uint32(ch) {
		hd = hv
		ae = hu
		at = cg
		he = ch
		goto aB
	}
	hw = hv
	hx = hu
	hy = cg
	hz = ch
	goto aP
aR:
	ci = 0
	nz = m.G1
	if nz == 2 {
		goto dh
	}
	ck = ci
	aw = af
	hA = ci
	hB = ci
di:
	nI = m.G1
	if nI == 2 {
		goto dj
	}
	et = ci
dk:
	nP = m.G1
	if nP == 0 {
		goto dl
	}
	cl = hA
	cm = hB
dm:
	nR = m.G1
	hD = 0
	if base.B2i32(nR == hD)|base.B2i32(et == hD) != 0 {
		goto dn
	}
	V = ck
do:
	nU = m.G1
	if nU == 0 {
		goto dp
	}
	hF = cl
dq:
	nV = m.G1
	if nV == 0 {
		goto dr
	}
	eu = hF
	ev = cm
ds:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(et == 1) != 0 {
		goto dt
	}
du:
	n0 = m.G1
	if n0 == 0 {
		goto dv
	}
t:
	n2 = m.G1
	if n2 == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oc = m.G1
	if oc == 1 {
		e = P
		f = er
		g = s
		h = es
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 9
		goto a
	}
	G = hM
	goto aS
dh:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 16
	nD = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(cj)))
	nF = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = nE
	aw = nH
	hA = nF
	hB = nG
	goto di
v:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = hL
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = hI
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = hK
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 16
	hM = 0
	goto u
dj:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	et = nO
	goto dk
dl:
	nQ = base.B2i32(uint32(aw) < 5)
	if uint32(aw) < 5 {
		goto dx
	}
	hC = 40
dy:
	cl = hC
	cm = nQ
	goto dm
dx:
	hC = aw<<3 + 20
	goto dy
dn:
	m.StepsLeft = b - 1
	nS = Fn5542(m, ck, 8, cl)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		hI = ck
		hJ = cl
		hK = cm
		hL = 0
		goto v
	}
	V = nS
	goto do
dp:
	hE = V + 12
	*(*int64)(unsafe.Add(a, uint32(hE))) = 2
	hF = hE
	goto dq
dr:
	if cm != 0 {
		goto t
	}
	nW = *(*int32)(unsafe.Add(a, uint32(V)))
	if nW&16777216 != 0 {
		goto dz
	}
	hG = 19360416
dA:
	eu = hG
	ev = V + 16
	goto ds
dz:
	hG = 19360304
	goto dA
dt:
	m.StepsLeft = b - 1
	nY = Fn9306(m, ev, eu, aw)
	a = m.M
	b = m.StepsLeft
	hH = 1
	nZ = m.G1
	if nZ == hH {
		hI = V
		hJ = eu
		hK = ev
		hL = hH
		goto v
	}
	goto du
dv:
	n1 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = n1 | 32768
	goto t
dw:
	hM = V
	goto u
aT:
	hN = *(*int32)(unsafe.Add(a, uint32(D)))
	hO = 0
	hP = base.B2i32(hN&8192 == hO)
	if hP == hO {
		goto dB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(D+20)))
	of = *(*int32)(unsafe.Add(a, uint32(D+12)))
	hQ = oe
	hR = of
dC:
	co = hR
	a2 = hP
	ax = hQ
	goto aU
dB:
	hQ = D + 12
	hR = int32(uint32(hN)>>15) & 127
	goto dC
aV:
	m.StepsLeft = b - 1
	Fn5958(m, co, ax, G)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		e = co
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 10
		goto a
	}
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4
	cp = base.B2i32(G == 0)
	goto aY
aZ:
	if cp != 0 {
		a3 = cp
		goto j
	}
	hS = G & 3
	if hS != 0 {
		a3 = hS
		goto j
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	ew = ok & 8
	if ew != 0 {
		a3 = ew
		goto j
	}
	ex = ew
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10498(m, G)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		e = ex
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 11
		goto a
	}
	goto a2
a3:
	oo = m.G1
	if oo == 2 {
		goto dD
	}
	cq = G
dE:
	ov = m.G1
	ow = m.G1
	if ow == 2 {
		goto dF
	}
	hT = 0
dG:
	if base.B2i32(ov == 0)|base.B2i32(hT == 0) != 0 {
		goto dH
	}
dI:
	oE = m.G1
	if oE == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	oP = m.G1
	if oP == 1 {
		e = a3
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 12
		goto a
	}
	hW = hV
	goto a4
dD:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 4
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	cq = ou
	goto dE
dK:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	hU = 4
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + hU
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = cq
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + hU
	hV = 0
	goto w
dF:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hT = oC
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn8255(m, cq)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto dK
	}
	goto dI
dJ:
	hV = cq
	goto w
a6:
	m.StepsLeft = b - 1
	oS = Fn6759(m, cr)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		e = ey
		f = cr
		g = ez
		h = eA
		i = eB
		j = eC
		k = eD
		l = c
		n = eE
		o = eF
		r = q
		p = 13
		goto a
	}
	eG = oS
	goto a7
a9:
	ct = hX
	goto ba
bb:
	m.StepsLeft = b - 1
	oX = Fn6762(m, ct)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		e = ct
		f = cs
		g = eH
		h = eI
		i = eJ
		j = eK
		k = eL
		l = c
		n = eM
		o = eN
		r = q
		p = 14
		goto a
	}
	eO = oX
	goto bc
be:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h1
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+2))))
	eP = base.B2i32(h2&2176 == h1)
	K = h2
	ag = Q + 24
	goto bf
bg:
	if eP == 0 {
		goto dL
	}
	if K&512 != 0 {
		goto dM
	}
	a4 = base.B2i32(K&64 == 0)
	goto bh
dL:
	o2 = *(*int32)(unsafe.Add(a, _consts[32]))
	ah = o2
	a5 = K
	goto c
dM:
	o3 = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = o3
	a5 = K
	goto c
bi:
	h3 = o4
	goto bj
bk:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(d == 15) != 0 {
		goto dN
	}
	eQ = a4
dO:
	pz = m.G1
	if pz == 0 {
		ah = eQ
		a5 = K
		goto c
	}
	h8 = eQ
	goto bl
dN:
	o6 = m.G1
	if o6 == 2 {
		goto dP
	}
	cu = 10
dQ:
	pd = m.G1
	pe = m.G1
	if pe == 2 {
		goto dR
	}
	h4 = 0
dS:
	if base.B2i32(pd == 0)|base.B2i32(h4 == 0) != 0 {
		goto dT
	}
	h5 = cu
dU:
	pn = m.G1
	if pn == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	py = m.G1
	if py == 1 {
		e = W
		f = Q
		g = X
		h = a4
		i = K
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 15
		goto a
	}
	eQ = h7
	goto dO
dP:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	cu = pc
	goto dQ
dW:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = 0
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	h6 = 4
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + h6
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = cu
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + h6
	h7 = 0
	goto x
dR:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	h4 = pk
	goto dS
dT:
	m.StepsLeft = b - 1
	pl = Fn4528(m, cu)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		goto dW
	}
	h5 = pl
	goto dU
dV:
	h7 = h5
	goto x
bm:
	cv = 0
	h9 = base.B2i32(K&256 == cv)
	if K&256 == cv {
		ah = cv
		a5 = h9
		goto c
	}
	eR = cv
	eS = h9
	goto bn
bo:
	pC = m.G1
	if pC == 2 {
		goto dX
	}
	cw = 11
dY:
	pJ = m.G1
	pK = m.G1
	if pK == 2 {
		goto dZ
	}
	ia = 0
d0:
	if base.B2i32(pJ == 0)|base.B2i32(ia == 0) != 0 {
		goto d1
	}
	ib = cw
d2:
	pT = m.G1
	if pT == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p4 = m.G1
	if p4 == 1 {
		e = W
		f = Q
		g = X
		h = eR
		i = eS
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 16
		goto a
	}
	ie = id
	goto bp
dX:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	cw = pI
	goto dY
d4:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	ic = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + ic
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = cw
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + ic
	id = 0
	goto y
dZ:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	ia = pQ
	goto d0
d1:
	m.StepsLeft = b - 1
	pR = Fn4528(m, cw)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto d4
	}
	ib = pR
	goto d2
d3:
	id = ib
	goto y
bq:
	a6 = a5
	goto br
bs:
	m.StepsLeft = b - 1
	p7 = Fn6966(m, W, X, ag, a6, ah)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		e = W
		f = Q
		g = X
		h = ah
		i = a6
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 17
		goto a
	}
	cx = p7
	goto bt
bu:
	m.StepsLeft = b - 1
	qa = Fn6967(m, W, X, Q, cx)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		e = W
		f = Q
		g = X
		h = cx
		i = a6
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 18
		goto a
	}
	eT = qa
	goto bv
bx:
	m.StepsLeft = b - 1
	qe = Fn6765(m, cy, cz, cA)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		e = cy
		f = cz
		g = cA
		h = eU
		i = eV
		j = eW
		k = eX
		l = c
		n = eY
		o = eZ
		r = q
		p = 19
		goto a
	}
	e0 = qe
	goto by
bA:
	a8 = e1
	goto bB
bC:
	m.StepsLeft = b - 1
	qj = Fn6767(m, cB, a8, a7)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		e = cB
		f = a8
		g = a7
		h = cC
		i = cD
		j = cE
		k = cF
		l = c
		n = cG
		o = cH
		r = q
		p = 20
		goto a
	}
	cI = qj
	goto bD
bE:
	e2 = 0
	qm = m.G1
	if qm == 2 {
		goto d5
	}
	e4 = cI
	ig = e2
	e5 = e2
d6:
	qu = m.G1
	if qu == 2 {
		goto d7
	}
	a9 = e2
d8:
	qB = m.G1
	if qB == 0 {
		goto d9
	}
	cJ = e4
	e6 = ig
ea:
	qD = m.G1
	ih = 0
	if base.B2i32(qD == ih)|base.B2i32(a9 == ih) != 0 {
		goto eb
	}
	bb = cJ
ec:
	qG = m.G1
	if qG != 0 {
		goto ed
	}
	bc = base.B2i32(bb&1 == 0)
ee:
	qH = m.G1
	if qH == 0 {
		goto ef
	}
	e8 = bb
eg:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(a9 == 1) != 0 {
		goto eh
	}
ei:
	qK = m.G1
	if qK == 0 {
		goto ej
	}
	ai = e8
ek:
	qL = m.G1
	if qL == 0 {
		goto el
	}
em:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(a9 == 2) != 0 {
		goto en
	}
eo:
	qP = m.G1
	if qP == 0 {
		goto ep
	}
	bd = ai
z:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(a9 == 3) != 0 {
		goto eq
	}
	ik = bd
er:
	qT = m.G1
	if qT == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q3 = m.G1
	if q3 == 1 {
		e = cI
		f = a8
		g = a7
		h = cC
		i = cD
		j = cE
		k = cF
		l = c
		n = cG
		o = cH
		r = q
		p = 21
		goto a
	}
	be = il
	goto bF
d5:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 12
	qq = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(e3)))
	qs = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	qt = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	e4 = qr
	ig = qt
	e5 = qs
	goto d6
e:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = cM
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cK
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = cL
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 12
	il = 0
	goto A
d7:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	a9 = qA
	goto d8
d9:
	qC = m.G0
	ba = qC - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	cJ = ba + 8 | 1
	e6 = ba
	goto ea
eb:
	ii = 0
	m.StepsLeft = b - 1
	qE = Fn9390(m, 20083416, cJ, ii)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		cK = cJ
		cL = e5
		cM = ii
		goto e
	}
	bb = qE
	goto ec
ed:
	bc = e5
	goto ee
ef:
	if bc != 0 {
		ai = bb
		goto ek
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bb&-2)))
	if e7&255 == 14 {
		bd = e7
		goto z
	}
	e8 = e7
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	ij = 1
	qJ = m.G1
	if qJ == ij {
		cK = e8
		cL = bc
		cM = ij
		goto e
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	if ai == 0 {
		goto B
	}
	if ai&2 != 0 {
		goto B
	}
	qM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if qM&31 == 20 {
		bd = ai
		goto z
	}
B:
	goto em
en:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		cK = ai
		cL = bc
		cM = 2
		goto e
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	m.StepsLeft = b - 1
	qR = Fn9874(m, bd)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		cK = bd
		cL = bc
		cM = 3
		goto e
	}
	ik = qR
	goto er
es:
	m.G0 = e6 + 16
	il = ik
	goto A
bG:
	if be&1 == 0 {
		m.StepsLeft = b - 1
		q5 = Fn9892(m, be)
		a = m.M
		b = m.StepsLeft
		y = q5
		z = c
		goto b
	}
	y = be<<8 | 14
	z = c
	goto b
bI:
	cQ = im
	goto bJ
bK:
	fg = 0
	q8 = m.G1
	if q8 == 2 {
		goto et
	}
	cR = cN
	cS = cO
	cT = bf
	bg = cQ
	in = fg
	io = fg
eu:
	rj = m.G1
	if rj == 2 {
		goto ev
	}
	bh = fg
ew:
	rq = m.G1
	if rq == 0 {
		goto ex
	}
	aC = in
	cU = io
ey:
	rr = m.G1
	if rr == 0 {
		goto ez
	}
	bi = cU
eA:
	ru = m.G1
	if ru == 0 {
		goto eB
	}
	cV = aC
eC:
	rw = m.G1
	it = 0
	if base.B2i32(rw == it)|base.B2i32(bh == it) != 0 {
		goto eD
	}
	cW = cV
eE:
	rz = m.G1
	if cW != 0 {
		goto eF
	}
	iu = 1
eG:
	if iu == 0 {
		aj = cW
		cX = bi
		goto m
	}
	iv = cW
eH:
	rA = m.G1
	if rA == 0 {
		goto eI
	}
	iw = iv
eJ:
	aj = iw
	cX = bi
m:
	rC = m.G1
	if rC == 0 {
		goto eK
	}
	cY = bg
	bj = cX
eL:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(bh == 1) != 0 {
		goto eM
	}
	bk = cY
eN:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(bh == 2) != 0 {
		goto eO
	}
eP:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(bh == 3) != 0 {
		goto eQ
	}
	iy = cR
eR:
	rO = m.G1
	if rO == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	rY = m.G1
	if rY == 1 {
		e = cN
		f = bf
		g = cO
		h = cQ
		i = fb
		j = fc
		k = fd
		l = cP
		n = fe
		o = ff
		r = gr
		p = 22
		goto a
	}
	fh = iz
	goto bL
et:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 24
	rc = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = *(*int32)(unsafe.Add(a, uint32(aB)))
	re = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	rf = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	rh = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	ri = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cR = rd
	cS = ri
	cT = re
	bg = rf
	in = rg
	io = rh
	goto eu
f:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = c2
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c1
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 24
	iz = 0
	goto C
ev:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 4
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	bh = rp
	goto ew
ex:
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(cT+2))))
	aC = ip
	cU = base.B2i32(ip&2176 == 0)
	goto ey
ez:
	if cU == 0 {
		goto eT
	}
	iq = 0
	ir = base.B2i32(aC&512 == iq)
	if ir == iq {
		goto eU
	}
	bi = base.B2i32(aC&64 == 0)
	goto eA
eT:
	m.StepsLeft = b - 1
	rs = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aj = rs
	cX = cU
	goto m
eU:
	m.StepsLeft = b - 1
	rt = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	aj = rt
	cX = ir
	goto m
eB:
	if bi != 0 {
		goto eV
	}
	is = 10
eW:
	cV = is
	goto eC
eV:
	rv = base.B2i32(aC&256 == 0)
	if aC&256 == 0 {
		iv = rv
		goto eH
	}
	is = 11
	goto eW
eD:
	m.StepsLeft = b - 1
	rx = Fn4527(m, cV)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		cZ = bg
		c0 = cV
		c1 = bi
		c2 = 0
		goto f
	}
	cW = rx
	goto eE
eF:
	iu = rz
	goto eG
eI:
	rB = *(*int32)(unsafe.Add(a, uint32(cS+68)))
	iw = rB
	goto eJ
eK:
	m.StepsLeft = b - 1
	rD = Fn12178(m, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rE = Fn12179(m, bg)
	a = m.M
	b = m.StepsLeft
	cY = rE
	bj = rD
	goto eL
eM:
	m.StepsLeft = b - 1
	rG = Fn9437(m, bj, cY, aj)
	a = m.M
	b = m.StepsLeft
	ix = 1
	rH = m.G1
	if rH == ix {
		cZ = cY
		c0 = aj
		c1 = bj
		c2 = ix
		goto f
	}
	bk = rG
	goto eN
eO:
	m.StepsLeft = b - 1
	rJ = Fn8256(m, bk)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		cZ = bk
		c0 = aj
		c1 = bj
		c2 = 2
		goto f
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	rM = Fn6967(m, cR, cS, cT, bk)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		cZ = bk
		c0 = aj
		c1 = bj
		c2 = 3
		goto f
	}
	iy = rM
	goto eR
eS:
	iz = iy
	goto C
bN:
	y = 2
	z = fi
	goto b
bP:
	c3 = iK
	goto bQ
bR:
	m.StepsLeft = b - 1
	r3 = Fn6762(m, c3)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		e = c3
		f = bl
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 23
		goto a
	}
	bm = r3
	goto bS
bT:
	c4 = bl
	goto bU
bV:
	m.StepsLeft = b - 1
	r7 = Fn6762(m, c4)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		e = bm
		f = c4
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 24
		goto a
	}
	bn = r7
	goto bW
bX:
	iL = 0
	sa = m.G1
	if sa == 2 {
		goto eX
	}
	c5 = bm
	fk = bn
	iM = iL
eY:
	si = m.G1
	if si == 2 {
		goto eZ
	}
	iN = iL
e0:
	sp = m.G1
	if sp == 0 {
		goto e1
	}
	fl = iM
e2:
	sr = m.G1
	iO = 0
	if base.B2i32(sr == iO)|base.B2i32(iN == iO) != 0 {
		goto e3
	}
	iP = c5
e4:
	su = m.G1
	if su == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sE = m.G1
	if sE == 1 {
		e = bm
		f = bn
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 25
		goto a
	}
	c6 = iQ
	goto bY
eX:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 12
	se = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(fj)))
	sg = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	c5 = sf
	fk = sg
	iM = sh
	goto eY
e6:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = 0
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = c5
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = fl
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 12
	iQ = 0
	goto D
eZ:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	iN = so
	goto e0
e1:
	sq = *(*int32)(unsafe.Add(a, _consts[34]))
	fl = sq
	goto e2
e3:
	m.StepsLeft = b - 1
	ss = Fn8556(m, fl, c5, fk)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		goto e6
	}
	iP = ss
	goto e4
e5:
	iQ = iP
	goto D
bZ:
	m.StepsLeft = b - 1
	sG = Fn8298(m, c6)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		e = c6
		f = bn
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 26
		goto a
	}
	fn = sG
	goto b0
b2:
	da = iR
	goto b3
b4:
	fu = 0
	sL = m.G1
	if sL == 2 {
		goto e7
	}
	db = c7
	dc = c8
	dd = bo
	bp = da
	iS = fu
	iT = fu
e8:
	sW = m.G1
	if sW == 2 {
		goto e9
	}
	bq = fu
fa:
	s3 = m.G1
	if s3 == 0 {
		goto fb
	}
	aN = iS
	de = iT
fc:
	s4 = m.G1
	if s4 == 0 {
		goto fd
	}
	br = de
fe:
	s7 = m.G1
	if s7 == 0 {
		goto ff
	}
	df = aN
fg:
	s9 = m.G1
	iY = 0
	if base.B2i32(s9 == iY)|base.B2i32(bq == iY) != 0 {
		goto fh
	}
	dg = df
fi:
	tc = m.G1
	if dg != 0 {
		goto fj
	}
	iZ = 1
fk:
	if iZ == 0 {
		al = dg
		dh = br
		goto n
	}
	i0 = dg
fl:
	td = m.G1
	if td == 0 {
		goto fm
	}
	i1 = i0
fn:
	al = i1
	dh = br
n:
	tf = m.G1
	if tf == 0 {
		goto fo
	}
	di = bp
	bs = dh
fp:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(bq == 1) != 0 {
		goto fq
	}
	bt = di
fr:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(bq == 2) != 0 {
		goto fs
	}
ft:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(bq == 3) != 0 {
		goto fu
	}
	i3 = db
fv:
	tr = m.G1
	if tr == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tB = m.G1
	if tB == 1 {
		e = c7
		f = bo
		g = c8
		h = da
		i = fp
		j = fq
		k = fr
		l = c9
		n = fs
		o = ft
		r = gs
		p = 27
		goto a
	}
	fv = i4
	goto b5
e7:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 24
	sP = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(sP)))
	sQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	sR = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	sS = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	sT = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	sU = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	sV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	db = sQ
	dc = sV
	dd = sR
	bp = sS
	iS = sT
	iT = sU
	goto e8
g:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = dm
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = db
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = dl
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 24
	i4 = 0
	goto E
e9:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	bq = s2
	goto fa
fb:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(dd+2))))
	aN = iU
	de = base.B2i32(iU&2176 == 0)
	goto fc
fd:
	if de == 0 {
		goto fx
	}
	iV = 0
	iW = base.B2i32(aN&512 == iV)
	if iW == iV {
		goto fy
	}
	br = base.B2i32(aN&64 == 0)
	goto fe
fx:
	m.StepsLeft = b - 1
	s5 = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	al = s5
	dh = de
	goto n
fy:
	m.StepsLeft = b - 1
	s6 = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	al = s6
	dh = iW
	goto n
ff:
	if br != 0 {
		goto fz
	}
	iX = 10
fA:
	df = iX
	goto fg
fz:
	s8 = base.B2i32(aN&256 == 0)
	if aN&256 == 0 {
		i0 = s8
		goto fl
	}
	iX = 11
	goto fA
fh:
	m.StepsLeft = b - 1
	ta = Fn4527(m, df)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		dj = bp
		dk = df
		dl = br
		dm = 0
		goto g
	}
	dg = ta
	goto fi
fj:
	iZ = tc
	goto fk
fm:
	te = *(*int32)(unsafe.Add(a, uint32(dc+68)))
	i1 = te
	goto fn
fo:
	m.StepsLeft = b - 1
	tg = Fn12178(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	th = Fn12179(m, bp)
	a = m.M
	b = m.StepsLeft
	di = th
	bs = tg
	goto fp
fq:
	m.StepsLeft = b - 1
	tj = Fn9437(m, bs, di, al)
	a = m.M
	b = m.StepsLeft
	i2 = 1
	tk = m.G1
	if tk == i2 {
		dj = di
		dk = al
		dl = bs
		dm = i2
		goto g
	}
	bt = tj
	goto fr
fs:
	m.StepsLeft = b - 1
	tm = Fn8256(m, bt)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		dj = bt
		dk = al
		dl = bs
		dm = 2
		goto g
	}
	goto ft
fu:
	m.StepsLeft = b - 1
	tp = Fn6967(m, db, dc, dd, bt)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		dj = bt
		dk = al
		dl = bs
		dm = 3
		goto g
	}
	i3 = tp
	goto fv
fw:
	i4 = i3
	goto E
b7:
	tE = *(*int32)(unsafe.Add(a, uint32(dn+68)))
	dp = tE
	goto b8
b9:
	i6 = 0
	tG = m.G1
	if tG == 2 {
		goto fB
	}
	dq = dp
	i8 = i6
fC:
	tN = m.G1
	if tN == 2 {
		goto fD
	}
	i9 = i6
fE:
	tU = m.G1
	if tU == 0 {
		goto fF
	}
	bu = i8
fG:
	tW = m.G1
	if tW == 0 {
		goto fH
	}
	fG = dq
fI:
	tZ = m.G1
	jd = 0
	if base.B2i32(tZ == jd)|base.B2i32(i9 == jd) != 0 {
		goto fJ
	}
fK:
	t1 = m.G1
	if t1 == 0 {
		goto fL
	}
	fH = fG
F:
	t2 = m.G1
	if t2 == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	uc = m.G1
	if uc == 1 {
		e = dp
		f = fw
		g = dn
		h = fx
		i = fz
		j = fA
		k = fB
		l = do
		n = fC
		o = fD
		r = gt
		p = 28
		goto a
	}
	fI = jf
	goto ca
fB:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 8
	tK = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = *(*int32)(unsafe.Add(a, uint32(i7)))
	tM = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	dq = tL
	i8 = tM
	goto fC
fN:
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = 0
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 4
	t8 = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(je))) = fG
	*(*int32)(unsafe.Add(a, uint32(je)+4)) = bu
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 8
	jf = 0
	goto G
fD:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	i9 = tT
	goto fE
fF:
	tV = m.G0
	ja = tV - 16
	m.G0 = ja
	bu = ja
	goto fG
fH:
	if dq == 0 {
		goto fO
	}
	tX = *(*int32)(unsafe.Add(a, uint32(dq+68)))
	fE = tX & 16777215
	jb = base.B2i32(255 < uint32(fE))
	if jb == 0 {
		goto fP
	}
	jc = jb
fQ:
	*(*int32)(unsafe.Add(a, uint32(bu))) = fE
	fG = jc
	goto fI
fO:
	fH = 2
	goto F
fP:
	tY = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	fF = Fn3937(m, tY, fE)
	a = m.M
	b = m.StepsLeft
	if fF != 2 {
		fH = fF
		goto F
	}
	jc = fF
	goto fQ
fJ:
	m.StepsLeft = b - 1
	Fn5009(m, 16795314, bu)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		goto fN
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	m.G0 = bu + 16
	jf = fH
	goto G
cc:
	R = *(*int32)(unsafe.Add(a, uint32(L - -64)))
	jl = 8
	N = *(*int32)(unsafe.Add(a, uint32(fJ+jl)))
	aa = *(*int32)(unsafe.Add(a, uint32(L+60)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+jl)))
	S = *(*int32)(unsafe.Add(a, uint32(L+112)))
	jm = aP + S<<2
	uf = *(*int32)(unsafe.Add(a, uint32(jm)))
	if uint32(N) < uint32(uf) {
		bG = S
		bH = N
		dR = L
		gg = jm
		dS = Y
		j5 = fK
		j6 = aP
		bI = R
		dT = Z
		dU = aa
		dV = dr
		ed = ad
		goto cy
	}
	bv = S + 1
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bv) < uint32(ds) {
		goto fR
	}
fS:
	bK = S
	bL = N
	ac = S + R
	aT = bv
	bM = Y
	bN = ds
	bO = aP
	bP = R
	ao = Z
	bQ = aa
	bR = dr
	bU = ad
	goto d
fT:
	aQ = S + 9
	if uint32(aQ) < uint32(ds) {
		goto fU
	}
	bw = ds
fV:
	uh = base.B2i32(uint32(bw) <= uint32(bv))
	if uint32(bw) <= uint32(bv) {
		d0 = S
		T = N
		bJ = L
		d1 = uh
		d2 = Y
		d3 = bw
		d4 = aP
		an = R
		aR = Z
		aS = aa
		d5 = aQ
		ee = ad
		goto k
	}
	dt = bw - 1
	am = S
	bx = aP + S<<2 + 4
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(N) < uint32(by) {
		goto fX
	}
	if N == by {
		goto fY
	}
	jo = bx + 4
	fL = am + 1
	if dt != fL {
		am = fL
		bx = jo
		goto fW
	}
	d0 = fL
	T = N
	bJ = L
	d1 = jo
	d2 = Y
	d3 = dt
	d4 = by
	an = R
	aR = Z
	aS = aa
	d5 = aQ
	ee = ad
	goto k
fR:
	ug = *(*int32)(unsafe.Add(a, uint32(bv<<2+aP)))
	if uint32(ug) <= uint32(N) {
		goto fT
	}
	goto fS
fU:
	bw = aQ
	goto fV
fX:
	*(*int32)(unsafe.Add(a, uint32(L+112))) = am
	bK = am
	bL = N
	ac = am + R
	aT = bx
	bM = Y
	bN = dt
	bO = by
	bP = R
	ao = Z
	bQ = aa
	bR = aQ
	bU = ad
	goto d
fY:
	jn = am + 1
	*(*int32)(unsafe.Add(a, uint32(L+112))) = jn
	bK = am
	bL = N
	ac = jn + R
	aT = bx
	bM = Y
	bN = dt
	bO = by
	bP = R
	ao = Z
	bQ = aa
	bR = aQ
	bU = ad
	goto d
ce:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bz+2))))
	jr = 0
	js = base.B2i32(fT&4 == jr)
	if js == jr {
		goto fZ
	}
	jt = 0
	du = base.B2i32(fT&8 == jt)
	if du == jt {
		goto f0
	}
	if fT&16 != 0 {
		goto f1
	}
	um = *(*int32)(unsafe.Add(a, uint32(fM+68)))
	dv = du
	dw = um
o:
	un = *(*int32)(unsafe.Add(a, uint32(bz+40)))
	uo = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	dx = uo
	dy = un
	dz = dw
	fU = dv
	goto cf
fZ:
	uj = *(*int32)(unsafe.Add(a, _consts[33]))
	dv = js
	dw = uj
	goto o
f0:
	uk = *(*int32)(unsafe.Add(a, _consts[32]))
	dv = du
	dw = uk
	goto o
f1:
	ul = *(*int32)(unsafe.Add(a, _consts[36]))
	dv = du
	dw = ul
	goto o
cg:
	uq = m.G1
	if uq == 2 {
		goto f2
	}
	dA = dy
	fW = dx
	fX = dz
f3:
	uy = m.G1
	uz = m.G1
	if uz == 2 {
		goto f4
	}
	ju = 0
f5:
	if base.B2i32(uy == 0)|base.B2i32(ju == 0) != 0 {
		goto f6
	}
	jw = dA
f7:
	uI = m.G1
	if uI == 0 {
		goto f8
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	uS = m.G1
	if uS == 1 {
		e = dx
		f = dy
		g = dz
		h = fU
		i = fO
		j = fP
		k = fQ
		l = bA
		n = fR
		o = fS
		r = gu
		p = 29
		goto a
	}
	bB = jx
	goto ch
f2:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 12
	uu = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(uu)))
	uv = *(*int32)(unsafe.Add(a, uint32(fV)))
	uw = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	dA = uv
	fW = uw
	fX = ux
	goto f3
f9:
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = jv
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + 4
	uO = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = dA
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = fX
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + 12
	jx = 0
	goto H
f4:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 4
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	ju = uF
	goto f5
f6:
	jv = 0
	m.StepsLeft = b - 1
	uG = Fn9883(m, dA, fW, fX, jv)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		goto f9
	}
	jw = uG
	goto f7
f8:
	jx = jw
	goto H
ci:
	if bB&1 == 0 {
		m.StepsLeft = b - 1
		uU = Fn9892(m, bB)
		a = m.M
		b = m.StepsLeft
		y = uU
		z = bA
		goto b
	}
	y = bB<<8 | 14
	z = bA
	goto b
ck:
	y = 6
	z = fZ
	goto b
cm:
	jJ = (dB - 1) & 65535
	if uint32(jJ) <= 151 {
		goto ga
	}
	f8 = 17014971
gb:
	*(*int32)(unsafe.Add(a, uint32(bC))) = f8
	f9 = f8
	goto cn
ga:
	uX = *(*int32)(unsafe.Add(a, uint32(jJ<<2)+uint32(_consts[37])))
	f8 = uX
	goto gb
co:
	uZ = m.G1
	if uZ == 2 {
		goto gc
	}
	ga = 16814627
	dC = bC
gd:
	u6 = m.G1
	if u6 == 2 {
		goto ge
	}
	jL = 0
gf:
	vd = m.G1
	if vd == 0 {
		goto gg
	}
gh:
	vf = m.G1
	jN = 0
	if base.B2i32(vf == jN)|base.B2i32(jL == jN) != 0 {
		goto gi
	}
gj:
	vh = m.G1
	if vh == 0 {
		goto gk
	}
gl:
	vr = m.G1
	if vr == 1 {
		e = f9
		f = f0
		g = f1
		h = f2
		i = f4
		j = dB
		k = f5
		l = bC
		n = f6
		o = f7
		r = gv
		p = 30
		goto a
	}
	goto cp
gc:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 8
	u3 = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = *(*int32)(unsafe.Add(a, uint32(jK)))
	u5 = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	ga = u4
	dC = u5
	goto gd
gm:
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = 0
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + 4
	vn = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ga
	*(*int32)(unsafe.Add(a, uint32(jO)+4)) = dC
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 8
	goto gl
ge:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	jL = vc
	goto gf
gg:
	ve = m.G0
	jM = ve - 16
	m.G0 = jM
	*(*int32)(unsafe.Add(a, uint32(jM)+12)) = dC
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn5007(m, ga, dC)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		goto gm
	}
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	jQ = bD + 16
	xo = *(*float64)(unsafe.Add(a, uint32(jQ)))
	dK = jQ
	bT = xo
	goto ct
cu:
	dL = 0
	vv = m.G1
	if vv == 2 {
		goto gn
	}
	gw = bT
	jR = dL
	jS = dL
	jT = dL
gp:
	vD = m.G1
	if vD == 2 {
		goto gq
	}
	gc = dL
gr:
	vK = m.G1
	if vK == 0 {
		goto gs
	}
	dN = jR
	dO = jS
	ge = jT
gt:
	vN = m.G1
	jV = 0
	if base.B2i32(vN == jV)|base.B2i32(gc == jV) != 0 {
		goto gu
	}
	ab = dN
gv:
	vQ = m.G1
	if vQ == 0 {
		goto gw
	}
	gf = dO
gx:
	vR = m.G1
	if vR == 0 {
		goto gy
	}
gz:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(gc == 1) != 0 {
		goto gA
	}
h:
	vV = m.G1
	if vV == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	v5 = m.G1
	if v5 == 1 {
		e = dK
		f = bD
		g = dD
		h = gb
		i = dF
		j = dG
		k = dH
		l = bE
		n = dI
		o = dJ
		r = bT
		p = 31
		goto a
	}
	bF = j0
	goto cv
gn:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 20
	vz = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(vz)))
	xp = *(*float64)(unsafe.Add(a, uint32(dM)))
	vA = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	vB = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	vC = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	gw = xp
	jR = vC
	jS = vA
	jT = vB
	goto gp
J:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = jZ
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*float64)(unsafe.Add(a, uint32(dP))) = gw
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = jX
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = jY
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = ge
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 20
	j0 = 0
	goto I
gq:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 4
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	gc = vJ
	goto gr
gs:
	vL = m.G0
	gd = vL - 16
	m.G0 = gd
	m.StepsLeft = b - 1
	jU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gd)+12)) = jU
	vM = *(*int32)(unsafe.Add(a, _consts[38]))
	dN = jU
	dO = vM
	ge = gd
	goto gt
gu:
	m.StepsLeft = b - 1
	vO = Fn5541(m, dN, dO, 4, 20)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		jX = dN
		jY = dO
		jZ = 0
		goto J
	}
	ab = vO
	goto gv
gw:
	*(*float64)(unsafe.Add(a, uint32(ab+12))) = gw
	gf = base.B2i32(ab == 0)
	goto gx
gy:
	if gf != 0 {
		goto h
	}
	if ab&3 != 0 {
		goto h
	}
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if vS&8 != 0 {
		goto h
	}
	goto gz
gA:
	m.StepsLeft = b - 1
	Fn10498(m, ab)
	a = m.M
	b = m.StepsLeft
	jW = 1
	vU = m.G1
	if vU == jW {
		jX = ab
		jY = gf
		jZ = jW
		goto J
	}
	goto h
gB:
	m.G0 = ge + 16
	j0 = ab
	goto I
cw:
	v7 = m.G1
	if v7 == 2 {
		goto gC
	}
	dQ = bF
gD:
	we = m.G1
	wf = m.G1
	if wf == 2 {
		goto gE
	}
	j1 = 0
gF:
	if base.B2i32(we == 0)|base.B2i32(j1 == 0) != 0 {
		goto gG
	}
gH:
	wn = m.G1
	if wn == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	wy = m.G1
	if wy == 1 {
		e = dK
		f = bD
		g = dD
		h = bF
		i = dF
		j = dG
		k = dH
		l = bE
		n = dI
		o = dJ
		r = bT
		p = 32
		goto a
	}
	j4 = j3
	goto cx
gC:
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa - 4
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	dQ = wd
	goto gD
gJ:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = 0
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	j2 = 4
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + j2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = dQ
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + j2
	j3 = 0
	goto K
gE:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 4
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	j1 = wl
	goto gF
gG:
	m.StepsLeft = b - 1
	Fn8255(m, dQ)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		goto gJ
	}
	goto gH
gI:
	j3 = dQ
	goto K
cz:
	gh = bG - 8
	if uint32(bG) < uint32(gh) {
		goto gK
	}
	dW = gh
gL:
	dX = bG
	dY = gg - 4
	j7 = gh
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dX) <= uint32(dW) {
		d0 = dX
		T = bH
		bJ = dR
		d1 = dY
		d2 = dS
		d3 = dW
		d4 = j7
		an = bI
		aR = dT
		aS = dU
		d5 = dV
		ee = ed
		goto k
	}
	dZ = dX - 1
	gi = *(*int32)(unsafe.Add(a, uint32(dY)))
	j8 = dY - 4
	if uint32(bH) < uint32(gi) {
		dX = dZ
		dY = j8
		j7 = gi
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(dR+112))) = dZ
	bK = dZ
	bL = bH
	ac = dZ + bI
	aT = j8
	bM = dS
	bN = dW
	bO = gi
	bP = bI
	ao = dT
	bQ = dU
	bR = dV
	bU = ed
	goto d
gK:
	dW = 0
	goto gL
cA:
	j9 = 8
	d6 = aR + j9
	wC = *(*int32)(unsafe.Add(a, uint32(aS)))
	ka = *(*int32)(unsafe.Add(a, uint32(aS+j9)))
	d7 = 0
	gj = wC - 1
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(uint32(gj-d7)>>1) + d7
	d9 = *(*int32)(unsafe.Add(a, uint32(ka+d8<<2)))
	if T == d9 {
		goto gO
	}
	wD = base.B2i32(uint32(d9) < uint32(T))
	if uint32(d9) < uint32(T) {
		goto gP
	}
	ea = d7
gQ:
	if uint32(d9) < uint32(T) {
		goto gR
	}
	gk = d8 - 1
gS:
	if uint32(ea) <= uint32(gk) {
		d7 = ea
		gj = gk
		goto gN
	}
	kb = ea - 1
	*(*int32)(unsafe.Add(a, uint32(d6))) = kb + an
	wE = *(*int32)(unsafe.Add(a, uint32(ka+kb<<2)))
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = T - wE
gT:
	kc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ+112))) = kc - an
	kd = kc
	goto cB
gO:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = an + d8
	goto gT
gP:
	ea = d8 + 1
	goto gQ
gR:
	gk = gj
	goto gS
cC:
	kf = 1
	y = ac<<(uint(kf)%32) | kf
	z = ao
	goto b
cD:
	gl = 0
	wH = m.G1
	if wH == 2 {
		goto gU
	}
	bS = ac
	kg = gl
	kh = gl
gV:
	wP = m.G1
	if wP == 2 {
		goto gW
	}
	ki = gl
gX:
	wW = m.G1
	if wW == 0 {
		goto gY
	}
	eb = kg
	ec = kh
gZ:
	wY = m.G1
	kk = 0
	if base.B2i32(wY == kk)|base.B2i32(ki == kk) != 0 {
		goto g0
	}
	ap = eb
g1:
	w1 = m.G1
	if w1 == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	xc = m.G1
	if xc == 1 {
		e = bK
		f = bL
		g = ac
		h = aT
		i = bN
		j = bO
		k = bP
		l = ao
		n = bQ
		o = bR
		r = bU
		p = 33
		goto a
	}
	kp = ko
	goto cE
gU:
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK - 12
	wL = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(wL)))
	wM = *(*int32)(unsafe.Add(a, uint32(gm)))
	wN = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	bS = wM
	kg = wN
	kh = wO
	goto gV
g3:
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = 0
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + 4
	w8 = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = bS
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(gq)+8)) = ec
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb + 12
	ko = 0
	goto L
gW:
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS - 4
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	ki = wV
	goto gX
gY:
	kj = bS >> 31
	wX = *(*int32)(unsafe.Add(a, _consts[39]))
	eb = wX
	ec = kj ^ bS - kj
	goto gZ
g0:
	gn = 1
	m.StepsLeft = b - 1
	wZ = Fn4117(m, eb, gn, gn)
	a = m.M
	b = m.StepsLeft
	w0 = m.G1
	if w0 == gn {
		goto g3
	}
	ap = wZ
	goto g1
g2:
	gp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gp&16384 != 0 {
		goto g4
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = ec
	km = gp
	kn = 1
g5:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = kn
	if bS < 0 {
		goto g6
	}
g7:
	ko = ap
	goto L
g4:
	kl = gp&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = kl
	km = kl
	kn = ec
	goto g5
g6:
	*(*int32)(unsafe.Add(a, uint32(ap))) = km & -8193
	goto g7
cF:
	m.G0 = z + 16
	m.StepsLeft = b
	return y
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, e9, fa, fb, fc, fd, y, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, c, e, u, aK, A, c3, c4, a9, V, W, c5, D, fq int32
	var fr, fs, ft, fu, fv, fw, d, fx, fy, c6, c7, fz, w, bX, F, fA int32
	var c8, fB, ba, fC, bY, c9, bZ, da, db, bb, fD, dc, fE, dd, fF, de int32
	var fG, bc, df, b0, b1, bd, b2, b3, fH, dg, fI, fJ, f, fK, dh, b4 int32
	var fL, di, dj, dk, fM, fN, dl, dm, dn, do, dp, fO, dq, dr, ds, fP int32
	var fQ, be, ae, bf, b5, fR, fS, dt, fT, G, fU, du, fV, dv, fW, fX int32
	var dw, b6, dx, af, aL, b7, fY, fZ, f0, f1, f2, dy, f3, f4, bg, bh int32
	var ag, as, f5, dz, f6, f7, aM, f8, dA, f9, ga, b8, gb, gc, gd, b9 int32
	var ge, gf, dB, ca, bi, cb, bj, gg, gh, gi, H, gj, dC, cc, gk, dD int32
	var gl, dE, gm, dF, cd, dG, gn, gp, bk, bl, ce, aN, cf, gq, dH, gr int32
	var gs, aO, gt, dI, at, bm, bn, cg, bo, ch, dJ, bp, bq, br, gu, aP int32
	var ci, cj, dK, dL, dM, dN, dO, dP, B, ck, I, cl, cm, cn, J, K int32
	var L, N, gv, dQ, X, dR, co, C, gw, dS, gx, aQ, gy, dT, dU, gz int32
	var aR, Y, gA, gB, bs, gC, ah, gD, gE, gF, gG, gH, O, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, aS, bt, cp, aT, dV, dW, dX, dY, dZ, gR int32
	var gS, gT, gU, gV, gW, gX, bu, gY, gZ, cq, d0, g0, cr, g1, d1, cs int32
	var ct, bv, cu, cv, g2, d2, d3, g3, g4, Z, g5, g6, bw, g7, g8, d4 int32
	var g9, ha, hb, hc, hd, he, hf, cw, cx, cy, hg, hh, hi, hj, hk, hl int32
	var P, hm, hn, ho, hp, hq, bx, hr, d5, hs, cz, cA, d6, d7, ai, au int32
	var av, aw, ax, ay, az, aA, aB, aC, ht, hu, by, hv, aj, hw, hx, hy int32
	var hz, hA, Q, hB, hC, hD, hE, hF, hG, hH, hI, hJ, aU, bz, cB, aV int32
	var d8, d9, ea, eb, ec, hK, hL, hM, hN, hO, hP, hQ, bA, hR, hS, cC int32
	var ed, hT, cD, hU, ee, cE, cF, bB, cG, cH, hV, ef, eg, hW, hX, aa int32
	var hY, hZ, bC, h0, h1, eh, h2, h3, h4, h5, h6, h7, h8, cI, cJ, cK int32
	var h9, ia, ib, ic, id, ie, R, ig, ih, ii, ij, ik, S, E, ak, cL int32
	var cM, aW, cN, bD, bE, aD, il, ei, im, in, bF, bG, bH, io, ej, ip int32
	var iq, aX, ir, ek, el, em, is, it, al, en, aE, eo, iu, am, iv, iw int32
	var ep, eq, aF, ix, aG, er, iy, es, iz, et, cO, an, ao, ab, ap, bI int32
	var cP, cQ, bJ, aY, bK, iA, eu, iB, iC, aH, iD, ev, cR, ew, iE, iF int32
	var bL, bM, cS, aZ, iG, ex, iH, iI, a0, iJ, ey, g, v, x, aq, a1 int32
	var a2, a3, a4, a5, T, iK, bN, iL, iM, iN, h, iO, ez, eA, iP, eB int32
	var eC, eD, iQ, eE, eF, eG, eH, eI, bO, cT, a6, bP, iR, iS, iT, eJ int32
	var iU, eK, eL, eM, iV, iW, bQ, bR, ar, iX, iY, iZ, ac, i0, eN, i1 int32
	var eO, i2, i3, eP, cU, eQ, eR, i4, i5, eS, i6, eT, i7, bS, bT, aI int32
	var aJ, a7, i8, eU, i9, ja, a8, jb, eV, jc, jd, cV, je, jf, jg, eW int32
	var jh, ji, eX, cW, bU, cX, cY, jj, jk, jl, ad, jm, eY, cZ, jn, eZ int32
	var jo, e0, jp, e1, c0, e2, jq, jr, c1, c2, e3, bV, e4, js, e5, jt int32
	var ju, bW, jv, e6, jw, i, j, k, l, n, o, p, q, r, s, t int32
	var jx, jy, jz, jA, jB, jC, z, jD, jE, jF int32
	var e7, e8 int64
	U = 0
	e9 = m.G1
	if e9 == 2 {
		goto r
	}
	c = l0
	e = l1
	u = l2
	aK = l3
	A = l4
	c3 = U
	c4 = U
	a9 = U
	V = U
	W = U
	c5 = U
	D = U
s:
	fq = m.G1
	if fq == 2 {
		goto t
	}
	d = U
u:
	fx = m.G1
	if fx == 0 {
		goto v
	}
	w = c3
	bX = c4
	F = c5
w:
	fA = m.G1
	if fA == 0 {
		goto x
	}
	bd = w
	b2 = bX
	b3 = a9
y:
	fH = m.G1
	dg = 0
	if base.B2i32(fH == dg)|base.B2i32(d == dg) != 0 {
		goto z
	}
	f = b2
A:
	fK = m.G1
	if fK == 0 {
		goto B
	}
	be = bd
	ae = b3
	bf = V
	b5 = W
C:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	G = be
E:
	fU = m.G1
	if fU == 0 {
		goto F
	}
	af = ae
	aL = bf
	b7 = b5
G:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	bg = A
	bh = G
	ag = b7
	as = D
K:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	aM = bh
M:
	f8 = m.G1
	if f8 == 0 {
		goto N
	}
	bi = bg
	cb = aM
	bj = aL
O:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	H = cb
Q:
	gj = m.G1
	if gj == 0 {
		goto R
	}
	bk = e
	bl = u
	ce = bi
	aN = f
	cf = af
S:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	aO = c
U:
	gt = m.G1
	if gt == 0 {
		goto V
	}
	at = aO
	bm = bk
	bn = bl
	cg = ce
	bo = H
	ch = aN
	dJ = cf
	bp = bj
	bq = ag
	br = as
W:
	gu = m.G1
	if gu == 0 {
		goto X
	}
	dN = cg
	dO = ch
	dP = dJ
Y:
	B = at
	ck = bm
	I = bn
	cl = dN
	cm = bo
	cn = dO
	J = dP
	K = bp
	L = bq
	N = br
l:
	gv = m.G1
	if gv != 0 {
		goto Z
	}
	dQ = B
aa:
	X = ck
	dR = cl
	co = cm
	C = dQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto ac
	}
	aR = dR
	Y = co
ad:
	gA = m.G1
	if gA == 0 {
		goto ae
	}
	bs = X
af:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
ah:
	hq = m.G1
	if hq == 0 {
		goto b
	}
	bx = bs
ai:
	hr = m.G1
	if hr == 0 {
		goto aj
	}
	d6 = aR
	d7 = C
ak:
	ai = B
	au = bx
	av = I
	aw = d6
	ax = Y
	ay = d7
	az = J
	aA = K
	aB = L
	aC = N
d:
	ht = m.G1
	if ht == 0 {
		goto al
	}
	by = au
am:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
ao:
	ik = m.G1
	if ik == 0 {
		goto b
	}
	S = ai
	E = by
	ak = av
	cL = aw
	cM = ax
	aW = ay
	cN = az
	bD = aA
	bE = aB
	aD = aC
m:
	il = m.G1
	if il == 0 {
		goto ap
	}
	bF = cL
	bG = cM
	bH = cN
aq:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	aX = bG
as:
	ir = m.G1
	if ir == 0 {
		goto at
	}
	bI = bF
	cP = aX
	cQ = aW
	bJ = bH
	aY = bD
	bK = bE
au:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	aH = cP
aw:
	iD = m.G1
	if iD == 0 {
		goto ax
	}
	bL = E
	bM = ak
	cS = bI
	aZ = cQ
ay:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
	a0 = S
aA:
	iJ = m.G1
	if iJ == 0 {
		goto aB
	}
	g = a0
	v = bL
	x = bM
	aq = cS
	a1 = aH
	a2 = aZ
	a3 = bJ
	a4 = aY
	a5 = bK
	T = aD
e:
	iK = m.G1
	if iK != 0 {
		goto aC
	}
	bN = a1 + 44
aD:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 11) != 0 {
		goto aE
	}
	h = a2
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	bO = bN
	cT = a3
	a6 = a4
	bP = a5
aH:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	iT = m.G1
	if iT == 0 {
		goto aK
	}
	bQ = aq
	bR = bO
	ar = cT
aL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	ac = bR
aN:
	i0 = m.G1
	if i0 == 0 {
		goto aO
	}
	bS = bQ
	bT = ac
	aI = ar
	aJ = a6
	a7 = bP
aP:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	a8 = bT
aR:
	jb = m.G1
	if jb == 0 {
		goto aS
	}
	bU = bS
	cX = a8
	cY = aI
aT:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	ad = cX
aV:
	jm = m.G1
	if jm == 0 {
		goto aW
	}
	c1 = v
	c2 = x
	e3 = bU
	bV = h
	e4 = cY
aX:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 16) != 0 {
		goto aY
	}
	bW = g
aZ:
	jv = m.G1
	if jv == 0 {
		goto a0
	}
b:
	jw = m.G1
	if jw == 0 {
		goto a1
	}
a2:
	m.StepsLeft = b
	return
r:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 48
	fd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	ff = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fn = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fe
	e = fp
	u = ff
	aK = fg
	A = fh
	c3 = fi
	c4 = fj
	a9 = fk
	V = fl
	W = fm
	c5 = fn
	D = fo
	goto s
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = t
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = s
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 48
	m.StepsLeft = b
	return
t:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	d = fw
	goto u
v:
	fy = m.G0
	c6 = fy - 48
	m.G0 = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fz = *(*int32)(unsafe.Add(a, uint32(c7+24)))
	w = c7
	bX = base.B2i32(fz == 0)
	F = c6
	goto w
x:
	if bX != 0 {
		bb = a9
		goto n
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fB = base.B2i32(c8 != 1)
	if c8 != 1 {
		b0 = fB
		b1 = a9
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w+36)))
	fC = base.B2i32(ba == 0)
	if ba == 0 {
		b0 = ba
		b1 = fC
		goto o
	}
	bY = ba
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if c9 != 0 {
		bb = c9
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	da = 0
	db = base.B2i32(bZ == da)
	if db == da {
		bY = bZ
		goto a3
	}
	b0 = bZ
	b1 = db
o:
	bd = w + 44
	b2 = b0
	b3 = b1
	goto y
n:
	fD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(fD+84))))
	fE = base.B2i32(dc&31 == 6)
	if dc&31 == 6 {
		B = c
		ck = e
		I = u
		cl = A
		cm = w
		cn = fE
		J = bb
		K = V
		L = W
		N = D
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fF = base.B2i32(dd == 0)
	if dd == 0 {
		B = c
		ck = e
		I = u
		cl = A
		cm = w
		cn = fF
		J = bb
		K = V
		L = W
		N = D
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fG = base.B2i32(de != 1)
	if de != 1 {
		g = c
		v = e
		x = u
		aq = A
		a1 = w
		a2 = fG
		a3 = bb
		a4 = V
		a5 = W
		T = D
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w+36)))
	df = base.B2i32(bc == 0)
	if bc == 0 {
		g = c
		v = e
		x = u
		aq = A
		a1 = w
		a2 = bc
		a3 = df
		a4 = V
		a5 = W
		T = D
		goto e
	}
	at = c
	bm = e
	bn = u
	cg = A
	bo = w
	ch = bc
	dJ = df
	bp = V
	bq = W
	br = D
	goto W
z:
	m.StepsLeft = b - 1
	fI = Fn6676(m, bd, 36)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = c
		j = e
		k = u
		l = A
		n = bd
		o = b2
		p = b3
		q = V
		r = W
		s = D
		t = 0
		goto a
	}
	f = fI
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	dh = 8
	b4 = c + dh
	fL = *(*int32)(unsafe.Add(a, uint32(b4)))
	di = fL + 68
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj + 1
	dk = f + 32
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	fN = fM & 192
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(fN)
	dl = 24
	e7 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+dl))) = e7
	dm = 16
	*(*int64)(unsafe.Add(a, uint32(f+dm))) = e7
	dn = 12
	*(*int32)(unsafe.Add(a, uint32(f+dn))) = dj
	do = u + dn
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = f
	*(*int32)(unsafe.Add(a, uint32(f+dh))) = dp
	*(*int32)(unsafe.Add(a, uint32(dp+4))) = f
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if fO&dm != 0 {
		goto a4
	}
	dr = 0
	ds = dl
a5:
	fP = *(*int32)(unsafe.Add(a, uint32(ds)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	be = dr + 44
	ae = fP
	bf = fQ
	b5 = b4
	goto C
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b4)))
	dr = dq
	ds = dq + 24
	goto a5
D:
	m.StepsLeft = b - 1
	fS = Fn6676(m, be, 20)
	a = m.M
	b = m.StepsLeft
	dt = 1
	fT = m.G1
	if fT == dt {
		i = c
		j = e
		k = u
		l = A
		n = be
		o = f
		p = ae
		q = bf
		r = b5
		s = D
		t = dt
		goto a
	}
	G = fS
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(G))) = 3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(G+12))) = ae
	if ae != 0 {
		goto a6
	}
a7:
	dw = G + 8
	b6 = u + 12
	dx = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	*(*int32)(unsafe.Add(a, uint32(b6))) = G
	*(*int32)(unsafe.Add(a, uint32(dx+4))) = G
	af = b6
	aL = 0
	b7 = dw
	goto G
a6:
	du = ae + 28
	fV = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = fV + 1
	dv = ae + 32
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	fX = fW | 8
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(fX)
	goto a7
H:
	m.StepsLeft = b - 1
	Fn6956(m, u, c, 0, A)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		i = c
		j = e
		k = u
		l = A
		n = G
		o = f
		p = af
		q = aL
		r = b7
		s = D
		t = 2
		goto a
	}
	goto I
J:
	f1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = c + 8
	f3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+24)))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = f4
	bg = f2
	bh = f1
	ag = dy
	as = F + 32
	goto K
L:
	dz = 1
	m.StepsLeft = b - 1
	f6 = Fn6675(m, c, bg, bh, 23, dz, as)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == dz {
		i = c
		j = e
		k = u
		l = bg
		n = bh
		o = f
		p = af
		q = aL
		r = ag
		s = as
		t = 3
		goto a
	}
	aM = f6
	goto M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = dA
	*(*int32)(unsafe.Add(a, uint32(af))) = aM
	*(*int32)(unsafe.Add(a, uint32(dA+4))) = aM
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f9&16 == 0 {
		goto a8
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+24)))
	b9 = gd + 28
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	dB = b9
	ca = gf
a9:
	bi = ca + 44
	cb = dB
	bj = ca
	goto O
a8:
	ga = *(*int32)(unsafe.Add(a, 24))
	b8 = ga + 28
	gb = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = gb + 1
	dB = b8
	ca = aL
	goto a9
P:
	m.StepsLeft = b - 1
	gh = Fn6676(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		i = c
		j = e
		k = u
		l = bi
		n = cb
		o = f
		p = af
		q = bj
		r = ag
		s = as
		t = 4
		goto a
	}
	H = gh
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(H))) = 3
	*(*int32)(unsafe.Add(a, uint32(H+16))) = -1
	dC = 12
	*(*int32)(unsafe.Add(a, uint32(H+dC))) = f
	cc = f + 32
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	dD = 8
	gl = gk | dD
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(gl)
	dE = f + 28
	gm = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = gm + 1
	dF = H + dD
	cd = u + dC
	dG = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	*(*int32)(unsafe.Add(a, uint32(cd))) = H
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = H
	if aK != 0 {
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	gp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = gp
	bl = gn
	ce = dF
	aN = cd
	cf = cc
	goto S
T:
	dH = 0
	m.StepsLeft = b - 1
	gr = Fn6672(m, c, bl, bk, 14, dH, dH)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		i = c
		j = bk
		k = bl
		l = ce
		n = H
		o = aN
		p = cf
		q = bj
		r = ag
		s = as
		t = 5
		goto a
	}
	aO = gr
	goto U
V:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = aO
	goto b
X:
	aP = ch
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ci == 0 {
		goto bb
	}
	dM = base.B2i32(at == 0)
	if at == 0 {
		ai = at
		au = bm
		av = bn
		aw = dM
		ax = bo
		ay = aP
		az = ci
		aA = bp
		aB = bq
		aC = br
		goto d
	}
	dN = dM
	dO = aP
	dP = ci
	goto Y
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dK = 0
	dL = base.B2i32(cj == dK)
	if dL == dK {
		aP = cj
		goto ba
	}
	g = at
	v = bm
	x = bn
	aq = cg
	a1 = bo
	a2 = cj
	a3 = dL
	a4 = bp
	a5 = bq
	T = br
	goto e
Z:
	dQ = cn
	goto aa
ac:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	gx = base.B2i32(dS&16 == 0)
	if dS&16 == 0 {
		ai = B
		au = X
		av = I
		aw = gx
		ax = co
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	gy = base.B2i32(aQ == 0)
	if aQ == 0 {
		ai = B
		au = X
		av = I
		aw = gy
		ax = aQ
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	if dT != 0 {
		S = B
		E = X
		ak = I
		cL = dT
		cM = aQ
		aW = C
		cN = J
		bD = K
		bE = L
		aD = N
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C+4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dU+84))))
	aR = gz&31 - 2
	Y = dU
	goto ad
ae:
	switch aR {
	case 0:
		S = B
		E = X
		ak = I
		cL = aR
		cM = Y
		aW = C
		cN = J
		bD = K
		bE = L
		aD = N
		goto m
	default:
		bx = X
		goto ai
	case 4:
	}
	gB = *(*int32)(unsafe.Add(a, uint32(X)))
	bs = gB
	goto af
ag:
	ah = 0
	gD = m.G1
	if gD == 2 {
		goto bc
	}
	aS = B
	bt = bs
	cp = 16837963
	aT = ah
	dV = ah
	dW = ah
	dX = ah
	dY = ah
	dZ = ah
bd:
	gR = m.G1
	if gR == 2 {
		goto be
	}
	bu = ah
bf:
	gY = m.G1
	if gY == 0 {
		goto bg
	}
	cs = dV
	ct = dW
	bv = dX
	cu = dY
	cv = dZ
bh:
	g2 = m.G1
	d2 = 0
	if base.B2i32(g2 == d2)|base.B2i32(bu == d2) != 0 {
		goto bi
	}
	Z = aT
bj:
	g5 = m.G1
	if g5 == 0 {
		goto bk
	}
	bw = bt
bl:
	g7 = m.G1
	if g7 == 0 {
		goto bm
	}
bn:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bu == 1) != 0 {
		goto bo
	}
f:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(bu == 2) != 0 {
		goto bp
	}
bq:
	hc = m.G1
	if hc == 0 {
		goto g
	}
br:
	hd = m.G1
	if hd == 0 {
		goto bs
	}
g:
	hf = m.G1
	if hf == 0 {
		goto bt
	}
p:
	hp = m.G1
	if hp == 1 {
		i = B
		j = bs
		k = I
		l = aR
		n = Y
		o = C
		p = J
		q = K
		r = L
		s = N
		t = 6
		goto a
	}
	goto ah
bc:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 36
	gH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(O)))
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aS = gI
	bt = gQ
	cp = gJ
	aT = gK
	dV = gL
	dW = gM
	dX = gN
	dY = gO
	dZ = gP
	goto bd
h:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = cy
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = cu
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = cv
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	goto p
be:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bu = gX
	goto bf
bg:
	gZ = m.G0
	cq = gZ - 16
	m.G0 = cq
	d0 = aS + 8
	g0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cr = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.StepsLeft = b - 1
	g1 = Fn7048(m, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = aT
	if cr != 6 {
		goto bu
	}
	d1 = 0
bv:
	cs = cr
	ct = cq
	bv = d0
	cu = d1
	cv = g1
	goto bh
bu:
	d1 = cr
	goto bv
bi:
	d3 = 0
	m.StepsLeft = b - 1
	g3 = Fn4978(m, cu, cv, bt, -1, d3, cp, aT)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		cw = bt
		cx = aT
		cy = d3
		goto h
	}
	Z = g3
	goto bj
bk:
	switch cs {
	case 0:
		goto br
	default:
		goto g
	case 2:
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Z
	bw = base.B2i32(Z == 0)
	goto bl
bm:
	if bw != 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5546(m, aS, Z)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	g9 = m.G1
	if g9 == d4 {
		cw = bw
		cx = Z
		cy = d4
		goto h
	}
	goto f
bp:
	m.StepsLeft = b - 1
	Fn5208(m, Z)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		cw = bw
		cx = Z
		cy = 2
		goto h
	}
	goto bq
bs:
	he = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 6
	goto g
bt:
	m.G0 = ct + 16
	goto p
aj:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+86))))
	hs = base.B2i32(d5&32 == 0)
	if d5&32 == 0 {
		ai = B
		au = bx
		av = I
		aw = hs
		ax = Y
		ay = C
		az = J
		aA = K
		aB = L
		aC = N
		goto d
	}
	cz = Y + 104
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		X = bx
		dR = cz
		co = Y
		C = cA
		goto ab
	}
	d6 = cz
	d7 = cA
	goto ak
al:
	hu = *(*int32)(unsafe.Add(a, uint32(au)))
	by = hu
	goto am
an:
	aj = 0
	hw = m.G1
	if hw == 2 {
		goto bw
	}
	aU = ai
	bz = by
	cB = 16837963
	aV = aj
	d8 = aj
	d9 = aj
	ea = aj
	eb = aj
	ec = aj
bx:
	hK = m.G1
	if hK == 2 {
		goto by
	}
	bA = aj
bz:
	hR = m.G1
	if hR == 0 {
		goto bA
	}
	cE = d8
	cF = d9
	bB = ea
	cG = eb
	cH = ec
bB:
	hV = m.G1
	ef = 0
	if base.B2i32(hV == ef)|base.B2i32(bA == ef) != 0 {
		goto bC
	}
	aa = aV
bD:
	hY = m.G1
	if hY == 0 {
		goto bE
	}
	bC = bz
bF:
	h0 = m.G1
	if h0 == 0 {
		goto bG
	}
bH:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bA == 1) != 0 {
		goto bI
	}
i:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bA == 2) != 0 {
		goto bJ
	}
bK:
	h5 = m.G1
	if h5 == 0 {
		goto j
	}
bL:
	h6 = m.G1
	if h6 == 0 {
		goto bM
	}
j:
	h8 = m.G1
	if h8 == 0 {
		goto bN
	}
q:
	ij = m.G1
	if ij == 1 {
		i = ai
		j = by
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 7
		goto a
	}
	goto ao
bw:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 36
	hA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(Q)))
	hC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	hH = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	hI = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	hJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aU = hB
	bz = hJ
	cB = hC
	aV = hD
	d8 = hE
	d9 = hF
	ea = hG
	eb = hH
	ec = hI
	goto bx
k:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = cK
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = cH
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 36
	goto q
by:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bA = hQ
	goto bz
bA:
	hS = m.G0
	cC = hS - 16
	m.G0 = cC
	ed = aU + 8
	hT = *(*int32)(unsafe.Add(a, uint32(ed)))
	cD = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.StepsLeft = b - 1
	hU = Fn7048(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = aV
	if cD != 6 {
		goto bO
	}
	ee = 0
bP:
	cE = cD
	cF = cC
	bB = ed
	cG = ee
	cH = hU
	goto bB
bO:
	ee = cD
	goto bP
bC:
	eg = 0
	m.StepsLeft = b - 1
	hW = Fn4978(m, cG, cH, bz, -1, eg, cB, aV)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		cI = bz
		cJ = aV
		cK = eg
		goto k
	}
	aa = hW
	goto bD
bE:
	switch cE {
	case 0:
		goto bL
	default:
		goto j
	case 2:
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aa
	bC = base.B2i32(aa == 0)
	goto bF
bG:
	if bC != 0 {
		goto i
	}
	if aa&3 != 0 {
		goto i
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5546(m, aU, aa)
	a = m.M
	b = m.StepsLeft
	eh = 1
	h2 = m.G1
	if h2 == eh {
		cI = bC
		cJ = aa
		cK = eh
		goto k
	}
	goto i
bJ:
	m.StepsLeft = b - 1
	Fn5208(m, aa)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		cI = bC
		cJ = aa
		cK = 2
		goto k
	}
	goto bK
bM:
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 6
	goto j
bN:
	m.G0 = cF + 16
	goto q
ap:
	ei = E + 4
	im = *(*int32)(unsafe.Add(a, uint32(ei)))
	in = *(*int32)(unsafe.Add(a, uint32(E)))
	bF = in
	bG = im
	bH = ei
	goto aq
ar:
	ej = 0
	m.StepsLeft = b - 1
	ip = Fn6672(m, S, bF, bG, 14, ej, ej)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		i = S
		j = E
		k = ak
		l = bF
		n = bG
		o = aW
		p = bH
		q = bD
		r = bE
		s = aD
		t = 8
		goto a
	}
	aX = ip
	goto as
at:
	ek = aX + 8
	el = ak + 12
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em
	*(*int32)(unsafe.Add(a, uint32(el))) = aX
	*(*int32)(unsafe.Add(a, uint32(em+4))) = aX
	is = *(*int32)(unsafe.Add(a, uint32(bH)))
	it = *(*int32)(unsafe.Add(a, uint32(E)))
	al = aW
	en = ek
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 11
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	iu = base.B2i32(eo&16 == 0)
	if eo&16 == 0 {
		an = iu
		ao = al
		ab = aE
		ap = en
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	iv = base.B2i32(am == 0)
	if am == 0 {
		an = am
		ao = al
		ab = aE
		ap = iv
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am+16)))
	ep = 0
	eq = base.B2i32(iw == ep)
	if eq == ep {
		goto bR
	}
	aF = *(*int32)(unsafe.Add(a, uint32(al+4)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aF+84))))
	aG = ix&31 - 1
	switch aG {
	case 0, 5:
		an = am
		ao = aF
		ab = aE
		ap = aG
		goto c
	case 1:
		goto bS
	default:
	}
bT:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aF+86))))
	iz = base.B2i32(es&32 == 0)
	if es&32 == 0 {
		an = iz
		ao = aF
		ab = aE
		ap = aG
		goto c
	}
	et = aF + 104
	cO = *(*int32)(unsafe.Add(a, uint32(et)))
	if cO != 0 {
		al = cO
		en = aG
		goto bQ
	}
	an = et
	ao = cO
	ab = aE
	ap = aG
c:
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	bI = is
	cP = an
	cQ = ao
	bJ = ab
	aY = it
	bK = ap
	goto au
bR:
	an = am
	ao = al
	ab = 65547
	ap = eq
	goto c
bS:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(am+57))))
	iy = base.B2i32(er != 1)
	if er != 1 {
		an = iy
		ao = aF
		ab = aE
		ap = aG
		goto c
	}
	goto bT
av:
	eu = 1
	m.StepsLeft = b - 1
	iB = Fn6675(m, S, aY, bI, 81, eu, F)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == eu {
		i = S
		j = E
		k = ak
		l = bI
		n = cP
		o = cQ
		p = bJ
		q = aY
		r = bK
		s = aD
		t = 9
		goto a
	}
	aH = iB
	goto aw
ax:
	ev = aH + 8
	cR = ak + 12
	ew = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	*(*int32)(unsafe.Add(a, uint32(cR))) = aH
	*(*int32)(unsafe.Add(a, uint32(ew+4))) = aH
	if aK == 0 {
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(E)))
	iF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bL = iF
	bM = iE
	cS = ev
	aZ = cR
	goto ay
az:
	ex = 0
	m.StepsLeft = b - 1
	iH = Fn6672(m, S, bM, bL, 9, ex, ex)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		i = S
		j = bL
		k = bM
		l = cS
		n = aH
		o = aZ
		p = bJ
		q = aY
		r = bK
		s = aD
		t = 10
		goto a
	}
	a0 = iH
	goto aA
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = ey
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = a0
	goto b
aC:
	bN = a1
	goto aD
aE:
	m.StepsLeft = b - 1
	iM = Fn6676(m, bN, 36)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = g
		j = v
		k = x
		l = aq
		n = bN
		o = a2
		p = a3
		q = a4
		r = a5
		s = T
		t = 11
		goto a
	}
	h = iM
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	ez = 8
	eA = g + ez
	iP = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = iP + 68
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC + 1
	eD = h + 32
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = iQ & 192
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(eE)
	e8 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = e8
	*(*int64)(unsafe.Add(a, uint32(h+16))) = e8
	eF = 12
	*(*int32)(unsafe.Add(a, uint32(h+eF))) = eC
	eG = x + eF
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = h
	eI = h + ez
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH
	*(*int32)(unsafe.Add(a, uint32(eH+4))) = h
	bO = 0
	cT = eI
	a6 = eA
	bP = eE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6956(m, x, g, 0, aq)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		i = g
		j = v
		k = x
		l = aq
		n = bO
		o = h
		p = cT
		q = a6
		r = bP
		s = T
		t = 12
		goto a
	}
	goto aJ
aK:
	eJ = 16
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iU&eJ != 0 {
		goto bU
	}
	eL = bO
	eM = eJ
bV:
	iV = *(*int32)(unsafe.Add(a, uint32(eM)))
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = iW
	bR = eL + 44
	ar = iV
	goto aL
bU:
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	eL = eK
	eM = eK + 16
	goto bV
aM:
	m.StepsLeft = b - 1
	iY = Fn6676(m, bR, 20)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		i = g
		j = v
		k = x
		l = bQ
		n = bR
		o = h
		p = ar
		q = a6
		r = bP
		s = T
		t = 13
		goto a
	}
	ac = iY
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 3
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ar
	if ar != 0 {
		goto bW
	}
bX:
	eP = 8
	cU = x + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ac+eP))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cU))) = ac
	eR = 4
	*(*int32)(unsafe.Add(a, uint32(eQ+eR))) = ac
	i4 = *(*int32)(unsafe.Add(a, uint32(v+eR)))
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	eS = g + eP
	i6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = 16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+eT)))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i7
	bS = i5
	bT = i4
	aI = cU
	aJ = eS
	a7 = F + eT
	goto aP
bW:
	eN = ar + 28
	i1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = i1 + 1
	eO = ar + 32
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	i3 = i2 | 8
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(i3)
	goto bX
aQ:
	eU = 1
	m.StepsLeft = b - 1
	i9 = Fn6675(m, g, bS, bT, 23, eU, a7)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == eU {
		i = g
		j = v
		k = x
		l = bS
		n = bT
		o = h
		p = aI
		q = aJ
		r = a7
		s = T
		t = 14
		goto a
	}
	a8 = i9
	goto aR
aS:
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = eV
	*(*int32)(unsafe.Add(a, uint32(aI))) = a8
	*(*int32)(unsafe.Add(a, uint32(eV+4))) = a8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if jc&16 == 0 {
		goto bY
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+16)))
	eW = jg + 28
	jh = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = jh + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eX = aI
	cW = ji
bZ:
	bU = cW + 44
	cX = cW
	cY = eX
	goto aT
bY:
	jd = *(*int32)(unsafe.Add(a, 16))
	cV = jd + 28
	je = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = je + 1
	eX = cV
	cW = 0
	goto bZ
aU:
	m.StepsLeft = b - 1
	jk = Fn6676(m, bU, 20)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		i = g
		j = v
		k = x
		l = bU
		n = cX
		o = h
		p = cY
		q = aJ
		r = a7
		s = T
		t = 15
		goto a
	}
	ad = jk
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 3
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = -1
	eY = 12
	*(*int32)(unsafe.Add(a, uint32(ad+eY))) = h
	cZ = h + 32
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	eZ = 8
	jo = jn | eZ
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jo)
	e0 = h + 28
	jp = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = jp + 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	c0 = x + eY
	e2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ad+eZ))) = e2
	*(*int32)(unsafe.Add(a, uint32(c0))) = ad
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = ad
	if aK != 0 {
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	jr = *(*int32)(unsafe.Add(a, uint32(v+4)))
	c1 = jr
	c2 = jq
	e3 = e1
	bV = c0
	e4 = cZ
	goto aX
aY:
	e5 = 0
	m.StepsLeft = b - 1
	jt = Fn6672(m, g, c2, c1, 14, e5, e5)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		i = g
		j = c1
		k = c2
		l = e3
		n = ad
		o = bV
		p = e4
		q = aJ
		r = a7
		s = T
		t = 16
		goto a
	}
	bW = jt
	goto aZ
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW+8))) = e6
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = bW
	goto b
a1:
	m.G0 = F + 48
	goto a2
}
func Fn6812(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, k5, k6, k7, k8, k9, N, la, lb, lc, ld, le, lf, lg, lh, li int32
	var lj, lk, ll, lm, aW, bO, g0, bP, g1, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ln, lo, lp, lq, lr, ls, lt, g, lu, g2, g3, dX, c, lv, g4 int32
	var lw, lx, ly, lz, lA, lB, lC, bY, lD, lE, lF, lG, lH, lI, lJ, dY int32
	var lK, g5, lL, lM, dZ, lN, g6, lO, bZ, lP, lQ, g7, d0, lR, lS, g8 int32
	var lT, g9, lU, ha, hb, lV, lW, lX, lY, lZ, hc, l2, l3, l4, l5, l6 int32
	var b0, l7, hd, l8, b1, l9, he, hf, k, O, W, hg, X, ad, Y, d1 int32
	var ae, Z, e, ao, hh, ma, b2, mb, d2, mc, md, me, mf, mg, d3, mh int32
	var mi, mj, d4, aX, hi, mk, ml, mm, mn, mo, mp, mq, hj, mr, ms, d5 int32
	var d6, mt, hk, mu, mv, hl, mw, mx, my, mz, mA, mB, mC, d7, mD, mE int32
	var mF, hm, hn, mG, ho, mH, hp, ap, af, mI, hq, mJ, mK, b3, A, mL int32
	var b4, mM, mN, mO, mP, mQ, aY, mR, mS, mT, mU, mV, d8, b5, hr, d9 int32
	var hs, mW, mX, mY, mZ, m0, m1, m2, ea, m3, ht, eb, ec, ed, m4, hu int32
	var m5, m6, aL, m7, hv, m8, m9, hw, ee, na, hx, nb, nc, hy, hz, hA int32
	var nd, ne, nf, ng, nh, ni, aZ, nj, nk, nl, hB, nm, d, nn, hC, no int32
	var b6, f, np, nq, hD, nr, hE, hF, hG, h, i, E, hH, j, C, B int32
	var ns, D, nt, nu, hI, ef, nv, nw, nx, ny, nz, eg, nA, nB, nC, b7 int32
	var b8, a0, nD, nE, nF, nG, nH, nI, nJ, ag, nK, hJ, eh, nL, nM, b9 int32
	var nN, nO, hK, nP, F, nQ, nR, a1, nS, hL, nT, nU, nV, hM, aM, nW int32
	var nX, ei, nY, hN, hO, ca, nZ, n0, n1, cb, n2, a2, ej, n3, n4, n5 int32
	var a3, n6, n7, ek, n8, n9, oa, el, ob, hP, hQ, hR, oc, od, oe, hS int32
	var cc, of, aq, ar, as, at, og, oh, oi, oj, ok, ol, em, om, on, oo int32
	var hT, op, cd, oq, or, os, en, ot, hU, ou, ov, ah, eo, hV, ce, hW int32
	var hX, ep, hY, eq, cf, ow, ox, oy, er, oz, hZ, h0, oA, oB, h1, S int32
	var cg, oC, h2, h3, oD, au, oE, oF, h4, oG, oH, oI, oJ, oK, h5, oL int32
	var oM, ch, h6, oN, oO, oP, oQ, oR, oS, oT, h7, oU, oV, es, oW, h8 int32
	var oX, oY, h9, oZ, o0, o1, o2, o3, o4, o5, ia, o6, o7, o8, ib, o9 int32
	var et, pa, ci, pb, eu, pc, pd, pe, pf, pg, ev, ph, pi, pj, aN, ic int32
	var id, pk, pl, pm, pn, po, pp, pq, ie, pr, ps, ig, pt, ih, ew, ex int32
	var pu, ii, ij, pv, pw, ik, px, py, pz, pA, pB, pC, pD, ey, pE, pF int32
	var pG, il, pH, im, ai, aa, pI, ez, pJ, pK, pL, pM, pN, eA, pO, pP int32
	var pQ, cj, ck, a4, pR, pS, pT, pU, pV, pW, pX, aj, pY, in, eB, pZ int32
	var p0, cl, p1, p2, io, p3, G, p4, p5, a5, p6, ip, p7, p8, p9, iq int32
	var aO, qa, qb, eC, qc, ir, is, cm, qd, qe, qf, cn, qg, a6, eD, qh int32
	var qi, qj, a7, qk, ql, eE, qm, qn, qo, eF, qp, it, iu, iv, qq, qr int32
	var qs, iw, co, qt, av, aw, ax, ay, qu, qv, qw, qx, qy, qz, eG, qA int32
	var qB, qC, ix, qD, cp, qE, qF, qG, eH, qH, iy, eI, qI, qJ, qK, cq int32
	var qL, qM, qN, P, qO, cr, qP, iz, iA, qQ, az, qR, qS, iB, qT, qU int32
	var qV, qW, qX, iC, qY, qZ, cs, iD, q0, q1, q2, q3, q4, q5, q6, iE int32
	var q7, q8, eJ, q9, iF, ra, rb, iG, rc, rd, re, rf, rg, rh, ri, iH int32
	var rj, rk, rl, iI, rm, eK, rn, ct, ro, eL, rp, rq, rr, rs, rt, eM int32
	var ru, rv, rw, aP, iJ, iK, rx, ry, rz, rA, rB, rC, rD, iL, rE, rF int32
	var iM, rG, iN, eN, eO, rH, iO, iP, rI, rJ, iQ, rK, rL, rM, rN, rO int32
	var rP, rQ, eP, rR, rS, rT, iR, rU, iS, ak, ab, rV, eQ, rW, rX, rY int32
	var rZ, r0, eR, r1, r2, r3, cu, cv, a8, r4, r5, r6, r7, r8, r9, sa int32
	var al, sb, iT, eS, sc, sd, cw, se, sf, iU, sg, H, sh, si, a9, sj int32
	var iV, sk, sl, sm, iW, aQ, sn, so, eT, sp, iX, iY, cx, sq, sr, ss int32
	var cy, st, ba, eU, su, sv, sw, bb, sx, sy, eV, sz, sA, sB, eW, sC int32
	var iZ, i0, i1, sD, sE, sF, i2, cz, sG, aA, aB, aC, aD, sH, sI, sJ int32
	var sK, sL, sM, eX, sN, sO, sP, i3, sQ, cA, sR, sS, sT, eY, sU, i4 int32
	var cB, sV, sW, sX, cC, sY, i5, sZ, s0, s1, s2, s3, cD, s4, s5, s6 int32
	var s7, eZ, e0, bc, i6, s8, s9, ta, tb, tc, td, te, i7, tf, tg, e1 int32
	var e2, th, i8, ti, tj, i9, tk, tl, tm, tn, to, tp, tq, cE, tr, ts int32
	var tt, ja, tu, e3, tv, jb, cF, tw, tx, ty, cG, tz, jc, tA, tB, tC int32
	var tD, tE, cH, tF, tG, tH, tI, e4, e5, bd, jd, tJ, tK, tL, tM, tN int32
	var tO, tP, je, tQ, tR, e6, e7, tS, jf, tT, tU, jg, tV, tW, tX, tY int32
	var tZ, t0, t1, cI, t2, t3, t4, jh, t5, e8, t6, ji, e9, t7, t8, t9 int32
	var T, ua, ub, uc, jj, ud, am, ue, fa, uf, cJ, cK, ug, fb, be, uh int32
	var fc, jk, ui, uj, fd, jl, uk, ul, fe, jm, um, un, jn, cL, uo, ff int32
	var jo, cM, up, fg, uq, ur, us, ut, uu, fh, uv, uw, ux, fi, ac, jp int32
	var uy, uz, uA, uB, uC, uD, uE, fj, uF, uG, fk, jq, cN, uH, uI, uJ int32
	var jr, uK, uL, fl, uM, cO, uN, uO, js, uP, jt, uQ, ju, jv, uR, uS int32
	var uT, uU, uV, uW, fm, uX, uY, uZ, jw, u0, fn, u1, jx, jy, fo, fp int32
	var u2, fq, cP, cQ, u3, u4, u5, fr, u6, jz, cR, cS, u7, u8, u9, cT int32
	var va, jA, vb, vc, vd, ve, vf, cU, vg, vh, vi, vj, fs, ft, bf, jB int32
	var vk, vl, vm, vn, vo, vp, vq, jC, vr, vs, fu, fv, vt, jD, vu, vv int32
	var jE, vw, vx, vy, vz, vA, vB, vC, cV, vD, vE, vF, jF, vG, fw, vH int32
	var fx, cW, cX, vI, vJ, vK, fy, vL, cY, fz, fA, vM, vN, cZ, c0, vO int32
	var vP, vQ, c1, c2, jG, c3, c4, vR, vS, vT, vU, c5, vV, jH, vW, vX int32
	var vY, vZ, v0, c6, v1, v2, v3, v4, fB, fC, bg, jI, v5, v6, v7, v8 int32
	var v9, wa, wb, jJ, wc, wd, fD, fE, we, jK, wf, wg, jL, wh, wi, wj int32
	var wk, wl, wm, wn, c7, wo, wp, wq, jM, wr, fF, ws, fG, fH, c8, fI int32
	var fJ, wt, wu, jN, c9, da, db, dc, fK, wv, dd, ww, jO, wx, wy, wz int32
	var wA, wB, de, wC, wD, wE, wF, fL, fM, bh, jP, wG, wH, wI, wJ, wK int32
	var wL, wM, jQ, wN, wO, fN, fO, wP, jR, wQ, wR, jS, wS, wT, wU, wV int32
	var wW, wX, wY, df, wZ, w0, w1, jT, w2, fP, w3, bi, bj, bk, bl, bm int32
	var w4, fQ, w5, w6, w7, w8, w9, fR, xa, xb, xc, dg, dh, bn, xd, xe int32
	var xf, xg, xh, xi, xj, an, xk, jU, fS, xl, xm, di, xn, xo, jV, xp int32
	var I, xq, xr, bo, xs, jW, xt, xu, xv, jX, aR, xw, xx, fT, xy, jY int32
	var jZ, dj, xz, xA, xB, dk, xC, bp, fU, xD, xE, xF, bq, xG, xH, fV int32
	var xI, xJ, xK, fW, xL, j0, j1, j2, xM, xN, xO, j3, dl, xP, aE, aF int32
	var aG, aH, xQ, xR, xS, xT, xU, xV, fX, xW, xX, xY, j4, xZ, dm, x0 int32
	var x1, x2, j5, J, K, U, V, L, x3, j6, dn, br, x4, j7, x5, x6 int32
	var x7, j8, fY, x8, aI, aS, fZ, aT, aU, do, aV, x9, dp, ya, dq, yb int32
	var yc, yd, ye, yf, f0, yg, yh, yi, bs, j9, ka, yj, yk, yl, ym, yn int32
	var yo, yp, bt, yq, yr, kb, kc, aJ, kd, bu, ys, yt, yu, ke, yv, yw int32
	var f1, yx, dr, yy, bv, yz, yA, kf, yB, ds, yC, kg, yD, dt, yE, yF int32
	var yG, f2, yH, f3, yI, yJ, yK, du, dv, dw, yL, yM, yN, yO, yP, yQ int32
	var f4, yR, yS, yT, kh, yU, bw, yV, yW, dx, yX, ki, yY, yZ, y0, y1 int32
	var y2, f5, y3, y4, y5, f6, bx, kj, y6, y7, y8, y9, za, zb, zc, kk int32
	var zd, ze, f7, f8, zf, kl, zg, zh, km, zi, zj, zk, zl, zm, zn, zo int32
	var f9, zp, zq, zr, kn, zs, ko, zt, zu, kp, kq, ga, gb, gc, gd, ge int32
	var dy, gf, gg, gh, zv, zw, dz, zx, zy, zz, by, dA, kr, dB, dC, dD int32
	var ks, dE, dF, dG, zA, kt, zB, gi, dH, dI, zC, ku, zD, zE, zF, zG int32
	var zH, gj, zI, zJ, zK, gk, bz, kv, zL, zM, zN, zO, zP, zQ, zR, kw int32
	var zS, zT, gl, gm, zU, kx, zV, zW, ky, zX, zY, zZ, z0, z1, z2, z3 int32
	var gn, z4, z5, z6, kz, z7, gp, z8, bA, dJ, kA, dK, dL, dM, dN, dO int32
	var dP, dQ, z9, Aa, dR, Ab, kB, Ac, Ad, Ae, Af, Ag, gq, Ah, Ai, Aj int32
	var gr, bB, kC, Ak, Al, Am, An, Ao, Ap, Aq, kD, Ar, As, gs, gt, At int32
	var kE, Au, Av, kF, Aw, Ax, Ay, Az, AA, AB, AC, gu, AD, AE, AF, kG int32
	var AG, gv, AH, aK, gw, kH, gx, kI, kJ, kK, gy, gz, gA, AI, kL, kM int32
	var AJ, kN, dS, gB, gC, gD, AK, kO, AL, AM, AN, AO, AP, gE, AQ, AR int32
	var AS, gF, bC, kP, AT, AU, AV, AW, AX, AY, AZ, kQ, A0, A1, gG, gH int32
	var A2, kR, A3, A4, kS, A5, A6, A7, A8, A9, Ba, Bb, gI, Bc, Bd, Be int32
	var kT, Bf, kU, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Bg, gJ int32
	var kV, gK, gL, gM, gN, dT, gO, gP, gQ, gR, gS, gT, gU, gV, Bh, Bi int32
	var Bj, Bk, Bl, Bm, Bn, Bo, dU, Bp, Bq, Br, Bs, Bt, Bu, Bv, gW, Bw int32
	var kW, Bx, By, gX, Bz, kX, BA, dV, BB, BC, kY, gY, BD, BE, kZ, BF int32
	var k0, BG, k1, k2, BH, BI, BJ, BK, BL, k3, BM, BN, BO, BP, BQ, dW int32
	var BR, k4, BS, BT, gZ, BU, BV, BW, BX, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, BY, BZ, B0, B1, B2, B3, Q, B4, B5 int32
	var B6 int32
	_ = BV
	R = 0
	k5 = m.G1
	if k5 == 2 {
		goto Z
	}
	aW = l0
	bO = l1
	g0 = R
	bP = R
	g1 = R
	bQ = R
	bR = R
	bS = R
	bT = R
	bU = R
	bV = R
	bW = R
	bX = R
aa:
	ln = m.G1
	if ln == 2 {
		goto ab
	}
	g = R
ac:
	lu = m.G1
	if lu == 0 {
		goto ad
	}
	dX = g0
	c = g1
ae:
	lv = m.G1
	g4 = 0
	if base.B2i32(lv == g4)|base.B2i32(g == g4) != 0 {
		goto af
	}
	hd = dX
ag:
	l8 = m.G1
	if l8 != 0 {
		goto ah
	}
	b1 = base.B2i32(aW == 0)
ai:
	l9 = m.G1
	if l9 == 0 {
		goto aj
	}
	he = b1
	hf = bV
	k = bX
ak:
	O = aW
	W = bO
	hg = he
	X = bP
	ad = bQ
	Y = bR
	d1 = bS
	ae = bT
	Z = bU
	e = hf
	ao = bW
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == W {
		goto am
	}
	hh = 16995325
an:
	ma = m.G1
	if ma != 0 {
		goto ao
	}
	b2 = hh
ap:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(g == 1) != 0 {
		goto aq
	}
	ho = b2
ar:
	mH = m.G1
	if mH == 0 {
		goto as
	}
	ap = ho
	af = d1
at:
	mI = m.G1
	if mI == 0 {
		goto au
	}
	b3 = ap
	A = ao
av:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(g == 2) != 0 {
		goto aw
	}
	d = ad
ax:
	nn = m.G1
	if nn == 0 {
		goto ay
	}
	b6 = b3
	f = ae
az:
	np = m.G1
	if np == 0 {
		goto aA
	}
	hE = b6
	hF = Y
	hG = af
aB:
	h = O
	i = W
	E = hE
	hH = X
	j = hF
	C = hG
	B = Z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = m.G1
	if ns != 0 {
		goto aD
	}
	D = E & 255
aE:
	nt = m.G1
	if nt == 0 {
		goto aF
	}
aG:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 3) != 0 {
		goto aH
	}
	cd = E
aI:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(g == 4) != 0 {
		goto aJ
	}
	en = cd
aK:
	ot = m.G1
	if ot == 0 {
		J = h
		K = i
		U = en
		V = D
		L = B
		goto b
	}
	hU = en
aL:
	ou = m.G1
	if ou == 0 {
		goto aM
	}
	eq = hU
	cf = D
aN:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(g == 5) != 0 {
		goto aO
	}
	er = eq
aP:
	oz = m.G1
	if oz == 0 {
		J = h
		K = i
		U = er
		V = cf
		L = B
		goto b
	}
	hZ = er
	h0 = cf
aQ:
	oA = m.G1
	if oA == 0 {
		goto aR
	}
	S = hZ
	cg = h0
aS:
	oC = m.G1
	if oC == 0 {
		goto aT
	}
	au = cg
aU:
	oE = m.G1
	if oE == 0 {
		goto aV
	}
aW:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(g == 6) != 0 {
		goto aX
	}
	et = S
aY:
	pa = m.G1
	if pa == 0 {
		ai = et
		aa = au
		goto g
	}
	ci = et
aZ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(g == 7) != 0 {
		goto a0
	}
	im = ci
a1:
	ai = im
	aa = au
g:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cp = ai
a3:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(g == 9) != 0 {
		goto a4
	}
	eH = cp
a5:
	qH = m.G1
	if qH == 0 {
		J = h
		K = i
		U = eH
		V = aa
		L = B
		goto b
	}
	iy = eH
	eI = aa
a6:
	qI = m.G1
	if qI == 0 {
		goto a7
	}
	cq = iy
a8:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(g == 10) != 0 {
		goto a9
	}
	P = cq
ba:
	qO = m.G1
	if qO != 0 {
		goto bb
	}
	cr = base.B2i32(P == 0)
bc:
	qP = m.G1
	if qP == 0 {
		goto bd
	}
	az = cr
be:
	qR = m.G1
	if qR == 0 {
		goto bf
	}
bg:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(g == 11) != 0 {
		goto bh
	}
	eK = P
bi:
	rn = m.G1
	if rn == 0 {
		ak = eK
		ab = az
		goto h
	}
	ct = eK
bj:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(g == 12) != 0 {
		goto bk
	}
	iS = ct
bl:
	ak = iS
	ab = az
h:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(g == 13) != 0 {
		goto bm
	}
	cA = ak
bn:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
	eY = cA
bp:
	sU = m.G1
	if sU == 0 {
		J = h
		K = i
		U = eY
		V = ab
		L = B
		goto b
	}
	i4 = eY
	cB = ab
bq:
	sV = m.G1
	if sV == 0 {
		goto br
	}
	cC = i4
bs:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(g == 15) != 0 {
		goto bt
	}
	e3 = cC
bu:
	tv = m.G1
	if tv == 0 {
		J = h
		K = i
		U = e3
		V = cB
		L = B
		goto b
	}
	jb = e3
	cF = cB
bv:
	tw = m.G1
	if tw == 0 {
		goto bw
	}
	cG = jb
bx:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(g == 16) != 0 {
		goto by
	}
	e8 = cG
bz:
	t6 = m.G1
	if t6 == 0 {
		J = h
		K = i
		U = e8
		V = cF
		L = B
		goto b
	}
	ji = e8
	e9 = cF
bA:
	t7 = m.G1
	if t7 == 0 {
		goto bB
	}
	T = ji
bC:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(g == 17) != 0 {
		goto bD
	}
	jj = e9
bE:
	ud = m.G1
	if ud != 0 {
		goto bF
	}
	am = T & 1
bG:
	ue = m.G1
	if ue == 0 {
		goto bH
	}
	cM = B
bI:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(g == 18) != 0 {
		goto bJ
	}
	fn = cM
bK:
	u1 = m.G1
	if u1 == 0 {
		goto bL
	}
	jy = am
bM:
	fo = jy
	fp = fn
bN:
	u2 = m.G1
	if u2 == 0 {
		c9 = h
		da = i
		db = fo
		dc = fp
		fK = int32(uint32(T)>>1) & 7
		goto bO
	}
	fq = T
	cP = fo
	cQ = fp
bP:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(g == 19) != 0 {
		goto bQ
	}
	fr = fq
bR:
	u6 = m.G1
	if u6 == 0 {
		J = h
		K = i
		U = fr
		V = cP
		L = cQ
		goto b
	}
	jz = fr
	cR = cP
	cS = cQ
bS:
	u7 = m.G1
	if u7 == 0 {
		goto bT
	}
	cT = jz
bU:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(g == 20) != 0 {
		goto bV
	}
	fw = cT
bW:
	vH = m.G1
	if vH == 0 {
		J = h
		K = i
		U = fw
		V = cR
		L = cS
		goto b
	}
	fx = fw
	cW = cR
	cX = cS
bX:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(g == 21) != 0 {
		goto bY
	}
	fy = fx
bZ:
	vL = m.G1
	if vL == 0 {
		J = h
		K = i
		U = fy
		V = cW
		L = cX
		goto b
	}
	cY = fy
	fz = cW
	fA = cX
b0:
	vM = m.G1
	if vM == 0 {
		goto b1
	}
	cZ = h
	c0 = i
b2:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(g == 22) != 0 {
		goto b3
	}
b4:
	vQ = m.G1
	if vQ == 0 {
		goto b5
	}
	c1 = cZ
	c2 = c0
	jG = cY
	c3 = fz
	c4 = fA
b6:
	vR = m.G1
	if vR == 0 {
		goto b7
	}
	c5 = jG
b8:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(g == 23) != 0 {
		goto b9
	}
	fF = c5
ca:
	ws = m.G1
	if ws == 0 {
		J = c1
		K = c2
		U = fF
		V = c3
		L = c4
		goto b
	}
	fG = c1
	fH = c2
	c8 = fF
	fI = c3
	fJ = c4
r:
	wt = m.G1
	if wt != 0 {
		goto cb
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	jN = wu
cc:
	c9 = fG
	da = fH
	db = fI
	dc = fJ
	fK = jN
bO:
	wv = m.G1
	if wv == 0 {
		goto cd
	}
	dd = fK
ce:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(g == 24) != 0 {
		goto cf
	}
	fP = dd
cg:
	w3 = m.G1
	if w3 == 0 {
		J = c9
		K = da
		U = fP
		V = db
		L = dc
		goto b
	}
	bi = c9
	bj = da
	bk = fP
	bl = db
	bm = dc
s:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(g == 25) != 0 {
		goto ch
	}
	dm = bk
ci:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(g == 26) != 0 {
		goto cj
	}
	j5 = dm
ck:
	J = bi
	K = bj
	U = j5
	V = bl
	L = bm
b:
	x3 = m.G1
	if x3 == 0 {
		goto cl
	}
	dn = U
	br = V
cm:
	x4 = m.G1
	if br != 0 {
		goto cn
	}
	j7 = 1
co:
	if j7 != 0 {
		goto cp
	}
	fY = br
cq:
	x8 = m.G1
	if x8 == 0 {
		goto cr
	}
	aI = J
	aS = K
	fZ = dn
	aT = fY
	aU = j
	do = C
	aV = L
t:
	x9 = m.G1
	if x9 == 0 {
		goto cs
	}
	dp = fZ
ct:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(g == 28) != 0 {
		goto cu
	}
	bw = do
cv:
	yV = m.G1
	if yV == 0 {
		goto cw
	}
	dx = dp
cx:
	yX = m.G1
	if base.B2i32(yX == 0)|base.B2i32(g == 29) != 0 {
		goto cy
	}
	ko = dx
cz:
	zt = m.G1
	if zt == 0 {
		goto cA
	}
	kq = aI
	ga = aS
	gb = ko
	gc = aT
	gd = d
	ge = aU
	dy = bw
	gf = f
	gg = aV
	gh = A
cB:
	zv = m.G1
	if zv == 0 {
		goto cC
	}
	dz = kq
cD:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(g == 30) != 0 {
		goto cE
	}
cF:
	zz = m.G1
	if zz == 0 {
		goto cG
	}
	by = dz
	dA = ga
	kr = gb
	dB = gc
	dC = gd
	dD = ge
	ks = dy
	dE = gf
	dF = gg
	dG = gh
cH:
	zA = m.G1
	if zA == 0 {
		goto cI
	}
	dH = kr
	dI = ks
cJ:
	zC = m.G1
	if base.B2i32(zC == 0)|base.B2i32(g == 31) != 0 {
		goto cK
	}
	gp = dH
cL:
	z8 = m.G1
	if z8 == 0 {
		bD = by
		bE = dA
		bF = gp
		bG = dB
		bH = dC
		bI = dD
		bJ = dI
		bK = dE
		bL = dF
		bM = e
		bN = dG
		goto l
	}
	bA = by
	dJ = dA
	kA = gp
	dK = dB
	dL = dC
	dM = dD
	dN = dI
	dO = dE
	dP = dF
	dQ = dG
cM:
	z9 = m.G1
	if z9 == 0 {
		goto cN
	}
	dR = kA
cO:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(g == 32) != 0 {
		goto cP
	}
	gv = dR
cQ:
	AH = m.G1
	if AH == 0 {
		bD = bA
		bE = dJ
		bF = gv
		bG = dK
		bH = dL
		bI = dM
		bJ = dN
		bK = dO
		bL = dP
		bM = e
		bN = dQ
		goto l
	}
	aK = bA
	gw = dJ
	kH = gv
	gx = dK
	kI = dL
	kJ = dM
	kK = dN
	gy = dO
	gz = dP
	gA = dQ
cR:
	AI = m.G1
	if AI == 0 {
		goto cS
	}
	dS = kH
	gB = kI
	gC = kJ
	gD = kK
cT:
	AK = m.G1
	if base.B2i32(AK == 0)|base.B2i32(g == 33) != 0 {
		goto cU
	}
	kU = dS
cV:
	bD = aK
	bE = gw
	bF = kU
	bG = gx
	bH = gB
	bI = gC
	bJ = gD
	bK = gy
	bL = gz
	bM = e
	bN = gA
l:
	Bg = m.G1
	if Bg == 0 {
		goto cW
	}
	kV = bD
cX:
	gK = kV
	gL = bE
	gM = bF
	gN = bG
	dT = c
	gO = bH
	gP = bI
	gQ = bJ
	gR = bK
	gS = bL
	gT = bM
	gU = bN
	gV = k
cY:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(g == 34) != 0 {
		goto cZ
	}
	k4 = gK
c0:
	BS = m.G1
	if BS == 0 {
		goto c1
	}
	gZ = k4
c2:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(g == 35) != 0 {
		goto c3
	}
c4:
	BX = m.G1
	if BX == 0 {
		goto c5
	}
c6:
	m.StepsLeft = b
	return
Z:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 52
	k9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(N)))
	lb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(N)+16))
	le = *(*int32)(unsafe.Add(a, uint32(N)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(N)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(N)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(N)+32))
	li = *(*int32)(unsafe.Add(a, uint32(N)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(N)+40))
	lk = *(*int32)(unsafe.Add(a, uint32(N)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+48))
	lm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aW = la
	bO = lm
	g0 = lb
	bP = lc
	g1 = ld
	bQ = le
	bR = lf
	bS = lg
	bT = lh
	bU = li
	bV = lj
	bW = lk
	bX = ll
	goto aa
a:
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = z
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 + 4
	B3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = y
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 52
	m.StepsLeft = b
	return
ab:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	g = lt
	goto ac
ad:
	g2 = m.G0
	g3 = g2 - 208
	m.G0 = g3
	dX = g2
	c = g3
	goto ae
af:
	lw = m.G1
	if lw == 2 {
		goto c7
	}
	bY = 16959726
c8:
	lD = m.G1
	if lD == 2 {
		goto c9
	}
	dY = 0
da:
	lK = m.G1
	g5 = 0
	if base.B2i32(lK == g5)|base.B2i32(dY == g5) != 0 {
		goto db
	}
	dZ = bY
dc:
	lN = m.G1
	if lN == 0 {
		goto dd
	}
	d0 = dZ
de:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(dY == 1) != 0 {
		goto df
	}
	g9 = d0
dg:
	lU = m.G1
	if lU == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l7 = m.G1
	if l7 == 1 {
		l = aW
		n = bO
		o = dX
		p = bP
		q = c
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = bV
		x = bW
		y = bX
		z = 0
		goto a
	}
	hd = b0
	goto ag
c7:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	bY = lC
	goto c8
u:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = hb
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + hc
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ha
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + hc
	b0 = 0
	goto i
c9:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	dY = lJ
	goto da
db:
	m.StepsLeft = b - 1
	lL = Fn12572(m, bY, 20086016)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		ha = bY
		hb = 0
		goto u
	}
	dZ = lL
	goto dc
dd:
	if dZ < 0 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[40]))
	lO = base.B2i32(g6 == 10)
	if g6 == 10 {
		g7 = lO
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	lP = *(*int32)(unsafe.Add(a, _consts[42]))
	if bZ == lP {
		g7 = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = bZ + 1
	lQ = 10
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(lQ)
	b0 = 0
	goto i
di:
	b0 = -1
	goto i
v:
	d0 = g7
	goto de
df:
	m.StepsLeft = b - 1
	lS = Fn12570(m, 20086016, 10)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	lT = m.G1
	if lT == g8 {
		ha = d0
		hb = g8
		goto u
	}
	g9 = lS
	goto dg
dh:
	b0 = g9 >> 31
	goto i
ah:
	b1 = hd
	goto ai
aj:
	if b1 != 0 {
		gK = aW
		gL = bO
		gM = b1
		gN = bP
		dT = c
		gO = bQ
		gP = bR
		gQ = bS
		gR = bT
		gS = bU
		gT = bV
		gU = bW
		gV = bX
		goto cY
	}
	he = c + 144
	hf = 0
	k = c + 160
	goto ak
am:
	hh = 16959901
	goto an
ao:
	b2 = hg
	goto ap
aq:
	d2 = 0
	mc = m.G1
	if mc == 2 {
		goto dj
	}
	d4 = b2
	aX = d2
	hi = d2
dk:
	mk = m.G1
	if mk == 2 {
		goto dl
	}
	hj = d2
dm:
	mr = m.G1
	if mr == 0 {
		goto dn
	}
	d6 = hi
do:
	mt = m.G1
	hk = 0
	if base.B2i32(mt == hk)|base.B2i32(hj == hk) != 0 {
		goto dp
	}
	hl = aX
dq:
	mw = m.G1
	if mw == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hn = 1
	mG = m.G1
	if mG == hn {
		l = O
		n = W
		o = b2
		p = X
		q = c
		r = ad
		s = Y
		t = d1
		u = ae
		v = Z
		w = e
		x = ao
		y = k
		z = hn
		goto a
	}
	ho = hm
	goto ar
dj:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(d3)))
	mi = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	d4 = mh
	aX = mi
	hi = mj
	goto dk
ds:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d4
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d6
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 12
	hm = 0
	goto w
dl:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hj = mq
	goto dm
dn:
	ms = m.G0
	d5 = ms - 16
	m.G0 = d5
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = aX
	d6 = d5
	goto do
dp:
	m.StepsLeft = b - 1
	mu = Fn12335(m, 20086016, d4, aX)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		goto ds
	}
	hl = mu
	goto dq
dr:
	m.G0 = d6 + 16
	hm = hl
	goto w
as:
	hp = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = hp - 1
	af = hp
	goto at
au:
	switch ap {
	case 0:
		aK = O
		gw = W
		kH = ap
		gx = X
		kI = ad
		kJ = Y
		kK = af
		gy = ae
		gz = Z
		gA = ao
		goto cR
	case 1:
	case 2:
		by = O
		dA = W
		kr = ap
		dB = X
		dC = ad
		dD = Y
		ks = af
		dE = ae
		dF = Z
		dG = ao
		goto cH
	case 3:
		bA = O
		dJ = W
		kA = ap
		dK = X
		dL = ad
		dM = Y
		dN = af
		dO = ae
		dP = Z
		dQ = ao
		goto cM
	default:
		kq = O
		ga = W
		gb = ap
		gc = X
		gd = ad
		ge = Y
		dy = af
		gf = ae
		gg = Z
		gh = ao
		goto cB
	}
	hq = O + 12
	mJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[43]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = mK + 19362144
	b3 = c + 128
	A = hq
	goto av
aw:
	b4 = 0
	mM = m.G1
	if mM == 2 {
		goto dt
	}
	d8 = 16988575
	b5 = b3
	hr = b4
	d9 = b4
	hs = b4
du:
	mW = m.G1
	if mW == 2 {
		goto dv
	}
	ea = b4
dw:
	m3 = m.G1
	if m3 == 0 {
		goto dx
	}
	ec = hr
	ed = hs
dy:
	m4 = m.G1
	hu = 0
	if base.B2i32(m4 == hu)|base.B2i32(ea == hu) != 0 {
		goto dz
	}
	aL = ec
dA:
	m7 = m.G1
	if m7 == 0 {
		goto dB
	}
	ee = d9
dC:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(ea == 1) != 0 {
		goto dD
	}
dE:
	nc = m.G1
	if nc == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nm = m.G1
	if nm == 1 {
		l = O
		n = W
		o = b3
		p = X
		q = c
		r = ad
		s = Y
		t = af
		u = ae
		v = Z
		w = e
		x = A
		y = k
		z = 2
		goto a
	}
	d = hB
	goto ax
dt:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 20
	mQ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(aY)))
	mS = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d8 = mR
	b5 = mV
	hr = mS
	d9 = mT
	hs = mU
	goto du
y:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = hA
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d8
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = hz
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = ed
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 20
	hB = 0
	goto x
dv:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	ea = m2
	goto dw
dx:
	ht = m.G0
	eb = ht - 16
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = b5
	ec = ht
	ed = eb
	goto dy
dz:
	m.StepsLeft = b - 1
	m5 = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		hy = ec
		hz = d9
		hA = 0
		goto y
	}
	aL = m5
	goto dA
dB:
	hv = aL + 16
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if m8&32 != 0 {
		goto dG
	}
	hw = hv
dH:
	ee = hw
	goto dC
dG:
	m9 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = m9
	goto dH
dD:
	m.StepsLeft = b - 1
	Fn9301(m, aL, ee, d8, b5)
	a = m.M
	b = m.StepsLeft
	hx = 1
	nb = m.G1
	if nb == hx {
		hy = aL
		hz = ee
		hA = hx
		goto y
	}
	goto dE
dF:
	m.G0 = ed + 16
	hB = aL
	goto x
ay:
	hC = O + 24
	no = *(*int32)(unsafe.Add(a, uint32(hC)))
	b6 = base.B2i32(no == 0)
	f = hC
	goto az
aA:
	if b6 != 0 {
		aI = O
		aS = W
		fZ = b6
		aT = X
		aU = Y
		do = af
		aV = Z
		goto t
	}
	nq = *(*int32)(unsafe.Add(a, uint32(A)))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(nq<<1)+uint32(_consts[44]))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[45]))))
	hE = nr
	hF = 0
	hG = hD + 19366241
	goto aB
aD:
	D = hH
	goto aE
aF:
	switch D {
	case 0:
		aI = h
		aS = i
		fZ = E
		aT = D
		aU = j
		do = C
		aV = B
		goto t
	default:
		cY = E
		fz = D
		fA = B
		goto b0
	case 65:
		i4 = E
		cB = D
		goto bq
	case 67:
		ji = E
		e9 = D
		goto bA
	case 70:
		jz = E
		cR = D
		cS = B
		goto bS
	case 72:
		fq = E
		cP = D
		cQ = B
		goto bP
	case 73:
		hZ = E
		h0 = D
		goto aQ
	case 74:
		jb = E
		cF = D
		goto bv
	case 75:
		iy = E
		eI = D
		goto a6
	case 76, 78, 86:
		hU = E
		goto aL
	case 79:
		c1 = h
		c2 = i
		jG = E
		c3 = D
		c4 = B
		goto b6
	case 82:
		fx = E
		cW = D
		cX = B
		goto bX
	case 83:
	}
	goto aG
aH:
	hI = 2
	ef = 0
	nv = m.G1
	if nv == hI {
		goto dI
	}
	b7 = hI
	b8 = ef
	a0 = ef
dJ:
	nD = m.G1
	if nD == 2 {
		goto dK
	}
	ag = ef
dL:
	nK = m.G1
	hJ = 0
	if base.B2i32(nK == hJ)|base.B2i32(ag == hJ) != 0 {
		goto dM
	}
	b9 = b7
dN:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(ag == 1) != 0 {
		goto dO
	}
	F = b9
dP:
	nQ = m.G1
	if nQ == 0 {
		goto dQ
	}
	a1 = b8
dR:
	nS = m.G1
	if a1 != 0 {
		goto dS
	}
	hL = 1
dT:
	if hL != 0 {
		goto dU
	}
	aM = a1
dV:
	nW = m.G1
	if nW == 0 {
		goto dW
	}
	ei = a0
dX:
	nY = m.G1
	if nY|ei == 0 {
		goto dY
	}
	ca = ei
dZ:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(ag == 3) != 0 {
		goto d0
	}
	cb = aM
d1:
	n2 = m.G1
	if n2 == 0 {
		goto d2
	}
	a2 = cb
	ej = ca
d3:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(ag == 4) != 0 {
		goto d4
	}
	a3 = ej
d5:
	n6 = m.G1
	if n6 == 0 {
		goto d6
	}
	ek = a2
d7:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(ag == 5) != 0 {
		goto d8
	}
	el = ek
d9:
	ob = m.G1
	if el != 0 {
		goto ea
	}
	hP = 1
eb:
	if hP == 0 {
		cc = F
		goto m
	}
	hQ = el
	hR = a3
ec:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(ag == 6) != 0 {
		goto ed
	}
	hS = F
ee:
	cc = hS
m:
	of = m.G1
	if of == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	op = m.G1
	if op == 1 {
		l = h
		n = i
		o = E
		p = D
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 3
		goto a
	}
	cd = hT
	goto aI
dI:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 12
	nz = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(eg)))
	nB = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	b7 = nA
	b8 = nC
	a0 = nB
	goto dJ
c:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = at
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aq
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = as
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 12
	hT = 0
	goto z
dK:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	ag = nJ
	goto dL
dM:
	eh = 0
	m.StepsLeft = b - 1
	nL = Fn10891(m, b7, 2865, eh, eh)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		aq = b7
		ar = b8
		as = a0
		at = eh
		goto c
	}
	b9 = nL
	goto dN
dO:
	m.StepsLeft = b - 1
	nO = Fn9484(m, b9)
	a = m.M
	b = m.StepsLeft
	hK = 1
	nP = m.G1
	if nP == hK {
		aq = b9
		ar = b8
		as = a0
		at = hK
		goto c
	}
	F = nO
	goto dP
dQ:
	m.StepsLeft = b - 1
	nR = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	a1 = nR
	goto dR
dS:
	hL = nS
	goto dT
dU:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(ag == 2) != 0 {
		goto eg
	}
	hM = a1
eh:
	aM = hM
	goto dV
eg:
	m.StepsLeft = b - 1
	nU = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		aq = F
		ar = a1
		as = a0
		at = 2
		goto c
	}
	hM = nU
	goto eh
dW:
	nX = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	ei = base.B2i32(nX != 1)
	goto dX
dY:
	m.StepsLeft = b - 1
	hN = Fn4501(m, aM)
	a = m.M
	b = m.StepsLeft
	hO = base.B2i32(hN == 0)
	if hN == 0 {
		a2 = aM
		ej = hO
		goto d3
	}
	ca = hO
	goto dZ
d0:
	m.StepsLeft = b - 1
	n0 = Fn9433(m, F)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		aq = F
		ar = aM
		as = ca
		at = 3
		goto c
	}
	cb = n0
	goto d1
d2:
	if cb == 0 {
		hQ = cb
		hR = ca
		goto ec
	}
	cc = F
	goto m
d4:
	m.StepsLeft = b - 1
	n4 = Fn4506(m, F)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		aq = F
		ar = a2
		as = ej
		at = 4
		goto c
	}
	a3 = n4
	goto d5
d6:
	n7 = base.B2i32(a2 == a3)
	if a2 == a3 {
		cc = F
		goto m
	}
	ek = n7
	goto d7
d8:
	m.StepsLeft = b - 1
	n9 = Fn9433(m, F)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		aq = F
		ar = ek
		as = a3
		at = 5
		goto c
	}
	el = n9
	goto d9
ea:
	hP = ob
	goto eb
ed:
	m.StepsLeft = b - 1
	od = Fn9578(m, F)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		aq = F
		ar = hQ
		as = hR
		at = 6
		goto c
	}
	hS = od
	goto ee
ef:
	hT = cc
	goto z
aJ:
	m.StepsLeft = b - 1
	or = Fn9550(m, d, cd)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		l = h
		n = i
		o = cd
		p = D
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 4
		goto a
	}
	en = or
	goto aK
aM:
	ov = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(j+ov)))
	eo = 0
	if base.B2i32(ah != eo)&base.B2i32(ah&3 == eo) == eo {
		goto ei
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ep != 0 {
		bi = h
		bj = i
		bk = ah
		bl = ep
		bm = B
		goto s
	}
	hY = ep
ej:
	eq = ah
	cf = hY
	goto aN
ei:
	switch ah {
	case 0:
		ce = 20116836
		goto n
	default:
	case 2:
		goto ek
	case 6:
		goto el
	}
	if ah&1 != 0 {
		goto em
	}
	hV = 20118364
en:
	ce = hV
n:
	hW = *(*int32)(unsafe.Add(a, uint32(ce)))
	hX = base.B2i32(hW == 0)
	if hW == 0 {
		hY = hX
		goto ej
	}
	bi = h
	bj = i
	bk = ah
	bl = hX
	bm = B
	goto s
el:
	ce = 20116832
	goto n
ek:
	ce = 20116828
	goto n
em:
	hV = 20116764
	goto en
aO:
	m.StepsLeft = b - 1
	ox = Fn9457(m, d, 16942217, 8)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		l = h
		n = i
		o = eq
		p = cf
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 5
		goto a
	}
	er = ox
	goto aP
aR:
	oB = *(*int32)(unsafe.Add(a, uint32(f)))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+oB)))
	S = h1
	cg = base.B2i32(h1 == 0)
	goto aS
aT:
	if cg != 0 {
		ai = S
		aa = cg
		goto g
	}
	h2 = S & 3
	if h2 != 0 {
		ai = S
		aa = h2
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if h3 != 0 {
		ai = S
		aa = h3
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(S)))
	au = oD&31 - 5
	goto aU
aV:
	switch au {
	case 0:
	default:
		ai = S
		aa = au
		goto g
	case 2:
		ci = S
		goto aZ
	}
	goto aW
aX:
	h4 = 0
	oG = m.G1
	if oG == 2 {
		goto eo
	}
	ch = S
	h6 = h4
ep:
	oN = m.G1
	if oN == 2 {
		goto eq
	}
	h7 = h4
er:
	oU = m.G1
	if oU == 0 {
		goto es
	}
	es = h6
et:
	oW = m.G1
	h8 = 0
	if base.B2i32(oW == h8)|base.B2i32(h7 == h8) != 0 {
		goto eu
	}
	h9 = ch
ev:
	oZ = m.G1
	if oZ == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	o9 = m.G1
	if o9 == 1 {
		l = h
		n = i
		o = S
		p = au
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 6
		goto a
	}
	et = ib
	goto aY
eo:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(h5)))
	oM = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	ch = oL
	h6 = oM
	goto ep
ex:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = 0
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ch
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = es
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 8
	ib = 0
	goto A
eq:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	h7 = oT
	goto er
es:
	oV = *(*int32)(unsafe.Add(a, _consts[7]))
	es = oV
	goto et
eu:
	m.StepsLeft = b - 1
	oX = Fn9449(m, es, ch)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto ex
	}
	h9 = oX
	goto ev
ew:
	ib = h9
	goto A
a0:
	eu = 0
	pc = m.G1
	if pc == 2 {
		goto ey
	}
	aN = ci
	ic = eu
	id = eu
ez:
	pk = m.G1
	if pk == 2 {
		goto eA
	}
	ie = eu
eB:
	pr = m.G1
	if pr == 0 {
		goto eC
	}
	ew = ic
	ex = id
eD:
	pu = m.G1
	ii = 0
	if base.B2i32(pu == ii)|base.B2i32(ie == ii) != 0 {
		goto eE
	}
	ik = aN
eF:
	px = m.G1
	if px == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pH = m.G1
	if pH == 1 {
		l = h
		n = i
		o = ci
		p = au
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 7
		goto a
	}
	im = il
	goto a1
ey:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 12
	pg = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(ev)))
	pi = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	aN = ph
	ic = pj
	id = pi
	goto ez
eH:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = ij
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 4
	pD = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aN
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ew
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 12
	il = 0
	goto B
eA:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	ie = pq
	goto eB
eC:
	ps = *(*int32)(unsafe.Add(a, _consts[46]))
	ig = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ig&8192 != 0 {
		goto eI
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ih = pt
eJ:
	ew = ps
	ex = ih
	goto eD
eI:
	ih = int32(uint32(ig)>>15) & 127
	goto eJ
eE:
	ij = 0
	m.StepsLeft = b - 1
	pv = Fn3939(m, aN, ew, ij, ex)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto eH
	}
	ik = pv
	goto eF
eG:
	il = ik
	goto B
a2:
	ez = 0
	pJ = m.G1
	if pJ == 2 {
		goto eK
	}
	cj = ai
	ck = ez
	a4 = ez
eL:
	pR = m.G1
	if pR == 2 {
		goto eM
	}
	aj = ez
eN:
	pY = m.G1
	in = 0
	if base.B2i32(pY == in)|base.B2i32(aj == in) != 0 {
		goto eO
	}
	cl = cj
eP:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(aj == 1) != 0 {
		goto eQ
	}
	G = cl
eR:
	p4 = m.G1
	if p4 == 0 {
		goto eS
	}
	a5 = ck
eT:
	p6 = m.G1
	if a5 != 0 {
		goto eU
	}
	ip = 1
eV:
	if ip != 0 {
		goto eW
	}
	aO = a5
eX:
	qa = m.G1
	if qa == 0 {
		goto eY
	}
	eC = a4
eZ:
	qc = m.G1
	if qc|eC == 0 {
		goto e0
	}
	cm = eC
e1:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(aj == 3) != 0 {
		goto e2
	}
	cn = aO
e3:
	qg = m.G1
	if qg == 0 {
		goto e4
	}
	a6 = cn
	eD = cm
e5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(aj == 4) != 0 {
		goto e6
	}
	a7 = eD
e7:
	qk = m.G1
	if qk == 0 {
		goto e8
	}
	eE = a6
e9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(aj == 5) != 0 {
		goto fa
	}
	eF = eE
fb:
	qp = m.G1
	if eF != 0 {
		goto fc
	}
	it = 1
fd:
	if it == 0 {
		co = G
		goto o
	}
	iu = eF
	iv = a7
fe:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(aj == 6) != 0 {
		goto ff
	}
	iw = G
fg:
	co = iw
o:
	qt = m.G1
	if qt == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qD = m.G1
	if qD == 1 {
		l = h
		n = i
		o = ai
		p = aa
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 8
		goto a
	}
	cp = ix
	goto a3
eK:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 12
	pN = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(eA)))
	pP = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	cj = pO
	ck = pQ
	a4 = pP
	goto eL
d:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = ay
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = av
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = ax
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 12
	ix = 0
	goto C
eM:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	aj = pX
	goto eN
eO:
	eB = 0
	m.StepsLeft = b - 1
	pZ = Fn10891(m, cj, 2865, eB, eB)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		av = cj
		aw = ck
		ax = a4
		ay = eB
		goto d
	}
	cl = pZ
	goto eP
eQ:
	m.StepsLeft = b - 1
	p2 = Fn9484(m, cl)
	a = m.M
	b = m.StepsLeft
	io = 1
	p3 = m.G1
	if p3 == io {
		av = cl
		aw = ck
		ax = a4
		ay = io
		goto d
	}
	G = p2
	goto eR
eS:
	m.StepsLeft = b - 1
	p5 = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	a5 = p5
	goto eT
eU:
	ip = p6
	goto eV
eW:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(aj == 2) != 0 {
		goto fi
	}
	iq = a5
fj:
	aO = iq
	goto eX
fi:
	m.StepsLeft = b - 1
	p8 = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		av = G
		aw = a5
		ax = a4
		ay = 2
		goto d
	}
	iq = p8
	goto fj
eY:
	qb = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	eC = base.B2i32(qb != 1)
	goto eZ
e0:
	m.StepsLeft = b - 1
	ir = Fn4501(m, aO)
	a = m.M
	b = m.StepsLeft
	is = base.B2i32(ir == 0)
	if ir == 0 {
		a6 = aO
		eD = is
		goto e5
	}
	cm = is
	goto e1
e2:
	m.StepsLeft = b - 1
	qe = Fn9433(m, G)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		av = G
		aw = aO
		ax = cm
		ay = 3
		goto d
	}
	cn = qe
	goto e3
e4:
	if cn == 0 {
		iu = cn
		iv = cm
		goto fe
	}
	co = G
	goto o
e6:
	m.StepsLeft = b - 1
	qi = Fn4506(m, G)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		av = G
		aw = a6
		ax = eD
		ay = 4
		goto d
	}
	a7 = qi
	goto e7
e8:
	ql = base.B2i32(a6 == a7)
	if a6 == a7 {
		co = G
		goto o
	}
	eE = ql
	goto e9
fa:
	m.StepsLeft = b - 1
	qn = Fn9433(m, G)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		av = G
		aw = eE
		ax = a7
		ay = 5
		goto d
	}
	eF = qn
	goto fb
fc:
	it = qp
	goto fd
ff:
	m.StepsLeft = b - 1
	qr = Fn9578(m, G)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		av = G
		aw = iu
		ax = iv
		ay = 6
		goto d
	}
	iw = qr
	goto fg
fh:
	ix = co
	goto C
a4:
	m.StepsLeft = b - 1
	qF = Fn9550(m, d, cp)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		l = h
		n = i
		o = cp
		p = aa
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 9
		goto a
	}
	eH = qF
	goto a5
a7:
	qJ = *(*int32)(unsafe.Add(a, uint32(f)))
	qK = *(*int32)(unsafe.Add(a, uint32(j+qJ)))
	cq = qK
	goto a8
a9:
	m.StepsLeft = b - 1
	qM = Fn5134(m, cq)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		l = h
		n = i
		o = cq
		p = eI
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 10
		goto a
	}
	P = qM
	goto ba
bb:
	cr = eI
	goto bc
bd:
	if cr != 0 {
		ak = P
		ab = cr
		goto h
	}
	iz = P & 3
	if iz != 0 {
		ak = P
		ab = iz
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if iA != 0 {
		ak = P
		ab = iA
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(P)))
	az = qQ&31 - 5
	goto be
bf:
	switch az {
	case 0:
	default:
		ak = P
		ab = az
		goto h
	case 2:
		ct = P
		goto bj
	}
	goto bg
bh:
	iB = 0
	qT = m.G1
	if qT == 2 {
		goto fk
	}
	cs = P
	iD = iB
fl:
	q0 = m.G1
	if q0 == 2 {
		goto fm
	}
	iE = iB
fn:
	q7 = m.G1
	if q7 == 0 {
		goto fo
	}
	eJ = iD
fp:
	q9 = m.G1
	iF = 0
	if base.B2i32(q9 == iF)|base.B2i32(iE == iF) != 0 {
		goto fq
	}
	iG = cs
fr:
	rc = m.G1
	if rc == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rm = m.G1
	if rm == 1 {
		l = h
		n = i
		o = P
		p = az
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 11
		goto a
	}
	eK = iI
	goto bi
fk:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 8
	qX = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(iC)))
	qZ = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	cs = qY
	iD = qZ
	goto fl
ft:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cs
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = eJ
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 8
	iI = 0
	goto D
fm:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	iE = q6
	goto fn
fo:
	q8 = *(*int32)(unsafe.Add(a, _consts[7]))
	eJ = q8
	goto fp
fq:
	m.StepsLeft = b - 1
	ra = Fn9449(m, eJ, cs)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		goto ft
	}
	iG = ra
	goto fr
fs:
	iI = iG
	goto D
bk:
	eL = 0
	rp = m.G1
	if rp == 2 {
		goto fu
	}
	aP = ct
	iJ = eL
	iK = eL
fv:
	rx = m.G1
	if rx == 2 {
		goto fw
	}
	iL = eL
fx:
	rE = m.G1
	if rE == 0 {
		goto fy
	}
	eN = iJ
	eO = iK
fz:
	rH = m.G1
	iO = 0
	if base.B2i32(rH == iO)|base.B2i32(iL == iO) != 0 {
		goto fA
	}
	iQ = aP
fB:
	rK = m.G1
	if rK == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rU = m.G1
	if rU == 1 {
		l = h
		n = i
		o = ct
		p = az
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 12
		goto a
	}
	iS = iR
	goto bl
fu:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 12
	rt = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(rt)))
	ru = *(*int32)(unsafe.Add(a, uint32(eM)))
	rv = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	aP = ru
	iJ = rw
	iK = rv
	goto fv
fD:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = iP
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aP
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = eN
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 12
	iR = 0
	goto E
fw:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	iL = rD
	goto fx
fy:
	rF = *(*int32)(unsafe.Add(a, _consts[46]))
	iM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if iM&8192 != 0 {
		goto fE
	}
	rG = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	iN = rG
fF:
	eN = rF
	eO = iN
	goto fz
fE:
	iN = int32(uint32(iM)>>15) & 127
	goto fF
fA:
	iP = 0
	m.StepsLeft = b - 1
	rI = Fn3939(m, aP, eN, iP, eO)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		goto fD
	}
	iQ = rI
	goto fB
fC:
	iR = iQ
	goto E
bm:
	eQ = 0
	rW = m.G1
	if rW == 2 {
		goto fG
	}
	cu = ak
	cv = eQ
	a8 = eQ
fH:
	r4 = m.G1
	if r4 == 2 {
		goto fI
	}
	al = eQ
fJ:
	sb = m.G1
	iT = 0
	if base.B2i32(sb == iT)|base.B2i32(al == iT) != 0 {
		goto fK
	}
	cw = cu
fL:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(al == 1) != 0 {
		goto fM
	}
	H = cw
fN:
	sh = m.G1
	if sh == 0 {
		goto fO
	}
	a9 = cv
fP:
	sj = m.G1
	if a9 != 0 {
		goto fQ
	}
	iV = 1
fR:
	if iV != 0 {
		goto fS
	}
	aQ = a9
fT:
	sn = m.G1
	if sn == 0 {
		goto fU
	}
	eT = a8
fV:
	sp = m.G1
	if sp|eT == 0 {
		goto fW
	}
	cx = eT
fX:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(al == 3) != 0 {
		goto fY
	}
	cy = aQ
fZ:
	st = m.G1
	if st == 0 {
		goto f0
	}
	ba = cy
	eU = cx
f1:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(al == 4) != 0 {
		goto f2
	}
	bb = eU
f3:
	sx = m.G1
	if sx == 0 {
		goto f4
	}
	eV = ba
f5:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(al == 5) != 0 {
		goto f6
	}
	eW = eV
f7:
	sC = m.G1
	if eW != 0 {
		goto f8
	}
	iZ = 1
f9:
	if iZ == 0 {
		cz = H
		goto p
	}
	i0 = eW
	i1 = bb
ga:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(al == 6) != 0 {
		goto gb
	}
	i2 = H
gc:
	cz = i2
p:
	sG = m.G1
	if sG == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	sQ = m.G1
	if sQ == 1 {
		l = h
		n = i
		o = ak
		p = ab
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 13
		goto a
	}
	cA = i3
	goto bn
fG:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 12
	r0 = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	r2 = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	cu = r1
	cv = r3
	a8 = r2
	goto fH
e:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = aD
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aA
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = aC
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 12
	i3 = 0
	goto F
fI:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	al = sa
	goto fJ
fK:
	eS = 0
	m.StepsLeft = b - 1
	sc = Fn10891(m, cu, 2865, eS, eS)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		aA = cu
		aB = cv
		aC = a8
		aD = eS
		goto e
	}
	cw = sc
	goto fL
fM:
	m.StepsLeft = b - 1
	sf = Fn9484(m, cw)
	a = m.M
	b = m.StepsLeft
	iU = 1
	sg = m.G1
	if sg == iU {
		aA = cw
		aB = cv
		aC = a8
		aD = iU
		goto e
	}
	H = sf
	goto fN
fO:
	m.StepsLeft = b - 1
	si = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	a9 = si
	goto fP
fQ:
	iV = sj
	goto fR
fS:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(al == 2) != 0 {
		goto ge
	}
	iW = a9
gf:
	aQ = iW
	goto fT
ge:
	m.StepsLeft = b - 1
	sl = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		aA = H
		aB = a9
		aC = a8
		aD = 2
		goto e
	}
	iW = sl
	goto gf
fU:
	so = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	eT = base.B2i32(so != 1)
	goto fV
fW:
	m.StepsLeft = b - 1
	iX = Fn4501(m, aQ)
	a = m.M
	b = m.StepsLeft
	iY = base.B2i32(iX == 0)
	if iX == 0 {
		ba = aQ
		eU = iY
		goto f1
	}
	cx = iY
	goto fX
fY:
	m.StepsLeft = b - 1
	sr = Fn9433(m, H)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		aA = H
		aB = aQ
		aC = cx
		aD = 3
		goto e
	}
	cy = sr
	goto fZ
f0:
	if cy == 0 {
		i0 = cy
		i1 = cx
		goto ga
	}
	cz = H
	goto p
f2:
	m.StepsLeft = b - 1
	sv = Fn4506(m, H)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		aA = H
		aB = ba
		aC = eU
		aD = 4
		goto e
	}
	bb = sv
	goto f3
f4:
	sy = base.B2i32(ba == bb)
	if ba == bb {
		cz = H
		goto p
	}
	eV = sy
	goto f5
f6:
	m.StepsLeft = b - 1
	sA = Fn9433(m, H)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		aA = H
		aB = eV
		aC = bb
		aD = 5
		goto e
	}
	eW = sA
	goto f7
f8:
	iZ = sC
	goto f9
gb:
	m.StepsLeft = b - 1
	sE = Fn9578(m, H)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		aA = H
		aB = i0
		aC = i1
		aD = 6
		goto e
	}
	i2 = sE
	goto gc
gd:
	i3 = cz
	goto F
bo:
	m.StepsLeft = b - 1
	sS = Fn9550(m, d, cA)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		l = h
		n = i
		o = cA
		p = ab
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 14
		goto a
	}
	eY = sS
	goto bp
br:
	sW = *(*int32)(unsafe.Add(a, uint32(f)))
	sX = *(*int32)(unsafe.Add(a, uint32(j+sW)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sX >> 1
	cC = c - -64
	goto bs
bt:
	i5 = 0
	sZ = m.G1
	if sZ == 2 {
		goto gg
	}
	eZ = d
	e0 = 16942489
	bc = cC
	i6 = i5
gh:
	s8 = m.G1
	if s8 == 2 {
		goto gi
	}
	i7 = i5
gj:
	tf = m.G1
	if tf == 0 {
		goto gk
	}
	e2 = i6
gl:
	th = m.G1
	i8 = 0
	if base.B2i32(th == i8)|base.B2i32(i7 == i8) != 0 {
		goto gm
	}
	i9 = bc
gn:
	tk = m.G1
	if tk == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tu = m.G1
	if tu == 1 {
		l = h
		n = i
		o = cC
		p = cB
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 15
		goto a
	}
	e3 = ja
	goto bu
gg:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 16
	s3 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	s5 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	s7 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	eZ = s4
	e0 = s5
	bc = s6
	i6 = s7
	goto gh
gq:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = 0
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = eZ
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = e2
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 16
	ja = 0
	goto G
gi:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	i7 = te
	goto gj
gk:
	tg = m.G0
	e1 = tg - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = bc
	e2 = e1
	goto gl
gm:
	m.StepsLeft = b - 1
	ti = Fn9296(m, eZ, e0, bc)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		goto gq
	}
	i9 = ti
	goto gn
gp:
	m.G0 = e2 + 16
	ja = i9
	goto G
bw:
	tx = *(*int32)(unsafe.Add(a, uint32(f)))
	ty = *(*int32)(unsafe.Add(a, uint32(j+tx)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ty >> 1
	cG = c + 80
	goto bx
by:
	jc = 0
	tA = m.G1
	if tA == 2 {
		goto gr
	}
	e4 = d
	e5 = 16942498
	bd = cG
	jd = jc
gs:
	tJ = m.G1
	if tJ == 2 {
		goto gt
	}
	je = jc
gu:
	tQ = m.G1
	if tQ == 0 {
		goto gv
	}
	e7 = jd
gw:
	tS = m.G1
	jf = 0
	if base.B2i32(tS == jf)|base.B2i32(je == jf) != 0 {
		goto gx
	}
	jg = bd
gy:
	tV = m.G1
	if tV == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	t5 = m.G1
	if t5 == 1 {
		l = h
		n = i
		o = cG
		p = cF
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 16
		goto a
	}
	e8 = jh
	goto bz
gr:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(cH)))
	tG = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	e4 = tF
	e5 = tG
	bd = tH
	jd = tI
	goto gs
gA:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = e4
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = e7
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 16
	jh = 0
	goto H
gt:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	je = tP
	goto gu
gv:
	tR = m.G0
	e6 = tR - 16
	m.G0 = e6
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = bd
	e7 = e6
	goto gw
gx:
	m.StepsLeft = b - 1
	tT = Fn9296(m, e4, e5, bd)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		goto gA
	}
	jg = tT
	goto gy
gz:
	m.G0 = e7 + 16
	jh = jg
	goto H
bB:
	t8 = *(*int32)(unsafe.Add(a, uint32(f)))
	t9 = *(*int32)(unsafe.Add(a, uint32(j+t8)))
	T = t9
	goto bC
bD:
	m.StepsLeft = b - 1
	ub = Fn9457(m, d, 16946491, 10)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		l = h
		n = i
		o = T
		p = e9
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 17
		goto a
	}
	jj = ub
	goto bE
bF:
	am = jj
	goto bG
bH:
	if am == 0 {
		goto gB
	}
	uf = base.B2i32(uint32(T) < 131072)
	if uint32(T) < 131072 {
		fo = am
		fp = uf
		goto bN
	}
	cJ = int32(uint32(T) >> 17)
gC:
	cK = 0
	ug = m.G0
	fb = ug - 16
	if 174 < uint32(cJ) {
		goto gD
	}
	be = cJ
gE:
	if be == 0 {
		ff = cK
		goto I
	}
	uh = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(uh) <= uint32(be) {
		ff = cK
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = fc
	jk = fc + 20
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(fc+16))))
	if ui&1 == 0 {
		goto gF
	}
	fd = jk
gG:
	jl = int32(uint32(be) >> 9)
	uk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if uint32(uk) <= uint32(jl) {
		cL = cK
		goto J
	}
	ul = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(ul+jl<<2)))
	if fe == 0 {
		cL = cK
		goto J
	}
	jm = fe + 20
	um = int32(*(*uint8)(unsafe.Add(a, uint32(fe+16))))
	if um&1 == 0 {
		goto gH
	}
	jn = jm
gI:
	cL = jn + be&511<<3 + 8
J:
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = fb + 12
	if cL == 0 {
		goto gJ
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	ff = uo
I:
	jo = ff
gK:
	cM = jo
	goto bI
gB:
	fa = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fa != 0 {
		cJ = fa
		goto gC
	}
	fG = h
	fH = i
	c8 = T
	fI = am
	fJ = fa
	goto r
gD:
	be = int32(uint32(cJ) >> 4)
	goto gE
gF:
	uj = *(*int32)(unsafe.Add(a, uint32(jk)))
	fd = uj
	goto gG
gH:
	un = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = un
	goto gI
gJ:
	jo = 0
	goto gK
bJ:
	fg = 0
	uq = m.G1
	if uq == 2 {
		goto gL
	}
	fi = d
	ac = cM
	jp = fg
gM:
	uy = m.G1
	if uy == 2 {
		goto gN
	}
	fj = fg
gO:
	uF = m.G1
	if uF == 0 {
		goto gP
	}
	jq = fg
	cN = jp
gQ:
	uH = m.G1
	if uH == 0 {
		goto gR
	}
gS:
	uJ = m.G1
	jr = 0
	if base.B2i32(uJ == jr)|base.B2i32(fj == jr) != 0 {
		goto gT
	}
	fl = ac
gU:
	uM = m.G1
	if uM == 0 {
		goto gV
	}
gW:
	cO = fl
gX:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(fj == 1) != 0 {
		goto gY
	}
	jt = cO
gZ:
	uQ = m.G1
	if uQ == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	u0 = m.G1
	if u0 == 1 {
		l = h
		n = i
		o = T
		p = am
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cM
		w = e
		x = A
		y = k
		z = 18
		goto a
	}
	fn = jw
	goto bK
gL:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 12
	uu = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(uu)))
	uv = *(*int32)(unsafe.Add(a, uint32(fh)))
	uw = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	fi = uv
	ac = uw
	jp = ux
	goto gM
L:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = jv
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 4
	uW = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fi
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = ju
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = cN
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 12
	jw = 0
	goto K
gN:
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB - 4
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	fj = uE
	goto gO
gP:
	uG = m.G0
	fk = uG - 16
	m.G0 = fk
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = ac
	jq = base.B2i32(ac == 0)
	cN = fk
	goto gQ
gR:
	if jq != 0 {
		goto M
	}
	if ac&3 != 0 {
		goto M
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uI&31 == 5 {
		cO = ac
		goto gX
	}
M:
	goto gS
gT:
	m.StepsLeft = b - 1
	uK = Fn7561(m, ac, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		ju = ac
		jv = 0
		goto L
	}
	fl = uK
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fl
	goto gW
gY:
	m.StepsLeft = b - 1
	uO = Fn9545(m, fi, cO)
	a = m.M
	b = m.StepsLeft
	js = 1
	uP = m.G1
	if uP == js {
		ju = cO
		jv = js
		goto L
	}
	jt = uO
	goto gZ
g0:
	m.G0 = cN + 16
	jw = jt
	goto K
bL:
	jx = base.B2i32(am == 0)
	if am == 0 {
		fG = h
		fH = i
		c8 = T
		fI = jx
		fJ = fn
		goto r
	}
	jy = jx
	goto bM
bQ:
	m.StepsLeft = b - 1
	u4 = Fn9457(m, d, 16942319, 4)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		l = h
		n = i
		o = fq
		p = cP
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cQ
		w = e
		x = A
		y = k
		z = 19
		goto a
	}
	fr = u4
	goto bR
bT:
	u8 = *(*int32)(unsafe.Add(a, uint32(f)))
	u9 = *(*int32)(unsafe.Add(a, uint32(j+u8)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = u9
	cT = c + 112
	goto bU
bV:
	jA = 0
	vb = m.G1
	if vb == 2 {
		goto g1
	}
	fs = d
	ft = 16942157
	bf = cT
	jB = jA
g2:
	vk = m.G1
	if vk == 2 {
		goto g3
	}
	jC = jA
g4:
	vr = m.G1
	if vr == 0 {
		goto g5
	}
	fv = jB
g6:
	vt = m.G1
	jD = 0
	if base.B2i32(vt == jD)|base.B2i32(jC == jD) != 0 {
		goto g7
	}
	jE = bf
g8:
	vw = m.G1
	if vw == 0 {
		goto g9
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	vG = m.G1
	if vG == 1 {
		l = h
		n = i
		o = cT
		p = cR
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cS
		w = e
		x = A
		y = k
		z = 20
		goto a
	}
	fw = jF
	goto bW
g1:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 16
	vf = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(cU)))
	vh = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fs = vg
	ft = vh
	bf = vi
	jB = vj
	goto g2
ha:
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = 0
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 4
	vC = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fs
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = fv
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 16
	jF = 0
	goto N
g3:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 4
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	jC = vq
	goto g4
g5:
	vs = m.G0
	fu = vs - 16
	m.G0 = fu
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = bf
	fv = fu
	goto g6
g7:
	m.StepsLeft = b - 1
	vu = Fn9296(m, fs, ft, bf)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto ha
	}
	jE = vu
	goto g8
g9:
	m.G0 = fv + 16
	jF = jE
	goto N
bY:
	m.StepsLeft = b - 1
	vJ = Fn9457(m, d, 16942639, 12)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		l = h
		n = i
		o = fx
		p = cW
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cX
		w = e
		x = A
		y = k
		z = 21
		goto a
	}
	fy = vJ
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(cY)
	vN = *(*int32)(unsafe.Add(a, _consts[49]))
	cZ = vN
	c0 = c + 32
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4979(m, cZ, 16910441, c0)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		l = cZ
		n = c0
		o = cY
		p = fz
		q = c
		r = d
		s = j
		t = C
		u = f
		v = fA
		w = e
		x = A
		y = k
		z = 22
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	vS = *(*int32)(unsafe.Add(a, uint32(f)))
	vT = *(*int32)(unsafe.Add(a, uint32(j+vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vU
	c5 = c + 48
	goto b8
b9:
	jH = 0
	vW = m.G1
	if vW == 2 {
		goto hb
	}
	fB = d
	fC = 16942449
	bg = c5
	jI = jH
hc:
	v5 = m.G1
	if v5 == 2 {
		goto hd
	}
	jJ = jH
he:
	wc = m.G1
	if wc == 0 {
		goto hf
	}
	fE = jI
hg:
	we = m.G1
	jK = 0
	if base.B2i32(we == jK)|base.B2i32(jJ == jK) != 0 {
		goto hh
	}
	jL = bg
hi:
	wh = m.G1
	if wh == 0 {
		goto hj
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wr = m.G1
	if wr == 1 {
		l = c1
		n = c2
		o = c5
		p = c3
		q = c
		r = d
		s = j
		t = C
		u = f
		v = c4
		w = e
		x = A
		y = k
		z = 23
		goto a
	}
	fF = jM
	goto ca
hb:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 16
	v0 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	v2 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	fB = v1
	fC = v2
	bg = v3
	jI = v4
	goto hc
hk:
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = 0
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm + 4
	wn = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fB
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = fE
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq + 16
	jM = 0
	goto O
hd:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 4
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	jJ = wb
	goto he
hf:
	wd = m.G0
	fD = wd - 16
	m.G0 = fD
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = bg
	fE = fD
	goto hg
hh:
	m.StepsLeft = b - 1
	wf = Fn9296(m, fB, fC, bg)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		goto hk
	}
	jL = wf
	goto hi
hj:
	m.G0 = fE + 16
	jM = jL
	goto O
cb:
	jN = c8
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fK
	dd = c + 96
	goto ce
cf:
	jO = 0
	wx = m.G1
	if wx == 2 {
		goto hl
	}
	fL = d
	fM = 16942607
	bh = dd
	jP = jO
hm:
	wG = m.G1
	if wG == 2 {
		goto hn
	}
	jQ = jO
ho:
	wN = m.G1
	if wN == 0 {
		goto hp
	}
	fO = jP
hq:
	wP = m.G1
	jR = 0
	if base.B2i32(wP == jR)|base.B2i32(jQ == jR) != 0 {
		goto hr
	}
	jS = bh
hs:
	wS = m.G1
	if wS == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w2 = m.G1
	if w2 == 1 {
		l = c9
		n = da
		o = dd
		p = db
		q = c
		r = d
		s = j
		t = C
		u = f
		v = dc
		w = e
		x = A
		y = k
		z = 24
		goto a
	}
	fP = jT
	goto cg
hl:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 16
	wB = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(de)))
	wD = *(*int32)(unsafe.Add(a, uint32(de)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(de)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(de)+12))
	fL = wC
	fM = wD
	bh = wE
	jP = wF
	goto hm
hu:
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = 0
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 4
	wY = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fL
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = fO
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + 16
	jT = 0
	goto P
hn:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 4
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	jQ = wM
	goto ho
hp:
	wO = m.G0
	fN = wO - 16
	m.G0 = fN
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = bh
	fO = fN
	goto hq
hr:
	m.StepsLeft = b - 1
	wQ = Fn9296(m, fL, fM, bh)
	a = m.M
	b = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		goto hu
	}
	jS = wQ
	goto hs
ht:
	m.G0 = fO + 16
	jT = jS
	goto P
ch:
	fQ = 0
	w5 = m.G1
	if w5 == 2 {
		goto hv
	}
	dg = bk
	dh = fQ
	bn = fQ
hw:
	xd = m.G1
	if xd == 2 {
		goto hx
	}
	an = fQ
hy:
	xk = m.G1
	jU = 0
	if base.B2i32(xk == jU)|base.B2i32(an == jU) != 0 {
		goto hz
	}
	di = dg
hA:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(an == 1) != 0 {
		goto hB
	}
	I = di
hC:
	xq = m.G1
	if xq == 0 {
		goto hD
	}
	bo = dh
hE:
	xs = m.G1
	if bo != 0 {
		goto hF
	}
	jW = 1
hG:
	if jW != 0 {
		goto hH
	}
	aR = bo
hI:
	xw = m.G1
	if xw == 0 {
		goto hJ
	}
	fT = bn
hK:
	xy = m.G1
	if xy|fT == 0 {
		goto hL
	}
	dj = fT
hM:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(an == 3) != 0 {
		goto hN
	}
	dk = aR
hO:
	xC = m.G1
	if xC == 0 {
		goto hP
	}
	bp = dk
	fU = dj
hQ:
	xD = m.G1
	if base.B2i32(xD == 0)|base.B2i32(an == 4) != 0 {
		goto hR
	}
	bq = fU
hS:
	xG = m.G1
	if xG == 0 {
		goto hT
	}
	fV = bp
hU:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(an == 5) != 0 {
		goto hV
	}
	fW = fV
hW:
	xL = m.G1
	if fW != 0 {
		goto hX
	}
	j0 = 1
hY:
	if j0 == 0 {
		dl = I
		goto q
	}
	j1 = fW
	j2 = bq
hZ:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(an == 6) != 0 {
		goto h0
	}
	j3 = I
h1:
	dl = j3
q:
	xP = m.G1
	if xP == 0 {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xZ = m.G1
	if xZ == 1 {
		l = bi
		n = bj
		o = bk
		p = bl
		q = c
		r = d
		s = j
		t = C
		u = f
		v = bm
		w = e
		x = A
		y = k
		z = 25
		goto a
	}
	dm = j4
	goto ci
hv:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 12
	w9 = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(fR)))
	xb = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	xc = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	dg = xa
	dh = xc
	bn = xb
	goto hw
f:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = aH
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aE
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = aG
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 12
	j4 = 0
	goto Q
hx:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	an = xj
	goto hy
hz:
	fS = 0
	m.StepsLeft = b - 1
	xl = Fn10891(m, dg, 2865, fS, fS)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		aE = dg
		aF = dh
		aG = bn
		aH = fS
		goto f
	}
	di = xl
	goto hA
hB:
	m.StepsLeft = b - 1
	xo = Fn9484(m, di)
	a = m.M
	b = m.StepsLeft
	jV = 1
	xp = m.G1
	if xp == jV {
		aE = di
		aF = dh
		aG = bn
		aH = jV
		goto f
	}
	I = xo
	goto hC
hD:
	m.StepsLeft = b - 1
	xr = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	bo = xr
	goto hE
hF:
	jW = xs
	goto hG
hH:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(an == 2) != 0 {
		goto h3
	}
	jX = bo
h4:
	aR = jX
	goto hI
h3:
	m.StepsLeft = b - 1
	xu = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	xv = m.G1
	if xv == 1 {
		aE = I
		aF = bo
		aG = bn
		aH = 2
		goto f
	}
	jX = xu
	goto h4
hJ:
	xx = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	fT = base.B2i32(xx != 1)
	goto hK
hL:
	m.StepsLeft = b - 1
	jY = Fn4501(m, aR)
	a = m.M
	b = m.StepsLeft
	jZ = base.B2i32(jY == 0)
	if jY == 0 {
		bp = aR
		fU = jZ
		goto hQ
	}
	dj = jZ
	goto hM
hN:
	m.StepsLeft = b - 1
	xA = Fn9433(m, I)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == 1 {
		aE = I
		aF = aR
		aG = dj
		aH = 3
		goto f
	}
	dk = xA
	goto hO
hP:
	if dk == 0 {
		j1 = dk
		j2 = dj
		goto hZ
	}
	dl = I
	goto q
hR:
	m.StepsLeft = b - 1
	xE = Fn4506(m, I)
	a = m.M
	b = m.StepsLeft
	xF = m.G1
	if xF == 1 {
		aE = I
		aF = bp
		aG = fU
		aH = 4
		goto f
	}
	bq = xE
	goto hS
hT:
	xH = base.B2i32(bp == bq)
	if bp == bq {
		dl = I
		goto q
	}
	fV = xH
	goto hU
hV:
	m.StepsLeft = b - 1
	xJ = Fn9433(m, I)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		aE = I
		aF = fV
		aG = bq
		aH = 5
		goto f
	}
	fW = xJ
	goto hW
hX:
	j0 = xL
	goto hY
h0:
	m.StepsLeft = b - 1
	xN = Fn9578(m, I)
	a = m.M
	b = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		aE = I
		aF = j1
		aG = j2
		aH = 6
		goto f
	}
	j3 = xN
	goto h1
h2:
	j4 = dl
	goto Q
cj:
	m.StepsLeft = b - 1
	x1 = Fn9550(m, d, dm)
	a = m.M
	b = m.StepsLeft
	x2 = m.G1
	if x2 == 1 {
		l = bi
		n = bj
		o = dm
		p = bl
		q = c
		r = d
		s = j
		t = C
		u = f
		v = bm
		w = e
		x = A
		y = k
		z = 26
		goto a
	}
	j5 = x1
	goto ck
cl:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dn = j6
	br = base.B2i32(j6 == 0)
	goto cm
cn:
	j7 = x4
	goto co
cp:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(g == 27) != 0 {
		goto h5
	}
	j8 = br
h6:
	fY = j8
	goto cq
h5:
	m.StepsLeft = b - 1
	x6 = Fn9457(m, d, 16995282, 2)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		l = J
		n = K
		o = dn
		p = br
		q = c
		r = d
		s = j
		t = C
		u = f
		v = L
		w = e
		x = A
		y = k
		z = 27
		goto a
	}
	j8 = x6
	goto h6
cr:
	h = J
	i = K
	E = dn
	hH = fY
	j = j + 4
	C = C + 1
	B = L
	goto aC
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	dp = c + 204
	goto ct
cu:
	dq = 0
	yb = m.G1
	if yb == 2 {
		goto h7
	}
	bs = dp
	j9 = dq
	ka = dq
h8:
	yj = m.G1
	if yj == 2 {
		goto h9
	}
	bt = dq
ia:
	yq = m.G1
	if yq == 0 {
		goto ib
	}
	aJ = j9
	kd = dq
	bu = ka
ic:
	ys = m.G1
	if ys == 0 {
		goto id
	}
ie:
	yu = m.G1
	ke = 0
	if base.B2i32(yu == ke)|base.B2i32(bt == ke) != 0 {
		goto ig
	}
	f1 = aJ
ih:
	yx = m.G1
	if yx == 0 {
		goto ii
	}
ij:
	dr = f1
ik:
	yy = m.G1
	if yy != 0 {
		goto il
	}
	bv = bu + 12
im:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(bt == 1) != 0 {
		goto in
	}
	ds = dr
io:
	yC = m.G1
	if yC == 0 {
		goto ip
	}
	dt = ds
iq:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(bt == 2) != 0 {
		goto ir
	}
is:
	yG = m.G1
	if yG == 0 {
		goto it
	}
	f2 = dt
iu:
	yH = m.G1
	if yH == 0 {
		goto iv
	}
	f3 = f2
iw:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(bt == 3) != 0 {
		goto ix
	}
iy:
	yK = m.G1
	if yK == 0 {
		goto iz
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	yU = m.G1
	if yU == 1 {
		l = aI
		n = aS
		o = dp
		p = aT
		q = c
		r = d
		s = aU
		t = do
		u = f
		v = aV
		w = e
		x = A
		y = k
		z = 28
		goto a
	}
	bw = kh
	goto cv
h7:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 12
	yf = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(yf)))
	yg = *(*int32)(unsafe.Add(a, uint32(f0)))
	yh = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	bs = yg
	j9 = yh
	ka = yi
	goto h8
j:
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = dw
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 4
	yQ = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = du
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = bu
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT + 12
	kh = 0
	goto R
h9:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 4
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	bt = yp
	goto ia
ib:
	yr = m.G0
	kb = yr - 16
	m.G0 = kb
	kc = *(*int32)(unsafe.Add(a, uint32(bs)))
	aJ = kc
	kd = base.B2i32(kc == 0)
	bu = kb
	goto ic
id:
	if kd != 0 {
		goto S
	}
	if aJ&3 != 0 {
		goto S
	}
	yt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if yt&31 == 5 {
		dr = aJ
		goto ik
	}
S:
	goto ie
ig:
	m.StepsLeft = b - 1
	yv = Fn7561(m, aJ, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		du = bs
		dv = aJ
		dw = 0
		goto j
	}
	f1 = yv
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(bs))) = f1
	goto ij
il:
	bv = bs
	goto im
in:
	m.StepsLeft = b - 1
	yA = Fn9516(m, dr, bv)
	a = m.M
	b = m.StepsLeft
	kf = 1
	yB = m.G1
	if yB == kf {
		du = bv
		dv = dr
		dw = kf
		goto j
	}
	ds = yA
	goto io
ip:
	if ds != 0 {
		f2 = ds
		goto iu
	}
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	yD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if yD != 0 {
		f3 = kg
		goto iw
	}
	dt = kg
	goto iq
ir:
	m.StepsLeft = b - 1
	Fn4979(m, dt, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		du = bv
		dv = dt
		dw = 2
		goto j
	}
	goto is
it:
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	m.G0 = bu + 16
	kh = f2
	goto R
ix:
	m.StepsLeft = b - 1
	Fn4979(m, f3, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		du = bv
		dv = f3
		dw = 3
		goto j
	}
	goto iy
iz:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	yW = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	dx = c + 16
	goto cx
cy:
	ki = 0
	yY = m.G1
	if yY == 2 {
		goto iA
	}
	f6 = 17011683
	bx = dx
	kj = ki
iB:
	y6 = m.G1
	if y6 == 2 {
		goto iC
	}
	kk = ki
iD:
	zd = m.G1
	if zd == 0 {
		goto iE
	}
	f8 = kj
iF:
	zf = m.G1
	kl = 0
	if base.B2i32(zf == kl)|base.B2i32(kk == kl) != 0 {
		goto iG
	}
	km = bx
iH:
	zi = m.G1
	if zi == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	zs = m.G1
	if zs == 1 {
		l = aI
		n = aS
		o = dx
		p = aT
		q = c
		r = d
		s = aU
		t = bw
		u = f
		v = aV
		w = e
		x = A
		y = k
		z = 29
		goto a
	}
	ko = kn
	goto cz
iA:
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 - 12
	y2 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y3 = *(*int32)(unsafe.Add(a, uint32(f5)))
	y4 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	f6 = y3
	bx = y4
	kj = y5
	goto iB
iJ:
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = 0
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn + 4
	zo = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f6
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = f8
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 12
	kn = 0
	goto T
iC:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	kk = zc
	goto iD
iE:
	ze = m.G0
	f7 = ze - 16
	m.G0 = f7
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = bx
	f8 = f7
	goto iF
iG:
	m.StepsLeft = b - 1
	zg = Fn12335(m, 20086016, f6, bx)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto iJ
	}
	km = zg
	goto iH
iI:
	m.G0 = f8 + 16
	kn = km
	goto T
cA:
	zu = *(*int32)(unsafe.Add(a, uint32(A)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(zu)+uint32(_consts[50]))))
	bD = aI
	bE = aS
	bF = kp
	bG = aT
	bH = d
	bI = aU
	bJ = bw
	bK = f
	bL = aV
	bM = e + kp
	bN = A
	goto l
cC:
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	zw = *(*int32)(unsafe.Add(a, _consts[49]))
	dz = zw
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn4979(m, dz, 17007410, c)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		l = dz
		n = ga
		o = gb
		p = gc
		q = c
		r = gd
		s = ge
		t = dy
		u = gf
		v = gg
		w = e
		x = gh
		y = k
		z = 30
		goto a
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	kt = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if kt != 0 {
		goto iK
	}
	gi = -1
iL:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = gi
	dH = c + 192
	dI = gi
	goto cJ
iK:
	zB = *(*int32)(unsafe.Add(a, uint32(kt+12)))
	gi = zB
	goto iL
cK:
	ku = 0
	zD = m.G1
	if zD == 2 {
		goto iM
	}
	gk = 17009209
	bz = dH
	kv = ku
iN:
	zL = m.G1
	if zL == 2 {
		goto iO
	}
	kw = ku
iP:
	zS = m.G1
	if zS == 0 {
		goto iQ
	}
	gm = kv
iR:
	zU = m.G1
	kx = 0
	if base.B2i32(zU == kx)|base.B2i32(kw == kx) != 0 {
		goto iS
	}
	ky = bz
iT:
	zX = m.G1
	if zX == 0 {
		goto iU
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	z7 = m.G1
	if z7 == 1 {
		l = by
		n = dA
		o = dH
		p = dB
		q = c
		r = dC
		s = dD
		t = dI
		u = dE
		v = dF
		w = e
		x = dG
		y = k
		z = 31
		goto a
	}
	gp = kz
	goto cL
iM:
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG - 12
	zH = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(zH)))
	zI = *(*int32)(unsafe.Add(a, uint32(gj)))
	zJ = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	zK = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	gk = zI
	bz = zJ
	kv = zK
	goto iN
iV:
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = 0
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 4
	z3 = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gk
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = gm
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 + 12
	kz = 0
	goto U
iO:
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO - 4
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	kw = zR
	goto iP
iQ:
	zT = m.G0
	gl = zT - 16
	m.G0 = gl
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = bz
	gm = gl
	goto iR
iS:
	m.StepsLeft = b - 1
	zV = Fn12335(m, 20086016, gk, bz)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		goto iV
	}
	ky = zV
	goto iT
iU:
	m.G0 = gm + 16
	kz = ky
	goto U
cN:
	Aa = int32(*(*uint16)(unsafe.Add(a, uint32(bA+12))))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = Aa
	dR = c + 176
	goto cO
cP:
	kB = 0
	Ac = m.G1
	if Ac == 2 {
		goto iW
	}
	gr = 16999708
	bB = dR
	kC = kB
iX:
	Ak = m.G1
	if Ak == 2 {
		goto iY
	}
	kD = kB
iZ:
	Ar = m.G1
	if Ar == 0 {
		goto i0
	}
	gt = kC
i1:
	At = m.G1
	kE = 0
	if base.B2i32(At == kE)|base.B2i32(kD == kE) != 0 {
		goto i2
	}
	kF = bB
i3:
	Aw = m.G1
	if Aw == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	AG = m.G1
	if AG == 1 {
		l = bA
		n = dJ
		o = dR
		p = dK
		q = c
		r = dL
		s = dM
		t = dN
		u = dO
		v = dP
		w = e
		x = dQ
		y = k
		z = 32
		goto a
	}
	gv = kG
	goto cQ
iW:
	Ad = m.G2
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(Ad))) = Af - 12
	Ag = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ah = *(*int32)(unsafe.Add(a, uint32(gq)))
	Ai = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	gr = Ah
	bB = Ai
	kC = Aj
	goto iX
i5:
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = 0
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 4
	AC = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gr
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = gt
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 12
	kG = 0
	goto V
iY:
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An - 4
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	kD = Aq
	goto iZ
i0:
	As = m.G0
	gs = As - 16
	m.G0 = gs
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = bB
	gt = gs
	goto i1
i2:
	m.StepsLeft = b - 1
	Au = Fn12335(m, 20086016, gr, bB)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		goto i5
	}
	kF = Au
	goto i3
i4:
	m.G0 = gt + 16
	kG = kF
	goto V
cS:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+32))))
	kM = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	AJ = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	kN = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 17014971
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = AJ
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kM
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = int32(uint32(kL)>>3) & 1
	dS = c + 144
	gB = kN
	gC = kM
	gD = kL
	goto cT
cU:
	kO = 0
	AL = m.G1
	if AL == 2 {
		goto i6
	}
	gF = 17001044
	bC = dS
	kP = kO
i7:
	AT = m.G1
	if AT == 2 {
		goto i8
	}
	kQ = kO
i9:
	A0 = m.G1
	if A0 == 0 {
		goto ja
	}
	gH = kP
jb:
	A2 = m.G1
	kR = 0
	if base.B2i32(A2 == kR)|base.B2i32(kQ == kR) != 0 {
		goto jc
	}
	kS = bC
jd:
	A5 = m.G1
	if A5 == 0 {
		goto je
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Bf = m.G1
	if Bf == 1 {
		l = aK
		n = gw
		o = dS
		p = gx
		q = c
		r = gB
		s = gC
		t = gD
		u = gy
		v = gz
		w = e
		x = gA
		y = k
		z = 33
		goto a
	}
	kU = kT
	goto cV
i6:
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO - 12
	AP = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(AP)))
	AQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	AR = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	gF = AQ
	bC = AR
	kP = AS
	goto i7
jf:
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = 0
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba + 4
	Bb = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gF
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = gH
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be + 12
	kT = 0
	goto W
i8:
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW - 4
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	kQ = AZ
	goto i9
ja:
	A1 = m.G0
	gG = A1 - 16
	m.G0 = gG
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = bC
	gH = gG
	goto jb
jc:
	m.StepsLeft = b - 1
	A3 = Fn12335(m, 20086016, gF, bC)
	a = m.M
	b = m.StepsLeft
	A4 = m.G1
	if A4 == 1 {
		goto jf
	}
	kS = A3
	goto jd
je:
	m.G0 = gH + 16
	kT = kS
	goto W
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if gJ != 0 {
		O = gJ
		W = bE
		hg = bF
		X = bG
		ad = bH
		Y = bI
		d1 = bJ
		ae = bK
		Z = bL
		e = bM
		ao = bN
		goto al
	}
	kV = gJ
	goto cX
cZ:
	Bi = m.G1
	if Bi == 2 {
		goto jg
	}
	dU = 16959748
jh:
	Bp = m.G1
	if Bp == 2 {
		goto ji
	}
	gW = 0
jj:
	Bw = m.G1
	kW = 0
	if base.B2i32(Bw == kW)|base.B2i32(gW == kW) != 0 {
		goto jk
	}
	gX = dU
jl:
	Bz = m.G1
	if Bz == 0 {
		goto jm
	}
	gY = gX
jn:
	BD = m.G1
	if base.B2i32(BD == 0)|base.B2i32(gW == 1) != 0 {
		goto jo
	}
	k0 = gY
jp:
	BG = m.G1
	if BG == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	BR = m.G1
	if BR == 1 {
		l = gK
		n = gL
		o = gM
		p = gN
		q = dT
		r = gO
		s = gP
		t = gQ
		u = gR
		v = gS
		w = gT
		x = gU
		y = gV
		z = 34
		goto a
	}
	k4 = dW
	goto c0
jg:
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl - 4
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	dU = Bo
	goto jh
X:
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = k2
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	k3 = 4
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + k3
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = k1
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + k3
	dW = 0
	goto k
ji:
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs - 4
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	gW = Bv
	goto jj
jk:
	m.StepsLeft = b - 1
	Bx = Fn12572(m, dU, 20086016)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		k1 = dU
		k2 = 0
		goto X
	}
	gX = Bx
	goto jl
jm:
	if gX < 0 {
		goto jr
	}
	kX = *(*int32)(unsafe.Add(a, _consts[40]))
	BA = base.B2i32(kX == 10)
	if kX == 10 {
		kY = BA
		goto Y
	}
	dV = *(*int32)(unsafe.Add(a, _consts[41]))
	BB = *(*int32)(unsafe.Add(a, _consts[42]))
	if dV == BB {
		kY = dV
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = dV + 1
	BC = 10
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(BC)
	dW = 0
	goto k
jr:
	dW = -1
	goto k
Y:
	gY = kY
	goto jn
jo:
	m.StepsLeft = b - 1
	BE = Fn12570(m, 20086016, 10)
	a = m.M
	b = m.StepsLeft
	kZ = 1
	BF = m.G1
	if BF == kZ {
		k1 = gY
		k2 = kZ
		goto X
	}
	k0 = BE
	goto jp
jq:
	dW = k0 >> 31
	goto k
c1:
	BT = *(*int32)(unsafe.Add(a, _consts[51]))
	gZ = BT
	goto c2
c3:
	m.StepsLeft = b - 1
	BV = Fn12565(m, gZ)
	a = m.M
	b = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		l = gZ
		n = gL
		o = gM
		p = gN
		q = dT
		r = gO
		s = gP
		t = gQ
		u = gR
		v = gS
		w = gT
		x = gU
		y = gV
		z = 35
		goto a
	}
	goto c4
c5:
	m.G0 = dT + 208
	goto c6
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fn, fo, fp, fq, fr, y, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, c, u, e, aJ, da, db, a9, V, W, B, dc, C, fE int32
	var fF, fG, fH, fI, fJ, fK, d, fL, fM, dd, de, fN, w, b1, H, fO int32
	var df, fP, ba, fQ, b2, dg, b3, dh, di, bb, fR, dj, fS, dk, fT, dl int32
	var fU, bc, dm, b4, b5, bd, b6, b7, fV, dn, fW, fX, f, fY, do, b8 int32
	var fZ, dp, dq, dr, f0, f1, ds, dt, du, dv, dw, f2, dx, dy, dz, f3 int32
	var f4, be, ac, bf, b9, f5, f6, dA, f7, I, f8, dB, f9, dC, ga, gb int32
	var dD, ca, dE, at, aK, cb, gc, gd, ge, gf, gg, dF, gh, gi, bg, bh int32
	var ad, au, gj, dG, gk, gl, aL, gm, cc, gn, gp, dH, gq, dI, gr, gs int32
	var dJ, gt, dK, gu, dL, cd, bi, ce, cf, bj, gv, gw, gx, J, gy, dM int32
	var dN, gz, dO, gA, cg, dP, gB, dQ, ch, dR, gC, gD, bk, bl, aM, bm int32
	var ci, gE, dS, gF, gG, aN, gH, dT, av, bn, bo, cj, ck, dU, bp, bq int32
	var br, bs, gI, aO, cl, cm, dV, dW, dX, dY, dZ, d0, A, cn, D, co int32
	var cp, cq, K, L, N, O, gJ, d1, ae, d2, E, cr, gK, d3, gL, bt int32
	var d4, d5, d6, gM, af, aP, gN, gO, bu, bv, gP, ag, gQ, gR, gS, gT int32
	var gU, P, gV, gW, gX, gY, gZ, g0, g1, g2, g3, aQ, bw, cs, aR, d7 int32
	var d8, d9, ea, eb, g4, g5, g6, g7, g8, g9, ha, bx, hb, hc, ct, ec int32
	var hd, cu, he, ed, cv, cw, by, cx, cy, hf, ee, ef, hg, hh, X, hi int32
	var hj, bz, hk, hl, eg, hm, hn, ho, hp, hq, hr, hs, cz, cA, cB, ht int32
	var hu, hv, hw, hx, hy, Q, hz, hA, hB, hC, hD, bA, bB, hE, eh, hF int32
	var cC, cD, ei, ej, ah, aS, ai, aw, ax, aT, ay, az, aA, aB, hG, hH int32
	var bC, bD, hI, aj, hJ, hK, hL, hM, hN, R, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, aU, bE, cE, aV, ek, el, em, en, eo, hX, hY, hZ, h0 int32
	var h1, h2, h3, bF, h4, h5, cF, ep, h6, cG, h7, eq, cH, cI, bG, cJ int32
	var cK, h8, er, es, h9, ia, Y, ib, ic, bH, id, ie, et, ig, ih, ii int32
	var ij, ik, il, im, cL, cM, cN, in, io, ip, iq, ir, is, S, it, iu int32
	var iv, iw, ix, T, ak, F, cO, aW, cP, cQ, bI, bJ, aC, iy, eu, iz int32
	var iA, bK, bL, bM, iB, ev, iC, iD, aX, iE, ew, ex, ey, iF, iG, al int32
	var ez, aD, eA, iH, am, iI, iJ, eB, eC, aE, iK, aF, eD, iL, eE, iM int32
	var eF, cR, an, ao, ap, aq, cS, cT, aG, bN, aY, bO, iN, eG, iO, iP int32
	var aH, iQ, eH, cU, eI, iR, iS, bP, bQ, aZ, cV, iT, eJ, iU, iV, a0 int32
	var iW, eK, g, x, v, a1, a2, a3, a4, a5, ar, U, iX, bR, iY, iZ int32
	var i0, h, i1, eL, eM, i2, eN, eO, eP, i3, eQ, eR, eS, eT, eU, bS int32
	var cW, bT, cX, i4, i5, i6, cY, eV, i7, eW, eX, eY, i8, i9, bU, as int32
	var bV, cZ, ja, jb, jc, Z, jd, eZ, je, e0, jf, jg, e1, c0, e2, jh int32
	var ji, e3, jj, e4, jk, bW, a6, bX, aI, a7, jl, e5, jm, jn, a8, jo int32
	var c1, jp, jq, c2, jr, e6, js, jt, e7, ju, e8, jv, e9, fa, fb, bY int32
	var c3, c4, jw, jx, jy, aa, jz, fc, fd, jA, fe, jB, c5, ff, jC, fg int32
	var c6, fh, jD, jE, c7, c8, bZ, c9, fi, jF, fj, jG, jH, b0, jI, fk int32
	var ab, jJ, i, j, k, l, n, o, p, q, r, s, t, jK, jL, jM int32
	var jN, jO, jP, z, jQ, jR, jS int32
	var fl, fm int64
	G = 0
	fn = m.G1
	if fn == 2 {
		goto r
	}
	c = l0
	u = l1
	e = l2
	aJ = l3
	da = G
	db = G
	a9 = G
	V = G
	W = G
	B = G
	dc = G
	C = G
s:
	fE = m.G1
	if fE == 2 {
		goto t
	}
	d = G
u:
	fL = m.G1
	if fL == 0 {
		goto v
	}
	w = da
	b1 = db
	H = dc
w:
	fO = m.G1
	if fO == 0 {
		goto x
	}
	bd = w
	b6 = b1
	b7 = a9
y:
	fV = m.G1
	dn = 0
	if base.B2i32(fV == dn)|base.B2i32(d == dn) != 0 {
		goto z
	}
	f = b6
A:
	fY = m.G1
	if fY == 0 {
		goto B
	}
	be = bd
	ac = b7
	bf = V
	b9 = W
C:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	I = be
E:
	f8 = m.G1
	if f8 == 0 {
		goto F
	}
	at = ac
	aK = bf
	cb = b9
G:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	bg = I
	bh = cb
	ad = B
	au = C
K:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	aL = bg
M:
	gm = m.G1
	if gm == 0 {
		goto N
	}
	bi = aL
	ce = at
	cf = aK
	bj = bh
O:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	J = bi
Q:
	gy = m.G1
	if gy == 0 {
		goto R
	}
	bk = u
	bl = e
	aM = f
	bm = ce
	ci = cf
S:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	aN = c
U:
	gH = m.G1
	if gH == 0 {
		goto V
	}
	av = aN
	bn = bk
	bo = bl
	cj = J
	ck = aM
	dU = bm
	bp = ci
	bq = bj
	br = ad
	bs = au
W:
	gI = m.G1
	if gI == 0 {
		goto X
	}
	dY = cj
	dZ = ck
	d0 = dU
Y:
	A = av
	cn = bn
	D = bo
	co = dY
	cp = dZ
	cq = d0
	K = bp
	L = bq
	N = br
	O = bs
l:
	gJ = m.G1
	if gJ != 0 {
		goto Z
	}
	d1 = A
aa:
	ae = cn
	d2 = co
	E = d1
	cr = cq
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto ac
	}
	af = d2
	aP = cr
ad:
	gN = m.G1
	if gN == 0 {
		goto ae
	}
	bu = ae
	bv = aP
af:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
ah:
	hD = m.G1
	if hD == 0 {
		ab = bv
		goto b
	}
	bA = bu
	bB = bv
ai:
	hE = m.G1
	if hE == 0 {
		goto aj
	}
	ei = af
	ej = E
ak:
	ah = A
	aS = bA
	ai = D
	aw = ei
	ax = ej
	aT = bB
	ay = K
	az = L
	aA = N
	aB = O
d:
	hG = m.G1
	if hG == 0 {
		goto al
	}
	bC = aS
	bD = aT
am:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
ao:
	ix = m.G1
	if ix == 0 {
		ab = bD
		goto b
	}
	T = ah
	ak = bC
	F = ai
	cO = aw
	aW = ax
	cP = bD
	cQ = ay
	bI = az
	bJ = aA
	aC = aB
m:
	iy = m.G1
	if iy == 0 {
		goto ap
	}
	bK = cO
	bL = cP
	bM = cQ
aq:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	aX = bK
as:
	iE = m.G1
	if iE == 0 {
		goto at
	}
	cS = aX
	cT = aW
	aG = bL
	bN = bM
	aY = bI
	bO = bJ
au:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	aH = cS
aw:
	iQ = m.G1
	if iQ == 0 {
		goto ax
	}
	bP = ak
	bQ = F
	aZ = cT
	cV = bN
ay:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
	a0 = T
aA:
	iW = m.G1
	if iW == 0 {
		goto aB
	}
	g = a0
	x = bP
	v = bQ
	a1 = aH
	a2 = aZ
	a3 = aG
	a4 = cV
	a5 = aY
	ar = bO
	U = aC
e:
	iX = m.G1
	if iX != 0 {
		goto aC
	}
	bR = a1 + 44
aD:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(d == 11) != 0 {
		goto aE
	}
	h = a2
aF:
	i1 = m.G1
	if i1 == 0 {
		goto aG
	}
	bS = bR
	cW = a3
	bT = a4
	cX = a5
aH:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	i6 = m.G1
	if i6 == 0 {
		goto aK
	}
	bU = bS
	as = cW
	bV = bT
	cZ = cX
aL:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	Z = bU
aN:
	jd = m.G1
	if jd == 0 {
		goto aO
	}
	bW = Z
	a6 = as
	bX = bV
	aI = cZ
	a7 = ar
aP:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	a8 = bW
aR:
	jo = m.G1
	if jo == 0 {
		goto aS
	}
	bY = a8
	c3 = a6
	c4 = bX
aT:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	aa = bY
aV:
	jz = m.G1
	if jz == 0 {
		goto aW
	}
	c7 = x
	c8 = v
	bZ = h
	c9 = c3
	fi = c4
aX:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 16) != 0 {
		goto aY
	}
	b0 = g
aZ:
	jI = m.G1
	if jI == 0 {
		goto a0
	}
a1:
	ab = c9
b:
	jJ = m.G1
	if jJ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 48
	fr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	ft = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fs
	u = fD
	e = ft
	aJ = fu
	da = fv
	db = fw
	a9 = fx
	V = fy
	W = fz
	B = fA
	dc = fB
	C = fC
	goto s
a:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = t
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = s
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 48
	m.StepsLeft = b
	return 0
t:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	d = fK
	goto u
v:
	fM = m.G0
	dd = fM - 48
	m.G0 = dd
	de = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fN = *(*int32)(unsafe.Add(a, uint32(de+24)))
	w = de
	b1 = base.B2i32(fN == 0)
	H = dd
	goto w
x:
	if b1 != 0 {
		bb = a9
		goto n
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fP = base.B2i32(df != 1)
	if df != 1 {
		b4 = fP
		b5 = a9
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w+36)))
	fQ = base.B2i32(ba == 0)
	if ba == 0 {
		b4 = ba
		b5 = fQ
		goto o
	}
	b2 = ba
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dg != 0 {
		bb = dg
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	dh = 0
	di = base.B2i32(b3 == dh)
	if di == dh {
		b2 = b3
		goto a3
	}
	b4 = b3
	b5 = di
o:
	bd = w + 44
	b6 = b4
	b7 = b5
	goto y
n:
	fR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(fR+84))))
	fS = base.B2i32(dj&31 == 6)
	if dj&31 == 6 {
		A = c
		cn = u
		D = e
		co = w
		cp = fS
		cq = bb
		K = V
		L = W
		N = B
		O = C
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fT = base.B2i32(dk == 0)
	if dk == 0 {
		A = c
		cn = u
		D = e
		co = w
		cp = fT
		cq = bb
		K = V
		L = W
		N = B
		O = C
		goto l
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(w+56))))
	fU = base.B2i32(dl != 1)
	if dl != 1 {
		g = c
		x = u
		v = e
		a1 = w
		a2 = fU
		a3 = bb
		a4 = V
		a5 = W
		ar = B
		U = C
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w+36)))
	dm = base.B2i32(bc == 0)
	if bc == 0 {
		g = c
		x = u
		v = e
		a1 = w
		a2 = bc
		a3 = dm
		a4 = V
		a5 = W
		ar = B
		U = C
		goto e
	}
	av = c
	bn = u
	bo = e
	cj = w
	ck = bc
	dU = dm
	bp = V
	bq = W
	br = B
	bs = C
	goto W
z:
	m.StepsLeft = b - 1
	fW = Fn6676(m, bd, 36)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = c
		j = u
		k = e
		l = bd
		n = b6
		o = b7
		p = V
		q = W
		r = B
		s = C
		t = 0
		goto a
	}
	f = fW
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	do = 8
	b8 = c + do
	fZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	dp = fZ + 68
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq + 1
	dr = f + 32
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	f1 = f0 & 192
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(f1)
	ds = 24
	fl = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+ds))) = fl
	dt = 16
	*(*int64)(unsafe.Add(a, uint32(f+dt))) = fl
	du = 12
	*(*int32)(unsafe.Add(a, uint32(f+du))) = dq
	dv = u + du
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = f
	*(*int32)(unsafe.Add(a, uint32(f+do))) = dw
	*(*int32)(unsafe.Add(a, uint32(dw+4))) = f
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f2&dt != 0 {
		goto a4
	}
	dy = 0
	dz = ds
a5:
	f3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	be = dy + 44
	ac = f3
	bf = f4
	b9 = b8
	goto C
a4:
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	dy = dx
	dz = dx + 24
	goto a5
D:
	m.StepsLeft = b - 1
	f6 = Fn6676(m, be, 20)
	a = m.M
	b = m.StepsLeft
	dA = 1
	f7 = m.G1
	if f7 == dA {
		i = c
		j = u
		k = e
		l = be
		n = f
		o = ac
		p = bf
		q = b9
		r = B
		s = C
		t = dA
		goto a
	}
	I = f6
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(I))) = 3
	*(*int32)(unsafe.Add(a, uint32(I+16))) = bf >> 15
	*(*int32)(unsafe.Add(a, uint32(I+12))) = ac
	if ac != 0 {
		goto a6
	}
a7:
	dD = I + 8
	ca = u + 12
	dE = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	*(*int32)(unsafe.Add(a, uint32(ca))) = I
	*(*int32)(unsafe.Add(a, uint32(dE+4))) = I
	at = ca
	aK = 0
	cb = dD
	goto G
a6:
	dB = ac + 28
	f9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = f9 + 1
	dC = ac + 32
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	gb = ga | 8
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(gb)
	goto a7
H:
	m.StepsLeft = b - 1
	Fn6876(m, u, c, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		i = c
		j = u
		k = e
		l = I
		n = f
		o = at
		p = aK
		q = cb
		r = B
		s = C
		t = 2
		goto a
	}
	goto I
J:
	gf = *(*int32)(unsafe.Add(a, uint32(e+20)))
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	dF = c + 8
	gh = *(*int32)(unsafe.Add(a, uint32(dF)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+24)))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = gi
	bg = gf
	bh = gg >> 15
	ad = dF
	au = H + 32
	goto K
L:
	dG = 1
	m.StepsLeft = b - 1
	gk = Fn6675(m, c, bh, bg, 23, dG, au)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == dG {
		i = c
		j = u
		k = e
		l = bg
		n = f
		o = at
		p = aK
		q = bh
		r = ad
		s = au
		t = 3
		goto a
	}
	aL = gk
	goto M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = cc
	*(*int32)(unsafe.Add(a, uint32(at))) = aL
	*(*int32)(unsafe.Add(a, uint32(cc+4))) = aL
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if gn&16 == 0 {
		goto a8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+24)))
	dJ = gs + 28
	gt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = gt + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	gu = *(*int32)(unsafe.Add(a, uint32(ad)))
	dL = dK
	cd = gu
a9:
	bi = cd + 44
	ce = dL
	cf = cd
	bj = cc
	goto O
a8:
	gp = *(*int32)(unsafe.Add(a, 24))
	dH = gp + 28
	gq = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = gq + 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	dL = dI
	cd = aK
	goto a9
P:
	m.StepsLeft = b - 1
	gw = Fn6676(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		i = c
		j = u
		k = e
		l = bi
		n = f
		o = ce
		p = cf
		q = bj
		r = ad
		s = au
		t = 4
		goto a
	}
	J = gw
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(J))) = 3
	*(*int32)(unsafe.Add(a, uint32(J+16))) = -1
	dM = 12
	*(*int32)(unsafe.Add(a, uint32(J+dM))) = f
	dN = f + 32
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = 8
	gA = gz | dO
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(gA)
	cg = 1
	dP = f + 28
	gB = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gB + cg
	dQ = J + dO
	ch = u + dM
	dR = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	*(*int32)(unsafe.Add(a, uint32(ch))) = J
	*(*int32)(unsafe.Add(a, uint32(dR+4))) = J
	if aJ != 0 {
		ab = cg
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	gD = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bk = gC >> 15
	bl = gD
	aM = ch
	bm = cg
	ci = dQ
	goto S
T:
	dS = 0
	m.StepsLeft = b - 1
	gF = Fn6672(m, c, bk, bl, 14, dS, dS)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = c
		j = bk
		k = bl
		l = J
		n = aM
		o = bm
		p = ci
		q = bj
		r = ad
		s = au
		t = 5
		goto a
	}
	aN = gF
	goto U
V:
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = dT
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	*(*int32)(unsafe.Add(a, uint32(dT+4))) = aN
	ab = bm
	goto b
X:
	aO = ck
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cl == 0 {
		goto bb
	}
	dX = base.B2i32(av == 0)
	if av == 0 {
		ah = av
		aS = bn
		ai = bo
		aw = dX
		ax = aO
		aT = cl
		ay = bp
		az = bq
		aA = br
		aB = bs
		goto d
	}
	dY = dX
	dZ = aO
	d0 = cl
	goto Y
bb:
	cm = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	dV = 0
	dW = base.B2i32(cm == dV)
	if dW == dV {
		aO = cm
		goto ba
	}
	g = av
	x = bn
	v = bo
	a1 = cj
	a2 = cm
	a3 = dW
	a4 = bp
	a5 = bq
	ar = br
	U = bs
	goto e
Z:
	d1 = cp
	goto aa
ac:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	gL = base.B2i32(d3&16 == 0)
	if d3&16 == 0 {
		ah = A
		aS = ae
		ai = D
		aw = gL
		ax = E
		aT = cr
		ay = K
		az = L
		aA = N
		aB = O
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E+8)))
	d4 = base.B2i32(bt == 0)
	if bt == 0 {
		ah = A
		aS = ae
		ai = D
		aw = bt
		ax = E
		aT = d4
		ay = K
		az = L
		aA = N
		aB = O
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bt+24)))
	if d5 != 0 {
		T = A
		ak = ae
		F = D
		cO = d5
		aW = E
		cP = d4
		cQ = K
		bI = L
		bJ = N
		aC = O
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(d6+84))))
	af = d6
	aP = gM&31 - 2
	goto ad
ae:
	switch aP {
	case 0:
		T = A
		ak = ae
		F = D
		cO = af
		aW = E
		cP = aP
		cQ = K
		bI = L
		bJ = N
		aC = O
		goto m
	default:
		bA = ae
		bB = aP
		goto ai
	case 4:
	}
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = gO >> 15
	bv = 0
	goto af
ag:
	ag = 0
	gQ = m.G1
	if gQ == 2 {
		goto bc
	}
	aQ = A
	bw = bu
	cs = 16837930
	aR = ag
	d7 = ag
	d8 = ag
	d9 = ag
	ea = ag
	eb = ag
bd:
	g4 = m.G1
	if g4 == 2 {
		goto be
	}
	bx = ag
bf:
	hb = m.G1
	if hb == 0 {
		goto bg
	}
	cv = d7
	cw = d8
	by = d9
	cx = ea
	cy = eb
bh:
	hf = m.G1
	ee = 0
	if base.B2i32(hf == ee)|base.B2i32(bx == ee) != 0 {
		goto bi
	}
	X = aR
bj:
	hi = m.G1
	if hi == 0 {
		goto bk
	}
	bz = bw
bl:
	hk = m.G1
	if hk == 0 {
		goto bm
	}
bn:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(bx == 1) != 0 {
		goto bo
	}
f:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bx == 2) != 0 {
		goto bp
	}
bq:
	hp = m.G1
	if hp == 0 {
		goto g
	}
br:
	hq = m.G1
	if hq == 0 {
		goto bs
	}
g:
	hs = m.G1
	if hs == 0 {
		goto bt
	}
p:
	hC = m.G1
	if hC == 1 {
		i = A
		j = bu
		k = D
		l = af
		n = E
		o = bv
		p = K
		q = L
		r = N
		s = O
		t = 6
		goto a
	}
	goto ah
bc:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 36
	gU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(P)))
	gW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(P)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aQ = gV
	bw = g3
	cs = gW
	aR = gX
	d7 = gY
	d8 = gZ
	d9 = g0
	ea = g1
	eb = g2
	goto bd
h:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = cB
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = cy
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 36
	goto p
be:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bx = ha
	goto bf
bg:
	hc = m.G0
	ct = hc - 16
	m.G0 = ct
	ec = aQ + 8
	hd = *(*int32)(unsafe.Add(a, uint32(ec)))
	cu = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.StepsLeft = b - 1
	he = Fn7048(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = aR
	if cu != 6 {
		goto bu
	}
	ed = 0
bv:
	cv = cu
	cw = ct
	by = ec
	cx = ed
	cy = he
	goto bh
bu:
	ed = cu
	goto bv
bi:
	ef = 0
	m.StepsLeft = b - 1
	hg = Fn4978(m, cx, cy, bw, -1, ef, cs, aR)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cz = bw
		cA = aR
		cB = ef
		goto h
	}
	X = hg
	goto bj
bk:
	switch cv {
	case 0:
		goto br
	default:
		goto g
	case 2:
	}
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = X
	bz = base.B2i32(X == 0)
	goto bl
bm:
	if bz != 0 {
		goto f
	}
	if X&3 != 0 {
		goto f
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5546(m, aQ, X)
	a = m.M
	b = m.StepsLeft
	eg = 1
	hm = m.G1
	if hm == eg {
		cz = bz
		cA = X
		cB = eg
		goto h
	}
	goto f
bp:
	m.StepsLeft = b - 1
	Fn5208(m, X)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		cz = bz
		cA = X
		cB = 2
		goto h
	}
	goto bq
bs:
	hr = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 6
	goto g
bt:
	m.G0 = cw + 16
	goto p
aj:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(af+86))))
	hF = base.B2i32(eh&32 == 0)
	if eh&32 == 0 {
		ah = A
		aS = bA
		ai = D
		aw = af
		ax = hF
		aT = bB
		ay = K
		az = L
		aA = N
		aB = O
		goto d
	}
	cC = af + 104
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD != 0 {
		ae = bA
		d2 = cC
		E = cD
		cr = bB
		goto ab
	}
	ei = cC
	ej = cD
	goto ak
al:
	hH = *(*int32)(unsafe.Add(a, uint32(ai)))
	bC = hH >> 15
	bD = 0
	goto am
an:
	aj = 0
	hJ = m.G1
	if hJ == 2 {
		goto bw
	}
	aU = ah
	bE = bC
	cE = 16837963
	aV = aj
	ek = aj
	el = aj
	em = aj
	en = aj
	eo = aj
bx:
	hX = m.G1
	if hX == 2 {
		goto by
	}
	bF = aj
bz:
	h4 = m.G1
	if h4 == 0 {
		goto bA
	}
	cH = ek
	cI = el
	bG = em
	cJ = en
	cK = eo
bB:
	h8 = m.G1
	er = 0
	if base.B2i32(h8 == er)|base.B2i32(bF == er) != 0 {
		goto bC
	}
	Y = aV
bD:
	ib = m.G1
	if ib == 0 {
		goto bE
	}
	bH = bE
bF:
	id = m.G1
	if id == 0 {
		goto bG
	}
bH:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(bF == 1) != 0 {
		goto bI
	}
i:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(bF == 2) != 0 {
		goto bJ
	}
bK:
	ij = m.G1
	if ij == 0 {
		goto j
	}
bL:
	ik = m.G1
	if ik == 0 {
		goto bM
	}
j:
	im = m.G1
	if im == 0 {
		goto bN
	}
q:
	iw = m.G1
	if iw == 1 {
		i = ah
		j = bC
		k = ai
		l = aw
		n = ax
		o = bD
		p = ay
		q = az
		r = aA
		s = aB
		t = 7
		goto a
	}
	goto ao
bw:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 36
	hN = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(R)))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hV = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = hO
	bE = hW
	cE = hP
	aV = hQ
	ek = hR
	el = hS
	em = hT
	en = hU
	eo = hV
	goto bx
k:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = cN
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = cI
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = cJ
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = cK
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 36
	goto q
by:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bF = h3
	goto bz
bA:
	h5 = m.G0
	cF = h5 - 16
	m.G0 = cF
	ep = aU + 8
	h6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	cG = *(*int32)(unsafe.Add(a, uint32(h6)))
	m.StepsLeft = b - 1
	h7 = Fn7048(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = aV
	if cG != 6 {
		goto bO
	}
	eq = 0
bP:
	cH = cG
	cI = cF
	bG = ep
	cJ = eq
	cK = h7
	goto bB
bO:
	eq = cG
	goto bP
bC:
	es = 0
	m.StepsLeft = b - 1
	h9 = Fn4978(m, cJ, cK, bE, -1, es, cE, aV)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		cL = bE
		cM = aV
		cN = es
		goto k
	}
	Y = h9
	goto bD
bE:
	switch cH {
	case 0:
		goto bL
	default:
		goto j
	case 2:
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = Y
	bH = base.B2i32(Y == 0)
	goto bF
bG:
	if bH != 0 {
		goto i
	}
	if Y&3 != 0 {
		goto i
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5546(m, aU, Y)
	a = m.M
	b = m.StepsLeft
	et = 1
	ig = m.G1
	if ig == et {
		cL = bH
		cM = Y
		cN = et
		goto k
	}
	goto i
bJ:
	m.StepsLeft = b - 1
	Fn5208(m, Y)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		cL = bH
		cM = Y
		cN = 2
		goto k
	}
	goto bK
bM:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 6
	goto j
bN:
	m.G0 = cI + 16
	goto q
ap:
	eu = F + 20
	iz = *(*int32)(unsafe.Add(a, uint32(eu)))
	iA = *(*int32)(unsafe.Add(a, uint32(F)))
	bK = iA >> 15
	bL = eu
	bM = iz
	goto aq
ar:
	ev = 0
	m.StepsLeft = b - 1
	iC = Fn6672(m, T, bK, bM, 14, ev, ev)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		i = T
		j = ak
		k = F
		l = bK
		n = aW
		o = bL
		p = bM
		q = bI
		r = bJ
		s = aC
		t = 8
		goto a
	}
	aX = iC
	goto as
at:
	ew = aX + 8
	ex = ak + 12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey
	*(*int32)(unsafe.Add(a, uint32(ex))) = aX
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = aX
	iF = *(*int32)(unsafe.Add(a, uint32(F)))
	iG = *(*int32)(unsafe.Add(a, uint32(bL)))
	al = aW
	ez = ew
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 11
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	iH = base.B2i32(eA&16 == 0)
	if eA&16 == 0 {
		an = iH
		ao = al
		ap = aD
		aq = ez
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	iI = base.B2i32(am == 0)
	if am == 0 {
		an = am
		ao = al
		ap = aD
		aq = iI
		goto c
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(am+16)))
	eB = 0
	eC = base.B2i32(iJ == eB)
	if eC == eB {
		goto bR
	}
	aE = *(*int32)(unsafe.Add(a, uint32(al+4)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aE+84))))
	aF = iK&31 - 1
	switch aF {
	case 0, 5:
		an = am
		ao = aE
		ap = aD
		aq = aF
		goto c
	case 1:
		goto bS
	default:
	}
bT:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aE+86))))
	iM = base.B2i32(eE&32 == 0)
	if eE&32 == 0 {
		an = iM
		ao = aE
		ap = aD
		aq = aF
		goto c
	}
	eF = aE + 104
	cR = *(*int32)(unsafe.Add(a, uint32(eF)))
	if cR != 0 {
		al = cR
		ez = aF
		goto bQ
	}
	an = eF
	ao = cR
	ap = aD
	aq = aF
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	cS = an
	cT = ao
	aG = 1
	bN = iF >> 15
	aY = iG
	bO = aq
	goto au
bR:
	an = am
	ao = al
	ap = 65547
	aq = eC
	goto c
bS:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(am+57))))
	iL = base.B2i32(eD != 1)
	if eD != 1 {
		an = iL
		ao = aE
		ap = aD
		aq = aF
		goto c
	}
	goto bT
av:
	eG = 1
	m.StepsLeft = b - 1
	iO = Fn6675(m, T, bN, aY, 81, eG, H)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == eG {
		i = T
		j = ak
		k = F
		l = cS
		n = cT
		o = aG
		p = bN
		q = aY
		r = bO
		s = aC
		t = 9
		goto a
	}
	aH = iO
	goto aw
ax:
	eH = aH + 8
	cU = ak + 12
	eI = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	*(*int32)(unsafe.Add(a, uint32(cU))) = aH
	*(*int32)(unsafe.Add(a, uint32(eI+4))) = aH
	if aJ == 0 {
		ab = aG
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	iS = *(*int32)(unsafe.Add(a, uint32(F+20)))
	bP = iR >> 15
	bQ = iS
	aZ = cU
	cV = eH
	goto ay
az:
	eJ = 0
	m.StepsLeft = b - 1
	iU = Fn6672(m, T, bP, bQ, 9, eJ, eJ)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = T
		j = bP
		k = bQ
		l = aH
		n = aZ
		o = aG
		p = cV
		q = aY
		r = bO
		s = aC
		t = 10
		goto a
	}
	a0 = iU
	goto aA
aB:
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = eK
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(eK+4))) = a0
	ab = aG
	goto b
aC:
	bR = a1
	goto aD
aE:
	m.StepsLeft = b - 1
	iZ = Fn6676(m, bR, 36)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		i = g
		j = x
		k = v
		l = bR
		n = a2
		o = a3
		p = a4
		q = a5
		r = ar
		s = U
		t = 11
		goto a
	}
	h = iZ
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	eL = 8
	eM = g + eL
	i2 = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = i2 + 68
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO + 1
	eP = h + 32
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	eQ = i3 & 192
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(eQ)
	fm = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = fm
	*(*int64)(unsafe.Add(a, uint32(h+16))) = fm
	eR = 12
	*(*int32)(unsafe.Add(a, uint32(h+eR))) = eO
	eS = x + eR
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = h
	eU = h + eL
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT
	*(*int32)(unsafe.Add(a, uint32(eT+4))) = h
	bS = 0
	cW = eU
	bT = eM
	cX = eQ
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6876(m, x, g, 0)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		i = g
		j = x
		k = v
		l = bS
		n = h
		o = cW
		p = bT
		q = cX
		r = ar
		s = U
		t = 12
		goto a
	}
	goto aJ
aK:
	cY = 16
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	i7 = base.B2i32(eV&cY == 0)
	if eV&cY == 0 {
		goto bU
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bT)))
	eX = eW
	eY = eW + 16
bV:
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	i9 = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = eX + 44
	as = i8
	bV = i9
	cZ = i7
	goto aL
bU:
	eX = bS
	eY = cY
	goto bV
aM:
	m.StepsLeft = b - 1
	jb = Fn6676(m, bU, 20)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		i = g
		j = x
		k = v
		l = bU
		n = h
		o = as
		p = bV
		q = cZ
		r = ar
		s = U
		t = 13
		goto a
	}
	Z = jb
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 3
	*(*int32)(unsafe.Add(a, uint32(Z+16))) = bV >> 15
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = as
	if as != 0 {
		goto bW
	}
bX:
	e1 = 8
	c0 = x + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(Z+e1))) = e2
	*(*int32)(unsafe.Add(a, uint32(c0))) = Z
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = Z
	jh = *(*int32)(unsafe.Add(a, uint32(v+20)))
	ji = *(*int32)(unsafe.Add(a, uint32(v)))
	e3 = g + e1
	jj = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = 16
	jk = *(*int32)(unsafe.Add(a, uint32(jj+e4)))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = jk
	bW = jh
	a6 = c0
	bX = ji >> 15
	aI = e3
	a7 = H + e4
	goto aP
bW:
	eZ = as + 28
	je = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = je + 1
	e0 = as + 32
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	jg = jf | 8
	*(*uint8)(unsafe.Add(a, uint32(e0))) = uint8(jg)
	goto bX
aQ:
	e5 = 1
	m.StepsLeft = b - 1
	jm = Fn6675(m, g, bX, bW, 23, e5, a7)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == e5 {
		i = g
		j = x
		k = v
		l = bW
		n = h
		o = a6
		p = bX
		q = aI
		r = a7
		s = U
		t = 14
		goto a
	}
	a8 = jm
	goto aR
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = c1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	*(*int32)(unsafe.Add(a, uint32(c1+4))) = a8
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if jp&16 == 0 {
		goto bY
	}
	js = *(*int32)(unsafe.Add(a, uint32(aI)))
	jt = *(*int32)(unsafe.Add(a, uint32(js+16)))
	e7 = jt + 28
	ju = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = ju + 1
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	jv = *(*int32)(unsafe.Add(a, uint32(aI)))
	e9 = e8
	fa = c1
	fb = jv
bZ:
	bY = fb + 44
	c3 = e9
	c4 = fa
	goto aT
bY:
	jq = *(*int32)(unsafe.Add(a, 16))
	c2 = jq + 28
	jr = *(*int32)(unsafe.Add(a, uint32(c2)))
	e6 = jr + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = e6
	e9 = c2
	fa = e6
	fb = 0
	goto bZ
aU:
	m.StepsLeft = b - 1
	jx = Fn6676(m, bY, 20)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		i = g
		j = x
		k = v
		l = bY
		n = h
		o = c3
		p = c4
		q = aI
		r = a7
		s = U
		t = 15
		goto a
	}
	aa = jx
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 3
	*(*int32)(unsafe.Add(a, uint32(aa+16))) = -1
	fc = 12
	*(*int32)(unsafe.Add(a, uint32(aa+fc))) = h
	fd = h + 32
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	fe = 8
	jB = jA | fe
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(jB)
	c5 = 1
	ff = h + 28
	jC = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = jC + c5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	c6 = x + fc
	fh = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aa+fe))) = fh
	*(*int32)(unsafe.Add(a, uint32(c6))) = aa
	*(*int32)(unsafe.Add(a, uint32(fh+4))) = aa
	if aJ != 0 {
		ab = c5
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(v)))
	jE = *(*int32)(unsafe.Add(a, uint32(v+20)))
	c7 = jD >> 15
	c8 = jE
	bZ = c6
	c9 = c5
	fi = fg
	goto aX
aY:
	fj = 0
	m.StepsLeft = b - 1
	jG = Fn6672(m, g, c7, c8, 14, fj, fj)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		i = g
		j = c7
		k = c8
		l = aa
		n = bZ
		o = c9
		p = fi
		q = aI
		r = a7
		s = U
		t = 16
		goto a
	}
	b0 = jG
	goto aZ
a0:
	fk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = fk
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	*(*int32)(unsafe.Add(a, uint32(fk+4))) = b0
	goto a1
a2:
	m.G0 = H + 48
	m.StepsLeft = b
	return ab
}
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, hi, hj, hk, hl, hm, F, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, c, cM, eu, aL, ev, aM, aN, ew, z, G, v, hy, hz, hA int32
	var hB, hC, hD, hE, d, hF, hG, ex, ey, ez, bi, bj, r, hH, hI, bk int32
	var hJ, eA, cN, hK, eB, eC, hL, hM, eD, hN, aO, hO, eE, hP, bl, S int32
	var hQ, hR, eF, eG, eH, cO, cP, cQ, bm, hS, cR, hT, hU, bn, hV, hW int32
	var eI, eJ, Q, hX, eK, eL, aa, bo, an, hY, ao, eM, hZ, h0, eN, aP int32
	var ah, ab, h1, eO, eP, eQ, ap, h2, h3, aQ, aR, aS, bp, bq, h4, cS int32
	var h5, h6, h7, h8, h9, aT, ia, ib, ic, id, ie, br, bs, bt, aU, eR int32
	var ig, ih, ii, ij, ik, il, im, cT, in, io, eS, ip, iq, aq, eT, ir int32
	var is, eU, eV, it, iu, cU, iv, iw, ix, cV, cW, cX, iy, cY, iz, iA int32
	var iB, eW, eX, eY, eZ, e0, iC, iD, iE, iF, iG, iH, aV, iI, iJ, iK int32
	var iL, iM, ar, e1, p, cZ, A, iN, e2, iO, bu, bv, iP, e3, c0, iQ int32
	var e4, iR, iS, c1, iT, aW, iU, e5, iV, bw, bx, iW, by, iX, iY, iZ int32
	var i0, i1, i2, c2, i3, i4, i5, bz, c3, c4, i6, i7, i8, i9, ja, jb int32
	var jc, jd, e6, e7, je, jf, e8, jg, jh, ji, jj, jk, jl, jm, c5, jn int32
	var jo, jp, e9, jq, c6, jr, fa, fb, js, jt, fc, ju, H, bA, bB, w int32
	var jv, jw, jx, ai, jy, jz, aj, bC, jA, jB, bD, jC, ak, jD, jE, jF int32
	var jG, jH, T, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, I, aX, c7, bE int32
	var c8, fd, fe, ff, c9, jR, jS, jT, jU, jV, jW, jX, da, jY, jZ, fg int32
	var j0, j1, j2, fh, fi, j3, j4, bF, bG, db, dc, j5, fj, j6, j7, fk int32
	var j8, fl, j9, ka, fm, kb, kc, kd, bH, dd, de, df, ke, kf, fn, kg int32
	var fo, kh, fp, fq, fr, fs, ft, ki, kj, kk, kl, km, kn, U, ko, kp int32
	var kq, kr, ks, V, kt, ku, kv, as, at, kw, kx, ky, dg, kz, dh, kA int32
	var aY, fu, kB, fv, kC, kD, aZ, bI, B, C, kE, kF, kG, bJ, kH, a0 int32
	var di, fw, dj, bK, kI, fx, kJ, fy, kK, R, bL, bM, bN, ac, kL, kM int32
	var kN, bO, kO, bP, kP, fz, dk, dl, dm, dn, kQ, a1, fA, kR, fB, kS int32
	var kT, ad, bQ, bR, al, kU, kV, kW, do, kX, bS, kY, kZ, k0, k1, bT int32
	var bU, k2, k3, k4, a2, k5, fC, fD, dp, dq, dr, ds, k6, k7, k8, bV int32
	var k9, am, la, lb, lc, ld, le, W, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, J, a3, dt, bW, du, fE, fF, fG, dv, lo, lp, lq, lr, ls, lt int32
	var lu, dw, lv, lw, fH, lx, ly, lz, fI, fJ, lA, lB, bX, bY, dx, dy int32
	var lC, fK, lD, lE, fL, lF, fM, lG, lH, fN, lI, lJ, lK, bZ, dz, dA int32
	var dB, lL, lM, fO, lN, fP, lO, fQ, fR, fS, fT, fU, lP, lQ, lR, lS int32
	var lT, lU, X, lV, lW, lX, lY, lZ, dC, b0, dD, a4, a5, l2, l3, fV int32
	var l4, fW, a6, b1, b2, a7, l5, dE, l6, l7, l8, l9, ma, a8, mb, mc int32
	var md, me, mf, b3, b4, b5, a9, fX, mg, mh, mi, mj, mk, ml, mm, dF int32
	var mn, mo, fY, mp, mq, au, fZ, mr, ms, f0, f1, mt, mu, dG, mv, mw int32
	var mx, dH, dI, dJ, my, dK, mz, mA, mB, f2, f3, f4, f5, f6, mC, mD int32
	var mE, mF, mG, mH, ba, mI, mJ, mK, mL, mM, b6, x, av, D, s, t int32
	var y, u, mN, b7, mO, f7, mP, aw, b8, mQ, f8, ax, E, mR, f9, mS int32
	var dL, mT, mU, mV, mW, mX, b9, mY, mZ, m0, m1, K, ca, ga, gb, m2 int32
	var m3, m4, m5, m6, m7, m8, gc, m9, gd, na, cb, dM, nb, nc, ge, nd int32
	var cc, ne, gf, nf, ng, gg, nh, ni, gh, cd, gi, nj, dN, gj, nk, nl int32
	var gk, ce, nm, nn, no, np, nq, nr, ns, cf, nt, nu, nv, dO, nw, gl int32
	var nx, ny, bb, nz, nA, nB, nC, cg, nD, gm, bc, nE, dP, nF, nG, nH int32
	var nI, nJ, ch, nK, nL, nM, nN, L, ci, gn, gp, nO, nP, nQ, nR, nS int32
	var nT, nU, gq, nV, gr, nW, cj, dQ, nX, nY, gs, nZ, ck, n0, gt, n1 int32
	var n2, gu, n3, n4, gv, cl, gw, n5, dR, gx, n6, n7, gy, cm, n8, n9 int32
	var oa, ob, oc, od, oe, cn, of, og, oh, dS, oi, dT, oj, ok, ol, co int32
	var om, on, cp, ay, az, oo, cq, op, oq, or, aA, os, dU, ot, ou, ov int32
	var ow, ox, dV, oy, oz, oA, bd, gz, gA, oB, oC, oD, oE, oF, oG, oH int32
	var gB, oI, dW, gC, gD, oJ, oK, gE, gF, dX, gG, cr, dY, oL, gH, oM int32
	var cs, dZ, oN, gI, gJ, oO, oP, gK, oQ, oR, oS, oT, oU, oV, oW, d0 int32
	var oX, oY, oZ, o0, o1, d1, d2, d3, o2, o3, o4, ct, o5, o6, gL, cu int32
	var cv, cw, ae, o7, gM, gN, gO, o8, o9, pa, pb, pc, cx, cy, d4, cz int32
	var pd, pe, pf, cA, pg, ph, pi, pj, pk, pl, aB, cB, be, bf, bg, pm int32
	var pn, po, q, pp, d5, d6, pq, gP, pr, ps, cC, d7, d8, pt, pu, cD int32
	var pv, pw, px, gQ, gR, py, d9, gS, ea, eb, ec, ed, ee, ef, eg, pz int32
	var cE, pA, af, pB, pC, pD, pE, pF, Y, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, pO, N, bh, eh, cF, ei, gT, gU, gV, ej, pP, pQ, pR, pS, pT int32
	var pU, pV, ek, pW, pX, gW, pY, pZ, p0, gX, gY, p1, p2, cG, cH, el int32
	var em, p3, gZ, p4, p5, g0, p6, g1, p7, p8, g2, p9, qa, qb, cI, en int32
	var eo, ep, qc, qd, g3, qe, g4, qf, g5, g6, g7, g8, g9, qg, qh, qi int32
	var qj, qk, ql, Z, qm, qn, qo, qp, qq, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, qr, ha, hb, qs, hc, eq, cJ, qt, hd, qu, cK, qv, cL, er int32
	var es, he, qw, qx, et, qy, hf, qz, qA, qB, hg, ag, qC, e, f, g int32
	var h, i, j, k, l, n, o, qD, qE, qF, qG, qH, qI, O, qJ, qK int32
	var qL int32
	var hh int64
	_, _, _ = iz, mz, qz
	P = 0
	hi = m.G1
	if hi == 2 {
		goto J
	}
	c = l0
	cM = l1
	eu = P
	aL = P
	ev = P
	aM = P
	aN = P
	ew = P
	z = P
	G = P
	v = P
K:
	hy = m.G1
	if hy == 2 {
		goto L
	}
	d = P
M:
	hF = m.G1
	if hF == 0 {
		goto N
	}
	bi = eu
	bj = ev
	r = ew
O:
	hH = m.G1
	if hH == 0 {
		goto P
	}
	bk = cM
Q:
	hJ = m.G1
	if bk != 0 {
		goto R
	}
	eA = 1
S:
	cN = 0
	hK = m.G1
	if base.B2i32(hK == cN)|base.B2i32(d == cN) != 0 {
		goto T
	}
	eB = cN
U:
	if eB != 0 {
		goto V
	}
	eD = bk
W:
	hN = m.G1
	if hN == 0 {
		goto X
	}
	aO = eD
Y:
	hO = m.G1
	if hO == 0 {
		goto Z
	}
	bl = bi
	S = bj
aa:
	hQ = m.G1
	if hQ == 0 {
		goto ab
	}
	cQ = bl
	bm = aL
ac:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 1) != 0 {
		goto ad
	}
	bn = cQ
ae:
	hV = m.G1
	if hV != 0 {
		goto af
	}
	if bn != 0 {
		d9 = aO
		gS = bn
		ea = bm
		eb = S
		ec = aM
		ed = aN
		ee = z
		ef = G
		eg = v
		goto ag
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+40)))
	eI = hW
ah:
	eJ = bm
	Q = eI
ai:
	hX = m.G1
	if hX == 0 {
		goto aj
	}
	aa = eJ
	bo = aM
	an = aN
ak:
	hY = m.G1
	if hY == 0 {
		goto al
	}
	aQ = aO
	aR = Q
	aS = S
	bp = bo
	bq = an
am:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 2) != 0 {
		goto an
	}
ao:
	iM = m.G1
	if iM == 0 {
		aC = aQ
		aD = aR
		aE = aa
		aF = aS
		aG = bp
		aH = bq
		aI = z
		aJ = G
		aK = v
		goto d
	}
	ar = aQ
	e1 = aR
	p = aS
	cZ = bp
	A = bq
ap:
	iN = m.G1
	if iN == 0 {
		goto aq
	}
	bu = e1
	bv = aa
ar:
	iP = m.G1
	if iP == 0 {
		goto as
	}
	c0 = bu
at:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
	c1 = c0
av:
	iT = m.G1
	if iT == 0 {
		goto aw
	}
ax:
	aW = c1
ay:
	iU = m.G1
	if iU == 0 {
		goto az
	}
	bw = bv
	bx = cZ
aA:
	iW = m.G1
	if iW == 0 {
		goto aB
	}
	by = bw
aC:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 4) != 0 {
		goto aD
	}
	c6 = aW
aE:
	jr = m.G1
	if jr == 0 {
		goto aF
	}
aG:
	fa = c6
	fb = by
aH:
	js = m.G1
	if js == 0 {
		goto aI
	}
	H = fa
	bA = fb
	bB = bx
	w = G
aJ:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 5) != 0 {
		goto aK
	}
	ai = bB
aL:
	jy = m.G1
	if jy == 0 {
		goto aM
	}
	aj = bA
	bC = z
aN:
	jA = m.G1
	if jA == 0 {
		goto aO
	}
	bD = ar
aP:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 6) != 0 {
		goto aQ
	}
aR:
	ks = m.G1
	if ks == 0 {
		ag = H
		goto b
	}
	V = bD
aS:
	kt = m.G1
	if kt == 0 {
		goto aT
	}
	as = bC
	at = v
aU:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(d == 7) != 0 {
		goto aV
	}
	dg = aj
aW:
	kz = m.G1
	if kz == 0 {
		goto aX
	}
	aZ = dg
	bI = ai
	B = as
	C = at
aY:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 8) != 0 {
		goto aZ
	}
	bJ = bI
a0:
	kH = m.G1
	if kH == 0 {
		goto a1
	}
	R = V
	bL = H
	bM = aZ
	bN = bJ
	ac = A
a2:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 9) != 0 {
		goto a3
	}
	bO = bM
a4:
	kO = m.G1
	if kO != 0 {
		goto a5
	}
	bP = base.B2i32(bO <= 0)
a6:
	kP = m.G1
	if kP == 0 {
		goto a7
	}
	fz = bP
a8:
	dk = fz
	dl = bO
	dm = bN
	dn = w
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = m.G1
	if kQ == 0 {
		goto ba
	}
	ad = dk
	bQ = dl
	bR = dm
	al = dn
bb:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 10) != 0 {
		goto bc
	}
	do = bQ
bd:
	kX = m.G1
	if kX == 0 {
		goto be
	}
	bT = do
	bU = bR
bf:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 11) != 0 {
		goto bg
	}
	a2 = bT
bh:
	k5 = m.G1
	if k5 == 0 {
		goto bi
	}
	fD = bU
bj:
	dp = ad
	dq = a2
	dr = fD
	ds = al
bk:
	k6 = m.G1
	if k6 == 0 {
		goto bl
	}
	bV = R
bm:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 12) != 0 {
		goto bn
	}
bo:
	lZ = m.G1
	if lZ == 0 {
		goto bp
	}
	dC = bV
	b0 = dp
	dD = dq
	a4 = dr
	a5 = ds
n:
	l2 = m.G1
	if l2 == 0 {
		goto bq
	}
	a6 = dC
	b1 = b0
	b2 = dD
	a7 = ac
br:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 13) != 0 {
		goto bs
	}
bt:
	mM = m.G1
	if mM == 0 {
		aC = a6
		aD = b1
		aE = b2
		aF = p
		aG = a4
		aH = a7
		aI = B
		aJ = a5
		aK = C
		goto d
	}
	b6 = a6
	x = b1
	av = b2
	D = a4
	s = a7
	t = B
	y = a5
	u = C
f:
	mN = m.G1
	if mN != 0 {
		goto bu
	}
	b7 = base.B2i32(s != 92)
bv:
	mO = m.G1
	if mO == 0 {
		goto bw
	}
	aw = b7
	b8 = p
bx:
	mQ = m.G1
	if mQ == 0 {
		goto by
	}
	ax = av
	E = b8
bz:
	mR = m.G1
	if ax != 0 {
		goto bA
	}
	f9 = 1
bB:
	if f9 != 0 {
		goto bC
	}
	cg = aw
bD:
	nD = m.G1
	if nD == 0 {
		goto bE
	}
	bc = ax
bF:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(d == 16) != 0 {
		goto bG
	}
	dT = cg
bH:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 17) != 0 {
		goto bI
	}
	co = dT
bJ:
	om = m.G1
	if om == 0 {
		goto bK
	}
	cp = co
	ay = bc
	az = E
o:
	oo = m.G1
	if oo != 0 {
		goto bL
	}
	cq = cp - 2
bM:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(d == 18) != 0 {
		goto bN
	}
	aA = cq
bO:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(d == 19) != 0 {
		goto bP
	}
bQ:
	o1 = m.G1
	if o1 == 0 {
		cu = aA
		cv = ay
		cw = az
		ae = y
		goto g
	}
	d1 = aA
	d2 = ay
	d3 = az
bR:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d == 20) != 0 {
		goto bS
	}
	ct = d1
bT:
	o5 = m.G1
	if o5 == 0 {
		goto bU
	}
	gL = ct
bV:
	cu = gL
	cv = d2
	cw = d3
	ae = y
g:
	o7 = m.G1
	if o7 == 0 {
		goto bW
	}
	cx = cu
	cy = x
	d4 = cv
	cz = cw
bX:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 21) != 0 {
		goto bY
	}
	cA = s
bZ:
	pg = m.G1
	if pg == 0 {
		goto b0
	}
	aB = cx
	cB = cy
	be = d4
	bf = cz
	bg = D
b1:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(d == 22) != 0 {
		goto b2
	}
	q = cB
b3:
	pp = m.G1
	if pp == 0 {
		goto b4
	}
	cC = aB
	d7 = bf
	d8 = cA
b5:
	pt = m.G1
	if pt == 0 {
		goto b6
	}
	cD = cC
b7:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(d == 23) != 0 {
		goto b8
	}
	gQ = cD
b9:
	gR = gQ
ca:
	py = m.G1
	if py == 0 {
		goto cb
	}
	d9 = gR
	gS = q
	ea = be
	eb = d7
	ec = bg
	ed = d8
	ee = t
	ef = ae
	eg = u
ag:
	pz = m.G1
	if pz != 0 {
		goto cc
	}
	cE = 0
cd:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(d == 24) != 0 {
		goto ce
	}
cf:
	qq = m.G1
	if qq == 0 {
		ag = cE
		goto b
	}
	aC = d9
	aD = cE
	aE = ea
	aF = eb
	aG = ec
	aH = ed
	aI = ee
	aJ = ef
	aK = eg
d:
	qr = m.G1
	if qr == 0 {
		goto cg
	}
	er = aC
	es = aD
	he = aF
ch:
	qw = m.G1
	if qw == 0 {
		goto ci
	}
	et = er
cj:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(d == 25) != 0 {
		goto ck
	}
p:
	qB = m.G1
	if qB == 0 {
		goto cl
	}
	hg = es
cm:
	ag = hg
b:
	qC = m.G1
	if qC == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 44
	hm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(F)))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hu = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(F)+36))
	hw = *(*int32)(unsafe.Add(a, uint32(F)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = hn
	cM = hx
	eu = ho
	aL = hp
	ev = hq
	aM = hr
	aN = hs
	ew = ht
	z = hv
	G = hu
	v = hw
	goto K
a:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = o
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = n
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 44
	m.StepsLeft = b
	return 0
L:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	d = hE
	goto M
N:
	hG = m.G0
	ex = -64
	ey = hG + ex
	m.G0 = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c-ex)))
	bi = ez
	bj = base.B2i32(ez&14 == 0)
	r = ey
	goto O
P:
	if bj != 0 {
		aO = cM
		goto Y
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	bk = base.B2i32(hI&1 == 0)
	goto Q
R:
	eA = hJ
	goto S
T:
	eB = eA
	goto U
V:
	eC = 1
	m.StepsLeft = b - 1
	hL = Fn7703(m, c, bi, eC, 10295)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == eC {
		e = bk
		f = bi
		g = aL
		h = bj
		i = aM
		j = aN
		k = z
		l = G
		n = v
		o = 0
		goto a
	}
	eD = hL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 1
	ag = 63
	goto b
Z:
	eE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	hP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bl = base.B2i32(uint32(hP) <= uint32(eE))
	S = eE
	goto aa
ab:
	if bl != 0 {
		cO = bl
		cP = aL
		goto q
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	eF = hR & 64
	if eF != 0 {
		cO = eF
		cP = aL
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+32)))
	eH = base.B2i32(uint32(eG) < 2)
	if uint32(eG) < 2 {
		eJ = eH
		Q = S
		goto ai
	}
	cO = S
	cP = eH
q:
	cQ = cO
	bm = cP
	goto ac
ad:
	cR = 1
	m.StepsLeft = b - 1
	hT = Fn7923(m, c, cR)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == cR {
		e = aO
		f = cQ
		g = bm
		h = S
		i = aM
		j = aN
		k = z
		l = G
		n = v
		o = cR
		goto a
	}
	bn = hT
	goto ae
af:
	eI = bn
	goto ah
aj:
	eK = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aa = eK
	bo = base.B2i32(uint32(eL-9) < 4)
	an = eL
	goto ak
al:
	if bo != 0 {
		aP = Q
		ah = bo
		ab = an
		goto e
	}
	ao = an - 13
	switch ao {
	case 0:
		goto co
	default:
		ar = aO
		e1 = Q
		p = S
		cZ = ao
		A = an
		goto ap
	case 19:
		aP = Q
		ah = ao
		ab = an
	}
e:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c - -64))))
	eO = h1 & 48
	if eO != 0 {
		aC = eO
		aD = aP
		aE = aa
		aF = S
		aG = ah
		aH = ab
		aI = z
		aJ = G
		aK = v
		goto d
	}
	eP = 115
	eQ = ab - 9
	switch eQ {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2:
		goto cr
	case 3:
		goto cs
	case 4:
		goto ct
	default:
		aC = eQ
		aD = eP
		aE = aa
		aF = S
		aG = ah
		aH = ab
		aI = z
		aJ = G
		aK = v
		goto d
	case 23:
		ap = eP
		goto c
	}
co:
	eM = 13
	hZ = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(hZ) <= uint32(aa) {
		aP = Q
		ah = ao
		ab = eM
		goto e
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if h0 != 10 {
		aP = Q
		ah = ao
		ab = eM
		goto e
	}
	eN = Q + 2
	*(*int32)(unsafe.Add(a, uint32(c+40))) = eN
	aP = eN
	ah = ao
	ab = 10
	goto e
c:
	h2 = *(*int32)(unsafe.Add(a, uint32(c+144)))
	h3 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ap
	aQ = h2
	aR = r + 48
	aS = h3
	bp = ah
	bq = ab
	goto am
cs:
	ap = 102
	goto c
ct:
	ap = 114
	goto c
cr:
	ap = 118
	goto c
cp:
	ap = 116
	goto c
cq:
	ap = 110
	goto c
an:
	cS = 0
	h5 = m.G1
	if h5 == 2 {
		goto cu
	}
	br = aS
	bs = aQ
	bt = 16910078
	aU = aR
	eR = cS
cv:
	ig = m.G1
	if ig == 2 {
		goto cw
	}
	cT = cS
cx:
	in = m.G1
	if in == 0 {
		goto cy
	}
	aq = eR
	eT = cS
cz:
	ir = m.G1
	if ir == 0 {
		goto cA
	}
cB:
	is = m.G1
	eU = 0
	if base.B2i32(is == eU)|base.B2i32(cT == eU) != 0 {
		goto cC
	}
	cU = aU
cD:
	iv = m.G1
	if iv == 0 {
		goto cE
	}
	cV = br
	cW = bs
	cX = bt
cF:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(cT == 1) != 0 {
		goto cG
	}
r:
	iB = m.G1
	if iB == 0 {
		goto cH
	}
s:
	iL = m.G1
	if iL == 1 {
		e = aQ
		f = aR
		g = aa
		h = aS
		i = bp
		j = bq
		k = z
		l = G
		n = v
		o = 2
		goto a
	}
	goto ao
cu:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 20
	h9 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(aT)))
	ib = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	br = ia
	bs = ib
	bt = ic
	aU = id
	eR = ie
	goto cv
t:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = e0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = aq
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 20
	goto s
cw:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	cT = im
	goto cx
cy:
	io = m.G0
	eS = io - 16
	m.G0 = eS
	m.StepsLeft = b - 1
	ip = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	aq = eS
	eT = base.B2i32(iq == 2)
	goto cz
cA:
	if eT != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aU
	goto cB
cC:
	eV = 0
	m.StepsLeft = b - 1
	it = Fn4987(m, eV, br, bs, bt, aU)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eW = br
		eX = bs
		eY = bt
		eZ = aU
		e0 = eV
		goto t
	}
	cU = it
	goto cD
cE:
	iw = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cU
	ix = *(*int32)(unsafe.Add(a, _consts[53]))
	cV = ix
	cW = aq + 12
	cX = iw
	goto cF
cG:
	cY = 1
	m.StepsLeft = b - 1
	iz = Fn10891(m, cX, cV, cY, cW)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == cY {
		eW = cV
		eX = cW
		eY = cX
		eZ = cU
		e0 = cY
		goto t
	}
	goto r
cH:
	m.G0 = aq + 16
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(c+104))) = 0
	e2 = c + 124
	iO = *(*int32)(unsafe.Add(a, uint32(e2)))
	bu = iO
	bv = e2
	goto ar
as:
	if bu != 0 {
		aW = bu
		goto ay
	}
	e3 = c + 108
	*(*int32)(unsafe.Add(a, uint32(e3))) = 60
	c0 = e3
	goto at
au:
	e4 = 1
	m.StepsLeft = b - 1
	iR = Fn5639(m, 60, e4)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == e4 {
		e = ar
		f = c0
		g = bv
		h = p
		i = cZ
		j = A
		k = z
		l = G
		n = v
		o = 3
		goto a
	}
	c1 = iR
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(bv))) = c1
	goto ax
az:
	e5 = c + 108
	iV = *(*int32)(unsafe.Add(a, uint32(e5)))
	bw = e5
	bx = base.B2i32(iV < 4097)
	goto aA
aB:
	if bx != 0 {
		fa = aW
		fb = bw
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 60
	by = c + 124
	goto aC
aD:
	iY = m.G1
	if iY == 2 {
		goto cI
	}
	bz = aW
	c3 = 60
	c4 = 1
cJ:
	i6 = m.G1
	i7 = m.G1
	if i7 == 2 {
		goto cK
	}
	e6 = 0
cL:
	if base.B2i32(i6 == 0)|base.B2i32(e6 == 0) != 0 {
		goto cM
	}
	e8 = bz
cN:
	jg = m.G1
	if jg == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jq = m.G1
	if jq == 1 {
		e = ar
		f = aW
		g = by
		h = p
		i = bx
		j = A
		k = z
		l = G
		n = v
		o = 4
		goto a
	}
	c6 = e9
	goto aE
cI:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 12
	i2 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bz = i3
	c3 = i4
	c4 = i5
	goto cJ
cP:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = e7
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bz
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c4
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	e9 = 0
	goto u
cK:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	e6 = jd
	goto cL
cM:
	e7 = 0
	m.StepsLeft = b - 1
	je = Fn5738(m, bz, c3, c4, e7)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		goto cP
	}
	e8 = je
	goto cN
cO:
	e9 = e8
	goto u
aF:
	*(*int32)(unsafe.Add(a, uint32(by))) = c6
	goto aG
aI:
	jt = *(*int32)(unsafe.Add(a, uint32(c+44)))
	fc = c + 156
	ju = *(*int32)(unsafe.Add(a, uint32(fc)))
	H = 0
	bA = fc
	bB = jt
	w = ju
	goto aJ
aK:
	m.StepsLeft = b - 1
	jw = Fn4548(m, p, bB, w)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		e = ar
		f = H
		g = bA
		h = p
		i = bB
		j = A
		k = z
		l = w
		n = v
		o = 5
		goto a
	}
	ai = jw
	goto aL
aM:
	jz = *(*int32)(unsafe.Add(a, uint32(bA)))
	aj = jz
	bC = base.B2i32(0 < ai)
	goto aN
aO:
	if bC != 0 {
		V = ar
		goto aS
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = jB
	bD = r + 32
	goto aP
aQ:
	ak = 0
	jD = m.G1
	if jD == 2 {
		goto cQ
	}
	I = c
	aX = ak
	c7 = 16963691
	bE = bD
	c8 = ak
	fd = ak
	fe = ak
	ff = ak
	c9 = ak
cR:
	jR = m.G1
	if jR == 2 {
		goto cS
	}
	da = ak
cT:
	jY = m.G1
	if jY == 0 {
		goto cU
	}
	bF = aX
	bG = fd
	db = fe
	dc = ff
cV:
	j5 = m.G1
	fj = 0
	if base.B2i32(j5 == fj)|base.B2i32(da == fj) != 0 {
		goto cW
	}
	fk = bF
cX:
	j8 = m.G1
	if j8 == 0 {
		goto cY
	}
	bH = I
	dd = fk
	de = c8
	df = c9
cZ:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(da == 1) != 0 {
		goto c0
	}
	fo = bH
c1:
	kh = m.G1
	if kh == 0 {
		goto c2
	}
v:
	kr = m.G1
	if kr == 1 {
		e = bD
		f = H
		g = aj
		h = p
		i = ai
		j = A
		k = bC
		l = w
		n = v
		o = 6
		goto a
	}
	goto aR
cQ:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 36
	jH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(T)))
	jJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(T)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jN = *(*int32)(unsafe.Add(a, uint32(T)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(T)+28))
	jP = *(*int32)(unsafe.Add(a, uint32(T)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	I = jI
	aX = jQ
	c7 = jJ
	bE = jK
	c8 = jL
	fd = jM
	fe = jN
	ff = jO
	c9 = jP
	goto cR
w:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = ft
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = db
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = dc
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = fs
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 36
	goto v
cS:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	da = jX
	goto cT
cU:
	jZ = m.G0
	fg = jZ - 16
	m.G0 = fg
	if aX != 0 {
		goto c3
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(I+40)))
	j2 = *(*int32)(unsafe.Add(a, uint32(I+36)))
	fh = j1 - j2
	fi = I + 144
c4:
	j3 = *(*int32)(unsafe.Add(a, uint32(fi)))
	j4 = *(*int32)(unsafe.Add(a, uint32(I+180)))
	bF = j4
	bG = fg
	db = fh
	dc = j3
	goto cV
c3:
	j0 = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	fh = j0
	fi = aX + 8
	goto c4
cW:
	m.StepsLeft = b - 1
	j6 = Fn6218(m, bF)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		fp = I
		fq = bF
		fr = c8
		fs = c9
		ft = 0
		goto w
	}
	fk = j6
	goto cX
cY:
	fl = I + 240
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	ka = j9 | 4096
	*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(ka)
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bE
	fm = I + 260
	kb = *(*int32)(unsafe.Add(a, uint32(fm)))
	kc = *(*int32)(unsafe.Add(a, uint32(I+152)))
	kd = *(*int32)(unsafe.Add(a, uint32(I+156)))
	bH = kd
	dd = fm
	de = kb
	df = kc
	goto cZ
c0:
	m.StepsLeft = b - 1
	kf = Fn4978(m, de, df, dc, db, bH, c7, bE)
	a = m.M
	b = m.StepsLeft
	fn = 1
	kg = m.G1
	if kg == fn {
		fp = bH
		fq = dd
		fr = de
		fs = df
		ft = fn
		goto w
	}
	fo = kf
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(dd))) = fo
	m.G0 = bG + 16
	goto v
aT:
	ku = *(*int32)(unsafe.Add(a, uint32(aj+48)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	as = kv
	at = ku
	goto aU
aV:
	m.StepsLeft = b - 1
	kx = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, as, 13, aj)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		e = V
		f = H
		g = aj
		h = p
		i = ai
		j = A
		k = as
		l = w
		n = at
		o = 7
		goto a
	}
	dg = kx
	goto aW
aX:
	if dg != 0 {
		goto x
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if dh == 95 {
		goto x
	}
	kA = base.B2i32(0 <= dh)
	if 0 <= dh {
		b6 = V
		x = H
		av = kA
		D = ai
		s = A
		t = as
		y = w
		u = at
		goto f
	}
x:
	aY = p + ai
	fu = *(*int32)(unsafe.Add(a, uint32(c+44)))
	kB = base.B2i32(uint32(fu) <= uint32(aY))
	if uint32(fu) <= uint32(aY) {
		b6 = V
		x = H
		av = aY
		D = kB
		s = A
		t = as
		y = w
		u = at
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+156)))
	kC = *(*int32)(unsafe.Add(a, uint32(fv+48)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = aY
	bI = fv
	B = kD
	C = kC
	goto aY
aZ:
	m.StepsLeft = b - 1
	kF = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, 13, bI)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		e = V
		f = H
		g = aZ
		h = p
		i = bI
		j = A
		k = B
		l = w
		n = C
		o = 8
		goto a
	}
	bJ = kF
	goto a0
a1:
	if bJ != 0 {
		dj = aZ
		bK = bJ
		goto y
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	di = base.B2i32(a0 == 95)
	if a0 == 95 {
		dj = a0
		bK = di
		goto y
	}
	fw = base.B2i32(0 <= a0)
	if 0 <= a0 {
		b6 = V
		x = H
		av = fw
		D = di
		s = A
		t = B
		y = w
		u = C
		goto f
	}
	dj = fw
	bK = di
y:
	kI = base.B2i32(V == 0)
	if V == 0 {
		aC = kI
		aD = H
		aE = dj
		aF = p
		aG = bK
		aH = A
		aI = B
		aJ = w
		aK = C
		goto d
	}
	fx = c + 156
	kJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = c + 44
	kK = *(*int32)(unsafe.Add(a, uint32(fy)))
	R = fx
	bL = kK
	bM = kJ
	bN = bK
	ac = fy
	goto a2
a3:
	m.StepsLeft = b - 1
	kM = Fn4548(m, p, bL, bM)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		e = R
		f = bL
		g = bM
		h = p
		i = bN
		j = ac
		k = B
		l = w
		n = C
		o = 9
		goto a
	}
	bO = kM
	goto a4
a5:
	bP = bL
	goto a6
a7:
	if bP != 0 {
		dp = bP
		dq = bO
		dr = bN
		ds = w
		goto bk
	}
	fz = p
	goto a8
ba:
	a1 = dk + dl
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	kR = base.B2i32(uint32(fA) <= uint32(a1))
	if uint32(fA) <= uint32(a1) {
		dC = R
		b0 = a1
		dD = kR
		a4 = dm
		a5 = dn
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)))
	kS = *(*int32)(unsafe.Add(a, uint32(fB+48)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ad = a1
	bQ = fB
	bR = kT
	al = kS
	goto bb
bc:
	m.StepsLeft = b - 1
	kV = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, bR, 13, bQ)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		e = R
		f = ad
		g = bQ
		h = p
		i = bR
		j = ac
		k = B
		l = al
		n = C
		o = 10
		goto a
	}
	do = kV
	goto bd
be:
	if do != 0 {
		goto z
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	kY = base.B2i32(bS == 95)
	if bS == 95 {
		goto z
	}
	kZ = base.B2i32(0 <= bS)
	if 0 <= bS {
		dC = R
		b0 = ad
		dD = kZ
		a4 = kY
		a5 = al
		goto n
	}
z:
	k0 = *(*int32)(unsafe.Add(a, uint32(R)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bT = k1
	bU = k0
	goto bf
bg:
	m.StepsLeft = b - 1
	k3 = Fn4548(m, ad, bT, bU)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		e = R
		f = ad
		g = bT
		h = p
		i = bU
		j = ac
		k = B
		l = al
		n = C
		o = 11
		goto a
	}
	a2 = k3
	goto bh
bi:
	fC = base.B2i32(0 < a2)
	if 0 < a2 {
		dk = ad
		dl = a2
		dm = fC
		dn = al
		goto a9
	}
	fD = fC
	goto bj
bl:
	k7 = *(*int32)(unsafe.Add(a, uint32(R)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+4)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k8
	bV = r + 16
	goto bm
bn:
	am = 0
	la = m.G1
	if la == 2 {
		goto c5
	}
	J = c
	a3 = am
	dt = 16963691
	bW = bV
	du = am
	fE = am
	fF = am
	fG = am
	dv = am
c6:
	lo = m.G1
	if lo == 2 {
		goto c7
	}
	dw = am
c8:
	lv = m.G1
	if lv == 0 {
		goto c9
	}
	bX = a3
	bY = fE
	dx = fF
	dy = fG
da:
	lC = m.G1
	fK = 0
	if base.B2i32(lC == fK)|base.B2i32(dw == fK) != 0 {
		goto db
	}
	fL = bX
dc:
	lF = m.G1
	if lF == 0 {
		goto dd
	}
	bZ = J
	dz = fL
	dA = du
	dB = dv
de:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(dw == 1) != 0 {
		goto df
	}
	fP = bZ
dg:
	lO = m.G1
	if lO == 0 {
		goto dh
	}
A:
	lY = m.G1
	if lY == 1 {
		e = bV
		f = dp
		g = dq
		h = p
		i = dr
		j = ac
		k = B
		l = ds
		n = C
		o = 12
		goto a
	}
	goto bo
c5:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 36
	le = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(W)))
	lg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	li = *(*int32)(unsafe.Add(a, uint32(W)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(W)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+28))
	lm = *(*int32)(unsafe.Add(a, uint32(W)+32))
	ln = *(*int32)(unsafe.Add(a, uint32(W)+4))
	J = lf
	a3 = ln
	dt = lg
	bW = lh
	du = li
	fE = lj
	fF = lk
	fG = ll
	dv = lm
	goto c6
B:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = fU
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = fQ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = fR
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = dx
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = dy
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = fT
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 36
	goto A
c7:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	dw = lu
	goto c8
c9:
	lw = m.G0
	fH = lw - 16
	m.G0 = fH
	if a3 != 0 {
		goto di
	}
	ly = *(*int32)(unsafe.Add(a, uint32(J+40)))
	lz = *(*int32)(unsafe.Add(a, uint32(J+36)))
	fI = ly - lz
	fJ = J + 144
dj:
	lA = *(*int32)(unsafe.Add(a, uint32(fJ)))
	lB = *(*int32)(unsafe.Add(a, uint32(J+180)))
	bX = lB
	bY = fH
	dx = fI
	dy = lA
	goto da
di:
	lx = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	fI = lx
	fJ = a3 + 8
	goto dj
db:
	m.StepsLeft = b - 1
	lD = Fn6218(m, bX)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		fQ = J
		fR = bX
		fS = du
		fT = dv
		fU = 0
		goto B
	}
	fL = lD
	goto dc
dd:
	fM = J + 240
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(fM))))
	lH = lG | 4096
	*(*uint16)(unsafe.Add(a, uint32(fM))) = uint16(lH)
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bW
	fN = J + 260
	lI = *(*int32)(unsafe.Add(a, uint32(fN)))
	lJ = *(*int32)(unsafe.Add(a, uint32(J+152)))
	lK = *(*int32)(unsafe.Add(a, uint32(J+156)))
	bZ = lK
	dz = fN
	dA = lI
	dB = lJ
	goto de
df:
	m.StepsLeft = b - 1
	lM = Fn4978(m, dA, dB, dy, dx, bZ, dt, bW)
	a = m.M
	b = m.StepsLeft
	fO = 1
	lN = m.G1
	if lN == fO {
		fQ = bZ
		fR = dz
		fS = dA
		fT = dB
		fU = fO
		goto B
	}
	fP = lM
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(dz))) = fP
	m.G0 = bY + 16
	goto A
bp:
	ag = -1
	goto b
bq:
	l3 = *(*int32)(unsafe.Add(a, uint32(c+144)))
	fV = c + 148
	l4 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	fW = b0 - p
	*(*int32)(unsafe.Add(a, uint32(r))) = fW
	a6 = l3
	b1 = fW
	b2 = fV
	a7 = l4
	goto br
bs:
	dE = 0
	l6 = m.G1
	if l6 == 2 {
		goto dk
	}
	b3 = a7
	b4 = a6
	b5 = 16980324
	a9 = r
	fX = dE
dl:
	mg = m.G1
	if mg == 2 {
		goto dm
	}
	dF = dE
dn:
	mn = m.G1
	if mn == 0 {
		goto do
	}
	au = fX
	fZ = dE
dp:
	mr = m.G1
	if mr == 0 {
		goto dq
	}
dr:
	ms = m.G1
	f0 = 0
	if base.B2i32(ms == f0)|base.B2i32(dF == f0) != 0 {
		goto ds
	}
	dG = a9
dt:
	mv = m.G1
	if mv == 0 {
		goto du
	}
	dH = b3
	dI = b4
	dJ = b5
dv:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(dF == 1) != 0 {
		goto dw
	}
C:
	mB = m.G1
	if mB == 0 {
		goto dx
	}
D:
	mL = m.G1
	if mL == 1 {
		e = a6
		f = b1
		g = b2
		h = p
		i = a4
		j = a7
		k = B
		l = a5
		n = C
		o = 13
		goto a
	}
	goto bt
dk:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 20
	ma = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(a8)))
	mc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	md = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	me = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	mf = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	b3 = mb
	b4 = mc
	b5 = md
	a9 = me
	fX = mf
	goto dl
E:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = f6
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = f2
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = au
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 20
	goto D
dm:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	dF = mm
	goto dn
do:
	mo = m.G0
	fY = mo - 16
	m.G0 = fY
	m.StepsLeft = b - 1
	mp = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	au = fY
	fZ = base.B2i32(mq == 2)
	goto dp
dq:
	if fZ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a9
	goto dr
ds:
	f1 = 0
	m.StepsLeft = b - 1
	mt = Fn4987(m, f1, b3, b4, b5, a9)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		f2 = b3
		f3 = b4
		f4 = b5
		f5 = a9
		f6 = f1
		goto E
	}
	dG = mt
	goto dt
du:
	mw = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dG
	mx = *(*int32)(unsafe.Add(a, _consts[53]))
	dH = mx
	dI = au + 12
	dJ = mw
	goto dv
dw:
	dK = 1
	m.StepsLeft = b - 1
	mz = Fn10891(m, dJ, dH, dK, dI)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == dK {
		f2 = dH
		f3 = dI
		f4 = dJ
		f5 = dG
		f6 = dK
		goto E
	}
	goto C
dx:
	m.G0 = au + 16
	goto D
bu:
	b7 = b6
	goto bv
bw:
	if b7 != 0 {
		d1 = b7
		d2 = av
		d3 = p
		goto bR
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	mP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aw = f7
	b8 = base.B2i32(uint32(mP) <= uint32(f7))
	goto bx
by:
	if b8 != 0 {
		cp = aw
		ay = av
		az = b8
		goto o
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = base.B2i32(f8 != 117)
	E = f8
	goto bz
bA:
	f9 = mR
	goto bB
bC:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(d == 14) != 0 {
		goto dy
	}
	gl = aw
dz:
	nx = m.G1
	if nx == 0 {
		goto dA
	}
	bb = gl
dB:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(d == 15) != 0 {
		goto dC
	}
dD:
	nB = m.G1
	if nB == 0 {
		goto dE
	}
	cg = bb
	goto bD
dy:
	dL = 0
	mT = m.G1
	if mT == 2 {
		goto dF
	}
	K = c
	ca = 1
	ga = dL
	gb = dL
dG:
	m2 = m.G1
	if m2 == 2 {
		goto dH
	}
	gc = dL
dI:
	m9 = m.G1
	if m9 == 0 {
		goto dJ
	}
	cb = ga
	dM = gb
dK:
	nb = m.G1
	if nb == 0 {
		goto dL
	}
	cc = dM
dM:
	ne = m.G1
	gf = 0
	if base.B2i32(ne == gf)|base.B2i32(gc == gf) != 0 {
		goto dN
	}
	gg = ca
dO:
	nh = m.G1
	if nh == 0 {
		goto dP
	}
	gh = cb
dQ:
	cd = gh
	gi = cc
dR:
	nj = m.G1
	if nj == 0 {
		goto dS
	}
	gk = gi
dT:
	ce = gk
h:
	nm = m.G1
	if nm == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	nw = m.G1
	if nw == 1 {
		e = aw
		f = x
		g = ax
		h = E
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 14
		goto a
	}
	gl = dO
	goto dz
dF:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 16
	mX = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(b9)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	K = mY
	ca = mZ
	ga = m1
	gb = m0
	goto dG
dV:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = cb
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 16
	dO = 0
	goto i
dH:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	gc = m8
	goto dI
dJ:
	gd = *(*int32)(unsafe.Add(a, uint32(K+40)))
	na = *(*int32)(unsafe.Add(a, uint32(K+44)))
	cb = gd
	dM = base.B2i32(uint32(na) <= uint32(gd))
	goto dK
dL:
	if dM != 0 {
		goto F
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(K+240))))
	if nc&64 != 0 {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(K+32)))
	nd = base.B2i32(uint32(ge) < 2)
	if uint32(ge) < 2 {
		cd = cb
		gi = nd
		goto dR
	}
F:
	cc = -1
	goto dM
dN:
	m.StepsLeft = b - 1
	nf = Fn7923(m, K, ca)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		goto dV
	}
	gg = nf
	goto dO
dP:
	if gg != 0 {
		ce = cc
		goto h
	}
	ni = *(*int32)(unsafe.Add(a, uint32(K+40)))
	gh = ni
	goto dQ
dS:
	dN = cd + 1
	*(*int32)(unsafe.Add(a, uint32(K+40))) = dN
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if gj != 13 {
		ce = gj
		goto h
	}
	nk = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if uint32(nk) <= uint32(dN) {
		goto dW
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if nl != 10 {
		ce = 13
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(K+40))) = cd + 2
	gk = 10
	goto dT
dW:
	dO = 13
	goto i
dU:
	dO = ce
	goto i
dA:
	ny = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = ny
	bb = r + 60
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn7948(m, c, bb, -1, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		e = bb
		f = x
		g = ax
		h = E
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 15
		goto a
	}
	goto dD
dE:
	nC = *(*int32)(unsafe.Add(a, uint32(r)+60))
	cu = bb
	cv = ax
	cw = E
	ae = nC
	goto g
bE:
	gm = base.B2i32(0 <= base.I32_extend8_s(E))
	if 0 <= base.I32_extend8_s(E) {
		cp = cg
		ay = gm
		az = E
		goto o
	}
	bc = gm
	goto bF
bG:
	dP = 0
	nF = m.G1
	if nF == 2 {
		goto dX
	}
	L = c
	ci = 1
	gn = dP
	gp = dP
dY:
	nO = m.G1
	if nO == 2 {
		goto dZ
	}
	gq = dP
d0:
	nV = m.G1
	if nV == 0 {
		goto d1
	}
	cj = gn
	dQ = gp
d2:
	nX = m.G1
	if nX == 0 {
		goto d3
	}
	ck = dQ
d4:
	n0 = m.G1
	gt = 0
	if base.B2i32(n0 == gt)|base.B2i32(gq == gt) != 0 {
		goto d5
	}
	gu = ci
d6:
	n3 = m.G1
	if n3 == 0 {
		goto d7
	}
	gv = cj
d8:
	cl = gv
	gw = ck
d9:
	n5 = m.G1
	if n5 == 0 {
		goto ea
	}
	gy = gw
eb:
	cm = gy
j:
	n8 = m.G1
	if n8 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	oi = m.G1
	if oi == 1 {
		e = cg
		f = x
		g = bc
		h = E
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 16
		goto a
	}
	dT = dS
	goto bH
dX:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 16
	nJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(ch)))
	nL = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	L = nK
	ci = nL
	gn = nN
	gp = nM
	goto dY
ed:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = 0
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = L
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = cj
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 16
	dS = 0
	goto k
dZ:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	gq = nU
	goto d0
d1:
	gr = *(*int32)(unsafe.Add(a, uint32(L+40)))
	nW = *(*int32)(unsafe.Add(a, uint32(L+44)))
	cj = gr
	dQ = base.B2i32(uint32(nW) <= uint32(gr))
	goto d2
d3:
	if dQ != 0 {
		goto G
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(L+240))))
	if nY&64 != 0 {
		goto G
	}
	gs = *(*int32)(unsafe.Add(a, uint32(L+32)))
	nZ = base.B2i32(uint32(gs) < 2)
	if uint32(gs) < 2 {
		cl = cj
		gw = nZ
		goto d9
	}
G:
	ck = -1
	goto d4
d5:
	m.StepsLeft = b - 1
	n1 = Fn7923(m, L, ci)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ed
	}
	gu = n1
	goto d6
d7:
	if gu != 0 {
		cm = ck
		goto j
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(L+40)))
	gv = n4
	goto d8
ea:
	dR = cl + 1
	*(*int32)(unsafe.Add(a, uint32(L+40))) = dR
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gx != 13 {
		cm = gx
		goto j
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if uint32(n6) <= uint32(dR) {
		goto ee
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if n7 != 10 {
		cm = 13
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L+40))) = cl + 2
	gy = 10
	goto eb
ee:
	dS = 13
	goto k
ec:
	dS = cm
	goto k
bI:
	m.StepsLeft = b - 1
	ok = Fn7949(m, c, E)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		e = dT
		f = x
		g = bc
		h = E
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 17
		goto a
	}
	co = ok
	goto bJ
bK:
	on = base.B2i32(co != -1)
	if co != -1 {
		cu = on
		cv = bc
		cw = E
		ae = y
		goto g
	}
	ag = x
	goto b
bL:
	cq = cp
	goto bM
bN:
	m.StepsLeft = b - 1
	oq = Fn7950(m, c, 0, cq)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		e = cq
		f = x
		g = ay
		h = az
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 18
		goto a
	}
	aA = oq
	goto bO
bP:
	dU = 0
	ot = m.G1
	if ot == 2 {
		goto ef
	}
	bd = c
	gz = dU
	gA = dU
eg:
	oB = m.G1
	if oB == 2 {
		goto eh
	}
	gB = dU
ei:
	oI = m.G1
	if oI == 0 {
		goto ej
	}
	dX = bd
	gG = aA
	cr = gz
	dY = gA
ek:
	oL = m.G1
	if oL == 0 {
		goto el
	}
	cs = dX
	dZ = dY
em:
	oN = m.G1
	gI = 0
	if base.B2i32(oN == gI)|base.B2i32(gB == gI) != 0 {
		goto en
	}
	gK = cs
eo:
	oQ = m.G1
	if oQ == 0 {
		goto ep
	}
l:
	o0 = m.G1
	if o0 == 1 {
		e = aA
		f = x
		g = ay
		h = az
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 19
		goto a
	}
	goto bQ
ef:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 12
	ox = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(dV)))
	oz = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	bd = oy
	gz = oA
	gA = oz
	goto eg
eq:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = 0
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cs
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = cr
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	goto l
eh:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 4
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	gB = oH
	goto ei
ej:
	dW = bd + 104
	gC = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = gC + 1
	gD = bd + 124
	oJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*uint8)(unsafe.Add(a, uint32(oJ+gC))) = uint8(aA)
	oK = *(*int32)(unsafe.Add(a, uint32(dW)))
	gE = bd + 108
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	dX = gE
	gG = base.B2i32(oK < gF)
	cr = gD
	dY = gF
	goto ek
el:
	if gG != 0 {
		goto l
	}
	gH = dY << 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gH
	oM = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = oM
	dZ = gH
	goto em
en:
	gJ = 1
	m.StepsLeft = b - 1
	oO = Fn5739(m, cs, dZ, gJ)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == gJ {
		goto eq
	}
	gK = oO
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(cr))) = gK
	goto l
bS:
	m.StepsLeft = b - 1
	o3 = Fn7949(m, c, s)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = d1
		f = x
		g = d2
		h = d3
		i = D
		j = s
		k = t
		l = y
		n = u
		o = 20
		goto a
	}
	ct = o3
	goto bT
bU:
	o6 = base.B2i32(ct == -1)
	if ct == -1 {
		ag = x
		goto b
	}
	gL = o6
	goto bV
bW:
	gM = c + 104
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = c + 124
	o8 = *(*int32)(unsafe.Add(a, uint32(gO)))
	o9 = 0
	*(*uint8)(unsafe.Add(a, uint32(gN+o8))) = uint8(o9)
	pa = *(*int32)(unsafe.Add(a, uint32(gO)))
	pb = *(*int32)(unsafe.Add(a, uint32(c+156)))
	pc = *(*int32)(unsafe.Add(a, uint32(gM)))
	cx = pc
	cy = pa
	d4 = gN
	cz = pb
	goto bX
bY:
	m.StepsLeft = b - 1
	pe = Fn7934(m, cy, cx, ae, 0, cz)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		e = cx
		f = cy
		g = d4
		h = cz
		i = D
		j = s
		k = t
		l = ae
		n = u
		o = 21
		goto a
	}
	cA = pe
	goto bZ
b0:
	ph = *(*int32)(unsafe.Add(a, uint32(c+48)))
	pi = *(*int32)(unsafe.Add(a, uint32(c+40)))
	pj = *(*int32)(unsafe.Add(a, uint32(c+36)))
	pk = *(*int32)(unsafe.Add(a, uint32(c+204)))
	pl = *(*int32)(unsafe.Add(a, uint32(c+144)))
	aB = pl
	cB = pk
	be = ph
	bf = pj
	bg = pi
	goto b1
b2:
	m.StepsLeft = b - 1
	pn = Fn7305(m, cB, 63, 28, 4)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		e = aB
		f = cB
		g = be
		h = bf
		i = bg
		j = cA
		k = t
		l = ae
		n = u
		o = 22
		goto a
	}
	q = pn
	goto b3
b4:
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = hh
	*(*int64)(unsafe.Add(a, uint32(q+12))) = hh
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = 16128
	*(*int32)(unsafe.Add(a, uint32(q+16))) = bg - bf
	*(*int32)(unsafe.Add(a, uint32(q+12))) = aB
	*(*int32)(unsafe.Add(a, uint32(q+8))) = be - bf
	*(*int32)(unsafe.Add(a, uint32(q+4))) = aB
	*(*int32)(unsafe.Add(a, uint32(q+24))) = cA
	d5 = c + 208
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(q+20))) = d6
	pq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = pq&32767 | aB<<15
	gP = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + gP
	pr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = q
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	cC = base.B2i32(ps&gP == 0)
	d7 = d5
	d8 = d6
	goto b5
b6:
	if cC != 0 {
		gR = cC
		goto ca
	}
	pu = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	cD = pu
	goto b7
b8:
	m.StepsLeft = b - 1
	pw = Fn7703(m, c, cD, 2, 10355)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		e = cD
		f = q
		g = be
		h = d7
		i = bg
		j = d8
		k = t
		l = ae
		n = u
		o = 23
		goto a
	}
	gQ = pw
	goto b9
cb:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 2
	ag = 318
	goto b
cc:
	cE = gS
	goto cd
ce:
	af = 0
	pB = m.G1
	if pB == 2 {
		goto er
	}
	N = c
	bh = af
	eh = 16782892
	cF = af
	ei = af
	gT = af
	gU = af
	gV = af
	ej = af
es:
	pP = m.G1
	if pP == 2 {
		goto et
	}
	ek = af
eu:
	pW = m.G1
	if pW == 0 {
		goto ev
	}
	cG = bh
	cH = gT
	el = gU
	em = gV
ew:
	p3 = m.G1
	gZ = 0
	if base.B2i32(p3 == gZ)|base.B2i32(ek == gZ) != 0 {
		goto ex
	}
	g0 = cG
ey:
	p6 = m.G1
	if p6 == 0 {
		goto ez
	}
	cI = N
	en = g0
	eo = ei
	ep = ej
eA:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(ek == 1) != 0 {
		goto eB
	}
	g4 = cI
eC:
	qf = m.G1
	if qf == 0 {
		goto eD
	}
H:
	qp = m.G1
	if qp == 1 {
		e = d9
		f = cE
		g = ea
		h = eb
		i = ec
		j = ed
		k = ee
		l = ef
		n = eg
		o = 24
		goto a
	}
	goto cf
er:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 36
	pF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = *(*int32)(unsafe.Add(a, uint32(Y)))
	pH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	pM = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	pN = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	pO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	N = pG
	bh = pO
	eh = pH
	cF = pI
	ei = pJ
	gT = pK
	gU = pL
	gV = pM
	ej = pN
	goto es
I:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = g9
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g5
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = g7
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = el
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = em
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = g8
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 36
	goto H
et:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 4
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	ek = pV
	goto eu
ev:
	pX = m.G0
	gW = pX - 16
	m.G0 = gW
	if bh != 0 {
		goto eE
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(N+40)))
	p0 = *(*int32)(unsafe.Add(a, uint32(N+36)))
	gX = pZ - p0
	gY = N + 144
eF:
	p1 = *(*int32)(unsafe.Add(a, uint32(gY)))
	p2 = *(*int32)(unsafe.Add(a, uint32(N+180)))
	cG = p2
	cH = gW
	el = gX
	em = p1
	goto ew
eE:
	pY = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	gX = pY
	gY = bh + 8
	goto eF
ex:
	m.StepsLeft = b - 1
	p4 = Fn6218(m, cG)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g5 = N
		g6 = cG
		g7 = ei
		g8 = ej
		g9 = 0
		goto I
	}
	g0 = p4
	goto ey
ez:
	g1 = N + 240
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(g1))))
	p8 = p7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(g1))) = uint16(p8)
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cF
	g2 = N + 260
	p9 = *(*int32)(unsafe.Add(a, uint32(g2)))
	qa = *(*int32)(unsafe.Add(a, uint32(N+152)))
	qb = *(*int32)(unsafe.Add(a, uint32(N+156)))
	cI = qb
	en = g2
	eo = p9
	ep = qa
	goto eA
eB:
	m.StepsLeft = b - 1
	qd = Fn4978(m, eo, ep, em, el, cI, eh, cF)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	qe = m.G1
	if qe == g3 {
		g5 = cI
		g6 = en
		g7 = eo
		g8 = ep
		g9 = g3
		goto I
	}
	g4 = qd
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(en))) = g4
	m.G0 = cH + 16
	goto H
cg:
	ha = c + 240
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha))))
	qs = hb & 65471
	*(*uint16)(unsafe.Add(a, uint32(ha))) = uint16(qs)
	hc = c + 40
	eq = *(*int32)(unsafe.Add(a, uint32(hc)))
	cJ = eq - 1
	*(*int32)(unsafe.Add(a, uint32(hc))) = cJ
	qt = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(cJ) <= uint32(qt) {
		cL = cJ
		goto m
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	qu = base.B2i32(hd != 10)
	if hd != 10 {
		cL = qu
		goto m
	}
	cK = eq - 2
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if qv != 13 {
		cL = cK
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = cK
	cL = cK
m:
	er = base.B2i32(hb&256 == 0)
	es = cL
	he = eq
	goto ch
ci:
	if er != 0 {
		goto p
	}
	qx = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	et = qx
	goto cj
ck:
	hf = 1
	m.StepsLeft = b - 1
	qz = Fn7703(m, c, et, hf, 10312)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == hf {
		e = et
		f = es
		g = aE
		h = he
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 25
		goto a
	}
	goto p
cl:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 1
	hg = 63
	goto cm
cn:
	m.G0 = r - -64
	m.StepsLeft = b
	return ag
}
func Fn8304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, gM, gN, gO, gP, gQ, ag, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, c, d, eh, bN, bO, ei, ej, a4, ax, z, g1, g2, g3, g4, g5 int32
	var g6, g7, f, g8, g9, ek, el, c1, e, s, ha, hb, bP, hc, em, hd int32
	var he, c2, hf, a5, hg, en, hh, bQ, B, hi, bl, hj, c3, hk, hl, hm int32
	var hn, ho, eo, hp, hq, ep, c4, hr, hs, ht, hu, hv, hw, hx, c5, hy int32
	var hz, bR, hA, eq, hB, hC, ah, hD, hE, c6, hF, hG, er, hH, hI, hJ int32
	var es, et, eu, hK, hL, hM, hN, hO, hP, ev, hQ, hR, hS, ew, ex, hT int32
	var ay, hU, hV, c7, ey, hW, bS, c8, hX, ez, hY, hZ, h0, h1, h2, h3 int32
	var h4, bT, h5, h6, h7, h8, h9, ia, ib, ic, eA, eB, id, ie, eC, ig int32
	var ih, ii, ij, ik, il, eD, im, in, io, ip, iq, eE, ir, c9, is, eF int32
	var it, eG, eH, bU, a6, P, Q, iu, eI, iv, iw, da, ix, iy, bV, iz int32
	var iA, bW, iB, iC, eJ, iD, eK, db, az, iE, iF, eL, iG, bX, iH, dc int32
	var iI, iJ, iK, iL, iM, bY, iN, iO, iP, iQ, am, bm, bZ, eM, iR, iS int32
	var iT, iU, iV, iW, iX, dd, iY, iZ, eN, aF, eO, i0, i1, i2, i3, i4 int32
	var i5, eP, eQ, i6, i7, i8, de, i9, df, ja, jb, eR, eS, jc, jd, je int32
	var jf, jg, jh, b0, ji, jj, jk, jl, jm, dg, jn, eT, eU, dh, V, jo int32
	var W, jp, eV, aA, eW, eX, aB, aG, X, an, di, jq, jr, js, eY, eZ int32
	var e0, jt, bn, b1, ju, jv, jw, a7, jx, jy, jz, e1, jA, b2, bo, jB int32
	var jC, jD, b3, b4, b5, b6, b7, b8, b9, jE, dj, jF, jG, jH, jI, jJ int32
	var a8, jK, jL, jM, jN, jO, jP, ca, dk, dl, dm, e2, e3, jQ, jR, jS int32
	var jT, jU, jV, jW, dn, jX, jY, do, aC, dp, jZ, e4, j0, j1, dq, j2 int32
	var j3, dr, j4, j5, e5, j6, j7, e6, e7, j8, j9, ka, kb, kc, kd, a9 int32
	var ke, kf, kg, kh, ki, e8, kj, kk, kl, km, kn, e9, ko, kp, ds, cb int32
	var kq, kr, ks, kt, ku, kv, kw, fa, kx, ky, fb, kz, fc, kA, kB, kC int32
	var kD, kE, kF, kG, kH, fd, kI, kJ, kK, kL, kM, dt, bp, bq, br, bs int32
	var bt, bu, kN, fe, kO, kP, kQ, kR, kS, du, kT, kU, kV, cc, dv, ff int32
	var kW, kX, kY, kZ, k0, k1, k2, dw, k3, k4, bv, dx, k5, cd, ba, k6 int32
	var ce, k7, fg, k8, k9, fh, la, dy, lb, fi, lc, ld, le, fj, fk, lf int32
	var lg, lh, li, lj, lk, dz, ll, lm, ln, fl, lo, cf, lp, fm, fn, fo int32
	var dA, ad, fp, ae, af, lq, fq, dB, lr, bb, ls, cg, ch, lt, lu, ci int32
	var dC, bc, ai, lv, cj, fr, fs, ft, fu, fv, bw, bd, lw, lx, ck, ly int32
	var lz, lA, cl, lB, cm, fw, fx, dD, bx, by, lC, fy, lD, lE, lF, lG int32
	var lH, dE, lI, lJ, lK, cn, dF, fz, lL, lM, lN, lO, lP, lQ, lR, dG int32
	var lS, lT, bz, dH, lU, co, be, lV, cp, lW, fA, lX, lY, fB, lZ, dI int32
	var l2, fC, l3, l4, l5, fD, fE, l6, l7, l8, l9, ma, mb, dJ, mc, md int32
	var me, fF, mf, cq, mg, fG, fH, aH, aI, aJ, aK, aL, aM, mh, mi, cr int32
	var mj, mk, ml, cs, mm, mn, ct, mo, mp, mq, cu, mr, fI, fJ, aN, aO int32
	var aP, aQ, aR, aS, ms, mt, cv, mu, mv, mw, cw, mx, my, cx, mz, mA int32
	var mB, cy, mC, fK, fL, aT, aU, aV, aW, aX, aY, mD, mE, cz, mF, mG int32
	var mH, cA, mI, mJ, cB, mK, mL, mM, cC, mN, fM, fN, bA, fO, dK, fP int32
	var Y, Z, mO, mP, mQ, bB, dL, fQ, fR, fS, fT, fU, fV, aD, aZ, bf int32
	var aj, mR, mS, cD, mT, mU, mV, dM, mW, cE, mX, fW, fX, dN, mY, bC int32
	var mZ, m0, m1, m2, m3, bD, m4, m5, m6, m7, m8, bg, fY, dO, fZ, dP int32
	var m9, na, nb, nc, nd, ne, nf, dQ, ng, nh, f0, ni, cF, bh, nj, f1 int32
	var nk, nl, bE, nm, f2, nn, f3, f4, no, dR, dS, dT, np, nq, nr, cG int32
	var ns, f5, nt, nu, f6, nv, f7, f8, f9, ga, nw, nx, ny, nz, nA, nB int32
	var bF, nC, nD, nE, gb, nF, bG, nG, nH, nI, gc, nJ, gd, nK, cH, ao int32
	var bH, nL, nM, nN, a0, nO, nP, cI, nQ, ge, nR, nS, nT, nU, nV, dU int32
	var nW, nX, nY, a1, a2, gf, nZ, n0, n1, n2, n3, n4, n5, cJ, n6, gg int32
	var bi, n7, cK, dV, n8, gh, n9, oa, aa, ob, gi, oc, od, gj, oe, of int32
	var cL, og, oh, gk, oi, gl, dW, oj, ok, gm, ol, dX, om, gn, gp, on int32
	var oo, op, gq, cM, oq, dY, dZ, d0, d1, or, os, ot, ou, ov, ow, d2 int32
	var ox, oy, oz, gr, oA, bj, oB, oC, cN, oD, oE, oF, bI, oG, gs, bJ int32
	var oH, oI, oJ, cO, d3, d4, cP, cQ, oK, gt, d5, d6, d7, oL, ab, ac int32
	var gu, ap, aq, ar, U, cR, as, at, au, oM, oN, cS, oO, oP, oQ, d8 int32
	var oR, cT, oS, oT, oU, a3, aE, oV, gv, oW, oX, oY, oZ, o0, o1, gw int32
	var cU, o2, gx, cV, o3, o4, o5, d9, gy, w, t, T, R, C, S, u int32
	var A, D, E, F, o6, o7, cW, o8, gz, o9, pa, bK, bk, bL, pb, gA int32
	var pc, pd, pe, gB, pf, bM, gC, pg, ph, ea, eb, gD, pi, ec, pj, pk int32
	var pl, gE, ed, cX, cY, pm, pn, cZ, po, pp, pq, ee, pr, x, y, G int32
	var H, I, J, v, K, L, N, O, ps, ef, gF, gG, eg, c0, pt, pu int32
	var pv, gH, pw, gI, px, gJ, gK, av, aw, py, g, h, i, j, k, l int32
	var n, o, p, q, r, pz, pA, pB, pC, pD, pE, ak, pF, pG, pH int32
	var gL int64
	_, _ = hG, j5
	al = 0
	gM = m.G1
	if gM == 2 {
		goto F
	}
	c = l0
	d = l1
	eh = al
	bN = al
	bO = al
	ei = al
	ej = al
	a4 = al
	ax = al
	z = al
G:
	g1 = m.G1
	if g1 == 2 {
		goto H
	}
	f = al
I:
	g8 = m.G1
	if g8 == 0 {
		goto J
	}
	c1 = eh
	e = ei
	s = ej
K:
	ha = m.G1
	if ha == 0 {
		goto L
	}
	bP = c1
M:
	hc = m.G1
	em = 0
	if base.B2i32(hc == em)|base.B2i32(f == em) != 0 {
		goto N
	}
	c2 = bP
O:
	hf = m.G1
	if hf != 0 {
		goto P
	}
	a5 = c2 - 1
Q:
	hg = m.G1
	if hg == 0 {
		goto R
	}
	bQ = bN
	B = bO
S:
	hi = m.G1
	if hi == 0 {
		goto T
	}
	bl = bQ
U:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	ay = a4
W:
	hU = m.G1
	if hU == 0 {
		goto X
	}
	bS = a5
	c8 = bl
Y:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	c9 = ax
aa:
	is = m.G1
	if is == 0 {
		goto ab
	}
	eG = bS
	eH = c8
ac:
	bU = eG
	a6 = eH
	P = ay
	Q = c9
i:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	da = bU
ae:
	ix = m.G1
	if ix == 0 {
		goto af
	}
	bV = da
ag:
	iz = m.G1
	if iz == 0 {
		goto ah
	}
	bW = bV
ai:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
ak:
	eJ = bW
al:
	iD = m.G1
	if iD == 0 {
		goto am
	}
	db = eJ
	az = a6
an:
	iE = m.G1
	if iE == 0 {
		goto ao
	}
	bX = db
ap:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
ar:
	jm = m.G1
	if jm == 0 {
		goto as
	}
	eT = bX
	eU = az
at:
	dh = eT
	V = eU
j:
	jo = m.G1
	if jo != 0 {
		goto au
	}
	W = V&31 - 1
av:
	jp = m.G1
	if jp == 0 {
		goto aw
	}
	aA = W
	eW = B
	eX = P
	aB = z
ax:
	aG = V
	X = eW
	an = eX
	di = Q
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = m.G1
	if jq == 0 {
		goto az
	}
	bn = aG
	b1 = di
aA:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	a7 = b1
aC:
	jx = m.G1
	if jx|a7 == 0 {
		goto aD
	}
	jz = m.G1
	if jz == 0 {
		goto aE
	}
	b2 = aA
	bo = s
aF:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(f == 7) != 0 {
		goto aG
	}
aH:
	jD = m.G1
	if jD == 0 {
		x = c
		y = d
		G = b2
		H = bn
		I = f
		J = X
		v = e
		K = bo
		L = an
		N = a7
		O = aB
		goto b
	}
	b3 = b2
	b4 = bn
	b5 = X
	b6 = bo
	b7 = an
	b8 = a7
	b9 = aB
aI:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
aK:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
aM:
	kM = m.G1
	if kM == 0 {
		goto aN
	}
	dt = b3
	bp = b4
	bq = b5
	br = b6
	bs = b7
	bt = b8
	bu = b9
aO:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	cf = dt
aQ:
	lp = m.G1
	if lp == 0 {
		goto aR
	}
	fn = cf
	fo = bp
	dA = bq
	ad = br
	fp = bs
	ae = bt
	af = bu
aS:
	lq = m.G1
	if lq == 0 {
		goto aT
	}
	ci = fn
	dC = fo
	bc = dA
	ai = fp
aU:
	lv = m.G1
	if lv == 0 {
		goto aV
	}
	fs = ci
	ft = dC
	fu = bc
aW:
	fv = fs
	bw = ft
	bd = fu
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = m.G1
	if lw == 0 {
		goto aY
	}
	ck = fv
aZ:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(f == 11) != 0 {
		goto a0
	}
	cl = ck
a1:
	lB = m.G1
	if lB == 0 {
		goto a2
	}
	dD = cl
	bx = bw
	by = bd
a3:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	cq = dD
a5:
	mg = m.G1
	if mg == 0 {
		goto a6
	}
	fH = cq
	aH = bx
	aI = by
	aJ = ad
	aK = ai
	aL = ae
	aM = af
a7:
	mh = m.G1
	if mh == 0 {
		goto a8
	}
	cr = fH
a9:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
	cs = cr
bb:
	mm = m.G1
	if mm == 0 {
		goto bc
	}
	ct = cs
bd:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(f == 14) != 0 {
		goto be
	}
	cu = ct
bf:
	mr = m.G1
	if mr == 0 {
		goto bg
	}
	fJ = cu
	aN = aH
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
bh:
	ms = m.G1
	if ms == 0 {
		goto bi
	}
	cv = fJ
bj:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(f == 15) != 0 {
		goto bk
	}
	cw = cv
bl:
	mx = m.G1
	if mx == 0 {
		goto bm
	}
	cx = cw
bn:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(f == 16) != 0 {
		goto bo
	}
	cy = cx
bp:
	mC = m.G1
	if mC == 0 {
		goto bq
	}
	fL = cy
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
	aY = aS
br:
	mD = m.G1
	if mD == 0 {
		goto bs
	}
	cz = fL
bt:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 17) != 0 {
		goto bu
	}
	cA = cz
bv:
	mI = m.G1
	if mI == 0 {
		goto bw
	}
	cB = cA
bx:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
	cC = cB
bz:
	mN = m.G1
	if mN == 0 {
		goto bA
	}
	fN = cC
	bA = aT
	fO = aU
	dK = aV
	fP = aW
	Y = aX
	Z = aY
bB:
	mO = m.G1
	if mO == 0 {
		goto bC
	}
	fR = fN
	fS = bA
	fT = fO
	fU = fP
bD:
	fV = fR
	aD = fS
	aZ = fT
	bf = dK
	aj = fU
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = m.G1
	if mR == 0 {
		goto bF
	}
	cD = fV
bG:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 19) != 0 {
		goto bH
	}
	dM = cD
bI:
	mW = m.G1
	if mW != 0 {
		goto bJ
	}
	cE = base.B2i32(dM == 0)
bK:
	mX = m.G1
	if mX == 0 {
		goto bL
	}
	dN = cE
bM:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(f == 20) != 0 {
		goto bN
	}
	bG = bf
bO:
	nG = m.G1
	if nG == 0 {
		goto bP
	}
	cH = dN
	ao = aD
	bH = bG
bQ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
	a0 = aZ
bS:
	nO = m.G1
	if nO == 0 {
		goto bT
	}
	cI = cH
bU:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 22) != 0 {
		goto bV
	}
	bj = bH
bW:
	oB = m.G1
	if oB == 0 {
		goto bX
	}
	cN = cI
bY:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(f == 23) != 0 {
		goto bZ
	}
	bI = aj
b0:
	oG = m.G1
	if oG == 0 {
		goto b1
	}
	bJ = cN
b2:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 24) != 0 {
		goto b3
	}
b4:
	oJ = m.G1
	if oJ == 0 {
		x = c
		y = d
		G = bJ
		H = ao
		I = f
		J = a0
		v = e
		K = bj
		L = bI
		N = Y
		O = Z
		goto b
	}
	cO = bJ
	d3 = ao
	d4 = a0
	cP = bj
	cQ = bI
b5:
	oK = m.G1
	if oK == 0 {
		goto b6
	}
	d6 = d3
	d7 = d4
b7:
	oL = m.G1
	if oL == 0 {
		w = c
		t = d
		T = cO
		R = d6
		C = f
		S = d7
		u = e
		A = cP
		D = cQ
		E = Y
		F = Z
		goto c
	}
	ab = c
	ac = d
	gu = cO
	ap = d6
	aq = f
	ar = d7
	U = e
	cR = cP
	as = cQ
	at = Y
	au = Z
b8:
	oM = m.G1
	if oM == 0 {
		goto b9
	}
	cS = gu
ca:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(aq == 25) != 0 {
		goto cb
	}
	d8 = cS
cc:
	oR = m.G1
	if oR != 0 {
		goto cd
	}
	cT = base.B2i32(d8 == 0)
ce:
	oS = m.G1
	if oS == 0 {
		goto cf
	}
	a3 = cT
	aE = cR
cg:
	oV = m.G1
	if a3 != 0 {
		goto ch
	}
	gv = 1
ci:
	if gv != 0 {
		goto cj
	}
ck:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(aq == 27) != 0 {
		goto cl
	}
cm:
	o1 = m.G1
	if o1 == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	gw = a3
	cU = aE
cn:
	o2 = m.G1
	if o2 == 0 {
		goto co
	}
	cV = gw
cp:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(aq == 28) != 0 {
		goto cq
	}
cr:
	o5 = m.G1
	if o5 == 0 {
		goto cs
	}
	gy = cV
ct:
	w = ab
	t = ac
	T = gy
	R = ap
	C = aq
	S = ar
	u = U
	A = cU
	D = as
	E = at
	F = au
c:
	o6 = m.G1
	if o6 == 0 {
		goto cu
	}
	cW = T
cv:
	o8 = m.G1
	if o8 == 0 {
		goto cw
	}
	bK = cW
	bk = R
	bL = S
cx:
	pb = m.G1
	if bK != 0 {
		goto cy
	}
	gA = 1
cz:
	if gA != 0 {
		goto cA
	}
	ec = bK
cB:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(C == 30) != 0 {
		goto cC
	}
	gE = ec
cD:
	ed = gE
	cX = bk
	cY = bL
k:
	pm = m.G1
	if pm == 0 {
		goto cE
	}
	cZ = ed
cF:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(C == 31) != 0 {
		goto cG
	}
	ee = cZ
cH:
	pr = m.G1
	if base.B2i32(pr == 0)&base.B2i32(ee != 2) != 0 {
		av = u
		aw = A
		goto d
	}
	x = w
	y = t
	G = ee
	H = cX
	I = C
	J = cY
	v = u
	K = A
	L = D
	N = E
	O = F
b:
	ps = m.G1
	if ps == 0 {
		goto cI
	}
	eg = H
	c0 = K
cJ:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(I == 32) != 0 {
		goto cK
	}
	gH = x
cL:
	pw = m.G1
	if pw == 0 {
		goto cM
	}
	gK = c0
cN:
	av = v
	aw = gK
d:
	py = m.G1
	if py == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 40
	gQ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)))
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = gR
	d = g0
	eh = gS
	bN = gT
	bO = gU
	ei = gV
	ej = gW
	a4 = gX
	ax = gY
	z = gZ
	goto G
a:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = r
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = q
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 40
	m.StepsLeft = b
	return 0
H:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	f = g7
	goto I
J:
	g9 = m.G0
	ek = g9 - 48
	m.G0 = ek
	el = 0
	c1 = base.B2i32(c == el)
	e = ek
	s = el
	goto K
L:
	if c1 != 0 {
		av = e
		aw = s
		goto d
	}
	if c&3 != 0 {
		av = e
		aw = s
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = hb
	goto M
N:
	m.StepsLeft = b - 1
	hd = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		g = c
		h = d
		i = bP
		j = bN
		k = bO
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = 0
		goto a
	}
	c2 = hd
	goto O
P:
	a5 = c2
	goto Q
R:
	switch a5 {
	case 0:
		av = e
		aw = s
		goto d
	case 1:
		x = c
		y = d
		G = a5
		H = bN
		I = f
		J = bO
		v = e
		K = s
		L = a4
		N = ax
		O = z
		goto b
	default:
	}
	en = d + 8
	hh = *(*int32)(unsafe.Add(a, uint32(en)))
	bQ = hh
	B = en
	goto S
T:
	if bQ != 0 {
		bU = a5
		a6 = bQ
		P = a4
		Q = ax
		goto i
	}
	bl = d + 12
	goto U
V:
	c3 = 0
	hk = m.G1
	if hk == 2 {
		goto cP
	}
	ep = c3
	c4 = c3
cQ:
	hr = m.G1
	if hr == 2 {
		goto cR
	}
	c5 = c3
cS:
	hy = m.G1
	if hy == 0 {
		goto cT
	}
	bR = ep
cU:
	hA = m.G1
	eq = 0
	if base.B2i32(hA == eq)|base.B2i32(c5 == eq) != 0 {
		goto cV
	}
	ah = bR
cW:
	hD = m.G1
	if hD == 0 {
		goto cX
	}
	c6 = c4
cY:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(c5 == 1) != 0 {
		goto cZ
	}
c0:
	hI = m.G1
	if hI == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ex = 1
	hT = m.G1
	if hT == ex {
		g = c
		h = d
		i = a5
		j = bl
		k = B
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = ex
		goto a
	}
	ay = ew
	goto W
cP:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(eo)))
	hq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = hp
	c4 = hq
	goto cQ
m:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = eu
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	ew = 0
	goto l
cR:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c5 = hx
	goto cS
cT:
	hz = *(*int32)(unsafe.Add(a, _consts[23]))
	bR = hz
	goto cU
cV:
	m.StepsLeft = b - 1
	hB = Fn5542(m, bR, 8, 40)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		es = bR
		et = c4
		eu = 0
		goto m
	}
	ah = hB
	goto cW
cX:
	*(*int64)(unsafe.Add(a, uint32(ah+12))) = 2
	hE = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hE | 16777216
	c6 = ah + 16
	goto cY
cZ:
	m.StepsLeft = b - 1
	hG = Fn9306(m, c6, 19360304, 0)
	a = m.M
	b = m.StepsLeft
	er = 1
	hH = m.G1
	if hH == er {
		es = ah
		et = c6
		eu = er
		goto m
	}
	goto c0
c1:
	hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ | 32768
	m.StepsLeft = b - 1
	Fn5548(m, ah)
	a = m.M
	b = m.StepsLeft
	ew = ah
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(bl))) = ay
	if ay == 0 {
		goto n
	}
	if ay&3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 0
n:
	hV = *(*int32)(unsafe.Add(a, uint32(bl)))
	c7 = hV + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = c7
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	hW = base.B2i32(ey != 1)
	if ey != 1 {
		bU = hW
		a6 = c7
		P = ay
		Q = ax
		goto i
	}
	bS = d + 24
	c8 = c7
	goto Y
Z:
	ez = 0
	hY = m.G1
	if hY == 2 {
		goto c2
	}
	bT = ez
c3:
	h5 = m.G1
	h6 = m.G1
	if h6 == 2 {
		goto c4
	}
	eA = ez
c5:
	if base.B2i32(h5 == 0)|base.B2i32(eA == 0) != 0 {
		goto c6
	}
	eC = bT
c7:
	ig = m.G1
	if ig == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ir = m.G1
	if ir == 1 {
		g = c
		h = d
		i = bS
		j = c8
		k = B
		l = e
		n = s
		o = ay
		p = ax
		q = z
		r = 2
		goto a
	}
	c9 = eE
	goto aa
c2:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bT = h4
	goto c3
c9:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = eB
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + eD
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = bT
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + eD
	eE = 0
	goto o
c4:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	eA = ic
	goto c5
c6:
	eB = 0
	m.StepsLeft = b - 1
	id = Fn3907(m, eB, bT)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto c9
	}
	eC = id
	goto c7
c8:
	eE = eC
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(bS))) = c9
	eF = d + 8
	it = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = eF
	eH = it
	goto ac
ad:
	eI = 1
	m.StepsLeft = b - 1
	iv = Fn9325(m, a6, c, eI)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == eI {
		g = c
		h = d
		i = bU
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 3
		goto a
	}
	da = iv
	goto ae
af:
	if da != 0 {
		av = e
		aw = s
		goto d
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	bV = iy
	goto ag
ah:
	if bV != 0 {
		eJ = bV
		goto al
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bW = iA
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5546(m, bW, c)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		g = c
		h = d
		i = bW
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 4
		goto a
	}
	goto ak
am:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	db = base.B2i32(eK&31 != 26)
	az = eK
	goto an
ao:
	if db == 0 {
		goto da
	}
db:
	eL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iG = base.B2i32(eL&67633150 == 0)
	if eL&67633150 == 0 {
		dh = iG
		V = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bX = e + 36
	goto ap
da:
	iF = base.B2i32(az&127002 != 53274)
	if az&127002 != 53274 {
		dh = iF
		V = az
		goto j
	}
	goto db
aq:
	dc = 0
	iI = m.G1
	if iI == 2 {
		goto dc
	}
	am = c
	bm = 3949
	bZ = bX
	eM = dc
dd:
	iR = m.G1
	if iR == 2 {
		goto de
	}
	dd = dc
df:
	iY = m.G1
	if iY == 0 {
		goto dg
	}
	aF = eM
	eO = dc
dh:
	i0 = m.G1
	if i0 == 0 {
		goto di
	}
dj:
	i5 = m.G1
	eP = 0
	if base.B2i32(i5 == eP)|base.B2i32(dd == eP) != 0 {
		goto dk
	}
dl:
	i7 = m.G1
	if i7 == 0 {
		goto p
	}
q:
	i8 = m.G1
	if i8 == 0 {
		goto dm
	}
	de = bm
dn:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(dd == 1) != 0 {
		goto do
	}
p:
	jb = m.G1
	if jb == 0 {
		goto dp
	}
r:
	jl = m.G1
	if jl == 1 {
		g = c
		h = d
		i = bX
		j = az
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 5
		goto a
	}
	goto ar
dc:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bY)))
	iO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	am = iN
	bm = iO
	bZ = iP
	eM = iQ
	goto dd
s:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = eS
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = am
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aF
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 16
	goto r
de:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dd = iX
	goto df
dg:
	iZ = m.G0
	eN = iZ - 16
	m.G0 = eN
	aF = eN
	eO = base.B2i32(am == 0)
	goto dh
di:
	if eO != 0 {
		goto e
	}
	if am&3 != 0 {
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if i1&30 != 2 {
		goto e
	}
	gL = *(*int64)(unsafe.Add(a, uint32(am+80)))
	if gL == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	i4 = Fn4304(m, gL)
	a = m.M
	b = m.StepsLeft
	if i4 == 0 {
		goto q
	}
e:
	goto dj
dq:
	i2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if i2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i3 = Fn8268(m)
	a = m.M
	b = m.StepsLeft
	if i3 != 0 {
		goto e
	}
	goto q
dk:
	eQ = 1
	m.StepsLeft = b - 1
	Fn10591(m, am, bm, bZ, eQ)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == eQ {
		eR = bm
		eS = 0
		goto s
	}
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = am
	de = aF + 4
	goto dn
do:
	df = 1
	m.StepsLeft = b - 1
	Fn10591(m, am, 4903, de, df)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == df {
		eR = de
		eS = df
		goto s
	}
	goto p
dp:
	m.G0 = aF + 16
	goto r
as:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if dg != 0 {
		x = c
		y = d
		G = dg
		H = az
		I = f
		J = B
		v = e
		K = s
		L = P
		N = Q
		O = z
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = dg
	eU = jn
	goto at
au:
	W = dh
	goto av
aw:
	switch W {
	case 0, 3, 4, 5, 9, 19:
		w = c
		t = d
		T = W
		R = V
		C = f
		S = B
		u = e
		A = s
		D = P
		E = Q
		F = z
		goto c
	default:
		b3 = W
		b4 = V
		b5 = B
		b6 = s
		b7 = P
		b8 = Q
		b9 = z
		goto aI
	case 6:
	case 7:
		ab = c
		ac = d
		gu = W
		ap = V
		aq = f
		ar = B
		U = e
		cR = s
		as = P
		at = Q
		au = z
		goto b8
	case 8:
		fN = W
		bA = V
		fO = B
		dK = s
		fP = P
		Y = Q
		Z = z
		goto bB
	case 11:
		fn = W
		fo = V
		dA = B
		ad = s
		fp = P
		ae = Q
		af = z
		goto aS
	case 12:
		fL = W
		aT = V
		aU = B
		aV = s
		aW = P
		aX = Q
		aY = z
		goto br
	case 13:
		fH = W
		aH = V
		aI = B
		aJ = s
		aK = P
		aL = Q
		aM = z
		goto a7
	case 14:
		fJ = W
		aN = V
		aO = B
		aP = s
		aQ = P
		aR = Q
		aS = z
		goto bh
	case 25:
		dt = W
		bp = V
		bq = B
		br = s
		bs = P
		bt = Q
		bu = z
		goto aO
	}
	eV = 0
	aA = c + 12
	eW = eV
	eX = eV
	aB = c + 20
	goto ax
az:
	if aG&8192 == 0 {
		goto dr
	}
	eY = base.B2i32(uint32(int32(uint32(aG)>>15)&127) <= uint32(X))
	if uint32(int32(uint32(aG)>>15)&127) <= uint32(X) {
		w = c
		t = d
		T = aA
		R = eY
		C = f
		S = X
		u = e
		A = s
		D = an
		E = aA
		F = aB
		goto c
	}
	eZ = eY
	e0 = aA
ds:
	jt = *(*int32)(unsafe.Add(a, uint32(an+e0)))
	bn = eZ
	b1 = jt
	goto aA
dr:
	jr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if jr <= X {
		w = c
		t = d
		T = aA
		R = aG
		C = f
		S = X
		u = e
		A = s
		D = an
		E = di
		F = aB
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(aB)))
	eZ = aG
	e0 = js
	goto ds
aB:
	m.StepsLeft = b - 1
	jv = Fn8304(m, b1, d)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		g = c
		h = d
		i = aA
		j = bn
		k = X
		l = e
		n = s
		o = an
		p = b1
		q = aB
		r = 6
		goto a
	}
	a7 = jv
	goto aC
aD:
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = jy
	X = X + 1
	an = an + 4
	di = a7
	goto ay
aE:
	e1 = d + 16
	jA = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	b2 = e1
	bo = jA
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8297(m, bo, 16895145, e)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = c
		h = d
		i = b2
		j = bn
		k = X
		l = e
		n = bo
		o = an
		p = a7
		q = aB
		r = 7
		goto a
	}
	goto aH
aJ:
	dj = 0
	jF = m.G1
	if jF == 2 {
		goto dt
	}
	ca = c
	dk = 16909721
	dl = 2088
	dm = 16780723
	e2 = dj
	e3 = dj
du:
	jQ = m.G1
	if jQ == 2 {
		goto dv
	}
	dn = dj
dw:
	jX = m.G1
	if jX == 0 {
		goto dx
	}
	aC = e2
	dp = e3
dy:
	jZ = m.G1
	e4 = 0
	if base.B2i32(jZ == e4)|base.B2i32(dn == e4) != 0 {
		goto dz
	}
	dq = ca
dA:
	j2 = m.G1
	if j2 == 0 {
		goto dB
	}
	dr = dq
dC:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(dn == 1) != 0 {
		goto dD
	}
dE:
	j7 = m.G1
	if j7 == 0 {
		goto dF
	}
t:
	kh = m.G1
	if kh == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 8
		goto a
	}
	goto aK
dt:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 24
	jJ = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(a8)))
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	jP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ca = jK
	dk = jP
	dl = jL
	dm = jM
	e2 = jN
	e3 = jO
	goto du
u:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = e7
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dp
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 24
	goto t
dv:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	dn = jW
	goto dw
dx:
	jY = m.G0
	do = jY - 272
	m.G0 = do
	aC = do
	dp = do + 16
	goto dy
dz:
	m.StepsLeft = b - 1
	j0 = Fn5728(m, dp, 256, ca)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		e6 = ca
		e7 = 0
		goto u
	}
	dq = j0
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	j3 = *(*int32)(unsafe.Add(a, _consts[54]))
	dr = j3
	goto dC
dD:
	m.StepsLeft = b - 1
	j5 = Fn12569(m, dr, 17001388, aC)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	j6 = m.G1
	if j6 == e5 {
		e6 = dr
		e7 = e5
		goto u
	}
	goto dE
dF:
	m.G0 = aC + 272
	goto t
aL:
	e8 = 0
	kj = m.G1
	if kj == 2 {
		goto dG
	}
	ds = 16883729
	cb = e8
dH:
	kq = m.G1
	if kq == 2 {
		goto dI
	}
	fa = e8
dJ:
	kx = m.G1
	if kx == 0 {
		goto dK
	}
dL:
	kz = m.G1
	fc = 0
	if base.B2i32(kz == fc)|base.B2i32(fa == fc) != 0 {
		goto dM
	}
dN:
	kB = m.G1
	if kB == 0 {
		goto dO
	}
dP:
	kL = m.G1
	if kL == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 9
		goto a
	}
	goto aM
dG:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(e9)))
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ds = ko
	cb = kp
	goto dH
dQ:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ds
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = cb
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	goto dP
dI:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	fa = kw
	goto dJ
dK:
	ky = m.G0
	fb = ky - 16
	m.G0 = fb
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = cb
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn5007(m, ds, cb)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto dQ
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fe = 0
	kO = m.G1
	if kO == 2 {
		goto dR
	}
	cc = c
	dv = d
	ff = fe
dS:
	kW = m.G1
	if kW == 2 {
		goto dT
	}
	dw = fe
dU:
	k3 = m.G1
	if k3 == 0 {
		goto dV
	}
	cd = dv
	ba = ff
dW:
	k6 = m.G1
	if k6 == 0 {
		goto dX
	}
	ce = cd
dY:
	k7 = m.G1
	fg = 0
	if base.B2i32(k7 == fg)|base.B2i32(dw == fg) != 0 {
		goto dZ
	}
d0:
	k9 = m.G1
	if k9 == 0 {
		goto v
	}
	fh = ce
d1:
	la = m.G1
	if la != 0 {
		goto d2
	}
	dy = ba + 4
d3:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(dw == 1) != 0 {
		goto d4
	}
v:
	ld = m.G1
	if ld == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lo = m.G1
	if lo == 1 {
		g = c
		h = d
		i = dt
		j = bp
		k = bq
		l = e
		n = br
		o = bs
		p = bt
		q = bu
		r = 10
		goto a
	}
	cf = fl
	goto aQ
dR:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 12
	kS = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(du)))
	kU = *(*int32)(unsafe.Add(a, uint32(du)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(du)+8))
	cc = kT
	dv = kU
	ff = kV
	goto dS
x:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = fk
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = cc
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = ba
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fl = 0
	goto w
dT:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	dw = k2
	goto dU
dV:
	k4 = m.G0
	bv = k4 - 16
	m.G0 = bv
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dx
	m.StepsLeft = b - 1
	k5 = Fn11373(m)
	a = m.M
	b = m.StepsLeft
	cd = base.B2i32(k5 == dx)
	ba = bv
	goto dW
dX:
	if cd != 0 {
		fh = cd
		goto d1
	}
	ce = ba + 4
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn5721(m, cc, 3982, ce)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		fj = ce
		fk = 0
		goto x
	}
	goto d0
d2:
	dy = fh
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn5719(m, cc, 3982, dy)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lc = m.G1
	if lc == fi {
		fj = dy
		fk = fi
		goto x
	}
	goto v
d5:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	m.G0 = ba + 16
	fl = le
	goto w
aR:
	fm = base.B2i32(cf == 0)
	if cf == 0 {
		w = c
		t = d
		T = fm
		R = bp
		C = f
		S = bq
		u = e
		A = br
		D = bs
		E = bt
		F = bu
		goto c
	}
	x = c
	y = d
	G = fm
	H = bp
	I = f
	J = bq
	v = e
	K = br
	L = bs
	N = bt
	O = bu
	goto b
aT:
	fq = c + 20
	dB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dB&1 == 0 {
		goto d6
	}
	bb = fq
d7:
	ls = base.B2i32(bb == 0)
	if bb == 0 {
		w = c
		t = d
		T = ls
		R = dB
		C = f
		S = dA
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	cg = dB & -2
	ch = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	lt = base.B2i32(ch == 0)
	if ch == 0 {
		w = c
		t = d
		T = lt
		R = cg
		C = f
		S = ch
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cg+61))))
	ci = base.B2i32(lu&64 == 0)
	dC = cg
	bc = ch
	ai = bb
	goto aU
d6:
	lr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bb = lr
	goto d7
aV:
	if ci != 0 {
		dD = ci
		bx = dC
		by = bc
		goto a3
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bc)))
	fr = base.B2i32(cj == -1)
	if cj == -1 {
		w = c
		t = d
		T = fr
		R = cj
		C = f
		S = bc
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	fs = fr
	ft = cj
	fu = bc + 4
	goto aW
aY:
	lx = *(*int32)(unsafe.Add(a, uint32(bw+ai)))
	ck = lx
	goto aZ
a0:
	m.StepsLeft = b - 1
	lz = Fn8304(m, ck, d)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = c
		h = d
		i = ck
		j = bw
		k = bd
		l = e
		n = ad
		o = ai
		p = ae
		q = af
		r = 11
		goto a
	}
	cl = lz
	goto a1
a2:
	if cl != 0 {
		x = c
		y = d
		G = cl
		H = bw
		I = f
		J = bd
		v = e
		K = ad
		L = ai
		N = ae
		O = af
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	fw = bd + 4
	fx = base.B2i32(cm == -1)
	if cm == -1 {
		w = c
		t = d
		T = fx
		R = cm
		C = f
		S = fw
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	fv = fx
	bw = cm
	bd = fw
	goto aX
a4:
	fy = 0
	lD = m.G1
	if lD == 2 {
		goto d8
	}
	cn = c
	dF = d
	fz = fy
d9:
	lL = m.G1
	if lL == 2 {
		goto ea
	}
	dG = fy
eb:
	lS = m.G1
	if lS == 0 {
		goto ec
	}
	co = dF
	be = fz
ed:
	lV = m.G1
	if lV == 0 {
		goto ee
	}
	cp = co
ef:
	lW = m.G1
	fA = 0
	if base.B2i32(lW == fA)|base.B2i32(dG == fA) != 0 {
		goto eg
	}
eh:
	lY = m.G1
	if lY == 0 {
		goto y
	}
	fB = cp
ei:
	lZ = m.G1
	if lZ != 0 {
		goto ej
	}
	dI = be + 4
ek:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(dG == 1) != 0 {
		goto el
	}
y:
	l4 = m.G1
	if l4 == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mf = m.G1
	if mf == 1 {
		g = c
		h = d
		i = dD
		j = bx
		k = by
		l = e
		n = ad
		o = ai
		p = ae
		q = af
		r = 12
		goto a
	}
	cq = fF
	goto a5
d8:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 12
	lH = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(dE)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	cn = lI
	dF = lJ
	fz = lK
	goto d9
A:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = fE
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = cn
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = be
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 12
	fF = 0
	goto z
ea:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	dG = lR
	goto eb
ec:
	lT = m.G0
	bz = lT - 16
	m.G0 = bz
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dH
	m.StepsLeft = b - 1
	lU = Fn11373(m)
	a = m.M
	b = m.StepsLeft
	co = base.B2i32(lU == dH)
	be = bz
	goto ed
ee:
	if co != 0 {
		fB = co
		goto ei
	}
	cp = be + 4
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5721(m, cn, 3982, cp)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		fD = cp
		fE = 0
		goto A
	}
	goto eh
ej:
	dI = fB
	goto ek
el:
	m.StepsLeft = b - 1
	Fn5719(m, cn, 3982, dI)
	a = m.M
	b = m.StepsLeft
	fC = 1
	l3 = m.G1
	if l3 == fC {
		fD = dI
		fE = fC
		goto A
	}
	goto y
em:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	m.G0 = be + 16
	fF = l5
	goto z
a6:
	fG = base.B2i32(cq == 0)
	if cq == 0 {
		w = c
		t = d
		T = fG
		R = bx
		C = f
		S = by
		u = e
		A = ad
		D = ai
		E = ae
		F = af
		goto c
	}
	x = c
	y = d
	G = fG
	H = bx
	I = f
	J = by
	v = e
	K = ad
	L = ai
	N = ae
	O = af
	goto b
a8:
	mi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cr = mi
	goto a9
ba:
	m.StepsLeft = b - 1
	mk = Fn8304(m, cr, d)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		g = c
		h = d
		i = cr
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 13
		goto a
	}
	cs = mk
	goto bb
bc:
	if cs != 0 {
		x = c
		y = d
		G = cs
		H = aH
		I = f
		J = aI
		v = e
		K = aJ
		L = aK
		N = aL
		O = aM
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ct = mn
	goto bd
be:
	m.StepsLeft = b - 1
	mp = Fn8304(m, ct, d)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		g = c
		h = d
		i = ct
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 14
		goto a
	}
	cu = mp
	goto bf
bg:
	fI = base.B2i32(cu == 0)
	if cu == 0 {
		w = c
		t = d
		T = fI
		R = aH
		C = f
		S = aI
		u = e
		A = aJ
		D = aK
		E = aL
		F = aM
		goto c
	}
	x = c
	y = d
	G = fI
	H = aH
	I = f
	J = aI
	v = e
	K = aJ
	L = aK
	N = aL
	O = aM
	goto b
bi:
	mt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cv = mt
	goto bj
bk:
	m.StepsLeft = b - 1
	mv = Fn8304(m, cv, d)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		g = c
		h = d
		i = cv
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 15
		goto a
	}
	cw = mv
	goto bl
bm:
	if cw != 0 {
		x = c
		y = d
		G = cw
		H = aN
		I = f
		J = aO
		v = e
		K = aP
		L = aQ
		N = aR
		O = aS
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cx = my
	goto bn
bo:
	m.StepsLeft = b - 1
	mA = Fn8304(m, cx, d)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		g = c
		h = d
		i = cx
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 16
		goto a
	}
	cy = mA
	goto bp
bq:
	fK = base.B2i32(cy == 0)
	if cy == 0 {
		w = c
		t = d
		T = fK
		R = aN
		C = f
		S = aO
		u = e
		A = aP
		D = aQ
		E = aR
		F = aS
		goto c
	}
	x = c
	y = d
	G = fK
	H = aN
	I = f
	J = aO
	v = e
	K = aP
	L = aQ
	N = aR
	O = aS
	goto b
bs:
	mE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cz = mE
	goto bt
bu:
	m.StepsLeft = b - 1
	mG = Fn8304(m, cz, d)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = c
		h = d
		i = cz
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 17
		goto a
	}
	cA = mG
	goto bv
bw:
	if cA != 0 {
		x = c
		y = d
		G = cA
		H = aT
		I = f
		J = aU
		v = e
		K = aV
		L = aW
		N = aX
		O = aY
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cB = mJ
	goto bx
by:
	m.StepsLeft = b - 1
	mL = Fn8304(m, cB, d)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		g = c
		h = d
		i = cB
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 18
		goto a
	}
	cC = mL
	goto bz
bA:
	fM = base.B2i32(cC == 0)
	if cC == 0 {
		w = c
		t = d
		T = fM
		R = aT
		C = f
		S = aU
		u = e
		A = aV
		D = aW
		E = aX
		F = aY
		goto c
	}
	x = c
	y = d
	G = fM
	H = aT
	I = f
	J = aU
	v = e
	K = aV
	L = aW
	N = aX
	O = aY
	goto b
bC:
	if bA&1040384 != 0 {
		goto en
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = mP
	dL = mQ
eo:
	fQ = base.B2i32(bB <= 0)
	if bB <= 0 {
		w = c
		t = d
		T = fQ
		R = bA
		C = f
		S = bB
		u = e
		A = dK
		D = dL
		E = Y
		F = Z
		goto c
	}
	fR = fQ
	fS = 0
	fT = bB
	fU = dL
	goto bD
en:
	bB = int32(uint32(bA)>>13) & 127
	dL = c + 16
	goto eo
bF:
	mS = *(*int32)(unsafe.Add(a, uint32(aD+aj)))
	cD = mS
	goto bG
bH:
	m.StepsLeft = b - 1
	mU = Fn8304(m, cD, d)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = c
		h = d
		i = cD
		j = aD
		k = aZ
		l = e
		n = bf
		o = aj
		p = Y
		q = Z
		r = 19
		goto a
	}
	dM = mU
	goto bI
bJ:
	cE = dM
	goto bK
bL:
	if cE != 0 {
		cO = cE
		d3 = aD
		d4 = aZ
		cP = bf
		cQ = aj
		goto b5
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fX = base.B2i32(fW == 0)
	if fW == 0 {
		x = c
		y = d
		G = fX
		H = aD
		I = f
		J = aZ
		v = e
		K = bf
		L = aj
		N = Y
		O = Z
		goto b
	}
	dN = fX
	goto bM
bN:
	bC = 0
	mZ = m.G1
	if mZ == 2 {
		goto ep
	}
	bg = c
	fY = bC
	dO = bC
	fZ = bC
	dP = bC
eq:
	m9 = m.G1
	if m9 == 2 {
		goto er
	}
	dQ = bC
es:
	ng = m.G1
	if ng == 0 {
		goto et
	}
	cF = fY
	bh = fZ
eu:
	nj = m.G1
	f1 = 0
	if base.B2i32(nj == f1)|base.B2i32(dQ == f1) != 0 {
		goto ev
	}
	bE = dO
ew:
	nm = m.G1
	if nm == 0 {
		goto ex
	}
	dS = cF
	dT = dP
ey:
	np = m.G1
	if np == 0 {
		goto ez
	}
	cG = bE
eA:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(dQ == 1) != 0 {
		goto eB
	}
eC:
	nu = m.G1
	if nu == 0 {
		goto eD
	}
	f6 = cG
eE:
	nv = m.G1
	if nv == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nF = m.G1
	if nF == 1 {
		g = c
		h = d
		i = dN
		j = aD
		k = aZ
		l = e
		n = bf
		o = aj
		p = Y
		q = Z
		r = 20
		goto a
	}
	bG = gb
	goto bO
ep:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 20
	m3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	m5 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bg = m4
	fY = m8
	dO = m7
	fZ = m5
	dP = m6
	goto eq
C:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ga
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bg
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = f9
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 20
	gb = 0
	goto B
er:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	dQ = nf
	goto es
et:
	nh = m.G0
	f0 = nh - 16
	m.G0 = f0
	m.StepsLeft = b - 1
	ni = Fn7518(m, bg)
	a = m.M
	b = m.StepsLeft
	cF = ni
	bh = f0
	goto eu
ev:
	m.StepsLeft = b - 1
	nk = Fn9800(m, cF)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f7 = cF
		f8 = dO
		f9 = dP
		ga = 0
		goto C
	}
	bE = nk
	goto ew
ex:
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if f2&1040384 != 0 {
		goto eG
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	f3 = nn
eH:
	f4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if f4&8192 != 0 {
		goto eI
	}
	no = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	dR = no
eJ:
	dS = dR
	dT = base.B2i32(f3 == dR)
	goto ey
eG:
	f3 = int32(uint32(f2)>>13) & 127
	goto eH
eI:
	dR = int32(uint32(f4)>>15) & 127
	goto eJ
ez:
	if dT != 0 {
		f6 = bE
		goto eE
	}
	nq = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	nr = Fn9803(m, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(bh))) = dS
	cG = nq
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn4979(m, cG, 16966143, bh)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	nt = m.G1
	if nt == f5 {
		f7 = dS
		f8 = cG
		f9 = dT
		ga = f5
		goto C
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	m.G0 = bh + 16
	gb = f6
	goto B
bP:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if nH&32 != 0 {
		goto eK
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	gc = nI
eL:
	nJ = *(*int32)(unsafe.Add(a, uint32(gc+aD)))
	gd = d + 16
	nK = *(*int32)(unsafe.Add(a, uint32(gd)))
	cH = nJ
	ao = nK
	bH = gd
	goto bQ
eK:
	gc = bG + 12
	goto eL
bR:
	m.StepsLeft = b - 1
	nM = Fn8293(m, cH, ao)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = c
		h = d
		i = cH
		j = ao
		k = aZ
		l = e
		n = bH
		o = aj
		p = Y
		q = Z
		r = 21
		goto a
	}
	a0 = nM
	goto bS
bT:
	nP = *(*int32)(unsafe.Add(a, uint32(bH)))
	cI = nP
	goto bU
bV:
	ge = 0
	nR = m.G1
	if nR == 2 {
		goto eM
	}
	a1 = c
	a2 = cI
	gf = ge
eN:
	nZ = m.G1
	if nZ == 2 {
		goto eO
	}
	cJ = ge
eP:
	n6 = m.G1
	if n6 == 0 {
		goto eQ
	}
	cK = a1
	dV = gf
eR:
	n8 = m.G1
	gh = 0
	if base.B2i32(n8 == gh)|base.B2i32(cJ == gh) != 0 {
		goto eS
	}
	aa = cK
eT:
	ob = m.G1
	if ob == 0 {
		goto eU
	}
	cL = dV
eV:
	og = m.G1
	if og == 0 {
		goto eW
	}
	dW = a2
eX:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(cJ == 1) != 0 {
		goto eY
	}
	dX = dW
eZ:
	om = m.G1
	if dX != 0 {
		goto e0
	}
	gn = 1
e1:
	if gn == 0 {
		cM = aa
		goto g
	}
	gp = dX
e2:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(cJ == 2) != 0 {
		goto e3
	}
	gq = aa
e4:
	cM = gq
g:
	oq = m.G1
	if oq == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	oA = m.G1
	if oA == 1 {
		g = c
		h = d
		i = cI
		j = ao
		k = a0
		l = e
		n = bH
		o = aj
		p = Y
		q = Z
		r = 22
		goto a
	}
	bj = gr
	goto bW
eM:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 12
	nV = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(dU)))
	nX = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	a1 = nW
	a2 = nY
	gf = nX
	goto eN
h:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = d1
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = dY
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 12
	gr = 0
	goto D
eO:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	cJ = n5
	goto eP
eQ:
	if a1 == 0 {
		goto E
	}
	if a1&3 != 0 {
		goto E
	}
	bi = a1 + 4
f:
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	cK = n7
	dV = bi
	goto eR
E:
	switch a1 {
	case 0:
		bi = 20116836
		goto f
	default:
	case 2:
		goto e6
	case 6:
		goto e7
	}
	if a1&1 != 0 {
		goto e8
	}
	gg = 20118364
e9:
	bi = gg
	goto f
e7:
	bi = 20116832
	goto f
e6:
	bi = 20116828
	goto f
e8:
	gg = 20116764
	goto e9
eS:
	m.StepsLeft = b - 1
	n9 = Fn10508(m, cK)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		dY = cK
		dZ = a2
		d0 = dV
		d1 = 0
		goto h
	}
	aa = n9
	goto eT
eU:
	gi = aa + 16
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if oc&32 != 0 {
		goto fa
	}
	gj = gi
fb:
	oe = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	m.StepsLeft = b - 1
	of = Fn12596(m, gj, 0, oe)
	a = m.M
	b = m.StepsLeft
	cL = of
	goto eV
fa:
	od = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = od
	goto fb
eW:
	if cL != 0 {
		gp = a2
		goto e2
	}
	m.StepsLeft = b - 1
	oh = Fn11373(m)
	a = m.M
	b = m.StepsLeft
	if oh == 0 {
		goto fc
	}
	gl = a2
fd:
	dW = gl
	goto eX
fc:
	if a2 == 0 {
		cM = aa
		goto g
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a2+17))))
	oi = base.B2i32(gk != 1)
	if gk != 1 {
		cM = aa
		goto g
	}
	gl = oi
	goto fd
eY:
	m.StepsLeft = b - 1
	ok = Fn9433(m, aa)
	a = m.M
	b = m.StepsLeft
	gm = 1
	ol = m.G1
	if ol == gm {
		dY = aa
		dZ = dW
		d0 = cL
		d1 = gm
		goto h
	}
	dX = ok
	goto eZ
e0:
	gn = om
	goto e1
e3:
	m.StepsLeft = b - 1
	oo = Fn9578(m, aa)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		dY = aa
		dZ = gp
		d0 = cL
		d1 = 2
		goto h
	}
	gq = oo
	goto e4
e5:
	gr = cM
	goto D
bX:
	oC = *(*int32)(unsafe.Add(a, _consts[56]))
	cN = oC
	goto bY
bZ:
	m.StepsLeft = b - 1
	oE = Fn7537(m, c, cN)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		g = c
		h = d
		i = cN
		j = ao
		k = a0
		l = e
		n = bj
		o = aj
		p = Y
		q = Z
		r = 23
		goto a
	}
	bI = oE
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a0
	if bI != 0 {
		goto fe
	}
	gs = 17014971
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gs
	bJ = e + 16
	goto b2
fe:
	gs = 16962031
	goto ff
b3:
	m.StepsLeft = b - 1
	Fn8297(m, ao, 16819868, bJ)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		g = c
		h = d
		i = bJ
		j = ao
		k = a0
		l = e
		n = bj
		o = bI
		p = Y
		q = Z
		r = 24
		goto a
	}
	goto b4
b6:
	gt = d3 + 4
	d5 = d4 - 1
	if d5 != 0 {
		fV = cO
		aD = gt
		aZ = d5
		bf = cP
		aj = cQ
		goto bE
	}
	d6 = gt
	d7 = d5
	goto b7
b9:
	oN = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cS = oN
	goto ca
cb:
	m.StepsLeft = b - 1
	oP = Fn8304(m, cS, ac)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		g = ab
		h = ac
		i = cS
		j = ap
		k = ar
		l = U
		n = cR
		o = as
		p = at
		q = au
		r = 25
		goto a
	}
	d8 = oP
	goto cc
cd:
	cT = d8
	goto ce
cf:
	if cT != 0 {
		gw = cT
		cU = cR
		goto cn
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	a3 = base.B2i32(oU&64 == 0)
	aE = oT
	goto cg
ch:
	gv = oV
	goto ci
cj:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(aq == 26) != 0 {
		goto fg
	}
fh:
	oY = m.G1
	if oY == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	goto ck
fg:
	m.StepsLeft = b - 1
	Fn8297(m, aE, 16908429, 0)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 26
		goto a
	}
	goto fh
cl:
	m.StepsLeft = b - 1
	Fn8297(m, aE, 16868313, 0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 27
		goto a
	}
	goto cm
co:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = gx
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = gx
	cV = U + 36
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5884(m, ab, 3950, cV)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		g = ab
		h = ac
		i = cV
		j = ap
		k = ar
		l = U
		n = cU
		o = as
		p = at
		q = au
		r = 28
		goto a
	}
	goto cr
cs:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+36)))
	if d9 != 0 {
		x = ab
		y = ac
		G = d9
		H = ap
		I = aq
		J = ar
		v = U
		K = cU
		L = as
		N = at
		O = au
		goto b
	}
	gy = d9
	goto ct
cu:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+28))))
	cW = base.B2i32(o7 != 1)
	goto cv
cw:
	if cW != 0 {
		ed = cW
		cX = R
		cY = S
		goto k
	}
	gz = t + 24
	o9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(t+29))))
	bK = base.B2i32(pa != 1)
	bk = o9
	bL = gz
	goto cx
cy:
	gA = pb
	goto cz
cA:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(C == 29) != 0 {
		goto fi
	}
	gB = bK
fj:
	pf = m.G1
	if pf == 0 {
		goto fk
	}
	ec = gB
	goto cB
fi:
	m.StepsLeft = b - 1
	pd = Fn3927(m, bk, 2)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		g = w
		h = t
		i = bK
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 29
		goto a
	}
	gB = pd
	goto fj
fk:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bM
	gC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gC&8192 != 0 {
		goto fl
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	ph = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	ea = pg
	eb = ph
fm:
	*(*int32)(unsafe.Add(a, uint32(eb+ea<<2-4))) = w
	gD = u + 36
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = gD
	pi = *(*int32)(unsafe.Add(a, uint32(gD)))
	ed = pi
	cX = eb
	cY = ea
	goto k
fl:
	ea = int32(uint32(gC)>>15) & 127
	eb = bM + 12
	goto fm
cC:
	m.StepsLeft = b - 1
	pk = Fn3927(m, bk, w)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		g = w
		h = t
		i = ec
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 30
		goto a
	}
	gE = pk
	goto cD
cE:
	pn = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cZ = pn
	goto cF
cG:
	m.StepsLeft = b - 1
	pp = m.T0[cZ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		g = w
		h = t
		i = cZ
		j = cX
		k = cY
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 31
		goto a
	}
	ee = pp
	goto cH
cI:
	ef = 1
	gF = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if gF == 0 {
		av = v
		aw = ef
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF+12)))
	if gG == 0 {
		av = v
		aw = ef
		goto d
	}
	eg = gG
	c0 = ef
	goto cJ
cK:
	m.StepsLeft = b - 1
	pu = Fn9322(m, eg, x, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		g = x
		h = y
		i = G
		j = eg
		k = J
		l = v
		n = c0
		o = L
		p = N
		q = O
		r = 32
		goto a
	}
	gH = pu
	goto cL
cM:
	if gH == 0 {
		av = v
		aw = c0
		goto d
	}
	gI = 16
	px = *(*int32)(unsafe.Add(a, uint32(y+gI)))
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(px+gI))) = uint8(gJ)
	gK = gJ
	goto cN
cO:
	m.G0 = av + 48
	m.StepsLeft = b
	return aw
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, h, V, W, X, Y, Z, c, d, p, B int32
	var C, aa, ab, ac, ad, ae, af, ag, D, ah, i, u, ai, E, e, v int32
	var aj, ak, F, al, q, w, j, k, x, r, am, G, an, ao, H, ap int32
	var y, z, A, aq, f, I, J, s, K, L, N, l, g, ar, O, P int32
	var t, as, at, au, av, aw, ax, ay, n, az, aA, aB int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	c = l0
	d = l1
	p = l2
	B = o
	C = o
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	D = o
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	i = B
	u = C
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	e = u
	v = o
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	F = v
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	k = c
	x = i
	r = e
o:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(D == G) != 0 {
		goto p
	}
	H = p
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	y = k
	z = x
	A = r
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	L = y
	N = z
u:
	l = L
	g = N
a:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	P = g
w:
	t = P
b:
	as = m.G1
	if as == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = V
	d = W
	p = X
	B = Z
	C = Y
	goto e
y:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	D = ag
	goto g
h:
	i = 0
	u = base.B2i32(uint32(d) <= uint32(c))
	goto i
j:
	if u != 0 {
		t = i
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = E
	v = base.B2i32(uint32(E-127) < 4294967202)
	goto k
l:
	if v != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e-32)>>3)&536870908)+uint32(_consts[57])))
	if int32(uint32(ak)>>(uint(e)%32))&1 != 0 {
		l = c + 1
		g = 0
		goto a
	}
z:
	F = base.B2i32(e != 45)
	goto m
n:
	if F != 0 {
		y = c
		z = i
		A = e
		goto s
	}
	q = c + 1
	if uint32(d) <= uint32(q) {
		t = i
		goto b
	}
	w = 0
	j = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if j < w {
		goto c
	}
	if j == 95 {
		goto c
	}
	if uint32((j-48)&255) < 10 {
		goto c
	}
	if 25 < uint32((j&-33-65)&255) {
		l = q
		g = w
		goto a
	}
c:
	k = q
	x = w
	r = j
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn4547(m, k, d, p)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto y
	}
	H = an
	goto q
r:
	l = k + H
	g = int32(uint32(r&128) >> 7)
	goto a
t:
	if uint32(A-58) < 4294967286 {
		t = z
		goto b
	}
	f = y + 1
	I = 0
	J = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(J) < 0 {
		goto B
	}
	s = I
C:
	if uint32(d) <= uint32(f) {
		l = f
		g = s
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4294967285 < uint32(K-58) {
		f = f + 1
		I = s
		J = K
		goto A
	}
	L = f
	N = s
	goto u
B:
	s = 1
	goto C
v:
	if l == d {
		goto D
	}
	O = 0
E:
	P = O
	goto w
D:
	O = g + 1
	goto E
x:
	m.StepsLeft = b
	return t
}
func Fn10831(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i6, i7, i8, i9, ja, A, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, d, r, eD, bl, aH, eE, z, E, f, g, jl, jm, jn, jo, jp int32
	var jq, jr, e, js, jt, eF, aI, ju, cO, eG, cP, eH, jv, bm, jw, cQ int32
	var jx, jy, bn, bo, jz, jA, jB, jC, jD, bp, jE, jF, eI, jG, al, cR int32
	var c, jH, jI, bq, jJ, br, jK, eJ, aJ, jL, jM, jN, jO, jP, bs, jQ int32
	var jR, jS, jT, bt, eK, eL, eM, jU, jV, jW, jX, jY, jZ, j0, eN, j1 int32
	var j2, cS, eO, eP, eQ, eR, eS, j3, bu, j4, eT, bv, eU, bw, j5, eV int32
	var j6, eW, eX, eY, eZ, e0, j7, cT, cU, j8, e1, cV, j9, ka, kb, kc int32
	var kd, ke, kf, kg, bx, kh, ki, kj, kk, e2, kl, km, cW, kn, e3, ko int32
	var by, kp, cX, e4, kq, e5, u, aK, bz, kr, e6, ks, cY, kt, ku, kv int32
	var kw, kx, e7, ky, kz, e8, e9, kA, kB, kC, kD, kE, kF, kG, fa, kH int32
	var kI, fb, kJ, bA, bB, kK, kL, fc, bC, kM, fd, kN, kO, fe, cZ, kP int32
	var kQ, kR, kS, kT, kU, kV, ff, kW, kX, kY, fg, fh, kZ, F, k0, k1 int32
	var fi, fj, fk, c0, c1, c2, c3, k2, k3, k4, fl, c4, bD, ab, k5, bE int32
	var c5, k6, am, k7, an, k8, k9, la, fm, lb, lc, fn, ld, bF, bG, fo int32
	var le, fp, lf, lg, fq, lh, c6, fr, fs, li, ft, lj, lk, fu, ll, bH int32
	var c7, lm, ao, ln, ap, lo, lp, lq, fv, lr, ls, fw, lt, bI, bJ, fx int32
	var lu, fy, lv, lw, fz, lx, c8, fA, fB, ly, fC, lz, lA, fD, lB, lC int32
	var bK, aL, lD, fE, lE, c9, lF, lG, lH, lI, lJ, fF, lK, lL, fG, fH int32
	var lM, lN, lO, lP, lQ, lR, lS, fI, lT, lU, fJ, lV, bL, bM, lW, lX int32
	var fK, bN, lY, fL, lZ, l2, fM, da, l3, l4, l5, l6, l7, l8, l9, fN int32
	var ma, mb, mc, fO, md, G, me, mf, fP, fQ, fR, db, dc, dd, de, mg int32
	var mh, mi, fS, bO, df, dg, mj, mk, ml, bP, Q, ac, mm, fT, mn, dh int32
	var mo, mp, mq, mr, ms, fU, mt, mu, fV, fW, mv, mw, mx, my, mz, mA int32
	var mB, fX, mC, mD, fY, mE, bQ, bR, mF, mG, fZ, bS, mH, f0, mI, mJ int32
	var f1, di, mK, mL, mM, mN, mO, mP, mQ, f2, mR, mS, mT, f3, mU, H int32
	var mV, mW, f4, f5, f6, dj, dk, dl, dm, mX, mY, mZ, f7, aM, aN, aO int32
	var m0, bT, m1, m2, m3, m4, m5, aP, m6, m7, m8, m9, na, dn, bU, aq int32
	var f8, f9, nb, nc, nd, ne, nf, ng, nh, do, ni, nj, ga, gb, dp, ar int32
	var bV, nk, nl, nm, gc, nn, gd, no, ge, np, nq, R, nr, ns, dq, nt int32
	var gf, nu, nv, gg, gh, nw, nx, ny, gi, gj, gk, nz, nA, nB, nC, nD int32
	var nE, aQ, nF, nG, nH, nI, nJ, gl, nK, dr, nL, bW, nM, nN, nO, nP int32
	var nQ, aR, nR, nS, nT, nU, nV, ds, bX, as, gm, gn, nW, nX, nY, nZ int32
	var n0, n1, n2, dt, n3, n4, gp, gq, du, at, bY, n5, n6, n7, gr, n8 int32
	var gs, n9, gt, oa, ob, S, oc, od, dv, oe, gu, of, og, gv, gw, oh int32
	var oi, oj, gx, gy, gz, ok, ol, om, on, oo, op, aS, oq, or, os, ot int32
	var ou, dw, T, y, w, x, ov, bZ, ow, ox, oy, au, oz, b0, oA, oB int32
	var b1, oC, gA, oD, ad, aT, oE, oF, dx, oG, oH, oI, oJ, oK, gB, oL int32
	var oM, gC, gD, oN, oO, oP, oQ, oR, oS, oT, gE, oU, oV, gF, oW, b2 int32
	var b3, oX, oY, gG, b4, oZ, gH, o0, o1, gI, dy, o2, o3, o4, o5, o6 int32
	var o7, o8, gJ, o9, pa, pb, gK, pc, I, pd, pe, gL, dz, dA, dB, pf int32
	var pg, ph, gM, dC, av, b5, pi, aU, pj, gN, dD, gO, pk, pl, dE, dF int32
	var b6, gP, gQ, gR, gS, gT, dG, gU, gV, gW, dH, gX, dI, gY, gZ, pm int32
	var b7, pn, b8, g0, g1, g2, s, g3, g4, po, aV, pp, pq, g5, g6, pr int32
	var ps, t, dJ, b9, pt, g7, pu, g8, pv, dK, ca, pw, g9, dL, px, dM int32
	var py, pz, pA, pB, pC, ha, pD, pE, hb, hc, pF, pG, pH, pI, pJ, pK int32
	var pL, hd, pM, pN, he, pO, cb, cc, pP, pQ, hf, cd, pR, hg, pS, pT int32
	var hh, dN, pU, pV, pW, pX, pY, pZ, p0, hi, p1, p2, p3, hj, p4, J int32
	var p5, p6, p7, p8, hk, aw, ce, p9, cf, qa, qb, cg, aW, aX, qc, qd int32
	var qe, ch, qf, hl, qg, hm, hn, ax, ci, cj, ck, qh, ho, hp, hq, hr int32
	var dO, dP, dQ, cl, qi, hs, qj, ht, hu, dR, ae, U, B, qk, hv, ql int32
	var qm, dS, qn, cm, qo, qp, qq, qr, aY, hw, qs, hx, qt, qu, dT, qv int32
	var cn, qw, qx, hy, qy, hz, co, aZ, qz, qA, qB, af, qC, hA, ag, ah int32
	var ay, V, ai, dU, hB, qD, a0, qE, qF, hC, hD, hE, hF, qG, hG, hH int32
	var qH, aj, dV, qI, hI, qJ, qK, dW, qL, a1, qM, qN, qO, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, qP, ba, hJ, dX, dY, cp, hK, hL, hM, hN, hO int32
	var dZ, hP, hQ, d0, hR, hS, d1, hT, hU, qQ, d2, d3, cq, hV, hW, d4 int32
	var hX, hY, d5, d6, d7, hZ, h0, h1, d8, d9, ea, h2, h3, h4, qR, h5 int32
	var qS, h6, qT, h7, qU, cr, eb, ec, ed, ee, ef, eg, eh, qV, qW, h8 int32
	var W, ei, h9, ej, bb, bc, bd, be, qX, cs, ek, bf, qY, qZ, ct, cu int32
	var q0, q1, cv, cw, cx, q2, q3, q4, ia, q5, az, q6, q7, ib, ic, id int32
	var aA, cy, aB, K, L, N, O, P, q8, q9, ie, ra, v, cz, rb, rc int32
	var el, rd, re, rf, rg, rh, ig, ri, rj, ih, ii, rk, rl, rm, rn, ro int32
	var rp, rq, ij, rr, rs, ik, rt, cA, cB, ru, rv, il, cC, rw, im, rx int32
	var ry, in, em, rz, rA, rB, rC, rD, rE, rF, io, rG, rH, rI, ip, rJ int32
	var X, rK, rL, iq, en, eo, ep, rM, rN, rO, ir, eq, cD, rP, rQ, rR int32
	var aC, cE, rS, rT, er, rU, rV, rW, rX, rY, is, rZ, r0, it, iu, r1 int32
	var r2, r3, r4, r5, r6, r7, iv, r8, r9, iw, sa, cF, cG, sb, sc, ix int32
	var cH, sd, iy, se, sf, iz, es, sg, sh, si, sj, sk, sl, sm, iA, sn int32
	var so, sp, iB, sq, ak, sr, ss, st, su, sv, sw, iC, bg, sx, cI, sy int32
	var sz, sA, sB, sC, bh, sD, sE, sF, sG, sH, et, cJ, aD, iD, iE, sI int32
	var sJ, sK, sL, sM, sN, sO, eu, sP, sQ, iF, iG, ev, aE, cK, sR, sS int32
	var sT, iH, sU, iI, sV, iJ, sW, sX, Y, sY, sZ, ew, s0, iK, s1, s2 int32
	var iL, iM, s3, s4, s5, iN, iO, iP, s6, s7, s8, s9, ta, tb, bi, tc int32
	var td, te, tf, tg, th, ex, ti, cL, tj, tk, tl, tm, tn, bj, to, tp int32
	var tq, tr, ts, ey, cM, aF, iQ, iR, tt, tu, tv, tw, tx, ty, tz, ez int32
	var tA, tB, iS, iT, eA, aG, cN, tC, tD, tE, iU, tF, iV, tG, iW, tH int32
	var tI, Z, tJ, tK, eB, tL, iX, tM, tN, iY, iZ, tO, tP, tQ, i0, i1 int32
	var i2, tR, tS, tT, tU, tV, tW, bk, tX, tY, tZ, t0, t1, i3, t2, t3 int32
	var aa, t4, i4, t5, t6, eC, t7, i5, t8, t9, h, i, j, k, l, n int32
	var o, p, q, ua, ub, uc, ud, ue, uf, C, ug, uh, ui int32
	var uj int64
	_, _, _, _, _, _, _, _ = lc, ll, ls, lB, nx, oi, s4, tP
	D = 0
	i6 = m.G1
	if i6 == 2 {
		goto ar
	}
	d = l0
	r = l1
	eD = D
	bl = D
	aH = D
	eE = D
	z = D
	E = D
	f = D
	g = D
as:
	jl = m.G1
	if jl == 2 {
		goto at
	}
	e = D
au:
	js = m.G1
	if js == 0 {
		goto av
	}
	cR = eD
	c = eE
aw:
	jH = m.G1
	if jH == 0 {
		goto ax
	}
	bq = cR
ay:
	jJ = m.G1
	if jJ == 0 {
		goto az
	}
	br = bq
aA:
	jK = m.G1
	eJ = 0
	if base.B2i32(jK == eJ)|base.B2i32(e == eJ) != 0 {
		goto aB
	}
aC:
	e2 = br
aD:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	by = e2
aF:
	kp = m.G1
	if kp == 0 {
		goto aG
	}
	u = by
	aK = bl
	bz = aH
aH:
	kr = m.G1
	if aK != 0 {
		goto aI
	}
	e6 = 1
aJ:
	if e6 == 0 {
		c4 = aK
		bD = bz
		ab = E
		goto q
	}
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(e == 1) != 0 {
		goto aK
	}
	F = aK
aL:
	k0 = m.G1
	if k0 == 0 {
		goto aM
	}
	c2 = bz
	c3 = E
aN:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(e == 2) != 0 {
		goto aO
	}
	fl = c2
aP:
	c4 = F
	bD = fl
	ab = c3
q:
	k5 = m.G1
	if k5 == 0 {
		goto aQ
	}
	bK = c4
	aL = bD
aR:
	lD = m.G1
	if aL != 0 {
		goto aS
	}
	fE = 1
aT:
	if fE == 0 {
		bO = bK
		df = aL
		dg = ab
		goto r
	}
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 3) != 0 {
		goto aU
	}
	G = aL
aV:
	me = m.G1
	if me == 0 {
		goto aW
	}
	dd = bK
	de = ab
aX:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(e == 4) != 0 {
		goto aY
	}
	fS = dd
aZ:
	bO = fS
	df = G
	dg = de
r:
	mj = m.G1
	if mj == 0 {
		goto a0
	}
	bP = bO
	Q = df
	ac = dg
a1:
	mm = m.G1
	if ac != 0 {
		goto a2
	}
	fT = 1
a3:
	if fT == 0 {
		aM = bP
		aN = z
		aO = ac
		goto s
	}
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 5) != 0 {
		goto a4
	}
	H = z
a5:
	mV = m.G1
	if mV == 0 {
		goto a6
	}
	dl = bP
	dm = ac
a7:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 6) != 0 {
		goto a8
	}
	f7 = dl
a9:
	aM = f7
	aN = H
	aO = dm
s:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 7) != 0 {
		goto ba
	}
bb:
	nJ = m.G1
	if nJ == 0 {
		goto bc
	}
	dr = aM
bd:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 8) != 0 {
		goto be
	}
bf:
	ou = m.G1
	if ou == 0 {
		goto b
	}
	dw = u
	T = dr
	y = Q
	w = aN
	x = aO
t:
	ov = m.G1
	if ov != 0 {
		goto bg
	}
	bZ = c + 16
bh:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 9) != 0 {
		goto bi
	}
	au = d
bj:
	oz = m.G1
	if oz != 0 {
		goto bk
	}
	b0 = base.B2i32(au == 0)
bl:
	oA = m.G1
	if oA == 0 {
		goto bm
	}
	b1 = b0
bn:
	oC = m.G1
	if oC == 0 {
		goto bo
	}
	ad = au
	aT = b1
bp:
	oE = m.G1
	if oE|aT == 0 {
		dC = aT
		av = T
		b5 = ad + 16
		goto u
	}
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 10) != 0 {
		goto bq
	}
	I = aT
br:
	pd = m.G1
	if pd == 0 {
		goto bs
	}
	dB = T
bt:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(e == 11) != 0 {
		goto bu
	}
	gM = ad
bv:
	dC = I
	av = dB
	b5 = gM
u:
	pi = m.G1
	if pi == 0 {
		goto bw
	}
	g1 = b5
	g2 = dC
bx:
	s = g1
	g3 = g2
	g4 = av
by:
	po = m.G1
	if po == 0 {
		goto bz
	}
	t = g3
	dJ = g4
	b9 = y
bA:
	pt = m.G1
	if pt == 0 {
		goto bB
	}
	dK = dJ
	ca = b9
bC:
	pw = m.G1
	if pw == 0 {
		goto bD
	}
	dL = dK
bE:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(e == 12) != 0 {
		goto bF
	}
	J = ca
bG:
	p5 = m.G1
	if p5 == 0 {
		goto bH
	}
	aw = dL
	ce = x
bI:
	p9 = m.G1
	if p9 == 0 {
		goto bJ
	}
	cg = J
	aW = w
	aX = ce
bK:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(e == 13) != 0 {
		goto bL
	}
	ch = cg
bM:
	qf = m.G1
	if qf == 0 {
		goto bN
	}
	hm = aw
	hn = ch
bO:
	ax = hm
	ci = hn
	cj = aW
	ck = aX
i:
	qh = m.G1
	if qh != 0 {
		goto bP
	}
	ho = t + 16
	if ax != 0 {
		goto bQ
	}
	hp = ho
bR:
	hq = ho
	hr = hp
bS:
	dO = hq
	dP = cj
	dQ = ck
	cl = hr
v:
	qi = m.G1
	if qi != 0 {
		goto bT
	}
	hs = cl + 44
	qj = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = hs
	hu = qj
bU:
	dR = ht
	ae = dP
	U = dQ
	B = hu
bV:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 14) != 0 {
		goto bW
	}
	dS = dR
bX:
	qn = m.G1
	if qn == 0 {
		goto bY
	}
	cm = dS
bZ:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(e == 15) != 0 {
		goto b0
	}
b1:
	qq = m.G1
	qr = m.G1
	if qr != 0 {
		goto b2
	}
	aY = base.B2i32(t == B)
b3:
	if aY != 0 {
		goto b4
	}
	hw = 1
b5:
	if hw != 0 {
		goto b6
	}
	hy = aY
b7:
	qy = m.G1
	if qy == 0 {
		goto b8
	}
	co = hy
	aZ = B
b9:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(e == 18) != 0 {
		goto ca
	}
cb:
	qB = m.G1
	if qB == 0 {
		goto cc
	}
	hA = t
	ag = ae
	ah = U
	ay = g
cd:
	V = hA
	ai = co
	dU = aZ
	hB = f
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = m.G1
	if qD == 0 {
		goto cf
	}
	aj = dU
	dV = hB
cg:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(e == 19) != 0 {
		goto ch
	}
	dW = dV
ci:
	qL = m.G1
	if qL == 0 {
		goto cj
	}
	a1 = dW
ck:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(e == 20) != 0 {
		goto cl
	}
cm:
	qO = m.G1
	if qO == 0 {
		goto cn
	}
	a2 = s
	a3 = V
	a4 = ai
	a5 = aj
	a6 = ag
	a7 = ah
	a8 = a1
	a9 = ay
h:
	qP = m.G1
	if qP == 0 {
		goto co
	}
	cr = a2
	eb = a3
	ec = a4
	ed = a5
	ee = a6
	ef = a7
	eg = a8
	eh = a9
w:
	qV = m.G1
	if qV == 0 {
		goto cp
	}
	h8 = eb
cq:
	W = cr
	ei = h8
	h9 = ec
	ej = ed
	bb = ee
	bc = ef
	bd = eg
	be = eh
cr:
	qX = m.G1
	if qX == 0 {
		goto cs
	}
	cv = ei
	cw = h9
	cx = ej
ct:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(e == 21) != 0 {
		goto cu
	}
	ia = cv
cv:
	q5 = m.G1
	if q5 == 0 {
		goto cw
	}
	ic = ia
	id = cw
cx:
	aA = W
	cy = ic
	aB = id
	K = cx
	L = bb
	N = bc
	O = bd
	P = be
j:
	q8 = m.G1
	if q8 == 0 {
		goto cy
	}
	v = aA
	cz = cy
cz:
	rb = m.G1
	if rb|cz == 0 {
		eq = aB
		cD = v + 16
		goto x
	}
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(e == 22) != 0 {
		goto cA
	}
	X = cz
cB:
	rK = m.G1
	if rK == 0 {
		goto cC
	}
	ep = aB
cD:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(e == 23) != 0 {
		goto cE
	}
	ir = X
cF:
	eq = ep
	cD = ir
x:
	rP = m.G1
	if rP == 0 {
		goto cG
	}
	aC = cD
	cE = eq
cH:
	rS = m.G1
	if rS|cE == 0 {
		bg = v + 16
		goto y
	}
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 24) != 0 {
		goto cI
	}
	ak = cE
cJ:
	sr = m.G1
	if sr == 0 {
		goto cK
	}
cL:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(e == 25) != 0 {
		goto cM
	}
	iC = ak
cN:
	bg = iC
y:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(e == 26) != 0 {
		goto cO
	}
cP:
	tg = m.G1
	if tg == 0 {
		goto cQ
	}
	ex = aC
cR:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(e == 27) != 0 {
		goto cS
	}
b:
	t1 = m.G1
	if t1 == 0 {
		goto cT
	}
k:
	t9 = m.G1
	if t9 == 0 {
		goto cU
	}
cV:
	m.StepsLeft = b
	return
ar:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 40
	ja = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	jc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	je = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+36))
	jk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = jb
	r = jk
	eD = jc
	bl = jd
	aH = je
	eE = jf
	z = jg
	E = jh
	f = ji
	g = jj
	goto as
a:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = q
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 40
	m.StepsLeft = b
	return
at:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	e = jr
	goto au
av:
	jt = m.G0
	eF = jt - 48
	m.G0 = eF
	aI = 0
	ju = m.G0
	cO = ju - 16
	m.G0 = cO
	if d == aI {
		al = aI
		goto g
	}
	if d&3 != 0 {
		al = aI
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	if eG == 0 {
		goto cW
	}
	bm = eG
cX:
	if bm != 0 {
		goto cY
	}
cZ:
	cQ = bm
z:
	m.StepsLeft = b - 1
	jx = Fn5522(m, cQ)
	a = m.M
	b = m.StepsLeft
	bn = jx
c0:
	bo = 0
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if jz == bo {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+36)))
	if jB == bn {
		goto A
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(bn+16))))
	if jC&128 == 0 {
		al = bo
		goto g
	}
A:
	jD = *(*int32)(unsafe.Add(a, uint32(bn+1340)))
	if jD == 0 {
		al = bo
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bp+28))))
	if jE&1 == 0 {
		al = bo
		goto g
	}
	uj = *(*int64)(unsafe.Add(a, uint32(bp+8)))
	jF = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	eI = base.I32_wrap_i64(int64(uint64(uj*base.I64_extend_i32_u(d-jF)) >> 48))
	jG = *(*int32)(unsafe.Add(a, uint32(bp+int32(uint32(eI)>>3)&8188+316)))
	al = int32(uint32(jG^-1)>>(uint(eI)%32)) & 1
g:
	m.G0 = cO + 16
	cR = al
	c = eF
	goto aw
c1:
	jy = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	bn = jy
	goto c0
cW:
	m.StepsLeft = b - 1
	cP = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	if cP == 0 {
		cQ = aI
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	if eH == 0 {
		cQ = aI
		goto z
	}
	jv = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	bm = jv
	goto cX
cY:
	jw = *(*int32)(unsafe.Add(a, _consts[3]))
	if jw == 0 {
		goto c1
	}
	goto cZ
ax:
	if cR != 0 {
		goto k
	}
	jI = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = jI
	goto ay
az:
	if bq != 0 {
		e2 = bq
		goto aD
	}
	br = c + 28
	goto aA
aB:
	aJ = 0
	jL = m.G1
	if jL == 2 {
		goto c2
	}
	bt = br
	eK = aJ
	eL = aJ
	eM = aJ
c3:
	jU = m.G1
	if jU == 2 {
		goto c4
	}
	eN = aJ
c5:
	j1 = m.G1
	if j1 == 0 {
		goto c6
	}
	eT = aJ
	bv = eK
	eU = eL
	bw = eM
c7:
	j5 = m.G1
	if j5 == 0 {
		goto c8
	}
	cU = eU
c9:
	j8 = m.G1
	e1 = 0
	if base.B2i32(j8 == e1)|base.B2i32(eN == e1) != 0 {
		goto da
	}
B:
	ka = m.G1
	if ka == 0 {
		goto db
	}
C:
	kk = m.G1
	if kk == 1 {
		h = d
		i = br
		j = bl
		k = aH
		l = z
		n = E
		o = f
		p = g
		q = 0
		goto a
	}
	goto aC
c2:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	jR = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = jQ
	eK = jT
	eL = jR
	eM = jS
	goto c3
dc:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = cV
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bv
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	goto C
c4:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	eN = j0
	goto c5
c6:
	j2 = m.G0
	cS = j2 - 16
	m.G0 = cS
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	if eP != 0 {
		bu = eP
		goto D
	}
	m.StepsLeft = b - 1
	eQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = eQ
	eR = 0
	eS = *(*int32)(unsafe.Add(a, uint32(eQ+28)))
	if eS == eR {
		bu = eR
		goto D
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eS+12)))
	bu = j3
D:
	j4 = *(*int32)(unsafe.Add(a, uint32(eO+44)))
	eT = base.B2i32(bu != j4)
	bv = cS
	eU = bu
	bw = eO
	goto c7
c8:
	if eT == 0 {
		goto dd
	}
	eX = *(*int32)(unsafe.Add(a, _consts[2]))
	if eX != 0 {
		cT = eX
		goto E
	}
	m.StepsLeft = b - 1
	eY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = eY
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	if e0 == eZ {
		cT = eZ
		goto E
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(e0+12)))
	cT = j7
E:
	cU = cT
	goto c9
dd:
	eV = bw + 48
	j6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = j6 + 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	*(*int32)(unsafe.Add(a, uint32(bt))) = eW
	goto B
da:
	cV = 0
	m.StepsLeft = b - 1
	Fn11375(m, cU, bw, cV, cV, bt)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto dc
	}
	goto B
db:
	m.G0 = bv + 16
	goto C
aE:
	km = *(*int32)(unsafe.Add(a, _consts[2]))
	if km != 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	kn = *(*int32)(unsafe.Add(a, uint32(cW+184)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cW+44)))
	if kn == e3 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9988(m, cW, e3)
	a = m.M
	b = m.StepsLeft
F:
	ko = *(*int32)(unsafe.Add(a, uint32(d+56)))
	by = ko
	goto aF
aG:
	if by != 0 {
		dw = by
		T = bl
		y = aH
		w = z
		x = E
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	if cX&31 != 28 {
		goto l
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	kq = base.B2i32(e4 == 2)
	if e4 == 2 {
		dw = kq
		T = cX
		y = aH
		w = z
		x = E
		goto t
	}
l:
	e5 = d + 16
	u = e5
	aK = cX & 16384
	bz = e5
	goto aH
aI:
	e6 = kr
	goto aJ
aK:
	cY = 0
	kt = m.G1
	if kt == 2 {
		goto de
	}
	e8 = cY
	e9 = cY
df:
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	fa = cY
dh:
	kH = m.G1
	if kH == 0 {
		goto di
	}
	bA = e8
	bB = e9
dj:
	kK = m.G1
	if kK == 0 {
		goto dk
	}
	bC = bA
dl:
	kM = m.G1
	fd = 0
	if base.B2i32(kM == fd)|base.B2i32(fa == fd) != 0 {
		goto dm
	}
	fe = bC
dn:
	cZ = fe
G:
	kP = m.G1
	if kP == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fh = 1
	kZ = m.G1
	if kZ == fh {
		h = d
		i = u
		j = aK
		k = bz
		l = z
		n = E
		o = f
		p = g
		q = fh
		goto a
	}
	F = fg
	goto aL
de:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 8
	kx = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(e7)))
	kz = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	e8 = ky
	e9 = kz
	goto df
dp:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bC
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = bB
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 8
	fg = 0
	goto H
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	fa = kG
	goto dh
di:
	kI = m.G0
	fb = kI - 16
	m.G0 = fb
	kJ = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = kJ
	bB = fb
	goto dj
dk:
	if bA == 0 {
		goto dq
	}
	kL = *(*int32)(unsafe.Add(a, _consts[31]))
	if kL == 0 {
		cZ = bA
		goto G
	}
	m.StepsLeft = b - 1
	fc = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = fc
	bC = fc
	goto dl
dq:
	cZ = 20100960
	goto G
dm:
	m.StepsLeft = b - 1
	kN = Fn11085(m, bC)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto dp
	}
	fe = kN
	goto dn
do:
	m.G0 = bB + 16
	fg = cZ
	goto H
aM:
	k1 = base.B2i32(F == 0)
	if F == 0 {
		c0 = k1
		c1 = E
		goto I
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if fi != 0 {
		c0 = fi
		c1 = E
		goto I
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	fk = base.B2i32(fj != 1)
	if fj != 1 {
		c4 = F
		bD = u
		ab = fk
		goto q
	}
	c0 = u
	c1 = fk
I:
	c2 = c0
	c3 = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	k3 = Fn10757(m, d, F)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		h = d
		i = u
		j = F
		k = c2
		l = z
		n = c3
		o = f
		p = g
		q = 2
		goto a
	}
	fl = k3
	goto aP
aQ:
	bE = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	c5 = 0
	k6 = m.G0
	am = k6 - 16
	m.G0 = am
	if bE == c5 {
		goto J
	}
	m.StepsLeft = b - 1
	k7 = Fn9940(m, bE, r, am+8)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8+16)))
	if k9 != 2 {
		goto K
	}
	la = *(*int32)(unsafe.Add(a, _consts[1]))
	fm = la + 652
	m.StepsLeft = b - 1
	lb = Fn9926(m, fm, r, am+12)
	a = m.M
	b = m.StepsLeft
	if lb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	lc = Fn9929(m, fm, r)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ld | 8388608
K:
	bF = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bF <= 0 {
		goto m
	}
	if bF != 1 {
		goto dr
	}
	fr = c5
ds:
	fs = 12
	li = *(*int32)(unsafe.Add(a, uint32(an+fs+fr*fs)))
	ft = li + 4
	lj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if lj == 10 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = 10
m:
	lk = *(*int32)(unsafe.Add(a, uint32(an)))
	fu = 12
	m.StepsLeft = b - 1
	Fn5740(m, an, lk*fu+fu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ll = Fn9946(m, bE, r)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = am + 16
	bH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bE != bH {
		goto dt
	}
du:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bK = u
	aL = lC & 64
	goto aR
dr:
	bG = an + 24
	fo = c5
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(bG-12)))
	fp = le + 4
	lf = *(*int32)(unsafe.Add(a, uint32(fp)))
	if lf != 10 {
		goto dw
	}
dx:
	lg = *(*int32)(unsafe.Add(a, uint32(bG)))
	fq = lg + 4
	lh = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lh != 10 {
		goto dy
	}
dz:
	c6 = fo + 2
	if bF&2147483646 != c6 {
		bG = bG + 24
		fo = c6
		goto dv
	}
	if bF&1 == 0 {
		goto m
	}
	fr = c6
	goto ds
dw:
	*(*int32)(unsafe.Add(a, uint32(fp))) = 10
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(fq))) = 10
	goto dz
dt:
	c7 = 0
	lm = m.G0
	ao = lm - 16
	m.G0 = ao
	if bH == c7 {
		goto L
	}
	m.StepsLeft = b - 1
	ln = Fn9940(m, bH, r, ao+8)
	a = m.M
	b = m.StepsLeft
	if ln == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo+16)))
	if lp != 2 {
		goto M
	}
	lq = *(*int32)(unsafe.Add(a, _consts[1]))
	fv = lq + 652
	m.StepsLeft = b - 1
	lr = Fn9926(m, fv, r, ao+12)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ls = Fn9929(m, fv, r)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = lt | 8388608
M:
	bI = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bI <= 0 {
		goto n
	}
	if bI != 1 {
		goto dA
	}
	fA = c7
dB:
	fB = 12
	ly = *(*int32)(unsafe.Add(a, uint32(ap+fB+fA*fB)))
	fC = ly + 4
	lz = *(*int32)(unsafe.Add(a, uint32(fC)))
	if lz == 10 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = 10
n:
	lA = *(*int32)(unsafe.Add(a, uint32(ap)))
	fD = 12
	m.StepsLeft = b - 1
	Fn5740(m, ap, lA*fD+fD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lB = Fn9946(m, bH, r)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = ao + 16
	goto du
dA:
	bJ = ap + 24
	fx = c7
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bJ-12)))
	fy = lu + 4
	lv = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lv != 10 {
		goto dD
	}
dE:
	lw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fz = lw + 4
	lx = *(*int32)(unsafe.Add(a, uint32(fz)))
	if lx != 10 {
		goto dF
	}
dG:
	c8 = fx + 2
	if bI&2147483646 != c8 {
		bJ = bJ + 24
		fx = c8
		goto dC
	}
	if bI&1 == 0 {
		goto n
	}
	fA = c8
	goto dB
dD:
	*(*int32)(unsafe.Add(a, uint32(fy))) = 10
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(fz))) = 10
	goto dG
aS:
	fE = lD
	goto aT
aU:
	c9 = 0
	lF = m.G1
	if lF == 2 {
		goto dH
	}
	fG = c9
	fH = c9
dI:
	lM = m.G1
	if lM == 2 {
		goto dJ
	}
	fI = c9
dK:
	lT = m.G1
	if lT == 0 {
		goto dL
	}
	bL = fG
	bM = fH
dM:
	lW = m.G1
	if lW == 0 {
		goto dN
	}
	bN = bL
dO:
	lY = m.G1
	fL = 0
	if base.B2i32(lY == fL)|base.B2i32(fI == fL) != 0 {
		goto dP
	}
	fM = bN
dQ:
	da = fM
N:
	l3 = m.G1
	if l3 == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	md = m.G1
	if md == 1 {
		h = d
		i = u
		j = bK
		k = aL
		l = z
		n = ab
		o = f
		p = g
		q = 3
		goto a
	}
	G = fO
	goto aV
dH:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 8
	lJ = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(fF)))
	lL = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	fG = lK
	fH = lL
	goto dI
dS:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bN
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = bM
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 8
	fO = 0
	goto O
dJ:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	fI = lS
	goto dK
dL:
	lU = m.G0
	fJ = lU - 16
	m.G0 = fJ
	lV = *(*int32)(unsafe.Add(a, _consts[30]))
	bL = lV
	bM = fJ
	goto dM
dN:
	if bL == 0 {
		goto dT
	}
	lX = *(*int32)(unsafe.Add(a, _consts[31]))
	if lX == 0 {
		da = bL
		goto N
	}
	m.StepsLeft = b - 1
	fK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fK
	bN = fK
	goto dO
dT:
	da = 20100960
	goto N
dP:
	m.StepsLeft = b - 1
	lZ = Fn11085(m, bN)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		goto dS
	}
	fM = lZ
	goto dQ
dR:
	m.G0 = bM + 16
	fO = da
	goto O
aW:
	mf = base.B2i32(G == 0)
	if G == 0 {
		db = mf
		dc = ab
		goto P
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if fP != 0 {
		db = fP
		dc = ab
		goto P
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	fR = base.B2i32(fQ != 1)
	if fQ != 1 {
		bO = u
		df = G
		dg = fR
		goto r
	}
	db = u
	dc = fR
P:
	dd = db
	de = dc
	goto aX
aY:
	m.StepsLeft = b - 1
	mh = Fn10757(m, d, G)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		h = d
		i = u
		j = dd
		k = G
		l = z
		n = de
		o = f
		p = g
		q = 4
		goto a
	}
	fS = mh
	goto aZ
a0:
	mk = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bP = u
	Q = mk
	ac = ml & 64
	goto a1
a2:
	fT = mm
	goto a3
a4:
	dh = 0
	mo = m.G1
	if mo == 2 {
		goto dU
	}
	fV = dh
	fW = dh
dV:
	mv = m.G1
	if mv == 2 {
		goto dW
	}
	fX = dh
dX:
	mC = m.G1
	if mC == 0 {
		goto dY
	}
	bQ = fV
	bR = fW
dZ:
	mF = m.G1
	if mF == 0 {
		goto d0
	}
	bS = bQ
d1:
	mH = m.G1
	f0 = 0
	if base.B2i32(mH == f0)|base.B2i32(fX == f0) != 0 {
		goto d2
	}
	f1 = bS
d3:
	di = f1
Q:
	mK = m.G1
	if mK == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	mU = m.G1
	if mU == 1 {
		h = d
		i = u
		j = bP
		k = Q
		l = z
		n = ac
		o = f
		p = g
		q = 5
		goto a
	}
	H = f3
	goto a5
dU:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 8
	ms = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(fU)))
	mu = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	fV = mt
	fW = mu
	goto dV
d5:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = bS
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = bR
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 8
	f3 = 0
	goto R
dW:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	fX = mB
	goto dX
dY:
	mD = m.G0
	fY = mD - 16
	m.G0 = fY
	mE = *(*int32)(unsafe.Add(a, _consts[30]))
	bQ = mE
	bR = fY
	goto dZ
d0:
	if bQ == 0 {
		goto d6
	}
	mG = *(*int32)(unsafe.Add(a, _consts[31]))
	if mG == 0 {
		di = bQ
		goto Q
	}
	m.StepsLeft = b - 1
	fZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = fZ
	bS = fZ
	goto d1
d6:
	di = 20100960
	goto Q
d2:
	m.StepsLeft = b - 1
	mI = Fn11085(m, bS)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto d5
	}
	f1 = mI
	goto d3
d4:
	m.G0 = bR + 16
	f3 = di
	goto R
a6:
	mW = base.B2i32(H == 0)
	if H == 0 {
		dj = mW
		dk = ac
		goto S
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if f4 != 0 {
		dj = f4
		dk = ac
		goto S
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	f6 = base.B2i32(f5 != 1)
	if f5 != 1 {
		aM = u
		aN = H
		aO = f6
		goto s
	}
	dj = u
	dk = f6
S:
	dl = dj
	dm = dk
	goto a7
a8:
	m.StepsLeft = b - 1
	mY = Fn10757(m, d, H)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		h = d
		i = u
		j = dl
		k = Q
		l = H
		n = dm
		o = f
		p = g
		q = 6
		goto a
	}
	f7 = mY
	goto a9
ba:
	bT = 0
	m1 = m.G1
	if m1 == 2 {
		goto d7
	}
	dn = d
	bU = aM
	aq = r
	f8 = bT
	f9 = bT
d8:
	nb = m.G1
	if nb == 2 {
		goto d9
	}
	do = bT
ea:
	ni = m.G1
	if ni == 0 {
		goto eb
	}
	dp = bT
	ar = f8
	bV = f9
ec:
	nk = m.G1
	if nk == 0 {
		goto ed
	}
	gc = dp
ee:
	nn = m.G1
	if gc != 0 {
		goto ef
	}
	gd = 1
eg:
	if gd != 0 {
		goto eh
	}
	gg = aq
	gh = ar
ei:
	nw = m.G1
	if nw == 0 {
		goto ej
	}
c:
	ny = m.G1
	if ny == 0 {
		goto ek
	}
T:
	nI = m.G1
	if nI == 1 {
		h = d
		i = u
		j = aM
		k = Q
		l = aN
		n = aO
		o = f
		p = g
		q = 7
		goto a
	}
	goto bb
d7:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 20
	m5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	na = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	dn = m6
	bU = m7
	aq = m8
	f8 = m9
	f9 = na
	goto d8
U:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = gk
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dn
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bV
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	goto T
d9:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	do = nh
	goto ea
eb:
	nj = m.G0
	ga = nj - 16
	m.G0 = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	dp = base.B2i32(gb == 0)
	ar = gb
	bV = ga
	goto ec
ed:
	if dp != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	nl = Fn9940(m, ar, aq, bV+12)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		goto c
	}
	nm = *(*int32)(unsafe.Add(a, _consts[2]))
	gc = nm
	goto ee
ef:
	gd = nn
	goto eg
eh:
	no = m.G1
	ge = 0
	if base.B2i32(no == ge)|base.B2i32(do == ge) != 0 {
		goto el
	}
	R = ar
em:
	nr = m.G1
	if nr == 0 {
		goto en
	}
	dq = aq
eo:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(do == 1) != 0 {
		goto ep
	}
eq:
	nv = m.G1
	if nv == 0 {
		goto c
	}
	gg = dq
	gh = R
	goto ei
el:
	m.StepsLeft = b - 1
	np = Fn9951(m, ar)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		gi = aq
		gj = ar
		gk = 0
		goto U
	}
	R = np
	goto em
en:
	m.StepsLeft = b - 1
	ns = Fn9946(m, R, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU+24))) = R
	if R == 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	dq = ns
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn5546(m, dn, R)
	a = m.M
	b = m.StepsLeft
	gf = 1
	nu = m.G1
	if nu == gf {
		gi = dq
		gj = R
		gk = gf
		goto U
	}
	goto eq
ej:
	m.StepsLeft = b - 1
	nx = Fn9946(m, gh, gg)
	a = m.M
	b = m.StepsLeft
	goto c
ek:
	m.G0 = bV + 16
	goto T
bc:
	gl = *(*int32)(unsafe.Add(a, uint32(d+40)))
	nK = base.B2i32(Q == gl)
	if Q == gl {
		goto b
	}
	dr = nK
	goto bd
be:
	bW = 0
	nM = m.G1
	if nM == 2 {
		goto er
	}
	ds = d
	bX = u
	as = r
	gm = bW
	gn = bW
es:
	nW = m.G1
	if nW == 2 {
		goto et
	}
	dt = bW
eu:
	n3 = m.G1
	if n3 == 0 {
		goto ev
	}
	du = bW
	at = gm
	bY = gn
ew:
	n5 = m.G1
	if n5 == 0 {
		goto ex
	}
	gr = du
ey:
	n8 = m.G1
	if gr != 0 {
		goto ez
	}
	gs = 1
eA:
	if gs != 0 {
		goto eB
	}
	gv = as
	gw = at
eC:
	oh = m.G1
	if oh == 0 {
		goto eD
	}
d:
	oj = m.G1
	if oj == 0 {
		goto eE
	}
V:
	ot = m.G1
	if ot == 1 {
		h = d
		i = u
		j = dr
		k = Q
		l = aN
		n = aO
		o = f
		p = g
		q = 8
		goto a
	}
	goto bf
er:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 20
	nQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(aR)))
	nS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ds = nR
	bX = nS
	as = nT
	gm = nU
	gn = nV
	goto es
W:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = gz
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = bY
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 20
	goto V
et:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	dt = n2
	goto eu
ev:
	n4 = m.G0
	gp = n4 - 16
	m.G0 = gp
	gq = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	du = base.B2i32(gq == 0)
	at = gq
	bY = gp
	goto ew
ex:
	if du != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n6 = Fn9940(m, at, as, bY+12)
	a = m.M
	b = m.StepsLeft
	if n6 == 0 {
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[2]))
	gr = n7
	goto ey
ez:
	gs = n8
	goto eA
eB:
	n9 = m.G1
	gt = 0
	if base.B2i32(n9 == gt)|base.B2i32(dt == gt) != 0 {
		goto eF
	}
	S = at
eG:
	oc = m.G1
	if oc == 0 {
		goto eH
	}
	dv = as
eI:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(dt == 1) != 0 {
		goto eJ
	}
eK:
	og = m.G1
	if og == 0 {
		goto d
	}
	gv = dv
	gw = S
	goto eC
eF:
	m.StepsLeft = b - 1
	oa = Fn9951(m, at)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		gx = as
		gy = at
		gz = 0
		goto W
	}
	S = oa
	goto eG
eH:
	m.StepsLeft = b - 1
	od = Fn9946(m, S, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bX+24))) = S
	if S == 0 {
		goto d
	}
	if S&3 != 0 {
		goto d
	}
	dv = od
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn5546(m, ds, S)
	a = m.M
	b = m.StepsLeft
	gu = 1
	of = m.G1
	if of == gu {
		gx = dv
		gy = S
		gz = gu
		goto W
	}
	goto eK
eD:
	m.StepsLeft = b - 1
	oi = Fn9946(m, gw, gv)
	a = m.M
	b = m.StepsLeft
	goto d
eE:
	m.G0 = bY + 16
	goto V
bg:
	bZ = dw
	goto bh
bi:
	m.StepsLeft = b - 1
	ox = Fn10835(m, d, r, bZ, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		h = d
		i = bZ
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 9
		goto a
	}
	au = ox
	goto bj
bk:
	b0 = bZ
	goto bl
bm:
	if b0 != 0 {
		a2 = au
		a3 = b0
		a4 = T
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	oB = *(*int32)(unsafe.Add(a, uint32(au+4)))
	b1 = oB
	goto bn
bo:
	if b1 != 0 {
		s = au
		g3 = b1
		g4 = T
		goto by
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+1)))
	ad = gA
	aT = base.B2i32(oD&64 == 0)
	goto bp
bq:
	dx = 0
	oG = m.G1
	if oG == 2 {
		goto eL
	}
	gC = dx
	gD = dx
eM:
	oN = m.G1
	if oN == 2 {
		goto eN
	}
	gE = dx
eO:
	oU = m.G1
	if oU == 0 {
		goto eP
	}
	b2 = gC
	b3 = gD
eQ:
	oX = m.G1
	if oX == 0 {
		goto eR
	}
	b4 = b2
eS:
	oZ = m.G1
	gH = 0
	if base.B2i32(oZ == gH)|base.B2i32(gE == gH) != 0 {
		goto eT
	}
	gI = b4
eU:
	dy = gI
X:
	o2 = m.G1
	if o2 == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	pc = m.G1
	if pc == 1 {
		h = ad
		i = aT
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 10
		goto a
	}
	I = gK
	goto br
eL:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(gB)))
	oM = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = oL
	gD = oM
	goto eM
eW:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = b4
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = b3
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gK = 0
	goto Y
eN:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	gE = oT
	goto eO
eP:
	oV = m.G0
	gF = oV - 16
	m.G0 = gF
	oW = *(*int32)(unsafe.Add(a, _consts[30]))
	b2 = oW
	b3 = gF
	goto eQ
eR:
	if b2 == 0 {
		goto eX
	}
	oY = *(*int32)(unsafe.Add(a, _consts[31]))
	if oY == 0 {
		dy = b2
		goto X
	}
	m.StepsLeft = b - 1
	gG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gG
	b4 = gG
	goto eS
eX:
	dy = 20100960
	goto X
eT:
	m.StepsLeft = b - 1
	o0 = Fn11085(m, b4)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto eW
	}
	gI = o0
	goto eU
eV:
	m.G0 = b3 + 16
	gK = dy
	goto Y
bs:
	pe = base.B2i32(I == 0)
	if I == 0 {
		dA = pe
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(I+72))))
	if gL != 0 {
		dA = gL
		goto o
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(I+73))))
	if dz != 0 {
		dA = dz
		goto o
	}
	dC = I
	av = dz
	b5 = ad + 16
	goto u
o:
	dB = dA
	goto bt
bu:
	m.StepsLeft = b - 1
	pg = Fn10757(m, ad, I)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		h = ad
		i = I
		j = dB
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 11
		goto a
	}
	gM = pg
	goto bv
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	pj = base.B2i32(aU == 0)
	if aU == 0 {
		a2 = aU
		a3 = pj
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	gN = c + 32
	dD = 0
	gO = aU + 20
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	if pk&1 == dD {
		goto eY
	}
	dE = gO
eZ:
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF <= 0 {
		b7 = dD
		goto Z
	}
	if 174 < uint32(r) {
		goto e0
	}
	b6 = r
e1:
	gP = *(*int32)(unsafe.Add(a, uint32(dE+12)))
	gQ = 2
	gR = gP + dF<<(uint(gQ)%32)
	gS = 1
	gT = dF - gS
	dG = b6 & gT
	gU = *(*int32)(unsafe.Add(a, uint32(gR+dG<<(uint(gQ)%32))))
	if b6 != int32(uint32(gU)>>(uint(gS)%32)) {
		goto e2
	}
	gZ = dG
e3:
	pm = *(*int32)(unsafe.Add(a, uint32(gP+gZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = pm
	b7 = 1
Z:
	pn = base.B2i32(b7 == 0)
	if b7 == 0 {
		a2 = pn
		a3 = gN
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g0 = base.B2i32(b8 == 0)
	if b8 == 0 {
		a2 = b8
		a3 = g0
		a4 = av
		a5 = y
		a6 = w
		a7 = x
		a8 = f
		a9 = g
		goto h
	}
	g1 = b8
	g2 = g0
	goto bx
eY:
	pl = *(*int32)(unsafe.Add(a, uint32(gO)))
	dE = pl
	goto eZ
e0:
	b6 = int32(uint32(r) >> 4)
	goto e1
e2:
	gV = dG
	gW = gU
	dH = 1
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gW&1 == 0 {
		b7 = dD
		goto Z
	}
	gX = 1
	dI = (gV + dH) & gT
	gY = *(*int32)(unsafe.Add(a, uint32(gR+dI<<2)))
	if b6 != int32(uint32(gY)>>(uint(gX)%32)) {
		gV = dI
		gW = gY
		dH = dH + gX
		goto e4
	}
	gZ = dI
	goto e3
bz:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	pp = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if pp == 0 {
		goto e5
	}
e6:
	g5 = aV & 2097152
	if g5 != 0 {
		W = s
		ei = aV
		h9 = g5
		ej = y
		bb = w
		bc = x
		bd = f
		be = g
		goto cr
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	ps = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = ps
	dJ = g6
	b9 = base.B2i32(pr&15 != 11)
	goto bA
e5:
	pq = base.B2i32(aV&4194304 == 0)
	if aV&4194304 == 0 {
		aA = s
		cy = aV
		aB = pq
		K = y
		L = w
		N = x
		O = f
		P = g
		goto j
	}
	goto e6
bB:
	if b9 == 0 {
		goto e7
	}
	g8 = b9
e8:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	dK = base.B2i32(pv&1 == 0)
	ca = g8
	goto bC
e7:
	g7 = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	pu = base.B2i32(g7 == 0)
	if g7 == 0 {
		dR = pu
		ae = w
		U = x
		B = t
		goto bV
	}
	g8 = t
	goto e8
bD:
	if dK == 0 {
		goto e9
	}
fa:
	dO = ca
	dP = w
	dQ = x
	cl = t + 16
	goto v
fb:
	dL = g9
	goto bE
e9:
	g9 = *(*int32)(unsafe.Add(a, uint32(t+96)))
	if g9 != 0 {
		goto fb
	}
	goto fa
bF:
	dM = 0
	py = m.G1
	if py == 2 {
		goto fc
	}
	hb = dM
	hc = dM
fd:
	pF = m.G1
	if pF == 2 {
		goto fe
	}
	hd = dM
ff:
	pM = m.G1
	if pM == 0 {
		goto fg
	}
	cb = hb
	cc = hc
fh:
	pP = m.G1
	if pP == 0 {
		goto fi
	}
	cd = cb
fj:
	pR = m.G1
	hg = 0
	if base.B2i32(pR == hg)|base.B2i32(hd == hg) != 0 {
		goto fk
	}
	hh = cd
fl:
	dN = hh
aa:
	pU = m.G1
	if pU == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	p4 = m.G1
	if p4 == 1 {
		h = s
		i = t
		j = dL
		k = ca
		l = w
		n = x
		o = f
		p = g
		q = 12
		goto a
	}
	J = hj
	goto bG
fc:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 8
	pC = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(ha)))
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	hb = pD
	hc = pE
	goto fd
fn:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = 0
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cd
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = cc
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 8
	hj = 0
	goto ab
fe:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	hd = pL
	goto ff
fg:
	pN = m.G0
	he = pN - 16
	m.G0 = he
	pO = *(*int32)(unsafe.Add(a, _consts[30]))
	cb = pO
	cc = he
	goto fh
fi:
	if cb == 0 {
		goto fo
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if pQ == 0 {
		dN = cb
		goto aa
	}
	m.StepsLeft = b - 1
	hf = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = hf
	cd = hf
	goto fj
fo:
	dN = 20100960
	goto aa
fk:
	m.StepsLeft = b - 1
	pS = Fn11085(m, cd)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto fn
	}
	hh = pS
	goto fl
fm:
	m.G0 = cc + 16
	hj = dN
	goto ab
bH:
	if J == 0 {
		goto ac
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if p6 != 0 {
		goto ac
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if p7 == 0 {
		dO = J
		dP = w
		dQ = x
		cl = t + 16
		goto v
	}
ac:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hk = 0
	aw = hk
	ce = base.B2i32(p8&1 == hk)
	goto bI
bJ:
	if ce != 0 {
		ax = aw
		ci = J
		cj = w
		ck = ce
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t+96)))
	qa = base.B2i32(cf == 0)
	if cf == 0 {
		ax = aw
		ci = J
		cj = cf
		ck = qa
		goto i
	}
	qb = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = qb
	aW = cf
	aX = c + 32
	goto bK
bL:
	m.StepsLeft = b - 1
	qd = Fn9322(m, aW, cg, aX)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		h = s
		i = t
		j = aw
		k = cg
		l = aW
		n = aX
		o = f
		p = g
		q = 13
		goto a
	}
	ch = qd
	goto bM
bN:
	hl = base.B2i32(ch == 0)
	if ch == 0 {
		ax = aw
		ci = hl
		cj = aW
		ck = aX
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hm = qg
	hn = hl
	goto bO
bP:
	hq = ci
	hr = ax
	goto bS
bQ:
	hp = ax
	goto bR
bT:
	ht = cl
	hu = dO
	goto bU
bW:
	hv = 1
	m.StepsLeft = b - 1
	ql = Fn10836(m, s, hv)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == hv {
		h = s
		i = t
		j = dR
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 14
		goto a
	}
	dS = ql
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	cm = c + 32
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4295(m, B, 4946, cm)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		h = s
		i = t
		j = cm
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 15
		goto a
	}
	goto b1
b2:
	aY = cm
	goto b3
b4:
	hw = qq
	goto b5
b6:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(e == 16) != 0 {
		goto fp
	}
	dT = aY
fq:
	qv = m.G1
	if qv == 0 {
		goto fr
	}
	cn = dT
fs:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(e == 17) != 0 {
		goto ft
	}
fu:
	hy = cn
	goto b7
fp:
	hx = 1
	m.StepsLeft = b - 1
	qt = Fn10836(m, s, hx)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == hx {
		h = s
		i = t
		j = aY
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 16
		goto a
	}
	dT = qt
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	cn = c + 32
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn4295(m, t, 4946, cn)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		h = s
		i = t
		j = cn
		k = B
		l = ae
		n = U
		o = f
		p = g
		q = 17
		goto a
	}
	goto fu
b8:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	co = hz
	aZ = c + 16
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4295(m, t, 4947, aZ)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		h = s
		i = t
		j = co
		k = aZ
		l = ae
		n = U
		o = f
		p = g
		q = 18
		goto a
	}
	goto cb
cc:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	qC = base.B2i32(af == 0)
	if af == 0 {
		cr = s
		eb = qC
		ec = co
		ed = aZ
		ee = af
		ef = U
		eg = f
		eh = g
		goto w
	}
	hA = 0
	ag = af
	ah = af + 12
	ay = af + 20
	goto cd
cf:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a0&8192 == 0 {
		goto fv
	}
	hC = base.B2i32(uint32(V) < uint32(int32(uint32(a0)>>15)&127))
	if uint32(V) < uint32(int32(uint32(a0)>>15)&127) {
		hG = ah
		hH = hC
		goto ad
	}
	hD = ah
	hE = hC
fw:
	hF = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hF
	qG = *(*int32)(unsafe.Add(a, uint32(hF)))
	cr = s
	eb = qG
	ec = ai
	ed = hD
	ee = ag
	ef = ah
	eg = hE
	eh = ay
	goto w
ad:
	qH = *(*int32)(unsafe.Add(a, uint32(ai+hG)))
	aj = qH
	dV = hH
	goto cg
fv:
	qE = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if qE <= V {
		hD = dU
		hE = a0
		goto fw
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ay)))
	hG = qF
	hH = a0
	goto ad
ch:
	hI = 1
	m.StepsLeft = b - 1
	qJ = Fn10836(m, s, hI)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == hI {
		h = s
		i = V
		j = ai
		k = aj
		l = ag
		n = ah
		o = dV
		p = ay
		q = 19
		goto a
	}
	dW = qJ
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	a1 = c + 32
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn4295(m, aj, 4946, a1)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		h = s
		i = V
		j = ai
		k = aj
		l = ag
		n = ah
		o = a1
		p = ay
		q = 20
		goto a
	}
	goto cm
cn:
	V = V + 1
	ai = ai + 4
	dU = aj
	hB = a1
	goto ce
co:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	hJ = ba + 652
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if dY <= dX {
		d2 = dX
		goto ae
	}
	if 174 < uint32(r) {
		goto fx
	}
	cp = r
fy:
	hK = *(*int32)(unsafe.Add(a, uint32(ba+664)))
	hL = 2
	hM = hK + dY<<(uint(hL)%32)
	hN = 1
	hO = dY - hN
	dZ = cp & hO
	hP = *(*int32)(unsafe.Add(a, uint32(hM+dZ<<(uint(hL)%32))))
	if cp != int32(uint32(hP)>>(uint(hN)%32)) {
		goto fz
	}
	hU = dZ
fA:
	qQ = *(*int32)(unsafe.Add(a, uint32(hK+hU<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = qQ
	d2 = 1
ae:
	if d2 == 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if d3 <= 0 {
		goto af
	}
	if 174 < uint32(r) {
		goto fB
	}
	cq = r
fC:
	hV = *(*int32)(unsafe.Add(a, uint32(ba+664)))
	hW = 2
	d4 = hV + d3<<(uint(hW)%32)
	hX = 1
	hY = d3 - hX
	d5 = cq & hY
	d6 = *(*int32)(unsafe.Add(a, uint32(d4+d5<<(uint(hW)%32))))
	if cq != int32(uint32(d6)>>(uint(hX)%32)) {
		goto fD
	}
	ea = d5
	h2 = d6
fE:
	h3 = d4 + ea<<2
	if h2&1 == 0 {
		goto fF
	}
fG:
	h5 = ba + 656
	qS = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(h5))) = qS - h6
	*(*int32)(unsafe.Add(a, uint32(hV+ea<<2))) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = qT & h6
af:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qU = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = qU | 8388608
	goto b
fx:
	cp = int32(uint32(r) >> 4)
	goto fy
fz:
	hQ = dZ
	d0 = 1
	hR = hP
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR&1 == 0 {
		d2 = dX
		goto ae
	}
	hS = 1
	d1 = (hQ + d0) & hO
	hT = *(*int32)(unsafe.Add(a, uint32(hM+d1<<2)))
	if cp != int32(uint32(hT)>>(uint(hS)%32)) {
		hQ = d1
		d0 = d0 + hS
		hR = hT
		goto fH
	}
	hU = d1
	goto fA
fB:
	cq = int32(uint32(r) >> 4)
	goto fC
fD:
	d7 = 1
	hZ = d5
	h0 = d6
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h0&1 == 0 {
		goto af
	}
	h1 = 1
	d8 = (d7 + hZ) & hY
	d9 = *(*int32)(unsafe.Add(a, uint32(d4+d8<<2)))
	if cq != int32(uint32(d9)>>(uint(h1)%32)) {
		d7 = d7 + h1
		hZ = d8
		h0 = d9
		goto fI
	}
	ea = d8
	h2 = d9
	goto fE
fF:
	h4 = ba + 660
	qR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = qR - 1
	goto fG
cp:
	qW = *(*int32)(unsafe.Add(a, uint32(cr)))
	h8 = qW
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(W))) = ei | 8388608
	cs = *(*int32)(unsafe.Add(a, uint32(W+8)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ek&15 != 11 {
		ct = ek
		cu = ej
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	if bf == 0 {
		ct = ek
		cu = bf
		goto ag
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY | 8388608
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ct = qZ
	cu = bf
ag:
	q0 = base.B2i32(ct&16 == 0)
	if ct&16 == 0 {
		aA = W
		cy = q0
		aB = cs
		K = cu
		L = bb
		N = bc
		O = bd
		P = be
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = q1 + 668
	cw = c + 32
	cx = cu
	goto ct
cu:
	m.StepsLeft = b - 1
	q3 = Fn9339(m, cv, W, 4927, cw)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		h = W
		i = cv
		j = cw
		k = cx
		l = bb
		n = bc
		o = bd
		p = be
		q = 21
		goto a
	}
	ia = q3
	goto cv
cw:
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q6 = base.B2i32(az == 0)
	if az == 0 {
		aA = W
		cy = az
		aB = q6
		K = cx
		L = bb
		N = bc
		O = bd
		P = be
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(az)))
	ib = q7 | 8388608
	*(*int32)(unsafe.Add(a, uint32(az))) = ib
	ic = az
	id = ib
	goto cx
cy:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	if q9&32 == 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+1)))
	v = ie
	cz = base.B2i32(ra&64 == 0)
	goto cz
cA:
	el = 0
	rd = m.G1
	if rd == 2 {
		goto fJ
	}
	ih = el
	ii = el
fK:
	rk = m.G1
	if rk == 2 {
		goto fL
	}
	ij = el
fM:
	rr = m.G1
	if rr == 0 {
		goto fN
	}
	cA = ih
	cB = ii
fO:
	ru = m.G1
	if ru == 0 {
		goto fP
	}
	cC = cA
fQ:
	rw = m.G1
	im = 0
	if base.B2i32(rw == im)|base.B2i32(ij == im) != 0 {
		goto fR
	}
	in = cC
fS:
	em = in
ah:
	rz = m.G1
	if rz == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	rJ = m.G1
	if rJ == 1 {
		h = v
		i = cz
		j = aB
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 22
		goto a
	}
	X = ip
	goto cB
fJ:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 8
	rh = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(ig)))
	rj = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	ih = ri
	ii = rj
	goto fK
fU:
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = 0
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 4
	rF = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(io))) = cC
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = cB
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 8
	ip = 0
	goto ai
fL:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	ij = rq
	goto fM
fN:
	rs = m.G0
	ik = rs - 16
	m.G0 = ik
	rt = *(*int32)(unsafe.Add(a, _consts[30]))
	cA = rt
	cB = ik
	goto fO
fP:
	if cA == 0 {
		goto fV
	}
	rv = *(*int32)(unsafe.Add(a, _consts[31]))
	if rv == 0 {
		em = cA
		goto ah
	}
	m.StepsLeft = b - 1
	il = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = il
	cC = il
	goto fQ
fV:
	em = 20100960
	goto ah
fR:
	m.StepsLeft = b - 1
	rx = Fn11085(m, cC)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		goto fU
	}
	in = rx
	goto fS
fT:
	m.G0 = cB + 16
	ip = em
	goto ai
cC:
	rL = base.B2i32(X == 0)
	if X == 0 {
		eo = rL
		goto p
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if iq != 0 {
		eo = iq
		goto p
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if en != 0 {
		eo = en
		goto p
	}
	eq = en
	cD = v + 16
	goto x
p:
	ep = eo
	goto cD
cE:
	m.StepsLeft = b - 1
	rN = Fn10757(m, v, X)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		h = v
		i = X
		j = ep
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 23
		goto a
	}
	ir = rN
	goto cF
cG:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	rR = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	aC = rR
	cE = base.B2i32(rQ&64 == 0)
	goto cH
cI:
	er = 0
	rU = m.G1
	if rU == 2 {
		goto fW
	}
	it = er
	iu = er
fX:
	r1 = m.G1
	if r1 == 2 {
		goto fY
	}
	iv = er
fZ:
	r8 = m.G1
	if r8 == 0 {
		goto f0
	}
	cF = it
	cG = iu
f1:
	sb = m.G1
	if sb == 0 {
		goto f2
	}
	cH = cF
f3:
	sd = m.G1
	iy = 0
	if base.B2i32(sd == iy)|base.B2i32(iv == iy) != 0 {
		goto f4
	}
	iz = cH
f5:
	es = iz
aj:
	sg = m.G1
	if sg == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	sq = m.G1
	if sq == 1 {
		h = v
		i = aC
		j = cE
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 24
		goto a
	}
	ak = iB
	goto cJ
fW:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 8
	rY = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(is)))
	r0 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	it = rZ
	iu = r0
	goto fX
f7:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = 0
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = cH
	*(*int32)(unsafe.Add(a, uint32(iA)+4)) = cG
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 8
	iB = 0
	goto ak
fY:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	iv = r7
	goto fZ
f0:
	r9 = m.G0
	iw = r9 - 16
	m.G0 = iw
	sa = *(*int32)(unsafe.Add(a, _consts[30]))
	cF = sa
	cG = iw
	goto f1
f2:
	if cF == 0 {
		goto f8
	}
	sc = *(*int32)(unsafe.Add(a, _consts[31]))
	if sc == 0 {
		es = cF
		goto aj
	}
	m.StepsLeft = b - 1
	ix = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = ix
	cH = ix
	goto f3
f8:
	es = 20100960
	goto aj
f4:
	m.StepsLeft = b - 1
	se = Fn11085(m, cH)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		goto f7
	}
	iz = se
	goto f5
f6:
	m.G0 = cG + 16
	iB = es
	goto ak
cK:
	if ak == 0 {
		goto al
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if ss != 0 {
		goto al
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if st == 0 {
		bg = v + 16
		goto y
	}
al:
	goto cL
cM:
	m.StepsLeft = b - 1
	sv = Fn10757(m, v, ak)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		h = v
		i = aC
		j = ak
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 25
		goto a
	}
	iC = sv
	goto cN
cO:
	cI = 0
	sy = m.G1
	if sy == 2 {
		goto f9
	}
	et = v
	cJ = bg
	aD = r
	iD = cI
	iE = cI
ga:
	sI = m.G1
	if sI == 2 {
		goto gb
	}
	eu = cI
gc:
	sP = m.G1
	if sP == 0 {
		goto gd
	}
	ev = cI
	aE = iD
	cK = iE
ge:
	sR = m.G1
	if sR == 0 {
		goto gf
	}
	iH = ev
gg:
	sU = m.G1
	if iH != 0 {
		goto gh
	}
	iI = 1
gi:
	if iI != 0 {
		goto gj
	}
	iL = aD
	iM = aE
gk:
	s3 = m.G1
	if s3 == 0 {
		goto gl
	}
e:
	s5 = m.G1
	if s5 == 0 {
		goto gm
	}
am:
	tf = m.G1
	if tf == 1 {
		h = v
		i = aC
		j = bg
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 26
		goto a
	}
	goto cP
f9:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 20
	sC = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = *(*int32)(unsafe.Add(a, uint32(bh)))
	sE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	sG = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	et = sD
	cJ = sE
	aD = sF
	iD = sG
	iE = sH
	goto ga
an:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = iP
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = et
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = iO
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = cK
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 20
	goto am
gb:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eu = sO
	goto gc
gd:
	sQ = m.G0
	iF = sQ - 16
	m.G0 = iF
	iG = *(*int32)(unsafe.Add(a, uint32(cJ+24)))
	ev = base.B2i32(iG == 0)
	aE = iG
	cK = iF
	goto ge
gf:
	if ev != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	sS = Fn9940(m, aE, aD, cK+12)
	a = m.M
	b = m.StepsLeft
	if sS == 0 {
		goto e
	}
	sT = *(*int32)(unsafe.Add(a, _consts[2]))
	iH = sT
	goto gg
gh:
	iI = sU
	goto gi
gj:
	sV = m.G1
	iJ = 0
	if base.B2i32(sV == iJ)|base.B2i32(eu == iJ) != 0 {
		goto gn
	}
	Y = aE
gp:
	sY = m.G1
	if sY == 0 {
		goto gq
	}
	ew = aD
gr:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(eu == 1) != 0 {
		goto gs
	}
gt:
	s2 = m.G1
	if s2 == 0 {
		goto e
	}
	iL = ew
	iM = Y
	goto gk
gn:
	m.StepsLeft = b - 1
	sW = Fn9951(m, aE)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		iN = aD
		iO = aE
		iP = 0
		goto an
	}
	Y = sW
	goto gp
gq:
	m.StepsLeft = b - 1
	sZ = Fn9946(m, Y, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cJ+24))) = Y
	if Y == 0 {
		goto e
	}
	if Y&3 != 0 {
		goto e
	}
	ew = sZ
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn5546(m, et, Y)
	a = m.M
	b = m.StepsLeft
	iK = 1
	s1 = m.G1
	if s1 == iK {
		iN = ew
		iO = Y
		iP = iK
		goto an
	}
	goto gt
gl:
	m.StepsLeft = b - 1
	s4 = Fn9946(m, iM, iL)
	a = m.M
	b = m.StepsLeft
	goto e
gm:
	m.G0 = cK + 16
	goto am
cQ:
	th = *(*int32)(unsafe.Add(a, uint32(v+40)))
	if aC == th {
		goto b
	}
	ex = v + 16
	goto cR
cS:
	cL = 0
	tj = m.G1
	if tj == 2 {
		goto gu
	}
	ey = v
	cM = ex
	aF = r
	iQ = cL
	iR = cL
gv:
	tt = m.G1
	if tt == 2 {
		goto gw
	}
	ez = cL
gx:
	tA = m.G1
	if tA == 0 {
		goto gy
	}
	eA = cL
	aG = iQ
	cN = iR
gz:
	tC = m.G1
	if tC == 0 {
		goto gA
	}
	iU = eA
gB:
	tF = m.G1
	if iU != 0 {
		goto gC
	}
	iV = 1
gD:
	if iV != 0 {
		goto gE
	}
	iY = aF
	iZ = aG
gF:
	tO = m.G1
	if tO == 0 {
		goto gG
	}
f:
	tQ = m.G1
	if tQ == 0 {
		goto gH
	}
ao:
	t0 = m.G1
	if t0 == 1 {
		h = v
		i = ex
		j = bg
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 27
		goto a
	}
	goto b
gu:
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm - 20
	tn = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(tn)))
	to = *(*int32)(unsafe.Add(a, uint32(bj)))
	tp = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	ey = to
	cM = tp
	aF = tq
	iQ = tr
	iR = ts
	goto gv
ap:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = i2
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ey
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = i0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = cN
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 20
	goto ao
gw:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	ez = tz
	goto gx
gy:
	tB = m.G0
	iS = tB - 16
	m.G0 = iS
	iT = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	eA = base.B2i32(iT == 0)
	aG = iT
	cN = iS
	goto gz
gA:
	if eA != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tD = Fn9940(m, aG, aF, cN+12)
	a = m.M
	b = m.StepsLeft
	if tD == 0 {
		goto f
	}
	tE = *(*int32)(unsafe.Add(a, _consts[2]))
	iU = tE
	goto gB
gC:
	iV = tF
	goto gD
gE:
	tG = m.G1
	iW = 0
	if base.B2i32(tG == iW)|base.B2i32(ez == iW) != 0 {
		goto gI
	}
	Z = aG
gJ:
	tJ = m.G1
	if tJ == 0 {
		goto gK
	}
	eB = aF
gL:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(ez == 1) != 0 {
		goto gM
	}
gN:
	tN = m.G1
	if tN == 0 {
		goto f
	}
	iY = eB
	iZ = Z
	goto gF
gI:
	m.StepsLeft = b - 1
	tH = Fn9951(m, aG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		i0 = aF
		i1 = aG
		i2 = 0
		goto ap
	}
	Z = tH
	goto gJ
gK:
	m.StepsLeft = b - 1
	tK = Fn9946(m, Z, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM+24))) = Z
	if Z == 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	eB = tK
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn5546(m, ey, Z)
	a = m.M
	b = m.StepsLeft
	iX = 1
	tM = m.G1
	if tM == iX {
		i0 = eB
		i1 = Z
		i2 = iX
		goto ap
	}
	goto gN
gG:
	m.StepsLeft = b - 1
	tP = Fn9946(m, iZ, iY)
	a = m.M
	b = m.StepsLeft
	goto f
gH:
	m.G0 = cN + 16
	goto ao
cT:
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[60]))))
	if t2 == 1 {
		goto gO
	}
gP:
	t3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if t3 != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	t4 = *(*int32)(unsafe.Add(a, uint32(aa+184)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	if t4 != i4 {
		goto aq
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aa+188)))
	t6 = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if t5 != t6 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn9990(m, aa, i4)
	a = m.M
	b = m.StepsLeft
aq:
	eC = aa + 48
	t7 = *(*int32)(unsafe.Add(a, uint32(eC)))
	i5 = t7 - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = i5
	*(*int32)(unsafe.Add(a, uint32(c+28))) = i5
	t8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if t8 == 0 {
		goto gQ
	}
gR:
	goto k
gO:
	base.MemoryFill(m, i3+744, int32(0), int32(4093))
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, uint32(aa+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, aa+40)
	a = m.M
	b = m.StepsLeft
	goto gR
cU:
	m.G0 = c + 48
	goto cV
}
func Fn11590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gc, gd, ge, gf, gg, N, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, h, d, F, ej, ek, el, aG int32
	var aY, aZ, aH, aI, aJ, aK, bk, aL, aM, aN, aO, gA, gB, gC, gD, gE int32
	var gF, gG, i, gH, gI, em, en, bl, ah, c, gJ, eo, cz, g, gK, ep int32
	var gL, gM, e, gN, bm, eq, cA, er, es, et, eu, f, ev, j, k, ew int32
	var ex, aP, T, aQ, ab, aR, G, J, gO, ey, ez, gP, gQ, aS, H, gR int32
	var cB, aT, cC, aU, gS, gT, eA, eB, eC, cD, bn, cE, gU, eD, bo, cF int32
	var bp, bq, gV, br, cG, eE, gW, bs, gX, gY, a0, cH, gZ, eF, bt, cI int32
	var bu, bv, g0, bw, cJ, eG, g1, a1, a2, g2, g3, g4, eH, g5, g6, bx int32
	var cK, eI, eJ, by, a3, cL, g7, eK, bz, cM, bA, bB, g8, bC, cN, eL int32
	var g9, bD, ha, hb, a4, cO, hc, eM, bE, cP, bF, bG, hd, bH, cQ, eN int32
	var he, bI, hf, hg, hh, eO, hi, hj, cR, eP, hk, hl, eQ, hm, hn, a5 int32
	var V, W, X, a6, ac, ho, eR, hp, hq, hr, hs, eS, ax, ai, ht, hu int32
	var hv, hw, hx, hy, hz, eT, hA, hB, bJ, hC, eU, bK, hD, hE, hF, eV int32
	var hG, hH, eW, eX, a7, eY, eZ, e0, hI, bL, a8, cS, hJ, e1, bM, cT int32
	var bN, bO, hK, bP, cU, e2, hL, bQ, hM, hN, a9, cV, hO, e3, bR, cW int32
	var bS, bT, hP, bU, cX, e4, hQ, bV, hR, hS, hT, e5, hU, hV, cY, e6 int32
	var hW, hX, e7, hY, hZ, ba, Y, Z, aa, bb, ad, h0, h1, h2, h3, h4 int32
	var e8, ay, aj, h5, h6, h7, h8, h9, ia, ib, e9, ic, id, bW, ie, fa int32
	var bX, ig, ih, ii, fb, ij, ik, fc, fd, cZ, fe, ff, fg, fh, il, fi int32
	var az, bY, bZ, b0, aA, at, aB, aC, aD, im, c0, bc, in, c1, c2, c3 int32
	var c4, c5, bd, c6, c7, c8, c9, da, io, ip, iq, b1, b2, ir, is, db int32
	var dc, dd, b3, de, df, dg, dh, di, dj, dk, it, fj, dl, b4, b5, b6 int32
	var b7, b8, b9, ca, au, cb, iu, iv, iw, ix, cc, cd, iy, iz, iA, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, iB, fv, fw, L, ak, fx int32
	var af, ag, fy, fz, O, al, R, K, iC, fA, iD, iE, I, be, bf, iF int32
	var iG, iH, iI, iJ, fB, iK, U, aE, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, ce, iU, fC, iV, iW, iX, iY, iZ, bg, am, av, S, aw, i0, i1 int32
	var i2, i3, i4, i5, aV, i6, i7, i8, i9, ja, jb, jc, jd, fD, fE, fF int32
	var an, dm, dn, ae, ao, do, dp, dq, je, jf, jg, fG, jh, ji, jj, jk int32
	var jl, bh, ap, aq, ar, as, jm, jn, jo, jp, jq, jr, aF, js, jt, ju int32
	var jv, jw, jx, jy, fH, dr, ds, fI, jz, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, jA, fJ, jB, jC int32
	var jD, jE, jF, jG, jH, fK, jI, jJ, jK, jL, jM, jN, jO, fL, jP, jQ int32
	var aW, dM, jR, fM, jS, jT, jU, jV, jW, jX, jY, jZ, fN, j0, j1, j2 int32
	var j3, j4, j5, j6, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, j7, fO, j8, j9, ka, kb, kc, kd, ke int32
	var fP, kf, kg, kh, ki, kj, kk, kl, fQ, km, kn, d6, ko, fR, fS, kp int32
	var kq, kr, ks, kt, ku, kv, kw, fT, kx, ky, kz, kA, kB, kC, kD, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, kE, fU, kF, kG, kH, kI, kJ, kK, kL, fV, kM, kN, kO, kP int32
	var kQ, kR, kS, fW, kT, kU, aX, d7, kV, fX, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, fY, k4, k5, k6, k7, k8, k9, la, d8, d9, ea, fZ, f0, eb int32
	var ec, f1, f2, cy, f3, ed, f4, f5, ee, f6, f7, f8, f9, lb, ga, lc int32
	var ef, eg, eh, ei, ld, gb, bi, bj, le, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, lf, lg, lh, li int32
	var lj, lk, P, ll, lm, ln int32
	var lo, lp, lq int64
	_, _, _, _, _, _, _, _, _ = gV, g0, g8, hd, hK, hP, jS, kp, kW
	Q = 0
	gc = m.G1
	if gc == 2 {
		goto h
	}
	h = l0
	d = l1
	F = l2
	ej = Q
	ek = Q
	el = Q
	aG = Q
	aY = Q
	aZ = Q
	aH = Q
	aI = Q
	aJ = Q
	aK = Q
	bk = Q
	aL = Q
	aM = Q
	aN = Q
	aO = Q
i:
	gA = m.G1
	if gA == 2 {
		goto j
	}
	i = Q
k:
	gH = m.G1
	if gH == 0 {
		goto l
	}
	bl = ej
	ah = ek
	c = el
m:
	gJ = m.G1
	if gJ == 0 {
		goto n
	}
	cz = bl
	g = bk
o:
	gK = m.G1
	ep = 0
	if base.B2i32(gK == ep)|base.B2i32(i == ep) != 0 {
		goto p
	}
	e = aZ
q:
	gN = m.G1
	if gN == 0 {
		goto r
	}
	er = cz
	es = aY
	et = aI
	eu = aK
	f = aL
	ev = aM
	j = aN
	k = aO
s:
	ew = er
	ex = ah
	aP = aG
	T = es
	aQ = aH
	ab = et
	aR = aJ
	G = eu
	J = ev
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto u
	}
	aS = ew
	H = ex
v:
	gR = m.G1
	if gR == 0 {
		goto w
	}
	a5 = aS
	V = aP
	W = T
	X = aQ
	a6 = ab
	ac = aR
x:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	hs = m.G1
	if hs == 0 {
		goto C
	}
	ax = a5
	ai = a6
D:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
J:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(i == 6) != 0 {
		goto K
	}
	bJ = ax
L:
	hC = m.G1
	if hC == 0 {
		goto M
	}
	bK = bJ
N:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(i == 7) != 0 {
		goto O
	}
P:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(i == 8) != 0 {
		goto Q
	}
R:
	hH = m.G1
	if hH == 0 {
		goto S
	}
	eW = bK
	eX = V
	a7 = W
	eY = X
	eZ = ai
	e0 = ac
T:
	hI = m.G1
	if hI == 0 {
		goto U
	}
	ba = eW
	Y = eX
	Z = a7
	aa = eY
	bb = eZ
	ad = e0
V:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(i == 9) != 0 {
		goto W
	}
X:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 10) != 0 {
		goto Y
	}
Z:
	h4 = m.G1
	if h4 == 0 {
		goto aa
	}
	ay = ba
	aj = bb
ab:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(i == 11) != 0 {
		goto ac
	}
ad:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 12) != 0 {
		goto ae
	}
af:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(i == 13) != 0 {
		goto ag
	}
ah:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(i == 14) != 0 {
		goto ai
	}
	bW = ay
aj:
	ie = m.G1
	if ie == 0 {
		goto ak
	}
	bX = bW
al:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(i == 15) != 0 {
		goto am
	}
an:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(i == 16) != 0 {
		goto ao
	}
ap:
	ik = m.G1
	if ik == 0 {
		goto aq
	}
	fc = bX
	fd = Y
	cZ = Z
	fe = aa
	ff = aj
	fg = ad
ar:
	if G != 0 {
		goto as
	}
	fh = cZ
at:
	il = m.G1
	if il != 0 {
		goto au
	}
	fi = fh
av:
	az = fc
	bY = H
	bZ = fd
	b0 = cZ
	aA = fe
	at = ff
	aB = fg
	aC = fi
	aD = J
c:
	im = m.G1
	if im == 0 {
		goto aw
	}
	bc = b0
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	c3 = az
	c4 = bY
	c5 = bZ
	bd = bc
	c6 = aA
	c7 = at
	c8 = aB
	c9 = aC
	da = aD
az:
	io = m.G1
	if io == 0 {
		goto aA
	}
	b1 = h
	b2 = F
aB:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(i == 17) != 0 {
		goto aC
	}
aD:
	db = b1
	dc = b2
	dd = c3
	b3 = c4
	de = c5
	df = bd
	dg = c6
	dh = c7
	di = c8
	dj = c9
	dk = da
d:
	it = m.G1
	if it == 0 {
		goto aE
	}
	fj = db
	dl = dc
	b4 = dd
	b5 = b3
	b6 = de
	b7 = df
	b8 = dg
	b9 = dh
	ca = di
	au = dj
	cb = dk
aF:
	iu = m.G1
	if iu == 0 {
		goto aG
	}
	cc = fj
	cd = dl
aH:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(i == 18) != 0 {
		goto aI
	}
aJ:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	fk = cc
	fl = cd
	fm = b4
	fn = b5
	fo = b6
	fp = b7
	fq = b8
	fr = b9
	fs = ca
	ft = au
	fu = cb
aL:
	iB = m.G1
	if iB == 0 {
		goto aM
	}
	fv = fn
	fw = fo
aN:
	L = fk
	ak = fl
	fx = fm
	af = fv
	ag = fw
	fy = fp
	fz = fq
	O = fr
	al = fs
	R = ft
	K = fu
aO:
	iC = m.G1
	if iC == 0 {
		goto aP
	}
	I = fx
	be = fy
	bf = fz
aQ:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 19) != 0 {
		goto aR
	}
aS:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(i == 20) != 0 {
		goto aT
	}
aU:
	iJ = m.G1
	if iJ == 0 {
		goto aV
	}
	U = be
	aE = bf
aW:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(i == 21) != 0 {
		goto aX
	}
aY:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(i == 22) != 0 {
		goto aZ
	}
a0:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(i == 23) != 0 {
		goto a1
	}
a2:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(i == 24) != 0 {
		goto a3
	}
	ce = aE
a4:
	iU = m.G1
	if iU == 0 {
		goto a5
	}
	bg = ak
	am = af
	av = ag
	S = ce
	aw = al
a6:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(i == 25) != 0 {
		goto a7
	}
a8:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(i == 26) != 0 {
		goto a9
	}
ba:
	i4 = m.G1
	if i4 == 0 {
		goto bb
	}
	aV = bg
bc:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(i == 27) != 0 {
		goto bd
	}
be:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(i == 28) != 0 {
		goto bf
	}
bg:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(i == 29) != 0 {
		goto bh
	}
bi:
	jc = m.G1
	if jc == 0 {
		goto bj
	}
	fD = aV
	fE = am
	fF = av
	an = R
bk:
	dm = L
	dn = fD
	ae = fE
	ao = fF
	do = U
	dp = O
	dq = aw
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(i == 30) != 0 {
		goto bm
	}
bn:
	jg = m.G1
	if jg == 0 {
		goto bo
	}
	bh = dm
	ap = dn
	aq = do
	ar = dp
	as = dq
bp:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(i == 31) != 0 {
		goto bq
	}
br:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 32) != 0 {
		goto bs
	}
bt:
	jq = m.G1
	if jq == 0 {
		goto bu
	}
	aF = bh
bv:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 33) != 0 {
		goto bw
	}
bx:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 34) != 0 {
		goto by
	}
bz:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(i == 35) != 0 {
		goto bA
	}
bB:
	jy = m.G1
	if jy == 0 {
		goto bC
	}
	ds = ae
	fI = ao
bD:
	jz = m.G1
	if jz == 0 {
		ef = ds
		eg = c
		eh = e
		ei = g
		goto e
	}
	dt = aF
	du = d
	dv = ap
	dw = I
	dx = i
	dy = ds
	dz = c
	dA = fI
	dB = aq
	dC = e
	dD = S
	dE = ar
	dF = as
	dG = an
	dH = g
	dI = f
	dJ = K
	dK = j
	dL = k
bE:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(dx == 36) != 0 {
		goto bF
	}
bG:
	j6 = m.G1
	if j6 == 0 {
		goto bH
	}
	dN = dt
	dO = du
	dP = dv
	dQ = dw
	dR = dx
	dS = dy
	dT = dz
	dU = dA
	dV = dB
	dW = dC
	dX = dD
	dY = dE
	dZ = dF
	d0 = dG
	d1 = dH
	d2 = dI
	d3 = dJ
	d4 = dK
	d5 = dL
bI:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(dR == 37) != 0 {
		goto bJ
	}
bK:
	kD = m.G1
	if kD == 0 {
		goto bL
	}
	cf = dN
	cg = dO
	ch = dP
	ci = dQ
	cj = dR
	ck = dS
	cl = dT
	cm = dU
	cn = dV
	co = dW
	cp = dX
	cq = dY
	cr = dZ
	cs = d0
	ct = d1
	cu = d2
	cv = d3
	cw = d4
	cx = d5
f:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(cj == 38) != 0 {
		goto bM
	}
bN:
	la = m.G1
	if la == 0 {
		goto bO
	}
	d8 = cf
	d9 = cg
	ea = ch
	fZ = ci
	f0 = cj
	eb = ck
	ec = cl
	f1 = cm
	f2 = cn
	cy = co
	f3 = cp
	ed = cq
	f4 = cr
	f5 = cs
	ee = ct
	f6 = cu
	f7 = cv
	f8 = cw
	f9 = cx
bP:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f0 == 39) != 0 {
		goto bQ
	}
bR:
	ef = eb
	eg = ec
	eh = cy
	ei = ee
e:
	ld = m.G1
	if ld == 0 {
		goto bS
	}
	gb = ef
bT:
	bi = gb
	bj = eg
b:
	le = m.G1
	if le == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 72
	gg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	gi = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(N)+28))
	gp = *(*int32)(unsafe.Add(a, uint32(N)+32))
	gq = *(*int32)(unsafe.Add(a, uint32(N)+36))
	gr = *(*int32)(unsafe.Add(a, uint32(N)+40))
	gs = *(*int32)(unsafe.Add(a, uint32(N)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(N)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(N)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(N)+56))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+60))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+68))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = gh
	d = gz
	F = gi
	ej = gj
	ek = gk
	el = gm
	aG = gl
	aY = gn
	aZ = gp
	aH = gq
	aI = gr
	aJ = gs
	aK = gt
	bk = gu
	aL = gv
	aM = gw
	aN = gx
	aO = gy
	goto i
a:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = E
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = D
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 72
	m.StepsLeft = b
	return 0
j:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	i = gG
	goto k
l:
	gI = m.G0
	em = gI - 32
	m.G0 = em
	en = *(*int32)(unsafe.Add(a, uint32(h+276)))
	bl = base.B2i32(en == 0)
	ah = en
	c = em
	goto m
n:
	if bl != 0 {
		dt = h
		du = d
		dv = F
		dw = bl
		dx = i
		dy = ah
		dz = c
		dA = aG
		dB = aY
		dC = aZ
		dD = aH
		dE = aI
		dF = aJ
		dG = aK
		dH = bk
		dI = aL
		dJ = aM
		dK = aN
		dL = aO
		goto bE
	}
	eo = base.B2i32(268435456 <= uint32(ah))
	if 268435456 <= uint32(ah) {
		dN = h
		dO = d
		dP = F
		dQ = eo
		dR = i
		dS = ah
		dT = c
		dU = aG
		dV = aY
		dW = aZ
		dX = aH
		dY = aI
		dZ = aJ
		d0 = aK
		d1 = bk
		d2 = aL
		d3 = aM
		d4 = aN
		d5 = aO
		goto bI
	}
	cz = eo
	g = ah << 4
	goto o
p:
	m.StepsLeft = b - 1
	gL = Fn5715(m, g)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		l = h
		n = d
		o = F
		p = cz
		q = ah
		r = c
		s = aG
		t = aY
		u = aZ
		v = aH
		w = aI
		x = aJ
		y = aK
		z = g
		A = aL
		B = aM
		C = aN
		D = aO
		E = 0
		goto a
	}
	e = gL
	goto q
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h+280)))
	eq = base.B2i32(bm == 0)
	if bm == 0 {
		cf = h
		cg = d
		ch = F
		ci = eq
		cj = i
		ck = ah
		cl = c
		cm = aG
		cn = bm
		co = e
		cp = aH
		cq = aI
		cr = aJ
		cs = aK
		ct = g
		cu = aL
		cv = aM
		cw = aN
		cx = aO
		goto f
	}
	cA = 0
	er = eq
	es = bm
	et = cA
	eu = cA
	f = h + 380
	ev = cA
	j = e - 16
	k = h + 388
	goto s
u:
	ey = c + 8
	lo = *(*int64)(unsafe.Add(a, uint32(T+4)))
	*(*int64)(unsafe.Add(a, uint32(ey))) = lo
	ez = 12
	gP = *(*int32)(unsafe.Add(a, uint32(T+ez)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP*ez)+uint32(_consts[61]))))
	aS = ey
	H = gQ
	goto v
w:
	switch H {
	case 0:
		goto bV
	case 1:
	case 2:
		c3 = aS
		c4 = H
		c5 = aP
		bd = T
		c6 = aQ
		c7 = ab
		c8 = aR
		c9 = G
		da = J
		goto az
	case 3:
		eW = aS
		eX = aP
		a7 = T
		eY = aQ
		eZ = ab
		e0 = aR
		goto T
	case 4:
		fc = aS
		fd = aP
		cZ = T
		fe = aQ
		ff = ab
		fg = aR
		goto ar
	default:
		az = aS
		bY = H
		bZ = aP
		b0 = T
		aA = aQ
		at = ab
		aB = aR
		aC = G
		aD = J
		goto c
	}
	by = c + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(f)))
	eK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bz = cL
	cM = g7 - 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(uint32(cM-bz)>>1) + bz
	bB = *(*int32)(unsafe.Add(a, uint32(eK+bA<<2)))
	if a3 == bB {
		goto bX
	}
	g8 = base.B2i32(uint32(bB) < uint32(a3))
	if uint32(bB) < uint32(a3) {
		goto bY
	}
	bC = bz
bZ:
	if uint32(bB) < uint32(a3) {
		goto b0
	}
	cN = bA - 1
b1:
	if uint32(bC) <= uint32(cN) {
		bz = bC
		cM = cN
		goto bW
	}
	eL = bC - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = eL + cL
	g9 = *(*int32)(unsafe.Add(a, uint32(eK+eL<<2)))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = a3 - g9
b2:
	bD = c + 16
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = ha + hb
	cO = 0
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	eM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bE = cO
	cP = hc - 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(uint32(cP-bE)>>1) + bE
	bG = *(*int32)(unsafe.Add(a, uint32(eM+bF<<2)))
	if a4 == bG {
		goto b4
	}
	hd = base.B2i32(uint32(bG) < uint32(a4))
	if uint32(bG) < uint32(a4) {
		goto b5
	}
	bH = bE
b6:
	if uint32(bG) < uint32(a4) {
		goto b7
	}
	cQ = bF - 1
b8:
	if uint32(bH) <= uint32(cQ) {
		bE = bH
		cP = cQ
		goto b3
	}
	eN = bH - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eN + cO
	he = *(*int32)(unsafe.Add(a, uint32(eM+eN<<2)))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = a4 - he
b9:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bI == hf {
		goto ca
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h+388)))
	eO = hh + bI<<2
	hi = *(*int32)(unsafe.Add(a, uint32(eO+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(eO)))
	cR = hi + (hj ^ -1)
cb:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR + base.B2i32(cR == eP)
	hk = *(*int32)(unsafe.Add(a, uint32(T+20)))
	hl = *(*int32)(unsafe.Add(a, uint32(T+16)))
	eQ = h + 356
	hm = *(*int32)(unsafe.Add(a, uint32(eQ)))
	hn = *(*int32)(unsafe.Add(a, uint32(h+360)))
	a5 = bI
	V = hk
	W = hl
	X = hn
	a6 = hm
	ac = eQ
	goto x
bV:
	cB = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == cB {
		cD = cB
		goto g
	}
	cC = ab
	aU = j + ab<<4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aU)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+4)))
	if uint32(gT) < uint32(aT) {
		goto cd
	}
	eA = 16
	eB = aU + eA
	lp = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(eB))) = lq
	eC = cC - 1
	if eC != 0 {
		cC = eC
		aU = aU - eA
		goto cc
	}
	cD = cB
g:
	bn = c + 24
	cE = 0
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bo = cE
	cF = gU - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(uint32(cF-bo)>>1) + bo
	bq = *(*int32)(unsafe.Add(a, uint32(eD+bp<<2)))
	if aT == bq {
		goto cf
	}
	gV = base.B2i32(uint32(bq) < uint32(aT))
	if uint32(bq) < uint32(aT) {
		goto cg
	}
	br = bo
ch:
	if uint32(bq) < uint32(aT) {
		goto ci
	}
	cG = bp - 1
cj:
	if uint32(br) <= uint32(cG) {
		bo = br
		cF = cG
		goto ce
	}
	eE = br - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eE + cE
	gW = *(*int32)(unsafe.Add(a, uint32(eD+eE<<2)))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aT - gW
ck:
	bs = c + 16
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = gX + gY
	cH = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bt = cH
	cI = gZ - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(uint32(cI-bt)>>1) + bt
	bv = *(*int32)(unsafe.Add(a, uint32(eF+bu<<2)))
	if a0 == bv {
		goto cm
	}
	g0 = base.B2i32(uint32(bv) < uint32(a0))
	if uint32(bv) < uint32(a0) {
		goto cn
	}
	bw = bt
co:
	if uint32(bv) < uint32(a0) {
		goto cp
	}
	cJ = bu - 1
cq:
	if uint32(bw) <= uint32(cJ) {
		bt = bw
		cI = cJ
		goto cl
	}
	eG = bw - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eG + cH
	g1 = *(*int32)(unsafe.Add(a, uint32(eF+eG<<2)))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = a0 - g1
cr:
	a1 = e + cD<<4
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a2 == g2 {
		goto cs
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	eH = g4 + a2<<2
	g5 = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	bx = g5 + (g6 ^ -1)
ct:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	eI = base.B2i32(bx == cK) + bx
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eI
	if ab != 0 {
		goto cu
	}
	eJ = a2
cv:
	az = a2
	bY = a1
	bZ = bx
	b0 = T
	aA = eI
	at = ab + 1
	aB = cK
	aC = G
	aD = eJ
	goto c
cd:
	cD = cC
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + bp
	goto ck
cg:
	br = bp + 1
	goto ch
ci:
	cG = cF
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = cH + bu
	goto cr
cn:
	bw = bu + 1
	goto co
cp:
	cJ = cI
	goto cq
cs:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = g3
	goto ct
cu:
	eJ = J
	goto cv
bX:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = cL + bA
	goto b2
bY:
	bC = bA + 1
	goto bZ
b0:
	cN = cM
	goto b1
b4:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD))) = cO + bF
	goto b9
b5:
	bH = bF + 1
	goto b6
b7:
	cQ = cP
	goto b8
ca:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = hg
	goto cb
y:
	m.StepsLeft = b - 1
	Fn11515(m, d, a6, X)
	a = m.M
	b = m.StepsLeft
	eR = 1
	hp = m.G1
	if hp == eR {
		l = h
		n = d
		o = F
		p = a5
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = a6
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = eR
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn11523(m, d, 58)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		l = h
		n = d
		o = F
		p = a5
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = a6
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 2
		goto a
	}
	goto B
C:
	eS = *(*int32)(unsafe.Add(a, uint32(h+452)))
	ax = a5 + eS
	ai = eS
	goto D
E:
	m.StepsLeft = b - 1
	Fn11521(m, d, ax, 0)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		l = h
		n = d
		o = F
		p = ax
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn11515(m, d, 16995060, 2)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		l = h
		n = d
		o = F
		p = ax
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn11522(m, d, W, V)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		l = h
		n = d
		o = F
		p = ax
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 5
		goto a
	}
	goto J
K:
	eT = 1
	m.StepsLeft = b - 1
	hA = Fn11591(m, h, eT, e)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == eT {
		l = h
		n = d
		o = F
		p = ax
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 6
		goto a
	}
	bJ = hA
	goto L
M:
	eU = base.B2i32(bJ == 0)
	if bJ == 0 {
		db = h
		dc = F
		dd = eU
		b3 = H
		de = V
		df = W
		dg = X
		dh = ai
		di = ac
		dj = G
		dk = J
		goto d
	}
	bK = eU
	goto N
O:
	m.StepsLeft = b - 1
	Fn11523(m, d, 10)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		l = h
		n = d
		o = F
		p = bK
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 7
		goto a
	}
	goto P
Q:
	eV = 1
	m.StepsLeft = b - 1
	Fn11592(m, h, d, F, eV, e, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == eV {
		l = h
		n = d
		o = F
		p = bK
		q = H
		r = c
		s = V
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 8
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5740(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = H
	bj = c
	goto b
U:
	bL = c + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(f)))
	e1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bM = cS
	cT = hJ - 1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(uint32(cT-bM)>>1) + bM
	bO = *(*int32)(unsafe.Add(a, uint32(e1+bN<<2)))
	if a8 == bO {
		goto cx
	}
	hK = base.B2i32(uint32(bO) < uint32(a8))
	if uint32(bO) < uint32(a8) {
		goto cy
	}
	bP = bM
cz:
	if uint32(bO) < uint32(a8) {
		goto cA
	}
	cU = bN - 1
cB:
	if uint32(bP) <= uint32(cU) {
		bM = bP
		cT = cU
		goto cw
	}
	e2 = bP - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e2 + cS
	hL = *(*int32)(unsafe.Add(a, uint32(e1+e2<<2)))
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = a8 - hL
cC:
	bQ = c + 16
	hM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = hM + hN
	cV = 0
	hO = *(*int32)(unsafe.Add(a, uint32(f)))
	e3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bR = cV
	cW = hO - 1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(uint32(cW-bR)>>1) + bR
	bT = *(*int32)(unsafe.Add(a, uint32(e3+bS<<2)))
	if a9 == bT {
		goto cE
	}
	hP = base.B2i32(uint32(bT) < uint32(a9))
	if uint32(bT) < uint32(a9) {
		goto cF
	}
	bU = bR
cG:
	if uint32(bT) < uint32(a9) {
		goto cH
	}
	cX = bS - 1
cI:
	if uint32(bU) <= uint32(cX) {
		bR = bU
		cW = cX
		goto cD
	}
	e4 = bU - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e4 + cV
	hQ = *(*int32)(unsafe.Add(a, uint32(e3+e4<<2)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = a9 - hQ
cJ:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bV == hR {
		goto cK
	}
	hT = *(*int32)(unsafe.Add(a, uint32(h+388)))
	e5 = hT + bV<<2
	hU = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	hV = *(*int32)(unsafe.Add(a, uint32(e5)))
	cY = hU + (hV ^ -1)
cL:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cY + base.B2i32(cY == e6)
	hW = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	hX = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	e7 = h + 356
	hY = *(*int32)(unsafe.Add(a, uint32(e7)))
	hZ = *(*int32)(unsafe.Add(a, uint32(h+360)))
	ba = bV
	Y = hW
	Z = hX
	aa = hZ
	bb = hY
	ad = e7
	goto V
cx:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = cS + bN
	goto cC
cy:
	bP = bN + 1
	goto cz
cA:
	cU = cT
	goto cB
cE:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV + bS
	goto cJ
cF:
	bU = bS + 1
	goto cG
cH:
	cX = cW
	goto cI
cK:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = hS
	goto cL
W:
	m.StepsLeft = b - 1
	Fn11515(m, d, bb, aa)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		l = h
		n = d
		o = F
		p = ba
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = bb
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 9
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn11523(m, d, 58)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		l = h
		n = d
		o = F
		p = ba
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = bb
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 10
		goto a
	}
	goto Z
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(h+452)))
	ay = ba + e8
	aj = e8
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn11521(m, d, ay, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		l = h
		n = d
		o = F
		p = ay
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 11
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn11515(m, d, 16995060, 2)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		l = h
		n = d
		o = F
		p = ay
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 12
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11522(m, d, Z, Y)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		l = h
		n = d
		o = F
		p = ay
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 13
		goto a
	}
	goto ah
ai:
	e9 = 1
	m.StepsLeft = b - 1
	ic = Fn11591(m, h, e9, e)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == e9 {
		l = h
		n = d
		o = F
		p = ay
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 14
		goto a
	}
	bW = ic
	goto aj
ak:
	fa = base.B2i32(bW == 0)
	if bW == 0 {
		db = h
		dc = F
		dd = fa
		b3 = H
		de = Y
		df = Z
		dg = aa
		dh = aj
		di = ad
		dj = G
		dk = J
		goto d
	}
	bX = fa
	goto al
am:
	m.StepsLeft = b - 1
	Fn11523(m, d, 10)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		l = h
		n = d
		o = F
		p = bX
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 15
		goto a
	}
	goto an
ao:
	fb = 1
	m.StepsLeft = b - 1
	Fn11592(m, h, d, F, fb, e, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == fb {
		l = h
		n = d
		o = F
		p = bX
		q = H
		r = c
		s = Y
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = g
		A = f
		B = J
		C = j
		D = k
		E = 16
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5740(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = H
	bj = c
	goto b
as:
	fh = G
	goto at
au:
	fi = G
	goto av
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if c0 != 0 {
		ew = az
		ex = bY
		aP = bZ
		T = c0
		aQ = aA
		ab = at
		aR = aB
		G = aC
		J = aD
		goto t
	}
	bc = c0
	goto ax
ay:
	c1 = 17005138
	c2 = 20
	switch at {
	case 0:
		fj = h
		dl = F
		b4 = az
		b5 = c1
		b6 = c2
		b7 = bc
		b8 = aA
		b9 = at
		ca = aB
		au = aC
		cb = aD
		goto aF
	case 1:
		fk = h
		fl = F
		fm = az
		fn = c1
		fo = c2
		fp = bc
		fq = aA
		fr = at
		fs = aB
		ft = aC
		fu = aD
		goto aL
	default:
		L = h
		ak = F
		fx = az
		af = c1
		ag = c2
		fy = bc
		fz = aA
		O = at
		al = aB
		R = aC
		K = aD
		goto aO
	}
aA:
	ip = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	iq = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	b1 = iq
	b2 = ip
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn11522(m, d, b1, b2)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		l = b1
		n = d
		o = b2
		p = c3
		q = c4
		r = c
		s = c5
		t = bd
		u = e
		v = c6
		w = c7
		x = c8
		y = c9
		z = g
		A = f
		B = da
		C = j
		D = k
		E = 17
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5740(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = b3
	bj = c
	goto b
aG:
	iv = base.B2i32(au == 0)
	if au == 0 {
		cf = iv
		cg = d
		ch = dl
		ci = b4
		cj = i
		ck = b5
		cl = c
		cm = b6
		cn = b7
		co = e
		cp = b8
		cq = b9
		cr = ca
		cs = au
		ct = g
		cu = f
		cv = cb
		cw = j
		cx = k
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(au+20)))
	ix = *(*int32)(unsafe.Add(a, uint32(au+16)))
	cc = ix
	cd = iw
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn11522(m, d, cc, cd)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		l = cc
		n = d
		o = cd
		p = b4
		q = b5
		r = c
		s = b6
		t = b7
		u = e
		v = b8
		w = b9
		x = ca
		y = au
		z = g
		A = f
		B = cb
		C = j
		D = k
		E = 18
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5740(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = 4
	bj = c
	goto b
aM:
	fv = 17005159
	fw = 19
	goto aN
aP:
	fA = L + 356
	iD = *(*int32)(unsafe.Add(a, uint32(fA)))
	iE = *(*int32)(unsafe.Add(a, uint32(L+360)))
	I = fA
	be = iE
	bf = iD
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn11515(m, d, bf, be)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = be
		u = e
		v = bf
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 19
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn11523(m, d, 58)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = be
		u = e
		v = bf
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 20
		goto a
	}
	goto aU
aV:
	fB = L + 452
	iK = *(*int32)(unsafe.Add(a, uint32(fB)))
	U = fB
	aE = K + iK
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn11521(m, d, aE, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 21
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn11515(m, d, 16995060, 2)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 22
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn11522(m, d, af, ag)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 23
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	iS = Fn11591(m, L, O, e)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = c
		s = ag
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 24
		goto a
	}
	ce = iS
	goto a4
a5:
	if ce != 0 {
		d8 = L
		d9 = d
		ea = ak
		fZ = I
		f0 = i
		eb = af
		ec = c
		f1 = ag
		f2 = U
		cy = e
		f3 = ce
		ed = O
		f4 = al
		f5 = R
		ee = g
		f6 = f
		f7 = K
		f8 = j
		f9 = k
		goto bP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	iV = *(*int32)(unsafe.Add(a, uint32(fC+16)))
	iW = *(*int32)(unsafe.Add(a, uint32(fC+20)))
	iX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	iZ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bg = iY
	am = iW
	av = iV
	S = iZ
	aw = iX
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn11515(m, d, bg, S)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		l = L
		n = d
		o = bg
		p = I
		q = am
		r = c
		s = av
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 25
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn11523(m, d, 58)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		l = L
		n = d
		o = bg
		p = I
		q = am
		r = c
		s = av
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 26
		goto a
	}
	goto ba
bb:
	i5 = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = aw + i5
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn11521(m, d, aV, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = c
		s = av
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 27
		goto a
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn11515(m, d, 16995060, 2)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = c
		s = av
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 28
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn11522(m, d, av, am)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = c
		s = av
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 29
		goto a
	}
	goto bi
bj:
	jd = base.B2i32(O == 1)
	if O == 1 {
		ef = am
		eg = c
		eh = e
		ei = g
		goto e
	}
	fD = jd
	fE = e + 20
	fF = O - 1
	an = L + 452
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn11523(m, d, 10)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		l = dm
		n = d
		o = dn
		p = I
		q = ae
		r = c
		s = ao
		t = do
		u = e
		v = S
		w = dp
		x = dq
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 30
		goto a
	}
	goto bn
bo:
	fG = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	jh = *(*int32)(unsafe.Add(a, uint32(fG+20)))
	ji = *(*int32)(unsafe.Add(a, uint32(fG+16)))
	jj = *(*int32)(unsafe.Add(a, uint32(ae)))
	jk = *(*int32)(unsafe.Add(a, uint32(I)))
	jl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bh = jk
	ap = jl
	aq = ji
	ar = jj
	as = jh
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn11515(m, d, bh, ap)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		l = bh
		n = d
		o = ap
		p = I
		q = ae
		r = c
		s = ao
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 31
		goto a
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn11523(m, d, 58)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		l = bh
		n = d
		o = ap
		p = I
		q = ae
		r = c
		s = ao
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 32
		goto a
	}
	goto bt
bu:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	aF = ar + jr
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn11521(m, d, aF, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = c
		s = ao
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 33
		goto a
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn11515(m, d, 16995060, 2)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = c
		s = ao
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 34
		goto a
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn11522(m, d, aq, as)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = c
		s = ao
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = g
		A = f
		B = K
		C = j
		D = k
		E = 35
		goto a
	}
	goto bB
bC:
	fH = ae + 16
	dr = ao - 1
	if dr != 0 {
		dm = aF
		dn = ap
		ae = fH
		ao = dr
		do = aq
		dp = ar
		dq = as
		goto bl
	}
	ds = fH
	fI = dr
	goto bD
bF:
	fJ = 0
	jB = m.G1
	if jB == 2 {
		goto cM
	}
	fK = fJ
cN:
	jI = m.G1
	if jI == 2 {
		goto cO
	}
	fL = fJ
cP:
	jP = m.G1
	if jP == 0 {
		goto cQ
	}
	dM = fK
cR:
	jR = m.G1
	fM = 0
	if base.B2i32(jR == fM)|base.B2i32(fL == fM) != 0 {
		goto cS
	}
cT:
	jU = m.G1
	if jU == 0 {
		goto cU
	}
cV:
	j5 = m.G1
	if j5 == 1 {
		l = dt
		n = du
		o = dv
		p = dw
		q = dy
		r = dz
		s = dA
		t = dB
		u = dC
		v = dD
		w = dE
		x = dF
		y = dG
		z = dH
		A = dI
		B = dJ
		C = dK
		D = dL
		E = 36
		goto a
	}
	goto bG
cM:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	fK = jH
	goto cN
cW:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	fN = 4
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + fN
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = dM
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + fN
	goto cV
cO:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fL = jO
	goto cP
cQ:
	jQ = m.G0
	aW = jQ - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 486
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 16799062
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 16909643
	*(*int32)(unsafe.Add(a, uint32(aW))) = 16952918
	dM = aW
	goto cR
cS:
	m.StepsLeft = b - 1
	jS = Fn12569(m, 20085776, 17012994, dM)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto cW
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fO = 0
	j8 = m.G1
	if j8 == 2 {
		goto cX
	}
	fP = fO
cY:
	kf = m.G1
	if kf == 2 {
		goto cZ
	}
	fQ = fO
c0:
	km = m.G1
	if km == 0 {
		goto c1
	}
	d6 = fP
c2:
	ko = m.G1
	fR = 0
	if base.B2i32(ko == fR)|base.B2i32(fQ == fR) != 0 {
		goto c3
	}
c4:
	kr = m.G1
	if kr == 0 {
		goto c5
	}
c6:
	kC = m.G1
	if kC == 1 {
		l = dN
		n = dO
		o = dP
		p = dQ
		q = dS
		r = dT
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = d0
		z = d1
		A = d2
		B = d3
		C = d4
		D = d5
		E = 37
		goto a
	}
	goto bK
cX:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	fP = ke
	goto cY
c7:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = 0
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	fT = 4
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + fT
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = d6
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + fT
	goto c6
cZ:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fQ = kl
	goto c0
c1:
	kn = *(*int32)(unsafe.Add(a, _consts[54]))
	d6 = kn
	goto c2
c3:
	fS = 1
	m.StepsLeft = b - 1
	kp = Fn12575(m, 17004160, 33, fS, d6)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == fS {
		goto c7
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	fU = 0
	kF = m.G1
	if kF == 2 {
		goto c8
	}
	fV = fU
c9:
	kM = m.G1
	if kM == 2 {
		goto da
	}
	fW = fU
db:
	kT = m.G1
	if kT == 0 {
		goto dc
	}
	d7 = fV
dd:
	kV = m.G1
	fX = 0
	if base.B2i32(kV == fX)|base.B2i32(fW == fX) != 0 {
		goto de
	}
df:
	kY = m.G1
	if kY == 0 {
		goto dg
	}
dh:
	k9 = m.G1
	if k9 == 1 {
		l = cf
		n = cg
		o = ch
		p = ci
		q = ck
		r = cl
		s = cm
		t = cn
		u = co
		v = cp
		w = cq
		x = cr
		y = cs
		z = ct
		A = cu
		B = cv
		C = cw
		D = cx
		E = 38
		goto a
	}
	goto bN
c8:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	fV = kL
	goto c9
di:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + fY
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = d7
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + fY
	goto dh
da:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fW = kS
	goto db
dc:
	kU = m.G0
	aX = kU - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 563
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 16799062
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 16909643
	*(*int32)(unsafe.Add(a, uint32(aX))) = 16973472
	d7 = aX
	goto dd
de:
	m.StepsLeft = b - 1
	kW = Fn12569(m, 20085776, 17012994, d7)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto di
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	ga = 1
	m.StepsLeft = b - 1
	Fn11592(m, d8, d9, ea, ed, cy, ga)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == ga {
		l = d8
		n = d9
		o = ea
		p = fZ
		q = eb
		r = ec
		s = f1
		t = f2
		u = cy
		v = f3
		w = ed
		x = f4
		y = f5
		z = ee
		A = f6
		B = f7
		C = f8
		D = f9
		E = 39
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5740(m, eh, ei)
	a = m.M
	b = m.StepsLeft
	gb = 0
	goto bT
bU:
	m.G0 = bj + 32
	m.StepsLeft = b
	return bi
}
func Fn11946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, ge, gf, gg, gh, gi, H, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, b, f, g, e, d, dJ, dK, cO, B, C, dL, z, gw int32
	var gx, gy, gz, gA, gB, gC, h, gD, gE, dM, dN, gF, bI, az, an, gG int32
	var dO, cP, gH, gI, gJ, gK, gL, dP, gM, gN, aA, dQ, gO, gP, gQ, gR int32
	var gS, gT, gU, dR, gV, aZ, dS, gW, dT, gX, cQ, gY, dU, gZ, g0, dV int32
	var g1, dW, g2, g3, dX, cR, g4, g5, g6, g7, g8, g9, ha, dY, hb, hc int32
	var hd, cS, he, cT, hf, hg, A, hh, aB, bJ, hi, dZ, d0, d1, d2, cU int32
	var bK, hj, d3, hk, hl, a0, hm, hn, ho, a1, a2, hp, bL, d4, cV, Y int32
	var hq, cW, hr, hs, ht, hu, hv, d5, hw, hx, aC, d6, hy, hz, hA, hB int32
	var hC, hD, hE, d7, hF, a3, d8, hG, d9, hH, cX, hI, ea, hJ, hK, eb int32
	var hL, ec, hM, hN, ed, cY, hO, hP, hQ, hR, hS, hT, hU, ee, hV, hW int32
	var hX, cZ, hY, c0, hZ, aD, h0, h1, ef, a4, ao, h2, h3, eg, eh, h4 int32
	var a5, aE, N, h5, ap, h6, ei, ej, ek, h7, bM, c1, bN, h8, h9, ia int32
	var ib, el, K, aF, aG, ic, bO, id, em, bP, ie, ig, ih, en, ii, eo int32
	var ep, c2, bQ, ij, eq, er, c3, c4, c5, c6, bR, ik, es, et, bS, aH int32
	var a6, bT, il, c7, bU, c8, im, in, io, ip, eu, bV, c9, iq, ev, ew int32
	var ex, ey, da, a7, a8, ir, bW, bX, is, ez, it, iu, O, iv, iw, ix int32
	var iy, iz, bY, Z, iA, iB, iC, iD, iE, a9, bZ, ba, b0, iF, eA, iG int32
	var iH, iI, iJ, iK, eB, iL, iM, b1, b2, iN, iO, iP, iQ, iR, iS, iT int32
	var eC, iU, iV, eD, eE, iW, eF, iX, iY, iZ, eG, i0, eH, i1, i2, i3 int32
	var i4, i5, i6, eI, i7, i8, i9, ja, jb, b3, b4, b5, b6, jc, jd, je int32
	var eJ, jf, eK, eL, eM, bb, db, dc, dd, jg, jh, eN, eO, eP, eQ, aq int32
	var b7, aI, b8, bc, ji, aa, jj, ar, jk, eR, eS, jl, b9, ca, de, jm int32
	var jn, jo, jp, eT, aJ, aK, aL, jq, eU, df, dg, dh, aM, aN, jr, di int32
	var cb, dj, as, eV, js, eW, eX, eY, eZ, e0, e1, e2, bd, be, at, P int32
	var Q, jt, bf, ju, e3, jv, cc, jw, cd, bg, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, F, R, G, S, T, i, j, jx, jy, fc, jz, I, y, D int32
	var jA, jB, fd, ce, jC, jD, jE, cf, jF, jG, bh, fe, jH, jI, jJ, cg int32
	var jK, jL, jM, U, jN, jO, ff, fg, fh, fi, bi, jP, dk, jQ, jR, fj int32
	var jS, jT, jU, bj, bk, bl, bm, jV, jW, jX, dl, aO, aP, au, aQ, jY int32
	var fk, ch, jZ, j0, j1, ci, av, aR, aS, aT, ab, aw, aU, aV, j2, fl int32
	var dm, j3, j4, j5, dn, cj, bn, ck, cl, cm, cn, co, cp, j6, cq, j7 int32
	var j8, j9, fm, cr, bo, bp, bq, ax, br, bs, bt, bu, ka, fn, fo, fp int32
	var fq, do, dp, ac, dq, bv, bw, bx, kb, fr, kc, by, cs, kd, ke, kf int32
	var kg, bz, bA, bB, bC, kh, ki, kj, L, ct, aW, kk, kl, dr, fs, cu int32
	var km, ds, dt, kn, ko, du, dv, ft, fu, kp, fv, cv, fw, cw, bD, cx int32
	var cy, dw, dx, dy, dz, cz, kq, kr, cA, cB, cC, cD, cE, cF, cG, ks int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, kt, fH, ad, ae, af, ag int32
	var ah, V, ai, aj, ak, al, ku, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, kv, fS, kw, kx, ky, kz, kA, kB, kC, fT, kD, kE, kF, kG, kH int32
	var kI, kJ, fU, kK, kL, dA, kM, fV, fW, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, fX, kV, kW, kX, kY, kZ, k0, k1, l, n, o, p, q, r, s int32
	var t, u, v, w, k2, k3, k4, k5, k6, k7, J, k8, k9, la int32
	var lb, E, lc, cH, dB, fY, dC, ld, fZ, bE, f0, f1, bF, le, f2, cI int64
	var f3, cJ, lf, f4, f5, f6, aX, f7, dD, dE, lg, cK, dF, lh, f8, dG int64
	var f9, dH, li, ga, ay, cL, lj, cM, lk, gb, W, dI, k, aY, cN, bG int64
	var bH, gc, am, gd, x int64
	_ = kN
	X = 0
	ge = m.G1
	if ge == 2 {
		goto y
	}
	b = l0
	f = l1
	g = l2
	e = l3
	d = l4
	dJ = X
	dK = X
	cO = X
	B = X
	E = 0
	C = X
	dL = X
	z = X
z:
	gw = m.G1
	if gw == 2 {
		goto A
	}
	h = X
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bI = dJ
	az = dK
	an = dL
D:
	gG = m.G1
	dO = 0
	if base.B2i32(gG == dO)|base.B2i32(h == dO) != 0 {
		goto E
	}
	cT = bI
F:
	hf = m.G1
	if hf == 0 {
		goto G
	}
	A = cO
H:
	hh = m.G1
	if hh == 0 {
		goto I
	}
	cU = cT
	bK = az
J:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	hl = m.G1
	if hl != 0 {
		goto M
	}
	a0 = base.B2i32(g != 2)
N:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
P:
	ho = m.G1
	if ho == 0 {
		goto Q
	}
	a1 = a0
	a2 = bK
d:
	hp = m.G1
	if hp == 0 {
		goto R
	}
	cV = a1
	Y = a2
S:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	c0 = cV
U:
	hZ = m.G1
	if hZ == 0 {
		goto V
	}
	a4 = c0
	ao = A
W:
	h2 = m.G1
	if h2 == 0 {
		goto X
	}
	a5 = a4
	aE = Y
	N = ao
	cH = E
Y:
	h5 = m.G1
	if h5 == 0 {
		goto Z
	}
	bM = aE
	c1 = B
	dC = cH
	bN = C
aa:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	ia = m.G1
	if ia == 0 {
		goto ad
	}
	el = bM
	fZ = dC
ae:
	K = el
	aF = c1
	bE = fZ
	aG = bN
g:
	ic = m.G1
	if ic == 0 {
		goto af
	}
	bO = a5
	bF = bE
ag:
	id = m.G1
	if id == 0 {
		goto ah
	}
	bP = bO
ai:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	eo = bP
	ep = K
	f2 = bF
am:
	c2 = eo
	bQ = ep
	cI = f2
m:
	ij = m.G1
	if ij == 0 {
		goto an
	}
	c3 = c2
	c4 = bQ
	c5 = N
	c6 = aF
	cJ = cI
	bR = aG
n:
	ik = m.G1
	if ik == 0 {
		goto ao
	}
	bS = c3
	aH = c4
	a6 = c5
	bT = c6
ap:
	il = m.G1
	if il == 0 {
		goto aq
	}
	bU = a6
	c8 = bT
ar:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	eu = bU
av:
	bV = eu
	c9 = c8
o:
	iq = m.G1
	if iq == 0 {
		goto aw
	}
	ew = bV
	f6 = cJ
ax:
	ex = bS
	ey = aH
	da = ew
	a7 = c9
	aX = f6
	a8 = bR
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	bW = ex
	bX = ey
aA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	O = da
aC:
	iv = m.G1
	if iv == 0 {
		goto aD
	}
	bY = bW
	Z = bX
aE:
	iA = m.G1
	if iA == 0 {
		goto aF
	}
	a9 = bY
	bZ = a7
	ba = a8
	b0 = z
aG:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
aI:
	jb = m.G1
	if jb == 0 {
		goto aJ
	}
	b3 = a9
	b4 = Z
	b5 = bZ
	dD = aX
	b6 = b0
aK:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	je = m.G1
	if je == 0 {
		goto aN
	}
	eK = b3
	eL = b4
aO:
	eM = eK
	bb = eL
	db = b5
	dE = dD
	dc = ba
	dd = b6
aP:
	jg = m.G1
	if jg == 0 {
		goto aQ
	}
	aq = eM
	b7 = bb
	aI = db
	cK = dE
	b8 = dc
	bc = dd
aR:
	ji = m.G1
	if ji == 0 {
		goto aS
	}
	b9 = b7
	ca = aI
	dH = cK
	de = b8
aT:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 10) != 0 {
		goto aU
	}
aV:
	jo = m.G1
	if jo == 0 {
		goto aW
	}
	eT = b9
	ga = dH
aX:
	aJ = eT
	aK = ca
	ay = ga
	aL = de
e:
	jq = m.G1
	if jq == 0 {
		goto aY
	}
	df = aq
	dg = aJ
	dh = aK
	cL = ay
	aM = aL
	aN = bc
p:
	jr = m.G1
	if jr == 0 {
		goto aZ
	}
	e0 = df
	e1 = dg
	e2 = dh
	gb = cL
a0:
	bd = e0
	be = e1
	at = e2
	W = gb
	P = aM
	Q = aN
f:
	jt = m.G1
	if jt == 0 {
		goto a1
	}
	e7 = e
	e8 = bd
	e9 = be
	fa = O
	fb = at
a2:
	F = e7
	R = e8
	G = e9
	S = fa
	T = fb
	k = W
	i = P
	j = Q
b:
	jx = m.G1
	if jx == 0 {
		goto a3
	}
	I = R
	y = S
	D = T
a4:
	jA = m.G1
	if jA == 0 {
		goto a5
	}
	ce = g
a6:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(h == 11) != 0 {
		goto a7
	}
a8:
	jE = m.G1
	if jE == 0 {
		goto a9
	}
	cf = ce
h:
	jF = m.G1
	jG = m.G1
	if jG != 0 {
		goto ba
	}
	bh = base.B2i32(y != 30)
bb:
	if bh != 0 {
		goto bc
	}
	fe = 1
bd:
	if fe != 0 {
		goto be
	}
	dl = bh
	aO = F
	aP = d
	au = I
	aQ = G
bf:
	jY = m.G1
	if jY == 0 {
		goto bg
	}
	ch = dl
bh:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(h == 15) != 0 {
		goto bi
	}
bj:
	j1 = m.G1
	if j1 == 0 {
		dn = ch
		cj = aO
		bn = aP
		ck = au
		cl = aQ
		cm = y
		cn = D
		cN = k
		co = i
		cp = j
		goto q
	}
	ci = ch
	av = aO
	aR = aP
	aS = au
	aT = aQ
	ab = y
	aw = D
	aY = k
	aU = i
	aV = j
r:
	j2 = m.G1
	if j2 == 0 {
		goto bk
	}
	dm = ci
bl:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 16) != 0 {
		goto bm
	}
bn:
	j5 = m.G1
	if j5 == 0 {
		goto bo
	}
bp:
	dn = dm
	cj = av
	bn = aR
	ck = aS
	cl = aT
	cm = ab
	cn = aw
	cN = aY
	co = aU
	cp = aV
q:
	j6 = m.G1
	if j6 != 0 {
		goto bq
	}
	cq = (bn + 1) & 65535
br:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 17) != 0 {
		goto bs
	}
	fm = cl
bt:
	cr = cq
	bo = cj
	bp = bn
	bq = ck
	ax = fm
	br = cm
	bs = cn
	bG = cN
	bt = co
	bu = cp
i:
	ka = m.G1
	if ka == 0 {
		goto bu
	}
	fo = cr
bv:
	fp = fo
	fq = bo
	do = bp
	dp = bq
	ac = ax
	dq = br
	bv = bs
	bH = bG
	bw = bt
	bx = bu
bw:
	kb = m.G1
	if kb == 0 {
		goto bx
	}
	by = fp
	cs = fq
by:
	kd = m.G1
	if kd == 0 {
		goto bz
	}
	bz = cs
	bA = do
	bB = dp
	bC = dq
bA:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(h == 18) != 0 {
		goto bB
	}
bC:
	kj = m.G1
	if kj == 0 {
		goto bD
	}
	cx = b
	cy = by
	dw = bz
	dx = bA
	dy = bB
	dz = bC
	cz = bv
bE:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 19) != 0 {
		goto bF
	}
bG:
	cA = cx
	cB = cy
	cC = dw
	cD = dx
	cE = dy
	cF = dz
	cG = cz
j:
	ks = m.G1
	if ks == 0 {
		goto bH
	}
bI:
	fx = cA
	fy = cB
	fz = cC
	fA = cD
	fB = cE
	fC = ac
	fD = cF
	fE = cG
	gc = bH
	fF = bw
	fG = bx
bJ:
	kt = m.G1
	if kt != 0 {
		goto bK
	}
	fH = 1
bL:
	ad = fx
	ae = fy
	af = fz
	ag = fA
	ah = fB
	V = fH
	ai = fD
	aj = fE
	am = gc
	ak = fF
	al = fG
c:
	ku = m.G1
	if ku == 0 {
		goto bM
	}
	fI = ad
	fJ = ae
	fK = af
	fL = ag
	fM = ah
	fN = V
	fO = ai
	fP = aj
	gd = am
	fQ = ak
	fR = al
bN:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(h == 20) != 0 {
		goto bO
	}
bP:
	k1 = m.G1
	if k1 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 56
	gi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+32))
	lb = *(*int64)(unsafe.Add(a, uint32(H)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(H)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(H)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = gj
	f = gv
	g = gk
	e = gl
	d = gm
	dJ = gn
	dK = gp
	cO = gq
	B = gr
	E = lb
	C = gs
	dL = gt
	z = gu
	goto z
a:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = w
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = v
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 56
	m.StepsLeft = c
	return 0
A:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	h = gC
	goto B
C:
	gE = m.G0
	dM = gE - 16
	m.G0 = dM
	dN = b + 196
	gF = *(*int32)(unsafe.Add(a, uint32(dN)))
	bI = gF
	az = dN
	an = dM
	goto D
E:
	cP = 0
	gH = m.G1
	if gH == 2 {
		goto bR
	}
	aA = bI
	dQ = cP
bS:
	gO = m.G1
	if gO == 2 {
		goto bT
	}
	dR = cP
bU:
	gV = m.G1
	if gV == 0 {
		goto bV
	}
	aZ = dQ
	dS = cP
bW:
	gW = m.G1
	if gW == 0 {
		goto bX
	}
	cQ = aA
bY:
	gY = m.G1
	dU = 0
	if base.B2i32(gY == dU)|base.B2i32(dR == dU) != 0 {
		goto bZ
	}
b0:
	g0 = m.G1
	if g0 == 0 {
		goto b1
	}
	dV = cQ
b2:
	g1 = m.G1
	if g1 == 0 {
		goto b3
	}
	dW = dV
b4:
	g2 = m.G1
	if g2 == 0 {
		goto b5
	}
	dX = aZ
b6:
	cR = dX
s:
	g4 = m.G1
	if g4 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	he = m.G1
	if he == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bI
		r = az
		s = cO
		t = B
		x = E
		u = C
		v = z
		w = 0
		goto a
	}
	cT = cS
	goto F
bR:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dP)))
	gN = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	aA = gM
	dQ = gN
	goto bS
b8:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = cQ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aZ
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	cS = 0
	goto k
bT:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dR = gU
	goto bU
bV:
	aZ = 0
	dS = aA - 1
	goto bW
bX:
	switch dS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cR = aZ
		goto s
	default:
		dW = aA
		goto b4
	case 26, 156, 158, 159, 160, 161, 162, 163:
		dV = aA
		goto b2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aA*12)+uint32(_consts[62])))
	gX = base.B2i32(dT == 0)
	if dT == 0 {
		cR = aZ
		goto s
	}
	cQ = gX
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn12479(m, 16918427, 16909898, 13365, 16834826)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto b8
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cS = 1
	goto k
b5:
	g3 = *(*int32)(unsafe.Add(a, uint32(dW*12)+uint32(_consts[62])))
	dX = base.B2i32(g3 == 0)
	goto b6
b7:
	cS = cR
	goto k
G:
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	A = hg
	goto H
I:
	if cT == 0 {
		goto b9
	}
	d0 = base.B2i32(A != 129)
	if A != 129 {
		a1 = d0
		a2 = az
		goto d
	}
	d1 = d0
	d2 = az
ca:
	cU = d1
	bK = d2
	goto J
b9:
	aB = 0
	bJ = A - 129
	switch bJ {
	case 0:
		d1 = bJ
		d2 = aB
		goto ca
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35:
		ad = b
		ae = g
		af = e
		ag = d
		ah = bJ
		V = aB
		ai = A
		aj = B
		am = E
		ak = C
		al = z
		goto c
	case 29, 36, 37:
		a1 = bJ
		a2 = aB
		goto d
	default:
	}
	hi = base.B2i32(A == 6)
	if A == 6 {
		a1 = hi
		a2 = aB
		goto d
	}
	dZ = base.B2i32(A != 85)
	if A != 85 {
		ad = b
		ae = g
		af = e
		ag = d
		ah = dZ
		V = aB
		ai = A
		aj = B
		am = E
		ak = C
		al = z
		goto c
	}
	a1 = dZ
	a2 = aB
	goto d
K:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	d3 = 1
	hk = m.G1
	if hk == d3 {
		l = b
		n = g
		o = e
		p = d
		q = cU
		r = bK
		s = A
		t = B
		x = E
		u = C
		v = z
		w = d3
		goto a
	}
	goto L
M:
	a0 = cU
	goto N
O:
	m.StepsLeft = c - 1
	Fn12083(m, b, f, a0, e, d)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a0
		r = bK
		s = A
		t = B
		x = E
		u = C
		v = z
		w = 2
		goto a
	}
	goto P
Q:
	F = e
	R = a0
	G = 1
	S = A
	T = B
	k = E
	i = C
	j = z
	goto b
R:
	bL = 0
	d4 = base.B2i32(e&1 == bL)
	if e&1 == bL {
		F = e
		R = d4
		G = bL
		S = A
		T = B
		k = E
		i = C
		j = z
		goto b
	}
	cV = d4
	Y = bL
	goto S
T:
	cW = 0
	hr = m.G1
	if hr == 2 {
		goto cb
	}
	aC = A
	d6 = cW
cc:
	hy = m.G1
	if hy == 2 {
		goto cd
	}
	d7 = cW
ce:
	hF = m.G1
	if hF == 0 {
		goto cf
	}
	a3 = d6
	d8 = cW
cg:
	hG = m.G1
	if hG == 0 {
		goto ch
	}
	cX = aC
ci:
	hI = m.G1
	ea = 0
	if base.B2i32(hI == ea)|base.B2i32(d7 == ea) != 0 {
		goto cj
	}
ck:
	hK = m.G1
	if hK == 0 {
		goto cl
	}
	eb = cX
cm:
	hL = m.G1
	if hL == 0 {
		goto cn
	}
	ec = eb
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	ed = a3
cq:
	cY = ed
t:
	hO = m.G1
	if hO == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hY = m.G1
	if hY == 1 {
		l = b
		n = g
		o = e
		p = d
		q = cV
		r = Y
		s = A
		t = B
		x = E
		u = C
		v = z
		w = 3
		goto a
	}
	c0 = cZ
	goto U
cb:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 8
	hv = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(d5)))
	hx = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	aC = hw
	d6 = hx
	goto cc
cs:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cX
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = a3
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	cZ = 0
	goto l
cd:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	d7 = hE
	goto ce
cf:
	a3 = 0
	d8 = aC - 1
	goto cg
ch:
	switch d8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cY = a3
		goto t
	default:
		ec = aC
		goto co
	case 26, 156, 158, 159, 160, 161, 162, 163:
		eb = aC
		goto cm
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[62])))
	hH = base.B2i32(d9 == 0)
	if d9 == 0 {
		cY = a3
		goto t
	}
	cX = hH
	goto ci
cj:
	m.StepsLeft = c - 1
	Fn12479(m, 16918427, 16909898, 13365, 16834826)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cs
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	cZ = 1
	goto l
cp:
	hN = *(*int32)(unsafe.Add(a, uint32(ec*12)+uint32(_consts[62])))
	ed = base.B2i32(hN == 0)
	goto cq
cr:
	cZ = cY
	goto l
V:
	if c0 == 0 {
		goto ct
	}
cu:
	ef = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a4 = ef - 30
	ao = ef
	goto W
ct:
	aD = A - 158
	h0 = base.B2i32(8 < uint32(aD))
	if 8 < uint32(aD) {
		F = e
		R = h0
		G = Y
		S = aD
		T = B
		k = E
		i = C
		j = z
		goto b
	}
	h1 = base.B2i32(int32(1)<<(uint(aD)%32)&385 == 0)
	if int32(1)<<(uint(aD)%32)&385 == 0 {
		F = e
		R = h1
		G = Y
		S = aD
		T = B
		k = E
		i = C
		j = z
		goto b
	}
	goto cu
X:
	switch a4 {
	case 0:
		F = e
		R = a4
		G = Y
		S = ao
		T = B
		k = E
		i = C
		j = z
		goto b
	case 1, 2:
		c3 = a4
		c4 = Y
		c5 = ao
		c6 = B
		cJ = E
		bR = C
		goto n
	case 3, 4:
		goto cv
	default:
	}
	h3 = base.B2i32(3 <= uint32(ao-129))
	if 3 <= uint32(ao-129) {
		c3 = h3
		c4 = Y
		c5 = ao
		c6 = B
		cJ = E
		bR = C
		goto n
	}
cv:
	eg = b + 88
	lc = *(*int64)(unsafe.Add(a, uint32(eg)))
	eh = b + 96
	h4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	a5 = eh
	aE = h4
	N = eg
	cH = lc
	goto Y
Z:
	if aE == 0 {
		goto cw
	}
	ap = aE - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	dB = int64(uint64(cH) >> 1)
	*(*int64)(unsafe.Add(a, uint32(N))) = dB
	h6 = base.B2i32(ap == 0)
	if ap == 0 {
		K = aE
		aF = ap
		bE = dB
		aG = h6
		goto g
	}
	ei = ap & 63
	if ei != 0 {
		K = aE
		aF = ap
		bE = dB
		aG = ei
		goto g
	}
	ej = b + 88
	ek = int32(uint32(ap) >> 3)
	h7 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fY = *(*int64)(unsafe.Add(a, uint32(ek+h7-8)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = fY
	bM = b + 16
	c1 = ek
	dC = fY
	bN = ej
	goto aa
cw:
	K = 1
	aF = B
	bE = cH
	aG = C
	goto g
ab:
	m.StepsLeft = c - 1
	Fn11867(m, bM, N)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a5
		r = bM
		s = N
		t = c1
		x = dC
		u = bN
		v = z
		w = 4
		goto a
	}
	goto ac
ad:
	ld = *(*int64)(unsafe.Add(a, uint32(bN)))
	ib = *(*int32)(unsafe.Add(a, uint32(b+96)))
	el = ib + 1
	fZ = ld
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(a5))) = K
	f0 = 1
	f1 = bE<<(uint(f0)%64) | f0
	*(*int64)(unsafe.Add(a, uint32(N))) = f1
	bO = base.B2i32(K == 0)
	bF = f1
	goto ag
ah:
	if bO != 0 {
		c2 = bO
		bQ = K
		cI = bF
		goto m
	}
	em = K & 63
	if em != 0 {
		c2 = em
		bQ = K
		cI = bF
		goto m
	}
	bP = b + 16
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn11867(m, bP, N)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bP
		r = K
		s = N
		t = aF
		x = bF
		u = aG
		v = z
		w = 5
		goto a
	}
	goto ak
al:
	le = *(*int64)(unsafe.Add(a, uint32(b+88)))
	en = b + 96
	ii = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = ii
	f2 = le
	goto am
an:
	eq = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eq
	er = b + 88
	f3 = cI << 1
	*(*int64)(unsafe.Add(a, uint32(er))) = f3
	ex = er
	ey = eq
	da = N
	a7 = aF
	aX = f3
	a8 = aG
	goto ay
ao:
	es = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bS = es
	aH = b + 88
	a6 = et
	bT = base.B2i32(et == 0)
	goto ap
aq:
	if bT != 0 {
		bV = a6
		c9 = bT
		goto o
	}
	c7 = a6 & 63
	if c7 != 0 {
		bV = a6
		c9 = c7
		goto o
	}
	bU = b + 16
	c8 = c7
	goto ar
as:
	m.StepsLeft = c - 1
	Fn11867(m, bU, aH)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bS
		r = aH
		s = bU
		t = c8
		x = cJ
		u = bR
		v = z
		w = 6
		goto a
	}
	goto at
au:
	ip = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eu = ip
	goto av
aw:
	ev = bV + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ev
	lf = *(*int64)(unsafe.Add(a, uint32(aH)))
	f4 = 1
	f5 = lf<<(uint(f4)%64) | f4
	*(*int64)(unsafe.Add(a, uint32(aH))) = f5
	ew = ev
	f6 = f5
	goto ax
az:
	bW = base.B2i32(g != 2)
	bX = (d + 1) & 65535
	goto aA
aB:
	ez = 1
	m.StepsLeft = c - 1
	it = Fn11964(m, b, f, bW, ez, 0, bX)
	a = m.M
	c = m.StepsLeft
	iu = m.G1
	if iu == ez {
		l = b
		n = g
		o = e
		p = d
		q = bW
		r = bX
		s = da
		t = a7
		x = aX
		u = a8
		v = z
		w = 7
		goto a
	}
	O = it
	goto aC
aD:
	iw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if iw == 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 2
u:
	iy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	iz = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bY = base.B2i32(iz != 3)
	Z = iy
	goto aE
cx:
	if g == 2 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if ix == 0 {
		goto u
	}
	goto cy
aF:
	if bY != 0 {
		eM = bY
		bb = Z
		db = a7
		dE = aX
		dc = a8
		dd = z
		goto aP
	}
	iB = base.B2i32(Z == 19)
	if Z == 19 {
		df = iB
		dg = Z
		dh = a7
		cL = aX
		aM = a8
		aN = z
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iD = *(*int32)(unsafe.Add(a, uint32(b+192)))
	iE = *(*int32)(unsafe.Add(a, uint32(b+188)))
	a9 = iE
	bZ = iC
	ba = iD
	b0 = an + 8
	goto aG
aH:
	eA = 0
	iG = m.G1
	if iG == 2 {
		goto cz
	}
	b1 = b0
	b2 = Z
cA:
	iN = m.G1
	if iN == 2 {
		goto cB
	}
	eC = eA
cC:
	iU = m.G1
	iV = m.G1
	if iV != 0 {
		goto cD
	}
	eD = base.B2i32(4294967125 < uint32(b2-171))
cE:
	if eD != 0 {
		goto cF
	}
	eE = 1
cG:
	if eE != 0 {
		goto cH
	}
cI:
	iZ = m.G1
	if iZ == 0 {
		goto cJ
	}
v:
	ja = m.G1
	if ja == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a9
		r = Z
		s = O
		t = bZ
		x = aX
		u = ba
		v = b0
		w = 8
		goto a
	}
	goto aI
cz:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(eB)))
	iM = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	b1 = iL
	b2 = iM
	goto cA
cK:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = b1
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = b2
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	goto v
cB:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	eC = iT
	goto cC
cD:
	eD = eA
	goto cE
cF:
	eE = iU
	goto cG
cH:
	iW = m.G1
	eF = 0
	if base.B2i32(iW == eF)|base.B2i32(eC == eF) != 0 {
		goto cL
	}
cM:
	iY = m.G1
	if iY == 0 {
		goto cN
	}
	goto cI
cL:
	m.StepsLeft = c - 1
	Fn12479(m, 16984142, 16909682, 723, 16860412)
	a = m.M
	c = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cK
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	eG = b2 << 1
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[63]))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[64]))))
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = i0 - eH
	*(*int32)(unsafe.Add(a, uint32(b1))) = eH + 19499184
	goto v
aJ:
	f7 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = f7
	b3 = ba - a9
	b4 = b + 4
	b5 = a9 - bZ
	dD = f7
	b6 = b + 276
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn11575(m, b4, b6, b5, b3, 90, an)
	a = m.M
	c = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		l = b
		n = g
		o = e
		p = d
		q = b3
		r = b4
		s = O
		t = b5
		x = dD
		u = ba
		v = b6
		w = 9
		goto a
	}
	goto aM
aN:
	eJ = b + 196
	jf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = jf
	goto aO
aQ:
	jh = base.B2i32(bb&-2 != 30)
	if bb&-2 != 30 {
		df = jh
		dg = bb
		dh = db
		cL = dE
		aM = dc
		aN = dd
		goto p
	}
	eN = b + 88
	lg = *(*int64)(unsafe.Add(a, uint32(eN)))
	eO = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = 0
	aq = eN
	b7 = eQ
	aI = eP
	cK = lg
	b8 = base.B2i32(eP == eQ)
	bc = eO
	goto aR
aS:
	if b8 != 0 {
		aJ = b7
		aK = aI
		ay = cK
		aL = b8
		goto e
	}
	dF = int64(uint64(cK) >> 1)
	*(*int64)(unsafe.Add(a, uint32(aq))) = dF
	aa = aI - 1
	if aa == 0 {
		goto w
	}
	if aa&63 != 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b+104)))
	lh = *(*int64)(unsafe.Add(a, uint32(jj+int32(uint32(aa)>>3)-8)))
	f8 = lh
cO:
	ar = aI - 2
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	dG = int64(uint64(f8) >> 1)
	*(*int64)(unsafe.Add(a, uint32(b+88))) = dG
	jk = base.B2i32(ar == 0)
	if ar == 0 {
		aJ = ar
		aK = jk
		ay = dG
		aL = aa
		goto e
	}
	eR = ar & 63
	if eR != 0 {
		aJ = ar
		aK = eR
		ay = dG
		aL = aa
		goto e
	}
	eS = b + 88
	jl = *(*int32)(unsafe.Add(a, uint32(b+104)))
	f9 = *(*int64)(unsafe.Add(a, uint32(jl+int32(uint32(ar)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = f9
	b9 = b + 16
	ca = eS
	dH = f9
	de = aa
	goto aT
w:
	if aa == 0 {
		aJ = b7
		aK = aI
		ay = dF
		aL = aa
		goto e
	}
	f8 = dF
	goto cO
aU:
	m.StepsLeft = c - 1
	Fn11867(m, b9, aq)
	a = m.M
	c = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = aq
		r = b9
		s = O
		t = ca
		x = dH
		u = de
		v = bc
		w = 10
		goto a
	}
	goto aV
aW:
	li = *(*int64)(unsafe.Add(a, uint32(ca)))
	jp = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eT = jp
	ga = li
	goto aX
aY:
	eU = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	*(*int64)(unsafe.Add(a, uint32(aq))) = ay << 1
	bd = aq
	be = eU
	at = aK
	W = ay
	P = aL
	Q = bc
	goto f
aZ:
	di = b + 96
	cb = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = base.B2i32(cb == 0)
	if cb == 0 {
		bd = di
		be = cb
		at = dj
		W = cL
		P = aM
		Q = aN
		goto f
	}
	as = cb - 1
	*(*int32)(unsafe.Add(a, uint32(di))) = as
	eV = b + 88
	lj = *(*int64)(unsafe.Add(a, uint32(eV)))
	cM = int64(uint64(lj) >> 1)
	*(*int64)(unsafe.Add(a, uint32(eV))) = cM
	js = base.B2i32(as == 0)
	if as == 0 {
		bd = js
		be = as
		at = dj
		W = cM
		P = aM
		Q = aN
		goto f
	}
	eW = as & 63
	if eW != 0 {
		bd = eW
		be = as
		at = dj
		W = cM
		P = aM
		Q = aN
		goto f
	}
	eX = b + 88
	eY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eZ = eY + int32(uint32(as)>>3) - 8
	lk = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(eX))) = lk
	e0 = eX
	e1 = eZ
	e2 = eY
	gb = cM
	goto a0
a1:
	bf = 1
	ju = base.B2i32(O != 3)
	if O != 3 {
		F = e
		R = ju
		G = bf
		S = O
		T = at
		k = W
		i = P
		j = Q
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	jv = base.B2i32(e3 != 85)
	if e3 != 85 {
		F = e
		R = jv
		G = bf
		S = O
		T = at
		k = W
		i = P
		j = Q
		goto b
	}
	cc = b + 88
	dI = *(*int64)(unsafe.Add(a, uint32(cc)))
	jw = base.B2i32(dI&1 == 0)
	if dI&1 == 0 {
		goto cP
	}
	cd = e
cQ:
	bg = f + 44
	if g != 0 {
		goto x
	}
	if dI&1 == 0 {
		goto x
	}
	e4 = 85
	e5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	e6 = base.B2i32(e5 == 0)
	if e5 == 0 {
		ad = b
		ae = e6
		af = cd
		ag = d
		ah = cc
		V = bf
		ai = e4
		aj = bg
		am = W
		ak = P
		al = Q
		goto c
	}
	ci = e6
	av = cd
	aR = d
	aS = cc
	aT = bf
	ab = e4
	aw = bg
	aY = W
	aU = P
	aV = Q
	goto r
cP:
	cd = 0
	goto cQ
x:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 3
	e7 = cd
	e8 = cc
	e9 = bf
	fa = jw
	fb = bg
	goto a2
a3:
	if g == 2 {
		ad = b
		ae = g
		af = F
		ag = d
		ah = R
		V = G
		ai = S
		aj = T
		am = k
		ak = i
		al = j
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	fc = f + 44
	jz = *(*int32)(unsafe.Add(a, uint32(fc)))
	I = jz
	y = jy
	D = fc
	goto a4
a5:
	if g != 0 {
		cf = g
		goto h
	}
	jB = base.B2i32(I == 0)
	if I == 0 {
		cf = jB
		goto h
	}
	fd = base.B2i32(y != 31)
	if y != 31 {
		cf = fd
		goto h
	}
	ce = fd
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		l = b
		n = ce
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		x = k
		u = i
		v = j
		w = 11
		goto a
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(D))) = 3
	dn = ce
	cj = F
	bn = d
	ck = I
	cl = G
	cm = y
	cn = D
	cN = k
	co = i
	cp = j
	goto q
ba:
	bh = cf
	goto bb
bc:
	fe = jF
	goto bd
be:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 12) != 0 {
		goto cR
	}
cS:
	jJ = m.G1
	if jJ != 0 {
		goto cT
	}
	cg = (d + 1) & 65535
cU:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 13) != 0 {
		goto cV
	}
	U = G
cW:
	jN = m.G1
	if jN == 0 {
		goto cX
	}
	bj = cg
	bk = F
	bl = d
	bm = I
cY:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 14) != 0 {
		goto cZ
	}
c0:
	jX = m.G1
	if jX == 0 {
		fp = bj
		fq = bk
		do = bl
		dp = bm
		ac = U
		dq = y
		bv = D
		bH = k
		bw = i
		bx = j
		goto bw
	}
	dl = bj
	aO = bk
	aP = bl
	au = bm
	aQ = U
	goto bf
cR:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		l = b
		n = bh
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		x = k
		u = i
		v = j
		w = 12
		goto a
	}
	goto cS
cT:
	cg = bh
	goto cU
cV:
	m.StepsLeft = c - 1
	jL = Fn11965(m, b, cg)
	a = m.M
	c = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = b
		n = cg
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		x = k
		u = i
		v = j
		w = 13
		goto a
	}
	U = jL
	goto cW
cX:
	if I != 0 {
		goto c1
	}
	fi = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = fi
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	jP = base.B2i32(bi == 0)
	if bi == 0 {
		cr = bi
		bo = jP
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bG = k
		bt = i
		bu = j
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if dk != 0 {
		cr = bi
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bG = k
		bt = i
		bu = j
		goto i
	}
	if bi == 1 {
		goto c3
	}
c4:
	jT = *(*int32)(unsafe.Add(a, uint32(U+8)))
	jU = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bj = b + 4
	bk = b + 276
	bl = jT
	bm = jU
	goto cY
c1:
	jO = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ff = *(*int32)(unsafe.Add(a, uint32(jO*12)+uint32(_consts[62])))
	if 8 < uint32(ff) {
		goto c5
	}
	fg = 0
c6:
	if ff == 50 {
		goto c7
	}
	fh = fg
c8:
	fi = fh
	goto c2
c5:
	fg = 2
	goto c6
c7:
	fh = 5
	goto c8
c3:
	jQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ-4)))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(jR))))
	jS = base.B2i32(fj == 117)
	if fj == 117 {
		cr = jS
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bG = k
		bt = i
		bu = j
		goto i
	}
	goto c4
cZ:
	m.StepsLeft = c - 1
	Fn11569(m, bj, bk, bl, bm, 24)
	a = m.M
	c = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		l = b
		n = bj
		o = bk
		p = bl
		q = bm
		r = U
		s = y
		t = D
		x = k
		u = i
		v = j
		w = 14
		goto a
	}
	goto c0
bg:
	if au != 0 {
		ci = dl
		av = aO
		aR = aP
		aS = au
		aT = aQ
		ab = y
		aw = D
		aY = k
		aU = i
		aV = j
		goto r
	}
	fk = base.B2i32(y != 6)
	if y != 6 {
		ad = b
		ae = fk
		af = aO
		ag = aP
		ah = au
		V = aQ
		ai = y
		aj = D
		am = k
		ak = i
		al = j
		goto c
	}
	ch = fk
	goto bh
bi:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		l = b
		n = ch
		o = aO
		p = aP
		q = au
		r = aQ
		s = y
		t = D
		x = k
		u = i
		v = j
		w = 15
		goto a
	}
	goto bj
bk:
	if av&4 == 0 {
		ad = b
		ae = ci
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		am = aY
		ak = aU
		al = aV
		goto c
	}
	fl = base.B2i32(ab != 85)
	if ab != 85 {
		ad = b
		ae = fl
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		am = aY
		ak = aU
		al = aV
		goto c
	}
	dm = fl
	goto bl
bm:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		l = b
		n = dm
		o = av
		p = aR
		q = aS
		r = aT
		s = ab
		t = aw
		x = aY
		u = aU
		v = aV
		w = 16
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 4
	goto bp
bq:
	cq = dn
	goto br
bs:
	m.StepsLeft = c - 1
	j8 = Fn11965(m, b, cq)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		l = b
		n = cq
		o = cj
		p = bn
		q = ck
		r = cl
		s = cm
		t = cn
		x = cN
		u = co
		v = cp
		w = 17
		goto a
	}
	fm = j8
	goto bt
bu:
	fn = base.B2i32(ax == 0)
	if ax == 0 {
		fx = b
		fy = fn
		fz = bo
		fA = bp
		fB = bq
		fC = ax
		fD = br
		fE = bs
		gc = bG
		fF = bt
		fG = bu
		goto bJ
	}
	fo = fn
	goto bv
bx:
	fr = f + 36
	kc = *(*int32)(unsafe.Add(a, uint32(fr)))
	by = fr
	cs = kc
	goto by
bz:
	if cs == 0 {
		goto c9
	}
da:
	kf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	kg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bz = b + 4
	bA = b + 276
	bB = kf
	bC = kg
	goto bA
c9:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if ke != 1 {
		cA = b
		cB = by
		cC = cs
		cD = do
		cE = dp
		cF = dq
		cG = bv
		goto j
	}
	goto da
bB:
	m.StepsLeft = c - 1
	Fn11569(m, bz, bA, bB, bC, 6)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		l = b
		n = by
		o = bz
		p = bA
		q = bB
		r = ac
		s = bC
		t = bv
		x = bH
		u = bw
		v = bx
		w = 18
		goto a
	}
	goto bC
bD:
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	if L == 0 {
		cA = b
		cB = L
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = bv
		goto j
	}
	ct = f + 8
	aW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aW != 0 {
		goto db
	}
	dr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dr
	fs = dr
	cu = dr
dc:
	km = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ds = km + fs
	dt = f + 20
	kn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(kn+cu) < uint32(ds) {
		goto dd
	}
de:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ko == 140 {
		goto df
	}
	fv = cu
	cv = dt
	fw = ds
dg:
	if aW == -1 {
		fI = b
		fJ = L
		fK = fv
		fL = cv
		fM = fw
		fN = ac
		fO = aW
		fP = ct
		gd = bH
		fQ = bw
		fR = bx
		goto bN
	}
	cw = f + 12
	bD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if bD&31 != 0 {
		goto dh
	}
	cx = b + 156
	cy = L
	dw = bD
	dx = cv
	dy = cw
	dz = aW
	cz = ct
	goto bE
db:
	kk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	kl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	fs = kk
	cu = kl
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds - cu
	goto de
df:
	du = f + 24
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	ft = 32
	fu = dv&ft + ft
	kp = dv | fu
	*(*uint16)(unsafe.Add(a, uint32(du))) = uint16(kp)
	fv = dv
	cv = du
	fw = fu
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	*(*int32)(unsafe.Add(a, uint32(cw))) = bD + 4
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aW + 1
	cA = b
	cB = L
	cC = bD
	cD = cv
	cE = cw
	cF = aW
	cG = ct
	goto j
bF:
	m.StepsLeft = c - 1
	Fn11611(m, cx, cz, cy)
	a = m.M
	c = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		l = cx
		n = cy
		o = dw
		p = dx
		q = dy
		r = ac
		s = dz
		t = cz
		x = bH
		u = bw
		v = bx
		w = 19
		goto a
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = ac
	goto bI
bK:
	fH = fC
	goto bL
bM:
	m.G0 = an + 16
	m.StepsLeft = c
	return V
bO:
	fS = 0
	kw = m.G1
	if kw == 2 {
		goto di
	}
	fT = fS
dj:
	kD = m.G1
	if kD == 2 {
		goto dk
	}
	fU = fS
dl:
	kK = m.G1
	if kK == 0 {
		goto dm
	}
	dA = fT
dn:
	kM = m.G1
	fV = 0
	if base.B2i32(kM == fV)|base.B2i32(fU == fV) != 0 {
		goto do
	}
dp:
	kP = m.G1
	if kP == 0 {
		goto dq
	}
dr:
	k0 = m.G1
	if k0 == 1 {
		l = fI
		n = fJ
		o = fK
		p = fL
		q = fM
		r = fN
		s = fO
		t = fP
		x = gd
		u = fQ
		v = fR
		w = 20
		goto a
	}
	goto bP
di:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fT = kC
	goto dj
ds:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	fX = 4
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + fX
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = dA
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + fX
	goto dr
dk:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fU = kJ
	goto dl
dm:
	kL = *(*int32)(unsafe.Add(a, _consts[54]))
	dA = kL
	goto dn
do:
	fW = 1
	m.StepsLeft = c - 1
	kN = Fn12575(m, 17004160, 33, fW, dA)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == fW {
		goto ds
	}
	goto dp
dq:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11995(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, gO, gP, gQ, gR, gS, A, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, e, ay, eF, eG, eH, ab, eI, ac, ad, ae, af, v int32
	var w, g6, g7, g8, g9, ha, hb, hc, f, hd, he, eJ, eK, eL, ag, b int32
	var V, Q, hf, hg, eM, hh, eN, eO, hi, eP, eQ, hj, eR, eS, hk, eT int32
	var eU, eV, aS, bp, bq, az, br, aT, aU, aV, aW, hl, eW, da, hm, hn int32
	var ho, hp, hq, R, hr, hs, ht, hu, hv, hw, hx, hy, hz, bs, db, dc int32
	var dd, de, df, dg, dh, eX, hA, hB, hC, hD, hE, hF, hG, eY, hH, eZ int32
	var ah, e0, hI, hJ, di, e1, e2, bt, hK, e3, hL, hM, e4, L, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, S, hV, hW, hX, e5, hY, aX, hZ, e6, e7 int32
	var dj, h0, bu, bv, dk, e8, e9, dl, dm, dn, do, h1, fa, h2, h3, aY int32
	var bw, fb, fc, fd, fe, dp, dq, ai, h4, dr, ff, h5, ds, h6, dt, aj int32
	var aZ, ak, h7, h8, h9, ia, fg, ib, a0, W, bx, al, ic, du, fh, by int32
	var dv, id, ie, ig, fi, ih, fj, ii, fk, fl, fm, a1, N, bz, ij, a2 int32
	var ik, fn, il, im, in, io, fo, ip, bA, bB, bC, bD, iq, ir, is, fp int32
	var fq, fr, fs, ft, fu, it, iu, fv, iv, iw, fw, fx, ix, iy, K, iz int32
	var iA, fy, am, dw, iB, iC, iD, bE, iE, iF, iG, fz, iH, B, fA, iI int32
	var fB, fC, fD, dx, fE, iJ, bF, bG, bH, bI, bJ, bK, dy, iK, dz, iL int32
	var iM, iN, iO, iP, X, iQ, iR, iS, iT, iU, iV, iW, iX, bL, dA, dB int32
	var dC, dD, dE, dF, fF, iY, iZ, i0, i1, i2, i3, i4, fG, i5, fH, an int32
	var fI, i6, i7, dG, fJ, fK, bM, i8, fL, i9, ja, fM, T, jb, jc, jd int32
	var je, jf, jg, jh, ji, Y, jj, jk, jl, fN, jm, dH, jn, d, fO, bN int32
	var dI, dJ, dK, dL, dM, E, F, jo, fP, dN, jp, jq, jr, fQ, js, fR int32
	var fS, jt, y, O, G, H, x, I, J, ju, jv, jw, jx, jy, jz, dO int32
	var jA, dP, jB, jC, jD, fT, jE, fU, fV, bO, fW, jF, fX, jG, jH, a3 int32
	var ao, aA, bP, aB, aC, bQ, jI, jJ, fY, jK, bR, bS, bT, jL, jM, jN int32
	var jO, jP, jQ, bU, jR, jS, jT, jU, bV, dQ, dR, dS, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, fZ, f0, j3, j4, f1, j5, j6, j7, j8, j9, ka, kb int32
	var bW, kc, kd, ke, f2, kf, dT, kg, f3, a4, bX, bY, bZ, kh, b0, ki int32
	var b1, kj, kk, kl, km, kn, aD, ko, kp, kq, kr, ks, kt, b2, dU, dV int32
	var dW, dX, f4, ku, kv, kw, kx, ky, kz, kA, f5, kB, f6, ap, f7, kC int32
	var kD, dY, f8, f9, b3, kE, ga, kF, kG, gb, aq, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, aE, kP, kQ, kR, gc, kS, dZ, kT, b4, aF, a5, a6, a7 int32
	var a8, a9, ba, bb, kU, kV, kW, kX, kY, d0, kZ, b5, aG, bc, bd, be int32
	var bf, bg, bh, bi, k0, k1, k2, k3, k4, d1, k5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, k6, k7, k8, cf, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var k9, gd, ge, gf, cg, ch, gg, gh, ea, eb, ec, ed, la, lb, ci, cj int32
	var ck, lc, ld, le, gi, gj, gk, cl, cm, cn, co, cp, cq, lf, lg, lh int32
	var gl, li, gm, lj, cr, bj, bk, lk, bl, ll, lm, ln, lo, lp, aH, lq int32
	var lr, ls, lt, lu, lv, cs, ee, ef, eg, eh, gn, lw, lx, ly, lz, lA int32
	var lB, lC, gp, lD, gq, ar, gr, lE, lF, ei, gs, gt, ct, lG, gu, lH int32
	var lI, gv, as, lJ, lK, lL, lM, lN, lO, lP, lQ, aI, lR, lS, lT, gw int32
	var lU, ej, lV, bm, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, lW int32
	var lX, lY, ek, lZ, bn, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var l2, l3, at, gx, gy, gz, gA, el, em, en, eo, ep, eq, er, l4, es int32
	var l5, l6, cQ, cR, et, cS, cT, l7, l8, l9, aJ, cU, cV, bo, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, ma, mb, mc, md, me, gB, U, Z, P, z int32
	var aK, aL, au, aM, aN, aO, aP, aQ, aR, mf, gC, mg, gD, mh, eu, mi int32
	var mj, mk, ev, ew, ex, ey, ml, c4, mm, mn, mo, mp, mq, av, mr, ms int32
	var mt, mu, mv, mw, mx, c5, ez, eA, eB, eC, eD, gE, my, mz, mA, mB int32
	var mC, mD, mE, gF, mF, gG, aw, gH, mG, mH, eE, gI, gJ, c6, mI, gK int32
	var mJ, mK, gL, aa, mL, mM, mN, mO, mP, mQ, mR, mS, ax, mT, mU, mV int32
	var gM, mW, gN, c7, c8, mX, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, mY, mZ, m0, m1, m2, m3, C, m4, m5, m6 int32
	var c9, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int64
	var nm, nn, no, np, nq, nr, ns int64
	D = 0
	gO = m.G1
	if gO == 2 {
		goto s
	}
	e = l0
	ay = l1
	eF = D
	eG = D
	eH = D
	ab = D
	eI = D
	ac = D
	ad = D
	ae = D
	af = D
	v = D
	w = D
t:
	g6 = m.G1
	if g6 == 2 {
		goto u
	}
	f = D
v:
	hd = m.G1
	if hd == 0 {
		goto w
	}
	ag = eF
	b = eG
	V = eH
	Q = eI
x:
	hf = m.G1
	if hf == 0 {
		goto y
	}
	aS = ay
	bp = ag
	bq = V
	az = ab
	br = Q
	aT = ac
	aU = ad
	aV = ae
	aW = af
z:
	hl = m.G1
	eW = 0
	if base.B2i32(hl == eW)|base.B2i32(f == eW) != 0 {
		goto A
	}
	aX = bp
B:
	hZ = m.G1
	if hZ == 0 {
		goto C
	}
	dl = aS
	dm = bq
	dn = az
	do = br
D:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	h3 = m.G1
	if h3 == 0 {
		c7 = aX
		c8 = b
		goto d
	}
	aY = dl
	bw = aX
	fb = dm
	fc = dn
	fd = do
	fe = aT
	dp = aU
	dq = aV
	ai = aW
G:
	h4 = m.G1
	if h4 == 0 {
		goto H
	}
	dt = fb
	aj = fc
	aZ = fd
	ak = fe
I:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	h9 = m.G1
	if h9 == 0 {
		goto L
	}
	a0 = bw
	W = dt
	bx = dp
	al = dq
M:
	ic = m.G1
	if ic == 0 {
		goto N
	}
	by = aY
	dv = bx
O:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	fi = aZ
Q:
	ih = m.G1
	if ih == 0 {
		goto R
	}
	fk = by
	fl = a0
S:
	fm = fk
	a1 = fl
	N = fi
	bz = dv
T:
	ij = m.G1
	if ij == 0 {
		goto U
	}
	a2 = fm
V:
	ik = m.G1
	if a2 != 0 {
		goto W
	}
	fn = 1
X:
	if fn != 0 {
		goto Y
	}
Z:
	io = m.G1
	if io == 0 {
		goto aa
	}
	bA = a2
	bB = a1
	bC = aj
	bD = ak
ab:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	is = m.G1
	if is == 0 {
		goto ae
	}
	fq = bA
af:
	fr = fq
	fs = bB
	ft = bC
	fu = bD
ag:
	it = m.G1
	if it == 0 {
		goto ah
	}
	bF = e
	bG = fr
	bH = fs
	bI = W
	bJ = ft
	bK = fu
	dy = bz
ai:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	dH = bH
ak:
	jn = m.G1
	if jn == 0 {
		c7 = dH
		c8 = b
		goto d
	}
	d = bF
	fO = bG
	bN = dH
	dI = bI
	dJ = bJ
	dK = N
	dL = bK
	dM = dy
	E = al
	F = ai
al:
	jo = m.G1
	if jo == 0 {
		goto am
	}
	dN = fO
an:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
ap:
	jr = m.G1
	if jr == 0 {
		goto aq
	}
	y = dN
	O = bN
	G = dI
	H = dJ
	x = dK
	I = dL
	J = dM
ar:
	ju = m.G1
	if ju == 0 {
		goto as
	}
at:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	dO = O
ax:
	jA = m.G1
	if jA == 0 {
		U = d
		Z = y
		P = dO
		z = b
		aK = G
		aL = H
		au = x
		aM = I
		aN = J
		aO = E
		aP = F
		aQ = v
		aR = w
		goto c
	}
	dP = dO
ay:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	jD = m.G1
	if jD == 0 {
		goto aB
	}
	a3 = dP
	ao = G
	aA = H
	bP = I
	aB = J
	aC = E
	bQ = F
aC:
	jI = m.G1
	if jI == 0 {
		goto aD
	}
	bR = bQ
	bS = v
	bT = w
aE:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
	dT = bP
aG:
	kg = m.G1
	if kg == 0 {
		goto aH
	}
aI:
	f3 = a3
	a4 = dT
	bX = bR
	bY = bS
	bZ = bT
aJ:
	kh = m.G1
	if kh == 0 {
		goto aK
	}
	b0 = f3
aL:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
	dZ = b0
aN:
	kT = m.G1
	if kT == 0 {
		U = d
		Z = y
		P = dZ
		z = b
		aK = ao
		aL = aA
		au = x
		aM = a4
		aN = aB
		aO = aC
		aP = bX
		aQ = bY
		aR = bZ
		goto c
	}
	b4 = dZ
	aF = ao
	a5 = aA
	a6 = a4
	a7 = aB
	a8 = aC
	a9 = bX
	ba = bY
	bb = bZ
aO:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(f == 13) != 0 {
		goto aP
	}
aQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
	d0 = b4
aS:
	kZ = m.G1
	if kZ == 0 {
		U = d
		Z = y
		P = d0
		z = b
		aK = aF
		aL = a5
		au = x
		aM = a6
		aN = a7
		aO = a8
		aP = a9
		aQ = ba
		aR = bb
		goto c
	}
	b5 = d0
	aG = aF
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
aT:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(f == 15) != 0 {
		goto aU
	}
aV:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 16) != 0 {
		goto aW
	}
	d1 = b5
aX:
	k5 = m.G1
	if k5 == 0 {
		U = d
		Z = y
		P = d1
		z = b
		aK = aG
		aL = bc
		au = x
		aM = bd
		aN = be
		aO = bf
		aP = bg
		aQ = bh
		aR = bi
		goto c
	}
	b6 = d1
	b7 = aG
	b8 = bc
	b9 = bd
	ca = be
	cb = bf
	cc = bg
	cd = bh
	ce = bi
aY:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 17) != 0 {
		goto aZ
	}
a0:
	k8 = m.G1
	if k8 == 0 {
		gi = b6
		gj = b7
		gk = b8
		cl = b9
		cm = ca
		cn = cb
		co = cc
		cp = cd
		cq = ce
		goto a1
	}
	cf = b6
	d2 = b7
	d3 = b8
	d4 = b9
	d5 = ca
	d6 = cb
	d7 = cc
	d8 = cd
	d9 = ce
a2:
	k9 = m.G1
	if k9 == 0 {
		goto a3
	}
	ge = cf
a4:
	gf = ge
	cg = d2
	ch = d3
	gg = d4
	gh = d5
	ea = d6
	eb = d7
	ec = d8
	ed = d9
a5:
	la = m.G1
	if la == 0 {
		goto a6
	}
	ci = gf
	cj = gg
	ck = gh
a7:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 18) != 0 {
		goto a8
	}
a9:
	le = m.G1
	if le == 0 {
		goto ba
	}
bb:
	gi = ci
	gj = cg
	gk = ch
	cl = cj
	cm = ck
	cn = ea
	co = eb
	cp = ec
	cq = ed
a1:
	lf = m.G1
	if lf == 0 {
		goto bc
	}
	cr = gi
	bj = gj
	bk = gk
bd:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(f == 19) != 0 {
		goto be
	}
	ej = cr
bf:
	lV = m.G1
	if lV == 0 {
		U = d
		Z = y
		P = ej
		z = b
		aK = bj
		aL = bk
		au = x
		aM = cl
		aN = cm
		aO = cn
		aP = co
		aQ = cp
		aR = cq
		goto c
	}
	bm = d
	cu = y
	cv = ej
	cw = bj
	cx = bk
	cy = x
	cz = cl
	cA = cm
	cB = cn
	cC = co
	cD = cp
	cE = cq
bg:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(f == 20) != 0 {
		goto bh
	}
	ek = cu
bi:
	lZ = m.G1
	if lZ == 0 {
		at = bm
		gx = ek
		gy = cv
		gz = cw
		gA = cx
		el = cy
		em = cz
		en = cA
		eo = cB
		ep = cC
		eq = cD
		er = cE
		goto bj
	}
	bn = bm
	cF = ek
	cG = cv
	cH = cw
	cI = cx
	cJ = cy
	cK = cz
	cL = cA
	cM = cB
	cN = cC
	cO = cD
	cP = cE
f:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(f == 21) != 0 {
		goto bk
	}
bl:
	at = bn
	gx = cF
	gy = cG
	gz = cH
	gA = cI
	el = cJ
	em = cK
	en = cL
	eo = cM
	ep = cN
	eq = cO
	er = cP
bj:
	l4 = m.G1
	if l4 == 0 {
		goto bm
	}
	cQ = at
	cR = gx
	et = gy
	cS = gz
	cT = gA
bn:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 22) != 0 {
		goto bo
	}
bp:
	l9 = m.G1
	if l9 == 0 {
		goto bq
	}
	aJ = cQ
	cU = cR
	cV = et
	bo = cS
	cW = cT
	cX = el
	cY = em
	cZ = en
	c0 = eo
	c1 = ep
	c2 = eq
	c3 = er
br:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(f == 23) != 0 {
		goto bs
	}
bt:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 24) != 0 {
		goto bu
	}
	gB = cV
bv:
	U = aJ
	Z = cU
	P = gB
	z = b
	aK = bo
	aL = cW
	au = cX
	aM = cY
	aN = cZ
	aO = c0
	aP = c1
	aQ = c2
	aR = c3
c:
	mf = m.G1
	if mf == 0 {
		goto bw
	}
	ev = U
	ew = Z
	ex = aK
	ey = aL
bx:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 25) != 0 {
		goto by
	}
	gN = P
bz:
	c7 = gN
	c8 = z
d:
	mX = m.G1
	if mX == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 52
	gS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(A)))
	gU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = gT
	ay = g5
	eF = gU
	eG = gV
	eH = gW
	ab = gX
	eI = gY
	ac = gZ
	ad = g0
	ae = g1
	af = g2
	v = g3
	w = g4
	goto t
a:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = u
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = t
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 52
	m.StepsLeft = c
	return 0
u:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	f = hc
	goto v
w:
	he = m.G0
	eJ = he - 128
	m.G0 = eJ
	eK = e + 196
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ag = eK
	b = eJ
	V = eL - 52
	Q = eL
	goto x
y:
	switch V {
	case 0:
		aY = ay
		bw = ag
		fb = V
		fc = ab
		fd = Q
		fe = ac
		dp = ad
		dq = ae
		ai = af
		goto G
	case 1:
		d = e
		fO = ay
		bN = ag
		dI = V
		dJ = ab
		dK = Q
		dL = ac
		dM = ad
		E = ae
		F = af
		goto al
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		bn = e
		cF = ay
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	case 16:
		bm = e
		cu = ay
		cv = ag
		cw = V
		cx = ab
		cy = Q
		cz = ac
		cA = ad
		cB = ae
		cC = af
		cD = v
		cE = w
		goto bg
	default:
	}
	hg = base.B2i32(Q != 154)
	if Q != 154 {
		bn = e
		cF = hg
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	}
	eM = e + 28
	hh = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 1
	eO = hh + eN
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO
	hi = *(*int32)(unsafe.Add(a, uint32(e+204)))
	eP = *(*int32)(unsafe.Add(a, uint32(e+200)))
	eQ = hi - eP
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	hj = *(*int32)(unsafe.Add(a, uint32(e+172)))
	eR = eP - hj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eR
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+477))))
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	eT = e + 416
	m9 = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(b))) = m9
	if eS == eN {
		goto bB
	}
	eU = 0
bC:
	if eS == 255 {
		goto bD
	}
	eV = eU
bE:
	aS = 0
	bp = eV
	bq = hk
	az = eT
	br = eO
	aT = b + 32
	aU = b + 24
	aV = b + 16
	aW = b + 8
	goto z
bB:
	eU = 18
	goto bC
bD:
	eV = 32
	goto bE
A:
	da = 0
	hm = m.G1
	if hm == 2 {
		goto bF
	}
	bs = bq
	db = br
	dc = bp
	dd = aT
	de = aU
	df = aV
	dg = aW
	dh = b
	eX = da
bG:
	hA = m.G1
	if hA == 2 {
		goto bH
	}
	eY = da
bI:
	hH = m.G1
	if hH == 0 {
		goto bJ
	}
	ah = eX
	e0 = da
bK:
	hI = m.G1
	if hI == 0 {
		goto bL
	}
bM:
	hK = m.G1
	e3 = 0
	if base.B2i32(hK == e3)|base.B2i32(eY == e3) != 0 {
		goto bN
	}
	e4 = ah
bO:
	L = e4
bP:
	hN = m.G1
	if hN == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hY = m.G1
	if hY == 1 {
		g = e
		h = aS
		i = bp
		j = b
		k = bq
		l = az
		n = br
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = 0
		goto a
	}
	aX = e5
	goto B
bF:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 36
	hq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(R)))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bs = hr
	db = hz
	dc = hs
	dd = ht
	de = hu
	df = hv
	dg = hw
	dh = hx
	eX = hy
	goto bG
bR:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ah
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 36
	e5 = 0
	goto g
bH:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	eY = hG
	goto bI
bJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = eZ
	e0 = base.B2i32(eZ == 0)
	goto bK
bL:
	if e0 != 0 {
		goto h
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	di = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	e1 = hJ - di
	e2 = ah + di
	bt = (-12 - e2) & 3
	if uint32(e1) < uint32(bt) {
		goto h
	}
	if !(uint32(e1-bt) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ah+8))) = bt + di + 48
		L = bt + (e2 + 12)
		goto bP
	}
h:
	goto bM
bN:
	m.StepsLeft = c - 1
	hL = Fn11503(m, bs, 48, 4)
	a = m.M
	c = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto bR
	}
	e4 = hL
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(dc)
	hO = 142
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hO)
	na = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ne
	e5 = L
	goto g
C:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(e+420))) = e6
	*(*int32)(unsafe.Add(a, uint32(az))) = 19498440
	e7 = *(*int32)(unsafe.Add(a, uint32(e+456)))
	if e7 == e6 {
		bu = aS
		bv = az
		goto e
	}
	if e7 == 19490256 {
		goto bS
	}
	dj = 19490268
	h0 = *(*int32)(unsafe.Add(a, uint32(e+336)))
	if dj != h0 {
		bu = aS
		bv = dj
		goto e
	}
	bu = 8
	bv = dj
e:
	dk = aX + 2
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	e9 = e8 | bu
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(e9)
	dl = e9
	dm = e8
	dn = bv
	do = dk
	goto D
bS:
	bu = 4
	bv = az
	goto e
E:
	m.StepsLeft = c - 1
	Fn11874(m, e)
	a = m.M
	c = m.StepsLeft
	fa = 1
	h2 = m.G1
	if h2 == fa {
		g = e
		h = dl
		i = aX
		j = b
		k = dm
		l = dn
		n = do
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = fa
		goto a
	}
	goto F
H:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(e+456))) = dr
	ff = e + 44
	h5 = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 1
	ds = e + 56
	h6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr
	dt = ds
	aj = h5
	aZ = dr
	ak = h6
	goto I
J:
	m.StepsLeft = c - 1
	Fn11874(m, e)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		g = e
		h = aY
		i = bw
		j = b
		k = dt
		l = aj
		n = aZ
		o = ak
		p = dp
		q = dq
		r = ai
		s = v
		t = w
		u = 2
		goto a
	}
	goto K
L:
	ia = *(*int32)(unsafe.Add(a, uint32(e+192)))
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+188)))
	a0 = fg
	W = ib
	bx = base.B2i32(5 < uint32(fg))
	al = ia
	goto M
N:
	if bx == 0 {
		goto bT
	}
	fh = bx
bU:
	by = (aY + 1) & 65535
	dv = fh
	goto O
bT:
	du = int32(1) << (uint(a0) % 32) & 50
	if du != 0 {
		fm = aY
		a1 = a0
		N = aZ
		bz = du
		goto T
	}
	fh = du
	goto bU
P:
	m.StepsLeft = c - 1
	ie = Fn11875(m, e, 14, by)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		g = e
		h = by
		i = a0
		j = b
		k = W
		l = aj
		n = aZ
		o = ak
		p = dv
		q = al
		r = ai
		s = v
		t = w
		u = 3
		goto a
	}
	fi = ie
	goto Q
R:
	fj = e + 196
	ii = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = fj
	fl = ii
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = aj
	*(*int32)(unsafe.Add(a, uint32(e+56))) = ak
	a2 = base.B2i32(a1 != 4)
	goto V
W:
	fn = ik
	goto X
Y:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 4) != 0 {
		goto bV
	}
bW:
	in = m.G1
	if in == 0 {
		fr = a2
		fs = a1
		ft = aj
		fu = ak
		goto ag
	}
	goto Z
bV:
	m.StepsLeft = c - 1
	Fn11874(m, e)
	a = m.M
	c = m.StepsLeft
	im = m.G1
	if im == 1 {
		g = e
		h = a2
		i = a1
		j = b
		k = W
		l = aj
		n = N
		o = ak
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 4
		goto a
	}
	goto bW
aa:
	fo = *(*int32)(unsafe.Add(a, uint32(e+192)))
	ip = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bA = e + 4
	bB = fo
	bC = e + 276
	bD = fo - ip
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11569(m, bA, bC, bD, 0, 74)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		g = e
		h = bA
		i = bB
		j = b
		k = W
		l = bC
		n = N
		o = bD
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 5
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = 0
	fp = e + 188
	*(*int32)(unsafe.Add(a, uint32(fp))) = bB
	fq = fp
	goto af
ah:
	if N != 0 {
		goto bX
	}
bY:
	B = 0
b:
	fA = e + 28
	iI = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = iI + 1
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(e+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fC - W
	fD = *(*int32)(unsafe.Add(a, uint32(e+172)))
	dx = W - fD
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al - W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	fE = *(*int32)(unsafe.Add(a, uint32(e+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fC - fE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE - fD
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	nf = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nh
	bF = iJ
	bG = B
	bH = fB
	bI = b + 56
	bJ = b + 48
	bK = b + 40
	dy = dx
	goto ai
bZ:
	fv = N + 20
	iv = *(*int32)(unsafe.Add(a, uint32(fv)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	fw = 2
	fx = iw + fw
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(fx))))
	iy = ix & 65534
	*(*uint16)(unsafe.Add(a, uint32(fx))) = uint16(iy)
	K = 0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(N+fw))))
	if iz&8 != 0 {
		B = K
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(fv)))
	fy = *(*int32)(unsafe.Add(a, uint32(iA)))
	if fy == 0 {
		B = K
		goto b
	}
	am = fy
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if dw != 11 {
		goto b1
	}
	iB = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if iB != 0 {
		B = K
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(am+32)))
	if iC != 0 {
		B = K
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(am+36)))
	if iD != 0 {
		B = K
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if bE == 0 {
		B = K
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if iE != 1 {
		B = K
		goto b
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+2))))
	if iF&8 != 0 {
		B = K
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	fz = *(*int32)(unsafe.Add(a, uint32(iG)))
	if fz != 0 {
		am = fz
		goto b0
	}
	B = K
	goto b
bX:
	iu = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if iu == 1 {
		goto bZ
	}
	goto bY
i:
	B = 4
	goto b
b2:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if iH&16 == 0 {
		B = K
		goto b
	}
	goto i
b1:
	if dw == 86 {
		goto b2
	}
	if dw == 142 {
		goto i
	}
	B = K
	goto b
aj:
	dz = 0
	iL = m.G1
	if iL == 2 {
		goto b3
	}
	bL = bF
	dA = bH
	dB = bG
	dC = bI
	dD = bJ
	dE = N
	dF = bK
	fF = dz
b4:
	iY = m.G1
	if iY == 2 {
		goto b5
	}
	fG = dz
b6:
	i5 = m.G1
	if i5 == 0 {
		goto b7
	}
	an = fF
	fI = dz
b8:
	i6 = m.G1
	if i6 == 0 {
		goto b9
	}
ca:
	i8 = m.G1
	fL = 0
	if base.B2i32(i8 == fL)|base.B2i32(fG == fL) != 0 {
		goto cb
	}
	fM = an
cc:
	T = fM
cd:
	jb = m.G1
	if jb == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jm = m.G1
	if jm == 1 {
		g = bF
		h = bG
		i = bH
		j = b
		k = bI
		l = bJ
		n = N
		o = bK
		p = dy
		q = al
		r = ai
		s = v
		t = w
		u = 6
		goto a
	}
	dH = fN
	goto ak
b3:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 32
	iP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(X)))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(X)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(X)+24))
	iW = *(*int32)(unsafe.Add(a, uint32(X)+28))
	iX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = iQ
	dA = iX
	dB = iR
	dC = iS
	dD = iT
	dE = iU
	dF = iV
	fF = iW
	goto b4
cf:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = dF
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = an
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 32
	fN = 0
	goto j
b5:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	fG = i4
	goto b6
b7:
	fH = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = fH
	fI = base.B2i32(fH == 0)
	goto b8
b9:
	if fI != 0 {
		goto k
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fJ = i7 - dG
	fK = an + dG
	bM = (-12 - fK) & 3
	if uint32(fJ) < uint32(bM) {
		goto k
	}
	if !(uint32(fJ-bM) < 36) {
		*(*int32)(unsafe.Add(a, uint32(an+8))) = bM + dG + 36
		T = bM + (fK + 12)
		goto cd
	}
k:
	goto ca
cb:
	m.StepsLeft = c - 1
	i9 = Fn11503(m, bL, 36, 4)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cf
	}
	fM = i9
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dA
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(dB)
	jc = 48
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jc)
	ni = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(T)+28)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = nk
	fN = T
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	fP = d + 456
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	dN = fP
	goto an
ao:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = d
		h = dN
		i = bN
		j = b
		k = dI
		l = dJ
		n = dK
		o = dL
		p = dM
		q = E
		r = F
		s = v
		t = w
		u = 7
		goto a
	}
	goto ap
aq:
	fQ = d + 192
	js = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bN)))
	fS = d + 188
	jt = *(*int32)(unsafe.Add(a, uint32(fS)))
	y = jt
	O = fR
	G = d + 184
	H = fS
	x = js
	I = fQ
	J = fR - 26
	goto ar
as:
	switch J {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 44:
		gf = O
		cg = G
		ch = H
		gg = I
		gh = J
		ea = E
		eb = F
		ec = v
		ed = w
		goto a5
	case 15:
		b5 = O
		aG = G
		bc = H
		bd = I
		be = J
		bf = E
		bg = F
		bh = v
		bi = w
		goto aT
	case 37:
		dP = O
		goto ay
	case 43:
		b6 = O
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = E
		cc = F
		cd = v
		ce = w
		goto aY
	case 45:
		b4 = O
		aF = G
		a5 = H
		a6 = I
		a7 = J
		a8 = E
		a9 = F
		ba = v
		bb = w
		goto aO
	default:
		cf = O
		d2 = G
		d3 = H
		d4 = I
		d5 = J
		d6 = E
		d7 = F
		d8 = v
		d9 = w
		goto a2
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 8
		goto a
	}
	goto av
aw:
	m.StepsLeft = c - 1
	jy = Fn11952(m, d, G)
	a = m.M
	c = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 9
		goto a
	}
	dO = jy
	goto ax
az:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = d
		h = y
		i = dP
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 10
		goto a
	}
	goto aA
aB:
	fT = d + 28
	jE = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = jE + 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fW = fV - bO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW
	jF = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO - jF
	fX = d + 32
	jG = *(*int32)(unsafe.Add(a, uint32(fX)))
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = bO
	ao = fV
	aA = jH
	bP = fW
	aB = fX
	aC = fU
	bQ = base.B2i32(jG != bO)
	goto aC
aD:
	if bQ != 0 {
		goto cg
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if jJ == ao {
		fY = d + 40
		jK = *(*int32)(unsafe.Add(a, uint32(fY)))
		f3 = fY
		a4 = jK
		bX = bQ
		bY = v
		bZ = w
		goto aJ
	}
cg:
	bR = d + 40
	bS = d + 4
	bT = d + 364
	goto aE
aF:
	jM = m.G1
	if jM == 2 {
		goto ch
	}
	bV = bS
	dQ = bT
	dR = a3
	dS = bP
ci:
	jV = m.G1
	jW = m.G1
	if jW == 2 {
		goto cj
	}
	fZ = 0
ck:
	if base.B2i32(jV == 0)|base.B2i32(fZ == 0) != 0 {
		goto cl
	}
	f1 = bV
cm:
	j5 = m.G1
	if j5 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kf = m.G1
	if kf == 1 {
		g = d
		h = y
		i = a3
		j = b
		k = ao
		l = aA
		n = x
		o = bP
		p = aB
		q = aC
		r = bR
		s = bS
		t = bT
		u = 11
		goto a
	}
	dT = f2
	goto aG
ch:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 16
	jQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)))
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = jR
	dQ = jS
	dR = jT
	dS = jU
	goto ci
co:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = f0
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dS
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 16
	f2 = 0
	goto l
cj:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	fZ = j2
	goto ck
cl:
	f0 = 0
	m.StepsLeft = c - 1
	j3 = Fn11557(m, bV, dQ, dR, dS, f0)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto co
	}
	f1 = j3
	goto cm
cn:
	f2 = f1
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dT
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ao
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3
	goto aI
aK:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nl
	b0 = b + 88
	goto aL
aM:
	b1 = 0
	kj = m.G1
	if kj == 2 {
		goto cp
	}
	b2 = aA
	dU = aC
	dV = b1
	dW = b0
	dX = a4
	f4 = b1
cq:
	ku = m.G1
	if ku == 2 {
		goto cr
	}
	f5 = b1
cs:
	kB = m.G1
	if kB == 0 {
		goto ct
	}
	ap = f4
	f7 = b1
cu:
	kC = m.G1
	if kC == 0 {
		goto cv
	}
cw:
	kE = m.G1
	ga = 0
	if base.B2i32(kE == ga)|base.B2i32(f5 == ga) != 0 {
		goto cx
	}
	gb = ap
cy:
	aq = gb
cz:
	kH = m.G1
	if kH == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kS = m.G1
	if kS == 1 {
		g = d
		h = y
		i = b0
		j = b
		k = ao
		l = aA
		n = x
		o = a4
		p = aB
		q = aC
		r = bX
		s = bY
		t = bZ
		u = 12
		goto a
	}
	dZ = gc
	goto aN
cp:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 24
	kn = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)))
	kp = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = ko
	dU = kt
	dV = kp
	dW = kq
	dX = kr
	f4 = ks
	goto cq
cB:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = ap
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 24
	gc = 0
	goto m
cr:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	f5 = kA
	goto cs
ct:
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = f6
	f7 = base.B2i32(f6 == 0)
	goto cu
cv:
	if f7 != 0 {
		goto n
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	f8 = kD - dY
	f9 = ap + dY
	b3 = (-12 - f9) & 3
	if uint32(f8) < uint32(b3) {
		goto n
	}
	if !(uint32(f8-b3) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ap+8))) = b3 + dY + 20
		aq = b3 + (f9 + 12)
		goto cz
	}
n:
	goto cw
cx:
	m.StepsLeft = c - 1
	kF = Fn11503(m, b2, 20, 4)
	a = m.M
	c = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		goto cB
	}
	gb = kF
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dU
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(dV)
	kI = 63
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(kI)
	nm = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = nm
	gc = aq
	goto m
aP:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 13
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = c - 1
	kX = Fn11953(m, d, aF)
	a = m.M
	c = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 14
		goto a
	}
	d0 = kX
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 15
		goto a
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	k3 = Fn11948(m, d, aG)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 16
		goto a
	}
	d1 = k3
	goto aX
aZ:
	m.StepsLeft = c - 1
	Fn11874(m, d)
	a = m.M
	c = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		g = d
		h = y
		i = b6
		j = b
		k = b7
		l = b8
		n = x
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = 17
		goto a
	}
	goto a0
a3:
	gd = base.B2i32(cf == 128)
	if cf == 128 {
		aJ = d
		cU = y
		cV = gd
		bo = d2
		cW = d3
		cX = x
		cY = d4
		cZ = d5
		c0 = d6
		c1 = d7
		c2 = d8
		c3 = d9
		goto br
	}
	ge = gd
	goto a4
a6:
	lb = *(*int32)(unsafe.Add(a, uint32(d+172)))
	ci = d + 4
	cj = d + 276
	ck = x - lb
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn11569(m, ci, cj, ck, 0, 75)
	a = m.M
	c = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		g = d
		h = y
		i = ci
		j = b
		k = cg
		l = ch
		n = x
		o = cj
		p = ck
		q = ea
		r = eb
		s = ec
		t = ed
		u = 18
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = x
	goto bb
bc:
	lg = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lh = *(*int32)(unsafe.Add(a, uint32(d+192)))
	gl = d + 28
	li = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = li + 1
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lh - lg
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nn
	cr = lj
	bj = b + 80
	bk = gm
	goto bd
be:
	bl = 0
	ll = m.G1
	if ll == 2 {
		goto cC
	}
	cs = cr
	ee = bk
	ef = bl
	eg = bj
	eh = bl
	gn = bl
cD:
	lw = m.G1
	if lw == 2 {
		goto cE
	}
	gp = bl
cF:
	lD = m.G1
	if lD == 0 {
		goto cG
	}
	ar = gn
	gr = bl
cH:
	lE = m.G1
	if lE == 0 {
		goto cI
	}
cJ:
	lG = m.G1
	gu = 0
	if base.B2i32(lG == gu)|base.B2i32(gp == gu) != 0 {
		goto cK
	}
	gv = ar
cL:
	as = gv
cM:
	lJ = m.G1
	if lJ == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lU = m.G1
	if lU == 1 {
		g = d
		h = y
		i = cr
		j = b
		k = bj
		l = bk
		n = x
		o = cl
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		u = 19
		goto a
	}
	ej = gw
	goto bf
cC:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 24
	lp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(aH)))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	lv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cs = lq
	ee = lv
	ef = lr
	eg = ls
	eh = lt
	gn = lu
	goto cD
cO:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = 0
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cs
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = ar
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 24
	gw = 0
	goto o
cE:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	gp = lC
	goto cF
cG:
	gq = *(*int32)(unsafe.Add(a, uint32(cs)))
	ar = gq
	gr = base.B2i32(gq == 0)
	goto cH
cI:
	if gr != 0 {
		goto p
	}
	lF = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	ei = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gs = lF - ei
	gt = ar + ei
	ct = (-12 - gt) & 3
	if uint32(gs) < uint32(ct) {
		goto p
	}
	if !(uint32(gs-ct) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ar+8))) = ct + ei + 20
		as = ct + (gt + 12)
		goto cM
	}
p:
	goto cJ
cK:
	m.StepsLeft = c - 1
	lH = Fn11503(m, cs, 20, 4)
	a = m.M
	c = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto cO
	}
	gv = lH
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ee
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(ef)
	lK = 51
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(lK)
	no = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = no
	gw = as
	goto o
bh:
	m.StepsLeft = c - 1
	lX = Fn11916(m, bm, cu, 0)
	a = m.M
	c = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		g = bm
		h = cu
		i = cv
		j = b
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = cE
		u = 20
		goto a
	}
	ek = lX
	goto bi
bk:
	m.StepsLeft = c - 1
	Fn11874(m, bn)
	a = m.M
	c = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		g = bn
		h = cF
		i = cG
		j = b
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = 21
		goto a
	}
	goto bl
bm:
	es = *(*int32)(unsafe.Add(a, uint32(at+188)))
	l5 = *(*int32)(unsafe.Add(a, uint32(at+172)))
	l6 = *(*int32)(unsafe.Add(a, uint32(at+192)))
	cQ = l6 - es
	cR = at + 4
	et = es
	cS = at + 276
	cT = es - l5
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn11569(m, cR, cS, cT, cQ, 40)
	a = m.M
	c = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		g = cQ
		h = cR
		i = et
		j = b
		k = cS
		l = cT
		n = el
		o = em
		p = en
		q = eo
		r = ep
		s = eq
		t = er
		u = 22
		goto a
	}
	goto bp
bq:
	c7 = 0
	c8 = b
	goto d
bs:
	m.StepsLeft = c - 1
	Fn11874(m, aJ)
	a = m.M
	c = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 23
		goto a
	}
	goto bt
bu:
	m.StepsLeft = c - 1
	md = Fn11950(m, aJ, bo)
	a = m.M
	c = m.StepsLeft
	me = m.G1
	if me == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 24
		goto a
	}
	gB = md
	goto bv
bw:
	gC = U + 28
	mg = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = mg + 1
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	*(*int32)(unsafe.Add(a, uint32(z)+116)) = au - Z
	mh = *(*int32)(unsafe.Add(a, uint32(U+172)))
	eu = Z - mh
	*(*int32)(unsafe.Add(a, uint32(z)+112)) = eu
	*(*int32)(unsafe.Add(a, uint32(z)+120)) = eu
	mi = *(*int32)(unsafe.Add(a, uint32(P+12)))
	mj = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = mi + mj - eu
	mk = *(*int32)(unsafe.Add(a, uint32(U)))
	np = *(*int64)(unsafe.Add(a, uint32(z)+112))
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(z)+120))
	*(*int64)(unsafe.Add(a, uint32(z)+72)) = nq
	ev = mk
	ew = z + 72
	ex = gD
	ey = z - -64
	goto bx
by:
	c4 = 0
	mm = m.G1
	if mm == 2 {
		goto cP
	}
	c5 = ev
	ez = ex
	eA = c4
	eB = ew
	eC = ey
	eD = P
	gE = c4
cQ:
	my = m.G1
	if my == 2 {
		goto cR
	}
	gF = c4
cS:
	mF = m.G1
	if mF == 0 {
		goto cT
	}
	aw = gE
	gH = c4
cU:
	mG = m.G1
	if mG == 0 {
		goto cV
	}
cW:
	mI = m.G1
	gK = 0
	if base.B2i32(mI == gK)|base.B2i32(gF == gK) != 0 {
		goto cX
	}
	gL = aw
cY:
	aa = gL
cZ:
	mL = m.G1
	if mL == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mW = m.G1
	if mW == 1 {
		g = ev
		h = ew
		i = P
		j = z
		k = ex
		l = ey
		n = au
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 25
		goto a
	}
	gN = gM
	goto bz
cP:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 28
	mq = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	ms = *(*int32)(unsafe.Add(a, uint32(av)+8))
	mt = *(*int32)(unsafe.Add(a, uint32(av)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(av)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(av)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	mx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	c5 = mr
	ez = mx
	eA = ms
	eB = mt
	eC = mu
	eD = mv
	gE = mw
	goto cQ
c1:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = 0
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eD
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aw
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 28
	gM = 0
	goto q
cR:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	gF = mE
	goto cS
cT:
	gG = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = gG
	gH = base.B2i32(gG == 0)
	goto cU
cV:
	if gH != 0 {
		goto r
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	gI = mH - eE
	gJ = aw + eE
	c6 = (-12 - gJ) & 3
	if uint32(gI) < uint32(c6) {
		goto r
	}
	if !(uint32(gI-c6) < 28) {
		*(*int32)(unsafe.Add(a, uint32(aw+8))) = c6 + eE + 28
		aa = c6 + (gJ + 12)
		goto cZ
	}
r:
	goto cW
cX:
	m.StepsLeft = c - 1
	mJ = Fn11503(m, c5, 28, 4)
	a = m.M
	c = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		goto c1
	}
	gL = mJ
	goto cY
c0:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = eD
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ez
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(eA)
	mM = 49
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mM)
	nr = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = ns
	gM = aa
	goto q
bA:
	m.G0 = c8 + 128
	m.StepsLeft = c
	return c7
}
