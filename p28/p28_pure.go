package p28

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p18"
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
	Ab = Fn6978(m, A, cr, ob, ob)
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
	Ax = Fn4447(m, bS, 5, 16845851, 3377)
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
	Bx = Fn4774(m, fd, iH, iI, iJ, oB)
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
	Fn2369(m, 16843518, 428, 16857920, 16911177)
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
	Fn2348(m, bz, dz)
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
	CE = Fn4774(m, fi, iM, iN, iO, oO)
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
	Fn2369(m, 16843518, 428, 16857920, 16911177)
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
	Fn2348(m, bA, dD)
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
	Fn6444(m, oY)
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
	Fn3086(m, fp, 133, fq)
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
	Ep = Fn5926(m, cy)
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
	Fn2345(m, fy, 16911857, H)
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
	Fn2345(m, jd, 16823077, 0)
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
	Fn6444(m, p4)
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
	GO = Fn5926(m, cF)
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
	H7 = Fn5926(m, cJ)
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
	Fn2345(m, f7, 16823077, 0)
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
	Fn2345(m, f9, 16911857, cC)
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
	Jh = Fn5926(m, cN)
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
	Kv = Fn6978(m, aA, cQ, rL, rL)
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
	KR = Fn4447(m, b4, 5, 16845851, 3377)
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
	LU = Fn4774(m, gx, kr, ks, kt, r7)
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
	Fn6444(m, sd)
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
	MH = Fn6978(m, gD, kE, kF, kF)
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
	M3 = Fn4447(m, b6, 5, 16845851, 3377)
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
	gH = 16898868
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
	NM = Fn5802(m, gH, gI)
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
	N5 = Fn6978(m, d9, gJ, sH, sH)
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
	Or = Fn4447(m, b7, 5, 16845851, 3377)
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
	O0 = Fn4410(m, b8)
	a = m.M
	b = m.StepsLeft
	kT = O0
	goto n1
n2:
	sX = 1
	m.StepsLeft = b - 1
	O2 = Fn5886(m, kT, b8, sX)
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
	kX = 17162800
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
	c0 = 17162864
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
	Fn2345(m, g3, 16911857, g2)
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
	Fn2345(m, g4, 16823077, 0)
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
	Rf = Fn6245(m, ce, hd, ua)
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
	Fn6246(m, ce, li)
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
	RV = Fn4410(m, cf)
	a = m.M
	b = m.StepsLeft
	lm = RV
	goto qe
qf:
	um = 1
	m.StepsLeft = b - 1
	RX = Fn5886(m, lm, cf, um)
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
	Fn2348(m, eu, 5)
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
	SZ = Fn4774(m, hz, lq, lr, ls, uJ)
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
		uN = 18652948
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
	uM = 18654428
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
	uM = 18652876
	goto qE
cD:
	Tj = m.G1
	if Tj == 2 {
		goto qF
	}
	lx = bs
	hB = 16898868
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
	TB = Fn5802(m, hB, hC)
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
	TX = Fn6978(m, cg, da, uT, uT)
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
	Uj = Fn4447(m, cj, 5, 16845851, 3377)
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
	U2 = Fn6978(m, ck, hO, u7, u7)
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
	Vo = Fn4447(m, cl, 5, 16845851, 3377)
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
	VX = Fn4410(m, cm)
	a = m.M
	b = m.StepsLeft
	lM = VX
	goto r7
r8:
	vo = 1
	m.StepsLeft = b - 1
	VZ = Fn5886(m, lM, cm, vo)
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
	W1 = Fn1919(m, bv)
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
	W4 = Fn1926(m, lU)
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
	W9 = Fn5894(m, hW, lW, lV)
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
	X9 = Fn1919(m, bw)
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
	Yc = Fn1926(m, mb)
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
	Yh = Fn5894(m, h6, md, mc)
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
	h9 = 16918851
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
	Y8 = Fn5802(m, h9, ia)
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
	ee = *(*int32)(unsafe.Add(a, _consts[22]))
	av = ee
	aw = ca ^ aa - ca
	goto bf
bg:
	bf = 1
	m.StepsLeft = b - 1
	eg = Fn1604(m, av, bf, bf)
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
	eX = *(*int32)(unsafe.Add(a, _consts[23]))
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
	eZ = Fn2825(m, az, L, 17175504)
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
	if aA == 17175504 {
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
	Fn2371(m, ag, 17175504)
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
	Fn6784(m, q)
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
	Fn2372(m, q, 16837940)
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
	if aL == 17175504 {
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
	Fn2371(m, aJ, 17175504)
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
	f0 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	f3 = Fn6292(m, 16841346, 4)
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
	*(*int32)(unsafe.Add(a, _consts[24])) = bI
	goto cg
at:
	cV = 0
	m.StepsLeft = b - 1
	f7 = Fn6978(m, s, aQ, cV, cV)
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
	ge = Fn6978(m, al, 42, cW, aS)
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
	gh = *(*int32)(unsafe.Add(a, _consts[25]))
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
	gk = Fn6292(m, 16928996, 2)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = bJ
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
	gH = *(*int32)(unsafe.Add(a, _consts[22]))
	aT = gH
	aU = c5 ^ an - c5
	goto cs
ct:
	bM = 1
	m.StepsLeft = b - 1
	gJ = Fn1604(m, aT, bM, bM)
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
	gZ = Fn6978(m, 21, Q, dd, aV)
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
	g4 = Fn6978(m, z, 42, de, c)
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
	Fn2372(m, ao, 16837940)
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
	hd = *(*int32)(unsafe.Add(a, _consts[26]))
	bR = hd
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2345(m, bR, 16777914, 0)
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
	es = *(*int32)(unsafe.Add(a, _consts[27]))
	et = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = et
	aL = es
	goto al
am:
	m.StepsLeft = b - 1
	ev = Fn5881(m, aK, ab, aJ, aL)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(ad&65535<<2)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3467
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
	fq = Fn5797(m, a8, a6, ak)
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
	f8 = Fn1414(m, bq, aq)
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
	gn = Fn1428(m, g, x)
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
	gr = Fn1428(m, g, d)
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
	gA = Fn5882(m, d, au)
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
	gD = Fn1428(m, g, 21)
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
	gY = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = gY
	ax = c5 ^ Q - c5
	goto bE
bF:
	bx = 1
	m.StepsLeft = b - 1
	g0 = Fn1604(m, aw, bx, bx)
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
	hf = Fn1428(m, g, bA)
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
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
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
		K = 18652948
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
	J = 18654428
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
	J = 18652876
	goto G
m:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16928763, j)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	v = a3
	goto O
P:
	F = 1
	m.StepsLeft = b - 1
	a5 = Fn1604(m, v, F, F)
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
	dR = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn2345(m, ao, 16928763, T)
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
	dW = Fn1844(m, U)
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
	d1 = Fn1845(m, U)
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
	d4 = Fn1620(m, n)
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
	b0 = base.B2i32(W == 17175504)
	if W == 17175504 {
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
	if aA == 17175504 {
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
	Fn2371(m, X, 17175504)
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
	Fn2372(m, C, 16837940)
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
	eF = *(*int32)(unsafe.Add(a, _consts[30]))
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
	fe = Fn7065(m, aD, 2865, bg, bg)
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
	fh = Fn5940(m, aF)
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
	fk = Fn1972(m)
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
	fn = Fn1968(m)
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
	cj = Fn1916(m, D)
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
	ft = Fn5896(m, e)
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
	fx = Fn1921(m, e)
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
	fC = Fn5896(m, e)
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
	fG = Fn6013(m, e)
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
		ag = 18652948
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
	cq = 18654428
bV:
	ag = cq
	goto f
bT:
	ag = 18652944
	goto f
bS:
	ag = 18652940
	goto f
bU:
	cq = 18652876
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
	gg = Fn4409(m, bo)
	a = m.M
	b = m.StepsLeft
	aN = gg
	aO = 2
	br = bq
	aP = bq + 15
	goto b2
b3:
	m.StepsLeft = b - 1
	gi = Fn6783(m, aN, aP, 3956)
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
	gn = Fn5914(m, aQ)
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
	gR = Fn4410(m, ah)
	a = m.M
	b = m.StepsLeft
	bs = gR
	goto cj
ck:
	m.StepsLeft = b - 1
	gT = Fn5911(m, bs, ah)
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
	hm = Fn5919(m, aU, 16837882, 33)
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
	hU = Fn5960(m, aW)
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
	hY = Fn4440(m, bx, aY, bu)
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
	Fn2486(m, bA, 6, 10)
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
	iB = *(*int32)(unsafe.Add(a, _consts[31]))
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
	iE = Fn6292(m, 16783044, fh)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = c6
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
	Fn4236(m, bv, bw)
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
	i6 = Fn6978(m, db, c9, dc, V)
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
	jn = Fn4254(m, ag)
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
	jE = *(*int32)(unsafe.Add(a, _consts[32]))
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
	jY = Fn2373(m, bC, 18012304)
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
	j4 = Fn6327(m, fD, bD, aF+12)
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
	kl = *(*int32)(unsafe.Add(a, _consts[32]))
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
	kI = Fn2373(m, G, 18012304)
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
	kN = Fn6330(m, P, aI)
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
	kQ = Fn6322(m, 0)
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
	kV = Fn6328(m, bH, aI, O)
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
	Fn2454(m, aM)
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
	lt = Fn4279(m, bQ, fS)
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
	me = *(*int32)(unsafe.Add(a, _consts[23]))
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
	mg = Fn2825(m, b3, X, 17175504)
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
	if b4 == 17175504 {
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
	Fn2371(m, aY, 17175504)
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
	Fn6784(m, y)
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
	Fn2372(m, y, 16837940)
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
	gQ = base.B2i32(a1 == 17175504)
	if a1 == 17175504 {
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
	Fn2371(m, cd, 17175504)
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
	ne = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ng = Fn2825(m, cg, aa, 17175504)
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
	if ch == 17175504 {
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
	Fn2371(m, a7, 17175504)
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
	Fn6784(m, z)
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
	Fn2372(m, z, 16837940)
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
	if cq == 17175504 {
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
	Fn2371(m, Q, 17175504)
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
	n0 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	ok = Fn2373(m, cx, 18012304)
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
	oq = Fn6327(m, hu, cy, be+12)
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
	oH = *(*int32)(unsafe.Add(a, _consts[33]))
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
	o4 = Fn2373(m, J, 18012304)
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
	o9 = Fn6330(m, S, bh)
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
	pc = Fn6322(m, 0)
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
	ph = Fn6328(m, cB, bh, R)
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
	Fn2454(m, bl)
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
	pR = Fn4279(m, cJ, cL)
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
	pW = *(*int32)(unsafe.Add(a, _consts[34]))
	cN = pW
	cO = T + 16
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn2345(m, cN, 16943302, cO)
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
	p1 = *(*int32)(unsafe.Add(a, _consts[34]))
	cP = p1
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn2345(m, cP, 16943355, ay)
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
	qs = *(*int32)(unsafe.Add(a, _consts[29]))
	cU = qs
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2345(m, cU, 16830897, 0)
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
	Fn2372(m, bp, 16837940)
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
	Fn2372(m, c3, 16837940)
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
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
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
	jm = base.B2i32(bq == 17175504)
	if bq == 17175504 {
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
	Fn2371(m, dT, 17175504)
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
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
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
	jA = base.B2i32(br == 17175504)
	if br == 17175504 {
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
	Fn2371(m, aO, 17175504)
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
	ae = *(*int32)(unsafe.Add(a, _consts[37]))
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
	jL = base.B2i32(by == 17175504)
	if by == 17175504 {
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
	Fn2371(m, bx, 17175504)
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
	af = *(*int32)(unsafe.Add(a, _consts[35]))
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
	j0 = base.B2i32(bA == 17175504)
	if bA == 17175504 {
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
	Fn2371(m, d4, 17175504)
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
	av = *(*int32)(unsafe.Add(a, _consts[38]))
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
	j7 = base.B2i32(bC == 17175504)
	if bC == 17175504 {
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
	Fn2371(m, d6, 17175504)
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
	if ee == 17175504 {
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
	Fn2371(m, ed, 17175504)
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
	Fn2372(m, ai, 16837940)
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
	px = *(*int32)(unsafe.Add(a, _consts[38]))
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
	if gX == 17175504 {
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
	Fn2371(m, ej, 17175504)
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
	Fn2372(m, ax, 16837940)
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
	if ey == 17175504 {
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
	Fn2371(m, ex, 17175504)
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
	Fn2372(m, aj, 16837940)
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
	if eG == 17175504 {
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
	Fn2371(m, eF, 17175504)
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
	Fn2372(m, ak, 16837940)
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
	if eN == 17175504 {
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
	Fn2371(m, eM, 17175504)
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
	Fn2372(m, al, 16837940)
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
	s2 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	tm = Fn2373(m, eR, 18012304)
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
	ts = Fn6327(m, lj, eS, b7+12)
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
	tJ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	t6 = Fn2373(m, Z, 18012304)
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
	ub = Fn6330(m, aA, b9)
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
	ue = Fn6322(m, 0)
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
	uj = Fn6328(m, eX, b9, az)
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
	Fn2454(m, cd)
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
	uR = Fn4279(m, e5, lB)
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
	vx = Fn6471(m)
	a = m.M
	b = m.StepsLeft
	vy = *(*int32)(unsafe.Add(a, _consts[32]))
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
	vB = Fn6474(m, e8, e9, fa)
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
	vF = Fn1620(m, fb)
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
	vI = Fn6474(m, e8, e9, h5)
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
	we = Fn6471(m)
	a = m.M
	b = m.StepsLeft
	wf = *(*int32)(unsafe.Add(a, _consts[32]))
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
	wi = Fn6474(m, fe, ff, fg)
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
	wm = Fn1620(m, fh)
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
	wp = Fn6474(m, fe, ff, ia)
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
	if fs == 17175504 {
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
	Fn2371(m, fr, 17175504)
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
	Fn2372(m, am, 16837940)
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
	if fz == 17175504 {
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
	Fn2371(m, fy, 17175504)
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
	Fn2372(m, an, 16837940)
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
	ys = Fn6471(m)
	a = m.M
	b = m.StepsLeft
	yt = *(*int32)(unsafe.Add(a, _consts[32]))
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
	yw = Fn6474(m, fB, fC, fD)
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
	yA = Fn1620(m, fE)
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
	yD = Fn6474(m, fB, fC, iI)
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
	mB = *(*int32)(unsafe.Add(a, _consts[39]))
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
	if iP == 17175504 {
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
	Fn2371(m, fF, 17175504)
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
	Fn2372(m, aJ, 16837940)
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
	zQ = Fn6471(m)
	a = m.M
	b = m.StepsLeft
	zR = *(*int32)(unsafe.Add(a, _consts[32]))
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
	zU = Fn6474(m, fL, fM, fN)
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
	zY = Fn1620(m, fO)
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
	z1 = Fn6474(m, fL, fM, iS)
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
	Fn2372(m, a4, 16837940)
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
	An = *(*int32)(unsafe.Add(a, _consts[40]))
	fP = An
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn2345(m, fP, 16921984, 0)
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
	Fn2372(m, bi, 16837940)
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
	Fn2372(m, bj, 16837940)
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
	Fn2372(m, bk, 16837940)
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
	Fn2372(m, dw, 16837940)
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
func Fn1237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, PL, PM, PN, PO, PP, bN, PQ, PR, PS, PT, PU, PV, PW, PX, PY int32
	var PZ, P0, P1, bI, hy, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, P2 int32
	var P3, P4, P5, P6, P7, P8, kk, P9, Qa, tx, kl, bV, bW, Qb, Qc, Qd int32
	var bt, Qe, km, ty, tz, Qf, tA, tB, tC, Qg, tD, tE, Qh, tF, kn, tG int32
	var ko, tH, kp, tI, kq, kr, ks, tJ, kt, tK, tL, tM, tN, tO, tP, tQ int32
	var Qi, f, aX, l, aY, e, t, d, u, F, q, c, aZ, g, v, h int32
	var w, j, ao, k, ap, n, U, o, aq, p, a0, i, a1, E, a2, r int32
	var a3, aL, a4, B, a5, A, a6, s, a7, at, a8, bd, a9, aP, ba, be int32
	var bb, Qj, Qk, Ql, Qm, ku, tR, tS, tT, Qn, kv, tU, tV, tW, Qo, kw int32
	var kx, tX, tY, tZ, Qp, ky, kz, kA, t0, t1, t2, Qq, kB, t3, Qr, fA int32
	var dB, dC, bY, Qs, Qt, kC, Qu, Qv, t4, Qw, Qx, t5, t6, t7, t8, Qy int32
	var Qz, QA, t9, kD, kE, ua, ub, QB, uc, ud, kF, ue, QC, hz, fB, fC int32
	var bZ, QD, QE, uf, QF, ug, QG, QH, kG, uh, QI, QJ, ui, QK, QL, uj int32
	var uk, cs, b0, em, kH, ul, um, un, QM, kI, uo, up, uq, ur, QN, kJ int32
	var us, ut, uu, uv, QO, kK, uw, ux, QP, fD, fE, en, uy, QQ, QR, QS int32
	var fF, uz, QT, QU, uA, QV, QW, uB, QX, QY, uC, QZ, Q0, uD, uE, fG int32
	var eo, hA, kL, uF, uG, uH, Q1, kM, uI, uJ, Q2, hB, hC, fH, kN, Q3 int32
	var Q4, Q5, kO, uK, Q6, Q7, uL, Q8, Q9, uM, hD, uN, kP, fI, ep, kQ int32
	var kR, hE, uO, uP, uQ, Ra, kS, uR, uS, Rb, kT, kU, kV, fJ, uT, uU int32
	var Rc, Rd, kW, uV, Re, Rf, uW, Rg, Rh, uX, uY, uZ, u0, u1, Ri, kX int32
	var u2, u3, u4, u5, Rj, kY, u6, u7, Rk, fK, fL, eq, u8, u9, va, kZ int32
	var k0, k1, k2, Rl, vb, k3, k4, k5, k6, cX, er, fM, fN, Rm, vc, Rn int32
	var k7, k8, fO, k9, la, vd, lb, ve, Ro, lc, es, ld, vf, vg, vh, Rp int32
	var le, lf, vi, vj, vk, Rq, lg, lh, vl, vm, vn, Rr, li, vo, Rs, dD int32
	var dE, dF, fP, vp, Rt, hF, vq, vr, vs, vt, hG, fQ, et, hH, lj, lk int32
	var ct, Ru, Rv, vu, vv, Rw, ll, hI, hJ, eu, vw, vx, vy, vz, vA, vB int32
	var vC, Rx, vD, lm, vE, vF, vG, ln, vH, vI, lo, ev, fR, vJ, lp, hK int32
	var hL, vK, Ry, lq, lr, ls, vL, vM, lt, Rz, RA, vN, vO, vP, RB, vQ int32
	var vR, hM, lu, vS, vT, vU, RC, lv, lw, vV, vW, vX, RD, lx, ly, vY int32
	var vZ, v0, RE, lz, v1, RF, fS, ew, ex, cY, au, RG, RH, lA, aQ, lB int32
	var RI, cu, hN, RJ, RK, lC, v2, v3, v4, RL, lD, RM, lE, v5, v6, RN int32
	var RO, lF, v7, v8, v9, RP, RQ, wa, ey, dG, ez, lG, wb, wc, dH, wd int32
	var we, wf, wg, wh, RR, hO, fT, bk, RS, fU, RT, fV, RU, fW, fX, RV int32
	var wi, RW, hP, RX, RY, RZ, R0, wj, R1, hQ, R2, R3, R4, R5, wk, R6 int32
	var hR, R7, R8, R9, Sa, wl, Sb, hS, Sc, Sd, Se, Sf, wm, wn, wo, wp int32
	var dI, wq, wr, ws, wt, Sg, Sh, Si, Sj, Sk, wu, av, aw, ax, Sl, wv int32
	var Sm, ww, Sn, wx, So, wy, Sp, wz, Sq, wA, Sr, wB, Ss, wC, St, wD int32
	var Su, wE, Sv, wF, Sw, wG, Sx, wH, Sy, wI, Sz, wJ, SA, wK, SB, wL int32
	var SC, wM, SD, wN, SE, lH, lI, hT, lJ, b1, wO, SF, cZ, cv, SG, b2 int32
	var wP, SH, SI, wQ, SJ, SK, wR, SL, SM, wS, SN, SO, wT, SP, SQ, wU int32
	var SR, SS, wV, wW, ST, SU, wX, wY, lK, hU, c0, c1, SV, SW, lL, SX int32
	var wZ, SY, lM, SZ, S0, lN, S1, S2, lO, S3, S4, lP, S5, S6, lQ, S7 int32
	var S8, c2, w0, eA, eB, w1, S9, lR, lS, w2, w3, w4, lT, w5, w6, w7 int32
	var w8, w9, lU, bf, Ta, xa, Tb, xb, Tc, xc, Td, xd, Te, xe, Tf, xf int32
	var Tg, xg, Th, xh, Ti, xi, Tj, xj, Tk, xk, Tl, xl, Tm, xm, Tn, xn int32
	var To, xo, Tp, lV, xp, xq, xr, hV, hW, xs, lW, eC, xt, xu, xv, xw int32
	var aR, xx, xy, xz, Tq, xA, Tr, xB, Ts, xC, Tt, xD, Tu, xE, Tv, xF int32
	var Tw, xG, Tx, xH, Ty, xI, Tz, xJ, TA, xK, TB, xL, TC, xM, TD, xN int32
	var TE, xO, xP, TF, hX, lX, xQ, xR, hY, lY, fY, lZ, l2, xS, xT, xU int32
	var l3, xV, xW, xX, l4, xY, xZ, TG, l5, x0, x1, x2, x3, l6, l7, x4 int32
	var eD, x5, x6, TH, x7, TI, x8, TJ, x9, TK, l8, ya, yb, yc, fZ, l9 int32
	var yd, TL, ye, yf, ma, yg, yh, yi, mb, yj, yk, TM, mc, yl, ym, yn int32
	var yo, md, me, yp, eE, yq, yr, TN, ys, TO, yt, TP, yu, TQ, mf, yv int32
	var yw, yx, mg, mh, yy, TR, TS, yz, yA, yB, mi, mj, yC, mk, ml, TT int32
	var yD, TU, yE, TV, yF, yG, yH, yI, yJ, yK, yL, yM, mm, mn, dJ, mo int32
	var mp, yN, yO, mq, yP, TW, yQ, TX, mr, ms, eF, yR, TY, hZ, h0, TZ int32
	var yS, T0, T1, yT, h1, eG, x, eH, yU, h2, T2, c3, yV, T3, T4, T5 int32
	var yW, T6, T7, yX, T8, yY, T9, Ua, Ub, yZ, Uc, Ud, mt, mu, y0, Ue int32
	var mv, y1, Uf, Ug, y2, y3, y4, bu, Uh, Ui, Uj, Uk, Ul, Um, Un, Uo int32
	var Up, Uq, Ur, Us, Ut, Uu, mw, mx, y5, y6, y7, my, aS, bv, mz, mA int32
	var mB, Uv, y8, h3, y9, f0, mC, za, zb, c4, bg, h4, zc, zd, ze, zf int32
	var zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL int32
	var zM, zN, zO, zP, zQ, Uw, h5, h6, zR, mD, zS, zT, Ux, zU, h7, zV int32
	var zW, Uy, Uz, h8, zX, mE, zY, zZ, UA, h9, f1, mF, mG, mH, mI, z0 int32
	var z1, UB, mJ, z2, z3, z4, f2, z5, ia, mK, z6, mL, f3, dK, ib, z7 int32
	var ic, z8, UC, UD, mM, mN, mO, mP, mQ, f4, z9, Aa, Ab, eI, mR, Ac int32
	var UE, Ad, dL, id, Ae, UF, UG, cw, mS, f5, Af, Ag, mT, Ah, mU, UH int32
	var Ai, Aj, Ak, mV, Al, mW, Am, mX, An, mY, mZ, Ao, UI, m0, UJ, UK int32
	var UL, Ap, ar, UM, Aq, m1, m2, m3, m4, m5, eJ, cx, UN, m6, Ar, UO int32
	var As, m7, f6, ie, f7, ig, cy, At, Au, m8, m9, na, nb, UP, Av, Aw int32
	var Ax, nc, nd, Ay, Az, c5, c6, bX, c7, bO, AA, ne, AB, AC, AD, nf int32
	var ih, ii, ng, AE, AF, UQ, AG, AH, nh, ni, nj, AI, AJ, AK, nk, UR int32
	var AL, AM, US, AN, nl, ij, ik, nm, AO, AP, UT, AQ, AR, nn, AS, AT int32
	var AU, AV, no, AW, AX, np, il, im, nq, AY, AZ, UU, A0, A1, nr, A2 int32
	var A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, ns, nt, nu, nv, eK, eL int32
	var nw, Bd, nx, Be, Bf, in, eM, Bg, Bh, Bi, Bj, Bk, ny, nz, nA, nB int32
	var nC, nD, eN, eO, eP, eQ, UV, UW, nE, eR, y, Bl, eS, Bm, io, UX int32
	var c8, Bn, UY, UZ, U0, Bo, U1, U2, Bp, U3, Bq, U4, U5, U6, Br, U7 int32
	var U8, nF, Bs, nG, Bt, U9, nH, Bu, Va, Vb, Bv, Bw, Bx, Vc, bw, bx int32
	var Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, nI, nJ int32
	var By, Bz, BA, nK, bl, aT, by, nL, nM, nN, Vr, BB, ip, BC, f8, nO int32
	var BD, BE, c9, bh, iq, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP int32
	var BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5 int32
	var B6, ir, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Vs, is int32
	var it, Cj, nP, Ck, Cl, Vt, Cm, iu, Cn, Co, Vu, Vv, nQ, nR, Cp, nS int32
	var Cq, Cr, Vw, iv, f9, nT, nU, nV, nW, Cs, Ct, Vx, nX, Cu, Cv, Cw int32
	var ga, Cx, iw, nY, Cy, nZ, gb, dM, ix, Cz, iy, CA, Vy, Vz, n0, n1 int32
	var n2, n3, n4, gc, CB, CC, CD, eT, n5, CE, VA, CF, dN, iz, CG, VB int32
	var VC, cz, n6, gd, CH, CI, n7, CJ, n8, VD, CK, CL, CM, n9, CN, oa int32
	var CO, ob, CP, oc, od, CQ, VE, oe, VF, VG, VH, CR, as, VI, VJ, VK int32
	var ge, da, of, eU, z, CS, eV, CT, iA, VL, db, CU, VM, VN, VO, CV int32
	var VP, VQ, CW, VR, CX, VS, VT, VU, CY, VV, VW, og, CZ, oh, C0, VX int32
	var oi, C1, VY, VZ, C2, C3, C4, V0, bz, bA, V1, V2, V3, V4, V5, V6 int32
	var V7, V8, V9, Wa, Wb, Wc, Wd, We, oj, ok, C5, C6, C7, ol, bm, aU int32
	var bB, om, on, oo, Wf, C8, iB, C9, gf, op, Da, Db, cA, bi, iC, Dc int32
	var Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds int32
	var Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, iD, DE, DF, DG, DH int32
	var DI, DJ, DK, DL, DM, DN, DO, DP, Wg, iE, iF, DQ, oq, DR, DS, Wh int32
	var DT, iG, DU, DV, Wi, Wj, or, os, DW, ot, DX, DY, Wk, iH, gg, ou int32
	var ov, ow, ox, DZ, D0, Wl, oy, D1, D2, D3, gh, D4, iI, oz, D5, oA int32
	var gi, dO, iJ, D6, iK, D7, Wm, Wn, oB, oC, oD, oE, oF, gj, D8, D9 int32
	var Ea, eW, oG, Eb, Wo, Ec, dP, iL, Ed, Wp, Wq, cB, oH, gk, Ee, Ef int32
	var oI, Eg, oJ, Wr, Eh, Ei, Ej, oK, Ek, oL, El, oM, Em, oN, oO, En int32
	var Ws, oP, Wt, Wu, Wv, Eo, an, Ww, Ep, Eq, Er, Es, Et, V, cC, eX int32
	var gl, W, dQ, gm, cD, dc, cE, bC, cF, cG, dR, cH, dS, dT, dU, cI int32
	var dV, dW, dX, dY, bD, bP, Eu, iM, oQ, iN, Ev, Ew, Wx, Ex, iO, Wy int32
	var Wz, dZ, Ey, Ez, EA, EB, WA, WB, WC, X, eY, gn, oR, WD, WE, dd int32
	var oS, EC, ED, EE, gp, b3, cJ, oT, WF, iP, EF, gq, WG, EG, oU, EH int32
	var EI, gr, eZ, bQ, oV, WH, WI, oW, d0, EJ, iQ, EK, EL, EM, oX, EN int32
	var oY, oZ, iR, WJ, EO, EP, iS, EQ, ER, ES, o0, WK, ET, EU, EV, EW int32
	var EX, EY, e0, o1, gs, gt, WL, EZ, o2, WM, o3, iT, cK, E0, gu, d1 int32
	var d2, gv, E1, bn, WN, o4, o5, o6, o7, E2, E3, E4, E5, iU, E6, iV int32
	var WO, gw, E7, E8, o8, b4, b5, E9, WP, Fa, WQ, Fb, WR, Fc, WS, Fd int32
	var WT, Fe, WU, Ff, WV, Fg, WW, o9, Fh, Fi, Fj, gx, Fk, Fl, iW, WX int32
	var gy, pa, Fm, Fn, b6, b7, Fo, WY, Fp, WZ, Fq, W0, Fr, W1, Fs, W2 int32
	var Ft, W3, Fu, W4, Fv, W5, pb, Fw, Fx, iX, pc, pd, pe, Fy, W6, pf int32
	var Fz, FA, FB, pg, FC, FD, b8, b9, FE, W7, FF, W8, FG, W9, FH, Xa int32
	var FI, Xb, FJ, Xc, FK, Xd, FL, Xe, ph, FM, FN, pi, iY, FO, iZ, Xf int32
	var gz, FP, FQ, pj, ca, cb, FR, Xg, FS, Xh, FT, Xi, FU, Xj, FV, Xk int32
	var FW, Xl, FX, Xm, FY, Xn, pk, FZ, F0, gA, de, df, cc, i0, F1, F2 int32
	var F3, F4, gB, gC, F5, Xo, pl, Xp, F6, Xq, F7, F8, F9, Ga, pm, pn int32
	var po, bE, bF, Gb, Xr, Gc, Xs, pp, Xt, Gd, Xu, Ge, Xv, Gf, Xw, Gg int32
	var Xx, Gh, Xy, Gi, Xz, Gj, XA, Gk, XB, Gl, XC, pq, Gm, Gn, pr, d3 int32
	var i1, i2, XD, Go, Gp, i3, Gq, ps, pt, XE, Gr, XF, pu, XG, Gs, gD int32
	var Gt, gE, Gu, XH, Gv, XI, XJ, cL, cd, cM, ce, i4, i5, pv, pw, Gw int32
	var Gx, Gy, Gz, GA, GB, GC, GD, GE, XK, XL, px, GF, XM, GG, GH, GI int32
	var py, pz, pA, pB, XN, GJ, GK, GL, pC, pD, GM, GN, e1, gF, gG, e2 int32
	var cf, pE, GO, pF, GP, GQ, GR, GS, GT, GU, pG, pH, pI, pJ, XO, GV int32
	var GW, GX, pK, pL, GY, GZ, G3, G4, G5, G6, G7, pM, XP, XQ, G8, gH int32
	var G9, gI, Ha, Hb, i6, Hc, i7, i8, i9, Hd, He, XR, Hf, pN, pO, e3 int32
	var gJ, cg, dg, e4, ja, pP, pQ, pR, pS, pT, pU, Hg, pV, Hh, Hi, Hj int32
	var pW, Hk, Hl, Hm, Hn, XS, pX, pY, pZ, p0, Ho, Hp, XT, Hq, Hr, p1 int32
	var Hs, Ht, Hu, p2, XU, XV, Hv, Hw, Hx, Hy, Hz, HA, HB, e5, gK, gL int32
	var jb, bo, gM, jc, gN, gO, gP, gQ, gR, gS, p3, gT, p4, p5, p6, gU int32
	var p7, p8, p9, qa, qb, HC, XW, HD, HE, HF, qc, qd, qe, qf, XX, HG int32
	var HH, HI, qg, qh, HJ, HK, e6, gV, gW, e7, ch, qi, HL, qj, XY, HM int32
	var HN, HO, HP, HQ, HR, qk, ql, qm, qn, XZ, HS, HT, HU, qo, qp, HV int32
	var HW, HX, HY, HZ, H0, H1, qq, X0, X1, X2, qr, qs, qt, H2, H3, jd int32
	var H4, H5, H6, H7, X3, H8, qu, qv, e8, gX, dh, di, e9, je, qw, qx int32
	var qy, qz, qA, qB, H9, qC, Ia, Ib, Ic, qD, Id, Ie, If, Ig, qE, qF int32
	var qG, qH, Ih, Ii, X4, Ij, Ik, qI, Il, Im, In, qJ, X5, X6, Io, Ip int32
	var Iq, Ir, Is, fa, gY, gZ, g0, aM, g1, g2, d4, fb, g3, fc, g4, g5 int32
	var jf, g6, jg, jh, ji, g7, jj, jk, jl, jm, It, Iu, Iv, Iw, Ix, Iy int32
	var Iz, IA, IB, IC, ID, IE, IF, IG, IH, qK, g8, X7, X8, X9, qL, Ya int32
	var Yb, II, Yc, qM, IJ, qN, IK, IL, qO, IM, qP, d5, IN, qQ, IO, qR int32
	var Yd, qS, IP, IQ, IR, IS, IT, qT, ci, IU, cj, Ye, IV, Yf, IW, Yg int32
	var IX, Yh, IY, Yi, IZ, Yj, I0, Yk, I1, Yl, qU, I2, I3, qV, I4, Ym int32
	var I5, qW, qX, qY, qZ, jn, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg, rh, Yn, Yo, ri, rj, rk, I6, I7, I8 int32
	var I9, Ja, Jb, Jc, Jd, Je, rl, bc, fd, rm, jo, jp, bG, jq, Jf, Yp int32
	var jr, rn, ro, Yq, js, Yr, Ys, cN, jt, Yt, Yu, rp, Jg, Jh, Ji, Yv int32
	var rq, Yw, rr, Jj, Jk, Yx, Yy, rs, Jl, Jm, Jn, Yz, YA, Jo, fe, d6 int32
	var ff, rt, Jp, Jq, d7, Jr, Js, Jt, Ju, Jv, YB, ju, g9, bp, YC, ha int32
	var YD, hb, YE, hc, hd, YF, Jw, YG, jv, YH, YI, YJ, YK, Jx, YL, jw int32
	var YM, YN, YO, YP, Jy, YQ, jx, YR, YS, YT, YU, Jz, YV, jy, YW, YX int32
	var YY, YZ, JA, JB, JC, JD, d8, JE, JF, JG, JH, Y0, Y1, Y2, Y3, Y4 int32
	var JI, ay, az, aA, Y5, JJ, Y6, JK, Y7, JL, Y8, JM, Y9, JN, Za, JO int32
	var Zb, JP, Zc, JQ, Zd, JR, Ze, JS, Zf, JT, Zg, JU, Zh, JV, Zi, JW int32
	var Zj, JX, Zk, JY, Zl, JZ, Zm, J0, Zn, J1, Zo, ru, rv, jz, rw, ck int32
	var J2, Zp, dj, cO, Zq, cl, J3, Zr, Zs, J4, Zt, Zu, J5, Zv, Zw, J6 int32
	var Zx, Zy, J7, Zz, ZA, J8, ZB, ZC, J9, Ka, ZD, ZE, Kb, Kc, rx, jA int32
	var dk, dl, ZF, ZG, ry, ZH, Kd, ZI, rz, ZJ, ZK, rA, ZL, ZM, rB, ZN int32
	var ZO, rC, ZP, ZQ, rD, ZR, ZS, dm, Ke, ZT, Kf, rE, Kg, rF, Kh, Ki int32
	var jB, aN, d9, jC, ZU, rG, rH, rI, Kj, rJ, ZV, bJ, ZW, ZX, ZY, cP int32
	var jD, ZZ, Z0, rK, Kk, Kl, Km, Z1, rL, Z2, rM, Kn, Ko, Z3, Z4, rN int32
	var Kp, Kq, Kr, Z5, Z6, Ks, fg, ea, fh, rO, Kt, Ku, eb, Kv, Kw, Kx int32
	var Ky, Kz, Z7, jE, he, bq, Z8, hf, Z9, hg, aaa, hh, hi, aab, KA, aac int32
	var jF, aad, aae, aaf, aag, KB, aah, jG, aai, aaj, aak, aal, KC, aam, jH, aan int32
	var aao, aap, aaq, KD, aar, jI, aas, aat, aau, aav, KE, KF, KG, KH, ec, KI int32
	var KJ, KK, KL, aaw, aax, aay, aaz, aaA, KM, aB, aC, aD, aaB, KN, aaC, KO int32
	var aaD, KP, aaE, KQ, aaF, KR, aaG, KS, aaH, KT, aaI, KU, aaJ, KV, aaK, KW int32
	var aaL, KX, aaM, KY, aaN, KZ, aaO, K0, aaP, K1, aaQ, K2, aaR, K3, aaS, K4 int32
	var aaT, K5, aaU, rP, rQ, jJ, rR, cm, K6, aaV, dn, cQ, aaW, cn, K7, aaX int32
	var aaY, K8, aaZ, aa0, K9, aa1, aa2, La, aa3, aa4, Lb, aa5, aa6, Lc, aa7, aa8 int32
	var Ld, Le, aa9, aba, Lf, Lg, rS, jK, do, dp, abb, abc, rT, abd, Lh, abe int32
	var rU, abf, abg, rV, abh, abi, rW, abj, abk, rX, abl, abm, rY, abn, abo, dq int32
	var Li, Lj, rZ, r0, jL, aO, ed, jM, abp, r1, r2, r3, Lk, r4, abq, bK int32
	var abr, abs, abt, cR, jN, abu, abv, r5, Ll, Lm, Ln, abw, r6, abx, r7, Lo int32
	var Lp, aby, abz, r8, Lq, Lr, Ls, abA, abB, Lt, fi, ee, fj, r9, Lu, Lv int32
	var ef, Lw, Lx, Ly, Lz, LA, abC, jO, hj, br, abD, hk, abE, hl, abF, hm int32
	var hn, abG, LB, abH, jP, abI, abJ, abK, abL, LC, abM, jQ, abN, abO, abP, abQ int32
	var LD, abR, jR, abS, abT, abU, abV, LE, abW, jS, abX, abY, abZ, ab0, LF, LG int32
	var LH, LI, eg, LJ, LK, LL, LM, ab1, ab2, ab3, ab4, ab5, LN, aE, aF, aG int32
	var ab6, LO, ab7, LP, ab8, LQ, ab9, LR, aca, LS, acb, LT, acc, LU, acd, LV int32
	var ace, LW, acf, LX, acg, LY, ach, LZ, aci, L0, acj, L2, ack, L6, acl, L9 int32
	var acm, Ma, acn, Mb, aco, Mc, acp, sa, sb, jT, sc, co, Md, acq, dr, cS int32
	var acr, cp, Me, acs, act, Mf, acu, acv, Mg, acw, acx, Mh, acy, acz, Mi, acA int32
	var acB, Mj, acC, acD, Mk, Ml, acE, acF, Mm, Mn, sd, jU, ds, dt, acG, acH int32
	var se, acI, Mo, acJ, sf, acK, acL, sg, acM, acN, sh, acO, acP, si, acQ, acR int32
	var sj, acS, acT, du, Mp, Mq, sk, sl, cT, dv, fk, ho, Mr, sm, Ms, Mt int32
	var Mu, acU, sn, Mv, acV, so, jV, jW, jX, acW, acX, acY, Mw, Mx, My, Mz int32
	var MA, sp, MB, MC, MD, bH, bL, sq, cU, fl, eh, acZ, sr, ME, MF, MG int32
	var ac0, ss, st, MH, MI, MJ, ac1, su, sv, MK, ML, MM, ac2, sw, MN, ac3 int32
	var hp, fm, fn, fo, ac4, ac5, MO, sx, sy, sz, sA, MP, MQ, MR, MS, MT int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, C, J int32
	var K, L, D, N, G, O, H, I, P, Q, R, S, T, ac6, bR, jY int32
	var sB, bM, fp, fq, dw, sC, ei, jZ, j0, j1, MU, ac7, fr, sD, j2, j3 int32
	var ac8, MV, ac9, ada, MW, adb, adc, add, MX, MY, hq, fs, j4, ade, adf, aH int32
	var adg, adh, adi, adj, aV, sE, adk, cV, j5, adl, adm, sF, MZ, M0, M1, adn int32
	var sG, ado, sH, M2, M3, adp, adq, sI, M4, M5, M6, adr, ads, M7, ft, ej int32
	var fu, sJ, M8, M9, ek, Na, Nb, Nc, Nd, Ne, adt, j6, hr, bs, adu, hs int32
	var adv, ht, adw, hu, hv, adx, Nf, ady, j7, adz, adA, adB, adC, Ng, adD, j8 int32
	var adE, adF, adG, adH, Nh, adI, j9, adJ, adK, adL, adM, Ni, adN, ka, adO, adP int32
	var adQ, adR, Nj, Nk, Nl, Nm, el, Nn, No, Np, Nq, adS, adT, adU, adV, adW int32
	var Nr, aI, aJ, aK, adX, Ns, adY, Nt, adZ, Nu, ad0, Nv, ad1, Nw, ad2, Nx int32
	var ad3, Ny, ad4, Nz, ad5, NA, ad6, NB, ad7, NC, ad8, ND, ad9, NE, aea, NF int32
	var aeb, NG, aec, NH, aed, NI, aee, NJ, aef, NK, aeg, sK, sL, kb, sM, cq int32
	var NL, aeh, dx, cW, aei, cr, NM, aej, aek, NN, ael, aem, NO, aen, aeo, NP int32
	var aep, aeq, NQ, aer, aes, NR, aet, aeu, NS, NT, aev, aew, NU, NV, sN, kc int32
	var dy, dz, aex, aey, sO, aez, NW, aeA, sP, aeB, aeC, sQ, aeD, aeE, sR, aeF int32
	var aeG, sS, aeH, aeI, sT, aeJ, aeK, dA, NX, fv, fw, NY, aeL, sU, sV, NZ int32
	var N0, N1, sW, N2, N3, N4, N5, N6, sX, bj, aeM, N7, aeN, N8, aeO, N9 int32
	var aeP, Oa, aeQ, Ob, aeR, Oc, aeS, Od, aeT, Oe, aeU, Of, aeV, Og, aeW, Oh int32
	var aeX, Oi, aeY, Oj, aeZ, Ok, ae0, Ol, ae1, sY, Om, On, Oo, kd, ke, Op int32
	var sZ, fx, Oq, Or, Os, Ot, aW, Ou, Ov, Ow, ae2, Ox, ae3, Oy, ae4, Oz int32
	var ae5, OA, ae6, OB, ae7, OC, ae8, OD, ae9, OE, afa, OF, afb, OG, afc, OH int32
	var afd, OI, afe, OJ, aff, OK, afg, OL, OM, afh, kf, s0, ON, OO, kg, s1 int32
	var hw, s2, s3, OP, OQ, OR, s4, OS, OT, OU, s5, OV, OW, afi, s6, OX int32
	var OY, OZ, O0, s7, s8, O1, fy, O2, O3, afj, O4, afk, O5, afl, O6, afm int32
	var s9, O7, O8, O9, hx, ta, Pa, afn, Pb, Pc, tb, Pd, Pe, Pf, tc, Pg int32
	var Ph, afo, td, Pi, Pj, Pk, Pl, te, tf, Pm, fz, Pn, Po, afp, Pp, afq int32
	var Pq, afr, Pr, afs, tg, Ps, Pt, Pu, th, ti, Pv, aft, afu, Pw, Px, Py int32
	var tj, tk, afv, afw, Pz, tl, PA, PB, PC, PD, tm, PE, PF, PG, PH, afx int32
	var PI, PJ, afy, PK, bS, bT, afz, afA, afB, afC, afD, afE, afF, bU, afG, afH int32
	var afI int32
	var kh, ki, kj int64
	am = 0
	PL = m.G1
	if PL == 2 {
		goto bs
	}
	bI = l0
	hy = l1
	tn = am
	to = am
	tp = am
	tq = am
	tr = am
	ts = am
	tt = am
	tu = am
	tv = am
	tw = am
bt:
	P2 = m.G1
	if P2 == 2 {
		goto bu
	}
	kk = am
bv:
	P9 = m.G1
	if P9 == 0 {
		goto bw
	}
	kl = tp
	bV = tu
	bW = tv
bx:
	Qb = m.G1
	if Qb == 0 {
		goto by
	}
	tF = am
	kn = tn
	tG = am
	ko = to
	tH = kl
	kp = tq
	tI = am
	kq = tr
	kr = ts
	ks = tt
	tJ = am
	kt = tw
	tK = am
	tL = am
	tM = am
	tN = am
	tO = am
	tP = am
	tQ = am
bz:
	Qi = m.G1
	if Qi == 0 {
		goto bA
	}
	bR = bI
	jY = hy
	sB = kn
	bM = ko
	fp = tH
	fq = kp
	dw = kq
	sC = kr
	ei = ks
	jZ = bV
	j0 = bW
	j1 = kt
	MU = kk
bB:
	ac7 = m.G1
	if ac7 == 0 {
		goto bC
	}
	j2 = sB
	j3 = jZ
bD:
	ac8 = m.G1
	MV = 0
	if base.B2i32(ac8 == MV)|base.B2i32(MU == MV) != 0 {
		goto bE
	}
	MW = j2
bF:
	adb = m.G1
	if adb == 0 {
		goto bG
	}
	MX = fq
	MY = dw
bH:
	hq = MX
	fs = MY
	j4 = j3
B:
	ade = m.G1
	if ade == 0 {
		goto bI
	}
	PH = j4
bJ:
	afx = m.G1
	if afx == 0 {
		goto bK
	}
bL:
	PI = PH
	PJ = j0
bM:
	afy = m.G1
	if afy != 0 {
		goto bN
	}
	PK = -4
bO:
	bS = PK
	bT = PJ
j:
	afz = m.G1
	if afz == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	PM = m.G2
	PN = m.G2
	PO = *(*int32)(unsafe.Add(a, uint32(PN)))
	*(*int32)(unsafe.Add(a, uint32(PM))) = PO - 48
	PP = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(PP)))
	PQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	PR = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	PS = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	PT = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	PU = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	PV = *(*int32)(unsafe.Add(a, uint32(bN)+24))
	PW = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	PX = *(*int32)(unsafe.Add(a, uint32(bN)+32))
	PY = *(*int32)(unsafe.Add(a, uint32(bN)+36))
	PZ = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	P0 = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	P1 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bI = PQ
	hy = P1
	tn = PT
	to = PR
	tp = PS
	tq = PU
	tr = PW
	ts = PV
	tt = PZ
	tu = PX
	tv = PY
	tw = P0
	goto bt
bQ:
	afA = m.G2
	afB = *(*int32)(unsafe.Add(a, uint32(afA)))
	*(*int32)(unsafe.Add(a, uint32(afB))) = 0
	afC = m.G2
	afD = m.G2
	afE = *(*int32)(unsafe.Add(a, uint32(afD)))
	*(*int32)(unsafe.Add(a, uint32(afC))) = afE + 4
	afF = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(afF)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = j2
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = fq
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = sC
	*(*int32)(unsafe.Add(a, uint32(bU)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(bU)+32)) = j3
	*(*int32)(unsafe.Add(a, uint32(bU)+36)) = j0
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = ei
	*(*int32)(unsafe.Add(a, uint32(bU)+44)) = j1
	afG = m.G2
	afH = m.G2
	afI = *(*int32)(unsafe.Add(a, uint32(afH)))
	*(*int32)(unsafe.Add(a, uint32(afG))) = afI + 48
	m.StepsLeft = b
	return 0
bu:
	P3 = m.G2
	P4 = m.G2
	P5 = *(*int32)(unsafe.Add(a, uint32(P4)))
	*(*int32)(unsafe.Add(a, uint32(P3))) = P5 - 4
	P6 = m.G2
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)))
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)))
	kk = P8
	goto bv
bw:
	Qa = m.G0
	tx = Qa - 16
	m.G0 = tx
	kl = base.B2i32(bI == 0)
	bV = -2
	bW = tx
	goto bx
by:
	if kl != 0 {
		bS = bV
		bT = bW
		goto j
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if Qc == 0 {
		bS = bV
		bT = bW
		goto j
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(bI)+36))
	if Qd == 0 {
		bS = bV
		bT = bW
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bI)+28))
	if bt == 0 {
		bS = bV
		bT = bW
		goto j
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if Qe != bI {
		bS = bV
		bT = bW
		goto j
	}
	km = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if 31 < uint32(km-16180) {
		bS = bV
		bT = bW
		goto j
	}
	ty = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if ty == 0 {
		bS = bV
		bT = bW
		goto j
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if tz == 0 {
		goto bR
	}
bS:
	tA = base.B2i32(km != 16191)
	if tA == 0 {
		goto bT
	}
	tC = km
bU:
	Qg = *(*int32)(unsafe.Add(a, uint32(bt)+60))
	tD = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	Qh = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	tF = Qh
	kn = tz
	tG = tC
	ko = bt
	tH = tA
	kp = tD
	tI = Qg
	kq = tE
	kr = ty
	ks = tE
	tJ = bt + 116
	kt = tD
	tK = bt + 1332
	tL = bt + 756
	tM = bt + 112
	tN = bt + 88
	tO = hy - 5
	tP = bt + 92
	tQ = bt + 114
	goto bz
bR:
	Qf = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if Qf != 0 {
		bS = bV
		bT = bW
		goto j
	}
	goto bS
bT:
	tB = 16192
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = tB
	tC = tB
	goto bU
bA:
	aX = bI
	aY = hy
	t = tF
	u = kn
	q = tG
	aZ = ko
	v = kp
	w = tI
	ao = kq
	ap = kr
	U = am
	aq = ks
	a0 = bV
	a1 = bW
	a2 = tJ
	a3 = kt
	a4 = tK
	a5 = tL
	a6 = tM
	a7 = kk
	a8 = tN
	a9 = tO
	ba = tP
	bb = tQ
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch F - 16180 {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	case 3:
		goto bY
	case 4:
		goto bZ
	case 5:
		rl = e
		bc = d
		fd = g
		rm = h
		goto R
	case 6:
		jB = e
		aN = d
		d9 = g
		jC = h
		goto S
	case 7:
		jL = e
		aO = d
		ed = g
		jM = h
		goto T
	case 8:
		cT = e
		dv = d
		fk = g
		ho = h
		goto U
	case 9:
		goto b0
	case 10:
		kZ = e
		k0 = d
		k1 = g
		k2 = h
		goto V
	case 11:
		k3 = e
		k4 = d
		k5 = g
		k6 = h
		goto W
	case 12:
		cX = e
		er = d
		fM = g
		fN = h
		goto X
	case 13:
		goto b1
	case 14:
		vq = e
		vr = d
		vs = g
		vt = h
		goto Y
	case 15:
		hG = e
		fQ = d
		et = g
		hH = h
		goto Z
	case 16:
		goto b2
	case 17:
		goto b3
	case 18:
		goto b4
	case 19:
		Ep = e
		Eq = d
		Er = g
		Es = h
		Et = n
		goto aa
	case 20:
		V = f
		cC = l
		eX = e
		gl = d
		W = c
		dQ = g
		gm = h
		cD = j
		dc = k
		cE = n
		bC = o
		cF = p
		cG = i
		dR = E
		cH = r
		dS = aL
		dT = B
		dU = A
		cI = s
		dV = at
		dW = bd
		dX = aP
		dY = be
		goto ab
	case 21:
		goto b5
	case 22:
		e5 = f
		gK = l
		gL = e
		jb = d
		bo = c
		gM = g
		jc = h
		gN = j
		gO = k
		gP = n
		gQ = o
		gR = p
		gS = i
		p3 = E
		gT = r
		p4 = aL
		p5 = B
		p6 = A
		gU = s
		p7 = at
		p8 = bd
		p9 = aP
		qa = be
		goto ac
	case 23:
		goto b6
	case 24:
		fa = f
		gY = l
		gZ = e
		g0 = d
		aM = c
		g1 = g
		g2 = h
		d4 = j
		fb = k
		g3 = n
		fc = o
		g4 = p
		g5 = i
		jf = E
		g6 = r
		jg = aL
		jh = B
		ji = A
		g7 = s
		jj = at
		jk = bd
		jl = aP
		jm = be
		goto ad
	case 25:
		goto b7
	case 26:
		goto b8
	case 27:
		goto b9
	case 28:
		MP = e
		MQ = d
		MR = g
		MS = h
		MT = o
		goto ae
	case 29:
		C = f
		J = l
		K = e
		L = d
		D = c
		N = -3
		G = g
		O = h
		H = j
		I = k
		P = o
		Q = p
		R = i
		S = r
		T = s
	case 30:
		PI = p
		PJ = i
		goto bM
	default:
		bS = p
		bT = i
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(C))) = L
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = O
	ac6 = *(*int32)(unsafe.Add(a, uint32(D)+44))
	bR = C
	jY = J
	sB = ac6
	bM = D
	fp = N
	fq = G
	dw = H
	sC = I
	ei = P
	jZ = Q
	j0 = R
	j1 = S
	MU = T
	goto bB
c:
	C = Y
	J = Z
	K = aa
	L = ab
	D = ac
	N = ag
	G = 0
	O = ad
	H = ae
	I = af
	P = ah
	Q = ai
	R = aj
	S = ak
	T = al
	goto b
ae:
	C = f
	J = l
	K = MP
	L = MQ
	D = c
	N = 1
	G = MR
	O = MS
	H = j
	I = k
	P = MT
	Q = p
	R = i
	S = r
	T = s
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16208
	MP = sx
	MQ = sy
	MR = sz
	MS = sA
	MT = eh
	goto ae
ca:
	MO = 0
	sx = MO
	sy = fm
	sz = fn
	sA = MO
	goto C
af:
	if sq == 0 {
		sx = bH
		sy = bL
		sz = cU
		sA = fl
		goto C
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if acZ == 0 {
		sx = bH
		sy = bL
		sz = cU
		sA = fl
		goto C
	}
	if 31 < uint32(bH) {
		goto cb
	}
	if cU == 0 {
		Y = f
		Z = l
		aa = bH
		ab = bL
		ac = c
		ad = fl
		ae = j
		af = k
		ag = n
		ah = eh
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	sr = bH + 8
	ME = 1
	MF = bL + ME
	MG = cU - ME
	ac0 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	ss = int32(int64(ac0<<(uint(bH)%32)) + int64(fl))
	if 23 < uint32(bH) {
		goto cc
	}
	if MG == 0 {
		goto cd
	}
	st = bH + 16
	MH = 2
	MI = bL + MH
	MJ = cU - MH
	ac1 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	su = int32(int64(ss) + int64(ac1<<(uint(sr)%32)))
	if 15 < uint32(bH) {
		goto ce
	}
	if MJ == 0 {
		goto cf
	}
	sv = bH + 24
	MK = 3
	ML = bL + MK
	MM = cU - MK
	ac2 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	sw = int32(int64(ac2<<(uint(st)%32)) + int64(su))
	if 7 < uint32(bH) {
		goto cg
	}
	if MM == 0 {
		goto ch
	}
	MN = 4
	ac3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	hp = bH | 32
	fm = bL + MN
	fn = cU - MN
	fo = int32(int64(sw) + int64(ac3<<(uint(sv)%32)))
t:
	if sq&4 == 0 {
		goto ag
	}
	ac4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fo == ac4 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16840647
	ac5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = hp
	u = fm
	q = ac5
	v = fn
	w = fo
	aq = eh
	e = t
	d = u
	F = q
	g = v
	h = w
	o = aq
	goto a
U:
	Mr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Mr&512 != 0 {
		goto ci
	}
	Mx = cT
	My = dv
	Mz = fk
	MA = ho
cj:
	sp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if sp != 0 {
		goto ck
	}
cl:
	MC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = MC
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = MC
	MD = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = MD
	t = Mx
	u = My
	q = MD
	v = Mz
	w = MA
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
T:
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if abp&16 != 0 {
		goto cm
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Mq == 0 {
		sk = aO
		sl = ed
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Mq)+36)) = 0
	sk = aO
	sl = ed
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16188
	cT = jL
	dv = sk
	fk = sl
	ho = jM
	goto U
S:
	ZU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if ZU&8 != 0 {
		goto cn
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Lj == 0 {
		rZ = aN
		r0 = d9
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Lj)+28)) = 0
	rZ = aN
	r0 = d9
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	jL = jB
	aO = rZ
	ed = r0
	jM = jC
	goto T
R:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if jo&1024 == 0 {
		Kh = bc
		Ki = fd
		goto aj
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(jp) < uint32(fd) {
		goto co
	}
	bG = fd
cp:
	if bG != 0 {
		goto cq
	}
	rE = bc
	Kg = jp
	rF = fd
cr:
	if Kg == 0 {
		Kh = rE
		Ki = rF
		goto aj
	}
	C = f
	J = l
	K = rl
	L = rE
	D = c
	N = n
	G = rF
	O = rm
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16185
	rl = Jb
	bc = Jc
	fd = Jd
	rm = Je
	goto R
al:
	Ja = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Ja != 0 {
		goto cs
	}
ct:
	Jb = I7
	Jc = I6
	Jd = I8
	Je = I9
	goto ak
D:
	C = f
	J = l
	K = rj
	L = ri
	D = c
	N = eJ
	G = 0
	O = rk
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16796110
	Yo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = ns
	u = nu
	q = Yo
	v = nt
	w = nv
	U = eJ
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
cv:
	Y = V
	Z = cC
	aa = eX + dQ<<3
	ab = gl + dQ
	ac = W
	ad = pB
	ae = cD
	af = dc
	ag = cE
	ah = bC
	ai = cF
	aj = cG
	ak = cH
	al = cI
	goto c
cw:
	Y = V
	Z = cC
	aa = e2 + e1<<3
	ab = e1 + gF
	ac = W
	ad = pJ
	ae = cD
	af = dc
	ag = cE
	ah = bC
	ai = cF
	aj = cG
	ak = cH
	al = cI
	goto c
cx:
	Y = pN
	Z = pO
	aa = e3 + e4<<3
	ab = e4 + gJ
	ac = cg
	ad = p0
	ae = pP
	af = pQ
	ag = pR
	ah = pS
	ai = pT
	aj = pU
	ak = pV
	al = pW
	goto c
cy:
	Y = e5
	Z = gK
	aa = gL + gM<<3
	ab = jb + gM
	ac = bo
	ad = qf
	ae = gN
	af = gO
	ag = gP
	ah = gQ
	ai = gR
	aj = gS
	ak = gT
	al = gU
	goto c
cz:
	Y = e5
	Z = gK
	aa = e7 + e6<<3
	ab = e6 + gV
	ac = bo
	ad = qn
	ae = gN
	af = gO
	ag = gP
	ah = gQ
	ai = gR
	aj = gS
	ak = gT
	al = gU
	goto c
cA:
	Y = qu
	Z = qv
	aa = e8 + e9<<3
	ab = e9 + gX
	ac = dh
	ad = qH
	ae = qw
	af = qx
	ag = qy
	ah = qz
	ai = qA
	aj = qB
	ak = qC
	al = qD
	goto c
cB:
	Y = f
	Z = l
	aa = f6 + f7<<3
	ab = ie + f7
	ac = c
	ad = na
	ae = j
	af = k
	ag = eJ
	ah = o
	ai = p
	aj = i
	ak = r
	al = s
	goto c
E:
	Yn = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	aX = qW
	aY = qX
	t = qY
	u = qZ
	q = Yn
	aZ = jn
	v = q0
	w = q1
	ao = q2
	ap = q3
	U = q4
	aq = q5
	a0 = q6
	a1 = q7
	a2 = q8
	a3 = q9
	a4 = ra
	a5 = rb
	a6 = rc
	a7 = rd
	a8 = re
	a9 = rf
	ba = rg
	bb = rh
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
cC:
	IH = fc - d4
	qK = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if uint32(IH) < uint32(qK) {
		goto cD
	}
	IL = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	qO = fb - qK
	IM = IL
	qP = IL
cE:
	if uint32(qP) < uint32(d4) {
		goto cF
	}
	d5 = d4
cG:
	*(*int32)(unsafe.Add(a, uint32(aM)+68)) = IM - d5
	IN = d5 & 7
	if IN == 0 {
		goto cH
	}
	qQ = qO
	IO = IN
	qR = fb
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(qQ))))
	*(*uint8)(unsafe.Add(a, uint32(qR))) = uint8(Yd)
	qS = 1
	IP = qR + qS
	IQ = qQ + qS
	IR = IO - qS
	if IR != 0 {
		qQ = IQ
		IO = IR
		qR = IP
		goto cI
	}
	IS = IQ
	IT = d5 & -8
	qT = IP
cJ:
	if 7 <= uint32(d5-1) {
		goto cK
	}
	qV = qT
cL:
	I4 = d4 - d5
	Ym = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	if Ym != 0 {
		qW = fa
		qX = gY
		qY = gZ
		qZ = g0
		jn = aM
		q0 = g1
		q1 = g2
		q2 = I4
		q3 = qV
		q4 = g3
		q5 = fc
		q6 = g4
		q7 = g5
		q8 = jf
		q9 = g6
		ra = jg
		rb = jh
		rc = ji
		rd = g7
		re = jj
		rf = jk
		rg = jl
		rh = jm
		goto E
	}
	I5 = 16200
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = I5
	aX = fa
	aY = gY
	t = gZ
	u = g0
	q = I5
	aZ = aM
	v = g1
	w = g2
	ao = I4
	ap = qV
	U = g3
	aq = fc
	a0 = g4
	a1 = g5
	a2 = jf
	a3 = g6
	a4 = jg
	a5 = jh
	a6 = ji
	a7 = g7
	a8 = jj
	a9 = jk
	ba = jl
	bb = jm
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
am:
	C = It
	J = Iu
	K = Iv
	L = Iw
	D = Ix
	N = IB
	G = Iy
	O = Iz
	H = 0
	I = IA
	P = IC
	Q = ID
	R = IE
	S = IF
	T = IG
	goto b
ad:
	if d4 != 0 {
		goto cC
	}
	It = fa
	Iu = gY
	Iv = gZ
	Iw = g0
	Ix = aM
	Iy = g1
	Iz = g2
	IA = fb
	IB = g3
	IC = fc
	ID = g4
	IE = g5
	IF = g6
	IG = g7
	goto am
an:
	if di != 0 {
		goto cM
	}
	Ip = e8
	Iq = gX
	Ir = e9
	Is = je
cN:
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = 16204
	fa = qu
	gY = qv
	gZ = Ip
	g0 = Iq
	aM = dh
	g1 = Ir
	g2 = Is
	d4 = qw
	fb = qx
	g3 = qy
	fc = qz
	g4 = qA
	g5 = qB
	jf = H9
	g6 = qC
	jg = Ia
	jh = Ib
	ji = Ic
	g7 = qD
	jj = Id
	jk = Ie
	jl = If
	jm = Ig
	goto ad
ac:
	qb = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	HC = -1
	XW = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	HD = int32(int64(HC<<(uint(XW)%32)) ^ int64(HC))
	HE = qb + HD&jc<<2
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(HE)+1)))
	if uint32(HF) <= uint32(gL) {
		goto cO
	}
	qc = gM
	qd = jb
	qe = gL
	qf = jc
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qc == 0 {
		goto cy
	}
	XX = int32(*(*uint8)(unsafe.Add(a, uint32(qd))))
	HG = 1
	HH = qd + HG
	HI = qc - HG
	qg = qe + 8
	qh = int32(int64(qf) + int64(XX<<(uint(qe)%32)))
	HJ = qb + HD&qh<<2
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(HJ)+1)))
	if uint32(qg) < uint32(HK) {
		qc = HI
		qd = HH
		qe = qg
		qf = qh
		goto cP
	}
	e6 = HI
	gV = HH
	gW = qh
	e7 = qg
	ch = HK
	qi = HJ
cQ:
	HL = int32(*(*uint16)(unsafe.Add(a, uint32(qi)+2)))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	if 16 <= uint32(qj) {
		goto cR
	}
	HM = 2
	HN = qb + HL<<(uint(HM)%32)
	HO = -1
	HP = int32(int64(HO<<(uint(qj+ch)%32)) ^ int64(HO))
	HQ = HN + int32(uint32(HP&gW)>>(uint(ch)%32))<<(uint(HM)%32)
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(HQ)+1)))
	if uint32(HR+ch) <= uint32(e7) {
		goto cS
	}
	qk = e7
	ql = gV
	qm = e6
	qn = gW
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qm == 0 {
		goto cz
	}
	XZ = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	HS = 1
	HT = ql + HS
	HU = qm - HS
	qo = qk + 8
	qp = int32(int64(qn) + int64(XZ<<(uint(qk)%32)))
	HV = HN + int32(uint32(HP&qp)>>(uint(ch)%32))<<2
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(HV)+1)))
	if uint32(qo) < uint32(HW+ch) {
		qk = qo
		ql = HT
		qm = HU
		qn = qp
		goto cT
	}
	HX = HT
	HY = qo
	HZ = HU
	H0 = qp
	H1 = HW
	qq = HV
cU:
	X0 = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	X1 = int32(*(*uint16)(unsafe.Add(a, uint32(qq)+2)))
	X2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
	qr = HX
	qs = X0
	qt = HZ
	H2 = int32(uint32(H0) >> (uint(ch) % 32))
	H3 = HY - ch
	jd = H1
	H4 = X1
	H5 = ch + X2
cV:
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41]))) = H5 + jd
	H6 = H3 - jd
	H7 = int32(uint32(H2) >> (uint(jd) % 32))
	if qs&64 != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 16203
	H8 = qs & 15
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = H8
	*(*int32)(unsafe.Add(a, uint32(bo)+72)) = H4 & 65535
	qu = e5
	qv = gK
	e8 = H6
	gX = qr
	dh = bo
	di = H8
	e9 = qt
	je = H7
	qw = gN
	qx = gO
	qy = gP
	qz = gQ
	qA = gR
	qB = gS
	H9 = p3
	qC = gT
	Ia = p4
	Ib = p5
	Ic = p6
	qD = gU
	Id = p7
	Ie = p8
	If = p9
	Ig = qa
	goto an
ao:
	if dg == 0 {
		goto cX
	}
	if uint32(dg) <= uint32(e3) {
		goto cY
	}
	pX = e3
	pY = gJ
	pZ = e4
	p0 = ja
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pZ == 0 {
		goto cx
	}
	Ho = 1
	Hp = pZ - Ho
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(pY))))
	Hq = int32(int64(p0) + int64(XT<<(uint(pX)%32)))
	Hr = pY + Ho
	p1 = pX + 8
	if uint32(p1) < uint32(dg) {
		pX = p1
		pY = Hr
		pZ = Hp
		p0 = Hq
		goto cZ
	}
	Hs = Hr
	Ht = p1
	Hu = Hp
	p2 = Hq
c0:
	XU = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41]))) = dg + XU
	XV = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	Hv = -1
	Hw = XV + p2&int32(int64(Hv<<(uint(dg)%32))^int64(Hv))
	*(*int32)(unsafe.Add(a, uint32(cg)+68)) = Hw
	Hx = Ht - dg
	Hy = Hs
	Hz = Hw
	HA = Hu
	HB = int32(uint32(p2) >> (uint(dg) % 32))
c1:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[42]))) = Hz
	e5 = pN
	gK = pO
	gL = Hx
	jb = Hy
	bo = cg
	gM = HA
	jc = HB
	gN = pP
	gO = pQ
	gP = pR
	gQ = pS
	gR = pT
	gS = pU
	p3 = Hg
	gT = pV
	p4 = Hh
	p5 = Hi
	p6 = Hj
	gU = pW
	p7 = Hk
	p8 = Hl
	p9 = Hm
	qa = Hn
	goto ac
ab:
	if uint32(dQ) < 6 {
		goto ap
	}
	if uint32(cD) < 258 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = eX
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = gm
	bD = *(*int32)(unsafe.Add(a, uint32(V)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	Eu = bP & 7
	iM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iN = iM + oQ
	Ev = iN - 257
	Ew = *(*int32)(unsafe.Add(a, uint32(V)))
	Wx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Ex = Ew + Wx - 5
	iO = -1
	Wy = *(*int32)(unsafe.Add(a, uint32(bD)+92))
	Wz = *(*int32)(unsafe.Add(a, uint32(bD)+88))
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	Ey = *(*int32)(unsafe.Add(a, uint32(bD)+44))
	Ez = bP + Ey
	EA = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	EB = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	WA = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	WB = *(*int32)(unsafe.Add(a, uint32(bD)+60))
	WC = *(*int32)(unsafe.Add(a, uint32(bD)+48))
	X = iM
	eY = WA
	gn = Ew
	oR = WB
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eY) <= 14 {
		goto c3
	}
	dd = gn
	oS = oR
	EC = eY
c4:
	ED = EB + oS&int32(int64(iO<<(uint(Wz)%32))^int64(iO))<<2
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(ED)+1)))
	gp = ED
	b3 = EC - EE
	cJ = int32(uint32(oS) >> (uint(EE) % 32))
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if oT == 0 {
		goto c6
	}
	iP = oT & 255
	if oT&16 != 0 {
		goto c7
	}
	if iP&64 == 0 {
		goto c8
	}
	if iP&32 != 0 {
		E2 = b3
		E3 = dd
		E4 = cJ
		E5 = 16191
		goto c9
	}
	o4 = b3
	o5 = dd
	o6 = cJ
	o7 = 16866930
aq:
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = o7
	E2 = o4
	E3 = o5
	E4 = o6
	E5 = 16209
c9:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = E5
	i4 = X
	i5 = E2
	pv = E3
	pw = E4
ar:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i4
	Gw = i5 & 7
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = Gw
	Gx = pv - int32(uint32(i5)>>3)
	*(*int32)(unsafe.Add(a, uint32(V))) = Gx
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = Ev - i4 + 257
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Ex - Gx + 5
	Gy = -1
	*(*int32)(unsafe.Add(a, uint32(bD)+60)) = pw & int32(int64(Gy<<(uint(Gw)%32))^int64(Gy))
	Gz = *(*int32)(unsafe.Add(a, uint32(W)+64))
	GA = *(*int32)(unsafe.Add(a, uint32(W)+60))
	GB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(V)))
	GD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	GE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	XK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if XK != 16191 {
		qW = V
		qX = cC
		qY = Gz
		qZ = GC
		jn = W
		q0 = GB
		q1 = GA
		q2 = GD
		q3 = GE
		q4 = cE
		q5 = bC
		q6 = cF
		q7 = cG
		q8 = dR
		q9 = cH
		ra = dS
		rb = dT
		rc = dU
		rd = cI
		re = dV
		rf = dW
		rg = dX
		rh = dY
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))) = -1
	XL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aX = V
	aY = cC
	t = Gz
	u = GC
	q = XL
	aZ = W
	v = GB
	w = GA
	ao = GD
	ap = GE
	U = cE
	aq = bC
	a0 = cF
	a1 = cG
	a2 = dR
	a3 = cH
	a4 = dS
	a5 = dT
	a6 = dU
	a7 = cI
	a8 = dV
	a9 = dW
	ba = dX
	bb = dY
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16200
	V = f
	cC = l
	eX = Ep
	gl = Eq
	W = c
	dQ = Er
	gm = Es
	cD = j
	dc = k
	cE = Et
	bC = o
	cF = p
	cG = i
	dR = E
	cH = r
	dS = aL
	dT = B
	dU = A
	cI = s
	dV = at
	dW = bd
	dX = aP
	dY = be
	goto ab
as:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+100))
	UN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m6 = cx + UN
	if uint32(m5) < uint32(m6) {
		goto da
	}
	eN = m1
	eO = m2
	eP = m3
	eQ = m4
db:
	UV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+628)))
	if UV == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	nE = 0
	eR = m.G0
	y = eR + -64
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ki
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ki
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = ki
	*(*int64)(unsafe.Add(a, uint32(y)+56)) = ki
	if cx != 0 {
		goto dd
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = Vc
de:
	bx = 0
	Vd = int32(*(*uint16)(unsafe.Add(a, uint32(y)+60)))
	if Vd != 0 {
		goto df
	}
	Ve = int32(*(*uint16)(unsafe.Add(a, uint32(y)+58)))
	if Ve != 0 {
		goto dg
	}
	Vf = int32(*(*uint16)(unsafe.Add(a, uint32(y)+56)))
	if Vf != 0 {
		goto dh
	}
	Vg = int32(*(*uint16)(unsafe.Add(a, uint32(y)+54)))
	if Vg != 0 {
		goto di
	}
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(y)+52)))
	if Vh != 0 {
		goto dj
	}
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(y)+50)))
	if Vi != 0 {
		goto dk
	}
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32(y)+48)))
	if Vj != 0 {
		goto dl
	}
	Vk = int32(*(*uint16)(unsafe.Add(a, uint32(y)+46)))
	if Vk != 0 {
		goto dm
	}
	Vl = int32(*(*uint16)(unsafe.Add(a, uint32(y)+44)))
	if Vl != 0 {
		goto dn
	}
	Vm = int32(*(*uint16)(unsafe.Add(a, uint32(y)+42)))
	if Vm != 0 {
		goto do
	}
	Vn = int32(*(*uint16)(unsafe.Add(a, uint32(y)+40)))
	if Vn != 0 {
		goto dp
	}
	Vo = int32(*(*uint16)(unsafe.Add(a, uint32(y)+38)))
	if Vo != 0 {
		goto dq
	}
	Vp = int32(*(*uint16)(unsafe.Add(a, uint32(y)+36)))
	if Vp != 0 {
		goto dr
	}
	Vq = int32(*(*uint16)(unsafe.Add(a, uint32(y)+34)))
	if Vq != 0 {
		goto ds
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(A)))
	By = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = nJ + By
	Bz = 320
	*(*uint16)(unsafe.Add(a, uint32(nJ))) = uint16(Bz)
	BA = 0
	*(*uint16)(unsafe.Add(a, uint32(nJ)+2)) = uint16(BA)
	nK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = nK + By
	*(*uint16)(unsafe.Add(a, uint32(nK)+2)) = uint16(BA)
	*(*uint16)(unsafe.Add(a, uint32(nK))) = uint16(Bz)
	CR = 1
dt:
	*(*int32)(unsafe.Add(a, uint32(at))) = CR
	as = 0
f:
	if as != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 6
	VJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = VJ
	VK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ge = E + VK<<1
	da = *(*int32)(unsafe.Add(a, uint32(c)+104))
	of = 0
	eU = m.G0
	z = eU + -64
	kj = 0
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = kj
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = kj
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = kj
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = kj
	if da != 0 {
		goto dv
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = V0
dw:
	bA = 0
	V1 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+60)))
	if V1 != 0 {
		goto dx
	}
	V2 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+58)))
	if V2 != 0 {
		goto dy
	}
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+56)))
	if V3 != 0 {
		goto dz
	}
	V4 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+54)))
	if V4 != 0 {
		goto dA
	}
	V5 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+52)))
	if V5 != 0 {
		goto dB
	}
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+50)))
	if V6 != 0 {
		goto dC
	}
	V7 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+48)))
	if V7 != 0 {
		goto dD
	}
	V8 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+46)))
	if V8 != 0 {
		goto dE
	}
	V9 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+44)))
	if V9 != 0 {
		goto dF
	}
	Wa = int32(*(*uint16)(unsafe.Add(a, uint32(z)+42)))
	if Wa != 0 {
		goto dG
	}
	Wb = int32(*(*uint16)(unsafe.Add(a, uint32(z)+40)))
	if Wb != 0 {
		goto dH
	}
	Wc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+38)))
	if Wc != 0 {
		goto dI
	}
	Wd = int32(*(*uint16)(unsafe.Add(a, uint32(z)+36)))
	if Wd != 0 {
		goto dJ
	}
	We = int32(*(*uint16)(unsafe.Add(a, uint32(z)+34)))
	if We != 0 {
		goto dK
	}
	ok = *(*int32)(unsafe.Add(a, uint32(A)))
	C5 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = ok + C5
	C6 = 320
	*(*uint16)(unsafe.Add(a, uint32(ok))) = uint16(C6)
	C7 = 0
	*(*uint16)(unsafe.Add(a, uint32(ok)+2)) = uint16(C7)
	ol = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ol + C5
	*(*uint16)(unsafe.Add(a, uint32(ol)+2)) = uint16(C7)
	*(*uint16)(unsafe.Add(a, uint32(ol))) = uint16(C6)
	Eo = 1
dL:
	*(*int32)(unsafe.Add(a, uint32(aP))) = Eo
	an = 0
d:
	if an != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		Ep = eN
		Eq = eO
		Er = eP
		Es = eQ
		Et = 0
		goto aa
	}
	C = f
	J = l
	K = eN
	L = eO
	D = c
	N = 0
	G = eP
	O = eQ
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
at:
	if uint32(dJ) <= 18 {
		goto dN
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	h1 = 0
	eG = m.G0
	x = eG + -64
	kh = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = kh
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = kh
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = kh
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = kh
	eH = E
	yU = h1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = eG + -32
	T2 = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	c3 = 1
	yV = h2 + T2<<(uint(c3)%32)
	T3 = int32(*(*uint16)(unsafe.Add(a, uint32(yV))))
	T4 = T3 + c3
	*(*uint16)(unsafe.Add(a, uint32(yV))) = uint16(T4)
	T5 = int32(*(*uint16)(unsafe.Add(a, uint32(eH+2))))
	yW = h2 + T5<<(uint(c3)%32)
	T6 = int32(*(*uint16)(unsafe.Add(a, uint32(yW))))
	T7 = T6 + c3
	*(*uint16)(unsafe.Add(a, uint32(yW))) = uint16(T7)
	yX = 4
	T8 = int32(*(*uint16)(unsafe.Add(a, uint32(eH+yX))))
	yY = h2 + T8<<(uint(c3)%32)
	T9 = int32(*(*uint16)(unsafe.Add(a, uint32(yY))))
	Ua = T9 + c3
	*(*uint16)(unsafe.Add(a, uint32(yY))) = uint16(Ua)
	Ub = int32(*(*uint16)(unsafe.Add(a, uint32(eH+6))))
	yZ = h2 + Ub<<(uint(c3)%32)
	Uc = int32(*(*uint16)(unsafe.Add(a, uint32(yZ))))
	Ud = Uc + c3
	*(*uint16)(unsafe.Add(a, uint32(yZ))) = uint16(Ud)
	mt = yU + yX
	if 16 != mt {
		eH = eH + 8
		yU = mt
		goto dP
	}
	mu = E + mt<<1
	y0 = 3
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ue = int32(*(*uint16)(unsafe.Add(a, uint32(mu))))
	mv = 1
	y1 = eG + -32 + Ue<<(uint(mv)%32)
	Uf = int32(*(*uint16)(unsafe.Add(a, uint32(y1))))
	Ug = Uf + mv
	*(*uint16)(unsafe.Add(a, uint32(y1))) = uint16(Ug)
	y2 = y0 - mv
	if y2 != 0 {
		mu = mu + 2
		y0 = y2
		goto dQ
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(at)))
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+62)))
	if y4 == 0 {
		goto dR
	}
	aS = 15
	bv = y4
i:
	if uint32(y3) < uint32(aS) {
		goto dS
	}
	mz = aS
dT:
	mA = eG + -32 | 2
	mB = 1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uv = int32(*(*uint16)(unsafe.Add(a, uint32(mA))))
	if Uv != 0 {
		h3 = mB
		goto dV
	}
	y8 = mB + 1
	if aS != y8 {
		mA = mA + 2
		mB = y8
		goto dU
	}
	h3 = aS
dV:
	if uint32(h3) < uint32(mz) {
		goto dW
	}
	y9 = h3
dX:
	f0 = aS
	mC = bv
	za = h3
	zb = 1
	c4 = y9
dY:
	bg = -1
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if 2 < uint32(h4) {
		ar = bg
		goto e
	}
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	zd = (4-h4<<1)&65534 - zc
	if zd < 0 {
		ar = bg
		goto e
	}
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	zf = zd<<1 - ze
	if zf < 0 {
		ar = bg
		goto e
	}
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	zh = zf<<1 - zg
	if zh < 0 {
		ar = bg
		goto e
	}
	zi = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	zj = zh<<1 - zi
	if zj < 0 {
		ar = bg
		goto e
	}
	zk = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	zl = zj<<1 - zk
	if zl < 0 {
		ar = bg
		goto e
	}
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	zn = zl<<1 - zm
	if zn < 0 {
		ar = bg
		goto e
	}
	zo = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	zp = zn<<1 - zo
	if zp < 0 {
		ar = bg
		goto e
	}
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	zr = zp<<1 - zq
	if zr < 0 {
		ar = bg
		goto e
	}
	zs = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	zt = zr<<1 - zs
	if zt < 0 {
		ar = bg
		goto e
	}
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	zv = zt<<1 - zu
	if zv < 0 {
		ar = bg
		goto e
	}
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	zx = zv<<1 - zw
	if zx < 0 {
		ar = bg
		goto e
	}
	zy = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	zz = zx<<1 - zy
	if zz < 0 {
		ar = bg
		goto e
	}
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	zB = zz<<1 - zA
	if zB < 0 {
		ar = bg
		goto e
	}
	zC = zB << 1
	if uint32(zC) < uint32(mC) {
		ar = bg
		goto e
	}
	if 1|zb != 0 {
		goto dZ
	}
	zD = 0
d0:
	if zD != 0 {
		ar = bg
		goto e
	}
	zE = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(zE)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(h4)
	zF = h4 + zc
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(zF)
	zG = zF + ze
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(zG)
	zH = zG + zg
	*(*uint16)(unsafe.Add(a, uint32(x)+10)) = uint16(zH)
	zI = zH + zi
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(zI)
	zJ = zI + zk
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(zJ)
	zK = zJ + zm
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(zK)
	zL = zK + zo
	*(*uint16)(unsafe.Add(a, uint32(x)+18)) = uint16(zL)
	zM = zL + zq
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(zM)
	zN = zM + zs
	*(*uint16)(unsafe.Add(a, uint32(x)+22)) = uint16(zN)
	zO = zN + zu
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(zO)
	zP = zO + zw
	*(*uint16)(unsafe.Add(a, uint32(x)+26)) = uint16(zP)
	zQ = zP + zy
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(zQ)
	Uw = zQ + zA
	*(*uint16)(unsafe.Add(a, uint32(x)+30)) = uint16(Uw)
	h5 = E
	h6 = zE
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(h5))))
	if zR != 0 {
		goto d2
	}
d3:
	zU = int32(*(*uint16)(unsafe.Add(a, uint32(h5+2))))
	if zU != 0 {
		goto d4
	}
d5:
	h8 = h6 + 2
	if 18 != h8 {
		h5 = h5 + 4
		h6 = h8
		goto d1
	}
	zX = int32(*(*uint16)(unsafe.Add(a, uint32(E+h8<<1))))
	if zX == 0 {
		goto d6
	}
	mE = 1
	zY = x + zX<<(uint(mE)%32)
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(zY))))
	UA = zZ + mE
	*(*uint16)(unsafe.Add(a, uint32(zY))) = uint16(UA)
	*(*uint16)(unsafe.Add(a, uint32(B+zZ<<(uint(mE)%32)))) = uint16(h8)
d6:
	h9 = 0
	switch h1 {
	case 0:
		f1 = 20
		mF = h9
		mG = B
		mH = B
		mI = h9
		goto au
	case 1:
		goto d7
	default:
	}
	f1 = 0
	mF = h9
	mG = 17884320
	mH = 17884384
	mI = 0
au:
	z0 = 1
	z1 = z0 << (uint(c4) % 32)
	UB = *(*int32)(unsafe.Add(a, uint32(A)))
	mJ = 0
	z2 = mJ
	z3 = za
	z4 = c4
	f2 = mJ
	z5 = mJ
	ia = UB
	mK = z1
	z6 = -1
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = int32(1) << (uint(z4) % 32)
	f3 = z2
	dK = z3
	ib = z5
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z7 = 1
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(B+ib<<(uint(z7)%32)))))
	if uint32(ic+z7) < uint32(f1) {
		mM = ic
		mN = 0
		goto aw
	}
	if uint32(ic) < uint32(f1) {
		goto d9
	}
	z8 = (ic - f1) << 1
	UC = int32(*(*uint16)(unsafe.Add(a, uint32(mG+z8))))
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(z8+mH))))
	mM = UC
	mN = UD
aw:
	mO = 2
	mP = dK - f2
	mQ = int32(-1) << (uint(mP) % 32)
	f4 = ia + (int32(uint32(f3)>>(uint(f2)%32))<<(uint(mO)%32) + int32(int64(mL)+int64(mQ))<<(uint(mO)%32))
	z9 = mL
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(mN)
	*(*uint16)(unsafe.Add(a, uint32(f4+2))) = uint16(mM)
	*(*uint8)(unsafe.Add(a, uint32(f4+1))) = uint8(mP)
	Aa = int32(int64(mQ) + int64(z9))
	if Aa != 0 {
		f4 = f4 + mQ<<(uint(mO)%32)
		z9 = Aa
		goto ea
	}
	Ab = 1
	eI = Ab << (uint(dK-Ab) % 32)
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eI&f3 != 0 {
		eI = int32(uint32(eI) >> 1)
		goto eb
	}
	mR = 1
	Ac = eG + -32 + dK<<(uint(mR)%32)
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(Ac))))
	Ad = UE - mR
	*(*uint16)(unsafe.Add(a, uint32(Ac))) = uint16(Ad)
	if eI != 0 {
		goto ec
	}
	dL = 0
ed:
	id = ib + 1
	if Ad&65535 == 0 {
		goto ee
	}
	cw = dK
ef:
	if uint32(cw) <= uint32(c4) {
		f3 = dL
		dK = cw
		ib = id
		goto av
	}
	mS = dL & (z1 - z0)
	if mS == z6 {
		f3 = dL
		dK = cw
		ib = id
		goto av
	}
	if f2 != 0 {
		goto eg
	}
	f5 = c4
eh:
	Af = cw - f5
	Ag = int32(1) << (uint(Af) % 32)
	if uint32(cw) < uint32(f0) {
		goto ei
	}
	Al = Ag
	mW = Af
ej:
	Am = 1
	mX = Al + mK
	if mF&base.B2i32(852 < uint32(mX)) != 0 {
		ar = Am
		goto e
	}
	if mI&base.B2i32(592 < uint32(mX)) != 0 {
		ar = Am
		goto e
	}
	An = *(*int32)(unsafe.Add(a, uint32(A)))
	mY = 2
	mZ = An + mS<<(uint(mY)%32)
	*(*uint8)(unsafe.Add(a, uint32(mZ)+1)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(mW)
	Ao = ia + mL<<(uint(mY)%32)
	UI = int32(uint32(Ao-An) >> (uint(mY) % 32))
	*(*uint16)(unsafe.Add(a, uint32(mZ)+2)) = uint16(UI)
	z2 = dL
	z3 = cw
	z4 = mW
	f2 = f5
	z5 = id
	ia = Ao
	mK = mX
	z6 = mS
	goto d8
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16207
	bH = yH
	bL = yI
	sq = yJ
	cU = yK
	fl = yL
	eh = yM
	goto af
ay:
	yG = 0
	yH = yG
	yI = ew
	yJ = mk
	yK = ex
	yL = yG
	yM = j
	goto ax
ek:
	yF = 16206
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = yF
	t = cX & -8
	u = er
	q = yF
	v = fM
	w = int32(uint32(fN) >> (uint(cX&7) % 32))
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
el:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16192
	qW = f
	qX = l
	qY = e
	qZ = d
	jn = c
	q0 = g
	q1 = h
	q2 = j
	q3 = k
	q4 = n
	q5 = o
	q6 = p
	q7 = i
	q8 = E
	q9 = r
	ra = aL
	rb = B
	rc = A
	rd = s
	re = at
	rf = bd
	rg = aP
	rh = be
	goto E
b8:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hM == 0 {
		goto em
	}
	if 31 < uint32(e) {
		goto en
	}
	if g == 0 {
		Y = f
		Z = l
		aa = e
		ab = d
		ac = c
		ad = h
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	lu = e + 8
	vS = 1
	vT = d + vS
	vU = g - vS
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lv = int32(int64(RC<<(uint(e)%32)) + int64(h))
	if 23 < uint32(e) {
		goto eo
	}
	if vU == 0 {
		goto ep
	}
	lw = e + 16
	vV = 2
	vW = d + vV
	vX = g - vV
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lx = int32(int64(lv) + int64(RD<<(uint(lu)%32)))
	if 15 < uint32(e) {
		goto eq
	}
	if vX == 0 {
		goto er
	}
	ly = e + 24
	vY = 3
	vZ = d + vY
	v0 = g - vY
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	lz = int32(int64(RE<<(uint(lw)%32)) + int64(lx))
	if 7 < uint32(e) {
		goto es
	}
	if v0 == 0 {
		goto et
	}
	v1 = 4
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	fS = e | 32
	ew = d + v1
	ex = g - v1
	cY = int32(int64(lz) + int64(RF<<(uint(ly)%32)))
u:
	au = o - j
	RG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = au + RG
	RH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + RH
	lA = hM & 4
	if lA == 0 {
		mk = hM
		ml = lA
		goto az
	}
	if j == o {
		mk = hM
		ml = lA
		goto az
	}
	aQ = k - au
	lB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	RI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if RI != 0 {
		goto eu
	}
	eA = lB & 65535
	eB = int32(uint32(lB) >> 16)
	w1 = 1
	if au == w1 {
		goto ev
	}
	if aQ != 0 {
		goto ew
	}
	yB = w1
ex:
	mi = yB
aA:
	mj = mi
ey:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = mj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = mj
	yC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mk = yC
	ml = yC & 4
az:
	if ml == 0 {
		goto ay
	}
	TT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	yD = 16711935
	TU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if TU != 0 {
		goto ez
	}
	yE = base.I32_rotr(cY, int32(24))&yD | base.I32_rotr(cY&yD, int32(8))
eA:
	if TT == yE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16840670
	TV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = fS
	u = ew
	q = TV
	v = ex
	w = cY
	aq = j
	e = t
	d = u
	F = q
	g = v
	h = w
	o = aq
	goto a
b7:
	if j == 0 {
		It = f
		Iu = l
		Iv = e
		Iw = d
		Ix = c
		Iy = g
		Iz = h
		IA = k
		IB = n
		IC = o
		ID = p
		IE = i
		IF = r
		IG = s
		goto am
	}
	RB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(RB)
	vQ = 16200
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vQ
	vR = 1
	q = vQ
	ao = j - vR
	ap = k + vR
	F = q
	j = ao
	k = ap
	goto a
aB:
	ev = vF
	fR = vG
	vJ = ln
	lp = ln<<1 + 17881968
	hK = vH
	hL = vI
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 < uint32(ev) {
		goto eC
	}
	if hK == 0 {
		Y = f
		Z = l
		aa = ev
		ab = fR
		ac = c
		ad = hL
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	vK = 1
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	lq = fR + vK
	lr = hK - vK
	ls = int32(int64(hL) + int64(Ry<<(uint(ev)%32)))
	vL = ev | 8
eD:
	vM = 1
	lt = vJ + vM
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = lt
	Rz = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	RA = ls & 7
	*(*uint16)(unsafe.Add(a, uint32(E+Rz<<(uint(vM)%32)))) = uint16(RA)
	vN = 3
	vO = vL - vN
	vP = int32(uint32(ls) >> (uint(vN) % 32))
	if lt != lo {
		ev = vO
		fR = lq
		vJ = lt
		lp = lp + 2
		hK = lr
		hL = vP
		goto eB
	}
	mm = vO
	mn = lq
	dJ = lo
	mo = lr
	mp = vP
	goto at
b3:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	vE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(vE) <= uint32(lm) {
		mm = e
		mn = d
		dJ = lm
		mo = g
		mp = h
		goto at
	}
	vF = e
	vG = d
	ln = lm
	vH = g
	vI = h
	lo = vE
	goto aB
F:
	vw = 31
	vx = eu & vw
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = vx + 257
	vy = int32(uint32(eu)>>5) & vw
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = vy + 1
	vz = int32(uint32(eu)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = vz
	vA = 14
	vB = ll - vA
	vC = int32(uint32(eu) >> (uint(vA) % 32))
	if base.B2i32(uint32(vy) < 30)&base.B2i32(uint32(vx) <= 29) == 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16197
	vD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = vD
	vF = vB
	vG = hI
	ln = vD
	vH = hJ
	vI = vC
	lo = vz
	goto aB
eF:
	if tT == 0 {
		goto eG
	}
	vv = 2
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ll = e | 16
	hI = d + vv
	hJ = g - vv
	eu = int32(int64(kv) + int64(Rw<<(uint(ku)%32)))
	goto F
Z:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if lj != 0 {
		goto eH
	}
	vu = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vu
	t = hG
	u = fQ
	q = vu
	v = et
	w = hH
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16195
	hG = vq
	fQ = vr
	et = vs
	hH = vt
	goto Z
b1:
	lc = int32(uint32(h) >> (uint(e&7) % 32))
	es = e & -8
	if 31 < uint32(e) {
		dD = d
		dE = g
		dF = lc
		fP = es
		goto v
	}
	if g == 0 {
		goto eI
	}
	ld = es + 8
	vf = 1
	vg = d + vf
	vh = g - vf
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	le = int32(int64(Rp<<(uint(es)%32)) + int64(lc))
	if 23 < uint32(e) {
		goto eJ
	}
	if vh == 0 {
		goto eK
	}
	lf = es + 16
	vi = 2
	vj = d + vi
	vk = g - vi
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lg = int32(int64(le) + int64(Rq<<(uint(ld)%32)))
	if 15 < uint32(e) {
		goto eL
	}
	if vk == 0 {
		goto eM
	}
	lh = es + 24
	vl = 3
	vm = d + vl
	vn = g - vl
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	li = int32(int64(lg) + int64(Rr<<(uint(lf)%32)))
	if 7 < uint32(e) {
		goto eN
	}
	if vn == 0 {
		goto eO
	}
	vo = 4
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	dD = d + vo
	dE = g - vo
	dF = int32(int64(li) + int64(Rs<<(uint(lh)%32)))
	fP = 32
v:
	vp = dF & 65535
	if vp != int32(uint32(dF^-1)>>16) {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = vp
	hF = 0
	if l != 6 {
		vq = hF
		vr = dD
		vs = dE
		vt = hF
		goto Y
	}
	C = f
	J = l
	K = hF
	L = dD
	D = c
	N = n
	G = dE
	O = hF
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
X:
	Rm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Rm != 0 {
		goto ek
	}
	if 2 < uint32(cX) {
		goto eQ
	}
	if fM == 0 {
		Y = f
		Z = l
		aa = cX
		ab = er
		ac = c
		ad = fN
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	vc = 1
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	k7 = er + vc
	k8 = fM - vc
	fO = int32(int64(fN) + int64(Rn<<(uint(cX)%32)))
	k9 = cX | 8
eR:
	la = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fO & la
	switch int32(uint32(fO)>>(uint(la)%32))&3 - la {
	case 0:
		goto eS
	case 1:
		goto eT
	case 2:
		goto eU
	default:
		lb = 16193
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lb
eV:
	ve = 3
	Ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = k9 - ve
	u = k7
	q = Ro
	v = k8
	w = int32(uint32(fO) >> (uint(ve) % 32))
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
W:
	if 2 <= uint32(bd) {
		cX = k3
		er = k4
		fM = k5
		fN = k6
		goto X
	}
	C = f
	J = l
	K = k3
	L = k4
	D = c
	N = n
	G = k5
	O = k6
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
V:
	Rl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Rl == 0 {
		goto eW
	}
	vb = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = vb
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16191
	k3 = kZ
	k4 = k0
	k5 = k1
	k6 = k2
	goto W
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16190
	u8 = 16711935
	u9 = base.I32_rotr(eq, int32(24))&u8 | base.I32_rotr(eq&u8, int32(8))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u9
	va = 0
	kZ = va
	k0 = fK
	k1 = fL
	k2 = va
	goto V
eX:
	uY = e + 8
	if tW == 0 {
		goto eY
	}
	uZ = 2
	u0 = d + uZ
	u1 = g - uZ
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	kX = int32(int64(kw) + int64(Ri<<(uint(uY)%32)))
	if 15 < uint32(e) {
		goto eZ
	}
	u2 = e + 16
	if u1 == 0 {
		goto e0
	}
	u3 = 3
	u4 = d + u3
	u5 = g - u3
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	kY = int32(int64(kX) + int64(Rj<<(uint(u2)%32)))
	if 7 < uint32(e) {
		goto e1
	}
	u6 = e + 24
	if u5 == 0 {
		goto e2
	}
	u7 = 4
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	fK = d + u7
	fL = g - u7
	eq = int32(int64(kY) + int64(Rk<<(uint(u6)%32)))
	goto q
G:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fJ
	uT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uT != 0 {
		goto e3
	}
e4:
	uU = 0
	if kU&512 == uU {
		goto aD
	}
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Rc&4 == 0 {
		goto aD
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(fJ)
	Rd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kW = i + 12
	if kW == 0 {
		goto e5
	}
	uV = Rd ^ -1
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	Rf = *(*int32)(unsafe.Add(a, uint32((Re^uV)&255<<2)+uint32(_consts[43])))
	uW = Rf ^ int32(uint32(uV)>>8)
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+1)))
	Rh = *(*int32)(unsafe.Add(a, uint32((Rg^uW)&255<<2)+uint32(_consts[43])))
	uX = Rh ^ int32(uint32(uW)>>8) ^ -1
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uX
aD:
	Jb = uU
	Jc = kT
	Jd = kV
	Je = 0
	goto ak
aE:
	if hE == 0 {
		goto e7
	}
	uO = 1
	uP = ep + uO
	uQ = hE - uO
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	kS = int32(int64(Ra<<(uint(fI)%32)) + int64(kQ))
	if 7 < uint32(fI) {
		goto e8
	}
	uR = fI + 8
	if uQ == 0 {
		goto e9
	}
	uS = 2
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+1)))
	kT = ep + uS
	kU = kR
	kV = hE - uS
	fJ = int32(int64(kS) + int64(Rb<<(uint(uR)%32)))
	goto G
bZ:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if kP&1024 == 0 {
		goto fa
	}
	if 15 < uint32(e) {
		kT = d
		kU = kP
		kV = g
		fJ = h
		goto G
	}
	fI = e
	ep = d
	kQ = h
	kR = kP
	hE = g
	goto aE
H:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kN != 0 {
		goto fb
	}
fc:
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if Q3&2 == 0 {
		goto aF
	}
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Q4&4 == 0 {
		goto aF
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(fH)
	Q5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kO = i + 12
	if kO == 0 {
		goto fd
	}
	uK = Q5 ^ -1
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	Q7 = *(*int32)(unsafe.Add(a, uint32((Q6^uK)&255<<2)+uint32(_consts[43])))
	uL = Q7 ^ int32(uint32(uK)>>8)
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+1)))
	Q9 = *(*int32)(unsafe.Add(a, uint32((Q8^uL)&255<<2)+uint32(_consts[43])))
	uM = Q9 ^ int32(uint32(uL)>>8) ^ -1
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uM
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16184
	hD = 0
	uN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uN&1024 != 0 {
		fI = hD
		ep = hB
		kQ = hD
		kR = uN
		hE = hC
		goto aE
	}
	I6 = hB
	I7 = hD
	I8 = hC
	I9 = hD
	goto al
aG:
	if hA == 0 {
		Y = f
		Z = l
		aa = fG
		ab = eo
		ac = c
		ad = kL
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	uF = 1
	uG = eo + uF
	uH = hA - uF
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	kM = int32(int64(kL) + int64(Q1<<(uint(fG)%32)))
	if 7 < uint32(fG) {
		goto ff
	}
	uI = fG + 8
	if uH == 0 {
		goto fg
	}
	uJ = 2
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+1)))
	hB = eo + uJ
	hC = hA - uJ
	fH = int32(int64(kM) + int64(Q2<<(uint(uI)%32)))
	goto H
bY:
	if 15 < uint32(e) {
		hB = d
		hC = g
		fH = h
		goto H
	}
	fG = e
	eo = d
	hA = g
	kL = h
	goto aG
r:
	uy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uy != 0 {
		goto fh
	}
fi:
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if QQ&2 == 0 {
		goto aH
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if QR&4 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = en
	QS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fF = i + 12
	if fF == 0 {
		goto fj
	}
	uz = QS ^ -1
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	QU = *(*int32)(unsafe.Add(a, uint32((QT^uz)&255<<2)+uint32(_consts[43])))
	uA = QU ^ int32(uint32(uz)>>8)
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+1)))
	QW = *(*int32)(unsafe.Add(a, uint32((QV^uA)&255<<2)+uint32(_consts[43])))
	uB = QW ^ int32(uint32(uA)>>8)
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+2)))
	QY = *(*int32)(unsafe.Add(a, uint32((QX^uB)&255<<2)+uint32(_consts[43])))
	uC = QY ^ int32(uint32(uB)>>8)
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+3)))
	Q0 = *(*int32)(unsafe.Add(a, uint32((QZ^uC)&255<<2)+uint32(_consts[43])))
	uD = Q0 ^ int32(uint32(uC)>>8) ^ -1
fk:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uD
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16183
	uE = 0
	fG = uE
	eo = fD
	hA = fE
	kL = uE
	goto aG
aI:
	if em == 0 {
		Y = f
		Z = l
		aa = cs
		ab = b0
		ac = c
		ad = kH
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	ul = 1
	um = b0 + ul
	un = em - ul
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	kI = int32(int64(kH) + int64(QM<<(uint(cs)%32)))
	if 23 < uint32(cs) {
		goto fl
	}
	uo = cs + 8
	if un == 0 {
		goto fm
	}
	up = 2
	uq = b0 + up
	ur = em - up
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	kJ = int32(int64(kI) + int64(QN<<(uint(uo)%32)))
	if 15 < uint32(cs) {
		goto fn
	}
	us = cs + 16
	if ur == 0 {
		goto fo
	}
	ut = 3
	uu = b0 + ut
	uv = em - ut
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
	kK = int32(int64(kJ) + int64(QO<<(uint(us)%32)))
	if 7 < uint32(cs) {
		goto fp
	}
	uw = cs + 24
	if uv == 0 {
		goto fq
	}
	ux = 4
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+3)))
	fD = b0 + ux
	fE = em - ux
	en = int32(int64(kK) + int64(QP<<(uint(uw)%32)))
	goto r
bX:
	if 31 < uint32(e) {
		fD = d
		fE = g
		en = h
		goto r
	}
	cs = e
	b0 = d
	em = g
	kH = h
	goto aI
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ
	if bZ&255 != 8 {
		goto fr
	}
	if bZ&57344 != 0 {
		goto fs
	}
	uf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uf != 0 {
		goto ft
	}
fu:
	if bZ&512 == 0 {
		goto aJ
	}
	QF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if QF&4 == 0 {
		goto aJ
	}
	ug = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(ug)
	QG = int32(uint32(bZ) >> (uint(ug) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(QG)
	QH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kG = i + 12
	if kG == 0 {
		goto fv
	}
	uh = QH ^ -1
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	QJ = *(*int32)(unsafe.Add(a, uint32((QI^uh)&255<<2)+uint32(_consts[43])))
	ui = QJ ^ int32(uint32(uh)>>8)
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+1)))
	QL = *(*int32)(unsafe.Add(a, uint32((QK^ui)&255<<2)+uint32(_consts[43])))
	uj = QL ^ int32(uint32(ui)>>8) ^ -1
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uj
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16182
	uk = 0
	cs = uk
	b0 = fB
	em = fC
	kH = uk
	goto aI
fx:
	if tZ == 0 {
		goto fy
	}
	ue = 2
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	hz = e | 16
	fB = d + ue
	fC = g - ue
	bZ = int32(int64(ky) + int64(QC<<(uint(kx)%32)))
	goto I
bV:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kz == 0 {
		goto el
	}
	if 16 <= uint32(e) {
		fA = e
		dB = d
		dC = g
		bY = h
		goto aK
	}
	if g == 0 {
		Y = f
		Z = l
		aa = e
		ab = d
		ac = c
		ad = h
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	kA = e + 8
	t0 = 1
	t1 = d + t0
	t2 = g - t0
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kB = int32(int64(Qq<<(uint(e)%32)) + int64(h))
	if 7 < uint32(e) {
		goto fz
	}
	if t2 == 0 {
		goto fA
	}
	t3 = 2
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fA = e | 16
	dB = d + t3
	dC = g - t3
	bY = int32(int64(kB) + int64(Qr<<(uint(kA)%32)))
aK:
	if kz&2 == 0 {
		goto aL
	}
	if bY != 35615 {
		goto aL
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Qs == 0 {
		goto fB
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Qt = 35615
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(Qt)
	kC = i + 12
	if kC == 0 {
		goto fD
	}
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	Qv = *(*int32)(unsafe.Add(a, uint32((Qu^-1)&255<<2)+uint32(_consts[43])))
	t4 = Qv ^ 16777215
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+1)))
	Qx = *(*int32)(unsafe.Add(a, uint32((Qw^t4)&255<<2)+uint32(_consts[43])))
	t5 = Qx ^ int32(uint32(t4)>>8) ^ -1
fE:
	t6 = 16181
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t6
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t5
	t = 0
	u = dB
	q = t6
	v = dC
	w = 0
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
bW:
	if 16 <= uint32(e) {
		hz = e
		fB = d
		fC = g
		bZ = h
		goto I
	}
	if g == 0 {
		Y = f
		Z = l
		aa = e
		ab = d
		ac = c
		ad = h
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	kx = e + 8
	tX = 1
	tY = d + tX
	tZ = g - tX
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ky = int32(int64(Qp<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 7 {
		goto fx
	}
	hz = kx
	fB = tY
	fC = tZ
	bZ = ky
	goto I
b0:
	if 32 <= uint32(e) {
		fK = d
		fL = g
		eq = h
		goto q
	}
	if g == 0 {
		Y = f
		Z = l
		aa = e
		ab = d
		ac = c
		ad = h
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	tU = 1
	tV = d + tU
	tW = g - tU
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kw = int32(int64(h) + int64(Qo<<(uint(e)%32)))
	if uint32(e) <= 23 {
		goto eX
	}
	fK = tV
	fL = tW
	eq = kw
	goto q
b2:
	if 14 <= uint32(e) {
		ll = e
		hI = d
		hJ = g
		eu = h
		goto F
	}
	if g == 0 {
		Y = f
		Z = l
		aa = e
		ab = d
		ac = c
		ad = h
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	ku = e + 8
	tR = 1
	tS = d + tR
	tT = g - tR
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kv = int32(int64(Qn<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 5 {
		goto eF
	}
	ll = ku
	hI = tS
	hJ = tT
	eu = kv
	goto F
b9:
	Qm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = e
	bL = d
	sq = Qm
	cU = g
	fl = h
	eh = o
	goto af
b4:
	Ql = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m1 = e
	m2 = d
	m3 = g
	m4 = h
	m5 = Ql
	eJ = n
	goto as
b5:
	Qk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	pN = f
	pO = l
	e3 = e
	gJ = d
	cg = c
	dg = Qk
	e4 = g
	ja = h
	pP = j
	pQ = k
	pR = n
	pS = o
	pT = p
	pU = i
	Hg = E
	pV = r
	Hh = aL
	Hi = B
	Hj = A
	pW = s
	Hk = at
	Hl = bd
	Hm = aP
	Hn = be
	goto ao
b6:
	Qj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	qu = f
	qv = l
	e8 = e
	gX = d
	dh = c
	di = Qj
	e9 = g
	je = h
	qw = j
	qx = k
	qy = n
	qz = o
	qA = p
	qB = i
	H9 = E
	qC = r
	Ia = aL
	Ib = B
	Ic = A
	qD = s
	Id = at
	Ie = bd
	If = aP
	Ig = be
	goto an
fz:
	fA = kA
	dB = t1
	dC = t2
	bY = kB
	goto aK
fA:
	C = f
	J = l
	K = kA
	L = t1
	D = c
	N = n
	G = 0
	O = kB
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
aL:
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if t7 != 0 {
		goto fF
	}
fG:
	if kz&1 != 0 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16840604
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = fA
	u = dB
	q = Qz
	v = dC
	w = bY
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
fB:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 15
	goto fC
fD:
	t5 = 0
	goto fE
fF:
	*(*int32)(unsafe.Add(a, uint32(t7)+48)) = -1
	goto fG
fJ:
	if bY&15 != 8 {
		goto fK
	}
	t9 = int32(uint32(bY) >> 4)
	kD = t9 & 15
	kE = kD + 8
	ua = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ua != 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kE
	ub = kE
fM:
	if base.B2i32(uint32(kD) <= 7)&base.B2i32(uint32(kE) <= uint32(ub)) == 0 {
		goto fN
	}
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(256) << (uint(kD) % 32)
	ud = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ud
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ud
	if bY&8192 != 0 {
		goto fO
	}
	kF = 16191
fP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = kF
	t = uc
	u = dB
	q = kF
	v = dC
	w = 0
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
fH:
	t8 = 8
	Qy = base.I32_rem_u_s(bY<<(uint(t8)%32)&65280+int32(uint32(bY)>>(uint(t8)%32)), int32(31))
	if Qy == 0 {
		goto fJ
	}
	goto fI
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16872765
	QA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = fA
	u = dB
	q = QA
	v = dC
	w = bY
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
fL:
	ub = ua
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16849042
	QB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = fA - 4
	u = dB
	q = QB
	v = dC
	w = t9
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
fO:
	kF = 16189
	goto fP
fy:
	C = f
	J = l
	K = kx
	L = tY
	D = c
	N = n
	G = 0
	O = ky
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16872765
	QD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = hz
	u = fB
	q = QD
	v = fC
	w = bZ
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
fs:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16793354
	QE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = hz
	u = fB
	q = QE
	v = fC
	w = bZ
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
ft:
	*(*int32)(unsafe.Add(a, uint32(uf))) = int32(uint32(bZ)>>8) & 1
	goto fu
fv:
	uj = 0
	goto fw
fl:
	fD = um
	fE = un
	en = kI
	goto r
fm:
	C = f
	J = l
	K = uo
	L = um
	D = c
	N = n
	G = 0
	O = kI
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
fn:
	fD = uq
	fE = ur
	en = kJ
	goto r
fo:
	C = f
	J = l
	K = us
	L = uq
	D = c
	N = n
	G = 0
	O = kJ
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
fp:
	fD = uu
	fE = uv
	en = kK
	goto r
fq:
	Y = f
	Z = l
	aa = uw
	ab = uu
	ac = c
	ad = kK
	ae = j
	af = k
	ag = n
	ah = o
	ai = p
	aj = i
	ak = r
	al = s
	goto c
fh:
	*(*int32)(unsafe.Add(a, uint32(uy)+4)) = en
	goto fi
fj:
	uD = 0
	goto fk
ff:
	hB = uG
	hC = uH
	fH = kM
	goto H
fg:
	Y = f
	Z = l
	aa = uI
	ab = uG
	ac = c
	ad = kM
	ae = j
	af = k
	ag = n
	ah = o
	ai = p
	aj = i
	ak = r
	al = s
	goto c
fb:
	*(*int32)(unsafe.Add(a, uint32(kN)+12)) = int32(uint32(fH) >> 8)
	*(*int32)(unsafe.Add(a, uint32(kN)+8)) = fH & 255
	goto fc
fd:
	uM = 0
	goto fe
fa:
	I6 = d
	I7 = e
	I8 = g
	I9 = h
	goto al
e7:
	C = f
	J = l
	K = fI
	L = ep
	D = c
	N = n
	G = 0
	O = kQ
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
e8:
	kT = uP
	kU = kR
	kV = uQ
	fJ = kS
	goto G
e9:
	Y = f
	Z = l
	aa = uR
	ab = uP
	ac = c
	ad = kS
	ae = j
	af = k
	ag = n
	ah = o
	ai = p
	aj = i
	ak = r
	al = s
	goto c
e3:
	*(*int32)(unsafe.Add(a, uint32(uT)+20)) = fJ
	goto e4
e5:
	uX = 0
	goto e6
eY:
	C = f
	J = l
	K = uY
	L = tV
	D = c
	N = n
	G = 0
	O = kw
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eZ:
	fK = u0
	fL = u1
	eq = kX
	goto q
e0:
	C = f
	J = l
	K = u2
	L = u0
	D = c
	N = n
	G = 0
	O = kX
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
e1:
	fK = u4
	fL = u5
	eq = kY
	goto q
e2:
	Y = f
	Z = l
	aa = u6
	ab = u4
	ac = c
	ad = kY
	ae = j
	af = k
	ag = n
	ah = o
	ai = p
	aj = i
	ak = r
	al = s
	goto c
eW:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k1
	*(*int32)(unsafe.Add(a, uint32(f))) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kZ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k2
	bS = 2
	bT = i
	goto j
eQ:
	k7 = er
	k8 = fM
	fO = fN
	k9 = cX
	goto eR
eU:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16857879
	lb = 16209
	goto aC
eT:
	lb = 16196
	goto aC
eS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 17882016
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 17884064
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		goto eV
	}
	vd = 3
	C = f
	J = l
	K = k9 - vd
	L = k7
	D = c
	N = n
	G = k8
	O = int32(uint32(fO) >> (uint(vd) % 32))
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eI:
	C = f
	J = l
	K = es
	L = d
	D = c
	N = n
	G = 0
	O = lc
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eJ:
	dD = vg
	dE = vh
	dF = le
	fP = ld
	goto v
eK:
	C = f
	J = l
	K = ld
	L = vg
	D = c
	N = n
	G = 0
	O = le
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eL:
	dD = vj
	dE = vk
	dF = lg
	fP = lf
	goto v
eM:
	C = f
	J = l
	K = lf
	L = vj
	D = c
	N = n
	G = 0
	O = lg
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eN:
	dD = vm
	dE = vn
	dF = li
	fP = lh
	goto v
eO:
	C = f
	J = l
	K = lh
	L = vm
	D = c
	N = n
	G = 0
	O = li
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16802484
	Rt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = fP
	u = dD
	q = Rt
	v = dE
	w = dF
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
eH:
	if uint32(lj) < uint32(et) {
		goto fQ
	}
	lk = et
fR:
	if uint32(lk) < uint32(j) {
		goto fS
	}
	ct = j
fT:
	if ct == 0 {
		goto fU
	}
	if ct != 0 {
		goto fV
	}
fW:
	Ru = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Ru - ct
	Rv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = hG
	u = fQ + ct
	q = Rv
	v = et - ct
	w = hH
	ao = j - ct
	ap = ct + k
	e = t
	d = u
	F = q
	g = v
	h = w
	j = ao
	k = ap
	goto a
fQ:
	lk = lj
	goto fR
fS:
	ct = lk
	goto fT
fU:
	C = f
	J = l
	K = hG
	L = fQ
	D = c
	N = n
	G = et
	O = hH
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
fV:
	base.MemoryCopy(m, k, fQ, ct)
	goto fW
eG:
	C = f
	J = l
	K = ku
	L = tS
	D = c
	N = n
	G = 0
	O = kv
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16802003
	Rx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = vB
	u = hI
	q = Rx
	v = hJ
	w = vC
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
eC:
	lq = fR
	lr = hK
	ls = hL
	vL = ev
	goto eD
em:
	yH = e
	yI = d
	yJ = 0
	yK = g
	yL = h
	yM = o
	goto ax
en:
	fS = e
	ew = d
	ex = g
	cY = h
	goto u
eo:
	fS = lu
	ew = vT
	ex = vU
	cY = lv
	goto u
ep:
	C = f
	J = l
	K = lu
	L = vT
	D = c
	N = n
	G = 0
	O = lv
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eq:
	fS = lw
	ew = vW
	ex = vX
	cY = lx
	goto u
er:
	C = f
	J = l
	K = lw
	L = vW
	D = c
	N = n
	G = 0
	O = lx
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
es:
	fS = ly
	ew = vZ
	ex = v0
	cY = lz
	goto u
et:
	C = f
	J = l
	K = ly
	L = vZ
	D = c
	N = n
	G = 0
	O = lz
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
eu:
	cu = 0
	if aQ == cu {
		goto fX
	}
	hN = lB ^ -1
	if 23 <= uint32(au) {
		goto fY
	}
	lH = hN
	lI = aQ
	hT = au
fZ:
	if 8 <= uint32(hT) {
		goto f0
	}
	hU = lH
	c0 = lI
	c1 = hT
f1:
	if c1 == 0 {
		c2 = hU
		goto k
	}
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	SW = *(*int32)(unsafe.Add(a, uint32((SV^hU)&255<<2)+uint32(_consts[43])))
	lL = SW ^ int32(uint32(hU)>>8)
	if c1 == 1 {
		c2 = lL
		goto k
	}
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	wZ = 2
	SY = *(*int32)(unsafe.Add(a, uint32((SX^lL)&255<<(uint(wZ)%32))+uint32(_consts[43])))
	lM = SY ^ int32(uint32(lL)>>8)
	if c1 == wZ {
		c2 = lM
		goto k
	}
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
	S0 = *(*int32)(unsafe.Add(a, uint32((SZ^lM)&255<<2)+uint32(_consts[43])))
	lN = S0 ^ int32(uint32(lM)>>8)
	if c1 == 3 {
		c2 = lN
		goto k
	}
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+3)))
	S2 = *(*int32)(unsafe.Add(a, uint32((S1^lN)&255<<2)+uint32(_consts[43])))
	lO = S2 ^ int32(uint32(lN)>>8)
	if c1 == 4 {
		c2 = lO
		goto k
	}
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+4)))
	S4 = *(*int32)(unsafe.Add(a, uint32((S3^lO)&255<<2)+uint32(_consts[43])))
	lP = S4 ^ int32(uint32(lO)>>8)
	if c1 == 5 {
		c2 = lP
		goto k
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	S6 = *(*int32)(unsafe.Add(a, uint32((S5^lP)&255<<2)+uint32(_consts[43])))
	lQ = S6 ^ int32(uint32(lP)>>8)
	if c1 == 6 {
		c2 = lQ
		goto k
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	S8 = *(*int32)(unsafe.Add(a, uint32((S7^lQ)&255<<2)+uint32(_consts[43])))
	c2 = S8 ^ int32(uint32(lQ)>>8)
k:
	w0 = c2 ^ -1
f2:
	mj = w0
	goto ey
fX:
	w0 = 0
	goto f2
fY:
	if aQ&3 == 0 {
		ey = hN
		dG = aQ
		ez = au
		goto w
	}
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	RK = *(*int32)(unsafe.Add(a, uint32((RJ^hN)&255<<2)+uint32(_consts[43])))
	lC = RK ^ int32(uint32(hN)>>8)
	v2 = 1
	v3 = aQ + v2
	v4 = au - v2
	if v4 == 0 {
		goto aM
	}
	if v3&3 == 0 {
		goto aM
	}
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	lD = 2
	RM = *(*int32)(unsafe.Add(a, uint32((RL^lC)&255<<(uint(lD)%32))+uint32(_consts[43])))
	lE = RM ^ int32(uint32(lC)>>8)
	v5 = aQ + lD
	v6 = au - lD
	if v6 == 0 {
		goto aN
	}
	if v5&3 == 0 {
		goto aN
	}
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	RO = *(*int32)(unsafe.Add(a, uint32((RN^lE)&255<<2)+uint32(_consts[43])))
	lF = RO ^ int32(uint32(lE)>>8)
	v7 = 3
	v8 = aQ + v7
	v9 = au - v7
	if v9 == 0 {
		goto aO
	}
	if v8&3 == 0 {
		goto aO
	}
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+3)))
	RQ = *(*int32)(unsafe.Add(a, uint32((RP^lF)&255<<2)+uint32(_consts[43])))
	wa = 4
	ey = RQ ^ int32(uint32(lF)>>8)
	dG = aQ + wa
	ez = au - wa
w:
	lG = base.I32_div_u_s(ez, int32(20))
	wb = lG - 1
	if wb == 0 {
		goto f3
	}
	wc = ey
	dH = dG
	wd = cu
	we = cu
	wf = cu
	wg = cu
	wh = wb
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RR = *(*int32)(unsafe.Add(a, uint32(dH)))
	hO = RR ^ wc
	fT = 22
	bk = 1020
	RS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hO)>>(uint(fT)%32))&bk)+uint32(_consts[44])))
	fU = 14
	RT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hO)>>(uint(fU)%32))&bk)+uint32(_consts[45])))
	fV = 6
	RU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hO)>>(uint(fV)%32))&bk)+uint32(_consts[46])))
	fW = 255
	fX = 2
	RV = *(*int32)(unsafe.Add(a, uint32(hO&fW<<(uint(fX)%32))+uint32(_consts[47])))
	wi = RS ^ (RT ^ (RU ^ RV))
	RW = *(*int32)(unsafe.Add(a, uint32(dH+16)))
	hP = RW ^ wg
	RX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hP)>>(uint(fT)%32))&bk)+uint32(_consts[44])))
	RY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hP)>>(uint(fU)%32))&bk)+uint32(_consts[45])))
	RZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hP)>>(uint(fV)%32))&bk)+uint32(_consts[46])))
	R0 = *(*int32)(unsafe.Add(a, uint32(hP&fW<<(uint(fX)%32))+uint32(_consts[47])))
	wj = RX ^ (RY ^ (RZ ^ R0))
	R1 = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	hQ = R1 ^ wf
	R2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hQ)>>(uint(fT)%32))&bk)+uint32(_consts[44])))
	R3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hQ)>>(uint(fU)%32))&bk)+uint32(_consts[45])))
	R4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hQ)>>(uint(fV)%32))&bk)+uint32(_consts[46])))
	R5 = *(*int32)(unsafe.Add(a, uint32(hQ&fW<<(uint(fX)%32))+uint32(_consts[47])))
	wk = R2 ^ (R3 ^ (R4 ^ R5))
	R6 = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	hR = R6 ^ wd
	R7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hR)>>(uint(fT)%32))&bk)+uint32(_consts[44])))
	R8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hR)>>(uint(fU)%32))&bk)+uint32(_consts[45])))
	R9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hR)>>(uint(fV)%32))&bk)+uint32(_consts[46])))
	Sa = *(*int32)(unsafe.Add(a, uint32(hR&fW<<(uint(fX)%32))+uint32(_consts[47])))
	wl = R7 ^ (R8 ^ (R9 ^ Sa))
	Sb = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	hS = Sb ^ we
	Sc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hS)>>(uint(fT)%32))&bk)+uint32(_consts[44])))
	Sd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hS)>>(uint(fU)%32))&bk)+uint32(_consts[45])))
	Se = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hS)>>(uint(fV)%32))&bk)+uint32(_consts[46])))
	Sf = *(*int32)(unsafe.Add(a, uint32(hS&fW<<(uint(fX)%32))+uint32(_consts[47])))
	wm = Sc ^ (Sd ^ (Se ^ Sf))
	wn = wh - 1
	if wn != 0 {
		wc = wi
		dH = dH + 20
		wd = wl
		we = wm
		wf = wk
		wg = wj
		wh = wn
		goto f4
	}
	wo = 20
	wp = wi
	dI = dG + lG*wo - wo
	wq = wl
	wr = wm
	ws = wk
	wt = wj
f5:
	Sg = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	Sh = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Si = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	Sj = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	Sk = *(*int32)(unsafe.Add(a, uint32(dI)))
	wu = Sk ^ wp
	av = 8
	aw = 255
	ax = 2
	Sl = *(*int32)(unsafe.Add(a, uint32(wu&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wv = int32(uint32(wu)>>(uint(av)%32)) ^ Sl
	Sm = *(*int32)(unsafe.Add(a, uint32(wv&aw<<(uint(ax)%32))+uint32(_consts[43])))
	ww = int32(uint32(wv)>>(uint(av)%32)) ^ Sm
	Sn = *(*int32)(unsafe.Add(a, uint32(ww&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wx = int32(uint32(ww)>>(uint(av)%32)) ^ Sn
	So = *(*int32)(unsafe.Add(a, uint32(wx&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wy = Sj ^ (So ^ wr) ^ int32(uint32(wx)>>(uint(av)%32))
	Sp = *(*int32)(unsafe.Add(a, uint32(wy&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wz = int32(uint32(wy)>>(uint(av)%32)) ^ Sp
	Sq = *(*int32)(unsafe.Add(a, uint32(wz&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wA = int32(uint32(wz)>>(uint(av)%32)) ^ Sq
	Sr = *(*int32)(unsafe.Add(a, uint32(wA&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wB = int32(uint32(wA)>>(uint(av)%32)) ^ Sr
	Ss = *(*int32)(unsafe.Add(a, uint32(wB&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wC = Si ^ (Ss ^ wq) ^ int32(uint32(wB)>>(uint(av)%32))
	St = *(*int32)(unsafe.Add(a, uint32(wC&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wD = int32(uint32(wC)>>(uint(av)%32)) ^ St
	Su = *(*int32)(unsafe.Add(a, uint32(wD&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wE = int32(uint32(wD)>>(uint(av)%32)) ^ Su
	Sv = *(*int32)(unsafe.Add(a, uint32(wE&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wF = int32(uint32(wE)>>(uint(av)%32)) ^ Sv
	Sw = *(*int32)(unsafe.Add(a, uint32(wF&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wG = Sh ^ (Sw ^ ws) ^ int32(uint32(wF)>>(uint(av)%32))
	Sx = *(*int32)(unsafe.Add(a, uint32(wG&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wH = int32(uint32(wG)>>(uint(av)%32)) ^ Sx
	Sy = *(*int32)(unsafe.Add(a, uint32(wH&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wI = int32(uint32(wH)>>(uint(av)%32)) ^ Sy
	Sz = *(*int32)(unsafe.Add(a, uint32(wI&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wJ = int32(uint32(wI)>>(uint(av)%32)) ^ Sz
	SA = *(*int32)(unsafe.Add(a, uint32(wJ&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wK = Sg ^ (SA ^ wt) ^ int32(uint32(wJ)>>(uint(av)%32))
	SB = *(*int32)(unsafe.Add(a, uint32(wK&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wL = int32(uint32(wK)>>(uint(av)%32)) ^ SB
	SC = *(*int32)(unsafe.Add(a, uint32(wL&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wM = int32(uint32(wL)>>(uint(av)%32)) ^ SC
	SD = *(*int32)(unsafe.Add(a, uint32(wM&aw<<(uint(ax)%32))+uint32(_consts[43])))
	wN = int32(uint32(wM)>>(uint(av)%32)) ^ SD
	SE = *(*int32)(unsafe.Add(a, uint32(wN&aw<<(uint(ax)%32))+uint32(_consts[43])))
	lH = int32(uint32(wN)>>(uint(av)%32)) ^ SE
	lI = dI + 20
	hT = ez + lG*-20
	goto fZ
aM:
	ey = lC
	dG = v3
	ez = v4
	goto w
aN:
	ey = lE
	dG = v5
	ez = v6
	goto w
aO:
	ey = lF
	dG = v8
	ez = v9
	goto w
f3:
	wp = ey
	dI = dG
	wq = cu
	wr = cu
	ws = cu
	wt = cu
	goto f5
f0:
	lJ = lH
	b1 = lI
	wO = hT
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	cZ = 255
	cv = 2
	SG = *(*int32)(unsafe.Add(a, uint32((SF^lJ)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	b2 = 8
	wP = SG ^ int32(uint32(lJ)>>(uint(b2)%32))
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(b1+1))))
	SI = *(*int32)(unsafe.Add(a, uint32((SH^wP)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wQ = int32(uint32(wP)>>(uint(b2)%32)) ^ SI
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(b1+cv))))
	SK = *(*int32)(unsafe.Add(a, uint32((SJ^wQ)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wR = int32(uint32(wQ)>>(uint(b2)%32)) ^ SK
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(b1+3))))
	SM = *(*int32)(unsafe.Add(a, uint32((SL^wR)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wS = int32(uint32(wR)>>(uint(b2)%32)) ^ SM
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(b1+4))))
	SO = *(*int32)(unsafe.Add(a, uint32((SN^wS)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wT = int32(uint32(wS)>>(uint(b2)%32)) ^ SO
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(b1+5))))
	SQ = *(*int32)(unsafe.Add(a, uint32((SP^wT)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wU = int32(uint32(wT)>>(uint(b2)%32)) ^ SQ
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(b1+6))))
	SS = *(*int32)(unsafe.Add(a, uint32((SR^wU)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wV = int32(uint32(wU)>>(uint(b2)%32)) ^ SS
	wW = 7
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(b1+wW))))
	SU = *(*int32)(unsafe.Add(a, uint32((ST^wV)&cZ<<(uint(cv)%32))+uint32(_consts[43])))
	wX = int32(uint32(wV)>>(uint(b2)%32)) ^ SU
	wY = b1 + b2
	lK = wO - b2
	if uint32(wW) < uint32(lK) {
		lJ = wX
		b1 = wY
		wO = lK
		goto f6
	}
	hU = wX
	c0 = wY
	c1 = lK
	goto f1
ev:
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	lR = eA + S9
	if 65520 < uint32(lR) {
		goto f7
	}
	lS = lR
f8:
	w2 = lS + eB
	w3 = w2 << 16
	if 65520 < uint32(w2) {
		goto f9
	}
	w4 = w3
ga:
	mi = w4 | lS
	goto aA
f7:
	lS = lR - 65521
	goto f8
f9:
	w4 = w3 + 983040
	goto ga
ew:
	if 16 <= uint32(au) {
		goto gb
	}
	if au == 0 {
		fZ = eA
		l9 = eB
		goto aP
	}
	xT = au & 3
	if xT == 0 {
		goto gc
	}
	xU = au
	l3 = aQ
	xV = eA
	xW = eB
	xX = xT
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = 1
	xY = l3 + l4
	xZ = xU - l4
	TG = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l5 = xV + TG
	x0 = l5 + xW
	x1 = xX - l4
	if x1 != 0 {
		xU = xZ
		l3 = xY
		xV = l5
		xW = x0
		xX = x1
		goto gd
	}
	x2 = xZ
	x3 = xY
	l6 = l5
	l7 = x0
ge:
	if uint32(au) < 4 {
		fZ = l6
		l9 = l7
		goto aP
	}
	x4 = x2
	eD = x3
	x5 = l6
	x6 = l7
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TH = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	x7 = x5 + TH
	TI = int32(*(*uint8)(unsafe.Add(a, uint32(eD+1))))
	x8 = x7 + TI
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(eD+2))))
	x9 = x8 + TJ
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(eD+3))))
	l8 = x9 + TK
	ya = l8 + (x9 + (x8 + (x6 + x7)))
	yb = 4
	yc = x4 - yb
	if yc != 0 {
		x4 = yc
		eD = eD + yb
		x5 = l8
		x6 = ya
		goto gf
	}
	fZ = l8
	l9 = ya
aP:
	yd = 65521
	TL = base.I32_rem_u_s(l9, yd)
	if 65520 < uint32(fZ) {
		goto gg
	}
	ye = fZ
gh:
	mi = TL<<16 | ye
	goto aA
aQ:
	yB = yA<<16 | yz
	goto ex
J:
	yy = 65521
	TR = base.I32_rem_u_s(mh, yy)
	TS = base.I32_rem_u_s(mg, yy)
	yz = TS
	yA = TR
	goto aQ
aR:
	if uint32(fY) < 4 {
		mg = md
		mh = me
		goto J
	}
	yp = yn
	eE = yo
	yq = md
	yr = me
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	ys = yq + TN
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(eE+1))))
	yt = ys + TO
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(eE+2))))
	yu = yt + TP
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(eE+3))))
	mf = yu + TQ
	yv = mf + (yu + (yt + (yr + ys)))
	yw = 4
	yx = yp - yw
	if yx != 0 {
		yp = yx
		eE = eE + yw
		yq = mf
		yr = yv
		goto gi
	}
	mg = mf
	mh = yv
	goto J
gj:
	yf = fY
	ma = lY
	yg = lZ
	yh = l2
	yi = xS
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = 1
	yj = ma + mb
	yk = yf - mb
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	mc = yg + TM
	yl = mc + yh
	ym = yi - mb
	if ym != 0 {
		yf = yk
		ma = yj
		yg = mc
		yh = yl
		yi = ym
		goto gk
	}
	yn = yk
	yo = yj
	md = mc
	me = yl
	goto aR
gb:
	if 5552 <= uint32(au) {
		goto gl
	}
	xt = aQ
	xu = au
	xv = eA
	xw = eB
gm:
	aR = xt
	xx = xu
	xy = xv
	xz = xw
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	xA = xy + Tq
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	xB = xA + Tr
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(aR+2))))
	xC = xB + Ts
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(aR+3))))
	xD = xC + Tt
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(aR+4))))
	xE = xD + Tu
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	xF = xE + Tv
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	xG = xF + Tw
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(aR+7))))
	xH = xG + Tx
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(aR+8))))
	xI = xH + Ty
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(aR+9))))
	xJ = xI + Tz
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(aR+10))))
	xK = xJ + TA
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(aR+11))))
	xL = xK + TB
	TC = int32(*(*uint8)(unsafe.Add(a, uint32(aR+12))))
	xM = xL + TC
	TD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+13))))
	xN = xM + TD
	TE = int32(*(*uint8)(unsafe.Add(a, uint32(aR+14))))
	xO = xN + TE
	xP = 15
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(aR+xP))))
	hX = xO + TF
	lX = xA + xz + xB + xC + xD + xE + xF + xG + xH + xI + xJ + xK + xL + xM + xN + xO + hX
	xQ = 16
	xR = aR + xQ
	hY = xx - xQ
	if uint32(xP) < uint32(hY) {
		aR = xR
		xx = hY
		xy = hX
		xz = lX
		goto gn
	}
	if hY == 0 {
		mg = hX
		mh = lX
		goto J
	}
	lY = xR
	fY = hY
	lZ = hX
	l2 = lX
gp:
	xS = fY & 3
	if xS != 0 {
		goto gj
	}
	yn = fY
	yo = lY
	md = lZ
	me = l2
	goto aR
gl:
	lT = aQ
	w5 = au
	w6 = eA
	w7 = eB
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w8 = w6
	w9 = w7
	lU = 0
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = lT + lU
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	xa = w8 + Ta
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(bf+1))))
	xb = xa + Tb
	Tc = int32(*(*uint8)(unsafe.Add(a, uint32(bf+2))))
	xc = xb + Tc
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(bf+3))))
	xd = xc + Td
	Te = int32(*(*uint8)(unsafe.Add(a, uint32(bf+4))))
	xe = xd + Te
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(bf+5))))
	xf = xe + Tf
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+6))))
	xg = xf + Tg
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(bf+7))))
	xh = xg + Th
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(bf+8))))
	xi = xh + Ti
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(bf+9))))
	xj = xi + Tj
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(bf+10))))
	xk = xj + Tk
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(bf+11))))
	xl = xk + Tl
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(bf+12))))
	xm = xl + Tm
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(bf+13))))
	xn = xm + Tn
	To = int32(*(*uint8)(unsafe.Add(a, uint32(bf+14))))
	xo = xn + To
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(bf+15))))
	lV = xo + Tp
	xp = xa + w9 + xb + xc + xd + xe + xf + xg + xh + xi + xj + xk + xl + xm + xn + xo + lV
	xq = lU + 16
	if xq != 5552 {
		w8 = lV
		w9 = xp
		lU = xq
		goto gr
	}
	xr = 65521
	hV = base.I32_rem_u_s(xp, xr)
	hW = base.I32_rem_u_s(lV, xr)
	xs = 5552
	lW = lT + xs
	eC = w5 - xs
	if 5551 < uint32(eC) {
		lT = lW
		w5 = eC
		w6 = hW
		w7 = hV
		goto gq
	}
	if eC == 0 {
		yz = hW
		yA = hV
		goto aQ
	}
	if uint32(eC) < 16 {
		lY = lW
		fY = eC
		lZ = hW
		l2 = hV
		goto gp
	}
	xt = lW
	xu = eC
	xv = hW
	xw = hV
	goto gm
gc:
	x2 = au
	x3 = aQ
	l6 = eA
	l7 = eB
	goto ge
gg:
	ye = fZ - yd
	goto gh
ez:
	yE = cY
	goto eA
dN:
	yN = 3
	yO = dJ & yN
	if yO != yN {
		goto gs
	}
	ms = dJ
gt:
	if uint32(dJ) <= 15 {
		goto gu
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 19
	goto dO
gs:
	mq = dJ<<1 + 17881968
	yP = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TW = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	yQ = 1
	TX = 0
	*(*uint16)(unsafe.Add(a, uint32(E+TW<<(uint(yQ)%32)))) = uint16(TX)
	mr = yP + yQ
	if yO^mr != 3 {
		mq = mq + 2
		yP = mr
		goto gw
	}
	ms = dJ + mr
	goto gt
gu:
	eF = ms<<1 + 17881968
	yR = ms - 19
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TY = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	hZ = 1
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(E+TY<<(uint(hZ)%32)))) = uint16(h0)
	TZ = int32(*(*uint16)(unsafe.Add(a, uint32(eF+2))))
	*(*uint16)(unsafe.Add(a, uint32(E+TZ<<(uint(hZ)%32)))) = uint16(h0)
	yS = 4
	T0 = int32(*(*uint16)(unsafe.Add(a, uint32(eF+yS))))
	*(*uint16)(unsafe.Add(a, uint32(E+T0<<(uint(hZ)%32)))) = uint16(h0)
	T1 = int32(*(*uint16)(unsafe.Add(a, uint32(eF+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+T1<<(uint(hZ)%32)))) = uint16(h0)
	yT = yR + yS
	if yT != 0 {
		eF = eF + 8
		yR = yT
		goto gx
	}
	goto gv
gy:
	if ar != 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16198
	Aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Aq
	m1 = mm
	m2 = mn
	m3 = mo
	m4 = mp
	m5 = h1
	eJ = Aq
	goto as
e:
	goto gy
aS:
	*(*int32)(unsafe.Add(a, uint32(at))) = Ap
	ar = 0
	goto e
dR:
	bu = 0
	Uh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	if Uh != 0 {
		goto gA
	}
	Ui = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	if Ui != 0 {
		goto gB
	}
	Uj = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	if Uj != 0 {
		goto gC
	}
	Uk = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	if Uk != 0 {
		goto gD
	}
	Ul = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	if Ul != 0 {
		goto gE
	}
	Um = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	if Um != 0 {
		goto gF
	}
	Un = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	if Un != 0 {
		goto gG
	}
	Uo = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	if Uo != 0 {
		goto gH
	}
	Up = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	if Up != 0 {
		goto gI
	}
	Uq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	if Uq != 0 {
		goto gJ
	}
	Ur = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	if Ur != 0 {
		goto gK
	}
	Us = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	if Us != 0 {
		goto gL
	}
	Ut = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	if Ut != 0 {
		goto gM
	}
	Uu = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if Uu != 0 {
		goto gN
	}
	mx = *(*int32)(unsafe.Add(a, uint32(A)))
	y5 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = mx + y5
	y6 = 320
	*(*uint16)(unsafe.Add(a, uint32(mx))) = uint16(y6)
	y7 = 0
	*(*uint16)(unsafe.Add(a, uint32(mx)+2)) = uint16(y7)
	my = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = my + y5
	*(*uint16)(unsafe.Add(a, uint32(my)+2)) = uint16(y7)
	*(*uint16)(unsafe.Add(a, uint32(my))) = uint16(y6)
	Ap = 1
	goto aS
gA:
	aS = 14
	bv = bu
	goto i
gB:
	aS = 13
	bv = bu
	goto i
gC:
	aS = 12
	bv = bu
	goto i
gD:
	aS = 11
	bv = bu
	goto i
gE:
	aS = 10
	bv = bu
	goto i
gF:
	aS = 9
	bv = bu
	goto i
gG:
	aS = 8
	bv = bu
	goto i
gH:
	aS = 7
	bv = bu
	goto i
gI:
	aS = 6
	bv = bu
	goto i
gJ:
	aS = 5
	bv = bu
	goto i
gK:
	aS = 4
	bv = bu
	goto i
gL:
	aS = 3
	bv = bu
	goto i
gM:
	aS = 2
	bv = bu
	goto i
gN:
	mw = 1
	f0 = mw
	mC = bu
	za = mw
	zb = h1
	c4 = mw
	goto dY
dS:
	mz = y3
	goto dT
dW:
	y9 = mz
	goto dX
dZ:
	zD = base.B2i32(zC != mC)
	goto d0
d2:
	mD = 1
	zS = x + zR<<(uint(mD)%32)
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(zS))))
	Ux = zT + mD
	*(*uint16)(unsafe.Add(a, uint32(zS))) = uint16(Ux)
	*(*uint16)(unsafe.Add(a, uint32(B+zT<<(uint(mD)%32)))) = uint16(h6)
	goto d3
d4:
	h7 = 1
	zV = x + zU<<(uint(h7)%32)
	zW = int32(*(*uint16)(unsafe.Add(a, uint32(zV))))
	Uy = zW + h7
	*(*uint16)(unsafe.Add(a, uint32(zV))) = uint16(Uy)
	Uz = h6 + h7
	*(*uint16)(unsafe.Add(a, uint32(B+zW<<(uint(h7)%32)))) = uint16(Uz)
	goto d5
d7:
	if 9 < uint32(c4) {
		ar = 1
		goto e
	}
	f1 = 257
	mF = 1
	mG = 17884192
	mH = 17884256
	mI = h9
	goto au
gO:
	if dL != 0 {
		goto gP
	}
gQ:
	UL = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = UL + mK<<2
	Ap = c4
	goto aS
d9:
	mM = 0
	mN = 96
	goto aw
ec:
	dL = (eI-mR)&f3 + eI
	goto ed
ee:
	if f0 == dK {
		goto gO
	}
	Ae = 1
	UF = int32(*(*uint16)(unsafe.Add(a, uint32(B+id<<(uint(Ae)%32)))))
	UG = int32(*(*uint16)(unsafe.Add(a, uint32(E+UF<<(uint(Ae)%32)))))
	cw = UG
	goto ef
eg:
	f5 = f2
	goto eh
ei:
	mT = cw
	Ah = Ag
	mU = eG + -32 + cw<<1
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UH = int32(*(*uint16)(unsafe.Add(a, uint32(mU))))
	Ai = Ah - UH
	if 0 < Ai {
		goto gS
	}
	mV = mT - f5
gT:
	Al = int32(1) << (uint(mV) % 32)
	mW = mV
	goto ej
gS:
	Aj = 1
	Ak = mT + Aj
	if uint32(Ak) < uint32(f0) {
		mT = Ak
		Ah = Ai << (uint(Aj) % 32)
		mU = mU + 2
		goto gR
	}
	mV = f0 - f5
	goto gT
gP:
	m0 = ia + dL<<2
	UJ = 0
	*(*uint16)(unsafe.Add(a, uint32(m0)+2)) = uint16(UJ)
	*(*uint8)(unsafe.Add(a, uint32(m0)+1)) = uint8(mP)
	UK = 64
	*(*uint8)(unsafe.Add(a, uint32(m0))) = uint8(UK)
	goto gQ
gz:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16793329
	UM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = mm
	u = mn
	q = UM
	v = mo
	w = mp
	U = ar
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
da:
	Ar = -1
	UO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	As = int32(int64(Ar<<(uint(UO)%32)) ^ int64(Ar))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	f6 = m1
	ie = m2
	f7 = m3
	ig = m4
	cy = m5
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	At = ig & As
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(m7+At<<2)+1)))
	if uint32(Au) <= uint32(f6) {
		goto gV
	}
	m8 = f7
	m9 = ie
	na = ig
	nb = f6
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if m8 == 0 {
		goto cB
	}
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	Av = 1
	Aw = m9 + Av
	Ax = m8 - Av
	nc = nb + 8
	nd = int32(int64(na) + int64(UP<<(uint(nb)%32)))
	Ay = As & nd
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(m7+Ay<<2)+1)))
	if uint32(nc) < uint32(Az) {
		m8 = Ax
		m9 = Aw
		na = nd
		nb = nc
		goto gW
	}
	c5 = Ax
	c6 = Aw
	bX = nc
	c7 = nd
	bO = Az
	AA = Ay
gX:
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(m7+AA<<2)+2)))
	if uint32(ne) <= 15 {
		goto gY
	}
	switch ne - 16 {
	case 0:
		goto gZ
	case 1:
		goto g0
	default:
	}
	AX = bO + 7
	if uint32(bX) < uint32(AX) {
		goto g1
	}
	A2 = c5
	A3 = c6
	A4 = bX
	A5 = c7
g2:
	A6 = 7
	A7 = int32(uint32(A5) >> (uint(bO) % 32))
	A8 = A4 - bO - A6
	A9 = A2
	Ba = A3
	Bb = int32(uint32(A7) >> (uint(A6) % 32))
	Bc = A7&127 + 11
g3:
	ns = A8
	nt = A9
	nu = Ba
	nv = Bb
	eK = Bc
	eL = 0
g4:
	if uint32(m6) < uint32(eK+cy) {
		goto cu
	}
	nw = eK & 3
	if nw == 0 {
		goto g5
	}
	Bd = nw
	nx = E + cy<<1
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(nx))) = uint16(eL)
	Be = Bd - 1
	if Be != 0 {
		Bd = Be
		nx = nx + 2
		goto g6
	}
	Bf = eK & 252
	in = nw + cy
g7:
	if 4 <= uint32(eK) {
		goto g8
	}
	ny = in
g9:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ny
	nz = ns
	nA = nt
	nB = nu
	nC = nv
	nD = ny
ha:
	if uint32(nD) < uint32(m6) {
		f6 = nz
		ie = nB
		f7 = nA
		ig = nC
		cy = nD
		goto gU
	}
	eN = nz
	eO = nB
	eP = nA
	eQ = nC
	goto db
gV:
	c5 = f7
	c6 = ie
	bX = f6
	c7 = ig
	bO = Au
	AA = At
	goto gX
gY:
	AB = 1
	AC = cy + AB
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = AC
	*(*uint16)(unsafe.Add(a, uint32(E+cy<<(uint(AB)%32)))) = uint16(ne)
	nz = bX - bO
	nA = c5
	nB = c6
	nC = int32(uint32(c7) >> (uint(bO) % 32))
	nD = AC
	goto ha
g0:
	AN = bO + 3
	if uint32(bX) < uint32(AN) {
		goto hb
	}
	AS = c5
	AT = c6
	AU = bX
	AV = c7
hc:
	no = 3
	AW = int32(uint32(AV) >> (uint(bO) % 32))
	A8 = AU - bO - no
	A9 = AS
	Ba = AT
	Bb = int32(uint32(AW) >> (uint(no) % 32))
	Bc = AW&7 + no
	goto g3
gZ:
	AD = bO + 2
	if uint32(bX) < uint32(AD) {
		goto hd
	}
	ni = c5
	nj = c6
	AI = bX
	AJ = c7
he:
	AK = AI - bO
	nk = int32(uint32(AJ) >> (uint(bO) % 32))
	if cy == 0 {
		goto hf
	}
	AL = 2
	AM = 3
	US = int32(*(*uint16)(unsafe.Add(a, uint32(be+cy<<1))))
	ns = AK - AL
	nt = ni
	nu = nj
	nv = int32(uint32(nk) >> (uint(AL) % 32))
	eK = nk&AM + AM
	eL = US
	goto g4
hd:
	nf = c5
	ih = c6
	ii = bX
	ng = c7
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nf == 0 {
		ri = ih
		rj = ii
		rk = ng
		goto D
	}
	AE = 1
	AF = nf - AE
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	AG = int32(int64(ng) + int64(UQ<<(uint(ii)%32)))
	AH = ih + AE
	nh = ii + 8
	if uint32(nh) < uint32(AD) {
		nf = AF
		ih = AH
		ii = nh
		ng = AG
		goto hg
	}
	ni = AF
	nj = AH
	AI = nh
	AJ = AG
	goto he
hf:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16796110
	UR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = AK
	u = nj
	q = UR
	v = ni
	w = nk
	U = eJ
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
hb:
	nl = c5
	ij = c6
	ik = bX
	nm = c7
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nl == 0 {
		ri = ij
		rj = ik
		rk = nm
		goto D
	}
	AO = 1
	AP = nl - AO
	UT = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	AQ = int32(int64(nm) + int64(UT<<(uint(ik)%32)))
	AR = ij + AO
	nn = ik + 8
	if uint32(nn) < uint32(AN) {
		nl = AP
		ij = AR
		ik = nn
		nm = AQ
		goto hh
	}
	AS = AP
	AT = AR
	AU = nn
	AV = AQ
	goto hc
g1:
	np = c5
	il = c6
	im = bX
	nq = c7
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if np == 0 {
		ri = il
		rj = im
		rk = nq
		goto D
	}
	AY = 1
	AZ = np - AY
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	A0 = int32(int64(nq) + int64(UU<<(uint(im)%32)))
	A1 = il + AY
	nr = im + 8
	if uint32(nr) < uint32(AX) {
		np = AZ
		il = A1
		im = nr
		nq = A0
		goto hi
	}
	A2 = AZ
	A3 = A1
	A4 = nr
	A5 = A0
	goto g2
g5:
	Bf = eK
	in = cy
	goto g7
g8:
	eM = in<<1 + c
	Bg = Bf
	Bh = in
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(eM+122))) = uint16(eL)
	*(*uint16)(unsafe.Add(a, uint32(eM+120))) = uint16(eL)
	*(*uint16)(unsafe.Add(a, uint32(eM+118))) = uint16(eL)
	*(*uint16)(unsafe.Add(a, uint32(eM+116))) = uint16(eL)
	Bi = 4
	Bj = Bh + Bi
	Bk = Bg - Bi
	if Bk != 0 {
		eM = eM + 8
		Bg = Bk
		Bh = Bj
		goto hj
	}
	ny = Bj
	goto g9
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16839184
	UW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = eN
	u = eO
	q = UW
	v = eP
	w = eQ
	U = eJ
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
aT:
	bh = -1
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(y)+34)))
	if 2 < uint32(iq) {
		as = bh
		goto f
	}
	BF = int32(*(*uint16)(unsafe.Add(a, uint32(y)+36)))
	BG = (4-iq<<1)&65534 - BF
	if BG < 0 {
		as = bh
		goto f
	}
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(y)+38)))
	BI = BG<<1 - BH
	if BI < 0 {
		as = bh
		goto f
	}
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+40)))
	BK = BI<<1 - BJ
	if BK < 0 {
		as = bh
		goto f
	}
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(y)+42)))
	BM = BK<<1 - BL
	if BM < 0 {
		as = bh
		goto f
	}
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+44)))
	BO = BM<<1 - BN
	if BO < 0 {
		as = bh
		goto f
	}
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(y)+46)))
	BQ = BO<<1 - BP
	if BQ < 0 {
		as = bh
		goto f
	}
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(y)+48)))
	BS = BQ<<1 - BR
	if BS < 0 {
		as = bh
		goto f
	}
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(y)+50)))
	BU = BS<<1 - BT
	if BU < 0 {
		as = bh
		goto f
	}
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(y)+52)))
	BW = BU<<1 - BV
	if BW < 0 {
		as = bh
		goto f
	}
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(y)+54)))
	BY = BW<<1 - BX
	if BY < 0 {
		as = bh
		goto f
	}
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+56)))
	B0 = BY<<1 - BZ
	if B0 < 0 {
		as = bh
		goto f
	}
	B1 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+58)))
	B2 = B0<<1 - B1
	if B2 < 0 {
		as = bh
		goto f
	}
	B3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+60)))
	B4 = B2<<1 - B3
	if B4 < 0 {
		as = bh
		goto f
	}
	B5 = B4 << 1
	if uint32(B5) < uint32(nO) {
		as = bh
		goto f
	}
	if 0|BE != 0 {
		goto hk
	}
	B6 = 0
hl:
	if B6 != 0 {
		as = bh
		goto f
	}
	ir = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(ir)
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(iq)
	B7 = iq + BF
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(B7)
	B8 = B7 + BH
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(B8)
	B9 = B8 + BJ
	*(*uint16)(unsafe.Add(a, uint32(y)+10)) = uint16(B9)
	Ca = B9 + BL
	*(*uint16)(unsafe.Add(a, uint32(y)+12)) = uint16(Ca)
	Cb = Ca + BN
	*(*uint16)(unsafe.Add(a, uint32(y)+14)) = uint16(Cb)
	Cc = Cb + BP
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(Cc)
	Cd = Cc + BR
	*(*uint16)(unsafe.Add(a, uint32(y)+18)) = uint16(Cd)
	Ce = Cd + BT
	*(*uint16)(unsafe.Add(a, uint32(y)+20)) = uint16(Ce)
	Cf = Ce + BV
	*(*uint16)(unsafe.Add(a, uint32(y)+22)) = uint16(Cf)
	Cg = Cf + BX
	*(*uint16)(unsafe.Add(a, uint32(y)+24)) = uint16(Cg)
	Ch = Cg + BZ
	*(*uint16)(unsafe.Add(a, uint32(y)+26)) = uint16(Ch)
	Ci = Ch + B1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(Ci)
	Vs = Ci + B3
	*(*uint16)(unsafe.Add(a, uint32(y)+30)) = uint16(Vs)
	if cx == ir {
		goto K
	}
	if cx != 1 {
		goto hm
	}
	nR = ir
hn:
	Cp = int32(*(*uint16)(unsafe.Add(a, uint32(E+nR<<1))))
	if Cp == 0 {
		goto K
	}
	nS = 1
	Cq = y + Cp<<(uint(nS)%32)
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(Cq))))
	Vw = Cr + nS
	*(*uint16)(unsafe.Add(a, uint32(Cq))) = uint16(Vw)
	*(*uint16)(unsafe.Add(a, uint32(B+Cr<<(uint(nS)%32)))) = uint16(nR)
K:
	iv = 0
	switch int32(1) {
	case 0:
		f9 = 20
		nT = iv
		nU = B
		nV = B
		nW = iv
		goto aU
	case 1:
		goto ho
	default:
	}
	f9 = 0
	nT = iv
	nU = 17884320
	nV = 17884384
	nW = 0
aU:
	Cs = 1
	Ct = Cs << (uint(c9) % 32)
	Vx = *(*int32)(unsafe.Add(a, uint32(A)))
	nX = 0
	Cu = nX
	Cv = BD
	Cw = c9
	ga = nX
	Cx = nX
	iw = Vx
	nY = Ct
	Cy = -1
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = int32(1) << (uint(Cw) % 32)
	gb = Cu
	dM = Cv
	ix = Cx
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cz = 1
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(B+ix<<(uint(Cz)%32)))))
	if uint32(iy+Cz) < uint32(f9) {
		n0 = iy
		n1 = 0
		goto aW
	}
	if uint32(iy) < uint32(f9) {
		goto hq
	}
	CA = (iy - f9) << 1
	Vy = int32(*(*uint16)(unsafe.Add(a, uint32(nU+CA))))
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(CA+nV))))
	n0 = Vy
	n1 = Vz
aW:
	n2 = 2
	n3 = dM - ga
	n4 = int32(-1) << (uint(n3) % 32)
	gc = iw + (int32(uint32(gb)>>(uint(ga)%32))<<(uint(n2)%32) + int32(int64(nZ)+int64(n4))<<(uint(n2)%32))
	CB = nZ
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(n1)
	*(*uint16)(unsafe.Add(a, uint32(gc+2))) = uint16(n0)
	*(*uint8)(unsafe.Add(a, uint32(gc+1))) = uint8(n3)
	CC = int32(int64(n4) + int64(CB))
	if CC != 0 {
		gc = gc + n4<<(uint(n2)%32)
		CB = CC
		goto hr
	}
	CD = 1
	eT = CD << (uint(dM-CD) % 32)
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eT&gb != 0 {
		eT = int32(uint32(eT) >> 1)
		goto hs
	}
	n5 = 1
	CE = eR + -32 + dM<<(uint(n5)%32)
	VA = int32(*(*uint16)(unsafe.Add(a, uint32(CE))))
	CF = VA - n5
	*(*uint16)(unsafe.Add(a, uint32(CE))) = uint16(CF)
	if eT != 0 {
		goto ht
	}
	dN = 0
hu:
	iz = ix + 1
	if CF&65535 == 0 {
		goto hv
	}
	cz = dM
hw:
	if uint32(cz) <= uint32(c9) {
		gb = dN
		dM = cz
		ix = iz
		goto aV
	}
	n6 = dN & (Ct - Cs)
	if n6 == Cy {
		gb = dN
		dM = cz
		ix = iz
		goto aV
	}
	if ga != 0 {
		goto hx
	}
	gd = c9
hy:
	CH = cz - gd
	CI = int32(1) << (uint(CH) % 32)
	if uint32(cz) < uint32(f8) {
		goto hz
	}
	CN = CI
	oa = CH
hA:
	CO = 1
	ob = CN + nY
	if nT&base.B2i32(852 < uint32(ob)) != 0 {
		as = CO
		goto f
	}
	if nW&base.B2i32(592 < uint32(ob)) != 0 {
		as = CO
		goto f
	}
	CP = *(*int32)(unsafe.Add(a, uint32(A)))
	oc = 2
	od = CP + n6<<(uint(oc)%32)
	*(*uint8)(unsafe.Add(a, uint32(od)+1)) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(oa)
	CQ = iw + nZ<<(uint(oc)%32)
	VE = int32(uint32(CQ-CP) >> (uint(oc) % 32))
	*(*uint16)(unsafe.Add(a, uint32(od)+2)) = uint16(VE)
	Cu = dN
	Cv = cz
	Cw = oa
	ga = gd
	Cx = iz
	iw = CQ
	nY = ob
	Cy = n6
	goto hp
g:
	if uint32(bl) < uint32(aT) {
		goto hB
	}
	nL = aT
hC:
	nM = eR + -32 | 2
	nN = 1
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vr = int32(*(*uint16)(unsafe.Add(a, uint32(nM))))
	if Vr != 0 {
		ip = nN
		goto hE
	}
	BB = nN + 1
	if aT != BB {
		nM = nM + 2
		nN = BB
		goto hD
	}
	ip = aT
hE:
	if uint32(ip) < uint32(nL) {
		goto hF
	}
	BC = ip
hG:
	f8 = aT
	nO = by
	BD = ip
	BE = 1
	c9 = BC
	goto aT
dd:
	Bl = cx & 3
	if 4 <= uint32(cx) {
		goto hH
	}
	Bs = nE
hI:
	nG = E + Bs<<1
	Bt = Bl
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U9 = int32(*(*uint16)(unsafe.Add(a, uint32(nG))))
	nH = 1
	Bu = eR + -32 + U9<<(uint(nH)%32)
	Va = int32(*(*uint16)(unsafe.Add(a, uint32(Bu))))
	Vb = Va + nH
	*(*uint16)(unsafe.Add(a, uint32(Bu))) = uint16(Vb)
	Bv = Bt - nH
	if Bv != 0 {
		nG = nG + 2
		Bt = Bv
		goto hJ
	}
hK:
	Bw = *(*int32)(unsafe.Add(a, uint32(at)))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint32(y)+62)))
	if Bx == 0 {
		bw = Bw
		goto de
	}
	bl = Bw
	aT = 15
	by = Bx
	goto g
hH:
	eS = E
	Bm = nE
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = eR + -32
	UX = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	c8 = 1
	Bn = io + UX<<(uint(c8)%32)
	UY = int32(*(*uint16)(unsafe.Add(a, uint32(Bn))))
	UZ = UY + c8
	*(*uint16)(unsafe.Add(a, uint32(Bn))) = uint16(UZ)
	U0 = int32(*(*uint16)(unsafe.Add(a, uint32(eS+2))))
	Bo = io + U0<<(uint(c8)%32)
	U1 = int32(*(*uint16)(unsafe.Add(a, uint32(Bo))))
	U2 = U1 + c8
	*(*uint16)(unsafe.Add(a, uint32(Bo))) = uint16(U2)
	Bp = 4
	U3 = int32(*(*uint16)(unsafe.Add(a, uint32(eS+Bp))))
	Bq = io + U3<<(uint(c8)%32)
	U4 = int32(*(*uint16)(unsafe.Add(a, uint32(Bq))))
	U5 = U4 + c8
	*(*uint16)(unsafe.Add(a, uint32(Bq))) = uint16(U5)
	U6 = int32(*(*uint16)(unsafe.Add(a, uint32(eS+6))))
	Br = io + U6<<(uint(c8)%32)
	U7 = int32(*(*uint16)(unsafe.Add(a, uint32(Br))))
	U8 = U7 + c8
	*(*uint16)(unsafe.Add(a, uint32(Br))) = uint16(U8)
	nF = Bm + Bp
	if cx&-4 != nF {
		eS = eS + 8
		Bm = nF
		goto hL
	}
	if Bl == 0 {
		goto hK
	}
	Bs = nF
	goto hI
df:
	bl = bw
	aT = 14
	by = bx
	goto g
dg:
	bl = bw
	aT = 13
	by = bx
	goto g
dh:
	bl = bw
	aT = 12
	by = bx
	goto g
di:
	bl = bw
	aT = 11
	by = bx
	goto g
dj:
	bl = bw
	aT = 10
	by = bx
	goto g
dk:
	bl = bw
	aT = 9
	by = bx
	goto g
dl:
	bl = bw
	aT = 8
	by = bx
	goto g
dm:
	bl = bw
	aT = 7
	by = bx
	goto g
dn:
	bl = bw
	aT = 6
	by = bx
	goto g
do:
	bl = bw
	aT = 5
	by = bx
	goto g
dp:
	bl = bw
	aT = 4
	by = bx
	goto g
dq:
	bl = bw
	aT = 3
	by = bx
	goto g
dr:
	bl = bw
	aT = 2
	by = bx
	goto g
ds:
	nI = 1
	f8 = nI
	nO = bx
	BD = nI
	BE = nE
	c9 = nI
	goto aT
hB:
	nL = bl
	goto hC
hF:
	BC = nL
	goto hG
hk:
	B6 = base.B2i32(B5 != nO)
	goto hl
hm:
	is = E
	it = ir
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cj = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	if Cj != 0 {
		goto hN
	}
hO:
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(is+2))))
	if Cm != 0 {
		goto hP
	}
hQ:
	nQ = it + 2
	if cx&-2 != nQ {
		is = is + 4
		it = nQ
		goto hM
	}
	if cx&1 == 0 {
		goto K
	}
	nR = nQ
	goto hn
hN:
	nP = 1
	Ck = y + Cj<<(uint(nP)%32)
	Cl = int32(*(*uint16)(unsafe.Add(a, uint32(Ck))))
	Vt = Cl + nP
	*(*uint16)(unsafe.Add(a, uint32(Ck))) = uint16(Vt)
	*(*uint16)(unsafe.Add(a, uint32(B+Cl<<(uint(nP)%32)))) = uint16(it)
	goto hO
hP:
	iu = 1
	Cn = y + Cm<<(uint(iu)%32)
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(Cn))))
	Vu = Co + iu
	*(*uint16)(unsafe.Add(a, uint32(Cn))) = uint16(Vu)
	Vv = it + iu
	*(*uint16)(unsafe.Add(a, uint32(B+Co<<(uint(iu)%32)))) = uint16(Vv)
	goto hQ
ho:
	if 9 < uint32(c9) {
		as = 1
		goto f
	}
	f9 = 257
	nT = 1
	nU = 17884192
	nV = 17884256
	nW = iv
	goto aU
hR:
	if dN != 0 {
		goto hS
	}
hT:
	VH = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = VH + nY<<2
	CR = c9
	goto dt
hq:
	n0 = 0
	n1 = 96
	goto aW
ht:
	dN = (eT-n5)&gb + eT
	goto hu
hv:
	if f8 == dM {
		goto hR
	}
	CG = 1
	VB = int32(*(*uint16)(unsafe.Add(a, uint32(B+iz<<(uint(CG)%32)))))
	VC = int32(*(*uint16)(unsafe.Add(a, uint32(E+VB<<(uint(CG)%32)))))
	cz = VC
	goto hw
hx:
	gd = ga
	goto hy
hz:
	n7 = cz
	CJ = CI
	n8 = eR + -32 + cz<<1
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VD = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	CK = CJ - VD
	if 0 < CK {
		goto hV
	}
	n9 = n7 - gd
hW:
	CN = int32(1) << (uint(n9) % 32)
	oa = n9
	goto hA
hV:
	CL = 1
	CM = n7 + CL
	if uint32(CM) < uint32(f8) {
		n7 = CM
		CJ = CK << (uint(CL) % 32)
		n8 = n8 + 2
		goto hU
	}
	n9 = f8 - gd
	goto hW
hS:
	oe = iw + dN<<2
	VF = 0
	*(*uint16)(unsafe.Add(a, uint32(oe)+2)) = uint16(VF)
	*(*uint8)(unsafe.Add(a, uint32(oe)+1)) = uint8(n3)
	VG = 64
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(VG)
	goto hT
du:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16793301
	VI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = eN
	u = eO
	q = VI
	v = eP
	w = eQ
	U = as
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
aX:
	bi = -1
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(z)+34)))
	if 2 < uint32(iC) {
		an = bi
		goto d
	}
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+36)))
	Dd = (4-iC<<1)&65534 - Dc
	if Dd < 0 {
		an = bi
		goto d
	}
	De = int32(*(*uint16)(unsafe.Add(a, uint32(z)+38)))
	Df = Dd<<1 - De
	if Df < 0 {
		an = bi
		goto d
	}
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(z)+40)))
	Dh = Df<<1 - Dg
	if Dh < 0 {
		an = bi
		goto d
	}
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(z)+42)))
	Dj = Dh<<1 - Di
	if Dj < 0 {
		an = bi
		goto d
	}
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(z)+44)))
	Dl = Dj<<1 - Dk
	if Dl < 0 {
		an = bi
		goto d
	}
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(z)+46)))
	Dn = Dl<<1 - Dm
	if Dn < 0 {
		an = bi
		goto d
	}
	Do = int32(*(*uint16)(unsafe.Add(a, uint32(z)+48)))
	Dp = Dn<<1 - Do
	if Dp < 0 {
		an = bi
		goto d
	}
	Dq = int32(*(*uint16)(unsafe.Add(a, uint32(z)+50)))
	Dr = Dp<<1 - Dq
	if Dr < 0 {
		an = bi
		goto d
	}
	Ds = int32(*(*uint16)(unsafe.Add(a, uint32(z)+52)))
	Dt = Dr<<1 - Ds
	if Dt < 0 {
		an = bi
		goto d
	}
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(z)+54)))
	Dv = Dt<<1 - Du
	if Dv < 0 {
		an = bi
		goto d
	}
	Dw = int32(*(*uint16)(unsafe.Add(a, uint32(z)+56)))
	Dx = Dv<<1 - Dw
	if Dx < 0 {
		an = bi
		goto d
	}
	Dy = int32(*(*uint16)(unsafe.Add(a, uint32(z)+58)))
	Dz = Dx<<1 - Dy
	if Dz < 0 {
		an = bi
		goto d
	}
	DA = int32(*(*uint16)(unsafe.Add(a, uint32(z)+60)))
	DB = Dz<<1 - DA
	if DB < 0 {
		an = bi
		goto d
	}
	DC = DB << 1
	if uint32(DC) < uint32(op) {
		an = bi
		goto d
	}
	if 0|Db != 0 {
		goto hX
	}
	DD = 0
hY:
	if DD != 0 {
		an = bi
		goto d
	}
	iD = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(iD)
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(iC)
	DE = iC + Dc
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(DE)
	DF = DE + De
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(DF)
	DG = DF + Dg
	*(*uint16)(unsafe.Add(a, uint32(z)+10)) = uint16(DG)
	DH = DG + Di
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(DH)
	DI = DH + Dk
	*(*uint16)(unsafe.Add(a, uint32(z)+14)) = uint16(DI)
	DJ = DI + Dm
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(DJ)
	DK = DJ + Do
	*(*uint16)(unsafe.Add(a, uint32(z)+18)) = uint16(DK)
	DL = DK + Dq
	*(*uint16)(unsafe.Add(a, uint32(z)+20)) = uint16(DL)
	DM = DL + Ds
	*(*uint16)(unsafe.Add(a, uint32(z)+22)) = uint16(DM)
	DN = DM + Du
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(DN)
	DO = DN + Dw
	*(*uint16)(unsafe.Add(a, uint32(z)+26)) = uint16(DO)
	DP = DO + Dy
	*(*uint16)(unsafe.Add(a, uint32(z)+28)) = uint16(DP)
	Wg = DP + DA
	*(*uint16)(unsafe.Add(a, uint32(z)+30)) = uint16(Wg)
	if da == iD {
		goto L
	}
	if da != 1 {
		goto hZ
	}
	os = iD
h0:
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(ge+os<<1))))
	if DW == 0 {
		goto L
	}
	ot = 1
	DX = z + DW<<(uint(ot)%32)
	DY = int32(*(*uint16)(unsafe.Add(a, uint32(DX))))
	Wk = DY + ot
	*(*uint16)(unsafe.Add(a, uint32(DX))) = uint16(Wk)
	*(*uint16)(unsafe.Add(a, uint32(B+DY<<(uint(ot)%32)))) = uint16(os)
L:
	iH = 0
	switch int32(2) {
	case 0:
		gg = 20
		ou = iH
		ov = B
		ow = B
		ox = iH
		goto aY
	case 1:
		goto h1
	default:
	}
	if 9 < uint32(cA) {
		an = 1
		goto d
	}
	gg = 0
	ou = iH
	ov = 17884320
	ow = 17884384
	ox = 1
aY:
	DZ = 1
	D0 = DZ << (uint(cA) % 32)
	Wl = *(*int32)(unsafe.Add(a, uint32(A)))
	oy = 0
	D1 = oy
	D2 = Da
	D3 = cA
	gh = oy
	D4 = oy
	iI = Wl
	oz = D0
	D5 = -1
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = int32(1) << (uint(D3) % 32)
	gi = D1
	dO = D2
	iJ = D4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D6 = 1
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(B+iJ<<(uint(D6)%32)))))
	if uint32(iK+D6) < uint32(gg) {
		oB = iK
		oC = 0
		goto a0
	}
	if uint32(iK) < uint32(gg) {
		goto h3
	}
	D7 = (iK - gg) << 1
	Wm = int32(*(*uint16)(unsafe.Add(a, uint32(ov+D7))))
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(D7+ow))))
	oB = Wm
	oC = Wn
a0:
	oD = 2
	oE = dO - gh
	oF = int32(-1) << (uint(oE) % 32)
	gj = iI + (int32(uint32(gi)>>(uint(gh)%32))<<(uint(oD)%32) + int32(int64(oA)+int64(oF))<<(uint(oD)%32))
	D8 = oA
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gj))) = uint8(oC)
	*(*uint16)(unsafe.Add(a, uint32(gj+2))) = uint16(oB)
	*(*uint8)(unsafe.Add(a, uint32(gj+1))) = uint8(oE)
	D9 = int32(int64(oF) + int64(D8))
	if D9 != 0 {
		gj = gj + oF<<(uint(oD)%32)
		D8 = D9
		goto h4
	}
	Ea = 1
	eW = Ea << (uint(dO-Ea) % 32)
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eW&gi != 0 {
		eW = int32(uint32(eW) >> 1)
		goto h5
	}
	oG = 1
	Eb = eU + -32 + dO<<(uint(oG)%32)
	Wo = int32(*(*uint16)(unsafe.Add(a, uint32(Eb))))
	Ec = Wo - oG
	*(*uint16)(unsafe.Add(a, uint32(Eb))) = uint16(Ec)
	if eW != 0 {
		goto h6
	}
	dP = 0
h7:
	iL = iJ + 1
	if Ec&65535 == 0 {
		goto h8
	}
	cB = dO
h9:
	if uint32(cB) <= uint32(cA) {
		gi = dP
		dO = cB
		iJ = iL
		goto aZ
	}
	oH = dP & (D0 - DZ)
	if oH == D5 {
		gi = dP
		dO = cB
		iJ = iL
		goto aZ
	}
	if gh != 0 {
		goto ia
	}
	gk = cA
ib:
	Ee = cB - gk
	Ef = int32(1) << (uint(Ee) % 32)
	if uint32(cB) < uint32(gf) {
		goto ic
	}
	Ek = Ef
	oL = Ee
id:
	El = 1
	oM = Ek + oz
	if ou&base.B2i32(852 < uint32(oM)) != 0 {
		an = El
		goto d
	}
	if ox&base.B2i32(592 < uint32(oM)) != 0 {
		an = El
		goto d
	}
	Em = *(*int32)(unsafe.Add(a, uint32(A)))
	oN = 2
	oO = Em + oH<<(uint(oN)%32)
	*(*uint8)(unsafe.Add(a, uint32(oO)+1)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(oO))) = uint8(oL)
	En = iI + oA<<(uint(oN)%32)
	Ws = int32(uint32(En-Em) >> (uint(oN) % 32))
	*(*uint16)(unsafe.Add(a, uint32(oO)+2)) = uint16(Ws)
	D1 = dP
	D2 = cB
	D3 = oL
	gh = gk
	D4 = iL
	iI = En
	oz = oM
	D5 = oH
	goto h2
h:
	if uint32(bm) < uint32(aU) {
		goto ie
	}
	om = aU
ig:
	on = eU + -32 | 2
	oo = 1
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wf = int32(*(*uint16)(unsafe.Add(a, uint32(on))))
	if Wf != 0 {
		iB = oo
		goto ii
	}
	C8 = oo + 1
	if aU != C8 {
		on = on + 2
		oo = C8
		goto ih
	}
	iB = aU
ii:
	if uint32(iB) < uint32(om) {
		goto ij
	}
	C9 = iB
ik:
	gf = aU
	op = bB
	Da = iB
	Db = 1
	cA = C9
	goto aX
dv:
	CS = da & 3
	if 4 <= uint32(da) {
		goto il
	}
	CZ = of
im:
	oh = ge + CZ<<1
	C0 = CS
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VX = int32(*(*uint16)(unsafe.Add(a, uint32(oh))))
	oi = 1
	C1 = eU + -32 + VX<<(uint(oi)%32)
	VY = int32(*(*uint16)(unsafe.Add(a, uint32(C1))))
	VZ = VY + oi
	*(*uint16)(unsafe.Add(a, uint32(C1))) = uint16(VZ)
	C2 = C0 - oi
	if C2 != 0 {
		oh = oh + 2
		C0 = C2
		goto in
	}
io:
	C3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+62)))
	if C4 == 0 {
		bz = C3
		goto dw
	}
	bm = C3
	aU = 15
	bB = C4
	goto h
il:
	eV = ge
	CT = of
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = eU + -32
	VL = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	db = 1
	CU = iA + VL<<(uint(db)%32)
	VM = int32(*(*uint16)(unsafe.Add(a, uint32(CU))))
	VN = VM + db
	*(*uint16)(unsafe.Add(a, uint32(CU))) = uint16(VN)
	VO = int32(*(*uint16)(unsafe.Add(a, uint32(eV+2))))
	CV = iA + VO<<(uint(db)%32)
	VP = int32(*(*uint16)(unsafe.Add(a, uint32(CV))))
	VQ = VP + db
	*(*uint16)(unsafe.Add(a, uint32(CV))) = uint16(VQ)
	CW = 4
	VR = int32(*(*uint16)(unsafe.Add(a, uint32(eV+CW))))
	CX = iA + VR<<(uint(db)%32)
	VS = int32(*(*uint16)(unsafe.Add(a, uint32(CX))))
	VT = VS + db
	*(*uint16)(unsafe.Add(a, uint32(CX))) = uint16(VT)
	VU = int32(*(*uint16)(unsafe.Add(a, uint32(eV+6))))
	CY = iA + VU<<(uint(db)%32)
	VV = int32(*(*uint16)(unsafe.Add(a, uint32(CY))))
	VW = VV + db
	*(*uint16)(unsafe.Add(a, uint32(CY))) = uint16(VW)
	og = CT + CW
	if da&-4 != og {
		eV = eV + 8
		CT = og
		goto ip
	}
	if CS == 0 {
		goto io
	}
	CZ = og
	goto im
dx:
	bm = bz
	aU = 14
	bB = bA
	goto h
dy:
	bm = bz
	aU = 13
	bB = bA
	goto h
dz:
	bm = bz
	aU = 12
	bB = bA
	goto h
dA:
	bm = bz
	aU = 11
	bB = bA
	goto h
dB:
	bm = bz
	aU = 10
	bB = bA
	goto h
dC:
	bm = bz
	aU = 9
	bB = bA
	goto h
dD:
	bm = bz
	aU = 8
	bB = bA
	goto h
dE:
	bm = bz
	aU = 7
	bB = bA
	goto h
dF:
	bm = bz
	aU = 6
	bB = bA
	goto h
dG:
	bm = bz
	aU = 5
	bB = bA
	goto h
dH:
	bm = bz
	aU = 4
	bB = bA
	goto h
dI:
	bm = bz
	aU = 3
	bB = bA
	goto h
dJ:
	bm = bz
	aU = 2
	bB = bA
	goto h
dK:
	oj = 1
	gf = oj
	op = bA
	Da = oj
	Db = of
	cA = oj
	goto aX
ie:
	om = bm
	goto ig
ij:
	C9 = om
	goto ik
hX:
	DD = base.B2i32(DC != op)
	goto hY
hZ:
	iE = ge
	iF = iD
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DQ = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	if DQ != 0 {
		goto ir
	}
is:
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(iE+2))))
	if DT != 0 {
		goto it
	}
iu:
	or = iF + 2
	if da&-2 != or {
		iE = iE + 4
		iF = or
		goto iq
	}
	if da&1 == 0 {
		goto L
	}
	os = or
	goto h0
ir:
	oq = 1
	DR = z + DQ<<(uint(oq)%32)
	DS = int32(*(*uint16)(unsafe.Add(a, uint32(DR))))
	Wh = DS + oq
	*(*uint16)(unsafe.Add(a, uint32(DR))) = uint16(Wh)
	*(*uint16)(unsafe.Add(a, uint32(B+DS<<(uint(oq)%32)))) = uint16(iF)
	goto is
it:
	iG = 1
	DU = z + DT<<(uint(iG)%32)
	DV = int32(*(*uint16)(unsafe.Add(a, uint32(DU))))
	Wi = DV + iG
	*(*uint16)(unsafe.Add(a, uint32(DU))) = uint16(Wi)
	Wj = iF + iG
	*(*uint16)(unsafe.Add(a, uint32(B+DV<<(uint(iG)%32)))) = uint16(Wj)
	goto iu
h1:
	if 9 < uint32(cA) {
		an = 1
		goto d
	}
	gg = 257
	ou = 1
	ov = 17884192
	ow = 17884256
	ox = iH
	goto aY
iv:
	if dP != 0 {
		goto iw
	}
ix:
	Wv = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Wv + oz<<2
	Eo = cA
	goto dL
h3:
	oB = 0
	oC = 96
	goto a0
h6:
	dP = (eW-oG)&gi + eW
	goto h7
h8:
	if gf == dO {
		goto iv
	}
	Ed = 1
	Wp = int32(*(*uint16)(unsafe.Add(a, uint32(B+iL<<(uint(Ed)%32)))))
	Wq = int32(*(*uint16)(unsafe.Add(a, uint32(ge+Wp<<(uint(Ed)%32)))))
	cB = Wq
	goto h9
ia:
	gk = gh
	goto ib
ic:
	oI = cB
	Eg = Ef
	oJ = eU + -32 + cB<<1
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wr = int32(*(*uint16)(unsafe.Add(a, uint32(oJ))))
	Eh = Eg - Wr
	if 0 < Eh {
		goto iz
	}
	oK = oI - gk
iA:
	Ek = int32(1) << (uint(oK) % 32)
	oL = oK
	goto id
iz:
	Ei = 1
	Ej = oI + Ei
	if uint32(Ej) < uint32(gf) {
		oI = Ej
		Eg = Eh << (uint(Ei) % 32)
		oJ = oJ + 2
		goto iy
	}
	oK = gf - gk
	goto iA
iw:
	oP = iI + dP<<2
	Wt = 0
	*(*uint16)(unsafe.Add(a, uint32(oP)+2)) = uint16(Wt)
	*(*uint8)(unsafe.Add(a, uint32(oP)+1)) = uint8(oE)
	Wu = 64
	*(*uint8)(unsafe.Add(a, uint32(oP))) = uint8(Wu)
	goto ix
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16793379
	Ww = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = eN
	u = eO
	q = Ww
	v = eP
	w = eQ
	U = an
	e = t
	d = u
	F = q
	g = v
	h = w
	n = U
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))) = 0
	px = *(*int32)(unsafe.Add(a, uint32(W)+80))
	GF = -1
	XM = *(*int32)(unsafe.Add(a, uint32(W)+88))
	GG = int32(int64(GF<<(uint(XM)%32)) ^ int64(GF))
	GH = px + GG&gm<<2
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(GH)+1)))
	if uint32(GI) <= uint32(eX) {
		goto iB
	}
	py = dQ
	pz = gl
	pA = eX
	pB = gm
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if py == 0 {
		goto cv
	}
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(pz))))
	GJ = 1
	GK = pz + GJ
	GL = py - GJ
	pC = pA + 8
	pD = int32(int64(pB) + int64(XN<<(uint(pA)%32)))
	GM = px + GG&pD<<2
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(GM)+1)))
	if uint32(pC) < uint32(GN) {
		py = GL
		pz = GK
		pA = pC
		pB = pD
		goto iC
	}
	e1 = GL
	gF = GK
	gG = pD
	e2 = pC
	cf = GN
	pE = GM
iD:
	GO = int32(*(*uint16)(unsafe.Add(a, uint32(pE)+2)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	if 14 < uint32((pF-1)&255) {
		goto iE
	}
	GP = 2
	GQ = px + GO<<(uint(GP)%32)
	GR = -1
	GS = int32(int64(GR<<(uint(cf+pF)%32)) ^ int64(GR))
	GT = GQ + int32(uint32(GS&gG)>>(uint(cf)%32))<<(uint(GP)%32)
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(GT)+1)))
	if uint32(GU+cf) <= uint32(e2) {
		goto iF
	}
	pG = gF
	pH = e2
	pI = e1
	pJ = gG
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pI == 0 {
		goto cw
	}
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(pG))))
	GV = 1
	GW = pG + GV
	GX = pI - GV
	pK = pH + 8
	pL = int32(int64(pJ) + int64(XO<<(uint(pH)%32)))
	GY = GQ + int32(uint32(GS&pL)>>(uint(cf)%32))<<2
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(GY)+1)))
	if uint32(pK) < uint32(GZ+cf) {
		pG = GW
		pH = pK
		pI = GX
		pJ = pL
		goto iG
	}
	G3 = GW
	G4 = GX
	G5 = pL
	G6 = GZ
	G7 = pK
	pM = GY
iH:
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	XQ = int32(*(*uint16)(unsafe.Add(a, uint32(pM)+2)))
	G8 = cf
	gH = G3
	G9 = XQ
	gI = G4
	Ha = int32(uint32(G5) >> (uint(cf) % 32))
	Hb = G7 - cf
	i6 = G6
	Hc = XP
iI:
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = G9 & 65535
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))) = G8 + i6
	i7 = Hb - i6
	i8 = int32(uint32(Ha) >> (uint(i6) % 32))
	i9 = Hc & 255
	if i9 == 0 {
		goto iJ
	}
	if i9&32 != 0 {
		goto iK
	}
	if i9&64 != 0 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16201
	Hf = i9 & 15
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = Hf
	pN = V
	pO = cC
	e3 = i7
	gJ = gH
	cg = W
	dg = Hf
	e4 = gI
	ja = i8
	pP = cD
	pQ = dc
	pR = cE
	pS = bC
	pT = cF
	pU = cG
	Hg = dR
	pV = cH
	Hh = dS
	Hi = dT
	Hj = dU
	pW = cI
	Hk = dV
	Hl = dW
	Hm = dX
	Hn = dY
	goto ao
c3:
	WD = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	WE = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+1)))
	dd = gn + 2
	oS = int32(int64(int32(int64(WD<<(uint(eY)%32))+int64(oR))) + int64(WE<<(uint(eY+8)%32)))
	EC = eY | 16
	goto c4
l:
	if uint32(Ex) <= uint32(cd) {
		i4 = ce
		i5 = cL
		pv = cd
		pw = cM
		goto ar
	}
	if uint32(ce) < uint32(Ev) {
		X = ce
		eY = cL
		gn = cd
		oR = cM
		goto c2
	}
	i4 = ce
	i5 = cL
	pv = cd
	pw = cM
	goto ar
iM:
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d3)+1)) = uint8(XJ)
	cL = d1
	cd = cK
	cM = d2
	ce = d3 + 2
	goto l
iN:
	Go = X - gv
	Gp = 0
	i3 = Gp
	Gq = Gp
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = i3 + X
	pt = i3 + Go
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(pt))))
	*(*uint8)(unsafe.Add(a, uint32(ps))) = uint8(XE)
	Gr = 1
	XF = int32(*(*uint8)(unsafe.Add(a, uint32(pt+Gr))))
	*(*uint8)(unsafe.Add(a, uint32(ps+Gr))) = uint8(XF)
	pu = 2
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(pt+pu))))
	*(*uint8)(unsafe.Add(a, uint32(ps+pu))) = uint8(XG)
	Gs = 3
	gD = i3 + Gs
	Gt = Gq - Gs
	if uint32(pu) < uint32(bQ+Gt) {
		i3 = gD
		Gq = Gt
		goto iO
	}
	gE = gD + X
	if gD == bQ {
		cL = d1
		cd = cK
		cM = d2
		ce = gE
		goto l
	}
	Gu = gD + Go
	XH = int32(*(*uint8)(unsafe.Add(a, uint32(Gu))))
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(XH)
	if gD != bQ-2 {
		cL = d1
		cd = cK
		cM = d2
		ce = gE + 1
		goto l
	}
	Gv = 1
	XI = int32(*(*uint8)(unsafe.Add(a, uint32(Gu+Gv))))
	*(*uint8)(unsafe.Add(a, uint32(gE+Gv))) = uint8(XI)
	cL = d1
	cd = cK
	cM = d2
	ce = gE + 2
	goto l
a1:
	if bP == 0 {
		goto iP
	}
	if uint32(bP) < uint32(bn) {
		goto iQ
	}
	iY = dZ + (bP - bn)
	if uint32(bQ) <= uint32(bn) {
		goto iR
	}
	FO = bn & 7
	if FO == 0 {
		goto iS
	}
	iZ = 0
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xf = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+iY))))
	*(*uint8)(unsafe.Add(a, uint32(iZ+X))) = uint8(Xf)
	gz = iZ + 1
	if FO != gz {
		iZ = gz
		goto iT
	}
	FP = gz + iY
	FQ = bn - gz
	pj = gz + X
iU:
	if 4294967288 < uint32(bC-(gu+iN+gs)+X) {
		gA = pj
		goto M
	}
	ca = pj
	cb = FP
	FR = FQ
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xg = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(Xg)
	FS = 1
	Xh = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FS))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FS))) = uint8(Xh)
	FT = 2
	Xi = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FT))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FT))) = uint8(Xi)
	FU = 3
	Xj = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FU))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FU))) = uint8(Xj)
	FV = 4
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FV))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FV))) = uint8(Xk)
	FW = 5
	Xl = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FW))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FW))) = uint8(Xl)
	FX = 6
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FX))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FX))) = uint8(Xm)
	FY = 7
	Xn = int32(*(*uint8)(unsafe.Add(a, uint32(cb+FY))))
	*(*uint8)(unsafe.Add(a, uint32(ca+FY))) = uint8(Xn)
	pk = 8
	FZ = ca + pk
	F0 = FR - pk
	if F0 != 0 {
		ca = FZ
		cb = cb + pk
		FR = F0
		goto iV
	}
	gA = FZ
M:
	de = gA
	df = gA - gv
	cc = bQ - bn
s:
	if uint32(cc) < 3 {
		d3 = de
		i1 = df
		i2 = cc
		goto a2
	}
	i0 = 3
	F1 = cc - i0
	F2 = base.I32_div_u_s(F1, i0)
	if F2&i0 != i0 {
		goto iW
	}
	pm = de
	pn = df
	po = cc
iX:
	if uint32(F1) < 9 {
		d3 = pm
		i1 = pn
		i2 = po
		goto a2
	}
	bE = pm
	bF = pn
	Gb = po
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xr = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(Xr)
	Gc = 1
	Xs = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gc))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gc))) = uint8(Xs)
	pp = 2
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(bF+pp))))
	*(*uint8)(unsafe.Add(a, uint32(bE+pp))) = uint8(Xt)
	Gd = 3
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gd))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gd))) = uint8(Xu)
	Ge = 4
	Xv = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Ge))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Ge))) = uint8(Xv)
	Gf = 5
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gf))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gf))) = uint8(Xw)
	Gg = 6
	Xx = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gg))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gg))) = uint8(Xx)
	Gh = 7
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gh))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gh))) = uint8(Xy)
	Gi = 8
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gi))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gi))) = uint8(Xz)
	Gj = 9
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gj))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gj))) = uint8(XA)
	Gk = 10
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gk))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gk))) = uint8(XB)
	Gl = 11
	XC = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Gl))))
	*(*uint8)(unsafe.Add(a, uint32(bE+Gl))) = uint8(XC)
	pq = 12
	Gm = bE + pq
	Gn = bF + pq
	pr = Gb - pq
	if uint32(pp) < uint32(pr) {
		bE = Gm
		bF = Gn
		Gb = pr
		goto iY
	}
	d3 = Gm
	i1 = Gn
	i2 = pr
a2:
	if i2 == 0 {
		cL = d1
		cd = cK
		cM = d2
		ce = d3
		goto l
	}
	XD = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(XD)
	if i2 == 2 {
		goto iM
	}
	cL = d1
	cd = cK
	cM = d2
	ce = d3 + 1
	goto l
a3:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(EX)+2)))
	gt = EY & 15
	if uint32(gt) <= uint32(e0) {
		goto iZ
	}
	WL = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	EZ = int32(int64(WL<<(uint(e0)%32)) + int64(o1))
	o2 = e0 + 8
	if uint32(gt) <= uint32(o2) {
		o3 = o2
		iT = EZ
		cK = d0 + 1
		goto a4
	}
	WM = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+1)))
	o3 = e0 + 16
	iT = int32(int64(WM<<(uint(o2)%32)) + int64(EZ))
	cK = d0 + 2
a4:
	E0 = -1
	gu = iT & int32(int64(E0<<(uint(gt)%32))^int64(E0))
	d1 = o3 - gt
	d2 = int32(uint32(iT) >> (uint(gt) % 32))
	gv = gs + gu
	E1 = X - (iM + (oQ - bC))
	if uint32(gv) <= uint32(E1) {
		goto iN
	}
	bn = gv - E1
	if uint32(bn) <= uint32(WC) {
		goto a1
	}
	WN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[48])))
	if WN == 0 {
		goto a1
	}
	o4 = d1
	o5 = cK
	o6 = d2
	o7 = 16840917
	goto aq
c6:
	WF = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+2)))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(WF)
	cL = b3
	cd = dd
	cM = cJ
	ce = X + 1
	goto l
c7:
	EF = int32(*(*uint16)(unsafe.Add(a, uint32(gp)+2)))
	gq = iP & 15
	if gq == 0 {
		goto i0
	}
	if uint32(gq) <= uint32(b3) {
		goto i1
	}
	WG = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	EG = b3 + 8
	oU = int32(int64(WG<<(uint(b3)%32)) + int64(cJ))
	EH = dd + 1
i2:
	EI = -1
	gr = EH
	eZ = EG - gq
	bQ = oU&int32(int64(EI<<(uint(gq)%32))^int64(EI)) + EF
	oV = int32(uint32(oU) >> (uint(gq) % 32))
i3:
	if uint32(eZ) <= 14 {
		goto i4
	}
	oW = oV
	d0 = gr
	EJ = eZ
i5:
	iQ = EA + oW&int32(int64(iO<<(uint(Wy)%32))^int64(iO))<<2
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+1)))
	EL = EJ - EK
	EM = int32(uint32(oW) >> (uint(EK) % 32))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if oX&16 != 0 {
		EX = iQ
		EY = oX
		e0 = EL
		o1 = EM
		goto a3
	}
	EN = iQ
	oY = oX
	oZ = EL
	iR = EM
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oY&64 == 0 {
		goto i7
	}
	o4 = oZ
	o5 = d0
	o6 = iR
	o7 = 16867022
	goto aq
i0:
	gr = dd
	eZ = b3
	bQ = EF
	oV = cJ
	goto i3
i1:
	EG = b3
	oU = cJ
	EH = dd
	goto i2
i4:
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+1)))
	oW = int32(int64(int32(int64(WH<<(uint(eZ)%32))+int64(oV))) + int64(WI<<(uint(eZ+8)%32)))
	d0 = gr + 2
	EJ = eZ | 16
	goto i5
i7:
	WJ = int32(*(*uint16)(unsafe.Add(a, uint32(EN)+2)))
	EO = 2
	EP = -1
	iS = EA + WJ<<(uint(EO)%32) + iR&int32(int64(EP<<(uint(oY)%32))^int64(EP))<<(uint(EO)%32)
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+1)))
	ER = oZ - EQ
	ES = int32(uint32(iR) >> (uint(EQ) % 32))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	if o0&16 == 0 {
		EN = iS
		oY = o0
		oZ = ER
		iR = ES
		goto i6
	}
	EX = iS
	EY = o0
	e0 = ER
	o1 = ES
	goto a3
c8:
	WK = int32(*(*uint16)(unsafe.Add(a, uint32(gp)+2)))
	ET = 2
	EU = -1
	EV = EB + WK<<(uint(ET)%32) + cJ&int32(int64(EU<<(uint(iP)%32))^int64(EU))<<(uint(ET)%32)
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(EV)+1)))
	gp = EV
	b3 = b3 - EW
	cJ = int32(uint32(cJ) >> (uint(EW) % 32))
	goto c5
iZ:
	o3 = e0
	iT = o1
	cK = d0
	goto a4
iP:
	iU = dZ + (Ey - bn)
	if uint32(bQ) <= uint32(bn) {
		goto i8
	}
	E6 = bn & 7
	if E6 == 0 {
		goto i9
	}
	iV = 0
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(iV+iU))))
	*(*uint8)(unsafe.Add(a, uint32(iV+X))) = uint8(WO)
	gw = iV + 1
	if E6 != gw {
		iV = gw
		goto ja
	}
	E7 = gw + iU
	E8 = bn - gw
	o8 = gw + X
jb:
	if 4294967288 < uint32(bC-(gu+iN+gs)+X) {
		gA = o8
		goto M
	}
	b4 = o8
	b5 = E7
	E9 = E8
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WP = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(WP)
	Fa = 1
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fa))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fa))) = uint8(WQ)
	Fb = 2
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fb))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fb))) = uint8(WR)
	Fc = 3
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fc))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fc))) = uint8(WS)
	Fd = 4
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fd))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fd))) = uint8(WT)
	Fe = 5
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fe))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fe))) = uint8(WU)
	Ff = 6
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Ff))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Ff))) = uint8(WV)
	Fg = 7
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(b5+Fg))))
	*(*uint8)(unsafe.Add(a, uint32(b4+Fg))) = uint8(WW)
	o9 = 8
	Fh = b4 + o9
	Fi = E9 - o9
	if Fi != 0 {
		b4 = Fh
		b5 = b5 + o9
		E9 = Fi
		goto jc
	}
	gA = Fh
	goto M
i8:
	de = X
	df = iU
	cc = bQ
	goto s
i9:
	E7 = iU
	E8 = bn
	o8 = X
	goto jb
iQ:
	Fj = dZ + (Ez - bn)
	gx = bn - bP
	if uint32(bQ) <= uint32(gx) {
		goto jd
	}
	Fk = gx & 7
	if Fk != 0 {
		goto je
	}
	pa = X
	Fm = Fj
	Fn = gx
jf:
	if uint32(bP+bC-(gu+iN+gs)+X) <= 4294967288 {
		goto jg
	}
	iX = pa
jh:
	pc = bQ - gx
	if uint32(pc) <= uint32(bP) {
		goto ji
	}
	if Eu == 0 {
		goto jj
	}
	pd = iX
	pe = dZ
	Fy = Eu
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	*(*uint8)(unsafe.Add(a, uint32(pd))) = uint8(W6)
	pf = 1
	Fz = pd + pf
	FA = pe + pf
	FB = Fy - pf
	if FB != 0 {
		pd = Fz
		pe = FA
		Fy = FB
		goto jk
	}
	pg = Fz
	FC = FA
	FD = bP & -8
jl:
	if 8 <= uint32(bP) {
		goto jm
	}
	pi = pg
jn:
	de = pi
	df = pi - gv
	cc = pc - bP
	goto s
jd:
	de = X
	df = Fj
	cc = bQ
	goto s
je:
	Fl = dZ + (Ez + bC - oQ - iM) + (X - gu - gs)
	iW = 0
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+Fl))))
	*(*uint8)(unsafe.Add(a, uint32(iW+X))) = uint8(WX)
	gy = iW + 1
	if Fk != gy {
		iW = gy
		goto jo
	}
	pa = gy + X
	Fm = gy + Fl
	Fn = gx - gy
	goto jf
jg:
	b6 = pa
	b7 = Fm
	Fo = Fn
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WY = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(WY)
	Fp = 1
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fp))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fp))) = uint8(WZ)
	Fq = 2
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fq))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fq))) = uint8(W0)
	Fr = 3
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fr))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fr))) = uint8(W1)
	Fs = 4
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fs))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fs))) = uint8(W2)
	Ft = 5
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Ft))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Ft))) = uint8(W3)
	Fu = 6
	W4 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fu))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fu))) = uint8(W4)
	Fv = 7
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Fv))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Fv))) = uint8(W5)
	pb = 8
	Fw = b6 + pb
	Fx = Fo - pb
	if Fx != 0 {
		b6 = Fw
		b7 = b7 + pb
		Fo = Fx
		goto jp
	}
	iX = Fw
	goto jh
ji:
	de = iX
	df = dZ
	cc = pc
	goto s
jj:
	pg = iX
	FC = dZ
	FD = bP
	goto jl
jm:
	b8 = pg
	b9 = FC
	FE = FD
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W7 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(W7)
	FF = 1
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FF))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FF))) = uint8(W8)
	FG = 2
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FG))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FG))) = uint8(W9)
	FH = 3
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FH))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FH))) = uint8(Xa)
	FI = 4
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FI))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FI))) = uint8(Xb)
	FJ = 5
	Xc = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FJ))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FJ))) = uint8(Xc)
	FK = 6
	Xd = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FK))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FK))) = uint8(Xd)
	FL = 7
	Xe = int32(*(*uint8)(unsafe.Add(a, uint32(b9+FL))))
	*(*uint8)(unsafe.Add(a, uint32(b8+FL))) = uint8(Xe)
	ph = 8
	FM = b8 + ph
	FN = FE - ph
	if FN != 0 {
		b8 = FM
		b9 = b9 + ph
		FE = FN
		goto jq
	}
	pi = FM
	goto jn
iR:
	de = X
	df = iY
	cc = bQ
	goto s
iS:
	FP = iY
	FQ = bn
	pj = X
	goto iU
iW:
	F3 = 3
	F4 = (F2 + 1) & F3
	gB = de
	gC = df
	F5 = F4
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xo = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	*(*uint8)(unsafe.Add(a, uint32(gB))) = uint8(Xo)
	pl = 1
	Xp = int32(*(*uint8)(unsafe.Add(a, uint32(gC+pl))))
	*(*uint8)(unsafe.Add(a, uint32(gB+pl))) = uint8(Xp)
	F6 = 2
	Xq = int32(*(*uint8)(unsafe.Add(a, uint32(gC+F6))))
	*(*uint8)(unsafe.Add(a, uint32(gB+F6))) = uint8(Xq)
	F7 = 3
	F8 = gB + F7
	F9 = gC + F7
	Ga = F5 - pl
	if Ga != 0 {
		gB = F8
		gC = F9
		F5 = Ga
		goto jr
	}
	pm = F8
	pn = F9
	po = cc - F4*F3
	goto iX
iB:
	e1 = dQ
	gF = gl
	gG = gm
	e2 = eX
	cf = GI
	pE = GH
	goto iD
iE:
	G8 = 0
	gH = gF
	G9 = GO
	gI = e1
	Ha = gG
	Hb = e2
	i6 = cf
	Hc = pF
	goto iI
iF:
	G3 = gF
	G4 = e1
	G5 = gG
	G6 = GU
	G7 = e2
	pM = GT
	goto iH
iJ:
	Hd = 16205
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = Hd
	aX = V
	aY = cC
	t = i7
	u = gH
	q = Hd
	aZ = W
	v = gI
	w = i8
	ao = cD
	ap = dc
	U = cE
	aq = bC
	a0 = cF
	a1 = cG
	a2 = dR
	a3 = cH
	a4 = dS
	a5 = dT
	a6 = dU
	a7 = cI
	a8 = dV
	a9 = dW
	ba = dX
	bb = dY
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
iK:
	He = 16191
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = He
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))) = -1
	aX = V
	aY = cC
	t = i7
	u = gH
	q = He
	aZ = W
	v = gI
	w = i8
	ao = cD
	ap = dc
	U = cE
	aq = bC
	a0 = cF
	a1 = cG
	a2 = dR
	a3 = cH
	a4 = dS
	a5 = dT
	a6 = dU
	a7 = cI
	a8 = dV
	a9 = dW
	ba = dX
	bb = dY
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
iL:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 16866930
	XR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aX = V
	aY = cC
	t = i7
	u = gH
	q = XR
	aZ = W
	v = gI
	w = i8
	ao = cD
	ap = dc
	U = cE
	aq = bC
	a0 = cF
	a1 = cG
	a2 = dR
	a3 = cH
	a4 = dS
	a5 = dT
	a6 = dU
	a7 = cI
	a8 = dV
	a9 = dW
	ba = dX
	bb = dY
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
cX:
	XS = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	Hx = e3
	Hy = gJ
	Hz = XS
	HA = e4
	HB = ja
	goto c1
cY:
	Hs = gJ
	Ht = e3
	Hu = e4
	p2 = ja
	goto c0
cO:
	e6 = gM
	gV = jb
	gW = jc
	e7 = gL
	ch = HF
	qi = HE
	goto cQ
cR:
	XY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
	qr = gV
	qs = qj
	qt = e6
	H2 = gW
	H3 = e7
	jd = ch
	H4 = HL
	H5 = XY
	goto cV
cS:
	HX = gV
	HY = e7
	HZ = e6
	H0 = gW
	H1 = HR
	qq = HQ
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e5)+24)) = 16867022
	X3 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aX = e5
	aY = gK
	t = H6
	u = qr
	q = X3
	aZ = bo
	v = qt
	w = H7
	ao = gN
	ap = gO
	U = gP
	aq = gQ
	a0 = gR
	a1 = gS
	a2 = p3
	a3 = gT
	a4 = p4
	a5 = p5
	a6 = p6
	a7 = gU
	a8 = p7
	a9 = p8
	ba = p9
	bb = qa
	f = aX
	l = aY
	e = t
	d = u
	F = q
	c = aZ
	g = v
	h = w
	j = ao
	k = ap
	n = U
	o = aq
	p = a0
	i = a1
	E = a2
	r = a3
	aL = a4
	B = a5
	A = a6
	s = a7
	at = a8
	bd = a9
	aP = ba
	be = bb
	goto a
cM:
	if uint32(di) <= uint32(e8) {
		goto js
	}
	qE = e8
	qF = gX
	qG = e9
	qH = je
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qG == 0 {
		goto cA
	}
	Ih = 1
	Ii = qG - Ih
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(qF))))
	Ij = int32(int64(qH) + int64(X4<<(uint(qE)%32)))
	Ik = qF + Ih
	qI = qE + 8
	if uint32(qI) < uint32(di) {
		qE = qI
		qF = Ik
		qG = Ii
		qH = Ij
		goto jt
	}
	Il = Ik
	Im = qI
	In = Ii
	qJ = Ij
ju:
	X5 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[41]))) = di + X5
	X6 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	Io = -1
	*(*int32)(unsafe.Add(a, uint32(dh)+72)) = X6 + qJ&int32(int64(Io<<(uint(di)%32))^int64(Io))
	Ip = Im - di
	Iq = Il
	Ir = In
	Is = int32(uint32(qJ) >> (uint(di) % 32))
	goto cN
js:
	Il = gX
	Im = e8
	In = e9
	qJ = je
	goto ju
cD:
	g8 = qK - IH
	X7 = *(*int32)(unsafe.Add(a, uint32(aM)+48))
	if uint32(g8) <= uint32(X7) {
		goto jv
	}
	X8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	if X8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(fa)+24)) = 16840917
		X9 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
		aX = fa
		aY = gY
		t = gZ
		u = g0
		q = X9
		aZ = aM
		v = g1
		w = g2
		ao = d4
		ap = fb
		U = g3
		aq = fc
		a0 = g4
		a1 = g5
		a2 = jf
		a3 = g6
		a4 = jg
		a5 = jh
		a6 = ji
		a7 = g7
		a8 = jj
		a9 = jk
		ba = jl
		bb = jm
		f = aX
		l = aY
		e = t
		d = u
		F = q
		c = aZ
		g = v
		h = w
		j = ao
		k = ap
		n = U
		o = aq
		p = a0
		i = a1
		E = a2
		r = a3
		aL = a4
		B = a5
		A = a6
		s = a7
		at = a8
		bd = a9
		aP = ba
		be = bb
		goto a
	}
jv:
	qL = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	if uint32(qL) < uint32(g8) {
		goto jw
	}
	Yc = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	qM = g8
	IJ = Yc + (qL - g8)
jx:
	qN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	if uint32(qM) < uint32(qN) {
		goto jy
	}
	IK = qN
jz:
	qO = IJ
	IM = qN
	qP = IK
	goto cE
jw:
	Ya = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	Yb = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	II = g8 - qL
	qM = II
	IJ = Ya + (Yb - II)
	goto jx
jy:
	IK = qM
	goto jz
cF:
	d5 = qP
	goto cG
cH:
	IS = qO
	IT = d5
	qT = fb
	goto cJ
cK:
	ci = IS
	IU = IT
	cj = qT
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(Ye)
	IV = 1
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(ci+IV))))
	*(*uint8)(unsafe.Add(a, uint32(cj+IV))) = uint8(Yf)
	IW = 2
	Yg = int32(*(*uint8)(unsafe.Add(a, uint32(ci+IW))))
	*(*uint8)(unsafe.Add(a, uint32(cj+IW))) = uint8(Yg)
	IX = 3
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(ci+IX))))
	*(*uint8)(unsafe.Add(a, uint32(cj+IX))) = uint8(Yh)
	IY = 4
	Yi = int32(*(*uint8)(unsafe.Add(a, uint32(ci+IY))))
	*(*uint8)(unsafe.Add(a, uint32(cj+IY))) = uint8(Yi)
	IZ = 5
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+IZ))))
	*(*uint8)(unsafe.Add(a, uint32(cj+IZ))) = uint8(Yj)
	I0 = 6
	Yk = int32(*(*uint8)(unsafe.Add(a, uint32(ci+I0))))
	*(*uint8)(unsafe.Add(a, uint32(cj+I0))) = uint8(Yk)
	I1 = 7
	Yl = int32(*(*uint8)(unsafe.Add(a, uint32(ci+I1))))
	*(*uint8)(unsafe.Add(a, uint32(cj+I1))) = uint8(Yl)
	qU = 8
	I2 = cj + qU
	I3 = IU - qU
	if I3 != 0 {
		ci = ci + qU
		IU = I3
		cj = I2
		goto jA
	}
	qV = I2
	goto cL
cs:
	*(*int32)(unsafe.Add(a, uint32(Ja)+16)) = 0
	goto ct
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	jB = rl
	aN = Kh
	d9 = Ki
	jC = rm
	goto S
co:
	bG = jp
	goto cp
cq:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if jq == 0 {
		js = jo
		goto N
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(jq)+16))
	if Jf == 0 {
		js = jo
		goto N
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(jq)+20))
	jr = Yp - jp
	rn = *(*int32)(unsafe.Add(a, uint32(jq)+24))
	if uint32(rn) <= uint32(jr) {
		js = jo
		goto N
	}
	if uint32(rn) < uint32(jr+bG) {
		goto jB
	}
	ro = bG
jC:
	if ro != 0 {
		goto jD
	}
jE:
	Yq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	js = Yq
N:
	if js&512 == 0 {
		goto a5
	}
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Yr&4 == 0 {
		goto a5
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cN = 0
	if bc == cN {
		goto jF
	}
	jt = Ys ^ -1
	if 23 <= uint32(bG) {
		goto jG
	}
	ru = jt
	rv = bc
	jz = bG
jH:
	if 8 <= uint32(jz) {
		goto jI
	}
	jA = ru
	dk = rv
	dl = jz
jJ:
	if dl == 0 {
		dm = jA
		goto m
	}
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ZG = *(*int32)(unsafe.Add(a, uint32((ZF^jA)&255<<2)+uint32(_consts[43])))
	ry = ZG ^ int32(uint32(jA)>>8)
	if dl == 1 {
		dm = ry
		goto m
	}
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	Kd = 2
	ZI = *(*int32)(unsafe.Add(a, uint32((ZH^ry)&255<<(uint(Kd)%32))+uint32(_consts[43])))
	rz = ZI ^ int32(uint32(ry)>>8)
	if dl == Kd {
		dm = rz
		goto m
	}
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
	ZK = *(*int32)(unsafe.Add(a, uint32((ZJ^rz)&255<<2)+uint32(_consts[43])))
	rA = ZK ^ int32(uint32(rz)>>8)
	if dl == 3 {
		dm = rA
		goto m
	}
	ZL = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+3)))
	ZM = *(*int32)(unsafe.Add(a, uint32((ZL^rA)&255<<2)+uint32(_consts[43])))
	rB = ZM ^ int32(uint32(rA)>>8)
	if dl == 4 {
		dm = rB
		goto m
	}
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	ZO = *(*int32)(unsafe.Add(a, uint32((ZN^rB)&255<<2)+uint32(_consts[43])))
	rC = ZO ^ int32(uint32(rB)>>8)
	if dl == 5 {
		dm = rC
		goto m
	}
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+5)))
	ZQ = *(*int32)(unsafe.Add(a, uint32((ZP^rC)&255<<2)+uint32(_consts[43])))
	rD = ZQ ^ int32(uint32(rC)>>8)
	if dl == 6 {
		dm = rD
		goto m
	}
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+6)))
	ZS = *(*int32)(unsafe.Add(a, uint32((ZR^rD)&255<<2)+uint32(_consts[43])))
	dm = ZS ^ int32(uint32(rD)>>8)
m:
	Ke = dm ^ -1
jK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Ke
a5:
	ZT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Kf = ZT - bG
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Kf
	rE = bc + bG
	Kg = Kf
	rF = fd - bG
	goto cr
jB:
	ro = rn - jr
	goto jC
jD:
	base.MemoryCopy(m, jr+Jf, bc, ro)
	goto jE
jF:
	Ke = 0
	goto jK
jG:
	if bc&3 == 0 {
		fe = jt
		d6 = bc
		ff = bG
		goto x
	}
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	Yu = *(*int32)(unsafe.Add(a, uint32((Yt^jt)&255<<2)+uint32(_consts[43])))
	rp = Yu ^ int32(uint32(jt)>>8)
	Jg = 1
	Jh = bc + Jg
	Ji = bG - Jg
	if Ji == 0 {
		goto a6
	}
	if Jh&3 == 0 {
		goto a6
	}
	Yv = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	rq = 2
	Yw = *(*int32)(unsafe.Add(a, uint32((Yv^rp)&255<<(uint(rq)%32))+uint32(_consts[43])))
	rr = Yw ^ int32(uint32(rp)>>8)
	Jj = bc + rq
	Jk = bG - rq
	if Jk == 0 {
		goto a7
	}
	if Jj&3 == 0 {
		goto a7
	}
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	Yy = *(*int32)(unsafe.Add(a, uint32((Yx^rr)&255<<2)+uint32(_consts[43])))
	rs = Yy ^ int32(uint32(rr)>>8)
	Jl = 3
	Jm = bc + Jl
	Jn = bG - Jl
	if Jn == 0 {
		goto a8
	}
	if Jm&3 == 0 {
		goto a8
	}
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+3)))
	YA = *(*int32)(unsafe.Add(a, uint32((Yz^rs)&255<<2)+uint32(_consts[43])))
	Jo = 4
	fe = YA ^ int32(uint32(rs)>>8)
	d6 = bc + Jo
	ff = bG - Jo
x:
	rt = base.I32_div_u_s(ff, int32(20))
	Jp = rt - 1
	if Jp == 0 {
		goto jL
	}
	Jq = fe
	d7 = d6
	Jr = cN
	Js = cN
	Jt = cN
	Ju = cN
	Jv = Jp
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YB = *(*int32)(unsafe.Add(a, uint32(d7)))
	ju = YB ^ Jq
	g9 = 22
	bp = 1020
	YC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(g9)%32))&bp)+uint32(_consts[44])))
	ha = 14
	YD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(ha)%32))&bp)+uint32(_consts[45])))
	hb = 6
	YE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(hb)%32))&bp)+uint32(_consts[46])))
	hc = 255
	hd = 2
	YF = *(*int32)(unsafe.Add(a, uint32(ju&hc<<(uint(hd)%32))+uint32(_consts[47])))
	Jw = YC ^ (YD ^ (YE ^ YF))
	YG = *(*int32)(unsafe.Add(a, uint32(d7+16)))
	jv = YG ^ Ju
	YH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(g9)%32))&bp)+uint32(_consts[44])))
	YI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(ha)%32))&bp)+uint32(_consts[45])))
	YJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(hb)%32))&bp)+uint32(_consts[46])))
	YK = *(*int32)(unsafe.Add(a, uint32(jv&hc<<(uint(hd)%32))+uint32(_consts[47])))
	Jx = YH ^ (YI ^ (YJ ^ YK))
	YL = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	jw = YL ^ Jt
	YM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(g9)%32))&bp)+uint32(_consts[44])))
	YN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(ha)%32))&bp)+uint32(_consts[45])))
	YO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(hb)%32))&bp)+uint32(_consts[46])))
	YP = *(*int32)(unsafe.Add(a, uint32(jw&hc<<(uint(hd)%32))+uint32(_consts[47])))
	Jy = YM ^ (YN ^ (YO ^ YP))
	YQ = *(*int32)(unsafe.Add(a, uint32(d7+8)))
	jx = YQ ^ Jr
	YR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(g9)%32))&bp)+uint32(_consts[44])))
	YS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(ha)%32))&bp)+uint32(_consts[45])))
	YT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(hb)%32))&bp)+uint32(_consts[46])))
	YU = *(*int32)(unsafe.Add(a, uint32(jx&hc<<(uint(hd)%32))+uint32(_consts[47])))
	Jz = YR ^ (YS ^ (YT ^ YU))
	YV = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	jy = YV ^ Js
	YW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(g9)%32))&bp)+uint32(_consts[44])))
	YX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(ha)%32))&bp)+uint32(_consts[45])))
	YY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(hb)%32))&bp)+uint32(_consts[46])))
	YZ = *(*int32)(unsafe.Add(a, uint32(jy&hc<<(uint(hd)%32))+uint32(_consts[47])))
	JA = YW ^ (YX ^ (YY ^ YZ))
	JB = Jv - 1
	if JB != 0 {
		Jq = Jw
		d7 = d7 + 20
		Jr = Jz
		Js = JA
		Jt = Jy
		Ju = Jx
		Jv = JB
		goto jM
	}
	JC = 20
	JD = Jw
	d8 = d6 + rt*JC - JC
	JE = Jz
	JF = JA
	JG = Jy
	JH = Jx
jN:
	Y0 = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	Y1 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	Y2 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	Y3 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	Y4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	JI = Y4 ^ JD
	ay = 8
	az = 255
	aA = 2
	Y5 = *(*int32)(unsafe.Add(a, uint32(JI&az<<(uint(aA)%32))+uint32(_consts[43])))
	JJ = int32(uint32(JI)>>(uint(ay)%32)) ^ Y5
	Y6 = *(*int32)(unsafe.Add(a, uint32(JJ&az<<(uint(aA)%32))+uint32(_consts[43])))
	JK = int32(uint32(JJ)>>(uint(ay)%32)) ^ Y6
	Y7 = *(*int32)(unsafe.Add(a, uint32(JK&az<<(uint(aA)%32))+uint32(_consts[43])))
	JL = int32(uint32(JK)>>(uint(ay)%32)) ^ Y7
	Y8 = *(*int32)(unsafe.Add(a, uint32(JL&az<<(uint(aA)%32))+uint32(_consts[43])))
	JM = Y3 ^ (Y8 ^ JF) ^ int32(uint32(JL)>>(uint(ay)%32))
	Y9 = *(*int32)(unsafe.Add(a, uint32(JM&az<<(uint(aA)%32))+uint32(_consts[43])))
	JN = int32(uint32(JM)>>(uint(ay)%32)) ^ Y9
	Za = *(*int32)(unsafe.Add(a, uint32(JN&az<<(uint(aA)%32))+uint32(_consts[43])))
	JO = int32(uint32(JN)>>(uint(ay)%32)) ^ Za
	Zb = *(*int32)(unsafe.Add(a, uint32(JO&az<<(uint(aA)%32))+uint32(_consts[43])))
	JP = int32(uint32(JO)>>(uint(ay)%32)) ^ Zb
	Zc = *(*int32)(unsafe.Add(a, uint32(JP&az<<(uint(aA)%32))+uint32(_consts[43])))
	JQ = Y2 ^ (Zc ^ JE) ^ int32(uint32(JP)>>(uint(ay)%32))
	Zd = *(*int32)(unsafe.Add(a, uint32(JQ&az<<(uint(aA)%32))+uint32(_consts[43])))
	JR = int32(uint32(JQ)>>(uint(ay)%32)) ^ Zd
	Ze = *(*int32)(unsafe.Add(a, uint32(JR&az<<(uint(aA)%32))+uint32(_consts[43])))
	JS = int32(uint32(JR)>>(uint(ay)%32)) ^ Ze
	Zf = *(*int32)(unsafe.Add(a, uint32(JS&az<<(uint(aA)%32))+uint32(_consts[43])))
	JT = int32(uint32(JS)>>(uint(ay)%32)) ^ Zf
	Zg = *(*int32)(unsafe.Add(a, uint32(JT&az<<(uint(aA)%32))+uint32(_consts[43])))
	JU = Y1 ^ (Zg ^ JG) ^ int32(uint32(JT)>>(uint(ay)%32))
	Zh = *(*int32)(unsafe.Add(a, uint32(JU&az<<(uint(aA)%32))+uint32(_consts[43])))
	JV = int32(uint32(JU)>>(uint(ay)%32)) ^ Zh
	Zi = *(*int32)(unsafe.Add(a, uint32(JV&az<<(uint(aA)%32))+uint32(_consts[43])))
	JW = int32(uint32(JV)>>(uint(ay)%32)) ^ Zi
	Zj = *(*int32)(unsafe.Add(a, uint32(JW&az<<(uint(aA)%32))+uint32(_consts[43])))
	JX = int32(uint32(JW)>>(uint(ay)%32)) ^ Zj
	Zk = *(*int32)(unsafe.Add(a, uint32(JX&az<<(uint(aA)%32))+uint32(_consts[43])))
	JY = Y0 ^ (Zk ^ JH) ^ int32(uint32(JX)>>(uint(ay)%32))
	Zl = *(*int32)(unsafe.Add(a, uint32(JY&az<<(uint(aA)%32))+uint32(_consts[43])))
	JZ = int32(uint32(JY)>>(uint(ay)%32)) ^ Zl
	Zm = *(*int32)(unsafe.Add(a, uint32(JZ&az<<(uint(aA)%32))+uint32(_consts[43])))
	J0 = int32(uint32(JZ)>>(uint(ay)%32)) ^ Zm
	Zn = *(*int32)(unsafe.Add(a, uint32(J0&az<<(uint(aA)%32))+uint32(_consts[43])))
	J1 = int32(uint32(J0)>>(uint(ay)%32)) ^ Zn
	Zo = *(*int32)(unsafe.Add(a, uint32(J1&az<<(uint(aA)%32))+uint32(_consts[43])))
	ru = int32(uint32(J1)>>(uint(ay)%32)) ^ Zo
	rv = d8 + 20
	jz = ff + rt*-20
	goto jH
a6:
	fe = rp
	d6 = Jh
	ff = Ji
	goto x
a7:
	fe = rr
	d6 = Jj
	ff = Jk
	goto x
a8:
	fe = rs
	d6 = Jm
	ff = Jn
	goto x
jL:
	JD = fe
	d8 = d6
	JE = cN
	JF = cN
	JG = cN
	JH = cN
	goto jN
jI:
	rw = ru
	ck = rv
	J2 = jz
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zp = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	dj = 255
	cO = 2
	Zq = *(*int32)(unsafe.Add(a, uint32((Zp^rw)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	cl = 8
	J3 = Zq ^ int32(uint32(rw)>>(uint(cl)%32))
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(ck+1))))
	Zs = *(*int32)(unsafe.Add(a, uint32((Zr^J3)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J4 = int32(uint32(J3)>>(uint(cl)%32)) ^ Zs
	Zt = int32(*(*uint8)(unsafe.Add(a, uint32(ck+cO))))
	Zu = *(*int32)(unsafe.Add(a, uint32((Zt^J4)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J5 = int32(uint32(J4)>>(uint(cl)%32)) ^ Zu
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(ck+3))))
	Zw = *(*int32)(unsafe.Add(a, uint32((Zv^J5)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J6 = int32(uint32(J5)>>(uint(cl)%32)) ^ Zw
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(ck+4))))
	Zy = *(*int32)(unsafe.Add(a, uint32((Zx^J6)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J7 = int32(uint32(J6)>>(uint(cl)%32)) ^ Zy
	Zz = int32(*(*uint8)(unsafe.Add(a, uint32(ck+5))))
	ZA = *(*int32)(unsafe.Add(a, uint32((Zz^J7)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J8 = int32(uint32(J7)>>(uint(cl)%32)) ^ ZA
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(ck+6))))
	ZC = *(*int32)(unsafe.Add(a, uint32((ZB^J8)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	J9 = int32(uint32(J8)>>(uint(cl)%32)) ^ ZC
	Ka = 7
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(ck+Ka))))
	ZE = *(*int32)(unsafe.Add(a, uint32((ZD^J9)&dj<<(uint(cO)%32))+uint32(_consts[43])))
	Kb = int32(uint32(J9)>>(uint(cl)%32)) ^ ZE
	Kc = ck + cl
	rx = J2 - cl
	if uint32(Ka) < uint32(rx) {
		rw = Kb
		ck = Kc
		J2 = rx
		goto jO
	}
	jA = Kb
	dk = Kc
	dl = rx
	goto jJ
cn:
	if d9 == 0 {
		Y = f
		Z = l
		aa = jB
		ab = aN
		ac = c
		ad = jC
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	rG = 0
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(aN+rG))))
	rI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if rI == 0 {
		goto O
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(rI)+28))
	if Kj == 0 {
		goto O
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ZV = *(*int32)(unsafe.Add(a, uint32(rI)+32))
	if uint32(ZV) <= uint32(rJ) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = rJ + 1
	*(*uint8)(unsafe.Add(a, uint32(Kj+rJ))) = uint8(rH)
O:
	bJ = rG + 1
	if base.B2i32(rH&255 != 0)&base.B2i32(uint32(bJ) < uint32(d9)) != 0 {
		rG = bJ
		goto jP
	}
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if ZW&2 == 0 {
		goto a9
	}
	ZX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ZX&4 == 0 {
		goto a9
	}
	ZY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cP = 0
	if aN == cP {
		goto jQ
	}
	jD = ZY ^ -1
	if 23 <= uint32(bJ) {
		goto jR
	}
	rP = jD
	rQ = aN
	jJ = bJ
jS:
	if 8 <= uint32(jJ) {
		goto jT
	}
	jK = rP
	do = rQ
	dp = jJ
jU:
	if dp == 0 {
		dq = jK
		goto n
	}
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	abc = *(*int32)(unsafe.Add(a, uint32((abb^jK)&255<<2)+uint32(_consts[43])))
	rT = abc ^ int32(uint32(jK)>>8)
	if dp == 1 {
		dq = rT
		goto n
	}
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(do)+1)))
	Lh = 2
	abe = *(*int32)(unsafe.Add(a, uint32((abd^rT)&255<<(uint(Lh)%32))+uint32(_consts[43])))
	rU = abe ^ int32(uint32(rT)>>8)
	if dp == Lh {
		dq = rU
		goto n
	}
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(do)+2)))
	abg = *(*int32)(unsafe.Add(a, uint32((abf^rU)&255<<2)+uint32(_consts[43])))
	rV = abg ^ int32(uint32(rU)>>8)
	if dp == 3 {
		dq = rV
		goto n
	}
	abh = int32(*(*uint8)(unsafe.Add(a, uint32(do)+3)))
	abi = *(*int32)(unsafe.Add(a, uint32((abh^rV)&255<<2)+uint32(_consts[43])))
	rW = abi ^ int32(uint32(rV)>>8)
	if dp == 4 {
		dq = rW
		goto n
	}
	abj = int32(*(*uint8)(unsafe.Add(a, uint32(do)+4)))
	abk = *(*int32)(unsafe.Add(a, uint32((abj^rW)&255<<2)+uint32(_consts[43])))
	rX = abk ^ int32(uint32(rW)>>8)
	if dp == 5 {
		dq = rX
		goto n
	}
	abl = int32(*(*uint8)(unsafe.Add(a, uint32(do)+5)))
	abm = *(*int32)(unsafe.Add(a, uint32((abl^rX)&255<<2)+uint32(_consts[43])))
	rY = abm ^ int32(uint32(rX)>>8)
	if dp == 6 {
		dq = rY
		goto n
	}
	abn = int32(*(*uint8)(unsafe.Add(a, uint32(do)+6)))
	abo = *(*int32)(unsafe.Add(a, uint32((abn^rY)&255<<2)+uint32(_consts[43])))
	dq = abo ^ int32(uint32(rY)>>8)
n:
	Li = dq ^ -1
jV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Li
a9:
	if rH&255 == 0 {
		goto jW
	}
	C = f
	J = l
	K = jB
	L = aN + bJ
	D = c
	N = n
	G = d9 - bJ
	O = jC
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
jQ:
	Li = 0
	goto jV
jR:
	if aN&3 == 0 {
		fg = jD
		ea = aN
		fh = bJ
		goto y
	}
	ZZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	Z0 = *(*int32)(unsafe.Add(a, uint32((ZZ^jD)&255<<2)+uint32(_consts[43])))
	rK = Z0 ^ int32(uint32(jD)>>8)
	Kk = 1
	Kl = aN + Kk
	Km = bJ - Kk
	if Km == 0 {
		goto ba
	}
	if Kl&3 == 0 {
		goto ba
	}
	Z1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	rL = 2
	Z2 = *(*int32)(unsafe.Add(a, uint32((Z1^rK)&255<<(uint(rL)%32))+uint32(_consts[43])))
	rM = Z2 ^ int32(uint32(rK)>>8)
	Kn = aN + rL
	Ko = bJ - rL
	if Ko == 0 {
		goto bb
	}
	if Kn&3 == 0 {
		goto bb
	}
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	Z4 = *(*int32)(unsafe.Add(a, uint32((Z3^rM)&255<<2)+uint32(_consts[43])))
	rN = Z4 ^ int32(uint32(rM)>>8)
	Kp = 3
	Kq = aN + Kp
	Kr = bJ - Kp
	if Kr == 0 {
		goto bc
	}
	if Kq&3 == 0 {
		goto bc
	}
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	Z6 = *(*int32)(unsafe.Add(a, uint32((Z5^rN)&255<<2)+uint32(_consts[43])))
	Ks = 4
	fg = Z6 ^ int32(uint32(rN)>>8)
	ea = aN + Ks
	fh = bJ - Ks
y:
	rO = base.I32_div_u_s(fh, int32(20))
	Kt = rO - 1
	if Kt == 0 {
		goto jX
	}
	Ku = fg
	eb = ea
	Kv = cP
	Kw = cP
	Kx = cP
	Ky = cP
	Kz = Kt
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(eb)))
	jE = Z7 ^ Ku
	he = 22
	bq = 1020
	Z8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(he)%32))&bq)+uint32(_consts[44])))
	hf = 14
	Z9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(hf)%32))&bq)+uint32(_consts[45])))
	hg = 6
	aaa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(hg)%32))&bq)+uint32(_consts[46])))
	hh = 255
	hi = 2
	aab = *(*int32)(unsafe.Add(a, uint32(jE&hh<<(uint(hi)%32))+uint32(_consts[47])))
	KA = Z8 ^ (Z9 ^ (aaa ^ aab))
	aac = *(*int32)(unsafe.Add(a, uint32(eb+16)))
	jF = aac ^ Ky
	aad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(he)%32))&bq)+uint32(_consts[44])))
	aae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(hf)%32))&bq)+uint32(_consts[45])))
	aaf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(hg)%32))&bq)+uint32(_consts[46])))
	aag = *(*int32)(unsafe.Add(a, uint32(jF&hh<<(uint(hi)%32))+uint32(_consts[47])))
	KB = aad ^ (aae ^ (aaf ^ aag))
	aah = *(*int32)(unsafe.Add(a, uint32(eb+12)))
	jG = aah ^ Kx
	aai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(he)%32))&bq)+uint32(_consts[44])))
	aaj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(hf)%32))&bq)+uint32(_consts[45])))
	aak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(hg)%32))&bq)+uint32(_consts[46])))
	aal = *(*int32)(unsafe.Add(a, uint32(jG&hh<<(uint(hi)%32))+uint32(_consts[47])))
	KC = aai ^ (aaj ^ (aak ^ aal))
	aam = *(*int32)(unsafe.Add(a, uint32(eb+8)))
	jH = aam ^ Kv
	aan = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(he)%32))&bq)+uint32(_consts[44])))
	aao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(hf)%32))&bq)+uint32(_consts[45])))
	aap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(hg)%32))&bq)+uint32(_consts[46])))
	aaq = *(*int32)(unsafe.Add(a, uint32(jH&hh<<(uint(hi)%32))+uint32(_consts[47])))
	KD = aan ^ (aao ^ (aap ^ aaq))
	aar = *(*int32)(unsafe.Add(a, uint32(eb+4)))
	jI = aar ^ Kw
	aas = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(he)%32))&bq)+uint32(_consts[44])))
	aat = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(hf)%32))&bq)+uint32(_consts[45])))
	aau = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(hg)%32))&bq)+uint32(_consts[46])))
	aav = *(*int32)(unsafe.Add(a, uint32(jI&hh<<(uint(hi)%32))+uint32(_consts[47])))
	KE = aas ^ (aat ^ (aau ^ aav))
	KF = Kz - 1
	if KF != 0 {
		Ku = KA
		eb = eb + 20
		Kv = KD
		Kw = KE
		Kx = KC
		Ky = KB
		Kz = KF
		goto jY
	}
	KG = 20
	KH = KA
	ec = ea + rO*KG - KG
	KI = KD
	KJ = KE
	KK = KC
	KL = KB
jZ:
	aaw = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	aax = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	aay = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	aaz = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	aaA = *(*int32)(unsafe.Add(a, uint32(ec)))
	KM = aaA ^ KH
	aB = 8
	aC = 255
	aD = 2
	aaB = *(*int32)(unsafe.Add(a, uint32(KM&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KN = int32(uint32(KM)>>(uint(aB)%32)) ^ aaB
	aaC = *(*int32)(unsafe.Add(a, uint32(KN&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KO = int32(uint32(KN)>>(uint(aB)%32)) ^ aaC
	aaD = *(*int32)(unsafe.Add(a, uint32(KO&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KP = int32(uint32(KO)>>(uint(aB)%32)) ^ aaD
	aaE = *(*int32)(unsafe.Add(a, uint32(KP&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KQ = aaz ^ (aaE ^ KJ) ^ int32(uint32(KP)>>(uint(aB)%32))
	aaF = *(*int32)(unsafe.Add(a, uint32(KQ&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KR = int32(uint32(KQ)>>(uint(aB)%32)) ^ aaF
	aaG = *(*int32)(unsafe.Add(a, uint32(KR&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KS = int32(uint32(KR)>>(uint(aB)%32)) ^ aaG
	aaH = *(*int32)(unsafe.Add(a, uint32(KS&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KT = int32(uint32(KS)>>(uint(aB)%32)) ^ aaH
	aaI = *(*int32)(unsafe.Add(a, uint32(KT&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KU = aay ^ (aaI ^ KI) ^ int32(uint32(KT)>>(uint(aB)%32))
	aaJ = *(*int32)(unsafe.Add(a, uint32(KU&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KV = int32(uint32(KU)>>(uint(aB)%32)) ^ aaJ
	aaK = *(*int32)(unsafe.Add(a, uint32(KV&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KW = int32(uint32(KV)>>(uint(aB)%32)) ^ aaK
	aaL = *(*int32)(unsafe.Add(a, uint32(KW&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KX = int32(uint32(KW)>>(uint(aB)%32)) ^ aaL
	aaM = *(*int32)(unsafe.Add(a, uint32(KX&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KY = aax ^ (aaM ^ KK) ^ int32(uint32(KX)>>(uint(aB)%32))
	aaN = *(*int32)(unsafe.Add(a, uint32(KY&aC<<(uint(aD)%32))+uint32(_consts[43])))
	KZ = int32(uint32(KY)>>(uint(aB)%32)) ^ aaN
	aaO = *(*int32)(unsafe.Add(a, uint32(KZ&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K0 = int32(uint32(KZ)>>(uint(aB)%32)) ^ aaO
	aaP = *(*int32)(unsafe.Add(a, uint32(K0&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K1 = int32(uint32(K0)>>(uint(aB)%32)) ^ aaP
	aaQ = *(*int32)(unsafe.Add(a, uint32(K1&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K2 = aaw ^ (aaQ ^ KL) ^ int32(uint32(K1)>>(uint(aB)%32))
	aaR = *(*int32)(unsafe.Add(a, uint32(K2&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K3 = int32(uint32(K2)>>(uint(aB)%32)) ^ aaR
	aaS = *(*int32)(unsafe.Add(a, uint32(K3&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K4 = int32(uint32(K3)>>(uint(aB)%32)) ^ aaS
	aaT = *(*int32)(unsafe.Add(a, uint32(K4&aC<<(uint(aD)%32))+uint32(_consts[43])))
	K5 = int32(uint32(K4)>>(uint(aB)%32)) ^ aaT
	aaU = *(*int32)(unsafe.Add(a, uint32(K5&aC<<(uint(aD)%32))+uint32(_consts[43])))
	rP = int32(uint32(K5)>>(uint(aB)%32)) ^ aaU
	rQ = ec + 20
	jJ = fh + rO*-20
	goto jS
ba:
	fg = rK
	ea = Kl
	fh = Km
	goto y
bb:
	fg = rM
	ea = Kn
	fh = Ko
	goto y
bc:
	fg = rN
	ea = Kq
	fh = Kr
	goto y
jX:
	KH = fg
	ec = ea
	KI = cP
	KJ = cP
	KK = cP
	KL = cP
	goto jZ
jT:
	rR = rP
	cm = rQ
	K6 = jJ
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaV = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	dn = 255
	cQ = 2
	aaW = *(*int32)(unsafe.Add(a, uint32((aaV^rR)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	cn = 8
	K7 = aaW ^ int32(uint32(rR)>>(uint(cn)%32))
	aaX = int32(*(*uint8)(unsafe.Add(a, uint32(cm+1))))
	aaY = *(*int32)(unsafe.Add(a, uint32((aaX^K7)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	K8 = int32(uint32(K7)>>(uint(cn)%32)) ^ aaY
	aaZ = int32(*(*uint8)(unsafe.Add(a, uint32(cm+cQ))))
	aa0 = *(*int32)(unsafe.Add(a, uint32((aaZ^K8)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	K9 = int32(uint32(K8)>>(uint(cn)%32)) ^ aa0
	aa1 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+3))))
	aa2 = *(*int32)(unsafe.Add(a, uint32((aa1^K9)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	La = int32(uint32(K9)>>(uint(cn)%32)) ^ aa2
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+4))))
	aa4 = *(*int32)(unsafe.Add(a, uint32((aa3^La)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	Lb = int32(uint32(La)>>(uint(cn)%32)) ^ aa4
	aa5 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+5))))
	aa6 = *(*int32)(unsafe.Add(a, uint32((aa5^Lb)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	Lc = int32(uint32(Lb)>>(uint(cn)%32)) ^ aa6
	aa7 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+6))))
	aa8 = *(*int32)(unsafe.Add(a, uint32((aa7^Lc)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	Ld = int32(uint32(Lc)>>(uint(cn)%32)) ^ aa8
	Le = 7
	aa9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+Le))))
	aba = *(*int32)(unsafe.Add(a, uint32((aa9^Ld)&dn<<(uint(cQ)%32))+uint32(_consts[43])))
	Lf = int32(uint32(Ld)>>(uint(cn)%32)) ^ aba
	Lg = cm + cn
	rS = K6 - cn
	if uint32(Le) < uint32(rS) {
		rR = Lf
		cm = Lg
		K6 = rS
		goto j0
	}
	jK = Lf
	do = Lg
	dp = rS
	goto jU
jW:
	rZ = aN + bJ
	r0 = d9 - bJ
	goto ai
cm:
	if ed == 0 {
		Y = f
		Z = l
		aa = jL
		ab = aO
		ac = c
		ad = jM
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	r1 = 0
j1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+r1))))
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r3 == 0 {
		goto P
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(r3)+36))
	if Lk == 0 {
		goto P
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	abq = *(*int32)(unsafe.Add(a, uint32(r3)+40))
	if uint32(abq) <= uint32(r4) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r4 + 1
	*(*uint8)(unsafe.Add(a, uint32(Lk+r4))) = uint8(r2)
P:
	bK = r1 + 1
	if base.B2i32(r2&255 != 0)&base.B2i32(uint32(bK) < uint32(ed)) != 0 {
		r1 = bK
		goto j1
	}
	abr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if abr&2 == 0 {
		goto bd
	}
	abs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if abs&4 == 0 {
		goto bd
	}
	abt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = 0
	if aO == cR {
		goto j2
	}
	jN = abt ^ -1
	if 23 <= uint32(bK) {
		goto j3
	}
	sa = jN
	sb = aO
	jT = bK
j4:
	if 8 <= uint32(jT) {
		goto j5
	}
	jU = sa
	ds = sb
	dt = jT
j6:
	if dt == 0 {
		du = jU
		goto o
	}
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	acH = *(*int32)(unsafe.Add(a, uint32((acG^jU)&255<<2)+uint32(_consts[43])))
	se = acH ^ int32(uint32(jU)>>8)
	if dt == 1 {
		du = se
		goto o
	}
	acI = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+1)))
	Mo = 2
	acJ = *(*int32)(unsafe.Add(a, uint32((acI^se)&255<<(uint(Mo)%32))+uint32(_consts[43])))
	sf = acJ ^ int32(uint32(se)>>8)
	if dt == Mo {
		du = sf
		goto o
	}
	acK = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+2)))
	acL = *(*int32)(unsafe.Add(a, uint32((acK^sf)&255<<2)+uint32(_consts[43])))
	sg = acL ^ int32(uint32(sf)>>8)
	if dt == 3 {
		du = sg
		goto o
	}
	acM = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+3)))
	acN = *(*int32)(unsafe.Add(a, uint32((acM^sg)&255<<2)+uint32(_consts[43])))
	sh = acN ^ int32(uint32(sg)>>8)
	if dt == 4 {
		du = sh
		goto o
	}
	acO = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+4)))
	acP = *(*int32)(unsafe.Add(a, uint32((acO^sh)&255<<2)+uint32(_consts[43])))
	si = acP ^ int32(uint32(sh)>>8)
	if dt == 5 {
		du = si
		goto o
	}
	acQ = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+5)))
	acR = *(*int32)(unsafe.Add(a, uint32((acQ^si)&255<<2)+uint32(_consts[43])))
	sj = acR ^ int32(uint32(si)>>8)
	if dt == 6 {
		du = sj
		goto o
	}
	acS = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+6)))
	acT = *(*int32)(unsafe.Add(a, uint32((acS^sj)&255<<2)+uint32(_consts[43])))
	du = acT ^ int32(uint32(sj)>>8)
o:
	Mp = du ^ -1
j7:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Mp
bd:
	if r2&255 == 0 {
		goto j8
	}
	C = f
	J = l
	K = jL
	L = aO + bK
	D = c
	N = n
	G = ed - bK
	O = jM
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
j2:
	Mp = 0
	goto j7
j3:
	if aO&3 == 0 {
		fi = jN
		ee = aO
		fj = bK
		goto z
	}
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	abv = *(*int32)(unsafe.Add(a, uint32((abu^jN)&255<<2)+uint32(_consts[43])))
	r5 = abv ^ int32(uint32(jN)>>8)
	Ll = 1
	Lm = aO + Ll
	Ln = bK - Ll
	if Ln == 0 {
		goto be
	}
	if Lm&3 == 0 {
		goto be
	}
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	r6 = 2
	abx = *(*int32)(unsafe.Add(a, uint32((abw^r5)&255<<(uint(r6)%32))+uint32(_consts[43])))
	r7 = abx ^ int32(uint32(r5)>>8)
	Lo = aO + r6
	Lp = bK - r6
	if Lp == 0 {
		goto bf
	}
	if Lo&3 == 0 {
		goto bf
	}
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	abz = *(*int32)(unsafe.Add(a, uint32((aby^r7)&255<<2)+uint32(_consts[43])))
	r8 = abz ^ int32(uint32(r7)>>8)
	Lq = 3
	Lr = aO + Lq
	Ls = bK - Lq
	if Ls == 0 {
		goto bg
	}
	if Lr&3 == 0 {
		goto bg
	}
	abA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	abB = *(*int32)(unsafe.Add(a, uint32((abA^r8)&255<<2)+uint32(_consts[43])))
	Lt = 4
	fi = abB ^ int32(uint32(r8)>>8)
	ee = aO + Lt
	fj = bK - Lt
z:
	r9 = base.I32_div_u_s(fj, int32(20))
	Lu = r9 - 1
	if Lu == 0 {
		goto j9
	}
	Lv = fi
	ef = ee
	Lw = cR
	Lx = cR
	Ly = cR
	Lz = cR
	LA = Lu
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abC = *(*int32)(unsafe.Add(a, uint32(ef)))
	jO = abC ^ Lv
	hj = 22
	br = 1020
	abD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(hj)%32))&br)+uint32(_consts[44])))
	hk = 14
	abE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(hk)%32))&br)+uint32(_consts[45])))
	hl = 6
	abF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(hl)%32))&br)+uint32(_consts[46])))
	hm = 255
	hn = 2
	abG = *(*int32)(unsafe.Add(a, uint32(jO&hm<<(uint(hn)%32))+uint32(_consts[47])))
	LB = abD ^ (abE ^ (abF ^ abG))
	abH = *(*int32)(unsafe.Add(a, uint32(ef+16)))
	jP = abH ^ Lz
	abI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(hj)%32))&br)+uint32(_consts[44])))
	abJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(hk)%32))&br)+uint32(_consts[45])))
	abK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(hl)%32))&br)+uint32(_consts[46])))
	abL = *(*int32)(unsafe.Add(a, uint32(jP&hm<<(uint(hn)%32))+uint32(_consts[47])))
	LC = abI ^ (abJ ^ (abK ^ abL))
	abM = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	jQ = abM ^ Ly
	abN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(hj)%32))&br)+uint32(_consts[44])))
	abO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(hk)%32))&br)+uint32(_consts[45])))
	abP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(hl)%32))&br)+uint32(_consts[46])))
	abQ = *(*int32)(unsafe.Add(a, uint32(jQ&hm<<(uint(hn)%32))+uint32(_consts[47])))
	LD = abN ^ (abO ^ (abP ^ abQ))
	abR = *(*int32)(unsafe.Add(a, uint32(ef+8)))
	jR = abR ^ Lw
	abS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(hj)%32))&br)+uint32(_consts[44])))
	abT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(hk)%32))&br)+uint32(_consts[45])))
	abU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(hl)%32))&br)+uint32(_consts[46])))
	abV = *(*int32)(unsafe.Add(a, uint32(jR&hm<<(uint(hn)%32))+uint32(_consts[47])))
	LE = abS ^ (abT ^ (abU ^ abV))
	abW = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	jS = abW ^ Lx
	abX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(hj)%32))&br)+uint32(_consts[44])))
	abY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(hk)%32))&br)+uint32(_consts[45])))
	abZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(hl)%32))&br)+uint32(_consts[46])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(jS&hm<<(uint(hn)%32))+uint32(_consts[47])))
	LF = abX ^ (abY ^ (abZ ^ ab0))
	LG = LA - 1
	if LG != 0 {
		Lv = LB
		ef = ef + 20
		Lw = LE
		Lx = LF
		Ly = LD
		Lz = LC
		LA = LG
		goto ka
	}
	LH = 20
	LI = LB
	eg = ee + r9*LH - LH
	LJ = LE
	LK = LF
	LL = LD
	LM = LC
kb:
	ab1 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	ab2 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	ab3 = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	ab4 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	ab5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	LN = ab5 ^ LI
	aE = 8
	aF = 255
	aG = 2
	ab6 = *(*int32)(unsafe.Add(a, uint32(LN&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LO = int32(uint32(LN)>>(uint(aE)%32)) ^ ab6
	ab7 = *(*int32)(unsafe.Add(a, uint32(LO&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LP = int32(uint32(LO)>>(uint(aE)%32)) ^ ab7
	ab8 = *(*int32)(unsafe.Add(a, uint32(LP&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LQ = int32(uint32(LP)>>(uint(aE)%32)) ^ ab8
	ab9 = *(*int32)(unsafe.Add(a, uint32(LQ&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LR = ab4 ^ (ab9 ^ LK) ^ int32(uint32(LQ)>>(uint(aE)%32))
	aca = *(*int32)(unsafe.Add(a, uint32(LR&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LS = int32(uint32(LR)>>(uint(aE)%32)) ^ aca
	acb = *(*int32)(unsafe.Add(a, uint32(LS&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LT = int32(uint32(LS)>>(uint(aE)%32)) ^ acb
	acc = *(*int32)(unsafe.Add(a, uint32(LT&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LU = int32(uint32(LT)>>(uint(aE)%32)) ^ acc
	acd = *(*int32)(unsafe.Add(a, uint32(LU&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LV = ab3 ^ (acd ^ LJ) ^ int32(uint32(LU)>>(uint(aE)%32))
	ace = *(*int32)(unsafe.Add(a, uint32(LV&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LW = int32(uint32(LV)>>(uint(aE)%32)) ^ ace
	acf = *(*int32)(unsafe.Add(a, uint32(LW&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LX = int32(uint32(LW)>>(uint(aE)%32)) ^ acf
	acg = *(*int32)(unsafe.Add(a, uint32(LX&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LY = int32(uint32(LX)>>(uint(aE)%32)) ^ acg
	ach = *(*int32)(unsafe.Add(a, uint32(LY&aF<<(uint(aG)%32))+uint32(_consts[43])))
	LZ = ab2 ^ (ach ^ LL) ^ int32(uint32(LY)>>(uint(aE)%32))
	aci = *(*int32)(unsafe.Add(a, uint32(LZ&aF<<(uint(aG)%32))+uint32(_consts[43])))
	L0 = int32(uint32(LZ)>>(uint(aE)%32)) ^ aci
	acj = *(*int32)(unsafe.Add(a, uint32(L0&aF<<(uint(aG)%32))+uint32(_consts[43])))
	L2 = int32(uint32(L0)>>(uint(aE)%32)) ^ acj
	ack = *(*int32)(unsafe.Add(a, uint32(L2&aF<<(uint(aG)%32))+uint32(_consts[43])))
	L6 = int32(uint32(L2)>>(uint(aE)%32)) ^ ack
	acl = *(*int32)(unsafe.Add(a, uint32(L6&aF<<(uint(aG)%32))+uint32(_consts[43])))
	L9 = ab1 ^ (acl ^ LM) ^ int32(uint32(L6)>>(uint(aE)%32))
	acm = *(*int32)(unsafe.Add(a, uint32(L9&aF<<(uint(aG)%32))+uint32(_consts[43])))
	Ma = int32(uint32(L9)>>(uint(aE)%32)) ^ acm
	acn = *(*int32)(unsafe.Add(a, uint32(Ma&aF<<(uint(aG)%32))+uint32(_consts[43])))
	Mb = int32(uint32(Ma)>>(uint(aE)%32)) ^ acn
	aco = *(*int32)(unsafe.Add(a, uint32(Mb&aF<<(uint(aG)%32))+uint32(_consts[43])))
	Mc = int32(uint32(Mb)>>(uint(aE)%32)) ^ aco
	acp = *(*int32)(unsafe.Add(a, uint32(Mc&aF<<(uint(aG)%32))+uint32(_consts[43])))
	sa = int32(uint32(Mc)>>(uint(aE)%32)) ^ acp
	sb = eg + 20
	jT = fj + r9*-20
	goto j4
be:
	fi = r5
	ee = Lm
	fj = Ln
	goto z
bf:
	fi = r7
	ee = Lo
	fj = Lp
	goto z
bg:
	fi = r8
	ee = Lr
	fj = Ls
	goto z
j9:
	LI = fi
	eg = ee
	LJ = cR
	LK = cR
	LL = cR
	LM = cR
	goto kb
j5:
	sc = sa
	co = sb
	Md = jT
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	dr = 255
	cS = 2
	acr = *(*int32)(unsafe.Add(a, uint32((acq^sc)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	cp = 8
	Me = acr ^ int32(uint32(sc)>>(uint(cp)%32))
	acs = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	act = *(*int32)(unsafe.Add(a, uint32((acs^Me)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mf = int32(uint32(Me)>>(uint(cp)%32)) ^ act
	acu = int32(*(*uint8)(unsafe.Add(a, uint32(co+cS))))
	acv = *(*int32)(unsafe.Add(a, uint32((acu^Mf)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mg = int32(uint32(Mf)>>(uint(cp)%32)) ^ acv
	acw = int32(*(*uint8)(unsafe.Add(a, uint32(co+3))))
	acx = *(*int32)(unsafe.Add(a, uint32((acw^Mg)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mh = int32(uint32(Mg)>>(uint(cp)%32)) ^ acx
	acy = int32(*(*uint8)(unsafe.Add(a, uint32(co+4))))
	acz = *(*int32)(unsafe.Add(a, uint32((acy^Mh)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mi = int32(uint32(Mh)>>(uint(cp)%32)) ^ acz
	acA = int32(*(*uint8)(unsafe.Add(a, uint32(co+5))))
	acB = *(*int32)(unsafe.Add(a, uint32((acA^Mi)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mj = int32(uint32(Mi)>>(uint(cp)%32)) ^ acB
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(co+6))))
	acD = *(*int32)(unsafe.Add(a, uint32((acC^Mj)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mk = int32(uint32(Mj)>>(uint(cp)%32)) ^ acD
	Ml = 7
	acE = int32(*(*uint8)(unsafe.Add(a, uint32(co+Ml))))
	acF = *(*int32)(unsafe.Add(a, uint32((acE^Mk)&dr<<(uint(cS)%32))+uint32(_consts[43])))
	Mm = int32(uint32(Mk)>>(uint(cp)%32)) ^ acF
	Mn = co + cp
	sd = Md - cp
	if uint32(Ml) < uint32(sd) {
		sc = Mm
		co = Mn
		Md = sd
		goto kc
	}
	jU = Mm
	ds = Mn
	dt = sd
	goto j6
j8:
	sk = aO + bK
	sl = ed - bK
	goto ah
ci:
	if 15 < uint32(cT) {
		goto kd
	}
	if fk == 0 {
		Y = f
		Z = l
		aa = cT
		ab = dv
		ac = c
		ad = ho
		ae = j
		af = k
		ag = n
		ah = o
		ai = p
		aj = i
		ak = r
		al = s
		goto c
	}
	sm = cT + 8
	Ms = 1
	Mt = dv + Ms
	Mu = fk - Ms
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	sn = int32(int64(acU<<(uint(cT)%32)) + int64(ho))
	if 7 < uint32(cT) {
		goto ke
	}
	if Mu == 0 {
		goto kf
	}
	Mv = 2
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	so = cT | 16
	jV = dv + Mv
	jW = fk - Mv
	jX = int32(int64(sn) + int64(acV<<(uint(sm)%32)))
bh:
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if acW&4 == 0 {
		goto bi
	}
	acX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if jX == acX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16843294
	acY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = so
	u = jV
	q = acY
	v = jW
	w = jX
	e = t
	d = u
	F = q
	g = v
	h = w
	goto a
kd:
	so = cT
	jV = dv
	jW = fk
	jX = ho
	goto bh
ke:
	so = sm
	jV = Mt
	jW = Mu
	jX = sn
	goto bh
kf:
	C = f
	J = l
	K = sm
	L = Mt
	D = c
	N = n
	G = 0
	O = sn
	H = j
	I = k
	P = o
	Q = p
	R = i
	S = r
	T = s
	goto b
bi:
	Mw = 0
	Mx = Mw
	My = jV
	Mz = jW
	MA = Mw
	goto cj
ck:
	MB = 1
	*(*int32)(unsafe.Add(a, uint32(sp)+48)) = MB
	*(*int32)(unsafe.Add(a, uint32(sp)+44)) = int32(uint32(Mr)>>9) & MB
	goto cl
cb:
	hp = bH
	fm = bL
	fn = cU
	fo = fl
	goto t
cc:
	hp = sr
	fm = MF
	fn = MG
	fo = ss
	goto t
cd:
	C = f
	J = l
	K = sr
	L = MF
	D = c
	N = n
	G = 0
	O = ss
	H = j
	I = k
	P = eh
	Q = p
	R = i
	S = r
	T = s
	goto b
ce:
	hp = st
	fm = MI
	fn = MJ
	fo = su
	goto t
cf:
	C = f
	J = l
	K = st
	L = MI
	D = c
	N = n
	G = 0
	O = su
	H = j
	I = k
	P = eh
	Q = p
	R = i
	S = r
	T = s
	goto b
cg:
	hp = sv
	fm = ML
	fn = MM
	fo = sw
	goto t
ch:
	C = f
	J = l
	K = sv
	L = ML
	D = c
	N = n
	G = 0
	O = sw
	H = j
	I = k
	P = eh
	Q = p
	R = i
	S = r
	T = s
	goto b
ag:
	goto ca
bC:
	if sB != 0 {
		sD = jZ
		goto bj
	}
	if dw == ei {
		hq = fq
		fs = dw
		j4 = jZ
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if 16208 < uint32(fr) {
		hq = fq
		fs = dw
		j4 = fr
		goto B
	}
	if jY != 4 {
		sD = fr
		goto bj
	}
	if 16205 < uint32(fr) {
		hq = fq
		fs = dw
		j4 = fr
		goto B
	}
	sD = fr
bj:
	j2 = ei - dw
	j3 = sD
	goto bD
bE:
	m.StepsLeft = b - 1
	ac9 = Fn1238(m, bR, sC, j2)
	a = m.M
	b = m.StepsLeft
	ada = m.G1
	if ada == 1 {
		goto bQ
	}
	MW = ac9
	goto bF
bG:
	if MW != 0 {
		PH = j3
		goto bJ
	}
	adc = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	add = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	MX = add
	MY = adc
	goto bH
bI:
	adf = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = adf + (j1 - hq)
	aH = ei - fs
	adg = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = aH + adg
	adh = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	*(*int32)(unsafe.Add(a, uint32(bM)+32)) = aH + adh
	adi = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+12)))
	if adi&4 == 0 {
		goto bk
	}
	if fs == ei {
		goto bk
	}
	adj = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aV = adj - aH
	sE = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	adk = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if adk != 0 {
		goto kg
	}
	fv = sE & 65535
	fw = int32(uint32(sE) >> 16)
	NY = 1
	if aH == NY {
		goto kh
	}
	if aV != 0 {
		goto ki
	}
	Py = NY
kj:
	tj = Py
bl:
	tk = tj
kk:
	*(*int32)(unsafe.Add(a, uint32(bR)+48)) = tk
	*(*int32)(unsafe.Add(a, uint32(bM)+28)) = tk
bk:
	afv = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	afw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if afw != 0 {
		goto kl
	}
	Pz = 0
km:
	tl = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if tl == 16191 {
		goto kn
	}
	PA = 0
ko:
	PB = 256
	if tl == 16194 {
		goto kp
	}
	PC = 0
kq:
	if tl == 16199 {
		goto kr
	}
	PD = PC
ks:
	*(*int32)(unsafe.Add(a, uint32(bR)+44)) = afv + Pz + PA + PD
	if fp != 0 {
		goto kt
	}
	tm = -5
ku:
	if fs == ei {
		goto kv
	}
	PE = fp
kw:
	if hq == j1 {
		goto kx
	}
	PF = fp
ky:
	if jY == 4 {
		goto kz
	}
	PG = PF
kA:
	bS = PG
	bT = j0
	goto j
kg:
	cV = 0
	if aV == cV {
		goto kB
	}
	j5 = sE ^ -1
	if 23 <= uint32(aH) {
		goto kC
	}
	sK = j5
	sL = aV
	kb = aH
kD:
	if 8 <= uint32(kb) {
		goto kE
	}
	kc = sK
	dy = sL
	dz = kb
kF:
	if dz == 0 {
		dA = kc
		goto p
	}
	aex = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	aey = *(*int32)(unsafe.Add(a, uint32((aex^kc)&255<<2)+uint32(_consts[43])))
	sO = aey ^ int32(uint32(kc)>>8)
	if dz == 1 {
		dA = sO
		goto p
	}
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	NW = 2
	aeA = *(*int32)(unsafe.Add(a, uint32((aez^sO)&255<<(uint(NW)%32))+uint32(_consts[43])))
	sP = aeA ^ int32(uint32(sO)>>8)
	if dz == NW {
		dA = sP
		goto p
	}
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+2)))
	aeC = *(*int32)(unsafe.Add(a, uint32((aeB^sP)&255<<2)+uint32(_consts[43])))
	sQ = aeC ^ int32(uint32(sP)>>8)
	if dz == 3 {
		dA = sQ
		goto p
	}
	aeD = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+3)))
	aeE = *(*int32)(unsafe.Add(a, uint32((aeD^sQ)&255<<2)+uint32(_consts[43])))
	sR = aeE ^ int32(uint32(sQ)>>8)
	if dz == 4 {
		dA = sR
		goto p
	}
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+4)))
	aeG = *(*int32)(unsafe.Add(a, uint32((aeF^sR)&255<<2)+uint32(_consts[43])))
	sS = aeG ^ int32(uint32(sR)>>8)
	if dz == 5 {
		dA = sS
		goto p
	}
	aeH = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+5)))
	aeI = *(*int32)(unsafe.Add(a, uint32((aeH^sS)&255<<2)+uint32(_consts[43])))
	sT = aeI ^ int32(uint32(sS)>>8)
	if dz == 6 {
		dA = sT
		goto p
	}
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+6)))
	aeK = *(*int32)(unsafe.Add(a, uint32((aeJ^sT)&255<<2)+uint32(_consts[43])))
	dA = aeK ^ int32(uint32(sT)>>8)
p:
	NX = dA ^ -1
kG:
	tk = NX
	goto kk
kB:
	NX = 0
	goto kG
kC:
	if aV&3 == 0 {
		ft = j5
		ej = aV
		fu = aH
		goto A
	}
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	adm = *(*int32)(unsafe.Add(a, uint32((adl^j5)&255<<2)+uint32(_consts[43])))
	sF = adm ^ int32(uint32(j5)>>8)
	MZ = 1
	M0 = aV + MZ
	M1 = aH - MZ
	if M1 == 0 {
		goto bm
	}
	if M0&3 == 0 {
		goto bm
	}
	adn = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	sG = 2
	ado = *(*int32)(unsafe.Add(a, uint32((adn^sF)&255<<(uint(sG)%32))+uint32(_consts[43])))
	sH = ado ^ int32(uint32(sF)>>8)
	M2 = aV + sG
	M3 = aH - sG
	if M3 == 0 {
		goto bn
	}
	if M2&3 == 0 {
		goto bn
	}
	adp = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	adq = *(*int32)(unsafe.Add(a, uint32((adp^sH)&255<<2)+uint32(_consts[43])))
	sI = adq ^ int32(uint32(sH)>>8)
	M4 = 3
	M5 = aV + M4
	M6 = aH - M4
	if M6 == 0 {
		goto bo
	}
	if M5&3 == 0 {
		goto bo
	}
	adr = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	ads = *(*int32)(unsafe.Add(a, uint32((adr^sI)&255<<2)+uint32(_consts[43])))
	M7 = 4
	ft = ads ^ int32(uint32(sI)>>8)
	ej = aV + M7
	fu = aH - M7
A:
	sJ = base.I32_div_u_s(fu, int32(20))
	M8 = sJ - 1
	if M8 == 0 {
		goto kH
	}
	M9 = ft
	ek = ej
	Na = cV
	Nb = cV
	Nc = cV
	Nd = cV
	Ne = M8
kI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adt = *(*int32)(unsafe.Add(a, uint32(ek)))
	j6 = adt ^ M9
	hr = 22
	bs = 1020
	adu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j6)>>(uint(hr)%32))&bs)+uint32(_consts[44])))
	hs = 14
	adv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j6)>>(uint(hs)%32))&bs)+uint32(_consts[45])))
	ht = 6
	adw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j6)>>(uint(ht)%32))&bs)+uint32(_consts[46])))
	hu = 255
	hv = 2
	adx = *(*int32)(unsafe.Add(a, uint32(j6&hu<<(uint(hv)%32))+uint32(_consts[47])))
	Nf = adu ^ (adv ^ (adw ^ adx))
	ady = *(*int32)(unsafe.Add(a, uint32(ek+16)))
	j7 = ady ^ Nd
	adz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j7)>>(uint(hr)%32))&bs)+uint32(_consts[44])))
	adA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j7)>>(uint(hs)%32))&bs)+uint32(_consts[45])))
	adB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j7)>>(uint(ht)%32))&bs)+uint32(_consts[46])))
	adC = *(*int32)(unsafe.Add(a, uint32(j7&hu<<(uint(hv)%32))+uint32(_consts[47])))
	Ng = adz ^ (adA ^ (adB ^ adC))
	adD = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	j8 = adD ^ Nc
	adE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j8)>>(uint(hr)%32))&bs)+uint32(_consts[44])))
	adF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j8)>>(uint(hs)%32))&bs)+uint32(_consts[45])))
	adG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j8)>>(uint(ht)%32))&bs)+uint32(_consts[46])))
	adH = *(*int32)(unsafe.Add(a, uint32(j8&hu<<(uint(hv)%32))+uint32(_consts[47])))
	Nh = adE ^ (adF ^ (adG ^ adH))
	adI = *(*int32)(unsafe.Add(a, uint32(ek+8)))
	j9 = adI ^ Na
	adJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j9)>>(uint(hr)%32))&bs)+uint32(_consts[44])))
	adK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j9)>>(uint(hs)%32))&bs)+uint32(_consts[45])))
	adL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j9)>>(uint(ht)%32))&bs)+uint32(_consts[46])))
	adM = *(*int32)(unsafe.Add(a, uint32(j9&hu<<(uint(hv)%32))+uint32(_consts[47])))
	Ni = adJ ^ (adK ^ (adL ^ adM))
	adN = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	ka = adN ^ Nb
	adO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ka)>>(uint(hr)%32))&bs)+uint32(_consts[44])))
	adP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ka)>>(uint(hs)%32))&bs)+uint32(_consts[45])))
	adQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ka)>>(uint(ht)%32))&bs)+uint32(_consts[46])))
	adR = *(*int32)(unsafe.Add(a, uint32(ka&hu<<(uint(hv)%32))+uint32(_consts[47])))
	Nj = adO ^ (adP ^ (adQ ^ adR))
	Nk = Ne - 1
	if Nk != 0 {
		M9 = Nf
		ek = ek + 20
		Na = Ni
		Nb = Nj
		Nc = Nh
		Nd = Ng
		Ne = Nk
		goto kI
	}
	Nl = 20
	Nm = Nf
	el = ej + sJ*Nl - Nl
	Nn = Ni
	No = Nj
	Np = Nh
	Nq = Ng
kJ:
	adS = *(*int32)(unsafe.Add(a, uint32(el)+16))
	adT = *(*int32)(unsafe.Add(a, uint32(el)+12))
	adU = *(*int32)(unsafe.Add(a, uint32(el)+8))
	adV = *(*int32)(unsafe.Add(a, uint32(el)+4))
	adW = *(*int32)(unsafe.Add(a, uint32(el)))
	Nr = adW ^ Nm
	aI = 8
	aJ = 255
	aK = 2
	adX = *(*int32)(unsafe.Add(a, uint32(Nr&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Ns = int32(uint32(Nr)>>(uint(aI)%32)) ^ adX
	adY = *(*int32)(unsafe.Add(a, uint32(Ns&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nt = int32(uint32(Ns)>>(uint(aI)%32)) ^ adY
	adZ = *(*int32)(unsafe.Add(a, uint32(Nt&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nu = int32(uint32(Nt)>>(uint(aI)%32)) ^ adZ
	ad0 = *(*int32)(unsafe.Add(a, uint32(Nu&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nv = adV ^ (ad0 ^ No) ^ int32(uint32(Nu)>>(uint(aI)%32))
	ad1 = *(*int32)(unsafe.Add(a, uint32(Nv&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nw = int32(uint32(Nv)>>(uint(aI)%32)) ^ ad1
	ad2 = *(*int32)(unsafe.Add(a, uint32(Nw&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nx = int32(uint32(Nw)>>(uint(aI)%32)) ^ ad2
	ad3 = *(*int32)(unsafe.Add(a, uint32(Nx&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Ny = int32(uint32(Nx)>>(uint(aI)%32)) ^ ad3
	ad4 = *(*int32)(unsafe.Add(a, uint32(Ny&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	Nz = adU ^ (ad4 ^ Nn) ^ int32(uint32(Ny)>>(uint(aI)%32))
	ad5 = *(*int32)(unsafe.Add(a, uint32(Nz&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NA = int32(uint32(Nz)>>(uint(aI)%32)) ^ ad5
	ad6 = *(*int32)(unsafe.Add(a, uint32(NA&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NB = int32(uint32(NA)>>(uint(aI)%32)) ^ ad6
	ad7 = *(*int32)(unsafe.Add(a, uint32(NB&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NC = int32(uint32(NB)>>(uint(aI)%32)) ^ ad7
	ad8 = *(*int32)(unsafe.Add(a, uint32(NC&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	ND = adT ^ (ad8 ^ Np) ^ int32(uint32(NC)>>(uint(aI)%32))
	ad9 = *(*int32)(unsafe.Add(a, uint32(ND&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NE = int32(uint32(ND)>>(uint(aI)%32)) ^ ad9
	aea = *(*int32)(unsafe.Add(a, uint32(NE&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NF = int32(uint32(NE)>>(uint(aI)%32)) ^ aea
	aeb = *(*int32)(unsafe.Add(a, uint32(NF&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NG = int32(uint32(NF)>>(uint(aI)%32)) ^ aeb
	aec = *(*int32)(unsafe.Add(a, uint32(NG&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NH = adS ^ (aec ^ Nq) ^ int32(uint32(NG)>>(uint(aI)%32))
	aed = *(*int32)(unsafe.Add(a, uint32(NH&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NI = int32(uint32(NH)>>(uint(aI)%32)) ^ aed
	aee = *(*int32)(unsafe.Add(a, uint32(NI&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NJ = int32(uint32(NI)>>(uint(aI)%32)) ^ aee
	aef = *(*int32)(unsafe.Add(a, uint32(NJ&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	NK = int32(uint32(NJ)>>(uint(aI)%32)) ^ aef
	aeg = *(*int32)(unsafe.Add(a, uint32(NK&aJ<<(uint(aK)%32))+uint32(_consts[43])))
	sK = int32(uint32(NK)>>(uint(aI)%32)) ^ aeg
	sL = el + 20
	kb = fu + sJ*-20
	goto kD
bm:
	ft = sF
	ej = M0
	fu = M1
	goto A
bn:
	ft = sH
	ej = M2
	fu = M3
	goto A
bo:
	ft = sI
	ej = M5
	fu = M6
	goto A
kH:
	Nm = ft
	el = ej
	Nn = cV
	No = cV
	Np = cV
	Nq = cV
	goto kJ
kE:
	sM = sK
	cq = sL
	NL = kb
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeh = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	dx = 255
	cW = 2
	aei = *(*int32)(unsafe.Add(a, uint32((aeh^sM)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	cr = 8
	NM = aei ^ int32(uint32(sM)>>(uint(cr)%32))
	aej = int32(*(*uint8)(unsafe.Add(a, uint32(cq+1))))
	aek = *(*int32)(unsafe.Add(a, uint32((aej^NM)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NN = int32(uint32(NM)>>(uint(cr)%32)) ^ aek
	ael = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cW))))
	aem = *(*int32)(unsafe.Add(a, uint32((ael^NN)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NO = int32(uint32(NN)>>(uint(cr)%32)) ^ aem
	aen = int32(*(*uint8)(unsafe.Add(a, uint32(cq+3))))
	aeo = *(*int32)(unsafe.Add(a, uint32((aen^NO)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NP = int32(uint32(NO)>>(uint(cr)%32)) ^ aeo
	aep = int32(*(*uint8)(unsafe.Add(a, uint32(cq+4))))
	aeq = *(*int32)(unsafe.Add(a, uint32((aep^NP)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NQ = int32(uint32(NP)>>(uint(cr)%32)) ^ aeq
	aer = int32(*(*uint8)(unsafe.Add(a, uint32(cq+5))))
	aes = *(*int32)(unsafe.Add(a, uint32((aer^NQ)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NR = int32(uint32(NQ)>>(uint(cr)%32)) ^ aes
	aet = int32(*(*uint8)(unsafe.Add(a, uint32(cq+6))))
	aeu = *(*int32)(unsafe.Add(a, uint32((aet^NR)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NS = int32(uint32(NR)>>(uint(cr)%32)) ^ aeu
	NT = 7
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(cq+NT))))
	aew = *(*int32)(unsafe.Add(a, uint32((aev^NS)&dx<<(uint(cW)%32))+uint32(_consts[43])))
	NU = int32(uint32(NS)>>(uint(cr)%32)) ^ aew
	NV = cq + cr
	sN = NL - cr
	if uint32(NT) < uint32(sN) {
		sM = NU
		cq = NV
		NL = sN
		goto kK
	}
	kc = NU
	dy = NV
	dz = sN
	goto kF
kh:
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	sU = fv + aeL
	if 65520 < uint32(sU) {
		goto kL
	}
	sV = sU
kM:
	NZ = sV + fw
	N0 = NZ << 16
	if 65520 < uint32(NZ) {
		goto kN
	}
	N1 = N0
kO:
	tj = N1 | sV
	goto bl
kL:
	sV = sU - 65521
	goto kM
kN:
	N1 = N0 + 983040
	goto kO
ki:
	if 16 <= uint32(aH) {
		goto kP
	}
	if aH == 0 {
		hx = fv
		ta = fw
		goto bp
	}
	OQ = aH & 3
	if OQ == 0 {
		goto kQ
	}
	OR = aH
	s4 = aV
	OS = fv
	OT = fw
	OU = OQ
kR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = 1
	OV = s4 + s5
	OW = OR - s5
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(s4))))
	s6 = OS + afi
	OX = s6 + OT
	OY = OU - s5
	if OY != 0 {
		OR = OW
		s4 = OV
		OS = s6
		OT = OX
		OU = OY
		goto kR
	}
	OZ = OW
	O0 = OV
	s7 = s6
	s8 = OX
kS:
	if uint32(aH) < 4 {
		hx = s7
		ta = s8
		goto bp
	}
	O1 = OZ
	fy = O0
	O2 = s7
	O3 = s8
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afj = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	O4 = O2 + afj
	afk = int32(*(*uint8)(unsafe.Add(a, uint32(fy+1))))
	O5 = O4 + afk
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(fy+2))))
	O6 = O5 + afl
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(fy+3))))
	s9 = O6 + afm
	O7 = s9 + (O6 + (O5 + (O3 + O4)))
	O8 = 4
	O9 = O1 - O8
	if O9 != 0 {
		O1 = O9
		fy = fy + O8
		O2 = s9
		O3 = O7
		goto kT
	}
	hx = s9
	ta = O7
bp:
	Pa = 65521
	afn = base.I32_rem_u_s(ta, Pa)
	if 65520 < uint32(hx) {
		goto kU
	}
	Pb = hx
kV:
	tj = afn<<16 | Pb
	goto bl
bq:
	Py = Px<<16 | Pw
	goto kj
Q:
	Pv = 65521
	aft = base.I32_rem_u_s(ti, Pv)
	afu = base.I32_rem_u_s(th, Pv)
	Pw = afu
	Px = aft
	goto bq
br:
	if uint32(hw) < 4 {
		th = te
		ti = tf
		goto Q
	}
	Pm = Pk
	fz = Pl
	Pn = te
	Po = tf
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afp = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	Pp = Pn + afp
	afq = int32(*(*uint8)(unsafe.Add(a, uint32(fz+1))))
	Pq = Pp + afq
	afr = int32(*(*uint8)(unsafe.Add(a, uint32(fz+2))))
	Pr = Pq + afr
	afs = int32(*(*uint8)(unsafe.Add(a, uint32(fz+3))))
	tg = Pr + afs
	Ps = tg + (Pr + (Pq + (Po + Pp)))
	Pt = 4
	Pu = Pm - Pt
	if Pu != 0 {
		Pm = Pu
		fz = fz + Pt
		Pn = tg
		Po = Ps
		goto kW
	}
	th = tg
	ti = Ps
	goto Q
kX:
	Pc = hw
	tb = s1
	Pd = s2
	Pe = s3
	Pf = OP
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = 1
	Pg = tb + tc
	Ph = Pc - tc
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	td = Pd + afo
	Pi = td + Pe
	Pj = Pf - tc
	if Pj != 0 {
		Pc = Ph
		tb = Pg
		Pd = td
		Pe = Pi
		Pf = Pj
		goto kY
	}
	Pk = Ph
	Pl = Pg
	te = td
	tf = Pi
	goto br
kP:
	if 5552 <= uint32(aH) {
		goto kZ
	}
	Oq = aV
	Or = aH
	Os = fv
	Ot = fw
k0:
	aW = Oq
	Ou = Or
	Ov = Os
	Ow = Ot
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	Ox = Ov + ae2
	ae3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	Oy = Ox + ae3
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+2))))
	Oz = Oy + ae4
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+3))))
	OA = Oz + ae5
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+4))))
	OB = OA + ae6
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+5))))
	OC = OB + ae7
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+6))))
	OD = OC + ae8
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+7))))
	OE = OD + ae9
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	OF = OE + afa
	afb = int32(*(*uint8)(unsafe.Add(a, uint32(aW+9))))
	OG = OF + afb
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(aW+10))))
	OH = OG + afc
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(aW+11))))
	OI = OH + afd
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(aW+12))))
	OJ = OI + afe
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(aW+13))))
	OK = OJ + aff
	afg = int32(*(*uint8)(unsafe.Add(a, uint32(aW+14))))
	OL = OK + afg
	OM = 15
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(aW+OM))))
	kf = OL + afh
	s0 = Ox + Ow + Oy + Oz + OA + OB + OC + OD + OE + OF + OG + OH + OI + OJ + OK + OL + kf
	ON = 16
	OO = aW + ON
	kg = Ou - ON
	if uint32(OM) < uint32(kg) {
		aW = OO
		Ou = kg
		Ov = kf
		Ow = s0
		goto k1
	}
	if kg == 0 {
		th = kf
		ti = s0
		goto Q
	}
	s1 = OO
	hw = kg
	s2 = kf
	s3 = s0
k2:
	OP = hw & 3
	if OP != 0 {
		goto kX
	}
	Pk = hw
	Pl = s1
	te = s2
	tf = s3
	goto br
kZ:
	sW = aV
	N2 = aH
	N3 = fv
	N4 = fw
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N5 = N3
	N6 = N4
	sX = 0
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = sW + sX
	aeM = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	N7 = N5 + aeM
	aeN = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	N8 = N7 + aeN
	aeO = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	N9 = N8 + aeO
	aeP = int32(*(*uint8)(unsafe.Add(a, uint32(bj+3))))
	Oa = N9 + aeP
	aeQ = int32(*(*uint8)(unsafe.Add(a, uint32(bj+4))))
	Ob = Oa + aeQ
	aeR = int32(*(*uint8)(unsafe.Add(a, uint32(bj+5))))
	Oc = Ob + aeR
	aeS = int32(*(*uint8)(unsafe.Add(a, uint32(bj+6))))
	Od = Oc + aeS
	aeT = int32(*(*uint8)(unsafe.Add(a, uint32(bj+7))))
	Oe = Od + aeT
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(bj+8))))
	Of = Oe + aeU
	aeV = int32(*(*uint8)(unsafe.Add(a, uint32(bj+9))))
	Og = Of + aeV
	aeW = int32(*(*uint8)(unsafe.Add(a, uint32(bj+10))))
	Oh = Og + aeW
	aeX = int32(*(*uint8)(unsafe.Add(a, uint32(bj+11))))
	Oi = Oh + aeX
	aeY = int32(*(*uint8)(unsafe.Add(a, uint32(bj+12))))
	Oj = Oi + aeY
	aeZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj+13))))
	Ok = Oj + aeZ
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+14))))
	Ol = Ok + ae0
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+15))))
	sY = Ol + ae1
	Om = N7 + N6 + N8 + N9 + Oa + Ob + Oc + Od + Oe + Of + Og + Oh + Oi + Oj + Ok + Ol + sY
	On = sX + 16
	if On != 5552 {
		N5 = sY
		N6 = Om
		sX = On
		goto k4
	}
	Oo = 65521
	kd = base.I32_rem_u_s(Om, Oo)
	ke = base.I32_rem_u_s(sY, Oo)
	Op = 5552
	sZ = sW + Op
	fx = N2 - Op
	if 5551 < uint32(fx) {
		sW = sZ
		N2 = fx
		N3 = ke
		N4 = kd
		goto k3
	}
	if fx == 0 {
		Pw = ke
		Px = kd
		goto bq
	}
	if uint32(fx) < 16 {
		s1 = sZ
		hw = fx
		s2 = ke
		s3 = kd
		goto k2
	}
	Oq = sZ
	Or = fx
	Os = ke
	Ot = kd
	goto k0
kQ:
	OZ = aH
	O0 = aV
	s7 = fv
	s8 = fw
	goto kS
kU:
	Pb = hx - Pa
	goto kV
kl:
	Pz = 64
	goto km
kn:
	PA = 128
	goto ko
kp:
	PC = PB
	goto kq
kr:
	PD = PB
	goto ks
kt:
	tm = fp
	goto ku
kv:
	PE = tm
	goto kw
kx:
	PF = PE
	goto ky
kz:
	PG = tm
	goto kA
bK:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 16210
	goto bL
bN:
	PK = PI
	goto bO
bP:
	m.G0 = bT + 16
	m.StepsLeft = b
	return bS
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, k5, k6, k7, k8, k9, E, la, lb, lc, ld, le, lf, lg, lh, li int32
	var lj, lk, ll, lm, f5, d, af, aH, ce, f6, au, cf, cg, ac, x, h int32
	var f, ln, lo, lp, lq, lr, ls, lt, g, lu, lv, d3, ch, c, lw, lx int32
	var f7, ly, lz, f8, aI, lA, ci, lB, d4, f9, lC, cj, d5, d6, ck, aJ int32
	var U, e, lD, lE, bo, av, lF, ga, lG, cl, lH, lI, lJ, lK, lL, aK int32
	var lM, lN, lO, lP, lQ, lR, aL, cm, cn, gb, gc, gd, lS, lT, lU, lV int32
	var lW, lX, lY, d7, lZ, l4, co, ge, gf, l5, l6, l7, cp, bp, d8, l8 int32
	var gg, gh, l9, ma, aj, mb, mc, gi, aM, d9, cq, ea, md, gj, gk, gl int32
	var gm, me, gn, gp, gq, gr, gs, mf, gt, mg, mh, gu, gv, gw, gx, gy int32
	var mi, mj, mk, ml, mm, mn, aN, mo, mp, mq, gz, gA, mr, eb, ms, ec int32
	var mt, gB, aO, mu, ed, mv, mw, mx, my, mz, aP, mA, mB, mC, mD, mE int32
	var mF, ee, cr, cs, ct, gC, gD, mG, mH, mI, mJ, mK, mL, mM, ef, mN int32
	var mO, eg, gE, mP, mQ, mR, cu, cv, eh, mS, gF, gG, mT, mU, ak, mV int32
	var mW, gH, cw, cx, ei, mX, gI, gJ, gK, mY, gL, gM, gN, gO, mZ, gP int32
	var m0, m1, gQ, gR, gS, gT, m2, m3, m4, m5, m6, m7, aQ, m8, m9, na int32
	var gU, nb, aR, nc, gV, gW, bq, br, nd, ne, nf, cy, ng, ej, bs, gX int32
	var ek, al, nh, cz, ni, gY, bt, gZ, g0, el, bu, g1, nj, g2, aS, cA int32
	var nk, nl, nm, em, nn, g3, g4, en, g5, no, eo, g6, np, ep, cB, cC int32
	var eq, w, nq, er, es, cD, nr, g7, g8, g9, ha, et, hb, hc, ns, bv int32
	var aT, aw, bw, ax, nt, hd, nu, cE, nv, nw, nx, ny, nz, aU, nA, nB int32
	var nC, nD, nE, nF, aV, cF, cG, he, hf, hg, nG, nH, nI, nJ, nK, nL int32
	var nM, eu, nN, nO, cH, hh, hi, nP, nQ, nR, cI, bx, ev, nS, hj, hk int32
	var nT, nU, am, nV, nW, hl, aW, ew, cJ, ex, nX, hm, hn, ho, hp, nY int32
	var hq, hr, hs, ht, hu, nZ, hv, n0, n1, hw, hx, hy, hz, hA, n2, n3 int32
	var n4, n5, n6, n7, aX, n8, n9, oa, hB, ob, ey, oc, ez, od, hC, aY int32
	var oe, eA, of, og, oh, oi, oj, aZ, ok, ol, om, on, oo, op, eB, cK int32
	var cL, cM, hD, hE, oq, or, os, ot, ou, ov, ow, eC, ox, oy, eD, hF int32
	var oz, oA, oB, cN, cO, eE, oC, hG, hH, oD, oE, an, oF, oG, hI, cP int32
	var cQ, eF, oH, hJ, hK, hL, oI, hM, hN, hO, hP, oJ, hQ, oK, oL, hR int32
	var hS, hT, hU, oM, oN, oO, oP, oQ, oR, a0, oS, oT, oU, hV, oV, a1 int32
	var oW, hW, hX, by, bz, oX, oY, oZ, cR, o0, ay, eG, az, ad, ag, V int32
	var o1, o2, hY, ae, F, o3, o4, bA, aA, o5, hZ, o6, cS, o7, o8, o9 int32
	var pa, pb, a2, pc, pd, pe, pf, pg, ph, a3, cT, cU, h0, h1, h2, pi int32
	var pj, pk, pl, pm, pn, po, eH, pp, pq, cV, h3, h4, pr, ps, pt, cW int32
	var bB, eI, pu, h5, h6, pv, pw, ao, px, py, h7, a4, eJ, cX, eK, pz int32
	var h8, h9, ia, ib, pA, ic, id, ie, ig, ih, pB, ii, pC, pD, ij, ik int32
	var il, im, in, pE, pF, pG, pH, pI, pJ, a5, pK, pL, pM, io, pN, eL int32
	var pO, eM, pP, ip, a6, pQ, eN, pR, pS, pT, pU, pV, a7, pW, pX, pY int32
	var pZ, p0, p1, eO, cY, cZ, c0, iq, ir, p2, p3, p4, p5, p6, p7, p8 int32
	var eP, p9, qa, eQ, is, qb, qc, qd, c1, c2, eR, qe, it, iu, qf, qg int32
	var ap, qh, qi, iv, c3, c4, eS, qj, iw, ix, iy, qk, iz, iA, iB, iC int32
	var ql, iD, qm, qn, iE, iF, iG, iH, qo, qp, qq, qr, qs, qt, a8, qu int32
	var qv, qw, iI, qx, a9, qy, iJ, iK, bC, bD, qz, qA, qB, c5, qC, eT int32
	var c6, iL, iM, eU, qD, qE, eV, iN, iO, c7, c8, c9, qF, iP, qG, qH int32
	var eW, qI, eX, iQ, iR, iS, eY, qJ, iT, eZ, iU, qK, da, e0, iV, iW int32
	var qL, bE, db, dc, dd, de, df, qM, qN, qO, e1, qP, e2, ba, iX, iY int32
	var iZ, e3, i0, qQ, aB, i1, aC, qR, e4, dg, e5, i2, i3, e6, i4, e7 int32
	var qS, bF, e8, i5, i6, qT, bG, dh, di, dj, dk, dl, dm, dn, do, qU int32
	var qV, qW, e9, qX, i7, X, fa, i8, fb, fc, fd, fe, bb, G, ff, qY int32
	var fg, aD, fh, i9, ja, dp, fi, fj, jb, qZ, jc, fk, dq, jd, dr, fl int32
	var fm, je, jf, jg, jh, ji, jj, jk, q0, ds, bH, fn, bI, dt, bJ, bK int32
	var fo, q1, q2, q3, Y, q4, q5, q6, bL, bM, jl, jm, fp, fq, du, dv int32
	var dw, jn, q7, q8, jo, q9, ra, jp, fr, rb, rc, jq, jr, rd, js, fs int32
	var dx, jt, ju, ft, jv, jw, jx, jy, re, rf, rg, jz, rh, dy, dz, dA int32
	var dB, dC, dD, dE, jA, jB, dF, z, Z, jC, bc, bd, C, y, be, bf int32
	var bN, dG, ri, rj, dH, rk, aE, rl, jD, rm, bg, rn, ro, rp, rq, rr int32
	var bO, rs, rt, ru, rv, rw, fu, fv, bP, jE, jF, rx, ry, rz, rA, rB int32
	var rC, rD, fw, rE, rF, fx, jG, rG, fy, jH, dI, rH, rI, dJ, rJ, jI int32
	var jJ, rK, rL, fz, rM, rN, rO, rP, fA, rQ, rR, jK, rS, jL, rT, jM int32
	var jN, jO, rU, rV, rW, rX, rY, rZ, bQ, r0, r1, r2, jP, r3, W, r4 int32
	var dK, r5, r6, r7, r8, r9, sa, sb, sc, dL, sd, se, sf, sg, sh, si int32
	var sj, sk, jQ, sl, sm, jR, sn, so, sp, sq, sr, ss, jS, st, su, sv int32
	var sw, sx, jT, sy, A, sz, sA, dM, sB, sC, sD, aa, sE, jU, sF, sG int32
	var fB, jV, jW, jX, jY, bh, bR, bS, bT, bU, fC, sH, sI, sJ, fD, sK int32
	var fE, fF, jZ, j0, j1, dN, j2, j3, aq, j4, bV, bW, sL, j5, fG, fH int32
	var sM, bi, sN, bX, j6, j7, sO, j8, fI, bY, fJ, j9, ka, bj, kb, kc int32
	var aF, kd, fK, ar, ke, fL, dO, as, sP, sQ, dP, ah, sR, sS, sT, dQ int32
	var sU, sV, dR, bk, sW, sX, sY, dS, sZ, s0, kf, dT, bZ, s1, s2, s3 int32
	var fM, s4, kg, s5, kh, dU, ki, kj, kk, kl, dV, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, s6, km, s7, s8, kn, s9, fN, ai, bl, ko, dW, fO, b8 int32
	var bm, dX, b9, ca, cb, ta, tb, kp, tc, dY, at, td, te, tf, B, tg int32
	var kq, th, kr, ti, ks, kt, fP, dZ, tj, tk, tl, ku, fQ, kv, tm, kw int32
	var tn, kx, ky, kz, kA, kB, kC, fR, aG, cc, d0, fS, to, tp, tq, fT int32
	var tr, d1, fU, ts, kD, kE, kF, fV, kG, kH, kI, kJ, kK, tt, kL, tu int32
	var kM, kN, fW, fX, kO, fY, bn, fZ, cd, f0, f1, f2, f3, tv, d2, kP int32
	var kQ, kR, kS, H, I, J, K, L, D, N, O, P, Q, R, S, tw int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, tx, ty, f4, tz int32
	var tA, tB, i, j, k, l, n, o, p, q, r, s, t, u, v, tC int32
	var tD, tE, tF, tG, tH, T, tI, tJ, tK int32
	_ = qR
	ab = 0
	k5 = m.G1
	if k5 == 2 {
		goto C
	}
	f5 = l0
	d = l1
	af = l2
	aH = l3
	ce = ab
	f6 = ab
	au = ab
	cf = ab
	cg = ab
	ac = ab
	x = ab
	h = ab
	f = ab
D:
	ln = m.G1
	if ln == 2 {
		goto E
	}
	g = ab
F:
	lu = m.G1
	if lu == 0 {
		goto G
	}
	ch = f5
	c = f6
H:
	lw = m.G1
	if lw|ch != 0 {
		goto I
	}
	aI = aH >> 1
J:
	lA = m.G1
	if lA != 0 {
		goto K
	}
	ci = base.B2i32(aI < 0)
L:
	lB = m.G1
	if lB == 0 {
		goto M
	}
	d6 = ci
	ck = aI
	aJ = ce
	U = cf
	e = cg
N:
	lD = m.G1
	if lD == 0 {
		goto O
	}
	bo = d6
	av = ck
P:
	lF = m.G1
	if bo != 0 {
		goto Q
	}
	ga = 1
R:
	if ga != 0 {
		goto S
	}
	ec = au
T:
	mt = m.G1
	if mt == 0 {
		goto U
	}
	aO = bo
V:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	aR = ec
X:
	nc = m.G1
	if nc == 0 {
		goto Y
	}
	bq = av
	br = aJ
Z:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
	cy = af
ab:
	ng = m.G1
	if ng == 0 {
		goto ac
	}
	ej = aO
	bs = cy
	gX = bq
	ek = br
	al = aR
ad:
	nh = m.G1
	if nh != 0 {
		goto ae
	}
	cz = base.B2i32(10 < uint32(e))
af:
	ni = m.G1
	if ni == 0 {
		goto ag
	}
	bt = ej
	gZ = cz
	g0 = ek
ah:
	el = gZ
	bu = g0
	g1 = ac
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = m.G1
	if nj == 0 {
		goto aj
	}
	aS = el
	cA = g1
ak:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 4) != 0 {
		goto al
	}
	em = cA
am:
	nn = m.G1
	if nn == 0 {
		goto an
	}
	en = bu
	g5 = em
ao:
	no = m.G1
	if no == 0 {
		goto ap
	}
	cB = bt
	cC = bs
	eq = aS
	w = g5
aq:
	nq = m.G1
	if nq == 0 {
		goto ar
	}
	bv = cB
	aT = cC
	aw = eq
	bw = en
	ax = U
as:
	nt = m.G1
	if bv != 0 {
		goto at
	}
	hd = 1
au:
	if hd != 0 {
		goto av
	}
	ez = al
aw:
	od = m.G1
	if od == 0 {
		goto ax
	}
	aY = bv
ay:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(g == 6) != 0 {
		goto az
	}
	a1 = ez
aA:
	oW = m.G1
	if oW == 0 {
		goto aB
	}
	by = aw
	bz = bw
aC:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 7) != 0 {
		goto aD
	}
	cR = aT
aE:
	o0 = m.G1
	if o0 == 0 {
		goto aF
	}
	ay = aY
	eG = cR
	az = by
	ad = bz
	ag = a1
	V = ax
k:
	o1 = m.G1
	if o1 == 0 {
		goto aG
	}
	ae = eG
	F = x
aH:
	o3 = m.G1
	if o3 == 0 {
		goto aI
	}
	bA = ay
	aA = az
aJ:
	o5 = m.G1
	if bA != 0 {
		goto aK
	}
	hZ = 1
aL:
	if hZ != 0 {
		goto aM
	}
	eM = ag
aN:
	pP = m.G1
	if pP == 0 {
		goto aO
	}
	a6 = bA
aP:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(g == 9) != 0 {
		goto aQ
	}
	a9 = eM
aR:
	qy = m.G1
	if qy == 0 {
		goto aS
	}
	bC = aA
	bD = ad
aT:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(g == 10) != 0 {
		goto aU
	}
	c5 = ae
aV:
	qC = m.G1
	if qC == 0 {
		goto aW
	}
	eT = a6
	c6 = c5
	iL = bC
	iM = bD
	eU = a9
aX:
	qD = m.G1
	if qD == 0 {
		goto aY
	}
	c7 = eT
	c8 = iL
	c9 = iM
aZ:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(g == 11) != 0 {
		goto a0
	}
	eW = eU
a1:
	qI = m.G1
	if qI == 0 {
		H = c7
		I = d
		J = c6
		K = c8
		L = c9
		D = eW
		N = V
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	eX = c7
	iQ = c6
	iR = c8
	iS = c9
	eY = eW
a2:
	qJ = m.G1
	if qJ == 0 {
		goto a3
	}
	bE = eX
	db = d
	dc = iQ
	dd = iR
	de = iS
	df = V
a4:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(g == 12) != 0 {
		goto a5
	}
	e1 = eY
a6:
	qP = m.G1
	if qP == 0 {
		H = bE
		I = db
		J = dc
		K = dd
		L = de
		D = e1
		N = df
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	e2 = bE
	ba = db
	iX = dc
	iY = dd
	iZ = de
	e3 = e1
	i0 = df
a7:
	qQ = m.G1
	if qQ == 0 {
		goto a8
	}
	bG = e2
	dh = iX
	di = iY
	dj = iZ
	dk = i0
	dl = e
	dm = w
	dn = F
	do = h
a9:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(g == 13) != 0 {
		goto ba
	}
	e9 = e3
bb:
	qX = m.G1
	if qX == 0 {
		H = bG
		I = ba
		J = dh
		K = di
		L = dj
		D = e9
		N = dk
		O = dl
		P = dm
		Q = dn
		R = do
		S = f
		goto b
	}
	i7 = bG
	X = ba
	fa = dh
	i8 = di
	fb = dj
	fc = e9
	fd = dk
	fe = dl
	bb = dm
	G = dn
	ff = do
bc:
	qY = m.G1
	if qY == 0 {
		goto bd
	}
	ds = i7
	bH = fa
	fn = i8
	bI = fb
	dt = fd
	bJ = fe
	bK = ff
	fo = f
be:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(g == 14) != 0 {
		goto bf
	}
	Y = fc
bg:
	q4 = m.G1
	if q4 == 0 {
		goto bh
	}
	dF = ds
	z = X
	Z = bH
	jC = fn
	bc = bI
	bd = Y
	C = dt
	y = bJ
	be = bb
	bf = G
	bN = bK
	dG = fo
bi:
	ri = m.G1
	if ri == 0 {
		goto bj
	}
	aE = jC
bk:
	rl = m.G1
	if aE != 0 {
		goto bl
	}
	jD = 1
bm:
	if jD != 0 {
		goto bn
	}
	fN = dF
	ai = z
	bl = Z
	ko = aE
	dW = bc
	fO = bd
	b8 = C
	bm = y
	dX = be
	b9 = bf
	ca = bN
	cb = dG
bo:
	ta = m.G1
	if ta == 0 {
		goto bp
	}
	dY = fN
	at = ko
bq:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 22) != 0 {
		goto br
	}
	B = fO
bs:
	tg = m.G1
	if tg == 0 {
		goto bt
	}
	fP = dY
	dZ = dW
bu:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(g == 23) != 0 {
		goto bv
	}
bw:
	tl = m.G1
	if tl == 0 {
		goto bx
	}
	kz = fP
	kA = at
	kB = dZ
	kC = b8
by:
	fR = kz
	aG = kA
	cc = kB
	d0 = kC
	fS = dX
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(g == 24) != 0 {
		goto bA
	}
	fT = fR
bB:
	tr = m.G1
	if tr == 0 {
		goto bC
	}
	kG = fT
	kH = aG
	kI = cc
	kJ = d0
	kK = fS
bD:
	tt = m.G1
	if tt == 0 {
		goto bE
	}
	kM = kG
bF:
	kN = kM
	fW = ai
	fX = bl
	kO = kH
	fY = kI
	bn = B
	fZ = kJ
	cd = bm
	f0 = kK
	f1 = b9
	f2 = ca
	f3 = cb
bG:
	tv = m.G1
	if tv == 0 {
		goto bH
	}
	kR = kN
	kS = kO
bI:
	H = kR
	I = fW
	J = fX
	K = kS
	L = fY
	D = bn
	N = fZ
	O = cd
	P = f0
	Q = f1
	R = f2
	S = f3
b:
	tw = m.G1
	if tw == 0 {
		goto bJ
	}
	kT = H
	kU = I
	kV = J
	kW = K
	kX = L
	kY = D
	kZ = N
	k0 = O
	k1 = P
	k2 = Q
	k3 = R
	k4 = S
bK:
	tx = m.G1
	if tx == 0 {
		goto bL
	}
	f4 = kT
bM:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(g == 25) != 0 {
		goto bN
	}
bO:
	tB = m.G1
	if tB == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 52
	k9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(E)))
	lb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+16))
	le = *(*int32)(unsafe.Add(a, uint32(E)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(E)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(E)+32))
	li = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(E)+40))
	lk = *(*int32)(unsafe.Add(a, uint32(E)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(E)+48))
	lm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f5 = la
	d = lm
	af = lb
	aH = lc
	ce = ld
	f6 = le
	au = lf
	cf = lg
	cg = lh
	ac = li
	x = lj
	h = lk
	f = ll
	goto D
a:
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = v
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 4
	tH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = u
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + 52
	m.StepsLeft = b
	return 0
E:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	g = lt
	goto F
G:
	lv = m.G0
	d3 = lv - 208
	m.G0 = d3
	*(*int32)(unsafe.Add(a, uint32(d3)+204)) = d
	ch = base.B2i32(aH&1 == 0)
	c = d3
	goto H
I:
	lx = m.G1
	f7 = 0
	if base.B2i32(lx == f7)|base.B2i32(g == f7) != 0 {
		goto bQ
	}
	f8 = aH
bR:
	aI = f8
	goto J
bQ:
	m.StepsLeft = b - 1
	ly = Fn4254(m, aH)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		i = ch
		j = d
		k = af
		l = aH
		n = ce
		o = au
		p = cf
		q = cg
		r = ac
		s = x
		t = h
		u = f
		v = 0
		goto a
	}
	f8 = ly
	goto bR
K:
	ci = ch
	goto L
M:
	if ci != 0 {
		kT = ci
		kU = d
		kV = af
		kW = aI
		kX = ce
		kY = au
		kZ = cf
		k0 = cg
		k1 = ac
		k2 = x
		k3 = h
		k4 = f
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	f9 = d4 & 8192
	if f9 != 0 {
		goto bS
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cj = lC
bT:
	if aI < cj {
		goto bU
	}
	d5 = cj
bV:
	d6 = f9
	ck = base.B2i32(0 < d5)
	aJ = d4
	U = cj
	e = d5
	goto N
bS:
	cj = int32(uint32(d4)>>15) & 127
	goto bT
bU:
	d5 = aI
	goto bV
O:
	if ck != 0 {
		ej = d6
		bs = af
		gX = ck
		ek = aJ
		al = au
		goto ad
	}
	lE = *(*int32)(unsafe.Add(a, _consts[12]))
	bo = 0
	av = lE
	goto P
Q:
	ga = lF
	goto R
S:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 1) != 0 {
		goto bW
	}
	eb = au
bX:
	ms = m.G1
	if ms == 0 {
		H = bo
		I = d
		J = af
		K = av
		L = aJ
		D = eb
		N = U
		O = e
		P = ac
		Q = x
		R = h
		S = f
		goto b
	}
	ec = eb
	goto T
bW:
	cl = 0
	lH = m.G1
	if lH == 2 {
		goto bY
	}
	aL = av
	cm = 8199
	cn = 24
	gb = cl
	gc = cl
	gd = cl
bZ:
	lS = m.G1
	if lS == 2 {
		goto b0
	}
	d7 = cl
b1:
	lZ = m.G1
	if lZ == 0 {
		goto b2
	}
	cp = gb
	bp = gc
	d8 = gd
b3:
	l8 = m.G1
	gg = 0
	if base.B2i32(l8 == gg)|base.B2i32(d7 == gg) != 0 {
		goto b4
	}
	aj = cn
b5:
	mb = m.G1
	mc = m.G1
	if mc != 0 {
		goto b6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if aj&3 != 0 {
		d9 = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aM&31 != 26 {
		d9 = aM
		goto c
	}
	if aM&127002 == 53274 {
		d9 = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM & -131078
	gk = aM
	gl = gi
	gm = bp
b7:
	me = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	gn = gk
	gp = gl
	gq = gm
	gr = base.B2i32(me&64 == 0)
b8:
	if gr != 0 {
		goto b9
	}
	gs = 1
ca:
	if gs != 0 {
		goto cb
	}
cc:
	mh = m.G1
	if mh == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gA = 1
	mr = m.G1
	if mr == gA {
		i = bo
		j = d
		k = af
		l = av
		n = aJ
		o = au
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = gA
		goto a
	}
	eb = gz
	goto bX
bY:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 24
	lL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, uint32(aK)))
	lN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = lM
	cm = lR
	cn = lN
	gb = lO
	gc = lP
	gd = lQ
	goto bZ
m:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = gy
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = gu
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = d8
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 24
	gz = 0
	goto l
b0:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	d7 = lY
	goto b1
b2:
	l4 = m.G0
	co = l4 - 16
	m.G0 = co
	ge = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = ge
	gf = 12
	l5 = *(*int32)(unsafe.Add(a, uint32(ge+28)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5+gf)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6+328)))
	cp = co
	bp = l7
	d8 = co + gf
	goto b3
b4:
	gh = 1
	m.StepsLeft = b - 1
	l9 = Fn2812(m, bp, aL, cm, gh, cn, d8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == gh {
		gu = aL
		gv = cm
		gw = cn
		gx = bp
		gy = 0
		goto m
	}
	aj = l9
	goto b5
b6:
	gn = aL
	gp = cm
	gq = bp
	gr = aL
	goto b8
c:
	cq = int32(uint32(gi-12) >> 2)
	ea = 127
	md = base.B2i32(uint32(cq) < uint32(ea))
	if uint32(cq) < uint32(ea) {
		goto ce
	}
	gj = ea
cf:
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = gj<<19 | 1610612736
	gk = d9
	gl = cq
	gm = md
	goto b7
ce:
	gj = cq
	goto cf
b9:
	gs = mb
	goto ca
cb:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d7 == 1) != 0 {
		goto cg
	}
ch:
	goto cc
cg:
	m.StepsLeft = b - 1
	Fn2813(m, aj)
	a = m.M
	b = m.StepsLeft
	gt = 1
	mg = m.G1
	if mg == gt {
		gu = gn
		gv = gp
		gw = aj
		gx = gq
		gy = gt
		goto m
	}
	goto ch
cd:
	m.G0 = cp + 16
	gz = aj
	goto l
U:
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = gB
	aO = gB
	goto V
W:
	ed = 0
	mv = m.G1
	if mv == 2 {
		goto ci
	}
	ee = aO
	cr = av
	cs = 7
	ct = 24
	gC = ed
	gD = ed
cj:
	mG = m.G1
	if mG == 2 {
		goto ck
	}
	ef = ed
cl:
	mN = m.G1
	if mN == 0 {
		goto cm
	}
	cu = ee
	cv = gC
	eh = gD
cn:
	mS = m.G1
	gF = 0
	if base.B2i32(mS == gF)|base.B2i32(ef == gF) != 0 {
		goto co
	}
	ak = cu
cp:
	mV = m.G1
	mW = m.G1
	if mW != 0 {
		goto cq
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ak&3 != 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cw&31 != 26 {
		goto d
	}
	if cw&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw & -131078
	gJ = cw
	gK = gH
cr:
	mY = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	gL = gJ
	gM = gK
	gN = base.B2i32(mY&64 == 0)
cs:
	if gN != 0 {
		goto ct
	}
	gO = 1
cu:
	if gO != 0 {
		goto cv
	}
cw:
	m1 = m.G1
	if m1 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nb = m.G1
	if nb == 1 {
		i = aO
		j = d
		k = af
		l = av
		n = aJ
		o = ec
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = 2
		goto a
	}
	aR = gU
	goto X
ci:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 24
	mz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)))
	mB = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ee = mA
	cr = mF
	cs = mB
	ct = mC
	gC = mD
	gD = mE
	goto cj
o:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = gT
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = eh
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 24
	gU = 0
	goto n
ck:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	ef = mM
	goto cl
cm:
	mO = m.G0
	eg = mO - 16
	m.G0 = eg
	gE = 12
	mP = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+gE)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ+328)))
	cu = mR
	cv = eg
	eh = eg + gE
	goto cn
co:
	gG = 1
	m.StepsLeft = b - 1
	mT = Fn2812(m, cu, cr, cs, gG, ct, eh)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == gG {
		gQ = cu
		gR = cs
		gS = ct
		gT = 0
		goto o
	}
	ak = mT
	goto cp
cq:
	gL = cs
	gM = ct
	gN = cr
	goto cs
d:
	cx = int32(uint32(gH-12) >> 2)
	ei = 127
	mX = base.B2i32(uint32(cx) < uint32(ei))
	if uint32(cx) < uint32(ei) {
		goto cy
	}
	gI = ei
cz:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = gI<<19 | 1610612736
	gJ = mX
	gK = cx
	goto cr
cy:
	gI = cx
	goto cz
ct:
	gO = mV
	goto cu
cv:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(ef == 1) != 0 {
		goto cA
	}
cB:
	goto cw
cA:
	m.StepsLeft = b - 1
	Fn2813(m, ak)
	a = m.M
	b = m.StepsLeft
	gP = 1
	m0 = m.G1
	if m0 == gP {
		gQ = ak
		gR = gL
		gS = gM
		gT = gP
		goto o
	}
	goto cB
cx:
	m.G0 = cv + 16
	gU = ak
	goto n
Y:
	gV = aR + 20
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = aR + 12
	*(*int64)(unsafe.Add(a, uint32(gW))) = 0
	bq = gV
	br = gW
	goto Z
aa:
	m.StepsLeft = b - 1
	ne = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		i = aO
		j = d
		k = af
		l = bq
		n = br
		o = aR
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = 3
		goto a
	}
	cy = ne
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = cy
	H = aO
	I = d
	J = cy
	K = bq
	L = br
	D = aR
	N = U
	O = e
	P = ac
	Q = x
	R = h
	S = f
	goto b
ae:
	cz = gX
	goto af
ag:
	if cz != 0 {
		dF = ej
		z = d
		Z = bs
		jC = cz
		bc = ek
		bd = al
		C = U
		y = e
		be = ac
		bf = x
		bN = h
		dG = f
		goto bi
	}
	gY = 0
	bt = gY - e
	gZ = gY
	g0 = c + 112
	goto ah
aj:
	g2 = el - 1
	aS = g2
	cA = U + g2
	goto ak
al:
	m.StepsLeft = b - 1
	nl = Fn5133(m, bs, cA)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = bt
		j = d
		k = bs
		l = aS
		n = bu
		o = al
		p = U
		q = e
		r = cA
		s = x
		t = h
		u = f
		v = 4
		goto a
	}
	em = nl
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(bu))) = em
	g3 = bu + 4
	g4 = base.B2i32(bt != aS)
	if bt != aS {
		el = aS
		bu = g3
		g1 = g4
		goto ai
	}
	en = g3
	g5 = g4
	goto ao
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	g6 = eo & 8192
	if g6 != 0 {
		goto cC
	}
	np = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ep = np
cD:
	cB = g6
	cC = base.B2i32(U <= ep)
	eq = eo
	w = ep
	goto aq
cC:
	ep = int32(uint32(eo)>>15) & 127
	goto cD
ar:
	if cC != 0 {
		ay = cB
		eG = cC
		az = eq
		ad = en
		ag = al
		V = U
		goto k
	}
	er = e
	es = c + 112
	cD = w
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(es)))
	g7 = base.B2i32(cD <= nr)
	if g7 != 0 {
		ns = *(*int32)(unsafe.Add(a, _consts[12]))
		bv = 0
		aT = er
		aw = ns
		bw = cD
		ax = g7
		goto as
	}
	g8 = es + 4
	g9 = 1
	ha = cD - g9
	et = er - g9
	hb = 0
	hc = base.B2i32(et == hb)
	if hc == hb {
		er = et
		es = g8
		cD = ha
		goto cE
	}
	ay = cB
	eG = et
	az = g8
	ad = ha
	ag = al
	V = hc
	goto k
at:
	hd = nt
	goto au
av:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 5) != 0 {
		goto cF
	}
	ey = al
cG:
	oc = m.G1
	if oc == 0 {
		H = bv
		I = d
		J = aT
		K = aw
		L = bw
		D = ey
		N = ax
		O = e
		P = w
		Q = x
		R = h
		S = f
		goto b
	}
	ez = ey
	goto aw
cF:
	cE = 0
	nv = m.G1
	if nv == 2 {
		goto cH
	}
	aV = aw
	cF = 8199
	cG = 24
	he = cE
	hf = cE
	hg = cE
cI:
	nG = m.G1
	if nG == 2 {
		goto cJ
	}
	eu = cE
cK:
	nN = m.G1
	if nN == 0 {
		goto cL
	}
	cI = he
	bx = hf
	ev = hg
cM:
	nS = m.G1
	hj = 0
	if base.B2i32(nS == hj)|base.B2i32(eu == hj) != 0 {
		goto cN
	}
	am = cG
cO:
	nV = m.G1
	nW = m.G1
	if nW != 0 {
		goto cP
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if am&3 != 0 {
		ew = aV
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW&31 != 26 {
		ew = aW
		goto e
	}
	if aW&127002 == 53274 {
		ew = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW & -131078
	hn = aW
	ho = hl
	hp = bx
cQ:
	nY = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	hq = hn
	hr = ho
	hs = hp
	ht = base.B2i32(nY&64 == 0)
cR:
	if ht != 0 {
		goto cS
	}
	hu = 1
cT:
	if hu != 0 {
		goto cU
	}
cV:
	n1 = m.G1
	if n1 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ob = m.G1
	if ob == 1 {
		i = bv
		j = d
		k = aT
		l = aw
		n = bw
		o = al
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 5
		goto a
	}
	ey = hB
	goto cG
cH:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 24
	nz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(aU)))
	nB = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	nF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = nA
	cF = nF
	cG = nB
	he = nC
	hf = nD
	hg = nE
	goto cI
q:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = hA
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = hw
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = hz
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = ev
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 24
	hB = 0
	goto p
cJ:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	eu = nM
	goto cK
cL:
	nO = m.G0
	cH = nO - 16
	m.G0 = cH
	hh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = hh
	hi = 12
	nP = *(*int32)(unsafe.Add(a, uint32(hh+28)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+hi)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ+328)))
	cI = cH
	bx = nR
	ev = cH + hi
	goto cM
cN:
	hk = 1
	m.StepsLeft = b - 1
	nT = Fn2812(m, bx, aV, cF, hk, cG, ev)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == hk {
		hw = aV
		hx = cF
		hy = cG
		hz = bx
		hA = 0
		goto q
	}
	am = nT
	goto cO
cP:
	hq = aV
	hr = cF
	hs = bx
	ht = aV
	goto cR
e:
	cJ = int32(uint32(hl-12) >> 2)
	ex = 127
	nX = base.B2i32(uint32(cJ) < uint32(ex))
	if uint32(cJ) < uint32(ex) {
		goto cX
	}
	hm = ex
cY:
	*(*int32)(unsafe.Add(a, uint32(am+8))) = hm<<19 | 1610612736
	hn = ew
	ho = cJ
	hp = nX
	goto cQ
cX:
	hm = cJ
	goto cY
cS:
	hu = nV
	goto cT
cU:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(eu == 1) != 0 {
		goto cZ
	}
c0:
	goto cV
cZ:
	m.StepsLeft = b - 1
	Fn2813(m, am)
	a = m.M
	b = m.StepsLeft
	hv = 1
	n0 = m.G1
	if n0 == hv {
		hw = hq
		hx = hr
		hy = am
		hz = hs
		hA = hv
		goto q
	}
	goto c0
cW:
	m.G0 = cI + 16
	hB = am
	goto p
ax:
	hC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hC
	aY = hC
	goto ay
az:
	eA = 0
	of = m.G1
	if of == 2 {
		goto c1
	}
	eB = aY
	cK = aw
	cL = 7
	cM = 24
	hD = eA
	hE = eA
c2:
	oq = m.G1
	if oq == 2 {
		goto c3
	}
	eC = eA
c4:
	ox = m.G1
	if ox == 0 {
		goto c5
	}
	cN = eB
	cO = hD
	eE = hE
c6:
	oC = m.G1
	hG = 0
	if base.B2i32(oC == hG)|base.B2i32(eC == hG) != 0 {
		goto c7
	}
	an = cN
c8:
	oF = m.G1
	oG = m.G1
	if oG != 0 {
		goto c9
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if an&3 != 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP&31 != 26 {
		goto f
	}
	if cP&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP & -131078
	hK = cP
	hL = hI
da:
	oI = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	hM = hK
	hN = hL
	hO = base.B2i32(oI&64 == 0)
db:
	if hO != 0 {
		goto dc
	}
	hP = 1
dd:
	if hP != 0 {
		goto de
	}
df:
	oL = m.G1
	if oL == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oV = m.G1
	if oV == 1 {
		i = aY
		j = d
		k = aT
		l = aw
		n = bw
		o = ez
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 6
		goto a
	}
	a1 = hV
	goto aA
c1:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 24
	oj = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ol = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	om = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	on = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	op = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eB = ok
	cK = op
	cL = ol
	cM = om
	hD = on
	hE = oo
	goto c2
s:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = hU
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = hR
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = hS
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = eE
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 24
	hV = 0
	goto r
c3:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 4
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	eC = ow
	goto c4
c5:
	oy = m.G0
	eD = oy - 16
	m.G0 = eD
	hF = 12
	oz = *(*int32)(unsafe.Add(a, uint32(eB+28)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz+hF)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+328)))
	cN = oB
	cO = eD
	eE = eD + hF
	goto c6
c7:
	hH = 1
	m.StepsLeft = b - 1
	oD = Fn2812(m, cN, cK, cL, hH, cM, eE)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == hH {
		hR = cN
		hS = cL
		hT = cM
		hU = 0
		goto s
	}
	an = oD
	goto c8
c9:
	hM = cL
	hN = cM
	hO = cK
	goto db
f:
	cQ = int32(uint32(hI-12) >> 2)
	eF = 127
	oH = base.B2i32(uint32(cQ) < uint32(eF))
	if uint32(cQ) < uint32(eF) {
		goto dh
	}
	hJ = eF
di:
	*(*int32)(unsafe.Add(a, uint32(an+8))) = hJ<<19 | 1610612736
	hK = oH
	hL = cQ
	goto da
dh:
	hJ = cQ
	goto di
dc:
	hP = oF
	goto dd
de:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(eC == 1) != 0 {
		goto dj
	}
dk:
	goto df
dj:
	m.StepsLeft = b - 1
	Fn2813(m, an)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	oK = m.G1
	if oK == hQ {
		hR = an
		hS = hM
		hT = hN
		hU = hQ
		goto s
	}
	goto dk
dg:
	m.G0 = cO + 16
	hV = an
	goto r
aB:
	hW = a1 + 20
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = a1 + 12
	*(*int64)(unsafe.Add(a, uint32(hX))) = 0
	by = hW
	bz = hX
	goto aC
aD:
	m.StepsLeft = b - 1
	oY = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		i = aY
		j = d
		k = aT
		l = by
		n = bz
		o = a1
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 7
		goto a
	}
	cR = oY
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = cR
	H = aY
	I = d
	J = cR
	K = by
	L = bz
	D = a1
	N = ax
	O = e
	P = w
	Q = x
	R = h
	S = f
	goto b
aG:
	o2 = base.B2i32(e < w)
	if e < w {
		goto dl
	}
	hY = w
dm:
	ae = o2
	F = hY
	goto aH
dl:
	hY = e
	goto dm
aI:
	switch F {
	case 0:
	case 1:
		eT = ay
		c6 = ae
		iL = az
		iM = ad
		eU = ag
		goto aX
	case 2:
		eX = ay
		iQ = ae
		iR = az
		iS = ad
		eY = ag
		goto a2
	case 3:
		e2 = ay
		ba = d
		iX = ae
		iY = az
		iZ = ad
		e3 = ag
		i0 = V
		goto a7
	default:
		i7 = ay
		X = d
		fa = ae
		i8 = az
		fb = ad
		fc = ag
		fd = V
		fe = e
		bb = w
		G = F
		ff = h
		goto bc
	}
	o4 = *(*int32)(unsafe.Add(a, _consts[12]))
	bA = 0
	aA = o4
	goto aJ
aK:
	hZ = o5
	goto aL
aM:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 8) != 0 {
		goto dn
	}
	eL = ag
do:
	pO = m.G1
	if pO == 0 {
		H = bA
		I = d
		J = ae
		K = aA
		L = ad
		D = eL
		N = V
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	eM = eL
	goto aN
dn:
	cS = 0
	o7 = m.G1
	if o7 == 2 {
		goto dp
	}
	a3 = aA
	cT = 8199
	cU = 24
	h0 = cS
	h1 = cS
	h2 = cS
dq:
	pi = m.G1
	if pi == 2 {
		goto dr
	}
	eH = cS
ds:
	pp = m.G1
	if pp == 0 {
		goto dt
	}
	cW = h0
	bB = h1
	eI = h2
du:
	pu = m.G1
	h5 = 0
	if base.B2i32(pu == h5)|base.B2i32(eH == h5) != 0 {
		goto dv
	}
	ao = cU
dw:
	px = m.G1
	py = m.G1
	if py != 0 {
		goto dx
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if ao&3 != 0 {
		eJ = a3
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&31 != 26 {
		eJ = a4
		goto g
	}
	if a4&127002 == 53274 {
		eJ = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 & -131078
	h9 = a4
	ia = h7
	ib = bB
dy:
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	ic = h9
	id = ia
	ie = ib
	ig = base.B2i32(pA&64 == 0)
dz:
	if ig != 0 {
		goto dA
	}
	ih = 1
dB:
	if ih != 0 {
		goto dC
	}
dD:
	pD = m.G1
	if pD == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pN = m.G1
	if pN == 1 {
		i = bA
		j = d
		k = ae
		l = aA
		n = ad
		o = ag
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 8
		goto a
	}
	eL = io
	goto do
dp:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 24
	pb = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(a2)))
	pd = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	pf = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	pg = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ph = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = pc
	cT = ph
	cU = pd
	h0 = pe
	h1 = pf
	h2 = pg
	goto dq
u:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = in
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ij
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ik
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = eI
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 24
	io = 0
	goto t
dr:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	eH = po
	goto ds
dt:
	pq = m.G0
	cV = pq - 16
	m.G0 = cV
	h3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = h3
	h4 = 12
	pr = *(*int32)(unsafe.Add(a, uint32(h3+28)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr+h4)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps+328)))
	cW = cV
	bB = pt
	eI = cV + h4
	goto du
dv:
	h6 = 1
	m.StepsLeft = b - 1
	pv = Fn2812(m, bB, a3, cT, h6, cU, eI)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == h6 {
		ij = a3
		ik = cT
		il = cU
		im = bB
		in = 0
		goto u
	}
	ao = pv
	goto dw
dx:
	ic = a3
	id = cT
	ie = bB
	ig = a3
	goto dz
g:
	cX = int32(uint32(h7-12) >> 2)
	eK = 127
	pz = base.B2i32(uint32(cX) < uint32(eK))
	if uint32(cX) < uint32(eK) {
		goto dF
	}
	h8 = eK
dG:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = h8<<19 | 1610612736
	h9 = eJ
	ia = cX
	ib = pz
	goto dy
dF:
	h8 = cX
	goto dG
dA:
	ih = px
	goto dB
dC:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(eH == 1) != 0 {
		goto dH
	}
dI:
	goto dD
dH:
	m.StepsLeft = b - 1
	Fn2813(m, ao)
	a = m.M
	b = m.StepsLeft
	ii = 1
	pC = m.G1
	if pC == ii {
		ij = ic
		ik = id
		il = ao
		im = ie
		in = ii
		goto u
	}
	goto dI
dE:
	m.G0 = cW + 16
	io = ao
	goto t
aO:
	ip = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ip
	a6 = ip
	goto aP
aQ:
	eN = 0
	pR = m.G1
	if pR == 2 {
		goto dJ
	}
	eO = a6
	cY = aA
	cZ = 7
	c0 = 24
	iq = eN
	ir = eN
dK:
	p2 = m.G1
	if p2 == 2 {
		goto dL
	}
	eP = eN
dM:
	p9 = m.G1
	if p9 == 0 {
		goto dN
	}
	c1 = eO
	c2 = iq
	eR = ir
dO:
	qe = m.G1
	it = 0
	if base.B2i32(qe == it)|base.B2i32(eP == it) != 0 {
		goto dP
	}
	ap = c1
dQ:
	qh = m.G1
	qi = m.G1
	if qi != 0 {
		goto dR
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ap&3 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c3&31 != 26 {
		goto h
	}
	if c3&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 & -131078
	ix = c3
	iy = iv
dS:
	qk = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	iz = ix
	iA = iy
	iB = base.B2i32(qk&64 == 0)
dT:
	if iB != 0 {
		goto dU
	}
	iC = 1
dV:
	if iC != 0 {
		goto dW
	}
dX:
	qn = m.G1
	if qn == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qx = m.G1
	if qx == 1 {
		i = a6
		j = d
		k = ae
		l = aA
		n = ad
		o = eM
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 9
		goto a
	}
	a9 = iI
	goto aR
dJ:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 24
	pV = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(pV)))
	pW = *(*int32)(unsafe.Add(a, uint32(a7)))
	pX = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	pZ = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	p0 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	p1 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eO = pW
	cY = p1
	cZ = pX
	c0 = pY
	iq = pZ
	ir = p0
	goto dK
w:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = iH
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = iE
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = eR
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 24
	iI = 0
	goto v
dL:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	eP = p8
	goto dM
dN:
	qa = m.G0
	eQ = qa - 16
	m.G0 = eQ
	is = 12
	qb = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb+is)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc+328)))
	c1 = qd
	c2 = eQ
	eR = eQ + is
	goto dO
dP:
	iu = 1
	m.StepsLeft = b - 1
	qf = Fn2812(m, c1, cY, cZ, iu, c0, eR)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == iu {
		iE = c1
		iF = cZ
		iG = c0
		iH = 0
		goto w
	}
	ap = qf
	goto dQ
dR:
	iz = cZ
	iA = c0
	iB = cY
	goto dT
h:
	c4 = int32(uint32(iv-12) >> 2)
	eS = 127
	qj = base.B2i32(uint32(c4) < uint32(eS))
	if uint32(c4) < uint32(eS) {
		goto dZ
	}
	iw = eS
d0:
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = iw<<19 | 1610612736
	ix = qj
	iy = c4
	goto dS
dZ:
	iw = c4
	goto d0
dU:
	iC = qh
	goto dV
dW:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(eP == 1) != 0 {
		goto d1
	}
d2:
	goto dX
d1:
	m.StepsLeft = b - 1
	Fn2813(m, ap)
	a = m.M
	b = m.StepsLeft
	iD = 1
	qm = m.G1
	if qm == iD {
		iE = ap
		iF = iz
		iG = iA
		iH = iD
		goto w
	}
	goto d2
dY:
	m.G0 = c2 + 16
	iI = ap
	goto v
aS:
	iJ = a9 + 20
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = a9 + 12
	*(*int64)(unsafe.Add(a, uint32(iK))) = 0
	bC = iJ
	bD = iK
	goto aT
aU:
	m.StepsLeft = b - 1
	qA = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		i = a6
		j = d
		k = ae
		l = bC
		n = bD
		o = a9
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 10
		goto a
	}
	c5 = qA
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = c5
	H = a6
	I = d
	J = c5
	K = bC
	L = bD
	D = a9
	N = V
	O = e
	P = w
	Q = F
	R = h
	S = f
	goto b
aY:
	if eT != 0 {
		goto d3
	}
	qE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eV = qE
d4:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	iO = *(*int32)(unsafe.Add(a, uint32(eV+iN<<2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	c7 = iO
	c8 = iN
	c9 = eV
	goto aZ
d3:
	eV = d + 12
	goto d4
a0:
	iP = 1
	m.StepsLeft = b - 1
	qG = Fn1416(m, iP, c)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == iP {
		i = c7
		j = d
		k = c6
		l = c8
		n = c9
		o = eU
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 11
		goto a
	}
	eW = qG
	goto a1
a3:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	iU = base.B2i32(iT <= eZ)
	if eX != 0 {
		goto d5
	}
	qK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	da = qK
d6:
	e0 = 2
	iV = *(*int32)(unsafe.Add(a, uint32(da+iT<<(uint(e0)%32))))
	iW = iU << (uint(e0) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(iW+(da+eZ<<(uint(e0)%32)))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = qL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iV
	bE = c + 16
	db = iW
	dc = iV
	dd = da
	de = eZ
	df = iU
	goto a4
d5:
	da = d + 12
	goto d6
a5:
	m.StepsLeft = b - 1
	qN = Fn1416(m, 2, bE)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		i = bE
		j = db
		k = dc
		l = dd
		n = de
		o = eY
		p = df
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 12
		goto a
	}
	e1 = qN
	goto a6
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	i1 = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	qR = base.B2i32(aB < aC)
	if aB < aC {
		goto d7
	}
	e4 = i1
d8:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+120))
	e5 = dg + 1
	i2 = dg + 2
	if aB < aC {
		goto d9
	}
	i3 = i1
ea:
	if e5 < i3 {
		goto eb
	}
	e6 = i2
ec:
	if aB < aC {
		goto ed
	}
	i4 = aC
ee:
	if dg < i4 {
		goto ef
	}
	e7 = e6
eg:
	if e2 != 0 {
		goto eh
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	bF = qS
ei:
	e8 = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(bF+aC<<(uint(e8)%32))))
	i6 = *(*int32)(unsafe.Add(a, uint32(bF+e4<<(uint(e8)%32))))
	qT = *(*int32)(unsafe.Add(a, uint32(bF+e7<<(uint(e8)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = qT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i5
	bG = c + 32
	dh = e7
	di = bF
	dj = i5
	dk = i6
	dl = e4
	dm = e6
	dn = e5
	do = i2
	goto a9
d7:
	e4 = aB
	goto d8
d9:
	i3 = aC
	goto ea
eb:
	e6 = e5
	goto ec
ed:
	i4 = aB
	goto ee
ef:
	e7 = dg
	goto eg
eh:
	bF = ba + 12
	goto ei
ba:
	m.StepsLeft = b - 1
	qV = Fn1416(m, 3, bG)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		i = bG
		j = ba
		k = dh
		l = di
		n = dj
		o = e3
		p = dk
		q = dl
		r = dm
		s = dn
		t = do
		u = f
		v = 13
		goto a
	}
	e9 = qV
	goto bb
bd:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fg
	if 2 <= G {
		goto ej
	}
	je = fa
	jf = fg
	jg = fb
	jh = fd
	ji = fe
	jj = ff
	jk = f
ek:
	q0 = *(*int32)(unsafe.Add(a, _consts[12]))
	ds = q0
	bH = je
	fn = jf
	bI = jg
	dt = jh
	bJ = ji
	bK = jj
	fo = jk
	goto be
ej:
	aD = 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = aD << 2
	i9 = *(*int32)(unsafe.Add(a, uint32(fh+(c+112))))
	ja = aD + i9
	dp = 0
	fi = c - -64
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = i9 + dp
	jb = *(*int32)(unsafe.Add(a, uint32(fi)))
	qZ = base.B2i32(fj < jb)
	if fj < jb {
		fk = dp
		dq = fj
		goto en
	}
	jc = dp + 1
	if jc != aD {
		dp = jc
		fi = fi + 4
		goto em
	}
	fk = aD
	dq = ja
en:
	jd = 2
	dr = c - -64 + fk<<(uint(jd)%32)
	fl = (aD - fk) << (uint(jd) % 32)
	if fl != 0 {
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(fh+(c+160)))) = dq
	fm = aD + 1
	if G != fm {
		aD = fm
		goto el
	}
	je = fm
	jf = fl
	jg = dr
	jh = dq
	ji = fh
	jj = ja
	jk = qZ
	goto ek
eo:
	base.MemoryCopy(m, dr+4, dr, fl)
	goto ep
bf:
	m.StepsLeft = b - 1
	q2 = Fn1414(m, ds, G)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		i = ds
		j = X
		k = bH
		l = fn
		n = bI
		o = fc
		p = dt
		q = bJ
		r = bb
		s = G
		t = bK
		u = fo
		v = 14
		goto a
	}
	Y = q2
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if q5&32 != 0 {
		goto eq
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	bL = q6
er:
	if bb <= 0 {
		dy = bH
		dz = bI
		dA = dt
		dB = bJ
		dC = bb
		dD = bK
		goto x
	}
	bM = X + 12
	jl = 0
	if 2 <= G {
		goto es
	}
	jt = bH
	ju = bI
	ft = jl
	jv = bJ
	jw = bb
	jx = bK
et:
	jy = ft << 2
	re = *(*int32)(unsafe.Add(a, uint32(c+160+jy)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if rf&32 != 0 {
		goto eu
	}
	rg = *(*int32)(unsafe.Add(a, uint32(X+20)))
	jz = rg
ev:
	rh = *(*int32)(unsafe.Add(a, uint32(jz+re<<2)))
	*(*int32)(unsafe.Add(a, uint32(bL+jy))) = rh
	dy = jt
	dz = ju
	dA = ft
	dB = jv
	dC = jw
	dD = jx
x:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 60
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dE&8192 != 0 {
		goto ew
	}
	jB = Y + 12
	*(*int32)(unsafe.Add(a, uint32(jB))) = G
	H = jB
	I = X
	J = dy
	K = dE
	L = dz
	D = Y
	N = dA
	O = dB
	P = dC
	Q = G
	R = dD
	S = bL
	goto b
eq:
	bL = Y + 12
	goto er
es:
	jm = 1
	if G <= jm {
		goto ex
	}
	fp = G
ey:
	fq = fp & 14
	du = X + 20
	dv = c + 160
	dw = bL
	jn = jl
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if q7&32 != 0 {
		goto eA
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(du)))
	jo = q8
eB:
	q9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	ra = *(*int32)(unsafe.Add(a, uint32(jo+q9<<2)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ra
	jp = 4
	fr = *(*int32)(unsafe.Add(a, uint32(dv+jp)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if rb&32 != 0 {
		goto eC
	}
	rc = *(*int32)(unsafe.Add(a, uint32(du)))
	jq = rc
eD:
	jr = 2
	rd = *(*int32)(unsafe.Add(a, uint32(jq+fr<<(uint(jr)%32))))
	*(*int32)(unsafe.Add(a, uint32(dw+jp))) = rd
	js = 8
	fs = dw + js
	dx = jn + jr
	if fq != dx {
		dv = dv + js
		dw = fs
		jn = dx
		goto ez
	}
	if fp&1 == 0 {
		dy = bM
		dz = fs
		dA = dx
		dB = du
		dC = fr
		dD = fq
		goto x
	}
	jt = bM
	ju = fs
	ft = dx
	jv = du
	jw = fr
	jx = fq
	goto et
ex:
	fp = jm
	goto ey
eA:
	jo = bM
	goto eB
eC:
	jq = bM
	goto eD
eu:
	jz = bM
	goto ev
ew:
	jA = dE&-4161537 | G<<15
	*(*int32)(unsafe.Add(a, uint32(Y))) = jA
	H = jA
	I = X
	J = dy
	K = dE
	L = dz
	D = Y
	N = dA
	O = dB
	P = dC
	Q = G
	R = dD
	S = bL
	goto b
bj:
	rj = base.I32_div_s(C, int32(128))
	if C <= 2559 {
		dH = rj
		goto i
	}
	if uint32(C) <= 5119 {
		dH = int32(uint32(C) >> 6)
		goto i
	}
	if uint32(C) <= 10239 {
		dH = int32(uint32(C) >> 5)
		goto i
	}
	dH = int32(uint32(C) >> 4)
i:
	rk = base.I32_div_s(dH, int32(2))
	aE = base.B2i32(rk < y)
	goto bk
bl:
	jD = rl
	goto bm
bn:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(g == 15) != 0 {
		goto eE
	}
	W = dG
eF:
	r4 = m.G1
	if r4 == 0 {
		goto eG
	}
	dK = dF
eH:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(g == 16) != 0 {
		goto eI
	}
	A = bN
eJ:
	sz = m.G1
	if sz == 0 {
		goto eK
	}
	dM = dK
eL:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(g == 17) != 0 {
		goto eM
	}
	aa = bd
eN:
	sE = m.G1
	if sE == 0 {
		goto eO
	}
	jV = dM
	jW = aE
	jX = bc
	jY = C
	bh = bf
eP:
	bR = jV
	bS = jW
	bT = jX
	bU = jY
	fC = be
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(g == 18) != 0 {
		goto eR
	}
	fD = fC
eS:
	sK = m.G1
	if sK == 0 {
		goto eT
	}
	j3 = bR
	aq = bS
	j4 = bT
	bV = bU
	bW = fD
eU:
	sL = m.G1
	if sL == 0 {
		goto eV
	}
	fG = j3
	fH = j4
eW:
	sM = m.G1
	if sM == 0 {
		goto eX
	}
	ka = fG
	bj = z
	kb = aq
	kc = fH
	aF = y
eY:
	kd = ka
	fK = Z
	ar = kb
	ke = kc
	fL = bV
	dO = bW
	as = bh
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = m.G1
	if sP == 0 {
		goto e0
	}
	dP = kd
	ah = ke
e1:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(g == 19) != 0 {
		goto e2
	}
	dQ = fK
e3:
	sU = m.G1
	if sU == 0 {
		goto e4
	}
	dR = dP
	bk = fL
e5:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(g == 20) != 0 {
		goto e6
	}
	dS = dR
e7:
	sZ = m.G1
	if sZ == 0 {
		goto e8
	}
	dT = dQ
	bZ = dO
e9:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(g == 21) != 0 {
		goto fa
	}
	fM = dT
fb:
	s4 = m.G1
	if s4 == 0 {
		goto fc
	}
	kj = dS
	kk = ar
	kl = as
fd:
	dV = kj
	b0 = bj
	b1 = fM
	b2 = kk
	b3 = ah
	b4 = bk
	b5 = aF
	b6 = bZ
	b7 = kl
j:
	s6 = m.G1
	if s6 == 0 {
		goto fe
	}
	fN = dV
	ai = b0
	bl = b1
	ko = b2
	dW = b3
	fO = aa
	b8 = b4
	bm = b5
	dX = b6
	b9 = b7
	ca = A
	cb = W
	goto bo
eE:
	bg = 0
	rn = m.G1
	if rn == 2 {
		goto ff
	}
	fu = bg
	fv = bg
	bP = 17887808
	jE = bg
	jF = bg
fg:
	rx = m.G1
	if rx == 2 {
		goto fh
	}
	fw = bg
fi:
	rE = m.G1
	if rE == 0 {
		goto fj
	}
	fy = jE
	jH = bg
	dI = jF
fk:
	rH = m.G1
	if rH == 0 {
		goto fl
	}
	dJ = fu
fm:
	rJ = m.G1
	jI = 0
	if base.B2i32(rJ == jI)|base.B2i32(fw == jI) != 0 {
		goto fn
	}
fo:
	rL = m.G1
	if rL == 0 {
		goto fp
	}
	fz = dJ
fq:
	rM = m.G1
	if rM == 0 {
		goto fr
	}
	fA = dI
fs:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fw == 1) != 0 {
		goto ft
	}
	jL = bP
fu:
	rT = m.G1
	if rT == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r3 = m.G1
	if r3 == 1 {
		i = dF
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = bN
		u = dG
		v = 15
		goto a
	}
	W = jP
	goto eF
ff:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 20
	rr = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(bO)))
	rt = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	fu = rs
	fv = rt
	bP = ru
	jE = rw
	jF = rv
	goto fg
z:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = jO
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 4
	rZ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jM
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fy
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 20
	jP = 0
	goto y
fh:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	fw = rD
	goto fi
fj:
	rF = m.G0
	fx = rF - 16
	m.G0 = fx
	jG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = jG
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(bP+60))))
	fy = fx
	jH = base.B2i32(rG&2 == 0)
	dI = jG
	goto fk
fl:
	if jH != 0 {
		fz = fu
		goto fq
	}
	rI = *(*int32)(unsafe.Add(a, _consts[30]))
	dJ = rI
	goto fm
fn:
	jJ = 0
	m.StepsLeft = b - 1
	Fn2345(m, dJ, 16887556, jJ)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		jM = dJ
		jN = dI
		jO = jJ
		goto z
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	rN = *(*int32)(unsafe.Add(a, uint32(dI+28)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN+12)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO+328)))
	fA = rP
	goto fs
ft:
	m.StepsLeft = b - 1
	rR = Fn2823(m, fA, fz, 0, fv, bP, 24)
	a = m.M
	b = m.StepsLeft
	jK = 1
	rS = m.G1
	if rS == jK {
		jM = fz
		jN = fA
		jO = jK
		goto z
	}
	jL = rR
	goto fu
fv:
	m.G0 = fy + 16
	jP = jL
	goto y
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = W
	dK = W + 20
	goto eH
eI:
	r6 = m.G1
	if r6 == 2 {
		goto fw
	}
	dL = y
fx:
	sd = m.G1
	se = m.G1
	if se == 2 {
		goto fy
	}
	jQ = 0
fz:
	if base.B2i32(sd == 0)|base.B2i32(jQ == 0) != 0 {
		goto fA
	}
	jR = dL
fB:
	sn = m.G1
	if sn == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	sy = m.G1
	if sy == 1 {
		i = dK
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = bN
		u = W
		v = 16
		goto a
	}
	A = jT
	goto eJ
fw:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	dL = sc
	goto fx
fD:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = 0
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	jS = 4
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + jS
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(su))) = dL
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + jS
	jT = 0
	goto A
fy:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	jQ = sk
	goto fz
fA:
	m.StepsLeft = b - 1
	sl = Fn5806(m, 18005712, dL)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		goto fD
	}
	jR = sl
	goto fB
fC:
	jT = jR
	goto A
eK:
	*(*int32)(unsafe.Add(a, uint32(dK))) = A
	sA = *(*int32)(unsafe.Add(a, _consts[12]))
	dM = sA
	goto eL
eM:
	m.StepsLeft = b - 1
	sC = Fn1414(m, dM, y)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		i = dM
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = A
		u = W
		v = 17
		goto a
	}
	aa = sC
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	jU = 0
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if sF&32 != 0 {
		goto fE
	}
	sG = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	fB = sG
fF:
	jV = fB
	jW = jU
	jX = C - 1
	jY = jU
	bh = fB
	goto eP
fE:
	fB = aa + 12
	goto fF
eR:
	m.StepsLeft = b - 1
	sI = Fn5133(m, Z, bT)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		i = bR
		j = z
		k = Z
		l = bS
		n = bT
		o = aa
		p = bU
		q = y
		r = fC
		s = bh
		t = A
		u = W
		v = 18
		goto a
	}
	fD = sI
	goto eS
eT:
	fE = bU + fD
	*(*int32)(unsafe.Add(a, uint32(bR))) = fE
	if bS < fE {
		goto fG
	}
	fF = bS
fH:
	jZ = 1
	j0 = bT - jZ
	j1 = bR + 4
	dN = bU + jZ
	j2 = base.B2i32(y != dN)
	if y != dN {
		bR = j1
		bS = fF
		bT = j0
		bU = dN
		fC = j2
		goto eQ
	}
	j3 = j1
	aq = fF
	j4 = j0
	bV = dN
	bW = j2
	goto eU
fG:
	fF = fE
	goto fH
eV:
	j5 = *(*int32)(unsafe.Add(a, uint32(z)))
	fG = base.B2i32(j5&8192 == 0)
	fH = j5
	goto eW
eX:
	if fG == 0 {
		goto fI
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	j6 = base.B2i32(bX <= aq)
	if j6 == 0 {
		goto fJ
	}
	dV = j6
	b0 = z
	b1 = Z
	b2 = aq
	b3 = bX
	b4 = bV
	b5 = 0
	b6 = bW
	b7 = bh
	goto j
B:
	j9 = base.B2i32(bY <= 0)
	if bY <= 0 {
		dV = j9
		b0 = fJ
		b1 = Z
		b2 = aq
		b3 = fI
		b4 = bV
		b5 = bY
		b6 = bW
		b7 = bh
		goto j
	}
	ka = j9
	bj = fJ
	kb = 0
	kc = fI
	aF = bY
	goto eY
fK:
	if uint32(y) < uint32(bi) {
		goto fL
	}
	j8 = bi
fM:
	fI = bi
	bY = j8
	fJ = z + 12
	goto B
fI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	bi = int32(uint32(fH)>>15) & 127
	sN = base.B2i32(aq < bi)
	if aq < bi {
		goto fK
	}
	dV = sN
	b0 = z
	b1 = Z
	b2 = aq
	b3 = bi
	b4 = bV
	b5 = 0
	b6 = bW
	b7 = bh
	goto j
fJ:
	if y < bX {
		goto fN
	}
	j7 = bX
fO:
	sO = *(*int32)(unsafe.Add(a, uint32(z+20)))
	fI = bX
	bY = j7
	fJ = sO
	goto B
fN:
	j7 = y
	goto fO
fL:
	j8 = y
	goto fM
e0:
	sQ = *(*int32)(unsafe.Add(a, uint32(as)))
	dP = c + 60
	ah = sQ
	goto e1
e2:
	m.StepsLeft = b - 1
	sS = Fn5818(m, A, ar, dP)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		i = dP
		j = bj
		k = fK
		l = ar
		n = ah
		o = aa
		p = fL
		q = aF
		r = dO
		s = as
		t = A
		u = W
		v = 19
		goto a
	}
	dQ = sS
	goto e3
e4:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dR = c + 60
	bk = sV
	goto e5
e6:
	m.StepsLeft = b - 1
	sX = Fn5818(m, A, ah, dR)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		i = dR
		j = bj
		k = dQ
		l = ar
		n = ah
		o = aa
		p = bk
		q = aF
		r = dO
		s = as
		t = A
		u = W
		v = 20
		goto a
	}
	dS = sX
	goto e7
e8:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dQ != 0 {
		goto fP
	}
	kf = ar
fQ:
	dT = kf
	bZ = s0
	goto e9
fP:
	kf = bk
	goto fQ
fa:
	m.StepsLeft = b - 1
	s2 = Fn5821(m, A, ah, dT)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		i = dS
		j = bj
		k = dT
		l = ar
		n = ah
		o = aa
		p = bk
		q = aF
		r = bZ
		s = as
		t = A
		u = W
		v = 21
		goto a
	}
	fM = s2
	goto fb
fc:
	if dS != 0 {
		goto fR
	}
	kg = ah
fS:
	s5 = *(*int32)(unsafe.Add(a, uint32(bj+kg<<2)))
	*(*int32)(unsafe.Add(a, uint32(as))) = s5
	kh = as + 4
	dU = ar + 1
	ki = base.B2i32(aF != dU)
	if aF != dU {
		kd = ki
		fK = fM
		ar = dU
		ke = ah
		fL = bk
		dO = bZ
		as = kh
		goto eZ
	}
	kj = ki
	kk = dU
	kl = kh
	goto fd
fR:
	kg = bZ
	goto fS
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 112
	km = 20
	*(*int32)(unsafe.Add(a, uint32(W+km))) = 0
	s7 = *(*int32)(unsafe.Add(a, uint32(A+km)))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if !(5 <= uint32(s8)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, s7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, A)
	a = m.M
	b = m.StepsLeft
	kn = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = kn
	s9 = *(*int32)(unsafe.Add(a, uint32(kn)))
	kN = s9
	fW = b0
	fX = b1
	kO = b2
	fY = b3
	bn = aa
	fZ = b4
	cd = b5
	f0 = b6
	f1 = b7
	f2 = A
	f3 = W
	goto bG
bp:
	if fN != 0 {
		goto fT
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	kp = tb
fU:
	tc = *(*int32)(unsafe.Add(a, _consts[12]))
	dY = tc
	at = kp
	goto bq
fT:
	kp = int32(uint32(dW)>>15) & 127
	goto fU
br:
	m.StepsLeft = b - 1
	te = Fn1414(m, dY, at)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		i = dY
		j = ai
		k = bl
		l = at
		n = dW
		o = fO
		p = b8
		q = bm
		r = dX
		s = b9
		t = ca
		u = cb
		v = 22
		goto a
	}
	B = te
	goto bs
bt:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	th = base.B2i32(kq&32 == 0)
	if kq&32 == 0 {
		goto fV
	}
	ks = th
	kt = ai + 12
fW:
	fP = ks
	dZ = kt
	goto bu
fV:
	kr = ai + 20
	ti = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = kr
	kt = ti
	goto fW
bv:
	m.StepsLeft = b - 1
	Fn1418(m, B, 0, at, dZ, B)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		i = fP
		j = ai
		k = bl
		l = at
		n = dZ
		o = B
		p = b8
		q = bm
		r = dX
		s = b9
		t = ca
		u = cb
		v = 23
		goto a
	}
	goto bw
bx:
	ku = *(*int32)(unsafe.Add(a, uint32(B)))
	if ku&8192 != 0 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(B+12))) = at
fY:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(B+4))) = fQ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = B
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	tm = base.B2i32(kv&32 == fQ)
	if kv&32 == fQ {
		goto fZ
	}
	kx = tm
	ky = B + 12
f0:
	kz = kx
	kA = ky
	kB = b8 - 1
	kC = bm
	goto by
fX:
	*(*int32)(unsafe.Add(a, uint32(B))) = ku&-4161537 | at<<15
	goto fY
fZ:
	kw = B + 20
	tn = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = kw
	ky = tn
	goto f0
bA:
	m.StepsLeft = b - 1
	tp = Fn5133(m, bl, cc)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		i = fR
		j = ai
		k = bl
		l = aG
		n = cc
		o = B
		p = d0
		q = bm
		r = fS
		s = b9
		t = ca
		u = cb
		v = 24
		goto a
	}
	fT = tp
	goto bB
bC:
	d1 = aG + fT<<2
	fU = *(*int32)(unsafe.Add(a, uint32(d1)))
	ts = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ts
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	kD = 1
	kE = cc - kD
	kF = aG + 4
	fV = d0 - kD
	if fV != 0 {
		fR = d1
		aG = kF
		cc = kE
		d0 = fV
		fS = fU
		goto bz
	}
	kG = d1
	kH = kF
	kI = kE
	kJ = fV
	kK = fU
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 160
	kL = B + 4
	tu = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(kL))) = tu
	kM = kL
	goto bF
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d2&8192 == 0 {
		kQ = bn + 12
		*(*int32)(unsafe.Add(a, uint32(kQ))) = cd
		kR = kQ
		kS = d2
		goto bI
	}
	kP = d2&-4161537 | cd<<15
	*(*int32)(unsafe.Add(a, uint32(bn))) = kP
	H = kP
	I = fW
	J = fX
	K = d2
	L = fY
	D = bn
	N = fZ
	O = cd
	P = f0
	Q = f1
	R = f2
	S = f3
	goto b
bJ:
	m.G0 = c + 208
	m.StepsLeft = b
	return D
bL:
	ty = *(*int32)(unsafe.Add(a, _consts[29]))
	f4 = ty
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2345(m, f4, 16820117, 0)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		i = f4
		j = kU
		k = kV
		l = kW
		n = kX
		o = kY
		p = kZ
		q = k0
		r = k1
		s = k2
		t = k3
		u = k4
		v = 25
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ax, xD, xE, xF, xG, xH, av, xI, xJ, xK, xL, xM, xN, xO, xP, xQ int32
	var xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6 int32
	var dR, f0, f1, dS, pI, pJ, kX, pK, kY, pL, kZ, pM, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, lc, x7, x8, x9, ya, yb, yc, yd int32
	var ld, ye, yf, le, yg, yh, lf, f2, lg, dT, lh, bK, yi, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, pW, c, d, k, aq, pX, bc, pY, f, li int32
	var b, u, lj, Y, b4, lk, l, aa, ab, n, o, p, q, r, v, s int32
	var t, yj, pZ, p0, yk, ll, cD, yl, ym, yn, f3, yo, p1, yp, yq, p2 int32
	var yr, ys, p3, de, dU, yt, p4, yu, dV, f4, yv, yw, p5, yx, yy, p6 int32
	var yz, p7, p8, an, yA, p9, yB, am, f5, yC, yD, lm, qa, qb, yE, ln int32
	var f6, f7, ae, yF, yG, yH, f8, yI, yJ, yK, qc, yL, yM, qd, ag, dW int32
	var yN, yO, f9, yP, qe, yQ, yR, yS, qf, lo, yT, qg, qh, ah, ap, af int32
	var yU, qi, yV, qj, yW, qk, yX, yY, df, yZ, y0, y1, bL, y2, ql, qm int32
	var ga, y3, y4, qn, gb, y5, y6, qo, gc, y7, y8, qp, gd, y9, za, qq int32
	var ge, zb, zc, qr, gf, zd, ze, qs, qt, gg, zf, zg, qu, qv, gh, zh int32
	var zi, zj, qw, gi, zk, zl, zm, qx, gj, zn, zo, qy, gk, zp, zq, qz int32
	var gl, zr, zs, qA, gm, zt, zu, qB, gn, zv, zw, qC, gp, zx, zy, lp int32
	var gq, zz, qD, zA, qE, gr, zB, zC, qF, lq, gs, zD, qG, zE, qH, gt int32
	var zF, zG, lr, gu, zH, zI, qI, ls, gv, zJ, zK, qJ, lt, aD, zL, zM int32
	var gw, zN, zO, zP, cE, zQ, zR, gx, dg, zS, zT, qK, zU, gy, gz, zV int32
	var qL, zW, zX, zY, qM, gA, zZ, gB, z0, z1, z2, bM, z3, qN, qO, qP int32
	var lu, aY, bN, z4, z5, z6, gC, dh, z7, z8, z9, gD, Aa, Ab, Ac, gE int32
	var Ad, Ae, lv, lw, Af, qQ, Ag, gF, gG, Ah, qR, Ai, Aj, Ak, qS, dX int32
	var Al, dY, Am, An, gH, Ao, Ap, Aq, gI, Ar, As, qT, At, gJ, gK, Au int32
	var qU, Av, Aw, Ax, qV, lx, Ay, gL, dZ, Az, ly, gM, d0, d1, gN, gO int32
	var AA, gP, AB, AC, AD, gQ, AE, qW, AF, qX, qY, lz, lA, d2, lB, di int32
	var lC, AG, AH, gR, AI, qZ, AJ, AK, d3, AL, q0, AM, q1, q2, cF, lD int32
	var az, d4, aI, d5, AN, AO, gS, AP, AQ, AR, lE, AS, AT, q3, AU, gT int32
	var gU, AV, q4, AW, AX, AY, q5, gV, AZ, gW, A0, A1, A2, bO, A3, q6 int32
	var q7, q8, lF, aZ, bP, A4, A5, gX, A6, A7, A8, b5, A9, Ba, gY, Bb int32
	var Bc, Bd, dj, Be, Bf, Bg, gZ, g0, cG, Bh, q9, Bi, g1, g2, Bj, ra int32
	var Bk, Bl, Bm, rb, d6, Bn, d7, Bo, Bp, g3, Bq, Br, Bs, g4, Bt, Bu int32
	var rc, Bv, g5, g6, Bw, rd, Bx, By, Bz, re, lG, BA, g7, d8, BB, dk int32
	var cH, bd, lH, rf, bQ, b6, dl, BC, g8, BD, BE, BF, be, BG, BH, rg int32
	var BI, g9, BJ, BK, lI, rh, ri, BL, rj, lJ, lK, ha, d9, ea, BM, rk int32
	var BN, hb, hc, BO, rl, BP, BQ, BR, rm, lL, BS, rn, lM, BT, ro, rp int32
	var rq, rr, rs, rt, ru, rv, lN, lO, rw, BU, rx, BV, ry, rz, hd, rA int32
	var he, lP, lQ, lR, hf, lS, BW, rB, hg, hh, BX, BY, BZ, hi, B0, rC int32
	var B1, rD, rE, lT, eb, rF, lU, lV, lW, hj, lX, B2, rG, B3, hk, hl int32
	var B4, rH, B5, B6, B7, rI, lY, B8, b7, rJ, rK, a0, lZ, dm, cI, b8 int32
	var dn, B9, Ca, rL, Cb, l4, hm, Cc, Cd, Ce, hn, Cf, Cg, Ch, rM, Ci int32
	var Cj, rN, bR, ec, Ck, Cl, do, Cm, rO, Cn, Co, Cp, rP, l5, Cq, l6 int32
	var Cr, Cs, ho, Ct, Cu, Cv, ed, Cw, l7, hp, Cx, Cy, Cz, CA, aE, rQ int32
	var hq, aR, hr, aM, aF, b9, aS, CB, hs, CC, rR, CD, rS, rT, CE, l8 int32
	var ht, hu, CF, CG, CH, hv, CI, CJ, CK, rU, CL, CM, rV, hw, ee, CN int32
	var CO, dp, CP, rW, CQ, CR, CS, rX, l9, CT, rY, hx, hy, CU, hz, CV int32
	var CW, CX, dq, CY, CZ, C0, rZ, r0, C1, hA, hB, a1, hC, aG, C2, C3 int32
	var r1, r2, C4, ma, hD, hE, C5, C6, C7, hF, C8, C9, Da, r3, Db, Dc int32
	var r4, aJ, ef, Dd, De, hG, Df, r5, Dg, Dh, Di, r6, mb, Dj, r7, a2 int32
	var mc, Dk, Dl, hH, Dm, Dn, eg, hI, Do, Dp, Dq, md, Dr, eh, Ds, r8 int32
	var Dt, hJ, hK, Du, r9, Dv, Dw, Dx, sa, hL, Dy, me, bS, hM, hN, Dz int32
	var DA, hO, DB, DC, DD, sb, sc, cJ, DE, ei, sd, se, DF, ej, hP, hQ int32
	var sf, DG, DH, DI, DJ, sg, mf, DK, mg, sh, hR, mh, ek, si, sj, mi int32
	var DL, sk, DM, hS, hT, DN, sl, DO, DP, DQ, sm, mj, DR, sn, so, sp int32
	var dr, ds, el, em, hU, en, DS, hV, hW, hX, DT, sq, DU, DV, hY, DW int32
	var DX, DY, sr, ss, mk, st, ml, mm, mn, su, sv, mo, sw, sx, DZ, mp int32
	var hZ, mq, h0, mr, ms, mt, h1, mu, mv, D0, D1, D2, sy, sz, sA, sB int32
	var sC, sD, sE, sF, mw, h2, sG, sH, D3, D4, aT, dt, bT, sI, bf, aC int32
	var cK, cL, bU, a3, cM, cN, D5, h3, D6, D7, h4, D8, D9, Ea, h5, Eb int32
	var Ec, sJ, Ed, sK, Ee, h6, h7, Ef, sL, Eg, Eh, Ei, sM, mx, Ej, my int32
	var Ek, sN, sO, El, h8, bV, h9, eo, Em, En, Eo, ia, Ep, Eq, Er, sP int32
	var Es, Et, sQ, sR, ib, ep, Eu, Ev, ic, Ew, sS, Ex, Ey, Ez, sT, mz int32
	var EA, sU, EB, du, dv, eq, er, es, EC, ED, EE, EF, sV, sW, sX, sY int32
	var sZ, s0, s1, s2, mA, id, s3, s4, EG, EH, s5, s6, s7, s8, s9, ta int32
	var tb, tc, mB, ie, td, te, EI, EJ, tf, tg, th, ti, tj, tk, tl, tm int32
	var mC, ig, tn, to, EK, EL, cO, ih, tp, mD, mE, cP, ii, ij, ik, mF int32
	var il, im, EM, et, in, EN, EO, EP, cQ, EQ, tq, tr, ER, ts, ES, tt int32
	var ET, io, dw, ip, tu, EU, EV, EW, EX, tv, mG, EY, Z, ai, aK, ao int32
	var aj, w, ak, mH, ac, dx, mI, ad, EZ, tw, tx, cR, al, E0, E1, iq int32
	var mJ, E2, E3, E4, ty, E5, aN, ay, aO, aU, tz, tA, tB, E6, cS, dy int32
	var mK, dz, E7, E8, E9, bC, Fa, Fb, tC, tD, tE, tF, ir, tG, Fc, tH int32
	var dA, a4, ar, Fd, is, Fe, Ff, it, Fg, Fh, Fi, iu, Fj, Fk, tI, Fl int32
	var tJ, Fm, iv, iw, Fn, tK, Fo, Fp, Fq, tL, mL, Fr, mM, bg, ix, Fs int32
	var Ft, iy, Fu, Fv, Fw, mN, Fx, iz, Fy, Fz, tM, mO, iA, FA, FB, iB int32
	var FC, FD, FE, tN, FF, FG, tO, eu, FH, FI, iC, FJ, tP, FK, FL, FM int32
	var tQ, mP, FN, iD, tR, FO, tS, tT, ca, tU, bD, mQ, mR, FP, FQ, mS int32
	var FR, FS, FT, iE, FU, FV, FW, tV, FX, FY, tW, ev, ew, FZ, F0, iF int32
	var F1, F2, tX, F3, F4, F5, tY, tZ, cT, F6, t0, F7, bh, ex, F8, F9 int32
	var Ga, t1, mT, iG, Gb, Gc, iH, Gd, Ge, Gf, t2, Gg, Gh, t3, ey, Gi int32
	var Gj, ez, Gk, t4, Gl, Gm, Gn, t5, iI, Go, t6, iJ, mU, Gp, t7, t8 int32
	var mV, dB, iK, Gq, t9, ua, Gr, dC, eA, mW, eB, eC, Gs, Gt, iL, eD int32
	var Gu, Gv, Gw, cb, Gx, Gy, ub, uc, eE, iM, eF, ud, ue, iN, iO, Gz int32
	var GA, iP, iQ, GB, GC, GD, iR, GE, uf, ug, bE, iS, bW, bi, mX, bF int32
	var bX, GF, GG, uh, GH, eG, cc, GI, GJ, ui, GK, iT, eH, uj, GL, GM int32
	var GN, GO, uk, mY, GP, ul, iU, bY, GQ, GR, iV, GS, GT, GU, iW, GV int32
	var um, un, uo, GW, up, mZ, GX, uq, GY, eI, iX, GZ, ur, G3, G4, G5 int32
	var us, iY, G6, m0, m1, eJ, ut, uu, G7, uv, G8, iZ, i0, uw, G9, Ha int32
	var Hb, Hc, ux, m2, Hd, uy, uz, uA, eK, i1, eL, m3, He, i2, i3, i4 int32
	var Hf, Hg, Hh, i5, Hi, Hj, Hk, uB, uC, uD, m4, m5, uE, uF, uG, m6 int32
	var m7, Hl, au, aA, bj, aV, a5, cU, m8, a6, eM, Hm, i6, Hn, Ho, uH int32
	var Hp, uI, Hq, i7, i8, uJ, Hr, Hs, Ht, Hu, uK, m9, Hv, na, cV, i9 int32
	var ja, Hw, Hx, jb, Hy, Hz, HA, uL, uM, eN, HB, HC, jc, HD, HE, HF int32
	var jd, HG, uN, aW, nb, bG, cd, HH, HI, HJ, je, HK, HL, HM, jf, HN int32
	var HO, HP, uO, HQ, uP, HR, jg, jh, HS, uQ, HT, HU, HV, uR, nc, HW int32
	var eO, nd, ji, ne, uS, HX, HY, jj, nf, ng, nh, ni, HZ, uT, jk, jl int32
	var jm, jn, H0, uU, H1, H2, eP, H3, H4, H5, uV, nj, jo, nk, nl, nm int32
	var jp, H6, H7, jq, H8, H9, Ia, uW, Ib, Ic, uX, eQ, eR, ce, dD, uY int32
	var dE, dF, Id, Ie, cW, If, uZ, Ig, Ih, Ii, u0, nn, Ij, u1, eS, dG int32
	var Ik, jr, js, jt, Il, Im, In, eT, Io, Ip, Iq, u2, no, np, nq, Ir int32
	var ju, Is, It, Iu, eU, Iv, eV, dH, eW, eX, eY, eZ, e0, e1, Iw, jv int32
	var jw, jx, jy, jz, jA, jB, jC, dI, jD, Ix, Iy, u3, u4, u5, u6, u7 int32
	var u8, u9, va, jE, nr, vb, Iz, vc, ns, vd, ve, vf, vg, vh, vi, jF int32
	var nt, vj, IA, IB, vk, dJ, jG, vl, nu, vm, vn, vo, vp, vq, jH, vr int32
	var vs, vt, jI, nv, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, IC int32
	var vF, ID, vG, e2, jJ, vH, vI, vJ, vK, vL, vM, vN, jK, vO, vP, vQ int32
	var jL, nw, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, IE, e3, dK int32
	var v2, e4, v3, nx, ny, nz, nA, e5, nB, nC, nD, e6, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, IF, nQ, v4, IG, nR, nS, IH, nT int32
	var II, IJ, IK, IL, IM, v5, IN, IO, jM, v6, IP, IQ, IR, IS, IT, IU int32
	var IV, v7, IW, IX, v8, IY, e7, v9, IZ, I0, I1, I2, wa, I3, I4, I5 int32
	var I6, I7, I8, I9, Ja, wb, Jb, Jc, Jd, Je, Jf, cf, cg, bk, ch, wc int32
	var wd, bZ, bH, ci, b0, cX, we, cY, cj, wf, ck, cZ, c0, c1, c2, c3 int32
	var c4, c5, cl, c6, c7, Jg, wg, Jh, wh, wi, bl, jN, jO, Ji, Jj, Jk int32
	var nU, Jl, Jm, Jn, jP, Jo, Jp, Jq, wj, Jr, Js, wk, c8, e8, Jt, Ju int32
	var c9, Jv, wl, Jw, Jx, Jy, wm, nV, Jz, wn, JA, jQ, e9, JB, JC, JD int32
	var jR, JE, wo, nW, JF, nX, nY, wp, nZ, wq, wr, ws, wt, wu, n0, wv int32
	var ww, wx, n1, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, JG int32
	var wK, JH, wL, fa, fb, da, fc, jS, db, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, JI, wM, wN int32
	var n2, wO, wP, wQ, wR, wS, wT, wU, wV, n3, wW, wX, wY, wZ, w0, w1 int32
	var w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, JJ, xc, dL, jT, n4, n5 int32
	var n6, n7, n8, n9, oa, jU, ob, oc, od, jV, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, JK, dM, jW, oq, or, os, ot, ou, ov, ow int32
	var jX, ox, oy, oz, jY, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int32
	var oL, JL, jZ, j0, j1, xd, j2, j3, j4, j5, j6, j7, j8, j9, fx, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, JM, xe, xf, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, oM, kA, kB, oN int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, JN, oO, oP, oQ, oR, oS, oT int32
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, JO, xg, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn int32
	var po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var JP, xh, cm, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, dN int32
	var fK, fL, dO, fM, fN, fO, fP, fQ, fR, fS, fT, fU, JQ, xi, xj, aX int32
	var a7, aH, fV, b1, fW, b2, aB, bm, aP, bn, bo, a8, a9, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, JR, kL, JS, JT, kM, bB, JU int32
	var JV, JW, kN, JX, JY, xk, JZ, xl, xm, J0, kO, fX, kP, J1, J2, kQ int32
	var J3, J4, J5, xn, J6, J7, xo, xp, fY, J8, J9, kR, Ka, xq, Kb, Kc int32
	var Kd, xr, pE, Ke, aQ, bI, ba, dP, dc, dQ, dd, aL, cn, bb, co, cp int32
	var b3, bJ, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, Kf, xs int32
	var pF, cC, Kg, Kh, kS, Ki, Kj, Kk, pG, Kl, xt, Km, Kn, xu, xv, Ko int32
	var kT, kU, kV, Kp, Kq, kW, Kr, Ks, Kt, xw, Ku, Kv, xx, pH, fZ, Kw int32
	var Kx, Ky, xy, xz, Kz, KA, KB, xA, xB, KC, KD, h, i, g, j, KE int32
	var KF, KG, xC, as, at, KH, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var KI, KJ, KK, KL, KM, KN, aw, KO, KP, KQ int32
	ax = 0
	xD = m.G1
	if xD == 2 {
		goto J
	}
	dR = l0
	f0 = l1
	f1 = l2
	dS = l3
	pI = ax
	pJ = ax
	kX = ax
	pK = ax
	kY = ax
	pL = ax
	kZ = ax
	pM = ax
	k0 = ax
	k1 = ax
	k2 = ax
	k3 = ax
	k4 = ax
	k5 = ax
	k6 = ax
	k7 = ax
	k8 = ax
	k9 = ax
	la = ax
	lb = ax
	lc = ax
K:
	x7 = m.G1
	if x7 == 2 {
		goto L
	}
	ld = ax
M:
	ye = m.G1
	if ye == 0 {
		goto N
	}
	f2 = pI
	lg = pJ
	dT = pK
	lh = pL
	bK = pM
O:
	yi = m.G1
	if yi == 0 {
		goto P
	}
	pN = k2
	pO = k4
	pP = k5
	pQ = k6
	pR = k7
	pS = k8
	pT = k9
	pU = la
	pV = lb
	pW = lc
Q:
	c = dR
	d = f0
	k = f1
	aq = dS
	pX = f2
	bc = lg
	pY = kX
	f = dT
	li = kY
	b = lh
	u = ld
	lj = kZ
	Y = bK
	b4 = k0
	lk = k1
	l = pN
	aa = k3
	ab = pO
	n = pP
	o = pQ
	p = pR
	q = pS
	r = pT
	v = pU
	s = pV
	t = pW
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	yj = m.G1
	if yj == 0 {
		goto S
	}
	ll = pX
	cD = pY
T:
	yl = m.G1
	if yl == 0 {
		goto U
	}
	f3 = ll
V:
	yo = m.G1
	p1 = 0
	if base.B2i32(yo == p1)|base.B2i32(u == p1) != 0 {
		goto W
	}
	p2 = f3
X:
	yr = m.G1
	if yr != 0 {
		goto Y
	}
	ys = *(*int32)(unsafe.Add(a, uint32(cD)))
	p3 = ys
Z:
	de = p2
	dU = p3
aa:
	yt = m.G1
	if yt == 0 {
		goto ab
	}
	dV = li
	f4 = lj
ac:
	yv = m.G1
	if yv|f4 == 0 {
		goto ad
	}
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	p7 = dU
af:
	p8 = f4
	an = p7
ag:
	yA = m.G1
	if yA == 0 {
		goto ah
	}
	am = bc
	f5 = p8
ai:
	yC = m.G1
	if yC == 0 {
		goto aj
	}
	ln = de
	f6 = cD
	f7 = dV
	ae = f5
ak:
	yF = m.G1
	if yF == 0 {
		goto al
	}
	f8 = ln
am:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(u == 2) != 0 {
		goto an
	}
	qc = f8
ao:
	yL = m.G1
	if yL == 0 {
		goto ap
	}
	qd = f6
aq:
	ag = qc
	dW = qd
ar:
	yN = m.G1
	if yN == 0 {
		goto as
	}
	f9 = f7
at:
	yP = m.G1
	if f9 != 0 {
		goto au
	}
	qe = 1
av:
	if qe != 0 {
		goto aw
	}
	lo = dW
ax:
	yT = m.G1
	if yT == 0 {
		goto ay
	}
	ah = lo
	ap = f9
	af = b4
az:
	yU = m.G1
	if yU == 0 {
		goto aA
	}
	df = ag
aB:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(u == 4) != 0 {
		goto aC
	}
	bL = af
aD:
	y2 = m.G1
	if y2 == 0 {
		goto aE
	}
	qm = df
	ga = bL
aF:
	y3 = m.G1
	if y3 == 0 {
		goto aG
	}
	qn = qm
	gb = ga
aH:
	y5 = m.G1
	if y5 == 0 {
		goto aI
	}
	qo = qn
	gc = gb
aJ:
	y7 = m.G1
	if y7 == 0 {
		goto aK
	}
	qp = qo
	gd = gc
aL:
	y9 = m.G1
	if y9 == 0 {
		goto aM
	}
	qq = qp
	ge = gd
aN:
	zb = m.G1
	if zb == 0 {
		goto aO
	}
	qr = qq
	gf = ge
aP:
	zd = m.G1
	if zd == 0 {
		goto aQ
	}
	qt = qr
	gg = gf
aR:
	zf = m.G1
	if zf == 0 {
		goto aS
	}
	qv = qt
	gh = gg
aT:
	zh = m.G1
	if zh == 0 {
		goto aU
	}
	qw = qv
	gi = gh
aV:
	zk = m.G1
	if zk == 0 {
		goto aW
	}
	qx = qw
	gj = gi
aX:
	zn = m.G1
	if zn == 0 {
		goto aY
	}
	qy = qx
	gk = gj
aZ:
	zp = m.G1
	if zp == 0 {
		goto a0
	}
	qz = qy
	gl = gk
a1:
	zr = m.G1
	if zr == 0 {
		goto a2
	}
	qA = qz
	gm = gl
a3:
	zt = m.G1
	if zt == 0 {
		goto a4
	}
	qB = qA
	gn = gm
a5:
	zv = m.G1
	if zv == 0 {
		goto a6
	}
	qC = qB
	gp = gn
a7:
	zx = m.G1
	if zx == 0 {
		goto a8
	}
	lp = qC
	gq = gp
a9:
	zz = m.G1
	if zz == 0 {
		goto ba
	}
	qE = lp
	gr = gq
bb:
	zB = m.G1
	if zB == 0 {
		goto bc
	}
	lq = qE
	gs = gr
bd:
	zD = m.G1
	if zD == 0 {
		goto be
	}
	qH = lq
	gt = gs
bf:
	zF = m.G1
	if zF == 0 {
		goto bg
	}
	lr = qH
	gu = gt
bh:
	zH = m.G1
	if zH == 0 {
		goto bi
	}
	ls = lr
	gv = gu
bj:
	zJ = m.G1
	if zJ == 0 {
		goto bk
	}
	lt = ls
	aD = gv
bl:
	zL = m.G1
	if zL == 0 {
		goto bm
	}
	gw = aq
bn:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(u == 5) != 0 {
		goto bo
	}
	cE = lt
bp:
	zQ = m.G1
	if zQ == 0 {
		goto bq
	}
	gx = gw
	dg = am
br:
	zS = m.G1
	if zS == 0 {
		goto bs
	}
	gy = gx
	gz = dg
bt:
	zV = m.G1
	if gy != 0 {
		goto bu
	}
	qL = 1
bv:
	if qL != 0 {
		goto bw
	}
	gA = gz
bx:
	zZ = m.G1
	if zZ == 0 {
		goto by
	}
	gB = gy
bz:
	z0 = m.G1
	if base.B2i32(z0 == 0)|base.B2i32(u == 7) != 0 {
		goto bA
	}
	bM = cE
bB:
	z3 = m.G1
	if z3 == 0 {
		goto bC
	}
	lu = gB
	aY = gA
	bN = an
bD:
	z4 = m.G1
	if z4 == 0 {
		goto bE
	}
	gC = lu
	dh = ap
bF:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(u == 8) != 0 {
		goto bG
	}
	gD = gC
bH:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(u == 9) != 0 {
		goto bI
	}
	gE = gD
bJ:
	Ad = m.G1
	if Ad == 0 {
		goto bK
	}
	lv = gE
	lw = dh
t:
	Af = m.G1
	if Af == 0 {
		goto bL
	}
	gF = lv
	gG = lw
bM:
	Ah = m.G1
	if gF != 0 {
		goto bN
	}
	qR = 1
bO:
	if qR != 0 {
		goto bP
	}
	dX = gG
bQ:
	Al = m.G1
	if Al != 0 {
		goto bR
	}
	dY = base.B2i32(uint32(aY) <= uint32(ah+dX))
bS:
	Am = m.G1
	if Am == 0 {
		goto bT
	}
	gH = dY
bU:
	Ao = m.G1
	if base.B2i32(Ao == 0)|base.B2i32(u == 11) != 0 {
		goto bV
	}
	gI = gH
bW:
	Ar = m.G1
	if Ar == 0 {
		goto bX
	}
	gJ = gI
	gK = ah
bY:
	Au = m.G1
	if gJ != 0 {
		goto bZ
	}
	qU = 1
b0:
	if qU != 0 {
		goto b1
	}
	lx = gK
b2:
	Ay = m.G1
	if Ay == 0 {
		goto b3
	}
	gL = gJ
	dZ = lx
i:
	Az = m.G1
	if Az == 0 {
		goto b4
	}
	ly = gL
	gM = bM
	d0 = aY
	d1 = dZ
	gN = dX
	gO = bN
u:
	AA = m.G1
	if AA == 0 {
		goto b5
	}
	gP = ly
b6:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(u == 13) != 0 {
		goto b7
	}
	gQ = d0
b8:
	AE = m.G1
	if AE == 0 {
		goto b9
	}
	qY = gP
	lz = gM
	lA = gQ
	d2 = d1
	lB = gN
	di = aD
	lC = gO
ca:
	AG = m.G1
	if AG == 0 {
		goto cb
	}
	gR = qY
cc:
	AI = m.G1
	if base.B2i32(AI == 0)|base.B2i32(u == 14) != 0 {
		goto cd
	}
	d3 = lA
ce:
	AL = m.G1
	if AL == 0 {
		goto cf
	}
	q2 = gR
	cF = lz
	lD = d3
	az = d2
	d4 = lB
	aI = di
	d5 = lC
cg:
	AN = m.G1
	if AN == 0 {
		goto ch
	}
	gS = q2
ci:
	AP = m.G1
	if base.B2i32(AP == 0)|base.B2i32(u == 15) != 0 {
		goto cj
	}
	lE = gS
ck:
	AS = m.G1
	if AS == 0 {
		goto cl
	}
	gT = lE
	gU = lD
cm:
	AV = m.G1
	if gT != 0 {
		goto cn
	}
	q4 = 1
co:
	if q4 != 0 {
		goto cp
	}
	gV = gU
cq:
	AZ = m.G1
	if AZ == 0 {
		goto cr
	}
	gW = gT
cs:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(u == 17) != 0 {
		goto ct
	}
	bO = d4
cu:
	A3 = m.G1
	if A3 == 0 {
		goto cv
	}
	lF = gW
	aZ = gV
	bP = d5
cw:
	A4 = m.G1
	if A4 == 0 {
		goto cx
	}
	gX = lF
cy:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(u == 18) != 0 {
		goto cz
	}
	b5 = cF
cA:
	A9 = m.G1
	if A9 == 0 {
		goto cB
	}
	gY = gX
cC:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(u == 19) != 0 {
		goto cD
	}
	dj = Y
cE:
	Be = m.G1
	if Be == 0 {
		goto cF
	}
	gZ = gY
	g0 = b5
	cG = dj
j:
	Bh = m.G1
	if Bh == 0 {
		goto cG
	}
	g1 = gZ
	g2 = g0
cH:
	Bj = m.G1
	if g1 != 0 {
		goto cI
	}
	ra = 1
cJ:
	if ra != 0 {
		goto cK
	}
	d6 = g2
cL:
	Bn = m.G1
	if Bn != 0 {
		goto cM
	}
	d7 = base.B2i32(uint32(aZ) <= uint32(d6+az))
cN:
	Bo = m.G1
	if Bo == 0 {
		goto cO
	}
	g3 = d7
cP:
	Bq = m.G1
	if base.B2i32(Bq == 0)|base.B2i32(u == 21) != 0 {
		goto cQ
	}
	g4 = g3
cR:
	Bt = m.G1
	if Bt == 0 {
		goto cS
	}
	g5 = g4
	g6 = az
cT:
	Bw = m.G1
	if g5 != 0 {
		goto cU
	}
	rd = 1
cV:
	if rd != 0 {
		goto cW
	}
	lG = g6
cX:
	BA = m.G1
	if BA == 0 {
		goto cY
	}
	g7 = g5
	d8 = lG
k:
	BB = m.G1
	if BB == 0 {
		goto cZ
	}
	dk = g7
	cH = d6
	bd = aZ
	lH = d8
	rf = bO
	bQ = cG
	b6 = aI
	dl = bP
c0:
	BC = m.G1
	if BC == 0 {
		goto c1
	}
	g8 = rf
c2:
	BD = m.G1
	if base.B2i32(BD == 0)|base.B2i32(u == 23) != 0 {
		goto c3
	}
	be = lH
c4:
	BG = m.G1
	if BG == 0 {
		goto c5
	}
	ha = dk
	d9 = g8
	ea = ae
c6:
	BM = m.G1
	if BM == 0 {
		goto c7
	}
	hb = ha
	hc = be
c8:
	BO = m.G1
	if hb != 0 {
		goto c9
	}
	rl = 1
da:
	if rl != 0 {
		goto db
	}
	lL = hc
dc:
	BS = m.G1
	if BS == 0 {
		goto dd
	}
	rn = hb
	lM = lL
de:
	BT = m.G1
	if BT == 0 {
		goto df
	}
	rq = rn
	rr = cH
	rs = bd
	rt = lM
	ru = d9
	rv = ea
	lN = bQ
	lO = b6
	rw = dl
dg:
	BU = m.G1
	if BU == 0 {
		goto dh
	}
	ry = rq
di:
	rz = ry
	hd = rr
	rA = rs
	he = rt
	lP = ru
	lQ = rv
	lR = lN
	hf = lO
	lS = rw
dj:
	BW = m.G1
	if BW == 0 {
		goto dk
	}
	hg = rz
	hh = rA
dl:
	BX = m.G1
	if base.B2i32(BX == 0)|base.B2i32(u == 25) != 0 {
		goto dm
	}
	hi = hh
dn:
	B0 = m.G1
	if B0 == 0 {
		goto do
	}
	rE = hg
	lT = hd
	eb = hi
	rF = he
	lU = lP
	lV = lQ
	lW = lR
	hj = hf
	lX = lS
dp:
	B2 = m.G1
	if B2 == 0 {
		goto dq
	}
	hk = rE
	hl = rF
dr:
	B4 = m.G1
	if hk != 0 {
		goto ds
	}
	rH = 1
dt:
	if rH != 0 {
		goto du
	}
	lY = hl
dv:
	B8 = m.G1
	if B8 == 0 {
		goto dw
	}
	b7 = hk
	rJ = lT
	rK = eb
	a0 = lY
	lZ = lU
	dm = lV
	cI = lW
	b8 = hj
	dn = lX
dx:
	B9 = m.G1
	if B9 == 0 {
		goto dy
	}
	l4 = rJ
	hm = rK
dz:
	Cc = m.G1
	if Cc == 0 {
		goto dA
	}
	hn = l4
dB:
	Cf = m.G1
	if base.B2i32(Cf == 0)|base.B2i32(u == 27) != 0 {
		goto dC
	}
	rM = hn
dD:
	Ci = m.G1
	if Ci != 0 {
		goto dE
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(hm)))
	rN = Cj
dF:
	bR = rM
	ec = rN
dG:
	Ck = m.G1
	if Ck == 0 {
		goto dH
	}
	do = lZ
dI:
	Cm = m.G1
	if do != 0 {
		goto dJ
	}
	rO = 1
dK:
	if rO != 0 {
		goto dL
	}
	l5 = ec
dM:
	Cq = m.G1
	if Cq == 0 {
		goto dN
	}
	l6 = l5
dO:
	Cr = m.G1
	if Cr == 0 {
		goto dP
	}
	ho = l6
dQ:
	Ct = m.G1
	if base.B2i32(Ct == 0)|base.B2i32(u == 29) != 0 {
		goto dR
	}
	ed = b8
dS:
	Cw = m.G1
	if Cw == 0 {
		goto dT
	}
	l7 = ho
	hp = ed
dU:
	Cx = m.G1
	if Cx == 0 {
		goto dV
	}
dW:
	Cy = m.G1
	if base.B2i32(Cy == 0)|base.B2i32(u == 30) != 0 {
		goto dX
	}
dY:
	CA = m.G1
	if CA == 0 {
		h = c
		i = d
		g = b
		j = hp
		goto a
	}
	aE = b7
	rQ = bR
	hq = l7
	aR = a0
	hr = do
	aM = dm
	aF = cI
	b9 = hp
	aS = dn
dZ:
	CB = m.G1
	if CB != 0 {
		goto d0
	}
	hs = base.B2i32(uint32(k) <= uint32(aR))
d1:
	CC = m.G1
	if CC == 0 {
		goto d2
	}
	l8 = hs
	ht = hq
	hu = hr
d3:
	CF = m.G1
	if CF == 0 {
		goto d4
	}
	hv = l8
d5:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(u == 31) != 0 {
		goto d6
	}
	rU = hv
d7:
	CL = m.G1
	if CL == 0 {
		goto d8
	}
	rV = ht
d9:
	hw = rU
	ee = rV
ea:
	CN = m.G1
	if CN == 0 {
		goto eb
	}
	dp = hu
ec:
	CP = m.G1
	if dp != 0 {
		goto ed
	}
	rW = 1
ee:
	if rW != 0 {
		goto ef
	}
	l9 = ee
eg:
	CT = m.G1
	if CT == 0 {
		goto eh
	}
	hx = hw
	hy = l9
ei:
	CU = m.G1
	if CU == 0 {
		goto ej
	}
	hz = hx
ek:
	CV = m.G1
	if base.B2i32(CV == 0)|base.B2i32(u == 33) != 0 {
		goto el
	}
	dq = b9
em:
	CY = m.G1
	if CY == 0 {
		goto en
	}
	rZ = hz
	r0 = dq
eo:
	C1 = m.G1
	if C1 == 0 {
		goto ep
	}
eq:
	hA = rZ
	hB = hy
	a1 = aR
	hC = dp
	aG = r0
l:
	C2 = m.G1
	if C2 == 0 {
		goto er
	}
	ma = hA
	hD = hB
	hE = hC
es:
	C5 = m.G1
	if C5 == 0 {
		goto et
	}
	hF = ma
eu:
	C8 = m.G1
	if base.B2i32(C8 == 0)|base.B2i32(u == 34) != 0 {
		goto ev
	}
	r3 = hF
ew:
	Db = m.G1
	if Db == 0 {
		goto ex
	}
	r4 = hD
ey:
	aJ = r3
	ef = r4
ez:
	Dd = m.G1
	if Dd == 0 {
		goto eA
	}
	hG = hE
eB:
	Df = m.G1
	if hG != 0 {
		goto eC
	}
	r5 = 1
eD:
	if r5 != 0 {
		goto eE
	}
	mb = ef
eF:
	Dj = m.G1
	if Dj == 0 {
		goto eG
	}
	a2 = mb
	mc = hG
eH:
	Dk = m.G1
	if Dk == 0 {
		goto eI
	}
	hH = mc
eJ:
	Dm = m.G1
	if Dm == 0 {
		goto eK
	}
	eg = a1
	hI = hH
eL:
	Do = m.G1
	if base.B2i32(Do == 0)|base.B2i32(u == 36) != 0 {
		goto eM
	}
	md = hI
eN:
	Dr = m.G1
	if Dr != 0 {
		goto eO
	}
	eh = md - 43
eP:
	Ds = m.G1
	if Ds == 0 {
		goto eQ
	}
	hJ = eg
	hK = eh
eR:
	Du = m.G1
	if hK != 0 {
		goto eS
	}
	r9 = 1
eT:
	if r9 != 0 {
		goto eU
	}
	hL = hJ
eV:
	Dy = m.G1
	if Dy == 0 {
		goto eW
	}
	bS = a2
	hM = hK
	hN = aS
eX:
	Dz = m.G1
	if Dz == 0 {
		goto eY
	}
	hO = hM
eZ:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(u == 38) != 0 {
		goto e0
	}
	sb = hN
e1:
	sc = hO
	cJ = sb
e2:
	DE = m.G1
	if DE == 0 {
		goto e3
	}
	ej = aE
	hP = hL
	hQ = sc
e4:
	if uint32(bS) < uint32(k) {
		goto e5
	}
	sf = 0
e6:
	DG = m.G1
	if DG|ej == 0 {
		mf = sf
		goto e7
	}
	DH = m.G1
	if base.B2i32(DH == 0)|base.B2i32(u == 39) != 0 {
		goto e8
	}
	sg = k
e9:
	mf = sg
e7:
	DK = m.G1
	if DK == 0 {
		goto fa
	}
	hR = mf
	mh = ej
	ek = bS
	si = hP
	sj = hQ
	mi = cJ
fb:
	DL = m.G1
	if DL == 0 {
		goto fc
	}
	hS = si
	hT = sj
fd:
	DN = m.G1
	if hT != 0 {
		goto fe
	}
	sl = 1
ff:
	if sl != 0 {
		goto fg
	}
	mj = hS
fh:
	DR = m.G1
	if DR == 0 {
		goto fi
	}
	so = ek
	sp = mj
fj:
	dr = hR
	ds = mh
	el = so
	em = sp
	hU = hT
	en = mi
m:
	DS = m.G1
	if DS == 0 {
		goto fk
	}
	hV = hU
	hW = aM
	hX = ab
fl:
	DT = m.G1
	if base.B2i32(DT == 0)|base.B2i32(u == 41) != 0 {
		goto fm
	}
	hY = aG
fn:
	DW = m.G1
	if DW == 0 {
		goto fo
	}
	sr = dr
	ss = f
fp:
	mk = sr
	st = ds
	ml = el
	mm = em
	mn = ss
	su = hV
	sv = hW
	mo = hY
	sw = en
	sx = hX
fq:
	DZ = m.G1
	if DZ == 0 {
		goto fr
	}
	mp = mk
	hZ = st
	mq = ml
	h0 = mm
	mr = mn
	ms = su
	mt = sv
	h1 = mo
	mu = sw
	mv = sx
fs:
	D0 = m.G1
	if base.B2i32(D0 == 0)|base.B2i32(u == 42) != 0 {
		goto ft
	}
fu:
	D2 = m.G1
	if D2 == 0 {
		goto fv
	}
	sy = mp
	sz = hZ
	sA = aJ
	sB = mq
	sC = h0
	sD = mr
	sE = ms
	sF = mt
	mw = aF
	h2 = h1
	sG = mu
	sH = mv
fw:
	D3 = m.G1
	if D3 == 0 {
		goto fx
	}
	aT = sy
	dt = sz
	bT = sA
	sI = sB
	bf = sC
	aC = sD
	cK = sE
	cL = sF
	bU = mw
	a3 = h2
	cM = sG
	cN = sH
fy:
	D5 = m.G1
	if D5 != 0 {
		goto fz
	}
	h3 = base.B2i32(uint32(aT) <= uint32(bf))
fA:
	D6 = m.G1
	if D6 == 0 {
		goto fB
	}
	h4 = h3
fC:
	D8 = m.G1
	if base.B2i32(D8 == 0)|base.B2i32(u == 43) != 0 {
		goto fD
	}
	h5 = h4
fE:
	Eb = m.G1
	if Eb == 0 {
		goto fF
	}
	h6 = dt
	h7 = h5
fG:
	Ef = m.G1
	if h6 != 0 {
		goto fH
	}
	sL = 1
fI:
	if sL != 0 {
		goto fJ
	}
	mx = h7
fK:
	Ej = m.G1
	if Ej == 0 {
		goto fL
	}
	h8 = h6
	bV = mx
	h9 = bf
	eo = cK
fM:
	Em = m.G1
	if Em == 0 {
		goto fN
	}
	ia = h8
fO:
	Ep = m.G1
	if base.B2i32(Ep == 0)|base.B2i32(u == 45) != 0 {
		goto fP
	}
	sP = bT
fQ:
	Es = m.G1
	if Es == 0 {
		goto fR
	}
	sQ = h9
fS:
	sR = ia
	ib = sP
	ep = sQ
fT:
	Eu = m.G1
	if Eu == 0 {
		goto fU
	}
	ic = sR
fV:
	Ew = m.G1
	if ic != 0 {
		goto fW
	}
	sS = 1
fX:
	if sS != 0 {
		goto fY
	}
	mz = ep
fZ:
	EA = m.G1
	if EA == 0 {
		goto f0
	}
	du = ic
	dv = ib
	eq = bV
	er = mz
	es = eo
n:
	EC = m.G1
	if EC == 0 {
		goto f1
	}
f2:
	ED = m.G1
	if base.B2i32(ED == 0)|base.B2i32(u == 47) != 0 {
		goto f3
	}
f4:
	EF = m.G1
	if EF == 0 {
		h = c
		i = d
		g = b
		j = a3
		goto a
	}
	sV = aT
	sW = du
	sX = dv
	sY = eq
	sZ = er
	s0 = aC
	s1 = es
	s2 = cL
	mA = bU
	id = a3
	s3 = cM
	s4 = cN
f5:
	EG = m.G1
	if EG == 0 {
		goto f6
	}
	s5 = sV
	s6 = sW
	s7 = sX
	s8 = sY
	s9 = sZ
	ta = s0
	tb = s1
	tc = s2
	mB = mA
	ie = id
	td = s3
	te = s4
f7:
	EI = m.G1
	if EI == 0 {
		goto f8
	}
	tf = s5
	tg = s6
	th = s7
	ti = s8
	tj = s9
	tk = ta
	tl = tb
	tm = tc
	mC = mB
	ig = ie
	tn = td
	to = te
f9:
	EK = m.G1
	if EK == 0 {
		goto ga
	}
	cO = tf
	ih = tg
	tp = th
	mD = ti
	mE = tj
	cP = tk
	ii = tl
	ij = tm
	ik = mC
	mF = ig
	il = tn
	im = to
gb:
	EM = m.G1
	if EM == 0 {
		goto gc
	}
	et = tp
	in = mD
gd:
	EN = m.G1
	if base.B2i32(EN == 0)|base.B2i32(u == 48) != 0 {
		goto ge
	}
	cQ = mF
gf:
	EQ = m.G1
	if EQ == 0 {
		goto gg
	}
	io = ih
	dw = in
	ip = mE
gh:
	if uint32(dw) < uint32(cO) {
		goto gi
	}
	tu = 0
gj:
	EU = m.G1
	if EU|io == 0 {
		mG = tu
		goto gk
	}
	EV = m.G1
	if base.B2i32(EV == 0)|base.B2i32(u == 49) != 0 {
		goto gl
	}
	tv = cO
gm:
	mG = tv
gk:
	EY = m.G1
	if EY == 0 {
		goto gn
	}
	Z = mG
	ai = io
	aK = et
	ao = dw
	aj = ip
	w = cP
	ak = ii
	mH = ij
	ac = ik
	dx = cQ
	mI = il
	ad = im
v:
	EZ = m.G1
	if EZ == 0 {
		goto gp
	}
	cR = mH
	al = mI
gq:
	E0 = m.G1
	if E0 == 0 {
		goto gr
	}
	cS = aK
	dy = cR
	mK = dx
	dz = aa
gs:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(u == 50) != 0 {
		goto gt
	}
	bC = mK
gu:
	Fa = m.G1
	if Fa == 0 {
		goto gv
	}
	tE = cS
	tF = dy
	ir = bC
	tG = dz
gw:
	Fc = m.G1
	if Fc == 0 {
		goto gx
	}
	tH = tE
	dA = tF
	a4 = ir
	ar = tG
gy:
	Fd = m.G1
	if Fd != 0 {
		goto gz
	}
	is = base.B2i32(uint32(Z) <= uint32(ao))
gA:
	Fe = m.G1
	if Fe == 0 {
		goto gB
	}
	it = is
gC:
	Fg = m.G1
	if base.B2i32(Fg == 0)|base.B2i32(u == 51) != 0 {
		goto gD
	}
	iu = it
gE:
	Fj = m.G1
	if Fj == 0 {
		goto gF
	}
	iv = iu
	iw = dA
gG:
	Fn = m.G1
	if iw != 0 {
		goto gH
	}
	tK = 1
gI:
	if tK != 0 {
		goto gJ
	}
	mL = iv
gK:
	Fr = m.G1
	if Fr == 0 {
		goto gL
	}
	bg = mL
	ix = iw
gM:
	Fs = m.G1
	if Fs == 0 {
		goto gN
	}
	iy = ix
gO:
	Fu = m.G1
	if base.B2i32(Fu == 0)|base.B2i32(u == 53) != 0 {
		goto gP
	}
	mN = iy
gQ:
	Fx = m.G1
	if Fx != 0 {
		goto gR
	}
	iz = base.B2i32(mN != 35)
gS:
	Fy = m.G1
	if Fy == 0 {
		goto gT
	}
	mO = ao
	iA = iz
gU:
	FA = m.G1
	if FA == 0 {
		goto gV
	}
	iB = mO
gW:
	FC = m.G1
	if base.B2i32(FC == 0)|base.B2i32(u == 54) != 0 {
		goto gX
	}
	tN = iB
gY:
	FF = m.G1
	if FF == 0 {
		goto gZ
	}
	tO = tN
g0:
	eu = tO
g1:
	FH = m.G1
	if FH == 0 {
		goto g2
	}
	iC = iA
g3:
	FJ = m.G1
	if iC != 0 {
		goto g4
	}
	tP = 1
g5:
	if tP != 0 {
		goto g6
	}
	mP = eu
g7:
	FN = m.G1
	if FN == 0 {
		goto g8
	}
	tS = bg
	tT = mP
	ca = a4
g9:
	tU = tS
	bD = tT
	mQ = iC
	mR = al
ha:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	FP = m.G1
	if FP == 0 {
		goto hb
	}
	mS = tU
hc:
	FR = m.G1
	if FR == 0 {
		goto hd
	}
	iE = mS
he:
	FU = m.G1
	if base.B2i32(FU == 0)|base.B2i32(u == 56) != 0 {
		goto hf
	}
	tV = iE
hg:
	FX = m.G1
	if FX != 0 {
		goto hh
	}
	FY = *(*int32)(unsafe.Add(a, uint32(aj)))
	tW = FY
hi:
	ev = tV
	ew = tW
hj:
	FZ = m.G1
	if FZ == 0 {
		goto hk
	}
	iF = mQ
hl:
	F1 = m.G1
	if F1|iF == 0 {
		goto hm
	}
	F3 = m.G1
	if base.B2i32(F3 == 0)|base.B2i32(u == 57) != 0 {
		goto hn
	}
	tY = ew
ho:
	tZ = iF
	cT = tY
hp:
	F6 = m.G1
	if F6 == 0 {
		goto hq
	}
	bh = bD
	ex = tZ
hr:
	F8 = m.G1
	if F8 == 0 {
		goto hs
	}
	mT = ev
	iG = ex
ht:
	Gb = m.G1
	if Gb == 0 {
		goto hu
	}
	iH = mT
hv:
	Gd = m.G1
	if base.B2i32(Gd == 0)|base.B2i32(u == 58) != 0 {
		goto hw
	}
	t2 = iH
hx:
	Gg = m.G1
	if Gg == 0 {
		goto hy
	}
	t3 = t2
hz:
	ey = t3
hA:
	Gi = m.G1
	if Gi == 0 {
		goto hB
	}
	ez = iG
hC:
	Gk = m.G1
	if ez != 0 {
		goto hD
	}
	t4 = 1
hE:
	if t4 != 0 {
		goto hF
	}
	iI = ey
hG:
	Go = m.G1
	if Go == 0 {
		goto hH
	}
	iJ = iI
	mU = ez
hI:
	Gp = m.G1
	if Gp == 0 {
		goto hJ
	}
	t8 = iJ
hK:
	mV = t8
	dB = bh
	iK = mU
w:
	Gq = m.G1
	if Gq == 0 {
		goto hL
	}
	ua = mV
hM:
	Gr = m.G1
	if Gr == 0 {
		as = b
		at = ca
		goto c
	}
	dC = ua
	eA = dB
	mW = iK
	eB = ca
	eC = cT
hN:
	Gs = m.G1
	if Gs == 0 {
		goto hO
	}
	iL = aj
	eD = ak
hP:
	Gu = m.G1
	if base.B2i32(Gu == 0)|base.B2i32(u == 60) != 0 {
		goto hQ
	}
	cb = iL
hR:
	Gx = m.G1
	if Gx == 0 {
		goto hS
	}
	uc = mW
hT:
	eE = dC
	iM = eA
	eF = cb
	ud = eD
	ue = uc
	iN = eB
	iO = eC
hU:
	Gz = m.G1
	if Gz == 0 {
		goto hV
	}
	iP = ud
	iQ = ue
hW:
	GB = m.G1
	if base.B2i32(GB == 0)|base.B2i32(u == 61) != 0 {
		goto hX
	}
	iR = iQ
hY:
	GE = m.G1
	if GE == 0 {
		goto hZ
	}
	ug = iR
h0:
	bE = eE
	iS = iM
	bW = eF
	bi = iP
	mX = ug
	bF = iN
	bX = iO
x:
	GF = m.G1
	if GF == 0 {
		goto h1
	}
	eG = iS
	cc = mX
h2:
	GI = m.G1
	if GI == 0 {
		goto h3
	}
	iT = eG
	eH = bW
h4:
	if bi != 0 {
		goto h5
	}
	uj = 0
h6:
	GL = m.G1
	if GL|eH == 0 {
		mY = uj
		goto h7
	}
	GM = m.G1
	if base.B2i32(GM == 0)|base.B2i32(u == 62) != 0 {
		goto h8
	}
	uk = iT
h9:
	mY = uk
h7:
	GP = m.G1
	if GP == 0 {
		goto ia
	}
	iU = bE
	bY = mY
ib:
	GQ = m.G1
	if GQ == 0 {
		goto ic
	}
	iV = iU
id:
	GS = m.G1
	if base.B2i32(GS == 0)|base.B2i32(u == 63) != 0 {
		goto ie
	}
	iW = iV
ig:
	GV = m.G1
	if GV == 0 {
		goto ih
	}
	un = iW
ii:
	uo = un
ij:
	GW = m.G1
	if GW == 0 {
		goto ik
	}
	mZ = uo
il:
	GX = m.G1
	if GX == 0 {
		goto im
	}
	eI = ai
	iX = eH
in:
	GZ = m.G1
	if eI != 0 {
		goto io
	}
	ur = 1
ip:
	if ur != 0 {
		goto iq
	}
	iY = iX
ir:
	G6 = m.G1
	if G6 == 0 {
		goto is
	}
	m1 = eI
	eJ = mZ
	ut = bY
	uu = iY
it:
	G7 = m.G1
	if G7 == 0 {
		goto iu
	}
	iZ = ut
	i0 = uu
iv:
	if bi != 0 {
		goto iw
	}
	uw = 0
ix:
	G9 = m.G1
	if G9|i0 == 0 {
		m2 = uw
		goto iy
	}
	Ha = m.G1
	if base.B2i32(Ha == 0)|base.B2i32(u == 65) != 0 {
		goto iz
	}
	ux = iZ
iA:
	m2 = ux
iy:
	Hd = m.G1
	if Hd == 0 {
		goto iB
	}
	uz = eJ
	uA = m2
iC:
	eK = m1
	i1 = uz
	eL = uA
	m3 = i0
y:
	He = m.G1
	if He == 0 {
		goto iD
	}
	i2 = m3
	i3 = bi
	i4 = cc
iE:
	Hf = m.G1
	if base.B2i32(Hf == 0)|base.B2i32(u == 66) != 0 {
		goto iF
	}
	i5 = bF
iG:
	Hi = m.G1
	if Hi != 0 {
		goto iH
	}
	if i5 < 0 {
		as = b
		at = i5
		goto c
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uB = Hj
	uC = Hk
iI:
	uD = eK
	m4 = i1
	m5 = uB
	uE = i2
	uF = i3
	uG = i4
	m6 = i5
	m7 = uC
iJ:
	Hl = m.G1
	if Hl == 0 {
		goto iK
	}
	au = m7
	aA = uD
	bj = m4
	aV = m5
	a5 = uE
	cU = uF
	m8 = uG
	a6 = m6
	eM = bX
z:
	Hm = m.G1
	if Hm != 0 {
		goto iL
	}
	i6 = a5 - 43
iM:
	Hn = m.G1
	if Hn == 0 {
		goto iN
	}
	i7 = i6
	i8 = eM
iO:
	if cU != 0 {
		goto iP
	}
	uJ = 0
iQ:
	Hr = m.G1
	if Hr|i7 == 0 {
		m9 = uJ
		goto iR
	}
	Hs = m.G1
	if base.B2i32(Hs == 0)|base.B2i32(u == 67) != 0 {
		goto iS
	}
	uK = cU
iT:
	m9 = uK
iR:
	Hv = m.G1
	if Hv == 0 {
		goto iU
	}
	cV = m9
	i9 = i7
	ja = i8
iV:
	Hw = m.G1
	if Hw == 0 {
		goto iW
	}
	jb = i9
iX:
	Hy = m.G1
	if base.B2i32(Hy == 0)|base.B2i32(u == 68) != 0 {
		goto iY
	}
	uL = ja
iZ:
	uM = jb
	eN = uL
i0:
	HB = m.G1
	if HB == 0 {
		goto i1
	}
	jc = uM
i2:
	HD = m.G1
	if base.B2i32(HD == 0)|base.B2i32(u == 69) != 0 {
		goto i3
	}
	jd = jc
i4:
	HG = m.G1
	if HG == 0 {
		goto i5
	}
	uN = bj
i6:
	aW = uN
	nb = cV
	bG = jd
	cd = eN
A:
	HH = m.G1
	if HH == 0 {
		goto i7
	}
	je = nb
i8:
	HK = m.G1
	if base.B2i32(HK == 0)|base.B2i32(u == 70) != 0 {
		goto i9
	}
	jf = je
ja:
	HN = m.G1
	if HN == 0 {
		goto jb
	}
	jg = a5
	jh = jf
jc:
	HS = m.G1
	if jh != 0 {
		goto jd
	}
	uQ = 1
je:
	if uQ != 0 {
		goto jf
	}
	nc = jg
jg:
	HW = m.G1
	if HW == 0 {
		goto jh
	}
	jj = aW
	nf = nc
	ng = jh
	nh = bG
	ni = cd
ji:
	HZ = m.G1
	if HZ == 0 {
		goto jj
	}
	jk = jj
	jl = aV
	jm = nf
	jn = ng
jk:
	H0 = m.G1
	if base.B2i32(H0 == 0)|base.B2i32(u == 72) != 0 {
		goto jl
	}
	eP = a6
jm:
	H3 = m.G1
	if H3 == 0 {
		goto jn
	}
	uV = jk
	nj = jl
	jo = jm
	nk = jn
	nl = nh
	nm = eP
	jp = ni
jo:
	H6 = m.G1
	if H6 == 0 {
		goto jp
	}
	jq = uV
jq:
	H8 = m.G1
	if base.B2i32(H8 == 0)|base.B2i32(u == 73) != 0 {
		goto jr
	}
	uW = nk
js:
	Ib = m.G1
	if Ib == 0 {
		goto jt
	}
	uX = jq
ju:
	eQ = uX
	eR = nj
	ce = jo
	dD = uW
	uY = nl
	dE = nm
	dF = jp
jv:
	Id = m.G1
	if Id == 0 {
		goto jw
	}
	cW = uY
jx:
	If = m.G1
	if cW != 0 {
		goto jy
	}
	uZ = 1
jz:
	if uZ != 0 {
		goto jA
	}
	nn = eQ
jB:
	Ij = m.G1
	if Ij == 0 {
		goto jC
	}
	eS = nn
	dG = w
jD:
	Ik = m.G1
	if Ik == 0 {
		goto jE
	}
	jr = eS
	js = eR
	jt = dD
jF:
	Il = m.G1
	if base.B2i32(Il == 0)|base.B2i32(u == 75) != 0 {
		goto jG
	}
	eT = dE
jH:
	Io = m.G1
	if Io == 0 {
		goto jI
	}
	u2 = jr
	no = js
	np = jt
	nq = eT
jJ:
	Ir = m.G1
	if Ir != 0 {
		goto jK
	}
	ju = b + 12
jL:
	Is = m.G1
	if base.B2i32(Is == 0)|base.B2i32(u == 76) != 0 {
		goto jM
	}
	eU = nq
jN:
	Iv = m.G1
	if Iv == 0 {
		goto jO
	}
	eV = ju
	dH = no
	eW = ce
	eX = dG
	eY = np
	eZ = cW
	e0 = eU
	e1 = dF
e:
	Iw = m.G1
	if Iw == 0 {
		goto jP
	}
jQ:
	jv = au
	jw = aA
	jx = eV
	jy = dH
	jz = eW
	jA = eX
	jB = eY
	jC = eZ
	dI = e0
	jD = e1
o:
	Ix = m.G1
	if Ix == 0 {
		goto jR
	}
	u3 = jv
	u4 = jw
	u5 = jx
	u6 = jy
	u7 = jz
	u8 = jA
	u9 = jB
	va = jC
	jE = dI
	nr = jD
	vb = ar
jS:
	Iz = m.G1
	if Iz == 0 {
		goto jT
	}
	vc = u3
	ns = u4
	vd = u5
	ve = u6
	vf = u7
	vg = u8
	vh = u9
	vi = va
	jF = jE
	nt = nr
	vj = vb
jU:
	IA = m.G1
	if IA == 0 {
		goto jV
	}
	dJ = c
	jG = d
	vl = vc
	nu = ns
	vm = vd
	vn = ve
	vo = vf
	vp = vg
	vq = vh
	jH = b
	vr = u
	vs = vi
	vt = ac
	jI = jF
	nv = nt
	vu = l
	vv = vj
	vw = ad
	vx = n
	vy = o
	vz = p
	vA = q
	vB = r
	vC = v
	vD = s
	vE = t
jW:
	IC = m.G1
	if IC == 0 {
		goto jX
	}
	e2 = dJ
	jJ = jG
	vH = vl
	vI = nu
	vJ = vm
	vK = vn
	vL = vo
	vM = vp
	vN = vq
	jK = jH
	vO = vr
	vP = vs
	vQ = vt
	jL = jI
	nw = nv
	vR = vu
	vS = vv
	vT = vw
	vU = vx
	vV = vy
	vW = vz
	vX = vA
	vY = vB
	vZ = vC
	v0 = vD
	v1 = vE
jY:
	IE = m.G1
	if IE == 0 {
		goto jZ
	}
	e3 = e2
	dK = jJ
	v2 = vH
	e4 = vI
	v3 = vJ
	nx = vK
	ny = vL
	nz = vM
	nA = vN
	e5 = jK
	nB = vO
	nC = vP
	nD = vQ
	e6 = jL
	nE = nw
	nF = vR
	nG = vS
	nH = vT
	nI = vU
	nJ = vV
	nK = vW
	nL = vX
	nM = vY
	nN = vZ
	nO = v0
	nP = v1
j0:
	IF = m.G1
	if IF == 0 {
		goto j1
	}
	nR = v2
	nS = v3
j2:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(nB == 77) != 0 {
		goto j3
	}
j4:
	Jf = m.G1
	if Jf == 0 {
		h = e3
		i = dK
		g = e5
		j = e6
		goto a
	}
	cf = e3
	cg = dK
	bk = nR
	ch = e4
	wc = nS
	wd = nx
	bZ = ny
	bH = nz
	ci = nA
	b0 = e5
	cX = nB
	we = nC
	cY = nD
	cj = e6
	wf = nE
	ck = nF
	cZ = nG
	c0 = nH
	c1 = nI
	c2 = nJ
	c3 = nK
	c4 = nL
	c5 = nM
	cl = nN
	c6 = nO
	c7 = nP
j5:
	Jg = m.G1
	if Jg == 0 {
		goto j6
	}
	wh = wc
j7:
	wi = wh
	bl = wd
	jN = we
	jO = wf
j8:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Ji = m.G1
	if Ji == 0 {
		goto j9
	}
	nU = wi
ka:
	Jl = m.G1
	if Jl == 0 {
		goto kb
	}
	jP = nU
kc:
	Jo = m.G1
	if base.B2i32(Jo == 0)|base.B2i32(cX == 78) != 0 {
		goto kd
	}
	wj = jO
ke:
	Jr = m.G1
	if Jr != 0 {
		goto kf
	}
	Js = *(*int32)(unsafe.Add(a, uint32(bZ)))
	wk = Js
kg:
	c8 = wj
	e8 = wk
kh:
	Jt = m.G1
	if Jt == 0 {
		goto ki
	}
	c9 = jN
kj:
	Jv = m.G1
	if c9 != 0 {
		goto kk
	}
	wl = 1
kl:
	if wl != 0 {
		goto km
	}
	nV = e8
kn:
	Jz = m.G1
	if Jz == 0 {
		goto ko
	}
	jQ = nV
	e9 = bl
kp:
	JB = m.G1
	if base.B2i32(JB == 0)|base.B2i32(cX == 80) != 0 {
		goto kq
	}
	jR = jQ
kr:
	JE = m.G1
	if JE == 0 {
		goto ks
	}
	nW = jR
kt:
	JF = m.G1
	if JF == 0 {
		fa = cf
		fb = cg
		da = bk
		fc = ch
		jS = nW
		db = e9
		fd = bZ
		fe = bH
		ff = ci
		fg = b0
		fh = cX
		fi = c9
		fj = cY
		fk = cj
		fl = c8
		fm = ck
		fn = cZ
		fo = c0
		fp = c1
		fq = c2
		fr = c3
		fs = c4
		ft = c5
		fu = cl
		fv = c6
		fw = c7
		goto p
	}
	nX = cf
	nY = cg
	wp = bk
	nZ = ch
	wq = nW
	wr = e9
	ws = bZ
	wt = bH
	wu = ci
	n0 = b0
	wv = cX
	ww = c9
	wx = cY
	n1 = cj
	wy = c8
	wz = ck
	wA = cZ
	wB = c0
	wC = c1
	wD = c2
	wE = c3
	wF = c4
	wG = c5
	wH = cl
	wI = c6
	wJ = c7
ku:
	JG = m.G1
	if JG == 0 {
		goto kv
	}
	wL = wq
kw:
	fa = nX
	fb = nY
	da = wp
	fc = nZ
	jS = wL
	db = wr
	fd = ws
	fe = wt
	ff = wu
	fg = n0
	fh = wv
	fi = ww
	fj = wx
	fk = n1
	fl = wy
	fm = wz
	fn = wA
	fo = wB
	fp = wC
	fq = wD
	fr = wE
	fs = wF
	ft = wG
	fu = wH
	fv = wI
	fw = wJ
p:
	JI = m.G1
	if JI == 0 {
		goto kx
	}
	wN = jS
ky:
	n2 = fa
	wO = fb
	wP = da
	wQ = fc
	wR = wN
	wS = db
	wT = fd
	wU = fe
	wV = ff
	n3 = fg
	wW = fh
	wX = fi
	wY = fj
	wZ = fk
	w0 = fl
	w1 = fm
	w2 = fn
	w3 = fo
	w4 = fp
	w5 = fq
	w6 = fr
	w7 = fs
	w8 = ft
	w9 = fu
	xa = fv
	xb = fw
kz:
	JJ = m.G1
	if JJ == 0 {
		goto kA
	}
	dL = n2
	jT = wO
	n4 = wP
	n5 = wQ
	n6 = wR
	n7 = wS
	n8 = wT
	n9 = wU
	oa = wV
	jU = n3
	ob = wW
	oc = wX
	od = wY
	jV = wZ
	oe = w0
	of = w1
	og = w2
	oh = w3
	oi = w4
	oj = w5
	ok = w6
	ol = w7
	om = w8
	on = w9
	oo = xa
	op = xb
B:
	JK = m.G1
	if JK == 0 {
		goto kB
	}
	dM = dL
	jW = jT
	oq = n4
	or = n5
	os = n6
	ot = n7
	ou = n8
	ov = n9
	ow = oa
	jX = jU
	ox = ob
	oy = oc
	oz = od
	jY = jV
	oA = oe
	oB = of
	oC = og
	oD = oh
	oE = oi
	oF = oj
	oG = ok
	oH = ol
	oI = om
	oJ = on
	oK = oo
	oL = op
C:
	JL = m.G1
	if JL == 0 {
		goto kC
	}
	jZ = dM
	j0 = jW
	j1 = oq
	xd = or
	j2 = os
	j3 = ot
	j4 = ou
	j5 = ov
	j6 = ow
	j7 = jX
	j8 = ox
	j9 = oy
	fx = oz
	ka = jY
	kb = oA
	kc = oB
	kd = oC
	ke = oD
	kf = oE
	kg = oF
	kh = oG
	ki = oH
	kj = oI
	kk = oJ
	kl = oK
	km = oL
kD:
	JM = m.G1
	if JM == 0 {
		goto kE
	}
	kn = jZ
	ko = j0
	kp = j1
	kq = xd
	kr = j2
	ks = j3
	kt = j4
	ku = j5
	kv = j6
	kw = j7
	kx = j8
	ky = j9
	kz = fx
	oM = ka
	kA = kb
	kB = kc
	oN = kd
	kC = ke
	kD = kf
	kE = kg
	kF = kh
	kG = ki
	kH = kj
	kI = kk
	kJ = kl
	kK = km
D:
	JN = m.G1
	if JN == 0 {
		goto kF
	}
	oO = kn
	oP = ko
	oQ = kp
	oR = kq
	oS = kr
	oT = ks
	oU = kt
	oV = ku
	oW = kv
	oX = kw
	oY = kx
	oZ = ky
	o0 = kz
	o1 = oM
	o2 = kA
	o3 = kB
	o4 = oN
	o5 = kC
	o6 = kD
	o7 = kE
	o8 = kF
	o9 = kG
	pa = kH
	pb = kI
	pc = kJ
	pd = kK
E:
	JO = m.G1
	if JO != 0 {
		goto kG
	}
	xg = -1
kH:
	pe = oO
	pf = oP
	pg = oQ
	ph = oR
	pi = oS
	pj = oT
	pk = oU
	pl = oV
	pm = oW
	pn = oX
	po = oY
	pp = oZ
	pq = o0
	pr = xg
	ps = o2
	pt = o3
	pu = o4
	pv = o5
	pw = o6
	px = o7
	py = o8
	pz = o9
	pA = pa
	pB = pb
	pC = pc
	pD = pd
F:
	JP = m.G1
	if JP != 0 {
		goto kI
	}
	xh = 0
kJ:
	cm = pe
	fy = pf
	fz = pg
	fA = ph
	fB = pi
	fC = pj
	fD = pk
	fE = pl
	fF = pm
	fG = pn
	fH = po
	fI = pp
	fJ = pq
	dN = pr
	fK = ps
	fL = pt
	dO = xh
	fM = pv
	fN = pw
	fO = px
	fP = py
	fQ = pz
	fR = pA
	fS = pB
	fT = pC
	fU = pD
f:
	JQ = m.G1
	if JQ == 0 {
		goto kK
	}
	xj = fA
kL:
	aX = cm
	a7 = fy
	aH = fz
	fV = xj
	b1 = fB
	fW = fC
	b2 = fD
	aB = fE
	bm = fF
	aP = fG
	bn = fH
	bo = fI
	a8 = fJ
	a9 = dN
	bp = fK
	bq = fL
	br = dO
	bs = fM
	bt = fN
	bu = fO
	bv = fP
	bw = fQ
	bx = fR
	by = fS
	bz = fT
	bA = fU
g:
	JR = m.G1
	if JR == 0 {
		goto kM
	}
	kM = fV
	bB = fW
kN:
	JU = m.G1
	if base.B2i32(JU == 0)|base.B2i32(bn == 81) != 0 {
		goto kO
	}
	kN = kM
kP:
	JX = m.G1
	if JX == 0 {
		goto kQ
	}
	kO = kN
	fX = b1
	kP = b2
kR:
	J1 = m.G1
	if J1 == 0 {
		goto kS
	}
	kQ = kO
kT:
	J3 = m.G1
	if base.B2i32(J3 == 0)|base.B2i32(bn == 82) != 0 {
		goto kU
	}
	xn = kQ
kV:
	J6 = m.G1
	if J6 == 0 {
		goto kW
	}
	xo = kP
kX:
	xp = xn
	fY = xo
kY:
	J8 = m.G1
	if J8 == 0 {
		goto kZ
	}
	kR = xp
k0:
	Ka = m.G1
	if kR != 0 {
		goto k1
	}
	xq = 1
k2:
	if xq != 0 {
		goto k3
	}
	pE = fY
k4:
	Ke = m.G1
	if Ke == 0 {
		goto k5
	}
	aQ = aX
	bI = a7
	ba = aH
	dP = kR
	dc = fX
	dQ = bB
	dd = pE
	aL = aB
	cn = bm
	bb = aP
	co = bn
	cp = bo
	b3 = a8
	bJ = a9
	cq = bp
	cr = bq
	cs = br
	ct = bs
	cu = bt
	cv = bu
	cw = bv
	cx = bw
	cy = bx
	cz = by
	cA = bz
	cB = bA
d:
	Kf = m.G1
	if Kf == 0 {
		goto k6
	}
	pF = dP
	cC = dQ
k7:
	Kg = m.G1
	if Kg == 0 {
		goto k8
	}
	kS = pF
k9:
	Ki = m.G1
	if base.B2i32(Ki == 0)|base.B2i32(co == 84) != 0 {
		goto la
	}
	pG = kS
lb:
	Kl = m.G1
	if Kl == 0 {
		goto lc
	}
	kT = pG
	kU = dc
	kV = dd
ld:
	Kp = m.G1
	if Kp == 0 {
		goto le
	}
	kW = kT
lf:
	Kr = m.G1
	if base.B2i32(Kr == 0)|base.B2i32(co == 85) != 0 {
		goto lg
	}
	xw = kW
lh:
	Ku = m.G1
	if Ku == 0 {
		goto li
	}
	xx = kV
lj:
	pH = xw
	fZ = xx
lk:
	Kw = m.G1
	Kx = m.G1
	if Kx != 0 {
		goto ll
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	xy = base.B2i32(fZ == Ky)
lm:
	if xy != 0 {
		goto ln
	}
	xz = 1
lo:
	if xz != 0 {
		goto lp
	}
	xB = fZ
lq:
	KC = m.G1
	if KC == 0 {
		goto lr
	}
h:
	KD = m.G1
	if KD == 0 {
		goto ls
	}
lt:
	h = aQ
	i = bI
	g = bb
	j = bJ
a:
	KE = m.G1
	if KE == 0 {
		goto lu
	}
	xC = j
lv:
	as = g
	at = xC
c:
	KH = m.G1
	if KH == 0 {
		goto lw
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 100
	xH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(xH)))
	xI = *(*int32)(unsafe.Add(a, uint32(av)))
	xJ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	xK = *(*int32)(unsafe.Add(a, uint32(av)+12))
	xL = *(*int32)(unsafe.Add(a, uint32(av)+16))
	xM = *(*int32)(unsafe.Add(a, uint32(av)+20))
	xN = *(*int32)(unsafe.Add(a, uint32(av)+24))
	xO = *(*int32)(unsafe.Add(a, uint32(av)+28))
	xP = *(*int32)(unsafe.Add(a, uint32(av)+32))
	xQ = *(*int32)(unsafe.Add(a, uint32(av)+36))
	xR = *(*int32)(unsafe.Add(a, uint32(av)+40))
	xS = *(*int32)(unsafe.Add(a, uint32(av)+44))
	xT = *(*int32)(unsafe.Add(a, uint32(av)+48))
	xU = *(*int32)(unsafe.Add(a, uint32(av)+52))
	xV = *(*int32)(unsafe.Add(a, uint32(av)+56))
	xW = *(*int32)(unsafe.Add(a, uint32(av)+60))
	xX = *(*int32)(unsafe.Add(a, uint32(av)+64))
	xY = *(*int32)(unsafe.Add(a, uint32(av)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(av)+72))
	x0 = *(*int32)(unsafe.Add(a, uint32(av)+76))
	x1 = *(*int32)(unsafe.Add(a, uint32(av)+80))
	x2 = *(*int32)(unsafe.Add(a, uint32(av)+84))
	x3 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	x4 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	x5 = *(*int32)(unsafe.Add(a, uint32(av)+96))
	x6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dR = xI
	f0 = x6
	f1 = xJ
	dS = xK
	pI = xM
	pJ = xL
	kX = xO
	pK = xN
	kY = xP
	pL = xQ
	kZ = xR
	pM = xS
	k0 = xU
	k1 = xT
	k2 = xV
	k3 = xW
	k4 = xX
	k5 = xY
	k6 = xZ
	k7 = x0
	k8 = x1
	k9 = x2
	la = x3
	lb = x4
	lc = x5
	goto K
b:
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KJ))) = X
	KK = m.G2
	KL = m.G2
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	*(*int32)(unsafe.Add(a, uint32(KK))) = KM + 4
	KN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(KN)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(aw)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(aw)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(aw)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(aw)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(aw)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(aw)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+96)) = W
	KO = m.G2
	KP = m.G2
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)))
	*(*int32)(unsafe.Add(a, uint32(KO))) = KQ + 100
	m.StepsLeft = e
	return 0
L:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 4
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ld = yd
	goto M
N:
	yf = m.G0
	le = yf - 16
	m.G0 = le
	yg = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	yh = *(*int32)(unsafe.Add(a, uint32(dS+8)))
	lf = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(le)+12)) = lf
	f2 = base.B2i32(uint32(f1) <= uint32(lf))
	lg = lf
	dT = yh
	lh = le
	bK = yg
	goto O
P:
	if f2 != 0 {
		n2 = dR
		wO = f0
		wP = f1
		wQ = dS
		wR = f2
		wS = lg
		wT = kX
		wU = dT
		wV = kY
		n3 = lh
		wW = ld
		wX = kZ
		wY = bK
		wZ = k0
		w0 = k1
		w1 = k2
		w2 = k3
		w3 = k4
		w4 = k5
		w5 = k6
		w6 = k7
		w7 = k8
		w8 = k9
		w9 = la
		xa = lb
		xb = lc
		goto kz
	}
	pN = dT + 20
	pO = bK + 36
	pP = bK + 16
	pQ = bK + 32
	pR = dR + 12
	pS = bK + 6
	pT = dR + 4
	pU = dT + 48
	pV = bK + 24
	pW = bK + 28
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	pZ = 8
	*(*int32)(unsafe.Add(a, uint32(c+pZ))) = 0
	p0 = f + pZ
	yk = *(*int32)(unsafe.Add(a, uint32(p0)))
	ll = base.B2i32(yk != 1)
	cD = p0
	goto T
U:
	if ll != 0 {
		yn = *(*int32)(unsafe.Add(a, uint32(l)))
		f3 = yn
		goto V
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	de = ym
	dU = 1
	goto aa
W:
	m.StepsLeft = e - 1
	yp = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, bc, k, f)
	a = m.M
	e = m.StepsLeft
	yq = m.G1
	if yq == 1 {
		x = c
		y = d
		z = k
		A = aq
		B = f3
		C = bc
		D = cD
		E = f
		F = li
		G = b
		H = lj
		I = Y
		J = b4
		K = lk
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 0
		goto b
	}
	p2 = yp
	goto X
Y:
	p3 = lk
	goto Z
ab:
	p4 = f + 12
	yu = *(*int32)(unsafe.Add(a, uint32(p4)))
	dV = p4
	f4 = base.B2i32(dU != yu)
	goto ac
ad:
	yw = base.B2i32(uint32(bc) < uint32(k))
	if uint32(bc) < uint32(k) {
		goto lx
	}
	p5 = 0
ly:
	p8 = yw
	an = p5
	goto ag
lx:
	p5 = dU
	goto ly
ae:
	m.StepsLeft = e - 1
	yy = Fn5456(m, bc, k, f)
	a = m.M
	e = m.StepsLeft
	p6 = 1
	yz = m.G1
	if yz == p6 {
		x = c
		y = d
		z = k
		A = aq
		B = de
		C = bc
		D = cD
		E = f
		F = dV
		G = b
		H = f4
		I = Y
		J = b4
		K = dU
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = p6
		goto b
	}
	p7 = yy
	goto af
ah:
	p9 = bc + an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p9
	yB = *(*int32)(unsafe.Add(a, uint32(n)))
	am = p9
	f5 = base.B2i32(yB != de)
	goto ai
aj:
	if f5 != 0 {
		Z = k
		ai = aq
		aK = de
		ao = am
		aj = cD
		w = f
		ak = dV
		mH = f5
		ac = Y
		dx = b4
		mI = an
		ad = ab
		goto v
	}
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	lm = yD & 16
	if lm != 0 {
		Z = k
		ai = aq
		aK = de
		ao = am
		aj = cD
		w = f
		ak = dV
		mH = lm
		ac = Y
		dx = b4
		mI = an
		ad = ab
		goto v
	}
	if !(uint32(k) <= uint32(am)) {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = am
		qa = 1
		qb = f + 8
		yE = *(*int32)(unsafe.Add(a, uint32(qb)))
		ln = base.B2i32(yE != qa)
		f6 = qa
		f7 = qb
		ae = lm
		goto ak
	}
	as = b
	at = -104
	goto c
al:
	if ln != 0 {
		yH = *(*int32)(unsafe.Add(a, uint32(f+20)))
		f8 = yH
		goto am
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ag = yG
	dW = f6
	goto ar
an:
	m.StepsLeft = e - 1
	yJ = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, am, k, f)
	a = m.M
	e = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		x = c
		y = d
		z = k
		A = aq
		B = f8
		C = am
		D = f6
		E = f
		F = f7
		G = b
		H = ae
		I = Y
		J = b4
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 2
		goto b
	}
	qc = yJ
	goto ao
ap:
	yM = *(*int32)(unsafe.Add(a, uint32(f7)))
	qd = yM
	goto aq
as:
	yO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	f9 = base.B2i32(dW == yO)
	goto at
au:
	qe = yP
	goto av
aw:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(u == 3) != 0 {
		goto lz
	}
	qf = dW
lA:
	lo = qf
	goto ax
lz:
	m.StepsLeft = e - 1
	yR = Fn5456(m, am, k, f)
	a = m.M
	e = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		x = c
		y = d
		z = k
		A = aq
		B = ag
		C = am
		D = dW
		E = f
		F = f9
		G = b
		H = ae
		I = Y
		J = b4
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 3
		goto b
	}
	qf = yR
	goto lA
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	qg = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = qg
	qh = am + lo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qh
	ah = qh
	ap = ag - 39
	af = qg
	goto az
aA:
	switch ap {
	case 0:
		ls = ag
		gv = af
		goto bj
	case 1:
		qn = ag
		gb = af
		goto aH
	case 2:
		qo = ag
		gc = af
		goto aJ
	case 3:
		goto lB
	case 4:
		goto lC
	default:
		cO = k
		ih = aq
		tp = ag
		mD = am
		mE = ah
		cP = f
		ii = ap
		ij = ae
		ik = Y
		mF = af
		il = an
		im = ab
		goto gb
	case 9:
		rq = aq
		rr = ag
		rs = am
		rt = ah
		ru = ap
		rv = ae
		lN = Y
		lO = af
		rw = an
		goto dg
	case 10, 11, 12, 13, 14, 15, 16, 17, 18:
		dk = aq
		cH = ag
		bd = am
		lH = ah
		rf = ap
		bQ = Y
		b6 = af
		dl = an
		goto c0
	case 21:
		qv = ag
		gh = af
		goto aT
	case 23:
		qw = ag
		gi = af
		goto aV
	case 24:
		goto lD
	case 26:
		lp = ag
		gq = af
		goto a9
	case 27:
		qt = ag
		gg = af
		goto aR
	case 29:
		qA = ag
		gm = af
		goto a3
	case 32:
		qH = ag
		gt = af
		goto bf
	case 33:
		qC = ag
		gp = af
		goto a7
	case 36:
		tf = k
		tg = aq
		th = ag
		ti = am
		tj = ah
		tk = f
		tl = ap
		tm = ae
		mC = Y
		ig = af
		tn = an
		to = ab
		goto f9
	case 41, 73:
		aT = k
		dt = aq
		bT = ag
		sI = am
		bf = ah
		aC = f
		cK = ap
		cL = ae
		bU = Y
		a3 = af
		cM = an
		cN = ab
		goto fy
	case 42:
		sy = k
		sz = aq
		sA = ag
		sB = am
		sC = ah
		sD = f
		sE = ap
		sF = ae
		mw = Y
		h2 = af
		sG = an
		sH = ab
		goto fw
	case 43:
		sV = k
		sW = aq
		sX = ag
		sY = am
		sZ = ah
		s0 = f
		s1 = ap
		s2 = ae
		mA = Y
		id = af
		s3 = an
		s4 = ab
		goto f5
	case 44:
		qy = ag
		gk = af
		goto aZ
	case 48:
		qq = ag
		ge = af
		goto aN
	case 49:
		s5 = k
		s6 = aq
		s7 = ag
		s8 = am
		s9 = ah
		ta = f
		tb = ap
		tc = ae
		mB = Y
		ie = af
		td = an
		te = ab
		goto f7
	case 51:
		qE = ag
		gr = af
		goto bb
	case 57:
		lr = ag
		gu = af
		goto bh
	case 59:
		qr = ag
		gf = af
		goto aP
	case 61:
		qz = ag
		gl = af
		goto a1
	case 64:
		aE = aq
		rQ = ag
		hq = am
		aR = ah
		hr = ap
		aM = ae
		aF = Y
		b9 = af
		aS = an
		goto dZ
	case 65:
		qB = ag
		gn = af
		goto a5
	case 68:
		b7 = aq
		rJ = ag
		rK = am
		a0 = ah
		lZ = ap
		dm = ae
		cI = Y
		b8 = af
		dn = an
		goto dx
	case 72:
		q2 = aq
		cF = ag
		lD = am
		az = ah
		d4 = ap
		aI = af
		d5 = an
		goto cg
	case 76:
		qx = ag
		gj = af
		goto aX
	case 78:
		qY = aq
		lz = ag
		lA = am
		d2 = ah
		lB = ap
		di = af
		lC = an
		goto ca
	case 80:
		qp = ag
		gd = af
		goto aL
	case 81:
		lt = ag
		aD = af
		goto bl
	case 83:
		lq = ag
		gs = af
		goto bd
	case 84:
	case 85:
		qm = ag
		ga = af
		goto aF
	}
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if yY&2 == 0 {
		h = c
		i = d
		g = b
		j = af
		goto a
	}
	df = b + 12
	goto aB
lD:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	yX = base.B2i32(qk&128 == 0)
	if qk&128 == 0 {
		h = c
		i = d
		g = b
		j = af
		goto a
	}
	pe = c
	pf = d
	pg = k
	ph = yX
	pi = ag
	pj = am
	pk = ah
	pl = f
	pm = ap
	pn = b
	po = u
	pp = ae
	pq = Y
	pr = af
	ps = an
	pt = l
	pu = aa
	pv = ab
	pw = n
	px = o
	py = p
	pz = q
	pA = r
	pB = v
	pC = s
	pD = t
	goto F
lC:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	yW = base.B2i32(qj&32 == 0)
	if qj&32 == 0 {
		h = c
		i = d
		g = b
		j = af
		goto a
	}
	kn = c
	ko = d
	kp = k
	kq = yW
	kr = ag
	ks = am
	kt = ah
	ku = f
	kv = ap
	kw = b
	kx = u
	ky = ae
	kz = Y
	oM = af
	kA = an
	kB = l
	oN = aa
	kC = ab
	kD = n
	kE = o
	kF = p
	kG = q
	kH = r
	kI = v
	kJ = s
	kK = t
	goto D
lB:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	yV = base.B2i32(qi&8 == 0)
	if qi&8 == 0 {
		h = c
		i = d
		g = b
		j = af
		goto a
	}
	oO = c
	oP = d
	oQ = k
	oR = yV
	oS = ag
	oT = am
	oU = ah
	oV = f
	oW = ap
	oX = b
	oY = u
	oZ = ae
	o0 = Y
	o1 = af
	o2 = an
	o3 = l
	o4 = aa
	o5 = ab
	o6 = n
	o7 = o
	o8 = p
	o9 = q
	pa = r
	pb = v
	pc = s
	pd = t
	goto E
aC:
	m.StepsLeft = e - 1
	y0 = Fn5525(m, df, k, c, aq)
	a = m.M
	e = m.StepsLeft
	y1 = m.G1
	if y1 == 1 {
		x = c
		y = d
		z = k
		A = aq
		B = df
		C = am
		D = ah
		E = f
		F = ap
		G = b
		H = ae
		I = Y
		J = af
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 4
		goto b
	}
	bL = y0
	goto aD
aE:
	ql = base.B2i32(bL < 0)
	if bL < 0 {
		as = b
		at = bL
		goto c
	}
	switch bL {
	case 0:
		aX = c
		a7 = d
		aH = k
		fV = ql
		b1 = df
		fW = am
		b2 = ah
		aB = f
		bm = ap
		aP = b
		bn = u
		bo = ae
		a8 = Y
		a9 = bL
		bp = an
		bq = l
		br = aa
		bs = ab
		bt = n
		bu = o
		bv = p
		bw = q
		bx = r
		by = v
		bz = s
		bA = t
		goto g
	default:
		h = c
		i = d
		g = b
		j = bL
		goto a
	case 2:
		jZ = c
		j0 = d
		j1 = k
		xd = ql
		j2 = df
		j3 = am
		j4 = ah
		j5 = f
		j6 = ap
		j7 = b
		j8 = u
		j9 = ae
		fx = Y
		ka = bL
		kb = an
		kc = l
		kd = aa
		ke = ab
		kf = n
		kg = o
		kh = p
		ki = q
		kj = r
		kk = v
		kl = s
		km = t
		goto kD
	}
aG:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if y4&8 == 0 {
		h = c
		i = d
		g = b
		j = ga
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	h = c
	i = d
	g = b
	j = ga
	goto a
aI:
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if y6&32 == 0 {
		h = c
		i = d
		g = b
		j = gb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	h = c
	i = d
	g = b
	j = gb
	goto a
aK:
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if y8&32 == 0 {
		h = c
		i = d
		g = b
		j = gc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	h = c
	i = d
	g = b
	j = gc
	goto a
aM:
	za = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if za&4 == 0 {
		h = c
		i = d
		g = b
		j = gd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 12
	h = c
	i = d
	g = b
	j = gd
	goto a
aO:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zc&4 == 0 {
		h = c
		i = d
		g = b
		j = ge
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967308
	h = c
	i = d
	g = b
	j = ge
	goto a
aQ:
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if ze&16 == 0 {
		h = c
		i = d
		g = b
		j = gf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 64
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	qs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(qs^-1)>>15) & int32(uint32(qs)>>13) & 1
	h = c
	i = d
	g = b
	j = gf
	goto a
aS:
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zg&16 == 0 {
		h = c
		i = d
		g = b
		j = gg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 128
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	qu = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(qu^-1)>>15) & int32(uint32(qu)>>13) & 1
	h = c
	i = d
	g = b
	j = gg
	goto a
aU:
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zi&8 == 0 {
		h = c
		i = d
		g = b
		j = gh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 256
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	zj = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = zj & 8192
	h = c
	i = d
	g = b
	j = gh
	goto a
aW:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zl&8 == 0 {
		h = c
		i = d
		g = b
		j = gi
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 512
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	zm = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = zm & 8192
	h = c
	i = d
	g = b
	j = gi
	goto a
aY:
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zo&32 == 0 {
		h = c
		i = d
		g = b
		j = gj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 9
	h = c
	i = d
	g = b
	j = gj
	goto a
a0:
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zq&32 == 0 {
		h = c
		i = d
		g = b
		j = gk
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967305
	h = c
	i = d
	g = b
	j = gk
	goto a
a2:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zs&64 == 0 {
		h = c
		i = d
		g = b
		j = gl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4
	h = c
	i = d
	g = b
	j = gl
	goto a
a4:
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if zu&64 == 0 {
		h = c
		i = d
		g = b
		j = gm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967300
	h = c
	i = d
	g = b
	j = gm
	goto a
a6:
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	if zw&8 == 0 {
		h = c
		i = d
		g = b
		j = gn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 11
	h = c
	i = d
	g = b
	j = gn
	goto a
a8:
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	if zy&8 == 0 {
		h = c
		i = d
		g = b
		j = gp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 4294967307
	h = c
	i = d
	g = b
	j = gp
	goto a
ba:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	zA = base.B2i32(qD&64 == 0)
	if qD&64 == 0 {
		h = c
		i = d
		g = b
		j = gq
		goto a
	}
	dM = c
	jW = d
	oq = zA
	or = aq
	os = lp
	ot = am
	ou = ah
	ov = f
	ow = ap
	jX = b
	ox = u
	oy = ae
	oz = Y
	jY = gq
	oA = an
	oB = l
	oC = aa
	oD = ab
	oE = n
	oF = o
	oG = p
	oH = q
	oI = r
	oJ = v
	oK = s
	oL = t
	goto C
bc:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if zC&64 == 0 {
		h = c
		i = d
		g = b
		j = gr
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	qF = 16
	*(*int32)(unsafe.Add(a, uint32(c+qF))) = qF
	h = c
	i = d
	g = b
	j = gr
	goto a
be:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	zE = base.B2i32(qG&64 == 0)
	if qG&64 == 0 {
		h = c
		i = d
		g = b
		j = gs
		goto a
	}
	dL = c
	jT = d
	n4 = zE
	n5 = aq
	n6 = lq
	n7 = am
	n8 = ah
	n9 = f
	oa = ap
	jU = b
	ob = u
	oc = ae
	od = Y
	jV = gs
	oe = an
	of = l
	og = aa
	oh = ab
	oi = n
	oj = o
	ok = p
	ol = q
	om = r
	on = v
	oo = s
	op = t
	goto B
bg:
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if zG&128 == 0 {
		h = c
		i = d
		g = b
		j = gt
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 4
	h = c
	i = d
	g = b
	j = gt
	goto a
bi:
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	qI = zI & 128
	if qI != 0 {
		dM = c
		jW = d
		oq = qI
		or = aq
		os = lr
		ot = am
		ou = ah
		ov = f
		ow = ap
		jX = b
		ox = u
		oy = ae
		oz = Y
		jY = gu
		oA = an
		oB = l
		oC = aa
		oD = ab
		oE = n
		oF = o
		oG = p
		oH = q
		oI = r
		oJ = v
		oK = s
		oL = t
		goto C
	}
	h = c
	i = d
	g = b
	j = gu
	goto a
bk:
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	qJ = zK & 128
	if qJ != 0 {
		dL = c
		jT = d
		n4 = qJ
		n5 = aq
		n6 = ls
		n7 = am
		n8 = ah
		n9 = f
		oa = ap
		jU = b
		ob = u
		oc = ae
		od = Y
		jV = gv
		oe = an
		of = l
		og = aa
		oh = ab
		oi = n
		oj = o
		ok = p
		ol = q
		om = r
		on = v
		oo = s
		op = t
		goto B
	}
	h = c
	i = d
	g = b
	j = gv
	goto a
bm:
	if uint32(k) <= uint32(ah) {
		h = c
		i = d
		g = b
		j = aD
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	gw = zM
	goto bn
bo:
	m.StepsLeft = e - 1
	zO = m.T0[gw].(func(*base.Module, int32, int32, int32) int32)(m, ah, k, f)
	a = m.M
	e = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		x = c
		y = d
		z = k
		A = gw
		B = lt
		C = am
		D = ah
		E = f
		F = ap
		G = b
		H = ae
		I = Y
		J = aD
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 5
		goto b
	}
	cE = zO
	goto bp
bq:
	zR = *(*int32)(unsafe.Add(a, uint32(Y)))
	gx = base.B2i32(cE != 123)
	dg = zR
	goto br
bs:
	if gx != 0 {
		ly = gx
		gM = cE
		d0 = dg
		d1 = ah
		gN = ap
		gO = an
		goto u
	}
	zT = base.B2i32(dg&1073741824 == 0)
	if dg&1073741824 == 0 {
		ly = zT
		gM = cE
		d0 = dg
		d1 = ah
		gN = ap
		gO = an
		goto u
	}
	qK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	zU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gy = base.B2i32(qK == zU)
	gz = qK
	goto bt
bu:
	qL = zV
	goto bv
bw:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(u == 6) != 0 {
		goto lE
	}
	qM = gz
lF:
	gA = qM
	goto bx
lE:
	m.StepsLeft = e - 1
	zX = Fn5456(m, ah, k, f)
	a = m.M
	e = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		x = c
		y = d
		z = k
		A = gy
		B = cE
		C = gz
		D = ah
		E = f
		F = ap
		G = b
		H = ae
		I = Y
		J = aD
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 6
		goto b
	}
	qM = zX
	goto lF
by:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gA + ah
	gB = b + 12
	goto bz
bA:
	m.StepsLeft = e - 1
	z1 = Fn5526(m, gB, k, 0, 8, f)
	a = m.M
	e = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		x = c
		y = d
		z = k
		A = gB
		B = cE
		C = gA
		D = ah
		E = f
		F = ap
		G = b
		H = ae
		I = Y
		J = aD
		K = an
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 7
		goto b
	}
	bM = z1
	goto bB
bC:
	qN = 0
	qO = base.B2i32(qN <= bM)
	if qO != qN {
		qP = *(*int32)(unsafe.Add(a, uint32(b)+12))
		lu = qO
		aY = qP
		bN = base.B2i32(uint32(k) <= uint32(qP))
		goto bD
	}
	as = b
	at = -401
	goto c
bE:
	if bN != 0 {
		lv = lu
		lw = ap
		goto t
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	z6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	gC = z6
	dh = z5
	goto bF
bG:
	m.StepsLeft = e - 1
	z8 = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, aY, k, f)
	a = m.M
	e = m.StepsLeft
	z9 = m.G1
	if z9 == 1 {
		x = c
		y = d
		z = k
		A = gC
		B = bM
		C = aY
		D = ah
		E = f
		F = dh
		G = b
		H = ae
		I = Y
		J = aD
		K = bN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 8
		goto b
	}
	gD = z8
	goto bH
bI:
	m.StepsLeft = e - 1
	Ab = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, gD, 11, f)
	a = m.M
	e = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		x = c
		y = d
		z = k
		A = gD
		B = bM
		C = aY
		D = ah
		E = f
		F = dh
		G = b
		H = ae
		I = Y
		J = aD
		K = bN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 9
		goto b
	}
	gE = Ab
	goto bJ
bK:
	Ae = base.B2i32(gE == 0)
	if gE == 0 {
		lv = Ae
		lw = dh
		goto t
	}
	as = b
	at = -212
	goto c
bL:
	qQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gF = base.B2i32(qQ == Ag)
	gG = qQ
	goto bM
bN:
	qR = Ah
	goto bO
bP:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(u == 10) != 0 {
		goto lG
	}
	qS = gG
lH:
	dX = qS
	goto bQ
lG:
	m.StepsLeft = e - 1
	Aj = Fn5456(m, ah, k, f)
	a = m.M
	e = m.StepsLeft
	Ak = m.G1
	if Ak == 1 {
		x = c
		y = d
		z = k
		A = gF
		B = bM
		C = aY
		D = ah
		E = f
		F = gG
		G = b
		H = ae
		I = Y
		J = aD
		K = bN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 10
		goto b
	}
	qS = Aj
	goto lH
bR:
	dY = gF
	goto bS
bT:
	if dY != 0 {
		gL = dY
		dZ = ah
		goto i
	}
	if bN != 0 {
		gL = dY
		dZ = ah
		goto i
	}
	An = *(*int32)(unsafe.Add(a, uint32(f+20)))
	gH = An
	goto bU
bV:
	m.StepsLeft = e - 1
	Ap = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, aY, k, f)
	a = m.M
	e = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		x = c
		y = d
		z = k
		A = gH
		B = bM
		C = aY
		D = ah
		E = f
		F = dX
		G = b
		H = ae
		I = Y
		J = aD
		K = bN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 11
		goto b
	}
	gI = Ap
	goto bW
bX:
	As = base.B2i32(gI != 125)
	if gI != 125 {
		gL = As
		dZ = ah
		goto i
	}
	qT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	At = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gJ = base.B2i32(qT == At)
	gK = qT
	goto bY
bZ:
	qU = Au
	goto b0
b1:
	Av = m.G1
	if base.B2i32(Av == 0)|base.B2i32(u == 12) != 0 {
		goto lI
	}
	qV = gK
lJ:
	lx = qV
	goto b2
lI:
	m.StepsLeft = e - 1
	Aw = Fn5456(m, aY, k, f)
	a = m.M
	e = m.StepsLeft
	Ax = m.G1
	if Ax == 1 {
		x = c
		y = d
		z = k
		A = gJ
		B = bM
		C = aY
		D = gK
		E = f
		F = dX
		G = b
		H = ae
		I = Y
		J = aD
		K = bN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 12
		goto b
	}
	qV = Aw
	goto lJ
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + lx
	h = c
	i = d
	g = b
	j = aD
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	h = c
	i = d
	g = b
	j = aD
	goto a
b5:
	if d0&536870912 == 0 {
		h = c
		i = d
		g = b
		j = aD
		goto a
	}
	gP = b + 12
	goto b6
b7:
	m.StepsLeft = e - 1
	AC = Fn5526(m, gP, k, 0, 2, f)
	a = m.M
	e = m.StepsLeft
	AD = m.G1
	if AD == 1 {
		x = c
		y = d
		z = k
		A = gP
		B = gM
		C = d0
		D = d1
		E = f
		F = gN
		G = b
		H = ae
		I = Y
		J = aD
		K = gO
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 13
		goto b
	}
	gQ = AC
	goto b8
b9:
	if gQ < 0 {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	qW = 16
	*(*int32)(unsafe.Add(a, uint32(c+8))) = qW
	AF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d1 != AF {
		goto lL
	}
	qX = 0
lM:
	*(*int32)(unsafe.Add(a, uint32(c+qW))) = qX
	h = c
	i = d
	g = b
	j = aD
	goto a
lK:
	as = b
	at = -200
	goto c
lL:
	qX = gQ
	goto lM
cb:
	if uint32(k) <= uint32(d2) {
		h = c
		i = d
		g = b
		j = di
		goto a
	}
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	if AH&64 == 0 {
		h = c
		i = d
		g = b
		j = di
		goto a
	}
	gR = b + 12
	goto cc
cd:
	qZ = 4
	m.StepsLeft = e - 1
	AJ = Fn5526(m, gR, k, qZ, qZ, f)
	a = m.M
	e = m.StepsLeft
	AK = m.G1
	if AK == 1 {
		x = c
		y = d
		z = k
		A = gR
		B = lz
		C = lA
		D = d2
		E = f
		F = lB
		G = b
		H = ae
		I = Y
		J = di
		K = lC
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 14
		goto b
	}
	d3 = AJ
	goto ce
cf:
	if d3 < -1 {
		goto lN
	}
	if d3 < 0 {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	q0 = 16
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q0
	AM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d2 != AM {
		goto lP
	}
	q1 = 0
lQ:
	*(*int32)(unsafe.Add(a, uint32(c+q0))) = q1
	h = c
	i = d
	g = b
	j = di
	goto a
lN:
	as = b
	at = -211
	goto c
lO:
	as = b
	at = -200
	goto c
lP:
	q1 = d3
	goto lQ
ch:
	if uint32(k) <= uint32(az) {
		h = c
		i = d
		g = b
		j = aI
		goto a
	}
	AO = *(*int32)(unsafe.Add(a, uint32(f+20)))
	gS = AO
	goto ci
cj:
	m.StepsLeft = e - 1
	AQ = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, az, k, f)
	a = m.M
	e = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		x = c
		y = d
		z = k
		A = gS
		B = cF
		C = lD
		D = az
		E = f
		F = d4
		G = b
		H = ae
		I = Y
		J = aI
		K = d5
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 15
		goto b
	}
	lE = AQ
	goto ck
cl:
	if lE != 123 {
		h = c
		i = d
		g = b
		j = aI
		goto a
	}
	AT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 <= AT {
		h = c
		i = d
		g = b
		j = aI
		goto a
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	AU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gT = base.B2i32(q3 == AU)
	gU = q3
	goto cm
cn:
	q4 = AV
	goto co
cp:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(u == 16) != 0 {
		goto lR
	}
	q5 = gU
lS:
	gV = q5
	goto cq
lR:
	m.StepsLeft = e - 1
	AX = Fn5456(m, az, k, f)
	a = m.M
	e = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		x = c
		y = d
		z = k
		A = gT
		B = cF
		C = gU
		D = az
		E = f
		F = d4
		G = b
		H = ae
		I = Y
		J = aI
		K = d5
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 16
		goto b
	}
	q5 = AX
	goto lS
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gV + az
	gW = b + 12
	goto cs
ct:
	m.StepsLeft = e - 1
	A1 = Fn5527(m, gW, k, 11, f)
	a = m.M
	e = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		x = c
		y = d
		z = k
		A = gW
		B = cF
		C = gV
		D = az
		E = f
		F = d4
		G = b
		H = ae
		I = Y
		J = aI
		K = d5
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 17
		goto b
	}
	bO = A1
	goto cu
cv:
	q6 = 0
	q7 = base.B2i32(q6 <= bO)
	if q7 != q6 {
		q8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		lF = q7
		aZ = q8
		bP = base.B2i32(uint32(k) <= uint32(q8))
		goto cw
	}
	as = b
	at = -401
	goto c
cx:
	if bP != 0 {
		gZ = lF
		g0 = cF
		cG = Y
		goto j
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	gX = A5
	goto cy
cz:
	m.StepsLeft = e - 1
	A7 = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, aZ, k, f)
	a = m.M
	e = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		x = c
		y = d
		z = k
		A = gX
		B = cF
		C = aZ
		D = az
		E = f
		F = bO
		G = b
		H = ae
		I = Y
		J = aI
		K = bP
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 18
		goto b
	}
	b5 = A7
	goto cA
cB:
	Ba = *(*int32)(unsafe.Add(a, uint32(f+48)))
	gY = Ba
	goto cC
cD:
	m.StepsLeft = e - 1
	Bc = m.T0[gY].(func(*base.Module, int32, int32, int32) int32)(m, b5, 4, f)
	a = m.M
	e = m.StepsLeft
	Bd = m.G1
	if Bd == 1 {
		x = c
		y = d
		z = k
		A = gY
		B = b5
		C = aZ
		D = az
		E = f
		F = bO
		G = b
		H = ae
		I = Y
		J = aI
		K = bP
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 19
		goto b
	}
	dj = Bc
	goto cE
cF:
	Bf = base.B2i32(55 < uint32(b5))
	if 55 < uint32(b5) {
		gZ = Bf
		g0 = b5
		cG = dj
		goto j
	}
	Bg = base.B2i32(dj == 0)
	if dj == 0 {
		gZ = Bg
		g0 = b5
		cG = dj
		goto j
	}
	as = b
	at = -212
	goto c
cG:
	q9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	g1 = base.B2i32(q9 == Bi)
	g2 = q9
	goto cH
cI:
	ra = Bj
	goto cJ
cK:
	Bk = m.G1
	if base.B2i32(Bk == 0)|base.B2i32(u == 20) != 0 {
		goto lT
	}
	rb = g2
lU:
	d6 = rb
	goto cL
lT:
	m.StepsLeft = e - 1
	Bl = Fn5456(m, az, k, f)
	a = m.M
	e = m.StepsLeft
	Bm = m.G1
	if Bm == 1 {
		x = c
		y = d
		z = k
		A = g1
		B = g2
		C = aZ
		D = az
		E = f
		F = bO
		G = b
		H = ae
		I = cG
		J = aI
		K = bP
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 20
		goto b
	}
	rb = Bl
	goto lU
cM:
	d7 = g1
	goto cN
cO:
	if d7 != 0 {
		g7 = d7
		d8 = az
		goto k
	}
	if bP != 0 {
		g7 = d7
		d8 = az
		goto k
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(f+20)))
	g3 = Bp
	goto cP
cQ:
	m.StepsLeft = e - 1
	Br = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, aZ, k, f)
	a = m.M
	e = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		x = c
		y = d
		z = k
		A = g3
		B = d6
		C = aZ
		D = az
		E = f
		F = bO
		G = b
		H = ae
		I = cG
		J = aI
		K = bP
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 21
		goto b
	}
	g4 = Br
	goto cR
cS:
	Bu = base.B2i32(g4 != 125)
	if g4 != 125 {
		g7 = Bu
		d8 = az
		goto k
	}
	rc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Bv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	g5 = base.B2i32(rc == Bv)
	g6 = rc
	goto cT
cU:
	rd = Bw
	goto cV
cW:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(u == 22) != 0 {
		goto lV
	}
	re = g6
lW:
	lG = re
	goto cX
lV:
	m.StepsLeft = e - 1
	By = Fn5456(m, aZ, k, f)
	a = m.M
	e = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		x = c
		y = d
		z = k
		A = g5
		B = d6
		C = aZ
		D = g6
		E = f
		F = bO
		G = b
		H = ae
		I = cG
		J = aI
		K = bP
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 22
		goto b
	}
	re = By
	goto lW
cY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + lG
	h = c
	i = d
	g = b
	j = aI
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	h = c
	i = d
	g = b
	j = aI
	goto a
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	g8 = b + 12
	goto c2
c3:
	m.StepsLeft = e - 1
	BE = Fn5520(m, g8, k, f)
	a = m.M
	e = m.StepsLeft
	BF = m.G1
	if BF == 1 {
		x = c
		y = d
		z = k
		A = dk
		B = cH
		C = bd
		D = lH
		E = f
		F = g8
		G = b
		H = ae
		I = bQ
		J = b6
		K = dl
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 23
		goto b
	}
	be = BE
	goto c4
c5:
	BH = base.B2i32(1000 < uint32(be))
	if 1000 < uint32(be) {
		lJ = BH
		lK = ae
		goto q
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
	BI = base.B2i32(rg&1 == 0)
	if rg&1 == 0 {
		lJ = BI
		lK = ae
		goto q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dk+60)))
	if 10 <= uint32(be) {
		goto lX
	}
lY:
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+8))))
	if BK&32 != 0 {
		goto lZ
	}
	rj = b6
l0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = be
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 1
	h = c
	i = d
	g = b
	j = rj
	goto a
q:
	ha = base.B2i32(cH&-2 != 56)
	d9 = lJ
	ea = lK
	goto c6
lX:
	BJ = base.B2i32(g9 < be)
	if g9 < be {
		lJ = g9
		lK = BJ
		goto q
	}
	goto lY
lZ:
	lI = -208
	if g9 < be {
		as = b
		at = lI
		goto c
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dk+104)))
	if rh != 0 {
		goto l1
	}
	ri = dk + 72
l2:
	BL = *(*int32)(unsafe.Add(a, uint32(be<<2+ri)))
	if BL == 0 {
		as = b
		at = lI
		goto c
	}
	rj = lI
	goto l0
l1:
	ri = rh
	goto l2
c7:
	if ha != 0 {
		rn = ha
		lM = be
		goto de
	}
	rk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	BN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hb = base.B2i32(rk == BN)
	hc = rk
	goto c8
c9:
	rl = BO
	goto da
db:
	BP = m.G1
	if base.B2i32(BP == 0)|base.B2i32(u == 24) != 0 {
		goto l3
	}
	rm = hc
l4:
	lL = rm
	goto dc
l3:
	m.StepsLeft = e - 1
	BQ = Fn5456(m, bd, k, f)
	a = m.M
	e = m.StepsLeft
	BR = m.G1
	if BR == 1 {
		x = c
		y = d
		z = k
		A = hb
		B = cH
		C = bd
		D = hc
		E = f
		F = d9
		G = b
		H = ea
		I = bQ
		J = b6
		K = dl
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 24
		goto b
	}
	rm = BQ
	goto l4
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + lL
	h = c
	i = d
	g = b
	j = b6
	goto a
df:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+3)))
	rp = base.B2i32(ro&16 == 0)
	if ro&16 == 0 {
		rE = rp
		lT = cH
		eb = bd
		rF = lM
		lU = d9
		lV = ea
		lW = bQ
		hj = b6
		lX = dl
		goto dp
	}
	rz = rp
	hd = cH
	rA = bd
	he = bd
	lP = d9
	lQ = ea
	lR = bQ
	hf = b6
	lS = dl
	goto dj
dh:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+3)))
	BV = base.B2i32(rx&16 == 0)
	if rx&16 == 0 {
		h = c
		i = d
		g = b
		j = lO
		goto a
	}
	ry = BV
	goto di
dk:
	if hd == 48 {
		goto l5
	}
	rB = 3
l6:
	hg = rB
	hh = b + 12
	goto dl
l5:
	rB = 2
	goto l6
dm:
	m.StepsLeft = e - 1
	BY = Fn5527(m, hh, k, hg, f)
	a = m.M
	e = m.StepsLeft
	BZ = m.G1
	if BZ == 1 {
		x = c
		y = d
		z = k
		A = hg
		B = hd
		C = hh
		D = he
		E = f
		F = lP
		G = b
		H = lQ
		I = lR
		J = hf
		K = lS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 25
		goto b
	}
	hi = BY
	goto dn
do:
	if 255 < uint32(hi) {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	rC = 8
	*(*int32)(unsafe.Add(a, uint32(c+rC))) = rC
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if he != B1 {
		goto l8
	}
	rD = 0
l9:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = rD
	h = c
	i = d
	g = b
	j = hf
	goto a
l7:
	as = b
	at = -200
	goto c
l8:
	rD = hi
	goto l9
dq:
	rG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B3 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hk = base.B2i32(rG == B3)
	hl = rG
	goto dr
ds:
	rH = B4
	goto dt
du:
	B5 = m.G1
	if base.B2i32(B5 == 0)|base.B2i32(u == 26) != 0 {
		goto ma
	}
	rI = hl
mb:
	lY = rI
	goto dv
ma:
	m.StepsLeft = e - 1
	B6 = Fn5456(m, eb, k, f)
	a = m.M
	e = m.StepsLeft
	B7 = m.G1
	if B7 == 1 {
		x = c
		y = d
		z = k
		A = hk
		B = lT
		C = eb
		D = hl
		E = f
		F = lU
		G = b
		H = lV
		I = lW
		J = hj
		K = lX
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 26
		goto b
	}
	rI = B6
	goto mb
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb + lY
	h = c
	i = d
	g = b
	j = hj
	goto a
dy:
	if uint32(k) <= uint32(a0) {
		h = c
		i = d
		g = b
		j = b8
		goto a
	}
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(cI+5))))
	if Ca&1 == 0 {
		h = c
		i = d
		g = b
		j = b8
		goto a
	}
	rL = f + 8
	Cb = *(*int32)(unsafe.Add(a, uint32(rL)))
	l4 = base.B2i32(Cb != 1)
	hm = rL
	goto dz
dA:
	if l4 != 0 {
		Ce = *(*int32)(unsafe.Add(a, uint32(f+20)))
		hn = Ce
		goto dB
	}
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	bR = Cd
	ec = 1
	goto dG
dC:
	m.StepsLeft = e - 1
	Cg = m.T0[hn].(func(*base.Module, int32, int32, int32) int32)(m, a0, k, f)
	a = m.M
	e = m.StepsLeft
	Ch = m.G1
	if Ch == 1 {
		x = c
		y = d
		z = k
		A = b7
		B = hn
		C = hm
		D = a0
		E = f
		F = lZ
		G = b
		H = dm
		I = cI
		J = b8
		K = dn
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 27
		goto b
	}
	rM = Cg
	goto dD
dE:
	rN = hm
	goto dF
dH:
	Cl = *(*int32)(unsafe.Add(a, uint32(f+12)))
	do = base.B2i32(Cl == ec)
	goto dI
dJ:
	rO = Cm
	goto dK
dL:
	Cn = m.G1
	if base.B2i32(Cn == 0)|base.B2i32(u == 28) != 0 {
		goto mc
	}
	rP = ec
md:
	l5 = rP
	goto dM
mc:
	m.StepsLeft = e - 1
	Co = Fn5456(m, a0, k, f)
	a = m.M
	e = m.StepsLeft
	Cp = m.G1
	if Cp == 1 {
		x = c
		y = d
		z = k
		A = b7
		B = bR
		C = ec
		D = a0
		E = f
		F = do
		G = b
		H = dm
		I = cI
		J = b8
		K = dn
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 28
		goto b
	}
	rP = Co
	goto md
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5 + a0
	l6 = base.B2i32(bR == 60)
	goto dO
dP:
	if l6 == 0 {
		goto me
	}
mf:
	ho = b + 12
	goto dQ
me:
	Cs = base.B2i32(bR != 39)
	if bR != 39 {
		l7 = Cs
		hp = b8
		goto dU
	}
	goto mf
dR:
	m.StepsLeft = e - 1
	Cu = Fn5528(m, bR, c, ho, k, b7)
	a = m.M
	e = m.StepsLeft
	Cv = m.G1
	if Cv == 1 {
		x = c
		y = d
		z = k
		A = b7
		B = bR
		C = ho
		D = a0
		E = f
		F = do
		G = b
		H = dm
		I = cI
		J = b8
		K = dn
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 29
		goto b
	}
	ed = Cu
	goto dS
dT:
	if 0 <= ed {
		h = c
		i = d
		g = b
		j = ed
		goto a
	}
	as = b
	at = ed
	goto c
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	goto dW
dX:
	m.StepsLeft = e - 1
	Fn5529(m, b7, 16870704, 0)
	a = m.M
	e = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		x = c
		y = d
		z = k
		A = b7
		B = bR
		C = l7
		D = a0
		E = f
		F = do
		G = b
		H = dm
		I = cI
		J = hp
		K = dn
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 30
		goto b
	}
	goto dY
d0:
	hs = rQ
	goto d1
d2:
	if hs != 0 {
		hA = hs
		hB = hq
		a1 = aR
		hC = hr
		aG = b9
		goto l
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(aF+7))))
	CD = base.B2i32(rR&4 == 0)
	if rR&4 == 0 {
		hA = CD
		hB = hq
		a1 = aR
		hC = hr
		aG = b9
		goto l
	}
	rS = 1
	rT = f + 8
	CE = *(*int32)(unsafe.Add(a, uint32(rT)))
	l8 = base.B2i32(CE != rS)
	ht = rS
	hu = rT
	goto d3
d4:
	if l8 != 0 {
		CH = *(*int32)(unsafe.Add(a, uint32(f+20)))
		hv = CH
		goto d5
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	hw = CG
	ee = ht
	goto ea
d6:
	m.StepsLeft = e - 1
	CJ = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, aR, k, f)
	a = m.M
	e = m.StepsLeft
	CK = m.G1
	if CK == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = hv
		C = ht
		D = aR
		E = f
		F = hu
		G = b
		H = aM
		I = aF
		J = b9
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 31
		goto b
	}
	rU = CJ
	goto d7
d8:
	CM = *(*int32)(unsafe.Add(a, uint32(hu)))
	rV = CM
	goto d9
eb:
	CO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dp = base.B2i32(CO == ee)
	goto ec
ed:
	rW = CP
	goto ee
ef:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(u == 32) != 0 {
		goto mg
	}
	rX = ee
mh:
	l9 = rX
	goto eg
mg:
	m.StepsLeft = e - 1
	CR = Fn5456(m, aR, k, f)
	a = m.M
	e = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = hw
		C = ee
		D = aR
		E = f
		F = dp
		G = b
		H = aM
		I = aF
		J = b9
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 32
		goto b
	}
	rX = CR
	goto mh
eh:
	rY = l9 + aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rY
	hx = base.B2i32(hw != 123)
	hy = rY
	goto ei
ej:
	if hx != 0 {
		rZ = hx
		r0 = b9
		goto eo
	}
	hz = b + 12
	goto ek
el:
	m.StepsLeft = e - 1
	CW = Fn5528(m, 123, c, hz, k, aE)
	a = m.M
	e = m.StepsLeft
	CX = m.G1
	if CX == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = hz
		C = hy
		D = aR
		E = f
		F = dp
		G = b
		H = aM
		I = aF
		J = b9
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 33
		goto b
	}
	dq = CW
	goto em
en:
	CZ = base.B2i32(dq < 0)
	if dq < 0 {
		as = b
		at = dq
		goto c
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hA = CZ
	hB = hy
	a1 = C0
	hC = dp
	aG = dq
	goto l
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto eq
er:
	if uint32(k) <= uint32(a1) {
		h = c
		i = d
		g = b
		j = aG
		goto a
	}
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+5))))
	if C3&2 == 0 {
		h = c
		i = d
		g = b
		j = aG
		goto a
	}
	r1 = 1
	r2 = f + 8
	C4 = *(*int32)(unsafe.Add(a, uint32(r2)))
	ma = base.B2i32(C4 != r1)
	hD = r1
	hE = r2
	goto es
et:
	if ma != 0 {
		C7 = *(*int32)(unsafe.Add(a, uint32(f+20)))
		hF = C7
		goto eu
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	aJ = C6
	ef = hD
	goto ez
ev:
	m.StepsLeft = e - 1
	C9 = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, a1, k, f)
	a = m.M
	e = m.StepsLeft
	Da = m.G1
	if Da == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = hF
		C = hD
		D = a1
		E = f
		F = hE
		G = b
		H = aM
		I = aF
		J = aG
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 34
		goto b
	}
	r3 = C9
	goto ew
ex:
	Dc = *(*int32)(unsafe.Add(a, uint32(hE)))
	r4 = Dc
	goto ey
eA:
	De = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hG = base.B2i32(De == ef)
	goto eB
eC:
	r5 = Df
	goto eD
eE:
	Dg = m.G1
	if base.B2i32(Dg == 0)|base.B2i32(u == 35) != 0 {
		goto mi
	}
	r6 = ef
mj:
	mb = r6
	goto eF
mi:
	m.StepsLeft = e - 1
	Dh = Fn5456(m, a1, k, f)
	a = m.M
	e = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = aJ
		C = ef
		D = a1
		E = f
		F = hG
		G = b
		H = aM
		I = aF
		J = aG
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 35
		goto b
	}
	r6 = Dh
	goto mj
eG:
	r7 = mb + a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r7
	a2 = r7
	mc = base.B2i32(aJ == 60)
	goto eH
eI:
	if mc == 0 {
		goto mk
	}
ml:
	hH = base.B2i32(uint32(a2) < uint32(k))
	goto eJ
mk:
	Dl = base.B2i32(aJ != 39)
	if aJ != 39 {
		mp = k
		hZ = aE
		mq = a2
		h0 = a1
		mr = f
		ms = Dl
		mt = aM
		h1 = aG
		mu = aS
		mv = ab
		goto fs
	}
	goto ml
eK:
	if hH != 0 {
		Dn = *(*int32)(unsafe.Add(a, uint32(f+20)))
		eg = 0
		hI = Dn
		goto eL
	}
	dr = k
	ds = aE
	el = a2
	em = 0
	hU = hH
	en = aS
	goto m
eM:
	m.StepsLeft = e - 1
	Dp = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, a2, k, f)
	a = m.M
	e = m.StepsLeft
	Dq = m.G1
	if Dq == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = aJ
		C = a2
		D = eg
		E = f
		F = hI
		G = b
		H = aM
		I = aF
		J = aG
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 36
		goto b
	}
	md = Dp
	goto eN
eO:
	eh = md
	goto eP
eQ:
	switch eh {
	case 0:
		hR = k
		mh = aE
		ek = a2
		si = eg
		sj = eh
		mi = aS
		goto fb
	default:
		dr = k
		ds = aE
		el = a2
		em = eg
		hU = eh
		en = aS
		goto m
	case 5:
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Dt = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hJ = r8
	hK = base.B2i32(r8 == Dt)
	goto eR
eS:
	r9 = Du
	goto eT
eU:
	Dv = m.G1
	if base.B2i32(Dv == 0)|base.B2i32(u == 37) != 0 {
		goto mm
	}
	sa = hJ
mn:
	hL = sa
	goto eV
mm:
	m.StepsLeft = e - 1
	Dw = Fn5456(m, a2, k, f)
	a = m.M
	e = m.StepsLeft
	Dx = m.G1
	if Dx == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = aJ
		C = a2
		D = hJ
		E = f
		F = hK
		G = b
		H = aM
		I = aF
		J = aG
		K = aS
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 37
		goto b
	}
	sa = Dw
	goto mn
eW:
	me = a2 + hL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = me
	bS = me
	hM = base.B2i32(uint32(k) <= uint32(me))
	hN = 0
	goto eX
eY:
	if hM != 0 {
		sc = hM
		cJ = hN
		goto e2
	}
	DA = *(*int32)(unsafe.Add(a, uint32(f+20)))
	hO = DA
	goto eZ
e0:
	m.StepsLeft = e - 1
	DC = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, bS, k, f)
	a = m.M
	e = m.StepsLeft
	DD = m.G1
	if DD == 1 {
		x = c
		y = d
		z = k
		A = aE
		B = aJ
		C = bS
		D = hL
		E = f
		F = hO
		G = b
		H = aM
		I = aF
		J = aG
		K = hN
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 38
		goto b
	}
	sb = DC
	goto e1
e3:
	switch aJ - 39 {
	case 0:
		goto mo
	case 1:
		goto mp
	default:
	case 21:
		ei = 62
		goto r
	}
	ei = 0
r:
	sd = base.B2i32(ei != cJ)
	if ei != cJ {
		dr = k
		ds = aE
		el = bS
		em = 0
		hU = sd
		en = cJ
		goto m
	}
	se = *(*int32)(unsafe.Add(a, uint32(f+8)))
	DF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ej = base.B2i32(se != DF)
	hP = se
	hQ = sd
	goto e4
mp:
	ei = 41
	goto r
mo:
	ei = 39
	goto r
e5:
	sf = hP
	goto e6
e8:
	m.StepsLeft = e - 1
	DI = Fn5456(m, bS, k, f)
	a = m.M
	e = m.StepsLeft
	DJ = m.G1
	if DJ == 1 {
		x = c
		y = d
		z = k
		A = ej
		B = aJ
		C = bS
		D = hP
		E = f
		F = hQ
		G = b
		H = aM
		I = aF
		J = aG
		K = cJ
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 39
		goto b
	}
	sg = DI
	goto e9
fa:
	mg = mf + bS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mg
	sh = 0
	mk = mg
	st = ej
	ml = mg
	mm = sh
	mn = sh
	su = hQ
	sv = aM
	mo = aG
	sw = cJ
	sx = ab
	goto fq
fc:
	sk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	DM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hS = sk
	hT = base.B2i32(sk == DM)
	goto fd
fe:
	sl = DN
	goto ff
fg:
	DO = m.G1
	if base.B2i32(DO == 0)|base.B2i32(u == 40) != 0 {
		goto mq
	}
	sm = hS
mr:
	mj = sm
	goto fh
mq:
	m.StepsLeft = e - 1
	DP = Fn5456(m, ek, hR, f)
	a = m.M
	e = m.StepsLeft
	DQ = m.G1
	if DQ == 1 {
		x = c
		y = d
		z = hR
		A = mh
		B = aJ
		C = ek
		D = hS
		E = f
		F = hT
		G = b
		H = aM
		I = aF
		J = aG
		K = mi
		L = l
		N = aa
		O = ab
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 40
		goto b
	}
	sm = DP
	goto mr
fi:
	sn = ek + mj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sn
	so = sn
	sp = 1
	goto fj
fk:
	hV = b + 8
	hW = b + 4
	hX = b + 12
	goto fl
fm:
	sq = 1
	m.StepsLeft = e - 1
	DU = Fn5530(m, aJ, hX, dr, hW, ds, hV, sq)
	a = m.M
	e = m.StepsLeft
	DV = m.G1
	if DV == sq {
		x = c
		y = d
		z = dr
		A = ds
		B = aJ
		C = el
		D = em
		E = f
		F = hV
		G = b
		H = hW
		I = aF
		J = aG
		K = en
		L = l
		N = aa
		O = hX
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 41
		goto b
	}
	hY = DU
	goto fn
fo:
	if hY < 0 {
		as = b
		at = hY
		goto c
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	DY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sr = DY
	ss = DX
	goto fp
fr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+28))) = mm
	*(*int32)(unsafe.Add(a, uint32(c+24))) = mn
	*(*int32)(unsafe.Add(a, uint32(c+20))) = mk
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ml
	h = c
	i = d
	g = b
	j = mo
	goto a
ft:
	m.StepsLeft = e - 1
	Fn5529(m, hZ, 16835624, 0)
	a = m.M
	e = m.StepsLeft
	D1 = m.G1
	if D1 == 1 {
		x = c
		y = d
		z = mp
		A = hZ
		B = aJ
		C = mq
		D = h0
		E = mr
		F = ms
		G = b
		H = mt
		I = aF
		J = h1
		K = mu
		L = l
		N = aa
		O = mv
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 42
		goto b
	}
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h0
	h = c
	i = d
	g = b
	j = h1
	goto a
fx:
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(mw+4))))
	if D4&1 == 0 {
		h = c
		i = d
		g = b
		j = h2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	h = c
	i = d
	g = b
	j = h2
	goto a
fz:
	h3 = sI
	goto fA
fB:
	if h3 != 0 {
		du = dt
		dv = bT
		eq = h3
		er = bf
		es = cK
		goto n
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(aC+20)))
	h4 = D7
	goto fC
fD:
	m.StepsLeft = e - 1
	D9 = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, bf, aT, aC)
	a = m.M
	e = m.StepsLeft
	Ea = m.G1
	if Ea == 1 {
		x = c
		y = d
		z = aT
		A = dt
		B = bT
		C = h4
		D = bf
		E = aC
		F = cK
		G = b
		H = cL
		I = bU
		J = a3
		K = cM
		L = l
		N = aa
		O = cN
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 43
		goto b
	}
	h5 = D9
	goto fE
fF:
	Ec = base.B2i32(h5 != 123)
	if h5 != 123 {
		du = dt
		dv = bT
		eq = Ec
		er = bf
		es = cK
		goto n
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+6))))
	Ed = base.B2i32(sJ&1 == 0)
	if sJ&1 == 0 {
		du = dt
		dv = bT
		eq = Ed
		er = bf
		es = cK
		goto n
	}
	sK = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	Ee = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	h6 = base.B2i32(sK == Ee)
	h7 = sK
	goto fG
fH:
	sL = Ef
	goto fI
fJ:
	Eg = m.G1
	if base.B2i32(Eg == 0)|base.B2i32(u == 44) != 0 {
		goto ms
	}
	sM = h7
mt:
	mx = sM
	goto fK
ms:
	m.StepsLeft = e - 1
	Eh = Fn5456(m, bf, aT, aC)
	a = m.M
	e = m.StepsLeft
	Ei = m.G1
	if Ei == 1 {
		x = c
		y = d
		z = aT
		A = h6
		B = bT
		C = h7
		D = bf
		E = aC
		F = cK
		G = b
		H = cL
		I = bU
		J = a3
		K = cM
		L = l
		N = aa
		O = cN
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 44
		goto b
	}
	sM = Eh
	goto mt
fL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	*(*int32)(unsafe.Add(a, uint32(c+20))) = base.B2i32(bT == 80)
	my = mx + bf
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = my
	if uint32(aT) <= uint32(my) {
		h = c
		i = d
		g = b
		j = a3
		goto a
	}
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(bU+6))))
	if Ek&2 == 0 {
		h = c
		i = d
		g = b
		j = a3
		goto a
	}
	sN = 1
	sO = aC + 8
	El = *(*int32)(unsafe.Add(a, uint32(sO)))
	h8 = base.B2i32(El != sN)
	bV = my
	h9 = sN
	eo = sO
	goto fM
fN:
	if h8 != 0 {
		Eo = *(*int32)(unsafe.Add(a, uint32(aC+20)))
		ia = Eo
		goto fO
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	sR = h8
	ib = En
	ep = h9
	goto fT
fP:
	m.StepsLeft = e - 1
	Eq = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, bV, aT, aC)
	a = m.M
	e = m.StepsLeft
	Er = m.G1
	if Er == 1 {
		x = c
		y = d
		z = aT
		A = ia
		B = bT
		C = bV
		D = h9
		E = aC
		F = eo
		G = b
		H = cL
		I = bU
		J = a3
		K = cM
		L = l
		N = aa
		O = cN
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 45
		goto b
	}
	sP = Eq
	goto fQ
fR:
	Et = *(*int32)(unsafe.Add(a, uint32(eo)))
	sQ = Et
	goto fS
fU:
	Ev = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	ic = base.B2i32(ep == Ev)
	goto fV
fW:
	sS = Ew
	goto fX
fY:
	Ex = m.G1
	if base.B2i32(Ex == 0)|base.B2i32(u == 46) != 0 {
		goto mu
	}
	sT = ep
mv:
	mz = sT
	goto fZ
mu:
	m.StepsLeft = e - 1
	Ey = Fn5456(m, bV, aT, aC)
	a = m.M
	e = m.StepsLeft
	Ez = m.G1
	if Ez == 1 {
		x = c
		y = d
		z = aT
		A = ic
		B = ib
		C = bV
		D = ep
		E = aC
		F = eo
		G = b
		H = cL
		I = bU
		J = a3
		K = cM
		L = l
		N = aa
		O = cN
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 46
		goto b
	}
	sT = Ey
	goto mv
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV + mz
	if ib != 94 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
		h = c
		i = d
		g = b
		j = a3
		goto a
	}
	sU = c + 20
	EB = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = base.B2i32(EB == 0)
	h = c
	i = d
	g = b
	j = a3
	goto a
f1:
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	goto f2
f3:
	m.StepsLeft = e - 1
	Fn5529(m, du, 16886756, b)
	a = m.M
	e = m.StepsLeft
	EE = m.G1
	if EE == 1 {
		x = c
		y = d
		z = aT
		A = du
		B = dv
		C = eq
		D = er
		E = aC
		F = es
		G = b
		H = cL
		I = bU
		J = a3
		K = cM
		L = l
		N = aa
		O = cN
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 47
		goto b
	}
	goto f4
f6:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(mA+6))))
	if EH&32 == 0 {
		h = c
		i = d
		g = b
		j = id
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 19
	h = c
	i = d
	g = b
	j = id
	goto a
f8:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(mB+6))))
	if EJ&64 == 0 {
		h = c
		i = d
		g = b
		j = ie
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	h = c
	i = d
	g = b
	j = ie
	goto a
ga:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(mC+7))))
	if EL&2 == 0 {
		h = c
		i = d
		g = b
		j = ig
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 21
	h = c
	i = d
	g = b
	j = ig
	goto a
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mD
	et = b + 8
	in = b + 12
	goto gd
ge:
	m.StepsLeft = e - 1
	EO = Fn5531(m, in, cO, ih, et)
	a = m.M
	e = m.StepsLeft
	EP = m.G1
	if EP == 1 {
		x = c
		y = d
		z = cO
		A = ih
		B = et
		C = in
		D = mE
		E = cP
		F = ii
		G = b
		H = ij
		I = ik
		J = mF
		K = il
		L = l
		N = aa
		O = im
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 48
		goto b
	}
	cQ = EO
	goto gf
gg:
	if cQ < 0 {
		as = b
		at = cQ
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tr = c + 16
	ER = *(*int32)(unsafe.Add(a, uint32(tr)))
	if tq == ER {
		ts = 12
		ES = *(*int32)(unsafe.Add(a, uint32(c+ts)))
		tt = *(*int32)(unsafe.Add(a, uint32(cP+8)))
		ET = *(*int32)(unsafe.Add(a, uint32(cP+ts)))
		io = base.B2i32(tt != ET)
		dw = ES
		ip = tt
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(tr))) = tq
	h = c
	i = d
	g = b
	j = cQ
	goto a
gi:
	tu = ip
	goto gj
gl:
	m.StepsLeft = e - 1
	EW = Fn5456(m, dw, cO, cP)
	a = m.M
	e = m.StepsLeft
	EX = m.G1
	if EX == 1 {
		x = c
		y = d
		z = cO
		A = io
		B = et
		C = dw
		D = ip
		E = cP
		F = ii
		G = b
		H = ij
		I = ik
		J = cQ
		K = il
		L = l
		N = aa
		O = im
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 49
		goto b
	}
	tv = EW
	goto gm
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mG + dw
	h = c
	i = d
	g = b
	j = cQ
	goto a
gp:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = tw
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aK
	if aK == tw {
		h = c
		i = d
		g = b
		j = dx
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(ac)))
	cR = base.B2i32(tx&1 == 0)
	al = tx
	goto gq
gr:
	if cR != 0 {
		aN = cR
		ay = dx
		aO = aa
		goto G
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if E1 == aK {
		tz = dx
		goto H
	}
	iq = -1
	mJ = 0
	E2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if E2 == aK {
		cm = c
		fy = d
		fz = Z
		fA = ai
		fB = aK
		fC = ao
		fD = aj
		fE = w
		fF = ak
		fG = b
		fH = u
		fI = cR
		fJ = ac
		dN = iq
		fK = al
		fL = l
		dO = mJ
		fM = ad
		fN = n
		fO = o
		fP = p
		fQ = q
		fR = r
		fS = v
		fT = s
		fU = t
		goto f
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK == E3 {
		goto mw
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == E4 {
		goto mx
	}
	ty = *(*int32)(unsafe.Add(a, uint32(ad)))
	E5 = base.B2i32(ty != aK)
	if ty != aK {
		aN = E5
		ay = iq
		aO = mJ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 12
	h = c
	i = d
	g = b
	j = iq
	goto a
my:
	if al&256 == 0 {
		h = c
		i = d
		g = b
		j = ay
		goto a
	}
	cS = b + 12
	dy = aN
	mK = ay
	dz = aO
	goto gs
mz:
	E6 = base.B2i32(al&64 == 0)
	if al&64 == 0 {
		h = c
		i = d
		g = b
		j = ay
		goto a
	}
	pe = c
	pf = d
	pg = Z
	ph = E6
	pi = aU
	pj = ao
	pk = aj
	pl = w
	pm = ak
	pn = b
	po = u
	pp = aN
	pq = ac
	pr = 1
	ps = al
	pt = l
	pu = aO
	pv = ad
	pw = n
	px = o
	py = p
	pz = q
	pA = r
	pB = v
	pC = s
	pD = t
	goto F
mA:
	tB = al & 16
	if tB != 0 {
		kn = c
		ko = d
		kp = Z
		kq = tB
		kr = aU
		ks = ao
		kt = aj
		ku = w
		kv = ak
		kw = b
		kx = u
		ky = aN
		kz = ac
		oM = ay
		kA = al
		kB = l
		oN = aO
		kC = ad
		kD = n
		kE = o
		kF = p
		kG = q
		kH = r
		kI = v
		kJ = s
		kK = t
		goto D
	}
	h = c
	i = d
	g = b
	j = ay
	goto a
mB:
	tA = al & 4
	if tA != 0 {
		oO = c
		oP = d
		oQ = Z
		oR = tA
		oS = aU
		oT = ao
		oU = aj
		oV = w
		oW = ak
		oX = b
		oY = u
		oZ = aN
		o0 = ac
		o1 = ay
		o2 = al
		o3 = l
		o4 = aO
		o5 = ad
		o6 = n
		o7 = o
		o8 = p
		o9 = q
		pa = r
		pb = v
		pc = s
		pd = t
		goto E
	}
	h = c
	i = d
	g = b
	j = ay
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	h = c
	i = d
	g = b
	j = tz
	goto a
G:
	aU = aK - 9
	switch aU {
	case 0, 1, 3, 4, 23:
		nX = c
		nY = d
		wp = Z
		nZ = ai
		wq = aU
		wr = ao
		ws = aj
		wt = w
		wu = ak
		n0 = b
		wv = u
		ww = aN
		wx = ac
		n1 = ay
		wy = al
		wz = l
		wA = aO
		wB = ad
		wC = n
		wD = o
		wE = p
		wF = q
		wG = r
		wH = v
		wI = s
		wJ = t
		goto ku
	default:
		h = c
		i = d
		g = b
		j = ay
		goto a
	case 26:
		cf = c
		cg = d
		bk = Z
		ch = ai
		wc = aU
		wd = ao
		bZ = aj
		bH = w
		ci = ak
		b0 = b
		cX = u
		we = aN
		cY = ac
		cj = ay
		wf = al
		ck = l
		cZ = aO
		c0 = ad
		c1 = n
		c2 = o
		c3 = p
		c4 = q
		c5 = r
		cl = v
		c6 = s
		c7 = t
		goto j5
	case 27:
		dJ = c
		jG = d
		vl = Z
		nu = ai
		vm = aU
		vn = ao
		vo = aj
		vp = w
		vq = ak
		jH = b
		vr = u
		vs = aN
		vt = ac
		jI = ay
		nv = al
		vu = l
		vv = aO
		vw = ad
		vx = n
		vy = o
		vz = p
		vA = q
		vB = r
		vC = v
		vD = s
		vE = t
		goto jW
	case 31:
		tH = aU
		dA = aN
		a4 = ay
		ar = aO
		goto gy
	case 32:
		u3 = Z
		u4 = ai
		u5 = aU
		u6 = ao
		u7 = aj
		u8 = w
		u9 = ak
		va = aN
		jE = ay
		nr = al
		vb = aO
		goto jS
	case 33:
		goto mB
	case 34:
		goto mA
	case 37:
		goto mC
	case 54:
		goto mz
	case 82:
		e2 = c
		jJ = d
		vH = Z
		vI = ai
		vJ = aU
		vK = ao
		vL = aj
		vM = w
		vN = ak
		jK = b
		vO = u
		vP = aN
		vQ = ac
		jL = ay
		nw = al
		vR = l
		vS = aO
		vT = ad
		vU = n
		vV = o
		vW = p
		vX = q
		vY = r
		vZ = v
		v0 = s
		v1 = t
		goto jY
	case 84:
		e3 = c
		dK = d
		v2 = Z
		e4 = ai
		v3 = aU
		nx = ao
		ny = aj
		nz = w
		nA = ak
		e5 = b
		nB = u
		nC = aN
		nD = ac
		e6 = ay
		nE = al
		nF = l
		nG = aO
		nH = ad
		nI = n
		nJ = o
		nK = p
		nL = q
		nM = r
		nN = v
		nO = s
		nP = t
		goto j0
	case 85:
		vc = Z
		ns = ai
		vd = aU
		ve = ao
		vf = aj
		vg = w
		vh = ak
		vi = aN
		jF = ay
		nt = al
		vj = aO
		goto jU
	case 114:
		goto my
	case 115:
		tE = aU
		tF = aN
		ir = ay
		tG = aO
		goto gw
	}
mw:
	cm = c
	fy = d
	fz = Z
	fA = ai
	fB = aK
	fC = ao
	fD = aj
	fE = w
	fF = ak
	fG = b
	fH = u
	fI = cR
	fJ = ac
	dN = 1
	fK = al
	fL = l
	dO = mJ
	fM = ad
	fN = n
	fO = o
	fP = p
	fQ = q
	fR = r
	fS = v
	fT = s
	fU = t
	goto f
mx:
	cm = c
	fy = d
	fz = Z
	fA = ai
	fB = aK
	fC = ao
	fD = aj
	fE = w
	fF = ak
	fG = b
	fH = u
	fI = cR
	fJ = ac
	dN = iq
	fK = al
	fL = l
	dO = 1
	fM = ad
	fN = n
	fO = o
	fP = p
	fQ = q
	fR = r
	fS = v
	fT = s
	fU = t
	goto f
mC:
	if al&2 == 0 {
		h = c
		i = d
		g = b
		j = ay
		goto a
	}
	tz = ay
	goto H
gt:
	m.StepsLeft = e - 1
	E8 = Fn5525(m, cS, Z, c, ai)
	a = m.M
	e = m.StepsLeft
	E9 = m.G1
	if E9 == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = cS
		C = ao
		D = aj
		E = w
		F = ak
		G = b
		H = dy
		I = ac
		J = mK
		K = al
		L = l
		N = dz
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 50
		goto b
	}
	bC = E8
	goto gu
gv:
	Fb = base.B2i32(bC < 0)
	if bC < 0 {
		as = b
		at = bC
		goto c
	}
	switch bC {
	case 0:
		aX = c
		a7 = d
		aH = Z
		fV = Fb
		b1 = cS
		fW = ao
		b2 = aj
		aB = w
		bm = ak
		aP = b
		bn = u
		bo = dy
		a8 = ac
		a9 = bC
		bp = al
		bq = l
		br = dz
		bs = ad
		bt = n
		bu = o
		bv = p
		bw = q
		bx = r
		by = v
		bz = s
		bA = t
		goto g
	default:
		h = c
		i = d
		g = b
		j = bC
		goto a
	case 2:
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ac+9))))
	tD = base.B2i32(tC&2 == 0)
	if tC&2 == 0 {
		aX = c
		a7 = d
		aH = Z
		fV = tD
		b1 = cS
		fW = ao
		b2 = aj
		aB = w
		bm = ak
		aP = b
		bn = u
		bo = dy
		a8 = ac
		a9 = bC
		bp = al
		bq = l
		br = dz
		bs = ad
		bt = n
		bu = o
		bv = p
		bw = q
		bx = r
		by = v
		bz = s
		bA = t
		goto g
	}
	aQ = c
	bI = d
	ba = Z
	dP = tD
	dc = cS
	dQ = ao
	dd = aj
	aL = w
	cn = ak
	bb = b
	co = u
	cp = dy
	b3 = ac
	bJ = bC
	cq = al
	cr = l
	cs = dz
	ct = ad
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	cz = v
	cA = s
	cB = t
	goto d
gx:
	if al&1024 == 0 {
		h = c
		i = d
		g = b
		j = ir
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	h = c
	i = d
	g = b
	j = ir
	goto a
gz:
	is = tH
	goto gA
gB:
	if is != 0 {
		jv = Z
		jw = ai
		jx = is
		jy = ao
		jz = aj
		jA = w
		jB = ak
		jC = dA
		dI = a4
		jD = al
		goto o
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(l)))
	it = Ff
	goto gC
gD:
	m.StepsLeft = e - 1
	Fh = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, ao, Z, w)
	a = m.M
	e = m.StepsLeft
	Fi = m.G1
	if Fi == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = it
		C = ao
		D = aj
		E = w
		F = ak
		G = b
		H = dA
		I = ac
		J = a4
		K = al
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 51
		goto b
	}
	iu = Fh
	goto gE
gF:
	Fk = base.B2i32(iu != 63)
	if iu != 63 {
		jv = Z
		jw = ai
		jx = Fk
		jy = ao
		jz = aj
		jA = w
		jB = ak
		jC = dA
		dI = a4
		jD = al
		goto o
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ac+4))))
	Fl = base.B2i32(tI&2 == 0)
	if tI&2 == 0 {
		jv = Z
		jw = ai
		jx = Fl
		jy = ao
		jz = aj
		jA = w
		jB = ak
		jC = dA
		dI = a4
		jD = al
		goto o
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	iv = tJ
	iw = base.B2i32(tJ == Fm)
	goto gG
gH:
	tK = Fn
	goto gI
gJ:
	Fo = m.G1
	if base.B2i32(Fo == 0)|base.B2i32(u == 52) != 0 {
		goto mD
	}
	tL = iv
mE:
	mL = tL
	goto gK
mD:
	m.StepsLeft = e - 1
	Fp = Fn5456(m, ao, Z, w)
	a = m.M
	e = m.StepsLeft
	Fq = m.G1
	if Fq == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = iv
		C = ao
		D = aj
		E = w
		F = ak
		G = b
		H = iw
		I = ac
		J = a4
		K = al
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 52
		goto b
	}
	tL = Fp
	goto mE
gL:
	mM = mL + ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mM
	bg = mM
	ix = base.B2i32(uint32(mM) < uint32(Z))
	goto gM
gN:
	if ix != 0 {
		Ft = *(*int32)(unsafe.Add(a, uint32(l)))
		iy = Ft
		goto gO
	}
	eE = bg
	iM = ao
	eF = 0
	ud = ak
	ue = ix
	iN = a4
	iO = al
	goto hU
gP:
	m.StepsLeft = e - 1
	Fv = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, bg, Z, w)
	a = m.M
	e = m.StepsLeft
	Fw = m.G1
	if Fw == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = bg
		C = ao
		D = aj
		E = w
		F = ak
		G = b
		H = iy
		I = ac
		J = a4
		K = al
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 53
		goto b
	}
	mN = Fv
	goto gQ
gR:
	iz = mN
	goto gS
gT:
	if iz != 0 {
		dC = bg
		eA = ao
		mW = iz
		eB = a4
		eC = al
		goto hN
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(aj)))
	tM = 1
	mO = tM
	iA = base.B2i32(Fz == tM)
	goto gU
gV:
	if iA != 0 {
		eu = mO
		goto g1
	}
	FB = *(*int32)(unsafe.Add(a, uint32(l)))
	iB = FB
	goto gW
gX:
	m.StepsLeft = e - 1
	FD = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, bg, Z, w)
	a = m.M
	e = m.StepsLeft
	FE = m.G1
	if FE == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = bg
		C = iB
		D = aj
		E = w
		F = ak
		G = b
		H = iA
		I = ac
		J = a4
		K = al
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 54
		goto b
	}
	tN = FD
	goto gY
gZ:
	FG = *(*int32)(unsafe.Add(a, uint32(aj)))
	tO = FG
	goto g0
g2:
	FI = *(*int32)(unsafe.Add(a, uint32(ak)))
	iC = base.B2i32(FI == eu)
	goto g3
g4:
	tP = FJ
	goto g5
g6:
	FK = m.G1
	if base.B2i32(FK == 0)|base.B2i32(u == 55) != 0 {
		goto mF
	}
	tQ = eu
mG:
	mP = tQ
	goto g7
mF:
	m.StepsLeft = e - 1
	FL = Fn5456(m, bg, Z, w)
	a = m.M
	e = m.StepsLeft
	FM = m.G1
	if FM == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = bg
		C = eu
		D = aj
		E = w
		F = ak
		G = b
		H = iC
		I = ac
		J = a4
		K = al
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 55
		goto b
	}
	tQ = FL
	goto mG
g8:
	iD = bg + mP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iD
	tR = -118
	FO = base.B2i32(uint32(Z) <= uint32(iD))
	if uint32(Z) <= uint32(iD) {
		as = b
		at = tR
		goto c
	}
	tS = FO
	tT = iD
	ca = tR
	goto g9
hb:
	FQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	mS = base.B2i32(FQ != 1)
	goto hc
hd:
	if mS != 0 {
		FT = *(*int32)(unsafe.Add(a, uint32(l)))
		iE = FT
		goto he
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	ev = FS
	ew = 1
	goto hj
hf:
	m.StepsLeft = e - 1
	FV = m.T0[iE].(func(*base.Module, int32, int32, int32) int32)(m, bD, Z, w)
	a = m.M
	e = m.StepsLeft
	FW = m.G1
	if FW == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = iE
		C = bD
		D = aj
		E = w
		F = ak
		G = b
		H = mQ
		I = ac
		J = ca
		K = mR
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 56
		goto b
	}
	tV = FV
	goto hg
hh:
	tW = mR
	goto hi
hk:
	F0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	iF = base.B2i32(ew != F0)
	goto hl
hm:
	F2 = base.B2i32(uint32(bD) < uint32(Z))
	if uint32(bD) < uint32(Z) {
		goto mH
	}
	tX = 0
mI:
	tZ = F2
	cT = tX
	goto hp
mH:
	tX = ew
	goto mI
hn:
	m.StepsLeft = e - 1
	F4 = Fn5456(m, bD, Z, w)
	a = m.M
	e = m.StepsLeft
	F5 = m.G1
	if F5 == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = ev
		C = bD
		D = aj
		E = w
		F = ak
		G = b
		H = iF
		I = ac
		J = ca
		K = ew
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 57
		goto b
	}
	tY = F4
	goto ho
hq:
	t0 = bD + cT
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t0
	F7 = *(*int32)(unsafe.Add(a, uint32(n)))
	bh = t0
	ex = base.B2i32(F7 != ev)
	goto hr
hs:
	if ex != 0 {
		iJ = ev
		mU = ex
		goto hI
	}
	F9 = base.B2i32(uint32(Z) <= uint32(bh))
	if uint32(Z) <= uint32(bh) {
		mV = F9
		dB = bh
		iK = ex
		goto w
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	t1 = 1
	mT = t1
	iG = base.B2i32(Ga == t1)
	goto ht
hu:
	if iG != 0 {
		ey = mT
		goto hA
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(l)))
	iH = Gc
	goto hv
hw:
	m.StepsLeft = e - 1
	Ge = m.T0[iH].(func(*base.Module, int32, int32, int32) int32)(m, bh, Z, w)
	a = m.M
	e = m.StepsLeft
	Gf = m.G1
	if Gf == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = iH
		C = bh
		D = aj
		E = w
		F = ak
		G = b
		H = iG
		I = ac
		J = ca
		K = cT
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 58
		goto b
	}
	t2 = Ge
	goto hx
hy:
	Gh = *(*int32)(unsafe.Add(a, uint32(aj)))
	t3 = Gh
	goto hz
hB:
	Gj = *(*int32)(unsafe.Add(a, uint32(ak)))
	ez = base.B2i32(Gj == ey)
	goto hC
hD:
	t4 = Gk
	goto hE
hF:
	Gl = m.G1
	if base.B2i32(Gl == 0)|base.B2i32(u == 59) != 0 {
		goto mJ
	}
	t5 = ey
mK:
	iI = t5
	goto hG
mJ:
	m.StepsLeft = e - 1
	Gm = Fn5456(m, bh, Z, w)
	a = m.M
	e = m.StepsLeft
	Gn = m.G1
	if Gn == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = ey
		C = bh
		D = aj
		E = w
		F = ak
		G = b
		H = ez
		I = ac
		J = ca
		K = cT
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 59
		goto b
	}
	t5 = Gm
	goto mK
hH:
	t6 = iI + bh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t6
	mV = iI
	dB = t6
	iK = ez
	goto w
hJ:
	t7 = base.B2i32(iJ == 41)
	if iJ == 41 {
		fa = c
		fb = d
		da = Z
		fc = ai
		jS = t7
		db = bh
		fd = aj
		fe = w
		ff = ak
		fg = b
		fh = u
		fi = mU
		fj = ac
		fk = ca
		fl = cT
		fm = l
		fn = ar
		fo = ad
		fp = n
		fq = o
		fr = p
		fs = q
		ft = r
		fu = v
		fv = s
		fw = t
		goto p
	}
	t8 = t7
	goto hK
hL:
	t9 = base.B2i32(uint32(dB) < uint32(Z))
	if uint32(dB) < uint32(Z) {
		tU = t9
		bD = dB
		mQ = iK
		mR = cT
		goto ha
	}
	ua = t9
	goto hM
hO:
	Gt = *(*int32)(unsafe.Add(a, uint32(w+20)))
	iL = Gt
	eD = 1
	goto hP
hQ:
	m.StepsLeft = e - 1
	Gv = m.T0[iL].(func(*base.Module, int32, int32, int32) int32)(m, dC, Z, w)
	a = m.M
	e = m.StepsLeft
	Gw = m.G1
	if Gw == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = dC
		C = eA
		D = iL
		E = w
		F = eD
		G = b
		H = mW
		I = ac
		J = eB
		K = eC
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 60
		goto b
	}
	cb = Gv
	goto hR
hS:
	Gy = base.B2i32(cb == 38)
	if cb == 38 {
		bE = dC
		iS = eA
		bW = cb
		bi = eD
		mX = Gy
		bF = eB
		bX = eC
		goto x
	}
	ub = base.B2i32(cb == 82)
	if cb == 82 {
		bE = dC
		iS = eA
		bW = cb
		bi = eD
		mX = ub
		bF = eB
		bX = eC
		goto x
	}
	uc = ub
	goto hT
hV:
	GA = *(*int32)(unsafe.Add(a, uint32(w+48)))
	iP = base.B2i32(uint32(eE) < uint32(Z))
	iQ = GA
	goto hW
hX:
	m.StepsLeft = e - 1
	GC = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, eF, 4, w)
	a = m.M
	e = m.StepsLeft
	GD = m.G1
	if GD == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = eE
		C = iM
		D = eF
		E = w
		F = iP
		G = b
		H = iQ
		I = ac
		J = iN
		K = iO
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 61
		goto b
	}
	iR = GC
	goto hY
hZ:
	uf = base.B2i32(iR == 0)
	if iR == 0 {
		au = Z
		aA = ai
		bj = eE
		aV = iM
		a5 = eF
		cU = iP
		m8 = uf
		a6 = iN
		eM = iO
		goto z
	}
	ug = uf
	goto h0
h1:
	GG = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(GG+7))))
	GH = base.B2i32(uh&8 == 0)
	if uh&8 == 0 {
		au = Z
		aA = ai
		bj = bE
		aV = iS
		a5 = bW
		cU = bi
		m8 = GH
		a6 = bF
		eM = bX
		goto z
	}
	eG = 1
	cc = bW - 38
	goto h2
h3:
	switch cc {
	case 0:
		m1 = ai
		eJ = bE
		ut = eG
		uu = bW
		goto it
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		eK = ai
		i1 = bE
		eL = eG
		m3 = bW
		goto y
	case 10:
		goto mL
	default:
	}
	GJ = base.B2i32(bW != 82)
	if bW != 82 {
		eK = ai
		i1 = bE
		eL = eG
		m3 = GJ
		goto y
	}
mL:
	ui = *(*int32)(unsafe.Add(a, uint32(w+8)))
	GK = *(*int32)(unsafe.Add(a, uint32(w+12)))
	iT = ui
	eH = base.B2i32(ui != GK)
	goto h4
h5:
	uj = iT
	goto h6
h8:
	m.StepsLeft = e - 1
	GN = Fn5456(m, bE, Z, w)
	a = m.M
	e = m.StepsLeft
	GO = m.G1
	if GO == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = bE
		C = iT
		D = eH
		E = w
		F = bi
		G = b
		H = cc
		I = ac
		J = bF
		K = bX
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 62
		goto b
	}
	uk = GN
	goto h9
ia:
	ul = bE + mY
	iU = base.B2i32(uint32(Z) <= uint32(ul))
	bY = ul
	goto ib
ic:
	if iU != 0 {
		uo = iU
		goto ij
	}
	GR = *(*int32)(unsafe.Add(a, uint32(w+20)))
	iV = GR
	goto id
ie:
	m.StepsLeft = e - 1
	GT = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, bY, Z, w)
	a = m.M
	e = m.StepsLeft
	GU = m.G1
	if GU == 1 {
		x = c
		y = d
		z = Z
		A = ai
		B = iV
		C = bY
		D = eH
		E = w
		F = bi
		G = b
		H = cc
		I = ac
		J = bF
		K = bX
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 63
		goto b
	}
	iW = GT
	goto ig
ih:
	um = base.B2i32(iW == 41)
	if iW == 41 {
		mZ = um
		goto il
	}
	un = um
	goto ii
ik:
	up = 1
	*(*int32)(unsafe.Add(a, uint32(ai+44))) = bY + up
	*(*int32)(unsafe.Add(a, uint32(ai+40))) = bY - up
	as = b
	at = -215
	goto c
im:
	uq = *(*int32)(unsafe.Add(a, uint32(w+8)))
	GY = *(*int32)(unsafe.Add(a, uint32(w+12)))
	eI = base.B2i32(uq == GY)
	iX = uq
	goto in
io:
	ur = GZ
	goto ip
iq:
	G3 = m.G1
	if base.B2i32(G3 == 0)|base.B2i32(u == 64) != 0 {
		goto mM
	}
	us = iX
mN:
	iY = us
	goto ir
mM:
	m.StepsLeft = e - 1
	G4 = Fn5456(m, bY, Z, w)
	a = m.M
	e = m.StepsLeft
	G5 = m.G1
	if G5 == 1 {
		x = c
		y = d
		z = Z
		A = eI
		B = mZ
		C = bY
		D = iX
		E = w
		F = bi
		G = b
		H = cc
		I = ac
		J = bF
		K = bX
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 64
		goto b
	}
	us = G4
	goto mN
is:
	m0 = bY + iY
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = m0
	uD = eI
	m4 = m0
	m5 = m0
	uE = iY
	uF = bi
	uG = cc
	m6 = bF
	m7 = 0
	goto iJ
iu:
	uv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	G8 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	iZ = uv
	i0 = base.B2i32(uv != G8)
	goto iv
iw:
	uw = iZ
	goto ix
iz:
	m.StepsLeft = e - 1
	Hb = Fn5456(m, eJ, Z, w)
	a = m.M
	e = m.StepsLeft
	Hc = m.G1
	if Hc == 1 {
		x = c
		y = d
		z = Z
		A = m1
		B = eJ
		C = iZ
		D = i0
		E = w
		F = bi
		G = b
		H = cc
		I = ac
		J = bF
		K = bX
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 65
		goto b
	}
	ux = Hb
	goto iA
iB:
	uy = eJ + m2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = uy
	uz = uy
	uA = 0
	goto iC
iD:
	i2 = b + 4
	i3 = b + 8
	i4 = b + 12
	goto iE
iF:
	m.StepsLeft = e - 1
	Hg = Fn5530(m, 40, i4, Z, i2, eK, i3, eL)
	a = m.M
	e = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		x = c
		y = d
		z = Z
		A = eK
		B = i1
		C = eL
		D = i2
		E = w
		F = i3
		G = b
		H = i4
		I = ac
		J = bF
		K = bX
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 66
		goto b
	}
	i5 = Hg
	goto iG
iH:
	uB = eL
	uC = Z
	goto iI
iK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = m7
	*(*int32)(unsafe.Add(a, uint32(c+20))) = m5
	*(*int32)(unsafe.Add(a, uint32(c+16))) = m4
	h = c
	i = d
	g = b
	j = m6
	goto a
iL:
	i6 = m8
	goto iM
iN:
	switch i6 {
	case 0, 2:
	default:
		aW = bj
		nb = cU
		bG = i6
		cd = eM
		goto A
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(Ho+7))))
	Hp = base.B2i32(uH&8 == 0)
	if uH&8 == 0 {
		aW = bj
		nb = cU
		bG = Hp
		cd = eM
		goto A
	}
	uI = *(*int32)(unsafe.Add(a, uint32(w+8)))
	Hq = *(*int32)(unsafe.Add(a, uint32(w+12)))
	i7 = base.B2i32(uI != Hq)
	i8 = uI
	goto iO
iP:
	uJ = i8
	goto iQ
iS:
	m.StepsLeft = e - 1
	Ht = Fn5456(m, bj, au, w)
	a = m.M
	e = m.StepsLeft
	Hu = m.G1
	if Hu == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = bj
		C = aV
		D = a5
		E = w
		F = cU
		G = b
		H = i7
		I = ac
		J = a6
		K = i8
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 67
		goto b
	}
	uK = Ht
	goto iT
iU:
	na = bj + m9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = na
	cV = na
	i9 = base.B2i32(uint32(au) <= uint32(na))
	ja = 0
	goto iV
iW:
	if i9 != 0 {
		uM = i9
		eN = ja
		goto i0
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(w+20)))
	jb = Hx
	goto iX
iY:
	m.StepsLeft = e - 1
	Hz = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, cV, au, w)
	a = m.M
	e = m.StepsLeft
	HA = m.G1
	if HA == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = bj
		C = aV
		D = a5
		E = w
		F = cV
		G = b
		H = jb
		I = ac
		J = a6
		K = ja
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 68
		goto b
	}
	uL = Hz
	goto iZ
i1:
	HC = *(*int32)(unsafe.Add(a, uint32(w+48)))
	jc = HC
	goto i2
i3:
	m.StepsLeft = e - 1
	HE = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, eN, 4, w)
	a = m.M
	e = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = bj
		C = aV
		D = a5
		E = w
		F = cV
		G = b
		H = jc
		I = ac
		J = a6
		K = eN
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 69
		goto b
	}
	jd = HE
	goto i4
i5:
	if jd != 0 {
		jj = bj
		nf = a5
		ng = cV
		nh = jd
		ni = eN
		goto ji
	}
	uN = cV
	goto i6
i7:
	HI = base.B2i32(uint32(au) <= uint32(aW))
	if uint32(au) <= uint32(aW) {
		eV = aW
		dH = aV
		eW = a5
		eX = w
		eY = HI
		eZ = bG
		e0 = a6
		e1 = cd
		goto e
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(w+20)))
	je = HJ
	goto i8
i9:
	m.StepsLeft = e - 1
	HL = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, aW, au, w)
	a = m.M
	e = m.StepsLeft
	HM = m.G1
	if HM == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = aW
		C = aV
		D = a5
		E = w
		F = je
		G = b
		H = bG
		I = ac
		J = a6
		K = cd
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 70
		goto b
	}
	jf = HL
	goto ja
jb:
	HO = base.B2i32(jf != 80)
	if jf != 80 {
		eV = aW
		dH = aV
		eW = a5
		eX = w
		eY = HO
		eZ = bG
		e0 = a6
		e1 = cd
		goto e
	}
	HP = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(HP+7))))
	HQ = base.B2i32(uO&64 == 0)
	if uO&64 == 0 {
		eV = aW
		dH = aV
		eW = a5
		eX = w
		eY = HQ
		eZ = bG
		e0 = a6
		e1 = cd
		goto e
	}
	uP = *(*int32)(unsafe.Add(a, uint32(w+8)))
	HR = *(*int32)(unsafe.Add(a, uint32(w+12)))
	jg = uP
	jh = base.B2i32(uP == HR)
	goto jc
jd:
	uQ = HS
	goto je
jf:
	HT = m.G1
	if base.B2i32(HT == 0)|base.B2i32(u == 71) != 0 {
		goto mO
	}
	uR = jg
mP:
	nc = uR
	goto jg
mO:
	m.StepsLeft = e - 1
	HU = Fn5456(m, aW, au, w)
	a = m.M
	e = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = aW
		C = aV
		D = jg
		E = w
		F = jh
		G = b
		H = bG
		I = ac
		J = a6
		K = cd
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 71
		goto b
	}
	uR = HU
	goto mP
jh:
	eO = aW + nc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eO
	nd = -119
	if uint32(au) <= uint32(eO) {
		as = b
		at = nd
		goto c
	}
	ji = 1
	ne = w + 8
	uS = *(*int32)(unsafe.Add(a, uint32(ne)))
	HX = base.B2i32(uS != ji)
	if uS != ji {
		uV = ji
		nj = aV
		jo = eO
		nk = HX
		nl = bG
		nm = nd
		jp = ne
		goto jo
	}
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	eQ = ji
	eR = aV
	ce = eO
	dD = HY
	uY = bG
	dE = nd
	dF = ne
	goto jv
jj:
	if nf == 45 {
		goto mQ
	}
	uT = ng
mR:
	jk = b + 8
	jl = b + 4
	jm = b + 12
	jn = uT
	goto jk
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jj
	uT = jj
	goto mR
jl:
	uU = 1
	m.StepsLeft = e - 1
	H1 = Fn5530(m, 40, jm, au, jl, aA, jk, uU)
	a = m.M
	e = m.StepsLeft
	H2 = m.G1
	if H2 == uU {
		x = c
		y = d
		z = au
		A = aA
		B = jk
		C = jl
		D = jm
		E = w
		F = jn
		G = b
		H = nh
		I = ac
		J = a6
		K = ni
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 72
		goto b
	}
	eP = H1
	goto jm
jn:
	if eP < 0 {
		as = b
		at = eP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+16))) = jn
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = H4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 1
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = H5
	h = c
	i = d
	g = b
	j = eP
	goto a
jp:
	H7 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	jq = H7
	goto jq
jr:
	m.StepsLeft = e - 1
	H9 = m.T0[jq].(func(*base.Module, int32, int32, int32) int32)(m, jo, au, w)
	a = m.M
	e = m.StepsLeft
	Ia = m.G1
	if Ia == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = jq
		C = nj
		D = jo
		E = w
		F = nk
		G = b
		H = nl
		I = ac
		J = nm
		K = jp
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 73
		goto b
	}
	uW = H9
	goto js
jt:
	Ic = *(*int32)(unsafe.Add(a, uint32(jp)))
	uX = Ic
	goto ju
jw:
	Ie = *(*int32)(unsafe.Add(a, uint32(w+12)))
	cW = base.B2i32(Ie == eQ)
	goto jx
jy:
	uZ = If
	goto jz
jA:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(u == 74) != 0 {
		goto mS
	}
	u0 = eQ
mT:
	nn = u0
	goto jB
mS:
	m.StepsLeft = e - 1
	Ih = Fn5456(m, ce, au, w)
	a = m.M
	e = m.StepsLeft
	Ii = m.G1
	if Ii == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = eQ
		C = eR
		D = ce
		E = w
		F = dD
		G = b
		H = cW
		I = ac
		J = dE
		K = dF
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 74
		goto b
	}
	u0 = Ih
	goto mT
jC:
	u1 = nn + ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u1
	eS = dD - 61
	dG = u1
	goto jD
jE:
	switch eS {
	case 0:
		u2 = eS
		no = eR
		np = dD
		nq = dE
		goto jJ
	case 1:
	default:
		eV = eS
		dH = eR
		eW = ce
		eX = dG
		eY = dD
		eZ = cW
		e0 = dE
		e1 = dF
		goto e
	}
	jr = b + 8
	js = b + 4
	jt = b + 12
	goto jF
jG:
	m.StepsLeft = e - 1
	Im = Fn5530(m, 40, jt, au, js, aA, jr, 0)
	a = m.M
	e = m.StepsLeft
	In = m.G1
	if In == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = jr
		C = js
		D = ce
		E = dG
		F = jt
		G = b
		H = cW
		I = ac
		J = dE
		K = dF
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 75
		goto b
	}
	eT = Im
	goto jH
jI:
	if eT < 0 {
		as = b
		at = eT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dG
	Ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = Ip
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Iq
	h = c
	i = d
	g = b
	j = eT
	goto a
jK:
	ju = u2
	goto jL
jM:
	m.StepsLeft = e - 1
	It = Fn5528(m, 40, c, ju, au, aA)
	a = m.M
	e = m.StepsLeft
	Iu = m.G1
	if Iu == 1 {
		x = c
		y = d
		z = au
		A = aA
		B = ju
		C = no
		D = ce
		E = dG
		F = np
		G = b
		H = cW
		I = ac
		J = nq
		K = dF
		L = l
		N = ar
		O = ad
		P = n
		Q = o
		R = p
		S = q
		T = r
		U = v
		V = s
		W = t
		X = 76
		goto b
	}
	eU = It
	goto jN
jO:
	if 0 <= eU {
		h = c
		i = d
		g = b
		j = eU
		goto a
	}
	as = b
	at = eU
	goto c
jP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dH
	goto jQ
jR:
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if Iy&16 == 0 {
		h = c
		i = d
		g = b
		j = dI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	h = c
	i = d
	g = b
	j = dI
	goto a
jT:
	if nr&4096 == 0 {
		h = c
		i = d
		g = b
		j = jE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	h = c
	i = d
	g = b
	j = jE
	goto a
jV:
	if nt&8388608 == 0 {
		h = c
		i = d
		g = b
		j = jF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	IB = *(*int32)(unsafe.Add(a, uint32(ns)))
	if IB&8 != 0 {
		goto mU
	}
	vk = 2
mV:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = vk
	h = c
	i = d
	g = b
	j = jF
	goto a
mU:
	vk = 1
	goto mV
jX:
	if nv&8388608 == 0 {
		h = dJ
		i = jG
		g = jH
		j = jI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 9
	vF = 16
	ID = *(*int32)(unsafe.Add(a, uint32(nu)))
	if ID&8 != 0 {
		goto mW
	}
	vG = 32
mX:
	*(*int32)(unsafe.Add(a, uint32(dJ+vF))) = vG
	h = dJ
	i = jG
	g = jH
	j = jI
	goto a
mW:
	vG = vF
	goto mX
jZ:
	if nw&131072 == 0 {
		h = e2
		i = jJ
		g = jK
		j = jL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = 16
	h = e2
	i = jJ
	g = jK
	j = jL
	goto a
j1:
	nQ = *(*int32)(unsafe.Add(a, uint32(dK)))
	v4 = *(*int32)(unsafe.Add(a, uint32(e4+32)))
	IG = base.B2i32(uint32(nQ) <= uint32(v4))
	if uint32(nQ) <= uint32(v4) {
		h = e3
		i = dK
		g = e5
		j = e6
		goto a
	}
	nR = IG
	nS = nQ
	goto j2
j3:
	nT = 0
	II = m.G1
	if II == 2 {
		goto mY
	}
	jM = e4
	v6 = nT
mZ:
	IP = m.G1
	if IP == 2 {
		goto m0
	}
	v7 = nT
m1:
	IW = m.G1
	if IW == 0 {
		goto m2
	}
	e7 = v6
	v9 = nT
m3:
	IZ = m.G1
	if IZ == 0 {
		goto m4
	}
m5:
	I2 = m.G1
	wa = 0
	if base.B2i32(I2 == wa)|base.B2i32(v7 == wa) != 0 {
		goto m6
	}
s:
	I4 = m.G1
	if I4 == 0 {
		goto m7
	}
I:
	Je = m.G1
	if Je == 1 {
		x = e3
		y = dK
		z = nR
		A = e4
		B = nS
		C = nx
		D = ny
		E = nz
		F = nA
		G = e5
		H = nC
		I = nD
		J = e6
		K = nE
		L = nF
		N = nG
		O = nH
		P = nI
		Q = nJ
		R = nK
		S = nL
		T = nM
		U = nN
		V = nO
		W = nP
		X = 77
		goto b
	}
	goto j4
mY:
	IJ = m.G2
	IK = m.G2
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IJ))) = IL - 8
	IM = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(IM)))
	IN = *(*int32)(unsafe.Add(a, uint32(v5)))
	IO = *(*int32)(unsafe.Add(a, uint32(v5)+4))
	jM = IN
	v6 = IO
	goto mZ
m8:
	I5 = m.G2
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)))
	*(*int32)(unsafe.Add(a, uint32(I6))) = 0
	I7 = m.G2
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I7))) = I9 + 4
	Ja = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = jM
	*(*int32)(unsafe.Add(a, uint32(wb)+4)) = e7
	Jb = m.G2
	Jc = m.G2
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	*(*int32)(unsafe.Add(a, uint32(Jb))) = Jd + 8
	goto I
m0:
	IQ = m.G2
	IR = m.G2
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	*(*int32)(unsafe.Add(a, uint32(IQ))) = IS - 4
	IT = m.G2
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	v7 = IV
	goto m1
m2:
	IX = m.G0
	v8 = IX - 16
	m.G0 = v8
	IY = *(*int32)(unsafe.Add(a, _consts[50]))
	e7 = v8
	v9 = base.B2i32(IY == 3311)
	goto m3
m4:
	if v9 != 0 {
		goto s
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(jM+12)))
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(I0+11))))
	if I1&1 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = 16890504
	goto m5
m6:
	m.StepsLeft = e - 1
	Fn5529(m, jM, 16858178, e7)
	a = m.M
	e = m.StepsLeft
	I3 = m.G1
	if I3 == 1 {
		goto m8
	}
	goto s
m7:
	m.G0 = e7 + 16
	goto I
j6:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	Jh = base.B2i32(wg&2 == 0)
	if wg&2 == 0 {
		h = cf
		i = cg
		g = b0
		j = cj
		goto a
	}
	wh = Jh
	goto j7
j9:
	Jj = base.B2i32(uint32(bk) <= uint32(bl))
	if uint32(bk) <= uint32(bl) {
		fa = cf
		fb = cg
		da = bk
		fc = ch
		jS = Jj
		db = bl
		fd = bZ
		fe = bH
		ff = ci
		fg = b0
		fh = cX
		fi = jN
		fj = cY
		fk = cj
		fl = jO
		fm = ck
		fn = cZ
		fo = c0
		fp = c1
		fq = c2
		fr = c3
		fs = c4
		ft = c5
		fu = cl
		fv = c6
		fw = c7
		goto p
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	nU = base.B2i32(Jk != 1)
	goto ka
kb:
	if nU != 0 {
		Jn = *(*int32)(unsafe.Add(a, uint32(ck)))
		jP = Jn
		goto kc
	}
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	c8 = Jm
	e8 = 1
	goto kh
kd:
	m.StepsLeft = e - 1
	Jp = m.T0[jP].(func(*base.Module, int32, int32, int32) int32)(m, bl, bk, bH)
	a = m.M
	e = m.StepsLeft
	Jq = m.G1
	if Jq == 1 {
		x = cf
		y = cg
		z = bk
		A = ch
		B = jP
		C = bl
		D = bZ
		E = bH
		F = ci
		G = b0
		H = jN
		I = cY
		J = cj
		K = jO
		L = ck
		N = cZ
		O = c0
		P = c1
		Q = c2
		R = c3
		S = c4
		T = c5
		U = cl
		V = c6
		W = c7
		X = 78
		goto b
	}
	wj = Jp
	goto ke
kf:
	wk = jP
	goto kg
ki:
	Ju = *(*int32)(unsafe.Add(a, uint32(ci)))
	c9 = base.B2i32(Ju == e8)
	goto kj
kk:
	wl = Jv
	goto kl
km:
	Jw = m.G1
	if base.B2i32(Jw == 0)|base.B2i32(cX == 79) != 0 {
		goto m9
	}
	wm = e8
na:
	nV = wm
	goto kn
m9:
	m.StepsLeft = e - 1
	Jx = Fn5456(m, bl, bk, bH)
	a = m.M
	e = m.StepsLeft
	Jy = m.G1
	if Jy == 1 {
		x = cf
		y = cg
		z = bk
		A = ch
		B = e8
		C = bl
		D = bZ
		E = bH
		F = ci
		G = b0
		H = c9
		I = cY
		J = cj
		K = c8
		L = ck
		N = cZ
		O = c0
		P = c1
		Q = c2
		R = c3
		S = c4
		T = c5
		U = cl
		V = c6
		W = c7
		X = 79
		goto b
	}
	wm = Jx
	goto na
ko:
	wn = nV + bl
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = wn
	JA = *(*int32)(unsafe.Add(a, uint32(cl)))
	jQ = JA
	e9 = wn
	goto kp
kq:
	m.StepsLeft = e - 1
	JC = m.T0[jQ].(func(*base.Module, int32, int32, int32) int32)(m, c8, 0, bH)
	a = m.M
	e = m.StepsLeft
	JD = m.G1
	if JD == 1 {
		x = cf
		y = cg
		z = bk
		A = ch
		B = jQ
		C = e9
		D = bZ
		E = bH
		F = ci
		G = b0
		H = c9
		I = cY
		J = cj
		K = c8
		L = ck
		N = cZ
		O = c0
		P = c1
		Q = c2
		R = c3
		S = c4
		T = c5
		U = cl
		V = c6
		W = c7
		X = 80
		goto b
	}
	jR = JC
	goto kr
ks:
	wo = base.B2i32(jR == 0)
	if jR == 0 {
		wi = wo
		bl = e9
		jN = c9
		jO = c8
		goto j8
	}
	nW = wo
	goto kt
kv:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(nZ))))
	JH = base.B2i32(wK&2 == 0)
	if wK&2 == 0 {
		h = nX
		i = nY
		g = n0
		j = n1
		goto a
	}
	wL = JH
	goto kw
kx:
	wM = base.B2i32(uint32(db) < uint32(da))
	if uint32(db) < uint32(da) {
		c = fa
		d = fb
		k = da
		aq = fc
		pX = wM
		bc = db
		pY = fd
		f = fe
		li = ff
		b = fg
		u = fh
		lj = fi
		Y = fj
		b4 = fk
		lk = fl
		l = fm
		aa = fn
		ab = fo
		n = fp
		o = fq
		p = fr
		q = fs
		r = ft
		v = fu
		s = fv
		t = fw
		goto R
	}
	wN = wM
	goto ky
kA:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(n2))) = xc
	as = n3
	at = xc
	goto c
kB:
	*(*int32)(unsafe.Add(a, uint32(dL))) = 9
	*(*int32)(unsafe.Add(a, uint32(dL+16))) = 8
	h = dL
	i = jT
	g = jU
	j = jV
	goto a
kC:
	*(*int32)(unsafe.Add(a, uint32(dM))) = 9
	*(*int32)(unsafe.Add(a, uint32(dM+16))) = 1
	h = dM
	i = jW
	g = jX
	j = jY
	goto a
kE:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(fx+9))))
	xf = base.B2i32(xe&2 == 0)
	if xe&2 == 0 {
		aX = jZ
		a7 = j0
		aH = j1
		fV = xf
		b1 = j2
		fW = j3
		b2 = j4
		aB = j5
		bm = j6
		aP = j7
		bn = j8
		bo = j9
		a8 = fx
		a9 = ka
		bp = kb
		bq = kc
		br = kd
		bs = ke
		bt = kf
		bu = kg
		bv = kh
		bw = ki
		bx = kj
		by = kk
		bz = kl
		bA = km
		goto g
	}
	aQ = jZ
	bI = j0
	ba = j1
	dP = xf
	dc = j2
	dQ = j3
	dd = j4
	aL = j5
	cn = j6
	bb = j7
	co = j8
	cp = j9
	b3 = fx
	bJ = ka
	cq = kb
	cr = kc
	cs = kd
	ct = ke
	cu = kf
	cv = kg
	cw = kh
	cx = ki
	cy = kj
	cz = kk
	cA = kl
	cB = km
	goto d
kF:
	cm = kn
	fy = ko
	fz = kp
	fA = kq
	fB = kr
	fC = ks
	fD = kt
	fE = ku
	fF = kv
	fG = kw
	fH = kx
	fI = ky
	fJ = kz
	dN = -1
	fK = kA
	fL = kB
	dO = 1
	fM = kC
	fN = kD
	fO = kE
	fP = kF
	fQ = kG
	fR = kH
	fS = kI
	fT = kJ
	fU = kK
	goto f
kG:
	xg = o1
	goto kH
kI:
	xh = pu
	goto kJ
kK:
	*(*int32)(unsafe.Add(a, uint32(cm))) = 10
	*(*int32)(unsafe.Add(a, uint32(cm+20))) = dN
	xi = cm + 16
	*(*int32)(unsafe.Add(a, uint32(xi))) = dO
	xj = xi
	goto kL
kM:
	kL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	JS = base.B2i32(uint32(aH) <= uint32(kL))
	if uint32(aH) <= uint32(kL) {
		aQ = aX
		bI = a7
		ba = aH
		dP = JS
		dc = b1
		dQ = kL
		dd = b2
		aL = aB
		cn = bm
		bb = aP
		co = bn
		cp = bo
		b3 = a8
		bJ = a9
		cq = bp
		cr = bq
		cs = br
		ct = bs
		cu = bt
		cv = bu
		cw = bv
		cx = bw
		cy = bx
		cz = by
		cA = bz
		cB = bA
		goto d
	}
	JT = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	kM = JT
	bB = kL
	goto kN
kO:
	m.StepsLeft = e - 1
	JV = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, bB, aH, aB)
	a = m.M
	e = m.StepsLeft
	JW = m.G1
	if JW == 1 {
		x = aX
		y = a7
		z = aH
		A = kM
		B = b1
		C = bB
		D = b2
		E = aB
		F = bm
		G = aP
		H = bo
		I = a8
		J = a9
		K = bp
		L = bq
		N = br
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		X = 81
		goto b
	}
	kN = JV
	goto kP
kQ:
	JY = base.B2i32(kN != 63)
	if kN != 63 {
		aQ = aX
		bI = a7
		ba = aH
		dP = JY
		dc = b1
		dQ = bB
		dd = b2
		aL = aB
		cn = bm
		bb = aP
		co = bn
		cp = bo
		b3 = a8
		bJ = a9
		cq = bp
		cr = bq
		cs = br
		ct = bs
		cu = bt
		cv = bu
		cw = bv
		cx = bw
		cy = bx
		cz = by
		cA = bz
		cB = bA
		goto d
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+3)))
	JZ = base.B2i32(xk&2 == 0)
	if xk&2 == 0 {
		aQ = aX
		bI = a7
		ba = aH
		dP = JZ
		dc = b1
		dQ = bB
		dd = b2
		aL = aB
		cn = bm
		bb = aP
		co = bn
		cp = bo
		b3 = a8
		bJ = a9
		cq = bp
		cr = bq
		cs = br
		ct = bs
		cu = bt
		cv = bu
		cw = bv
		cx = bw
		cy = bx
		cz = by
		cA = bz
		cB = bA
		goto d
	}
	xl = 1
	xm = aB + 8
	J0 = *(*int32)(unsafe.Add(a, uint32(xm)))
	kO = base.B2i32(J0 == xl)
	fX = xm
	kP = xl
	goto kR
kS:
	if kO != 0 {
		xp = kO
		fY = kP
		goto kY
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	kQ = J2
	goto kT
kU:
	m.StepsLeft = e - 1
	J4 = m.T0[kQ].(func(*base.Module, int32, int32, int32) int32)(m, bB, aH, aB)
	a = m.M
	e = m.StepsLeft
	J5 = m.G1
	if J5 == 1 {
		x = aX
		y = a7
		z = aH
		A = kQ
		B = fX
		C = bB
		D = kP
		E = aB
		F = bm
		G = aP
		H = bo
		I = a8
		J = a9
		K = bp
		L = bq
		N = br
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		X = 82
		goto b
	}
	xn = J4
	goto kV
kW:
	J7 = *(*int32)(unsafe.Add(a, uint32(fX)))
	xo = J7
	goto kX
kZ:
	J9 = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	kR = base.B2i32(fY == J9)
	goto k0
k1:
	xq = Ka
	goto k2
k3:
	Kb = m.G1
	if base.B2i32(Kb == 0)|base.B2i32(bn == 83) != 0 {
		goto nb
	}
	xr = fY
nc:
	pE = xr
	goto k4
nb:
	m.StepsLeft = e - 1
	Kc = Fn5456(m, bB, aH, aB)
	a = m.M
	e = m.StepsLeft
	Kd = m.G1
	if Kd == 1 {
		x = aX
		y = a7
		z = aH
		A = kR
		B = fX
		C = bB
		D = fY
		E = aB
		F = bm
		G = aP
		H = bo
		I = a8
		J = a9
		K = bp
		L = bq
		N = br
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		X = 83
		goto b
	}
	xr = Kc
	goto nc
k5:
	*(*int64)(unsafe.Add(a, uint32(aX+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bB + pE
	h = aX
	i = a7
	g = aP
	j = a9
	goto a
k6:
	xs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	pF = base.B2i32(uint32(ba) <= uint32(xs))
	cC = xs
	goto k7
k8:
	if pF != 0 {
		goto h
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	kS = Kh
	goto k9
la:
	m.StepsLeft = e - 1
	Kj = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, cC, ba, aL)
	a = m.M
	e = m.StepsLeft
	Kk = m.G1
	if Kk == 1 {
		x = aQ
		y = bI
		z = ba
		A = kS
		B = dc
		C = cC
		D = dd
		E = aL
		F = cn
		G = bb
		H = cp
		I = b3
		J = bJ
		K = cq
		L = cr
		N = cs
		O = ct
		P = cu
		Q = cv
		R = cw
		S = cx
		T = cy
		U = cz
		V = cA
		W = cB
		X = 84
		goto b
	}
	pG = Kj
	goto lb
lc:
	if pG != 43 {
		goto h
	}
	xt = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	if xt&16 != 0 {
		goto nd
	}
ne:
	if xt&32 == 0 {
		goto h
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if Kn != 11 {
		goto h
	}
nf:
	xu = 1
	xv = aL + 8
	Ko = *(*int32)(unsafe.Add(a, uint32(xv)))
	kT = base.B2i32(Ko == xu)
	kU = xv
	kV = xu
	goto ld
nd:
	Km = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if Km != 11 {
		goto nf
	}
	goto ne
le:
	if kT != 0 {
		pH = kT
		fZ = kV
		goto lk
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	kW = Kq
	goto lf
lg:
	m.StepsLeft = e - 1
	Ks = m.T0[kW].(func(*base.Module, int32, int32, int32) int32)(m, cC, ba, aL)
	a = m.M
	e = m.StepsLeft
	Kt = m.G1
	if Kt == 1 {
		x = aQ
		y = bI
		z = ba
		A = kW
		B = kU
		C = cC
		D = kV
		E = aL
		F = cn
		G = bb
		H = cp
		I = b3
		J = bJ
		K = cq
		L = cr
		N = cs
		O = ct
		P = cu
		Q = cv
		R = cw
		S = cx
		T = cy
		U = cz
		V = cA
		W = cB
		X = 85
		goto b
	}
	xw = Ks
	goto lh
li:
	Kv = *(*int32)(unsafe.Add(a, uint32(kU)))
	xx = Kv
	goto lj
ll:
	xy = pH
	goto lm
ln:
	xz = Kw
	goto lo
lp:
	Kz = m.G1
	if base.B2i32(Kz == 0)|base.B2i32(co == 86) != 0 {
		goto ng
	}
	xA = fZ
nh:
	xB = xA
	goto lq
ng:
	m.StepsLeft = e - 1
	KA = Fn5456(m, cC, ba, aL)
	a = m.M
	e = m.StepsLeft
	KB = m.G1
	if KB == 1 {
		x = aQ
		y = bI
		z = ba
		A = pH
		B = kU
		C = cC
		D = fZ
		E = aL
		F = cn
		G = bb
		H = cp
		I = b3
		J = bJ
		K = cq
		L = cr
		N = cs
		O = ct
		P = cu
		Q = cv
		R = cw
		S = cx
		T = cy
		U = cz
		V = cA
		W = cB
		X = 86
		goto b
	}
	xA = KA
	goto nh
lr:
	*(*int64)(unsafe.Add(a, uint32(aQ+24))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cC + xB
	h = aQ
	i = bI
	g = bb
	j = bJ
	goto a
ls:
	*(*int64)(unsafe.Add(a, uint32(aQ+24))) = 1
	goto lt
lu:
	KF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = KF
	KG = *(*int32)(unsafe.Add(a, uint32(h)))
	xC = KG
	goto lv
lw:
	m.G0 = as + 16
	m.StepsLeft = e
	return at
}
func Fn7721(m *base.Module, l0 int32) int32 {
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
	Fw = Fn7533(m, ht, 32, 4)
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
	Fn7722(m, d)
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
	FE = Fn7723(m, d, 22, 0)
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
	Fn7724(m, d, gc)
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
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 16834398
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(eL))) = 16922247
	ns = eL
	goto dQ
dR:
	m.StepsLeft = c - 1
	Gf = Fn8169(m, 18622928, 16974679, ns)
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
	Fn7725(m, d, hB, ve)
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
	Fn7608(m, hE, hF, hG)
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
	Hd = Fn7533(m, hM, 24, 4)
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
	nL = 16890281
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
	HL = Fn7572(m, hP, nK, nL, nM, 2)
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
	Io = Fn7533(m, hW, 20, 4)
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
	I1 = Fn7533(m, h2, vZ, vZ)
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
	JC = Fn7533(m, h6, 24, 4)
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
	n4 = 16787142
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
	J8 = Fn7572(m, h9, n3, n4, n5, 2)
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
	Kp = Fn7618(m, ic, id, 32, gh, cL, cM, cN, cO, cP)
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
	Fn7726(m, d, gk)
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
	Fn7578(m, iD, iE, iF, iG, 328)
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
	Fn7605(m, iQ, gn, eV)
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
	Fn7608(m, iS, iT, iU)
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
	Lo = Fn7533(m, i0, 24, 4)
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
	oq = 16915673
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
	LV = Fn7572(m, i3, op, oq, or, 2)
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
	ME = Fn7533(m, ja, 20, 4)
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
	Nh = Fn7533(m, jg, w4, w4)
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
	NS = Fn7533(m, jj, 24, 4)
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
	oJ = 16890281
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
	Oo = Fn7572(m, jm, oI, oJ, oK, 2)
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
	O1 = Fn7533(m, jt, 20, 4)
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
	Pj = Fn7618(m, cS, jv, 0, jw, cT, cU, cV, cW, cX)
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
	oS = 16791986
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
	PE = Fn7572(m, jy, oR, oS, oT, 2)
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
	oV = 16902939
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
	Qa = Fn7572(m, jC, oU, oV, oW, 2)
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
	QQ = Fn7533(m, jH, 40, 4)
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
	RC = Fn7533(m, jM, e9, 4)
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
	RZ = *(*int32)(unsafe.Add(a, _consts[51]))
	pi = RZ
	goto i6
i7:
	yb = 1
	m.StepsLeft = c - 1
	R1 = Fn8174(m, 16965872, 33, yb, pi)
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
	pp = 16923295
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
	SL = Fn7572(m, jS, po, pp, pq, 2)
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
	To = Fn7533(m, jY, 20, 4)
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
	Fn7607(m, Z, ar, bo)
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
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 16822804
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
	Uh = Fn7533(m, j6, 48, 4)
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
	UU = Fn7533(m, j9, 16, 4)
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
	U9 = Fn7727(m, d, fe, 0, kb)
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
	Fn7607(m, Z, kd, dN)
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
	Fn7608(m, Z, kg, kh)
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
	VU = Fn7533(m, kn, 24, 4)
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
	Fn7607(m, Z, ar, bq)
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
	Fn7608(m, Z, kw, ar)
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
	WQ = Fn7533(m, kC, 24, 4)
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
	qj = 16798029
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
	Xm = Fn7572(m, kF, qi, qj, qk, 2)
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
	XD = Fn7618(m, kJ, kI, 32, kK, kL, kM, dS, dT, dU)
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
	X9 = Fn7533(m, kR, 48, 4)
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
	YO = Fn7533(m, kX, Ac, Ac)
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
	Zp = Fn7533(m, k3, 24, 4)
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
	Fn7608(m, k8, k9, la)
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
	Z8 = Fn7533(m, lg, 24, 4)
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
	aaN = Fn7533(m, lk, 28, 4)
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
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(abe)+uint32(_consts[52]))))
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
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = 16858740
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(fx))) = 16922300
	re = fx
	goto mo
mp:
	m.StepsLeft = c - 1
	abJ = Fn8169(m, 18622928, 16974679, re)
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
	acg = *(*int32)(unsafe.Add(a, _consts[51]))
	rh = acg
	goto mz
mA:
	Bu = 1
	m.StepsLeft = c - 1
	aci = Fn8174(m, 16965872, 33, Bu, rh)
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
	add = Fn7533(m, aO, D, 4)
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
	ado = Fn7533(m, aS, D, 4)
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
	adw = Fn7533(m, aS, D, 4)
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
	adC = Fn7533(m, aS, fG, 4)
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
	Fn7711(m, hc, az)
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
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = 16843374
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = 16886171
	*(*int32)(unsafe.Add(a, uint32(fK))) = 16941100
	sw = fK
	goto ok
ol:
	m.StepsLeft = c - 1
	aeb = Fn8169(m, 18622928, 16974679, sw)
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
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = 16843374
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = 16886171
	*(*int32)(unsafe.Add(a, uint32(fL))) = 16875755
	sJ = fL
	goto ov
ow:
	m.StepsLeft = c - 1
	aeI = Fn8169(m, 18622928, 16974679, sJ)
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
	ae4 = Fn7533(m, bw, cz, 4)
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
	afa = Fn7533(m, bw, cy, 4)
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
	afN = *(*int32)(unsafe.Add(a, _consts[51]))
	t8 = afN
	goto oS
oT:
	Et = 1
	m.StepsLeft = c - 1
	afP = Fn8174(m, 16965872, 33, Et, t8)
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
	Fn2967(m, uo)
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
	Fn2967(m, up)
	a = m.M
	c = m.StepsLeft
	if ED != 0 {
		up = ED
		goto o2
	}
	goto aJ
	goto aJ
}
func Fn8194(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
