package p36

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p26"
	"math"
	"unsafe"
)

func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dm, xU, xV, xW, xX, xY, bx, xZ, x0, x1, x2, x3, x4, x5, x6, nk int32
	var nl, nm, nn, no, np, nq, nr, x7, x8, x9, ya, yb, yc, yd, ns, ye int32
	var nt, nu, nv, nw, nx, c, bR, by, g, a3, k, G, i, l, yf, yg int32
	var ny, dn, eR, yh, nz, yi, nA, yj, yk, yl, nB, eS, ym, yn, yo, nC int32
	var nD, yp, yq, nE, do, eT, yr, nF, ys, nG, yt, yu, yv, nH, il, yw int32
	var yx, im, yy, yz, yA, nI, nJ, yB, yC, nK, dp, eU, yD, nL, yE, yF int32
	var yG, yH, nM, eV, yI, yJ, yK, o, A, yL, in, yM, yN, dq, yO, nN int32
	var yP, nO, yQ, yR, yS, yT, yU, eW, yV, yW, yX, yY, aw, io, dr, ip int32
	var yZ, y0, y1, y2, y3, y4, y5, iq, y6, y7, y8, eX, y9, nP, za, nQ int32
	var zb, zc, zd, ze, zf, nR, ds, eY, nS, nT, zg, nU, zh, zi, zj, nV int32
	var ir, zk, zl, zm, zn, nW, ax, nX, zo, a4, nY, zp, nZ, n0, n1, zq int32
	var n2, zr, is, zs, it, zt, zu, eZ, zv, e0, zw, zx, zy, dt, zz, du int32
	var zA, zB, zC, zD, dv, zE, n3, n4, n5, zF, zG, zH, zI, zJ, zK, e1 int32
	var zL, zM, zN, zO, zP, zQ, zR, zS, zT, iu, dw, zU, iv, zV, zW, n6 int32
	var e2, zX, iw, n7, zY, zZ, ix, n8, z0, z1, iy, n9, z2, z3, oa, e3 int32
	var z4, iz, iA, iB, z5, z6, z7, e4, z8, z9, cr, Aa, ob, Ab, Ac, iC int32
	var Ad, e5, Ae, iD, Af, Ag, Ah, Ai, Aj, oc, Ak, Al, e6, od, Am, An int32
	var Ao, Ap, Aq, Ar, As, oe, At, of, bS, og, Au, Av, Aw, oh, Ax, Ay int32
	var iE, Az, oi, AA, AB, AC, AD, AE, AF, AG, oj, AH, AI, AJ, ok, AK int32
	var iF, AL, F, ol, AM, AN, AO, aC, a5, AP, om, on, e7, oo, op, oq int32
	var e8, e9, AQ, fa, AR, AS, AT, AU, AV, cs, AW, AX, AY, AZ, A0, A1 int32
	var dx, n, j, or, os, ot, A2, A3, A4, A5, A6, A7, A8, ay, A9, Ba int32
	var iG, ou, Bb, bj, dy, H, Bc, Bd, ov, ow, ox, Be, fb, ct, Bf, oy int32
	var oz, Bg, Bh, Bi, Bj, Bk, fc, Bl, Bm, Bn, Bo, fd, iH, iI, iJ, Bp int32
	var Bq, Br, Bs, Bt, Bu, Bv, Bw, oA, oB, Bx, By, oC, Bz, BA, BB, BC int32
	var BD, BE, BF, fe, BG, BH, BI, oD, BJ, cu, BK, BL, BM, BN, BO, BP int32
	var BQ, oE, BR, BS, bz, dz, BT, BU, BV, BW, BX, BY, BZ, iK, B0, B1 int32
	var oF, B2, dA, B3, oG, B4, B5, B6, oH, B7, B8, oI, B9, Ca, Cb, Cc int32
	var Cd, Ce, oJ, Cf, Cg, Ch, oK, Ci, Cj, oL, iL, Ck, ff, Cl, fg, dB int32
	var Cm, oM, Cn, Co, Cp, Cq, Cr, fh, Cs, Ct, Cu, Cv, fi, iM, iN, iO int32
	var Cw, Cx, Cy, Cz, CA, CB, CC, CD, oN, oO, CE, CF, oP, CG, CH, CI int32
	var CJ, CK, CL, CM, fj, CN, CO, CP, oQ, CQ, dC, CR, CS, CT, CU, CV int32
	var CW, CX, oR, CY, CZ, bA, dD, C0, C1, C2, C3, C4, C5, C6, iP, C7 int32
	var C8, oS, C9, dE, Da, oT, Db, Dc, Dd, oU, De, Df, oV, Dg, Dh, Di int32
	var Dj, Dk, Dl, oW, Dm, Dn, Do, Dp, iQ, iR, Dq, oX, Dr, Ds, dF, fk int32
	var Dt, iS, fl, Du, Dv, iT, fm, oY, iU, iV, oZ, o0, o1, o2, iW, Dw int32
	var o3, o4, o5, Dx, o6, Dy, Dz, cv, aU, fn, DA, dG, DB, o7, DC, DD int32
	var DE, DF, o8, iX, DG, DH, DI, DJ, o9, DK, pa, dH, pb, DL, DM, fo int32
	var pc, DN, pd, DO, DP, DQ, pe, iY, DR, DS, DT, DU, pf, fp, fq, DV int32
	var DW, DX, DY, DZ, pg, D0, ph, dI, cw, pi, pj, D1, dJ, D2, D3, D4 int32
	var D5, D6, cx, D7, D8, D9, Ea, Eb, Ec, a6, cy, iZ, pk, pl, i0, Ed int32
	var Ee, Ef, Eg, Eh, Ei, Ej, i1, Ek, El, i2, Em, cz, fr, En, pm, Eo int32
	var pn, Ep, Eq, i3, Er, dK, Es, po, Et, Eu, pp, pq, bT, i4, i5, Ev int32
	var Ew, Ex, pr, fs, ps, pt, Ey, pu, Ez, EA, EB, pv, pw, EC, ED, EE int32
	var EF, px, py, pz, pA, EG, EH, EI, EJ, EK, EL, cA, EM, EN, EO, EP int32
	var EQ, ER, ft, pB, i6, fu, ES, ET, i7, i8, EU, pC, EV, fv, fw, EW int32
	var pD, EX, pE, EY, EZ, E0, pF, i9, E1, pG, E2, E3, pH, pI, pJ, pK int32
	var pL, E4, fx, ja, pM, jb, jc, E5, E6, fy, E7, E8, E9, pN, pO, pP int32
	var pQ, pR, Fa, Fb, jd, Fc, Fd, Fe, aD, aE, aF, aG, aH, aI, Ff, Fg int32
	var Fh, Fi, Fj, Fk, cB, Fl, Fm, Fn, Fo, Fp, dL, pS, Fq, pT, pU, fz int32
	var pV, pW, pX, fA, fB, Fr, a7, Fs, Ft, Fu, Fv, Fw, aJ, Fx, Fy, Fz int32
	var FA, FB, FC, FD, FE, FF, FG, FH, FI, bU, je, h, pY, d, pZ, aV int32
	var jf, p0, fC, jg, aW, FJ, FK, FL, FM, FN, FO, FP, X, FQ, FR, p1 int32
	var p2, FS, FT, fD, cC, dM, FU, fE, p3, FV, jh, FW, ji, fF, fG, jj int32
	var FX, FY, jk, fH, p4, jl, jm, p5, p6, p7, p8, jn, FZ, jo, p9, qa int32
	var qb, qc, qd, F0, qe, qf, F1, F2, bk, jp, cD, Y, L, bB, F3, fI int32
	var F4, qg, F5, qh, F6, F7, F8, qi, jq, F9, Ga, Gb, Gc, Gd, I, dN int32
	var Ge, Gf, fJ, qj, Gg, jr, Gh, Gi, Gj, qk, js, Gk, Gl, Gm, Gn, Go int32
	var ql, fK, fL, Gp, qm, Gq, dO, Gr, Gs, Gt, Gu, Gv, cE, Gw, Gx, Gy int32
	var Gz, GA, GB, a8, cF, jt, qn, qo, ju, GC, GD, GE, GF, GG, GH, GI int32
	var jv, GJ, GK, jw, GL, cG, fM, GM, qp, GN, qq, GO, GP, jx, GQ, dP int32
	var GR, qr, GS, GT, qs, qt, bV, jy, jz, GU, GV, GW, qu, fN, qv, qw int32
	var GX, qx, GY, GZ, G3, qy, qz, G4, G5, G6, G7, qA, qB, qC, qD, G8 int32
	var G9, Ha, Hb, Hc, Hd, cH, He, Hf, Hg, Hh, Hi, dQ, fO, Hj, Hk, qE int32
	var Hl, qF, Hm, fP, az, dR, fQ, Hn, fR, qG, jA, fS, Ho, Hp, fT, fU int32
	var Hq, qH, Hr, Hs, qI, qJ, jB, qK, aX, a9, fV, Ht, fW, Hu, Hv, qL int32
	var Hw, qM, Hx, fX, bC, fY, Hy, qN, Hz, qO, HA, HB, HC, qP, jC, HD int32
	var HE, HF, HG, HH, qQ, fZ, f0, HI, qR, HJ, dS, HK, HL, HM, HN, HO int32
	var cI, HP, HQ, HR, HS, HT, HU, ba, cJ, jD, qS, qT, jE, HV, HW, HX int32
	var HY, HZ, H0, H1, jF, H2, H3, jG, H4, cK, f1, H5, qU, H6, qV, H7 int32
	var H8, jH, H9, dT, Ia, qW, Ib, Ic, qX, qY, bW, jI, jJ, Id, Ie, If int32
	var qZ, f2, q0, q1, Ig, q2, Ih, Ii, Ij, q3, q4, Ik, Il, Im, In, q5 int32
	var q6, q7, q8, Io, Ip, Iq, Ir, Is, It, cL, Iu, Iv, Iw, Ix, Iy, q9 int32
	var Iz, f3, f4, IA, f5, ra, f6, jK, IB, IC, dU, dV, ID, rb, IE, IF int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, IG, IH, f7, II, IJ, IK, jU int32
	var jV, jW, rc, jX, jY, f8, jZ, j0, j1, IL, IM, f9, IN, IO, IP, dW int32
	var bX, bY, Q, bZ, dX, bl, b0, b1, b2, IQ, IR, rd, dY, dZ, IS, re int32
	var IT, d0, IU, IV, IW, IX, IY, cM, IZ, I0, I1, I2, I3, I4, bb, cN int32
	var j2, rf, rg, j3, I5, I6, I7, I8, I9, Ja, Jb, j4, Jc, Jd, j5, Je int32
	var cO, ga, Jf, rh, Jg, ri, Jh, Ji, j6, Jj, d1, Jk, rj, Jl, Jm, rk int32
	var rl, b3, j7, j8, Jn, Jo, Jp, rm, gb, rn, ro, Jq, rp, Jr, Js, Jt int32
	var rq, rr, Ju, Jv, Jw, Jx, rs, rt, ru, rv, Jy, Jz, JA, JB, JC, JD int32
	var cP, JE, JF, JG, JH, JI, JJ, gc, rw, j9, gd, JK, JL, ge, ka, JM int32
	var JN, rx, JO, gf, ry, rz, JP, rA, JQ, JR, JS, rB, rC, JT, JU, JV int32
	var JW, JX, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, JY, JZ int32
	var J0, J1, J2, J3, aK, J4, J5, J6, J7, J8, d2, rD, J9, Ka, gg, rE int32
	var bm, bc, aA, bD, rF, bE, bF, bd, bG, Kb, Kc, Kd, kb, d3, Ke, kc int32
	var Kf, Kg, rG, gh, Kh, kd, rH, Ki, Kj, ke, rI, Kk, Kl, kf, rJ, Km int32
	var Kn, rK, gi, Ko, kg, kh, ki, Kp, Kq, Kr, gj, Ks, Kt, cQ, Ku, rL int32
	var Kv, Kw, kj, Kx, gk, Ky, kk, Kz, KA, KB, KC, KD, rM, KE, KF, gl int32
	var rN, KG, KH, KI, KJ, KK, KL, KM, rO, KN, rP, b4, rQ, KO, KP, KQ int32
	var rR, KR, KS, kl, KT, rS, KU, KV, KW, KX, KY, KZ, K0, rT, K1, K2 int32
	var K3, rU, K4, km, K5, cR, cS, cT, cU, d4, d5, rV, d6, d7, K6, rW int32
	var rX, gm, rY, rZ, r0, gn, gp, K7, b5, K8, K9, La, Lb, Lc, e, Ld int32
	var Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, aL, C, r1, be, r2, r3, kn, ko int32
	var kp, Lm, Ln, Lo, Lp, Lq, Lr, Ls, aB, Lt, Lu, r4, Lv, gq, bH, q int32
	var Lw, Lx, gr, Ly, Lz, gs, LA, gt, LB, gu, gv, LC, r5, kq, LD, LE int32
	var LF, LG, LH, gw, LI, LJ, LK, LL, gx, kr, ks, kt, LM, LN, LO, LP int32
	var LQ, LR, LS, LT, r6, r7, LU, LV, r8, LW, LX, LY, LZ, L0, L2, L6 int32
	var gy, L9, Ma, Mb, r9, Mc, bn, Md, Me, gz, Mf, sa, Mg, ku, gA, sb int32
	var sc, Mh, kv, gB, sd, kw, kx, se, sf, sg, sh, gC, Mi, si, sj, ky int32
	var kz, Mj, kA, Mk, Ml, Mm, bI, cV, cW, Mn, kB, Mo, Mp, Mq, Mr, Ms int32
	var kC, Mt, Mu, Mv, gD, sk, sl, Mw, Mx, My, Mz, MA, MB, MC, kD, MD int32
	var ME, sm, MF, d8, kE, MG, sn, kF, MH, MI, kG, MJ, gE, MK, kH, ML int32
	var MM, MN, MO, MP, so, MQ, MR, gF, sp, MS, MT, MU, MV, MW, MX, MY int32
	var sq, MZ, sr, b6, ss, M0, M1, M2, st, M3, M4, kI, M5, su, M6, M7 int32
	var M8, M9, Na, Nb, Nc, sv, Nd, Ne, Nf, sw, sx, Ng, sy, Nh, sz, sA int32
	var Ni, Nj, Nk, Nl, Nm, Nn, kJ, No, Np, Nq, sB, Nr, gG, Ns, Nt, Nu int32
	var Nv, Nw, Nx, Ny, kK, Nz, NA, NB, kL, gH, gI, NC, ND, NE, NF, NG int32
	var NH, NI, kM, NJ, NK, sC, NL, sD, NM, NN, kN, NO, sE, NP, NQ, sF int32
	var sG, NR, NS, NT, NU, NV, NW, kO, NX, NY, NZ, N0, N1, d9, ea, am int32
	var cX, N2, N3, gJ, N4, sH, N5, N6, kP, N7, gK, N8, kQ, N9, Oa, Ob int32
	var Oc, Od, sI, Oe, Of, gL, sJ, Og, Oh, Oi, Oj, Ok, Ol, Om, sK, On int32
	var sL, b7, sM, Oo, Op, Oq, sN, Or, Os, kR, Ot, sO, Ou, Ov, Ow, Ox int32
	var Oy, Oz, OA, sP, OB, OC, OD, sQ, OE, cY, OF, OG, gM, OH, sR, OI int32
	var sS, OJ, OK, OL, OM, ON, sT, OO, OP, b8, sU, OQ, OR, OS, OT, OU int32
	var OV, OW, sV, OX, OY, kS, OZ, O0, kT, O1, sW, sX, O2, O3, sY, sZ int32
	var O4, O5, O6, O7, O8, O9, Pa, s0, Pb, Pc, Pd, s1, Pe, kU, Pf, eb int32
	var Pg, s2, Ph, Pi, s3, s4, ec, bo, gN, Pj, Pk, s5, gO, gP, Pl, s6 int32
	var Pm, Pn, Po, Pp, s7, kV, Pq, s8, s9, Pr, ta, tb, tc, td, te, tf int32
	var tg, th, ti, tj, tk, Ps, gQ, tl, gR, N, ed, Pt, Pu, gS, Pv, tm int32
	var Pw, Px, Py, Pz, PA, tn, gT, gU, PB, to, PC, PD, PE, PF, tp, kW int32
	var PG, PH, tq, PI, bp, bf, PJ, PK, PL, PM, PN, PO, cZ, ee, PP, b9 int32
	var tr, ts, tt, PQ, tu, tv, tw, gV, gW, kX, tx, PR, gX, PS, ty, tz int32
	var gY, c0, tA, tB, kY, tC, tD, PT, bg, tE, PU, ef, tF, eg, PV, PW int32
	var gZ, g0, eh, ei, g1, tG, kZ, tH, k0, PX, PY, g2, g3, PZ, P0, P1 int32
	var k1, k2, k3, tI, k4, P2, P3, g4, P4, P5, P6, ca, k5, tJ, c1, tK int32
	var c2, c3, tL, P7, ej, tM, tN, ek, P8, P9, tO, tP, tQ, bJ, O, aY int32
	var aZ, D, R, Qa, aM, k6, bq, Qb, Qc, tR, tS, tT, Qd, tU, Qe, k7 int32
	var g5, Qf, tV, el, tW, Qg, tX, k8, tY, Qh, tZ, k9, la, lb, t0, Qi int32
	var Qj, lc, g6, Qk, Ql, t1, bK, cb, cc, Qm, Qn, Qo, aN, aO, aP, aQ int32
	var aR, aS, Qp, Qq, Qr, Qs, Qt, Qu, f, Qv, Qw, Qx, Qy, Qz, c4, em int32
	var c5, en, g7, eo, t2, ep, eq, QA, g8, t3, g9, ha, QB, er, QC, QD int32
	var QE, QF, QG, c6, QH, QI, QJ, QK, QL, QM, hb, bh, ld, le, c7, t4 int32
	var QN, QO, QP, QQ, QR, QS, QT, es, QU, QV, t5, cd, QW, t6, t7, QX int32
	var QY, QZ, Q0, Q1, lf, Q2, Q3, Q4, ce, lg, t8, Q5, Q6, Q7, Q8, Q9 int32
	var Ra, Rb, lh, Rc, Rd, hc, hd, he, Re, t9, ua, Rf, Rg, hf, Rh, Ri int32
	var Rj, ub, Rk, Rl, li, Rm, uc, Rn, Ro, ud, ue, Rp, Rq, Rr, Rs, Rt int32
	var Ru, lj, Rv, Rw, Rx, uf, Ry, aT, Rz, et, RA, lk, RB, hg, hh, RC int32
	var ug, RD, uh, RE, RF, RG, RH, RI, ui, RJ, RK, cf, uj, RL, RM, RN int32
	var RO, RP, RQ, RR, uk, RS, RT, ll, RU, RV, lm, RW, ul, um, RX, RY int32
	var un, uo, RZ, R0, R1, R2, R3, R4, R5, up, R6, R7, R8, uq, ur, R9 int32
	var hi, Sa, Sb, us, hj, ln, Sc, ut, Sd, uu, uv, br, hk, hl, Se, Sf int32
	var Sg, uw, hm, ux, uy, Sh, Si, Sj, Sk, uz, lo, Sl, Sm, Sn, uA, uB int32
	var uC, uD, So, eu, hn, ho, Sp, Sq, Sr, hp, hq, hr, hs, Ss, St, Su int32
	var Sv, Sw, Sx, c8, Sy, Sz, SA, SB, SC, a0, J, a1, S, bL, T, bM int32
	var B, bi, SD, uE, SE, ht, hu, SF, uF, uG, c9, ev, hv, SG, uH, hw int32
	var hx, SH, lp, SI, SJ, SK, SL, SM, hy, SN, SO, SP, SQ, hz, lq, lr int32
	var ls, SR, SS, ST, SU, SV, SW, SX, SY, uI, uJ, SZ, S0, uK, S1, S2 int32
	var S3, S4, S5, S6, S7, hA, S8, S9, Ta, uL, Tb, lt, Tc, bs, lu, Td int32
	var Te, Tf, Tg, uM, uN, Th, ew, lv, Ti, Tj, Tk, Tl, Tm, Tn, lw, To int32
	var Tp, Tq, lx, hB, hC, Tr, Ts, Tt, Tu, Tv, Tw, Tx, ly, Ty, Tz, uO int32
	var TA, uP, TB, TC, lz, TD, uQ, TE, TF, uR, uS, TG, TH, TI, TJ, TK int32
	var TL, lA, TM, TN, TO, TP, TQ, bN, cg, lB, ch, ci, TR, TS, TT, hD int32
	var TU, TV, da, TW, uT, TX, TY, lC, TZ, hE, T0, lD, T1, T2, T3, T4 int32
	var T5, uU, T6, T7, hF, uV, T8, T9, Ua, Ub, Uc, Ud, Ue, uW, Uf, uX int32
	var cj, uY, Ug, Uh, Ui, uZ, Uj, Uk, lE, Ul, u0, Um, Un, Uo, Up, Uq int32
	var Ur, Us, u1, Ut, Uu, Uv, u2, Uw, lF, Ux, ex, ey, ez, hG, hH, hI int32
	var hJ, hK, hL, Uy, hM, Uz, UA, UB, UC, UD, db, UE, UF, UG, UH, UI int32
	var UJ, lG, ck, a2, lH, u3, dc, UK, UL, UM, UN, UO, UP, UQ, dd, UR int32
	var US, u4, UT, UU, hN, bt, UV, u5, UW, u6, UX, UY, UZ, U0, hO, U1 int32
	var u7, U2, u8, U3, lI, U4, hP, U5, lJ, U6, U7, U8, U9, Va, u9, Vb int32
	var Vc, hQ, va, Vd, Ve, Vf, Vg, Vh, Vi, Vj, vb, Vk, vc, cl, vd, Vl int32
	var Vm, Vn, ve, Vo, Vp, lK, Vq, vf, Vr, Vs, Vt, Vu, Vv, Vw, Vx, vg int32
	var Vy, Vz, VA, vh, VB, de, VC, VD, hR, VE, vi, VF, vj, VG, VH, VI int32
	var VJ, VK, vk, VL, VM, cm, vl, VN, VO, VP, VQ, VR, VS, VT, vm, VU int32
	var VV, lL, VW, VX, lM, VY, vn, vo, VZ, V0, vp, vq, V1, V2, V3, V4 int32
	var V5, V6, V7, vr, V8, V9, Wa, vs, Wb, lN, Wc, eA, Wd, vt, We, Wf int32
	var vu, vv, cn, lO, lP, Wg, Wh, Wi, vw, hS, vx, vy, Wj, Wk, Wl, Wm int32
	var vz, vA, Wn, Wo, Wp, Wq, Wr, eB, eC, eD, eE, Ws, Wt, Wu, Wv, Ww int32
	var Wx, df, Wy, Wz, WA, WB, WC, P, K, E, U, bO, V, bu, W, an int32
	var WD, WE, eF, WF, vB, WG, hT, WH, WI, WJ, WK, WL, hU, WM, WN, WO int32
	var WP, bv, vC, vD, lQ, WQ, WR, WS, WT, WU, WV, WW, lR, WX, WY, vE int32
	var vF, hV, lS, WZ, vG, lT, W0, vH, W1, W2, lU, W3, vI, W4, W5, W6 int32
	var W7, vJ, hW, lV, lW, W8, W9, vK, Xa, lX, Xb, Xc, vL, vM, vN, vO int32
	var Xd, Xe, Xf, Xg, Xh, Xi, hX, Xj, Xk, Xl, vP, Xm, vQ, dg, Xn, eG int32
	var Xo, Xp, Xq, eH, vR, Xr, hY, vS, lY, lZ, hZ, h0, Xs, Xt, Xu, l4 int32
	var bP, Xv, vT, l5, h1, Xw, vU, Xx, Xy, Xz, XA, XB, vV, XC, XD, eI int32
	var vW, XE, XF, XG, XH, XI, XJ, XK, vX, XL, XM, h2, XN, vY, l6, XO int32
	var vZ, h3, XP, XQ, XR, XS, XT, h4, XU, XV, XW, XX, bw, v0, v1, l7 int32
	var XY, XZ, X0, X1, X2, X3, X4, l8, X5, X6, v2, v3, h5, l9, X7, v4 int32
	var ma, X8, v5, X9, Ya, mb, Yb, v6, Yc, Yd, Ye, Yf, v7, h6, mc, md int32
	var Yg, Yh, v8, Yi, me, Yj, Yk, v9, wa, wb, wc, Yl, Ym, Yn, Yo, Yp int32
	var Yq, h7, Yr, Ys, Yt, wd, Yu, mf, Yv, Yw, we, Yx, Yy, wf, Yz, YA int32
	var YB, YC, YD, YE, wg, YF, YG, YH, mg, YI, dh, YJ, h8, YK, wh, YL int32
	var YM, mh, YN, ao, ap, aq, ar, as, at, au, Z, av, YO, wi, wj, mi int32
	var wk, wl, wm, wn, wo, wp, YP, wq, YQ, YR, YS, YT, YU, mj, YV, YW int32
	var YX, mk, h9, ia, YY, YZ, Y0, Y1, Y2, Y3, Y4, ml, Y5, Y6, wr, Y7 int32
	var ws, Y8, Y9, mm, Za, wt, Zb, Zc, wu, wv, Zd, Ze, Zf, Zg, Zh, Zi int32
	var mn, Zj, Zk, Zl, Zm, Zn, r, s, t, u, v, w, x, y, z, Zo int32
	var Zp, Zq, Zr, Zs, Zt, bQ, Zu, Zv, Zw int32
	var mo, ww, mp, wx, wy, wz, mq, wA, mr, wB, wC, eJ, ib, wD, wE, wF int64
	var p, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL int64
	var ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, ms, mt int64
	var mu, mv, mw, mx, my, mz, mA, wG, mB, mC, mD, mE, mF, mG, mH, mI int64
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, wH, co, eK, wI, wJ int64
	var di, wK, mU, wL, wM, wN, dj, cp, wO, mV, mW, wP, wQ, wR, mX, wS int64
	var dk, wT, mY, mZ, m0, m1, ic, wU, wV, eL, m2, wW, m3, m4, wX, wY int64
	var wZ, m5, m6, m7, m8, w0, w1, w2, eM, w3, w4, w5, w6, m9, w7, w8 int64
	var w9, xa, xb, xc, id, xd, eN, dl, xe, na, nb, nc, xf, xg, xh, xi int64
	var nd, xj, xk, xl, xm, xn, cq, eO, xo, ie, xp, eP, ig, ih, xq, xr int64
	var ne, xs, xt, xu, xv, xw, xx, ii, xy, nf, ng, xz, xA, xB, xC, xD int64
	var xE, xF, xG, xH, xI, xJ, xK, xL, xM, eQ, nh, ni, xN, xO, xP, xQ int64
	var ij, ik, xR int64
	var Z0, xS, xT, nj float64
	_ = PQ
	dm = 0
	xU = m.G1
	if xU == 2 {
		goto a3
	}
	nk = l0
	nl = l1
	nm = l2
	nn = l3
	no = dm
	np = dm
	nq = dm
	nr = dm
a4:
	x7 = m.G1
	if x7 == 2 {
		goto a5
	}
	ns = dm
a6:
	ye = m.G1
	if ye == 0 {
		goto a7
	}
	nv = no
	nw = nq
	nx = nr
a8:
	c = nk
	bR = nl
	by = nm
	g = nn
	a3 = nv
	k = ns
	G = np
	i = nw
	l = nx
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yf = m.G1
	if yf == 0 {
		goto a9
	}
	dn = bR
	eR = by
ba:
	yh = m.G1
	if dn != 0 {
		goto bb
	}
	nz = 1
bc:
	if nz != 0 {
		goto bd
	}
	eS = eR
be:
	ym = m.G1
	if ym == 0 {
		goto bf
	}
	nC = dn
	nD = eS
bg:
	yp = m.G1
	if yp == 0 {
		goto bh
	}
	do = nC
	eT = nD
bi:
	yr = m.G1
	if do != 0 {
		goto bj
	}
	nF = 1
bk:
	if nF != 0 {
		goto bl
	}
	il = eT
bm:
	yw = m.G1
	if yw == 0 {
		goto bn
	}
	nI = do
	nJ = il
bo:
	yB = m.G1
	if yB == 0 {
		goto bp
	}
	dp = nI
	eU = nJ
bq:
	yD = m.G1
	if dp != 0 {
		goto br
	}
	nL = 1
bs:
	if nL != 0 {
		goto bt
	}
	eV = eU
bu:
	yI = m.G1
	if yI == 0 {
		goto bv
	}
	o = dp
	A = eV
bw:
	yL = m.G1
	if yL != 0 {
		goto bx
	}
	in = base.B2i32(A == 0)
by:
	yM = m.G1
	if yM == 0 {
		goto bz
	}
	dq = in
bA:
	yO = m.G1
	if dq != 0 {
		goto bB
	}
	nN = 1
bC:
	if nN != 0 {
		goto bD
	}
bE:
	zQ = m.G1
	if zQ == 0 {
		goto bF
	}
	iB = dq
bG:
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(k == 4) != 0 {
		goto bH
	}
	e4 = iB
bI:
	z8 = m.G1
	if z8 == 0 {
		goto bJ
	}
	cr = e4
bK:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(k == 5) != 0 {
		goto bL
	}
	iC = A
bM:
	Ad = m.G1
	if Ad == 0 {
		goto bN
	}
	e5 = iC
bO:
	Ae = m.G1
	if base.B2i32(Ae == 0)|base.B2i32(k == 6) != 0 {
		goto bP
	}
	iF = e5
bQ:
	AL = m.G1
	if AL == 0 {
		P = c
		K = o
		E = iF
		U = g
		bO = cr
		V = k
		bu = G
		W = i
		an = l
		goto f
	}
	F = iF
	ol = cr
bR:
	AM = m.G1
	if AM == 0 {
		goto bS
	}
	aC = ol
	a5 = G
bT:
	AP = m.G1
	if AP == 0 {
		goto bU
	}
	e8 = aC
	e9 = a5
bV:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(k == 7) != 0 {
		goto bW
	}
bX:
	Fp = m.G1
	if Fp == 0 {
		ao = c
		ap = o
		aq = F
		ar = g
		as = e8
		at = k
		au = e9
		Z = i
		av = l
		goto c
	}
	dL = e8
	pS = e9
bY:
	Fq = m.G1
	if Fq == 0 {
		goto bZ
	}
	fA = dL
	fB = pS
b0:
	Fr = m.G1
	if base.B2i32(Fr == 0)|base.B2i32(k == 8) != 0 {
		goto b1
	}
b2:
	J8 = m.G1
	if J8 == 0 {
		ao = c
		ap = o
		aq = F
		ar = g
		as = fA
		at = k
		au = fB
		Z = i
		av = l
		goto c
	}
	d2 = fA
	rD = fB
b3:
	J9 = m.G1
	if J9 == 0 {
		goto b4
	}
	bm = c
	bc = o
	aA = F
	bD = g
	rF = d2
	bE = k
	bF = rD
	bd = i
	bG = l
b5:
	Kb = m.G1
	if Kb == 0 {
		goto b6
	}
	ki = rF
b7:
	Kp = m.G1
	if base.B2i32(Kp == 0)|base.B2i32(bE == 9) != 0 {
		goto b8
	}
	gj = ki
b9:
	Ks = m.G1
	if Ks == 0 {
		goto ca
	}
	cQ = gj
cb:
	Ku = m.G1
	if base.B2i32(Ku == 0)|base.B2i32(bE == 10) != 0 {
		goto cc
	}
	kj = aA
cd:
	Kx = m.G1
	if Kx == 0 {
		goto ce
	}
	gk = kj
cf:
	Ky = m.G1
	if base.B2i32(Ky == 0)|base.B2i32(bE == 11) != 0 {
		goto cg
	}
	km = gk
ch:
	K5 = m.G1
	if K5 == 0 {
		P = bm
		K = bc
		E = km
		U = bD
		bO = cQ
		V = bE
		bu = bF
		W = bd
		an = bG
		goto f
	}
	cR = bm
	cS = bc
	cT = km
	cU = bD
	d4 = cQ
	d5 = bE
	rV = bF
	d6 = bd
	d7 = bG
ci:
	K6 = m.G1
	if K6 == 0 {
		goto cj
	}
	gn = d4
	gp = rV
ck:
	K7 = m.G1
	if base.B2i32(K7 == 0)|base.B2i32(d5 == 12) != 0 {
		goto cl
	}
cm:
	Qz = m.G1
	if Qz == 0 {
		ao = cR
		ap = cS
		aq = cT
		ar = cU
		as = gn
		at = d5
		au = gp
		Z = d6
		av = d7
		goto c
	}
	c4 = cR
	em = cS
	c5 = cT
	en = cU
	g7 = gn
	eo = d5
	t2 = gp
	ep = d6
	eq = d7
cn:
	QA = m.G1
	if QA == 0 {
		goto co
	}
	g9 = g7
	ha = t2
cp:
	QB = m.G1
	if base.B2i32(QB == 0)|base.B2i32(eo == 13) != 0 {
		goto cq
	}
cr:
	SC = m.G1
	if SC == 0 {
		ao = c4
		ap = em
		aq = c5
		ar = en
		as = g9
		at = eo
		au = ha
		Z = ep
		av = eq
		goto c
	}
	a0 = c4
	J = em
	a1 = c5
	S = en
	bL = g9
	T = eo
	bM = ha
	B = ep
	bi = eq
g:
	SD = m.G1
	if SD == 0 {
		goto cs
	}
	ht = bL
	hu = bM
ct:
	SF = m.G1
	if SF == 0 {
		goto cu
	}
	c9 = ht
	ev = hu
	hv = bi
cv:
	SG = m.G1
	if SG == 0 {
		goto cw
	}
	hw = a1
	hx = hv
cx:
	SH = m.G1
	if base.B2i32(SH == 0)|base.B2i32(T == 14) != 0 {
		goto cy
	}
	lt = hw
cz:
	Tc = m.G1
	if Tc == 0 {
		c = a0
		bR = J
		by = lt
		g = S
		a3 = c9
		k = T
		G = ev
		i = B
		l = hx
		goto q
	}
	bs = lt
	lu = hx
cA:
	Td = m.G1
	if Td == 0 {
		goto cB
	}
	lv = a0
cC:
	Ti = m.G1
	if base.B2i32(Ti == 0)|base.B2i32(T == 15) != 0 {
		goto cD
	}
cE:
	TQ = m.G1
	if TQ == 0 {
		goto cF
	}
	bN = lv
	cg = bs
	lB = c9
	ch = ev
	ci = lu
cG:
	TR = m.G1
	if base.B2i32(TR == 0)|base.B2i32(T == 16) != 0 {
		goto cH
	}
	hD = lB
cI:
	TU = m.G1
	if TU == 0 {
		goto cJ
	}
	da = hD
cK:
	TW = m.G1
	if base.B2i32(TW == 0)|base.B2i32(T == 17) != 0 {
		goto cL
	}
	lC = cg
cM:
	TZ = m.G1
	if TZ == 0 {
		goto cN
	}
	hE = lC
cO:
	T0 = m.G1
	if base.B2i32(T0 == 0)|base.B2i32(T == 18) != 0 {
		goto cP
	}
	lF = hE
cQ:
	Ux = m.G1
	if Ux == 0 {
		P = bN
		K = J
		E = lF
		U = S
		bO = da
		V = T
		bu = ch
		W = B
		an = ci
		goto f
	}
	ex = bN
	ey = J
	ez = lF
	hG = S
	hH = da
	hI = T
	hJ = ch
	hK = B
	hL = ci
cR:
	Uy = m.G1
	if base.B2i32(Uy == 0)|base.B2i32(hI == 19) != 0 {
		goto cS
	}
cT:
	WC = m.G1
	if WC == 0 {
		ao = ex
		ap = ey
		aq = ez
		ar = hG
		as = hH
		at = hI
		au = hJ
		Z = hK
		av = hL
		goto c
	}
	P = ex
	K = ey
	E = ez
	U = hG
	bO = hH
	V = hI
	bu = hJ
	W = hK
	an = hL
f:
	WD = m.G1
	if WD == 0 {
		goto cU
	}
	eF = bO
cV:
	WF = m.G1
	if eF != 0 {
		goto cW
	}
	vB = 1
cX:
	if vB != 0 {
		goto cY
	}
	dg = eF
cZ:
	Xn = m.G1
	if Xn != 0 {
		goto c0
	}
	eG = base.B2i32(dg == 1048576)
c1:
	Xo = m.G1
	if Xo == 0 {
		goto c2
	}
	hZ = dg
	h0 = eG
c3:
	Xs = m.G1
	if base.B2i32(Xs == 0)|base.B2i32(V == 21) != 0 {
		goto c4
	}
c5:
	Xu = m.G1
	if Xu == 0 {
		ao = P
		ap = K
		aq = E
		ar = U
		as = hZ
		at = V
		au = h0
		Z = W
		av = an
		goto c
	}
	l4 = hZ
	bP = h0
z:
	Xv = m.G1
	if Xv == 0 {
		goto c6
	}
	l5 = l4
	h1 = an
c7:
	Xw = m.G1
	if base.B2i32(Xw == 0)|base.B2i32(V == 22) != 0 {
		goto c8
	}
	dh = l5
c9:
	YJ = m.G1
	if YJ == 0 {
		goto da
	}
	h8 = h1
db:
	YK = m.G1
	if base.B2i32(YK == 0)|base.B2i32(V == 23) != 0 {
		goto dc
	}
	mh = E
dd:
	YN = m.G1
	if YN == 0 {
		c = P
		bR = K
		by = mh
		g = U
		a3 = dh
		k = V
		G = bP
		i = W
		l = h8
		goto q
	}
	ao = P
	ap = K
	aq = mh
	ar = U
	as = dh
	at = V
	au = bP
	Z = W
	av = h8
c:
	YO = m.G1
	if YO == 0 {
		goto de
	}
	wi = ao
	wj = ap
	mi = aq
	wk = ar
	wl = as
	wm = at
	wn = au
	wo = Z
	wp = av
df:
	YP = m.G1
	if base.B2i32(YP == 0)|base.B2i32(wm == 24) != 0 {
		goto dg
	}
dh:
	Zn = m.G1
	if Zn == 0 {
		goto di
	}
	m.StepsLeft = b
	return
a3:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 32
	xY = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	x0 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	x1 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	x2 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	x3 = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	x4 = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	x5 = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	x6 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nk = xZ
	nl = x6
	nm = x0
	nn = x1
	no = x2
	np = x3
	nq = x4
	nr = x5
	goto a4
a:
	Zo = m.G2
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)))
	*(*int32)(unsafe.Add(a, uint32(Zp))) = z
	Zq = m.G2
	Zr = m.G2
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)))
	*(*int32)(unsafe.Add(a, uint32(Zq))) = Zs + 4
	Zt = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(Zt)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = r
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(bQ)+28)) = y
	Zu = m.G2
	Zv = m.G2
	Zw = *(*int32)(unsafe.Add(a, uint32(Zv)))
	*(*int32)(unsafe.Add(a, uint32(Zu))) = Zw + 32
	m.StepsLeft = b
	return
a5:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 4
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ns = yd
	goto a6
a7:
	nt = m.G0
	nu = nt - 16
	m.G0 = nu
	nv = nt
	nw = nu
	nx = 1
	goto a8
a9:
	switch by {
	case 0:
		nC = bR
		nD = by
		goto bg
	default:
		o = bR
		A = by
		goto bw
	case 2:
	case 6:
		nI = bR
		nJ = by
		goto bo
	}
	yg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = base.B2i32(3 < uint32(yg-ny))
	eR = ny
	goto ba
bb:
	nz = yh
	goto bc
bd:
	yi = m.G1
	nA = 0
	if base.B2i32(yi == nA)|base.B2i32(k == nA) != 0 {
		goto dj
	}
dk:
	yk = m.G1
	if yk != 0 {
		goto dl
	}
	yl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nB = yl
dm:
	eS = nB
	goto be
dj:
	m.StepsLeft = b - 1
	Fn186(m, c, 4)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		r = c
		s = dn
		t = eR
		u = g
		v = a3
		w = G
		x = i
		y = l
		z = 0
		goto a
	}
	goto dk
dl:
	nB = eR
	goto dm
bf:
	yn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eS+yn))) = 1819047278
	yo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = yo + 4
	ao = c
	ap = dn
	aq = eS
	ar = g
	as = a3
	at = k
	au = G
	Z = i
	av = l
	goto c
bh:
	yq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = base.B2i32(4 < uint32(yq-nE))
	eT = nE
	goto bi
bj:
	nF = yr
	goto bk
bl:
	ys = m.G1
	if base.B2i32(ys == 0)|base.B2i32(k == 1) != 0 {
		goto dn
	}
do:
	yu = m.G1
	if yu != 0 {
		goto dp
	}
	yv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nH = yv
dq:
	il = nH
	goto bm
dn:
	m.StepsLeft = b - 1
	Fn186(m, c, 5)
	a = m.M
	b = m.StepsLeft
	nG = 1
	yt = m.G1
	if yt == nG {
		r = c
		s = do
		t = eT
		u = g
		v = a3
		w = G
		x = i
		y = l
		z = nG
		goto a
	}
	goto do
dp:
	nH = eT
	goto dq
bn:
	yx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	im = il + yx
	yy = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(im)+4)) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(im))) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = yA + 5
	ao = c
	ap = do
	aq = im
	ar = g
	as = a3
	at = k
	au = G
	Z = i
	av = l
	goto c
bp:
	yC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = base.B2i32(3 < uint32(yC-nK))
	eU = nK
	goto bq
br:
	nL = yD
	goto bs
bt:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(k == 2) != 0 {
		goto dr
	}
ds:
	yG = m.G1
	if yG != 0 {
		goto dt
	}
	yH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nM = yH
du:
	eV = nM
	goto bu
dr:
	m.StepsLeft = b - 1
	Fn186(m, c, 4)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		r = c
		s = dp
		t = eU
		u = g
		v = a3
		w = G
		x = i
		y = l
		z = 2
		goto a
	}
	goto ds
dt:
	nM = eU
	goto du
bv:
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eV+yJ))) = 1702195828
	yK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = yK + 4
	ao = c
	ap = dp
	aq = eV
	ar = g
	as = a3
	at = k
	au = G
	Z = i
	av = l
	goto c
bx:
	in = a3
	goto by
bz:
	if in == 0 {
		goto dv
	}
dw:
	dq = base.B2i32(A&1 == 0)
	goto bA
dv:
	yN = base.B2i32(A&3 == 0)
	if A&3 == 0 {
		F = A
		ol = yN
		goto bR
	}
	goto dw
bB:
	nN = yO
	goto bC
bD:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(k == 3) != 0 {
		goto dx
	}
dy:
	zP = m.G1
	if zP == 0 {
		ao = c
		ap = o
		aq = A
		ar = g
		as = dq
		at = k
		au = G
		Z = i
		av = l
		goto c
	}
	goto bE
dx:
	nO = 0
	yQ = m.G1
	if yQ == 2 {
		goto dz
	}
	aw = c
	io = o
	dr = A
	ip = nO
dA:
	yZ = m.G1
	if yZ == 2 {
		goto dB
	}
	iq = nO
dC:
	y6 = m.G1
	if y6 == 0 {
		goto dD
	}
	eX = io
dE:
	y9 = m.G1
	if eX != 0 {
		goto dF
	}
	nP = 1
dG:
	if nP != 0 {
		goto dH
	}
dI:
	zd = m.G1
	ze = m.G1
	if ze != 0 {
		goto dJ
	}
	zf = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	nR = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ds = dr >> 1
	eY = nR
	nS = base.B2i32(19 < uint32(zf-nR))
dK:
	if nS != 0 {
		goto dL
	}
	nT = 1
dM:
	if nT != 0 {
		goto dN
	}
	ir = eY
dO:
	zk = m.G1
	if zk == 0 {
		goto dP
	}
r:
	zO = m.G1
	if zO == 1 {
		r = c
		s = o
		t = A
		u = g
		v = dq
		w = G
		x = i
		y = l
		z = 3
		goto a
	}
	goto dy
dz:
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT - 16
	yU = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(yU)))
	yV = *(*int32)(unsafe.Add(a, uint32(eW)))
	yW = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	yX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	yY = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	aw = yV
	io = yW
	dr = yX
	ip = yY
	goto dA
A:
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zG))) = n5
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ + 4
	zK = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = aw
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = n3
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = n4
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = ip
	zL = m.G2
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN + 16
	goto r
dB:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 4
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	iq = y5
	goto dC
dD:
	y7 = *(*int32)(unsafe.Add(a, uint32(io)+8))
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(y7)+41)))
	eX = base.B2i32(y8 != 1)
	goto dE
dF:
	nP = y9
	goto dG
dH:
	za = m.G1
	nQ = 0
	if base.B2i32(za == nQ)|base.B2i32(iq == nQ) != 0 {
		goto dQ
	}
dR:
	zc = m.G1
	if zc == 0 {
		goto r
	}
	goto dI
dQ:
	m.StepsLeft = b - 1
	Fn192(m, aw, dr)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		n3 = eX
		n4 = dr
		n5 = 0
		goto A
	}
	goto dR
dJ:
	ds = eX
	eY = dr
	nS = ip
	goto dK
dL:
	nT = zd
	goto dM
dN:
	zg = m.G1
	if base.B2i32(zg == 0)|base.B2i32(iq == 1) != 0 {
		goto dS
	}
dT:
	zi = m.G1
	if zi != 0 {
		goto dU
	}
	zj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	nV = zj
dV:
	ir = nV
	goto dO
dS:
	m.StepsLeft = b - 1
	Fn186(m, aw, 20)
	a = m.M
	b = m.StepsLeft
	nU = 1
	zh = m.G1
	if zh == nU {
		n3 = ds
		n4 = eY
		n5 = nU
		goto A
	}
	goto dT
dU:
	nV = eY
	goto dV
dP:
	if ds < 0 {
		goto dW
	}
	ax = ds
	nX = ir
dX:
	zo = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	a4 = zo + nX
	if uint32(ax) <= 99 {
		goto dY
	}
	mo = base.I64_extend_i32_u(ax)
	if uint32(ax) <= 999999 {
		goto dZ
	}
	if uint32(ax) <= 99999999 {
		goto d0
	}
	wC = mo * 1441151881
	eJ = 57
	dt = 1
	zz = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wC)>>(uint(eJ)%64)))<<(uint(dt)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(zz)
	du = a4 - base.B2i32(uint32(ax) < 1000000000)
	ib = 100
	wD = wC & 144115188075855871 * ib
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wD)>>(uint(eJ)%64)))<<(uint(dt)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(du)+2)) = uint16(zA)
	wE = wD & 144115188075855868 * ib
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wE)>>(uint(eJ)%64)))<<(uint(dt)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(du)+4)) = uint16(zB)
	wF = wE & 144115188075855856 * ib
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wF)>>(uint(eJ)%64)))<<(uint(dt)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(du)+6)) = uint16(zC)
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wF&144115188075855808*ib)>>(uint(eJ)%64)))<<(uint(dt)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(du)+8)) = uint16(zD)
	dv = du + 10
k:
	zE = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dv - zE
	goto r
dW:
	zl = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	zm = 45
	*(*uint8)(unsafe.Add(a, uint32(zl+ir))) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	nW = zn + 1
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = nW
	ax = 0 - ds
	nX = nW
	goto dX
dY:
	nY = 1
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(nY)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(zp)
	if uint32(ax) < 10 {
		goto d1
	}
	nZ = 2
d2:
	dv = a4 + nZ
	goto k
d1:
	nZ = nY
	goto d2
dZ:
	if !(uint32(ax) <= 9999) {
		ww = mo * 429497
		mp = 32
		is = 1
		zs = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ww)>>(uint(mp)%64)))<<(uint(is)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(zs)
		it = a4 - base.B2i32(uint32(ax) < 100000)
		wx = 100
		wy = ww & 4294967295 * wx
		zt = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wy)>>(uint(mp)%64)))<<(uint(is)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(it)+2)) = uint16(zt)
		zu = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wy&4294967292*wx)>>(uint(mp)%64)))<<(uint(is)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(it)+4)) = uint16(zu)
		dv = it + 6
		goto k
	}
	n0 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(ax), float64(167773.16)))
	n1 = 23
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n0)>>(uint(n1)%32))&510)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(zq)
	n2 = a4 - base.B2i32(uint32(ax) < 1000)
	zr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n0&16777215*100)>>(uint(n1)%32))&254)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(n2)+2)) = uint16(zr)
	dv = n2 + 4
	goto k
d0:
	wz = mo * 281474977
	eZ = 1
	zv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wz)>>48))<<(uint(eZ)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(zv)
	e0 = a4 - base.B2i32(uint32(ax) < 10000000)
	mq = 100
	wA = int64(uint64(wz)>>16) & 4294967295 * mq
	mr = 32
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wA)>>(uint(mr)%64)))<<(uint(eZ)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(e0)+2)) = uint16(zw)
	wB = wA & 4294967292 * mq
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wB)>>(uint(mr)%64)))<<(uint(eZ)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(e0)+4)) = uint16(zx)
	zy = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(wB&4294967280*mq)>>(uint(mr)%64)))<<(uint(eZ)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(e0)+6)) = uint16(zy)
	dv = e0 + 8
	goto k
bF:
	zR = base.B2i32(A&254 != 14)
	if A&254 != 14 {
		a0 = c
		J = o
		a1 = A
		S = g
		bL = zR
		T = k
		bM = G
		B = i
		bi = l
		goto g
	}
	zS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(zS)+40)))
	iu = base.B2i32(zT != 1)
	if iu != 0 {
		iB = iu
		goto bG
	}
	dw = 0
	zU = m.G0
	iv = zU - 16
	if A == dw {
		goto s
	}
	if A&3 != 0 {
		goto s
	}
	zV = *(*int32)(unsafe.Add(a, uint32(A)))
	if zV&31 != 20 {
		goto s
	}
	zW = *(*int32)(unsafe.Add(a, uint32(A+16)))
	iA = zW
B:
	P = c
	K = o
	E = iA
	U = g
	bO = iu
	V = k
	bu = G
	W = i
	an = l
	goto f
s:
	if 44799 < uint32(A) {
		goto d3
	}
	n6 = 8
d4:
	e2 = int32(uint32(A) >> (uint(n6) % 32))
	if e2 == 0 {
		iz = dw
		goto C
	}
	zX = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(zX) <= uint32(e2) {
		iz = dw
		goto C
	}
	iw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(iv)+12)) = iw
	n7 = iw + 20
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(iw+16))))
	if zY&1 == 0 {
		goto d5
	}
	ix = n7
d6:
	n8 = int32(uint32(e2) >> 9)
	z0 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if uint32(z0) <= uint32(n8) {
		e3 = dw
		goto D
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(ix+4)))
	iy = *(*int32)(unsafe.Add(a, uint32(z1+n8<<2)))
	if iy == 0 {
		e3 = dw
		goto D
	}
	n9 = iy + 20
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(iy+16))))
	if z2&1 != 0 {
		goto d7
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(n9)))
	oa = z3
d8:
	e3 = oa + e2&511<<3 + 8
D:
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = iv + 12
	if e3 == 0 {
		goto d9
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(e3+4)))
	iz = z4
C:
	iA = iz
	goto B
d3:
	n6 = 12
	goto d4
d5:
	zZ = *(*int32)(unsafe.Add(a, uint32(n7)))
	ix = zZ
	goto d6
d7:
	oa = n9
	goto d8
d9:
	iA = 0
	goto B
bH:
	m.StepsLeft = b - 1
	z6 = Fn187(m, c, o, A)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		r = c
		s = o
		t = A
		u = g
		v = iB
		w = G
		x = i
		y = l
		z = 4
		goto a
	}
	e4 = z6
	goto bI
bJ:
	if e4 != 0 {
		ao = c
		ap = o
		aq = A
		ar = g
		as = e4
		at = k
		au = G
		Z = i
		av = l
		goto c
	}
	z9 = *(*int32)(unsafe.Add(a, _consts[6]))
	cr = z9
	goto bK
bL:
	ob = 0
	m.StepsLeft = b - 1
	Ab = Fn8618(m, A, cr, ob, ob)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		r = c
		s = o
		t = A
		u = g
		v = cr
		w = G
		x = i
		y = l
		z = 5
		goto a
	}
	iC = Ab
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iC
	e5 = i + 8
	goto bO
bP:
	iD = 0
	Af = m.G1
	if Af == 2 {
		goto ea
	}
	e6 = e5
	od = iD
eb:
	Am = m.G1
	if Am == 2 {
		goto ec
	}
	oe = iD
ed:
	At = m.G1
	if At == 0 {
		goto ee
	}
	bS = od
	og = iD
ef:
	Au = m.G1
	if Au == 0 {
		goto eg
	}
eh:
	Aw = m.G1
	oh = 0
	if base.B2i32(Aw == oh)|base.B2i32(oe == oh) != 0 {
		goto ei
	}
	iE = bS
ej:
	Az = m.G1
	if Az == 0 {
		goto ek
	}
el:
	oi = iE
em:
	AA = m.G1
	if AA == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	AK = m.G1
	if AK == 1 {
		r = c
		s = o
		t = e5
		u = g
		v = cr
		w = G
		x = i
		y = l
		z = 6
		goto a
	}
	iF = ok
	goto bQ
ea:
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai - 8
	Aj = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Ak = *(*int32)(unsafe.Add(a, uint32(oc)))
	Al = *(*int32)(unsafe.Add(a, uint32(oc)+4))
	e6 = Ak
	od = Al
	goto eb
eo:
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = 0
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 4
	AG = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = e6
	*(*int32)(unsafe.Add(a, uint32(oj)+4)) = bS
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 8
	ok = 0
	goto E
ec:
	An = m.G2
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(An))) = Ap - 4
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	oe = As
	goto ed
ee:
	of = *(*int32)(unsafe.Add(a, uint32(e6)))
	bS = of
	og = base.B2i32(of == 0)
	goto ef
eg:
	if og != 0 {
		goto F
	}
	if bS&3 != 0 {
		goto F
	}
	Av = *(*int32)(unsafe.Add(a, uint32(bS)))
	if Av&31 == 5 {
		oi = bS
		goto em
	}
F:
	goto eh
ei:
	m.StepsLeft = b - 1
	Ax = Fn6087(m, bS, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		goto eo
	}
	iE = Ax
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(e6))) = iE
	goto el
en:
	ok = oi
	goto E
bS:
	AN = *(*int32)(unsafe.Add(a, uint32(F)))
	AO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aC = AO
	a5 = AN&31 - 4
	goto bT
bU:
	switch a5 {
	case 0:
		cR = c
		cS = o
		cT = F
		cU = g
		d4 = aC
		d5 = k
		rV = a5
		d6 = i
		d7 = l
		goto ci
	case 1:
		d2 = aC
		rD = a5
		goto b3
	default:
		a0 = c
		J = o
		a1 = F
		S = g
		bL = aC
		T = k
		bM = a5
		B = i
		bi = l
		goto g
	case 3:
		dL = aC
		pS = a5
		goto bY
	case 4:
	case 5:
		c4 = c
		em = o
		c5 = F
		en = g
		g7 = aC
		eo = k
		t2 = a5
		ep = i
		eq = l
		goto cn
	case 6:
		ex = c
		ey = o
		ez = F
		hG = g
		hH = aC
		hI = k
		hJ = a5
		hK = i
		hL = l
		goto cR
	case 16:
		bm = c
		bc = o
		aA = F
		bD = g
		rF = aC
		bE = k
		bF = a5
		bd = i
		bG = l
		goto b5
	}
	om = 0
	on = base.B2i32(g == om)
	if on == om {
		goto ep
	}
	op = aC
	oq = on
eq:
	e8 = op
	e9 = oq
	goto bV
ep:
	e7 = *(*int32)(unsafe.Add(a, _consts[7]))
	oo = base.B2i32(e7 != aC)
	if e7 != aC {
		a0 = c
		J = o
		a1 = F
		S = g
		bL = oo
		T = k
		bM = e7
		B = i
		bi = l
		goto g
	}
	op = oo
	oq = e7
	goto eq
bW:
	fa = 0
	AR = m.G1
	if AR == 2 {
		goto er
	}
	dx = F
	n = o
	j = c
	or = fa
	os = fa
	ot = fa
es:
	A2 = m.G1
	if A2 == 2 {
		goto et
	}
	ay = fa
eu:
	A9 = m.G1
	if A9 == 0 {
		goto ev
	}
	bj = or
	dy = os
	H = ot
ew:
	Bc = m.G1
	if Bc == 0 {
		goto ex
	}
	fb = dx
	ct = dy
ey:
	Bf = m.G1
	oy = 0
	if base.B2i32(Bf == oy)|base.B2i32(ay == oy) != 0 {
		goto ez
	}
	cu = fb
eA:
	BK = m.G1
	if BK == 0 {
		goto eB
	}
eC:
	BL = m.G1
	if base.B2i32(BL == 0)|base.B2i32(ay == 1) != 0 {
		goto eD
	}
eE:
	Cj = m.G1
	if Cj == 0 {
		iQ = cu
		iR = ct
		goto G
	}
	oL = cu
	iL = ct
eF:
	Ck = m.G1
	if Ck == 0 {
		goto eG
	}
	fg = oL
	dB = iL
eH:
	Cm = m.G1
	if base.B2i32(Cm == 0)|base.B2i32(ay == 2) != 0 {
		goto eI
	}
	dC = fg
eJ:
	CR = m.G1
	if CR == 0 {
		goto eK
	}
eL:
	CS = m.G1
	if base.B2i32(CS == 0)|base.B2i32(ay == 3) != 0 {
		goto eM
	}
eN:
	iQ = dC
	iR = dB
G:
	Dq = m.G1
	if Dq == 0 {
		goto eO
	}
	dF = iQ
	fk = iR
eP:
	Dt = m.G1
	if Dt == 0 {
		goto eQ
	}
	cv = dF
	aU = bj
	fn = fk
eR:
	DA = m.G1
	if DA == 0 {
		goto eS
	}
	dG = fn
eT:
	DB = m.G1
	if dG != 0 {
		goto eU
	}
	o7 = 1
eV:
	if o7 != 0 {
		goto eW
	}
	iX = cv
eX:
	DG = m.G1
	if DG == 0 {
		goto eY
	}
	dH = iX
	pb = dG
eZ:
	DL = m.G1
	DM = m.G1
	if DM != 0 {
		goto e0
	}
	fo = base.B2i32(dH != aU)
e1:
	if fo != 0 {
		goto e2
	}
	pc = 1
e3:
	if pc != 0 {
		goto e4
	}
	iY = dH
e5:
	DR = m.G1
	if DR == 0 {
		goto e6
	}
	fp = iY
	fq = fo
e7:
	DV = m.G1
	if base.B2i32(DV == 0)|base.B2i32(ay == 6) != 0 {
		goto e8
	}
e9:
	DX = m.G1
	DY = m.G1
	if DY != 0 {
		goto fa
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	pg = DZ - 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = pg
	D0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(D0)+12))
	dI = ph
	cw = pg
	pi = base.B2i32(ph == 0)
fb:
	if pi != 0 {
		goto fc
	}
	pj = 1
fd:
	if pj == 0 {
		i7 = dI
		i8 = n
		goto H
	}
	D1 = m.G1
	if base.B2i32(D1 == 0)|base.B2i32(ay == 7) != 0 {
		goto fe
	}
ff:
	EQ = m.G1
	if EQ == 0 {
		goto fg
	}
	i6 = dI
	fu = n
fh:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(ay == 8) != 0 {
		goto fi
	}
fj:
	i7 = i6
	i8 = fu
H:
	EU = m.G1
	if EU == 0 {
		goto fk
	}
	fv = i7
	fw = i8
fl:
	EW = m.G1
	if fv != 0 {
		goto fm
	}
	pD = 1
fn:
	if pD != 0 {
		goto fo
	}
	i9 = fw
fp:
	E1 = m.G1
	if E1 == 0 {
		goto fq
	}
	pH = fv
fr:
	pI = pH
	pJ = i9
	pK = j
	pL = cw
fs:
	E4 = m.G1
	if E4 == 0 {
		goto ft
	}
	fx = pI
	ja = pJ
	pM = pK
	jb = aU
	jc = pL
fu:
	E5 = m.G1
	if E5 == 0 {
		goto fv
	}
	fy = pM
fw:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(ay == 10) != 0 {
		goto fx
	}
fy:
	E9 = m.G1
	if E9 == 0 {
		goto fz
	}
	pN = fx
	pO = ja
	pP = fy
	pQ = jb
	pR = jc
fA:
	Fa = m.G1
	if Fa == 0 {
		goto fB
	}
	jd = pP
fC:
	Fc = m.G1
	if base.B2i32(Fc == 0)|base.B2i32(ay == 11) != 0 {
		goto fD
	}
fE:
	Fe = m.G1
	if Fe == 0 {
		goto fF
	}
I:
	Fo = m.G1
	if Fo == 1 {
		r = c
		s = o
		t = F
		u = g
		v = e8
		w = e9
		x = i
		y = l
		z = 7
		goto a
	}
	goto bX
er:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 24
	AV = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(AV)))
	AW = *(*int32)(unsafe.Add(a, uint32(cs)))
	AX = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	AY = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	AZ = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	A0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	dx = A1
	n = A0
	j = AW
	or = AZ
	os = AX
	ot = AY
	goto es
d:
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = aI
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj + 4
	Fk = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aF
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(cB)+20)) = aG
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn + 24
	goto I
et:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 4
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	ay = A8
	goto eu
ev:
	Ba = m.G0
	iG = Ba - 32
	m.G0 = iG
	*(*int32)(unsafe.Add(a, uint32(iG)+28)) = dx
	ou = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+41)))
	bj = base.B2i32(Bb != 1)
	dy = ou
	H = iG
	goto ew
ex:
	if bj != 0 {
		oL = dx
		iL = dy
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dx
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+40)))
	if Bd != 0 {
		goto fG
	}
	ov = 0
fH:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if ow&-3 != 0 {
		goto fI
	}
	ox = 2
fJ:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ox
	Be = *(*int32)(unsafe.Add(a, _consts[8]))
	fb = Be
	ct = H + 12
	goto ey
fG:
	ov = 6
	goto fH
fI:
	ox = ow
	goto fJ
ez:
	oz = 2
	Bg = m.G1
	if Bg == oz {
		goto fK
	}
	fd = fb
	iH = 3
	iI = ct
	iJ = oz
fL:
	Bp = m.G1
	Bq = m.G1
	if Bq == 2 {
		goto fM
	}
	oA = 0
fN:
	if base.B2i32(Bp == 0)|base.B2i32(oA == 0) != 0 {
		goto fO
	}
	oC = fd
fP:
	Bz = m.G1
	if Bz == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	BJ = m.G1
	if BJ == 1 {
		aD = fb
		aE = n
		aF = j
		aG = bj
		aH = ct
		aI = 0
		goto d
	}
	cu = oD
	goto eA
fK:
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj - 16
	Bk = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bl = *(*int32)(unsafe.Add(a, uint32(fc)))
	Bm = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	Bn = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	Bo = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = Bl
	iH = Bm
	iI = Bn
	iJ = Bo
	goto fL
fR:
	BA = m.G2
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = oB
	BC = m.G2
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BE + 4
	BF = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = iH
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = iJ
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI + 16
	oD = 0
	goto J
fM:
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt - 4
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	oA = Bw
	goto fN
fO:
	oB = 0
	m.StepsLeft = b - 1
	Bx = Fn6414(m, fd, iH, iI, iJ, oB)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		goto fR
	}
	oC = Bx
	goto fP
fQ:
	oD = oC
	goto J
eB:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = cu
	goto eC
eD:
	BM = m.G1
	if BM == 2 {
		goto fS
	}
	bz = cu
	dz = 8
fT:
	BT = m.G1
	if BT == 2 {
		goto fU
	}
	iK = 0
fV:
	B0 = m.G1
	B1 = m.G1
	if B1 != 0 {
		goto fW
	}
	oF = base.B2i32(dz == 12)
fX:
	if B0|oF == 0 {
		goto fY
	}
	B3 = m.G1
	oG = 0
	if base.B2i32(B3 == oG)|base.B2i32(iK == oG) != 0 {
		goto fZ
	}
f0:
	B5 = m.G1
	if B5 == 0 {
		goto f1
	}
K:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(iK == 1) != 0 {
		goto f2
	}
f3:
	B8 = m.G1
	if B8 == 0 {
		goto f4
	}
L:
	oK = 1
	Ci = m.G1
	if Ci == oK {
		aD = cu
		aE = n
		aF = j
		aG = bj
		aH = ct
		aI = oK
		goto d
	}
	goto eE
fS:
	BN = m.G2
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = BP - 8
	BQ = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(BQ)))
	BR = *(*int32)(unsafe.Add(a, uint32(oE)))
	BS = *(*int32)(unsafe.Add(a, uint32(oE)+4))
	bz = BR
	dz = BS
	goto fT
M:
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = oI
	Cb = m.G2
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cd + 4
	Ce = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = bz
	*(*int32)(unsafe.Add(a, uint32(oJ)+4)) = dz
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch + 8
	goto L
fU:
	BU = m.G2
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BW - 4
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	iK = BZ
	goto fV
fW:
	oF = 0
	goto fX
fY:
	if bz == 0 {
		goto N
	}
	if bz&3 != 0 {
		goto N
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	dA = B2 & 31
l:
	if dA != dz {
		goto K
	}
	goto L
N:
	switch base.I32_rotl(bz, int32(31)) {
	case 0:
		dA = 19
		goto l
	case 1:
		goto f5
	default:
	case 3:
		goto f6
	case 5:
		goto K
	}
	dA = bz&1 | 20
	goto l
f6:
	dA = 18
	goto l
f5:
	dA = 17
	goto l
fZ:
	m.StepsLeft = b - 1
	Fn4010(m, 16858057, 428, 16875169, 16936731)
	a = m.M
	b = m.StepsLeft
	B4 = m.G1
	if B4 == 1 {
		oI = 0
		goto M
	}
	goto f0
f1:
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	m.StepsLeft = b - 1
	Fn3989(m, bz, dz)
	a = m.M
	b = m.StepsLeft
	oH = 1
	B7 = m.G1
	if B7 == oH {
		oI = oH
		goto M
	}
	goto f3
f4:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	ff = *(*int32)(unsafe.Add(a, uint32(iL)+44))
	Cl = base.B2i32(ff == 0)
	if ff == 0 {
		iQ = ff
		iR = Cl
		goto G
	}
	fg = ff
	dB = H + 28
	goto eH
eI:
	oM = 2
	Cn = m.G1
	if Cn == oM {
		goto f7
	}
	fi = fg
	iM = 1
	iN = dB
	iO = oM
f8:
	Cw = m.G1
	Cx = m.G1
	if Cx == 2 {
		goto f9
	}
	oN = 0
ga:
	if base.B2i32(Cw == 0)|base.B2i32(oN == 0) != 0 {
		goto gb
	}
	oP = fi
gc:
	CG = m.G1
	if CG == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	CQ = m.G1
	if CQ == 1 {
		aD = fg
		aE = n
		aF = j
		aG = bj
		aH = dB
		aI = 2
		goto d
	}
	dC = oQ
	goto eJ
f7:
	Co = m.G2
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	*(*int32)(unsafe.Add(a, uint32(Co))) = Cq - 16
	Cr = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(Cr)))
	Cs = *(*int32)(unsafe.Add(a, uint32(fh)))
	Ct = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	Cu = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	Cv = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fi = Cs
	iM = Ct
	iN = Cu
	iO = Cv
	goto f8
ge:
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = oO
	CJ = m.G2
	CK = m.G2
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = CL + 4
	CM = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(CM)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = iO
	CN = m.G2
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CN))) = CP + 16
	oQ = 0
	goto O
f9:
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA - 4
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	oN = CD
	goto ga
gb:
	oO = 0
	m.StepsLeft = b - 1
	CE = Fn6414(m, fi, iM, iN, iO, oO)
	a = m.M
	b = m.StepsLeft
	CF = m.G1
	if CF == 1 {
		goto ge
	}
	oP = CE
	goto gc
gd:
	oQ = oP
	goto O
eK:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dC
	goto eL
eM:
	CT = m.G1
	if CT == 2 {
		goto gf
	}
	bA = dC
	dD = 8
gg:
	C0 = m.G1
	if C0 == 2 {
		goto gh
	}
	iP = 0
gi:
	C7 = m.G1
	C8 = m.G1
	if C8 != 0 {
		goto gj
	}
	oS = base.B2i32(dD == 12)
gk:
	if C7|oS == 0 {
		goto gl
	}
	Da = m.G1
	oT = 0
	if base.B2i32(Da == oT)|base.B2i32(iP == oT) != 0 {
		goto gm
	}
gn:
	Dc = m.G1
	if Dc == 0 {
		goto gp
	}
P:
	Dd = m.G1
	if base.B2i32(Dd == 0)|base.B2i32(iP == 1) != 0 {
		goto gq
	}
gr:
	Df = m.G1
	if Df == 0 {
		goto gs
	}
Q:
	Dp = m.G1
	if Dp == 1 {
		aD = dC
		aE = n
		aF = j
		aG = bj
		aH = dB
		aI = 3
		goto d
	}
	goto eN
gf:
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW - 8
	CX = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(CX)))
	CY = *(*int32)(unsafe.Add(a, uint32(oR)))
	CZ = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	bA = CY
	dD = CZ
	goto gg
R:
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = oV
	Di = m.G2
	Dj = m.G2
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	*(*int32)(unsafe.Add(a, uint32(Di))) = Dk + 4
	Dl = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(Dl)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = bA
	*(*int32)(unsafe.Add(a, uint32(oW)+4)) = dD
	Dm = m.G2
	Dn = m.G2
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	*(*int32)(unsafe.Add(a, uint32(Dm))) = Do + 8
	goto Q
gh:
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 - 4
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	iP = C6
	goto gi
gj:
	oS = 0
	goto gk
gl:
	if bA == 0 {
		goto S
	}
	if bA&3 != 0 {
		goto S
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	dE = C9 & 31
m:
	if dE != dD {
		goto P
	}
	goto Q
S:
	switch base.I32_rotl(bA, int32(31)) {
	case 0:
		dE = 19
		goto m
	case 1:
		goto gt
	default:
	case 3:
		goto gu
	case 5:
		goto P
	}
	dE = bA&1 | 20
	goto m
gu:
	dE = 18
	goto m
gt:
	dE = 17
	goto m
gm:
	m.StepsLeft = b - 1
	Fn4010(m, 16858057, 428, 16875169, 16936731)
	a = m.M
	b = m.StepsLeft
	Db = m.G1
	if Db == 1 {
		oV = 0
		goto R
	}
	goto gn
gp:
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	m.StepsLeft = b - 1
	Fn3989(m, bA, dD)
	a = m.M
	b = m.StepsLeft
	oU = 1
	De = m.G1
	if De == oU {
		oV = oU
		goto R
	}
	goto gr
gs:
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	oX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+24))
	dF = oX
	fk = base.B2i32(uint32(Ds-1) < uint32(oX))
	goto eP
eQ:
	if fk != 0 {
		fx = dF
		ja = n
		pM = j
		jb = bj
		jc = fk
		goto fu
	}
	iS = H + 12
	if uint32(n) < uint32(iS) {
		goto gv
	}
	fl = n - iS
gw:
	Du = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(Du+4096) < uint32(fl) {
		goto gx
	}
	o3 = dF
gy:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = o3 + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	if o5&32768 == 0 {
		goto gz
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(o4+28)))
	o6 = Dx
gA:
	Dy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Dz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cv = Dz
	aU = Dy
	fn = o6
	goto eR
gv:
	fl = iS - n
	goto gw
gx:
	Dv = m.G0
	iT = Dv - 16
	m.G0 = iT
	fm = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(iT)+12)) = fm
	oY = fm + 104
	m.StepsLeft = b - 1
	Fn8084(m, oY)
	a = m.M
	b = m.StepsLeft
	iU = *(*int32)(unsafe.Add(a, uint32(oY)))
	iV = *(*int32)(unsafe.Add(a, uint32(fm+100)))
	if uint32(iU) < uint32(iV) {
		goto gB
	}
	oZ = (iU-iV)>>2 + 1
gC:
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(fm+108)))
	o2 = int32(uint32(o1) >> 2)
	if o2 == o0 {
		iW = o0
		goto T
	}
	if uint32(o1) < 8196 {
		iW = 1
		goto T
	}
	iW = base.B2i32(uint32(o2-2048) < uint32(oZ))
T:
	m.G0 = iT + 16
	if iW != 0 {
		pN = dF
		pO = n
		pP = j
		pQ = bj
		pR = fl
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = fl
	Dw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o3 = Dw
	goto gy
gB:
	oZ = (iV - iU) >> 2
	goto gC
gz:
	o6 = int32(uint32(o5)>>16) & 15
	goto gA
eS:
	if fn != 0 {
		dH = cv
		pb = fn
		goto eZ
	}
	dG = base.B2i32(1 < uint32(aU-cv))
	goto eT
eU:
	o7 = DB
	goto eV
eW:
	DC = m.G1
	if base.B2i32(DC == 0)|base.B2i32(ay == 4) != 0 {
		goto gD
	}
gE:
	DE = m.G1
	if DE != 0 {
		goto gF
	}
	DF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o8 = DF
gG:
	iX = o8
	goto eX
gD:
	m.StepsLeft = b - 1
	Fn186(m, j, 2)
	a = m.M
	b = m.StepsLeft
	DD = m.G1
	if DD == 1 {
		aD = cv
		aE = n
		aF = j
		aG = aU
		aH = dG
		aI = 4
		goto d
	}
	goto gE
gF:
	o8 = cv
	goto gG
eY:
	DH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	DI = 32123
	*(*uint16)(unsafe.Add(a, uint32(DH+iX))) = uint16(DI)
	DJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o9 = DJ + 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o9
	DK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	pa = DK - 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = pa
	pI = o9
	pJ = n
	pK = pa
	pL = dG
	goto fs
e0:
	fo = pb
	goto e1
e2:
	pc = DL
	goto e3
e4:
	DN = m.G1
	if base.B2i32(DN == 0)|base.B2i32(ay == 5) != 0 {
		goto gH
	}
gI:
	DP = m.G1
	if DP != 0 {
		goto gJ
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pe = DQ
gK:
	iY = pe
	goto e5
gH:
	pd = 1
	m.StepsLeft = b - 1
	Fn186(m, j, pd)
	a = m.M
	b = m.StepsLeft
	DO = m.G1
	if DO == pd {
		aD = dH
		aE = n
		aF = j
		aG = aU
		aH = fo
		aI = 5
		goto d
	}
	goto gI
gJ:
	pe = dH
	goto gK
e6:
	DS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	DT = 123
	*(*uint8)(unsafe.Add(a, uint32(DS+iY))) = uint8(DT)
	DU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = DU + 1
	*(*int64)(unsafe.Add(a, uint32(H)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	pf = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = pf
	fp = pf
	fq = H + 12
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn4727(m, fp, 137, fq)
	a = m.M
	b = m.StepsLeft
	DW = m.G1
	if DW == 1 {
		aD = fp
		aE = n
		aF = j
		aG = aU
		aH = fq
		aI = 6
		goto d
	}
	goto e9
fa:
	dI = fp
	cw = fq
	pi = aU
	goto fb
fc:
	pj = DX
	goto fd
fe:
	dJ = 0
	D2 = m.G1
	if D2 == 2 {
		goto gL
	}
	a6 = j
	cy = dI
	iZ = dJ
	pk = dJ
	pl = dJ
	i0 = dJ
gM:
	Ed = m.G1
	if Ed == 2 {
		goto gN
	}
	i1 = dJ
gO:
	Ek = m.G1
	if Ek == 0 {
		goto gP
	}
	cz = pk
	fr = pl
gQ:
	En = m.G1
	if fr != 0 {
		goto gR
	}
	pm = 1
gS:
	if pm != 0 {
		goto gT
	}
	dK = cy
gU:
	Es = m.G1
	if Es == 0 {
		goto gV
	}
	bT = dK
	i4 = iZ
	i5 = fr
gW:
	Ev = m.G1
	Ew = m.G1
	if Ew != 0 {
		goto gX
	}
	if i4 != 0 {
		goto U
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fs = pr
	ps = base.B2i32(uint32(bT) <= uint32(Ex-pr))
gY:
	if ps != 0 {
		goto gZ
	}
	pt = 1
g0:
	if pt != 0 {
		goto g1
	}
	pw = fs
g2:
	EC = m.G1
	if EC == 0 {
		goto g3
	}
U:
	EF = m.G1
	if EF == 0 {
		goto g4
	}
V:
	EP = m.G1
	if EP == 1 {
		aD = dI
		aE = n
		aF = j
		aG = aU
		aH = cw
		aI = 7
		goto d
	}
	goto ff
gL:
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 - 24
	D6 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(D6)))
	D7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	D8 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	D9 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	Ea = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	Eb = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	Ec = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	a6 = D7
	cy = Ec
	iZ = D8
	pk = D9
	pl = Ea
	i0 = Eb
	goto gM
W:
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = pA
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 4
	EL = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a6
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = px
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = py
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = pz
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = i0
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 24
	goto V
gN:
	Ee = m.G2
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = Eg - 4
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	i1 = Ej
	goto gO
gP:
	El = m.G0
	i2 = El - 16
	m.G0 = i2
	*(*int32)(unsafe.Add(a, uint32(i2)+12)) = cy
	Em = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	cz = i2
	fr = base.B2i32(Em == 0)
	goto gQ
gR:
	pm = En
	goto gS
gT:
	Eo = m.G1
	pn = 0
	if base.B2i32(Eo == pn)|base.B2i32(i1 == pn) != 0 {
		goto g5
	}
	i3 = cy
g6:
	Er = m.G1
	if Er == 0 {
		goto g7
	}
g8:
	dK = i3
	goto gU
g5:
	m.StepsLeft = b - 1
	Ep = Fn7565(m, cy)
	a = m.M
	b = m.StepsLeft
	Eq = m.G1
	if Eq == 1 {
		px = cy
		py = iZ
		pz = fr
		pA = 0
		goto W
	}
	i3 = Ep
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = i3
	goto g8
gV:
	po = dK + 16
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+1)))
	if Et&32 != 0 {
		goto g9
	}
	pp = po
ha:
	pq = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bT = pq
	i4 = base.B2i32(pq == 0)
	i5 = pp
	goto gW
g9:
	Eu = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = Eu
	goto ha
gX:
	fs = i4
	ps = i0
	goto gY
gZ:
	pt = Ev
	goto g0
g1:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(i1 == 1) != 0 {
		goto hb
	}
hc:
	EA = m.G1
	if EA != 0 {
		goto hd
	}
	EB = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	pv = EB
he:
	pw = pv
	goto g2
hb:
	m.StepsLeft = b - 1
	Fn186(m, a6, bT)
	a = m.M
	b = m.StepsLeft
	pu = 1
	Ez = m.G1
	if Ez == pu {
		px = bT
		py = fs
		pz = i5
		pA = pu
		goto W
	}
	goto hc
hd:
	pv = fs
	goto he
g3:
	if bT != 0 {
		goto hf
	}
hg:
	EE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = EE + bT
	goto U
hf:
	ED = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	base.MemoryCopy(m, ED+pw, i5, bT)
	goto hg
g4:
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cz + 12
	m.G0 = cz + 16
	goto V
fg:
	ER = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ER)))
	pB = base.B2i32(ft == 0)
	if ft == 0 {
		i7 = pB
		i8 = ft
		goto H
	}
	i6 = pB
	fu = ft
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn195(m, j, fu, cw)
	a = m.M
	b = m.StepsLeft
	ET = m.G1
	if ET == 1 {
		aD = i6
		aE = fu
		aF = j
		aG = aU
		aH = cw
		aI = 8
		goto d
	}
	goto fj
fk:
	pC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	EV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fv = base.B2i32(pC != EV)
	fw = pC
	goto fl
fm:
	pD = EW
	goto fn
fo:
	EX = m.G1
	if base.B2i32(EX == 0)|base.B2i32(ay == 9) != 0 {
		goto hh
	}
hi:
	EZ = m.G1
	if EZ != 0 {
		goto hj
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pF = E0
hk:
	i9 = pF
	goto fp
hh:
	pE = 1
	m.StepsLeft = b - 1
	Fn186(m, j, pE)
	a = m.M
	b = m.StepsLeft
	EY = m.G1
	if EY == pE {
		aD = fv
		aE = fw
		aF = j
		aG = aU
		aH = cw
		aI = 9
		goto d
	}
	goto hi
hj:
	pF = fw
	goto hk
fq:
	pG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E2 = 125
	*(*uint8)(unsafe.Add(a, uint32(pG+i9))) = uint8(E2)
	E3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E3 + 1
	pH = pG
	goto fr
ft:
	m.G0 = H + 32
	goto I
fv:
	*(*int32)(unsafe.Add(a, uint32(H))) = fx + 1
	E6 = *(*int32)(unsafe.Add(a, _consts[10]))
	fy = E6
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn3986(m, fy, 16937516, H)
	a = m.M
	b = m.StepsLeft
	E8 = m.G1
	if E8 == 1 {
		aD = fx
		aE = ja
		aF = fy
		aG = jb
		aH = jc
		aI = 10
		goto d
	}
	goto fy
fz:
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	Fb = *(*int32)(unsafe.Add(a, _consts[11]))
	jd = Fb
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn3986(m, jd, 16833898, 0)
	a = m.M
	b = m.StepsLeft
	Fd = m.G1
	if Fd == 1 {
		aD = pN
		aE = pO
		aF = jd
		aG = pQ
		aH = pR
		aI = 11
		goto d
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	pT = 0
	pU = base.B2i32(g == pT)
	if pU == pT {
		goto hl
	}
	pW = dL
	pX = pU
hm:
	fA = pW
	fB = pX
	goto b0
hl:
	fz = *(*int32)(unsafe.Add(a, _consts[12]))
	pV = base.B2i32(fz != dL)
	if fz != dL {
		a0 = c
		J = o
		a1 = F
		S = g
		bL = pV
		T = k
		bM = fz
		B = i
		bi = l
		goto g
	}
	pW = pV
	pX = fz
	goto hm
b1:
	a7 = 0
	Fs = m.G1
	if Fs == 2 {
		goto hn
	}
	bU = F
	je = a7
	h = o
	pY = a7
	d = c
	pZ = a7
	aV = a7
	jf = a7
	p0 = a7
	fC = a7
	jg = a7
	aW = a7
ho:
	FJ = m.G1
	if FJ == 2 {
		goto hp
	}
	X = a7
hq:
	FQ = m.G1
	if FQ == 0 {
		goto hr
	}
	fD = pY
	cC = pZ
	dM = p0
hs:
	FU = m.G1
	if FU == 0 {
		goto ht
	}
	ji = je
	fF = fD
	fG = jf
	jj = jg
hu:
	FX = m.G1
	if FX == 0 {
		goto hv
	}
	bk = ji
	jp = fF
	cD = fG
	Y = dM
	L = fC
	bB = jj
hw:
	F3 = m.G1
	if F3 == 0 {
		goto hx
	}
	fI = bU
hy:
	F4 = m.G1
	if fI != 0 {
		goto hz
	}
	qg = 1
hA:
	if qg != 0 {
		goto hB
	}
	jq = cD
hC:
	F9 = m.G1
	if F9 == 0 {
		goto hD
	}
	I = fI
	dN = jq
hE:
	Ge = m.G1
	Gf = m.G1
	if Gf != 0 {
		goto hF
	}
	fJ = base.B2i32(bk != dN)
hG:
	if fJ != 0 {
		goto hH
	}
	qj = 1
hI:
	if qj != 0 {
		goto hJ
	}
	js = dN
hK:
	Gk = m.G1
	if Gk == 0 {
		goto hL
	}
	fK = fJ
	fL = js
hM:
	Gp = m.G1
	if fK != 0 {
		goto hN
	}
	qm = 1
hO:
	if qm != 0 {
		goto hP
	}
hQ:
	Hi = m.G1
	if Hi == 0 {
		goto hR
	}
	fP = bk
	az = fK
	dR = fL
	fQ = bB
hS:
	Hn = m.G1
	if Hn == 0 {
		goto hT
	}
	jA = fP
	fS = fQ
hU:
	Ho = m.G1
	if base.B2i32(Ho == 0)|base.B2i32(X == 3) != 0 {
		goto hV
	}
hW:
	fT = jA
	fU = fS
X:
	Hq = m.G1
	if base.B2i32(Hq == 0)|base.B2i32(X == 4) != 0 {
		goto hX
	}
hY:
	Hs = m.G1
	if Hs == 0 {
		goto hZ
	}
	qI = dR
	qJ = fU
h0:
	jB = fT
	qK = aV
	aX = qI
	a9 = qJ
	fV = aW
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ht = m.G1
	if Ht == 0 {
		goto h2
	}
	fX = jB
	bC = qK
	fY = fV
h3:
	Hy = m.G1
	qN = 0
	if fY&base.B2i32(Hy == qN) == qN {
		goto h4
	}
	jC = fX
h5:
	HD = m.G1
	if HD == 0 {
		goto h6
	}
	fZ = jC
	f0 = fY
h7:
	HI = m.G1
	qR = 0
	if f0&base.B2i32(HI == qR) == qR {
		goto h8
	}
h9:
	Iy = m.G1
	if Iy == 0 {
		goto ia
	}
	f3 = fZ
	f4 = f0
ib:
	IA = m.G1
	if IA == 0 {
		goto ic
	}
	f6 = f3
	jK = f4
id:
	IB = m.G1
	if base.B2i32(IB == 0)|base.B2i32(X == 7) != 0 {
		goto ie
	}
ig:
	dU = f6
	dV = jK
Y:
	ID = m.G1
	if base.B2i32(ID == 0)|base.B2i32(X == 8) != 0 {
		goto ih
	}
ii:
	IF = m.G1
	if IF == 0 {
		goto ij
	}
	jL = I
	jM = dU
	jN = az
	jO = bC
	jP = aX
	jQ = Y
	jR = L
	jS = a9
	jT = dV
ik:
	IG = m.G1
	if IG == 0 {
		goto il
	}
	f7 = d
im:
	II = m.G1
	if base.B2i32(II == 0)|base.B2i32(X == 9) != 0 {
		goto in
	}
io:
	IK = m.G1
	if IK == 0 {
		goto ip
	}
	jU = jL
	jV = jM
	jW = jN
	rc = f7
	jX = jO
	jY = jP
	f8 = jQ
	jZ = jR
	j0 = jS
	j1 = jT
iq:
	IL = m.G1
	if IL == 0 {
		goto ir
	}
	f9 = rc
is:
	IN = m.G1
	if base.B2i32(IN == 0)|base.B2i32(X == 10) != 0 {
		goto it
	}
iu:
	IP = m.G1
	if IP == 0 {
		goto iv
	}
	dW = jU
	bX = jV
	bY = jW
	Q = f9
	bZ = jX
	dX = jY
	bl = f8
	b0 = jZ
	b1 = j0
	b2 = j1
n:
	IQ = m.G1
	if IQ == 0 {
		goto iw
	}
	dY = dW
	dZ = dX
ix:
	IS = m.G1
	if dY != 0 {
		goto iy
	}
	re = 1
iz:
	if re == 0 {
		ge = dY
		ka = h
		goto Z
	}
	IT = m.G1
	if base.B2i32(IT == 0)|base.B2i32(X == 11) != 0 {
		goto iA
	}
iB:
	JI = m.G1
	if JI == 0 {
		goto iC
	}
	j9 = dY
	gd = h
iD:
	JK = m.G1
	if base.B2i32(JK == 0)|base.B2i32(X == 12) != 0 {
		goto iE
	}
iF:
	ge = j9
	ka = gd
Z:
	JM = m.G1
	JN = m.G1
	if JN != 0 {
		goto iG
	}
	rx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gf = rx
	ry = base.B2i32(rx != JO)
iH:
	if ry != 0 {
		goto iI
	}
	rz = 1
iJ:
	if rz != 0 {
		goto iK
	}
	rC = gf
iL:
	JT = m.G1
	if JT == 0 {
		goto iM
	}
aa:
	JX = m.G1
	if JX == 0 {
		goto iN
	}
ab:
	J7 = m.G1
	if J7 == 1 {
		r = c
		s = o
		t = F
		u = g
		v = fA
		w = fB
		x = i
		y = l
		z = 8
		goto a
	}
	goto b2
hn:
	Ft = m.G2
	Fu = m.G2
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	*(*int32)(unsafe.Add(a, uint32(Ft))) = Fv - 48
	Fw = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fy = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	FA = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	FB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	FC = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	FD = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	FE = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	FF = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	FG = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	FH = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	FI = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	bU = Fz
	je = FB
	h = Fy
	pY = FC
	d = Fx
	pZ = FF
	aV = FH
	jf = FA
	p0 = FG
	fC = FI
	jg = FD
	aW = FE
	goto ho
b:
	JY = m.G2
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)))
	*(*int32)(unsafe.Add(a, uint32(JZ))) = al
	J0 = m.G2
	J1 = m.G2
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
	*(*int32)(unsafe.Add(a, uint32(J0))) = J2 + 4
	J3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(aK)+32)) = cC
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(aK)+44)) = ai
	J4 = m.G2
	J5 = m.G2
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)))
	*(*int32)(unsafe.Add(a, uint32(J4))) = J6 + 48
	goto ab
hp:
	FK = m.G2
	FL = m.G2
	FM = *(*int32)(unsafe.Add(a, uint32(FL)))
	*(*int32)(unsafe.Add(a, uint32(FK))) = FM - 4
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	X = FP
	goto hq
hr:
	FR = m.G0
	p1 = FR - 16
	m.G0 = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	FS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+24))
	fD = base.B2i32(uint32(FT-1) < uint32(p2))
	cC = p1
	dM = p2
	goto hs
ht:
	if fD != 0 {
		jU = bU
		jV = je
		jW = fD
		rc = d
		jX = aV
		jY = jf
		f8 = dM
		jZ = fC
		j0 = jg
		j1 = aW
		goto iq
	}
	fE = cC + 15
	p3 = h - fE
	FV = base.B2i32(uint32(h) < uint32(fE))
	if uint32(h) < uint32(fE) {
		goto iO
	}
	jh = p3
iP:
	FW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ji = p3
	fF = base.B2i32(uint32(jh) <= uint32(FW+4096))
	fG = jh
	jj = FV
	goto hu
iO:
	jh = fE - h
	goto iP
hv:
	if fF == 0 {
		goto iQ
	}
	jo = dM
iR:
	p9 = jo + 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(bU)))
	qb = 0
	qc = base.B2i32(qa&8192 == qb)
	if qc == qb {
		goto iS
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	qe = qc
	qf = F0
iT:
	F1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = F2
	jp = qe
	cD = F1
	Y = jo
	L = p9
	bB = qf
	goto hw
iQ:
	FY = m.G0
	jk = FY - 16
	m.G0 = jk
	fH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(jk)+12)) = fH
	p4 = fH + 104
	m.StepsLeft = b - 1
	Fn8084(m, p4)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(p4)))
	jm = *(*int32)(unsafe.Add(a, uint32(fH+100)))
	if uint32(jl) < uint32(jm) {
		goto iU
	}
	p5 = (jl-jm)>>2 + 1
iV:
	p6 = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(fH+108)))
	p8 = int32(uint32(p7) >> 2)
	if p8 == p6 {
		jn = p6
		goto ac
	}
	if uint32(p7) < 8196 {
		jn = 1
		goto ac
	}
	jn = base.B2i32(uint32(p8-2048) < uint32(p5))
ac:
	m.G0 = jk + 16
	if jn != 0 {
		jL = bU
		jM = ji
		jN = fF
		jO = aV
		jP = fG
		jQ = dM
		jR = fC
		jS = jj
		jT = aW
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fG
	FZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jo = FZ
	goto iR
iU:
	p5 = (jm - jl) >> 2
	goto iV
iS:
	qd = int32(uint32(qa) >> 15)
	qe = qd
	qf = qd & 127
	goto iT
hx:
	if bB != 0 {
		I = bU
		dN = cD
		goto hE
	}
	fI = base.B2i32(1 < uint32(bk-cD))
	goto hy
hz:
	qg = F4
	goto hA
hB:
	F5 = m.G1
	qh = 0
	if base.B2i32(F5 == qh)|base.B2i32(X == qh) != 0 {
		goto iW
	}
iX:
	F7 = m.G1
	if F7 != 0 {
		goto iY
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qi = F8
iZ:
	jq = qi
	goto hC
iW:
	m.StepsLeft = b - 1
	Fn186(m, d, 2)
	a = m.M
	b = m.StepsLeft
	F6 = m.G1
	if F6 == 1 {
		aa = fI
		ab = bk
		ac = h
		ad = jp
		ae = d
		af = aV
		ag = cD
		ah = Y
		ai = L
		aj = bB
		ak = aW
		al = 0
		goto b
	}
	goto iX
iY:
	qi = cD
	goto iZ
hD:
	Ga = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Gb = 23899
	*(*uint16)(unsafe.Add(a, uint32(jq+Ga))) = uint16(Gb)
	Gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Gc + 2
	Gd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Gd - 1
	goto aa
hF:
	fJ = jp
	goto hG
hH:
	qj = Ge
	goto hI
hJ:
	Gg = m.G1
	if base.B2i32(Gg == 0)|base.B2i32(X == 1) != 0 {
		goto i0
	}
i1:
	Gi = m.G1
	if Gi != 0 {
		goto i2
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qk = Gj
i3:
	js = qk
	goto hK
i0:
	jr = 1
	m.StepsLeft = b - 1
	Fn186(m, d, jr)
	a = m.M
	b = m.StepsLeft
	Gh = m.G1
	if Gh == jr {
		aa = I
		ab = bk
		ac = h
		ad = fJ
		ae = d
		af = aV
		ag = dN
		ah = Y
		ai = L
		aj = bB
		ak = aW
		al = jr
		goto b
	}
	goto i1
i2:
	qk = dN
	goto i3
hL:
	Gl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Gm = 91
	*(*uint8)(unsafe.Add(a, uint32(js+Gl))) = uint8(Gm)
	Gn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Gn + 1
	Go = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(Go)+16))
	fK = base.B2i32(ql == 0)
	fL = ql
	goto hM
hN:
	qm = Gp
	goto hO
hP:
	Gq = m.G1
	if base.B2i32(Gq == 0)|base.B2i32(X == 2) != 0 {
		goto i4
	}
i5:
	goto hQ
i4:
	dO = 0
	Gr = m.G1
	if Gr == 2 {
		goto i6
	}
	a8 = d
	cF = fL
	jt = dO
	qn = dO
	qo = dO
	ju = dO
i7:
	GC = m.G1
	if GC == 2 {
		goto i8
	}
	jv = dO
i9:
	GJ = m.G1
	if GJ == 0 {
		goto ja
	}
	cG = qn
	fM = qo
jb:
	GM = m.G1
	if fM != 0 {
		goto jc
	}
	qp = 1
jd:
	if qp != 0 {
		goto je
	}
	dP = cF
jf:
	GR = m.G1
	if GR == 0 {
		goto jg
	}
	bV = dP
	jy = jt
	jz = fM
jh:
	GU = m.G1
	GV = m.G1
	if GV != 0 {
		goto ji
	}
	if jy != 0 {
		goto ad
	}
	GW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	fN = qu
	qv = base.B2i32(uint32(bV) <= uint32(GW-qu))
jj:
	if qv != 0 {
		goto jk
	}
	qw = 1
jl:
	if qw != 0 {
		goto jm
	}
	qz = fN
jn:
	G4 = m.G1
	if G4 == 0 {
		goto jo
	}
ad:
	G7 = m.G1
	if G7 == 0 {
		goto jp
	}
ae:
	Hh = m.G1
	if Hh == 1 {
		aa = I
		ab = bk
		ac = h
		ad = fK
		ae = d
		af = aV
		ag = fL
		ah = Y
		ai = L
		aj = bB
		ak = aW
		al = 2
		goto b
	}
	goto i5
i6:
	Gs = m.G2
	Gt = m.G2
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(Gs))) = Gu - 24
	Gv = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(Gv)))
	Gw = *(*int32)(unsafe.Add(a, uint32(cE)))
	Gx = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	Gy = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Gz = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	GA = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	GB = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	a8 = Gw
	cF = GB
	jt = Gx
	qn = Gy
	qo = Gz
	ju = GA
	goto i7
af:
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = qD
	Ha = m.G2
	Hb = m.G2
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(Ha))) = Hc + 4
	Hd = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(Hd)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a8
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = qA
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = qB
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = qC
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = ju
	He = m.G2
	Hf = m.G2
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	*(*int32)(unsafe.Add(a, uint32(He))) = Hg + 24
	goto ae
i8:
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF - 4
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	jv = GI
	goto i9
ja:
	GK = m.G0
	jw = GK - 16
	m.G0 = jw
	*(*int32)(unsafe.Add(a, uint32(jw)+12)) = cF
	GL = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	cG = jw
	fM = base.B2i32(GL == 0)
	goto jb
jc:
	qp = GM
	goto jd
je:
	GN = m.G1
	qq = 0
	if base.B2i32(GN == qq)|base.B2i32(jv == qq) != 0 {
		goto jq
	}
	jx = cF
jr:
	GQ = m.G1
	if GQ == 0 {
		goto js
	}
jt:
	dP = jx
	goto jf
jq:
	m.StepsLeft = b - 1
	GO = Fn7565(m, cF)
	a = m.M
	b = m.StepsLeft
	GP = m.G1
	if GP == 1 {
		qA = cF
		qB = jt
		qC = fM
		qD = 0
		goto af
	}
	jx = GO
	goto jr
js:
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = jx
	goto jt
jg:
	qr = dP + 16
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+1)))
	if GS&32 != 0 {
		goto ju
	}
	qs = qr
jv:
	qt = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bV = qt
	jy = base.B2i32(qt == 0)
	jz = qs
	goto jh
ju:
	GT = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = GT
	goto jv
ji:
	fN = jy
	qv = ju
	goto jj
jk:
	qw = GU
	goto jl
jm:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(jv == 1) != 0 {
		goto jw
	}
jx:
	GZ = m.G1
	if GZ != 0 {
		goto jy
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qy = G3
jz:
	qz = qy
	goto jn
jw:
	m.StepsLeft = b - 1
	Fn186(m, a8, bV)
	a = m.M
	b = m.StepsLeft
	qx = 1
	GY = m.G1
	if GY == qx {
		qA = bV
		qB = fN
		qC = jz
		qD = qx
		goto af
	}
	goto jx
jy:
	qy = fN
	goto jz
jo:
	if bV != 0 {
		goto jA
	}
jB:
	G6 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = G6 + bV
	goto ad
jA:
	G5 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	base.MemoryCopy(m, G5+qz, jz, bV)
	goto jB
jp:
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cG + 12
	m.G0 = cG + 16
	goto ae
hR:
	dQ = I + 12
	fO = *(*int32)(unsafe.Add(a, uint32(I)))
	if fO&8192 != 0 {
		goto jC
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if Hj <= 0 {
		dW = I
		bX = bk
		bY = dQ
		Q = d
		bZ = aV
		dX = fO
		bl = Y
		b0 = L
		b1 = bB
		b2 = aW
		goto n
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(I)+20))
	qE = Hk
jD:
	Hl = *(*int32)(unsafe.Add(a, uint32(qE)))
	qF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Hm = *(*int32)(unsafe.Add(a, uint32(qF)+16))
	fP = base.B2i32(Hm == 0)
	az = dQ
	dR = Hl
	fQ = qF
	goto hS
jC:
	if fO&4161536 != 0 {
		qE = dQ
		goto jD
	}
	dW = I
	bX = bk
	bY = dQ
	Q = d
	bZ = aV
	dX = fO
	bl = Y
	b0 = L
	b1 = bB
	b2 = aW
	goto n
hT:
	if fP != 0 {
		fT = fP
		fU = fQ
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	qG = base.B2i32(fR == 0)
	if fR == 0 {
		fT = qG
		fU = fR
		goto X
	}
	jA = qG
	fS = fR
	goto hU
hV:
	m.StepsLeft = b - 1
	Fn195(m, d, fS, L)
	a = m.M
	b = m.StepsLeft
	Hp = m.G1
	if Hp == 1 {
		aa = I
		ab = jA
		ac = h
		ad = az
		ae = d
		af = aV
		ag = dR
		ah = Y
		ai = L
		aj = fS
		ak = aW
		al = 3
		goto b
	}
	goto hW
hX:
	qH = 1
	m.StepsLeft = b - 1
	Fn185(m, d, h, dR, qH)
	a = m.M
	b = m.StepsLeft
	Hr = m.G1
	if Hr == qH {
		aa = I
		ab = fT
		ac = h
		ad = az
		ae = d
		af = aV
		ag = dR
		ah = Y
		ai = L
		aj = fU
		ak = aW
		al = 4
		goto b
	}
	goto hY
hZ:
	qI = 1
	qJ = 4
	goto h0
h2:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if fW&8192 == 0 {
		goto jE
	}
	if uint32(int32(uint32(fW)>>15)&127) <= uint32(aX) {
		dW = I
		bX = az
		bY = az
		Q = d
		bZ = fW
		dX = aX
		bl = Y
		b0 = L
		b1 = a9
		b2 = fV
		goto n
	}
	qL = az
jF:
	Hw = *(*int32)(unsafe.Add(a, uint32(qL+a9)))
	qM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Hx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fX = qM
	bC = Hw
	fY = base.B2i32(qM != Hx)
	goto h3
jE:
	Hu = *(*int32)(unsafe.Add(a, uint32(az)))
	if Hu <= aX {
		dW = I
		bX = jB
		bY = az
		Q = d
		bZ = fW
		dX = aX
		bl = Y
		b0 = L
		b1 = a9
		b2 = fV
		goto n
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(I)+20))
	qL = Hv
	goto jF
h4:
	Hz = m.G1
	if base.B2i32(Hz == 0)|base.B2i32(X == 5) != 0 {
		goto jG
	}
jH:
	HB = m.G1
	if HB != 0 {
		goto jI
	}
	HC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qP = HC
jJ:
	jC = qP
	goto h5
jG:
	qO = 1
	m.StepsLeft = b - 1
	Fn186(m, d, qO)
	a = m.M
	b = m.StepsLeft
	HA = m.G1
	if HA == qO {
		aa = I
		ab = fX
		ac = h
		ad = az
		ae = d
		af = bC
		ag = aX
		ah = Y
		ai = L
		aj = a9
		ak = fY
		al = 5
		goto b
	}
	goto jH
jI:
	qP = fX
	goto jJ
h6:
	HE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	HF = 44
	*(*uint8)(unsafe.Add(a, uint32(HE+jC))) = uint8(HF)
	HG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = HG + 1
	HH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	qQ = *(*int32)(unsafe.Add(a, uint32(HH)+16))
	fZ = qQ
	f0 = base.B2i32(qQ == 0)
	goto h7
h8:
	HJ = m.G1
	if base.B2i32(HJ == 0)|base.B2i32(X == 6) != 0 {
		goto jK
	}
jL:
	goto h9
jK:
	dS = 0
	HK = m.G1
	if HK == 2 {
		goto jM
	}
	ba = d
	cJ = fZ
	jD = dS
	qS = dS
	qT = dS
	jE = dS
jN:
	HV = m.G1
	if HV == 2 {
		goto jO
	}
	jF = dS
jP:
	H2 = m.G1
	if H2 == 0 {
		goto jQ
	}
	cK = qS
	f1 = qT
jR:
	H5 = m.G1
	if f1 != 0 {
		goto jS
	}
	qU = 1
jT:
	if qU != 0 {
		goto jU
	}
	dT = cJ
jV:
	Ia = m.G1
	if Ia == 0 {
		goto jW
	}
	bW = dT
	jI = jD
	jJ = f1
jX:
	Id = m.G1
	Ie = m.G1
	if Ie != 0 {
		goto jY
	}
	if jI != 0 {
		goto ag
	}
	If = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	f2 = qZ
	q0 = base.B2i32(uint32(bW) <= uint32(If-qZ))
jZ:
	if q0 != 0 {
		goto j0
	}
	q1 = 1
j1:
	if q1 != 0 {
		goto j2
	}
	q4 = f2
j3:
	Ik = m.G1
	if Ik == 0 {
		goto j4
	}
ag:
	In = m.G1
	if In == 0 {
		goto j5
	}
ah:
	Ix = m.G1
	if Ix == 1 {
		aa = I
		ab = fZ
		ac = h
		ad = az
		ae = d
		af = bC
		ag = aX
		ah = Y
		ai = L
		aj = a9
		ak = f0
		al = 6
		goto b
	}
	goto jL
jM:
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN - 24
	HO = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(HO)))
	HP = *(*int32)(unsafe.Add(a, uint32(cI)))
	HQ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	HR = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	HS = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	HT = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	HU = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	ba = HP
	cJ = HU
	jD = HQ
	qS = HR
	qT = HS
	jE = HT
	goto jN
ai:
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(Ip))) = q8
	Iq = m.G2
	Ir = m.G2
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	*(*int32)(unsafe.Add(a, uint32(Iq))) = Is + 4
	It = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(It)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = q5
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = q6
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = q7
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = jE
	Iu = m.G2
	Iv = m.G2
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	*(*int32)(unsafe.Add(a, uint32(Iu))) = Iw + 24
	goto ah
jO:
	HW = m.G2
	HX = m.G2
	HY = *(*int32)(unsafe.Add(a, uint32(HX)))
	*(*int32)(unsafe.Add(a, uint32(HW))) = HY - 4
	HZ = m.G2
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	jF = H1
	goto jP
jQ:
	H3 = m.G0
	jG = H3 - 16
	m.G0 = jG
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = cJ
	H4 = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	cK = jG
	f1 = base.B2i32(H4 == 0)
	goto jR
jS:
	qU = H5
	goto jT
jU:
	H6 = m.G1
	qV = 0
	if base.B2i32(H6 == qV)|base.B2i32(jF == qV) != 0 {
		goto j6
	}
	jH = cJ
j7:
	H9 = m.G1
	if H9 == 0 {
		goto j8
	}
j9:
	dT = jH
	goto jV
j6:
	m.StepsLeft = b - 1
	H7 = Fn7565(m, cJ)
	a = m.M
	b = m.StepsLeft
	H8 = m.G1
	if H8 == 1 {
		q5 = cJ
		q6 = jD
		q7 = f1
		q8 = 0
		goto ai
	}
	jH = H7
	goto j7
j8:
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = jH
	goto j9
jW:
	qW = dT + 16
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+1)))
	if Ib&32 != 0 {
		goto ka
	}
	qX = qW
kb:
	qY = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bW = qY
	jI = base.B2i32(qY == 0)
	jJ = qX
	goto jX
ka:
	Ic = *(*int32)(unsafe.Add(a, uint32(qW)))
	qX = Ic
	goto kb
jY:
	f2 = jI
	q0 = jE
	goto jZ
j0:
	q1 = Id
	goto j1
j2:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(jF == 1) != 0 {
		goto kc
	}
kd:
	Ii = m.G1
	if Ii != 0 {
		goto ke
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	q3 = Ij
kf:
	q4 = q3
	goto j3
kc:
	m.StepsLeft = b - 1
	Fn186(m, ba, bW)
	a = m.M
	b = m.StepsLeft
	q2 = 1
	Ih = m.G1
	if Ih == q2 {
		q5 = bW
		q6 = f2
		q7 = jJ
		q8 = q2
		goto ai
	}
	goto kd
ke:
	q3 = f2
	goto kf
j4:
	if bW != 0 {
		goto kg
	}
kh:
	Im = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = Im + bW
	goto ag
kg:
	Il = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	base.MemoryCopy(m, Il+q4, jJ, bW)
	goto kh
j5:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cK + 12
	m.G0 = cK + 16
	goto ah
ia:
	q9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Iz = *(*int32)(unsafe.Add(a, uint32(q9)+16))
	f3 = q9
	f4 = base.B2i32(Iz == 0)
	goto ib
ic:
	if f4 != 0 {
		dU = f3
		dV = f4
		goto Y
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ra = base.B2i32(f5 == 0)
	if f5 == 0 {
		dU = f5
		dV = ra
		goto Y
	}
	f6 = f5
	jK = ra
	goto id
ie:
	m.StepsLeft = b - 1
	Fn195(m, d, f6, L)
	a = m.M
	b = m.StepsLeft
	IC = m.G1
	if IC == 1 {
		aa = I
		ab = f6
		ac = h
		ad = az
		ae = d
		af = bC
		ag = aX
		ah = Y
		ai = L
		aj = a9
		ak = jK
		al = 7
		goto b
	}
	goto ig
ih:
	rb = 1
	m.StepsLeft = b - 1
	Fn185(m, d, h, bC, rb)
	a = m.M
	b = m.StepsLeft
	IE = m.G1
	if IE == rb {
		aa = I
		ab = dU
		ac = h
		ad = az
		ae = d
		af = bC
		ag = aX
		ah = Y
		ai = L
		aj = a9
		ak = dV
		al = 8
		goto b
	}
	goto ii
ij:
	jB = dU
	qK = bC
	aX = aX + 1
	a9 = a9 + 4
	fV = dV
	goto h1
il:
	IH = *(*int32)(unsafe.Add(a, _consts[11]))
	f7 = IH
	goto im
in:
	m.StepsLeft = b - 1
	Fn3986(m, f7, 16833898, 0)
	a = m.M
	b = m.StepsLeft
	IJ = m.G1
	if IJ == 1 {
		aa = jL
		ab = jM
		ac = h
		ad = jN
		ae = f7
		af = jO
		ag = jP
		ah = jQ
		ai = jR
		aj = jS
		ak = jT
		al = 9
		goto b
	}
	goto io
ip:
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	*(*int32)(unsafe.Add(a, uint32(cC))) = f8 + 1
	IM = *(*int32)(unsafe.Add(a, _consts[10]))
	f9 = IM
	goto is
it:
	m.StepsLeft = b - 1
	Fn3986(m, f9, 16937516, cC)
	a = m.M
	b = m.StepsLeft
	IO = m.G1
	if IO == 1 {
		aa = jU
		ab = jV
		ac = h
		ad = jW
		ae = f9
		af = jX
		ag = jY
		ah = f8
		ai = jZ
		aj = j0
		ak = j1
		al = 10
		goto b
	}
	goto iu
iv:
	base.Wasm_trap_unreachable()
	for {
	}
iw:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bl
	IR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(IR)+16))
	dY = base.B2i32(rd == 0)
	dZ = rd
	goto ix
iy:
	re = IS
	goto iz
iA:
	d0 = 0
	IU = m.G1
	if IU == 2 {
		goto ki
	}
	bb = Q
	cN = dZ
	j2 = d0
	rf = d0
	rg = d0
	j3 = d0
kj:
	I5 = m.G1
	if I5 == 2 {
		goto kk
	}
	j4 = d0
kl:
	Jc = m.G1
	if Jc == 0 {
		goto km
	}
	cO = rf
	ga = rg
kn:
	Jf = m.G1
	if ga != 0 {
		goto ko
	}
	rh = 1
kp:
	if rh != 0 {
		goto kq
	}
	d1 = cN
kr:
	Jk = m.G1
	if Jk == 0 {
		goto ks
	}
	b3 = d1
	j7 = j2
	j8 = ga
kt:
	Jn = m.G1
	Jo = m.G1
	if Jo != 0 {
		goto ku
	}
	if j7 != 0 {
		goto aj
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gb = rm
	rn = base.B2i32(uint32(b3) <= uint32(Jp-rm))
kv:
	if rn != 0 {
		goto kw
	}
	ro = 1
kx:
	if ro != 0 {
		goto ky
	}
	rr = gb
kz:
	Ju = m.G1
	if Ju == 0 {
		goto kA
	}
aj:
	Jx = m.G1
	if Jx == 0 {
		goto kB
	}
ak:
	JH = m.G1
	if JH == 1 {
		aa = dY
		ab = bX
		ac = h
		ad = bY
		ae = Q
		af = bZ
		ag = dZ
		ah = bl
		ai = b0
		aj = b1
		ak = b2
		al = 11
		goto b
	}
	goto iB
ki:
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX - 24
	IY = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(IY)))
	IZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	I0 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	I1 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	I2 = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	I3 = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	I4 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bb = IZ
	cN = I4
	j2 = I0
	rf = I1
	rg = I2
	j3 = I3
	goto kj
al:
	Jy = m.G2
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(Jz))) = rv
	JA = m.G2
	JB = m.G2
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	*(*int32)(unsafe.Add(a, uint32(JA))) = JC + 4
	JD = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(JD)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bb
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = rs
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = rt
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = ru
	*(*int32)(unsafe.Add(a, uint32(cP)+20)) = j3
	JE = m.G2
	JF = m.G2
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	*(*int32)(unsafe.Add(a, uint32(JE))) = JG + 24
	goto ak
kk:
	I6 = m.G2
	I7 = m.G2
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	*(*int32)(unsafe.Add(a, uint32(I6))) = I8 - 4
	I9 = m.G2
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)))
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	j4 = Jb
	goto kl
km:
	Jd = m.G0
	j5 = Jd - 16
	m.G0 = j5
	*(*int32)(unsafe.Add(a, uint32(j5)+12)) = cN
	Je = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	cO = j5
	ga = base.B2i32(Je == 0)
	goto kn
ko:
	rh = Jf
	goto kp
kq:
	Jg = m.G1
	ri = 0
	if base.B2i32(Jg == ri)|base.B2i32(j4 == ri) != 0 {
		goto kC
	}
	j6 = cN
kD:
	Jj = m.G1
	if Jj == 0 {
		goto kE
	}
kF:
	d1 = j6
	goto kr
kC:
	m.StepsLeft = b - 1
	Jh = Fn7565(m, cN)
	a = m.M
	b = m.StepsLeft
	Ji = m.G1
	if Ji == 1 {
		rs = cN
		rt = j2
		ru = ga
		rv = 0
		goto al
	}
	j6 = Jh
	goto kD
kE:
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = j6
	goto kF
ks:
	rj = d1 + 16
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+1)))
	if Jl&32 != 0 {
		goto kG
	}
	rk = rj
kH:
	rl = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	b3 = rl
	j7 = base.B2i32(rl == 0)
	j8 = rk
	goto kt
kG:
	Jm = *(*int32)(unsafe.Add(a, uint32(rj)))
	rk = Jm
	goto kH
ku:
	gb = j7
	rn = j3
	goto kv
kw:
	ro = Jn
	goto kx
ky:
	Jq = m.G1
	if base.B2i32(Jq == 0)|base.B2i32(j4 == 1) != 0 {
		goto kI
	}
kJ:
	Js = m.G1
	if Js != 0 {
		goto kK
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	rq = Jt
kL:
	rr = rq
	goto kz
kI:
	m.StepsLeft = b - 1
	Fn186(m, bb, b3)
	a = m.M
	b = m.StepsLeft
	rp = 1
	Jr = m.G1
	if Jr == rp {
		rs = b3
		rt = gb
		ru = j8
		rv = rp
		goto al
	}
	goto kJ
kK:
	rq = gb
	goto kL
kA:
	if b3 != 0 {
		goto kM
	}
kN:
	Jw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = Jw + b3
	goto aj
kM:
	Jv = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	base.MemoryCopy(m, Jv+rr, j8, b3)
	goto kN
kB:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cO + 12
	m.G0 = cO + 16
	goto ak
iC:
	JJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(JJ)))
	rw = base.B2i32(gc == 0)
	if gc == 0 {
		ge = rw
		ka = gc
		goto Z
	}
	j9 = rw
	gd = gc
	goto iD
iE:
	m.StepsLeft = b - 1
	Fn195(m, Q, gd, bl)
	a = m.M
	b = m.StepsLeft
	JL = m.G1
	if JL == 1 {
		aa = j9
		ab = bX
		ac = gd
		ad = bY
		ae = Q
		af = bZ
		ag = dZ
		ah = bl
		ai = b0
		aj = b1
		ak = b2
		al = 12
		goto b
	}
	goto iF
iG:
	gf = ka
	ry = ge
	goto iH
iI:
	rz = JM
	goto iJ
iK:
	JP = m.G1
	if base.B2i32(JP == 0)|base.B2i32(X == 13) != 0 {
		goto kO
	}
kP:
	JR = m.G1
	if JR != 0 {
		goto kQ
	}
	JS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	rB = JS
kR:
	rC = rB
	goto iL
kO:
	rA = 1
	m.StepsLeft = b - 1
	Fn186(m, Q, rA)
	a = m.M
	b = m.StepsLeft
	JQ = m.G1
	if JQ == rA {
		aa = ge
		ab = bX
		ac = gf
		ad = bY
		ae = Q
		af = bZ
		ag = dZ
		ah = bl
		ai = b0
		aj = b1
		ak = b2
		al = 13
		goto b
	}
	goto kP
kQ:
	rB = gf
	goto kR
iM:
	JU = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	JV = 93
	*(*uint8)(unsafe.Add(a, uint32(JU+rC))) = uint8(JV)
	JW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = JW + 1
	goto aa
iN:
	m.G0 = cC + 16
	goto ab
b4:
	Ka = base.B2i32(g == 0)
	if g == 0 {
		P = c
		K = o
		E = F
		U = g
		bO = d2
		V = k
		bu = Ka
		W = i
		an = l
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, _consts[13]))
	rE = base.B2i32(gg != d2)
	if gg != d2 {
		a0 = c
		J = o
		a1 = F
		S = g
		bL = rE
		T = k
		bM = gg
		B = i
		bi = l
		goto g
	}
	P = c
	K = o
	E = F
	U = g
	bO = rE
	V = k
	bu = gg
	W = i
	an = l
	goto f
b6:
	Kc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(Kc)+40)))
	kb = base.B2i32(Kd != 1)
	if kb != 0 {
		ki = kb
		goto b7
	}
	d3 = 0
	Ke = m.G0
	kc = Ke - 16
	if aA == d3 {
		goto t
	}
	if aA&3 != 0 {
		goto t
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if Kf&31 != 20 {
		goto t
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	kh = Kg
am:
	P = bm
	K = bc
	E = kh
	U = bD
	bO = kb
	V = bE
	bu = bF
	W = bd
	an = bG
	goto f
t:
	if 44799 < uint32(aA) {
		goto kS
	}
	rG = 8
kT:
	gh = int32(uint32(aA) >> (uint(rG) % 32))
	if gh == 0 {
		kg = d3
		goto an
	}
	Kh = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(Kh) <= uint32(gh) {
		kg = d3
		goto an
	}
	kd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(kc)+12)) = kd
	rH = kd + 20
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(kd+16))))
	if Ki&1 == 0 {
		goto kU
	}
	ke = rH
kV:
	rI = int32(uint32(gh) >> 9)
	Kk = *(*int32)(unsafe.Add(a, uint32(ke)))
	if uint32(Kk) <= uint32(rI) {
		gi = d3
		goto ao
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(ke+4)))
	kf = *(*int32)(unsafe.Add(a, uint32(Kl+rI<<2)))
	if kf == 0 {
		gi = d3
		goto ao
	}
	rJ = kf + 20
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(kf+16))))
	if Km&1 != 0 {
		goto kW
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = Kn
kX:
	gi = rK + gh&511<<3 + 8
ao:
	*(*int32)(unsafe.Add(a, uint32(kc)+8)) = kc + 12
	if gi == 0 {
		goto kY
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(gi+4)))
	kg = Ko
an:
	kh = kg
	goto am
kS:
	rG = 12
	goto kT
kU:
	Kj = *(*int32)(unsafe.Add(a, uint32(rH)))
	ke = Kj
	goto kV
kW:
	rK = rJ
	goto kX
kY:
	kh = 0
	goto am
b8:
	m.StepsLeft = b - 1
	Kq = Fn187(m, bm, bc, aA)
	a = m.M
	b = m.StepsLeft
	Kr = m.G1
	if Kr == 1 {
		r = bm
		s = bc
		t = aA
		u = bD
		v = ki
		w = bF
		x = bd
		y = bG
		z = 9
		goto a
	}
	gj = Kq
	goto b9
ca:
	if gj != 0 {
		ao = bm
		ap = bc
		aq = aA
		ar = bD
		as = gj
		at = bE
		au = bF
		Z = bd
		av = bG
		goto c
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[6]))
	cQ = Kt
	goto cb
cc:
	rL = 0
	m.StepsLeft = b - 1
	Kv = Fn8618(m, aA, cQ, rL, rL)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == 1 {
		r = bm
		s = bc
		t = aA
		u = bD
		v = cQ
		w = bF
		x = bd
		y = bG
		z = 10
		goto a
	}
	kj = Kv
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = kj
	gk = bd + 8
	goto cf
cg:
	kk = 0
	Kz = m.G1
	if Kz == 2 {
		goto kZ
	}
	gl = gk
	rN = kk
k0:
	KG = m.G1
	if KG == 2 {
		goto k1
	}
	rO = kk
k2:
	KN = m.G1
	if KN == 0 {
		goto k3
	}
	b4 = rN
	rQ = kk
k4:
	KO = m.G1
	if KO == 0 {
		goto k5
	}
k6:
	KQ = m.G1
	rR = 0
	if base.B2i32(KQ == rR)|base.B2i32(rO == rR) != 0 {
		goto k7
	}
	kl = b4
k8:
	KT = m.G1
	if KT == 0 {
		goto k9
	}
la:
	rS = kl
lb:
	KU = m.G1
	if KU == 0 {
		goto lc
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	K4 = m.G1
	if K4 == 1 {
		r = bm
		s = bc
		t = gk
		u = bD
		v = cQ
		w = bF
		x = bd
		y = bG
		z = 11
		goto a
	}
	km = rU
	goto ch
kZ:
	KA = m.G2
	KB = m.G2
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	*(*int32)(unsafe.Add(a, uint32(KA))) = KC - 8
	KD = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(KD)))
	KE = *(*int32)(unsafe.Add(a, uint32(rM)))
	KF = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	gl = KE
	rN = KF
	goto k0
ld:
	KV = m.G2
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	*(*int32)(unsafe.Add(a, uint32(KW))) = 0
	KX = m.G2
	KY = m.G2
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	*(*int32)(unsafe.Add(a, uint32(KX))) = KZ + 4
	K0 = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(K0)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = gl
	*(*int32)(unsafe.Add(a, uint32(rT)+4)) = b4
	K1 = m.G2
	K2 = m.G2
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	*(*int32)(unsafe.Add(a, uint32(K1))) = K3 + 8
	rU = 0
	goto ap
k1:
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ - 4
	KK = m.G2
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	rO = KM
	goto k2
k3:
	rP = *(*int32)(unsafe.Add(a, uint32(gl)))
	b4 = rP
	rQ = base.B2i32(rP == 0)
	goto k4
k5:
	if rQ != 0 {
		goto aq
	}
	if b4&3 != 0 {
		goto aq
	}
	KP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if KP&31 == 5 {
		rS = b4
		goto lb
	}
aq:
	goto k6
k7:
	m.StepsLeft = b - 1
	KR = Fn6087(m, b4, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	KS = m.G1
	if KS == 1 {
		goto ld
	}
	kl = KR
	goto k8
k9:
	*(*int32)(unsafe.Add(a, uint32(gl))) = kl
	goto la
lc:
	rU = rS
	goto ap
cj:
	rW = 0
	rX = base.B2i32(cU == rW)
	if rX == rW {
		goto le
	}
	rZ = d4
	r0 = rX
lf:
	gn = rZ
	gp = r0
	goto ck
le:
	gm = *(*int32)(unsafe.Add(a, _consts[14]))
	rY = base.B2i32(gm != d4)
	if gm != d4 {
		a0 = cR
		J = cS
		a1 = cT
		S = cU
		bL = rY
		T = d5
		bM = gm
		B = d6
		bi = d7
		goto g
	}
	rZ = rY
	r0 = gm
	goto lf
cl:
	b5 = 0
	p = 0
	K8 = m.G1
	if K8 == 2 {
		goto lg
	}
	aL = cT
	C = cS
	r1 = b5
	be = cR
	r2 = b5
	r3 = b5
	kn = b5
	ko = b5
	kp = b5
	ms = p
	mt = p
	mu = p
	mv = p
	mw = p
	mx = p
	my = p
	mz = p
	mA = p
	wG = p
	mB = p
	mC = p
	mD = p
	mE = p
	mF = p
	mG = p
	mH = p
	mI = p
	mJ = p
	mK = p
	mL = p
	mM = p
	mN = p
	mO = p
	mP = p
	mQ = p
	mR = p
	mS = p
	mT = p
	xS = float64(0)
lh:
	Lm = m.G1
	if Lm == 2 {
		goto li
	}
	aB = b5
lj:
	Lt = m.G1
	if Lt == 0 {
		goto lk
	}
	gq = r1
	bH = r2
	q = r3
	co = wG
	nj = xS
ll:
	Lw = m.G1
	if Lw == 0 {
		goto lm
	}
	gr = gq
ln:
	Ly = m.G1
	if Ly == 0 {
		goto lo
	}
	gs = gr
lp:
	LA = m.G1
	if LA == 0 {
		goto lq
	}
	gu = gs
	gv = bH
lr:
	LC = m.G1
	r5 = 0
	if base.B2i32(LC == r5)|base.B2i32(aB == r5) != 0 {
		goto ls
	}
	bn = gv
lt:
	Md = m.G1
	if Md == 0 {
		goto lu
	}
	ky = aL
	kz = gu
lv:
	Mj = m.G1
	if base.B2i32(Mj == 0)|base.B2i32(aB == 1) != 0 {
		goto lw
	}
lx:
	Ml = m.G1
	if Ml == 0 {
		goto ly
	}
	bI = ky
	cV = kz
	cW = bn
u:
	Mn = m.G1
	if base.B2i32(Mn == 0)|base.B2i32(aB == 2) != 0 {
		goto lz
	}
	gG = be
lA:
	Ns = m.G1
	if Ns == 0 {
		goto lB
	}
lC:
	Nt = m.G1
	if base.B2i32(Nt == 0)|base.B2i32(aB == 3) != 0 {
		goto lD
	}
lE:
	N1 = m.G1
	if N1 == 0 {
		goto lF
	}
	d9 = bI
	ea = cV
	am = gG
	cX = cW
lG:
	N2 = m.G1
	if N2 == 0 {
		goto lH
	}
	gJ = C
lI:
	N4 = m.G1
	if base.B2i32(N4 == 0)|base.B2i32(aB == 4) != 0 {
		goto lJ
	}
	kP = gJ
lK:
	N7 = m.G1
	if N7 == 0 {
		goto lL
	}
	gK = kP
lM:
	N8 = m.G1
	if base.B2i32(N8 == 0)|base.B2i32(aB == 5) != 0 {
		goto lN
	}
	cY = gK
lO:
	OF = m.G1
	if OF == 0 {
		goto lP
	}
	gM = d9
lQ:
	OH = m.G1
	if gM != 0 {
		goto lR
	}
	sR = 1
lS:
	if sR != 0 {
		goto lT
	}
	eb = cY
lU:
	Pg = m.G1
	if Pg == 0 {
		goto lV
	}
	ec = gM
	bo = eb
	gN = ea
lW:
	Pj = m.G1
	if Pj == 0 {
		goto lX
	}
	gO = gN
	gP = cX
lY:
	Pl = m.G1
	if gO != 0 {
		goto lZ
	}
	s6 = 1
l0:
	if s6 != 0 {
		goto l1
	}
	kV = gP
l2:
	Pq = m.G1
	if Pq == 0 {
		goto l3
	}
	te = ec
	tf = bo
	tg = gO
l4:
	th = te
	ti = tf
	tj = tg
	tk = kV
l5:
	Ps = m.G1
	if Ps == 0 {
		goto l6
	}
	gQ = th
	tl = ti
	gR = tj
	N = am
	ed = tk
l7:
	Pt = m.G1
	if Pt == 0 {
		goto l8
	}
	gS = tl
l9:
	Pv = m.G1
	if gS != 0 {
		goto ma
	}
	tm = 1
mb:
	if tm != 0 {
		goto mc
	}
md:
	Pz = m.G1
	if Pz == 0 {
		goto me
	}
	gT = gQ
	gU = gS
mf:
	PB = m.G1
	if gT != 0 {
		goto mg
	}
	to = 1
mh:
	if to != 0 {
		goto mi
	}
	kW = gU
mj:
	PG = m.G1
	if PG == 0 {
		goto mk
	}
	g1 = gT
	tG = kW
	kZ = gR
	tH = N
	k0 = ed
ml:
	PX = m.G1
	if PX == 0 {
		goto mm
	}
	g2 = tG
	g3 = tH
mn:
	PZ = m.G1
	if base.B2i32(PZ == 0)|base.B2i32(aB == 10) != 0 {
		goto mo
	}
mp:
	P1 = m.G1
	if P1 == 0 {
		goto mq
	}
	k1 = g1
	k2 = g2
	k3 = kZ
	tI = g3
	k4 = k0
mr:
	P2 = m.G1
	if P2 == 0 {
		goto ms
	}
	g4 = tI
mt:
	P4 = m.G1
	if base.B2i32(P4 == 0)|base.B2i32(aB == 11) != 0 {
		goto mu
	}
mv:
	P6 = m.G1
	if P6 == 0 {
		goto mw
	}
	ca = k1
	k5 = k2
	tJ = k3
	c1 = g4
	tK = k4
	c2 = kn
	c3 = ko
	tL = kp
	ih = ms
	xq = mt
	xr = mu
	ne = mv
	xs = mw
	xt = mx
	xu = my
	xv = mz
	xw = mA
	xx = mB
	ii = mC
	xy = mD
	nf = mE
	ng = mF
	xz = mG
	xA = mH
	xB = mI
	xC = mJ
	xD = mK
	xE = mL
	xF = mM
	xG = mN
	xH = mO
	xI = mP
	xJ = mQ
	xK = mR
	xL = mS
	xM = mT
mx:
	P7 = m.G1
	if P7 == 0 {
		goto my
	}
	tO = k5
	tP = tJ
	tQ = tL
mz:
	bJ = tO
	O = tP
	aY = c1
	aZ = c2
	D = c3
	R = tQ
h:
	Qa = m.G1
	if Qa != 0 {
		goto mA
	}
	aM = O + R
	k6 = 1
	if k6 < aM {
		goto mB
	}
	bq = k6 - aM
mC:
	if R < 0 {
		goto ar
	}
	if 14 < bq {
		goto ar
	}
	if O != 0 {
		goto mD
	}
mE:
	if R != 0 {
		goto mF
	}
mG:
	Qb = 12334
	*(*uint16)(unsafe.Add(a, uint32(aM+D))) = uint16(Qb)
	bK = aY
	cb = aZ
	cc = aM + 2
i:
	Qm = m.G1
	if Qm == 0 {
		goto mH
	}
o:
	Qo = m.G1
	if Qo == 0 {
		goto mI
	}
as:
	Qy = m.G1
	if Qy == 1 {
		r = cR
		s = cS
		t = cT
		u = cU
		v = gn
		w = gp
		x = d6
		y = d7
		z = 12
		goto a
	}
	goto cm
lg:
	K9 = m.G2
	La = m.G2
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	*(*int32)(unsafe.Add(a, uint32(K9))) = Lb - 276
	Lc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Lc)))
	Ld = *(*int32)(unsafe.Add(a, uint32(e)))
	Le = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Lf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Lg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Zx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	Zy = *(*int64)(unsafe.Add(a, uint32(e)+32))
	Lh = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Li = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Zz = *(*int64)(unsafe.Add(a, uint32(e)+48))
	ZA = *(*int64)(unsafe.Add(a, uint32(e)+56))
	ZB = *(*int64)(unsafe.Add(a, uint32(e)+64))
	ZC = *(*int64)(unsafe.Add(a, uint32(e)+72))
	ZD = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ZE = *(*int64)(unsafe.Add(a, uint32(e)+88))
	ZF = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ZG = *(*int64)(unsafe.Add(a, uint32(e)+104))
	ZH = *(*int64)(unsafe.Add(a, uint32(e)+112))
	ZI = *(*int64)(unsafe.Add(a, uint32(e)+120))
	Lj = *(*int32)(unsafe.Add(a, uint32(e)+128))
	ZJ = *(*int64)(unsafe.Add(a, uint32(e)+132))
	ZK = *(*int64)(unsafe.Add(a, uint32(e)+140))
	ZL = *(*int64)(unsafe.Add(a, uint32(e)+148))
	ZM = *(*int64)(unsafe.Add(a, uint32(e)+156))
	ZN = *(*int64)(unsafe.Add(a, uint32(e)+164))
	ZO = *(*int64)(unsafe.Add(a, uint32(e)+172))
	ZP = *(*int64)(unsafe.Add(a, uint32(e)+180))
	ZQ = *(*int64)(unsafe.Add(a, uint32(e)+188))
	ZR = *(*int64)(unsafe.Add(a, uint32(e)+196))
	ZS = *(*int64)(unsafe.Add(a, uint32(e)+204))
	ZT = *(*int64)(unsafe.Add(a, uint32(e)+212))
	ZU = *(*int64)(unsafe.Add(a, uint32(e)+220))
	ZV = *(*int64)(unsafe.Add(a, uint32(e)+228))
	Z0 = *(*float64)(unsafe.Add(a, uint32(e)+236))
	ZW = *(*int64)(unsafe.Add(a, uint32(e)+244))
	ZX = *(*int64)(unsafe.Add(a, uint32(e)+252))
	ZY = *(*int64)(unsafe.Add(a, uint32(e)+260))
	ZZ = *(*int64)(unsafe.Add(a, uint32(e)+268))
	Lk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ll = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = Ll
	C = Lk
	r1 = Le
	be = Ld
	r2 = Lf
	r3 = Lg
	kn = Lj
	ko = Lh
	kp = Li
	ms = Zx
	mt = Zy
	mu = Zz
	mv = ZA
	mw = ZB
	mx = ZC
	my = ZD
	mz = ZE
	mA = ZF
	wG = ZG
	mB = ZH
	mC = ZI
	mD = ZJ
	mE = ZK
	mF = ZL
	mG = ZM
	mH = ZN
	mI = ZO
	mJ = ZP
	mK = ZQ
	mL = ZR
	mM = ZS
	mN = ZT
	mO = ZU
	mP = ZV
	mQ = ZW
	mR = ZX
	mS = ZY
	mT = ZZ
	xS = Z0
	goto lh
e:
	Qp = m.G2
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)))
	*(*int32)(unsafe.Add(a, uint32(Qq))) = aS
	Qr = m.G2
	Qs = m.G2
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)))
	*(*int32)(unsafe.Add(a, uint32(Qr))) = Qt + 4
	Qu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Qu)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ms
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = mt
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ko
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = kp
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = mu
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = mv
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = mw
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = mx
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = my
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = mz
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = mA
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = co
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = mB
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = mC
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = kn
	*(*int64)(unsafe.Add(a, uint32(f)+132)) = mD
	*(*int64)(unsafe.Add(a, uint32(f)+140)) = mE
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = mF
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = mG
	*(*int64)(unsafe.Add(a, uint32(f)+164)) = mH
	*(*int64)(unsafe.Add(a, uint32(f)+172)) = mI
	*(*int64)(unsafe.Add(a, uint32(f)+180)) = mJ
	*(*int64)(unsafe.Add(a, uint32(f)+188)) = mK
	*(*int64)(unsafe.Add(a, uint32(f)+196)) = mL
	*(*int64)(unsafe.Add(a, uint32(f)+204)) = mM
	*(*int64)(unsafe.Add(a, uint32(f)+212)) = mN
	*(*int64)(unsafe.Add(a, uint32(f)+220)) = mO
	*(*int64)(unsafe.Add(a, uint32(f)+228)) = mP
	*(*float64)(unsafe.Add(a, uint32(f)+236)) = nj
	*(*int64)(unsafe.Add(a, uint32(f)+244)) = mQ
	*(*int64)(unsafe.Add(a, uint32(f)+252)) = mR
	*(*int64)(unsafe.Add(a, uint32(f)+260)) = mS
	*(*int64)(unsafe.Add(a, uint32(f)+268)) = mT
	Qv = m.G2
	Qw = m.G2
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw)))
	*(*int32)(unsafe.Add(a, uint32(Qv))) = Qx + 276
	goto as
li:
	Ln = m.G2
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = Lp - 4
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	aB = Ls
	goto lj
lk:
	Lu = m.G0
	r4 = Lu + -64
	m.G0 = r4
	Lv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	xT = *(*float64)(unsafe.Add(a, uint32(aL+12)))
	wH = base.I64_reinterpret_f64(xT)
	gq = base.B2i32(uint64(wH&9223372036854775807) < 9218868437227405312)
	bH = Lv
	q = r4
	co = wH
	nj = xT
	goto ll
lm:
	if gq != 0 {
		gQ = aL
		tl = C
		gR = gq
		N = be
		ed = bH
		goto l7
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+37)))
	gr = Lx
	goto ln
lo:
	if gr != 0 {
		d9 = aL
		ea = gr
		am = be
		cX = bH
		goto lG
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+40)))
	gs = base.B2i32(Lz != 1)
	goto lp
lq:
	if gs != 0 {
		bI = aL
		cV = gs
		cW = bH
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	LB = base.B2i32(gt == 0)
	if gt == 0 {
		bI = aL
		cV = LB
		cW = gt
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aL
	gu = q + 32
	gv = gt
	goto lr
ls:
	kq = 2
	LD = m.G1
	if LD == kq {
		goto mJ
	}
	gx = gv
	kr = kq
	ks = gu
	kt = kq
mK:
	LM = m.G1
	LN = m.G1
	if LN == 2 {
		goto mL
	}
	r6 = 0
mM:
	if base.B2i32(LM == 0)|base.B2i32(r6 == 0) != 0 {
		goto mN
	}
	r8 = gx
mO:
	LW = m.G1
	if LW == 0 {
		goto mP
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Mc = m.G1
	if Mc == 1 {
		aN = aL
		aO = C
		aP = gu
		aQ = be
		aR = gv
		aS = 0
		goto e
	}
	bn = r9
	goto lt
mJ:
	LE = m.G2
	LF = m.G2
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = LG - 16
	LH = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(LH)))
	LI = *(*int32)(unsafe.Add(a, uint32(gw)))
	LJ = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	LK = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	LL = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gx = LI
	kr = LJ
	ks = LK
	kt = LL
	goto mK
mQ:
	LX = m.G2
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	*(*int32)(unsafe.Add(a, uint32(LY))) = r7
	LZ = m.G2
	L0 = m.G2
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	*(*int32)(unsafe.Add(a, uint32(LZ))) = L2 + 4
	L6 = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(L6)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gx
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = kt
	L9 = m.G2
	Ma = m.G2
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)))
	*(*int32)(unsafe.Add(a, uint32(L9))) = Mb + 16
	r9 = 0
	goto at
mL:
	LO = m.G2
	LP = m.G2
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	*(*int32)(unsafe.Add(a, uint32(LO))) = LQ - 4
	LR = m.G2
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	LT = *(*int32)(unsafe.Add(a, uint32(LS)))
	r6 = LT
	goto mM
mN:
	r7 = 0
	m.StepsLeft = b - 1
	LU = Fn6414(m, gx, kr, ks, kt, r7)
	a = m.M
	b = m.StepsLeft
	LV = m.G1
	if LV == 1 {
		goto mQ
	}
	r8 = LU
	goto mO
mP:
	r9 = r8
	goto at
lu:
	Me = base.B2i32(aL == bn)
	if aL == bn {
		bI = aL
		cV = Me
		cW = bn
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+20))
	Mf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(Mf)+24))
	Mg = base.B2i32(uint32(sa-1) < uint32(gz))
	if uint32(sa-1) < uint32(gz) {
		g1 = gz
		tG = C
		kZ = Mg
		tH = be
		k0 = bn
		goto ml
	}
	ku = q + 32
	if uint32(C) < uint32(ku) {
		goto mR
	}
	gA = C - ku
mS:
	sb = *(*int32)(unsafe.Add(a, uint32(C)+24))
	sc = base.B2i32(uint32(gA) <= uint32(sb+4096))
	if uint32(gA) <= uint32(sb+4096) {
		goto mT
	}
	Mh = m.G0
	kv = Mh - 16
	m.G0 = kv
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(kv)+12)) = gB
	sd = gB + 104
	m.StepsLeft = b - 1
	Fn8084(m, sd)
	a = m.M
	b = m.StepsLeft
	kw = *(*int32)(unsafe.Add(a, uint32(sd)))
	kx = *(*int32)(unsafe.Add(a, uint32(gB+100)))
	if uint32(kw) < uint32(kx) {
		goto mU
	}
	se = (kw-kx)>>2 + 1
mV:
	sf = 0
	sg = *(*int32)(unsafe.Add(a, uint32(gB+108)))
	sh = int32(uint32(sg) >> 2)
	if sh == sf {
		gC = sf
		goto au
	}
	if uint32(sg) < 8196 {
		gC = 1
		goto au
	}
	gC = base.B2i32(uint32(sh-2048) < uint32(se))
au:
	m.G0 = kv + 16
	if gC != 0 {
		k1 = gC
		k2 = C
		k3 = sc
		tI = be
		k4 = bn
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = gA
	Mi = *(*int32)(unsafe.Add(a, uint32(C)+20))
	si = Mi
mW:
	sj = si + 1
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = sj
	ky = sj
	kz = sc
	goto lv
mR:
	gA = ku - C
	goto mS
mT:
	si = gz
	goto mW
mU:
	se = (kx - kw) >> 2
	goto mV
lw:
	kA = 1
	m.StepsLeft = b - 1
	Fn185(m, be, C, bn, kA)
	a = m.M
	b = m.StepsLeft
	Mk = m.G1
	if Mk == kA {
		aN = ky
		aO = C
		aP = kz
		aQ = be
		aR = bn
		aS = kA
		goto e
	}
	goto lx
ly:
	Mm = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Mm - 1
	goto o
lz:
	kB = 0
	Mo = m.G1
	if Mo == 2 {
		goto mX
	}
	gD = bI
	sk = kB
	sl = kB
mY:
	Mw = m.G1
	if Mw == 2 {
		goto mZ
	}
	kD = kB
m0:
	MD = m.G1
	if MD == 0 {
		goto m1
	}
	d8 = sk
	kE = sl
m2:
	MG = m.G1
	sn = 0
	if base.B2i32(MG == sn)|base.B2i32(kD == sn) != 0 {
		goto m3
	}
	kG = gD
m4:
	MJ = m.G1
	if MJ == 0 {
		goto m5
	}
	gE = kG
m6:
	MK = m.G1
	if base.B2i32(MK == 0)|base.B2i32(kD == 1) != 0 {
		goto m7
	}
	sy = gE
m8:
	Nh = m.G1
	if Nh == 0 {
		goto m9
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Nr = m.G1
	if Nr == 1 {
		aN = bI
		aO = C
		aP = cV
		aQ = be
		aR = cW
		aS = 2
		goto e
	}
	gG = sB
	goto lA
mX:
	Mp = m.G2
	Mq = m.G2
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)))
	*(*int32)(unsafe.Add(a, uint32(Mp))) = Mr - 12
	Ms = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(Ms)))
	Mt = *(*int32)(unsafe.Add(a, uint32(kC)))
	Mu = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	Mv = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	gD = Mt
	sk = Mv
	sl = Mu
	goto mY
aw:
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nj))) = sA
	Nk = m.G2
	Nl = m.G2
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)))
	*(*int32)(unsafe.Add(a, uint32(Nk))) = Nm + 4
	Nn = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(Nn)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = sz
	*(*int32)(unsafe.Add(a, uint32(kJ)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(kJ)+8)) = kE
	No = m.G2
	Np = m.G2
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	*(*int32)(unsafe.Add(a, uint32(No))) = Nq + 12
	sB = 0
	goto av
mZ:
	Mx = m.G2
	My = m.G2
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	*(*int32)(unsafe.Add(a, uint32(Mx))) = Mz - 4
	MA = m.G2
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	MC = *(*int32)(unsafe.Add(a, uint32(MB)))
	kD = MC
	goto m0
m1:
	ME = m.G0
	sm = ME - 16
	m.G0 = sm
	MF = *(*int32)(unsafe.Add(a, _consts[6]))
	d8 = sm
	kE = MF
	goto m2
m3:
	kF = 0
	m.StepsLeft = b - 1
	MH = Fn8618(m, gD, kE, kF, kF)
	a = m.M
	b = m.StepsLeft
	MI = m.G1
	if MI == 1 {
		sz = gD
		sA = kF
		goto aw
	}
	kG = MH
	goto m4
m5:
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = kG
	gE = d8 + 12
	goto m6
m7:
	kH = 0
	ML = m.G1
	if ML == 2 {
		goto na
	}
	gF = gE
	sp = kH
nb:
	MS = m.G1
	if MS == 2 {
		goto nc
	}
	sq = kH
nd:
	MZ = m.G1
	if MZ == 0 {
		goto ne
	}
	b6 = sp
	ss = kH
nf:
	M0 = m.G1
	if M0 == 0 {
		goto ng
	}
nh:
	M2 = m.G1
	st = 0
	if base.B2i32(M2 == st)|base.B2i32(sq == st) != 0 {
		goto ni
	}
	kI = b6
nj:
	M5 = m.G1
	if M5 == 0 {
		goto nk
	}
nl:
	su = kI
nm:
	M6 = m.G1
	if M6 == 0 {
		goto nn
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	sx = 1
	Ng = m.G1
	if Ng == sx {
		sz = gE
		sA = sx
		goto aw
	}
	sy = sw
	goto m8
na:
	MM = m.G2
	MN = m.G2
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MM))) = MO - 8
	MP = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(MP)))
	MQ = *(*int32)(unsafe.Add(a, uint32(so)))
	MR = *(*int32)(unsafe.Add(a, uint32(so)+4))
	gF = MQ
	sp = MR
	goto nb
no:
	M7 = m.G2
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)))
	*(*int32)(unsafe.Add(a, uint32(M8))) = 0
	M9 = m.G2
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	*(*int32)(unsafe.Add(a, uint32(M9))) = Nb + 4
	Nc = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(Nc)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = gF
	*(*int32)(unsafe.Add(a, uint32(sv)+4)) = b6
	Nd = m.G2
	Ne = m.G2
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)))
	*(*int32)(unsafe.Add(a, uint32(Nd))) = Nf + 8
	sw = 0
	goto ax
nc:
	MT = m.G2
	MU = m.G2
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = MV - 4
	MW = m.G2
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	sq = MY
	goto nd
ne:
	sr = *(*int32)(unsafe.Add(a, uint32(gF)))
	b6 = sr
	ss = base.B2i32(sr == 0)
	goto nf
ng:
	if ss != 0 {
		goto ay
	}
	if b6&3 != 0 {
		goto ay
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if M1&31 == 5 {
		su = b6
		goto nm
	}
ay:
	goto nh
ni:
	m.StepsLeft = b - 1
	M3 = Fn6087(m, b6, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	M4 = m.G1
	if M4 == 1 {
		goto no
	}
	kI = M3
	goto nj
nk:
	*(*int32)(unsafe.Add(a, uint32(gF))) = kI
	goto nl
nn:
	sw = su
	goto ax
m9:
	m.G0 = d8 + 16
	sB = sy
	goto av
lB:
	*(*int32)(unsafe.Add(a, uint32(q))) = gG
	goto lC
lD:
	Nu = m.G1
	if Nu == 2 {
		goto np
	}
	kL = bI
	gH = 16923111
	gI = q
nq:
	NC = m.G1
	if NC == 2 {
		goto nr
	}
	kM = 0
ns:
	NJ = m.G1
	if NJ == 0 {
		goto nt
	}
nu:
	NL = m.G1
	sD = 0
	if base.B2i32(NL == sD)|base.B2i32(kM == sD) != 0 {
		goto nv
	}
	kN = gH
nw:
	NO = m.G1
	if base.B2i32(NO == 0)|base.B2i32(kM == 1) != 0 {
		goto nx
	}
ny:
	NQ = m.G1
	if NQ == 0 {
		goto nz
	}
nA:
	N0 = m.G1
	if N0 == 1 {
		aN = bI
		aO = C
		aP = cV
		aQ = gG
		aR = cW
		aS = 3
		goto e
	}
	goto lE
np:
	Nv = m.G2
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nv))) = Nx - 12
	Ny = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(Ny)))
	Nz = *(*int32)(unsafe.Add(a, uint32(kK)))
	NA = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	NB = *(*int32)(unsafe.Add(a, uint32(kK)+8))
	kL = Nz
	gH = NA
	gI = NB
	goto nq
az:
	NR = m.G2
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	*(*int32)(unsafe.Add(a, uint32(NS))) = sG
	NT = m.G2
	NU = m.G2
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	*(*int32)(unsafe.Add(a, uint32(NT))) = NV + 4
	NW = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(NW)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kL
	*(*int32)(unsafe.Add(a, uint32(kO)+4)) = sF
	*(*int32)(unsafe.Add(a, uint32(kO)+8)) = gI
	NX = m.G2
	NY = m.G2
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)))
	*(*int32)(unsafe.Add(a, uint32(NX))) = NZ + 12
	goto nA
nr:
	ND = m.G2
	NE = m.G2
	NF = *(*int32)(unsafe.Add(a, uint32(NE)))
	*(*int32)(unsafe.Add(a, uint32(ND))) = NF - 4
	NG = m.G2
	NH = *(*int32)(unsafe.Add(a, uint32(NG)))
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	kM = NI
	goto ns
nt:
	NK = m.G0
	sC = NK - 16
	m.G0 = sC
	*(*int32)(unsafe.Add(a, uint32(sC)+12)) = gI
	goto nu
nv:
	m.StepsLeft = b - 1
	NM = Fn7441(m, gH, gI)
	a = m.M
	b = m.StepsLeft
	NN = m.G1
	if NN == 1 {
		sF = gH
		sG = 0
		goto az
	}
	kN = NM
	goto nw
nx:
	m.StepsLeft = b - 1
	Fn196(m, kL, kN)
	a = m.M
	b = m.StepsLeft
	sE = 1
	NP = m.G1
	if NP == sE {
		sF = kN
		sG = sE
		goto az
	}
	goto ny
nz:
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	base.Wasm_trap_unreachable()
	for {
	}
lH:
	N3 = *(*int32)(unsafe.Add(a, _consts[6]))
	gJ = N3
	goto lI
lJ:
	sH = 0
	m.StepsLeft = b - 1
	N5 = Fn8618(m, d9, gJ, sH, sH)
	a = m.M
	b = m.StepsLeft
	N6 = m.G1
	if N6 == 1 {
		aN = d9
		aO = gJ
		aP = ea
		aQ = am
		aR = cX
		aS = 4
		goto e
	}
	kP = N5
	goto lK
lL:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = kP
	gK = q + 32
	goto lM
lN:
	kQ = 0
	N9 = m.G1
	if N9 == 2 {
		goto nB
	}
	gL = gK
	sJ = kQ
nC:
	Og = m.G1
	if Og == 2 {
		goto nD
	}
	sK = kQ
nE:
	On = m.G1
	if On == 0 {
		goto nF
	}
	b7 = sJ
	sM = kQ
nG:
	Oo = m.G1
	if Oo == 0 {
		goto nH
	}
nI:
	Oq = m.G1
	sN = 0
	if base.B2i32(Oq == sN)|base.B2i32(sK == sN) != 0 {
		goto nJ
	}
	kR = b7
nK:
	Ot = m.G1
	if Ot == 0 {
		goto nL
	}
nM:
	sO = kR
nN:
	Ou = m.G1
	if Ou == 0 {
		goto nO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	OE = m.G1
	if OE == 1 {
		aN = d9
		aO = gK
		aP = ea
		aQ = am
		aR = cX
		aS = 5
		goto e
	}
	cY = sQ
	goto lO
nB:
	Oa = m.G2
	Ob = m.G2
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)))
	*(*int32)(unsafe.Add(a, uint32(Oa))) = Oc - 8
	Od = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(Od)))
	Oe = *(*int32)(unsafe.Add(a, uint32(sI)))
	Of = *(*int32)(unsafe.Add(a, uint32(sI)+4))
	gL = Oe
	sJ = Of
	goto nC
nP:
	Ov = m.G2
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	*(*int32)(unsafe.Add(a, uint32(Ow))) = 0
	Ox = m.G2
	Oy = m.G2
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)))
	*(*int32)(unsafe.Add(a, uint32(Ox))) = Oz + 4
	OA = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(OA)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = gL
	*(*int32)(unsafe.Add(a, uint32(sP)+4)) = b7
	OB = m.G2
	OC = m.G2
	OD = *(*int32)(unsafe.Add(a, uint32(OC)))
	*(*int32)(unsafe.Add(a, uint32(OB))) = OD + 8
	sQ = 0
	goto aA
nD:
	Oh = m.G2
	Oi = m.G2
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oh))) = Oj - 4
	Ok = m.G2
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)))
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	sK = Om
	goto nE
nF:
	sL = *(*int32)(unsafe.Add(a, uint32(gL)))
	b7 = sL
	sM = base.B2i32(sL == 0)
	goto nG
nH:
	if sM != 0 {
		goto aB
	}
	if b7&3 != 0 {
		goto aB
	}
	Op = *(*int32)(unsafe.Add(a, uint32(b7)))
	if Op&31 == 5 {
		sO = b7
		goto nN
	}
aB:
	goto nI
nJ:
	m.StepsLeft = b - 1
	Or = Fn6087(m, b7, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	Os = m.G1
	if Os == 1 {
		goto nP
	}
	kR = Or
	goto nK
nL:
	*(*int32)(unsafe.Add(a, uint32(gL))) = kR
	goto nM
nO:
	sQ = sO
	goto aA
lP:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = cY
	OG = *(*int32)(unsafe.Add(a, uint32(am)+20))
	gM = base.B2i32(OG == 0)
	goto lQ
lR:
	sR = OH
	goto lS
lT:
	OI = m.G1
	if base.B2i32(OI == 0)|base.B2i32(aB == 6) != 0 {
		goto nQ
	}
	kU = cY
nR:
	Pf = m.G1
	if Pf == 0 {
		goto nS
	}
nT:
	eb = kU
	goto lU
nQ:
	sS = 0
	OJ = m.G1
	if OJ == 2 {
		goto nU
	}
	b8 = cY
	sU = sS
nV:
	OQ = m.G1
	if OQ == 2 {
		goto nW
	}
	sV = sS
nX:
	OX = m.G1
	if OX == 0 {
		goto nY
	}
	kS = sU
nZ:
	OZ = m.G1
	if OZ == 0 {
		goto n0
	}
	kT = kS
n1:
	O1 = m.G1
	sW = 0
	if base.B2i32(O1 == sW)|base.B2i32(sV == sW) != 0 {
		goto n2
	}
	sY = b8
n3:
	sZ = sY
n4:
	O4 = m.G1
	if O4 == 0 {
		goto n5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Pe = m.G1
	if Pe == 1 {
		aN = gM
		aO = cY
		aP = ea
		aQ = am
		aR = cX
		aS = 6
		goto e
	}
	kU = s1
	goto nR
nU:
	OK = m.G2
	OL = m.G2
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	*(*int32)(unsafe.Add(a, uint32(OK))) = OM - 8
	ON = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(ON)))
	OO = *(*int32)(unsafe.Add(a, uint32(sT)))
	OP = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	b8 = OO
	sU = OP
	goto nV
n6:
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O6))) = 0
	O7 = m.G2
	O8 = m.G2
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	*(*int32)(unsafe.Add(a, uint32(O7))) = O9 + 4
	Pa = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(Pa)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = b8
	*(*int32)(unsafe.Add(a, uint32(s0)+4)) = kT
	Pb = m.G2
	Pc = m.G2
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	*(*int32)(unsafe.Add(a, uint32(Pb))) = Pd + 8
	s1 = 0
	goto aC
nW:
	OR = m.G2
	OS = m.G2
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	*(*int32)(unsafe.Add(a, uint32(OR))) = OT - 4
	OU = m.G2
	OV = *(*int32)(unsafe.Add(a, uint32(OU)))
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	sV = OW
	goto nX
nY:
	OY = *(*int32)(unsafe.Add(a, uint32(b8)))
	kS = base.B2i32(OY&18432 == 2048)
	goto nZ
n0:
	if kS != 0 {
		sZ = b8
		goto n4
	}
	m.StepsLeft = b - 1
	O0 = Fn6050(m, b8)
	a = m.M
	b = m.StepsLeft
	kT = O0
	goto n1
n2:
	sX = 1
	m.StepsLeft = b - 1
	O2 = Fn7525(m, kT, b8, sX)
	a = m.M
	b = m.StepsLeft
	O3 = m.G1
	if O3 == sX {
		goto n6
	}
	sY = O2
	goto n3
n5:
	s1 = sZ
	goto aC
nS:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = kU
	goto nT
lV:
	s2 = eb + 16
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	if Ph&32 != 0 {
		goto n7
	}
	s3 = s2
n8:
	s4 = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = s3
	bo = s4
	gN = base.B2i32(s4 == 0)
	goto lW
n7:
	Pi = *(*int32)(unsafe.Add(a, uint32(s2)))
	s3 = Pi
	goto n8
lX:
	if gN != 0 {
		th = ec
		ti = bo
		tj = gN
		tk = cX
		goto l5
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(am)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gO = base.B2i32(uint32(bo) <= uint32(Pk-s5))
	gP = s5
	goto lY
lZ:
	s6 = Pl
	goto l0
l1:
	Pm = m.G1
	if base.B2i32(Pm == 0)|base.B2i32(aB == 7) != 0 {
		goto n9
	}
oa:
	Po = m.G1
	if Po != 0 {
		goto ob
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	s7 = Pp
oc:
	kV = s7
	goto l2
n9:
	m.StepsLeft = b - 1
	Fn186(m, am, bo)
	a = m.M
	b = m.StepsLeft
	Pn = m.G1
	if Pn == 1 {
		aN = ec
		aO = bo
		aP = gO
		aQ = am
		aR = gP
		aS = 7
		goto e
	}
	goto oa
ob:
	s7 = gP
	goto oc
l3:
	s8 = 0
	s9 = base.B2i32(bo == s8)
	if s9 == s8 {
		goto od
	}
	tb = s9
oe:
	tc = *(*int32)(unsafe.Add(a, uint32(am)+8))
	td = tc + bo
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = td
	te = tc
	tf = td
	tg = tb
	goto l4
od:
	Pr = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ta = kV + Pr
	base.MemoryCopy(m, ta, ec, bo)
	tb = ta
	goto oe
l6:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = q + 32
	goto o
l8:
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+41)))
	gS = base.B2i32(Pu != 1)
	goto l9
ma:
	tm = Pv
	goto mb
mc:
	Pw = m.G1
	if base.B2i32(Pw == 0)|base.B2i32(aB == 8) != 0 {
		goto of
	}
og:
	Py = m.G1
	if Py == 0 {
		goto o
	}
	goto md
of:
	m.StepsLeft = b - 1
	Fn192(m, N, gQ)
	a = m.M
	b = m.StepsLeft
	Px = m.G1
	if Px == 1 {
		aN = gQ
		aO = gS
		aP = gR
		aQ = N
		aR = ed
		aS = 8
		goto e
	}
	goto og
me:
	PA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	tn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gT = base.B2i32(31 < uint32(PA-tn))
	gU = tn
	goto mf
mg:
	to = PB
	goto mh
mi:
	PC = m.G1
	if base.B2i32(PC == 0)|base.B2i32(aB == 9) != 0 {
		goto oh
	}
oi:
	PE = m.G1
	if PE != 0 {
		goto oj
	}
	PF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	tp = PF
ok:
	kW = tp
	goto mj
oh:
	m.StepsLeft = b - 1
	Fn186(m, N, 32)
	a = m.M
	b = m.StepsLeft
	PD = m.G1
	if PD == 1 {
		aN = gT
		aO = gU
		aP = gR
		aQ = N
		aR = ed
		aS = 9
		goto e
	}
	goto oi
oj:
	tp = gU
	goto ok
mk:
	PH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	tq = PH + kW
	if co < 0 {
		goto ol
	}
	bp = 0
om:
	bf = tq + bp
	if base.F64_eq(nj, float64(0)) != 0 {
		goto on
	}
	eK = co & 4503599627370495
	wI = 9218868437227405312
	if co&wI == wI {
		goto oo
	}
	wJ = eK | 4503599627370496
	cZ = base.I32_wrap_i64(int64(uint64(co)>>52)) & 2047
	if cZ != 0 {
		goto op
	}
	di = eK
oq:
	wK = 1
	mU = di<<(uint(wK)%64) | wK
	if cZ != 0 {
		goto or
	}
	wL = base.I64_clz(mU & 9007199254740991)
	ee = -1064 - base.I32_wrap_i64(wL)
	wM = mU << (uint(53-(wL^63)) % 64)
os:
	PP = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(-76-ee), float64(0.30102999566398114)))+348, int32(8))
	b9 = PP
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = b9 << 4
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[15])))
	tt = ts + (ee - 11)
	if tt < -124 {
		goto ot
	}
	if -95 <= tt {
		goto ou
	}
	wN = *(*int64)(unsafe.Add(a, uint32(tr)+uint32(_consts[16])))
	dj = 32
	cp = int64(uint64(wN) >> (uint(dj) % 64))
	wO = wM << 10
	mV = int64(uint64(wO) >> (uint(dj) % 64))
	mW = cp * mV
	wP = 4294966272
	wQ = wO & wP
	wR = cp * wQ
	mX = int64(uint64(wR) >> (uint(dj) % 64))
	wS = 4294967295
	dk = wN & wS
	wT = mV * dk
	mY = int64(uint64(wT) >> (uint(dj) % 64))
	mZ = wR & wP
	m0 = int64(uint64(dk*wQ) >> (uint(dj) % 64))
	m1 = wT & wS
	ic = mX + (mW + mY) + int64(uint64(m0+(mZ+m1)+2147483648)>>(uint(dj)%64)) - 1
	if cZ != 0 {
		goto ov
	}
	wU = eK << (uint(52-(base.I64_clz(eK)^63)) % 64)
ow:
	wV = wU << 11
	eL = 32
	m2 = int64(uint64(wV) >> (uint(eL) % 64))
	wW = m2 * dk
	m3 = int64(uint64(wW) >> (uint(eL) % 64))
	m4 = cp * m2
	wX = 4294965248
	wY = wV & wX
	wZ = cp * wY
	m5 = int64(uint64(wZ) >> (uint(eL) % 64))
	m6 = int64(uint64(wY*dk) >> (uint(eL) % 64))
	m7 = wZ & wX
	m8 = wW & 4294967295
	w0 = ic - (m3 + m4 + m5 + int64(uint64(m6+(m7+m8)+2147483648)>>(uint(eL)%64)))
	PQ = base.B2i32(di == 4503599627370496)
	if di == 4503599627370496 {
		goto ox
	}
	w1 = 1
oy:
	if di == 4503599627370496 {
		goto oz
	}
	tu = -1
oA:
	if cZ != 0 {
		goto oB
	}
	tv = -1063
oC:
	w2 = (di<<(uint(w1)%64) - 1) << (uint(base.I64_extend_i32_u(tu+tv-ee)) % 64)
	eM = 32
	w3 = int64(uint64(w2) >> (uint(eM) % 64))
	w4 = w3 * dk
	w5 = int64(uint64(w4) >> (uint(eM) % 64))
	w6 = w3 * cp
	m9 = 4294967295
	w7 = w2 & m9
	w8 = cp * w7
	w9 = int64(uint64(w8) >> (uint(eM) % 64))
	xa = int64(uint64(w7*dk) >> (uint(eM) % 64))
	xb = w8 & m9
	xc = w4 & m9
	id = ic + (w5 + w6 + w9 + int64(uint64(xa+(xb+xc)+2147483648)>>(uint(eM)%64)) ^ -1)
	xd = 1
	eN = base.I64_extend_i32_u(-53 - (ts + ee))
	dl = xd << (uint(eN) % 64)
	xe = dl - xd
	na = xe & ic
	tw = 348 - b9<<3
	gV = 0
	gW = 357
	kX = 17198784
	nb = int64(uint64(ic) >> (uint(eN) % 64))
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int64)(unsafe.Add(a, uint32(kX)))
	xf = base.I64_div_u_s(nb, nc)
	xg = xf & 4294967295
	if xg == 0 {
		goto oE
	}
oF:
	PR = base.I32_wrap_i64(xf) + 48
	*(*uint8)(unsafe.Add(a, uint32(gV+(q+32)))) = uint8(PR)
	gX = gV + 1
oG:
	xh = nb - xg*nc
	xi = xh << (uint(eN) % 64)
	nd = xi + na
	PS = base.B2i32(uint64(nd) <= uint64(id))
	if uint64(nd) <= uint64(id) {
		ca = gX
		k5 = b9
		tJ = PS
		c1 = N
		tK = gW
		c2 = bp
		c3 = bf
		tL = tw
		ih = nd
		xq = nc
		xr = na
		ne = xi
		xs = w6
		xt = m1
		xu = cp
		xv = id
		xw = eN
		xx = m2
		ii = w0
		xy = mW
		nf = mY
		ng = mX
		xz = mZ
		xA = mV
		xB = m0
		xC = m3
		xD = m4
		xE = m5
		xF = m7
		xG = m8
		xH = m6
		xI = w5
		xJ = w9
		xK = xb
		xL = xc
		xM = xa
		goto mx
	}
	ty = gW - 347
	tz = 1
	if uint32(tz) < uint32(ty) {
		gV = gX
		gW = gW - tz
		kX = kX + 8
		nb = xh
		goto oD
	}
	xj = 2147483648
	xk = 32
	gY = gX
	c0 = 17198848
	tA = ty
	tB = 0
	kY = tw
	xl = na
	xm = id
oH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xn = xl * 10
	tC = base.I32_wrap_i64(int64(uint64(xn) >> (uint(eN) % 64)))
	if tC == 0 {
		goto oI
	}
oJ:
	PT = tC + 48
	*(*uint8)(unsafe.Add(a, uint32(gY+(q+32)))) = uint8(PT)
	bg = gY + 1
oK:
	tE = tB - 1
	cq = xn & xe
	eO = xm * 10
	PU = base.B2i32(uint64(eO) <= uint64(cq))
	if PU == 0 {
		goto oL
	}
	gZ = c0 - 8
	g0 = bg
	eh = tA
	ei = kY
v:
	if uint64(eO) <= uint64(cq) {
		gY = bg
		c0 = gZ
		tA = eh
		tB = tE
		kY = ei
		xl = cq
		xm = eO
		goto oH
	}
	bJ = g0
	O = eh
	aY = N
	aZ = bp
	D = bf
	R = ei
	goto h
ol:
	PI = 45
	*(*uint8)(unsafe.Add(a, uint32(tq))) = uint8(PI)
	bp = 1
	goto om
on:
	PJ = 48
	*(*uint8)(unsafe.Add(a, uint32(bf)+2)) = uint8(PJ)
	PK = 11824
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(PK)
	bK = N
	cb = bp
	cc = 3
	goto i
oo:
	if eK == 0 {
		PN = 102
		*(*uint8)(unsafe.Add(a, uint32(bf)+2)) = uint8(PN)
		PO = 28265
		*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(PO)
		bK = N
		cb = bp
		cc = 3
		goto i
	}
	PL = 110
	*(*uint8)(unsafe.Add(a, uint32(bf)+2)) = uint8(PL)
	PM = 24942
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(PM)
	bK = N
	cb = bp
	cc = 3
	goto i
op:
	di = wJ
	goto oq
or:
	ee = cZ - 1075
	wM = mU
	goto os
ot:
	b9 = b9 + 1
	goto aD
ou:
	b9 = b9 - 1
	goto aD
ov:
	wU = wJ
	goto ow
ox:
	w1 = 2
	goto oy
oz:
	tu = -2
	goto oA
oB:
	tv = cZ - 1064
	goto oC
oE:
	tx = 0
	if gV == tx {
		gX = tx
		goto oG
	}
	goto oF
oI:
	tD = 0
	if gY == tD {
		bg = tD
		goto oK
	}
	goto oJ
oL:
	ef = tE + kY
	if uint64(eO-cq) < uint64(dl) {
		goto oM
	}
	xo = *(*int64)(unsafe.Add(a, uint32(c0)))
	ie = w0 * xo
	tF = base.B2i32(uint64(cq) < uint64(ie))
	if tF == 0 {
		goto oN
	}
	xp = cq + dl
	eg = bg + q + 31
	eP = xp
	ig = 0
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(eP) < uint64(ie) {
		goto aE
	}
	if uint64(eP+xo*(m4+(m3+m5+int64(uint64(m8+(m7+m6)+xj)>>(uint(xk)%64)))-(mW+(mY+mX+int64(uint64(m1+(mZ+m0)+xj)>>(uint(xk)%64))))+1)) < uint64(ig+(ie-cq)) {
		goto aE
	}
	gZ = c0
	g0 = eg
	eh = bg
	ei = ef
	goto v
oM:
	bJ = bg
	O = bg
	aY = N
	aZ = bp
	D = bf
	R = ef
	goto h
oN:
	bJ = tF
	O = bg
	aY = N
	aZ = bp
	D = bf
	R = ef
	goto h
oP:
	gZ = c0
	g0 = eg
	eh = bg
	ei = ef
	goto v
aE:
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	PW = PV - 1
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(PW)
	if uint64(ie) <= uint64(eP) {
		goto oQ
	}
	if uint64(dl) <= uint64(ig+(eO-xp)) {
		eP = eP + dl
		ig = ig - dl
		goto oO
	}
	goto oP
oQ:
	gZ = c0
	g0 = eg
	eh = bg
	ei = ef
	goto v
mm:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g1 + 1
	PY = *(*int32)(unsafe.Add(a, _consts[10]))
	g2 = q + 16
	g3 = PY
	goto mn
mo:
	m.StepsLeft = b - 1
	Fn3986(m, g3, 16937516, g2)
	a = m.M
	b = m.StepsLeft
	P0 = m.G1
	if P0 == 1 {
		aN = g1
		aO = g2
		aP = kZ
		aQ = g3
		aR = k0
		aS = 10
		goto e
	}
	goto mp
mq:
	base.Wasm_trap_unreachable()
	for {
	}
ms:
	P3 = *(*int32)(unsafe.Add(a, _consts[11]))
	g4 = P3
	goto mt
mu:
	m.StepsLeft = b - 1
	Fn3986(m, g4, 16833898, 0)
	a = m.M
	b = m.StepsLeft
	P5 = m.G1
	if P5 == 1 {
		aN = k1
		aO = k2
		aP = k3
		aQ = g4
		aR = k4
		aS = 11
		goto e
	}
	goto mv
mw:
	base.Wasm_trap_unreachable()
	for {
	}
my:
	ej = tK - k5<<3
	tM = base.B2i32(uint64(ih) < uint64(ii))
	if tM == 0 {
		goto oR
	}
	eQ = xq << (uint(xw) % 64)
	tN = base.B2i32(uint64(eQ) <= uint64(xv-ih))
	if tN == 0 {
		goto oS
	}
	nh = 2147483648
	ni = 32
	xN = int64(uint64(xt+(xz+xB)+nh) >> (uint(ni) % 64))
	xO = xr + eQ
	xP = ne + xO
	xQ = xC + xE + int64(uint64(xG+(xF+xH)+nh)>>(uint(ni)%64))
	ek = ca + q + 31
	ij = 0
	ik = xy + (xN + (nf + ng))
oT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = ij + xP
	if uint64(xR) < uint64(ii) {
		goto aF
	}
	if uint64(ij+(ne+(xO+xQ+xu*(xx-xA)-ng-nf-xN)+1)) < uint64(ik+(xD+xQ+ih^-1)) {
		goto aF
	}
	bJ = ek
	O = ca
	aY = c1
	aZ = c2
	D = c3
	R = ej
	goto h
oR:
	bJ = tM
	O = ca
	aY = c1
	aZ = c2
	D = c3
	R = ej
	goto h
oS:
	bJ = tN
	O = ca
	aY = c1
	aZ = c2
	D = c3
	R = ej
	goto h
oU:
	tO = ek
	tP = ca
	tQ = ej
	goto mz
aF:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	P9 = P8 - 1
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(P9)
	if uint64(ii) <= uint64(xR) {
		goto oV
	}
	if uint64(eQ) <= uint64(ik+(-2-(xI+xJ+int64(uint64(xL+(xK+xM)+nh)>>(uint(ni)%64))+xs+xP))) {
		ij = ij + eQ
		ik = ik - eQ
		goto oT
	}
	goto oU
oV:
	bJ = ek
	O = ca
	aY = c1
	aZ = c2
	D = c3
	R = ej
	goto h
mA:
	t1 = bJ
oW:
	bK = aY
	cb = aZ
	cc = t1
	goto i
mB:
	bq = aM - k6
	goto mC
ar:
	if 0 <= R {
		goto aG
	}
	if base.B2i32(uint32(R) <= 4294967289)&base.B2i32(9 < bq) != 0 {
		goto aG
	}
	if aM <= 0 {
		goto oX
	}
	if aM != 0 {
		goto oY
	}
oZ:
	tT = aM + D
	Qd = 46
	*(*uint8)(unsafe.Add(a, uint32(tT))) = uint8(Qd)
	tU = 0 - R
	if tU != 0 {
		goto o0
	}
o1:
	bK = aY
	cb = aZ
	cc = O + 1
	goto i
mD:
	base.MemoryCopy(m, D, q+32, O)
	goto mE
mF:
	base.MemoryFill(m, O+D, int32(48), R)
	goto mG
aG:
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Qe)
	if co < 0 {
		goto o2
	}
	k7 = 18
o3:
	if O < k7 {
		goto o4
	}
	g5 = k7
o5:
	if 2 <= O {
		goto o6
	}
	el = 1
o7:
	tW = el + D
	Qg = 101
	*(*uint8)(unsafe.Add(a, uint32(tW))) = uint8(Qg)
	if g5+R <= 0 {
		goto o8
	}
	tX = 43
o9:
	*(*uint8)(unsafe.Add(a, uint32(tW)+1)) = uint8(tX)
	k8 = el + 2
	if bq <= 99 {
		goto pa
	}
	tY = base.I32_div_u_s(bq, int32(100))
	Qh = tY + 48
	*(*uint8)(unsafe.Add(a, uint32(k8+D))) = uint8(Qh)
	tZ = el + 3
	k9 = tY*-100 + bq
	if k9 < 10 {
		goto pb
	}
	la = k9
	lb = tZ
pc:
	t0 = base.I32_div_u_s(la, int32(10))
	Qi = t0 + 48
	*(*uint8)(unsafe.Add(a, uint32(lb+D))) = uint8(Qi)
	lc = t0*-10 + la
	g6 = lb + 1
aH:
	Qk = base.I32_rem_s(lc, int32(10))
	Ql = Qk + 48
	*(*uint8)(unsafe.Add(a, uint32(g6+D))) = uint8(Ql)
	t1 = g6 + 1
	goto oW
oX:
	Qc = 11824
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(Qc)
	tR = D + 2
	tS = 0 - aM
	if tS != 0 {
		goto pd
	}
pe:
	if O != 0 {
		goto pf
	}
pg:
	bK = aY
	cb = aZ
	cc = 2 - R
	goto i
pd:
	base.MemoryFill(m, tR, int32(48), tS)
	goto pe
pf:
	base.MemoryCopy(m, tR-aM, q+32, O)
	goto pg
oY:
	base.MemoryCopy(m, D, q+32, aM)
	goto oZ
o0:
	base.MemoryCopy(m, tT+1, q+32+aM, tU)
	goto o1
o2:
	k7 = 17
	goto o3
o4:
	g5 = O
	goto o5
o6:
	Qf = 46
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(Qf)
	tV = g5 - 1
	if tV != 0 {
		goto ph
	}
pi:
	el = g5 + 1
	goto o7
ph:
	base.MemoryCopy(m, D+2, q+32|1, tV)
	goto pi
o8:
	tX = 45
	goto o9
pb:
	Qj = 48
	*(*uint8)(unsafe.Add(a, uint32(tZ+D))) = uint8(Qj)
	lc = k9
	g6 = el + 4
	goto aH
pa:
	if 9 < bq {
		la = bq
		lb = k8
		goto pc
	}
	lc = bq
	g6 = k8
	goto aH
mH:
	Qn = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = Qn + (cc + cb)
	goto o
mI:
	m.G0 = q - -64
	goto as
co:
	g8 = *(*int32)(unsafe.Add(a, _consts[17]))
	t3 = base.B2i32(g8 != g7)
	if g8 != g7 {
		a0 = c4
		J = em
		a1 = c5
		S = en
		bL = t3
		T = eo
		bM = g8
		B = ep
		bi = eq
		goto g
	}
	g9 = t3
	ha = g8
	goto cp
cq:
	er = 0
	QC = m.G1
	if QC == 2 {
		goto pj
	}
	hb = c5
	bh = c4
	ld = er
	le = er
	c7 = er
	t4 = er
pk:
	QN = m.G1
	if QN == 2 {
		goto pl
	}
	es = er
pm:
	QU = m.G1
	if QU == 0 {
		goto pn
	}
	cd = t4
po:
	QW = m.G1
	t6 = 0
	if base.B2i32(QW == t6)|base.B2i32(es == t6) != 0 {
		goto pp
	}
	aT = hb
pq:
	Rz = m.G1
	if Rz != 0 {
		goto pr
	}
	et = base.B2i32(aT == 0)
ps:
	RA = m.G1
	if RA == 0 {
		goto pt
	}
	hg = et
	hh = c7
pu:
	RC = m.G1
	if hh != 0 {
		goto pv
	}
	ug = 1
pw:
	if ug != 0 {
		goto px
	}
	hj = aT
	ln = hg
py:
	Sc = m.G1
	if Sc == 0 {
		goto pz
	}
	br = hj
	hk = ln
	hl = hh
pA:
	Se = m.G1
	Sf = m.G1
	if Sf != 0 {
		goto pB
	}
	if hk != 0 {
		uC = br
		uD = hk
		goto pC
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	uw = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	hm = uw
	ux = base.B2i32(uint32(br) <= uint32(Sg-uw))
pD:
	if ux != 0 {
		goto pE
	}
	uy = 1
pF:
	if uy != 0 {
		goto pG
	}
	lo = hm
pH:
	Sl = m.G1
	if Sl == 0 {
		goto pI
	}
	uB = br
pJ:
	uC = uB
	uD = lo
pC:
	So = m.G1
	if So == 0 {
		goto pK
	}
	eu = uC
	hn = uD
	ho = hl
w:
	Sp = m.G1
	if base.B2i32(Sp == 0)|base.B2i32(es == 3) != 0 {
		goto pL
	}
pM:
	Sr = m.G1
	if Sr == 0 {
		goto pN
	}
aI:
	SB = m.G1
	if SB == 1 {
		r = c4
		s = em
		t = c5
		u = en
		v = g9
		w = ha
		x = ep
		y = eq
		z = 13
		goto a
	}
	goto cr
pj:
	QD = m.G2
	QE = m.G2
	QF = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(QD))) = QF - 24
	QG = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(QG)))
	QH = *(*int32)(unsafe.Add(a, uint32(c6)))
	QI = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	QJ = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	QK = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	QL = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	QM = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	hb = QM
	bh = QH
	ld = QL
	le = QI
	c7 = QK
	t4 = QJ
	goto pk
p:
	Ss = m.G2
	St = *(*int32)(unsafe.Add(a, uint32(Ss)))
	*(*int32)(unsafe.Add(a, uint32(St))) = hs
	Su = m.G2
	Sv = m.G2
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)))
	*(*int32)(unsafe.Add(a, uint32(Su))) = Sw + 4
	Sx = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(Sx)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bh
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = ld
	Sy = m.G2
	Sz = m.G2
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)))
	*(*int32)(unsafe.Add(a, uint32(Sy))) = SA + 24
	goto aI
pl:
	QO = m.G2
	QP = m.G2
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)))
	*(*int32)(unsafe.Add(a, uint32(QO))) = QQ - 4
	QR = m.G2
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	QT = *(*int32)(unsafe.Add(a, uint32(QS)))
	es = QT
	goto pm
pn:
	QV = m.G0
	t5 = QV - 16
	m.G0 = t5
	cd = t5
	goto po
pp:
	t7 = 0
	QX = m.G1
	if QX == 2 {
		goto pO
	}
	ce = hb
	lg = 1
	t8 = t7
pP:
	Q5 = m.G1
	if Q5 == 2 {
		goto pQ
	}
	lh = t7
pR:
	Rc = m.G1
	if Rc == 0 {
		goto pS
	}
	hd = lg
	he = t8
pT:
	Re = m.G1
	t9 = 0
	if base.B2i32(Re == t9)|base.B2i32(lh == t9) != 0 {
		goto pU
	}
	hf = hd
pV:
	Rh = m.G1
	if Rh == 0 {
		goto pW
	}
	li = hf
pX:
	Rm = m.G1
	if base.B2i32(Rm == 0)|base.B2i32(lh == 1) != 0 {
		goto pY
	}
pZ:
	Ro = m.G1
	if Ro == 0 {
		goto p0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Ry = m.G1
	if Ry == 1 {
		hp = hb
		hq = le
		hr = c7
		hs = 0
		goto p
	}
	aT = uf
	goto pq
pO:
	QY = m.G2
	QZ = m.G2
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ)))
	*(*int32)(unsafe.Add(a, uint32(QY))) = Q0 - 12
	Q1 = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(Q1)))
	Q2 = *(*int32)(unsafe.Add(a, uint32(lf)))
	Q3 = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	Q4 = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	ce = Q2
	lg = Q4
	t8 = Q3
	goto pP
aK:
	Rp = m.G2
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp)))
	*(*int32)(unsafe.Add(a, uint32(Rq))) = ue
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt + 4
	Ru = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(Ru)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ce
	*(*int32)(unsafe.Add(a, uint32(lj)+4)) = ud
	*(*int32)(unsafe.Add(a, uint32(lj)+8)) = he
	Rv = m.G2
	Rw = m.G2
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	*(*int32)(unsafe.Add(a, uint32(Rv))) = Rx + 12
	uf = 0
	goto aJ
pQ:
	Q6 = m.G2
	Q7 = m.G2
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)))
	*(*int32)(unsafe.Add(a, uint32(Q6))) = Q8 - 4
	Q9 = m.G2
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)))
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)))
	lh = Rb
	goto pR
pS:
	Rd = m.G0
	hc = Rd - 16
	m.G0 = hc
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = lg
	hd = hc + 12
	he = hc
	goto pT
pU:
	ua = 0
	m.StepsLeft = b - 1
	Rf = Fn7885(m, ce, hd, ua)
	a = m.M
	b = m.StepsLeft
	Rg = m.G1
	if Rg == 1 {
		ud = hd
		ue = ua
		goto aK
	}
	hf = Rf
	goto pV
pW:
	if !(0 <= hf) {
		Rl = *(*int32)(unsafe.Add(a, uint32(he)+12))
		li = Rl
		goto pX
	}
	Ri = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+1)))
	if Ri&4064 != 0 {
		goto p1
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(ce+20)))
	ub = Rj
p2:
	Rk = *(*int32)(unsafe.Add(a, uint32(ub+hf<<2)))
	m.G0 = he + 16
	uf = Rk
	goto aJ
p1:
	ub = ce + 16
	goto p2
pY:
	m.StepsLeft = b - 1
	Fn7886(m, ce, li)
	a = m.M
	b = m.StepsLeft
	uc = 1
	Rn = m.G1
	if Rn == uc {
		ud = li
		ue = uc
		goto aK
	}
	goto pZ
p0:
	base.Wasm_trap_unreachable()
	for {
	}
pr:
	et = le
	goto ps
pt:
	if et != 0 {
		eu = aT
		hn = et
		ho = c7
		goto w
	}
	if aT&3 != 0 {
		eu = aT
		hn = et
		ho = c7
		goto w
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if lk&31 != 5 {
		eu = aT
		hn = lk
		ho = c7
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aT
	RB = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	hg = lk
	hh = base.B2i32(RB == 0)
	goto pu
pv:
	ug = RC
	goto pw
px:
	RD = m.G1
	if base.B2i32(RD == 0)|base.B2i32(es == 1) != 0 {
		goto p3
	}
	hi = aT
p4:
	Sa = m.G1
	if Sa != 0 {
		goto p5
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = hi
	Sb = *(*int32)(unsafe.Add(a, uint32(hi)))
	us = Sb
p6:
	hj = hi
	ln = us
	goto py
p3:
	uh = 0
	RE = m.G1
	if RE == 2 {
		goto p7
	}
	cf = aT
	uj = uh
p8:
	RL = m.G1
	if RL == 2 {
		goto p9
	}
	uk = uh
qa:
	RS = m.G1
	if RS == 0 {
		goto qb
	}
	ll = uj
qc:
	RU = m.G1
	if RU == 0 {
		goto qd
	}
	lm = ll
qe:
	RW = m.G1
	ul = 0
	if base.B2i32(RW == ul)|base.B2i32(uk == ul) != 0 {
		goto qf
	}
	un = cf
qg:
	uo = un
qh:
	RZ = m.G1
	if RZ == 0 {
		goto qi
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ur = 1
	R9 = m.G1
	if R9 == ur {
		hp = aT
		hq = hg
		hr = hh
		hs = ur
		goto p
	}
	hi = uq
	goto p4
p7:
	RF = m.G2
	RG = m.G2
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	*(*int32)(unsafe.Add(a, uint32(RF))) = RH - 8
	RI = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(RI)))
	RJ = *(*int32)(unsafe.Add(a, uint32(ui)))
	RK = *(*int32)(unsafe.Add(a, uint32(ui)+4))
	cf = RJ
	uj = RK
	goto p8
qj:
	R0 = m.G2
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)))
	*(*int32)(unsafe.Add(a, uint32(R1))) = 0
	R2 = m.G2
	R3 = m.G2
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	*(*int32)(unsafe.Add(a, uint32(R2))) = R4 + 4
	R5 = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(R5)))
	*(*int32)(unsafe.Add(a, uint32(up))) = cf
	*(*int32)(unsafe.Add(a, uint32(up)+4)) = lm
	R6 = m.G2
	R7 = m.G2
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)))
	*(*int32)(unsafe.Add(a, uint32(R6))) = R8 + 8
	uq = 0
	goto aL
p9:
	RM = m.G2
	RN = m.G2
	RO = *(*int32)(unsafe.Add(a, uint32(RN)))
	*(*int32)(unsafe.Add(a, uint32(RM))) = RO - 4
	RP = m.G2
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)))
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)))
	uk = RR
	goto qa
qb:
	RT = *(*int32)(unsafe.Add(a, uint32(cf)))
	ll = base.B2i32(RT&18432 == 2048)
	goto qc
qd:
	if ll != 0 {
		uo = cf
		goto qh
	}
	m.StepsLeft = b - 1
	RV = Fn6050(m, cf)
	a = m.M
	b = m.StepsLeft
	lm = RV
	goto qe
qf:
	um = 1
	m.StepsLeft = b - 1
	RX = Fn7525(m, lm, cf, um)
	a = m.M
	b = m.StepsLeft
	RY = m.G1
	if RY == um {
		goto qj
	}
	un = RX
	goto qg
qi:
	uq = uo
	goto aL
p5:
	us = hg
	goto p6
pz:
	ut = hj + 16
	if ln&8192 != 0 {
		goto qk
	}
	uu = ut
ql:
	uv = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	br = uv
	hk = base.B2i32(uv == 0)
	hl = uu
	goto pA
qk:
	Sd = *(*int32)(unsafe.Add(a, uint32(ut)))
	uu = Sd
	goto ql
pB:
	hm = hk
	ux = ld
	goto pD
pE:
	uy = Se
	goto pF
pG:
	Sh = m.G1
	if base.B2i32(Sh == 0)|base.B2i32(es == 2) != 0 {
		goto qm
	}
qn:
	Sj = m.G1
	if Sj != 0 {
		goto qo
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	uz = Sk
qp:
	lo = uz
	goto pH
qm:
	m.StepsLeft = b - 1
	Fn186(m, bh, br)
	a = m.M
	b = m.StepsLeft
	Si = m.G1
	if Si == 1 {
		hp = br
		hq = hm
		hr = hl
		hs = 2
		goto p
	}
	goto qn
qo:
	uz = hm
	goto qp
pI:
	if br != 0 {
		goto qq
	}
qr:
	Sn = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	uA = Sn + br
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = uA
	uB = uA
	goto pJ
qq:
	Sm = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	base.MemoryCopy(m, Sm+lo, hl, br)
	goto qr
pK:
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cd + 12
	m.G0 = cd + 16
	goto aI
pL:
	m.StepsLeft = b - 1
	Fn3989(m, eu, 5)
	a = m.M
	b = m.StepsLeft
	Sq = m.G1
	if Sq == 1 {
		hp = eu
		hq = hn
		hr = ho
		hs = 3
		goto p
	}
	goto pM
pN:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	uE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(uE)+40)))
	ht = uE
	hu = base.B2i32(SE != 1)
	goto ct
cu:
	if hu != 0 {
		bN = a0
		cg = a1
		lB = ht
		ch = hu
		ci = bi
		goto cG
	}
	uF = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	uG = base.B2i32(uF&-3 == 0)
	c9 = uF
	ev = uG
	hv = (uG | (bi ^ -1)) & 1
	goto cv
cw:
	if hv != 0 {
		bs = a1
		lu = hv
		goto cA
	}
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = uH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a1
	hw = B + 8
	hx = uH
	goto cx
cy:
	lp = 2
	SI = m.G1
	if SI == lp {
		goto qs
	}
	hz = c9
	lq = lp
	lr = hw
	ls = lp
qt:
	SR = m.G1
	SS = m.G1
	if SS == 2 {
		goto qu
	}
	uI = 0
qv:
	if base.B2i32(SR == 0)|base.B2i32(uI == 0) != 0 {
		goto qw
	}
	uK = hz
qx:
	S1 = m.G1
	if S1 == 0 {
		goto qy
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Tb = m.G1
	if Tb == 1 {
		r = a0
		s = J
		t = hw
		u = S
		v = c9
		w = ev
		x = B
		y = hx
		z = 14
		goto a
	}
	lt = uL
	goto cz
qs:
	SJ = m.G2
	SK = m.G2
	SL = *(*int32)(unsafe.Add(a, uint32(SK)))
	*(*int32)(unsafe.Add(a, uint32(SJ))) = SL - 16
	SM = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(SM)))
	SN = *(*int32)(unsafe.Add(a, uint32(hy)))
	SO = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	SP = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	SQ = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	hz = SN
	lq = SO
	lr = SP
	ls = SQ
	goto qt
qz:
	S2 = m.G2
	S3 = *(*int32)(unsafe.Add(a, uint32(S2)))
	*(*int32)(unsafe.Add(a, uint32(S3))) = uJ
	S4 = m.G2
	S5 = m.G2
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)))
	*(*int32)(unsafe.Add(a, uint32(S4))) = S6 + 4
	S7 = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(S7)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hz
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = lr
	*(*int32)(unsafe.Add(a, uint32(hA)+12)) = ls
	S8 = m.G2
	S9 = m.G2
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)))
	*(*int32)(unsafe.Add(a, uint32(S8))) = Ta + 16
	uL = 0
	goto aM
qu:
	ST = m.G2
	SU = m.G2
	SV = *(*int32)(unsafe.Add(a, uint32(SU)))
	*(*int32)(unsafe.Add(a, uint32(ST))) = SV - 4
	SW = m.G2
	SX = *(*int32)(unsafe.Add(a, uint32(SW)))
	SY = *(*int32)(unsafe.Add(a, uint32(SX)))
	uI = SY
	goto qv
qw:
	uJ = 0
	m.StepsLeft = b - 1
	SZ = Fn6414(m, hz, lq, lr, ls, uJ)
	a = m.M
	b = m.StepsLeft
	S0 = m.G1
	if S0 == 1 {
		goto qz
	}
	uK = SZ
	goto qx
qy:
	uL = uK
	goto aM
cB:
	if bs == 0 {
		goto aN
	}
	if bs&3 != 0 {
		goto aN
	}
	Te = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	ew = Te
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	lv = ew
	goto cC
aN:
	switch bs {
	case 0:
		uN = 18723716
		goto qA
	default:
	case 2:
		goto qB
	case 6:
		goto qC
	}
	if bs&1 != 0 {
		goto qD
	}
	uM = 18725212
qE:
	uN = uM
qA:
	Th = *(*int32)(unsafe.Add(a, uint32(uN)))
	ew = Th
	goto x
qC:
	Tg = *(*int32)(unsafe.Add(a, _consts[18]))
	ew = Tg
	goto x
qB:
	Tf = *(*int32)(unsafe.Add(a, _consts[19]))
	ew = Tf
	goto x
qD:
	uM = 18723644
	goto qE
cD:
	Tj = m.G1
	if Tj == 2 {
		goto qF
	}
	lx = bs
	hB = 16923111
	hC = B
qG:
	Tr = m.G1
	if Tr == 2 {
		goto qH
	}
	ly = 0
qI:
	Ty = m.G1
	if Ty == 0 {
		goto qJ
	}
qK:
	TA = m.G1
	uP = 0
	if base.B2i32(TA == uP)|base.B2i32(ly == uP) != 0 {
		goto qL
	}
	lz = hB
qM:
	TD = m.G1
	if base.B2i32(TD == 0)|base.B2i32(ly == 1) != 0 {
		goto qN
	}
qO:
	TF = m.G1
	if TF == 0 {
		goto qP
	}
qQ:
	TP = m.G1
	if TP == 1 {
		r = lv
		s = J
		t = bs
		u = S
		v = c9
		w = ev
		x = B
		y = lu
		z = 15
		goto a
	}
	goto cE
qF:
	Tk = m.G2
	Tl = m.G2
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)))
	*(*int32)(unsafe.Add(a, uint32(Tk))) = Tm - 12
	Tn = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(Tn)))
	To = *(*int32)(unsafe.Add(a, uint32(lw)))
	Tp = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	Tq = *(*int32)(unsafe.Add(a, uint32(lw)+8))
	lx = To
	hB = Tp
	hC = Tq
	goto qG
aO:
	TG = m.G2
	TH = *(*int32)(unsafe.Add(a, uint32(TG)))
	*(*int32)(unsafe.Add(a, uint32(TH))) = uS
	TI = m.G2
	TJ = m.G2
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)))
	*(*int32)(unsafe.Add(a, uint32(TI))) = TK + 4
	TL = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(TL)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lx
	*(*int32)(unsafe.Add(a, uint32(lA)+4)) = uR
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = hC
	TM = m.G2
	TN = m.G2
	TO = *(*int32)(unsafe.Add(a, uint32(TN)))
	*(*int32)(unsafe.Add(a, uint32(TM))) = TO + 12
	goto qQ
qH:
	Ts = m.G2
	Tt = m.G2
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)))
	*(*int32)(unsafe.Add(a, uint32(Ts))) = Tu - 4
	Tv = m.G2
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)))
	ly = Tx
	goto qI
qJ:
	Tz = m.G0
	uO = Tz - 16
	m.G0 = uO
	*(*int32)(unsafe.Add(a, uint32(uO)+12)) = hC
	goto qK
qL:
	m.StepsLeft = b - 1
	TB = Fn7441(m, hB, hC)
	a = m.M
	b = m.StepsLeft
	TC = m.G1
	if TC == 1 {
		uR = hB
		uS = 0
		goto aO
	}
	lz = TB
	goto qM
qN:
	m.StepsLeft = b - 1
	Fn196(m, lx, lz)
	a = m.M
	b = m.StepsLeft
	uQ = 1
	TE = m.G1
	if TE == uQ {
		uR = lz
		uS = uQ
		goto aO
	}
	goto qO
qP:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	TS = Fn187(m, bN, J, cg)
	a = m.M
	b = m.StepsLeft
	TT = m.G1
	if TT == 1 {
		r = bN
		s = J
		t = cg
		u = S
		v = lB
		w = ch
		x = B
		y = ci
		z = 16
		goto a
	}
	hD = TS
	goto cI
cJ:
	if hD != 0 {
		ao = bN
		ap = J
		aq = cg
		ar = S
		as = hD
		at = T
		au = ch
		Z = B
		av = ci
		goto c
	}
	TV = *(*int32)(unsafe.Add(a, _consts[6]))
	da = TV
	goto cK
cL:
	uT = 0
	m.StepsLeft = b - 1
	TX = Fn8618(m, cg, da, uT, uT)
	a = m.M
	b = m.StepsLeft
	TY = m.G1
	if TY == 1 {
		r = bN
		s = J
		t = cg
		u = S
		v = da
		w = ch
		x = B
		y = ci
		z = 17
		goto a
	}
	lC = TX
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = lC
	hE = B + 8
	goto cO
cP:
	lD = 0
	T1 = m.G1
	if T1 == 2 {
		goto qR
	}
	hF = hE
	uV = lD
qS:
	T8 = m.G1
	if T8 == 2 {
		goto qT
	}
	uW = lD
qU:
	Uf = m.G1
	if Uf == 0 {
		goto qV
	}
	cj = uV
	uY = lD
qW:
	Ug = m.G1
	if Ug == 0 {
		goto qX
	}
qY:
	Ui = m.G1
	uZ = 0
	if base.B2i32(Ui == uZ)|base.B2i32(uW == uZ) != 0 {
		goto qZ
	}
	lE = cj
q0:
	Ul = m.G1
	if Ul == 0 {
		goto q1
	}
q2:
	u0 = lE
q3:
	Um = m.G1
	if Um == 0 {
		goto q4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Uw = m.G1
	if Uw == 1 {
		r = bN
		s = J
		t = hE
		u = S
		v = da
		w = ch
		x = B
		y = ci
		z = 18
		goto a
	}
	lF = u2
	goto cQ
qR:
	T2 = m.G2
	T3 = m.G2
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)))
	*(*int32)(unsafe.Add(a, uint32(T2))) = T4 - 8
	T5 = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(T5)))
	T6 = *(*int32)(unsafe.Add(a, uint32(uU)))
	T7 = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	hF = T6
	uV = T7
	goto qS
q5:
	Un = m.G2
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)))
	*(*int32)(unsafe.Add(a, uint32(Uo))) = 0
	Up = m.G2
	Uq = m.G2
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)))
	*(*int32)(unsafe.Add(a, uint32(Up))) = Ur + 4
	Us = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(Us)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = hF
	*(*int32)(unsafe.Add(a, uint32(u1)+4)) = cj
	Ut = m.G2
	Uu = m.G2
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)))
	*(*int32)(unsafe.Add(a, uint32(Ut))) = Uv + 8
	u2 = 0
	goto aP
qT:
	T9 = m.G2
	Ua = m.G2
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)))
	*(*int32)(unsafe.Add(a, uint32(T9))) = Ub - 4
	Uc = m.G2
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)))
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)))
	uW = Ue
	goto qU
qV:
	uX = *(*int32)(unsafe.Add(a, uint32(hF)))
	cj = uX
	uY = base.B2i32(uX == 0)
	goto qW
qX:
	if uY != 0 {
		goto aQ
	}
	if cj&3 != 0 {
		goto aQ
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if Uh&31 == 5 {
		u0 = cj
		goto q3
	}
aQ:
	goto qY
qZ:
	m.StepsLeft = b - 1
	Uj = Fn6087(m, cj, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	Uk = m.G1
	if Uk == 1 {
		goto q5
	}
	lE = Uj
	goto q0
q1:
	*(*int32)(unsafe.Add(a, uint32(hF))) = lE
	goto q2
q4:
	u2 = u0
	goto aP
cS:
	hM = 0
	Uz = m.G1
	if Uz == 2 {
		goto q6
	}
	lG = ey
	ck = ez
	a2 = ex
	lH = hM
	u3 = hM
	dc = hM
q7:
	UK = m.G1
	if UK == 2 {
		goto q8
	}
	dd = hM
q9:
	UR = m.G1
	if UR == 0 {
		goto ra
	}
	hN = lG
	bt = u3
rb:
	UV = m.G1
	if hN != 0 {
		goto rc
	}
	u5 = 1
rd:
	if u5 != 0 {
		goto re
	}
rf:
	UZ = m.G1
	if UZ == 0 {
		goto rg
	}
	hO = hN
rh:
	U1 = m.G1
	if base.B2i32(U1 == 0)|base.B2i32(dd == 1) != 0 {
		goto ri
	}
	lI = hO
rj:
	U4 = m.G1
	if U4 == 0 {
		goto rk
	}
	hP = lI
rl:
	U5 = m.G1
	if base.B2i32(U5 == 0)|base.B2i32(dd == 2) != 0 {
		goto rm
	}
	de = hP
rn:
	VC = m.G1
	if VC == 0 {
		goto ro
	}
	hR = ck
rp:
	VE = m.G1
	if hR != 0 {
		goto rq
	}
	vi = 1
rr:
	if vi != 0 {
		goto rs
	}
	eA = de
rt:
	Wd = m.G1
	if Wd == 0 {
		goto ru
	}
	cn = eA
	lO = hR
	lP = dc
rv:
	Wg = m.G1
	Wh = m.G1
	if Wh != 0 {
		goto rw
	}
	if lP != 0 {
		goto aR
	}
	Wi = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	vw = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hS = vw
	vx = base.B2i32(uint32(cn) <= uint32(Wi-vw))
rx:
	if vx != 0 {
		goto ry
	}
	vy = 1
rz:
	if vy != 0 {
		goto rA
	}
	vA = hS
rB:
	Wn = m.G1
	if Wn == 0 {
		goto rC
	}
aR:
	Wq = m.G1
	if Wq == 0 {
		goto rD
	}
aS:
	Wr = m.G1
	if Wr == 0 {
		goto rE
	}
aT:
	WB = m.G1
	if WB == 1 {
		r = ex
		s = ey
		t = ez
		u = hG
		v = hH
		w = hJ
		x = hK
		y = hL
		z = 19
		goto a
	}
	goto cT
q6:
	UA = m.G2
	UB = m.G2
	UC = *(*int32)(unsafe.Add(a, uint32(UB)))
	*(*int32)(unsafe.Add(a, uint32(UA))) = UC - 24
	UD = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(UD)))
	UE = *(*int32)(unsafe.Add(a, uint32(db)))
	UF = *(*int32)(unsafe.Add(a, uint32(db)+8))
	UG = *(*int32)(unsafe.Add(a, uint32(db)+12))
	UH = *(*int32)(unsafe.Add(a, uint32(db)+16))
	UI = *(*int32)(unsafe.Add(a, uint32(db)+20))
	UJ = *(*int32)(unsafe.Add(a, uint32(db)+4))
	lG = UJ
	ck = UF
	a2 = UE
	lH = UI
	u3 = UG
	dc = UH
	goto q7
j:
	Ws = m.G2
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	*(*int32)(unsafe.Add(a, uint32(Wt))) = eE
	Wu = m.G2
	Wv = m.G2
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	*(*int32)(unsafe.Add(a, uint32(Wu))) = Ww + 4
	Wx = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(Wx)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a2
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = lH
	Wy = m.G2
	Wz = m.G2
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)))
	*(*int32)(unsafe.Add(a, uint32(Wy))) = WA + 24
	goto aT
q8:
	UL = m.G2
	UM = m.G2
	UN = *(*int32)(unsafe.Add(a, uint32(UM)))
	*(*int32)(unsafe.Add(a, uint32(UL))) = UN - 4
	UO = m.G2
	UP = *(*int32)(unsafe.Add(a, uint32(UO)))
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)))
	dd = UQ
	goto q9
ra:
	US = m.G0
	u4 = US - 16
	m.G0 = u4
	UT = *(*int32)(unsafe.Add(a, uint32(lG)+8))
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(UT)+41)))
	hN = base.B2i32(UU != 1)
	bt = u4
	goto rb
rc:
	u5 = UV
	goto rd
re:
	UW = m.G1
	u6 = 0
	if base.B2i32(UW == u6)|base.B2i32(dd == u6) != 0 {
		goto rF
	}
rG:
	UY = m.G1
	if UY == 0 {
		goto aS
	}
	goto rf
rF:
	m.StepsLeft = b - 1
	Fn192(m, a2, ck)
	a = m.M
	b = m.StepsLeft
	UX = m.G1
	if UX == 1 {
		eB = hN
		eC = ck
		eD = dc
		eE = 0
		goto j
	}
	goto rG
rg:
	U0 = *(*int32)(unsafe.Add(a, _consts[6]))
	hO = U0
	goto rh
ri:
	u7 = 0
	m.StepsLeft = b - 1
	U2 = Fn8618(m, ck, hO, u7, u7)
	a = m.M
	b = m.StepsLeft
	u8 = 1
	U3 = m.G1
	if U3 == u8 {
		eB = hO
		eC = ck
		eD = dc
		eE = u8
		goto j
	}
	lI = U2
	goto rj
rk:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = lI
	hP = bt + 4
	goto rl
rm:
	lJ = 0
	U6 = m.G1
	if U6 == 2 {
		goto rH
	}
	hQ = hP
	va = lJ
rI:
	Vd = m.G1
	if Vd == 2 {
		goto rJ
	}
	vb = lJ
rK:
	Vk = m.G1
	if Vk == 0 {
		goto rL
	}
	cl = va
	vd = lJ
rM:
	Vl = m.G1
	if Vl == 0 {
		goto rN
	}
rO:
	Vn = m.G1
	ve = 0
	if base.B2i32(Vn == ve)|base.B2i32(vb == ve) != 0 {
		goto rP
	}
	lK = cl
rQ:
	Vq = m.G1
	if Vq == 0 {
		goto rR
	}
rS:
	vf = lK
rT:
	Vr = m.G1
	if Vr == 0 {
		goto rU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	VB = m.G1
	if VB == 1 {
		eB = hP
		eC = ck
		eD = dc
		eE = 2
		goto j
	}
	de = vh
	goto rn
rH:
	U7 = m.G2
	U8 = m.G2
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)))
	*(*int32)(unsafe.Add(a, uint32(U7))) = U9 - 8
	Va = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(Va)))
	Vb = *(*int32)(unsafe.Add(a, uint32(u9)))
	Vc = *(*int32)(unsafe.Add(a, uint32(u9)+4))
	hQ = Vb
	va = Vc
	goto rI
rV:
	Vs = m.G2
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)))
	*(*int32)(unsafe.Add(a, uint32(Vt))) = 0
	Vu = m.G2
	Vv = m.G2
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)))
	*(*int32)(unsafe.Add(a, uint32(Vu))) = Vw + 4
	Vx = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(Vx)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = hQ
	*(*int32)(unsafe.Add(a, uint32(vg)+4)) = cl
	Vy = m.G2
	Vz = m.G2
	VA = *(*int32)(unsafe.Add(a, uint32(Vz)))
	*(*int32)(unsafe.Add(a, uint32(Vy))) = VA + 8
	vh = 0
	goto aU
rJ:
	Ve = m.G2
	Vf = m.G2
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)))
	*(*int32)(unsafe.Add(a, uint32(Ve))) = Vg - 4
	Vh = m.G2
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
	Vj = *(*int32)(unsafe.Add(a, uint32(Vi)))
	vb = Vj
	goto rK
rL:
	vc = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cl = vc
	vd = base.B2i32(vc == 0)
	goto rM
rN:
	if vd != 0 {
		goto aV
	}
	if cl&3 != 0 {
		goto aV
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if Vm&31 == 5 {
		vf = cl
		goto rT
	}
aV:
	goto rO
rP:
	m.StepsLeft = b - 1
	Vo = Fn6087(m, cl, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	Vp = m.G1
	if Vp == 1 {
		goto rV
	}
	lK = Vo
	goto rQ
rR:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = lK
	goto rS
rU:
	vh = vf
	goto aU
ro:
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = de
	VD = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	hR = base.B2i32(VD == 0)
	goto rp
rq:
	vi = VE
	goto rr
rs:
	VF = m.G1
	if base.B2i32(VF == 0)|base.B2i32(dd == 3) != 0 {
		goto rW
	}
	lN = de
rX:
	Wc = m.G1
	if Wc == 0 {
		goto rY
	}
rZ:
	eA = lN
	goto rt
rW:
	vj = 0
	VG = m.G1
	if VG == 2 {
		goto r0
	}
	cm = de
	vl = vj
r1:
	VN = m.G1
	if VN == 2 {
		goto r2
	}
	vm = vj
r3:
	VU = m.G1
	if VU == 0 {
		goto r4
	}
	lL = vl
r5:
	VW = m.G1
	if VW == 0 {
		goto r6
	}
	lM = lL
r7:
	VY = m.G1
	vn = 0
	if base.B2i32(VY == vn)|base.B2i32(vm == vn) != 0 {
		goto r8
	}
	vp = cm
r9:
	vq = vp
sa:
	V1 = m.G1
	if V1 == 0 {
		goto sb
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Wb = m.G1
	if Wb == 1 {
		eB = de
		eC = hR
		eD = dc
		eE = 3
		goto j
	}
	lN = vs
	goto rX
r0:
	VH = m.G2
	VI = m.G2
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	*(*int32)(unsafe.Add(a, uint32(VH))) = VJ - 8
	VK = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(VK)))
	VL = *(*int32)(unsafe.Add(a, uint32(vk)))
	VM = *(*int32)(unsafe.Add(a, uint32(vk)+4))
	cm = VL
	vl = VM
	goto r1
sc:
	V2 = m.G2
	V3 = *(*int32)(unsafe.Add(a, uint32(V2)))
	*(*int32)(unsafe.Add(a, uint32(V3))) = 0
	V4 = m.G2
	V5 = m.G2
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)))
	*(*int32)(unsafe.Add(a, uint32(V4))) = V6 + 4
	V7 = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(V7)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = cm
	*(*int32)(unsafe.Add(a, uint32(vr)+4)) = lM
	V8 = m.G2
	V9 = m.G2
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)))
	*(*int32)(unsafe.Add(a, uint32(V8))) = Wa + 8
	vs = 0
	goto aW
r2:
	VO = m.G2
	VP = m.G2
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)))
	*(*int32)(unsafe.Add(a, uint32(VO))) = VQ - 4
	VR = m.G2
	VS = *(*int32)(unsafe.Add(a, uint32(VR)))
	VT = *(*int32)(unsafe.Add(a, uint32(VS)))
	vm = VT
	goto r3
r4:
	VV = *(*int32)(unsafe.Add(a, uint32(cm)))
	lL = base.B2i32(VV&18432 == 2048)
	goto r5
r6:
	if lL != 0 {
		vq = cm
		goto sa
	}
	m.StepsLeft = b - 1
	VX = Fn6050(m, cm)
	a = m.M
	b = m.StepsLeft
	lM = VX
	goto r7
r8:
	vo = 1
	m.StepsLeft = b - 1
	VZ = Fn7525(m, lM, cm, vo)
	a = m.M
	b = m.StepsLeft
	V0 = m.G1
	if V0 == vo {
		goto sc
	}
	vp = VZ
	goto r9
sb:
	vs = vq
	goto aW
rY:
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = lN
	goto rZ
ru:
	vt = eA + 16
	We = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+1)))
	if We&32 != 0 {
		goto sd
	}
	vu = vt
se:
	vv = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	cn = vv
	lO = vu
	lP = base.B2i32(vv == 0)
	goto rv
sd:
	Wf = *(*int32)(unsafe.Add(a, uint32(vt)))
	vu = Wf
	goto se
rw:
	hS = lP
	vx = lH
	goto rx
ry:
	vy = Wg
	goto rz
rA:
	Wj = m.G1
	if base.B2i32(Wj == 0)|base.B2i32(dd == 4) != 0 {
		goto sf
	}
sg:
	Wl = m.G1
	if Wl != 0 {
		goto sh
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	vz = Wm
si:
	vA = vz
	goto rB
sf:
	m.StepsLeft = b - 1
	Fn186(m, a2, cn)
	a = m.M
	b = m.StepsLeft
	Wk = m.G1
	if Wk == 1 {
		eB = cn
		eC = lO
		eD = hS
		eE = 4
		goto j
	}
	goto sg
sh:
	vz = hS
	goto si
rC:
	if cn != 0 {
		goto sj
	}
sk:
	Wp = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = Wp + cn
	goto aR
sj:
	Wo = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	base.MemoryCopy(m, Wo+vA, lO, cn)
	goto sk
rD:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bt + 12
	goto aS
rE:
	m.G0 = bt + 16
	goto aT
cU:
	WE = *(*int32)(unsafe.Add(a, uint32(E)))
	eF = WE & 3145728
	goto cV
cW:
	vB = WF
	goto cX
cY:
	WG = m.G1
	if base.B2i32(WG == 0)|base.B2i32(V == 20) != 0 {
		goto sl
	}
	vQ = eF
sm:
	dg = vQ
	goto cZ
sl:
	hT = 0
	WH = m.G1
	if WH == 2 {
		goto sn
	}
	bv = E
	vC = hT
	vD = hT
	lQ = hT
so:
	WQ = m.G1
	if WQ == 2 {
		goto sp
	}
	lR = hT
sq:
	WX = m.G1
	if WX == 0 {
		goto sr
	}
	hV = vC
	lS = vD
ss:
	WZ = m.G1
	if hV != 0 {
		goto st
	}
	vG = 1
su:
	lT = 0
	W0 = m.G1
	if base.B2i32(W0 == lT)|base.B2i32(lR == lT) != 0 {
		goto sv
	}
	vH = lT
sw:
	if vH != 0 {
		goto sx
	}
	lU = lS
sy:
	W3 = m.G1
	if W3 == 0 {
		goto sz
	}
	hW = hV
	lV = lU
	lW = lQ
sA:
	W8 = m.G1
	if base.B2i32(W8 == 0)|base.B2i32(lR == 1) != 0 {
		goto sB
	}
	lX = hW
sC:
	Xb = m.G1
	if Xb == 0 {
		goto sD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Xm = m.G1
	if Xm == 1 {
		r = P
		s = K
		t = E
		u = U
		v = eF
		w = bu
		x = W
		y = an
		z = 20
		goto a
	}
	vQ = vP
	goto sm
sn:
	WI = m.G2
	WJ = m.G2
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)))
	*(*int32)(unsafe.Add(a, uint32(WI))) = WK - 16
	WL = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(WL)))
	WM = *(*int32)(unsafe.Add(a, uint32(hU)))
	WN = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	WO = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	WP = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	bv = WM
	vC = WP
	vD = WN
	lQ = WO
	goto so
aY:
	Xd = m.G2
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)))
	*(*int32)(unsafe.Add(a, uint32(Xe))) = vO
	Xf = m.G2
	Xg = m.G2
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)))
	*(*int32)(unsafe.Add(a, uint32(Xf))) = Xh + 4
	Xi = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(Xi)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bv
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = vL
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = vM
	*(*int32)(unsafe.Add(a, uint32(hX)+12)) = vN
	Xj = m.G2
	Xk = m.G2
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)))
	*(*int32)(unsafe.Add(a, uint32(Xj))) = Xl + 16
	vP = 0
	goto aX
sp:
	WR = m.G2
	WS = m.G2
	WT = *(*int32)(unsafe.Add(a, uint32(WS)))
	*(*int32)(unsafe.Add(a, uint32(WR))) = WT - 4
	WU = m.G2
	WV = *(*int32)(unsafe.Add(a, uint32(WU)))
	WW = *(*int32)(unsafe.Add(a, uint32(WV)))
	lR = WW
	goto sq
sr:
	WY = *(*int32)(unsafe.Add(a, uint32(bv)))
	vE = 127
	vF = int32(uint32(WY)>>22) & vE
	hV = base.B2i32(vF != vE)
	lS = vF
	goto ss
st:
	vG = WZ
	goto su
sv:
	vH = vG
	goto sw
sx:
	m.StepsLeft = b - 1
	W1 = Fn3561(m, bv)
	a = m.M
	b = m.StepsLeft
	W2 = m.G1
	if W2 == 1 {
		vL = hV
		vM = lS
		vN = lQ
		vO = 0
		goto aY
	}
	lU = W1
	goto sy
sz:
	vI = bv + 16
	m.StepsLeft = b - 1
	W4 = Fn3568(m, lU)
	a = m.M
	b = m.StepsLeft
	W5 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if W6&32 != 0 {
		goto sE
	}
	vJ = vI
sF:
	hW = vJ
	lV = W4
	lW = W5
	goto sA
sE:
	W7 = *(*int32)(unsafe.Add(a, uint32(vI)))
	vJ = W7
	goto sF
sB:
	m.StepsLeft = b - 1
	W9 = Fn7533(m, hW, lW, lV)
	a = m.M
	b = m.StepsLeft
	vK = 1
	Xa = m.G1
	if Xa == vK {
		vL = hW
		vM = lV
		vN = lW
		vO = vK
		goto aY
	}
	lX = W9
	goto sC
sD:
	Xc = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Xc&-3145729 | lX
	vP = lX
	goto aX
c0:
	eG = bu
	goto c1
c2:
	if eG != 0 {
		lY = dg
		lZ = eG
		goto aZ
	}
	Xp = base.B2i32(dg != 2097152)
	if dg != 2097152 {
		l4 = Xp
		bP = eG
		goto z
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(E)))
	eH = int32(uint32(Xq)>>22) & 127
	vR = *(*int32)(unsafe.Add(a, _consts[20]))
	Xr = base.B2i32(eH == vR)
	if eH == vR {
		lY = eH
		lZ = Xr
		goto aZ
	}
	hY = *(*int32)(unsafe.Add(a, _consts[21]))
	vS = base.B2i32(hY != eH)
	if hY != eH {
		l4 = vS
		bP = hY
		goto z
	}
	lY = vS
	lZ = hY
aZ:
	hZ = lY
	h0 = lZ
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn190(m, P, K, E)
	a = m.M
	b = m.StepsLeft
	Xt = m.G1
	if Xt == 1 {
		r = P
		s = K
		t = E
		u = U
		v = hZ
		w = h0
		x = W
		y = an
		z = 21
		goto a
	}
	goto c5
c6:
	vT = base.B2i32(an == 0)
	if an == 0 {
		wi = P
		wj = K
		mi = E
		wk = U
		wl = vT
		wm = V
		wn = bP
		wo = W
		wp = an
		goto df
	}
	l5 = vT
	h1 = 0
	goto c7
c8:
	vU = 0
	Xx = m.G1
	if Xx == 2 {
		goto sG
	}
	eI = E
	vW = vU
sH:
	XE = m.G1
	if XE == 2 {
		goto sI
	}
	vX = vU
sJ:
	XL = m.G1
	if XL == 0 {
		goto sK
	}
	h2 = vW
sL:
	XN = m.G1
	if h2 != 0 {
		goto sM
	}
	vY = 1
sN:
	l6 = 0
	XO = m.G1
	if base.B2i32(XO == l6)|base.B2i32(vX == l6) != 0 {
		goto sO
	}
	vZ = l6
sP:
	if vZ != 0 {
		goto sQ
	}
	mf = h2
sR:
	Yv = m.G1
	if Yv == 0 {
		goto sS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	YI = m.G1
	if YI == 1 {
		r = P
		s = K
		t = E
		u = U
		v = l5
		w = bP
		x = W
		y = h1
		z = 22
		goto a
	}
	dh = mg
	goto c9
sG:
	Xy = m.G2
	Xz = m.G2
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)))
	*(*int32)(unsafe.Add(a, uint32(Xy))) = XA - 8
	XB = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(XB)))
	XC = *(*int32)(unsafe.Add(a, uint32(vV)))
	XD = *(*int32)(unsafe.Add(a, uint32(vV)+4))
	eI = XC
	vW = XD
	goto sH
sT:
	Yz = m.G2
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)))
	*(*int32)(unsafe.Add(a, uint32(YA))) = 0
	YB = m.G2
	YC = m.G2
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	*(*int32)(unsafe.Add(a, uint32(YB))) = YD + 4
	YE = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(YE)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = eI
	*(*int32)(unsafe.Add(a, uint32(wg)+4)) = h2
	YF = m.G2
	YG = m.G2
	YH = *(*int32)(unsafe.Add(a, uint32(YG)))
	*(*int32)(unsafe.Add(a, uint32(YF))) = YH + 8
	mg = 0
	goto y
sI:
	XF = m.G2
	XG = m.G2
	XH = *(*int32)(unsafe.Add(a, uint32(XG)))
	*(*int32)(unsafe.Add(a, uint32(XF))) = XH - 4
	XI = m.G2
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)))
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)))
	vX = XK
	goto sJ
sK:
	XM = *(*int32)(unsafe.Add(a, uint32(eI)))
	h2 = XM & 3145728
	goto sL
sM:
	vY = XN
	goto sN
sO:
	vZ = vY
	goto sP
sQ:
	h3 = 0
	XP = m.G1
	if XP == 2 {
		goto sU
	}
	bw = eI
	v0 = h3
	v1 = h3
	l7 = h3
sV:
	XY = m.G1
	if XY == 2 {
		goto sW
	}
	l8 = h3
sX:
	X5 = m.G1
	if X5 == 0 {
		goto sY
	}
	h5 = v0
	l9 = v1
sZ:
	X7 = m.G1
	if h5 != 0 {
		goto s0
	}
	v4 = 1
s1:
	ma = 0
	X8 = m.G1
	if base.B2i32(X8 == ma)|base.B2i32(l8 == ma) != 0 {
		goto s2
	}
	v5 = ma
s3:
	if v5 != 0 {
		goto s4
	}
	mb = l9
s5:
	Yb = m.G1
	if Yb == 0 {
		goto s6
	}
	h6 = h5
	mc = mb
	md = l7
s7:
	Yg = m.G1
	if base.B2i32(Yg == 0)|base.B2i32(l8 == 1) != 0 {
		goto s8
	}
	me = h6
s9:
	Yj = m.G1
	if Yj == 0 {
		goto ta
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Yu = m.G1
	if Yu == 1 {
		goto sT
	}
	mf = wd
	goto sR
sU:
	XQ = m.G2
	XR = m.G2
	XS = *(*int32)(unsafe.Add(a, uint32(XR)))
	*(*int32)(unsafe.Add(a, uint32(XQ))) = XS - 16
	XT = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(XT)))
	XU = *(*int32)(unsafe.Add(a, uint32(h4)))
	XV = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	XW = *(*int32)(unsafe.Add(a, uint32(h4)+12))
	XX = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	bw = XU
	v0 = XX
	v1 = XV
	l7 = XW
	goto sV
a1:
	Yl = m.G2
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)))
	*(*int32)(unsafe.Add(a, uint32(Ym))) = wc
	Yn = m.G2
	Yo = m.G2
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)))
	*(*int32)(unsafe.Add(a, uint32(Yn))) = Yp + 4
	Yq = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(Yq)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bw
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = v9
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = wa
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = wb
	Yr = m.G2
	Ys = m.G2
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)))
	*(*int32)(unsafe.Add(a, uint32(Yr))) = Yt + 16
	wd = 0
	goto a0
sW:
	XZ = m.G2
	X0 = m.G2
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)))
	*(*int32)(unsafe.Add(a, uint32(XZ))) = X1 - 4
	X2 = m.G2
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)))
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	l8 = X4
	goto sX
sY:
	X6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	v2 = 127
	v3 = int32(uint32(X6)>>22) & v2
	h5 = base.B2i32(v3 != v2)
	l9 = v3
	goto sZ
s0:
	v4 = X7
	goto s1
s2:
	v5 = v4
	goto s3
s4:
	m.StepsLeft = b - 1
	X9 = Fn3561(m, bw)
	a = m.M
	b = m.StepsLeft
	Ya = m.G1
	if Ya == 1 {
		v9 = h5
		wa = l9
		wb = l7
		wc = 0
		goto a1
	}
	mb = X9
	goto s5
s6:
	v6 = bw + 16
	m.StepsLeft = b - 1
	Yc = Fn3568(m, mb)
	a = m.M
	b = m.StepsLeft
	Yd = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	if Ye&32 != 0 {
		goto tb
	}
	v7 = v6
tc:
	h6 = v7
	mc = Yc
	md = Yd
	goto s7
tb:
	Yf = *(*int32)(unsafe.Add(a, uint32(v6)))
	v7 = Yf
	goto tc
s8:
	m.StepsLeft = b - 1
	Yh = Fn7533(m, h6, md, mc)
	a = m.M
	b = m.StepsLeft
	v8 = 1
	Yi = m.G1
	if Yi == v8 {
		v9 = h6
		wa = mc
		wb = md
		wc = v8
		goto a1
	}
	me = Yh
	goto s9
ta:
	Yk = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = Yk&-3145729 | me
	wd = me
	goto a0
sS:
	if mf != 1048576 {
		goto td
	}
	wf = 1
te:
	mg = wf
	goto y
td:
	if mf != 2097152 {
		wf = 0
		goto te
	}
	Yw = *(*int32)(unsafe.Add(a, uint32(eI)))
	we = int32(uint32(Yw)>>22) & 127
	Yx = *(*int32)(unsafe.Add(a, _consts[20]))
	Yy = *(*int32)(unsafe.Add(a, _consts[21]))
	mg = base.B2i32(we == Yx) | base.B2i32(Yy == we)
	goto y
da:
	if dh != 0 {
		c = P
		bR = K
		by = E
		g = U
		a3 = dh
		k = V
		G = bP
		i = W
		l = h1
		goto q
	}
	h8 = 0
	goto db
dc:
	wh = 0
	m.StepsLeft = b - 1
	YL = Fn191(m, K, E, wh, wh)
	a = m.M
	b = m.StepsLeft
	YM = m.G1
	if YM == 1 {
		r = P
		s = K
		t = E
		u = U
		v = dh
		w = bP
		x = W
		y = h8
		z = 23
		goto a
	}
	mh = YL
	goto dd
de:
	m.G0 = Z + 16
	m.StepsLeft = b
	return
dg:
	wq = 0
	YQ = m.G1
	if YQ == 2 {
		goto tf
	}
	mk = mi
	h9 = 16945419
	ia = wq
tg:
	YY = m.G1
	if YY == 2 {
		goto th
	}
	ml = wq
ti:
	Y5 = m.G1
	if Y5 == 0 {
		goto tj
	}
tk:
	Y7 = m.G1
	ws = 0
	if base.B2i32(Y7 == ws)|base.B2i32(ml == ws) != 0 {
		goto tl
	}
	mm = h9
tm:
	Za = m.G1
	if base.B2i32(Za == 0)|base.B2i32(ml == 1) != 0 {
		goto tn
	}
to:
	Zc = m.G1
	if Zc == 0 {
		goto tp
	}
tq:
	Zm = m.G1
	if Zm == 1 {
		r = wi
		s = wj
		t = mi
		u = wk
		v = wl
		w = wn
		x = wo
		y = wp
		z = 24
		goto a
	}
	goto dh
tf:
	YR = m.G2
	YS = m.G2
	YT = *(*int32)(unsafe.Add(a, uint32(YS)))
	*(*int32)(unsafe.Add(a, uint32(YR))) = YT - 12
	YU = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(YU)))
	YV = *(*int32)(unsafe.Add(a, uint32(mj)))
	YW = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	YX = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	mk = YV
	h9 = YW
	ia = YX
	goto tg
a2:
	Zd = m.G2
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)))
	*(*int32)(unsafe.Add(a, uint32(Ze))) = wv
	Zf = m.G2
	Zg = m.G2
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)))
	*(*int32)(unsafe.Add(a, uint32(Zf))) = Zh + 4
	Zi = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(Zi)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mk
	*(*int32)(unsafe.Add(a, uint32(mn)+4)) = wu
	*(*int32)(unsafe.Add(a, uint32(mn)+8)) = ia
	Zj = m.G2
	Zk = m.G2
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)))
	*(*int32)(unsafe.Add(a, uint32(Zj))) = Zl + 12
	goto tq
th:
	YZ = m.G2
	Y0 = m.G2
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)))
	*(*int32)(unsafe.Add(a, uint32(YZ))) = Y1 - 4
	Y2 = m.G2
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)))
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)))
	ml = Y4
	goto ti
tj:
	Y6 = m.G0
	wr = Y6 - 16
	m.G0 = wr
	*(*int32)(unsafe.Add(a, uint32(wr)+12)) = ia
	goto tk
tl:
	m.StepsLeft = b - 1
	Y8 = Fn7441(m, h9, ia)
	a = m.M
	b = m.StepsLeft
	Y9 = m.G1
	if Y9 == 1 {
		wu = h9
		wv = 0
		goto a2
	}
	mm = Y8
	goto tm
tn:
	m.StepsLeft = b - 1
	Fn196(m, mk, mm)
	a = m.M
	b = m.StepsLeft
	wt = 1
	Zb = m.G1
	if Zb == wt {
		wu = mm
		wv = wt
		goto a2
	}
	goto to
tp:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, EU, EV, EW, EX, EY, as, EZ, E0, E1, E2, E3, E4, E5, E6, E7 int32
	var E8, E9, Fa, Fb, b0, ey, fR, tC, fS, tD, fT, ez, B, eA, eB, eC int32
	var eD, Fc, Fd, Fe, Ff, Fg, Fh, Fi, d, Fj, Fk, tE, i7, c, Fl, tF int32
	var tG, Fm, tH, tI, nj, i8, i9, Fn, fU, tJ, nk, nl, nm, Fo, tK, Fp int32
	var Fq, tL, tM, Fr, tN, tO, Fs, tP, tQ, tR, tS, ab, aJ, fV, ja, I int32
	var bl, bm, a0, a1, a2, ax, Ft, nn, Fu, Fv, tT, no, tU, tV, tW, dp int32
	var dq, Fw, Fx, jb, Fy, tX, Fz, jc, FA, FB, FC, FD, FE, jd, FF, FG int32
	var FH, aK, tY, tZ, FI, FJ, FK, FL, FM, FN, FO, t0, FP, FQ, t1, t2 int32
	var je, t3, cv, FR, FS, FT, np, t4, t5, fW, t6, t7, nq, t8, t9, FU int32
	var ua, ub, nr, FV, uc, FW, FX, ud, FY, FZ, F0, F1, F2, F3, F4, F5 int32
	var F6, F7, F8, F9, jf, Ga, Gb, Gc, ue, Gd, Ge, uf, Gf, eE, jg, eF int32
	var Gg, jh, Gh, ug, uh, ui, ns, uj, ji, fX, jj, Gi, uk, Gj, Gk, nt int32
	var Gl, jk, ul, jl, um, Gm, un, nu, uo, nv, jm, nw, Gn, up, Go, Gp int32
	var uq, eG, eH, bn, nx, Gq, ur, c3, b1, Gr, us, Gs, ut, uu, uv, Gt int32
	var uw, ny, nz, eI, dr, bo, Gu, Gv, Gw, nA, ux, Gx, b9, uy, Gy, uz int32
	var uA, uB, uC, Gz, GA, nB, nC, GB, uD, uE, uF, uG, GC, GD, nD, uH int32
	var uI, uJ, uK, uL, uM, GE, uN, nE, nF, nG, nH, nI, GF, GG, nJ, nK int32
	var nL, nM, nN, GH, GI, fY, nO, jn, fZ, jo, GJ, uO, nP, uP, GK, nQ int32
	var jp, bp, ds, eJ, GL, GM, GN, nR, uQ, GO, ca, uR, GP, uS, uT, uU int32
	var uV, GQ, GR, nS, nT, GS, uW, uX, uY, uZ, GT, GU, nU, u0, u1, u2 int32
	var u3, u4, GV, GW, u5, nV, nW, nX, nY, nZ, GX, GY, n0, n1, dt, du int32
	var dv, dw, GZ, u6, u7, jq, eK, jr, G3, f0, js, G4, u8, G5, G6, n2 int32
	var G7, u9, f1, eL, G8, G9, jt, n3, Ha, va, Hb, Hc, vb, f2, dx, aL int32
	var cw, c4, c5, c6, c7, Hd, He, vc, f3, ju, Hf, vd, n4, Hg, ve, n5 int32
	var n6, Hh, jv, n7, f4, Hi, n8, Hj, Hk, Hl, Hm, Hn, f5, Ho, Hp, Hq int32
	var Hr, Hs, n9, oa, jw, vf, vg, Ht, Hu, Hv, Hw, Hx, Hy, Hz, vh, HA int32
	var HB, ob, vi, HC, HD, HE, oc, od, HF, vj, HG, HH, vk, HI, HJ, HK int32
	var HL, HM, HN, HO, f6, HP, HQ, HR, vl, HS, dy, HT, vm, HU, HV, oe int32
	var HW, HX, HY, dz, jx, jy, f7, dA, HZ, of, og, H0, H1, oh, H2, ac int32
	var bq, eM, vn, J, vo, cb, bf, bg, bh, aM, H3, vp, oi, jz, H4, vq int32
	var vr, jA, jB, H5, vs, H6, H7, jC, H8, vt, vu, vv, vw, H9, Ia, f8 int32
	var jD, Ib, vx, Ic, Id, Ie, oj, If, jE, Ig, vy, Ih, Ii, vz, c8, ok int32
	var c9, Ij, Ik, f9, Il, vA, Im, In, Io, ol, Ip, jF, Iq, jG, Ir, vB int32
	var Is, It, dB, Iu, cx, Iv, vC, Iw, Ix, om, Iy, ga, Iz, IA, gb, IB int32
	var vD, IC, ID, IE, on, IF, jH, IG, oo, IH, vE, II, IJ, vF, gc, b2 int32
	var vG, IK, vH, da, aC, IL, vI, IM, vJ, vK, vL, IN, vM, op, oq, eN int32
	var dC, br, IO, IP, IQ, or, vN, IR, cc, vO, IS, vP, vQ, vR, vS, IT int32
	var IU, os, ot, IV, vT, vU, vV, vW, IW, IX, ou, vX, vY, vZ, v0, v1 int32
	var v2, IY, v3, ov, ow, ox, oy, oz, IZ, I0, oA, oB, oC, oD, oE, I1 int32
	var I2, gd, oF, jI, ge, jJ, I3, v4, oG, v5, I4, oH, jK, bs, dD, eO int32
	var I5, I6, I7, oI, v6, I8, cd, v7, I9, v8, v9, wa, wb, Ja, Jb, oJ int32
	var oK, Jc, wc, wd, we, wf, Jd, Je, oL, wg, wh, wi, wj, wk, Jf, Jg int32
	var wl, oM, oN, oO, oP, oQ, Jh, Ji, oR, oS, dE, dF, dG, dH, Jj, wm int32
	var wn, jL, eP, jM, Jk, gf, jN, Jl, wo, Jm, Jn, oT, Jo, wp, gg, eQ int32
	var Jp, Jq, jO, oU, Jr, wq, Js, Jt, wr, gh, eR, ap, bt, bu, bv, bw int32
	var bx, Ju, oV, Jv, Jw, ws, wt, wu, wv, gi, ww, oW, wx, wy, Jx, jP int32
	var eS, Jy, wz, Jz, JA, jQ, JB, wA, wB, oX, JC, wC, wD, jR, dI, JD int32
	var JE, jS, JF, wE, JG, jT, JH, JI, JJ, JK, JL, jU, JM, JN, JO, aN int32
	var wF, wG, JP, JQ, JR, JS, JT, JU, JV, wH, JW, JX, wI, wJ, jV, wK int32
	var cy, JY, JZ, J0, oY, wL, wM, gj, wN, wO, oZ, wP, wQ, J1, wR, wS int32
	var o0, J2, wT, J3, J4, wU, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke int32
	var Kf, Kg, jW, Kh, Ki, Kj, Kk, Kl, Km, gk, jX, Kn, wV, Ko, Kp, o1 int32
	var Kq, ad, o2, dJ, jY, aa, dK, db, ah, bi, ai, aj, Kr, jZ, o3, wW int32
	var j0, Ks, Kt, j1, Ku, Kv, Kw, gl, Kx, wX, Ky, wY, Kz, o4, KA, j2 int32
	var o5, wZ, o6, gm, KB, gn, o7, w0, o8, KC, j3, KD, KE, KF, KG, KH int32
	var j4, KI, KJ, KK, w1, w2, w3, KL, KM, KN, KO, KP, KQ, KR, o9, KS int32
	var KT, pa, w4, KU, j5, j6, pb, KV, w5, KW, KX, dc, KY, pc, KZ, K0 int32
	var K1, w6, K2, K3, w7, w8, w9, K4, K5, K6, K7, K8, K9, j7, La, Lb int32
	var Lc, xa, Ld, gp, Le, Lf, gq, Lg, xb, Lh, Li, Lj, pd, Lk, j8, Ll int32
	var Lm, xc, Ln, Lo, xd, aD, xe, Lp, j9, pe, xf, xg, xh, gr, eT, gs int32
	var Lq, Lr, gt, Ls, xi, Lt, Lu, Lv, pf, Lw, ka, Lx, pg, Ly, xj, Lz int32
	var LA, xk, aO, by, xl, LB, ph, LC, LD, pi, xm, dL, pj, xn, xo, xp int32
	var LE, kb, gu, eU, LF, xq, LG, LH, kc, LI, xr, xs, pk, pl, LJ, xt int32
	var xu, kd, ke, ce, LK, LL, xv, xw, LM, xx, pm, kf, bz, LN, xy, LO int32
	var LP, a5, LQ, pn, LR, LS, xz, kg, LT, xA, LU, LV, kh, LW, xB, xC int32
	var xD, LX, gv, ki, LY, xE, LZ, L0, po, L2, xF, gw, kj, L6, L9, kk int32
	var gx, Ma, xG, Mb, Mc, kl, Md, xH, xI, xJ, km, pp, kn, Me, gy, ko int32
	var Mf, xK, Mg, Mh, pq, Mi, bA, cz, bB, pr, bC, b3, bD, bE, bF, bG int32
	var bH, Mj, Mk, kp, Ml, Mm, Mn, kq, Mo, Mp, Mq, gz, Mr, xL, Ms, Mt int32
	var Mu, ps, Mv, kr, Mw, xM, Mx, My, bj, Mz, MA, ks, MB, MC, MD, kt int32
	var ME, gA, MF, MG, xN, xO, xP, pt, pu, pv, MH, MI, MJ, cA, aP, cB int32
	var pw, cC, cD, cE, cF, cG, cH, cI, MK, xQ, ML, xR, MM, px, xS, xT int32
	var xU, py, ku, MN, kv, xV, xW, kw, cJ, kx, pz, xX, xY, xZ, x0, MO int32
	var MP, MQ, MR, pA, x1, MS, ky, kz, kA, kB, kC, kD, kE, MT, pB, MU int32
	var MV, pC, MW, eV, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, MX int32
	var MY, MZ, x2, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, M0, M1 int32
	var kF, M2, M3, M4, C, a6, bI, eW, z, a7, ay, cK, U, V, P, R int32
	var M5, M6, kG, M7, M8, M9, kH, Na, x3, Nb, x4, Nc, Nd, kI, Ne, x5 int32
	var Nf, Ng, az, Nh, kJ, Ni, Nj, gM, Nk, x6, Nl, Nm, Nn, pO, No, kK int32
	var Np, x7, Nq, Nr, x8, dM, x9, Ns, Nt, gN, Nu, ya, Nv, Nw, Nx, pP int32
	var Ny, kL, Nz, kM, NA, yb, NB, NC, a3, ND, gO, NE, yc, NF, NG, dN int32
	var NH, NI, gP, NJ, yd, NK, NL, NM, pQ, NN, kN, NO, kO, NP, ye, NQ int32
	var NR, eX, NS, kP, NT, yf, NU, NV, kQ, NW, gQ, NX, yg, NY, NZ, dO int32
	var N0, N1, gR, N2, yh, N3, N4, N5, pR, N6, kR, N7, kS, cf, N8, yi int32
	var N9, Oa, kT, Ob, kU, Oc, yj, Od, Oe, kV, Of, kW, dd, Og, yk, Oh int32
	var Oi, de, Oj, dP, Ok, Ol, gS, Om, yl, On, Oo, Op, pS, Oq, kX, Or int32
	var ym, Os, Ot, kY, Ou, Ov, gT, Ow, yn, Ox, Oy, Oz, pT, OA, kZ, OB int32
	var yo, pU, pV, OC, yp, OD, OE, yq, aQ, aE, a8, bJ, yr, OF, pW, OG int32
	var OH, pX, ys, dQ, pY, yt, yu, yv, OI, k0, gU, eY, OJ, yw, OK, OL int32
	var k1, OM, yx, yy, pZ, p0, ON, yz, yA, k2, k3, cg, OO, OP, yB, yC int32
	var OQ, yD, k4, p1, bK, OR, yE, OS, OT, a9, OU, p2, OV, OW, yF, k5 int32
	var OX, yG, OY, OZ, k6, O0, yH, yI, yJ, O1, gV, k7, O2, yK, O3, O4 int32
	var p3, O5, gW, yL, k8, O6, O7, k9, gX, O8, yM, O9, Pa, la, Pb, yN int32
	var yO, lb, yP, p4, lc, Pc, gY, ld, Pd, yQ, Pe, Pf, p5, Pg, le, lf int32
	var gZ, g0, g1, Ph, yR, yS, Pi, yT, yU, S, eZ, df, e0, dg, Pj, cL int32
	var p6, p7, Pk, yV, yW, Pl, yX, p8, yY, Pm, e1, yZ, y0, p9, Pn, qa int32
	var y1, Po, y2, qb, y3, Pp, g2, y4, y5, y6, qc, g3, e2, g4, e3, y7 int32
	var y8, y9, e4, e5, e6, dR, e7, e8, lg, e9, ak, ch, fa, dh, g5, Pq int32
	var za, Pr, zb, qd, zc, Ps, qe, qf, bL, dS, fb, Pt, Pu, Pv, qg, zd int32
	var Pw, ci, ze, Px, zf, zg, zh, zi, Py, Pz, qh, qi, PA, zj, zk, zl int32
	var zm, PB, PC, qj, zn, zo, zp, zq, zr, zs, PD, zt, qk, ql, qm, qn int32
	var qo, PE, PF, qp, zu, qq, qr, qs, PG, PH, qt, g6, g7, lh, li, PI int32
	var zv, qu, zw, PJ, qv, lj, bM, dT, fc, PK, PL, PM, qw, zx, PN, cj int32
	var zy, PO, zz, zA, zB, zC, PP, PQ, qx, qy, PR, zD, zE, zF, zG, PS int32
	var PT, qz, zH, zI, zJ, zK, zL, PU, PV, zM, qA, qB, qC, qD, qE, PW int32
	var PX, qF, dU, dV, dW, dX, dY, PY, PZ, zN, lk, ll, P0, g8, lm, P1 int32
	var zO, P2, P3, qG, P4, zP, g9, fd, P5, P6, ln, qH, P7, zQ, P8, P9 int32
	var zR, ha, aq, at, hb, ba, cM, aF, aG, Qa, qI, Qb, Qc, qJ, zS, dZ int32
	var qK, zT, zU, zV, Qd, lo, hc, fe, Qe, zW, Qf, Qg, lp, Qh, zX, zY int32
	var qL, qM, Qi, zZ, z0, lq, hd, d0, Qj, Qk, ff, Ql, z1, Qm, lr, Qn int32
	var Qo, Qp, Qq, Qr, ls, Qs, Qt, Qu, aR, z2, z3, Qv, Qw, Qx, Qy, Qz int32
	var QA, QB, z4, QC, QD, z5, z6, lt, z7, cN, QE, QF, QG, qN, z8, z9 int32
	var he, Aa, Ab, qO, Ac, Ad, QH, Ae, Af, qP, QI, Ag, QJ, QK, Ah, QL int32
	var QM, QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, lu, QX, QY, QZ, Q0 int32
	var Q1, Q2, lv, hf, Q3, Ai, Q4, Q5, qQ, Q6, hg, lw, hh, hi, Q7, Q8 int32
	var lx, Q9, Aj, Ra, ly, Rb, Rc, Rd, Re, Rf, lz, Rg, Rh, Ri, aS, Ak int32
	var Al, Rj, Rk, Rl, Rm, Rn, Ro, Rp, Am, Rq, Rr, An, Ao, lA, Ap, cO int32
	var Rs, Rt, Ru, qR, Aq, Ar, hj, As, At, qS, Au, Av, Rv, Aw, Ax, qT int32
	var Rw, Ay, Rx, Ry, Az, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ int32
	var RK, lB, RL, RM, RN, RO, RP, RQ, AA, qU, am, qV, ck, RR, qW, RS int32
	var RT, qX, AB, d1, qY, AC, AD, AE, RU, lC, hk, RV, AF, RW, RX, lD int32
	var RY, AG, AH, qZ, RZ, AI, AJ, q0, di, R0, R1, hl, R2, AK, R3, R4 int32
	var R5, q1, AL, AM, R6, AN, hm, lE, R7, AO, q2, R8, AP, AQ, AR, lF int32
	var hn, ho, R9, AS, Sa, Sb, Sc, Sd, AT, lG, Se, Sf, q3, Sg, Sh, Si int32
	var Sj, Sk, hp, Sl, Sm, Sn, So, Sp, q4, q5, lH, AU, AV, Sq, Sr, Ss int32
	var St, Su, Sv, Sw, AW, Sx, Sy, q6, AX, Sz, SA, SB, q7, q8, SC, AY int32
	var SD, SE, AZ, SF, SG, SH, SI, SJ, SK, SL, hq, SM, SN, SO, A0, SP int32
	var d2, SQ, A1, SR, SS, q9, ST, SU, SV, d3, lI, lJ, hr, d4, SW, ra int32
	var rb, SX, SY, rc, SZ, bN, b4, d5, b5, aH, d6, S0, A2, hs, lK, S1 int32
	var A3, rd, S2, A4, A5, A6, A7, lL, ht, lM, fg, S3, A8, S4, S5, S6 int32
	var A9, lN, Ba, re, rf, rg, S7, S8, S9, Ta, Bb, lO, lP, hu, Tb, lQ int32
	var Tc, fh, Td, Te, rh, Tf, hv, hw, lR, lS, d7, hx, hy, hz, hA, hB int32
	var hC, hD, Tg, Bc, Bd, Th, Be, Bf, W, bb, fi, T, A, dj, fj, fk int32
	var cP, cl, cm, cQ, Ti, cR, Bg, Bh, Tj, Bi, ri, Bj, Tk, hE, Bk, Bl int32
	var rj, rk, Bm, Tl, Bn, rl, Bo, Tm, hF, Bp, Bq, rm, rn, hG, fl, hH int32
	var hI, hJ, fm, d8, fn, fo, fp, hK, an, fq, aA, hL, fr, hM, Tn, Br int32
	var To, Bs, ro, Bt, Tp, rp, lT, bO, d9, fs, Tq, Tr, Ts, rq, Bu, Tt int32
	var cn, Bv, Tu, Bw, Bx, By, Bz, Tv, Tw, rr, rs, Tx, BA, BB, BC, BD int32
	var Ty, Tz, rt, BE, BF, BG, BH, BI, TA, TB, BJ, ru, rv, rw, rx, ry int32
	var TC, TD, rz, lU, lV, lW, lX, lY, TE, BK, rA, hN, lZ, hO, l2, l3 int32
	var TF, BL, rB, BM, TG, rC, l4, bP, ea, ft, TH, TI, TJ, rD, BN, TK int32
	var co, BO, TL, BP, BQ, BR, BS, TM, TN, rE, rF, TO, BT, BU, BV, BW int32
	var TP, TQ, rG, BX, BY, BZ, B0, B1, TR, TS, B2, rH, rI, rJ, rK, rL int32
	var TT, TU, rM, fu, fv, fw, fx, fy, TV, TW, l5, TX, l6, TY, B3, TZ int32
	var T0, B4, hP, B5, T1, T2, l7, T3, B6, T4, T5, B7, aB, rN, rO, b6 int32
	var eb, bc, bd, T6, rP, T7, T8, rQ, B8, ec, rR, B9, Ca, Cb, T9, l8 int32
	var hQ, fz, Ua, Cc, Ub, Uc, l9, Ud, Cd, Ce, rS, rT, Ue, Cf, Cg, ma int32
	var hR, ed, Uf, Ug, fA, Uh, Ch, Ui, mb, Uj, Uk, Ul, Um, Un, mc, Uo int32
	var Up, Uq, aT, Ci, Cj, Ur, Us, Ut, Uu, Uv, Uw, Ux, Ck, Uy, Uz, Cl int32
	var Cm, md, Cn, cS, UA, UB, UC, rU, Co, Cp, hS, Cq, Cr, rV, Cs, Ct int32
	var UD, Cu, Cv, rW, UE, Cw, UF, UG, Cx, UH, UI, UJ, UK, UL, UM, UN int32
	var UO, UP, UQ, UR, US, me, UT, UU, UV, UW, UX, UY, hT, mf, UZ, Cy int32
	var U0, U1, rX, U2, mg, hU, hV, hW, U3, U4, mh, U5, Cz, U6, mi, U7 int32
	var U8, U9, Va, Vb, mj, Vc, Vd, Ve, aU, CA, CB, Vf, Vg, Vh, Vi, Vj int32
	var Vk, Vl, CC, Vm, Vn, CD, CE, mk, CF, cT, Vo, Vp, Vq, rY, CG, CH int32
	var hX, CI, CJ, rZ, CK, CL, Vr, CM, CN, r0, Vs, CO, Vt, Vu, CP, Vv int32
	var Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, VF, VG, ml, VH, VI, VJ, VK int32
	var VL, VM, CQ, r1, mm, b7, cU, VN, r2, VO, VP, CR, CS, CT, CU, hY int32
	var CV, r3, CW, CX, VQ, mn, fB, VR, CY, VS, VT, mo, VU, CZ, C0, r4 int32
	var VV, C1, C2, r5, hZ, VW, VX, h0, VY, C3, VZ, V0, V1, r6, C4, C5 int32
	var V2, C6, h1, mp, V3, C7, r7, V4, C8, C9, Da, h2, mq, h3, h4, V5 int32
	var Db, V6, V7, V8, V9, Dc, r8, Wa, mr, Wb, Wc, Wd, We, Wf, Wg, cp int32
	var Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, r9, ms, bQ, sa, sb, sc, sd int32
	var se, sf, Wq, Wr, Ws, Wt, Wu, Wv, Ww, sg, Wx, Dd, sh, Wy, Wz, WA int32
	var WB, WC, h5, WD, WE, WF, WG, WH, si, sj, mt, De, Df, WI, WJ, WK int32
	var WL, WM, WN, WO, Dg, WP, WQ, sk, Dh, WR, WS, WT, sl, sm, WU, Di int32
	var WV, WW, Dj, WX, WY, WZ, W0, W1, W2, W3, h6, W4, W5, W6, Dk, W7 int32
	var fC, W8, Dl, W9, Xa, sn, Xb, Xc, Xd, ee, ef, mu, so, Xe, Xf, Dm int32
	var Xg, Xh, Dn, Do, Dp, Dq, Dr, Xi, Xj, Xk, Xl, Xm, Xn, cq, Xo, Xp int32
	var Xq, Ds, Xr, sp, Xs, bR, eg, eh, b8, Xt, Dt, h7, mv, Xu, Du, sq int32
	var Xv, Dv, Dw, Dx, Dy, mw, mx, h8, fD, fE, Xw, Dz, Xx, Xy, Xz, DA int32
	var my, DB, sr, ss, st, XA, XB, XC, XD, DC, h9, mz, mA, XE, mB, XF int32
	var fF, XG, XH, su, XI, ia, mC, ib, ic, dk, id, ie, ig, ih, ii, ij int32
	var ik, il, im, XJ, XK, mD, XL, DD, XM, mE, XN, XO, XP, XQ, XR, mF int32
	var XS, XT, XU, aV, DE, DF, XV, XW, XX, XY, XZ, X0, X1, DG, X2, X3 int32
	var DH, DI, mG, DJ, cV, X4, X5, X6, sv, DK, DL, in, DM, DN, sw, DO int32
	var DP, X7, DQ, DR, sx, X8, DS, X9, Ya, DT, Yb, Yc, Yd, Ye, Yf, Yg int32
	var Yh, Yi, Yj, Yk, Yl, Ym, mH, Yn, Yo, Yp, Yq, Yr, Ys, DU, ei, DV int32
	var mI, bk, ej, fG, mJ, fH, sy, mK, mL, mM, mN, mO, Yt, Yu, DW, io int32
	var mP, Yv, DX, sz, Yw, DY, DZ, ip, iq, Yx, Yy, ir, Yz, sA, YA, YB int32
	var YC, YD, YE, is, YF, YG, YH, YI, YJ, sB, sC, mQ, D0, D1, YK, YL int32
	var YM, YN, YO, YP, YQ, D2, YR, YS, sD, D3, YT, YU, YV, sE, sF, YW int32
	var D4, YX, YY, D5, YZ, Y0, Y1, Y2, Y3, Y4, Y5, it, Y6, Y7, Y8, D6 int32
	var Y9, ek, Za, D7, Zb, Zc, sG, Zd, Ze, Zf, el, mR, mS, iu, em, Zg int32
	var sH, sI, Zh, Zi, sJ, Zj, sK, D8, D9, sL, dl, Ea, Zk, Zl, Zm, Zn int32
	var sM, Eb, Zo, mT, sN, sO, sP, sQ, sR, sS, Zp, sT, Zq, Zr, Ec, dm int32
	var dn, Zs, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var Zt, Zu, Zv, Zw, Zx, Zy, au, Zz, ZA, ZB int32
	var iv, ZC, ZD, ZE, ZF, ZG, fI, fJ, fK, fL, fM, aW, O, K, L, N float64
	var ZH, sU, ZI, Ed, ZJ, iw, sV, sW, ix, ZK, iy, sX, en, do, be, ZL float64
	var iz, sY, sZ, iA, ZM, iB, s0, eo, bS, ZN, s1, ZO, Ee, Ef, ep, Eg float64
	var iC, mU, X, eq, Eh, mV, Ei, Ej, Ek, s2, s3, ao, Y, El, mW, ZP float64
	var fN, iD, ZQ, s4, s5, Em, s6, fO, En, mX, mY, mZ, m0, Eo, m1, Ep float64
	var Eq, Er, Es, aI, iE, s7, a4, bT, bU, bV, bW, bX, cr, cs, cW, cX float64
	var cY, er, m2, m3, Et, m4, Eu, Ev, m5, m6, m7, Ew, s8, s9, ta, tb float64
	var m8, iF, iG, iH, iI, iJ, tc, td, te, tf, tg, Q, E, F, G, H float64
	var ZR, iK, th, ti, iL, ZS, iM, tj, es, aX, ZT, tk, ZU, Ex, ZV, tl float64
	var ZW, Ey, m9, iN, iO, iP, iQ, iR, ct, cu, bY, ae, af, et, ar, ZX float64
	var iS, tm, na, iT, ZY, iU, tn, to, Ez, EA, iV, nb, tp, fP, tq, aY float64
	var aZ, ZZ, tr, Z0, EB, Z1, ts, Z2, EC, nc, Z3, tt, cZ, nd, iW, iX float64
	var iY, iZ, i0, Z4, tu, Z5, ED, ne, nf, ng, nh, ni, tv, t, u, v float64
	var w, x float64
	var Z6, fQ, av, Z7, i1, ag, al, bZ, c0, EE, EF, tw, i2, tx, D, Z8 float32
	var i3, c1, EG, ty, i4, Z, EH, tz, c2, EI, tA, i5, tB, Z9, i6, EJ float32
	var aaa, y float32
	var eu, EK, EL, ev, EM, EN, ew, EO, EP, ex, EQ, ER, ES, ET int64
	aw = 0
	iv = float64(0)
	EU = m.G1
	if EU == 2 {
		goto aW
	}
	b0 = l0
	ey = l1
	fR = aw
	tC = aw
	fS = aw
	tD = aw
	fT = aw
	ez = aw
	B = aw
	eA = aw
	eB = aw
	eC = aw
	eD = aw
	fI = iv
	fJ = iv
	fK = iv
	fL = iv
	fM = iv
	fQ = float32(0)
aX:
	Fc = m.G1
	if Fc == 2 {
		goto aY
	}
	d = aw
aZ:
	Fj = m.G1
	if Fj == 0 {
		goto a0
	}
	i7 = tC
	c = tD
a1:
	Fl = m.G1
	if Fl == 0 {
		goto a2
	}
	nj = i7
	i8 = fS
	i9 = fT
a3:
	Fn = m.G1
	if Fn == 0 {
		goto a4
	}
	nl = fR
	nm = nj
a5:
	Fo = m.G1
	tK = 0
	if base.B2i32(Fo == tK)|base.B2i32(d == tK) != 0 {
		goto a6
	}
a7:
	Fq = m.G1
	if Fq == 0 {
		goto a8
	}
	tL = nl
	tM = nm
a9:
	Fr = m.G1
	if Fr == 0 {
		goto ba
	}
	tQ = tM
	tR = i8
	tS = i9
bb:
	ab = b0
	aJ = ey
	fV = tL
	ja = tQ
	I = tR
	bl = tS
	bm = ez
	a0 = eA
	a1 = eB
	a2 = eC
	ax = eD
	aW = fI
	O = fJ
	K = fK
	L = fL
	N = fM
	av = fQ
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ft = m.G1
	if Ft != 0 {
		goto bc
	}
	nn = base.B2i32(aJ == 0)
bd:
	Fu = m.G1
	if Fu == 0 {
		goto be
	}
	dp = fV
	dq = nn
bf:
	Fw = m.G1
	if Fw == 0 {
		goto bg
	}
	jb = dq
bh:
	Fy = m.G1
	if jb != 0 {
		goto bi
	}
	tX = 1
bj:
	if tX != 0 {
		goto bk
	}
bl:
	Ge = m.G1
	if Ge == 0 {
		goto bm
	}
	eE = aJ
	jg = dp
	eF = jb
bn:
	Gg = m.G1
	if Gg == 0 {
		goto bo
	}
	jh = jg
bp:
	Gh = m.G1
	if Gh == 0 {
		goto bq
	}
	ji = eE
	fX = jh
	jj = bl
br:
	Gi = m.G1
	if base.B2i32(Gi == 0)|base.B2i32(d == 2) != 0 {
		goto bs
	}
	nt = eF
bt:
	Gl = m.G1
	if Gl == 0 {
		eG = ji
		eH = fX
		bn = nt
		nx = jj
		goto P
	}
	jk = ji
	ul = fX
	jl = nt
	um = jj
bu:
	Gm = m.G1
	if Gm == 0 {
		goto bv
	}
	nv = jk
	jm = ul
	nw = um
bw:
	Gn = m.G1
	if base.B2i32(Gn == 0)|base.B2i32(d == 3) != 0 {
		goto bx
	}
	uq = jl
by:
	eG = nv
	eH = jm
	bn = uq
	nx = nw
P:
	Gq = m.G1
	if Gq == 0 {
		goto bz
	}
	c3 = nx
	b1 = bm
bA:
	Gr = m.G1
	if eG != 0 {
		goto bB
	}
	us = 1
bC:
	if us != 0 {
		goto bD
	}
	fY = eG
	nO = eH
	jn = a0
	fZ = a1
	jo = a2
	ix = aW
bE:
	GJ = m.G1
	if GJ == 0 {
		goto bF
	}
	nQ = nO
	jp = c3
	bp = jn
	ds = jo
	eJ = ax
bG:
	GL = m.G1
	if base.B2i32(GL == 0)|base.B2i32(d == 6) != 0 {
		goto bH
	}
	iy = ix
bI:
	GN = m.G1
	if GN == 0 {
		goto bJ
	}
	nV = nQ
	nW = jp
	nX = bp
	nY = ds
	nZ = eJ
	sX = iy
bK:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(d == 7) != 0 {
		goto bL
	}
bM:
	n0 = nV
	n1 = nW
	dt = nX
	du = fZ
	dv = nY
	dw = nZ
	en = sX
Q:
	GZ = m.G1
	if GZ == 0 {
		goto bN
	}
	jq = fY
	eK = n0
	jr = n1
bO:
	G3 = m.G1
	if G3 == 0 {
		goto bP
	}
	f0 = jq
	js = jr
bQ:
	G4 = m.G1
	if base.B2i32(G4 == 0)|base.B2i32(d == 8) != 0 {
		goto bR
	}
	n2 = bn
bS:
	G7 = m.G1
	if G7 == 0 {
		f2 = f0
		dx = eK
		aL = n2
		cw = js
		c4 = dt
		c5 = du
		c6 = dv
		c7 = dw
		do = en
		goto j
	}
	u9 = f0
	f1 = n2
	eL = js
bT:
	G8 = m.G1
	if G8 == 0 {
		goto bU
	}
	jt = u9
	n3 = eL
bV:
	Ha = m.G1
	if base.B2i32(Ha == 0)|base.B2i32(d == 9) != 0 {
		goto bW
	}
	vb = f1
bX:
	f2 = jt
	dx = eK
	aL = vb
	cw = n3
	c4 = dt
	c5 = du
	c6 = dv
	c7 = dw
	do = en
j:
	Hd = m.G1
	if Hd == 0 {
		goto bY
	}
	jv = ab
	n7 = f2
	f4 = b1
	i1 = av
bZ:
	Hi = m.G1
	if base.B2i32(Hi == 0)|base.B2i32(d == 10) != 0 {
		goto b0
	}
	dy = n7
b1:
	HT = m.G1
	if HT == 0 {
		goto b2
	}
	jx = jv
	jy = dx
	f7 = aL
	dA = I
b3:
	HZ = m.G1
	if HZ == 0 {
		goto b4
	}
	og = jy
b5:
	H0 = m.G1
	if base.B2i32(H0 == 0)|base.B2i32(d == 11) != 0 {
		goto b6
	}
b7:
	oh = og
R:
	H2 = m.G1
	if H2 == 0 {
		goto b8
	}
	ac = jx
	bq = dy
	eM = oh
	vn = f7
	J = dA
	vo = cw
	cb = f4
	bf = c4
	bg = c5
	bh = c6
	aM = c7
	be = do
	ag = i1
b9:
	H3 = m.G1
	if H3 == 0 {
		goto ca
	}
	oi = vn
	jz = vo
cb:
	H4 = m.G1
	if H4 == 0 {
		goto cc
	}
	jA = oi
	jB = jz
cd:
	H5 = m.G1
	if base.B2i32(H5 == 0)|base.B2i32(d == 12) != 0 {
		goto ce
	}
	jC = jA
cf:
	H8 = m.G1
	if H8 == 0 {
		goto cg
	}
	vu = jC
ch:
	vv = vu
	vw = jB
ci:
	H9 = m.G1
	if H9 == 0 {
		goto cj
	}
	f8 = vv
	jD = vw
ck:
	Ib = m.G1
	if f8 != 0 {
		goto cl
	}
	vx = 1
cm:
	if vx != 0 {
		goto cn
	}
	jE = f8
co:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(d == 14) != 0 {
		goto cp
	}
	vz = bq
cq:
	c8 = vz
	ok = jE
	c9 = jD
S:
	Ij = m.G1
	if Ij == 0 {
		goto cr
	}
	f9 = ok
cs:
	Il = m.G1
	if f9 != 0 {
		goto ct
	}
	vA = 1
cu:
	if vA != 0 {
		goto cv
	}
	jF = f9
cw:
	Iq = m.G1
	if Iq == 0 {
		goto cx
	}
	jG = eM
cy:
	Ir = m.G1
	if base.B2i32(Ir == 0)|base.B2i32(d == 16) != 0 {
		goto cz
	}
	dB = jF
cA:
	Iu = m.G1
	if Iu == 0 {
		goto cB
	}
	cx = jG
cC:
	Iv = m.G1
	if base.B2i32(Iv == 0)|base.B2i32(d == 17) != 0 {
		goto cD
	}
	om = c8
cE:
	Iy = m.G1
	if Iy != 0 {
		goto cF
	}
	ga = om >> 1
cG:
	Iz = m.G1
	if Iz == 0 {
		goto cH
	}
	gb = c9
cI:
	IB = m.G1
	if gb != 0 {
		goto cJ
	}
	vD = 1
cK:
	if vD != 0 {
		goto cL
	}
	jH = gb
cM:
	IG = m.G1
	if IG != 0 {
		goto cN
	}
	oo = 0 - ga
cO:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(d == 19) != 0 {
		goto cP
	}
	vF = dB
cQ:
	gc = oo
	b2 = vF
	vG = jH
cR:
	IK = m.G1
	if IK == 0 {
		goto cS
	}
	da = vG
	aC = cb
cT:
	IL = m.G1
	if gc != 0 {
		goto cU
	}
	vI = 1
cV:
	if vI != 0 {
		goto cW
	}
	gd = gc
	oF = cx
	jI = bf
	ge = bg
	jJ = bh
	iA = be
cX:
	I3 = m.G1
	if I3 == 0 {
		goto cY
	}
	oH = oF
	jK = da
	bs = jI
	dD = jJ
	eO = aM
cZ:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(d == 22) != 0 {
		goto c0
	}
	iB = iA
c1:
	I7 = m.G1
	if I7 == 0 {
		goto c2
	}
	oM = oH
	oN = jK
	oO = bs
	oP = dD
	oQ = eO
	s0 = iB
c3:
	Jh = m.G1
	if base.B2i32(Jh == 0)|base.B2i32(d == 23) != 0 {
		goto c4
	}
c5:
	oR = oM
	oS = oN
	dE = oO
	dF = ge
	dG = oP
	dH = oQ
	eo = s0
T:
	Jj = m.G1
	if Jj == 0 {
		goto c6
	}
	jL = gd
	eP = oR
	jM = oS
c7:
	Jk = m.G1
	if Jk == 0 {
		goto c8
	}
	gf = jL
	jN = jM
c9:
	Jl = m.G1
	if base.B2i32(Jl == 0)|base.B2i32(d == 24) != 0 {
		goto da
	}
	oT = b2
db:
	Jo = m.G1
	if Jo == 0 {
		gh = gf
		eR = eP
		ap = oT
		bt = jN
		bu = dE
		bv = dF
		bw = dG
		bx = dH
		bS = eo
		goto k
	}
	wp = gf
	gg = oT
	eQ = jN
dc:
	Jp = m.G1
	if Jp == 0 {
		goto dd
	}
	jO = wp
	oU = eQ
de:
	Jr = m.G1
	if base.B2i32(Jr == 0)|base.B2i32(d == 25) != 0 {
		goto df
	}
	wr = gg
dg:
	gh = jO
	eR = eP
	ap = wr
	bt = oU
	bu = dE
	bv = dF
	bw = dG
	bx = dH
	bS = eo
k:
	Ju = m.G1
	if Ju != 0 {
		goto dh
	}
	oV = base.B2i32(ap == 0)
di:
	Jv = m.G1
	if Jv == 0 {
		goto dj
	}
	jP = oV
	eS = eR
dk:
	Jy = m.G1
	if base.B2i32(Jy == 0)|base.B2i32(d == 26) != 0 {
		goto dl
	}
	jQ = jP
dm:
	JB = m.G1
	if JB == 0 {
		goto dn
	}
	wB = jQ
	oX = eS
do:
	JC = m.G1
	if JC == 0 {
		goto dp
	}
	wD = wB
dq:
	jR = wD
	dI = oX
y:
	JD = m.G1
	if JD == 0 {
		goto dr
	}
	jS = jR
ds:
	JF = m.G1
	if jS != 0 {
		goto dt
	}
	wE = 1
du:
	if wE != 0 {
		goto dv
	}
dw:
	Kl = m.G1
	if Kl == 0 {
		goto dx
	}
	gk = jS
	jX = ap
dy:
	Kn = m.G1
	if base.B2i32(Kn == 0)|base.B2i32(d == 28) != 0 {
		goto dz
	}
	o1 = jX
dA:
	Kq = m.G1
	if Kq == 0 {
		ei = ac
		DV = gk
		mI = dI
		bk = o1
		ej = J
		fG = c
		mJ = d
		fH = bt
		sy = aC
		mK = B
		mL = bu
		mM = bv
		mN = bw
		mO = bx
		ne = bS
		nf = O
		ng = K
		nh = L
		ni = N
		tB = ag
		goto dB
	}
	ad = ac
	o2 = gk
	dJ = dI
	jY = o1
	aa = J
	dK = bt
	db = aC
	ah = bu
	bi = bv
	ai = bw
	aj = bx
	Ef = bS
	al = ag
dC:
	Kr = m.G1
	if Kr == 0 {
		goto dD
	}
	j0 = o2
	mU = Ef
	X = O
dE:
	Ks = m.G1
	if Ks == 0 {
		goto dF
	}
	j1 = j0
dG:
	Ku = m.G1
	if base.B2i32(Ku == 0)|base.B2i32(d == 29) != 0 {
		goto dH
	}
	gl = j1
dI:
	Kx = m.G1
	if gl != 0 {
		goto dJ
	}
	wX = 1
dK:
	if wX == 0 {
		o4 = gl
		goto U
	}
	Ky = m.G1
	if base.B2i32(Ky == 0)|base.B2i32(d == 30) != 0 {
		goto dL
	}
dM:
	o4 = gl
U:
	KA = m.G1
	if KA == 0 {
		goto dN
	}
	o6 = o4
	gm = jY
	s2 = mU
	s3 = K
	ao = L
	Y = N
dO:
	KB = m.G1
	if KB == 0 {
		goto dP
	}
	o8 = o6
	fN = s2
	iD = s3
dQ:
	KC = m.G1
	if base.B2i32(KC == 0)|base.B2i32(d == 31) != 0 {
		goto dR
	}
	gp = gm
dS:
	Le = m.G1
	if Le == 0 {
		goto dT
	}
	gq = o8
dU:
	Lg = m.G1
	if gq != 0 {
		goto dV
	}
	xb = 1
dW:
	if xb != 0 {
		goto dX
	}
	j8 = gq
dY:
	Ll = m.G1
	if Ll != 0 {
		goto dZ
	}
	s5 = base.F64_mul(iD, float64(2.13447717e+08))
d0:
	Lm = m.G1
	if base.B2i32(Lm == 0)|base.B2i32(d == 33) != 0 {
		goto d1
	}
	xd = j8
d2:
	aD = xd
	xe = gp
	Em = fN
	s6 = s5
d3:
	Lp = m.G1
	if Lp == 0 {
		goto d4
	}
	gr = dJ
	eT = xe
	gs = dK
	aI = Em
	iE = s6
d5:
	Lq = m.G1
	if Lq == 0 {
		goto d6
	}
	gt = db
d7:
	Ls = m.G1
	if gt != 0 {
		goto d8
	}
	xi = 1
d9:
	if xi != 0 {
		goto ea
	}
	ka = gt
eb:
	Lx = m.G1
	if Lx == 0 {
		goto ec
	}
	pg = gs
	s7 = iE
ed:
	Ly = m.G1
	if base.B2i32(Ly == 0)|base.B2i32(d == 35) != 0 {
		goto ee
	}
	xk = eT
ef:
	aO = xk
	by = pg
	xl = ka
	a4 = s7
eg:
	LB = m.G1
	if LB != 0 {
		goto eh
	}
	ph = base.B2i32(aO == 0)
ei:
	LC = m.G1
	if LC == 0 {
		goto ej
	}
	kb = ph
	gu = xl
	eU = bi
ek:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(d == 36) != 0 {
		goto el
	}
	kc = kb
em:
	LI = m.G1
	if LI == 0 {
		goto en
	}
	xs = kc
	pk = gu
	pl = eU
eo:
	LJ = m.G1
	if LJ == 0 {
		goto ep
	}
	xu = xs
eq:
	kd = xu
	ke = pk
	ce = pl
z:
	LK = m.G1
	if LK == 0 {
		goto er
	}
	pm = kd
	kf = aO
	bz = ke
es:
	LN = m.G1
	if base.B2i32(LN == 0)|base.B2i32(d == 37) != 0 {
		goto et
	}
	a5 = kf
eu:
	LQ = m.G1
	if LQ != 0 {
		goto ev
	}
	pn = base.B2i32(a5&1 == 0)
ew:
	LR = m.G1
	if LR == 0 {
		goto ex
	}
	kg = pn
ey:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(d == 38) != 0 {
		goto ez
	}
	kh = kg
eA:
	LW = m.G1
	if LW == 0 {
		goto eB
	}
	xC = kh
eC:
	xD = xC
eD:
	LX = m.G1
	if LX == 0 {
		goto eE
	}
	gv = xD
	ki = by
eF:
	LY = m.G1
	if base.B2i32(LY == 0)|base.B2i32(d == 39) != 0 {
		goto eG
	}
	po = a5
eH:
	L2 = m.G1
	if L2 == 0 {
		W = ad
		bb = aD
		fi = gv
		T = po
		A = aa
		dj = ki
		fj = bz
		fk = B
		cP = ah
		cl = ce
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	xF = gv
	gw = po
	kj = ki
eI:
	L6 = m.G1
	if L6 == 0 {
		goto eJ
	}
	kk = xF
	gx = ce
eK:
	Ma = m.G1
	if base.B2i32(Ma == 0)|base.B2i32(d == 40) != 0 {
		goto eL
	}
	kl = kk
eM:
	Md = m.G1
	if Md == 0 {
		goto eN
	}
	xI = kl
eO:
	xJ = xI
	km = gw
	pp = kj
	kn = gx
eP:
	Me = m.G1
	if Me == 0 {
		goto eQ
	}
	gy = xJ
	ko = pp
eR:
	Mf = m.G1
	if base.B2i32(Mf == 0)|base.B2i32(d == 41) != 0 {
		goto eS
	}
	pq = km
eT:
	Mi = m.G1
	if Mi == 0 {
		W = ad
		bb = aD
		fi = gy
		T = pq
		A = aa
		dj = ko
		fj = bz
		fk = B
		cP = ah
		cl = kn
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	bA = ad
	cz = aD
	bB = gy
	pr = pq
	bC = aa
	b3 = ko
	bD = bz
	bE = ah
	bF = kn
	bG = ai
	bH = aj
	bT = aI
	bU = X
	bV = a4
	bW = ao
	bX = Y
	bZ = al
V:
	Mj = m.G1
	if Mj == 0 {
		goto eU
	}
	kp = pr
eV:
	Ml = m.G1
	if base.B2i32(Ml == 0)|base.B2i32(d == 42) != 0 {
		goto eW
	}
	kq = kp
eX:
	Mo = m.G1
	if Mo == 0 {
		goto eY
	}
	gz = kq
eZ:
	Mr = m.G1
	if gz != 0 {
		goto e0
	}
	xL = 1
e1:
	if xL != 0 {
		goto e2
	}
	kr = gz
e3:
	Mw = m.G1
	if base.B2i32(Mw == 0)|base.B2i32(d == 44) != 0 {
		goto e4
	}
	bj = cz
e5:
	Mz = m.G1
	if Mz == 0 {
		goto e6
	}
	ks = kr
e7:
	MB = m.G1
	if base.B2i32(MB == 0)|base.B2i32(d == 45) != 0 {
		goto e8
	}
	kt = ks
e9:
	ME = m.G1
	if ME == 0 {
		goto fa
	}
	pu = kt
	pv = b3
fb:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(d == 46) != 0 {
		goto fc
	}
fd:
	MJ = m.G1
	if MJ == 0 {
		goto fe
	}
	cA = bA
	aP = bj
	cB = bB
	pw = pu
	cC = bC
	cD = pv
	cE = bD
	cF = bE
	cG = bF
	cH = bG
	cI = bH
	cr = bT
	cs = bU
	cW = bV
	cX = bW
	cY = bX
	c0 = bZ
W:
	MK = m.G1
	if MK == 0 {
		goto ff
	}
	kv = cA
	xV = aP
	xW = cB
	kw = pw
	cJ = cC
	kx = cD
	pz = cE
	xX = cF
	xY = cG
	xZ = cH
	x0 = cI
	Ew = cr
	s8 = cs
	s9 = cW
	ta = cX
	tb = cY
	EE = c0
fg:
	MO = m.G1
	if MO == 0 {
		goto fh
	}
	ky = xV
	kz = xW
	kA = B
	kB = xX
	kC = xY
	kD = xZ
	kE = x0
	m8 = Ew
	tw = EE
fi:
	MT = m.G1
	if base.B2i32(MT == 0)|base.B2i32(d == 47) != 0 {
		goto fj
	}
	pC = ky
fk:
	MW = m.G1
	if MW == 0 {
		dm = pC
		dn = c
		goto b
	}
	eV = kv
	gB = pC
	gC = kz
	gD = kw
	gE = cJ
	gF = kx
	gG = pz
	gH = kA
	gI = kB
	gJ = kC
	gK = kD
	gL = kE
	iF = m8
	iG = s8
	iH = s9
	iI = ta
	iJ = tb
	i2 = tw
A:
	MX = m.G1
	if base.B2i32(MX == 0)|base.B2i32(d == 48) != 0 {
		goto fl
	}
fm:
	MZ = m.G1
	if MZ == 0 {
		goto fn
	}
	x2 = eV
	pD = gB
	pE = gC
	pF = gD
	pG = gE
	pH = gF
	pI = gG
	pJ = gH
	pK = gI
	pL = gJ
	pM = gK
	pN = gL
	tc = iF
	td = iG
	te = iH
	tf = iI
	tg = iJ
	tx = i2
fo:
	M0 = m.G1
	if M0 == 0 {
		goto fp
	}
	kF = x2
fq:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(d == 49) != 0 {
		goto fr
	}
fs:
	M4 = m.G1
	if M4 == 0 {
		goto ft
	}
	C = kF
	a6 = pD
	bI = pE
	eW = pF
	z = pG
	a7 = pH
	ay = pI
	cK = pJ
	U = pK
	V = pL
	P = pM
	R = pN
	Q = tc
	E = td
	F = te
	G = tf
	H = tg
	D = tx
f:
	M5 = m.G1
	if M5 == 0 {
		goto fu
	}
	kG = eW
fv:
	M7 = m.G1
	if base.B2i32(M7 == 0)|base.B2i32(d == 50) != 0 {
		goto fw
	}
	kH = kG
fx:
	Na = m.G1
	if kH != 0 {
		goto fy
	}
	x3 = 1
fz:
	if x3 != 0 {
		goto fA
	}
fB:
	Nd = m.G1
	if Nd == 0 {
		goto fC
	}
	kI = kH
fD:
	Ne = m.G1
	if base.B2i32(Ne == 0)|base.B2i32(d == 52) != 0 {
		goto fE
	}
	az = cK
fF:
	Nh = m.G1
	if Nh != 0 {
		goto fG
	}
	kJ = base.B2i32(az == 0)
fH:
	Ni = m.G1
	if Ni == 0 {
		goto fI
	}
	gM = kJ
fJ:
	Nk = m.G1
	if gM != 0 {
		goto fK
	}
	x6 = 1
fL:
	if x6 != 0 {
		goto fM
	}
	kK = gM
fN:
	Np = m.G1
	if base.B2i32(Np == 0)|base.B2i32(d == 54) != 0 {
		goto fO
	}
	x8 = a6
fP:
	dM = x8
	x9 = kK
fQ:
	Ns = m.G1
	if Ns == 0 {
		goto fR
	}
	gN = x9
fS:
	Nu = m.G1
	if gN != 0 {
		goto fT
	}
	ya = 1
fU:
	if ya != 0 {
		goto fV
	}
	kL = gN
fW:
	Nz = m.G1
	if Nz == 0 {
		goto fX
	}
	kM = bI
fY:
	NA = m.G1
	if base.B2i32(NA == 0)|base.B2i32(d == 56) != 0 {
		goto fZ
	}
	a3 = kL
f0:
	ND = m.G1
	if ND == 0 {
		goto f1
	}
	gO = kM
f2:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(d == 57) != 0 {
		goto f3
	}
	dN = dM
f4:
	NH = m.G1
	if NH == 0 {
		goto f5
	}
	gP = a7
f6:
	NJ = m.G1
	if gP != 0 {
		goto f7
	}
	yd = 1
f8:
	if yd != 0 {
		goto f9
	}
	kN = gP
ga:
	NO = m.G1
	if NO == 0 {
		goto gb
	}
	kO = gO
gc:
	NP = m.G1
	if base.B2i32(NP == 0)|base.B2i32(d == 59) != 0 {
		goto gd
	}
	eX = kN
ge:
	NS = m.G1
	if NS == 0 {
		goto gf
	}
	kP = kO
gg:
	NT = m.G1
	if base.B2i32(NT == 0)|base.B2i32(d == 60) != 0 {
		goto gh
	}
	kQ = dN
gi:
	NW = m.G1
	if NW == 0 {
		goto gj
	}
	gQ = kP
gk:
	NX = m.G1
	if base.B2i32(NX == 0)|base.B2i32(d == 61) != 0 {
		goto gl
	}
	dO = kQ
gm:
	N0 = m.G1
	if N0 == 0 {
		goto gn
	}
	gR = ay
gp:
	N2 = m.G1
	if gR != 0 {
		goto gq
	}
	yh = 1
gr:
	if yh != 0 {
		goto gs
	}
	kR = gR
gt:
	N7 = m.G1
	if N7 == 0 {
		goto gu
	}
	kS = gQ
	cf = eX
gv:
	N8 = m.G1
	if base.B2i32(N8 == 0)|base.B2i32(d == 63) != 0 {
		goto gw
	}
	kT = kR
gx:
	Ob = m.G1
	if Ob == 0 {
		goto gy
	}
	kU = kS
gz:
	Oc = m.G1
	if base.B2i32(Oc == 0)|base.B2i32(d == 64) != 0 {
		goto gA
	}
	kV = dO
gB:
	Of = m.G1
	if Of == 0 {
		goto gC
	}
	kW = kU
	dd = kT
gD:
	Og = m.G1
	if base.B2i32(Og == 0)|base.B2i32(d == 65) != 0 {
		goto gE
	}
	de = kV
gF:
	Oj = m.G1
	if Oj != 0 {
		goto gG
	}
	dP = base.B2i32(az == 0)
gH:
	Ok = m.G1
	if Ok == 0 {
		goto gI
	}
	gS = az
gJ:
	Om = m.G1
	if gS != 0 {
		goto gK
	}
	yl = 1
gL:
	if yl != 0 {
		goto gM
	}
	kX = gS
gN:
	Or = m.G1
	if base.B2i32(Or == 0)|base.B2i32(d == 67) != 0 {
		goto gO
	}
	kY = a3
gP:
	Ou = m.G1
	if Ou == 0 {
		goto gQ
	}
	gT = kX
gR:
	Ow = m.G1
	if gT != 0 {
		goto gS
	}
	yn = 1
gT:
	if yn != 0 {
		goto gU
	}
	kZ = gT
gV:
	OB = m.G1
	if OB == 0 {
		goto gW
	}
	pU = cf
	pV = dd
gX:
	OC = m.G1
	if base.B2i32(OC == 0)|base.B2i32(d == 69) != 0 {
		goto gY
	}
	yq = de
gZ:
	aQ = yq
	aE = kY
	a8 = pU
	bJ = pV
	yr = kZ
g0:
	OF = m.G1
	if OF != 0 {
		goto g1
	}
	pW = base.B2i32(aQ == 0)
g2:
	OG = m.G1
	if OG == 0 {
		goto g3
	}
	k0 = pW
	gU = yr
	eY = V
g4:
	OJ = m.G1
	if base.B2i32(OJ == 0)|base.B2i32(d == 70) != 0 {
		goto g5
	}
	k1 = k0
g6:
	OM = m.G1
	if OM == 0 {
		goto g7
	}
	yy = k1
	pZ = gU
	p0 = eY
g8:
	ON = m.G1
	if ON == 0 {
		goto g9
	}
	yA = yy
ha:
	k2 = yA
	k3 = pZ
	cg = p0
B:
	OO = m.G1
	if OO == 0 {
		goto hb
	}
	k4 = aQ
	p1 = k2
	bK = k3
hc:
	OR = m.G1
	if base.B2i32(OR == 0)|base.B2i32(d == 71) != 0 {
		goto hd
	}
	a9 = k4
he:
	OU = m.G1
	if OU != 0 {
		goto hf
	}
	p2 = base.B2i32(a9&1 == 0)
hg:
	OV = m.G1
	if OV == 0 {
		goto hh
	}
	k5 = p2
hi:
	OX = m.G1
	if base.B2i32(OX == 0)|base.B2i32(d == 72) != 0 {
		goto hj
	}
	k6 = k5
hk:
	O0 = m.G1
	if O0 == 0 {
		goto hl
	}
	yI = k6
hm:
	yJ = yI
hn:
	O1 = m.G1
	if O1 == 0 {
		goto ho
	}
	gV = yJ
	k7 = bJ
hp:
	O2 = m.G1
	if base.B2i32(O2 == 0)|base.B2i32(d == 73) != 0 {
		goto hq
	}
	p3 = a9
hr:
	O5 = m.G1
	if O5 == 0 {
		S = p3
		eZ = gV
		df = k7
		e0 = bK
		dg = cg
		goto g
	}
	gW = p3
	yL = gV
	k8 = k7
hs:
	O6 = m.G1
	if O6 == 0 {
		goto ht
	}
	k9 = yL
	gX = cg
hu:
	O8 = m.G1
	if base.B2i32(O8 == 0)|base.B2i32(d == 74) != 0 {
		goto hv
	}
	la = k9
hw:
	Pb = m.G1
	if Pb == 0 {
		goto hx
	}
	yO = la
hy:
	lb = gW
	yP = yO
	p4 = k8
	lc = gX
hz:
	Pc = m.G1
	if Pc == 0 {
		goto hA
	}
	gY = yP
	ld = p4
hB:
	Pd = m.G1
	if base.B2i32(Pd == 0)|base.B2i32(d == 75) != 0 {
		goto hC
	}
	p5 = lb
hD:
	Pg = m.G1
	if Pg == 0 {
		S = p5
		eZ = gY
		df = ld
		e0 = bK
		dg = lc
		goto g
	}
	le = p5
	lf = gY
	gZ = ld
	g0 = bK
	g1 = lc
C:
	Ph = m.G1
	if Ph == 0 {
		goto hE
	}
	yT = le
	yU = lf
hF:
	S = yT
	eZ = yU
	df = gZ
	e0 = g0
	dg = g1
g:
	Pj = m.G1
	if Pj == 0 {
		goto hG
	}
	lg = eZ
	e9 = a8
	ak = df
	ch = e0
	fa = U
	dh = dg
	g5 = P
hH:
	Pq = m.G1
	if e9 != 0 {
		goto hI
	}
	za = 1
hJ:
	if za != 0 {
		goto hK
	}
	qt = lg
	g6 = e9
	g7 = fa
	lh = g5
	li = R
	iL = Q
hL:
	PI = m.G1
	if PI == 0 {
		goto hM
	}
	qv = qt
	lj = ch
	bM = g7
	dT = lh
	fc = li
hN:
	PK = m.G1
	if base.B2i32(PK == 0)|base.B2i32(d == 78) != 0 {
		goto hO
	}
	iM = iL
hP:
	PM = m.G1
	if PM == 0 {
		goto hQ
	}
	qA = qv
	qB = lj
	qC = bM
	qD = dT
	qE = fc
	tj = iM
hR:
	PW = m.G1
	if base.B2i32(PW == 0)|base.B2i32(d == 79) != 0 {
		goto hS
	}
hT:
	qF = qA
	dU = qB
	dV = qC
	dW = dh
	dX = qD
	dY = qE
	es = tj
X:
	PY = m.G1
	if PY == 0 {
		goto hU
	}
	lk = qF
	ll = g6
hV:
	P0 = m.G1
	if P0 == 0 {
		goto hW
	}
	g8 = lk
	lm = ll
hX:
	P1 = m.G1
	if base.B2i32(P1 == 0)|base.B2i32(d == 80) != 0 {
		goto hY
	}
	qG = aE
hZ:
	P4 = m.G1
	if P4 == 0 {
		ha = g8
		aq = qG
		at = lm
		hb = dU
		ba = dV
		cM = dW
		aF = dX
		aG = dY
		aX = es
		goto l
	}
	zP = g8
	g9 = qG
	fd = lm
h0:
	P5 = m.G1
	if P5 == 0 {
		goto h1
	}
	ln = zP
	qH = fd
h2:
	P7 = m.G1
	if base.B2i32(P7 == 0)|base.B2i32(d == 81) != 0 {
		goto h3
	}
	zR = g9
h4:
	ha = ln
	aq = zR
	at = qH
	hb = dU
	ba = dV
	cM = dW
	aF = dX
	aG = dY
	aX = es
l:
	Qa = m.G1
	if Qa != 0 {
		goto h5
	}
	qI = base.B2i32(aq == 0)
h6:
	Qb = m.G1
	if Qb == 0 {
		goto h7
	}
	lo = qI
	hc = hb
	fe = cM
h8:
	Qe = m.G1
	if base.B2i32(Qe == 0)|base.B2i32(d == 82) != 0 {
		goto h9
	}
	lp = lo
ia:
	Qh = m.G1
	if Qh == 0 {
		goto ib
	}
	zY = lp
	qL = hc
	qM = fe
ic:
	Qi = m.G1
	if Qi == 0 {
		goto id
	}
	z0 = zY
ie:
	lq = z0
	hd = qL
	d0 = qM
D:
	Qj = m.G1
	if Qj == 0 {
		goto ig
	}
	ff = lq
ih:
	Ql = m.G1
	if ff != 0 {
		goto ii
	}
	z1 = 1
ij:
	if z1 != 0 {
		goto ik
	}
il:
	Q1 = m.G1
	if Q1 == 0 {
		goto im
	}
	lv = aq
	hf = hd
in:
	Q3 = m.G1
	if base.B2i32(Q3 == 0)|base.B2i32(d == 84) != 0 {
		goto io
	}
	qQ = lv
ip:
	Q6 = m.G1
	if Q6 == 0 {
		qU = ff
		am = qQ
		qV = hf
		ck = d0
		goto iq
	}
	hg = ff
	lw = qQ
	hh = hf
	hi = d0
E:
	Q7 = m.G1
	if Q7 == 0 {
		goto ir
	}
	lx = lw
is:
	Q9 = m.G1
	if lx != 0 {
		goto it
	}
	Aj = 1
iu:
	if Aj != 0 {
		goto iv
	}
iw:
	RP = m.G1
	if RP == 0 {
		goto ix
	}
	AA = lx
iy:
	qU = hg
	am = AA
	qV = hh
	ck = hi
iq:
	RR = m.G1
	if RR == 0 {
		goto iz
	}
	qW = qU
iA:
	RS = m.G1
	if RS == 0 {
		goto iB
	}
	lC = qW
	hk = qV
iC:
	RV = m.G1
	if base.B2i32(RV == 0)|base.B2i32(d == 86) != 0 {
		goto iD
	}
	lD = lC
iE:
	RY = m.G1
	if RY == 0 {
		goto iF
	}
	AH = lD
	qZ = hk
iG:
	RZ = m.G1
	if RZ == 0 {
		goto iH
	}
	AJ = AH
iI:
	q0 = AJ
	di = qZ
Y:
	R0 = m.G1
	if R0 == 0 {
		goto iJ
	}
	hl = q0
iK:
	R2 = m.G1
	if hl != 0 {
		goto iL
	}
	AK = 1
iM:
	if AK != 0 {
		goto iN
	}
	AM = hl
iO:
	R6 = m.G1
	if R6 == 0 {
		goto iP
	}
	lF = C
	hn = S
	ho = AM
iQ:
	R9 = m.G1
	if ho != 0 {
		goto iR
	}
	AS = 1
iS:
	if AS != 0 {
		goto iT
	}
	lG = lF
iU:
	Se = m.G1
	if Se == 0 {
		goto iV
	}
	i3 = D
iW:
	Sf = m.G1
	if base.B2i32(Sf == 0)|base.B2i32(d == 89) != 0 {
		goto iX
	}
	d2 = hn
iY:
	SQ = m.G1
	if SQ == 0 {
		goto iZ
	}
	lI = lG
	lJ = ho
	hr = am
	d4 = z
i0:
	SW = m.G1
	if SW == 0 {
		goto i1
	}
	rb = lJ
i2:
	SX = m.G1
	if base.B2i32(SX == 0)|base.B2i32(d == 90) != 0 {
		goto i3
	}
i4:
	rc = rb
Z:
	SZ = m.G1
	if SZ == 0 {
		goto i5
	}
	bN = lI
	b4 = d2
	d5 = rc
	b5 = hr
	aH = d4
	d6 = di
	c1 = i3
c:
	S0 = m.G1
	if S0 == 0 {
		goto i6
	}
	lL = bN
	ht = d5
	lM = d6
	fg = ba
i7:
	S3 = m.G1
	if ht != 0 {
		goto i8
	}
	A8 = 1
i9:
	if A8 == 0 {
		lO = lL
		lP = ht
		hu = lM
		goto aa
	}
	S4 = m.G1
	if base.B2i32(S4 == 0)|base.B2i32(d == 91) != 0 {
		goto ja
	}
jb:
	S6 = m.G1
	if S6 == 0 {
		goto jc
	}
	re = lL
	rf = ht
	rg = lM
jd:
	S7 = m.G1
	if base.B2i32(S7 == 0)|base.B2i32(d == 92) != 0 {
		goto je
	}
jf:
	S9 = m.G1
	if S9 == 0 {
		goto jg
	}
	Bb = re
jh:
	lO = Bb
	lP = rf
	hu = rg
aa:
	Tb = m.G1
	if Tb == 0 {
		goto ji
	}
	lQ = lO
	m9 = aX
	ty = c1
jj:
	Tc = m.G1
	if base.B2i32(Tc == 0)|base.B2i32(d == 93) != 0 {
		goto jk
	}
	rh = b4
jl:
	Tf = m.G1
	if Tf == 0 {
		dm = rh
		dn = c
		goto b
	}
	hv = lQ
	hw = rh
	lR = lP
	lS = b5
	d7 = aH
	hx = at
	hy = ak
	hz = hu
	hA = fg
	hB = ck
	hC = aF
	hD = aG
	iN = m9
	iO = E
	iP = F
	iQ = G
	iR = H
	i4 = ty
F:
	Tg = m.G1
	if Tg == 0 {
		goto jm
	}
	Be = lR
	Bf = lS
jn:
	W = hv
	bb = hw
	fi = Be
	T = Bf
	A = d7
	dj = hx
	fj = hy
	fk = hz
	cP = hA
	cl = hB
	cm = hC
	cQ = hD
	ct = iN
	cu = iO
	bY = iP
	ae = iQ
	af = iR
	Z = i4
e:
	Ti = m.G1
	if Ti == 0 {
		goto jo
	}
	hK = fi
	an = dj
	fq = fj
	aA = fk
	hL = cP
	fr = cl
	hM = cm
	ar = bY
jp:
	Tn = m.G1
	if hK != 0 {
		goto jq
	}
	Br = 1
jr:
	if Br != 0 {
		goto js
	}
	rA = hK
	hN = fq
	lZ = hL
	hO = fr
	l2 = hM
	l3 = cQ
	iT = ct
jt:
	TF = m.G1
	if TF == 0 {
		goto ju
	}
	rC = rA
	l4 = hN
	bP = lZ
	ea = l2
	ft = l3
jv:
	TH = m.G1
	if base.B2i32(TH == 0)|base.B2i32(d == 96) != 0 {
		goto jw
	}
	iU = iT
jx:
	TJ = m.G1
	if TJ == 0 {
		goto jy
	}
	rH = rC
	rI = l4
	rJ = bP
	rK = ea
	rL = ft
	tn = iU
jz:
	TT = m.G1
	if base.B2i32(TT == 0)|base.B2i32(d == 97) != 0 {
		goto jA
	}
jB:
	rM = rH
	fu = rI
	fv = rJ
	fw = hO
	fx = rK
	fy = rL
	to = tn
ab:
	TV = m.G1
	if TV == 0 {
		goto jC
	}
	l5 = rM
	iV = to
	nb = cu
jD:
	TX = m.G1
	if TX == 0 {
		goto jE
	}
	l6 = l5
	tp = nb
jF:
	TY = m.G1
	if base.B2i32(TY == 0)|base.B2i32(d == 98) != 0 {
		goto jG
	}
	B4 = bb
jH:
	hP = B4
	B5 = l6
	fP = tp
jI:
	T1 = m.G1
	if T1 == 0 {
		goto jJ
	}
	l7 = B5
	tq = fP
jK:
	T3 = m.G1
	if base.B2i32(T3 == 0)|base.B2i32(d == 99) != 0 {
		goto jL
	}
	B7 = hP
jM:
	aB = B7
	rN = l7
	rO = fu
	b6 = fv
	eb = fw
	bc = fx
	bd = fy
	aY = iV
	aZ = tq
ac:
	T6 = m.G1
	if T6 != 0 {
		goto jN
	}
	rP = base.B2i32(aB == 0)
jO:
	T7 = m.G1
	if T7 == 0 {
		goto jP
	}
	l8 = rP
	hQ = rO
	fz = eb
jQ:
	Ua = m.G1
	if base.B2i32(Ua == 0)|base.B2i32(d == 100) != 0 {
		goto jR
	}
	l9 = l8
jS:
	Ud = m.G1
	if Ud == 0 {
		goto jT
	}
	Ce = l9
	rS = hQ
	rT = fz
jU:
	Ue = m.G1
	if Ue == 0 {
		goto jV
	}
	Cg = Ce
jW:
	ma = Cg
	hR = rS
	ed = rT
G:
	Uf = m.G1
	if Uf == 0 {
		goto jX
	}
	fA = ma
jY:
	Uh = m.G1
	if fA != 0 {
		goto jZ
	}
	Ch = 1
j0:
	if Ch != 0 {
		goto j1
	}
j2:
	UX = m.G1
	if UX == 0 {
		goto j3
	}
	hT = aB
	mf = hR
j4:
	UZ = m.G1
	if base.B2i32(UZ == 0)|base.B2i32(d == 102) != 0 {
		goto j5
	}
	rX = mf
j6:
	U2 = m.G1
	if U2 == 0 {
		r1 = hT
		mm = fA
		b7 = rX
		cU = ed
		goto j7
	}
	mg = hT
	hU = fA
	hV = rX
	hW = ed
H:
	U3 = m.G1
	if U3 == 0 {
		goto j8
	}
	mh = mg
j9:
	U5 = m.G1
	if mh != 0 {
		goto ka
	}
	Cz = 1
kb:
	if Cz != 0 {
		goto kc
	}
kd:
	VL = m.G1
	if VL == 0 {
		goto ke
	}
	CQ = hV
kf:
	r1 = mh
	mm = hU
	b7 = CQ
	cU = hW
j7:
	VN = m.G1
	if VN == 0 {
		goto kg
	}
	r2 = r1
kh:
	VO = m.G1
	if VO == 0 {
		goto ki
	}
	mn = r2
	fB = mm
kj:
	VR = m.G1
	if base.B2i32(VR == 0)|base.B2i32(d == 104) != 0 {
		goto kk
	}
	mo = mn
kl:
	VU = m.G1
	if VU == 0 {
		goto km
	}
	C0 = mo
	r4 = fB
kn:
	VV = m.G1
	if VV == 0 {
		goto ko
	}
	C2 = C0
kp:
	r5 = C2
	hZ = r4
ad:
	VW = m.G1
	if VW == 0 {
		goto kq
	}
	h0 = r5
kr:
	VY = m.G1
	if h0 != 0 {
		goto ks
	}
	C3 = 1
kt:
	if C3 != 0 {
		goto ku
	}
	C5 = h0
kv:
	V2 = m.G1
	if V2 == 0 {
		goto kw
	}
	h2 = W
	mq = C5
	h3 = hZ
	h4 = T
kx:
	V5 = m.G1
	if h3 != 0 {
		goto ky
	}
	Db = 1
kz:
	if Db != 0 {
		goto kA
	}
	r8 = mq
kB:
	Wa = m.G1
	if Wa == 0 {
		goto kC
	}
	mr = r8
	nc = aY
	tz = Z
kD:
	Wb = m.G1
	if base.B2i32(Wb == 0)|base.B2i32(d == 107) != 0 {
		goto kE
	}
	sp = mr
kF:
	Xs = m.G1
	if Xs == 0 {
		dm = sp
		dn = c
		goto b
	}
	bR = h2
	eg = sp
	eh = h3
	b8 = h4
	cZ = nc
	c2 = tz
d:
	Xt = m.G1
	if Xt == 0 {
		goto kG
	}
	mw = bR
	mx = eg
	h8 = eh
	fD = aA
	fE = b6
kH:
	Xw = m.G1
	if h8 != 0 {
		goto kI
	}
	Dz = 1
kJ:
	if Dz == 0 {
		h9 = mw
		mz = mx
		mA = h8
		goto ae
	}
	Xx = m.G1
	if base.B2i32(Xx == 0)|base.B2i32(d == 108) != 0 {
		goto kK
	}
kL:
	Xz = m.G1
	if Xz == 0 {
		goto kM
	}
	sr = mw
	ss = mx
	st = h8
kN:
	XA = m.G1
	if base.B2i32(XA == 0)|base.B2i32(d == 109) != 0 {
		goto kO
	}
kP:
	XC = m.G1
	if XC == 0 {
		goto kQ
	}
	DC = ss
kR:
	h9 = sr
	mz = DC
	mA = st
ae:
	XE = m.G1
	if XE == 0 {
		goto kS
	}
	mB = mz
	nd = cZ
	tA = c2
kT:
	XF = m.G1
	if base.B2i32(XF == 0)|base.B2i32(d == 110) != 0 {
		goto kU
	}
	su = mB
kV:
	XI = m.G1
	if XI == 0 {
		dm = su
		dn = c
		goto b
	}
	ia = h9
	mC = su
	ib = mA
	ic = b8
	dk = A
	id = c
	ie = d
	ig = an
	ih = b7
	ii = fD
	ij = fE
	ik = cU
	il = bc
	im = bd
	iW = nd
	iX = aZ
	iY = ar
	iZ = ae
	i0 = af
	i5 = tA
I:
	XJ = m.G1
	if XJ == 0 {
		goto kW
	}
	mD = mC
kX:
	XL = m.G1
	if mD != 0 {
		goto kY
	}
	DD = 1
kZ:
	if DD != 0 {
		goto k0
	}
k1:
	Yr = m.G1
	if Yr == 0 {
		goto k2
	}
	DU = ic
k3:
	ei = ia
	DV = mD
	mI = ib
	bk = DU
	ej = dk
	fG = id
	mJ = ie
	fH = ig
	sy = ih
	mK = ii
	mL = ij
	mM = ik
	mN = il
	mO = im
	ne = iW
	nf = iX
	ng = iY
	nh = iZ
	ni = i0
	tB = i5
dB:
	Yt = m.G1
	if Yt == 0 {
		goto k4
	}
	ip = ei
	iq = DV
k5:
	Yx = m.G1
	if Yx == 0 {
		goto k6
	}
	ir = sy
	i6 = tB
k7:
	Yz = m.G1
	if base.B2i32(Yz == 0)|base.B2i32(mJ == 112) != 0 {
		goto k8
	}
	ek = iq
k9:
	Za = m.G1
	if Za == 0 {
		goto la
	}
	mR = ip
	mS = mI
	iu = bk
	em = ej
lb:
	Zg = m.G1
	if Zg == 0 {
		goto lc
	}
	sI = mS
ld:
	Zh = m.G1
	if base.B2i32(Zh == 0)|base.B2i32(mJ == 113) != 0 {
		goto le
	}
lf:
	sJ = sI
af:
	Zj = m.G1
	if Zj == 0 {
		goto lg
	}
	sK = mR
	D8 = ek
	D9 = sJ
	sL = iu
	dl = em
	Ea = ir
	EJ = i6
lh:
	Zk = m.G1
	if Zk == 0 {
		goto li
	}
	mT = D8
	sN = D9
	sO = mK
	sP = mL
	sQ = mM
	sR = mN
	sS = mO
	tv = ne
lj:
	Zp = m.G1
	if base.B2i32(Zp == 0)|base.B2i32(mJ == 114) != 0 {
		goto lk
	}
	Ec = mT
ll:
	dm = Ec
	dn = fG
b:
	Zs = m.G1
	if Zs == 0 {
		goto lm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	EV = m.G2
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EX - 96
	EY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(EY)))
	EZ = *(*int32)(unsafe.Add(a, uint32(as)))
	E0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(as)+20))
	E4 = *(*int32)(unsafe.Add(a, uint32(as)+24))
	E5 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	E6 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	E7 = *(*int32)(unsafe.Add(a, uint32(as)+36))
	E8 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	ZC = *(*float64)(unsafe.Add(a, uint32(as)+44))
	E9 = *(*int32)(unsafe.Add(a, uint32(as)+52))
	Fa = *(*int32)(unsafe.Add(a, uint32(as)+56))
	ZD = *(*float64)(unsafe.Add(a, uint32(as)+60))
	ZE = *(*float64)(unsafe.Add(a, uint32(as)+68))
	Z6 = *(*float32)(unsafe.Add(a, uint32(as)+76))
	ZF = *(*float64)(unsafe.Add(a, uint32(as)+80))
	ZG = *(*float64)(unsafe.Add(a, uint32(as)+88))
	Fb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	b0 = EZ
	ey = Fb
	fR = E0
	tC = E1
	fS = E2
	tD = E3
	fT = E4
	ez = E5
	B = E6
	eA = E7
	eB = E8
	eC = E9
	eD = Fa
	fI = ZC
	fJ = ZD
	fK = ZE
	fL = ZF
	fM = ZG
	fQ = Z6
	goto aX
a:
	Zt = m.G2
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)))
	*(*int32)(unsafe.Add(a, uint32(Zu))) = s
	Zv = m.G2
	Zw = m.G2
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)))
	*(*int32)(unsafe.Add(a, uint32(Zv))) = Zx + 4
	Zy = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(Zy)))
	*(*int32)(unsafe.Add(a, uint32(au))) = e
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(au)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(au)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(au)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(au)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = r
	*(*float64)(unsafe.Add(a, uint32(au)+60)) = u
	*(*float64)(unsafe.Add(a, uint32(au)+68)) = v
	*(*float32)(unsafe.Add(a, uint32(au)+76)) = y
	*(*float64)(unsafe.Add(a, uint32(au)+80)) = w
	*(*float64)(unsafe.Add(a, uint32(au)+88)) = x
	Zz = m.G2
	ZA = m.G2
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)))
	*(*int32)(unsafe.Add(a, uint32(Zz))) = ZB + 96
	m.StepsLeft = b
	return 0
aY:
	Fd = m.G2
	Fe = m.G2
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(Fd))) = Ff - 4
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	d = Fi
	goto aZ
a0:
	Fk = m.G0
	tE = Fk - 704
	m.G0 = tE
	i7 = base.B2i32(b0 == 0)
	c = tE
	goto a1
a2:
	if i7 != 0 {
		eV = b0
		gB = ey
		gC = fR
		gD = i7
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tF = b0 & 3
	if tF != 0 {
		eV = b0
		gB = ey
		gC = fR
		gD = tF
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b0)))
	Fm = base.B2i32(tG&31 != 12)
	if tG&31 != 12 {
		eV = b0
		gB = ey
		gC = fR
		gD = Fm
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	tI = tH & -2
	nj = tI
	i8 = tI
	i9 = tH
	goto a3
a4:
	fU = nj
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tJ = base.B2i32(fU == 17199780)
	if fU == 17199780 {
		tL = tJ
		tM = fU
		goto a9
	}
	nk = *(*int32)(unsafe.Add(a, uint32(fU)+52))
	if nk != 0 {
		fU = nk
		goto ln
	}
	nl = tJ
	nm = nk
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4012(m, i8, 17199780)
	a = m.M
	b = m.StepsLeft
	Fp = m.G1
	if Fp == 1 {
		e = b0
		f = ey
		g = nl
		h = nm
		i = i8
		j = c
		k = i9
		l = ez
		n = B
		o = eA
		p = eB
		q = eC
		r = eD
		t = fI
		u = fJ
		v = fK
		w = fL
		x = fM
		y = fQ
		s = 0
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	tN = b0 + 20
	tO = i9 & 1
	if tO == 0 {
		goto lo
	}
	tP = tN
lp:
	tQ = tO
	tR = tP
	tS = 0
	goto bb
lo:
	Fs = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = Fs
	goto lp
bc:
	nn = ja
	goto bd
be:
	if nn != 0 {
		goto ag
	}
	if aJ&3 != 0 {
		goto ag
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	tV = fV
	tW = Fv & 31
lq:
	dp = tV
	dq = tW - 4
	goto bf
ag:
	tT = base.I32_rotl(aJ, int32(31))
	no = base.B2i32(5 < uint32(tT))
	if no == 0 {
		goto lr
	}
ls:
	tV = no
	tW = aJ&1 | 20
	goto lq
lr:
	tU = int32(1) << (uint(tT) % 32) & 43
	if tU != 0 {
		bA = ab
		cz = aJ
		bB = no
		pr = tU
		bC = I
		b3 = bl
		bD = bm
		bE = a0
		bF = a1
		bG = a2
		bH = ax
		bT = aW
		bU = O
		bV = K
		bW = L
		bX = N
		bZ = av
		goto V
	}
	goto ls
bg:
	switch dq {
	case 0:
		ad = ab
		o2 = aJ
		dJ = dp
		jY = dq
		aa = I
		dK = bl
		db = bm
		ah = a0
		bi = a1
		ai = a2
		aj = ax
		Ef = aW
		al = av
		goto dC
	default:
		bA = ab
		cz = aJ
		bB = dp
		pr = dq
		bC = I
		b3 = bl
		bD = bm
		bE = a0
		bF = a1
		bG = a2
		bH = ax
		bT = aW
		bU = O
		bV = K
		bW = L
		bX = N
		bZ = av
		goto V
	case 6:
		ac = ab
		bq = aJ
		eM = dp
		vn = dq
		J = I
		vo = bl
		cb = bm
		bf = a0
		bg = a1
		bh = a2
		aM = ax
		be = aW
		ag = av
		goto b9
	case 11:
		cA = ab
		aP = aJ
		cB = dp
		pw = dq
		cC = I
		cD = bl
		cE = bm
		cF = a0
		cG = a1
		cH = a2
		cI = ax
		cr = aW
		cs = O
		cW = K
		cX = L
		cY = N
		c0 = av
		goto W
	case 17:
	}
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	jb = base.B2i32(Fx&128 == 0)
	goto bh
bi:
	tX = Fy
	goto bj
bk:
	Fz = m.G1
	if base.B2i32(Fz == 0)|base.B2i32(d == 1) != 0 {
		goto lt
	}
lu:
	goto bl
lt:
	jc = 0
	FA = m.G1
	if FA == 2 {
		goto lv
	}
	aK = I
	tY = jc
	tZ = jc
	sU = float64(0)
lw:
	FI = m.G1
	if FI == 2 {
		goto lx
	}
	t0 = jc
ly:
	FP = m.G1
	if FP == 0 {
		goto lz
	}
	je = tY
	t3 = jc
	cv = tZ
lA:
	FR = m.G1
	if FR == 0 {
		goto lB
	}
	nr = je
lC:
	FV = m.G1
	uc = 0
	if base.B2i32(FV == uc)|base.B2i32(t0 == uc) != 0 {
		goto lD
	}
	Ed = sU
lE:
	FX = m.G1
	if FX == 0 {
		goto lF
	}
ah:
	F3 = m.G1
	if F3 == 0 {
		goto lG
	}
ai:
	ue = 1
	Gd = m.G1
	if Gd == ue {
		e = ab
		f = aJ
		g = dp
		h = jb
		i = I
		j = c
		k = bl
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = ue
		goto a
	}
	goto lu
lv:
	FB = m.G2
	FC = m.G2
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	*(*int32)(unsafe.Add(a, uint32(FB))) = FD - 20
	FE = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(FE)))
	FF = *(*int32)(unsafe.Add(a, uint32(jd)))
	FG = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	ZH = *(*float64)(unsafe.Add(a, uint32(jd)+12))
	aK = FF
	tY = FG
	tZ = FH
	sU = ZH
	goto lw
lH:
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F5))) = 0
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 + 4
	F9 = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = aK
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = cv
	*(*float64)(unsafe.Add(a, uint32(jf)+12)) = sU
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc + 20
	goto ai
lx:
	FJ = m.G2
	FK = m.G2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	*(*int32)(unsafe.Add(a, uint32(FJ))) = FL - 4
	FM = m.G2
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	t0 = FO
	goto ly
lz:
	FQ = m.G0
	t1 = FQ - 16
	m.G0 = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	je = t2
	t3 = t2 & 4
	cv = t1
	goto lA
lB:
	if t3 != 0 {
		goto ah
	}
	if je&2 != 0 {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = je | 2
	np = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	t4 = 63
	t5 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	fW = np&t4 - t5 + int32(uint32(np)>>12)&31*3600 + int32(uint32(np)>>6)&t4*60
	t6 = 86400
	if 86399 < uint32(fW) {
		goto lJ
	}
	t7 = fW
lK:
	if fW < 0 {
		goto lL
	}
	nq = t7
lM:
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = nq
	t8 = nq
	t9 = t5
lN:
	FU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ua = t8 + t9
	if ua < 0 {
		goto lO
	}
	ub = base.B2i32(86399 < uint32(ua))
lP:
	nr = FU + ub
	goto lC
lI:
	FS = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	FT = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	t8 = FT
	t9 = FS
	goto lN
lJ:
	t7 = fW - t6
	goto lK
lL:
	nq = fW + t6
	goto lM
lO:
	ub = -1
	goto lP
lD:
	m.StepsLeft = b - 1
	ZI = Fn360(m, aK)
	a = m.M
	b = m.StepsLeft
	FW = m.G1
	if FW == 1 {
		goto lH
	}
	Ed = ZI
	goto lE
lF:
	ud = 4
	m.StepsLeft = b - 1
	Fn361(m, nr, Ed, cv+12, cv+8, cv+ud)
	a = m.M
	b = m.StepsLeft
	FY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = FY
	FZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = FZ | ud
	F0 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	F1 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = F0&131071 | F1<<22 | F2<<17
	goto ah
lG:
	m.G0 = cv + 16
	goto ai
bm:
	uf = aJ >> 1
	Gf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eE = uf
	jg = base.B2i32(uint32(uf) < 213447717)
	eF = Gf
	goto bn
bo:
	if jg != 0 {
		eG = eE
		eH = jg
		bn = eF
		nx = bl
		goto P
	}
	jh = base.B2i32(0 <= eE)
	goto bp
bq:
	if jh != 0 {
		jk = eE
		ul = jh
		jl = eF
		um = bl
		goto bu
	}
	ug = -1
	uh = eE ^ ug
	ui = 213447717
	ns = base.I32_div_u_s(uh, ui)
	uj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = (ns^ug)<<(uint(uj)%32) | uj
	ji = ns*ui - uh + 213447716
	fX = c + 352
	jj = ns
	goto br
bs:
	uk = 1
	m.StepsLeft = b - 1
	Gj = Fn8618(m, eF, 43, uk, fX)
	a = m.M
	b = m.StepsLeft
	Gk = m.G1
	if Gk == uk {
		e = ab
		f = ji
		g = fX
		h = eF
		i = I
		j = c
		k = jj
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 2
		goto a
	}
	nt = Gj
	goto bt
bv:
	un = 213447717
	nu = base.I32_div_u_s(jk, un)
	uo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = nu<<(uint(uo)%32) | uo
	nv = jk - nu*un
	jm = c + 368
	nw = nu
	goto bw
bx:
	up = 1
	m.StepsLeft = b - 1
	Go = Fn8618(m, jl, 43, up, jm)
	a = m.M
	b = m.StepsLeft
	Gp = m.G1
	if Gp == up {
		e = ab
		f = nv
		g = jm
		h = jl
		i = I
		j = c
		k = nw
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 3
		goto a
	}
	uq = Go
	goto by
bz:
	ur = *(*int32)(unsafe.Add(a, uint32(I)))
	c3 = ur & 128
	b1 = ur
	goto bA
bB:
	us = Gr
	goto bC
bD:
	Gs = m.G1
	if Gs == 0 {
		goto lQ
	}
	ny = eG
	nz = eH
	eI = a0
	dr = a1
	bo = a2
lR:
	Gu = m.G1
	if base.B2i32(Gu == 0)|base.B2i32(d == 4) != 0 {
		goto lS
	}
	iw = aW
lT:
	Gw = m.G1
	if Gw == 0 {
		goto lU
	}
	nE = ny
	nF = nz
	nG = eI
	nH = dr
	nI = bo
	sV = iw
lV:
	GF = m.G1
	if base.B2i32(GF == 0)|base.B2i32(d == 5) != 0 {
		goto lW
	}
lX:
	nJ = nE
	nK = nF
	nL = nG
	nM = nH
	nN = nI
	sW = sV
lY:
	GH = m.G1
	if GH == 0 {
		goto lZ
	}
	fY = nJ
	nO = nK
	jn = nL
	fZ = nM
	jo = nN
	ix = sW
	goto bE
lQ:
	if c3 != 0 {
		nE = eG
		nF = eH
		nG = a0
		nH = a1
		nI = a2
		sV = aW
		goto lV
	}
	ut = b1 & 1
	if ut != 0 {
		nJ = ut
		nK = eH
		nL = a0
		nM = a1
		nN = a2
		sW = aW
		goto lY
	}
	uu = *(*int32)(unsafe.Add(a, uint32(I)+20))
	uv = int32(uint32(uu) >> 22)
	Gt = *(*int32)(unsafe.Add(a, uint32(I)+16))
	uw = int32(uint32(uu) >> 17)
	ny = uw
	nz = uv
	eI = Gt
	dr = uw & 31
	bo = uv & 15
	goto lR
lS:
	m.StepsLeft = b - 1
	ZJ = Fn360(m, I)
	a = m.M
	b = m.StepsLeft
	Gv = m.G1
	if Gv == 1 {
		e = ab
		f = ny
		g = nz
		h = bn
		i = I
		j = c
		k = c3
		l = b1
		n = B
		o = eI
		p = dr
		q = bo
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 4
		goto a
	}
	iw = ZJ
	goto lT
lU:
	nA = c + 700
	ux = c + 696
	Gx = base.B2i32(bo < 3)
	b9 = eI - Gx
	if base.F64_eq(iw, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l0
	}
	if bo < 3 {
		goto l1
	}
	nC = bo
l2:
	GB = base.I32_div_s(nC*979-2919, int32(32))
	uD = b9 * 1461
	uE = 2
	if b9 < 0 {
		goto l3
	}
	uF = int32(uint32(uD) >> (uint(uE) % 32))
l4:
	if b9 < 0 {
		goto l5
	}
	GD = base.I32_div_u_s(b9, int32(100))
	nD = GD
l6:
	uH = dr + GB + uF - nD + nD>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(uH), iw) != 0 {
		goto l7
	}
	uK = uH
	uL = 1
l8:
	*(*int32)(unsafe.Add(a, uint32(ux))) = uL
	*(*int32)(unsafe.Add(a, uint32(nA))) = uK
l9:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = uM
	GE = *(*int32)(unsafe.Add(a, uint32(I)))
	uN = GE | 1
	*(*int32)(unsafe.Add(a, uint32(I))) = uN
	f2 = uN
	dx = nA
	aL = bn
	cw = uM
	c4 = eI
	c5 = dr
	c6 = bo
	c7 = ax
	do = iw
	goto j
l0:
	if bo < 3 {
		goto ma
	}
	uy = bo
mb:
	Gy = base.I32_div_s(uy*979-2919, int32(32))
	uz = b9 * 1461
	uA = 2
	if b9 < 0 {
		goto mc
	}
	uB = int32(uint32(uz) >> (uint(uA) % 32))
md:
	if b9 < 0 {
		goto me
	}
	GA = base.I32_div_u_s(b9, int32(100))
	nB = GA
mf:
	*(*int32)(unsafe.Add(a, uint32(nA))) = dr + Gy + uB - nB + nB>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(ux))) = 1
	goto l9
ma:
	uy = bo + 12
	goto mb
mc:
	uB = uz >> (uint(uA) % 32)
	goto md
me:
	uC = -1
	Gz = base.I32_div_u_s(b9^uC, int32(100))
	nB = Gz ^ uC
	goto mf
l1:
	nC = bo + 12
	goto l2
l3:
	uF = uD >> (uint(uE) % 32)
	goto l4
l5:
	uG = -1
	GC = base.I32_div_u_s(b9^uG, int32(100))
	nD = GC ^ uG
	goto l6
l7:
	uI = 0
	if bo < 3 {
		goto mg
	}
	uJ = uI
mh:
	uK = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eI+uJ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(nC+1), float64(30.6001)))), base.F64_convert_i32_s(dr)), float64(-1524)))
	uL = uI
	goto l8
mg:
	uJ = -1
	goto mh
lW:
	m.StepsLeft = b - 1
	Fn365(m, I)
	a = m.M
	b = m.StepsLeft
	GG = m.G1
	if GG == 1 {
		e = ab
		f = nE
		g = nF
		h = bn
		i = I
		j = c
		k = c3
		l = b1
		n = B
		o = nG
		p = nH
		q = nI
		r = ax
		t = sV
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 5
		goto a
	}
	goto lX
lZ:
	GI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f2 = nJ
	dx = nK
	aL = bn
	cw = GI
	c4 = nL
	c5 = nM
	c6 = nN
	c7 = ax
	do = sW
	goto j
bF:
	if c3 != 0 {
		nV = nO
		nW = c3
		nX = jn
		nY = jo
		nZ = ax
		sX = ix
		goto bK
	}
	uO = b1 & 1
	if uO != 0 {
		n0 = uO
		n1 = c3
		dt = jn
		du = fZ
		dv = jo
		dw = ax
		en = ix
		goto Q
	}
	nP = *(*int32)(unsafe.Add(a, uint32(I)+20))
	uP = int32(uint32(nP) >> 17)
	GK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	nQ = uP
	jp = nP
	bp = int32(uint32(nP)>>22) & 15
	ds = uP & 31
	eJ = GK
	goto bG
bH:
	m.StepsLeft = b - 1
	ZK = Fn360(m, I)
	a = m.M
	b = m.StepsLeft
	GM = m.G1
	if GM == 1 {
		e = ab
		f = fY
		g = nQ
		h = bn
		i = I
		j = c
		k = jp
		l = b1
		n = B
		o = bp
		p = fZ
		q = ds
		r = eJ
		t = ix
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 6
		goto a
	}
	iy = ZK
	goto bI
bJ:
	nR = c + 700
	uQ = c + 696
	GO = base.B2i32(bp < 3)
	ca = eJ - GO
	if base.F64_eq(iy, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto mi
	}
	if bp < 3 {
		goto mj
	}
	nT = bp
mk:
	GS = base.I32_div_s(nT*979-2919, int32(32))
	uW = ca * 1461
	uX = 2
	if ca < 0 {
		goto ml
	}
	uY = int32(uint32(uW) >> (uint(uX) % 32))
mm:
	if ca < 0 {
		goto mn
	}
	GU = base.I32_div_u_s(ca, int32(100))
	nU = GU
mo:
	u0 = ds + GS + uY - nU + nU>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(u0), iy) != 0 {
		goto mp
	}
	u3 = u0
	u4 = 1
mq:
	*(*int32)(unsafe.Add(a, uint32(uQ))) = u4
	*(*int32)(unsafe.Add(a, uint32(nR))) = u3
mr:
	GV = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(I)))
	u5 = GW | 1
	*(*int32)(unsafe.Add(a, uint32(I))) = u5
	n0 = u5
	n1 = jp
	dt = bp
	du = nR
	dv = ds
	dw = eJ
	en = iy
	goto Q
mi:
	if bp < 3 {
		goto ms
	}
	uR = bp
mt:
	GP = base.I32_div_s(uR*979-2919, int32(32))
	uS = ca * 1461
	uT = 2
	if ca < 0 {
		goto mu
	}
	uU = int32(uint32(uS) >> (uint(uT) % 32))
mv:
	if ca < 0 {
		goto mw
	}
	GR = base.I32_div_u_s(ca, int32(100))
	nS = GR
mx:
	*(*int32)(unsafe.Add(a, uint32(nR))) = ds + GP + uU - nS + nS>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(uQ))) = 1
	goto mr
ms:
	uR = bp + 12
	goto mt
mu:
	uU = uS >> (uint(uT) % 32)
	goto mv
mw:
	uV = -1
	GQ = base.I32_div_u_s(ca^uV, int32(100))
	nS = GQ ^ uV
	goto mx
mj:
	nT = bp + 12
	goto mk
ml:
	uY = uW >> (uint(uX) % 32)
	goto mm
mn:
	uZ = -1
	GT = base.I32_div_u_s(ca^uZ, int32(100))
	nU = GT ^ uZ
	goto mo
mp:
	u1 = 0
	if bp < 3 {
		goto my
	}
	u2 = u1
mz:
	u3 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eJ+u2+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(nT+1), float64(30.6001)))), base.F64_convert_i32_s(ds)), float64(-1524)))
	u4 = u1
	goto mq
my:
	u2 = -1
	goto mz
bL:
	m.StepsLeft = b - 1
	Fn365(m, I)
	a = m.M
	b = m.StepsLeft
	GY = m.G1
	if GY == 1 {
		e = ab
		f = fY
		g = nV
		h = bn
		i = I
		j = c
		k = nW
		l = b1
		n = B
		o = nX
		p = fZ
		q = nY
		r = nZ
		t = sX
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 7
		goto a
	}
	goto bM
bN:
	u6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u7 = u6 + fY
	jq = base.B2i32(0 <= u7)
	eK = u6
	jr = u7
	goto bO
bP:
	if jq != 0 {
		u9 = jq
		f1 = bn
		eL = jr
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 3
	f0 = c + 320
	js = jr + 213447717
	goto bQ
bR:
	u8 = 1
	m.StepsLeft = b - 1
	G5 = Fn8618(m, bn, 45, u8, f0)
	a = m.M
	b = m.StepsLeft
	G6 = m.G1
	if G6 == u8 {
		e = ab
		f = f0
		g = eK
		h = bn
		i = I
		j = c
		k = js
		l = b1
		n = B
		o = dt
		p = du
		q = dv
		r = dw
		t = en
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 8
		goto a
	}
	n2 = G5
	goto bS
bU:
	G9 = base.B2i32(uint32(eL) < 213447717)
	if uint32(eL) < 213447717 {
		f2 = G9
		dx = eK
		aL = f1
		cw = eL
		c4 = dt
		c5 = du
		c6 = dv
		c7 = dw
		do = en
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 3
	jt = c + 336
	n3 = eL - 213447717
	goto bV
bW:
	va = 1
	m.StepsLeft = b - 1
	Hb = Fn8618(m, f1, 43, va, jt)
	a = m.M
	b = m.StepsLeft
	Hc = m.G1
	if Hc == va {
		e = ab
		f = jt
		g = eK
		h = f1
		i = I
		j = c
		k = n3
		l = b1
		n = B
		o = dt
		p = du
		q = dv
		r = dw
		t = en
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 9
		goto a
	}
	vb = Hb
	goto bX
bY:
	He = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab == 0 {
		goto aj
	}
	if ab&3 != 0 {
		goto aj
	}
	f3 = ab + 4
m:
	ju = *(*int32)(unsafe.Add(a, uint32(f3)))
	if ju == 0 {
		goto mA
	}
	Hf = int32(*(*uint16)(unsafe.Add(a, uint32(ju))))
	if Hf&8220 != 0 {
		goto mB
	}
	ve = ju
mC:
	n5 = ve
mD:
	n6 = He & 128
	if n6 != 0 {
		kv = n5
		xV = n6
		xW = dx
		kw = aL
		cJ = I
		kx = cw
		pz = b1
		xX = c4
		xY = c5
		xZ = c6
		x0 = c7
		Ew = do
		s8 = O
		s9 = K
		ta = L
		tb = N
		EE = av
		goto fg
	}
	Z7 = *(*float32)(unsafe.Add(a, uint32(I)+12))
	Hh = *(*int32)(unsafe.Add(a, uint32(I)))
	jv = n5
	n7 = n6
	f4 = Hh
	i1 = Z7
	goto bZ
aj:
	switch ab {
	case 0:
		f3 = 18723716
		goto m
	default:
	case 2:
		goto mE
	case 6:
		goto mF
	}
	if ab&1 != 0 {
		goto mG
	}
	vc = 18725212
mH:
	f3 = vc
	goto m
mF:
	f3 = 18723712
	goto m
mE:
	f3 = 18723708
	goto m
mG:
	vc = 18723644
	goto mH
mA:
	n5 = 0
	goto mD
mB:
	vd = ju
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(vd+20)))
	Hg = int32(*(*uint16)(unsafe.Add(a, uint32(n4))))
	if Hg&8220 != 0 {
		vd = n4
		goto mI
	}
	ve = n4
	goto mC
b0:
	n8 = 0
	Hj = m.G1
	if Hj == 2 {
		goto mJ
	}
	n9 = jv
	oa = 36
	jw = 17199780
	vf = n8
	vg = n8
mK:
	Ht = m.G1
	if Ht == 2 {
		goto mL
	}
	vh = n8
mM:
	HA = m.G1
	if HA == 0 {
		goto mN
	}
	oc = vf
	od = vg
mO:
	HF = m.G1
	vj = 0
	if base.B2i32(HF == vj)|base.B2i32(vh == vj) != 0 {
		goto mP
	}
	vk = jw
mQ:
	HI = m.G1
	if HI == 0 {
		goto mR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	HS = m.G1
	if HS == 1 {
		e = jv
		f = n7
		g = dx
		h = aL
		i = I
		j = c
		k = cw
		l = f4
		n = B
		o = c4
		p = c5
		q = c6
		r = c7
		t = do
		u = O
		v = K
		w = L
		x = N
		y = i1
		s = 10
		goto a
	}
	dy = vl
	goto b1
mJ:
	Hk = m.G2
	Hl = m.G2
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(Hk))) = Hm - 20
	Hn = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(Hn)))
	Ho = *(*int32)(unsafe.Add(a, uint32(f5)))
	Hp = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	Hq = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	Hr = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	Hs = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	n9 = Ho
	oa = Hp
	jw = Hq
	vf = Hs
	vg = Hr
	goto mK
mS:
	HJ = m.G2
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	*(*int32)(unsafe.Add(a, uint32(HK))) = 0
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN + 4
	HO = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(HO)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = n9
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = oa
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = jw
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = od
	*(*int32)(unsafe.Add(a, uint32(f6)+16)) = oc
	HP = m.G2
	HQ = m.G2
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	*(*int32)(unsafe.Add(a, uint32(HP))) = HR + 20
	vl = 0
	goto ak
mL:
	Hu = m.G2
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = Hw - 4
	Hx = m.G2
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)))
	vh = Hz
	goto mM
mN:
	HB = m.G0
	ob = HB - 16
	m.G0 = ob
	vi = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ob)+12)) = vi
	HC = *(*int32)(unsafe.Add(a, uint32(vi+28)))
	HD = *(*int32)(unsafe.Add(a, uint32(HC+12)))
	HE = *(*int32)(unsafe.Add(a, uint32(HD+328)))
	oc = HE
	od = ob
	goto mO
mP:
	m.StepsLeft = b - 1
	HG = Fn4467(m, oc, n9, oa, jw)
	a = m.M
	b = m.StepsLeft
	HH = m.G1
	if HH == 1 {
		goto mS
	}
	vk = HG
	goto mQ
mR:
	m.G0 = od + 16
	vl = vk
	goto ak
b2:
	vm = dy + 20
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+16)))
	if HU&1 == 0 {
		goto mT
	}
	oe = vm
mU:
	if aL == 0 {
		dz = aL
		goto n
	}
	if aL&3 != 0 {
		dz = aL
		goto n
	}
	HW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if HW&31 != 15 {
		dz = aL
		goto n
	}
	HX = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	if HX != 3 {
		dz = aL
		goto n
	}
	HY = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	dz = HY
n:
	*(*int32)(unsafe.Add(a, uint32(oe)+8)) = dz
	jx = f4&-134 | 1
	jy = base.B2i32(dz == 0)
	f7 = dz
	dA = oe
	goto b3
mT:
	HV = *(*int32)(unsafe.Add(a, uint32(vm)))
	oe = HV
	goto mU
b4:
	if jy != 0 {
		oh = jy
		goto R
	}
	of = f7 & 3
	if of != 0 {
		oh = of
		goto R
	}
	og = of
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4460(m, dy, f7)
	a = m.M
	b = m.StepsLeft
	H1 = m.G1
	if H1 == 1 {
		e = jx
		f = dy
		g = og
		h = f7
		i = dA
		j = c
		k = cw
		l = f4
		n = B
		o = c4
		p = c5
		q = c6
		r = c7
		t = do
		u = O
		v = K
		w = L
		x = N
		y = i1
		s = 11
		goto a
	}
	goto b7
b8:
	*(*int64)(unsafe.Add(a, uint32(dA)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(dA)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(dA))) = jx
	dm = dy
	dn = c
	goto b
ca:
	vp = 1
	oi = base.B2i32(bq&vp == 0)
	jz = vp
	goto cb
cc:
	if oi != 0 {
		vr = 1
		*(*int32)(unsafe.Add(a, uint32(c)+480)) = vr
		jA = c + 480
		jB = vr
		goto cd
	}
	vq = base.B2i32(bq < 0)
	if bq < 0 {
		vv = vq
		vw = jz
		goto ci
	}
	c8 = bq
	ok = vq
	c9 = jz
	goto S
ce:
	vs = 1
	m.StepsLeft = b - 1
	H6 = Fn8618(m, bq, 60, vs, jA)
	a = m.M
	b = m.StepsLeft
	H7 = m.G1
	if H7 == vs {
		e = ac
		f = bq
		g = eM
		h = jA
		i = J
		j = c
		k = jB
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 12
		goto a
	}
	jC = H6
	goto cf
cg:
	vt = base.B2i32(jC == 0)
	if jC == 0 {
		c8 = bq
		ok = vt
		c9 = jB
		goto S
	}
	vu = vt
	goto ch
cj:
	Ia = *(*int32)(unsafe.Add(a, _consts[22]))
	f8 = Ia
	jD = 0
	goto ck
cl:
	vx = Ib
	goto cm
cn:
	Ic = m.G1
	if base.B2i32(Ic == 0)|base.B2i32(d == 13) != 0 {
		goto mV
	}
	oj = f8
mW:
	If = m.G1
	if If == 0 {
		goto mX
	}
mY:
	jE = oj
	goto co
mV:
	m.StepsLeft = b - 1
	Id = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	Ie = m.G1
	if Ie == 1 {
		e = ac
		f = bq
		g = eM
		h = f8
		i = J
		j = c
		k = jD
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 13
		goto a
	}
	oj = Id
	goto mW
mX:
	*(*int32)(unsafe.Add(a, _consts[22])) = oj
	goto mY
cp:
	vy = 0
	m.StepsLeft = b - 1
	Ih = Fn8618(m, bq, jE, vy, vy)
	a = m.M
	b = m.StepsLeft
	Ii = m.G1
	if Ii == 1 {
		e = ac
		f = bq
		g = eM
		h = jE
		i = J
		j = c
		k = jD
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 14
		goto a
	}
	vz = Ih
	goto cq
cr:
	Ik = *(*int32)(unsafe.Add(a, _consts[23]))
	f9 = Ik
	goto cs
ct:
	vA = Il
	goto cu
cv:
	Im = m.G1
	if base.B2i32(Im == 0)|base.B2i32(d == 15) != 0 {
		goto mZ
	}
	ol = f9
m0:
	Ip = m.G1
	if Ip == 0 {
		goto m1
	}
m2:
	jF = ol
	goto cw
mZ:
	m.StepsLeft = b - 1
	In = Fn7932(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	Io = m.G1
	if Io == 1 {
		e = ac
		f = c8
		g = eM
		h = f9
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 15
		goto a
	}
	ol = In
	goto m0
m1:
	*(*int32)(unsafe.Add(a, _consts[23])) = ol
	goto m2
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 426895435
	jG = c + 464
	goto cy
cz:
	vB = 1
	m.StepsLeft = b - 1
	Is = Fn8618(m, c8, jF, vB, jG)
	a = m.M
	b = m.StepsLeft
	It = m.G1
	if It == vB {
		e = ac
		f = c8
		g = jG
		h = jF
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 16
		goto a
	}
	dB = Is
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 426895435
	cx = c + 448
	goto cC
cD:
	vC = 1
	m.StepsLeft = b - 1
	Iw = Fn8618(m, c8, 37, vC, cx)
	a = m.M
	b = m.StepsLeft
	Ix = m.G1
	if Ix == vC {
		e = ac
		f = c8
		g = cx
		h = dB
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 17
		goto a
	}
	om = Iw
	goto cE
cF:
	ga = om
	goto cG
cH:
	if c9 != 0 {
		gc = ga
		b2 = dB
		vG = c9
		goto cR
	}
	IA = *(*int32)(unsafe.Add(a, _consts[24]))
	gb = IA
	goto cI
cJ:
	vD = IB
	goto cK
cL:
	IC = m.G1
	if base.B2i32(IC == 0)|base.B2i32(d == 18) != 0 {
		goto m3
	}
	on = gb
m4:
	IF = m.G1
	if IF == 0 {
		goto m5
	}
m6:
	jH = on
	goto cM
m3:
	m.StepsLeft = b - 1
	ID = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	IE = m.G1
	if IE == 1 {
		e = ac
		f = ga
		g = cx
		h = dB
		i = J
		j = c
		k = gb
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 18
		goto a
	}
	on = ID
	goto m4
m5:
	*(*int32)(unsafe.Add(a, _consts[24])) = on
	goto m6
cN:
	oo = ga
	goto cO
cP:
	vE = 0
	m.StepsLeft = b - 1
	II = Fn8618(m, dB, jH, vE, vE)
	a = m.M
	b = m.StepsLeft
	IJ = m.G1
	if IJ == 1 {
		e = ac
		f = oo
		g = cx
		h = dB
		i = J
		j = c
		k = jH
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 19
		goto a
	}
	vF = II
	goto cQ
cS:
	vH = *(*int32)(unsafe.Add(a, uint32(J)))
	da = vH & 128
	aC = vH
	goto cT
cU:
	vI = IL
	goto cV
cW:
	IM = m.G1
	if IM == 0 {
		goto m7
	}
	op = gc
	oq = cx
	eN = bf
	dC = bg
	br = bh
m8:
	IO = m.G1
	if base.B2i32(IO == 0)|base.B2i32(d == 20) != 0 {
		goto m9
	}
	iz = be
na:
	IQ = m.G1
	if IQ == 0 {
		goto nb
	}
	ov = op
	ow = oq
	ox = eN
	oy = dC
	oz = br
	sY = iz
nc:
	IZ = m.G1
	if base.B2i32(IZ == 0)|base.B2i32(d == 21) != 0 {
		goto nd
	}
ne:
	oA = ov
	oB = ow
	oC = ox
	oD = oy
	oE = oz
	sZ = sY
nf:
	I1 = m.G1
	if I1 == 0 {
		goto ng
	}
	gd = oA
	oF = oB
	jI = oC
	ge = oD
	jJ = oE
	iA = sZ
	goto cX
m7:
	if da != 0 {
		ov = gc
		ow = cx
		ox = bf
		oy = bg
		oz = bh
		sY = be
		goto nc
	}
	vJ = aC & 1
	if vJ != 0 {
		oA = vJ
		oB = cx
		oC = bf
		oD = bg
		oE = bh
		sZ = be
		goto nf
	}
	vK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	vL = int32(uint32(vK) >> 22)
	IN = *(*int32)(unsafe.Add(a, uint32(J)+16))
	vM = int32(uint32(vK) >> 17)
	op = vM
	oq = vL
	eN = IN
	dC = vM & 31
	br = vL & 15
	goto m8
m9:
	m.StepsLeft = b - 1
	ZL = Fn360(m, J)
	a = m.M
	b = m.StepsLeft
	IP = m.G1
	if IP == 1 {
		e = ac
		f = op
		g = oq
		h = b2
		i = J
		j = c
		k = da
		l = aC
		n = B
		o = eN
		p = dC
		q = br
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 20
		goto a
	}
	iz = ZL
	goto na
nb:
	or = c + 700
	vN = c + 696
	IR = base.B2i32(br < 3)
	cc = eN - IR
	if base.F64_eq(iz, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto nh
	}
	if br < 3 {
		goto ni
	}
	ot = br
nj:
	IV = base.I32_div_s(ot*979-2919, int32(32))
	vT = cc * 1461
	vU = 2
	if cc < 0 {
		goto nk
	}
	vV = int32(uint32(vT) >> (uint(vU) % 32))
nl:
	if cc < 0 {
		goto nm
	}
	IX = base.I32_div_u_s(cc, int32(100))
	ou = IX
nn:
	vX = dC + IV + vV - ou + ou>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(vX), iz) != 0 {
		goto no
	}
	v0 = vX
	v1 = 1
np:
	*(*int32)(unsafe.Add(a, uint32(vN))) = v1
	*(*int32)(unsafe.Add(a, uint32(or))) = v0
nq:
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v2
	IY = *(*int32)(unsafe.Add(a, uint32(J)))
	v3 = IY | 1
	*(*int32)(unsafe.Add(a, uint32(J))) = v3
	gh = v3
	eR = or
	ap = b2
	bt = v2
	bu = eN
	bv = dC
	bw = br
	bx = aM
	bS = iz
	goto k
nh:
	if br < 3 {
		goto nr
	}
	vO = br
ns:
	IS = base.I32_div_s(vO*979-2919, int32(32))
	vP = cc * 1461
	vQ = 2
	if cc < 0 {
		goto nt
	}
	vR = int32(uint32(vP) >> (uint(vQ) % 32))
nu:
	if cc < 0 {
		goto nv
	}
	IU = base.I32_div_u_s(cc, int32(100))
	os = IU
nw:
	*(*int32)(unsafe.Add(a, uint32(or))) = dC + IS + vR - os + os>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(vN))) = 1
	goto nq
nr:
	vO = br + 12
	goto ns
nt:
	vR = vP >> (uint(vQ) % 32)
	goto nu
nv:
	vS = -1
	IT = base.I32_div_u_s(cc^vS, int32(100))
	os = IT ^ vS
	goto nw
ni:
	ot = br + 12
	goto nj
nk:
	vV = vT >> (uint(vU) % 32)
	goto nl
nm:
	vW = -1
	IW = base.I32_div_u_s(cc^vW, int32(100))
	ou = IW ^ vW
	goto nn
no:
	vY = 0
	if br < 3 {
		goto nx
	}
	vZ = vY
ny:
	v0 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eN+vZ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(ot+1), float64(30.6001)))), base.F64_convert_i32_s(dC)), float64(-1524)))
	v1 = vY
	goto np
nx:
	vZ = -1
	goto ny
nd:
	m.StepsLeft = b - 1
	Fn365(m, J)
	a = m.M
	b = m.StepsLeft
	I0 = m.G1
	if I0 == 1 {
		e = ac
		f = ov
		g = ow
		h = b2
		i = J
		j = c
		k = da
		l = aC
		n = B
		o = ox
		p = oy
		q = oz
		r = aM
		t = sY
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 21
		goto a
	}
	goto ne
ng:
	I2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gh = oA
	eR = oB
	ap = b2
	bt = I2
	bu = oC
	bv = oD
	bw = oE
	bx = aM
	bS = sZ
	goto k
cY:
	if da != 0 {
		oM = oF
		oN = da
		oO = jI
		oP = jJ
		oQ = aM
		s0 = iA
		goto c3
	}
	v4 = aC & 1
	if v4 != 0 {
		oR = v4
		oS = da
		dE = jI
		dF = ge
		dG = jJ
		dH = aM
		eo = iA
		goto T
	}
	oG = *(*int32)(unsafe.Add(a, uint32(J)+20))
	v5 = int32(uint32(oG) >> 17)
	I4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	oH = v5
	jK = oG
	bs = int32(uint32(oG)>>22) & 15
	dD = v5 & 31
	eO = I4
	goto cZ
c0:
	m.StepsLeft = b - 1
	ZM = Fn360(m, J)
	a = m.M
	b = m.StepsLeft
	I6 = m.G1
	if I6 == 1 {
		e = ac
		f = gd
		g = oH
		h = b2
		i = J
		j = c
		k = jK
		l = aC
		n = B
		o = bs
		p = ge
		q = dD
		r = eO
		t = iA
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 22
		goto a
	}
	iB = ZM
	goto c1
c2:
	oI = c + 700
	v6 = c + 696
	I8 = base.B2i32(bs < 3)
	cd = eO - I8
	if base.F64_eq(iB, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto nz
	}
	if bs < 3 {
		goto nA
	}
	oK = bs
nB:
	Jc = base.I32_div_s(oK*979-2919, int32(32))
	wc = cd * 1461
	wd = 2
	if cd < 0 {
		goto nC
	}
	we = int32(uint32(wc) >> (uint(wd) % 32))
nD:
	if cd < 0 {
		goto nE
	}
	Je = base.I32_div_u_s(cd, int32(100))
	oL = Je
nF:
	wg = dD + Jc + we - oL + oL>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(wg), iB) != 0 {
		goto nG
	}
	wj = wg
	wk = 1
nH:
	*(*int32)(unsafe.Add(a, uint32(v6))) = wk
	*(*int32)(unsafe.Add(a, uint32(oI))) = wj
nI:
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Jf
	Jg = *(*int32)(unsafe.Add(a, uint32(J)))
	wl = Jg | 1
	*(*int32)(unsafe.Add(a, uint32(J))) = wl
	oR = wl
	oS = jK
	dE = bs
	dF = oI
	dG = dD
	dH = eO
	eo = iB
	goto T
nz:
	if bs < 3 {
		goto nJ
	}
	v7 = bs
nK:
	I9 = base.I32_div_s(v7*979-2919, int32(32))
	v8 = cd * 1461
	v9 = 2
	if cd < 0 {
		goto nL
	}
	wa = int32(uint32(v8) >> (uint(v9) % 32))
nM:
	if cd < 0 {
		goto nN
	}
	Jb = base.I32_div_u_s(cd, int32(100))
	oJ = Jb
nO:
	*(*int32)(unsafe.Add(a, uint32(oI))) = dD + I9 + wa - oJ + oJ>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(v6))) = 1
	goto nI
nJ:
	v7 = bs + 12
	goto nK
nL:
	wa = v8 >> (uint(v9) % 32)
	goto nM
nN:
	wb = -1
	Ja = base.I32_div_u_s(cd^wb, int32(100))
	oJ = Ja ^ wb
	goto nO
nA:
	oK = bs + 12
	goto nB
nC:
	we = wc >> (uint(wd) % 32)
	goto nD
nE:
	wf = -1
	Jd = base.I32_div_u_s(cd^wf, int32(100))
	oL = Jd ^ wf
	goto nF
nG:
	wh = 0
	if bs < 3 {
		goto nP
	}
	wi = wh
nQ:
	wj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eO+wi+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(oK+1), float64(30.6001)))), base.F64_convert_i32_s(dD)), float64(-1524)))
	wk = wh
	goto nH
nP:
	wi = -1
	goto nQ
c4:
	m.StepsLeft = b - 1
	Fn365(m, J)
	a = m.M
	b = m.StepsLeft
	Ji = m.G1
	if Ji == 1 {
		e = ac
		f = gd
		g = oM
		h = b2
		i = J
		j = c
		k = oN
		l = aC
		n = B
		o = oO
		p = ge
		q = oP
		r = oQ
		t = s0
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 23
		goto a
	}
	goto c5
c6:
	wm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	wn = wm + gd
	jL = base.B2i32(0 <= wn)
	eP = wm
	jM = wn
	goto c7
c8:
	if jL != 0 {
		wp = jL
		gg = b2
		eQ = jM
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 3
	gf = c + 416
	jN = jM + 213447717
	goto c9
da:
	wo = 1
	m.StepsLeft = b - 1
	Jm = Fn8618(m, b2, 45, wo, gf)
	a = m.M
	b = m.StepsLeft
	Jn = m.G1
	if Jn == wo {
		e = ac
		f = gf
		g = eP
		h = b2
		i = J
		j = c
		k = jN
		l = aC
		n = B
		o = dE
		p = dF
		q = dG
		r = dH
		t = eo
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 24
		goto a
	}
	oT = Jm
	goto db
dd:
	Jq = base.B2i32(uint32(eQ) < 213447717)
	if uint32(eQ) < 213447717 {
		gh = Jq
		eR = eP
		ap = gg
		bt = eQ
		bu = dE
		bv = dF
		bw = dG
		bx = dH
		bS = eo
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 3
	jO = c + 432
	oU = eQ - 213447717
	goto de
df:
	wq = 1
	m.StepsLeft = b - 1
	Js = Fn8618(m, gg, 43, wq, jO)
	a = m.M
	b = m.StepsLeft
	Jt = m.G1
	if Jt == wq {
		e = ac
		f = jO
		g = eP
		h = gg
		i = J
		j = c
		k = oU
		l = aC
		n = B
		o = dE
		p = dF
		q = dG
		r = dH
		t = eo
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 25
		goto a
	}
	wr = Js
	goto dg
dh:
	oV = gh
	goto di
dj:
	if oV != 0 {
		goto al
	}
	if ap&3 != 0 {
		goto al
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(ap)))
	gi = eR
	ww = Jw & 31
nR:
	oW = ww - 10
	switch oW {
	case 0:
		jR = oW
		dI = gi
		goto y
	default:
	case 5:
		goto nS
	case 11:
		wB = oW
		oX = gi
		goto do
	}
nT:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 1
	Jx = *(*int32)(unsafe.Add(a, _consts[25]))
	jP = c + 400
	eS = Jx
	goto dk
nS:
	wx = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	wy = base.B2i32(wx == 1)
	if wx == 1 {
		ia = ac
		mC = wy
		ib = gi
		ic = ap
		dk = J
		id = c
		ie = d
		ig = bt
		ih = aC
		ii = B
		ij = bu
		ik = bv
		il = bw
		im = bx
		iW = bS
		iX = O
		iY = K
		iZ = L
		i0 = N
		i5 = ag
		goto I
	}
	jR = wy
	dI = gi
	goto y
al:
	ws = base.I32_rotl(ap, int32(31))
	wt = base.B2i32(5 < uint32(ws))
	wu = 1
	if wu<<(uint(ws)%32)&43 != 0 {
		goto nU
	}
	wv = wu
nV:
	if wv == 0 {
		goto nT
	}
	gi = wt
	ww = ap&1 | 20
	goto nR
nU:
	wv = wt
	goto nV
dl:
	wz = 1
	m.StepsLeft = b - 1
	Jz = Fn8618(m, ap, eS, wz, jP)
	a = m.M
	b = m.StepsLeft
	JA = m.G1
	if JA == wz {
		e = ac
		f = jP
		g = eS
		h = ap
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 26
		goto a
	}
	jQ = Jz
	goto dm
dn:
	wA = base.B2i32(jQ == 0)
	if jQ == 0 {
		jR = wA
		dI = eS
		goto y
	}
	ia = ac
	mC = wA
	ib = eS
	ic = ap
	dk = J
	id = c
	ie = d
	ig = bt
	ih = aC
	ii = B
	ij = bu
	ik = bv
	il = bw
	im = bx
	iW = bS
	iX = O
	iY = K
	iZ = L
	i0 = N
	i5 = ag
	goto I
dp:
	wC = base.B2i32(uint32(ap) < 2)
	if uint32(ap) < 2 {
		ia = ac
		mC = wC
		ib = oX
		ic = ap
		dk = J
		id = c
		ie = d
		ig = bt
		ih = aC
		ii = B
		ij = bu
		ik = bv
		il = bw
		im = bx
		iW = bS
		iX = O
		iY = K
		iZ = L
		i0 = N
		i5 = ag
		goto I
	}
	wD = wC
	goto dq
dr:
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	jS = base.B2i32(JE&128 == 0)
	goto ds
dt:
	wE = JF
	goto du
dv:
	JG = m.G1
	if base.B2i32(JG == 0)|base.B2i32(d == 27) != 0 {
		goto nW
	}
nX:
	goto dw
nW:
	jT = 0
	JH = m.G1
	if JH == 2 {
		goto nY
	}
	aN = J
	wF = jT
	wG = jT
	s1 = float64(0)
nZ:
	JP = m.G1
	if JP == 2 {
		goto n0
	}
	wH = jT
n1:
	JW = m.G1
	if JW == 0 {
		goto n2
	}
	jV = wF
	wK = jT
	cy = wG
n3:
	JY = m.G1
	if JY == 0 {
		goto n4
	}
	o0 = jV
n5:
	J2 = m.G1
	wT = 0
	if base.B2i32(J2 == wT)|base.B2i32(wH == wT) != 0 {
		goto n6
	}
	Ee = s1
n7:
	J4 = m.G1
	if J4 == 0 {
		goto n8
	}
am:
	Ka = m.G1
	if Ka == 0 {
		goto n9
	}
an:
	Kk = m.G1
	if Kk == 1 {
		e = ac
		f = jS
		g = dI
		h = ap
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 27
		goto a
	}
	goto nX
nY:
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK - 20
	JL = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(JL)))
	JM = *(*int32)(unsafe.Add(a, uint32(jU)))
	JN = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	JO = *(*int32)(unsafe.Add(a, uint32(jU)+8))
	ZN = *(*float64)(unsafe.Add(a, uint32(jU)+12))
	aN = JM
	wF = JN
	wG = JO
	s1 = ZN
	goto nZ
oa:
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = 0
	Kd = m.G2
	Ke = m.G2
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Kf + 4
	Kg = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = aN
	*(*int32)(unsafe.Add(a, uint32(jW)+4)) = o0
	*(*int32)(unsafe.Add(a, uint32(jW)+8)) = cy
	*(*float64)(unsafe.Add(a, uint32(jW)+12)) = s1
	Kh = m.G2
	Ki = m.G2
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = Kj + 20
	goto an
n0:
	JQ = m.G2
	JR = m.G2
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	*(*int32)(unsafe.Add(a, uint32(JQ))) = JS - 4
	JT = m.G2
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	wH = JV
	goto n1
n2:
	JX = m.G0
	wI = JX - 16
	m.G0 = wI
	wJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	jV = wJ
	wK = wJ & 4
	cy = wI
	goto n3
n4:
	if wK != 0 {
		goto am
	}
	if jV&2 != 0 {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = jV | 2
	oY = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	wL = 63
	wM = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	gj = oY&wL - wM + int32(uint32(oY)>>12)&31*3600 + int32(uint32(oY)>>6)&wL*60
	wN = 86400
	if 86399 < uint32(gj) {
		goto oc
	}
	wO = gj
od:
	if gj < 0 {
		goto oe
	}
	oZ = wO
of:
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = oZ
	wP = oZ
	wQ = wM
og:
	J1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wR = wP + wQ
	if wR < 0 {
		goto oh
	}
	wS = base.B2i32(86399 < uint32(wR))
oi:
	o0 = J1 + wS
	goto n5
ob:
	JZ = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	J0 = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	wP = J0
	wQ = JZ
	goto og
oc:
	wO = gj - wN
	goto od
oe:
	oZ = gj + wN
	goto of
oh:
	wS = -1
	goto oi
n6:
	m.StepsLeft = b - 1
	ZO = Fn360(m, aN)
	a = m.M
	b = m.StepsLeft
	J3 = m.G1
	if J3 == 1 {
		goto oa
	}
	Ee = ZO
	goto n7
n8:
	wU = 4
	m.StepsLeft = b - 1
	Fn361(m, o0, Ee, cy+12, cy+8, cy+wU)
	a = m.M
	b = m.StepsLeft
	J5 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J6 | wU
	J7 = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	J8 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	J9 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = J7&131071 | J8<<22 | J9<<17
	goto am
n9:
	m.G0 = cy + 16
	goto an
dx:
	Km = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ap
	gk = Km
	jX = c + 384
	goto dy
dz:
	wV = 1
	m.StepsLeft = b - 1
	Ko = Fn8618(m, gk, 43, wV, jX)
	a = m.M
	b = m.StepsLeft
	Kp = m.G1
	if Kp == wV {
		e = ac
		f = gk
		g = dI
		h = jX
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 28
		goto a
	}
	o1 = Ko
	goto dA
dD:
	ep = *(*float64)(unsafe.Add(a, uint32(o2+12)))
	jZ = c + 688
	eu = base.I64_reinterpret_f64(ep)
	o3 = base.I32_wrap_i64(int64(uint64(eu)>>52)) & 2047
	wW = o3 - 1023
	if 1075 <= uint32(o3) {
		goto oj
	}
	if uint32(o3) <= 1022 {
		goto ok
	}
	EK = base.I64_extend_i32_u(wW)
	if eu<<(uint(EK)%64)&4503599627370495 == 0 {
		goto ol
	}
	EL = int64(-4503599627370496) >> (uint(EK) % 64) & eu
	*(*int64)(unsafe.Add(a, uint32(jZ))) = EL
	Eg = base.F64_sub(ep, base.F64_reinterpret_i64(EL))
om:
	iC = Eg
J:
	j0 = base.F64_eq(iC, float64(0))
	mU = iC
	X = ep
	goto dE
oj:
	*(*float64)(unsafe.Add(a, uint32(jZ))) = ep
	if base.B2i32(wW == 1024)&base.B2i32(eu&4503599627370495 != 0) != 0 {
		Eg = ep
		goto om
	}
	iC = base.F64_reinterpret_i64(eu & int64(-9223372036854775807-1))
	goto J
ok:
	*(*int64)(unsafe.Add(a, uint32(jZ))) = eu & int64(-9223372036854775807-1)
	iC = ep
	goto J
ol:
	*(*float64)(unsafe.Add(a, uint32(jZ))) = ep
	iC = base.F64_reinterpret_i64(eu & int64(-9223372036854775807-1))
	goto J
dF:
	if j0 != 0 {
		o4 = j0
		goto U
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[26]))
	j1 = Kt
	goto dG
dH:
	m.StepsLeft = b - 1
	Kv = Fn6068(m, ad, j1)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == 1 {
		e = ad
		f = j1
		g = dJ
		h = jY
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = mU
		u = X
		v = K
		w = L
		x = N
		y = al
		s = 29
		goto a
	}
	gl = Kv
	goto dI
dJ:
	wX = Kx
	goto dK
dL:
	wY = 1
	m.StepsLeft = b - 1
	Fn3997(m, wY, 16781534, 0)
	a = m.M
	b = m.StepsLeft
	Kz = m.G1
	if Kz == wY {
		e = ad
		f = gl
		g = dJ
		h = jY
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = mU
		u = X
		v = K
		w = L
		x = N
		y = al
		s = 30
		goto a
	}
	goto dM
dN:
	if base.F64_gt(X, float64(0)) != 0 {
		goto on
	}
	eq = base.F64_neg(X)
oo:
	j2 = c + 680
	ev = base.I64_reinterpret_f64(eq)
	o5 = base.I32_wrap_i64(int64(uint64(ev)>>52)) & 2047
	wZ = o5 - 1023
	if 1075 <= uint32(o5) {
		goto op
	}
	if uint32(o5) <= 1022 {
		goto oq
	}
	EM = base.I64_extend_i32_u(wZ)
	if ev<<(uint(EM)%64)&4503599627370495 == 0 {
		goto or
	}
	EN = int64(-4503599627370496) >> (uint(EM) % 64) & ev
	*(*int64)(unsafe.Add(a, uint32(j2))) = EN
	Eh = base.F64_sub(eq, base.F64_reinterpret_i64(EN))
os:
	mV = Eh
K:
	Ei = *(*float64)(unsafe.Add(a, uint32(c)+680))
	Ej = base.F64_div(Ei, float64(2.13447717e+08))
	Ek = base.F64_floor(Ej)
	o6 = 1
	gm = base.F64_eq(Ek, float64(0))
	s2 = Ek
	s3 = Ei
	ao = mV
	Y = Ej
	goto dO
on:
	eq = X
	goto oo
op:
	*(*float64)(unsafe.Add(a, uint32(j2))) = eq
	if base.B2i32(wZ == 1024)&base.B2i32(ev&4503599627370495 != 0) != 0 {
		Eh = eq
		goto os
	}
	mV = base.F64_reinterpret_i64(ev & int64(-9223372036854775807-1))
	goto K
oq:
	*(*int64)(unsafe.Add(a, uint32(j2))) = ev & int64(-9223372036854775807-1)
	mV = eq
	goto K
or:
	*(*float64)(unsafe.Add(a, uint32(j2))) = eq
	mV = base.F64_reinterpret_i64(ev & int64(-9223372036854775807-1))
	goto K
dP:
	if gm != 0 {
		aD = o6
		xe = gm
		Em = s2
		s6 = s3
		goto d3
	}
	gn = c + 672
	ew = base.I64_reinterpret_f64(Y)
	o7 = base.I32_wrap_i64(int64(uint64(ew)>>52)) & 2047
	w0 = o7 - 1023
	if 1075 <= uint32(o7) {
		goto ot
	}
	if uint32(o7) <= 1022 {
		goto ou
	}
	EO = base.I64_extend_i32_u(w0)
	if ew<<(uint(EO)%64)&4503599627370495 == 0 {
		goto ov
	}
	EP = int64(-4503599627370496) >> (uint(EO) % 64) & ew
	*(*int64)(unsafe.Add(a, uint32(gn))) = EP
	El = base.F64_sub(Y, base.F64_reinterpret_i64(EP))
ow:
	mW = El
L:
	ZP = *(*float64)(unsafe.Add(a, uint32(c)+672))
	o8 = gn
	fN = ZP
	iD = mW
	goto dQ
ot:
	*(*float64)(unsafe.Add(a, uint32(gn))) = Y
	if base.B2i32(w0 == 1024)&base.B2i32(ew&4503599627370495 != 0) != 0 {
		El = Y
		goto ow
	}
	mW = base.F64_reinterpret_i64(ew & int64(-9223372036854775807-1))
	goto L
ou:
	*(*int64)(unsafe.Add(a, uint32(gn))) = ew & int64(-9223372036854775807-1)
	mW = Y
	goto L
ov:
	*(*float64)(unsafe.Add(a, uint32(gn))) = Y
	mW = base.F64_reinterpret_i64(ew & int64(-9223372036854775807-1))
	goto L
dR:
	j3 = 0
	KD = m.G1
	if KD == 2 {
		goto ox
	}
	s4 = fN
	w1 = j3
	w2 = j3
	w3 = j3
oy:
	KL = m.G1
	if KL == 2 {
		goto oz
	}
	o9 = j3
oA:
	KS = m.G1
	if KS == 0 {
		goto oB
	}
	j5 = w1
	j6 = w2
	pb = w3
oC:
	KV = m.G1
	w5 = 0
	if base.B2i32(KV == w5)|base.B2i32(o9 == w5) != 0 {
		goto oD
	}
	dc = j5
oE:
	KY = m.G1
	if KY == 0 {
		goto oF
	}
	pc = j6
oG:
	KZ = m.G1
	if KZ == 0 {
		goto oH
	}
oI:
	K1 = m.G1
	if base.B2i32(K1 == 0)|base.B2i32(o9 == 1) != 0 {
		goto oJ
	}
o:
	K3 = m.G1
	if K3 == 0 {
		goto oK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Ld = m.G1
	if Ld == 1 {
		e = ad
		f = o8
		g = dJ
		h = gm
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = iD
		w = ao
		x = Y
		y = al
		s = 31
		goto a
	}
	gp = xa
	goto dS
ox:
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG - 20
	KH = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(KH)))
	ZQ = *(*float64)(unsafe.Add(a, uint32(j4)))
	KI = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	KJ = *(*int32)(unsafe.Add(a, uint32(j4)+16))
	KK = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	s4 = ZQ
	w1 = KK
	w2 = KI
	w3 = KJ
	goto oy
ap:
	K4 = m.G2
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K5))) = w9
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 + 4
	K9 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*float64)(unsafe.Add(a, uint32(j7))) = s4
	*(*int32)(unsafe.Add(a, uint32(j7)+8)) = w7
	*(*int32)(unsafe.Add(a, uint32(j7)+12)) = w8
	*(*int32)(unsafe.Add(a, uint32(j7)+16)) = pb
	La = m.G2
	Lb = m.G2
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)))
	*(*int32)(unsafe.Add(a, uint32(La))) = Lc + 20
	xa = 0
	goto ao
oz:
	KM = m.G2
	KN = m.G2
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	*(*int32)(unsafe.Add(a, uint32(KM))) = KO - 4
	KP = m.G2
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)))
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)))
	o9 = KR
	goto oA
oB:
	KT = m.G0
	pa = KT - 16
	m.G0 = pa
	w4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(pa)+12)) = w4
	KU = *(*int32)(unsafe.Add(a, _consts[14]))
	j5 = w4
	j6 = KU
	pb = pa
	goto oC
oD:
	m.StepsLeft = b - 1
	KW = Fn4455(m, j5, j6, 4, 20)
	a = m.M
	b = m.StepsLeft
	KX = m.G1
	if KX == 1 {
		w7 = j5
		w8 = j6
		w9 = 0
		goto ap
	}
	dc = KW
	goto oE
oF:
	*(*float64)(unsafe.Add(a, uint32(dc+12))) = s4
	pc = base.B2i32(dc == 0)
	goto oG
oH:
	if pc != 0 {
		goto o
	}
	if dc&3 != 0 {
		goto o
	}
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	if K0&8 != 0 {
		goto o
	}
	goto oI
oJ:
	m.StepsLeft = b - 1
	Fn8424(m, dc)
	a = m.M
	b = m.StepsLeft
	w6 = 1
	K2 = m.G1
	if K2 == w6 {
		w7 = dc
		w8 = pc
		w9 = w6
		goto ap
	}
	goto o
oK:
	m.G0 = pb + 16
	xa = dc
	goto ao
dT:
	Lf = *(*int32)(unsafe.Add(a, _consts[27]))
	gq = Lf
	goto dU
dV:
	xb = Lg
	goto dW
dX:
	Lh = m.G1
	if base.B2i32(Lh == 0)|base.B2i32(d == 32) != 0 {
		goto oL
	}
	pd = gq
oM:
	Lk = m.G1
	if Lk == 0 {
		goto oN
	}
oO:
	j8 = pd
	goto dY
oL:
	m.StepsLeft = b - 1
	Li = Fn7932(m, 16825293, 5)
	a = m.M
	b = m.StepsLeft
	Lj = m.G1
	if Lj == 1 {
		e = ad
		f = gq
		g = dJ
		h = gp
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = iD
		w = ao
		x = Y
		y = al
		s = 32
		goto a
	}
	pd = Li
	goto oM
oN:
	*(*int32)(unsafe.Add(a, _consts[27])) = pd
	goto oO
dZ:
	s5 = iD
	goto d0
d1:
	xc = 0
	m.StepsLeft = b - 1
	Ln = Fn8618(m, gp, j8, xc, xc)
	a = m.M
	b = m.StepsLeft
	Lo = m.G1
	if Lo == 1 {
		e = ad
		f = j8
		g = dJ
		h = gp
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = s5
		w = ao
		x = Y
		y = al
		s = 33
		goto a
	}
	xd = Ln
	goto d2
d4:
	fO = base.F64_mul(ao, float64(86400))
	j9 = c + 664
	ex = base.I64_reinterpret_f64(fO)
	pe = base.I32_wrap_i64(int64(uint64(ex)>>52)) & 2047
	xf = pe - 1023
	if 1075 <= uint32(pe) {
		goto oP
	}
	if uint32(pe) <= 1022 {
		goto oQ
	}
	EQ = base.I64_extend_i32_u(xf)
	if ex<<(uint(EQ)%64)&4503599627370495 == 0 {
		goto oR
	}
	ER = int64(-4503599627370496) >> (uint(EQ) % 64) & ex
	*(*int64)(unsafe.Add(a, uint32(j9))) = ER
	En = base.F64_sub(fO, base.F64_reinterpret_i64(ER))
oS:
	mX = En
M:
	mY = base.F64_mul(mX, float64(1e+09))
	ES = base.I64_reinterpret_f64(mY)
	xg = base.I32_wrap_i64(int64(uint64(ES)>>52)) & 2047
	if uint32(xg) <= 1074 {
		goto oT
	}
	Eq = mY
oU:
	Er = Eq
oV:
	xh = 1
	Es = *(*float64)(unsafe.Add(a, uint32(c)+664))
	gr = base.F64_gt(X, float64(0))
	eT = base.I32_trunc_sat_f64_s(Er)<<(uint(xh)%32) | xh
	gs = base.I32_trunc_sat_f64_s(Es)
	aI = Es
	iE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(s6))
	goto d5
oP:
	*(*float64)(unsafe.Add(a, uint32(j9))) = fO
	if base.B2i32(xf == 1024)&base.B2i32(ex&4503599627370495 != 0) != 0 {
		En = fO
		goto oS
	}
	mX = base.F64_reinterpret_i64(ex & int64(-9223372036854775807-1))
	goto M
oQ:
	*(*int64)(unsafe.Add(a, uint32(j9))) = ex & int64(-9223372036854775807-1)
	mX = fO
	goto M
oR:
	*(*float64)(unsafe.Add(a, uint32(j9))) = fO
	mX = base.F64_reinterpret_i64(ex & int64(-9223372036854775807-1))
	goto M
oT:
	if uint32(xg) <= 1021 {
		goto oW
	}
	mZ = base.F64_abs(mY)
	m0 = base.F64_sub(base.F64_add(base.F64_add(mZ, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), mZ)
	if base.F64_gt(m0, float64(0.5)) != 0 {
		goto oX
	}
	Eo = base.F64_add(mZ, m0)
	if base.F64_le(m0, float64(-0.5)) == 0 {
		m1 = Eo
		goto aq
	}
	m1 = base.F64_add(Eo, float64(1))
aq:
	if ES < 0 {
		goto oY
	}
	Ep = m1
oZ:
	Eq = Ep
	goto oU
oW:
	Er = base.F64_mul(mY, float64(0))
	goto oV
oX:
	m1 = base.F64_add(base.F64_add(mZ, m0), float64(-1))
	goto aq
oY:
	Ep = base.F64_neg(m1)
	goto oZ
d6:
	if gr != 0 {
		aO = eT
		by = gs
		xl = db
		a4 = iE
		goto eg
	}
	Lr = *(*int32)(unsafe.Add(a, _consts[28]))
	gt = Lr
	goto d7
d8:
	xi = Ls
	goto d9
ea:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(d == 34) != 0 {
		goto o0
	}
	pf = gt
o1:
	Lw = m.G1
	if Lw == 0 {
		goto o2
	}
o3:
	ka = pf
	goto eb
o0:
	m.StepsLeft = b - 1
	Lu = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	Lv = m.G1
	if Lv == 1 {
		e = ad
		f = aD
		g = gr
		h = eT
		i = aa
		j = c
		k = gs
		l = gt
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = aI
		u = X
		v = iE
		w = ao
		x = Y
		y = al
		s = 34
		goto a
	}
	pf = Lu
	goto o1
o2:
	*(*int32)(unsafe.Add(a, _consts[28])) = pf
	goto o3
ec:
	pg = 0 - gs
	s7 = base.F64_neg(iE)
	goto ed
ee:
	xj = 0
	m.StepsLeft = b - 1
	Lz = Fn8618(m, eT, ka, xj, xj)
	a = m.M
	b = m.StepsLeft
	LA = m.G1
	if LA == 1 {
		e = ad
		f = aD
		g = gr
		h = eT
		i = aa
		j = c
		k = pg
		l = ka
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = aI
		u = X
		v = s7
		w = ao
		x = Y
		y = al
		s = 35
		goto a
	}
	xk = Lz
	goto ef
eh:
	ph = gr
	goto ei
ej:
	if ph != 0 {
		goto ar
	}
	if aO&3 != 0 {
		goto ar
	}
	LD = *(*int32)(unsafe.Add(a, uint32(aO)))
	dL = LD & 31
o4:
	pj = dL - 10
	switch pj {
	case 0:
		kd = pj
		ke = dL
		ce = bi
		goto z
	default:
		xp = dL
	case 5:
		goto o5
	case 11:
		xs = pj
		pk = dL
		pl = bi
		goto eo
	}
o6:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 1
	LE = *(*int32)(unsafe.Add(a, _consts[25]))
	kb = c + 656
	gu = xp
	eU = LE
	goto ek
o5:
	xn = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	xo = base.B2i32(xn == 1)
	if xn == 1 {
		hv = ad
		hw = aD
		lR = xo
		lS = aO
		d7 = aa
		hx = by
		hy = dL
		hz = B
		hA = ah
		hB = bi
		hC = ai
		hD = aj
		iN = aI
		iO = X
		iP = a4
		iQ = ao
		iR = Y
		i4 = al
		goto F
	}
	kd = xo
	ke = dL
	ce = bi
	goto z
ar:
	pi = base.I32_rotl(aO, int32(31))
	if int32(1)<<(uint(pi)%32)&43 != 0 {
		goto o7
	}
	xm = 0
o8:
	if xm != 0 {
		xp = pi
		goto o6
	}
	dL = aO&1 | 20
	goto o4
o7:
	xm = base.B2i32(uint32(pi) <= 5)
	goto o8
el:
	xq = 1
	m.StepsLeft = b - 1
	LG = Fn8618(m, aO, eU, xq, kb)
	a = m.M
	b = m.StepsLeft
	LH = m.G1
	if LH == xq {
		e = ad
		f = aD
		g = kb
		h = aO
		i = aa
		j = c
		k = by
		l = gu
		n = B
		o = ah
		p = eU
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 36
		goto a
	}
	kc = LG
	goto em
en:
	xr = base.B2i32(kc == 0)
	if kc == 0 {
		kd = xr
		ke = gu
		ce = eU
		goto z
	}
	hv = ad
	hw = aD
	lR = xr
	lS = aO
	d7 = aa
	hx = by
	hy = gu
	hz = B
	hA = ah
	hB = eU
	hC = ai
	hD = aj
	iN = aI
	iO = X
	iP = a4
	iQ = ao
	iR = Y
	i4 = al
	goto F
ep:
	xt = base.B2i32(uint32(aO) < 2)
	if uint32(aO) < 2 {
		hv = ad
		hw = aD
		lR = xt
		lS = aO
		d7 = aa
		hx = by
		hy = pk
		hz = B
		hA = ah
		hB = pl
		hC = ai
		hD = aj
		iN = aI
		iO = X
		iP = a4
		iQ = ao
		iR = Y
		i4 = al
		goto F
	}
	xu = xt
	goto eq
er:
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	xv = 0
	xw = base.B2i32(LL&128 == xv)
	if xw == xv {
		goto o9
	}
	xx = 1
pa:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aO
	pm = xw
	kf = c + 640
	bz = xx
	goto es
o9:
	LM = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	xx = LM
	goto pa
et:
	xy = 1
	m.StepsLeft = b - 1
	LO = Fn8618(m, bz, 43, xy, kf)
	a = m.M
	b = m.StepsLeft
	LP = m.G1
	if LP == xy {
		e = ad
		f = aD
		g = pm
		h = kf
		i = aa
		j = c
		k = by
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 37
		goto a
	}
	a5 = LO
	goto eu
ev:
	pn = pm
	goto ew
ex:
	if pn != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+624)) = 1
		kg = c + 624
		goto ey
	}
	LS = base.B2i32(a5 < 0)
	if a5 < 0 {
		xD = LS
		goto eD
	}
	xz = base.B2i32(2000000000 <= uint32(a5))
	if 2000000000 <= uint32(a5) {
		xJ = xz
		km = a5
		pp = by
		kn = ce
		goto eP
	}
	W = ad
	bb = aD
	fi = xz
	T = a5
	A = aa
	dj = by
	fj = bz
	fk = B
	cP = ah
	cl = ce
	cm = ai
	cQ = aj
	ct = aI
	cu = X
	bY = a4
	ae = ao
	af = Y
	Z = al
	goto e
ez:
	xA = 1
	m.StepsLeft = b - 1
	LU = Fn8618(m, a5, 60, xA, kg)
	a = m.M
	b = m.StepsLeft
	LV = m.G1
	if LV == xA {
		e = ad
		f = aD
		g = kg
		h = a5
		i = aa
		j = c
		k = by
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 38
		goto a
	}
	kh = LU
	goto eA
eB:
	xB = base.B2i32(kh == 0)
	if kh == 0 {
		xF = xB
		gw = a5
		kj = by
		goto eI
	}
	xC = xB
	goto eC
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 2000000001
	gv = c + 608
	ki = by - 1
	goto eF
eG:
	xE = 1
	m.StepsLeft = b - 1
	LZ = Fn8618(m, a5, 43, xE, gv)
	a = m.M
	b = m.StepsLeft
	L0 = m.G1
	if L0 == xE {
		e = ad
		f = aD
		g = gv
		h = a5
		i = aa
		j = c
		k = ki
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 39
		goto a
	}
	po = LZ
	goto eH
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2000000001
	L9 = *(*int32)(unsafe.Add(a, _consts[29]))
	kk = c + 592
	gx = L9
	goto eK
eL:
	xG = 1
	m.StepsLeft = b - 1
	Mb = Fn8618(m, gw, gx, xG, kk)
	a = m.M
	b = m.StepsLeft
	Mc = m.G1
	if Mc == xG {
		e = ad
		f = aD
		g = kk
		h = gw
		i = aa
		j = c
		k = kj
		l = bz
		n = B
		o = ah
		p = gx
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 40
		goto a
	}
	kl = Mb
	goto eM
eN:
	xH = base.B2i32(kl == 0)
	if kl == 0 {
		W = ad
		bb = aD
		fi = xH
		T = gw
		A = aa
		dj = kj
		fj = bz
		fk = B
		cP = ah
		cl = gx
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	xI = xH
	goto eO
eQ:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 2000000001
	gy = c + 576
	ko = pp + 1
	goto eR
eS:
	xK = 1
	m.StepsLeft = b - 1
	Mg = Fn8618(m, km, 45, xK, gy)
	a = m.M
	b = m.StepsLeft
	Mh = m.G1
	if Mh == xK {
		e = ad
		f = aD
		g = gy
		h = km
		i = aa
		j = c
		k = ko
		l = bz
		n = B
		o = ah
		p = kn
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 41
		goto a
	}
	pq = Mg
	goto eT
eU:
	Mk = *(*int32)(unsafe.Add(a, _consts[30]))
	kp = Mk
	goto eV
eW:
	m.StepsLeft = b - 1
	Mm = Fn6068(m, cz, kp)
	a = m.M
	b = m.StepsLeft
	Mn = m.G1
	if Mn == 1 {
		e = bA
		f = cz
		g = bB
		h = kp
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 42
		goto a
	}
	kq = Mm
	goto eX
eY:
	Mp = base.B2i32(kq == 0)
	if kq == 0 {
		x2 = bA
		pD = cz
		pE = bB
		pF = Mp
		pG = bC
		pH = b3
		pI = bD
		pJ = B
		pK = bE
		pL = bF
		pM = bG
		pN = bH
		tc = bT
		td = bU
		te = bV
		tf = bW
		tg = bX
		tx = bZ
		goto fo
	}
	Mq = *(*int32)(unsafe.Add(a, _consts[31]))
	gz = Mq
	goto eZ
e0:
	xL = Mr
	goto e1
e2:
	Ms = m.G1
	if base.B2i32(Ms == 0)|base.B2i32(d == 43) != 0 {
		goto pb
	}
	ps = gz
pc:
	Mv = m.G1
	if Mv == 0 {
		goto pd
	}
pe:
	kr = ps
	goto e3
pb:
	m.StepsLeft = b - 1
	Mt = Fn7932(m, 16831903, 4)
	a = m.M
	b = m.StepsLeft
	Mu = m.G1
	if Mu == 1 {
		e = bA
		f = cz
		g = bB
		h = gz
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 43
		goto a
	}
	ps = Mt
	goto pc
pd:
	*(*int32)(unsafe.Add(a, _consts[31])) = ps
	goto pe
e4:
	xM = 0
	m.StepsLeft = b - 1
	Mx = Fn8618(m, cz, kr, xM, xM)
	a = m.M
	b = m.StepsLeft
	My = m.G1
	if My == 1 {
		e = bA
		f = cz
		g = bB
		h = kr
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 44
		goto a
	}
	bj = Mx
	goto e5
e6:
	MA = *(*int32)(unsafe.Add(a, _consts[32]))
	ks = MA
	goto e7
e8:
	m.StepsLeft = b - 1
	MC = Fn6068(m, bj, ks)
	a = m.M
	b = m.StepsLeft
	MD = m.G1
	if MD == 1 {
		e = bA
		f = bj
		g = bB
		h = ks
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 45
		goto a
	}
	kt = MC
	goto e9
fa:
	if kt != 0 {
		cA = bA
		aP = bj
		cB = bB
		pw = kt
		cC = bC
		cD = b3
		cE = bD
		cF = bE
		cG = bF
		cH = bG
		cI = bH
		cr = bT
		cs = bU
		cW = bV
		cX = bW
		cY = bX
		c0 = bZ
		goto W
	}
	gA = 1
	MF = base.B2i32(b3&gA == 0)
	if b3&gA == 0 {
		ab = bA
		aJ = bj
		fV = bB
		ja = MF
		I = bC
		bl = gA
		bm = bD
		a0 = bE
		a1 = bF
		a2 = bG
		ax = bH
		aW = bT
		O = bU
		K = bV
		L = bW
		N = bX
		av = bZ
		goto x
	}
	MG = base.B2i32(bj == 0)
	if bj == 0 {
		pt = MG
		goto as
	}
	xN = bj & 3
	if xN != 0 {
		pt = xN
		goto as
	}
	xO = *(*int32)(unsafe.Add(a, uint32(bj)))
	xP = base.B2i32(xO&31 == 15)
	if xO&31 == 15 {
		ab = bA
		aJ = bj
		fV = bB
		ja = xP
		I = bC
		bl = gA
		bm = bD
		a0 = bE
		a1 = bF
		a2 = bG
		ax = bH
		aW = bT
		O = bU
		K = bV
		L = bW
		N = bX
		av = bZ
		goto x
	}
	pt = xP
as:
	pu = pt
	pv = gA
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn3989(m, bj, 15)
	a = m.M
	b = m.StepsLeft
	MI = m.G1
	if MI == 1 {
		e = bA
		f = bj
		g = bB
		h = pu
		i = bC
		j = c
		k = pv
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 46
		goto a
	}
	goto fd
fe:
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	xQ = aP & 1
	if xQ != 0 {
		ku = xQ
		m6 = cr
		m7 = cs
		goto N
	}
	ML = base.B2i32(aP == 0)
	if aP == 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = ML
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	xR = aP & 2
	if xR != 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = xR
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	MM = *(*int32)(unsafe.Add(a, uint32(aP)))
	px = MM&31 - 4
	switch px {
	case 0:
		goto pf
	default:
		C = cA
		a6 = aP
		bI = cB
		eW = px
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	case 6:
		ku = px
		m6 = cr
		m7 = cs
	case 11:
		goto pg
	}
N:
	MN = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	ab = cA
	aJ = MN
	fV = cB
	ja = ku
	I = cC
	bl = cD
	bm = cE
	a0 = cF
	a1 = cG
	a2 = cH
	ax = cI
	aW = m6
	O = m7
	K = cW
	L = cX
	N = cY
	av = c0
	goto x
pf:
	er = *(*float64)(unsafe.Add(a, uint32(aP+12)))
	ET = base.I64_reinterpret_f64(er)
	xU = base.I32_wrap_i64(int64(uint64(ET)>>52)) & 2047
	if uint32(xU) <= 1074 {
		goto ph
	}
	Ev = er
pi:
	m5 = Ev
pj:
	py = base.F64_ne(m5, er)
	if py != 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = py
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = m5
		E = er
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	ku = py
	m6 = m5
	m7 = er
	goto N
pg:
	xS = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	xT = base.B2i32(xS == 3)
	if xS == 3 {
		ku = xT
		m6 = cr
		m7 = cs
		goto N
	}
	C = cA
	a6 = aP
	bI = cB
	eW = xT
	z = cC
	a7 = cD
	ay = cE
	cK = B
	U = cF
	V = cG
	P = cH
	R = cI
	Q = cr
	E = cs
	F = cW
	G = cX
	H = cY
	D = c0
	goto f
ph:
	if uint32(xU) <= 1021 {
		goto pk
	}
	m2 = base.F64_abs(er)
	m3 = base.F64_sub(base.F64_add(base.F64_add(m2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), m2)
	if base.F64_gt(m3, float64(0.5)) != 0 {
		goto pl
	}
	Et = base.F64_add(m2, m3)
	if base.F64_le(m3, float64(-0.5)) == 0 {
		m4 = Et
		goto at
	}
	m4 = base.F64_add(Et, float64(1))
at:
	if ET < 0 {
		goto pm
	}
	Eu = m4
pn:
	Ev = Eu
	goto pi
pk:
	m5 = base.F64_mul(er, float64(0))
	goto pj
pl:
	m4 = base.F64_add(base.F64_add(m2, m3), float64(-1))
	goto at
pm:
	Eu = base.F64_neg(m4)
	goto pn
fh:
	MP = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	MQ = *(*int32)(unsafe.Add(a, uint32(cJ)+32))
	MR = *(*int32)(unsafe.Add(a, uint32(cJ)+28))
	EF = *(*float32)(unsafe.Add(a, uint32(cJ)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	x1 = 63
	MS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ky = MS&-6 | 1
	kz = pA & x1
	kA = MP
	kB = MR
	kC = int32(uint32(pA)>>6) & x1
	kD = int32(uint32(pA)>>12) & 31
	kE = MQ
	m8 = base.F64_promote_f32(EF)
	tw = EF
	goto fi
fj:
	pB = 0
	m.StepsLeft = b - 1
	MU = Fn368(m, kv, kw, kx, kA, kE, kB, m8, pB, pB, pB, kD, kC, kz, ky)
	a = m.M
	b = m.StepsLeft
	MV = m.G1
	if MV == 1 {
		e = kv
		f = ky
		g = kz
		h = kw
		i = cJ
		j = c
		k = kx
		l = pz
		n = kA
		o = kB
		p = kC
		q = kD
		r = kE
		t = m8
		u = s8
		v = s9
		w = ta
		x = tb
		y = tw
		s = 47
		goto a
	}
	pC = MU
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn4013(m, eV, 16871255)
	a = m.M
	b = m.StepsLeft
	MY = m.G1
	if MY == 1 {
		e = eV
		f = gB
		g = gC
		h = gD
		i = gE
		j = c
		k = gF
		l = gG
		n = gH
		o = gI
		p = gJ
		q = gK
		r = gL
		t = iF
		u = iG
		v = iH
		w = iI
		x = iJ
		y = i2
		s = 48
		goto a
	}
	goto fm
fn:
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	M1 = *(*int32)(unsafe.Add(a, _consts[33]))
	kF = M1
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3986(m, kF, 16907828, 0)
	a = m.M
	b = m.StepsLeft
	M3 = m.G1
	if M3 == 1 {
		e = kF
		f = pD
		g = pE
		h = pF
		i = pG
		j = c
		k = pH
		l = pI
		n = pJ
		o = pK
		p = pL
		q = pM
		r = pN
		t = tc
		u = td
		v = te
		w = tf
		x = tg
		y = tx
		s = 49
		goto a
	}
	goto fs
ft:
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	M6 = *(*int32)(unsafe.Add(a, _consts[26]))
	kG = M6
	goto fv
fw:
	m.StepsLeft = b - 1
	M8 = Fn6068(m, C, kG)
	a = m.M
	b = m.StepsLeft
	M9 = m.G1
	if M9 == 1 {
		e = C
		f = a6
		g = bI
		h = kG
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 50
		goto a
	}
	kH = M8
	goto fx
fy:
	x3 = Na
	goto fz
fA:
	Nb = m.G1
	if base.B2i32(Nb == 0)|base.B2i32(d == 51) != 0 {
		goto po
	}
pp:
	goto fB
po:
	x4 = 1
	m.StepsLeft = b - 1
	Fn3997(m, x4, 16781534, 0)
	a = m.M
	b = m.StepsLeft
	Nc = m.G1
	if Nc == x4 {
		e = C
		f = a6
		g = bI
		h = kH
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 51
		goto a
	}
	goto pp
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	kI = c + 304
	goto fD
fE:
	x5 = 1
	m.StepsLeft = b - 1
	Nf = Fn8618(m, a6, 60, x5, kI)
	a = m.M
	b = m.StepsLeft
	Ng = m.G1
	if Ng == x5 {
		e = C
		f = a6
		g = bI
		h = kI
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 52
		goto a
	}
	az = Nf
	goto fF
fG:
	kJ = kI
	goto fH
fI:
	if kJ != 0 {
		dM = a6
		x9 = kJ
		goto fQ
	}
	Nj = *(*int32)(unsafe.Add(a, _consts[34]))
	gM = Nj
	goto fJ
fK:
	x6 = Nk
	goto fL
fM:
	Nl = m.G1
	if base.B2i32(Nl == 0)|base.B2i32(d == 53) != 0 {
		goto pq
	}
	pO = gM
pr:
	No = m.G1
	if No == 0 {
		goto ps
	}
pt:
	kK = pO
	goto fN
pq:
	m.StepsLeft = b - 1
	Nm = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	Nn = m.G1
	if Nn == 1 {
		e = C
		f = a6
		g = bI
		h = gM
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 53
		goto a
	}
	pO = Nm
	goto pr
ps:
	*(*int32)(unsafe.Add(a, _consts[34])) = pO
	goto pt
fO:
	x7 = 0
	m.StepsLeft = b - 1
	Nq = Fn8618(m, a6, kK, x7, x7)
	a = m.M
	b = m.StepsLeft
	Nr = m.G1
	if Nr == 1 {
		e = C
		f = a6
		g = bI
		h = kK
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 54
		goto a
	}
	x8 = Nq
	goto fP
fR:
	Nt = *(*int32)(unsafe.Add(a, _consts[35]))
	gN = Nt
	goto fS
fT:
	ya = Nu
	goto fU
fV:
	Nv = m.G1
	if base.B2i32(Nv == 0)|base.B2i32(d == 55) != 0 {
		goto pu
	}
	pP = gN
pv:
	Ny = m.G1
	if Ny == 0 {
		goto pw
	}
px:
	kL = pP
	goto fW
pu:
	m.StepsLeft = b - 1
	Nw = Fn7932(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	Nx = m.G1
	if Nx == 1 {
		e = C
		f = dM
		g = bI
		h = gN
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 55
		goto a
	}
	pP = Nw
	goto pv
pw:
	*(*int32)(unsafe.Add(a, _consts[35])) = pP
	goto px
fX:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 426895435
	kM = c + 288
	goto fY
fZ:
	yb = 1
	m.StepsLeft = b - 1
	NB = Fn8618(m, dM, kL, yb, kM)
	a = m.M
	b = m.StepsLeft
	NC = m.G1
	if NC == yb {
		e = C
		f = dM
		g = kM
		h = kL
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 56
		goto a
	}
	a3 = NB
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 426895435
	gO = c + 272
	goto f2
f3:
	yc = 1
	m.StepsLeft = b - 1
	NF = Fn8618(m, dM, 37, yc, gO)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == yc {
		e = C
		f = dM
		g = gO
		h = a3
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 57
		goto a
	}
	dN = NF
	goto f4
f5:
	NI = *(*int32)(unsafe.Add(a, _consts[36]))
	gP = NI
	goto f6
f7:
	yd = NJ
	goto f8
f9:
	NK = m.G1
	if base.B2i32(NK == 0)|base.B2i32(d == 58) != 0 {
		goto py
	}
	pQ = gP
pz:
	NN = m.G1
	if NN == 0 {
		goto pA
	}
pB:
	kN = pQ
	goto ga
py:
	m.StepsLeft = b - 1
	NL = Fn7932(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	NM = m.G1
	if NM == 1 {
		e = C
		f = dN
		g = gO
		h = a3
		i = z
		j = c
		k = gP
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 58
		goto a
	}
	pQ = NL
	goto pz
pA:
	*(*int32)(unsafe.Add(a, _consts[36])) = pQ
	goto pB
gb:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 3
	kO = c + 256
	goto gc
gd:
	ye = 1
	m.StepsLeft = b - 1
	NQ = Fn8618(m, dN, kN, ye, kO)
	a = m.M
	b = m.StepsLeft
	NR = m.G1
	if NR == ye {
		e = C
		f = dN
		g = kO
		h = a3
		i = z
		j = c
		k = kN
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 59
		goto a
	}
	eX = NQ
	goto ge
gf:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 3
	kP = c + 240
	goto gg
gh:
	yf = 1
	m.StepsLeft = b - 1
	NU = Fn8618(m, dN, 37, yf, kP)
	a = m.M
	b = m.StepsLeft
	NV = m.G1
	if NV == yf {
		e = C
		f = dN
		g = kP
		h = a3
		i = z
		j = c
		k = eX
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 60
		goto a
	}
	kQ = NU
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 172801
	gQ = c + 224
	goto gk
gl:
	yg = 1
	m.StepsLeft = b - 1
	NY = Fn8618(m, kQ, 42, yg, gQ)
	a = m.M
	b = m.StepsLeft
	NZ = m.G1
	if NZ == yg {
		e = C
		f = kQ
		g = gQ
		h = a3
		i = z
		j = c
		k = eX
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 61
		goto a
	}
	dO = NY
	goto gm
gn:
	N1 = *(*int32)(unsafe.Add(a, _consts[37]))
	gR = N1
	goto gp
gq:
	yh = N2
	goto gr
gs:
	N3 = m.G1
	if base.B2i32(N3 == 0)|base.B2i32(d == 62) != 0 {
		goto pC
	}
	pR = gR
pD:
	N6 = m.G1
	if N6 == 0 {
		goto pE
	}
pF:
	kR = pR
	goto gt
pC:
	m.StepsLeft = b - 1
	N4 = Fn7932(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	N5 = m.G1
	if N5 == 1 {
		e = C
		f = dO
		g = gQ
		h = a3
		i = z
		j = c
		k = eX
		l = gR
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 62
		goto a
	}
	pR = N4
	goto pD
pE:
	*(*int32)(unsafe.Add(a, _consts[37])) = pR
	goto pF
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 3
	kS = c + 208
	cf = eX >> 1
	goto gv
gw:
	yi = 1
	m.StepsLeft = b - 1
	N9 = Fn8618(m, dO, kR, yi, kS)
	a = m.M
	b = m.StepsLeft
	Oa = m.G1
	if Oa == yi {
		e = C
		f = dO
		g = kS
		h = a3
		i = z
		j = c
		k = cf
		l = kR
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 63
		goto a
	}
	kT = N9
	goto gx
gy:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	kU = c + 192
	goto gz
gA:
	yj = 1
	m.StepsLeft = b - 1
	Od = Fn8618(m, dO, 37, yj, kU)
	a = m.M
	b = m.StepsLeft
	Oe = m.G1
	if Oe == yj {
		e = C
		f = dO
		g = kU
		h = a3
		i = z
		j = c
		k = cf
		l = kT
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 64
		goto a
	}
	kV = Od
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 2000000001
	kW = c + 176
	dd = kT >> 1
	goto gD
gE:
	yk = 1
	m.StepsLeft = b - 1
	Oh = Fn8618(m, kV, 42, yk, kW)
	a = m.M
	b = m.StepsLeft
	Oi = m.G1
	if Oi == yk {
		e = C
		f = kV
		g = kW
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 65
		goto a
	}
	de = Oh
	goto gF
gG:
	dP = kW
	goto gH
gI:
	if dP != 0 {
		aQ = de
		aE = a3
		a8 = cf
		bJ = dd
		yr = az
		goto g0
	}
	Ol = *(*int32)(unsafe.Add(a, _consts[38]))
	gS = Ol
	goto gJ
gK:
	yl = Om
	goto gL
gM:
	On = m.G1
	if base.B2i32(On == 0)|base.B2i32(d == 66) != 0 {
		goto pG
	}
	pS = gS
pH:
	Oq = m.G1
	if Oq == 0 {
		goto pI
	}
pJ:
	kX = pS
	goto gN
pG:
	m.StepsLeft = b - 1
	Oo = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	Op = m.G1
	if Op == 1 {
		e = C
		f = de
		g = dP
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = gS
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 66
		goto a
	}
	pS = Oo
	goto pH
pI:
	*(*int32)(unsafe.Add(a, _consts[38])) = pS
	goto pJ
gO:
	ym = 0
	m.StepsLeft = b - 1
	Os = Fn8618(m, a3, kX, ym, ym)
	a = m.M
	b = m.StepsLeft
	Ot = m.G1
	if Ot == 1 {
		e = C
		f = de
		g = dP
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = kX
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 67
		goto a
	}
	kY = Os
	goto gP
gQ:
	Ov = *(*int32)(unsafe.Add(a, _consts[39]))
	gT = Ov
	goto gR
gS:
	yn = Ow
	goto gT
gU:
	Ox = m.G1
	if base.B2i32(Ox == 0)|base.B2i32(d == 68) != 0 {
		goto pK
	}
	pT = gT
pL:
	OA = m.G1
	if OA == 0 {
		goto pM
	}
pN:
	kZ = pT
	goto gV
pK:
	m.StepsLeft = b - 1
	Oy = Fn7932(m, 16936918, 2)
	a = m.M
	b = m.StepsLeft
	Oz = m.G1
	if Oz == 1 {
		e = C
		f = de
		g = dP
		h = kY
		i = z
		j = c
		k = cf
		l = dd
		n = gT
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 68
		goto a
	}
	pT = Oy
	goto pL
pM:
	*(*int32)(unsafe.Add(a, _consts[39])) = pT
	goto pN
gW:
	yo = 0
	pU = yo - cf
	pV = yo - dd
	goto gX
gY:
	yp = 0
	m.StepsLeft = b - 1
	OD = Fn8618(m, de, kZ, yp, yp)
	a = m.M
	b = m.StepsLeft
	OE = m.G1
	if OE == 1 {
		e = C
		f = de
		g = dP
		h = kY
		i = z
		j = c
		k = pU
		l = pV
		n = kZ
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 69
		goto a
	}
	yq = OD
	goto gZ
g1:
	pW = dP
	goto g2
g3:
	if pW != 0 {
		goto au
	}
	if aQ&3 != 0 {
		goto au
	}
	OH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dQ = OH & 31
pO:
	pY = dQ - 10
	switch pY {
	case 0:
		k2 = pY
		k3 = dQ
		cg = V
		goto B
	default:
		yv = dQ
	case 5:
		goto pP
	case 11:
		yy = pY
		pZ = dQ
		p0 = V
		goto g8
	}
pQ:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 1
	OI = *(*int32)(unsafe.Add(a, _consts[25]))
	k0 = c + 160
	gU = yv
	eY = OI
	goto g4
pP:
	yt = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	yu = base.B2i32(yt == 1)
	if yt == 1 {
		le = aQ
		lf = yu
		gZ = bJ
		g0 = dQ
		g1 = V
		goto C
	}
	k2 = yu
	k3 = dQ
	cg = V
	goto B
au:
	pX = base.I32_rotl(aQ, int32(31))
	if int32(1)<<(uint(pX)%32)&43 != 0 {
		goto pR
	}
	ys = 0
pS:
	if ys != 0 {
		yv = pX
		goto pQ
	}
	dQ = aQ&1 | 20
	goto pO
pR:
	ys = base.B2i32(uint32(pX) <= 5)
	goto pS
g5:
	yw = 1
	m.StepsLeft = b - 1
	OK = Fn8618(m, aQ, eY, yw, k0)
	a = m.M
	b = m.StepsLeft
	OL = m.G1
	if OL == yw {
		e = C
		f = aQ
		g = k0
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = gU
		o = U
		p = eY
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 70
		goto a
	}
	k1 = OK
	goto g6
g7:
	yx = base.B2i32(k1 == 0)
	if k1 == 0 {
		k2 = yx
		k3 = gU
		cg = eY
		goto B
	}
	le = aQ
	lf = yx
	gZ = bJ
	g0 = gU
	g1 = eY
	goto C
g9:
	yz = base.B2i32(uint32(aQ) < 2)
	if uint32(aQ) < 2 {
		le = aQ
		lf = yz
		gZ = bJ
		g0 = pZ
		g1 = p0
		goto C
	}
	yA = yz
	goto ha
hb:
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	yB = 0
	yC = base.B2i32(OP&128 == yB)
	if yC == yB {
		goto pT
	}
	yD = 1
pU:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aQ
	k4 = c + 144
	p1 = yC
	bK = yD
	goto hc
pT:
	OQ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	yD = OQ
	goto pU
hd:
	yE = 1
	m.StepsLeft = b - 1
	OS = Fn8618(m, bK, 43, yE, k4)
	a = m.M
	b = m.StepsLeft
	OT = m.G1
	if OT == yE {
		e = C
		f = k4
		g = p1
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 71
		goto a
	}
	a9 = OS
	goto he
hf:
	p2 = p1
	goto hg
hh:
	if p2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
		k5 = c + 128
		goto hi
	}
	OW = base.B2i32(a9 < 0)
	if a9 < 0 {
		yJ = OW
		goto hn
	}
	yF = base.B2i32(2000000000 <= uint32(a9))
	if 2000000000 <= uint32(a9) {
		lb = a9
		yP = yF
		p4 = bJ
		lc = cg
		goto hz
	}
	S = a9
	eZ = yF
	df = bJ
	e0 = bK
	dg = cg
	goto g
hj:
	yG = 1
	m.StepsLeft = b - 1
	OY = Fn8618(m, a9, 60, yG, k5)
	a = m.M
	b = m.StepsLeft
	OZ = m.G1
	if OZ == yG {
		e = C
		f = a9
		g = k5
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 72
		goto a
	}
	k6 = OY
	goto hk
hl:
	yH = base.B2i32(k6 == 0)
	if k6 == 0 {
		gW = a9
		yL = yH
		k8 = bJ
		goto hs
	}
	yI = yH
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2000000001
	gV = c + 112
	k7 = bJ - 1
	goto hp
hq:
	yK = 1
	m.StepsLeft = b - 1
	O3 = Fn8618(m, a9, 43, yK, gV)
	a = m.M
	b = m.StepsLeft
	O4 = m.G1
	if O4 == yK {
		e = C
		f = a9
		g = gV
		h = aE
		i = z
		j = c
		k = a8
		l = k7
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 73
		goto a
	}
	p3 = O3
	goto hr
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2000000001
	O7 = *(*int32)(unsafe.Add(a, _consts[29]))
	k9 = c + 96
	gX = O7
	goto hu
hv:
	yM = 1
	m.StepsLeft = b - 1
	O9 = Fn8618(m, gW, gX, yM, k9)
	a = m.M
	b = m.StepsLeft
	Pa = m.G1
	if Pa == yM {
		e = C
		f = gW
		g = k9
		h = aE
		i = z
		j = c
		k = a8
		l = k8
		n = bK
		o = U
		p = gX
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 74
		goto a
	}
	la = O9
	goto hw
hx:
	yN = base.B2i32(la == 0)
	if la == 0 {
		S = gW
		eZ = yN
		df = k8
		e0 = bK
		dg = gX
		goto g
	}
	yO = yN
	goto hy
hA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2000000001
	gY = c + 80
	ld = p4 + 1
	goto hB
hC:
	yQ = 1
	m.StepsLeft = b - 1
	Pe = Fn8618(m, lb, 45, yQ, gY)
	a = m.M
	b = m.StepsLeft
	Pf = m.G1
	if Pf == yQ {
		e = C
		f = lb
		g = gY
		h = aE
		i = z
		j = c
		k = a8
		l = ld
		n = bK
		o = U
		p = lc
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 75
		goto a
	}
	p5 = Pe
	goto hD
hE:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	yS = base.B2i32(yR&128 == 0)
	if yR&128 == 0 {
		S = 1
		eZ = yS
		df = gZ
		e0 = g0
		dg = g1
		goto g
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(z)+32))
	yT = Pi
	yU = yS
	goto hF
hG:
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	p6 = cL & 128
	if df == 0 {
		goto pV
	}
	y1 = 0
	if p6 == y1 {
		g3 = cL
		e2 = y1
		g4 = P
		goto av
	}
	if cL&2 != 0 {
		goto pW
	}
	y2 = cL | 2
	*(*int32)(unsafe.Add(a, uint32(z))) = y2
	qb = *(*int32)(unsafe.Add(a, uint32(z)+20))
	y3 = 63
	Pp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	g2 = qb&y3 - Pp + int32(uint32(qb)>>12)&31*3600 + int32(uint32(qb)>>6)&y3*60
	y4 = 86400
	y5 = g2 + y4
	if 86399 < uint32(g2) {
		goto pX
	}
	y6 = g2
pY:
	if g2 < 0 {
		goto pZ
	}
	qc = y6
p0:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = qc
	g3 = y2
	e2 = qc
	g4 = y5
av:
	e3 = df + e2
	y7 = 0
	y8 = base.B2i32(y7 <= e3)
	if y8 == y7 {
		goto p1
	}
	y9 = base.B2i32(uint32(e3) < 86400)
	if uint32(e3) < 86400 {
		e4 = y9
		e5 = a8
		e6 = e3
		dR = g3
		e7 = e2
		e8 = g4
		goto h
	}
	e4 = y9
	e5 = a8 + 1
	e6 = e3 - 86400
	dR = g3
	e7 = e2
	e8 = g4
h:
	lg = e4
	e9 = e5
	ak = e6
	ch = dR
	fa = dR & 128
	dh = e7
	g5 = e8
	goto hH
pV:
	p7 = 0
	Pk = base.B2i32(p6 == p7)
	if p6 == p7 {
		e4 = Pk
		e5 = a8
		e6 = p7
		dR = cL
		e7 = dg
		e8 = P
		goto h
	}
	yV = 0
	yW = base.B2i32(cL&2 == yV)
	if yW == yV {
		goto p2
	}
	yX = cL | 2
	*(*int32)(unsafe.Add(a, uint32(z))) = yX
	p8 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	yY = 63
	Pm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e1 = p8&yY - Pm + int32(uint32(p8)>>12)&31*3600 + int32(uint32(p8)>>6)&yY*60
	yZ = 86400
	y0 = e1 + yZ
	if 86399 < uint32(e1) {
		goto p3
	}
	p9 = e1
p4:
	Pn = base.B2i32(e1 < 0)
	if e1 < 0 {
		goto p5
	}
	qa = p9
p6:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = qa
	e4 = Pn
	e5 = a8
	e6 = qa
	dR = yX
	e7 = p9
	e8 = y0
	goto h
p2:
	Pl = *(*int32)(unsafe.Add(a, uint32(z)+24))
	e4 = yW
	e5 = a8
	e6 = Pl
	dR = cL
	e7 = dg
	e8 = P
	goto h
p3:
	p9 = e1 - yZ
	goto p4
p5:
	qa = y0
	goto p6
pW:
	Po = *(*int32)(unsafe.Add(a, uint32(z)+24))
	g3 = cL
	e2 = Po
	g4 = P
	goto av
pX:
	y6 = g2 - y4
	goto pY
pZ:
	qc = y5
	goto p0
p1:
	e4 = y8
	e5 = a8 - 1
	e6 = e3 + 86400
	dR = g3
	e7 = e2
	e8 = g4
	goto h
hI:
	za = Pq
	goto hJ
hK:
	Pr = m.G1
	if Pr == 0 {
		goto p7
	}
	qe = lg
	qf = e9
	bL = fa
	dS = g5
	fb = R
p8:
	Pt = m.G1
	if base.B2i32(Pt == 0)|base.B2i32(d == 76) != 0 {
		goto p9
	}
	iK = Q
qa:
	Pv = m.G1
	if Pv == 0 {
		goto qb
	}
	qk = qe
	ql = qf
	qm = bL
	qn = dS
	qo = fb
	th = iK
qc:
	PE = m.G1
	if base.B2i32(PE == 0)|base.B2i32(d == 77) != 0 {
		goto qd
	}
qe:
	qp = qk
	zu = ql
	qq = qm
	qr = qn
	qs = qo
	ti = th
qf:
	PG = m.G1
	if PG == 0 {
		goto qg
	}
	qt = qp
	g6 = zu
	g7 = qq
	lh = qr
	li = qs
	iL = ti
	goto hL
p7:
	if fa != 0 {
		qk = lg
		ql = e9
		qm = fa
		qn = g5
		qo = R
		th = Q
		goto qc
	}
	zb = ch & 1
	if zb != 0 {
		qp = zb
		zu = e9
		qq = fa
		qr = g5
		qs = R
		ti = Q
		goto qf
	}
	qd = *(*int32)(unsafe.Add(a, uint32(z)+20))
	zc = int32(uint32(qd) >> 17)
	Ps = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qe = zc
	qf = qd
	bL = int32(uint32(qd)>>22) & 15
	dS = zc & 31
	fb = Ps
	goto p8
p9:
	m.StepsLeft = b - 1
	ZR = Fn360(m, z)
	a = m.M
	b = m.StepsLeft
	Pu = m.G1
	if Pu == 1 {
		e = C
		f = S
		g = qe
		h = aE
		i = z
		j = c
		k = qf
		l = ak
		n = ch
		o = bL
		p = dh
		q = dS
		r = fb
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 76
		goto a
	}
	iK = ZR
	goto qa
qb:
	qg = c + 700
	zd = c + 696
	Pw = base.B2i32(bL < 3)
	ci = fb - Pw
	if base.F64_eq(iK, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto qh
	}
	if bL < 3 {
		goto qi
	}
	qi = bL
qj:
	PA = base.I32_div_s(qi*979-2919, int32(32))
	zj = ci * 1461
	zk = 2
	if ci < 0 {
		goto qk
	}
	zl = int32(uint32(zj) >> (uint(zk) % 32))
ql:
	if ci < 0 {
		goto qm
	}
	PC = base.I32_div_u_s(ci, int32(100))
	qj = PC
qn:
	zn = dS + PA + zl - qj + qj>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(zn), iK) != 0 {
		goto qo
	}
	zq = zn
	zr = 1
qp:
	*(*int32)(unsafe.Add(a, uint32(zd))) = zr
	*(*int32)(unsafe.Add(a, uint32(qg))) = zq
qq:
	zs = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = zs
	PD = *(*int32)(unsafe.Add(a, uint32(z)))
	zt = PD | 1
	*(*int32)(unsafe.Add(a, uint32(z))) = zt
	ha = zt
	aq = aE
	at = zs
	hb = ch
	ba = bL
	cM = qg
	aF = dS
	aG = fb
	aX = iK
	goto l
qh:
	if bL < 3 {
		goto qr
	}
	ze = bL
qs:
	Px = base.I32_div_s(ze*979-2919, int32(32))
	zf = ci * 1461
	zg = 2
	if ci < 0 {
		goto qt
	}
	zh = int32(uint32(zf) >> (uint(zg) % 32))
qu:
	if ci < 0 {
		goto qv
	}
	Pz = base.I32_div_u_s(ci, int32(100))
	qh = Pz
qw:
	*(*int32)(unsafe.Add(a, uint32(qg))) = dS + Px + zh - qh + qh>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(zd))) = 1
	goto qq
qr:
	ze = bL + 12
	goto qs
qt:
	zh = zf >> (uint(zg) % 32)
	goto qu
qv:
	zi = -1
	Py = base.I32_div_u_s(ci^zi, int32(100))
	qh = Py ^ zi
	goto qw
qi:
	qi = bL + 12
	goto qj
qk:
	zl = zj >> (uint(zk) % 32)
	goto ql
qm:
	zm = -1
	PB = base.I32_div_u_s(ci^zm, int32(100))
	qj = PB ^ zm
	goto qn
qo:
	zo = 0
	if bL < 3 {
		goto qx
	}
	zp = zo
qy:
	zq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fb+zp+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(qi+1), float64(30.6001)))), base.F64_convert_i32_s(dS)), float64(-1524)))
	zr = zo
	goto qp
qx:
	zp = -1
	goto qy
qd:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	PF = m.G1
	if PF == 1 {
		e = C
		f = S
		g = qk
		h = aE
		i = z
		j = c
		k = ql
		l = ak
		n = ch
		o = qm
		p = dh
		q = qn
		r = qo
		t = th
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 77
		goto a
	}
	goto qe
qg:
	PH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ha = qp
	aq = aE
	at = PH
	hb = ch
	ba = qq
	cM = dh
	aF = qr
	aG = qs
	aX = ti
	goto l
hM:
	if g7 != 0 {
		qA = qt
		qB = ch
		qC = g7
		qD = lh
		qE = li
		tj = iL
		goto hR
	}
	zv = ch & 1
	if zv != 0 {
		qF = zv
		dU = ch
		dV = g7
		dW = dh
		dX = lh
		dY = li
		es = iL
		goto X
	}
	qu = *(*int32)(unsafe.Add(a, uint32(z)+20))
	zw = int32(uint32(qu) >> 17)
	PJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qv = zw
	lj = qu
	bM = int32(uint32(qu)>>22) & 15
	dT = zw & 31
	fc = PJ
	goto hN
hO:
	m.StepsLeft = b - 1
	ZS = Fn360(m, z)
	a = m.M
	b = m.StepsLeft
	PL = m.G1
	if PL == 1 {
		e = C
		f = S
		g = qv
		h = aE
		i = z
		j = c
		k = g6
		l = ak
		n = lj
		o = bM
		p = dh
		q = dT
		r = fc
		t = iL
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 78
		goto a
	}
	iM = ZS
	goto hP
hQ:
	qw = c + 700
	zx = c + 696
	PN = base.B2i32(bM < 3)
	cj = fc - PN
	if base.F64_eq(iM, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto qz
	}
	if bM < 3 {
		goto qA
	}
	qy = bM
qB:
	PR = base.I32_div_s(qy*979-2919, int32(32))
	zD = cj * 1461
	zE = 2
	if cj < 0 {
		goto qC
	}
	zF = int32(uint32(zD) >> (uint(zE) % 32))
qD:
	if cj < 0 {
		goto qE
	}
	PT = base.I32_div_u_s(cj, int32(100))
	qz = PT
qF:
	zH = dT + PR + zF - qz + qz>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(zH), iM) != 0 {
		goto qG
	}
	zK = zH
	zL = 1
qH:
	*(*int32)(unsafe.Add(a, uint32(zx))) = zL
	*(*int32)(unsafe.Add(a, uint32(qw))) = zK
qI:
	PU = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = PU
	PV = *(*int32)(unsafe.Add(a, uint32(z)))
	zM = PV | 1
	*(*int32)(unsafe.Add(a, uint32(z))) = zM
	qF = zM
	dU = lj
	dV = bM
	dW = qw
	dX = dT
	dY = fc
	es = iM
	goto X
qz:
	if bM < 3 {
		goto qJ
	}
	zy = bM
qK:
	PO = base.I32_div_s(zy*979-2919, int32(32))
	zz = cj * 1461
	zA = 2
	if cj < 0 {
		goto qL
	}
	zB = int32(uint32(zz) >> (uint(zA) % 32))
qM:
	if cj < 0 {
		goto qN
	}
	PQ = base.I32_div_u_s(cj, int32(100))
	qx = PQ
qO:
	*(*int32)(unsafe.Add(a, uint32(qw))) = dT + PO + zB - qx + qx>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(zx))) = 1
	goto qI
qJ:
	zy = bM + 12
	goto qK
qL:
	zB = zz >> (uint(zA) % 32)
	goto qM
qN:
	zC = -1
	PP = base.I32_div_u_s(cj^zC, int32(100))
	qx = PP ^ zC
	goto qO
qA:
	qy = bM + 12
	goto qB
qC:
	zF = zD >> (uint(zE) % 32)
	goto qD
qE:
	zG = -1
	PS = base.I32_div_u_s(cj^zG, int32(100))
	qz = PS ^ zG
	goto qF
qG:
	zI = 0
	if bM < 3 {
		goto qP
	}
	zJ = zI
qQ:
	zK = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fc+zJ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(qy+1), float64(30.6001)))), base.F64_convert_i32_s(dT)), float64(-1524)))
	zL = zI
	goto qH
qP:
	zJ = -1
	goto qQ
hS:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	PX = m.G1
	if PX == 1 {
		e = C
		f = S
		g = qA
		h = aE
		i = z
		j = c
		k = g6
		l = ak
		n = qB
		o = qC
		p = dh
		q = qD
		r = qE
		t = tj
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 79
		goto a
	}
	goto hT
hU:
	PZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zN = g6 + PZ
	lk = base.B2i32(0 <= zN)
	ll = zN
	goto hV
hW:
	if lk != 0 {
		zP = lk
		g9 = aE
		fd = ll
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	g8 = c + 48
	lm = ll + 213447717
	goto hX
hY:
	zO = 1
	m.StepsLeft = b - 1
	P2 = Fn8618(m, aE, 45, zO, g8)
	a = m.M
	b = m.StepsLeft
	P3 = m.G1
	if P3 == zO {
		e = C
		f = S
		g = g8
		h = aE
		i = z
		j = c
		k = lm
		l = ak
		n = dU
		o = dV
		p = dW
		q = dX
		r = dY
		t = es
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 80
		goto a
	}
	qG = P2
	goto hZ
h1:
	P6 = base.B2i32(uint32(fd) < 213447717)
	if uint32(fd) < 213447717 {
		ha = P6
		aq = g9
		at = fd
		hb = dU
		ba = dV
		cM = dW
		aF = dX
		aG = dY
		aX = es
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3
	ln = c - -64
	qH = fd - 213447717
	goto h2
h3:
	zQ = 1
	m.StepsLeft = b - 1
	P8 = Fn8618(m, g9, 43, zQ, ln)
	a = m.M
	b = m.StepsLeft
	P9 = m.G1
	if P9 == zQ {
		e = C
		f = S
		g = ln
		h = g9
		i = z
		j = c
		k = qH
		l = ak
		n = dU
		o = dV
		p = dW
		q = dX
		r = dY
		t = es
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 81
		goto a
	}
	zR = P8
	goto h4
h5:
	qI = ha
	goto h6
h7:
	if qI != 0 {
		goto aw
	}
	if aq&3 != 0 {
		goto aw
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(aq)))
	dZ = Qc & 31
qR:
	qK = dZ - 10
	switch qK {
	case 0:
		lq = qK
		hd = dZ
		d0 = cM
		goto D
	default:
		zV = dZ
	case 5:
		goto qS
	case 11:
		zY = qK
		qL = dZ
		qM = cM
		goto ic
	}
qT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	Qd = *(*int32)(unsafe.Add(a, _consts[25]))
	lo = c + 32
	hc = zV
	fe = Qd
	goto h8
qS:
	zT = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	zU = base.B2i32(zT == 1)
	if zT == 1 {
		hg = zU
		lw = aq
		hh = dZ
		hi = cM
		goto E
	}
	lq = zU
	hd = dZ
	d0 = cM
	goto D
aw:
	qJ = base.I32_rotl(aq, int32(31))
	if int32(1)<<(uint(qJ)%32)&43 != 0 {
		goto qU
	}
	zS = 0
qV:
	if zS != 0 {
		zV = qJ
		goto qT
	}
	dZ = aq&1 | 20
	goto qR
qU:
	zS = base.B2i32(uint32(qJ) <= 5)
	goto qV
h9:
	zW = 1
	m.StepsLeft = b - 1
	Qf = Fn8618(m, aq, fe, zW, lo)
	a = m.M
	b = m.StepsLeft
	Qg = m.G1
	if Qg == zW {
		e = C
		f = S
		g = lo
		h = aq
		i = z
		j = c
		k = at
		l = ak
		n = hc
		o = ba
		p = fe
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 82
		goto a
	}
	lp = Qf
	goto ia
ib:
	zX = base.B2i32(lp == 0)
	if lp == 0 {
		lq = zX
		hd = hc
		d0 = fe
		goto D
	}
	hg = zX
	lw = aq
	hh = hc
	hi = fe
	goto E
id:
	zZ = base.B2i32(uint32(aq) < 2)
	if uint32(aq) < 2 {
		hg = zZ
		lw = aq
		hh = qL
		hi = qM
		goto E
	}
	z0 = zZ
	goto ie
ig:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ff = base.B2i32(Qk&128 == 0)
	goto ih
ii:
	z1 = Ql
	goto ij
ik:
	Qm = m.G1
	if base.B2i32(Qm == 0)|base.B2i32(d == 83) != 0 {
		goto qW
	}
qX:
	goto il
qW:
	lr = 0
	Qn = m.G1
	if Qn == 2 {
		goto qY
	}
	aR = z
	z2 = lr
	z3 = lr
	tk = float64(0)
qZ:
	Qv = m.G1
	if Qv == 2 {
		goto q0
	}
	z4 = lr
q1:
	QC = m.G1
	if QC == 0 {
		goto q2
	}
	lt = z2
	z7 = lr
	cN = z3
q3:
	QE = m.G1
	if QE == 0 {
		goto q4
	}
	qP = lt
q5:
	QI = m.G1
	Ag = 0
	if base.B2i32(QI == Ag)|base.B2i32(z4 == Ag) != 0 {
		goto q6
	}
	Ex = tk
q7:
	QK = m.G1
	if QK == 0 {
		goto q8
	}
ax:
	QQ = m.G1
	if QQ == 0 {
		goto q9
	}
ay:
	Q0 = m.G1
	if Q0 == 1 {
		e = C
		f = S
		g = ff
		h = aq
		i = z
		j = c
		k = at
		l = ak
		n = hd
		o = ba
		p = d0
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 83
		goto a
	}
	goto qX
qY:
	Qo = m.G2
	Qp = m.G2
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)))
	*(*int32)(unsafe.Add(a, uint32(Qo))) = Qq - 20
	Qr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(Qr)))
	Qs = *(*int32)(unsafe.Add(a, uint32(ls)))
	Qt = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	Qu = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	ZT = *(*float64)(unsafe.Add(a, uint32(ls)+12))
	aR = Qs
	z2 = Qt
	z3 = Qu
	tk = ZT
	goto qZ
ra:
	QR = m.G2
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	*(*int32)(unsafe.Add(a, uint32(QS))) = 0
	QT = m.G2
	QU = m.G2
	QV = *(*int32)(unsafe.Add(a, uint32(QU)))
	*(*int32)(unsafe.Add(a, uint32(QT))) = QV + 4
	QW = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(QW)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = aR
	*(*int32)(unsafe.Add(a, uint32(lu)+4)) = qP
	*(*int32)(unsafe.Add(a, uint32(lu)+8)) = cN
	*(*float64)(unsafe.Add(a, uint32(lu)+12)) = tk
	QX = m.G2
	QY = m.G2
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)))
	*(*int32)(unsafe.Add(a, uint32(QX))) = QZ + 20
	goto ay
q0:
	Qw = m.G2
	Qx = m.G2
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)))
	*(*int32)(unsafe.Add(a, uint32(Qw))) = Qy - 4
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	QB = *(*int32)(unsafe.Add(a, uint32(QA)))
	z4 = QB
	goto q1
q2:
	QD = m.G0
	z5 = QD - 16
	m.G0 = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	lt = z6
	z7 = z6 & 4
	cN = z5
	goto q3
q4:
	if z7 != 0 {
		goto ax
	}
	if lt&2 != 0 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = lt | 2
	qN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	z8 = 63
	z9 = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	he = qN&z8 - z9 + int32(uint32(qN)>>12)&31*3600 + int32(uint32(qN)>>6)&z8*60
	Aa = 86400
	if 86399 < uint32(he) {
		goto rc
	}
	Ab = he
rd:
	if he < 0 {
		goto re
	}
	qO = Ab
rf:
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = qO
	Ac = qO
	Ad = z9
rg:
	QH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Ae = Ac + Ad
	if Ae < 0 {
		goto rh
	}
	Af = base.B2i32(86399 < uint32(Ae))
ri:
	qP = QH + Af
	goto q5
rb:
	QF = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	QG = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	Ac = QG
	Ad = QF
	goto rg
rc:
	Ab = he - Aa
	goto rd
re:
	qO = he + Aa
	goto rf
rh:
	Af = -1
	goto ri
q6:
	m.StepsLeft = b - 1
	ZU = Fn360(m, aR)
	a = m.M
	b = m.StepsLeft
	QJ = m.G1
	if QJ == 1 {
		goto ra
	}
	Ex = ZU
	goto q7
q8:
	Ah = 4
	m.StepsLeft = b - 1
	Fn361(m, qP, Ex, cN+12, cN+8, cN+Ah)
	a = m.M
	b = m.StepsLeft
	QL = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = QL
	QM = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = QM | Ah
	QN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	QO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	QP = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = QN&131071 | QO<<22 | QP<<17
	goto ax
q9:
	m.G0 = cN + 16
	goto ay
im:
	Q2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	lv = c + 16
	hf = Q2
	goto in
io:
	Ai = 1
	m.StepsLeft = b - 1
	Q4 = Fn8618(m, hf, 43, Ai, lv)
	a = m.M
	b = m.StepsLeft
	Q5 = m.G1
	if Q5 == Ai {
		e = C
		f = S
		g = ff
		h = lv
		i = z
		j = c
		k = at
		l = ak
		n = hf
		o = ba
		p = d0
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 84
		goto a
	}
	qQ = Q4
	goto ip
ir:
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	lx = base.B2i32(Q8&128 == 0)
	goto is
it:
	Aj = Q9
	goto iu
iv:
	Ra = m.G1
	if base.B2i32(Ra == 0)|base.B2i32(d == 85) != 0 {
		goto rj
	}
rk:
	goto iw
rj:
	ly = 0
	Rb = m.G1
	if Rb == 2 {
		goto rl
	}
	aS = z
	Ak = ly
	Al = ly
	tl = float64(0)
rm:
	Rj = m.G1
	if Rj == 2 {
		goto rn
	}
	Am = ly
ro:
	Rq = m.G1
	if Rq == 0 {
		goto rp
	}
	lA = Ak
	Ap = ly
	cO = Al
rq:
	Rs = m.G1
	if Rs == 0 {
		goto rr
	}
	qT = lA
rs:
	Rw = m.G1
	Ay = 0
	if base.B2i32(Rw == Ay)|base.B2i32(Am == Ay) != 0 {
		goto rt
	}
	Ey = tl
ru:
	Ry = m.G1
	if Ry == 0 {
		goto rv
	}
az:
	RE = m.G1
	if RE == 0 {
		goto rw
	}
aA:
	RO = m.G1
	if RO == 1 {
		e = C
		f = S
		g = hg
		h = lx
		i = z
		j = c
		k = at
		l = ak
		n = hh
		o = ba
		p = hi
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 85
		goto a
	}
	goto rk
rl:
	Rc = m.G2
	Rd = m.G2
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	*(*int32)(unsafe.Add(a, uint32(Rc))) = Re - 20
	Rf = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(Rf)))
	Rg = *(*int32)(unsafe.Add(a, uint32(lz)))
	Rh = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	Ri = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	ZV = *(*float64)(unsafe.Add(a, uint32(lz)+12))
	aS = Rg
	Ak = Rh
	Al = Ri
	tl = ZV
	goto rm
rx:
	RF = m.G2
	RG = *(*int32)(unsafe.Add(a, uint32(RF)))
	*(*int32)(unsafe.Add(a, uint32(RG))) = 0
	RH = m.G2
	RI = m.G2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	*(*int32)(unsafe.Add(a, uint32(RH))) = RJ + 4
	RK = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(RK)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = aS
	*(*int32)(unsafe.Add(a, uint32(lB)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(lB)+8)) = cO
	*(*float64)(unsafe.Add(a, uint32(lB)+12)) = tl
	RL = m.G2
	RM = m.G2
	RN = *(*int32)(unsafe.Add(a, uint32(RM)))
	*(*int32)(unsafe.Add(a, uint32(RL))) = RN + 20
	goto aA
rn:
	Rk = m.G2
	Rl = m.G2
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	*(*int32)(unsafe.Add(a, uint32(Rk))) = Rm - 4
	Rn = m.G2
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)))
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	Am = Rp
	goto ro
rp:
	Rr = m.G0
	An = Rr - 16
	m.G0 = An
	Ao = *(*int32)(unsafe.Add(a, uint32(aS)))
	lA = Ao
	Ap = Ao & 4
	cO = An
	goto rq
rr:
	if Ap != 0 {
		goto az
	}
	if lA&2 != 0 {
		goto ry
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = lA | 2
	qR = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	Aq = 63
	Ar = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	hj = qR&Aq - Ar + int32(uint32(qR)>>12)&31*3600 + int32(uint32(qR)>>6)&Aq*60
	As = 86400
	if 86399 < uint32(hj) {
		goto rz
	}
	At = hj
rA:
	if hj < 0 {
		goto rB
	}
	qS = At
rC:
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = qS
	Au = qS
	Av = Ar
rD:
	Rv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Aw = Au + Av
	if Aw < 0 {
		goto rE
	}
	Ax = base.B2i32(86399 < uint32(Aw))
rF:
	qT = Rv + Ax
	goto rs
ry:
	Rt = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	Ru = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	Au = Ru
	Av = Rt
	goto rD
rz:
	At = hj - As
	goto rA
rB:
	qS = hj + As
	goto rC
rE:
	Ax = -1
	goto rF
rt:
	m.StepsLeft = b - 1
	ZW = Fn360(m, aS)
	a = m.M
	b = m.StepsLeft
	Rx = m.G1
	if Rx == 1 {
		goto rx
	}
	Ey = ZW
	goto ru
rv:
	Az = 4
	m.StepsLeft = b - 1
	Fn361(m, qT, Ey, cO+12, cO+8, cO+Az)
	a = m.M
	b = m.StepsLeft
	Rz = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = Rz
	RA = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = RA | Az
	RB = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	RC = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	RD = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = RB&131071 | RC<<22 | RD<<17
	goto az
rw:
	m.G0 = cO + 16
	goto aA
ix:
	RQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	AA = RQ
	goto iy
iz:
	if ak != 0 {
		bN = C
		b4 = S
		d5 = qU
		b5 = am
		aH = z
		d6 = qV
		c1 = D
		goto c
	}
	qW = base.B2i32(S == 0)
	goto iA
iB:
	if qW != 0 {
		goto aB
	}
	if S&3 != 0 {
		goto aB
	}
	RT = *(*int32)(unsafe.Add(a, uint32(S)))
	d1 = RT & 31
rG:
	qY = d1 - 10
	switch qY {
	case 0:
		bN = C
		b4 = S
		d5 = qY
		b5 = am
		aH = z
		d6 = d1
		c1 = D
		goto c
	default:
		AE = d1
	case 5:
		goto rH
	case 11:
		AH = qY
		qZ = d1
		goto iG
	}
rI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	RU = *(*int32)(unsafe.Add(a, _consts[25]))
	lC = RU
	hk = AE
	goto iC
rH:
	AC = *(*int32)(unsafe.Add(a, uint32(S+12)))
	AD = base.B2i32(AC == 1)
	if AC == 1 {
		q0 = AD
		di = d1
		goto Y
	}
	bN = C
	b4 = S
	d5 = AD
	b5 = am
	aH = z
	d6 = d1
	c1 = D
	goto c
aB:
	qX = base.I32_rotl(S, int32(31))
	if int32(1)<<(uint(qX)%32)&43 != 0 {
		goto rJ
	}
	AB = 0
rK:
	if AB != 0 {
		AE = qX
		goto rI
	}
	d1 = S&1 | 20
	goto rG
rJ:
	AB = base.B2i32(uint32(qX) <= 5)
	goto rK
iD:
	AF = 1
	m.StepsLeft = b - 1
	RW = Fn8618(m, S, lC, AF, c)
	a = m.M
	b = m.StepsLeft
	RX = m.G1
	if RX == AF {
		e = C
		f = S
		g = lC
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = hk
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 86
		goto a
	}
	lD = RW
	goto iE
iF:
	AG = base.B2i32(lD == 0)
	if lD == 0 {
		bN = C
		b4 = S
		d5 = AG
		b5 = am
		aH = z
		d6 = hk
		c1 = D
		goto c
	}
	q0 = AG
	di = hk
	goto Y
iH:
	AI = base.B2i32(2 <= uint32(S))
	if 2 <= uint32(S) {
		bN = C
		b4 = S
		d5 = AI
		b5 = am
		aH = z
		d6 = qZ
		c1 = D
		goto c
	}
	AJ = AI
	goto iI
iJ:
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	hl = base.B2i32(R1&128 == 0)
	goto iK
iL:
	AK = R2
	goto iM
iN:
	R3 = m.G1
	if base.B2i32(R3 == 0)|base.B2i32(d == 87) != 0 {
		goto rL
	}
rM:
	R5 = m.G1
	if R5 == 0 {
		goto rN
	}
	AL = hl
rO:
	AM = AL
	goto iO
rL:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	R4 = m.G1
	if R4 == 1 {
		e = C
		f = S
		g = hl
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 87
		goto a
	}
	goto rM
rN:
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if q1 != 0 {
		bN = C
		b4 = S
		d5 = q1
		b5 = am
		aH = z
		d6 = di
		c1 = D
		goto c
	}
	AL = q1
	goto rO
iP:
	if C == 0 {
		goto aC
	}
	if C&3 != 0 {
		goto aC
	}
	hm = C + 4
p:
	lE = *(*int32)(unsafe.Add(a, uint32(hm)))
	if lE == 0 {
		goto rP
	}
	R7 = int32(*(*uint16)(unsafe.Add(a, uint32(lE))))
	if R7&8220 != 0 {
		goto rQ
	}
	AP = lE
rR:
	AQ = AP
rS:
	AR = *(*int32)(unsafe.Add(a, uint32(z)))
	lF = AR
	hn = AQ
	ho = base.B2i32(AR&128 == 0)
	goto iQ
aC:
	switch C {
	case 0:
		hm = 18723716
		goto p
	default:
	case 2:
		goto rT
	case 6:
		goto rU
	}
	if C&1 != 0 {
		goto rV
	}
	AN = 18725212
rW:
	hm = AN
	goto p
rU:
	hm = 18723712
	goto p
rT:
	hm = 18723708
	goto p
rV:
	AN = 18723644
	goto rW
rP:
	AQ = 0
	goto rS
rQ:
	AO = lE
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(AO+20)))
	R8 = int32(*(*uint16)(unsafe.Add(a, uint32(q2))))
	if R8&8220 != 0 {
		AO = q2
		goto rX
	}
	AP = q2
	goto rR
iR:
	AS = R9
	goto iS
iT:
	Sa = m.G1
	if base.B2i32(Sa == 0)|base.B2i32(d == 88) != 0 {
		goto rY
	}
rZ:
	Sc = m.G1
	if Sc != 0 {
		goto r0
	}
	Sd = *(*int32)(unsafe.Add(a, uint32(z)))
	AT = Sd
r1:
	lG = AT
	goto iU
rY:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	Sb = m.G1
	if Sb == 1 {
		e = lF
		f = hn
		g = ho
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 88
		goto a
	}
	goto rZ
r0:
	AT = lF
	goto r1
iV:
	Z8 = *(*float32)(unsafe.Add(a, uint32(z)+12))
	i3 = Z8
	goto iW
iX:
	q3 = 0
	Sg = m.G1
	if Sg == 2 {
		goto r2
	}
	q4 = hn
	q5 = 36
	lH = 17199780
	AU = q3
	AV = q3
r3:
	Sq = m.G1
	if Sq == 2 {
		goto r4
	}
	AW = q3
r5:
	Sx = m.G1
	if Sx == 0 {
		goto r6
	}
	q7 = AU
	q8 = AV
r7:
	SC = m.G1
	AY = 0
	if base.B2i32(SC == AY)|base.B2i32(AW == AY) != 0 {
		goto r8
	}
	AZ = lH
r9:
	SF = m.G1
	if SF == 0 {
		goto sa
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	SP = m.G1
	if SP == 1 {
		e = lG
		f = hn
		g = ho
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = i3
		s = 89
		goto a
	}
	d2 = A0
	goto iY
r2:
	Sh = m.G2
	Si = m.G2
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)))
	*(*int32)(unsafe.Add(a, uint32(Sh))) = Sj - 20
	Sk = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(Sk)))
	Sl = *(*int32)(unsafe.Add(a, uint32(hp)))
	Sm = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	Sn = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	So = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	Sp = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	q4 = Sl
	q5 = Sm
	lH = Sn
	AU = Sp
	AV = So
	goto r3
sb:
	SG = m.G2
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	*(*int32)(unsafe.Add(a, uint32(SH))) = 0
	SI = m.G2
	SJ = m.G2
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	*(*int32)(unsafe.Add(a, uint32(SI))) = SK + 4
	SL = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(SL)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = q4
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = q5
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = lH
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = q8
	*(*int32)(unsafe.Add(a, uint32(hq)+16)) = q7
	SM = m.G2
	SN = m.G2
	SO = *(*int32)(unsafe.Add(a, uint32(SN)))
	*(*int32)(unsafe.Add(a, uint32(SM))) = SO + 20
	A0 = 0
	goto aD
r4:
	Sr = m.G2
	Ss = m.G2
	St = *(*int32)(unsafe.Add(a, uint32(Ss)))
	*(*int32)(unsafe.Add(a, uint32(Sr))) = St - 4
	Su = m.G2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)))
	AW = Sw
	goto r5
r6:
	Sy = m.G0
	q6 = Sy - 16
	m.G0 = q6
	AX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(q6)+12)) = AX
	Sz = *(*int32)(unsafe.Add(a, uint32(AX+28)))
	SA = *(*int32)(unsafe.Add(a, uint32(Sz+12)))
	SB = *(*int32)(unsafe.Add(a, uint32(SA+328)))
	q7 = SB
	q8 = q6
	goto r7
r8:
	m.StepsLeft = b - 1
	SD = Fn4467(m, q7, q4, q5, lH)
	a = m.M
	b = m.StepsLeft
	SE = m.G1
	if SE == 1 {
		goto sb
	}
	AZ = SD
	goto r9
sa:
	m.G0 = q8 + 16
	A0 = AZ
	goto aD
iZ:
	A1 = d2 + 20
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+16)))
	if SR&1 == 0 {
		goto sc
	}
	q9 = A1
sd:
	if am == 0 {
		d3 = am
		goto q
	}
	if am&3 != 0 {
		d3 = am
		goto q
	}
	ST = *(*int32)(unsafe.Add(a, uint32(am)))
	if ST&31 != 15 {
		d3 = am
		goto q
	}
	SU = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if SU != 3 {
		d3 = am
		goto q
	}
	SV = *(*int32)(unsafe.Add(a, uint32(am+12)))
	d3 = SV
q:
	*(*int32)(unsafe.Add(a, uint32(q9)+8)) = d3
	lI = lG&-142 | 1
	lJ = base.B2i32(d3 == 0)
	hr = d3
	d4 = q9
	goto i0
sc:
	SS = *(*int32)(unsafe.Add(a, uint32(A1)))
	q9 = SS
	goto sd
i1:
	if lJ != 0 {
		rc = lJ
		goto Z
	}
	ra = hr & 3
	if ra != 0 {
		rc = ra
		goto Z
	}
	rb = ra
	goto i2
i3:
	m.StepsLeft = b - 1
	Fn4460(m, d2, hr)
	a = m.M
	b = m.StepsLeft
	SY = m.G1
	if SY == 1 {
		e = lI
		f = d2
		g = rb
		h = hr
		i = d4
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = i3
		s = 90
		goto a
	}
	goto i4
i5:
	*(*int64)(unsafe.Add(a, uint32(d4)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(d4)+12)) = i3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d4))) = lI
	dm = d2
	dn = c
	goto b
i6:
	if bN == 0 {
		goto aE
	}
	if bN&3 != 0 {
		goto aE
	}
	hs = bN + 4
r:
	lK = *(*int32)(unsafe.Add(a, uint32(hs)))
	if lK == 0 {
		goto se
	}
	S1 = int32(*(*uint16)(unsafe.Add(a, uint32(lK))))
	if S1&8220 != 0 {
		goto sf
	}
	A4 = lK
sg:
	A5 = A4
sh:
	A6 = 0
	A7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	lL = A7
	ht = base.B2i32(A7&128 == A6)
	lM = A6
	fg = A5
	goto i7
aE:
	switch bN {
	case 0:
		hs = 18723716
		goto r
	default:
	case 2:
		goto si
	case 6:
		goto sj
	}
	if bN&1 != 0 {
		goto sk
	}
	A2 = 18725212
sl:
	hs = A2
	goto r
sj:
	hs = 18723712
	goto r
si:
	hs = 18723708
	goto r
sk:
	A2 = 18723644
	goto sl
se:
	A5 = 0
	goto sh
sf:
	A3 = lK
sm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = *(*int32)(unsafe.Add(a, uint32(A3+20)))
	S2 = int32(*(*uint16)(unsafe.Add(a, uint32(rd))))
	if S2&8220 != 0 {
		A3 = rd
		goto sm
	}
	A4 = rd
	goto sg
i8:
	A8 = S3
	goto i9
ja:
	m.StepsLeft = b - 1
	Fn365(m, aH)
	a = m.M
	b = m.StepsLeft
	S5 = m.G1
	if S5 == 1 {
		e = lL
		f = b4
		g = ht
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = lM
		o = fg
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = c1
		s = 91
		goto a
	}
	goto jb
jc:
	A9 = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	lN = *(*int32)(unsafe.Add(a, uint32(aH)))
	Ba = base.B2i32(lN&128 == 0)
	if lN&128 == 0 {
		lO = lN
		lP = Ba
		hu = A9
		goto aa
	}
	re = lN
	rf = Ba
	rg = A9
	goto jd
je:
	m.StepsLeft = b - 1
	Fn365(m, aH)
	a = m.M
	b = m.StepsLeft
	S8 = m.G1
	if S8 == 1 {
		e = re
		f = b4
		g = rf
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = rg
		o = fg
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = c1
		s = 92
		goto a
	}
	goto jf
jg:
	Ta = *(*int32)(unsafe.Add(a, uint32(aH)))
	Bb = Ta
	goto jh
ji:
	EG = *(*float32)(unsafe.Add(a, uint32(aH)+12))
	lQ = lO&-16 | 3
	m9 = base.F64_promote_f32(EG)
	ty = EG
	goto jj
jk:
	fh = 0
	m.StepsLeft = b - 1
	Td = Fn368(m, fg, b5, at, ak, b4, hu, m9, fh, fh, fh, fh, fh, fh, lQ)
	a = m.M
	b = m.StepsLeft
	Te = m.G1
	if Te == 1 {
		e = lQ
		f = b4
		g = lP
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = hu
		o = fg
		p = ck
		q = aF
		r = aG
		t = m9
		u = E
		v = F
		w = G
		x = H
		y = ty
		s = 93
		goto a
	}
	rh = Td
	goto jl
jm:
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	Bd = base.B2i32(Bc&128 == 0)
	if Bc&128 == 0 {
		W = hv
		bb = hw
		fi = Bd
		T = 1
		A = d7
		dj = hx
		fj = hy
		fk = hz
		cP = hA
		cl = hB
		cm = hC
		cQ = hD
		ct = iN
		cu = iO
		bY = iP
		ae = iQ
		af = iR
		Z = i4
		goto e
	}
	Th = *(*int32)(unsafe.Add(a, uint32(d7)+32))
	Be = Bd
	Bf = Th
	goto jn
jo:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	Bg = cR & 128
	if dj == 0 {
		goto sn
	}
	Bm = 0
	if Bg == Bm {
		hG = cR
		fl = Bm
		hH = cl
		hI = cm
		goto aF
	}
	if cR&2 != 0 {
		goto so
	}
	Bn = cR | 2
	*(*int32)(unsafe.Add(a, uint32(A))) = Bn
	rl = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bo = 63
	Tm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hF = rl&Bo - Tm + int32(uint32(rl)>>12)&31*3600 + int32(uint32(rl)>>6)&Bo*60
	Bp = 86400
	Bq = hF + Bp
	if 86399 < uint32(hF) {
		goto sp
	}
	rm = hF
sq:
	if hF < 0 {
		goto sr
	}
	rn = rm
ss:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = rn
	hG = Bn
	fl = rn
	hH = rm
	hI = Bq
aF:
	hJ = dj + fl
	if hJ < 0 {
		goto st
	}
	if uint32(hJ) < 86400 {
		fm = hJ
		d8 = hG
		fn = fl
		fo = hH
		fp = hI
		et = bY
		goto i
	}
	fm = hJ - 86400
	d8 = hG
	fn = fl
	fo = hH
	fp = hI
	et = base.F64_add(bY, float64(1))
i:
	hK = base.F64_ne(et, float64(0))
	an = fm
	fq = d8
	aA = d8 & 128
	hL = fn
	fr = fo
	hM = fp
	ar = et
	goto jp
sn:
	Bh = 0
	if Bg == Bh {
		fm = Bh
		d8 = cR
		fn = cP
		fo = cl
		fp = cm
		et = bY
		goto i
	}
	if cR&2 != 0 {
		goto su
	}
	Bi = cR | 2
	*(*int32)(unsafe.Add(a, uint32(A))) = Bi
	ri = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bj = 63
	Tk = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hE = ri&Bj - Tk + int32(uint32(ri)>>12)&31*3600 + int32(uint32(ri)>>6)&Bj*60
	Bk = 86400
	Bl = hE + Bk
	if 86399 < uint32(hE) {
		goto sv
	}
	rj = hE
sw:
	if hE < 0 {
		goto sx
	}
	rk = rj
sy:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = rk
	fm = rk
	d8 = Bi
	fn = cP
	fo = rj
	fp = Bl
	et = bY
	goto i
su:
	Tj = *(*int32)(unsafe.Add(a, uint32(A)+24))
	fm = Tj
	d8 = cR
	fn = cP
	fo = cl
	fp = cm
	et = bY
	goto i
sv:
	rj = hE - Bk
	goto sw
sx:
	rk = Bl
	goto sy
so:
	Tl = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hG = cR
	fl = Tl
	hH = cl
	hI = cm
	goto aF
sp:
	rm = hF - Bp
	goto sq
sr:
	rn = Bq
	goto ss
st:
	fm = hJ + 86400
	d8 = hG
	fn = fl
	fo = hH
	fp = hI
	et = base.F64_add(bY, float64(-1))
	goto i
jq:
	Br = Tn
	goto jr
js:
	To = m.G1
	if To == 0 {
		goto sz
	}
	rp = hK
	lT = fq
	bO = hL
	d9 = hM
	fs = cQ
sA:
	Tq = m.G1
	if base.B2i32(Tq == 0)|base.B2i32(d == 94) != 0 {
		goto sB
	}
	iS = ct
sC:
	Ts = m.G1
	if Ts == 0 {
		goto sD
	}
	ru = rp
	rv = lT
	rw = bO
	rx = d9
	ry = fs
	tm = iS
sE:
	TC = m.G1
	if base.B2i32(TC == 0)|base.B2i32(d == 95) != 0 {
		goto sF
	}
sG:
	rz = ru
	lU = rv
	lV = rw
	lW = fr
	lX = rx
	lY = ry
	na = tm
aG:
	TE = m.G1
	if TE == 0 {
		goto sH
	}
	rA = rz
	hN = lU
	lZ = lV
	hO = lW
	l2 = lX
	l3 = lY
	iT = na
	goto jt
sz:
	if aA != 0 {
		ru = hK
		rv = fq
		rw = hL
		rx = hM
		ry = cQ
		tm = ct
		goto sE
	}
	Bs = fq & 1
	if Bs != 0 {
		rz = Bs
		lU = fq
		lV = hL
		lW = fr
		lX = hM
		lY = cQ
		na = ct
		goto aG
	}
	ro = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bt = int32(uint32(ro) >> 17)
	Tp = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rp = Bt
	lT = ro
	bO = int32(uint32(ro)>>22) & 15
	d9 = Bt & 31
	fs = Tp
	goto sA
sB:
	m.StepsLeft = b - 1
	ZX = Fn360(m, A)
	a = m.M
	b = m.StepsLeft
	Tr = m.G1
	if Tr == 1 {
		e = W
		f = bb
		g = rp
		h = T
		i = A
		j = c
		k = an
		l = lT
		n = aA
		o = bO
		p = fr
		q = d9
		r = fs
		t = ct
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 94
		goto a
	}
	iS = ZX
	goto sC
sD:
	rq = c + 700
	Bu = c + 696
	Tt = base.B2i32(bO < 3)
	cn = fs - Tt
	if base.F64_eq(iS, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto sI
	}
	if bO < 3 {
		goto sJ
	}
	rs = bO
sK:
	Tx = base.I32_div_s(rs*979-2919, int32(32))
	BA = cn * 1461
	BB = 2
	if cn < 0 {
		goto sL
	}
	BC = int32(uint32(BA) >> (uint(BB) % 32))
sM:
	if cn < 0 {
		goto sN
	}
	Tz = base.I32_div_u_s(cn, int32(100))
	rt = Tz
sO:
	BE = d9 + Tx + BC - rt + rt>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(BE), iS) != 0 {
		goto sP
	}
	BH = BE
	BI = 1
sQ:
	*(*int32)(unsafe.Add(a, uint32(Bu))) = BI
	*(*int32)(unsafe.Add(a, uint32(rq))) = BH
sR:
	TA = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = TA
	TB = *(*int32)(unsafe.Add(a, uint32(A)))
	BJ = TB | 1
	*(*int32)(unsafe.Add(a, uint32(A))) = BJ
	rz = BJ
	lU = lT
	lV = bO
	lW = rq
	lX = d9
	lY = fs
	na = iS
	goto aG
sI:
	if bO < 3 {
		goto sS
	}
	Bv = bO
sT:
	Tu = base.I32_div_s(Bv*979-2919, int32(32))
	Bw = cn * 1461
	Bx = 2
	if cn < 0 {
		goto sU
	}
	By = int32(uint32(Bw) >> (uint(Bx) % 32))
sV:
	if cn < 0 {
		goto sW
	}
	Tw = base.I32_div_u_s(cn, int32(100))
	rr = Tw
sX:
	*(*int32)(unsafe.Add(a, uint32(rq))) = d9 + Tu + By - rr + rr>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(Bu))) = 1
	goto sR
sS:
	Bv = bO + 12
	goto sT
sU:
	By = Bw >> (uint(Bx) % 32)
	goto sV
sW:
	Bz = -1
	Tv = base.I32_div_u_s(cn^Bz, int32(100))
	rr = Tv ^ Bz
	goto sX
sJ:
	rs = bO + 12
	goto sK
sL:
	BC = BA >> (uint(BB) % 32)
	goto sM
sN:
	BD = -1
	Ty = base.I32_div_u_s(cn^BD, int32(100))
	rt = Ty ^ BD
	goto sO
sP:
	BF = 0
	if bO < 3 {
		goto sY
	}
	BG = BF
sZ:
	BH = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fs+BG+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(rs+1), float64(30.6001)))), base.F64_convert_i32_s(d9)), float64(-1524)))
	BI = BF
	goto sQ
sY:
	BG = -1
	goto sZ
sF:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	TD = m.G1
	if TD == 1 {
		e = W
		f = bb
		g = ru
		h = T
		i = A
		j = c
		k = an
		l = rv
		n = aA
		o = rw
		p = fr
		q = rx
		r = ry
		t = tm
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 95
		goto a
	}
	goto sG
sH:
	BK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aB = bb
	rN = BK
	rO = lU
	b6 = lV
	eb = lW
	bc = lX
	bd = lY
	aY = na
	aZ = base.F64_convert_i32_s(BK)
	goto ac
ju:
	if aA != 0 {
		rH = rA
		rI = hN
		rJ = lZ
		rK = l2
		rL = l3
		tn = iT
		goto jz
	}
	BL = hN & 1
	if BL != 0 {
		rM = BL
		fu = hN
		fv = lZ
		fw = hO
		fx = l2
		fy = l3
		to = iT
		goto ab
	}
	rB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	BM = int32(uint32(rB) >> 17)
	TG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rC = BM
	l4 = rB
	bP = int32(uint32(rB)>>22) & 15
	ea = BM & 31
	ft = TG
	goto jv
jw:
	m.StepsLeft = b - 1
	ZY = Fn360(m, A)
	a = m.M
	b = m.StepsLeft
	TI = m.G1
	if TI == 1 {
		e = W
		f = bb
		g = rC
		h = T
		i = A
		j = c
		k = an
		l = l4
		n = aA
		o = bP
		p = hO
		q = ea
		r = ft
		t = iT
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 96
		goto a
	}
	iU = ZY
	goto jx
jy:
	rD = c + 700
	BN = c + 696
	TK = base.B2i32(bP < 3)
	co = ft - TK
	if base.F64_eq(iU, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto s0
	}
	if bP < 3 {
		goto s1
	}
	rF = bP
s2:
	TO = base.I32_div_s(rF*979-2919, int32(32))
	BT = co * 1461
	BU = 2
	if co < 0 {
		goto s3
	}
	BV = int32(uint32(BT) >> (uint(BU) % 32))
s4:
	if co < 0 {
		goto s5
	}
	TQ = base.I32_div_u_s(co, int32(100))
	rG = TQ
s6:
	BX = ea + TO + BV - rG + rG>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(BX), iU) != 0 {
		goto s7
	}
	B0 = BX
	B1 = 1
s8:
	*(*int32)(unsafe.Add(a, uint32(BN))) = B1
	*(*int32)(unsafe.Add(a, uint32(rD))) = B0
s9:
	TR = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = TR
	TS = *(*int32)(unsafe.Add(a, uint32(A)))
	B2 = TS | 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B2
	rM = B2
	fu = l4
	fv = bP
	fw = rD
	fx = ea
	fy = ft
	to = iU
	goto ab
s0:
	if bP < 3 {
		goto ta
	}
	BO = bP
tb:
	TL = base.I32_div_s(BO*979-2919, int32(32))
	BP = co * 1461
	BQ = 2
	if co < 0 {
		goto tc
	}
	BR = int32(uint32(BP) >> (uint(BQ) % 32))
td:
	if co < 0 {
		goto te
	}
	TN = base.I32_div_u_s(co, int32(100))
	rE = TN
tf:
	*(*int32)(unsafe.Add(a, uint32(rD))) = ea + TL + BR - rE + rE>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(BN))) = 1
	goto s9
ta:
	BO = bP + 12
	goto tb
tc:
	BR = BP >> (uint(BQ) % 32)
	goto td
te:
	BS = -1
	TM = base.I32_div_u_s(co^BS, int32(100))
	rE = TM ^ BS
	goto tf
s1:
	rF = bP + 12
	goto s2
s3:
	BV = BT >> (uint(BU) % 32)
	goto s4
s5:
	BW = -1
	TP = base.I32_div_u_s(co^BW, int32(100))
	rG = TP ^ BW
	goto s6
s7:
	BY = 0
	if bP < 3 {
		goto tg
	}
	BZ = BY
th:
	B0 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(ft+BZ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(rF+1), float64(30.6001)))), base.F64_convert_i32_s(ea)), float64(-1524)))
	B1 = BY
	goto s8
tg:
	BZ = -1
	goto th
jA:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	TU = m.G1
	if TU == 1 {
		e = W
		f = bb
		g = rH
		h = T
		i = A
		j = c
		k = an
		l = rI
		n = aA
		o = rJ
		p = hO
		q = rK
		r = rL
		t = tn
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 97
		goto a
	}
	goto jB
jC:
	TW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Ez = base.F64_convert_i32_s(TW)
	EA = base.F64_add(ar, Ez)
	l5 = base.B2i32(base.F64_lt(EA, float64(0)) == 0)
	iV = Ez
	nb = EA
	goto jD
jE:
	if l5 != 0 {
		hP = bb
		B5 = l5
		fP = nb
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 3
	l6 = c + 560
	tp = base.F64_add(nb, float64(2.13447717e+08))
	goto jF
jG:
	B3 = 1
	m.StepsLeft = b - 1
	TZ = Fn8618(m, bb, 45, B3, l6)
	a = m.M
	b = m.StepsLeft
	T0 = m.G1
	if T0 == B3 {
		e = W
		f = bb
		g = l6
		h = T
		i = A
		j = c
		k = an
		l = fu
		n = aA
		o = fv
		p = fw
		q = fx
		r = fy
		t = iV
		u = tp
		v = ar
		w = ae
		x = af
		y = Z
		s = 98
		goto a
	}
	B4 = TZ
	goto jH
jJ:
	T2 = base.B2i32(base.F64_ge(fP, float64(2.13447717e+08)) == 0)
	if base.F64_ge(fP, float64(2.13447717e+08)) == 0 {
		aB = hP
		rN = T2
		rO = fu
		b6 = fv
		eb = fw
		bc = fx
		bd = fy
		aY = iV
		aZ = fP
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 3
	l7 = c + 544
	tq = base.F64_add(fP, float64(-2.13447717e+08))
	goto jK
jL:
	B6 = 1
	m.StepsLeft = b - 1
	T4 = Fn8618(m, hP, 43, B6, l7)
	a = m.M
	b = m.StepsLeft
	T5 = m.G1
	if T5 == B6 {
		e = W
		f = hP
		g = l7
		h = T
		i = A
		j = c
		k = an
		l = fu
		n = aA
		o = fv
		p = fw
		q = fx
		r = fy
		t = iV
		u = tq
		v = ar
		w = ae
		x = af
		y = Z
		s = 99
		goto a
	}
	B7 = T4
	goto jM
jN:
	rP = rN
	goto jO
jP:
	if rP != 0 {
		goto aH
	}
	if aB&3 != 0 {
		goto aH
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	ec = T8 & 31
ti:
	rR = ec - 10
	switch rR {
	case 0:
		ma = rR
		hR = ec
		ed = eb
		goto G
	default:
		Cb = ec
	case 5:
		goto tj
	case 11:
		Ce = rR
		rS = ec
		rT = eb
		goto jU
	}
tk:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 1
	T9 = *(*int32)(unsafe.Add(a, _consts[25]))
	l8 = c + 528
	hQ = Cb
	fz = T9
	goto jQ
tj:
	B9 = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	Ca = base.B2i32(B9 == 1)
	if B9 == 1 {
		mg = aB
		hU = Ca
		hV = ec
		hW = eb
		goto H
	}
	ma = Ca
	hR = ec
	ed = eb
	goto G
aH:
	rQ = base.I32_rotl(aB, int32(31))
	if int32(1)<<(uint(rQ)%32)&43 != 0 {
		goto tl
	}
	B8 = 0
tm:
	if B8 != 0 {
		Cb = rQ
		goto tk
	}
	ec = aB&1 | 20
	goto ti
tl:
	B8 = base.B2i32(uint32(rQ) <= 5)
	goto tm
jR:
	Cc = 1
	m.StepsLeft = b - 1
	Ub = Fn8618(m, aB, fz, Cc, l8)
	a = m.M
	b = m.StepsLeft
	Uc = m.G1
	if Uc == Cc {
		e = W
		f = aB
		g = l8
		h = T
		i = A
		j = c
		k = an
		l = hQ
		n = aA
		o = b6
		p = fz
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 100
		goto a
	}
	l9 = Ub
	goto jS
jT:
	Cd = base.B2i32(l9 == 0)
	if l9 == 0 {
		ma = Cd
		hR = hQ
		ed = fz
		goto G
	}
	mg = aB
	hU = Cd
	hV = hQ
	hW = fz
	goto H
jV:
	Cf = base.B2i32(uint32(aB) < 2)
	if uint32(aB) < 2 {
		mg = aB
		hU = Cf
		hV = rS
		hW = rT
		goto H
	}
	Cg = Cf
	goto jW
jX:
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	fA = base.B2i32(Ug&128 == 0)
	goto jY
jZ:
	Ch = Uh
	goto j0
j1:
	Ui = m.G1
	if base.B2i32(Ui == 0)|base.B2i32(d == 101) != 0 {
		goto tn
	}
to:
	goto j2
tn:
	mb = 0
	Uj = m.G1
	if Uj == 2 {
		goto tp
	}
	aT = A
	Ci = mb
	Cj = mb
	tr = float64(0)
tq:
	Ur = m.G1
	if Ur == 2 {
		goto tr
	}
	Ck = mb
ts:
	Uy = m.G1
	if Uy == 0 {
		goto tt
	}
	md = Ci
	Cn = mb
	cS = Cj
tu:
	UA = m.G1
	if UA == 0 {
		goto tv
	}
	rW = md
tw:
	UE = m.G1
	Cw = 0
	if base.B2i32(UE == Cw)|base.B2i32(Ck == Cw) != 0 {
		goto tx
	}
	EB = tr
ty:
	UG = m.G1
	if UG == 0 {
		goto tz
	}
aI:
	UM = m.G1
	if UM == 0 {
		goto tA
	}
aJ:
	UW = m.G1
	if UW == 1 {
		e = W
		f = aB
		g = fA
		h = T
		i = A
		j = c
		k = an
		l = hR
		n = aA
		o = b6
		p = ed
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 101
		goto a
	}
	goto to
tp:
	Uk = m.G2
	Ul = m.G2
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)))
	*(*int32)(unsafe.Add(a, uint32(Uk))) = Um - 20
	Un = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(Un)))
	Uo = *(*int32)(unsafe.Add(a, uint32(mc)))
	Up = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	Uq = *(*int32)(unsafe.Add(a, uint32(mc)+8))
	ZZ = *(*float64)(unsafe.Add(a, uint32(mc)+12))
	aT = Uo
	Ci = Up
	Cj = Uq
	tr = ZZ
	goto tq
tB:
	UN = m.G2
	UO = *(*int32)(unsafe.Add(a, uint32(UN)))
	*(*int32)(unsafe.Add(a, uint32(UO))) = 0
	UP = m.G2
	UQ = m.G2
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)))
	*(*int32)(unsafe.Add(a, uint32(UP))) = UR + 4
	US = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(US)))
	*(*int32)(unsafe.Add(a, uint32(me))) = aT
	*(*int32)(unsafe.Add(a, uint32(me)+4)) = rW
	*(*int32)(unsafe.Add(a, uint32(me)+8)) = cS
	*(*float64)(unsafe.Add(a, uint32(me)+12)) = tr
	UT = m.G2
	UU = m.G2
	UV = *(*int32)(unsafe.Add(a, uint32(UU)))
	*(*int32)(unsafe.Add(a, uint32(UT))) = UV + 20
	goto aJ
tr:
	Us = m.G2
	Ut = m.G2
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Us))) = Uu - 4
	Uv = m.G2
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)))
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	Ck = Ux
	goto ts
tt:
	Uz = m.G0
	Cl = Uz - 16
	m.G0 = Cl
	Cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	md = Cm
	Cn = Cm & 4
	cS = Cl
	goto tu
tv:
	if Cn != 0 {
		goto aI
	}
	if md&2 != 0 {
		goto tC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = md | 2
	rU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Co = 63
	Cp = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	hS = rU&Co - Cp + int32(uint32(rU)>>12)&31*3600 + int32(uint32(rU)>>6)&Co*60
	Cq = 86400
	if 86399 < uint32(hS) {
		goto tD
	}
	Cr = hS
tE:
	if hS < 0 {
		goto tF
	}
	rV = Cr
tG:
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = rV
	Cs = rV
	Ct = Cp
tH:
	UD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Cu = Cs + Ct
	if Cu < 0 {
		goto tI
	}
	Cv = base.B2i32(86399 < uint32(Cu))
tJ:
	rW = UD + Cv
	goto tw
tC:
	UB = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	UC = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	Cs = UC
	Ct = UB
	goto tH
tD:
	Cr = hS - Cq
	goto tE
tF:
	rV = hS + Cq
	goto tG
tI:
	Cv = -1
	goto tJ
tx:
	m.StepsLeft = b - 1
	Z0 = Fn360(m, aT)
	a = m.M
	b = m.StepsLeft
	UF = m.G1
	if UF == 1 {
		goto tB
	}
	EB = Z0
	goto ty
tz:
	Cx = 4
	m.StepsLeft = b - 1
	Fn361(m, rW, EB, cS+12, cS+8, cS+Cx)
	a = m.M
	b = m.StepsLeft
	UH = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = UH
	UI = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = UI | Cx
	UJ = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	UK = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	UL = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = UJ&131071 | UK<<22 | UL<<17
	goto aI
tA:
	m.G0 = cS + 16
	goto aJ
j3:
	UY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aB
	hT = c + 512
	mf = UY
	goto j4
j5:
	Cy = 1
	m.StepsLeft = b - 1
	U0 = Fn8618(m, mf, 43, Cy, hT)
	a = m.M
	b = m.StepsLeft
	U1 = m.G1
	if U1 == Cy {
		e = W
		f = hT
		g = fA
		h = T
		i = A
		j = c
		k = an
		l = mf
		n = aA
		o = b6
		p = ed
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 102
		goto a
	}
	rX = U0
	goto j6
j8:
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	mh = base.B2i32(U4&128 == 0)
	goto j9
ka:
	Cz = U5
	goto kb
kc:
	U6 = m.G1
	if base.B2i32(U6 == 0)|base.B2i32(d == 103) != 0 {
		goto tK
	}
tL:
	goto kd
tK:
	mi = 0
	U7 = m.G1
	if U7 == 2 {
		goto tM
	}
	aU = A
	CA = mi
	CB = mi
	ts = float64(0)
tN:
	Vf = m.G1
	if Vf == 2 {
		goto tO
	}
	CC = mi
tP:
	Vm = m.G1
	if Vm == 0 {
		goto tQ
	}
	mk = CA
	CF = mi
	cT = CB
tR:
	Vo = m.G1
	if Vo == 0 {
		goto tS
	}
	r0 = mk
tT:
	Vs = m.G1
	CO = 0
	if base.B2i32(Vs == CO)|base.B2i32(CC == CO) != 0 {
		goto tU
	}
	EC = ts
tV:
	Vu = m.G1
	if Vu == 0 {
		goto tW
	}
aK:
	VA = m.G1
	if VA == 0 {
		goto tX
	}
aL:
	VK = m.G1
	if VK == 1 {
		e = W
		f = mh
		g = hU
		h = T
		i = A
		j = c
		k = an
		l = hV
		n = aA
		o = b6
		p = hW
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 103
		goto a
	}
	goto tL
tM:
	U8 = m.G2
	U9 = m.G2
	Va = *(*int32)(unsafe.Add(a, uint32(U9)))
	*(*int32)(unsafe.Add(a, uint32(U8))) = Va - 20
	Vb = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(Vb)))
	Vc = *(*int32)(unsafe.Add(a, uint32(mj)))
	Vd = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	Ve = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	Z1 = *(*float64)(unsafe.Add(a, uint32(mj)+12))
	aU = Vc
	CA = Vd
	CB = Ve
	ts = Z1
	goto tN
tY:
	VB = m.G2
	VC = *(*int32)(unsafe.Add(a, uint32(VB)))
	*(*int32)(unsafe.Add(a, uint32(VC))) = 0
	VD = m.G2
	VE = m.G2
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	*(*int32)(unsafe.Add(a, uint32(VD))) = VF + 4
	VG = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(VG)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = aU
	*(*int32)(unsafe.Add(a, uint32(ml)+4)) = r0
	*(*int32)(unsafe.Add(a, uint32(ml)+8)) = cT
	*(*float64)(unsafe.Add(a, uint32(ml)+12)) = ts
	VH = m.G2
	VI = m.G2
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	*(*int32)(unsafe.Add(a, uint32(VH))) = VJ + 20
	goto aL
tO:
	Vg = m.G2
	Vh = m.G2
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
	*(*int32)(unsafe.Add(a, uint32(Vg))) = Vi - 4
	Vj = m.G2
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)))
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)))
	CC = Vl
	goto tP
tQ:
	Vn = m.G0
	CD = Vn - 16
	m.G0 = CD
	CE = *(*int32)(unsafe.Add(a, uint32(aU)))
	mk = CE
	CF = CE & 4
	cT = CD
	goto tR
tS:
	if CF != 0 {
		goto aK
	}
	if mk&2 != 0 {
		goto tZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = mk | 2
	rY = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	CG = 63
	CH = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	hX = rY&CG - CH + int32(uint32(rY)>>12)&31*3600 + int32(uint32(rY)>>6)&CG*60
	CI = 86400
	if 86399 < uint32(hX) {
		goto t0
	}
	CJ = hX
t1:
	if hX < 0 {
		goto t2
	}
	rZ = CJ
t3:
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = rZ
	CK = rZ
	CL = CH
t4:
	Vr = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	CM = CK + CL
	if CM < 0 {
		goto t5
	}
	CN = base.B2i32(86399 < uint32(CM))
t6:
	r0 = Vr + CN
	goto tT
tZ:
	Vp = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	Vq = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	CK = Vq
	CL = Vp
	goto t4
t0:
	CJ = hX - CI
	goto t1
t2:
	rZ = hX + CI
	goto t3
t5:
	CN = -1
	goto t6
tU:
	m.StepsLeft = b - 1
	Z2 = Fn360(m, aU)
	a = m.M
	b = m.StepsLeft
	Vt = m.G1
	if Vt == 1 {
		goto tY
	}
	EC = Z2
	goto tV
tW:
	CP = 4
	m.StepsLeft = b - 1
	Fn361(m, r0, EC, cT+12, cT+8, cT+CP)
	a = m.M
	b = m.StepsLeft
	Vv = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Vv
	Vw = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Vw | CP
	Vx = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	Vy = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	Vz = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = Vx&131071 | Vy<<22 | Vz<<17
	goto aK
tX:
	m.G0 = cT + 16
	goto aL
ke:
	VM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	CQ = VM
	goto kf
kg:
	if an != 0 {
		bR = W
		eg = r1
		eh = mm
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	r2 = base.B2i32(T == 0)
	goto kh
ki:
	if r2 != 0 {
		goto aM
	}
	if T&3 != 0 {
		goto aM
	}
	VP = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = mm
	CV = VP & 31
t7:
	r3 = CV - 10
	switch r3 {
	case 0:
		bR = W
		eg = r3
		eh = hY
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	default:
	case 5:
		goto t8
	case 11:
		C0 = r3
		r4 = hY
		goto kn
	}
t9:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 1
	VQ = *(*int32)(unsafe.Add(a, _consts[25]))
	mn = c + 496
	fB = VQ
	goto kj
t8:
	CW = *(*int32)(unsafe.Add(a, uint32(T+12)))
	CX = base.B2i32(CW == 1)
	if CW == 1 {
		r5 = CX
		hZ = hY
		goto ad
	}
	bR = W
	eg = CX
	eh = hY
	b8 = T
	cZ = aY
	c2 = Z
	goto d
aM:
	CR = base.I32_rotl(T, int32(31))
	CS = base.B2i32(5 < uint32(CR))
	CT = 1
	if CT<<(uint(CR)%32)&43 != 0 {
		goto ua
	}
	CU = CT
ub:
	if CU == 0 {
		goto t9
	}
	hY = CS
	CV = T&1 | 20
	goto t7
ua:
	CU = CS
	goto ub
kk:
	CY = 1
	m.StepsLeft = b - 1
	VS = Fn8618(m, T, fB, CY, mn)
	a = m.M
	b = m.StepsLeft
	VT = m.G1
	if VT == CY {
		e = W
		f = mn
		g = fB
		h = T
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 104
		goto a
	}
	mo = VS
	goto kl
km:
	CZ = base.B2i32(mo == 0)
	if mo == 0 {
		bR = W
		eg = CZ
		eh = fB
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	r5 = CZ
	hZ = fB
	goto ad
ko:
	C1 = base.B2i32(2 <= uint32(T))
	if 2 <= uint32(T) {
		bR = W
		eg = C1
		eh = r4
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	C2 = C1
	goto kp
kq:
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	h0 = base.B2i32(VX&128 == 0)
	goto kr
ks:
	C3 = VY
	goto kt
ku:
	VZ = m.G1
	if base.B2i32(VZ == 0)|base.B2i32(d == 105) != 0 {
		goto uc
	}
ud:
	V1 = m.G1
	if V1 == 0 {
		goto ue
	}
	C4 = h0
uf:
	C5 = C4
	goto kv
uc:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	V0 = m.G1
	if V0 == 1 {
		e = W
		f = h0
		g = hZ
		h = T
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 105
		goto a
	}
	goto ud
ue:
	r6 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if r6 != 0 {
		bR = W
		eg = r6
		eh = hZ
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	C4 = r6
	goto uf
kw:
	if W == 0 {
		goto aN
	}
	if W&3 != 0 {
		goto aN
	}
	h1 = W + 4
s:
	mp = *(*int32)(unsafe.Add(a, uint32(h1)))
	if mp == 0 {
		goto ug
	}
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(mp))))
	if V3&8220 != 0 {
		goto uh
	}
	C8 = mp
ui:
	C9 = C8
uj:
	Da = *(*int32)(unsafe.Add(a, uint32(A)))
	h2 = base.I32_trunc_sat_f64_s(aZ)
	mq = Da
	h3 = base.B2i32(Da&128 == 0)
	h4 = C9
	goto kx
aN:
	switch W {
	case 0:
		h1 = 18723716
		goto s
	default:
	case 2:
		goto uk
	case 6:
		goto ul
	}
	if W&1 != 0 {
		goto um
	}
	C6 = 18725212
un:
	h1 = C6
	goto s
ul:
	h1 = 18723712
	goto s
uk:
	h1 = 18723708
	goto s
um:
	C6 = 18723644
	goto un
ug:
	C9 = 0
	goto uj
uh:
	C7 = mp
uo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(C7+20)))
	V4 = int32(*(*uint16)(unsafe.Add(a, uint32(r7))))
	if V4&8220 != 0 {
		C7 = r7
		goto uo
	}
	C8 = r7
	goto ui
ky:
	Db = V5
	goto kz
kA:
	V6 = m.G1
	if base.B2i32(V6 == 0)|base.B2i32(d == 106) != 0 {
		goto up
	}
uq:
	V8 = m.G1
	if V8 != 0 {
		goto ur
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(A)))
	Dc = V9
us:
	r8 = Dc
	goto kB
up:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	V7 = m.G1
	if V7 == 1 {
		e = h2
		f = mq
		g = h3
		h = h4
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 106
		goto a
	}
	goto uq
ur:
	Dc = mq
	goto us
kC:
	EH = *(*float32)(unsafe.Add(a, uint32(A)+12))
	mr = r8&-142 | 1
	nc = base.F64_promote_f32(EH)
	tz = EH
	goto kD
kE:
	Wc = m.G1
	if Wc == 2 {
		goto ut
	}
	r9 = mr
	ms = h4
	bQ = b7
	sa = aw
	sb = aw
	sc = h2
	sd = aw
	se = aw
	sf = aw
	tt = nc
uu:
	Wq = m.G1
	if Wq == 2 {
		goto uv
	}
	sg = aw
uw:
	Wx = m.G1
	Dd = 0
	if base.B2i32(Wx == Dd)|base.B2i32(sg == Dd) != 0 {
		goto ux
	}
	fC = sa
uy:
	W8 = m.G1
	if W8 == 0 {
		goto uz
	}
	ef = ms
	mu = bQ
	so = sb
uA:
	Xe = m.G1
	if Xe == 0 {
		goto uB
	}
uC:
	Xf = m.G1
	if base.B2i32(Xf == 0)|base.B2i32(sg == 1) != 0 {
		goto uD
	}
O:
	Xh = m.G1
	if Xh == 0 {
		goto uE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Xr = m.G1
	if Xr == 1 {
		e = h2
		f = mr
		g = h3
		h = h4
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = nc
		u = aZ
		v = ar
		w = ae
		x = af
		y = tz
		s = 107
		goto a
	}
	sp = Ds
	goto kF
ut:
	Wd = m.G2
	We = m.G2
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	*(*int32)(unsafe.Add(a, uint32(Wd))) = Wf - 44
	Wg = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(Wg)))
	Wh = *(*int32)(unsafe.Add(a, uint32(cp)))
	Wi = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	Z3 = *(*float64)(unsafe.Add(a, uint32(cp)+12))
	Wj = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	Wk = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	Wl = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	Wm = *(*int32)(unsafe.Add(a, uint32(cp)+36))
	Wn = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	Wo = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Wp = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	r9 = Wp
	ms = Wh
	bQ = Wo
	sa = Wm
	sb = Wn
	sc = Wi
	sd = Wl
	se = Wk
	sf = Wj
	tt = Z3
	goto uu
aP:
	Xi = m.G2
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)))
	*(*int32)(unsafe.Add(a, uint32(Xj))) = Dr
	Xk = m.G2
	Xl = m.G2
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)))
	*(*int32)(unsafe.Add(a, uint32(Xk))) = Xm + 4
	Xn = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Xn)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Dn
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = Do
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = sc
	*(*float64)(unsafe.Add(a, uint32(cq)+12)) = tt
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = sf
	*(*int32)(unsafe.Add(a, uint32(cq)+24)) = se
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = sd
	*(*int32)(unsafe.Add(a, uint32(cq)+32)) = r9
	*(*int32)(unsafe.Add(a, uint32(cq)+36)) = Dp
	*(*int32)(unsafe.Add(a, uint32(cq)+40)) = Dq
	Xo = m.G2
	Xp = m.G2
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)))
	*(*int32)(unsafe.Add(a, uint32(Xo))) = Xq + 44
	Ds = 0
	goto aO
uv:
	Wr = m.G2
	Ws = m.G2
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	*(*int32)(unsafe.Add(a, uint32(Wr))) = Wt - 4
	Wu = m.G2
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)))
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	sg = Ww
	goto uw
ux:
	sh = 0
	Wy = m.G1
	if Wy == 2 {
		goto uF
	}
	si = ms
	sj = 36
	mt = 17199780
	De = sh
	Df = sh
uG:
	WI = m.G1
	if WI == 2 {
		goto uH
	}
	Dg = sh
uI:
	WP = m.G1
	if WP == 0 {
		goto uJ
	}
	sl = De
	sm = Df
uK:
	WU = m.G1
	Di = 0
	if base.B2i32(WU == Di)|base.B2i32(Dg == Di) != 0 {
		goto uL
	}
	Dj = mt
uM:
	WX = m.G1
	if WX == 0 {
		goto uN
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	W7 = m.G1
	if W7 == 1 {
		Dn = ms
		Do = bQ
		Dp = sa
		Dq = sb
		Dr = 0
		goto aP
	}
	fC = Dk
	goto uy
uF:
	Wz = m.G2
	WA = m.G2
	WB = *(*int32)(unsafe.Add(a, uint32(WA)))
	*(*int32)(unsafe.Add(a, uint32(Wz))) = WB - 20
	WC = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(WC)))
	WD = *(*int32)(unsafe.Add(a, uint32(h5)))
	WE = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	WF = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	WG = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	WH = *(*int32)(unsafe.Add(a, uint32(h5)+16))
	si = WD
	sj = WE
	mt = WF
	De = WH
	Df = WG
	goto uG
uO:
	WY = m.G2
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)))
	*(*int32)(unsafe.Add(a, uint32(WZ))) = 0
	W0 = m.G2
	W1 = m.G2
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)))
	*(*int32)(unsafe.Add(a, uint32(W0))) = W2 + 4
	W3 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(W3)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = si
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = sj
	*(*int32)(unsafe.Add(a, uint32(h6)+8)) = mt
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = sm
	*(*int32)(unsafe.Add(a, uint32(h6)+16)) = sl
	W4 = m.G2
	W5 = m.G2
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)))
	*(*int32)(unsafe.Add(a, uint32(W4))) = W6 + 20
	Dk = 0
	goto aQ
uH:
	WJ = m.G2
	WK = m.G2
	WL = *(*int32)(unsafe.Add(a, uint32(WK)))
	*(*int32)(unsafe.Add(a, uint32(WJ))) = WL - 4
	WM = m.G2
	WN = *(*int32)(unsafe.Add(a, uint32(WM)))
	WO = *(*int32)(unsafe.Add(a, uint32(WN)))
	Dg = WO
	goto uI
uJ:
	WQ = m.G0
	sk = WQ - 16
	m.G0 = sk
	Dh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(sk)+12)) = Dh
	WR = *(*int32)(unsafe.Add(a, uint32(Dh+28)))
	WS = *(*int32)(unsafe.Add(a, uint32(WR+12)))
	WT = *(*int32)(unsafe.Add(a, uint32(WS+328)))
	sl = WT
	sm = sk
	goto uK
uL:
	m.StepsLeft = b - 1
	WV = Fn4467(m, sl, si, sj, mt)
	a = m.M
	b = m.StepsLeft
	WW = m.G1
	if WW == 1 {
		goto uO
	}
	Dj = WV
	goto uM
uN:
	m.G0 = sm + 16
	Dk = Dj
	goto aQ
uz:
	Dl = fC + 20
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+16)))
	if W9&1 == 0 {
		goto uP
	}
	sn = Dl
uQ:
	if bQ == 0 {
		ee = bQ
		goto t
	}
	if bQ&3 != 0 {
		ee = bQ
		goto t
	}
	Xb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if Xb&31 != 15 {
		ee = bQ
		goto t
	}
	Xc = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	if Xc != 3 {
		ee = bQ
		goto t
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	ee = Xd
t:
	*(*int32)(unsafe.Add(a, uint32(sn)+8)) = ee
	ef = sn
	mu = ee
	so = base.B2i32(ee == 0)
	goto uA
uP:
	Xa = *(*int32)(unsafe.Add(a, uint32(Dl)))
	sn = Xa
	goto uQ
uB:
	if so != 0 {
		goto O
	}
	if mu&3 != 0 {
		goto O
	}
	goto uC
uD:
	m.StepsLeft = b - 1
	Fn4460(m, fC, mu)
	a = m.M
	b = m.StepsLeft
	Dm = 1
	Xg = m.G1
	if Xg == Dm {
		Dn = ef
		Do = mu
		Dp = fC
		Dq = so
		Dr = Dm
		goto aP
	}
	goto O
uE:
	*(*int32)(unsafe.Add(a, uint32(ef)+16)) = sf
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = sc
	*(*float32)(unsafe.Add(a, uint32(ef)+12)) = base.F32_demote_f64(tt)
	*(*int32)(unsafe.Add(a, uint32(ef))) = r9 & -129
	*(*int32)(unsafe.Add(a, uint32(ef)+20)) = sd<<17 | se<<22
	Ds = fC
	goto aO
kG:
	if bR == 0 {
		goto aR
	}
	if bR&3 != 0 {
		goto aR
	}
	h7 = bR + 4
u:
	mv = *(*int32)(unsafe.Add(a, uint32(h7)))
	if mv == 0 {
		goto uR
	}
	Xu = int32(*(*uint16)(unsafe.Add(a, uint32(mv))))
	if Xu&8220 != 0 {
		goto uS
	}
	Dv = mv
uT:
	Dw = Dv
uU:
	Dx = *(*int32)(unsafe.Add(a, uint32(A)))
	Dy = 0
	mw = Dy
	mx = Dx
	h8 = base.B2i32(Dx&128 == Dy)
	fD = Dw
	fE = base.I32_trunc_sat_f64_s(aZ)
	goto kH
aR:
	switch bR {
	case 0:
		h7 = 18723716
		goto u
	default:
	case 2:
		goto uV
	case 6:
		goto uW
	}
	if bR&1 != 0 {
		goto uX
	}
	Dt = 18725212
uY:
	h7 = Dt
	goto u
uW:
	h7 = 18723712
	goto u
uV:
	h7 = 18723708
	goto u
uX:
	Dt = 18723644
	goto uY
uR:
	Dw = 0
	goto uU
uS:
	Du = mv
uZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = *(*int32)(unsafe.Add(a, uint32(Du+20)))
	Xv = int32(*(*uint16)(unsafe.Add(a, uint32(sq))))
	if Xv&8220 != 0 {
		Du = sq
		goto uZ
	}
	Dv = sq
	goto uT
kI:
	Dz = Xw
	goto kJ
kK:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	Xy = m.G1
	if Xy == 1 {
		e = mw
		f = mx
		g = h8
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = cZ
		u = aZ
		v = ar
		w = ae
		x = af
		y = c2
		s = 108
		goto a
	}
	goto kL
kM:
	DA = *(*int32)(unsafe.Add(a, uint32(A)+28))
	my = *(*int32)(unsafe.Add(a, uint32(A)))
	DB = base.B2i32(my&128 == 0)
	if my&128 == 0 {
		h9 = DA
		mz = my
		mA = DB
		goto ae
	}
	sr = DA
	ss = my
	st = DB
	goto kN
kO:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	XB = m.G1
	if XB == 1 {
		e = sr
		f = ss
		g = st
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = cZ
		u = aZ
		v = ar
		w = ae
		x = af
		y = c2
		s = 109
		goto a
	}
	goto kP
kQ:
	XD = *(*int32)(unsafe.Add(a, uint32(A)))
	DC = XD
	goto kR
kS:
	EI = *(*float32)(unsafe.Add(a, uint32(A)+12))
	mB = mz&-16 | 3
	nd = base.F64_promote_f32(EI)
	tA = EI
	goto kT
kU:
	fF = 0
	m.StepsLeft = b - 1
	XG = Fn368(m, fD, b7, fE, an, b8, h9, nd, fF, fF, fF, fF, fF, fF, mB)
	a = m.M
	b = m.StepsLeft
	XH = m.G1
	if XH == 1 {
		e = h9
		f = mB
		g = mA
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = nd
		u = aZ
		v = ar
		w = ae
		x = af
		y = tA
		s = 110
		goto a
	}
	su = XG
	goto kV
kW:
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	mD = base.B2i32(XK&128 == 0)
	goto kX
kY:
	DD = XL
	goto kZ
k0:
	XM = m.G1
	if base.B2i32(XM == 0)|base.B2i32(ie == 111) != 0 {
		goto u0
	}
u1:
	goto k1
u0:
	mE = 0
	XN = m.G1
	if XN == 2 {
		goto u2
	}
	aV = dk
	DE = mE
	DF = mE
	tu = float64(0)
u3:
	XV = m.G1
	if XV == 2 {
		goto u4
	}
	DG = mE
u5:
	X2 = m.G1
	if X2 == 0 {
		goto u6
	}
	mG = DE
	DJ = mE
	cV = DF
u7:
	X4 = m.G1
	if X4 == 0 {
		goto u8
	}
	sx = mG
u9:
	X8 = m.G1
	DS = 0
	if base.B2i32(X8 == DS)|base.B2i32(DG == DS) != 0 {
		goto va
	}
	ED = tu
vb:
	Ya = m.G1
	if Ya == 0 {
		goto vc
	}
aS:
	Yg = m.G1
	if Yg == 0 {
		goto vd
	}
aT:
	Yq = m.G1
	if Yq == 1 {
		e = ia
		f = mD
		g = ib
		h = ic
		i = dk
		j = id
		k = ig
		l = ih
		n = ii
		o = ij
		p = ik
		q = il
		r = im
		t = iW
		u = iX
		v = iY
		w = iZ
		x = i0
		y = i5
		s = 111
		goto a
	}
	goto u1
u2:
	XO = m.G2
	XP = m.G2
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)))
	*(*int32)(unsafe.Add(a, uint32(XO))) = XQ - 20
	XR = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(XR)))
	XS = *(*int32)(unsafe.Add(a, uint32(mF)))
	XT = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	XU = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	Z4 = *(*float64)(unsafe.Add(a, uint32(mF)+12))
	aV = XS
	DE = XT
	DF = XU
	tu = Z4
	goto u3
ve:
	Yh = m.G2
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)))
	*(*int32)(unsafe.Add(a, uint32(Yi))) = 0
	Yj = m.G2
	Yk = m.G2
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)))
	*(*int32)(unsafe.Add(a, uint32(Yj))) = Yl + 4
	Ym = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(Ym)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aV
	*(*int32)(unsafe.Add(a, uint32(mH)+4)) = sx
	*(*int32)(unsafe.Add(a, uint32(mH)+8)) = cV
	*(*float64)(unsafe.Add(a, uint32(mH)+12)) = tu
	Yn = m.G2
	Yo = m.G2
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)))
	*(*int32)(unsafe.Add(a, uint32(Yn))) = Yp + 20
	goto aT
u4:
	XW = m.G2
	XX = m.G2
	XY = *(*int32)(unsafe.Add(a, uint32(XX)))
	*(*int32)(unsafe.Add(a, uint32(XW))) = XY - 4
	XZ = m.G2
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)))
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)))
	DG = X1
	goto u5
u6:
	X3 = m.G0
	DH = X3 - 16
	m.G0 = DH
	DI = *(*int32)(unsafe.Add(a, uint32(aV)))
	mG = DI
	DJ = DI & 4
	cV = DH
	goto u7
u8:
	if DJ != 0 {
		goto aS
	}
	if mG&2 != 0 {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = mG | 2
	sv = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	DK = 63
	DL = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	in = sv&DK - DL + int32(uint32(sv)>>12)&31*3600 + int32(uint32(sv)>>6)&DK*60
	DM = 86400
	if 86399 < uint32(in) {
		goto vg
	}
	DN = in
vh:
	if in < 0 {
		goto vi
	}
	sw = DN
vj:
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = sw
	DO = sw
	DP = DL
vk:
	X7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	DQ = DO + DP
	if DQ < 0 {
		goto vl
	}
	DR = base.B2i32(86399 < uint32(DQ))
vm:
	sx = X7 + DR
	goto u9
vf:
	X5 = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	X6 = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	DO = X6
	DP = X5
	goto vk
vg:
	DN = in - DM
	goto vh
vi:
	sw = in + DM
	goto vj
vl:
	DR = -1
	goto vm
va:
	m.StepsLeft = b - 1
	Z5 = Fn360(m, aV)
	a = m.M
	b = m.StepsLeft
	X9 = m.G1
	if X9 == 1 {
		goto ve
	}
	ED = Z5
	goto vb
vc:
	DT = 4
	m.StepsLeft = b - 1
	Fn361(m, sx, ED, cV+12, cV+8, cV+DT)
	a = m.M
	b = m.StepsLeft
	Yb = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = Yb
	Yc = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Yc | DT
	Yd = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	Ye = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	Yf = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Yd&131071 | Ye<<22 | Yf<<17
	goto aS
vd:
	m.G0 = cV + 16
	goto aT
k2:
	Ys = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	DU = Ys
	goto k3
k4:
	Yu = *(*int32)(unsafe.Add(a, uint32(ej)))
	if ei == 0 {
		goto aU
	}
	if ei&3 != 0 {
		goto aU
	}
	io = ei + 4
v:
	mP = *(*int32)(unsafe.Add(a, uint32(io)))
	if mP == 0 {
		goto vn
	}
	Yv = int32(*(*uint16)(unsafe.Add(a, uint32(mP))))
	if Yv&8220 != 0 {
		goto vo
	}
	DY = mP
vp:
	DZ = DY
vq:
	ip = DZ
	iq = Yu & 128
	goto k5
aU:
	switch ei {
	case 0:
		io = 18723716
		goto v
	default:
	case 2:
		goto vr
	case 6:
		goto vs
	}
	if ei&1 != 0 {
		goto vt
	}
	DW = 18725212
vu:
	io = DW
	goto v
vs:
	io = 18723712
	goto v
vr:
	io = 18723708
	goto v
vt:
	DW = 18723644
	goto vu
vn:
	DZ = 0
	goto vq
vo:
	DX = mP
vv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(DX+20)))
	Yw = int32(*(*uint16)(unsafe.Add(a, uint32(sz))))
	if Yw&8220 != 0 {
		DX = sz
		goto vv
	}
	DY = sz
	goto vp
k6:
	if iq != 0 {
		sK = ip
		D8 = iq
		D9 = mI
		sL = bk
		dl = ej
		Ea = sy
		EJ = tB
		goto lh
	}
	Z9 = *(*float32)(unsafe.Add(a, uint32(ej)+12))
	Yy = *(*int32)(unsafe.Add(a, uint32(ej)))
	ir = Yy
	i6 = Z9
	goto k7
k8:
	sA = 0
	YA = m.G1
	if YA == 2 {
		goto vw
	}
	sB = ip
	sC = 36
	mQ = 17199780
	D0 = sA
	D1 = sA
vx:
	YK = m.G1
	if YK == 2 {
		goto vy
	}
	D2 = sA
vz:
	YR = m.G1
	if YR == 0 {
		goto vA
	}
	sE = D0
	sF = D1
vB:
	YW = m.G1
	D4 = 0
	if base.B2i32(YW == D4)|base.B2i32(D2 == D4) != 0 {
		goto vC
	}
	D5 = mQ
vD:
	YZ = m.G1
	if YZ == 0 {
		goto vE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Y9 = m.G1
	if Y9 == 1 {
		e = ip
		f = iq
		g = mI
		h = bk
		i = ej
		j = fG
		k = fH
		l = ir
		n = mK
		o = mL
		p = mM
		q = mN
		r = mO
		t = ne
		u = nf
		v = ng
		w = nh
		x = ni
		y = i6
		s = 112
		goto a
	}
	ek = D6
	goto k9
vw:
	YB = m.G2
	YC = m.G2
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	*(*int32)(unsafe.Add(a, uint32(YB))) = YD - 20
	YE = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(YE)))
	YF = *(*int32)(unsafe.Add(a, uint32(is)))
	YG = *(*int32)(unsafe.Add(a, uint32(is)+4))
	YH = *(*int32)(unsafe.Add(a, uint32(is)+8))
	YI = *(*int32)(unsafe.Add(a, uint32(is)+12))
	YJ = *(*int32)(unsafe.Add(a, uint32(is)+16))
	sB = YF
	sC = YG
	mQ = YH
	D0 = YJ
	D1 = YI
	goto vx
vF:
	Y0 = m.G2
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)))
	*(*int32)(unsafe.Add(a, uint32(Y1))) = 0
	Y2 = m.G2
	Y3 = m.G2
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)))
	*(*int32)(unsafe.Add(a, uint32(Y2))) = Y4 + 4
	Y5 = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(Y5)))
	*(*int32)(unsafe.Add(a, uint32(it))) = sB
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = sC
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = mQ
	*(*int32)(unsafe.Add(a, uint32(it)+12)) = sF
	*(*int32)(unsafe.Add(a, uint32(it)+16)) = sE
	Y6 = m.G2
	Y7 = m.G2
	Y8 = *(*int32)(unsafe.Add(a, uint32(Y7)))
	*(*int32)(unsafe.Add(a, uint32(Y6))) = Y8 + 20
	D6 = 0
	goto aV
vy:
	YL = m.G2
	YM = m.G2
	YN = *(*int32)(unsafe.Add(a, uint32(YM)))
	*(*int32)(unsafe.Add(a, uint32(YL))) = YN - 4
	YO = m.G2
	YP = *(*int32)(unsafe.Add(a, uint32(YO)))
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)))
	D2 = YQ
	goto vz
vA:
	YS = m.G0
	sD = YS - 16
	m.G0 = sD
	D3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(sD)+12)) = D3
	YT = *(*int32)(unsafe.Add(a, uint32(D3+28)))
	YU = *(*int32)(unsafe.Add(a, uint32(YT+12)))
	YV = *(*int32)(unsafe.Add(a, uint32(YU+328)))
	sE = YV
	sF = sD
	goto vB
vC:
	m.StepsLeft = b - 1
	YX = Fn4467(m, sE, sB, sC, mQ)
	a = m.M
	b = m.StepsLeft
	YY = m.G1
	if YY == 1 {
		goto vF
	}
	D5 = YX
	goto vD
vE:
	m.G0 = sF + 16
	D6 = D5
	goto aV
la:
	D7 = ek + 20
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+16)))
	if Zb&1 == 0 {
		goto vG
	}
	sG = D7
vH:
	if bk == 0 {
		el = bk
		goto w
	}
	if bk&3 != 0 {
		el = bk
		goto w
	}
	Zd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if Zd&31 != 15 {
		el = bk
		goto w
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	if Ze != 3 {
		el = bk
		goto w
	}
	Zf = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	el = Zf
w:
	*(*int32)(unsafe.Add(a, uint32(sG)+8)) = el
	mR = ir&-134 | 1
	mS = base.B2i32(el == 0)
	iu = el
	em = sG
	goto lb
vG:
	Zc = *(*int32)(unsafe.Add(a, uint32(D7)))
	sG = Zc
	goto vH
lc:
	if mS != 0 {
		sJ = mS
		goto af
	}
	sH = iu & 3
	if sH != 0 {
		sJ = sH
		goto af
	}
	sI = sH
	goto ld
le:
	m.StepsLeft = b - 1
	Fn4460(m, ek, iu)
	a = m.M
	b = m.StepsLeft
	Zi = m.G1
	if Zi == 1 {
		e = mR
		f = ek
		g = sI
		h = iu
		i = em
		j = fG
		k = fH
		l = ir
		n = mK
		o = mL
		p = mM
		q = mN
		r = mO
		t = ne
		u = nf
		v = ng
		w = nh
		x = ni
		y = i6
		s = 113
		goto a
	}
	goto lf
lg:
	*(*int64)(unsafe.Add(a, uint32(em)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(em)+12)) = i6
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(em))) = mR
	dm = ek
	dn = fG
	goto b
li:
	Zl = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	Zm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	Zn = *(*int32)(unsafe.Add(a, uint32(dl)+28))
	aaa = *(*float32)(unsafe.Add(a, uint32(dl)+12))
	sM = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	Eb = 63
	Zo = *(*int32)(unsafe.Add(a, uint32(dl)))
	mT = Zo&-6 | 1
	sN = sM & Eb
	sO = Zl
	sP = Zn
	sQ = int32(uint32(sM)>>6) & Eb
	sR = int32(uint32(sM)>>12) & 31
	sS = Zm
	tv = base.F64_promote_f32(aaa)
	goto lj
lk:
	sT = 0
	m.StepsLeft = b - 1
	Zq = Fn368(m, sK, sL, fH, sO, sS, sP, tv, sT, sT, sT, sR, sQ, sN, mT)
	a = m.M
	b = m.StepsLeft
	Zr = m.G1
	if Zr == 1 {
		e = sK
		f = mT
		g = sN
		h = sL
		i = dl
		j = fG
		k = fH
		l = Ea
		n = sO
		o = sP
		p = sQ
		q = sR
		r = sS
		t = tv
		u = nf
		v = ng
		w = nh
		x = ni
		y = EJ
		s = 114
		goto a
	}
	Ec = Zq
	goto ll
lm:
	m.G0 = dn + 704
	m.StepsLeft = b
	return dm
}
func Fn468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dt, du, dv, dw, dx, H, dy, dz, dA, dB, dC, dD, dE, I, bS int32
	var bT, bU, a7, ap, p, dF, dG, dH, dI, dJ, dK, dL, f, dM, dN, a8 int32
	var T, aq, c, dO, bV, bW, bX, dP, dQ, bY, bZ, a9, e, dR, b0, dS int32
	var dT, b1, ar, t, dU, as, dV, ba, b2, b3, dW, at, b4, bb, b5, b6 int32
	var Z, bc, au, dX, bd, dY, dZ, d0, d1, d2, be, d3, d4, d5, aa, b7 int32
	var b8, d6, d7, d8, d9, ea, eb, ec, b9, ed, ca, ee, av, aw, ef, cb int32
	var bf, eg, eh, J, ei, bg, cc, ej, cd, ce, ek, el, em, en, eo, ep int32
	var bh, eq, er, es, cf, et, bi, eu, ab, ac, cg, ev, ew, ax, ex, K int32
	var ey, ch, ez, eA, bj, eB, eC, ci, eD, ay, o, eE, ad, eF, eG, eH int32
	var eI, eJ, ae, eK, eL, eM, eN, eO, U, cj, bk, ck, V, eP, eQ, eR int32
	var eS, eT, eU, eV, af, eW, eX, cl, cm, az, L, eY, cn, eZ, e0, q int32
	var e1, W, e2, e3, co, cp, bl, ag, ah, e4, aA, bm, bn, e5, cq, e6 int32
	var e7, cr, e8, e9, bo, fa, cs, fb, bp, ct, cu, fc, fd, fe, aB, aC int32
	var aD, ff, fg, fh, aE, aF, aG, aH, aI, fi, fj, fk, fl, fm, fn, ai int32
	var fo, fp, fq, cv, fr, u, fs, cw, cx, ft, cy, cz, bq, aJ, aK, fu int32
	var aL, br, bs, fv, fw, fx, cA, fy, cB, cC, fz, X, fA, cD, d, w int32
	var bt, v, fB, fC, cE, bu, fD, fE, cF, bv, fF, fG, fH, cG, cH, cI int32
	var N, aM, cJ, cK, bw, cL, bx, by, bz, bA, fI, fJ, fK, cM, O, A int32
	var B, C, D, fL, aN, fM, fN, fO, cN, aO, bB, bC, bD, r, fP, fQ int32
	var fR, aj, fS, fT, fU, cO, cP, bE, Y, fV, fW, cQ, fX, cR, cS, cT int32
	var bF, fY, bG, bH, fZ, f0, x, ak, aP, y, s, f1, cU, f2, f3, f4 int32
	var bI, f5, aQ, f6, cV, f7, f8, al, f9, ga, gb, aR, gc, aS, gd, cW int32
	var ge, gf, cX, z, cY, gg, cZ, gh, P, E, am, gi, c0, gj, gk, gl int32
	var bJ, gm, Q, gn, gp, c1, gq, bK, gr, gs, gt, gu, gv, bL, gw, gx int32
	var gy, an, c2, c3, gz, gA, gB, gC, gD, gE, gF, c4, gG, c5, gH, aT int32
	var aU, gI, c6, bM, gJ, gK, R, gL, bN, c7, gM, c8, c9, gN, gO, gP int32
	var gQ, gR, gS, bO, gT, gU, gV, da, gW, db, dc, bP, gX, aV, gY, dd int32
	var gZ, g0, F, g1, g2, g3, de, g4, g5, df, aW, aX, aY, aZ, a0, a1 int32
	var g6, dg, g7, dh, di, bQ, dj, dk, dl, dm, g8, a2, ao, a3, a4, a5 int32
	var a6, g9, ha, hb, dn, do, dp, dq, dr, ds, hc, hd, bR, he, hf, hg int32
	var g, h, i, j, k, l, n, hh, hi, hj, hk, hl, hm, S, hn, ho int32
	var hp int32
	var hq int64
	G = 0
	dt = m.G1
	if dt == 2 {
		goto n
	}
	I = l0
	bS = G
	bT = G
	bU = G
	a7 = G
	ap = G
	p = G
o:
	dF = m.G1
	if dF == 2 {
		goto p
	}
	f = G
q:
	dM = m.G1
	if dM == 0 {
		goto r
	}
	T = bS
	aq = bT
	c = bU
s:
	dO = m.G1
	bV = 0
	if base.B2i32(dO == bV)|base.B2i32(f == bV) != 0 {
		goto t
	}
u:
	dQ = m.G1
	if dQ == 0 {
		goto v
	}
	a9 = aq
	e = a7
w:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	ar = a9
	t = ap
A:
	dU = m.G1
	if dU == 0 {
		goto B
	}
	as = ar
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	Z = I
	bc = T
	au = as
E:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	bi = bc
G:
	eu = m.G1
	if eu == 0 {
		aW = Z
		aX = bi
		aY = au
		aZ = e
		a0 = t
		a1 = p
		goto d
	}
	ab = Z
	ac = bi
	cg = au
H:
	ev = m.G1
	if ev == 0 {
		goto I
	}
	ax = cg
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	K = ax
L:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	ay = ab
	o = t
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	u = ac
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	bq = ay
	aJ = K
	aK = p
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	bs = bq
V:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	fx = m.G1
	if fx == 0 {
		goto Y
	}
	cA = bs
Z:
	fy = m.G1
	if fy == 0 {
		goto aa
	}
	d = cA
	w = u
	bt = aJ
	v = aK
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	bx = w
	by = bt
	bz = o
	bA = v
ad:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	cM = d
af:
	O = cM
	A = bx
	B = by
	C = bz
	D = bA
b:
	fL = m.G1
	if fL == 0 {
		goto ag
	}
	aN = O
ah:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
	cN = aN
aj:
	aO = cN
	bB = A
	bC = B
	bD = C
	r = D
ak:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	aj = aO
am:
	fS = m.G1
	if fS == 0 {
		goto an
	}
	x = aj
	ak = bB
	aP = bC
	y = e
	s = bD
ao:
	f1 = m.G1
	if ak != 0 {
		goto ap
	}
	cU = 1
aq:
	if cU != 0 {
		goto ar
	}
	aQ = ak
as:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
	al = aQ
au:
	f9 = m.G1
	if f9 == 0 {
		goto av
	}
	aR = aP
aw:
	gc = m.G1
	if gc == 0 {
		goto ax
	}
	aS = aR
ay:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
	cX = al
aA:
	z = cX
	cY = aS
aB:
	gg = m.G1
	if gg == 0 {
		goto aC
	}
	P = x
	E = cY
	am = y
aD:
	gi = m.G1
	if am != 0 {
		goto aE
	}
	c0 = 1
aF:
	if c0 != 0 {
		goto aG
	}
	Q = am
aH:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto aI
	}
	c1 = base.B2i32(P+1073741824 < 0)
aJ:
	if gn|c1 != 0 {
		goto aK
	}
	dc = 1
	bP = P<<(uint(dc)%32) | dc
aL:
	gX = m.G1
	if gX == 0 {
		goto aM
	}
	aV = bP
aN:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	F = aV
aP:
	g1 = m.G1
	if g1 == 0 {
		goto aQ
	}
aR:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 15) != 0 {
		goto aS
	}
	df = z
aT:
	aW = F
	aX = df
	aY = E
	aZ = Q
	a0 = s
	a1 = r
d:
	g6 = m.G1
	if g6 == 0 {
		goto aU
	}
	dh = aW
aV:
	di = dh
	bQ = aX
	dj = aY
	dk = aZ
	dl = a0
	dm = a1
aW:
	g8 = m.G1
	if g8 == 0 {
		goto aX
	}
	a2 = di
	ao = bQ
	a3 = dj
	a4 = dk
	a5 = dl
	a6 = dm
f:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 16) != 0 {
		goto aY
	}
aZ:
	hb = m.G1
	if hb == 0 {
		goto a0
	}
	dn = a2
	do = ao
	dp = a3
	dq = a4
	dr = a5
	ds = a6
a1:
	hc = m.G1
	if hc == 0 {
		goto a2
	}
	bR = dn
a3:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 17) != 0 {
		goto a4
	}
a5:
	hg = m.G1
	if hg == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	dz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(H)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = dy
	bS = dE
	bT = dz
	bU = dA
	a7 = dB
	ap = dC
	p = dD
	goto o
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = n
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 28
	m.StepsLeft = b
	return 0
p:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	f = dL
	goto q
r:
	dN = m.G0
	a8 = dN - 80
	m.G0 = a8
	T = 1
	aq = a8 + 72
	c = a8
	goto s
t:
	bW = 0
	bX = 1
	m.StepsLeft = b - 1
	Fn514(m, aq, I, bW, bX)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bX {
		g = I
		h = T
		i = aq
		j = a7
		k = ap
		l = p
		n = bW
		goto a
	}
	goto u
v:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bZ
	a9 = bZ
	e = bY
	goto w
x:
	m.StepsLeft = b - 1
	Fn521(m, e)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	dS = m.G1
	if dS == b0 {
		g = I
		h = T
		i = a9
		j = e
		k = ap
		l = p
		n = b0
		goto a
	}
	goto y
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = base.B2i32(b1 <= 0)
	t = b1
	goto A
B:
	if ar != 0 {
		di = I
		bQ = T
		dj = ar
		dk = e
		dl = t
		dm = p
		goto aW
	}
	as = base.B2i32(t != 1)
	goto C
D:
	if as != 0 {
		ab = I
		ac = T
		cg = as
		goto H
	}
	ba = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	dW = base.B2i32(ba < b3)
	if ba < b3 {
		goto a7
	}
	at = ba - b2
a8:
	b4 = 0
	bb = base.B2i32(at+1073741824 < b4)
	if bb == b4 {
		goto a9
	}
	Z = at
	bc = dW
	au = bb
	goto E
a7:
	at = b2
	goto a8
a9:
	b5 = 1
	b6 = at << (uint(b5) % 32)
	aW = b6
	aX = b6 | b5
	aY = bb
	aZ = e
	a0 = t
	a1 = p
	goto d
F:
	bd = 0
	dY = m.G1
	if dY == 2 {
		goto ba
	}
	aa = Z
	b7 = bd
	b8 = bd
bb:
	d6 = m.G1
	if d6 == 2 {
		goto bc
	}
	b9 = bd
bd:
	ed = m.G1
	if ed == 0 {
		goto be
	}
	av = b7
	aw = b8
bf:
	ef = m.G1
	cb = 0
	if base.B2i32(ef == cb)|base.B2i32(b9 == cb) != 0 {
		goto bg
	}
	J = av
bh:
	ei = m.G1
	if ei == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	et = m.G1
	if et == 1 {
		g = Z
		h = bc
		i = au
		j = e
		k = t
		l = p
		n = 2
		goto a
	}
	bi = cf
	goto G
ba:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(be)))
	d4 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	aa = d3
	b7 = d4
	b8 = d5
	goto bb
bj:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = aw
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	cf = 0
	goto g
bc:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	b9 = ec
	goto bd
be:
	ca = aa >> 31
	ee = *(*int32)(unsafe.Add(a, _consts[40]))
	av = ee
	aw = ca ^ aa - ca
	goto bf
bg:
	bf = 1
	m.StepsLeft = b - 1
	eg = Fn3245(m, av, bf, bf)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == bf {
		goto bj
	}
	J = eg
	goto bh
bi:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if bg&16384 != 0 {
		goto bk
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aw
	cd = bg
	ce = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = ce
	if aa < 0 {
		goto bm
	}
bn:
	cf = J
	goto g
bk:
	cc = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	cd = cc
	ce = aw
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(J))) = cd & -8193
	goto bn
I:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = base.B2i32(ew <= t)
	goto J
K:
	if ax != 0 {
		aO = ab
		bB = ac
		bC = ax
		bD = t
		r = p
		goto ak
	}
	K = c + 72
	goto L
M:
	ch = 1
	m.StepsLeft = b - 1
	Fn514(m, K, ab, 0, ch)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == ch {
		g = ab
		h = ac
		i = K
		j = e
		k = t
		l = p
		n = 3
		goto a
	}
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bj
	eB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ci = 9
	eD = base.I32_div_u_s(eC*ci+17, ci)
	ay = eD
	o = bj
	goto P
Q:
	ad = 0
	eF = m.G1
	if eF == 2 {
		goto bo
	}
	U = ay
	cj = ad
	bk = ad
	ck = ad
	V = ad
bp:
	eP = m.G1
	if eP == 2 {
		goto bq
	}
	af = ad
br:
	eW = m.G1
	if eW == 0 {
		goto bs
	}
	az = cj
	L = ck
bt:
	eY = m.G1
	cn = 0
	if base.B2i32(eY == cn)|base.B2i32(af == cn) != 0 {
		goto bu
	}
	q = bk
bv:
	e1 = m.G1
	if e1 != 0 {
		goto bw
	}
	W = base.B2i32(q == 0)
bx:
	e2 = m.G1
	if e2 == 0 {
		goto by
	}
	bl = W
	ag = L
	ah = V
bz:
	e4 = m.G1
	if e4 == 0 {
		goto bA
	}
	bn = bl
bB:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(af == 1) != 0 {
		goto bC
	}
bD:
	e7 = m.G1
	if e7 == 0 {
		goto bE
	}
	cr = bn
bF:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto bG
	}
	bo = q + 20
	if ah&1 != 0 {
		goto bH
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bo)))
	cs = fa
bI:
	*(*int32)(unsafe.Add(a, uint32(cs))) = U
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bp = bo
	ct = fb & 8
bJ:
	if ct != 0 {
		goto bK
	}
	cu = 1
bL:
	if cu != 0 {
		goto bM
	}
bN:
	fe = m.G1
	if fe == 0 {
		goto bO
	}
	aB = bp
	aC = ag
	aD = ah
e:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(af == 3) != 0 {
		goto bP
	}
bQ:
	fh = m.G1
	if fh == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fr = m.G1
	if fr == 1 {
		g = ay
		h = ac
		i = K
		j = e
		k = o
		l = p
		n = 4
		goto a
	}
	u = cv
	goto R
bo:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 20
	eJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	U = eK
	cj = eL
	bk = eO
	ck = eM
	V = eN
	goto bp
c:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aI
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = U
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = aH
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 20
	cv = 0
	goto h
bq:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	af = eV
	goto br
bs:
	eX = *(*int32)(unsafe.Add(a, _consts[41]))
	cl = 1
	if uint32(U) <= uint32(cl) {
		goto bS
	}
	cm = U
bT:
	az = eX
	L = cm<<2 + 16
	goto bt
bS:
	cm = cl
	goto bT
bu:
	m.StepsLeft = b - 1
	eZ = Fn4466(m, az, L, 17211488)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		aE = az
		aF = bk
		aG = L
		aH = V
		aI = 0
		goto c
	}
	q = eZ
	goto bv
bw:
	W = az
	goto bx
by:
	if W != 0 {
		aB = W
		aC = L
		aD = V
		goto e
	}
	if q&3 != 0 {
		aB = W
		aC = L
		aD = V
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e3&31 != 12 {
		aB = W
		aC = L
		aD = V
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cp = co & -2
	bl = cp
	ag = cp
	ah = co
	goto bz
bA:
	aA = bl
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 17211488 {
		cr = aA
		goto bF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if bm != 0 {
		aA = bm
		goto bU
	}
	bn = bm
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4012(m, ag, 17211488)
	a = m.M
	b = m.StepsLeft
	cq = 1
	e6 = m.G1
	if e6 == cq {
		aE = bn
		aF = q
		aG = ag
		aH = ah
		aI = cq
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bp = cr
	ct = U
	goto bJ
bH:
	cs = bo
	goto bI
bK:
	cu = e8
	goto bL
bM:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(af == 2) != 0 {
		goto bV
	}
bW:
	goto bN
bV:
	m.StepsLeft = b - 1
	Fn8424(m, q)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		aE = bp
		aF = q
		aG = ag
		aH = ah
		aI = 2
		goto c
	}
	goto bW
bO:
	cv = q
	goto h
bP:
	m.StepsLeft = b - 1
	Fn4013(m, q, 16851929)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aE = aB
		aF = q
		aG = aC
		aH = aD
		aI = 3
		goto c
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cw = u & 3
	if cw != 0 {
		a2 = cw
		ao = u
		a3 = K
		a4 = e
		a5 = o
		a6 = p
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	ft = base.B2i32(cx&31 != 12)
	if cx&31 != 12 {
		a2 = ft
		ao = u
		a3 = K
		a4 = e
		a5 = o
		a6 = p
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cz = cy & -2
	bq = cz
	aJ = cz
	aK = cy
	goto T
U:
	aL = bq
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 17211488 {
		cA = aL
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if br != 0 {
		aL = br
		goto bX
	}
	bs = br
	goto V
W:
	m.StepsLeft = b - 1
	Fn4012(m, aJ, 17211488)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		g = bs
		h = u
		i = aJ
		j = e
		k = o
		l = aK
		n = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cB = u + 20
	cC = aK & 1
	if cC == 0 {
		goto bY
	}
	X = cB
bZ:
	fA = 1
	*(*uint16)(unsafe.Add(a, uint32(X)+12)) = uint16(fA)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	d = X
	w = cD
	bt = cC
	v = base.I32_extend16_s(cD)
	goto ab
bY:
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	X = fz
	goto bZ
ac:
	switch w {
	case 0:
		goto b0
	case 1:
		goto i
	case 2:
		goto b1
	case 3:
		goto j
	default:
	}
	switch w - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fH
	if 0 < v {
		goto b2
	}
	cG = -2
b3:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cH) < uint32(cI) {
		goto b4
	}
	N = cI
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	aM = N << 2
	if aM != 0 {
		goto b6
	}
	bw = o
b7:
	cL = base.B2i32(uint32(N*9) < 2)
	if uint32(N*9) < 2 {
		O = d
		A = N
		B = cL
		C = bw
		D = aM
		goto b
	}
	bx = N
	by = cL
	bz = bw
	bA = aM
	goto ad
i:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	cF = 0
	bv = base.B2i32(v <= cF)
	if bv == cF {
		goto b8
	}
	fG = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fG)
	O = d
	A = w
	B = bv
	C = o
	D = v
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	cE = 0
	bu = base.B2i32(v <= cE)
	if bu == cE {
		goto b9
	}
	fE = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fE)
	O = d
	A = w
	B = bu
	C = o
	D = v
	goto b
b0:
	fC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fC)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	O = d
	A = w
	B = bt
	C = o
	D = v
	goto b
b9:
	fD = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fD)
	O = d
	A = w
	B = bu
	C = o
	D = v
	goto b
b8:
	fF = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fF)
	O = d
	A = w
	B = bv
	C = o
	D = v
	goto b
b2:
	cG = 2
	goto b3
b4:
	N = cH
	goto b5
b6:
	cJ = 16
	cK = o + cJ
	base.MemoryCopy(m, d+cJ, cK, aM)
	bw = cK
	goto b7
ae:
	m.StepsLeft = b - 1
	fJ = Fn522(m, d, 2, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = d
		h = bx
		i = by
		j = e
		k = bz
		l = bA
		n = 6
		goto a
	}
	cM = fJ
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c - -64
	hq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hq
	aN = c + 40
	goto ah
ai:
	m.StepsLeft = b - 1
	fN = Fn511(m, aN)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		g = aN
		h = A
		i = B
		j = e
		k = C
		l = D
		n = 7
		goto a
	}
	cN = fN
	goto aj
al:
	m.StepsLeft = b - 1
	fQ = Fn470(m, aO)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		g = aO
		h = bB
		i = bC
		j = e
		k = bD
		l = r
		n = 8
		goto a
	}
	aj = fQ
	goto am
an:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if fT&32 != 0 {
		goto ca
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cO = fU
cb:
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bE = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fV = base.B2i32(Y == bE)
	if Y == bE {
		bG = bE
		bH = fV
		goto k
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = fW * 9
	fX = base.B2i32(99999999 < uint32(Y))
	if 99999999 < uint32(Y) {
		bG = cQ
		bH = fX
		goto k
	}
	cR = cQ
	cS = 100000000
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cR - 1
	bF = base.I32_div_u_s(cS, int32(10))
	fY = base.B2i32(uint32(Y) < uint32(bF))
	if uint32(Y) < uint32(bF) {
		cR = cT
		cS = bF
		goto cc
	}
	bG = cT
	bH = fY
k:
	fZ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	f0 = *(*int32)(unsafe.Add(a, _consts[42]))
	x = bG
	ak = f0
	aP = bH
	y = fZ
	s = cP
	goto ao
ca:
	cO = aj + 12
	goto cb
ap:
	cU = f1
	goto aq
ar:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 9) != 0 {
		goto cd
	}
	bI = ak
ce:
	f5 = m.G1
	if f5 == 0 {
		goto cf
	}
cg:
	aQ = bI
	goto as
cd:
	m.StepsLeft = b - 1
	f3 = Fn7932(m, 16855634, 4)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		g = x
		h = ak
		i = aP
		j = y
		k = s
		l = r
		n = 9
		goto a
	}
	bI = f3
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[42])) = bI
	goto cg
at:
	cV = 0
	m.StepsLeft = b - 1
	f7 = Fn8618(m, s, aQ, cV, cV)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		g = x
		h = aQ
		i = aP
		j = y
		k = s
		l = r
		n = 10
		goto a
	}
	al = f7
	goto au
av:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gb = int32(*(*int16)(unsafe.Add(a, uint32(ga)+12)))
	aR = base.B2i32(0 <= gb)
	goto aw
ax:
	if aR != 0 {
		z = al
		cY = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	aS = c + 32
	goto ay
az:
	cW = 1
	m.StepsLeft = b - 1
	ge = Fn8618(m, al, 42, cW, aS)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == cW {
		g = x
		h = al
		i = aS
		j = y
		k = s
		l = r
		n = 11
		goto a
	}
	cX = ge
	goto aA
aC:
	cZ = base.B2i32(x == y)
	if x == y {
		aW = x
		aX = z
		aY = cZ
		aZ = y
		a0 = s
		a1 = r
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, _consts[43]))
	P = x - y
	E = cZ
	am = gh
	goto aD
aE:
	c0 = gi
	goto aF
aG:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 12) != 0 {
		goto ch
	}
	bJ = am
ci:
	gm = m.G1
	if gm == 0 {
		goto cj
	}
ck:
	Q = bJ
	goto aH
ch:
	m.StepsLeft = b - 1
	gk = Fn7932(m, 16957579, 2)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		g = P
		h = z
		i = E
		j = am
		k = s
		l = r
		n = 12
		goto a
	}
	bJ = gk
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[43])) = bJ
	goto ck
aI:
	c1 = E
	goto aJ
aK:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 13) != 0 {
		goto cl
	}
	db = P
cm:
	bP = db
	goto aL
cl:
	bK = 0
	gr = m.G1
	if gr == 2 {
		goto cn
	}
	an = P
	c2 = bK
	c3 = bK
co:
	gz = m.G1
	if gz == 2 {
		goto cp
	}
	c4 = bK
cq:
	gG = m.G1
	if gG == 0 {
		goto cr
	}
	aT = c2
	aU = c3
cs:
	gI = m.G1
	c6 = 0
	if base.B2i32(gI == c6)|base.B2i32(c4 == c6) != 0 {
		goto ct
	}
	R = aT
cu:
	gL = m.G1
	if gL == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gW = m.G1
	if gW == 1 {
		g = P
		h = z
		i = E
		j = Q
		k = s
		l = r
		n = 13
		goto a
	}
	db = da
	goto cm
cn:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bL)))
	gx = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	an = gw
	c2 = gx
	c3 = gy
	goto co
cw:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = an
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aU
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	da = 0
	goto l
cp:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	c4 = gF
	goto cq
cr:
	c5 = an >> 31
	gH = *(*int32)(unsafe.Add(a, _consts[40]))
	aT = gH
	aU = c5 ^ an - c5
	goto cs
ct:
	bM = 1
	m.StepsLeft = b - 1
	gJ = Fn3245(m, aT, bM, bM)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == bM {
		goto cw
	}
	R = gJ
	goto cu
cv:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN&16384 != 0 {
		goto cx
	}
	gM = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = aU
	c8 = bN
	c9 = 1
cy:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = c9
	if an < 0 {
		goto cz
	}
cA:
	da = R
	goto l
cx:
	c7 = bN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = c7
	c8 = c7
	c9 = aU
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(R))) = c8 & -8193
	goto cA
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bP
	aV = c + 16
	goto aN
aO:
	dd = 1
	m.StepsLeft = b - 1
	gZ = Fn8618(m, 21, Q, dd, aV)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == dd {
		g = aV
		h = z
		i = E
		j = Q
		k = s
		l = r
		n = 14
		goto a
	}
	F = gZ
	goto aP
aQ:
	if F == 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if g2&31 == 4 {
		dn = F
		do = z
		dp = E
		dq = Q
		dr = s
		ds = r
		goto a1
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	goto aR
aS:
	de = 1
	m.StepsLeft = b - 1
	g4 = Fn8618(m, z, 42, de, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == de {
		g = F
		h = z
		i = E
		j = Q
		k = s
		l = r
		n = 15
		goto a
	}
	df = g4
	goto aT
aU:
	dg = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dg
	g7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = g7
	goto aV
aX:
	m.G0 = c + 80
	m.StepsLeft = b
	return bQ
aY:
	m.StepsLeft = b - 1
	Fn4013(m, ao, 16851929)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		g = a2
		h = ao
		i = a3
		j = a4
		k = a5
		l = a6
		n = 16
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	hd = *(*int32)(unsafe.Add(a, _consts[44]))
	bR = hd
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3986(m, bR, 16777966, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		g = bR
		h = do
		i = dp
		j = dq
		k = dr
		l = ds
		n = 17
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dJ, dK, dL, dM, dN, w, dO, dP, dQ, dR, dS, dT, dU, dV, R int32
	var aF, bJ, S, bK, T, U, C, dW, dX, dY, dZ, d0, d1, d2, h, d3 int32
	var d4, aG, z, j, d5, bL, bM, bN, d6, d7, J, d8, bO, D, bP, bQ int32
	var d9, V, W, X, Y, E, aH, aI, ea, Z, eb, ec, ed, ee, ef, aa int32
	var eg, eh, ei, ej, ab, aJ, bR, bS, ek, el, em, en, eo, ep, eq, bT int32
	var er, es, et, aK, aL, eu, bU, ev, ew, bV, ex, ey, ez, eA, eB, eC int32
	var eD, ac, eE, eF, eG, bW, bX, eH, d, eI, bY, bZ, b0, eJ, eK, b1 int32
	var ad, c, ae, aM, eL, b2, eM, aN, aO, b3, b4, f, aP, b5, b6, aQ int32
	var b7, b8, b9, eN, aR, eO, aS, eP, aT, eQ, aU, eR, aV, eS, aW, eT int32
	var aX, eU, eV, aY, ca, aZ, cb, a0, a1, K, a2, a3, a4, eW, cc, eX int32
	var af, cd, eY, ce, cf, eZ, e0, e1, ag, ah, a5, e2, ai, e3, e4, e5 int32
	var e6, e7, F, e8, e9, fa, fb, fc, fd, A, aj, a6, ak, cg, ch, fe int32
	var ff, fg, fh, fi, fj, fk, ci, fl, fm, cj, al, e, fn, ck, cl, fo int32
	var cm, a7, a8, a9, fp, cn, fq, fr, ba, fs, ft, fu, bb, fv, fw, fx int32
	var fy, fz, fA, fB, G, fC, fD, fE, co, fF, cp, bc, bd, be, bf, bg int32
	var fG, cq, L, fH, am, fI, an, fJ, ao, fK, bh, H, cr, cs, ct, cu int32
	var bi, cv, cw, cx, bj, cy, cz, fL, N, ap, fM, fN, cA, cB, cC, bk int32
	var O, fO, cD, fP, cE, cF, cG, bl, bm, bn, i, bo, bp, t, u, fQ int32
	var cH, fR, fS, fT, fU, fV, cI, fW, fX, aq, cJ, fY, fZ, f0, f1, f2 int32
	var f3, f4, cK, f5, f6, bq, f7, cL, f8, f9, cM, ga, gb, gc, gd, ge int32
	var gf, gg, cN, gh, gi, gj, cO, gk, g, cP, gl, x, gm, gn, gp, gq int32
	var gr, gs, gt, gu, ar, gv, as, gw, cQ, at, gx, br, I, cR, cS, cT int32
	var cU, bs, cV, cW, cX, bt, cY, cZ, gy, P, c0, au, gz, gA, gB, bu int32
	var gC, gD, gE, av, gF, gG, c1, gH, bv, gI, gJ, gK, gL, gM, bw, gN int32
	var gO, gP, Q, c2, c3, gQ, gR, gS, gT, gU, gV, gW, c4, gX, c5, gY int32
	var aw, ax, gZ, c6, bx, g0, g1, B, g2, by, c7, g3, c8, c9, g4, g5 int32
	var g6, g7, g8, g9, bz, ha, hb, hc, da, hd, db, dc, bA, he, hf, hg int32
	var hh, k, l, n, o, p, q, r, s, hi, hj, hk, hl, hm, hn, y int32
	var ho, hp, hq, dd int32
	var de, df, dg, hr, ay, dh, di, bB, dj, dk, hs, az, dl, dm, bC, dn int64
	var do, ht, aA, dp, dq, bD, dr, ds, hu, aB, dt, du, bE, dv, dw, hv int64
	var aC, dx, dy, bF, dz, dA, hw, aD, dB, dC, bG, dD, dE, hx, aE, dF int64
	var dG, bH, dH, bI, dI int64
	_, _, _ = gn, gr, hf
	v = 0
	dJ = m.G1
	if dJ == 2 {
		goto n
	}
	R = l0
	aF = v
	bJ = v
	S = v
	bK = v
	T = v
	U = v
	C = v
o:
	dW = m.G1
	if dW == 2 {
		goto p
	}
	h = v
q:
	d3 = m.G1
	if d3 == 0 {
		goto r
	}
	z = bJ
	j = bK
s:
	d5 = m.G1
	bL = 0
	if base.B2i32(d5 == bL)|base.B2i32(h == bL) != 0 {
		goto t
	}
u:
	d7 = m.G1
	if d7 == 0 {
		goto v
	}
	Y = R
	E = aF
	aH = z
	aI = S
w:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	d = U
y:
	eI = m.G1
	if eI == 0 {
		goto z
	}
	ad = Y
	c = aH
	ae = aI
	aM = T
A:
	eL = m.G1
	if eL == 0 {
		goto B
	}
	ag = ad
	ah = E
	a5 = aM
C:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	cp = ag
E:
	bc = cp
	bd = ah
	be = ae
	bf = a5
	bg = C
g:
	fG = m.G1
	if fG == 0 {
		goto F
	}
	i = bc
	bo = bd
	bp = be
	t = bf
	u = bg
G:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	g = bo
I:
	if u == 78 {
		goto J
	}
	cP = t
K:
	gl = m.G1
	if gl != 0 {
		goto L
	}
	x = cP
M:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
O:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	gt = m.G1
	if gt == 0 {
		goto R
	}
	au = c
S:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	bu = au
U:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	av = bu
W:
	gF = m.G1
	gG = m.G1
	if gG != 0 {
		goto X
	}
	c1 = base.B2i32(i+1073741824 < 0)
Y:
	if gF|c1 != 0 {
		goto Z
	}
	dc = 1
	bA = i<<(uint(dc)%32) | dc
aa:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 9) != 0 {
		goto ab
	}
ac:
	hh = m.G1
	if hh == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 32
	dN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = dO
	aF = dP
	bJ = dV
	S = dQ
	bK = dR
	T = dS
	U = dU
	C = dT
	goto o
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = s
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 32
	m.StepsLeft = b
	return 0
p:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	h = d2
	goto q
r:
	d4 = m.G0
	aG = d4 - 16
	m.G0 = aG
	z = aG + 8
	j = aG
	goto s
t:
	bM = 0
	bN = 1
	m.StepsLeft = b - 1
	Fn514(m, z, R, bM, bN)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bN {
		k = R
		l = aF
		n = z
		o = S
		p = T
		q = U
		r = C
		s = bM
		goto a
	}
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if J == 0 {
		goto ae
	}
	bO = 32
	D = int32(*(*uint16)(unsafe.Add(a, uint32(J)+12)))
	switch D {
	case 0, 3:
		V = bO
		W = z
		X = D
		goto f
	case 1, 2:
		bQ = z
		goto af
	default:
	}
	bP = base.B2i32(D == 65533)
	if D == 65533 {
		V = bO
		W = bP
		X = D
		goto f
	}
	bQ = bP
af:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	V = d9*9 + 25
	W = bQ
	X = D
f:
	Y = V
	E = J
	aH = W
	aI = X
	goto w
ae:
	V = 24
	W = z
	X = S
	goto f
x:
	Z = 0
	eb = m.G1
	if eb == 2 {
		goto ag
	}
	ab = Z
	aJ = Y
	bR = Z
	bS = Z
ah:
	ek = m.G1
	if ek == 2 {
		goto ai
	}
	bT = Z
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	aK = bR
	aL = bS
al:
	eu = m.G1
	bU = 0
	if base.B2i32(eu == bU)|base.B2i32(bT == bU) != 0 {
		goto am
	}
	bV = ab
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = 1
	eH = m.G1
	if eH == bX {
		k = Y
		l = E
		n = aH
		o = aI
		p = T
		q = U
		r = C
		s = bX
		goto a
	}
	d = bW
	goto y
ag:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aa)))
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = eg
	aJ = eh
	bR = ej
	bS = ei
	goto ah
ap:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bW = 0
	goto h
ai:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bT = eq
	goto aj
ak:
	es = *(*int32)(unsafe.Add(a, _consts[45]))
	et = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = et
	aL = es
	goto al
am:
	m.StepsLeft = b - 1
	ev = Fn7520(m, aK, ab, aJ, aL)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto ap
	}
	bV = ev
	goto an
ao:
	bW = bV
	goto h
z:
	bY = d + 16
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(E)+12)))
	b0 = bZ + 3
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eJ&32 != 0 {
		goto aq
	}
	b1 = bY
ar:
	ad = b0
	c = b1
	ae = bZ
	aM = base.B2i32(6 < uint32(b0&65535))
	goto A
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(bY)))
	b1 = eK
	goto ar
B:
	if aM == 0 {
		goto as
	}
at:
	if ae < 0 {
		goto au
	}
	aN = c
av:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b3 = 0
	b4 = base.B2i32(aO == b3)
	if b4 == b3 {
		goto aw
	}
	K = aN
	a2 = b4
	a3 = aO
	a4 = C
ax:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(eW)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	eX = base.B2i32(cc != 48)
	if cc != 48 {
		bc = K
		bd = eX
		be = a2
		bf = a3
		bg = a4
		goto g
	}
	af = K - 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 1
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(af+cd))) = uint8(eY)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cf = af - cd
	eZ = base.B2i32(ce == 48)
	if ce == 48 {
		af = cf
		goto ay
	}
	bc = cf
	bd = eZ
	be = a2
	bf = a3
	bg = a4
	goto g
az:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad&65535<<2)+uint32(_consts[46])))
	ag = e1
	ah = e0
	a5 = b2
	goto C
as:
	b2 = int32(base.Ui32(int32(93))>>(uint(ad)%32)) & 1
	if b2 != 0 {
		goto az
	}
	goto at
au:
	eM = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eM)
	aN = c + 1
	goto av
aw:
	f = aN
	aP = E + 16
	b5 = aO
	b6 = 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	b7 = 100000000
	b8 = base.I32_div_u_s(aQ, b7)
	de = base.I64_extend_i32_u(b8)
	df = base.I64_extend_i32_u(aQ)
	b9 = 0
	if base.B2i32(b6 != b9)&base.B2i32(uint32(aQ) < uint32(b7)) == b9 {
		goto aB
	}
	ay = df + de*-100000000
	dh = 10000000
	di = base.I64_div_u_s(ay, dh)
	if uint64(ay) < uint64(dh) {
		goto aC
	}
	aR = f
	bB = di
	dj = ay
aD:
	eO = base.I32_wrap_i64(bB) + 48
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(eO)
	dk = dj + bB*-10000000
	hs = base.I64_div_u_s(dk, int64(1000000))
	aS = aR + 1
	bC = hs
	dn = dk
aE:
	eP = base.I32_wrap_i64(bC) + 48
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(eP)
	do = dn + bC*-1000000
	ht = base.I64_div_u_s(do, int64(100000))
	aT = aS + 1
	bD = ht
	dr = do
aF:
	eQ = base.I32_wrap_i64(bD) + 48
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(eQ)
	ds = dr + bD*-100000
	hu = base.I64_div_u_s(ds, int64(10000))
	aU = aT + 1
	bE = hu
	dv = ds
aG:
	eR = base.I32_wrap_i64(bE) + 48
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(eR)
	dw = dv + bE*-10000
	hv = base.I64_div_u_s(dw, int64(1000))
	aV = aU + 1
	bF = hv
	dz = dw
aH:
	eS = base.I32_wrap_i64(bF) + 48
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eS)
	dA = dz + bF*-1000
	hw = base.I64_div_u_s(dA, int64(100))
	aW = aV + 1
	bG = hw
	dD = dA
aI:
	eT = base.I32_wrap_i64(bG) + 48
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(eT)
	dE = dD + bG*-100
	hx = base.I64_div_u_s(dE, int64(10))
	aX = aW + 1
	bH = hx
	dH = dE
aJ:
	eU = base.I32_wrap_i64(bH) + 48
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(eU)
	aY = aX + 1
	dI = dH + bH*-10
aK:
	ca = base.I32_wrap_i64(dI) + 48
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(ca)
	aZ = aY + 1
	cb = ca
	a0 = 0
aL:
	a1 = b5 - 1
	if a1 != 0 {
		f = aZ
		aP = aP + 4
		b5 = a1
		b6 = a0
		goto aA
	}
	K = aZ
	a2 = cb
	a3 = a1
	a4 = a0
	goto ax
aM:
	bI = aE + dG*-10
	eV = base.B2i32(bI != 0)
	if bI != 0 {
		aY = f
		dI = bI
		goto aK
	}
	aZ = f
	cb = eV
	a0 = 1
	goto aL
aN:
	aE = aD + dC*-100
	dF = 10
	dG = base.I64_div_u_s(aE, dF)
	if uint64(aE) < uint64(dF) {
		goto aM
	}
	aX = f
	bH = dG
	dH = aE
	goto aJ
aO:
	aD = aC + dy*-1000
	dB = 100
	dC = base.I64_div_u_s(aD, dB)
	if uint64(aD) < uint64(dB) {
		goto aN
	}
	aW = f
	bG = dC
	dD = aD
	goto aI
aP:
	aC = aB + du*-10000
	dx = 1000
	dy = base.I64_div_u_s(aC, dx)
	if uint64(aC) < uint64(dx) {
		goto aO
	}
	aV = f
	bF = dy
	dz = aC
	goto aH
aQ:
	aB = aA + dq*-100000
	dt = 10000
	du = base.I64_div_u_s(aB, dt)
	if uint64(aB) < uint64(dt) {
		goto aP
	}
	aU = f
	bE = du
	dv = aB
	goto aG
aR:
	aA = az + dm*-1000000
	dp = 100000
	dq = base.I64_div_u_s(aA, dp)
	if uint64(aA) < uint64(dp) {
		goto aQ
	}
	aT = f
	bD = dq
	dr = aA
	goto aF
aC:
	az = ay + di*-10000000
	dl = 1000000
	dm = base.I64_div_u_s(az, dl)
	if uint64(az) < uint64(dl) {
		goto aR
	}
	aS = f
	bC = dm
	dn = az
	goto aE
aB:
	eN = b8 + 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eN)
	dg = df + de*-100000000
	hr = base.I64_div_u_s(dg, int64(10000000))
	aR = f + 1
	bB = hr
	dj = dg
	goto aD
D:
	ai = 0
	e3 = m.G1
	if e3 == 2 {
		goto aS
	}
	A = c
	aj = ah
	a6 = ag
	ak = ai
	cg = ai
	ch = ai
aT:
	fe = m.G1
	if fe == 2 {
		goto aU
	}
	ci = ai
aV:
	fl = m.G1
	if fl == 0 {
		goto aW
	}
	al = cg
	e = ch
aX:
	fn = m.G1
	if fn == 0 {
		goto aY
	}
	a8 = aj
	a9 = al
aZ:
	fp = m.G1
	cn = 0
	if base.B2i32(fp == cn)|base.B2i32(ci == cn) != 0 {
		goto a0
	}
	ba = a9
a1:
	fs = m.G1
	if fs == 0 {
		goto a2
	}
a3:
	bb = ba
i:
	fv = m.G1
	if fv == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fF = m.G1
	if fF == 1 {
		k = ag
		l = ah
		n = c
		o = ae
		p = a5
		q = d
		r = C
		s = 2
		goto a
	}
	cp = co
	goto E
aS:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 24
	e7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	e9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(F)+20))
	A = e8
	aj = e9
	a6 = fa
	ak = fb
	cg = fd
	ch = fc
	goto aT
a5:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a9
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	co = 0
	goto j
aU:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	ci = fk
	goto aV
aW:
	fm = m.G0
	cj = fm - 32
	m.G0 = cj
	al = base.B2i32(A == 0)
	e = cj
	goto aX
aY:
	if al == 0 {
		goto a6
	}
	cl = al
a7:
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	fo = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4148
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	if A != 0 {
		goto a8
	}
	a7 = cm
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7
	a8 = e + 4
	a9 = cl
	goto aZ
a6:
	ck = -1
	if aj <= 0 {
		bb = ck
		goto i
	}
	cl = ck
	goto a7
a8:
	a7 = aj - 1
	goto a9
a0:
	m.StepsLeft = b - 1
	fq = Fn7436(m, a8, a6, ak)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto a5
	}
	ba = fq
	goto a1
a2:
	if A == 0 {
		bb = ba
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(fu)
	goto a3
a4:
	m.G0 = e + 32
	co = bb
	goto j
F:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == 45 {
		goto ba
	}
	cA = 3
	cB = cq
bb:
	cC = 0
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if O == cC {
		bm = cC
		bn = bk
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	cD = fO * 9
	fP = base.B2i32(99999999 < uint32(O))
	if 99999999 < uint32(O) {
		bm = cD
		bn = fP
		goto k
	}
	cE = cD
	cF = 100000000
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = cE - 1
	bl = base.I32_div_u_s(cF, int32(10))
	if uint32(O) < uint32(bl) {
		cE = cG
		cF = bl
		goto bc
	}
	bm = cG
	bn = bl
k:
	i = bm
	bo = bn
	bp = O
	t = cA
	u = cB
	goto G
ba:
	L = c + 1
	if L&3 == 0 {
		H = L
		goto b
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fH == 0 {
		goto bd
	}
	am = c + 2
	if am&3 == 0 {
		H = am
		goto b
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fI == 0 {
		N = am
		goto c
	}
	dd = 3
	an = c + dd
	if an&dd == 0 {
		H = an
		goto b
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fJ == 0 {
		N = an
		goto c
	}
	ao = c + 4
	if ao&3 == 0 {
		H = ao
		goto b
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fK == 0 {
		N = ao
		goto c
	}
	bh = c + 5
	if bh&3 != 0 {
		N = bh
		goto c
	}
	H = bh
b:
	cr = H - 5
	cs = H - 4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 4
	cu = cr + ct
	bi = cs + ct
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = -2139062144
	if (16843008-cv|cv)&cw == cw {
		cr = cu
		cs = bi
		goto be
	}
	cx = cu
	bj = bi
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 1
	cz = cx + cy
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if fL != 0 {
		cx = cz
		bj = bj + cy
		goto bf
	}
	N = cz
c:
	ap = N - L
bg:
	if ap != 0 {
		goto bh
	}
bi:
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+c))) = uint8(fM)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cA = -1
	cB = fN
	goto bb
bd:
	ap = 0
	goto bg
bh:
	base.MemoryCopy(m, c, L, ap)
	goto bi
H:
	cH = 0
	fR = m.G1
	if fR == 2 {
		goto bj
	}
	aq = 4
	cJ = cH
bk:
	fY = m.G1
	if fY == 2 {
		goto bl
	}
	cK = cH
bm:
	f5 = m.G1
	if f5 == 0 {
		goto bn
	}
	bq = cJ
bo:
	f7 = m.G1
	cL = 0
	if base.B2i32(f7 == cL)|base.B2i32(cK == cL) != 0 {
		goto bp
	}
	cM = aq
bq:
	ga = m.G1
	if ga == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gk = m.G1
	if gk == 1 {
		k = i
		l = bo
		n = c
		o = bp
		p = t
		q = d
		r = u
		s = 3
		goto a
	}
	g = cO
	goto I
bj:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 8
	fV = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cI)))
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aq = fW
	cJ = fX
	goto bk
bs:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aq
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bq
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cO = 0
	goto l
bl:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cK = f4
	goto bm
bn:
	f6 = *(*int32)(unsafe.Add(a, _consts[12]))
	bq = f6
	goto bo
bp:
	m.StepsLeft = b - 1
	f8 = Fn3056(m, bq, aq)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bs
	}
	cM = f8
	goto bq
br:
	cO = cM
	goto l
J:
	cP = 1
	goto K
L:
	x = bp
	goto M
N:
	m.StepsLeft = b - 1
	gn = Fn3070(m, g, x)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		k = i
		l = g
		n = c
		o = x
		p = t
		q = d
		r = u
		s = 4
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	gr = Fn3070(m, g, d)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		k = i
		l = g
		n = c
		o = x
		p = t
		q = d
		r = u
		s = 5
		goto a
	}
	goto Q
R:
	if c&3 == 0 {
		I = c
		goto d
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gu == 0 {
		goto bt
	}
	ar = c + 1
	if ar&3 == 0 {
		I = ar
		goto d
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if gv == 0 {
		P = ar
		goto e
	}
	as = c + 2
	if as&3 == 0 {
		I = as
		goto d
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if gw == 0 {
		P = as
		goto e
	}
	cQ = 3
	at = c + cQ
	if at&cQ == 0 {
		I = at
		goto d
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gx == 0 {
		P = at
		goto e
	}
	br = c + 4
	if br&3 != 0 {
		P = br
		goto e
	}
	I = br
d:
	cR = I - 5
	cS = I - 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 4
	cU = cR + cT
	bs = cS + cT
	cV = *(*int32)(unsafe.Add(a, uint32(bs)))
	cW = -2139062144
	if (16843008-cV|cV)&cW == cW {
		cR = cU
		cS = bs
		goto bu
	}
	cX = cU
	bt = bs
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 1
	cZ = cX + cY
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if gy != 0 {
		cX = cZ
		bt = bt + cY
		goto bv
	}
	P = cZ
e:
	c0 = P - c
bw:
	au = c0
	goto S
bt:
	c0 = 0
	goto bw
T:
	m.StepsLeft = b - 1
	gA = Fn7521(m, d, au)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = i
		l = g
		n = au
		o = x
		p = t
		q = d
		r = u
		s = 6
		goto a
	}
	bu = gA
	goto U
V:
	m.StepsLeft = b - 1
	gD = Fn3070(m, g, 21)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		k = i
		l = g
		n = bu
		o = x
		p = t
		q = d
		r = u
		s = 7
		goto a
	}
	av = gD
	goto W
X:
	c1 = av
	goto Y
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 8) != 0 {
		goto bx
	}
	db = i
by:
	bA = db
	goto aa
bx:
	bv = 0
	gI = m.G1
	if gI == 2 {
		goto bz
	}
	Q = i
	c2 = bv
	c3 = bv
bA:
	gQ = m.G1
	if gQ == 2 {
		goto bB
	}
	c4 = bv
bC:
	gX = m.G1
	if gX == 0 {
		goto bD
	}
	aw = c2
	ax = c3
bE:
	gZ = m.G1
	c6 = 0
	if base.B2i32(gZ == c6)|base.B2i32(c4 == c6) != 0 {
		goto bF
	}
	B = aw
bG:
	g2 = m.G1
	if g2 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hd = m.G1
	if hd == 1 {
		k = i
		l = g
		n = av
		o = x
		p = t
		q = d
		r = u
		s = 8
		goto a
	}
	db = da
	goto by
bz:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	gO = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	Q = gN
	c2 = gO
	c3 = gP
	goto bA
bI:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = ax
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	da = 0
	goto m
bB:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	c4 = gW
	goto bC
bD:
	c5 = Q >> 31
	gY = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = gY
	ax = c5 ^ Q - c5
	goto bE
bF:
	bx = 1
	m.StepsLeft = b - 1
	g0 = Fn3245(m, aw, bx, bx)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == bx {
		goto bI
	}
	B = g0
	goto bG
bH:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if by&16384 != 0 {
		goto bJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = ax
	c8 = by
	c9 = 1
bK:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = c9
	if Q < 0 {
		goto bL
	}
bM:
	da = B
	goto m
bJ:
	c7 = by&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = c7
	c8 = c7
	c9 = ax
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(B))) = c8 & -8193
	goto bM
ab:
	m.StepsLeft = b - 1
	hf = Fn3070(m, g, bA)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		k = bA
		l = g
		n = av
		o = x
		p = t
		q = d
		r = u
		s = 9
		goto a
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j
	m.G0 = j + 16
	m.StepsLeft = b
	return g
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, c, o, g, G int32
	var H, am, an, ao, ap, aq, ar, as, h, at, au, I, i, j, av, aw int32
	var ax, ay, az, aA, J, K, aB, k, D, p, E, aC, L, aD, aE, l int32
	var d, N, aF, aG, q, aH, aI, O, aJ, r, aK, aL, s, t, aM, aN int32
	var P, aO, aP, aQ, aR, aS, Q, aT, aU, u, R, aV, aW, aX, aY, aZ int32
	var a0, a1, S, a2, a3, v, a4, T, F, a5, a6, e, a7, U, a8, V int32
	var a9, ba, bb, bc, bd, be, W, bf, bg, bh, X, bi, Y, Z, w, bj int32
	var bk, bl, aa, ab, bm, x, y, z, A, B, bn, bo, bp, bq, br, bs int32
	var n, bt, bu, bv int32
	C = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	c = l0
	o = l1
	g = l2
	G = C
	H = C
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	h = C
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	i = G
	j = H
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	D = c
	p = o
	E = g
l:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(h == L) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	l = D
	d = p
	N = E
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	q = N
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	r = q
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	s = l
	t = i
v:
	aM = m.G1
	if aM|t != 0 {
		goto w
	}
	Z = 1
	w = d<<(uint(Z)%32) | Z
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	aa = w
z:
	ab = aa
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ah
	o = al
	g = ai
	G = aj
	H = ak
	goto f
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto h
i:
	au = m.G0
	I = au - 16
	m.G0 = I
	i = base.B2i32(o != -1)
	j = I
	goto j
k:
	if i != 0 {
		l = c
		d = o
		N = g
		goto p
	}
	aw = base.B2i32(g == 0)
	if g == 0 {
		ab = 2
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = ay
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	D = k
	p = ax
	E = aw
	goto l
c:
	switch c {
	case 0:
		K = 18723716
		goto C
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if c&1 != 0 {
		goto F
	}
	J = 18725212
G:
	K = J
C:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	k = aB
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aA
	goto b
D:
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	k = az
	goto b
F:
	J = 18723644
	goto G
m:
	m.StepsLeft = b - 1
	Fn3986(m, p, 16957313, j)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		x = D
		y = p
		z = E
		A = i
		B = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	q = aG
	goto r
s:
	m.StepsLeft = b - 1
	aI = Fn505(m, q)
	a = m.M
	b = m.StepsLeft
	O = 1
	aJ = m.G1
	if aJ == O {
		x = l
		y = d
		z = q
		A = i
		B = O
		goto a
	}
	r = aI
	goto t
u:
	aL = *(*int32)(unsafe.Add(a, uint32(l+16)))
	s = aL
	t = base.B2i32(1073741823 < uint32(d))
	goto v
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	Y = d
I:
	w = Y
	goto x
H:
	P = 0
	aO = m.G1
	if aO == 2 {
		goto J
	}
	u = d
	R = P
K:
	aV = m.G1
	if aV == 2 {
		goto L
	}
	S = P
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	v = R
O:
	a4 = m.G1
	T = 0
	if base.B2i32(a4 == T)|base.B2i32(S == T) != 0 {
		goto P
	}
	e = v
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		x = s
		y = d
		z = r
		A = t
		B = 2
		goto a
	}
	Y = X
	goto I
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	u = aT
	R = aU
	goto K
S:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	X = 0
	goto d
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = a1
	goto M
N:
	a3 = *(*int32)(unsafe.Add(a, _consts[40]))
	v = a3
	goto O
P:
	F = 1
	m.StepsLeft = b - 1
	a5 = Fn3245(m, v, F, F)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == F {
		goto S
	}
	e = a5
	goto Q
R:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&16384 != 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = u
	V = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = V
	X = e
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = U&-16744449 | 32768
	V = u
	goto U
y:
	m.StepsLeft = b - 1
	bk = Fn518(m, r, s, w)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		x = s
		y = w
		z = r
		A = t
		B = 3
		goto a
	}
	aa = bk
	goto z
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return ab
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c5, c6, c7, c8, c9, A, da, db, dc, dd, de, df, i, c, f int32
	var h, bB, bC, dg, dh, di, dj, dk, dl, dm, l, dn, bD, bE, bF, ak int32
	var do, dp, bG, bH, bI, g, dq, dr, bJ, bK, bL, ds, dt, aZ, du, al int32
	var dv, a0, dw, dx, dy, dz, dA, P, dB, dC, dD, dE, dF, am, an, Q int32
	var bM, bN, dG, dH, dI, dJ, dK, dL, dM, R, dN, dO, bO, S, T, dP int32
	var dQ, dR, bP, a1, ao, a2, dS, bQ, dT, dU, U, n, bR, dV, dW, ap int32
	var dX, dY, bS, dZ, aq, d0, d1, ar, as, d2, d3, d4, d5, bT, bU, at int32
	var d6, d7, d8, bV, bW, d9, au, av, aw, ax, ay, ea, eb, ec, ed, ee int32
	var ef, V, eg, eh, ei, bX, bY, ej, a3, ek, o, el, bZ, em, en, W int32
	var b0, a4, b1, b2, B, p, q, eo, az, a5, a6, ep, eq, er, b3, d int32
	var r, s, es, et, b4, b5, X, a7, Y, eu, aA, a8, a9, ev, ew, ex int32
	var b6, ey, b7, ez, b8, aB, ba, bb, aC, eA, C, Z, aa, ab, eB, eC int32
	var eD, bc, b9, ca, cb, eE, eF, bd, eG, eH, eI, eJ, eK, eL, cc, eM int32
	var eN, t, j, eO, eP, eQ, eR, eS, eT, eU, u, eV, eW, cd, eX, ce int32
	var be, eY, eZ, e0, e1, e2, bf, e3, e4, e5, aD, aE, ac, e6, e7, e8 int32
	var e9, fa, fb, fc, k, fd, cf, bg, fe, ff, aF, fg, fh, cg, fi, e int32
	var fj, fk, ad, fl, ch, fm, fn, fo, ci, D, fp, fq, bh, fr, cj, ck int32
	var aG, fs, ft, fu, aH, fv, ae, bi, fw, fx, fy, af, fz, fA, bj, fB int32
	var fC, fD, bk, fE, cl, cm, cn, fF, fG, fH, co, aI, fI, v, w, x int32
	var y, fJ, fK, fL, fM, fN, fO, bl, fP, fQ, fR, cp, fS, bm, fT, z int32
	var fU, cq, ag, aJ, fV, cr, bn, fW, cs, ct, aK, fX, aL, fY, fZ, f0 int32
	var f1, f2, aM, f3, f4, f5, f6, bo, cu, cv, cw, f7, f8, f9, ga, gb int32
	var gc, gd, bp, ge, gf, bq, gg, aN, aO, br, aP, gh, cx, gi, gj, aQ int32
	var gk, gl, cy, cz, gm, gn, cA, gp, cB, cC, gq, cD, cE, gr, gs, gt int32
	var gu, gv, gw, aR, gx, gy, gz, cF, cG, gA, cH, aS, gB, cI, gC, gD int32
	var gE, gF, gG, cJ, gH, gI, ah, cK, gJ, gK, gL, gM, gN, gO, gP, cL int32
	var gQ, gR, bs, gS, cM, gT, gU, cN, gV, gW, gX, gY, gZ, g0, g1, cO int32
	var g2, g3, g4, cP, g5, aT, g6, g7, g8, g9, ha, hb, hc, hd, aU, he int32
	var hf, hg, hh, hi, hj, hk, hl, cQ, hm, hn, cR, ho, hp, hq, hr, hs int32
	var ht, cS, hu, hv, hw, hx, hy, cT, hz, aV, hA, cU, hB, hC, hD, hE int32
	var hF, bt, hG, hH, hI, bu, bv, cV, hJ, hK, hL, hM, hN, hO, hP, bw int32
	var hQ, hR, ai, hS, aW, aX, hT, cW, hU, hV, cX, hW, aY, hX, bx, hY int32
	var hZ, cY, h0, cZ, c0, h1, h2, h3, h4, h5, h6, by, h7, h8, h9, c1 int32
	var ia, bz, ib, ic, id, ie, ig, ih, ii, ij, bA, ik, il, im, in, io int32
	var ip, iq, ir, c2, is, it, iu, iv, iw, ix, iy, c3, iz, iA, iB, iC int32
	var iD, iE, iF, E, F, G, iG, iH, iI, iJ, iK, iL, c4, iM, iN, iO int32
	var iP, iQ, H, I, J, K, L, N, iR, iS, iT, iU, iV, iW, O, iX int32
	var iY, iZ int32
	aj = 0
	c5 = m.G1
	if c5 == 2 {
		goto t
	}
	i = l0
	c = l1
	f = l2
	h = l3
	bB = aj
	bC = aj
u:
	dg = m.G1
	if dg == 2 {
		goto v
	}
	l = aj
w:
	dn = m.G1
	if dn == 0 {
		goto x
	}
	bF = bB
	ak = bC
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	g = bF
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
C:
	dr = m.G1
	bJ = 0
	if base.B2i32(dr == bJ)|base.B2i32(l == bJ) != 0 {
		goto D
	}
	aZ = c
E:
	du = m.G1
	if du == 0 {
		d = aZ
		r = f
		s = g
		goto g
	}
	al = aZ
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	a3 = al
H:
	ek = m.G1
	if ek == 0 {
		d = a3
		r = f
		s = g
		goto g
	}
	o = a3
I:
	el = m.G1
	if el == 0 {
		goto J
	}
	b1 = f
	b2 = g
K:
	B = o
	p = b1
	q = b2
d:
	eo = m.G1
	if eo == 0 {
		goto L
	}
	az = B
	a5 = p
	a6 = q
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
	b3 = az
O:
	d = b3
	r = a5
	s = a6
g:
	es = m.G1
	if es == 0 {
		goto P
	}
	X = r
	a7 = h
	Y = s
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	a9 = a7
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
U:
	ex = m.G1
	if ex == 0 {
		goto V
	}
	b6 = a9
W:
	ey = m.G1
	if ey != 0 {
		goto X
	}
	b7 = d + 20
	if Y&1 != 0 {
		aB = d
		ba = X
		bb = Y
		aC = b7
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = ez
Y:
	aB = d
	ba = X
	bb = Y
	aC = b8
j:
	eA = m.G1
	if eA == 0 {
		goto Z
	}
	C = aB
	Z = ba
	aa = aC
	ab = bb
h:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 4) != 0 {
		goto aa
	}
ab:
	eD = m.G1
	if eD == 0 {
		goto ac
	}
	bc = C
	b9 = Z
	ca = aa
	cb = ab
ad:
	eE = m.G1
	if eE == 0 {
		goto ae
	}
	bd = i
af:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 5) != 0 {
		goto ag
	}
ah:
	iQ = m.G1
	if iQ == 0 {
		goto ai
	}
	m.StepsLeft = b
	return
t:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 24
	c9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+16))
	de = *(*int32)(unsafe.Add(a, uint32(A)+20))
	df = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = da
	c = df
	f = db
	h = dc
	bB = dd
	bC = de
	goto u
b:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = N
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(O))) = H
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = ak
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 24
	m.StepsLeft = b
	return
v:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	l = dm
	goto w
x:
	bD = 0
	bE = base.B2i32(c == bD)
	bF = bE
	ak = bE | base.B2i32(c&3 != bD)
	goto y
z:
	if ak == 0 {
		goto aj
	}
	bG = base.I32_rotl(c, int32(31))
	if uint32(bG) <= 5 {
		goto ak
	}
al:
	bI = c&1 | 20
am:
	g = bI - 4
	goto A
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = dp & 31
	goto am
ak:
	bH = int32(1) << (uint(bG) % 32) & 43
	if bH != 0 {
		B = c
		p = f
		q = bH
		goto d
	}
	goto al
B:
	switch g {
	case 0:
	default:
		B = c
		p = f
		q = g
		goto d
	case 6, 17:
		az = c
		a5 = f
		a6 = g
		goto M
	case 8:
		o = c
		goto I
	case 11:
		al = c
		goto F
	}
	goto C
D:
	bK = 0
	bL = 1
	m.StepsLeft = b - 1
	ds = Fn507(m, c, bK, bL)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bL {
		H = i
		I = c
		J = f
		K = h
		L = g
		N = bK
		goto b
	}
	aZ = ds
	goto E
G:
	a0 = 0
	dw = m.G1
	if dw == 2 {
		goto an
	}
	am = al
	an = f
	Q = 1
	bM = a0
	bN = a0
ao:
	dG = m.G1
	if dG == 2 {
		goto ap
	}
	R = a0
aq:
	dN = m.G1
	if dN == 0 {
		goto ar
	}
	S = bM
	T = bN
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	a1 = am
	ao = an
	a2 = Q
au:
	dS = m.G1
	bQ = 0
	if base.B2i32(dS == bQ)|base.B2i32(R == bQ) != 0 {
		goto av
	}
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	U = a1
	n = ao
	bR = a2
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	ap = bR
aA:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(R == 1) != 0 {
		goto aB
	}
	aq = ap
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	ar = U
	as = S
aE:
	d2 = m.G1
	if d2|as != 0 {
		goto aF
	}
	bU = 1
	at = n<<(uint(bU)%32) | bU
aG:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(R == 3) != 0 {
		goto aH
	}
	bV = at
aI:
	bW = bV
aJ:
	d9 = m.G1
	if d9 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bY = 1
	ej = m.G1
	if ej == bY {
		H = i
		I = al
		J = f
		K = h
		L = g
		N = bY
		goto b
	}
	a3 = bX
	goto H
an:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	dC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	am = dB
	an = dF
	Q = dC
	bM = dD
	bN = dE
	goto ao
e:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ay
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = T
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	bX = 0
	goto k
ap:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	R = dM
	goto aq
ar:
	dO = m.G0
	bO = dO - 16
	m.G0 = bO
	S = base.B2i32(an != -1)
	T = bO
	goto as
at:
	if S != 0 {
		U = am
		n = an
		bR = Q
		goto ay
	}
	dQ = base.B2i32(Q == 0)
	if Q == 0 {
		bW = 2
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	bP = Fn188(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	a1 = bP
	ao = dR
	a2 = dQ
	goto au
av:
	m.StepsLeft = b - 1
	Fn3986(m, ao, 16957313, T)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		au = a1
		av = ao
		aw = a2
		ax = S
		ay = 0
		goto e
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	dW = Fn3486(m, U)
	a = m.M
	b = m.StepsLeft
	ap = dW
	goto aA
aB:
	m.StepsLeft = b - 1
	dY = Fn505(m, ap)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dZ = m.G1
	if dZ == bS {
		au = U
		av = n
		aw = ap
		ax = S
		ay = bS
		goto e
	}
	aq = dY
	goto aC
aD:
	m.StepsLeft = b - 1
	d1 = Fn3487(m, U)
	a = m.M
	b = m.StepsLeft
	ar = d1
	as = base.B2i32(1073741823 < uint32(n))
	goto aE
aF:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(R == 2) != 0 {
		goto aL
	}
	bT = n
aM:
	at = bT
	goto aG
aL:
	m.StepsLeft = b - 1
	d4 = Fn3261(m, n)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		au = ar
		av = n
		aw = aq
		ax = as
		ay = 2
		goto e
	}
	bT = d4
	goto aM
aH:
	m.StepsLeft = b - 1
	d7 = Fn518(m, aq, ar, at)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		au = ar
		av = at
		aw = aq
		ax = as
		ay = 3
		goto e
	}
	bV = d7
	goto aI
aK:
	m.G0 = T + 16
	bX = bW
	goto k
J:
	if ak != 0 {
		B = o
		p = f
		q = g
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	em = base.B2i32(bZ&31 != 12)
	if bZ&31 != 12 {
		B = o
		p = em
		q = g
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)+16))
	W = en & -2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = base.B2i32(W == 17211488)
	if W == 17211488 {
		d = o
		r = b0
		s = W
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if a4 != 0 {
		W = a4
		goto aN
	}
	b1 = b0
	b2 = a4
	goto K
L:
	if h != 0 {
		bc = B
		b9 = p
		ca = h
		cb = q
		goto ad
	}
	aB = 2
	ba = p
	bb = q
	aC = 0
	goto j
N:
	m.StepsLeft = b - 1
	eq = Fn505(m, az)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		H = i
		I = az
		J = a5
		K = h
		L = a6
		N = 2
		goto b
	}
	b3 = eq
	goto O
P:
	if d == 0 {
		C = d
		Z = r
		aa = h
		ab = s
		goto h
	}
	if d&3 != 0 {
		C = d
		Z = r
		aa = h
		ab = s
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if et&31 != 12 {
		C = d
		Z = r
		aa = h
		ab = s
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = b4 & -2
	X = b5
	a7 = b5
	Y = b4
	goto Q
R:
	aA = a7
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 17211488 {
		b6 = aA
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if a8 != 0 {
		aA = a8
		goto aO
	}
	a9 = a8
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, X, 17211488)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		H = i
		I = d
		J = X
		K = a9
		L = Y
		N = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b8 = b6
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b
	return
aa:
	m.StepsLeft = b - 1
	Fn4013(m, C, 16851929)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		H = i
		I = C
		J = Z
		K = aa
		L = ab
		N = 4
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eF = *(*int32)(unsafe.Add(a, _consts[33]))
	bd = eF
	goto af
ag:
	eH = m.G1
	if eH == 2 {
		goto aP
	}
	t = bc
	j = bd
aQ:
	eO = m.G1
	if eO == 2 {
		goto aR
	}
	u = aj
aS:
	eV = m.G1
	eW = m.G1
	if eW != 0 {
		goto aT
	}
	cd = t
aU:
	if t&3|(eV|base.B2i32(cd == 0)) != 0 {
		goto aV
	}
	z = t
aW:
	fU = m.G1
	if fU == 0 {
		goto aX
	}
	aK = z
aY:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(u == 1) != 0 {
		goto aZ
	}
	cH = aK
a0:
	aS = cH
a1:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(u == 2) != 0 {
		goto a2
	}
	aT = aS
a3:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(u == 3) != 0 {
		goto a4
	}
	aV = aT
a5:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(u == 4) != 0 {
		goto a6
	}
	bz = j
a7:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(u == 5) != 0 {
		goto a8
	}
a9:
	iF = m.G1
	if iF == 0 {
		goto ba
	}
bb:
	iP = m.G1
	if iP == 1 {
		H = bd
		I = bc
		J = b9
		K = ca
		L = cb
		N = 5
		goto b
	}
	goto ah
aP:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(cc)))
	eN = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	t = eN
	j = eM
	goto aQ
c:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = G
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = F
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = E
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	goto bb
aR:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	u = eU
	goto aS
aT:
	cd = 1
	goto aU
aV:
	eX = m.G1
	ce = 0
	if base.B2i32(eX == ce)|base.B2i32(u == ce) != 0 {
		goto bc
	}
	bm = t
bd:
	fT = m.G1
	if fT == 0 {
		aS = bm
		goto a1
	}
	z = bm
	goto aW
bc:
	be = 0
	eY = m.G1
	if eY == 2 {
		goto be
	}
	aD = t
	aE = be
	ac = be
bf:
	e6 = m.G1
	if e6 == 2 {
		goto bg
	}
	k = be
bh:
	fd = m.G1
	cf = 0
	if base.B2i32(fd == cf)|base.B2i32(k == cf) != 0 {
		goto bi
	}
	aF = aD
bj:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 1) != 0 {
		goto bk
	}
	e = aF
bl:
	fj = m.G1
	if fj == 0 {
		goto bm
	}
	ad = aE
bn:
	fl = m.G1
	if ad != 0 {
		goto bo
	}
	ch = 1
bp:
	if ch != 0 {
		goto bq
	}
	D = ad
br:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
	bh = ac
bt:
	fr = m.G1
	if fr|bh == 0 {
		goto bu
	}
	aG = bh
bv:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(k == 3) != 0 {
		goto bw
	}
	aH = D
bx:
	fv = m.G1
	if fv == 0 {
		goto by
	}
	ae = aH
	bi = aG
bz:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(k == 4) != 0 {
		goto bA
	}
	af = bi
bB:
	fz = m.G1
	if fz == 0 {
		goto bC
	}
	bj = ae
bD:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(k == 5) != 0 {
		goto bE
	}
	bk = bj
bF:
	fE = m.G1
	if bk != 0 {
		goto bG
	}
	cl = 1
bH:
	if cl == 0 {
		aI = e
		goto i
	}
	cm = bk
	cn = af
bI:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(k == 6) != 0 {
		goto bJ
	}
	co = e
bK:
	aI = co
i:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fS = m.G1
	if fS == 1 {
		E = t
		F = j
		G = 0
		goto c
	}
	bm = cp
	goto bd
be:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aD = e3
	aE = e5
	ac = e4
	goto bf
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = y
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = v
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = x
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	cp = 0
	goto l
bg:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	k = fc
	goto bh
bi:
	bg = 0
	m.StepsLeft = b - 1
	fe = Fn8705(m, aD, 2865, bg, bg)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		v = aD
		w = aE
		x = ac
		y = bg
		goto a
	}
	aF = fe
	goto bj
bk:
	m.StepsLeft = b - 1
	fh = Fn7579(m, aF)
	a = m.M
	b = m.StepsLeft
	cg = 1
	fi = m.G1
	if fi == cg {
		v = aF
		w = aE
		x = ac
		y = cg
		goto a
	}
	e = fh
	goto bl
bm:
	m.StepsLeft = b - 1
	fk = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	ad = fk
	goto bn
bo:
	ch = fl
	goto bp
bq:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 2) != 0 {
		goto bM
	}
	ci = ad
bN:
	D = ci
	goto br
bM:
	m.StepsLeft = b - 1
	fn = Fn3610(m)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		v = e
		w = ad
		x = ac
		y = 2
		goto a
	}
	ci = fn
	goto bN
bs:
	fq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bh = base.B2i32(fq != 1)
	goto bt
bu:
	m.StepsLeft = b - 1
	cj = Fn3558(m, D)
	a = m.M
	b = m.StepsLeft
	ck = base.B2i32(cj == 0)
	if cj == 0 {
		ae = D
		bi = ck
		goto bz
	}
	aG = ck
	goto bv
bw:
	m.StepsLeft = b - 1
	ft = Fn7535(m, e)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		v = e
		w = D
		x = aG
		y = 3
		goto a
	}
	aH = ft
	goto bx
by:
	if aH == 0 {
		cm = aH
		cn = aG
		goto bI
	}
	aI = e
	goto i
bA:
	m.StepsLeft = b - 1
	fx = Fn3563(m, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		v = e
		w = ae
		x = bi
		y = 4
		goto a
	}
	af = fx
	goto bB
bC:
	fA = base.B2i32(ae == af)
	if ae == af {
		aI = e
		goto i
	}
	bj = fA
	goto bD
bE:
	m.StepsLeft = b - 1
	fC = Fn7535(m, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		v = e
		w = bj
		x = af
		y = 5
		goto a
	}
	bk = fC
	goto bF
bG:
	cl = fE
	goto bH
bJ:
	m.StepsLeft = b - 1
	fG = Fn7652(m, e)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		v = e
		w = cm
		x = cn
		y = 6
		goto a
	}
	co = fG
	goto bK
bL:
	cp = aI
	goto l
aX:
	if z == 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	ag = z + 4
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aJ == 0 {
		goto bO
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if fV&8220 != 0 {
		goto bP
	}
	cs = aJ
bQ:
	ct = cs
bR:
	aK = ct
	goto aY
m:
	switch z {
	case 0:
		ag = 18723716
		goto f
	default:
	case 2:
		goto bS
	case 6:
		goto bT
	}
	if z&1 != 0 {
		goto bU
	}
	cq = 18725212
bV:
	ag = cq
	goto f
bT:
	ag = 18723712
	goto f
bS:
	ag = 18723708
	goto f
bU:
	cq = 18723644
	goto bV
bO:
	ct = 0
	goto bR
bP:
	cr = aJ
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if fW&8220 != 0 {
		cr = bn
		goto bW
	}
	cs = bn
	goto bQ
aZ:
	aL = 0
	fY = m.G1
	if fY == 2 {
		goto bX
	}
	bo = aK
	cu = aL
	cv = aL
	cw = aL
bY:
	f7 = m.G1
	if f7 == 2 {
		goto bZ
	}
	bp = aL
b0:
	ge = m.G1
	if ge == 0 {
		goto b1
	}
	aN = bo
	aO = cu
	br = cv
	aP = cw
b2:
	gh = m.G1
	cx = 0
	if base.B2i32(gh == cx)|base.B2i32(bp == cx) != 0 {
		goto b3
	}
	aQ = aN
b4:
	gk = m.G1
	gl = m.G1
	if gl != 0 {
		goto b5
	}
	cy = base.B2i32(aQ == 2)
b6:
	if cy != 0 {
		goto b7
	}
	cz = 1
b8:
	if cz != 0 {
		goto b9
	}
	cC = aO
ca:
	gq = m.G1
	if gq == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cG = 1
	gA = m.G1
	if gA == cG {
		E = aK
		F = j
		G = cG
		goto c
	}
	cH = cF
	goto a0
bX:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	bo = f3
	cu = f6
	cv = f4
	cw = f5
	goto bY
o:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cE
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cD
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	cF = 0
	goto n
bZ:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bp = gd
	goto b0
b1:
	gf = m.G0
	bq = gf - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	gg = Fn6049(m, bo)
	a = m.M
	b = m.StepsLeft
	aN = gg
	aO = 2
	br = bq
	aP = bq + 15
	goto b2
b3:
	m.StepsLeft = b - 1
	gi = Fn8423(m, aN, aP, 4637)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cD = aN
		cE = 0
		goto o
	}
	aQ = gi
	goto b4
b5:
	cy = aP
	goto b6
b7:
	cz = gk
	goto b8
b9:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(bp == 1) != 0 {
		goto cc
	}
	cB = aO
cd:
	cC = cB
	goto ca
cc:
	m.StepsLeft = b - 1
	gn = Fn7553(m, aQ)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gp = m.G1
	if gp == cA {
		cD = aQ
		cE = cA
		goto o
	}
	cB = gn
	goto cd
cb:
	m.G0 = br + 16
	cF = cC
	goto n
a2:
	cI = 0
	gC = m.G1
	if gC == 2 {
		goto ce
	}
	ah = aS
	cK = cI
cf:
	gJ = m.G1
	if gJ == 2 {
		goto cg
	}
	cL = cI
ch:
	gQ = m.G1
	if gQ == 0 {
		goto ci
	}
	bs = cK
cj:
	gS = m.G1
	cM = 0
	if base.B2i32(gS == cM)|base.B2i32(cL == cM) != 0 {
		goto ck
	}
	cN = ah
cl:
	gV = m.G1
	if gV == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = m.G1
	if g5 == 1 {
		E = aS
		F = j
		G = 2
		goto c
	}
	aT = cP
	goto a3
ce:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gI = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ah = gH
	cK = gI
	goto cf
cn:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ah
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bs
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 8
	cP = 0
	goto p
cg:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cL = gP
	goto ch
ci:
	m.StepsLeft = b - 1
	gR = Fn6050(m, ah)
	a = m.M
	b = m.StepsLeft
	bs = gR
	goto cj
ck:
	m.StepsLeft = b - 1
	gT = Fn7550(m, bs, ah)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto cn
	}
	cN = gT
	goto cl
cm:
	cP = cN
	goto p
a4:
	g7 = m.G1
	if g7 == 2 {
		goto co
	}
	aU = aT
cp:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto cq
	}
	cQ = 0
cr:
	if base.B2i32(he == 0)|base.B2i32(cQ == 0) != 0 {
		goto cs
	}
	cR = aU
ct:
	ho = m.G1
	if ho == 0 {
		cT = cR
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hz = m.G1
	if hz == 1 {
		E = aT
		F = j
		G = 3
		goto c
	}
	aV = cT
	goto a5
co:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	aU = hd
	goto cp
cu:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + cS
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = aU
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + cS
	cT = 0
	goto q
cq:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	cQ = hl
	goto cr
cs:
	m.StepsLeft = b - 1
	hm = Fn7558(m, aU, 16851871, 33)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto cu
	}
	cR = hm
	goto ct
a6:
	cU = 0
	hB = m.G1
	if hB == 2 {
		goto cv
	}
	bu = j
	bv = aV
	cV = cU
cw:
	hJ = m.G1
	if hJ == 2 {
		goto cx
	}
	bw = cU
cy:
	hQ = m.G1
	if hQ == 0 {
		goto cz
	}
	aW = bv
	aX = cV
cA:
	hT = m.G1
	cW = 0
	if base.B2i32(hT == cW)|base.B2i32(bw == cW) != 0 {
		goto cB
	}
	cX = aW
cC:
	hW = m.G1
	if hW != 0 {
		goto cD
	}
	aY = aX + 8
cE:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bw == 1) != 0 {
		goto cF
	}
	cY = aY
cG:
	h0 = m.G1
	if h0 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ia = m.G1
	if ia == 1 {
		E = aV
		F = j
		G = 4
		goto c
	}
	bz = c1
	goto a7
cv:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bt)))
	hH = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = hG
	bv = hI
	cV = hH
	goto cw
s:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = c0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aX
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 12
	c1 = 0
	goto r
cx:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	bw = hP
	goto cy
cz:
	hR = m.G0
	ai = hR - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bv
	hS = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = hS
	aW = ai + 8
	aX = ai
	goto cA
cB:
	m.StepsLeft = b - 1
	hU = Fn7599(m, aW)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		cZ = aW
		c0 = 0
		goto s
	}
	cX = hU
	goto cC
cD:
	aY = cX
	goto cE
cF:
	bx = 1
	m.StepsLeft = b - 1
	hY = Fn6080(m, bx, aY, bu)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == bx {
		cZ = aY
		c0 = bx
		goto s
	}
	cY = hY
	goto cG
cH:
	m.G0 = aX + 16
	c1 = cY
	goto r
a8:
	ic = m.G1
	if ic == 2 {
		goto cI
	}
	bA = bz
cJ:
	ik = m.G1
	il = m.G1
	if il == 2 {
		goto cK
	}
	c2 = 0
cL:
	if base.B2i32(ik == 0)|base.B2i32(c2 == 0) != 0 {
		goto cM
	}
cN:
	it = m.G1
	if it == 0 {
		goto cO
	}
cP:
	iE = m.G1
	if iE == 1 {
		E = aV
		F = bz
		G = 5
		goto c
	}
	goto a9
cI:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	bA = ij
	goto cJ
cQ:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + c3
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = bA
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + c3
	goto cP
cK:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	c2 = ir
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4127(m, bA, 6, 10)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, hY, hZ, h0, h1, h2, D, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, U, v, bq, e9, fa, E, x, A, s, q, id, ie, ig, ih, ii int32
	var ij, ik, d, il, im, fb, br, c, in, bs, F, io, fc, fd, ip, iq int32
	var c4, ir, ac, is, it, iu, fe, iv, aA, iw, ix, iy, c5, iz, ad, ff int32
	var iA, iB, aB, iC, fg, iD, fh, iE, iF, c6, iG, bt, iH, fi, iI, iJ int32
	var iK, iL, iM, bu, iN, iO, iP, iQ, c7, c8, c9, fj, iR, iS, iT, iU int32
	var iV, iW, iX, da, iY, iZ, ae, bv, bw, V, i0, fk, i1, i2, i3, i4 int32
	var db, i5, dc, i6, i7, fl, i8, fm, fn, i9, ja, jb, jc, jd, je, bx int32
	var jf, jg, jh, fo, ji, dd, jj, af, ag, fp, jk, ah, jl, jm, jn, jo int32
	var fq, w, jp, jq, by, jr, fr, js, jt, de, ju, jv, bz, df, jw, fs int32
	var r, aC, aD, L, jx, ft, jy, jz, fu, fv, dg, e, jA, jB, fw, dh int32
	var fx, jC, jD, jE, bA, aE, bB, jF, fy, jG, jH, jI, jJ, jK, di, jL int32
	var jM, jN, bC, bD, fz, jO, jP, jQ, jR, jS, jT, jU, fA, jV, jW, fB int32
	var aF, jX, fC, jY, jZ, dj, j0, j1, j2, j3, fD, j4, j5, fE, dk, j6 int32
	var j7, j8, j9, ka, kb, dl, kc, kd, ke, fF, kf, bE, kg, bF, kh, ki int32
	var fG, dm, fH, kj, kk, kl, bG, aG, km, dn, kn, ko, kp, kq, kr, aH int32
	var ks, kt, ku, kv, kw, G, aI, O, fI, ai, kx, ky, kz, kA, kB, kC int32
	var kD, aJ, kE, aK, kF, kG, do, dp, kH, fJ, kI, kJ, aj, kK, fK, kL int32
	var P, aL, kM, kN, kO, fL, kP, kQ, fM, kR, dq, kS, kT, bH, kU, kV int32
	var kW, fN, fO, kX, aM, bI, bJ, kY, kZ, k0, bK, bL, bM, bN, k1, k2 int32
	var k3, k4, k5, k6, aN, k7, k8, k9, bO, la, dr, lb, W, bP, lc, fP int32
	var fQ, ds, ld, le, lf, lg, lh, li, lj, lk, bQ, ll, lm, ln, lo, lp int32
	var lq, lr, ls, fR, fS, lt, lu, fT, lv, lw, lx, ly, lz, lA, fU, lB int32
	var lC, lD, lE, lF, fV, lG, fW, dt, ak, du, lH, aO, aP, dv, al, dw int32
	var bR, lI, fX, bS, fY, fZ, dx, f0, f1, lJ, f2, f3, dy, lK, dz, f4 int32
	var dA, dB, f5, lL, bT, aQ, f6, f7, bU, f8, bV, f9, ga, dC, aR, aS int32
	var dD, am, dE, bW, lM, gb, bX, gc, gd, dF, ge, gf, lN, gg, gh, dG int32
	var lO, dH, gi, dI, dJ, gj, lP, bY, aT, gk, gl, bZ, gm, b0, gn, gp int32
	var dK, gq, gr, dL, gs, gt, b1, dM, gu, gv, gw, gx, gy, dN, aU, t int32
	var lQ, lR, b2, lS, aV, lT, lU, lV, lW, lX, aW, lY, lZ, l3, l4, l5 int32
	var an, gz, dO, gA, ao, l6, l7, l8, l9, ma, mb, mc, aX, md, me, gB int32
	var gC, b3, X, mf, gD, mg, mh, y, mi, ap, mj, mk, gE, gF, dP, aY int32
	var aZ, ml, b4, dQ, dR, mm, gG, mn, mo, gH, mp, mq, dS, mr, gI, ms int32
	var dT, gJ, gK, mt, mu, mv, b5, b6, b7, mw, mx, my, b8, b9, ca, cb int32
	var cc, mz, mA, mB, mC, mD, mE, a0, mF, mG, mH, gL, mI, H, mJ, gM int32
	var gN, mK, gO, gP, dU, cd, Y, mL, a1, gQ, dV, dW, dX, mM, mN, mO int32
	var gR, gS, mP, gT, mQ, Z, gU, mR, mS, dY, ce, mT, gV, gW, mU, cf int32
	var a2, u, a3, mV, a4, mW, mX, mY, mZ, m0, a5, m1, m2, m3, m4, m5 int32
	var aq, gX, dZ, gY, ar, m6, m7, m8, m9, na, nb, nc, a6, nd, ne, gZ int32
	var g0, cg, aa, nf, g1, ng, nh, z, ni, as, nj, nk, g2, g3, d0, a7 int32
	var a8, nl, ch, d1, d2, nm, g4, nn, no, g5, np, nq, d3, nr, g6, ns int32
	var d4, g7, g8, nt, nu, nv, ci, cj, ck, nw, nx, ny, cl, cm, cn, co int32
	var cp, nz, nA, nB, nC, nD, nE, a9, nF, nG, nH, g9, nI, C, nJ, nK int32
	var ha, hb, d5, Q, B, I, nL, cq, d6, d7, nM, nN, nO, hc, nP, hd int32
	var nQ, at, nR, ba, nS, nT, nU, cr, he, hf, hg, d8, hh, hi, nV, hj int32
	var cs, d9, hk, ea, eb, nW, ec, ed, ee, ef, hl, bb, hm, ct, cu, cv int32
	var nX, hn, eg, ho, nY, nZ, n0, cw, bc, eh, bd, ab, n1, hp, n2, n3 int32
	var n4, n5, n6, ei, n7, n8, n9, cx, cy, hq, oa, ob, oc, od, oe, of int32
	var og, hr, oh, oi, hs, be, oj, ht, ok, ol, ej, om, on, oo, op, hu int32
	var oq, or, hv, ek, os, ot, ou, ov, ow, ox, el, oy, oz, oA, hw, oB int32
	var au, oC, cz, oD, oE, hx, em, hy, oF, oG, oH, cA, bf, oI, en, oJ int32
	var oK, oL, oM, oN, bg, oO, oP, oQ, oR, oS, J, bh, R, hz, av, oT int32
	var oU, oV, oW, oX, oY, oZ, bi, o0, bj, o1, o2, eo, ep, o3, hA, o4 int32
	var o5, aw, o6, hB, o7, S, bk, o8, o9, pa, hC, pb, pc, hD, pd, eq int32
	var pe, pf, cB, pg, ph, pi, hE, hF, pj, bl, cC, cD, pk, pl, pm, cE int32
	var cF, cG, cH, pn, po, pp, pq, pr, ps, bm, pt, pu, pv, cI, pw, er int32
	var px, es, et, py, eu, pz, pA, pB, pC, pD, ev, pE, pF, pG, cJ, hG int32
	var hH, pH, pI, pJ, pK, pL, pM, pN, cK, pO, pP, ew, T, cL, pQ, hI int32
	var pR, pS, ax, pT, pU, cM, pV, pW, cN, cO, pX, hJ, pY, pZ, bn, ay int32
	var p0, p1, cP, p2, p3, p4, ex, ey, p5, ez, eA, eB, eC, p6, p7, p8 int32
	var p9, qa, qb, eD, qc, qd, qe, hK, qf, hL, hM, eE, bo, qg, hN, cQ int32
	var az, qh, qi, hO, hP, eF, hQ, hR, eG, hS, cR, eH, eI, qj, qk, ql int32
	var hT, hU, eJ, eK, qm, cS, qn, qo, qp, hV, eL, eM, cT, eN, eO, eP int32
	var eQ, eR, eS, qq, hW, eT, eU, eV, eW, eX, eY, eZ, e0, qr, qs, cU int32
	var qt, qu, qv, cV, cW, bp, cX, cY, cZ, c0, c1, c2, qw, qx, qy, e1 int32
	var c3, e2, e3, e4, e5, e6, e7, e8, qz, qA, qB, f, g, h, i, j int32
	var k, l, n, o, p, qC, qD, qE, qF, qG, qH, K, qI, qJ, qK int32
	var hX, qL int64
	_, _ = kN, o9
	N = 0
	hY = m.G1
	if hY == 2 {
		goto K
	}
	U = l0
	v = l1
	bq = l2
	e9 = N
	fa = N
	E = N
	x = N
	A = N
	s = N
	q = N
L:
	id = m.G1
	if id == 2 {
		goto M
	}
	d = N
N:
	il = m.G1
	if il == 0 {
		goto O
	}
	br = e9
	c = fa
P:
	in = m.G1
	if in == 0 {
		goto Q
	}
	bs = bq
	F = br
R:
	io = m.G1
	fc = 0
	if base.B2i32(io == fc)|base.B2i32(d == fc) != 0 {
		goto S
	}
	c4 = bs
T:
	ir = m.G1
	if ir != 0 {
		goto U
	}
	ac = base.B2i32(c4 == 0)
V:
	is = m.G1
	if is == 0 {
		goto W
	}
X:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 1) != 0 {
		goto Y
	}
	aA = U
Z:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 2) != 0 {
		goto aa
	}
	c5 = ac
ab:
	iz = m.G1
	if iz == 0 {
		eL = aA
		eM = v
		cT = c5
		eN = F
		eO = E
		eP = x
		eQ = A
		eR = s
		eS = q
		goto t
	}
	ad = aA
	ff = c5
ac:
	iA = m.G1
	if iA == 0 {
		goto ad
	}
	aB = ff
ae:
	iC = m.G1
	if aB != 0 {
		goto af
	}
	fg = 1
ag:
	if fg != 0 {
		goto ah
	}
	bt = aB
ai:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 4) != 0 {
		goto aj
	}
	dd = bt
ak:
	jj = m.G1
	if jj == 0 {
		eL = ad
		eM = v
		cT = dd
		eN = F
		eO = E
		eP = x
		eQ = A
		eR = s
		eS = q
		goto t
	}
	af = ad
	ag = dd
	fp = F
al:
	jk = m.G1
	if jk != 0 {
		goto am
	}
	ah = base.B2i32(ag&1 == 0)
an:
	jl = m.G1
	if ah|jl != 0 {
		goto ao
	}
	w = ag >> 1
ap:
	jp = m.G1
	if jp == 0 {
		goto aq
	}
	by = ag
ar:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 6) != 0 {
		goto as
	}
at:
	jt = m.G1
	if jt == 0 {
		goto au
	}
	r = af
	aC = by
	aD = ah
	L = A
av:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
ax:
	jz = m.G1
	if jz == 0 {
		goto ay
	}
	dg = v
	e = x
az:
	jA = m.G1
	if jA == 0 {
		goto aA
	}
	bA = dg
	aE = aC
	bB = aD
aB:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 8) != 0 {
		goto aC
	}
	bE = bA
aD:
	kg = m.G1
	if kg != 0 {
		goto aE
	}
	bF = base.B2i32(bE != 2)
aF:
	kh = m.G1
	if kh == 0 {
		goto aG
	}
	bG = bE
	aG = bF
aH:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 9) != 0 {
		goto aI
	}
	dr = bG
aJ:
	lb = m.G1
	if lb == 0 {
		dt = dr
		ak = aE
		du = aG
		goto u
	}
	W = dr
	bP = aG
aK:
	lc = m.G1
	if lc == 0 {
		goto aL
	}
	ds = aE
aM:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	fW = ds
aO:
	dt = W
	ak = fW
	du = bP
u:
	lH = m.G1
	if lH == 0 {
		goto aP
	}
	gv = dt
	gw = du
	gx = w
aQ:
	gy = gv
	dN = ak
	aU = gw
	t = gx
aR:
	lQ = m.G1
	if lQ == 0 {
		goto aS
	}
	b2 = gy
aT:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(d == 11) != 0 {
		goto aU
	}
	H = dN
aV:
	mJ = m.G1
	if mJ == 0 {
		goto aW
	}
	dU = b2
	cd = aU
	Y = s
aX:
	mL = m.G1
	if mL == 0 {
		goto aY
	}
	dW = dU
	dX = L
aZ:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 12) != 0 {
		goto a0
	}
a1:
	mO = m.G1
	if mO == 0 {
		goto a2
	}
	gR = dW
	gS = dX
a3:
	mP = m.G1
	if mP == 0 {
		goto a4
	}
	cf = gR
	a2 = H
	u = cd
	a3 = gS
a5:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	C = cf
a7:
	nJ = m.G1
	if nJ == 0 {
		goto a8
	}
	d5 = a2
	Q = a3
	B = Y
	I = q
a9:
	nL = m.G1
	if nL == 0 {
		goto ba
	}
	d7 = d5
bb:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(d == 14) != 0 {
		goto bc
	}
bd:
	nO = m.G1
	if nO == 0 {
		goto be
	}
	hc = d7
bf:
	nP = m.G1
	if nP == 0 {
		goto bg
	}
	ba = hc
bh:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(d == 15) != 0 {
		goto bi
	}
bj:
	nU = m.G1
	if nU == 0 {
		goto bk
	}
	cw = r
	bc = C
	eh = ba
	bd = e
	ab = Q
bl:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(d == 16) != 0 {
		goto bm
	}
	au = eh
bn:
	oC = m.G1
	if oC != 0 {
		goto bo
	}
	cz = base.B2i32(au != 2)
bp:
	oD = m.G1
	if oD == 0 {
		goto bq
	}
	cA = cz
	bf = bc
br:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(d == 17) != 0 {
		goto bs
	}
	er = cA
bt:
	px = m.G1
	if px == 0 {
		hM = er
		eE = bf
		bo = 3
		goto bu
	}
	es = er
	et = bf
bv:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(d == 18) != 0 {
		goto bw
	}
	hL = bd
bx:
	hM = es
	eE = et
	bo = hL
bu:
	qg = m.G1
	if qg == 0 {
		goto by
	}
	cQ = hM
	az = au
bz:
	qh = m.G1
	if qh == 0 {
		goto bA
	}
	cR = cQ
	eH = eE
	eI = az
bB:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(d == 19) != 0 {
		goto bC
	}
	hT = cR
bD:
	hU = hT
	eJ = eH
	eK = eI
bE:
	qm = m.G1
	if qm == 0 {
		goto bF
	}
	cS = hU
bG:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 20) != 0 {
		goto bH
	}
	hV = eK
bI:
	eL = cS
	eM = eJ
	cT = hV
	eN = u
	eO = t
	eP = bo
	eQ = ab
	eR = B
	eS = I
t:
	qq = m.G1
	if qq == 0 {
		goto bJ
	}
	hW = eL
	eT = eM
	eU = cT
	eV = eN
	eW = eO
	eX = eP
	eY = eQ
	eZ = eR
	e0 = eS
bK:
	qr = m.G1
	if qr == 0 {
		goto bL
	}
	cU = hW
bM:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(d == 21) != 0 {
		goto bN
	}
bO:
	qv = m.G1
	if qv == 0 {
		goto bP
	}
	cV = cU
	cW = eT
	bp = eU
	cX = eV
	cY = eW
	cZ = eX
	c0 = eY
	c1 = eZ
	c2 = e0
v:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(d == 22) != 0 {
		goto bQ
	}
bR:
	qy = m.G1
	if qy == 0 {
		goto bS
	}
	e1 = cV
	c3 = cW
	e2 = bp
	e3 = cX
	e4 = cY
	e5 = cZ
	e6 = c0
	e7 = c1
	e8 = c2
w:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(d == 23) != 0 {
		goto bT
	}
bU:
	qB = m.G1
	if qB == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 40
	h2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(D)))
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(D)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = h3
	v = ic
	bq = h4
	e9 = h5
	fa = h6
	E = h7
	x = h8
	A = h9
	s = ia
	q = ib
	goto L
a:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = p
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = o
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 40
	m.StepsLeft = b
	return 0
M:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	d = ik
	goto N
O:
	im = m.G0
	fb = im + -64
	m.G0 = fb
	br = base.B2i32(bq != 2)
	c = fb
	goto P
Q:
	if br != 0 {
		af = U
		ag = bq
		fp = br
		goto al
	}
	bs = c + 56
	F = c + 48
	goto R
S:
	fd = 0
	m.StepsLeft = b - 1
	ip = Fn523(m, U, v, bs, F, fd)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		f = U
		g = v
		h = bs
		i = F
		j = E
		k = x
		l = A
		n = s
		o = q
		p = fd
		goto a
	}
	c4 = ip
	goto T
U:
	ac = c4
	goto V
W:
	if ac != 0 {
		ad = U
		ff = ac
		goto ac
	}
	hX = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hX
	*(*int64)(unsafe.Add(a, uint32(c))) = hX
	goto X
Y:
	m.StepsLeft = b - 1
	iu = Fn511(m, c)
	a = m.M
	b = m.StepsLeft
	fe = 1
	iv = m.G1
	if iv == fe {
		f = U
		g = v
		h = ac
		i = F
		j = E
		k = x
		l = A
		n = s
		o = q
		p = fe
		goto a
	}
	aA = iu
	goto Z
aa:
	m.StepsLeft = b - 1
	ix = Fn468(m, aA)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = aA
		g = v
		h = ac
		i = F
		j = E
		k = x
		l = A
		n = s
		o = q
		p = 2
		goto a
	}
	c5 = ix
	goto ab
ad:
	iB = *(*int32)(unsafe.Add(a, _consts[48]))
	aB = iB
	goto ae
af:
	fg = iC
	goto ag
ah:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 3) != 0 {
		goto bW
	}
	c6 = aB
bX:
	iG = m.G1
	if iG == 0 {
		goto bY
	}
bZ:
	bt = c6
	goto ai
bW:
	fh = 3
	m.StepsLeft = b - 1
	iE = Fn7932(m, 16783926, fh)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = ad
		g = v
		h = aB
		i = F
		j = E
		k = x
		l = A
		n = s
		o = q
		p = fh
		goto a
	}
	c6 = iE
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[48])) = c6
	goto bZ
aj:
	fi = 0
	iI = m.G1
	if iI == 2 {
		goto b0
	}
	c7 = ad
	c8 = v
	c9 = bt
	fj = fi
b1:
	iR = m.G1
	if iR == 2 {
		goto b2
	}
	da = fi
b3:
	iY = m.G1
	if iY == 0 {
		goto b4
	}
	bv = c7
	bw = c8
	V = fj
b5:
	i0 = m.G1
	fk = 0
	if base.B2i32(i0 == fk)|base.B2i32(da == fk) != 0 {
		goto b6
	}
b7:
	i2 = m.G1
	if i2 == 0 {
		goto b8
	}
	db = bv
b9:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(da == 1) != 0 {
		goto ca
	}
	fl = bw
cb:
	i8 = m.G1
	if i8 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ji = m.G1
	if ji == 1 {
		f = ad
		g = v
		h = bt
		i = F
		j = E
		k = x
		l = A
		n = s
		o = q
		p = 4
		goto a
	}
	dd = fo
	goto ak
b0:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bu)))
	iO = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	c7 = iN
	c8 = iO
	c9 = iP
	fj = iQ
	goto b1
y:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = fn
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fm
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = V
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	fo = 0
	goto x
b2:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	da = iX
	goto b3
b4:
	iZ = m.G0
	ae = iZ - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c7
	bv = ae + 12
	bw = ae + 8
	V = ae
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5876(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		fm = bv
		fn = 0
		goto y
	}
	goto b7
b8:
	i3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	db = i4
	goto b9
ca:
	dc = 1
	m.StepsLeft = b - 1
	i6 = Fn8618(m, db, c9, dc, V)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == dc {
		fm = db
		fn = dc
		goto y
	}
	fl = i6
	goto cb
cc:
	m.G0 = V + 16
	fo = fl
	goto x
am:
	ah = fp
	goto an
ao:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(d == 5) != 0 {
		goto cd
	}
	fq = E
ce:
	w = fq
	goto ap
cd:
	m.StepsLeft = b - 1
	jn = Fn5894(m, ag)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		f = af
		g = v
		h = ag
		i = ah
		j = E
		k = x
		l = A
		n = s
		o = q
		p = 5
		goto a
	}
	fq = jn
	goto ce
aq:
	jq = base.B2i32(w < 0)
	if w < 0 {
		hW = af
		eT = v
		eU = jq
		eV = ah
		eW = w
		eX = x
		eY = A
		eZ = s
		e0 = q
		goto bK
	}
	by = c + 56
	goto ar
as:
	fr = 1
	m.StepsLeft = b - 1
	Fn514(m, by, af, 0, fr)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == fr {
		f = af
		g = v
		h = by
		i = ah
		j = w
		k = x
		l = A
		n = s
		o = q
		p = 6
		goto a
	}
	goto at
au:
	de = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = de
	ju = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ju
	if w == 0 {
		goto cf
	}
	bz = w
cg:
	df = 32
	jw = base.B2i32(uint32(df) < uint32(bz))
	if uint32(df) < uint32(bz) {
		goto ch
	}
	fs = df
ci:
	r = de
	aC = fs
	aD = c + 56
	L = jw
	goto av
cf:
	jv = *(*int32)(unsafe.Add(a, uint32(de)+4))
	bz = jv * 9
	goto cg
ch:
	fs = bz
	goto ci
aw:
	ft = 1
	m.StepsLeft = b - 1
	Fn514(m, aD, v, aC, ft)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == ft {
		f = r
		g = v
		h = aC
		i = aD
		j = w
		k = x
		l = L
		n = s
		o = q
		p = 7
		goto a
	}
	goto ax
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fv
	dg = fv
	e = fu
	goto az
aA:
	if w != 0 {
		gy = dg
		dN = aC
		aU = aD
		t = w
		goto aR
	}
	jB = m.G0
	fw = 16
	dh = jB - fw
	m.G0 = dh
	fx = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = fx
	jC = *(*int32)(unsafe.Add(a, uint32(fx+28)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC+8)))
	m.G0 = dh + fw
	jE = *(*int32)(unsafe.Add(a, _consts[49]))
	bA = jD
	aE = 0
	bB = jE
	goto aB
aC:
	fy = 0
	jG = m.G1
	if jG == 2 {
		goto cj
	}
	bC = bA
	bD = bB
	fz = fy
ck:
	jO = m.G1
	if jO == 2 {
		goto cl
	}
	fA = fy
cm:
	jV = m.G1
	if jV == 0 {
		goto cn
	}
	aF = fz
co:
	jX = m.G1
	fC = 0
	if base.B2i32(jX == fC)|base.B2i32(fA == fC) != 0 {
		goto cp
	}
	dj = bC
cq:
	j0 = m.G1
	if j0 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kf = m.G1
	if kf == 1 {
		f = r
		g = bA
		h = aE
		i = bB
		j = w
		k = e
		l = L
		n = s
		o = q
		p = 8
		goto a
	}
	bE = fF
	goto aD
cj:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 12
	jK = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(di)))
	jM = *(*int32)(unsafe.Add(a, uint32(di)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(di)+8))
	bC = jL
	bD = jM
	fz = jN
	goto ck
cs:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = 0
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bC
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = aF
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	fF = 0
	goto z
cl:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	fA = jU
	goto cm
cn:
	jW = m.G0
	fB = jW - 16
	m.G0 = fB
	aF = fB
	goto co
cp:
	m.StepsLeft = b - 1
	jY = Fn4014(m, bC, 18088032)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto cs
	}
	dj = jY
	goto cq
cr:
	if bD == 3249 {
		goto ct
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(dj+24)))
	fD = *(*int32)(unsafe.Add(a, uint32(j3+48)))
	if fD == 0 {
		dk = 2
		goto A
	}
	m.StepsLeft = b - 1
	j4 = Fn7967(m, fD, bD, aF+12)
	a = m.M
	b = m.StepsLeft
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if j4 != 0 {
		goto cu
	}
	fE = 2
cv:
	dk = fE
A:
	m.G0 = aF + 16
	fF = dk
	goto z
ct:
	j1 = *(*int32)(unsafe.Add(a, uint32(dj+24)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1+52)))
	dk = j2
	goto A
cu:
	fE = j5
	goto cv
aE:
	bF = bB
	goto aF
aG:
	if bF != 0 {
		W = bE
		bP = bF
		goto aK
	}
	ki = m.G0
	fG = 16
	dm = ki - fG
	m.G0 = dm
	fH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = fH
	kj = *(*int32)(unsafe.Add(a, uint32(fH+28)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj+8)))
	m.G0 = dm + fG
	kl = *(*int32)(unsafe.Add(a, _consts[49]))
	bG = kk
	aG = kl
	goto aH
aI:
	dn = 0
	kn = m.G1
	if kn == 2 {
		goto cw
	}
	G = bG
	aI = aG
	O = 1
	fI = dn
	ai = dn
cx:
	kx = m.G1
	if kx == 2 {
		goto cy
	}
	aJ = dn
cz:
	kE = m.G1
	if kE != 0 {
		goto cA
	}
	aK = base.B2i32(G == 0)
cB:
	kF = m.G1
	if kF == 0 {
		goto cC
	}
	dp = aK
cD:
	kH = m.G1
	fJ = 0
	if base.B2i32(kH == fJ)|base.B2i32(aJ == fJ) != 0 {
		goto cE
	}
	aj = dp
cF:
	kK = m.G1
	if kK == 0 {
		goto cG
	}
	P = G
	aL = ai
cH:
	kM = m.G1
	if kM|aL == 0 {
		goto cI
	}
	kO = m.G1
	if P != 0 {
		goto cJ
	}
	fL = 1
cK:
	if fL != 0 {
		goto cL
	}
	bH = P
cM:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(aJ == 2) != 0 {
		goto cN
	}
	fN = bH
cO:
	fO = fN
cP:
	kX = m.G1
	if kX == 0 {
		goto cQ
	}
	aM = fO
	bI = aj
	bJ = aL
j:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(aJ == 3) != 0 {
		goto cR
	}
cS:
	k0 = m.G1
	if k0 == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	la = m.G1
	if la == 1 {
		f = r
		g = bG
		h = aE
		i = aG
		j = w
		k = e
		l = L
		n = s
		o = q
		p = 9
		goto a
	}
	dr = bO
	goto aJ
cw:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 20
	kr = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(aH)))
	kt = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	G = ks
	aI = kw
	O = kt
	fI = ku
	ai = kv
	goto cx
c:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = bN
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = bM
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 20
	bO = 0
	goto b
cy:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	aJ = kD
	goto cz
cA:
	aK = fI
	goto cB
cC:
	if aK != 0 {
		aM = G
		bI = aK
		bJ = ai
		goto j
	}
	if G&3 != 0 {
		aM = G
		bI = aK
		bJ = ai
		goto j
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	do = kG & 8
	if do != 0 {
		aM = G
		bI = do
		bJ = ai
		goto j
	}
	dp = do
	goto cD
cE:
	m.StepsLeft = b - 1
	kI = Fn4014(m, G, 18088032)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		bK = G
		bL = dp
		bM = ai
		bN = 0
		goto c
	}
	aj = kI
	goto cF
cG:
	fK = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	if aI != 3249 {
		kL = *(*int32)(unsafe.Add(a, uint32(fK+48)))
		P = kL
		aL = base.B2i32(O != 2)
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(fK+52))) = O
	bO = O
	goto b
cI:
	if P == 0 {
		fO = P
		goto cP
	}
	m.StepsLeft = b - 1
	kN = Fn7970(m, P, aI)
	a = m.M
	b = m.StepsLeft
	bO = O
	goto b
cJ:
	fL = kO
	goto cK
cL:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(aJ == 1) != 0 {
		goto cU
	}
	dq = P
cV:
	kS = m.G1
	if kS == 0 {
		goto cW
	}
cX:
	bH = dq
	goto cM
cU:
	m.StepsLeft = b - 1
	kQ = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	fM = 1
	kR = m.G1
	if kR == fM {
		bK = P
		bL = aj
		bM = aL
		bN = fM
		goto c
	}
	dq = kQ
	goto cV
cW:
	kT = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	*(*int32)(unsafe.Add(a, uint32(kT+48))) = dq
	goto cX
cN:
	m.StepsLeft = b - 1
	kV = Fn7968(m, bH, aI, O)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		bK = bH
		bL = aj
		bM = aL
		bN = 2
		goto c
	}
	fN = kV
	goto cO
cQ:
	bO = O
	goto b
cR:
	m.StepsLeft = b - 1
	Fn4095(m, aM)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		bK = aM
		bL = bI
		bM = bJ
		bN = 3
		goto c
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fP = 0
	fQ = base.B2i32(W&1 == fP)
	if fQ != fP {
		ds = fQ
		goto aM
	}
	dt = W
	ak = W >> 1
	du = bP
	goto u
aN:
	le = m.G1
	if le == 2 {
		goto cY
	}
	bQ = W
cZ:
	ll = m.G1
	lm = m.G1
	if lm == 2 {
		goto c0
	}
	fR = 0
c1:
	if base.B2i32(ll == 0)|base.B2i32(fR == 0) != 0 {
		goto c2
	}
	fT = bQ
c3:
	lv = m.G1
	if lv == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lG = m.G1
	if lG == 1 {
		f = r
		g = W
		h = ds
		i = bP
		j = w
		k = e
		l = L
		n = s
		o = q
		p = 10
		goto a
	}
	fW = fV
	goto aO
cY:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	bQ = lk
	goto cZ
c5:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = fS
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	fU = 4
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + fU
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = bQ
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + fU
	fV = 0
	goto B
c0:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	fR = ls
	goto c1
c2:
	fS = 0
	m.StepsLeft = b - 1
	lt = Fn5919(m, bQ, fS)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		goto c5
	}
	fT = lt
	goto c3
c4:
	fV = fT
	goto B
aP:
	aO = c + 56
	aP = 0
	if aO|aP == aP {
		goto k
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	if base.B2i32(uint32(dv) <= 3)&base.B2i32(dv != 2) != 0 {
		goto d
	}
	switch dv - 65533 {
	case 0, 2:
		goto d
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 0 < al {
		goto c6
	}
	if al == 0 {
		goto d
	}
	bS = al
c7:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if fZ != 0 {
		goto c8
	}
	f2 = fY
c9:
	f3 = bS - 1
	dy = *(*int32)(unsafe.Add(a, uint32(r+16+f3<<2)))
	lK = base.I32_rem_u_s(dy, int32(10))
	if dy == 0 {
		bT = aP
		goto l
	}
	if lK != 0 {
		bT = aP
		goto l
	}
	dz = dy
	f4 = aP
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = f4 + 1
	dB = 10
	f5 = base.I32_div_u_s(dz, dB)
	lL = base.I32_rem_u_s(f5, dB)
	if uint32(dz) < uint32(dB) {
		bT = dA
		goto l
	}
	if lL == 0 {
		dz = f5
		f4 = dA
		goto da
	}
	bT = dA
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f6 = 9
	if aQ != 0 {
		goto db
	}
	f7 = f6
dc:
	if aQ < 0 {
		goto dd
	}
	bU = f7
de:
	if aO != 0 {
		goto df
	}
k:
	aR = c + 32
	aS = 0
	if aR|aS == aS {
		goto m
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if base.B2i32(uint32(dD) <= 3)&base.B2i32(dD != 2) != 0 {
		goto e
	}
	switch dD - 65533 {
	case 0, 2:
		goto e
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < am {
		goto dg
	}
	if am == 0 {
		goto e
	}
	bX = am
dh:
	gc = 0
	gd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gd != 0 {
		goto di
	}
	gg = gc
dj:
	gh = bX - 1
	dG = *(*int32)(unsafe.Add(a, uint32(e+16+gh<<2)))
	lO = base.I32_rem_u_s(dG, int32(10))
	if dG == 0 {
		bY = aS
		goto n
	}
	if lO != 0 {
		bY = aS
		goto n
	}
	dH = dG
	gi = aS
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = gi + 1
	dJ = 10
	gj = base.I32_div_u_s(dH, dJ)
	lP = base.I32_rem_u_s(gj, dJ)
	if uint32(dH) < uint32(dJ) {
		bY = dI
		goto n
	}
	if lP == 0 {
		dH = gj
		gi = dI
		goto dk
	}
	bY = dI
n:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gk = 9
	if aT != 0 {
		goto dl
	}
	gl = gk
dm:
	if aT < 0 {
		goto dn
	}
	bZ = gl
do:
	if aR != 0 {
		goto dp
	}
m:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if gr < gq {
		goto dq
	}
	dL = gr
dr:
	gs = 16
	if gs < dL {
		goto ds
	}
	gt = gs
dt:
	b1 = gt + 16
	if ak < b1 {
		goto du
	}
	dM = b1
dv:
	if ak != 0 {
		goto dw
	}
	gu = b1
dx:
	gv = b1
	gw = dM
	gx = gu
	goto aQ
d:
	if aO != 0 {
		goto dy
	}
dz:
	goto k
c6:
	dw = al<<2 + r + 12
	bR = al
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if lI != 0 {
		bS = bR
		goto c7
	}
	fX = 1
	if fX < bR {
		dw = dw - 4
		bR = bR - fX
		goto dA
	}
	goto d
c8:
	dx = fZ
	f0 = fY
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = f0 + 1
	lJ = base.I32_div_u_s(dx, int32(10))
	if 9 < uint32(dx) {
		dx = lJ
		f0 = f1
		goto dB
	}
	f2 = f1
	goto c9
db:
	f7 = f2
	goto dc
dd:
	bU = aQ*-9 + f6
	goto de
df:
	f8 = 0
	if f8 < aQ {
		goto dC
	}
	bV = f8
dD:
	if bS < bV {
		goto dE
	}
	if al <= 0 {
		dC = bU
		goto C
	}
	if uint32(bV) < uint32(bS) {
		goto dF
	}
	ga = 0
dG:
	dC = bU + f3*9 - ga
C:
	*(*int32)(unsafe.Add(a, uint32(aO))) = dC
	goto k
dC:
	bV = aQ
	goto dD
dE:
	f9 = 9
	dC = bV*f9 + bU - f9
	goto C
dF:
	ga = bT
	goto dG
dy:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	goto dz
e:
	if aR != 0 {
		goto dH
	}
dI:
	goto m
dg:
	dE = am<<2 + e + 12
	bW = am
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if lM != 0 {
		bX = bW
		goto dh
	}
	gb = 1
	if gb < bW {
		dE = dE - 4
		bW = bW - gb
		goto dJ
	}
	goto e
di:
	dF = gd
	ge = gc
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = ge + 1
	lN = base.I32_div_u_s(dF, int32(10))
	if 9 < uint32(dF) {
		dF = lN
		ge = gf
		goto dK
	}
	gg = gf
	goto dj
dl:
	gl = gg
	goto dm
dn:
	bZ = aT*-9 + gk
	goto do
dp:
	gm = 0
	if gm < aT {
		goto dL
	}
	b0 = gm
dM:
	if bX < b0 {
		goto dN
	}
	if am <= 0 {
		dK = bZ
		goto D
	}
	if uint32(b0) < uint32(bX) {
		goto dO
	}
	gp = 0
dP:
	dK = bZ + gh*9 - gp
D:
	*(*int32)(unsafe.Add(a, uint32(aR))) = dK
	goto m
dL:
	b0 = aT
	goto dM
dN:
	gn = 9
	dK = b0*gn + bZ - gn
	goto D
dO:
	gp = bY
	goto dP
dH:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	goto dI
dq:
	dL = gq
	goto dr
ds:
	gt = dL
	goto dt
du:
	dM = ak
	goto dv
dw:
	gu = dM
	goto dx
aS:
	lR = base.I32_div_u_s(t+26, int32(9))
	b2 = lR
	goto aT
aU:
	aV = 0
	lT = m.G1
	if lT == 2 {
		goto dQ
	}
	an = b2
	gz = aV
	dO = aV
	gA = aV
	ao = aV
dR:
	l6 = m.G1
	if l6 == 2 {
		goto dS
	}
	aX = aV
dT:
	md = m.G1
	if md == 0 {
		goto dU
	}
	b3 = gz
	X = gA
dV:
	mf = m.G1
	gD = 0
	if base.B2i32(mf == gD)|base.B2i32(aX == gD) != 0 {
		goto dW
	}
	y = dO
dX:
	mi = m.G1
	if mi != 0 {
		goto dY
	}
	ap = base.B2i32(y == 0)
dZ:
	mj = m.G1
	if mj == 0 {
		goto d0
	}
	dP = ap
	aY = X
	aZ = ao
d1:
	ml = m.G1
	if ml == 0 {
		goto d2
	}
	dR = dP
d3:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(aX == 1) != 0 {
		goto d4
	}
d5:
	mo = m.G1
	if mo == 0 {
		goto d6
	}
	gH = dR
d7:
	mp = m.G1
	mq = m.G1
	if mq != 0 {
		goto d8
	}
	dS = y + 20
	if aZ&1 != 0 {
		goto d9
	}
	mr = *(*int32)(unsafe.Add(a, uint32(dS)))
	gI = mr
ea:
	*(*int32)(unsafe.Add(a, uint32(gI))) = an
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	dT = dS
	gJ = ms & 8
eb:
	if gJ != 0 {
		goto ec
	}
	gK = 1
ed:
	if gK != 0 {
		goto ee
	}
ef:
	mv = m.G1
	if mv == 0 {
		goto eg
	}
	b5 = dT
	b6 = aY
	b7 = aZ
o:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(aX == 3) != 0 {
		goto eh
	}
ei:
	my = m.G1
	if my == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mI = m.G1
	if mI == 1 {
		f = r
		g = b2
		h = dN
		i = aU
		j = t
		k = e
		l = L
		n = s
		o = q
		p = 11
		goto a
	}
	H = gL
	goto aV
dQ:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 20
	lX = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(aW)))
	lZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	l3 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	an = lY
	gz = lZ
	dO = l5
	gA = l3
	ao = l4
	goto dR
f:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = cc
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = an
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cb
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 20
	gL = 0
	goto E
dS:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	aX = mc
	goto dT
dU:
	me = *(*int32)(unsafe.Add(a, _consts[41]))
	gB = 1
	if uint32(an) <= uint32(gB) {
		goto ek
	}
	gC = an
el:
	b3 = me
	X = gC<<2 + 16
	goto dV
ek:
	gC = gB
	goto el
dW:
	m.StepsLeft = b - 1
	mg = Fn4466(m, b3, X, 17211488)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		b8 = b3
		b9 = dO
		ca = X
		cb = ao
		cc = 0
		goto f
	}
	y = mg
	goto dX
dY:
	ap = b3
	goto dZ
d0:
	if ap != 0 {
		b5 = ap
		b6 = X
		b7 = ao
		goto o
	}
	if y&3 != 0 {
		b5 = ap
		b6 = X
		b7 = ao
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, uint32(y)))
	if mk&31 != 12 {
		b5 = ap
		b6 = X
		b7 = ao
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gF = gE & -2
	dP = gF
	aY = gF
	aZ = gE
	goto d1
d2:
	b4 = dP
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 17211488 {
		gH = b4
		goto d7
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	if dQ != 0 {
		b4 = dQ
		goto em
	}
	dR = dQ
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn4012(m, aY, 17211488)
	a = m.M
	b = m.StepsLeft
	gG = 1
	mn = m.G1
	if mn == gG {
		b8 = dR
		b9 = y
		ca = aY
		cb = aZ
		cc = gG
		goto f
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	dT = gH
	gJ = an
	goto eb
d9:
	gI = dS
	goto ea
ec:
	gK = mp
	goto ed
ee:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(aX == 2) != 0 {
		goto en
	}
eo:
	goto ef
en:
	m.StepsLeft = b - 1
	Fn8424(m, y)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		b8 = dT
		b9 = y
		ca = aY
		cb = aZ
		cc = 2
		goto f
	}
	goto eo
eg:
	gL = y
	goto E
eh:
	m.StepsLeft = b - 1
	Fn4013(m, y, 16851929)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		b8 = b5
		b9 = y
		ca = b6
		cb = b7
		cc = 3
		goto f
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	gM = H & 3
	if gM != 0 {
		cV = r
		cW = gM
		bp = H
		cX = aU
		cY = t
		cZ = e
		c0 = L
		c1 = s
		c2 = q
		goto v
	}
	gN = *(*int32)(unsafe.Add(a, uint32(H)))
	mK = base.B2i32(gN&31 != 12)
	if gN&31 != 12 {
		cV = r
		cW = mK
		bp = H
		cX = aU
		cY = t
		cZ = e
		c0 = L
		c1 = s
		c2 = q
		goto v
	}
	gO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gP = gO & -2
	dU = gP
	cd = gP
	Y = gO
	goto aX
aY:
	a1 = dU
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = base.B2i32(a1 == 17211488)
	if a1 == 17211488 {
		gR = a1
		gS = gQ
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	if dV != 0 {
		a1 = dV
		goto ep
	}
	dW = dV
	dX = gQ
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4012(m, cd, 17211488)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		f = r
		g = dW
		h = H
		i = cd
		j = t
		k = e
		l = dX
		n = Y
		o = q
		p = 12
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	gT = H + 20
	if Y&1 == 0 {
		goto eq
	}
	Z = gT
er:
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	gU = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+12)) = uint16(gU)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	mR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(Z)))
	dY = mR + mS - gU
	ce = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mT = base.B2i32(uint32(dY) < uint32(ce))
	if uint32(dY) < uint32(ce) {
		goto es
	}
	gV = dY
et:
	gW = 9
	mU = base.I32_div_u_s(gV*gW+8, gW)
	cf = mU
	a2 = ce
	u = Z
	a3 = mT
	goto a5
eq:
	mQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	Z = mQ
	goto er
es:
	gV = ce
	goto et
a6:
	a4 = 0
	mW = m.G1
	if mW == 2 {
		goto eu
	}
	aq = cf
	gX = a4
	dZ = a4
	gY = a4
	ar = a4
ev:
	m6 = m.G1
	if m6 == 2 {
		goto ew
	}
	a6 = a4
ex:
	nd = m.G1
	if nd == 0 {
		goto ey
	}
	cg = gX
	aa = gY
ez:
	nf = m.G1
	g1 = 0
	if base.B2i32(nf == g1)|base.B2i32(a6 == g1) != 0 {
		goto eA
	}
	z = dZ
eB:
	ni = m.G1
	if ni != 0 {
		goto eC
	}
	as = base.B2i32(z == 0)
eD:
	nj = m.G1
	if nj == 0 {
		goto eE
	}
	d0 = as
	a7 = aa
	a8 = ar
eF:
	nl = m.G1
	if nl == 0 {
		goto eG
	}
	d2 = d0
eH:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(a6 == 1) != 0 {
		goto eI
	}
eJ:
	no = m.G1
	if no == 0 {
		goto eK
	}
	g5 = d2
eL:
	np = m.G1
	nq = m.G1
	if nq != 0 {
		goto eM
	}
	d3 = z + 20
	if a8&1 != 0 {
		goto eN
	}
	nr = *(*int32)(unsafe.Add(a, uint32(d3)))
	g6 = nr
eO:
	*(*int32)(unsafe.Add(a, uint32(g6))) = aq
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	d4 = d3
	g7 = ns & 8
eP:
	if g7 != 0 {
		goto eQ
	}
	g8 = 1
eR:
	if g8 != 0 {
		goto eS
	}
eT:
	nv = m.G1
	if nv == 0 {
		goto eU
	}
	ci = d4
	cj = a7
	ck = a8
p:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(a6 == 3) != 0 {
		goto eV
	}
eW:
	ny = m.G1
	if ny == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nI = m.G1
	if nI == 1 {
		f = r
		g = cf
		h = a2
		i = u
		j = t
		k = e
		l = a3
		n = Y
		o = q
		p = 13
		goto a
	}
	C = g9
	goto a7
eu:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 20
	m0 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	aq = m1
	gX = m2
	dZ = m5
	gY = m3
	ar = m4
	goto ev
g:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = cp
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aq
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = co
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	g9 = 0
	goto F
ew:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	a6 = nc
	goto ex
ey:
	ne = *(*int32)(unsafe.Add(a, _consts[41]))
	gZ = 1
	if uint32(aq) <= uint32(gZ) {
		goto eY
	}
	g0 = aq
eZ:
	cg = ne
	aa = g0<<2 + 16
	goto ez
eY:
	g0 = gZ
	goto eZ
eA:
	m.StepsLeft = b - 1
	ng = Fn4466(m, cg, aa, 17211488)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		cl = cg
		cm = dZ
		cn = aa
		co = ar
		cp = 0
		goto g
	}
	z = ng
	goto eB
eC:
	as = cg
	goto eD
eE:
	if as != 0 {
		ci = as
		cj = aa
		ck = ar
		goto p
	}
	if z&3 != 0 {
		ci = as
		cj = aa
		ck = ar
		goto p
	}
	nk = *(*int32)(unsafe.Add(a, uint32(z)))
	if nk&31 != 12 {
		ci = as
		cj = aa
		ck = ar
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	g3 = g2 & -2
	d0 = g3
	a7 = g3
	a8 = g2
	goto eF
eG:
	ch = d0
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 17211488 {
		g5 = ch
		goto eL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	if d1 != 0 {
		ch = d1
		goto e0
	}
	d2 = d1
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn4012(m, a7, 17211488)
	a = m.M
	b = m.StepsLeft
	g4 = 1
	nn = m.G1
	if nn == g4 {
		cl = d2
		cm = z
		cn = a7
		co = a8
		cp = g4
		goto g
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	d4 = g5
	g7 = aq
	goto eP
eN:
	g6 = d3
	goto eO
eQ:
	g8 = np
	goto eR
eS:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(a6 == 2) != 0 {
		goto e1
	}
e2:
	goto eT
e1:
	m.StepsLeft = b - 1
	Fn8424(m, z)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		cl = d4
		cm = z
		cn = a7
		co = a8
		cp = 2
		goto g
	}
	goto e2
eU:
	g9 = z
	goto F
eV:
	m.StepsLeft = b - 1
	Fn4013(m, z, 16851929)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		cl = ci
		cm = z
		cn = cj
		co = ck
		cp = 3
		goto g
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if C&3 != 0 {
		e1 = r
		c3 = C
		e2 = a2
		e3 = u
		e4 = t
		e5 = e
		e6 = a3
		e7 = Y
		e8 = q
		goto w
	}
	nK = *(*int32)(unsafe.Add(a, uint32(C)))
	if nK&31 != 12 {
		e1 = r
		c3 = C
		e2 = a2
		e3 = u
		e4 = t
		e5 = e
		e6 = a3
		e7 = Y
		e8 = q
		goto w
	}
	ha = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hb = ha & -2
	d5 = hb
	Q = hb
	B = u + 16
	I = ha
	goto a9
ba:
	cq = d5
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 17211488 {
		hc = cq
		goto bf
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	if d6 != 0 {
		cq = d6
		goto e3
	}
	d7 = d6
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4012(m, Q, 17211488)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		f = r
		g = C
		h = d7
		i = u
		j = t
		k = e
		l = Q
		n = B
		o = I
		p = 14
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	hd = C + 20
	if I&1 == 0 {
		goto e4
	}
	at = hd
e5:
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 0
	nR = 1
	*(*uint16)(unsafe.Add(a, uint32(at)+12)) = uint16(nR)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	ba = at
	goto bh
e4:
	nQ = *(*int32)(unsafe.Add(a, uint32(hd)))
	at = nQ
	goto e5
bi:
	m.StepsLeft = b - 1
	Fn531(m, u, ba, r, e)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = r
		g = C
		h = ba
		i = u
		j = t
		k = e
		l = Q
		n = B
		o = I
		p = 15
		goto a
	}
	goto bj
bk:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+12)))
	if cr == 1 {
		ct = cr
		cu = e
		cv = Q
		goto q
	}
	if cr == 65535 {
		ct = cr
		cu = e
		cv = Q
		goto q
	}
	he = 9
	hf = *(*int32)(unsafe.Add(a, uint32(B)))
	if hf != 0 {
		goto e6
	}
	hj = he
e7:
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d9 = base.I32_div_s(hj+t+8, int32(9))
	if uint32(cs) <= uint32(d9) {
		goto e8
	}
	ee = e
	ef = Q
e9:
	hl = B + d9<<2
	bb = *(*int32)(unsafe.Add(a, uint32(hl)))
	if bb != 0 {
		goto fa
	}
	hm = 0
fb:
	if hm != 0 {
		ct = bb
		cu = ee
		cv = ef
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = bb + 1
	ct = bb
	cu = ee
	cv = ef
q:
	nX = m.G0
	hn = 16
	eg = nX - hn
	m.G0 = eg
	ho = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = ho
	nY = *(*int32)(unsafe.Add(a, uint32(ho+28)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY+8)))
	m.G0 = eg + hn
	n0 = *(*int32)(unsafe.Add(a, _consts[50]))
	cw = nZ
	bc = n0
	eh = ct
	bd = cu
	ab = cv
	goto bl
e6:
	hg = he
	d8 = hf
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = hg - 1
	hi = 10
	nV = base.I32_div_u_s(d8, hi)
	if base.B2i32(uint32(d8) < uint32(hi)) == 0 {
		hg = hh
		d8 = nV
		goto fc
	}
	hj = hh
	goto e7
e8:
	hk = 1
	ea = cs + hk
	eb = d9 + hk
	nW = base.B2i32(uint32(eb) < uint32(ea))
	if uint32(eb) < uint32(ea) {
		goto fd
	}
	ec = eb
fe:
	ed = (ec - cs) << 2
	if ed != 0 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ec
	ee = ed
	ef = nW
	goto e9
fd:
	ec = ea
	goto fe
ff:
	base.MemoryFill(m, u+cs<<2+16, int32(0), ed)
	goto fg
fa:
	hm = base.B2i32(bb != 500000000)
	goto fb
bm:
	hp = 0
	n2 = m.G1
	if n2 == 2 {
		goto fh
	}
	cx = cw
	cy = bc
	hq = hp
fi:
	oa = m.G1
	if oa == 2 {
		goto fj
	}
	hr = hp
fk:
	oh = m.G1
	if oh == 0 {
		goto fl
	}
	be = hq
fm:
	oj = m.G1
	ht = 0
	if base.B2i32(oj == ht)|base.B2i32(hr == ht) != 0 {
		goto fn
	}
	ej = cx
fo:
	om = m.G1
	if om == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oB = m.G1
	if oB == 1 {
		f = cw
		g = bc
		h = eh
		i = u
		j = t
		k = bd
		l = ab
		n = B
		o = I
		p = 16
		goto a
	}
	au = hw
	goto bn
fh:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 12
	n6 = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	n8 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	cx = n7
	cy = n8
	hq = n9
	goto fi
fq:
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = 0
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 4
	ox = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cx
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = be
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 12
	hw = 0
	goto G
fj:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	hr = og
	goto fk
fl:
	oi = m.G0
	hs = oi - 16
	m.G0 = hs
	be = hs
	goto fm
fn:
	m.StepsLeft = b - 1
	ok = Fn4014(m, cx, 18088032)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto fq
	}
	ej = ok
	goto fo
fp:
	if cy == 3249 {
		goto fr
	}
	op = *(*int32)(unsafe.Add(a, uint32(ej+24)))
	hu = *(*int32)(unsafe.Add(a, uint32(op+48)))
	if hu == 0 {
		ek = 2
		goto H
	}
	m.StepsLeft = b - 1
	oq = Fn7967(m, hu, cy, be+12)
	a = m.M
	b = m.StepsLeft
	or = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if oq != 0 {
		goto fs
	}
	hv = 2
ft:
	ek = hv
H:
	m.G0 = be + 16
	hw = ek
	goto G
fr:
	on = *(*int32)(unsafe.Add(a, uint32(ej+24)))
	oo = *(*int32)(unsafe.Add(a, uint32(on+52)))
	ek = oo
	goto H
fs:
	hv = or
	goto ft
bo:
	cz = cw
	goto bp
bq:
	if cz != 0 {
		es = cz
		et = bc
		goto bv
	}
	oE = m.G0
	hx = 16
	em = oE - hx
	m.G0 = em
	hy = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = hy
	oF = *(*int32)(unsafe.Add(a, uint32(hy+28)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF+8)))
	m.G0 = em + hx
	oH = *(*int32)(unsafe.Add(a, _consts[50]))
	cA = oG
	bf = oH
	goto br
bs:
	en = 0
	oJ = m.G1
	if oJ == 2 {
		goto fu
	}
	J = cA
	bh = bf
	R = 7
	hz = en
	av = en
fv:
	oT = m.G1
	if oT == 2 {
		goto fw
	}
	bi = en
fx:
	o0 = m.G1
	if o0 != 0 {
		goto fy
	}
	bj = base.B2i32(J == 0)
fz:
	o1 = m.G1
	if o1 == 0 {
		goto fA
	}
	ep = bj
fB:
	o3 = m.G1
	hA = 0
	if base.B2i32(o3 == hA)|base.B2i32(bi == hA) != 0 {
		goto fC
	}
	aw = ep
fD:
	o6 = m.G1
	if o6 == 0 {
		goto fE
	}
	S = J
	bk = av
fF:
	o8 = m.G1
	if o8|bk == 0 {
		goto fG
	}
	pa = m.G1
	if S != 0 {
		goto fH
	}
	hC = 1
fI:
	if hC != 0 {
		goto fJ
	}
	cB = S
fK:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(bi == 2) != 0 {
		goto fL
	}
	hE = cB
fM:
	hF = hE
fN:
	pj = m.G1
	if pj == 0 {
		goto fO
	}
	bl = hF
	cC = aw
	cD = bk
r:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(bi == 3) != 0 {
		goto fP
	}
fQ:
	pm = m.G1
	if pm == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	pw = m.G1
	if pw == 1 {
		f = cA
		g = bf
		h = au
		i = u
		j = t
		k = bd
		l = ab
		n = B
		o = I
		p = 17
		goto a
	}
	er = cI
	goto bt
fu:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 20
	oN = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(bg)))
	oP = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	J = oO
	bh = oS
	R = oP
	hz = oQ
	av = oR
	goto fv
i:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = cH
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cE
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = cG
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 20
	cI = 0
	goto h
fw:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 4
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	bi = oZ
	goto fx
fy:
	bj = hz
	goto fz
fA:
	if bj != 0 {
		bl = J
		cC = bj
		cD = av
		goto r
	}
	if J&3 != 0 {
		bl = J
		cC = bj
		cD = av
		goto r
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	eo = o2 & 8
	if eo != 0 {
		bl = J
		cC = eo
		cD = av
		goto r
	}
	ep = eo
	goto fB
fC:
	m.StepsLeft = b - 1
	o4 = Fn4014(m, J, 18088032)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		cE = J
		cF = ep
		cG = av
		cH = 0
		goto i
	}
	aw = o4
	goto fD
fE:
	hB = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	if bh != 3249 {
		o7 = *(*int32)(unsafe.Add(a, uint32(hB+48)))
		S = o7
		bk = base.B2i32(R != 2)
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(hB+52))) = R
	cI = R
	goto h
fG:
	if S == 0 {
		hF = S
		goto fN
	}
	m.StepsLeft = b - 1
	o9 = Fn7970(m, S, bh)
	a = m.M
	b = m.StepsLeft
	cI = R
	goto h
fH:
	hC = pa
	goto fI
fJ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(bi == 1) != 0 {
		goto fS
	}
	eq = S
fT:
	pe = m.G1
	if pe == 0 {
		goto fU
	}
fV:
	cB = eq
	goto fK
fS:
	m.StepsLeft = b - 1
	pc = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	hD = 1
	pd = m.G1
	if pd == hD {
		cE = S
		cF = aw
		cG = bk
		cH = hD
		goto i
	}
	eq = pc
	goto fT
fU:
	pf = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	*(*int32)(unsafe.Add(a, uint32(pf+48))) = eq
	goto fV
fL:
	m.StepsLeft = b - 1
	ph = Fn7968(m, cB, bh, R)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		cE = cB
		cF = aw
		cG = bk
		cH = 2
		goto i
	}
	hE = ph
	goto fM
fO:
	cI = R
	goto h
fP:
	m.StepsLeft = b - 1
	Fn4095(m, bl)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		cE = bl
		cF = cC
		cG = cD
		cH = 3
		goto i
	}
	goto fQ
fR:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	eu = 0
	pz = m.G1
	if pz == 2 {
		goto fW
	}
	cJ = au
	hG = eu
	hH = eu
fX:
	pH = m.G1
	if pH == 2 {
		goto fY
	}
	cK = eu
fZ:
	pO = m.G1
	if pO == 0 {
		goto f0
	}
	T = hG
	cL = hH
f1:
	pQ = m.G1
	hI = 0
	if base.B2i32(pQ == hI)|base.B2i32(cK == hI) != 0 {
		goto f2
	}
	ax = cJ
f3:
	pT = m.G1
	if pT == 0 {
		goto f4
	}
	cM = cL
f5:
	pV = m.G1
	if pV == 0 {
		goto f6
	}
	cN = ax
	cO = T
f7:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(cK == 1) != 0 {
		goto f8
	}
f9:
	pZ = m.G1
	if pZ == 0 {
		goto ga
	}
	bn = cN
	ay = cO
gb:
	p0 = m.G1
	if p0 == 0 {
		goto gc
	}
	cP = bn
gd:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(cK == 2) != 0 {
		goto ge
	}
gf:
	p4 = m.G1
	if p4 == 0 {
		goto gg
	}
	ex = cP
	ey = ay
I:
	p5 = m.G1
	if p5 == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qf = m.G1
	if qf == 1 {
		f = es
		g = et
		h = au
		i = u
		j = t
		k = bd
		l = ab
		n = B
		o = I
		p = 18
		goto a
	}
	hL = hK
	goto bx
fW:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(ev)))
	pF = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	cJ = pE
	hG = pG
	hH = pF
	goto fX
s:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = eC
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = eB
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	hK = 0
	goto J
fY:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	cK = pN
	goto fZ
f0:
	pP = m.G0
	ew = pP - 32
	m.G0 = ew
	T = ew
	cL = ew + 28
	goto f1
f2:
	m.StepsLeft = b - 1
	pR = Fn5919(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		ez = cJ
		eA = T
		eB = cL
		eC = 0
		goto s
	}
	ax = pR
	goto f3
f4:
	pU = *(*int32)(unsafe.Add(a, uint32(T)+28))
	cM = base.B2i32(pU == 0)
	goto f5
f6:
	if cM != 0 {
		bn = ax
		ay = T
		goto gb
	}
	if 4294934527 < uint32(ax) {
		ex = ax
		ey = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = ax
	pW = *(*int32)(unsafe.Add(a, _consts[51]))
	cN = pW
	cO = T + 16
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn3986(m, cN, 16976058, cO)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	pY = m.G1
	if pY == hJ {
		ez = cN
		eA = cO
		eB = cM
		eC = hJ
		goto s
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	if uint32(bn) < 65536 {
		ex = bn
		ey = ay
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bn
	p1 = *(*int32)(unsafe.Add(a, _consts[51]))
	cP = p1
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn3986(m, cP, 16976111, ay)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		ez = cP
		eA = ay
		eB = cM
		eC = 2
		goto s
	}
	goto gf
gg:
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	m.G0 = ey + 32
	hK = ex & 65535
	goto J
by:
	hN = *(*int32)(unsafe.Add(a, uint32(B)))
	cQ = base.B2i32(hN == 0)
	az = hN
	goto bz
bA:
	if cQ != 0 {
		hU = cQ
		eJ = eE
		eK = az
		goto bE
	}
	qi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hO = t + qi*-9
	if 10 <= uint32(az) {
		goto gi
	}
	eG = hO
	hS = az
gj:
	cR = eG + 8
	eH = eG
	eI = hS
	goto bB
gi:
	hP = hO
	eF = az
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = hP - 1
	hR = base.I32_div_u_s(eF, int32(10))
	if 99 < uint32(eF) {
		hP = hQ
		eF = hR
		goto gk
	}
	eG = hQ
	hS = hR
	goto gj
bC:
	m.StepsLeft = b - 1
	qk = Fn522(m, u, bo, cR)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		f = cR
		g = eH
		h = eI
		i = u
		j = t
		k = bo
		l = ab
		n = B
		o = I
		p = 19
		goto a
	}
	hT = qk
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	qL = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = qL
	cS = c + 8
	goto bG
bH:
	m.StepsLeft = b - 1
	qo = Fn511(m, cS)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		f = cS
		g = eJ
		h = eK
		i = u
		j = t
		k = bo
		l = ab
		n = B
		o = I
		p = 20
		goto a
	}
	hV = qo
	goto bI
bJ:
	m.G0 = c - -64
	m.StepsLeft = b
	return cT
bL:
	qs = *(*int32)(unsafe.Add(a, _consts[47]))
	cU = qs
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3986(m, cU, 16843808, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		f = cU
		g = eT
		h = eU
		i = eV
		j = eW
		k = eX
		l = eY
		n = eZ
		o = e0
		p = 21
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn4013(m, bp, 16851929)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		f = cV
		g = cW
		h = bp
		i = cX
		j = cY
		k = cZ
		l = c0
		n = c1
		o = c2
		p = 22
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn4013(m, c3, 16851929)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		f = e1
		g = c3
		h = e2
		i = e3
		j = e4
		k = e5
		l = e6
		n = e7
		o = e8
		p = 23
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, nk, nl, nm, nn, no, O, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, dK, bn, A, e, U, i4, f1, f2, i5, f3, bo, dL int32
	var V, nC, nD, nE, nF, nG, nH, nI, f, nJ, i6, i7, c, dM, nK, i8 int32
	var i9, ja, nL, nM, f4, jb, nN, f5, f6, nO, jc, dN, dO, ab, X, f7 int32
	var nP, jd, nQ, nR, je, d, f8, nS, jf, jg, jh, aB, T, dP, C, nT int32
	var W, nU, nV, dQ, dR, aC, aD, ac, nW, ji, jj, nX, jk, jl, f9, dS int32
	var bp, dT, ga, gb, nY, bq, jm, gc, gd, ge, nZ, n0, n1, jn, jo, n2 int32
	var jp, n3, jq, dU, dV, dW, dX, dY, aE, gf, n4, jr, js, aF, aG, ar int32
	var as, Y, G, gg, n5, F, g, n6, dZ, jt, ju, jv, d0, aL, aM, n7 int32
	var ad, n8, jw, jx, n9, jy, jz, gh, aH, aN, aO, oa, br, jA, gi, gj int32
	var gk, ob, oc, od, jB, jC, oe, jD, jE, jF, bs, bt, jG, bu, of, ae int32
	var og, jH, jI, oh, jJ, jK, gl, bv, bw, bx, oi, by, jL, gm, gn, gp int32
	var oj, ok, ol, jM, jN, om, jO, gq, jP, jQ, gr, jR, jS, jT, jU, on int32
	var oo, jV, d1, aP, aQ, d2, aI, op, af, oq, jW, jX, or, jY, jZ, gs int32
	var d3, d4, bz, os, bA, j0, gt, gu, gv, ot, ou, ov, j1, j2, ow, j3 int32
	var ox, j4, gw, ag, aR, aS, at, au, oy, av, oz, j5, j6, bB, d5, gx int32
	var d6, oA, bC, j7, gy, gz, gA, oB, oC, oD, j8, j9, oE, ka, oF, kb int32
	var aT, B, aU, gB, D, aV, aw, ah, oG, gC, oH, kc, gD, oI, kd, bD int32
	var ke, gE, oJ, d7, gF, gG, oK, d8, oL, oM, oN, oO, oP, bE, oQ, oR int32
	var oS, oT, oU, d9, gH, gI, bF, bG, oV, oW, oX, oY, oZ, o0, o1, ea int32
	var o2, o3, eb, o4, kf, o5, o6, ai, o7, bH, o8, o9, kg, kh, gJ, ec int32
	var ed, pa, ee, gK, gL, pb, ki, pc, pd, kj, pe, kk, pf, bI, pg, gM int32
	var gN, gO, ph, pi, pj, gP, gQ, gR, gS, gT, pk, pl, pm, pn, po, pp int32
	var bJ, pq, pr, ps, pt, pu, gU, pv, ef, eg, eh, pw, px, bK, py, pz int32
	var pA, pB, pC, pD, gV, pE, pF, pG, ax, bL, kl, pH, pI, pJ, pK, pL int32
	var pM, pN, gW, pO, aW, pP, pQ, km, kn, ko, ei, ej, pR, gX, kp, pS int32
	var kq, pT, pU, pV, kr, pW, ks, ek, el, pX, kt, pY, pZ, ku, kv, kw int32
	var p0, p1, p2, p3, p4, p5, gY, p6, p7, p8, kx, p9, gZ, qa, ky, N int32
	var kz, kA, qb, g0, em, qc, kB, kC, kD, kE, g1, qd, bM, en, eo, qe int32
	var kF, kG, kH, kI, g2, qf, ep, g3, kJ, kK, kL, eq, g4, er, g5, g6 int32
	var qg, es, qh, qi, qj, qk, ql, bN, qm, qn, qo, qp, qq, et, g7, g8 int32
	var bO, bP, qr, qs, qt, qu, qv, qw, qx, eu, qy, qz, ev, qA, kM, qB int32
	var qC, aj, qD, bQ, qE, qF, kN, kO, g9, ew, ex, qG, ey, ha, hb, qH int32
	var kP, qI, qJ, kQ, qK, kR, qL, bR, qM, hc, hd, he, qN, qO, qP, hf int32
	var hg, hh, hi, hj, qQ, qR, qS, qT, qU, qV, bS, qW, qX, qY, qZ, q0 int32
	var hk, kS, hl, q1, hm, q2, bT, q3, hn, q4, kT, E, ho, ez, hp, K int32
	var H, q5, eA, q6, q7, q8, q9, ra, bU, rb, rc, rd, re, rf, eB, hq int32
	var hr, bV, bW, rg, rh, ri, rj, rk, rl, rm, eC, rn, ro, eD, rp, kU int32
	var rq, rr, ak, rs, bX, rt, ru, kV, kW, hs, eE, eF, rv, eG, ht, hu int32
	var rw, kX, rx, ry, kY, rz, kZ, rA, bY, rB, hv, hw, hx, rC, rD, rE int32
	var hy, hz, hA, hB, hC, rF, rG, rH, rI, rJ, rK, bZ, rL, rM, rN, rO int32
	var rP, k0, rQ, k1, R, aX, ay, rR, eH, rS, rT, rU, rV, rW, b0, rX int32
	var rY, rZ, r0, r1, eI, hD, hE, b1, b2, r2, r3, r4, r5, r6, r7, r8 int32
	var eJ, r9, sa, eK, sb, k2, sc, sd, al, se, b3, sf, sg, k3, k4, hF int32
	var eL, eM, sh, eN, hG, hH, si, k5, sj, sk, k6, sl, k7, sm, b4, sn int32
	var hI, hJ, hK, so, sp, sq, hL, hM, hN, hO, hP, sr, ss, st, su, sv int32
	var sw, b5, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, b6, sH, sI, sJ int32
	var hQ, sK, sL, sM, sN, sO, k8, sP, sQ, k9, la, sR, sS, sT, sU, sV int32
	var sW, sX, eO, sY, sZ, lb, hR, lc, s0, s1, s2, eP, eQ, s3, ld, le int32
	var s4, s5, s6, s7, s8, hS, s9, ta, tb, eR, eS, lf, tc, td, te, tf int32
	var tg, th, ti, lg, tj, tk, lh, b7, tl, li, tm, tn, hT, to, tp, tq int32
	var tr, lj, ts, tt, lk, hU, tu, tv, tw, tx, ty, tz, hV, tA, tB, tC int32
	var ll, tD, eT, tE, eU, tF, tG, lm, hW, ln, tH, tI, tJ, eV, eW, tK int32
	var hX, tL, tM, tN, tO, tP, b8, tQ, tR, tS, tT, tU, Z, b9, az, lo int32
	var aY, tV, tW, tX, tY, tZ, t0, t1, ca, t2, cb, t3, t4, hY, hZ, t5 int32
	var lp, t6, t7, aZ, t8, lq, t9, aA, cc, ua, ub, uc, lr, ud, ue, ls int32
	var uf, h0, ug, uh, eX, ui, uj, uk, lt, lu, ul, cd, eY, eZ, um, un int32
	var uo, e0, e1, e2, e3, up, uq, ur, us, ut, uu, ce, uv, uw, ux, e4 int32
	var lv, uy, lw, lx, uz, a0, ly, lz, uA, uB, uC, uD, uE, uF, uG, uH int32
	var uI, e5, uJ, uK, uL, uM, uN, uO, uP, uQ, lA, lB, uR, uS, lC, uT int32
	var uU, uV, uW, uX, uY, lD, uZ, u0, u1, u2, u3, lE, u4, lF, u5, h1 int32
	var h2, h3, u6, u7, u8, u9, va, vb, lG, vc, vd, ve, e6, vf, P, vg int32
	var cf, vh, vi, vj, vk, vl, h4, vm, vn, vo, cg, lH, lI, vp, vq, vr int32
	var vs, vt, vu, vv, e7, vw, vx, vy, lJ, e8, e9, vz, lK, fa, vA, lL int32
	var vB, vC, lM, vD, fb, vE, vF, lN, vG, h5, vH, vI, vJ, h6, h7, vK int32
	var vL, vM, vN, vO, vP, h8, vQ, vR, vS, vT, vU, I, vV, vW, vX, fc int32
	var vY, vZ, v0, v1, v2, h9, v3, v4, v5, ch, lO, lP, v6, v7, v8, v9 int32
	var wa, wb, wc, fd, wd, we, wf, lQ, fe, ff, wg, lR, fg, wh, lS, wi int32
	var wj, lT, wk, fh, wl, wm, lU, wn, ia, wo, wp, wq, ib, ic, wr, ws int32
	var wt, wu, wv, ww, id, wx, wy, wz, wA, wB, fi, lV, wC, fj, lW, lX int32
	var lY, lZ, wD, l5, fk, fl, ci, wE, fm, wF, wG, wH, wI, wJ, cj, wK int32
	var wL, wM, wN, wO, fn, ie, ig, ck, cl, wP, wQ, wR, wS, wT, wU, wV int32
	var fo, wW, wX, fp, wY, l6, wZ, w0, am, w1, cm, w2, w3, l7, l8, ih int32
	var fq, fr, w4, fs, ii, ij, w5, l9, w6, w7, ma, w8, mb, w9, cn, xa int32
	var ik, il, im, xb, xc, xd, in, io, ip, iq, ir, xe, xf, xg, xh, xi int32
	var xj, co, xk, xl, xm, xn, xo, mc, md, me, mf, mg, is, it, mh, xp int32
	var mi, xq, mj, mk, ml, mm, a1, aa, xr, ft, xs, xt, xu, xv, xw, cp int32
	var xx, xy, xz, xA, xB, fu, iu, iv, cq, cr, xC, xD, xE, xF, xG, xH int32
	var xI, fv, xJ, xK, fw, xL, mn, xM, xN, an, xO, cs, xP, xQ, mo, mp int32
	var iw, fx, fy, xR, fz, ix, iy, xS, mq, xT, xU, mr, xV, ms, xW, ct int32
	var xX, iz, iA, iB, xY, xZ, x0, iC, iD, iE, iF, iG, x1, x2, x3, x4 int32
	var x5, x6, cu, x7, x8, x9, ya, yb, cv, yc, yd, ye, yf, yg, iH, yh int32
	var yi, yj, cw, mt, mu, yk, yl, ym, yn, yo, yp, yq, fA, yr, ys, yt int32
	var mv, fB, fC, yu, mw, fD, yv, mx, yw, yx, my, yy, fE, yz, yA, mz int32
	var yB, iI, yC, yD, yE, iJ, iK, yF, yG, yH, yI, yJ, yK, iL, yL, yM int32
	var yN, yO, yP, yQ, ao, yR, cx, yS, yT, yU, yV, yW, iM, yX, yY, yZ int32
	var mA, cy, cz, y0, y1, y2, y3, y4, y5, y6, iN, y7, mB, iO, aJ, y8 int32
	var y9, mC, mD, mE, fF, fG, za, iP, mF, zb, mG, zc, zd, ze, mH, zf int32
	var mI, fH, fI, zg, mJ, zh, zi, mK, mL, mM, zj, zk, zl, zm, zn, zo int32
	var iQ, zp, zq, zr, mN, zs, aK, zt, zu, zv, zw, a2, zx, mO, zy, zz int32
	var fJ, zA, zB, zC, zD, zE, iR, zF, zG, zH, cA, mP, mQ, zI, zJ, zK int32
	var zL, zM, zN, zO, fK, zP, zQ, zR, mR, fL, fM, zS, mS, fN, zT, mT int32
	var zU, zV, mU, zW, fO, zX, zY, mV, zZ, iS, z0, z1, z2, iT, iU, z3 int32
	var z4, z5, z6, z7, z8, iV, z9, Aa, Ab, Ac, Ad, Ae, Af, mW, Ag, a3 int32
	var cB, cC, cD, Ah, mX, mY, iW, mZ, m0, m1, m2, ap, m3, m4, m5, m6 int32
	var m7, m8, m9, na, Ai, cE, cF, cG, cH, cI, cJ, cK, a4, cL, cM, cN int32
	var cO, cP, cQ, Aj, Ak, Al, cR, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, Am, An, fP, Ao, Ap, Aq, cS, cT, cU, cV, cW, cX int32
	var cY, bi, cZ, c0, c1, c2, c3, c4, Ar, As, At, c5, c6, c7, c8, c9 int32
	var da, db, bj, dc, dd, de, df, dg, dh, Au, Av, Aw, di, dj, dk, dl int32
	var dm, dn, do, bk, dp, dq, dr, ds, dt, du, Ax, Ay, Az, dv, dw, fQ int32
	var dx, fR, dy, fS, dz, dA, fT, fU, fV, fW, fX, AA, AB, AC, iX, fY int32
	var iY, iZ, i0, AD, dB, aq, AE, nb, nc, AF, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, AG, AH, AI, AJ, AK, AL, Q, AM int32
	var AN, AO int32
	var nd, AP, AQ, y, z, AR, AS, i1, ne, i2, J, nf, ng, i3, nh, L int64
	var ni, nj, dC, dD, bl, bm, dE, dF, dG, dH, dI, dJ, fZ, f0, w, x int64
	_, _, _, _, _ = ub, vI, wp, yD, z1
	S = 0
	nd = 0
	nk = m.G1
	if nk == 2 {
		goto ah
	}
	dK = l0
	bn = l1
	A = l2
	e = l3
	U = l4
	i4 = S
	f1 = S
	f2 = S
	i5 = S
	f3 = S
	bo = S
	dL = S
	V = S
	y = nd
	z = nd
ai:
	nC = m.G1
	if nC == 2 {
		goto aj
	}
	f = S
ak:
	nJ = m.G1
	if nJ == 0 {
		goto al
	}
	c = i4
	dM = i5
am:
	nK = m.G1
	i8 = 0
	if base.B2i32(nK == i8)|base.B2i32(f == i8) != 0 {
		goto an
	}
ao:
	nM = m.G1
	if nM == 0 {
		goto ap
	}
	dN = dK
	dO = f1
	ab = f2
	X = dM
	f7 = f3
aq:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
as:
	nR = m.G1
	if nR == 0 {
		goto at
	}
	d = dN
	f8 = bn
au:
	nS = m.G1
	if nS == 0 {
		goto av
	}
	aB = f8
	T = dO
	dP = f7
	C = dL
aw:
	nT = m.G1
	if nT == 0 {
		goto ax
	}
	f9 = aB
	dS = T
	bp = ab
	dT = X
	ga = dP
	gb = bo
ay:
	nY = m.G1
	if nY == 0 {
		goto az
	}
	gd = f9
	ge = U
aA:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
aC:
	n1 = m.G1
	if n1 == 0 {
		goto aD
	}
	jn = gd
	jo = ge
aE:
	n2 = m.G1
	if n2 == 0 {
		goto aF
	}
	dU = jn
	dV = jo
	dW = dS
	dX = bp
	dY = dT
	aE = ga
	gf = gb
aG:
	n4 = m.G1
	if n4 == 0 {
		goto aH
	}
	js = gf
aI:
	aF = dU
	aG = dV
	ar = dW
	as = dX
	Y = dY
	G = aE
	gg = js
G:
	n5 = m.G1
	if n5 == 0 {
		goto aJ
	}
	F = gg
	g = V
aK:
	n6 = m.G1
	if n6 == 0 {
		goto aL
	}
	d0 = aF
	aL = aG
	aM = ar
aM:
	n7 = m.G1
	if n7 == 0 {
		goto aN
	}
	gh = d0
	aH = aM
	aN = as
	aO = Y
aO:
	oa = m.G1
	if oa == 0 {
		goto aP
	}
	gj = gh
	gk = aL
aQ:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(f == 3) != 0 {
		goto aR
	}
aS:
	od = m.G1
	if od == 0 {
		goto aT
	}
	jB = gj
	jC = gk
aU:
	oe = m.G1
	if oe == 0 {
		goto aV
	}
	jF = jB
	bs = jC
	bt = aH
	jG = aN
	bu = aO
aW:
	of = m.G1
	if of == 0 {
		goto aX
	}
	gl = jF
	bv = bt
	bw = jG
	bx = bu
aY:
	oi = m.G1
	if oi == 0 {
		goto aZ
	}
	gn = gl
	gp = bs
a0:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(f == 4) != 0 {
		goto a1
	}
a2:
	ol = m.G1
	if ol == 0 {
		goto a3
	}
	jM = gn
	jN = gp
a4:
	om = m.G1
	if om == 0 {
		goto a5
	}
	jP = jM
	jQ = jN
a6:
	gr = jP
	jR = jQ
	jS = bv
	jT = bw
	jU = bx
a7:
	on = m.G1
	if on == 0 {
		goto a8
	}
	jV = gr
a9:
	d1 = jV
	aP = jR
	aQ = jS
	d2 = jT
	aI = jU
H:
	op = m.G1
	if op == 0 {
		goto ba
	}
	gs = d1
	d3 = A
	d4 = aQ
	bz = d2
bb:
	os = m.G1
	if os == 0 {
		goto bc
	}
	gu = gs
	gv = aP
bd:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(f == 5) != 0 {
		goto be
	}
bf:
	ov = m.G1
	if ov == 0 {
		goto bg
	}
	j1 = gu
	j2 = gv
bh:
	ow = m.G1
	if ow == 0 {
		goto bi
	}
	gw = j1
	ag = d3
	aR = j2
	aS = d4
	at = bz
	au = aI
I:
	oy = m.G1
	if oy == 0 {
		goto bj
	}
	bB = gw
	d5 = aR
	gx = aS
	d6 = G
bk:
	oA = m.G1
	if oA == 0 {
		goto bl
	}
	gz = gx
	gA = C
bm:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 6) != 0 {
		goto bn
	}
bo:
	oD = m.G1
	if oD == 0 {
		goto bp
	}
	j8 = gz
	j9 = gA
bq:
	oE = m.G1
	if oE == 0 {
		goto br
	}
	aT = bB
	B = ag
	aU = d5
	gB = j8
	D = at
	aV = au
	aw = d6
	ah = j9
J:
	oG = m.G1
	if oG != 0 {
		goto bs
	}
	gC = base.B2i32(aw == 65533)
bt:
	oH = m.G1
	if gC|oH == 0 {
		goto bu
	}
	gD = gC
bv:
	oI = m.G1
	if oI == 0 {
		goto bw
	}
	d7 = aU
	gF = gD
	gG = aw
bx:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(f == 7) != 0 {
		goto by
	}
bz:
	pu = m.G1
	if pu == 0 {
		goto bA
	}
	ef = d7
	eg = gF
	eh = gG
K:
	pw = m.G1
	if pw == 0 {
		goto bB
	}
	bK = aT
bC:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(f == 8) != 0 {
		goto bD
	}
	gZ = ef
bE:
	qa = m.G1
	if qa == 0 {
		goto bF
	}
	ky = bK
	N = gZ
	kz = eg
	kA = eh
bG:
	qb = m.G1
	if qb == 0 {
		goto bH
	}
	eq = ky
	g4 = kz
	er = aV
	g5 = kA
	g6 = ah
bI:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(f == 9) != 0 {
		goto bJ
	}
bK:
	q0 = m.G1
	if q0 == 0 {
		goto bL
	}
	E = eq
	ho = g4
	ez = er
	hp = g5
	K = F
	H = g6
	i2 = y
	J = z
bM:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 10) != 0 {
		goto bN
	}
bO:
	rP = m.G1
	if rP == 0 {
		goto bP
	}
	R = ho
	aX = ez
	ay = hp
	i3 = i2
bQ:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(f == 11) != 0 {
		goto bR
	}
bS:
	sB = m.G1
	if sB == 0 {
		goto bT
	}
	L = i3
bU:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(f == 12) != 0 {
		goto bV
	}
bW:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(f == 13) != 0 {
		goto bX
	}
	b6 = aX
bY:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(f == 14) != 0 {
		goto bZ
	}
b0:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(f == 15) != 0 {
		goto b1
	}
	P = ay
b2:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(f == 16) != 0 {
		goto b3
	}
b4:
	vU = m.G1
	if vU != 0 {
		goto b5
	}
	I = base.I32_wrap_i64(int64(uint64(L) >> 32))
b6:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(f == 17) != 0 {
		goto b7
	}
b8:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(f == 18) != 0 {
		goto b9
	}
ca:
	wB = m.G1
	if wB == 0 {
		goto cb
	}
	fk = N
	fl = R
	ci = D
cc:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(f == 19) != 0 {
		goto cd
	}
ce:
	xo = m.G1
	if xo == 0 {
		goto cf
	}
	a1 = fk
	aa = fl
cg:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(f == 20) != 0 {
		goto ch
	}
ci:
	yb = m.G1
	if base.B2i32(yb == 0)|base.B2i32(f == 21) != 0 {
		goto cj
	}
ck:
	yP = m.G1
	if yP == 0 {
		goto cl
	}
	ao = ci
cm:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(f == 22) != 0 {
		goto cn
	}
	aK = a1
co:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(f == 23) != 0 {
		goto cp
	}
cq:
	zv = m.G1
	if zv == 0 {
		goto cr
	}
	a2 = E
cs:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(f == 24) != 0 {
		goto ct
	}
cu:
	zz = m.G1
	if base.B2i32(zz == 0)|base.B2i32(f == 25) != 0 {
		goto cv
	}
cw:
	Ad = m.G1
	if Ad == 0 {
		goto cx
	}
	a3 = a2
	cB = aK
	cC = aa
	cD = ao
b:
	Ah = m.G1
	if Ah == 0 {
		goto cy
	}
	mY = a3
cz:
	iW = d
	mZ = mY
	m0 = B
	m1 = e
	m2 = cB
	ap = c
	m3 = cC
	m4 = cD
	m5 = I
	m6 = P
	m7 = f
	m8 = K
	m9 = H
	na = g
	ni = L
	nj = J
cA:
	Ai = m.G1
	if Ai == 0 {
		goto cB
	}
	cE = iW
	cF = mZ
	cG = m0
	cH = m1
	cI = m2
	cJ = ap
	cK = m3
	a4 = m4
	cL = m5
	cM = m6
	cN = m7
	cO = m8
	cP = m9
	cQ = na
	dC = ni
	dD = nj
h:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(cN == 26) != 0 {
		goto cC
	}
cD:
	Al = m.G1
	if Al == 0 {
		goto cE
	}
	cR = cE
	a5 = cF
	a6 = cG
	a7 = cH
	a8 = cI
	a9 = cJ
	ba = cK
	bb = a4
	bc = cL
	bd = cM
	be = cN
	bf = cO
	bg = cP
	bh = cQ
	bl = dC
	bm = dD
c:
	Am = m.G1
	if Am == 0 {
		goto cF
	}
	fP = cR
cG:
	Ao = m.G1
	if base.B2i32(Ao == 0)|base.B2i32(be == 27) != 0 {
		goto cH
	}
cI:
	Aq = m.G1
	if Aq == 0 {
		goto cJ
	}
	cS = fP
	cT = a5
	cU = a6
	cV = a7
	cW = a8
	cX = a9
	cY = ba
	bi = bb
	cZ = bc
	c0 = bd
	c1 = be
	c2 = bf
	c3 = bg
	c4 = bh
	dE = bl
	dF = bm
i:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(c1 == 28) != 0 {
		goto cK
	}
cL:
	At = m.G1
	if At == 0 {
		goto cM
	}
	c5 = cS
	c6 = cT
	c7 = cU
	c8 = cV
	c9 = cW
	da = cX
	db = cY
	bj = bi
	dc = cZ
	dd = c0
	de = c1
	df = c2
	dg = c3
	dh = c4
	dG = dE
	dH = dF
j:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(de == 29) != 0 {
		goto cN
	}
cO:
	Aw = m.G1
	if Aw == 0 {
		goto cP
	}
	di = c5
	dj = c6
	dk = c7
	dl = c8
	dm = c9
	dn = da
	do = db
	bk = bj
	dp = dc
	dq = dd
	dr = de
	ds = df
	dt = dg
	du = dh
	dI = dG
	dJ = dH
k:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(dr == 30) != 0 {
		goto cQ
	}
cR:
	Az = m.G1
	if Az == 0 {
		goto cS
	}
	dv = di
	dw = dj
	fQ = dk
	dx = dl
	fR = dm
	dy = dn
	fS = do
	dz = bk
	dA = dp
	fT = dq
	fU = dr
	fV = ds
	fW = dt
	fX = du
	fZ = dI
	f0 = dJ
l:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(fU == 31) != 0 {
		goto cT
	}
cU:
	AC = m.G1
	if AC == 0 {
		goto cV
	}
	iX = dv
	fY = dx
	iY = dy
	iZ = dz
	i0 = dA
L:
	AD = m.G1
	if AD == 0 {
		goto cW
	}
cX:
	dB = iX
	aq = iY
d:
	AE = m.G1
	if AE == 0 {
		goto cY
	}
cZ:
	nb = dB
	nc = aq
c0:
	AF = m.G1
	if AF == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 68
	no = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(O)))
	nq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(O)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(O)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(O)+24))
	nv = *(*int32)(unsafe.Add(a, uint32(O)+28))
	nw = *(*int32)(unsafe.Add(a, uint32(O)+32))
	nx = *(*int32)(unsafe.Add(a, uint32(O)+36))
	ny = *(*int32)(unsafe.Add(a, uint32(O)+40))
	nz = *(*int32)(unsafe.Add(a, uint32(O)+44))
	AP = *(*int64)(unsafe.Add(a, uint32(O)+48))
	AQ = *(*int64)(unsafe.Add(a, uint32(O)+56))
	nA = *(*int32)(unsafe.Add(a, uint32(O)+64))
	nB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dK = np
	bn = nB
	A = nq
	e = nr
	U = ns
	i4 = nt
	f1 = nu
	f2 = nv
	i5 = nw
	f3 = nx
	bo = ny
	dL = nz
	V = nA
	y = AP
	z = AQ
	goto ai
a:
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = v
	AI = m.G2
	AJ = m.G2
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = AK + 4
	AL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(Q)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = u
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + 68
	m.StepsLeft = b
	return 0
aj:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	f = nI
	goto ak
al:
	i6 = m.G0
	i7 = i6 + -64
	m.G0 = i7
	c = i7
	dM = i6 + -8
	goto am
an:
	i9 = 0
	ja = 1
	m.StepsLeft = b - 1
	Fn514(m, dM, dK, i9, ja)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == ja {
		h = dK
		i = bn
		j = A
		k = e
		l = U
		n = c
		o = f1
		p = f2
		q = dM
		r = f3
		s = bo
		t = dL
		u = V
		w = y
		x = z
		v = i9
		goto a
	}
	goto ao
ap:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f4
	jb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jb
	nN = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = nN * 9
	f6 = 32
	nO = base.B2i32(uint32(f6) < uint32(f5))
	if uint32(f6) < uint32(f5) {
		goto c2
	}
	jc = f6
c3:
	dN = jc
	dO = c + 56
	ab = f4
	X = jb
	f7 = nO
	goto aq
c2:
	jc = f5
	goto c3
ar:
	m.StepsLeft = b - 1
	Fn514(m, dO, bn, dN, 0)
	a = m.M
	b = m.StepsLeft
	jd = 1
	nQ = m.G1
	if nQ == jd {
		h = dN
		i = bn
		j = A
		k = e
		l = U
		n = c
		o = dO
		p = ab
		q = X
		r = f7
		s = bo
		t = dL
		u = V
		w = y
		x = z
		v = jd
		goto a
	}
	goto as
at:
	je = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = je
	f8 = base.B2i32(je == 0)
	goto au
av:
	if f8 != 0 {
		nb = d
		nc = c
		goto c0
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jf
	jg = int32(*(*int16)(unsafe.Add(a, uint32(ab)+12)))
	jh = jg & 65535
	aB = jf
	T = jh
	dP = base.B2i32(jh == 0)
	C = jg
	goto aw
ax:
	if dP != 0 {
		aC = dP
		aD = bo
		goto m
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	nU = base.B2i32(W == 0)
	if W == 0 {
		aC = W
		aD = nU
		goto m
	}
	if T != 65533 {
		goto c4
	}
c5:
	dQ = W - 1
	switch dQ {
	case 0:
		cR = d
		a5 = aB
		a6 = A
		a7 = e
		a8 = U
		a9 = c
		ba = T
		bb = ab
		bc = X
		bd = W
		be = f
		bf = dQ
		bg = C
		bh = V
		bl = y
		bm = z
		goto c
	case 1:
		aF = aB
		aG = U
		ar = T
		as = ab
		Y = X
		G = W
		gg = dQ
		goto G
	case 2:
		aC = W
		aD = dQ
		goto m
	default:
	}
	dR = W - 65533
	switch dR {
	case 0:
		aC = W
		aD = dR
	default:
		aF = aB
		aG = U
		ar = T
		as = ab
		Y = X
		G = W
		gg = dR
		goto G
	case 2:
		cR = d
		a5 = aB
		a6 = A
		a7 = e
		a8 = U
		a9 = c
		ba = T
		bb = ab
		bc = X
		bd = W
		be = f
		bf = dR
		bg = C
		bh = V
		bl = y
		bm = z
		goto c
	}
m:
	ac = *(*int32)(unsafe.Add(a, _consts[52]))
	nW = base.B2i32(ac == 0)
	if ac == 0 {
		cE = d
		cF = nW
		cG = A
		cH = e
		cI = U
		cJ = c
		cK = T
		a4 = ac
		cL = X
		cM = aC
		cN = f
		cO = aD
		cP = C
		cQ = V
		dC = y
		dD = z
		goto h
	}
	ji = ac & 3
	if ji != 0 {
		cE = d
		cF = ji
		cG = A
		cH = e
		cI = U
		cJ = c
		cK = T
		a4 = ac
		cL = X
		cM = aC
		cN = f
		cO = aD
		cP = C
		cQ = V
		dC = y
		dD = z
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ac)))
	nX = base.B2i32(jj&31 != 12)
	if jj&31 != 12 {
		cE = d
		cF = nX
		cG = A
		cH = e
		cI = U
		cJ = c
		cK = T
		a4 = ac
		cL = X
		cM = aC
		cN = f
		cO = aD
		cP = C
		cQ = V
		dC = y
		dD = z
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	jl = jk & -2
	f9 = jl
	dS = jk
	bp = ac
	dT = jl
	ga = aC
	gb = aD
	goto ay
c4:
	nV = base.B2i32(T != 3)
	if T != 3 {
		dU = aB
		dV = U
		dW = T
		dX = ab
		dY = X
		aE = W
		gf = nV
		goto aG
	}
	goto c5
az:
	bq = f9
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = base.B2i32(bq == 17211488)
	if bq == 17211488 {
		jn = bq
		jo = jm
		goto aE
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	if gc != 0 {
		bq = gc
		goto c6
	}
	gd = gc
	ge = jm
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4012(m, dT, 17211488)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		h = d
		i = gd
		j = A
		k = e
		l = ge
		n = c
		o = dS
		p = bp
		q = dT
		r = ga
		s = gb
		t = C
		u = V
		w = y
		x = z
		v = 2
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	jp = bp + 20
	if dS&1 != 0 {
		goto c7
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = n3
c8:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jq
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	AR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(A))) = AR
	dB = d
	aq = c
	goto d
c7:
	jq = jp
	goto c8
aH:
	if aE == 65535 {
		cR = d
		a5 = dU
		a6 = A
		a7 = e
		a8 = dV
		a9 = c
		ba = dW
		bb = dX
		bc = dY
		bd = aE
		be = f
		bf = gf
		bg = C
		bh = V
		bl = y
		bm = z
		goto c
	}
	jr = base.B2i32(aE == 1)
	if aE == 1 {
		cR = d
		a5 = dU
		a6 = A
		a7 = e
		a8 = dV
		a9 = c
		ba = dW
		bb = dX
		bc = dY
		bd = aE
		be = f
		bf = jr
		bg = C
		bh = V
		bl = y
		bm = z
		goto c
	}
	js = jr
	goto aI
aJ:
	F = base.I32_extend16_s(G)
	g = ar - 1
	goto aK
aL:
	switch g {
	case 0:
		gw = aF
		ag = A
		aR = aG
		aS = ar
		at = as
		au = Y
		goto I
	case 1:
		aT = aF
		B = A
		aU = aG
		gB = ar
		D = as
		aV = Y
		aw = G
		ah = C
		goto J
	case 2:
		jt = ar
		goto c9
	default:
	}
	dZ = ar - 65533
	switch dZ {
	case 0:
		jt = dZ
	default:
		aT = aF
		B = A
		aU = aG
		gB = dZ
		D = as
		aV = Y
		aw = G
		ah = C
		goto J
	case 2:
		gw = aF
		ag = A
		aR = aG
		aS = dZ
		at = as
		au = Y
		goto I
	}
c9:
	ju = 0
	jv = base.B2i32(ju < F)
	d0 = base.B2i32(jv == base.B2i32(C <= ju))
	aL = jv
	aM = jt
	goto aM
aN:
	if d0 != 0 {
		jF = d0
		bs = aL
		bt = aM
		jG = as
		bu = Y
		goto aW
	}
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	n8 = base.B2i32(ad == 0)
	if ad == 0 {
		cS = d
		cT = n8
		cU = A
		cV = e
		cW = aL
		cX = c
		cY = aM
		bi = ad
		cZ = Y
		c0 = G
		c1 = f
		c2 = F
		c3 = C
		c4 = g
		dE = y
		dF = z
		goto i
	}
	jw = ad & 3
	if jw != 0 {
		cS = d
		cT = jw
		cU = A
		cV = e
		cW = aL
		cX = c
		cY = aM
		bi = ad
		cZ = Y
		c0 = G
		c1 = f
		c2 = F
		c3 = C
		c4 = g
		dE = y
		dF = z
		goto i
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	n9 = base.B2i32(jx&31 != 12)
	if jx&31 != 12 {
		cS = d
		cT = n9
		cU = A
		cV = e
		cW = aL
		cX = c
		cY = aM
		bi = ad
		cZ = Y
		c0 = G
		c1 = f
		c2 = F
		c3 = C
		c4 = g
		dE = y
		dF = z
		goto i
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jz = jy & -2
	gh = jz
	aH = jy
	aN = ad
	aO = jz
	goto aO
aP:
	br = gh
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = base.B2i32(br == 17211488)
	if br == 17211488 {
		jB = br
		jC = jA
		goto aU
	}
	gi = *(*int32)(unsafe.Add(a, uint32(br)+52))
	if gi != 0 {
		br = gi
		goto da
	}
	gj = gi
	gk = jA
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4012(m, aO, 17211488)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		h = d
		i = gj
		j = A
		k = e
		l = gk
		n = c
		o = aH
		p = aN
		q = aO
		r = G
		s = F
		t = C
		u = g
		w = y
		x = z
		v = 3
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	jD = aN + 20
	jE = base.B2i32(aH&1 == 0)
	if aH&1 == 0 {
		gr = jD
		jR = jE
		jS = aH
		jT = aN
		jU = aO
		goto a7
	}
	d1 = jD
	aP = jE
	aQ = aH
	d2 = aN
	aI = aO
	goto H
aX:
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	og = base.B2i32(ae == 0)
	if ae == 0 {
		c5 = d
		c6 = og
		c7 = A
		c8 = e
		c9 = bs
		da = c
		db = bt
		bj = ae
		dc = bu
		dd = G
		de = f
		df = F
		dg = C
		dh = g
		dG = y
		dH = z
		goto j
	}
	jH = ae & 3
	if jH != 0 {
		c5 = d
		c6 = jH
		c7 = A
		c8 = e
		c9 = bs
		da = c
		db = bt
		bj = ae
		dc = bu
		dd = G
		de = f
		df = F
		dg = C
		dh = g
		dG = y
		dH = z
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ae)))
	oh = base.B2i32(jI&31 != 12)
	if jI&31 != 12 {
		c5 = d
		c6 = oh
		c7 = A
		c8 = e
		c9 = bs
		da = c
		db = bt
		bj = ae
		dc = bu
		dd = G
		de = f
		df = F
		dg = C
		dh = g
		dG = y
		dH = z
		goto j
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	jK = jJ & -2
	gl = jK
	bv = jJ
	bw = ae
	bx = jK
	goto aY
aZ:
	by = gl
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = base.B2i32(by == 17211488)
	if by == 17211488 {
		jM = by
		jN = jL
		goto a4
	}
	gm = *(*int32)(unsafe.Add(a, uint32(by)+52))
	if gm != 0 {
		by = gm
		goto db
	}
	gn = gm
	gp = jL
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4012(m, bx, 17211488)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		h = d
		i = gn
		j = A
		k = e
		l = gp
		n = c
		o = bv
		p = bw
		q = bx
		r = G
		s = F
		t = C
		u = g
		w = y
		x = z
		v = 4
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	jO = bw + 20
	gq = bv & 1
	if gq != 0 {
		d1 = jO
		aP = gq
		aQ = bv
		d2 = bw
		aI = bx
		goto H
	}
	jP = jO
	jQ = gq
	goto a6
a8:
	oo = *(*int32)(unsafe.Add(a, uint32(gr)))
	jV = oo
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d1
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	oq = base.B2i32(af == 0)
	if af == 0 {
		di = d
		dj = oq
		dk = A
		dl = e
		dm = aP
		dn = c
		do = aQ
		bk = af
		dp = aI
		dq = G
		dr = f
		ds = F
		dt = C
		du = g
		dI = y
		dJ = z
		goto k
	}
	jW = af & 3
	if jW != 0 {
		di = d
		dj = jW
		dk = A
		dl = e
		dm = aP
		dn = c
		do = aQ
		bk = af
		dp = aI
		dq = G
		dr = f
		ds = F
		dt = C
		du = g
		dI = y
		dJ = z
		goto k
	}
	jX = *(*int32)(unsafe.Add(a, uint32(af)))
	or = base.B2i32(jX&31 != 12)
	if jX&31 != 12 {
		di = d
		dj = or
		dk = A
		dl = e
		dm = aP
		dn = c
		do = aQ
		bk = af
		dp = aI
		dq = G
		dr = f
		ds = F
		dt = C
		du = g
		dI = y
		dJ = z
		goto k
	}
	jY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	jZ = jY & -2
	gs = jZ
	d3 = jY
	d4 = jZ
	bz = af
	goto bb
bc:
	bA = gs
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = base.B2i32(bA == 17211488)
	if bA == 17211488 {
		j1 = bA
		j2 = j0
		goto bh
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	if gt != 0 {
		bA = gt
		goto dc
	}
	gu = gt
	gv = j0
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4012(m, d4, 17211488)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		h = d
		i = gu
		j = d3
		k = e
		l = gv
		n = c
		o = d4
		p = bz
		q = aI
		r = G
		s = F
		t = C
		u = g
		w = y
		x = z
		v = 5
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	j3 = bz + 20
	if d3&1 != 0 {
		goto dd
	}
	ox = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = ox
de:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	dB = d
	aq = c
	goto d
dd:
	j4 = j3
	goto de
bj:
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	if av == 0 {
		dv = d
		dw = av
		fQ = ag
		dx = e
		fR = aR
		dy = c
		fS = aS
		dz = at
		dA = au
		fT = G
		fU = f
		fV = F
		fW = C
		fX = g
		fZ = y
		f0 = z
		goto l
	}
	if av&3 != 0 {
		dv = d
		dw = av
		fQ = ag
		dx = e
		fR = aR
		dy = c
		fS = aS
		dz = at
		dA = au
		fT = G
		fU = f
		fV = F
		fW = C
		fX = g
		fZ = y
		f0 = z
		goto l
	}
	oz = *(*int32)(unsafe.Add(a, uint32(av)))
	if oz&31 != 12 {
		dv = d
		dw = av
		fQ = ag
		dx = e
		fR = aR
		dy = c
		fS = aS
		dz = at
		dA = au
		fT = G
		fU = f
		fV = F
		fW = C
		fX = g
		fZ = y
		f0 = z
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	j6 = j5 & -2
	bB = av
	d5 = j5
	gx = j6
	d6 = j6
	goto bk
bl:
	bC = gx
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = base.B2i32(bC == 17211488)
	if bC == 17211488 {
		j8 = bC
		j9 = j7
		goto bq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	if gy != 0 {
		bC = gy
		goto df
	}
	gz = gy
	gA = j7
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4012(m, d6, 17211488)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		h = d
		i = bB
		j = ag
		k = e
		l = d5
		n = c
		o = gz
		p = at
		q = au
		r = d6
		s = F
		t = gA
		u = g
		w = y
		x = z
		v = 6
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ka = bB + 20
	if d5&1 != 0 {
		goto dg
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = oF
dh:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	iX = d
	fY = e
	iY = c
	iZ = at
	i0 = au
	goto L
dg:
	kb = ka
	goto dh
bs:
	gC = gB
	goto bt
bu:
	kc = base.B2i32(aw != 3)
	if aw != 3 {
		ky = aT
		N = aU
		kz = kc
		kA = aw
		goto bG
	}
	gD = kc
	goto bv
bw:
	if aU != 0 {
		ef = aU
		eg = gD
		eh = aw
		goto K
	}
	kd = 0
	if kd < F {
		goto di
	}
	bD = -1
dj:
	ke = base.B2i32(0 < ah)
	if 0 < ah {
		goto dk
	}
	gE = kd - bD
dl:
	oJ = base.B2i32(0 <= gE)
	if 0 <= gE {
		ef = oJ
		eg = bD
		eh = ke
		goto K
	}
	d7 = c + 40
	gF = bD
	gG = ke
	goto bx
di:
	bD = 1
	goto dj
dk:
	gE = bD
	goto dl
by:
	d8 = 0
	oL = m.G1
	if oL == 2 {
		goto dm
	}
	d9 = d7
	gH = 9
	gI = d8
	bF = d8
	bG = d8
dn:
	oV = m.G1
	if oV == 2 {
		goto do
	}
	ea = d8
dp:
	o2 = m.G1
	if o2 == 0 {
		goto dq
	}
	eb = gH
dr:
	o4 = m.G1
	kf = 0
	if base.B2i32(o4 == kf)|base.B2i32(ea == kf) != 0 {
		goto ds
	}
	ai = gI
dt:
	o7 = m.G1
	if o7 != 0 {
		goto du
	}
	bH = ai & 3
dv:
	o8 = m.G1
	if o8 == 0 {
		goto dw
	}
	gJ = bH
	ec = bF
	ed = bG
dx:
	pa = m.G1
	if pa == 0 {
		goto dy
	}
	gL = gJ
dz:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(ea == 1) != 0 {
		goto dA
	}
dB:
	pd = m.G1
	if pd == 0 {
		goto dC
	}
	kj = gL
dD:
	pe = m.G1
	if pe == 0 {
		goto dE
	}
	gM = kj
	gN = ec
	gO = ed
M:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(ea == 2) != 0 {
		goto dF
	}
dG:
	pj = m.G1
	if pj == 0 {
		goto dH
	}
N:
	pt = m.G1
	if pt == 1 {
		h = d
		i = aT
		j = B
		k = e
		l = d7
		n = c
		o = gF
		p = D
		q = aV
		r = gG
		s = F
		t = ah
		u = g
		w = y
		x = z
		v = 7
		goto a
	}
	goto bz
dm:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 20
	oP = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	oR = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	oU = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	d9 = oQ
	gH = oU
	gI = oR
	bF = oS
	bG = oT
	goto dn
n:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = gT
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d9
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = gS
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 20
	goto N
do:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	ea = o1
	goto dp
dq:
	o3 = base.I32_div_u_s(gH+8, int32(9))
	eb = o3
	goto dr
ds:
	m.StepsLeft = b - 1
	o5 = Fn448(m, eb)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		gP = eb
		gQ = gI
		gR = bF
		gS = bG
		gT = 0
		goto n
	}
	ai = o5
	goto dt
du:
	bH = eb
	goto dv
dw:
	if bH != 0 {
		gM = bH
		gN = bF
		gO = bG
		goto M
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if o9&31 != 12 {
		gM = bH
		gN = bF
		gO = bG
		goto M
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	kh = kg & -2
	gJ = kh
	ec = kg
	ed = kh
	goto dx
dy:
	ee = gJ
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ee == 17211488 {
		kj = ee
		goto dD
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ee)+52))
	if gK != 0 {
		ee = gK
		goto dI
	}
	gL = gK
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn4012(m, ed, 17211488)
	a = m.M
	b = m.StepsLeft
	ki = 1
	pc = m.G1
	if pc == ki {
		gP = gL
		gQ = ai
		gR = ec
		gS = ed
		gT = ki
		goto n
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	kk = ai + 20
	if ec&1 == 0 {
		goto dJ
	}
	bI = kk
dK:
	pg = 1
	*(*uint16)(unsafe.Add(a, uint32(bI)+12)) = uint16(pg)
	*(*int64)(unsafe.Add(a, uint32(bI)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d9))) = ai
	goto N
dJ:
	pf = *(*int32)(unsafe.Add(a, uint32(kk)))
	bI = pf
	goto dK
dF:
	m.StepsLeft = b - 1
	Fn4013(m, ai, 16851929)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		gP = gM
		gQ = ai
		gR = gN
		gS = gO
		gT = 2
		goto n
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(gU)+16)) = 1
	pv = 65534
	*(*uint16)(unsafe.Add(a, uint32(gU)+12)) = uint16(pv)
	*(*int64)(unsafe.Add(a, uint32(gU)+4)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	AS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(B))) = AS
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	dB = d
	aq = c
	goto d
bB:
	px = *(*int32)(unsafe.Add(a, _consts[55]))
	bK = px
	goto bC
bD:
	pz = m.G1
	if pz == 2 {
		goto dL
	}
	ax = bK
	bL = S
	kl = S
dM:
	pH = m.G1
	if pH == 2 {
		goto dN
	}
	gW = S
dO:
	pO = m.G1
	if pO != 0 {
		goto dP
	}
	aW = base.B2i32(ax == 0)
dQ:
	pP = m.G1
	if pP == 0 {
		goto dR
	}
	ko = S
	ei = bL
	ej = aW
dS:
	pR = m.G1
	if pR == 0 {
		goto dT
	}
dU:
	pS = m.G1
	kq = 0
	if base.B2i32(pS == kq)|base.B2i32(gW == kq) != 0 {
		goto dV
	}
dW:
	pU = m.G1
	if pU == 0 {
		goto dX
	}
dY:
	pV = m.G1
	if pV == 0 {
		goto dZ
	}
	ek = ei
	el = ej
o:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(gW == 1) != 0 {
		goto d0
	}
d1:
	pZ = m.G1
	if pZ == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	p9 = m.G1
	if p9 == 1 {
		h = d
		i = bK
		j = B
		k = e
		l = ef
		n = c
		o = eg
		p = D
		q = aV
		r = eh
		s = F
		t = ah
		u = g
		w = y
		x = z
		v = 8
		goto a
	}
	gZ = kx
	goto bE
dL:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(gV)))
	pF = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	ax = pE
	bL = pG
	kl = pF
	goto dM
P:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = kw
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = ax
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(gY)+8)) = ku
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 12
	kx = 0
	goto O
dN:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	gW = pN
	goto dO
dP:
	aW = kl
	goto dQ
dR:
	if aW != 0 {
		ek = bL
		el = aW
		goto o
	}
	if ax&3 != 0 {
		ek = bL
		el = aW
		goto o
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if pQ&31 != 12 {
		ek = bL
		el = aW
		goto o
	}
	km = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	kn = km & -2
	ko = kn
	ei = km
	ej = kn
	goto dS
dT:
	gX = ko
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gX == 17211488 {
		goto dY
	}
	kp = *(*int32)(unsafe.Add(a, uint32(gX)+52))
	if kp != 0 {
		gX = kp
		goto d3
	}
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn4012(m, ej, 17211488)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		ku = ei
		kv = ej
		kw = 0
		goto P
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	kr = ax + 20
	if ei&1 != 0 {
		goto d4
	}
	pW = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = pW
d5:
	kx = ks
	goto O
d4:
	ks = kr
	goto d5
d0:
	m.StepsLeft = b - 1
	Fn4013(m, ax, 16851929)
	a = m.M
	b = m.StepsLeft
	kt = 1
	pY = m.G1
	if pY == kt {
		ku = ek
		kv = el
		kw = kt
		goto P
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	iX = d
	fY = e
	iY = c
	iZ = D
	i0 = aV
	goto L
bH:
	g0 = 0
	em = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if em == g0 {
		bM = g0
		en = ah
		goto Q
	}
	qc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	kB = qc * 9
	if 99999999 < uint32(em) {
		bM = kB
		en = ah
		goto Q
	}
	kC = kB
	kD = 100000000
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = kC - 1
	g1 = base.I32_div_u_s(kD, int32(10))
	qd = base.B2i32(uint32(em) < uint32(g1))
	if uint32(em) < uint32(g1) {
		kC = kE
		kD = g1
		goto d6
	}
	bM = kE
	en = qd
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eo == 0 {
		ep = g0
		g3 = en
		goto R
	}
	qe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kF = qe * 9
	if 99999999 < uint32(eo) {
		ep = kF
		g3 = en
		goto R
	}
	kG = kF
	kH = 100000000
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = kG - 1
	g2 = base.I32_div_u_s(kH, int32(10))
	qf = base.B2i32(uint32(eo) < uint32(g2))
	if uint32(eo) < uint32(g2) {
		kG = kI
		kH = g2
		goto d7
	}
	ep = kI
	g3 = qf
R:
	kJ = 18
	kK = bM - ep + kJ
	if bM <= ep {
		goto d8
	}
	kL = kK
d9:
	eq = kL
	g4 = bM
	er = c + 32
	g5 = kK
	g6 = g3
	goto bI
d8:
	kL = kJ
	goto d9
bJ:
	es = 0
	qh = m.G1
	if qh == 2 {
		goto ea
	}
	et = er
	g7 = eq
	g8 = es
	bO = es
	bP = es
eb:
	qr = m.G1
	if qr == 2 {
		goto ec
	}
	eu = es
ed:
	qy = m.G1
	if qy == 0 {
		goto ee
	}
	ev = g7
ef:
	qA = m.G1
	kM = 0
	if base.B2i32(qA == kM)|base.B2i32(eu == kM) != 0 {
		goto eg
	}
	aj = g8
eh:
	qD = m.G1
	if qD != 0 {
		goto ei
	}
	bQ = aj & 3
ej:
	qE = m.G1
	if qE == 0 {
		goto ek
	}
	g9 = bQ
	ew = bO
	ex = bP
el:
	qG = m.G1
	if qG == 0 {
		goto em
	}
	hb = g9
en:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(eu == 1) != 0 {
		goto eo
	}
ep:
	qJ = m.G1
	if qJ == 0 {
		goto eq
	}
	kQ = hb
er:
	qK = m.G1
	if qK == 0 {
		goto es
	}
	hc = kQ
	hd = ew
	he = ex
S:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(eu == 2) != 0 {
		goto et
	}
eu:
	qP = m.G1
	if qP == 0 {
		goto ev
	}
T:
	qZ = m.G1
	if qZ == 1 {
		h = d
		i = eq
		j = B
		k = e
		l = N
		n = c
		o = g4
		p = D
		q = er
		r = g5
		s = F
		t = g6
		u = g
		w = y
		x = z
		v = 9
		goto a
	}
	goto bK
ea:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 20
	ql = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(bN)))
	qn = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	et = qm
	g7 = qq
	g8 = qn
	bO = qo
	bP = qp
	goto eb
p:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = hj
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = et
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = hi
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 20
	goto T
ec:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	eu = qx
	goto ed
ee:
	qz = base.I32_div_u_s(g7+8, int32(9))
	ev = qz
	goto ef
eg:
	m.StepsLeft = b - 1
	qB = Fn448(m, ev)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		hf = ev
		hg = g8
		hh = bO
		hi = bP
		hj = 0
		goto p
	}
	aj = qB
	goto eh
ei:
	bQ = ev
	goto ej
ek:
	if bQ != 0 {
		hc = bQ
		hd = bO
		he = bP
		goto S
	}
	qF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if qF&31 != 12 {
		hc = bQ
		hd = bO
		he = bP
		goto S
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	kO = kN & -2
	g9 = kO
	ew = kN
	ex = kO
	goto el
em:
	ey = g9
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey == 17211488 {
		kQ = ey
		goto er
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ey)+52))
	if ha != 0 {
		ey = ha
		goto ew
	}
	hb = ha
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4012(m, ex, 17211488)
	a = m.M
	b = m.StepsLeft
	kP = 1
	qI = m.G1
	if qI == kP {
		hf = hb
		hg = aj
		hh = ew
		hi = ex
		hj = kP
		goto p
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	kR = aj + 20
	if ew&1 == 0 {
		goto ex
	}
	bR = kR
ey:
	qM = 1
	*(*uint16)(unsafe.Add(a, uint32(bR)+12)) = uint16(qM)
	*(*int64)(unsafe.Add(a, uint32(bR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(et))) = aj
	goto T
ex:
	qL = *(*int32)(unsafe.Add(a, uint32(kR)))
	bR = qL
	goto ey
et:
	m.StepsLeft = b - 1
	Fn4013(m, aj, 16851929)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		hf = hc
		hg = aj
		hh = hd
		hi = he
		hj = 2
		goto p
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	i1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i1
	hk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ne = int64(uint64(i1) >> 32)
	hl = base.I32_wrap_i64(ne)
	q1 = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = kS + q1 - 1
	q2 = base.B2i32(uint32(hm) < uint32(hk))
	if uint32(hm) < uint32(hk) {
		goto ez
	}
	bT = hm
eA:
	q3 = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	hn = q3 + kS
	q4 = base.B2i32(uint32(hn) < uint32(bT))
	if uint32(hn) < uint32(bT) {
		goto eB
	}
	kT = hn
eC:
	E = hl
	ho = bT
	ez = kT * 9
	hp = q4
	K = q2
	H = c + 32
	i2 = ne
	J = i1
	goto bM
ez:
	bT = hk
	goto eA
eB:
	kT = bT
	goto eC
bN:
	eA = 0
	q6 = m.G1
	if q6 == 2 {
		goto eD
	}
	eB = H
	hq = ez
	hr = eA
	bV = eA
	bW = eA
eE:
	rg = m.G1
	if rg == 2 {
		goto eF
	}
	eC = eA
eG:
	rn = m.G1
	if rn == 0 {
		goto eH
	}
	eD = hq
eI:
	rp = m.G1
	kU = 0
	if base.B2i32(rp == kU)|base.B2i32(eC == kU) != 0 {
		goto eJ
	}
	ak = hr
eK:
	rs = m.G1
	if rs != 0 {
		goto eL
	}
	bX = ak & 3
eM:
	rt = m.G1
	if rt == 0 {
		goto eN
	}
	hs = bX
	eE = bV
	eF = bW
eO:
	rv = m.G1
	if rv == 0 {
		goto eP
	}
	hu = hs
eQ:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(eC == 1) != 0 {
		goto eR
	}
eS:
	ry = m.G1
	if ry == 0 {
		goto eT
	}
	kY = hu
eU:
	rz = m.G1
	if rz == 0 {
		goto eV
	}
	hv = kY
	hw = eE
	hx = eF
U:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(eC == 2) != 0 {
		goto eW
	}
eX:
	rE = m.G1
	if rE == 0 {
		goto eY
	}
V:
	rO = m.G1
	if rO == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = ho
		p = D
		q = ez
		r = hp
		s = K
		t = H
		u = g
		w = i2
		x = J
		v = 10
		goto a
	}
	goto bO
eD:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 20
	ra = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ra)))
	rb = *(*int32)(unsafe.Add(a, uint32(bU)))
	rc = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	re = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	rf = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	eB = rb
	hq = rf
	hr = rc
	bV = rd
	bW = re
	goto eE
q:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = hC
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eB
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = hB
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 20
	goto V
eF:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 4
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	eC = rm
	goto eG
eH:
	ro = base.I32_div_u_s(hq+8, int32(9))
	eD = ro
	goto eI
eJ:
	m.StepsLeft = b - 1
	rq = Fn448(m, eD)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		hy = eD
		hz = hr
		hA = bV
		hB = bW
		hC = 0
		goto q
	}
	ak = rq
	goto eK
eL:
	bX = eD
	goto eM
eN:
	if bX != 0 {
		hv = bX
		hw = bV
		hx = bW
		goto U
	}
	ru = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ru&31 != 12 {
		hv = bX
		hw = bV
		hx = bW
		goto U
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	kW = kV & -2
	hs = kW
	eE = kV
	eF = kW
	goto eO
eP:
	eG = hs
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG == 17211488 {
		kY = eG
		goto eU
	}
	ht = *(*int32)(unsafe.Add(a, uint32(eG)+52))
	if ht != 0 {
		eG = ht
		goto eZ
	}
	hu = ht
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn4012(m, eF, 17211488)
	a = m.M
	b = m.StepsLeft
	kX = 1
	rx = m.G1
	if rx == kX {
		hy = hu
		hz = ak
		hA = eE
		hB = eF
		hC = kX
		goto q
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	kZ = ak + 20
	if eE&1 == 0 {
		goto e0
	}
	bY = kZ
e1:
	rB = 1
	*(*uint16)(unsafe.Add(a, uint32(bY)+12)) = uint16(rB)
	*(*int64)(unsafe.Add(a, uint32(bY)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(eB))) = ak
	goto V
e0:
	rA = *(*int32)(unsafe.Add(a, uint32(kZ)))
	bY = rA
	goto e1
eW:
	m.StepsLeft = b - 1
	Fn4013(m, ak, 16851929)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		hy = hv
		hz = ak
		hA = hw
		hB = hx
		hC = 2
		goto q
	}
	goto eX
eY:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	nf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = nf
	ng = int64(uint64(nf) >> 32)
	k0 = base.I32_wrap_i64(ng)
	rQ = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = 9
	R = k0
	aX = c + 16
	ay = rQ*k1 + k1
	i3 = ng
	goto bQ
bR:
	eH = 0
	rS = m.G1
	if rS == 2 {
		goto e2
	}
	eI = aX
	hD = ay
	hE = eH
	b1 = eH
	b2 = eH
e3:
	r2 = m.G1
	if r2 == 2 {
		goto e4
	}
	eJ = eH
e5:
	r9 = m.G1
	if r9 == 0 {
		goto e6
	}
	eK = hD
e7:
	sb = m.G1
	k2 = 0
	if base.B2i32(sb == k2)|base.B2i32(eJ == k2) != 0 {
		goto e8
	}
	al = hE
e9:
	se = m.G1
	if se != 0 {
		goto fa
	}
	b3 = al & 3
fb:
	sf = m.G1
	if sf == 0 {
		goto fc
	}
	hF = b3
	eL = b1
	eM = b2
fd:
	sh = m.G1
	if sh == 0 {
		goto fe
	}
	hH = hF
ff:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(eJ == 1) != 0 {
		goto fg
	}
fh:
	sk = m.G1
	if sk == 0 {
		goto fi
	}
	k6 = hH
fj:
	sl = m.G1
	if sl == 0 {
		goto fk
	}
	hI = k6
	hJ = eL
	hK = eM
W:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(eJ == 2) != 0 {
		goto fl
	}
fm:
	sq = m.G1
	if sq == 0 {
		goto fn
	}
X:
	sA = m.G1
	if sA == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = aX
		r = ay
		s = K
		t = H
		u = g
		w = i3
		x = J
		v = 11
		goto a
	}
	goto bS
e2:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 20
	rW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(b0)))
	rY = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	rZ = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	r1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	eI = rX
	hD = r1
	hE = rY
	b1 = rZ
	b2 = r0
	goto e3
r:
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = hP
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 4
	sw = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eI
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = hO
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 20
	goto X
e4:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	eJ = r8
	goto e5
e6:
	sa = base.I32_div_u_s(hD+8, int32(9))
	eK = sa
	goto e7
e8:
	m.StepsLeft = b - 1
	sc = Fn448(m, eK)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		hL = eK
		hM = hE
		hN = b1
		hO = b2
		hP = 0
		goto r
	}
	al = sc
	goto e9
fa:
	b3 = eK
	goto fb
fc:
	if b3 != 0 {
		hI = b3
		hJ = b1
		hK = b2
		goto W
	}
	sg = *(*int32)(unsafe.Add(a, uint32(al)))
	if sg&31 != 12 {
		hI = b3
		hJ = b1
		hK = b2
		goto W
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	k4 = k3 & -2
	hF = k4
	eL = k3
	eM = k4
	goto fd
fe:
	eN = hF
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN == 17211488 {
		k6 = eN
		goto fj
	}
	hG = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	if hG != 0 {
		eN = hG
		goto fo
	}
	hH = hG
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn4012(m, eM, 17211488)
	a = m.M
	b = m.StepsLeft
	k5 = 1
	sj = m.G1
	if sj == k5 {
		hL = hH
		hM = al
		hN = eL
		hO = eM
		hP = k5
		goto r
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	k7 = al + 20
	if eL&1 == 0 {
		goto fp
	}
	b4 = k7
fq:
	sn = 1
	*(*uint16)(unsafe.Add(a, uint32(b4)+12)) = uint16(sn)
	*(*int64)(unsafe.Add(a, uint32(b4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(eI))) = al
	goto X
fp:
	sm = *(*int32)(unsafe.Add(a, uint32(k7)))
	b4 = sm
	goto fq
fl:
	m.StepsLeft = b - 1
	Fn4013(m, al, 16851929)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		hL = hI
		hM = al
		hN = hJ
		hO = hK
		hP = 2
		goto r
	}
	goto fm
fn:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	nh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nh
	L = nh
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn531(m, E, R, D, d)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = aX
		r = ay
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 12
		goto a
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	sF = Fn522(m, E, 2, 0)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = aX
		r = ay
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 13
		goto a
	}
	b6 = sF
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn532(m, R, E, d)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = b6
		r = ay
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 14
		goto a
	}
	goto b0
b1:
	hQ = 0
	sK = m.G1
	if sK == 2 {
		goto fr
	}
	k9 = hQ
	la = hQ
fs:
	sR = m.G1
	if sR == 2 {
		goto ft
	}
	eO = hQ
fu:
	sY = m.G1
	if sY == 0 {
		goto fv
	}
	eP = k9
	eQ = la
fw:
	s3 = m.G1
	ld = 0
	if base.B2i32(s3 == ld)|base.B2i32(eO == ld) != 0 {
		goto fx
	}
	eT = eP
fy:
	tE = m.G1
	if tE != 0 {
		goto fz
	}
	eU = base.B2i32(eT != 2)
fA:
	tF = m.G1
	if tF == 0 {
		goto fB
	}
	eV = eT
	eW = eU
fC:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(eO == 1) != 0 {
		goto fD
	}
	lw = eV
fE:
	lx = 0
	uz = m.G1
	if uz == lx {
		e6 = lx
		goto e
	}
	a0 = lw
	ly = eW
fF:
	lz = 1
	uA = m.G1
	if base.B2i32(uA == 0)&(a0&lz) != 0 {
		e6 = a0 >> (uint(lz) % 32)
		goto e
	}
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(eO == 2) != 0 {
		goto fG
	}
	lF = a0
fH:
	u5 = m.G1
	if u5 == 0 {
		e6 = lF
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	vf = m.G1
	if vf == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = b6
		r = ay
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 15
		goto a
	}
	P = e6
	goto b2
fr:
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN - 8
	sO = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(sO)))
	sP = *(*int32)(unsafe.Add(a, uint32(k8)))
	sQ = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	k9 = sP
	la = sQ
	goto fs
s:
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = h3
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 4
	vb = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = h1
	*(*int32)(unsafe.Add(a, uint32(lG)+4)) = h2
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 8
	e6 = 0
	goto e
ft:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	eO = sX
	goto fu
fv:
	sZ = m.G0
	lb = 16
	hR = sZ - lb
	m.G0 = hR
	lc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = lc
	s0 = *(*int32)(unsafe.Add(a, uint32(lc+28)))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0+8)))
	m.G0 = hR + lb
	s2 = *(*int32)(unsafe.Add(a, _consts[49]))
	eP = s1
	eQ = s2
	goto fw
fx:
	le = 0
	s4 = m.G1
	if s4 == 2 {
		goto fI
	}
	eR = eP
	eS = eQ
	lf = le
fJ:
	tc = m.G1
	if tc == 2 {
		goto fK
	}
	lg = le
fL:
	tj = m.G1
	if tj == 0 {
		goto fM
	}
	b7 = lf
fN:
	tl = m.G1
	li = 0
	if base.B2i32(tl == li)|base.B2i32(lg == li) != 0 {
		goto fO
	}
	hT = eR
fP:
	to = m.G1
	if to == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	tD = m.G1
	if tD == 1 {
		h1 = eP
		h2 = eQ
		h3 = 0
		goto s
	}
	eT = ll
	goto fy
fI:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 12
	s8 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	ta = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	eR = s9
	eS = ta
	lf = tb
	goto fJ
fR:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = 0
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 4
	tz = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = eR
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(hV)+8)) = b7
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 12
	ll = 0
	goto Y
fK:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	lg = ti
	goto fL
fM:
	tk = m.G0
	lh = tk - 16
	m.G0 = lh
	b7 = lh
	goto fN
fO:
	m.StepsLeft = b - 1
	tm = Fn4014(m, eR, 18088032)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		goto fR
	}
	hT = tm
	goto fP
fQ:
	if eS == 3249 {
		goto fS
	}
	tr = *(*int32)(unsafe.Add(a, uint32(hT+24)))
	lj = *(*int32)(unsafe.Add(a, uint32(tr+48)))
	if lj == 0 {
		hU = 2
		goto Z
	}
	m.StepsLeft = b - 1
	ts = Fn7967(m, lj, eS, b7+12)
	a = m.M
	b = m.StepsLeft
	tt = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if ts != 0 {
		goto fT
	}
	lk = 2
fU:
	hU = lk
Z:
	m.G0 = b7 + 16
	ll = hU
	goto Y
fS:
	tp = *(*int32)(unsafe.Add(a, uint32(hT+24)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp+52)))
	hU = tq
	goto Z
fT:
	lk = tt
	goto fU
fz:
	eU = eQ
	goto fA
fB:
	if eU != 0 {
		a0 = eT
		ly = eU
		goto fF
	}
	tG = m.G0
	lm = 16
	hW = tG - lm
	m.G0 = hW
	ln = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = ln
	tH = *(*int32)(unsafe.Add(a, uint32(ln+28)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH+8)))
	m.G0 = hW + lm
	tJ = *(*int32)(unsafe.Add(a, _consts[49]))
	eV = tI
	eW = tJ
	goto fC
fD:
	hX = 0
	tL = m.G1
	if tL == 2 {
		goto fV
	}
	Z = eV
	b9 = eW
	az = 1
	lo = hX
	aY = hX
fW:
	tV = m.G1
	if tV == 2 {
		goto fX
	}
	ca = hX
fY:
	t2 = m.G1
	if t2 != 0 {
		goto fZ
	}
	cb = base.B2i32(Z == 0)
f0:
	t3 = m.G1
	if t3 == 0 {
		goto f1
	}
	hZ = cb
f2:
	t5 = m.G1
	lp = 0
	if base.B2i32(t5 == lp)|base.B2i32(ca == lp) != 0 {
		goto f3
	}
	aZ = hZ
f4:
	t8 = m.G1
	if t8 == 0 {
		goto f5
	}
	aA = Z
	cc = aY
f6:
	ua = m.G1
	if ua|cc == 0 {
		goto f7
	}
	uc = m.G1
	if aA != 0 {
		goto f8
	}
	lr = 1
f9:
	if lr != 0 {
		goto ga
	}
	eX = aA
gb:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(ca == 2) != 0 {
		goto gc
	}
	lt = eX
gd:
	lu = lt
ge:
	ul = m.G1
	if ul == 0 {
		goto gf
	}
	cd = lu
	eY = aZ
	eZ = cc
t:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(ca == 3) != 0 {
		goto gg
	}
gh:
	uo = m.G1
	if uo == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lv = 1
	uy = m.G1
	if uy == lv {
		h1 = eV
		h2 = eW
		h3 = lv
		goto s
	}
	lw = e4
	goto fE
fV:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 20
	tP = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(tP)))
	tQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	tR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	tT = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	Z = tQ
	b9 = tU
	az = tR
	lo = tS
	aY = tT
	goto fW
g:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = e3
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = e0
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = e2
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 20
	e4 = 0
	goto f
fX:
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 4
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	ca = t1
	goto fY
fZ:
	cb = lo
	goto f0
f1:
	if cb != 0 {
		cd = Z
		eY = cb
		eZ = aY
		goto t
	}
	if Z&3 != 0 {
		cd = Z
		eY = cb
		eZ = aY
		goto t
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	hY = t4 & 8
	if hY != 0 {
		cd = Z
		eY = hY
		eZ = aY
		goto t
	}
	hZ = hY
	goto f2
f3:
	m.StepsLeft = b - 1
	t6 = Fn4014(m, Z, 18088032)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		e0 = Z
		e1 = hZ
		e2 = aY
		e3 = 0
		goto g
	}
	aZ = t6
	goto f4
f5:
	lq = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	if b9 != 3249 {
		t9 = *(*int32)(unsafe.Add(a, uint32(lq+48)))
		aA = t9
		cc = base.B2i32(az != 2)
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(lq+52))) = az
	e4 = az
	goto f
f7:
	if aA == 0 {
		lu = aA
		goto ge
	}
	m.StepsLeft = b - 1
	ub = Fn7970(m, aA, b9)
	a = m.M
	b = m.StepsLeft
	e4 = az
	goto f
f8:
	lr = uc
	goto f9
ga:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(ca == 1) != 0 {
		goto gj
	}
	h0 = aA
gk:
	ug = m.G1
	if ug == 0 {
		goto gl
	}
gm:
	eX = h0
	goto gb
gj:
	m.StepsLeft = b - 1
	ue = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	ls = 1
	uf = m.G1
	if uf == ls {
		e0 = aA
		e1 = aZ
		e2 = cc
		e3 = ls
		goto g
	}
	h0 = ue
	goto gk
gl:
	uh = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	*(*int32)(unsafe.Add(a, uint32(uh+48))) = h0
	goto gm
gc:
	m.StepsLeft = b - 1
	uj = Fn7968(m, eX, b9, az)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		e0 = eX
		e1 = aZ
		e2 = cc
		e3 = 2
		goto g
	}
	lt = uj
	goto gd
gf:
	e4 = az
	goto f
gg:
	m.StepsLeft = b - 1
	Fn4095(m, cd)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		e0 = cd
		e1 = eY
		e2 = eZ
		e3 = 3
		goto g
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	uC = m.G1
	if uC == 2 {
		goto gn
	}
	e5 = a0
gp:
	uJ = m.G1
	uK = m.G1
	if uK == 2 {
		goto gq
	}
	lA = 0
gr:
	if base.B2i32(uJ == 0)|base.B2i32(lA == 0) != 0 {
		goto gs
	}
	lC = e5
gt:
	uT = m.G1
	if uT == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	u4 = m.G1
	if u4 == 1 {
		h1 = a0
		h2 = ly
		h3 = 2
		goto s
	}
	lF = lE
	goto fH
gn:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 4
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	e5 = uI
	goto gp
gv:
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = lB
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	lD = 4
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + lD
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = e5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + lD
	lE = 0
	goto aa
gq:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	lA = uQ
	goto gr
gs:
	lB = 0
	m.StepsLeft = b - 1
	uR = Fn5919(m, e5, lB)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		goto gv
	}
	lC = uR
	goto gt
gu:
	lE = lC
	goto aa
b3:
	cf = 0
	vh = m.G1
	if vh == 2 {
		goto gw
	}
	cg = cf
	lH = cf
	lI = cf
gx:
	vp = m.G1
	if vp == 2 {
		goto gy
	}
	e7 = cf
gz:
	vw = m.G1
	if vw == 0 {
		goto gA
	}
	lJ = cf
	e8 = lH
	e9 = lI
gB:
	vz = m.G1
	if vz == 0 {
		goto gC
	}
	fa = cg
gD:
	vA = m.G1
	lL = 0
	if base.B2i32(vA == lL)|base.B2i32(e7 == lL) != 0 {
		goto gE
	}
	lM = fa
gF:
	vD = m.G1
	if vD == 0 {
		goto u
	}
	fb = lM
gG:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(e7 == 1) != 0 {
		goto gH
	}
	h5 = fb
gI:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(e7 == 2) != 0 {
		goto gJ
	}
u:
	vT = m.G1
	if vT == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = b6
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 16
		goto a
	}
	goto b4
gw:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 12
	vl = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(vl)))
	vm = *(*int32)(unsafe.Add(a, uint32(h4)))
	vn = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	cg = vm
	lH = vo
	lI = vn
	goto gx
v:
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = h7
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO + 4
	vP = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = h6
	*(*int32)(unsafe.Add(a, uint32(h8)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(h8)+8)) = e8
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 12
	goto u
gy:
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs - 4
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	e7 = vv
	goto gz
gA:
	m.StepsLeft = b - 1
	vx = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	vy = *(*int32)(unsafe.Add(a, _consts[49]))
	lJ = base.B2i32(1073741823 < uint32(cg))
	e8 = vx
	e9 = vy
	goto gB
gC:
	if lJ != 0 {
		fb = cg
		goto gG
	}
	lK = 1
	fa = cg<<(uint(lK)%32) | lK
	goto gD
gE:
	m.StepsLeft = b - 1
	vB = Fn8114(m, e8, e9, fa)
	a = m.M
	b = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		h6 = fa
		h7 = 0
		goto v
	}
	lM = vB
	goto gF
gH:
	m.StepsLeft = b - 1
	vF = Fn3261(m, fb)
	a = m.M
	b = m.StepsLeft
	lN = 1
	vG = m.G1
	if vG == lN {
		h6 = fb
		h7 = lN
		goto v
	}
	h5 = vF
	goto gI
gJ:
	m.StepsLeft = b - 1
	vI = Fn8114(m, e8, e9, h5)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		h6 = h5
		h7 = 2
		goto v
	}
	goto u
b5:
	I = b6
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn534(m, I, D, R, -1)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 17
		goto a
	}
	goto b8
b9:
	fc = 0
	vY = m.G1
	if vY == 2 {
		goto gK
	}
	ch = P
	lO = fc
	lP = fc
gL:
	v6 = m.G1
	if v6 == 2 {
		goto gM
	}
	fd = fc
gN:
	wd = m.G1
	if wd == 0 {
		goto gO
	}
	lQ = fc
	fe = lO
	ff = lP
gP:
	wg = m.G1
	if wg == 0 {
		goto gQ
	}
	fg = ch
gR:
	wh = m.G1
	lS = 0
	if base.B2i32(wh == lS)|base.B2i32(fd == lS) != 0 {
		goto gS
	}
	lT = fg
gT:
	wk = m.G1
	if wk == 0 {
		goto w
	}
	fh = lT
gU:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(fd == 1) != 0 {
		goto gV
	}
	ia = fh
gW:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(fd == 2) != 0 {
		goto gX
	}
w:
	wA = m.G1
	if wA == 1 {
		h = d
		i = E
		j = B
		k = e
		l = N
		n = c
		o = R
		p = D
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 18
		goto a
	}
	goto ca
gK:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 12
	v2 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(h9)))
	v4 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	ch = v3
	lO = v5
	lP = v4
	goto gL
x:
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = ic
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 4
	ww = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ib
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = fe
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + 12
	goto w
gM:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 4
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	fd = wc
	goto gN
gO:
	m.StepsLeft = b - 1
	we = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	wf = *(*int32)(unsafe.Add(a, _consts[49]))
	lQ = base.B2i32(1073741823 < uint32(ch))
	fe = we
	ff = wf
	goto gP
gQ:
	if lQ != 0 {
		fh = ch
		goto gU
	}
	lR = 1
	fg = ch<<(uint(lR)%32) | lR
	goto gR
gS:
	m.StepsLeft = b - 1
	wi = Fn8114(m, fe, ff, fg)
	a = m.M
	b = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		ib = fg
		ic = 0
		goto x
	}
	lT = wi
	goto gT
gV:
	m.StepsLeft = b - 1
	wm = Fn3261(m, fh)
	a = m.M
	b = m.StepsLeft
	lU = 1
	wn = m.G1
	if wn == lU {
		ib = fh
		ic = lU
		goto x
	}
	ia = wm
	goto gW
gX:
	m.StepsLeft = b - 1
	wp = Fn8114(m, fe, ff, ia)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		ib = ia
		ic = 2
		goto x
	}
	goto w
cb:
	if N != 0 {
		a3 = E
		cB = N
		cC = R
		cD = D
		goto b
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(I)+12)))
	if fi == 1 {
		a3 = E
		cB = N
		cC = fi
		cD = D
		goto b
	}
	if fi == 65535 {
		a3 = E
		cB = N
		cC = fi
		cD = D
		goto b
	}
	lV = 0
	wC = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	if lV < wC {
		goto gY
	}
	fj = -1
gZ:
	lW = lV - fj
	lX = int32(*(*int16)(unsafe.Add(a, uint32(D)+12)))
	lY = base.B2i32(0 < lX)
	if 0 < lX {
		goto g0
	}
	lZ = lW
g1:
	if 0 <= lZ {
		a3 = E
		cB = lW
		cC = fj
		cD = lY
		goto b
	}
	wD = *(*int32)(unsafe.Add(a, uint32(E)))
	l5 = 9
	fk = c + 16
	fl = wD*l5 + l5
	ci = lY
	goto cc
gY:
	fj = 1
	goto gZ
g0:
	lZ = fj
	goto g1
cd:
	fm = 0
	wF = m.G1
	if wF == 2 {
		goto g2
	}
	fn = fk
	ie = fl
	ig = fm
	ck = fm
	cl = fm
g3:
	wP = m.G1
	if wP == 2 {
		goto g4
	}
	fo = fm
g5:
	wW = m.G1
	if wW == 0 {
		goto g6
	}
	fp = ie
g7:
	wY = m.G1
	l6 = 0
	if base.B2i32(wY == l6)|base.B2i32(fo == l6) != 0 {
		goto g8
	}
	am = ig
g9:
	w1 = m.G1
	if w1 != 0 {
		goto ha
	}
	cm = am & 3
hb:
	w2 = m.G1
	if w2 == 0 {
		goto hc
	}
	ih = cm
	fq = ck
	fr = cl
hd:
	w4 = m.G1
	if w4 == 0 {
		goto he
	}
	ij = ih
hf:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(fo == 1) != 0 {
		goto hg
	}
hh:
	w7 = m.G1
	if w7 == 0 {
		goto hi
	}
	ma = ij
hj:
	w8 = m.G1
	if w8 == 0 {
		goto hk
	}
	ik = ma
	il = fq
	im = fr
ab:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(fo == 2) != 0 {
		goto hl
	}
hm:
	xd = m.G1
	if xd == 0 {
		goto hn
	}
ac:
	xn = m.G1
	if xn == 1 {
		h = d
		i = E
		j = B
		k = e
		l = fk
		n = c
		o = fl
		p = ci
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 19
		goto a
	}
	goto ce
g2:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 20
	wJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wK = *(*int32)(unsafe.Add(a, uint32(cj)))
	wL = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	wN = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	wO = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fn = wK
	ie = wO
	ig = wL
	ck = wM
	cl = wN
	goto g3
y:
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = ir
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 4
	xj = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fn
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = io
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = ip
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = iq
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 20
	goto ac
g4:
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS - 4
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	fo = wV
	goto g5
g6:
	wX = base.I32_div_u_s(ie+8, int32(9))
	fp = wX
	goto g7
g8:
	m.StepsLeft = b - 1
	wZ = Fn448(m, fp)
	a = m.M
	b = m.StepsLeft
	w0 = m.G1
	if w0 == 1 {
		in = fp
		io = ig
		ip = ck
		iq = cl
		ir = 0
		goto y
	}
	am = wZ
	goto g9
ha:
	cm = fp
	goto hb
hc:
	if cm != 0 {
		ik = cm
		il = ck
		im = cl
		goto ab
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if w3&31 != 12 {
		ik = cm
		il = ck
		im = cl
		goto ab
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	l8 = l7 & -2
	ih = l8
	fq = l7
	fr = l8
	goto hd
he:
	fs = ih
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fs == 17211488 {
		ma = fs
		goto hj
	}
	ii = *(*int32)(unsafe.Add(a, uint32(fs)+52))
	if ii != 0 {
		fs = ii
		goto ho
	}
	ij = ii
	goto hf
hg:
	m.StepsLeft = b - 1
	Fn4012(m, fr, 17211488)
	a = m.M
	b = m.StepsLeft
	l9 = 1
	w6 = m.G1
	if w6 == l9 {
		in = ij
		io = am
		ip = fq
		iq = fr
		ir = l9
		goto y
	}
	goto hh
hi:
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	mb = am + 20
	if fq&1 == 0 {
		goto hp
	}
	cn = mb
hq:
	xa = 1
	*(*uint16)(unsafe.Add(a, uint32(cn)+12)) = uint16(xa)
	*(*int64)(unsafe.Add(a, uint32(cn)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(fn))) = am
	goto ac
hp:
	w9 = *(*int32)(unsafe.Add(a, uint32(mb)))
	cn = w9
	goto hq
hl:
	m.StepsLeft = b - 1
	Fn4013(m, am, 16851929)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == 1 {
		in = ik
		io = am
		ip = il
		iq = im
		ir = 2
		goto y
	}
	goto hm
hn:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(I)+12)))
	if mc == 1 {
		goto z
	}
	if mc == 65535 {
		goto z
	}
	md = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if md == 65535 {
		goto z
	}
	if md != 1 {
		goto hr
	}
z:
	me = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(mf) < uint32(me) {
		goto hs
	}
	mg = mf
ht:
	ml = mg
hu:
	mm = 9
	a1 = c + 8
	aa = ml*mm + mm
	goto cg
hr:
	is = *(*int32)(unsafe.Add(a, uint32(I)+8))
	it = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if it < is {
		goto hv
	}
	mh = it
hw:
	xp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mi = is - xp
	xq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = it - xq
	if mi < mj {
		goto hx
	}
	mk = mj
hy:
	ml = mh - mk
	goto hu
hs:
	mg = me
	goto ht
hv:
	mh = is
	goto hw
hx:
	mk = mi
	goto hy
ch:
	ft = 0
	xs = m.G1
	if xs == 2 {
		goto hz
	}
	fu = a1
	iu = aa
	iv = ft
	cq = ft
	cr = ft
hA:
	xC = m.G1
	if xC == 2 {
		goto hB
	}
	fv = ft
hC:
	xJ = m.G1
	if xJ == 0 {
		goto hD
	}
	fw = iu
hE:
	xL = m.G1
	mn = 0
	if base.B2i32(xL == mn)|base.B2i32(fv == mn) != 0 {
		goto hF
	}
	an = iv
hG:
	xO = m.G1
	if xO != 0 {
		goto hH
	}
	cs = an & 3
hI:
	xP = m.G1
	if xP == 0 {
		goto hJ
	}
	iw = cs
	fx = cq
	fy = cr
hK:
	xR = m.G1
	if xR == 0 {
		goto hL
	}
	iy = iw
hM:
	xS = m.G1
	if base.B2i32(xS == 0)|base.B2i32(fv == 1) != 0 {
		goto hN
	}
hO:
	xU = m.G1
	if xU == 0 {
		goto hP
	}
	mr = iy
hQ:
	xV = m.G1
	if xV == 0 {
		goto hR
	}
	iz = mr
	iA = fx
	iB = fy
ad:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(fv == 2) != 0 {
		goto hS
	}
hT:
	x0 = m.G1
	if x0 == 0 {
		goto hU
	}
ae:
	ya = m.G1
	if ya == 1 {
		h = d
		i = E
		j = B
		k = e
		l = a1
		n = c
		o = aa
		p = ci
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 20
		goto a
	}
	goto ci
hz:
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv - 20
	xw = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(xw)))
	xx = *(*int32)(unsafe.Add(a, uint32(cp)))
	xy = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	xz = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	xA = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	xB = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fu = xx
	iu = xB
	iv = xy
	cq = xz
	cr = xA
	goto hA
A:
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = iG
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 4
	x6 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = fu
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = iD
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = iE
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = iF
	x7 = m.G2
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = x9 + 20
	goto ae
hB:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	fv = xI
	goto hC
hD:
	xK = base.I32_div_u_s(iu+8, int32(9))
	fw = xK
	goto hE
hF:
	m.StepsLeft = b - 1
	xM = Fn448(m, fw)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		iC = fw
		iD = iv
		iE = cq
		iF = cr
		iG = 0
		goto A
	}
	an = xM
	goto hG
hH:
	cs = fw
	goto hI
hJ:
	if cs != 0 {
		iz = cs
		iA = cq
		iB = cr
		goto ad
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if xQ&31 != 12 {
		iz = cs
		iA = cq
		iB = cr
		goto ad
	}
	mo = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mp = mo & -2
	iw = mp
	fx = mo
	fy = mp
	goto hK
hL:
	fz = iw
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fz == 17211488 {
		mr = fz
		goto hQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(fz)+52))
	if ix != 0 {
		fz = ix
		goto hV
	}
	iy = ix
	goto hM
hN:
	m.StepsLeft = b - 1
	Fn4012(m, fy, 17211488)
	a = m.M
	b = m.StepsLeft
	mq = 1
	xT = m.G1
	if xT == mq {
		iC = iy
		iD = an
		iE = fx
		iF = fy
		iG = mq
		goto A
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	ms = an + 20
	if fx&1 == 0 {
		goto hW
	}
	ct = ms
hX:
	xX = 1
	*(*uint16)(unsafe.Add(a, uint32(ct)+12)) = uint16(xX)
	*(*int64)(unsafe.Add(a, uint32(ct)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(fu))) = an
	goto ae
hW:
	xW = *(*int32)(unsafe.Add(a, uint32(ms)))
	ct = xW
	goto hX
hS:
	m.StepsLeft = b - 1
	Fn4013(m, an, 16851929)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		iC = iz
		iD = an
		iE = iA
		iF = iB
		iG = 2
		goto A
	}
	goto hT
hU:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	cv = 0
	yc = m.G1
	if yc == 2 {
		goto hY
	}
	cw = cv
	mt = cv
	mu = cv
hZ:
	yk = m.G1
	if yk == 2 {
		goto h0
	}
	fA = cv
h1:
	yr = m.G1
	if yr == 0 {
		goto h2
	}
	mv = cv
	fB = mt
	fC = mu
h3:
	yu = m.G1
	if yu == 0 {
		goto h4
	}
	fD = cw
h5:
	yv = m.G1
	mx = 0
	if base.B2i32(yv == mx)|base.B2i32(fA == mx) != 0 {
		goto h6
	}
	my = fD
h7:
	yy = m.G1
	if yy == 0 {
		goto B
	}
	fE = my
h8:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(fA == 1) != 0 {
		goto h9
	}
	iI = fE
ia:
	yC = m.G1
	if base.B2i32(yC == 0)|base.B2i32(fA == 2) != 0 {
		goto ib
	}
B:
	yO = m.G1
	if yO == 1 {
		h = d
		i = E
		j = B
		k = e
		l = a1
		n = c
		o = aa
		p = ci
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 21
		goto a
	}
	goto ck
hY:
	yd = m.G2
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yf - 12
	yg = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(yg)))
	yh = *(*int32)(unsafe.Add(a, uint32(iH)))
	yi = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	yj = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	cw = yh
	mt = yj
	mu = yi
	goto hZ
C:
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = iK
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 4
	yK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iJ
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(iL)+8)) = fB
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 12
	goto B
h0:
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn - 4
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	fA = yq
	goto h1
h2:
	m.StepsLeft = b - 1
	ys = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	yt = *(*int32)(unsafe.Add(a, _consts[49]))
	mv = base.B2i32(1073741823 < uint32(cw))
	fB = ys
	fC = yt
	goto h3
h4:
	if mv != 0 {
		fE = cw
		goto h8
	}
	mw = 1
	fD = cw<<(uint(mw)%32) | mw
	goto h5
h6:
	m.StepsLeft = b - 1
	yw = Fn8114(m, fB, fC, fD)
	a = m.M
	b = m.StepsLeft
	yx = m.G1
	if yx == 1 {
		iJ = fD
		iK = 0
		goto C
	}
	my = yw
	goto h7
h9:
	m.StepsLeft = b - 1
	yA = Fn3261(m, fE)
	a = m.M
	b = m.StepsLeft
	mz = 1
	yB = m.G1
	if yB == mz {
		iJ = fE
		iK = mz
		goto C
	}
	iI = yA
	goto ia
ib:
	m.StepsLeft = b - 1
	yD = Fn8114(m, fB, fC, iI)
	a = m.M
	b = m.StepsLeft
	yE = m.G1
	if yE == 1 {
		iJ = iI
		iK = 2
		goto C
	}
	goto B
cl:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = yQ
	goto cm
cn:
	cx = 0
	yS = m.G1
	if yS == 2 {
		goto ic
	}
	mA = cx
	cy = cx
	cz = cx
id:
	y0 = m.G1
	if y0 == 2 {
		goto ie
	}
	iN = cx
ig:
	y7 = m.G1
	if y7 == 0 {
		goto ih
	}
	iO = cx
	aJ = mA
ii:
	y8 = m.G1
	if y8 == 0 {
		goto ij
	}
	mE = iO
	fF = cy
	fG = cz
ik:
	za = m.G1
	if za == 0 {
		goto il
	}
im:
	zb = m.G1
	mG = 0
	if base.B2i32(zb == mG)|base.B2i32(iN == mG) != 0 {
		goto in
	}
io:
	zd = m.G1
	if zd == 0 {
		goto ip
	}
iq:
	ze = m.G1
	if ze == 0 {
		goto ir
	}
	fH = fF
	fI = fG
D:
	zg = m.G1
	if base.B2i32(zg == 0)|base.B2i32(iN == 1) != 0 {
		goto is
	}
it:
	zi = m.G1
	if zi == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	zs = m.G1
	if zs == 1 {
		h = d
		i = E
		j = B
		k = e
		l = a1
		n = c
		o = aa
		p = ao
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 22
		goto a
	}
	aK = mN
	goto co
ic:
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV - 12
	yW = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(yW)))
	yX = *(*int32)(unsafe.Add(a, uint32(iM)))
	yY = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	yZ = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	mA = yX
	cy = yZ
	cz = yY
	goto id
ag:
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = mM
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn + 4
	zo = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = aJ
	*(*int32)(unsafe.Add(a, uint32(iQ)+4)) = mL
	*(*int32)(unsafe.Add(a, uint32(iQ)+8)) = mK
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 12
	mN = 0
	goto af
ie:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 4
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	iN = y6
	goto ig
ih:
	mB = *(*int32)(unsafe.Add(a, _consts[56]))
	iO = base.B2i32(mB == 0)
	aJ = mB
	goto ii
ij:
	if iO != 0 {
		fH = cy
		fI = cz
		goto D
	}
	if aJ&3 != 0 {
		fH = cy
		fI = cz
		goto D
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y9&31 != 12 {
		fH = cy
		fI = cz
		goto D
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	mD = mC & -2
	mE = mD
	fF = mD
	fG = mC
	goto ik
il:
	iP = mE
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iP == 17211488 {
		goto iq
	}
	mF = *(*int32)(unsafe.Add(a, uint32(iP)+52))
	if mF != 0 {
		iP = mF
		goto iv
	}
	goto im
in:
	m.StepsLeft = b - 1
	Fn4012(m, fF, 17211488)
	a = m.M
	b = m.StepsLeft
	zc = m.G1
	if zc == 1 {
		mK = fF
		mL = fG
		mM = 0
		goto ag
	}
	goto io
ip:
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	mH = aJ + 20
	if fG&1 != 0 {
		goto iw
	}
	zf = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = zf
ix:
	mN = mI
	goto af
iw:
	mI = mH
	goto ix
is:
	m.StepsLeft = b - 1
	Fn4013(m, aJ, 16851929)
	a = m.M
	b = m.StepsLeft
	mJ = 1
	zh = m.G1
	if zh == mJ {
		mK = fH
		mL = fI
		mM = mJ
		goto ag
	}
	goto it
iu:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn534(m, ao, E, aK, -1)
	a = m.M
	b = m.StepsLeft
	zu = m.G1
	if zu == 1 {
		h = d
		i = E
		j = B
		k = e
		l = aK
		n = c
		o = aa
		p = ao
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 23
		goto a
	}
	goto cq
cr:
	zw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = zw
	goto cs
ct:
	mO = 1
	m.StepsLeft = b - 1
	Fn534(m, a2, I, d, mO)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == mO {
		h = d
		i = a2
		j = B
		k = e
		l = aK
		n = c
		o = aa
		p = ao
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 24
		goto a
	}
	goto cu
cv:
	fJ = 0
	zA = m.G1
	if zA == 2 {
		goto iy
	}
	cA = P
	mP = fJ
	mQ = fJ
iz:
	zI = m.G1
	if zI == 2 {
		goto iA
	}
	fK = fJ
iB:
	zP = m.G1
	if zP == 0 {
		goto iC
	}
	mR = fJ
	fL = mP
	fM = mQ
iD:
	zS = m.G1
	if zS == 0 {
		goto iE
	}
	fN = cA
iF:
	zT = m.G1
	mT = 0
	if base.B2i32(zT == mT)|base.B2i32(fK == mT) != 0 {
		goto iG
	}
	mU = fN
iH:
	zW = m.G1
	if zW == 0 {
		goto E
	}
	fO = mU
iI:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(fK == 1) != 0 {
		goto iJ
	}
	iS = fO
iK:
	z0 = m.G1
	if base.B2i32(z0 == 0)|base.B2i32(fK == 2) != 0 {
		goto iL
	}
E:
	Ac = m.G1
	if Ac == 1 {
		h = d
		i = a2
		j = B
		k = e
		l = aK
		n = c
		o = aa
		p = ao
		q = I
		r = P
		s = K
		t = H
		u = g
		w = L
		x = J
		v = 25
		goto a
	}
	goto cw
iy:
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD - 12
	zE = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(zE)))
	zF = *(*int32)(unsafe.Add(a, uint32(iR)))
	zG = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	zH = *(*int32)(unsafe.Add(a, uint32(iR)+8))
	cA = zF
	mP = zH
	mQ = zG
	goto iz
F:
	z3 = m.G2
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = iU
	z5 = m.G2
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z7 + 4
	z8 = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iT
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = fL
	z9 = m.G2
	Aa = m.G2
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = Ab + 12
	goto E
iA:
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL - 4
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	fK = zO
	goto iB
iC:
	m.StepsLeft = b - 1
	zQ = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	zR = *(*int32)(unsafe.Add(a, _consts[49]))
	mR = base.B2i32(1073741823 < uint32(cA))
	fL = zQ
	fM = zR
	goto iD
iE:
	if mR != 0 {
		fO = cA
		goto iI
	}
	mS = 1
	fN = cA<<(uint(mS)%32) | mS
	goto iF
iG:
	m.StepsLeft = b - 1
	zU = Fn8114(m, fL, fM, fN)
	a = m.M
	b = m.StepsLeft
	zV = m.G1
	if zV == 1 {
		iT = fN
		iU = 0
		goto F
	}
	mU = zU
	goto iH
iJ:
	m.StepsLeft = b - 1
	zY = Fn3261(m, fO)
	a = m.M
	b = m.StepsLeft
	mV = 1
	zZ = m.G1
	if zZ == mV {
		iT = fO
		iU = mV
		goto F
	}
	iS = zY
	goto iK
iL:
	m.StepsLeft = b - 1
	z1 = Fn8114(m, fL, fM, iS)
	a = m.M
	b = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		iT = iS
		iU = 2
		goto F
	}
	goto E
cx:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	Ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = Af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	mW = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mW
	Ag = *(*int32)(unsafe.Add(a, uint32(mW)))
	iW = d
	mZ = Ag
	m0 = B
	m1 = e
	m2 = aK
	ap = c
	m3 = aa
	m4 = ao
	m5 = I
	m6 = P
	m7 = f
	m8 = K
	m9 = H
	na = g
	ni = L
	nj = J
	goto cA
cy:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a3
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(J)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	mX = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(e))) = mX
	mY = mX
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ap + 40
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ap + 32
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ap + 24
	dB = iW
	aq = ap
	goto d
cC:
	m.StepsLeft = b - 1
	Fn4013(m, a4, 16851929)
	a = m.M
	b = m.StepsLeft
	Ak = m.G1
	if Ak == 1 {
		h = cE
		i = cF
		j = cG
		k = cH
		l = cI
		n = cJ
		o = cK
		p = a4
		q = cL
		r = cM
		s = cO
		t = cP
		u = cQ
		w = dC
		x = dD
		v = 26
		goto a
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	An = *(*int32)(unsafe.Add(a, _consts[57]))
	fP = An
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn3986(m, fP, 16950463, 0)
	a = m.M
	b = m.StepsLeft
	Ap = m.G1
	if Ap == 1 {
		h = fP
		i = a5
		j = a6
		k = a7
		l = a8
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = bf
		t = bg
		u = bh
		w = bl
		x = bm
		v = 27
		goto a
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn4013(m, bi, 16851929)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == 1 {
		h = cS
		i = cT
		j = cU
		k = cV
		l = cW
		n = cX
		o = cY
		p = bi
		q = cZ
		r = c0
		s = c2
		t = c3
		u = c4
		w = dE
		x = dF
		v = 28
		goto a
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn4013(m, bj, 16851929)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		h = c5
		i = c6
		j = c7
		k = c8
		l = c9
		n = da
		o = db
		p = bj
		q = dc
		r = dd
		s = df
		t = dg
		u = dh
		w = dG
		x = dH
		v = 29
		goto a
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	Fn4013(m, bk, 16851929)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		h = di
		i = dj
		j = dk
		k = dl
		l = dm
		n = dn
		o = do
		p = bk
		q = dp
		r = dq
		s = ds
		t = dt
		u = du
		w = dI
		x = dJ
		v = 30
		goto a
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn4013(m, dw, 16851929)
	a = m.M
	b = m.StepsLeft
	AB = m.G1
	if AB == 1 {
		h = dv
		i = dw
		j = fQ
		k = dx
		l = fR
		n = dy
		o = fS
		p = dz
		q = dA
		r = fT
		s = fV
		t = fW
		u = fX
		w = fZ
		x = f0
		v = 31
		goto a
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(fY))) = i0
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = aq + 48
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = aq + 56
	goto cZ
c1:
	m.G0 = nc - -64
	m.StepsLeft = b
	return base.B2i32(nb != 0)
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, EO, EP, EQ, ER, ES, ak, ET, EU, EV, EW, EX, EY, EZ, E0, E1 int32
	var E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, ac, cV int32
	var cW, cG, bd, tw, at, jQ, au, fs, tx, ah, ty, eD, X, be, aj, bf int32
	var Y, Z, aa, bK, bL, Fg, Fh, Fi, Fj, Fk, Fl, Fm, k, Fn, Fo, ow int32
	var tz, Fp, jR, h, ay, Fq, jS, Fr, tA, Fs, Ft, b7, Fu, Fv, jT, Fw int32
	var jU, Fx, Fy, Fz, jV, ho, FA, tB, FB, tC, FC, hp, FD, ox, oy, oz int32
	var oA, FE, tD, oB, oC, FF, tE, tF, tG, eE, jW, FG, FH, jX, FI, FJ int32
	var jY, FK, FL, FM, oD, FN, FO, FP, FQ, FR, tH, tI, tJ, ft, FS, FT int32
	var jZ, FU, FV, FW, oE, FX, oF, fu, FY, FZ, F0, oG, F1, F2, F3, oH int32
	var F4, F5, F6, tK, tL, hq, ct, cu, cv, F7, eF, F8, tM, F9, Ga, Gb int32
	var hr, i, Gc, hs, Gd, Ge, Gf, j0, b8, Gg, tN, fv, eG, Gh, tO, Gi int32
	var Gj, Gk, Gl, Gm, Gn, j1, tP, j2, Go, tQ, tR, tS, oI, j3, Gp, Gq int32
	var oJ, oK, oL, tT, tU, Gr, Gs, Gt, Gu, Gv, Gw, cw, c, V, eH, ht int32
	var f, j, g, Gx, tV, Gy, Gz, GA, j4, GB, tW, j5, GC, GD, GE, GF int32
	var j6, GG, tX, tY, tZ, GH, t0, t1, t2, j7, GI, hu, t3, t4, t5, hv int32
	var j8, d, GJ, GK, j9, t6, GL, GM, GN, t7, GO, t8, oM, eI, bw, ka int32
	var aw, e, GP, t9, ua, ub, uc, kb, fw, eJ, GQ, GR, GS, GT, GU, kc int32
	var GV, GW, kd, GX, GY, GZ, oN, G3, G4, ud, G5, G6, ue, uf, ug, uh int32
	var ke, G7, G8, hw, G9, Ha, Hb, eK, hx, ui, Hc, uj, da, db, oO, uk int32
	var ul, um, oP, un, hy, uo, kf, up, oQ, uq, ur, oR, kg, us, ut, uu int32
	var uv, uw, ux, Hd, uy, dc, kh, cX, cx, He, Hf, Hg, ki, uz, oS, Hh int32
	var oT, uA, Hi, oU, dd, de, oV, uB, uC, uD, oW, uE, hz, uF, kj, uG int32
	var oX, uH, uI, oY, kk, uJ, uK, uL, uM, uN, uO, Hj, uP, df, oZ, o0 int32
	var hA, hB, Hk, fx, Hl, Hm, uQ, uR, Hn, kl, eL, eM, eN, Ho, Hp, Hq int32
	var Hr, Hs, km, Ht, Hu, kn, Hv, Hw, Hx, o1, Hy, Hz, uS, HA, HB, uT int32
	var uU, uV, uW, ko, HC, HD, hC, HE, HF, HG, o2, o3, uX, uY, HH, ck int32
	var uZ, o4, u0, u1, u2, u3, u4, u5, dg, o5, u6, u7, u8, o6, u9, hD int32
	var va, kp, vb, o7, vc, vd, o8, kq, ve, vf, vg, vh, vi, vj, HI, vk int32
	var dh, HJ, kr, hE, ks, vl, kt, o9, pa, pb, pc, pd, HK, vm, hF, pe int32
	var vn, d7, vo, eO, d8, di, eP, HL, vp, d9, ea, HM, vq, HN, ku, eQ int32
	var HO, HP, HQ, HR, HS, kv, HT, HU, kw, HV, HW, HX, pf, HY, HZ, vr int32
	var H0, H1, vs, vt, vu, vv, kx, H2, H3, hG, H4, H5, H6, pg, ph, H7 int32
	var ky, dj, dk, pi, vw, vx, vy, pj, vz, hH, vA, kz, vB, pk, vC, vD int32
	var pl, kA, vE, vF, vG, vH, vI, vJ, H8, vK, dl, kB, b9, vL, pm, vM int32
	var vN, vO, vP, vQ, vR, dm, pn, vS, vT, vU, po, vV, hI, vW, kC, vX int32
	var pp, vY, vZ, pq, kD, v0, v1, v2, v3, v4, v5, H9, v6, dn, Ia, hJ int32
	var kE, hK, pr, v7, v8, v9, wa, wb, wc, wd, we, hL, ps, wf, pt, hM int32
	var hN, eR, hO, hP, Ib, kF, Ic, kG, wg, wh, wi, wj, Id, fy, fz, hQ int32
	var hR, Ie, If, Ig, Ih, Ii, wk, wl, wm, kH, Ij, wn, wo, wp, wq, ae int32
	var ax, pu, hS, W, hT, hU, hV, pv, Ik, hW, Il, Im, kI, In, Io, Ip int32
	var Iq, wr, ws, wt, wu, bs, cY, eb, kJ, hX, wv, hY, ec, ed, cZ, ee int32
	var Ir, Is, ww, pw, It, Iu, Iv, al, Iw, Ix, wx, Iy, wy, Iz, IA, wz int32
	var px, hZ, ca, kK, IB, wA, wB, wC, IC, kL, fA, h0, ID, IE, IF, wD int32
	var py, eS, eT, wE, IG, wF, wG, wH, wI, wJ, kM, kN, ar, h1, IH, II int32
	var cy, pz, pA, pB, kO, kP, wK, do, pC, wL, wM, wN, pD, wO, h2, wP int32
	var kQ, wQ, pE, wR, wS, pF, kR, wT, wU, wV, wW, wX, IJ, wY, IK, eU int32
	var h3, h4, wZ, w0, w1, w2, w3, kS, eV, eW, eX, eY, IL, kT, IM, IN int32
	var w4, IO, IP, kU, IQ, IR, kV, IS, IT, IU, pG, IV, IW, w5, IX, IY int32
	var w6, w7, w8, w9, h5, IZ, I0, fB, I1, I2, I3, xa, xb, fC, cb, fD int32
	var bt, cH, fE, eZ, I4, kW, I5, pH, I6, I7, xc, I8, h6, h7, I9, Ja int32
	var Jb, xd, fF, Jc, xe, pI, kX, pJ, cl, Jd, cz, pK, pL, pM, xf, kY int32
	var dp, pN, xg, xh, xi, pO, xj, h8, xk, kZ, xl, pP, xm, xn, pQ, k0 int32
	var xo, xp, xq, xr, xs, xt, Je, xu, dq, Jf, h9, k1, k2, pR, fG, ef int32
	var cI, Jg, xv, Jh, ia, ib, Ji, Jj, Jk, e0, eg, Jl, Jm, Jn, ic, Jo int32
	var xw, Jp, Jq, Jr, k3, Js, xx, k4, Jt, xy, k5, Ju, Jv, Jw, k6, Jx int32
	var xz, pS, pT, pU, Jy, k7, pV, bg, Jz, id, fH, JA, JB, JC, ie, ig int32
	var pW, k8, JD, pX, pY, JE, JF, xA, xB, fI, pZ, k9, xC, JG, xD, xE int32
	var JH, JI, JJ, xF, la, xG, xH, p0, p1, xI, JK, p2, xJ, p3, eh, JL int32
	var JM, JN, JO, JP, JQ, JR, JS, xK, ih, p4, p5, xL, xM, xN, JT, xO int32
	var xP, xQ, xR, e1, p6, p7, fJ, c0, lb, JU, JV, fK, xS, xT, xU, xV int32
	var JW, JX, JY, JZ, xW, xX, xY, xZ, x0, x1, x2, x3, lc, fL, ii, ij int32
	var J0, J1, ld, J2, J3, le, J4, J5, J6, p8, J7, J8, J9, Ka, Kb, x4 int32
	var x5, x6, p9, Kc, Kd, lf, Ke, Kf, qa, qb, Kg, Kh, fM, e2, e3, e4 int32
	var e5, e6, e7, Ki, x7, x8, x9, ya, qc, qd, qe, qf, qg, qh, qi, qj int32
	var qk, Kj, Kk, lg, Kl, Km, Kn, ql, Ko, Kp, Kq, Kr, Ks, yb, yc, qm int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, Kt, Ku, lq, Kv, Kw, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, Kx, yd, ye, yf, iv, cJ, af int32
	var iw, ix, fN, iy, qn, ad, Ky, Kz, qo, KA, iz, yg, qp, yh, yi, cm int32
	var qq, qr, yj, iA, yk, dr, qs, yl, ym, yn, qt, yo, iB, yp, lr, yq int32
	var qu, yr, ys, qv, ls, yt, yu, yv, yw, yx, yy, KB, yz, ds, KC, lt int32
	var lu, lv, lw, KD, qw, yA, fO, fP, fQ, dt, fR, KE, qx, yB, KF, KG int32
	var qy, yC, KH, qz, yD, yE, yF, yG, yH, cc, qA, KI, KJ, KK, iC, iD int32
	var qB, lx, KL, qC, qD, KM, KN, yI, yJ, fS, qE, ly, yK, KO, yL, yM int32
	var KP, KQ, KR, yN, lz, yO, yP, qF, qG, yQ, KS, qH, yR, qI, ei, KT int32
	var KU, KV, KW, KX, KY, KZ, K0, yS, qJ, qK, qL, yT, yU, qM, yV, yW int32
	var c1, du, qN, yX, yY, yZ, qO, y0, iE, y1, lA, y2, qP, y3, y4, qQ int32
	var lB, y5, y6, y7, y8, y9, za, K1, zb, dv, zc, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, K2, zd, K3, f3, f4, K4, K5, K6, K7, K8, qR int32
	var qS, K9, lC, ze, La, Lb, Lc, qT, e8, ej, iF, zf, iG, iH, ag, zg int32
	var iI, iJ, iK, ao, Ld, zh, Le, lD, ai, Lf, zi, Lg, lE, Lh, qU, qV int32
	var lF, qW, bx, qX, qY, zj, iL, zk, dw, qZ, zl, zm, zn, q0, zo, iM int32
	var zp, lG, zq, q1, zr, zs, q2, lH, zt, zu, zv, zw, zx, zy, Li, zz int32
	var dx, Lj, lI, iN, e9, q3, zA, lJ, Lk, dy, iO, iP, f5, Ll, q4, lK int32
	var lL, lM, lN, lO, lP, lQ, zB, Lm, f6, f7, iQ, iR, iS, iT, iU, iV int32
	var iW, Ln, Lo, Lp, Lq, Lr, bu, cK, zC, az, q5, lR, bM, bl, bN, Ls int32
	var Lt, lS, Lu, zD, Lv, Lw, Lx, zE, zF, dz, dA, q6, zG, zH, zI, q7 int32
	var zJ, iX, zK, lT, zL, q8, zM, zN, q9, lU, zO, zP, zQ, zR, zS, zT int32
	var Ly, zU, dB, zV, dC, dD, ra, zW, zX, zY, rb, zZ, iY, z0, lV, z1 int32
	var rc, z2, z3, rd, lW, z4, z5, z6, z7, z8, z9, Lz, Aa, dE, Ab, dF int32
	var dG, re, Ac, Ad, Ae, rf, Af, iZ, Ag, lX, Ah, rg, Ai, Aj, rh, lY int32
	var Ak, Al, Am, An, Ao, Ap, LA, Aq, dH, ri, dI, dJ, rj, Ar, As, At int32
	var rk, Au, i0, Av, lZ, Aw, rl, Ax, Ay, rm, l5, Az, AA, AB, AC, AD int32
	var AE, LB, AF, dK, rn, i1, bh, dL, LC, LD, AG, LE, i2, l6, LF, LG int32
	var LH, AH, f8, LI, l7, LJ, LK, l8, LL, LM, AI, AJ, f9, fa, LN, LO int32
	var LP, LQ, LR, LS, ro, LT, LU, AK, l9, LV, LW, LX, LY, LZ, L0, L2 int32
	var rp, L6, L9, AL, rq, Ma, Mb, i3, Mc, AM, Md, AN, Me, Mf, ma, Mg int32
	var AO, rr, Mh, Mi, AP, Mj, mb, Mk, AQ, AR, Ml, mc, Mm, AS, md, Mn int32
	var AT, AU, Mo, Mp, Mq, Mr, Ms, Mt, rs, Mu, Mv, Mw, rt, Mx, cA, My int32
	var Mz, MA, MB, ga, MC, MD, ME, MF, MG, MH, cL, MI, MJ, MK, ML, MM int32
	var MN, MO, MP, MQ, MR, cB, me, c2, c3, AV, AW, ap, bO, i4, AX, MS int32
	var MT, MU, MV, MW, MX, MY, by, MZ, M0, AY, M1, ru, i5, M2, M3, bi int32
	var mf, M4, AZ, rv, M5, A0, M6, M7, cM, M8, M9, mg, Na, mh, Nb, Nc int32
	var Nd, mi, Ne, A1, Nf, A2, Ng, i6, Nh, Ni, rw, A3, Nj, A4, Nk, Nl int32
	var A5, A6, mj, Nm, Nn, mk, No, Np, ml, Nq, Nr, Ns, rx, Nt, Nu, A7 int32
	var Nv, Nw, A8, A9, Ba, Bb, ry, Nx, Ny, mm, Nz, NA, NB, Bc, Bd, Be int32
	var Bf, rz, NC, ND, bz, cN, NE, NF, NG, mn, NH, NI, ek, NJ, Bg, NK int32
	var NL, dM, NM, mo, NN, mp, NO, NP, NQ, NR, mq, NS, rA, NT, NU, NV int32
	var NW, NX, Bh, NY, NZ, cn, mr, N0, N1, N2, N3, N4, N5, N6, Bi, N7 int32
	var N8, ms, Bj, N9, Oa, Bk, mt, Ob, Bl, Oc, rB, rC, rD, Od, Bm, Oe int32
	var Of, Bn, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Bo, Oo, Op, Oq, rE, Or int32
	var Bp, rF, dN, dO, Os, Ot, dP, Ou, Ov, Ow, Bq, Ox, Oy, mu, Oz, OA int32
	var OB, Br, OC, OD, mv, OE, OF, OG, Bs, OH, Bt, mw, bA, OI, OJ, i7 int32
	var dQ, OK, Bu, OL, OM, ON, i8, OO, OP, OQ, gb, OR, rG, OS, OT, OU int32
	var OV, rH, OW, OX, OY, OZ, O0, Bv, O1, O2, co, mx, O3, O4, O5, O6 int32
	var O7, O8, O9, Bw, Pa, Pb, my, Bx, Pc, Pd, By, mz, Pe, Bz, Pf, rI int32
	var rJ, rK, Pg, BA, Ph, Pi, BB, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, BC int32
	var Pr, Ps, Pt, rL, Pu, BD, rM, mA, rN, Pv, Pw, rO, Px, Py, Pz, PA int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, PB, PC, PD, PE, PF, PG int32
	var cO, PH, PI, PJ, PK, PL, PM, mB, PN, PO, mC, PP, PQ, PR, rP, PS int32
	var PT, PU, PV, PW, BE, BF, BG, rQ, PX, PY, mD, PZ, P0, mE, mF, mG int32
	var P1, i9, BH, P2, P3, P4, rR, BI, BJ, BK, P5, mH, BL, P6, P7, P8 int32
	var rS, ja, BM, P9, Qa, Qb, rT, BN, BO, BP, BQ, fb, fc, Qc, BR, mI int32
	var BS, Qd, Qe, Qf, rU, rV, mJ, BT, Qg, Qh, Qi, rW, rX, rY, Qj, rZ int32
	var jb, BU, BV, BW, BX, BY, Qk, mK, gc, gd, Ql, Qm, Qn, Qo, mL, Qp int32
	var Qq, mM, Qr, Qs, Qt, r0, Qu, Qv, BZ, Qw, Qx, B0, B1, B2, B3, mN int32
	var Qy, Qz, jc, QA, QB, QC, aq, bm, mO, r1, r2, ge, mP, bZ, b0, cd int32
	var QD, r3, B4, B5, B6, B7, jd, B8, je, gf, B9, QE, Ca, r4, cC, QF int32
	var QG, QH, bj, QI, QJ, Cb, QK, Cc, QL, QM, Cd, r5, mQ, mR, cp, QN int32
	var QO, Ce, QP, gg, mS, QQ, QR, QS, QT, mT, QU, QV, mU, QW, QX, QY int32
	var r6, QZ, Q0, Cf, Q1, Q2, Cg, Ch, Ci, mV, Cj, Q3, Q4, jf, Q5, Q6 int32
	var Q7, mW, Ck, Q8, Q9, mX, Ra, Rb, mY, Rc, Rd, Re, r7, Rf, Rg, Cl int32
	var Rh, Ri, Cm, Cn, Co, mZ, Cp, Rj, Rk, m0, Rl, Rm, Rn, Cq, Cr, Cs int32
	var Ct, m1, m2, m3, dR, cP, Ro, Cu, Cv, Cw, Cx, r8, dS, dT, Rp, m4 int32
	var Rq, Rr, Rs, Rt, Ru, jg, Rv, Rw, Rx, Ry, gh, Cy, r9, Cz, Rz, RA int32
	var RB, RC, RD, RE, RF, jh, RG, CA, CB, sa, gi, RH, CC, RI, RJ, cD int32
	var RK, CD, RL, CE, RM, RN, CF, sb, CG, CH, m5, sc, RO, CI, RP, RQ int32
	var RR, CJ, m6, m7, RS, RT, m8, RU, RV, RW, sd, RX, RY, RZ, R0, R1 int32
	var CK, CL, CM, R2, R3, se, R4, R5, sf, R6, m9, na, nb, nc, R7, R8 int32
	var R9, Sa, Sb, Sc, ji, Sd, Se, Sf, CN, Sg, b1, Sh, nd, Si, el, CO int32
	var CP, Sj, jj, CQ, CR, ne, cq, sg, sh, CS, jk, CT, dU, si, CU, CV int32
	var CW, sj, CX, jl, CY, nf, CZ, sk, C0, C1, sl, ng, C2, C3, C4, C5 int32
	var C6, C7, Sk, C8, dV, Sl, nh, ni, nj, sm, Sm, sn, so, nk, em, dW int32
	var en, eo, ep, dX, Sn, So, C9, Sp, jm, jn, Sq, Sr, Ss, dY, Da, St int32
	var nl, Su, Db, Sv, Sw, nm, fd, Sx, Sy, Sz, SA, nn, SB, SC, no, SD int32
	var SE, np, SF, SG, nq, SH, SI, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var SJ, SK, cr, cQ, dZ, bk, bv, c4, b2, bn, a3, a4, a5, a6, a7, a8 int32
	var a9, SL, SM, nr, SN, Dc, eq, c5, SO, Dd, SP, ns, fe, SQ, SR, SS int32
	var ST, SU, nt, SV, SW, nu, SX, SY, SZ, sp, S0, S1, De, S2, S3, Df int32
	var Dg, Dh, Di, nv, S4, S5, jo, S6, S7, S8, d0, gt, S9, nw, sq, Dj int32
	var Dk, Ta, d1, sr, nx, ss, Tb, Dl, st, su, sv, Tc, ny, jp, jq, ce int32
	var sw, sx, Dm, jr, Dn, d2, sy, Do, Dp, Dq, sz, Dr, js, Ds, nz, Dt int32
	var sA, Du, Dv, sB, nA, Dw, Dx, Dy, Dz, DA, DB, Td, DC, d3, Te, nB int32
	var gu, gv, jt, b3, ff, Tf, Tg, Th, ju, jv, sC, nC, Ti, sD, sE, Tj int32
	var Tk, DD, DE, gw, sF, nD, DF, Tl, DG, DH, Tm, Tn, To, DI, nE, DJ int32
	var DK, sG, sH, DL, Tp, sI, DM, sJ, er, Tq, Tr, Ts, Tt, Tu, Tv, Tw int32
	var Tx, DN, sK, DO, DP, sL, DQ, sM, sN, DR, DS, Ty, nF, nG, sO, sP int32
	var sQ, sR, sS, sT, Tz, TA, DT, gx, gy, gz, gA, gB, gC, es, TB, DU int32
	var TC, sU, nH, TD, TE, sV, sW, sX, sY, sZ, s0, s1, s2, TF, DV, nI int32
	var nJ, nK, nL, nM, nN, nO, jw, TG, TH, TI, DW, jx, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, TJ, TK, TL, nP, TM, TN, nQ, TO, TP, TQ, s3, TR int32
	var TS, DX, TT, TU, DY, DZ, D0, D1, nR, TV, TW, jy, TX, TY, TZ, nS int32
	var D2, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, et, gX, gY int32
	var T1, D3, T2, nT, fg, T3, T4, T5, T6, nU, T7, T8, nV, T9, Ua, Ub int32
	var s4, Uc, Ud, Ue, Uf, Ug, D4, D5, D6, Uh, Ui, jz, Uj, Uk, Ul, Um int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, Un, Uo, s5, Up, Uq, Ur, Us, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, Ut, Uu, Uv, Uw, Ux, Uy, am, Uz, UA, UB int32
	var gZ, UC, UD, UE, UF, UG, UH, UI, av, s6, cR, ab, R, S, T, D7 int64
	var cS, d4, D8, jA, g0, eu, D9, cf, s7, fh, jB, nW, nX, jC, nY, nZ int64
	var Ea, Eb, fi, fj, n0, U, jD, n1, fk, fl, b4, Ec, Ed, s8, s9, Ee int64
	var fm, n2, Ef, g1, jE, jF, Eg, c6, Eh, ta, tb, Ei, g2, ba, Ej, Ek int64
	var jG, jH, ev, d5, El, Em, bB, c7, jI, tc, n3, c8, td, En, n4, Eo int64
	var g3, fn, fo, te, tf, n5, n6, jJ, jK, jL, cs, bC, bD, cg, tg, Ep int64
	var Eq, UJ, g4, UK, Er, bE, Es, g5, fp, UL, n7, th, n8, n9, oa, ob int64
	var oc, od, oe, of, og, oh, oi, ch, ci, cj, aV, as, ew, UM, jM, UN int64
	var ti, Et, g6, oj, fq, tj, ok, ex, UO, Eu, b5, jN, Ev, Ew, tk, Ex int64
	var g7, ol, om, on, oo, bo, bp, bq, Ey, Ez, EA, EB, EC, br, b6, op int64
	var ED, tl, cE, cF, EE, EF, EG, EH, jO, jP, c9, EI, g8, cT, UP, oq int64
	var EJ, tm, EK, cU, ey, g9, ha, bF, bG, bH, bI, bJ, bb, bc, tn, ez int64
	var eA, eB, eC, EL, fr, EM, d6, to, EN, tp, hb, tq, tr, ts, tt, tu int64
	var tv, or, os, ot, ou, UQ, ov, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, aW, aX, aY, aZ, a0, a1, a2, J, K, L, N, O, P int64
	var Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FO, FQ, G4, G5, Hz, HA, HZ, H0, IW, IX, J8, Ka, Kp, Kr, Nu, Nv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Py, PT, PV, Qv, Qw, Q0, Q1, Rg, Rh, RY, R0, S1, S2, TS, TT, Ud
	_ = Uf
	an = 0
	gZ = 0
	EO = m.G1
	if EO == 2 {
		goto ay
	}
	ac = l0
	cV = l1
	cW = l2
	cG = l3
	av = l4
	bd = an
	tw = an
	at = an
	jQ = an
	au = an
	fs = an
	tx = an
	ah = an
	ty = an
	eD = an
	X = an
	be = an
	aj = an
	bf = an
	Y = an
	Z = an
	aa = an
	bK = an
	bL = an
	s6 = gZ
	cR = gZ
	ab = gZ
	R = gZ
	S = gZ
	T = gZ
az:
	Fg = m.G1
	if Fg == 2 {
		goto aA
	}
	k = an
aB:
	Fn = m.G1
	if Fn == 0 {
		goto aC
	}
	jR = tw
	h = tx
	ay = ty
aD:
	Fq = m.G1
	if Fq == 0 {
		goto aE
	}
	jS = jR
	cS = s6
aF:
	Fr = m.G1
	tA = 0
	if base.B2i32(Fr == tA)|base.B2i32(k == tA) != 0 {
		goto aG
	}
	b7 = jQ
aH:
	Fu = m.G1
	if Fu == 0 {
		goto aI
	}
	jT = jS
aJ:
	Fw = m.G1
	if Fw == 0 {
		goto aK
	}
	jU = jT
aL:
	Fx = m.G1
	if Fx == 0 {
		goto aM
	}
	jV = jU
	ho = fs
aN:
	FA = m.G1
	if base.B2i32(FA == 0)|base.B2i32(k == 1) != 0 {
		goto aO
	}
	hp = eD
aP:
	FD = m.G1
	if FD == 0 {
		goto aQ
	}
	oy = jV
	oz = ho
	oA = hp
aR:
	FE = m.G1
	if FE == 0 {
		goto aS
	}
	tD = oy
	oB = oz
	oC = oA
aT:
	FF = m.G1
	if FF == 0 {
		goto aU
	}
	tF = tD
aV:
	tG = tF
	eE = oB
	jW = oC
aW:
	FG = m.G1
	if FG == 0 {
		goto aX
	}
	jX = tG
aY:
	FI = m.G1
	if FI == 0 {
		goto aZ
	}
	jY = jX
a0:
	FK = m.G1
	if base.B2i32(FK == 0)|base.B2i32(k == 2) != 0 {
		goto a1
	}
	oD = jW
a2:
	FN = m.G1
	if FN == 0 {
		goto a3
	}
	tI = jY
a4:
	tJ = tI
	ft = oD
a5:
	FS = m.G1
	if FS == 0 {
		goto a6
	}
	jZ = tJ
a7:
	FU = m.G1
	if base.B2i32(FU == 0)|base.B2i32(k == 3) != 0 {
		goto a8
	}
a9:
	FW = m.G1
	if FW == 0 {
		goto ba
	}
	oF = jZ
	fu = b7
bb:
	FY = m.G1
	if base.B2i32(FY == 0)|base.B2i32(k == 4) != 0 {
		goto bc
	}
	oG = oF
bd:
	F1 = m.G1
	if base.B2i32(F1 == 0)|base.B2i32(k == 5) != 0 {
		goto be
	}
	oH = fu
bf:
	F4 = m.G1
	if F4 == 0 {
		goto bg
	}
	tL = oG
bh:
	hq = tL
	ct = oH
	cu = eE
	cv = ft
	d4 = cS
w:
	F7 = m.G1
	if F7 != 0 {
		goto bi
	}
	eF = h + 276
bj:
	F8 = m.G1
	if base.B2i32(F8 == 0)|base.B2i32(k == 6) != 0 {
		goto bk
	}
bl:
	Ga = m.G1
	if Ga == 0 {
		goto bm
	}
	hr = cV
	i = cW
bn:
	Gc = m.G1
	if Gc == 0 {
		goto bo
	}
	j0 = hr
	b8 = cG
	jA = cR
bp:
	Gg = m.G1
	if j0 != 0 {
		goto bq
	}
	tN = 1
br:
	if tN == 0 {
		oI = j0
		j3 = eF
		cf = d4
		goto Q
	}
	fv = j0
	eG = eF
	g0 = d4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = m.G1
	if base.B2i32(Gh == 0)|base.B2i32(k == 7) != 0 {
		goto bs
	}
bt:
	Gj = m.G1
	if Gj == 0 {
		goto bu
	}
	tR = fv
	tS = eG
	D9 = g0
bv:
	oI = tR
	j3 = tS
	cf = D9
Q:
	Gp = m.G1
	if Gp == 0 {
		goto bw
	}
	cw = oI
	c = b8
	V = j3
	eH = ct
	ht = cu
	f = cv
	j = bK
	g = bL
	fh = jA
bx:
	Gx = m.G1
	if ht != 0 {
		goto by
	}
	tV = 1
bz:
	if tV != 0 {
		goto bA
	}
	j5 = ht
bB:
	GC = m.G1
	if GC != 0 {
		goto bC
	}
	jB = base.I64_extend_i32_s(cw) + 16
bD:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(k == 9) != 0 {
		goto bE
	}
	j6 = ay
bF:
	GG = m.G1
	if j6 != 0 {
		goto bG
	}
	tX = 1
bH:
	if tX == 0 {
		nX = jB
		t2 = j5
		j7 = j6
		goto bI
	}
	nW = jB
	tY = j5
	tZ = j6
bJ:
	GH = m.G1
	if GH == 0 {
		goto bK
	}
	nX = nW
	t2 = tY
	j7 = tZ
bI:
	GI = m.G1
	if GI == 0 {
		goto bL
	}
	t4 = bd
	t5 = t2
bM:
	jC = nX
	hv = t4
	j8 = t5
	d = j7
S:
	GJ = m.G1
	if GJ == 0 {
		goto bN
	}
	eI = hv
	bw = eH
	ka = j8
	aw = be
	e = bf
bO:
	GP = m.G1
	if GP == 0 {
		goto bP
	}
	kb = ac
	fw = cw
	fi = jC
	eJ = ka
	fj = fh
bQ:
	GQ = m.G1
	if base.B2i32(GQ == 0)|base.B2i32(k == 10) != 0 {
		goto bR
	}
bS:
	GS = m.G1
	if GS == 0 {
		goto bT
	}
	kc = kb
bU:
	GV = m.G1
	if GV == 0 {
		goto bV
	}
	kd = kc
bW:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(k == 11) != 0 {
		goto bX
	}
	oN = kd
bY:
	G3 = m.G1
	if G3 == 0 {
		goto bZ
	}
	uf = oN
	ug = fw
b0:
	uh = uf
	ke = ug
b1:
	G7 = m.G1
	if G7 == 0 {
		goto b2
	}
	hw = uh
b3:
	G9 = m.G1
	if base.B2i32(G9 == 0)|base.B2i32(k == 12) != 0 {
		goto b4
	}
b5:
	Hb = m.G1
	if Hb == 0 {
		aA = hw
		aB = ke
		aC = c
		aW = fi
		aD = eI
		aE = V
		aF = at
		aG = bw
		aH = au
		aI = eJ
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fj
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	eK = hw
	hx = ke
	n0 = fi
	ui = eJ
	U = fj
b6:
	Hc = m.G1
	if Hc == 0 {
		goto b7
	}
	kh = eI
	cX = au
	cx = ui
b8:
	He = m.G1
	if He == 0 {
		goto b9
	}
	kl = eK
	eL = hx
	fk = n0
	eM = kh
	eN = at
	fl = cf
ca:
	Ho = m.G1
	if base.B2i32(Ho == 0)|base.B2i32(k == 13) != 0 {
		goto cb
	}
cc:
	Hq = m.G1
	if Hq == 0 {
		goto cd
	}
	km = kl
ce:
	Ht = m.G1
	if Ht == 0 {
		goto cf
	}
	kn = km
cg:
	Hv = m.G1
	if base.B2i32(Hv == 0)|base.B2i32(k == 14) != 0 {
		goto ch
	}
	o1 = kn
ci:
	Hy = m.G1
	if Hy == 0 {
		goto cj
	}
	uU = o1
	uV = eL
ck:
	uW = uU
	ko = uV
cl:
	HC = m.G1
	if HC == 0 {
		goto cm
	}
	hC = uW
cn:
	HE = m.G1
	if base.B2i32(HE == 0)|base.B2i32(k == 15) != 0 {
		goto co
	}
cp:
	HG = m.G1
	if HG == 0 {
		aA = hC
		aB = ko
		aC = c
		aW = fk
		aD = eM
		aE = V
		aF = eN
		aG = bw
		aH = cX
		aI = cx
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fl
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	o2 = hC
	o3 = ko
	b4 = fk
	uX = eM
	uY = eN
	Ec = fl
cq:
	HH = m.G1
	if HH == 0 {
		goto cr
	}
	kt = uX
	o9 = uY
	pa = cX
	pb = cx
	pc = ah
	pd = aj
	s8 = Ec
cs:
	HK = m.G1
	if kt != 0 {
		goto ct
	}
	vm = 1
cu:
	if vm != 0 {
		goto cv
	}
	hL = o2
	ps = o3
	wf = kt
	pt = o9
	hM = bw
	hN = pa
	eR = pb
	hO = pc
	hP = pd
	g1 = s8
cw:
	Ib = m.G1
	if Ib != 0 {
		goto cx
	}
	kF = base.B2i32(b4 != g1)
cy:
	Ic = m.G1
	if Ic == 0 {
		goto cz
	}
	fy = hL
	fz = ps
	hQ = kF
	hR = pt
cA:
	Ie = m.G1
	if base.B2i32(Ie == 0)|base.B2i32(k == 19) != 0 {
		goto cB
	}
cC:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(k == 20) != 0 {
		goto cD
	}
cE:
	Ii = m.G1
	if Ii == 0 {
		aA = fy
		aB = fz
		aC = c
		aW = b4
		aD = hQ
		aE = V
		aF = hR
		aG = hM
		aH = hN
		aI = eR
		aJ = hO
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = hP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = g1
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	wk = fy
	wl = fz
	wm = hQ
	kH = hR
cF:
	Ij = m.G1
	if Ij == 0 {
		goto cG
	}
	wp = wm
	wq = eR
cH:
	ae = wk
	ax = wl
	jE = b4
	pu = wp
	hS = kH
	W = hM
	hT = hN
	hU = wq
	hV = hO
	pv = hP
	jF = g1
T:
	Ik = m.G1
	if Ik != 0 {
		goto cI
	}
	hW = base.B2i32(f <= hU)
cJ:
	Il = m.G1
	if Il == 0 {
		goto cK
	}
	kI = hU
cL:
	In = m.G1
	if In == 0 {
		goto cM
	}
	Eg = jE
	wt = hW
	wu = kI
	bs = X
	cY = pv
cN:
	c6 = Eg
	eb = wt
	kJ = hS
	hX = hT
	wv = wu
	hY = hV
	ec = aw
	ed = Y
	cZ = Z
	ee = aa
	Eh = jF
	ta = ab
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ir = m.G1
	if Ir == 0 {
		goto cP
	}
	pw = wv
	g2 = Eh
	ba = ta
cQ:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(k == 21) != 0 {
		goto cR
	}
	al = pw
cS:
	Iw = m.G1
	if Iw == 0 {
		goto cT
	}
	hZ = kJ
	ca = hX
	kK = hY
cU:
	IB = m.G1
	if IB == 0 {
		goto cV
	}
	jG = c6
	kL = eb
	fA = hZ
	h0 = kK
	jH = g2
cW:
	ID = m.G1
	if base.B2i32(ID == 0)|base.B2i32(k == 22) != 0 {
		goto cX
	}
cY:
	IF = m.G1
	if IF == 0 {
		goto cZ
	}
	ev = jG
	eS = kL
	eT = fA
	wE = h0
	d5 = jH
c0:
	IG = m.G1
	if IG == 0 {
		goto c1
	}
	kM = wE
	kN = ec
	ar = ed
	h1 = ee
c2:
	IH = m.G1
	if IH == 0 {
		goto c3
	}
	kS = eT
	eV = kM
	eW = kN
	eX = cZ
	eY = h1
c4:
	IL = m.G1
	if IL == 0 {
		goto c5
	}
	kT = kS
c6:
	IM = m.G1
	if base.B2i32(IM == 0)|base.B2i32(k == 23) != 0 {
		goto c7
	}
c8:
	w4 = kT
c9:
	IO = m.G1
	if IO == 0 {
		goto da
	}
	kU = w4
db:
	IQ = m.G1
	if IQ == 0 {
		goto dc
	}
	kV = kU
dd:
	IS = m.G1
	if base.B2i32(IS == 0)|base.B2i32(k == 24) != 0 {
		goto de
	}
	pG = kV
df:
	IV = m.G1
	if IV == 0 {
		goto dg
	}
	w7 = pG
	w8 = ca
dh:
	w9 = w7
	h5 = w8
di:
	IZ = m.G1
	if IZ == 0 {
		goto dj
	}
	fB = w9
dk:
	I1 = m.G1
	if base.B2i32(I1 == 0)|base.B2i32(k == 25) != 0 {
		goto dl
	}
dm:
	I3 = m.G1
	if I3 == 0 {
		goto dn
	}
	fC = fB
	cb = h5
	fD = eV
	bt = eW
	cH = cY
	fE = eX
	eZ = eY
U:
	I4 = m.G1
	if I4 != 0 {
		goto do
	}
	kW = base.B2i32(bs == 1)
dp:
	I5 = m.G1
	if I5 == 0 {
		goto dq
	}
	bB = ev
	pH = kW
	c7 = d5
dr:
	I6 = m.G1
	if I6 == 0 {
		goto ds
	}
	h6 = pH
	h7 = fC
dt:
	I9 = m.G1
	if base.B2i32(I9 == 0)|base.B2i32(k == 26) != 0 {
		goto du
	}
dv:
	Jb = m.G1
	if Jb == 0 {
		fn = bB
		fM = h6
		e2 = h7
		e3 = cb
		e4 = fD
		e5 = bs
		e6 = fE
		e7 = eZ
		fo = c7
		goto u
	}
	xd = h6
	fF = h7
dw:
	Jc = m.G1
	if Jc == 0 {
		goto dx
	}
	pI = xd
	kX = fD
	pJ = bs
	cl = fE
dy:
	Jd = m.G1
	if Jd == 0 {
		goto dz
	}
	pR = pI
	fG = kX
	ef = pJ
	cI = eZ
dA:
	Jg = m.G1
	if Jg == 0 {
		goto dB
	}
	ia = pR
	ib = fF
dC:
	Ji = m.G1
	if base.B2i32(Ji == 0)|base.B2i32(k == 27) != 0 {
		goto dD
	}
dE:
	Jk = m.G1
	if Jk == 0 {
		fn = bB
		fM = ia
		e2 = ib
		e3 = cb
		e4 = fG
		e5 = ef
		e6 = cl
		e7 = cI
		fo = c7
		goto u
	}
	e0 = ia
	eg = ib
dF:
	Jl = m.G1
	if Jl == 0 {
		goto dG
	}
	ic = fG
dH:
	Jo = m.G1
	if ic != 0 {
		goto dI
	}
	xw = 1
dJ:
	if xw != 0 {
		goto dK
	}
	k4 = ic
dL:
	Jt = m.G1
	if Jt == 0 {
		goto dM
	}
	k5 = cb
	jI = c7
dN:
	Ju = m.G1
	if base.B2i32(Ju == 0)|base.B2i32(k == 29) != 0 {
		goto dO
	}
	k6 = ef
dP:
	Jx = m.G1
	if k6 != 0 {
		goto dQ
	}
	xz = 1
dR:
	if xz == 0 {
		k7 = k5
		pV = k4
		bg = k6
		n3 = jI
		goto dS
	}
	pS = k5
	pT = k4
	pU = k6
	tc = jI
dT:
	Jy = m.G1
	if Jy == 0 {
		goto dU
	}
	k7 = pS
	pV = pT
	bg = pU
	n3 = tc
dS:
	Jz = m.G1
	if Jz == 0 {
		goto dV
	}
	xO = e0
	xP = eg
	xQ = k7
	xR = cI
	Eo = n3
dW:
	e1 = xO
	p6 = xP
	p7 = xQ
	fJ = pV
	c0 = bg
	lb = xR
	g3 = Eo
V:
	JU = m.G1
	if JU == 0 {
		goto dX
	}
	lc = e1
	fL = p6
	ii = p7
	ij = lb
dY:
	J0 = m.G1
	if J0 == 0 {
		goto dZ
	}
	ld = lc
d0:
	J2 = m.G1
	if J2 == 0 {
		goto d1
	}
	le = ld
d2:
	J4 = m.G1
	if base.B2i32(J4 == 0)|base.B2i32(k == 30) != 0 {
		goto d3
	}
	p8 = ii
d4:
	J7 = m.G1
	if J7 == 0 {
		goto d5
	}
	x5 = le
d6:
	x6 = x5
	p9 = p8
d7:
	Kc = m.G1
	if Kc == 0 {
		goto d8
	}
	lf = x6
d9:
	Ke = m.G1
	if base.B2i32(Ke == 0)|base.B2i32(k == 31) != 0 {
		goto ea
	}
eb:
	qa = lf
	qb = p9
ec:
	Kg = m.G1
	if base.B2i32(Kg == 0)|base.B2i32(k == 32) != 0 {
		goto ed
	}
ee:
	fn = bB
	fM = qa
	e2 = fL
	e3 = qb
	e4 = fJ
	e5 = c0
	e6 = cl
	e7 = ij
	fo = g3
u:
	Ki = m.G1
	if Ki == 0 {
		goto ef
	}
	x9 = fM
eg:
	te = fn
	ya = x9
	qc = e2
	qd = e3
	qe = e4
	qf = e5
	qg = bt
	qh = cH
	qi = ar
	qj = e6
	qk = e7
	tf = fo
eh:
	Kj = m.G1
	if Kj == 0 {
		goto ei
	}
	lg = ya
ej:
	Kl = m.G1
	if base.B2i32(Kl == 0)|base.B2i32(k == 33) != 0 {
		goto ek
	}
	ql = qc
el:
	Ko = m.G1
	if Ko == 0 {
		goto em
	}
	yc = lg
en:
	n5 = te
	qm = yc
	lh = ql
	li = qd
	lj = qe
	lk = qf
	ll = qg
	lm = qh
	ln = qi
	lo = qj
	lp = qk
	n6 = tf
W:
	Kt = m.G1
	if Kt == 0 {
		goto eo
	}
	lq = qm
ep:
	Kv = m.G1
	if base.B2i32(Kv == 0)|base.B2i32(k == 34) != 0 {
		goto eq
	}
er:
	jJ = n5
	ik = lq
	il = lh
	im = li
	in = al
	io = lj
	ip = lk
	iq = ll
	ir = lm
	is = ln
	it = lo
	iu = lp
	jK = n6
	jL = ba
x:
	Kx = m.G1
	if Kx != 0 {
		goto es
	}
	yd = f
et:
	cs = jJ
	ye = ik
	yf = il
	iv = im
	cJ = yd
	af = io
	iw = ip
	ix = iq
	fN = ir
	iy = is
	qn = it
	ad = iu
	bC = jK
	bD = jL
eu:
	Ky = m.G1
	if Ky == 0 {
		goto ev
	}
	qo = ye
ew:
	KA = m.G1
	if KA == 0 {
		goto ex
	}
	fT = qo
	fU = V
	fV = yf
	fW = iv
	fX = cJ
	fY = iw
	fZ = ix
	f0 = fN
	f1 = iy
	f2 = qn
ey:
	K2 = m.G1
	if K2 == 0 {
		goto ez
	}
	f3 = ae
	f4 = ax
eA:
	K4 = m.G1
	if base.B2i32(K4 == 0)|base.B2i32(k == 35) != 0 {
		goto eB
	}
eC:
	K6 = m.G1
	if base.B2i32(K6 == 0)|base.B2i32(k == 36) != 0 {
		goto eD
	}
eE:
	K8 = m.G1
	if K8 == 0 {
		aA = f3
		aB = f4
		aC = c
		aW = cs
		aD = fT
		aE = fU
		aF = fV
		aG = W
		aH = fW
		aI = fX
		aJ = af
		aK = d
		aL = f
		aM = fY
		aN = fZ
		aO = f0
		aP = e
		aQ = f1
		aR = f2
		aS = ad
		aT = j
		aU = g
		aX = bC
		aY = U
		aZ = bD
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	qR = f3
	qS = f4
eF:
	K9 = m.G1
	if K9 == 0 {
		goto eG
	}
	e8 = qR
	ej = qS
	iF = fT
	zf = fU
	iG = fV
	iH = fW
	ag = fX
	zg = fY
	iI = fZ
	iJ = f0
	iK = f1
	ao = f2
eH:
	Ld = m.G1
	if Ld == 0 {
		goto eI
	}
	lD = zf
	ai = zg
eJ:
	Lf = m.G1
	if Lf == 0 {
		goto eK
	}
	lE = lD
eL:
	Lh = m.G1
	if Lh == 0 {
		goto eM
	}
	f6 = e8
	f7 = ej
	iQ = iF
	iR = lE
	iS = iG
	iT = iH
	iU = iI
	iV = iJ
	iW = iK
eN:
	Ln = m.G1
	if base.B2i32(Ln == 0)|base.B2i32(k == 37) != 0 {
		goto eO
	}
eP:
	Lp = m.G1
	if base.B2i32(Lp == 0)|base.B2i32(k == 38) != 0 {
		goto eQ
	}
eR:
	Lr = m.G1
	if Lr == 0 {
		aA = f6
		aB = f7
		aC = c
		aW = cs
		aD = iQ
		aE = iR
		aF = iS
		aG = W
		aH = iT
		aI = ag
		aJ = af
		aK = d
		aL = f
		aM = ai
		aN = iU
		aO = iV
		aP = e
		aQ = iW
		aR = ao
		aS = ad
		aT = j
		aU = g
		aX = bC
		aY = U
		aZ = bD
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	bu = f6
	cK = f7
	zC = iQ
	az = iR
	q5 = iS
	lR = iT
	bM = iU
	bl = iV
	bN = iW
eS:
	Ls = m.G1
	if Ls == 0 {
		goto eT
	}
	lS = zC
eU:
	Lu = m.G1
	if lS != 0 {
		goto eV
	}
	zD = 1
eW:
	if zD != 0 {
		goto eX
	}
eY:
	Lx = m.G1
	if Lx == 0 {
		goto eZ
	}
	bE = cs
	rn = lS
	i1 = q5
	bh = W
	dL = lR
e0:
	LC = m.G1
	if LC == 0 {
		goto e1
	}
	i2 = rn
	l6 = i1
	oe = bC
	of = bD
	og = R
	oh = S
	oi = T
e2:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(k == 40) != 0 {
		goto e3
	}
e4:
	LH = m.G1
	if LH == 0 {
		goto e5
	}
	AH = i2
	f8 = l6
	ch = oe
	ci = of
	cj = og
	aV = oh
	as = oi
e6:
	LI = m.G1
	if LI != 0 {
		goto e7
	}
	l7 = base.B2i32(bl != 1)
e8:
	LJ = m.G1
	if LJ == 0 {
		goto e9
	}
	l8 = l7
fa:
	LL = m.G1
	if LL == 0 {
		goto fb
	}
	f9 = l8
	fa = dL
	ew = U
fc:
	LN = m.G1
	if base.B2i32(LN == 0)|base.B2i32(k == 41) != 0 {
		goto fd
	}
	cA = f8
fe:
	My = m.G1
	if My == 0 {
		goto ff
	}
	ga = fa
fg:
	MC = m.G1
	if base.B2i32(MC == 0)|base.B2i32(k == 42) != 0 {
		goto fh
	}
fi:
	PL = m.G1
	if PL == 0 {
		goto fj
	}
	mB = f9
fk:
	PN = m.G1
	if PN == 0 {
		goto fl
	}
	mC = mB
fm:
	PP = m.G1
	if base.B2i32(PP == 0)|base.B2i32(k == 43) != 0 {
		goto fn
	}
	rP = ga
fo:
	PS = m.G1
	if PS == 0 {
		goto fp
	}
	BF = mC
fq:
	BG = BF
	rQ = rP
fr:
	PX = m.G1
	if PX == 0 {
		goto fs
	}
	mD = BG
ft:
	PZ = m.G1
	if base.B2i32(PZ == 0)|base.B2i32(k == 44) != 0 {
		goto fu
	}
fv:
	mE = mD
	mF = cA
	mG = rQ
	jN = ew
A:
	P1 = m.G1
	if P1 == 0 {
		goto fw
	}
	BI = mE
	BJ = mF
	BK = mG
	Ev = jN
fx:
	P5 = m.G1
	if P5 != 0 {
		goto fy
	}
	mH = h + 280
	if uint64(as) <= 127 {
		goto fz
	}
	if uint64(as) <= 16383 {
		goto fA
	}
	m.StepsLeft = b - 1
	P8 = Fn2073(m, mH, as)
	a = m.M
	b = m.StepsLeft
	rS = P8
X:
	ja = h + 280
	if uint64(aV) <= 127 {
		goto fB
	}
	if uint64(aV) <= 16383 {
		goto fC
	}
	m.StepsLeft = b - 1
	Qb = Fn2073(m, ja, aV)
	a = m.M
	b = m.StepsLeft
	rT = Qb
Y:
	BN = ja
	BO = rS
	BP = rT
fD:
	BQ = BN
	fb = BO
	Ew = Ev
	fc = BP
fE:
	Qc = m.G1
	if Qc == 0 {
		goto fF
	}
	mK = bu
	gc = cK
	gd = BQ
	g7 = Ew
fG:
	Ql = m.G1
	if base.B2i32(Ql == 0)|base.B2i32(k == 45) != 0 {
		goto fH
	}
fI:
	Qn = m.G1
	if Qn == 0 {
		goto fJ
	}
	mL = mK
fK:
	Qp = m.G1
	if Qp == 0 {
		goto fL
	}
	mM = mL
fM:
	Qr = m.G1
	if base.B2i32(Qr == 0)|base.B2i32(k == 46) != 0 {
		goto fN
	}
	r0 = mM
fO:
	Qu = m.G1
	if Qu == 0 {
		goto fP
	}
	B1 = r0
	B2 = gc
fQ:
	B3 = B1
	mN = B2
fR:
	Qy = m.G1
	if Qy == 0 {
		goto fS
	}
	jc = B3
fT:
	QA = m.G1
	if base.B2i32(QA == 0)|base.B2i32(k == 47) != 0 {
		goto fU
	}
fV:
	QC = m.G1
	if QC == 0 {
		aA = jc
		aB = mN
		aC = c
		aW = bE
		aD = gd
		aE = az
		aF = fc
		aG = bh
		aH = fb
		aI = ag
		aJ = af
		aK = d
		aL = f
		aM = ai
		aN = bM
		aO = bl
		aP = e
		aQ = bN
		aR = ao
		aS = ad
		aT = j
		aU = g
		aX = ch
		aY = g7
		aZ = ci
		a0 = cj
		a1 = aV
		a2 = as
		goto b
	}
	aq = jc
	bm = mN
	ol = bE
	mO = gd
	r1 = az
	r2 = fc
	ge = bh
	mP = fb
	bZ = bM
	b0 = bl
	cd = bN
	om = ch
	on = g7
	oo = ci
	bo = cj
	bp = aV
	bq = as
Z:
	QD = m.G1
	if QD == 0 {
		goto fW
	}
	EA = ol
	B5 = r1
	B6 = r2
	B7 = ge
	EB = om
	EC = on
	br = oo
fX:
	b6 = EA
	jd = mO
	B8 = B5
	je = B6
	gf = B7
	B9 = mP
	op = EB
	ED = EC
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QE = m.G1
	if QE == 0 {
		goto fZ
	}
	r4 = B8
	cC = B9
	cE = op
	cF = ED
f0:
	QF = m.G1
	if base.B2i32(QF == 0)|base.B2i32(k == 48) != 0 {
		goto f1
	}
	bj = gf
f2:
	QI = m.G1
	if QI == 0 {
		goto f3
	}
	mQ = jd
	mR = r4
	cp = je
f4:
	QN = m.G1
	if QN == 0 {
		goto f5
	}
	gg = mQ
	mS = mR
f6:
	QQ = m.G1
	if base.B2i32(QQ == 0)|base.B2i32(k == 49) != 0 {
		goto f7
	}
f8:
	QS = m.G1
	if QS == 0 {
		goto f9
	}
	mT = mS
ga:
	QU = m.G1
	if QU == 0 {
		goto gb
	}
	mU = mT
gc:
	QW = m.G1
	if base.B2i32(QW == 0)|base.B2i32(k == 50) != 0 {
		goto gd
	}
	r6 = mU
ge:
	QZ = m.G1
	if QZ == 0 {
		goto gf
	}
	Ch = gg
	Ci = r6
gg:
	mV = Ch
	Cj = Ci
gh:
	Q3 = m.G1
	if Q3 == 0 {
		goto gi
	}
	jf = Cj
gj:
	Q5 = m.G1
	if base.B2i32(Q5 == 0)|base.B2i32(k == 51) != 0 {
		goto gk
	}
gl:
	Q7 = m.G1
	if Q7 == 0 {
		jO = b6
		m1 = mV
		m2 = jf
		m3 = cp
		dR = bj
		cP = cC
		jP = cE
		c9 = cF
		goto B
	}
	mW = mV
	Ck = jf
gm:
	Q8 = m.G1
	if Q8 == 0 {
		goto gn
	}
	mX = Ck
gp:
	Ra = m.G1
	if Ra == 0 {
		goto gq
	}
	mY = mX
gr:
	Rc = m.G1
	if base.B2i32(Rc == 0)|base.B2i32(k == 52) != 0 {
		goto gs
	}
	r7 = mY
gt:
	Rf = m.G1
	if Rf == 0 {
		goto gu
	}
	Cn = mW
	Co = r7
gv:
	mZ = Cn
	Cp = Co
gw:
	Rj = m.G1
	if Rj == 0 {
		goto gx
	}
	m0 = Cp
gy:
	Rl = m.G1
	if base.B2i32(Rl == 0)|base.B2i32(k == 53) != 0 {
		goto gz
	}
gA:
	Rn = m.G1
	if Rn == 0 {
		goto gB
	}
	EG = b6
	Cs = m0
	Ct = bj
	EH = cE
gC:
	jO = EG
	m1 = mZ
	m2 = Cs
	m3 = cp
	dR = Ct
	cP = cC
	jP = EH
	c9 = cF
B:
	Ro = m.G1
	if Ro == 0 {
		goto gD
	}
	g8 = jO
	r8 = m1
	dS = m2
	dT = m3
	cT = jP
gE:
	Rp = m.G1
	if base.B2i32(Rp == 0)|base.B2i32(k == 54) != 0 {
		goto gF
	}
	b1 = ao
gG:
	Sh = m.G1
	if Sh != 0 {
		goto gH
	}
	nd = base.B2i32(b1 == 0)
gI:
	Si = m.G1
	if Si == 0 {
		goto gJ
	}
	cU = g8
	sn = nd
	so = dR
	nk = cP
	em = af
	dW = ai
	en = bZ
	eo = b0
	ep = cd
	dX = ad
	ey = c9
gK:
	Sn = m.G1
	if Sn == 0 {
		goto gL
	}
	jm = sn
	jn = so
gM:
	Sq = m.G1
	if base.B2i32(Sq == 0)|base.B2i32(k == 55) != 0 {
		goto gN
	}
gO:
	Ss = m.G1
	if Ss == 0 {
		g9 = cU
		gj = jm
		gk = jn
		gl = nk
		gm = em
		gn = dW
		gp = en
		gq = eo
		gr = ep
		gs = dX
		ha = ey
		goto y
	}
	dY = jm
	Da = jn
gP:
	St = m.G1
	if St == 0 {
		goto gQ
	}
	nm = Da
	fd = nk
gR:
	Sx = m.G1
	if base.B2i32(Sx == 0)|base.B2i32(k == 56) != 0 {
		goto gS
	}
gT:
	Sz = m.G1
	if Sz == 0 {
		goto gU
	}
	nn = nm
gV:
	SB = m.G1
	if SB == 0 {
		goto gW
	}
	no = nn
gX:
	SD = m.G1
	if base.B2i32(SD == 0)|base.B2i32(k == 57) != 0 {
		goto gY
	}
gZ:
	np = no
g0:
	SF = m.G1
	if SF == 0 {
		goto g1
	}
	nq = dY
g2:
	SH = m.G1
	if base.B2i32(SH == 0)|base.B2i32(k == 58) != 0 {
		goto g3
	}
g4:
	g9 = cU
	gj = nq
	gk = np
	gl = fd
	gm = em
	gn = dW
	gp = en
	gq = eo
	gr = ep
	gs = dX
	ha = ey
y:
	SJ = m.G1
	if base.B2i32(SJ == 0)|base.B2i32(k == 59) != 0 {
		goto g5
	}
g6:
	cr = aq
	cQ = bm
	bF = g9
	dZ = gj
	bk = dS
	bv = dT
	c4 = gk
	b2 = gl
	bn = ag
	a3 = gm
	a4 = gn
	a5 = gp
	a6 = gq
	a7 = gr
	a8 = b1
	a9 = gs
	bG = cT
	bH = ha
	bI = br
	bJ = bo
	bb = bp
	bc = bq
d:
	SL = m.G1
	if SL == 0 {
		goto g7
	}
	nr = dZ
g8:
	SN = m.G1
	if SN == 0 {
		goto g9
	}
	eq = nr
	c5 = c4
ha:
	SO = m.G1
	if SO == 0 {
		goto hb
	}
	ns = cr
	fe = cQ
hc:
	SQ = m.G1
	if base.B2i32(SQ == 0)|base.B2i32(k == 60) != 0 {
		goto hd
	}
he:
	SS = m.G1
	if SS == 0 {
		goto hf
	}
	nt = ns
hg:
	SV = m.G1
	if SV == 0 {
		goto hh
	}
	nu = nt
hi:
	SX = m.G1
	if base.B2i32(SX == 0)|base.B2i32(k == 61) != 0 {
		goto hj
	}
	sp = nu
hk:
	S0 = m.G1
	if S0 == 0 {
		goto hl
	}
	Dg = sp
	Dh = fe
hm:
	Di = Dg
	nv = Dh
hn:
	S4 = m.G1
	if S4 == 0 {
		goto ho
	}
	jo = Di
hp:
	S6 = m.G1
	if base.B2i32(S6 == 0)|base.B2i32(k == 62) != 0 {
		goto hq
	}
hr:
	S8 = m.G1
	if S8 == 0 {
		aA = jo
		aB = nv
		aC = c
		aW = bF
		aD = eq
		aE = bk
		aF = bv
		aG = c5
		aH = b2
		aI = bn
		aJ = a3
		aK = d
		aL = f
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = j
		aU = g
		aX = bG
		aY = bH
		aZ = bI
		a0 = bJ
		a1 = bb
		a2 = bc
		goto b
	}
	d0 = jo
	gt = nv
hs:
	S9 = m.G1
	if S9 == 0 {
		goto ht
	}
	d1 = eq
	sr = b2
	nx = bn
	ss = f
hu:
	Tb = m.G1
	if Tb == 0 {
		goto hv
	}
	tn = bF
	st = c5
	su = sr
	sv = j
	ez = bG
	eA = bH
	eB = bI
	eC = bJ
hw:
	Tc = m.G1
	if Tc == 0 {
		goto hx
	}
	nF = gt
	tp = tn
	nG = bk
	sO = bv
	sP = st
	sQ = su
	sR = nx
	sS = ss
	sT = sv
hy:
	Tz = m.G1
	if base.B2i32(Tz == 0)|base.B2i32(k == 63) != 0 {
		goto hz
	}
hA:
	DT = nF
	hb = tp
	gx = nG
	gy = sO
	gz = sP
	gA = sQ
	gB = sR
	gC = sS
	es = sT
hB:
	TB = m.G1
	if TB == 0 {
		goto hC
	}
	nH = DT
hD:
	TD = m.G1
	if base.B2i32(TD == 0)|base.B2i32(k == 64) != 0 {
		goto hE
	}
hF:
	sV = nH
	tq = hb
	sW = gx
	sX = gy
	sY = gz
	sZ = gA
	s0 = gB
	s1 = gC
	s2 = es
	tr = ez
	ts = eA
	tt = eB
	tu = eC
aa:
	TF = m.G1
	if TF != 0 {
		goto hG
	}
	DV = d1
hH:
	nI = sV
	tv = tq
	nJ = sW
	nK = sX
	nL = sY
	nM = sZ
	nN = s0
	nO = s1
	jw = DV
	or = tr
	os = ts
	ot = tt
	ou = tu
ab:
	TG = m.G1
	if TG == 0 {
		goto hI
	}
	ov = tv
hJ:
	TH = m.G1
	if base.B2i32(TH == 0)|base.B2i32(k == 65) != 0 {
		goto hK
	}
hL:
	DW = d0
	jx = nI
	hc = ov
	gD = d1
	gE = nJ
	gF = nK
	gG = nL
	gH = nM
	gI = nN
	gJ = nO
	gK = jw
	hd = or
	he = os
	hf = ot
	hg = ou
hM:
	TJ = m.G1
	if TJ == 0 {
		goto hN
	}
	nP = DW
hO:
	TM = m.G1
	if TM == 0 {
		goto hP
	}
	nQ = nP
hQ:
	TO = m.G1
	if base.B2i32(TO == 0)|base.B2i32(k == 66) != 0 {
		goto hR
	}
	s3 = nQ
hS:
	TR = m.G1
	if TR == 0 {
		goto hT
	}
	DZ = s3
	D0 = jx
hU:
	D1 = DZ
	nR = D0
hV:
	TV = m.G1
	if TV == 0 {
		goto hW
	}
	jy = D1
hX:
	TX = m.G1
	if base.B2i32(TX == 0)|base.B2i32(k == 67) != 0 {
		goto hY
	}
hZ:
	TZ = m.G1
	if TZ == 0 {
		aA = jy
		aB = nR
		aC = c
		aW = hc
		aD = gD
		aE = gE
		aF = gF
		aG = gG
		aH = gH
		aI = gI
		aJ = a3
		aK = d
		aL = gJ
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = gK
		aU = g
		aX = hd
		aY = he
		aZ = hf
		a0 = hg
		a1 = bb
		a2 = bc
		goto b
	}
	nS = jy
	D2 = nR
	hh = hc
	gL = gD
	gM = gE
	gN = gF
	gO = gG
	gP = gH
	gQ = gI
	gR = a3
	gS = gJ
	gT = a4
	gU = a5
	gV = a6
	gW = a7
	et = a8
	gX = a9
	gY = gK
	hi = hd
	hj = he
	hk = hf
	hl = hg
	hm = bb
	hn = bc
h0:
	T1 = m.G1
	if T1 == 0 {
		goto h1
	}
	nT = nS
	fg = D2
h2:
	T3 = m.G1
	if base.B2i32(T3 == 0)|base.B2i32(k == 68) != 0 {
		goto h3
	}
h4:
	T5 = m.G1
	if T5 == 0 {
		goto h5
	}
	nU = nT
h6:
	T7 = m.G1
	if T7 == 0 {
		goto h7
	}
	nV = nU
h8:
	T9 = m.G1
	if base.B2i32(T9 == 0)|base.B2i32(k == 69) != 0 {
		goto h9
	}
	s4 = nV
ia:
	Uc = m.G1
	if Uc == 0 {
		goto ib
	}
	D5 = s4
ic:
	D6 = D5
id:
	Uh = m.G1
	if Uh == 0 {
		goto ie
	}
	jz = D6
ig:
	Uj = m.G1
	if base.B2i32(Uj == 0)|base.B2i32(k == 70) != 0 {
		goto ih
	}
ii:
	Ul = m.G1
	if base.B2i32(Ul == 0)|base.B2i32(k == 71) != 0 {
		goto ij
	}
ik:
	aA = jz
	aB = fg
	aC = c
	aW = hh
	aD = gL
	aE = gM
	aF = gN
	aG = gO
	aH = gP
	aI = gQ
	aJ = gR
	aK = d
	aL = gS
	aM = gT
	aN = gU
	aO = gV
	aP = e
	aQ = gW
	aR = et
	aS = gX
	aT = gY
	aU = g
	aX = hi
	aY = hj
	aZ = hk
	a0 = hl
	a1 = hm
	a2 = hn
b:
	Un = m.G1
	if Un == 0 {
		goto il
	}
	s5 = aA
im:
	Up = m.G1
	if base.B2i32(Up == 0)|base.B2i32(k == 72) != 0 {
		goto in
	}
io:
	Ur = m.G1
	if Ur == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	EP = m.G2
	EQ = m.G2
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)))
	*(*int32)(unsafe.Add(a, uint32(EP))) = ER - 148
	ES = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ES)))
	ET = *(*int32)(unsafe.Add(a, uint32(ak)))
	EU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	EV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	UC = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	EW = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	EX = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	EY = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	EZ = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	E0 = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	E1 = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	E2 = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	UD = *(*int64)(unsafe.Add(a, uint32(ak)+52))
	E3 = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	E4 = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	E5 = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	E6 = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	E7 = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	E8 = *(*int32)(unsafe.Add(a, uint32(ak)+80))
	E9 = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	Fa = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	Fb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	Fc = *(*int32)(unsafe.Add(a, uint32(ak)+96))
	UE = *(*int64)(unsafe.Add(a, uint32(ak)+100))
	UF = *(*int64)(unsafe.Add(a, uint32(ak)+108))
	Fd = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	Fe = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	UG = *(*int64)(unsafe.Add(a, uint32(ak)+124))
	UH = *(*int64)(unsafe.Add(a, uint32(ak)+132))
	UI = *(*int64)(unsafe.Add(a, uint32(ak)+140))
	Ff = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ac = ET
	cV = Ff
	cW = EU
	cG = EV
	av = UC
	bd = EW
	tw = EX
	at = EY
	jQ = EZ
	au = E0
	fs = E1
	tx = E2
	ah = E3
	ty = E4
	eD = E5
	X = E6
	be = E7
	aj = E8
	bf = E9
	Y = Fa
	Z = Fb
	aa = Fc
	bK = Fd
	bL = Fe
	s6 = UD
	cR = UE
	ab = UF
	R = UG
	S = UH
	T = UI
	goto az
a:
	Ut = m.G2
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Uu))) = I
	Uv = m.G2
	Uw = m.G2
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	*(*int32)(unsafe.Add(a, uint32(Uv))) = Ux + 4
	Uy = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(Uy)))
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(am)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(am)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(am)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(am)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(am)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(am)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(am)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(am)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(am)+124)) = O
	*(*int64)(unsafe.Add(a, uint32(am)+132)) = P
	*(*int64)(unsafe.Add(a, uint32(am)+140)) = Q
	Uz = m.G2
	UA = m.G2
	UB = *(*int32)(unsafe.Add(a, uint32(UA)))
	*(*int32)(unsafe.Add(a, uint32(Uz))) = UB + 148
	m.StepsLeft = b
	return 0
aA:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	k = Fm
	goto aB
aC:
	Fo = m.G0
	ow = Fo - 336
	m.G0 = ow
	*(*int32)(unsafe.Add(a, uint32(ow)+276)) = 0
	tz = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fp = *(*int32)(unsafe.Add(a, uint32(tz)+116))
	jR = base.B2i32(Fp == 5)
	h = ow
	ay = tz
	goto aD
aE:
	if jR != 0 {
		hq = jR
		ct = jQ
		cu = fs
		cv = eD
		d4 = s6
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = 0
	D7 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = 5
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = D7
	jS = h + 256
	cS = D7
	goto aF
aG:
	m.StepsLeft = b - 1
	Fs = Fn1682(m, 16969027, jS)
	a = m.M
	b = m.StepsLeft
	Ft = m.G1
	if Ft == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jS
		s = at
		t = jQ
		u = au
		v = fs
		w = ah
		x = ay
		y = eD
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 0
		goto a
	}
	b7 = Fs
	goto aH
aI:
	Fv = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	jT = Fv
	goto aJ
aK:
	if jT != 0 {
		tD = jT
		oB = fs
		oC = eD
		goto aT
	}
	jU = base.B2i32(b7 == 0)
	goto aL
aM:
	if jU != 0 {
		oy = jU
		oz = fs
		oA = eD
		goto aR
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	jV = h + 280
	ho = Fz
	goto aN
aO:
	tB = 0
	m.StepsLeft = b - 1
	FB = Fn1706(m, ho, b7, -1, 165, tB, jV, tB)
	a = m.M
	b = m.StepsLeft
	tC = 1
	FC = m.G1
	if FC == tC {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jV
		s = at
		t = b7
		u = au
		v = ho
		w = ah
		x = ay
		y = eD
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = tC
		goto a
	}
	hp = FB
	goto aP
aQ:
	if hp == 1 {
		goto iq
	}
	ox = hp
ir:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = ox
	tG = ox
	eE = ho
	jW = hp
	goto aW
iq:
	ox = 11
	goto ir
aS:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = 7
	hq = oy
	ct = b7
	cu = oz
	cv = oA
	d4 = cS
	goto w
aU:
	tE = base.B2i32(b7 == 0)
	if b7 == 0 {
		hq = tE
		ct = b7
		cu = oB
		cv = oC
		d4 = cS
		goto w
	}
	tF = tE
	goto aV
aX:
	FH = *(*int32)(unsafe.Add(a, _consts[58]))
	jX = base.B2i32(FH == 0)
	goto aY
aZ:
	if jX != 0 {
		tJ = jX
		ft = jW
		goto a5
	}
	FJ = *(*int32)(unsafe.Add(a, _consts[59]))
	jY = FJ
	goto a0
a1:
	m.StepsLeft = b - 1
	FL = m.T0[jY].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	b = m.StepsLeft
	FM = m.G1
	if FM == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jY
		s = at
		t = b7
		u = au
		v = eE
		w = ah
		x = ay
		y = jW
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 2
		goto a
	}
	oD = FL
	goto a2
a3:
	FO = 18697960
	FP = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = FP - oD
	FQ = 18697996
	FR = *(*int32)(unsafe.Add(a, _consts[61]))
	tH = FR - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = tH
	tI = tH
	goto a4
a6:
	FT = *(*int32)(unsafe.Add(a, _consts[62]))
	jZ = FT
	goto a7
a8:
	m.StepsLeft = b - 1
	m.T0[jZ].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	FV = m.G1
	if FV == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jZ
		s = at
		t = b7
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 3
		goto a
	}
	goto a9
ba:
	oE = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if oE != 0 {
		hq = oE
		ct = b7
		cu = eE
		cv = ft
		d4 = cS
		goto w
	}
	FX = *(*int32)(unsafe.Add(a, uint32(h)+280))
	oF = oE
	fu = FX
	goto bb
bc:
	m.StepsLeft = b - 1
	FZ = Fn1707(m, fu)
	a = m.M
	b = m.StepsLeft
	F0 = m.G1
	if F0 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = oF
		s = at
		t = fu
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 4
		goto a
	}
	oG = FZ
	goto bd
be:
	m.StepsLeft = b - 1
	F2 = Fn1713(m, fu)
	a = m.M
	b = m.StepsLeft
	F3 = m.G1
	if F3 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = oG
		s = at
		t = fu
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 5
		goto a
	}
	oH = F2
	goto bf
bg:
	F5 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if F5 == 0 {
		goto is
	}
it:
	*(*int32)(unsafe.Add(a, uint32(ay)+116)) = 5
	F6 = *(*int32)(unsafe.Add(a, uint32(ay)+120))
	tK = F6 + 1
	*(*int32)(unsafe.Add(a, uint32(ay)+120)) = tK
	tL = tK
	goto bh
is:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = oH
	goto it
bi:
	eF = hq
	goto bj
bk:
	tM = 0
	m.StepsLeft = b - 1
	Fn2917(m, ac, cV, 64, tM, cW, cG, -1, tM, eF)
	a = m.M
	b = m.StepsLeft
	F9 = m.G1
	if F9 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = eF
		s = at
		t = ct
		u = au
		v = cu
		w = ah
		x = ay
		y = cv
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = d4
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 6
		goto a
	}
	goto bl
bm:
	Gb = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	hr = Gb
	i = ac + 44
	goto bn
bo:
	if hr != 0 {
		aA = ac
		aB = hr
		aC = cG
		aW = av
		aD = bd
		aE = eF
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = d4
		aY = cR
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if Gd != 0 {
		aA = ac
		aB = hr
		aC = hs
		aW = av
		aD = bd
		aE = eF
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = d4
		aY = cR
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(Ge)+4)))
	D8 = *(*int64)(unsafe.Add(a, uint32(hs+Gf*104)+168))
	j0 = base.B2i32(av <= D8)
	b8 = hs
	jA = D8
	goto bp
bq:
	tN = Gg
	goto br
bs:
	tO = 1
	m.StepsLeft = b - 1
	Fn2887(m, ac, b8, tO, av)
	a = m.M
	b = m.StepsLeft
	Gi = m.G1
	if Gi == tO {
		l = ac
		n = fv
		o = i
		p = b8
		J = av
		q = bd
		r = eG
		s = at
		t = ct
		u = au
		v = cu
		w = ah
		x = ay
		y = cv
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = g0
		L = jA
		N = ab
		O = R
		P = S
		Q = T
		I = 7
		goto a
	}
	goto bt
bu:
	Gk = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if Gk != 0 {
		aA = ac
		aB = fv
		aC = b8
		aW = av
		aD = bd
		aE = eG
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = g0
		aY = jA
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	if Gl != 0 {
		aA = ac
		aB = fv
		aC = b8
		aW = av
		aD = bd
		aE = eG
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = g0
		aY = jA
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	Gn = int32(*(*uint16)(unsafe.Add(a, uint32(Gm)+4)))
	eu = *(*int64)(unsafe.Add(a, uint32(b8+Gn*104)+168))
	j1 = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	if j1 == 0 {
		goto iu
	}
	j2 = eG
iv:
	Go = base.B2i32(j1 == 0)
	if j1 == 0 {
		fv = Go
		eG = j2
		g0 = eu
		goto R
	}
	tQ = base.B2i32(av < eu)
	if av < eu {
		fv = tQ
		eG = j2
		g0 = eu
		goto R
	}
	tR = tQ
	tS = j2
	D9 = eu
	goto bv
iu:
	tP = base.B2i32(av <= eu)
	if av <= eu {
		oI = j1
		j3 = tP
		cf = eu
		goto Q
	}
	j2 = tP
	goto iv
bw:
	Gq = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(Gq)+4)))
	s7 = *(*int64)(unsafe.Add(a, uint32(oJ*104+b8)+168))
	if s7 != av {
		aA = ac
		aB = oJ
		aC = b8
		aW = av
		aD = bd
		aE = j3
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = cf
		aY = s7
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	oK = b8 + oJ*104
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+92))
	tT = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	Gr = *(*int32)(unsafe.Add(a, uint32(oK)+80))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	Gt = *(*int32)(unsafe.Add(a, uint32(ac)))
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+68))
	Gv = *(*int32)(unsafe.Add(a, _consts[63]))
	Gw = *(*int32)(unsafe.Add(a, uint32(oL)))
	cw = tT - tU
	c = Gw
	V = Gu
	eH = oK
	ht = Gv
	f = tU
	j = tT
	g = Gs
	fh = s7
	goto bx
by:
	tV = Gx
	goto bz
bA:
	Gy = m.G1
	if base.B2i32(Gy == 0)|base.B2i32(k == 8) != 0 {
		goto iw
	}
	j4 = ht
ix:
	GB = m.G1
	if j4 != 0 {
		goto iy
	}
	tW = 1
iz:
	if tW == 0 {
		nW = av
		tY = j4
		tZ = ay
		goto bJ
	}
	j5 = j4
	goto bB
iw:
	m.StepsLeft = b - 1
	Gz = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	GA = m.G1
	if GA == 1 {
		l = ac
		n = cw
		o = i
		p = c
		J = av
		q = bd
		r = V
		s = at
		t = eH
		u = au
		v = ht
		w = ah
		x = ay
		y = f
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fh
		N = ab
		O = R
		P = S
		Q = T
		I = 8
		goto a
	}
	j4 = Gz
	goto ix
iy:
	tW = GB
	goto iz
bC:
	jB = av
	goto bD
bE:
	m.StepsLeft = b - 1
	GE = Fn1662(m, jB)
	a = m.M
	b = m.StepsLeft
	GF = m.G1
	if GF == 1 {
		l = ac
		n = cw
		o = i
		p = c
		J = jB
		q = bd
		r = V
		s = at
		t = eH
		u = au
		v = j5
		w = ah
		x = ay
		y = f
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fh
		N = ab
		O = R
		P = S
		Q = T
		I = 9
		goto a
	}
	j6 = GE
	goto bF
bG:
	tX = GG
	goto bH
bK:
	t0 = 0
	t1 = base.B2i32(cw < -15)
	if cw < -15 {
		jC = nW
		hv = bd
		j8 = t1
		d = t0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	aA = ac
	aB = cw
	aC = c
	aW = nW
	aD = bd
	aE = V
	aF = at
	aG = eH
	aH = au
	aI = t1
	aJ = ah
	aK = t0
	aL = f
	aM = X
	aN = be
	aO = aj
	aP = bf
	aQ = Y
	aR = Z
	aS = aa
	aT = j
	aU = g
	aX = cf
	aY = fh
	aZ = ab
	a0 = R
	a1 = S
	a2 = T
	goto b
bL:
	hu = base.I32_wrap_i64(nX)
	t3 = base.B2i32(hu == 0)
	if hu == 0 {
		jC = nX
		hv = t3
		j8 = hu
		d = j7
		goto S
	}
	base.MemoryFill(m, j7, int32(0), hu)
	t4 = t3
	t5 = hu
	goto bM
bN:
	GK = *(*int32)(unsafe.Add(a, uint32(i)))
	if GK != 0 {
		aA = ac
		aB = cw
		aC = c
		aW = jC
		aD = hv
		aE = V
		aF = at
		aG = eH
		aH = au
		aI = j8
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fh
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	j9 = eH + 80
	if cw != 0 {
		goto iA
	}
iB:
	t6 = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(j9)+40))
	if t6 == GL {
		goto iC
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t7 = GN << 8
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	t8 = t7
	oM = t7 | GO
iD:
	eI = t8
	bw = oM
	ka = base.B2i32(f <= oM)
	aw = t6
	e = j9
	goto bO
iA:
	base.MemoryCopy(m, d, c+f, cw)
	goto iB
iC:
	GM = *(*int32)(unsafe.Add(a, uint32(j9)+44))
	t8 = hv
	oM = GM
	goto iD
bP:
	if ka == 0 {
		goto iE
	}
	Ea = jC
	ua = ka
	Eb = fh
iF:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = 267
	ub = *(*int32)(unsafe.Add(a, uint32(ac)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = uc
	kb = ub
	fw = uc
	fi = Ea
	eJ = ua
	fj = Eb
	goto bQ
iE:
	nY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	nZ = base.I64_extend_i32_s(f)
	t9 = base.B2i32(nY <= nZ)
	if nY <= nZ {
		eK = ac
		hx = cw
		n0 = nY
		ui = t9
		U = nZ
		goto b6
	}
	Ea = nY
	ua = t9
	Eb = nZ
	goto iF
bR:
	m.StepsLeft = b - 1
	Fn2841(m, kb, 16980810, h)
	a = m.M
	b = m.StepsLeft
	GR = m.G1
	if GR == 1 {
		l = kb
		n = fw
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 10
		goto a
	}
	goto bS
bT:
	GT = base.B2i32(d == 0)
	if d == 0 {
		aA = GT
		aB = fw
		aC = c
		aW = fi
		aD = eI
		aE = V
		aF = at
		aG = bw
		aH = au
		aI = eJ
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fj
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	GU = *(*int32)(unsafe.Add(a, _consts[58]))
	kc = base.B2i32(GU == 0)
	goto bU
bV:
	if kc != 0 {
		uh = kc
		ke = fw
		goto b1
	}
	GW = *(*int32)(unsafe.Add(a, _consts[59]))
	kd = GW
	goto bW
bX:
	m.StepsLeft = b - 1
	GY = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	GZ = m.G1
	if GZ == 1 {
		l = kd
		n = fw
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 11
		goto a
	}
	oN = GY
	goto bY
bZ:
	G4 = 18697960
	ud = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ud - oN
	G5 = 18697996
	G6 = *(*int32)(unsafe.Add(a, _consts[61]))
	ue = G6 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = ue
	uf = ue
	ug = ud
	goto b0
b2:
	G8 = *(*int32)(unsafe.Add(a, _consts[62]))
	hw = G8
	goto b3
b4:
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	Ha = m.G1
	if Ha == 1 {
		l = hw
		n = ke
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 12
		goto a
	}
	goto b5
b7:
	uj = 1
	da = c + bw
	db = h + 328
	oO = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	if 0 <= oO {
		goto iG
	}
	uk = 255
	ul = oO & uk
	um = int32(*(*int8)(unsafe.Add(a, uint32(da)+1)))
	oP = um & uk
	if 0 <= um {
		goto iH
	}
	un = int32(*(*int8)(unsafe.Add(a, uint32(da)+2)))
	hy = (un&127 | ul<<14) & 2080895
	if 0 <= un {
		goto iI
	}
	uo = int32(*(*int8)(unsafe.Add(a, uint32(da)+3)))
	kf = (oP<<14 | uo&127) & 2080895
	if 0 <= uo {
		goto iJ
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(da)+4)))
	oQ = up | hy<<14
	uq = base.I32_extend8_s(up)
	if 0 <= uq {
		goto iK
	}
	ur = int32(*(*int8)(unsafe.Add(a, uint32(da)+5)))
	oR = ur&255 | kf<<14
	kg = kf | hy<<7
	if 0 <= ur {
		goto iL
	}
	us = int32(*(*int8)(unsafe.Add(a, uint32(da)+6)))
	ut = us&255 | oQ<<14
	if 0 <= us {
		goto iM
	}
	uv = int32(*(*int8)(unsafe.Add(a, uint32(da)+7)))
	uw = uv&255 | oR<<14
	ux = ut & 2080895
	if 0 <= uv {
		goto iN
	}
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(da)+8)))
	uy = 15
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(uw<<8&532709120|(Hd|ux<<(uint(uy)%32))) | base.I64_extend_i32_u(int32(uint32(uq)>>3)&uy|kg<<4)<<32
	dc = 9
e:
	kh = base.B2i32(V != uj)
	cX = uj
	cx = dc + bw
	goto b8
iG:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oO) & 255
	dc = 1
	goto e
iH:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(ul<<7&16256 | oP)
	dc = 2
	goto e
iI:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(hy | oP<<7&16256)
	dc = 3
	goto e
iJ:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(kf | hy<<7)
	dc = 4
	goto e
iK:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oQ|kf<<7) | base.I64_extend_i32_u(int32(uint32(hy)>>18))<<32
	dc = 5
	goto e
iL:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oR|oQ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kg)>>18))<<32
	dc = 6
	goto e
iM:
	uu = 7
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(ut&-266354561|oR<<(uint(uu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kg)>>11))<<32
	dc = uu
	goto e
iN:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(uw&-266354561|ux<<7) | base.I64_extend_i32_u(int32(uint32(kg)>>4))<<32
	dc = 8
	goto e
b9:
	if kh != 0 {
		o2 = eK
		o3 = hx
		b4 = n0
		uX = kh
		uY = at
		Ec = cf
		goto cq
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	if Hf != 0 {
		goto iO
	}
	jD = 0
iP:
	n1 = n0 - jD
	ki = base.I32_wrap_i64(n1)
	uz = base.B2i32(f < ki)
	if uz == 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+44)) = 267
	uR = *(*int32)(unsafe.Add(a, uint32(eK)))
	Hn = *(*int32)(unsafe.Add(a, uint32(uR)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = Hn
	kl = uR
	eL = h + 240
	fk = n1
	eM = uz
	eN = ki
	fl = jD
	goto ca
iO:
	Hg = *(*int32)(unsafe.Add(a, uint32(e)+96))
	jD = base.I64_extend_i32_u(Hg + 1)
	goto iP
iQ:
	if cx < ki {
		goto iR
	}
	o0 = bw
	hA = cx
iS:
	hB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if hA < hB {
		goto iT
	}
	fx = hA
iU:
	Hl = base.B2i32(hB <= fx)
	if hB <= fx {
		ae = eK
		ax = hx
		jE = n1
		pu = Hl
		hS = hB
		W = o0
		hT = cX
		hU = fx
		hV = ah
		pv = aj
		jF = jD
		goto T
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(c+fx))))
	uQ = base.B2i32(Hm == 0)
	ae = eK
	ax = hx
	jE = n1
	pu = uQ
	hS = hB
	W = o0
	hT = cX
	hU = fx + uQ
	hV = ah
	pv = aj
	jF = jD
	goto T
iR:
	oS = cx
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+oS))))
	oT = 0
	uA = oS + base.B2i32(Hh == oT)
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(uA+c))))
	oU = base.B2i32(Hi == oT) + uA
	dd = oU + c
	de = h + 328
	oV = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	if oT <= oV {
		goto iW
	}
	uB = 255
	uC = oV & uB
	uD = int32(*(*int8)(unsafe.Add(a, uint32(dd)+1)))
	oW = uD & uB
	if 0 <= uD {
		goto iX
	}
	uE = int32(*(*int8)(unsafe.Add(a, uint32(dd)+2)))
	hz = (uE&127 | uC<<14) & 2080895
	if 0 <= uE {
		goto iY
	}
	uF = int32(*(*int8)(unsafe.Add(a, uint32(dd)+3)))
	kj = (oW<<14 | uF&127) & 2080895
	if 0 <= uF {
		goto iZ
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	oX = uG | hz<<14
	uH = base.I32_extend8_s(uG)
	if 0 <= uH {
		goto i0
	}
	uI = int32(*(*int8)(unsafe.Add(a, uint32(dd)+5)))
	oY = uI&255 | kj<<14
	kk = kj | hz<<7
	if 0 <= uI {
		goto i1
	}
	uJ = int32(*(*int8)(unsafe.Add(a, uint32(dd)+6)))
	uK = uJ&255 | oX<<14
	if 0 <= uJ {
		goto i2
	}
	uM = int32(*(*int8)(unsafe.Add(a, uint32(dd)+7)))
	uN = uM&255 | oY<<14
	uO = uK & 2080895
	if 0 <= uM {
		goto i3
	}
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	uP = 15
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uN<<8&532709120|(Hj|uO<<(uint(uP)%32))) | base.I64_extend_i32_u(int32(uint32(uH)>>3)&uP|kk<<4)<<32
	df = 9
f:
	oZ = df + oU
	if oZ < ki {
		oS = oZ
		goto iV
	}
	o0 = oU
	hA = oZ
	goto iS
iW:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oV) & 255
	df = 1
	goto f
iX:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uC<<7&16256 | oW)
	df = 2
	goto f
iY:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(hz | oW<<7&16256)
	df = 3
	goto f
iZ:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(kj | hz<<7)
	df = 4
	goto f
i0:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oX|kj<<7) | base.I64_extend_i32_u(int32(uint32(hz)>>18))<<32
	df = 5
	goto f
i1:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oY|oX<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kk)>>18))<<32
	df = 6
	goto f
i2:
	uL = 7
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uK&-266354561|oY<<(uint(uL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kk)>>11))<<32
	df = uL
	goto f
i3:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uN&-266354561|uO<<7) | base.I64_extend_i32_u(int32(uint32(kk)>>4))<<32
	df = 8
	goto f
iT:
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(c+hA))))
	fx = hA + base.B2i32(Hk == 0)
	goto iU
cb:
	m.StepsLeft = b - 1
	Fn2841(m, kl, 16980810, eL)
	a = m.M
	b = m.StepsLeft
	Hp = m.G1
	if Hp == 1 {
		l = kl
		n = eL
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 13
		goto a
	}
	goto cc
cd:
	Hr = base.B2i32(d == 0)
	if d == 0 {
		aA = Hr
		aB = eL
		aC = c
		aW = fk
		aD = eM
		aE = V
		aF = eN
		aG = bw
		aH = cX
		aI = cx
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fl
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Hs = *(*int32)(unsafe.Add(a, _consts[58]))
	km = base.B2i32(Hs == 0)
	goto ce
cf:
	if km != 0 {
		uW = km
		ko = eL
		goto cl
	}
	Hu = *(*int32)(unsafe.Add(a, _consts[59]))
	kn = Hu
	goto cg
ch:
	m.StepsLeft = b - 1
	Hw = m.T0[kn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Hx = m.G1
	if Hx == 1 {
		l = kn
		n = eL
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 14
		goto a
	}
	o1 = Hw
	goto ci
cj:
	Hz = 18697960
	uS = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = uS - o1
	HA = 18697996
	HB = *(*int32)(unsafe.Add(a, _consts[61]))
	uT = HB - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = uT
	uU = uT
	uV = uS
	goto ck
cm:
	HD = *(*int32)(unsafe.Add(a, _consts[62]))
	hC = HD
	goto cn
co:
	m.StepsLeft = b - 1
	m.T0[hC].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		l = hC
		n = ko
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 15
		goto a
	}
	goto cp
cr:
	ck = c + cx
	uZ = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	o4 = uZ & 255
	if 0 <= uZ {
		kr = o4
		hE = cX
		ks = ah
		goto C
	}
	u0 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+1)))
	u1 = u0 & 255
	if 0 <= u0 {
		goto i4
	}
	u2 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+2)))
	u3 = 0
	u4 = base.B2i32(u2 < u3)
	if u4 == u3 {
		goto i5
	}
	dg = h + 280
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	if 0 <= o5 {
		goto i6
	}
	u6 = 255
	u7 = o5 & u6
	u8 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+1)))
	o6 = u8 & u6
	if 0 <= u8 {
		goto i7
	}
	u9 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+2)))
	hD = (u9&127 | u7<<14) & 2080895
	if 0 <= u9 {
		goto i8
	}
	va = int32(*(*int8)(unsafe.Add(a, uint32(ck)+3)))
	kp = (o6<<14 | va&127) & 2080895
	if 0 <= va {
		goto i9
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	o7 = vb | hD<<14
	vc = base.I32_extend8_s(vb)
	if 0 <= vc {
		goto ja
	}
	vd = int32(*(*int8)(unsafe.Add(a, uint32(ck)+5)))
	o8 = vd&255 | kp<<14
	kq = kp | hD<<7
	if 0 <= vd {
		goto jb
	}
	ve = int32(*(*int8)(unsafe.Add(a, uint32(ck)+6)))
	vf = ve&255 | o7<<14
	if 0 <= ve {
		goto jc
	}
	vh = int32(*(*int8)(unsafe.Add(a, uint32(ck)+7)))
	vi = vh&255 | o8<<14
	vj = vf & 2080895
	if 0 <= vh {
		goto jd
	}
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+8)))
	vk = 15
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vi<<8&532709120|(HI|vj<<(uint(vk)%32))) | base.I64_extend_i32_u(int32(uint32(vc)>>3)&vk|kq<<4)<<32
	dh = 9
g:
	HJ = *(*int32)(unsafe.Add(a, uint32(h)+280))
	kr = HJ & 2147483647
	hE = dh
	ks = u4
C:
	vl = hE + cx
	Ed = base.I64_extend_i32_s(vl)
	kt = base.B2i32(b4 <= Ed)
	o9 = kr
	pa = hE
	pb = vl
	pc = ks
	pd = ck
	s8 = Ed
	goto cs
i4:
	kr = o4<<7&16256 | u1
	hE = 2
	ks = ah
	goto C
i5:
	u5 = u1 << 7 & 16256
	kr = u2 | (u5 | o4<<14&2080768)
	hE = 3
	ks = u5
	goto C
i6:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o5) & 255
	dh = 1
	goto g
i7:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(u7<<7&16256 | o6)
	dh = 2
	goto g
i8:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(hD | o6<<7&16256)
	dh = 3
	goto g
i9:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(kp | hD<<7)
	dh = 4
	goto g
ja:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o7|kp<<7) | base.I64_extend_i32_u(int32(uint32(hD)>>18))<<32
	dh = 5
	goto g
jb:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o8|o7<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kq)>>18))<<32
	dh = 6
	goto g
jc:
	vg = 7
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vf&-266354561|o8<<(uint(vg)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kq)>>11))<<32
	dh = vg
	goto g
jd:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vi&-266354561|vj<<7) | base.I64_extend_i32_u(int32(uint32(kq)>>4))<<32
	dh = 8
	goto g
ct:
	vm = HK
	goto cu
cv:
	hF = o2
	pe = o3
	vn = kt
	d7 = o9
	vo = bw
	eO = pa
	d8 = pb
	di = pc
	eP = pd
	s9 = s8
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HL = m.G1
	if HL == 0 {
		goto jf
	}
	d9 = vn
	ea = vo
	fm = s9
jg:
	HM = m.G1
	if HM == 0 {
		goto jh
	}
	ku = hF
	eQ = pe
ji:
	HO = m.G1
	if base.B2i32(HO == 0)|base.B2i32(k == 16) != 0 {
		goto jj
	}
jk:
	HQ = m.G1
	if HQ == 0 {
		goto jl
	}
	kv = ku
jm:
	HT = m.G1
	if HT == 0 {
		goto jn
	}
	kw = kv
jo:
	HV = m.G1
	if base.B2i32(HV == 0)|base.B2i32(k == 17) != 0 {
		goto jp
	}
	pf = kw
jq:
	HY = m.G1
	if HY == 0 {
		goto jr
	}
	vt = pf
	vu = eQ
js:
	vv = vt
	kx = vu
jt:
	H2 = m.G1
	if H2 == 0 {
		goto ju
	}
	hG = vv
jv:
	H4 = m.G1
	if base.B2i32(H4 == 0)|base.B2i32(k == 18) != 0 {
		goto jw
	}
jx:
	H6 = m.G1
	if H6 == 0 {
		aA = hG
		aB = kx
		aC = c
		aW = b4
		aD = d9
		aE = V
		aF = d7
		aG = ea
		aH = eO
		aI = d8
		aJ = di
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = eP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fm
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	pg = hG
	ph = kx
jy:
	H7 = m.G1
	if H7 == 0 {
		goto jz
	}
	v8 = d9
	v9 = d7
	wa = ea
	wb = eO
	wc = d8
	wd = di
	we = eP
	Ef = fm
jA:
	hL = pg
	ps = ph
	wf = v8
	pt = v9
	hM = wa
	hN = wb
	eR = wc
	hO = wd
	hP = we
	g1 = Ef
	goto cw
jf:
	vp = int32(uint32(d7) >> 1)
	Ee = base.I64_extend_i32_u(vp)
	d9 = base.B2i32(Ee < b4-s9)
	ea = vp
	fm = Ee
	goto jg
jh:
	if d9 != 0 {
		pg = hF
		ph = pe
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(hF)+44)) = 267
	vq = *(*int32)(unsafe.Add(a, uint32(hF)))
	HN = *(*int32)(unsafe.Add(a, uint32(vq)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = HN
	ku = vq
	eQ = h + 224
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn2841(m, ku, 16980810, eQ)
	a = m.M
	b = m.StepsLeft
	HP = m.G1
	if HP == 1 {
		l = ku
		n = eQ
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 16
		goto a
	}
	goto jk
jl:
	HR = base.B2i32(d == 0)
	if d == 0 {
		aA = HR
		aB = eQ
		aC = c
		aW = b4
		aD = d9
		aE = V
		aF = d7
		aG = ea
		aH = eO
		aI = d8
		aJ = di
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = eP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fm
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	HS = *(*int32)(unsafe.Add(a, _consts[58]))
	kv = base.B2i32(HS == 0)
	goto jm
jn:
	if kv != 0 {
		vv = kv
		kx = eQ
		goto jt
	}
	HU = *(*int32)(unsafe.Add(a, _consts[59]))
	kw = HU
	goto jo
jp:
	m.StepsLeft = b - 1
	HW = m.T0[kw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	HX = m.G1
	if HX == 1 {
		l = kw
		n = eQ
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 17
		goto a
	}
	pf = HW
	goto jq
jr:
	HZ = 18697960
	vr = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = vr - pf
	H0 = 18697996
	H1 = *(*int32)(unsafe.Add(a, _consts[61]))
	vs = H1 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = vs
	vt = vs
	vu = vr
	goto js
ju:
	H3 = *(*int32)(unsafe.Add(a, _consts[62]))
	hG = H3
	goto jv
jw:
	m.StepsLeft = b - 1
	m.T0[hG].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	H5 = m.G1
	if H5 == 1 {
		l = hG
		n = kx
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 18
		goto a
	}
	goto jx
jz:
	ky = ea + d8
	dj = ky + c
	dk = h + 328
	pi = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	if 0 <= pi {
		goto jB
	}
	vw = 255
	vx = pi & vw
	vy = int32(*(*int8)(unsafe.Add(a, uint32(dj)+1)))
	pj = vy & vw
	if 0 <= vy {
		goto jC
	}
	vz = int32(*(*int8)(unsafe.Add(a, uint32(dj)+2)))
	hH = (vz&127 | vx<<14) & 2080895
	if 0 <= vz {
		goto jD
	}
	vA = int32(*(*int8)(unsafe.Add(a, uint32(dj)+3)))
	kz = (pj<<14 | vA&127) & 2080895
	if 0 <= vA {
		goto jE
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+4)))
	pk = vB | hH<<14
	vC = base.I32_extend8_s(vB)
	if 0 <= vC {
		goto jF
	}
	vD = int32(*(*int8)(unsafe.Add(a, uint32(dj)+5)))
	pl = vD&255 | kz<<14
	kA = kz | hH<<7
	if 0 <= vD {
		goto jG
	}
	vE = int32(*(*int8)(unsafe.Add(a, uint32(dj)+6)))
	vF = vE&255 | pk<<14
	if 0 <= vE {
		goto jH
	}
	vH = int32(*(*int8)(unsafe.Add(a, uint32(dj)+7)))
	vI = vH&255 | pl<<14
	vJ = vF & 2080895
	if 0 <= vH {
		goto jI
	}
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+8)))
	vK = 15
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vI<<8&532709120|(H8|vJ<<(uint(vK)%32))) | base.I64_extend_i32_u(int32(uint32(vC)>>3)&vK|kA<<4)<<32
	dl = 9
h:
	kB = dl + ky
	b9 = kB + c
	vL = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	pm = vL & 255
	if 0 <= vL {
		hJ = pm
		kE = 1
		hK = di
		goto D
	}
	vM = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	vN = vM & 255
	if 0 <= vM {
		goto jJ
	}
	vO = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	vP = 0
	vQ = base.B2i32(vO < vP)
	if vQ == vP {
		goto jK
	}
	dm = h + 280
	pn = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if 0 <= pn {
		goto jL
	}
	vS = 255
	vT = pn & vS
	vU = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	po = vU & vS
	if 0 <= vU {
		goto jM
	}
	vV = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	hI = (vV&127 | vT<<14) & 2080895
	if 0 <= vV {
		goto jN
	}
	vW = int32(*(*int8)(unsafe.Add(a, uint32(b9)+3)))
	kC = (po<<14 | vW&127) & 2080895
	if 0 <= vW {
		goto jO
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	pp = vX | hI<<14
	vY = base.I32_extend8_s(vX)
	if 0 <= vY {
		goto jP
	}
	vZ = int32(*(*int8)(unsafe.Add(a, uint32(b9)+5)))
	pq = vZ&255 | kC<<14
	kD = kC | hI<<7
	if 0 <= vZ {
		goto jQ
	}
	v0 = int32(*(*int8)(unsafe.Add(a, uint32(b9)+6)))
	v1 = v0&255 | pp<<14
	if 0 <= v0 {
		goto jR
	}
	v3 = int32(*(*int8)(unsafe.Add(a, uint32(b9)+7)))
	v4 = v3&255 | pq<<14
	v5 = v1 & 2080895
	if 0 <= v3 {
		goto jS
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+8)))
	v6 = 15
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v4<<8&532709120|(H9|v5<<(uint(v6)%32))) | base.I64_extend_i32_u(int32(uint32(vY)>>3)&v6|kD<<4)<<32
	dn = 9
i:
	Ia = *(*int32)(unsafe.Add(a, uint32(h)+280))
	hJ = Ia & 2147483647
	kE = dn
	hK = vQ
D:
	pr = kB + kE
	n2 = base.I64_extend_i32_s(pr)
	v7 = base.B2i32(n2 < b4)
	if n2 < b4 {
		hF = pg
		pe = ph
		vn = v7
		d7 = hJ
		vo = ky
		eO = kB
		d8 = pr
		di = hK
		eP = b9
		s9 = n2
		goto je
	}
	v8 = v7
	v9 = hJ
	wa = ky
	wb = kB
	wc = pr
	wd = hK
	we = b9
	Ef = n2
	goto jA
jB:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pi) & 255
	dl = 1
	goto h
jC:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vx<<7&16256 | pj)
	dl = 2
	goto h
jD:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(hH | pj<<7&16256)
	dl = 3
	goto h
jE:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(kz | hH<<7)
	dl = 4
	goto h
jF:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pk|kz<<7) | base.I64_extend_i32_u(int32(uint32(hH)>>18))<<32
	dl = 5
	goto h
jG:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pl|pk<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kA)>>18))<<32
	dl = 6
	goto h
jH:
	vG = 7
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vF&-266354561|pl<<(uint(vG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kA)>>11))<<32
	dl = vG
	goto h
jI:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vI&-266354561|vJ<<7) | base.I64_extend_i32_u(int32(uint32(kA)>>4))<<32
	dl = 8
	goto h
jJ:
	hJ = pm<<7&16256 | vN
	kE = 2
	hK = di
	goto D
jK:
	vR = vN << 7 & 16256
	hJ = vO | (vR | pm<<14&2080768)
	kE = 3
	hK = vR
	goto D
jL:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pn) & 255
	dn = 1
	goto i
jM:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(vT<<7&16256 | po)
	dn = 2
	goto i
jN:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(hI | po<<7&16256)
	dn = 3
	goto i
jO:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(kC | hI<<7)
	dn = 4
	goto i
jP:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pp|kC<<7) | base.I64_extend_i32_u(int32(uint32(hI)>>18))<<32
	dn = 5
	goto i
jQ:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pq|pp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kD)>>18))<<32
	dn = 6
	goto i
jR:
	v2 = 7
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v1&-266354561|pq<<(uint(v2)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kD)>>11))<<32
	dn = v2
	goto i
jS:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v4&-266354561|v5<<7) | base.I64_extend_i32_u(int32(uint32(kD)>>4))<<32
	dn = 8
	goto i
cx:
	kF = wf
	goto cy
cz:
	if kF == 0 {
		goto jT
	}
	wh = kF
	wi = pt
jU:
	*(*int32)(unsafe.Add(a, uint32(hL)+44)) = 267
	wj = *(*int32)(unsafe.Add(a, uint32(hL)))
	Id = *(*int32)(unsafe.Add(a, uint32(wj)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Id
	fy = wj
	fz = h + 16
	hQ = wh
	hR = wi
	goto cA
jT:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+96))
	wg = base.B2i32(0 <= kG)
	if 0 <= kG {
		wk = hL
		wl = ps
		wm = wg
		kH = kG
		goto cF
	}
	wh = wg
	wi = kG
	goto jU
cB:
	m.StepsLeft = b - 1
	Fn2841(m, fy, 16980810, fz)
	a = m.M
	b = m.StepsLeft
	If = m.G1
	if If == 1 {
		l = fy
		n = fz
		o = i
		p = c
		J = b4
		q = hQ
		r = V
		s = hR
		t = hM
		u = hN
		v = eR
		w = hO
		x = d
		y = f
		z = X
		A = aw
		B = hP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = g1
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 19
		goto a
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1664(m, d)
	a = m.M
	b = m.StepsLeft
	Ih = m.G1
	if Ih == 1 {
		l = fy
		n = fz
		o = i
		p = c
		J = b4
		q = hQ
		r = V
		s = hR
		t = hM
		u = hN
		v = eR
		w = hO
		x = d
		y = f
		z = X
		A = aw
		B = hP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = g1
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 20
		goto a
	}
	goto cE
cG:
	wn = kH + eR
	if kH < f-eR {
		goto jV
	}
	wo = f
jW:
	wp = wn
	wq = wo
	goto cH
jV:
	wo = wn
	goto jW
cI:
	hW = pu
	goto cJ
cK:
	if hW != 0 {
		Im = *(*int32)(unsafe.Add(a, uint32(ae)+44))
		kI = base.B2i32(Im == 0)
		goto cL
	}
	cs = jE
	ye = hW
	yf = hS
	iv = hT
	cJ = hU
	af = hV
	iw = X
	ix = aw
	fN = 0
	iy = Y
	qn = Z
	ad = aa
	bC = jF
	bD = ab
	goto eu
cM:
	if kI != 0 {
		Io = *(*int32)(unsafe.Add(a, uint32(e)))
		Ip = *(*int32)(unsafe.Add(a, uint32(ae)))
		Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+68))
		wr = 1
		ws = aw + wr
		Eg = base.I64_extend_i32_s(ws)
		wt = Io
		wu = ws
		bs = Iq
		cY = wr
		goto cN
	}
	jJ = jE
	ik = hW
	il = hS
	im = hT
	in = kI
	io = hV
	ip = X
	iq = aw
	ir = 1
	is = Y
	it = Z
	iu = aa
	jK = jF
	jL = ab
	goto x
cP:
	tb = int64(*(*int32)(unsafe.Add(a, uint32(eb)+8)))
	Is = base.B2i32(tb < c6)
	if tb < c6 {
		jJ = c6
		ik = eb
		il = kJ
		im = hX
		in = Is
		io = hY
		ip = bs
		iq = ec
		ir = cY
		is = ed
		it = cZ
		iu = ee
		jK = tb
		jL = ta
		goto x
	}
	ww = *(*int32)(unsafe.Add(a, uint32(eb)))
	Ei = base.I64_extend_i32_u(ww)
	pw = ww
	g2 = Ei<<37 + c6
	ba = Ei
	goto cQ
cR:
	m.StepsLeft = b - 1
	Iu = Fn2903(m, ae, g2)
	a = m.M
	b = m.StepsLeft
	Iv = m.G1
	if Iv == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = c6
		q = eb
		r = V
		s = kJ
		t = W
		u = hX
		v = pw
		w = hY
		x = d
		y = f
		z = bs
		A = ec
		B = cY
		C = e
		D = ed
		E = cZ
		F = ee
		G = j
		H = g
		K = g2
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 21
		goto a
	}
	al = Iu
	goto cS
cT:
	Ix = base.B2i32(al == 0)
	if al == 0 {
		jJ = c6
		ik = eb
		il = Ix
		im = hX
		in = al
		io = hY
		ip = bs
		iq = ec
		ir = cY
		is = ed
		it = cZ
		iu = ee
		jK = g2
		jL = ba
		goto x
	}
	wx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if wx <= 3 {
		goto jX
	}
	wy = *(*int32)(unsafe.Add(a, uint32(al)))
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(wy)+2)))
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(wy)+3)))
	wz = Iz<<8 | IA
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = wz
	px = wz
jY:
	hZ = px
	ca = wx
	kK = base.B2i32(px < 4)
	goto cU
jX:
	Iy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	px = Iy
	goto jY
cV:
	if kK == 0 {
		goto jZ
	}
	wB = kK
j0:
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	wC = *(*int32)(unsafe.Add(a, uint32(ae)))
	IC = *(*int32)(unsafe.Add(a, uint32(wC)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = IC
	Ej = ba << 37
	Ek = Ej + c6
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = Ek
	jG = Ek
	kL = h + 176
	fA = wC
	h0 = wB
	jH = Ej
	goto cW
jZ:
	wA = base.B2i32(hZ <= ca)
	if hZ <= ca {
		ev = c6
		eS = eb
		eT = hZ
		wE = wA
		d5 = g2
		goto c0
	}
	wB = wA
	goto j0
cX:
	m.StepsLeft = b - 1
	Fn2841(m, fA, 16980841, kL)
	a = m.M
	b = m.StepsLeft
	IE = m.G1
	if IE == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = jG
		q = kL
		r = V
		s = fA
		t = W
		u = ca
		v = al
		w = h0
		x = d
		y = f
		z = bs
		A = ec
		B = cY
		C = e
		D = ed
		E = cZ
		F = ee
		G = j
		H = g
		K = jH
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 22
		goto a
	}
	goto cY
cZ:
	wD = 1
	py = *(*int32)(unsafe.Add(a, _consts[58]))
	if py != 0 {
		te = jG
		ya = py
		qc = fA
		qd = ca
		qe = h0
		qf = bs
		qg = ec
		qh = wD
		qi = ed
		qj = cZ
		qk = ee
		tf = jH
		goto eh
	}
	n5 = jG
	qm = py
	lh = fA
	li = ca
	lj = h0
	lk = bs
	ll = ec
	lm = wD
	ln = ed
	lo = cZ
	lp = ee
	n6 = jH
	goto W
c1:
	wF = *(*int32)(unsafe.Add(a, uint32(al)))
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(wF))))
	wH = 8
	wI = wG << (uint(wH) % 32)
	wJ = wI | int32(uint32(wG)>>(uint(wH)%32))
	kM = base.B2i32(wJ&65535 == 0)
	kN = wJ
	ar = wF
	h1 = wI
	goto c2
c3:
	if kM == 0 {
		goto j1
	}
	II = base.B2i32(ca <= eT)
	if ca <= eT {
		w0 = II
		w1 = kN
		w2 = cZ
		w3 = h1
		goto ac
	}
	cy = eT + ar
	pz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	pA = pz & 255
	if 0 <= pz {
		eU = pA
		h3 = pz
		h4 = h1
		goto E
	}
	pB = int32(*(*int8)(unsafe.Add(a, uint32(cy)+1)))
	kO = pB & 255
	if 0 <= pB {
		goto j2
	}
	kP = int32(*(*int8)(unsafe.Add(a, uint32(cy)+2)))
	if 0 <= kP {
		goto j3
	}
	do = h + 280
	pC = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	if 0 <= pC {
		goto j4
	}
	wL = 255
	wM = pC & wL
	wN = int32(*(*int8)(unsafe.Add(a, uint32(cy)+1)))
	pD = wN & wL
	if 0 <= wN {
		goto j5
	}
	wO = int32(*(*int8)(unsafe.Add(a, uint32(cy)+2)))
	h2 = (wO&127 | wM<<14) & 2080895
	if 0 <= wO {
		goto j6
	}
	wP = int32(*(*int8)(unsafe.Add(a, uint32(cy)+3)))
	kQ = (pD<<14 | wP&127) & 2080895
	if 0 <= wP {
		goto j7
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	pE = wQ | h2<<14
	wR = base.I32_extend8_s(wQ)
	if 0 <= wR {
		goto j8
	}
	wS = int32(*(*int8)(unsafe.Add(a, uint32(cy)+5)))
	pF = wS&255 | kQ<<14
	kR = kQ | h2<<7
	if 0 <= wS {
		goto j9
	}
	wT = int32(*(*int8)(unsafe.Add(a, uint32(cy)+6)))
	wU = wT&255 | pE<<14
	if 0 <= wT {
		goto ka
	}
	wV = int32(*(*int8)(unsafe.Add(a, uint32(cy)+7)))
	wW = wV&255 | pF<<14
	wX = wU & 2080895
	if 0 <= wV {
		goto kb
	}
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	wY = 15
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wW<<8&532709120|(IJ|wX<<(uint(wY)%32))) | base.I64_extend_i32_u(int32(uint32(wR)>>3)&wY|kR<<4)<<32
j:
	IK = *(*int32)(unsafe.Add(a, uint32(h)+280))
	eU = IK & 2147483647
	h3 = kP
	h4 = kO
E:
	wZ = base.B2i32(eU == 0)
	if eU == 0 {
		w0 = wZ
		w1 = eU
		w2 = h3
		w3 = h4
		goto ac
	}
	fC = eT
	cb = ca
	fD = wZ
	bt = eU
	cH = 1
	fE = h3
	eZ = h4
	goto U
j1:
	fC = eT
	cb = ca
	fD = kM
	bt = kN & 65535
	cH = 0
	fE = cZ
	eZ = h1
	goto U
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = 67108864
	kS = base.B2i32(bs == 1)
	eV = w0
	eW = w1
	eX = w2
	eY = w3
	goto c4
j2:
	eU = kO | pA<<7&16256
	h3 = pB
	h4 = kO
	goto E
j3:
	wK = kO << 7 & 16256
	eU = kP | (wK | pA<<14&2080768)
	h3 = kP
	h4 = wK
	goto E
j4:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pC) & 255
	goto j
j5:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wM<<7&16256 | pD)
	goto j
j6:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(h2 | pD<<7&16256)
	goto j
j7:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(kQ | h2<<7)
	goto j
j8:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pE|kQ<<7) | base.I64_extend_i32_u(int32(uint32(h2)>>18))<<32
	goto j
j9:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pF|pE<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kR)>>18))<<32
	goto j
ka:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wU&-266354561|pF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kR)>>11))<<32
	goto j
kb:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wW&-266354561|wX<<7) | base.I64_extend_i32_u(int32(uint32(kR)>>4))<<32
	goto j
c5:
	if kS != 0 {
		w4 = kS
		goto c9
	}
	kT = h + 280
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2865(m, ae, d5, kT, 4)
	a = m.M
	b = m.StepsLeft
	IN = m.G1
	if IN == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = kT
		t = W
		u = ca
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 23
		goto a
	}
	goto c8
da:
	IP = *(*int32)(unsafe.Add(a, _consts[58]))
	kU = base.B2i32(IP == 0)
	goto db
dc:
	if kU != 0 {
		w9 = kU
		h5 = ca
		goto di
	}
	IR = *(*int32)(unsafe.Add(a, _consts[59]))
	kV = IR
	goto dd
de:
	m.StepsLeft = b - 1
	IT = m.T0[kV].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	IU = m.G1
	if IU == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = kV
		t = W
		u = ca
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 24
		goto a
	}
	pG = IT
	goto df
dg:
	IW = 18697960
	w5 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = w5 - pG
	IX = 18697996
	IY = *(*int32)(unsafe.Add(a, _consts[61]))
	w6 = IY - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = w6
	w7 = w6
	w8 = w5
	goto dh
dj:
	I0 = *(*int32)(unsafe.Add(a, _consts[62]))
	fB = I0
	goto dk
dl:
	m.StepsLeft = b - 1
	m.T0[fB].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	I2 = m.G1
	if I2 == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = fB
		t = W
		u = h5
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 25
		goto a
	}
	goto dm
dn:
	El = ev + 1
	xa = *(*int32)(unsafe.Add(a, uint32(i)))
	xb = base.B2i32(xa == 0)
	if xa == 0 {
		c6 = El
		eb = eS
		kJ = fB
		hX = h5
		wv = xb
		hY = eV
		ec = eW
		ed = ar
		cZ = eX
		ee = eY
		Eh = d5
		ta = ba
		goto cO
	}
	jJ = El
	ik = eS
	il = fB
	im = h5
	in = xb
	io = eV
	ip = bs
	iq = eW
	ir = cY
	is = ar
	it = eX
	iu = eY
	jK = d5
	jL = ba
	goto x
do:
	kW = eS
	goto dp
dq:
	if kW != 0 {
		fn = ev
		fM = kW
		e2 = fC
		e3 = cb
		e4 = fD
		e5 = bs
		e6 = fE
		e7 = eZ
		fo = d5
		goto u
	}
	Em = ba << 37
	bB = Em + ev
	pH = base.B2i32(uint32(fC) <= uint32(bt))
	c7 = Em
	goto dr
ds:
	if pH == 0 {
		goto kc
	}
kd:
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	xc = *(*int32)(unsafe.Add(a, uint32(ae)))
	I8 = *(*int32)(unsafe.Add(a, uint32(xc)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+200)) = I8
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = bB
	h6 = h + 192
	h7 = xc
	goto dt
kc:
	I7 = base.B2i32(3 < uint32(bt))
	if 3 < uint32(bt) {
		xd = I7
		fF = fC
		goto dw
	}
	goto kd
du:
	m.StepsLeft = b - 1
	Fn2841(m, h7, 16980841, h6)
	a = m.M
	b = m.StepsLeft
	Ja = m.G1
	if Ja == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = h6
		r = V
		s = h7
		t = W
		u = cb
		v = al
		w = fD
		x = d
		y = f
		z = bs
		A = bt
		B = cH
		C = e
		D = ar
		E = fE
		F = eZ
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 26
		goto a
	}
	goto dv
dx:
	xe = 0
	pI = xe
	kX = base.B2i32(uint32(cb) <= uint32(fF))
	pJ = xe
	cl = bt - 4
	goto dy
dz:
	if kX != 0 {
		e1 = pI
		p6 = fF
		p7 = cb
		fJ = kX
		c0 = pJ
		lb = eZ
		g3 = c7
		goto V
	}
	cz = fF + ar
	pK = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	pL = pK & 255
	if 0 <= pK {
		h9 = pL
		k1 = pK
		k2 = 1
		goto F
	}
	pM = int32(*(*int8)(unsafe.Add(a, uint32(cz)+1)))
	xf = pM & 255
	if 0 <= pM {
		goto ke
	}
	kY = int32(*(*int8)(unsafe.Add(a, uint32(cz)+2)))
	if 0 <= kY {
		goto kf
	}
	dp = h + 280
	pN = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	if 0 <= pN {
		goto kg
	}
	xg = 255
	xh = pN & xg
	xi = int32(*(*int8)(unsafe.Add(a, uint32(cz)+1)))
	pO = xi & xg
	if 0 <= xi {
		goto kh
	}
	xj = int32(*(*int8)(unsafe.Add(a, uint32(cz)+2)))
	h8 = (xj&127 | xh<<14) & 2080895
	if 0 <= xj {
		goto ki
	}
	xk = int32(*(*int8)(unsafe.Add(a, uint32(cz)+3)))
	kZ = (pO<<14 | xk&127) & 2080895
	if 0 <= xk {
		goto kj
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	pP = xl | h8<<14
	xm = base.I32_extend8_s(xl)
	if 0 <= xm {
		goto kk
	}
	xn = int32(*(*int8)(unsafe.Add(a, uint32(cz)+5)))
	pQ = xn&255 | kZ<<14
	k0 = kZ | h8<<7
	if 0 <= xn {
		goto kl
	}
	xo = int32(*(*int8)(unsafe.Add(a, uint32(cz)+6)))
	xp = xo&255 | pP<<14
	if 0 <= xo {
		goto km
	}
	xr = int32(*(*int8)(unsafe.Add(a, uint32(cz)+7)))
	xs = xr&255 | pQ<<14
	xt = xp & 2080895
	if 0 <= xr {
		goto kn
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	xu = 15
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xs<<8&532709120|(Je|xt<<(uint(xu)%32))) | base.I64_extend_i32_u(int32(uint32(xm)>>3)&xu|k0<<4)<<32
	dq = 9
k:
	Jf = *(*int32)(unsafe.Add(a, uint32(h)+280))
	h9 = Jf & 2147483647
	k1 = kY
	k2 = dq
F:
	pR = h9
	fG = base.B2i32(uint32(bt) <= uint32(h9))
	ef = k1
	cI = k2
	goto dA
ke:
	h9 = xf | pL<<7&16256
	k1 = pM
	k2 = 2
	goto F
kf:
	h9 = kY | (pL<<14&2080768 | xf<<7&16256)
	k1 = kY
	k2 = 3
	goto F
kg:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pN) & 255
	dq = 1
	goto k
kh:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xh<<7&16256 | pO)
	dq = 2
	goto k
ki:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(h8 | pO<<7&16256)
	dq = 3
	goto k
kj:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(kZ | h8<<7)
	dq = 4
	goto k
kk:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pP|kZ<<7) | base.I64_extend_i32_u(int32(uint32(h8)>>18))<<32
	dq = 5
	goto k
kl:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pQ|pP<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k0)>>18))<<32
	dq = 6
	goto k
km:
	xq = 7
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xp&-266354561|pQ<<(uint(xq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k0)>>11))<<32
	dq = xq
	goto k
kn:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xs&-266354561|xt<<7) | base.I64_extend_i32_u(int32(uint32(k0)>>4))<<32
	dq = 8
	goto k
dB:
	if fG != 0 {
		e0 = pR
		eg = fF
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	xv = *(*int32)(unsafe.Add(a, uint32(ae)))
	Jh = *(*int32)(unsafe.Add(a, uint32(xv)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = Jh
	*(*int64)(unsafe.Add(a, uint32(h)+208)) = bB
	ia = h + 208
	ib = xv
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn2841(m, ib, 16980841, ia)
	a = m.M
	b = m.StepsLeft
	Jj = m.G1
	if Jj == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = ia
		r = V
		s = ib
		t = W
		u = cb
		v = al
		w = fG
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 27
		goto a
	}
	goto dE
dG:
	Jm = *(*int32)(unsafe.Add(a, uint32(i)))
	if Jm != 0 {
		fn = bB
		fM = e0
		e2 = eg
		e3 = cb
		e4 = fG
		e5 = ef
		e6 = cl
		e7 = cI
		fo = c7
		goto u
	}
	Jn = *(*int32)(unsafe.Add(a, _consts[63]))
	ic = Jn
	goto dH
dI:
	xw = Jo
	goto dJ
dK:
	Jp = m.G1
	if base.B2i32(Jp == 0)|base.B2i32(k == 28) != 0 {
		goto ko
	}
	k3 = ic
kp:
	Js = m.G1
	if k3 != 0 {
		goto kq
	}
	xx = 1
kr:
	if xx == 0 {
		pS = cb
		pT = k3
		pU = ef
		tc = c7
		goto dT
	}
	k4 = k3
	goto dL
ko:
	m.StepsLeft = b - 1
	Jq = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	Jr = m.G1
	if Jr == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = e0
		r = V
		s = eg
		t = W
		u = cb
		v = al
		w = ic
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 28
		goto a
	}
	k3 = Jq
	goto kp
kq:
	xx = Js
	goto kr
dM:
	xy = cb - eg + 2
	k5 = xy
	jI = base.I64_extend_i32_s(xy)
	goto dN
dO:
	m.StepsLeft = b - 1
	Jv = Fn1662(m, jI)
	a = m.M
	b = m.StepsLeft
	Jw = m.G1
	if Jw == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = e0
		r = V
		s = eg
		t = W
		u = k5
		v = al
		w = k4
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = jI
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 29
		goto a
	}
	k6 = Jv
	goto dP
dQ:
	xz = Jx
	goto dR
dU:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	fn = bB
	fM = e0
	e2 = eg
	e3 = pS
	e4 = pT
	e5 = pU
	e6 = cl
	e7 = cI
	fo = tc
	goto u
dV:
	if k7 != 0 {
		goto ks
	}
kt:
	id = eg + cI
	fH = e0 - cl
	if uint32(fH) <= 127 {
		goto ku
	}
	if uint32(fH) <= 16383 {
		goto kv
	}
	c8 = base.I64_extend_i32_s(fH)
	if uint64(c8) <= 72057594037927935 {
		goto kw
	}
	*(*uint8)(unsafe.Add(a, uint32(bg)+8)) = uint8(c8)
	p3 = base.I32_wrap_i64(c8)
	eh = 128
	JL = int32(uint32(p3)>>8) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+7)) = uint8(JL)
	JM = int32(uint32(p3)>>15) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+6)) = uint8(JM)
	JN = int32(uint32(p3)>>22) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+5)) = uint8(JN)
	JO = base.I32_wrap_i64(int64(uint64(c8)>>29)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+4)) = uint8(JO)
	JP = base.I32_wrap_i64(int64(uint64(c8)>>36)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+3)) = uint8(JP)
	JQ = base.I32_wrap_i64(int64(uint64(c8)>>43)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+2)) = uint8(JQ)
	JR = base.I32_wrap_i64(int64(uint64(c8)>>50)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+1)) = uint8(JR)
	JS = base.I32_wrap_i64(int64(uint64(c8)>>57)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(JS)
	xK = 9
kx:
	n4 = c8
	ih = xK
ad:
	p4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if p4 <= id {
		e1 = ih
		p6 = id
		p7 = p4
		fJ = pV
		c0 = bg
		lb = cI
		g3 = n4
		goto V
	}
	p5 = p4 - id
	if p5 != 0 {
		goto ky
	}
	xM = cI
kz:
	xN = ih - id
	JT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	xO = xN + JT
	xP = xN
	xQ = p5
	xR = xM
	Eo = n4
	goto dW
ks:
	base.MemoryFill(m, bg, int32(0), k7)
	goto kt
ku:
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fH)
	n4 = n3
	ih = 1
	goto ad
kv:
	JA = fH & 127
	*(*uint8)(unsafe.Add(a, uint32(bg)+1)) = uint8(JA)
	JB = int32(uint32(fH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(JB)
	n4 = n3
	ih = 2
	goto ad
kw:
	JC = m.G0
	ie = JC - 16
	td = c8
	ig = 1
	pW = ie + 3
	k8 = 0
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JD = base.I32_wrap_i64(td) | 128
	*(*uint8)(unsafe.Add(a, uint32(k8+(ie+6)))) = uint8(JD)
	pX = 1
	pY = k8 + pX
	En = int64(uint64(td) >> 7)
	if En != 0 {
		td = En
		ig = ig + pX
		pW = pW + pX
		k8 = pY
		goto kA
	}
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+6)))
	JF = JE & 127
	*(*uint8)(unsafe.Add(a, uint32(ie)+6)) = uint8(JF)
	xA = ig & 3
	xB = 0
	if 4 <= uint32(ig) {
		goto kB
	}
	xG = k8
	xH = xB
kC:
	p0 = bg + xH
	p1 = ie + 6 + xG
	xI = xA
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(p1))))
	*(*uint8)(unsafe.Add(a, uint32(p0))) = uint8(JK)
	p2 = 1
	xJ = xI - p2
	if xJ != 0 {
		p0 = p0 + p2
		p1 = p1 - p2
		xI = xJ
		goto kD
	}
kE:
	xK = pY
	goto kx
kB:
	fI = pW
	pZ = xB
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = bg + pZ
	xC = 3
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xC))))
	*(*uint8)(unsafe.Add(a, uint32(k9))) = uint8(JG)
	xD = 1
	xE = 2
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xE))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xD))) = uint8(JH)
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xD))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xE))) = uint8(JI)
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xC))) = uint8(JJ)
	xF = 4
	la = pZ + xF
	if ig&-4 != la {
		fI = fI - xF
		pZ = la
		goto kF
	}
	if xA == 0 {
		goto kE
	}
	xG = la ^ -1 + pY
	xH = la
	goto kC
ky:
	xL = ih + bg
	base.MemoryCopy(m, xL, id+ar, p5)
	xM = xL
	goto kz
dX:
	JV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fK = JV - cl
	xS = fK - 4
	if xS != 0 {
		goto kG
	}
	xU = lb
kH:
	xV = 8
	JW = fK<<(uint(xV)%32) | int32(uint32(fK&65280)>>(uint(xV)%32))
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(JW)
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if JX|JY != 0 {
		goto kI
	}
kJ:
	xW = 0
	xX = base.B2i32(e1 <= xW)
	if xX == xW {
		goto kK
	}
	x2 = fK
	x3 = xX
kL:
	lc = base.B2i32(c0 == 0)
	fL = x2
	ii = x3
	ij = xU
	goto dY
kG:
	xT = ar + 4
	base.MemoryCopy(m, xT, bt+ar, xS)
	xU = xT
	goto kH
kI:
	JZ = 1024
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(JZ)
	goto kJ
kK:
	xY = 0
	xZ = base.B2i32(e1 == xY)
	if xZ == xY {
		goto kM
	}
	x1 = xZ
kN:
	x2 = e1 + fK
	x3 = x1
	goto kL
kM:
	x0 = fK + ar
	base.MemoryCopy(m, x0, c0, e1)
	x1 = x0
	goto kN
dZ:
	if lc != 0 {
		qa = lc
		qb = ii
		goto ec
	}
	J1 = *(*int32)(unsafe.Add(a, _consts[58]))
	ld = base.B2i32(J1 == 0)
	goto d0
d1:
	if ld != 0 {
		x6 = ld
		p9 = ii
		goto d7
	}
	J3 = *(*int32)(unsafe.Add(a, _consts[59]))
	le = J3
	goto d2
d3:
	m.StepsLeft = b - 1
	J5 = m.T0[le].(func(*base.Module, int32) int32)(m, c0)
	a = m.M
	b = m.StepsLeft
	J6 = m.G1
	if J6 == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = le
		r = V
		s = fL
		t = W
		u = ii
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 30
		goto a
	}
	p8 = J5
	goto d4
d5:
	J8 = 18697960
	J9 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = J9 - p8
	Ka = 18697996
	Kb = *(*int32)(unsafe.Add(a, _consts[61]))
	x4 = Kb - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = x4
	x5 = x4
	goto d6
d8:
	Kd = *(*int32)(unsafe.Add(a, _consts[62]))
	lf = Kd
	goto d9
ea:
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, c0)
	a = m.M
	b = m.StepsLeft
	Kf = m.G1
	if Kf == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = lf
		r = V
		s = fL
		t = W
		u = p9
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 31
		goto a
	}
	goto eb
ed:
	m.StepsLeft = b - 1
	Fn2865(m, ae, bB, ar, fL)
	a = m.M
	b = m.StepsLeft
	Kh = m.G1
	if Kh == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = qa
		r = V
		s = fL
		t = W
		u = qb
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 32
		goto a
	}
	goto ee
ef:
	x7 = *(*int32)(unsafe.Add(a, _consts[58]))
	x8 = base.B2i32(x7 == 0)
	if x7 == 0 {
		n5 = fn
		qm = x8
		lh = e2
		li = e3
		lj = e4
		lk = e5
		ll = bt
		lm = cH
		ln = ar
		lo = e6
		lp = e7
		n6 = fo
		goto W
	}
	x9 = x8
	goto eg
ei:
	Kk = *(*int32)(unsafe.Add(a, _consts[59]))
	lg = Kk
	goto ej
ek:
	m.StepsLeft = b - 1
	Km = m.T0[lg].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	Kn = m.G1
	if Kn == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = te
		q = lg
		r = V
		s = qc
		t = W
		u = qd
		v = al
		w = qe
		x = d
		y = f
		z = qf
		A = qg
		B = qh
		C = e
		D = qi
		E = qj
		F = qk
		G = j
		H = g
		K = tf
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 33
		goto a
	}
	ql = Km
	goto el
em:
	Kp = 18697960
	Kq = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Kq - ql
	Kr = 18697996
	Ks = *(*int32)(unsafe.Add(a, _consts[61]))
	yb = Ks - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = yb
	yc = yb
	goto en
eo:
	Ku = *(*int32)(unsafe.Add(a, _consts[62]))
	lq = Ku
	goto ep
eq:
	m.StepsLeft = b - 1
	m.T0[lq].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = n5
		q = lq
		r = V
		s = lh
		t = W
		u = li
		v = al
		w = lj
		x = d
		y = f
		z = lk
		A = ll
		B = lm
		C = e
		D = ln
		E = lo
		F = lp
		G = j
		H = g
		K = n6
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 34
		goto a
	}
	goto er
es:
	yd = in
	goto et
ev:
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	qo = Kz
	goto ew
ex:
	if qo == 0 {
		goto kO
	}
	qz = iv
	yD = iw
	yE = ix
	yF = fN
	yG = iy
	yH = qn
kP:
	cc = c + W
	cg = *(*int64)(unsafe.Add(a, uint32(h)+328))
	if uint64(cg) <= 127 {
		goto kQ
	}
	if uint64(cg) <= 16383 {
		goto kR
	}
	if uint64(cg) <= 72057594037927935 {
		goto kS
	}
	*(*uint8)(unsafe.Add(a, uint32(cc)+8)) = uint8(cg)
	qI = base.I32_wrap_i64(cg)
	ei = 128
	KT = int32(uint32(qI)>>8) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+7)) = uint8(KT)
	KU = int32(uint32(qI)>>15) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+6)) = uint8(KU)
	KV = int32(uint32(qI)>>22) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+5)) = uint8(KV)
	KW = base.I32_wrap_i64(int64(uint64(cg)>>29)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+4)) = uint8(KW)
	KX = base.I32_wrap_i64(int64(uint64(cg)>>36)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+3)) = uint8(KX)
	KY = base.I32_wrap_i64(int64(uint64(cg)>>43)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+2)) = uint8(KY)
	KZ = base.I32_wrap_i64(int64(uint64(cg)>>50)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+1)) = uint8(KZ)
	K0 = base.I32_wrap_i64(int64(uint64(cg)>>57)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(K0)
	yS = 9
kT:
	qJ = qz
	qK = yS
ae:
	qL = qK + W
	yT = qL + c
	yU = 1
	*(*uint8)(unsafe.Add(a, uint32(yT))) = uint8(base.B2i32(V != yU))
	cr = ae
	cQ = ax
	bF = cg
	dZ = yT
	bk = qL + yU
	bv = 0
	c4 = qL
	b2 = qJ
	bn = cJ
	a3 = af
	a4 = yD
	a5 = yE
	a6 = yF
	a7 = yG
	a8 = yH
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
af:
	yW = 0
	if cJ == f {
		goto kU
	}
	c1 = c + cJ
	du = h + 280
	qN = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	if 0 <= qN {
		goto kV
	}
	yX = 255
	yY = qN & yX
	yZ = int32(*(*int8)(unsafe.Add(a, uint32(c1)+1)))
	qO = yZ & yX
	if 0 <= yZ {
		goto kW
	}
	y0 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+2)))
	iE = (y0&127 | yY<<14) & 2080895
	if 0 <= y0 {
		goto kX
	}
	y1 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+3)))
	lA = (qO<<14 | y1&127) & 2080895
	if 0 <= y1 {
		goto kY
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+4)))
	qP = y2 | iE<<14
	y3 = base.I32_extend8_s(y2)
	if 0 <= y3 {
		goto kZ
	}
	y4 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+5)))
	qQ = y4&255 | lA<<14
	lB = lA | iE<<7
	if 0 <= y4 {
		goto k0
	}
	y5 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+6)))
	y6 = y5&255 | qP<<14
	if 0 <= y5 {
		goto k1
	}
	y8 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+7)))
	y9 = y8&255 | qQ<<14
	za = y6 & 2080895
	if 0 <= y8 {
		goto k2
	}
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	zb = 15
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y9<<8&532709120|(K1|za<<(uint(zb)%32))) | base.I64_extend_i32_u(int32(uint32(y3)>>3)&zb|lB<<4)<<32
	dv = 9
l:
	zc = dv + cJ
	fT = c1
	fU = base.B2i32(zc <= f)
	fV = yW
	fW = fO
	fX = zc
	fY = fP
	fZ = fQ
	f0 = dt
	f1 = fR
	f2 = iz
	goto ey
ag:
	if dt != 0 {
		e8 = ae
		ej = ax
		iF = qM
		zf = V
		iG = qx
		iH = fO
		ag = cJ
		zg = fP
		iI = fQ
		iJ = dt
		iK = fR
		ao = iz
		goto eH
	}
	yV = qM
	goto af
kO:
	iz = base.B2i32(cJ == f)
	if cJ == f {
		fO = iv
		fP = iw
		fQ = ix
		dt = fN
		fR = iy
		goto ah
	}
	if ax <= 0 {
		fO = iv
		fP = iw
		fQ = ix
		dt = fN
		fR = iy
		goto ah
	}
	yg = 0
	qp = yg
	yh = yg
	yi = fN
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = qp + d
	qq = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	qr = qq & 255
	if 0 <= qq {
		lt = 1
		lu = qr
		lv = qq
		goto G
	}
	yj = int32(*(*int8)(unsafe.Add(a, uint32(cm)+1)))
	iA = yj & 255
	if 0 <= yj {
		goto k4
	}
	yk = int32(*(*int8)(unsafe.Add(a, uint32(cm)+2)))
	if 0 <= yk {
		goto k5
	}
	dr = h + 280
	qs = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	if 0 <= qs {
		goto k6
	}
	yl = 255
	ym = qs & yl
	yn = int32(*(*int8)(unsafe.Add(a, uint32(cm)+1)))
	qt = yn & yl
	if 0 <= yn {
		goto k7
	}
	yo = int32(*(*int8)(unsafe.Add(a, uint32(cm)+2)))
	iB = (yo&127 | ym<<14) & 2080895
	if 0 <= yo {
		goto k8
	}
	yp = int32(*(*int8)(unsafe.Add(a, uint32(cm)+3)))
	lr = (qt<<14 | yp&127) & 2080895
	if 0 <= yp {
		goto k9
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	qu = yq | iB<<14
	yr = base.I32_extend8_s(yq)
	if 0 <= yr {
		goto la
	}
	ys = int32(*(*int8)(unsafe.Add(a, uint32(cm)+5)))
	qv = ys&255 | lr<<14
	ls = lr | iB<<7
	if 0 <= ys {
		goto lb
	}
	yt = int32(*(*int8)(unsafe.Add(a, uint32(cm)+6)))
	yu = yt&255 | qu<<14
	if 0 <= yt {
		goto lc
	}
	yw = int32(*(*int8)(unsafe.Add(a, uint32(cm)+7)))
	yx = yw&255 | qv<<14
	yy = yu & 2080895
	if 0 <= yw {
		goto ld
	}
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	yz = 15
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yx<<8&532709120|(KB|yy<<(uint(yz)%32))) | base.I64_extend_i32_u(int32(uint32(yr)>>3)&yz|ls<<4)<<32
	ds = 9
m:
	KC = *(*int32)(unsafe.Add(a, uint32(h)+280))
	lt = ds
	lu = KC & 2147483647
	lv = iA
G:
	lw = lu + yh
	KD = base.B2i32(lw == cJ)
	if lw == cJ {
		goto le
	}
	qw = yi
lf:
	yA = lt + qp
	if yA < ax {
		qp = yA
		yh = lw
		yi = qw
		goto k3
	}
	fO = KD
	fP = cm
	fQ = lw
	dt = qw
	fR = lv
ah:
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	qx = KE << 8
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	KF = base.B2i32(W != qx|yB)
	if W != qx|yB {
		qM = KF
		goto ag
	}
	if iz == 0 {
		goto lg
	}
lh:
	qy = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(qy)
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	KH = base.B2i32(yC == qy)
	if yC == qy {
		qM = KH
		goto ag
	}
	qz = fO
	yD = fP
	yE = fQ
	yF = dt
	yG = fR
	yH = iz
	goto kP
k4:
	lt = 2
	lu = iA | qr<<7&16256
	lv = iA
	goto G
k5:
	lt = 3
	lu = qr<<14&2080768 | iA<<7&16256 | yk
	lv = iA
	goto G
k6:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qs) & 255
	ds = 1
	goto m
k7:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(ym<<7&16256 | qt)
	ds = 2
	goto m
k8:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(iB | qt<<7&16256)
	ds = 3
	goto m
k9:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(lr | iB<<7)
	ds = 4
	goto m
la:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qu|lr<<7) | base.I64_extend_i32_u(int32(uint32(iB)>>18))<<32
	ds = 5
	goto m
lb:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qv|qu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ls)>>18))<<32
	ds = 6
	goto m
lc:
	yv = 7
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yu&-266354561|qv<<(uint(yv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ls)>>11))<<32
	ds = yv
	goto m
ld:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yx&-266354561|yy<<7) | base.I64_extend_i32_u(int32(uint32(ls)>>4))<<32
	ds = 8
	goto m
le:
	qw = 1
	goto lf
lg:
	KG = base.B2i32(dt == 0)
	if dt == 0 {
		yV = KG
		goto af
	}
	goto lh
kQ:
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(cg)
	qJ = qz
	qK = 1
	goto ae
kR:
	qA = base.I32_wrap_i64(cg)
	KI = qA & 127
	*(*uint8)(unsafe.Add(a, uint32(cc)+1)) = uint8(KI)
	KJ = int32(uint32(qA)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(KJ)
	qJ = qA
	qK = 2
	goto ae
kS:
	KK = m.G0
	iC = KK - 16
	tg = cg
	iD = 1
	qB = iC + 3
	lx = 0
li:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = base.I32_wrap_i64(tg) | 128
	*(*uint8)(unsafe.Add(a, uint32(lx+(iC+6)))) = uint8(KL)
	qC = 1
	qD = lx + qC
	Ep = int64(uint64(tg) >> 7)
	if Ep != 0 {
		tg = Ep
		iD = iD + qC
		qB = qB + qC
		lx = qD
		goto li
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+6)))
	KN = KM & 127
	*(*uint8)(unsafe.Add(a, uint32(iC)+6)) = uint8(KN)
	yI = iD & 3
	yJ = 0
	if 4 <= uint32(iD) {
		goto lj
	}
	yO = lx
	yP = yJ
lk:
	qF = cc + yP
	qG = iC + 6 + yO
	yQ = yI
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(qG))))
	*(*uint8)(unsafe.Add(a, uint32(qF))) = uint8(KS)
	qH = 1
	yR = yQ - qH
	if yR != 0 {
		qF = qF + qH
		qG = qG - qH
		yQ = yR
		goto ll
	}
lm:
	yS = qD
	goto kT
lj:
	fS = qB
	qE = yJ
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = cc + qE
	yK = 3
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yK))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(KO)
	yL = 1
	yM = 2
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yM))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yL))) = uint8(KP)
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yL))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yM))) = uint8(KQ)
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yK))) = uint8(KR)
	yN = 4
	lz = qE + yN
	if iD&-4 != lz {
		fS = fS - yN
		qE = lz
		goto ln
	}
	if yI == 0 {
		goto lm
	}
	yO = lz ^ -1 + qD
	yP = lz
	goto lk
kU:
	cr = ae
	cQ = ax
	bF = cs
	dZ = yV
	bk = W
	bv = yW
	c4 = W
	b2 = fO
	bn = f
	a3 = af
	a4 = fP
	a5 = fQ
	a6 = dt
	a7 = fR
	a8 = iz
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
kV:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qN) & 255
	dv = 1
	goto l
kW:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(yY<<7&16256 | qO)
	dv = 2
	goto l
kX:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(iE | qO<<7&16256)
	dv = 3
	goto l
kY:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(lA | iE<<7)
	dv = 4
	goto l
kZ:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qP|lA<<7) | base.I64_extend_i32_u(int32(uint32(iE)>>18))<<32
	dv = 5
	goto l
k0:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qQ|qP<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lB)>>18))<<32
	dv = 6
	goto l
k1:
	y7 = 7
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y6&-266354561|qQ<<(uint(y7)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lB)>>11))<<32
	dv = y7
	goto l
k2:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y9&-266354561|za<<7) | base.I64_extend_i32_u(int32(uint32(lB)>>4))<<32
	dv = 8
	goto l
ez:
	if fU != 0 {
		qR = ae
		qS = ax
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	zd = *(*int32)(unsafe.Add(a, uint32(ae)))
	K3 = *(*int32)(unsafe.Add(a, uint32(zd)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = K3
	f3 = zd
	f4 = h - -64
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn2841(m, f3, 16980810, f4)
	a = m.M
	b = m.StepsLeft
	K5 = m.G1
	if K5 == 1 {
		l = f3
		n = f4
		o = i
		p = c
		J = cs
		q = fT
		r = fU
		s = fV
		t = W
		u = fW
		v = fX
		w = af
		x = d
		y = f
		z = fY
		A = fZ
		B = f0
		C = e
		D = f1
		E = f2
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 35
		goto a
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn1664(m, d)
	a = m.M
	b = m.StepsLeft
	K7 = m.G1
	if K7 == 1 {
		l = f3
		n = f4
		o = i
		p = c
		J = cs
		q = fT
		r = fU
		s = fV
		t = W
		u = fW
		v = fX
		w = af
		x = d
		y = f
		z = fY
		A = fZ
		B = f0
		C = e
		D = f1
		E = f2
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 36
		goto a
	}
	goto eE
eG:
	lC = c + W
	Eq = *(*int64)(unsafe.Add(a, uint32(h)+280))
	UJ = *(*int64)(unsafe.Add(a, uint32(h)+328))
	g4 = Eq + UJ
	if uint64(g4) <= 127 {
		goto lo
	}
	if uint64(g4) <= 16383 {
		goto lp
	}
	m.StepsLeft = b - 1
	Lc = Fn2073(m, lC, g4)
	a = m.M
	b = m.StepsLeft
	qT = Lc
ai:
	cr = qR
	cQ = qS
	bF = g4
	dZ = fT
	bk = qT + W
	bv = fV
	c4 = W
	b2 = fW
	bn = fX
	a3 = af
	a4 = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = ad
	bG = bC
	bH = Eq
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
lo:
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(g4)
	qT = 1
	goto ai
lp:
	ze = base.I32_wrap_i64(g4)
	La = ze & 127
	*(*uint8)(unsafe.Add(a, uint32(lC)+1)) = uint8(La)
	Lb = int32(uint32(ze)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(Lb)
	qT = 2
	goto ai
eI:
	zh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(e)+40))
	lD = base.B2i32(zh != Le)
	ai = zh
	goto eJ
eK:
	if lD != 0 {
		aq = e8
		bm = ej
		ol = cs
		mO = iF
		r1 = lD
		r2 = iG
		ge = W
		mP = iH
		bZ = iI
		b0 = iJ
		cd = iK
		om = bC
		on = U
		oo = bD
		bo = R
		bp = S
		bq = T
		goto Z
	}
	zi = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Lg = base.B2i32(W != zi)
	if W != zi {
		aq = e8
		bm = ej
		ol = cs
		mO = iF
		r1 = Lg
		r2 = iG
		ge = W
		mP = iH
		bZ = iI
		b0 = iJ
		cd = iK
		om = bC
		on = U
		oo = bD
		bo = R
		bp = S
		bq = T
		goto Z
	}
	lE = base.B2i32(ej <= 0)
	goto eL
eM:
	if lE != 0 {
		lK = iF
		lL = lE
		lM = iG
		lN = iH
		lO = iI
		lP = iJ
		lQ = iK
		goto H
	}
	qU = 0
	qV = qU
	lF = qU
	qW = qU
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = lF + d
	qX = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	qY = qX & 255
	if 0 <= qX {
		lI = qY
		iN = 1
		e9 = qX
		goto I
	}
	zj = int32(*(*int8)(unsafe.Add(a, uint32(bx)+1)))
	iL = zj & 255
	if 0 <= zj {
		goto lr
	}
	zk = int32(*(*int8)(unsafe.Add(a, uint32(bx)+2)))
	if 0 <= zk {
		goto ls
	}
	dw = h + 280
	qZ = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	if 0 <= qZ {
		goto lt
	}
	zl = 255
	zm = qZ & zl
	zn = int32(*(*int8)(unsafe.Add(a, uint32(bx)+1)))
	q0 = zn & zl
	if 0 <= zn {
		goto lu
	}
	zo = int32(*(*int8)(unsafe.Add(a, uint32(bx)+2)))
	iM = (zo&127 | zm<<14) & 2080895
	if 0 <= zo {
		goto lv
	}
	zp = int32(*(*int8)(unsafe.Add(a, uint32(bx)+3)))
	lG = (q0<<14 | zp&127) & 2080895
	if 0 <= zp {
		goto lw
	}
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	q1 = zq | iM<<14
	zr = base.I32_extend8_s(zq)
	if 0 <= zr {
		goto lx
	}
	zs = int32(*(*int8)(unsafe.Add(a, uint32(bx)+5)))
	q2 = zs&255 | lG<<14
	lH = lG | iM<<7
	if 0 <= zs {
		goto ly
	}
	zt = int32(*(*int8)(unsafe.Add(a, uint32(bx)+6)))
	zu = zt&255 | q1<<14
	if 0 <= zt {
		goto lz
	}
	zw = int32(*(*int8)(unsafe.Add(a, uint32(bx)+7)))
	zx = zw&255 | q2<<14
	zy = zu & 2080895
	if 0 <= zw {
		goto lA
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	zz = 15
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zx<<8&532709120|(Li|zy<<(uint(zz)%32))) | base.I64_extend_i32_u(int32(uint32(zr)>>3)&zz|lH<<4)<<32
	dx = 9
n:
	Lj = *(*int32)(unsafe.Add(a, uint32(h)+280))
	lI = Lj & 2147483647
	iN = dx
	e9 = iL
I:
	q3 = qV + lI
	if uint32(W) < uint32(q3) {
		goto lB
	}
	zA = qW + 1
	lJ = lF + iN
	Lk = base.B2i32(lJ < ej)
	if lJ < ej {
		qV = q3
		lF = lJ
		qW = zA
		goto lq
	}
	dy = q3
	iO = lJ
	iP = Lk
	f5 = zA
lC:
	Ll = base.B2i32(W <= dy)
	if W <= dy {
		lK = Ll
		lL = dy
		lM = iO
		lN = iP
		lO = e9
		lP = f5
		lQ = bx
		goto H
	}
	q4 = base.B2i32(dy < 4)
	if dy < 4 {
		lK = q4
		lL = dy
		lM = iO
		lN = iP
		lO = e9
		lP = f5
		lQ = bx
		goto H
	}
	if f5 != 0 {
		bu = e8
		cK = ej
		zC = q4
		az = dy
		q5 = iO
		lR = iP
		bM = e9
		bl = f5
		bN = bx
		goto eS
	}
	lK = q4
	lL = dy
	lM = iO
	lN = iP
	lO = e9
	lP = f5
	lQ = bx
H:
	*(*int32)(unsafe.Add(a, uint32(e8)+44)) = 267
	zB = *(*int32)(unsafe.Add(a, uint32(e8)))
	Lm = *(*int32)(unsafe.Add(a, uint32(zB)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = Lm
	f6 = zB
	f7 = h + 112
	iQ = lK
	iR = lL
	iS = lM
	iT = lN
	iU = lO
	iV = lP
	iW = lQ
	goto eN
lr:
	lI = iL | qY<<7&16256
	iN = 2
	e9 = iL
	goto I
ls:
	lI = zk | (qY<<14&2080768 | iL<<7&16256)
	iN = 3
	e9 = iL
	goto I
lt:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(qZ) & 255
	dx = 1
	goto n
lu:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zm<<7&16256 | q0)
	dx = 2
	goto n
lv:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(iM | q0<<7&16256)
	dx = 3
	goto n
lw:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(lG | iM<<7)
	dx = 4
	goto n
lx:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(q1|lG<<7) | base.I64_extend_i32_u(int32(uint32(iM)>>18))<<32
	dx = 5
	goto n
ly:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(q2|q1<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lH)>>18))<<32
	dx = 6
	goto n
lz:
	zv = 7
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zu&-266354561|q2<<(uint(zv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lH)>>11))<<32
	dx = zv
	goto n
lA:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zx&-266354561|zy<<7) | base.I64_extend_i32_u(int32(uint32(lH)>>4))<<32
	dx = 8
	goto n
lB:
	dy = qV
	iO = lF
	iP = iN
	f5 = qW
	goto lC
eO:
	m.StepsLeft = b - 1
	Fn2841(m, f6, 16980810, f7)
	a = m.M
	b = m.StepsLeft
	Lo = m.G1
	if Lo == 1 {
		l = f6
		n = f7
		o = i
		p = c
		J = cs
		q = iQ
		r = iR
		s = iS
		t = W
		u = iT
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = iU
		B = iV
		C = e
		D = iW
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 37
		goto a
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn1664(m, d)
	a = m.M
	b = m.StepsLeft
	Lq = m.G1
	if Lq == 1 {
		l = f6
		n = f7
		o = i
		p = c
		J = cs
		q = iQ
		r = iR
		s = iS
		t = W
		u = iT
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = iU
		B = iV
		C = e
		D = iW
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 38
		goto a
	}
	goto eR
eT:
	Lt = *(*int32)(unsafe.Add(a, uint32(e)+68))
	lS = base.B2i32(Lt == 0)
	goto eU
eV:
	zD = Lu
	goto eW
eX:
	Lv = m.G1
	if base.B2i32(Lv == 0)|base.B2i32(k == 39) != 0 {
		goto lD
	}
lE:
	goto eY
lD:
	m.StepsLeft = b - 1
	Fn2944(m, bu, g, ai)
	a = m.M
	b = m.StepsLeft
	Lw = m.G1
	if Lw == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = cs
		q = lS
		r = az
		s = q5
		t = W
		u = lR
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 39
		goto a
	}
	goto lE
eZ:
	zE = 0
	zF = base.B2i32(ao == zE)
	if zF == zE {
		goto lF
	}
	dz = c + ag
	dA = h + 304
	q6 = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	if 0 <= q6 {
		goto lG
	}
	zG = 255
	zH = q6 & zG
	zI = int32(*(*int8)(unsafe.Add(a, uint32(dz)+1)))
	q7 = zI & zG
	if 0 <= zI {
		goto lH
	}
	zJ = int32(*(*int8)(unsafe.Add(a, uint32(dz)+2)))
	iX = (zJ&127 | zH<<14) & 2080895
	if 0 <= zJ {
		goto lI
	}
	zK = int32(*(*int8)(unsafe.Add(a, uint32(dz)+3)))
	lT = (q7<<14 | zK&127) & 2080895
	if 0 <= zK {
		goto lJ
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+4)))
	q8 = zL | iX<<14
	zM = base.I32_extend8_s(zL)
	if 0 <= zM {
		goto lK
	}
	zN = int32(*(*int8)(unsafe.Add(a, uint32(dz)+5)))
	q9 = zN&255 | lT<<14
	lU = lT | iX<<7
	if 0 <= zN {
		goto lL
	}
	zO = int32(*(*int8)(unsafe.Add(a, uint32(dz)+6)))
	zP = zO&255 | q8<<14
	if 0 <= zO {
		goto lM
	}
	zR = int32(*(*int8)(unsafe.Add(a, uint32(dz)+7)))
	zS = zR&255 | q9<<14
	zT = zP & 2080895
	if 0 <= zR {
		goto lN
	}
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	zU = 15
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zS<<8&532709120|(Ly|zT<<(uint(zU)%32))) | base.I64_extend_i32_u(int32(uint32(zM)>>3)&zU|lU<<4)<<32
	dB = 9
o:
	zV = dB + ag
	dC = zV + c
	dD = h + 296
	ra = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	if 0 <= ra {
		goto lO
	}
	zW = 255
	zX = ra & zW
	zY = int32(*(*int8)(unsafe.Add(a, uint32(dC)+1)))
	rb = zY & zW
	if 0 <= zY {
		goto lP
	}
	zZ = int32(*(*int8)(unsafe.Add(a, uint32(dC)+2)))
	iY = (zZ&127 | zX<<14) & 2080895
	if 0 <= zZ {
		goto lQ
	}
	z0 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+3)))
	lV = (rb<<14 | z0&127) & 2080895
	if 0 <= z0 {
		goto lR
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+4)))
	rc = z1 | iY<<14
	z2 = base.I32_extend8_s(z1)
	if 0 <= z2 {
		goto lS
	}
	z3 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+5)))
	rd = z3&255 | lV<<14
	lW = lV | iY<<7
	if 0 <= z3 {
		goto lT
	}
	z4 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+6)))
	z5 = z4&255 | rc<<14
	if 0 <= z4 {
		goto lU
	}
	z7 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+7)))
	z8 = z7&255 | rd<<14
	z9 = z5 & 2080895
	if 0 <= z7 {
		goto lV
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+8)))
	Aa = 15
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z8<<8&532709120|(Lz|z9<<(uint(Aa)%32))) | base.I64_extend_i32_u(int32(uint32(z2)>>3)&Aa|lW<<4)<<32
	dE = 9
p:
	Ab = dE + zV
	if bl != 1 {
		goto lW
	}
	Er = 0
	ri = az
lX:
	dI = c + ri
	dJ = h + 312
	rj = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	if 0 <= rj {
		goto lY
	}
	Ar = 255
	As = rj & Ar
	At = int32(*(*int8)(unsafe.Add(a, uint32(dI)+1)))
	rk = At & Ar
	if 0 <= At {
		goto lZ
	}
	Au = int32(*(*int8)(unsafe.Add(a, uint32(dI)+2)))
	i0 = (Au&127 | As<<14) & 2080895
	if 0 <= Au {
		goto l0
	}
	Av = int32(*(*int8)(unsafe.Add(a, uint32(dI)+3)))
	lZ = (rk<<14 | Av&127) & 2080895
	if 0 <= Av {
		goto l1
	}
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	rl = Aw | i0<<14
	Ax = base.I32_extend8_s(Aw)
	if 0 <= Ax {
		goto l2
	}
	Ay = int32(*(*int8)(unsafe.Add(a, uint32(dI)+5)))
	rm = Ay&255 | lZ<<14
	l5 = lZ | i0<<7
	if 0 <= Ay {
		goto l3
	}
	Az = int32(*(*int8)(unsafe.Add(a, uint32(dI)+6)))
	AA = Az&255 | rl<<14
	if 0 <= Az {
		goto l4
	}
	AC = int32(*(*int8)(unsafe.Add(a, uint32(dI)+7)))
	AD = AC&255 | rm<<14
	AE = AA & 2080895
	if 0 <= AC {
		goto l5
	}
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	AF = 15
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AD<<8&532709120|(LB|AE<<(uint(AF)%32))) | base.I64_extend_i32_u(int32(uint32(Ax)>>3)&AF|l5<<4)<<32
	dK = 9
q:
	bE = Er
	rn = base.B2i32(f < Ab)
	i1 = ri
	bh = Ab
	dL = dK
	goto e0
lF:
	cr = bu
	cQ = cK
	bF = cs
	dZ = zF
	bk = az
	bv = az
	c4 = W
	b2 = lR
	bn = f
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
lG:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q6) & 255
	dB = 1
	goto o
lH:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zH<<7&16256 | q7)
	dB = 2
	goto o
lI:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(iX | q7<<7&16256)
	dB = 3
	goto o
lJ:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(lT | iX<<7)
	dB = 4
	goto o
lK:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q8|lT<<7) | base.I64_extend_i32_u(int32(uint32(iX)>>18))<<32
	dB = 5
	goto o
lL:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q9|q8<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lU)>>18))<<32
	dB = 6
	goto o
lM:
	zQ = 7
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zP&-266354561|q9<<(uint(zQ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lU)>>11))<<32
	dB = zQ
	goto o
lN:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zS&-266354561|zT<<7) | base.I64_extend_i32_u(int32(uint32(lU)>>4))<<32
	dB = 8
	goto o
lO:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(ra) & 255
	dE = 1
	goto p
lP:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(zX<<7&16256 | rb)
	dE = 2
	goto p
lQ:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(iY | rb<<7&16256)
	dE = 3
	goto p
lR:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(lV | iY<<7)
	dE = 4
	goto p
lS:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(rc|lV<<7) | base.I64_extend_i32_u(int32(uint32(iY)>>18))<<32
	dE = 5
	goto p
lT:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(rd|rc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lW)>>18))<<32
	dE = 6
	goto p
lU:
	z6 = 7
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z5&-266354561|rd<<(uint(z6)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lW)>>11))<<32
	dE = z6
	goto p
lV:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z8&-266354561|z9<<7) | base.I64_extend_i32_u(int32(uint32(lW)>>4))<<32
	dE = 8
	goto p
lW:
	dF = c + az
	dG = h + 320
	re = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	if 0 <= re {
		goto l6
	}
	Ac = 255
	Ad = re & Ac
	Ae = int32(*(*int8)(unsafe.Add(a, uint32(dF)+1)))
	rf = Ae & Ac
	if 0 <= Ae {
		goto l7
	}
	Af = int32(*(*int8)(unsafe.Add(a, uint32(dF)+2)))
	iZ = (Af&127 | Ad<<14) & 2080895
	if 0 <= Af {
		goto l8
	}
	Ag = int32(*(*int8)(unsafe.Add(a, uint32(dF)+3)))
	lX = (rf<<14 | Ag&127) & 2080895
	if 0 <= Ag {
		goto l9
	}
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+4)))
	rg = Ah | iZ<<14
	Ai = base.I32_extend8_s(Ah)
	if 0 <= Ai {
		goto ma
	}
	Aj = int32(*(*int8)(unsafe.Add(a, uint32(dF)+5)))
	rh = Aj&255 | lX<<14
	lY = lX | iZ<<7
	if 0 <= Aj {
		goto mb
	}
	Ak = int32(*(*int8)(unsafe.Add(a, uint32(dF)+6)))
	Al = Ak&255 | rg<<14
	if 0 <= Ak {
		goto mc
	}
	An = int32(*(*int8)(unsafe.Add(a, uint32(dF)+7)))
	Ao = An&255 | rh<<14
	Ap = Al & 2080895
	if 0 <= An {
		goto md
	}
	LA = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+8)))
	Aq = 15
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ao<<8&532709120|(LA|Ap<<(uint(Aq)%32))) | base.I64_extend_i32_u(int32(uint32(Ai)>>3)&Aq|lY<<4)<<32
	dH = 9
r:
	UK = *(*int64)(unsafe.Add(a, uint32(h)+320))
	Er = UK
	ri = dH + az
	goto lX
l6:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(re) & 255
	dH = 1
	goto r
l7:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ad<<7&16256 | rf)
	dH = 2
	goto r
l8:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(iZ | rf<<7&16256)
	dH = 3
	goto r
l9:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(lX | iZ<<7)
	dH = 4
	goto r
ma:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(rg|lX<<7) | base.I64_extend_i32_u(int32(uint32(iZ)>>18))<<32
	dH = 5
	goto r
mb:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(rh|rg<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lY)>>18))<<32
	dH = 6
	goto r
mc:
	Am = 7
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Al&-266354561|rh<<(uint(Am)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lY)>>11))<<32
	dH = Am
	goto r
md:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ao&-266354561|Ap<<7) | base.I64_extend_i32_u(int32(uint32(lY)>>4))<<32
	dH = 8
	goto r
lY:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rj) & 255
	dK = 1
	goto q
lZ:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(As<<7&16256 | rk)
	dK = 2
	goto q
l0:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(i0 | rk<<7&16256)
	dK = 3
	goto q
l1:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(lZ | i0<<7)
	dK = 4
	goto q
l2:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rl|lZ<<7) | base.I64_extend_i32_u(int32(uint32(i0)>>18))<<32
	dK = 5
	goto q
l3:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rm|rl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l5)>>18))<<32
	dK = 6
	goto q
l4:
	AB = 7
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AA&-266354561|rm<<(uint(AB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(l5)>>11))<<32
	dK = AB
	goto q
l5:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AD&-266354561|AE<<7) | base.I64_extend_i32_u(int32(uint32(l5)>>4))<<32
	dK = 8
	goto q
e1:
	if rn != 0 {
		n9 = bC
		oa = bD
		ob = R
		oc = S
		od = T
		goto J
	}
	Es = base.I64_extend_i32_u(f - bh)
	g5 = *(*int64)(unsafe.Add(a, uint32(h)+296))
	if uint64(Es) < uint64(g5) {
		n9 = Es
		oa = g5
		ob = R
		oc = S
		od = T
		goto J
	}
	fp = *(*int64)(unsafe.Add(a, uint32(h)+304))
	UL = int64(*(*int32)(unsafe.Add(a, uint32(e)+76)))
	if uint64(UL) < uint64(fp) {
		n9 = fp
		oa = g5
		ob = R
		oc = S
		od = T
		goto J
	}
	if uint64(bE) < uint64(fp) {
		goto me
	}
	n7 = fp
mf:
	th = fp - n7
	n8 = th + g5
	LD = base.B2i32(uint64(n8+base.I64_extend_i32_u(i1+dL)) <= uint64(U))
	if uint64(n8+base.I64_extend_i32_u(i1+dL)) <= uint64(U) {
		AH = LD
		f8 = i1
		ch = fp
		ci = g5
		cj = th
		aV = n7
		as = n8
		goto e6
	}
	n9 = fp
	oa = g5
	ob = th
	oc = n7
	od = n8
J:
	*(*int32)(unsafe.Add(a, uint32(bu)+44)) = 267
	AG = *(*int32)(unsafe.Add(a, uint32(bu)))
	LE = *(*int32)(unsafe.Add(a, uint32(AG)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = LE
	i2 = h + 80
	l6 = AG
	oe = n9
	of = oa
	og = ob
	oh = oc
	oi = od
	goto e2
me:
	n7 = bE
	goto mf
e3:
	m.StepsLeft = b - 1
	Fn2841(m, l6, 16980810, i2)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = i2
		r = az
		s = l6
		t = bh
		u = dL
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = oe
		L = U
		N = of
		O = og
		P = oh
		Q = oi
		I = 40
		goto a
	}
	goto e4
e5:
	cr = bu
	cQ = cK
	bF = bE
	dZ = i2
	bk = az
	bv = ag
	c4 = bh
	b2 = dL
	bn = bh
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = oe
	bH = U
	bI = of
	bJ = og
	bb = oh
	bc = oi
	goto d
e7:
	l7 = AH
	goto e8
e9:
	if l7 != 0 {
		BI = l7
		BJ = f8
		BK = dL
		Ev = U
		goto fx
	}
	LK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l8 = base.B2i32(LK == 1)
	goto fa
fb:
	if l8 != 0 {
		mE = l8
		mF = f8
		mG = dL
		jN = U
		goto A
	}
	LM = base.B2i32(ci == 0)
	if ci == 0 {
		mE = LM
		mF = f8
		mG = dL
		jN = U
		goto A
	}
	AI = base.I32_wrap_i64(ch)
	AJ = AI + 1
	f9 = AJ
	fa = AI
	ew = base.I64_extend_i32_s(AJ)
	goto fc
fd:
	LO = m.G1
	if LO == 2 {
		goto mg
	}
	AK = an
	l9 = i
	jM = ew
mh:
	LV = m.G1
	if LV == 2 {
		goto mi
	}
	rp = an
mj:
	L6 = m.G1
	if L6 == 0 {
		goto mk
	}
	AL = 0
	rq = AK
ml:
	Ma = m.G1
	if Ma == 0 {
		goto mm
	}
	i3 = rq
mn:
	Mc = m.G1
	if i3 != 0 {
		goto mo
	}
	AM = 1
mp:
	if AM != 0 {
		goto mq
	}
	rr = i3
mr:
	Mh = m.G1
	if base.B2i32(Mh == 0)|base.B2i32(rp == 1) != 0 {
		goto ms
	}
	mb = rr
mt:
	Mk = m.G1
	if mb != 0 {
		goto mu
	}
	AQ = 1
mv:
	if AQ == 0 {
		mc = mb
		goto mw
	}
	AR = mb
mx:
	Ml = m.G1
	if Ml == 0 {
		goto my
	}
	mc = AR
mw:
	Mm = m.G1
	if Mm == 0 {
		goto mz
	}
mA:
	md = mc
K:
	Mn = m.G1
	if Mn == 0 {
		rt = md
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Mx = m.G1
	if Mx == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = f9
		r = az
		s = f8
		t = bh
		u = fa
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 41
		goto a
	}
	cA = rt
	goto fe
mg:
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR - 16
	LS = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(LS)))
	LT = *(*int32)(unsafe.Add(a, uint32(ro)))
	UM = *(*int64)(unsafe.Add(a, uint32(ro)+4))
	LU = *(*int32)(unsafe.Add(a, uint32(ro)+12))
	AK = LU
	l9 = LT
	jM = UM
	goto mh
aj:
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	*(*int32)(unsafe.Add(a, uint32(Mp))) = AU
	Mq = m.G2
	Mr = m.G2
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Ms + 4
	Mt = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = l9
	*(*int64)(unsafe.Add(a, uint32(rs)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(rs)+12)) = AT
	Mu = m.G2
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = Mw + 16
	rt = 0
	goto L
mi:
	LW = m.G2
	LX = m.G2
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	*(*int32)(unsafe.Add(a, uint32(LW))) = LY - 4
	LZ = m.G2
	L0 = *(*int32)(unsafe.Add(a, uint32(LZ)))
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	rp = L2
	goto mj
mk:
	L9 = *(*int32)(unsafe.Add(a, uint32(l9)))
	AL = L9
	rq = 0
	goto ml
mm:
	if AL != 0 {
		md = rq
		goto K
	}
	Mb = *(*int32)(unsafe.Add(a, _consts[63]))
	i3 = Mb
	goto mn
mo:
	AM = Mc
	goto mp
mq:
	Md = m.G1
	AN = 0
	if base.B2i32(Md == AN)|base.B2i32(rp == AN) != 0 {
		goto mB
	}
	ma = i3
mC:
	Mg = m.G1
	if ma != 0 {
		goto mD
	}
	AO = 1
mE:
	if AO == 0 {
		AR = ma
		goto mx
	}
	rr = ma
	goto mr
mB:
	m.StepsLeft = b - 1
	Me = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	Mf = m.G1
	if Mf == 1 {
		AT = i3
		AU = 0
		goto aj
	}
	ma = Me
	goto mC
mD:
	AO = Mg
	goto mE
ms:
	m.StepsLeft = b - 1
	Mi = Fn1662(m, jM)
	a = m.M
	b = m.StepsLeft
	AP = 1
	Mj = m.G1
	if Mj == AP {
		AT = rr
		AU = AP
		goto aj
	}
	mb = Mi
	goto mt
mu:
	AQ = Mk
	goto mv
my:
	if jM <= 0 {
		md = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 7
	rt = 0
	goto L
mz:
	AS = base.I32_wrap_i64(jM)
	if AS == 0 {
		md = mc
		goto K
	}
	base.MemoryFill(m, mc, int32(0), AS)
	goto mA
ff:
	if cA == 0 {
		mE = f9
		mF = cA
		mG = fa
		jN = ew
		goto A
	}
	if fa != 0 {
		goto mF
	}
mG:
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	*(*uint8)(unsafe.Add(a, uint32(cA+fa))) = uint8(MA)
	MB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = MB
	goto fg
mF:
	Mz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	base.MemoryCopy(m, cA, Mz, fa)
	goto mG
fh:
	MD = m.G1
	if MD == 2 {
		goto mH
	}
	cB = g
	me = an
	c2 = cA
	c3 = f9
	AV = an
	AW = an
	ap = bu
	bO = ga
	i4 = an
	AX = an
	ti = 0
mI:
	MS = m.G1
	if MS == 2 {
		goto mJ
	}
	by = an
mK:
	MZ = m.G1
	if MZ == 0 {
		goto mL
	}
	ru = AV
	i5 = AX
mM:
	M2 = m.G1
	if M2 == 0 {
		goto mN
	}
	bi = ru
	mf = AW
mO:
	M4 = m.G1
	if M4 == 0 {
		goto mP
	}
	rv = mf
	g6 = ti
mQ:
	M5 = m.G1
	A0 = 0
	if base.B2i32(M5 == A0)|base.B2i32(by == A0) != 0 {
		goto mR
	}
	cM = rv
mS:
	M8 = m.G1
	if M8 == 0 {
		goto mT
	}
	mg = me
mU:
	Na = m.G1
	if Na == 0 {
		goto mV
	}
	mh = mg
mW:
	Nb = m.G1
	if Nb == 0 {
		goto mX
	}
	mi = mh
mY:
	Ne = m.G1
	if base.B2i32(Ne == 0)|base.B2i32(by == 1) != 0 {
		goto mZ
	}
	i6 = mi
m0:
	Nh = m.G1
	if Nh == 0 {
		goto m1
	}
	A3 = i6
m2:
	Nj = m.G1
	if Nj == 0 {
		goto m3
	}
	A4 = A3
m4:
	Nk = m.G1
	if Nk == 0 {
		goto m5
	}
	A5 = A4
m6:
	A6 = A5
	mj = i4
m7:
	Nm = m.G1
	if Nm == 0 {
		goto m8
	}
	mk = A6
m9:
	No = m.G1
	if No == 0 {
		goto na
	}
	ml = mk
nb:
	Nq = m.G1
	if base.B2i32(Nq == 0)|base.B2i32(by == 2) != 0 {
		goto nc
	}
	rx = ml
nd:
	Nt = m.G1
	if Nt == 0 {
		goto ne
	}
	A9 = rx
	Ba = mj
nf:
	Bb = A9
	ry = Ba
ng:
	Nx = m.G1
	if Nx == 0 {
		goto nh
	}
	mm = Bb
ni:
	Nz = m.G1
	if base.B2i32(Nz == 0)|base.B2i32(by == 3) != 0 {
		goto nj
	}
nk:
	NB = m.G1
	if NB == 0 {
		goto nl
	}
	Bd = cM
nm:
	Be = mm
	Bf = Bd
	rz = ry
	oj = g6
nn:
	NC = m.G1
	if NC == 0 {
		goto no
	}
	bz = Be
	cN = Bf
np:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(by == 4) != 0 {
		goto nq
	}
	mn = rz
nr:
	NH = m.G1
	if NH == 0 {
		goto ns
	}
	ek = mn
	fq = oj
nt:
	NJ = m.G1
	if base.B2i32(NJ == 0)|base.B2i32(by == 5) != 0 {
		goto nu
	}
	dM = c3
nv:
	NM = m.G1
	if NM == 0 {
		goto nw
	}
	mp = c2
nx:
	NO = m.G1
	if base.B2i32(NO == 0)|base.B2i32(by == 6) != 0 {
		goto ny
	}
nz:
	NQ = m.G1
	if NQ == 0 {
		goto nA
	}
	mq = mp
nB:
	NS = m.G1
	if base.B2i32(NS == 0)|base.B2i32(by == 7) != 0 {
		goto nC
	}
	Bp = mq
nD:
	rF = Bp
	dN = dM
	dO = ek
	tj = fq
ak:
	Os = m.G1
	if Os == 0 {
		goto nE
	}
	dP = rF
	ok = tj
nF:
	Ou = m.G1
	if base.B2i32(Ou == 0)|base.B2i32(by == 8) != 0 {
		goto nG
	}
	Bq = cB
nH:
	Ox = m.G1
	if Ox == 0 {
		goto nI
	}
	mu = Bq
	ex = ok
nJ:
	Oz = m.G1
	if base.B2i32(Oz == 0)|base.B2i32(by == 9) != 0 {
		goto nK
	}
	Br = mu
nL:
	OC = m.G1
	if OC == 0 {
		goto nM
	}
	mv = Br
nN:
	OE = m.G1
	if base.B2i32(OE == 0)|base.B2i32(by == 10) != 0 {
		goto nO
	}
	Bs = mv
nP:
	OH = m.G1
	if OH == 0 {
		goto nQ
	}
	mw = Bs
	bA = bi
nR:
	OI = m.G1
	if OI == 0 {
		goto nS
	}
	i7 = mw
	dQ = bO
nT:
	OK = m.G1
	if i7 != 0 {
		goto nU
	}
	Bu = 1
nV:
	if Bu != 0 {
		goto nW
	}
nX:
	ON = m.G1
	if ON != 0 {
		goto nY
	}
	i8 = 0
nZ:
	OO = m.G1
	if base.B2i32(OO == 0)|base.B2i32(by == 12) != 0 {
		goto n0
	}
	gb = i7
n1:
	OR = m.G1
	if OR == 0 {
		goto n2
	}
n3:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(by == 13) != 0 {
		goto n4
	}
	BD = i8
n5:
	rM = gb
	mA = BD
	rN = dQ
al:
	Pv = m.G1
	if Pv == 0 {
		goto n6
	}
	rO = ap
n7:
	Px = m.G1
	if base.B2i32(Px == 0)|base.B2i32(by == 14) != 0 {
		goto n8
	}
v:
	PA = m.G1
	if PA == 0 {
		goto n9
	}
am:
	PK = m.G1
	if PK == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = f9
		r = az
		s = cA
		t = bh
		u = ga
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 42
		goto a
	}
	goto fi
mH:
	ME = m.G2
	MF = m.G2
	MG = *(*int32)(unsafe.Add(a, uint32(MF)))
	*(*int32)(unsafe.Add(a, uint32(ME))) = MG - 48
	MH = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(MH)))
	MI = *(*int32)(unsafe.Add(a, uint32(cL)))
	MJ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	MK = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	ML = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	MM = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	MN = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	MO = *(*int32)(unsafe.Add(a, uint32(cL)+28))
	UN = *(*int64)(unsafe.Add(a, uint32(cL)+32))
	MP = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	MQ = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	MR = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cB = MR
	me = MM
	c2 = MK
	c3 = ML
	AV = MN
	AW = MO
	ap = MI
	bO = MJ
	i4 = MP
	AX = MQ
	ti = UN
	goto mI
c:
	PB = m.G2
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	*(*int32)(unsafe.Add(a, uint32(PC))) = bY
	PD = m.G2
	PE = m.G2
	PF = *(*int32)(unsafe.Add(a, uint32(PE)))
	*(*int32)(unsafe.Add(a, uint32(PD))) = PF + 4
	PG = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(PG)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bV
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(cO)+28)) = bU
	*(*int64)(unsafe.Add(a, uint32(cO)+32)) = b5
	*(*int32)(unsafe.Add(a, uint32(cO)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(cO)+44)) = i5
	PH = m.G2
	PI = m.G2
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	*(*int32)(unsafe.Add(a, uint32(PH))) = PJ + 48
	goto am
mJ:
	MT = m.G2
	MU = m.G2
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = MV - 4
	MW = m.G2
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	by = MY
	goto mK
mL:
	M0 = m.G0
	AY = M0 - 16
	m.G0 = AY
	M1 = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	ru = M1
	i5 = AY
	goto mM
mN:
	if ru != 0 {
		goto v
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bi = ap + 92
	mf = M3
	goto mO
mP:
	if mf != 0 {
		Be = me
		Bf = mf
		rz = i4
		oj = ti
		goto nn
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	Et = *(*int64)(unsafe.Add(a, uint32(AZ)+8))
	*(*int64)(unsafe.Add(a, uint32(i5))) = Et
	rv = AZ
	g6 = Et
	goto mQ
mR:
	m.StepsLeft = b - 1
	M6 = Fn1682(m, 16970412, i5)
	a = m.M
	b = m.StepsLeft
	M7 = m.G1
	if M7 == 1 {
		bP = cB
		bQ = me
		bR = c2
		bS = c3
		bT = bi
		bU = rv
		bV = ap
		bW = bO
		bX = i4
		b5 = g6
		bY = 0
		goto c
	}
	cM = M6
	goto mS
mT:
	M9 = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	mg = M9
	goto mU
mV:
	if mg != 0 {
		A4 = mg
		goto m4
	}
	mh = base.B2i32(cM == 0)
	goto mW
mX:
	if mh != 0 {
		A3 = mh
		goto m2
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(ap)))
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)))
	mi = Nd
	goto mY
mZ:
	A1 = 0
	m.StepsLeft = b - 1
	Nf = Fn1706(m, mi, cM, -1, 165, A1, bi, A1)
	a = m.M
	b = m.StepsLeft
	A2 = 1
	Ng = m.G1
	if Ng == A2 {
		bP = cB
		bQ = mi
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = i4
		b5 = g6
		bY = A2
		goto c
	}
	i6 = Nf
	goto m0
m1:
	Ni = base.B2i32(i6 == 1)
	if i6 == 1 {
		goto oa
	}
	rw = i6
ob:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = rw
	A6 = rw
	mj = Ni
	goto m7
oa:
	rw = 11
	goto ob
m3:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = 7
	goto v
m5:
	Nl = base.B2i32(cM == 0)
	if cM == 0 {
		goto v
	}
	A5 = Nl
	goto m6
m8:
	Nn = *(*int32)(unsafe.Add(a, _consts[58]))
	mk = base.B2i32(Nn == 0)
	goto m9
na:
	if mk != 0 {
		Bb = mk
		ry = mj
		goto ng
	}
	Np = *(*int32)(unsafe.Add(a, _consts[59]))
	ml = Np
	goto nb
nc:
	m.StepsLeft = b - 1
	Nr = m.T0[ml].(func(*base.Module, int32) int32)(m, cM)
	a = m.M
	b = m.StepsLeft
	Ns = m.G1
	if Ns == 1 {
		bP = cB
		bQ = ml
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = mj
		b5 = g6
		bY = 2
		goto c
	}
	rx = Nr
	goto nd
ne:
	Nu = 18697960
	A7 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = A7 - rx
	Nv = 18697996
	Nw = *(*int32)(unsafe.Add(a, _consts[61]))
	A8 = Nw - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = A8
	A9 = A8
	Ba = A7
	goto nf
nh:
	Ny = *(*int32)(unsafe.Add(a, _consts[62]))
	mm = Ny
	goto ni
nj:
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, cM)
	a = m.M
	b = m.StepsLeft
	NA = m.G1
	if NA == 1 {
		bP = cB
		bQ = mm
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = ry
		b5 = g6
		bY = 3
		goto c
	}
	goto nk
nl:
	Bc = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	if Bc != 0 {
		goto v
	}
	Bd = Bc
	goto nm
no:
	ND = *(*int32)(unsafe.Add(a, uint32(bi)))
	bz = ND
	cN = 0
	goto np
nq:
	m.StepsLeft = b - 1
	NF = Fn1818(m, bz, 0)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == 1 {
		bP = cB
		bQ = bz
		bR = c2
		bS = c3
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = rz
		b5 = oj
		bY = 4
		goto c
	}
	mn = NF
	goto nr
ns:
	if mn != 0 {
		rF = c2
		dN = c3
		dO = mn
		tj = oj
		goto ak
	}
	NI = *(*int32)(unsafe.Add(a, uint32(bz)+100))
	ek = NI
	fq = base.I64_extend_i32_s(c3)
	goto nt
nu:
	Bg = 0
	m.StepsLeft = b - 1
	NK = Fn1722(m, ek, c2, fq, Bg, Bg)
	a = m.M
	b = m.StepsLeft
	NL = m.G1
	if NL == 1 {
		bP = cB
		bQ = bz
		bR = c2
		bS = c3
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 5
		goto c
	}
	dM = NK
	goto nv
nw:
	mo = *(*int32)(unsafe.Add(a, uint32(bz)))
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+80)))
	*(*uint8)(unsafe.Add(a, uint32(ek)+18)) = uint8(NN)
	if dM == 0 {
		rF = mo
		dN = dM
		dO = ek
		tj = fq
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(mo)+64)) = dM
	mp = mo
	goto nx
ny:
	m.StepsLeft = b - 1
	Fn1725(m, mp, dM)
	a = m.M
	b = m.StepsLeft
	NP = m.G1
	if NP == 1 {
		bP = cB
		bQ = bz
		bR = mp
		bS = dM
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 6
		goto c
	}
	goto nz
nA:
	NR = *(*int32)(unsafe.Add(a, uint32(bz)))
	mq = NR
	goto nB
nC:
	rA = 0
	NT = m.G1
	if NT == 2 {
		goto oc
	}
	cn = mq
	mr = dM
od:
	N0 = m.G1
	if N0 == 2 {
		goto oe
	}
	Bi = rA
of:
	N7 = m.G1
	if N7 == 0 {
		goto og
	}
	ms = rA
	Bj = rA
oh:
	N9 = m.G1
	if N9 == 0 {
		goto oi
	}
	rD = mr
oj:
	Od = m.G1
	Bm = 0
	if base.B2i32(Od == Bm)|base.B2i32(Bi == Bm) != 0 {
		goto ok
	}
ol:
	Of = m.G1
	if Of == 0 {
		goto om
	}
	Bn = rD
on:
	Og = m.G1
	if Og == 0 {
		goto oo
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Or = m.G1
	if Or == 1 {
		bP = cB
		bQ = bz
		bR = mq
		bS = dM
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 7
		goto c
	}
	Bp = rE
	goto nD
oc:
	NU = m.G2
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	*(*int32)(unsafe.Add(a, uint32(NU))) = NW - 8
	NX = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(NX)))
	NY = *(*int32)(unsafe.Add(a, uint32(Bh)))
	NZ = *(*int32)(unsafe.Add(a, uint32(Bh)+4))
	cn = NY
	mr = NZ
	goto od
op:
	Oi = m.G2
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = 0
	Ok = m.G2
	Ol = m.G2
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	*(*int32)(unsafe.Add(a, uint32(Ok))) = Om + 4
	On = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(On)))
	*(*int32)(unsafe.Add(a, uint32(Bo))) = cn
	*(*int32)(unsafe.Add(a, uint32(Bo)+4)) = rD
	Oo = m.G2
	Op = m.G2
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Oq + 8
	rE = 0
	goto M
oe:
	N1 = m.G2
	N2 = m.G2
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	*(*int32)(unsafe.Add(a, uint32(N1))) = N3 - 4
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)))
	Bi = N6
	goto of
og:
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+83)))
	ms = N8
	Bj = base.B2i32(mr == 3082)
	goto oh
oi:
	if Bj|ms&255 == 0 {
		Bn = mr
		goto on
	}
	Oa = base.B2i32(ms&255 == 0)
	if ms&255 == 0 {
		rC = Oa
		goto an
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(cn)+220))
	if Bk != 0 {
		rC = Bk
		goto an
	}
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+320)) = mt
	*(*uint8)(unsafe.Add(a, uint32(cn)+83)) = uint8(mt)
	Ob = *(*int32)(unsafe.Add(a, uint32(cn)+328))
	Bl = Ob - 1
	*(*int32)(unsafe.Add(a, uint32(cn)+328)) = Bl
	if Bl == mt {
		goto oq
	}
	rB = mt
or:
	*(*uint16)(unsafe.Add(a, uint32(cn)+332)) = uint16(rB)
	rC = rB
an:
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = 7
	rD = rC
	goto oj
oq:
	Oc = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+334)))
	rB = Oc
	goto or
ok:
	m.StepsLeft = b - 1
	Fn1725(m, cn, 7)
	a = m.M
	b = m.StepsLeft
	Oe = m.G1
	if Oe == 1 {
		goto op
	}
	goto ol
om:
	rE = 7
	goto M
oo:
	Oh = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	rE = Bn & Oh
	goto M
nE:
	Ot = *(*int32)(unsafe.Add(a, uint32(bi)))
	dP = Ot
	ok = base.I64_extend_i32_s(cB)
	goto nF
nG:
	m.StepsLeft = b - 1
	Ov = Fn1820(m, dP, 2, ok)
	a = m.M
	b = m.StepsLeft
	Ow = m.G1
	if Ow == 1 {
		bP = cB
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ok
		bY = 8
		goto c
	}
	Bq = Ov
	goto nH
nI:
	Oy = *(*int32)(unsafe.Add(a, uint32(bi)))
	mu = Oy
	ex = base.I64_extend_i32_s(bO)
	goto nJ
nK:
	m.StepsLeft = b - 1
	OA = Fn1820(m, mu, 3, ex)
	a = m.M
	b = m.StepsLeft
	OB = m.G1
	if OB == 1 {
		bP = mu
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ex
		bY = 9
		goto c
	}
	Br = OA
	goto nL
nM:
	OD = *(*int32)(unsafe.Add(a, uint32(bi)))
	mv = OD
	goto nN
nO:
	m.StepsLeft = b - 1
	OF = Fn1707(m, mv)
	a = m.M
	b = m.StepsLeft
	OG = m.G1
	if OG == 1 {
		bP = mv
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ex
		bY = 10
		goto c
	}
	Bs = OF
	goto nP
nQ:
	Bt = *(*int32)(unsafe.Add(a, uint32(bi)))
	mw = base.B2i32(Bt == 0)
	bA = Bt
	goto nR
nS:
	if mw != 0 {
		rM = mw
		mA = cN
		rN = bO
		goto al
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	UO = *(*int64)(unsafe.Add(a, uint32(bA)+136))
	i7 = base.B2i32(UO <= 0)
	dQ = OJ
	goto nT
nU:
	Bu = OK
	goto nV
nW:
	OL = m.G1
	if base.B2i32(OL == 0)|base.B2i32(by == 11) != 0 {
		goto os
	}
ot:
	goto nX
os:
	m.StepsLeft = b - 1
	Fn1715(m, dQ, bA)
	a = m.M
	b = m.StepsLeft
	OM = m.G1
	if OM == 1 {
		bP = i7
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = cN
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 11
		goto c
	}
	goto ot
nY:
	i8 = cN
	goto nZ
n0:
	m.StepsLeft = b - 1
	OP = Fn1716(m, bA)
	a = m.M
	b = m.StepsLeft
	OQ = m.G1
	if OQ == 1 {
		bP = i7
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = i8
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 12
		goto c
	}
	gb = OP
	goto n1
n2:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = rG
	OS = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+151)) = uint8(OS)
	Eu = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+40)) = Eu
	OT = 65282
	*(*uint16)(unsafe.Add(a, uint32(bA)+148)) = uint16(OT)
	*(*int64)(unsafe.Add(a, uint32(bA)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(bA)+64)) = Eu
	*(*int32)(unsafe.Add(a, uint32(bA)+48)) = rG
	if gb == rG {
		goto ou
	}
ov:
	goto n3
ou:
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+83)))
	if OU == 0 {
		rM = gb
		mA = i8
		rN = dQ
		goto al
	}
	goto ov
n4:
	rH = 0
	OW = m.G1
	if OW == 2 {
		goto ow
	}
	co = dQ
	mx = gb
ox:
	O3 = m.G1
	if O3 == 2 {
		goto oy
	}
	Bw = rH
oz:
	Pa = m.G1
	if Pa == 0 {
		goto oA
	}
	my = rH
	Bx = rH
oB:
	Pc = m.G1
	if Pc == 0 {
		goto oC
	}
	rK = mx
oD:
	Pg = m.G1
	BA = 0
	if base.B2i32(Pg == BA)|base.B2i32(Bw == BA) != 0 {
		goto oE
	}
oF:
	Pi = m.G1
	if Pi == 0 {
		goto oG
	}
	BB = rK
oH:
	Pj = m.G1
	if Pj == 0 {
		goto oI
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Pu = m.G1
	if Pu == 1 {
		bP = gb
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = i8
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 13
		goto c
	}
	BD = rL
	goto n5
ow:
	OX = m.G2
	OY = m.G2
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
	*(*int32)(unsafe.Add(a, uint32(OX))) = OZ - 8
	O0 = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(O0)))
	O1 = *(*int32)(unsafe.Add(a, uint32(Bv)))
	O2 = *(*int32)(unsafe.Add(a, uint32(Bv)+4))
	co = O1
	mx = O2
	goto ox
oJ:
	Pl = m.G2
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)))
	*(*int32)(unsafe.Add(a, uint32(Pm))) = 0
	Pn = m.G2
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pp + 4
	Pq = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(Pq)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = co
	*(*int32)(unsafe.Add(a, uint32(BC)+4)) = rK
	Pr = m.G2
	Ps = m.G2
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
	*(*int32)(unsafe.Add(a, uint32(Pr))) = Pt + 8
	rL = 0
	goto N
oy:
	O4 = m.G2
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O4))) = O6 - 4
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	Bw = O9
	goto oz
oA:
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	my = Pb
	Bx = base.B2i32(mx == 3082)
	goto oB
oC:
	if Bx|my&255 == 0 {
		BB = mx
		goto oH
	}
	Pd = base.B2i32(my&255 == 0)
	if my&255 == 0 {
		rJ = Pd
		goto ao
	}
	By = *(*int32)(unsafe.Add(a, uint32(co)+220))
	if By != 0 {
		rJ = By
		goto ao
	}
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(co)+320)) = mz
	*(*uint8)(unsafe.Add(a, uint32(co)+83)) = uint8(mz)
	Pe = *(*int32)(unsafe.Add(a, uint32(co)+328))
	Bz = Pe - 1
	*(*int32)(unsafe.Add(a, uint32(co)+328)) = Bz
	if Bz == mz {
		goto oK
	}
	rI = mz
oL:
	*(*uint16)(unsafe.Add(a, uint32(co)+332)) = uint16(rI)
	rJ = rI
ao:
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = 7
	rK = rJ
	goto oD
oK:
	Pf = int32(*(*uint16)(unsafe.Add(a, uint32(co)+334)))
	rI = Pf
	goto oL
oE:
	m.StepsLeft = b - 1
	Fn1725(m, co, 7)
	a = m.M
	b = m.StepsLeft
	Ph = m.G1
	if Ph == 1 {
		goto oJ
	}
	goto oF
oG:
	rL = 7
	goto N
oI:
	Pk = *(*int32)(unsafe.Add(a, uint32(co)+72))
	rL = BB & Pk
	goto N
n6:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = mA
	Pw = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	rO = Pw
	goto n7
n8:
	m.StepsLeft = b - 1
	Py = Fn1818(m, rO, 0)
	a = m.M
	b = m.StepsLeft
	Pz = m.G1
	if Pz == 1 {
		bP = rM
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = mA
		bV = rO
		bW = rN
		bX = dO
		b5 = ex
		bY = 14
		goto c
	}
	goto v
n9:
	m.G0 = i5 + 16
	goto am
fj:
	PM = *(*int32)(unsafe.Add(a, _consts[58]))
	mB = base.B2i32(PM == 0)
	goto fk
fl:
	if mB != 0 {
		BG = mB
		rQ = ga
		goto fr
	}
	PO = *(*int32)(unsafe.Add(a, _consts[59]))
	mC = PO
	goto fm
fn:
	m.StepsLeft = b - 1
	PQ = m.T0[mC].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	b = m.StepsLeft
	PR = m.G1
	if PR == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = mC
		r = az
		s = cA
		t = bh
		u = ga
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 43
		goto a
	}
	rP = PQ
	goto fo
fp:
	PT = 18697960
	PU = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = PU - rP
	PV = 18697996
	PW = *(*int32)(unsafe.Add(a, _consts[61]))
	BE = PW - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = BE
	BF = BE
	goto fq
fs:
	PY = *(*int32)(unsafe.Add(a, _consts[62]))
	mD = PY
	goto ft
fu:
	m.StepsLeft = b - 1
	m.T0[mD].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	P0 = m.G1
	if P0 == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = mD
		r = az
		s = cA
		t = bh
		u = rQ
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 44
		goto a
	}
	goto fv
fw:
	i9 = h + 280
	if uint64(as) <= 127 {
		goto oM
	}
	if uint64(as) <= 16383 {
		goto oN
	}
	m.StepsLeft = b - 1
	P4 = Fn2073(m, i9, as)
	a = m.M
	b = m.StepsLeft
	rR = P4
ap:
	BQ = i9
	fb = rR
	Ew = jN
	fc = 0
	goto fE
oM:
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(as)
	rR = 1
	goto ap
oN:
	BH = base.I32_wrap_i64(as)
	P2 = BH & 127
	*(*uint8)(unsafe.Add(a, uint32(i9)+1)) = uint8(P2)
	P3 = int32(uint32(BH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(P3)
	rR = 2
	goto ap
fy:
	BN = BI
	BO = BK
	BP = BJ
	goto fD
fz:
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(as)
	rS = 1
	goto X
fA:
	BL = base.I32_wrap_i64(as)
	P6 = BL & 127
	*(*uint8)(unsafe.Add(a, uint32(mH)+1)) = uint8(P6)
	P7 = int32(uint32(BL)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(P7)
	rS = 2
	goto X
fB:
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(aV)
	rT = 1
	goto Y
fC:
	BM = base.I32_wrap_i64(aV)
	P9 = BM & 127
	*(*uint8)(unsafe.Add(a, uint32(ja)+1)) = uint8(P9)
	Qa = int32(uint32(BM)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(Qa)
	rT = 2
	goto Y
fF:
	tk = base.I64_extend_i32_s(bh)
	if uint64(cj) <= uint64(ch) {
		goto oO
	}
	Ex = 0
oP:
	BR = base.B2i32(tk < base.I64_extend_i32_s(fc+fb)+(base.I64_extend_i32_u(az)+Ex))
	if BR == 0 {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+44)) = 267
	BY = *(*int32)(unsafe.Add(a, uint32(bu)))
	Qk = *(*int32)(unsafe.Add(a, uint32(BY)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = Qk
	mK = BY
	gc = h + 96
	gd = BR
	g7 = tk
	goto fG
oO:
	Ex = cj
	goto oP
oQ:
	if bl != 1 {
		goto oR
	}
	rV = az
oS:
	mJ = c + rV
	if uint64(as) <= 127 {
		goto oT
	}
	if uint64(as) <= 16383 {
		goto oU
	}
	m.StepsLeft = b - 1
	Qi = Fn2073(m, mJ, as)
	a = m.M
	b = m.StepsLeft
	rW = Qi
aq:
	rX = rW + rV
	if uint64(bE) < uint64(ch) {
		goto oV
	}
	rZ = rX
oW:
	jb = base.I32_wrap_i64(ci)
	BU = 0
	BV = base.B2i32(jb == BU)
	if BV == BU {
		goto oX
	}
	BX = BV
oY:
	cr = bu
	cQ = cK
	bF = bE
	dZ = BX
	bk = rZ + jb
	bv = ag
	c4 = bh
	b2 = jb
	bn = bh + jb
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = ch
	bH = tk
	bI = ci
	bJ = cj
	bb = aV
	bc = as
	goto d
oR:
	mI = c + az
	if uint64(aV) <= 127 {
		goto oZ
	}
	if uint64(aV) <= 16383 {
		goto o0
	}
	m.StepsLeft = b - 1
	Qf = Fn2073(m, mI, aV)
	a = m.M
	b = m.StepsLeft
	rU = Qf
ar:
	rV = rU + az
	goto oS
oZ:
	*(*uint8)(unsafe.Add(a, uint32(mI))) = uint8(aV)
	rU = 1
	goto ar
o0:
	BS = base.I32_wrap_i64(aV)
	Qd = BS & 127
	*(*uint8)(unsafe.Add(a, uint32(mI)+1)) = uint8(Qd)
	Qe = int32(uint32(BS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mI))) = uint8(Qe)
	rU = 2
	goto ar
oT:
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(as)
	rW = 1
	goto aq
oU:
	BT = base.I32_wrap_i64(as)
	Qg = BT & 127
	*(*uint8)(unsafe.Add(a, uint32(mJ)+1)) = uint8(Qg)
	Qh = int32(uint32(BT)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(Qh)
	rW = 2
	goto aq
oV:
	rY = base.I32_wrap_i64(cj)
	if rY != 0 {
		goto o1
	}
o2:
	rZ = rX + rY
	goto oW
o1:
	Qj = *(*int32)(unsafe.Add(a, uint32(e)+72))
	base.MemoryCopy(m, c+rX, Qj+base.I32_wrap_i64(aV), rY)
	goto o2
oX:
	BW = c + bh
	base.MemoryCopy(m, c+rZ, BW, jb)
	BX = BW
	goto oY
fH:
	m.StepsLeft = b - 1
	Fn2841(m, mK, 16980810, gc)
	a = m.M
	b = m.StepsLeft
	Qm = m.G1
	if Qm == 1 {
		l = mK
		n = gc
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 45
		goto a
	}
	goto fI
fJ:
	Qo = *(*int32)(unsafe.Add(a, _consts[58]))
	mL = base.B2i32(Qo == 0)
	goto fK
fL:
	if mL != 0 {
		B3 = mL
		mN = gc
		goto fR
	}
	Qq = *(*int32)(unsafe.Add(a, _consts[59]))
	mM = Qq
	goto fM
fN:
	m.StepsLeft = b - 1
	Qs = m.T0[mM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Qt = m.G1
	if Qt == 1 {
		l = mM
		n = gc
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 46
		goto a
	}
	r0 = Qs
	goto fO
fP:
	Qv = 18697960
	BZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = BZ - r0
	Qw = 18697996
	Qx = *(*int32)(unsafe.Add(a, _consts[61]))
	B0 = Qx - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = B0
	B1 = B0
	B2 = BZ
	goto fQ
fS:
	Qz = *(*int32)(unsafe.Add(a, _consts[62]))
	jc = Qz
	goto fT
fU:
	m.StepsLeft = b - 1
	m.T0[jc].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	QB = m.G1
	if QB == 1 {
		l = jc
		n = mN
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 47
		goto a
	}
	goto fV
fW:
	r3 = 0
	B4 = base.B2i32(ge == 4)
	if B4 != r3 {
		Ey = base.I64_extend_i32_s(ai)
		Ez = Ey << 32
		EA = Ey - 1
		B5 = B4
		B6 = r3
		B7 = ai - 1
		EB = Ez - 4294967296
		EC = Ez
		br = base.I64_extend_i32_u(g) << 37
		goto fX
	}
	cr = aq
	cQ = bm
	bF = ol
	dZ = mO
	bk = ge
	bv = r3
	c4 = ge
	b2 = mP
	bn = ag
	a3 = af
	a4 = ai
	a5 = bZ
	a6 = b0
	a7 = cd
	a8 = ao
	a9 = ad
	bG = om
	bH = on
	bI = oo
	bJ = bo
	bb = bp
	bc = bq
	goto d
fZ:
	tl = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	Ca = base.B2i32(b6 <= tl)
	if b6 <= tl {
		jO = b6
		m1 = jd
		m2 = Ca
		m3 = je
		dR = gf
		cP = gf
		jP = tl
		c9 = op
		goto B
	}
	r4 = Ca
	cC = gf
	cE = b6 + br
	cF = op
	goto f0
f1:
	m.StepsLeft = b - 1
	QG = Fn2903(m, aq, cE)
	a = m.M
	b = m.StepsLeft
	QH = m.G1
	if QH == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = jd
		r = r4
		s = je
		t = gf
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 48
		goto a
	}
	bj = QG
	goto f2
f3:
	QJ = base.B2i32(bj == 0)
	if bj == 0 {
		jO = b6
		m1 = jd
		m2 = QJ
		m3 = je
		dR = bj
		cP = cC
		jP = cE
		c9 = cF
		goto B
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if Cb <= 3 {
		goto o3
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(bj)))
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+2)))
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+3)))
	Cd = QL<<8 | QM
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = Cd
	r5 = Cd
o4:
	mQ = base.B2i32(r5 < 4)
	mR = r5
	cp = Cb
	goto f4
o3:
	QK = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	r5 = QK
	goto o4
f5:
	if mQ == 0 {
		goto o5
	}
o6:
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = 267
	Ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	QP = *(*int32)(unsafe.Add(a, uint32(Ce)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = QP
	*(*int64)(unsafe.Add(a, uint32(h)+160)) = cE
	gg = h + 160
	mS = Ce
	goto f6
o5:
	QO = base.B2i32(mR <= cp)
	if mR <= cp {
		mW = mQ
		Ck = QO
		goto gm
	}
	goto o6
f7:
	m.StepsLeft = b - 1
	Fn2841(m, mS, 16980841, gg)
	a = m.M
	b = m.StepsLeft
	QR = m.G1
	if QR == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = gg
		r = mS
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 49
		goto a
	}
	goto f8
f9:
	QT = *(*int32)(unsafe.Add(a, _consts[58]))
	mT = base.B2i32(QT == 0)
	goto ga
gb:
	if mT != 0 {
		mV = gg
		Cj = mT
		goto gh
	}
	QV = *(*int32)(unsafe.Add(a, _consts[59]))
	mU = QV
	goto gc
gd:
	m.StepsLeft = b - 1
	QX = m.T0[mU].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	QY = m.G1
	if QY == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = gg
		r = mU
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 50
		goto a
	}
	r6 = QX
	goto ge
gf:
	Q0 = 18697960
	Cf = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Cf - r6
	Q1 = 18697996
	Q2 = *(*int32)(unsafe.Add(a, _consts[61]))
	Cg = Q2 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = Cg
	Ch = Cf
	Ci = Cg
	goto gg
gi:
	Q4 = *(*int32)(unsafe.Add(a, _consts[62]))
	jf = Q4
	goto gj
gk:
	m.StepsLeft = b - 1
	m.T0[jf].(func(*base.Module, int32))(m, bj)
	a = m.M
	b = m.StepsLeft
	Q6 = m.G1
	if Q6 == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mV
		r = jf
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 51
		goto a
	}
	goto gl
gn:
	Q9 = *(*int32)(unsafe.Add(a, _consts[58]))
	mX = base.B2i32(Q9 == 0)
	goto gp
gq:
	if mX != 0 {
		mZ = mW
		Cp = mX
		goto gw
	}
	Rb = *(*int32)(unsafe.Add(a, _consts[59]))
	mY = Rb
	goto gr
gs:
	m.StepsLeft = b - 1
	Rd = m.T0[mY].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	Re = m.G1
	if Re == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mW
		r = mY
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 52
		goto a
	}
	r7 = Rd
	goto gt
gu:
	Rg = 18697960
	Cl = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Cl - r7
	Rh = 18697996
	Ri = *(*int32)(unsafe.Add(a, _consts[61]))
	Cm = Ri - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = Cm
	Cn = Cl
	Co = Cm
	goto gv
gx:
	Rk = *(*int32)(unsafe.Add(a, _consts[62]))
	m0 = Rk
	goto gy
gz:
	m.StepsLeft = b - 1
	m.T0[m0].(func(*base.Module, int32))(m, bj)
	a = m.M
	b = m.StepsLeft
	Rm = m.G1
	if Rm == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mZ
		r = m0
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 53
		goto a
	}
	goto gA
gB:
	EE = b6 - 1
	Cq = cC - 1
	EF = cF - 4294967296
	Cr = base.B2i32(cp == 4)
	if cp == 4 {
		b6 = EE
		jd = mZ
		B8 = Cr
		je = cp
		gf = Cq
		B9 = cC
		op = EF
		ED = cF
		goto fY
	}
	EG = EE
	Cs = Cr
	Ct = Cq
	EH = EF
	goto gC
gD:
	Cu = 4
	Cv = 0
	Cw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Cx = base.B2i32(cP != Cw)
	if cP != Cw {
		cr = aq
		cQ = bm
		bF = jO
		dZ = Cx
		bk = Cu
		bv = Cv
		c4 = dR
		b2 = cP
		bn = ag
		a3 = af
		a4 = ai
		a5 = bZ
		a6 = b0
		a7 = cd
		a8 = ao
		a9 = ad
		bG = jP
		bH = c9
		bI = br
		bJ = bo
		bb = bp
		bc = bq
		goto d
	}
	EI = c9 >> 32
	g8 = EI
	r8 = Cx
	dS = Cu
	dT = Cv
	cT = br + EI
	goto gE
gF:
	m4 = 0
	Rq = m.G1
	if Rq == 2 {
		goto o7
	}
	gh = aq
	Cy = m4
	r9 = m4
	Cz = m4
	oq = cT
o8:
	Rz = m.G1
	if Rz == 2 {
		goto o9
	}
	jh = m4
pa:
	RG = m.G1
	if RG == 0 {
		goto pb
	}
	sa = Cy
	gi = Cz
pc:
	RH = m.G1
	CC = 0
	if base.B2i32(RH == CC)|base.B2i32(jh == CC) != 0 {
		goto pd
	}
	cD = sa
pe:
	RK = m.G1
	if RK == 0 {
		goto pf
	}
	m5 = gh
	sc = r9
pg:
	RO = m.G1
	if base.B2i32(RO == 0)|base.B2i32(jh == 1) != 0 {
		goto ph
	}
pi:
	RQ = m.G1
	if RQ == 0 {
		goto pj
	}
	m6 = m5
	m7 = sc
pk:
	RS = m.G1
	if RS == 0 {
		goto pl
	}
	m8 = m7
pm:
	RU = m.G1
	if base.B2i32(RU == 0)|base.B2i32(jh == 2) != 0 {
		goto pn
	}
	sd = m8
po:
	RX = m.G1
	if RX == 0 {
		goto pp
	}
	CL = sd
pq:
	CM = CL
pr:
	R2 = m.G1
	if R2 == 0 {
		goto ps
	}
	se = CM
pt:
	R4 = m.G1
	if base.B2i32(R4 == 0)|base.B2i32(jh == 3) != 0 {
		goto pu
	}
pv:
	sf = m6
as:
	R6 = m.G1
	if R6 == 0 {
		goto pw
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Sg = m.G1
	if Sg == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = g8
		q = r8
		r = dS
		s = dT
		t = dR
		u = cP
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cT
		L = c9
		N = br
		O = bo
		P = bp
		Q = bq
		I = 54
		goto a
	}
	b1 = CN
	goto gG
o7:
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt - 24
	Ru = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rv = *(*int32)(unsafe.Add(a, uint32(jg)))
	Rw = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	Rx = *(*int32)(unsafe.Add(a, uint32(jg)+20))
	UP = *(*int64)(unsafe.Add(a, uint32(jg)+4))
	Ry = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	gh = Rv
	Cy = Ry
	r9 = Rw
	Cz = Rx
	oq = UP
	goto o8
z:
	R7 = m.G2
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)))
	*(*int32)(unsafe.Add(a, uint32(R8))) = nc
	R9 = m.G2
	Sa = m.G2
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)))
	*(*int32)(unsafe.Add(a, uint32(R9))) = Sb + 4
	Sc = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(Sc)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = m9
	*(*int64)(unsafe.Add(a, uint32(ji)+4)) = oq
	*(*int32)(unsafe.Add(a, uint32(ji)+12)) = nb
	*(*int32)(unsafe.Add(a, uint32(ji)+16)) = na
	*(*int32)(unsafe.Add(a, uint32(ji)+20)) = gi
	Sd = m.G2
	Se = m.G2
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	*(*int32)(unsafe.Add(a, uint32(Sd))) = Sf + 24
	CN = 0
	goto at
o9:
	RA = m.G2
	RB = m.G2
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	*(*int32)(unsafe.Add(a, uint32(RA))) = RC - 4
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	jh = RF
	goto pa
pb:
	CA = m.G0
	CB = CA - 16
	m.G0 = CB
	sa = CA
	gi = CB
	goto pc
pd:
	m.StepsLeft = b - 1
	RI = Fn2903(m, gh, oq)
	a = m.M
	b = m.StepsLeft
	RJ = m.G1
	if RJ == 1 {
		m9 = gh
		na = sa
		nb = r9
		nc = 0
		goto z
	}
	cD = RI
	goto pe
pf:
	if cD == 0 {
		goto px
	}
	CD = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if CD <= 3 {
		goto py
	}
	CE = *(*int32)(unsafe.Add(a, uint32(cD)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(CE)+2)))
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(CE)+3)))
	CF = RM<<8 | RN
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = CF
	sb = CF
pz:
	if sb < 4 {
		goto au
	}
	if CD < sb {
		goto au
	}
	sf = cD
	goto as
px:
	sf = 0
	goto as
py:
	RL = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	sb = RL
	goto pz
au:
	*(*int32)(unsafe.Add(a, uint32(gh)+44)) = 267
	CG = *(*int32)(unsafe.Add(a, uint32(gh)))
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+12))
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = CH
	*(*int64)(unsafe.Add(a, uint32(gi))) = oq
	m5 = CG
	sc = CH
	goto pg
ph:
	m.StepsLeft = b - 1
	Fn2841(m, m5, 16980841, gi)
	a = m.M
	b = m.StepsLeft
	CI = 1
	RP = m.G1
	if RP == CI {
		m9 = m5
		na = cD
		nb = sc
		nc = CI
		goto z
	}
	goto pi
pj:
	RR = *(*int32)(unsafe.Add(a, _consts[58]))
	CJ = 0
	m6 = CJ
	m7 = base.B2i32(RR == CJ)
	goto pk
pl:
	if m7 != 0 {
		CM = m7
		goto pr
	}
	RT = *(*int32)(unsafe.Add(a, _consts[59]))
	m8 = RT
	goto pm
pn:
	m.StepsLeft = b - 1
	RV = m.T0[m8].(func(*base.Module, int32) int32)(m, cD)
	a = m.M
	b = m.StepsLeft
	RW = m.G1
	if RW == 1 {
		m9 = m6
		na = cD
		nb = m8
		nc = 2
		goto z
	}
	sd = RV
	goto po
pp:
	RY = 18697960
	RZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = RZ - sd
	R0 = 18697996
	R1 = *(*int32)(unsafe.Add(a, _consts[61]))
	CK = R1 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = CK
	CL = CK
	goto pq
ps:
	R3 = *(*int32)(unsafe.Add(a, _consts[62]))
	se = R3
	goto pt
pu:
	m.StepsLeft = b - 1
	m.T0[se].(func(*base.Module, int32))(m, cD)
	a = m.M
	b = m.StepsLeft
	R5 = m.G1
	if R5 == 1 {
		m9 = m6
		na = cD
		nb = se
		nc = 3
		goto z
	}
	goto pv
pw:
	m.G0 = gi + 16
	CN = sf
	goto at
gH:
	nd = r8
	goto gI
gJ:
	if nd != 0 {
		g9 = g8
		gj = nd
		gk = dR
		gl = cP
		gm = af
		gn = ai
		gp = bZ
		gq = b0
		gr = cd
		gs = ad
		ha = c9
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	CO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	CP = base.B2i32(el != CO)
	if el != CO {
		g9 = g8
		gj = CP
		gk = dR
		gl = cP
		gm = el
		gn = ai
		gp = bZ
		gq = b0
		gr = cd
		gs = ad
		ha = c9
		goto y
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	jj = Sj - el
	if jj <= 0 {
		nS = aq
		D2 = bm
		hh = g8
		gL = CP
		gM = dS
		gN = dT
		gO = dR
		gP = cP
		gQ = ag
		gR = el
		gS = f
		gT = ai
		gU = bZ
		gV = b0
		gW = jj
		et = b1
		gX = ad
		gY = j
		hi = cT
		hj = c9
		hk = br
		hl = bo
		hm = bp
		hn = bq
		goto h0
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	CR = el + CQ
	EJ = 0
	ne = 0
pA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = CR + ne
	sg = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	sh = sg & 255
	if 0 <= sg {
		nh = sh
		ni = 1
		nj = sg
		goto O
	}
	CS = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	jk = CS & 255
	if 0 <= CS {
		goto pB
	}
	CT = int32(*(*int8)(unsafe.Add(a, uint32(cq)+2)))
	if 0 <= CT {
		goto pC
	}
	dU = h + 280
	si = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	if 0 <= si {
		goto pD
	}
	CU = 255
	CV = si & CU
	CW = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	sj = CW & CU
	if 0 <= CW {
		goto pE
	}
	CX = int32(*(*int8)(unsafe.Add(a, uint32(cq)+2)))
	jl = (CX&127 | CV<<14) & 2080895
	if 0 <= CX {
		goto pF
	}
	CY = int32(*(*int8)(unsafe.Add(a, uint32(cq)+3)))
	nf = (sj<<14 | CY&127) & 2080895
	if 0 <= CY {
		goto pG
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	sk = CZ | jl<<14
	C0 = base.I32_extend8_s(CZ)
	if 0 <= C0 {
		goto pH
	}
	C1 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+5)))
	sl = C1&255 | nf<<14
	ng = nf | jl<<7
	if 0 <= C1 {
		goto pI
	}
	C2 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+6)))
	C3 = C2&255 | sk<<14
	if 0 <= C2 {
		goto pJ
	}
	C5 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+7)))
	C6 = C5&255 | sl<<14
	C7 = C3 & 2080895
	if 0 <= C5 {
		goto pK
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	C8 = 15
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C6<<8&532709120|(Sk|C7<<(uint(C8)%32))) | base.I64_extend_i32_u(int32(uint32(C0)>>3)&C8|ng<<4)<<32
	dV = 9
s:
	Sl = *(*int32)(unsafe.Add(a, uint32(h)+280))
	nh = Sl & 2147483647
	ni = dV
	nj = jk
O:
	tm = base.I64_extend_i32_u(nh) + EJ
	sm = ne + ni
	Sm = base.B2i32(sm < jj)
	if sm < jj {
		EJ = tm
		ne = sm
		goto pA
	}
	EK = base.I64_extend_i32_s(el)
	cU = tm
	sn = ne
	so = base.B2i32(EK < tm)
	nk = Sm
	em = el
	dW = CR
	en = cq
	eo = nj
	ep = jj
	dX = CQ
	ey = EK
	goto gK
pB:
	nh = jk | sh<<7&16256
	ni = 2
	nj = jk
	goto O
pC:
	nh = sh<<14&2080768 | jk<<7&16256 | CT
	ni = 3
	nj = jk
	goto O
pD:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(si) & 255
	dV = 1
	goto s
pE:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(CV<<7&16256 | sj)
	dV = 2
	goto s
pF:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(jl | sj<<7&16256)
	dV = 3
	goto s
pG:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(nf | jl<<7)
	dV = 4
	goto s
pH:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(sk|nf<<7) | base.I64_extend_i32_u(int32(uint32(jl)>>18))<<32
	dV = 5
	goto s
pI:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(sl|sk<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ng)>>18))<<32
	dV = 6
	goto s
pJ:
	C4 = 7
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C3&-266354561|sl<<(uint(C4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ng)>>11))<<32
	dV = C4
	goto s
pK:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C6&-266354561|C7<<7) | base.I64_extend_i32_u(int32(uint32(ng)>>4))<<32
	dV = 8
	goto s
gL:
	if so == 0 {
		goto pL
	}
pM:
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = 267
	C9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	Sp = *(*int32)(unsafe.Add(a, uint32(C9)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = Sp
	jm = h + 128
	jn = C9
	goto gM
pL:
	So = base.B2i32(3 < uint64(cU))
	if 3 < uint64(cU) {
		dY = sn
		Da = So
		goto gP
	}
	goto pM
gN:
	m.StepsLeft = b - 1
	Fn2841(m, jn, 16980810, jm)
	a = m.M
	b = m.StepsLeft
	Sr = m.G1
	if Sr == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = jm
		r = dS
		s = dT
		t = jn
		u = nk
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 55
		goto a
	}
	goto gO
gQ:
	nl = base.I32_wrap_i64(cU)
	if dY != 0 {
		goto pN
	}
pO:
	Su = *(*int32)(unsafe.Add(a, uint32(b1)))
	Db = 8
	Sv = nl<<(uint(Db)%32) | int32(uint32(nl&65280)>>(uint(Db)%32))
	*(*uint16)(unsafe.Add(a, uint32(Su)+2)) = uint16(Sv)
	Sw = *(*int32)(unsafe.Add(a, uint32(b1)))
	nm = dY + nl
	fd = Sw
	goto gR
pN:
	base.MemoryCopy(m, nl+dX, dW, dY)
	goto pO
gS:
	m.StepsLeft = b - 1
	Fn2865(m, aq, cT, fd, nm)
	a = m.M
	b = m.StepsLeft
	Sy = m.G1
	if Sy == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = dY
		r = dS
		s = dT
		t = nm
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 56
		goto a
	}
	goto gT
gU:
	SA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	nn = base.B2i32(SA == 0)
	goto gV
gW:
	if nn != 0 {
		np = nn
		goto g0
	}
	SC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	no = SC
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn2944(m, aq, g, no)
	a = m.M
	b = m.StepsLeft
	SE = m.G1
	if SE == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = dY
		r = dS
		s = dT
		t = no
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 57
		goto a
	}
	goto gZ
g1:
	if dY != 0 {
		g9 = cU
		gj = dY
		gk = np
		gl = fd
		gm = em
		gn = dW
		gp = en
		gq = eo
		gr = ep
		gs = dX
		ha = ey
		goto y
	}
	SG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	nq = SG
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn2945(m, aq, g, nq)
	a = m.M
	b = m.StepsLeft
	SI = m.G1
	if SI == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = nq
		r = dS
		s = dT
		t = np
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 58
		goto a
	}
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn1664(m, b1)
	a = m.M
	b = m.StepsLeft
	SK = m.G1
	if SK == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = g9
		q = gj
		r = dS
		s = dT
		t = gk
		u = gl
		v = ag
		w = gm
		x = d
		y = f
		z = gn
		A = gp
		B = gq
		C = e
		D = gr
		E = b1
		F = gs
		G = j
		H = g
		K = cT
		L = ha
		N = br
		O = bo
		P = bp
		Q = bq
		I = 59
		goto a
	}
	goto g6
g7:
	SM = *(*int32)(unsafe.Add(a, uint32(i)))
	nr = SM
	goto g8
g9:
	if nr != 0 {
		DW = cr
		jx = cQ
		hc = bF
		gD = nr
		gE = bk
		gF = bv
		gG = c4
		gH = b2
		gI = bn
		gJ = f
		gK = j
		hd = bG
		he = bH
		hf = bI
		hg = bJ
		goto hM
	}
	Dc = bn - bk
	eq = base.B2i32(0 <= Dc)
	c5 = Dc
	goto ha
hb:
	if eq != 0 {
		d0 = cr
		gt = cQ
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+44)) = 267
	Dd = *(*int32)(unsafe.Add(a, uint32(cr)))
	SP = *(*int32)(unsafe.Add(a, uint32(Dd)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = SP
	ns = Dd
	fe = h + 48
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn2841(m, ns, 16980810, fe)
	a = m.M
	b = m.StepsLeft
	SR = m.G1
	if SR == 1 {
		l = ns
		n = fe
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 60
		goto a
	}
	goto he
hf:
	ST = base.B2i32(d == 0)
	if d == 0 {
		aA = ST
		aB = fe
		aC = c
		aW = bF
		aD = eq
		aE = bk
		aF = bv
		aG = c5
		aH = b2
		aI = bn
		aJ = a3
		aK = d
		aL = f
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = j
		aU = g
		aX = bG
		aY = bH
		aZ = bI
		a0 = bJ
		a1 = bb
		a2 = bc
		goto b
	}
	SU = *(*int32)(unsafe.Add(a, _consts[58]))
	nt = base.B2i32(SU == 0)
	goto hg
hh:
	if nt != 0 {
		Di = nt
		nv = fe
		goto hn
	}
	SW = *(*int32)(unsafe.Add(a, _consts[59]))
	nu = SW
	goto hi
hj:
	m.StepsLeft = b - 1
	SY = m.T0[nu].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	SZ = m.G1
	if SZ == 1 {
		l = nu
		n = fe
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 61
		goto a
	}
	sp = SY
	goto hk
hl:
	S1 = 18697960
	De = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = De - sp
	S2 = 18697996
	S3 = *(*int32)(unsafe.Add(a, _consts[61]))
	Df = S3 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = Df
	Dg = Df
	Dh = De
	goto hm
ho:
	S5 = *(*int32)(unsafe.Add(a, _consts[62]))
	jo = S5
	goto hp
hq:
	m.StepsLeft = b - 1
	m.T0[jo].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	S7 = m.G1
	if S7 == 1 {
		l = jo
		n = nv
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 62
		goto a
	}
	goto hr
ht:
	nw = j - bn
	if nw <= 0 {
		goto av
	}
	if nw == 0 {
		goto av
	}
	base.MemoryCopy(m, c+bk, c+bn, nw)
av:
	sq = f - c5
	Dj = 8
	Dk = sq << (uint(Dj) % 32)
	Ta = Dk | int32(uint32(sq&65280)>>(uint(Dj)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Ta)
	d1 = sq
	sr = nw
	nx = base.B2i32(gt <= 0)
	ss = Dk
	goto hu
hv:
	if nx != 0 {
		sV = gt
		tq = bF
		sW = bk
		sX = bv
		sY = c5
		sZ = sr
		s0 = nx
		s1 = ss
		s2 = j
		tr = bG
		ts = bH
		tt = bI
		tu = bJ
		goto aa
	}
	Dl = 0
	tn = 0
	st = Dl
	su = Dl
	sv = d1
	ez = base.I64_extend_i32_s(j)
	eA = base.I64_extend_i32_s(bv)
	eB = base.I64_extend_i32_u(c5)
	eC = base.I64_extend_i32_s(bk)
	goto hw
hx:
	EL = tn
	ny = st
	jp = su
	jq = sv
pP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = ny + d
	sw = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	sx = sw & 255
	if 0 <= sw {
		nB = sw
		gu = 1
		gv = sx
		goto P
	}
	Dm = int32(*(*int8)(unsafe.Add(a, uint32(ce)+1)))
	jr = Dm & 255
	if 0 <= Dm {
		goto pQ
	}
	Dn = int32(*(*int8)(unsafe.Add(a, uint32(ce)+2)))
	if 0 <= Dn {
		goto pR
	}
	d2 = h + 280
	sy = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if 0 <= sy {
		goto pS
	}
	Do = 255
	Dp = sy & Do
	Dq = int32(*(*int8)(unsafe.Add(a, uint32(ce)+1)))
	sz = Dq & Do
	if 0 <= Dq {
		goto pT
	}
	Dr = int32(*(*int8)(unsafe.Add(a, uint32(ce)+2)))
	js = (Dr&127 | Dp<<14) & 2080895
	if 0 <= Dr {
		goto pU
	}
	Ds = int32(*(*int8)(unsafe.Add(a, uint32(ce)+3)))
	nz = (sz<<14 | Ds&127) & 2080895
	if 0 <= Ds {
		goto pV
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	sA = Dt | js<<14
	Du = base.I32_extend8_s(Dt)
	if 0 <= Du {
		goto pW
	}
	Dv = int32(*(*int8)(unsafe.Add(a, uint32(ce)+5)))
	sB = Dv&255 | nz<<14
	nA = nz | js<<7
	if 0 <= Dv {
		goto pX
	}
	Dw = int32(*(*int8)(unsafe.Add(a, uint32(ce)+6)))
	Dx = Dw&255 | sA<<14
	if 0 <= Dw {
		goto pY
	}
	Dz = int32(*(*int8)(unsafe.Add(a, uint32(ce)+7)))
	DA = Dz&255 | sB<<14
	DB = Dx & 2080895
	if 0 <= Dz {
		goto pZ
	}
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+8)))
	DC = 15
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(DA<<8&532709120|(Td|DB<<(uint(DC)%32))) | base.I64_extend_i32_u(int32(uint32(Du)>>3)&DC|nA<<4)<<32
	d3 = 9
t:
	Te = *(*int32)(unsafe.Add(a, uint32(h)+280))
	nB = jr
	gu = d3
	gv = Te & 2147483647
P:
	fr = base.I64_extend_i32_u(gv) + EL
	if ez < fr {
		DR = gv
		goto aw
	}
	if fr != eA {
		goto p0
	}
	DO = nB
	DP = ce
	sL = jp
	DQ = gv
	sM = jq
p1:
	sN = ny + gu
	if sN < gt {
		EL = fr
		ny = sN
		jp = sL
		jq = sM
		goto pP
	}
	DT = gt
	hb = fr
	gx = DO
	gy = DP
	gz = sN
	gA = sL
	gB = gu
	gC = DQ
	es = sM
	goto hB
p2:
	*(*int32)(unsafe.Add(a, uint32(d0)+44)) = 267
	DS = *(*int32)(unsafe.Add(a, uint32(d0)))
	Ty = *(*int32)(unsafe.Add(a, uint32(DS)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Ty
	nF = DS
	tp = fr
	nG = h + 32
	sO = ce
	sP = ny
	sQ = jp
	sR = gu
	sS = DR
	sT = jq
	goto hy
pQ:
	nB = jr
	gu = 2
	gv = sx<<7&16256 | jr
	goto P
pR:
	nB = jr
	gu = 3
	gv = Dn | (sx<<14&2080768 | jr<<7&16256)
	goto P
pS:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sy) & 255
	d3 = 1
	goto t
pT:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(Dp<<7&16256 | sz)
	d3 = 2
	goto t
pU:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(js | sz<<7&16256)
	d3 = 3
	goto t
pV:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(nz | js<<7)
	d3 = 4
	goto t
pW:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sA|nz<<7) | base.I64_extend_i32_u(int32(uint32(js)>>18))<<32
	d3 = 5
	goto t
pX:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sB|sA<<7&266354560) | base.I64_extend_i32_u(int32(uint32(nA)>>18))<<32
	d3 = 6
	goto t
pY:
	Dy = 7
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(Dx&-266354561|sB<<(uint(Dy)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(nA)>>11))<<32
	d3 = Dy
	goto t
pZ:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(DA&-266354561|DB<<7) | base.I64_extend_i32_u(int32(uint32(nA)>>4))<<32
	d3 = 8
	goto t
aw:
	goto p2
p0:
	if eC < fr {
		goto p3
	}
	EM = 0
p4:
	jt = base.I32_wrap_i64(fr - EM)
	if jt < jp {
		DR = jt
		goto aw
	}
	b3 = c + jq
	ff = jt - jp
	if uint32(ff) <= 127 {
		goto p5
	}
	if uint32(ff) <= 16383 {
		goto p6
	}
	d6 = base.I64_extend_i32_u(ff)
	if uint64(d6) <= 72057594037927935 {
		goto p7
	}
	*(*uint8)(unsafe.Add(a, uint32(b3)+8)) = uint8(d6)
	sJ = base.I32_wrap_i64(d6)
	er = 128
	Tq = int32(uint32(sJ)>>8) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+7)) = uint8(Tq)
	Tr = int32(uint32(sJ)>>15) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+6)) = uint8(Tr)
	Ts = int32(uint32(sJ)>>22) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+5)) = uint8(Ts)
	Tt = base.I32_wrap_i64(int64(uint64(d6)>>29)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+4)) = uint8(Tt)
	Tu = base.I32_wrap_i64(int64(uint64(d6)>>36)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+3)) = uint8(Tu)
	Tv = base.I32_wrap_i64(int64(uint64(d6)>>43)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+2)) = uint8(Tv)
	Tw = base.I32_wrap_i64(int64(uint64(d6)>>50)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(Tw)
	Tx = base.I32_wrap_i64(int64(uint64(d6)>>57)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tx)
	DN = 9
p8:
	sK = DN
ax:
	DO = ff
	DP = b3
	sL = jt
	DQ = jt
	sM = sK + jq
	goto p1
p3:
	EM = eB
	goto p4
p5:
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ff)
	sK = 1
	goto ax
p6:
	Tf = ff & 127
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(Tf)
	Tg = int32(uint32(ff)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tg)
	sK = 2
	goto ax
p7:
	Th = m.G0
	ju = Th - 16
	to = d6
	jv = 1
	sC = ju + 3
	nC = 0
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ti = base.I32_wrap_i64(to) | 128
	*(*uint8)(unsafe.Add(a, uint32(nC+(ju+6)))) = uint8(Ti)
	sD = 1
	sE = nC + sD
	EN = int64(uint64(to) >> 7)
	if EN != 0 {
		to = EN
		jv = jv + sD
		sC = sC + sD
		nC = sE
		goto p9
	}
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+6)))
	Tk = Tj & 127
	*(*uint8)(unsafe.Add(a, uint32(ju)+6)) = uint8(Tk)
	DD = jv & 3
	DE = 0
	if 4 <= uint32(jv) {
		goto qa
	}
	DJ = nC
	DK = DE
qb:
	sG = b3 + DK
	sH = ju + 6 + DJ
	DL = DD
qc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	*(*uint8)(unsafe.Add(a, uint32(sG))) = uint8(Tp)
	sI = 1
	DM = DL - sI
	if DM != 0 {
		sG = sG + sI
		sH = sH - sI
		DL = DM
		goto qc
	}
qd:
	DN = sE
	goto p8
qa:
	gw = sC
	sF = DE
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = b3 + sF
	DF = 3
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DF))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(Tl)
	DG = 1
	DH = 2
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DH))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DG))) = uint8(Tm)
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DG))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DH))) = uint8(Tn)
	To = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DF))) = uint8(To)
	DI = 4
	nE = sF + DI
	if jv&-4 != nE {
		gw = gw - DI
		sF = nE
		goto qe
	}
	if DD == 0 {
		goto qd
	}
	DJ = nE ^ -1 + sE
	DK = nE
	goto qb
hz:
	m.StepsLeft = b - 1
	Fn2841(m, nF, 16980810, nG)
	a = m.M
	b = m.StepsLeft
	TA = m.G1
	if TA == 1 {
		l = d0
		n = nF
		o = i
		p = c
		J = tp
		q = d1
		r = nG
		s = sO
		t = sP
		u = sQ
		v = sR
		w = a3
		x = d
		y = sS
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = sT
		H = g
		K = ez
		L = eA
		N = eB
		O = eC
		P = bb
		Q = bc
		I = 63
		goto a
	}
	goto hA
hC:
	DU = *(*int32)(unsafe.Add(a, uint32(i)))
	if DU != 0 {
		nI = DU
		tv = hb
		nJ = gx
		nK = gy
		nL = gz
		nM = gA
		nN = gB
		nO = gC
		jw = es
		or = ez
		os = eA
		ot = eB
		ou = eC
		goto ab
	}
	TC = base.B2i32(d1 != es)
	if d1 != es {
		nI = TC
		tv = hb
		nJ = gx
		nK = gy
		nL = gz
		nM = gA
		nN = gB
		nO = gC
		jw = es
		or = ez
		os = eA
		ot = eB
		ou = eC
		goto ab
	}
	sU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sU == 1 {
		sV = sU
		tq = hb
		sW = gx
		sX = gy
		sY = gz
		sZ = gA
		s0 = gB
		s1 = gC
		s2 = es
		tr = ez
		ts = eA
		tt = eB
		tu = eC
		goto aa
	}
	nH = sU
	goto hD
hE:
	m.StepsLeft = b - 1
	Fn2945(m, d0, g, nH)
	a = m.M
	b = m.StepsLeft
	TE = m.G1
	if TE == 1 {
		l = d0
		n = nH
		o = i
		p = c
		J = hb
		q = d1
		r = gx
		s = gy
		t = gz
		u = gA
		v = gB
		w = a3
		x = d
		y = gC
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = es
		H = g
		K = ez
		L = eA
		N = eB
		O = eC
		P = bb
		Q = bc
		I = 64
		goto a
	}
	goto hF
hG:
	DV = s2
	goto hH
hI:
	UQ = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ov = UQ + base.I64_extend_i32_u(g)<<37
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn2865(m, d0, ov, c, jw)
	a = m.M
	b = m.StepsLeft
	TI = m.G1
	if TI == 1 {
		l = d0
		n = nI
		o = i
		p = c
		J = ov
		q = d1
		r = nJ
		s = nK
		t = nL
		u = nM
		v = nN
		w = a3
		x = d
		y = nO
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = jw
		H = g
		K = or
		L = os
		N = ot
		O = ou
		P = bb
		Q = bc
		I = 65
		goto a
	}
	goto hL
hN:
	TK = base.B2i32(d == 0)
	if d == 0 {
		aA = TK
		aB = jx
		aC = c
		aW = hc
		aD = gD
		aE = gE
		aF = gF
		aG = gG
		aH = gH
		aI = gI
		aJ = a3
		aK = d
		aL = gJ
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = gK
		aU = g
		aX = hd
		aY = he
		aZ = hf
		a0 = hg
		a1 = bb
		a2 = bc
		goto b
	}
	TL = *(*int32)(unsafe.Add(a, _consts[58]))
	nP = base.B2i32(TL == 0)
	goto hO
hP:
	if nP != 0 {
		D1 = nP
		nR = jx
		goto hV
	}
	TN = *(*int32)(unsafe.Add(a, _consts[59]))
	nQ = TN
	goto hQ
hR:
	m.StepsLeft = b - 1
	TP = m.T0[nQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	TQ = m.G1
	if TQ == 1 {
		l = nQ
		n = jx
		o = i
		p = c
		J = hc
		q = gD
		r = gE
		s = gF
		t = gG
		u = gH
		v = gI
		w = a3
		x = d
		y = gJ
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = gK
		H = g
		K = hd
		L = he
		N = hf
		O = hg
		P = bb
		Q = bc
		I = 66
		goto a
	}
	s3 = TP
	goto hS
hT:
	TS = 18697960
	DX = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = DX - s3
	TT = 18697996
	TU = *(*int32)(unsafe.Add(a, _consts[61]))
	DY = TU - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = DY
	DZ = DY
	D0 = DX
	goto hU
hW:
	TW = *(*int32)(unsafe.Add(a, _consts[62]))
	jy = TW
	goto hX
hY:
	m.StepsLeft = b - 1
	m.T0[jy].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	TY = m.G1
	if TY == 1 {
		l = jy
		n = nR
		o = i
		p = c
		J = hc
		q = gD
		r = gE
		s = gF
		t = gG
		u = gH
		v = gI
		w = a3
		x = d
		y = gJ
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = gK
		H = g
		K = hd
		L = he
		N = hf
		O = hg
		P = bb
		Q = bc
		I = 67
		goto a
	}
	goto hZ
h1:
	*(*int32)(unsafe.Add(a, uint32(nS)+44)) = 267
	D3 = *(*int32)(unsafe.Add(a, uint32(nS)))
	T2 = *(*int32)(unsafe.Add(a, uint32(D3)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = T2
	nT = D3
	fg = h + 144
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn2841(m, nT, 16980810, fg)
	a = m.M
	b = m.StepsLeft
	T4 = m.G1
	if T4 == 1 {
		l = nT
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 68
		goto a
	}
	goto h4
h5:
	T6 = *(*int32)(unsafe.Add(a, _consts[58]))
	nU = base.B2i32(T6 == 0)
	goto h6
h7:
	if nU != 0 {
		D6 = nU
		goto id
	}
	T8 = *(*int32)(unsafe.Add(a, _consts[59]))
	nV = T8
	goto h8
h9:
	m.StepsLeft = b - 1
	Ua = m.T0[nV].(func(*base.Module, int32) int32)(m, et)
	a = m.M
	b = m.StepsLeft
	Ub = m.G1
	if Ub == 1 {
		l = nV
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 69
		goto a
	}
	s4 = Ua
	goto ia
ib:
	Ud = 18697960
	Ue = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Ue - s4
	Uf = 18697996
	Ug = *(*int32)(unsafe.Add(a, _consts[61]))
	D4 = Ug - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = D4
	D5 = D4
	goto ic
ie:
	Ui = *(*int32)(unsafe.Add(a, _consts[62]))
	jz = Ui
	goto ig
ih:
	m.StepsLeft = b - 1
	m.T0[jz].(func(*base.Module, int32))(m, et)
	a = m.M
	b = m.StepsLeft
	Uk = m.G1
	if Uk == 1 {
		l = jz
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 70
		goto a
	}
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn1664(m, d)
	a = m.M
	b = m.StepsLeft
	Um = m.G1
	if Um == 1 {
		l = jz
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 71
		goto a
	}
	goto ik
il:
	Uo = *(*int32)(unsafe.Add(a, uint32(h)+276))
	s5 = Uo
	goto im
in:
	m.StepsLeft = b - 1
	Fn2870(m, s5)
	a = m.M
	b = m.StepsLeft
	Uq = m.G1
	if Uq == 1 {
		l = s5
		n = aB
		o = i
		p = aC
		J = aW
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		z = aM
		A = aN
		B = aO
		C = aP
		D = aQ
		E = aR
		F = aS
		G = aT
		H = aU
		K = aX
		L = aY
		N = aZ
		O = a0
		P = a1
		Q = a2
		I = 72
		goto a
	}
	goto io
ip:
	Us = *(*int32)(unsafe.Add(a, uint32(i)))
	m.G0 = h + 336
	m.StepsLeft = b
	return Us
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bP, eE, l, aS, aT, bQ, eF, eG, bR, aU, bS, bT, bU, z, bV, eH int32
	var bW, P, bX, bY, Q, eI, bZ, R, b0, b1, S, eJ, aV, T, b2, b3 int32
	var U, eK, b4, b5, g, h, p, eL, as, aW, eM, b6, b7, b8, b9, aX int32
	var aY, at, C, D, au, ca, eN, cb, cc, aZ, cd, ce, a0, A, cf, eO int32
	var cg, V, ch, ci, W, eP, cj, X, ck, cl, Y, eQ, a1, Z, cm, cn int32
	var aa, eR, co, cp, i, j, q, eS, av, a2, eT, cq, cr, cs, ct, a3 int32
	var a4, aw, E, F, ax, cu, eU, cv, cw, c, r, cx, ay, cy, cz, cA int32
	var cB, az, cC, a5, cD, eV, cE, cF, cG, cH, cI, cJ, cK, eW, cL, eX int32
	var cM, eY, cN, cO, eZ, e0, e1, cP, cQ, aA, cR, a6, e2, cS, cT, cU int32
	var cV, cW, cX, cY, aB, cZ, c0, c1, c2, c3, c4, aC, c5, a7, e3, c6 int32
	var c7, c8, c9, da, db, dc, e4, d, ab, dd, a8, a9, aD, de, df, dg int32
	var dh, e5, ba, aE, di, e6, bb, dj, e7, bc, ac, aF, G, aG, ad, dk int32
	var dl, bd, ae, s, af, ag, dm, be, ah, aH, H, aI, ai, dn, do, bf int32
	var aj, t, ak, al, dp, I, e8, aJ, J, am, bg, bh, dq, e9, fa, dr int32
	var bi, ds, dt, du, dv, dw, dx, K, B, dy, dz, dA, bj, fb, dB, dC int32
	var dD, an, bk, aK, dE, fc, fd, bl, dF, ao, fe, ff, dG, aL, bm, dH int32
	var bn, u, dI, fg, fh, ap, v, bo, w, dJ, aM, n, e, dK, dL, fi int32
	var fj, fk, dM, fl, fm, fn, bp, bq, aN, dN, dO, dP, dQ, br, fo, aq int32
	var o, fp, bs, bt, dR, fq, fr, dS, bu, dT, dU, f, dV, dW, fs, ft int32
	var fu, dX, fv, fw, fx, bv, bw, aO, fy, dY, dZ, bx, d0, d1, d2, fz int32
	var aP, by, fA, bz, bA, d3, fB, fC, d4, bB, d5, d6, d7, d8, d9, ea int32
	var eb, ec, fD, aQ, bC, fE, bD, bE, ed, fF, fG, ee, bF, ef, eg, eh int32
	var ei, ej, x, bG, y, ek, bH, el, bI, bJ, em, fH, bK, en, eo, bL int32
	var L, N, fI, O, ep, fJ, fK, eq, fL, er, es, et, eu, ev, fM, ar int32
	var ew, fN, bM, bN, ex, fO, fP, ey, bO, ez, eA, fQ, fR, eB, eC, k int32
	var eD int32
	var aR int64
	_ = e8
	bP = 0
	eE = m.G0
	l = eE - 1024
	m.G0 = l
	if l3 < l1 {
		goto B
	}
	if l1 == l3 {
		goto C
	}
	if l1 <= 0 {
		goto D
	}
	if l1 == 1 {
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if ce != 1 {
		goto F
	}
	if uint32(l1) <= 4 {
		goto G
	}
	fg = *(*int32)(unsafe.Add(a, _consts[64]))
	if l4 != fg {
		goto k
	}
	fh = m.G0
	ap = fh - 2048
	m.G0 = ap
	v = l1 + 1
	bo = -2048
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = bo + ap
	*(*int32)(unsafe.Add(a, uint32(w+2076))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2072))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2068))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2064))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2060))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2056))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2052))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2048))) = v
	dJ = bo + 32
	if dJ != 0 {
		bo = dJ
		goto H
	}
	if uint32(l0) < uint32(l0+l1) {
		goto I
	}
J:
	dP = -1
	dQ = l1 + l2
	br = l2 + l3
	if uint32(br) < uint32(dQ) {
		bx = dP
		goto l
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aq = l2
	o = dQ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fo != fp {
		goto m
	}
	if l1 != 0 {
		goto L
	}
M:
	dU = 0
N:
	if dU != 0 {
		goto m
	}
	bx = aq - l2
l:
	m.G0 = ap + 2048
	k = bx
a:
	m.G0 = l + 1024
	m.StepsLeft = b
	return k
B:
	k = -1
	goto a
C:
	if l1 != 0 {
		goto O
	}
P:
	bT = 0
Q:
	if bT != 0 {
		goto R
	}
	bU = 0
S:
	k = bU
	goto a
O:
	aS = l0
	aT = l2
	bQ = l1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bR = eF - eG
	if bR != 0 {
		bT = bR
		goto Q
	}
	aU = 1
	bS = bQ - aU
	if bS != 0 {
		aS = aS + aU
		aT = aT + aU
		bQ = bS
		goto T
	}
	goto P
R:
	bU = -1
	goto S
D:
	k = 0
	goto a
E:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bV = 0
	if l2&3 == bV {
		goto n
	}
	if l3 == 0 {
		goto n
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eH == z&255 {
		goto U
	}
	bW = 1
	P = l3 - bW
	bX = 0
	bY = base.B2i32(P != bX)
	Q = l2 + bW
	if Q&3 == bX {
		g = Q
		h = P
		p = bY
		goto b
	}
	if P == 0 {
		g = Q
		h = P
		p = bY
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eI == z&255 {
		C = Q
		D = P
		goto e
	}
	bZ = 2
	R = l3 - bZ
	b0 = 0
	b1 = base.B2i32(R != b0)
	S = l2 + bZ
	if S&3 == b0 {
		g = S
		h = R
		p = b1
		goto b
	}
	if R == 0 {
		g = S
		h = R
		p = b1
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if eJ == z&255 {
		C = S
		D = R
		goto e
	}
	aV = 3
	T = l3 - aV
	b2 = 0
	b3 = base.B2i32(T != b2)
	U = l2 + aV
	if U&aV == b2 {
		g = U
		h = T
		p = b3
		goto b
	}
	if T == 0 {
		g = U
		h = T
		p = b3
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eK == z&255 {
		C = U
		D = T
		goto e
	}
	b4 = 4
	b5 = l3 - b4
	g = l2 + b4
	h = b5
	p = base.B2i32(b5 != 0)
b:
	if p == 0 {
		goto o
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eL == z&255 {
		aY = g
		at = h
		goto p
	}
	if uint32(h) < 4 {
		aY = g
		at = h
		goto p
	}
	as = g
	aW = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	b6 = eM ^ z&255*16843009
	b7 = -2139062144
	if (16843008-b6|b6)&b7 != b7 {
		C = as
		D = aW
		goto e
	}
	b8 = 4
	b9 = as + b8
	aX = aW - b8
	if 3 < uint32(aX) {
		as = b9
		aW = aX
		goto V
	}
	aY = b9
	at = aX
p:
	if at == 0 {
		goto o
	}
	C = aY
	D = at
e:
	au = C
	ca = D
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if z&255 == eN {
		goto X
	}
	cb = 1
	cc = ca - cb
	if cc != 0 {
		au = au + cb
		ca = cc
		goto W
	}
o:
	aZ = 0
Y:
	if aZ != 0 {
		goto Z
	}
	cd = -1
aa:
	k = cd
	goto a
n:
	g = l2
	h = l3
	p = base.B2i32(l3 != bV)
	goto b
U:
	C = l2
	D = l3
	goto e
X:
	aZ = au
	goto Y
Z:
	cd = aZ - l2
	goto aa
k:
	x = l1 + 1
	bG = -1024
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bG + l
	*(*int32)(unsafe.Add(a, uint32(y+1052))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1048))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1044))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1040))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1036))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1032))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1028))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1024))) = x
	ek = bG + 32
	if ek != 0 {
		bG = ek
		goto ab
	}
	bH = l0 + l1
	if uint32(bH) <= uint32(l0) {
		goto q
	}
	el = l1 & 3
	if el != 0 {
		goto ac
	}
	bL = l0
ad:
	if uint32(l1) < 4 {
		goto q
	}
	L = bL
	N = bH - bL
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = 2
	*(*int32)(unsafe.Add(a, uint32(l+fI<<(uint(O)%32)))) = N
	ep = 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+ep))))
	*(*int32)(unsafe.Add(a, uint32(l+fJ<<(uint(O)%32)))) = N - ep
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	*(*int32)(unsafe.Add(a, uint32(l+fK<<(uint(O)%32)))) = N - O
	eq = 3
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(L+eq))))
	*(*int32)(unsafe.Add(a, uint32(l+fL<<(uint(O)%32)))) = N - eq
	er = 4
	es = L + er
	if es != bH {
		L = es
		N = N - er
		goto ae
	}
q:
	et = -1
	eu = l1 + l2
	ev = l2 + l3
	if uint32(ev) < uint32(eu) {
		k = et
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ar = l2
	ew = eu
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fM != fN {
		goto r
	}
	if l1 != 0 {
		goto ag
	}
s:
	eA = 0
ah:
	if eA != 0 {
		goto r
	}
	k = ar - l2
	goto a
ai:
	ea = l3 - l1
	if 0 <= ea {
		goto aj
	}
ak:
	ej = -1
al:
	k = ej
	goto a
am:
	d0 = l3 - l1
	if 0 <= d0 {
		goto an
	}
ao:
	d9 = -1
ap:
	k = d9
	goto a
F:
	switch ce - 2 {
	case 0:
		goto am
	default:
		goto k
	case 2:
		goto ai
	}
G:
	a0 = 0
	if l1 == a0 {
		u = l2
		goto d
	}
	if uint32(l3) < uint32(l1) {
		bn = a0
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cf = 0
	if l2&3 == cf {
		goto u
	}
	if l3 == 0 {
		goto u
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eO == A&255 {
		goto aq
	}
	cg = 1
	V = l3 - cg
	ch = 0
	ci = base.B2i32(V != ch)
	W = l2 + cg
	if W&3 == ch {
		i = W
		j = V
		q = ci
		goto c
	}
	if V == 0 {
		i = W
		j = V
		q = ci
		goto c
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eP == A&255 {
		E = W
		F = V
		goto f
	}
	cj = 2
	X = l3 - cj
	ck = 0
	cl = base.B2i32(X != ck)
	Y = l2 + cj
	if Y&3 == ck {
		i = Y
		j = X
		q = cl
		goto c
	}
	if X == 0 {
		i = Y
		j = X
		q = cl
		goto c
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if eQ == A&255 {
		E = Y
		F = X
		goto f
	}
	a1 = 3
	Z = l3 - a1
	cm = 0
	cn = base.B2i32(Z != cm)
	aa = l2 + a1
	if aa&a1 == cm {
		i = aa
		j = Z
		q = cn
		goto c
	}
	if Z == 0 {
		i = aa
		j = Z
		q = cn
		goto c
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eR == A&255 {
		E = aa
		F = Z
		goto f
	}
	co = 4
	cp = l3 - co
	i = l2 + co
	j = cp
	q = base.B2i32(cp != 0)
c:
	if q == 0 {
		goto v
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eS == A&255 {
		a4 = i
		aw = j
		goto w
	}
	if uint32(j) < 4 {
		a4 = i
		aw = j
		goto w
	}
	av = i
	a2 = j
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = eT ^ A&255*16843009
	cr = -2139062144
	if (16843008-cq|cq)&cr != cr {
		E = av
		F = a2
		goto f
	}
	cs = 4
	ct = av + cs
	a3 = a2 - cs
	if 3 < uint32(a3) {
		av = ct
		a2 = a3
		goto ar
	}
	a4 = ct
	aw = a3
w:
	if aw == 0 {
		goto v
	}
	E = a4
	F = aw
f:
	ax = E
	cu = F
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if A&255 == eU {
		goto at
	}
	cv = 1
	cw = cu - cv
	if cw != 0 {
		ax = ax + cv
		cu = cw
		goto as
	}
v:
	c = 0
au:
	if l1 == 1 {
		u = c
		goto d
	}
	if c == 0 {
		u = c
		goto d
	}
	r = l2 - c + l3
	if uint32(r) < uint32(l1) {
		bn = a0
		goto t
	}
	switch l1 - 2 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	dc = r + c
	e4 = m.G0
	d = e4 - 1056
	m.G0 = d
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1040)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1024)) = aR
	ab = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = ab + l0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	a9 = 2
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(d+a8<<(uint(a9)%32)))) = ab + aD
	de = d + 1024
	df = 3
	dg = 28
	dh = de + int32(uint32(a8)>>(uint(df)%32))&dg
	e5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = int32(int64(e5) | int64(aD<<(uint(a8)%32)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dd+aD))))
	aE = ab + a9
	*(*int32)(unsafe.Add(a, uint32(d+ba<<(uint(a9)%32)))) = aE
	di = de + int32(uint32(ba)>>(uint(df)%32))&dg
	e6 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = int32(int64(e6) | int64(aD<<(uint(ba)%32)))
	if aE != l1&-2 {
		ab = aE
		goto ay
	}
	if l1&1 != 0 {
		goto az
	}
aA:
	bc = 1
	ac = 0
	aF = bc
	G = -1
	aG = bc
	ad = bc
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(G+l0+aF))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aG))))
	if dk == dl {
		goto aC
	}
	if uint32(dl) < uint32(dk) {
		goto aD
	}
	bd = 1
	ae = ac + bd
	s = ac
	af = bd
	ag = bd
g:
	dm = ag + ae
	if uint32(dm) < uint32(l1) {
		ac = ae
		aF = ag
		G = s
		aG = dm
		ad = af
		goto aB
	}
	be = 1
	ah = 0
	aH = be
	H = -1
	aI = be
	ai = be
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(H+l0+aH))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aI))))
	if dn == do {
		goto aF
	}
	if uint32(dn) < uint32(do) {
		goto aG
	}
	bf = 1
	aj = ah + bf
	t = ah
	ak = bf
	al = bf
h:
	dp = al + aj
	if uint32(dp) < uint32(l1) {
		ah = aj
		aH = al
		H = t
		aI = dp
		ai = ak
		goto aE
	}
	I = 1
	e8 = base.B2i32(uint32(s+I) < uint32(t+I))
	if uint32(s+I) < uint32(t+I) {
		goto aH
	}
	aJ = af
aI:
	if uint32(s+I) < uint32(t+I) {
		goto aJ
	}
	J = s
aK:
	am = J + 1
	if am != 0 {
		goto aL
	}
aM:
	dt = 0
aN:
	if dt != 0 {
		goto aO
	}
	dw = aJ
	dx = l1 - aJ
aP:
	if uint32(l1) <= uint32(dc-c) {
		goto aQ
	}
aR:
	dH = 0
aS:
	m.G0 = d + 1056
	bn = dH
t:
	u = bn
d:
	if u != 0 {
		goto aT
	}
	dI = -1
aU:
	k = dI
	goto a
u:
	i = l2
	j = l3
	q = base.B2i32(l3 != cf)
	goto c
aq:
	E = l2
	F = l3
	goto f
at:
	c = ax
	goto au
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 16711935
	cZ = 8
	c0 = 24
	c1 = base.I32_rotr(cY&aB, cZ) | base.I32_rotr(cY, c0)&aB
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = base.I32_rotr(c2&aB, cZ) | base.I32_rotr(c2, c0)&aB
	c4 = r - 4
	if c4 != 0 {
		goto aV
	}
	c9 = c1
aW:
	if c3 == c9 {
		goto aX
	}
	da = 0
aY:
	db = da
aZ:
	u = db
	goto d
aw:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cL = 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cM = 24
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cN = 8
	cO = eW<<(uint(cL)%32) | eX<<(uint(cM)%32) | eY<<(uint(cN)%32)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	cP = eZ<<(uint(cL)%32) | e0<<(uint(cM)%32) | e1<<(uint(cN)%32)
	cQ = r - 3
	if cQ != 0 {
		goto a0
	}
	cV = cO
a1:
	if cP == cV {
		goto a2
	}
	cW = 0
a3:
	cX = cW
a4:
	u = cX
	goto d
av:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ay = 8
	cy = cx<<(uint(ay)%32) | int32(uint32(cx)>>(uint(ay)%32))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	cA = cz<<(uint(ay)%32) | int32(uint32(cz)>>(uint(ay)%32))
	cB = r - 2
	if cB != 0 {
		goto a5
	}
	cH = cy
a6:
	cI = 65535
	if cH&cI == cA&cI {
		goto a7
	}
	cJ = 0
a8:
	cK = cJ
a9:
	u = cK
	goto d
a5:
	az = c
	cC = cB
	a5 = cy
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 65535
	if a5&cD == cA&cD {
		cK = az
		goto a9
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	cE = eV | a5<<8
	cF = 1
	cG = cC - cF
	if cG != 0 {
		az = az + cF
		cC = cG
		a5 = cE
		goto ba
	}
	cH = cE
	goto a6
a7:
	cJ = r + c - 2
	goto a8
a0:
	aA = c
	cR = cQ
	a6 = cO
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP == a6 {
		cX = aA
		goto a4
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	cS = (a6 | e2) << 8
	cT = 1
	cU = cR - cT
	if cU != 0 {
		aA = aA + cT
		cR = cU
		a6 = cS
		goto bb
	}
	cV = cS
	goto a1
a2:
	cW = r + c - 3
	goto a3
aV:
	aC = c
	c5 = c4
	a7 = c1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3 == a7 {
		db = aC
		goto aZ
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+4))))
	c6 = e3 | a7<<8
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		aC = aC + c7
		c5 = c8
		a7 = c6
		goto bc
	}
	c9 = c6
	goto aW
aX:
	da = r + c - 4
	goto aY
az:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aE+l0))))
	eD = 3
	*(*int32)(unsafe.Add(a, uint32(d+bb<<2))) = ab + eD
	dj = d + 1024 + int32(uint32(bb)>>(uint(eD)%32))&28
	e7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = int32(int64(e7) | int64(int32(1)<<(uint(bb)%32)))
	goto aA
aC:
	if aF != ad {
		ae = ac
		s = G
		af = ad
		ag = aF + 1
		goto g
	}
	ae = ac + ad
	s = G
	af = ad
	ag = 1
	goto g
aD:
	ae = aG
	s = G
	af = aG - G
	ag = 1
	goto g
aF:
	if aH != ai {
		aj = ah
		t = H
		ak = ai
		al = aH + 1
		goto h
	}
	aj = ah + ai
	t = H
	ak = ai
	al = 1
	goto h
aG:
	aj = aI
	t = H
	ak = aI - H
	al = 1
	goto h
aH:
	aJ = ak
	goto aI
aJ:
	J = t
	goto aK
aL:
	bg = l0
	bh = l0 + aJ
	dq = am
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dr = e9 - fa
	if dr != 0 {
		dt = dr
		goto aN
	}
	bi = 1
	ds = dq - bi
	if ds != 0 {
		bg = bg + bi
		bh = bh + bi
		dq = ds
		goto bd
	}
	goto aM
aO:
	du = l1 + (J ^ -1)
	if uint32(du) < uint32(J) {
		goto be
	}
	dv = du
bf:
	dw = dv + 1
	dx = 0
	goto aP
be:
	dv = J
	goto bf
aQ:
	K = 0
	B = c
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 0
	dz = B + l1
	dA = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dz-dA))))
	fb = *(*int32)(unsafe.Add(a, uint32(d+1024+int32(uint32(bj)>>3)&28)))
	if int32(uint32(fb)>>(uint(bj)%32))&dA == dy {
		aL = dz
		bm = dy
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+bj<<2)))
	if dB != l1 {
		goto bh
	}
	if uint32(K) < uint32(am) {
		goto bi
	}
	an = K
bj:
	if uint32(an) < uint32(l1) {
		goto bk
	}
bl:
	ao = J
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao+1) <= uint32(K) {
		dH = B
		goto aS
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ao+l0))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ao+B))))
	if fe == ff {
		ao = ao - 1
		goto bm
	}
	aL = B + dw
	bm = dx
x:
	if uint32(l1) <= uint32(dc-aL) {
		K = bm
		B = aL
		goto bg
	}
	goto aR
y:
	aL = dG
	bm = 0
	goto x
bh:
	dC = l1 - dB
	if uint32(K) < uint32(dC) {
		goto bn
	}
	dD = K
bo:
	dG = B + dD
	goto y
bn:
	dD = dC
	goto bo
bp:
	dG = aK + (1 - am)
	goto y
bi:
	an = am
	goto bj
bk:
	bk = l0 + an
	aK = B + an
	dE = l1 - an
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fc != fd {
		goto bp
	}
	bl = 1
	dF = dE - bl
	if dF != 0 {
		bk = bk + bl
		aK = aK + bl
		dE = dF
		goto bq
	}
	goto bl
aT:
	dI = u - l2
	goto aU
I:
	aM = l1
	n = l0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(e) <= 191 {
		goto bs
	}
	if uint32(e) < 240 {
		goto bt
	}
	dK = 4
bu:
	if uint32(e) < 224 {
		goto bv
	}
	dL = dK
bw:
	if aM < dL {
		aN = e | 256
		goto i
	}
	if uint32(e) <= 223 {
		goto bx
	}
	if uint32(e) <= 239 {
		goto by
	}
	if 244 < uint32(e) {
		goto bz
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bp = -95
	bq = fl + (fm+(fn+e*bp)*bp)*bp
z:
	aN = bq & 255
i:
	*(*int32)(unsafe.Add(a, uint32(ap+aN<<2))) = aM
	dN = 1
	dO = aM - dN
	if dO != 0 {
		aM = dO
		n = n + dN
		goto br
	}
	goto J
bs:
	aN = e | 256
	goto i
bt:
	dK = 3
	goto bu
bv:
	dL = 2
	goto bw
bz:
	aN = e | 256
	goto i
bx:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bq = fi + e*-95
	goto z
by:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	dM = -95
	bq = fj + (fk+e*dM)*dM
	goto z
bA:
	bx = dP
	goto l
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(f) <= 191 {
		goto bB
	}
	if uint32(f) < 240 {
		goto bC
	}
	dV = 4
bD:
	if uint32(f) < 224 {
		goto bE
	}
	dW = dV
bF:
	if br-o < dW {
		aO = f | 256
		goto j
	}
	if uint32(f) <= 223 {
		goto bG
	}
	if uint32(f) <= 239 {
		goto bH
	}
	if 244 < uint32(f) {
		goto bI
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bv = -95
	bw = fv + (fw+(fx+f*bv)*bv)*bv
A:
	aO = bw & 255
j:
	fy = *(*int32)(unsafe.Add(a, uint32(ap+aO<<2)))
	dY = aq + fy
	dZ = dY + l1
	if uint32(dZ) <= uint32(br) {
		aq = dY
		o = dZ
		goto K
	}
	goto bA
L:
	bs = l0
	bt = aq
	dR = l1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dS = fq - fr
	if dS != 0 {
		dU = dS
		goto N
	}
	bu = 1
	dT = dR - bu
	if dT != 0 {
		bs = bs + bu
		bt = bt + bu
		dR = dT
		goto bJ
	}
	goto M
bB:
	aO = f | 256
	goto j
bC:
	dV = 3
	goto bD
bE:
	dW = 2
	goto bF
bI:
	aO = f | 256
	goto j
bG:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bw = fs + f*-95
	goto A
bH:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	dX = -95
	bw = ft + (fu+f*dX)*dX
	goto A
an:
	d1 = 1
	d2 = l1 - d1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aP = l2
	by = bP
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fz != fA {
		goto bL
	}
	if d2 != 0 {
		goto bM
	}
bN:
	d6 = 0
bO:
	if d6 == 0 {
		d9 = 0 - by
		goto ap
	}
bL:
	d7 = 2
	d8 = by - d7
	if 1 < d0+2+d8 {
		aP = aP + d7
		by = d8
		goto bK
	}
	goto ao
bM:
	bz = l0 + d1
	bA = aP + 1
	d3 = d2
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	d4 = fB - fC
	if d4 != 0 {
		d6 = d4
		goto bO
	}
	bB = 1
	d5 = d3 - bB
	if d5 != 0 {
		bz = bz + bB
		bA = bA + bB
		d3 = d5
		goto bP
	}
	goto bN
aj:
	eb = 1
	ec = l1 - eb
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aQ = l2
	bC = bP
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fD != fE {
		goto bR
	}
	if ec != 0 {
		goto bS
	}
bT:
	eg = 0
bU:
	if eg == 0 {
		ej = 0 - bC
		goto al
	}
bR:
	eh = 4
	ei = bC - eh
	if 3 < ea+4+ei {
		aQ = aQ + eh
		bC = ei
		goto bQ
	}
	goto ak
bS:
	bD = l0 + eb
	bE = aQ + 1
	ed = ec
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	ee = fF - fG
	if ee != 0 {
		eg = ee
		goto bU
	}
	bF = 1
	ef = ed - bF
	if ef != 0 {
		bD = bD + bF
		bE = bE + bF
		ed = ef
		goto bV
	}
	goto bT
ac:
	bI = l0
	bJ = l1
	em = el
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*int32)(unsafe.Add(a, uint32(l+fH<<2))) = bJ
	bK = 1
	en = bI + bK
	eo = em - bK
	if eo != 0 {
		bI = en
		bJ = bJ - bK
		em = eo
		goto bW
	}
	bL = en
	goto ad
bX:
	k = et
	goto a
r:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	fR = *(*int32)(unsafe.Add(a, uint32(l+fQ<<2)))
	eB = ar + fR
	eC = eB + l1
	if uint32(eC) <= uint32(ev) {
		ar = eB
		ew = eC
		goto af
	}
	goto bX
ag:
	bM = l0
	bN = ar
	ex = l1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ey = fO - fP
	if ey != 0 {
		eA = ey
		goto ah
	}
	bO = 1
	ez = ex - bO
	if ez != 0 {
		bM = bM + bO
		bN = bN + bO
		ex = ez
		goto bY
	}
	goto s
	goto s
}
func Fn9363(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, EV, EW, EX, EY, EZ, W, E0, E1, E2, E3, E4, E5, E6, E7, E8 int32
	var E9, Fa, Fb, Fc, Fd, Fe, Ff, d, uB, uC, m0, m1, f5, f6, ho, cD int32
	var f7, cE, m2, b7, X, A, B, Fg, Fh, Fi, Fj, Fk, Fl, Fm, e, Fn int32
	var Fo, m3, Fp, b, hp, Fq, uD, uE, hq, hr, hs, Fr, uF, m4, db, Fs int32
	var Ft, eJ, f8, f9, b8, m5, Fu, uG, m6, m7, m8, m9, na, nb, nc, nd int32
	var ne, nf, ht, ng, Fv, uH, Fw, Fx, uI, aZ, nh, ni, nj, nk, nl, nm int32
	var Fy, uJ, uK, uL, uM, uN, uO, dc, dd, de, df, hu, Fz, nn, FA, uP int32
	var hv, eK, aq, FB, uQ, FC, FD, FE, FF, aB, FG, hw, FH, uR, uS, hx int32
	var hy, FI, uT, uU, uV, no, uW, uX, FJ, uY, uZ, ga, gb, cF, FK, FL int32
	var cG, FM, u0, FN, u1, u2, FO, FP, u3, u4, gc, hz, FQ, FR, FS, b9 int32
	var u5, FT, cH, FU, u6, hA, u7, FV, FW, u8, np, nq, nr, FX, u9, FY int32
	var FZ, F0, F1, F2, F3, F4, va, F5, F6, F7, F8, F9, Ga, Gb, vb, Gc int32
	var Gd, eL, ns, Ge, vc, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, vd, Gn, Go int32
	var Gp, Gq, Gr, Gs, Gt, a0, aQ, aK, Gu, hB, Gv, ve, Gw, Gx, nt, nu int32
	var nv, gd, nw, vf, Gy, vg, vh, hC, vi, Gz, GA, nx, ny, GB, vj, nz int32
	var vk, GC, vl, GD, vm, cI, hD, eM, dg, cJ, dh, cK, ca, aR, GE, vn int32
	var GF, vo, nA, GG, hE, hF, hG, GH, GI, GJ, vp, GK, vq, GL, GM, hH int32
	var hI, hJ, hK, hL, GN, nB, GO, GP, GQ, GR, GS, eN, GT, GU, GV, GW int32
	var GX, GY, hM, nC, nD, nE, nF, vr, GZ, G3, G4, G5, G6, G7, G8, vs int32
	var G9, vt, di, vu, Ha, Hb, nG, vv, vw, hN, Hc, vx, Hd, He, vy, dj int32
	var Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, eO, Hn, Ho, Hp, vz, Hq, vA, Hr int32
	var nH, nI, nJ, vB, vC, O, Hs, cb, aF, Ht, vD, Hu, Hv, Hw, Hx, Hy int32
	var hO, Hz, HA, HB, HC, hP, nK, nL, nM, HD, HE, HF, HG, HH, HI, HJ int32
	var HK, vE, HL, HM, vF, HN, HO, HP, HQ, HR, HS, HT, hQ, HU, HV, HW int32
	var vG, HX, hR, HY, nN, HZ, vH, H0, bk, hS, hT, hU, H1, hV, H2, H3 int32
	var H4, H5, H6, eP, H7, H8, H9, Ia, Ib, Ic, hW, nO, nP, nQ, vI, nR int32
	var Id, Ie, If, Ig, Ih, Ii, Ij, vJ, Ik, vK, dk, vL, Il, Im, nS, vM int32
	var vN, hX, In, vO, Io, Ip, vP, dl, Iq, Ir, Is, It, Iu, Iv, Iw, Ix int32
	var eQ, Iy, Iz, IA, vQ, IB, eR, IC, ID, vR, IE, IF, eS, hY, hZ, dm int32
	var IG, nT, IH, II, IJ, IK, IL, h0, IM, IN, IO, IP, h1, h2, nU, vS int32
	var IQ, IR, IS, IT, IU, IV, IW, vT, IX, vU, dn, vV, IY, IZ, nV, vW int32
	var vX, h3, I0, vY, vZ, I1, I2, v0, nW, I3, I4, I5, I6, I7, I8, I9 int32
	var h4, Ja, Jb, Jc, Jd, Je, v1, h5, ge, gf, Jf, nX, Jg, Jh, Ji, Jj int32
	var Jk, eT, Jl, Jm, Jn, Jo, Jp, Jq, h6, nY, nZ, n0, n1, v2, Jr, Js int32
	var Jt, Ju, Jv, Jw, Jx, v3, Jy, v4, do, v5, Jz, JA, n2, v6, v7, h7 int32
	var JB, v8, JC, JD, v9, dp, JE, JF, JG, JH, JI, JJ, JK, JL, eU, JM int32
	var JN, JO, wa, JP, gg, JQ, JR, JS, JT, JU, JV, h8, JW, JX, JY, JZ int32
	var h9, n3, n4, n5, J0, J1, J2, J3, J4, J5, J6, J7, wb, J8, J9, wc int32
	var Ka, Kb, Kc, Kd, Ke, Kf, Kg, ia, Kh, Ki, Kj, wd, Kk, ib, Kl, Km int32
	var we, Kn, ic, id, gh, cL, cM, cN, cO, cP, Ko, Kp, Kq, bl, Kr, wf int32
	var wg, Ks, Kt, Ku, Kv, wh, Kw, Kx, gi, ie, Ky, Kz, KA, ig, gj, n6 int32
	var wi, ih, ii, ij, ik, il, im, in, io, ip, gk, iq, ir, KB, KC, KD int32
	var is, it, gl, iu, iv, iw, ix, iy, iz, iA, iB, iC, KE, wj, wk, gm int32
	var n7, wl, wm, wn, iD, n8, n9, oa, ob, oc, od, KF, KG, KH, iE, iF int32
	var iG, KI, KJ, eV, gn, oe, iH, iI, iJ, iK, iL, iM, iN, iO, iP, KK int32
	var KL, iQ, KM, KN, KO, wo, KP, wp, KQ, wq, wr, dq, of, eW, dr, cQ int32
	var ds, cR, cc, cd, aL, aM, aN, KR, ws, gp, iR, KS, wt, KT, KU, iS int32
	var iT, iU, KV, KW, KX, wu, KY, wv, KZ, K0, iV, iW, iX, iY, iZ, K1 int32
	var og, K2, K3, K4, K5, K6, eX, K7, K8, K9, La, Lb, Lc, i0, oh, oi int32
	var oj, ok, ww, Ld, Le, Lf, Lg, Lh, Li, Lj, wx, Lk, wy, dt, wz, Ll int32
	var Lm, ol, wA, wB, i1, Ln, wC, Lo, Lp, wD, du, Lq, Lr, Ls, Lt, Lu int32
	var Lv, Lw, Lx, eY, Ly, Lz, LA, wE, LB, wF, om, on, oo, wG, wH, P int32
	var LC, aC, aD, LD, wI, LE, LF, LG, LH, LI, i2, LJ, LK, LL, LM, i3 int32
	var op, oq, or, LN, LO, LP, LQ, LR, LS, LT, LU, wJ, LV, LW, wK, LX int32
	var LY, LZ, L0, L2, L6, L9, i4, Ma, Mb, Mc, wL, Md, i5, Me, os, Mf int32
	var wM, Mg, Y, i6, i7, i8, Mh, i9, Mi, Mj, Mk, Ml, Mm, eZ, Mn, Mo int32
	var Mp, Mq, Mr, Ms, ja, ot, ou, ov, wN, ow, Mt, Mu, Mv, Mw, Mx, My int32
	var Mz, wO, MA, wP, dv, wQ, MB, MC, ox, wR, wS, jb, MD, wT, ME, MF int32
	var wU, dw, MG, MH, MI, MJ, MK, ML, MM, MN, e0, MO, MP, MQ, wV, MR int32
	var e1, MS, MT, wW, MU, MV, gq, jc, jd, dx, MW, oy, MX, MY, MZ, M0 int32
	var M1, je, M2, M3, M4, M5, jf, jg, oz, wX, M6, M7, M8, M9, Na, Nb int32
	var Nc, wY, Nd, wZ, dy, w0, Ne, Nf, oA, w1, w2, jh, Ng, w3, w4, Nh int32
	var Ni, w5, oB, Nj, Nk, Nl, Nm, Nn, No, Np, ji, Nq, Nr, Ns, Nt, Nu int32
	var w6, gr, gs, gt, Nv, oC, Nw, Nx, Ny, Nz, NA, e2, NB, NC, ND, NE int32
	var NF, NG, jj, oD, oE, oF, oG, w7, NH, NI, NJ, NK, NL, NM, NN, w8 int32
	var NO, w9, dz, xa, NP, NQ, oH, xb, xc, jk, NR, xd, NS, NT, xe, dA int32
	var NU, NV, NW, NX, NY, NZ, N0, N1, e3, N2, N3, N4, xf, N5, e4, N6 int32
	var xg, N7, N8, N9, Oa, Ob, jl, Oc, Od, Oe, Of, jm, oI, oJ, oK, Og int32
	var Oh, Oi, Oj, Ok, Ol, Om, On, xh, Oo, Op, xi, Oq, Or, Os, Ot, Ou int32
	var Ov, Ow, jn, Ox, Oy, Oz, xj, OA, jo, OB, OC, xk, OD, jp, jq, jr int32
	var OE, js, OF, OG, OH, OI, OJ, e5, OK, OL, OM, ON, OO, OP, jt, oL int32
	var oM, oN, xl, oO, OQ, OR, OS, OT, OU, OV, OW, xm, OX, xn, dB, xo int32
	var OY, OZ, oP, xp, xq, ju, O0, xr, O1, O2, xs, dC, O3, O4, O5, O6 int32
	var O7, O8, O9, Pa, e6, Pb, Pc, Pd, xt, Pe, e7, Pf, Pg, xu, Ph, jv int32
	var jw, cS, cT, cU, cV, cW, cX, Pi, Pj, Pk, bm, Pl, xv, gu, oQ, Pm int32
	var Pn, Po, Pp, Pq, Pr, jx, Ps, Pt, Pu, Pv, jy, oR, oS, oT, Pw, Px int32
	var Py, Pz, PA, PB, PC, PD, xw, PE, PF, xx, PG, PH, PI, PJ, PK, PL int32
	var PM, jz, PN, PO, PP, xy, PQ, jA, PR, PS, xz, PT, PU, PV, PW, PX int32
	var jB, PY, PZ, P0, P1, jC, oU, oV, oW, P2, P3, P4, P5, P6, P7, P8 int32
	var P9, xA, Qa, Qb, xB, Qc, Qd, Qe, Qf, Qg, Qh, Qi, jD, Qj, Qk, Ql int32
	var xC, Qm, gv, Qn, Qo, xD, Qp, jE, jF, gw, gx, gy, Qq, jG, Qr, Qs int32
	var Qt, Qu, Qv, ce, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, jH, oX, oY int32
	var oZ, o0, o1, o2, o3, xE, QF, QG, QH, QI, QJ, QK, QL, xF, QM, xG int32
	var dD, xH, QN, QO, o4, xI, xJ, jI, QP, xK, QQ, QR, xL, bn, QS, QT int32
	var QU, QV, QW, QX, QY, QZ, cf, Q0, Q1, Q2, xM, Q3, cg, Q4, Q5, xN int32
	var gz, xO, Q6, o5, jJ, Q7, o6, Q8, xP, Q9, o7, xQ, xR, xS, Ra, Rb int32
	var o8, Rc, Rd, xT, jK, jL, o9, pa, pb, Re, Rf, Rg, Rh, Ri, Rj, e8 int32
	var Rk, Rl, Rm, Rn, Ro, Rp, pc, xU, xV, cY, jM, jN, Rq, Rr, Rs, Rt int32
	var Ru, Rv, Rw, pd, Rx, xW, gA, cZ, Ry, xX, dE, xY, e9, Rz, RA, pe int32
	var xZ, x0, jO, RB, x1, RC, RD, x2, RE, RF, x3, gB, jP, RG, x4, x5 int32
	var RH, RI, x6, pf, pg, ph, RJ, x7, RK, RL, RM, RN, RO, RP, RQ, x8 int32
	var RR, RS, RT, RU, RV, RW, RX, x9, RY, RZ, pi, R0, ya, yb, R1, R2 int32
	var R3, R4, R5, R6, R7, R8, yc, R9, Sa, Sb, Sc, Sd, yd, Se, Sf, ye int32
	var yf, yg, yh, Sg, Sh, Si, Sj, Sk, Sl, fa, Sm, Sn, So, Sp, Sq, pj int32
	var Sr, yi, yj, yk, pk, pl, pm, jQ, gC, pn, yl, I, ym, dF, dG, dH int32
	var dI, K, Ss, T, U, St, yn, Su, Sv, Sw, Sx, Sy, jR, Sz, SA, SB int32
	var SC, jS, po, pp, pq, SD, SE, SF, SG, SH, SI, SJ, SK, yo, SL, SM int32
	var yp, SN, SO, SP, SQ, SR, SS, ST, jT, SU, SV, SW, yq, SX, jU, SY int32
	var yr, SZ, ys, S0, jV, gD, jW, S1, jX, S2, S3, S4, S5, S6, fb, S7 int32
	var S8, S9, Ta, Tb, Tc, jY, pr, ps, pt, yt, pu, Td, Te, Tf, Tg, Th int32
	var Ti, Tj, yu, Tk, yv, dJ, yw, Tl, Tm, pv, yx, yy, jZ, Tn, yz, To int32
	var Tp, yA, dK, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, fc, Ty, Tz, TA, yB int32
	var TB, bo, TC, j0, TD, TE, pw, yC, j1, TF, TG, px, TH, py, yD, yE int32
	var TI, yF, yG, yH, Z, fd, gE, gF, ar, TJ, yI, TK, TL, yJ, TM, TN int32
	var j2, TO, pz, TP, yK, TQ, gG, j3, j4, j5, c0, ch, a1, a2, TR, pA int32
	var TS, TT, TU, TV, TW, ci, TX, TY, TZ, T0, T1, T2, T3, T4, T5, j6 int32
	var pB, pC, pD, pE, pF, pG, pH, yL, T6, T7, T8, T9, Ua, Ub, Uc, yM int32
	var Ud, yN, dL, yO, Ue, Uf, pI, yP, yQ, j7, Ug, yR, Uh, Ui, yS, bp int32
	var Uj, Uk, Ul, Um, Un, Uo, Up, Uq, cj, Ur, Us, Ut, yT, Uu, fe, Uv int32
	var Uw, yU, Ux, j8, gH, ff, Uy, pJ, yV, Uz, UA, UB, UC, UD, gI, UE int32
	var UF, UG, UH, UI, j9, pK, pL, yW, pM, UJ, UK, UL, UM, UN, UO, UP int32
	var yX, UQ, yY, dM, yZ, UR, US, pN, y0, y1, ka, UT, y2, UU, UV, y3 int32
	var fg, UW, UX, UY, UZ, U0, U1, U2, U3, gJ, U4, U5, U6, y4, U7, kb int32
	var U8, U9, Va, dN, Vb, y5, Vc, Vd, Ve, Vf, y6, gK, kc, pO, Vg, pP int32
	var pQ, Vh, pR, pS, kd, ke, kf, Vi, Vj, Vk, Vl, kg, kh, Vm, Vn, Vo int32
	var y7, y8, y9, za, Vp, zb, Vq, Vr, Vs, pT, zc, zd, Vt, ze, Vu, Vv int32
	var pU, Vw, zf, ki, kj, kk, kl, km, Vx, pV, Vy, Vz, VA, VB, VC, fh int32
	var VD, VE, VF, VG, VH, VI, kn, pW, pX, pY, pZ, zg, VJ, VK, VL, VM int32
	var VN, VO, VP, zh, VQ, zi, dO, zj, VR, VS, p0, zk, zl, ko, VT, zm int32
	var VU, VV, zn, dP, VW, VX, VY, VZ, V0, V1, V2, V3, fi, V4, V5, V6 int32
	var zo, V7, bq, V8, kp, V9, Wa, p1, zp, kq, p2, p3, Wb, p4, Wc, p5 int32
	var zq, zr, Wd, zs, zt, zu, gL, kr, ks, p6, p7, We, zv, Wf, Wg, zw int32
	var Wh, Wi, zx, zy, zz, kt, zA, gM, gN, gO, gP, ck, Wj, zB, Wk, ku int32
	var kv, Wl, Wm, kw, Wn, Wo, Wp, zC, Wq, zD, Wr, Ws, kx, ky, kz, kA int32
	var kB, Wt, p8, Wu, Wv, Ww, Wx, Wy, fj, Wz, WA, WB, WC, WD, WE, kC int32
	var p9, qa, qb, qc, zE, WF, WG, WH, WI, WJ, WK, WL, zF, WM, zG, dQ int32
	var zH, WN, WO, qd, zI, zJ, kD, WP, zK, WQ, WR, zL, dR, WS, WT, WU int32
	var WV, WW, WX, WY, WZ, fk, W0, W1, W2, zM, W3, zN, qe, qf, qg, gQ int32
	var qh, W4, W5, W6, W7, W8, W9, kE, Xa, Xb, Xc, Xd, kF, qi, qj, qk int32
	var Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl, zO, Xm, Xn, zP, Xo, Xp, Xq, Xr int32
	var Xs, Xt, Xu, kG, Xv, Xw, Xx, zQ, Xy, kH, Xz, ql, XA, zR, XB, c1 int32
	var kI, kJ, kK, kL, kM, dS, dT, dU, XC, XD, XE, dV, XF, XG, zS, XH int32
	var kN, kO, fl, kP, fm, fn, XI, kQ, XJ, XK, XL, XM, XN, br, XO, XP int32
	var XQ, XR, XS, XT, XU, XV, XW, XX, kR, qm, qn, qo, qp, qq, qr, qs int32
	var qt, zT, XY, XZ, X0, X1, X2, X3, X4, zU, X5, zV, dW, zW, X6, X7 int32
	var qu, zX, zY, kS, X8, zZ, X9, Ya, z0, a3, Yb, Yc, Yd, Ye, Yf, Yg int32
	var Yh, Yi, bs, Yj, Yk, Yl, z1, Ym, dX, Yn, z2, Yo, z3, Yp, Yq, z4 int32
	var Yr, Ys, kT, kU, fo, gR, Yt, qv, Yu, Yv, Yw, Yx, Yy, kV, Yz, YA int32
	var YB, YC, kW, kX, qw, z5, YD, YE, YF, YG, YH, YI, YJ, z6, YK, z7 int32
	var dY, z8, YL, YM, qx, z9, Aa, kY, YN, Ab, Ac, YO, YP, Ad, qy, YQ int32
	var YR, YS, YT, YU, YV, YW, kZ, YX, YY, YZ, Y0, Y1, Ae, k0, k1, k2 int32
	var Y2, qz, Y3, Y4, Y5, Y6, Y7, fp, Y8, Y9, Za, Zb, Zc, Zd, k3, qA int32
	var qB, qC, qD, Af, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Ag, Zl, Ah, dZ, Ai int32
	var Zm, Zn, qE, Aj, Ak, k4, Zo, Al, Zp, Zq, Am, d0, Zr, Zs, Zt, Zu int32
	var Zv, Zw, Zx, Zy, fq, Zz, ZA, ZB, An, ZC, Ao, k5, k6, k7, gS, cl int32
	var gT, cm, d1, cn, fr, co, cp, cq, Q, ZD, ZE, k8, k9, la, ZF, ZG int32
	var ZH, Ap, ZI, Aq, ZJ, ZK, lb, lc, ld, le, lf, ZL, qF, ZM, ZN, ZO int32
	var ZP, ZQ, fs, ZR, ZS, ZT, ZU, ZV, ZW, lg, qG, qH, qI, qJ, Ar, ZX int32
	var ZY, ZZ, Z0, Z1, Z2, Z3, As, Z4, At, d2, Au, Z5, Z6, qK, Av, Aw int32
	var lh, Z7, Ax, Z8, Z9, Ay, d3, aaa, aab, aac, aad, aae, aaf, aag, aah, ft int32
	var aai, aaj, aak, Az, aal, AA, AB, AC, AD, AE, fu, c2, aam, AF, aan, AG int32
	var AH, aao, li, d4, d5, fv, aap, lj, aaq, aar, aas, aat, aau, d6, aav, aaw int32
	var aax, aay, aaz, aaA, aaB, qL, qM, AI, lk, qN, qO, qP, aaC, aaD, aaE, aaF int32
	var aaG, aaH, aaI, AJ, aaJ, AK, d7, AL, aaK, aaL, qQ, AM, AN, ll, aaM, AO int32
	var aaN, aaO, AP, c3, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, d8, aaX, aaY, aaZ int32
	var AQ, aa0, at, aa1, AR, aa2, AS, aa3, gU, aa4, aa5, aa6, lm, gV, aa7, AT int32
	var gW, AU, qR, AV, AW, AX, AY, AZ, A0, A1, au, A2, av, aw, aE, A3 int32
	var qS, A4, ax, A5, J, A6, A7, aa8, qT, qU, aa9, qV, qW, gX, A8, qX int32
	var gY, qY, H, aG, ay, aH, aba, abb, ln, abc, lo, abd, qZ, lp, A9, q0 int32
	var q1, lq, abe, abf, Ba, q2, fw, lr, abg, q3, Bb, ls, gZ, Bc, q4, Bd int32
	var abh, Be, lt, abi, q5, q6, q7, g0, abj, lu, abk, Bf, lv, abl, Bg, abm int32
	var q8, lw, abn, d9, q9, Bh, ra, abo, abp, lx, abq, rb, Bi, Bj, Bk, rc int32
	var rd, abr, Bl, abs, abt, abu, abv, abw, abx, aby, Bm, abz, abA, abB, abC, abD int32
	var abE, abF, Bn, abG, abH, fx, re, abI, Bo, abJ, abK, abL, abM, abN, abO, abP int32
	var abQ, Bp, abR, abS, abT, abU, abV, abW, abX, cr, cs, ct, abY, rf, rg, abZ int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, ab0, Bq int32
	var ab1, ab2, ab3, ab4, ab5, ab6, ab7, Br, ab8, ab9, aca, acb, acc, acd, ace, Bs int32
	var acf, acg, rh, ach, Bt, Bu, aci, acj, ack, acl, acm, acn, aco, acp, Bv, acq int32
	var acr, acs, act, acu, acv, acw, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, acx, Bw, acy, Bx, V, aa, ab, ac, ad, ae, af, ag int32
	var ah, L, ai, aj, ak, al, acz, acA, acB, By, Bz, acC, cu, acD, acE, acF int32
	var acG, acH, aI, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU int32
	var acV, BA, fy, ea, fz, eb, ec, az, ed, ri, fA, g1, G, BB, ee, acW int32
	var acX, acY, acZ, ac0, ac1, ac2, aA, ac3, ac4, BC, ac5, ef, C, ac6, eg, rj int32
	var ac7, BD, BE, lM, eh, aO, E, D, aS, ac8, ac9, fB, ei, BF, cv, ada int32
	var adb, BG, BH, rk, rl, rm, rn, ro, rp, rq, rr, adc, BI, add, ade, BJ int32
	var BK, rs, rt, BL, lN, R, adf, BM, lO, g2, ru, BN, rv, adg, rw, rx int32
	var lP, lQ, adh, BO, BP, ry, rz, lR, BQ, BR, BS, BT, BU, lS, BV, BW int32
	var lT, BX, fC, rA, BY, BZ, B0, B1, rB, rC, adi, B2, B3, B4, B5, rD int32
	var B6, rE, rF, rG, rH, rI, B7, B8, B9, lU, c4, rJ, rK, lV, rL, adj int32
	var adk, fD, ej, Ca, cw, adl, adm, Cb, Cc, rM, rN, rO, rP, rQ, rR, lW int32
	var lX, adn, ado, Cd, adp, lY, adq, rS, lZ, Ce, Cf, Cg, Ch, c5, g3, Ci int32
	var Cj, Ck, adr, ads, fE, fF, Cl, cx, adt, adu, Cm, Cn, g4, g5, g6, g7 int32
	var g8, g9, adv, adw, adx, Co, rT, c6, l1, rU, l2, ha, ady, Cp, fG, ek int32
	var l3, adz, adA, fH, Cq, hb, el, Cr, Cs, rV, rW, rX, rY, rZ, r0, adB int32
	var adC, adD, Ct, Cu, Cv, r1, l4, Cw, bt, adE, l5, r2, r3, l6, Cx, l7 int32
	var l8, adF, em, adG, adH, adI, Cy, adJ, adK, Cz, adL, adM, r4, CA, CB, CC int32
	var r5, r6, CD, adN, r7, adO, r8, r9, sa, CE, CF, sb, CG, sc, bu, bv int32
	var CH, CI, l9, sd, CJ, se, sf, CK, CL, CM, sg, CN, CO, CP, hc, ma int32
	var mb, en, sh, adP, adQ, adR, hd, CQ, adS, fI, mc, he, CR, CS, fJ, CT int32
	var si, sj, CU, sk, CV, CW, sl, sm, sn, so, sp, sq, sr, ss, st, su int32
	var sv, adT, CX, adU, adV, adW, adX, adY, adZ, ad0, CY, ad1, ad2, ad3, ad4, ad5 int32
	var ad6, ad7, CZ, ad8, ad9, fK, sw, aea, C0, aeb, aec, aed, aee, aef, aeg, aeh int32
	var aei, C1, aej, aek, ael, aem, aen, aeo, aep, sx, sy, sz, sA, sB, sC, sD int32
	var sE, sF, sG, sH, sI, aeq, C2, aer, aes, aet, aeu, aev, aew, aex, C3, aey int32
	var aez, aeA, aeB, aeC, aeD, aeE, C4, aeF, aeG, fL, sJ, aeH, C5, aeI, aeJ, aeK int32
	var aeL, aeM, aeN, aeO, aeP, C6, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, sK, sL, sM int32
	var sN, sO, sP, C7, hf, sQ, sR, sS, sT, aeX, C8, C9, md, me, mf, Da int32
	var mg, Db, mh, mi, sU, bw, mj, sV, mk, sW, Dc, ml, mm, bx, aT, cy int32
	var mn, mo, fM, c7, eo, mp, mq, mr, ms, mt, mu, aeY, Dd, c8, cz, mv int32
	var aeZ, ae0, sX, ep, hg, c9, ae1, ae2, De, sY, sZ, s0, s1, s2, s3, s4 int32
	var s5, ae3, ae4, ae5, Df, s6, s7, Dg, aP, ae6, Dh, da, hh, ae7, ae8, s8 int32
	var hi, hj, eq, s9, ta, tb, tc, td, te, ae9, afa, afb, Di, tf, mw, tg int32
	var fN, afc, Dj, mx, th, ti, Dk, my, afd, hk, afe, Dl, Dm, aff, Dn, afg int32
	var afh, Do, afi, Dp, Dq, mz, tj, Dr, Ds, afj, Dt, afk, tk, afl, Du, tl int32
	var tm, tn, to, mA, mB, Dv, mC, tp, by, Dw, Dx, Dy, tq, mD, Dz, tr int32
	var DA, ts, tt, tu, DB, DC, DD, tv, DE, mE, DF, DG, DH, DI, DJ, DK int32
	var tw, mF, DL, tx, DM, DN, DO, DP, ty, tz, tA, tB, mG, tC, tD, tE int32
	var DQ, mH, DR, tF, mI, mJ, afm, hl, afn, DS, DT, DU, DV, tG, afo, hm int32
	var afp, afq, DW, DX, tH, afr, DY, mK, mL, DZ, tI, afs, D0, aft, tJ, tK int32
	var D1, D2, afu, tL, tM, tN, tO, tP, tQ, afv, D3, D4, D5, D6, D7, D8 int32
	var D9, Ea, tR, tS, tT, Eb, tU, Ec, tV, tW, Ed, Ee, tX, Ef, tY, Eg int32
	var Eh, tZ, t0, Ei, Ej, Ek, t1, t2, El, Em, t3, En, t4, t5, Eo, t6 int32
	var t7, afw, er, es, et, fO, eu, fP, ev, ew, fQ, fR, ex, fS, ey, fT int32
	var fU, ez, eA, fV, fW, fX, eB, eC, fY, fZ, f0, f1, eD, eE, f2, eF int32
	var eG, afx, Ep, afy, afz, afA, afB, afC, afD, afE, Eq, afF, afG, afH, afI, afJ int32
	var afK, afL, Er, afM, afN, t8, afO, Es, Et, afP, afQ, afR, afS, afT, afU, afV int32
	var afW, Eu, afX, afY, afZ, af0, af1, af2, af3, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, af4, af5, af6, af7, af8, af9, aJ, aga int32
	var agb, agc, mM, mN, t9, ua, ub, uc, ud, ue, uf, ug, uh, mO, ui, uj int32
	var uk, ul, agd, Ev, Ew, Ex, um, Ey, Ez, age, un, EA, uo, EB, EC, up int32
	var ED, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, agf, agg, agh, agi, agj, agk, am, agl, agm, agn int32
	var EE, ago, agp, cA, b4, EF, EG, uq, EH, ur, mP, agq, EI, us, agr, ags int64
	var EJ, aU, aV, EK, agt, agu, agv, agw, agx, aW, agy, EL, mQ, mR, mS, mT int64
	var ut, uu, mU, mV, an, z, EM, agz, agA, agB, agC, EN, agD, agE, agF, agG int64
	var agH, EO, agI, aX, f3, agJ, agK, agL, agM, uv, uw, N, f4, EP, agN, cB int64
	var agO, agP, agQ, agR, agS, agT, EQ, agU, agV, agW, agX, agY, agZ, ag0, ag1, ag2 int64
	var aY, cC, ag3, ag4, ag5, ag6, ag7, ag8, ag9, aha, hn, S, ER, ahb, ahc, ahd int64
	var ahe, ES, ahf, as, ahg, ahh, ahi, ET, EU, mW, mX, bi, bj, ao, ap, mY int64
	var mZ, ux, uy, eH, eI, b5, b6, uz, uA, x, y int64
	_, _, _, _, _, _, _ = Gf, R1, abJ, aci, aeb, aeI, afP
	F = 0
	EE = 0
	EV = m.G1
	if EV == 2 {
		goto aK
	}
	d = l0
	uB = F
	uC = F
	m0 = F
	m1 = F
	f5 = F
	f6 = F
	ho = F
	cD = F
	f7 = F
	cE = F
	m2 = F
	b7 = F
	X = F
	A = F
	B = F
	cA = EE
	b4 = EE
aL:
	Fg = m.G1
	if Fg == 2 {
		goto aM
	}
	e = F
aN:
	Fn = m.G1
	if Fn == 0 {
		goto aO
	}
	b = uB
	hp = uC
aP:
	Fq = m.G1
	if Fq == 0 {
		goto aQ
	}
	hq = hp
	hr = m0
	hs = m1
aR:
	Fr = m.G1
	if Fr == 0 {
		goto aS
	}
	nb = hq
	nc = hr
	nd = hs
	ne = f5
	nf = f6
	ht = ho
	ng = f7
aT:
	Fv = m.G1
	uH = 0
	if base.B2i32(Fv == uH)|base.B2i32(e == uH) != 0 {
		goto aU
	}
	uI = nb
aV:
	aZ = uI
	nh = nc
	ni = nd
	nj = ne
	nk = nf
	nl = ht
	nm = ng
p:
	Fy = m.G1
	if Fy == 0 {
		goto aW
	}
	uM = nh
aX:
	uN = aZ
	uO = uM
	dc = ni
	dd = nj
	de = nk
	df = nl
	hu = nm
aY:
	Fz = m.G1
	if Fz == 0 {
		goto aZ
	}
	hv = uN
	eK = uO
	aq = m2
a0:
	FB = m.G1
	if base.B2i32(FB == 0)|base.B2i32(e == 1) != 0 {
		goto a1
	}
a2:
	FD = m.G1
	if base.B2i32(FD == 0)|base.B2i32(e == 2) != 0 {
		goto a3
	}
	aB = hu
a4:
	FG = m.G1
	if FG != 0 {
		goto a5
	}
	hw = base.B2i32(aB == 0)
a6:
	FH = m.G1
	if FH == 0 {
		goto a7
	}
	hx = hw
	hy = eK
a8:
	FI = m.G1
	if FI == 0 {
		goto a9
	}
	uU = hx
	uV = hy
ba:
	no = uU
	uW = uV
	uX = dc
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	FJ = m.G1
	if FJ == 0 {
		goto bc
	}
	ga = no
	gb = uW
	cF = uX
bd:
	FK = m.G1
	if FK == 0 {
		goto be
	}
	gc = ga
	hz = gb
bf:
	FQ = m.G1
	if base.B2i32(FQ == 0)|base.B2i32(e == 3) != 0 {
		goto bg
	}
bh:
	FS = m.G1
	if FS == 0 {
		a0 = gc
		aQ = hz
		aK = cF
		goto b
	}
	b9 = gc
	u5 = hz
bi:
	FT = m.G1
	if FT == 0 {
		goto bj
	}
	np = b9
	nq = u5
	nr = cF
bk:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(e == 4) != 0 {
		goto bl
	}
bm:
	Gt = m.G1
	if Gt == 0 {
		goto bn
	}
	a0 = np
	aQ = nq
	aK = nr
b:
	Gu = m.G1
	if Gu != 0 {
		goto bo
	}
	hB = b + 432
bp:
	Gv = m.G1
	if base.B2i32(Gv == 0)|base.B2i32(e == 5) != 0 {
		goto bq
	}
br:
	Gx = m.G1
	if Gx == 0 {
		goto bs
	}
	cI = hB
	hD = aQ
	eM = aK
	dg = dd
	cJ = de
	dh = df
	cK = cD
	ca = cE
	aR = b7
bt:
	GE = m.G1
	if hD != 0 {
		goto bu
	}
	vn = 1
bv:
	if vn != 0 {
		goto bw
	}
	ih = cI
	ii = hD
	ij = eM
	ik = dg
	il = cJ
	im = dh
	in = cK
	io = aB
	ip = ca
	gk = aq
	iq = aR
	ir = X
	mQ = cA
	mR = b4
bx:
	KB = m.G1
	if base.B2i32(KB == 0)|base.B2i32(e == 14) != 0 {
		goto by
	}
bz:
	KD = m.G1
	if KD == 0 {
		k5 = ih
		k6 = ii
		k7 = ij
		gS = ik
		cl = il
		gT = im
		cm = in
		d1 = io
		cn = ip
		fr = gk
		co = iq
		cp = ir
		cq = A
		Q = B
		hn = mQ
		S = mR
		goto q
	}
	is = ih
	it = ii
	gl = ij
	iu = ik
	iv = il
	iw = im
	ix = in
	iy = io
	iz = ip
	iA = gk
	iB = iq
	iC = ir
	mS = mQ
	mT = mR
r:
	KE = m.G1
	if KE == 0 {
		goto bA
	}
	wk = gl
bB:
	gm = is
	n7 = it
	wl = wk
	wm = iu
	wn = iv
	iD = iw
	n8 = ix
	n9 = iy
	oa = iz
	ob = iA
	oc = iB
	od = iC
	ut = mS
	uu = mT
bC:
	KF = m.G1
	if KF == 0 {
		goto bD
	}
	iE = wl
	iF = wm
	iG = wn
bE:
	KI = m.G1
	if base.B2i32(KI == 0)|base.B2i32(e == 15) != 0 {
		goto bF
	}
bG:
	eV = gm
	gn = n7
	oe = iE
	iH = iF
	iI = iG
	iJ = iD
	iK = n8
	iL = n9
	iM = oa
	iN = ob
	iO = oc
	iP = od
	mU = ut
	mV = uu
s:
	KK = m.G1
	if KK == 0 {
		goto bH
	}
	iQ = oe
bI:
	KM = m.G1
	if base.B2i32(KM == 0)|base.B2i32(e == 16) != 0 {
		goto bJ
	}
bK:
	KO = m.G1
	if KO == 0 {
		goto bL
	}
	wq = eV
	wr = gn
bM:
	dq = wq
	of = wr
	eW = iQ
	dr = iH
	cQ = iI
	ds = iJ
	cR = iK
	cc = iL
	cd = iM
	aL = iN
	aM = iO
	aN = iP
	an = mU
	z = mV
t:
	KR = m.G1
	if KR == 0 {
		goto bN
	}
	gp = dq
	iR = of
bO:
	KS = m.G1
	if gp != 0 {
		goto bP
	}
	wt = 1
bQ:
	if wt != 0 {
		goto bR
	}
	pk = gp
	pl = iR
	pm = eW
	jQ = dr
	gC = cQ
	pn = ds
	yl = cR
	I = cc
	ym = cd
	dF = aL
	dG = aM
	dH = aN
	dI = A
	K = B
	N = an
bS:
	Ss = m.G1
	if Ss == 0 {
		goto bT
	}
	T = yl
	U = ym
bU:
	St = m.G1
	if base.B2i32(St == 0)|base.B2i32(e == 30) != 0 {
		goto bV
	}
	jU = pk
bW:
	SY = m.G1
	if SY == 0 {
		goto bX
	}
	jV = pl
	gD = pm
	jW = pn
bY:
	S1 = m.G1
	if base.B2i32(S1 == 0)|base.B2i32(e == 31) != 0 {
		goto bZ
	}
	bo = jU
b0:
	TC = m.G1
	if TC == 0 {
		goto b1
	}
	Z = jV
	fd = gD
	gE = jQ
	gF = gC
	ar = jW
b2:
	TJ = m.G1
	if TJ|gF == 0 {
		goto b3
	}
	TK = m.G1
	if base.B2i32(TK == 0)|base.B2i32(e == 32) != 0 {
		goto b4
	}
b5:
	yJ = bo
b6:
	TM = m.G1
	if TM == 0 {
		goto b7
	}
	j2 = yJ
b8:
	TO = m.G1
	if TO == 0 {
		goto b9
	}
	gG = j2
	j3 = fd
	j4 = gE
	j5 = gF
	c0 = dF
	ch = dG
	a1 = dH
	a2 = dI
ca:
	TR = m.G1
	if base.B2i32(TR == 0)|base.B2i32(e == 33) != 0 {
		goto cb
	}
	fe = j4
cc:
	Uv = m.G1
	if Uv == 0 {
		goto cd
	}
	j8 = gG
	gH = j3
	ff = j5
ce:
	Uy = m.G1
	if base.B2i32(Uy == 0)|base.B2i32(e == 34) != 0 {
		goto cf
	}
	kb = j8
cg:
	U8 = m.G1
	if base.B2i32(U8 == 0)|base.B2i32(e == 35) != 0 {
		goto ch
	}
	dN = kb
ci:
	Vb = m.G1
	if Vb == 0 {
		goto cj
	}
	kd = gH
	ke = fe
	kf = ff
ck:
	Vi = m.G1
	if base.B2i32(Vi == 0)|base.B2i32(e == 36) != 0 {
		goto cl
	}
cm:
	Vk = m.G1
	if Vk == 0 {
		goto cn
	}
	kg = dN
	kh = kd
co:
	Vm = m.G1
	if base.B2i32(Vm == 0)|base.B2i32(e == 37) != 0 {
		goto cp
	}
cq:
	Vo = m.G1
	if Vo == 0 {
		goto cr
	}
	ki = kg
	kj = kh
	kk = ke
	kl = kf
	km = c0
cs:
	Vx = m.G1
	if base.B2i32(Vx == 0)|base.B2i32(e == 38) != 0 {
		goto ct
	}
	bq = ki
cu:
	V8 = m.G1
	if V8 == 0 {
		goto cv
	}
	gL = kj
	kr = kk
	ks = kl
	p6 = km
	p7 = ch
cw:
	We = m.G1
	if We|ks == 0 {
		goto cx
	}
	Wf = m.G1
	if base.B2i32(Wf == 0)|base.B2i32(e == 39) != 0 {
		goto cy
	}
cz:
	zw = bq
cA:
	Wh = m.G1
	if Wh == 0 {
		goto cB
	}
	zy = zw
cC:
	zz = zy
	kt = gL
	zA = kr
	gM = ks
	gN = p6
	gO = p7
	gP = a1
	ck = a2
cD:
	Wj = m.G1
	if Wj == 0 {
		goto cE
	}
	ku = zz
	kv = zA
cF:
	Wl = m.G1
	if Wl == 0 {
		goto cG
	}
	kw = ku
cH:
	Wn = m.G1
	if base.B2i32(Wn == 0)|base.B2i32(e == 40) != 0 {
		goto cI
	}
cJ:
	Wp = m.G1
	if Wp == 0 {
		goto cK
	}
	kx = kw
	ky = Z
	kz = kt
	kA = kv
	kB = ar
cL:
	Wt = m.G1
	if base.B2i32(Wt == 0)|base.B2i32(e == 41) != 0 {
		goto cM
	}
	zN = kA
cN:
	qe = kx
	qf = ky
	qg = kz
	gQ = zN
	qh = kB
cO:
	W4 = m.G1
	if base.B2i32(W4 == 0)|base.B2i32(e == 42) != 0 {
		goto cP
	}
	kH = qh
cQ:
	Xz = m.G1
	if Xz == 0 {
		goto cR
	}
	c1 = qe
	kI = qf
	kJ = qg
	kK = gM
	kL = T
	kM = U
	dS = gN
	dT = gO
	dU = gP
cS:
	XC = m.G1
	if base.B2i32(XC == 0)|base.B2i32(e == 43) != 0 {
		goto cT
	}
	dV = kI
cU:
	XF = m.G1
	if XF == 0 {
		goto cV
	}
	kN = kJ
	kO = gQ
	fl = kK
	kP = kH
	fm = kL
	fn = kM
cW:
	XI = m.G1
	if base.B2i32(XI == 0)|base.B2i32(e == 44) != 0 {
		goto cX
	}
	dX = dV
cY:
	Yn = m.G1
	if Yn == 0 {
		goto cZ
	}
	kT = c1
	kU = kN
	fo = kO
	gR = kP
c0:
	Yt = m.G1
	if base.B2i32(Yt == 0)|base.B2i32(e == 45) != 0 {
		goto c1
	}
c2:
	Y1 = m.G1
	if Y1 == 0 {
		goto c3
	}
	k0 = kT
	k1 = dX
	k2 = kU
c4:
	Y2 = m.G1
	if base.B2i32(Y2 == 0)|base.B2i32(e == 46) != 0 {
		goto c5
	}
	Ao = I
c6:
	k5 = k0
	k6 = k1
	k7 = k2
	gS = fo
	cl = fl
	gT = gR
	cm = fm
	d1 = Ao
	cn = fn
	fr = dS
	co = dT
	cp = dU
	cq = ck
	Q = K
	hn = N
	S = z
q:
	ZD = m.G1
	if ZD == 0 {
		goto c7
	}
	k8 = k5
	k9 = k6
	la = k7
c8:
	ZF = m.G1
	if base.B2i32(ZF == 0)|base.B2i32(e == 47) != 0 {
		goto c9
	}
da:
	ZH = m.G1
	if ZH == 0 {
		goto db
	}
	lb = k8
	lc = k9
	ld = la
	le = gS
	lf = gT
dc:
	ZL = m.G1
	if base.B2i32(ZL == 0)|base.B2i32(e == 48) != 0 {
		goto dd
	}
	AA = d1
de:
	AB = lb
	AC = lc
	AD = ld
	AE = le
	fu = lf
	c2 = AA
df:
	aam = m.G1
	if aam == 0 {
		goto dg
	}
	li = AB
	d4 = AC
	d5 = AD
	fv = AE
	as = hn
dh:
	aap = m.G1
	if base.B2i32(aap == 0)|base.B2i32(e == 49) != 0 {
		goto di
	}
	at = fr
dj:
	aa1 = m.G1
	if aa1 == 0 {
		goto dk
	}
	AY = li
	AZ = d4
	A0 = d5
	A1 = fv
	au = fu
	A2 = cm
	av = co
	aw = cp
	aE = cq
dl:
	A3 = AY
	qS = AZ
	A4 = A0
	ax = A1
	A5 = cl
	J = A2
	A6 = c2
	A7 = cn
dm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa8 = m.G1
	if aa8 == 0 {
		goto dn
	}
	gY = A3
	qY = qS
	H = A4
	aG = A5
	ay = A6
	aH = A7
do:
	aba = m.G1
	if aba == 0 {
		goto dp
	}
	rc = gY
	rd = qY
dq:
	abr = m.G1
	if base.B2i32(abr == 0)|base.B2i32(e == 50) != 0 {
		goto dr
	}
ds:
	abX = m.G1
	if abX == 0 {
		goto dt
	}
	cr = rc
	cs = rd
	ct = J
e:
	abY = m.G1
	if abY == 0 {
		goto du
	}
	rg = ax
dv:
	abZ = m.G1
	if abZ == 0 {
		V = cr
		aa = cs
		ab = H
		ac = rg
		ad = aG
		ae = au
		af = ct
		ag = ay
		ah = aH
		L = at
		ai = av
		aj = aw
		ak = aE
		al = Q
		ao = as
		ap = S
		goto g
	}
	ly = cr
	lz = cs
	lA = H
	lB = rg
	lC = aG
	lD = au
	lE = ct
	lF = ay
	lG = aH
	lH = at
	lI = av
	lJ = aw
	lK = aE
	lL = Q
	mW = as
	mX = S
u:
	ab0 = m.G1
	if base.B2i32(ab0 == 0)|base.B2i32(e == 51) != 0 {
		goto dw
	}
dx:
	acw = m.G1
	if acw == 0 {
		goto dy
	}
	a4 = ly
	a5 = lz
	a6 = lA
	a7 = lB
	a8 = lC
	a9 = lD
	ba = lE
	bb = lF
	bc = lG
	bd = lH
	be = lI
	bf = lJ
	bg = lK
	bh = lL
	bi = mW
	bj = mX
c:
	acx = m.G1
	if acx == 0 {
		goto dz
	}
	Bx = a4
dA:
	V = Bx
	aa = a5
	ab = a6
	ac = a7
	ad = a8
	ae = a9
	af = ba
	ag = bb
	ah = bc
	L = bd
	ai = be
	aj = bf
	ak = bg
	al = bh
	ao = bi
	ap = bj
g:
	acz = m.G1
	acA = m.G1
	if acA != 0 {
		goto dB
	}
	acB = int32(*(*uint8)(unsafe.Add(a, uint32(d+480))))
	By = base.B2i32(acB != 1)
dC:
	if By != 0 {
		goto dD
	}
	Bz = 1
dE:
	if Bz != 0 {
		goto dF
	}
	um = d
	Ey = b
	Ez = L
dG:
	age = m.G1
	if age == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	EW = m.G2
	EX = m.G2
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	*(*int32)(unsafe.Add(a, uint32(EW))) = EY - 80
	EZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(EZ)))
	E0 = *(*int32)(unsafe.Add(a, uint32(W)))
	E1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	E4 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	E5 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	E6 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	E7 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	E8 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	E9 = *(*int32)(unsafe.Add(a, uint32(W)+44))
	Fa = *(*int32)(unsafe.Add(a, uint32(W)+48))
	Fb = *(*int32)(unsafe.Add(a, uint32(W)+52))
	ago = *(*int64)(unsafe.Add(a, uint32(W)+56))
	agp = *(*int64)(unsafe.Add(a, uint32(W)+64))
	Fc = *(*int32)(unsafe.Add(a, uint32(W)+72))
	Fd = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Fe = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Ff = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d = E0
	uB = E1
	uC = Fe
	m0 = Ff
	m1 = E2
	f5 = E3
	f6 = E4
	ho = E5
	cD = E7
	f7 = E6
	cE = E8
	m2 = E9
	b7 = Fa
	X = Fb
	A = Fc
	B = Fd
	cA = ago
	b4 = agp
	goto aL
a:
	agf = m.G2
	agg = *(*int32)(unsafe.Add(a, uint32(agf)))
	*(*int32)(unsafe.Add(a, uint32(agg))) = w
	agh = m.G2
	agi = m.G2
	agj = *(*int32)(unsafe.Add(a, uint32(agi)))
	*(*int32)(unsafe.Add(a, uint32(agh))) = agj + 4
	agk = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(agk)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = t
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(am)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = v
	agl = m.G2
	agm = m.G2
	agn = *(*int32)(unsafe.Add(a, uint32(agm)))
	*(*int32)(unsafe.Add(a, uint32(agl))) = agn + 80
	m.StepsLeft = c
	return 0
aM:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	e = Fm
	goto aN
aO:
	Fo = m.G0
	m3 = Fo - 608
	m.G0 = m3
	*(*int32)(unsafe.Add(a, uint32(d+464))) = m3
	Fp = *(*int32)(unsafe.Add(a, uint32(d+288)))
	b = m3
	hp = Fp
	goto aP
aQ:
	if hp != 0 {
		uN = hp
		uO = m0
		dc = m1
		dd = f5
		de = f6
		df = ho
		hu = f7
		goto aY
	}
	uD = d + 312
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	hq = uE
	hr = uD
	hs = base.B2i32(uE == 0)
	goto aR
aS:
	if hs == 0 {
		goto dI
	}
	m4 = d + 16
	db = *(*int32)(unsafe.Add(a, uint32(m4)))
	Fs = base.B2i32(db == 0)
	if db == 0 {
		m6 = Fs
		m7 = hs
		m8 = f5
		m9 = f6
		na = f7
		goto h
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(db+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(db+8)))
	f8 = Ft - eJ
	f9 = db + eJ
	b8 = (-12 - f9) & 3
	m5 = base.B2i32(uint32(f8) < uint32(b8))
	if uint32(f8) < uint32(b8) {
		m6 = b8
		m7 = f8
		m8 = eJ
		m9 = m5
		na = f9
		goto h
	}
	Fu = base.B2i32(uint32(f8-b8) < 32)
	if uint32(f8-b8) < 32 {
		m6 = b8
		m7 = Fu
		m8 = eJ
		m9 = m5
		na = f9
		goto h
	}
	uG = b8 + eJ + 32
	*(*int32)(unsafe.Add(a, uint32(db+8))) = uG
	aZ = b8 + (f9 + 12)
	nh = b8
	ni = uG
	nj = eJ
	nk = m5
	nl = m4
	nm = f9
	goto p
dI:
	uF = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = uF
	aZ = hq
	nh = hr
	ni = uF
	nj = f5
	nk = f6
	nl = ho
	nm = f7
	goto p
h:
	nb = db
	nc = m6
	nd = m7
	ne = m8
	nf = m9
	ht = m4
	ng = na
	goto aT
aU:
	m.StepsLeft = c - 1
	Fw = Fn9175(m, ht, 32, 4)
	a = m.M
	c = m.StepsLeft
	Fx = m.G1
	if Fx == 1 {
		f = d
		g = b
		h = nb
		i = nc
		j = nd
		k = ne
		l = nf
		n = ht
		o = cD
		p = ng
		q = cE
		r = m2
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = 0
		goto a
	}
	uI = Fw
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	uJ = *(*int32)(unsafe.Add(a, uint32(d+296)))
	EF = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = EF
	*(*int64)(unsafe.Add(a, uint32(aZ)+22)) = EF
	uK = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+30)) = uint16(uK)
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = uJ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = uK
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = uJ
	uL = d + 288
	*(*int32)(unsafe.Add(a, uint32(uL))) = aZ
	uM = uL
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 0
	nn = d + 460
	FA = *(*int32)(unsafe.Add(a, uint32(nn)))
	uP = b + 440
	*(*int32)(unsafe.Add(a, uint32(nn))) = uP
	hv = nn
	eK = uP
	aq = FA
	goto a0
a1:
	m.StepsLeft = c - 1
	Fn9364(m, d)
	a = m.M
	c = m.StepsLeft
	uQ = 1
	FC = m.G1
	if FC == uQ {
		f = d
		g = b
		h = hv
		i = eK
		j = dc
		k = dd
		l = de
		n = df
		o = cD
		p = hu
		q = cE
		r = aq
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = uQ
		goto a
	}
	goto a2
a3:
	m.StepsLeft = c - 1
	FE = Fn9365(m, d, 22, 0)
	a = m.M
	c = m.StepsLeft
	FF = m.G1
	if FF == 1 {
		f = d
		g = b
		h = hv
		i = eK
		j = dc
		k = dd
		l = de
		n = df
		o = cD
		p = hu
		q = cE
		r = aq
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = 2
		goto a
	}
	aB = FE
	goto a4
a5:
	hw = hv
	goto a6
a7:
	if hw != 0 {
		a0 = hw
		aQ = eK
		aK = dc
		goto b
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(d+478))))
	if uR != 0 {
		a0 = uR
		aQ = eK
		aK = dc
		goto b
	}
	uS = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	hx = uS
	hy = base.B2i32(uS == 0)
	goto a8
a9:
	if hy != 0 {
		np = hx
		nq = hy
		nr = dc
		goto bk
	}
	uT = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	uU = uT + hx<<2
	uV = uT
	goto ba
bc:
	uY = *(*int32)(unsafe.Add(a, uint32(no-4)))
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(uY))))
	ga = uY
	gb = uZ
	cF = base.B2i32(uZ == 11)
	goto bd
be:
	if cF != 0 {
		b9 = ga
		u5 = gb
		goto bi
	}
	FL = base.B2i32(gb != 117)
	if gb != 117 {
		goto dJ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ga+16)))
	FM = base.B2i32(cG == 0)
	if cG == 0 {
		a0 = cG
		aQ = FM
		aK = cF
		goto b
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	FN = base.B2i32(u0 != 141)
	if u0 != 141 {
		a0 = cG
		aQ = FN
		aK = cF
		goto b
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	u2 = base.B2i32(u1 != 1)
	if u1 != 1 {
		a0 = cG
		aQ = u2
		aK = cF
		goto b
	}
	FO = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	u3 = u2
	u4 = FP
dK:
	gc = u4
	hz = u3
	goto bf
dJ:
	u3 = FL
	u4 = ga
	goto dK
bg:
	m.StepsLeft = c - 1
	Fn9366(m, d, gc)
	a = m.M
	c = m.StepsLeft
	FR = m.G1
	if FR == 1 {
		f = d
		g = b
		h = gc
		i = hz
		j = cF
		k = dd
		l = de
		n = df
		o = cD
		p = aB
		q = cE
		r = aq
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = 3
		goto a
	}
	goto bh
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(b9+24)))
	FU = base.B2i32(cH == 0)
	if cH == 0 {
		a0 = b9
		aQ = cH
		aK = FU
		goto b
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if u6 != 0 {
		a0 = b9
		aQ = cH
		aK = u6
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	if hA != 0 {
		a0 = b9
		aQ = cH
		aK = hA
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b9+36)))
	if u7 != 0 {
		a0 = u7
		aQ = cH
		aK = hA
		goto b
	}
	FV = *(*int32)(unsafe.Add(a, uint32(cH+20)))
	FW = *(*int32)(unsafe.Add(a, uint32(cH+16)))
	u8 = FW << 2
	no = FV + u8
	uW = u8
	uX = hA
	goto bb
bl:
	u9 = 0
	FY = m.G1
	if FY == 2 {
		goto dL
	}
	va = u9
dM:
	F5 = m.G1
	if F5 == 2 {
		goto dN
	}
	vb = u9
dO:
	Gc = m.G1
	if Gc == 0 {
		goto dP
	}
	ns = va
dQ:
	Ge = m.G1
	vc = 0
	if base.B2i32(Ge == vc)|base.B2i32(vb == vc) != 0 {
		goto dR
	}
dS:
	Gh = m.G1
	if Gh == 0 {
		goto dT
	}
dU:
	Gs = m.G1
	if Gs == 1 {
		f = d
		g = b
		h = np
		i = nq
		j = nr
		k = dd
		l = de
		n = df
		o = cD
		p = aB
		q = cE
		r = aq
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = 4
		goto a
	}
	goto bm
dL:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 4
	F2 = m.G2
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	va = F4
	goto dM
dV:
	Gi = m.G2
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = 0
	Gk = m.G2
	Gl = m.G2
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	vd = 4
	*(*int32)(unsafe.Add(a, uint32(Gk))) = Gm + vd
	Gn = m.G2
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = ns
	Gp = m.G2
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr + vd
	goto dU
dN:
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 - 4
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
	vb = Gb
	goto dO
dP:
	Gd = m.G0
	eL = Gd - 16
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = 22829
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 16847952
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = 16908479
	*(*int32)(unsafe.Add(a, uint32(eL))) = 16950726
	ns = eL
	goto dQ
dR:
	m.StepsLeft = c - 1
	Gf = Fn9802(m, 18692752, 17010676, ns)
	a = m.M
	c = m.StepsLeft
	Gg = m.G1
	if Gg == 1 {
		goto dV
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	hB = a0
	goto bp
bq:
	ve = 1
	m.StepsLeft = c - 1
	Fn9367(m, d, hB, ve)
	a = m.M
	c = m.StepsLeft
	Gw = m.G1
	if Gw == ve {
		f = d
		g = b
		h = hB
		i = aQ
		j = aK
		k = dd
		l = de
		n = df
		o = cD
		p = aB
		q = cE
		r = aq
		s = b7
		t = X
		u = A
		v = B
		x = cA
		y = b4
		w = 5
		goto a
	}
	goto br
bs:
	nt = d + 296
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = d + 288
	gd = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = gd + 4
	vf = *(*int32)(unsafe.Add(a, uint32(nw)))
	if uint32(vf) < uint32(nu) {
		goto dW
	}
	vj = aK
	nz = vf
	vk = b7
dX:
	*(*int32)(unsafe.Add(a, uint32(nt))) = nz
	GC = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = GC
	vl = d + 312
	GD = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = GD
	*(*int32)(unsafe.Add(a, uint32(vl))) = gd
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(d+476))))
	cI = vm
	hD = base.B2i32(vm&24 == 0)
	eM = vj
	dg = nw
	cJ = nv
	dh = nz
	cK = gd
	ca = nt
	aR = vk
	goto bt
dW:
	Gy = *(*int32)(unsafe.Add(a, uint32(d+292)))
	vg = 24
	vh = *(*int32)(unsafe.Add(a, uint32(d+304)))
	hC = Gy + nu*vg - vg
	vi = nu
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(hC)))
	GA = *(*int32)(unsafe.Add(a, uint32(hC+20)))
	*(*int32)(unsafe.Add(a, uint32(Gz<<2+vh))) = GA
	nx = vi - 1
	ny = *(*int32)(unsafe.Add(a, uint32(nw)))
	GB = base.B2i32(uint32(ny) < uint32(nx))
	if uint32(ny) < uint32(nx) {
		hC = hC - 24
		vi = nx
		goto dY
	}
	vj = vh
	nz = ny
	vk = GB
	goto dX
bu:
	vn = GE
	goto bv
bw:
	GF = m.G1
	if GF == 0 {
		goto dZ
	}
	hE = cI
	hF = hD
	hG = eM
	mP = cA
d0:
	GH = m.G1
	if base.B2i32(GH == 0)|base.B2i32(e == 6) != 0 {
		goto d1
	}
d2:
	GJ = m.G1
	if GJ == 0 {
		goto d3
	}
	hH = hE
	hI = hF
	hJ = hG
	hK = dg
	hL = dh
	us = b4
d4:
	GN = m.G1
	if base.B2i32(GN == 0)|base.B2i32(e == 7) != 0 {
		goto d5
	}
	vA = aB
d6:
	Hr = m.G1
	if Hr != 0 {
		goto d7
	}
	EJ = 0
d8:
	nH = hH
	nI = hI
	nJ = hJ
	vB = hK
	vC = hL
	O = vA
	aU = mP
	aV = EJ
d9:
	Hs = m.G1
	if Hs == 0 {
		goto ea
	}
	cb = vB
	aF = vC
eb:
	Ht = m.G1
	if base.B2i32(Ht == 0)|base.B2i32(e == 8) != 0 {
		goto ec
	}
	hR = nI
ed:
	HY = m.G1
	if HY == 0 {
		goto ee
	}
	bk = nH
	hS = nJ
	hT = cJ
	hU = cK
ef:
	H1 = m.G1
	if base.B2i32(H1 == 0)|base.B2i32(e == 9) != 0 {
		goto eg
	}
	eR = hR
eh:
	IC = m.G1
	if IC == 0 {
		goto ei
	}
	eS = hS
	hY = hT
	hZ = hU
	dm = ca
ej:
	IG = m.G1
	if base.B2i32(IG == 0)|base.B2i32(e == 10) != 0 {
		goto ek
	}
el:
	Je = m.G1
	if Je == 0 {
		goto em
	}
	h5 = eR
	ge = hY
	gf = hZ
en:
	Jf = m.G1
	if base.B2i32(Jf == 0)|base.B2i32(e == 11) != 0 {
		goto eo
	}
	gg = h5
ep:
	JQ = m.G1
	if base.B2i32(JQ == 0)|base.B2i32(e == 12) != 0 {
		goto eq
	}
	ib = cb
er:
	Kl = m.G1
	if Kl == 0 {
		goto es
	}
	ic = bk
	id = eS
	gh = ge
	cL = gf
	cM = dm
	cN = aq
	cO = aR
	cP = X
et:
	Ko = m.G1
	if base.B2i32(Ko == 0)|base.B2i32(e == 13) != 0 {
		goto eu
	}
	bl = ic
ev:
	Kr = m.G1
	if Kr == 0 {
		goto ew
	}
	ih = bl
	ii = gg
	ij = id
	ik = ib
	il = gh
	im = aF
	in = cL
	io = O
	ip = cM
	gk = cN
	iq = cO
	ir = cP
	mQ = aU
	mR = aV
	goto bx
dZ:
	if aB == 0 {
		goto ex
	}
	uq = *(*int64)(unsafe.Add(a, uint32(aB+8)))
	EH = int64(uint64(uq) >> 32)
	nA = cI & 16
	if nA != 0 {
		nH = cI
		nI = nA
		nJ = eM
		vB = dg
		vC = dh
		O = aB
		aU = EH
		aV = uq
		goto d9
	}
	dq = cI
	of = nA
	eW = eM
	dr = dg
	cQ = cJ
	ds = dh
	cR = cK
	cc = aB
	cd = ca
	aL = aq
	aM = aR
	aN = X
	an = EH
	z = uq
	goto t
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ur
	GG = *(*int32)(unsafe.Add(a, uint32(d)))
	hE = d + 156
	hF = GG
	hG = b + 544
	mP = ur
	goto d0
ex:
	vo = cI & 16
	if vo != 0 {
		goto ey
	}
	EG = 0
	dq = cI
	of = vo
	eW = eM
	dr = dg
	cQ = cJ
	ds = dh
	cR = cK
	cc = 0
	cd = ca
	aL = aq
	aM = aR
	aN = X
	an = EG
	z = EG
	goto t
d1:
	m.StepsLeft = c - 1
	Fn9250(m, hE, hF, hG)
	a = m.M
	c = m.StepsLeft
	GI = m.G1
	if GI == 1 {
		f = d
		g = b
		h = hE
		i = hF
		j = hG
		k = dg
		l = cJ
		n = dh
		o = cK
		p = aB
		q = ca
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = mP
		y = b4
		w = 6
		goto a
	}
	goto d2
d3:
	vp = d + 28
	GK = *(*int32)(unsafe.Add(a, uint32(vp)))
	vq = GK + 1
	*(*int32)(unsafe.Add(a, uint32(vp))) = vq
	GL = *(*int32)(unsafe.Add(a, uint32(d)))
	agq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = agq
	EI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = EI
	GM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+560)))
	hH = vq
	hI = GL
	hJ = GM
	hK = b + 424
	hL = b + 416
	us = EI
	goto d4
d5:
	nB = 0
	GO = m.G1
	if GO == 2 {
		goto ez
	}
	hM = hI
	nC = hH
	nD = hJ
	nE = hK
	nF = hL
	vr = nB
eA:
	GZ = m.G1
	if GZ == 2 {
		goto eB
	}
	vs = nB
eC:
	G9 = m.G1
	if G9 == 0 {
		goto eD
	}
	di = vr
	vu = nB
eE:
	Ha = m.G1
	if Ha == 0 {
		goto eF
	}
eG:
	Hc = m.G1
	vx = 0
	if base.B2i32(Hc == vx)|base.B2i32(vs == vx) != 0 {
		goto eH
	}
	vy = di
eI:
	dj = vy
eJ:
	Hf = m.G1
	if Hf == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Hq = m.G1
	if Hq == 1 {
		f = d
		g = b
		h = hH
		i = hI
		j = hJ
		k = hK
		l = cJ
		n = hL
		o = cK
		p = aB
		q = ca
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = mP
		y = us
		w = 7
		goto a
	}
	vA = vz
	goto d6
ez:
	GP = m.G2
	GQ = m.G2
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	*(*int32)(unsafe.Add(a, uint32(GP))) = GR - 24
	GS = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(GS)))
	GT = *(*int32)(unsafe.Add(a, uint32(eN)))
	GU = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	GW = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	GX = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	GY = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	hM = GT
	nC = GY
	nD = GU
	nE = GV
	nF = GW
	vr = GX
	goto eA
eL:
	Hh = m.G2
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	*(*int32)(unsafe.Add(a, uint32(Hi))) = 0
	Hj = m.G2
	Hk = m.G2
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(Hj))) = Hl + 4
	Hm = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = hM
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = nC
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = nD
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = nE
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = nF
	*(*int32)(unsafe.Add(a, uint32(eO)+20)) = di
	Hn = m.G2
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Hp + 24
	vz = 0
	goto v
eB:
	G3 = m.G2
	G4 = m.G2
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	*(*int32)(unsafe.Add(a, uint32(G3))) = G5 - 4
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	vs = G8
	goto eC
eD:
	vt = *(*int32)(unsafe.Add(a, uint32(hM)))
	di = vt
	vu = base.B2i32(vt == 0)
	goto eE
eF:
	if vu != 0 {
		goto w
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(di+4)))
	nG = *(*int32)(unsafe.Add(a, uint32(di+8)))
	vv = Hb - nG
	vw = di + nG
	hN = (-12 - vw) & 3
	if uint32(vv) < uint32(hN) {
		goto w
	}
	if !(uint32(vv-hN) < 24) {
		*(*int32)(unsafe.Add(a, uint32(di+8))) = hN + nG + 24
		dj = hN + (vw + 12)
		goto eJ
	}
w:
	goto eG
eH:
	m.StepsLeft = c - 1
	Hd = Fn9175(m, hM, 24, 4)
	a = m.M
	c = m.StepsLeft
	He = m.G1
	if He == 1 {
		goto eL
	}
	vy = Hd
	goto eI
eK:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = nC
	*(*uint16)(unsafe.Add(a, uint32(dj)+2)) = uint16(nD)
	Hg = 141
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(Hg)
	agr = *(*int64)(unsafe.Add(a, uint32(nF)))
	*(*int64)(unsafe.Add(a, uint32(dj)+16)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(nE)))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = ags
	vz = dj
	goto v
d7:
	EJ = us
	goto d8
ea:
	cb = d + 364
	aF = d + 4
	goto eb
ec:
	vD = 2
	Hu = m.G1
	if Hu == vD {
		goto eM
	}
	hP = aF
	nK = cb
	nL = 16912651
	nM = vD
eN:
	HD = m.G1
	HE = m.G1
	if HE == 2 {
		goto eO
	}
	vE = 0
eP:
	if base.B2i32(HD == 0)|base.B2i32(vE == 0) != 0 {
		goto eQ
	}
	vF = hP
eR:
	HN = m.G1
	if HN == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	HX = m.G1
	if HX == 1 {
		f = d
		g = b
		h = nH
		i = nI
		j = nJ
		k = cb
		l = cJ
		n = aF
		o = cK
		p = O
		q = ca
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = aU
		y = aV
		w = 8
		goto a
	}
	hR = vG
	goto ed
eM:
	Hv = m.G2
	Hw = m.G2
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	*(*int32)(unsafe.Add(a, uint32(Hv))) = Hx - 16
	Hy = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(Hy)))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)))
	HA = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	HB = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	HC = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	hP = Hz
	nK = HA
	nL = HB
	nM = HC
	goto eN
eT:
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	*(*int32)(unsafe.Add(a, uint32(HP))) = 0
	HQ = m.G2
	HR = m.G2
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	*(*int32)(unsafe.Add(a, uint32(HQ))) = HS + 4
	HT = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(HT)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = nK
	*(*int32)(unsafe.Add(a, uint32(hQ)+8)) = nL
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = nM
	HU = m.G2
	HV = m.G2
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	*(*int32)(unsafe.Add(a, uint32(HU))) = HW + 16
	vG = 0
	goto x
eO:
	HF = m.G2
	HG = m.G2
	HH = *(*int32)(unsafe.Add(a, uint32(HG)))
	*(*int32)(unsafe.Add(a, uint32(HF))) = HH - 4
	HI = m.G2
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)))
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	vE = HK
	goto eP
eQ:
	m.StepsLeft = c - 1
	HL = Fn9214(m, hP, nK, nL, nM, 2)
	a = m.M
	c = m.StepsLeft
	HM = m.G1
	if HM == 1 {
		goto eT
	}
	vF = HL
	goto eR
eS:
	vG = vF
	goto x
ee:
	nN = d + 28
	HZ = *(*int32)(unsafe.Add(a, uint32(nN)))
	vH = HZ + 1
	*(*int32)(unsafe.Add(a, uint32(nN))) = vH
	EK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = EK
	H0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = EK
	bk = nN
	hS = vH
	hT = b + 408
	hU = H0
	goto ef
eg:
	hV = 0
	H2 = m.G1
	if H2 == 2 {
		goto eU
	}
	hW = hU
	nO = hS
	nP = hT
	nQ = hR
	vI = hV
	nR = hV
eV:
	Id = m.G1
	if Id == 2 {
		goto eW
	}
	vJ = hV
eX:
	Ik = m.G1
	if Ik == 0 {
		goto eY
	}
	dk = vI
	vL = hV
eZ:
	Il = m.G1
	if Il == 0 {
		goto e0
	}
e1:
	In = m.G1
	vO = 0
	if base.B2i32(In == vO)|base.B2i32(vJ == vO) != 0 {
		goto e2
	}
	vP = dk
e3:
	dl = vP
e4:
	Iq = m.G1
	if Iq == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	IB = m.G1
	if IB == 1 {
		f = d
		g = b
		h = bk
		i = hR
		j = hS
		k = cb
		l = hT
		n = aF
		o = hU
		p = O
		q = ca
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = aU
		y = aV
		w = 9
		goto a
	}
	eR = vQ
	goto eh
eU:
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 - 24
	H6 = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(H6)))
	H7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	H8 = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	H9 = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	Ia = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	Ib = *(*int32)(unsafe.Add(a, uint32(eP)+20))
	Ic = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	hW = H7
	nO = Ic
	nP = H9
	nQ = Ia
	vI = Ib
	nR = H8
	goto eV
e6:
	Is = m.G2
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	*(*int32)(unsafe.Add(a, uint32(It))) = 0
	Iu = m.G2
	Iv = m.G2
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	*(*int32)(unsafe.Add(a, uint32(Iu))) = Iw + 4
	Ix = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(Ix)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = hW
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = nO
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = nR
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = nP
	*(*int32)(unsafe.Add(a, uint32(eQ)+16)) = nQ
	*(*int32)(unsafe.Add(a, uint32(eQ)+20)) = dk
	Iy = m.G2
	Iz = m.G2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(Iy))) = IA + 24
	vQ = 0
	goto y
eW:
	Ie = m.G2
	If = m.G2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = Ig - 4
	Ih = m.G2
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	vJ = Ij
	goto eX
eY:
	vK = *(*int32)(unsafe.Add(a, uint32(hW)))
	dk = vK
	vL = base.B2i32(vK == 0)
	goto eZ
e0:
	if vL != 0 {
		goto z
	}
	Im = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	nS = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	vM = Im - nS
	vN = dk + nS
	hX = (-12 - vN) & 3
	if uint32(vM) < uint32(hX) {
		goto z
	}
	if !(uint32(vM-hX) < 20) {
		*(*int32)(unsafe.Add(a, uint32(dk+8))) = hX + nS + 20
		dl = hX + (vN + 12)
		goto e4
	}
z:
	goto e1
e2:
	m.StepsLeft = c - 1
	Io = Fn9175(m, hW, 20, 4)
	a = m.M
	c = m.StepsLeft
	Ip = m.G1
	if Ip == 1 {
		goto e6
	}
	vP = Io
	goto e3
e5:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = nQ
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = nO
	*(*uint16)(unsafe.Add(a, uint32(dl)+2)) = uint16(nR)
	Ir = 63
	*(*uint16)(unsafe.Add(a, uint32(dl))) = uint16(Ir)
	agt = *(*int64)(unsafe.Add(a, uint32(nP)))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = agt
	vQ = dl
	goto y
ei:
	ID = *(*int32)(unsafe.Add(a, uint32(bk)))
	vR = ID + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = vR
	IE = *(*int32)(unsafe.Add(a, uint32(d)))
	IF = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	eS = vR
	hY = b + 472
	hZ = IF
	dm = IE
	goto ej
ek:
	nT = 0
	IH = m.G1
	if IH == 2 {
		goto e7
	}
	h1 = hY
	h2 = dm
	nU = eR
	vS = nT
e8:
	IQ = m.G1
	if IQ == 2 {
		goto e9
	}
	vT = nT
fa:
	IX = m.G1
	if IX == 0 {
		goto fb
	}
	dn = vS
	vV = nT
fc:
	IY = m.G1
	if IY == 0 {
		goto fd
	}
fe:
	I0 = m.G1
	vY = 0
	if base.B2i32(I0 == vY)|base.B2i32(vT == vY) != 0 {
		goto ff
	}
	v0 = dn
fg:
	nW = v0
fh:
	I3 = m.G1
	if I3 == 0 {
		goto fi
	}
A:
	Jd = m.G1
	if Jd == 1 {
		f = d
		g = b
		h = bk
		i = eR
		j = eS
		k = cb
		l = hY
		n = aF
		o = hZ
		p = O
		q = dm
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = aU
		y = aV
		w = 10
		goto a
	}
	goto el
e7:
	II = m.G2
	IJ = m.G2
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)))
	*(*int32)(unsafe.Add(a, uint32(II))) = IK - 16
	IL = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(IL)))
	IM = *(*int32)(unsafe.Add(a, uint32(h0)))
	IN = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	IO = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	IP = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = IM
	h2 = IP
	nU = IN
	vS = IO
	goto e8
fj:
	I4 = m.G2
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	*(*int32)(unsafe.Add(a, uint32(I5))) = 0
	I6 = m.G2
	I7 = m.G2
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	*(*int32)(unsafe.Add(a, uint32(I6))) = I8 + 4
	I9 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(I9)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h1
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(h4)+8)) = nU
	*(*int32)(unsafe.Add(a, uint32(h4)+12)) = dn
	Ja = m.G2
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jc + 16
	goto A
e9:
	IR = m.G2
	IS = m.G2
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	*(*int32)(unsafe.Add(a, uint32(IR))) = IT - 4
	IU = m.G2
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	vT = IW
	goto fa
fb:
	vU = *(*int32)(unsafe.Add(a, uint32(h2)))
	dn = vU
	vV = base.B2i32(vU == 0)
	goto fc
fd:
	if vV != 0 {
		goto B
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	nV = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	vW = IZ - nV
	vX = dn + nV
	h3 = (-12 - vX) & 3
	if uint32(vW) < uint32(h3) {
		goto B
	}
	if !(uint32(vW-h3) < 4) {
		*(*int32)(unsafe.Add(a, uint32(dn+8))) = h3 + nV + 4
		nW = h3 + (vX + 12)
		goto fh
	}
B:
	goto fe
ff:
	vZ = 4
	m.StepsLeft = c - 1
	I1 = Fn9175(m, h2, vZ, vZ)
	a = m.M
	c = m.StepsLeft
	I2 = m.G1
	if I2 == 1 {
		goto fj
	}
	v0 = I1
	goto fg
fi:
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = nW
	*(*int32)(unsafe.Add(a, uint32(h1))) = 1
	*(*int32)(unsafe.Add(a, uint32(nW))) = nU
	goto A
em:
	agu = *(*int64)(unsafe.Add(a, uint32(eR+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = agv
	if hZ == 140 {
		goto fk
	}
	v1 = 0
fl:
	h5 = v1
	ge = b + 400
	gf = b + 392
	goto en
fk:
	v1 = 32
	goto fl
eo:
	nX = 0
	Jg = m.G1
	if Jg == 2 {
		goto fm
	}
	h6 = dm
	nY = eS
	nZ = h5
	n0 = ge
	n1 = gf
	v2 = nX
fn:
	Jr = m.G1
	if Jr == 2 {
		goto fo
	}
	v3 = nX
fp:
	Jy = m.G1
	if Jy == 0 {
		goto fq
	}
	do = v2
	v5 = nX
fr:
	Jz = m.G1
	if Jz == 0 {
		goto fs
	}
ft:
	JB = m.G1
	v8 = 0
	if base.B2i32(JB == v8)|base.B2i32(v3 == v8) != 0 {
		goto fu
	}
	v9 = do
fv:
	dp = v9
fw:
	JE = m.G1
	if JE == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	JP = m.G1
	if JP == 1 {
		f = d
		g = b
		h = bk
		i = h5
		j = eS
		k = cb
		l = ge
		n = aF
		o = gf
		p = O
		q = dm
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = aU
		y = aV
		w = 11
		goto a
	}
	gg = wa
	goto ep
fm:
	Jh = m.G2
	Ji = m.G2
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	*(*int32)(unsafe.Add(a, uint32(Jh))) = Jj - 24
	Jk = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(Jk)))
	Jl = *(*int32)(unsafe.Add(a, uint32(eT)))
	Jm = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	Jn = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	Jo = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	Jp = *(*int32)(unsafe.Add(a, uint32(eT)+20))
	Jq = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	h6 = Jl
	nY = Jq
	nZ = Jm
	n0 = Jn
	n1 = Jo
	v2 = Jp
	goto fn
fy:
	JG = m.G2
	JH = *(*int32)(unsafe.Add(a, uint32(JG)))
	*(*int32)(unsafe.Add(a, uint32(JH))) = 0
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK + 4
	JL = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(JL)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = h6
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = nY
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = nZ
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = n0
	*(*int32)(unsafe.Add(a, uint32(eU)+16)) = n1
	*(*int32)(unsafe.Add(a, uint32(eU)+20)) = do
	JM = m.G2
	JN = m.G2
	JO = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(JM))) = JO + 24
	wa = 0
	goto C
fo:
	Js = m.G2
	Jt = m.G2
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	*(*int32)(unsafe.Add(a, uint32(Js))) = Ju - 4
	Jv = m.G2
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)))
	v3 = Jx
	goto fp
fq:
	v4 = *(*int32)(unsafe.Add(a, uint32(h6)))
	do = v4
	v5 = base.B2i32(v4 == 0)
	goto fr
fs:
	if v5 != 0 {
		goto D
	}
	JA = *(*int32)(unsafe.Add(a, uint32(do+4)))
	n2 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	v6 = JA - n2
	v7 = do + n2
	h7 = (-12 - v7) & 3
	if uint32(v6) < uint32(h7) {
		goto D
	}
	if !(uint32(v6-h7) < 24) {
		*(*int32)(unsafe.Add(a, uint32(do+8))) = h7 + n2 + 24
		dp = h7 + (v7 + 12)
		goto fw
	}
D:
	goto ft
fu:
	m.StepsLeft = c - 1
	JC = Fn9175(m, h6, 24, 4)
	a = m.M
	c = m.StepsLeft
	JD = m.G1
	if JD == 1 {
		goto fy
	}
	v9 = JC
	goto fv
fx:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = nY
	*(*uint16)(unsafe.Add(a, uint32(dp)+2)) = uint16(nZ)
	JF = 5
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(JF)
	agw = *(*int64)(unsafe.Add(a, uint32(n1)))
	*(*int64)(unsafe.Add(a, uint32(dp)+16)) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(n0)))
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = agx
	wa = dp
	goto C
eq:
	JR = m.G1
	if JR == 2 {
		goto fz
	}
	h9 = aF
	n3 = cb
	n4 = 16788980
	n5 = 5
fA:
	J0 = m.G1
	J1 = m.G1
	if J1 == 2 {
		goto fB
	}
	wb = 0
fC:
	if base.B2i32(J0 == 0)|base.B2i32(wb == 0) != 0 {
		goto fD
	}
	wc = h9
fE:
	Ka = m.G1
	if Ka == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Kk = m.G1
	if Kk == 1 {
		f = d
		g = b
		h = bk
		i = gg
		j = eS
		k = cb
		l = ge
		n = aF
		o = gf
		p = O
		q = dm
		r = aq
		s = aR
		t = X
		u = A
		v = B
		x = aU
		y = aV
		w = 12
		goto a
	}
	ib = wd
	goto er
fz:
	JS = m.G2
	JT = m.G2
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	*(*int32)(unsafe.Add(a, uint32(JS))) = JU - 16
	JV = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(JV)))
	JW = *(*int32)(unsafe.Add(a, uint32(h8)))
	JX = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	JY = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	JZ = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	h9 = JW
	n3 = JX
	n4 = JY
	n5 = JZ
	goto fA
fG:
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = 0
	Kd = m.G2
	Ke = m.G2
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Kf + 4
	Kg = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = h9
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = n3
	*(*int32)(unsafe.Add(a, uint32(ia)+8)) = n4
	*(*int32)(unsafe.Add(a, uint32(ia)+12)) = n5
	Kh = m.G2
	Ki = m.G2
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = Kj + 16
	wd = 0
	goto E
fB:
	J2 = m.G2
	J3 = m.G2
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(J2))) = J4 - 4
	J5 = m.G2
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)))
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	wb = J7
	goto fC
fD:
	m.StepsLeft = c - 1
	J8 = Fn9214(m, h9, n3, n4, n5, 2)
	a = m.M
	c = m.StepsLeft
	J9 = m.G1
	if J9 == 1 {
		goto fG
	}
	wc = J8
	goto fE
fF:
	wd = wc
	goto E
es:
	Km = *(*int32)(unsafe.Add(a, uint32(bk)))
	we = Km + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = we
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	Kn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	ic = Kn
	id = we
	gh = b + 384
	cL = b + 376
	cM = b + 368
	cN = b + 360
	cO = b + 352
	cP = b + 344
	goto et
eu:
	m.StepsLeft = c - 1
	Kp = Fn9260(m, ic, id, 32, gh, cL, cM, cN, cO, cP)
	a = m.M
	c = m.StepsLeft
	Kq = m.G1
	if Kq == 1 {
		f = d
		g = b
		h = ic
		i = gg
		j = id
		k = ib
		l = gh
		n = aF
		o = cL
		p = O
		q = cM
		r = cN
		s = cO
		t = cP
		u = A
		v = B
		x = aU
		y = aV
		w = 13
		goto a
	}
	bl = Kp
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(bl+48))) = gg
	wf = 8
	wg = bl + wf
	*(*int64)(unsafe.Add(a, uint32(wg))) = 0
	*(*int32)(unsafe.Add(a, uint32(bl+28))) = ib
	if O != 0 {
		goto fH
	}
fI:
	agy = *(*int64)(unsafe.Add(a, uint32(wg)))
	EL = agy
fJ:
	*(*int64)(unsafe.Add(a, uint32(O+wf))) = EL
	Kv = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if Kv == 121 {
		goto fK
	}
fL:
	gi = O + 16
	ie = *(*int32)(unsafe.Add(a, uint32(gi)))
	Ky = base.B2i32(ie == 0)
	if ie == 0 {
		eV = bl
		gn = gi
		oe = Ky
		iH = ie
		iI = gh
		iJ = aF
		iK = cL
		iL = O
		iM = cM
		iN = cN
		iO = cO
		iP = cP
		mU = aU
		mV = aV
		goto s
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(O+20)))
	KA = *(*int32)(unsafe.Add(a, uint32(Kz+ie<<2-4)))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(KA))))
	gj = ig - 107
	n6 = base.B2i32(26 < uint32(gj))
	if 26 < uint32(gj) {
		is = bl
		it = gi
		gl = ig
		iu = gj
		iv = n6
		iw = aF
		ix = cL
		iy = O
		iz = cM
		iA = cN
		iB = cO
		iC = cP
		mS = aU
		mT = aV
		goto r
	}
	wi = base.B2i32(int32(1)<<(uint(gj)%32)&100925441 == 0)
	if int32(1)<<(uint(gj)%32)&100925441 == 0 {
		is = bl
		it = gi
		gl = ig
		iu = wi
		iv = n6
		iw = aF
		ix = cL
		iy = O
		iz = cM
		iA = cN
		iB = cO
		iC = cP
		mS = aU
		mT = aV
		goto r
	}
	gm = bl
	n7 = gi
	wl = ig
	wm = wi
	wn = n6
	iD = aF
	n8 = cL
	n9 = O
	oa = cM
	ob = cN
	oc = cO
	od = cP
	ut = aU
	uu = aV
	goto bC
fM:
	Kt = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Ku = *(*int32)(unsafe.Add(a, uint32(O+8)))
	EL = base.I64_extend_i32_u(Kt+Ku) << 32
	goto fJ
fH:
	Ks = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if Ks != 0 {
		goto fM
	}
	goto fI
fK:
	wh = O + 2
	Kw = int32(*(*uint16)(unsafe.Add(a, uint32(wh))))
	Kx = Kw | 4
	*(*uint16)(unsafe.Add(a, uint32(wh))) = uint16(Kx)
	goto fL
by:
	m.StepsLeft = c - 1
	Fn9368(m, d, gk)
	a = m.M
	c = m.StepsLeft
	KC = m.G1
	if KC == 1 {
		f = d
		g = b
		h = ih
		i = ii
		j = ij
		k = ik
		l = il
		n = im
		o = in
		p = io
		q = ip
		r = gk
		s = iq
		t = ir
		u = A
		v = B
		x = mQ
		y = mR
		w = 14
		goto a
	}
	goto bz
bA:
	wj = base.B2i32(gl != 17)
	if gl != 17 {
		eV = is
		gn = it
		oe = wj
		iH = iu
		iI = iv
		iJ = iw
		iK = ix
		iL = iy
		iM = iz
		iN = iA
		iO = iB
		iP = iC
		mU = mS
		mV = mT
		goto s
	}
	wk = wj
	goto bB
bD:
	KG = *(*int32)(unsafe.Add(a, uint32(gm+12)))
	KH = *(*int32)(unsafe.Add(a, uint32(gm+8)))
	iE = d + 264
	iF = KH
	iG = KG
	goto bE
bF:
	m.StepsLeft = c - 1
	Fn9220(m, iD, iE, iF, iG, 328)
	a = m.M
	c = m.StepsLeft
	KJ = m.G1
	if KJ == 1 {
		f = d
		g = b
		h = gm
		i = n7
		j = iE
		k = iF
		l = iG
		n = iD
		o = n8
		p = n9
		q = oa
		r = ob
		s = oc
		t = od
		u = A
		v = B
		x = ut
		y = uu
		w = 15
		goto a
	}
	goto bG
bH:
	KL = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = KL
	goto bI
bJ:
	m.StepsLeft = c - 1
	Fn9247(m, iQ, gn, eV)
	a = m.M
	c = m.StepsLeft
	KN = m.G1
	if KN == 1 {
		f = d
		g = b
		h = eV
		i = gn
		j = iQ
		k = iH
		l = iI
		n = iJ
		o = iK
		p = iL
		q = iM
		r = iN
		s = iO
		t = iP
		u = A
		v = B
		x = mU
		y = mV
		w = 16
		goto a
	}
	goto bK
bL:
	wo = eV + 2
	KP = int32(*(*uint16)(unsafe.Add(a, uint32(wo))))
	wp = KP | 1
	*(*uint16)(unsafe.Add(a, uint32(wo))) = uint16(wp)
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+476))))
	wq = KQ
	wr = wp
	goto bM
bN:
	ws = base.B2i32(dq&8 == 0)
	if dq&8 == 0 {
		k5 = dq
		k6 = ws
		k7 = eW
		gS = dr
		cl = cQ
		gT = ds
		cm = cR
		d1 = cc
		cn = cd
		fr = aL
		co = aM
		cp = aN
		cq = A
		Q = B
		hn = an
		S = z
		goto q
	}
	gp = base.B2i32(dq&1 == 0)
	iR = ws
	goto bO
bP:
	wt = KS
	goto bQ
bR:
	KT = m.G1
	if KT == 0 {
		goto fN
	}
	iS = gp
	iT = iR
	iU = eW
fO:
	KV = m.G1
	if base.B2i32(KV == 0)|base.B2i32(e == 17) != 0 {
		goto fP
	}
fQ:
	KX = m.G1
	if KX == 0 {
		goto fR
	}
	iV = iS
	iW = iT
	iX = iU
	iY = dr
	iZ = ds
fS:
	K1 = m.G1
	if base.B2i32(K1 == 0)|base.B2i32(e == 18) != 0 {
		goto fT
	}
	wF = cc
fU:
	om = iV
	on = iW
	oo = iX
	wG = iY
	wH = iZ
	P = wF
fV:
	LC = m.G1
	if LC == 0 {
		goto fW
	}
	aC = wG
	aD = wH
fX:
	LD = m.G1
	if base.B2i32(LD == 0)|base.B2i32(e == 19) != 0 {
		goto fY
	}
	i5 = on
fZ:
	Me = m.G1
	if Me == 0 {
		goto f0
	}
	Y = om
	i6 = oo
	i7 = cQ
	i8 = cR
f1:
	Mh = m.G1
	if base.B2i32(Mh == 0)|base.B2i32(e == 20) != 0 {
		goto f2
	}
	e1 = i5
f3:
	MS = m.G1
	if MS == 0 {
		goto f4
	}
	gq = i6
	jc = i7
	jd = i8
	dx = cd
f5:
	MW = m.G1
	if base.B2i32(MW == 0)|base.B2i32(e == 21) != 0 {
		goto f6
	}
f7:
	Nu = m.G1
	if Nu == 0 {
		goto f8
	}
	gr = e1
	gs = jc
	gt = jd
f9:
	Nv = m.G1
	if base.B2i32(Nv == 0)|base.B2i32(e == 22) != 0 {
		goto ga
	}
	e4 = gq
gb:
	N6 = m.G1
	if base.B2i32(N6 == 0)|base.B2i32(e == 23) != 0 {
		goto gc
	}
	jo = gr
gd:
	OB = m.G1
	if OB == 0 {
		goto ge
	}
	jp = gs
	jq = gt
	jr = dx
gf:
	OE = m.G1
	if base.B2i32(OE == 0)|base.B2i32(e == 24) != 0 {
		goto gg
	}
	e7 = jq
gh:
	Pf = m.G1
	if Pf == 0 {
		goto gi
	}
	jv = jo
	jw = jp
	cS = jr
	cT = aL
	cU = aM
	cV = aN
	cW = A
	cX = B
gj:
	Pi = m.G1
	if base.B2i32(Pi == 0)|base.B2i32(e == 25) != 0 {
		goto gk
	}
	bm = jv
gl:
	Pl = m.G1
	if Pl == 0 {
		goto gm
	}
	gu = e4
	oQ = jw
gn:
	Pm = m.G1
	if base.B2i32(Pm == 0)|base.B2i32(e == 26) != 0 {
		goto gp
	}
	jA = oQ
gq:
	PR = m.G1
	if PR == 0 {
		goto gr
	}
gs:
	PS = m.G1
	if base.B2i32(PS == 0)|base.B2i32(e == 27) != 0 {
		goto gt
	}
	gv = aD
gu:
	Qn = m.G1
	if Qn == 0 {
		goto gv
	}
	jE = Y
	jF = gu
	gw = aC
	gx = jA
	gy = e7
gw:
	Qq = m.G1
	if base.B2i32(Qq == 0)|base.B2i32(e == 28) != 0 {
		goto gx
	}
	cg = jE
gy:
	Q4 = m.G1
	if Q4 == 0 {
		goto gz
	}
	jK = bm
	jL = jF
	o9 = gw
	pa = gx
	pb = gv
	uw = an
gA:
	Re = m.G1
	if base.B2i32(Re == 0)|base.B2i32(e == 29) != 0 {
		goto gB
	}
gC:
	Sq = m.G1
	if Sq == 0 {
		goto gD
	}
	yj = cg
	yk = jK
gE:
	pk = yj
	pl = yk
	pm = jL
	jQ = o9
	gC = pa
	pn = pb
	yl = gy
	I = P
	ym = cS
	dF = cT
	dG = cU
	dH = cV
	dI = cW
	K = cX
	N = uw
	goto bS
fN:
	if cc != 0 {
		om = gp
		on = iR
		oo = eW
		wG = dr
		wH = ds
		P = cc
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 0
	EM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = EM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = EM
	KU = *(*int32)(unsafe.Add(a, uint32(d)))
	iS = d + 156
	iT = KU
	iU = b + 520
	goto fO
fP:
	m.StepsLeft = c - 1
	Fn9250(m, iS, iT, iU)
	a = m.M
	c = m.StepsLeft
	KW = m.G1
	if KW == 1 {
		f = d
		g = b
		h = iS
		i = iT
		j = iU
		k = dr
		l = cQ
		n = ds
		o = cR
		p = cc
		q = cd
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 17
		goto a
	}
	goto fQ
fR:
	wu = d + 28
	KY = *(*int32)(unsafe.Add(a, uint32(wu)))
	wv = KY + 1
	*(*int32)(unsafe.Add(a, uint32(wu))) = wv
	KZ = *(*int32)(unsafe.Add(a, uint32(d)))
	agz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agA
	K0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+536)))
	iV = wv
	iW = KZ
	iX = K0
	iY = b + 336
	iZ = b + 328
	goto fS
fT:
	og = 0
	K2 = m.G1
	if K2 == 2 {
		goto gF
	}
	i0 = iW
	oh = iV
	oi = iX
	oj = iY
	ok = iZ
	ww = og
gG:
	Ld = m.G1
	if Ld == 2 {
		goto gH
	}
	wx = og
gI:
	Lk = m.G1
	if Lk == 0 {
		goto gJ
	}
	dt = ww
	wz = og
gK:
	Ll = m.G1
	if Ll == 0 {
		goto gL
	}
gM:
	Ln = m.G1
	wC = 0
	if base.B2i32(Ln == wC)|base.B2i32(wx == wC) != 0 {
		goto gN
	}
	wD = dt
gO:
	du = wD
gP:
	Lq = m.G1
	if Lq == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	LB = m.G1
	if LB == 1 {
		f = d
		g = b
		h = iV
		i = iW
		j = iX
		k = iY
		l = cQ
		n = iZ
		o = cR
		p = cc
		q = cd
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 18
		goto a
	}
	wF = wE
	goto fU
gF:
	K3 = m.G2
	K4 = m.G2
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K3))) = K5 - 24
	K6 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(K6)))
	K7 = *(*int32)(unsafe.Add(a, uint32(eX)))
	K8 = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	K9 = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	La = *(*int32)(unsafe.Add(a, uint32(eX)+16))
	Lb = *(*int32)(unsafe.Add(a, uint32(eX)+20))
	Lc = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	i0 = K7
	oh = Lc
	oi = K8
	oj = K9
	ok = La
	ww = Lb
	goto gG
gR:
	Ls = m.G2
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)))
	*(*int32)(unsafe.Add(a, uint32(Lt))) = 0
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw + 4
	Lx = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(Lx)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = i0
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = oh
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = oi
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = oj
	*(*int32)(unsafe.Add(a, uint32(eY)+16)) = ok
	*(*int32)(unsafe.Add(a, uint32(eY)+20)) = dt
	Ly = m.G2
	Lz = m.G2
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)))
	*(*int32)(unsafe.Add(a, uint32(Ly))) = LA + 24
	wE = 0
	goto F
gH:
	Le = m.G2
	Lf = m.G2
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	*(*int32)(unsafe.Add(a, uint32(Le))) = Lg - 4
	Lh = m.G2
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)))
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)))
	wx = Lj
	goto gI
gJ:
	wy = *(*int32)(unsafe.Add(a, uint32(i0)))
	dt = wy
	wz = base.B2i32(wy == 0)
	goto gK
gL:
	if wz != 0 {
		goto G
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	ol = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	wA = Lm - ol
	wB = dt + ol
	i1 = (-12 - wB) & 3
	if uint32(wA) < uint32(i1) {
		goto G
	}
	if !(uint32(wA-i1) < 24) {
		*(*int32)(unsafe.Add(a, uint32(dt+8))) = i1 + ol + 24
		du = i1 + (wB + 12)
		goto gP
	}
G:
	goto gM
gN:
	m.StepsLeft = c - 1
	Lo = Fn9175(m, i0, 24, 4)
	a = m.M
	c = m.StepsLeft
	Lp = m.G1
	if Lp == 1 {
		goto gR
	}
	wD = Lo
	goto gO
gQ:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = oh
	*(*uint16)(unsafe.Add(a, uint32(du)+2)) = uint16(oi)
	Lr = 141
	*(*uint16)(unsafe.Add(a, uint32(du))) = uint16(Lr)
	agB = *(*int64)(unsafe.Add(a, uint32(ok)))
	*(*int64)(unsafe.Add(a, uint32(du)+16)) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(oj)))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = agC
	wE = du
	goto F
fW:
	aC = d + 364
	aD = d + 4
	goto fX
fY:
	wI = 2
	LE = m.G1
	if LE == wI {
		goto gS
	}
	i3 = aD
	op = aC
	oq = 16942198
	or = wI
gT:
	LN = m.G1
	LO = m.G1
	if LO == 2 {
		goto gU
	}
	wJ = 0
gV:
	if base.B2i32(LN == 0)|base.B2i32(wJ == 0) != 0 {
		goto gW
	}
	wK = i3
gX:
	LX = m.G1
	if LX == 0 {
		goto gY
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Md = m.G1
	if Md == 1 {
		f = d
		g = b
		h = om
		i = on
		j = oo
		k = aC
		l = cQ
		n = aD
		o = cR
		p = P
		q = cd
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 19
		goto a
	}
	i5 = wL
	goto fZ
gS:
	LF = m.G2
	LG = m.G2
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	*(*int32)(unsafe.Add(a, uint32(LF))) = LH - 16
	LI = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(LI)))
	LJ = *(*int32)(unsafe.Add(a, uint32(i2)))
	LK = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	LL = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	LM = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i3 = LJ
	op = LK
	oq = LL
	or = LM
	goto gT
gZ:
	LY = m.G2
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)))
	*(*int32)(unsafe.Add(a, uint32(LZ))) = 0
	L0 = m.G2
	L2 = m.G2
	L6 = *(*int32)(unsafe.Add(a, uint32(L2)))
	*(*int32)(unsafe.Add(a, uint32(L0))) = L6 + 4
	L9 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(L9)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = op
	*(*int32)(unsafe.Add(a, uint32(i4)+8)) = oq
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = or
	Ma = m.G2
	Mb = m.G2
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)))
	*(*int32)(unsafe.Add(a, uint32(Ma))) = Mc + 16
	wL = 0
	goto H
gU:
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR - 4
	LS = m.G2
	LT = *(*int32)(unsafe.Add(a, uint32(LS)))
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	wJ = LU
	goto gV
gW:
	m.StepsLeft = c - 1
	LV = Fn9214(m, i3, op, oq, or, 2)
	a = m.M
	c = m.StepsLeft
	LW = m.G1
	if LW == 1 {
		goto gZ
	}
	wK = LV
	goto gX
gY:
	wL = wK
	goto H
f0:
	os = d + 28
	Mf = *(*int32)(unsafe.Add(a, uint32(os)))
	wM = Mf + 1
	*(*int32)(unsafe.Add(a, uint32(os))) = wM
	EN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = EN
	Mg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EN
	Y = os
	i6 = wM
	i7 = b + 320
	i8 = Mg
	goto f1
f2:
	i9 = 0
	Mi = m.G1
	if Mi == 2 {
		goto g0
	}
	ja = i8
	ot = i6
	ou = i7
	ov = i5
	wN = i9
	ow = i9
g1:
	Mt = m.G1
	if Mt == 2 {
		goto g2
	}
	wO = i9
g3:
	MA = m.G1
	if MA == 0 {
		goto g4
	}
	dv = wN
	wQ = i9
g5:
	MB = m.G1
	if MB == 0 {
		goto g6
	}
g7:
	MD = m.G1
	wT = 0
	if base.B2i32(MD == wT)|base.B2i32(wO == wT) != 0 {
		goto g8
	}
	wU = dv
g9:
	dw = wU
ha:
	MG = m.G1
	if MG == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	MR = m.G1
	if MR == 1 {
		f = d
		g = b
		h = Y
		i = i5
		j = i6
		k = aC
		l = i7
		n = aD
		o = i8
		p = P
		q = cd
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 20
		goto a
	}
	e1 = wV
	goto f3
g0:
	Mj = m.G2
	Mk = m.G2
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	*(*int32)(unsafe.Add(a, uint32(Mj))) = Ml - 24
	Mm = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(Mm)))
	Mn = *(*int32)(unsafe.Add(a, uint32(eZ)))
	Mo = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	Mp = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	Mq = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	Mr = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	Ms = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ja = Mn
	ot = Ms
	ou = Mp
	ov = Mq
	wN = Mr
	ow = Mo
	goto g1
hc:
	MI = m.G2
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)))
	*(*int32)(unsafe.Add(a, uint32(MJ))) = 0
	MK = m.G2
	ML = m.G2
	MM = *(*int32)(unsafe.Add(a, uint32(ML)))
	*(*int32)(unsafe.Add(a, uint32(MK))) = MM + 4
	MN = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ja
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = ow
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = ou
	*(*int32)(unsafe.Add(a, uint32(e0)+16)) = ov
	*(*int32)(unsafe.Add(a, uint32(e0)+20)) = dv
	MO = m.G2
	MP = m.G2
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	*(*int32)(unsafe.Add(a, uint32(MO))) = MQ + 24
	wV = 0
	goto I
g2:
	Mu = m.G2
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = Mw - 4
	Mx = m.G2
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	wO = Mz
	goto g3
g4:
	wP = *(*int32)(unsafe.Add(a, uint32(ja)))
	dv = wP
	wQ = base.B2i32(wP == 0)
	goto g5
g6:
	if wQ != 0 {
		goto J
	}
	MC = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	ox = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	wR = MC - ox
	wS = dv + ox
	jb = (-12 - wS) & 3
	if uint32(wR) < uint32(jb) {
		goto J
	}
	if !(uint32(wR-jb) < 20) {
		*(*int32)(unsafe.Add(a, uint32(dv+8))) = jb + ox + 20
		dw = jb + (wS + 12)
		goto ha
	}
J:
	goto g7
g8:
	m.StepsLeft = c - 1
	ME = Fn9175(m, ja, 20, 4)
	a = m.M
	c = m.StepsLeft
	MF = m.G1
	if MF == 1 {
		goto hc
	}
	wU = ME
	goto g9
hb:
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = ov
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = ot
	*(*uint16)(unsafe.Add(a, uint32(dw)+2)) = uint16(ow)
	MH = 63
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(MH)
	agD = *(*int64)(unsafe.Add(a, uint32(ou)))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = agD
	wV = dw
	goto I
f4:
	MT = *(*int32)(unsafe.Add(a, uint32(Y)))
	wW = MT + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = wW
	MU = *(*int32)(unsafe.Add(a, uint32(d)))
	MV = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	gq = wW
	jc = b + 472
	jd = MV
	dx = MU
	goto f5
f6:
	oy = 0
	MX = m.G1
	if MX == 2 {
		goto hd
	}
	jf = jc
	jg = dx
	oz = e1
	wX = oy
he:
	M6 = m.G1
	if M6 == 2 {
		goto hf
	}
	wY = oy
hg:
	Nd = m.G1
	if Nd == 0 {
		goto hh
	}
	dy = wX
	w0 = oy
hi:
	Ne = m.G1
	if Ne == 0 {
		goto hj
	}
hk:
	Ng = m.G1
	w3 = 0
	if base.B2i32(Ng == w3)|base.B2i32(wY == w3) != 0 {
		goto hl
	}
	w5 = dy
hm:
	oB = w5
hn:
	Nj = m.G1
	if Nj == 0 {
		goto ho
	}
K:
	Nt = m.G1
	if Nt == 1 {
		f = d
		g = b
		h = Y
		i = e1
		j = gq
		k = aC
		l = jc
		n = aD
		o = jd
		p = P
		q = dx
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 21
		goto a
	}
	goto f7
hd:
	MY = m.G2
	MZ = m.G2
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)))
	*(*int32)(unsafe.Add(a, uint32(MY))) = M0 - 16
	M1 = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(M1)))
	M2 = *(*int32)(unsafe.Add(a, uint32(je)))
	M3 = *(*int32)(unsafe.Add(a, uint32(je)+8))
	M4 = *(*int32)(unsafe.Add(a, uint32(je)+12))
	M5 = *(*int32)(unsafe.Add(a, uint32(je)+4))
	jf = M2
	jg = M5
	oz = M3
	wX = M4
	goto he
hp:
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = 0
	Nm = m.G2
	Nn = m.G2
	No = *(*int32)(unsafe.Add(a, uint32(Nn)))
	*(*int32)(unsafe.Add(a, uint32(Nm))) = No + 4
	Np = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(Np)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jf
	*(*int32)(unsafe.Add(a, uint32(ji)+4)) = jg
	*(*int32)(unsafe.Add(a, uint32(ji)+8)) = oz
	*(*int32)(unsafe.Add(a, uint32(ji)+12)) = dy
	Nq = m.G2
	Nr = m.G2
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)))
	*(*int32)(unsafe.Add(a, uint32(Nq))) = Ns + 16
	goto K
hf:
	M7 = m.G2
	M8 = m.G2
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)))
	*(*int32)(unsafe.Add(a, uint32(M7))) = M9 - 4
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	wY = Nc
	goto hg
hh:
	wZ = *(*int32)(unsafe.Add(a, uint32(jg)))
	dy = wZ
	w0 = base.B2i32(wZ == 0)
	goto hi
hj:
	if w0 != 0 {
		goto L
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	oA = *(*int32)(unsafe.Add(a, uint32(dy+8)))
	w1 = Nf - oA
	w2 = dy + oA
	jh = (-12 - w2) & 3
	if uint32(w1) < uint32(jh) {
		goto L
	}
	if !(uint32(w1-jh) < 4) {
		*(*int32)(unsafe.Add(a, uint32(dy+8))) = jh + oA + 4
		oB = jh + (w2 + 12)
		goto hn
	}
L:
	goto hk
hl:
	w4 = 4
	m.StepsLeft = c - 1
	Nh = Fn9175(m, jg, w4, w4)
	a = m.M
	c = m.StepsLeft
	Ni = m.G1
	if Ni == 1 {
		goto hp
	}
	w5 = Nh
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = oB
	*(*int32)(unsafe.Add(a, uint32(jf))) = 1
	*(*int32)(unsafe.Add(a, uint32(oB))) = oz
	goto K
f8:
	agE = *(*int64)(unsafe.Add(a, uint32(e1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = agF
	if jd == 140 {
		goto hq
	}
	w6 = 0
hr:
	gr = w6
	gs = b + 312
	gt = b + 304
	goto f9
hq:
	w6 = 32
	goto hr
ga:
	oC = 0
	Nw = m.G1
	if Nw == 2 {
		goto hs
	}
	jj = dx
	oD = gq
	oE = gr
	oF = gs
	oG = gt
	w7 = oC
ht:
	NH = m.G1
	if NH == 2 {
		goto hu
	}
	w8 = oC
hv:
	NO = m.G1
	if NO == 0 {
		goto hw
	}
	dz = w7
	xa = oC
hx:
	NP = m.G1
	if NP == 0 {
		goto hy
	}
hz:
	NR = m.G1
	xd = 0
	if base.B2i32(NR == xd)|base.B2i32(w8 == xd) != 0 {
		goto hA
	}
	xe = dz
hB:
	dA = xe
hC:
	NU = m.G1
	if NU == 0 {
		goto hD
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	N5 = m.G1
	if N5 == 1 {
		f = d
		g = b
		h = Y
		i = gr
		j = gq
		k = aC
		l = gs
		n = aD
		o = gt
		p = P
		q = dx
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 22
		goto a
	}
	e4 = xf
	goto gb
hs:
	Nx = m.G2
	Ny = m.G2
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	*(*int32)(unsafe.Add(a, uint32(Nx))) = Nz - 24
	NA = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(NA)))
	NB = *(*int32)(unsafe.Add(a, uint32(e2)))
	NC = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	ND = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	NE = *(*int32)(unsafe.Add(a, uint32(e2)+16))
	NF = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	NG = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	jj = NB
	oD = NG
	oE = NC
	oF = ND
	oG = NE
	w7 = NF
	goto ht
hE:
	NW = m.G2
	NX = *(*int32)(unsafe.Add(a, uint32(NW)))
	*(*int32)(unsafe.Add(a, uint32(NX))) = 0
	NY = m.G2
	NZ = m.G2
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)))
	*(*int32)(unsafe.Add(a, uint32(NY))) = N0 + 4
	N1 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(N1)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = jj
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = oD
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = oE
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = oF
	*(*int32)(unsafe.Add(a, uint32(e3)+16)) = oG
	*(*int32)(unsafe.Add(a, uint32(e3)+20)) = dz
	N2 = m.G2
	N3 = m.G2
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)))
	*(*int32)(unsafe.Add(a, uint32(N2))) = N4 + 24
	xf = 0
	goto M
hu:
	NI = m.G2
	NJ = m.G2
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NK - 4
	NL = m.G2
	NM = *(*int32)(unsafe.Add(a, uint32(NL)))
	NN = *(*int32)(unsafe.Add(a, uint32(NM)))
	w8 = NN
	goto hv
hw:
	w9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	dz = w9
	xa = base.B2i32(w9 == 0)
	goto hx
hy:
	if xa != 0 {
		goto N
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	oH = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	xb = NQ - oH
	xc = dz + oH
	jk = (-12 - xc) & 3
	if uint32(xb) < uint32(jk) {
		goto N
	}
	if !(uint32(xb-jk) < 24) {
		*(*int32)(unsafe.Add(a, uint32(dz+8))) = jk + oH + 24
		dA = jk + (xc + 12)
		goto hC
	}
N:
	goto hz
hA:
	m.StepsLeft = c - 1
	NS = Fn9175(m, jj, 24, 4)
	a = m.M
	c = m.StepsLeft
	NT = m.G1
	if NT == 1 {
		goto hE
	}
	xe = NS
	goto hB
hD:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = oD
	*(*uint16)(unsafe.Add(a, uint32(dA)+2)) = uint16(oE)
	NV = 5
	*(*uint16)(unsafe.Add(a, uint32(dA))) = uint16(NV)
	agG = *(*int64)(unsafe.Add(a, uint32(oG)))
	*(*int64)(unsafe.Add(a, uint32(dA)+16)) = agG
	agH = *(*int64)(unsafe.Add(a, uint32(oF)))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = agH
	xf = dA
	goto M
gc:
	xg = 2
	N7 = m.G1
	if N7 == xg {
		goto hF
	}
	jm = aD
	oI = aC
	oJ = 16912651
	oK = xg
hG:
	Og = m.G1
	Oh = m.G1
	if Oh == 2 {
		goto hH
	}
	xh = 0
hI:
	if base.B2i32(Og == 0)|base.B2i32(xh == 0) != 0 {
		goto hJ
	}
	xi = jm
hK:
	Oq = m.G1
	if Oq == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	OA = m.G1
	if OA == 1 {
		f = d
		g = b
		h = Y
		i = gr
		j = e4
		k = aC
		l = gs
		n = aD
		o = gt
		p = P
		q = dx
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 23
		goto a
	}
	jo = xj
	goto gd
hF:
	N8 = m.G2
	N9 = m.G2
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)))
	*(*int32)(unsafe.Add(a, uint32(N8))) = Oa - 16
	Ob = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(Ob)))
	Oc = *(*int32)(unsafe.Add(a, uint32(jl)))
	Od = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	Oe = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	Of = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	jm = Oc
	oI = Od
	oJ = Oe
	oK = Of
	goto hG
hM:
	Or = m.G2
	Os = *(*int32)(unsafe.Add(a, uint32(Or)))
	*(*int32)(unsafe.Add(a, uint32(Os))) = 0
	Ot = m.G2
	Ou = m.G2
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	*(*int32)(unsafe.Add(a, uint32(Ot))) = Ov + 4
	Ow = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(Ow)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jm
	*(*int32)(unsafe.Add(a, uint32(jn)+4)) = oI
	*(*int32)(unsafe.Add(a, uint32(jn)+8)) = oJ
	*(*int32)(unsafe.Add(a, uint32(jn)+12)) = oK
	Ox = m.G2
	Oy = m.G2
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)))
	*(*int32)(unsafe.Add(a, uint32(Ox))) = Oz + 16
	xj = 0
	goto O
hH:
	Oi = m.G2
	Oj = m.G2
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)))
	*(*int32)(unsafe.Add(a, uint32(Oi))) = Ok - 4
	Ol = m.G2
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	xh = On
	goto hI
hJ:
	m.StepsLeft = c - 1
	Oo = Fn9214(m, jm, oI, oJ, oK, 2)
	a = m.M
	c = m.StepsLeft
	Op = m.G1
	if Op == 1 {
		goto hM
	}
	xi = Oo
	goto hK
hL:
	xj = xi
	goto O
ge:
	OC = *(*int32)(unsafe.Add(a, uint32(Y)))
	xk = OC + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xk
	EO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = EO
	OD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = EO
	jp = b + 296
	jq = xk
	jr = OD
	goto gf
gg:
	js = 0
	OF = m.G1
	if OF == 2 {
		goto hN
	}
	jt = jr
	oL = jq
	oM = jp
	oN = jo
	xl = js
	oO = js
hO:
	OQ = m.G1
	if OQ == 2 {
		goto hP
	}
	xm = js
hQ:
	OX = m.G1
	if OX == 0 {
		goto hR
	}
	dB = xl
	xo = js
hS:
	OY = m.G1
	if OY == 0 {
		goto hT
	}
hU:
	O0 = m.G1
	xr = 0
	if base.B2i32(O0 == xr)|base.B2i32(xm == xr) != 0 {
		goto hV
	}
	xs = dB
hW:
	dC = xs
hX:
	O3 = m.G1
	if O3 == 0 {
		goto hY
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Pe = m.G1
	if Pe == 1 {
		f = d
		g = b
		h = Y
		i = jo
		j = e4
		k = aC
		l = jp
		n = aD
		o = jq
		p = P
		q = jr
		r = aL
		s = aM
		t = aN
		u = A
		v = B
		x = an
		y = z
		w = 24
		goto a
	}
	e7 = xt
	goto gh
hN:
	OG = m.G2
	OH = m.G2
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	*(*int32)(unsafe.Add(a, uint32(OG))) = OI - 24
	OJ = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(OJ)))
	OK = *(*int32)(unsafe.Add(a, uint32(e5)))
	OL = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	OM = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	ON = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	OO = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	OP = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	jt = OK
	oL = OP
	oM = OM
	oN = ON
	xl = OO
	oO = OL
	goto hO
hZ:
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O6))) = 0
	O7 = m.G2
	O8 = m.G2
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	*(*int32)(unsafe.Add(a, uint32(O7))) = O9 + 4
	Pa = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(Pa)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = jt
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = oL
	*(*int32)(unsafe.Add(a, uint32(e6)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = oM
	*(*int32)(unsafe.Add(a, uint32(e6)+16)) = oN
	*(*int32)(unsafe.Add(a, uint32(e6)+20)) = dB
	Pb = m.G2
	Pc = m.G2
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	*(*int32)(unsafe.Add(a, uint32(Pb))) = Pd + 24
	xt = 0
	goto P
hP:
	OR = m.G2
	OS = m.G2
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	*(*int32)(unsafe.Add(a, uint32(OR))) = OT - 4
	OU = m.G2
	OV = *(*int32)(unsafe.Add(a, uint32(OU)))
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	xm = OW
	goto hQ
hR:
	xn = *(*int32)(unsafe.Add(a, uint32(jt)))
	dB = xn
	xo = base.B2i32(xn == 0)
	goto hS
hT:
	if xo != 0 {
		goto Q
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	oP = *(*int32)(unsafe.Add(a, uint32(dB+8)))
	xp = OZ - oP
	xq = dB + oP
	ju = (-12 - xq) & 3
	if uint32(xp) < uint32(ju) {
		goto Q
	}
	if !(uint32(xp-ju) < 20) {
		*(*int32)(unsafe.Add(a, uint32(dB+8))) = ju + oP + 20
		dC = ju + (xq + 12)
		goto hX
	}
Q:
	goto hU
hV:
	m.StepsLeft = c - 1
	O1 = Fn9175(m, jt, 20, 4)
	a = m.M
	c = m.StepsLeft
	O2 = m.G1
	if O2 == 1 {
		goto hZ
	}
	xs = O1
	goto hW
hY:
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = oN
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = oL
	*(*uint16)(unsafe.Add(a, uint32(dC)+2)) = uint16(oO)
	O4 = 63
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(O4)
	agI = *(*int64)(unsafe.Add(a, uint32(oM)))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = agI
	xt = dC
	goto P
gi:
	Pg = *(*int32)(unsafe.Add(a, uint32(Y)))
	xu = Pg + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xu
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	Ph = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	jv = xu
	jw = b + 288
	cS = Ph
	cT = b + 280
	cU = b + 272
	cV = b + 264
	cW = b + 256
	cX = b + 248
	goto gj
gk:
	m.StepsLeft = c - 1
	Pj = Fn9260(m, cS, jv, 0, jw, cT, cU, cV, cW, cX)
	a = m.M
	c = m.StepsLeft
	Pk = m.G1
	if Pk == 1 {
		f = d
		g = b
		h = Y
		i = jv
		j = e4
		k = aC
		l = jw
		n = aD
		o = e7
		p = P
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		x = an
		y = z
		w = 25
		goto a
	}
	bm = Pj
	goto gl
gm:
	xv = bm + 48
	*(*int32)(unsafe.Add(a, uint32(xv))) = e4
	*(*int32)(unsafe.Add(a, uint32(bm+16))) = e7
	*(*int64)(unsafe.Add(a, uint32(bm+8))) = z&4294967295 | an<<32
	gu = bm + 28
	oQ = xv
	goto gn
gp:
	Pn = m.G1
	if Pn == 2 {
		goto h0
	}
	jy = aD
	oR = aC
	oS = 16794590
	oT = 5
h1:
	Pw = m.G1
	Px = m.G1
	if Px == 2 {
		goto h2
	}
	xw = 0
h3:
	if base.B2i32(Pw == 0)|base.B2i32(xw == 0) != 0 {
		goto h4
	}
	xx = jy
h5:
	PG = m.G1
	if PG == 0 {
		goto h6
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	PQ = m.G1
	if PQ == 1 {
		f = d
		g = b
		h = Y
		i = bm
		j = gu
		k = aC
		l = oQ
		n = aD
		o = e7
		p = P
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		x = an
		y = z
		w = 26
		goto a
	}
	jA = xy
	goto gq
h0:
	Po = m.G2
	Pp = m.G2
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)))
	*(*int32)(unsafe.Add(a, uint32(Po))) = Pq - 16
	Pr = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(Pr)))
	Ps = *(*int32)(unsafe.Add(a, uint32(jx)))
	Pt = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	Pu = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	Pv = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	jy = Ps
	oR = Pt
	oS = Pu
	oT = Pv
	goto h1
h7:
	PH = m.G2
	PI = *(*int32)(unsafe.Add(a, uint32(PH)))
	*(*int32)(unsafe.Add(a, uint32(PI))) = 0
	PJ = m.G2
	PK = m.G2
	PL = *(*int32)(unsafe.Add(a, uint32(PK)))
	*(*int32)(unsafe.Add(a, uint32(PJ))) = PL + 4
	PM = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(PM)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jy
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = oR
	*(*int32)(unsafe.Add(a, uint32(jz)+8)) = oS
	*(*int32)(unsafe.Add(a, uint32(jz)+12)) = oT
	PN = m.G2
	PO = m.G2
	PP = *(*int32)(unsafe.Add(a, uint32(PO)))
	*(*int32)(unsafe.Add(a, uint32(PN))) = PP + 16
	xy = 0
	goto R
h2:
	Py = m.G2
	Pz = m.G2
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)))
	*(*int32)(unsafe.Add(a, uint32(Py))) = PA - 4
	PB = m.G2
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	PD = *(*int32)(unsafe.Add(a, uint32(PC)))
	xw = PD
	goto h3
h4:
	m.StepsLeft = c - 1
	PE = Fn9214(m, jy, oR, oS, oT, 2)
	a = m.M
	c = m.StepsLeft
	PF = m.G1
	if PF == 1 {
		goto h7
	}
	xx = PE
	goto h5
h6:
	xy = xx
	goto R
gr:
	*(*int32)(unsafe.Add(a, uint32(gu))) = jA
	goto gs
gt:
	xz = 2
	PT = m.G1
	if PT == xz {
		goto h8
	}
	jC = aD
	oU = aC
	oV = 16927676
	oW = xz
h9:
	P2 = m.G1
	P3 = m.G1
	if P3 == 2 {
		goto ia
	}
	xA = 0
ib:
	if base.B2i32(P2 == 0)|base.B2i32(xA == 0) != 0 {
		goto ic
	}
	xB = jC
id:
	Qc = m.G1
	if Qc == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Qm = m.G1
	if Qm == 1 {
		f = d
		g = b
		h = Y
		i = bm
		j = gu
		k = aC
		l = jA
		n = aD
		o = e7
		p = P
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		x = an
		y = z
		w = 27
		goto a
	}
	gv = xC
	goto gu
h8:
	PU = m.G2
	PV = m.G2
	PW = *(*int32)(unsafe.Add(a, uint32(PV)))
	*(*int32)(unsafe.Add(a, uint32(PU))) = PW - 16
	PX = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(PX)))
	PY = *(*int32)(unsafe.Add(a, uint32(jB)))
	PZ = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	P0 = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	P1 = *(*int32)(unsafe.Add(a, uint32(jB)+12))
	jC = PY
	oU = PZ
	oV = P0
	oW = P1
	goto h9
ig:
	Qd = m.G2
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)))
	*(*int32)(unsafe.Add(a, uint32(Qe))) = 0
	Qf = m.G2
	Qg = m.G2
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)))
	*(*int32)(unsafe.Add(a, uint32(Qf))) = Qh + 4
	Qi = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(Qi)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jC
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = oU
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = oV
	*(*int32)(unsafe.Add(a, uint32(jD)+12)) = oW
	Qj = m.G2
	Qk = m.G2
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)))
	*(*int32)(unsafe.Add(a, uint32(Qj))) = Ql + 16
	xC = 0
	goto S
ia:
	P4 = m.G2
	P5 = m.G2
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)))
	*(*int32)(unsafe.Add(a, uint32(P4))) = P6 - 4
	P7 = m.G2
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)))
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)))
	xA = P9
	goto ib
ic:
	m.StepsLeft = c - 1
	Qa = Fn9214(m, jC, oU, oV, oW, 2)
	a = m.M
	c = m.StepsLeft
	Qb = m.G1
	if Qb == 1 {
		goto ig
	}
	xB = Qa
	goto id
ie:
	xC = xB
	goto S
gv:
	Qo = *(*int32)(unsafe.Add(a, uint32(Y)))
	xD = Qo + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xD
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f3
	Qp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f3
	jE = Qp
	jF = b + 240
	gw = xD
	gx = b + 232
	gy = b + 224
	goto gw
gx:
	jG = 0
	Qr = m.G1
	if Qr == 2 {
		goto ih
	}
	jH = jE
	oX = gw
	oY = jG
	oZ = jF
	o0 = gv
	o1 = gx
	o2 = bm
	o3 = gy
	xE = jG
ii:
	QF = m.G1
	if QF == 2 {
		goto ij
	}
	xF = jG
ik:
	QM = m.G1
	if QM == 0 {
		goto il
	}
	dD = xE
	xH = jG
im:
	QN = m.G1
	if QN == 0 {
		goto in
	}
io:
	QP = m.G1
	xK = 0
	if base.B2i32(QP == xK)|base.B2i32(xF == xK) != 0 {
		goto ip
	}
	xL = dD
iq:
	bn = xL
ir:
	QS = m.G1
	if QS == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Q3 = m.G1
	if Q3 == 1 {
		f = d
		g = b
		h = jE
		i = bm
		j = jF
		k = gw
		l = gx
		n = gv
		o = gy
		p = P
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		x = an
		y = z
		w = 28
		goto a
	}
	cg = xM
	goto gy
ih:
	Qs = m.G2
	Qt = m.G2
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)))
	*(*int32)(unsafe.Add(a, uint32(Qs))) = Qu - 36
	Qv = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(Qv)))
	Qw = *(*int32)(unsafe.Add(a, uint32(ce)))
	Qx = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	Qy = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	Qz = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	QA = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	QB = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	QC = *(*int32)(unsafe.Add(a, uint32(ce)+28))
	QD = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	QE = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	jH = Qw
	oX = QE
	oY = Qx
	oZ = Qy
	o0 = Qz
	o1 = QA
	o2 = QB
	o3 = QC
	xE = QD
	goto ii
it:
	QU = m.G2
	QV = *(*int32)(unsafe.Add(a, uint32(QU)))
	*(*int32)(unsafe.Add(a, uint32(QV))) = 0
	QW = m.G2
	QX = m.G2
	QY = *(*int32)(unsafe.Add(a, uint32(QX)))
	*(*int32)(unsafe.Add(a, uint32(QW))) = QY + 4
	QZ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(QZ)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = jH
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = oX
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = oY
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = oZ
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = o0
	*(*int32)(unsafe.Add(a, uint32(cf)+20)) = o1
	*(*int32)(unsafe.Add(a, uint32(cf)+24)) = o2
	*(*int32)(unsafe.Add(a, uint32(cf)+28)) = o3
	*(*int32)(unsafe.Add(a, uint32(cf)+32)) = dD
	Q0 = m.G2
	Q1 = m.G2
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)))
	*(*int32)(unsafe.Add(a, uint32(Q0))) = Q2 + 36
	xM = 0
	goto T
ij:
	QG = m.G2
	QH = m.G2
	QI = *(*int32)(unsafe.Add(a, uint32(QH)))
	*(*int32)(unsafe.Add(a, uint32(QG))) = QI - 4
	QJ = m.G2
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)))
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	xF = QL
	goto ik
il:
	xG = *(*int32)(unsafe.Add(a, uint32(jH)))
	dD = xG
	xH = base.B2i32(xG == 0)
	goto im
in:
	if xH != 0 {
		goto U
	}
	QO = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	o4 = *(*int32)(unsafe.Add(a, uint32(dD+8)))
	xI = QO - o4
	xJ = dD + o4
	jI = (-12 - xJ) & 3
	if uint32(xI) < uint32(jI) {
		goto U
	}
	if !(uint32(xI-jI) < 40) {
		*(*int32)(unsafe.Add(a, uint32(dD+8))) = jI + o4 + 40
		bn = jI + (xJ + 12)
		goto ir
	}
U:
	goto io
ip:
	m.StepsLeft = c - 1
	QQ = Fn9175(m, jH, 40, 4)
	a = m.M
	c = m.StepsLeft
	QR = m.G1
	if QR == 1 {
		goto it
	}
	xL = QQ
	goto iq
is:
	*(*int32)(unsafe.Add(a, uint32(bn)+28)) = o2
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = o0
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = oX
	*(*uint16)(unsafe.Add(a, uint32(bn)+2)) = uint16(oY)
	QT = 65
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(QT)
	agJ = *(*int64)(unsafe.Add(a, uint32(o3)))
	*(*int64)(unsafe.Add(a, uint32(bn)+32)) = agJ
	agK = *(*int64)(unsafe.Add(a, uint32(o1)))
	*(*int64)(unsafe.Add(a, uint32(bn)+20)) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(oZ)))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = agL
	xM = bn
	goto T
gz:
	if P != 0 {
		goto iu
	}
iv:
	agM = *(*int64)(unsafe.Add(a, uint32(cg+8)))
	xQ = gw
	xR = gx
	xS = gv
	uv = agM
iw:
	Ra = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = uv
	Rb = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if Rb == 121 {
		goto ix
	}
	xT = xS
iy:
	jK = Ra
	jL = P + 16
	o9 = xQ
	pa = xR
	pb = xT
	uw = uv
	goto gA
iz:
	xN = 8
	gz = *(*int32)(unsafe.Add(a, uint32(cg+xN)))
	xO = 12
	Q6 = *(*int32)(unsafe.Add(a, uint32(cg+xO)))
	o5 = gz + Q6
	jJ = *(*int32)(unsafe.Add(a, uint32(P+xN)))
	Q7 = *(*int32)(unsafe.Add(a, uint32(P+xO)))
	o6 = jJ + Q7
	Q8 = base.B2i32(uint32(o5) < uint32(o6))
	if uint32(o5) < uint32(o6) {
		goto iA
	}
	xP = o5
iB:
	Q9 = base.B2i32(uint32(jJ) < uint32(gz))
	if uint32(jJ) < uint32(gz) {
		goto iC
	}
	o7 = gz
iD:
	xQ = Q9
	xR = Q8
	xS = gz
	uv = base.I64_extend_i32_u(xP-o7)<<32 | base.I64_extend_i32_u(o7)
	goto iw
iu:
	Q5 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if Q5 != 0 {
		goto iz
	}
	goto iv
iA:
	xP = o6
	goto iB
iC:
	o7 = jJ
	goto iD
ix:
	o8 = P + 2
	Rc = int32(*(*uint16)(unsafe.Add(a, uint32(o8))))
	Rd = Rc | 4
	*(*uint16)(unsafe.Add(a, uint32(o8))) = uint16(Rd)
	xT = o8
	goto iy
gB:
	Rf = m.G1
	if Rf == 2 {
		goto iE
	}
	pc = cg
	xU = F
	xV = F
	cY = jL
	jM = jK
	jN = F
iF:
	Rq = m.G1
	if Rq == 2 {
		goto iG
	}
	pd = F
iH:
	Rx = m.G1
	if Rx == 0 {
		goto iI
	}
	gA = xU
	cZ = xV
iJ:
	Ry = m.G1
	if Ry == 0 {
		goto iK
	}
	dE = gA
	xY = F
	e9 = jN
iL:
	Rz = m.G1
	if Rz == 0 {
		goto iM
	}
iN:
	RB = m.G1
	x1 = 0
	if base.B2i32(RB == x1)|base.B2i32(pd == x1) != 0 {
		goto iO
	}
	x2 = dE
iP:
	RE = m.G1
	if RE == 0 {
		goto iQ
	}
	x3 = cZ
iR:
	gB = x2
	jP = x3
iS:
	RG = m.G1
	if RG == 0 {
		goto iT
	}
	pf = gB
	pg = jP
	ph = e9
V:
	RJ = m.G1
	if base.B2i32(RJ == 0)|base.B2i32(pd == 1) != 0 {
		goto iU
	}
iV:
	Sf = m.G1
	if Sf == 0 {
		goto iW
	}
W:
	Sp = m.G1
	if Sp == 1 {
		f = d
		g = b
		h = cg
		i = jK
		j = jL
		k = o9
		l = pa
		n = pb
		o = gy
		p = P
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		x = uw
		y = z
		w = 29
		goto a
	}
	goto gC
iE:
	Rg = m.G2
	Rh = m.G2
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	*(*int32)(unsafe.Add(a, uint32(Rg))) = Ri - 24
	Rj = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(Rj)))
	Rk = *(*int32)(unsafe.Add(a, uint32(e8)))
	Rl = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	Rm = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	Rn = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	Ro = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	Rp = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	pc = Rp
	xU = Rl
	xV = Rm
	cY = Ro
	jM = Rk
	jN = Rn
	goto iF
X:
	Sg = m.G2
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)))
	*(*int32)(unsafe.Add(a, uint32(Sh))) = yh
	Si = m.G2
	Sj = m.G2
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj)))
	*(*int32)(unsafe.Add(a, uint32(Si))) = Sk + 4
	Sl = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(Sl)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = jM
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = pc
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = ye
	*(*int32)(unsafe.Add(a, uint32(fa)+16)) = yf
	*(*int32)(unsafe.Add(a, uint32(fa)+20)) = yg
	Sm = m.G2
	Sn = m.G2
	So = *(*int32)(unsafe.Add(a, uint32(Sn)))
	*(*int32)(unsafe.Add(a, uint32(Sm))) = So + 24
	goto W
iG:
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt - 4
	Ru = m.G2
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	pd = Rw
	goto iH
iI:
	xW = *(*int32)(unsafe.Add(a, uint32(cY)))
	gA = base.B2i32(xW == -1)
	cZ = xW
	goto iJ
iK:
	if gA != 0 {
		pf = gA
		pg = cZ
		ph = jN
		goto V
	}
	if 1073741823 <= uint32(cZ) {
		pf = gA
		pg = cZ
		ph = jN
		goto V
	}
	xX = *(*int32)(unsafe.Add(a, uint32(jM)))
	dE = xX
	xY = base.B2i32(xX == 0)
	e9 = cZ<<2 + 4
	goto iL
iM:
	if xY != 0 {
		goto Y
	}
	RA = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	pe = *(*int32)(unsafe.Add(a, uint32(dE+8)))
	xZ = RA - pe
	x0 = dE + pe
	jO = (-12 - x0) & 3
	if uint32(xZ) < uint32(jO) {
		goto Y
	}
	if !(uint32(xZ-jO) < uint32(e9)) {
		*(*int32)(unsafe.Add(a, uint32(dE+8))) = jO + (e9 + pe)
		gB = jO + (x0 + 12)
		jP = cZ
		goto iS
	}
Y:
	goto iN
iO:
	m.StepsLeft = c - 1
	RC = Fn9175(m, jM, e9, 4)
	a = m.M
	c = m.StepsLeft
	RD = m.G1
	if RD == 1 {
		ye = dE
		yf = cZ
		yg = e9
		yh = 0
		goto X
	}
	x2 = RC
	goto iP
iQ:
	RF = *(*int32)(unsafe.Add(a, uint32(cY)))
	x3 = RF
	goto iR
iT:
	*(*int32)(unsafe.Add(a, uint32(gB))) = pc
	if jP != 0 {
		goto iX
	}
	x6 = 1
iY:
	*(*int32)(unsafe.Add(a, uint32(cY))) = x6
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = gB
	goto W
iX:
	x4 = jP << 2
	if x4 != 0 {
		goto iZ
	}
i0:
	RI = *(*int32)(unsafe.Add(a, uint32(cY)))
	x6 = RI + 1
	goto iY
iZ:
	x5 = 4
	RH = *(*int32)(unsafe.Add(a, uint32(cY+x5)))
	base.MemoryCopy(m, gB+x5, RH, x4)
	goto i0
iU:
	x7 = 0
	RK = m.G1
	if RK == 2 {
		goto i1
	}
	x8 = x7
i2:
	RR = m.G1
	if RR == 2 {
		goto i3
	}
	x9 = x7
i4:
	RY = m.G1
	if RY == 0 {
		goto i5
	}
	pi = x8
i6:
	R0 = m.G1
	ya = 0
	if base.B2i32(R0 == ya)|base.B2i32(x9 == ya) != 0 {
		goto i7
	}
i8:
	R3 = m.G1
	if R3 == 0 {
		goto i9
	}
ja:
	yd = 1
	Se = m.G1
	if Se == yd {
		ye = pf
		yf = pg
		yg = ph
		yh = yd
		goto X
	}
	goto iV
i1:
	RL = m.G2
	RM = m.G2
	RN = *(*int32)(unsafe.Add(a, uint32(RM)))
	*(*int32)(unsafe.Add(a, uint32(RL))) = RN - 4
	RO = m.G2
	RP = *(*int32)(unsafe.Add(a, uint32(RO)))
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)))
	x8 = RQ
	goto i2
jb:
	R4 = m.G2
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	*(*int32)(unsafe.Add(a, uint32(R5))) = 0
	R6 = m.G2
	R7 = m.G2
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)))
	yc = 4
	*(*int32)(unsafe.Add(a, uint32(R6))) = R8 + yc
	R9 = m.G2
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)))
	*(*int32)(unsafe.Add(a, uint32(Sa))) = pi
	Sb = m.G2
	Sc = m.G2
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)))
	*(*int32)(unsafe.Add(a, uint32(Sb))) = Sd + yc
	goto ja
i3:
	RS = m.G2
	RT = m.G2
	RU = *(*int32)(unsafe.Add(a, uint32(RT)))
	*(*int32)(unsafe.Add(a, uint32(RS))) = RU - 4
	RV = m.G2
	RW = *(*int32)(unsafe.Add(a, uint32(RV)))
	RX = *(*int32)(unsafe.Add(a, uint32(RW)))
	x9 = RX
	goto i4
i5:
	RZ = *(*int32)(unsafe.Add(a, _consts[65]))
	pi = RZ
	goto i6
i7:
	yb = 1
	m.StepsLeft = c - 1
	R1 = Fn9807(m, 17001842, 33, yb, pi)
	a = m.M
	c = m.StepsLeft
	R2 = m.G1
	if R2 == yb {
		goto jb
	}
	goto i8
i9:
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	pj = cg + 2
	Sr = int32(*(*uint16)(unsafe.Add(a, uint32(pj))))
	yi = Sr | 1
	*(*uint16)(unsafe.Add(a, uint32(pj))) = uint16(yi)
	yj = pj
	yk = yi
	goto gE
bT:
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f4
	T = d + 4
	U = d + 364
	goto bU
bV:
	yn = 2
	Su = m.G1
	if Su == yn {
		goto jc
	}
	jS = T
	po = U
	pp = 16951774
	pq = yn
jd:
	SD = m.G1
	SE = m.G1
	if SE == 2 {
		goto je
	}
	yo = 0
jf:
	if base.B2i32(SD == 0)|base.B2i32(yo == 0) != 0 {
		goto jg
	}
	yp = jS
jh:
	SN = m.G1
	if SN == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	SX = m.G1
	if SX == 1 {
		f = d
		g = b
		h = pk
		i = pl
		j = pm
		k = jQ
		l = gC
		n = pn
		o = T
		p = I
		q = U
		r = dF
		s = dG
		t = dH
		u = dI
		v = K
		x = N
		y = z
		w = 30
		goto a
	}
	jU = yq
	goto bW
jc:
	Sv = m.G2
	Sw = m.G2
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)))
	*(*int32)(unsafe.Add(a, uint32(Sv))) = Sx - 16
	Sy = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(Sy)))
	Sz = *(*int32)(unsafe.Add(a, uint32(jR)))
	SA = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	SB = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	SC = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	jS = Sz
	po = SA
	pp = SB
	pq = SC
	goto jd
jj:
	SO = m.G2
	SP = *(*int32)(unsafe.Add(a, uint32(SO)))
	*(*int32)(unsafe.Add(a, uint32(SP))) = 0
	SQ = m.G2
	SR = m.G2
	SS = *(*int32)(unsafe.Add(a, uint32(SR)))
	*(*int32)(unsafe.Add(a, uint32(SQ))) = SS + 4
	ST = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(ST)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jS
	*(*int32)(unsafe.Add(a, uint32(jT)+4)) = po
	*(*int32)(unsafe.Add(a, uint32(jT)+8)) = pp
	*(*int32)(unsafe.Add(a, uint32(jT)+12)) = pq
	SU = m.G2
	SV = m.G2
	SW = *(*int32)(unsafe.Add(a, uint32(SV)))
	*(*int32)(unsafe.Add(a, uint32(SU))) = SW + 16
	yq = 0
	goto Z
je:
	SF = m.G2
	SG = m.G2
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	*(*int32)(unsafe.Add(a, uint32(SF))) = SH - 4
	SI = m.G2
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)))
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	yo = SK
	goto jf
jg:
	m.StepsLeft = c - 1
	SL = Fn9214(m, jS, po, pp, pq, 2)
	a = m.M
	c = m.StepsLeft
	SM = m.G1
	if SM == 1 {
		goto jj
	}
	yp = SL
	goto jh
ji:
	yq = yp
	goto Z
bX:
	yr = d + 28
	SZ = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = SZ + 1
	*(*int32)(unsafe.Add(a, uint32(yr))) = ys
	EP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = EP
	S0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = EP
	jV = ys
	gD = b + 216
	jW = S0
	goto bY
bZ:
	jX = 0
	S2 = m.G1
	if S2 == 2 {
		goto jk
	}
	jY = jW
	pr = jV
	ps = gD
	pt = jU
	yt = jX
	pu = jX
jl:
	Td = m.G1
	if Td == 2 {
		goto jm
	}
	yu = jX
jn:
	Tk = m.G1
	if Tk == 0 {
		goto jo
	}
	dJ = yt
	yw = jX
jp:
	Tl = m.G1
	if Tl == 0 {
		goto jq
	}
jr:
	Tn = m.G1
	yz = 0
	if base.B2i32(Tn == yz)|base.B2i32(yu == yz) != 0 {
		goto js
	}
	yA = dJ
jt:
	dK = yA
ju:
	Tq = m.G1
	if Tq == 0 {
		goto jv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	TB = m.G1
	if TB == 1 {
		f = d
		g = b
		h = jU
		i = jV
		j = gD
		k = jQ
		l = gC
		n = jW
		o = T
		p = I
		q = U
		r = dF
		s = dG
		t = dH
		u = dI
		v = K
		x = N
		y = z
		w = 31
		goto a
	}
	bo = yB
	goto b0
jk:
	S3 = m.G2
	S4 = m.G2
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)))
	*(*int32)(unsafe.Add(a, uint32(S3))) = S5 - 24
	S6 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(S6)))
	S7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	S8 = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	S9 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	Ta = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	Tb = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	Tc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	jY = S7
	pr = Tc
	ps = S9
	pt = Ta
	yt = Tb
	pu = S8
	goto jl
jw:
	Ts = m.G2
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)))
	*(*int32)(unsafe.Add(a, uint32(Tt))) = 0
	Tu = m.G2
	Tv = m.G2
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	*(*int32)(unsafe.Add(a, uint32(Tu))) = Tw + 4
	Tx = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(Tx)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = jY
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = pr
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = pu
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = ps
	*(*int32)(unsafe.Add(a, uint32(fc)+16)) = pt
	*(*int32)(unsafe.Add(a, uint32(fc)+20)) = dJ
	Ty = m.G2
	Tz = m.G2
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)))
	*(*int32)(unsafe.Add(a, uint32(Ty))) = TA + 24
	yB = 0
	goto aa
jm:
	Te = m.G2
	Tf = m.G2
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)))
	*(*int32)(unsafe.Add(a, uint32(Te))) = Tg - 4
	Th = m.G2
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)))
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)))
	yu = Tj
	goto jn
jo:
	yv = *(*int32)(unsafe.Add(a, uint32(jY)))
	dJ = yv
	yw = base.B2i32(yv == 0)
	goto jp
jq:
	if yw != 0 {
		goto ab
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	pv = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	yx = Tm - pv
	yy = dJ + pv
	jZ = (-12 - yy) & 3
	if uint32(yx) < uint32(jZ) {
		goto ab
	}
	if !(uint32(yx-jZ) < 20) {
		*(*int32)(unsafe.Add(a, uint32(dJ+8))) = jZ + pv + 20
		dK = jZ + (yy + 12)
		goto ju
	}
ab:
	goto jr
js:
	m.StepsLeft = c - 1
	To = Fn9175(m, jY, 20, 4)
	a = m.M
	c = m.StepsLeft
	Tp = m.G1
	if Tp == 1 {
		goto jw
	}
	yA = To
	goto jt
jv:
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = pt
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = pr
	*(*uint16)(unsafe.Add(a, uint32(dK)+2)) = uint16(pu)
	Tr = 63
	*(*uint16)(unsafe.Add(a, uint32(dK))) = uint16(Tr)
	agN = *(*int64)(unsafe.Add(a, uint32(ps)))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = agN
	yB = dK
	goto aa
b1:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if j0 != 0 {
		goto jx
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = pw
	yC = pw
	j1 = pw
jy:
	TF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	TG = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	px = yC + TG
	if uint32(j1+TF) < uint32(px) {
		goto jz
	}
jA:
	TH = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if TH == 140 {
		goto jB
	}
	yF = j1
	yG = gD
jC:
	if j0 == -1 {
		ly = bo
		lz = yF
		lA = yG
		lB = j0
		lC = gC
		lD = px
		lE = T
		lF = I
		lG = U
		lH = dF
		lI = dG
		lJ = dH
		lK = dI
		lL = K
		mW = N
		mX = z
		goto u
	}
	yH = *(*int32)(unsafe.Add(a, uint32(b)+484))
	Z = d + 156
	fd = yH
	gE = j0
	gF = base.B2i32(yH&31 == 0)
	ar = b + 480
	goto b2
jx:
	TD = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	TE = *(*int32)(unsafe.Add(a, uint32(b)+488))
	yC = TD
	j1 = TE
	goto jy
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = px - j1
	goto jA
jB:
	py = int32(*(*uint16)(unsafe.Add(a, uint32(b)+496)))
	yD = 32
	yE = py&yD + yD
	TI = py | yE
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(TI)
	yF = py
	yG = yE
	goto jC
b3:
	*(*int32)(unsafe.Add(a, uint32(fd))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fd + 4
	yI = gE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = yI
	yJ = yI
	goto b6
b4:
	m.StepsLeft = c - 1
	Fn9249(m, Z, ar, bo)
	a = m.M
	c = m.StepsLeft
	TL = m.G1
	if TL == 1 {
		f = d
		g = b
		h = bo
		i = Z
		j = fd
		k = gE
		l = gF
		n = ar
		o = T
		p = I
		q = U
		r = dF
		s = dG
		t = dH
		u = dI
		v = K
		x = N
		y = z
		w = 32
		goto a
	}
	goto b5
b7:
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(d+476))))
	j2 = base.B2i32(TN&4 == 0)
	goto b8
b9:
	if j2 != 0 {
		zz = j2
		kt = fd
		zA = gE
		gM = gF
		gN = dF
		gO = dG
		gP = dH
		ck = dI
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	pz = d + 28
	TP = *(*int32)(unsafe.Add(a, uint32(pz)))
	yK = TP + 1
	*(*int32)(unsafe.Add(a, uint32(pz))) = yK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 16833489
	TQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	agO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = agO
	gG = pz
	j3 = TQ
	j4 = yK
	j5 = b + 208
	c0 = b + 200
	ch = b + 192
	a1 = b + 184
	a2 = b + 176
	goto ca
cb:
	pA = 0
	TS = m.G1
	if TS == 2 {
		goto jD
	}
	j6 = j3
	pB = j4
	pC = 18
	pD = j5
	pE = c0
	pF = ch
	pG = a1
	pH = a2
	yL = pA
jE:
	T6 = m.G1
	if T6 == 2 {
		goto jF
	}
	yM = pA
jG:
	Ud = m.G1
	if Ud == 0 {
		goto jH
	}
	dL = yL
	yO = pA
jI:
	Ue = m.G1
	if Ue == 0 {
		goto jJ
	}
jK:
	Ug = m.G1
	yR = 0
	if base.B2i32(Ug == yR)|base.B2i32(yM == yR) != 0 {
		goto jL
	}
	yS = dL
jM:
	bp = yS
jN:
	Uj = m.G1
	if Uj == 0 {
		goto jO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Uu = m.G1
	if Uu == 1 {
		f = d
		g = b
		h = gG
		i = Z
		j = j3
		k = j4
		l = j5
		n = ar
		o = T
		p = I
		q = U
		r = c0
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 33
		goto a
	}
	fe = yT
	goto cc
jD:
	TT = m.G2
	TU = m.G2
	TV = *(*int32)(unsafe.Add(a, uint32(TU)))
	*(*int32)(unsafe.Add(a, uint32(TT))) = TV - 36
	TW = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(TW)))
	TX = *(*int32)(unsafe.Add(a, uint32(ci)))
	TY = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	TZ = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	T0 = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	T1 = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	T2 = *(*int32)(unsafe.Add(a, uint32(ci)+24))
	T3 = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	T4 = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	T5 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	j6 = TX
	pB = T5
	pC = TY
	pD = TZ
	pE = T0
	pF = T1
	pG = T2
	pH = T3
	yL = T4
	goto jE
jP:
	Ul = m.G2
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)))
	*(*int32)(unsafe.Add(a, uint32(Um))) = 0
	Un = m.G2
	Uo = m.G2
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)))
	*(*int32)(unsafe.Add(a, uint32(Un))) = Up + 4
	Uq = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(Uq)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = pB
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = pC
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = pD
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = pE
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = pF
	*(*int32)(unsafe.Add(a, uint32(cj)+24)) = pG
	*(*int32)(unsafe.Add(a, uint32(cj)+28)) = pH
	*(*int32)(unsafe.Add(a, uint32(cj)+32)) = dL
	Ur = m.G2
	Us = m.G2
	Ut = *(*int32)(unsafe.Add(a, uint32(Us)))
	*(*int32)(unsafe.Add(a, uint32(Ur))) = Ut + 36
	yT = 0
	goto ac
jF:
	T7 = m.G2
	T8 = m.G2
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)))
	*(*int32)(unsafe.Add(a, uint32(T7))) = T9 - 4
	Ua = m.G2
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)))
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)))
	yM = Uc
	goto jG
jH:
	yN = *(*int32)(unsafe.Add(a, uint32(j6)))
	dL = yN
	yO = base.B2i32(yN == 0)
	goto jI
jJ:
	if yO != 0 {
		goto ad
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	pI = *(*int32)(unsafe.Add(a, uint32(dL+8)))
	yP = Uf - pI
	yQ = dL + pI
	j7 = (-12 - yQ) & 3
	if uint32(yP) < uint32(j7) {
		goto ad
	}
	if !(uint32(yP-j7) < 48) {
		*(*int32)(unsafe.Add(a, uint32(dL+8))) = j7 + pI + 48
		bp = j7 + (yQ + 12)
		goto jN
	}
ad:
	goto jK
jL:
	m.StepsLeft = c - 1
	Uh = Fn9175(m, j6, 48, 4)
	a = m.M
	c = m.StepsLeft
	Ui = m.G1
	if Ui == 1 {
		goto jP
	}
	yS = Uh
	goto jM
jO:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = pB
	*(*uint16)(unsafe.Add(a, uint32(bp)+2)) = uint16(pC)
	Uk = 144
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(Uk)
	agP = *(*int64)(unsafe.Add(a, uint32(pH)))
	*(*int64)(unsafe.Add(a, uint32(bp)+40)) = agP
	agQ = *(*int64)(unsafe.Add(a, uint32(pG)))
	*(*int64)(unsafe.Add(a, uint32(bp)+32)) = agQ
	agR = *(*int64)(unsafe.Add(a, uint32(pF)))
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(pE)))
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = agS
	agT = *(*int64)(unsafe.Add(a, uint32(pD)))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = agT
	yT = bp
	goto ac
cd:
	Uw = *(*int32)(unsafe.Add(a, uint32(gG)))
	yU = Uw + 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = yU
	EQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = EQ
	Ux = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = EQ
	j8 = Ux
	gH = yU
	ff = b + 168
	goto ce
cf:
	pJ = 0
	yV = 2
	Uz = m.G1
	if Uz == yV {
		goto jQ
	}
	j9 = j8
	pK = gH
	pL = ff
	yW = pJ
	pM = yV
jR:
	UJ = m.G1
	if UJ == 2 {
		goto jS
	}
	yX = pJ
jT:
	UQ = m.G1
	if UQ == 0 {
		goto jU
	}
	dM = yW
	yZ = pJ
jV:
	UR = m.G1
	if UR == 0 {
		goto jW
	}
jX:
	UT = m.G1
	y2 = 0
	if base.B2i32(UT == y2)|base.B2i32(yX == y2) != 0 {
		goto jY
	}
	y3 = dM
jZ:
	fg = y3
j0:
	UW = m.G1
	if UW == 0 {
		goto j1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	U7 = m.G1
	if U7 == 1 {
		f = d
		g = b
		h = j8
		i = Z
		j = gH
		k = fe
		l = ff
		n = ar
		o = T
		p = I
		q = U
		r = c0
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 34
		goto a
	}
	kb = y4
	goto cg
jQ:
	UA = m.G2
	UB = m.G2
	UC = *(*int32)(unsafe.Add(a, uint32(UB)))
	*(*int32)(unsafe.Add(a, uint32(UA))) = UC - 20
	UD = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(UD)))
	UE = *(*int32)(unsafe.Add(a, uint32(gI)))
	UF = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	UG = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	UH = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	UI = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	j9 = UE
	pK = UI
	pL = UG
	yW = UH
	pM = UF
	goto jR
j2:
	UY = m.G2
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)))
	*(*int32)(unsafe.Add(a, uint32(UZ))) = 0
	U0 = m.G2
	U1 = m.G2
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)))
	*(*int32)(unsafe.Add(a, uint32(U0))) = U2 + 4
	U3 = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(U3)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = j9
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = pK
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = pM
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = pL
	*(*int32)(unsafe.Add(a, uint32(gJ)+16)) = dM
	U4 = m.G2
	U5 = m.G2
	U6 = *(*int32)(unsafe.Add(a, uint32(U5)))
	*(*int32)(unsafe.Add(a, uint32(U4))) = U6 + 20
	y4 = 0
	goto ae
jS:
	UK = m.G2
	UL = m.G2
	UM = *(*int32)(unsafe.Add(a, uint32(UL)))
	*(*int32)(unsafe.Add(a, uint32(UK))) = UM - 4
	UN = m.G2
	UO = *(*int32)(unsafe.Add(a, uint32(UN)))
	UP = *(*int32)(unsafe.Add(a, uint32(UO)))
	yX = UP
	goto jT
jU:
	yY = *(*int32)(unsafe.Add(a, uint32(j9)))
	dM = yY
	yZ = base.B2i32(yY == 0)
	goto jV
jW:
	if yZ != 0 {
		goto af
	}
	US = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	pN = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	y0 = US - pN
	y1 = dM + pN
	ka = (-12 - y1) & 3
	if uint32(y0) < uint32(ka) {
		goto af
	}
	if !(uint32(y0-ka) < 16) {
		*(*int32)(unsafe.Add(a, uint32(dM+8))) = ka + pN + 16
		fg = ka + (y1 + 12)
		goto j0
	}
af:
	goto jX
jY:
	m.StepsLeft = c - 1
	UU = Fn9175(m, j9, 16, 4)
	a = m.M
	c = m.StepsLeft
	UV = m.G1
	if UV == 1 {
		goto j2
	}
	y3 = UU
	goto jZ
j1:
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = pK
	*(*uint16)(unsafe.Add(a, uint32(fg)+2)) = uint16(pM)
	UX = 145
	*(*uint16)(unsafe.Add(a, uint32(fg))) = uint16(UX)
	agU = *(*int64)(unsafe.Add(a, uint32(pL)))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = agU
	y4 = fg
	goto ae
ch:
	m.StepsLeft = c - 1
	U9 = Fn9369(m, d, fe, 0, kb)
	a = m.M
	c = m.StepsLeft
	Va = m.G1
	if Va == 1 {
		f = d
		g = b
		h = kb
		i = Z
		j = gH
		k = fe
		l = ff
		n = ar
		o = T
		p = I
		q = U
		r = c0
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 35
		goto a
	}
	dN = U9
	goto ci
cj:
	y5 = 2
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(dN+y5))))
	if Vc&y5 == 0 {
		goto j3
	}
j4:
	Ve = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if Ve != 8 {
		pP = fe
		pQ = ff
		goto ag
	}
	Vf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+466)) = uint8(Vf)
	y6 = *(*int32)(unsafe.Add(a, uint32(dN+16)))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y6))))
	kc = base.B2i32(gK == 144)
	if gK == 144 {
		pR = gK
		pS = kc
		goto ah
	}
	pO = base.B2i32(gK != 87)
	if gK != 87 {
		pP = pO
		pQ = kc
		goto ag
	}
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(y6+2))))
	if Vg&4 == 0 {
		pR = pO
		pS = kc
		goto ah
	}
	pP = pO
	pQ = kc
ag:
	Vh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+465)) = uint8(Vh)
	pR = pP
	pS = pQ
ah:
	kd = b + 456
	ke = pR
	kf = pS
	goto ck
j3:
	Vd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(Vd)
	goto j4
cl:
	m.StepsLeft = c - 1
	Fn9249(m, Z, kd, dN)
	a = m.M
	c = m.StepsLeft
	Vj = m.G1
	if Vj == 1 {
		f = d
		g = b
		h = dN
		i = Z
		j = kd
		k = ke
		l = kf
		n = ar
		o = T
		p = I
		q = U
		r = c0
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 36
		goto a
	}
	goto cm
cn:
	Vl = *(*int32)(unsafe.Add(a, uint32(d)))
	kg = Vl
	kh = b + 456
	goto co
cp:
	m.StepsLeft = c - 1
	Fn9250(m, Z, kg, kh)
	a = m.M
	c = m.StepsLeft
	Vn = m.G1
	if Vn == 1 {
		f = d
		g = b
		h = kg
		i = Z
		j = kh
		k = ke
		l = kf
		n = ar
		o = T
		p = I
		q = U
		r = c0
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 37
		goto a
	}
	goto cq
cr:
	y7 = 0
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if y8 != 0 {
		goto j5
	}
	pT = y7
	zc = y7
j6:
	zd = d + 28
	Vt = *(*int32)(unsafe.Add(a, uint32(zd)))
	ze = Vt + 1
	*(*int32)(unsafe.Add(a, uint32(zd))) = ze
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = zc - pT
	Vu = *(*int32)(unsafe.Add(a, uint32(d)))
	agV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = agW
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	if Vv != 0 {
		goto j7
	}
	pU = 4
j8:
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+466)))
	if Vw != 0 {
		goto j9
	}
	zf = pU | 8
ka:
	ki = Vu
	kj = ze
	kk = zf
	kl = b + 160
	km = b + 152
	goto cs
j5:
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	za = *(*int32)(unsafe.Add(a, uint32(y9+y8<<2-4)))
	Vp = *(*int32)(unsafe.Add(a, uint32(za+12)))
	zb = 8
	Vq = *(*int32)(unsafe.Add(a, uint32(za+zb)))
	Vr = *(*int32)(unsafe.Add(a, uint32(y9)))
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr+zb)))
	pT = Vs
	zc = Vp + Vq
	goto j6
j7:
	pU = 0
	goto j8
j9:
	zf = pU
	goto ka
ct:
	pV = 0
	Vy = m.G1
	if Vy == 2 {
		goto kb
	}
	kn = ki
	pW = kj
	pX = kk
	pY = kl
	pZ = km
	zg = pV
kc:
	VJ = m.G1
	if VJ == 2 {
		goto kd
	}
	zh = pV
ke:
	VQ = m.G1
	if VQ == 0 {
		goto kf
	}
	dO = zg
	zj = pV
kg:
	VR = m.G1
	if VR == 0 {
		goto kh
	}
ki:
	VT = m.G1
	zm = 0
	if base.B2i32(VT == zm)|base.B2i32(zh == zm) != 0 {
		goto kj
	}
	zn = dO
kk:
	dP = zn
kl:
	VW = m.G1
	if VW == 0 {
		goto km
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	V7 = m.G1
	if V7 == 1 {
		f = d
		g = b
		h = ki
		i = Z
		j = kj
		k = kk
		l = kl
		n = ar
		o = T
		p = I
		q = U
		r = km
		s = ch
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 38
		goto a
	}
	bq = zo
	goto cu
kb:
	Vz = m.G2
	VA = m.G2
	VB = *(*int32)(unsafe.Add(a, uint32(VA)))
	*(*int32)(unsafe.Add(a, uint32(Vz))) = VB - 24
	VC = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(VC)))
	VD = *(*int32)(unsafe.Add(a, uint32(fh)))
	VE = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	VF = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	VG = *(*int32)(unsafe.Add(a, uint32(fh)+16))
	VH = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	VI = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	kn = VD
	pW = VI
	pX = VE
	pY = VF
	pZ = VG
	zg = VH
	goto kc
kn:
	VY = m.G2
	VZ = *(*int32)(unsafe.Add(a, uint32(VY)))
	*(*int32)(unsafe.Add(a, uint32(VZ))) = 0
	V0 = m.G2
	V1 = m.G2
	V2 = *(*int32)(unsafe.Add(a, uint32(V1)))
	*(*int32)(unsafe.Add(a, uint32(V0))) = V2 + 4
	V3 = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(V3)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = kn
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = pW
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = pX
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = pY
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = pZ
	*(*int32)(unsafe.Add(a, uint32(fi)+20)) = dO
	V4 = m.G2
	V5 = m.G2
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)))
	*(*int32)(unsafe.Add(a, uint32(V4))) = V6 + 24
	zo = 0
	goto ai
kd:
	VK = m.G2
	VL = m.G2
	VM = *(*int32)(unsafe.Add(a, uint32(VL)))
	*(*int32)(unsafe.Add(a, uint32(VK))) = VM - 4
	VN = m.G2
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	zh = VP
	goto ke
kf:
	zi = *(*int32)(unsafe.Add(a, uint32(kn)))
	dO = zi
	zj = base.B2i32(zi == 0)
	goto kg
kh:
	if zj != 0 {
		goto aj
	}
	VS = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	p0 = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	zk = VS - p0
	zl = dO + p0
	ko = (-12 - zl) & 3
	if uint32(zk) < uint32(ko) {
		goto aj
	}
	if !(uint32(zk-ko) < 24) {
		*(*int32)(unsafe.Add(a, uint32(dO+8))) = ko + p0 + 24
		dP = ko + (zl + 12)
		goto kl
	}
aj:
	goto ki
kj:
	m.StepsLeft = c - 1
	VU = Fn9175(m, kn, 24, 4)
	a = m.M
	c = m.StepsLeft
	VV = m.G1
	if VV == 1 {
		goto kn
	}
	zn = VU
	goto kk
km:
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = pW
	*(*uint16)(unsafe.Add(a, uint32(dP)+2)) = uint16(pX)
	VX = 91
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(VX)
	agX = *(*int64)(unsafe.Add(a, uint32(pZ)))
	*(*int64)(unsafe.Add(a, uint32(dP)+16)) = agX
	agY = *(*int64)(unsafe.Add(a, uint32(pY)))
	*(*int64)(unsafe.Add(a, uint32(dP)+8)) = agY
	zo = dP
	goto ai
cv:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if kp != 0 {
		goto ko
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = p1
	zp = p1
	kq = p1
kp:
	p2 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	p3 = p2 + zp
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+492))
	p4 = base.B2i32(uint32(p3) <= uint32(Wb+kq))
	if p4 == 0 {
		goto kq
	}
kr:
	Wc = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if Wc == 140 {
		goto ks
	}
	zs = kq
	zt = p3
kt:
	if kp == -1 {
		ly = bq
		lz = Z
		lA = zs
		lB = kp
		lC = zt
		lD = ar
		lE = T
		lF = I
		lG = U
		lH = p4
		lI = p2
		lJ = a1
		lK = a2
		lL = K
		mW = N
		mX = z
		goto u
	}
	zu = *(*int32)(unsafe.Add(a, uint32(b)+484))
	gL = zu
	kr = kp
	ks = base.B2i32(zu&31 == 0)
	p6 = p4
	p7 = p2
	goto cw
ko:
	V9 = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	zp = V9
	kq = Wa
	goto kp
kq:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = p3 - kq
	goto kr
ks:
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+496)))
	zq = 32
	zr = p5&zq + zq
	Wd = p5 | zr
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(Wd)
	zs = p5
	zt = zr
	goto kt
cx:
	*(*int32)(unsafe.Add(a, uint32(gL))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gL + 4
	zv = kr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = zv
	zw = zv
	goto cA
cy:
	m.StepsLeft = c - 1
	Fn9249(m, Z, ar, bq)
	a = m.M
	c = m.StepsLeft
	Wg = m.G1
	if Wg == 1 {
		f = d
		g = b
		h = bq
		i = Z
		j = gL
		k = kr
		l = ks
		n = ar
		o = T
		p = I
		q = U
		r = p6
		s = p7
		t = a1
		u = a2
		v = K
		x = N
		y = z
		w = 39
		goto a
	}
	goto cz
cB:
	Wi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+496)))
	zx = Wi | 8
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(zx)
	zy = zx
	goto cC
cE:
	zB = 0
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+480))
	ku = base.B2i32(Wk == zB)
	kv = zB
	goto cF
cG:
	if ku != 0 {
		qe = ku
		qf = Z
		qg = kt
		gQ = kv
		qh = ar
		goto cO
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(d)))
	kw = Wm
	goto cH
cI:
	m.StepsLeft = c - 1
	Fn9250(m, Z, kw, ar)
	a = m.M
	c = m.StepsLeft
	Wo = m.G1
	if Wo == 1 {
		f = d
		g = b
		h = kw
		i = Z
		j = kt
		k = kv
		l = gM
		n = ar
		o = T
		p = I
		q = U
		r = gN
		s = gO
		t = gP
		u = ck
		v = K
		x = N
		y = z
		w = 40
		goto a
	}
	goto cJ
cK:
	zC = d + 28
	Wq = *(*int32)(unsafe.Add(a, uint32(zC)))
	zD = Wq + 1
	*(*int32)(unsafe.Add(a, uint32(zC))) = zD
	Wr = *(*int32)(unsafe.Add(a, uint32(d)))
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = agZ
	ag0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag0
	Ws = int32(*(*uint16)(unsafe.Add(a, uint32(b)+496)))
	kx = zD
	ky = Wr
	kz = Ws
	kA = b + 144
	kB = b + 136
	goto cL
cM:
	p8 = 0
	Wu = m.G1
	if Wu == 2 {
		goto ku
	}
	kC = ky
	p9 = kx
	qa = kz
	qb = kA
	qc = kB
	zE = p8
kv:
	WF = m.G1
	if WF == 2 {
		goto kw
	}
	zF = p8
kx:
	WM = m.G1
	if WM == 0 {
		goto ky
	}
	dQ = zE
	zH = p8
kz:
	WN = m.G1
	if WN == 0 {
		goto kA
	}
kB:
	WP = m.G1
	zK = 0
	if base.B2i32(WP == zK)|base.B2i32(zF == zK) != 0 {
		goto kC
	}
	zL = dQ
kD:
	dR = zL
kE:
	WS = m.G1
	if WS == 0 {
		goto kF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	W3 = m.G1
	if W3 == 1 {
		f = d
		g = b
		h = kx
		i = ky
		j = kz
		k = kA
		l = gM
		n = kB
		o = T
		p = I
		q = U
		r = gN
		s = gO
		t = gP
		u = ck
		v = K
		x = N
		y = z
		w = 41
		goto a
	}
	zN = zM
	goto cN
ku:
	Wv = m.G2
	Ww = m.G2
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)))
	*(*int32)(unsafe.Add(a, uint32(Wv))) = Wx - 24
	Wy = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(Wy)))
	Wz = *(*int32)(unsafe.Add(a, uint32(fj)))
	WA = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	WB = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	WC = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	WD = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	WE = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	kC = Wz
	p9 = WE
	qa = WA
	qb = WB
	qc = WC
	zE = WD
	goto kv
kG:
	WU = m.G2
	WV = *(*int32)(unsafe.Add(a, uint32(WU)))
	*(*int32)(unsafe.Add(a, uint32(WV))) = 0
	WW = m.G2
	WX = m.G2
	WY = *(*int32)(unsafe.Add(a, uint32(WX)))
	*(*int32)(unsafe.Add(a, uint32(WW))) = WY + 4
	WZ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(WZ)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = kC
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = p9
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = qa
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = qb
	*(*int32)(unsafe.Add(a, uint32(fk)+16)) = qc
	*(*int32)(unsafe.Add(a, uint32(fk)+20)) = dQ
	W0 = m.G2
	W1 = m.G2
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)))
	*(*int32)(unsafe.Add(a, uint32(W0))) = W2 + 24
	zM = 0
	goto ak
kw:
	WG = m.G2
	WH = m.G2
	WI = *(*int32)(unsafe.Add(a, uint32(WH)))
	*(*int32)(unsafe.Add(a, uint32(WG))) = WI - 4
	WJ = m.G2
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)))
	WL = *(*int32)(unsafe.Add(a, uint32(WK)))
	zF = WL
	goto kx
ky:
	zG = *(*int32)(unsafe.Add(a, uint32(kC)))
	dQ = zG
	zH = base.B2i32(zG == 0)
	goto kz
kA:
	if zH != 0 {
		goto al
	}
	WO = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	qd = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	zI = WO - qd
	zJ = dQ + qd
	kD = (-12 - zJ) & 3
	if uint32(zI) < uint32(kD) {
		goto al
	}
	if !(uint32(zI-kD) < 24) {
		*(*int32)(unsafe.Add(a, uint32(dQ+8))) = kD + qd + 24
		dR = kD + (zJ + 12)
		goto kE
	}
al:
	goto kB
kC:
	m.StepsLeft = c - 1
	WQ = Fn9175(m, kC, 24, 4)
	a = m.M
	c = m.StepsLeft
	WR = m.G1
	if WR == 1 {
		goto kG
	}
	zL = WQ
	goto kD
kF:
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = p9
	*(*uint16)(unsafe.Add(a, uint32(dR)+2)) = uint16(qa)
	WT = 5
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(WT)
	ag1 = *(*int64)(unsafe.Add(a, uint32(qc)))
	*(*int64)(unsafe.Add(a, uint32(dR)+16)) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(qb)))
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = ag2
	zM = dR
	goto ak
cP:
	W5 = m.G1
	if W5 == 2 {
		goto kH
	}
	kF = T
	qi = U
	qj = 16801875
	qk = 4
kI:
	Xe = m.G1
	Xf = m.G1
	if Xf == 2 {
		goto kJ
	}
	zO = 0
kK:
	if base.B2i32(Xe == 0)|base.B2i32(zO == 0) != 0 {
		goto kL
	}
	zP = kF
kM:
	Xo = m.G1
	if Xo == 0 {
		goto kN
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Xy = m.G1
	if Xy == 1 {
		f = d
		g = b
		h = qe
		i = qf
		j = qg
		k = gQ
		l = gM
		n = qh
		o = T
		p = I
		q = U
		r = gN
		s = gO
		t = gP
		u = ck
		v = K
		x = N
		y = z
		w = 42
		goto a
	}
	kH = zQ
	goto cQ
kH:
	W6 = m.G2
	W7 = m.G2
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)))
	*(*int32)(unsafe.Add(a, uint32(W6))) = W8 - 16
	W9 = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(W9)))
	Xa = *(*int32)(unsafe.Add(a, uint32(kE)))
	Xb = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	Xc = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	Xd = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	kF = Xa
	qi = Xb
	qj = Xc
	qk = Xd
	goto kI
kO:
	Xp = m.G2
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)))
	*(*int32)(unsafe.Add(a, uint32(Xq))) = 0
	Xr = m.G2
	Xs = m.G2
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)))
	*(*int32)(unsafe.Add(a, uint32(Xr))) = Xt + 4
	Xu = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(Xu)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kF
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = qi
	*(*int32)(unsafe.Add(a, uint32(kG)+8)) = qj
	*(*int32)(unsafe.Add(a, uint32(kG)+12)) = qk
	Xv = m.G2
	Xw = m.G2
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)))
	*(*int32)(unsafe.Add(a, uint32(Xv))) = Xx + 16
	zQ = 0
	goto am
kJ:
	Xg = m.G2
	Xh = m.G2
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)))
	*(*int32)(unsafe.Add(a, uint32(Xg))) = Xi - 4
	Xj = m.G2
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)))
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)))
	zO = Xl
	goto kK
kL:
	m.StepsLeft = c - 1
	Xm = Fn9214(m, kF, qi, qj, qk, 2)
	a = m.M
	c = m.StepsLeft
	Xn = m.G1
	if Xn == 1 {
		goto kO
	}
	zP = Xm
	goto kM
kN:
	zQ = zP
	goto am
cR:
	ql = d + 28
	XA = *(*int32)(unsafe.Add(a, uint32(ql)))
	zR = XA + 1
	*(*int32)(unsafe.Add(a, uint32(ql))) = zR
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	XB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	c1 = ql
	kI = zR
	kJ = XB
	kK = b + 128
	kL = b + 120
	kM = b + 112
	dS = b + 104
	dT = b + 96
	dU = b + 88
	goto cS
cT:
	m.StepsLeft = c - 1
	XD = Fn9260(m, kJ, kI, 32, kK, kL, kM, dS, dT, dU)
	a = m.M
	c = m.StepsLeft
	XE = m.G1
	if XE == 1 {
		f = d
		g = b
		h = c1
		i = kI
		j = kJ
		k = gQ
		l = kK
		n = kH
		o = kL
		p = I
		q = kM
		r = dS
		s = dT
		t = dU
		u = ck
		v = K
		x = N
		y = z
		w = 43
		goto a
	}
	dV = XD
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(dV+48))) = gQ
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(dV+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(dV+28))) = kH
	XG = *(*int32)(unsafe.Add(a, uint32(c1)))
	zS = XG + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	XH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	kN = b + 80
	kO = XH
	fl = b + 72
	kP = zS
	fm = b - -64
	fn = b + 56
	goto cW
cX:
	kQ = 0
	XJ = m.G1
	if XJ == 2 {
		goto kP
	}
	kR = kO
	qm = kP
	qn = kQ
	qo = kN
	qp = fl
	qq = fm
	qr = fn
	qs = dV
	qt = I
	zT = kQ
kQ:
	XY = m.G1
	if XY == 2 {
		goto kR
	}
	zU = kQ
kS:
	X5 = m.G1
	if X5 == 0 {
		goto kT
	}
	dW = zT
	zW = kQ
kU:
	X6 = m.G1
	if X6 == 0 {
		goto kV
	}
kW:
	X8 = m.G1
	zZ = 0
	if base.B2i32(X8 == zZ)|base.B2i32(zU == zZ) != 0 {
		goto kX
	}
	z0 = dW
kY:
	a3 = z0
kZ:
	Yb = m.G1
	if Yb == 0 {
		goto k0
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Ym = m.G1
	if Ym == 1 {
		f = d
		g = b
		h = c1
		i = dV
		j = kN
		k = kO
		l = fl
		n = kP
		o = fm
		p = I
		q = fn
		r = dS
		s = dT
		t = dU
		u = ck
		v = K
		x = N
		y = z
		w = 44
		goto a
	}
	dX = z1
	goto cY
kP:
	XK = m.G2
	XL = m.G2
	XM = *(*int32)(unsafe.Add(a, uint32(XL)))
	*(*int32)(unsafe.Add(a, uint32(XK))) = XM - 40
	XN = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(XN)))
	XO = *(*int32)(unsafe.Add(a, uint32(br)))
	XP = *(*int32)(unsafe.Add(a, uint32(br)+8))
	XQ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	XR = *(*int32)(unsafe.Add(a, uint32(br)+16))
	XS = *(*int32)(unsafe.Add(a, uint32(br)+20))
	XT = *(*int32)(unsafe.Add(a, uint32(br)+24))
	XU = *(*int32)(unsafe.Add(a, uint32(br)+28))
	XV = *(*int32)(unsafe.Add(a, uint32(br)+32))
	XW = *(*int32)(unsafe.Add(a, uint32(br)+36))
	XX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kR = XO
	qm = XX
	qn = XP
	qo = XQ
	qp = XR
	qq = XS
	qr = XT
	qs = XU
	qt = XV
	zT = XW
	goto kQ
k1:
	Yd = m.G2
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)))
	*(*int32)(unsafe.Add(a, uint32(Ye))) = 0
	Yf = m.G2
	Yg = m.G2
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)))
	*(*int32)(unsafe.Add(a, uint32(Yf))) = Yh + 4
	Yi = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(Yi)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = kR
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = qm
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = qn
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = qo
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = qp
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = qq
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = qr
	*(*int32)(unsafe.Add(a, uint32(bs)+28)) = qs
	*(*int32)(unsafe.Add(a, uint32(bs)+32)) = qt
	*(*int32)(unsafe.Add(a, uint32(bs)+36)) = dW
	Yj = m.G2
	Yk = m.G2
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)))
	*(*int32)(unsafe.Add(a, uint32(Yj))) = Yl + 40
	z1 = 0
	goto an
kR:
	XZ = m.G2
	X0 = m.G2
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)))
	*(*int32)(unsafe.Add(a, uint32(XZ))) = X1 - 4
	X2 = m.G2
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)))
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	zU = X4
	goto kS
kT:
	zV = *(*int32)(unsafe.Add(a, uint32(kR)))
	dW = zV
	zW = base.B2i32(zV == 0)
	goto kU
kV:
	if zW != 0 {
		goto ao
	}
	X7 = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	qu = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	zX = X7 - qu
	zY = dW + qu
	kS = (-12 - zY) & 3
	if uint32(zX) < uint32(kS) {
		goto ao
	}
	if !(uint32(zX-kS) < 48) {
		*(*int32)(unsafe.Add(a, uint32(dW+8))) = kS + qu + 48
		a3 = kS + (zY + 12)
		goto kZ
	}
ao:
	goto kW
kX:
	m.StepsLeft = c - 1
	X9 = Fn9175(m, kR, 48, 4)
	a = m.M
	c = m.StepsLeft
	Ya = m.G1
	if Ya == 1 {
		goto k1
	}
	z0 = X9
	goto kY
k0:
	*(*int32)(unsafe.Add(a, uint32(a3)+44)) = qt
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = qs
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = qm
	*(*uint16)(unsafe.Add(a, uint32(a3)+2)) = uint16(qn)
	Yc = 150
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(Yc)
	ag3 = *(*int64)(unsafe.Add(a, uint32(qr)))
	*(*int64)(unsafe.Add(a, uint32(a3)+32)) = ag3
	ag4 = *(*int64)(unsafe.Add(a, uint32(qq)))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(qp)))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(qo)))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = ag6
	z1 = a3
	goto an
cZ:
	z2 = dX + 2
	Yo = int32(*(*uint16)(unsafe.Add(a, uint32(z2))))
	z3 = 1
	Yp = Yo | z3
	*(*uint16)(unsafe.Add(a, uint32(z2))) = uint16(Yp)
	Yq = *(*int32)(unsafe.Add(a, uint32(c1)))
	z4 = Yq + z3
	*(*int32)(unsafe.Add(a, uint32(c1))) = z4
	Yr = *(*int32)(unsafe.Add(a, uint32(d)))
	Ys = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	kT = Ys
	kU = b + 456
	fo = Yr
	gR = z4
	goto c0
c1:
	qv = 0
	Yu = m.G1
	if Yu == 2 {
		goto k2
	}
	kW = kU
	kX = fo
	qw = dX
	z5 = qv
k3:
	YD = m.G1
	if YD == 2 {
		goto k4
	}
	z6 = qv
k5:
	YK = m.G1
	if YK == 0 {
		goto k6
	}
	dY = z5
	z8 = qv
k7:
	YL = m.G1
	if YL == 0 {
		goto k8
	}
k9:
	YN = m.G1
	Ab = 0
	if base.B2i32(YN == Ab)|base.B2i32(z6 == Ab) != 0 {
		goto la
	}
	Ad = dY
lb:
	qy = Ad
lc:
	YQ = m.G1
	if YQ == 0 {
		goto ld
	}
ap:
	Y0 = m.G1
	if Y0 == 1 {
		f = d
		g = b
		h = kT
		i = dX
		j = kU
		k = fo
		l = fl
		n = gR
		o = fm
		p = I
		q = fn
		r = dS
		s = dT
		t = dU
		u = ck
		v = K
		x = N
		y = z
		w = 45
		goto a
	}
	goto c2
k2:
	Yv = m.G2
	Yw = m.G2
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)))
	*(*int32)(unsafe.Add(a, uint32(Yv))) = Yx - 16
	Yy = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(Yy)))
	Yz = *(*int32)(unsafe.Add(a, uint32(kV)))
	YA = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	YB = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	YC = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	kW = Yz
	kX = YC
	qw = YA
	z5 = YB
	goto k3
le:
	YR = m.G2
	YS = *(*int32)(unsafe.Add(a, uint32(YR)))
	*(*int32)(unsafe.Add(a, uint32(YS))) = 0
	YT = m.G2
	YU = m.G2
	YV = *(*int32)(unsafe.Add(a, uint32(YU)))
	*(*int32)(unsafe.Add(a, uint32(YT))) = YV + 4
	YW = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(YW)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = kW
	*(*int32)(unsafe.Add(a, uint32(kZ)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(kZ)+8)) = qw
	*(*int32)(unsafe.Add(a, uint32(kZ)+12)) = dY
	YX = m.G2
	YY = m.G2
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)))
	*(*int32)(unsafe.Add(a, uint32(YX))) = YZ + 16
	goto ap
k4:
	YE = m.G2
	YF = m.G2
	YG = *(*int32)(unsafe.Add(a, uint32(YF)))
	*(*int32)(unsafe.Add(a, uint32(YE))) = YG - 4
	YH = m.G2
	YI = *(*int32)(unsafe.Add(a, uint32(YH)))
	YJ = *(*int32)(unsafe.Add(a, uint32(YI)))
	z6 = YJ
	goto k5
k6:
	z7 = *(*int32)(unsafe.Add(a, uint32(kX)))
	dY = z7
	z8 = base.B2i32(z7 == 0)
	goto k7
k8:
	if z8 != 0 {
		goto aq
	}
	YM = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	qx = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	z9 = YM - qx
	Aa = dY + qx
	kY = (-12 - Aa) & 3
	if uint32(z9) < uint32(kY) {
		goto aq
	}
	if !(uint32(z9-kY) < 4) {
		*(*int32)(unsafe.Add(a, uint32(dY+8))) = kY + qx + 4
		qy = kY + (Aa + 12)
		goto lc
	}
aq:
	goto k9
la:
	Ac = 4
	m.StepsLeft = c - 1
	YO = Fn9175(m, kX, Ac, Ac)
	a = m.M
	c = m.StepsLeft
	YP = m.G1
	if YP == 1 {
		goto le
	}
	Ad = YO
	goto lb
ld:
	*(*int32)(unsafe.Add(a, uint32(kW)+4)) = qy
	*(*int32)(unsafe.Add(a, uint32(kW))) = 1
	*(*int32)(unsafe.Add(a, uint32(qy))) = qw
	goto ap
c3:
	ag7 = *(*int64)(unsafe.Add(a, uint32(dX+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag7
	ag8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag8
	if kT == 121 {
		goto lf
	}
	Ae = 0
lg:
	k0 = Ae
	k1 = b + 48
	k2 = b + 40
	goto c4
lf:
	Ae = 4
	goto lg
c5:
	qz = 0
	Y3 = m.G1
	if Y3 == 2 {
		goto lh
	}
	k3 = fo
	qA = gR
	qB = k0
	qC = k1
	qD = k2
	Af = qz
li:
	Ze = m.G1
	if Ze == 2 {
		goto lj
	}
	Ag = qz
lk:
	Zl = m.G1
	if Zl == 0 {
		goto ll
	}
	dZ = Af
	Ai = qz
lm:
	Zm = m.G1
	if Zm == 0 {
		goto ln
	}
lo:
	Zo = m.G1
	Al = 0
	if base.B2i32(Zo == Al)|base.B2i32(Ag == Al) != 0 {
		goto lp
	}
	Am = dZ
lq:
	d0 = Am
lr:
	Zr = m.G1
	if Zr == 0 {
		goto ls
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ZC = m.G1
	if ZC == 1 {
		f = d
		g = b
		h = k0
		i = k1
		j = k2
		k = fo
		l = fl
		n = gR
		o = fm
		p = I
		q = fn
		r = dS
		s = dT
		t = dU
		u = ck
		v = K
		x = N
		y = z
		w = 46
		goto a
	}
	Ao = An
	goto c6
lh:
	Y4 = m.G2
	Y5 = m.G2
	Y6 = *(*int32)(unsafe.Add(a, uint32(Y5)))
	*(*int32)(unsafe.Add(a, uint32(Y4))) = Y6 - 24
	Y7 = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(Y7)))
	Y8 = *(*int32)(unsafe.Add(a, uint32(fp)))
	Y9 = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	Za = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	Zb = *(*int32)(unsafe.Add(a, uint32(fp)+16))
	Zc = *(*int32)(unsafe.Add(a, uint32(fp)+20))
	Zd = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	k3 = Y8
	qA = Zd
	qB = Y9
	qC = Za
	qD = Zb
	Af = Zc
	goto li
lt:
	Zt = m.G2
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)))
	*(*int32)(unsafe.Add(a, uint32(Zu))) = 0
	Zv = m.G2
	Zw = m.G2
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)))
	*(*int32)(unsafe.Add(a, uint32(Zv))) = Zx + 4
	Zy = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(Zy)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = k3
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = qA
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = qB
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = qC
	*(*int32)(unsafe.Add(a, uint32(fq)+16)) = qD
	*(*int32)(unsafe.Add(a, uint32(fq)+20)) = dZ
	Zz = m.G2
	ZA = m.G2
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)))
	*(*int32)(unsafe.Add(a, uint32(Zz))) = ZB + 24
	An = 0
	goto ar
lj:
	Zf = m.G2
	Zg = m.G2
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)))
	*(*int32)(unsafe.Add(a, uint32(Zf))) = Zh - 4
	Zi = m.G2
	Zj = *(*int32)(unsafe.Add(a, uint32(Zi)))
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)))
	Ag = Zk
	goto lk
ll:
	Ah = *(*int32)(unsafe.Add(a, uint32(k3)))
	dZ = Ah
	Ai = base.B2i32(Ah == 0)
	goto lm
ln:
	if Ai != 0 {
		goto as
	}
	Zn = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	qE = *(*int32)(unsafe.Add(a, uint32(dZ+8)))
	Aj = Zn - qE
	Ak = dZ + qE
	k4 = (-12 - Ak) & 3
	if uint32(Aj) < uint32(k4) {
		goto as
	}
	if !(uint32(Aj-k4) < 24) {
		*(*int32)(unsafe.Add(a, uint32(dZ+8))) = k4 + qE + 24
		d0 = k4 + (Ak + 12)
		goto lr
	}
as:
	goto lo
lp:
	m.StepsLeft = c - 1
	Zp = Fn9175(m, k3, 24, 4)
	a = m.M
	c = m.StepsLeft
	Zq = m.G1
	if Zq == 1 {
		goto lt
	}
	Am = Zp
	goto lq
ls:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = qA
	*(*uint16)(unsafe.Add(a, uint32(d0)+2)) = uint16(qB)
	Zs = 141
	*(*uint16)(unsafe.Add(a, uint32(d0))) = uint16(Zs)
	ag9 = *(*int64)(unsafe.Add(a, uint32(qD)))
	*(*int64)(unsafe.Add(a, uint32(d0)+16)) = ag9
	aha = *(*int64)(unsafe.Add(a, uint32(qC)))
	*(*int64)(unsafe.Add(a, uint32(d0)+8)) = aha
	An = d0
	goto ar
c7:
	if d1 != 0 {
		AB = k5
		AC = k6
		AD = k7
		AE = gS
		fu = gT
		c2 = d1
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	ER = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ER
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ER
	ZE = *(*int32)(unsafe.Add(a, uint32(d)))
	k8 = d + 156
	k9 = ZE
	la = b + 472
	goto c8
c9:
	m.StepsLeft = c - 1
	Fn9250(m, k8, k9, la)
	a = m.M
	c = m.StepsLeft
	ZG = m.G1
	if ZG == 1 {
		f = d
		g = b
		h = k8
		i = k9
		j = la
		k = gS
		l = cl
		n = gT
		o = cm
		p = d1
		q = cn
		r = fr
		s = co
		t = cp
		u = cq
		v = Q
		x = hn
		y = S
		w = 47
		goto a
	}
	goto da
db:
	Ap = d + 28
	ZI = *(*int32)(unsafe.Add(a, uint32(Ap)))
	Aq = ZI + 1
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Aq
	ZJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ahb
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ahc
	ZK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+488)))
	lb = Aq
	lc = ZJ
	ld = ZK
	le = b + 32
	lf = b + 24
	goto dc
dd:
	qF = 0
	ZM = m.G1
	if ZM == 2 {
		goto lu
	}
	lg = lc
	qG = lb
	qH = ld
	qI = le
	qJ = lf
	Ar = qF
lv:
	ZX = m.G1
	if ZX == 2 {
		goto lw
	}
	As = qF
lx:
	Z4 = m.G1
	if Z4 == 0 {
		goto ly
	}
	d2 = Ar
	Au = qF
lz:
	Z5 = m.G1
	if Z5 == 0 {
		goto lA
	}
lB:
	Z7 = m.G1
	Ax = 0
	if base.B2i32(Z7 == Ax)|base.B2i32(As == Ax) != 0 {
		goto lC
	}
	Ay = d2
lD:
	d3 = Ay
lE:
	aaa = m.G1
	if aaa == 0 {
		goto lF
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aal = m.G1
	if aal == 1 {
		f = d
		g = b
		h = lb
		i = lc
		j = ld
		k = le
		l = cl
		n = lf
		o = cm
		p = d1
		q = cn
		r = fr
		s = co
		t = cp
		u = cq
		v = Q
		x = hn
		y = S
		w = 48
		goto a
	}
	AA = Az
	goto de
lu:
	ZN = m.G2
	ZO = m.G2
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO)))
	*(*int32)(unsafe.Add(a, uint32(ZN))) = ZP - 24
	ZQ = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(ZQ)))
	ZR = *(*int32)(unsafe.Add(a, uint32(fs)))
	ZS = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	ZT = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	ZU = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	ZV = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	ZW = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	lg = ZR
	qG = ZW
	qH = ZS
	qI = ZT
	qJ = ZU
	Ar = ZV
	goto lv
lG:
	aac = m.G2
	aad = *(*int32)(unsafe.Add(a, uint32(aac)))
	*(*int32)(unsafe.Add(a, uint32(aad))) = 0
	aae = m.G2
	aaf = m.G2
	aag = *(*int32)(unsafe.Add(a, uint32(aaf)))
	*(*int32)(unsafe.Add(a, uint32(aae))) = aag + 4
	aah = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(aah)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = lg
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = qG
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = qH
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = qI
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = qJ
	*(*int32)(unsafe.Add(a, uint32(ft)+20)) = d2
	aai = m.G2
	aaj = m.G2
	aak = *(*int32)(unsafe.Add(a, uint32(aaj)))
	*(*int32)(unsafe.Add(a, uint32(aai))) = aak + 24
	Az = 0
	goto at
lw:
	ZY = m.G2
	ZZ = m.G2
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	*(*int32)(unsafe.Add(a, uint32(ZY))) = Z0 - 4
	Z1 = m.G2
	Z2 = *(*int32)(unsafe.Add(a, uint32(Z1)))
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)))
	As = Z3
	goto lx
ly:
	At = *(*int32)(unsafe.Add(a, uint32(lg)))
	d2 = At
	Au = base.B2i32(At == 0)
	goto lz
lA:
	if Au != 0 {
		goto au
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(d2+4)))
	qK = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	Av = Z6 - qK
	Aw = d2 + qK
	lh = (-12 - Aw) & 3
	if uint32(Av) < uint32(lh) {
		goto au
	}
	if !(uint32(Av-lh) < 24) {
		*(*int32)(unsafe.Add(a, uint32(d2+8))) = lh + qK + 24
		d3 = lh + (Aw + 12)
		goto lE
	}
au:
	goto lB
lC:
	m.StepsLeft = c - 1
	Z8 = Fn9175(m, lg, 24, 4)
	a = m.M
	c = m.StepsLeft
	Z9 = m.G1
	if Z9 == 1 {
		goto lG
	}
	Ay = Z8
	goto lD
lF:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = qG
	*(*uint16)(unsafe.Add(a, uint32(d3)+2)) = uint16(qH)
	aab = 141
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(aab)
	ahd = *(*int64)(unsafe.Add(a, uint32(qJ)))
	*(*int64)(unsafe.Add(a, uint32(d3)+16)) = ahd
	ahe = *(*int64)(unsafe.Add(a, uint32(qI)))
	*(*int64)(unsafe.Add(a, uint32(d3)+8)) = ahe
	Az = d3
	goto at
dg:
	AF = d + 28
	aan = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = aan + 1
	*(*int32)(unsafe.Add(a, uint32(AF))) = AG
	AH = 8
	ES = *(*int64)(unsafe.Add(a, uint32(c2+AH)))
	aao = *(*int32)(unsafe.Add(a, uint32(d)))
	ahf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ahf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ES
	li = AG
	d4 = aao
	d5 = b + 16
	fv = b + AH
	as = ES
	goto dh
di:
	lj = 0
	aaq = m.G1
	if aaq == 2 {
		goto lH
	}
	qL = c2
	qM = li
	AI = lj
	lk = d4
	qN = d5
	qO = fv
	qP = lj
lI:
	aaC = m.G1
	if aaC == 2 {
		goto lJ
	}
	AJ = lj
lK:
	aaJ = m.G1
	if aaJ == 0 {
		goto lL
	}
	d7 = AI
	AL = lj
lM:
	aaK = m.G1
	if aaK == 0 {
		goto lN
	}
lO:
	aaM = m.G1
	AO = 0
	if base.B2i32(aaM == AO)|base.B2i32(AJ == AO) != 0 {
		goto lP
	}
	AP = d7
lQ:
	c3 = AP
lR:
	aaP = m.G1
	if aaP == 0 {
		goto lS
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aa0 = m.G1
	if aa0 == 1 {
		f = d
		g = b
		h = li
		i = d4
		j = d5
		k = fv
		l = cl
		n = fu
		o = cm
		p = c2
		q = cn
		r = fr
		s = co
		t = cp
		u = cq
		v = Q
		x = as
		y = S
		w = 49
		goto a
	}
	at = AQ
	goto dj
lH:
	aar = m.G2
	aas = m.G2
	aat = *(*int32)(unsafe.Add(a, uint32(aas)))
	*(*int32)(unsafe.Add(a, uint32(aar))) = aat - 28
	aau = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(aau)))
	aav = *(*int32)(unsafe.Add(a, uint32(d6)))
	aaw = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	aax = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	aay = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	aaz = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	aaA = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	aaB = *(*int32)(unsafe.Add(a, uint32(d6)+20))
	qL = aaB
	qM = aaA
	AI = aaz
	lk = aav
	qN = aax
	qO = aay
	qP = aaw
	goto lI
lT:
	aaR = m.G2
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)))
	*(*int32)(unsafe.Add(a, uint32(aaS))) = 0
	aaT = m.G2
	aaU = m.G2
	aaV = *(*int32)(unsafe.Add(a, uint32(aaU)))
	*(*int32)(unsafe.Add(a, uint32(aaT))) = aaV + 4
	aaW = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(aaW)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = lk
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = qM
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = qP
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = qN
	*(*int32)(unsafe.Add(a, uint32(d8)+16)) = qO
	*(*int32)(unsafe.Add(a, uint32(d8)+20)) = qL
	*(*int32)(unsafe.Add(a, uint32(d8)+24)) = d7
	aaX = m.G2
	aaY = m.G2
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)))
	*(*int32)(unsafe.Add(a, uint32(aaX))) = aaZ + 28
	AQ = 0
	goto av
lJ:
	aaD = m.G2
	aaE = m.G2
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)))
	*(*int32)(unsafe.Add(a, uint32(aaD))) = aaF - 4
	aaG = m.G2
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)))
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)))
	AJ = aaI
	goto lK
lL:
	AK = *(*int32)(unsafe.Add(a, uint32(lk)))
	d7 = AK
	AL = base.B2i32(AK == 0)
	goto lM
lN:
	if AL != 0 {
		goto aw
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	qQ = *(*int32)(unsafe.Add(a, uint32(d7+8)))
	AM = aaL - qQ
	AN = d7 + qQ
	ll = (-12 - AN) & 3
	if uint32(AM) < uint32(ll) {
		goto aw
	}
	if !(uint32(AM-ll) < 28) {
		*(*int32)(unsafe.Add(a, uint32(d7+8))) = ll + qQ + 28
		c3 = ll + (AN + 12)
		goto lR
	}
aw:
	goto lO
lP:
	m.StepsLeft = c - 1
	aaN = Fn9175(m, lk, 28, 4)
	a = m.M
	c = m.StepsLeft
	aaO = m.G1
	if aaO == 1 {
		goto lT
	}
	AP = aaN
	goto lQ
lS:
	*(*int32)(unsafe.Add(a, uint32(c3)+24)) = qL
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = qM
	*(*uint16)(unsafe.Add(a, uint32(c3)+2)) = uint16(qP)
	aaQ = 122
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(aaQ)
	ahg = *(*int64)(unsafe.Add(a, uint32(qO)))
	*(*int64)(unsafe.Add(a, uint32(c3)+16)) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(qN)))
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = ahh
	AQ = c3
	goto av
dk:
	AR = *(*int32)(unsafe.Add(a, uint32(d+276)))
	aa2 = base.B2i32(AR == 0)
	if AR == 0 {
		a4 = aa2
		a5 = d4
		a6 = d5
		a7 = fv
		a8 = cl
		a9 = fu
		ba = cm
		bb = c2
		bc = cn
		bd = at
		be = co
		bf = cp
		bg = cq
		bh = Q
		bi = as
		bj = S
		goto c
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(d+484))))
	aa3 = base.B2i32(AS != 1)
	if AS != 1 {
		V = aa3
		aa = d4
		ab = d5
		ac = fv
		ad = cl
		ae = fu
		af = cm
		ag = c2
		ah = cn
		L = at
		ai = co
		aj = cp
		ak = cq
		al = Q
		ao = as
		ap = S
		goto g
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d+280)))
	aa4 = base.B2i32(gU == 0)
	if gU == 0 {
		V = aa4
		aa = d4
		ab = d5
		ac = gU
		ad = cl
		ae = fu
		af = cm
		ag = c2
		ah = cn
		L = at
		ai = co
		aj = cp
		ak = cq
		al = Q
		ao = as
		ap = S
		goto g
	}
	aa5 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	aa6 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lm = gU
lU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(lm+12)))
	aa7 = base.B2i32(gV&-2 == 292)
	if gV&-2 == 292 {
		AU = gV
		goto ax
	}
	AT = 1
	switch gV - 27 {
	case 0, 5, 24, 49, 53, 58, 61, 90, 97, 103, 105, 109, 116, 117, 120, 122, 129, 130, 132, 133, 135, 167, 187, 238, 242:
		gW = AT
		goto ay
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 50, 51, 52, 54, 55, 56, 57, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 91, 92, 93, 94, 95, 96, 98, 99, 100, 101, 102, 104, 106, 107, 108, 110, 111, 112, 113, 114, 115, 118, 119, 121, 123, 124, 125, 126, 127, 128, 131, 134, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 239, 240, 241:
		goto lV
	default:
	}
	if gV == 295 {
		gW = AT
		goto ay
	}
lV:
	gW = 0
ay:
	if gW != 0 {
		AU = gW
		goto ax
	}
	AV = lm
	AW = gW
	AX = 0
lW:
	AY = AV
	AZ = AW
	A0 = aa7
	A1 = gU
	au = d + 176
	A2 = -1
	av = d + 172
	aw = aa5 - aa6
	aE = AX
	goto dl
lX:
	AV = qR
	AW = AU
	AX = 1
	goto lW
ax:
	qR = *(*int32)(unsafe.Add(a, uint32(lm)))
	if qR != 0 {
		lm = qR
		goto lU
	}
	goto lX
dn:
	qT = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	qU = ax + 8
	aa9 = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = qT + aa9
	qW = ax + 12
	gX = *(*int32)(unsafe.Add(a, uint32(qW)))
	A8 = 1
	switch gX - 27 {
	case 0, 5, 24, 49, 53, 58, 61, 90, 97, 103, 105, 109, 116, 117, 120, 122, 129, 130, 132, 133, 135, 167, 187, 238, 242:
		qX = A8
		goto az
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 50, 51, 52, 54, 55, 56, 57, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 91, 92, 93, 94, 95, 96, 98, 99, 100, 101, 102, 104, 106, 107, 108, 110, 111, 112, 113, 114, 115, 118, 119, 121, 123, 124, 125, 126, 127, 128, 131, 134, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 239, 240, 241:
		goto lY
	default:
	}
	if gX == 295 {
		qX = A8
		goto az
	}
lY:
	qX = 0
az:
	if base.B2i32(qX != 0)&base.B2i32(uint32(qV) < uint32(aw)) != 0 {
		a4 = gX
		a5 = qS
		a6 = qT
		a7 = ax
		a8 = qU
		a9 = au
		ba = J
		bb = qV
		bc = qW
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	gY = gX
	qY = base.B2i32(gX == 189)
	H = qT
	aG = qU
	ay = qV
	aH = qW
	goto do
dp:
	if qY == 0 {
		goto lZ
	}
l0:
	ln = *(*int32)(unsafe.Add(a, uint32(au)))
	abc = *(*int32)(unsafe.Add(a, uint32(av)))
	lo = ay + abc
	if ln-lo == 1 {
		goto l1
	}
	qZ = lo
l2:
	if uint32(ln) <= uint32(qZ) {
		lu = ln
		goto i
	}
	lp = qZ
	A9 = ln
l3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q0 = A9 - lp
	q1 = 0
	if q0 <= q1 {
		q2 = q1
		goto aA
	}
	lq = q1
l4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(lp+lq))))
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(abe)+uint32(_consts[66]))))
	if abf&1 == 0 {
		q2 = lq
		goto aA
	}
	Ba = lq + 1
	if q0 != Ba {
		lq = Ba
		goto l4
	}
	q2 = q0
aA:
	fw = q2 + lp
	lr = *(*int32)(unsafe.Add(a, uint32(au)))
	if fw == lr {
		lu = lr
		goto i
	}
	abg = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if abg == 35 {
		goto l5
	}
	q7 = fw
	g0 = lr
l6:
	abj = base.B2i32(uint32(q7) < uint32(g0))
	if uint32(q7) < uint32(g0) {
		a4 = abj
		a5 = g0
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	lu = g0
i:
	abk = *(*int32)(unsafe.Add(a, uint32(aH)))
	Bf = abk
	lv = lu
l7:
	if Bf&-2 != 292 {
		goto l8
	}
	abm = base.B2i32(uint32(J) < uint32(H))
	if uint32(J) < uint32(H) {
		cr = abm
		cs = lv
		ct = J
		goto e
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if H == 0 {
		ra = lv
		goto aB
	}
	lw = base.B2i32(uint32(ay) < uint32(aw))
	if uint32(ay) < uint32(aw) {
		ra = lw
		goto aB
	}
	if q8 != 1 {
		goto l9
	}
	abn = *(*int32)(unsafe.Add(a, uint32(av)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(H+abn))))
	if d9 == 41 {
		a4 = d9
		a5 = lw
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	q9 = base.B2i32(d9 == 93)
	if d9 == 93 {
		a4 = d9
		a5 = q9
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	Bh = base.B2i32(d9 != 125)
	if d9 != 125 {
		cr = Bh
		cs = q9
		ct = J
		goto e
	}
	a4 = Bh
	a5 = q9
	a6 = H
	a7 = ax
	a8 = aG
	a9 = au
	ba = J
	bb = ay
	bc = aH
	bd = at
	be = av
	bf = aw
	bg = aE
	bh = Q
	bi = as
	bj = S
	goto c
ma:
	rc = fw
	rd = q3
	goto dq
lZ:
	abb = base.B2i32(gY != 47)
	if gY != 47 {
		Bf = gY
		lv = abb
		goto l7
	}
	goto l0
l1:
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	qZ = base.B2i32(abd == 58) + lo
	goto l2
l5:
	q3 = lr - fw
	if q3 < 0 {
		goto ma
	}
	Bb = 10
	ls = fw
	gZ = q3
mb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(gZ) < 8 {
		goto mc
	}
	Bc = 8
	ahi = *(*int64)(unsafe.Add(a, uint32(ls)))
	ET = ahi ^ base.I64_extend_i32_u(Bb)*72340172838076673
	EU = -9187201950435737472
	if (72340172838076672-ET|ET)&EU == EU {
		ls = ls + Bc
		gZ = gZ - Bc
		goto mb
	}
md:
	q4 = 0
me:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Bd = q4 + ls
	abh = int32(*(*uint8)(unsafe.Add(a, uint32(Bd))))
	if abh == Bb {
		lt = Bd
		goto mf
	}
	Be = q4 + 1
	if gZ != Be {
		q4 = Be
		goto me
	}
mg:
	lt = 0
mf:
	abi = base.B2i32(lt == 0)
	if lt == 0 {
		lu = abi
		goto i
	}
	q5 = lt + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(q5) < uint32(q6) {
		lp = q5
		A9 = q6
		goto l3
	}
	q7 = q5
	g0 = q6
	goto l6
mc:
	if gZ == 0 {
		goto mg
	}
	goto md
l8:
	abl = base.B2i32(uint32(H) < uint32(J))
	if uint32(H) < uint32(J) {
		goto mh
	}
	Bg = J
mi:
	cr = abl
	cs = lv
	ct = Bg
	goto e
mh:
	Bg = H
	goto mi
l9:
	Bk = base.B2i32(aE == 0)
	if aE == 0 {
		cr = Bk
		cs = lw
		ct = J
		goto e
	}
	a4 = Bk
	a5 = lw
	a6 = H
	a7 = ax
	a8 = aG
	a9 = au
	ba = J
	bb = ay
	bc = aH
	bd = at
	be = av
	bf = aw
	bg = aE
	bh = Q
	bi = as
	bj = S
	goto c
aB:
	abo = base.B2i32(q8 != 1)
	if q8 != 1 {
		a4 = abo
		a5 = ra
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	abp = *(*int32)(unsafe.Add(a, uint32(av)))
	lx = H + abp
	abq = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	if abq != 61 {
		a4 = lx
		a5 = ra
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	rb = base.B2i32(H == 0)
	if H == 0 {
		cr = lx
		cs = rb
		ct = J
		goto e
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(lx-1))))
	Bj = base.B2i32(Bi != 10)
	if Bi != 10 {
		a4 = Bj
		a5 = rb
		a6 = H
		a7 = ax
		a8 = aG
		a9 = au
		ba = J
		bb = ay
		bc = aH
		bd = at
		be = av
		bf = aw
		bg = aE
		bh = Q
		bi = as
		bj = S
		goto c
	}
	cr = Bj
	cs = rb
	ct = J
	goto e
dr:
	Bl = 0
	abs = m.G1
	if abs == 2 {
		goto mj
	}
	Bm = Bl
mk:
	abz = m.G1
	if abz == 2 {
		goto ml
	}
	Bn = Bl
mm:
	abG = m.G1
	if abG == 0 {
		goto mn
	}
	re = Bm
mo:
	abI = m.G1
	Bo = 0
	if base.B2i32(abI == Bo)|base.B2i32(Bn == Bo) != 0 {
		goto mp
	}
mq:
	abL = m.G1
	if abL == 0 {
		goto mr
	}
ms:
	abW = m.G1
	if abW == 1 {
		f = d
		g = b
		h = rc
		i = rd
		j = H
		k = ax
		l = aG
		n = au
		o = J
		p = ay
		q = aH
		r = at
		s = av
		t = aw
		u = aE
		v = Q
		x = as
		y = S
		w = 50
		goto a
	}
	goto ds
mj:
	abt = m.G2
	abu = m.G2
	abv = *(*int32)(unsafe.Add(a, uint32(abu)))
	*(*int32)(unsafe.Add(a, uint32(abt))) = abv - 4
	abw = m.G2
	abx = *(*int32)(unsafe.Add(a, uint32(abw)))
	aby = *(*int32)(unsafe.Add(a, uint32(abx)))
	Bm = aby
	goto mk
mt:
	abM = m.G2
	abN = *(*int32)(unsafe.Add(a, uint32(abM)))
	*(*int32)(unsafe.Add(a, uint32(abN))) = 0
	abO = m.G2
	abP = m.G2
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)))
	Bp = 4
	*(*int32)(unsafe.Add(a, uint32(abO))) = abQ + Bp
	abR = m.G2
	abS = *(*int32)(unsafe.Add(a, uint32(abR)))
	*(*int32)(unsafe.Add(a, uint32(abS))) = re
	abT = m.G2
	abU = m.G2
	abV = *(*int32)(unsafe.Add(a, uint32(abU)))
	*(*int32)(unsafe.Add(a, uint32(abT))) = abV + Bp
	goto ms
ml:
	abA = m.G2
	abB = m.G2
	abC = *(*int32)(unsafe.Add(a, uint32(abB)))
	*(*int32)(unsafe.Add(a, uint32(abA))) = abC - 4
	abD = m.G2
	abE = *(*int32)(unsafe.Add(a, uint32(abD)))
	abF = *(*int32)(unsafe.Add(a, uint32(abE)))
	Bn = abF
	goto mm
mn:
	abH = m.G0
	fx = abH - 16
	m.G0 = fx
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = 7609
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = 16876048
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = 16908479
	*(*int32)(unsafe.Add(a, uint32(fx))) = 16950779
	re = fx
	goto mo
mp:
	m.StepsLeft = c - 1
	abJ = Fn9802(m, 18692752, 17010676, re)
	a = m.M
	c = m.StepsLeft
	abK = m.G1
	if abK == 1 {
		goto mt
	}
	goto mq
mr:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	rf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if rf != 0 {
		A3 = cr
		qS = cs
		A4 = H
		ax = rf
		A5 = aG
		J = ct
		A6 = ay
		A7 = aH
		goto dm
	}
	rg = rf
	goto dv
dw:
	Bq = 0
	ab1 = m.G1
	if ab1 == 2 {
		goto mu
	}
	Br = Bq
mv:
	ab8 = m.G1
	if ab8 == 2 {
		goto mw
	}
	Bs = Bq
mx:
	acf = m.G1
	if acf == 0 {
		goto my
	}
	rh = Br
mz:
	ach = m.G1
	Bt = 0
	if base.B2i32(ach == Bt)|base.B2i32(Bs == Bt) != 0 {
		goto mA
	}
mB:
	ack = m.G1
	if ack == 0 {
		goto mC
	}
mD:
	acv = m.G1
	if acv == 1 {
		f = d
		g = b
		h = ly
		i = lz
		j = lA
		k = lB
		l = lC
		n = lD
		o = lE
		p = lF
		q = lG
		r = lH
		s = lI
		t = lJ
		u = lK
		v = lL
		x = mW
		y = mX
		w = 51
		goto a
	}
	goto dx
mu:
	ab2 = m.G2
	ab3 = m.G2
	ab4 = *(*int32)(unsafe.Add(a, uint32(ab3)))
	*(*int32)(unsafe.Add(a, uint32(ab2))) = ab4 - 4
	ab5 = m.G2
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)))
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab6)))
	Br = ab7
	goto mv
mE:
	acl = m.G2
	acm = *(*int32)(unsafe.Add(a, uint32(acl)))
	*(*int32)(unsafe.Add(a, uint32(acm))) = 0
	acn = m.G2
	aco = m.G2
	acp = *(*int32)(unsafe.Add(a, uint32(aco)))
	Bv = 4
	*(*int32)(unsafe.Add(a, uint32(acn))) = acp + Bv
	acq = m.G2
	acr = *(*int32)(unsafe.Add(a, uint32(acq)))
	*(*int32)(unsafe.Add(a, uint32(acr))) = rh
	acs = m.G2
	act = m.G2
	acu = *(*int32)(unsafe.Add(a, uint32(act)))
	*(*int32)(unsafe.Add(a, uint32(acs))) = acu + Bv
	goto mD
mw:
	ab9 = m.G2
	aca = m.G2
	acb = *(*int32)(unsafe.Add(a, uint32(aca)))
	*(*int32)(unsafe.Add(a, uint32(ab9))) = acb - 4
	acc = m.G2
	acd = *(*int32)(unsafe.Add(a, uint32(acc)))
	ace = *(*int32)(unsafe.Add(a, uint32(acd)))
	Bs = ace
	goto mx
my:
	acg = *(*int32)(unsafe.Add(a, _consts[65]))
	rh = acg
	goto mz
mA:
	Bu = 1
	m.StepsLeft = c - 1
	aci = Fn9807(m, 17001842, 33, Bu, rh)
	a = m.M
	c = m.StepsLeft
	acj = m.G1
	if acj == Bu {
		goto mE
	}
	goto mB
mC:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Bw = d + 484
	acy = 0
	*(*uint8)(unsafe.Add(a, uint32(Bw))) = uint8(acy)
	Bx = Bw
	goto dA
dB:
	By = V
	goto dC
dD:
	Bz = acz
	goto dE
dF:
	acC = m.G1
	if base.B2i32(acC == 0)|base.B2i32(e == 52) != 0 {
		goto mF
	}
	Ev = d
	Ew = b
	Ex = L
mG:
	um = Ev
	Ey = Ew
	Ez = Ex
	goto dG
mF:
	cu = 0
	acD = m.G1
	if acD == 2 {
		goto mH
	}
	BA = cu
	fy = cu
	ea = cu
	fz = cu
	eb = cu
	ec = cu
	az = L
	ed = F
	ri = cu
	fA = cu
	g1 = cu
	G = d
	BB = F
	ee = F
mI:
	acW = m.G1
	if acW == 2 {
		goto mJ
	}
	aA = F
mK:
	ac3 = m.G1
	if ac3 == 0 {
		goto mL
	}
	ef = BA
	C = BB
mM:
	ac6 = m.G1
	if ac6 == 0 {
		goto mN
	}
	lM = ef
	eh = fy
	aO = fz
	E = ri
	D = fA
	aS = g1
mO:
	ac8 = m.G1
	if ac8 == 0 {
		goto mP
	}
	ro = lM
	rp = ea
	rq = eb
	rr = ed
mQ:
	adc = m.G1
	BI = 0
	if base.B2i32(adc == BI)|base.B2i32(aA == BI) != 0 {
		goto mR
	}
	BJ = ee
mS:
	BK = ro
	rs = rp
	rt = rq
	BL = ec
	lN = rr
	R = BJ
mT:
	adf = m.G1
	if adf == 0 {
		goto mU
	}
	lU = BK
	c4 = eh
	rJ = rs
	rK = rt
	lV = BL
	rL = lN
mV:
	adj = m.G1
	if adj == 0 {
		goto mW
	}
	rQ = lU
	rR = rJ
	lW = rK
	lX = rL
mX:
	adn = m.G1
	if base.B2i32(adn == 0)|base.B2i32(aA == 1) != 0 {
		goto mY
	}
	lY = rR
mZ:
	adq = m.G1
	if adq == 0 {
		goto m0
	}
	Cf = rQ
	Cg = c4
m1:
	Ch = Cf
	c5 = Cg
	g3 = lY
	Ci = lW
	Cj = lV
	Ck = lX
m2:
	adr = m.G1
	if adr == 0 {
		goto m3
	}
	g4 = Ch
	g5 = c5
	g6 = g3
	g7 = Ci
	g8 = Cj
	g9 = Ck
j:
	adv = m.G1
	if base.B2i32(adv == 0)|base.B2i32(aA == 2) != 0 {
		goto m4
	}
	Co = g5
m5:
	rT = g4
	c6 = g6
	l1 = g7
	rU = g8
	l2 = g9
	ha = Co
m6:
	ady = m.G1
	if ady == 0 {
		goto m7
	}
	fG = rT
	ek = ha
	l3 = rU
m8:
	adz = m.G1
	if adz == 0 {
		goto m9
	}
	rY = l1
	rZ = l3
	r0 = l2
na:
	adB = m.G1
	if base.B2i32(adB == 0)|base.B2i32(aA == 3) != 0 {
		goto nb
	}
	Ct = aS
nc:
	Cu = fG
	Cv = ek
	r1 = rY
	l4 = rZ
	Cw = r0
	bt = Ct
nd:
	adE = m.G1
	if adE == 0 {
		goto ne
	}
	hc = Cu
	ma = Cv
	mb = r1
	en = l4
	sh = Cw
nf:
	adP = m.G1
	if base.B2i32(adP == 0)|base.B2i32(aA == 4) != 0 {
		goto ng
	}
nh:
	adR = m.G1
	if adR == 0 {
		goto ni
	}
	sl = hc
	sm = ma
	sn = c6
	so = aO
	sp = mb
	sq = en
	sr = sh
	ss = E
	st = D
	su = bt
	sv = R
nj:
	adT = m.G1
	if base.B2i32(adT == 0)|base.B2i32(aA == 5) != 0 {
		goto nk
	}
nl:
	aep = m.G1
	if aep == 0 {
		goto nm
	}
	sx = sl
	sy = sm
	sz = sn
	sA = so
	sB = sp
	sC = sq
	sD = az
	sE = sr
	sF = ss
	sG = st
	sH = su
	sI = sv
nn:
	aeq = m.G1
	if base.B2i32(aeq == 0)|base.B2i32(aA == 6) != 0 {
		goto no
	}
np:
	aeW = m.G1
	if aeW == 0 {
		goto nq
	}
	sK = sx
	sL = sy
	sM = sz
	sN = sA
	sO = sB
	sP = sC
	C7 = sD
	hf = sE
	sQ = sF
	sR = sG
	sS = sH
	sT = sI
nr:
	aeX = m.G1
	if aeX == 0 {
		goto ns
	}
	C9 = C7
nt:
	md = d
	me = b
	mf = V
	Da = sK
	mg = aa
	Db = sL
	mh = ab
	mi = ac
	sU = sM
	bw = sN
	mj = ad
	sV = sO
	mk = ae
	sW = sP
	Dc = C9
	ml = af
	mm = ag
	bx = hf
	aT = sQ
	cy = sR
	mn = ah
	mo = L
	fM = sS
	c7 = G
	eo = C
	mp = sT
	mq = ai
	mr = aj
	ms = aA
	mt = ak
	mu = al
	mY = ao
	mZ = ap
nu:
	aeY = m.G1
	if aeY == 0 {
		goto nv
	}
	c8 = Da
	cz = Db
	mv = Dc
nw:
	aeZ = m.G1
	if aeZ == 0 {
		goto nx
	}
	s2 = sU
	s3 = sV
	s4 = sW
	s5 = mv
ny:
	ae3 = m.G1
	if base.B2i32(ae3 == 0)|base.B2i32(ms == 7) != 0 {
		goto nz
	}
	Df = s3
nA:
	s6 = s2
	s7 = s4
	Dg = s5
	aP = Df
nB:
	ae6 = m.G1
	if ae6 == 0 {
		goto nC
	}
	da = cz
	hh = Dg
nD:
	ae7 = m.G1
	if ae7 == 0 {
		goto nE
	}
	tc = c8
	td = s6
	te = s7
nF:
	ae9 = m.G1
	if base.B2i32(ae9 == 0)|base.B2i32(ms == 8) != 0 {
		goto nG
	}
	Di = mp
nH:
	tf = tc
	mw = td
	tg = te
	fN = Di
nI:
	afc = m.G1
	if afc == 0 {
		goto nJ
	}
	D3 = tf
	D4 = da
	D5 = mw
	D6 = bw
	D7 = tg
	D8 = hh
	D9 = cy
	Ea = fM
nK:
	tR = md
	tS = me
	tT = mf
	Eb = D3
	tU = mg
	Ec = D4
	tV = mh
	tW = mi
	Ed = D5
	Ee = D6
	tX = mj
	Ef = aP
	tY = mk
	Eg = D7
	Eh = D8
	tZ = ml
	t0 = mm
	Ei = bx
	Ej = aT
	Ek = D9
	t1 = mn
	t2 = mo
	El = Ea
	Em = c7
	t3 = eo
	En = fN
	t4 = mq
	t5 = mr
	Eo = ms
	t6 = mt
	t7 = mu
	ux = mY
	uy = mZ
nL:
	afw = m.G1
	if afw == 0 {
		goto nM
	}
	er = tR
	es = tS
	et = tT
	fO = Eb
	eu = tU
	fP = Ec
	ev = tV
	ew = tW
	fQ = Ed
	fR = Ee
	ex = tX
	fS = Ef
	ey = tY
	fT = Eg
	fU = Eh
	ez = tZ
	eA = t0
	fV = Ei
	fW = Ej
	fX = Ek
	eB = t1
	eC = t2
	fY = El
	fZ = Em
	f0 = t3
	f1 = En
	eD = t4
	eE = t5
	f2 = Eo
	eF = t6
	eG = t7
	eH = ux
	eI = uy
f:
	afx = m.G1
	if base.B2i32(afx == 0)|base.B2i32(f2 == 9) != 0 {
		goto nN
	}
nO:
	af3 = m.G1
	if af3 == 0 {
		goto nP
	}
	mM = er
	mN = es
	t9 = et
	ua = eu
	ub = ev
	uc = ew
	ud = ex
	ue = ey
	uf = ez
	ug = eA
	uh = eB
	mO = eC
	ui = eD
	uj = eE
	uk = eF
	ul = eG
	uz = eH
	uA = eI
aC:
	agd = m.G1
	if agd == 1 {
		f = mM
		g = mN
		h = t9
		i = ua
		j = ub
		k = uc
		l = ud
		n = ue
		o = uf
		p = ug
		q = uh
		r = mO
		s = ui
		t = uj
		u = uk
		v = ul
		x = uz
		y = uA
		w = 52
		goto a
	}
	Ev = mM
	Ew = mN
	Ex = mO
	goto mG
mH:
	acE = m.G2
	acF = m.G2
	acG = *(*int32)(unsafe.Add(a, uint32(acF)))
	*(*int32)(unsafe.Add(a, uint32(acE))) = acG - 56
	acH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(acH)))
	acI = *(*int32)(unsafe.Add(a, uint32(aI)))
	acJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	acK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	acL = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	acM = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	acN = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	acO = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	acP = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	acQ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	acR = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	acS = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	acT = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	acU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	acV = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	BA = acV
	fy = acJ
	ea = acL
	fz = acT
	eb = acK
	ec = acN
	az = acU
	ed = acM
	ri = acO
	fA = acP
	g1 = acS
	G = acI
	BB = acQ
	ee = acR
	goto mI
d:
	af4 = m.G2
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)))
	*(*int32)(unsafe.Add(a, uint32(af5))) = b3
	af6 = m.G2
	af7 = m.G2
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)))
	*(*int32)(unsafe.Add(a, uint32(af6))) = af8 + 4
	af9 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(af9)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bW
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = bR
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(aJ)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(aJ)+44)) = bY
	*(*int32)(unsafe.Add(a, uint32(aJ)+48)) = bV
	*(*int32)(unsafe.Add(a, uint32(aJ)+52)) = bI
	aga = m.G2
	agb = m.G2
	agc = *(*int32)(unsafe.Add(a, uint32(agb)))
	*(*int32)(unsafe.Add(a, uint32(aga))) = agc + 56
	mM = bz
	mN = bA
	t9 = bB
	ua = bD
	ub = bF
	uc = bG
	ud = bJ
	ue = bL
	uf = bO
	ug = bP
	uh = bT
	mO = bU
	ui = bZ
	uj = b0
	uk = b1
	ul = b2
	uz = b5
	uA = b6
	goto aC
mJ:
	acX = m.G2
	acY = m.G2
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)))
	*(*int32)(unsafe.Add(a, uint32(acX))) = acZ - 4
	ac0 = m.G2
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)))
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)))
	aA = ac2
	goto mK
mL:
	ac4 = m.G0
	BC = ac4 - 48
	m.G0 = BC
	ac5 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	ef = base.B2i32(ac5 != 122)
	C = BC
	goto mM
mN:
	if ef != 0 {
		sl = ef
		sm = fy
		sn = ea
		so = fz
		sp = eb
		sq = ec
		sr = ed
		ss = ri
		st = fA
		su = g1
		sv = ee
		goto nj
	}
	eg = *(*int32)(unsafe.Add(a, uint32(G+216)))
	switch eg + 1 {
	case 0:
		er = d
		es = b
		et = V
		fO = ef
		eu = aa
		fP = fy
		ev = ab
		ew = ac
		fQ = ea
		fR = fz
		ex = ad
		fS = eb
		ey = ae
		fT = ec
		fU = az
		ez = af
		eA = ag
		fV = ed
		fW = eg
		fX = fA
		eB = ah
		eC = L
		fY = g1
		fZ = G
		f0 = C
		f1 = ee
		eD = ai
		eE = aj
		f2 = aA
		eF = ak
		eG = al
		eH = ao
		eI = ap
		goto f
	case 1:
		tR = d
		tS = b
		tT = V
		Eb = ef
		tU = aa
		Ec = fy
		tV = ab
		tW = ac
		Ed = ea
		Ee = fz
		tX = ad
		Ef = eb
		tY = ae
		Eg = ec
		Eh = az
		tZ = af
		t0 = ag
		Ei = ed
		Ej = eg
		Ek = fA
		t1 = ah
		t2 = L
		El = g1
		Em = G
		t3 = C
		En = ee
		t4 = ai
		t5 = aj
		Eo = aA
		t6 = ak
		t7 = al
		ux = ao
		uy = ap
		goto nL
	default:
	}
	rj = G + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = rj
	ac7 = *(*int32)(unsafe.Add(a, uint32(G+172)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ac7
	if 1073741824 <= uint32(eg) {
		er = d
		es = b
		et = V
		fO = ef
		eu = aa
		fP = fy
		ev = ab
		ew = ac
		fQ = ea
		fR = fz
		ex = ad
		fS = eb
		ey = ae
		fT = ec
		fU = az
		ez = af
		eA = ag
		fV = ed
		fW = eg
		fX = fA
		eB = ah
		eC = L
		fY = rj
		fZ = G
		f0 = C
		f1 = ee
		eD = ai
		eE = aj
		f2 = aA
		eF = ak
		eG = al
		eH = ao
		eI = ap
		goto f
	}
	BD = G + 4
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	lM = base.B2i32(BE == 0)
	eh = BE
	aO = BD
	E = eg
	D = eg << 2
	aS = rj
	goto mO
mP:
	if lM != 0 {
		rk = lM
		rl = ea
		rm = eb
		rn = ed
		goto k
	}
	ac9 = *(*int32)(unsafe.Add(a, uint32(eh+4)))
	fB = *(*int32)(unsafe.Add(a, uint32(eh+8)))
	ei = ac9 - fB
	BF = eh + fB
	cv = (-12 - BF) & 3
	ada = base.B2i32(uint32(ei) < uint32(cv))
	if uint32(ei) < uint32(cv) {
		rk = cv
		rl = ada
		rm = ei
		rn = fB
		goto k
	}
	adb = base.B2i32(uint32(ei-cv) < uint32(D))
	if uint32(ei-cv) < uint32(D) {
		rk = cv
		rl = adb
		rm = ei
		rn = fB
		goto k
	}
	BG = eh + 8
	*(*int32)(unsafe.Add(a, uint32(BG))) = fB + D + cv
	BH = BF + 12
	BK = cv
	rs = BH
	rt = ei
	BL = BG
	lN = fB
	R = BH + cv
	goto mT
k:
	ro = rk
	rp = rl
	rq = rm
	rr = rn
	goto mQ
mR:
	m.StepsLeft = c - 1
	add = Fn9175(m, aO, D, 4)
	a = m.M
	c = m.StepsLeft
	ade = m.G1
	if ade == 1 {
		bz = d
		bA = b
		bB = V
		bC = ro
		bD = aa
		bE = eh
		bF = ab
		bG = ac
		bH = rp
		bI = aO
		bJ = ad
		bK = rq
		bL = ae
		bM = ec
		bN = az
		bO = af
		bP = ag
		bQ = rr
		bR = E
		bS = D
		bT = ah
		bU = L
		bV = aS
		bW = G
		bX = C
		bY = ee
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 0
		goto d
	}
	BJ = add
	goto mS
mU:
	BM = *(*int32)(unsafe.Add(a, uint32(G+220)))
	if BM != 0 {
		goto nQ
	}
	BS = rs
	BT = rt
	BU = lN
nR:
	lS = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(E) < 2 {
		rG = BS
		rH = BT
		rI = BU
		goto aD
	}
	BV = E - 1
	BW = 3
	lT = BV & BW
	if uint32(BW) <= uint32(E-2) {
		goto nS
	}
	B2 = lS
	B3 = 1
nT:
	B4 = B3 << 2
	B5 = B2
	rD = R + B4
	B6 = lT
nU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(B5))) = rE
	rF = B6 - 1
	if rF != 0 {
		B5 = rE
		rD = rD + 4
		B6 = rF
		goto nU
	}
	rG = B4
	rH = rE
	rI = rF
aD:
	*(*int32)(unsafe.Add(a, uint32(G+220))) = lS
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	B7 = *(*int32)(unsafe.Add(a, uint32(R+E<<2-4)))
	B8 = 0
	*(*int32)(unsafe.Add(a, uint32(B7))) = B8
	*(*int32)(unsafe.Add(a, uint32(G+224))) = B7
	B9 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	lU = base.B2i32(B9 == B8)
	c4 = B9
	rJ = rG
	rK = rH
	lV = lS
	rL = rI
	goto mV
nQ:
	lO = BM
	g2 = 0
	ru = R - 4
	BN = lN
nV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rv = 0
	adg = base.B2i32(g2 == rv)
	if g2 == rv {
		ry = rv
		rz = adg
		lR = BN
		goto aE
	}
	rw = *(*int32)(unsafe.Add(a, uint32(lO+4)))
	rx = g2
	lP = ru
nW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	adh = *(*int32)(unsafe.Add(a, uint32(lQ+4)))
	if uint32(adh) <= uint32(rw) {
		ry = rx
		rz = rw
		lR = lQ
		goto aE
	}
	BO = 4
	*(*int32)(unsafe.Add(a, uint32(lP+BO))) = lQ
	BP = rx - 1
	if BP != 0 {
		rx = BP
		lP = lP - BO
		goto nW
	}
	ry = 0
	rz = rw
	lR = lQ
aE:
	BQ = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(R+ry<<2))) = lO
	BR = *(*int32)(unsafe.Add(a, uint32(lO)))
	if BR != 0 {
		lO = BR
		g2 = BQ
		ru = ru + 4
		BN = lR
		goto nV
	}
	BS = BQ
	BT = rz
	BU = lR
	goto nR
nS:
	BX = lS
	fC = R + 16
	rA = 0
nX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	BY = *(*int32)(unsafe.Add(a, uint32(fC-12)))
	*(*int32)(unsafe.Add(a, uint32(BX))) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(fC-8)))
	*(*int32)(unsafe.Add(a, uint32(BY))) = BZ
	B0 = 4
	B1 = *(*int32)(unsafe.Add(a, uint32(fC-B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1
	rB = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(B1))) = rB
	rC = rA + B0
	if rC != BV&-4 {
		BX = rB
		fC = fC + 16
		rA = rC
		goto nX
	}
	adi = base.B2i32(lT == 0)
	if lT == 0 {
		rG = adi
		rH = rC
		rI = lT
		goto aD
	}
	B2 = rB
	B3 = rA + 5
	goto nT
mW:
	if lU != 0 {
		rM = lU
		rN = rJ
		rO = rK
		rP = rL
		goto l
	}
	adk = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	fD = *(*int32)(unsafe.Add(a, uint32(c4+8)))
	ej = adk - fD
	Ca = c4 + fD
	cw = (-12 - Ca) & 3
	adl = base.B2i32(uint32(ej) < uint32(cw))
	if uint32(ej) < uint32(cw) {
		rM = cw
		rN = adl
		rO = ej
		rP = fD
		goto l
	}
	adm = base.B2i32(uint32(ej-cw) < uint32(D))
	if uint32(ej-cw) < uint32(D) {
		rM = cw
		rN = adm
		rO = ej
		rP = fD
		goto l
	}
	Cb = c4 + 8
	*(*int32)(unsafe.Add(a, uint32(Cb))) = fD + D + cw
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	Cc = Ca + 12 + cw
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Cc
	Ch = cw
	c5 = c4
	g3 = Cc
	Ci = ej
	Cj = Cb
	Ck = fD
	goto m2
l:
	rQ = rM
	rR = rN
	lW = rO
	lX = rP
	goto mX
mY:
	m.StepsLeft = c - 1
	ado = Fn9175(m, aS, D, 4)
	a = m.M
	c = m.StepsLeft
	Cd = 1
	adp = m.G1
	if adp == Cd {
		bz = d
		bA = b
		bB = V
		bC = rQ
		bD = aa
		bE = c4
		bF = ab
		bG = ac
		bH = rR
		bI = aO
		bJ = ad
		bK = lW
		bL = ae
		bM = lV
		bN = az
		bO = af
		bP = ag
		bQ = lX
		bR = E
		bS = D
		bT = ah
		bU = L
		bV = aS
		bW = G
		bX = C
		bY = R
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = Cd
		goto d
	}
	lY = ado
	goto mZ
m0:
	rS = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = rS
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	Ce = base.B2i32(lZ == rS)
	if lZ == rS {
		g4 = Ce
		g5 = lZ
		g6 = lY
		g7 = lW
		g8 = lV
		g9 = lX
		goto j
	}
	Cf = Ce
	Cg = lZ
	goto m1
m3:
	ads = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	fE = *(*int32)(unsafe.Add(a, uint32(c5+8)))
	fF = ads - fE
	Cl = c5 + fE
	cx = (-12 - Cl) & 3
	adt = base.B2i32(uint32(fF) < uint32(cx))
	if uint32(fF) < uint32(cx) {
		g4 = cx
		g5 = c5
		g6 = g3
		g7 = fF
		g8 = adt
		g9 = fE
		goto j
	}
	adu = base.B2i32(uint32(fF-cx) < uint32(D))
	if uint32(fF-cx) < uint32(D) {
		g4 = cx
		g5 = c5
		g6 = g3
		g7 = fF
		g8 = adu
		g9 = fE
		goto j
	}
	Cm = c5 + 8
	*(*int32)(unsafe.Add(a, uint32(Cm))) = fE + D + cx
	Cn = Cl + 12
	rT = cx
	c6 = g3
	l1 = Cm
	rU = Cn
	l2 = fE
	ha = Cn + cx
	goto m6
m4:
	m.StepsLeft = c - 1
	adw = Fn9175(m, aS, D, 4)
	a = m.M
	c = m.StepsLeft
	adx = m.G1
	if adx == 1 {
		bz = d
		bA = b
		bB = V
		bC = g4
		bD = aa
		bE = g5
		bF = ab
		bG = ac
		bH = g6
		bI = aO
		bJ = ad
		bK = g7
		bL = ae
		bM = g8
		bN = az
		bO = af
		bP = ag
		bQ = g9
		bR = E
		bS = D
		bT = ah
		bU = L
		bV = aS
		bW = G
		bX = C
		bY = R
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 2
		goto d
	}
	Co = adw
	goto m5
m7:
	if D != 0 {
		goto nY
	}
nZ:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ha
	if E == 1073741823 {
		er = d
		es = b
		et = V
		fO = rT
		eu = aa
		fP = ha
		ev = ab
		ew = ac
		fQ = c6
		fR = aO
		ex = ad
		fS = l1
		ey = ae
		fT = rU
		fU = az
		ez = af
		eA = ag
		fV = l2
		fW = E
		fX = D
		eB = ah
		eC = L
		fY = aS
		fZ = G
		f0 = C
		f1 = R
		eD = ai
		eE = aj
		f2 = aA
		eF = ak
		eG = al
		eH = ao
		eI = ap
		goto f
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	fG = D + 4
	ek = Cp
	l3 = base.B2i32(Cp == 0)
	goto m8
nY:
	base.MemoryFill(m, ha, int32(0), D)
	goto nZ
m9:
	if l3 != 0 {
		rV = l1
		rW = l3
		rX = l2
		goto m
	}
	adA = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	fH = *(*int32)(unsafe.Add(a, uint32(ek+8)))
	Cq = adA - fH
	hb = ek + fH
	el = (-12 - hb) & 3
	if uint32(Cq) < uint32(el) {
		rV = fH
		rW = hb
		rX = el
		goto m
	}
	if uint32(Cq-el) < uint32(fG) {
		rV = fH
		rW = hb
		rX = el
		goto m
	}
	Cr = ek + 8
	*(*int32)(unsafe.Add(a, uint32(Cr))) = el + (fG + fH)
	Cs = hb + 12
	Cu = Cs
	Cv = Cr
	r1 = fH
	l4 = hb
	Cw = el
	bt = el + Cs
	goto nd
m:
	rY = rV
	rZ = rW
	r0 = rX
	goto na
nb:
	m.StepsLeft = c - 1
	adC = Fn9175(m, aS, fG, 4)
	a = m.M
	c = m.StepsLeft
	adD = m.G1
	if adD == 1 {
		bz = d
		bA = b
		bB = V
		bC = fG
		bD = aa
		bE = ek
		bF = ab
		bG = ac
		bH = c6
		bI = aO
		bJ = ad
		bK = rY
		bL = ae
		bM = rZ
		bN = az
		bO = af
		bP = ag
		bQ = r0
		bR = E
		bS = D
		bT = ah
		bU = L
		bV = aS
		bW = G
		bX = C
		bY = R
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 3
		goto d
	}
	Ct = adC
	goto nc
ne:
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bt
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = l5
	if E == l5 {
		r9 = r1
		sa = l4
		goto aF
	}
	r2 = E & 3
	if 4 <= uint32(E) {
		goto n0
	}
	CA = l5
	CB = l4
n1:
	CC = CA << 2
	r5 = CC + c6
	r6 = R + CC
	CD = r2
n2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adN = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = 4
	adO = *(*int32)(unsafe.Add(a, uint32(adN+r7)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = adO
	r8 = CD - 1
	if r8 != 0 {
		r5 = r5 + r7
		r6 = r6 + r7
		CD = r8
		goto n2
	}
	r9 = r8
	sa = CB
aF:
	CE = E + 1
	CF = 7
	sb = CE & CF
	CG = 0
	if uint32(CF) <= uint32(E) {
		goto n3
	}
	sd = CG
	CJ = r9
n4:
	se = bt + sd<<2
	sf = sd
	CK = sb
n5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(se))) = sf
	CL = 1
	CM = sf + CL
	sg = CK - CL
	if sg != 0 {
		se = se + 4
		sf = CM
		CK = sg
		goto n5
	}
	CN = CM
	CO = CJ
	CP = sg
n6:
	hc = C + 4
	ma = CN
	mb = CO
	en = sa
	sh = CP
	goto nf
n0:
	r3 = E & 1073741820
	l6 = 0
	Cx = l5
n7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l7 = l6 + c6
	l8 = l6 + R
	adF = *(*int32)(unsafe.Add(a, uint32(l8)))
	em = 4
	adG = *(*int32)(unsafe.Add(a, uint32(adF+em)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = adG
	adH = *(*int32)(unsafe.Add(a, uint32(l8+em)))
	adI = *(*int32)(unsafe.Add(a, uint32(adH+em)))
	*(*int32)(unsafe.Add(a, uint32(l7+em))) = adI
	Cy = 8
	adJ = *(*int32)(unsafe.Add(a, uint32(l8+Cy)))
	adK = *(*int32)(unsafe.Add(a, uint32(adJ+em)))
	*(*int32)(unsafe.Add(a, uint32(l7+Cy))) = adK
	Cz = 12
	adL = *(*int32)(unsafe.Add(a, uint32(l8+Cz)))
	adM = *(*int32)(unsafe.Add(a, uint32(adL+em)))
	*(*int32)(unsafe.Add(a, uint32(l7+Cz))) = adM
	r4 = Cx + em
	if r4 != r3 {
		l6 = l6 + 16
		Cx = r4
		goto n7
	}
	if r2 == 0 {
		r9 = r2
		sa = r3
		goto aF
	}
	CA = r4
	CB = r3
	goto n1
n3:
	sc = CE & 2147483640
	bu = bt
	bv = CG
n8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	*(*int32)(unsafe.Add(a, uint32(bu+28))) = bv + 7
	*(*int32)(unsafe.Add(a, uint32(bu+24))) = bv + 6
	*(*int32)(unsafe.Add(a, uint32(bu+20))) = bv + 5
	CH = 4
	*(*int32)(unsafe.Add(a, uint32(bu+16))) = bv + CH
	*(*int32)(unsafe.Add(a, uint32(bu+12))) = bv + 3
	CI = 8
	*(*int32)(unsafe.Add(a, uint32(bu+CI))) = bv + 2
	*(*int32)(unsafe.Add(a, uint32(bu+CH))) = bv + 1
	l9 = bv + CI
	if sc != l9 {
		bu = bu + 32
		bv = l9
		goto n8
	}
	if sb == 0 {
		CN = l9
		CO = sc
		CP = sb
		goto n6
	}
	sd = l9
	CJ = sc
	goto n4
ng:
	m.StepsLeft = c - 1
	Fn9353(m, hc, az)
	a = m.M
	c = m.StepsLeft
	adQ = m.G1
	if adQ == 1 {
		bz = d
		bA = b
		bB = V
		bC = hc
		bD = aa
		bE = ma
		bF = ab
		bG = ac
		bH = c6
		bI = aO
		bJ = ad
		bK = mb
		bL = ae
		bM = en
		bN = az
		bO = af
		bP = ag
		bQ = sh
		bR = E
		bS = D
		bT = ah
		bU = L
		bV = bt
		bW = G
		bX = C
		bY = R
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 4
		goto d
	}
	goto nh
ni:
	if E == 0 {
		goto n9
	}
	hd = *(*int32)(unsafe.Add(a, uint32(az+24)))
	CQ = *(*int32)(unsafe.Add(a, uint32(G+28)))
	adS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fI = adS
	mc = E
	he = 0
oa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	CR = *(*int32)(unsafe.Add(a, uint32(fI)))
	if CR != 0 {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = hd
	CS = hd
oc:
	fJ = *(*int32)(unsafe.Add(a, uint32(CS+4)))
	CT = base.B2i32(uint32(CQ) < uint32(fJ))
	if uint32(CQ) < uint32(fJ) {
		sx = fJ
		sy = fI
		sz = hd
		sA = aO
		sB = mc
		sC = en
		sD = CT
		sE = he
		sF = E
		sG = D
		sH = bt
		sI = R
		goto nn
	}
	if fJ == -1 {
		er = d
		es = b
		et = V
		fO = fJ
		eu = aa
		fP = fI
		ev = ab
		ew = ac
		fQ = hd
		fR = aO
		ex = ad
		fS = mc
		ey = ae
		fT = en
		fU = CT
		ez = af
		eA = ag
		fV = he
		fW = E
		fX = D
		eB = ah
		eC = L
		fY = bt
		fZ = G
		f0 = C
		f1 = R
		eD = ai
		eE = aj
		f2 = aA
		eF = ak
		eG = al
		eH = ao
		eI = ap
		goto f
	}
	si = fJ + 1
	if uint32(si) < uint32(he) {
		goto od
	}
	sj = si
oe:
	CU = fI + 4
	sk = mc - 1
	CV = 0
	CW = base.B2i32(sk == CV)
	if CW == CV {
		fI = CU
		mc = sk
		he = sj
		goto oa
	}
	sK = si
	sL = CU
	sM = hd
	sN = aO
	sO = sk
	sP = en
	C7 = CW
	hf = sj
	sQ = E
	sR = D
	sS = bt
	sT = R
	goto nr
n9:
	md = d
	me = b
	mf = V
	Da = hc
	mg = aa
	Db = ma
	mh = ab
	mi = ac
	sU = c6
	bw = aO
	mj = ad
	sV = mb
	mk = ae
	sW = en
	Dc = az
	ml = af
	mm = ag
	bx = 0
	aT = E
	cy = D
	mn = ah
	mo = L
	fM = bt
	c7 = G
	eo = C
	mp = R
	mq = ai
	mr = aj
	ms = aA
	mt = ak
	mu = al
	mY = ao
	mZ = ap
	goto nu
ob:
	CS = CR
	goto oc
od:
	sj = he
	goto oe
nk:
	CX = 0
	adU = m.G1
	if adU == 2 {
		goto of
	}
	CY = CX
og:
	ad1 = m.G1
	if ad1 == 2 {
		goto oh
	}
	CZ = CX
oi:
	ad8 = m.G1
	if ad8 == 0 {
		goto oj
	}
	sw = CY
ok:
	aea = m.G1
	C0 = 0
	if base.B2i32(aea == C0)|base.B2i32(CZ == C0) != 0 {
		goto ol
	}
om:
	aed = m.G1
	if aed == 0 {
		goto on
	}
oo:
	aeo = m.G1
	if aeo == 1 {
		bz = d
		bA = b
		bB = V
		bC = sl
		bD = aa
		bE = sm
		bF = ab
		bG = ac
		bH = sn
		bI = so
		bJ = ad
		bK = sp
		bL = ae
		bM = sq
		bN = az
		bO = af
		bP = ag
		bQ = sr
		bR = ss
		bS = st
		bT = ah
		bU = L
		bV = su
		bW = G
		bX = C
		bY = sv
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 5
		goto d
	}
	goto nl
of:
	adV = m.G2
	adW = m.G2
	adX = *(*int32)(unsafe.Add(a, uint32(adW)))
	*(*int32)(unsafe.Add(a, uint32(adV))) = adX - 4
	adY = m.G2
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)))
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)))
	CY = ad0
	goto og
op:
	aee = m.G2
	aef = *(*int32)(unsafe.Add(a, uint32(aee)))
	*(*int32)(unsafe.Add(a, uint32(aef))) = 0
	aeg = m.G2
	aeh = m.G2
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)))
	C1 = 4
	*(*int32)(unsafe.Add(a, uint32(aeg))) = aei + C1
	aej = m.G2
	aek = *(*int32)(unsafe.Add(a, uint32(aej)))
	*(*int32)(unsafe.Add(a, uint32(aek))) = sw
	ael = m.G2
	aem = m.G2
	aen = *(*int32)(unsafe.Add(a, uint32(aem)))
	*(*int32)(unsafe.Add(a, uint32(ael))) = aen + C1
	goto oo
oh:
	ad2 = m.G2
	ad3 = m.G2
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)))
	*(*int32)(unsafe.Add(a, uint32(ad2))) = ad4 - 4
	ad5 = m.G2
	ad6 = *(*int32)(unsafe.Add(a, uint32(ad5)))
	ad7 = *(*int32)(unsafe.Add(a, uint32(ad6)))
	CZ = ad7
	goto oi
oj:
	ad9 = m.G0
	fK = ad9 - 16
	m.G0 = fK
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = 390
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = 16857861
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = 16908246
	*(*int32)(unsafe.Add(a, uint32(fK))) = 16971976
	sw = fK
	goto ok
ol:
	m.StepsLeft = c - 1
	aeb = Fn9802(m, 18692752, 17010676, sw)
	a = m.M
	c = m.StepsLeft
	aec = m.G1
	if aec == 1 {
		goto op
	}
	goto om
on:
	base.Wasm_trap_unreachable()
	for {
	}
nm:
	base.Wasm_trap_unreachable()
	for {
	}
no:
	C2 = 0
	aer = m.G1
	if aer == 2 {
		goto oq
	}
	C3 = C2
or:
	aey = m.G1
	if aey == 2 {
		goto os
	}
	C4 = C2
ot:
	aeF = m.G1
	if aeF == 0 {
		goto ou
	}
	sJ = C3
ov:
	aeH = m.G1
	C5 = 0
	if base.B2i32(aeH == C5)|base.B2i32(C4 == C5) != 0 {
		goto ow
	}
ox:
	aeK = m.G1
	if aeK == 0 {
		goto oy
	}
oz:
	aeV = m.G1
	if aeV == 1 {
		bz = d
		bA = b
		bB = V
		bC = sx
		bD = aa
		bE = sy
		bF = ab
		bG = ac
		bH = sz
		bI = sA
		bJ = ad
		bK = sB
		bL = ae
		bM = sC
		bN = sD
		bO = af
		bP = ag
		bQ = sE
		bR = sF
		bS = sG
		bT = ah
		bU = L
		bV = sH
		bW = G
		bX = C
		bY = sI
		bZ = ai
		b0 = aj
		b1 = ak
		b2 = al
		b5 = ao
		b6 = ap
		b3 = 6
		goto d
	}
	goto np
oq:
	aes = m.G2
	aet = m.G2
	aeu = *(*int32)(unsafe.Add(a, uint32(aet)))
	*(*int32)(unsafe.Add(a, uint32(aes))) = aeu - 4
	aev = m.G2
	aew = *(*int32)(unsafe.Add(a, uint32(aev)))
	aex = *(*int32)(unsafe.Add(a, uint32(aew)))
	C3 = aex
	goto or
oA:
	aeL = m.G2
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)))
	*(*int32)(unsafe.Add(a, uint32(aeM))) = 0
	aeN = m.G2
	aeO = m.G2
	aeP = *(*int32)(unsafe.Add(a, uint32(aeO)))
	C6 = 4
	*(*int32)(unsafe.Add(a, uint32(aeN))) = aeP + C6
	aeQ = m.G2
	aeR = *(*int32)(unsafe.Add(a, uint32(aeQ)))
	*(*int32)(unsafe.Add(a, uint32(aeR))) = sJ
	aeS = m.G2
	aeT = m.G2
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)))
	*(*int32)(unsafe.Add(a, uint32(aeS))) = aeU + C6
	goto oz
os:
	aez = m.G2
	aeA = m.G2
	aeB = *(*int32)(unsafe.Add(a, uint32(aeA)))
	*(*int32)(unsafe.Add(a, uint32(aez))) = aeB - 4
	aeC = m.G2
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)))
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)))
	C4 = aeE
	goto ot
ou:
	aeG = m.G0
	fL = aeG - 16
	m.G0 = fL
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = 425
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = 16857861
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = 16908246
	*(*int32)(unsafe.Add(a, uint32(fL))) = 16895168
	sJ = fL
	goto ov
ow:
	m.StepsLeft = c - 1
	aeI = Fn9802(m, 18692752, 17010676, sJ)
	a = m.M
	c = m.StepsLeft
	aeJ = m.G1
	if aeJ == 1 {
		goto oA
	}
	goto ox
oy:
	base.Wasm_trap_unreachable()
	for {
	}
nq:
	base.Wasm_trap_unreachable()
	for {
	}
ns:
	C8 = base.B2i32(536870912 <= uint32(hf))
	if 536870912 <= uint32(hf) {
		er = d
		es = b
		et = V
		fO = sK
		eu = aa
		fP = sL
		ev = ab
		ew = ac
		fQ = sM
		fR = sN
		ex = ad
		fS = sO
		ey = ae
		fT = sP
		fU = C8
		ez = af
		eA = ag
		fV = hf
		fW = sQ
		fX = sR
		eB = ah
		eC = L
		fY = sS
		fZ = G
		f0 = C
		f1 = sT
		eD = ai
		eE = aj
		f2 = aA
		eF = ak
		eG = al
		eH = ao
		eI = ap
		goto f
	}
	C9 = C8
	goto nt
nv:
	Dd = *(*int32)(unsafe.Add(a, uint32(bw)))
	c8 = Dd
	cz = bx << 3
	mv = base.B2i32(Dd == 0)
	goto nw
nx:
	if mv != 0 {
		sY = sU
		sZ = sV
		s0 = sW
		s1 = mv
		goto n
	}
	ae0 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	sX = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	ep = ae0 - sX
	hg = c8 + sX
	c9 = (-12 - hg) & 3
	ae1 = base.B2i32(uint32(ep) < uint32(c9))
	if uint32(ep) < uint32(c9) {
		sY = ep
		sZ = c9
		s0 = hg
		s1 = ae1
		goto n
	}
	ae2 = base.B2i32(uint32(ep-c9) < uint32(cz))
	if uint32(ep-c9) < uint32(cz) {
		sY = ep
		sZ = c9
		s0 = hg
		s1 = ae2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c8+8))) = c9 + (cz + sX)
	De = hg + 12
	s6 = ep
	s7 = hg
	Dg = De
	aP = c9 + De
	goto nB
n:
	s2 = sY
	s3 = sZ
	s4 = s0
	s5 = s1
	goto ny
nz:
	m.StepsLeft = c - 1
	ae4 = Fn9175(m, bw, cz, 4)
	a = m.M
	c = m.StepsLeft
	ae5 = m.G1
	if ae5 == 1 {
		bz = md
		bA = me
		bB = mf
		bC = c8
		bD = mg
		bE = cz
		bF = mh
		bG = mi
		bH = s2
		bI = bw
		bJ = mj
		bK = s3
		bL = mk
		bM = s4
		bN = s5
		bO = ml
		bP = mm
		bQ = bx
		bR = aT
		bS = cy
		bT = mn
		bU = mo
		bV = fM
		bW = c7
		bX = eo
		bY = mp
		bZ = mq
		b0 = mr
		b1 = mt
		b2 = mu
		b5 = mY
		b6 = mZ
		b3 = 7
		goto d
	}
	Df = ae4
	goto nA
nC:
	if cz != 0 {
		goto oB
	}
oC:
	Dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	da = Dh
	hh = base.B2i32(Dh == 0)
	goto nD
oB:
	base.MemoryFill(m, aP, int32(0), cz)
	goto oC
nE:
	if hh != 0 {
		s9 = c8
		ta = s6
		tb = s7
		goto o
	}
	ae8 = *(*int32)(unsafe.Add(a, uint32(da+4)))
	s8 = *(*int32)(unsafe.Add(a, uint32(da+8)))
	hi = ae8 - s8
	hj = da + s8
	eq = (-12 - hj) & 3
	if uint32(hi) < uint32(eq) {
		s9 = eq
		ta = hi
		tb = hj
		goto o
	}
	if uint32(hi-eq) < uint32(cy) {
		s9 = eq
		ta = hi
		tb = hj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(da+8))) = eq + (s8 + cy)
	tf = eq
	mw = hi
	tg = hj
	fN = eq + (hj + 12)
	goto nI
o:
	tc = s9
	td = ta
	te = tb
	goto nF
nG:
	m.StepsLeft = c - 1
	afa = Fn9175(m, bw, cy, 4)
	a = m.M
	c = m.StepsLeft
	afb = m.G1
	if afb == 1 {
		bz = md
		bA = me
		bB = mf
		bC = tc
		bD = mg
		bE = da
		bF = mh
		bG = mi
		bH = td
		bI = bw
		bJ = mj
		bK = aP
		bL = mk
		bM = te
		bN = hh
		bO = ml
		bP = mm
		bQ = bx
		bR = aT
		bS = cy
		bT = mn
		bU = mo
		bV = fM
		bW = c7
		bX = eo
		bY = mp
		bZ = mq
		b0 = mr
		b1 = mt
		b2 = mu
		b5 = mY
		b6 = mZ
		b3 = 8
		goto d
	}
	Di = afa
	goto nH
nJ:
	if aT == 0 {
		tl = tf
		tm = da
		tn = mw
		to = tg
		mA = hh
		mB = cy
		goto aG
	}
	Dj = 0
	mx = *(*int32)(unsafe.Add(a, uint32(eo)+28))
	if aT != 1 {
		goto oD
	}
	tj = Dj
	Dr = mw
	Ds = cy
oE:
	afj = *(*int32)(unsafe.Add(a, uint32(mx+tj<<2)))
	Dt = 4
	afk = *(*int32)(unsafe.Add(a, uint32(afj+Dt)))
	tk = aP + afk<<3 + Dt
	afl = *(*int32)(unsafe.Add(a, uint32(tk)))
	Du = afl + 1
	*(*int32)(unsafe.Add(a, uint32(tk))) = Du
	tl = tj
	tm = tk
	tn = Dr
	to = mx
	mA = Du
	mB = Ds
aG:
	if bx == 0 {
		ty = tl
		tz = tm
		tA = tn
		tB = bw
		mG = to
		tC = mA
		tD = mB
		tE = fM
		goto aH
	}
	Dv = bx & 3
	mC = 0
	if 4 <= uint32(bx) {
		goto oF
	}
	DF = mC
	DG = mC
	DH = bw
	DI = mA
	DJ = mB
	DK = fM
oG:
	tw = DF
	mF = aP + DG<<3
	DL = Dv
oH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = tw
	tx = mF + 4
	DM = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = 0
	DN = mF + 8
	DO = tw + DM
	DP = DL - 1
	if DP != 0 {
		tw = DO
		mF = DN
		DL = DP
		goto oH
	}
	ty = DO
	tz = DN
	tA = tx
	tB = DH
	mG = DM
	tC = DI
	tD = DJ
	tE = DK
aH:
	if aT == 0 {
		tL = ty
		tM = tz
		tN = tA
		tO = mG
		tP = tC
		tQ = tD
		goto aI
	}
	DQ = 0
	mH = *(*int32)(unsafe.Add(a, uint32(eo)+28))
	if aT != 1 {
		goto oI
	}
	mL = DQ
	DZ = mG
oJ:
	tI = 2
	afs = *(*int32)(unsafe.Add(a, uint32(mH+mL<<(uint(tI)%32))))
	D0 = 4
	aft = *(*int32)(unsafe.Add(a, uint32(afs+D0)))
	tJ = aP + aft<<3
	tK = tJ + D0
	D1 = *(*int32)(unsafe.Add(a, uint32(tK)))
	D2 = D1 + 1
	*(*int32)(unsafe.Add(a, uint32(tK))) = D2
	afu = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(fN+afu<<(uint(tI)%32)+D1<<(uint(tI)%32)))) = mL
	tL = tJ
	tM = mL
	tN = D2
	tO = DZ
	tP = tK
	tQ = mH
aI:
	*(*int32)(unsafe.Add(a, uint32(c7+240))) = bx
	*(*int32)(unsafe.Add(a, uint32(c7+236))) = aP
	*(*int32)(unsafe.Add(a, uint32(c7+232))) = fN
	afv = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	*(*int32)(unsafe.Add(a, uint32(c7+228))) = afv
	D3 = tL
	D4 = tM
	D5 = tN
	D6 = tB
	D7 = tO
	D8 = tP
	D9 = tQ
	Ea = tE
	goto nK
oD:
	th = aT & 1
	ti = aT & 1073741822
	Dk = Dj
	my = mx
oK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afd = *(*int32)(unsafe.Add(a, uint32(my)))
	hk = 4
	afe = *(*int32)(unsafe.Add(a, uint32(afd+hk)))
	Dl = 3
	Dm = aP + afe<<(uint(Dl)%32) + hk
	aff = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Dn = 1
	*(*int32)(unsafe.Add(a, uint32(Dm))) = aff + Dn
	afg = *(*int32)(unsafe.Add(a, uint32(my+hk)))
	afh = *(*int32)(unsafe.Add(a, uint32(afg+hk)))
	Do = aP + afh<<(uint(Dl)%32) + hk
	afi = *(*int32)(unsafe.Add(a, uint32(Do)))
	Dp = afi + Dn
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dp
	Dq = my + 8
	mz = Dk + 2
	if ti != mz {
		Dk = mz
		my = Dq
		goto oK
	}
	if th == 0 {
		tl = mz
		tm = Dq
		tn = ti
		to = mx
		mA = Dp
		mB = th
		goto aG
	}
	tj = mz
	Dr = ti
	Ds = th
	goto oE
oF:
	tp = mC
	by = aP
	Dw = mC
oL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = tp
	Dx = 4
	Dy = by + Dx
	tq = *(*int32)(unsafe.Add(a, uint32(Dy)))
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(Dy))) = mD
	Dz = by + 12
	tr = *(*int32)(unsafe.Add(a, uint32(Dz)))
	*(*int32)(unsafe.Add(a, uint32(Dz))) = mD
	DA = by + 20
	ts = *(*int32)(unsafe.Add(a, uint32(DA)))
	*(*int32)(unsafe.Add(a, uint32(DA))) = mD
	tt = by + 28
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = mD
	DB = tp + tq
	*(*int32)(unsafe.Add(a, uint32(by+8))) = DB
	DC = DB + tr
	*(*int32)(unsafe.Add(a, uint32(by+16))) = DC
	DD = DC + ts
	*(*int32)(unsafe.Add(a, uint32(by+24))) = DD
	tv = DD + tu
	DE = by + 32
	mE = Dw + Dx
	if bx&536870908 != mE {
		tp = tv
		by = DE
		Dw = mE
		goto oL
	}
	if Dv == 0 {
		ty = tv
		tz = DE
		tA = mE
		tB = ts
		mG = tt
		tC = tr
		tD = tq
		tE = tu
		goto aH
	}
	DF = tv
	DG = mE
	DH = ts
	DI = tr
	DJ = tq
	DK = tu
	goto oG
oI:
	DR = aT & 1
	tF = aT & 1073741822
	mI = mH
	mJ = DQ
oM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afm = *(*int32)(unsafe.Add(a, uint32(mI)))
	hl = 4
	afn = *(*int32)(unsafe.Add(a, uint32(afm+hl)))
	DS = 3
	DT = aP + afn<<(uint(DS)%32)
	DU = DT + hl
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	tG = 1
	*(*int32)(unsafe.Add(a, uint32(DU))) = DV + tG
	afo = *(*int32)(unsafe.Add(a, uint32(DT)))
	hm = 2
	*(*int32)(unsafe.Add(a, uint32(fN+afo<<(uint(hm)%32)+DV<<(uint(hm)%32)))) = mJ
	afp = *(*int32)(unsafe.Add(a, uint32(mI+hl)))
	afq = *(*int32)(unsafe.Add(a, uint32(afp+hl)))
	DW = aP + afq<<(uint(DS)%32)
	DX = DW + hl
	tH = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = tH + tG
	afr = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(fN+afr<<(uint(hm)%32)+tH<<(uint(hm)%32)))) = mJ + tG
	DY = mI + 8
	mK = mJ + hm
	if tF != mK {
		mI = DY
		mJ = mK
		goto oM
	}
	if DR == 0 {
		tL = DY
		tM = mK
		tN = tH
		tO = tF
		tP = DR
		tQ = mH
		goto aI
	}
	mL = mK
	DZ = tF
	goto oJ
nM:
	m.G0 = t3 + 48
	mM = tR
	mN = tS
	t9 = tT
	ua = tU
	ub = tV
	uc = tW
	ud = tX
	ue = tY
	uf = tZ
	ug = t0
	uh = t1
	mO = t2
	ui = t4
	uj = t5
	uk = t6
	ul = t7
	uz = ux
	uA = uy
	goto aC
nN:
	Ep = 0
	afy = m.G1
	if afy == 2 {
		goto oN
	}
	Eq = Ep
oO:
	afF = m.G1
	if afF == 2 {
		goto oP
	}
	Er = Ep
oQ:
	afM = m.G1
	if afM == 0 {
		goto oR
	}
	t8 = Eq
oS:
	afO = m.G1
	Es = 0
	if base.B2i32(afO == Es)|base.B2i32(Er == Es) != 0 {
		goto oT
	}
oU:
	afR = m.G1
	if afR == 0 {
		goto oV
	}
oW:
	af2 = m.G1
	if af2 == 1 {
		bz = er
		bA = es
		bB = et
		bC = fO
		bD = eu
		bE = fP
		bF = ev
		bG = ew
		bH = fQ
		bI = fR
		bJ = ex
		bK = fS
		bL = ey
		bM = fT
		bN = fU
		bO = ez
		bP = eA
		bQ = fV
		bR = fW
		bS = fX
		bT = eB
		bU = eC
		bV = fY
		bW = fZ
		bX = f0
		bY = f1
		bZ = eD
		b0 = eE
		b1 = eF
		b2 = eG
		b5 = eH
		b6 = eI
		b3 = 9
		goto d
	}
	goto nO
oN:
	afz = m.G2
	afA = m.G2
	afB = *(*int32)(unsafe.Add(a, uint32(afA)))
	*(*int32)(unsafe.Add(a, uint32(afz))) = afB - 4
	afC = m.G2
	afD = *(*int32)(unsafe.Add(a, uint32(afC)))
	afE = *(*int32)(unsafe.Add(a, uint32(afD)))
	Eq = afE
	goto oO
oX:
	afS = m.G2
	afT = *(*int32)(unsafe.Add(a, uint32(afS)))
	*(*int32)(unsafe.Add(a, uint32(afT))) = 0
	afU = m.G2
	afV = m.G2
	afW = *(*int32)(unsafe.Add(a, uint32(afV)))
	Eu = 4
	*(*int32)(unsafe.Add(a, uint32(afU))) = afW + Eu
	afX = m.G2
	afY = *(*int32)(unsafe.Add(a, uint32(afX)))
	*(*int32)(unsafe.Add(a, uint32(afY))) = t8
	afZ = m.G2
	af0 = m.G2
	af1 = *(*int32)(unsafe.Add(a, uint32(af0)))
	*(*int32)(unsafe.Add(a, uint32(afZ))) = af1 + Eu
	goto oW
oP:
	afG = m.G2
	afH = m.G2
	afI = *(*int32)(unsafe.Add(a, uint32(afH)))
	*(*int32)(unsafe.Add(a, uint32(afG))) = afI - 4
	afJ = m.G2
	afK = *(*int32)(unsafe.Add(a, uint32(afJ)))
	afL = *(*int32)(unsafe.Add(a, uint32(afK)))
	Er = afL
	goto oQ
oR:
	afN = *(*int32)(unsafe.Add(a, _consts[65]))
	t8 = afN
	goto oS
oT:
	Et = 1
	m.StepsLeft = c - 1
	afP = Fn9807(m, 17001842, 33, Et, t8)
	a = m.M
	c = m.StepsLeft
	afQ = m.G1
	if afQ == Et {
		goto oX
	}
	goto oU
oV:
	base.Wasm_trap_unreachable()
	for {
	}
nP:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	un = um + 16
	EA = *(*int32)(unsafe.Add(a, uint32(un)))
	if EA != 0 {
		goto oY
	}
oZ:
	EC = *(*int32)(unsafe.Add(a, uint32(um+20)))
	if EC != 0 {
		goto o0
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(un)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(un))) = 0
	m.G0 = Ey + 608
	m.StepsLeft = c
	return Ez
oY:
	uo = EA
o1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	EB = *(*int32)(unsafe.Add(a, uint32(uo)))
	m.StepsLeft = c - 1
	Fn4608(m, uo)
	a = m.M
	c = m.StepsLeft
	if EB != 0 {
		uo = EB
		goto o1
	}
	goto oZ
o0:
	up = EC
o2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ED = *(*int32)(unsafe.Add(a, uint32(up)))
	m.StepsLeft = c - 1
	Fn4608(m, up)
	a = m.M
	c = m.StepsLeft
	if ED != 0 {
		up = ED
		goto o2
	}
	goto aJ
	goto aJ
}
