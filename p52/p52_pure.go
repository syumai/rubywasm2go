package p52

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p42"
	"unsafe"
)

func Fn440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, zk, zl, zm, zn, zo, am, zp, zq, zr, zs, zt, zu, zv, zw, zx int32
	var zy, zz, zA, an, p7, ek, bZ, ai, lq, J, p8, af, at, L, p9, zB int32
	var zC, zD, zE, zF, zG, zH, d, zI, qa, qb, zJ, b0, zK, a0, zL, zM int32
	var zN, zO, qc, zP, zQ, lr, zR, qd, zS, ls, zT, zU, qe, b1, zV, zW int32
	var qf, zX, zY, qg, qh, lt, zZ, z0, aT, z1, el, qi, f7, qj, lu, F int32
	var lv, z2, qk, ql, z3, z4, z5, z6, z7, z8, z9, qm, Aa, Ab, Ac, Ad int32
	var Ae, Af, Ag, qn, Ah, Ai, f8, Aj, qo, Ak, Al, lw, Am, An, Ao, Ap int32
	var Aq, Ar, qp, As, At, Au, Av, Aw, qq, Ax, c, Ay, Az, b2, AA, qr int32
	var AB, lx, AC, AD, aU, AE, AF, AG, qs, AH, AI, f9, ga, qt, ly, lz int32
	var AJ, AK, AL, AM, AN, AO, AP, AQ, em, AR, AS, AT, AU, AV, AW, AX int32
	var qu, AY, AZ, qv, A0, A1, A2, A3, A4, A5, qw, A6, A7, A8, A9, Ba int32
	var Bb, lA, lB, gb, Bc, Bd, Be, en, eo, Bf, qx, Bg, Bh, Bi, lC, Bj int32
	var gc, Bk, ax, Bl, qy, Bm, Bn, D, Bo, Bp, a1, qz, Bq, lD, Br, Bs int32
	var Bt, Bu, Bv, gd, Bw, Bx, By, Bz, ay, N, qA, qB, BA, BB, BC, BD int32
	var BE, BF, BG, lE, BH, qC, b3, a2, BI, BJ, lF, lG, b4, BK, qD, qE int32
	var lH, qF, BL, lI, BM, lJ, lK, BN, BO, ge, gf, lL, gg, BP, qG, BQ int32
	var BR, qH, b5, b6, a3, b7, BS, qI, qJ, qK, qL, BT, BU, lM, BV, qM int32
	var BW, BX, qN, qO, qP, qQ, qR, BY, BZ, B0, B1, B2, B3, gh, B4, B5 int32
	var B6, qS, B7, ao, B8, qT, lN, B9, Ca, Cb, Cc, Cd, gi, Ce, Cf, Cg int32
	var Ch, az, O, qU, qV, Ci, Cj, Ck, Cl, Cm, Cn, Co, lO, Cp, qW, b8 int32
	var a4, Cq, Cr, lP, lQ, b9, Cs, qX, qY, lR, qZ, Ct, lS, Cu, lT, lU int32
	var Cv, Cw, gj, gk, lV, gl, Cx, q0, Cy, Cz, q1, ca, cb, a5, cc, CA int32
	var q2, q3, q4, q5, CB, CC, lW, CD, q6, CE, CF, q7, q8, q9, ra, rb int32
	var CG, CH, CI, CJ, CK, CL, gm, CM, CN, CO, rc, CP, P, CQ, lX, CR int32
	var CS, CT, CU, CV, gn, CW, CX, CY, CZ, aA, Q, rd, re, C0, C1, C2 int32
	var C3, C4, C5, C6, lY, C7, rf, cd, a6, C8, C9, lZ, l1, ce, Da, rg int32
	var rh, l2, ri, Db, l3, Dc, l4, l5, Dd, De, gp, gq, l6, gr, Df, rj int32
	var Dg, Dh, rk, cf, cg, a7, ch, Di, rl, rm, rn, ro, Dj, Dk, l7, Dl int32
	var rp, Dm, Dn, rq, rr, rs, rt, ru, Do, Dp, Dq, Dr, Ds, Dt, gs, Du int32
	var Dv, Dw, rv, Dx, G, Dy, l8, Dz, DA, DB, DC, DD, gt, DE, DF, DG int32
	var DH, aB, R, rw, rx, DI, DJ, DK, DL, DM, DN, DO, l9, DP, ry, ci int32
	var a8, DQ, DR, ma, mb, cj, DS, rz, rA, mc, rB, DT, md, DU, me, mf int32
	var DV, DW, gu, gv, mg, gw, DX, rC, DY, DZ, rD, ck, cl, a9, cm, D0 int32
	var rE, rF, rG, rH, D1, D2, mh, D3, rI, D4, D5, rJ, rK, rL, rM, rN int32
	var D6, D7, D8, D9, Ea, Eb, gx, Ec, Ed, Ee, rO, Ef, w, Eg, mi, Eh int32
	var Ei, Ej, Ek, El, gy, Em, En, Eo, Ep, aC, S, rP, rQ, Eq, Er, Es int32
	var Et, Eu, Ev, Ew, mj, Ex, rR, cn, ba, Ey, Ez, mk, ml, co, EA, rS int32
	var rT, mm, rU, EB, mn, EC, mo, mp, ED, EE, gz, gA, mq, gB, EF, rV int32
	var EG, EH, rW, cp, cq, bb, cr, EI, rX, rY, rZ, r0, EJ, EK, mr, EL int32
	var r1, EM, EN, r2, r3, r4, r5, r6, EO, EP, EQ, ER, ES, ET, gC, EU int32
	var EV, EW, r7, EX, t, EY, ms, EZ, E0, E1, E2, E3, gD, E4, E5, E6 int32
	var E7, aD, T, r8, r9, E8, E9, Fa, Fb, Fc, Fd, Fe, mt, Ff, sa, cs int32
	var bc, Fg, Fh, mu, mv, ct, Fi, sb, sc, mw, sd, Fj, mx, Fk, my, mz int32
	var Fl, Fm, gE, gF, mA, gG, Fn, se, Fo, Fp, sf, cu, cv, bd, cw, Fq int32
	var sg, sh, si, sj, Fr, Fs, mB, Ft, sk, Fu, Fv, sl, sm, sn, so, sp int32
	var Fw, Fx, Fy, Fz, FA, FB, gH, FC, FD, FE, sq, FF, u, FG, mC, FH int32
	var FI, FJ, FK, FL, gI, FM, FN, FO, FP, aE, U, sr, ss, FQ, FR, FS int32
	var FT, FU, FV, FW, mD, FX, st, cx, be, FY, FZ, mE, mF, cy, F0, su int32
	var sv, mG, sw, F1, mH, F2, mI, mJ, F3, F4, gJ, gK, mK, gL, F5, sx int32
	var F6, F7, sy, cz, cA, bf, cB, F8, sz, sA, sB, sC, F9, Ga, mL, Gb int32
	var sD, Gc, Gd, sE, sF, sG, sH, sI, Ge, Gf, Gg, Gh, Gi, Gj, gM, Gk int32
	var Gl, Gm, sJ, Gn, v, Go, mM, Gp, Gq, Gr, Gs, Gt, gN, Gu, Gv, Gw int32
	var Gx, aF, V, sK, sL, Gy, Gz, GA, GB, GC, GD, GE, mN, GF, sM, cC int32
	var bg, GG, GH, mO, mP, cD, GI, sN, sO, mQ, sP, GJ, mR, GK, mS, mT int32
	var GL, GM, gO, gP, mU, gQ, GN, sQ, GO, GP, sR, cE, cF, bh, cG, GQ int32
	var sS, sT, sU, sV, GR, GS, mV, GT, sW, GU, GV, sX, sY, sZ, s0, s1 int32
	var GW, GX, GY, GZ, G3, G4, gR, G5, G6, G7, s2, G8, x, G9, Ha, ep int32
	var Hb, s3, Hc, Hd, He, mW, Hf, mX, Hg, Hh, eq, Hi, er, Hj, Hk, Hl int32
	var Hm, Hn, cH, Ho, Hp, Hq, Hr, Hs, Ht, mY, cI, gS, s4, gT, gU, Hu int32
	var Hv, Hw, Hx, Hy, Hz, HA, es, HB, HC, gV, gW, bi, HD, s5, HE, HF int32
	var s6, HG, HH, gX, HI, s7, HJ, HK, mZ, s8, HL, HM, s9, ta, HN, gY int32
	var gZ, g0, HO, HP, HQ, et, HR, m0, HS, HT, g1, HU, HV, HW, g2, HX int32
	var tb, g3, g4, g5, g6, g7, HY, HZ, H0, H1, H2, H3, cJ, H4, H5, H6 int32
	var tc, H7, y, H8, H9, Ia, td, Ib, g8, Ic, Id, eu, Ie, te, If, Ig int32
	var Ih, m1, Ii, m2, Ij, Ik, ev, Il, ew, Im, In, Io, Ip, Iq, cK, Ir int32
	var Is, It, Iu, Iv, Iw, m3, cL, g9, tf, ha, hb, Ix, Iy, Iz, IA, IB int32
	var IC, ID, ex, IE, IF, hc, hd, bj, IG, tg, IH, II, th, IJ, IK, he int32
	var IL, ti, IM, IN, m4, tj, IO, IP, tk, tl, IQ, hf, hg, hh, IR, IS int32
	var IT, ey, IU, m5, IV, IW, hi, IX, IY, IZ, hj, I0, tm, hk, hl, hm int32
	var hn, ho, I1, I2, I3, I4, I5, I6, cM, I7, I8, I9, tn, Ja, hp, Jb int32
	var Jc, Jd, to, tp, B, Je, hq, Jf, Jg, ez, Jh, tq, Ji, Jj, Jk, m6 int32
	var Jl, m7, Jm, Jn, eA, Jo, eB, Jp, Jq, Jr, Js, Jt, cN, Ju, Jv, Jw int32
	var Jx, Jy, Jz, m8, cO, hr, tr, hs, ht, JA, JB, JC, JD, JE, JF, JG int32
	var eC, JH, JI, hu, hv, bk, JJ, ts, JK, JL, tt, JM, JN, hw, JO, tu int32
	var JP, JQ, m9, tv, JR, JS, tw, tx, JT, hx, hy, hz, JU, JV, JW, eD int32
	var JX, na, JY, JZ, hA, J0, J1, J2, hB, J3, ty, hC, hD, hE, hF, hG int32
	var J4, J5, J6, J7, J8, J9, cP, Ka, Kb, Kc, tz, Kd, hH, Ke, Kf, Kg int32
	var tA, tB, eE, Kh, hI, Ki, Kj, eF, Kk, tC, Kl, Km, Kn, nb, Ko, nc int32
	var Kp, Kq, eG, Kr, eH, Ks, Kt, Ku, Kv, Kw, cQ, Kx, Ky, Kz, KA, KB int32
	var KC, nd, cR, hJ, tD, hK, hL, KD, KE, KF, KG, KH, KI, KJ, eI, KK int32
	var KL, hM, hN, bl, KM, tE, KN, KO, tF, KP, KQ, hO, KR, tG, KS, KT int32
	var ne, tH, KU, KV, tI, tJ, KW, hP, hQ, hR, KX, KY, KZ, eJ, K0, nf int32
	var K1, K2, hS, K3, K4, K5, hT, K6, tK, hU, hV, hW, hX, hY, K7, K8 int32
	var K9, La, Lb, Lc, cS, Ld, Le, Lf, tL, Lg, hZ, Lh, Li, Lj, tM, tN int32
	var eK, Lk, h0, Ll, Lm, eL, Ln, tO, Lo, Lp, Lq, ng, Lr, nh, Ls, Lt int32
	var eM, Lu, eN, Lv, Lw, Lx, Ly, Lz, cT, LA, LB, LC, LD, LE, LF, ni int32
	var cU, h1, tP, h2, h3, LG, LH, LI, LJ, LK, LL, LM, eO, LN, LO, h4 int32
	var h5, bm, LP, tQ, LQ, LR, tR, LS, LT, h6, LU, tS, LV, LW, nj, tT int32
	var LX, LY, tU, tV, LZ, h7, h8, h9, L0, L2, L6, eP, L9, nk, Ma, Mb int32
	var ia, Mc, Md, Me, ib, Mf, tW, ic, id, ie, ig, ih, Mg, Mh, Mi, Mj int32
	var Mk, Ml, cV, Mm, Mn, Mo, tX, Mp, ii, Mq, Mr, Ms, tY, tZ, eQ, Mt int32
	var ij, Mu, Mv, eR, Mw, t0, Mx, My, Mz, nl, MA, nm, MB, MC, eS, MD int32
	var eT, ME, MF, MG, MH, MI, cW, MJ, MK, ML, MM, MN, MO, nn, cX, ik int32
	var t1, il, im, MP, MQ, MR, MS, MT, MU, MV, eU, MW, MX, in, io, bn int32
	var MY, t2, MZ, M0, t3, M1, M2, ip, M3, t4, M4, M5, no, t5, M6, M7 int32
	var t6, t7, M8, iq, ir, is, M9, Na, Nb, eV, Nc, np, Nd, Ne, it, Nf int32
	var Ng, Nh, iu, Ni, t8, iv, iw, ix, iy, iz, Nj, Nk, Nl, Nm, Nn, No int32
	var cY, Np, Nq, Nr, t9, Ns, iA, Nt, Nu, Nv, ua, ub, eW, Nw, iB, Nx int32
	var Ny, eX, Nz, uc, NA, NB, NC, nq, ND, nr, NE, NF, eY, NG, eZ, NH int32
	var NI, NJ, NK, NL, e0, NM, NN, NO, NP, NQ, cZ, ns, ud, nt, nu, NR int32
	var NS, NT, NU, NV, NW, NX, c0, NY, NZ, ue, e1, N0, uf, ug, N1, N2 int32
	var c1, N3, N4, e2, N5, uh, N6, N7, ui, N8, nv, N9, e3, Oa, uj, e4 int32
	var uk, Ob, ul, Oc, Od, Oe, um, iC, Of, Og, un, Oh, Oi, iD, Oj, Ok int32
	var Ol, uo, Om, e5, e6, e7, e8, On, Oo, Op, Oq, Or, Os, e9, Ot, Ou int32
	var Ov, up, Ow, iE, Ox, Oy, Oz, uq, nw, c2, OA, OB, fa, OC, ur, OD int32
	var OE, OF, nx, OG, ny, OH, OI, iF, OJ, OK, OL, us, OM, ON, fb, OO int32
	var ut, OP, OQ, OR, nz, OS, nA, OT, OU, c3, iG, bo, OV, OW, OX, c4 int32
	var OY, OZ, c5, O0, uu, O1, uv, O2, O3, O4, O5, nB, O6, ap, uw, iH int32
	var fc, aG, q, au, r, s, O7, O8, c6, O9, ux, Pa, uy, Pb, Pc, aV int32
	var Pd, Pe, Pf, uz, Pg, Ph, iI, iJ, uA, nC, nD, Pi, Pj, Pk, Pl, Pm int32
	var Pn, Po, Pp, fd, Pq, Pr, Ps, Pt, Pu, Pv, Pw, uB, Px, Py, uC, Pz int32
	var PA, PB, PC, PD, PE, uD, PF, PG, PH, PI, PJ, PK, nE, nF, iK, PL int32
	var PM, PN, fe, ff, PO, uE, PP, PQ, PR, nG, PS, iL, PT, av, PU, uF int32
	var PV, PW, aj, PX, PY, aW, uG, PZ, nH, P0, P1, P2, P3, P4, iM, P5 int32
	var P6, P7, P8, aH, W, uH, uI, P9, Qa, Qb, Qc, Qd, Qe, Qf, nI, Qg int32
	var uJ, c7, bp, Qh, Qi, nJ, nK, c8, Qj, uK, uL, nL, uM, Qk, nM, Ql int32
	var nN, nO, Qm, Qn, iN, iO, nP, iP, Qo, uN, Qp, Qq, uO, c9, da, bq int32
	var db, Qr, uP, uQ, uR, uS, Qs, Qt, nQ, Qu, uT, Qv, Qw, uU, uV, uW int32
	var uX, uY, Qx, Qy, Qz, QA, QB, QC, iQ, QD, QE, QF, uZ, QG, aI, QH int32
	var u0, nR, QI, QJ, QK, QL, QM, iR, QN, QO, QP, QQ, aJ, X, u1, u2 int32
	var QR, QS, QT, QU, QV, QW, QX, nS, QY, u3, dc, br, QZ, Q0, nT, nU int32
	var dd, Q1, u4, u5, nV, u6, Q2, nW, Q3, nX, nY, Q4, Q5, iS, iT, nZ int32
	var iU, Q6, u7, Q7, Q8, u8, de, df, bs, dg, Q9, u9, va, vb, vc, Ra int32
	var Rb, n0, Rc, vd, Rd, Re, ve, vf, vg, vh, vi, Rf, Rg, Rh, Ri, Rj int32
	var Rk, iV, Rl, Rm, Rn, vj, Ro, A, Rp, n1, Rq, Rr, Rs, Rt, Ru, iW int32
	var Rv, Rw, Rx, Ry, aK, Y, vk, vl, Rz, RA, RB, RC, RD, RE, RF, n2 int32
	var RG, vm, dh, bt, RH, RI, n3, n4, di, RJ, vn, vo, n5, vp, RK, n6 int32
	var RL, n7, n8, RM, RN, iX, iY, n9, iZ, RO, vq, RP, RQ, vr, dj, dk int32
	var bu, dl, RR, vs, vt, vu, vv, RS, RT, oa, RU, vw, RV, RW, vx, vy int32
	var vz, vA, vB, RX, RY, RZ, R0, R1, R2, i0, R3, R4, R5, vC, R6, ag int32
	var R7, ob, R8, R9, Sa, Sb, Sc, i1, Sd, Se, Sf, Sg, aL, Z, vD, vE int32
	var Sh, Si, Sj, Sk, Sl, Sm, Sn, oc, So, vF, dm, bv, Sp, Sq, od, oe int32
	var dn, Sr, vG, vH, of, vI, Ss, og, St, oh, oi, Su, Sv, i2, i3, oj int32
	var i4, Sw, vJ, Sx, Sy, vK, do, dp, bw, dq, Sz, vL, vM, vN, vO, SA int32
	var SB, ok, SC, vP, SD, SE, vQ, vR, vS, vT, vU, SF, SG, SH, SI, SJ int32
	var SK, i5, SL, SM, SN, vV, SO, K, SP, ol, SQ, SR, SS, ST, SU, i6 int32
	var SV, SW, SX, SY, aM, aa, vW, vX, SZ, S0, S1, S2, S3, S4, S5, om int32
	var S6, vY, dr, bx, S7, S8, on, oo, ds, S9, vZ, v0, op, v1, Ta, oq int32
	var Tb, or, os, Tc, Td, i7, i8, ot, i9, Te, v2, Tf, Tg, v3, dt, du int32
	var by, dv, Th, v4, v5, v6, v7, Ti, Tj, ou, Tk, v8, Tl, Tm, v9, wa int32
	var wb, wc, wd, Tn, To, Tp, Tq, Tr, Ts, ja, Tt, Tu, Tv, we, Tw, C int32
	var Tx, Ty, fg, Tz, wf, TA, TB, TC, ov, TD, ow, TE, TF, fh, TG, fi int32
	var TH, TI, TJ, TK, TL, dw, TM, TN, TO, TP, TQ, TR, ox, dx, jb, wg int32
	var jc, jd, TS, TT, TU, TV, TW, TX, TY, fj, TZ, T0, je, jf, bz, T1 int32
	var wh, T2, T3, wi, T4, T5, jg, T6, wj, T7, T8, oy, wk, T9, Ua, wl int32
	var wm, Ub, jh, ji, jj, Uc, Ud, Ue, fk, Uf, oz, Ug, Uh, jk, Ui, Uj int32
	var Uk, jl, Ul, wn, jm, jn, jo, jp, jq, Um, Un, Uo, Up, Uq, Ur, dy int32
	var Us, Ut, Uu, wo, Uv, dz, Uw, Ux, Uy, wp, Uz, UA, fl, UB, wq, UC int32
	var UD, UE, oA, UF, oB, UG, UH, fm, UI, fn, UJ, UK, UL, UM, UN, dA int32
	var UO, UP, UQ, UR, US, UT, oC, dB, jr, wr, js, jt, UU, UV, UW, UX int32
	var UY, UZ, U0, fo, U1, U2, ju, jv, bA, U3, ws, U4, U5, wt, U6, U7 int32
	var jw, U8, wu, U9, Va, oD, wv, Vb, Vc, ww, wx, Vd, jx, jy, jz, Ve int32
	var Vf, Vg, fp, Vh, oE, Vi, Vj, jA, Vk, Vl, Vm, jB, Vn, wy, jC, jD int32
	var jE, jF, jG, Vo, Vp, Vq, Vr, Vs, Vt, dC, Vu, Vv, Vw, wz, Vx, H int32
	var Vy, Vz, VA, wA, VB, jH, VC, VD, fq, VE, wB, VF, VG, VH, oF, VI int32
	var oG, VJ, VK, fr, VL, fs, VM, VN, VO, VP, VQ, dD, VR, VS, VT, VU int32
	var VV, VW, oH, dE, jI, wC, jJ, jK, VX, VY, VZ, V0, V1, V2, V3, ft int32
	var V4, V5, jL, jM, bB, V6, wD, V7, V8, wE, V9, Wa, jN, Wb, wF, Wc int32
	var Wd, oI, wG, We, Wf, wH, wI, Wg, jO, jP, jQ, Wh, Wi, Wj, fu, Wk int32
	var oJ, Wl, Wm, jR, Wn, Wo, Wp, jS, Wq, wJ, jT, jU, jV, jW, jX, Wr int32
	var Ws, Wt, Wu, Wv, Ww, dF, Wx, Wy, Wz, wK, WA, jY, WB, WC, WD, wL int32
	var wM, aN, WE, jZ, WF, WG, fv, WH, wN, WI, WJ, WK, oK, WL, oL, WM int32
	var WN, fw, WO, fx, WP, WQ, WR, WS, WT, fy, WU, WV, WW, WX, WY, dG int32
	var oM, wO, oN, oO, WZ, W0, W1, W2, W3, W4, W5, dH, W6, W7, wP, fz int32
	var W8, wQ, wR, W9, Xa, dI, Xb, Xc, fA, Xd, wS, Xe, Xf, wT, Xg, oP int32
	var Xh, fB, Xi, wU, fC, wV, Xj, wW, Xk, Xl, Xm, wX, j0, Xn, Xo, wY int32
	var Xp, Xq, j1, Xr, Xs, Xt, wZ, Xu, fD, fE, fF, fG, Xv, Xw, Xx, Xy int32
	var Xz, XA, fH, XB, XC, XD, w0, XE, j2, XF, XG, XH, w1, oQ, dJ, XI int32
	var XJ, fI, XK, w2, XL, XM, XN, oR, XO, oS, XP, XQ, j3, XR, XS, XT int32
	var w3, XU, XV, fJ, XW, w4, XX, XY, XZ, oT, X0, oU, X1, X2, dK, j4 int32
	var bC, X3, X4, X5, dL, X6, X7, dM, X8, w5, X9, w6, Ya, Yb, Yc, Yd int32
	var oV, Ye, aX, w7, j5, fK, aq, z, Yf, Yg, dN, Yh, w8, Yi, w9, Yj int32
	var Yk, aY, Yl, Ym, Yn, xa, Yo, Yp, j6, j7, xb, oW, oX, Yq, Yr, Ys int32
	var Yt, Yu, Yv, Yw, Yx, fL, Yy, Yz, YA, YB, YC, YD, YE, xc, YF, YG int32
	var xd, YH, YI, YJ, YK, YL, YM, xe, YN, YO, YP, YQ, YR, YS, oY, oZ int32
	var aO, YT, YU, YV, fM, aZ, YW, xf, YX, YY, YZ, o0, Y0, j8, Y1, Y2 int32
	var xg, Y3, Y4, ak, Y5, xh, o1, Y6, o2, Y7, Y8, Y9, Za, Zb, j9, Zc int32
	var Zd, Ze, Zf, aP, ab, xi, xj, Zg, Zh, Zi, Zj, Zk, Zl, Zm, o3, Zn int32
	var xk, dO, bD, Zo, Zp, o4, o5, dP, Zq, xl, xm, o6, xn, Zr, o7, Zs int32
	var o8, o9, Zt, Zu, ka, kb, pa, kc, Zv, xo, Zw, Zx, xp, dQ, dR, bE int32
	var dS, Zy, xq, xr, xs, xt, Zz, ZA, pb, ZB, xu, ZC, ZD, xv, xw, xx int32
	var xy, xz, ZE, ZF, ZG, ZH, ZI, ZJ, kd, ZK, ZL, ZM, xA, ZN, aw, ZO int32
	var xB, pc, ZP, ZQ, ZR, ZS, ZT, ke, ZU, ZV, ZW, ZX, aQ, ac, xC, xD int32
	var ZY, ZZ, Z0, Z1, Z2, Z3, Z4, pd, Z5, xE, dT, bF, Z6, Z7, pe, pf int32
	var dU, Z8, xF, xG, pg, xH, Z9, ph, aaa, pi, pj, aab, aac, kf, kg, pk int32
	var kh, aad, xI, aae, aaf, xJ, dV, dW, bG, dX, aag, xK, xL, xM, xN, aah int32
	var aai, pl, aaj, xO, aak, aal, xP, xQ, xR, xS, xT, aam, aan, aao, aap, aaq int32
	var aar, ki, aas, aat, aau, xU, aav, ar, aaw, pm, aax, aay, aaz, aaA, aaB, kj int32
	var aaC, aaD, aaE, aaF, aR, ad, xV, xW, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, pn int32
	var aaN, xX, dY, bH, aaO, aaP, po, pp, dZ, aaQ, xY, xZ, pq, x0, aaR, pr int32
	var aaS, ps, pt, aaT, aaU, kk, kl, pu, km, aaV, x1, aaW, aaX, x2, d0, d1 int32
	var bI, d2, aaY, x3, x4, x5, x6, aaZ, aa0, pv, aa1, x7, aa2, aa3, x8, x9 int32
	var ya, yb, yc, aa4, aa5, aa6, aa7, aa8, aa9, kn, aba, abb, abc, yd, abd, I int32
	var abe, pw, abf, abg, abh, abi, abj, ko, abk, abl, abm, abn, aS, ae, ye, yf int32
	var abo, abp, abq, abr, abs, abt, abu, px, abv, yg, d3, bJ, abw, abx, py, pz int32
	var d4, aby, yh, yi, pA, yj, abz, pB, abA, pC, pD, abB, abC, kp, kq, pE int32
	var kr, abD, yk, abE, abF, yl, d5, d6, bK, d7, abG, ym, yn, yo, yp, abH int32
	var abI, pF, abJ, yq, abK, abL, yr, ys, yt, yu, yv, abM, abN, abO, abP, abQ int32
	var abR, ks, abS, abT, abU, yw, abV, E, abW, kt, abX, abY, fN, abZ, yx, ab0 int32
	var ab1, ab2, pG, ab3, pH, ab4, ab5, fO, ab6, fP, ab7, ab8, ab9, aca, acb, d8 int32
	var acc, acd, ace, acf, acg, ach, pI, d9, ku, yy, kv, kw, aci, acj, ack, acl int32
	var acm, acn, aco, fQ, acp, acq, kx, ky, bL, acr, yz, acs, act, yA, acu, acv int32
	var kz, acw, yB, acx, acy, pJ, yC, acz, acA, yD, yE, acB, kA, kB, kC, acC int32
	var acD, acE, fR, acF, pK, acG, acH, kD, acI, acJ, acK, kE, acL, yF, kF, kG int32
	var kH, kI, kJ, acM, acN, acO, acP, acQ, acR, ea, acS, acT, acU, yG, acV, kK int32
	var acW, acX, acY, yH, yI, ah, acZ, kL, ac0, ac1, fS, ac2, yJ, ac3, ac4, ac5 int32
	var pL, ac6, pM, ac7, ac8, fT, ac9, fU, ada, adb, adc, add, ade, eb, adf, adg int32
	var adh, adi, adj, adk, pN, ec, kM, yK, kN, kO, adl, adm, adn, ado, adp, adq int32
	var adr, fV, ads, adt, kP, kQ, bM, adu, yL, adv, adw, yM, adx, ady, kR, adz int32
	var yN, adA, adB, pO, yO, adC, adD, yP, yQ, adE, kS, kT, kU, adF, adG, adH int32
	var fW, adI, pP, adJ, adK, kV, adL, adM, adN, kW, adO, yR, kX, kY, kZ, k0 int32
	var k1, adP, adQ, adR, adS, adT, adU, ed, adV, adW, adX, yS, adY, k2, adZ, ad0 int32
	var ad1, yT, yU, fX, ad2, k3, ad3, ad4, fY, ad5, yV, ad6, ad7, ad8, pQ, ad9 int32
	var pR, aea, aeb, fZ, aec, f0, aed, aee, aef, aeg, aeh, ee, aei, aej, aek, ael int32
	var aem, aen, pS, ef, k4, yW, k5, k6, aeo, aep, aeq, aer, aes, aet, aeu, f1 int32
	var aev, aew, k7, k8, bN, aex, yX, aey, aez, yY, aeA, aeB, k9, aeC, yZ, aeD int32
	var aeE, pT, y0, aeF, aeG, y1, y2, aeH, la, lb, lc, aeI, aeJ, aeK, f2, aeL int32
	var pU, aeM, aeN, ld, aeO, aeP, aeQ, le, aeR, y3, lf, lg, lh, li, lj, aeS int32
	var aeT, aeU, aeV, aeW, aeX, eg, aeY, aeZ, ae0, y4, ae1, lk, ae2, ae3, ae4, y5 int32
	var pV, eh, ae5, ae6, f3, ae7, y6, ae8, ae9, afa, pW, afb, pX, afc, afd, ll int32
	var afe, aff, afg, y7, afh, afi, f4, afj, y8, afk, afl, afm, pY, afn, pZ, afo int32
	var afp, ei, bO, ej, afq, afr, afs, f5, aft, afu, afv, y9, za, afw, zb, afx int32
	var afy, afz, afA, bP, bQ, bR, bS, bT, bU, bV, bW, bX, afB, lm, afC, afD int32
	var afE, afF, afG, ln, afH, afI, afJ, afK, p0, zc, zd, ze, afL, afM, afN, afO int32
	var afP, afQ, afR, zf, afS, afT, p1, f6, afU, bY, afV, afW, afX, afY, afZ, af0 int32
	var zg, af1, af2, p2, af3, zh, af4, p3, af5, lo, p4, p5, p6, af6, zi, zj int32
	var af7, af8, af9, aga, agb, agc, agd, age, lp, agf, agg, agh, agi, agj, e, f int32
	var g, h, i, j, k, l, n, o, p, agk, agl, agm, agn, ago, agp, as int32
	var agq, agr, ags int32
	_, _, _, _ = AI, Ph, Yp, afz
	al = 0
	zk = m.G1
	if zk == 2 {
		goto a3
	}
	an = l0
	p7 = al
	ek = al
	bZ = al
	ai = al
	lq = al
	J = al
	p8 = al
	af = al
	at = al
	L = al
	p9 = al
a4:
	zB = m.G1
	if zB == 2 {
		goto a5
	}
	d = al
a6:
	zI = m.G1
	if zI == 0 {
		goto a7
	}
	lu = p7
	F = p8
	lv = p9
a8:
	z2 = m.G1
	qk = 0
	if base.B2i32(z2 == qk)|base.B2i32(d == qk) != 0 {
		goto a9
	}
	c = lq
ba:
	Ay = m.G1
	if Ay == 0 {
		goto bb
	}
	b2 = lu
bc:
	AA = m.G1
	if b2 != 0 {
		goto bd
	}
	qr = 1
be:
	if qr == 0 {
		lA = b2
		lB = ek
		gb = bZ
		goto O
	}
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(d == 1) != 0 {
		goto bf
	}
	aU = ek
bg:
	AE = m.G1
	if base.B2i32(AE == 0)|base.B2i32(d == 2) != 0 {
		goto bh
	}
	qs = b2
bi:
	AH = m.G1
	if AH == 0 {
		goto bj
	}
	ly = qs
	lz = bZ
bk:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(d == 3) != 0 {
		goto bl
	}
bm:
	lA = ly
	lB = aU
	gb = lz
O:
	Bc = m.G1
	if Bc == 0 {
		goto bn
	}
	en = lA
	eo = lB
bo:
	Bf = m.G1
	if en != 0 {
		goto bp
	}
	qx = 1
bq:
	if qx != 0 {
		goto br
	}
	gc = en
bs:
	Bk = m.G1
	if Bk == 0 {
		goto bt
	}
	ax = gb
bu:
	Bl = m.G1
	if base.B2i32(Bl == 0)|base.B2i32(d == 5) != 0 {
		goto bv
	}
	D = gc
bw:
	Bo = m.G1
	Bp = m.G1
	if Bp != 0 {
		goto bx
	}
	a1 = base.B2i32(D == 2)
by:
	if a1 != 0 {
		goto bz
	}
	qz = 1
bA:
	if qz != 0 {
		goto bB
	}
	ap = an
	uw = D
	iH = a1
	fc = ax
	aG = ai
	q = J
	au = af
	r = at
	s = L
bC:
	O7 = m.G1
	if O7 == 0 {
		goto bD
	}
	c6 = uw
bE:
	O9 = m.G1
	if c6 != 0 {
		goto bF
	}
	ux = 1
bG:
	if ux == 0 {
		nE = c6
		nF = iH
		iK = fc
		goto P
	}
	Pa = m.G1
	if base.B2i32(Pa == 0)|base.B2i32(d == 41) != 0 {
		goto bH
	}
	aV = iH
bI:
	Pd = m.G1
	if base.B2i32(Pd == 0)|base.B2i32(d == 42) != 0 {
		goto bJ
	}
	uz = c6
bK:
	Pg = m.G1
	if Pg == 0 {
		goto bL
	}
	nC = uz
	nD = fc
bM:
	Pi = m.G1
	if base.B2i32(Pi == 0)|base.B2i32(d == 43) != 0 {
		goto bN
	}
bO:
	nE = nC
	nF = aV
	iK = nD
P:
	PL = m.G1
	if PL == 0 {
		goto bP
	}
	fe = nE
	ff = nF
bQ:
	PO = m.G1
	if fe != 0 {
		goto bR
	}
	uE = 1
bS:
	if uE != 0 {
		goto bT
	}
	iL = fe
bU:
	PT = m.G1
	if PT == 0 {
		goto bV
	}
	av = iK
bW:
	PU = m.G1
	if base.B2i32(PU == 0)|base.B2i32(d == 45) != 0 {
		goto bX
	}
	aj = iL
bY:
	PX = m.G1
	PY = m.G1
	if PY != 0 {
		goto bZ
	}
	aW = base.B2i32(aj == 2)
b0:
	if aW != 0 {
		goto b1
	}
	uG = 1
b2:
	if uG != 0 {
		goto b3
	}
	aX = ap
	w7 = aj
	j5 = aW
	fK = av
	aq = aG
	z = au
b4:
	Yf = m.G1
	if Yf == 0 {
		goto b5
	}
	dN = w7
b6:
	Yh = m.G1
	if dN != 0 {
		goto b7
	}
	w8 = 1
b8:
	if w8 == 0 {
		oY = dN
		oZ = j5
		aO = fK
		goto Q
	}
	Yi = m.G1
	if base.B2i32(Yi == 0)|base.B2i32(d == 69) != 0 {
		goto b9
	}
	aY = j5
ca:
	Yl = m.G1
	if base.B2i32(Yl == 0)|base.B2i32(d == 70) != 0 {
		goto cb
	}
	xa = dN
cc:
	Yo = m.G1
	if Yo == 0 {
		goto cd
	}
	oW = xa
	oX = fK
ce:
	Yq = m.G1
	if base.B2i32(Yq == 0)|base.B2i32(d == 71) != 0 {
		goto cf
	}
cg:
	oY = oW
	oZ = aY
	aO = oX
Q:
	YT = m.G1
	if YT == 0 {
		goto ch
	}
	fM = oY
	aZ = oZ
ci:
	YW = m.G1
	if fM != 0 {
		goto cj
	}
	xf = 1
ck:
	if xf != 0 {
		goto cl
	}
	j8 = fM
cm:
	Y1 = m.G1
	if Y1 == 0 {
		goto cn
	}
co:
	Y2 = m.G1
	if base.B2i32(Y2 == 0)|base.B2i32(d == 73) != 0 {
		goto cp
	}
	ak = j8
cq:
	Y5 = m.G1
	if Y5 == 0 {
		goto cr
	}
	o1 = aX
cs:
	Y6 = m.G1
	if base.B2i32(Y6 == 0)|base.B2i32(d == 74) != 0 {
		goto ct
	}
	aw = o1
cu:
	ZO = m.G1
	if base.B2i32(ZO == 0)|base.B2i32(d == 75) != 0 {
		goto cv
	}
	ar = aZ
cw:
	aaw = m.G1
	if base.B2i32(aaw == 0)|base.B2i32(d == 76) != 0 {
		goto cx
	}
	I = aO
cy:
	abe = m.G1
	if base.B2i32(abe == 0)|base.B2i32(d == 77) != 0 {
		goto cz
	}
	E = ak
cA:
	abW = m.G1
	if abW != 0 {
		goto cB
	}
	kt = base.B2i32(aw == 2)
cC:
	abX = m.G1
	if abX == 0 {
		goto cD
	}
	fN = kt
cE:
	abZ = m.G1
	if fN != 0 {
		goto cF
	}
	yx = 1
cG:
	if yx != 0 {
		goto cH
	}
	pH = fN
cI:
	ab4 = m.G1
	if ab4 == 0 {
		goto cJ
	}
	fO = pH
cK:
	ab6 = m.G1
	if base.B2i32(ab6 == 0)|base.B2i32(d == 79) != 0 {
		goto cL
	}
	kK = aw
cM:
	acW = m.G1
	if base.B2i32(acW == 0)|base.B2i32(d == 80) != 0 {
		goto cN
	}
	yH = kK
cO:
	yI = yH
	ah = fO
cP:
	acZ = m.G1
	if acZ != 0 {
		goto cQ
	}
	kL = base.B2i32(ar == 2)
cR:
	ac0 = m.G1
	if ac0 == 0 {
		goto cS
	}
	fS = kL
cT:
	ac2 = m.G1
	if fS != 0 {
		goto cU
	}
	yJ = 1
cV:
	if yJ != 0 {
		goto cW
	}
	pM = fS
cX:
	ac7 = m.G1
	if ac7 == 0 {
		goto cY
	}
	fT = pM
cZ:
	ac9 = m.G1
	if base.B2i32(ac9 == 0)|base.B2i32(d == 82) != 0 {
		goto c0
	}
	k2 = ar
c1:
	adZ = m.G1
	if base.B2i32(adZ == 0)|base.B2i32(d == 83) != 0 {
		goto c2
	}
	yT = fT
c3:
	yU = yT
	fX = k2
c4:
	ad2 = m.G1
	if ad2 != 0 {
		goto c5
	}
	k3 = base.B2i32(I == 2)
c6:
	ad3 = m.G1
	if ad3 == 0 {
		goto c7
	}
	fY = k3
c8:
	ad5 = m.G1
	if fY != 0 {
		goto c9
	}
	yV = 1
da:
	if yV != 0 {
		goto db
	}
	pR = fY
dc:
	aea = m.G1
	if aea == 0 {
		goto dd
	}
	fZ = pR
de:
	aec = m.G1
	if base.B2i32(aec == 0)|base.B2i32(d == 85) != 0 {
		goto df
	}
	lk = fX
dg:
	ae2 = m.G1
	if base.B2i32(ae2 == 0)|base.B2i32(d == 86) != 0 {
		goto dh
	}
	y5 = fZ
di:
	pV = y5
	eh = lk
dj:
	ae5 = m.G1
	if ae5 == 0 {
		goto dk
	}
	f3 = pV
dl:
	ae7 = m.G1
	if f3 != 0 {
		goto dm
	}
	y6 = 1
dn:
	if y6 != 0 {
		goto do
	}
	pX = f3
dp:
	afc = m.G1
	if afc == 0 {
		goto dq
	}
	ll = pX
dr:
	afe = m.G1
	if base.B2i32(afe == 0)|base.B2i32(d == 88) != 0 {
		goto ds
	}
	y7 = ll
dt:
	afh = m.G1
	if afh == 0 {
		goto du
	}
	f4 = y7
dv:
	afj = m.G1
	if f4 != 0 {
		goto dw
	}
	y8 = 1
dx:
	if y8 != 0 {
		goto dy
	}
	pZ = f4
dz:
	afo = m.G1
	if afo == 0 {
		goto dA
	}
	ei = pZ
	bO = eh
	ej = I
dB:
	afq = m.G1
	if base.B2i32(afq == 0)|base.B2i32(d == 90) != 0 {
		goto dC
	}
	f5 = E
dD:
	aft = m.G1
	afu = m.G1
	if afu != 0 {
		goto dE
	}
	afv = *(*int32)(unsafe.Add(a, uint32(F)+44))
	y9 = base.B2i32(afv == 0)
dF:
	if y9 != 0 {
		goto dG
	}
	za = 1
dH:
	if za != 0 {
		goto dI
	}
dJ:
	afy = m.G1
	if base.B2i32(afy == 0)|base.B2i32(d == 92) != 0 {
		goto dK
	}
dL:
	bP = ei
	bQ = f5
	bR = bO
	bS = ej
	bT = ah
	bU = q
	bV = z
	bW = r
	bX = s
b:
	afB = m.G1
	if base.B2i32(afB == 0)|base.B2i32(d == 93) != 0 {
		goto dM
	}
dN:
	agj = m.G1
	if agj == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn - 48
	zo = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(zo)))
	zp = *(*int32)(unsafe.Add(a, uint32(am)))
	zq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(am)+12))
	zs = *(*int32)(unsafe.Add(a, uint32(am)+16))
	zt = *(*int32)(unsafe.Add(a, uint32(am)+20))
	zu = *(*int32)(unsafe.Add(a, uint32(am)+24))
	zv = *(*int32)(unsafe.Add(a, uint32(am)+28))
	zw = *(*int32)(unsafe.Add(a, uint32(am)+32))
	zx = *(*int32)(unsafe.Add(a, uint32(am)+36))
	zy = *(*int32)(unsafe.Add(a, uint32(am)+40))
	zz = *(*int32)(unsafe.Add(a, uint32(am)+44))
	zA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = zp
	p7 = zA
	ek = zq
	bZ = zr
	ai = zt
	lq = zs
	J = zu
	p8 = zv
	af = zw
	at = zx
	L = zy
	p9 = zz
	goto a4
a:
	agk = m.G2
	agl = *(*int32)(unsafe.Add(a, uint32(agk)))
	*(*int32)(unsafe.Add(a, uint32(agl))) = p
	agm = m.G2
	agn = m.G2
	ago = *(*int32)(unsafe.Add(a, uint32(agn)))
	*(*int32)(unsafe.Add(a, uint32(agm))) = ago + 4
	agp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(agp)))
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+44)) = lv
	agq = m.G2
	agr = m.G2
	ags = *(*int32)(unsafe.Add(a, uint32(agr)))
	*(*int32)(unsafe.Add(a, uint32(agq))) = ags + 48
	m.StepsLeft = b
	return 0
a5:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 4
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	d = zH
	goto a6
a7:
	qa = m.G0
	qb = qa - 48
	m.G0 = qb
	zJ = m.G0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(zJ-16)+12)) = b0
	zK = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	a0 = zK
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if zL != 0 {
		goto dQ
	}
dR:
	zN = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	if zO&2147418113 == 1717960705 {
		goto dS
	}
	qc = a0 + 28
	zP = *(*int32)(unsafe.Add(a, uint32(b0)))
	zQ = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if uint32(qc) < uint32(zP+zQ<<2) {
		a0 = qc
		goto dP
	}
K:
	qg = b0 + 68
dT:
	qh = 2
	lt = *(*int32)(unsafe.Add(a, uint32(qg)))
	if lt == 0 {
		aT = qh
		goto R
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(lt)))
	if zZ&126976 != 8192 {
		aT = qh
		goto R
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(lt+12)))
	aT = z0
R:
	if aT == 0 {
		goto L
	}
	if aT&3 != 0 {
		goto L
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	el = z1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = el | 4096
	if qi == el {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if el == f7 {
		goto dV
	}
	qj = f7
dW:
	*(*int32)(unsafe.Add(a, uint32(aT))) = qj
	if el != f7 {
		el = f7
		goto dU
	}
L:
	lu = qa
	F = qb
	lv = aT
	goto a8
S:
	qg = b1 - 8
	goto dT
M:
	zV = *(*int32)(unsafe.Add(a, uint32(b0 - -64)))
	if zV == b1 {
		goto K
	}
	zW = *(*int32)(unsafe.Add(a, uint32(b1)))
	qf = 5
	if zW&qf != qf {
		goto S
	}
	zX = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(zX)+1)))
	if zY&1 == 0 {
		goto S
	}
	goto K
dS:
	zU = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	qe = *(*int32)(unsafe.Add(a, uint32(zU+4)))
	if qe == 0 {
		goto K
	}
	b1 = qe
	goto M
dX:
	lr = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	if zR&2 != 0 {
		b1 = lr
		goto M
	}
	qd = lr
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zS = *(*int32)(unsafe.Add(a, uint32(qd-4)))
	ls = zS & -4
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	if zT&2 == 0 {
		qd = ls
		goto dY
	}
	b1 = ls
	goto M
dQ:
	zM = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if zM != 0 {
		goto dX
	}
	goto dR
dV:
	qj = qi
	goto dW
a9:
	ql = 0
	z3 = m.G1
	if z3 == 2 {
		goto dZ
	}
	qm = ql
d0:
	Aa = m.G1
	if Aa == 2 {
		goto d1
	}
	qn = ql
d2:
	Ah = m.G1
	if Ah == 0 {
		goto d3
	}
	f8 = qm
d4:
	Aj = m.G1
	qo = 0
	if base.B2i32(Aj == qo)|base.B2i32(qn == qo) != 0 {
		goto d5
	}
	lw = f8
d6:
	Am = m.G1
	if Am == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Ax = m.G1
	if Ax == 1 {
		e = an
		f = lu
		g = ek
		h = bZ
		i = ai
		j = lq
		k = J
		l = af
		n = at
		o = L
		p = 0
		goto a
	}
	c = qq
	goto ba
dZ:
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 - 4
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	qm = z9
	goto d0
d8:
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = 0
	Ap = m.G2
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	qp = 4
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Ar + qp
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(At))) = f8
	Au = m.G2
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = Aw + qp
	qq = 0
	goto T
d1:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 4
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	qn = Ag
	goto d2
d3:
	Ai = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = Ai
	goto d4
d5:
	m.StepsLeft = b - 1
	Ak = Fn4462(m, f8, 8, 40)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		goto d8
	}
	lw = Ak
	goto d6
d7:
	*(*int64)(unsafe.Add(a, uint32(lw+12))) = 2
	qq = lw
	goto T
bb:
	Az = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = base.B2i32(Az != 2)
	goto bc
bd:
	qr = AA
	goto be
bf:
	lx = 1
	m.StepsLeft = b - 1
	AC = Fn6972(m, 17210208, 107, lx)
	a = m.M
	b = m.StepsLeft
	AD = m.G1
	if AD == lx {
		e = an
		f = b2
		g = ek
		h = bZ
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = lx
		goto a
	}
	aU = AC
	goto bg
bh:
	m.StepsLeft = b - 1
	AF = Fn6076(m, aU)
	a = m.M
	b = m.StepsLeft
	AG = m.G1
	if AG == 1 {
		e = an
		f = b2
		g = aU
		h = bZ
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 2
		goto a
	}
	qs = AF
	goto bi
bj:
	AI = 18683064
	f9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if f9 == 2 {
		goto d9
	}
	ga = f9
ea:
	*(*int32)(unsafe.Add(a, _consts[2])) = ga
	qt = base.B2i32(f9 != 2)
	if f9 != 2 {
		lA = qt
		lB = aU
		gb = ga
		goto O
	}
	ly = qt
	lz = ga
	goto bk
d9:
	ga = aU
	goto ea
bl:
	AK = m.G1
	if AK == 2 {
		goto eb
	}
	em = aU
ec:
	AR = m.G1
	if AR == 2 {
		goto ed
	}
	qu = 0
ee:
	AY = m.G1
	if AY == 0 {
		goto ef
	}
eg:
	AZ = m.G1
	qv = 0
	if base.B2i32(AZ == qv)|base.B2i32(qu == qv) != 0 {
		goto eh
	}
v:
	Bb = m.G1
	if Bb == 1 {
		e = an
		f = ly
		g = aU
		h = lz
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 3
		goto a
	}
	goto bm
eb:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 4
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	em = AQ
	goto ec
ei:
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = 0
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	qw = 4
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 + qw
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = em
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba + qw
	goto v
ed:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 4
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	qu = AX
	goto ee
ef:
	if em == 0 {
		goto v
	}
	if em&3 != 0 {
		goto v
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn8805(m, em)
	a = m.M
	b = m.StepsLeft
	A0 = m.G1
	if A0 == 1 {
		goto ei
	}
	goto v
bn:
	Bd = *(*int32)(unsafe.Add(a, _consts[2]))
	Be = *(*int32)(unsafe.Add(a, _consts[3]))
	en = Be
	eo = Bd
	goto bo
bp:
	qx = Bf
	goto bq
br:
	Bg = m.G1
	if base.B2i32(Bg == 0)|base.B2i32(d == 4) != 0 {
		goto ej
	}
	lC = en
ek:
	Bj = m.G1
	if Bj == 0 {
		goto el
	}
em:
	gc = lC
	goto bs
ej:
	m.StepsLeft = b - 1
	Bh = Fn7938(m, 16857853, 5)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		e = an
		f = en
		g = eo
		h = gb
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 4
		goto a
	}
	lC = Bh
	goto ek
el:
	*(*int32)(unsafe.Add(a, _consts[3])) = lC
	goto em
bt:
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = an
	ax = F + 32
	goto bu
bv:
	qy = 1
	m.StepsLeft = b - 1
	Bm = Fn8624(m, eo, gc, qy, ax)
	a = m.M
	b = m.StepsLeft
	Bn = m.G1
	if Bn == qy {
		e = an
		f = gc
		g = eo
		h = ax
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 5
		goto a
	}
	D = Bm
	goto bw
bx:
	a1 = eo
	goto by
bz:
	qz = Bo
	goto bA
bB:
	Bq = m.G1
	if base.B2i32(Bq == 0)|base.B2i32(d == 6) != 0 {
		goto en
	}
	ao = at
eo:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(d == 7) != 0 {
		goto ep
	}
	P = an
eq:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(d == 8) != 0 {
		goto er
	}
	G = a1
es:
	Dy = m.G1
	if base.B2i32(Dy == 0)|base.B2i32(d == 9) != 0 {
		goto et
	}
	w = ax
eu:
	Eg = m.G1
	if base.B2i32(Eg == 0)|base.B2i32(d == 10) != 0 {
		goto ev
	}
	t = ai
ew:
	EY = m.G1
	if base.B2i32(EY == 0)|base.B2i32(d == 11) != 0 {
		goto ex
	}
	u = af
ey:
	FG = m.G1
	if base.B2i32(FG == 0)|base.B2i32(d == 12) != 0 {
		goto ez
	}
	v = L
eA:
	Go = m.G1
	if base.B2i32(Go == 0)|base.B2i32(d == 13) != 0 {
		goto eB
	}
	x = D
eC:
	G9 = m.G1
	if G9 == 0 {
		goto eD
	}
	ep = J
eE:
	Hb = m.G1
	if ep != 0 {
		goto eF
	}
	s3 = 1
eG:
	if s3 != 0 {
		goto eH
	}
	mX = ep
eI:
	Hg = m.G1
	if Hg == 0 {
		goto eJ
	}
	eq = mX
eK:
	Hi = m.G1
	if base.B2i32(Hi == 0)|base.B2i32(d == 15) != 0 {
		goto eL
	}
	y = ao
eM:
	H8 = m.G1
	if base.B2i32(H8 == 0)|base.B2i32(d == 16) != 0 {
		goto eN
	}
	td = eq
eO:
	Ib = m.G1
	if Ib != 0 {
		goto eP
	}
	g8 = base.B2i32(P == 2)
eQ:
	Ic = m.G1
	if Ic == 0 {
		goto eR
	}
	eu = g8
eS:
	Ie = m.G1
	if eu != 0 {
		goto eT
	}
	te = 1
eU:
	if te != 0 {
		goto eV
	}
	m2 = eu
eW:
	Ij = m.G1
	if Ij == 0 {
		goto eX
	}
	ev = m2
eY:
	Il = m.G1
	if base.B2i32(Il == 0)|base.B2i32(d == 18) != 0 {
		goto eZ
	}
	hp = P
e0:
	Jb = m.G1
	if base.B2i32(Jb == 0)|base.B2i32(d == 19) != 0 {
		goto e1
	}
	to = hp
e2:
	tp = to
	B = ev
e3:
	Je = m.G1
	if Je != 0 {
		goto e4
	}
	hq = base.B2i32(G == 2)
e5:
	Jf = m.G1
	if Jf == 0 {
		goto e6
	}
	ez = hq
e7:
	Jh = m.G1
	if ez != 0 {
		goto e8
	}
	tq = 1
e9:
	if tq != 0 {
		goto fa
	}
	m7 = ez
fb:
	Jm = m.G1
	if Jm == 0 {
		goto fc
	}
	eA = m7
fd:
	Jo = m.G1
	if base.B2i32(Jo == 0)|base.B2i32(d == 21) != 0 {
		goto fe
	}
	hH = G
ff:
	Ke = m.G1
	if base.B2i32(Ke == 0)|base.B2i32(d == 22) != 0 {
		goto fg
	}
	tA = eA
fh:
	tB = tA
	eE = hH
fi:
	Kh = m.G1
	if Kh != 0 {
		goto fj
	}
	hI = base.B2i32(w == 2)
fk:
	Ki = m.G1
	if Ki == 0 {
		goto fl
	}
	eF = hI
fm:
	Kk = m.G1
	if eF != 0 {
		goto fn
	}
	tC = 1
fo:
	if tC != 0 {
		goto fp
	}
	nc = eF
fq:
	Kp = m.G1
	if Kp == 0 {
		goto fr
	}
	eG = nc
fs:
	Kr = m.G1
	if base.B2i32(Kr == 0)|base.B2i32(d == 24) != 0 {
		goto ft
	}
	hZ = eE
fu:
	Lh = m.G1
	if base.B2i32(Lh == 0)|base.B2i32(d == 25) != 0 {
		goto fv
	}
	tM = eG
fw:
	tN = tM
	eK = hZ
fx:
	Lk = m.G1
	if Lk != 0 {
		goto fy
	}
	h0 = base.B2i32(t == 2)
fz:
	Ll = m.G1
	if Ll == 0 {
		goto fA
	}
	eL = h0
fB:
	Ln = m.G1
	if eL != 0 {
		goto fC
	}
	tO = 1
fD:
	if tO != 0 {
		goto fE
	}
	nh = eL
fF:
	Ls = m.G1
	if Ls == 0 {
		goto fG
	}
	eM = nh
fH:
	Lu = m.G1
	if base.B2i32(Lu == 0)|base.B2i32(d == 27) != 0 {
		goto fI
	}
	ii = eK
fJ:
	Mq = m.G1
	if base.B2i32(Mq == 0)|base.B2i32(d == 28) != 0 {
		goto fK
	}
	tY = eM
fL:
	tZ = tY
	eQ = ii
fM:
	Mt = m.G1
	if Mt != 0 {
		goto fN
	}
	ij = base.B2i32(u == 2)
fO:
	Mu = m.G1
	if Mu == 0 {
		goto fP
	}
	eR = ij
fQ:
	Mw = m.G1
	if eR != 0 {
		goto fR
	}
	t0 = 1
fS:
	if t0 != 0 {
		goto fT
	}
	nm = eR
fU:
	MB = m.G1
	if MB == 0 {
		goto fV
	}
	eS = nm
fW:
	MD = m.G1
	if base.B2i32(MD == 0)|base.B2i32(d == 30) != 0 {
		goto fX
	}
	iA = eQ
fY:
	Nt = m.G1
	if base.B2i32(Nt == 0)|base.B2i32(d == 31) != 0 {
		goto fZ
	}
	ua = eS
f0:
	ub = ua
	eW = iA
f1:
	Nw = m.G1
	if Nw != 0 {
		goto f2
	}
	iB = base.B2i32(v == 2)
f3:
	Nx = m.G1
	if Nx == 0 {
		goto f4
	}
	eX = iB
f5:
	Nz = m.G1
	if eX != 0 {
		goto f6
	}
	uc = 1
f7:
	if uc != 0 {
		goto f8
	}
	nr = eX
f9:
	NE = m.G1
	if NE == 0 {
		goto ga
	}
	eY = nr
gb:
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(d == 33) != 0 {
		goto gc
	}
	iE = eW
gd:
	Ox = m.G1
	if base.B2i32(Ox == 0)|base.B2i32(d == 34) != 0 {
		goto ge
	}
	uq = eY
gf:
	nw = uq
	c2 = iE
gg:
	OA = m.G1
	if OA == 0 {
		goto gh
	}
	fa = nw
gi:
	OC = m.G1
	if fa != 0 {
		goto gj
	}
	ur = 1
gk:
	if ur != 0 {
		goto gl
	}
	ny = fa
gm:
	OH = m.G1
	if OH == 0 {
		goto gn
	}
	iF = ny
gp:
	OJ = m.G1
	if base.B2i32(OJ == 0)|base.B2i32(d == 36) != 0 {
		goto gq
	}
	us = iF
gr:
	OM = m.G1
	if OM == 0 {
		goto gs
	}
	fb = us
gt:
	OO = m.G1
	if fb != 0 {
		goto gu
	}
	ut = 1
gv:
	if ut != 0 {
		goto gw
	}
	nA = fb
gx:
	OT = m.G1
	if OT == 0 {
		goto gy
	}
	c3 = nA
	iG = c2
	bo = w
gz:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(d == 38) != 0 {
		goto gA
	}
	c4 = x
gB:
	OY = m.G1
	if OY == 0 {
		goto gC
	}
	c5 = iG
gD:
	O0 = m.G1
	if c5 != 0 {
		goto gE
	}
	uu = 1
gF:
	if uu != 0 {
		goto gG
	}
gH:
	O3 = m.G1
	if base.B2i32(O3 == 0)|base.B2i32(d == 40) != 0 {
		goto gI
	}
	nB = c3
gJ:
	O6 = m.G1
	if O6 == 0 {
		bP = nB
		bQ = c4
		bR = c5
		bS = bo
		bT = t
		bU = B
		bV = u
		bW = y
		bX = v
		goto b
	}
	ap = nB
	uw = c4
	iH = c5
	fc = bo
	aG = t
	q = B
	au = u
	r = y
	s = v
	goto bC
en:
	lD = 0
	Br = m.G1
	if Br == 2 {
		goto gK
	}
	ay = 1
	N = D
	qA = lD
	qB = lD
gL:
	BA = m.G1
	if BA == 2 {
		goto gM
	}
	lE = lD
gN:
	BH = m.G1
	if BH == 0 {
		goto gO
	}
	b3 = qA
	a2 = qB
gP:
	BI = m.G1
	if BI == 0 {
		goto gQ
	}
	ge = ay
	gf = N
	lL = b3
	gg = a2
gR:
	BP = m.G1
	qG = 0
	if base.B2i32(BP == qG)|base.B2i32(lE == qG) != 0 {
		goto gS
	}
	qH = lL
gT:
	b5 = ge
	b6 = gf
	a3 = qH
	b7 = gg
c:
	BS = m.G1
	if BS == 0 {
		goto gU
	}
	qI = b5
	qJ = b6
	qK = a3
	qL = b7
gV:
	BT = m.G1
	if BT == 0 {
		goto gW
	}
	lM = qI
gX:
	BV = m.G1
	if base.B2i32(BV == 0)|base.B2i32(lE == 1) != 0 {
		goto gY
	}
gZ:
	BX = m.G1
	if BX == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	B7 = m.G1
	if B7 == 1 {
		e = an
		f = D
		g = a1
		h = ax
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 6
		goto a
	}
	ao = qS
	goto eo
gK:
	Bs = m.G2
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = Bu - 16
	Bv = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(Bv)))
	Bw = *(*int32)(unsafe.Add(a, uint32(gd)))
	Bx = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	By = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	Bz = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ay = Bw
	N = Bz
	qA = Bx
	qB = By
	goto gL
V:
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = qR
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 + 4
	B3 = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = qN
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = qO
	*(*int32)(unsafe.Add(a, uint32(gh)+8)) = qP
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = qQ
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 16
	qS = 0
	goto U
gM:
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD - 4
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	lE = BG
	goto gN
gO:
	qC = 2
	b3 = qC
	a2 = base.B2i32(N == qC)
	goto gP
gQ:
	if a2 != 0 {
		b5 = ay
		b6 = N
		a3 = b3
		b7 = a2
		goto c
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if BJ == 0 {
		qI = ay
		qJ = N
		qK = b3
		qL = a2
		goto gV
	}
	lF = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if lF <= ay {
		b5 = ay
		b6 = N
		a3 = b3
		b7 = a2
		goto c
	}
	if ay < 0 {
		goto g1
	}
	b4 = ay
g2:
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if BK&32 == 0 {
		goto g3
	}
	qF = 2
	BL = *(*int32)(unsafe.Add(a, uint32(N+44)))
	lI = *(*int32)(unsafe.Add(a, uint32(BL+b4<<(uint(qF)%32))))
	if lI == -1 {
		b5 = b4
		b6 = N
		a3 = qF
		b7 = lI
		goto c
	}
	BM = *(*int32)(unsafe.Add(a, uint32(N+48)))
	lJ = lI
	lK = BM
g4:
	BN = *(*int32)(unsafe.Add(a, uint32(N+12)))
	BO = *(*int32)(unsafe.Add(a, uint32(lK+b4<<2)))
	ge = BO - lJ
	gf = BN
	lL = lK
	gg = lJ
	goto gR
g1:
	lG = ay + lF
	if lG <= 0 {
		b5 = lG
		b6 = N
		a3 = b3
		b7 = a2
		goto c
	}
	b4 = lG
	goto g2
g3:
	qD = 2
	qE = N + 36
	lH = *(*int32)(unsafe.Add(a, uint32(qE+b4<<(uint(qD)%32))))
	if lH == -1 {
		b5 = b4
		b6 = N
		a3 = qD
		b7 = lH
		goto c
	}
	lJ = lH
	lK = qE + lF<<2
	goto g4
gS:
	m.StepsLeft = b - 1
	BQ = Fn7620(m, gf, gg, ge)
	a = m.M
	b = m.StepsLeft
	BR = m.G1
	if BR == 1 {
		qN = ge
		qO = gf
		qP = lL
		qQ = gg
		qR = 0
		goto V
	}
	qH = BQ
	goto gT
gU:
	qS = a3
	goto U
gW:
	BU = *(*int32)(unsafe.Add(a, _consts[4]))
	lM = BU
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn3992(m, lM, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	qM = 1
	BW = m.G1
	if BW == qM {
		qN = lM
		qO = qJ
		qP = qK
		qQ = qL
		qR = qM
		goto V
	}
	goto gZ
g0:
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	qT = 2
	lN = 0
	B9 = m.G1
	if B9 == qT {
		goto g5
	}
	az = qT
	O = D
	qU = lN
	qV = lN
g6:
	Ci = m.G1
	if Ci == 2 {
		goto g7
	}
	lO = lN
g8:
	Cp = m.G1
	if Cp == 0 {
		goto g9
	}
	b8 = qU
	a4 = qV
ha:
	Cq = m.G1
	if Cq == 0 {
		goto hb
	}
	gj = az
	gk = O
	lV = b8
	gl = a4
hc:
	Cx = m.G1
	q0 = 0
	if base.B2i32(Cx == q0)|base.B2i32(lO == q0) != 0 {
		goto hd
	}
	q1 = lV
he:
	ca = gj
	cb = gk
	a5 = q1
	cc = gl
d:
	CA = m.G1
	if CA == 0 {
		goto hf
	}
	q2 = ca
	q3 = cb
	q4 = a5
	q5 = cc
hg:
	CB = m.G1
	if CB == 0 {
		goto hh
	}
	lW = q2
hi:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(lO == 1) != 0 {
		goto hj
	}
hk:
	CF = m.G1
	if CF == 0 {
		goto hl
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	CP = m.G1
	if CP == 1 {
		e = an
		f = D
		g = a1
		h = ax
		i = ai
		j = c
		k = J
		l = af
		n = ao
		o = L
		p = 7
		goto a
	}
	P = rc
	goto eq
g5:
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc - 16
	Cd = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Ce = *(*int32)(unsafe.Add(a, uint32(gi)))
	Cf = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	Cg = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	Ch = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	az = Ce
	O = Ch
	qU = Cf
	qV = Cg
	goto g6
X:
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CH))) = rb
	CI = m.G2
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CK + 4
	CL = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = q7
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = q8
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = q9
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = ra
	CM = m.G2
	CN = m.G2
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CO + 16
	rc = 0
	goto W
g7:
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl - 4
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	lO = Co
	goto g8
g9:
	qW = 2
	b8 = qW
	a4 = base.B2i32(O == qW)
	goto ha
hb:
	if a4 != 0 {
		ca = az
		cb = O
		a5 = b8
		cc = a4
		goto d
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if Cr == 0 {
		q2 = az
		q3 = O
		q4 = b8
		q5 = a4
		goto hg
	}
	lP = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if lP <= az {
		ca = az
		cb = O
		a5 = b8
		cc = a4
		goto d
	}
	if az < 0 {
		goto hm
	}
	b9 = az
hn:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if Cs&32 == 0 {
		goto ho
	}
	qZ = 2
	Ct = *(*int32)(unsafe.Add(a, uint32(O+44)))
	lS = *(*int32)(unsafe.Add(a, uint32(Ct+b9<<(uint(qZ)%32))))
	if lS == -1 {
		ca = b9
		cb = O
		a5 = qZ
		cc = lS
		goto d
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(O+48)))
	lT = lS
	lU = Cu
hp:
	Cv = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Cw = *(*int32)(unsafe.Add(a, uint32(lU+b9<<2)))
	gj = Cw - lT
	gk = Cv
	lV = lU
	gl = lT
	goto hc
hm:
	lQ = az + lP
	if lQ <= 0 {
		ca = lQ
		cb = O
		a5 = b8
		cc = a4
		goto d
	}
	b9 = lQ
	goto hn
ho:
	qX = 2
	qY = O + 36
	lR = *(*int32)(unsafe.Add(a, uint32(qY+b9<<(uint(qX)%32))))
	if lR == -1 {
		ca = b9
		cb = O
		a5 = qX
		cc = lR
		goto d
	}
	lT = lR
	lU = qY + lP<<2
	goto hp
hd:
	m.StepsLeft = b - 1
	Cy = Fn7620(m, gk, gl, gj)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		q7 = gj
		q8 = gk
		q9 = lV
		ra = gl
		rb = 0
		goto X
	}
	q1 = Cy
	goto he
hf:
	rc = a5
	goto W
hh:
	CC = *(*int32)(unsafe.Add(a, _consts[4]))
	lW = CC
	goto hi
hj:
	m.StepsLeft = b - 1
	Fn3992(m, lW, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	q6 = 1
	CE = m.G1
	if CE == q6 {
		q7 = lW
		q8 = q3
		q9 = q4
		ra = q5
		rb = q6
		goto X
	}
	goto hk
hl:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	lX = 0
	CR = m.G1
	if CR == 2 {
		goto hq
	}
	aA = 3
	Q = D
	rd = lX
	re = lX
hr:
	C0 = m.G1
	if C0 == 2 {
		goto hs
	}
	lY = lX
ht:
	C7 = m.G1
	if C7 == 0 {
		goto hu
	}
	cd = rd
	a6 = re
hv:
	C8 = m.G1
	if C8 == 0 {
		goto hw
	}
	gp = aA
	gq = Q
	l6 = cd
	gr = a6
hx:
	Df = m.G1
	rj = 0
	if base.B2i32(Df == rj)|base.B2i32(lY == rj) != 0 {
		goto hy
	}
	rk = l6
hz:
	cf = gp
	cg = gq
	a7 = rk
	ch = gr
e:
	Di = m.G1
	if Di == 0 {
		goto hA
	}
	rl = cf
	rm = cg
	rn = a7
	ro = ch
hB:
	Dj = m.G1
	if Dj == 0 {
		goto hC
	}
	l7 = rl
hD:
	Dl = m.G1
	if base.B2i32(Dl == 0)|base.B2i32(lY == 1) != 0 {
		goto hE
	}
hF:
	Dn = m.G1
	if Dn == 0 {
		goto hG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Dx = m.G1
	if Dx == 1 {
		e = P
		f = D
		g = a1
		h = ax
		i = ai
		j = c
		k = J
		l = af
		n = ao
		o = L
		p = 8
		goto a
	}
	G = rv
	goto es
hq:
	CS = m.G2
	CT = m.G2
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	*(*int32)(unsafe.Add(a, uint32(CS))) = CU - 16
	CV = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(CV)))
	CW = *(*int32)(unsafe.Add(a, uint32(gn)))
	CX = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	CY = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	CZ = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	aA = CW
	Q = CZ
	rd = CX
	re = CY
	goto hr
Z:
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = ru
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds + 4
	Dt = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = rq
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = rs
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = rt
	Du = m.G2
	Dv = m.G2
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dw + 16
	rv = 0
	goto Y
hs:
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 - 4
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	lY = C6
	goto ht
hu:
	rf = 2
	cd = rf
	a6 = base.B2i32(Q == rf)
	goto hv
hw:
	if a6 != 0 {
		cf = aA
		cg = Q
		a7 = cd
		ch = a6
		goto e
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	if C9 == 0 {
		rl = aA
		rm = Q
		rn = cd
		ro = a6
		goto hB
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if lZ <= aA {
		cf = aA
		cg = Q
		a7 = cd
		ch = a6
		goto e
	}
	if aA < 0 {
		goto hH
	}
	ce = aA
hI:
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if Da&32 == 0 {
		goto hJ
	}
	ri = 2
	Db = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	l3 = *(*int32)(unsafe.Add(a, uint32(Db+ce<<(uint(ri)%32))))
	if l3 == -1 {
		cf = ce
		cg = Q
		a7 = ri
		ch = l3
		goto e
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	l4 = l3
	l5 = Dc
hK:
	Dd = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	De = *(*int32)(unsafe.Add(a, uint32(l5+ce<<2)))
	gp = De - l4
	gq = Dd
	l6 = l5
	gr = l4
	goto hx
hH:
	l1 = aA + lZ
	if l1 <= 0 {
		cf = l1
		cg = Q
		a7 = cd
		ch = a6
		goto e
	}
	ce = l1
	goto hI
hJ:
	rg = 2
	rh = Q + 36
	l2 = *(*int32)(unsafe.Add(a, uint32(rh+ce<<(uint(rg)%32))))
	if l2 == -1 {
		cf = ce
		cg = Q
		a7 = rg
		ch = l2
		goto e
	}
	l4 = l2
	l5 = rh + lZ<<2
	goto hK
hy:
	m.StepsLeft = b - 1
	Dg = Fn7620(m, gq, gr, gp)
	a = m.M
	b = m.StepsLeft
	Dh = m.G1
	if Dh == 1 {
		rq = gp
		rr = gq
		rs = l6
		rt = gr
		ru = 0
		goto Z
	}
	rk = Dg
	goto hz
hA:
	rv = a7
	goto Y
hC:
	Dk = *(*int32)(unsafe.Add(a, _consts[4]))
	l7 = Dk
	goto hD
hE:
	m.StepsLeft = b - 1
	Fn3992(m, l7, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	rp = 1
	Dm = m.G1
	if Dm == rp {
		rq = l7
		rr = rm
		rs = rn
		rt = ro
		ru = rp
		goto Z
	}
	goto hF
hG:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	l8 = 0
	Dz = m.G1
	if Dz == 2 {
		goto hL
	}
	aB = 4
	R = D
	rw = l8
	rx = l8
hM:
	DI = m.G1
	if DI == 2 {
		goto hN
	}
	l9 = l8
hO:
	DP = m.G1
	if DP == 0 {
		goto hP
	}
	ci = rw
	a8 = rx
hQ:
	DQ = m.G1
	if DQ == 0 {
		goto hR
	}
	gu = aB
	gv = R
	mg = ci
	gw = a8
hS:
	DX = m.G1
	rC = 0
	if base.B2i32(DX == rC)|base.B2i32(l9 == rC) != 0 {
		goto hT
	}
	rD = mg
hU:
	ck = gu
	cl = gv
	a9 = rD
	cm = gw
f:
	D0 = m.G1
	if D0 == 0 {
		goto hV
	}
	rE = ck
	rF = cl
	rG = a9
	rH = cm
hW:
	D1 = m.G1
	if D1 == 0 {
		goto hX
	}
	mh = rE
hY:
	D3 = m.G1
	if base.B2i32(D3 == 0)|base.B2i32(l9 == 1) != 0 {
		goto hZ
	}
h0:
	D5 = m.G1
	if D5 == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Ef = m.G1
	if Ef == 1 {
		e = P
		f = D
		g = G
		h = ax
		i = ai
		j = c
		k = J
		l = af
		n = ao
		o = L
		p = 9
		goto a
	}
	w = rO
	goto eu
hL:
	DA = m.G2
	DB = m.G2
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	*(*int32)(unsafe.Add(a, uint32(DA))) = DC - 16
	DD = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(DD)))
	DE = *(*int32)(unsafe.Add(a, uint32(gt)))
	DF = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	DG = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	DH = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	aB = DE
	R = DH
	rw = DF
	rx = DG
	goto hM
ab:
	D6 = m.G2
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	*(*int32)(unsafe.Add(a, uint32(D7))) = rN
	D8 = m.G2
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(D8))) = Ea + 4
	Eb = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(Eb)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = rJ
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = rK
	*(*int32)(unsafe.Add(a, uint32(gx)+8)) = rL
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = rM
	Ec = m.G2
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ec))) = Ee + 16
	rO = 0
	goto aa
hN:
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL - 4
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	l9 = DO
	goto hO
hP:
	ry = 2
	ci = ry
	a8 = base.B2i32(R == ry)
	goto hQ
hR:
	if a8 != 0 {
		ck = aB
		cl = R
		a9 = ci
		cm = a8
		goto f
	}
	DR = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if DR == 0 {
		rE = aB
		rF = R
		rG = ci
		rH = a8
		goto hW
	}
	ma = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if ma <= aB {
		ck = aB
		cl = R
		a9 = ci
		cm = a8
		goto f
	}
	if aB < 0 {
		goto h2
	}
	cj = aB
h3:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if DS&32 == 0 {
		goto h4
	}
	rB = 2
	DT = *(*int32)(unsafe.Add(a, uint32(R+44)))
	md = *(*int32)(unsafe.Add(a, uint32(DT+cj<<(uint(rB)%32))))
	if md == -1 {
		ck = cj
		cl = R
		a9 = rB
		cm = md
		goto f
	}
	DU = *(*int32)(unsafe.Add(a, uint32(R+48)))
	me = md
	mf = DU
h5:
	DV = *(*int32)(unsafe.Add(a, uint32(R+12)))
	DW = *(*int32)(unsafe.Add(a, uint32(mf+cj<<2)))
	gu = DW - me
	gv = DV
	mg = mf
	gw = me
	goto hS
h2:
	mb = aB + ma
	if mb <= 0 {
		ck = mb
		cl = R
		a9 = ci
		cm = a8
		goto f
	}
	cj = mb
	goto h3
h4:
	rz = 2
	rA = R + 36
	mc = *(*int32)(unsafe.Add(a, uint32(rA+cj<<(uint(rz)%32))))
	if mc == -1 {
		ck = cj
		cl = R
		a9 = rz
		cm = mc
		goto f
	}
	me = mc
	mf = rA + ma<<2
	goto h5
hT:
	m.StepsLeft = b - 1
	DY = Fn7620(m, gv, gw, gu)
	a = m.M
	b = m.StepsLeft
	DZ = m.G1
	if DZ == 1 {
		rJ = gu
		rK = gv
		rL = mg
		rM = gw
		rN = 0
		goto ab
	}
	rD = DY
	goto hU
hV:
	rO = a9
	goto aa
hX:
	D2 = *(*int32)(unsafe.Add(a, _consts[4]))
	mh = D2
	goto hY
hZ:
	m.StepsLeft = b - 1
	Fn3992(m, mh, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	rI = 1
	D4 = m.G1
	if D4 == rI {
		rJ = mh
		rK = rF
		rL = rG
		rM = rH
		rN = rI
		goto ab
	}
	goto h0
h1:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	mi = 0
	Eh = m.G1
	if Eh == 2 {
		goto h6
	}
	aC = 5
	S = D
	rP = mi
	rQ = mi
h7:
	Eq = m.G1
	if Eq == 2 {
		goto h8
	}
	mj = mi
h9:
	Ex = m.G1
	if Ex == 0 {
		goto ia
	}
	cn = rP
	ba = rQ
ib:
	Ey = m.G1
	if Ey == 0 {
		goto ic
	}
	gz = aC
	gA = S
	mq = cn
	gB = ba
id:
	EF = m.G1
	rV = 0
	if base.B2i32(EF == rV)|base.B2i32(mj == rV) != 0 {
		goto ie
	}
	rW = mq
ig:
	cp = gz
	cq = gA
	bb = rW
	cr = gB
g:
	EI = m.G1
	if EI == 0 {
		goto ih
	}
	rX = cp
	rY = cq
	rZ = bb
	r0 = cr
ii:
	EJ = m.G1
	if EJ == 0 {
		goto ij
	}
	mr = rX
ik:
	EL = m.G1
	if base.B2i32(EL == 0)|base.B2i32(mj == 1) != 0 {
		goto il
	}
im:
	EN = m.G1
	if EN == 0 {
		goto in
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	EX = m.G1
	if EX == 1 {
		e = P
		f = D
		g = G
		h = w
		i = ai
		j = c
		k = J
		l = af
		n = ao
		o = L
		p = 10
		goto a
	}
	t = r7
	goto ew
h6:
	Ei = m.G2
	Ej = m.G2
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(Ei))) = Ek - 16
	El = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(El)))
	Em = *(*int32)(unsafe.Add(a, uint32(gy)))
	En = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	Ep = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	aC = Em
	S = Ep
	rP = En
	rQ = Eo
	goto h7
ad:
	EO = m.G2
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	*(*int32)(unsafe.Add(a, uint32(EP))) = r6
	EQ = m.G2
	ER = m.G2
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	*(*int32)(unsafe.Add(a, uint32(EQ))) = ES + 4
	ET = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(ET)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = r2
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = r3
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = r4
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = r5
	EU = m.G2
	EV = m.G2
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EU))) = EW + 16
	r7 = 0
	goto ac
h8:
	Er = m.G2
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = Et - 4
	Eu = m.G2
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	mj = Ew
	goto h9
ia:
	rR = 2
	cn = rR
	ba = base.B2i32(S == rR)
	goto ib
ic:
	if ba != 0 {
		cp = aC
		cq = S
		bb = cn
		cr = ba
		goto g
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if Ez == 0 {
		rX = aC
		rY = S
		rZ = cn
		r0 = ba
		goto ii
	}
	mk = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if mk <= aC {
		cp = aC
		cq = S
		bb = cn
		cr = ba
		goto g
	}
	if aC < 0 {
		goto io
	}
	co = aC
ip:
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if EA&32 == 0 {
		goto iq
	}
	rU = 2
	EB = *(*int32)(unsafe.Add(a, uint32(S+44)))
	mn = *(*int32)(unsafe.Add(a, uint32(EB+co<<(uint(rU)%32))))
	if mn == -1 {
		cp = co
		cq = S
		bb = rU
		cr = mn
		goto g
	}
	EC = *(*int32)(unsafe.Add(a, uint32(S+48)))
	mo = mn
	mp = EC
ir:
	ED = *(*int32)(unsafe.Add(a, uint32(S+12)))
	EE = *(*int32)(unsafe.Add(a, uint32(mp+co<<2)))
	gz = EE - mo
	gA = ED
	mq = mp
	gB = mo
	goto id
io:
	ml = aC + mk
	if ml <= 0 {
		cp = ml
		cq = S
		bb = cn
		cr = ba
		goto g
	}
	co = ml
	goto ip
iq:
	rS = 2
	rT = S + 36
	mm = *(*int32)(unsafe.Add(a, uint32(rT+co<<(uint(rS)%32))))
	if mm == -1 {
		cp = co
		cq = S
		bb = rS
		cr = mm
		goto g
	}
	mo = mm
	mp = rT + mk<<2
	goto ir
ie:
	m.StepsLeft = b - 1
	EG = Fn7620(m, gA, gB, gz)
	a = m.M
	b = m.StepsLeft
	EH = m.G1
	if EH == 1 {
		r2 = gz
		r3 = gA
		r4 = mq
		r5 = gB
		r6 = 0
		goto ad
	}
	rW = EG
	goto ig
ih:
	r7 = bb
	goto ac
ij:
	EK = *(*int32)(unsafe.Add(a, _consts[4]))
	mr = EK
	goto ik
il:
	m.StepsLeft = b - 1
	Fn3992(m, mr, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	r1 = 1
	EM = m.G1
	if EM == r1 {
		r2 = mr
		r3 = rY
		r4 = rZ
		r5 = r0
		r6 = r1
		goto ad
	}
	goto im
in:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	ms = 0
	EZ = m.G1
	if EZ == 2 {
		goto is
	}
	aD = 6
	T = D
	r8 = ms
	r9 = ms
it:
	E8 = m.G1
	if E8 == 2 {
		goto iu
	}
	mt = ms
iv:
	Ff = m.G1
	if Ff == 0 {
		goto iw
	}
	cs = r8
	bc = r9
ix:
	Fg = m.G1
	if Fg == 0 {
		goto iy
	}
	gE = aD
	gF = T
	mA = cs
	gG = bc
iz:
	Fn = m.G1
	se = 0
	if base.B2i32(Fn == se)|base.B2i32(mt == se) != 0 {
		goto iA
	}
	sf = mA
iB:
	cu = gE
	cv = gF
	bd = sf
	cw = gG
h:
	Fq = m.G1
	if Fq == 0 {
		goto iC
	}
	sg = cu
	sh = cv
	si = bd
	sj = cw
iD:
	Fr = m.G1
	if Fr == 0 {
		goto iE
	}
	mB = sg
iF:
	Ft = m.G1
	if base.B2i32(Ft == 0)|base.B2i32(mt == 1) != 0 {
		goto iG
	}
iH:
	Fv = m.G1
	if Fv == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	FF = m.G1
	if FF == 1 {
		e = P
		f = D
		g = G
		h = w
		i = t
		j = c
		k = J
		l = af
		n = ao
		o = L
		p = 11
		goto a
	}
	u = sq
	goto ey
is:
	E0 = m.G2
	E1 = m.G2
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(E0))) = E2 - 16
	E3 = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(E3)))
	E4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	E5 = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	E6 = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	E7 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	aD = E4
	T = E7
	r8 = E5
	r9 = E6
	goto it
af:
	Fw = m.G2
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	*(*int32)(unsafe.Add(a, uint32(Fx))) = sp
	Fy = m.G2
	Fz = m.G2
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)))
	*(*int32)(unsafe.Add(a, uint32(Fy))) = FA + 4
	FB = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = sl
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = sm
	*(*int32)(unsafe.Add(a, uint32(gH)+8)) = sn
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = so
	FC = m.G2
	FD = m.G2
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(FC))) = FE + 16
	sq = 0
	goto ae
iu:
	E9 = m.G2
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fb - 4
	Fc = m.G2
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)))
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	mt = Fe
	goto iv
iw:
	sa = 2
	cs = sa
	bc = base.B2i32(T == sa)
	goto ix
iy:
	if bc != 0 {
		cu = aD
		cv = T
		bd = cs
		cw = bc
		goto h
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if Fh == 0 {
		sg = aD
		sh = T
		si = cs
		sj = bc
		goto iD
	}
	mu = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if mu <= aD {
		cu = aD
		cv = T
		bd = cs
		cw = bc
		goto h
	}
	if aD < 0 {
		goto iJ
	}
	ct = aD
iK:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if Fi&32 == 0 {
		goto iL
	}
	sd = 2
	Fj = *(*int32)(unsafe.Add(a, uint32(T+44)))
	mx = *(*int32)(unsafe.Add(a, uint32(Fj+ct<<(uint(sd)%32))))
	if mx == -1 {
		cu = ct
		cv = T
		bd = sd
		cw = mx
		goto h
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(T+48)))
	my = mx
	mz = Fk
iM:
	Fl = *(*int32)(unsafe.Add(a, uint32(T+12)))
	Fm = *(*int32)(unsafe.Add(a, uint32(mz+ct<<2)))
	gE = Fm - my
	gF = Fl
	mA = mz
	gG = my
	goto iz
iJ:
	mv = aD + mu
	if mv <= 0 {
		cu = mv
		cv = T
		bd = cs
		cw = bc
		goto h
	}
	ct = mv
	goto iK
iL:
	sb = 2
	sc = T + 36
	mw = *(*int32)(unsafe.Add(a, uint32(sc+ct<<(uint(sb)%32))))
	if mw == -1 {
		cu = ct
		cv = T
		bd = sb
		cw = mw
		goto h
	}
	my = mw
	mz = sc + mu<<2
	goto iM
iA:
	m.StepsLeft = b - 1
	Fo = Fn7620(m, gF, gG, gE)
	a = m.M
	b = m.StepsLeft
	Fp = m.G1
	if Fp == 1 {
		sl = gE
		sm = gF
		sn = mA
		so = gG
		sp = 0
		goto af
	}
	sf = Fo
	goto iB
iC:
	sq = bd
	goto ae
iE:
	Fs = *(*int32)(unsafe.Add(a, _consts[4]))
	mB = Fs
	goto iF
iG:
	m.StepsLeft = b - 1
	Fn3992(m, mB, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	sk = 1
	Fu = m.G1
	if Fu == sk {
		sl = mB
		sm = sh
		sn = si
		so = sj
		sp = sk
		goto af
	}
	goto iH
iI:
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	mC = 0
	FH = m.G1
	if FH == 2 {
		goto iN
	}
	aE = 7
	U = D
	sr = mC
	ss = mC
iO:
	FQ = m.G1
	if FQ == 2 {
		goto iP
	}
	mD = mC
iQ:
	FX = m.G1
	if FX == 0 {
		goto iR
	}
	cx = sr
	be = ss
iS:
	FY = m.G1
	if FY == 0 {
		goto iT
	}
	gJ = aE
	gK = U
	mK = cx
	gL = be
iU:
	F5 = m.G1
	sx = 0
	if base.B2i32(F5 == sx)|base.B2i32(mD == sx) != 0 {
		goto iV
	}
	sy = mK
iW:
	cz = gJ
	cA = gK
	bf = sy
	cB = gL
i:
	F8 = m.G1
	if F8 == 0 {
		goto iX
	}
	sz = cz
	sA = cA
	sB = bf
	sC = cB
iY:
	F9 = m.G1
	if F9 == 0 {
		goto iZ
	}
	mL = sz
i0:
	Gb = m.G1
	if base.B2i32(Gb == 0)|base.B2i32(mD == 1) != 0 {
		goto i1
	}
i2:
	Gd = m.G1
	if Gd == 0 {
		goto i3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Gn = m.G1
	if Gn == 1 {
		e = P
		f = D
		g = G
		h = w
		i = t
		j = c
		k = J
		l = u
		n = ao
		o = L
		p = 12
		goto a
	}
	v = sJ
	goto eA
iN:
	FI = m.G2
	FJ = m.G2
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	*(*int32)(unsafe.Add(a, uint32(FI))) = FK - 16
	FL = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(FL)))
	FM = *(*int32)(unsafe.Add(a, uint32(gI)))
	FN = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	FO = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	FP = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	aE = FM
	U = FP
	sr = FN
	ss = FO
	goto iO
ah:
	Ge = m.G2
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(Gf))) = sI
	Gg = m.G2
	Gh = m.G2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gi + 4
	Gj = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(Gj)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = sE
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = sF
	*(*int32)(unsafe.Add(a, uint32(gM)+8)) = sG
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = sH
	Gk = m.G2
	Gl = m.G2
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	*(*int32)(unsafe.Add(a, uint32(Gk))) = Gm + 16
	sJ = 0
	goto ag
iP:
	FR = m.G2
	FS = m.G2
	FT = *(*int32)(unsafe.Add(a, uint32(FS)))
	*(*int32)(unsafe.Add(a, uint32(FR))) = FT - 4
	FU = m.G2
	FV = *(*int32)(unsafe.Add(a, uint32(FU)))
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	mD = FW
	goto iQ
iR:
	st = 2
	cx = st
	be = base.B2i32(U == st)
	goto iS
iT:
	if be != 0 {
		cz = aE
		cA = U
		bf = cx
		cB = be
		goto i
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if FZ == 0 {
		sz = aE
		sA = U
		sB = cx
		sC = be
		goto iY
	}
	mE = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if mE <= aE {
		cz = aE
		cA = U
		bf = cx
		cB = be
		goto i
	}
	if aE < 0 {
		goto i4
	}
	cy = aE
i5:
	F0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if F0&32 == 0 {
		goto i6
	}
	sw = 2
	F1 = *(*int32)(unsafe.Add(a, uint32(U+44)))
	mH = *(*int32)(unsafe.Add(a, uint32(F1+cy<<(uint(sw)%32))))
	if mH == -1 {
		cz = cy
		cA = U
		bf = sw
		cB = mH
		goto i
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(U+48)))
	mI = mH
	mJ = F2
i7:
	F3 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	F4 = *(*int32)(unsafe.Add(a, uint32(mJ+cy<<2)))
	gJ = F4 - mI
	gK = F3
	mK = mJ
	gL = mI
	goto iU
i4:
	mF = aE + mE
	if mF <= 0 {
		cz = mF
		cA = U
		bf = cx
		cB = be
		goto i
	}
	cy = mF
	goto i5
i6:
	su = 2
	sv = U + 36
	mG = *(*int32)(unsafe.Add(a, uint32(sv+cy<<(uint(su)%32))))
	if mG == -1 {
		cz = cy
		cA = U
		bf = su
		cB = mG
		goto i
	}
	mI = mG
	mJ = sv + mE<<2
	goto i7
iV:
	m.StepsLeft = b - 1
	F6 = Fn7620(m, gK, gL, gJ)
	a = m.M
	b = m.StepsLeft
	F7 = m.G1
	if F7 == 1 {
		sE = gJ
		sF = gK
		sG = mK
		sH = gL
		sI = 0
		goto ah
	}
	sy = F6
	goto iW
iX:
	sJ = bf
	goto ag
iZ:
	Ga = *(*int32)(unsafe.Add(a, _consts[4]))
	mL = Ga
	goto i0
i1:
	m.StepsLeft = b - 1
	Fn3992(m, mL, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	sD = 1
	Gc = m.G1
	if Gc == sD {
		sE = mL
		sF = sA
		sG = sB
		sH = sC
		sI = sD
		goto ah
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	mM = 0
	Gp = m.G1
	if Gp == 2 {
		goto i8
	}
	aF = 8
	V = D
	sK = mM
	sL = mM
i9:
	Gy = m.G1
	if Gy == 2 {
		goto ja
	}
	mN = mM
jb:
	GF = m.G1
	if GF == 0 {
		goto jc
	}
	cC = sK
	bg = sL
jd:
	GG = m.G1
	if GG == 0 {
		goto je
	}
	gO = aF
	gP = V
	mU = cC
	gQ = bg
jf:
	GN = m.G1
	sQ = 0
	if base.B2i32(GN == sQ)|base.B2i32(mN == sQ) != 0 {
		goto jg
	}
	sR = mU
jh:
	cE = gO
	cF = gP
	bh = sR
	cG = gQ
j:
	GQ = m.G1
	if GQ == 0 {
		goto ji
	}
	sS = cE
	sT = cF
	sU = bh
	sV = cG
jj:
	GR = m.G1
	if GR == 0 {
		goto jk
	}
	mV = sS
jl:
	GT = m.G1
	if base.B2i32(GT == 0)|base.B2i32(mN == 1) != 0 {
		goto jm
	}
jn:
	GV = m.G1
	if GV == 0 {
		goto jo
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	G8 = m.G1
	if G8 == 1 {
		e = P
		f = D
		g = G
		h = w
		i = t
		j = c
		k = J
		l = u
		n = ao
		o = v
		p = 13
		goto a
	}
	x = s2
	goto eC
i8:
	Gq = m.G2
	Gr = m.G2
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = Gs - 16
	Gt = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(Gt)))
	Gu = *(*int32)(unsafe.Add(a, uint32(gN)))
	Gv = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	Gw = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	Gx = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	aF = Gu
	V = Gx
	sK = Gv
	sL = Gw
	goto i9
aj:
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GX))) = s1
	GY = m.G2
	GZ = m.G2
	G3 = *(*int32)(unsafe.Add(a, uint32(GZ)))
	*(*int32)(unsafe.Add(a, uint32(GY))) = G3 + 4
	G4 = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(G4)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = sX
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = sY
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = sZ
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = s0
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 + 16
	s2 = 0
	goto ai
ja:
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB - 4
	GC = m.G2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	mN = GE
	goto jb
jc:
	sM = 2
	cC = sM
	bg = base.B2i32(V == sM)
	goto jd
je:
	if bg != 0 {
		cE = aF
		cF = V
		bh = cC
		cG = bg
		goto j
	}
	GH = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if GH == 0 {
		sS = aF
		sT = V
		sU = cC
		sV = bg
		goto jj
	}
	mO = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if mO <= aF {
		cE = aF
		cF = V
		bh = cC
		cG = bg
		goto j
	}
	if aF < 0 {
		goto jp
	}
	cD = aF
jq:
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if GI&32 == 0 {
		goto jr
	}
	sP = 2
	GJ = *(*int32)(unsafe.Add(a, uint32(V+44)))
	mR = *(*int32)(unsafe.Add(a, uint32(GJ+cD<<(uint(sP)%32))))
	if mR == -1 {
		cE = cD
		cF = V
		bh = sP
		cG = mR
		goto j
	}
	GK = *(*int32)(unsafe.Add(a, uint32(V+48)))
	mS = mR
	mT = GK
js:
	GL = *(*int32)(unsafe.Add(a, uint32(V+12)))
	GM = *(*int32)(unsafe.Add(a, uint32(mT+cD<<2)))
	gO = GM - mS
	gP = GL
	mU = mT
	gQ = mS
	goto jf
jp:
	mP = aF + mO
	if mP <= 0 {
		cE = mP
		cF = V
		bh = cC
		cG = bg
		goto j
	}
	cD = mP
	goto jq
jr:
	sN = 2
	sO = V + 36
	mQ = *(*int32)(unsafe.Add(a, uint32(sO+cD<<(uint(sN)%32))))
	if mQ == -1 {
		cE = cD
		cF = V
		bh = sN
		cG = mQ
		goto j
	}
	mS = mQ
	mT = sO + mO<<2
	goto js
jg:
	m.StepsLeft = b - 1
	GO = Fn7620(m, gP, gQ, gO)
	a = m.M
	b = m.StepsLeft
	GP = m.G1
	if GP == 1 {
		sX = gO
		sY = gP
		sZ = mU
		s0 = gQ
		s1 = 0
		goto aj
	}
	sR = GO
	goto jh
ji:
	s2 = bh
	goto ai
jk:
	GS = *(*int32)(unsafe.Add(a, _consts[4]))
	mV = GS
	goto jl
jm:
	m.StepsLeft = b - 1
	Fn3992(m, mV, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	sW = 1
	GU = m.G1
	if GU == sW {
		sX = mV
		sY = sT
		sZ = sU
		s0 = sV
		s1 = sW
		goto aj
	}
	goto jn
jo:
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Ha = *(*int32)(unsafe.Add(a, _consts[5]))
	ep = Ha
	goto eE
eF:
	s3 = Hb
	goto eG
eH:
	Hc = m.G1
	if base.B2i32(Hc == 0)|base.B2i32(d == 14) != 0 {
		goto jt
	}
	mW = ep
ju:
	Hf = m.G1
	if Hf == 0 {
		goto jv
	}
jw:
	mX = mW
	goto eI
jt:
	m.StepsLeft = b - 1
	Hd = Fn7938(m, 16831890, 4)
	a = m.M
	b = m.StepsLeft
	He = m.G1
	if He == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = ep
		l = u
		n = ao
		o = v
		p = 14
		goto a
	}
	mW = Hd
	goto ju
jv:
	*(*int32)(unsafe.Add(a, _consts[5])) = mW
	goto jw
eJ:
	m.StepsLeft = b - 1
	Hh = Fn7944(m, mX)
	a = m.M
	b = m.StepsLeft
	eq = Hh
	goto eK
eL:
	er = 0
	Hj = m.G1
	if Hj == 2 {
		goto jx
	}
	mY = ao
	cI = 10
	gS = er
	s4 = er
	gT = er
	gU = er
jy:
	Hu = m.G1
	if Hu == 2 {
		goto jz
	}
	es = er
jA:
	HB = m.G1
	if HB == 0 {
		goto jB
	}
	gW = mY
	bi = s4
jC:
	HD = m.G1
	s5 = 0
	if base.B2i32(HD == s5)|base.B2i32(es == s5) != 0 {
		goto jD
	}
	s6 = gW
jE:
	HG = m.G1
	if HG == 0 {
		goto jF
	}
	gX = s6
jG:
	HI = m.G1
	if base.B2i32(HI == 0)|base.B2i32(es == 1) != 0 {
		goto jH
	}
jI:
	HK = m.G1
	if HK == 0 {
		goto jJ
	}
	gY = gX
	gZ = gT
	g0 = gU
jK:
	HO = m.G1
	if base.B2i32(HO == 0)|base.B2i32(es == 2) != 0 {
		goto jL
	}
	et = gY
jM:
	HR = m.G1
	if HR != 0 {
		goto jN
	}
	m0 = base.B2i32(gS == 0)
jO:
	HS = m.G1
	if HS == 0 {
		goto jP
	}
	g1 = et
jQ:
	HU = m.G1
	if base.B2i32(HU == 0)|base.B2i32(es == 3) != 0 {
		goto jR
	}
jS:
	HW = m.G1
	if HW == 0 {
		goto jT
	}
	g2 = g1
ak:
	HX = m.G1
	if HX == 0 {
		goto jU
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	H7 = m.G1
	if H7 == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eq
		l = u
		n = ao
		o = v
		p = 15
		goto a
	}
	y = tc
	goto eM
jx:
	Hk = m.G2
	Hl = m.G2
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(Hk))) = Hm - 24
	Hn = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(Hn)))
	Ho = *(*int32)(unsafe.Add(a, uint32(cH)))
	Hp = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	Hq = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	Hr = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	Hs = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	Ht = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mY = Ho
	cI = Ht
	gS = Hp
	s4 = Hq
	gT = Hr
	gU = Hs
	goto jy
w:
	HY = m.G2
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	*(*int32)(unsafe.Add(a, uint32(HZ))) = g7
	H0 = m.G2
	H1 = m.G2
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	*(*int32)(unsafe.Add(a, uint32(H0))) = H2 + 4
	H3 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(H3)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = g3
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = g6
	H4 = m.G2
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6 + 24
	tc = 0
	goto al
jz:
	Hv = m.G2
	Hw = m.G2
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	*(*int32)(unsafe.Add(a, uint32(Hv))) = Hx - 4
	Hy = m.G2
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)))
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	es = HA
	goto jA
jB:
	HC = m.G0
	gV = HC - 16
	m.G0 = gV
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = mY
	gW = gV + 12
	bi = gV
	goto jC
jD:
	m.StepsLeft = b - 1
	HE = Fn7605(m, gW)
	a = m.M
	b = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		g3 = gW
		g4 = cI
		g5 = gT
		g6 = gU
		g7 = 0
		goto w
	}
	s6 = HE
	goto jE
jF:
	HH = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	gX = HH
	goto jG
jH:
	m.StepsLeft = b - 1
	Fn7609(m, gX)
	a = m.M
	b = m.StepsLeft
	s7 = 1
	HJ = m.G1
	if HJ == s7 {
		g3 = gX
		g4 = cI
		g5 = gT
		g6 = gU
		g7 = s7
		goto w
	}
	goto jI
jJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	s8 = mZ + 16
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+1)))
	if HL&32 != 0 {
		goto jV
	}
	s9 = s8
jW:
	if gS != 0 {
		goto jX
	}
	ta = bi + 8
jY:
	HN = *(*int32)(unsafe.Add(a, uint32(mZ+12)))
	gY = HN
	gZ = s9
	g0 = ta
	goto jK
jV:
	HM = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = HM
	goto jW
jX:
	ta = 0
	goto jY
jL:
	m.StepsLeft = b - 1
	HP = Fn3280(m, gZ, gY, g0, 0, cI, 7)
	a = m.M
	b = m.StepsLeft
	HQ = m.G1
	if HQ == 1 {
		g3 = gY
		g4 = cI
		g5 = gZ
		g6 = g0
		g7 = 2
		goto w
	}
	et = HP
	goto jM
jN:
	m0 = cI
	goto jO
jP:
	if m0 != 0 {
		g2 = et
		goto ak
	}
	if et != 2 {
		g2 = et
		goto ak
	}
	HT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	g1 = HT
	goto jQ
jR:
	m.StepsLeft = b - 1
	Fn3285(m, g1)
	a = m.M
	b = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		g3 = g1
		g4 = m0
		g5 = gZ
		g6 = g0
		g7 = 3
		goto w
	}
	goto jS
jT:
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	m.G0 = bi + 16
	if g2 == 2 {
		goto jZ
	}
	tb = g2
j0:
	tc = tb
	goto al
jZ:
	tb = 1
	goto j0
eN:
	m.StepsLeft = b - 1
	H9 = Fn4774(m, c, eq, y)
	a = m.M
	b = m.StepsLeft
	Ia = m.G1
	if Ia == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eq
		l = u
		n = y
		o = v
		p = 16
		goto a
	}
	td = H9
	goto eO
eP:
	g8 = td
	goto eQ
eR:
	if g8 != 0 {
		tp = P
		B = g8
		goto e3
	}
	Id = *(*int32)(unsafe.Add(a, _consts[6]))
	eu = Id
	goto eS
eT:
	te = Ie
	goto eU
eV:
	If = m.G1
	if base.B2i32(If == 0)|base.B2i32(d == 17) != 0 {
		goto j1
	}
	m1 = eu
j2:
	Ii = m.G1
	if Ii == 0 {
		goto j3
	}
j4:
	m2 = m1
	goto eW
j1:
	m.StepsLeft = b - 1
	Ig = Fn7938(m, 16837903, 3)
	a = m.M
	b = m.StepsLeft
	Ih = m.G1
	if Ih == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eu
		l = u
		n = y
		o = v
		p = 17
		goto a
	}
	m1 = Ig
	goto j2
j3:
	*(*int32)(unsafe.Add(a, _consts[6])) = m1
	goto j4
eX:
	m.StepsLeft = b - 1
	Ik = Fn7944(m, m2)
	a = m.M
	b = m.StepsLeft
	ev = Ik
	goto eY
eZ:
	ew = 0
	Im = m.G1
	if Im == 2 {
		goto j5
	}
	m3 = P
	cL = 10
	g9 = ew
	tf = ew
	ha = ew
	hb = ew
j6:
	Ix = m.G1
	if Ix == 2 {
		goto j7
	}
	ex = ew
j8:
	IE = m.G1
	if IE == 0 {
		goto j9
	}
	hd = m3
	bj = tf
ka:
	IG = m.G1
	tg = 0
	if base.B2i32(IG == tg)|base.B2i32(ex == tg) != 0 {
		goto kb
	}
	th = hd
kc:
	IJ = m.G1
	if IJ == 0 {
		goto kd
	}
	he = th
ke:
	IL = m.G1
	if base.B2i32(IL == 0)|base.B2i32(ex == 1) != 0 {
		goto kf
	}
kg:
	IN = m.G1
	if IN == 0 {
		goto kh
	}
	hf = he
	hg = ha
	hh = hb
ki:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(ex == 2) != 0 {
		goto kj
	}
	ey = hf
kk:
	IU = m.G1
	if IU != 0 {
		goto kl
	}
	m5 = base.B2i32(g9 == 0)
km:
	IV = m.G1
	if IV == 0 {
		goto kn
	}
	hi = ey
ko:
	IX = m.G1
	if base.B2i32(IX == 0)|base.B2i32(ex == 3) != 0 {
		goto kp
	}
kq:
	IZ = m.G1
	if IZ == 0 {
		goto kr
	}
	hj = hi
am:
	I0 = m.G1
	if I0 == 0 {
		goto ks
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Ja = m.G1
	if Ja == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = ev
		l = u
		n = y
		o = v
		p = 18
		goto a
	}
	hp = tn
	goto e0
j5:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 24
	Iq = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Ir = *(*int32)(unsafe.Add(a, uint32(cK)))
	Is = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	It = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	Iu = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	Iv = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	Iw = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m3 = Ir
	cL = Iw
	g9 = Is
	tf = It
	ha = Iu
	hb = Iv
	goto j6
x:
	I1 = m.G2
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)))
	*(*int32)(unsafe.Add(a, uint32(I2))) = ho
	I3 = m.G2
	I4 = m.G2
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	*(*int32)(unsafe.Add(a, uint32(I3))) = I5 + 4
	I6 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(I6)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = hk
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = hm
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = hn
	I7 = m.G2
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I7))) = I9 + 24
	tn = 0
	goto an
j7:
	Iy = m.G2
	Iz = m.G2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(Iy))) = IA - 4
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	ex = ID
	goto j8
j9:
	IF = m.G0
	hc = IF - 16
	m.G0 = hc
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = m3
	hd = hc + 12
	bj = hc
	goto ka
kb:
	m.StepsLeft = b - 1
	IH = Fn7605(m, hd)
	a = m.M
	b = m.StepsLeft
	II = m.G1
	if II == 1 {
		hk = hd
		hl = cL
		hm = ha
		hn = hb
		ho = 0
		goto x
	}
	th = IH
	goto kc
kd:
	IK = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	he = IK
	goto ke
kf:
	m.StepsLeft = b - 1
	Fn7609(m, he)
	a = m.M
	b = m.StepsLeft
	ti = 1
	IM = m.G1
	if IM == ti {
		hk = he
		hl = cL
		hm = ha
		hn = hb
		ho = ti
		goto x
	}
	goto kg
kh:
	m4 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	tj = m4 + 16
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+1)))
	if IO&32 != 0 {
		goto kt
	}
	tk = tj
ku:
	if g9 != 0 {
		goto kv
	}
	tl = bj + 8
kw:
	IQ = *(*int32)(unsafe.Add(a, uint32(m4+12)))
	hf = IQ
	hg = tk
	hh = tl
	goto ki
kt:
	IP = *(*int32)(unsafe.Add(a, uint32(tj)))
	tk = IP
	goto ku
kv:
	tl = 0
	goto kw
kj:
	m.StepsLeft = b - 1
	IS = Fn3280(m, hg, hf, hh, 0, cL, 7)
	a = m.M
	b = m.StepsLeft
	IT = m.G1
	if IT == 1 {
		hk = hf
		hl = cL
		hm = hg
		hn = hh
		ho = 2
		goto x
	}
	ey = IS
	goto kk
kl:
	m5 = cL
	goto km
kn:
	if m5 != 0 {
		hj = ey
		goto am
	}
	if ey != 2 {
		hj = ey
		goto am
	}
	IW = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	hi = IW
	goto ko
kp:
	m.StepsLeft = b - 1
	Fn3285(m, hi)
	a = m.M
	b = m.StepsLeft
	IY = m.G1
	if IY == 1 {
		hk = hi
		hl = m5
		hm = hg
		hn = hh
		ho = 3
		goto x
	}
	goto kq
kr:
	base.Wasm_trap_unreachable()
	for {
	}
ks:
	m.G0 = bj + 16
	if hj == 2 {
		goto kx
	}
	tm = hj
ky:
	tn = tm
	goto an
kx:
	tm = 1
	goto ky
e1:
	m.StepsLeft = b - 1
	Jc = Fn4774(m, c, ev, hp)
	a = m.M
	b = m.StepsLeft
	Jd = m.G1
	if Jd == 1 {
		e = hp
		f = x
		g = G
		h = w
		i = t
		j = c
		k = ev
		l = u
		n = y
		o = v
		p = 19
		goto a
	}
	to = Jc
	goto e2
e4:
	hq = tp
	goto e5
e6:
	if hq != 0 {
		tB = hq
		eE = G
		goto fi
	}
	Jg = *(*int32)(unsafe.Add(a, _consts[7]))
	ez = Jg
	goto e7
e8:
	tq = Jh
	goto e9
fa:
	Ji = m.G1
	if base.B2i32(Ji == 0)|base.B2i32(d == 20) != 0 {
		goto kz
	}
	m6 = ez
kA:
	Jl = m.G1
	if Jl == 0 {
		goto kB
	}
kC:
	m7 = m6
	goto fb
kz:
	m.StepsLeft = b - 1
	Jj = Fn7938(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	Jk = m.G1
	if Jk == 1 {
		e = ez
		f = x
		g = G
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 20
		goto a
	}
	m6 = Jj
	goto kA
kB:
	*(*int32)(unsafe.Add(a, _consts[7])) = m6
	goto kC
fc:
	m.StepsLeft = b - 1
	Jn = Fn7944(m, m7)
	a = m.M
	b = m.StepsLeft
	eA = Jn
	goto fd
fe:
	eB = 0
	Jp = m.G1
	if Jp == 2 {
		goto kD
	}
	m8 = G
	cO = 10
	hr = eB
	tr = eB
	hs = eB
	ht = eB
kE:
	JA = m.G1
	if JA == 2 {
		goto kF
	}
	eC = eB
kG:
	JH = m.G1
	if JH == 0 {
		goto kH
	}
	hv = m8
	bk = tr
kI:
	JJ = m.G1
	ts = 0
	if base.B2i32(JJ == ts)|base.B2i32(eC == ts) != 0 {
		goto kJ
	}
	tt = hv
kK:
	JM = m.G1
	if JM == 0 {
		goto kL
	}
	hw = tt
kM:
	JO = m.G1
	if base.B2i32(JO == 0)|base.B2i32(eC == 1) != 0 {
		goto kN
	}
kO:
	JQ = m.G1
	if JQ == 0 {
		goto kP
	}
	hx = hw
	hy = hs
	hz = ht
kQ:
	JU = m.G1
	if base.B2i32(JU == 0)|base.B2i32(eC == 2) != 0 {
		goto kR
	}
	eD = hx
kS:
	JX = m.G1
	if JX != 0 {
		goto kT
	}
	na = base.B2i32(hr == 0)
kU:
	JY = m.G1
	if JY == 0 {
		goto kV
	}
	hA = eD
kW:
	J0 = m.G1
	if base.B2i32(J0 == 0)|base.B2i32(eC == 3) != 0 {
		goto kX
	}
kY:
	J2 = m.G1
	if J2 == 0 {
		goto kZ
	}
	hB = hA
ao:
	J3 = m.G1
	if J3 == 0 {
		goto k0
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Kd = m.G1
	if Kd == 1 {
		e = eA
		f = x
		g = G
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 21
		goto a
	}
	hH = tz
	goto ff
kD:
	Jq = m.G2
	Jr = m.G2
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	*(*int32)(unsafe.Add(a, uint32(Jq))) = Js - 24
	Jt = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(Jt)))
	Ju = *(*int32)(unsafe.Add(a, uint32(cN)))
	Jv = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	Jw = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	Jx = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	Jy = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	Jz = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m8 = Ju
	cO = Jz
	hr = Jv
	tr = Jw
	hs = Jx
	ht = Jy
	goto kE
y:
	J4 = m.G2
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)))
	*(*int32)(unsafe.Add(a, uint32(J5))) = hG
	J6 = m.G2
	J7 = m.G2
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	*(*int32)(unsafe.Add(a, uint32(J6))) = J8 + 4
	J9 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(J9)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = hC
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = hE
	*(*int32)(unsafe.Add(a, uint32(cP)+20)) = hF
	Ka = m.G2
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Ka))) = Kc + 24
	tz = 0
	goto ap
kF:
	JB = m.G2
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	*(*int32)(unsafe.Add(a, uint32(JB))) = JD - 4
	JE = m.G2
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	eC = JG
	goto kG
kH:
	JI = m.G0
	hu = JI - 16
	m.G0 = hu
	*(*int32)(unsafe.Add(a, uint32(hu)+12)) = m8
	hv = hu + 12
	bk = hu
	goto kI
kJ:
	m.StepsLeft = b - 1
	JK = Fn7605(m, hv)
	a = m.M
	b = m.StepsLeft
	JL = m.G1
	if JL == 1 {
		hC = hv
		hD = cO
		hE = hs
		hF = ht
		hG = 0
		goto y
	}
	tt = JK
	goto kK
kL:
	JN = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	hw = JN
	goto kM
kN:
	m.StepsLeft = b - 1
	Fn7609(m, hw)
	a = m.M
	b = m.StepsLeft
	tu = 1
	JP = m.G1
	if JP == tu {
		hC = hw
		hD = cO
		hE = hs
		hF = ht
		hG = tu
		goto y
	}
	goto kO
kP:
	m9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	tv = m9 + 16
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(m9)+1)))
	if JR&32 != 0 {
		goto k1
	}
	tw = tv
k2:
	if hr != 0 {
		goto k3
	}
	tx = bk + 8
k4:
	JT = *(*int32)(unsafe.Add(a, uint32(m9+12)))
	hx = JT
	hy = tw
	hz = tx
	goto kQ
k1:
	JS = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = JS
	goto k2
k3:
	tx = 0
	goto k4
kR:
	m.StepsLeft = b - 1
	JV = Fn3280(m, hy, hx, hz, 0, cO, 7)
	a = m.M
	b = m.StepsLeft
	JW = m.G1
	if JW == 1 {
		hC = hx
		hD = cO
		hE = hy
		hF = hz
		hG = 2
		goto y
	}
	eD = JV
	goto kS
kT:
	na = cO
	goto kU
kV:
	if na != 0 {
		hB = eD
		goto ao
	}
	if eD != 2 {
		hB = eD
		goto ao
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	hA = JZ
	goto kW
kX:
	m.StepsLeft = b - 1
	Fn3285(m, hA)
	a = m.M
	b = m.StepsLeft
	J1 = m.G1
	if J1 == 1 {
		hC = hA
		hD = na
		hE = hy
		hF = hz
		hG = 3
		goto y
	}
	goto kY
kZ:
	base.Wasm_trap_unreachable()
	for {
	}
k0:
	m.G0 = bk + 16
	if hB == 2 {
		goto k5
	}
	ty = hB
k6:
	tz = ty
	goto ap
k5:
	ty = 1
	goto k6
fg:
	m.StepsLeft = b - 1
	Kf = Fn4774(m, c, eA, hH)
	a = m.M
	b = m.StepsLeft
	Kg = m.G1
	if Kg == 1 {
		e = eA
		f = x
		g = hH
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 22
		goto a
	}
	tA = Kf
	goto fh
fj:
	hI = tB
	goto fk
fl:
	if hI != 0 {
		tN = hI
		eK = eE
		goto fx
	}
	Kj = *(*int32)(unsafe.Add(a, _consts[8]))
	eF = Kj
	goto fm
fn:
	tC = Kk
	goto fo
fp:
	Kl = m.G1
	if base.B2i32(Kl == 0)|base.B2i32(d == 23) != 0 {
		goto k7
	}
	nb = eF
k8:
	Ko = m.G1
	if Ko == 0 {
		goto k9
	}
la:
	nc = nb
	goto fq
k7:
	m.StepsLeft = b - 1
	Km = Fn7938(m, 16820206, 4)
	a = m.M
	b = m.StepsLeft
	Kn = m.G1
	if Kn == 1 {
		e = eF
		f = x
		g = eE
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 23
		goto a
	}
	nb = Km
	goto k8
k9:
	*(*int32)(unsafe.Add(a, _consts[8])) = nb
	goto la
fr:
	m.StepsLeft = b - 1
	Kq = Fn7944(m, nc)
	a = m.M
	b = m.StepsLeft
	eG = Kq
	goto fs
ft:
	eH = 0
	Ks = m.G1
	if Ks == 2 {
		goto lb
	}
	nd = w
	cR = 10
	hJ = eH
	tD = eH
	hK = eH
	hL = eH
lc:
	KD = m.G1
	if KD == 2 {
		goto ld
	}
	eI = eH
le:
	KK = m.G1
	if KK == 0 {
		goto lf
	}
	hN = nd
	bl = tD
lg:
	KM = m.G1
	tE = 0
	if base.B2i32(KM == tE)|base.B2i32(eI == tE) != 0 {
		goto lh
	}
	tF = hN
li:
	KP = m.G1
	if KP == 0 {
		goto lj
	}
	hO = tF
lk:
	KR = m.G1
	if base.B2i32(KR == 0)|base.B2i32(eI == 1) != 0 {
		goto ll
	}
lm:
	KT = m.G1
	if KT == 0 {
		goto ln
	}
	hP = hO
	hQ = hK
	hR = hL
lo:
	KX = m.G1
	if base.B2i32(KX == 0)|base.B2i32(eI == 2) != 0 {
		goto lp
	}
	eJ = hP
lq:
	K0 = m.G1
	if K0 != 0 {
		goto lr
	}
	nf = base.B2i32(hJ == 0)
ls:
	K1 = m.G1
	if K1 == 0 {
		goto lt
	}
	hS = eJ
lu:
	K3 = m.G1
	if base.B2i32(K3 == 0)|base.B2i32(eI == 3) != 0 {
		goto lv
	}
lw:
	K5 = m.G1
	if K5 == 0 {
		goto lx
	}
	hT = hS
aq:
	K6 = m.G1
	if K6 == 0 {
		goto ly
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Lg = m.G1
	if Lg == 1 {
		e = eG
		f = x
		g = eE
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 24
		goto a
	}
	hZ = tL
	goto fu
lb:
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv - 24
	Kw = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(Kw)))
	Kx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Ky = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	Kz = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	KA = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	KB = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	KC = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	nd = Kx
	cR = KC
	hJ = Ky
	tD = Kz
	hK = KA
	hL = KB
	goto lc
z:
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K8))) = hY
	K9 = m.G2
	La = m.G2
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	*(*int32)(unsafe.Add(a, uint32(K9))) = Lb + 4
	Lc = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(Lc)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = hU
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = hW
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = hX
	Ld = m.G2
	Le = m.G2
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)))
	*(*int32)(unsafe.Add(a, uint32(Ld))) = Lf + 24
	tL = 0
	goto ar
ld:
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG - 4
	KH = m.G2
	KI = *(*int32)(unsafe.Add(a, uint32(KH)))
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	eI = KJ
	goto le
lf:
	KL = m.G0
	hM = KL - 16
	m.G0 = hM
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = nd
	hN = hM + 12
	bl = hM
	goto lg
lh:
	m.StepsLeft = b - 1
	KN = Fn7605(m, hN)
	a = m.M
	b = m.StepsLeft
	KO = m.G1
	if KO == 1 {
		hU = hN
		hV = cR
		hW = hK
		hX = hL
		hY = 0
		goto z
	}
	tF = KN
	goto li
lj:
	KQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	hO = KQ
	goto lk
ll:
	m.StepsLeft = b - 1
	Fn7609(m, hO)
	a = m.M
	b = m.StepsLeft
	tG = 1
	KS = m.G1
	if KS == tG {
		hU = hO
		hV = cR
		hW = hK
		hX = hL
		hY = tG
		goto z
	}
	goto lm
ln:
	ne = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	tH = ne + 16
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(ne)+1)))
	if KU&32 != 0 {
		goto lz
	}
	tI = tH
lA:
	if hJ != 0 {
		goto lB
	}
	tJ = bl + 8
lC:
	KW = *(*int32)(unsafe.Add(a, uint32(ne+12)))
	hP = KW
	hQ = tI
	hR = tJ
	goto lo
lz:
	KV = *(*int32)(unsafe.Add(a, uint32(tH)))
	tI = KV
	goto lA
lB:
	tJ = 0
	goto lC
lp:
	m.StepsLeft = b - 1
	KY = Fn3280(m, hQ, hP, hR, 0, cR, 7)
	a = m.M
	b = m.StepsLeft
	KZ = m.G1
	if KZ == 1 {
		hU = hP
		hV = cR
		hW = hQ
		hX = hR
		hY = 2
		goto z
	}
	eJ = KY
	goto lq
lr:
	nf = cR
	goto ls
lt:
	if nf != 0 {
		hT = eJ
		goto aq
	}
	if eJ != 2 {
		hT = eJ
		goto aq
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	hS = K2
	goto lu
lv:
	m.StepsLeft = b - 1
	Fn3285(m, hS)
	a = m.M
	b = m.StepsLeft
	K4 = m.G1
	if K4 == 1 {
		hU = hS
		hV = nf
		hW = hQ
		hX = hR
		hY = 3
		goto z
	}
	goto lw
lx:
	base.Wasm_trap_unreachable()
	for {
	}
ly:
	m.G0 = bl + 16
	if hT == 2 {
		goto lD
	}
	tK = hT
lE:
	tL = tK
	goto ar
lD:
	tK = 1
	goto lE
fv:
	m.StepsLeft = b - 1
	Li = Fn4774(m, c, eG, hZ)
	a = m.M
	b = m.StepsLeft
	Lj = m.G1
	if Lj == 1 {
		e = eG
		f = x
		g = hZ
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 25
		goto a
	}
	tM = Li
	goto fw
fy:
	h0 = tN
	goto fz
fA:
	if h0 != 0 {
		tZ = h0
		eQ = eK
		goto fM
	}
	Lm = *(*int32)(unsafe.Add(a, _consts[9]))
	eL = Lm
	goto fB
fC:
	tO = Ln
	goto fD
fE:
	Lo = m.G1
	if base.B2i32(Lo == 0)|base.B2i32(d == 26) != 0 {
		goto lF
	}
	ng = eL
lG:
	Lr = m.G1
	if Lr == 0 {
		goto lH
	}
lI:
	nh = ng
	goto fF
lF:
	m.StepsLeft = b - 1
	Lp = Fn7938(m, 16844494, 3)
	a = m.M
	b = m.StepsLeft
	Lq = m.G1
	if Lq == 1 {
		e = eL
		f = x
		g = eK
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 26
		goto a
	}
	ng = Lp
	goto lG
lH:
	*(*int32)(unsafe.Add(a, _consts[9])) = ng
	goto lI
fG:
	m.StepsLeft = b - 1
	Lt = Fn7944(m, nh)
	a = m.M
	b = m.StepsLeft
	eM = Lt
	goto fH
fI:
	eN = 0
	Lv = m.G1
	if Lv == 2 {
		goto lJ
	}
	ni = t
	cU = 10
	h1 = eN
	tP = eN
	h2 = eN
	h3 = eN
lK:
	LG = m.G1
	if LG == 2 {
		goto lL
	}
	eO = eN
lM:
	LN = m.G1
	if LN == 0 {
		goto lN
	}
	h5 = ni
	bm = tP
lO:
	LP = m.G1
	tQ = 0
	if base.B2i32(LP == tQ)|base.B2i32(eO == tQ) != 0 {
		goto lP
	}
	tR = h5
lQ:
	LS = m.G1
	if LS == 0 {
		goto lR
	}
	h6 = tR
lS:
	LU = m.G1
	if base.B2i32(LU == 0)|base.B2i32(eO == 1) != 0 {
		goto lT
	}
lU:
	LW = m.G1
	if LW == 0 {
		goto lV
	}
	h7 = h6
	h8 = h2
	h9 = h3
lW:
	L0 = m.G1
	if base.B2i32(L0 == 0)|base.B2i32(eO == 2) != 0 {
		goto lX
	}
	eP = h7
lY:
	L9 = m.G1
	if L9 != 0 {
		goto lZ
	}
	nk = base.B2i32(h1 == 0)
l0:
	Ma = m.G1
	if Ma == 0 {
		goto l1
	}
	ia = eP
l2:
	Mc = m.G1
	if base.B2i32(Mc == 0)|base.B2i32(eO == 3) != 0 {
		goto l3
	}
l4:
	Me = m.G1
	if Me == 0 {
		goto l5
	}
	ib = ia
as:
	Mf = m.G1
	if Mf == 0 {
		goto l6
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Mp = m.G1
	if Mp == 1 {
		e = eM
		f = x
		g = eK
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 27
		goto a
	}
	ii = tX
	goto fJ
lJ:
	Lw = m.G2
	Lx = m.G2
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	*(*int32)(unsafe.Add(a, uint32(Lw))) = Ly - 24
	Lz = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(Lz)))
	LA = *(*int32)(unsafe.Add(a, uint32(cT)))
	LB = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	LC = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	LD = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	LE = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	LF = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	ni = LA
	cU = LF
	h1 = LB
	tP = LC
	h2 = LD
	h3 = LE
	goto lK
A:
	Mg = m.G2
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	*(*int32)(unsafe.Add(a, uint32(Mh))) = ih
	Mi = m.G2
	Mj = m.G2
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)))
	*(*int32)(unsafe.Add(a, uint32(Mi))) = Mk + 4
	Ml = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ic
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = ie
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = ig
	Mm = m.G2
	Mn = m.G2
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)))
	*(*int32)(unsafe.Add(a, uint32(Mm))) = Mo + 24
	tX = 0
	goto at
lL:
	LH = m.G2
	LI = m.G2
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	*(*int32)(unsafe.Add(a, uint32(LH))) = LJ - 4
	LK = m.G2
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	LM = *(*int32)(unsafe.Add(a, uint32(LL)))
	eO = LM
	goto lM
lN:
	LO = m.G0
	h4 = LO - 16
	m.G0 = h4
	*(*int32)(unsafe.Add(a, uint32(h4)+12)) = ni
	h5 = h4 + 12
	bm = h4
	goto lO
lP:
	m.StepsLeft = b - 1
	LQ = Fn7605(m, h5)
	a = m.M
	b = m.StepsLeft
	LR = m.G1
	if LR == 1 {
		ic = h5
		id = cU
		ie = h2
		ig = h3
		ih = 0
		goto A
	}
	tR = LQ
	goto lQ
lR:
	LT = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	h6 = LT
	goto lS
lT:
	m.StepsLeft = b - 1
	Fn7609(m, h6)
	a = m.M
	b = m.StepsLeft
	tS = 1
	LV = m.G1
	if LV == tS {
		ic = h6
		id = cU
		ie = h2
		ig = h3
		ih = tS
		goto A
	}
	goto lU
lV:
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	tT = nj + 16
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+1)))
	if LX&32 != 0 {
		goto l7
	}
	tU = tT
l8:
	if h1 != 0 {
		goto l9
	}
	tV = bm + 8
ma:
	LZ = *(*int32)(unsafe.Add(a, uint32(nj+12)))
	h7 = LZ
	h8 = tU
	h9 = tV
	goto lW
l7:
	LY = *(*int32)(unsafe.Add(a, uint32(tT)))
	tU = LY
	goto l8
l9:
	tV = 0
	goto ma
lX:
	m.StepsLeft = b - 1
	L2 = Fn3280(m, h8, h7, h9, 0, cU, 7)
	a = m.M
	b = m.StepsLeft
	L6 = m.G1
	if L6 == 1 {
		ic = h7
		id = cU
		ie = h8
		ig = h9
		ih = 2
		goto A
	}
	eP = L2
	goto lY
lZ:
	nk = cU
	goto l0
l1:
	if nk != 0 {
		ib = eP
		goto as
	}
	if eP != 2 {
		ib = eP
		goto as
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ia = Mb
	goto l2
l3:
	m.StepsLeft = b - 1
	Fn3285(m, ia)
	a = m.M
	b = m.StepsLeft
	Md = m.G1
	if Md == 1 {
		ic = ia
		id = nk
		ie = h8
		ig = h9
		ih = 3
		goto A
	}
	goto l4
l5:
	base.Wasm_trap_unreachable()
	for {
	}
l6:
	m.G0 = bm + 16
	if ib == 2 {
		goto mb
	}
	tW = ib
mc:
	tX = tW
	goto at
mb:
	tW = 1
	goto mc
fK:
	m.StepsLeft = b - 1
	Mr = Fn4774(m, c, eM, ii)
	a = m.M
	b = m.StepsLeft
	Ms = m.G1
	if Ms == 1 {
		e = eM
		f = x
		g = ii
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 28
		goto a
	}
	tY = Mr
	goto fL
fN:
	ij = tZ
	goto fO
fP:
	if ij != 0 {
		ub = ij
		eW = eQ
		goto f1
	}
	Mv = *(*int32)(unsafe.Add(a, _consts[10]))
	eR = Mv
	goto fQ
fR:
	t0 = Mw
	goto fS
fT:
	Mx = m.G1
	if base.B2i32(Mx == 0)|base.B2i32(d == 29) != 0 {
		goto md
	}
	nl = eR
me:
	MA = m.G1
	if MA == 0 {
		goto mf
	}
mg:
	nm = nl
	goto fU
md:
	m.StepsLeft = b - 1
	My = Fn7938(m, 16908227, 3)
	a = m.M
	b = m.StepsLeft
	Mz = m.G1
	if Mz == 1 {
		e = eR
		f = x
		g = eQ
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 29
		goto a
	}
	nl = My
	goto me
mf:
	*(*int32)(unsafe.Add(a, _consts[10])) = nl
	goto mg
fV:
	m.StepsLeft = b - 1
	MC = Fn7944(m, nm)
	a = m.M
	b = m.StepsLeft
	eS = MC
	goto fW
fX:
	eT = 0
	ME = m.G1
	if ME == 2 {
		goto mh
	}
	nn = u
	cX = 10
	ik = eT
	t1 = eT
	il = eT
	im = eT
mi:
	MP = m.G1
	if MP == 2 {
		goto mj
	}
	eU = eT
mk:
	MW = m.G1
	if MW == 0 {
		goto ml
	}
	io = nn
	bn = t1
mm:
	MY = m.G1
	t2 = 0
	if base.B2i32(MY == t2)|base.B2i32(eU == t2) != 0 {
		goto mn
	}
	t3 = io
mo:
	M1 = m.G1
	if M1 == 0 {
		goto mp
	}
	ip = t3
mq:
	M3 = m.G1
	if base.B2i32(M3 == 0)|base.B2i32(eU == 1) != 0 {
		goto mr
	}
ms:
	M5 = m.G1
	if M5 == 0 {
		goto mt
	}
	iq = ip
	ir = il
	is = im
mu:
	M9 = m.G1
	if base.B2i32(M9 == 0)|base.B2i32(eU == 2) != 0 {
		goto mv
	}
	eV = iq
mw:
	Nc = m.G1
	if Nc != 0 {
		goto mx
	}
	np = base.B2i32(ik == 0)
my:
	Nd = m.G1
	if Nd == 0 {
		goto mz
	}
	it = eV
mA:
	Nf = m.G1
	if base.B2i32(Nf == 0)|base.B2i32(eU == 3) != 0 {
		goto mB
	}
mC:
	Nh = m.G1
	if Nh == 0 {
		goto mD
	}
	iu = it
au:
	Ni = m.G1
	if Ni == 0 {
		goto mE
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Ns = m.G1
	if Ns == 1 {
		e = eS
		f = x
		g = eQ
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 30
		goto a
	}
	iA = t9
	goto fY
mh:
	MF = m.G2
	MG = m.G2
	MH = *(*int32)(unsafe.Add(a, uint32(MG)))
	*(*int32)(unsafe.Add(a, uint32(MF))) = MH - 24
	MI = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(MI)))
	MJ = *(*int32)(unsafe.Add(a, uint32(cW)))
	MK = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	ML = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	MM = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	MN = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	MO = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	nn = MJ
	cX = MO
	ik = MK
	t1 = ML
	il = MM
	im = MN
	goto mi
B:
	Nj = m.G2
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)))
	*(*int32)(unsafe.Add(a, uint32(Nk))) = iz
	Nl = m.G2
	Nm = m.G2
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = Nn + 4
	No = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(No)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = iv
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = ik
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = ix
	*(*int32)(unsafe.Add(a, uint32(cY)+20)) = iy
	Np = m.G2
	Nq = m.G2
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)))
	*(*int32)(unsafe.Add(a, uint32(Np))) = Nr + 24
	t9 = 0
	goto av
mj:
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS - 4
	MT = m.G2
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	eU = MV
	goto mk
ml:
	MX = m.G0
	in = MX - 16
	m.G0 = in
	*(*int32)(unsafe.Add(a, uint32(in)+12)) = nn
	io = in + 12
	bn = in
	goto mm
mn:
	m.StepsLeft = b - 1
	MZ = Fn7605(m, io)
	a = m.M
	b = m.StepsLeft
	M0 = m.G1
	if M0 == 1 {
		iv = io
		iw = cX
		ix = il
		iy = im
		iz = 0
		goto B
	}
	t3 = MZ
	goto mo
mp:
	M2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ip = M2
	goto mq
mr:
	m.StepsLeft = b - 1
	Fn7609(m, ip)
	a = m.M
	b = m.StepsLeft
	t4 = 1
	M4 = m.G1
	if M4 == t4 {
		iv = ip
		iw = cX
		ix = il
		iy = im
		iz = t4
		goto B
	}
	goto ms
mt:
	no = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	t5 = no + 16
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(no)+1)))
	if M6&32 != 0 {
		goto mF
	}
	t6 = t5
mG:
	if ik != 0 {
		goto mH
	}
	t7 = bn + 8
mI:
	M8 = *(*int32)(unsafe.Add(a, uint32(no+12)))
	iq = M8
	ir = t6
	is = t7
	goto mu
mF:
	M7 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = M7
	goto mG
mH:
	t7 = 0
	goto mI
mv:
	m.StepsLeft = b - 1
	Na = Fn3280(m, ir, iq, is, 0, cX, 7)
	a = m.M
	b = m.StepsLeft
	Nb = m.G1
	if Nb == 1 {
		iv = iq
		iw = cX
		ix = ir
		iy = is
		iz = 2
		goto B
	}
	eV = Na
	goto mw
mx:
	np = cX
	goto my
mz:
	if np != 0 {
		iu = eV
		goto au
	}
	if eV != 2 {
		iu = eV
		goto au
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	it = Ne
	goto mA
mB:
	m.StepsLeft = b - 1
	Fn3285(m, it)
	a = m.M
	b = m.StepsLeft
	Ng = m.G1
	if Ng == 1 {
		iv = it
		iw = np
		ix = ir
		iy = is
		iz = 3
		goto B
	}
	goto mC
mD:
	base.Wasm_trap_unreachable()
	for {
	}
mE:
	m.G0 = bn + 16
	if iu == 2 {
		goto mJ
	}
	t8 = iu
mK:
	t9 = t8
	goto av
mJ:
	t8 = 1
	goto mK
fZ:
	m.StepsLeft = b - 1
	Nu = Fn4774(m, c, eS, iA)
	a = m.M
	b = m.StepsLeft
	Nv = m.G1
	if Nv == 1 {
		e = eS
		f = x
		g = iA
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 31
		goto a
	}
	ua = Nu
	goto f0
f2:
	iB = ub
	goto f3
f4:
	if iB != 0 {
		nw = iB
		c2 = eW
		goto gg
	}
	Ny = *(*int32)(unsafe.Add(a, _consts[11]))
	eX = Ny
	goto f5
f6:
	uc = Nz
	goto f7
f8:
	NA = m.G1
	if base.B2i32(NA == 0)|base.B2i32(d == 32) != 0 {
		goto mL
	}
	nq = eX
mM:
	ND = m.G1
	if ND == 0 {
		goto mN
	}
mO:
	nr = nq
	goto f9
mL:
	m.StepsLeft = b - 1
	NB = Fn7938(m, 16840781, 12)
	a = m.M
	b = m.StepsLeft
	NC = m.G1
	if NC == 1 {
		e = eX
		f = x
		g = eW
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 32
		goto a
	}
	nq = NB
	goto mM
mN:
	*(*int32)(unsafe.Add(a, _consts[11])) = nq
	goto mO
ga:
	m.StepsLeft = b - 1
	NF = Fn7944(m, nr)
	a = m.M
	b = m.StepsLeft
	eY = NF
	goto gb
gc:
	eZ = 0
	NH = m.G1
	if NH == 2 {
		goto mP
	}
	cZ = v
	ns = eZ
	ud = eZ
	nt = eZ
	nu = eZ
mQ:
	NR = m.G1
	if NR == 2 {
		goto mR
	}
	c0 = eZ
mS:
	NY = m.G1
	if NY == 0 {
		goto mT
	}
	e1 = ud
mU:
	N0 = m.G1
	uf = 0
	if base.B2i32(N0 == uf)|base.B2i32(c0 == uf) != 0 {
		goto mV
	}
	c1 = nt
mW:
	N3 = m.G1
	if N3 == 0 {
		goto mX
	}
	e2 = ns
mY:
	N5 = m.G1
	if e2 != 0 {
		goto mZ
	}
	uh = 1
m0:
	if uh != 0 {
		goto m1
	}
	e3 = e2
m2:
	Oa = m.G1
	if Oa != 0 {
		goto m3
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	e4 = uj
	uk = base.B2i32(uj+1073741824 < 0)
m4:
	Ob = m.G1
	if uk|Ob == 0 {
		goto m5
	}
	Oc = m.G1
	if base.B2i32(Oc == 0)|base.B2i32(c0 == 2) != 0 {
		goto m6
	}
	um = e4
m7:
	iC = um
m8:
	Of = m.G1
	if Of == 0 {
		goto m9
	}
na:
	Og = m.G1
	if base.B2i32(Og == 0)|base.B2i32(c0 == 3) != 0 {
		goto nb
	}
	iD = iC
nc:
	Oj = m.G1
	if base.B2i32(Oj == 0)|base.B2i32(c0 == 4) != 0 {
		goto nd
	}
	uo = iD
ne:
	Om = m.G1
	if Om == 0 {
		goto nf
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Ow = m.G1
	if Ow == 1 {
		e = eY
		f = x
		g = eW
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 33
		goto a
	}
	iE = up
	goto gd
mP:
	NI = m.G2
	NJ = m.G2
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NK - 20
	NL = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(NL)))
	NM = *(*int32)(unsafe.Add(a, uint32(e0)))
	NN = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	NO = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	NP = *(*int32)(unsafe.Add(a, uint32(e0)+16))
	NQ = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	cZ = NM
	ns = NQ
	ud = NN
	nt = NO
	nu = NP
	goto mQ
k:
	On = m.G2
	Oo = *(*int32)(unsafe.Add(a, uint32(On)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = e8
	Op = m.G2
	Oq = m.G2
	Or = *(*int32)(unsafe.Add(a, uint32(Oq)))
	*(*int32)(unsafe.Add(a, uint32(Op))) = Or + 4
	Os = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(Os)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = e5
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+16)) = nu
	Ot = m.G2
	Ou = m.G2
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	*(*int32)(unsafe.Add(a, uint32(Ot))) = Ov + 20
	up = 0
	goto aw
mR:
	NS = m.G2
	NT = m.G2
	NU = *(*int32)(unsafe.Add(a, uint32(NT)))
	*(*int32)(unsafe.Add(a, uint32(NS))) = NU - 4
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)))
	c0 = NX
	goto mS
mT:
	NZ = m.G0
	ue = NZ - 16
	m.G0 = ue
	e1 = ue
	goto mU
mV:
	ug = 0
	m.StepsLeft = b - 1
	N1 = Fn3286(m, cZ, 10, ug)
	a = m.M
	b = m.StepsLeft
	N2 = m.G1
	if N2 == 1 {
		e5 = cZ
		e6 = ns
		e7 = nt
		e8 = ug
		goto k
	}
	c1 = N1
	goto mW
mX:
	N4 = *(*int32)(unsafe.Add(a, _consts[12]))
	e2 = N4
	goto mY
mZ:
	uh = N5
	goto m0
m1:
	N6 = m.G1
	if base.B2i32(N6 == 0)|base.B2i32(c0 == 1) != 0 {
		goto ng
	}
	nv = e2
nh:
	N9 = m.G1
	if N9 == 0 {
		goto ni
	}
nj:
	e3 = nv
	goto m2
ng:
	m.StepsLeft = b - 1
	N7 = Fn7938(m, 16957751, 2)
	a = m.M
	b = m.StepsLeft
	ui = 1
	N8 = m.G1
	if N8 == ui {
		e5 = cZ
		e6 = e2
		e7 = c1
		e8 = ui
		goto k
	}
	nv = N7
	goto nh
ni:
	*(*int32)(unsafe.Add(a, _consts[12])) = nv
	goto nj
m3:
	e4 = cZ
	uk = nu
	goto m4
m5:
	ul = 1
	iC = e4<<(uint(ul)%32) | ul
	goto m8
m6:
	m.StepsLeft = b - 1
	Od = Fn3268(m, e4)
	a = m.M
	b = m.StepsLeft
	Oe = m.G1
	if Oe == 1 {
		e5 = e4
		e6 = e3
		e7 = c1
		e8 = 2
		goto k
	}
	um = Od
	goto m7
m9:
	*(*int32)(unsafe.Add(a, uint32(e1))) = iC
	goto na
nb:
	un = 1
	m.StepsLeft = b - 1
	Oh = Fn8624(m, 21, e3, un, e1)
	a = m.M
	b = m.StepsLeft
	Oi = m.G1
	if Oi == un {
		e5 = iC
		e6 = e3
		e7 = c1
		e8 = 3
		goto k
	}
	iD = Oh
	goto nc
nd:
	m.StepsLeft = b - 1
	Ok = Fn6902(m, c1, iD)
	a = m.M
	b = m.StepsLeft
	Ol = m.G1
	if Ol == 1 {
		e5 = iD
		e6 = e3
		e7 = c1
		e8 = 4
		goto k
	}
	uo = Ok
	goto ne
nf:
	m.G0 = e1 + 16
	up = uo
	goto aw
ge:
	m.StepsLeft = b - 1
	Oy = Fn4774(m, c, eY, iE)
	a = m.M
	b = m.StepsLeft
	Oz = m.G1
	if Oz == 1 {
		e = eY
		f = x
		g = iE
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 34
		goto a
	}
	uq = Oy
	goto gf
gh:
	if x == 2 {
		bP = nw
		bQ = x
		bR = c2
		bS = w
		bT = t
		bU = B
		bV = u
		bW = y
		bX = v
		goto b
	}
	OB = *(*int32)(unsafe.Add(a, _consts[13]))
	fa = OB
	goto gi
gj:
	ur = OC
	goto gk
gl:
	OD = m.G1
	if base.B2i32(OD == 0)|base.B2i32(d == 35) != 0 {
		goto nk
	}
	nx = fa
nl:
	OG = m.G1
	if OG == 0 {
		goto nm
	}
nn:
	ny = nx
	goto gm
nk:
	m.StepsLeft = b - 1
	OE = Fn7938(m, 16875793, 4)
	a = m.M
	b = m.StepsLeft
	OF = m.G1
	if OF == 1 {
		e = fa
		f = x
		g = c2
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 35
		goto a
	}
	nx = OE
	goto nl
nm:
	*(*int32)(unsafe.Add(a, _consts[13])) = nx
	goto nn
gn:
	m.StepsLeft = b - 1
	OI = Fn7944(m, ny)
	a = m.M
	b = m.StepsLeft
	iF = OI
	goto gp
gq:
	m.StepsLeft = b - 1
	OK = Fn4774(m, c, iF, x)
	a = m.M
	b = m.StepsLeft
	OL = m.G1
	if OL == 1 {
		e = iF
		f = x
		g = c2
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 36
		goto a
	}
	us = OK
	goto gr
gs:
	ON = *(*int32)(unsafe.Add(a, _consts[14]))
	fb = ON
	goto gt
gu:
	ut = OO
	goto gv
gw:
	OP = m.G1
	if base.B2i32(OP == 0)|base.B2i32(d == 37) != 0 {
		goto no
	}
	nz = fb
np:
	OS = m.G1
	if OS == 0 {
		goto nq
	}
nr:
	nA = nz
	goto gx
no:
	m.StepsLeft = b - 1
	OQ = Fn7938(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	OR = m.G1
	if OR == 1 {
		e = fb
		f = x
		g = c2
		h = w
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 37
		goto a
	}
	nz = OQ
	goto np
nq:
	*(*int32)(unsafe.Add(a, _consts[14])) = nz
	goto nr
gy:
	m.StepsLeft = b - 1
	OU = Fn7944(m, nA)
	a = m.M
	b = m.StepsLeft
	c3 = OU
	iG = F + 44
	bo = F + 40
	goto gz
gA:
	m.StepsLeft = b - 1
	OW = Fn416(m, x, iG, bo)
	a = m.M
	b = m.StepsLeft
	OX = m.G1
	if OX == 1 {
		e = c3
		f = x
		g = iG
		h = bo
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 38
		goto a
	}
	c4 = OW
	goto gB
gC:
	OZ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	c5 = base.B2i32(OZ == 0)
	goto gD
gE:
	uu = O0
	goto gF
gG:
	O1 = m.G1
	if base.B2i32(O1 == 0)|base.B2i32(d == 39) != 0 {
		goto ns
	}
nt:
	goto gH
ns:
	uv = 1
	m.StepsLeft = b - 1
	Fn4003(m, uv, 16843621, 0)
	a = m.M
	b = m.StepsLeft
	O2 = m.G1
	if O2 == uv {
		e = c3
		f = c4
		g = c5
		h = bo
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 39
		goto a
	}
	goto nt
gI:
	m.StepsLeft = b - 1
	O4 = Fn4774(m, c, c3, c4)
	a = m.M
	b = m.StepsLeft
	O5 = m.G1
	if O5 == 1 {
		e = c3
		f = c4
		g = c5
		h = bo
		i = t
		j = c
		k = B
		l = u
		n = y
		o = v
		p = 40
		goto a
	}
	nB = O4
	goto gJ
bD:
	O8 = *(*int32)(unsafe.Add(a, _consts[15]))
	c6 = base.B2i32(O8 != 2)
	goto bE
bF:
	ux = O9
	goto bG
bH:
	uy = 1
	m.StepsLeft = b - 1
	Pb = Fn6972(m, 17210320, 65, uy)
	a = m.M
	b = m.StepsLeft
	Pc = m.G1
	if Pc == uy {
		e = ap
		f = c6
		g = iH
		h = fc
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 41
		goto a
	}
	aV = Pb
	goto bI
bJ:
	m.StepsLeft = b - 1
	Pe = Fn6076(m, aV)
	a = m.M
	b = m.StepsLeft
	Pf = m.G1
	if Pf == 1 {
		e = ap
		f = c6
		g = aV
		h = fc
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 42
		goto a
	}
	uz = Pe
	goto bK
bL:
	Ph = 18683068
	iI = *(*int32)(unsafe.Add(a, _consts[15]))
	if iI == 2 {
		goto nu
	}
	iJ = iI
nv:
	*(*int32)(unsafe.Add(a, _consts[15])) = iJ
	uA = base.B2i32(iI != 2)
	if iI != 2 {
		nE = uA
		nF = aV
		iK = iJ
		goto P
	}
	nC = uA
	nD = iJ
	goto bM
nu:
	iJ = aV
	goto nv
bN:
	Pj = m.G1
	if Pj == 2 {
		goto nw
	}
	fd = aV
nx:
	Pq = m.G1
	if Pq == 2 {
		goto ny
	}
	uB = 0
nz:
	Px = m.G1
	if Px == 0 {
		goto nA
	}
nB:
	Py = m.G1
	uC = 0
	if base.B2i32(Py == uC)|base.B2i32(uB == uC) != 0 {
		goto nC
	}
C:
	PK = m.G1
	if PK == 1 {
		e = ap
		f = nC
		g = aV
		h = nD
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 43
		goto a
	}
	goto bO
nw:
	Pk = m.G2
	Pl = m.G2
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)))
	*(*int32)(unsafe.Add(a, uint32(Pk))) = Pm - 4
	Pn = m.G2
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)))
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	fd = Pp
	goto nx
nD:
	PA = m.G2
	PB = *(*int32)(unsafe.Add(a, uint32(PA)))
	*(*int32)(unsafe.Add(a, uint32(PB))) = 0
	PC = m.G2
	PD = m.G2
	PE = *(*int32)(unsafe.Add(a, uint32(PD)))
	uD = 4
	*(*int32)(unsafe.Add(a, uint32(PC))) = PE + uD
	PF = m.G2
	PG = *(*int32)(unsafe.Add(a, uint32(PF)))
	*(*int32)(unsafe.Add(a, uint32(PG))) = fd
	PH = m.G2
	PI = m.G2
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	*(*int32)(unsafe.Add(a, uint32(PH))) = PJ + uD
	goto C
ny:
	Pr = m.G2
	Ps = m.G2
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
	*(*int32)(unsafe.Add(a, uint32(Pr))) = Pt - 4
	Pu = m.G2
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)))
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	uB = Pw
	goto nz
nA:
	if fd == 0 {
		goto C
	}
	if fd&3 != 0 {
		goto C
	}
	goto nB
nC:
	m.StepsLeft = b - 1
	Fn8805(m, fd)
	a = m.M
	b = m.StepsLeft
	Pz = m.G1
	if Pz == 1 {
		goto nD
	}
	goto C
bP:
	PM = *(*int32)(unsafe.Add(a, _consts[15]))
	PN = *(*int32)(unsafe.Add(a, _consts[3]))
	fe = PN
	ff = PM
	goto bQ
bR:
	uE = PO
	goto bS
bT:
	PP = m.G1
	if base.B2i32(PP == 0)|base.B2i32(d == 44) != 0 {
		goto nE
	}
	nG = fe
nF:
	PS = m.G1
	if PS == 0 {
		goto nG
	}
nH:
	iL = nG
	goto bU
nE:
	m.StepsLeft = b - 1
	PQ = Fn7938(m, 16857853, 5)
	a = m.M
	b = m.StepsLeft
	PR = m.G1
	if PR == 1 {
		e = ap
		f = fe
		g = ff
		h = iK
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 44
		goto a
	}
	nG = PQ
	goto nF
nG:
	*(*int32)(unsafe.Add(a, _consts[3])) = nG
	goto nH
bV:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ap
	av = F + 16
	goto bW
bX:
	uF = 1
	m.StepsLeft = b - 1
	PV = Fn8624(m, ff, iL, uF, av)
	a = m.M
	b = m.StepsLeft
	PW = m.G1
	if PW == uF {
		e = ap
		f = iL
		g = ff
		h = av
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 45
		goto a
	}
	aj = PV
	goto bY
bZ:
	aW = ff
	goto b0
b1:
	uG = PX
	goto b2
b3:
	PZ = m.G1
	if base.B2i32(PZ == 0)|base.B2i32(d == 46) != 0 {
		goto nI
	}
	aI = aG
nJ:
	QH = m.G1
	if base.B2i32(QH == 0)|base.B2i32(d == 47) != 0 {
		goto nK
	}
	A = au
nL:
	Rp = m.G1
	if base.B2i32(Rp == 0)|base.B2i32(d == 48) != 0 {
		goto nM
	}
	ag = ap
nN:
	R7 = m.G1
	if base.B2i32(R7 == 0)|base.B2i32(d == 49) != 0 {
		goto nO
	}
	K = aW
nP:
	SP = m.G1
	if base.B2i32(SP == 0)|base.B2i32(d == 50) != 0 {
		goto nQ
	}
	C = aj
nR:
	Tx = m.G1
	if Tx == 0 {
		goto nS
	}
	fg = av
nT:
	Tz = m.G1
	if fg != 0 {
		goto nU
	}
	wf = 1
nV:
	if wf != 0 {
		goto nW
	}
	ow = fg
nX:
	TE = m.G1
	if TE == 0 {
		goto nY
	}
	fh = ow
nZ:
	TG = m.G1
	if base.B2i32(TG == 0)|base.B2i32(d == 52) != 0 {
		goto n0
	}
	dz = aI
n1:
	Uw = m.G1
	if base.B2i32(Uw == 0)|base.B2i32(d == 53) != 0 {
		goto n2
	}
	wp = fh
n3:
	Uz = m.G1
	if Uz == 0 {
		goto n4
	}
	fl = wp
n5:
	UB = m.G1
	if fl != 0 {
		goto n6
	}
	wq = 1
n7:
	if wq != 0 {
		goto n8
	}
	oB = fl
n9:
	UG = m.G1
	if UG == 0 {
		goto oa
	}
	fm = oB
ob:
	UI = m.G1
	if base.B2i32(UI == 0)|base.B2i32(d == 55) != 0 {
		goto oc
	}
	H = dz
od:
	Vy = m.G1
	if base.B2i32(Vy == 0)|base.B2i32(d == 56) != 0 {
		goto oe
	}
	wA = fm
of:
	VB = m.G1
	if VB != 0 {
		goto og
	}
	jH = base.B2i32(ag == 2)
oh:
	VC = m.G1
	if VC == 0 {
		goto oi
	}
	fq = jH
oj:
	VE = m.G1
	if fq != 0 {
		goto ok
	}
	wB = 1
ol:
	if wB != 0 {
		goto om
	}
	oG = fq
on:
	VJ = m.G1
	if VJ == 0 {
		goto oo
	}
	fr = oG
op:
	VL = m.G1
	if base.B2i32(VL == 0)|base.B2i32(d == 58) != 0 {
		goto oq
	}
	jY = ag
or:
	WB = m.G1
	if base.B2i32(WB == 0)|base.B2i32(d == 59) != 0 {
		goto os
	}
	wL = jY
ot:
	wM = wL
	aN = fr
ou:
	WE = m.G1
	if WE != 0 {
		goto ov
	}
	jZ = base.B2i32(K == 2)
ow:
	WF = m.G1
	if WF == 0 {
		goto ox
	}
	fv = jZ
oy:
	WH = m.G1
	if fv != 0 {
		goto oz
	}
	wN = 1
oA:
	if wN != 0 {
		goto oB
	}
	oL = fv
oC:
	WM = m.G1
	if WM == 0 {
		goto oD
	}
	fw = oL
oE:
	WO = m.G1
	if base.B2i32(WO == 0)|base.B2i32(d == 61) != 0 {
		goto oF
	}
	j2 = K
oG:
	XF = m.G1
	if base.B2i32(XF == 0)|base.B2i32(d == 62) != 0 {
		goto oH
	}
	w1 = fw
oI:
	oQ = w1
	dJ = j2
oJ:
	XI = m.G1
	if XI == 0 {
		goto oK
	}
	fI = oQ
oL:
	XK = m.G1
	if fI != 0 {
		goto oM
	}
	w2 = 1
oN:
	if w2 != 0 {
		goto oO
	}
	oS = fI
oP:
	XP = m.G1
	if XP == 0 {
		goto oQ
	}
	j3 = oS
oR:
	XR = m.G1
	if base.B2i32(XR == 0)|base.B2i32(d == 64) != 0 {
		goto oS
	}
	w3 = j3
oT:
	XU = m.G1
	if XU == 0 {
		goto oU
	}
	fJ = w3
oV:
	XW = m.G1
	if fJ != 0 {
		goto oW
	}
	w4 = 1
oX:
	if w4 != 0 {
		goto oY
	}
	oU = fJ
oZ:
	X1 = m.G1
	if X1 == 0 {
		goto o0
	}
	dK = oU
	j4 = dJ
	bC = aN
o1:
	X3 = m.G1
	if base.B2i32(X3 == 0)|base.B2i32(d == 66) != 0 {
		goto o2
	}
	dL = C
o3:
	X6 = m.G1
	if X6 == 0 {
		goto o4
	}
	dM = j4
o5:
	X8 = m.G1
	if dM != 0 {
		goto o6
	}
	w5 = 1
o7:
	if w5 != 0 {
		goto o8
	}
o9:
	Yb = m.G1
	if base.B2i32(Yb == 0)|base.B2i32(d == 68) != 0 {
		goto pa
	}
	oV = dK
pb:
	Ye = m.G1
	if Ye == 0 {
		bP = oV
		bQ = dL
		bR = dM
		bS = bC
		bT = H
		bU = q
		bV = A
		bW = r
		bX = s
		goto b
	}
	aX = oV
	w7 = dL
	j5 = dM
	fK = bC
	aq = H
	z = A
	goto b4
nI:
	nH = 0
	P0 = m.G1
	if P0 == 2 {
		goto pc
	}
	aH = 1
	W = aj
	uH = nH
	uI = nH
pd:
	P9 = m.G1
	if P9 == 2 {
		goto pe
	}
	nI = nH
pf:
	Qg = m.G1
	if Qg == 0 {
		goto pg
	}
	c7 = uH
	bp = uI
ph:
	Qh = m.G1
	if Qh == 0 {
		goto pi
	}
	iN = aH
	iO = W
	nP = c7
	iP = bp
pj:
	Qo = m.G1
	uN = 0
	if base.B2i32(Qo == uN)|base.B2i32(nI == uN) != 0 {
		goto pk
	}
	uO = nP
pl:
	c9 = iN
	da = iO
	bq = uO
	db = iP
l:
	Qr = m.G1
	if Qr == 0 {
		goto pm
	}
	uP = c9
	uQ = da
	uR = bq
	uS = db
pn:
	Qs = m.G1
	if Qs == 0 {
		goto po
	}
	nQ = uP
pp:
	Qu = m.G1
	if base.B2i32(Qu == 0)|base.B2i32(nI == 1) != 0 {
		goto pq
	}
pr:
	Qw = m.G1
	if Qw == 0 {
		goto ps
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	QG = m.G1
	if QG == 1 {
		e = ap
		f = aj
		g = aW
		h = av
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 46
		goto a
	}
	aI = uZ
	goto nJ
pc:
	P1 = m.G2
	P2 = m.G2
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)))
	*(*int32)(unsafe.Add(a, uint32(P1))) = P3 - 16
	P4 = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(P4)))
	P5 = *(*int32)(unsafe.Add(a, uint32(iM)))
	P6 = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	P7 = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	P8 = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	aH = P5
	W = P8
	uH = P6
	uI = P7
	goto pd
ay:
	Qx = m.G2
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)))
	*(*int32)(unsafe.Add(a, uint32(Qy))) = uY
	Qz = m.G2
	QA = m.G2
	QB = *(*int32)(unsafe.Add(a, uint32(QA)))
	*(*int32)(unsafe.Add(a, uint32(Qz))) = QB + 4
	QC = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = uU
	*(*int32)(unsafe.Add(a, uint32(iQ)+4)) = uV
	*(*int32)(unsafe.Add(a, uint32(iQ)+8)) = uW
	*(*int32)(unsafe.Add(a, uint32(iQ)+12)) = uX
	QD = m.G2
	QE = m.G2
	QF = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(QD))) = QF + 16
	uZ = 0
	goto ax
pe:
	Qa = m.G2
	Qb = m.G2
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)))
	*(*int32)(unsafe.Add(a, uint32(Qa))) = Qc - 4
	Qd = m.G2
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)))
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)))
	nI = Qf
	goto pf
pg:
	uJ = 2
	c7 = uJ
	bp = base.B2i32(W == uJ)
	goto ph
pi:
	if bp != 0 {
		c9 = aH
		da = W
		bq = c7
		db = bp
		goto l
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if Qi == 0 {
		uP = aH
		uQ = W
		uR = c7
		uS = bp
		goto pn
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if nJ <= aH {
		c9 = aH
		da = W
		bq = c7
		db = bp
		goto l
	}
	if aH < 0 {
		goto pt
	}
	c8 = aH
pu:
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if Qj&32 == 0 {
		goto pv
	}
	uM = 2
	Qk = *(*int32)(unsafe.Add(a, uint32(W+44)))
	nM = *(*int32)(unsafe.Add(a, uint32(Qk+c8<<(uint(uM)%32))))
	if nM == -1 {
		c9 = c8
		da = W
		bq = uM
		db = nM
		goto l
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(W+48)))
	nN = nM
	nO = Ql
pw:
	Qm = *(*int32)(unsafe.Add(a, uint32(W+12)))
	Qn = *(*int32)(unsafe.Add(a, uint32(nO+c8<<2)))
	iN = Qn - nN
	iO = Qm
	nP = nO
	iP = nN
	goto pj
pt:
	nK = aH + nJ
	if nK <= 0 {
		c9 = nK
		da = W
		bq = c7
		db = bp
		goto l
	}
	c8 = nK
	goto pu
pv:
	uK = 2
	uL = W + 36
	nL = *(*int32)(unsafe.Add(a, uint32(uL+c8<<(uint(uK)%32))))
	if nL == -1 {
		c9 = c8
		da = W
		bq = uK
		db = nL
		goto l
	}
	nN = nL
	nO = uL + nJ<<2
	goto pw
pk:
	m.StepsLeft = b - 1
	Qp = Fn7620(m, iO, iP, iN)
	a = m.M
	b = m.StepsLeft
	Qq = m.G1
	if Qq == 1 {
		uU = iN
		uV = iO
		uW = nP
		uX = iP
		uY = 0
		goto ay
	}
	uO = Qp
	goto pl
pm:
	uZ = bq
	goto ax
po:
	Qt = *(*int32)(unsafe.Add(a, _consts[4]))
	nQ = Qt
	goto pp
pq:
	m.StepsLeft = b - 1
	Fn3992(m, nQ, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	uT = 1
	Qv = m.G1
	if Qv == uT {
		uU = nQ
		uV = uQ
		uW = uR
		uX = uS
		uY = uT
		goto ay
	}
	goto pr
ps:
	base.Wasm_trap_unreachable()
	for {
	}
nK:
	u0 = 2
	nR = 0
	QI = m.G1
	if QI == u0 {
		goto px
	}
	aJ = u0
	X = aj
	u1 = nR
	u2 = nR
py:
	QR = m.G1
	if QR == 2 {
		goto pz
	}
	nS = nR
pA:
	QY = m.G1
	if QY == 0 {
		goto pB
	}
	dc = u1
	br = u2
pC:
	QZ = m.G1
	if QZ == 0 {
		goto pD
	}
	iS = aJ
	iT = X
	nZ = dc
	iU = br
pE:
	Q6 = m.G1
	u7 = 0
	if base.B2i32(Q6 == u7)|base.B2i32(nS == u7) != 0 {
		goto pF
	}
	u8 = nZ
pG:
	de = iS
	df = iT
	bs = u8
	dg = iU
m:
	Q9 = m.G1
	if Q9 == 0 {
		goto pH
	}
	u9 = de
	va = df
	vb = bs
	vc = dg
pI:
	Ra = m.G1
	if Ra == 0 {
		goto pJ
	}
	n0 = u9
pK:
	Rc = m.G1
	if base.B2i32(Rc == 0)|base.B2i32(nS == 1) != 0 {
		goto pL
	}
pM:
	Re = m.G1
	if Re == 0 {
		goto pN
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Ro = m.G1
	if Ro == 1 {
		e = ap
		f = aj
		g = aW
		h = av
		i = aI
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 47
		goto a
	}
	A = vj
	goto nL
px:
	QJ = m.G2
	QK = m.G2
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	*(*int32)(unsafe.Add(a, uint32(QJ))) = QL - 16
	QM = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(QM)))
	QN = *(*int32)(unsafe.Add(a, uint32(iR)))
	QO = *(*int32)(unsafe.Add(a, uint32(iR)+8))
	QP = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	QQ = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	aJ = QN
	X = QQ
	u1 = QO
	u2 = QP
	goto py
aA:
	Rf = m.G2
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)))
	*(*int32)(unsafe.Add(a, uint32(Rg))) = vi
	Rh = m.G2
	Ri = m.G2
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)))
	*(*int32)(unsafe.Add(a, uint32(Rh))) = Rj + 4
	Rk = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(Rk)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = ve
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = vf
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = vg
	*(*int32)(unsafe.Add(a, uint32(iV)+12)) = vh
	Rl = m.G2
	Rm = m.G2
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	*(*int32)(unsafe.Add(a, uint32(Rl))) = Rn + 16
	vj = 0
	goto az
pz:
	QS = m.G2
	QT = m.G2
	QU = *(*int32)(unsafe.Add(a, uint32(QT)))
	*(*int32)(unsafe.Add(a, uint32(QS))) = QU - 4
	QV = m.G2
	QW = *(*int32)(unsafe.Add(a, uint32(QV)))
	QX = *(*int32)(unsafe.Add(a, uint32(QW)))
	nS = QX
	goto pA
pB:
	u3 = 2
	dc = u3
	br = base.B2i32(X == u3)
	goto pC
pD:
	if br != 0 {
		de = aJ
		df = X
		bs = dc
		dg = br
		goto m
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if Q0 == 0 {
		u9 = aJ
		va = X
		vb = dc
		vc = br
		goto pI
	}
	nT = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if nT <= aJ {
		de = aJ
		df = X
		bs = dc
		dg = br
		goto m
	}
	if aJ < 0 {
		goto pO
	}
	dd = aJ
pP:
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if Q1&32 == 0 {
		goto pQ
	}
	u6 = 2
	Q2 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	nW = *(*int32)(unsafe.Add(a, uint32(Q2+dd<<(uint(u6)%32))))
	if nW == -1 {
		de = dd
		df = X
		bs = u6
		dg = nW
		goto m
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(X+48)))
	nX = nW
	nY = Q3
pR:
	Q4 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	Q5 = *(*int32)(unsafe.Add(a, uint32(nY+dd<<2)))
	iS = Q5 - nX
	iT = Q4
	nZ = nY
	iU = nX
	goto pE
pO:
	nU = aJ + nT
	if nU <= 0 {
		de = nU
		df = X
		bs = dc
		dg = br
		goto m
	}
	dd = nU
	goto pP
pQ:
	u4 = 2
	u5 = X + 36
	nV = *(*int32)(unsafe.Add(a, uint32(u5+dd<<(uint(u4)%32))))
	if nV == -1 {
		de = dd
		df = X
		bs = u4
		dg = nV
		goto m
	}
	nX = nV
	nY = u5 + nT<<2
	goto pR
pF:
	m.StepsLeft = b - 1
	Q7 = Fn7620(m, iT, iU, iS)
	a = m.M
	b = m.StepsLeft
	Q8 = m.G1
	if Q8 == 1 {
		ve = iS
		vf = iT
		vg = nZ
		vh = iU
		vi = 0
		goto aA
	}
	u8 = Q7
	goto pG
pH:
	vj = bs
	goto az
pJ:
	Rb = *(*int32)(unsafe.Add(a, _consts[4]))
	n0 = Rb
	goto pK
pL:
	m.StepsLeft = b - 1
	Fn3992(m, n0, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	vd = 1
	Rd = m.G1
	if Rd == vd {
		ve = n0
		vf = va
		vg = vb
		vh = vc
		vi = vd
		goto aA
	}
	goto pM
pN:
	base.Wasm_trap_unreachable()
	for {
	}
nM:
	n1 = 0
	Rq = m.G1
	if Rq == 2 {
		goto pS
	}
	aK = 3
	Y = aj
	vk = n1
	vl = n1
pT:
	Rz = m.G1
	if Rz == 2 {
		goto pU
	}
	n2 = n1
pV:
	RG = m.G1
	if RG == 0 {
		goto pW
	}
	dh = vk
	bt = vl
pX:
	RH = m.G1
	if RH == 0 {
		goto pY
	}
	iX = aK
	iY = Y
	n9 = dh
	iZ = bt
pZ:
	RO = m.G1
	vq = 0
	if base.B2i32(RO == vq)|base.B2i32(n2 == vq) != 0 {
		goto p0
	}
	vr = n9
p1:
	dj = iX
	dk = iY
	bu = vr
	dl = iZ
n:
	RR = m.G1
	if RR == 0 {
		goto p2
	}
	vs = dj
	vt = dk
	vu = bu
	vv = dl
p3:
	RS = m.G1
	if RS == 0 {
		goto p4
	}
	oa = vs
p5:
	RU = m.G1
	if base.B2i32(RU == 0)|base.B2i32(n2 == 1) != 0 {
		goto p6
	}
p7:
	RW = m.G1
	if RW == 0 {
		goto p8
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	R6 = m.G1
	if R6 == 1 {
		e = ap
		f = aj
		g = aW
		h = av
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 48
		goto a
	}
	ag = vC
	goto nN
pS:
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt - 16
	Ru = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rv = *(*int32)(unsafe.Add(a, uint32(iW)))
	Rw = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	Rx = *(*int32)(unsafe.Add(a, uint32(iW)+12))
	Ry = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	aK = Rv
	Y = Ry
	vk = Rw
	vl = Rx
	goto pT
aC:
	RX = m.G2
	RY = *(*int32)(unsafe.Add(a, uint32(RX)))
	*(*int32)(unsafe.Add(a, uint32(RY))) = vB
	RZ = m.G2
	R0 = m.G2
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)))
	*(*int32)(unsafe.Add(a, uint32(RZ))) = R1 + 4
	R2 = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(R2)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = vx
	*(*int32)(unsafe.Add(a, uint32(i0)+4)) = vy
	*(*int32)(unsafe.Add(a, uint32(i0)+8)) = vz
	*(*int32)(unsafe.Add(a, uint32(i0)+12)) = vA
	R3 = m.G2
	R4 = m.G2
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	*(*int32)(unsafe.Add(a, uint32(R3))) = R5 + 16
	vC = 0
	goto aB
pU:
	RA = m.G2
	RB = m.G2
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	*(*int32)(unsafe.Add(a, uint32(RA))) = RC - 4
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	n2 = RF
	goto pV
pW:
	vm = 2
	dh = vm
	bt = base.B2i32(Y == vm)
	goto pX
pY:
	if bt != 0 {
		dj = aK
		dk = Y
		bu = dh
		dl = bt
		goto n
	}
	RI = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if RI == 0 {
		vs = aK
		vt = Y
		vu = dh
		vv = bt
		goto p3
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if n3 <= aK {
		dj = aK
		dk = Y
		bu = dh
		dl = bt
		goto n
	}
	if aK < 0 {
		goto p9
	}
	di = aK
qa:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if RJ&32 == 0 {
		goto qb
	}
	vp = 2
	RK = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	n6 = *(*int32)(unsafe.Add(a, uint32(RK+di<<(uint(vp)%32))))
	if n6 == -1 {
		dj = di
		dk = Y
		bu = vp
		dl = n6
		goto n
	}
	RL = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	n7 = n6
	n8 = RL
qc:
	RM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	RN = *(*int32)(unsafe.Add(a, uint32(n8+di<<2)))
	iX = RN - n7
	iY = RM
	n9 = n8
	iZ = n7
	goto pZ
p9:
	n4 = aK + n3
	if n4 <= 0 {
		dj = n4
		dk = Y
		bu = dh
		dl = bt
		goto n
	}
	di = n4
	goto qa
qb:
	vn = 2
	vo = Y + 36
	n5 = *(*int32)(unsafe.Add(a, uint32(vo+di<<(uint(vn)%32))))
	if n5 == -1 {
		dj = di
		dk = Y
		bu = vn
		dl = n5
		goto n
	}
	n7 = n5
	n8 = vo + n3<<2
	goto qc
p0:
	m.StepsLeft = b - 1
	RP = Fn7620(m, iY, iZ, iX)
	a = m.M
	b = m.StepsLeft
	RQ = m.G1
	if RQ == 1 {
		vx = iX
		vy = iY
		vz = n9
		vA = iZ
		vB = 0
		goto aC
	}
	vr = RP
	goto p1
p2:
	vC = bu
	goto aB
p4:
	RT = *(*int32)(unsafe.Add(a, _consts[4]))
	oa = RT
	goto p5
p6:
	m.StepsLeft = b - 1
	Fn3992(m, oa, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	vw = 1
	RV = m.G1
	if RV == vw {
		vx = oa
		vy = vt
		vz = vu
		vA = vv
		vB = vw
		goto aC
	}
	goto p7
p8:
	base.Wasm_trap_unreachable()
	for {
	}
nO:
	ob = 0
	R8 = m.G1
	if R8 == 2 {
		goto qd
	}
	aL = 4
	Z = aj
	vD = ob
	vE = ob
qe:
	Sh = m.G1
	if Sh == 2 {
		goto qf
	}
	oc = ob
qg:
	So = m.G1
	if So == 0 {
		goto qh
	}
	dm = vD
	bv = vE
qi:
	Sp = m.G1
	if Sp == 0 {
		goto qj
	}
	i2 = aL
	i3 = Z
	oj = dm
	i4 = bv
qk:
	Sw = m.G1
	vJ = 0
	if base.B2i32(Sw == vJ)|base.B2i32(oc == vJ) != 0 {
		goto ql
	}
	vK = oj
qm:
	do = i2
	dp = i3
	bw = vK
	dq = i4
o:
	Sz = m.G1
	if Sz == 0 {
		goto qn
	}
	vL = do
	vM = dp
	vN = bw
	vO = dq
qo:
	SA = m.G1
	if SA == 0 {
		goto qp
	}
	ok = vL
qq:
	SC = m.G1
	if base.B2i32(SC == 0)|base.B2i32(oc == 1) != 0 {
		goto qr
	}
qs:
	SE = m.G1
	if SE == 0 {
		goto qt
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	SO = m.G1
	if SO == 1 {
		e = ag
		f = aj
		g = aW
		h = av
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 49
		goto a
	}
	K = vV
	goto nP
qd:
	R9 = m.G2
	Sa = m.G2
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)))
	*(*int32)(unsafe.Add(a, uint32(R9))) = Sb - 16
	Sc = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(Sc)))
	Sd = *(*int32)(unsafe.Add(a, uint32(i1)))
	Se = *(*int32)(unsafe.Add(a, uint32(i1)+8))
	Sf = *(*int32)(unsafe.Add(a, uint32(i1)+12))
	Sg = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	aL = Sd
	Z = Sg
	vD = Se
	vE = Sf
	goto qe
aE:
	SF = m.G2
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	*(*int32)(unsafe.Add(a, uint32(SG))) = vU
	SH = m.G2
	SI = m.G2
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)))
	*(*int32)(unsafe.Add(a, uint32(SH))) = SJ + 4
	SK = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(SK)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = vQ
	*(*int32)(unsafe.Add(a, uint32(i5)+4)) = vR
	*(*int32)(unsafe.Add(a, uint32(i5)+8)) = vS
	*(*int32)(unsafe.Add(a, uint32(i5)+12)) = vT
	SL = m.G2
	SM = m.G2
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	*(*int32)(unsafe.Add(a, uint32(SL))) = SN + 16
	vV = 0
	goto aD
qf:
	Si = m.G2
	Sj = m.G2
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj)))
	*(*int32)(unsafe.Add(a, uint32(Si))) = Sk - 4
	Sl = m.G2
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)))
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)))
	oc = Sn
	goto qg
qh:
	vF = 2
	dm = vF
	bv = base.B2i32(Z == vF)
	goto qi
qj:
	if bv != 0 {
		do = aL
		dp = Z
		bw = dm
		dq = bv
		goto o
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if Sq == 0 {
		vL = aL
		vM = Z
		vN = dm
		vO = bv
		goto qo
	}
	od = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if od <= aL {
		do = aL
		dp = Z
		bw = dm
		dq = bv
		goto o
	}
	if aL < 0 {
		goto qu
	}
	dn = aL
qv:
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if Sr&32 == 0 {
		goto qw
	}
	vI = 2
	Ss = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	og = *(*int32)(unsafe.Add(a, uint32(Ss+dn<<(uint(vI)%32))))
	if og == -1 {
		do = dn
		dp = Z
		bw = vI
		dq = og
		goto o
	}
	St = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	oh = og
	oi = St
qx:
	Su = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	Sv = *(*int32)(unsafe.Add(a, uint32(oi+dn<<2)))
	i2 = Sv - oh
	i3 = Su
	oj = oi
	i4 = oh
	goto qk
qu:
	oe = aL + od
	if oe <= 0 {
		do = oe
		dp = Z
		bw = dm
		dq = bv
		goto o
	}
	dn = oe
	goto qv
qw:
	vG = 2
	vH = Z + 36
	of = *(*int32)(unsafe.Add(a, uint32(vH+dn<<(uint(vG)%32))))
	if of == -1 {
		do = dn
		dp = Z
		bw = vG
		dq = of
		goto o
	}
	oh = of
	oi = vH + od<<2
	goto qx
ql:
	m.StepsLeft = b - 1
	Sx = Fn7620(m, i3, i4, i2)
	a = m.M
	b = m.StepsLeft
	Sy = m.G1
	if Sy == 1 {
		vQ = i2
		vR = i3
		vS = oj
		vT = i4
		vU = 0
		goto aE
	}
	vK = Sx
	goto qm
qn:
	vV = bw
	goto aD
qp:
	SB = *(*int32)(unsafe.Add(a, _consts[4]))
	ok = SB
	goto qq
qr:
	m.StepsLeft = b - 1
	Fn3992(m, ok, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	vP = 1
	SD = m.G1
	if SD == vP {
		vQ = ok
		vR = vM
		vS = vN
		vT = vO
		vU = vP
		goto aE
	}
	goto qs
qt:
	base.Wasm_trap_unreachable()
	for {
	}
nQ:
	ol = 0
	SQ = m.G1
	if SQ == 2 {
		goto qy
	}
	aM = 5
	aa = aj
	vW = ol
	vX = ol
qz:
	SZ = m.G1
	if SZ == 2 {
		goto qA
	}
	om = ol
qB:
	S6 = m.G1
	if S6 == 0 {
		goto qC
	}
	dr = vW
	bx = vX
qD:
	S7 = m.G1
	if S7 == 0 {
		goto qE
	}
	i7 = aM
	i8 = aa
	ot = dr
	i9 = bx
qF:
	Te = m.G1
	v2 = 0
	if base.B2i32(Te == v2)|base.B2i32(om == v2) != 0 {
		goto qG
	}
	v3 = ot
qH:
	dt = i7
	du = i8
	by = v3
	dv = i9
p:
	Th = m.G1
	if Th == 0 {
		goto qI
	}
	v4 = dt
	v5 = du
	v6 = by
	v7 = dv
qJ:
	Ti = m.G1
	if Ti == 0 {
		goto qK
	}
	ou = v4
qL:
	Tk = m.G1
	if base.B2i32(Tk == 0)|base.B2i32(om == 1) != 0 {
		goto qM
	}
qN:
	Tm = m.G1
	if Tm == 0 {
		goto qO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Tw = m.G1
	if Tw == 1 {
		e = ag
		f = aj
		g = K
		h = av
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 50
		goto a
	}
	C = we
	goto nR
qy:
	SR = m.G2
	SS = m.G2
	ST = *(*int32)(unsafe.Add(a, uint32(SS)))
	*(*int32)(unsafe.Add(a, uint32(SR))) = ST - 16
	SU = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(SU)))
	SV = *(*int32)(unsafe.Add(a, uint32(i6)))
	SW = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	SX = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	SY = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	aM = SV
	aa = SY
	vW = SW
	vX = SX
	goto qz
aG:
	Tn = m.G2
	To = *(*int32)(unsafe.Add(a, uint32(Tn)))
	*(*int32)(unsafe.Add(a, uint32(To))) = wd
	Tp = m.G2
	Tq = m.G2
	Tr = *(*int32)(unsafe.Add(a, uint32(Tq)))
	*(*int32)(unsafe.Add(a, uint32(Tp))) = Tr + 4
	Ts = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(Ts)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = v9
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = wa
	*(*int32)(unsafe.Add(a, uint32(ja)+8)) = wb
	*(*int32)(unsafe.Add(a, uint32(ja)+12)) = wc
	Tt = m.G2
	Tu = m.G2
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)))
	*(*int32)(unsafe.Add(a, uint32(Tt))) = Tv + 16
	we = 0
	goto aF
qA:
	S0 = m.G2
	S1 = m.G2
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)))
	*(*int32)(unsafe.Add(a, uint32(S0))) = S2 - 4
	S3 = m.G2
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)))
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)))
	om = S5
	goto qB
qC:
	vY = 2
	dr = vY
	bx = base.B2i32(aa == vY)
	goto qD
qE:
	if bx != 0 {
		dt = aM
		du = aa
		by = dr
		dv = bx
		goto p
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if S8 == 0 {
		v4 = aM
		v5 = aa
		v6 = dr
		v7 = bx
		goto qJ
	}
	on = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if on <= aM {
		dt = aM
		du = aa
		by = dr
		dv = bx
		goto p
	}
	if aM < 0 {
		goto qP
	}
	ds = aM
qQ:
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if S9&32 == 0 {
		goto qR
	}
	v1 = 2
	Ta = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	oq = *(*int32)(unsafe.Add(a, uint32(Ta+ds<<(uint(v1)%32))))
	if oq == -1 {
		dt = ds
		du = aa
		by = v1
		dv = oq
		goto p
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	or = oq
	os = Tb
qS:
	Tc = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	Td = *(*int32)(unsafe.Add(a, uint32(os+ds<<2)))
	i7 = Td - or
	i8 = Tc
	ot = os
	i9 = or
	goto qF
qP:
	oo = aM + on
	if oo <= 0 {
		dt = oo
		du = aa
		by = dr
		dv = bx
		goto p
	}
	ds = oo
	goto qQ
qR:
	vZ = 2
	v0 = aa + 36
	op = *(*int32)(unsafe.Add(a, uint32(v0+ds<<(uint(vZ)%32))))
	if op == -1 {
		dt = ds
		du = aa
		by = vZ
		dv = op
		goto p
	}
	or = op
	os = v0 + on<<2
	goto qS
qG:
	m.StepsLeft = b - 1
	Tf = Fn7620(m, i8, i9, i7)
	a = m.M
	b = m.StepsLeft
	Tg = m.G1
	if Tg == 1 {
		v9 = i7
		wa = i8
		wb = ot
		wc = i9
		wd = 0
		goto aG
	}
	v3 = Tf
	goto qH
qI:
	we = by
	goto aF
qK:
	Tj = *(*int32)(unsafe.Add(a, _consts[4]))
	ou = Tj
	goto qL
qM:
	m.StepsLeft = b - 1
	Fn3992(m, ou, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	v8 = 1
	Tl = m.G1
	if Tl == v8 {
		v9 = ou
		wa = v5
		wb = v6
		wc = v7
		wd = v8
		goto aG
	}
	goto qN
qO:
	base.Wasm_trap_unreachable()
	for {
	}
nS:
	Ty = *(*int32)(unsafe.Add(a, _consts[16]))
	fg = Ty
	goto nT
nU:
	wf = Tz
	goto nV
nW:
	TA = m.G1
	if base.B2i32(TA == 0)|base.B2i32(d == 51) != 0 {
		goto qT
	}
	ov = fg
qU:
	TD = m.G1
	if TD == 0 {
		goto qV
	}
qW:
	ow = ov
	goto nX
qT:
	m.StepsLeft = b - 1
	TB = Fn7938(m, 16820206, 4)
	a = m.M
	b = m.StepsLeft
	TC = m.G1
	if TC == 1 {
		e = ag
		f = C
		g = K
		h = fg
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 51
		goto a
	}
	ov = TB
	goto qU
qV:
	*(*int32)(unsafe.Add(a, _consts[16])) = ov
	goto qW
nY:
	m.StepsLeft = b - 1
	TF = Fn7944(m, ow)
	a = m.M
	b = m.StepsLeft
	fh = TF
	goto nZ
n0:
	fi = 0
	TH = m.G1
	if TH == 2 {
		goto qX
	}
	ox = aI
	dx = 10
	jb = fi
	wg = fi
	jc = fi
	jd = fi
qY:
	TS = m.G1
	if TS == 2 {
		goto qZ
	}
	fj = fi
q0:
	TZ = m.G1
	if TZ == 0 {
		goto q1
	}
	jf = ox
	bz = wg
q2:
	T1 = m.G1
	wh = 0
	if base.B2i32(T1 == wh)|base.B2i32(fj == wh) != 0 {
		goto q3
	}
	wi = jf
q4:
	T4 = m.G1
	if T4 == 0 {
		goto q5
	}
	jg = wi
q6:
	T6 = m.G1
	if base.B2i32(T6 == 0)|base.B2i32(fj == 1) != 0 {
		goto q7
	}
q8:
	T8 = m.G1
	if T8 == 0 {
		goto q9
	}
	jh = jg
	ji = jc
	jj = jd
ra:
	Uc = m.G1
	if base.B2i32(Uc == 0)|base.B2i32(fj == 2) != 0 {
		goto rb
	}
	fk = jh
rc:
	Uf = m.G1
	if Uf != 0 {
		goto rd
	}
	oz = base.B2i32(jb == 0)
re:
	Ug = m.G1
	if Ug == 0 {
		goto rf
	}
	jk = fk
rg:
	Ui = m.G1
	if base.B2i32(Ui == 0)|base.B2i32(fj == 3) != 0 {
		goto rh
	}
ri:
	Uk = m.G1
	if Uk == 0 {
		goto rj
	}
	jl = jk
aH:
	Ul = m.G1
	if Ul == 0 {
		goto rk
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Uv = m.G1
	if Uv == 1 {
		e = ag
		f = C
		g = K
		h = fh
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 52
		goto a
	}
	dz = wo
	goto n1
qX:
	TI = m.G2
	TJ = m.G2
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)))
	*(*int32)(unsafe.Add(a, uint32(TI))) = TK - 24
	TL = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(TL)))
	TM = *(*int32)(unsafe.Add(a, uint32(dw)))
	TN = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	TO = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	TP = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	TQ = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	TR = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	ox = TM
	dx = TR
	jb = TN
	wg = TO
	jc = TP
	jd = TQ
	goto qY
D:
	Um = m.G2
	Un = *(*int32)(unsafe.Add(a, uint32(Um)))
	*(*int32)(unsafe.Add(a, uint32(Un))) = jq
	Uo = m.G2
	Up = m.G2
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)))
	*(*int32)(unsafe.Add(a, uint32(Uo))) = Uq + 4
	Ur = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(Ur)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = jm
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = jb
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = jo
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = jp
	Us = m.G2
	Ut = m.G2
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Us))) = Uu + 24
	wo = 0
	goto aI
qZ:
	TT = m.G2
	TU = m.G2
	TV = *(*int32)(unsafe.Add(a, uint32(TU)))
	*(*int32)(unsafe.Add(a, uint32(TT))) = TV - 4
	TW = m.G2
	TX = *(*int32)(unsafe.Add(a, uint32(TW)))
	TY = *(*int32)(unsafe.Add(a, uint32(TX)))
	fj = TY
	goto q0
q1:
	T0 = m.G0
	je = T0 - 16
	m.G0 = je
	*(*int32)(unsafe.Add(a, uint32(je)+12)) = ox
	jf = je + 12
	bz = je
	goto q2
q3:
	m.StepsLeft = b - 1
	T2 = Fn7605(m, jf)
	a = m.M
	b = m.StepsLeft
	T3 = m.G1
	if T3 == 1 {
		jm = jf
		jn = dx
		jo = jc
		jp = jd
		jq = 0
		goto D
	}
	wi = T2
	goto q4
q5:
	T5 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	jg = T5
	goto q6
q7:
	m.StepsLeft = b - 1
	Fn7609(m, jg)
	a = m.M
	b = m.StepsLeft
	wj = 1
	T7 = m.G1
	if T7 == wj {
		jm = jg
		jn = dx
		jo = jc
		jp = jd
		jq = wj
		goto D
	}
	goto q8
q9:
	oy = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	wk = oy + 16
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+1)))
	if T9&32 != 0 {
		goto rl
	}
	wl = wk
rm:
	if jb != 0 {
		goto rn
	}
	wm = bz + 8
ro:
	Ub = *(*int32)(unsafe.Add(a, uint32(oy+12)))
	jh = Ub
	ji = wl
	jj = wm
	goto ra
rl:
	Ua = *(*int32)(unsafe.Add(a, uint32(wk)))
	wl = Ua
	goto rm
rn:
	wm = 0
	goto ro
rb:
	m.StepsLeft = b - 1
	Ud = Fn3280(m, ji, jh, jj, 0, dx, 7)
	a = m.M
	b = m.StepsLeft
	Ue = m.G1
	if Ue == 1 {
		jm = jh
		jn = dx
		jo = ji
		jp = jj
		jq = 2
		goto D
	}
	fk = Ud
	goto rc
rd:
	oz = dx
	goto re
rf:
	if oz != 0 {
		jl = fk
		goto aH
	}
	if fk != 2 {
		jl = fk
		goto aH
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	jk = Uh
	goto rg
rh:
	m.StepsLeft = b - 1
	Fn3285(m, jk)
	a = m.M
	b = m.StepsLeft
	Uj = m.G1
	if Uj == 1 {
		jm = jk
		jn = oz
		jo = ji
		jp = jj
		jq = 3
		goto D
	}
	goto ri
rj:
	base.Wasm_trap_unreachable()
	for {
	}
rk:
	m.G0 = bz + 16
	if jl == 2 {
		goto rp
	}
	wn = jl
rq:
	wo = wn
	goto aI
rp:
	wn = 1
	goto rq
n2:
	m.StepsLeft = b - 1
	Ux = Fn4774(m, c, fh, dz)
	a = m.M
	b = m.StepsLeft
	Uy = m.G1
	if Uy == 1 {
		e = ag
		f = C
		g = K
		h = fh
		i = dz
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 53
		goto a
	}
	wp = Ux
	goto n3
n4:
	UA = *(*int32)(unsafe.Add(a, _consts[17]))
	fl = UA
	goto n5
n6:
	wq = UB
	goto n7
n8:
	UC = m.G1
	if base.B2i32(UC == 0)|base.B2i32(d == 54) != 0 {
		goto rr
	}
	oA = fl
rs:
	UF = m.G1
	if UF == 0 {
		goto rt
	}
ru:
	oB = oA
	goto n9
rr:
	m.StepsLeft = b - 1
	UD = Fn7938(m, 16844494, 3)
	a = m.M
	b = m.StepsLeft
	UE = m.G1
	if UE == 1 {
		e = ag
		f = C
		g = K
		h = fl
		i = dz
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 54
		goto a
	}
	oA = UD
	goto rs
rt:
	*(*int32)(unsafe.Add(a, _consts[17])) = oA
	goto ru
oa:
	m.StepsLeft = b - 1
	UH = Fn7944(m, oB)
	a = m.M
	b = m.StepsLeft
	fm = UH
	goto ob
oc:
	fn = 0
	UJ = m.G1
	if UJ == 2 {
		goto rv
	}
	oC = A
	dB = 10
	jr = fn
	wr = fn
	js = fn
	jt = fn
rw:
	UU = m.G1
	if UU == 2 {
		goto rx
	}
	fo = fn
ry:
	U1 = m.G1
	if U1 == 0 {
		goto rz
	}
	jv = oC
	bA = wr
rA:
	U3 = m.G1
	ws = 0
	if base.B2i32(U3 == ws)|base.B2i32(fo == ws) != 0 {
		goto rB
	}
	wt = jv
rC:
	U6 = m.G1
	if U6 == 0 {
		goto rD
	}
	jw = wt
rE:
	U8 = m.G1
	if base.B2i32(U8 == 0)|base.B2i32(fo == 1) != 0 {
		goto rF
	}
rG:
	Va = m.G1
	if Va == 0 {
		goto rH
	}
	jx = jw
	jy = js
	jz = jt
rI:
	Ve = m.G1
	if base.B2i32(Ve == 0)|base.B2i32(fo == 2) != 0 {
		goto rJ
	}
	fp = jx
rK:
	Vh = m.G1
	if Vh != 0 {
		goto rL
	}
	oE = base.B2i32(jr == 0)
rM:
	Vi = m.G1
	if Vi == 0 {
		goto rN
	}
	jA = fp
rO:
	Vk = m.G1
	if base.B2i32(Vk == 0)|base.B2i32(fo == 3) != 0 {
		goto rP
	}
rQ:
	Vm = m.G1
	if Vm == 0 {
		goto rR
	}
	jB = jA
aJ:
	Vn = m.G1
	if Vn == 0 {
		goto rS
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Vx = m.G1
	if Vx == 1 {
		e = ag
		f = C
		g = K
		h = fm
		i = dz
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 55
		goto a
	}
	H = wz
	goto od
rv:
	UK = m.G2
	UL = m.G2
	UM = *(*int32)(unsafe.Add(a, uint32(UL)))
	*(*int32)(unsafe.Add(a, uint32(UK))) = UM - 24
	UN = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(UN)))
	UO = *(*int32)(unsafe.Add(a, uint32(dA)))
	UP = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	UQ = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	UR = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	US = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	UT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	oC = UO
	dB = UT
	jr = UP
	wr = UQ
	js = UR
	jt = US
	goto rw
E:
	Vo = m.G2
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)))
	*(*int32)(unsafe.Add(a, uint32(Vp))) = jG
	Vq = m.G2
	Vr = m.G2
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr)))
	*(*int32)(unsafe.Add(a, uint32(Vq))) = Vs + 4
	Vt = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(Vt)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = jC
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(dC)+20)) = jF
	Vu = m.G2
	Vv = m.G2
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)))
	*(*int32)(unsafe.Add(a, uint32(Vu))) = Vw + 24
	wz = 0
	goto aK
rx:
	UV = m.G2
	UW = m.G2
	UX = *(*int32)(unsafe.Add(a, uint32(UW)))
	*(*int32)(unsafe.Add(a, uint32(UV))) = UX - 4
	UY = m.G2
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)))
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)))
	fo = U0
	goto ry
rz:
	U2 = m.G0
	ju = U2 - 16
	m.G0 = ju
	*(*int32)(unsafe.Add(a, uint32(ju)+12)) = oC
	jv = ju + 12
	bA = ju
	goto rA
rB:
	m.StepsLeft = b - 1
	U4 = Fn7605(m, jv)
	a = m.M
	b = m.StepsLeft
	U5 = m.G1
	if U5 == 1 {
		jC = jv
		jD = dB
		jE = js
		jF = jt
		jG = 0
		goto E
	}
	wt = U4
	goto rC
rD:
	U7 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jw = U7
	goto rE
rF:
	m.StepsLeft = b - 1
	Fn7609(m, jw)
	a = m.M
	b = m.StepsLeft
	wu = 1
	U9 = m.G1
	if U9 == wu {
		jC = jw
		jD = dB
		jE = js
		jF = jt
		jG = wu
		goto E
	}
	goto rG
rH:
	oD = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	wv = oD + 16
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+1)))
	if Vb&32 != 0 {
		goto rT
	}
	ww = wv
rU:
	if jr != 0 {
		goto rV
	}
	wx = bA + 8
rW:
	Vd = *(*int32)(unsafe.Add(a, uint32(oD+12)))
	jx = Vd
	jy = ww
	jz = wx
	goto rI
rT:
	Vc = *(*int32)(unsafe.Add(a, uint32(wv)))
	ww = Vc
	goto rU
rV:
	wx = 0
	goto rW
rJ:
	m.StepsLeft = b - 1
	Vf = Fn3280(m, jy, jx, jz, 0, dB, 7)
	a = m.M
	b = m.StepsLeft
	Vg = m.G1
	if Vg == 1 {
		jC = jx
		jD = dB
		jE = jy
		jF = jz
		jG = 2
		goto E
	}
	fp = Vf
	goto rK
rL:
	oE = dB
	goto rM
rN:
	if oE != 0 {
		jB = fp
		goto aJ
	}
	if fp != 2 {
		jB = fp
		goto aJ
	}
	Vj = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jA = Vj
	goto rO
rP:
	m.StepsLeft = b - 1
	Fn3285(m, jA)
	a = m.M
	b = m.StepsLeft
	Vl = m.G1
	if Vl == 1 {
		jC = jA
		jD = oE
		jE = jy
		jF = jz
		jG = 3
		goto E
	}
	goto rQ
rR:
	base.Wasm_trap_unreachable()
	for {
	}
rS:
	m.G0 = bA + 16
	if jB == 2 {
		goto rX
	}
	wy = jB
rY:
	wz = wy
	goto aK
rX:
	wy = 1
	goto rY
oe:
	m.StepsLeft = b - 1
	Vz = Fn4774(m, c, fm, H)
	a = m.M
	b = m.StepsLeft
	VA = m.G1
	if VA == 1 {
		e = ag
		f = C
		g = K
		h = fm
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 56
		goto a
	}
	wA = Vz
	goto of
og:
	jH = wA
	goto oh
oi:
	if jH != 0 {
		wM = ag
		aN = jH
		goto ou
	}
	VD = *(*int32)(unsafe.Add(a, _consts[18]))
	fq = VD
	goto oj
ok:
	wB = VE
	goto ol
om:
	VF = m.G1
	if base.B2i32(VF == 0)|base.B2i32(d == 57) != 0 {
		goto rZ
	}
	oF = fq
r0:
	VI = m.G1
	if VI == 0 {
		goto r1
	}
r2:
	oG = oF
	goto on
rZ:
	m.StepsLeft = b - 1
	VG = Fn7938(m, 16908227, 3)
	a = m.M
	b = m.StepsLeft
	VH = m.G1
	if VH == 1 {
		e = ag
		f = C
		g = K
		h = fq
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 57
		goto a
	}
	oF = VG
	goto r0
r1:
	*(*int32)(unsafe.Add(a, _consts[18])) = oF
	goto r2
oo:
	m.StepsLeft = b - 1
	VK = Fn7944(m, oG)
	a = m.M
	b = m.StepsLeft
	fr = VK
	goto op
oq:
	fs = 0
	VM = m.G1
	if VM == 2 {
		goto r3
	}
	oH = ag
	dE = 10
	jI = fs
	wC = fs
	jJ = fs
	jK = fs
r4:
	VX = m.G1
	if VX == 2 {
		goto r5
	}
	ft = fs
r6:
	V4 = m.G1
	if V4 == 0 {
		goto r7
	}
	jM = oH
	bB = wC
r8:
	V6 = m.G1
	wD = 0
	if base.B2i32(V6 == wD)|base.B2i32(ft == wD) != 0 {
		goto r9
	}
	wE = jM
sa:
	V9 = m.G1
	if V9 == 0 {
		goto sb
	}
	jN = wE
sc:
	Wb = m.G1
	if base.B2i32(Wb == 0)|base.B2i32(ft == 1) != 0 {
		goto sd
	}
se:
	Wd = m.G1
	if Wd == 0 {
		goto sf
	}
	jO = jN
	jP = jJ
	jQ = jK
sg:
	Wh = m.G1
	if base.B2i32(Wh == 0)|base.B2i32(ft == 2) != 0 {
		goto sh
	}
	fu = jO
si:
	Wk = m.G1
	if Wk != 0 {
		goto sj
	}
	oJ = base.B2i32(jI == 0)
sk:
	Wl = m.G1
	if Wl == 0 {
		goto sl
	}
	jR = fu
sm:
	Wn = m.G1
	if base.B2i32(Wn == 0)|base.B2i32(ft == 3) != 0 {
		goto sn
	}
so:
	Wp = m.G1
	if Wp == 0 {
		goto sp
	}
	jS = jR
aL:
	Wq = m.G1
	if Wq == 0 {
		goto sq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	WA = m.G1
	if WA == 1 {
		e = ag
		f = C
		g = K
		h = fr
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 58
		goto a
	}
	jY = wK
	goto or
r3:
	VN = m.G2
	VO = m.G2
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	*(*int32)(unsafe.Add(a, uint32(VN))) = VP - 24
	VQ = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(VQ)))
	VR = *(*int32)(unsafe.Add(a, uint32(dD)))
	VS = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	VT = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	VU = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	VV = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	VW = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	oH = VR
	dE = VW
	jI = VS
	wC = VT
	jJ = VU
	jK = VV
	goto r4
F:
	Wr = m.G2
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)))
	*(*int32)(unsafe.Add(a, uint32(Ws))) = jX
	Wt = m.G2
	Wu = m.G2
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)))
	*(*int32)(unsafe.Add(a, uint32(Wt))) = Wv + 4
	Ww = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(Ww)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = jT
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = jU
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = jI
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(dF)+16)) = jV
	*(*int32)(unsafe.Add(a, uint32(dF)+20)) = jW
	Wx = m.G2
	Wy = m.G2
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)))
	*(*int32)(unsafe.Add(a, uint32(Wx))) = Wz + 24
	wK = 0
	goto aM
r5:
	VY = m.G2
	VZ = m.G2
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)))
	*(*int32)(unsafe.Add(a, uint32(VY))) = V0 - 4
	V1 = m.G2
	V2 = *(*int32)(unsafe.Add(a, uint32(V1)))
	V3 = *(*int32)(unsafe.Add(a, uint32(V2)))
	ft = V3
	goto r6
r7:
	V5 = m.G0
	jL = V5 - 16
	m.G0 = jL
	*(*int32)(unsafe.Add(a, uint32(jL)+12)) = oH
	jM = jL + 12
	bB = jL
	goto r8
r9:
	m.StepsLeft = b - 1
	V7 = Fn7605(m, jM)
	a = m.M
	b = m.StepsLeft
	V8 = m.G1
	if V8 == 1 {
		jT = jM
		jU = dE
		jV = jJ
		jW = jK
		jX = 0
		goto F
	}
	wE = V7
	goto sa
sb:
	Wa = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	jN = Wa
	goto sc
sd:
	m.StepsLeft = b - 1
	Fn7609(m, jN)
	a = m.M
	b = m.StepsLeft
	wF = 1
	Wc = m.G1
	if Wc == wF {
		jT = jN
		jU = dE
		jV = jJ
		jW = jK
		jX = wF
		goto F
	}
	goto se
sf:
	oI = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	wG = oI + 16
	We = int32(*(*uint8)(unsafe.Add(a, uint32(oI)+1)))
	if We&32 != 0 {
		goto sr
	}
	wH = wG
ss:
	if jI != 0 {
		goto st
	}
	wI = bB + 8
su:
	Wg = *(*int32)(unsafe.Add(a, uint32(oI+12)))
	jO = Wg
	jP = wH
	jQ = wI
	goto sg
sr:
	Wf = *(*int32)(unsafe.Add(a, uint32(wG)))
	wH = Wf
	goto ss
st:
	wI = 0
	goto su
sh:
	m.StepsLeft = b - 1
	Wi = Fn3280(m, jP, jO, jQ, 0, dE, 7)
	a = m.M
	b = m.StepsLeft
	Wj = m.G1
	if Wj == 1 {
		jT = jO
		jU = dE
		jV = jP
		jW = jQ
		jX = 2
		goto F
	}
	fu = Wi
	goto si
sj:
	oJ = dE
	goto sk
sl:
	if oJ != 0 {
		jS = fu
		goto aL
	}
	if fu != 2 {
		jS = fu
		goto aL
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	jR = Wm
	goto sm
sn:
	m.StepsLeft = b - 1
	Fn3285(m, jR)
	a = m.M
	b = m.StepsLeft
	Wo = m.G1
	if Wo == 1 {
		jT = jR
		jU = oJ
		jV = jP
		jW = jQ
		jX = 3
		goto F
	}
	goto so
sp:
	base.Wasm_trap_unreachable()
	for {
	}
sq:
	m.G0 = bB + 16
	if jS == 2 {
		goto sv
	}
	wJ = jS
sw:
	wK = wJ
	goto aM
sv:
	wJ = 1
	goto sw
os:
	m.StepsLeft = b - 1
	WC = Fn4774(m, c, fr, jY)
	a = m.M
	b = m.StepsLeft
	WD = m.G1
	if WD == 1 {
		e = jY
		f = C
		g = K
		h = fr
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 59
		goto a
	}
	wL = WC
	goto ot
ov:
	jZ = wM
	goto ow
ox:
	if jZ != 0 {
		oQ = jZ
		dJ = K
		goto oJ
	}
	WG = *(*int32)(unsafe.Add(a, _consts[19]))
	fv = WG
	goto oy
oz:
	wN = WH
	goto oA
oB:
	WI = m.G1
	if base.B2i32(WI == 0)|base.B2i32(d == 60) != 0 {
		goto sx
	}
	oK = fv
sy:
	WL = m.G1
	if WL == 0 {
		goto sz
	}
sA:
	oL = oK
	goto oC
sx:
	m.StepsLeft = b - 1
	WJ = Fn7938(m, 16840781, 12)
	a = m.M
	b = m.StepsLeft
	WK = m.G1
	if WK == 1 {
		e = fv
		f = C
		g = K
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 60
		goto a
	}
	oK = WJ
	goto sy
sz:
	*(*int32)(unsafe.Add(a, _consts[19])) = oK
	goto sA
oD:
	m.StepsLeft = b - 1
	WN = Fn7944(m, oL)
	a = m.M
	b = m.StepsLeft
	fw = WN
	goto oE
oF:
	fx = 0
	WP = m.G1
	if WP == 2 {
		goto sB
	}
	dG = K
	oM = fx
	wO = fx
	oN = fx
	oO = fx
sC:
	WZ = m.G1
	if WZ == 2 {
		goto sD
	}
	dH = fx
sE:
	W6 = m.G1
	if W6 == 0 {
		goto sF
	}
	fz = wO
sG:
	W8 = m.G1
	wQ = 0
	if base.B2i32(W8 == wQ)|base.B2i32(dH == wQ) != 0 {
		goto sH
	}
	dI = oN
sI:
	Xb = m.G1
	if Xb == 0 {
		goto sJ
	}
	fA = oM
sK:
	Xd = m.G1
	if fA != 0 {
		goto sL
	}
	wS = 1
sM:
	if wS != 0 {
		goto sN
	}
	fB = fA
sO:
	Xi = m.G1
	if Xi != 0 {
		goto sP
	}
	wU = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	fC = wU
	wV = base.B2i32(wU+1073741824 < 0)
sQ:
	Xj = m.G1
	if wV|Xj == 0 {
		goto sR
	}
	Xk = m.G1
	if base.B2i32(Xk == 0)|base.B2i32(dH == 2) != 0 {
		goto sS
	}
	wX = fC
sT:
	j0 = wX
sU:
	Xn = m.G1
	if Xn == 0 {
		goto sV
	}
sW:
	Xo = m.G1
	if base.B2i32(Xo == 0)|base.B2i32(dH == 3) != 0 {
		goto sX
	}
	j1 = j0
sY:
	Xr = m.G1
	if base.B2i32(Xr == 0)|base.B2i32(dH == 4) != 0 {
		goto sZ
	}
	wZ = j1
s0:
	Xu = m.G1
	if Xu == 0 {
		goto s1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	XE = m.G1
	if XE == 1 {
		e = fw
		f = C
		g = K
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 61
		goto a
	}
	j2 = w0
	goto oG
sB:
	WQ = m.G2
	WR = m.G2
	WS = *(*int32)(unsafe.Add(a, uint32(WR)))
	*(*int32)(unsafe.Add(a, uint32(WQ))) = WS - 20
	WT = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(WT)))
	WU = *(*int32)(unsafe.Add(a, uint32(fy)))
	WV = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	WW = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	WX = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	WY = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	dG = WU
	oM = WY
	wO = WV
	oN = WW
	oO = WX
	goto sC
q:
	Xv = m.G2
	Xw = *(*int32)(unsafe.Add(a, uint32(Xv)))
	*(*int32)(unsafe.Add(a, uint32(Xw))) = fG
	Xx = m.G2
	Xy = m.G2
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)))
	*(*int32)(unsafe.Add(a, uint32(Xx))) = Xz + 4
	XA = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(XA)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fD
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(fH)+16)) = oO
	XB = m.G2
	XC = m.G2
	XD = *(*int32)(unsafe.Add(a, uint32(XC)))
	*(*int32)(unsafe.Add(a, uint32(XB))) = XD + 20
	w0 = 0
	goto aN
sD:
	W0 = m.G2
	W1 = m.G2
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)))
	*(*int32)(unsafe.Add(a, uint32(W0))) = W2 - 4
	W3 = m.G2
	W4 = *(*int32)(unsafe.Add(a, uint32(W3)))
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)))
	dH = W5
	goto sE
sF:
	W7 = m.G0
	wP = W7 - 16
	m.G0 = wP
	fz = wP
	goto sG
sH:
	wR = 0
	m.StepsLeft = b - 1
	W9 = Fn3286(m, dG, 10, wR)
	a = m.M
	b = m.StepsLeft
	Xa = m.G1
	if Xa == 1 {
		fD = dG
		fE = oM
		fF = oN
		fG = wR
		goto q
	}
	dI = W9
	goto sI
sJ:
	Xc = *(*int32)(unsafe.Add(a, _consts[12]))
	fA = Xc
	goto sK
sL:
	wS = Xd
	goto sM
sN:
	Xe = m.G1
	if base.B2i32(Xe == 0)|base.B2i32(dH == 1) != 0 {
		goto s2
	}
	oP = fA
s3:
	Xh = m.G1
	if Xh == 0 {
		goto s4
	}
s5:
	fB = oP
	goto sO
s2:
	m.StepsLeft = b - 1
	Xf = Fn7938(m, 16957751, 2)
	a = m.M
	b = m.StepsLeft
	wT = 1
	Xg = m.G1
	if Xg == wT {
		fD = dG
		fE = fA
		fF = dI
		fG = wT
		goto q
	}
	oP = Xf
	goto s3
s4:
	*(*int32)(unsafe.Add(a, _consts[12])) = oP
	goto s5
sP:
	fC = dG
	wV = oO
	goto sQ
sR:
	wW = 1
	j0 = fC<<(uint(wW)%32) | wW
	goto sU
sS:
	m.StepsLeft = b - 1
	Xl = Fn3268(m, fC)
	a = m.M
	b = m.StepsLeft
	Xm = m.G1
	if Xm == 1 {
		fD = fC
		fE = fB
		fF = dI
		fG = 2
		goto q
	}
	wX = Xl
	goto sT
sV:
	*(*int32)(unsafe.Add(a, uint32(fz))) = j0
	goto sW
sX:
	wY = 1
	m.StepsLeft = b - 1
	Xp = Fn8624(m, 21, fB, wY, fz)
	a = m.M
	b = m.StepsLeft
	Xq = m.G1
	if Xq == wY {
		fD = j0
		fE = fB
		fF = dI
		fG = 3
		goto q
	}
	j1 = Xp
	goto sY
sZ:
	m.StepsLeft = b - 1
	Xs = Fn6902(m, dI, j1)
	a = m.M
	b = m.StepsLeft
	Xt = m.G1
	if Xt == 1 {
		fD = j1
		fE = fB
		fF = dI
		fG = 4
		goto q
	}
	wZ = Xs
	goto s0
s1:
	m.G0 = fz + 16
	w0 = wZ
	goto aN
oH:
	m.StepsLeft = b - 1
	XG = Fn4774(m, c, fw, j2)
	a = m.M
	b = m.StepsLeft
	XH = m.G1
	if XH == 1 {
		e = fw
		f = C
		g = j2
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 62
		goto a
	}
	w1 = XG
	goto oI
oK:
	if C == 2 {
		bP = oQ
		bQ = C
		bR = dJ
		bS = aN
		bT = H
		bU = q
		bV = A
		bW = r
		bX = s
		goto b
	}
	XJ = *(*int32)(unsafe.Add(a, _consts[20]))
	fI = XJ
	goto oL
oM:
	w2 = XK
	goto oN
oO:
	XL = m.G1
	if base.B2i32(XL == 0)|base.B2i32(d == 63) != 0 {
		goto s6
	}
	oR = fI
s7:
	XO = m.G1
	if XO == 0 {
		goto s8
	}
s9:
	oS = oR
	goto oP
s6:
	m.StepsLeft = b - 1
	XM = Fn7938(m, 16875793, 4)
	a = m.M
	b = m.StepsLeft
	XN = m.G1
	if XN == 1 {
		e = fI
		f = C
		g = dJ
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 63
		goto a
	}
	oR = XM
	goto s7
s8:
	*(*int32)(unsafe.Add(a, _consts[20])) = oR
	goto s9
oQ:
	m.StepsLeft = b - 1
	XQ = Fn7944(m, oS)
	a = m.M
	b = m.StepsLeft
	j3 = XQ
	goto oR
oS:
	m.StepsLeft = b - 1
	XS = Fn4774(m, c, j3, C)
	a = m.M
	b = m.StepsLeft
	XT = m.G1
	if XT == 1 {
		e = j3
		f = C
		g = dJ
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 64
		goto a
	}
	w3 = XS
	goto oT
oU:
	XV = *(*int32)(unsafe.Add(a, _consts[21]))
	fJ = XV
	goto oV
oW:
	w4 = XW
	goto oX
oY:
	XX = m.G1
	if base.B2i32(XX == 0)|base.B2i32(d == 65) != 0 {
		goto ta
	}
	oT = fJ
tb:
	X0 = m.G1
	if X0 == 0 {
		goto tc
	}
td:
	oU = oT
	goto oZ
ta:
	m.StepsLeft = b - 1
	XY = Fn7938(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	XZ = m.G1
	if XZ == 1 {
		e = fJ
		f = C
		g = dJ
		h = aN
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 65
		goto a
	}
	oT = XY
	goto tb
tc:
	*(*int32)(unsafe.Add(a, _consts[21])) = oT
	goto td
o0:
	m.StepsLeft = b - 1
	X2 = Fn7944(m, oU)
	a = m.M
	b = m.StepsLeft
	dK = X2
	j4 = F + 44
	bC = F + 40
	goto o1
o2:
	m.StepsLeft = b - 1
	X4 = Fn416(m, C, j4, bC)
	a = m.M
	b = m.StepsLeft
	X5 = m.G1
	if X5 == 1 {
		e = dK
		f = C
		g = j4
		h = bC
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 66
		goto a
	}
	dL = X4
	goto o3
o4:
	X7 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	dM = base.B2i32(X7 == 0)
	goto o5
o6:
	w5 = X8
	goto o7
o8:
	X9 = m.G1
	if base.B2i32(X9 == 0)|base.B2i32(d == 67) != 0 {
		goto te
	}
tf:
	goto o9
te:
	w6 = 1
	m.StepsLeft = b - 1
	Fn4003(m, w6, 16843621, 0)
	a = m.M
	b = m.StepsLeft
	Ya = m.G1
	if Ya == w6 {
		e = dK
		f = dL
		g = dM
		h = bC
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 67
		goto a
	}
	goto tf
pa:
	m.StepsLeft = b - 1
	Yc = Fn4774(m, c, dK, dL)
	a = m.M
	b = m.StepsLeft
	Yd = m.G1
	if Yd == 1 {
		e = dK
		f = dL
		g = dM
		h = bC
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 68
		goto a
	}
	oV = Yc
	goto pb
b5:
	Yg = *(*int32)(unsafe.Add(a, _consts[22]))
	dN = base.B2i32(Yg != 2)
	goto b6
b7:
	w8 = Yh
	goto b8
b9:
	w9 = 1
	m.StepsLeft = b - 1
	Yj = Fn6972(m, 17210400, 67, w9)
	a = m.M
	b = m.StepsLeft
	Yk = m.G1
	if Yk == w9 {
		e = aX
		f = dN
		g = j5
		h = fK
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 69
		goto a
	}
	aY = Yj
	goto ca
cb:
	m.StepsLeft = b - 1
	Ym = Fn6076(m, aY)
	a = m.M
	b = m.StepsLeft
	Yn = m.G1
	if Yn == 1 {
		e = aX
		f = dN
		g = aY
		h = fK
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 70
		goto a
	}
	xa = Ym
	goto cc
cd:
	Yp = 18683072
	j6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if j6 == 2 {
		goto tg
	}
	j7 = j6
th:
	*(*int32)(unsafe.Add(a, _consts[22])) = j7
	xb = base.B2i32(j6 != 2)
	if j6 != 2 {
		oY = xb
		oZ = aY
		aO = j7
		goto Q
	}
	oW = xb
	oX = j7
	goto ce
tg:
	j7 = aY
	goto th
cf:
	Yr = m.G1
	if Yr == 2 {
		goto ti
	}
	fL = aY
tj:
	Yy = m.G1
	if Yy == 2 {
		goto tk
	}
	xc = 0
tl:
	YF = m.G1
	if YF == 0 {
		goto tm
	}
tn:
	YG = m.G1
	xd = 0
	if base.B2i32(YG == xd)|base.B2i32(xc == xd) != 0 {
		goto to
	}
G:
	YS = m.G1
	if YS == 1 {
		e = aX
		f = oW
		g = aY
		h = oX
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 71
		goto a
	}
	goto cg
ti:
	Ys = m.G2
	Yt = m.G2
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)))
	*(*int32)(unsafe.Add(a, uint32(Ys))) = Yu - 4
	Yv = m.G2
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)))
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)))
	fL = Yx
	goto tj
tp:
	YI = m.G2
	YJ = *(*int32)(unsafe.Add(a, uint32(YI)))
	*(*int32)(unsafe.Add(a, uint32(YJ))) = 0
	YK = m.G2
	YL = m.G2
	YM = *(*int32)(unsafe.Add(a, uint32(YL)))
	xe = 4
	*(*int32)(unsafe.Add(a, uint32(YK))) = YM + xe
	YN = m.G2
	YO = *(*int32)(unsafe.Add(a, uint32(YN)))
	*(*int32)(unsafe.Add(a, uint32(YO))) = fL
	YP = m.G2
	YQ = m.G2
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)))
	*(*int32)(unsafe.Add(a, uint32(YP))) = YR + xe
	goto G
tk:
	Yz = m.G2
	YA = m.G2
	YB = *(*int32)(unsafe.Add(a, uint32(YA)))
	*(*int32)(unsafe.Add(a, uint32(Yz))) = YB - 4
	YC = m.G2
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	YE = *(*int32)(unsafe.Add(a, uint32(YD)))
	xc = YE
	goto tl
tm:
	if fL == 0 {
		goto G
	}
	if fL&3 != 0 {
		goto G
	}
	goto tn
to:
	m.StepsLeft = b - 1
	Fn8805(m, fL)
	a = m.M
	b = m.StepsLeft
	YH = m.G1
	if YH == 1 {
		goto tp
	}
	goto G
ch:
	YU = *(*int32)(unsafe.Add(a, _consts[22]))
	YV = *(*int32)(unsafe.Add(a, _consts[3]))
	fM = YV
	aZ = YU
	goto ci
cj:
	xf = YW
	goto ck
cl:
	YX = m.G1
	if base.B2i32(YX == 0)|base.B2i32(d == 72) != 0 {
		goto tq
	}
	o0 = fM
tr:
	Y0 = m.G1
	if Y0 == 0 {
		goto ts
	}
tt:
	j8 = o0
	goto cm
tq:
	m.StepsLeft = b - 1
	YY = Fn7938(m, 16857853, 5)
	a = m.M
	b = m.StepsLeft
	YZ = m.G1
	if YZ == 1 {
		e = aX
		f = fM
		g = aZ
		h = aO
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 72
		goto a
	}
	o0 = YY
	goto tr
ts:
	*(*int32)(unsafe.Add(a, _consts[3])) = o0
	goto tt
cn:
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	goto co
cp:
	xg = 1
	m.StepsLeft = b - 1
	Y3 = Fn8624(m, aZ, j8, xg, F)
	a = m.M
	b = m.StepsLeft
	Y4 = m.G1
	if Y4 == xg {
		e = aX
		f = j8
		g = aZ
		h = aO
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 73
		goto a
	}
	ak = Y3
	goto cq
cr:
	xh = base.B2i32(ak == 2)
	if ak == 2 {
		bP = xh
		bQ = ak
		bR = aZ
		bS = aO
		bT = aq
		bU = q
		bV = z
		bW = r
		bX = s
		goto b
	}
	o1 = xh
	goto cs
ct:
	o2 = 0
	Y7 = m.G1
	if Y7 == 2 {
		goto tu
	}
	aP = 1
	ab = ak
	xi = o2
	xj = o2
tv:
	Zg = m.G1
	if Zg == 2 {
		goto tw
	}
	o3 = o2
tx:
	Zn = m.G1
	if Zn == 0 {
		goto ty
	}
	dO = xi
	bD = xj
tz:
	Zo = m.G1
	if Zo == 0 {
		goto tA
	}
	ka = aP
	kb = ab
	pa = dO
	kc = bD
tB:
	Zv = m.G1
	xo = 0
	if base.B2i32(Zv == xo)|base.B2i32(o3 == xo) != 0 {
		goto tC
	}
	xp = pa
tD:
	dQ = ka
	dR = kb
	bE = xp
	dS = kc
r:
	Zy = m.G1
	if Zy == 0 {
		goto tE
	}
	xq = dQ
	xr = dR
	xs = bE
	xt = dS
tF:
	Zz = m.G1
	if Zz == 0 {
		goto tG
	}
	pb = xq
tH:
	ZB = m.G1
	if base.B2i32(ZB == 0)|base.B2i32(o3 == 1) != 0 {
		goto tI
	}
tJ:
	ZD = m.G1
	if ZD == 0 {
		goto tK
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ZN = m.G1
	if ZN == 1 {
		e = o1
		f = ak
		g = aZ
		h = aO
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 74
		goto a
	}
	aw = xA
	goto cu
tu:
	Y8 = m.G2
	Y9 = m.G2
	Za = *(*int32)(unsafe.Add(a, uint32(Y9)))
	*(*int32)(unsafe.Add(a, uint32(Y8))) = Za - 16
	Zb = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(Zb)))
	Zc = *(*int32)(unsafe.Add(a, uint32(j9)))
	Zd = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	Ze = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	Zf = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	aP = Zc
	ab = Zf
	xi = Zd
	xj = Ze
	goto tv
aP:
	ZE = m.G2
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)))
	*(*int32)(unsafe.Add(a, uint32(ZF))) = xz
	ZG = m.G2
	ZH = m.G2
	ZI = *(*int32)(unsafe.Add(a, uint32(ZH)))
	*(*int32)(unsafe.Add(a, uint32(ZG))) = ZI + 4
	ZJ = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(ZJ)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = xv
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = xw
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = xx
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = xy
	ZK = m.G2
	ZL = m.G2
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)))
	*(*int32)(unsafe.Add(a, uint32(ZK))) = ZM + 16
	xA = 0
	goto aO
tw:
	Zh = m.G2
	Zi = m.G2
	Zj = *(*int32)(unsafe.Add(a, uint32(Zi)))
	*(*int32)(unsafe.Add(a, uint32(Zh))) = Zj - 4
	Zk = m.G2
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)))
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)))
	o3 = Zm
	goto tx
ty:
	xk = 2
	dO = xk
	bD = base.B2i32(ab == xk)
	goto tz
tA:
	if bD != 0 {
		dQ = aP
		dR = ab
		bE = dO
		dS = bD
		goto r
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if Zp == 0 {
		xq = aP
		xr = ab
		xs = dO
		xt = bD
		goto tF
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if o4 <= aP {
		dQ = aP
		dR = ab
		bE = dO
		dS = bD
		goto r
	}
	if aP < 0 {
		goto tL
	}
	dP = aP
tM:
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if Zq&32 == 0 {
		goto tN
	}
	xn = 2
	Zr = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	o7 = *(*int32)(unsafe.Add(a, uint32(Zr+dP<<(uint(xn)%32))))
	if o7 == -1 {
		dQ = dP
		dR = ab
		bE = xn
		dS = o7
		goto r
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	o8 = o7
	o9 = Zs
tO:
	Zt = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	Zu = *(*int32)(unsafe.Add(a, uint32(o9+dP<<2)))
	ka = Zu - o8
	kb = Zt
	pa = o9
	kc = o8
	goto tB
tL:
	o5 = aP + o4
	if o5 <= 0 {
		dQ = o5
		dR = ab
		bE = dO
		dS = bD
		goto r
	}
	dP = o5
	goto tM
tN:
	xl = 2
	xm = ab + 36
	o6 = *(*int32)(unsafe.Add(a, uint32(xm+dP<<(uint(xl)%32))))
	if o6 == -1 {
		dQ = dP
		dR = ab
		bE = xl
		dS = o6
		goto r
	}
	o8 = o6
	o9 = xm + o4<<2
	goto tO
tC:
	m.StepsLeft = b - 1
	Zw = Fn7620(m, kb, kc, ka)
	a = m.M
	b = m.StepsLeft
	Zx = m.G1
	if Zx == 1 {
		xv = ka
		xw = kb
		xx = pa
		xy = kc
		xz = 0
		goto aP
	}
	xp = Zw
	goto tD
tE:
	xA = bE
	goto aO
tG:
	ZA = *(*int32)(unsafe.Add(a, _consts[4]))
	pb = ZA
	goto tH
tI:
	m.StepsLeft = b - 1
	Fn3992(m, pb, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	xu = 1
	ZC = m.G1
	if ZC == xu {
		xv = pb
		xw = xr
		xx = xs
		xy = xt
		xz = xu
		goto aP
	}
	goto tJ
tK:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	xB = 2
	pc = 0
	ZP = m.G1
	if ZP == xB {
		goto tP
	}
	aQ = xB
	ac = ak
	xC = pc
	xD = pc
tQ:
	ZY = m.G1
	if ZY == 2 {
		goto tR
	}
	pd = pc
tS:
	Z5 = m.G1
	if Z5 == 0 {
		goto tT
	}
	dT = xC
	bF = xD
tU:
	Z6 = m.G1
	if Z6 == 0 {
		goto tV
	}
	kf = aQ
	kg = ac
	pk = dT
	kh = bF
tW:
	aad = m.G1
	xI = 0
	if base.B2i32(aad == xI)|base.B2i32(pd == xI) != 0 {
		goto tX
	}
	xJ = pk
tY:
	dV = kf
	dW = kg
	bG = xJ
	dX = kh
s:
	aag = m.G1
	if aag == 0 {
		goto tZ
	}
	xK = dV
	xL = dW
	xM = bG
	xN = dX
t0:
	aah = m.G1
	if aah == 0 {
		goto t1
	}
	pl = xK
t2:
	aaj = m.G1
	if base.B2i32(aaj == 0)|base.B2i32(pd == 1) != 0 {
		goto t3
	}
t4:
	aal = m.G1
	if aal == 0 {
		goto t5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	aav = m.G1
	if aav == 1 {
		e = aw
		f = ak
		g = aZ
		h = aO
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 75
		goto a
	}
	ar = xU
	goto cw
tP:
	ZQ = m.G2
	ZR = m.G2
	ZS = *(*int32)(unsafe.Add(a, uint32(ZR)))
	*(*int32)(unsafe.Add(a, uint32(ZQ))) = ZS - 16
	ZT = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(ZT)))
	ZU = *(*int32)(unsafe.Add(a, uint32(ke)))
	ZV = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	ZW = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	ZX = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	aQ = ZU
	ac = ZX
	xC = ZV
	xD = ZW
	goto tQ
aR:
	aam = m.G2
	aan = *(*int32)(unsafe.Add(a, uint32(aam)))
	*(*int32)(unsafe.Add(a, uint32(aan))) = xT
	aao = m.G2
	aap = m.G2
	aaq = *(*int32)(unsafe.Add(a, uint32(aap)))
	*(*int32)(unsafe.Add(a, uint32(aao))) = aaq + 4
	aar = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(aar)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = xP
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = xQ
	*(*int32)(unsafe.Add(a, uint32(ki)+8)) = xR
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = xS
	aas = m.G2
	aat = m.G2
	aau = *(*int32)(unsafe.Add(a, uint32(aat)))
	*(*int32)(unsafe.Add(a, uint32(aas))) = aau + 16
	xU = 0
	goto aQ
tR:
	ZZ = m.G2
	Z0 = m.G2
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)))
	*(*int32)(unsafe.Add(a, uint32(ZZ))) = Z1 - 4
	Z2 = m.G2
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)))
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)))
	pd = Z4
	goto tS
tT:
	xE = 2
	dT = xE
	bF = base.B2i32(ac == xE)
	goto tU
tV:
	if bF != 0 {
		dV = aQ
		dW = ac
		bG = dT
		dX = bF
		goto s
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if Z7 == 0 {
		xK = aQ
		xL = ac
		xM = dT
		xN = bF
		goto t0
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if pe <= aQ {
		dV = aQ
		dW = ac
		bG = dT
		dX = bF
		goto s
	}
	if aQ < 0 {
		goto t6
	}
	dU = aQ
t7:
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if Z8&32 == 0 {
		goto t8
	}
	xH = 2
	Z9 = *(*int32)(unsafe.Add(a, uint32(ac+44)))
	ph = *(*int32)(unsafe.Add(a, uint32(Z9+dU<<(uint(xH)%32))))
	if ph == -1 {
		dV = dU
		dW = ac
		bG = xH
		dX = ph
		goto s
	}
	aaa = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	pi = ph
	pj = aaa
t9:
	aab = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aac = *(*int32)(unsafe.Add(a, uint32(pj+dU<<2)))
	kf = aac - pi
	kg = aab
	pk = pj
	kh = pi
	goto tW
t6:
	pf = aQ + pe
	if pf <= 0 {
		dV = pf
		dW = ac
		bG = dT
		dX = bF
		goto s
	}
	dU = pf
	goto t7
t8:
	xF = 2
	xG = ac + 36
	pg = *(*int32)(unsafe.Add(a, uint32(xG+dU<<(uint(xF)%32))))
	if pg == -1 {
		dV = dU
		dW = ac
		bG = xF
		dX = pg
		goto s
	}
	pi = pg
	pj = xG + pe<<2
	goto t9
tX:
	m.StepsLeft = b - 1
	aae = Fn7620(m, kg, kh, kf)
	a = m.M
	b = m.StepsLeft
	aaf = m.G1
	if aaf == 1 {
		xP = kf
		xQ = kg
		xR = pk
		xS = kh
		xT = 0
		goto aR
	}
	xJ = aae
	goto tY
tZ:
	xU = bG
	goto aQ
t1:
	aai = *(*int32)(unsafe.Add(a, _consts[4]))
	pl = aai
	goto t2
t3:
	m.StepsLeft = b - 1
	Fn3992(m, pl, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	xO = 1
	aak = m.G1
	if aak == xO {
		xP = pl
		xQ = xL
		xR = xM
		xS = xN
		xT = xO
		goto aR
	}
	goto t4
t5:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	pm = 0
	aax = m.G1
	if aax == 2 {
		goto ua
	}
	aR = 3
	ad = ak
	xV = pm
	xW = pm
ub:
	aaG = m.G1
	if aaG == 2 {
		goto uc
	}
	pn = pm
ud:
	aaN = m.G1
	if aaN == 0 {
		goto ue
	}
	dY = xV
	bH = xW
uf:
	aaO = m.G1
	if aaO == 0 {
		goto ug
	}
	kk = aR
	kl = ad
	pu = dY
	km = bH
uh:
	aaV = m.G1
	x1 = 0
	if base.B2i32(aaV == x1)|base.B2i32(pn == x1) != 0 {
		goto ui
	}
	x2 = pu
uj:
	d0 = kk
	d1 = kl
	bI = x2
	d2 = km
t:
	aaY = m.G1
	if aaY == 0 {
		goto uk
	}
	x3 = d0
	x4 = d1
	x5 = bI
	x6 = d2
ul:
	aaZ = m.G1
	if aaZ == 0 {
		goto um
	}
	pv = x3
un:
	aa1 = m.G1
	if base.B2i32(aa1 == 0)|base.B2i32(pn == 1) != 0 {
		goto uo
	}
up:
	aa3 = m.G1
	if aa3 == 0 {
		goto uq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	abd = m.G1
	if abd == 1 {
		e = aw
		f = ak
		g = ar
		h = aO
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 76
		goto a
	}
	I = yd
	goto cy
ua:
	aay = m.G2
	aaz = m.G2
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)))
	*(*int32)(unsafe.Add(a, uint32(aay))) = aaA - 16
	aaB = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(aaB)))
	aaC = *(*int32)(unsafe.Add(a, uint32(kj)))
	aaD = *(*int32)(unsafe.Add(a, uint32(kj)+8))
	aaE = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	aaF = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	aR = aaC
	ad = aaF
	xV = aaD
	xW = aaE
	goto ub
aT:
	aa4 = m.G2
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)))
	*(*int32)(unsafe.Add(a, uint32(aa5))) = yc
	aa6 = m.G2
	aa7 = m.G2
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)))
	*(*int32)(unsafe.Add(a, uint32(aa6))) = aa8 + 4
	aa9 = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(aa9)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = x8
	*(*int32)(unsafe.Add(a, uint32(kn)+4)) = x9
	*(*int32)(unsafe.Add(a, uint32(kn)+8)) = ya
	*(*int32)(unsafe.Add(a, uint32(kn)+12)) = yb
	aba = m.G2
	abb = m.G2
	abc = *(*int32)(unsafe.Add(a, uint32(abb)))
	*(*int32)(unsafe.Add(a, uint32(aba))) = abc + 16
	yd = 0
	goto aS
uc:
	aaH = m.G2
	aaI = m.G2
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaI)))
	*(*int32)(unsafe.Add(a, uint32(aaH))) = aaJ - 4
	aaK = m.G2
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)))
	aaM = *(*int32)(unsafe.Add(a, uint32(aaL)))
	pn = aaM
	goto ud
ue:
	xX = 2
	dY = xX
	bH = base.B2i32(ad == xX)
	goto uf
ug:
	if bH != 0 {
		d0 = aR
		d1 = ad
		bI = dY
		d2 = bH
		goto t
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	if aaP == 0 {
		x3 = aR
		x4 = ad
		x5 = dY
		x6 = bH
		goto ul
	}
	po = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if po <= aR {
		d0 = aR
		d1 = ad
		bI = dY
		d2 = bH
		goto t
	}
	if aR < 0 {
		goto ur
	}
	dZ = aR
us:
	aaQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if aaQ&32 == 0 {
		goto ut
	}
	x0 = 2
	aaR = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	pr = *(*int32)(unsafe.Add(a, uint32(aaR+dZ<<(uint(x0)%32))))
	if pr == -1 {
		d0 = dZ
		d1 = ad
		bI = x0
		d2 = pr
		goto t
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	ps = pr
	pt = aaS
uu:
	aaT = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aaU = *(*int32)(unsafe.Add(a, uint32(pt+dZ<<2)))
	kk = aaU - ps
	kl = aaT
	pu = pt
	km = ps
	goto uh
ur:
	pp = aR + po
	if pp <= 0 {
		d0 = pp
		d1 = ad
		bI = dY
		d2 = bH
		goto t
	}
	dZ = pp
	goto us
ut:
	xY = 2
	xZ = ad + 36
	pq = *(*int32)(unsafe.Add(a, uint32(xZ+dZ<<(uint(xY)%32))))
	if pq == -1 {
		d0 = dZ
		d1 = ad
		bI = xY
		d2 = pq
		goto t
	}
	ps = pq
	pt = xZ + po<<2
	goto uu
ui:
	m.StepsLeft = b - 1
	aaW = Fn7620(m, kl, km, kk)
	a = m.M
	b = m.StepsLeft
	aaX = m.G1
	if aaX == 1 {
		x8 = kk
		x9 = kl
		ya = pu
		yb = km
		yc = 0
		goto aT
	}
	x2 = aaW
	goto uj
uk:
	yd = bI
	goto aS
um:
	aa0 = *(*int32)(unsafe.Add(a, _consts[4]))
	pv = aa0
	goto un
uo:
	m.StepsLeft = b - 1
	Fn3992(m, pv, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	x7 = 1
	aa2 = m.G1
	if aa2 == x7 {
		x8 = pv
		x9 = x4
		ya = x5
		yb = x6
		yc = x7
		goto aT
	}
	goto up
uq:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	pw = 0
	abf = m.G1
	if abf == 2 {
		goto uv
	}
	aS = 4
	ae = ak
	ye = pw
	yf = pw
uw:
	abo = m.G1
	if abo == 2 {
		goto ux
	}
	px = pw
uy:
	abv = m.G1
	if abv == 0 {
		goto uz
	}
	d3 = ye
	bJ = yf
uA:
	abw = m.G1
	if abw == 0 {
		goto uB
	}
	kp = aS
	kq = ae
	pE = d3
	kr = bJ
uC:
	abD = m.G1
	yk = 0
	if base.B2i32(abD == yk)|base.B2i32(px == yk) != 0 {
		goto uD
	}
	yl = pE
uE:
	d5 = kp
	d6 = kq
	bK = yl
	d7 = kr
u:
	abG = m.G1
	if abG == 0 {
		goto uF
	}
	ym = d5
	yn = d6
	yo = bK
	yp = d7
uG:
	abH = m.G1
	if abH == 0 {
		goto uH
	}
	pF = ym
uI:
	abJ = m.G1
	if base.B2i32(abJ == 0)|base.B2i32(px == 1) != 0 {
		goto uJ
	}
uK:
	abL = m.G1
	if abL == 0 {
		goto uL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	abV = m.G1
	if abV == 1 {
		e = aw
		f = ak
		g = ar
		h = I
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 77
		goto a
	}
	E = yw
	goto cA
uv:
	abg = m.G2
	abh = m.G2
	abi = *(*int32)(unsafe.Add(a, uint32(abh)))
	*(*int32)(unsafe.Add(a, uint32(abg))) = abi - 16
	abj = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(abj)))
	abk = *(*int32)(unsafe.Add(a, uint32(ko)))
	abl = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	abm = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	abn = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	aS = abk
	ae = abn
	ye = abl
	yf = abm
	goto uw
aV:
	abM = m.G2
	abN = *(*int32)(unsafe.Add(a, uint32(abM)))
	*(*int32)(unsafe.Add(a, uint32(abN))) = yv
	abO = m.G2
	abP = m.G2
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)))
	*(*int32)(unsafe.Add(a, uint32(abO))) = abQ + 4
	abR = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(abR)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = yr
	*(*int32)(unsafe.Add(a, uint32(ks)+4)) = ys
	*(*int32)(unsafe.Add(a, uint32(ks)+8)) = yt
	*(*int32)(unsafe.Add(a, uint32(ks)+12)) = yu
	abS = m.G2
	abT = m.G2
	abU = *(*int32)(unsafe.Add(a, uint32(abT)))
	*(*int32)(unsafe.Add(a, uint32(abS))) = abU + 16
	yw = 0
	goto aU
ux:
	abp = m.G2
	abq = m.G2
	abr = *(*int32)(unsafe.Add(a, uint32(abq)))
	*(*int32)(unsafe.Add(a, uint32(abp))) = abr - 4
	abs = m.G2
	abt = *(*int32)(unsafe.Add(a, uint32(abs)))
	abu = *(*int32)(unsafe.Add(a, uint32(abt)))
	px = abu
	goto uy
uz:
	yg = 2
	d3 = yg
	bJ = base.B2i32(ae == yg)
	goto uA
uB:
	if bJ != 0 {
		d5 = aS
		d6 = ae
		bK = d3
		d7 = bJ
		goto u
	}
	abx = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if abx == 0 {
		ym = aS
		yn = ae
		yo = d3
		yp = bJ
		goto uG
	}
	py = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if py <= aS {
		d5 = aS
		d6 = ae
		bK = d3
		d7 = bJ
		goto u
	}
	if aS < 0 {
		goto uM
	}
	d4 = aS
uN:
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if aby&32 == 0 {
		goto uO
	}
	yj = 2
	abz = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	pB = *(*int32)(unsafe.Add(a, uint32(abz+d4<<(uint(yj)%32))))
	if pB == -1 {
		d5 = d4
		d6 = ae
		bK = yj
		d7 = pB
		goto u
	}
	abA = *(*int32)(unsafe.Add(a, uint32(ae+48)))
	pC = pB
	pD = abA
uP:
	abB = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	abC = *(*int32)(unsafe.Add(a, uint32(pD+d4<<2)))
	kp = abC - pC
	kq = abB
	pE = pD
	kr = pC
	goto uC
uM:
	pz = aS + py
	if pz <= 0 {
		d5 = pz
		d6 = ae
		bK = d3
		d7 = bJ
		goto u
	}
	d4 = pz
	goto uN
uO:
	yh = 2
	yi = ae + 36
	pA = *(*int32)(unsafe.Add(a, uint32(yi+d4<<(uint(yh)%32))))
	if pA == -1 {
		d5 = d4
		d6 = ae
		bK = yh
		d7 = pA
		goto u
	}
	pC = pA
	pD = yi + py<<2
	goto uP
uD:
	m.StepsLeft = b - 1
	abE = Fn7620(m, kq, kr, kp)
	a = m.M
	b = m.StepsLeft
	abF = m.G1
	if abF == 1 {
		yr = kp
		ys = kq
		yt = pE
		yu = kr
		yv = 0
		goto aV
	}
	yl = abE
	goto uE
uF:
	yw = bK
	goto aU
uH:
	abI = *(*int32)(unsafe.Add(a, _consts[4]))
	pF = abI
	goto uI
uJ:
	m.StepsLeft = b - 1
	Fn3992(m, pF, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	yq = 1
	abK = m.G1
	if abK == yq {
		yr = pF
		ys = yn
		yt = yo
		yu = yp
		yv = yq
		goto aV
	}
	goto uK
uL:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	kt = aq
	goto cC
cD:
	if kt != 0 {
		yI = aw
		ah = kt
		goto cP
	}
	abY = *(*int32)(unsafe.Add(a, _consts[23]))
	fN = abY
	goto cE
cF:
	yx = abZ
	goto cG
cH:
	ab0 = m.G1
	if base.B2i32(ab0 == 0)|base.B2i32(d == 78) != 0 {
		goto uQ
	}
	pG = fN
uR:
	ab3 = m.G1
	if ab3 == 0 {
		goto uS
	}
uT:
	pH = pG
	goto cI
uQ:
	m.StepsLeft = b - 1
	ab1 = Fn7938(m, 16837903, 3)
	a = m.M
	b = m.StepsLeft
	ab2 = m.G1
	if ab2 == 1 {
		e = aw
		f = E
		g = ar
		h = I
		i = fN
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 78
		goto a
	}
	pG = ab1
	goto uR
uS:
	*(*int32)(unsafe.Add(a, _consts[23])) = pG
	goto uT
cJ:
	m.StepsLeft = b - 1
	ab5 = Fn7944(m, pH)
	a = m.M
	b = m.StepsLeft
	fO = ab5
	goto cK
cL:
	fP = 0
	ab7 = m.G1
	if ab7 == 2 {
		goto uU
	}
	pI = aw
	d9 = 10
	ku = fP
	yy = fP
	kv = fP
	kw = fP
uV:
	aci = m.G1
	if aci == 2 {
		goto uW
	}
	fQ = fP
uX:
	acp = m.G1
	if acp == 0 {
		goto uY
	}
	ky = pI
	bL = yy
uZ:
	acr = m.G1
	yz = 0
	if base.B2i32(acr == yz)|base.B2i32(fQ == yz) != 0 {
		goto u0
	}
	yA = ky
u1:
	acu = m.G1
	if acu == 0 {
		goto u2
	}
	kz = yA
u3:
	acw = m.G1
	if base.B2i32(acw == 0)|base.B2i32(fQ == 1) != 0 {
		goto u4
	}
u5:
	acy = m.G1
	if acy == 0 {
		goto u6
	}
	kA = kz
	kB = kv
	kC = kw
u7:
	acC = m.G1
	if base.B2i32(acC == 0)|base.B2i32(fQ == 2) != 0 {
		goto u8
	}
	fR = kA
u9:
	acF = m.G1
	if acF != 0 {
		goto va
	}
	pK = base.B2i32(ku == 0)
vb:
	acG = m.G1
	if acG == 0 {
		goto vc
	}
	kD = fR
vd:
	acI = m.G1
	if base.B2i32(acI == 0)|base.B2i32(fQ == 3) != 0 {
		goto ve
	}
vf:
	acK = m.G1
	if acK == 0 {
		goto vg
	}
	kE = kD
aW:
	acL = m.G1
	if acL == 0 {
		goto vh
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	acV = m.G1
	if acV == 1 {
		e = aw
		f = E
		g = ar
		h = I
		i = fO
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 79
		goto a
	}
	kK = yG
	goto cM
uU:
	ab8 = m.G2
	ab9 = m.G2
	aca = *(*int32)(unsafe.Add(a, uint32(ab9)))
	*(*int32)(unsafe.Add(a, uint32(ab8))) = aca - 24
	acb = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(acb)))
	acc = *(*int32)(unsafe.Add(a, uint32(d8)))
	acd = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	ace = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	acf = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	acg = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	ach = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	pI = acc
	d9 = ach
	ku = acd
	yy = ace
	kv = acf
	kw = acg
	goto uV
H:
	acM = m.G2
	acN = *(*int32)(unsafe.Add(a, uint32(acM)))
	*(*int32)(unsafe.Add(a, uint32(acN))) = kJ
	acO = m.G2
	acP = m.G2
	acQ = *(*int32)(unsafe.Add(a, uint32(acP)))
	*(*int32)(unsafe.Add(a, uint32(acO))) = acQ + 4
	acR = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(acR)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = kF
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = ku
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(ea)+16)) = kH
	*(*int32)(unsafe.Add(a, uint32(ea)+20)) = kI
	acS = m.G2
	acT = m.G2
	acU = *(*int32)(unsafe.Add(a, uint32(acT)))
	*(*int32)(unsafe.Add(a, uint32(acS))) = acU + 24
	yG = 0
	goto aX
uW:
	acj = m.G2
	ack = m.G2
	acl = *(*int32)(unsafe.Add(a, uint32(ack)))
	*(*int32)(unsafe.Add(a, uint32(acj))) = acl - 4
	acm = m.G2
	acn = *(*int32)(unsafe.Add(a, uint32(acm)))
	aco = *(*int32)(unsafe.Add(a, uint32(acn)))
	fQ = aco
	goto uX
uY:
	acq = m.G0
	kx = acq - 16
	m.G0 = kx
	*(*int32)(unsafe.Add(a, uint32(kx)+12)) = pI
	ky = kx + 12
	bL = kx
	goto uZ
u0:
	m.StepsLeft = b - 1
	acs = Fn7605(m, ky)
	a = m.M
	b = m.StepsLeft
	act = m.G1
	if act == 1 {
		kF = ky
		kG = d9
		kH = kv
		kI = kw
		kJ = 0
		goto H
	}
	yA = acs
	goto u1
u2:
	acv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	kz = acv
	goto u3
u4:
	m.StepsLeft = b - 1
	Fn7609(m, kz)
	a = m.M
	b = m.StepsLeft
	yB = 1
	acx = m.G1
	if acx == yB {
		kF = kz
		kG = d9
		kH = kv
		kI = kw
		kJ = yB
		goto H
	}
	goto u5
u6:
	pJ = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	yC = pJ + 16
	acz = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+1)))
	if acz&32 != 0 {
		goto vi
	}
	yD = yC
vj:
	if ku != 0 {
		goto vk
	}
	yE = bL + 8
vl:
	acB = *(*int32)(unsafe.Add(a, uint32(pJ+12)))
	kA = acB
	kB = yD
	kC = yE
	goto u7
vi:
	acA = *(*int32)(unsafe.Add(a, uint32(yC)))
	yD = acA
	goto vj
vk:
	yE = 0
	goto vl
u8:
	m.StepsLeft = b - 1
	acD = Fn3280(m, kB, kA, kC, 0, d9, 7)
	a = m.M
	b = m.StepsLeft
	acE = m.G1
	if acE == 1 {
		kF = kA
		kG = d9
		kH = kB
		kI = kC
		kJ = 2
		goto H
	}
	fR = acD
	goto u9
va:
	pK = d9
	goto vb
vc:
	if pK != 0 {
		kE = fR
		goto aW
	}
	if fR != 2 {
		kE = fR
		goto aW
	}
	acH = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	kD = acH
	goto vd
ve:
	m.StepsLeft = b - 1
	Fn3285(m, kD)
	a = m.M
	b = m.StepsLeft
	acJ = m.G1
	if acJ == 1 {
		kF = kD
		kG = pK
		kH = kB
		kI = kC
		kJ = 3
		goto H
	}
	goto vf
vg:
	base.Wasm_trap_unreachable()
	for {
	}
vh:
	m.G0 = bL + 16
	if kE == 2 {
		goto vm
	}
	yF = kE
vn:
	yG = yF
	goto aX
vm:
	yF = 1
	goto vn
cN:
	m.StepsLeft = b - 1
	acX = Fn4774(m, c, fO, kK)
	a = m.M
	b = m.StepsLeft
	acY = m.G1
	if acY == 1 {
		e = kK
		f = E
		g = ar
		h = I
		i = fO
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 80
		goto a
	}
	yH = acX
	goto cO
cQ:
	kL = yI
	goto cR
cS:
	if kL != 0 {
		yU = kL
		fX = ar
		goto c4
	}
	ac1 = *(*int32)(unsafe.Add(a, _consts[24]))
	fS = ac1
	goto cT
cU:
	yJ = ac2
	goto cV
cW:
	ac3 = m.G1
	if base.B2i32(ac3 == 0)|base.B2i32(d == 81) != 0 {
		goto vo
	}
	pL = fS
vp:
	ac6 = m.G1
	if ac6 == 0 {
		goto vq
	}
vr:
	pM = pL
	goto cX
vo:
	m.StepsLeft = b - 1
	ac4 = Fn7938(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	ac5 = m.G1
	if ac5 == 1 {
		e = fS
		f = E
		g = ar
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 81
		goto a
	}
	pL = ac4
	goto vp
vq:
	*(*int32)(unsafe.Add(a, _consts[24])) = pL
	goto vr
cY:
	m.StepsLeft = b - 1
	ac8 = Fn7944(m, pM)
	a = m.M
	b = m.StepsLeft
	fT = ac8
	goto cZ
c0:
	fU = 0
	ada = m.G1
	if ada == 2 {
		goto vs
	}
	pN = ar
	ec = 10
	kM = fU
	yK = fU
	kN = fU
	kO = fU
vt:
	adl = m.G1
	if adl == 2 {
		goto vu
	}
	fV = fU
vv:
	ads = m.G1
	if ads == 0 {
		goto vw
	}
	kQ = pN
	bM = yK
vx:
	adu = m.G1
	yL = 0
	if base.B2i32(adu == yL)|base.B2i32(fV == yL) != 0 {
		goto vy
	}
	yM = kQ
vz:
	adx = m.G1
	if adx == 0 {
		goto vA
	}
	kR = yM
vB:
	adz = m.G1
	if base.B2i32(adz == 0)|base.B2i32(fV == 1) != 0 {
		goto vC
	}
vD:
	adB = m.G1
	if adB == 0 {
		goto vE
	}
	kS = kR
	kT = kN
	kU = kO
vF:
	adF = m.G1
	if base.B2i32(adF == 0)|base.B2i32(fV == 2) != 0 {
		goto vG
	}
	fW = kS
vH:
	adI = m.G1
	if adI != 0 {
		goto vI
	}
	pP = base.B2i32(kM == 0)
vJ:
	adJ = m.G1
	if adJ == 0 {
		goto vK
	}
	kV = fW
vL:
	adL = m.G1
	if base.B2i32(adL == 0)|base.B2i32(fV == 3) != 0 {
		goto vM
	}
vN:
	adN = m.G1
	if adN == 0 {
		goto vO
	}
	kW = kV
aY:
	adO = m.G1
	if adO == 0 {
		goto vP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	adY = m.G1
	if adY == 1 {
		e = fT
		f = E
		g = ar
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 82
		goto a
	}
	k2 = yS
	goto c1
vs:
	adb = m.G2
	adc = m.G2
	add = *(*int32)(unsafe.Add(a, uint32(adc)))
	*(*int32)(unsafe.Add(a, uint32(adb))) = add - 24
	ade = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ade)))
	adf = *(*int32)(unsafe.Add(a, uint32(eb)))
	adg = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	adh = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	adi = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	adj = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	adk = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	pN = adf
	ec = adk
	kM = adg
	yK = adh
	kN = adi
	kO = adj
	goto vt
I:
	adP = m.G2
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)))
	*(*int32)(unsafe.Add(a, uint32(adQ))) = k1
	adR = m.G2
	adS = m.G2
	adT = *(*int32)(unsafe.Add(a, uint32(adS)))
	*(*int32)(unsafe.Add(a, uint32(adR))) = adT + 4
	adU = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(adU)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = kX
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = kY
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = kM
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = kZ
	*(*int32)(unsafe.Add(a, uint32(ed)+20)) = k0
	adV = m.G2
	adW = m.G2
	adX = *(*int32)(unsafe.Add(a, uint32(adW)))
	*(*int32)(unsafe.Add(a, uint32(adV))) = adX + 24
	yS = 0
	goto aZ
vu:
	adm = m.G2
	adn = m.G2
	ado = *(*int32)(unsafe.Add(a, uint32(adn)))
	*(*int32)(unsafe.Add(a, uint32(adm))) = ado - 4
	adp = m.G2
	adq = *(*int32)(unsafe.Add(a, uint32(adp)))
	adr = *(*int32)(unsafe.Add(a, uint32(adq)))
	fV = adr
	goto vv
vw:
	adt = m.G0
	kP = adt - 16
	m.G0 = kP
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = pN
	kQ = kP + 12
	bM = kP
	goto vx
vy:
	m.StepsLeft = b - 1
	adv = Fn7605(m, kQ)
	a = m.M
	b = m.StepsLeft
	adw = m.G1
	if adw == 1 {
		kX = kQ
		kY = ec
		kZ = kN
		k0 = kO
		k1 = 0
		goto I
	}
	yM = adv
	goto vz
vA:
	ady = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	kR = ady
	goto vB
vC:
	m.StepsLeft = b - 1
	Fn7609(m, kR)
	a = m.M
	b = m.StepsLeft
	yN = 1
	adA = m.G1
	if adA == yN {
		kX = kR
		kY = ec
		kZ = kN
		k0 = kO
		k1 = yN
		goto I
	}
	goto vD
vE:
	pO = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	yO = pO + 16
	adC = int32(*(*uint8)(unsafe.Add(a, uint32(pO)+1)))
	if adC&32 != 0 {
		goto vQ
	}
	yP = yO
vR:
	if kM != 0 {
		goto vS
	}
	yQ = bM + 8
vT:
	adE = *(*int32)(unsafe.Add(a, uint32(pO+12)))
	kS = adE
	kT = yP
	kU = yQ
	goto vF
vQ:
	adD = *(*int32)(unsafe.Add(a, uint32(yO)))
	yP = adD
	goto vR
vS:
	yQ = 0
	goto vT
vG:
	m.StepsLeft = b - 1
	adG = Fn3280(m, kT, kS, kU, 0, ec, 7)
	a = m.M
	b = m.StepsLeft
	adH = m.G1
	if adH == 1 {
		kX = kS
		kY = ec
		kZ = kT
		k0 = kU
		k1 = 2
		goto I
	}
	fW = adG
	goto vH
vI:
	pP = ec
	goto vJ
vK:
	if pP != 0 {
		kW = fW
		goto aY
	}
	if fW != 2 {
		kW = fW
		goto aY
	}
	adK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	kV = adK
	goto vL
vM:
	m.StepsLeft = b - 1
	Fn3285(m, kV)
	a = m.M
	b = m.StepsLeft
	adM = m.G1
	if adM == 1 {
		kX = kV
		kY = pP
		kZ = kT
		k0 = kU
		k1 = 3
		goto I
	}
	goto vN
vO:
	base.Wasm_trap_unreachable()
	for {
	}
vP:
	m.G0 = bM + 16
	if kW == 2 {
		goto vU
	}
	yR = kW
vV:
	yS = yR
	goto aZ
vU:
	yR = 1
	goto vV
c2:
	m.StepsLeft = b - 1
	ad0 = Fn4774(m, c, fT, k2)
	a = m.M
	b = m.StepsLeft
	ad1 = m.G1
	if ad1 == 1 {
		e = fT
		f = E
		g = k2
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 83
		goto a
	}
	yT = ad0
	goto c3
c5:
	k3 = yU
	goto c6
c7:
	if k3 != 0 {
		pV = k3
		eh = fX
		goto dj
	}
	ad4 = *(*int32)(unsafe.Add(a, _consts[25]))
	fY = ad4
	goto c8
c9:
	yV = ad5
	goto da
db:
	ad6 = m.G1
	if base.B2i32(ad6 == 0)|base.B2i32(d == 84) != 0 {
		goto vW
	}
	pQ = fY
vX:
	ad9 = m.G1
	if ad9 == 0 {
		goto vY
	}
vZ:
	pR = pQ
	goto dc
vW:
	m.StepsLeft = b - 1
	ad7 = Fn7938(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	ad8 = m.G1
	if ad8 == 1 {
		e = fY
		f = E
		g = fX
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 84
		goto a
	}
	pQ = ad7
	goto vX
vY:
	*(*int32)(unsafe.Add(a, _consts[25])) = pQ
	goto vZ
dd:
	m.StepsLeft = b - 1
	aeb = Fn7944(m, pR)
	a = m.M
	b = m.StepsLeft
	fZ = aeb
	goto de
df:
	f0 = 0
	aed = m.G1
	if aed == 2 {
		goto v0
	}
	pS = I
	ef = 10
	k4 = f0
	yW = f0
	k5 = f0
	k6 = f0
v1:
	aeo = m.G1
	if aeo == 2 {
		goto v2
	}
	f1 = f0
v3:
	aev = m.G1
	if aev == 0 {
		goto v4
	}
	k8 = pS
	bN = yW
v5:
	aex = m.G1
	yX = 0
	if base.B2i32(aex == yX)|base.B2i32(f1 == yX) != 0 {
		goto v6
	}
	yY = k8
v7:
	aeA = m.G1
	if aeA == 0 {
		goto v8
	}
	k9 = yY
v9:
	aeC = m.G1
	if base.B2i32(aeC == 0)|base.B2i32(f1 == 1) != 0 {
		goto wa
	}
wb:
	aeE = m.G1
	if aeE == 0 {
		goto wc
	}
	la = k9
	lb = k5
	lc = k6
wd:
	aeI = m.G1
	if base.B2i32(aeI == 0)|base.B2i32(f1 == 2) != 0 {
		goto we
	}
	f2 = la
wf:
	aeL = m.G1
	if aeL != 0 {
		goto wg
	}
	pU = base.B2i32(k4 == 0)
wh:
	aeM = m.G1
	if aeM == 0 {
		goto wi
	}
	ld = f2
wj:
	aeO = m.G1
	if base.B2i32(aeO == 0)|base.B2i32(f1 == 3) != 0 {
		goto wk
	}
wl:
	aeQ = m.G1
	if aeQ == 0 {
		goto wm
	}
	le = ld
a0:
	aeR = m.G1
	if aeR == 0 {
		goto wn
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ae1 = m.G1
	if ae1 == 1 {
		e = fZ
		f = E
		g = fX
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 85
		goto a
	}
	lk = y4
	goto dg
v0:
	aee = m.G2
	aef = m.G2
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)))
	*(*int32)(unsafe.Add(a, uint32(aee))) = aeg - 24
	aeh = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(aeh)))
	aei = *(*int32)(unsafe.Add(a, uint32(ee)))
	aej = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aek = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ael = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	aem = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	aen = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	pS = aei
	ef = aen
	k4 = aej
	yW = aek
	k5 = ael
	k6 = aem
	goto v1
J:
	aeS = m.G2
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)))
	*(*int32)(unsafe.Add(a, uint32(aeT))) = lj
	aeU = m.G2
	aeV = m.G2
	aeW = *(*int32)(unsafe.Add(a, uint32(aeV)))
	*(*int32)(unsafe.Add(a, uint32(aeU))) = aeW + 4
	aeX = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(aeX)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = lf
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = lg
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = k4
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(eg)+16)) = lh
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = li
	aeY = m.G2
	aeZ = m.G2
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)))
	*(*int32)(unsafe.Add(a, uint32(aeY))) = ae0 + 24
	y4 = 0
	goto a1
v2:
	aep = m.G2
	aeq = m.G2
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)))
	*(*int32)(unsafe.Add(a, uint32(aep))) = aer - 4
	aes = m.G2
	aet = *(*int32)(unsafe.Add(a, uint32(aes)))
	aeu = *(*int32)(unsafe.Add(a, uint32(aet)))
	f1 = aeu
	goto v3
v4:
	aew = m.G0
	k7 = aew - 16
	m.G0 = k7
	*(*int32)(unsafe.Add(a, uint32(k7)+12)) = pS
	k8 = k7 + 12
	bN = k7
	goto v5
v6:
	m.StepsLeft = b - 1
	aey = Fn7605(m, k8)
	a = m.M
	b = m.StepsLeft
	aez = m.G1
	if aez == 1 {
		lf = k8
		lg = ef
		lh = k5
		li = k6
		lj = 0
		goto J
	}
	yY = aey
	goto v7
v8:
	aeB = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	k9 = aeB
	goto v9
wa:
	m.StepsLeft = b - 1
	Fn7609(m, k9)
	a = m.M
	b = m.StepsLeft
	yZ = 1
	aeD = m.G1
	if aeD == yZ {
		lf = k9
		lg = ef
		lh = k5
		li = k6
		lj = yZ
		goto J
	}
	goto wb
wc:
	pT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	y0 = pT + 16
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+1)))
	if aeF&32 != 0 {
		goto wo
	}
	y1 = y0
wp:
	if k4 != 0 {
		goto wq
	}
	y2 = bN + 8
wr:
	aeH = *(*int32)(unsafe.Add(a, uint32(pT+12)))
	la = aeH
	lb = y1
	lc = y2
	goto wd
wo:
	aeG = *(*int32)(unsafe.Add(a, uint32(y0)))
	y1 = aeG
	goto wp
wq:
	y2 = 0
	goto wr
we:
	m.StepsLeft = b - 1
	aeJ = Fn3280(m, lb, la, lc, 0, ef, 7)
	a = m.M
	b = m.StepsLeft
	aeK = m.G1
	if aeK == 1 {
		lf = la
		lg = ef
		lh = lb
		li = lc
		lj = 2
		goto J
	}
	f2 = aeJ
	goto wf
wg:
	pU = ef
	goto wh
wi:
	if pU != 0 {
		le = f2
		goto a0
	}
	if f2 != 2 {
		le = f2
		goto a0
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ld = aeN
	goto wj
wk:
	m.StepsLeft = b - 1
	Fn3285(m, ld)
	a = m.M
	b = m.StepsLeft
	aeP = m.G1
	if aeP == 1 {
		lf = ld
		lg = pU
		lh = lb
		li = lc
		lj = 3
		goto J
	}
	goto wl
wm:
	base.Wasm_trap_unreachable()
	for {
	}
wn:
	m.G0 = bN + 16
	if le == 2 {
		goto ws
	}
	y3 = le
wt:
	y4 = y3
	goto a1
ws:
	y3 = 1
	goto wt
dh:
	m.StepsLeft = b - 1
	ae3 = Fn4774(m, c, fZ, lk)
	a = m.M
	b = m.StepsLeft
	ae4 = m.G1
	if ae4 == 1 {
		e = fZ
		f = E
		g = lk
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 86
		goto a
	}
	y5 = ae3
	goto di
dk:
	if E == 2 {
		bP = pV
		bQ = E
		bR = eh
		bS = I
		bT = ah
		bU = q
		bV = z
		bW = r
		bX = s
		goto b
	}
	ae6 = *(*int32)(unsafe.Add(a, _consts[26]))
	f3 = ae6
	goto dl
dm:
	y6 = ae7
	goto dn
do:
	ae8 = m.G1
	if base.B2i32(ae8 == 0)|base.B2i32(d == 87) != 0 {
		goto wu
	}
	pW = f3
wv:
	afb = m.G1
	if afb == 0 {
		goto ww
	}
wx:
	pX = pW
	goto dp
wu:
	m.StepsLeft = b - 1
	ae9 = Fn7938(m, 16875793, 4)
	a = m.M
	b = m.StepsLeft
	afa = m.G1
	if afa == 1 {
		e = f3
		f = E
		g = eh
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 87
		goto a
	}
	pW = ae9
	goto wv
ww:
	*(*int32)(unsafe.Add(a, _consts[26])) = pW
	goto wx
dq:
	m.StepsLeft = b - 1
	afd = Fn7944(m, pX)
	a = m.M
	b = m.StepsLeft
	ll = afd
	goto dr
ds:
	m.StepsLeft = b - 1
	aff = Fn4774(m, c, ll, E)
	a = m.M
	b = m.StepsLeft
	afg = m.G1
	if afg == 1 {
		e = ll
		f = E
		g = eh
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 88
		goto a
	}
	y7 = aff
	goto dt
du:
	afi = *(*int32)(unsafe.Add(a, _consts[27]))
	f4 = afi
	goto dv
dw:
	y8 = afj
	goto dx
dy:
	afk = m.G1
	if base.B2i32(afk == 0)|base.B2i32(d == 89) != 0 {
		goto wy
	}
	pY = f4
wz:
	afn = m.G1
	if afn == 0 {
		goto wA
	}
wB:
	pZ = pY
	goto dz
wy:
	m.StepsLeft = b - 1
	afl = Fn7938(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	afm = m.G1
	if afm == 1 {
		e = f4
		f = E
		g = eh
		h = I
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 89
		goto a
	}
	pY = afl
	goto wz
wA:
	*(*int32)(unsafe.Add(a, _consts[27])) = pY
	goto wB
dA:
	m.StepsLeft = b - 1
	afp = Fn7944(m, pZ)
	a = m.M
	b = m.StepsLeft
	ei = afp
	bO = F + 44
	ej = F + 40
	goto dB
dC:
	m.StepsLeft = b - 1
	afr = Fn416(m, E, bO, ej)
	a = m.M
	b = m.StepsLeft
	afs = m.G1
	if afs == 1 {
		e = ei
		f = E
		g = bO
		h = ej
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 90
		goto a
	}
	f5 = afr
	goto dD
dE:
	y9 = bO
	goto dF
dG:
	za = aft
	goto dH
dI:
	afw = m.G1
	if base.B2i32(afw == 0)|base.B2i32(d == 91) != 0 {
		goto wC
	}
wD:
	goto dJ
wC:
	zb = 1
	m.StepsLeft = b - 1
	Fn4003(m, zb, 16843621, 0)
	a = m.M
	b = m.StepsLeft
	afx = m.G1
	if afx == zb {
		e = ei
		f = f5
		g = bO
		h = ej
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 91
		goto a
	}
	goto wD
dK:
	m.StepsLeft = b - 1
	afz = Fn4774(m, c, ei, f5)
	a = m.M
	b = m.StepsLeft
	afA = m.G1
	if afA == 1 {
		e = ei
		f = f5
		g = bO
		h = ej
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 92
		goto a
	}
	goto dL
dM:
	lm = 0
	afC = m.G1
	if afC == 2 {
		goto wE
	}
	p0 = lv
	zc = lm
	zd = lm
	ze = lm
wF:
	afL = m.G1
	if afL == 2 {
		goto wG
	}
	zf = lm
wH:
	afS = m.G1
	if afS == 0 {
		goto wI
	}
	p4 = zc
	p5 = zd
	p6 = ze
wJ:
	af6 = m.G1
	zi = 0
	if base.B2i32(af6 == zi)|base.B2i32(zf == zi) != 0 {
		goto wK
	}
wL:
	af8 = m.G1
	if af8 == 0 {
		goto wM
	}
a2:
	agi = m.G1
	if agi == 1 {
		e = bP
		f = bQ
		g = bR
		h = bS
		i = bT
		j = c
		k = bU
		l = bV
		n = bW
		o = bX
		p = 93
		goto a
	}
	goto dN
wE:
	afD = m.G2
	afE = m.G2
	afF = *(*int32)(unsafe.Add(a, uint32(afE)))
	*(*int32)(unsafe.Add(a, uint32(afD))) = afF - 16
	afG = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(afG)))
	afH = *(*int32)(unsafe.Add(a, uint32(ln)))
	afI = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	afJ = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	afK = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	p0 = afH
	zc = afI
	zd = afK
	ze = afJ
	goto wF
wN:
	af9 = m.G2
	aga = *(*int32)(unsafe.Add(a, uint32(af9)))
	*(*int32)(unsafe.Add(a, uint32(aga))) = 0
	agb = m.G2
	agc = m.G2
	agd = *(*int32)(unsafe.Add(a, uint32(agc)))
	*(*int32)(unsafe.Add(a, uint32(agb))) = agd + 4
	age = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(age)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = p0
	*(*int32)(unsafe.Add(a, uint32(lp)+4)) = p4
	*(*int32)(unsafe.Add(a, uint32(lp)+8)) = p6
	*(*int32)(unsafe.Add(a, uint32(lp)+12)) = p5
	agf = m.G2
	agg = m.G2
	agh = *(*int32)(unsafe.Add(a, uint32(agg)))
	*(*int32)(unsafe.Add(a, uint32(agf))) = agh + 16
	goto a2
wG:
	afM = m.G2
	afN = m.G2
	afO = *(*int32)(unsafe.Add(a, uint32(afN)))
	*(*int32)(unsafe.Add(a, uint32(afM))) = afO - 4
	afP = m.G2
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)))
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)))
	zf = afR
	goto wH
wI:
	afT = m.G0
	p1 = afT - 16
	m.G0 = p1
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p1)+12)) = f6
	afU = *(*int32)(unsafe.Add(a, uint32(f6+8)))
	bY = afU
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afV = *(*int32)(unsafe.Add(a, uint32(bY)))
	if afV != 0 {
		goto wP
	}
wQ:
	afX = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	afY = *(*int32)(unsafe.Add(a, uint32(afX)))
	if afY&2147418113 == 1717960705 {
		goto wR
	}
	zg = bY + 28
	af1 = *(*int32)(unsafe.Add(a, uint32(f6)))
	af2 = *(*int32)(unsafe.Add(a, uint32(f6+4)))
	if uint32(zg) < uint32(af1+af2<<2) {
		bY = zg
		goto wO
	}
	lo = 0
N:
	p4 = lo
	p5 = f6
	p6 = p1
	goto wJ
wS:
	p2 = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	af3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	if af3&2 != 0 {
		lo = p2
		goto N
	}
	zh = p2
wT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af4 = *(*int32)(unsafe.Add(a, uint32(zh-4)))
	p3 = af4 & -4
	af5 = int32(*(*uint8)(unsafe.Add(a, uint32(p3))))
	if af5&2 == 0 {
		zh = p3
		goto wT
	}
	lo = p3
	goto N
wP:
	afW = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if afW != 0 {
		goto wS
	}
	goto wQ
wR:
	afZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ+4)))
	lo = af0
	goto N
wK:
	zj = 1
	m.StepsLeft = b - 1
	Fn8652(m, p5, p4, zj, p0)
	a = m.M
	b = m.StepsLeft
	af7 = m.G1
	if af7 == zj {
		goto wN
	}
	goto wL
wM:
	m.G0 = p6 + 16
	goto a2
dO:
	m.G0 = F + 48
	m.StepsLeft = b
	return c
}
func Fn979(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, kQ, kR, kS, kT, kU, k, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, b, b3, fs, ft, fu, fv, bs, bt, aB int32
	var aC, am, aD, ad, ae, af, ag, lb, lc, ld, le, lf, lg, lh, q, li int32
	var lj, fw, fx, fy, lk, b4, c, do, b5, ll, fz, lm, fA, ln, lo, fB int32
	var b6, dp, aE, b7, bu, lp, fC, an, lq, fD, ao, lr, ls, b8, fE, lt int32
	var fF, dq, aW, lu, fG, b9, fH, ca, dr, cb, cc, cd, lv, fI, lw, fJ int32
	var fK, lx, ly, ds, lz, lA, fL, aX, lB, fM, ah, ce, p, lC, lD, cf int32
	var lE, lF, fN, cg, lG, dt, fO, du, fP, ch, bv, fQ, ci, dv, bw, cj int32
	var bx, lH, fR, lI, dw, lJ, lK, dx, lL, lM, fS, aY, lN, dy, aZ, lO int32
	var lP, lQ, lR, ck, lS, lT, cl, lU, dz, fT, dA, fU, cm, by, bz, fV int32
	var dB, dC, dD, lV, dE, fW, lW, lX, lY, cn, lZ, l2, fX, co, l3, dF int32
	var fY, dG, fZ, cp, bA, f0, cq, dH, bB, cr, cs, ct, l4, f1, l5, f2 int32
	var l6, l7, dI, l8, l9, f3, a0, ma, f4, cu, f5, mb, cv, mc, md, me int32
	var f6, cw, mf, dJ, f7, dK, f8, cx, bC, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, dL, mg, cy, bD, bE, bF, bG, bH, N int32
	var O, mh, mi, bI, mj, gn, mk, gp, ml, mm, cz, mn, mo, gq, gr, mp int32
	var gs, gt, gu, ap, aq, ar, as, at, au, dM, dN, dO, bJ, mq, bK, dP int32
	var dQ, mr, cA, ms, mt, cB, dR, dS, gv, dT, gw, bL, a1, dU, dV, cC int32
	var cD, cE, mu, gx, mv, mw, cF, mx, gy, my, gz, gA, gB, gC, R, cG int32
	var gD, gE, mz, ai, gF, mA, mB, mC, mD, mE, gG, mF, mG, cH, mH, mI int32
	var gH, dW, dX, gI, dY, gJ, cI, bM, gK, cJ, dZ, bN, cK, mJ, gL, mK int32
	var gM, mL, mM, d0, mN, mO, gN, cL, mP, mQ, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, mR, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, mS, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, mT, av, a2, d1, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, mU, bc, hr, hs, mV, ht, mW, hu, hv, d2, hw, hx, hy, hz, d3 int32
	var hA, hB, hC, hD, hE, hF, hG, mX, mY, hH, bd, be, cM, P, T, U int32
	var V, W, X, Y, Z, aa, ab, mZ, m0, cN, m1, hI, m2, m3, m4, d4 int32
	var m5, hJ, m6, hK, hL, t, d5, m7, bf, hM, cO, m8, hN, m9, hO, na int32
	var nb, nc, d6, nd, ne, hP, hQ, nf, d7, ng, cP, nh, ni, cQ, cR, d8 int32
	var hR, d9, hS, bO, bP, bg, hT, hU, hV, hW, hX, aF, aG, aH, aI, e int32
	var aj, f, r, s, l, i, j, L, nj, hY, hZ, h0, nk, cS, bQ, bR int32
	var bS, nl, nm, nn, ea, no, np, bT, nq, h1, nr, h2, ns, nt, cT, nu int32
	var nv, h3, h4, nw, h5, eb, ec, aJ, aw, aK, nx, ny, nz, ed, nA, cU int32
	var bU, ee, nB, nC, nD, nE, ef, cV, eg, nF, eh, h6, ei, nG, nH, bh int32
	var nI, h7, ej, nJ, nK, nL, h8, h9, nM, ek, nN, ia, cW, el, em, ib int32
	var ic, id, ie, nO, cX, ig, en, ih, eo, nP, nQ, aL, nR, ii, ep, nS int32
	var nT, nU, nV, ij, ik, il, im, in, eq, io, nW, nX, nY, ip, nZ, bV int32
	var n0, er, cY, es, et, iq, ir, is, it, n1, cZ, iu, eu, iv, ev, n2 int32
	var n3, aM, n4, iw, ew, n5, n6, n7, n8, ix, iy, iz, iA, iB, ex, iC int32
	var n9, oa, ob, iD, ey, oc, iE, iF, ez, iG, iH, iI, iJ, bi, ac, ak int32
	var iK, iL, od, iM, ax, bW, oe, c0, eA, iN, iO, of, iP, iQ, iR, iS int32
	var eB, eC, og, bX, eD, Q, oh, iT, oi, oj, ok, c1, ol, om, iU, iV int32
	var on, oo, op, c2, eE, oq, eF, iW, eG, or, os, bj, ot, iX, eH, ou int32
	var ov, ow, iY, iZ, aN, eI, ox, oy, aO, oz, i0, i1, oA, i2, i3, oB int32
	var i4, i5, eJ, oC, oD, i6, oE, oF, eK, eL, oG, oH, oI, i7, i8, oJ int32
	var oK, eM, eN, i9, ja, jb, oL, oM, oN, bk, oO, c3, bY, bZ, c4, oP int32
	var oQ, oR, c5, oS, ay, az, bl, bm, oT, jc, oU, c6, c7, oV, c8, eO int32
	var oW, eP, jd, eQ, oX, oY, bn, oZ, je, eR, o0, o1, o2, jf, jg, jh int32
	var o3, bo, eS, c9, ji, jj, o4, jk, o5, eT, jl, o6, jm, o7, eU, jn int32
	var o8, jo, o9, eV, jp, pa, eW, jq, jr, js, pb, eX, pc, pd, jt, b0 int32
	var eY, da, pe, ju, pf, jv, pg, ph, eZ, pi, jw, pj, jx, pk, jy, jz int32
	var jA, pl, jB, jC, jD, jE, jF, pm, jG, jH, jI, jJ, jK, pn, jL, jM int32
	var jN, jO, jP, po, e0, e1, e2, e3, bp, pp, db, e4, e5, jQ, jR, jS int32
	var jT, pq, dc, jU, e6, jV, e7, pr, ps, aP, pt, jW, e8, pu, pv, pw int32
	var px, jX, jY, jZ, j0, j1, e9, j2, py, pz, pA, j3, pB, dd, fa, fb int32
	var j4, j5, j6, j7, pC, de, j8, fc, j9, fd, pD, pE, aQ, pF, ka, fe int32
	var pG, pH, pI, pJ, kb, kc, kd, ke, kf, ff, kg, pK, pL, pM, kh, pN int32
	var pO, pP, ki, kj, pQ, kk, kl, al, fg, pR, aR, bq, df, fh, dg, br int32
	var pS, fi, km, fj, pT, pU, aS, pV, pW, pX, pY, pZ, p0, p1, p2, aT int32
	var dh, fk, fl, kn, p3, p4, p5, ko, kp, kq, p6, kr, p7, aU, di, ks int32
	var kt, p8, ku, p9, qa, qb, qc, qd, kv, qe, qf, u, kw, qg, qh, qi int32
	var qj, qk, ql, qm, kx, qn, dj, qo, qp, dk, dl, ky, qq, kz, qr, qs int32
	var b1, qt, kA, kB, kC, qu, qv, qw, qx, qy, qz, qA, qB, kD, qC, qD int32
	var qE, qF, kE, fm, kF, kG, qG, dm, fn, kH, qH, dn, fo, kI, qI, v int32
	var aA, aV, qJ, qK, qL, h, g, qM, kJ, kK, kL, kM, fp, fq, qN, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, qO, qP int32
	var qQ, qR, qS, qT, n, qU, qV, qW int32
	var qX, qY, fr, kN, kO, kP, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, b2, rd, re int64
	o = 0
	kQ = m.G1
	if kQ == 2 {
		goto I
	}
	b = l0
	b3 = l1
	fs = o
	ft = o
	fu = o
	fv = o
	bs = o
	bt = o
	aB = o
	aC = o
	am = o
	aD = o
	ad = o
	ae = o
	af = o
	ag = o
J:
	lb = m.G1
	if lb == 2 {
		goto K
	}
	q = o
L:
	li = m.G1
	if li == 0 {
		goto M
	}
	b4 = fs
	c = ft
	do = fu
	b5 = fv
N:
	ll = m.G1
	if ll == 0 {
		goto O
	}
	aE = b4
	b7 = do
	bu = b5
P:
	lp = m.G1
	if lp == 0 {
		goto Q
	}
	ca = aE
	dr = b7
	cb = bu
	cc = bs
	cd = bt
R:
	lv = m.G1
	if cb != 0 {
		goto S
	}
	fI = 1
T:
	if fI != 0 {
		goto U
	}
	aX = ca
V:
	lB = m.G1
	if lB == 0 {
		goto W
	}
	ah = dr
	ce = cb
	p = aB
X:
	lC = m.G1
	if lC == 0 {
		goto Y
	}
	ci = aX
	dv = ce
	bw = cc
	cj = cd
	bx = aC
Z:
	lH = m.G1
	if bw != 0 {
		goto aa
	}
	fR = 1
ab:
	if fR != 0 {
		goto ac
	}
	aY = ci
ad:
	lN = m.G1
	if lN == 0 {
		goto ae
	}
	bz = aY
	fV = dv
	dB = bw
	dC = cj
	dD = bx
af:
	lV = m.G1
	if lV == 0 {
		goto ag
	}
	cq = bz
	dH = fV
	bB = dB
	cr = dC
	cs = dD
	ct = aD
ah:
	l4 = m.G1
	if bB != 0 {
		goto ai
	}
	f1 = 1
aj:
	if f1 != 0 {
		goto ak
	}
	a0 = cq
al:
	ma = m.G1
	if ma != 0 {
		goto am
	}
	f4 = ah - 48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	f5 = cu - 43
	switch f5 {
	case 0, 2:
		goto an
	default:
		cy = a0
		bD = cu
		bE = f5
		bF = bB
		bG = cr
		bH = cs
		N = f4
		O = ct
	}
l:
	mh = m.G1
	if mh == 0 {
		goto ao
	}
	bI = cy
ap:
	mj = m.G1
	if bI != 0 {
		goto aq
	}
	gn = 1
ar:
	if gn != 0 {
		goto as
	}
	gr = bI
at:
	mp = m.G1
	if mp == 0 {
		goto au
	}
	gu = gr
	ap = bG
	aq = bH
	ar = ad
	as = ae
	at = af
	au = ag
av:
	dM = gu
	dN = bD
	dO = bE
	bJ = bF
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mq = m.G1
	if mq == 0 {
		goto aw
	}
	dV = dM
	cC = dN
	cD = dO
	cE = bJ
ax:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(q == 4) != 0 {
		goto ay
	}
	cF = dV
az:
	mx = m.G1
	if cF != 0 {
		goto aA
	}
	gy = 1
aB:
	if gy == 0 {
		dM = cF
		dN = cC
		dO = cD
		bJ = cE
		goto u
	}
	my = m.G1
	if my == 0 {
		h = b
		g = c
		goto a
	}
	gz = cF
	gA = cC
	gB = cD
	gC = cE
aC:
	R = gz
	cG = gA
	gD = gB
	gE = gC
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mz = m.G1
	if mz == 0 {
		goto aE
	}
	cJ = R
	dZ = cG
	bN = gD
	cK = gE
aF:
	mJ = m.G1
	if bN != 0 {
		goto aG
	}
	gL = 1
aH:
	if gL != 0 {
		goto aI
	}
	cL = cJ
aJ:
	mP = m.G1
	if mP == 0 {
		goto aK
	}
	gO = cL
	gP = dZ
	gQ = bN
	gR = cK
	gS = ap
	gT = p
	gU = aq
	gV = N
	gW = O
	gX = ar
	gY = as
	gZ = at
	g0 = au
aL:
	mR = m.G1
	if mR == 0 {
		goto aM
	}
	g1 = gO
	g2 = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	g7 = gU
	g8 = gV
	g9 = gW
	ha = gX
	hb = gY
	hc = gZ
	hd = g0
aN:
	mS = m.G1
	if mS == 0 {
		goto aO
	}
	he = g1
	hf = g2
	hg = g3
	hh = g4
	hi = g5
	hj = g6
	hk = g7
	hl = g8
	hm = g9
	hn = ha
	ho = hb
	hp = hc
	hq = hd
aP:
	mT = m.G1
	if mT == 0 {
		goto aQ
	}
	av = he
	a2 = hf
	d1 = hg
	a3 = hh
	a4 = hi
	S = hj
	a5 = hk
	a6 = hl
	a7 = hm
	a8 = hn
	a9 = ho
	ba = hp
	bb = hq
v:
	mU = m.G1
	if mU == 0 {
		goto aR
	}
	hu = a2
	hv = d1
aS:
	d2 = av
	hw = hu
	hx = hv
	hy = a3
	hz = a4
	d3 = S
	hA = a5
	hB = a6
	hC = a7
	hD = a8
	hE = a9
	hF = ba
	hG = bb
aT:
	mX = m.G1
	if mX == 0 {
		goto aU
	}
	hH = hw
aV:
	bd = d2
	be = hH
	cM = hx
	P = hy
	T = hz
	U = d3
	V = hA
	W = hB
	X = hC
	Y = hD
	Z = hE
	aa = hF
	ab = hG
m:
	mZ = m.G1
	if mZ == 0 {
		goto aW
	}
	cN = cM
aX:
	m1 = m.G1
	if cN != 0 {
		goto aY
	}
	hI = 1
aZ:
	if hI != 0 {
		goto a0
	}
	t = bd
	d5 = be
a1:
	m7 = m.G1
	if m7 == 0 {
		goto a2
	}
	hU = t
	hV = d5
	hW = cN
	hX = P
a3:
	aF = hU
	aG = hV
	aH = hW
	aI = hX
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
c:
	nj = m.G1
	if nj == 0 {
		goto a4
	}
	cS = aF
	bQ = aG
	bR = aH
	bS = aI
a5:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(q == 7) != 0 {
		goto a6
	}
	ea = cS
a7:
	no = m.G1
	if no == 0 {
		goto a8
	}
	bT = ea
a9:
	nq = m.G1
	if bT != 0 {
		goto ba
	}
	h1 = 1
bb:
	if h1 != 0 {
		goto bc
	}
	h4 = bT
bd:
	nw = m.G1
	if nw != 0 {
		goto be
	}
	h5 = 0
bf:
	eb = h4
	ec = bQ
	aJ = bR
	aw = h5
	aK = aj
bg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nx = m.G1
	if nx == 0 {
		goto bh
	}
	iH = eb
	iI = ec
	iJ = aJ
	bi = aw
bi:
	ac = iH
	ak = iI
	iK = iJ
	iL = aK
bj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	od = m.G1
	if od == 0 {
		goto bk
	}
	ax = iK
	bW = iL
bl:
	oe = m.G1
	if oe == 0 {
		goto bm
	}
	bX = ac
	eD = ax
	Q = bW
bn:
	oh = m.G1
	if bX != 0 {
		goto bo
	}
	iT = 1
bp:
	if iT != 0 {
		goto bq
	}
	iV = bX
br:
	on = m.G1
	if on == 0 {
		goto bs
	}
	c3 = iV
	bY = ak
	bZ = eD
	c4 = Q
bt:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(q == 10) != 0 {
		goto bu
	}
	c5 = c3
bv:
	oS = m.G1
	if oS == 0 {
		goto bw
	}
	ay = c5
	az = bY
	bl = bZ
	bm = c4
d:
	oT = m.G1
	if oT == 0 {
		goto bx
	}
	c6 = bl
	c7 = bm
by:
	oV = m.G1
	if oV == 0 {
		goto bz
	}
	b0 = ay
	eY = az
	da = c6
bA:
	pe = m.G1
	if b0 != 0 {
		goto bB
	}
	ju = 1
bC:
	if ju != 0 {
		goto bD
	}
	jw = b0
bE:
	pj = m.G1
	if pj == 0 {
		goto bF
	}
	jy = jw
	jz = eY
	jA = da
bG:
	pl = m.G1
	if pl == 0 {
		goto bH
	}
	jB = jy
	jC = jz
	jD = jA
	jE = bi
	jF = c7
bI:
	pm = m.G1
	if pm == 0 {
		goto bJ
	}
	jG = jB
	jH = jC
	jI = jD
	jJ = jE
	jK = jF
bK:
	pn = m.G1
	if pn == 0 {
		goto bL
	}
	jL = jG
	jM = jH
	jN = jI
	jO = jJ
	jP = jK
bM:
	po = m.G1
	if po == 0 {
		goto bN
	}
	e0 = jL
	e1 = jM
	e2 = jN
	e3 = jO
	bp = jP
w:
	pp = m.G1
	if pp == 0 {
		goto bO
	}
	di = b
	ks = e0
	kt = e1
bP:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(q == 12) != 0 {
		goto bQ
	}
bR:
	kE = di
	fm = c
	kF = bp
bS:
	kG = 0
	qG = m.G1
	if qG == kG {
		fp = fm
		fq = kG
		goto x
	}
	dm = kE
	fn = fm
	kH = kF
bT:
	qH = m.G1
	if qH == 0 {
		goto bU
	}
	dn = dm
	fo = fn
	kI = kH
bV:
	qI = m.G1
	if qI == 0 {
		goto bW
	}
	v = dn
	aA = fo
	aV = kI
e:
	qJ = m.G1
	if qJ == 0 {
		goto bX
	}
bY:
	h = v
	g = aA
a:
	qM = m.G1
	if qM != 0 {
		goto bZ
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if kJ != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if kK != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if kL != 0 {
		goto b4
	}
b5:
	kM = 0
b6:
	fp = g
	fq = kM
x:
	qN = m.G1
	if qN == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + -64
	kU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	kW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	k7 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	k8 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = kV
	b3 = la
	fs = kW
	ft = kX
	fu = kY
	fv = kZ
	bs = k0
	bt = k1
	aB = k2
	aC = k3
	am = k4
	aD = k5
	ad = k6
	ae = k7
	af = k9
	ag = k8
	goto J
b:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = K
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = I
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - -64
	m.StepsLeft = d
	return 0
K:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	q = lh
	goto L
M:
	lj = m.G0
	fw = lj - 160
	m.G0 = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fy = fx - 24
	lk = *(*int32)(unsafe.Add(a, uint32(fy)))
	b4 = fx
	c = fw
	do = fy
	b5 = base.B2i32(lk == 0)
	goto N
O:
	if b5 != 0 {
		fB = b5
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b4-20)))
	lm = base.B2i32(fz == 0)
	if fz == 0 {
		fB = lm
		goto y
	}
	fA = b4 - 12
	ln = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16780539
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16978360
	qY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qY
	lo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lo
	kE = b
	fm = c
	kF = aB
	goto bS
y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = b6
	fr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b6
	m.StepsLeft = d - 1
	dp = Fn9847(m, 16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dp
	aE = dp
	b7 = base.B2i32(dp == 0)
	bu = fB
	goto P
Q:
	if b7 != 0 {
		gO = aE
		gP = b7
		gQ = bu
		gR = bs
		gS = bt
		gT = aB
		gU = aC
		gV = am
		gW = aD
		gX = ad
		gY = ae
		gZ = af
		g0 = ag
		goto aL
	}
	kN = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aE
	fC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aE + fC
	*(*int64)(unsafe.Add(a, uint32(aE))) = kN
	m.StepsLeft = d - 1
	an = Fn9847(m, fC)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = an
	lq = base.B2i32(an == 0)
	if an == 0 {
		g1 = an
		g2 = lq
		g3 = bu
		g4 = bs
		g5 = bt
		g6 = aB
		g7 = aC
		g8 = am
		g9 = aD
		ha = ad
		hb = ae
		hc = af
		hd = ag
		goto aN
	}
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = kO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = an
	fD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + fD
	*(*int64)(unsafe.Add(a, uint32(an))) = kO
	m.StepsLeft = d - 1
	ao = Fn9847(m, fD)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	lr = base.B2i32(ao == 0)
	if ao == 0 {
		he = ao
		hf = lr
		hg = bu
		hh = bs
		hi = bt
		hj = aB
		hk = aC
		hl = am
		hm = aD
		hn = ad
		ho = ae
		hp = af
		hq = ag
		goto aP
	}
	kP = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ao + 16
	*(*int64)(unsafe.Add(a, uint32(ao))) = kP
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ls + b8
	fE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fE + b8
	lt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fF = lt - b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = qZ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fE
	dq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	lu = base.B2i32(0 <= base.I32_extend8_s(aW))
	if 0 <= base.I32_extend8_s(aW) {
		b9 = b8
		goto n
	}
	if aW&224 == 192 {
		b9 = 2
		goto n
	}
	if aW&240 == 224 {
		b9 = 3
		goto n
	}
	if aW&248 == 240 {
		goto b8
	}
	fG = 0
b9:
	b9 = fG
n:
	fH = b9 + dq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fH
	ca = fH
	dr = dq
	cb = fF
	cc = aW
	cd = lu
	goto R
b8:
	fG = 4
	goto b9
S:
	fI = lv
	goto T
U:
	lw = m.G1
	fJ = 0
	if base.B2i32(lw == fJ)|base.B2i32(q == fJ) != 0 {
		goto ca
	}
	ds = ca
cb:
	lz = m.G1
	if lz != 0 {
		goto cc
	}
	if ds == 0 {
		h = b
		g = c
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fL = lA
cd:
	aX = fL
	goto V
ca:
	fK = 1
	m.StepsLeft = d - 1
	lx = Fn765(m, b, fK)
	a = m.M
	d = m.StepsLeft
	ly = m.G1
	if ly == fK {
		w = b
		x = ca
		y = dr
		z = cb
		A = cc
		B = cd
		C = aB
		D = aC
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = 0
		goto b
	}
	ds = lx
	goto cb
cc:
	fL = ds
	goto cd
W:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ah = fM
	ce = fM - 43
	p = b + 112
	goto X
z:
	mg = m.G1
	if mg == 0 {
		goto ce
	}
cf:
	cy = dL
	bD = gg
	bE = gh
	bF = gi
	bG = gj
	bH = gk
	N = gl
	O = gm
	goto l
Y:
	switch ce {
	case 0, 2:
	default:
		bz = aX
		fV = ce
		dB = cc
		dC = cd
		dD = aC
		goto af
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lD + cf
	lE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lE + cf
	lF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = lF - cf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fN
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	lG = base.B2i32(0 <= cg)
	if 0 <= cg {
		ch = cg
		bv = cf
		goto o
	}
	dt = cg & 255
	fO = base.B2i32(dt&224 != 192)
	if fO == 0 {
		ch = fO
		bv = 2
		goto o
	}
	du = base.B2i32(dt&240 != 224)
	if du == 0 {
		ch = du
		bv = 3
		goto o
	}
	if dt&248 == 240 {
		goto cg
	}
	fP = 0
ch:
	ch = du
	bv = fP
o:
	fQ = bv + aX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	ci = fQ
	dv = bv
	bw = fN
	cj = ch
	bx = lG
	goto Z
cg:
	fP = 4
	goto ch
aa:
	fR = lH
	goto ab
ac:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(q == 1) != 0 {
		goto ci
	}
	dx = ci
cj:
	lL = m.G1
	if lL != 0 {
		goto ck
	}
	if dx == 0 {
		h = b
		g = c
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fS = lM
cl:
	aY = fS
	goto ad
ci:
	dw = 1
	m.StepsLeft = d - 1
	lJ = Fn765(m, b, dw)
	a = m.M
	d = m.StepsLeft
	lK = m.G1
	if lK == dw {
		w = b
		x = ci
		y = ah
		z = dv
		A = bw
		B = cj
		C = p
		D = bx
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = dw
		goto b
	}
	dx = lJ
	goto cj
ck:
	fS = dx
	goto cl
ae:
	if ah == 43 {
		goto cm
	}
	dy = -1
cn:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	lO = base.B2i32(9 < uint32((aZ-48)&255))
	if 9 < uint32((aZ-48)&255) {
		cy = aY
		bD = aZ
		bE = lO
		bF = bw
		bG = cj
		bH = bx
		N = 0
		O = dy
		goto l
	}
	if aZ == 48 {
		goto co
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lR + ck
	lS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lS + ck
	lT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lT - ck
	cl = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	lU = base.B2i32(0 <= cl)
	if 0 <= cl {
		cm = cl
		by = ck
		goto p
	}
	dz = cl & 255
	fT = base.B2i32(dz&224 != 192)
	if fT == 0 {
		cm = fT
		by = 2
		goto p
	}
	dA = base.B2i32(dz&240 != 224)
	if dA == 0 {
		cm = dA
		by = 3
		goto p
	}
	if dz&248 == 240 {
		goto cp
	}
	fU = 0
cq:
	cm = dA
	by = fU
p:
	gg = aZ
	gh = by
	gi = cm
	gj = lU
	gk = bx
	gl = aZ - 48
	gm = dy
	dL = by + aY
	goto z
cm:
	dy = 1
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831673
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q0
	lP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16950720
	q1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q1
	lQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lQ
	h = b
	g = c
	goto a
cp:
	fU = 4
	goto cq
ag:
	dE = 0
	fW = base.B2i32(uint32((ah-48)&255) <= 9)
	if fW == dE {
		goto cr
	}
	if ah == 48 {
		goto cs
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY + cn
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ + cn
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = l2 - cn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fX
	co = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	l3 = base.B2i32(0 <= co)
	if 0 <= co {
		cp = co
		bA = cn
		goto q
	}
	dF = co & 255
	fY = base.B2i32(dF&224 != 192)
	if fY == 0 {
		cp = fY
		bA = 2
		goto q
	}
	dG = base.B2i32(dF&240 != 224)
	if dG == 0 {
		cp = dG
		bA = 3
		goto q
	}
	if dF&248 == 240 {
		goto ct
	}
	fZ = 0
cu:
	cp = dG
	bA = fZ
q:
	f0 = bA + bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f0
	cq = f0
	dH = bA
	bB = fX
	cr = cp
	cs = l3
	ct = dE
	goto ah
cr:
	cy = bz
	bD = ah
	bE = fW
	bF = dB
	bG = dC
	bH = dD
	N = 0
	O = dE
	goto l
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831673
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q2 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q2
	lW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16950720
	q3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q3
	lX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lX
	h = b
	g = c
	goto a
ct:
	fZ = 4
	goto cu
ai:
	f1 = l4
	goto aj
ak:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(q == 2) != 0 {
		goto cv
	}
	dI = cq
cw:
	l8 = m.G1
	if l8 != 0 {
		goto cx
	}
	if dI == 0 {
		h = b
		g = c
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f3 = l9
cy:
	a0 = f3
	goto al
cv:
	f2 = 1
	m.StepsLeft = d - 1
	l6 = Fn765(m, b, f2)
	a = m.M
	d = m.StepsLeft
	l7 = m.G1
	if l7 == f2 {
		w = b
		x = cq
		y = ah
		z = dH
		A = bB
		B = cr
		C = p
		D = cs
		E = am
		F = ct
		G = ad
		H = ae
		I = af
		J = ag
		K = 2
		goto b
	}
	dI = l6
	goto cw
cx:
	f3 = dI
	goto cy
am:
	f9 = ah
	ga = dH
	gb = bB
	gc = cr
	gd = am
	ge = ct
	gf = a0
cz:
	gg = f9
	gh = ga
	gi = gb
	gj = gc
	gk = cs
	gl = gd
	gm = ge
	dL = gf
	goto z
an:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb + cv
	mc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mc + cv
	md = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = md - cv
	me = base.B2i32(cu == 43)
	if cu == 43 {
		goto cA
	}
	f6 = -1
cB:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	mf = base.B2i32(0 <= cw)
	if 0 <= cw {
		cx = cw
		bC = 1
		goto r
	}
	dJ = cw & 255
	f7 = base.B2i32(dJ&224 != 192)
	if f7 == 0 {
		cx = f7
		bC = 2
		goto r
	}
	dK = base.B2i32(dJ&240 != 224)
	if dK == 0 {
		cx = dK
		bC = 3
		goto r
	}
	if dJ&248 == 240 {
		goto cC
	}
	f8 = 0
cD:
	cx = dK
	bC = f8
r:
	f9 = bC
	ga = me
	gb = cx
	gc = mf
	gd = f4
	ge = f6
	gf = bC + a0
	goto cz
cA:
	f6 = cv
	goto cB
cC:
	f8 = 4
	goto cD
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	goto cf
ao:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bI = mi
	goto ap
aq:
	gn = mj
	goto ar
as:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(q == 3) != 0 {
		goto cE
	}
	cz = bI
cF:
	mn = m.G1
	if mn == 0 {
		goto cG
	}
	gq = cz
cH:
	gr = gq
	goto at
cE:
	gp = 1
	m.StepsLeft = d - 1
	ml = Fn765(m, b, gp)
	a = m.M
	d = m.StepsLeft
	mm = m.G1
	if mm == gp {
		w = b
		x = bI
		y = bD
		z = bE
		A = bF
		B = bG
		C = p
		D = bH
		E = N
		F = O
		G = ad
		H = ae
		I = af
		J = ag
		K = 3
		goto b
	}
	cz = ml
	goto cF
cG:
	mo = base.B2i32(cz == 0)
	if cz == 0 {
		h = b
		g = c
		goto a
	}
	gq = mo
	goto cH
au:
	gs = 4
	gt = c + 88
	gu = gt
	ap = c + 124
	aq = c + 128
	ar = c + 104 | gs
	as = c + 112
	at = c + 96
	au = gt | gs
	goto av
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dQ = dP - 9
	switch dQ {
	case 0, 23:
	default:
		av = bK
		a2 = dP
		d1 = dQ
		a3 = bJ
		a4 = ap
		S = p
		a5 = aq
		a6 = N
		a7 = O
		a8 = ar
		a9 = as
		ba = at
		bb = au
		goto v
	case 26:
		gz = bK
		gA = dP
		gB = dQ
		gC = bJ
		goto aC
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mr + cA
	ms = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms + cA
	mt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = mt - cA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	dR = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if 0 <= dR {
		bL = dR
		a1 = cA
		goto s
	}
	dS = dR & 255
	gv = base.B2i32(dS&224 != 192)
	if gv == 0 {
		bL = gv
		a1 = 2
		goto s
	}
	dT = base.B2i32(dS&240 != 224)
	if dT == 0 {
		bL = dT
		a1 = 3
		goto s
	}
	if dS&248 == 240 {
		goto cI
	}
	gw = 0
cJ:
	bL = dT
	a1 = gw
s:
	dU = a1 + bK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dU
	if cB != 0 {
		dM = dU
		dN = a1
		dO = cB
		bJ = bL
		goto u
	}
	dV = dU
	cC = a1
	cD = cB
	cE = bL
	goto ax
cI:
	gw = 4
	goto cJ
ay:
	gx = 1
	m.StepsLeft = d - 1
	mv = Fn765(m, b, gx)
	a = m.M
	d = m.StepsLeft
	mw = m.G1
	if mw == gx {
		w = b
		x = dV
		y = cC
		z = cD
		A = cE
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 4
		goto b
	}
	cF = mv
	goto az
aA:
	gy = mx
	goto aB
aE:
	ai = cG & 255
	gF = base.B2i32(ai == 194)
	if gF == 0 {
		goto cK
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mD == 133 {
		bd = R
		be = 194
		cM = ai
		P = gF
		T = ap
		U = p
		V = aq
		W = N
		X = O
		Y = ar
		Z = as
		aa = at
		ab = au
		goto m
	}
h:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mG + cH
	mH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mH + cH
	mI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gH = mI - cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	dW = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= dW {
		cI = dW
		bM = cH
		goto t
	}
	dX = dW & 255
	gI = base.B2i32(dX&224 != 192)
	if gI == 0 {
		cI = gI
		bM = 2
		goto t
	}
	dY = base.B2i32(dX&240 != 224)
	if dY == 0 {
		cI = dY
		bM = 3
		goto t
	}
	if dX&248 == 240 {
		goto cL
	}
	gJ = 0
cM:
	cI = dY
	bM = gJ
t:
	gK = bM + R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gK
	cJ = gK
	dZ = bM
	bN = gH
	cK = cI
	goto aF
cN:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mE != 128 {
		goto h
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	mF = base.B2i32(gG&254 == 168)
	if gG&254 == 168 {
		d2 = R
		hw = mF
		hx = ai
		hy = mA
		hz = ap
		d3 = p
		hA = aq
		hB = N
		hC = O
		hD = ar
		hE = as
		hF = at
		hG = au
		goto aT
	}
	goto h
cK:
	mA = base.B2i32(ai == 226)
	if ai == 226 {
		goto cN
	}
	mB = base.B2i32(13 < uint32(ai))
	if 13 < uint32(ai) {
		goto h
	}
	mC = base.B2i32(int32(1)<<(uint(ai)%32)&9217 == 0)
	if int32(1)<<(uint(ai)%32)&9217 == 0 {
		goto h
	}
	av = R
	a2 = cG
	d1 = mC
	a3 = mB
	a4 = ap
	S = p
	a5 = aq
	a6 = N
	a7 = O
	a8 = ar
	a9 = as
	ba = at
	bb = au
	goto v
cL:
	gJ = 4
	goto cM
aG:
	gL = mJ
	goto aH
aI:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(q == 5) != 0 {
		goto cO
	}
	d0 = cJ
cP:
	mN = m.G1
	if mN != 0 {
		goto cQ
	}
	if d0 == 0 {
		h = b
		g = c
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gN = mO
cR:
	cL = gN
	goto aJ
cO:
	gM = 1
	m.StepsLeft = d - 1
	mL = Fn765(m, b, gM)
	a = m.M
	d = m.StepsLeft
	mM = m.G1
	if mM == gM {
		w = b
		x = cJ
		y = dZ
		z = bN
		A = cK
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 5
		goto b
	}
	d0 = mL
	goto cP
cQ:
	gN = d0
	goto cR
aK:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	R = cL
	cG = mQ
	gD = bN
	gE = cK
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aR:
	bc = a2 & 255
	switch bc {
	case 0:
		aF = av
		aG = a2
		aH = bc
		aI = a3
		e = a4
		aj = S
		f = a5
		r = a6
		s = a7
		l = a8
		i = a9
		j = ba
		L = bb
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12:
		v = b
		aA = c
		aV = S
		goto e
	case 10, 13:
		bd = av
		be = a2
		cM = bc
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	default:
	}
	if bc != 226 {
		goto cS
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mW = base.B2i32(ht != 128)
	if ht != 128 {
		v = b
		aA = c
		aV = S
		goto e
	}
	hu = mW
	hv = bc
	goto aS
cS:
	hr = 194
	if bc != hr {
		v = b
		aA = c
		aV = S
		goto e
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mV = base.B2i32(hs == 133)
	if hs == 133 {
		bd = av
		be = hr
		cM = mV
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	}
	v = b
	aA = c
	aV = S
	goto e
aU:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+2)))
	if mY&254 != 168 {
		v = b
		aA = c
		aV = d3
		goto e
	}
	hH = 226
	goto aV
aW:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = base.B2i32(1 < uint32(m0))
	goto aX
aY:
	hI = m1
	goto aZ
a0:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(q == 6) != 0 {
		goto cT
	}
	d4 = bd
cU:
	m5 = m.G1
	if m5 != 0 {
		goto cV
	}
	if d4 == 0 {
		h = b
		g = c
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	hK = hJ
	hL = m6
cW:
	t = hK
	d5 = hL
	goto a1
cT:
	m.StepsLeft = d - 1
	m3 = Fn765(m, b, 2)
	a = m.M
	d = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		w = b
		x = bd
		y = be
		z = cN
		A = P
		B = T
		C = U
		D = V
		E = W
		F = X
		G = Y
		H = Z
		I = aa
		J = ab
		K = 6
		goto b
	}
	d4 = m3
	goto cU
cV:
	hK = d4
	hL = be
	goto cW
a2:
	bf = d5 & 255
	hM = bf - 10
	switch hM {
	case 0:
		goto i
	case 1, 2:
		aF = t
		aG = bf
		aH = hM
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	case 3:
		goto cX
	default:
	}
	cO = base.B2i32(bf == 194)
	if bf == 194 {
		goto cY
	}
	m8 = base.B2i32(bf != 226)
	if bf != 226 {
		aF = t
		aG = m8
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	m9 = base.B2i32(hN != 128)
	if hN != 128 {
		aF = t
		aG = m9
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	na = base.B2i32(hO&254 == 168)
	if hO&254 == 168 {
		goto i
	}
	aF = t
	aG = na
	aH = cO
	aI = P
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
	goto c
f:
	hT = bg + t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hT
	hU = hT
	hV = bg
	hW = bO
	hX = bP
	goto a3
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	ng = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ng + cP
	nh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nh + cP
	ni = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ni - cP
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	cR = base.B2i32(d7 <= cQ)
	if d7 <= cQ {
		bO = cQ
		bP = cR
		bg = cP
		goto f
	}
	d8 = cQ & 255
	hR = base.B2i32(d8&224 != 192)
	if hR == 0 {
		bO = hR
		bP = cR
		bg = 2
		goto f
	}
	d9 = base.B2i32(d8&240 != 224)
	if d9 == 0 {
		bO = d9
		bP = cR
		bg = 3
		goto f
	}
	if d8&248 == 240 {
		goto cZ
	}
	hS = 0
c0:
	bO = d9
	bP = cR
	bg = hS
	goto f
cY:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	nf = base.B2i32(hQ != 133)
	if hQ != 133 {
		aF = t
		aG = nf
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	goto i
cX:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if nb != 10 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d6 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nc + d6
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nd + 1
	ne = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hP = ne - d6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	bO = hP
	bP = P
	bg = d6
	goto f
cZ:
	hS = 4
	goto c0
a4:
	if r != 0 {
		goto c1
	}
c2:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nk
	q4 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q4
	cS = c + 84
	bQ = c + 88
	bR = c + 16
	bS = c + 132
	goto a5
c1:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hZ = 0
	if hZ < hY {
		goto c3
	}
	h0 = hZ
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r + h0
	goto c2
c3:
	h0 = hY
	goto c4
a6:
	m.StepsLeft = d - 1
	nm = Fn984(m, b, cS, bQ, bR, bS)
	a = m.M
	d = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		w = b
		x = cS
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 7
		goto b
	}
	ea = nm
	goto a7
a8:
	if ea == 0 {
		h = b
		g = c
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bT = np
	goto a9
ba:
	h1 = nq
	goto bb
bc:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(q == 8) != 0 {
		goto c5
	}
	cT = bT
c6:
	nu = m.G1
	if nu == 0 {
		goto c7
	}
	h3 = cT
c8:
	h4 = h3
	goto bd
c5:
	h2 = 1
	m.StepsLeft = d - 1
	ns = Fn765(m, b, h2)
	a = m.M
	d = m.StepsLeft
	nt = m.G1
	if nt == h2 {
		w = b
		x = bT
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 8
		goto b
	}
	cT = ns
	goto c6
c7:
	nv = base.B2i32(cT == 0)
	if cT == 0 {
		h = b
		g = c
		goto a
	}
	h3 = nv
	goto c8
be:
	h5 = bS
	goto bf
bh:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ny != nz {
		e0 = eb
		e1 = ec
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	}
	ed = 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	switch cU {
	case 0:
		e0 = cU
		e1 = ed
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto c9
	case 9:
		bU = ed
		goto A
	default:
	}
	if cU == 32 {
		bU = ed
		goto A
	}
c9:
	bU = 0
A:
	if b3 != 0 {
		ia = cU
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+104))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if (aw|base.B2i32(nB != 10)|bU)&1 != 0 {
		ia = ee
		goto B
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	if nD != 0 {
		bV = ee
		goto da
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(nE) <= uint32(ef+5) {
		goto db
	}
	ek = ef
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ek + 1
	nN = 32
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(nN)
dd:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bV = nZ
da:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bV
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	er = n0 - bV
	if er != 0 {
		goto de
	}
df:
	cY = c + 120
	es = c + 88
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	iq = *(*int32)(unsafe.Add(a, uint32(j)))
	if et != iq {
		goto dg
	}
dh:
	iD = 1
di:
	if iD == 0 {
		jB = bV
		jC = er
		jD = aJ
		jE = aw
		jF = aK
		goto bI
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iE = oc - ey
	if iE != 0 {
		goto dj
	}
dk:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	iG = base.B2i32(ez == 32)
	iH = iF
	iI = ez
	iJ = iG
	bi = iG | base.B2i32(ez == 9)
	goto bi
B:
	cW = c + 120
	el = c + 104
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if em != ib {
		goto dl
	}
dm:
	ip = 1
dn:
	if ip == 0 {
		jG = ia
		jH = bU
		jI = aJ
		jJ = aw
		jK = aK
		goto bK
	}
	goto dd
db:
	cV = c + 120
	eg = 1
	nF = *(*int32)(unsafe.Add(a, uint32(e)))
	eh = *(*int32)(unsafe.Add(a, uint32(cV)))
	h6 = (nF - eh) << (uint(eg) % 32)
	if uint32(h6) <= uint32(eg) {
		goto do
	}
	ei = h6
dp:
	if eh != 0 {
		goto dq
	}
	m.StepsLeft = d - 1
	nH = Fn9847(m, ei)
	a = m.M
	d = m.StepsLeft
	bh = nH
dr:
	if bh == 0 {
		goto ds
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ej = nI - h7
	if ej != 0 {
		goto dt
	}
du:
	nJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + (nJ - h7)
	nK = *(*int32)(unsafe.Add(a, uint32(e)))
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + (nK-nL)<<(uint(h8)%32)
	*(*int32)(unsafe.Add(a, uint32(cV))) = bh
	h9 = h8
dv:
	if h9 == 0 {
		jL = ef
		jM = bU
		jN = aJ
		jO = aw
		jP = aK
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ek = nM
	goto dc
do:
	ei = eg
	goto dp
dq:
	m.StepsLeft = d - 1
	nG = Fn9850(m, eh, ei)
	a = m.M
	d = m.StepsLeft
	bh = nG
	goto dr
ds:
	h9 = 0
	goto dv
dt:
	base.MemoryFill(m, bh+ej, int32(0), ej)
	goto du
dl:
	ic = ib - em
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	if id-ie <= ic {
		goto dw
	}
	in = em
	eq = ic
	io = ie
dx:
	if eq != 0 {
		goto dy
	}
dz:
	nW = *(*int32)(unsafe.Add(a, uint32(f)))
	nX = *(*int32)(unsafe.Add(a, uint32(i)))
	nY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(f))) = nW + (nX - nY)
	goto dm
dw:
	nO = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = nO
	ig = id
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	en = 1
	ih = (ig - cX) << (uint(en) % 32)
	if uint32(ih) <= uint32(en) {
		goto dB
	}
	eo = ih
dC:
	if cX != 0 {
		goto dD
	}
	m.StepsLeft = d - 1
	nQ = Fn9847(m, eo)
	a = m.M
	d = m.StepsLeft
	aL = nQ
dE:
	if aL == 0 {
		goto dF
	}
	nR = *(*int32)(unsafe.Add(a, uint32(e)))
	ii = *(*int32)(unsafe.Add(a, uint32(cW)))
	ep = nR - ii
	if ep != 0 {
		goto dG
	}
dH:
	nS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + (nS - ii)
	nT = *(*int32)(unsafe.Add(a, uint32(e)))
	nU = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + (nT-nU)<<1
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL
	nV = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = *(*int32)(unsafe.Add(a, uint32(el)))
	ik = nV - ij
	il = *(*int32)(unsafe.Add(a, uint32(e)))
	im = *(*int32)(unsafe.Add(a, uint32(f)))
	if il-im <= ik {
		cX = aL
		ig = il
		goto dA
	}
	in = ij
	eq = ik
	io = im
	goto dx
dB:
	eo = en
	goto dC
dD:
	m.StepsLeft = d - 1
	nP = Fn9850(m, cX, eo)
	a = m.M
	d = m.StepsLeft
	aL = nP
	goto dE
dF:
	ip = 0
	goto dn
dG:
	base.MemoryFill(m, aL+ep, int32(0), ep)
	goto dH
dy:
	base.MemoryCopy(m, io, in, eq)
	goto dz
de:
	base.MemoryFill(m, bV, int32(0), er)
	goto df
dg:
	ir = iq - et
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if is-it <= ir {
		goto dI
	}
	iB = et
	ex = ir
	iC = it
dJ:
	if ex != 0 {
		goto dK
	}
dL:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	oa = *(*int32)(unsafe.Add(a, uint32(j)))
	ob = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + (oa - ob)
	goto dh
dI:
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = n1
	iu = is
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = 1
	iv = (iu - cZ) << (uint(eu) % 32)
	if uint32(iv) <= uint32(eu) {
		goto dN
	}
	ev = iv
dO:
	if cZ != 0 {
		goto dP
	}
	m.StepsLeft = d - 1
	n3 = Fn9847(m, ev)
	a = m.M
	d = m.StepsLeft
	aM = n3
dQ:
	if aM == 0 {
		goto dR
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	iw = *(*int32)(unsafe.Add(a, uint32(cY)))
	ew = n4 - iw
	if ew != 0 {
		goto dS
	}
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + (n5 - iw)
	n6 = *(*int32)(unsafe.Add(a, uint32(e)))
	n7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + (n6-n7)<<1
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	n8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ix = *(*int32)(unsafe.Add(a, uint32(es)))
	iy = n8 - ix
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	if iz-iA <= iy {
		cZ = aM
		iu = iz
		goto dM
	}
	iB = ix
	ex = iy
	iC = iA
	goto dJ
dN:
	ev = eu
	goto dO
dP:
	m.StepsLeft = d - 1
	n2 = Fn9850(m, cZ, ev)
	a = m.M
	d = m.StepsLeft
	aM = n2
	goto dQ
dR:
	iD = 0
	goto di
dS:
	base.MemoryFill(m, aM+ew, int32(0), ew)
	goto dT
dK:
	base.MemoryCopy(m, iC, iB, ex)
	goto dL
dj:
	base.MemoryFill(m, ey, int32(0), iE)
	goto dk
bk:
	iM = ak & 255
	ax = iM
	bW = base.B2i32(iM == 194)
	goto bl
bm:
	if bW == 0 {
		goto dU
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	iS = base.B2i32(iR != 133)
	if iR != 133 {
		ay = ac
		az = ak
		bl = iS
		bm = bW
		goto d
	}
	eB = iS
	eC = bW
C:
	og = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bX = base.B2i32(1 < uint32(og))
	eD = eB
	Q = eC
	goto bn
dU:
	c0 = base.B2i32(ax == 226)
	if c0 == 0 {
		goto dV
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	of = base.B2i32(iO != 128)
	if iO != 128 {
		ay = ac
		az = ak
		bl = of
		bm = c0
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	iQ = base.B2i32(iP&254 == 168)
	if iP&254 == 168 {
		eB = iQ
		eC = c0
		goto C
	}
	ay = ac
	az = ak
	bl = iQ
	bm = c0
	goto d
dV:
	eA = base.B2i32(13 < uint32(ax))
	if 13 < uint32(ax) {
		ay = ac
		az = ak
		bl = ax
		bm = eA
		goto d
	}
	iN = base.B2i32(int32(1)<<(uint(ax)%32)&9217 == 0)
	if int32(1)<<(uint(ax)%32)&9217 == 0 {
		ay = ac
		az = ak
		bl = iN
		bm = eA
		goto d
	}
	eB = iN
	eC = eA
	goto C
bo:
	iT = oh
	goto bp
bq:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(q == 9) != 0 {
		goto dW
	}
	c1 = bX
dX:
	ol = m.G1
	if ol == 0 {
		goto dY
	}
	iU = c1
dZ:
	iV = iU
	goto br
dW:
	m.StepsLeft = d - 1
	oj = Fn765(m, b, 2)
	a = m.M
	d = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		w = b
		x = bX
		y = ak
		z = eD
		A = bi
		B = e
		C = Q
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 9
		goto b
	}
	c1 = oj
	goto dX
dY:
	om = base.B2i32(c1 == 0)
	if c1 == 0 {
		h = b
		g = c
		goto a
	}
	iU = om
	goto dZ
bs:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	op = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(op+5) < uint32(oo) {
		goto d0
	}
	c2 = c + 104
	eE = 1
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	eF = *(*int32)(unsafe.Add(a, uint32(c2)))
	iW = (oq - eF) << (uint(eE) % 32)
	if uint32(iW) <= uint32(eE) {
		goto d1
	}
	eG = iW
d2:
	if eF != 0 {
		goto d3
	}
	m.StepsLeft = d - 1
	os = Fn9847(m, eG)
	a = m.M
	d = m.StepsLeft
	bj = os
d4:
	if bj == 0 {
		goto d5
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l)))
	iX = *(*int32)(unsafe.Add(a, uint32(c2)))
	eH = ot - iX
	if eH != 0 {
		goto d6
	}
d7:
	ou = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + (ou - iX)
	ov = *(*int32)(unsafe.Add(a, uint32(l)))
	ow = *(*int32)(unsafe.Add(a, uint32(c2)))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj + (ov-ow)<<(uint(iY)%32)
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	iZ = iY
d8:
	if iZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		h = b
		g = c
		goto a
	}
d0:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch eI - 10 {
	case 0:
		goto d9
	case 1, 2:
		bk = Q
		goto g
	case 3:
		goto ea
	default:
	}
	if eI == 194 {
		goto eb
	}
	if eI != 226 {
		bk = Q
		goto g
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if ox != 128 {
		bk = Q
		goto g
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	if oy&254 != 168 {
		bk = Q
		goto g
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + aO
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i0 + aO
	*(*uint8)(unsafe.Add(a, uint32(i0))) = uint8(oz)
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1 + aO
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i2 + aO
	*(*uint8)(unsafe.Add(a, uint32(i2))) = uint8(oA)
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i3 + aO
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i5 = i4 + aO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i5
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(oB)
	eM = i5
	eN = aO
D:
	i9 = eN
	ja = eM
	jb = -1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i9 + oL
	oM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oM + 1
	oN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oN + jb
	bk = ja
g:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oO
	q5 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c))) = q5
	c3 = c + 84
	bY = c + 88
	bZ = c + 132
	c4 = bk
	goto bt
d1:
	eG = eE
	goto d2
d3:
	m.StepsLeft = d - 1
	or = Fn9850(m, eF, eG)
	a = m.M
	d = m.StepsLeft
	bj = or
	goto d4
d5:
	iZ = 0
	goto d8
d6:
	base.MemoryFill(m, bj+eH, int32(0), eH)
	goto d7
eb:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oI != 133 {
		bk = Q
		goto g
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i7 + i8
	oJ = 10
	*(*uint8)(unsafe.Add(a, uint32(i7))) = uint8(oJ)
	oK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oK + 2
	eM = Q
	eN = i8
	goto D
E:
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eK + eL
	oG = 10
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oH + eL
	eM = Q
	eN = eL
	goto D
d9:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eK = oF
	goto E
ea:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oC != 10 {
		eK = eJ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eJ + 1
	oD = 10
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(oD)
	i6 = 2
	oE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oE + i6
	i9 = i6
	ja = Q
	jb = -2
	goto ec
bu:
	m.StepsLeft = d - 1
	oQ = Fn984(m, b, c3, bY, c, bZ)
	a = m.M
	d = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		w = b
		x = c3
		y = bY
		z = bZ
		A = bi
		B = e
		C = c4
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 10
		goto b
	}
	c5 = oQ
	goto bv
bw:
	if c5 != 0 {
		eb = c5
		ec = bY
		aJ = bZ
		aw = bi
		aK = c4
		goto bg
	}
	h = b
	g = c
	goto a
bx:
	jc = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c6 = base.B2i32(uint32(oU+5) < uint32(jc))
	c7 = jc
	goto by
bz:
	if c6 == 0 {
		goto ed
	}
	bo = ay
	eS = az
ee:
	if base.I32_extend8_s(eS) < 0 {
		goto ef
	}
	eV = bo
eg:
	jp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eV + jp
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jq = eW + jp
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jq
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(pa)
	jr = eW
	js = jq
eh:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pb + eX
	pc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pc + eX
	pd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jt = pd - eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jt
	b0 = jt
	eY = jr
	da = js
	goto bA
ed:
	c8 = c + 120
	eO = 1
	oW = *(*int32)(unsafe.Add(a, uint32(e)))
	eP = *(*int32)(unsafe.Add(a, uint32(c8)))
	jd = (oW - eP) << (uint(eO) % 32)
	if uint32(jd) <= uint32(eO) {
		goto ei
	}
	eQ = jd
ej:
	if eP != 0 {
		goto ek
	}
	m.StepsLeft = d - 1
	oY = Fn9847(m, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oY
el:
	if bn == 0 {
		goto em
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(e)))
	je = *(*int32)(unsafe.Add(a, uint32(c8)))
	eR = oZ - je
	if eR != 0 {
		goto en
	}
eo:
	o0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + (o0 - je)
	o1 = *(*int32)(unsafe.Add(a, uint32(e)))
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + (o1-o2)<<(uint(jf)%32)
	*(*int32)(unsafe.Add(a, uint32(c8))) = bn
	jg = jf
ep:
	if jg == 0 {
		jy = ay
		jz = az
		jA = c6
		goto bG
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	bo = jh
	eS = o3
	goto ee
ei:
	eQ = eO
	goto ej
ek:
	m.StepsLeft = d - 1
	oX = Fn9850(m, eP, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oX
	goto el
em:
	jg = 0
	goto ep
en:
	base.MemoryFill(m, bn+eR, int32(0), eR)
	goto eo
ef:
	c9 = eS & 255
	if c9&224 != 192 {
		goto eq
	}
	eU = bo
er:
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eU + jn
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jo + jn
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(o8)
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = o9
	goto eg
eq:
	ji = base.B2i32(c9&240 == 224)
	if ji == 0 {
		goto es
	}
	eT = bo
et:
	jl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT + jl
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jm + jl
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(o6)
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eU = o7
	goto er
es:
	if c9&248 != 240 {
		jr = c9
		js = ji
		goto eh
	}
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo + jj
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jk + jj
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(o4)
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eT = o5
	goto et
bB:
	ju = pe
	goto bC
bD:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(q == 11) != 0 {
		goto eu
	}
	eZ = b0
ev:
	pi = m.G1
	if pi|eZ == 0 {
		h = b
		g = c
		goto a
	}
	jw = eZ
	goto bE
eu:
	jv = 1
	m.StepsLeft = d - 1
	pg = Fn765(m, b, jv)
	a = m.M
	d = m.StepsLeft
	ph = m.G1
	if ph == jv {
		w = b
		x = b0
		y = eY
		z = da
		A = bi
		B = e
		C = c7
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 11
		goto b
	}
	eZ = pg
	goto ev
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	ac = jx
	ak = pk
	iK = da
	iL = c7
	goto bj
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bO:
	if s == -1 {
		goto F
	}
	db = c + 120
	e4 = c + 104
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	jQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if e5 != jQ {
		goto ew
	}
ex:
	j3 = 1
ey:
	if j3 == 0 {
		dm = b
		fn = c
		kH = bp
		goto bT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = pB
	if s != 1 {
		goto F
	}
	dd = c + 120
	fa = c + 88
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb != j4 {
		goto ez
	}
eA:
	kh = 1
eB:
	if kh == 0 {
		dn = b
		fo = c
		kI = bp
		goto bV
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = pN
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 21
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q6
	pO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pO
	q7 = *(*int64)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = q7
	pP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pP
	ki = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ki
	if b3 != 0 {
		goto eC
	}
	kj = 5
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = kj
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = pQ - ki
	kk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if kk != 0 {
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if kl != 0 {
		goto eG
	}
eH:
	al = b + 148
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fg == pR {
		goto eI
	}
	aU = fg
eJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 40
	q8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aU))) = rc
	fp = c
	fq = 1
	goto x
ew:
	jR = jQ - e5
	jS = *(*int32)(unsafe.Add(a, uint32(e)))
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	if jS-jT <= jR {
		goto eK
	}
	j1 = e5
	e9 = jR
	j2 = jT
eL:
	if e9 != 0 {
		goto eM
	}
eN:
	py = *(*int32)(unsafe.Add(a, uint32(f)))
	pz = *(*int32)(unsafe.Add(a, uint32(i)))
	pA = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = py + (pz - pA)
	goto ex
eK:
	pq = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = pq
	jU = jS
eO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e6 = 1
	jV = (jU - dc) << (uint(e6) % 32)
	if uint32(jV) <= uint32(e6) {
		goto eP
	}
	e7 = jV
eQ:
	if dc != 0 {
		goto eR
	}
	m.StepsLeft = d - 1
	ps = Fn9847(m, e7)
	a = m.M
	d = m.StepsLeft
	aP = ps
eS:
	if aP == 0 {
		goto eT
	}
	pt = *(*int32)(unsafe.Add(a, uint32(e)))
	jW = *(*int32)(unsafe.Add(a, uint32(db)))
	e8 = pt - jW
	if e8 != 0 {
		goto eU
	}
eV:
	pu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + (pu - jW)
	pv = *(*int32)(unsafe.Add(a, uint32(e)))
	pw = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + (pv-pw)<<1
	*(*int32)(unsafe.Add(a, uint32(db))) = aP
	px = *(*int32)(unsafe.Add(a, uint32(i)))
	jX = *(*int32)(unsafe.Add(a, uint32(e4)))
	jY = px - jX
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	j0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if jZ-j0 <= jY {
		dc = aP
		jU = jZ
		goto eO
	}
	j1 = jX
	e9 = jY
	j2 = j0
	goto eL
eP:
	e7 = e6
	goto eQ
eR:
	m.StepsLeft = d - 1
	pr = Fn9850(m, dc, e7)
	a = m.M
	d = m.StepsLeft
	aP = pr
	goto eS
eT:
	j3 = 0
	goto ey
eU:
	base.MemoryFill(m, aP+e8, int32(0), e8)
	goto eV
eM:
	base.MemoryCopy(m, j2, j1, e9)
	goto eN
ez:
	j5 = j4 - fb
	j6 = *(*int32)(unsafe.Add(a, uint32(e)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if j6-j7 <= j5 {
		goto eW
	}
	kf = fb
	ff = j5
	kg = j7
eX:
	if ff != 0 {
		goto eY
	}
eZ:
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	pL = *(*int32)(unsafe.Add(a, uint32(j)))
	pM = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pK + (pL - pM)
	goto eA
eW:
	pC = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = pC
	j8 = j6
e0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fc = 1
	j9 = (j8 - de) << (uint(fc) % 32)
	if uint32(j9) <= uint32(fc) {
		goto e1
	}
	fd = j9
e2:
	if de != 0 {
		goto e3
	}
	m.StepsLeft = d - 1
	pE = Fn9847(m, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pE
e4:
	if aQ == 0 {
		goto e5
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)))
	ka = *(*int32)(unsafe.Add(a, uint32(dd)))
	fe = pF - ka
	if fe != 0 {
		goto e6
	}
e7:
	pG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + (pG - ka)
	pH = *(*int32)(unsafe.Add(a, uint32(e)))
	pI = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + (pH-pI)<<1
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	pJ = *(*int32)(unsafe.Add(a, uint32(j)))
	kb = *(*int32)(unsafe.Add(a, uint32(fa)))
	kc = pJ - kb
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = *(*int32)(unsafe.Add(a, uint32(f)))
	if kd-ke <= kc {
		de = aQ
		j8 = kd
		goto e0
	}
	kf = kb
	ff = kc
	kg = ke
	goto eX
e1:
	fd = fc
	goto e2
e3:
	m.StepsLeft = d - 1
	pD = Fn9850(m, de, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pD
	goto e4
e5:
	kh = 0
	goto eB
e6:
	base.MemoryFill(m, aQ+fe, int32(0), fe)
	goto e7
eY:
	base.MemoryCopy(m, kg, kf, ff)
	goto eZ
eC:
	kj = 4
	goto eD
eE:
	m.StepsLeft = d - 1
	Fn9848(m, kk)
	a = m.M
	d = m.StepsLeft
	goto eF
eG:
	m.StepsLeft = d - 1
	Fn9848(m, kl)
	a = m.M
	d = m.StepsLeft
	goto eH
e8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	di = c + 32
	ks = fg
	kt = al
	goto bP
eI:
	aR = b + 136
	bq = b + 144
	df = b + 140
	fh = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	pS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != pS {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	if fh != dg {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	fi = 1
	km = (dg - br) << (uint(fi) % 32)
	if uint32(km) <= uint32(fi) {
		goto e9
	}
	fj = km
fa:
	if br != 0 {
		goto fb
	}
	m.StepsLeft = d - 1
	pU = Fn9847(m, fj)
	a = m.M
	d = m.StepsLeft
	aS = pU
fc:
	if aS == 0 {
		goto fd
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bq)))
	pW = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aS + (pV - pW)
	pX = *(*int32)(unsafe.Add(a, uint32(al)))
	pY = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aS + (pX - pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(df)))
	p0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aS + (pZ-p0)<<1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	p1 = *(*int32)(unsafe.Add(a, uint32(df)))
	p2 = *(*int32)(unsafe.Add(a, uint32(al)))
	aT = p1
	dh = aS
	fk = p2
G:
	if aT == fk {
		goto fe
	}
ff:
	kr = 1
fg:
	if kr == 0 {
		goto e8
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(al)))
	aU = p7
	goto eJ
e9:
	fj = fi
	goto fa
fb:
	m.StepsLeft = d - 1
	pT = Fn9850(m, br, fj)
	a = m.M
	d = m.StepsLeft
	aS = pT
	goto fc
fd:
	kr = 0
	goto fg
fe:
	fl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aT == fl {
		goto fh
	}
	kn = aT - fl
	if kn != 0 {
		goto fi
	}
fj:
	p3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	p5 = *(*int32)(unsafe.Add(a, uint32(al)))
	ko = p4
	kp = p3
	kq = p5
fk:
	*(*int32)(unsafe.Add(a, uint32(al))) = kq - ko + kp
	p6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = p6
	goto ff
fh:
	ko = aT
	kp = dh
	kq = aT
	goto fk
fi:
	base.MemoryCopy(m, dh, fl, kn)
	goto fj
bQ:
	ku = 0
	p9 = m.G1
	if p9 == 2 {
		goto fl
	}
	u = di
	kw = ku
fm:
	qg = m.G1
	if qg == 2 {
		goto fn
	}
	kx = ku
fo:
	qn = m.G1
	if qn != 0 {
		goto fp
	}
	dj = base.B2i32(u == 0)
fq:
	qo = m.G1
	if dj|qo == 0 {
		goto fr
	}
	qq = m.G1
	kz = 0
	if base.B2i32(qq == kz)|base.B2i32(kx == kz) != 0 {
		goto fs
	}
ft:
	qs = m.G1
	if qs == 0 {
		goto fu
	}
	b1 = dj
j:
	qt = m.G1
	if qt == 0 {
		goto fv
	}
	kB = b1
fw:
	kC = kB
fx:
	qu = m.G1
	if qu == 0 {
		goto fy
	}
k:
	qv = m.G1
	if qv == 0 {
		goto fz
	}
H:
	qF = m.G1
	if qF == 1 {
		w = di
		x = ks
		y = kt
		z = e2
		A = e3
		B = e
		C = bp
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 12
		goto b
	}
	goto bR
fl:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(kv)))
	qf = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	u = qe
	kw = qf
	goto fm
fA:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = 0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = u
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = dj
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 8
	goto H
fn:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	kx = qm
	goto fo
fp:
	dj = kw
	goto fq
fr:
	qp = *(*int32)(unsafe.Add(a, uint32(u)))
	switch qp - 4 {
	case 0:
		goto fB
	default:
		goto k
	case 14, 15, 17:
	case 16:
		goto fC
	}
	ky = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ky == 0 {
		goto k
	}
	kC = ky
	goto fx
fC:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dl == 0 {
		b1 = dl
		goto j
	}
	m.StepsLeft = d - 1
	Fn9848(m, dl)
	a = m.M
	d = m.StepsLeft
	b1 = dl
	goto j
fB:
	dk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dk == 0 {
		b1 = dk
		goto j
	}
	m.StepsLeft = d - 1
	Fn9848(m, dk)
	a = m.M
	d = m.StepsLeft
	b1 = dk
	goto j
fs:
	m.StepsLeft = d - 1
	Fn9752(m, 16846577, 16908699, 586, 16868387)
	a = m.M
	d = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto fA
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	kA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kA == 0 {
		goto k
	}
	kB = kA
	goto fw
fy:
	m.StepsLeft = d - 1
	Fn9848(m, kC)
	a = m.M
	d = m.StepsLeft
	goto k
fz:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(u))) = b2
	goto H
bU:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 1
	h = dm
	g = fn
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(dn))) = 1
	h = dn
	g = fo
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 16831673
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	rd = *(*int64)(unsafe.Add(a, uint32(aA)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rd
	qK = *(*int32)(unsafe.Add(a, uint32(aA)+152))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = qK
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16855323
	re = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = re
	qL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = qL
	goto bY
bZ:
	kM = h
	goto b6
b0:
	m.StepsLeft = d - 1
	Fn9848(m, kJ)
	a = m.M
	d = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = d - 1
	Fn9848(m, kK)
	a = m.M
	d = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = d - 1
	Fn9848(m, kL)
	a = m.M
	d = m.StepsLeft
	goto b5
b7:
	m.G0 = fp + 160
	m.StepsLeft = d
	return fq
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, e0, e1, e2, e3, e4, aG, e5, e6, e7, e8, e9, aH, a8, a9, ba int32
	var bb, fa, fb, fc, fd, fe, ff, fg, fh, cV, fi, fj, fk, fl, fm, p int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, u, cW, k int32
	var O, bS, b, X, Y, bT, bc, G, bd, cX, fA, fB, fC, fD, fE, fF int32
	var fG, Z, fH, fI, cY, fJ, be, i, fK, cZ, fL, fM, d, fN, c0, fO int32
	var bf, bg, fP, fQ, c1, fR, fS, c2, fT, c3, c4, f, fU, bU, fV, fW int32
	var fX, fY, c5, c6, H, aI, fZ, P, f0, aa, j, f1, f2, f3, f4, bh int32
	var f5, bi, f6, R, bj, f7, aJ, c7, f8, bV, c8, I, f9, c9, aK, ga int32
	var da, bW, db, aL, gb, aM, gc, bk, dc, dd, bX, gd, bl, bm, ap, aN int32
	var ge, gf, gg, de, df, bn, gh, gi, bY, dg, aq, dh, di, bo, bp, bZ int32
	var aO, b0, b1, bq, J, dj, dk, dl, b2, gj, gk, br, dm, dn, b3, bs int32
	var do, gl, bt, dp, B, bu, bv, dq, gm, dr, gn, gp, gq, ds, bw, K int32
	var gr, gs, dt, b4, du, aP, dv, b5, dw, aQ, dx, b6, dy, aR, dz, b7 int32
	var dA, bx, dB, b8, dC, by, dD, b9, dE, bz, dF, ca, dG, bA, dH, dI int32
	var cb, cc, aS, cd, ce, cf, bB, v, dJ, dK, dL, dM, gt, gu, bC, dN int32
	var dO, cg, aT, gv, bD, dP, ch, dQ, ab, S, bE, bF, bG, ci, gw, cj int32
	var gx, gy, gz, gA, gB, dR, dS, gC, bH, gD, gE, gF, g, ck, dT, gG int32
	var cl, dU, gH, gI, cm, aU, dV, gJ, cn, dW, gK, gL, co, aV, dX, gM int32
	var cp, dY, gN, gO, cq, aW, dZ, gP, cr, d0, gQ, gR, cs, aX, d1, gS int32
	var ct, d2, gT, gU, cu, aY, d3, d4, gV, cv, d5, gW, gX, aZ, d6, d7 int32
	var d8, gY, cw, d9, gZ, ac, ea, g0, g1, g2, g3, cx, a0, eb, ar, cy int32
	var g4, ad, Q, g5, cz, g6, g7, g8, g9, ec, a1, a2, ae, af, ag, ah int32
	var o, w, q, x, y, ed, ha, l, bI, cA, ai, z, as, at, hb, hc int32
	var hd, r, he, hf, hg, hh, hi, ee, ef, bJ, a3, hj, hk, hl, T, aj int32
	var eg, hm, ak, bK, cB, eh, ei, hn, ho, hp, ej, a4, hq, U, ek, hr int32
	var el, hs, ht, hu, cC, C, L, V, hv, hw, cD, hx, em, en, cE, hy int32
	var eo, cF, hz, ep, eq, cG, hA, bL, N, hB, hC, hD, A, D, E, er int32
	var hE, n, a5, cH, au, cI, bM, hF, hG, hH, s, hI, hJ, hK, hL, hM int32
	var cJ, cK, av, a6, cL, hN, hO, hP, al, am, an, es, hQ, bN, et, eu int32
	var ev, ew, hR, hS, hT, ex, ey, hU, W, bO, bP, bQ, cM, hV, cN, hW int32
	var hX, hY, hZ, h0, ez, eA, h1, bR, h2, h3, h4, h, eB, cO, ao, eC int32
	var eD, h5, eE, h6, cP, eF, h7, eG, h8, cQ, eH, h9, eI, ia, cR, eJ int32
	var ib, eK, ic, eL, cS, id, eM, ie, eN, cT, ig, eO, ih, eP, cU, ii int32
	var eQ, e, ij, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, ik, il, im int32
	var in, io, ip, t, iq, ir, is, eR, eS, eT, eU, eV, eW, it, eX, iu int32
	var iv, iw, ix, iy, iz, iA, a7, iB, iC, iD int32
	var eY, eZ int64
	F = 0
	e0 = m.G1
	if e0 == 2 {
		goto r
	}
	aH = l0
	a8 = l1
	a9 = l2
	ba = l3
	bb = l4
s:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto t
	}
	cV = 0
u:
	if base.B2i32(fa == 0)|base.B2i32(cV == 0) != 0 {
		goto v
	}
	eX = aH
w:
	iu = m.G1
	if iu == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = e5
	a8 = e6
	a9 = e7
	ba = e8
	bb = e9
	goto s
y:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = eV
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 20
	m.StepsLeft = c
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cV = fh
	goto u
v:
	fi = m.G1
	if fi == 2 {
		goto z
	}
	u = a9
	cW = F
	k = bb
	O = a8
	bS = F
	b = ba
	X = F
	Y = aH
	bT = F
	bc = F
	G = F
	bd = F
	cX = F
A:
	fA = m.G1
	if fA == 2 {
		goto B
	}
	Z = F
C:
	fH = m.G1
	if fH == 0 {
		goto D
	}
	be = cW
	i = cX
E:
	fK = m.G1
	cZ = 0
	if base.B2i32(fK == cZ)|base.B2i32(Z == cZ) != 0 {
		goto F
	}
	d = bT
G:
	fN = m.G1
	if fN == 0 {
		goto H
	}
	bf = be
	bg = bS
I:
	fP = m.G1
	if fP|bf == 0 {
		goto J
	}
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(Z == 1) != 0 {
		goto K
	}
	c3 = bg
L:
	c4 = bf
	f = c3
M:
	fU = m.G1
	if fU != 0 {
		goto N
	}
	bU = base.B2i32(125152 < uint32(d-65))
O:
	fV = m.G1
	if fV == 0 {
		goto P
	}
	l = bU
	bI = O
	cA = X
	ai = Y
	z = bc
	as = G
	at = bd
Q:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(Z == 2) != 0 {
		goto R
	}
	r = bI
S:
	he = m.G1
	hf = m.G1
	if hf != 0 {
		goto T
	}
	if 125152 < uint32(r-65) {
		T = r
		aj = as
		goto g
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>13)&524286)+uint32(_consts[32]))))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(r&127<<1)+uint32(_consts[33]))))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&254)+uint32(_consts[32]))))
	ee = hg + (hh + hi)
	if 3205 < uint32(ee) {
		T = r
		aj = as
		goto g
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[34]))))
	if ef < 0 {
		T = r
		aj = as
		goto g
	}
	bJ = ef * 20
	a3 = bJ + 18537940
	if a3 == 0 {
		T = r
		aj = a3
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[35])))
	if hj != r {
		T = r
		aj = a3
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	if hk&7 != 1 {
		T = r
		aj = a3
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	T = hl
	aj = a3
g:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	eg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ak = T
	bK = eg
	cB = aj
	eh = base.B2i32(eg == hm)
U:
	if eh != 0 {
		goto V
	}
	ei = 1
W:
	if ei != 0 {
		goto X
	}
	a4 = bK
Y:
	hq = m.G1
	if hq == 0 {
		goto Z
	}
	n = l
	a5 = ak
	cH = f
	au = ai
	cI = d
	bM = cB
aa:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(Z == 4) != 0 {
		goto ab
	}
	s = cH
ac:
	hI = m.G1
	hJ = m.G1
	if hJ != 0 {
		goto ad
	}
	if 125152 < uint32(s-65) {
		al = s
		am = au
		an = z
		goto h
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>13)&524286)+uint32(_consts[32]))))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(s&127<<1)+uint32(_consts[33]))))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&254)+uint32(_consts[32]))))
	cJ = hK + (hL + hM)
	if 3205 < uint32(cJ) {
		al = s
		am = cJ
		an = z
		goto h
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[34]))))
	if cK < 0 {
		al = s
		am = cK
		an = z
		goto h
	}
	av = cK * 20
	a6 = av + 18537940
	if a6 == 0 {
		al = s
		am = av
		an = a6
		goto h
	}
	cL = av + 18537936
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
	if s != hN {
		al = s
		am = cL
		an = a6
		goto h
	}
	hO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	if hO&7 != 1 {
		al = s
		am = cL
		an = a6
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	al = hP
	am = cL
	an = a6
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	es = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bN = es
	et = am
	eu = an
	ev = base.B2i32(es == hQ)
ae:
	if ev != 0 {
		goto af
	}
	ew = 1
ag:
	if ew != 0 {
		goto ah
	}
	ey = bN
ai:
	hU = m.G1
	if hU == 0 {
		goto aj
	}
	eQ = n
ak:
	e = eQ
a:
	ij = m.G1
	if ij == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	it = m.G1
	if it == 1 {
		goto y
	}
	eX = eW
	goto w
z:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 52
	fm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fx = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	u = fp
	cW = fz
	k = fn
	O = fo
	bS = fr
	b = fq
	X = fs
	Y = fy
	bT = ft
	bc = fu
	G = fv
	bd = fw
	cX = fx
	goto A
i:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = aF
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = i
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 52
	eR = aH
	eS = a8
	eT = a9
	eU = ba
	eV = bb
	eW = 0
	goto m
B:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	Z = fG
	goto C
D:
	fI = m.G0
	cY = fI + -64
	m.G0 = cY
	fJ = *(*int32)(unsafe.Add(a, uint32(k+20)))
	be = fJ
	i = cY
	goto E
F:
	m.StepsLeft = c - 1
	fL = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, O, u, k)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aw = be
		ax = O
		ay = bS
		az = X
		aA = Y
		aB = bT
		aC = bc
		aD = G
		aE = bd
		aF = 0
		goto i
	}
	d = fL
	goto G
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fO = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = base.B2i32(c0 != fO)
	bg = c0
	goto I
J:
	fQ = base.B2i32(uint32(O) < uint32(u))
	if uint32(O) < uint32(u) {
		goto am
	}
	c1 = 0
an:
	c4 = fQ
	f = c1
	goto M
am:
	c1 = bg
	goto an
K:
	m.StepsLeft = c - 1
	fS = Fn7101(m, O, u, k)
	a = m.M
	c = m.StepsLeft
	c2 = 1
	fT = m.G1
	if fT == c2 {
		aw = bf
		ax = O
		ay = bg
		az = X
		aA = Y
		aB = d
		aC = bc
		aD = G
		aE = bd
		aF = c2
		goto i
	}
	c3 = fS
	goto L
N:
	bU = c4
	goto O
P:
	if bU != 0 {
		ac = X
		goto j
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[32]))))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[32]))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[33]))))
	c5 = fW + (fX + fY)
	if 3205 < uint32(c5) {
		ac = X
		goto j
	}
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[34]))))
	if c6 < 0 {
		ac = X
		goto j
	}
	H = c6 * 20
	aI = H + 18537940
	if aI == 0 {
		ac = aI
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	if d != fZ {
		ac = aI
		goto j
	}
	P = 1
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	aa = f0 & 7
	if aa == P {
		goto ao
	}
	bX = 0
	gd = base.B2i32(Y&1073741824 == bX)
	if Y&1073741824 == bX {
		ae = bX
		af = aI
		ag = aa
		ah = gd
		goto f
	}
	bl = 0
	bm = i + 16
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bl+(H+18537944))))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap
	aN = 1
	if 125154 < uint32(ap-97) {
		aq = aN
		goto k
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>13)&524286)+uint32(_consts[28]))))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&254)+uint32(_consts[30]))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(ap&127<<1)+uint32(_consts[29]))))
	de = ge + (gf + gg)
	if 2901 < uint32(de) {
		aq = aN
		goto k
	}
	df = int32(*(*int16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[31]))))
	if df < 0 {
		aq = aN
		goto k
	}
	bn = df * 20
	if bn+18111252 == 0 {
		aq = aN
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
	if gh != ap {
		aq = aN
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[39])))
	bY = gi & 7
	if bY == 0 {
		goto n
	}
	dg = bY << 2
	if dg == 0 {
		goto n
	}
	base.MemoryCopy(m, bm+4, bn+18111256, dg)
n:
	aq = bY + 1
k:
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(i+dh+bl))) = aq
	di = bl + dh
	if aa<<2 != di {
		bl = di
		bm = bm + 16
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa != 2 {
		goto aq
	}
	if bo <= 0 {
		goto ar
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = 0
	aO = bZ
	b0 = bZ
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bp <= 0 {
		bt = aO
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i+16+b0<<2)))
	if bp != 1 {
		goto at
	}
	dn = 0
	b3 = aO
au:
	bs = b + b3*20
	*(*int32)(unsafe.Add(a, uint32(bs))) = f
	*(*int32)(unsafe.Add(a, uint32(bs+8))) = b1
	do = 2
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = do
	gl = *(*int32)(unsafe.Add(a, uint32(i+32+dn<<(uint(do)%32))))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gl
	bt = b3 + 1
o:
	dp = b0 + 1
	if bo != dp {
		aO = bt
		b0 = dp
		goto as
	}
	B = bt
av:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	if 7963 < uint32(bu-97) {
		e = B
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	if 7963 < uint32(bv-97) {
		e = B
		goto a
	}
	dq = 7
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(dq)%32)))+uint32(_consts[41]))))
	dr = 127
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bu&dr)+uint32(_consts[41]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(dq)%32)))+uint32(_consts[41]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bv&dr)+uint32(_consts[41]))))
	ds = gm + (gn + (gp + gq)) + 3
	if 78 < uint32(ds) {
		e = B
		goto a
	}
	bw = int32(*(*int16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[42]))))
	if bw < 0 {
		e = B
		goto a
	}
	K = bw * 24
	gr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	if gr != bu {
		e = B
		goto a
	}
	if K+18140672 == -8 {
		e = B
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	if bv != gs {
		e = B
		goto a
	}
	eY = base.I64_extend_i32_u(bw) & 65535
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	if dt != d {
		goto aw
	}
	aP = B
ax:
	if int64(1)<<(uint(eY)%64)&540431957423390527 != 0 {
		e = aP
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	if dv != d {
		goto ay
	}
	aQ = aP
az:
	if int64(1)<<(uint(eY)%64)&36028794880032896 != 0 {
		e = aQ
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	if dx != d {
		goto aA
	}
	aR = aQ
aB:
	if bw == 6 {
		e = aR
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	if dz != d {
		goto aC
	}
	bx = aR
aD:
	dB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	if dB != d {
		goto aE
	}
	by = bx
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	if dD != d {
		goto aG
	}
	bz = by
aH:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	if d == dF {
		e = bz
		goto a
	}
	ca = b + bz*20
	*(*int32)(unsafe.Add(a, uint32(ca))) = f
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = dF
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = dG
	e = bz + dG
	goto a
b:
	if Y&1073741824 == 0 {
		e = o
		goto a
	}
	ed = O + f
	if uint32(u) <= uint32(ed) {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	ha = *(*int32)(unsafe.Add(a, uint32(k+20)))
	l = o
	bI = ha
	cA = w
	ai = ed
	z = q
	as = x
	at = y
	goto Q
f:
	o = ae
	w = af
	q = d
	x = ag
	y = ah
	goto b
j:
	ea = 0
	g0 = base.B2i32(125154 < uint32(d-97))
	if 125154 < uint32(d-97) {
		ae = ea
		af = ac
		ag = G
		ah = g0
		goto f
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[28]))))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[29]))))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[30]))))
	cx = g1 + (g2 + g3)
	a0 = base.B2i32(2901 < uint32(cx))
	if 2901 < uint32(cx) {
		ae = ea
		af = ac
		ag = G
		ah = a0
		goto f
	}
	eb = int32(*(*int16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[31]))))
	if eb < 0 {
		a1 = ac
		a2 = a0
		goto l
	}
	ar = eb * 20
	cy = ar + 18111252
	if cy == 0 {
		a1 = cy
		a2 = a0
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[38])))
	if d != g4 {
		a1 = cy
		a2 = a0
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	if ad&4 != 0 {
		a1 = ad
		a2 = a0
		goto l
	}
	Q = ad & 3
	g5 = base.B2i32(Q == 0)
	if Q == 0 {
		a1 = ad
		a2 = g5
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cz
	g6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g6
	g7 = base.B2i32(Q == cz)
	if Q == cz {
		ae = Q
		af = ad
		ag = G
		ah = g7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	g8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g8
	g9 = base.B2i32(Q == 2)
	if Q == 2 {
		ae = Q
		af = ad
		ag = G
		ah = g9
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	ae = Q
	af = ad
	ag = G
	ah = ec
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	f1 = base.B2i32(125154 < uint32(j-97))
	if 125154 < uint32(j-97) {
		o = P
		w = aI
		q = j
		x = aa
		y = f1
		goto b
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&524286)+uint32(_consts[28]))))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(j&127<<1)+uint32(_consts[29]))))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&254)+uint32(_consts[30]))))
	bh = f2 + (f3 + f4)
	f5 = base.B2i32(2901 < uint32(bh))
	if 2901 < uint32(bh) {
		o = P
		w = bh
		q = j
		x = aa
		y = f5
		goto b
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[31]))))
	f6 = base.B2i32(bi < 0)
	if bi < 0 {
		o = P
		w = bi
		q = j
		x = aa
		y = f6
		goto b
	}
	R = bi * 20
	bj = R + 18111252
	f7 = base.B2i32(bj == 0)
	if bj == 0 {
		o = P
		w = R
		q = j
		x = bj
		y = f7
		goto b
	}
	aJ = R + 18111248
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	f8 = base.B2i32(j != c7)
	if j != c7 {
		o = P
		w = aJ
		q = j
		x = bj
		y = f8
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	c8 = bV & 4
	if c8 != 0 {
		o = P
		w = aJ
		q = j
		x = bV
		y = c8
		goto b
	}
	I = bV & 3
	f9 = base.B2i32(I == 0)
	if I == 0 {
		o = P
		w = aJ
		q = j
		x = I
		y = f9
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[52])))
	if d != c9 {
		goto aI
	}
	aK = P
aJ:
	ga = base.B2i32(I == 1)
	if I == 1 {
		o = aK
		w = aJ
		q = j
		x = I
		y = ga
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
	if d != da {
		goto aK
	}
	aL = aK
aL:
	gb = base.B2i32(I == 2)
	if I == 2 {
		o = aL
		w = aJ
		q = j
		x = I
		y = gb
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	gc = base.B2i32(d == aM)
	if d == aM {
		o = aL
		w = aM
		q = j
		x = I
		y = gc
		goto b
	}
	bk = aL*20 + b
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = aM
	dc = bk + 4
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	o = aL + dd
	w = aM
	q = j
	x = bk
	y = dc
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c9
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	aK = 2
	goto aJ
aK:
	bW = aK*20 + b
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	*(*int32)(unsafe.Add(a, uint32(bW+8))) = da
	db = 1
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = db
	aL = aK + db
	goto aL
p:
	S = 0
	bE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	if 867 < uint32(bE-102) {
		g = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	if 867 < uint32(bF-102) {
		g = S
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	if 867 < uint32(bG-102) {
		g = S
		goto d
	}
	ci = 7
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(ci)%32)))+uint32(_consts[56]))))
	cj = 127
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bE&cj)+uint32(_consts[56]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(ci)%32)))+uint32(_consts[56]))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bF&cj)+uint32(_consts[56]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bG&cj)+uint32(_consts[56]))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(ci)%32)))+uint32(_consts[56]))))
	dR = gw + (gx + (gy + (gz + (gA + gB))))
	if 25 < uint32(dR) {
		g = S
		goto d
	}
	dS = dR + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(dS))%64)&106102737862656 == 0 {
		g = S
		goto d
	}
	gC = int32(*(*int16)(unsafe.Add(a, uint32(dS<<1)+uint32(_consts[57]))))
	bH = gC * 28
	gD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[58])))
	if bE != gD {
		g = S
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[59])))
	if bF != gE {
		g = S
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	if bG != gF {
		g = S
		goto d
	}
	g = bH + 18142108
d:
	if g == 0 {
		e = ab
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if ck&4 != 0 {
		e = ab
		goto a
	}
	if ck&3 == 0 {
		e = ab
		goto a
	}
	dT = g + 4
	gG = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gG != d {
		goto aM
	}
	cm = ck
	aU = ab
aN:
	if cm&6 == 0 {
		e = aU
		goto a
	}
	dV = g + 8
	gJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if gJ != d {
		goto aO
	}
	co = cm
	aV = aU
aP:
	if uint32(co&7) < 3 {
		e = aV
		goto a
	}
	dX = g + 12
	gM = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gM != d {
		goto aQ
	}
	cq = co
	aW = aV
aR:
	if cq&4 == 0 {
		e = aW
		goto a
	}
	dZ = g + 16
	gP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gP != d {
		goto aS
	}
	cs = cq
	aX = aW
aT:
	if uint32(cs&7) < 5 {
		e = aX
		goto a
	}
	d1 = g + 20
	gS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if gS != d {
		goto aU
	}
	cu = cs
	aY = aX
aV:
	d3 = 6
	if cu&d3 != d3 {
		e = aY
		goto a
	}
	d4 = g + 24
	gV = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gV != d {
		goto aW
	}
	aZ = aY
	d6 = cu
aX:
	d7 = 7
	if d6&d7 != d7 {
		e = aZ
		goto a
	}
	d8 = g + 28
	gY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d == gY {
		e = aZ
		goto a
	}
	cw = b + aZ*20
	*(*int32)(unsafe.Add(a, uint32(cw))) = f
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = d9
	gZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = gZ
	e = aZ + d9
	goto a
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = dH
	cc = F
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < dI {
		goto a0
	}
	ch = cb
a1:
	dQ = cc + 1
	if dQ != bo {
		cb = ch
		cc = dQ
		goto aZ
	}
	ab = ch
	goto p
aq:
	if 0 < bo {
		goto aY
	}
	ab = 0
	goto p
ar:
	B = 0
	goto av
at:
	bq = i + 36
	J = b + aO*20
	dj = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	dk = 8
	*(*int32)(unsafe.Add(a, uint32(J+dk))) = b1
	dl = 4
	b2 = 2
	*(*int32)(unsafe.Add(a, uint32(J+dl))) = b2
	*(*int32)(unsafe.Add(a, uint32(J+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(J+24))) = b2
	*(*int32)(unsafe.Add(a, uint32(J+20))) = f
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(J+32))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bq-dl)))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = gk
	br = dj - b2
	if bZ-bp&2147483646 != br {
		bq = bq + dk
		J = J + 40
		dj = br
		goto a2
	}
	dm = aO - br
	if bp&1 == 0 {
		bt = dm
		goto o
	}
	dn = 0 - br
	b3 = dm
	goto au
aw:
	b4 = b + B*20
	*(*int32)(unsafe.Add(a, uint32(b4))) = f
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = dt
	du = 1
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = du
	aP = B + du
	goto ax
ay:
	b5 = b + aP*20
	*(*int32)(unsafe.Add(a, uint32(b5))) = f
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = dv
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = dw
	aQ = aP + dw
	goto az
aA:
	b6 = b + aQ*20
	*(*int32)(unsafe.Add(a, uint32(b6))) = f
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = dx
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = dy
	aR = aQ + dy
	goto aB
aC:
	b7 = b + aR*20
	*(*int32)(unsafe.Add(a, uint32(b7))) = f
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = dz
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = dA
	bx = aR + dA
	goto aD
aE:
	b8 = b + bx*20
	*(*int32)(unsafe.Add(a, uint32(b8))) = f
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = dB
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = dC
	by = bx + dC
	goto aF
aG:
	b9 = b + by*20
	*(*int32)(unsafe.Add(a, uint32(b9))) = f
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = dD
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = dE
	bz = by + dE
	goto aH
a0:
	aS = cb
	cd = 0
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA <= 0 {
		bD = aS
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+32+cd<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+16+cc<<2)))
	if bA != 1 {
		goto a4
	}
	dO = 0
	cg = aS
a5:
	aT = b + cg*20
	*(*int32)(unsafe.Add(a, uint32(aT))) = f
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = ce
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = cf
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = 3
	gv = *(*int32)(unsafe.Add(a, uint32(i+48+dO<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT+16))) = gv
	bD = cg + 1
q:
	dP = cd + 1
	if dI != dP {
		aS = bD
		cd = dP
		goto a3
	}
	ch = bD
	goto a1
a4:
	bB = i + 52
	v = b + aS*20
	dJ = 0
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ce
	dK = 8
	*(*int32)(unsafe.Add(a, uint32(v+dK))) = cf
	dL = 4
	dM = 3
	*(*int32)(unsafe.Add(a, uint32(v+dL))) = dM
	*(*int32)(unsafe.Add(a, uint32(v+32))) = ce
	*(*int32)(unsafe.Add(a, uint32(v+28))) = cf
	*(*int32)(unsafe.Add(a, uint32(v+24))) = dM
	*(*int32)(unsafe.Add(a, uint32(v+20))) = f
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v+36))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(bB-dL)))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = gu
	bC = dJ - 2
	if bC != dH-bA&2147483646 {
		bB = bB + dK
		v = v + 40
		dJ = bC
		goto a6
	}
	dN = aS - bC
	if bA&1 == 0 {
		bD = dN
		goto q
	}
	dO = 0 - bC
	cg = dN
	goto a5
aM:
	cl = b + ab*20
	*(*int32)(unsafe.Add(a, uint32(cl))) = f
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = dU
	gH = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(cl+8))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = gI
	aU = ab + dU
	goto aN
aO:
	cn = b + aU*20
	*(*int32)(unsafe.Add(a, uint32(cn))) = f
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(cn+4))) = dW
	gK = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(cn+8))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	co = gL
	aV = aU + dW
	goto aP
aQ:
	cp = b + aV*20
	*(*int32)(unsafe.Add(a, uint32(cp))) = f
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = dY
	gN = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(cp+8))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = gO
	aW = aV + dY
	goto aR
aS:
	cr = b + aW*20
	*(*int32)(unsafe.Add(a, uint32(cr))) = f
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = d0
	gQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(cr+8))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(g)))
	cs = gR
	aX = aW + d0
	goto aT
aU:
	ct = b + aX*20
	*(*int32)(unsafe.Add(a, uint32(ct))) = f
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = d2
	gT = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = gU
	aY = aX + d2
	goto aV
aW:
	cv = b + aY*20
	*(*int32)(unsafe.Add(a, uint32(cv))) = f
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = d5
	gW = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = aY + d5
	d6 = gX
	goto aX
l:
	ae = 0
	af = a1
	ag = G
	ah = a2
	goto f
R:
	m.StepsLeft = c - 1
	hc = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ai, u, k)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aw = l
		ax = bI
		ay = f
		az = cA
		aA = ai
		aB = d
		aC = z
		aD = as
		aE = at
		aF = 2
		goto i
	}
	r = hc
	goto S
T:
	ak = r
	bK = cA
	cB = as
	eh = at
	goto U
V:
	ei = he
	goto W
X:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(Z == 3) != 0 {
		goto a7
	}
	ej = bK
a8:
	a4 = ej
	goto Y
a7:
	m.StepsLeft = c - 1
	ho = Fn7101(m, ai, u, k)
	a = m.M
	c = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		aw = l
		ax = ak
		ay = f
		az = bK
		aA = ai
		aB = d
		aC = z
		aD = cB
		aE = at
		aF = 3
		goto i
	}
	ej = ho
	goto a8
Z:
	U = f + a4
	if 7963 < uint32(z-97) {
		A = l
		D = f
		E = d
		goto c
	}
	if 7963 < uint32(ak-97) {
		A = l
		D = f
		E = d
		goto c
	}
	ek = 7
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(ek)%32)))+uint32(_consts[41]))))
	el = 127
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(z&el)+uint32(_consts[41]))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ek)%32)))+uint32(_consts[41]))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ak&el)+uint32(_consts[41]))))
	cC = hr + (hs + (ht + hu)) + 3
	if 78 < uint32(cC) {
		A = l
		D = cC
		E = d
		goto c
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[42]))))
	if C < 0 {
		A = l
		D = C
		E = d
		goto c
	}
	L = C * 24
	V = L + 18140672
	hv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	if z != hv {
		A = l
		D = C
		E = V
		goto c
	}
	if V == -8 {
		A = l
		D = C
		E = V
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	if hw != ak {
		A = l
		D = C
		E = V
		goto c
	}
	cD = b + l*20
	*(*int32)(unsafe.Add(a, uint32(cD))) = U
	hx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = hx
	em = 1
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = em
	en = l + em
	eZ = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if eZ&540431957423390527 != 0 {
		goto a9
	}
	cE = b + en*20
	*(*int32)(unsafe.Add(a, uint32(cE))) = U
	hy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(cE+8))) = hy
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = 1
	eo = l + 2
	if eZ&36028794880032896 != 0 {
		goto ba
	}
	cF = b + eo*20
	*(*int32)(unsafe.Add(a, uint32(cF))) = U
	hz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = hz
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = 1
	ep = l + 3
	if C == 6 {
		goto bb
	}
	eq = 20
	cG = b + ep*eq
	*(*int32)(unsafe.Add(a, uint32(cG))) = U
	hA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cG+8))) = hA
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = bL
	N = b + l*eq
	hB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(N+128))) = hB
	*(*int32)(unsafe.Add(a, uint32(N+124))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+120))) = U
	hC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(N+108))) = hC
	*(*int32)(unsafe.Add(a, uint32(N+104))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+100))) = U
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(N+88))) = hD
	*(*int32)(unsafe.Add(a, uint32(N+84))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+80))) = U
	A = l + 7
	D = N
	E = V
c:
	er = a4 + ai
	if uint32(u) <= uint32(er) {
		e = A
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(k+20)))
	n = A
	a5 = er
	cH = D
	au = hE
	cI = E
	bM = U
	goto aa
a9:
	A = en
	D = C
	E = V
	goto c
ba:
	A = eo
	D = C
	E = V
	goto c
bb:
	A = ep
	D = C
	E = V
	goto c
ab:
	m.StepsLeft = c - 1
	hG = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, a5, u, k)
	a = m.M
	c = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aw = n
		ax = a5
		ay = cH
		az = a4
		aA = au
		aB = cI
		aC = z
		aD = bM
		aE = at
		aF = 4
		goto i
	}
	s = hG
	goto ac
ad:
	bN = s
	et = au
	eu = z
	ev = au
	goto ae
af:
	ew = hI
	goto ag
ah:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(Z == 5) != 0 {
		goto bc
	}
	ex = bN
bd:
	ey = ex
	goto ai
bc:
	m.StepsLeft = c - 1
	hS = Fn7101(m, a5, u, k)
	a = m.M
	c = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		aw = n
		ax = a5
		ay = bN
		az = a4
		aA = et
		aB = cI
		aC = eu
		aD = bM
		aE = at
		aF = 5
		goto i
	}
	ex = hS
	goto bd
aj:
	W = 0
	bO = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if 867 < uint32(bO-102) {
		h = W
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if 867 < uint32(bP-102) {
		h = W
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if 867 < uint32(bQ-102) {
		h = W
		goto e
	}
	cM = 7
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(cM)%32)))+uint32(_consts[56]))))
	cN = 127
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bO&cN)+uint32(_consts[56]))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(cM)%32)))+uint32(_consts[56]))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bP&cN)+uint32(_consts[56]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ&cN)+uint32(_consts[56]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(cM)%32)))+uint32(_consts[56]))))
	ez = hV + (hW + (hX + (hY + (hZ + h0))))
	if 25 < uint32(ez) {
		h = W
		goto e
	}
	eA = ez + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(eA))%64)&106102737862656 == 0 {
		h = W
		goto e
	}
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(eA<<1)+uint32(_consts[57]))))
	bR = h1 * 28
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[58])))
	if bO != h2 {
		h = W
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[59])))
	if bP != h3 {
		h = W
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	if bQ != h4 {
		h = W
		goto e
	}
	h = bR + 18142108
e:
	if h == 0 {
		e = n
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if eB&4 != 0 {
		e = n
		goto a
	}
	if eB&3 == 0 {
		e = n
		goto a
	}
	cO = b + n*20
	ao = ey + bM
	*(*int32)(unsafe.Add(a, uint32(cO))) = ao
	eC = 4
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(cO+eC))) = eD
	h5 = *(*int32)(unsafe.Add(a, uint32(h+eC)))
	*(*int32)(unsafe.Add(a, uint32(cO+8))) = h5
	eE = n + eD
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h6&6 == 0 {
		goto be
	}
	cP = b + eE*20
	*(*int32)(unsafe.Add(a, uint32(cP))) = ao
	*(*int32)(unsafe.Add(a, uint32(cP+4))) = 1
	eF = 8
	h7 = *(*int32)(unsafe.Add(a, uint32(h+eF)))
	*(*int32)(unsafe.Add(a, uint32(cP+eF))) = h7
	eG = n + 2
	h8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h8&7) < 3 {
		goto bf
	}
	cQ = b + eG*20
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ao
	eH = 4
	*(*int32)(unsafe.Add(a, uint32(cQ+eH))) = 1
	h9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = h9
	eI = n + 3
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ia&eH == 0 {
		goto bg
	}
	cR = b + eI*20
	*(*int32)(unsafe.Add(a, uint32(cR))) = ao
	eJ = 4
	*(*int32)(unsafe.Add(a, uint32(cR+eJ))) = 1
	ib = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = ib
	eK = n + eJ
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ic&7) < 5 {
		goto bh
	}
	eL = 20
	cS = b + eK*eL
	*(*int32)(unsafe.Add(a, uint32(cS))) = ao
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = 1
	id = *(*int32)(unsafe.Add(a, uint32(h+eL)))
	*(*int32)(unsafe.Add(a, uint32(cS+8))) = id
	eM = n + 5
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	eN = 6
	if ie&eN != eN {
		goto bi
	}
	cT = b + eM*20
	*(*int32)(unsafe.Add(a, uint32(cT))) = ao
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = 1
	ig = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = ig
	eO = n + 6
	ih = *(*int32)(unsafe.Add(a, uint32(h)))
	eP = 7
	if ih&eP != eP {
		goto bj
	}
	cU = b + eO*20
	*(*int32)(unsafe.Add(a, uint32(cU))) = ao
	*(*int32)(unsafe.Add(a, uint32(cU+4))) = 1
	ii = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(cU+8))) = ii
	eQ = n + 7
	goto ak
be:
	e = eE
	goto a
bf:
	e = eG
	goto a
bg:
	e = eI
	goto a
bh:
	e = eK
	goto a
bi:
	e = eM
	goto a
bj:
	e = eO
	goto a
al:
	m.G0 = i - -64
	eR = aH
	eS = a8
	eT = a9
	eU = ba
	eV = bb
	eW = e
	goto m
x:
	m.StepsLeft = c
	return eX
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, nP, nQ, nR, nS, nT, W, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, cP, d int32
	var e, f, j, jg, jh, cQ, eC, cR, ji, bo, jj, bp, jk, bq, br, jl int32
	var jm, bs, bt, bu, bv, oh, oi, oj, ok, ol, om, on, h, oo, op, jn int32
	var jo, oq, gQ, jp, jq, jr, js, gR, eD, c, k, ca, g, i, or, eE int32
	var eF, os, jt, ot, ou, bw, bS, ov, eG, ow, cS, cT, ox, oy, eH, oz int32
	var oA, ju, oB, cU, oC, jv, jw, jx, oD, jy, bx, eI, bT, oE, gS, oF int32
	var oG, eJ, bb, be, oH, cV, jz, oI, jA, jB, eK, eL, oJ, oK, oL, gT int32
	var oM, gU, gV, gW, oN, gX, jC, oO, eM, cb, cW, oP, jD, oQ, oR, oS int32
	var gY, oT, gZ, oU, oV, oW, jE, cX, g0, g1, oX, jF, jG, jH, jI, oY int32
	var g2, jJ, jK, oZ, jL, jM, jN, jO, jP, jQ, jR, aG, jS, jT, jU, bf int32
	var cY, jV, cc, jW, R, cd, ce, cf, p, cg, o0, eN, o1, o2, jX, o3 int32
	var eO, o4, o5, jY, o6, g3, jZ, g4, o7, j0, g5, eP, ch, ci, P, n int32
	var o8, j1, j2, eQ, eR, o9, pa, pb, g6, j3, pc, cZ, pd, pe, pf, eS int32
	var pg, j4, c0, ph, j5, pi, j6, pj, j7, j8, j9, c1, eT, by, l, c2 int32
	var U, S, V, Q, pk, g7, pl, pm, eU, aP, aS, pn, c3, ka, po, kb int32
	var kc, g8, eV, pp, pq, pr, g9, ps, ha, eW, pt, hb, kd, pu, eX, cj int32
	var c4, pv, ke, pw, px, py, hc, pz, hd, pA, pB, pC, kf, c5, eY, eZ int32
	var pD, pE, kg, kh, ki, he, pF, pG, kj, kk, e0, hf, bU, bV, o, pH int32
	var pI, kl, c6, pJ, c7, e1, pK, pL, pM, ac, c8, pN, e2, pO, pP, hg int32
	var pQ, pR, e3, aQ, aR, pS, c9, km, pT, kn, ko, hh, e4, pU, pV, pW int32
	var hi, pX, hj, e5, pY, kp, kq, pZ, e6, ck, p0, kr, p1, p2, p3, hk int32
	var p4, hl, p5, p6, p7, ks, da, e7, p8, kt, e8, hm, p9, qa, qb, ku int32
	var kv, hn, qc, qd, e9, aT, aU, qe, db, kw, qf, kx, ky, ho, fa, qg int32
	var qh, qi, hp, qj, hq, fb, qk, kz, kA, ql, fc, cl, qm, kB, qn, qo int32
	var qp, hr, qq, hs, qr, qs, qt, kC, dc, fd, qu, kD, kE, kF, qv, qw int32
	var qx, kG, kH, kI, kJ, kK, cm, qy, fe, kL, kM, kN, kO, kP, kQ, ht int32
	var dd, cn, ad, ae, af, ag, qz, de, ff, qA, qB, qC, aN, fg, qD, df int32
	var qE, qF, qG, dg, qH, kR, hu, qI, qJ, fh, aH, ai, aI, qK, dh, kS int32
	var qL, kT, kU, hv, fi, qM, qN, qO, hw, qP, hx, fj, qQ, kV, kW, qR int32
	var fk, co, qS, kX, qT, qU, qV, hy, qW, hz, qX, qY, qZ, kY, cp, hA int32
	var q0, kZ, k0, fl, fm, q1, q2, q3, q4, q5, q6, q7, q8, fn, q9, ra int32
	var rb, rc, rd, re, rf, k1, rg, di, rh, fo, ri, rj, hB, rk, k2, rl int32
	var rm, rn, ro, rp, rq, k3, rr, rs, rt, ru, rv, rw, rx, hC, hD, ry int32
	var rz, rA, rB, hE, k4, k5, hF, k6, k7, rC, rD, k8, k9, fp, fq, cq int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, fr, rM, rN, rO, rP, rQ, rR, rS int32
	var la, rT, dj, rU, fs, rV, rW, hG, rX, lb, rY, rZ, r0, r1, r2, r3 int32
	var lc, r4, r5, r6, r7, r8, r9, sa, dk, sb, dl, sc, hH, sd, se, sf int32
	var sg, sh, hI, si, sj, sk, bg, ld, le, sl, sm, sn, so, sp, sq, sr int32
	var ft, ss, st, su, fu, cr, sv, lf, lg, lh, li, hJ, hK, sw, lj, sx int32
	var sy, hL, sz, cs, hM, bz, sA, sB, fv, sC, sD, lk, sE, fw, ll, lm int32
	var sF, sG, ln, sH, hN, sI, hO, sJ, sK, sL, lo, lp, sM, hP, hQ, hR int32
	var hS, sN, sO, sP, sQ, sR, sS, hT, sT, sU, sV, dm, sW, fx, sX, dn int32
	var lq, lr, hU, sY, ls, do, fy, fz, Y, fA, ct, bA, dp, aa, bh, ab int32
	var sZ, dq, hV, hW, fB, lt, lu, lv, lw, fC, lx, ly, lz, lA, dr, hX int32
	var lB, lC, lD, fD, lE, ds, s0, hY, hZ, h0, lF, cu, dt, du, dv, lG int32
	var lH, lI, lJ, lK, dw, fE, aX, dx, dy, aj, aJ, s1, lL, lM, dz, fF int32
	var fG, s2, s3, s4, aK, cv, lN, s5, s6, h1, s7, s8, fH, aV, aY, s9 int32
	var dA, lO, ta, lP, lQ, h2, fI, tb, tc, td, h3, te, h4, fJ, tf, lR int32
	var lS, tg, fK, cw, th, lT, ti, tj, tk, h5, tl, h6, tm, tn, to, lU int32
	var dB, fL, tp, lV, lW, lX, tq, h7, tr, lY, fM, dC, bW, ts, cx, tt int32
	var fN, tu, cy, bi, lZ, dD, fO, l5, l6, h8, tv, l7, l8, dE, h9, fP int32
	var tw, fQ, fR, ia, tx, l9, fS, ib, ma, mb, mc, md, me, mf, mg, bX int32
	var bY, bZ, b0, b1, b2, ic, id, b3, dF, bB, b4, bC, ty, tz, tA, dG int32
	var tB, mh, mi, tC, tD, dH, tE, ie, tF, tG, tH, tI, tJ, ig, tK, tL int32
	var tM, bj, mj, mk, tN, tO, tP, tQ, tR, tS, tT, fT, tU, tV, tW, fU int32
	var cz, tX, ml, mm, mn, mo, ih, ii, tY, mp, tZ, t0, ij, t1, cA, ik int32
	var bD, t2, t3, fV, t4, t5, mq, t6, fW, mr, ms, t7, t8, mt, t9, il int32
	var ua, im, ub, uc, ud, mu, mv, ue, in, io, ip, iq, uf, ug, uh, ui int32
	var uj, uk, ir, ul, um, un, dI, uo, fX, up, mw, uq, fY, ur, us, ut int32
	var uu, uv, uw, ux, uy, fZ, uz, uA, uB, uC, uD, uE, uF, mx, uG, dJ int32
	var uH, f0, uI, uJ, is, uK, my, uL, uM, uN, uO, uP, uQ, mz, uR, uS int32
	var uT, uU, uV, uW, uX, mA, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, cB, uY, mB, mC, bE, bF, dW, cC, b5, bG, bH, b6, bI, bJ int32
	var bK, bL, bM, uZ, f1, u0, cD, u1, mD, mE, dX, mF, u2, mG, it, f2 int32
	var u3, u4, dY, iu, dZ, f3, u5, iv, mH, iw, ix, iy, iz, u6, T, cE int32
	var aZ, mI, a0, a1, a2, a3, bN, a4, a5, a6, a7, a8, a9, u7, iA, u8 int32
	var u9, va, cF, f4, aW, bc, vb, mJ, mK, iB, mL, mM, f5, f6, vc, vd int32
	var ve, iC, vf, cG, iD, iE, vg, iF, mN, vh, cH, d0, f7, vi, mO, vj int32
	var vk, vl, iG, vm, iH, vn, vo, vp, mP, iI, iJ, d1, vq, vr, mQ, mR int32
	var mS, mT, ba, vs, mU, vt, vu, mV, mW, mX, vv, mY, bd, d2, bk, bl int32
	var vw, mZ, m0, vx, vy, m1, m2, m3, m4, m5, f8, f9, iK, vz, vA, vB int32
	var d3, vC, m6, vD, cI, d4, vE, iL, vF, vG, vH, vI, vJ, iM, vK, vL int32
	var vM, bm, m7, m8, vN, vO, vP, vQ, vR, vS, vT, ga, vU, vV, vW, gb int32
	var cJ, vX, m9, na, nb, nc, iN, iO, vY, nd, vZ, v0, iP, v1, cK, iQ int32
	var bO, v2, v3, gc, v4, v5, ne, v6, gd, nf, ng, v7, v8, nh, v9, iR int32
	var wa, iS, wb, wc, wd, ni, nj, we, iT, iU, iV, iW, wf, wg, wh, wi int32
	var wj, wk, iX, wl, wm, wn, d5, wo, d6, wp, wq, wr, ws, wt, wu, wv int32
	var ww, ge, wx, wy, wz, wA, wB, wC, wD, nk, wE, d7, wF, gf, wG, wH int32
	var iY, wI, nl, wJ, wK, wL, wM, wN, wO, nm, wP, wQ, wR, wS, wT, wU int32
	var wV, d8, nn, wW, wX, wY, no, np, nq, b7, cL, b8, wZ, w0, nr, ns int32
	var nt, gg, d9, w1, w2, w3, ea, w4, w5, w6, gh, w7, iZ, w8, w9, xa int32
	var xb, xc, i0, xd, xe, xf, bn, nu, nv, xg, xh, xi, xj, xk, xl, xm int32
	var gi, xn, xo, xp, gj, cM, xq, nw, nx, ny, nz, i1, i2, xr, nA, xs int32
	var xt, i3, xu, cN, i4, bP, xv, xw, gk, xx, xy, nB, xz, gl, nC, nD int32
	var xA, xB, nE, xC, i5, xD, i6, xE, xF, xG, nF, nG, xH, i7, i8, i9 int32
	var ja, xI, xJ, xK, xL, xM, xN, jb, xO, xP, xQ, eb, xR, ec, xS, gm int32
	var xT, xU, gn, xV, xW, xX, xY, xZ, x0, x1, x2, gp, x3, x4, x5, x6 int32
	var x7, x8, x9, nH, ya, ed, yb, gq, yc, yd, jc, ye, nI, yf, yg, yh int32
	var yi, yj, yk, nJ, yl, ym, yn, yo, yp, yq, yr, gr, ys, yt, jd, nK int32
	var yu, yv, je, gs, gt, gu, gv, gw, gx, gy, gz, gA, cO, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, yw, nL, nM, aO, ak, al int32
	var aL, am, an, ao, ap, aq, ar, ah, as, at, aM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, yx, ee, yy, ef, nN, yz, nO, gO, yA, yB, eg int32
	var eh, ei, ej, ek, bQ, el, em, en, eo, ep, bR, eq, er, es, b9, et int32
	var eu, ev, ew, ex, ey, ez, eA, yC, eB, yD, gP, yE, yF, jf, yG, yH int32
	var aE, aF, yI, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, yJ, yK, yL, yM, yN int32
	var yO, X, yP, yQ, yR int32
	_ = s0
	Z = 0
	nP = m.G1
	if nP == 2 {
		goto W
	}
	cP = l0
	d = l1
	e = l2
	f = l3
	j = l4
	jg = Z
	jh = Z
	cQ = Z
	eC = Z
	cR = Z
	ji = Z
	bo = Z
	jj = Z
	bp = Z
	jk = Z
	bq = Z
	br = Z
	jl = Z
	jm = Z
	bs = Z
	bt = Z
	bu = Z
	bv = Z
X:
	oh = m.G1
	if oh == 2 {
		goto Y
	}
	h = Z
Z:
	oo = m.G1
	if oo == 0 {
		goto aa
	}
	gR = jg
	eD = jh
	c = ji
	k = jj
	ca = jk
	g = jl
	i = jm
ab:
	or = m.G1
	if or == 0 {
		goto ac
	}
	eE = cP
	eF = gR
ad:
	os = m.G1
	jt = 0
	if base.B2i32(os == jt)|base.B2i32(h == jt) != 0 {
		goto ae
	}
af:
	ou = m.G1
	if ou == 0 {
		aE = eF
		aF = c
		goto b
	}
	bw = eE
	bS = eF
ag:
	ov = m.G1
	if ov != 0 {
		goto ah
	}
	eG = base.B2i32(k == 0)
ai:
	ow = m.G1
	if ow == 0 {
		goto aj
	}
	cS = eG
	cT = eC
ak:
	ox = m.G1
	if ox == 0 {
		goto al
	}
	eH = cS
am:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(h == 1) != 0 {
		goto an
	}
	cU = bS
ao:
	oC = m.G1
	if oC == 0 {
		goto ap
	}
	jw = cU
	jx = eH
aq:
	oD = m.G1
	if oD != 0 {
		goto ar
	}
	jy = 1
as:
	bx = jw
	eI = jx
	bT = jy
r:
	oE = m.G1
	if oE == 0 {
		goto at
	}
	eJ = eI
	bb = cQ
	be = cR
au:
	oH = m.G1
	if oH == 0 {
		goto av
	}
	eK = eJ
	eL = ca
aw:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
	gT = bx
ay:
	oM = m.G1
	if oM == 0 {
		cX = gT
		g0 = eK
		g1 = eL
		goto x
	}
	gU = gT
	gV = eK
	gW = eL
y:
	oN = m.G1
	if oN == 0 {
		goto az
	}
	eM = gU
	cb = gV
	cW = gW
aA:
	oP = m.G1
	if cb != 0 {
		goto aB
	}
	jD = 1
aC:
	if jD != 0 {
		goto aD
	}
	gZ = eM
aE:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 4) != 0 {
		goto aF
	}
	jE = gZ
aG:
	cX = jE
	g0 = cb
	g1 = cW
x:
	oX = m.G1
	if cX != 0 {
		goto aH
	}
	jF = 1
aI:
	if jF == 0 {
		aE = cX
		aF = c
		goto b
	}
	jG = cX
	jH = g0
	jI = g1
aJ:
	oY = m.G1
	if oY == 0 {
		goto aK
	}
	jN = jG
	jO = jH
	jP = be
	jQ = jI
	jR = bu
aL:
	aG = bw
	jS = jN
	jT = jO
	jU = bb
	bf = bT
	cY = jP
	jV = bo
	cc = bp
	jW = jQ
	R = bq
	cd = br
	ce = bs
	cf = bt
	p = jR
	cg = bv
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = m.G1
	if o0 == 0 {
		goto aN
	}
	g5 = jS
	eP = jT
	ch = jU
	ci = cY
	P = jV
	n = jW
aO:
	o8 = m.G1
	if o8 == 0 {
		goto aP
	}
	eQ = g5
	eR = eP
aQ:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
aS:
	pb = m.G1
	if pb == 0 {
		eg = aG
		eh = d
		ei = e
		ej = f
		ek = j
		bQ = eQ
		el = eR
		em = ch
		en = bf
		eo = h
		ep = ci
		bR = c
		eq = P
		er = k
		es = cc
		b9 = n
		et = R
		eu = cd
		ev = g
		ew = i
		ex = ce
		ey = cf
		ez = p
		eA = cg
		goto i
	}
	g6 = eQ
	j3 = eR
aT:
	pc = m.G1
	if pc != 0 {
		goto aU
	}
	cZ = c + 92
aV:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(h == 6) != 0 {
		goto aW
	}
	eS = g6
aX:
	pg = m.G1
	if pg == 0 {
		goto aY
	}
	c1 = eS
	eT = cZ
	by = ch
	l = ci
	c2 = cc
	U = cd
	S = ce
	V = cf
	Q = cg
aZ:
	pk = m.G1
	if pk == 0 {
		goto a0
	}
	eU = eT
	aP = bf
	aS = c2
a1:
	pn = m.G1
	if pn == 0 {
		goto a2
	}
	g8 = c1
	eV = eU
a3:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(h == 7) != 0 {
		goto a4
	}
	g9 = g8
a5:
	ps = m.G1
	if ps == 0 {
		c5 = g9
		eY = eV
		eZ = by
		goto z
	}
	ha = g9
	eW = eV
A:
	pt = m.G1
	if pt == 0 {
		goto a6
	}
	eX = ha
	cj = eW
	c4 = by
a7:
	pv = m.G1
	if cj != 0 {
		goto a8
	}
	ke = 1
a9:
	if ke != 0 {
		goto ba
	}
	hd = eX
bb:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(h == 9) != 0 {
		goto bc
	}
	kf = hd
bd:
	c5 = kf
	eY = cj
	eZ = c4
z:
	pD = m.G1
	if pD == 0 {
		goto be
	}
	kg = eZ
bf:
	kh = c5
	ki = eY
	he = kg
bg:
	pF = m.G1
	if pF == 0 {
		goto bh
	}
	e0 = kh
	hf = ki
	bU = he
	bV = aP
	o = aS
B:
	pH = m.G1
	if pH == 0 {
		goto bi
	}
	c6 = hf
bj:
	pJ = m.G1
	if pJ == 0 {
		goto bk
	}
	c7 = aG
	e1 = e0
bl:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(h == 10) != 0 {
		goto bm
	}
bn:
	pM = m.G1
	if pM == 0 {
		aO = c7
		ak = d
		al = e
		aL = f
		am = j
		an = e1
		ao = c6
		ap = bU
		aq = bV
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	ac = c7
	c8 = e1
bo:
	pN = m.G1
	if pN != 0 {
		goto bp
	}
	e2 = base.B2i32(S == 0)
bq:
	pO = m.G1
	if pO == 0 {
		goto br
	}
	e3 = e2
	aQ = bU
	aR = bV
bs:
	pS = m.G1
	if pS == 0 {
		goto bt
	}
	hh = c8
	e4 = e3
bu:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(h == 11) != 0 {
		goto bv
	}
	hi = hh
bw:
	pX = m.G1
	if pX == 0 {
		da = hi
		e7 = e4
		goto C
	}
	hj = hi
	e5 = e4
D:
	pY = m.G1
	if pY == 0 {
		goto bx
	}
	e6 = hj
	ck = e5
by:
	p0 = m.G1
	if ck != 0 {
		goto bz
	}
	kr = 1
bA:
	if kr != 0 {
		goto bB
	}
	hl = e6
bC:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(h == 13) != 0 {
		goto bD
	}
	ks = hl
bE:
	da = ks
	e7 = ck
C:
	p8 = m.G1
	if da != 0 {
		goto bF
	}
	kt = 1
bG:
	if kt == 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = da
		ao = e7
		ap = aQ
		aq = aR
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	e8 = da
	hm = e7
bH:
	p9 = m.G1
	if p9 == 0 {
		goto bI
	}
	e9 = hm
	aT = aQ
	aU = aR
bJ:
	qe = m.G1
	if qe == 0 {
		goto bK
	}
	ho = e8
	fa = e9
bL:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 14) != 0 {
		goto bM
	}
	hp = ho
bN:
	qj = m.G1
	if qj == 0 {
		dc = hp
		fd = fa
		goto E
	}
	hq = hp
	fb = fa
F:
	qk = m.G1
	if qk == 0 {
		goto bO
	}
	fc = hq
	cl = fb
bP:
	qm = m.G1
	if cl != 0 {
		goto bQ
	}
	kB = 1
bR:
	if kB != 0 {
		goto bS
	}
	hs = fc
bT:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(h == 16) != 0 {
		goto bU
	}
	kC = hs
bV:
	dc = kC
	fd = cl
E:
	qu = m.G1
	if dc != 0 {
		goto bW
	}
	kD = 1
bX:
	if kD == 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = dc
		ao = fd
		ap = aT
		aq = aU
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kE = dc
	kF = fd
bY:
	qv = m.G1
	if qv == 0 {
		goto bZ
	}
	kI = kE
	kJ = kF
	kK = aT
	cm = aU
b0:
	qy = m.G1
	if qy == 0 {
		goto b1
	}
	ht = kI
	dd = kJ
	cn = kK
	ad = R
	ae = U
	af = S
	ag = V
b2:
	qz = m.G1
	if qz == 0 {
		goto b3
	}
	de = ac
	ff = ht
b4:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(h == 17) != 0 {
		goto b5
	}
b6:
	qC = m.G1
	if qC == 0 {
		aO = de
		ak = d
		al = e
		aL = f
		am = j
		an = ff
		ao = dd
		ap = cn
		aq = cm
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	aN = de
	fg = ff
b7:
	qD = m.G1
	if qD != 0 {
		goto b8
	}
	df = c + 88
b9:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(h == 18) != 0 {
		goto ca
	}
	dg = fg
cb:
	qH = m.G1
	if qH == 0 {
		goto cc
	}
	fh = df
	aH = cn
	ai = cm
	aI = P
cd:
	qK = m.G1
	if qK == 0 {
		goto ce
	}
	hv = dg
	fi = fh
cf:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(h == 19) != 0 {
		goto cg
	}
	hw = hv
ch:
	qP = m.G1
	if qP == 0 {
		cp = hw
		hA = fi
		goto G
	}
	hx = hw
	fj = fi
H:
	qQ = m.G1
	if qQ == 0 {
		goto ci
	}
	fk = hx
	co = fj
cj:
	qS = m.G1
	if co != 0 {
		goto ck
	}
	kX = 1
cl:
	if kX != 0 {
		goto cm
	}
	hz = fk
cn:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 21) != 0 {
		goto co
	}
	kY = hz
cp:
	cp = kY
	hA = co
G:
	q0 = m.G1
	if q0 == 0 {
		goto cq
	}
	k0 = hA
cr:
	fl = cp
	fm = k0
cs:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(h == 22) != 0 {
		goto ct
	}
cu:
	rx = m.G1
	if rx == 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = fl
		ao = fm
		ap = aH
		aq = ai
		ar = h
		ah = l
		as = c
		at = aI
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	hC = fl
	hD = fm
I:
	ry = m.G1
	if ry == 0 {
		goto cv
	}
	fp = hC
	fq = hD
	cq = Q
cw:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(h == 23) != 0 {
		goto cx
	}
cy:
	sa = m.G1
	if sa == 0 {
		goto cz
	}
	dl = fq
cA:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(h == 24) != 0 {
		goto cB
	}
	fx = fp
cC:
	sX = m.G1
	if sX == 0 {
		goto cD
	}
	lq = fx
cE:
	lr = lq
	hU = dl
cF:
	sY = m.G1
	if sY == 0 {
		goto cG
	}
	do = aN
	fy = lr
	fz = hU
	Y = aH
	fA = ai
	ct = aI
	bA = ad
	dp = ae
	aa = af
	bh = ag
	ab = cq
J:
	sZ = m.G1
	if sZ == 0 {
		goto cH
	}
	dw = fy
	fE = fz
	aX = fA
	dx = ct
	dy = bA
	aj = dp
	aJ = bh
cI:
	s1 = m.G1
	if s1 == 0 {
		goto cJ
	}
	dz = do
	fF = dw
	fG = fE
cK:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(h == 25) != 0 {
		goto cL
	}
cM:
	s4 = m.G1
	if s4 == 0 {
		je = dz
		gs = d
		gt = e
		gu = f
		gv = j
		gw = fF
		gx = fG
		gy = Y
		gz = aX
		gA = h
		cO = l
		gB = c
		gC = dx
		gD = k
		gE = o
		gF = n
		gG = dy
		gH = aj
		gI = g
		gJ = i
		gK = aa
		gL = aJ
		gM = p
		gN = ab
		goto K
	}
	aK = dz
	cv = fF
	lN = fG
cN:
	s5 = m.G1
	if s5 == 0 {
		goto cO
	}
	fH = lN
	aV = dx
	aY = dy
cP:
	s9 = m.G1
	if s9 == 0 {
		goto cQ
	}
	h2 = cv
	fI = fH
cR:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(h == 26) != 0 {
		goto cS
	}
	h3 = h2
cT:
	te = m.G1
	if te == 0 {
		dB = h3
		fL = fI
		goto L
	}
	h4 = h3
	fJ = fI
M:
	tf = m.G1
	if tf == 0 {
		goto cU
	}
	fK = h4
	cw = fJ
cV:
	th = m.G1
	if cw != 0 {
		goto cW
	}
	lT = 1
cX:
	if lT != 0 {
		goto cY
	}
	h6 = fK
cZ:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(h == 28) != 0 {
		goto c0
	}
	lU = h6
c1:
	dB = lU
	fL = cw
L:
	tp = m.G1
	if dB != 0 {
		goto c2
	}
	lV = 1
c3:
	if lV == 0 {
		aO = aK
		ak = d
		al = e
		aL = f
		am = j
		an = dB
		ao = fL
		ap = Y
		aq = aX
		ar = h
		ah = l
		as = c
		at = aV
		aM = k
		au = o
		av = n
		aw = aY
		ax = aj
		ay = g
		az = i
		aA = aa
		aB = aJ
		aC = p
		aD = ab
		goto c
	}
	lW = dB
	lX = fL
c4:
	tq = m.G1
	if tq == 0 {
		goto c5
	}
	ic = lW
	id = lX
	b3 = Y
	dF = aX
	bB = aV
	b4 = o
	bC = aY
c6:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(h == 29) != 0 {
		goto c7
	}
	dG = ic
c8:
	tB = m.G1
	if tB == 0 {
		goto c9
	}
	dH = id
da:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(h == 30) != 0 {
		goto db
	}
	fX = dG
dc:
	up = m.G1
	if up == 0 {
		goto dd
	}
	fY = dH
de:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(h == 31) != 0 {
		goto df
	}
dg:
	uX = m.G1
	if uX != 0 {
		goto dh
	}
	mA = d
di:
	dK = aK
	dL = fX
	dM = fY
	dN = dF
	dO = l
	dP = bB
	dQ = b4
	dR = bC
	dS = aj
	dT = aa
	dU = aJ
	dV = ab
	cB = mA
j:
	uY = m.G1
	if uY == 0 {
		goto dj
	}
	mC = dN
dk:
	bE = dK
	bF = dL
	dW = dM
	cC = cB
	b5 = mC
	bG = dO
	bH = dP
	b6 = dQ
	bI = dR
	bJ = dS
	bK = dT
	bL = dU
	bM = dV
k:
	uZ = m.G1
	if uZ != 0 {
		goto dl
	}
	f1 = base.B2i32(n == 0)
dm:
	u0 = m.G1
	if u0 == 0 {
		goto dn
	}
	it = f1
	f2 = cC
do:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(h == 32) != 0 {
		goto dp
	}
dq:
	dY = it
	iu = f2
	dZ = b6
	f3 = n
N:
	u5 = m.G1
	if u5 == 0 {
		goto dr
	}
	ix = iu
	iy = b5
	iz = p
ds:
	u6 = m.G1
	if u6 == 0 {
		goto dt
	}
	T = bE
	cE = bF
	aZ = dY
	mI = ix
	a0 = iy
	a1 = bG
	a2 = bH
	a3 = dZ
	bN = f3
	a4 = bI
	a5 = bJ
	a6 = bK
	a7 = bL
	a8 = iz
	a9 = bM
du:
	u7 = m.G1
	if u7 == 0 {
		goto dv
	}
	cF = f
	f4 = j
	aW = mI
	bc = k
dw:
	vb = m.G1
	if vb == 0 {
		goto dx
	}
	f5 = cF
	f6 = f4
dy:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(h == 33) != 0 {
		goto dz
	}
	iC = cE
dA:
	vf = m.G1
	if vf == 0 {
		iI = f5
		iJ = f6
		d1 = iC
		goto O
	}
	cG = f5
	iD = f6
	iE = iC
P:
	vg = m.G1
	if vg == 0 {
		goto dB
	}
	cH = cG
	d0 = iD
	f7 = iE
dC:
	vi = m.G1
	if cH != 0 {
		goto dD
	}
	mO = 1
dE:
	if mO != 0 {
		goto dF
	}
	iH = f7
dG:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(h == 35) != 0 {
		goto dH
	}
	mP = iH
dI:
	iI = cH
	iJ = d0
	d1 = mP
O:
	vq = m.G1
	if vq == 0 {
		goto dJ
	}
	mQ = i
dK:
	mR = iI
	mS = iJ
	mT = d1
	ba = mQ
dL:
	vs = m.G1
	if vs == 0 {
		goto dM
	}
	bd = mR
	d2 = mS
	bk = mT
	bl = g
dN:
	vw = m.G1
	if vw == 0 {
		goto dO
	}
	f9 = d2
	iK = bc
dP:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(h == 36) != 0 {
		goto dQ
	}
	d3 = bk
dR:
	vC = m.G1
	if vC == 0 {
		goto dS
	}
	cI = f9
	d4 = iK
dT:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(h == 37) != 0 {
		goto dU
	}
	d6 = d3
dV:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(h == 38) != 0 {
		goto dW
	}
dX:
	wV = m.G1
	if wV == 0 {
		goto dY
	}
	np = d6
	nq = d4
dZ:
	b7 = cI
	cL = np
	b8 = nq
s:
	wZ = m.G1
	if wZ == 0 {
		goto d0
	}
	gg = cL
	d9 = bN
d1:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(h == 39) != 0 {
		goto d2
	}
	ea = gg
d3:
	w4 = m.G1
	if w4 == 0 {
		goto d4
	}
	gh = e
d5:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(h == 40) != 0 {
		goto d6
	}
	ec = ea
d7:
	xS = m.G1
	if xS != 0 {
		goto d8
	}
	gm = base.B2i32(ec == 0)
d9:
	xT = m.G1
	if xT == 0 {
		goto ea
	}
	gn = T
eb:
	xV = m.G1
	if base.B2i32(xV == 0)|base.B2i32(h == 41) != 0 {
		goto ec
	}
ed:
	yr = m.G1
	if yr == 0 {
		goto ee
	}
	gr = gn
ef:
	ys = m.G1
	if ys == 0 {
		goto eg
	}
	je = gr
	gs = d
	gt = gm
	gu = bd
	gv = b7
	gw = ec
	gx = aZ
	gy = aW
	gz = a0
	gA = h
	cO = a1
	gB = c
	gC = a2
	gD = b8
	gE = a3
	gF = d9
	gG = a4
	gH = a5
	gI = bl
	gJ = ba
	gK = a6
	gL = a7
	gM = a8
	gN = a9
K:
	yw = m.G1
	if yw == 0 {
		goto eh
	}
	nM = je
ei:
	aO = nM
	ak = gs
	al = gt
	aL = gu
	am = gv
	an = gw
	ao = gx
	ap = gy
	aq = gz
	ar = gA
	ah = cO
	as = gB
	at = gC
	aM = gD
	au = gE
	av = gF
	aw = gG
	ax = gH
	ay = gI
	az = gJ
	aA = gK
	aB = gL
	aC = gM
	aD = gN
c:
	yx = m.G1
	if yx == 0 {
		goto ej
	}
	gO = aO
ek:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(ar == 42) != 0 {
		goto el
	}
em:
	eg = gO
	eh = ak
	ei = al
	ej = aL
	ek = am
	bQ = an
	el = ao
	em = ap
	en = aq
	eo = ar
	ep = ah
	bR = as
	eq = at
	er = aM
	es = au
	b9 = av
	et = aw
	eu = ax
	ev = ay
	ew = az
	ex = aA
	ey = aB
	ez = aC
	eA = aD
i:
	yC = m.G1
	if yC == 0 {
		goto en
	}
	jf = eg
eo:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(eo == 43) != 0 {
		goto ep
	}
eq:
	aE = bQ
	aF = bR
b:
	yI = m.G1
	if yI == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 92
	nT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(W)))
	nV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(W)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	n1 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	n2 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	n3 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+44))
	n5 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	n6 = *(*int32)(unsafe.Add(a, uint32(W)+52))
	n7 = *(*int32)(unsafe.Add(a, uint32(W)+56))
	n8 = *(*int32)(unsafe.Add(a, uint32(W)+60))
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+64))
	oa = *(*int32)(unsafe.Add(a, uint32(W)+68))
	ob = *(*int32)(unsafe.Add(a, uint32(W)+72))
	oc = *(*int32)(unsafe.Add(a, uint32(W)+76))
	od = *(*int32)(unsafe.Add(a, uint32(W)+80))
	oe = *(*int32)(unsafe.Add(a, uint32(W)+84))
	of = *(*int32)(unsafe.Add(a, uint32(W)+88))
	og = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cP = nU
	d = og
	e = nV
	f = nW
	j = nX
	jg = nY
	jh = nZ
	cQ = n0
	eC = n1
	cR = n2
	ji = n3
	bo = n4
	jj = n5
	bp = n6
	jk = n7
	bq = n8
	br = n9
	jl = oa
	jm = ob
	bs = oc
	bt = od
	bu = oe
	bv = of
	goto X
a:
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = O
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 4
	yO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = N
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 92
	m.StepsLeft = b
	return 0
Y:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	h = on
	goto Z
aa:
	op = m.G0
	jn = op - 96
	m.G0 = jn
	jo = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(jo)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+36))
	jp = 16711935
	jq = base.I32_rotr(gQ&jp, int32(8))
	jr = jq | base.I32_rotr(gQ, int32(24))&jp
	js = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	gR = gQ
	eD = base.B2i32(uint32(jr) < uint32(js))
	c = jn
	k = jr
	ca = jq
	g = jo
	i = js
	goto ab
ac:
	if eD != 0 {
		bw = cP
		bS = gR
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 80709
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16838025
	eE = c - -64
	eF = 11
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1657(m, 11, 16912874, eE)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		q = eE
		r = d
		s = e
		t = f
		u = j
		v = eF
		w = eD
		x = cQ
		y = eC
		z = cR
		A = c
		B = bo
		C = k
		D = bp
		E = ca
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 0
		goto a
	}
	goto af
ah:
	eG = eD
	goto ai
aj:
	if eG != 0 {
		T = bw
		cE = bS
		aZ = eG
		mI = cQ
		a0 = eC
		a1 = cR
		a2 = bo
		a3 = bp
		bN = ca
		a4 = bq
		a5 = br
		a6 = bs
		a7 = bt
		a8 = bu
		a9 = bv
		goto du
	}
	cS = j - 1
	cT = 0
	goto ak
al:
	switch cS {
	case 0:
	case 1:
		jw = bS
		jx = cS
		goto aq
	default:
		bx = bS
		eI = cS
		bT = cT
		goto r
	}
	oy = base.B2i32(uint32(i) < uint32(f))
	if uint32(i) < uint32(f) {
		bx = bS
		eI = oy
		bT = cT
		goto r
	}
	eH = c + 92
	goto am
an:
	m.StepsLeft = b - 1
	oA = Fn2005(m, bw, f, eH, 0)
	a = m.M
	b = m.StepsLeft
	ju = 1
	oB = m.G1
	if oB == ju {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = bS
		w = eH
		x = cQ
		y = cT
		z = cR
		A = c
		B = bo
		C = k
		D = bp
		E = ca
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = ju
		goto a
	}
	cU = oA
	goto ao
ap:
	if cU != 0 {
		aE = cU
		aF = c
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	bx = cU
	eI = jv
	bT = base.B2i32(jv == 2)
	goto r
ar:
	jy = cT
	goto as
at:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+28)))
	eJ = base.B2i32(oG&4 == 0)
	bb = oF
	be = gS
	goto au
av:
	if eJ != 0 {
		gU = bx
		gV = eJ
		gW = ca
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(be)+24))
	oI = base.B2i32(uint32(cV) < uint32(jz))
	if uint32(cV) < uint32(jz) {
		gU = bx
		gV = oI
		gW = cV
		goto y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bb)+104))
	jB = base.B2i32(jA == 0)
	if jA == 0 {
		jG = bx
		jH = jB
		jI = cV
		goto aJ
	}
	eK = jB
	eL = cV
	goto aw
ax:
	m.StepsLeft = b - 1
	oK = Fn1752(m, be)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = bx
		w = eK
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = eL
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 2
		goto a
	}
	gT = oK
	goto ay
az:
	gX = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if gX != 0 {
		aE = gX
		aF = c
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bb)+156))
	oO = *(*int32)(unsafe.Add(a, uint32(bb)+168))
	eM = gX
	cb = base.B2i32(uint32(jC) <= uint32(oO))
	cW = jC
	goto aA
aB:
	jD = oP
	goto aC
aD:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(h == 3) != 0 {
		goto es
	}
	gY = eM
et:
	oT = m.G1
	if oT == 0 {
		cX = gY
		g0 = cb
		g1 = cW
		goto x
	}
	gZ = gY
	goto aE
es:
	m.StepsLeft = b - 1
	oR = Fn1753(m, be)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = eM
		w = cb
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = cW
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 3
		goto a
	}
	gY = oR
	goto et
aF:
	m.StepsLeft = b - 1
	oV = Fn1754(m, be)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = gZ
		w = cb
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = cW
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 4
		goto a
	}
	jE = oV
	goto aG
aH:
	jF = oX
	goto aI
aK:
	g2 = k - 1
	jJ = 16711935
	jK = base.I32_rotr(g2&jJ, int32(8))
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	jL = jK | base.I32_rotr(g2, int32(24))&jJ
	*(*int32)(unsafe.Add(a, uint32(oZ)+36)) = jL
	jM = 0
	jN = g2
	jO = jL
	jP = jM
	jQ = jK
	jR = jM
	goto aL
aN:
	if cY != 0 {
		goto eu
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+56))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+33)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+32)))
	jY = o4<<16 | o5<<24
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+34)))
	g3 = jY | o6<<8
	jZ = jY
	g4 = eO + 35
ev:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	j0 = o7 | g3
	g5 = g4
	eP = base.B2i32(uint32(i) < uint32(j0))
	ch = g3
	ci = jZ
	P = j0
	n = cY
	goto aO
eu:
	eN = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+1)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	jX = o1<<16 | o2<<24
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+2)))
	g3 = jX | o3<<8
	jZ = jX
	g4 = eN + 3
	goto ev
aP:
	if eP == 0 {
		goto ew
	}
	j2 = eP
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 80765
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838025
	eQ = 11
	eR = j2
	goto aQ
ew:
	j1 = base.B2i32(uint32(p) <= uint32(k))
	if uint32(p) <= uint32(k) {
		g6 = g5
		j3 = j1
		goto aT
	}
	j2 = j1
	goto ex
aR:
	m.StepsLeft = b - 1
	Fn1657(m, 11, 16912874, c)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = eQ
		w = eR
		x = ch
		y = bf
		z = ci
		A = c
		B = P
		C = k
		D = cc
		E = n
		F = R
		G = cd
		H = g
		I = i
		J = ce
		K = cf
		L = p
		N = cg
		O = 5
		goto a
	}
	goto aS
aU:
	cZ = j3
	goto aV
aW:
	m.StepsLeft = b - 1
	pe = Fn2012(m, aG, P, cZ, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = g6
		w = cZ
		x = ch
		y = bf
		z = ci
		A = c
		B = P
		C = k
		D = cc
		E = n
		F = R
		G = cd
		H = g
		I = i
		J = ce
		K = cf
		L = p
		N = cg
		O = 6
		goto a
	}
	eS = pe
	goto aX
aY:
	if eS != 0 {
		eg = aG
		eh = d
		ei = e
		ej = f
		ek = j
		bQ = eS
		el = cZ
		em = ch
		en = bf
		eo = h
		ep = ci
		bR = c
		eq = P
		er = k
		es = cc
		b9 = n
		et = R
		eu = cd
		ev = g
		ew = i
		ex = ce
		ey = cf
		ez = p
		eA = cg
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	j5 = ph << 16
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+4)))
	j6 = pi << 24
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	j7 = pj << 8
	j8 = j5 | j6 | j7
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+7)))
	c1 = j5
	eT = j8
	by = c0
	l = j4
	c2 = j8 | j9
	U = j6
	S = bf & 255
	V = j7
	Q = j9
	goto aZ
a0:
	if S != 0 {
		e0 = c1
		hf = eT
		bU = by
		bV = bf
		o = c2
		goto B
	}
	if c2 != 0 {
		e0 = c1
		hf = eT
		bU = by
		bV = bf
		o = c2
		goto B
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+28)))
	eU = base.B2i32(pm&4 == 0)
	aP = pl
	aS = g7
	goto a1
a2:
	if eU != 0 {
		ha = c1
		eW = eU
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	ka = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	po = base.B2i32(uint32(c3) < uint32(ka))
	if uint32(c3) < uint32(ka) {
		ha = c3
		eW = po
		goto A
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aP)+104))
	kc = base.B2i32(kb == 0)
	if kb == 0 {
		kh = c3
		ki = kc
		he = by
		goto bg
	}
	g8 = c3
	eV = kc
	goto a3
a4:
	m.StepsLeft = b - 1
	pq = Fn1752(m, aS)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = g8
		w = eV
		x = by
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 7
		goto a
	}
	g9 = pq
	goto a5
a6:
	hb = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	if hb != 0 {
		aO = aG
		ak = d
		al = e
		aL = f
		am = j
		an = hb
		ao = eW
		ap = by
		aq = aP
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = aS
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aP)+156))
	pu = *(*int32)(unsafe.Add(a, uint32(aP)+168))
	eX = hb
	cj = base.B2i32(uint32(kd) <= uint32(pu))
	c4 = kd
	goto a7
a8:
	ke = pv
	goto a9
ba:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(h == 8) != 0 {
		goto ey
	}
	hc = eX
ez:
	pz = m.G1
	if pz == 0 {
		c5 = hc
		eY = cj
		eZ = c4
		goto z
	}
	hd = hc
	goto bb
ey:
	m.StepsLeft = b - 1
	px = Fn1753(m, aS)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = eX
		w = cj
		x = c4
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 8
		goto a
	}
	hc = px
	goto ez
bc:
	m.StepsLeft = b - 1
	pB = Fn1754(m, aS)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = hd
		w = cj
		x = c4
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 9
		goto a
	}
	kf = pB
	goto bd
be:
	if c5 != 0 {
		aO = aG
		ak = d
		al = e
		aL = f
		am = j
		an = c5
		ao = eY
		ap = eZ
		aq = aP
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = aS
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kg = pE
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	pG = *(*int32)(unsafe.Add(a, uint32(g)+56))
	kj = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(pG)+32)) = kj
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	kk = 0
	dK = aG
	dL = kk
	dM = kj
	dN = aP
	dO = kk
	dP = P
	dQ = aS
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
bi:
	pI = *(*int32)(unsafe.Add(a, uint32(aG)+40))
	kl = 2
	c6 = base.B2i32(uint32(o) <= uint32(int32(uint32(pI)>>(uint(kl)%32))-kl))
	goto bj
bk:
	if c6 != 0 {
		ac = aG
		c8 = e0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 80794
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838025
	c7 = c + 16
	e1 = 11
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1657(m, 11, 16912874, c7)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		q = c7
		r = d
		s = e
		t = f
		u = j
		v = e1
		w = c6
		x = bU
		y = bV
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 10
		goto a
	}
	goto bn
bp:
	e2 = c6
	goto bq
br:
	if e2 != 0 {
		do = ac
		fy = c8
		fz = e2
		Y = bU
		fA = bV
		ct = P
		bA = R
		dp = U
		aa = S
		bh = V
		ab = Q
		goto J
	}
	if f != P {
		goto eA
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	hg = *(*int32)(unsafe.Add(a, uint32(l)+72))
	pQ = *(*int32)(unsafe.Add(a, uint32(hg)+20))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+28)))
	e3 = base.B2i32(pR&4 == 0)
	aQ = pQ
	aR = hg
	goto bs
eA:
	pP = base.B2i32(base.B2i32(j == 2)&base.B2i32(uint32(P) < uint32(f)) == 0)
	if base.B2i32(j == 2)&base.B2i32(uint32(P) < uint32(f)) == 0 {
		do = ac
		fy = c8
		fz = pP
		Y = bU
		fA = bV
		ct = P
		bA = R
		dp = U
		aa = S
		bh = V
		ab = Q
		goto J
	}
	goto eB
bt:
	if e3 != 0 {
		hj = c8
		e5 = e3
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	km = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	pT = base.B2i32(uint32(c9) < uint32(km))
	if uint32(c9) < uint32(km) {
		hj = c9
		e5 = pT
		goto D
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	ko = base.B2i32(kn == 0)
	if kn == 0 {
		e8 = c9
		hm = ko
		goto bH
	}
	hh = c9
	e4 = ko
	goto bu
bv:
	m.StepsLeft = b - 1
	pV = Fn1752(m, aR)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hh
		w = e4
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 11
		goto a
	}
	hi = pV
	goto bw
bx:
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	if kp != 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = kp
		ao = e5
		ap = aQ
		aq = aR
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aQ)+156))
	pZ = *(*int32)(unsafe.Add(a, uint32(aQ)+168))
	e6 = kq
	ck = base.B2i32(uint32(kq) <= uint32(pZ))
	goto by
bz:
	kr = p0
	goto bA
bB:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(h == 12) != 0 {
		goto eC
	}
	hk = e6
eD:
	p4 = m.G1
	if p4 == 0 {
		da = hk
		e7 = ck
		goto C
	}
	hl = hk
	goto bC
eC:
	m.StepsLeft = b - 1
	p2 = Fn1753(m, aR)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = e6
		w = ck
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 12
		goto a
	}
	hk = p2
	goto eD
bD:
	m.StepsLeft = b - 1
	p6 = Fn1754(m, aR)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hl
		w = ck
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 13
		goto a
	}
	ks = p6
	goto bE
bF:
	kt = p8
	goto bG
bI:
	if o != 0 {
		kI = e8
		kJ = hm
		kK = aQ
		cm = aR
		goto b0
	}
	if n != 0 {
		hn = *(*int32)(unsafe.Add(a, uint32(n)+72))
		qc = *(*int32)(unsafe.Add(a, uint32(hn)+20))
		qd = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+28)))
		e9 = base.B2i32(qd&4 == 0)
		aT = qc
		aU = hn
		goto bJ
	}
	qa = *(*int32)(unsafe.Add(a, uint32(g)+56))
	qb = *(*int32)(unsafe.Add(a, uint32(l)+56))
	ku = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa)+32)) = ku
	kv = 0
	dK = ac
	dL = kv
	dM = ku
	dN = aR
	dO = kv
	dP = P
	dQ = o
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
bK:
	if e9 != 0 {
		hq = e8
		fb = e9
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	kw = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	qf = base.B2i32(uint32(db) < uint32(kw))
	if uint32(db) < uint32(kw) {
		hq = db
		fb = qf
		goto F
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+104))
	ky = base.B2i32(kx == 0)
	if kx == 0 {
		kE = db
		kF = ky
		goto bY
	}
	ho = db
	fa = ky
	goto bL
bM:
	m.StepsLeft = b - 1
	qh = Fn1752(m, aU)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = ho
		w = fa
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 14
		goto a
	}
	hp = qh
	goto bN
bO:
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if kz != 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = kz
		ao = fb
		ap = aT
		aq = aU
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aT)+156))
	ql = *(*int32)(unsafe.Add(a, uint32(aT)+168))
	fc = kA
	cl = base.B2i32(uint32(kA) <= uint32(ql))
	goto bP
bQ:
	kB = qm
	goto bR
bS:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(h == 15) != 0 {
		goto eE
	}
	hr = fc
eF:
	qq = m.G1
	if qq == 0 {
		dc = hr
		fd = cl
		goto E
	}
	hs = hr
	goto bT
eE:
	m.StepsLeft = b - 1
	qo = Fn1753(m, aU)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = fc
		w = cl
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 15
		goto a
	}
	hr = qo
	goto eF
bU:
	m.StepsLeft = b - 1
	qs = Fn1754(m, aU)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hs
		w = cl
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 16
		goto a
	}
	kC = qs
	goto bV
bW:
	kD = qu
	goto bX
bZ:
	qw = *(*int32)(unsafe.Add(a, uint32(n)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kG = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = kG
	kH = 0
	dK = ac
	dL = kH
	dM = kG
	dN = aU
	dO = kH
	dP = P
	dQ = o
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
b1:
	fe = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+9)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+11)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+8)))
	kO = kL<<16 | kN<<24
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+10)))
	kQ = kM | (kO | kP<<8)
	ht = kQ
	dd = base.B2i32(uint32(kQ) <= uint32(i))
	cn = kO
	ad = kL
	ae = kN
	af = kP
	ag = kM
	goto b2
b3:
	if dd != 0 {
		aN = ac
		fg = ht
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 80828
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16838025
	de = c + 48
	ff = 11
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1657(m, 11, 16912874, de)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		q = de
		r = d
		s = e
		t = f
		u = j
		v = ff
		w = dd
		x = cn
		y = cm
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 17
		goto a
	}
	goto b6
b8:
	df = dd
	goto b9
ca:
	m.StepsLeft = b - 1
	qF = Fn2012(m, aN, fg, df, 0)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fg
		w = df
		x = cn
		y = cm
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 18
		goto a
	}
	dg = qF
	goto cb
cc:
	if dg != 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = dg
		ao = df
		ap = cn
		aq = cm
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hu = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+28)))
	fh = base.B2i32(qJ&4 == 0)
	aH = kR
	ai = qI
	aI = hu
	goto cd
ce:
	if fh != 0 {
		hx = dg
		fj = fh
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	qL = base.B2i32(uint32(dh) < uint32(kS))
	if uint32(dh) < uint32(kS) {
		hx = dh
		fj = qL
		goto H
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	kU = base.B2i32(kT == 0)
	if kT == 0 {
		hC = dh
		hD = kU
		goto I
	}
	hv = dh
	fi = kU
	goto cf
cg:
	m.StepsLeft = b - 1
	qN = Fn1752(m, aI)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = hv
		w = fi
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 19
		goto a
	}
	hw = qN
	goto ch
ci:
	kV = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if kV != 0 {
		fl = kV
		fm = fj
		goto cs
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	qR = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	fk = kW
	co = base.B2i32(uint32(kW) <= uint32(qR))
	goto cj
ck:
	kX = qS
	goto cl
cm:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(h == 20) != 0 {
		goto eG
	}
	hy = fk
eH:
	qW = m.G1
	if qW == 0 {
		cp = hy
		hA = co
		goto G
	}
	hz = hy
	goto cn
eG:
	m.StepsLeft = b - 1
	qU = Fn1753(m, aI)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fk
		w = co
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 20
		goto a
	}
	hy = qU
	goto eH
co:
	m.StepsLeft = b - 1
	qY = Fn1754(m, aI)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = hz
		w = co
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 21
		goto a
	}
	kY = qY
	goto cp
cq:
	kZ = base.B2i32(cp == 0)
	if cp == 0 {
		hC = cp
		hD = kZ
		goto I
	}
	k0 = kZ
	goto cr
ct:
	q2 = m.G1
	if q2 == 2 {
		goto eI
	}
	fn = aH
eJ:
	q9 = m.G1
	if q9 == 2 {
		goto eK
	}
	k1 = 0
eL:
	rg = m.G1
	if rg == 0 {
		goto eM
	}
	hB = fn
eN:
	rk = m.G1
	k2 = 0
	if base.B2i32(rk == k2)|base.B2i32(k1 == k2) != 0 {
		goto eO
	}
l:
	rw = m.G1
	if rw == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fl
		w = fm
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 22
		goto a
	}
	goto cu
eI:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 4
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	fn = q8
	goto eJ
eP:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = 0
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	k3 = 4
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + k3
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = hB
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + k3
	goto l
eK:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	k1 = rf
	goto eL
eM:
	if fn == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(di)+28)))
	if rh&32 == 0 {
		hB = di
		goto eN
	}
	fo = *(*int32)(unsafe.Add(a, uint32(di)+20))
	ri = *(*int32)(unsafe.Add(a, uint32(fo)+144))
	*(*int32)(unsafe.Add(a, uint32(fo)+144)) = di
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(fo)+128))
	*(*int32)(unsafe.Add(a, uint32(fo)+128)) = rj - 1
	goto l
eO:
	m.StepsLeft = b - 1
	Fn1718(m, hB)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		goto eP
	}
	goto l
cv:
	rz = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	rA = *(*int32)(unsafe.Add(a, uint32(l)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB
	hE = o - 1
	k4 = 16711935
	k5 = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, uint32(k5)+4)) = base.I32_rotr(hE&k4, int32(8)) | base.I32_rotr(hE, int32(24))&k4
	hF = hE << 2
	k6 = 0
	k7 = base.B2i32(hF == k6)
	if k7 == k6 {
		goto eQ
	}
	k9 = k7
eR:
	fp = hF
	fq = k9
	cq = k5
	goto cw
eQ:
	rC = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(l)+56))
	k8 = rD + 12
	base.MemoryCopy(m, rC+8, k8, hF)
	k9 = k8
	goto eR
cx:
	rF = m.G1
	if rF == 2 {
		goto eS
	}
	fr = aH
eT:
	rM = m.G1
	if rM == 2 {
		goto eU
	}
	la = 0
eV:
	rT = m.G1
	if rT == 0 {
		goto eW
	}
	hG = fr
eX:
	rX = m.G1
	lb = 0
	if base.B2i32(rX == lb)|base.B2i32(la == lb) != 0 {
		goto eY
	}
m:
	r9 = m.G1
	if r9 == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fp
		w = fq
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = cq
		O = 23
		goto a
	}
	goto cy
eS:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	fr = rL
	goto eT
eZ:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = 0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	lc = 4
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + lc
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = hG
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + lc
	goto m
eU:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	la = rS
	goto eV
eW:
	if fr == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+28)))
	if rU&32 == 0 {
		hG = dj
		goto eX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	rV = *(*int32)(unsafe.Add(a, uint32(fs)+144))
	*(*int32)(unsafe.Add(a, uint32(fs)+144)) = dj
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(fs)+128))
	*(*int32)(unsafe.Add(a, uint32(fs)+128)) = rW - 1
	goto m
eY:
	m.StepsLeft = b - 1
	Fn1718(m, hG)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		goto eZ
	}
	goto m
cz:
	if n != 0 {
		sb = *(*int32)(unsafe.Add(a, uint32(n)+72))
		dl = sb
		goto cA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*uint8)(unsafe.Add(a, uint32(dk)+35)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(dk)+34)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(dk)+33)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dk)+32)) = uint8(ae)
	lr = dk
	hU = fq
	goto cF
cB:
	hH = 0
	sd = m.G1
	if sd == 2 {
		goto e0
	}
	bg = dl
	ld = hH
	le = hH
e1:
	sl = m.G1
	if sl == 2 {
		goto e2
	}
	ft = hH
e3:
	ss = m.G1
	if ss == 0 {
		goto e4
	}
	fu = ld
	cr = le
e5:
	sv = m.G1
	if sv == 0 {
		goto e6
	}
	hJ = fu
	hK = cr
e7:
	sw = m.G1
	lj = 0
	if base.B2i32(sw == lj)|base.B2i32(ft == lj) != 0 {
		goto e8
	}
	hL = bg
e9:
	sz = m.G1
	if sz == 0 {
		goto fa
	}
	cs = hL
	hM = hJ
	bz = hK
Q:
	sA = m.G1
	if sA == 0 {
		goto fb
	}
	fv = hM
fc:
	sC = m.G1
	sD = m.G1
	if sD != 0 {
		goto fd
	}
	if fv != 0 {
		lp = fv
		goto fe
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bz)+156))
	sE = *(*int32)(unsafe.Add(a, uint32(bz)+168))
	fw = lk
	ll = base.B2i32(uint32(lk) <= uint32(sE))
ff:
	if ll != 0 {
		goto fg
	}
	lm = 1
fh:
	if lm != 0 {
		goto fi
	}
	hO = cs
fj:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(ft == 2) != 0 {
		goto fk
	}
	lo = fw
fl:
	lp = lo
fe:
	sM = m.G1
	if sM == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	sW = m.G1
	if sW == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fp
		w = dl
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = cq
		O = 24
		goto a
	}
	fx = dm
	goto cC
e0:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 12
	sh = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(hI)))
	sj = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	bg = si
	ld = sk
	le = sj
	goto e1
t:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = hS
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = hR
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 12
	dm = 0
	goto e
e2:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ft = sr
	goto e3
e4:
	st = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+28)))
	fu = base.B2i32(su&4 == 0)
	cr = st
	goto e5
e6:
	if fu != 0 {
		cs = bg
		hM = fu
		bz = cr
		goto Q
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	lh = base.B2i32(uint32(lf) < uint32(lg))
	if uint32(lf) < uint32(lg) {
		cs = bg
		hM = lh
		bz = cr
		goto Q
	}
	li = *(*int32)(unsafe.Add(a, uint32(cr)+104))
	if li != 0 {
		hJ = lh
		hK = li
		goto e7
	}
	dm = 0
	goto e
e8:
	m.StepsLeft = b - 1
	sx = Fn1752(m, bg)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		hP = bg
		hQ = hJ
		hR = hK
		hS = 0
		goto t
	}
	hL = sx
	goto e9
fa:
	dm = hL
	goto e
fb:
	sB = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	fv = sB
	goto fc
fd:
	fw = fv
	ll = bz
	goto ff
fg:
	lm = sC
	goto fh
fi:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(ft == 1) != 0 {
		goto fn
	}
	hN = cs
fo:
	sI = m.G1
	if sI == 0 {
		goto fp
	}
	hO = hN
	goto fj
fn:
	m.StepsLeft = b - 1
	sG = Fn1753(m, cs)
	a = m.M
	b = m.StepsLeft
	ln = 1
	sH = m.G1
	if sH == ln {
		hP = cs
		hQ = fw
		hR = bz
		hS = ln
		goto t
	}
	hN = sG
	goto fo
fp:
	dm = hN
	goto e
fk:
	m.StepsLeft = b - 1
	sK = Fn1754(m, hO)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		hP = hO
		hQ = fw
		hR = bz
		hS = 2
		goto t
	}
	lo = sK
	goto fl
fm:
	dm = lp
	goto e
cD:
	if fx != 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = fx
		ao = dl
		ap = aH
		aq = ai
		ar = h
		ah = l
		as = c
		at = aI
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = cq
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*uint8)(unsafe.Add(a, uint32(dn)+3)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(dn)+2)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(dn)+1)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(ae)
	lq = dn
	goto cE
cG:
	ls = 0
	dK = aN
	dL = ls
	dM = hU
	dN = ai
	dO = ls
	dP = aI
	dQ = o
	dR = ad
	dS = ae
	dT = af
	dU = ag
	dV = cq
	cB = c + 92
	goto j
cH:
	if o == 0 {
		goto fq
	}
	dq = 0
	if f == dq {
		cu = dq
		dt = ct
		du = bA
		dv = bh
		goto n
	}
	if j == 2 {
		goto fr
	}
	if o == 1 {
		cu = dq
		dt = ct
		du = bA
		dv = bh
		goto n
	}
	lv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lw = 16711935
	fC = base.I32_rotr(lv&lw, int32(8)) | base.I32_rotr(lv, int32(24))&lw - f
	if fC == -2147483648 {
		goto fs
	}
	lx = 0 - fC
ft:
	if fC < 0 {
		goto fu
	}
	ly = fC
fv:
	lz = ab + (bh + (fy + dp)) - 1
	lA = dq
	dr = ly
	hX = Y + 15
	lB = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = *(*int32)(unsafe.Add(a, uint32(hX-3)))
	lD = 16711935
	fD = base.I32_rotr(lC&lD, int32(8)) | base.I32_rotr(lC, int32(24))&lD - f
	if fD == -2147483648 {
		goto fx
	}
	lE = 0 - fD
fy:
	if fD < 0 {
		goto fz
	}
	ds = fD
fA:
	s0 = base.B2i32(uint32(ds) < uint32(dr))
	if uint32(ds) < uint32(dr) {
		goto fB
	}
	hY = dr
fC:
	hZ = lB + 1
	if uint32(ds) < uint32(dr) {
		goto fD
	}
	h0 = lA
fE:
	lF = hX + 4
	if hZ != lz {
		lA = h0
		dr = hY
		hX = lF
		lB = hZ
		goto fw
	}
	cu = h0
	dt = hY
	du = lF
	dv = lz
n:
	lG = 8
	lH = Y + cu<<2 + lG
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = 16711935
	lK = base.I32_rotr(lI&lJ, lG) | base.I32_rotr(lI, int32(24))&lJ
	dw = lK
	fE = base.B2i32(uint32(i) < uint32(lK))
	aX = cu
	dx = dt
	dy = du
	aj = lH
	aJ = dv
	goto cI
fq:
	bE = do
	bF = 0
	dW = fz
	cC = Y
	b5 = fA
	bG = l
	bH = ct
	b6 = o
	bI = bA
	bJ = dp
	bK = aa
	bL = bh
	bM = ab
	goto k
fr:
	hV = Y + 11
	hW = dq
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(hV-3)))
	lt = 16711935
	if uint32(base.I32_rotr(fB&lt, int32(8))|base.I32_rotr(fB, int32(24))&lt) <= uint32(f) {
		cu = hW
		dt = fB
		du = bA
		dv = bh
		goto n
	}
	lu = hW + 1
	if o != lu {
		hV = hV + 4
		hW = lu
		goto fF
	}
	cu = 0
	dt = fB
	du = bA
	dv = bh
	goto n
fs:
	lx = 2147483647
	goto ft
fu:
	ly = lx
	goto fv
fx:
	lE = 2147483647
	goto fy
fz:
	ds = lE
	goto fA
fB:
	hY = ds
	goto fC
fD:
	h0 = hZ
	goto fE
cJ:
	if fE == 0 {
		goto fG
	}
	lM = fE
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 80893
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16838025
	dz = c + 32
	fF = 11
	fG = lM
	goto cK
fG:
	lL = base.B2i32(1 < uint32(dw))
	if 1 < uint32(dw) {
		aK = do
		cv = dw
		lN = lL
		goto cN
	}
	lM = lL
	goto fH
cL:
	m.StepsLeft = b - 1
	Fn1657(m, 11, 16912874, dz)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		q = dz
		r = d
		s = e
		t = f
		u = j
		v = fF
		w = fG
		x = Y
		y = aX
		z = l
		A = c
		B = dx
		C = k
		D = o
		E = n
		F = dy
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 25
		goto a
	}
	goto cM
cO:
	if f == cv {
		goto R
	}
	if base.B2i32(j != 2)|base.B2i32(uint32(f) <= uint32(cv)) == 0 {
		goto R
	}
	s6 = base.B2i32(aa == 0)
	if aa != 0 {
		bE = aK
		bF = 0
		dW = s6
		cC = Y
		b5 = 1
		bG = l
		bH = dx
		b6 = o
		bI = dy
		bJ = aj
		bK = aa
		bL = aJ
		bM = ab
		goto k
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	s7 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+28)))
	fH = base.B2i32(s8&4 == 0)
	aV = s7
	aY = h1
	goto cP
cQ:
	if fH != 0 {
		h4 = cv
		fJ = fH
		goto M
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	lO = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	ta = base.B2i32(uint32(dA) < uint32(lO))
	if uint32(dA) < uint32(lO) {
		h4 = dA
		fJ = ta
		goto M
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	lQ = base.B2i32(lP == 0)
	if lP == 0 {
		lW = dA
		lX = lQ
		goto c4
	}
	h2 = dA
	fI = lQ
	goto cR
cS:
	m.StepsLeft = b - 1
	tc = Fn1752(m, aY)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = h2
		w = fI
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 26
		goto a
	}
	h3 = tc
	goto cT
cU:
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if lR != 0 {
		aO = aK
		ak = d
		al = e
		aL = f
		am = j
		an = lR
		ao = fJ
		ap = Y
		aq = aX
		ar = h
		ah = l
		as = c
		at = aV
		aM = k
		au = o
		av = n
		aw = aY
		ax = aj
		ay = g
		az = i
		aA = aa
		aB = aJ
		aC = p
		aD = ab
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aV)+156))
	tg = *(*int32)(unsafe.Add(a, uint32(aV)+168))
	fK = lS
	cw = base.B2i32(uint32(lS) <= uint32(tg))
	goto cV
cW:
	lT = th
	goto cX
cY:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(h == 27) != 0 {
		goto fI
	}
	h5 = fK
fJ:
	tl = m.G1
	if tl == 0 {
		dB = h5
		fL = cw
		goto L
	}
	h6 = h5
	goto cZ
fI:
	m.StepsLeft = b - 1
	tj = Fn1753(m, aY)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = fK
		w = cw
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 27
		goto a
	}
	h5 = tj
	goto fJ
c0:
	m.StepsLeft = b - 1
	tn = Fn1754(m, aY)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = h6
		w = cw
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 28
		goto a
	}
	lU = tn
	goto c1
c2:
	lV = tp
	goto c3
c5:
	h7 = o - 1
	if uint32(aX) < uint32(h7) {
		goto fK
	}
fL:
	lY = 16711935
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = base.I32_rotr(h7, int32(24))&lY | base.I32_rotr(h7&lY, int32(8))
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = 1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	ts = base.B2i32(bW == 0)
	if bW == 0 {
		bX = bW
		bY = ts
		bZ = Y
		b0 = aX
		b1 = o
		b2 = dC
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bW)))
	tt = base.B2i32(uint32(cx) < uint32(fM))
	if uint32(cx) < uint32(fM) {
		mc = bW
		md = tt
		me = Y
		mf = cx
		mg = o
		goto S
	}
	fN = fM - 1
	tu = base.B2i32(uint32(cx) <= uint32(fN))
	if uint32(cx) <= uint32(fN) {
		bX = bW
		bY = tu
		bZ = fN
		b0 = cx
		b1 = o
		b2 = dC
		goto d
	}
	cy = bW
	bi = fN
	lZ = o
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if dD == 0 {
		goto fN
	}
	fO = base.I32_div_u_s(bi, dD)
	l5 = bi - fO*dD
	l6 = cy + fO<<2
	h8 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if h8 != 0 {
		cy = h8
		bi = l5
		lZ = fO
		goto fM
	}
	bX = h8
	bY = l6
	bZ = l5
	b0 = dD
	b1 = fO
	b2 = dC
d:
	ic = bX
	id = bY
	b3 = bZ
	dF = b0
	bB = fM
	b4 = b1
	bC = b2
	goto c6
fK:
	tr = *(*int32)(unsafe.Add(a, uint32(Y+o<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = tr
	goto fL
S:
	bX = mc
	bY = md
	bZ = me
	b0 = mf
	b1 = mg
	b2 = 0
	goto d
fN:
	tv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(tv) <= 4000 {
		goto fO
	}
	dE = cy + 12
	h9 = base.I32_rem_u_s(bi, int32(125))
	fP = *(*int32)(unsafe.Add(a, uint32(dE+h9<<2)))
	tw = base.B2i32(fP == 0)
	if fP == 0 {
		bX = fP
		bY = tw
		bZ = bi
		b0 = h9
		b1 = dE
		b2 = dC
		goto d
	}
	fQ = bi + 1
	fR = fP
	ia = h9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = base.B2i32(fR == fQ)
	if fR == fQ {
		mc = fR
		md = tx
		me = fQ
		mf = ia
		mg = dE
		goto S
	}
	l9 = ia + 1
	if l9 == 125 {
		goto fQ
	}
	fS = l9
fR:
	ib = *(*int32)(unsafe.Add(a, uint32(dE+fS<<2)))
	ma = 0
	mb = base.B2i32(ib == ma)
	if mb == ma {
		fR = ib
		ia = fS
		goto fP
	}
	bX = ib
	bY = mb
	bZ = fQ
	b0 = fS
	b1 = dE
	b2 = dC
	goto d
fO:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(bi)>>3))+12)))
	l8 = int32(uint32(l7)>>(uint(bi&7)%32)) ^ -1
	bX = l7
	bY = l8
	bZ = bi
	b0 = dD
	b1 = lZ
	b2 = l8 & 1
	goto d
fQ:
	fS = 0
	goto fR
c7:
	m.StepsLeft = b - 1
	tz = Fn2012(m, aK, bB, d, bC)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = ic
		w = id
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 29
		goto a
	}
	dG = tz
	goto c8
c9:
	mh = 0
	mi = base.B2i32(dG == mh)
	if mi != mh {
		tC = *(*int32)(unsafe.Add(a, uint32(d)))
		tD = *(*int32)(unsafe.Add(a, uint32(tC)+72))
		dH = tD
		goto da
	}
	bE = aK
	bF = dG
	dW = mi
	cC = b3
	b5 = 0
	bG = l
	bH = bB
	b6 = b4
	bI = bC
	bJ = aj
	bK = aa
	bL = aJ
	bM = ab
	goto k
db:
	ie = 0
	tF = m.G1
	if tF == 2 {
		goto fS
	}
	bj = dH
	mj = ie
	mk = ie
fT:
	tN = m.G1
	if tN == 2 {
		goto fU
	}
	fT = ie
fV:
	tU = m.G1
	if tU == 0 {
		goto fW
	}
	fU = mj
	cz = mk
fX:
	tX = m.G1
	if tX == 0 {
		goto fY
	}
	ih = fU
	ii = cz
fZ:
	tY = m.G1
	mp = 0
	if base.B2i32(tY == mp)|base.B2i32(fT == mp) != 0 {
		goto f0
	}
	ij = bj
f1:
	t1 = m.G1
	if t1 == 0 {
		goto f2
	}
	cA = ij
	ik = ih
	bD = ii
T:
	t2 = m.G1
	if t2 == 0 {
		goto f3
	}
	fV = ik
f4:
	t4 = m.G1
	t5 = m.G1
	if t5 != 0 {
		goto f5
	}
	if fV != 0 {
		mv = fV
		goto f6
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bD)+156))
	t6 = *(*int32)(unsafe.Add(a, uint32(bD)+168))
	fW = mq
	mr = base.B2i32(uint32(mq) <= uint32(t6))
f7:
	if mr != 0 {
		goto f8
	}
	ms = 1
f9:
	if ms != 0 {
		goto ga
	}
	im = cA
gb:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(fT == 2) != 0 {
		goto gc
	}
	mu = fW
gd:
	mv = mu
f6:
	ue = m.G1
	if ue == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	uo = m.G1
	if uo == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = dG
		w = dH
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 30
		goto a
	}
	fX = dI
	goto dc
fS:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 12
	tJ = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tK = *(*int32)(unsafe.Add(a, uint32(ig)))
	tL = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	tM = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	bj = tK
	mj = tM
	mk = tL
	goto fT
u:
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = iq
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 4
	uk = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = in
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(ir)+8)) = ip
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 12
	dI = 0
	goto f
fU:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	fT = tT
	goto fV
fW:
	tV = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	fU = base.B2i32(tW&4 == 0)
	cz = tV
	goto fX
fY:
	if fU != 0 {
		cA = bj
		ik = fU
		bD = cz
		goto T
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	mm = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	mn = base.B2i32(uint32(ml) < uint32(mm))
	if uint32(ml) < uint32(mm) {
		cA = bj
		ik = mn
		bD = cz
		goto T
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cz)+104))
	if mo != 0 {
		ih = mn
		ii = mo
		goto fZ
	}
	dI = 0
	goto f
f0:
	m.StepsLeft = b - 1
	tZ = Fn1752(m, bj)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		in = bj
		io = ih
		ip = ii
		iq = 0
		goto u
	}
	ij = tZ
	goto f1
f2:
	dI = ij
	goto f
f3:
	t3 = *(*int32)(unsafe.Add(a, uint32(bD)+44))
	fV = t3
	goto f4
f5:
	fW = fV
	mr = bD
	goto f7
f8:
	ms = t4
	goto f9
ga:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(fT == 1) != 0 {
		goto gf
	}
	il = cA
gg:
	ua = m.G1
	if ua == 0 {
		goto gh
	}
	im = il
	goto gb
gf:
	m.StepsLeft = b - 1
	t8 = Fn1753(m, cA)
	a = m.M
	b = m.StepsLeft
	mt = 1
	t9 = m.G1
	if t9 == mt {
		in = cA
		io = fW
		ip = bD
		iq = mt
		goto u
	}
	il = t8
	goto gg
gh:
	dI = il
	goto f
gc:
	m.StepsLeft = b - 1
	uc = Fn1754(m, im)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		in = im
		io = fW
		ip = bD
		iq = 2
		goto u
	}
	mu = uc
	goto gd
ge:
	dI = mv
	goto f
dd:
	if fX != 0 {
		uq = *(*int32)(unsafe.Add(a, uint32(d)))
		fY = uq
		goto de
	}
	mw = 0
	bE = aK
	bF = mw
	dW = dH
	cC = b3
	b5 = mw
	bG = l
	bH = bB
	b6 = b4
	bI = bC
	bJ = aj
	bK = aa
	bL = aJ
	bM = ab
	goto k
df:
	us = m.G1
	if us == 2 {
		goto gi
	}
	fZ = fY
gj:
	uz = m.G1
	if uz == 2 {
		goto gk
	}
	mx = 0
gl:
	uG = m.G1
	if uG == 0 {
		goto gm
	}
	is = fZ
gn:
	uK = m.G1
	my = 0
	if base.B2i32(uK == my)|base.B2i32(mx == my) != 0 {
		goto gp
	}
o:
	uW = m.G1
	if uW == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = fX
		w = fY
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 31
		goto a
	}
	goto dg
gi:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 4
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	fZ = uy
	goto gj
gq:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = 0
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	mz = 4
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + mz
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = is
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + mz
	goto o
gk:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 4
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	mx = uF
	goto gl
gm:
	if fZ == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+28)))
	if uH&32 == 0 {
		is = dJ
		goto gn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(f0)+144))
	*(*int32)(unsafe.Add(a, uint32(f0)+144)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+16)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(f0)+128))
	*(*int32)(unsafe.Add(a, uint32(f0)+128)) = uJ - 1
	goto o
gp:
	m.StepsLeft = b - 1
	Fn1718(m, is)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		goto gq
	}
	goto o
dh:
	mA = b3
	goto di
dj:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = mB
	mC = mB
	goto dk
dl:
	f1 = dW
	goto dm
dn:
	if f1 != 0 {
		dY = f1
		iu = cC
		dZ = b6
		f3 = n
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)+72))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+28)))
	mD = 0
	mE = base.B2i32(u1&32 == mD)
	if mE != mD {
		it = mE
		f2 = cD
		goto do
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(dX)+144))
	*(*int32)(unsafe.Add(a, uint32(dX)+144)) = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = mF
	u2 = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	mG = u2 - 1
	*(*int32)(unsafe.Add(a, uint32(dX)+128)) = mG
	dY = mG
	iu = cD
	dZ = dX
	f3 = mF
	goto N
dp:
	m.StepsLeft = b - 1
	Fn1718(m, f2)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		q = bE
		r = d
		s = e
		t = f
		u = j
		v = bF
		w = it
		x = f2
		y = b5
		z = bG
		A = c
		B = bH
		C = k
		D = b6
		E = n
		F = bI
		G = bJ
		H = g
		I = i
		J = bK
		K = bL
		L = p
		N = bM
		O = 32
		goto a
	}
	goto dq
dr:
	iv = 1
	mH = p + iv
	iw = b5 & 255
	if iw != 0 {
		aG = bE
		jS = bF
		jT = dY
		jU = iw
		bf = iv
		cY = bG
		jV = bH
		cc = dZ
		jW = f3
		R = bI
		cd = bJ
		ce = bK
		cf = bL
		p = mH
		cg = bM
		goto aM
	}
	ix = iw
	iy = iv
	iz = mH
	goto ds
dt:
	je = bE
	gs = d
	gt = e
	gu = f
	gv = j
	gw = bF
	gx = dY
	gy = ix
	gz = iy
	gA = h
	cO = bG
	gB = c
	gC = bH
	gD = k
	gE = dZ
	gF = 0
	gG = bI
	gH = bJ
	gI = g
	gJ = i
	gK = bK
	gL = bL
	gM = iz
	gN = bM
	goto K
dv:
	iA = *(*int32)(unsafe.Add(a, uint32(g)+72))
	u8 = *(*int32)(unsafe.Add(a, uint32(iA)+20))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+19)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+28)))
	cF = u8
	f4 = base.B2i32(va&4 == 0)
	aW = u9
	bc = iA
	goto dw
dx:
	if f4 != 0 {
		cG = cF
		iD = f4
		iE = cE
		goto P
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	mK = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	iB = base.B2i32(uint32(mK) < uint32(mJ))
	if uint32(mK) < uint32(mJ) {
		cG = cF
		iD = iB
		iE = cE
		goto P
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cF)+104))
	mM = base.B2i32(mL == 0)
	if mL == 0 {
		mR = mM
		mS = iB
		mT = cE
		ba = i
		goto dL
	}
	f5 = mM
	f6 = iB
	goto dy
dz:
	m.StepsLeft = b - 1
	vd = Fn1752(m, bc)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		q = T
		r = d
		s = e
		t = f5
		u = f6
		v = cE
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 33
		goto a
	}
	iC = vd
	goto dA
dB:
	iF = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	if iF != 0 {
		aE = iF
		aF = c
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cG)+156))
	vh = *(*int32)(unsafe.Add(a, uint32(cG)+168))
	cH = base.B2i32(uint32(mN) <= uint32(vh))
	d0 = mN
	f7 = iF
	goto dC
dD:
	mO = vi
	goto dE
dF:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(h == 34) != 0 {
		goto gr
	}
	iG = f7
gs:
	vm = m.G1
	if vm == 0 {
		iI = cH
		iJ = d0
		d1 = iG
		goto O
	}
	iH = iG
	goto dG
gr:
	m.StepsLeft = b - 1
	vk = Fn1753(m, bc)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		q = T
		r = d
		s = e
		t = cH
		u = d0
		v = f7
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 34
		goto a
	}
	iG = vk
	goto gs
dH:
	m.StepsLeft = b - 1
	vo = Fn1754(m, bc)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		q = T
		r = d
		s = e
		t = cH
		u = d0
		v = iH
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 35
		goto a
	}
	mP = vo
	goto dI
dJ:
	if d1 != 0 {
		aE = d1
		aF = c
		goto b
	}
	vr = *(*int32)(unsafe.Add(a, uint32(T)+48))
	mQ = vr
	goto dK
dM:
	mU = ba + 1
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = mU
	vt = *(*int32)(unsafe.Add(a, _consts[61]))
	vu = *(*int32)(unsafe.Add(a, uint32(T)+36))
	mV = base.I32_div_u_s(vt, vu)
	if mV == ba {
		goto gt
	}
	mX = mU
gu:
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	mY = 0
	bd = base.B2i32(aW == mY)
	d2 = base.B2i32(vv == mY)
	bk = mX
	bl = mV
	goto dN
gt:
	mW = ba + 2
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = mW
	mX = mW
	goto gu
dO:
	if d2 != 0 {
		b7 = d2
		cL = bk
		b8 = bc
		goto s
	}
	if 2 <= uint32(bk) {
		goto gv
	}
	m5 = d2
	f8 = 0
gw:
	if bk != f8 {
		b7 = m5
		cL = bk
		b8 = f8
		goto s
	}
	f9 = c + 92
	iK = f8
	goto dP
gv:
	mZ = 2
	m0 = bk - mZ
	vx = *(*int32)(unsafe.Add(a, uint32(T)+40))
	vy = base.I32_div_u_s(vx, int32(5))
	m1 = 1
	m2 = base.I32_rem_u_s(m0, vy+m1)
	m3 = m0 - m2
	if bl == m3+m1 {
		goto gx
	}
	m4 = mZ
gy:
	m5 = m2
	f8 = m4 + m3
	goto gw
gx:
	m4 = 3
	goto gy
dQ:
	m.StepsLeft = b - 1
	vA = Fn2012(m, T, bk, f9, bd)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = f9
		v = bk
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = iK
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 36
		goto a
	}
	d3 = vA
	goto dR
dS:
	if d3 != 0 {
		aE = d3
		aF = c
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	vD = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	cI = vD
	d4 = m6
	goto dT
dU:
	iL = 0
	vF = m.G1
	if vF == 2 {
		goto gz
	}
	bm = cI
	m7 = iL
	m8 = iL
gA:
	vN = m.G1
	if vN == 2 {
		goto gB
	}
	ga = iL
gC:
	vU = m.G1
	if vU == 0 {
		goto gD
	}
	gb = m7
	cJ = m8
gE:
	vX = m.G1
	if vX == 0 {
		goto gF
	}
	iN = gb
	iO = cJ
gG:
	vY = m.G1
	nd = 0
	if base.B2i32(vY == nd)|base.B2i32(ga == nd) != 0 {
		goto gH
	}
	iP = bm
gI:
	v1 = m.G1
	if v1 == 0 {
		goto gJ
	}
	cK = iP
	iQ = iN
	bO = iO
U:
	v2 = m.G1
	if v2 == 0 {
		goto gK
	}
	gc = iQ
gL:
	v4 = m.G1
	v5 = m.G1
	if v5 != 0 {
		goto gM
	}
	if gc != 0 {
		nj = gc
		goto gN
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bO)+156))
	v6 = *(*int32)(unsafe.Add(a, uint32(bO)+168))
	gd = ne
	nf = base.B2i32(uint32(ne) <= uint32(v6))
gO:
	if nf != 0 {
		goto gP
	}
	ng = 1
gQ:
	if ng != 0 {
		goto gR
	}
	iS = cK
gS:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(ga == 2) != 0 {
		goto gT
	}
	ni = gd
gU:
	nj = ni
gN:
	we = m.G1
	if we == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	wo = m.G1
	if wo == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = cI
		v = d3
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = d4
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 37
		goto a
	}
	d6 = d5
	goto dV
gz:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 12
	vJ = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(iM)))
	vL = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	bm = vK
	m7 = vM
	m8 = vL
	goto gA
v:
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = iW
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 4
	wk = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iT
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(iX)+8)) = iV
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn + 12
	d5 = 0
	goto g
gB:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	ga = vT
	goto gC
gD:
	vV = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	gb = base.B2i32(vW&4 == 0)
	cJ = vV
	goto gE
gF:
	if gb != 0 {
		cK = bm
		iQ = gb
		bO = cJ
		goto U
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cJ)+28))
	na = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	nb = base.B2i32(uint32(m9) < uint32(na))
	if uint32(m9) < uint32(na) {
		cK = bm
		iQ = nb
		bO = cJ
		goto U
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cJ)+104))
	if nc != 0 {
		iN = nb
		iO = nc
		goto gG
	}
	d5 = 0
	goto g
gH:
	m.StepsLeft = b - 1
	vZ = Fn1752(m, bm)
	a = m.M
	b = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		iT = bm
		iU = iN
		iV = iO
		iW = 0
		goto v
	}
	iP = vZ
	goto gI
gJ:
	d5 = iP
	goto g
gK:
	v3 = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	gc = v3
	goto gL
gM:
	gd = gc
	nf = bO
	goto gO
gP:
	ng = v4
	goto gQ
gR:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(ga == 1) != 0 {
		goto gW
	}
	iR = cK
gX:
	wa = m.G1
	if wa == 0 {
		goto gY
	}
	iS = iR
	goto gS
gW:
	m.StepsLeft = b - 1
	v8 = Fn1753(m, cK)
	a = m.M
	b = m.StepsLeft
	nh = 1
	v9 = m.G1
	if v9 == nh {
		iT = cK
		iU = gd
		iV = bO
		iW = nh
		goto v
	}
	iR = v8
	goto gX
gY:
	d5 = iR
	goto g
gT:
	m.StepsLeft = b - 1
	wc = Fn1754(m, iS)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		iT = iS
		iU = gd
		iV = bO
		iW = 2
		goto v
	}
	ni = wc
	goto gU
gV:
	d5 = nj
	goto g
dW:
	wq = m.G1
	if wq == 2 {
		goto gZ
	}
	ge = d4
g0:
	wx = m.G1
	if wx == 2 {
		goto g1
	}
	nk = 0
g2:
	wE = m.G1
	if wE == 0 {
		goto g3
	}
	iY = ge
g4:
	wI = m.G1
	nl = 0
	if base.B2i32(wI == nl)|base.B2i32(nk == nl) != 0 {
		goto g5
	}
p:
	wU = m.G1
	if wU == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = cI
		v = d6
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = d4
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 38
		goto a
	}
	goto dX
gZ:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 4
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	ge = ww
	goto g0
g6:
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = 0
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	nm = 4
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + nm
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = iY
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + nm
	goto p
g1:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 4
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	nk = wD
	goto g2
g3:
	if ge == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+28)))
	if wF&32 == 0 {
		iY = d7
		goto g4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	wG = *(*int32)(unsafe.Add(a, uint32(gf)+144))
	*(*int32)(unsafe.Add(a, uint32(gf)+144)) = d7
	*(*int32)(unsafe.Add(a, uint32(d7)+16)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(gf)+128))
	*(*int32)(unsafe.Add(a, uint32(gf)+128)) = wH - 1
	goto p
g5:
	m.StepsLeft = b - 1
	Fn1718(m, iY)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		goto g6
	}
	goto p
dY:
	if d6 != 0 {
		aE = d6
		aF = c
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+48))
	nn = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = nn
	wW = *(*int32)(unsafe.Add(a, _consts[61]))
	wX = *(*int32)(unsafe.Add(a, uint32(T)+36))
	wY = base.I32_div_u_s(wW, wX)
	if d8 != wY {
		b7 = cI
		cL = nn
		b8 = d8
		goto s
	}
	no = d8 + 2
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = no
	np = no
	nq = d8
	goto dZ
d0:
	w0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(w0)+56))
	ns = 16711935
	*(*int32)(unsafe.Add(a, uint32(nr)+28)) = base.I32_rotr(cL, int32(24))&ns | base.I32_rotr(cL&ns, int32(8))
	nt = *(*int32)(unsafe.Add(a, uint32(T)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = nt
	gg = nt
	d9 = nr
	goto d1
d2:
	m.StepsLeft = b - 1
	w2 = Fn2012(m, T, gg, d, bd)
	a = m.M
	b = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = b7
		v = gg
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 39
		goto a
	}
	ea = w2
	goto d3
d4:
	if ea != 0 {
		aE = ea
		aF = c
		goto b
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(d)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+72))
	gh = w6
	goto d5
d6:
	iZ = 0
	w8 = m.G1
	if w8 == 2 {
		goto g7
	}
	bn = gh
	nu = iZ
	nv = iZ
g8:
	xg = m.G1
	if xg == 2 {
		goto g9
	}
	gi = iZ
ha:
	xn = m.G1
	if xn == 0 {
		goto hb
	}
	gj = nu
	cM = nv
hc:
	xq = m.G1
	if xq == 0 {
		goto hd
	}
	i1 = gj
	i2 = cM
he:
	xr = m.G1
	nA = 0
	if base.B2i32(xr == nA)|base.B2i32(gi == nA) != 0 {
		goto hf
	}
	i3 = bn
hg:
	xu = m.G1
	if xu == 0 {
		goto hh
	}
	cN = i3
	i4 = i1
	bP = i2
V:
	xv = m.G1
	if xv == 0 {
		goto hi
	}
	gk = i4
hj:
	xx = m.G1
	xy = m.G1
	if xy != 0 {
		goto hk
	}
	if gk != 0 {
		nG = gk
		goto hl
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bP)+156))
	xz = *(*int32)(unsafe.Add(a, uint32(bP)+168))
	gl = nB
	nC = base.B2i32(uint32(nB) <= uint32(xz))
hm:
	if nC != 0 {
		goto hn
	}
	nD = 1
ho:
	if nD != 0 {
		goto hp
	}
	i6 = cN
hq:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(gi == 2) != 0 {
		goto hr
	}
	nF = gl
hs:
	nG = nF
hl:
	xH = m.G1
	if xH == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	xR = m.G1
	if xR == 1 {
		q = T
		r = d
		s = gh
		t = bd
		u = b7
		v = ea
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 40
		goto a
	}
	ec = eb
	goto d7
g7:
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb - 12
	xc = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(xc)))
	xd = *(*int32)(unsafe.Add(a, uint32(i0)))
	xe = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	bn = xd
	nu = xf
	nv = xe
	goto g8
w:
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = ja
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 4
	xN = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = i7
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(jb)+8)) = i9
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ + 12
	eb = 0
	goto h
g9:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	gi = xm
	goto ha
hb:
	xo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+28)))
	gj = base.B2i32(xp&4 == 0)
	cM = xo
	goto hc
hd:
	if gj != 0 {
		cN = bn
		i4 = gj
		bP = cM
		goto V
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cM)+28))
	nx = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	ny = base.B2i32(uint32(nw) < uint32(nx))
	if uint32(nw) < uint32(nx) {
		cN = bn
		i4 = ny
		bP = cM
		goto V
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cM)+104))
	if nz != 0 {
		i1 = ny
		i2 = nz
		goto he
	}
	eb = 0
	goto h
hf:
	m.StepsLeft = b - 1
	xs = Fn1752(m, bn)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		i7 = bn
		i8 = i1
		i9 = i2
		ja = 0
		goto w
	}
	i3 = xs
	goto hg
hh:
	eb = i3
	goto h
hi:
	xw = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	gk = xw
	goto hj
hk:
	gl = gk
	nC = bP
	goto hm
hn:
	nD = xx
	goto ho
hp:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(gi == 1) != 0 {
		goto hu
	}
	i5 = cN
hv:
	xD = m.G1
	if xD == 0 {
		goto hw
	}
	i6 = i5
	goto hq
hu:
	m.StepsLeft = b - 1
	xB = Fn1753(m, cN)
	a = m.M
	b = m.StepsLeft
	nE = 1
	xC = m.G1
	if xC == nE {
		i7 = cN
		i8 = gl
		i9 = bP
		ja = nE
		goto w
	}
	i5 = xB
	goto hv
hw:
	eb = i5
	goto h
hr:
	m.StepsLeft = b - 1
	xF = Fn1754(m, i6)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		i7 = i6
		i8 = gl
		i9 = bP
		ja = 2
		goto w
	}
	nF = xF
	goto hs
ht:
	eb = nG
	goto h
d8:
	gm = gh
	goto d9
ea:
	if gm != 0 {
		gr = T
		goto ef
	}
	xU = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = xU
	goto eb
ec:
	xW = m.G1
	if xW == 2 {
		goto hx
	}
	gp = gn
hy:
	x3 = m.G1
	if x3 == 2 {
		goto hz
	}
	nH = 0
hA:
	ya = m.G1
	if ya == 0 {
		goto hB
	}
	jc = gp
hC:
	ye = m.G1
	nI = 0
	if base.B2i32(ye == nI)|base.B2i32(nH == nI) != 0 {
		goto hD
	}
q:
	yq = m.G1
	if yq == 1 {
		q = gn
		r = d
		s = gm
		t = bd
		u = b7
		v = ec
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 41
		goto a
	}
	goto ed
hx:
	xX = m.G2
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = xZ - 4
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	gp = x2
	goto hy
hE:
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = 0
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	nJ = 4
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + nJ
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = jc
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + nJ
	goto q
hz:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	nH = x9
	goto hA
hB:
	if gp == 0 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+28)))
	if yb&32 == 0 {
		jc = ed
		goto hC
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ed)+20))
	yc = *(*int32)(unsafe.Add(a, uint32(gq)+144))
	*(*int32)(unsafe.Add(a, uint32(gq)+144)) = ed
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = yc
	yd = *(*int32)(unsafe.Add(a, uint32(gq)+128))
	*(*int32)(unsafe.Add(a, uint32(gq)+128)) = yd - 1
	goto q
hD:
	m.StepsLeft = b - 1
	Fn1718(m, jc)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		goto hE
	}
	goto q
ee:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aE = ec
	aF = c
	goto b
eg:
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+24)))
	if yt&12 == 0 {
		goto hF
	}
	jd = 0
	nK = *(*int32)(unsafe.Add(a, uint32(gr)+36))
	if nK == jd {
		aE = jd
		aF = c
		goto b
	}
	yu = *(*int32)(unsafe.Add(a, uint32(d)))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+56))
	base.MemoryFill(m, yv, int32(0), nK)
	aE = jd
	aF = c
	goto b
hF:
	aE = 0
	aF = c
	goto b
eh:
	nL = base.B2i32(cO == 0)
	if cO == 0 {
		eg = nL
		eh = gs
		ei = gt
		ej = gu
		ek = gv
		bQ = gw
		el = gx
		em = gy
		en = gz
		eo = gA
		ep = cO
		bR = gB
		eq = gC
		er = gD
		es = gE
		b9 = gF
		et = gG
		eu = gH
		ev = gI
		ew = gJ
		ex = gK
		ey = gL
		ez = gM
		eA = gN
		goto i
	}
	nM = nL
	goto ei
ej:
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+28)))
	if yy&32 == 0 {
		gO = ee
		goto ek
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	nN = *(*int32)(unsafe.Add(a, uint32(ef)+144))
	*(*int32)(unsafe.Add(a, uint32(ef)+144)) = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+16)) = nN
	yz = *(*int32)(unsafe.Add(a, uint32(ef)+128))
	nO = yz - 1
	*(*int32)(unsafe.Add(a, uint32(ef)+128)) = nO
	eg = nO
	eh = ak
	ei = al
	ej = ef
	ek = am
	bQ = an
	el = ao
	em = ap
	en = aq
	eo = ar
	ep = ah
	bR = as
	eq = at
	er = nN
	es = au
	b9 = av
	et = aw
	eu = ax
	ev = ay
	ew = az
	ex = aA
	ey = aB
	ez = aC
	eA = aD
	goto i
el:
	m.StepsLeft = b - 1
	Fn1718(m, gO)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		q = gO
		r = ak
		s = al
		t = aL
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ah
		A = as
		B = at
		C = aM
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		I = az
		J = aA
		K = aB
		L = aC
		N = aD
		O = 42
		goto a
	}
	goto em
en:
	if b9 == 0 {
		aE = bQ
		aF = bR
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+28)))
	if yD&32 == 0 {
		jf = eB
		goto eo
	}
	gP = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	yE = *(*int32)(unsafe.Add(a, uint32(gP)+144))
	*(*int32)(unsafe.Add(a, uint32(gP)+144)) = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+16)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(gP)+128))
	*(*int32)(unsafe.Add(a, uint32(gP)+128)) = yF - 1
	aE = bQ
	aF = bR
	goto b
ep:
	m.StepsLeft = b - 1
	Fn1718(m, jf)
	a = m.M
	b = m.StepsLeft
	yH = m.G1
	if yH == 1 {
		q = jf
		r = eh
		s = ei
		t = ej
		u = ek
		v = bQ
		w = el
		x = em
		y = en
		z = ep
		A = bR
		B = eq
		C = er
		D = es
		E = b9
		F = et
		G = eu
		H = ev
		I = ew
		J = ex
		K = ey
		L = ez
		N = eA
		O = 43
		goto a
	}
	goto eq
er:
	m.G0 = aF + 96
	m.StepsLeft = b
	return aE
}
func Fn2531(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nK, nL, nM, nN, nO, c, nP, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int32
	var oe, of, og, oh, oi, oj, ok, ol, om, on, oo, aM, cL, jT, jU, jV int32
	var cB, bO, cC, bP, hM, bQ, jW, fo, jX, bR, fp, fq, jY, jZ, j0, hN int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, op int32
	var oq, or, os, ot, ou, ov, fG, ow, ox, j1, fH, cM, oy, j2, oz, oA int32
	var oB, oC, fI, oD, em, bS, fJ, en, eo, dx, cN, oE, fK, j3, oF, j4 int32
	var dy, ep, dz, fL, oG, hO, oH, j5, oI, oJ, hP, oK, hQ, eq, fM, er int32
	var j6, hR, hS, hT, oL, oM, fN, fO, hU, j7, oN, hV, hW, oO, j8, hX int32
	var j9, ka, kb, kc, kd, ke, hY, kf, fP, dA, hZ, oP, kg, fQ, kh, ki int32
	var fR, es, kj, et, dB, eu, dC, dD, dE, kk, ev, ew, ex, ey, ez, eA int32
	var oQ, kl, fS, fT, fU, fV, fW, fX, eB, h0, km, oR, fY, kn, ko, oS int32
	var fZ, h1, eC, h2, f0, f1, h3, h4, cO, eD, h5, dF, cP, cQ, oT, kp int32
	var oU, oV, cR, oW, h6, oX, h7, h8, kq, cD, kr, h9, ia, ib, ic, id int32
	var oY, ie, ig, oZ, ks, kt, ih, ii, o0, ku, kv, kw, ij, ik, il, im int32
	var in, f2, io, o1, kx, f3, ky, kz, f4, kA, kB, kC, kD, kE, kF, kG int32
	var kH, kI, kJ, kK, kL, kM, f5, kN, cE, f6, f7, f8, f9, ga, gb, kO int32
	var dG, gc, gd, eE, ge, gf, gg, gh, gi, gj, gk, bT, gl, gm, gn, gp int32
	var eF, gq, gr, gs, gt, gu, gv, eG, gw, gx, o2, kP, gy, kQ, kR, ip int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, gz, iq, k2, k3, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, o3 int32
	var k4, gA, iY, o4, k5, h, j, k6, V, eH, gB, eI, eJ, g, F, l int32
	var G, dH, n, H, I, J, i, K, q, k, v, L, aN, N, O, o int32
	var P, w, Q, x, y, s, z, R, A, B, o5, gC, o6, o7, eK, o8 int32
	var o9, pa, bD, bE, pb, pc, bI, bJ, cS, pd, pe, dI, k7, pf, gD, gE int32
	var iZ, aT, gF, pg, ph, pi, gG, eL, eM, pj, pk, k8, pl, i0, pm, k9 int32
	var la, lb, pn, S, lc, ld, po, le, lf, pp, pq, pr, gH, lg, lh, li int32
	var i1, lj, lk, ll, lm, i2, ps, ln, lo, gI, lp, lq, lr, i3, ls, lt int32
	var lu, lv, i4, pt, lw, i5, lx, ly, lz, lA, lB, lC, lD, gJ, lE, lF int32
	var lG, i6, lH, lI, lJ, pu, lK, lL, eN, cT, cU, pv, pw, i7, T, t int32
	var aX, U, lM, px, lN, gK, py, lO, i8, gL, gM, pz, gN, pA, i9, pB int32
	var lP, pC, pD, lQ, lR, pE, pF, pG, pH, pI, pJ, eO, aY, dJ, bF, lS int32
	var lT, lU, lV, lW, ja, pK, pL, jb, jc, lX, lY, lZ, cF, jd, gO, eP int32
	var gP, je, pM, l2, l3, l4, gQ, cV, eQ, l5, eR, gR, l6, gS, pN, gT int32
	var pO, l7, l8, gU, bU, bV, eS, dK, pP, l9, eT, ma, jf, eU, jg, jh int32
	var mb, mc, pQ, ji, jj, jk, md, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, pR, jl, mn, bW, dL, mo, jm, eV, dM, dN, dO, jn int32
	var dP, bX, bG, eW, dQ, eX, dR, dS, bY, dT, dU, dV, dW, gV, dX, gW int32
	var dY, dZ, eY, d0, jo, d1, d2, d3, d4, d5, d6, d7, pS, mp, gX, mq int32
	var mr, gY, eZ, pT, ms, mt, gZ, mu, jp, jq, g0, g1, g2, g3, pU, e0 int32
	var g4, mv, g5, g6, g7, cG, mw, mx, my, mz, g8, mA, pV, pW, mB, e1 int32
	var mC, pX, g9, mD, mE, mF, mG, ha, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, f, d8, jr, d9, e2, ea, bZ, b0, hb, r, u, C int32
	var b1, p, b2, b3, b4, b5, bK, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, pY, pZ, eb, p0, p1, mT, mU int32
	var p2, p3, p4, hc, hd, e3, e4, p5, p6, p7, he, p8, p9, hf, mV, qa int32
	var mW, mX, e5, ec, e6, bL, qb, mY, qc, mZ, hg, aO, cW, qd, m0, m1 int32
	var js, aU, co, qe, m2, m3, qf, hh, qg, jt, qh, qi, hi, hj, ed, m4 int32
	var hk, qj, hl, hm, e7, e8, qk, ql, qm, ju, qn, m5, qo, m6, qp, m7 int32
	var m8, qq, m9, cX, e9, ee, qr, qs, qt, qu, na, nb, aV, aP, D, aG int32
	var aW, aH, qv, qw, qx, qy, nc, qz, hn, fa, fb, qA, qB, qC, ho, qD int32
	var qE, qF, qG, qH, cp, cq, ef, cr, cs, ct, qI, qJ, nd, hp, aQ, qK int32
	var qL, qM, qN, qO, qP, ne, nf, jv, qQ, qR, qS, jw, qT, qU, hq, qV int32
	var qW, hr, qX, qY, qZ, jx, q0, q1, q2, q3, q4, ng, nh, ni, jy, q5 int32
	var q6, hs, q7, q8, q9, fc, cY, cZ, fd, c0, c1, c2, c3, c4, E, c5 int32
	var c6, c7, bH, c8, c9, da, db, cu, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, ra, rb, rc, nj, ht, aR int32
	var rd, re, rf, rg, rh, ri, nk, nl, jz, rj, rk, rl, jA, rm, rn, hu int32
	var ro, rp, hv, rq, rr, rs, jB, rt, ru, rv, rw, rx, nm, nn, no, np int32
	var ry, rz, jC, rA, rB, cv, rC, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, rD, rE, rF, rG int32
	var rH, rI, d, rJ, rK, rL int32
	var jD, rM, rN, rO, nq, cw, cH, fe, ff, eg, cI, cJ, nr, jE, fg, fh int64
	var fi, jF, ns, eh, ei, fj, fk, hw, hx, fl, hy, hz, hA, hB, hC, hD int64
	var jG, jH, jI, cK, nt, jJ, rP, nu, bM, fm, aS, rQ, hE, jK, nv, hF int64
	var jL, nw, jM, nx, hG, ny, hH, jN, nz, hI, jO, nA, jP, nB, hJ, nC int64
	var nD, nE, jQ, nF, hK, jR, nG, jS, nH, fn, aI, bN, rR, hL, cx, rS int64
	var rT, rU, nI, nJ, aJ, aK, aL, ej, ek, el, cy, cz, cA, rV, rW, rX int64
	var du, dv, dw, bA, bB, bC int64
	_, _, _, _ = q1, q3, ru, rw
	e = 0
	jD = 0
	nK = m.G1
	if nK == 2 {
		goto F
	}
	aM = l0
	cL = l1
	jT = e
	jU = e
	jV = e
	cB = e
	bO = e
	cC = e
	bP = e
	hM = e
	bQ = e
	jW = e
	fo = e
	jX = e
	bR = e
	fp = e
	fq = e
	jY = e
	jZ = e
	j0 = e
	hN = e
	fr = e
	fs = e
	ft = e
	fu = e
	fv = e
	fw = e
	fx = e
	fy = e
	fz = e
	fA = e
	fB = e
	fC = e
	fD = e
	fE = e
	fF = e
	nq = jD
	cw = jD
	cH = jD
G:
	op = m.G1
	if op == 2 {
		goto H
	}
	fG = e
I:
	ow = m.G1
	if ow == 0 {
		goto J
	}
	fZ = jT
	h1 = jU
	eC = jV
	h2 = cB
	f0 = bO
	f1 = cC
	h3 = bP
	h4 = bQ
	cO = jW
	eD = jX
	h5 = bR
	dF = jY
	cP = jZ
	cQ = j0
	fl = nq
	hy = cw
	hz = cH
K:
	oT = m.G1
	kp = 0
	if base.B2i32(oT == kp)|base.B2i32(fG == kp) != 0 {
		goto L
	}
	cR = hM
M:
	oW = m.G1
	if oW != 0 {
		goto N
	}
	h6 = base.B2i32(cR == 0)
O:
	oX = m.G1
	if oX == 0 {
		goto P
	}
	ik = h6
	il = h1
	im = h2
	in = h3
	f2 = h5
	io = hN
Q:
	o1 = m.G1
	if o1 == 0 {
		goto R
	}
	kA = il
	kB = fp
	kC = fr
	kD = fs
	kE = ft
	kF = fu
	kG = fw
	kH = fz
	kI = fA
	kJ = fB
	kK = fC
	kL = fD
S:
	kM = aM
	f5 = cL
	kN = ik
	cE = kA
	f6 = eC
	f7 = im
	f8 = f0
	f9 = f1
	ga = in
	gb = cR
	kO = h4
	dG = cO
	gc = fo
	gd = eD
	eE = f2
	ge = fG
	gf = kB
	gg = fq
	gh = dF
	gi = cP
	gj = cQ
	gk = io
	bT = kC
	gl = kD
	gm = kE
	gn = kF
	gp = fv
	eF = kG
	gq = fx
	gr = fy
	gs = kH
	gt = kI
	gu = kJ
	gv = kK
	eG = kL
	gw = fE
	gx = fF
	hB = fl
	hC = hy
	hD = hz
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = m.G1
	if o2 == 0 {
		goto U
	}
	kT = kN
	kU = ga
	kV = kO
	kW = gg
	kX = gp
	kY = gq
	kZ = gr
	k0 = gw
	k1 = gx
V:
	gz = kM
	iq = f5
	k2 = kT
	k3 = cE
	ir = f6
	is = f7
	it = f8
	iu = f9
	iv = kU
	iw = gb
	ix = kV
	iy = dG
	iz = gc
	iA = gd
	iB = eE
	iC = ge
	iD = gf
	iE = kW
	iF = gh
	iG = gi
	iH = gj
	iI = gk
	iJ = bT
	iK = gl
	iL = gm
	iM = gn
	iN = kX
	iO = eF
	iP = kY
	iQ = kZ
	iR = gs
	iS = gt
	iT = gu
	iU = gv
	iV = eG
	iW = k0
	iX = k1
	jG = hB
	jH = hC
	jI = hD
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = m.G1
	if o3 == 0 {
		goto X
	}
	gA = k2
	iY = k3
Y:
	o4 = m.G1
	if gA != 0 {
		goto Z
	}
	k5 = 1
aa:
	if k5 != 0 {
		goto ab
	}
	bW = gz
	dL = iq
	mo = gA
	jm = iY
	eV = ir
	dM = is
	dN = it
	dO = iu
	jn = iv
	dP = iw
	bX = ix
	bG = iy
	eW = iz
	dQ = iA
	eX = iB
	dR = iC
	dS = iD
	bY = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	gV = iJ
	dX = iK
	gW = iL
	dY = iM
	dZ = iN
	eY = iO
	d0 = iP
	jo = iQ
	d1 = iR
	d2 = iS
	d3 = iT
	d4 = iU
	d5 = iV
	d6 = iW
	d7 = iX
	ej = jG
	ek = jH
	el = jI
ac:
	pS = m.G1
	if pS == 0 {
		goto ad
	}
	mr = mo
	gY = jn
	eZ = jo
ae:
	pT = m.G1
	if pT == 0 {
		goto af
	}
	jp = mr
	jq = jm
	g0 = eX
	g1 = gV
	g2 = gW
	g3 = eY
ag:
	pU = m.G1
	if pU == 0 {
		goto ah
	}
	mK = jp
	mL = jq
	mM = eV
	mN = dM
	mO = dN
	mP = dO
	mQ = gY
	mR = eW
	mS = d0
ai:
	f = bW
	d8 = dL
	jr = mK
	d9 = mL
	e2 = mM
	ea = mN
	bZ = mO
	b0 = mP
	hb = mQ
	r = dP
	u = bX
	C = bG
	b1 = mR
	p = dQ
	b2 = g0
	b3 = dR
	b4 = dS
	b5 = bY
	bK = dT
	b6 = dU
	b7 = dV
	b8 = dW
	b9 = g1
	ca = dX
	cb = g2
	cc = dY
	cd = dZ
	ce = g3
	cf = mS
	cg = eZ
	ch = d1
	ci = d2
	cj = d3
	ck = d4
	cl = d5
	cm = d6
	cn = d7
	cy = ej
	cz = ek
	cA = el
r:
	pY = m.G1
	if pY == 0 {
		goto aj
	}
	eb = jr
ak:
	p0 = m.G1
	if p0 == 0 {
		goto al
	}
	hc = d8
	hd = eb
	e3 = d9
	e4 = ea
am:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(b3 == 2) != 0 {
		goto an
	}
	he = hc
ao:
	p8 = m.G1
	if p8 == 0 {
		goto ap
	}
	mW = he
	mX = hd
aq:
	e5 = mW
	ec = mX
	e6 = e3
	bL = e4
h:
	qb = m.G1
	if qb == 0 {
		goto ar
	}
	hg = e5
	aO = e6
	cW = hb
as:
	qd = m.G1
	if qd == 0 {
		goto at
	}
	js = hg
	aU = ec
	co = e2
au:
	qe = m.G1
	if qe == 0 {
		goto av
	}
	hh = js
aw:
	qg = m.G1
	if qg == 0 {
		goto ax
	}
	hl = hh
	hm = co
	e7 = bL
	e8 = cW
ay:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(b3 == 3) != 0 {
		goto az
	}
	ju = hl
aA:
	qn = m.G1
	if qn == 0 {
		goto aB
	}
	m9 = ju
	cX = hm
	e9 = e7
	ee = e8
aC:
	qr = m.G1
	if qr == 0 {
		goto aD
	}
	nb = m9
aE:
	aV = nb
	aP = aU
	D = aO
	aG = cX
	aW = e9
	aH = ee
c:
	qv = m.G1
	if qv == 0 {
		goto aF
	}
	hn = aV
	fa = aP
	fb = aW
aG:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(b3 == 4) != 0 {
		goto aH
	}
	ho = hn
aI:
	qD = m.G1
	if qD == 0 {
		goto aJ
	}
aK:
	cp = ho
	cq = fa
	ef = D
	cr = aG
	cs = fb
	ct = aH
f:
	qI = m.G1
	if qI == 0 {
		goto aL
	}
	hp = f
	aQ = ef
aM:
	qK = m.G1
	if qK == 0 {
		goto aN
	}
	jv = hp
aO:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(b3 == 5) != 0 {
		goto aP
	}
aQ:
	qS = m.G1
	if qS == 0 {
		cv = p
		goto d
	}
	jw = jv
s:
	qT = m.G1
	if qT == 0 {
		goto aR
	}
	hq = jw
aS:
	qV = m.G1
	if qV == 0 {
		goto aT
	}
	hr = hq
aU:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(b3 == 6) != 0 {
		goto aV
	}
	jx = aQ
aW:
	q0 = m.G1
	if q0 == 0 {
		goto aX
	}
	nh = hr
aY:
	ni = nh
	jy = jx
aZ:
	q5 = m.G1
	if q5 == 0 {
		goto a0
	}
	hs = ni
a1:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(b3 == 7) != 0 {
		goto a2
	}
a3:
	q9 = m.G1
	if q9 == 0 {
		cv = p
		goto d
	}
	fc = hs
	cY = cp
	cZ = cq
	fd = jy
	c0 = cr
	c1 = cs
	c2 = bZ
	c3 = b0
	c4 = ct
	E = r
	c5 = u
	c6 = C
	c7 = b1
	bH = p
	c8 = b2
	c9 = b3
	da = b4
	db = b5
	cu = bK
	dc = b6
	dd = b7
	de = b8
	df = b9
	dg = ca
	dh = cb
	di = cc
	dj = cd
	dk = ce
	dl = cf
	dm = cg
	dn = ch
	do = ci
	dp = cj
	dq = ck
	dr = cl
	ds = cm
	dt = cn
	du = cy
	dv = cz
	dw = cA
m:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(c9 == 8) != 0 {
		goto a4
	}
a5:
	rc = m.G1
	if rc == 0 {
		goto a6
	}
	ht = fc
	aR = fd
a7:
	rd = m.G1
	if rd == 0 {
		goto a8
	}
	jz = ht
a9:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(c9 == 9) != 0 {
		goto ba
	}
bb:
	rl = m.G1
	if rl == 0 {
		cv = bH
		goto d
	}
	jA = jz
t:
	rm = m.G1
	if rm == 0 {
		goto bc
	}
	hu = jA
bd:
	ro = m.G1
	if ro == 0 {
		goto be
	}
	hv = hu
bf:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(c9 == 10) != 0 {
		goto bg
	}
	jB = aR
bh:
	rt = m.G1
	if rt == 0 {
		goto bi
	}
	nn = hv
bj:
	no = nn
	np = jB
bk:
	ry = m.G1
	if ry == 0 {
		goto bl
	}
	jC = no
bm:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(c9 == 11) != 0 {
		goto bn
	}
bo:
	cv = bH
d:
	rC = m.G1
	if rC == 0 {
		goto bp
	}
bq:
	m.StepsLeft = b
	return
F:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 168
	nO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(c)))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rN = *(*int64)(unsafe.Add(a, uint32(c)+68))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	rO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	oa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+116))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+120))
	od = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+128))
	of = *(*int32)(unsafe.Add(a, uint32(c)+132))
	og = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+140))
	oi = *(*int32)(unsafe.Add(a, uint32(c)+144))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ok = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+156))
	om = *(*int32)(unsafe.Add(a, uint32(c)+160))
	on = *(*int32)(unsafe.Add(a, uint32(c)+164))
	oo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = nP
	cL = oo
	jT = nQ
	jU = nR
	jV = nS
	cB = nT
	bO = nU
	cC = nV
	bP = nW
	hM = nX
	bQ = nY
	jW = nZ
	fo = n0
	jX = n1
	bR = n2
	fp = n3
	fq = n4
	jY = n5
	jZ = n6
	j0 = n7
	hN = n8
	fr = n9
	fs = oa
	ft = ob
	fu = oc
	fv = od
	fw = oe
	fx = of
	fy = og
	fz = oh
	fA = oi
	fB = oj
	fC = ok
	fD = ol
	fE = om
	fF = on
	nq = rM
	cw = rN
	cH = rO
	goto G
b:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = bz
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a6
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = by
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 168
	m.StepsLeft = b
	return
H:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	fG = ov
	goto I
J:
	ox = m.G0
	j1 = ox - 16
	m.G0 = j1
	fH = *(*int32)(unsafe.Add(a, uint32(aM)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+44)))
	if uint32(cM) < 2 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 1
		goto n
	}
	if cM == 2 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 5
		goto n
	}
	oy = *(*int32)(unsafe.Add(a, uint32(fH)+40))
	if oy != 0 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 1
		goto n
	}
	if uint32(cM) < 4 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if j2&16 != 0 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	oz = *(*int32)(unsafe.Add(a, uint32(fH)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+123)))
	if oA&32 != 0 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	oB = j2 | 16
	*(*uint8)(unsafe.Add(a, uint32(aM)+48)) = uint8(oB)
	oC = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fI = oC + 8
	oD = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	em = oD
	bS = 0
	fJ = bO
	en = bP
	eo = bQ
	dx = bR
	fe = 1
	ff = cw
	eg = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = fI + bS*48
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+12)))
	if oE&34 != 0 {
		goto bs
	}
	if em != 0 {
		dy = em
		goto u
	}
	et = 0
	dB = fJ
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
j:
	kk = bS + 1
	if cM != kk {
		em = et
		bS = kk
		fJ = dB
		en = dC
		eo = dD
		dx = dE
		fe = fe << 1
		ff = eh
		eg = ei
		goto br
	}
	ev = fI
	ew = dB
	ex = eu
	ey = dC
	ez = dD
	eA = dE
	fj = eh
	fk = ei
i:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if oQ&32 != 0 {
		goto bt
	}
	kl = 12
bu:
	fS = ev
	fT = ew
	fU = ex
	fV = ey
	fW = ez
	fX = eA
	hw = fj
	hx = fk
	eB = kl
n:
	h0 = 0
	if cL == h0 {
		fY = h0
		goto v
	}
	km = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if km == 0 {
		fY = h0
		goto v
	}
	oR = *(*int32)(unsafe.Add(a, uint32(km)))
	fY = oR
v:
	kn = cM << 2
	ko = (fY + eB*(kn+32)) << 1
	oS = *(*int32)(unsafe.Add(a, uint32(fH)))
	fZ = oS
	h1 = ko
	eC = kn
	h2 = fS
	f0 = fT
	f1 = fU
	h3 = fV
	h4 = fW
	cO = cM
	eD = j1
	h5 = fX
	dF = fH
	cP = fY
	cQ = eB
	fl = base.I64_extend_i32_s(ko)
	hy = hw
	hz = hx
	goto K
u:
	ep = dy
	dz = 0
	fL = dx
	cI = 0
	cJ = eg
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+16)))
	hO = oG*48 + fI
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+12)))
	j5 = oH & 34
	if j5 == 0 {
		goto bw
	}
	hR = dz
	hS = j5
	hT = fL
	fi = cI
	jF = cJ
bx:
	if hR < 3 {
		et = dy
		dB = hR
		eu = cN
		dC = hO
		dD = hS
		dE = hT
		eh = fi
		ei = jF
		goto j
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	oM = oL | 32
	*(*uint8)(unsafe.Add(a, uint32(aM)+48)) = uint8(oM)
	fN = dy
	fO = 32768
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+16)))
	j7 = base.B2i32(uint32(hU) < uint32(bS))
	if j7 == 0 {
		goto bz
	}
	hX = fO
	j9 = j7
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(fN)+56))
	if ka != 0 {
		fN = ka
		fO = hX
		goto by
	}
	kb = hX
	kc = j9
bB:
	kd = base.I32_extend16_s(kb) + 1
	ke = 32767
	if kd < ke {
		goto bC
	}
	hY = ke
bD:
	kf = -32768
	if kf < hY {
		goto bE
	}
	fP = kf
bF:
	dA = dy
	hZ = kc
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	oP = base.B2i32(fi&ns == 0)
	if fi&ns == 0 {
		fR = oP
		es = hZ
		goto o
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+44)))
	if kg != 0 {
		fR = kg
		es = hZ
		goto o
	}
	fQ = base.I32_extend16_s(fP)
	kh = int32(*(*int16)(unsafe.Add(a, uint32(dA)+20)))
	ki = base.B2i32(fQ <= kh)
	if fQ <= kh {
		fR = ki
		es = fQ
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(dA)+20)) = uint16(fP)
	fR = ki
	es = fQ
o:
	kj = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if kj != 0 {
		dA = kj
		hZ = es
		goto bG
	}
	et = dy
	dB = fR
	eu = es
	dC = fP
	dD = hS
	dE = hT
	eh = fi
	ei = jF
	goto j
bs:
	if uint32(cM) < uint32(bS+3) {
		ev = fI
		ew = fJ
		ex = cN
		ey = en
		ez = eo
		eA = dx
		fj = ff
		fk = eg
		goto i
	}
	if em == 0 {
		goto bH
	}
	fK = em
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+16)))
	oF = base.B2i32(uint32(bS&255) < uint32(j3))
	if uint32(bS&255) < uint32(j3) {
		dy = fK
		goto u
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if j4 != 0 {
		fK = j4
		goto bI
	}
	et = 0
	dB = oF
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
	goto j
bH:
	et = 0
	dB = fJ
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
	goto j
bw:
	nr = *(*int64)(unsafe.Add(a, uint32(ep)))
	oI = base.B2i32(nr&fe == 0)
	if nr&fe == 0 {
		eq = dz
		fM = oI
		er = fL
		fg = cI
		fh = cJ
		goto p
	}
	jE = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	oJ = base.B2i32(jE&(cI|cJ) != 0)
	if jE&(cI|cJ) != 0 {
		eq = dz
		fM = oJ
		er = fL
		fg = cI
		fh = cJ
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	hQ = base.B2i32(hP != oK)
	if hQ == 0 {
		goto bJ
	}
	eq = dz + 1
	fM = hQ
	er = hP
	fg = jE | cI
	fh = cJ
p:
	j6 = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	if j6 != 0 {
		ep = j6
		dz = eq
		fL = er
		cI = fg
		cJ = fh
		goto bv
	}
	hR = eq
	hS = fM
	hT = er
	fi = fg
	jF = fh
	goto bx
bJ:
	eq = dz
	fM = hQ
	er = hP
	fg = cI
	fh = fe | cJ
	goto p
bz:
	oN = base.B2i32(uint32(bS) < uint32(hU))
	if uint32(bS) < uint32(hU) {
		kb = fO
		kc = oN
		goto bB
	}
	hV = base.I32_extend16_s(fO)
	hW = int32(*(*int16)(unsafe.Add(a, uint32(fN)+20)))
	oO = base.B2i32(hV < hW)
	if hV < hW {
		goto bK
	}
	j8 = hV
bL:
	hX = j8
	j9 = oO
	goto bA
bK:
	j8 = hW
	goto bL
bC:
	hY = kd
	goto bD
bE:
	fP = hY
	goto bF
bt:
	kl = 18
	goto bu
L:
	m.StepsLeft = b - 1
	oU = Fn1683(m, fZ, fl)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		aZ = aM
		a0 = cL
		a1 = fZ
		a2 = h1
		a3 = eC
		a4 = h2
		a5 = f0
		a6 = f1
		a7 = h3
		a8 = hM
		a9 = h4
		ba = cO
		bb = fo
		bc = eD
		bd = h5
		be = fp
		bf = fq
		bg = dF
		bh = cP
		bi = cQ
		bj = hN
		bk = fr
		bl = fs
		bm = ft
		bn = fu
		bo = fv
		bp = fw
		bq = fx
		br = fy
		bs = fz
		bt = fA
		bu = fB
		bv = fC
		bw = fD
		bx = fE
		by = fF
		bA = fl
		bB = hy
		bC = hz
		bz = 0
		goto b
	}
	cR = oU
	goto M
N:
	h6 = fZ
	goto O
P:
	if h6 != 0 {
		cv = eD
		goto d
	}
	h7 = 1
	h8 = cP << (uint(h7) % 32)
	kq = cQ << 5
	cD = cR + kq
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(cD)+24)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD))) = hA
	kr = cQ<<(uint(h7)%32) | h7
	h9 = cR + 24
	ia = kq + cD
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	ib = eC + ia
	ic = 1
	id = kr - ic
	oY = base.B2i32(uint32(ic) < uint32(id))
	if uint32(ic) < uint32(id) {
		kr = id
		h9 = h9 + 32
		ia = ib
		goto bM
	}
	if cP == 0 {
		goto bN
	}
	if h8 != 0 {
		goto bO
	}
bP:
	if cO != 0 {
		goto bQ
	}
	kt = cP
bR:
	*(*uint8)(unsafe.Add(a, uint32(cD)+22)) = uint8(kt)
	ih = int32(*(*int16)(unsafe.Add(a, uint32(dF)+16)))
	ii = 48
	o0 = base.B2i32(ih < ii)
	if ih < ii {
		goto bS
	}
	ku = ii
bT:
	kv = o0
	kw = ib
	ij = ku
bU:
	*(*uint16)(unsafe.Add(a, uint32(cD)+16)) = uint16(ij)
	ik = kv
	il = ij
	im = oY
	in = h8
	f2 = cD
	io = kw
	goto Q
bN:
	ie = int32(*(*int16)(unsafe.Add(a, uint32(dF)+16)))
	ig = 48
	oZ = base.B2i32(ie < ig)
	if ie < ig {
		goto bV
	}
	ks = ig
bW:
	kv = oZ
	kw = 0
	ij = ks
	goto bU
bV:
	ks = ie
	goto bW
bO:
	base.MemoryFill(m, ib, int32(0), h8)
	goto bP
bQ:
	kt = -1
	goto bR
bS:
	ku = ih
	goto bT
R:
	if cO != 0 {
		kx = 10
		f3 = 1
		ky = cQ - f3
		kz = cO - f3
		f4 = 0
		kA = cR
		kB = f4
		kC = f4
		kD = f4
		kE = kz
		kF = f4
		kG = f3
		kH = cL - kx
		kI = ky & -2
		kJ = ky & f3
		kK = base.B2i32(kx < cL)
		kL = kz
		goto S
	}
	f = aM
	d8 = cL
	jr = ik
	d9 = il
	e2 = eC
	ea = im
	bZ = f0
	b0 = f1
	hb = in
	r = cR
	u = f2
	C = cO
	b1 = fo
	p = eD
	b2 = f2
	b3 = fG
	b4 = fp
	b5 = fq
	bK = dF
	b6 = cP
	b7 = cQ
	b8 = io
	b9 = fr
	ca = fs
	cb = ft
	cc = fu
	cd = fv
	ce = fw
	cf = fx
	cg = fy
	ch = fz
	ci = fA
	cj = fB
	ck = fC
	cl = fD
	cm = fE
	cn = fF
	cy = fl
	cz = hy
	cA = hz
	goto r
U:
	kP = 0
	gy = base.B2i32(kP < eF)
	if gy != kP {
		kS = 0
		kT = gy
		kU = eE
		kV = cE
		kW = kS
		kX = bT << 2
		kY = base.B2i32(bT == eG)
		kZ = kS
		k0 = cE + 84
		k1 = bT & 65535
		goto V
	}
	kQ = base.B2i32(dG == bT+1)
	if dG == bT+1 {
		fc = kQ
		cY = f5
		cZ = gy
		fd = cE
		c0 = f6
		c1 = f7
		c2 = f8
		c3 = f9
		c4 = ga
		E = gb
		c5 = cE
		c6 = dG
		c7 = gc
		bH = gd
		c8 = eE
		c9 = ge
		da = gf
		db = gg
		cu = gh
		dc = gi
		dd = gj
		de = gk
		df = bT
		dg = gl
		dh = gm
		di = gn
		dj = gp
		dk = eF
		dl = gq
		dm = gr
		dn = gs
		do = gt
		dp = gu
		dq = gv
		dr = eG
		ds = gw
		dt = gx
		du = hB
		dv = hC
		dw = hD
		goto m
	}
	kR = gm
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = kR - 1
	if ip != 0 {
		kR = ip
		goto bX
	}
	fc = kQ
	cY = f5
	cZ = gy
	fd = cE
	c0 = f6
	c1 = f7
	c2 = f8
	c3 = f9
	c4 = ga
	E = gb
	c5 = cE
	c6 = dG
	c7 = gc
	bH = gd
	c8 = eE
	c9 = ge
	da = gf
	db = gg
	cu = gh
	dc = gi
	dd = gj
	de = gk
	df = bT
	dg = gl
	dh = ip
	di = gn
	dj = gp
	dk = eF
	dl = gq
	dm = gr
	dn = gs
	do = gt
	dp = gu
	dq = gv
	dr = eG
	ds = gw
	dt = gx
	du = hB
	dv = hC
	dw = hD
	goto m
X:
	k4 = *(*int32)(unsafe.Add(a, uint32(gz)+60))
	gA = base.B2i32(k4 == 0)
	iY = k4
	goto Y
Z:
	k5 = o4
	goto aa
ab:
	h = gz
	j = iq
	k6 = gA
	V = iY
	eH = ir
	gB = is
	eI = it
	eJ = iu
	g = iv
	F = iw
	l = ix
	G = iy
	dH = iz
	n = iA
	H = iB
	I = iC
	J = iD
	i = iE
	K = iF
	q = iG
	k = iH
	v = iI
	L = iJ
	aN = iK
	N = iL
	O = iM
	o = iN
	P = iO
	w = iP
	Q = iQ
	x = iR
	y = iS
	s = iT
	z = iU
	R = iV
	A = iW
	B = iX
	cK = jG
	nt = jH
	jJ = jI
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = m.G1
	if o5 == 0 {
		goto bZ
	}
	gC = k6
	bM = nt
b0:
	o6 = m.G1
	if o6 == 0 {
		goto b1
	}
	gD = gC
	gE = eH
	iZ = gB
	aT = eI
	gF = eJ
	aS = jJ
b2:
	pg = m.G1
	if pg == 0 {
		goto b3
	}
	gG = iZ
	eL = gF
	eM = dH
b4:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(I == 1) != 0 {
		goto b5
	}
	i0 = gG
b6:
	pm = m.G1
	if pm == 0 {
		S = i0
		lc = eL
		ld = eM
		goto b7
	}
	k9 = i0
	la = eL
	lb = eM
b8:
	pn = m.G1
	if pn == 0 {
		goto b9
	}
ca:
	S = k9
	lc = la
	ld = lb
b7:
	po = m.G1
	if po == 0 {
		goto cb
	}
	md = gD
	me = gE
	mf = S
	mg = aT
	mh = lc
	mi = ld
	mj = J
	mk = i
	ml = aN
	mm = O
	nI = cK
	nJ = bM
cc:
	W = h
	X = j
	Y = md
	Z = me
	aa = mf
	ab = mg
	ac = mh
	ad = g
	ae = F
	af = l
	ag = G
	ah = mi
	ai = n
	aj = H
	ak = I
	al = mj
	am = mk
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = ml
	at = N
	au = mm
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = nI
	aK = nJ
	aL = aS
a:
	pR = m.G1
	if pR == 0 {
		goto cd
	}
	mn = V
ce:
	bW = W
	dL = X
	mo = Y
	jm = mn
	eV = Z
	dM = aa
	dN = ab
	dO = ac
	jn = ad
	dP = ae
	bX = af
	bG = ag
	eW = ah
	dQ = ai
	eX = aj
	dR = ak
	dS = al
	bY = am
	dT = an
	dU = ao
	dV = ap
	dW = aq
	gV = ar
	dX = as
	gW = at
	dY = au
	dZ = av
	eY = aw
	d0 = ax
	jo = ay
	d1 = az
	d2 = aA
	d3 = aB
	d4 = aC
	d5 = aD
	d6 = aE
	d7 = aF
	ej = aJ
	ek = aK
	el = aL
	goto ac
bZ:
	rP = *(*int64)(unsafe.Add(a, uint32(V)))
	nu = *(*int64)(unsafe.Add(a, uint32(g)))
	gC = base.B2i32(rP&(nu^-1) != 0)
	bM = nu
	goto b0
b1:
	if gC != 0 {
		W = h
		X = j
		Y = gC
		Z = eH
		aa = gB
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = jJ
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(V)+8))
	o7 = base.B2i32(fm&bM != 0)
	if fm&bM != 0 {
		W = h
		X = j
		Y = o7
		Z = eH
		aa = gB
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = fm
		goto a
	}
	eK = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+41)))
	if o8&64 != 0 {
		goto cf
	}
cg:
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(V)+20)))
	bD = base.I32_extend16_s(pa + eK)
	bE = int32(*(*int16)(unsafe.Add(a, uint32(V)+18)))
	if bE == 0 {
		bI = bD
		goto e
	}
	if bD <= bE {
		goto ch
	}
	if bE+49 < bD {
		bI = bD
		goto e
	}
	if bE+31 < bD {
		goto ci
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bD-bE)+uint32(_consts[62]))))
	bI = pc + bD
e:
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cS = base.I32_extend16_s(bI)
	if bJ <= cS {
		goto cj
	}
	if cS+49 < bJ {
		dI = bJ
		goto g
	}
	if cS+31 < bJ {
		goto ck
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-cS)+uint32(_consts[62]))))
	dI = pe + bJ
g:
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+22)))
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(V)+22)))
	gD = eK
	gE = pf
	iZ = k7
	aT = dI
	gF = base.B2i32(0 <= k7)
	aS = fm
	goto b2
cf:
	o9 = base.B2i32(eK < 3)
	if eK < 3 {
		W = h
		X = j
		Y = eK
		Z = eH
		aa = o9
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = fm
		goto a
	}
	goto cg
ch:
	if bD+49 < bE {
		goto cl
	}
	if bD+31 < bE {
		goto cm
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(bE-bD)+uint32(_consts[62]))))
	bI = bE + pb
	goto e
cl:
	bI = bE
	goto e
cm:
	bI = bE + 1
	goto e
ci:
	bI = bD + 1
	goto e
cj:
	if bJ+49 < cS {
		goto cn
	}
	if bJ+31 < cS {
		goto co
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(cS-bJ)+uint32(_consts[62]))))
	dI = pd + bI
	goto g
cn:
	dI = bI
	goto g
co:
	dI = bI + 1
	goto g
ck:
	dI = bJ + 1
	goto g
b3:
	if gF != 0 {
		k9 = iZ
		la = gF
		lb = dH
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(h)+40)))
	pi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gG = pi
	eL = ph
	eM = n + 8
	goto b4
b5:
	m.StepsLeft = b - 1
	pk = Fn2554(m, h, gG, g, eL, B, V, eM)
	a = m.M
	b = m.StepsLeft
	k8 = 1
	pl = m.G1
	if pl == k8 {
		aZ = h
		a0 = j
		a1 = gD
		a2 = V
		a3 = gE
		a4 = gG
		a5 = aT
		a6 = eL
		a7 = g
		a8 = F
		a9 = l
		ba = G
		bb = eM
		bc = n
		bd = H
		be = J
		bf = i
		bg = K
		bh = q
		bi = k
		bj = v
		bk = L
		bl = aN
		bm = N
		bn = O
		bo = o
		bp = P
		bq = w
		br = Q
		bs = x
		bt = y
		bu = s
		bv = z
		bw = R
		bx = A
		by = B
		bA = cK
		bB = bM
		bC = aS
		bz = k8
		goto b
	}
	i0 = pk
	goto b6
b9:
	rQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = rQ
	goto ca
cb:
	if S < 0 {
		goto w
	}
	if q <= S {
		goto w
	}
	le = v + S<<1
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le))))
	if lf == 0 {
		goto cp
	}
	eN = lf
	fn = cK
cq:
	cT = base.I32_extend16_s(aT)
	cU = base.I32_extend16_s(eN)
	if cU <= cT {
		goto cr
	}
	if cT+49 < cU {
		i7 = eN
		goto x
	}
	if cT+31 < cU {
		goto cs
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cT)+uint32(_consts[62]))))
	i7 = pw + eN
x:
	T = aT
	t = i7 + 3
	aI = fn
k:
	aX = base.I32_extend16_s(gD + gE)
	if 0 < i {
		goto ct
	}
	hL = bM
cu:
	gK = base.B2i32(i < k)
	if i < k {
		i8 = i
		goto y
	}
	py = base.B2i32(base.I32_extend16_s(J) < base.I32_extend16_s(t))
	if base.I32_extend16_s(J) < base.I32_extend16_s(t) {
		W = h
		X = j
		Y = py
		Z = gK
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = hL
		aL = aS
		goto a
	}
	lO = 65535
	if t&lO != J&lO {
		i8 = O
		goto y
	}
	if base.I32_extend16_s(aN) <= base.I32_extend16_s(T) {
		W = h
		X = j
		Y = O
		Z = gK
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = hL
		aL = aS
		goto a
	}
	i8 = O
y:
	aY = l + i8<<5
	dJ = gK
	bF = gK + i
	cx = hL
l:
	rS = *(*int64)(unsafe.Add(a, uint32(V)+8))
	rT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = rS | rT
	*(*uint8)(unsafe.Add(a, uint32(aY)+22)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(aY)+20)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(aY)+18)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(aX)
	rU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = rU
	lS = 0
	lT = base.B2i32(o == lS)
	if lT == lS {
		goto cv
	}
	lW = lT
	ja = T
cw:
	pK = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(o+pK))) = V
	pL = base.B2i32(bF < k)
	if bF < k {
		W = h
		X = j
		Y = pL
		Z = dJ
		aa = lW
		ab = ja
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = bF
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = cx
		aL = aS
		goto a
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(l)+18)))
	lX = 0
	lY = base.B2i32(2 <= uint32(k))
	if lY == lX {
		goto cx
	}
	lZ = 0
	cF = A
	jd = lZ
	gO = lZ
	eP = jc
	gP = jb
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*int16)(unsafe.Add(a, uint32(cF-34))))
	if base.I32_extend16_s(eP) < je {
		goto cz
	}
	l2 = 65535
	if je&l2 != eP&l2 {
		gQ = jd
		cV = eP
		eQ = gP
		goto z
	}
	l3 = int32(*(*int16)(unsafe.Add(a, uint32(cF-32))))
	if l3 <= base.I32_extend16_s(gP) {
		gQ = jd
		cV = eP
		eQ = gP
		goto z
	}
	l4 = l3
cA:
	gQ = gO + 1
	cV = je
	eQ = l4
z:
	l5 = 2
	eR = gO + l5
	gR = int32(*(*int16)(unsafe.Add(a, uint32(cF-l5))))
	l6 = base.B2i32(base.I32_extend16_s(cV) < gR)
	if l6 == 0 {
		goto cB
	}
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	l7 = l6
	l8 = pO
cC:
	gU = eR
	bU = gR
	bV = l8
	eS = l7
A:
	dK = cF - -64
	if eR != y {
		cF = dK
		jd = gU
		gO = eR
		eP = bU
		gP = bV
		goto cy
	}
	pP = base.B2i32(s == 0)
	if s == 0 {
		ji = dK
		jj = eR
		jk = pP
		goto q
	}
	l9 = gO + 3
	eT = int32(*(*int16)(unsafe.Add(a, uint32(dK-34))))
	ma = base.B2i32(base.I32_extend16_s(bU) < eT)
	if ma == 0 {
		goto cD
	}
	mc = dK - 32
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(mc))))
	W = h
	X = j
	Y = mc
	Z = eR
	aa = bU
	ab = ma
	ac = bV
	ad = g
	ae = F
	af = l
	ag = G
	ah = eS
	ai = n
	aj = H
	ak = I
	al = eT
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = pQ
	at = N
	au = l9
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
w:
	T = aT - 2
	t = aT
	aI = cK
	goto k
cp:
	pp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+20))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	gH = base.I32_div_s(pr+59, int32(30))
	hE = base.I64_extend_i32_s(gH)
	if 8 <= uint32(gH) {
		goto cE
	}
	if uint32(gH) < 2 {
		ny = hE
		ln = 0
		goto cF
	}
	ll = 40
	jM = hE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = jM << 1
	lm = ll - 10
	if uint64(jM) < 4 {
		ll = lm
		jM = nx
		goto cG
	}
	i2 = lm
	hG = nx
B:
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hG)&7<<1)+uint32(_consts[63]))))
	ny = hG
	ln = ps + i2 - 10
cF:
	lo = ln + j
	if S != 0 {
		goto cH
	}
	i5 = lo
	nD = ny
cI:
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+40)))
	if lx&16384 != 0 {
		goto cJ
	}
	if int32(uint32(lx&256)>>8) != 0 {
		goto cK
	}
	lB = j
cL:
	if z != 0 {
		goto cM
	}
	lC = j
cN:
	lD = i5
	gJ = lC
cO:
	if 11 <= base.I32_extend16_s(gJ) {
		goto cP
	}
	nH = nD
	lK = 0
cQ:
	lL = lK + lD
	*(*uint16)(unsafe.Add(a, uint32(le))) = uint16(lL)
	eN = lL
	fn = nH
	goto cq
cE:
	lg = 40
	if 256 <= uint32(gH) {
		goto cR
	}
	i1 = lg
	hF = hE
cS:
	if uint64(hF) < 16 {
		i2 = i1
		hG = hF
		goto B
	}
	lj = i1
	jL = hF
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = int64(uint64(jL) >> 1)
	lk = lj + 10
	if 31 < uint64(jL) {
		lj = lk
		jL = nw
		goto cT
	}
	i2 = lk
	hG = nw
	goto B
cR:
	lh = lg
	jK = hE
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = int64(uint64(jK) >> 4)
	li = lh + 40
	if 4095 < uint64(jK) {
		lh = li
		jK = nv
		goto cU
	}
	i1 = li
	hF = nv
	goto cS
cH:
	gI = base.I32_div_s((q-S)*100, q)
	hH = base.I64_extend_i32_s(gI)
	if 8 <= uint32(gI) {
		goto cV
	}
	if uint32(gI) < 2 {
		nC = hH
		lw = 65470
		goto cW
	}
	lu = 40
	jP = hH
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = jP << 1
	lv = lu - 10
	if uint64(jP) < 4 {
		lu = lv
		jP = nB
		goto cX
	}
	i4 = lv
	hJ = nB
C:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hJ)&7<<1)+uint32(_consts[63]))))
	nC = hJ
	lw = pt + i4 - 76
cW:
	i5 = lw + lo
	nD = nC
	goto cI
cV:
	lp = 40
	if 256 <= uint32(gI) {
		goto cY
	}
	i3 = lp
	hI = hH
cZ:
	if uint64(hI) < 16 {
		i4 = i3
		hJ = hI
		goto C
	}
	ls = i3
	jO = hI
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = int64(uint64(jO) >> 1)
	lt = ls + 10
	if 31 < uint64(jO) {
		ls = lt
		jO = nA
		goto c0
	}
	i4 = lt
	hJ = nA
	goto C
cY:
	lq = lp
	jN = hH
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int64(uint64(jN) >> 4)
	lr = lq + 40
	if 4095 < uint64(jN) {
		lq = lr
		jN = nz
		goto c1
	}
	i3 = lr
	hI = nz
	goto cZ
cJ:
	if S != 0 {
		goto c2
	}
	ly = 10
c3:
	lz = int32(*(*int16)(unsafe.Add(a, uint32(h)+42)))
	if lz < j {
		goto c4
	}
	lA = j
c5:
	lD = i5 + ly
	gJ = lA
	goto cO
c2:
	ly = 16
	goto c3
c4:
	lA = lz
	goto c5
cK:
	lB = x
	goto cL
cM:
	lC = lB
	goto cN
cP:
	nE = base.I64_extend_i32_u(gJ) & 65535
	lE = 40
	if 256 <= uint32(gJ&65535) {
		goto c6
	}
	i6 = lE
	hK = nE
c7:
	if 16 <= uint64(hK) {
		goto c8
	}
	lJ = i6
	jS = hK
c9:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(jS)&7<<1)+uint32(_consts[63]))))
	nH = jS
	lK = pu + lJ - 43
	goto cQ
c6:
	lF = lE
	jQ = nE
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int64(uint64(jQ) >> 4)
	lG = lF + 40
	if 4095 < uint64(jQ) {
		lF = lG
		jQ = nF
		goto da
	}
	i6 = lG
	hK = nF
	goto c7
c8:
	lH = i6
	jR = hK
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = lH + 10
	nG = int64(uint64(jR) >> 1)
	if 31 < uint64(jR) {
		lH = lI
		jR = nG
		goto db
	}
	lJ = lI
	jS = nG
	goto c9
cr:
	if cU+49 < cT {
		i7 = aT
		goto x
	}
	if !(cU+31 < cT) {
		pv = int32(*(*uint8)(unsafe.Add(a, uint32(cT-cU)+uint32(_consts[62]))))
		T = aT
		t = aT + pv + 3
		aI = fn
		goto k
	}
	T = aT
	t = aT + 4
	aI = fn
	goto k
cs:
	T = aT
	t = eN + 4
	aI = fn
	goto k
D:
	gL = int32(*(*int16)(unsafe.Add(a, uint32(U+18))))
	if gL < base.I32_extend16_s(t) {
		W = h
		X = j
		Y = U
		Z = gL
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	gM = 65535
	pz = base.B2i32(gL&gM != t&gM)
	if gL&gM != t&gM {
		aY = U
		dJ = pz
		bF = i
		cx = bN
		goto l
	}
	gN = int32(*(*int16)(unsafe.Add(a, uint32(U+16))))
	if gN < aX {
		W = h
		X = j
		Y = U
		Z = gN
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	pA = base.B2i32(gN != aX)
	if gN != aX {
		aY = U
		dJ = pA
		bF = i
		cx = bN
		goto l
	}
	i9 = U + 20
	pB = int32(*(*int16)(unsafe.Add(a, uint32(i9))))
	if pB < base.I32_extend16_s(T) {
		W = h
		X = j
		Y = U
		Z = i9
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(i9))))
	pC = base.B2i32(lP != T&65535)
	if lP != T&65535 {
		aY = U
		dJ = pC
		bF = i
		cx = bN
		goto l
	}
	pD = *(*int32)(unsafe.Add(a, uint32(U+24)))
	lQ = *(*int32)(unsafe.Add(a, uint32(o+pD)))
	lR = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+41)))
	if pE&2 == 0 {
		eO = lR
		goto E
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+41)))
	if pF&2 == 0 {
		eO = lR
		goto E
	}
	pG = *(*int32)(unsafe.Add(a, uint32(V)+32))
	pH = int32(*(*int16)(unsafe.Add(a, uint32(pG)+48)))
	pI = *(*int32)(unsafe.Add(a, uint32(lQ)+32))
	pJ = int32(*(*int16)(unsafe.Add(a, uint32(pI)+48)))
	eO = base.B2i32(pJ <= pH)
E:
	if eO != 0 {
		W = h
		X = j
		Y = U
		Z = eO
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	aY = U
	dJ = eO
	bF = i
	cx = bN
	goto l
ct:
	bN = bM | aS
	U = l
	lM = i
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = *(*int64)(unsafe.Add(a, uint32(U)))
	if rR == bN {
		goto dd
	}
de:
	lN = lM - 1
	if lN != 0 {
		U = U + 32
		lM = lN
		goto dc
	}
	hL = bN
	goto cu
dd:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(U+22))))
	if 0 <= base.I32_extend8_s(px^S) {
		goto D
	}
	if w != 0 {
		goto D
	}
	goto de
cv:
	lU = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	lV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	base.MemoryCopy(m, lU, lV, o)
	lW = lU
	ja = lV
	goto cw
cx:
	W = h
	X = j
	Y = lY
	Z = dJ
	aa = jc
	ab = ja
	ac = jb
	ad = g
	ae = F
	af = l
	ag = G
	ah = aX
	ai = n
	aj = H
	ak = I
	al = jc
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = jb
	at = N
	au = lX
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
cz:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(cF-32))))
	l4 = pM
	goto cA
cB:
	gS = 65535
	pN = base.B2i32(cV&gS != gR&gS)
	if cV&gS != gR&gS {
		gU = gQ
		bU = cV
		bV = eQ
		eS = pN
		goto A
	}
	gT = int32(*(*int16)(unsafe.Add(a, uint32(cF))))
	if gT <= base.I32_extend16_s(eQ) {
		gU = gQ
		bU = cV
		bV = eQ
		eS = gT
		goto A
	}
	l7 = gT
	l8 = gT
	goto cC
q:
	md = ji
	me = jj
	mf = bU
	mg = jk
	mh = bV
	mi = eS
	mj = bU
	mk = bF
	ml = bV
	mm = gU
	nI = aI
	nJ = cx
	goto cc
cD:
	jf = 65535
	eU = bU & jf
	jg = base.B2i32(eU != eT&jf)
	if eU != eT&jf {
		ji = dK
		jj = eU
		jk = jg
		goto q
	}
	jh = int32(*(*int16)(unsafe.Add(a, uint32(dK-32))))
	mb = base.B2i32(jh <= base.I32_extend16_s(bV))
	if jh <= base.I32_extend16_s(bV) {
		ji = mb
		jj = eU
		jk = jg
		goto q
	}
	W = h
	X = j
	Y = mb
	Z = eU
	aa = bU
	ab = jg
	ac = bV
	ad = g
	ae = F
	af = l
	ag = G
	ah = eS
	ai = n
	aj = H
	ak = I
	al = eT
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = jh
	at = N
	au = l9
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
cd:
	jl = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if jl != 0 {
		h = W
		j = X
		k6 = Y
		V = jl
		eH = Z
		gB = aa
		eI = ab
		eJ = ac
		g = ad
		F = ae
		l = af
		G = ag
		dH = ah
		n = ai
		H = aj
		I = ak
		J = al
		i = am
		K = an
		q = ao
		k = ap
		v = aq
		L = ar
		aN = as
		N = at
		O = au
		o = av
		P = aw
		w = ax
		Q = ay
		x = az
		y = aA
		s = aB
		z = aC
		R = aD
		A = aE
		B = aF
		cK = aJ
		nt = aK
		jJ = aL
		goto bY
	}
	mn = jl
	goto ce
ad:
	mp = jn + 32
	gX = jo + 1
	mq = base.B2i32(gX != eY)
	if gX != eY {
		gz = bW
		iq = dL
		k2 = mq
		k3 = jm
		ir = eV
		is = dM
		it = dN
		iu = dO
		iv = mp
		iw = dP
		ix = bX
		iy = bG
		iz = eW
		iA = dQ
		iB = eX
		iC = dR
		iD = dS
		iE = bY
		iF = dT
		iG = dU
		iH = dV
		iI = dW
		iJ = gV
		iK = dX
		iL = gW
		iM = dY
		iN = dZ
		iO = eY
		iP = d0
		iQ = gX
		iR = d1
		iS = d2
		iT = d3
		iU = d4
		iV = d5
		iW = d6
		iX = d7
		jG = ej
		jH = ek
		jI = el
		goto W
	}
	mr = mq
	gY = mp
	eZ = gX
	goto ae
af:
	ms = 1
	mt = gW - ms
	gZ = gV + ms
	mu = base.B2i32(gZ != bG)
	if gZ != bG {
		kM = bW
		f5 = dL
		kN = mu
		cE = eX
		f6 = eV
		f7 = dM
		f8 = dN
		f9 = dO
		ga = gY
		gb = dP
		kO = bX
		dG = bG
		gc = eW
		gd = dQ
		eE = bX
		ge = dR
		gf = dS
		gg = bY
		gh = dT
		gi = dU
		gj = dV
		gk = dW
		bT = gZ
		gl = dX
		gm = mt
		gn = dY
		gp = dZ
		eF = bY
		gq = d0
		gr = eZ
		gs = d1
		gt = d2
		gu = d3
		gv = d4
		eG = d5
		gw = d6
		gx = d7
		hB = ej
		hC = ek
		hD = el
		goto T
	}
	jp = mu
	jq = eX
	g0 = bX
	g1 = gZ
	g2 = mt
	g3 = bY
	goto ag
ah:
	if bY == 0 {
		fc = bW
		cY = dL
		cZ = jp
		fd = jq
		c0 = eV
		c1 = dM
		c2 = dN
		c3 = dO
		c4 = gY
		E = dP
		c5 = bX
		c6 = bG
		c7 = eW
		bH = dQ
		c8 = g0
		c9 = dR
		da = dS
		db = bY
		cu = dT
		dc = dU
		dd = dV
		de = dW
		df = g1
		dg = dX
		dh = g2
		di = dY
		dj = dZ
		dk = g3
		dl = d0
		dm = eZ
		dn = d1
		do = d2
		dp = d3
		dq = d4
		dr = d5
		ds = d6
		dt = d7
		du = ej
		dv = ek
		dw = el
		goto m
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	mv = 0
	if bG != 1 {
		goto df
	}
	g9 = mv
	mD = dM
	mE = dN
	mF = dO
	mG = d0
dg:
	ha = bW + 760 + g9*104
	mH = *(*int32)(unsafe.Add(a, uint32(g4+g9<<2)))
	*(*int32)(unsafe.Add(a, uint32(ha)+88)) = mH
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ha)+68)) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(e0+mI*48)+24))
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = mJ
	mK = mJ
	mL = ha
	mM = g9
	mN = mD
	mO = mE
	mP = mF
	mQ = e0
	mR = g4
	mS = mG
	goto ai
df:
	g5 = bG & 1
	g6 = bG & 254
	g7 = g4
	cG = bW
	mw = mv
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(cG+848))) = mx
	my = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cG+828))) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(g7+4)))
	*(*int32)(unsafe.Add(a, uint32(cG+952))) = mz
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cG+932))) = uint8(g8)
	mA = 48
	pV = *(*int32)(unsafe.Add(a, uint32(e0+my*mA)+24))
	*(*int32)(unsafe.Add(a, uint32(cG+764))) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(e0+g8*mA)+24))
	*(*int32)(unsafe.Add(a, uint32(cG+868))) = pW
	mB = cG + 208
	e1 = mw + 2
	mC = base.B2i32(g6 != e1)
	if g6 != e1 {
		g7 = g7 + 8
		cG = mB
		mw = e1
		goto dh
	}
	pX = base.B2i32(g5 == 0)
	if g5 == 0 {
		f = bW
		d8 = dL
		jr = pX
		d9 = mB
		e2 = e1
		ea = mC
		bZ = g8
		b0 = g6
		hb = e0
		r = dP
		u = bX
		C = bG
		b1 = g4
		p = dQ
		b2 = g0
		b3 = dR
		b4 = dS
		b5 = bY
		bK = dT
		b6 = dU
		b7 = dV
		b8 = dW
		b9 = g1
		ca = dX
		cb = g2
		cc = dY
		cd = dZ
		ce = g3
		cf = g5
		cg = eZ
		ch = d1
		ci = d2
		cj = d3
		ck = d4
		cl = d5
		cm = d6
		cn = d7
		cy = ej
		cz = ek
		cA = el
		goto r
	}
	g9 = e1
	mD = mC
	mE = g8
	mF = g6
	mG = g5
	goto dg
aj:
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	eb = base.B2i32(pZ&384 != 256)
	goto ak
al:
	if eb != 0 {
		e5 = d8
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	p1 = base.B2i32(d8 == 0)
	if d8 == 0 {
		e5 = p1
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	if mT != 0 {
		e5 = mT
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	mU = C - 1
	p2 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+mU<<2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hc = p4
	hd = mU & 65535
	e3 = p3
	e4 = p + 8
	goto am
an:
	m.StepsLeft = b - 1
	p6 = Fn2554(m, f, hc, u, 128, hd, e3, e4)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		aZ = f
		a0 = hc
		a1 = hd
		a2 = e3
		a3 = e2
		a4 = e4
		a5 = bZ
		a6 = b0
		a7 = hb
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 2
		goto b
	}
	he = p6
	goto ao
ap:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(p9)))
	mV = base.B2i32(hf != he)
	if hf != he {
		e5 = mV
		ec = hf
		e6 = e3
		bL = e4
		goto h
	}
	qa = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(qa)
	mW = mV
	mX = hf
	goto aq
ar:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	qc = mY & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(qc)
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hg = base.B2i32(mZ == 0)
	aO = mZ
	cW = mY
	goto as
at:
	if hg != 0 {
		cp = hg
		cq = ec
		ef = aO
		cr = e2
		cs = bL
		ct = cW
		goto f
	}
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(u)+22)))
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(m0)
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	js = base.B2i32(m1&128 == 0)
	aU = m1
	co = m0
	goto au
av:
	if js != 0 {
		rV = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+72)) = rV
		hh = base.B2i32(0 < co)
		goto aw
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	m3 = base.B2i32(co != m2)
	if co != m2 {
		aV = m3
		aP = aU
		D = aO
		aG = co
		aW = bL
		aH = cW
		goto c
	}
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(qf)
	aV = m3
	aP = aU
	D = aO
	aG = co
	aW = bL
	aH = cW
	goto c
ax:
	if hh != 0 {
		m9 = hh
		cX = co
		e9 = bL
		ee = cW
		goto aC
	}
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(jt)
	qh = base.B2i32(C == jt)
	if C == jt {
		aV = qh
		aP = aU
		D = aO
		aG = co
		aW = bL
		aH = cW
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hi = C - 1
	hj = *(*int32)(unsafe.Add(a, uint32(qi+hi<<2)))
	ed = *(*int32)(unsafe.Add(a, uint32(hj)+40))
	m4 = ed & 4096
	if m4 != 0 {
		aV = m4
		aP = aU
		D = aO
		aG = ed
		aW = hj
		aH = hi
		goto c
	}
	hk = 260
	qj = base.B2i32(ed&hk == hk)
	if ed&hk == hk {
		aV = qj
		aP = aU
		D = aO
		aG = ed
		aW = hj
		aH = hi
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	hl = p + 8
	hm = ed
	e7 = hj
	e8 = hi
	goto ay
az:
	m.StepsLeft = b - 1
	ql = Fn2554(m, f, aO, u, 2048, e8, e7, hl)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		aZ = f
		a0 = hl
		a1 = aU
		a2 = aO
		a3 = hm
		a4 = e7
		a5 = bZ
		a6 = b0
		a7 = e8
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 3
		goto b
	}
	ju = ql
	goto aA
aB:
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = base.B2i32(qo != ju)
	if m6 == 0 {
		goto di
	}
	m8 = m6
dj:
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	aV = m8
	aP = qq
	D = m5
	aG = hm
	aW = e7
	aH = e8
	goto c
di:
	rW = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = rW
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	m7 = qp | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(m7)
	m8 = m7
	goto dj
aD:
	qs = base.B2i32(cX != 1)
	if cX != 1 {
		aV = qs
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	qt = base.B2i32(aU&3 == 0)
	if aU&3 == 0 {
		aV = qt
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	qu = base.B2i32(C == 0)
	if C == 0 {
		aV = qu
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	na = ee | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(na)
	nb = na
	goto aE
aF:
	if aP&512 == 0 {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	if C == 0 {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	qw = *(*int32)(unsafe.Add(a, uint32(D)))
	qx = int32(*(*int8)(unsafe.Add(a, uint32(f)+45)))
	if qw != qx {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(u)+24))
	nc = C - 1
	qz = *(*int32)(unsafe.Add(a, uint32(qy+nc<<2)))
	hn = qz
	fa = nc
	fb = p + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	qB = Fn2554(m, f, D, u, 0, fa, hn, fb)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		aZ = f
		a0 = hn
		a1 = fa
		a2 = D
		a3 = aG
		a4 = fb
		a5 = bZ
		a6 = b0
		a7 = aH
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 4
		goto b
	}
	ho = qB
	goto aI
aJ:
	qE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	if qF != ho {
		cp = ho
		cq = fa
		ef = D
		cr = aG
		cs = fb
		ct = aH
		goto f
	}
	rX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = rX
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	qH = qG | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(qH)
	goto aK
aL:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(qJ)
	nd = *(*int32)(unsafe.Add(a, uint32(bK)))
	hp = base.B2i32(nd == 0)
	aQ = nd
	goto aM
aN:
	if hp != 0 {
		jw = hp
		goto s
	}
	qL = *(*int32)(unsafe.Add(a, uint32(aQ)+380))
	if uint32(qL) <= uint32(r) {
		goto dk
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aQ)+372))
	if uint32(qM) <= uint32(r) {
		goto dl
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aQ)+376))
	if !(uint32(r) < uint32(qO)) {
		qP = *(*int32)(unsafe.Add(a, uint32(aQ)+360))
		*(*int32)(unsafe.Add(a, uint32(r))) = qP
		*(*int32)(unsafe.Add(a, uint32(aQ)+360)) = r
		cv = p
		goto d
	}
dk:
	ne = *(*int32)(unsafe.Add(a, uint32(aQ)+552))
	nf = base.B2i32(ne == 0)
	if ne == 0 {
		jw = nf
		goto s
	}
	jv = nf
	goto aO
dl:
	qN = *(*int32)(unsafe.Add(a, uint32(aQ)+368))
	*(*int32)(unsafe.Add(a, uint32(r))) = qN
	*(*int32)(unsafe.Add(a, uint32(aQ)+368)) = r
	cv = p
	goto d
aP:
	m.StepsLeft = b - 1
	Fn1662(m, aQ, r)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		aZ = jv
		a0 = cp
		a1 = cq
		a2 = aQ
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 5
		goto b
	}
	goto aQ
aR:
	qU = *(*int32)(unsafe.Add(a, _consts[64]))
	hq = base.B2i32(qU == 0)
	goto aS
aT:
	if hq != 0 {
		ni = hq
		jy = aQ
		goto aZ
	}
	qW = *(*int32)(unsafe.Add(a, _consts[65]))
	hr = qW
	goto aU
aV:
	m.StepsLeft = b - 1
	qY = m.T0[hr].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		aZ = hr
		a0 = cp
		a1 = cq
		a2 = aQ
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 6
		goto b
	}
	jx = qY
	goto aW
aX:
	q1 = 18698216
	q2 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = q2 - jx
	q3 = 18698252
	q4 = *(*int32)(unsafe.Add(a, _consts[67]))
	ng = q4 - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = ng
	nh = ng
	goto aY
a0:
	q6 = *(*int32)(unsafe.Add(a, _consts[68]))
	hs = q6
	goto a1
a2:
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		aZ = hs
		a0 = cp
		a1 = cq
		a2 = jy
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 7
		goto b
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1724(m, cu, 16837966, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		aZ = fc
		a0 = cY
		a1 = cZ
		a2 = fd
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 8
		goto b
	}
	goto a5
a6:
	nj = *(*int32)(unsafe.Add(a, uint32(cu)))
	ht = base.B2i32(nj == 0)
	aR = nj
	goto a7
a8:
	if ht != 0 {
		jA = ht
		goto t
	}
	re = *(*int32)(unsafe.Add(a, uint32(aR)+380))
	if uint32(re) <= uint32(E) {
		goto dm
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aR)+372))
	if uint32(rf) <= uint32(E) {
		goto dn
	}
	rh = *(*int32)(unsafe.Add(a, uint32(aR)+376))
	if !(uint32(E) < uint32(rh)) {
		ri = *(*int32)(unsafe.Add(a, uint32(aR)+360))
		*(*int32)(unsafe.Add(a, uint32(E))) = ri
		*(*int32)(unsafe.Add(a, uint32(aR)+360)) = E
		cv = bH
		goto d
	}
dm:
	nk = *(*int32)(unsafe.Add(a, uint32(aR)+552))
	nl = base.B2i32(nk == 0)
	if nk == 0 {
		jA = nl
		goto t
	}
	jz = nl
	goto a9
dn:
	rg = *(*int32)(unsafe.Add(a, uint32(aR)+368))
	*(*int32)(unsafe.Add(a, uint32(E))) = rg
	*(*int32)(unsafe.Add(a, uint32(aR)+368)) = E
	cv = bH
	goto d
ba:
	m.StepsLeft = b - 1
	Fn1662(m, aR, E)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		aZ = jz
		a0 = cY
		a1 = cZ
		a2 = aR
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 9
		goto b
	}
	goto bb
bc:
	rn = *(*int32)(unsafe.Add(a, _consts[64]))
	hu = base.B2i32(rn == 0)
	goto bd
be:
	if hu != 0 {
		no = hu
		np = aR
		goto bk
	}
	rp = *(*int32)(unsafe.Add(a, _consts[65]))
	hv = rp
	goto bf
bg:
	m.StepsLeft = b - 1
	rr = m.T0[hv].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		aZ = hv
		a0 = cY
		a1 = cZ
		a2 = aR
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 10
		goto b
	}
	jB = rr
	goto bh
bi:
	ru = 18698216
	rv = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = rv - jB
	rw = 18698252
	rx = *(*int32)(unsafe.Add(a, _consts[67]))
	nm = rx - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = nm
	nn = nm
	goto bj
bl:
	rz = *(*int32)(unsafe.Add(a, _consts[68]))
	jC = rz
	goto bm
bn:
	m.StepsLeft = b - 1
	m.T0[jC].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		aZ = jC
		a0 = cY
		a1 = cZ
		a2 = np
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 11
		goto b
	}
	goto bo
bp:
	m.G0 = cv + 16
	goto bq
}
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, k8, k9, la, lb, lc, I, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, d, k, F int32
	var ac, dj, am, aF, dk, gv, gw, gx, cg, ch, dl, dm, gy, e, f, g int32
	var h, gz, i, lz, lA, lB, lC, lD, lE, lF, l, lG, gA, gB, gC, lH int32
	var b, dn, ad, a1, eG, lI, lJ, ci, lK, gD, lL, gE, eH, lM, lN, eI int32
	var lO, gF, lP, gG, cj, gH, gI, gJ, gK, gL, ck, lQ, lR, lS, gM, gN int32
	var lT, gO, gP, do, ay, dp, a2, lU, lV, gQ, lW, eJ, lX, gR, lY, bu int32
	var bv, cl, lZ, gS, l8, l9, ma, eK, mb, dq, mc, gT, bw, gU, gV, gW int32
	var gX, gY, md, eL, me, mf, mg, gZ, mh, mi, mj, dr, cm, cn, a3, mk int32
	var g0, ml, mm, mn, eM, mo, ds, mp, g1, bx, g2, g3, g4, dt, mq, g5 int32
	var mr, by, co, ms, g6, mt, g7, mu, mv, eN, mw, eO, mx, g8, cp, g9 int32
	var ha, hb, eP, eQ, du, at, au, av, j, my, mz, mA, eR, eS, mB, hc int32
	var bz, dv, mC, hd, mD, bA, cq, mE, he, mF, hf, mG, mH, eT, mI, eU int32
	var mJ, hg, hh, bB, hi, hj, eV, az, aA, mK, mL, aB, mM, eW, mN, hk int32
	var hl, hm, hn, ho, mO, hp, hq, hr, mP, hs, ht, mQ, mR, hu, mS, mT int32
	var ag, ak, cr, bC, an, cs, aw, mU, hv, mV, mW, mX, eX, mY, eY, mZ int32
	var hw, bD, hx, hy, eZ, e0, e1, m0, m1, dw, m2, m3, m4, hz, m5, dx int32
	var bE, bF, bG, ct, m6, hA, m7, e2, m8, m9, na, nb, nc, a4, nd, ne int32
	var nf, ng, nh, ni, nj, aG, dy, dz, dA, dB, e3, hB, nk, nl, nm, nn int32
	var no, np, nq, hC, nr, ns, hD, nt, dC, hE, hF, nu, hG, nv, nw, e4 int32
	var nx, dD, ny, nz, a5, e5, e6, nA, nB, nC, nD, hH, nE, nF, nG, nH int32
	var nI, nJ, nK, a6, nL, nM, nN, hI, nO, e7, nP, dE, nQ, hJ, bH, hK int32
	var hL, e8, e9, aR, aS, aT, nR, hM, nS, dF, cu, nT, hN, nU, nV, nW int32
	var fa, nX, dG, nY, hO, bI, hP, hQ, hR, hS, hT, nZ, hU, n0, dH, cv int32
	var n1, hV, n2, n3, n4, fb, n5, dI, n6, hW, bJ, hX, hY, hZ, cw, n7 int32
	var h0, n8, n9, fc, oa, ob, dJ, oc, h1, h2, h3, fd, cx, cy, cz, cA int32
	var cB, cC, cD, od, oe, h4, of, cE, bK, bL, og, h5, oh, h6, oi, oj int32
	var fe, ok, dK, ol, om, cF, h7, ai, ax, a7, h8, h9, ia, ff, fg, ib int32
	var aH, on, ic, oo, id, ie, op, ig, oq, or, os, al, cG, dL, dM, ot int32
	var ou, ov, ih, ow, ox, oy, ii, oz, oA, dN, aC, aD, aE, cH, oB, ij int32
	var oC, fh, oD, oE, oF, oG, oH, a8, oI, oJ, oK, oL, oM, oN, oO, aI int32
	var dO, dP, dQ, dR, fi, ik, oP, oQ, oR, oS, oT, oU, oV, il, oW, oX int32
	var im, oY, dS, in, io, oZ, ip, o0, o1, fj, o2, dT, o3, o4, a9, fk int32
	var fl, o5, o6, o7, o8, iq, o9, pa, pb, pc, pd, pe, pf, ba, pg, ph int32
	var pi, ir, pj, fm, pk, dU, pl, is, bM, it, iu, iv, bb, pm, iw, dV int32
	var aU, pn, po, pp, dW, cI, pq, fn, pr, ps, pt, pu, pv, bc, pw, px int32
	var py, pz, pA, pB, pC, bd, dX, dY, dZ, d0, d1, fo, pD, pE, pF, pG int32
	var pH, pI, pJ, ix, pK, pL, iy, pM, cJ, iz, iA, pN, iB, pO, pP, fp int32
	var pQ, fq, pR, pS, be, pT, pU, pV, pW, pX, pY, pZ, p0, bf, p1, p2 int32
	var p3, fr, p4, fs, p5, bN, p6, p7, p8, p9, qa, bg, qb, qc, qd, qe int32
	var qf, qg, qh, bh, ft, d2, cK, iC, iD, fu, qi, qj, qk, ql, qm, qn int32
	var qo, fv, qp, qq, iE, qr, fw, d3, qs, qt, d4, qu, iF, qv, qw, fx int32
	var qx, qy, iG, qz, d5, fy, fz, qA, qB, iH, qC, qD, qE, iI, iJ, iK int32
	var iL, iM, qF, qG, qH, qI, qJ, qK, bi, qL, qM, qN, qO, iN, cL, qP int32
	var qQ, d6, qR, iO, iP, fA, d7, fB, iQ, iR, iS, cM, cN, cO, cP, qS int32
	var qT, qU, fC, qV, iT, qW, cQ, bj, bk, bl, bm, bO, qX, iU, qY, qZ int32
	var q0, fD, q1, d8, q2, q3, bP, ao, cR, bn, iV, iW, iX, bQ, iY, bR int32
	var bS, q4, bT, iZ, i0, q5, i1, i2, q6, i3, i4, i5, cS, i6, i7, i8 int32
	var fE, q7, i9, q8, cT, cU, aV, aW, cV, aX, q9, ja, ra, rb, rc, fF int32
	var rd, d9, re, jb, rf, bU, jc, jd, je, cW, rg, rh, jf, ri, cX, bV int32
	var bW, rj, jg, rk, jh, rl, rm, fG, rn, ea, ro, rp, cY, ae, bX, aY int32
	var ji, jj, fH, bY, jk, jl, jm, rq, eb, cZ, bZ, ec, jn, jo, fI, jp int32
	var fJ, jq, fK, ed, rr, jr, js, jt, ju, rs, jv, rt, fL, fM, ee, ru int32
	var jw, b0, jx, jy, jz, jA, fN, jB, jC, jD, jE, jF, ef, jG, jH, c0 int32
	var c1, c2, c3, c4, c5, rv, rw, jI, rx, ry, eg, bo, b1, bp, rz, jJ int32
	var rA, rB, rC, fO, rD, eh, rE, rF, b2, jK, c6, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, rG, f0, jL, jM, jN, jO, jP, jQ, Y, aJ int32
	var c7, f1, f2, G, f3, aZ, af, aa, ah, bq, ap, rH, rI, rJ, jR, rK int32
	var jS, aK, ei, b3, aq, ar, as, rL, jT, rM, rN, rO, f4, rP, ej, rQ int32
	var rR, b4, jU, f5, rS, rT, ek, rU, jV, rV, c8, b5, c9, rW, jW, rX int32
	var rY, rZ, f6, r0, f7, r1, jX, b6, jY, jZ, j0, f8, el, em, r2, en int32
	var r3, j1, j2, j3, da, b7, j4, eo, j5, r4, j6, r5, r6, r7, ep, b8 int32
	var db, r8, j7, r9, sa, sb, f9, sc, eq, sd, j8, b9, j9, ka, kb, ga int32
	var gb, se, kc, kd, ke, gc, kf, kg, kh, ki, aL, aM, aN, aO, aP, sf int32
	var kj, sg, er, dc, sh, kk, si, sj, sk, gd, sl, es, sm, kl, ca, km int32
	var kn, ko, kp, kq, sn, kr, so, et, dd, sp, ks, sq, sr, ss, ge, st int32
	var eu, su, kt, cb, ku, kv, kw, a0, sv, sw, kx, sx, ev, ky, kz, sy int32
	var gf, sz, sA, sB, sC, sD, br, sE, sF, sG, sH, sI, sJ, sK, aQ, ew int32
	var ex, ey, ez, gg, kA, sL, sM, sN, sO, sP, sQ, sR, kB, sS, sT, kC int32
	var sU, eA, kD, kE, sV, kF, sW, sX, gh, sY, eB, sZ, s0, bs, gi, gj int32
	var s1, s2, s3, s4, kG, s5, s6, s7, s8, s9, ta, tb, bt, tc, td, te int32
	var kH, tf, gk, tg, eC, th, ti, cc, kI, kJ, tj, gl, tk, tl, eD, tm int32
	var kK, kL, kM, kN, kO, ab, Z, J, H, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, tn, kP, cd, eE, to, kQ, tp, de, ce, tq, kR int32
	var tr, ts, tt, gm, tu, gn, tv, kS, cf, kT, kU, kV, gp, gq, gr, tw int32
	var kW, gs, tx, ty, df, dg, dh, tz, kX, tA, tB, tC, tD, tE, tF, kY int32
	var kZ, k0, k1, di, gt, tG, tH, tI, k2, k3, tJ, k4, tK, tL, k5, tM int32
	var gu, tN, tO, eF, tP, k6, k7, tQ, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, tR, tS, tT, tU, tV, tW int32
	var X, tX, tY, tZ int32
	_ = qB
	aj = 0
	k8 = m.G1
	if k8 == 2 {
		goto u
	}
	d = l0
	k = l1
	F = l2
	ac = l3
	dj = l4
	am = l5
	aF = l6
	dk = l7
	gv = aj
	gw = aj
	gx = aj
	cg = aj
	ch = aj
	dl = aj
	dm = aj
	gy = aj
	e = aj
	f = aj
	g = aj
	h = aj
	gz = aj
	i = aj
v:
	lz = m.G1
	if lz == 2 {
		goto w
	}
	l = aj
x:
	lG = m.G1
	if lG == 0 {
		goto y
	}
	b = gv
	dn = gw
	ad = gx
	a1 = gy
	eG = gz
z:
	lI = m.G1
	if lI == 0 {
		goto A
	}
	ci = dn
B:
	lK = m.G1
	if ci != 0 {
		goto C
	}
	gD = 1
D:
	if gD != 0 {
		goto E
	}
	gF = ch
F:
	lP = m.G1
	if lP == 0 {
		goto G
	}
	gH = ci
	gI = cg
	gJ = gF
H:
	gK = gH
	gL = gI
	ck = gJ
I:
	lQ = m.G1
	if lQ == 0 {
		goto J
	}
	do = gK
	ay = gL
	dp = dl
	a2 = dm
K:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(l == 1) != 0 {
		goto L
	}
	eJ = aF
M:
	lX = m.G1
	if lX == 0 {
		goto N
	}
	bu = eJ
	bv = do
	cl = dp
O:
	lZ = m.G1
	if cl != 0 {
		goto P
	}
	gS = 1
Q:
	if gS != 0 {
		goto R
	}
	dq = bu
S:
	mc = m.G1
	if mc == 0 {
		goto T
	}
	gU = bv
	gV = cl
U:
	gW = dq
	gX = gU
	gY = gV
V:
	md = m.G1
	if md == 0 {
		goto W
	}
	dr = gW
	cm = gX
	cn = ck
	a3 = gY
X:
	mk = m.G1
	if cn != 0 {
		goto Y
	}
	g0 = 1
Z:
	if g0 != 0 {
		goto aa
	}
	ds = dr
ab:
	mp = m.G1
	if mp == 0 {
		goto ac
	}
	g2 = ds
	g3 = cn
ad:
	g4 = g2
	dt = g3
ae:
	mq = m.G1
	if mq == 0 {
		goto af
	}
	by = g4
	co = cm
ag:
	ms = m.G1
	if co != 0 {
		goto ah
	}
	g6 = 1
ai:
	if g6 != 0 {
		goto aj
	}
	eO = am
ak:
	mx = m.G1
	if mx == 0 {
		goto al
	}
	ha = by
	hb = co
am:
	eP = eO
	eQ = ha
	du = hb
	at = ay
	au = dt
	av = a3
	j = a2
f:
	my = m.G1
	if my == 0 {
		goto an
	}
	eR = eP
	eS = eQ
ao:
	mB = m.G1
	if mB == 0 {
		goto ap
	}
	bz = eR
	dv = eS
aq:
	mC = m.G1
	if mC == 0 {
		goto ar
	}
	bA = dv
	cq = du
as:
	mE = m.G1
	if cq != 0 {
		goto at
	}
	he = 1
au:
	if he != 0 {
		goto av
	}
	eU = bz
aw:
	mJ = m.G1
	if mJ == 0 {
		goto ax
	}
	hi = bA
	hj = cq
ay:
	eV = eU
	az = hi
	aA = hj
g:
	mK = m.G1
	if mK == 0 {
		goto az
	}
	aB = eV
aA:
	mM = m.G1
	if mM == 0 {
		goto aB
	}
	ag = aB
	ak = az
	cr = aA
	bC = ad
	an = at
	cs = au
	aw = av
aC:
	mU = m.G1
	if cs != 0 {
		goto aD
	}
	hv = 1
aE:
	if hv != 0 {
		goto aF
	}
	eY = cr
aG:
	mZ = m.G1
	if mZ == 0 {
		goto aH
	}
	hx = bC
	hy = cs
aI:
	eZ = eY
	e0 = hx
	e1 = hy
aJ:
	m0 = m.G1
	if m0 == 0 {
		goto aK
	}
	dw = ac
aL:
	m2 = m.G1
	if m2 == 0 {
		goto aM
	}
	dx = F
	bE = dw
	bF = eZ
	bG = e0
	ct = e1
aN:
	m6 = m.G1
	if ct != 0 {
		goto aO
	}
	hA = 1
aP:
	if hA != 0 {
		goto aQ
	}
	dE = dx
aR:
	nQ = m.G1
	if nQ == 0 {
		goto aS
	}
	hK = dE
	hL = ct
aT:
	e8 = hK
	e9 = bE
	aR = bF
	aS = bG
	aT = hL
h:
	nR = m.G1
	if nR == 0 {
		goto aU
	}
	dF = e8
	cu = e9
aV:
	nT = m.G1
	if cu != 0 {
		goto aW
	}
	hN = 1
aX:
	if hN != 0 {
		goto aY
	}
	dG = dF
aZ:
	nY = m.G1
	if nY == 0 {
		goto a0
	}
	hQ = dG
	hR = cu
a1:
	hS = hQ
	hT = hR
a2:
	nZ = m.G1
	if nZ == 0 {
		goto a3
	}
	dH = hS
	cv = hT
a4:
	n1 = m.G1
	if cv != 0 {
		goto a5
	}
	hV = 1
a6:
	if hV != 0 {
		goto a7
	}
	dI = dH
a8:
	n6 = m.G1
	if n6 == 0 {
		goto a9
	}
	hX = dI
	hY = cv
ba:
	hZ = hX
	cw = hY
bb:
	n7 = m.G1
	if n7 == 0 {
		goto bc
	}
	h3 = hZ
	fd = cw
	cx = ag
	cy = ak
	cz = aR
	cA = aS
	cB = an
	cC = aT
	cD = aw
bd:
	od = m.G1
	if od == 0 {
		goto be
	}
	cE = d
	bK = h3
	bL = fd
bf:
	og = m.G1
	if bL != 0 {
		goto bg
	}
	h5 = 1
bh:
	if h5 != 0 {
		goto bi
	}
	dK = cE
bj:
	ol = m.G1
	if ol == 0 {
		goto bk
	}
	ai = dK
	ax = bK
	a7 = bL
	h8 = cx
	h9 = cy
	ia = cz
	ff = cA
	fg = cB
	ib = cC
	aH = cD
bl:
	on = m.G1
	if on == 0 {
		goto bm
	}
	al = h8
	cG = h9
	dL = ia
	dM = ib
bn:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(l == 11) != 0 {
		goto bo
	}
	ih = cG
bp:
	ow = m.G1
	if ow == 0 {
		goto bq
	}
	dN = ih
	aC = dL
	aD = ff
	aE = fg
	cH = dM
br:
	oB = m.G1
	if cH != 0 {
		goto bs
	}
	ij = 1
bt:
	if ij != 0 {
		goto bu
	}
	dU = dN
bv:
	pl = m.G1
	if pl == 0 {
		goto bw
	}
	it = dU
	iu = cH
bx:
	iv = it
	bb = iu
by:
	pm = m.G1
	if pm == 0 {
		goto bz
	}
	dV = a7
	aU = iv
bA:
	pn = m.G1
	if pn == 0 {
		goto bB
	}
	dW = ax
	cI = dV
bC:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(l == 13) != 0 {
		goto bD
	}
	fs = dW
bE:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(l == 14) != 0 {
		goto bF
	}
bG:
	iN = fs
	cL = cI
bH:
	qP = m.G1
	if qP == 0 {
		goto bI
	}
	fA = ai
	d7 = iN
	fB = cL
	iQ = al
	iR = aU
	iS = aC
	cM = aD
	cN = aE
	cO = bb
	cP = aH
bJ:
	qS = m.G1
	if qS == 0 {
		goto bK
	}
	cQ = fA
	bj = d7
	bk = fB
	bl = iQ
	bm = iR
	bO = iS
bL:
	qX = m.G1
	if bO != 0 {
		goto bM
	}
	iU = 1
bN:
	if iU != 0 {
		goto bO
	}
	d8 = cQ
bP:
	q2 = m.G1
	if q2 == 0 {
		goto bQ
	}
	ao = d8
	cR = bj
	bn = bk
	iV = bl
	iW = bm
	iX = bO
	bQ = cM
	iY = cN
	bR = cO
	bS = cP
bR:
	q4 = m.G1
	if q4 == 0 {
		goto bS
	}
	cT = ao
	cU = cR
	aV = iV
	aW = iW
	cV = iX
	aX = iY
bT:
	q9 = m.G1
	if cV != 0 {
		goto bU
	}
	ja = 1
bV:
	if ja != 0 {
		goto bW
	}
	d9 = cT
bX:
	re = m.G1
	if re == 0 {
		goto bY
	}
	jc = d9
	jd = cV
bZ:
	je = jc
	cW = jd
b0:
	rg = m.G1
	if rg == 0 {
		goto b1
	}
	cX = je
	bV = cU
	bW = bn
b2:
	rj = m.G1
	if bW != 0 {
		goto b3
	}
	jg = 1
b4:
	if jg != 0 {
		goto b5
	}
	ea = cX
b6:
	ro = m.G1
	if ro == 0 {
		goto b7
	}
	ae = ea
	bX = bV
	aY = bW
	ji = aV
	jj = aW
	fH = cW
	bY = bQ
	jk = aX
	jl = bR
	jm = bS
b8:
	rq = m.G1
	if rq == 0 {
		goto b9
	}
	jF = ae
	ef = bX
	jG = aY
	jH = ji
	c0 = jj
	c1 = fH
	c2 = bY
	c3 = jk
	c4 = jl
	c5 = jm
ca:
	rv = m.G1
	if rv == 0 {
		goto cb
	}
	eg = jF
	bo = ef
	b1 = jG
	bp = jH
cc:
	rz = m.G1
	if b1 != 0 {
		goto cd
	}
	jJ = 1
ce:
	if jJ != 0 {
		goto cf
	}
	eh = eg
cg:
	rE = m.G1
	if rE == 0 {
		goto ch
	}
	c6 = eh
	fP = bo
	fQ = b1
	fR = bp
	fS = c0
	fT = c1
	fU = c2
	fV = c3
	fW = c4
	fX = c5
	fY = j
	fZ = e
i:
	rG = m.G1
	if rG == 0 {
		goto ci
	}
	jN = fR
	jO = fT
	jP = fX
	jQ = f
cj:
	Y = c6
	aJ = fP
	c7 = fQ
	f1 = jN
	f2 = fS
	G = jO
	f3 = fU
	aZ = fV
	af = fW
	aa = jP
	ah = fY
	bq = fZ
	ap = jQ
j:
	rH = m.G1
	if rH == 0 {
		goto ck
	}
	aK = f1
	ei = f2
	b3 = f3
	aq = g
	ar = h
	as = i
cl:
	rL = m.G1
	jT = 0
	if as&base.B2i32(rL == jT) == jT {
		goto cm
	}
	ej = ei
cn:
	rQ = m.G1
	if rQ == 0 {
		goto co
	}
	jU = ej
cp:
	f5 = jU
cq:
	rS = m.G1
	if rS == 0 {
		goto cr
	}
	ek = c7
cs:
	rU = m.G1
	if rU == 0 {
		goto ct
	}
	c8 = ek
	b5 = f5
	c9 = b3
cu:
	rW = m.G1
	if c9 != 0 {
		goto cv
	}
	jW = 1
cw:
	if jW != 0 {
		goto cx
	}
	f7 = c8
cy:
	r1 = m.G1
	if r1 == 0 {
		goto cz
	}
	jZ = b5
	j0 = c9
cA:
	f8 = f7
	el = jZ
	em = j0
k:
	r2 = m.G1
	if r2 != 0 {
		goto cB
	}
	en = base.B2i32(aZ <= 0)
cC:
	r3 = m.G1
	if r3 == 0 {
		goto cD
	}
	j1 = aK
	j2 = el
cE:
	j3 = en
	da = j1
	b7 = j2
	j4 = em
	eo = aZ
	j5 = bq
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r4 = m.G1
	if r4 == 0 {
		goto cG
	}
	ep = j3
	b8 = j4
	db = j5
cH:
	r8 = m.G1
	if db != 0 {
		goto cI
	}
	j7 = 1
cJ:
	if j7 != 0 {
		goto cK
	}
	eq = ep
cL:
	sd = m.G1
	if sd == 0 {
		goto cM
	}
	ka = eq
	kb = db
cN:
	ga = ka
	gb = kb
cO:
	se = m.G1
	if se == 0 {
		goto cP
	}
	kf = da
	kg = b7
	kh = eo
cQ:
	ki = ga
	aL = kf
	aM = kg
	aN = b8
	aO = kh
	aP = gb
cR:
	sf = m.G1
	if sf == 0 {
		goto cS
	}
	er = aJ
	dc = ki
cT:
	sh = m.G1
	if dc != 0 {
		goto cU
	}
	kk = 1
cV:
	if kk != 0 {
		goto cW
	}
	es = er
cX:
	sm = m.G1
	if sm == 0 {
		goto cY
	}
	kn = es
	ko = dc
cZ:
	kp = kn
	kq = ko
c0:
	sn = m.G1
	if sn == 0 {
		goto c1
	}
	et = kp
	dd = kq
c2:
	sp = m.G1
	if dd != 0 {
		goto c3
	}
	ks = 1
c4:
	if ks != 0 {
		goto c5
	}
	eu = et
c6:
	su = m.G1
	if su == 0 {
		goto c7
	}
	ku = eu
	kv = dd
c8:
	kw = ku
	a0 = kv
c9:
	sv = m.G1
	sw = m.G1
	if sw != 0 {
		goto da
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ev = kx
	ky = base.B2i32(kx < sx)
db:
	if ky != 0 {
		goto dc
	}
	kz = 1
dd:
	if kz != 0 {
		goto de
	}
	eC = ev
df:
	th = m.G1
	if th == 0 {
		goto dg
	}
	kI = eC
dh:
	kJ = kI
di:
	tj = m.G1
	if tj == 0 {
		goto dj
	}
	kO = kJ
dk:
	ab = Y
	Z = kO
	J = a0
	H = aL
	K = aM
	L = G
	N = aN
	O = aO
	P = af
	Q = aa
	R = ah
	S = aP
	T = ap
	U = aq
	V = ar
	W = as
b:
	tn = m.G1
	if tn == 0 {
		goto dl
	}
	cd = ab
	eE = k
dm:
	to = m.G1
	if to == 0 {
		goto dn
	}
	de = eE
	ce = Z
do:
	tq = m.G1
	if de != 0 {
		goto dp
	}
	kR = 1
dq:
	if kR != 0 {
		goto dr
	}
	gn = cd
ds:
	tv = m.G1
	if tv == 0 {
		goto dt
	}
	kU = de
	kV = ce
du:
	gp = gn
	gq = kU
	gr = kV
l:
	tw = m.G1
	if tw == 0 {
		goto dv
	}
	df = gp
	dg = gq
	dh = gr
dw:
	tz = m.G1
	if dg != 0 {
		goto dx
	}
	kX = 1
dy:
	if kX != 0 {
		goto dz
	}
dA:
	tE = m.G1
	if tE == 0 {
		goto dB
	}
	k0 = df
	k1 = dg
dC:
	di = k0
	gt = k1
dD:
	tG = m.G1
	tH = m.G1
	if tH != 0 {
		goto dE
	}
	tI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k2 = base.B2i32(di < tI)
dF:
	if k2 != 0 {
		goto dG
	}
	k3 = 1
dH:
	if k3 != 0 {
		goto dI
	}
	gu = di
dJ:
	tN = m.G1
	if tN == 0 {
		goto dK
	}
m:
	tP = m.G1
	if tP != 0 {
		goto dL
	}
	k6 = a1
dM:
	k7 = k6
dN:
	tQ = m.G1
	if tQ == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 88
	lc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(I)))
	le = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(I)+20))
	li = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lj = *(*int32)(unsafe.Add(a, uint32(I)+28))
	lk = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ll = *(*int32)(unsafe.Add(a, uint32(I)+36))
	lm = *(*int32)(unsafe.Add(a, uint32(I)+40))
	ln = *(*int32)(unsafe.Add(a, uint32(I)+44))
	lo = *(*int32)(unsafe.Add(a, uint32(I)+48))
	lp = *(*int32)(unsafe.Add(a, uint32(I)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(I)+56))
	lr = *(*int32)(unsafe.Add(a, uint32(I)+60))
	ls = *(*int32)(unsafe.Add(a, uint32(I)+64))
	lt = *(*int32)(unsafe.Add(a, uint32(I)+68))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+72))
	lv = *(*int32)(unsafe.Add(a, uint32(I)+76))
	lw = *(*int32)(unsafe.Add(a, uint32(I)+80))
	lx = *(*int32)(unsafe.Add(a, uint32(I)+84))
	ly = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = ld
	k = ly
	F = le
	ac = lf
	dj = lg
	am = lh
	aF = li
	dk = lj
	gv = lk
	gw = ll
	gx = lm
	cg = ln
	ch = lo
	dl = lp
	dm = lq
	gy = lr
	e = ls
	f = lt
	g = lu
	h = lv
	gz = lw
	i = lx
	goto v
a:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = E
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = D
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 88
	m.StepsLeft = c
	return 0
w:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	l = lF
	goto x
y:
	gA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gB = gA - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(gC)+108))
	b = gC
	dn = base.B2i32(am == 0)
	ad = gB
	a1 = lH
	eG = gA
	goto z
A:
	if dn != 0 {
		eP = am
		eQ = aF
		du = dn
		at = cg
		au = ch
		av = dl
		j = dm
		goto f
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = base.B2i32(a1 < lJ)
	goto B
C:
	gD = lK
	goto D
E:
	lL = m.G1
	gE = 0
	if base.B2i32(lL == gE)|base.B2i32(l == gE) != 0 {
		goto dP
	}
	eI = ch
dQ:
	lO = m.G1
	if lO == 0 {
		gK = ci
		gL = cg
		ck = eI
		goto I
	}
	gF = eI
	goto F
dP:
	eH = 0
	m.StepsLeft = c - 1
	lM = Fn1857(m, b, 17, am, eH, eH)
	a = m.M
	c = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = aF
		t = ci
		u = ad
		v = cg
		w = ch
		x = dl
		y = dm
		z = e
		A = f
		B = g
		C = h
		D = i
		E = eH
		goto a
	}
	eI = lM
	goto dQ
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cj = gG + a1*20
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(cj))) = 17
	gH = gG
	gI = cj
	gJ = a1
	goto H
J:
	lR = *(*int32)(unsafe.Add(a, uint32(F)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gM = 0
	gN = base.B2i32(aF == gM)
	if gN == gM {
		goto dR
	}
	gP = gN
dS:
	do = lR
	ay = am + 1
	dp = lS
	a2 = gP
	goto K
dR:
	lT = *(*int32)(unsafe.Add(a, uint32(aF)))
	gO = lT + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gO
	gP = gO
	goto dS
L:
	m.StepsLeft = c - 1
	lV = Fn2288(m, b, 91, dp, ay, do, aF, -9)
	a = m.M
	c = m.StepsLeft
	gQ = 1
	lW = m.G1
	if lW == gQ {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = aF
		t = do
		u = ad
		v = ay
		w = ck
		x = dp
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = gQ
		goto a
	}
	eJ = lV
	goto M
N:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bu = eJ + 2
	bv = gR
	cl = base.B2i32(gR < lY)
	goto O
P:
	gS = lZ
	goto Q
R:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(l == 2) != 0 {
		goto dT
	}
	eK = bu
dU:
	mb = m.G1
	if mb == 0 {
		gW = eK
		gX = bv
		gY = cl
		goto V
	}
	dq = eK
	goto S
dT:
	m.StepsLeft = c - 1
	l9 = Fn1857(m, b, 14, bu, ad, bu)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = bu
		t = bv
		u = ad
		v = ay
		w = ck
		x = cl
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 2
		goto a
	}
	eK = l9
	goto dU
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv + 1
	gT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = gT + bv*20
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(bw))) = 14
	gU = bw
	gV = gT
	goto U
W:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	me = *(*int32)(unsafe.Add(a, uint32(b)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+83)))
	if mf != 0 {
		goto dV
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gZ = mg + ck*20
dW:
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = eL
	mh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dr = eL
	cm = mj - 1
	cn = base.B2i32(eL < mi)
	a3 = mh
	goto X
dV:
	gZ = 18698632
	goto dW
Y:
	g0 = mk
	goto Z
aa:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(l == 3) != 0 {
		goto dX
	}
	eM = dr
dY:
	mo = m.G1
	if mo == 0 {
		g4 = eM
		dt = cn
		goto ae
	}
	ds = eM
	goto ab
dX:
	m.StepsLeft = c - 1
	mm = Fn1857(m, b, 81, a3, ay, cm)
	a = m.M
	c = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = dr
		t = cm
		u = ad
		v = ay
		w = cn
		x = a3
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 3
		goto a
	}
	eM = mm
	goto dY
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = g1 + ds*20
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bx))) = 81
	g2 = bx
	g3 = g1
	goto ad
af:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	by = g5
	co = base.B2i32(g5 < mr)
	goto ag
ah:
	g6 = ms
	goto ai
aj:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(l == 4) != 0 {
		goto dZ
	}
	eN = am
d0:
	mw = m.G1
	if mw == 0 {
		eP = eN
		eQ = by
		du = co
		at = ay
		au = dt
		av = a3
		j = a2
		goto f
	}
	eO = eN
	goto ak
dZ:
	g7 = 1
	m.StepsLeft = c - 1
	mu = Fn1857(m, b, 72, g7, am, 0)
	a = m.M
	c = m.StepsLeft
	mv = m.G1
	if mv == g7 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = by
		t = co
		u = ad
		v = ay
		w = dt
		x = a3
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 4
		goto a
	}
	eN = mu
	goto d0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = g8 + by*20
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = g9
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(cp))) = 4294967368
	ha = cp
	hb = g8
	goto am
an:
	mz = *(*int32)(unsafe.Add(a, uint32(d)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+83)))
	eR = 0
	eS = mA
	goto ao
ap:
	if eS != 0 {
		k7 = eR
		goto dN
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = hc
	dv = base.B2i32(hc <= 0)
	goto aq
ar:
	if dv != 0 {
		eV = bz
		az = dv
		aA = du
		goto g
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = hd
	cq = base.B2i32(hd < mD)
	goto as
at:
	he = mE
	goto au
av:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(l == 5) != 0 {
		goto d1
	}
	eT = bz
d2:
	mI = m.G1
	if mI == 0 {
		eV = eT
		az = bA
		aA = cq
		goto g
	}
	eU = eT
	goto aw
d1:
	hf = 1
	m.StepsLeft = c - 1
	mG = Fn1857(m, b, 60, bz, ad, hf)
	a = m.M
	c = m.StepsLeft
	mH = m.G1
	if mH == hf {
		n = d
		o = k
		p = F
		q = ac
		r = bz
		s = bA
		t = cq
		u = ad
		v = at
		w = au
		x = av
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 5
		goto a
	}
	eT = mG
	goto d2
ax:
	hg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA + hg
	hh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = hh + bA*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(bB))) = 60
	hi = bB
	hj = hh
	goto ay
az:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aB = mL - 1
	goto aA
aB:
	switch aB {
	case 0:
		h3 = F
		fd = ac
		cx = aB
		cy = az
		cz = aA
		cA = ad
		cB = at
		cC = au
		cD = av
		goto bd
	case 1:
		ab = d
		Z = F
		J = ac
		H = aB
		K = az
		L = aA
		N = ad
		O = at
		P = au
		Q = av
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	case 2, 5, 9, 11:
	case 3, 4:
		ae = d
		bX = F
		aY = ac
		ji = aB
		jj = az
		fH = aA
		bY = ad
		jk = at
		jl = au
		jm = av
		goto b8
	default:
		jF = d
		ef = F
		jG = ac
		jH = aB
		c0 = az
		c1 = aA
		c2 = ad
		c3 = at
		c4 = au
		c5 = av
		goto ca
	case 7:
		fA = d
		d7 = F
		fB = ac
		iQ = aB
		iR = az
		iS = aA
		cM = ad
		cN = at
		cO = au
		cP = av
		goto bJ
	case 8:
		ai = d
		ax = F
		a7 = ac
		h8 = aB
		h9 = az
		ia = aA
		ff = ad
		fg = at
		ib = au
		aH = av
		goto bl
	case 10:
		ao = d
		cR = F
		bn = ac
		iV = aB
		iW = az
		iX = aA
		bQ = ad
		iY = at
		bR = au
		bS = av
		goto bR
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if eW == 0 {
		goto d3
	}
	hl = eW - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hl)
	hm = hl & 255
	hn = *(*int32)(unsafe.Add(a, uint32(hm<<2+d)+132))
	if hm != 0 {
		goto d4
	}
	ho = hn
d5:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hp = mO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	hs = ho
	ht = hp
d6:
	mQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = hs
	ak = ht
	cr = mT
	bC = hu
	an = mR
	cs = base.B2i32(hu < mS)
	aw = mQ
	goto aC
d4:
	hq = 2
	hr = eW - hq
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hr)
	mP = *(*int32)(unsafe.Add(a, uint32(hr&255<<(uint(hq)%32)+d)+132))
	hs = hn
	ht = mP
	goto d6
d3:
	mN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hk = mN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hk
	ho = hk
	goto d5
aD:
	hv = mU
	goto aE
aF:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(l == 6) != 0 {
		goto d7
	}
	eX = cr
d8:
	mY = m.G1
	if mY == 0 {
		eZ = eX
		e0 = bC
		e1 = cs
		goto aJ
	}
	eY = eX
	goto aG
d7:
	m.StepsLeft = c - 1
	mW = Fn1857(m, b, 98, aw, cr, ag)
	a = m.M
	c = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = ag
		s = ak
		t = cr
		u = bC
		v = an
		w = cs
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 6
		goto a
	}
	eX = mW
	goto d8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC + 1
	hw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = hw + bC*20
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bD))) = 98
	hx = bD
	hy = hw
	goto aI
aK:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dw = base.B2i32(m1 != 3)
	goto aL
aM:
	if dw != 0 {
		e8 = F
		e9 = dw
		aR = eZ
		aS = e0
		aT = e1
		goto h
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dx = hz
	bE = an + 1
	bF = m4
	bG = m3
	ct = base.B2i32(hz < m5)
	goto aN
aO:
	hA = m6
	goto aP
aQ:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(l == 7) != 0 {
		goto d9
	}
	e7 = dx
ea:
	nP = m.G1
	if nP == 0 {
		e8 = e7
		e9 = bE
		aR = bF
		aS = bG
		aT = ct
		goto h
	}
	dE = e7
	goto aR
d9:
	e2 = 0
	m8 = m.G1
	if m8 == 2 {
		goto eb
	}
	aG = b
	dy = 140
	dz = bE
	dA = ag
	dB = bF
	e3 = bG
	hB = e2
ec:
	nk = m.G1
	if nk == 2 {
		goto ed
	}
	hC = e2
ee:
	nr = m.G1
	ns = m.G1
	if ns != 0 {
		goto ef
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	nt = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	dC = hD
	hE = base.B2i32(hD < nt)
eg:
	if hE != 0 {
		goto eh
	}
	hF = 1
ei:
	if hF != 0 {
		goto ej
	}
	dD = dC
ek:
	ny = m.G1
	if ny == 0 {
		goto el
	}
em:
	e6 = dD
en:
	nA = m.G1
	if nA == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nO = m.G1
	if nO == 1 {
		n = d
		o = k
		p = dx
		q = bE
		r = ag
		s = ak
		t = bF
		u = bG
		v = an
		w = ct
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 7
		goto a
	}
	e7 = hI
	goto ea
eb:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 28
	nc = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(a4)))
	ne = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	nj = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	aG = nd
	dy = ne
	dz = nf
	dA = ng
	dB = nh
	e3 = ni
	hB = nj
	goto ec
ep:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aG
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = e3
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = dC
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 28
	hI = 0
	goto n
ed:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	hC = nq
	goto ee
ef:
	dC = hB
	hE = e2
	goto eg
eh:
	hF = nr
	goto ei
ej:
	nu = m.G1
	hG = 0
	if base.B2i32(nu == hG)|base.B2i32(hC == hG) != 0 {
		goto eq
	}
	e4 = dC
er:
	nx = m.G1
	if nx == 0 {
		e6 = e4
		goto en
	}
	dD = e4
	goto ek
eq:
	m.StepsLeft = c - 1
	nv = Fn1857(m, aG, dy, dz, dA, dB)
	a = m.M
	c = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		goto ep
	}
	e4 = nv
	goto er
el:
	*(*int32)(unsafe.Add(a, uint32(aG)+108)) = dD + 1
	nz = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	a5 = nz + dD*20
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = e5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dz
	*(*uint16)(unsafe.Add(a, uint32(a5)+2)) = uint16(e5)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(e5)
	goto em
eo:
	nB = *(*int32)(unsafe.Add(a, uint32(aG)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+83)))
	if nC == 0 {
		goto es
	}
et:
	hI = e6
	goto n
es:
	nD = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	hH = nD + e6*20
	*(*int32)(unsafe.Add(a, uint32(hH)+16)) = e3
	nE = 253
	*(*uint8)(unsafe.Add(a, uint32(hH)+1)) = uint8(nE)
	goto et
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bH = hJ + dE*20
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bH))) = 64908
	hK = bH
	hL = hJ
	goto aT
aU:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dF = hM
	cu = base.B2i32(hM < nS)
	goto aV
aW:
	hN = nT
	goto aX
aY:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(l == 8) != 0 {
		goto eu
	}
	fa = dF
ev:
	nX = m.G1
	if nX == 0 {
		hS = fa
		hT = cu
		goto a2
	}
	dG = fa
	goto aZ
eu:
	m.StepsLeft = c - 1
	nV = Fn1857(m, b, 128, an, ak, 0)
	a = m.M
	c = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		n = d
		o = k
		p = dF
		q = cu
		r = ag
		s = ak
		t = aR
		u = aS
		v = an
		w = aT
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 8
		goto a
	}
	fa = nV
	goto ev
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG + 1
	hO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bI = hO + dG*20
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bI))) = 128
	hQ = bI
	hR = hO
	goto a1
a3:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dH = hU
	cv = base.B2i32(hU < n0)
	goto a4
a5:
	hV = n1
	goto a6
a7:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(l == 9) != 0 {
		goto ew
	}
	fb = dH
ex:
	n5 = m.G1
	if n5 == 0 {
		hZ = fb
		cw = cv
		goto bb
	}
	dI = fb
	goto a8
ew:
	m.StepsLeft = c - 1
	n3 = Fn1857(m, b, 129, an, ag, ak)
	a = m.M
	c = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		n = d
		o = k
		p = dH
		q = cv
		r = ag
		s = ak
		t = aR
		u = aS
		v = an
		w = aT
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 9
		goto a
	}
	fb = n3
	goto ex
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI + 1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = hW + dI*20
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 129
	hX = bJ
	hY = hW
	goto ba
bc:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < h0 {
		goto ey
	}
ez:
	if ak == 0 {
		goto o
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(fc) {
		goto o
	}
	oa = fc + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(oa)
	*(*int32)(unsafe.Add(a, uint32(fc<<2+d)+132)) = ak
o:
	ob = base.B2i32(ag == 0)
	if ag == 0 {
		ab = d
		Z = ob
		J = cw
		H = ag
		K = ak
		L = aR
		N = aS
		O = an
		P = aT
		Q = aw
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(dJ) {
		ab = d
		Z = dJ
		J = cw
		H = ag
		K = ak
		L = aR
		N = aS
		O = an
		P = aT
		Q = aw
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	oc = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(oc)
	h1 = dJ << 2
	h2 = h1 + d
	*(*int32)(unsafe.Add(a, uint32(h2)+132)) = ag
	ab = h2
	Z = h1
	J = cw
	H = ag
	K = ak
	L = aR
	N = aS
	O = an
	P = aT
	Q = aw
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
ey:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n9 = 8
	*(*uint16)(unsafe.Add(a, uint32(n8+h0*20-18))) = uint16(n9)
	goto ez
be:
	oe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	of = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cE = oe
	bK = h4
	bL = base.B2i32(h4 < of)
	goto bf
bg:
	h5 = og
	goto bh
bi:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(l == 10) != 0 {
		goto eA
	}
	fe = cE
eB:
	ok = m.G1
	if ok == 0 {
		ab = fe
		Z = bK
		J = bL
		H = cx
		K = cy
		L = cz
		N = cA
		O = cB
		P = cC
		Q = cD
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	dK = fe
	goto bj
eA:
	h6 = 1
	m.StepsLeft = c - 1
	oi = Fn1857(m, b, 72, h6, cE, 0)
	a = m.M
	c = m.StepsLeft
	oj = m.G1
	if oj == h6 {
		n = cE
		o = k
		p = bK
		q = bL
		r = cx
		s = cy
		t = cz
		u = cA
		v = cB
		w = cC
		x = cD
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 10
		goto a
	}
	fe = oi
	goto eB
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 1
	om = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cF = om + bK*20
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = h7
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(cF))) = 4294967368
	ab = dK
	Z = cF
	J = bL
	H = cx
	K = cy
	L = cz
	N = cA
	O = cB
	P = cC
	Q = cD
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bm:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	if ic == 0 {
		goto eC
	}
	ie = ic - 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+19)) = uint8(ie)
	op = *(*int32)(unsafe.Add(a, uint32(ie&255<<2+ai)+132))
	ig = op
eD:
	oq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	or = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	os = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	al = ig
	cG = os
	dL = oq
	dM = or
	goto bn
eC:
	oo = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	id = oo + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+48)) = id
	ig = id
	goto eD
bo:
	m.StepsLeft = c - 1
	ou = Fn2288(m, b, 98, dL, cG, al, dM, cG)
	a = m.M
	c = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		n = ai
		o = k
		p = ax
		q = a7
		r = al
		s = cG
		t = dL
		u = ff
		v = fg
		w = dM
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 11
		goto a
	}
	ih = ou
	goto bp
bq:
	ox = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dN = ii
	aC = oA
	aD = oy
	aE = ox
	cH = base.B2i32(ii < oz)
	goto br
bs:
	ij = oB
	goto bt
bu:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(l == 12) != 0 {
		goto eE
	}
	fm = dN
eF:
	pk = m.G1
	if pk == 0 {
		iv = fm
		bb = cH
		goto by
	}
	dU = fm
	goto bv
eE:
	fh = 0
	oD = m.G1
	if oD == 2 {
		goto eG
	}
	aI = b
	dO = 140
	dP = aC
	dQ = al
	dR = aD
	fi = aE
	ik = fh
eH:
	oP = m.G1
	if oP == 2 {
		goto eI
	}
	il = fh
eJ:
	oW = m.G1
	oX = m.G1
	if oX != 0 {
		goto eK
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)+108))
	oY = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	dS = im
	in = base.B2i32(im < oY)
eL:
	if in != 0 {
		goto eM
	}
	io = 1
eN:
	if io != 0 {
		goto eO
	}
	dT = dS
eP:
	o3 = m.G1
	if o3 == 0 {
		goto eQ
	}
eR:
	fl = dT
eS:
	o5 = m.G1
	if o5 == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pj = m.G1
	if pj == 1 {
		n = ai
		o = k
		p = ax
		q = a7
		r = al
		s = dN
		t = aC
		u = aD
		v = aE
		w = cH
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 12
		goto a
	}
	fm = ir
	goto eF
eG:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 28
	oH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(a8)))
	oJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	oM = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	aI = oI
	dO = oJ
	dP = oK
	dQ = oL
	dR = oM
	fi = oN
	ik = oO
	goto eH
eU:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = 0
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aI
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = dS
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 28
	ir = 0
	goto p
eI:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	il = oV
	goto eJ
eK:
	dS = ik
	in = fh
	goto eL
eM:
	io = oW
	goto eN
eO:
	oZ = m.G1
	ip = 0
	if base.B2i32(oZ == ip)|base.B2i32(il == ip) != 0 {
		goto eV
	}
	fj = dS
eW:
	o2 = m.G1
	if o2 == 0 {
		fl = fj
		goto eS
	}
	dT = fj
	goto eP
eV:
	m.StepsLeft = c - 1
	o0 = Fn1857(m, aI, dO, dP, dQ, dR)
	a = m.M
	c = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto eU
	}
	fj = o0
	goto eW
eQ:
	*(*int32)(unsafe.Add(a, uint32(aI)+108)) = dT + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)+104))
	a9 = o4 + dT*20
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dP
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(fk)
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(fk)
	goto eR
eT:
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(o6)+83)))
	if o7 == 0 {
		goto eX
	}
eY:
	ir = fl
	goto p
eX:
	o8 = *(*int32)(unsafe.Add(a, uint32(aI)+104))
	iq = o8 + fl*20
	*(*int32)(unsafe.Add(a, uint32(iq)+16)) = fi
	o9 = 253
	*(*uint8)(unsafe.Add(a, uint32(iq)+1)) = uint8(o9)
	goto eY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dU + 1
	is = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bM = is + dU*20
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bM))) = 64908
	it = bM
	iu = is
	goto bx
bz:
	iw = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	dV = base.B2i32(iw <= 0)
	aU = iw
	goto bA
bB:
	if dV != 0 {
		iN = ax
		cL = dV
		goto bH
	}
	po = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	dW = pp
	cI = po
	goto bC
bD:
	fn = 0
	pr = m.G1
	if pr == 2 {
		goto eZ
	}
	bd = b
	dX = 187
	dY = aU
	dZ = fn
	d0 = cI
	d1 = dW
	fo = fn
e0:
	pD = m.G1
	if pD == 2 {
		goto e1
	}
	ix = fn
e2:
	pK = m.G1
	pL = m.G1
	if pL != 0 {
		goto e3
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+108))
	pM = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	cJ = iy
	iz = base.B2i32(iy < pM)
e4:
	if iz != 0 {
		goto e5
	}
	iA = 1
e6:
	if iA != 0 {
		goto e7
	}
	fq = bd
e8:
	pR = m.G1
	if pR == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p4 = m.G1
	if p4 == 1 {
		n = ai
		o = k
		p = dW
		q = cI
		r = al
		s = aU
		t = aC
		u = aD
		v = aE
		w = bb
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 13
		goto a
	}
	fs = fr
	goto bE
eZ:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 28
	pv = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(pv)))
	pw = *(*int32)(unsafe.Add(a, uint32(bc)))
	px = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	py = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	bd = pw
	dX = px
	dY = py
	dZ = pz
	d0 = pA
	d1 = pB
	fo = pC
	goto e0
fa:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = 0
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = cJ
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 28
	fr = 0
	goto c
e1:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	ix = pJ
	goto e2
e3:
	cJ = fo
	iz = fo
	goto e4
e5:
	iA = pK
	goto e6
e7:
	pN = m.G1
	iB = 0
	if base.B2i32(pN == iB)|base.B2i32(ix == iB) != 0 {
		goto fb
	}
	fp = bd
fc:
	pQ = m.G1
	if pQ == 0 {
		goto fd
	}
	fq = fp
	goto e8
fb:
	m.StepsLeft = c - 1
	pO = Fn1845(m, bd, dX, dY, dZ, d0, d1)
	a = m.M
	c = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto fa
	}
	fp = pO
	goto fc
fd:
	fr = fp
	goto c
e9:
	*(*int32)(unsafe.Add(a, uint32(fq)+108)) = cJ + 1
	pS = *(*int32)(unsafe.Add(a, uint32(fq)+104))
	be = pS + cJ*20
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = d1
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = dY
	pT = 0
	*(*uint16)(unsafe.Add(a, uint32(be)+2)) = uint16(pT)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(dX)
	pU = 253
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(pU)
	fr = cJ
	goto c
bF:
	bN = 0
	p6 = m.G1
	if p6 == 2 {
		goto fe
	}
	bh = ai
	ft = bN
	d2 = 16920689
	cK = bN
	iC = bN
	iD = bN
	fu = bN
ff:
	qi = m.G1
	if qi == 2 {
		goto fg
	}
	fv = bN
fh:
	qp = m.G1
	if qp == 0 {
		goto fi
	}
	fw = iC
	d3 = iD
fj:
	qs = m.G1
	if qs == 0 {
		goto fk
	}
	d4 = fw
fl:
	qu = m.G1
	iF = 0
	if base.B2i32(qu == iF)|base.B2i32(fv == iF) != 0 {
		goto fm
	}
	fx = cK
fn:
	qx = m.G1
	if qx == 0 {
		goto fo
	}
	d5 = d2
	fy = d4
	fz = fu
fp:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(fv == 1) != 0 {
		goto fq
	}
fr:
	qD = m.G1
	if qD == 0 {
		goto fs
	}
d:
	qE = m.G1
	if qE == 0 {
		goto ft
	}
q:
	qO = m.G1
	if qO == 1 {
		n = ai
		o = k
		p = fs
		q = cI
		r = al
		s = aU
		t = aC
		u = aD
		v = aE
		w = bb
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 14
		goto a
	}
	goto bG
fe:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 28
	qa = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(bg)))
	qc = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	qg = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	qh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = qb
	ft = qh
	d2 = qc
	cK = qd
	iC = qe
	iD = qf
	fu = qg
	goto ff
r:
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = iM
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 4
	qK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = iK
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = iL
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 28
	goto q
fg:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	fv = qo
	goto fh
fi:
	qq = m.G0
	iE = qq - 16
	m.G0 = iE
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+241)))
	fw = base.B2i32(qr != 2)
	d3 = iE
	goto fj
fk:
	if fw != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = cK
	qt = *(*int32)(unsafe.Add(a, uint32(bh)))
	d4 = qt
	goto fl
fm:
	m.StepsLeft = c - 1
	qv = Fn1739(m, d4, d2, cK)
	a = m.M
	c = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		iI = d2
		iJ = cK
		iK = d4
		iL = fu
		iM = 0
		goto r
	}
	fx = qv
	goto fn
fo:
	qy = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	iG = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(iG)+108))
	d5 = qz
	fy = iG
	fz = qy
	goto fp
fq:
	m.StepsLeft = c - 1
	qB = Fn2288(m, fy, 192, d5, fz, 0, fx, -7)
	a = m.M
	c = m.StepsLeft
	iH = 1
	qC = m.G1
	if qC == iH {
		iI = d5
		iJ = fx
		iK = fy
		iL = fz
		iM = iH
		goto r
	}
	goto fr
fs:
	if ft == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+252)) = d5
	goto d
ft:
	m.G0 = d3 + 16
	goto q
bI:
	qQ = base.B2i32(al == 0)
	if al == 0 {
		ab = ai
		Z = qQ
		J = cL
		H = al
		K = aU
		L = aC
		N = aD
		O = aE
		P = bb
		Q = aH
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	if 7 < uint32(d6) {
		ab = ai
		Z = d6
		J = cL
		H = al
		K = aU
		L = aC
		N = aD
		O = aE
		P = bb
		Q = aH
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	qR = d6 + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+19)) = uint8(qR)
	iO = d6 << 2
	iP = iO + ai
	*(*int32)(unsafe.Add(a, uint32(iP)+132)) = al
	ab = iP
	Z = iO
	J = cL
	H = al
	K = aU
	L = aC
	N = aD
	O = aE
	P = bb
	Q = aH
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bK:
	qT = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	iT = *(*int32)(unsafe.Add(a, uint32(fC)+108))
	qW = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	cQ = fC
	bj = qW
	bk = iT
	bl = qT
	bm = qU
	bO = base.B2i32(iT < qV)
	goto bL
bM:
	iU = qX
	goto bN
bO:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(l == 15) != 0 {
		goto fu
	}
	fD = cQ
fv:
	q1 = m.G1
	if q1 == 0 {
		ab = fD
		Z = bj
		J = bk
		H = bl
		K = bm
		L = bO
		N = cM
		O = cN
		P = cO
		Q = cP
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	d8 = fD
	goto bP
fu:
	m.StepsLeft = c - 1
	qZ = Fn1857(m, cQ, 80, bj, bm, bl)
	a = m.M
	c = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		n = cQ
		o = k
		p = bj
		q = bk
		r = bl
		s = bm
		t = bO
		u = cM
		v = cN
		w = cO
		x = cP
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 15
		goto a
	}
	fD = qZ
	goto fv
bQ:
	*(*int32)(unsafe.Add(a, uint32(d8)+108)) = bk + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d8)+104))
	bP = q3 + bk*20
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bP))) = 80
	ab = bP
	Z = bj
	J = bk
	H = bl
	K = bm
	L = bO
	N = cM
	O = cN
	P = cO
	Q = cP
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bS:
	bT = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if iZ == 0 {
		goto fw
	}
	i7 = bT
	i8 = iZ
fx:
	fE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(fE)+108))
	q8 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	cT = fE
	cU = q8
	aV = i7
	aW = i8
	cV = base.B2i32(i9 < q7)
	aX = i9
	goto bT
fw:
	if bT == 1 {
		goto fy
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if bT <= i3 {
		goto fz
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = i5 + bT
	cS = i5 + 1
e:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cS
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = i6
	i7 = i6
	i8 = cS
	goto fx
fy:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if i0 != 0 {
		i2 = i0 - 1
		*(*uint8)(unsafe.Add(a, uint32(ao)+19)) = uint8(i2)
		q6 = *(*int32)(unsafe.Add(a, uint32(ao+i2&255<<2)+132))
		cS = q6
		goto e
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	i1 = q5 + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = i1
	cS = i1
	goto e
fz:
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = i3 - bT
	i4 = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = i4 + bT
	cS = i4
	goto e
bU:
	ja = q9
	goto bV
bW:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(l == 16) != 0 {
		goto fA
	}
	fF = cT
fB:
	rd = m.G1
	if rd == 0 {
		je = fF
		cW = cV
		goto b0
	}
	d9 = fF
	goto bX
fA:
	m.StepsLeft = c - 1
	rb = Fn1857(m, cT, 80, cU, aW, aV)
	a = m.M
	c = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		n = cT
		o = k
		p = cU
		q = bn
		r = aV
		s = aW
		t = cV
		u = bQ
		v = aX
		w = bR
		x = bS
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 16
		goto a
	}
	fF = rb
	goto fB
bY:
	*(*int32)(unsafe.Add(a, uint32(d9)+108)) = aX + 1
	jb = aX * 20
	rf = *(*int32)(unsafe.Add(a, uint32(d9)+104))
	bU = jb + rf
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bU))) = 80
	jc = bU
	jd = jb
	goto bZ
b1:
	rh = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cX = rh
	bV = jf
	bW = base.B2i32(jf < ri)
	goto b2
b3:
	jg = rj
	goto b4
b5:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(l == 17) != 0 {
		goto fC
	}
	fG = cX
fD:
	rn = m.G1
	if rn == 0 {
		ab = fG
		Z = bV
		J = bW
		H = aV
		K = aW
		L = cW
		N = bQ
		O = aX
		P = bR
		Q = bS
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	ea = fG
	goto b6
fC:
	jh = 0
	m.StepsLeft = c - 1
	rl = Fn1857(m, b, 12, cX, jh, jh)
	a = m.M
	c = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		n = cX
		o = k
		p = bV
		q = bW
		r = aV
		s = aW
		t = cW
		u = bQ
		v = aX
		w = bR
		x = bS
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 17
		goto a
	}
	fG = rl
	goto fD
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV + 1
	rp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = rp + bV*20
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(cY))) = 12
	ab = ea
	Z = cY
	J = bW
	H = aV
	K = aW
	L = cW
	N = bQ
	O = aX
	P = bR
	Q = bS
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
b9:
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	jn = 0
	jo = base.B2i32(ec == jn)
	if jo == jn {
		goto fE
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	fL = 1
	fM = rt + fL
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = fM
	ee = bZ + 2
	ru = base.B2i32(ee == fL)
	if ee == fL {
		c6 = ae
		fP = bX
		fQ = aY
		fR = ru
		fS = jo
		fT = fH
		fU = bY
		fV = bZ
		fW = fM
		fX = ee
		fY = eb
		fZ = cZ
		goto i
	}
	jw = fM
	b0 = ee
fF:
	jx = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	jy = base.B2i32(jx < b0)
	if jy == 0 {
		goto fG
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	jB = b0 + fN
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = jB
	jC = fN
	jD = jB
	jE = fN + 1
fH:
	Y = ae
	aJ = bX
	c7 = aY
	f1 = jC
	f2 = jD
	G = jE
	f3 = bY
	aZ = bZ
	af = jw
	aa = b0
	ah = eb
	bq = cZ
	ap = 0
	goto j
fE:
	fI = 1
	jp = ec - fI
	*(*uint8)(unsafe.Add(a, uint32(ae)+19)) = uint8(jp)
	fJ = jp & 255
	jq = 2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ<<(uint(jq)%32)+ae)+132))
	ed = bZ + jq
	rr = base.B2i32(ed != fI)
	if ed != fI {
		jw = fK
		b0 = ed
		goto fF
	}
	jr = base.B2i32(fJ == 0)
	if fJ == 0 {
		c6 = ae
		fP = bX
		fQ = aY
		fR = ec
		fS = jr
		fT = rr
		fU = bY
		fV = bZ
		fW = fK
		fX = ed
		fY = eb
		fZ = cZ
		goto i
	}
	js = 2
	jt = ec - js
	*(*uint8)(unsafe.Add(a, uint32(ae)+19)) = uint8(jt)
	ju = jt&255<<(uint(js)%32) + ae
	rs = *(*int32)(unsafe.Add(a, uint32(ju)+132))
	jv = 1
	Y = ae
	aJ = bX
	c7 = aY
	f1 = ju
	f2 = jr
	G = rs
	f3 = bY
	aZ = bZ
	af = fK
	aa = jv
	ah = eb
	bq = cZ
	ap = jv
	goto j
fG:
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = jx - b0
	jz = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	jA = b0 + jz
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = jA
	jC = jA
	jD = jy
	jE = jz
	goto fH
cb:
	rw = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ry = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	eg = jI
	bo = ry
	b1 = base.B2i32(jI < rx)
	bp = rw
	goto cc
cd:
	jJ = rz
	goto ce
cf:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(l == 18) != 0 {
		goto fI
	}
	fO = eg
fJ:
	rD = m.G1
	if rD == 0 {
		ab = fO
		Z = bo
		J = b1
		H = bp
		K = c0
		L = c1
		N = c2
		O = c3
		P = c4
		Q = c5
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	eh = fO
	goto cg
fI:
	m.StepsLeft = c - 1
	rB = Fn1857(m, b, 85, bo, bp, 0)
	a = m.M
	c = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		n = eg
		o = k
		p = bo
		q = b1
		r = bp
		s = c0
		t = c1
		u = c2
		v = c3
		w = c4
		x = c5
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 18
		goto a
	}
	fO = rB
	goto fJ
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eh + 1
	rF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = rF + eh*20
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = jK
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = jK
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(b2))) = 85
	ab = b2
	Z = bo
	J = b1
	H = bp
	K = c0
	L = c1
	N = c2
	O = c3
	P = c4
	Q = c5
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
ci:
	f0 = 1
	jL = *(*int32)(unsafe.Add(a, uint32(c6)+48))
	jM = jL + f0
	*(*int32)(unsafe.Add(a, uint32(c6)+48)) = jM
	jN = jL
	jO = jM
	jP = f0
	jQ = f0
	goto cj
ck:
	rI = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	rJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jS = G + aZ
	aK = jS + 1
	ei = jR
	b3 = rI
	aq = rJ
	ar = jS
	as = base.B2i32(jR < rK)
	goto cl
cm:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(l == 19) != 0 {
		goto fK
	}
	f4 = ei
fL:
	rP = m.G1
	if rP == 0 {
		f5 = f4
		goto cq
	}
	ej = f4
	goto cn
fK:
	m.StepsLeft = c - 1
	rN = Fn1857(m, b, 98, aq, b3, aK)
	a = m.M
	c = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		n = Y
		o = k
		p = aJ
		q = c7
		r = aK
		s = ei
		t = G
		u = b3
		v = aZ
		w = af
		x = aa
		y = ah
		z = bq
		A = ap
		B = aq
		C = ar
		D = as
		E = 19
		goto a
	}
	f4 = rN
	goto fL
co:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej + 1
	rR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = rR + ej*20
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b4))) = 98
	jU = b4
	goto cp
cr:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ek = base.B2i32(rT != 4)
	goto cs
ct:
	if ek != 0 {
		f8 = ek
		el = f5
		em = b3
		goto k
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c8 = ah + 1
	b5 = jV
	c9 = base.B2i32(jV < rV)
	goto cu
cv:
	jW = rW
	goto cw
cx:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(l == 20) != 0 {
		goto fM
	}
	f6 = c8
fN:
	r0 = m.G1
	if r0 == 0 {
		f8 = f6
		el = b5
		em = c9
		goto k
	}
	f7 = f6
	goto cy
fM:
	m.StepsLeft = c - 1
	rY = Fn1857(m, b, 140, c8, aK, 0)
	a = m.M
	c = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		n = Y
		o = k
		p = aJ
		q = c8
		r = aK
		s = b5
		t = G
		u = c9
		v = aZ
		w = af
		x = aa
		y = ah
		z = bq
		A = ap
		B = aq
		C = ar
		D = as
		E = 20
		goto a
	}
	f6 = rY
	goto fN
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5 + 1
	jX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = jX + b5*20
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = jY
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = jY
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(b6))) = 140
	jZ = b6
	j0 = jX
	goto cA
cB:
	en = f8
	goto cC
cD:
	if en != 0 {
		ki = en
		aL = aK
		aM = el
		aN = em
		aO = aZ
		aP = bq
		goto cR
	}
	j1 = bq + 20
	j2 = G
	goto cE
cG:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	ep = j6
	b8 = r6 + r7 - 1
	db = base.B2i32(j6 < r5)
	goto cH
cI:
	j7 = r8
	goto cJ
cK:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(l == 21) != 0 {
		goto fO
	}
	f9 = ep
fP:
	sc = m.G1
	if sc == 0 {
		ga = f9
		gb = db
		goto cO
	}
	eq = f9
	goto cL
fO:
	m.StepsLeft = c - 1
	sa = Fn1857(m, b, 82, b8, b7, 0)
	a = m.M
	c = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		n = Y
		o = k
		p = aJ
		q = ep
		r = da
		s = b7
		t = G
		u = b8
		v = eo
		w = af
		x = aa
		y = ah
		z = db
		A = ap
		B = aq
		C = ar
		D = as
		E = 21
		goto a
	}
	f9 = sa
	goto fP
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = j8 + eq*20
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = j9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = j9
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9))) = 82
	ka = b9
	kb = j8
	goto cN
cP:
	kc = da + 16
	kd = 1
	ke = b7 + kd
	gc = eo - kd
	if gc != 0 {
		j3 = ga
		da = kc
		b7 = ke
		j4 = b8
		eo = gc
		j5 = gb
		goto cF
	}
	kf = kc
	kg = ke
	kh = gc
	goto cQ
cS:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	er = kj
	dc = base.B2i32(kj < sg)
	goto cT
cU:
	kk = sh
	goto cV
cW:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(l == 22) != 0 {
		goto fQ
	}
	gd = er
fR:
	sl = m.G1
	if sl == 0 {
		kp = gd
		kq = dc
		goto c0
	}
	es = gd
	goto cX
fQ:
	m.StepsLeft = c - 1
	sj = Fn1857(m, b, 127, ah, ar, 0)
	a = m.M
	c = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		n = Y
		o = k
		p = er
		q = dc
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 22
		goto a
	}
	gd = sj
	goto fR
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es + 1
	kl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ca = kl + es*20
	km = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = km
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ca))) = 127
	kn = ca
	ko = kl
	goto cZ
c1:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	so = *(*int32)(unsafe.Add(a, uint32(b)+112))
	et = kr
	dd = base.B2i32(kr < so)
	goto c2
c3:
	ks = sp
	goto c4
c5:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(l == 23) != 0 {
		goto fS
	}
	ge = et
fT:
	st = m.G1
	if st == 0 {
		kw = ge
		a0 = dd
		goto c9
	}
	eu = ge
	goto c6
fS:
	m.StepsLeft = c - 1
	sr = Fn1857(m, b, 98, G, aa, af)
	a = m.M
	c = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		n = Y
		o = k
		p = et
		q = dd
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 23
		goto a
	}
	ge = sr
	goto fT
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eu + 1
	kt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cb = kt + eu*20
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cb))) = 98
	ku = cb
	kv = kt
	goto c8
da:
	ev = kw
	ky = a0
	goto db
dc:
	kz = sv
	goto dd
de:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(l == 24) != 0 {
		goto fU
	}
	gk = ev
fV:
	tg = m.G1
	if tg == 0 {
		kJ = gk
		goto di
	}
	eC = gk
	goto df
fU:
	gf = 0
	sz = m.G1
	if sz == 2 {
		goto fW
	}
	aQ = b
	ew = 140
	ex = ah
	ey = af
	ez = G
	gg = aa
	kA = gf
fX:
	sL = m.G1
	if sL == 2 {
		goto fY
	}
	kB = gf
fZ:
	sS = m.G1
	sT = m.G1
	if sT != 0 {
		goto f0
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	sU = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	eA = kC
	kD = base.B2i32(kC < sU)
f1:
	if kD != 0 {
		goto f2
	}
	kE = 1
f3:
	if kE != 0 {
		goto f4
	}
	eB = eA
f5:
	sZ = m.G1
	if sZ == 0 {
		goto f6
	}
f7:
	gj = eB
f8:
	s1 = m.G1
	if s1 == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	tf = m.G1
	if tf == 1 {
		n = Y
		o = k
		p = ev
		q = a0
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 24
		goto a
	}
	gk = kH
	goto fV
fW:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 28
	sD = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(br)))
	sF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(br)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(br)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(br)+16))
	sJ = *(*int32)(unsafe.Add(a, uint32(br)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(br)+24))
	aQ = sE
	ew = sF
	ex = sG
	ey = sH
	ez = sI
	gg = sJ
	kA = sK
	goto fX
ga:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = 0
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = ez
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = eA
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 28
	kH = 0
	goto s
fY:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	kB = sR
	goto fZ
f0:
	eA = kA
	kD = gf
	goto f1
f2:
	kE = sS
	goto f3
f4:
	sV = m.G1
	kF = 0
	if base.B2i32(sV == kF)|base.B2i32(kB == kF) != 0 {
		goto gb
	}
	gh = eA
gc:
	sY = m.G1
	if sY == 0 {
		gj = gh
		goto f8
	}
	eB = gh
	goto f5
gb:
	m.StepsLeft = c - 1
	sW = Fn1857(m, aQ, ew, ex, ey, ez)
	a = m.M
	c = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		goto ga
	}
	gh = sW
	goto gc
f6:
	*(*int32)(unsafe.Add(a, uint32(aQ)+108)) = eB + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	bs = s0 + eB*20
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ex
	*(*uint16)(unsafe.Add(a, uint32(bs)+2)) = uint16(gi)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(gi)
	goto f7
f9:
	s2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+83)))
	if s3 == 0 {
		goto gd
	}
ge:
	kH = gj
	goto s
gd:
	s4 = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	kG = s4 + gj*20
	*(*int32)(unsafe.Add(a, uint32(kG)+16)) = gg
	s5 = 253
	*(*uint8)(unsafe.Add(a, uint32(kG)+1)) = uint8(s5)
	goto ge
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC + 1
	ti = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = ti + eC*20
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(cc))) = 64908
	kI = cc
	goto dh
dj:
	if af == 0 {
		goto t
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if 7 < uint32(gl) {
		goto t
	}
	tk = gl + 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+19)) = uint8(tk)
	*(*int32)(unsafe.Add(a, uint32(gl<<2+Y)+132)) = af
t:
	if ap != 0 {
		goto gf
	}
	kM = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	kN = base.B2i32(aa <= kM)
	if aa <= kM {
		ab = Y
		Z = kN
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = aa
	kO = kN
	goto dk
gf:
	tl = base.B2i32(G == 0)
	if G == 0 {
		ab = Y
		Z = tl
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if 7 < uint32(eD) {
		ab = Y
		Z = eD
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	tm = eD + 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+19)) = uint8(tm)
	kK = eD << 2
	kL = kK + Y
	*(*int32)(unsafe.Add(a, uint32(kL)+132)) = G
	ab = kL
	Z = kK
	J = a0
	H = aL
	K = aM
	L = G
	N = aN
	O = aO
	P = af
	Q = aa
	R = ah
	S = aP
	T = ap
	U = aq
	V = ar
	W = as
	goto b
dl:
	kP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cd = kP
	eE = base.B2i32(kP == 0)
	goto dm
dn:
	if eE != 0 {
		gp = cd
		gq = eE
		gr = Z
		goto l
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = base.B2i32(kQ < tp)
	ce = kQ
	goto do
dp:
	kR = tq
	goto dq
dr:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(l == 25) != 0 {
		goto gg
	}
	gm = cd
gh:
	tu = m.G1
	if tu == 0 {
		gp = gm
		gq = de
		gr = ce
		goto l
	}
	gn = gm
	goto ds
gg:
	m.StepsLeft = c - 1
	ts = Fn1857(m, b, 62, cd, dk, 0)
	a = m.M
	c = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		n = cd
		o = de
		p = ce
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 25
		goto a
	}
	gm = ts
	goto gh
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce + 1
	kS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cf = kS + ce*20
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = kT
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = kT
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(cf))) = 62
	kU = kS
	kV = cf
	goto du
dv:
	kW = 0
	gs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	tx = *(*int32)(unsafe.Add(a, uint32(gs)+64))
	ty = *(*int32)(unsafe.Add(a, uint32(gs)+68))
	df = gs
	dg = base.B2i32(kW <= tx+ty)
	dh = kW - eG
	goto dw
dx:
	kX = tz
	goto dy
dz:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(l == 26) != 0 {
		goto gi
	}
gj:
	tC = m.G1
	if tC == 0 {
		goto gk
	}
	goto dA
gi:
	m.StepsLeft = c - 1
	Fn2436(m, df, b, dh)
	a = m.M
	c = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		n = df
		o = dg
		p = dh
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 26
		goto a
	}
	goto gj
gk:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	di = tD
	gt = dg
	goto dD
dB:
	tF = *(*int32)(unsafe.Add(a, uint32(df)+72))
	kY = tF + dh<<2
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(kY))) = kZ
	k0 = kZ
	k1 = kY
	goto dC
dE:
	k2 = gt
	goto dF
dG:
	k3 = tG
	goto dH
dI:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(l == 27) != 0 {
		goto gl
	}
	k5 = di
gm:
	tM = m.G1
	if tM == 0 {
		goto m
	}
	gu = k5
	goto dJ
gl:
	k4 = 0
	m.StepsLeft = c - 1
	tK = Fn1857(m, b, 68, dj, k4, k4)
	a = m.M
	c = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		n = di
		o = gt
		p = dh
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 27
		goto a
	}
	k5 = tK
	goto gm
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu + 1
	tO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eF = tO + gu*20
	*(*int32)(unsafe.Add(a, uint32(eF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(eF))) = 68
	goto m
dL:
	k6 = H
	goto dM
dO:
	m.StepsLeft = c
	return k7
}
func Fn2895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, qu, qv, qw, qx, qy, G, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, gI, gJ, j3, j4, gK, j5, j6, j7, gL int32
	var j8, j9, ka, kb, kc, kd, ke, qP, qQ, qR, qS, qT, qU, qV, kf, qW int32
	var qX, kg, gM, ec, gN, qY, kh, ki, gO, gP, gQ, kj, kk, kl, km, kn int32
	var gR, ed, ko, qZ, kp, kq, kr, q0, ks, kt, ku, kv, kw, kx, ky, kz int32
	var gS, gT, cC, kA, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, q1, kB, kC, kD, kE, aI, au, g7, kF, g8, g9, ha, L, hb, av int32
	var aw, aJ, kG, hc, am, ax, hd, q2, kH, q3, ee, W, q4, kI, ay, kJ int32
	var kK, he, ef, hf, an, hg, q5, kL, q6, eg, az, q7, hh, hi, hj, hk int32
	var kM, kN, kO, kP, hl, cD, kQ, kR, kS, kT, kU, kV, kW, bS, kX, kY int32
	var eh, q8, kZ, q9, O, hm, ei, ra, k0, k1, cE, ej, k2, k3, k4, rb int32
	var cF, ek, el, rc, k5, rd, k6, re, rf, rg, rh, aK, em, a6, ri, hn int32
	var rj, rk, k7, k8, rl, rm, en, k9, eo, rn, la, lb, lc, cG, cH, cI int32
	var ro, ho, rp, ld, le, ep, a7, cJ, cK, rq, hp, lf, rr, hq, hr, hs int32
	var rs, lg, lh, li, lj, ht, cL, hu, lk, ll, lm, hv, hw, bT, aL, rt int32
	var cM, ru, hx, ln, hy, lo, lp, rv, P, cN, eq, bU, rw, lq, rx, ry int32
	var rz, rA, rB, aM, er, a8, rC, lr, rD, rE, ls, lt, rF, rG, es, lu int32
	var et, rH, lv, lw, lx, cO, cP, a9, rI, hz, eu, hA, ly, lz, cQ, bV int32
	var bW, bX, bY, bZ, rJ, ev, lA, lB, lC, lD, rK, rL, lE, b0, lF, ew int32
	var b1, ex, ey, ez, eA, rM, eB, lG, lH, hB, rN, lI, lJ, hC, cR, lK int32
	var hD, lL, hE, lM, lN, lO, hF, lP, lQ, lR, lS, lT, lU, lV, rO, hG int32
	var rP, lW, lX, lY, lZ, l2, l3, E, hH, cS, aN, aO, hI, aA, eC, d int32
	var h, H, aB, i, aC, F, aD, rQ, rR, l4, l5, l6, hJ, ao, c, rS int32
	var rT, rU, l7, rV, rW, l8, l9, rX, rY, b2, cT, cU, rZ, ma, r0, r1 int32
	var r2, eD, r3, mb, eE, r4, mc, hK, r5, r6, r7, cV, r8, r9, sa, md int32
	var eF, eG, hL, f, sb, me, mf, mg, mh, eH, hM, hN, sc, mi, mj, mk int32
	var cW, ml, X, mm, hO, ba, bb, ap, bc, sd, hP, mn, se, eI, eJ, sf int32
	var mo, eK, eL, eM, sg, sh, si, bd, sj, sk, be, Y, sl, sm, sn, eN int32
	var so, sp, eO, sq, sr, ss, hQ, st, su, sv, sw, sx, mp, mq, mr, eP int32
	var sy, sz, cX, sA, sB, sC, hR, ms, sD, sE, mt, mu, hS, mv, mw, sF int32
	var hT, mx, my, mz, mA, mB, mC, eQ, mD, eR, bf, bg, sG, aE, b3, b4 int32
	var sH, mE, mF, mG, sI, mH, mI, mJ, eS, eT, mK, mL, mM, mN, mO, mP int32
	var mQ, hU, mR, mS, mT, mU, mV, mW, mX, aq, sJ, aF, g, hV, eU, eV int32
	var eW, eX, aP, sK, mY, mZ, eY, hW, m0, m1, hX, ab, eZ, hY, m2, sL int32
	var e0, sM, m3, m4, sN, m5, sO, sP, cY, cZ, e1, m6, m7, m8, m9, hZ int32
	var h0, h1, bh, bi, sQ, sR, na, sS, nb, e2, c0, bj, sT, nc, sU, sV int32
	var c1, b5, sW, nd, sX, sY, sZ, e3, s0, ne, c2, s1, s2, s3, c3, s4 int32
	var nf, ng, s5, h2, s6, h3, nh, s7, s8, s9, e4, ni, ta, tb, tc, h4 int32
	var td, nj, nk, te, e5, nl, tf, tg, th, h5, ti, tj, nm, nn, no, h6 int32
	var h7, c4, tk, tl, ar, e6, tm, h8, e7, e8, tn, np, to, nq, nr, h9 int32
	var ns, nt, bk, bl, bm, bn, bo, bp, bq, br, bs, tp, nu, c5, b6, b7 int32
	var c6, ac, b8, c7, ad, ae, tq, tr, nv, e9, ia, as, ts, nw, nx, ny int32
	var bt, c8, b9, ib, tt, tu, fa, tv, fb, tw, tx, fc, ca, ty, tz, fd int32
	var tA, tB, tC, ic, tD, tE, tF, tG, tH, nz, nA, nB, id, tI, tJ, fe int32
	var tK, tL, tM, tN, nC, ie, cb, ff, tO, nD, fg, nE, nF, nG, nH, nI int32
	var c9, cc, cd, ce, tP, fh, tQ, tR, fi, tS, tT, fj, tU, tV, tW, ig int32
	var tX, tY, tZ, t0, t1, nJ, nK, nL, ih, t2, t3, fk, t4, t5, nM, fl int32
	var t6, nN, nO, bu, nP, nQ, ii, nR, N, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, t7, da, ij, db, t8, t9, nS, fm, at, fn, bF, cf, ua int32
	var ub, nT, uc, ud, dc, cg, ue, nU, uf, ug, uh, fo, ui, nV, ik, uj int32
	var uk, ul, ch, um, nW, un, nX, nY, nZ, il, im, uo, up, n0, n1, in int32
	var dd, de, df, dg, bG, dh, di, dj, dk, fp, dl, dm, dn, do, dp, dq int32
	var uq, n2, n3, io, ip, ur, iq, fq, ir, fr, is, it, iu, iv, iw, fs int32
	var ix, iy, iz, iA, iB, iC, iD, us, ft, fu, fv, fw, fx, iE, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, ut, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, fJ, iP, iQ, iR, iS, iT, iU, uu, n4, n5, dr, Z int32
	var ds, ci, aQ, V, bH, bI, bJ, S, af, aR, aS, I, aT, ag, aU, uv int32
	var n6, iV, dt, uw, n7, fK, aV, ux, uy, du, ah, uz, n8, uA, uB, uC int32
	var fL, uD, n9, iW, uE, uF, uG, uH, fM, uI, oa, ob, uJ, oc, uK, fN int32
	var uL, od, oe, uM, of, iX, uN, og, K, iY, iZ, i0, dv, uO, aG, i1 int32
	var oh, dw, oi, oj, cj, i2, i3, i4, uP, uQ, uR, uS, i5, uT, ok, ol int32
	var om, on, oo, op, oq, or, dx, fO, dy, dz, uU, i6, os, ot, ou, dA int32
	var aW, uV, ov, ow, uW, uX, uY, uZ, ck, dB, ox, bK, oy, oz, aa, u0 int32
	var u1, i7, oA, u2, u3, u4, fP, oB, u5, u6, u7, i8, u8, oC, oD, u9 int32
	var fQ, oE, va, vb, vc, i9, vd, ve, bL, ja, oF, oG, cl, oH, cm, vf int32
	var oI, oJ, oK, oL, oM, oN, fR, oO, jb, jc, oP, oQ, oR, oS, jd, oT int32
	var je, oU, vg, jf, oV, oW, oX, jg, oY, oZ, o0, o1, o2, o3, jh, fS int32
	var fT, fU, fV, fW, cn, vh, o4, o5, vi, o6, o7, o8, o9, pa, pb, vj int32
	var vk, dC, fX, ji, fY, jj, jk, jl, jm, jn, jo, jp, vl, vm, fZ, vn int32
	var vo, f0, vp, vq, vr, jq, vs, vt, vu, vv, vw, pc, pd, pe, vx, vy int32
	var f1, vz, vA, pf, vB, dD, pg, ph, f2, f3, f4, vC, vD, pi, f5, pj int32
	var pk, f6, f7, jr, vE, pl, pm, js, vF, pn, vG, po, pp, pq, pr, ps int32
	var vH, pt, jt, ju, f8, jv, vI, vJ, pu, dE, pv, pw, px, py, dF, dG int32
	var co, dH, vK, jw, jx, vL, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, vM, vN, vO, vP, vQ, vR, J, vS, vT int32
	var vU int32
	var jy, vV, vW, vX, pz, f9, pA, dI, pB, dJ, ga, gb, vY, pC, pD, pE int64
	var pF, jz, jA, jB, jC, jD, aX, e, gc, pG, dK, dL, dM, dN, pH, jE int64
	var gd, ge, cp, aY, pI, dO, dP, dQ, pJ, dR, gf, gg, pK, aZ, gh, cq int64
	var a0, pL, bM, vZ, pM, cr, cs, gi, gj, gk, pN, pO, T, a1, U, dS int64
	var gl, jF, v0, aH, pP, dT, pQ, pR, gm, gn, jG, v1, pS, pT, jH, dU int64
	var ct, bN, v2, dV, pU, gp, jI, pV, pW, pX, pY, gq, jJ, Q, gr, pZ int64
	var jK, gs, p0, a2, cu, p1, p2, jL, p3, p4, dW, p5, dX, cv, cw, bO int64
	var bP, bQ, ai, aj, ak, gt, gu, bR, gv, p6, a3, cx, p7, p8, dY, dZ int64
	var d0, jM, jN, jO, gw, gx, gy, jP, jQ, jR, al, a4, a5, d1, jS, jT int64
	var p9, gz, jU, v3, qa, qb, qc, d2, v4, qd, qe, cy, jV, v5, v6, cz int64
	var gA, v7, jW, qf, jX, cA, v8, jY, qg, qh, d3, qi, d4, jZ, d5, gB int64
	var d6, cB, d7, gC, d8, d9, j0, qj, qk, ea, eb, ql, qm, qn, v9, qo int64
	var wa, gD, gE, gF, wb, qp, qq, qr, gG, j1, j2, gH, qs, qt, wc, B int64
	var C, D int64
	_, _, _, _, _, _, _, _ = su, sw, tE, tG, tY, t0, vt, vv
	R = 0
	jy = 0
	qu = m.G1
	if qu == 2 {
		goto I
	}
	gI = l0
	gJ = l1
	j3 = R
	j4 = R
	gK = R
	j5 = R
	j6 = R
	j7 = R
	gL = R
	j8 = R
	j9 = R
	ka = R
	kb = R
	kc = R
	kd = R
	ke = R
	pz = jy
	f9 = jy
	pA = jy
J:
	qP = m.G1
	if qP == 2 {
		goto K
	}
	kf = R
L:
	qW = m.G1
	if qW == 0 {
		goto M
	}
	ks = j3
	kt = j4
	ku = gK
	kv = j7
	kw = gL
	kx = j8
	ky = j9
	kz = kd
	pE = pz
	pF = f9
N:
	gS = gI
	gT = gJ
	cC = ks
	kA = kt
	gU = ku
	gV = j5
	gW = j6
	gX = kv
	gY = kw
	gZ = kx
	g0 = ky
	g1 = kf
	g2 = ka
	g3 = kb
	g4 = kc
	g5 = kz
	g6 = ke
	jz = pE
	jA = pF
	jB = pA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = m.G1
	if q1 == 0 {
		goto P
	}
	kC = kA
	kD = gV
	kE = g4
Q:
	aI = gS
	au = gT
	g7 = cC
	kF = kC
	g8 = gU
	g9 = kD
	ha = gW
	L = gX
	hb = gY
	av = gZ
	aw = g0
	aJ = g1
	kG = g2
	hc = g3
	am = kE
	ax = g5
	hd = g6
	jC = jz
	jD = jA
	aX = jB
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = m.G1
	if q2 == 0 {
		goto S
	}
	ee = kF
	W = kG
T:
	q4 = m.G1
	if q4 == 0 {
		goto U
	}
	kI = hb
	ay = hd
V:
	kJ = g7
	kK = ee
	he = g8
	ef = g9
	hf = ha
	an = kI
	hg = hc
	e = jC
	gc = jD
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = m.G1
	if q5 == 0 {
		goto X
	}
	eg = kJ
	az = kK
Y:
	q7 = m.G1
	if q7 == 0 {
		goto Z
	}
	kS = eg
	kT = he
	kU = hf
	kV = hg
	pH = gc
aa:
	kW = kS
	bS = kT
	kX = ef
	kY = kU
	eh = kV
	jE = pH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = m.G1
	if q8 == 0 {
		goto ac
	}
	O = kW
	hm = kX
	ei = kY
ad:
	ra = m.G1
	if ra == 0 {
		goto ae
	}
	cF = hm
	ek = ei
	el = eh
	ge = jE
af:
	rc = m.G1
	if cF != 0 {
		goto ag
	}
	k5 = 1
ah:
	if k5 != 0 {
		goto ai
	}
aj:
	rg = m.G1
	if rg == 0 {
		goto ak
	}
	aK = cF
al:
	em = ek
	a6 = el
	cp = ge
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(aJ == 1) != 0 {
		goto am
	}
an:
	rk = m.G1
	if rk == 0 {
		goto ao
	}
	lb = em
	lc = a6
	pI = cp
ap:
	cG = aK
	cH = lb
	cI = lc
	dO = pI
c:
	ro = m.G1
	if ro == 0 {
		goto aq
	}
	ld = O
	le = cG
ar:
	ep = ld
	a7 = le
	cJ = cH
	cK = cI
	dP = dO
l:
	rq = m.G1
	if rq|a7 == 0 {
		goto as
	}
	lf = bS
at:
	rr = m.G1
	if rr == 0 {
		goto au
	}
	lm = ep
	hv = lf
	hw = a7
	bT = cJ
	aL = cK
	pK = dP
av:
	rt = m.G1
	if rt == 0 {
		goto aw
	}
	P = lm
	cN = az
	eq = hv
	bU = hw
	gh = pK
ax:
	rw = m.G1
	if cN != 0 {
		goto ay
	}
	lq = 1
az:
	if lq != 0 {
		goto aA
	}
aB:
	rA = m.G1
	if rA == 0 {
		goto aC
	}
	aM = cN
aD:
	er = eq
	a8 = bT
	cq = gh
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(aJ == 3) != 0 {
		goto aE
	}
aF:
	rE = m.G1
	if rE == 0 {
		goto aG
	}
	lw = er
	lx = a8
	pL = cq
aH:
	cO = aM
	cP = lw
	a9 = lx
	bM = pL
d:
	rI = m.G1
	if rI == 0 {
		goto aI
	}
	ly = cO
	lz = cP
	pM = e
aJ:
	cQ = P
	bV = ly
	bW = lz
	bX = bU
	bY = a9
	bZ = aL
	cr = pM
	cs = bM
e:
	rJ = m.G1
	if rJ == 0 {
		goto aK
	}
	lC = cQ
	lD = an
aL:
	rK = m.G1
	if rK == 0 {
		goto aM
	}
	lE = lC
aN:
	b0 = lE
	lF = bV
	ew = bW
	b1 = bX
	ex = bY
	ey = lD
	ez = bZ
	eA = ay
	gi = cr
	gj = cs
aO:
	rM = m.G1
	if rM == 0 {
		goto aP
	}
	lH = lF
	hB = am
aQ:
	rN = m.G1
	if rN == 0 {
		goto aR
	}
	lJ = lH
aS:
	hC = aI
	cR = au
	lK = b0
	hD = lJ
	lL = ew
	hE = b1
	lM = ex
	lN = L
	lO = ey
	hF = av
	lP = aw
	lQ = aJ
	lR = W
	lS = ez
	lT = hB
	lU = ax
	lV = eA
	gk = gi
	pN = gj
	pO = aX
aT:
	rO = m.G1
	if rO == 0 {
		goto aU
	}
	lX = hC
	lY = lP
	lZ = lS
	l2 = lU
aV:
	l3 = lX
	E = cR
	hH = lK
	cS = hD
	aN = lL
	aO = hE
	hI = lM
	aA = lN
	eC = lO
	d = hF
	h = lY
	H = lQ
	aB = lR
	i = lZ
	aC = lT
	F = l2
	aD = lV
	T = gk
	a1 = pN
	U = pO
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = m.G1
	if rQ == 0 {
		goto aX
	}
	hJ = l3
	ao = hH
	c = hI
aY:
	rS = m.G1
	if rS == 0 {
		goto aZ
	}
	b2 = hJ
	cT = cS
	cU = eC
a0:
	rZ = m.G1
	if cT != 0 {
		goto a1
	}
	ma = 1
a2:
	if ma != 0 {
		goto a3
	}
	eE = cT
a4:
	r4 = m.G1
	if r4 == 0 {
		goto a5
	}
	hK = ao
	dS = a1
a6:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(H == 5) != 0 {
		goto a7
	}
	cV = cU
a8:
	r8 = m.G1
	if r8 == 0 {
		goto a9
	}
	md = hK
ba:
	eF = b2
	eG = md
	hL = eE
	f = cV
	gl = dS
n:
	sb = m.G1
	if sb == 0 {
		goto bb
	}
	eH = eG
	hM = hL
	hN = aN
bc:
	sc = m.G1
	if sc == 0 {
		goto bd
	}
	mj = hM
	mk = aC
be:
	cW = eF
	ml = eH
	X = mj
	mm = hN
	hO = aO
	ba = aA
	bb = aB
	ap = mk
	bc = aD
	jF = gl
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = m.G1
	if sd == 0 {
		goto bg
	}
	eI = ml
	eJ = mm
bh:
	sf = m.G1
	if sf == 0 {
		goto bi
	}
	eK = eI
	eL = eJ
	eM = hO
	aH = jF
bj:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(H == 6) != 0 {
		goto bk
	}
	bd = eM
bl:
	sj = m.G1
	if sj == 0 {
		goto bm
	}
	be = eK
	Y = eL
bn:
	sl = m.G1
	if sl == 0 {
		goto bo
	}
	eN = cW
bp:
	so = m.G1
	if so == 0 {
		goto bq
	}
	eO = eN
br:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(H == 7) != 0 {
		goto bs
	}
	hQ = be
bt:
	st = m.G1
	if st == 0 {
		goto bu
	}
	mq = eO
bv:
	mr = mq
	eP = hQ
bw:
	sy = m.G1
	if sy == 0 {
		goto bx
	}
	cX = mr
by:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(H == 8) != 0 {
		goto bz
	}
bA:
	sC = m.G1
	if sC == 0 {
		c5 = cX
		b6 = eP
		b7 = X
		c6 = Y
		ac = bd
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ai = T
		aj = aH
		ak = U
		goto f
	}
	hR = cX
	ms = eP
bB:
	sD = m.G1
	if sD == 0 {
		goto bC
	}
	mu = hR
	hS = ms
	mv = Y
	mw = bd
	pP = aH
bD:
	sF = m.G1
	if sF != 0 {
		goto bE
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS+36)))
	mx = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = my
	mz = hT
	mA = mx
	mB = my
	mC = 0
bF:
	eQ = mu
	mD = mz
	eR = mA
	bf = mB
	dT = pP
	bg = mC
bG:
	sG = m.G1
	if sG == 0 {
		goto bH
	}
	mL = mD
	mM = X
	mN = eR
	mO = bb
	mP = ap
	mQ = bc
bI:
	hU = eQ
	mR = mL
	mS = mM
	mT = mN
	mU = bf
	mV = bg
	mW = mO
	mX = mP
	aq = mQ
	pR = dT
bJ:
	sJ = m.G1
	if sJ == 0 {
		goto bK
	}
	aF = mU
	g = mV
bL:
	hV = hU
	eU = mR
	eV = mS
	eW = mT
	eX = mW
	aP = mX
	gm = T
	gn = pR
	jG = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = m.G1
	if sK == 0 {
		goto bM
	}
	hZ = hV
	h0 = eU
	h1 = eV
	bh = eW
	bi = eX
	gq = gm
	jJ = gn
	Q = jG
bN:
	sQ = m.G1
	if sQ == 0 {
		goto bO
	}
	e2 = hZ
	c0 = h0
	bj = h1
	jK = jJ
bP:
	sT = m.G1
	if sT == 0 {
		goto bQ
	}
	c1 = e2
	b5 = c0
	a2 = gq
	cu = jK
bR:
	sW = m.G1
	if c1 != 0 {
		goto bS
	}
	nd = 1
bT:
	if nd == 0 {
		c2 = c1
		goto p
	}
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(H == 9) != 0 {
		goto bU
	}
	e3 = c1
bV:
	s0 = m.G1
	if s0 == 0 {
		goto bW
	}
	c2 = e3
p:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(H == 10) != 0 {
		goto bX
	}
	c3 = b5
bY:
	s4 = m.G1
	if s4 == 0 {
		goto bZ
	}
b0:
	nf = c2
	ng = c3
	p1 = a2
	p2 = cu
b1:
	s5 = m.G1
	if s5 == 0 {
		goto b2
	}
	nm = nf
	nn = bh
b3:
	no = nm
	h6 = ng
	h7 = bj
	c4 = nn
	cv = p1
	cw = p2
b4:
	tk = m.G1
	if tk == 0 {
		goto b5
	}
	bk = no
	bl = h6
	bm = h7
	bn = c4
	bo = aF
	bp = g
	bq = bi
	br = aP
	bs = aq
	bO = cv
	bP = cw
	bQ = Q
b:
	tp = m.G1
	if tp != 0 {
		goto b6
	}
	nu = 0
b7:
	c5 = bk
	b6 = bl
	b7 = bm
	c6 = bn
	ac = nu
	b8 = bp
	c7 = bq
	ad = br
	ae = bs
	ai = bO
	aj = bP
	ak = bQ
f:
	tq = m.G1
	if tq == 0 {
		goto b8
	}
	e9 = c5
	ia = c6
	as = c7
b9:
	ts = m.G1
	if ts == 0 {
		goto ca
	}
	nw = b6
	nx = b7
cb:
	ny = e9
	bt = nw
	c8 = nx
	b9 = ia
	ib = b8
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = m.G1
	if tt == 0 {
		goto cd
	}
	fa = ny
ce:
	tv = m.G1
	if tv == 0 {
		goto cf
	}
	fc = fa
	ca = ib
cg:
	ty = m.G1
	if ty == 0 {
		goto ch
	}
	fd = fc
ci:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(H == 11) != 0 {
		goto cj
	}
	ic = b9
ck:
	tD = m.G1
	if tD == 0 {
		goto cl
	}
	nA = fd
cm:
	nB = nA
	id = ic
cn:
	tI = m.G1
	if tI == 0 {
		goto co
	}
	fe = nB
cp:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(H == 12) != 0 {
		goto cq
	}
cr:
	tM = m.G1
	if tM == 0 {
		goto cs
	}
	nC = id
ct:
	ie = fe
	cb = nC
	ff = ca
q:
	tO = m.G1
	if tO == 0 {
		goto cu
	}
	nF = ie
	nG = bt
	nH = c8
cv:
	nI = nF
	c9 = nG
	cc = nH
	cd = cb
	ce = ff
cw:
	tP = m.G1
	if tP != 0 {
		goto cx
	}
	fh = base.B2i32(f == d+32)
cy:
	tQ = m.G1
	if tQ == 0 {
		goto cz
	}
	fi = fh
cA:
	tS = m.G1
	if tS == 0 {
		goto cB
	}
	fj = fi
cC:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(H == 13) != 0 {
		goto cD
	}
	ig = c9
cE:
	tX = m.G1
	if tX == 0 {
		goto cF
	}
	nK = fj
cG:
	nL = nK
	ih = ig
cH:
	t2 = m.G1
	if t2 == 0 {
		goto cI
	}
	fk = nL
cJ:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(H == 14) != 0 {
		goto cK
	}
cL:
	nM = fk
	fl = ih
cM:
	t6 = m.G1
	if t6 == 0 {
		goto cN
	}
	nO = nM
	bu = E
	nP = fl
	nQ = cc
	ii = cd
	nR = ac
	N = c
	bv = ce
	bw = f
	bx = d
	by = h
	bz = H
	bA = as
	bB = i
	bC = ad
	bD = F
	bE = ae
	gt = ai
	gu = aj
	bR = ak
cO:
	t7 = m.G1
	if t7 == 0 {
		goto cP
	}
	fm = nO
	at = nP
	fn = nQ
	bF = ii
	cf = nR
cQ:
	ua = m.G1
	if ua == 0 {
		goto cR
	}
	dc = fm
	cg = fn
	a3 = gt
	cx = gu
cS:
	ue = m.G1
	if dc != 0 {
		goto cT
	}
	nU = 1
cU:
	if nU != 0 {
		goto cV
	}
	ik = dc
cW:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(bz == 16) != 0 {
		goto cX
	}
	ch = cg
cY:
	um = m.G1
	if um != 0 {
		goto cZ
	}
	nW = base.B2i32(ch == 0)
	if ch == 0 {
		iF = nW
		iG = bu
		iH = at
		iI = ch
		iJ = bF
		iK = cf
		iL = N
		iM = bv
		iN = bw
		iO = bx
		fJ = by
		iP = bz
		iQ = bA
		iR = bB
		iS = bC
		iT = bD
		iU = bE
		jP = a3
		jQ = cx
		jR = bR
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ch
	*(*uint32)(unsafe.Add(a, uint32(N)+12)) = uint32(a3)
	un = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nX = nW
	nY = un
c0:
	nZ = nX
	il = ch
	p7 = a3
	p8 = cx
	im = nY
c1:
	uo = m.G1
	if uo == 0 {
		goto c2
	}
	n1 = nZ
c3:
	in = n1
	dd = bu
	de = at
	df = il
	dg = bF
	bG = cf
	dh = N
	di = im
	dj = bw
	dk = bx
	fp = by
	dl = bz
	dm = bA
	dn = bB
	do = bC
	dp = bD
	dq = bE
	dY = p7
	dZ = p8
	d0 = bR
s:
	uq = m.G1
	if uq == 0 {
		goto c4
	}
	io = in
	ip = fp
c5:
	ur = m.G1
	if ur == 0 {
		dr = io
		Z = dd
		ds = de
		ci = df
		aQ = dg
		V = bG
		bH = dh
		bI = di
		bJ = dj
		S = dk
		af = ip
		aR = dl
		aS = dm
		I = dn
		aT = do
		ag = dp
		aU = dq
		al = dY
		a4 = dZ
		a5 = d0
		goto g
	}
	iq = io
	fq = dd
	ir = de
	fr = df
	is = dg
	it = bG
	iu = dh
	iv = di
	iw = dj
	fs = dk
	ix = ip
	iy = dl
	iz = dm
	iA = dn
	iB = do
	iC = dp
	iD = dq
	jM = dY
	jN = dZ
	jO = d0
t:
	us = m.G1
	if us == 0 {
		goto c6
	}
	ft = iq
	fu = fq
	fv = ir
	fw = fr
	fx = is
	iE = it
	fy = iu
	fz = iv
	fA = iw
	fB = fs
	fC = ix
	fD = iy
	fE = iz
	fF = iA
	fG = iB
	fH = iC
	fI = iD
	gw = jM
	gx = jN
	gy = jO
u:
	ut = m.G1
	if ut == 0 {
		goto c7
	}
	iF = ft
	iG = fu
	iH = fv
	iI = fw
	iJ = fx
	iK = iE
	iL = fy
	iM = fz
	iN = fA
	iO = fB
	fJ = fC
	iP = fD
	iQ = fE
	iR = fF
	iS = fG
	iT = fH
	iU = fI
	jP = gw
	jQ = gx
	jR = gy
r:
	uu = m.G1
	if uu == 0 {
		goto c8
	}
	n4 = iK
	n5 = fJ
c9:
	dr = iF
	Z = iG
	ds = iH
	ci = iI
	aQ = iJ
	V = n4
	bH = iL
	bI = iM
	bJ = iN
	S = iO
	af = n5
	aR = iP
	aS = iQ
	I = iR
	aT = iS
	ag = iT
	aU = iU
	al = jP
	a4 = jQ
	a5 = jR
g:
	uv = m.G1
	if uv == 0 {
		goto da
	}
	iV = dr
	dt = ds
db:
	uw = m.G1
	if uw == 0 {
		goto dc
	}
	fK = iV
	aV = ci
dd:
	ux = m.G1
	if ux == 0 {
		goto de
	}
	du = fK
	ah = dt
df:
	uz = m.G1
	if du != 0 {
		goto dg
	}
	n8 = 1
dh:
	if n8 != 0 {
		goto di
	}
	iW = du
dj:
	uE = m.G1
	if uE != 0 {
		goto dk
	}
	d1 = base.I64_extend_i32_u(ah)
dl:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(aR == 18) != 0 {
		goto dm
	}
	fM = iW
dn:
	uI = m.G1
	if fM != 0 {
		goto do
	}
	oa = 1
dp:
	if oa == 0 {
		fN = fM
		jT = d1
		goto dq
	}
	ob = fM
	jS = d1
dr:
	uJ = m.G1
	if uJ == 0 {
		goto ds
	}
	fN = ob
	jT = jS
dq:
	uL = m.G1
	if uL == 0 {
		goto dt
	}
	of = fN
	iX = ah
	p9 = jT
du:
	uN = m.G1
	if uN == 0 {
		goto dv
	}
	og = of
dw:
	K = og
	iY = iX
	iZ = aV
	i0 = V
	dv = af
	gz = p9
v:
	uO = m.G1
	if uO == 0 {
		goto dx
	}
	dC = iY
	fX = iZ
	ji = aQ
	fY = i0
	jj = bH
	jk = bI
	jl = bJ
	jm = dv
	jn = aS
	jo = aT
	jp = aU
	gG = al
	j1 = gz
	j2 = a5
dy:
	vl = m.G1
	if vl == 0 {
		goto dz
	}
	fZ = fX
dA:
	vn = m.G1
	if vn == 0 {
		goto dB
	}
	f0 = fZ
dC:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(aR == 19) != 0 {
		goto dD
	}
	jq = f0
dE:
	vs = m.G1
	if vs == 0 {
		goto dF
	}
	pd = jq
dG:
	pe = pd
dH:
	vx = m.G1
	if vx == 0 {
		goto dI
	}
	f1 = pe
dJ:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(aR == 20) != 0 {
		goto dK
	}
dL:
	pf = f1
dM:
	vB = m.G1
	if vB == 0 {
		goto dN
	}
	pg = pf
	ph = fY
dO:
	f2 = dC
	f3 = pg
	f4 = ph
	gH = gG
i:
	vC = m.G1
	if vC == 0 {
		goto dP
	}
	pi = f2
dQ:
	f5 = Z
	pj = pi
	pk = f3
	f6 = f4
	f7 = S
	jr = I
	qs = gH
dR:
	vE = m.G1
	if vE == 0 {
		goto dS
	}
	po = f5
	pp = pk
	pq = f6
	pr = f7
	ps = jr
	qt = qs
dT:
	vH = m.G1
	if vH == 0 {
		goto dU
	}
	px = pp
	py = pq
dV:
	dF = po
	dG = px
	co = py
	dH = pr
h:
	vK = m.G1
	if vK == 0 {
		goto dW
	}
dX:
	jw = co
	jx = dH
w:
	vL = m.G1
	if vL == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 88
	qy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, uint32(G)))
	qA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	vV = *(*int64)(unsafe.Add(a, uint32(G)+24))
	qE = *(*int32)(unsafe.Add(a, uint32(G)+32))
	vW = *(*int64)(unsafe.Add(a, uint32(G)+36))
	qF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	qG = *(*int32)(unsafe.Add(a, uint32(G)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(G)+52))
	qI = *(*int32)(unsafe.Add(a, uint32(G)+56))
	qJ = *(*int32)(unsafe.Add(a, uint32(G)+60))
	qK = *(*int32)(unsafe.Add(a, uint32(G)+64))
	qL = *(*int32)(unsafe.Add(a, uint32(G)+68))
	qM = *(*int32)(unsafe.Add(a, uint32(G)+72))
	qN = *(*int32)(unsafe.Add(a, uint32(G)+76))
	vX = *(*int64)(unsafe.Add(a, uint32(G)+80))
	qO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gI = qz
	gJ = qO
	j3 = qA
	j4 = qB
	gK = qC
	j5 = qD
	j6 = qE
	j7 = qF
	gL = qG
	j8 = qH
	j9 = qI
	ka = qJ
	kb = qK
	kc = qL
	kd = qM
	ke = qN
	pz = vV
	f9 = vW
	pA = vX
	goto J
a:
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = A
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ + 4
	vR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = z
	*(*int64)(unsafe.Add(a, uint32(J)+80)) = D
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 88
	m.StepsLeft = b
	return 0
K:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	kf = qV
	goto L
M:
	qX = m.G0
	kg = qX - 224
	m.G0 = kg
	gM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(gJ)+32))
	gN = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	qY = *(*int32)(unsafe.Add(a, uint32(gN)+40))
	kh = 0
	ki = base.B2i32(qY == kh)
	if ki == kh {
		goto dZ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(gN)+36))
	vY = *(*int64)(unsafe.Add(a, uint32(qZ)))
	kp = ki
	kq = gK
	kr = gL
	pC = vY
	pD = f9
d0:
	q0 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ks = q0
	kt = kp
	ku = kq
	kv = gM
	kw = kr
	kx = kg
	ky = ec
	kz = ec + 12
	pE = pC
	pF = pD
	goto N
dZ:
	gO = gN + 20
	gP = 0
	dI = 0
	pB = f9
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+16)))
	if kj != 0 {
		gR = gQ
		ed = gP
		ga = dI
		gb = pB
		goto x
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(gQ)))
	kk = 0
	kl = base.B2i32(gP == kk)
	if kl == kk {
		goto d2
	}
	kn = kl
d3:
	gR = kn
	ed = 1
	ga = dJ
	gb = dJ
x:
	ko = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	if ko != 0 {
		gO = ko
		gP = ed
		dI = ga
		pB = gb
		goto d1
	}
	kp = gR
	kq = ed
	kr = kj
	pC = ga
	pD = gb
	goto d0
d2:
	km = base.B2i32(gM == base.B2i32(dJ < dI))
	if gM == base.B2i32(dJ < dI) {
		gR = km
		ed = 1
		ga = dI
		gb = dJ
		goto x
	}
	kn = km
	goto d3
P:
	kB = base.B2i32(cC <= 0)
	if cC <= 0 {
		hC = gS
		cR = gT
		lK = cC
		hD = kB
		lL = gU
		hE = gV
		lM = gW
		lN = gX
		lO = gY
		hF = gZ
		lP = g0
		lQ = g1
		lR = g2
		lS = g3
		lT = g4
		lU = g5
		lV = g6
		gk = jz
		pN = jA
		pO = jB
		goto aT
	}
	kC = kB
	kD = 1
	kE = 0
	goto Q
S:
	kH = *(*int32)(unsafe.Add(a, uint32(ax+am<<2)))
	q3 = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	ee = base.B2i32(q3 <= 0)
	W = kH
	goto T
U:
	if ee != 0 {
		b0 = g7
		lF = ee
		ew = g8
		b1 = g9
		ex = ha
		ey = hb
		ez = hc
		eA = hd
		gi = jC
		gj = jD
		goto aO
	}
	kI = 0
	ay = W + 20
	goto V
X:
	kL = ay + an*24
	q6 = *(*int32)(unsafe.Add(a, uint32(kL)+20))
	eg = base.B2i32(q6 == 0)
	az = kL
	goto Y
Z:
	if eg != 0 {
		lm = eg
		hv = he
		hw = ef
		bT = hf
		aL = hg
		pK = gc
		goto av
	}
	hh = az
	hi = 0
	pG = gc
	dK = 0
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+16)))
	if hk != 0 {
		hl = hj
		cD = hi
		dM = pG
		dN = dK
		goto y
	}
	dL = *(*int64)(unsafe.Add(a, uint32(hj)))
	kM = 0
	kN = base.B2i32(hi == kM)
	if kN == kM {
		goto d5
	}
	kP = kN
d6:
	hl = kP
	cD = 1
	dM = dL
	dN = dL
y:
	kQ = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	if kQ != 0 {
		hh = kQ
		hi = cD
		pG = dM
		dK = dN
		goto d4
	}
	kR = base.B2i32(e == dN)
	if e == dN {
		cQ = kR
		bV = az
		bW = hl
		bX = ef
		bY = cD
		bZ = hk
		cr = e
		cs = dM
		goto e
	}
	kS = kR
	kT = az
	kU = cD
	kV = hk
	pH = dM
	goto aa
d5:
	kO = base.B2i32(L == base.B2i32(dL < dK))
	if L == base.B2i32(dL < dK) {
		hl = kO
		cD = 1
		dM = dL
		dN = dK
		goto y
	}
	kP = kO
	goto d6
ac:
	kZ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+16)))
	O = kZ
	hm = 0
	ei = q9
	goto ad
ae:
	if ei != 0 {
		ep = O
		a7 = hm
		cJ = ei
		cK = eh
		dP = jE
		goto l
	}
	gd = *(*int64)(unsafe.Add(a, uint32(O)))
	k0 = base.B2i32(gd < e)
	k1 = 0
	if k0&base.B2i32(L == k1) == k1 {
		goto d7
	}
	k3 = k0
	k4 = eh
d8:
	rb = *(*int32)(unsafe.Add(a, uint32(O)+52))
	cF = rb
	ek = k3
	el = k4
	ge = gd
	goto af
d7:
	cE = 0
	ej = base.B2i32(e < gd)
	k2 = base.B2i32(ej&base.B2i32(L != cE) == cE)
	if ej&base.B2i32(L != cE) == cE {
		ep = O
		a7 = cE
		cJ = k2
		cK = ej
		dP = gd
		goto l
	}
	k3 = k2
	k4 = ej
	goto d8
ag:
	k5 = rc
	goto ah
ai:
	rd = m.G1
	k6 = 0
	if base.B2i32(rd == k6)|base.B2i32(aJ == k6) != 0 {
		goto d9
	}
ea:
	rf = m.G1
	if rf == 0 {
		cG = cF
		cH = ek
		cI = el
		dO = ge
		goto c
	}
	goto aj
d9:
	m.StepsLeft = b - 1
	Fn2892(m, O, e)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = cF
		q = ek
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = el
		x = am
		y = ax
		z = ay
		B = e
		C = ge
		D = aX
		A = 0
		goto a
	}
	goto ea
ak:
	rh = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aK = rh
	goto al
am:
	hn = 1
	m.StepsLeft = b - 1
	Fn2893(m, aK, O, hn, e)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hn {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = aK
		q = em
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = a6
		x = am
		y = ax
		z = ay
		B = e
		C = cp
		D = aX
		A = hn
		goto a
	}
	goto an
ao:
	k7 = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if k7 != 0 {
		cG = aK
		cH = k7
		cI = a6
		dO = cp
		goto c
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if k8 != 0 {
		cG = aK
		cH = k8
		cI = a6
		dO = cp
		goto c
	}
	rl = *(*int32)(unsafe.Add(a, uint32(O)+72))
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(rl)+4)))
	aY = *(*int64)(unsafe.Add(a, uint32(rm*104+O)+168))
	en = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if en == 0 {
		goto eb
	}
	eo = a6
ec:
	rn = base.B2i32(en == 0)
	if en == 0 {
		em = rn
		a6 = eo
		cp = aY
		goto k
	}
	la = base.B2i32(e < aY)
	if e < aY {
		em = la
		a6 = eo
		cp = aY
		goto k
	}
	lb = la
	lc = eo
	pI = aY
	goto ap
eb:
	k9 = base.B2i32(e <= aY)
	if e <= aY {
		cG = aK
		cH = en
		cI = k9
		dO = aY
		goto c
	}
	eo = k9
	goto ec
aq:
	ho = *(*int32)(unsafe.Add(a, uint32(O)+28))
	rp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	*(*int32)(unsafe.Add(a, uint32(ho)+44)) = 0
	ld = ho
	le = rp
	goto ar
as:
	hp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if hp != 0 {
		kW = ep
		bS = hp
		kX = a7
		kY = cJ
		eh = cK
		jE = dP
		goto ab
	}
	lf = hp
	goto at
au:
	if a7 == 0 {
		goto ed
	}
	ll = a7
ee:
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 1
	jw = ll
	jx = av
	goto w
ed:
	hq = az
	hr = 0
	dQ = 0
	pJ = dP
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if rs != 0 {
		ht = hs
		cL = hr
		gf = dQ
		gg = pJ
		goto z
	}
	dR = *(*int64)(unsafe.Add(a, uint32(hs)))
	lg = 0
	lh = base.B2i32(hr == lg)
	if lh == lg {
		goto eg
	}
	lj = lh
eh:
	ht = lj
	cL = 1
	gf = dR
	gg = dR
z:
	hu = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	if hu != 0 {
		hq = hu
		hr = cL
		dQ = gf
		pJ = gg
		goto ef
	}
	lk = 0
	if cL != 0 {
		cQ = ht
		bV = hu
		bW = cL
		bX = lk
		bY = cJ
		bZ = cK
		cr = gf
		cs = gg
		goto e
	}
	ll = lk
	goto ee
eg:
	li = base.B2i32(L == base.B2i32(dR < dQ))
	if L == base.B2i32(dR < dQ) {
		ht = li
		cL = 1
		gf = dQ
		gg = dR
		goto z
	}
	lj = li
	goto eh
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(cM)))
	ru = base.B2i32(aZ == e)
	if aZ == e {
		cQ = cM
		bV = ru
		bW = hv
		bX = hw
		bY = bT
		bZ = aL
		cr = e
		cs = aZ
		goto e
	}
	hx = 0
	ln = base.B2i32(aZ < e)
	if ln&base.B2i32(L == hx) != 0 {
		lp = ln
		goto A
	}
	hy = base.B2i32(e < aZ)
	lo = hy & base.B2i32(L != 0)
	if lo != 0 {
		lp = hy
		goto A
	}
	cQ = cM
	bV = lo
	bW = hy
	bX = hx
	bY = bT
	bZ = aL
	cr = aZ
	cs = aZ
	goto e
A:
	rv = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	P = cM
	cN = rv
	eq = lp
	bU = hx
	gh = aZ
	goto ax
ay:
	lq = rw
	goto az
aA:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(aJ == 2) != 0 {
		goto ei
	}
ej:
	rz = m.G1
	if rz == 0 {
		cO = cN
		cP = eq
		a9 = bT
		bM = gh
		goto d
	}
	goto aB
ei:
	m.StepsLeft = b - 1
	Fn2892(m, P, e)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		j = aI
		k = au
		l = P
		n = cN
		o = eq
		p = bU
		q = bT
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		B = e
		C = gh
		D = aX
		A = 2
		goto a
	}
	goto ej
aC:
	rB = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aM = rB
	goto aD
aE:
	lr = 1
	m.StepsLeft = b - 1
	Fn2893(m, aM, P, lr, e)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == lr {
		j = aI
		k = au
		l = P
		n = aM
		o = er
		p = bU
		q = a8
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		B = e
		C = cq
		D = aX
		A = 3
		goto a
	}
	goto aF
aG:
	ls = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	if ls != 0 {
		cO = aM
		cP = ls
		a9 = a8
		bM = cq
		goto d
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if lt != 0 {
		cO = aM
		cP = lt
		a9 = a8
		bM = cq
		goto d
	}
	rF = *(*int32)(unsafe.Add(a, uint32(P)+72))
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(rF)+4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(rG*104+P)+168))
	es = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if es == 0 {
		goto ek
	}
	et = a8
el:
	rH = base.B2i32(es == 0)
	if es == 0 {
		er = rH
		a8 = et
		cq = a0
		goto m
	}
	lv = base.B2i32(e < a0)
	if e < a0 {
		er = lv
		a8 = et
		cq = a0
		goto m
	}
	lw = lv
	lx = et
	pL = a0
	goto aH
ek:
	lu = base.B2i32(e <= a0)
	if e <= a0 {
		cO = aM
		cP = es
		a9 = lu
		bM = a0
		goto d
	}
	et = lu
	goto el
aI:
	hz = *(*int32)(unsafe.Add(a, uint32(P)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(hz)+44))
	*(*int32)(unsafe.Add(a, uint32(hz)+44)) = 0
	if eu != 0 {
		iq = aI
		fq = au
		ir = P
		fr = eu
		is = hz
		it = bU
		iu = a9
		iv = L
		iw = an
		fs = av
		ix = aw
		iy = aJ
		iz = W
		iA = aL
		iB = am
		iC = ax
		iD = ay
		jM = e
		jN = bM
		jO = aX
		goto t
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if hA != 0 {
		iq = aI
		fq = au
		ir = P
		fr = eu
		is = hA
		it = bU
		iu = a9
		iv = L
		iw = an
		fs = av
		ix = aw
		iy = aJ
		iz = W
		iA = aL
		iB = am
		iC = ax
		iD = ay
		jM = e
		jN = bM
		jO = aX
		goto t
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(P)))
	ly = eu
	lz = hA
	pM = vZ
	goto aJ
aK:
	ev = an + 1
	lA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	lB = base.B2i32(ev < lA)
	if ev < lA {
		kJ = lB
		kK = bV
		he = bW
		ef = bX
		hf = bY
		an = ev
		hg = bZ
		e = cr
		gc = cs
		goto W
	}
	lC = lB
	lD = ev
	goto aL
aM:
	rL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lE = rL
	goto aN
aP:
	eB = am + 1
	lG = base.B2i32(eB < b0)
	if eB < b0 {
		g7 = b0
		kF = lG
		g8 = ew
		g9 = b1
		ha = ex
		hb = ey
		kG = W
		hc = ez
		am = eB
		hd = eA
		jC = gi
		jD = gj
		goto R
	}
	lH = lG
	hB = eB
	goto aQ
aR:
	lI = base.B2i32(b1 == 0)
	if b1 == 0 {
		gS = aI
		gT = au
		cC = b0
		kA = lI
		gU = ew
		gV = b1
		gW = ex
		gX = L
		gY = ey
		gZ = av
		g0 = aw
		g1 = aJ
		g2 = W
		g3 = ez
		g4 = hB
		g5 = ax
		g6 = eA
		jz = gi
		jA = gj
		jB = aX
		goto O
	}
	lJ = lI
	goto aS
aU:
	*(*int64)(unsafe.Add(a, uint32(cR)+24)) = gk
	hG = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	rP = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(rP)+68))
	if lW != 0 {
		po = cR
		pp = hD
		pq = hE
		pr = hF
		ps = hG
		qt = gk
		goto dT
	}
	lX = lW
	lY = 0
	lZ = hG
	l2 = hG + 12
	goto aV
aX:
	rR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l4 = base.B2i32(h < rR)
	if l4 != 0 {
		l5 = *(*int32)(unsafe.Add(a, uint32(F+h<<2)))
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
		hJ = base.B2i32(1 < l6)
		ao = l6
		c = l5
		goto aY
	}
	dr = l4
	Z = E
	ds = hH
	ci = cS
	aQ = aN
	V = 0
	bH = hI
	bI = aA
	bJ = eC
	S = d
	af = h
	aR = H
	aS = aB
	I = i
	aT = aC
	ag = F
	aU = aD
	al = T
	a4 = a1
	a5 = U
	goto g
aZ:
	if hJ == 0 {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	l9 = d + 32
	rX = base.B2i32(uint32(ao) < 5)
	if uint32(ao) < 5 {
		eF = l8
		eG = ao
		hL = rX
		f = l9
		gl = a1
		goto n
	}
	rY = *(*int32)(unsafe.Add(a, _consts[69]))
	b2 = l8
	cT = rY
	cU = l9
	goto a0
em:
	rT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if rT != 0 {
		goto B
	}
	rU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if rU != 0 {
		goto B
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	rV = base.B2i32(l7 == 0)
	if l7 == 0 {
		nO = rV
		bu = E
		nP = ao
		nQ = cS
		ii = aN
		nR = aO
		N = c
		bv = aA
		bw = eC
		bx = d
		by = h
		bz = H
		bA = aB
		bB = i
		bC = aC
		bD = F
		bE = aD
		gt = T
		gu = a1
		bR = U
		goto cO
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eF = rW
	eG = ao
	hL = cS
	f = d + 32
	gl = a1
	goto n
a1:
	ma = rZ
	goto a2
a3:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(H == 4) != 0 {
		goto en
	}
	eD = cT
eo:
	r3 = m.G1
	if eD != 0 {
		goto ep
	}
	mb = 1
eq:
	if mb == 0 {
		ft = b2
		fu = E
		fv = ao
		fw = eD
		fx = aN
		iE = aO
		fy = c
		fz = aA
		fA = cU
		fB = d
		fC = h
		fD = H
		fE = aB
		fF = i
		fG = aC
		fH = F
		fI = aD
		gw = T
		gx = a1
		gy = U
		goto u
	}
	eE = eD
	goto a4
en:
	m.StepsLeft = b - 1
	r1 = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		j = b2
		k = E
		l = ao
		n = cT
		o = aN
		p = aO
		q = c
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		B = T
		C = a1
		D = U
		A = 4
		goto a
	}
	eD = r1
	goto eo
ep:
	mb = r3
	goto eq
a5:
	mc = ao * 24
	hK = mc
	dS = base.I64_extend_i32_u(mc)
	goto a6
a7:
	m.StepsLeft = b - 1
	r6 = Fn1668(m, dS)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		j = b2
		k = E
		l = hK
		n = eE
		o = aN
		p = aO
		q = c
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		B = T
		C = dS
		D = U
		A = 5
		goto a
	}
	cV = r6
	goto a8
a9:
	r9 = base.B2i32(cV == 0)
	if cV == 0 {
		ft = b2
		fu = E
		fv = r9
		fw = eE
		fx = aN
		iE = aO
		fy = c
		fz = aA
		fA = cV
		fB = d
		fC = h
		fD = H
		fE = aB
		fF = i
		fG = aC
		fH = F
		fI = aD
		gw = T
		gx = dS
		gy = U
		goto u
	}
	sa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = sa
	goto ba
bb:
	me = eG * 24
	mf = 0
	mg = base.B2i32(me == mf)
	if mg == mf {
		goto er
	}
es:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eH = base.B2i32(mh <= 0)
	hM = mg
	hN = mh
	goto bc
er:
	base.MemoryFill(m, f, int32(0), me)
	goto es
bd:
	if eH != 0 {
		hU = eF
		mR = eH
		mS = hM
		mT = hN
		mU = aO
		mV = aA
		mW = aB
		mX = aC
		aq = aD
		pR = gl
		goto bJ
	}
	mi = 0
	mj = mi
	mk = mi
	goto be
bg:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hP
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hP
	mn = X + c
	se = *(*int32)(unsafe.Add(a, uint32(mn+40)))
	eI = mn
	eJ = base.B2i32(se == hP)
	goto bh
bi:
	if eJ != 0 {
		mu = cW
		hS = eI
		mv = eJ
		mw = hO
		pP = jF
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	mo = 20
	v0 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	eK = eI + mo
	eL = d + 16
	eM = d + mo
	aH = v0
	goto bj
bk:
	m.StepsLeft = b - 1
	sh = Fn2820(m, eK, aH, d, eL, eM)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		j = cW
		k = E
		l = eK
		n = X
		o = eL
		p = eM
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 6
		goto a
	}
	bd = sh
	goto bl
bm:
	sk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = base.B2i32(bd == 0)
	Y = sk
	goto bn
bo:
	if be != 0 {
		hR = cW
		ms = be
		goto bB
	}
	sm = base.B2i32(Y == 0)
	if Y == 0 {
		c5 = sm
		b6 = be
		b7 = X
		c6 = Y
		ac = bd
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ai = T
		aj = aH
		ak = U
		goto f
	}
	sn = *(*int32)(unsafe.Add(a, _consts[64]))
	eN = base.B2i32(sn == 0)
	goto bp
bq:
	if eN != 0 {
		mr = eN
		eP = be
		goto bw
	}
	sp = *(*int32)(unsafe.Add(a, _consts[65]))
	eO = sp
	goto br
bs:
	m.StepsLeft = b - 1
	sr = m.T0[eO].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		j = eO
		k = E
		l = be
		n = X
		o = Y
		p = bd
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 7
		goto a
	}
	hQ = sr
	goto bt
bu:
	su = 18698216
	sv = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = sv - hQ
	sw = 18698252
	sx = *(*int32)(unsafe.Add(a, _consts[67]))
	mp = sx - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = mp
	mq = mp
	goto bv
bx:
	sz = *(*int32)(unsafe.Add(a, _consts[68]))
	cX = sz
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		j = cX
		k = E
		l = eP
		n = X
		o = Y
		p = bd
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 8
		goto a
	}
	goto bA
bC:
	sE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mt = *(*int32)(unsafe.Add(a, uint32(d)))
	eQ = hR
	mD = mt
	eR = Y
	bf = sE
	dT = aH
	bg = base.B2i32(Y == mt)
	goto bG
bE:
	mz = hS
	mA = mv
	mB = mw
	mC = ba
	goto bF
bH:
	aE = X + f
	*(*int32)(unsafe.Add(a, uint32(aE))) = eR
	b3 = aE + 16
	pQ = 0
	*(*int64)(unsafe.Add(a, uint32(b3))) = pQ
	b4 = aE + 8
	*(*int64)(unsafe.Add(a, uint32(b4))) = pQ
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = bf
	m.StepsLeft = b - 1
	sH = Fn2907(m, eR, bf, b4, b3)
	a = m.M
	b = m.StepsLeft
	mE = 0
	mF = base.B2i32(sH == mE)
	if mF == mE {
		goto et
	}
	mH = aE + 12
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(bg)
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aE+13))))
	if mI != 0 {
		bk = eQ
		bl = mI
		bm = X
		bn = mH
		bo = bf
		bp = bg
		bq = b3
		br = ap
		bs = b4
		bO = T
		bP = dT
		bQ = U
		goto b
	}
	mJ = X + 24
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = ap + 1
	mK = base.B2i32(eT < eS)
	if eT < eS {
		cW = eQ
		ml = mK
		X = mJ
		mm = eS
		hO = bf
		ba = bg
		bb = b3
		ap = eT
		bc = b4
		jF = dT
		goto bf
	}
	mL = mK
	mM = mJ
	mN = eS
	mO = b3
	mP = eT
	mQ = b4
	goto bI
et:
	*(*uint8)(unsafe.Add(a, uint32(aE+12))) = uint8(bg)
	mG = aE + 13
	sI = 1
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(sI)
	bk = mG
	bl = aE
	bm = X
	bn = mF
	bo = bf
	bp = bg
	bq = b3
	br = ap
	bs = b4
	bO = T
	bP = dT
	bQ = U
	goto b
bK:
	aF = hU & 255
	g = c + 4
	goto bL
bM:
	v1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	mY = eU
	mZ = eV
	eY = eW
	hW = eX
	pS = gm
	pT = gn
	jH = v1
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eY {
		goto ev
	}
	m6 = mY
	m7 = mZ
	m8 = eY
	m9 = hW
	pW = pS
	pX = pT
	pY = jH
ew:
	hZ = base.B2i32(aF == 0)
	h0 = m6
	h1 = m7
	bh = m8
	bi = m9
	gq = pW
	jJ = pX
	Q = pY
	goto bN
ev:
	m0 = 1
	m1 = eY
	hX = hW
	dU = 0
	ct = jH
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = dU + ct
	ab = f + base.I32_wrap_i64(dU)*24
	v2 = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if bN != v2 {
		goto ey
	}
	cY = m0
	cZ = m1
	e1 = hX
	gp = ct
ez:
	jI = base.I64_extend_i32_s(cZ)
	pV = dU + 1
	if pV < jI {
		m0 = cY
		m1 = cZ
		hX = e1
		dU = pV
		ct = gp
		goto ex
	}
	if cY == 0 {
		mY = ab
		mZ = cY
		eY = cZ
		hW = e1
		pS = bN
		pT = jI
		jH = gp
		goto eu
	}
	m6 = ab
	m7 = cY
	m8 = cZ
	m9 = e1
	pW = bN
	pX = jI
	pY = gp
	goto ew
ey:
	eZ = ab + 16
	hY = ab + 8
	m2 = hX
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if bN <= dV {
		goto eB
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ab)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	sM = Fn2907(m, sL, e0, hY, eZ)
	a = m.M
	b = m.StepsLeft
	m3 = 0
	m4 = base.B2i32(sM == m3)
	if m4 == m3 {
		goto eC
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+13)))
	sO = base.B2i32(m5 == 0)
	if m5 == 0 {
		m2 = e0
		goto eA
	}
	bk = sO
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bp = g
	bq = e0
	br = aP
	bs = aq
	bO = bN
	bP = dV
	bQ = ct
	goto b
eB:
	if bN < dV {
		goto eD
	}
	pU = ct
eE:
	sP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = 0
	cZ = sP
	e1 = m2
	gp = pU
	goto ez
eC:
	sN = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+13)) = uint8(sN)
	bk = m4
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bp = g
	bq = e0
	br = aP
	bs = aq
	bO = bN
	bP = dV
	bQ = ct
	goto b
eD:
	pU = dV - dU
	goto eE
bO:
	if hZ == 0 {
		goto eF
	}
	pZ = jJ
eG:
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nb = sS + 15
	e2 = base.B2i32(uint32(nb) <= uint32(na))
	c0 = na
	bj = nb
	jK = pZ
	goto bP
eF:
	gr = Q & 2147483647
	sR = base.B2i32(gr != 0)
	if gr != 0 {
		no = sR
		h6 = h0
		h7 = h1
		c4 = bh
		cv = gq
		cw = gr
		goto b4
	}
	pZ = gr
	goto eG
bQ:
	if e2 != 0 {
		nf = e2
		ng = c0
		p1 = gq
		p2 = jK
		goto b1
	}
	if c0 != 0 {
		goto eH
	}
	nc = 64
eI:
	gs = base.I64_extend_i32_s(nc)
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = gs << 1
	if uint64(gs) < uint64(base.I64_extend_i32_u(bj)) {
		gs = p0
		goto eJ
	}
	sU = *(*int32)(unsafe.Add(a, uint32(g)))
	sV = *(*int32)(unsafe.Add(a, _consts[69]))
	c1 = sV
	b5 = sU
	a2 = gs
	cu = p0
	goto bR
eH:
	nc = c0
	goto eI
bS:
	nd = sW
	goto bT
bU:
	m.StepsLeft = b - 1
	sY = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		j = c1
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		q = c
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		B = a2
		C = cu
		D = Q
		A = 9
		goto a
	}
	e3 = sY
	goto bV
bW:
	ne = base.B2i32(e3 == 0)
	if e3 == 0 {
		c2 = ne
		goto p
	}
	c5 = ne
	b6 = b5
	b7 = bj
	c6 = bh
	ac = 7
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ai = a2
	aj = cu
	ak = Q
	goto f
bX:
	m.StepsLeft = b - 1
	s2 = Fn1671(m, b5, a2)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		j = c2
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		q = c
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		B = a2
		C = cu
		D = Q
		A = 10
		goto a
	}
	c3 = s2
	goto bY
bZ:
	if c3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
		*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(a2)
		goto b0
	}
	c5 = c2
	b6 = c3
	b7 = bj
	c6 = bh
	ac = 7
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ai = a2
	aj = cu
	ak = Q
	goto f
b2:
	h2 = d + 24
	jL = *(*int64)(unsafe.Add(a, uint32(h2)))
	if jL <= Q {
		goto eK
	}
eL:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nm = h2
	nn = tj
	goto b3
eK:
	p3 = 9223372032559808512
	p4 = Q & p3
	if p4 == jL&p3 {
		goto eM
	}
	h3 = 1
	nh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nh + h3
	s7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(nh+s7))) = uint8(h3)
	s8 = *(*int32)(unsafe.Add(a, uint32(g)))
	s9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = s8 + s9
	dW = Q >> 32
	if uint64(dW) <= 127 {
		goto eN
	}
	if uint64(dW) <= 16383 {
		goto eO
	}
	m.StepsLeft = b - 1
	tc = Fn2079(m, e4, dW)
	a = m.M
	b = m.StepsLeft
	h4 = tc
C:
	td = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nj = td + h4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nj
	nk = nj
	p5 = p4
eP:
	te = *(*int32)(unsafe.Add(a, uint32(g)))
	e5 = te + nk
	dX = Q - p5 + 2
	if uint64(dX) <= 127 {
		goto eQ
	}
	if uint64(dX) <= 16383 {
		goto eR
	}
	m.StepsLeft = b - 1
	th = Fn2079(m, e5, dX)
	a = m.M
	b = m.StepsLeft
	h5 = th
D:
	*(*int64)(unsafe.Add(a, uint32(h2))) = Q
	ti = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ti + h5
	goto eL
eM:
	s6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nk = s6
	p5 = jL
	goto eP
eN:
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(dW)
	h4 = h3
	goto C
eO:
	ni = base.I32_wrap_i64(dW)
	ta = ni & 127
	*(*uint8)(unsafe.Add(a, uint32(e4)+1)) = uint8(ta)
	tb = int32(uint32(ni)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(tb)
	h4 = 2
	goto C
eQ:
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(dX)
	h5 = 1
	goto D
eR:
	nl = base.I32_wrap_i64(dX)
	tf = nl & 127
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(tf)
	tg = int32(uint32(nl)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(tg)
	h5 = 2
	goto D
b5:
	tl = base.B2i32(c4 <= 0)
	if c4 <= 0 {
		hV = tl
		eU = h6
		eV = h7
		eW = c4
		eX = bi
		gm = cv
		gn = cw
		jG = Q
		goto o
	}
	ar = f
	e6 = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ar)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	e7 = ar + 8
	e8 = ar + 16
	m.StepsLeft = b - 1
	tn = Fn2907(m, tm, h8, e7, e8)
	a = m.M
	b = m.StepsLeft
	if tn != 0 {
		goto eT
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ar+13))))
	if nq != 0 {
		bk = nq
		bl = ar
		bm = e6
		bn = h8
		bo = aF
		bp = g
		bq = e7
		br = e8
		bs = aq
		bO = cv
		bP = cw
		bQ = Q
		goto b
	}
	nr = ar + 24
	h9 = e6 + 1
	ns = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nt = base.B2i32(ns <= h9)
	if nt == 0 {
		ar = nr
		e6 = h9
		goto eS
	}
	hV = nt
	eU = nr
	eV = h9
	eW = ns
	eX = e7
	aP = e8
	gm = cv
	gn = cw
	jG = Q
	goto o
eT:
	np = ar + 13
	to = 1
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(to)
	bk = np
	bl = ar
	bm = e6
	bn = h8
	bo = aF
	bp = g
	bq = e7
	br = e8
	bs = aq
	bO = cv
	bP = cw
	bQ = Q
	goto b
b6:
	nu = bo
	goto b7
b8:
	tr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e9 = base.B2i32(nv <= 0)
	ia = nv
	as = tr
	goto b9
ca:
	if e9 != 0 {
		nI = e9
		c9 = b6
		cc = b7
		cd = ia
		ce = b8
		goto cw
	}
	nw = f
	nx = 0
	goto cb
cd:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+12))))
	fa = base.B2i32(tu == 0)
	goto ce
cf:
	if fa != 0 {
		ie = fa
		cb = b9
		ff = ib
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	tw = base.B2i32(fb == 0)
	if fb == 0 {
		ie = tw
		cb = b9
		ff = fb
		goto q
	}
	tx = *(*int32)(unsafe.Add(a, _consts[64]))
	fc = base.B2i32(tx == 0)
	ca = fb
	goto cg
ch:
	if fc != 0 {
		nB = fc
		id = b9
		goto cn
	}
	tz = *(*int32)(unsafe.Add(a, _consts[65]))
	fd = tz
	goto ci
cj:
	m.StepsLeft = b - 1
	tB = m.T0[fd].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		j = fd
		k = E
		l = bt
		n = c8
		o = b9
		p = ac
		q = c
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 11
		goto a
	}
	ic = tB
	goto ck
cl:
	tE = 18698216
	tF = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = tF - ic
	tG = 18698252
	tH = *(*int32)(unsafe.Add(a, _consts[67]))
	nz = tH - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = nz
	nA = nz
	goto cm
co:
	tJ = *(*int32)(unsafe.Add(a, _consts[68]))
	fe = tJ
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		j = fe
		k = E
		l = bt
		n = c8
		o = id
		p = ac
		q = c
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 12
		goto a
	}
	goto cr
cs:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nC = tN
	goto ct
cu:
	nD = bt + 24
	fg = c8 + 1
	nE = base.B2i32(fg < cb)
	if fg < cb {
		ny = nE
		bt = nD
		c8 = fg
		b9 = cb
		ib = ff
		goto cc
	}
	nF = nE
	nG = nD
	nH = fg
	goto cv
cx:
	fh = nI
	goto cy
cz:
	if fh != 0 {
		nM = fh
		fl = c9
		goto cM
	}
	tR = *(*int32)(unsafe.Add(a, _consts[64]))
	fi = base.B2i32(tR == 0)
	goto cA
cB:
	if fi != 0 {
		nL = fi
		ih = c9
		goto cH
	}
	tT = *(*int32)(unsafe.Add(a, _consts[65]))
	fj = tT
	goto cC
cD:
	m.StepsLeft = b - 1
	tV = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		j = fj
		k = E
		l = c9
		n = cc
		o = cd
		p = ac
		q = c
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 13
		goto a
	}
	ig = tV
	goto cE
cF:
	tY = 18698216
	tZ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = tZ - ig
	t0 = 18698252
	t1 = *(*int32)(unsafe.Add(a, _consts[67]))
	nJ = t1 - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = nJ
	nK = nJ
	goto cG
cI:
	t3 = *(*int32)(unsafe.Add(a, _consts[68]))
	fk = t3
	goto cJ
cK:
	m.StepsLeft = b - 1
	m.T0[fk].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		j = fk
		k = E
		l = ih
		n = cc
		o = cd
		p = ac
		q = c
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 14
		goto a
	}
	goto cL
cN:
	nN = base.B2i32(0 < as)
	if 0 < as {
		in = nN
		dd = E
		de = fl
		df = cc
		dg = cd
		bG = ac
		dh = c
		di = ce
		dj = f
		dk = d
		fp = h
		dl = H
		dm = as
		dn = i
		do = ad
		dp = F
		dq = ae
		dY = ai
		dZ = aj
		d0 = ak
		goto s
	}
	dr = nN
	Z = E
	ds = fl
	ci = cc
	aQ = cd
	V = ac
	bH = c
	bI = ce
	bJ = f
	S = d
	af = h
	aR = H
	aS = as
	I = i
	aT = ad
	ag = F
	aU = ae
	al = ai
	a4 = aj
	a5 = ak
	goto g
cP:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = da
	ij = *(*int32)(unsafe.Add(a, uint32(N)+36))
	db = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	t8 = base.B2i32(db == da)
	if db == da {
		in = t8
		dd = bu
		de = db
		df = ij
		dg = ii
		bG = da
		dh = N
		di = bv
		dj = bw
		dk = bx
		fp = by
		dl = bz
		dm = bA
		dn = bB
		do = bC
		dp = bD
		dq = bE
		dY = gt
		dZ = gu
		d0 = bR
		goto s
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = base.B2i32(uint32(nS) < uint32(db))
	at = db
	fn = nS
	bF = t9
	cf = da
	goto cQ
cR:
	if fm == 0 {
		goto eU
	}
	if fn != 0 {
		goto eV
	}
	nT = 64
eW:
	gv = base.I64_extend_i32_s(nT)
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = gv << 1
	if uint64(gv) < uint64(base.I64_extend_i32_u(at)) {
		gv = p6
		goto eX
	}
	uc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ud = *(*int32)(unsafe.Add(a, _consts[69]))
	dc = ud
	cg = uc
	a3 = gv
	cx = p6
	goto cS
eU:
	ub = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nZ = fm
	il = ub
	p7 = gt
	p8 = gu
	im = 0
	goto c1
eV:
	nT = fn
	goto eW
cT:
	nU = ue
	goto cU
cV:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(bz == 15) != 0 {
		goto eY
	}
	fo = dc
eZ:
	ui = m.G1
	if fo != 0 {
		goto e0
	}
	nV = 1
e1:
	if nV == 0 {
		iF = fo
		iG = bu
		iH = at
		iI = cg
		iJ = bF
		iK = cf
		iL = N
		iM = bv
		iN = bw
		iO = bx
		fJ = by
		iP = bz
		iQ = bA
		iR = bB
		iS = bC
		iT = bD
		iU = bE
		jP = a3
		jQ = cx
		jR = bR
		goto r
	}
	ik = fo
	goto cW
eY:
	m.StepsLeft = b - 1
	ug = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		j = dc
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		q = N
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		B = a3
		C = cx
		D = bR
		A = 15
		goto a
	}
	fo = ug
	goto eZ
e0:
	nV = ui
	goto e1
cX:
	m.StepsLeft = b - 1
	uk = Fn1671(m, cg, a3)
	a = m.M
	b = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		j = ik
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		q = N
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		B = a3
		C = cx
		D = bR
		A = 16
		goto a
	}
	ch = uk
	goto cY
cZ:
	nX = ik
	nY = bv
	goto c0
c2:
	if at != 0 {
		goto e2
	}
e3:
	up = *(*int32)(unsafe.Add(a, uint32(N)+8))
	n0 = at + up
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n0
	n1 = n0
	goto c3
e2:
	base.MemoryCopy(m, il+im, bF, at)
	goto e3
c4:
	n2 = fp + 1
	n3 = base.B2i32(bG == 0)
	if bG == 0 {
		l3 = n3
		E = dd
		hH = de
		cS = df
		aN = dg
		aO = bG
		hI = dh
		aA = di
		eC = dj
		d = dk
		h = n2
		H = dl
		aB = dm
		i = dn
		aC = do
		F = dp
		aD = dq
		T = dY
		a1 = dZ
		U = d0
		goto aW
	}
	io = n3
	ip = n2
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = 1
	jw = fr
	jx = fs
	goto w
c7:
	dr = ft
	Z = fu
	ds = fv
	ci = fw
	aQ = fx
	V = 7
	bH = fy
	bI = fz
	bJ = fA
	S = fB
	af = fC
	aR = fD
	aS = fE
	I = fF
	aT = fG
	ag = fH
	aU = fI
	al = gw
	a4 = gx
	a5 = gy
	goto g
c8:
	n4 = 7
	n5 = fJ + 1
	goto c9
da:
	n6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iV = base.B2i32(af != n6)
	dt = n6
	goto db
dc:
	if iV != 0 {
		f5 = Z
		pj = dt
		pk = ci
		f6 = V
		f7 = S
		jr = I
		qs = al
		goto dR
	}
	n7 = 0
	if af == 1 {
		dF = Z
		dG = n7
		co = V
		dH = S
		goto h
	}
	fK = base.B2i32(af < 5)
	aV = n7
	goto dd
de:
	if fK != 0 {
		of = fK
		iX = dt
		p9 = a4
		goto du
	}
	if V != 0 {
		f2 = dt
		f3 = aV
		f4 = V
		gH = al
		goto i
	}
	uy = *(*int32)(unsafe.Add(a, _consts[69]))
	du = uy
	ah = af * 48
	goto df
dg:
	n8 = uz
	goto dh
di:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(aR == 17) != 0 {
		goto e4
	}
	fL = du
e5:
	uD = m.G1
	if fL != 0 {
		goto e6
	}
	n9 = 1
e7:
	if n9 == 0 {
		ob = fL
		jS = a4
		goto dr
	}
	iW = fL
	goto dj
e4:
	m.StepsLeft = b - 1
	uB = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		j = du
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		q = bH
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		B = al
		C = a4
		D = a5
		A = 17
		goto a
	}
	fL = uB
	goto e5
e6:
	n9 = uD
	goto e7
dk:
	d1 = a4
	goto dl
dm:
	m.StepsLeft = b - 1
	uG = Fn1668(m, d1)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		j = iW
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		q = bH
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		B = al
		C = d1
		D = a5
		A = 18
		goto a
	}
	fM = uG
	goto dn
do:
	oa = uI
	goto dp
ds:
	oc = 7
	if ah != 0 {
		f2 = ah
		f3 = aV
		f4 = oc
		gH = al
		goto i
	}
	uK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = 0
	iY = ah
	iZ = aV
	i0 = oc
	dv = uK
	gz = jS
	goto v
dt:
	od = 0
	oe = base.B2i32(ah == od)
	if oe == od {
		goto e8
	}
e9:
	uM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = fN
	iY = ah
	iZ = oe
	i0 = V
	dv = uM
	gz = jT
	goto v
e8:
	base.MemoryFill(m, fN, int32(0), ah)
	goto e9
dv:
	base.MemoryFill(m, S+32, int32(0), int32(192))
	if V != 0 {
		f2 = iX
		f3 = aV
		f4 = V
		gH = al
		goto i
	}
	og = S + 32
	goto dw
dx:
	if 0 < dv {
		goto fa
	}
	ok = aQ
	ol = aS
	om = aT
	on = aU
fb:
	oo = K + 24
	op = K + 168
	oq = K + 32
	or = ok
	dx = dv
	fO = ol
	dy = om
	dz = on
	qc = gz
	d2 = a5
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v4 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	i6 = uU
	os = or
	qd = qc
	qe = v4
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i6 <= 0 {
		o3 = os
		qo = qd
		goto E
	}
	ot = i6
	ou = 1
	dA = 0
	cy = qe
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dA*48 + K
	jV = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	v5 = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	uV = *(*int32)(unsafe.Add(a, uint32(ag+dA<<2)))
	v6 = int64(*(*int32)(unsafe.Add(a, uint32(uV)+16)))
	cz = cy - (v5 + v6)
	if base.B2i32(jV <= cy)&base.B2i32(cz <= jV) == 0 {
		goto ff
	}
	ck = ot
	dB = ou
	jX = cy
fg:
	ox = dA + 1
	if ox < ck {
		ot = ck
		ou = dB
		dA = ox
		cy = jX
		goto fe
	}
	if dB == 0 {
		i6 = ck
		os = dB
		qd = cz
		qe = jX
		goto fd
	}
	if ck <= 0 {
		o3 = dB
		qo = cz
		goto E
	}
	bK = oq
	oy = ck
	oz = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(bK-16)))
	aa = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	u0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if u0 != 0 {
		goto fi
	}
fj:
	jY = *(*int64)(unsafe.Add(a, uint32(bK)))
	if jY <= cA {
		goto fk
	}
fl:
	ve = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bL = ve
fm:
	ja = oz + 1
	if ja < bL {
		bK = bK + 48
		oy = bL
		oz = ja
		goto fh
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if bL <= 0 {
		goto fn
	}
	oF = bL & 3
	oG = 0
	if uint32(bL) < 4 {
		goto fo
	}
	cl = oG
	oH = 0
	cm = op
	d5 = jZ
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int64)(unsafe.Add(a, uint32(cm-144)))
	vf = base.B2i32(gB < d5)
	if gB < d5 {
		goto fq
	}
	d6 = d5
fr:
	cB = *(*int64)(unsafe.Add(a, uint32(cm-96)))
	oI = base.B2i32(cB < d6)
	if cB < d6 {
		goto fs
	}
	d7 = d6
ft:
	gC = *(*int64)(unsafe.Add(a, uint32(cm-48)))
	oJ = base.B2i32(gC < d7)
	if gC < d7 {
		goto fu
	}
	d8 = d7
fv:
	d9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	oK = base.B2i32(d9 < d8)
	if d9 < d8 {
		goto fw
	}
	j0 = d8
fx:
	if gB < d5 {
		goto fy
	}
	oL = oH
fz:
	if cB < d6 {
		goto fA
	}
	oM = oL
fB:
	if gC < d7 {
		goto fC
	}
	oN = oM
fD:
	if d9 < d8 {
		goto fE
	}
	fR = oN
fF:
	oO = cm + 192
	jb = cl + 4
	if bL&2147483644 != jb {
		cl = jb
		oH = fR
		cm = oO
		d5 = j0
		goto fp
	}
	if oF == 0 {
		jg = fR
		oY = oO
		oZ = oK
		o0 = vf
		o1 = oJ
		o2 = oI
		qm = d9
		qn = cB
		goto fG
	}
	jc = jb
	oP = fR
	oQ = oK
	oR = oJ
	oS = oI
	qj = j0
	qk = cB
fH:
	jd = jc
	oT = oP
	je = oo + jc*48
	oU = oF
	ea = qj
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int64)(unsafe.Add(a, uint32(je)))
	vg = base.B2i32(eb < ea)
	if eb < ea {
		goto fJ
	}
	ql = ea
fK:
	if eb < ea {
		goto fL
	}
	jf = oT
fM:
	oV = je + 48
	oW = 1
	oX = oU - oW
	if oX != 0 {
		jd = jd + oW
		oT = jf
		je = oV
		oU = oX
		ea = ql
		goto fI
	}
	jg = jf
	oY = oV
	oZ = oQ
	o0 = vg
	o1 = oR
	o2 = oS
	qm = eb
	qn = qk
fG:
	v9 = *(*int64)(unsafe.Add(a, uint32(jg*48+K)+24))
	jh = jg
	fS = oY
	fT = oZ
	fU = o0
	fV = o1
	fW = o2
	gD = v9
	gE = qm
	gF = qn
F:
	cn = jh*48 + K
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = gD
	vh = *(*int32)(unsafe.Add(a, uint32(cn)))
	o4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	o5 = cn + 24
	m.StepsLeft = b - 1
	vi = Fn2907(m, vh, o4, cn+8, o5)
	a = m.M
	b = m.StepsLeft
	if vi != 0 {
		goto fN
	}
fO:
	wb = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if wb != 4611686018427387904 {
		or = fS
		dx = fT
		fO = fU
		dy = fV
		dz = fW
		qc = gE
		d2 = gF
		goto fc
	}
	o6 = fS
	o7 = o4
	o8 = fT
	o9 = fU
	pa = fV
	pb = fW
	qp = gD
	qq = gE
	qr = gF
fP:
	vj = *(*int32)(unsafe.Add(a, uint32(K)+40))
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+4))
	dC = vk
	fX = base.B2i32(S+32 == K)
	ji = o6
	fY = o7
	jj = oq
	jk = oo
	jl = op
	jm = o8
	jn = o9
	jo = pa
	jp = pb
	gG = qp
	j1 = qq
	j2 = qr
	goto dy
fa:
	aG = K
	i1 = ag
	oh = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i1)))
	oi = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	cj = aG + 24
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(cj))) = jU
	i2 = aG + 16
	*(*int64)(unsafe.Add(a, uint32(i2))) = jU
	i3 = aG + 8
	*(*int64)(unsafe.Add(a, uint32(i3))) = jU
	i4 = aG + 4
	*(*int32)(unsafe.Add(a, uint32(i4))) = oj
	*(*int32)(unsafe.Add(a, uint32(aG))) = oi
	m.StepsLeft = b - 1
	uP = Fn2907(m, oi, oj, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uP == 0 {
		goto fR
	}
	qa = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(cj))) = qa
	qb = qa
fS:
	*(*int64)(unsafe.Add(a, uint32(i2))) = qb
	uQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	uR = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.StepsLeft = b - 1
	uS = Fn2907(m, uQ, uR, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uS != 0 {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG+40))) = dw + 4
	i5 = oh + 1
	uT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if i5 < uT {
		aG = aG + 48
		i1 = i1 + 4
		oh = i5
		goto fQ
	}
	ok = dw
	ol = i5
	om = i4
	on = i2
	goto fb
fR:
	v3 = *(*int64)(unsafe.Add(a, uint32(cj)))
	qb = v3
	goto fS
fT:
	*(*int64)(unsafe.Add(a, uint32(cj))) = 4611686018427387904
	goto fU
E:
	wa = *(*int64)(unsafe.Add(a, uint32(K)+24))
	jh = 0
	fS = o3
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gD = wa
	gE = qo
	gF = d2
	goto F
ff:
	ov = aW + 8
	ow = aW + 24
	gA = jV
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz <= gA {
		goto fW
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = v7
	uW = *(*int32)(unsafe.Add(a, uint32(aW)))
	uX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	uY = Fn2907(m, uW, uX, ov, ow)
	a = m.M
	b = m.StepsLeft
	if uY != 0 {
		goto fX
	}
fY:
	jW = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if jW != 4611686018427387904 {
		gA = jW
		goto fV
	}
	o6 = ov
	o7 = dA
	o8 = dx
	o9 = fO
	pa = dy
	pb = dz
	qp = jW
	qq = cz
	qr = d2
	goto fP
fW:
	if cy < gA {
		goto fZ
	}
	qf = cy
f0:
	uZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ck = uZ
	dB = 0
	jX = qf
	goto fg
fX:
	*(*int64)(unsafe.Add(a, uint32(ow))) = 4611686018427387904
	goto fY
fZ:
	qf = gA
	goto f0
fi:
	v8 = *(*int64)(unsafe.Add(a, uint32(bK)))
	if v8 == cA {
		bL = oy
		goto fm
	}
	goto fj
fk:
	qg = 9223372032559808512
	qh = cA & qg
	if qh == jY&qg {
		goto f1
	}
	i7 = 1
	oA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oA + i7
	u2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*uint8)(unsafe.Add(a, uint32(oA+u2))) = uint8(i7)
	u3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	u4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fP = u3 + u4
	d3 = cA >> 32
	if uint64(d3) <= 127 {
		goto f2
	}
	if uint64(d3) <= 16383 {
		goto f3
	}
	m.StepsLeft = b - 1
	u7 = Fn2079(m, fP, d3)
	a = m.M
	b = m.StepsLeft
	i8 = u7
G:
	u8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oC = u8 + i8
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oC
	oD = oC
	qi = qh
f4:
	u9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	fQ = u9 + oD
	d4 = cA - qi + 2
	if uint64(d4) <= 127 {
		goto f5
	}
	if uint64(d4) <= 16383 {
		goto f6
	}
	m.StepsLeft = b - 1
	vc = Fn2079(m, fQ, d4)
	a = m.M
	b = m.StepsLeft
	i9 = vc
H:
	*(*int64)(unsafe.Add(a, uint32(bK))) = cA
	vd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = vd + i9
	goto fl
f1:
	u1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oD = u1
	qi = jY
	goto f4
f2:
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(d3)
	i8 = i7
	goto G
f3:
	oB = base.I32_wrap_i64(d3)
	u5 = oB & 127
	*(*uint8)(unsafe.Add(a, uint32(fP)+1)) = uint8(u5)
	u6 = int32(uint32(oB)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(u6)
	i8 = 2
	goto G
f5:
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(d4)
	i9 = 1
	goto H
f6:
	oE = base.I32_wrap_i64(d4)
	va = oE & 127
	*(*uint8)(unsafe.Add(a, uint32(fQ)+1)) = uint8(va)
	vb = int32(uint32(oE)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(vb)
	i9 = 2
	goto H
fn:
	jh = 0
	fS = ja
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gD = jZ
	gE = cz
	gF = d2
	goto F
fo:
	jc = oG
	oP = 0
	oQ = dx
	oR = dy
	oS = dz
	qj = jZ
	qk = d2
	goto fH
fq:
	d6 = gB
	goto fr
fs:
	d7 = cB
	goto ft
fu:
	d8 = gC
	goto fv
fw:
	j0 = d9
	goto fx
fy:
	oL = cl
	goto fz
fA:
	oM = cl + 1
	goto fB
fC:
	oN = cl + 2
	goto fD
fE:
	fR = cl + 3
	goto fF
fJ:
	ql = eb
	goto fK
fL:
	jf = jd
	goto fM
fN:
	*(*int64)(unsafe.Add(a, uint32(o5))) = 4611686018427387904
	goto fO
dz:
	if fX != 0 {
		pf = fX
		goto dM
	}
	vm = *(*int32)(unsafe.Add(a, _consts[64]))
	fZ = base.B2i32(vm == 0)
	goto dA
dB:
	if fZ != 0 {
		pe = fZ
		goto dH
	}
	vo = *(*int32)(unsafe.Add(a, _consts[65]))
	f0 = vo
	goto dC
dD:
	m.StepsLeft = b - 1
	vq = m.T0[f0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		j = K
		k = Z
		l = dC
		n = f0
		o = ji
		p = fY
		q = jj
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
		B = gG
		C = j1
		D = j2
		A = 19
		goto a
	}
	jq = vq
	goto dE
dF:
	vt = 18698216
	vu = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = vu - jq
	vv = 18698252
	vw = *(*int32)(unsafe.Add(a, _consts[67]))
	pc = vw - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = pc
	pd = pc
	goto dG
dI:
	vy = *(*int32)(unsafe.Add(a, _consts[68]))
	f1 = vy
	goto dJ
dK:
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		j = K
		k = Z
		l = dC
		n = f1
		o = ji
		p = fY
		q = jj
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
		B = gG
		C = j1
		D = j2
		A = 20
		goto a
	}
	goto dL
dN:
	dD = 0
	if dD < dC {
		dF = Z
		dG = dD
		co = dD
		dH = S
		goto h
	}
	pg = dD
	ph = dD
	goto dO
dP:
	vD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	pi = vD
	goto dQ
dS:
	pl = 1
	if pj <= 0 {
		dF = f5
		dG = pl
		co = f6
		dH = f7
		goto h
	}
	pm = 0
	js = ag
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(vF)+8)) = 0
	pn = pm + 1
	vG = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	if pn < vG {
		pm = pn
		js = js + 4
		goto f7
	}
	dF = f5
	dG = pl
	co = f6
	dH = f7
	goto h
dU:
	pt = 0
	jt = *(*int32)(unsafe.Add(a, uint32(ps)+12))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pt
	ju = jt + 20
	f8 = pt
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+16)))
	if vI != 0 {
		dE = f8
		goto j
	}
	wc = *(*int64)(unsafe.Add(a, uint32(jv)))
	if wc != qt {
		dE = f8
		goto j
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	if vJ <= 0 {
		dE = f8
		goto j
	}
	pu = 1
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pu
	dE = pu
j:
	pv = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	if pv != 0 {
		ju = pv
		f8 = dE
		goto f8
	}
	pw = 0
	px = base.B2i32(dE == pw)
	py = pw
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dG & base.B2i32(co == 0)
	goto dX
dY:
	m.G0 = jx + 224
	m.StepsLeft = b
	return jw
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, hz, hA, hB, hC, hD, K, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, bc, ad, i, j, ex, fG, bS, fH, fI int32
	var c3, aQ, E, F, G, H, I, hU, hV, hW, hX, hY, hZ, h0, k, h1 int32
	var h2, fJ, fK, h3, c4, e, c, h4, fL, h5, h6, c5, h7, h8, h9, bT int32
	var bU, ia, fM, ib, ic, fN, id, c6, ie, ig, ey, ih, fO, fP, ez, bV int32
	var ii, ij, ik, d, il, c7, fQ, im, in, fR, c8, J, af, g, io, ip int32
	var fS, iq, fT, ir, is, it, bW, bd, h, iu, fU, iv, iw, ix, c9, iy int32
	var fV, fW, iz, iA, da, iB, iC, db, iD, iE, iF, bu, iG, iH, iI, bv int32
	var iJ, iK, iL, ao, iM, iN, iO, dc, iP, iQ, iR, eA, iS, iT, iU, eB int32
	var iV, iW, iX, bw, fX, fY, fZ, dd, eC, iY, iZ, de, i0, i1, i2, bX int32
	var i3, f0, f1, eD, be, f, i4, i5, bY, i6, f2, i7, i8, i9, df, ja int32
	var f3, f4, jb, jc, dg, jd, je, dh, jf, jg, jh, bx, ji, jj, jk, jl int32
	var di, jm, jn, jo, ap, jp, jq, jr, dj, js, jt, ju, eE, jv, jw, jx int32
	var eF, jy, jz, jA, by, f5, f6, f7, dk, jB, jC, dl, jD, jE, jF, dm int32
	var jG, f8, bZ, b0, jH, bz, aR, ah, jI, jJ, b1, jK, f9, jL, jM, jN int32
	var dn, jO, ga, gb, jP, jQ, do, jR, jS, dp, jT, jU, jV, bA, jW, jX int32
	var jY, jZ, dq, j0, j1, j2, aq, j3, j4, j5, dr, j6, j7, j8, eG, j9 int32
	var ka, kb, eH, kc, kd, ke, bB, gc, gd, ge, ds, kf, kg, dt, kh, ki int32
	var kj, du, kk, gf, b2, b3, kl, ag, aS, ai, km, kn, b4, ko, gg, kp int32
	var kq, kr, dv, ks, gh, gi, kt, ku, dw, kv, kw, dx, kx, ky, kz, bC int32
	var kA, kB, kC, kD, dy, kE, kF, kG, ar, kH, kI, kJ, dz, kK, kL, kM int32
	var eI, kN, kO, kP, eJ, kQ, kR, kS, bD, gj, gk, gl, dA, kT, kU, dB int32
	var kV, kW, kX, dC, kY, gm, dD, b5, kZ, gn, aT, dE, bE, k0, gp, gq int32
	var dF, eK, k1, k2, k3, b6, k4, k5, k6, gr, k7, aj, b7, b8, k8, gs int32
	var k9, la, lb, dG, lc, gt, eL, ld, le, lf, lg, dH, lh, gu, gv, li int32
	var lj, eM, eN, gw, gx, b9, lk, gy, eO, ll, gz, gA, gB, dI, ca, cb int32
	var cc, lm, ln, dJ, lo, gC, gD, gE, bf, gF, eP, dK, as, eQ, dL, eR int32
	var lp, gG, lq, gH, eS, lr, ls, dM, dN, aU, bg, lt, lu, lv, bF, lw int32
	var gI, gJ, dO, dP, cd, lx, bG, gK, gL, eT, ly, lz, lA, dQ, dR, lB int32
	var gM, lC, lD, bh, lE, eU, eV, ce, lF, gN, gO, gP, gQ, dS, bH, bi int32
	var bI, lG, gR, gS, lH, gT, gU, eW, eX, gV, gW, gX, cf, W, X, Y int32
	var Z, aa, lI, lJ, dT, cg, lK, gY, lL, lM, lN, dU, lO, gZ, ch, lP int32
	var lQ, dV, lR, lS, dW, lT, lU, lV, bJ, lW, lX, lY, dX, ci, lZ, l4 int32
	var l5, aV, l6, l7, dY, l8, l9, ma, eY, mb, mc, md, eZ, me, mf, mg int32
	var e0, mh, g0, g1, cj, dZ, mi, mj, d0, mk, ml, mm, d1, mn, g2, g3 int32
	var e1, g4, e2, e3, e4, e5, e6, mo, mp, ak, e7, e8, e9, fa, fb, fc int32
	var fd, mq, g5, g6, ab, bj, at, au, av, aw, ax, ay, mr, ms, fe, mt int32
	var ck, g7, mu, mv, mw, ff, fg, aW, az, N, O, P, Q, R, S, mx int32
	var my, d2, mz, mA, mB, g8, bK, d3, mC, mD, d4, mE, mF, d5, mG, mH int32
	var mI, fh, mJ, mK, mL, mM, mN, g9, ha, hb, mO, mP, d6, mQ, mR, bL int32
	var mS, mT, d7, mU, mV, d8, mW, mX, mY, fi, mZ, m0, m1, m2, m3, hc int32
	var hd, he, m4, m5, d9, m6, m7, m8, m9, cl, na, nb, nc, ea, aA, al int32
	var am, fj, aB, ac, aC, cm, aD, aE, aF, aG, aH, aI, aJ, aK, nd, ne int32
	var nf, eb, ng, hf, hg, ec, ed, nh, ni, hh, fk, fl, nj, nk, nl, an int32
	var nm, hi, hj, nn, hk, fm, no, np, nq, bM, nr, hl, fn, ns, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, nt int32
	var hm, cE, cF, cG, cH, cI, cJ, bN, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, nu, nv, nw, bk, bl, aX, aY, aL, aZ, U, a0, bO, aM, a1 int32
	var a2, a3, a4, a5, a6, a7, nx, ny, ee, nz, nA, nB, nC, ef, hn, ho int32
	var nD, nE, eg, fo, eh, nF, nG, ei, nH, nI, nJ, fp, nK, nL, nM, nN int32
	var nO, hp, hq, hr, hs, nP, nQ, fq, nR, nS, ej, ek, nT, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, nU, nV int32
	var nW, nX, nY, nZ, L, n0, n1, n2 int32
	var n3, el, em, n4, fr, aN, fs, ht, bP, hu, en, bm, eo, bn, ft, fu int64
	var fv, bo, fw, ep, bp, eq, cU, a8, fx, fy, bq, fz, er, br, es, cV int64
	var a9, cW, fA, fB, bs, fC, et, bt, eu, cX, ba, hv, cY, ev, hw, ae int64
	var fD, hx, bQ, hy, ew, bR, cZ, fE, fF, c0, aO, n5, T, aP, c1, c2 int64
	var bb, D int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iW, jw, jz, ka, kd, kO, kR, mc, mf, mK, mM, m0, m2, nL, nN
	V = 0
	hz = m.G1
	if hz == 2 {
		goto z
	}
	bc = l0
	ad = l1
	i = l2
	j = l3
	ex = V
	fG = V
	bS = V
	fH = V
	fI = V
	c3 = V
	aQ = V
	E = V
	F = V
	G = V
	H = V
	I = V
	el = 0
A:
	hU = m.G1
	if hU == 2 {
		goto B
	}
	k = V
C:
	h1 = m.G1
	if h1 == 0 {
		goto D
	}
	c4 = fG
	e = fH
	c = fI
E:
	h4 = m.G1
	fL = 0
	if base.B2i32(h4 == fL)|base.B2i32(k == fL) != 0 {
		goto F
	}
	c5 = ex
G:
	h7 = m.G1
	if h7 == 0 {
		goto H
	}
	bT = c5
	bU = c4
I:
	ia = m.G1
	if bT != 0 {
		goto J
	}
	fM = 1
K:
	if fM == 0 {
		ey = bT
		goto v
	}
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
	c6 = bT
M:
	ie = m.G1
	if ie == 0 {
		goto N
	}
	ey = c6
v:
	ih = m.G1
	if ih == 0 {
		goto O
	}
	ez = ey
	bV = c3
	em = el
P:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	d = bU
R:
	il = m.G1
	if il == 0 {
		goto S
	}
	c8 = bc
	J = ez
	af = bS
	g = bV
	aN = em
T:
	io = m.G1
	if io == 0 {
		goto U
	}
	bW = c8
	bd = ad
	h = aQ
V:
	iu = m.G1
	if bW != 0 {
		goto W
	}
	fU = 1
X:
	if fU != 0 {
		goto Y
	}
	fW = bW
Z:
	iz = m.G1
	if iz == 0 {
		goto aa
	}
	da = fW
ab:
	iB = m.G1
	if iB == 0 {
		goto ac
	}
	db = da
ad:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
	bu = db
af:
	iG = m.G1
	if iG == 0 {
		goto ag
	}
	bv = bd
	bm = aN
ah:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(k == 5) != 0 {
		goto ai
	}
	ao = af
aj:
	iM = m.G1
	if iM == 0 {
		goto ak
	}
	dc = bu
al:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	eA = dc
an:
	iS = m.G1
	if iS == 0 {
		goto ao
	}
	fZ = eA
	dd = bv
	eC = ao
	eo = bm
ap:
	iY = m.G1
	if iY == 0 {
		goto aq
	}
	de = fZ
ar:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(k == 7) != 0 {
		goto as
	}
	bX = eC
at:
	i3 = m.G1
	if i3 == 0 {
		goto au
	}
	f1 = de
av:
	eD = f1
	be = dd
	f = bX
	bn = eo
w:
	i4 = m.G1
	if i4 == 0 {
		goto aw
	}
	bY = eD
ax:
	i6 = m.G1
	if bY != 0 {
		goto ay
	}
	f2 = 1
az:
	if f2 != 0 {
		goto aA
	}
	f4 = bY
aB:
	jb = m.G1
	if jb == 0 {
		goto aC
	}
	dg = f4
aD:
	jd = m.G1
	if jd == 0 {
		goto aE
	}
	dh = dg
aF:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(k == 9) != 0 {
		goto aG
	}
	bx = dh
aH:
	ji = m.G1
	if ji == 0 {
		goto aI
	}
	di = be
	bp = bn
aJ:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(k == 10) != 0 {
		goto aK
	}
	ap = bx
aL:
	jp = m.G1
	if jp == 0 {
		goto aM
	}
	dj = di
aN:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(k == 11) != 0 {
		goto aO
	}
	eE = dj
aP:
	jv = m.G1
	if jv == 0 {
		goto aQ
	}
	f7 = ap
	dk = eE
	eq = bp
aR:
	jB = m.G1
	if jB == 0 {
		goto aS
	}
	dl = f7
aT:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(k == 12) != 0 {
		goto aU
	}
	dm = dl
aV:
	jG = m.G1
	if dm != 0 {
		goto aW
	}
	f8 = 1
aX:
	if f8 == 0 {
		bz = dm
		aR = dk
		ah = J
		a8 = eq
		goto f
	}
	bZ = dm
	b0 = dk
	cU = eq
g:
	jH = m.G1
	if jH == 0 {
		goto aY
	}
	bz = bZ
	aR = b0
	ah = J
	a8 = cU
f:
	jI = m.G1
	if jI == 0 {
		goto aZ
	}
	b1 = bz
a0:
	jK = m.G1
	if b1 != 0 {
		goto a1
	}
	f9 = 1
a2:
	if f9 != 0 {
		goto a3
	}
	gb = b1
a4:
	jP = m.G1
	if jP == 0 {
		goto a5
	}
	do = gb
a6:
	jR = m.G1
	if jR == 0 {
		goto a7
	}
	dp = do
a8:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(k == 14) != 0 {
		goto a9
	}
	bA = dp
ba:
	jW = m.G1
	if jW == 0 {
		goto bb
	}
	dq = aR
	br = a8
bc:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(k == 15) != 0 {
		goto bd
	}
	aq = bA
be:
	j3 = m.G1
	if j3 == 0 {
		goto bf
	}
	dr = dq
bg:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(k == 16) != 0 {
		goto bh
	}
	eG = dr
bi:
	j9 = m.G1
	if j9 == 0 {
		goto bj
	}
	ge = aq
	ds = eG
	es = br
bk:
	kf = m.G1
	if kf == 0 {
		goto bl
	}
	dt = ge
bm:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(k == 17) != 0 {
		goto bn
	}
	du = dt
bo:
	kk = m.G1
	if du != 0 {
		goto bp
	}
	gf = 1
bq:
	if gf == 0 {
		ag = du
		aS = ds
		ai = ah
		a9 = es
		goto h
	}
	b2 = du
	b3 = ds
	cV = es
i:
	kl = m.G1
	if kl == 0 {
		goto br
	}
	ag = b2
	aS = b3
	ai = ah
	a9 = cV
h:
	km = m.G1
	if km == 0 {
		goto bs
	}
	b4 = ag
bt:
	ko = m.G1
	if b4 != 0 {
		goto bu
	}
	gg = 1
bv:
	if gg != 0 {
		goto bw
	}
	gi = b4
bx:
	kt = m.G1
	if kt == 0 {
		goto by
	}
	dw = gi
bz:
	kv = m.G1
	if kv == 0 {
		goto bA
	}
	dx = dw
bB:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(k == 19) != 0 {
		goto bC
	}
	bC = dx
bD:
	kA = m.G1
	if kA == 0 {
		goto bE
	}
	dy = aS
	bt = a9
bF:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(k == 20) != 0 {
		goto bG
	}
	ar = bC
bH:
	kH = m.G1
	if kH == 0 {
		goto bI
	}
	dz = dy
bJ:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(k == 21) != 0 {
		goto bK
	}
	eI = dz
bL:
	kN = m.G1
	if kN == 0 {
		goto bM
	}
	gl = ar
	dA = eI
	eu = bt
bN:
	kT = m.G1
	if kT == 0 {
		goto bO
	}
	dB = gl
bP:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 22) != 0 {
		goto bQ
	}
	dC = dB
bR:
	kY = m.G1
	if dC != 0 {
		goto bS
	}
	gm = 1
bT:
	if gm == 0 {
		aT = dC
		dE = dA
		bE = ai
		ba = eu
		goto j
	}
	dD = dC
	b5 = dA
	cX = eu
k:
	kZ = m.G1
	if kZ == 0 {
		goto bU
	}
	aT = dD
	dE = b5
	bE = ai
	ba = cX
j:
	k0 = m.G1
	if k0 == 0 {
		goto bV
	}
	dF = aT
	eK = dE
bW:
	k1 = m.G1
	if k1 == 0 {
		goto bX
	}
	aj = dF
	b7 = eK
	b8 = bE
bY:
	k8 = m.G1
	if b8 != 0 {
		goto bZ
	}
	gs = 1
b0:
	if gs != 0 {
		goto b1
	}
	eL = b8
b2:
	ld = m.G1
	if ld != 0 {
		goto b3
	}
	cY = base.I64_extend_i32_u(aj)
b4:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(k == 24) != 0 {
		goto b5
	}
	dH = eL
b6:
	lh = m.G1
	if dH != 0 {
		goto b7
	}
	gu = 1
b8:
	if gu == 0 {
		b9 = dH
		hw = cY
		goto b9
	}
	gv = dH
	ev = cY
ca:
	li = m.G1
	if li == 0 {
		goto cb
	}
	b9 = gv
	hw = ev
b9:
	lk = m.G1
	if lk == 0 {
		goto cc
	}
	gA = aj
	gB = E
cd:
	dI = gA
	ca = b7
	cb = b9
	cc = gB
	ae = hw
l:
	lm = m.G1
	if lm == 0 {
		goto ce
	}
	dJ = dI
cf:
	lo = m.G1
	if lo == 0 {
		goto cg
	}
	gD = dJ
	gE = cc
	bf = H
ch:
	gF = gD
	eP = ca
	dK = cb
	as = gE
	eQ = F
	dL = G
	eR = I
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = m.G1
	if lp == 0 {
		goto cj
	}
	dM = gF
	dN = eP
	aU = eQ
	bg = eR
ck:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(k == 25) != 0 {
		goto cl
	}
	bF = dK
cm:
	lw = m.G1
	if lw == 0 {
		goto cn
	}
	dO = dM
	dP = dN
	cd = dL
co:
	lx = m.G1
	if lx == 0 {
		goto cp
	}
cq:
	bG = dO
	gK = dP
	gL = bF
	eT = cd
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = m.G1
	if ly == 0 {
		goto cs
	}
	dQ = gK
	dR = gL
ct:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(k == 26) != 0 {
		goto cu
	}
	bh = dR
cv:
	lE = m.G1
	if lE == 0 {
		goto cw
	}
	gO = bG
	gP = dQ
	gQ = eT
cx:
	dS = gO
	bH = gP
	bi = bh
	bI = gQ
m:
	lG = m.G1
	if lG == 0 {
		goto cy
	}
	gW = dS
	gX = bH
	cf = bi
	W = as
	X = aU
	Y = bI
	Z = bf
	aa = bg
cz:
	lI = m.G1
	if lI == 0 {
		goto cA
	}
	dT = gW
	cg = gX
cB:
	lK = m.G1
	if cg != 0 {
		goto cC
	}
	gY = 1
cD:
	if gY == 0 {
		ch = cg
		goto x
	}
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(k == 27) != 0 {
		goto cE
	}
	dU = cg
cF:
	lO = m.G1
	if lO == 0 {
		goto cG
	}
	ch = dU
x:
	lP = m.G1
	if lP == 0 {
		goto cH
	}
	dV = dT
cI:
	lR = m.G1
	if lR == 0 {
		goto cJ
	}
	dW = dV
cK:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(k == 28) != 0 {
		goto cL
	}
	bJ = ch
cM:
	lW = m.G1
	if lW == 0 {
		goto cN
	}
	dX = dW
	ci = cf
	bR = ae
cO:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(k == 29) != 0 {
		goto cP
	}
	aV = bJ
cQ:
	l6 = m.G1
	if l6 == 0 {
		goto cR
	}
	dY = dX
cS:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(k == 30) != 0 {
		goto cT
	}
	eY = dY
cU:
	mb = m.G1
	if mb == 0 {
		goto cV
	}
	g1 = eY
	cj = aV
	dZ = ci
	cZ = bR
cW:
	mi = m.G1
	if mi == 0 {
		goto cX
	}
	d0 = g1
cY:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(k == 31) != 0 {
		goto cZ
	}
	d1 = d0
c0:
	mn = m.G1
	if mn == 0 {
		goto c1
	}
	g3 = d1
	e1 = cj
	g4 = dZ
	e2 = W
	e3 = X
	e4 = Y
	e5 = Z
	e6 = aa
	fE = cZ
c2:
	mo = m.G1
	if mo == 0 {
		goto c3
	}
	ak = g3
	e7 = e1
	e8 = g4
	e9 = e2
	fa = e3
	fb = e4
	fc = e5
	fd = e6
	fF = fE
y:
	mq = m.G1
	if mq != 0 {
		goto c4
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = g5
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak))) = c0
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	g6 = g5
c5:
	ab = ak
	bj = e7
	at = e9
	au = fa
	av = fb
	aw = fc
	ax = fd
	aO = fF
	ay = g6
c:
	mr = m.G1
	if mr == 0 {
		goto c6
	}
	aW = ab
	az = bj
	N = ay
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = aO
b:
	mx = m.G1
	if mx == 0 {
		goto c7
	}
	d2 = aW
c8:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(k == 32) != 0 {
		goto c9
	}
da:
	mB = m.G1
	if mB == 0 {
		goto db
	}
	bK = d2
	d3 = az
dc:
	mC = m.G1
	if mC == 0 {
		goto dd
	}
	d4 = d3
de:
	mE = m.G1
	if mE == 0 {
		goto df
	}
	d5 = d4
dg:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(k == 33) != 0 {
		goto dh
	}
	fh = d5
di:
	mJ = m.G1
	if mJ == 0 {
		goto dj
	}
	ha = fh
dk:
	hb = ha
dl:
	mO = m.G1
	if mO == 0 {
		goto dm
	}
	d6 = hb
dn:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(k == 34) != 0 {
		goto do
	}
dp:
	bL = d6
dq:
	mS = m.G1
	if mS == 0 {
		goto dr
	}
	d7 = bK
ds:
	mU = m.G1
	if mU == 0 {
		goto dt
	}
	d8 = d7
du:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(k == 35) != 0 {
		goto dv
	}
	fi = d8
dw:
	mZ = m.G1
	if mZ == 0 {
		goto dx
	}
	hd = fi
dy:
	he = hd
dz:
	m4 = m.G1
	if m4 == 0 {
		goto dA
	}
	d9 = he
dB:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(k == 36) != 0 {
		goto dC
	}
dD:
	m8 = m.G1
	if m8 == 0 {
		goto dE
	}
	cl = d9
dF:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(k == 37) != 0 {
		goto dG
	}
dH:
	nc = m.G1
	if nc == 0 {
		goto dI
	}
dJ:
	ea = cl
	aA = bL
	al = i
	am = j
	fj = N
	aB = k
	ac = d
	aC = f
	cm = e
	aD = c
	aE = g
	aF = h
	aG = O
	aH = P
	aI = Q
	aJ = R
	aK = S
	aP = T
dK:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aB == 38) != 0 {
		goto dL
	}
	eb = fj
dM:
	ng = m.G1
	if eb != 0 {
		goto dN
	}
	hf = 1
dO:
	if hf == 0 {
		bk = ea
		bl = aA
		aX = al
		aY = am
		aL = eb
		aZ = aB
		U = ac
		a0 = aC
		bO = cm
		aM = aD
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		bb = aP
		goto d
	}
	hg = ea
	ec = eb
	ed = cm
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = m.G1
	if nh == 0 {
		goto dQ
	}
	fl = hg
dR:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aB == 39) != 0 {
		goto dS
	}
	an = ed
dT:
	nm = m.G1
	if nm == 0 {
		goto dU
	}
	fm = fl
dV:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(aB == 40) != 0 {
		goto dW
	}
	bM = ec
dX:
	nr = m.G1
	if nr == 0 {
		goto dY
	}
	fn = fm
dZ:
	ns = m.G1
	if ns == 0 {
		bk = fn
		bl = aA
		aX = al
		aY = am
		aL = bM
		aZ = aB
		U = ac
		a0 = aC
		bO = an
		aM = aD
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		bb = aP
		goto d
	}
	cn = fn
	co = aA
	cp = al
	cq = am
	cr = bM
	cs = aB
	ct = ac
	cu = aC
	cv = an
	cw = aD
	cx = aE
	cy = aF
	cz = aG
	cA = aH
	cB = aI
	cC = aJ
	cD = aK
	c1 = aP
e:
	nt = m.G1
	if nt != 0 {
		goto d0
	}
	hm = 7
d1:
	cE = cn
	cF = co
	cG = cp
	cH = cq
	cI = hm
	cJ = cs
	bN = ct
	cK = cu
	cL = cv
	cM = cw
	cN = cx
	cO = cy
	cP = cz
	cQ = cA
	cR = cB
	cS = cC
	cT = cD
	c2 = c1
n:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(cJ == 41) != 0 {
		goto d2
	}
d3:
	nw = m.G1
	if nw == 0 {
		goto d4
	}
d5:
	bk = cE
	bl = cF
	aX = cG
	aY = cH
	aL = cI
	aZ = cJ
	U = bN
	a0 = cK
	bO = cL
	aM = cM
	a1 = cN
	a2 = cO
	a3 = cP
	a4 = cQ
	a5 = cR
	a6 = cS
	a7 = cT
	bb = c2
d:
	nx = m.G1
	if nx == 0 {
		goto d6
	}
	ee = bO
d7:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(aZ == 42) != 0 {
		goto d8
	}
d9:
	nB = m.G1
	if nB == 0 {
		goto ea
	}
	eg = bk
	fo = bl
	eh = ee
eb:
	nF = m.G1
	if nF == 0 {
		goto ec
	}
	ei = eg
ed:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(aZ == 43) != 0 {
		goto ee
	}
	fp = eh
ef:
	nK = m.G1
	if nK == 0 {
		goto eg
	}
	hq = ei
eh:
	hr = hq
	hs = fp
ei:
	nP = m.G1
	if nP == 0 {
		goto ej
	}
	fq = hr
ek:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(aZ == 44) != 0 {
		goto el
	}
em:
	ej = aL
	ek = aM
o:
	nT = m.G1
	if nT == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 72
	hD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(K)))
	hF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(K)+20))
	n3 = *(*int64)(unsafe.Add(a, uint32(K)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(K)+36))
	hL = *(*int32)(unsafe.Add(a, uint32(K)+40))
	hM = *(*int32)(unsafe.Add(a, uint32(K)+44))
	hN = *(*int32)(unsafe.Add(a, uint32(K)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hP = *(*int32)(unsafe.Add(a, uint32(K)+56))
	hQ = *(*int32)(unsafe.Add(a, uint32(K)+60))
	hR = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hS = *(*int32)(unsafe.Add(a, uint32(K)+68))
	hT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bc = hE
	ad = hT
	i = hF
	j = hG
	ex = hH
	fG = hI
	bS = hJ
	fH = hK
	fI = hL
	c3 = hM
	aQ = hN
	E = hO
	F = hP
	G = hQ
	H = hR
	I = hS
	el = n3
	goto A
a:
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = C
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 4
	nZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = B
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 72
	m.StepsLeft = b
	return 0
B:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	k = h0
	goto C
D:
	h2 = m.G0
	fJ = h2 - 16
	m.G0 = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bc)))
	h3 = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	c4 = h3
	e = fK
	c = fJ
	goto E
F:
	m.StepsLeft = b - 1
	h5 = Fn2801(m, e)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		l = bc
		n = ad
		o = i
		p = j
		q = ex
		r = c4
		s = bS
		t = e
		u = c
		v = c3
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = el
		C = 0
		goto a
	}
	c5 = h5
	goto G
H:
	if c5 != 0 {
		ej = c5
		ek = c
		goto o
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	h9 = *(*int32)(unsafe.Add(a, _consts[69]))
	bT = h9
	bU = h8
	goto I
J:
	fM = ia
	goto K
L:
	m.StepsLeft = b - 1
	ic = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	fN = 1
	id = m.G1
	if id == fN {
		l = bc
		n = ad
		o = i
		p = j
		q = bT
		r = bU
		s = bS
		t = e
		u = c
		v = c3
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = el
		C = fN
		goto a
	}
	c6 = ic
	goto M
N:
	ig = base.B2i32(c6 == 0)
	if c6 == 0 {
		ey = ig
		goto v
	}
	ej = 7
	ek = c
	goto o
O:
	fO = bU << 2
	fP = fO + 120
	ez = fO
	bV = fP
	em = base.I64_extend_i32_u(fP)
	goto P
Q:
	m.StepsLeft = b - 1
	ij = Fn1668(m, em)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		l = bc
		n = ad
		o = i
		p = j
		q = ez
		r = bU
		s = bS
		t = e
		u = c
		v = bV
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = em
		C = 2
		goto a
	}
	d = ij
	goto R
S:
	if d == 0 {
		goto eo
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bV != 0 {
		goto ep
	}
eq:
	fQ = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	im = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	*(*int32)(unsafe.Add(a, uint32(c7)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = im
	n4 = *(*int64)(unsafe.Add(a, uint32(c7)+32))
	fr = n4 + 1
	*(*int64)(unsafe.Add(a, uint32(c7)+32)) = fr
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fr
	in = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	c8 = base.B2i32(ad < fR)
	J = 25
	af = fQ
	g = in
	aN = fr
	goto T
eo:
	ej = 7
	ek = c
	goto o
ep:
	base.MemoryFill(m, d, int32(0), bV)
	goto eq
U:
	if c8 != 0 {
		cE = c8
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	ip = base.B2i32(g == 0)
	if g == 0 {
		cE = ip
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iq = base.B2i32(fS <= ad)
	if fS <= ad {
		cE = iq
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	fT = ad << 2
	ir = *(*int32)(unsafe.Add(a, uint32(g)+20))
	is = *(*int32)(unsafe.Add(a, uint32(fT+ir)))
	it = *(*int32)(unsafe.Add(a, _consts[69]))
	bW = it
	bd = fT
	h = is
	goto V
W:
	fU = iu
	goto X
Y:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(k == 3) != 0 {
		goto er
	}
	c9 = bW
es:
	iy = m.G1
	if c9 != 0 {
		goto et
	}
	fV = 1
eu:
	if fV == 0 {
		cn = c9
		co = bd
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = af
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = aN
		goto e
	}
	fW = c9
	goto Z
er:
	m.StepsLeft = b - 1
	iw = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		l = bW
		n = bd
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = aN
		C = 3
		goto a
	}
	c9 = iw
	goto es
et:
	fV = iy
	goto eu
aa:
	iA = *(*int32)(unsafe.Add(a, _consts[64]))
	da = base.B2i32(iA == 0)
	goto ab
ac:
	if da != 0 {
		fZ = da
		dd = bd
		eC = af
		eo = aN
		goto ap
	}
	iC = *(*int32)(unsafe.Add(a, _consts[70]))
	db = iC
	goto ad
ae:
	m.StepsLeft = b - 1
	iE = m.T0[db].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		l = db
		n = bd
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = aN
		C = 4
		goto a
	}
	bu = iE
	goto af
ag:
	iH = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(iH) <= 23 {
		goto ev
	}
ew:
	fs = *(*int64)(unsafe.Add(a, _consts[72]))
	if fs <= 0 {
		en = fs
		goto p
	}
	ht = base.I64_extend_i32_s(bu)
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if fs-ht <= bP {
		goto ex
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	en = bP
p:
	iI = *(*int32)(unsafe.Add(a, _consts[74]))
	bv = iI
	bm = en
	goto ah
ev:
	*(*int32)(unsafe.Add(a, _consts[71])) = 24
	goto ew
ex:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	hu = *(*int64)(unsafe.Add(a, _consts[75]))
	if hu == 0 {
		en = bP
		goto p
	}
	if bP < hu-ht {
		en = bP
		goto p
	}
	cn = bu
	co = bd
	cp = i
	cq = j
	cr = J
	cs = k
	ct = d
	cu = af
	cv = e
	cw = c
	cx = g
	cy = h
	cz = E
	cA = F
	cB = G
	cC = H
	cD = I
	c1 = bP
	goto e
ai:
	m.StepsLeft = b - 1
	iK = m.T0[bv].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		l = bu
		n = bv
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bm
		C = 5
		goto a
	}
	ao = iK
	goto aj
ak:
	iN = base.B2i32(ao == 0)
	if ao == 0 {
		cn = iN
		co = bv
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = ao
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = bm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, _consts[65]))
	dc = iO
	goto al
am:
	m.StepsLeft = b - 1
	iQ = m.T0[dc].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = dc
		n = bv
		o = i
		p = j
		q = J
		r = d
		s = ao
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bm
		C = 6
		goto a
	}
	eA = iQ
	goto an
ao:
	iT = 18698216
	iU = *(*int32)(unsafe.Add(a, _consts[66]))
	eB = iU + eA
	*(*int32)(unsafe.Add(a, _consts[66])) = eB
	iV = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(iV) < uint32(eB) {
		goto ey
	}
ez:
	iW = 18698252
	iX = *(*int32)(unsafe.Add(a, _consts[67]))
	bw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = bw
	fX = *(*int32)(unsafe.Add(a, _consts[77]))
	fY = base.B2i32(uint32(bw) <= uint32(fX))
	if uint32(bw) <= uint32(fX) {
		eD = bw
		be = fY
		f = ao
		bn = bm
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bw
	eD = bw
	be = fY
	f = ao
	bn = bm
	goto w
ey:
	*(*int32)(unsafe.Add(a, _consts[76])) = eB
	goto ez
aq:
	iZ = *(*int32)(unsafe.Add(a, _consts[74]))
	de = iZ
	goto ar
as:
	m.StepsLeft = b - 1
	i1 = m.T0[de].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		l = de
		n = dd
		o = i
		p = j
		q = J
		r = d
		s = eC
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eo
		C = 7
		goto a
	}
	bX = i1
	goto at
au:
	f0 = base.B2i32(bX == 0)
	if bX == 0 {
		cn = f0
		co = dd
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = bX
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = eo
		goto e
	}
	f1 = f0
	goto av
aw:
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ft
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(f))) = ft
	i5 = *(*int32)(unsafe.Add(a, _consts[69]))
	bY = i5
	goto ax
ay:
	f2 = i6
	goto az
aA:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(k == 8) != 0 {
		goto eA
	}
	df = bY
eB:
	ja = m.G1
	if df != 0 {
		goto eC
	}
	f3 = 1
eD:
	if f3 == 0 {
		bZ = df
		b0 = be
		cU = bn
		goto g
	}
	f4 = df
	goto aB
eA:
	m.StepsLeft = b - 1
	i8 = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		l = bY
		n = be
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bn
		C = 8
		goto a
	}
	df = i8
	goto eB
eC:
	f3 = ja
	goto eD
aC:
	jc = *(*int32)(unsafe.Add(a, _consts[64]))
	dg = base.B2i32(jc == 0)
	goto aD
aE:
	if dg != 0 {
		f7 = dg
		dk = be
		eq = bn
		goto aR
	}
	je = *(*int32)(unsafe.Add(a, _consts[70]))
	dh = je
	goto aF
aG:
	m.StepsLeft = b - 1
	jg = m.T0[dh].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		l = dh
		n = be
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bn
		C = 9
		goto a
	}
	bx = jg
	goto aH
aI:
	jj = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(jj) <= 3 {
		goto eE
	}
eF:
	fu = *(*int64)(unsafe.Add(a, _consts[72]))
	if fu <= 0 {
		ep = fu
		goto q
	}
	fv = base.I64_extend_i32_s(bx)
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if fu-fv <= bo {
		goto eG
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	ep = bo
q:
	jl = *(*int32)(unsafe.Add(a, _consts[74]))
	di = jl
	bp = ep
	goto aJ
eE:
	*(*int32)(unsafe.Add(a, _consts[71])) = 4
	goto eF
eG:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	fw = *(*int64)(unsafe.Add(a, _consts[75]))
	if fw == 0 {
		ep = bo
		goto q
	}
	jk = base.B2i32(bo < fw-fv)
	if bo < fw-fv {
		ep = bo
		goto q
	}
	bZ = bx
	b0 = jk
	cU = bo
	goto g
aK:
	m.StepsLeft = b - 1
	jn = m.T0[di].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		l = bx
		n = di
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bp
		C = 10
		goto a
	}
	ap = jn
	goto aL
aM:
	jq = base.B2i32(ap == 0)
	if ap == 0 {
		bZ = ap
		b0 = jq
		cU = bp
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, _consts[65]))
	dj = jr
	goto aN
aO:
	m.StepsLeft = b - 1
	jt = m.T0[dj].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		l = ap
		n = dj
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bp
		C = 11
		goto a
	}
	eE = jt
	goto aP
aQ:
	jw = 18698216
	jx = *(*int32)(unsafe.Add(a, _consts[66]))
	eF = jx + eE
	*(*int32)(unsafe.Add(a, _consts[66])) = eF
	jy = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(jy) < uint32(eF) {
		goto eH
	}
eI:
	jz = 18698252
	jA = *(*int32)(unsafe.Add(a, _consts[67]))
	by = jA + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = by
	f5 = *(*int32)(unsafe.Add(a, _consts[77]))
	f6 = base.B2i32(uint32(by) <= uint32(f5))
	if uint32(by) <= uint32(f5) {
		bz = ap
		aR = by
		ah = f6
		a8 = bp
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = by
	bz = ap
	aR = by
	ah = f6
	a8 = bp
	goto f
eH:
	*(*int32)(unsafe.Add(a, _consts[76])) = eF
	goto eI
aS:
	jC = *(*int32)(unsafe.Add(a, _consts[74]))
	dl = jC
	goto aT
aU:
	m.StepsLeft = b - 1
	jE = m.T0[dl].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		l = dl
		n = dk
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eq
		C = 12
		goto a
	}
	dm = jE
	goto aV
aW:
	f8 = jG
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	aW = bZ
	az = b0
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cU
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bz
	jJ = *(*int32)(unsafe.Add(a, _consts[69]))
	b1 = jJ
	goto a0
a1:
	f9 = jK
	goto a2
a3:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 13) != 0 {
		goto eJ
	}
	dn = b1
eK:
	jO = m.G1
	if dn != 0 {
		goto eL
	}
	ga = 1
eM:
	if ga == 0 {
		b2 = dn
		b3 = aR
		cV = a8
		goto i
	}
	gb = dn
	goto a4
eJ:
	m.StepsLeft = b - 1
	jM = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		l = b1
		n = aR
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a8
		C = 13
		goto a
	}
	dn = jM
	goto eK
eL:
	ga = jO
	goto eM
a5:
	jQ = *(*int32)(unsafe.Add(a, _consts[64]))
	do = base.B2i32(jQ == 0)
	goto a6
a7:
	if do != 0 {
		ge = do
		ds = aR
		es = a8
		goto bk
	}
	jS = *(*int32)(unsafe.Add(a, _consts[70]))
	dp = jS
	goto a8
a9:
	m.StepsLeft = b - 1
	jU = m.T0[dp].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		l = dp
		n = aR
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a8
		C = 14
		goto a
	}
	bA = jU
	goto ba
bb:
	jX = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(jX) <= 43 {
		goto eN
	}
eO:
	fx = *(*int64)(unsafe.Add(a, _consts[72]))
	if fx <= 0 {
		er = fx
		goto r
	}
	fy = base.I64_extend_i32_s(bA)
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if fx-fy <= bq {
		goto eP
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	er = bq
r:
	jZ = *(*int32)(unsafe.Add(a, _consts[74]))
	dq = jZ
	br = er
	goto bc
eN:
	*(*int32)(unsafe.Add(a, _consts[71])) = 44
	goto eO
eP:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	fz = *(*int64)(unsafe.Add(a, _consts[75]))
	if fz == 0 {
		er = bq
		goto r
	}
	jY = base.B2i32(bq < fz-fy)
	if bq < fz-fy {
		er = bq
		goto r
	}
	b2 = bA
	b3 = jY
	cV = bq
	goto i
bd:
	m.StepsLeft = b - 1
	j1 = m.T0[dq].(func(*base.Module, int32) int32)(m, bA)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		l = bA
		n = dq
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = br
		C = 15
		goto a
	}
	aq = j1
	goto be
bf:
	j4 = base.B2i32(aq == 0)
	if aq == 0 {
		b2 = aq
		b3 = j4
		cV = br
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[65]))
	dr = j5
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = m.T0[dr].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		l = aq
		n = dr
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = br
		C = 16
		goto a
	}
	eG = j7
	goto bi
bj:
	ka = 18698216
	kb = *(*int32)(unsafe.Add(a, _consts[66]))
	eH = kb + eG
	*(*int32)(unsafe.Add(a, _consts[66])) = eH
	kc = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(kc) < uint32(eH) {
		goto eQ
	}
eR:
	kd = 18698252
	ke = *(*int32)(unsafe.Add(a, _consts[67]))
	bB = ke + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = bB
	gc = *(*int32)(unsafe.Add(a, _consts[77]))
	gd = base.B2i32(uint32(bB) <= uint32(gc))
	if uint32(bB) <= uint32(gc) {
		ag = aq
		aS = bB
		ai = gd
		a9 = br
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bB
	ag = aq
	aS = bB
	ai = gd
	a9 = br
	goto h
eQ:
	*(*int32)(unsafe.Add(a, _consts[76])) = eH
	goto eR
bl:
	kg = *(*int32)(unsafe.Add(a, _consts[74]))
	dt = kg
	goto bm
bn:
	m.StepsLeft = b - 1
	ki = m.T0[dt].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		l = dt
		n = ds
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = es
		C = 17
		goto a
	}
	du = ki
	goto bo
bp:
	gf = kk
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aW = b2
	az = b3
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cV
	goto b
bs:
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = 0
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag))) = cW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	kn = *(*int32)(unsafe.Add(a, _consts[69]))
	b4 = kn
	goto bt
bu:
	gg = ko
	goto bv
bw:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(k == 18) != 0 {
		goto eS
	}
	dv = b4
eT:
	ks = m.G1
	if dv != 0 {
		goto eU
	}
	gh = 1
eV:
	if gh == 0 {
		dD = dv
		b5 = aS
		cX = a9
		goto k
	}
	gi = dv
	goto bx
eS:
	m.StepsLeft = b - 1
	kq = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		l = b4
		n = aS
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a9
		C = 18
		goto a
	}
	dv = kq
	goto eT
eU:
	gh = ks
	goto eV
by:
	ku = *(*int32)(unsafe.Add(a, _consts[64]))
	dw = base.B2i32(ku == 0)
	goto bz
bA:
	if dw != 0 {
		gl = dw
		dA = aS
		eu = a9
		goto bN
	}
	kw = *(*int32)(unsafe.Add(a, _consts[70]))
	dx = kw
	goto bB
bC:
	m.StepsLeft = b - 1
	ky = m.T0[dx].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		l = dx
		n = aS
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a9
		C = 19
		goto a
	}
	bC = ky
	goto bD
bE:
	kB = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(kB) <= 19 {
		goto eW
	}
eX:
	fA = *(*int64)(unsafe.Add(a, _consts[72]))
	if fA <= 0 {
		et = fA
		goto s
	}
	fB = base.I64_extend_i32_s(bC)
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if fA-fB <= bs {
		goto eY
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	et = bs
s:
	kD = *(*int32)(unsafe.Add(a, _consts[74]))
	dy = kD
	bt = et
	goto bF
eW:
	*(*int32)(unsafe.Add(a, _consts[71])) = 20
	goto eX
eY:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	fC = *(*int64)(unsafe.Add(a, _consts[75]))
	if fC == 0 {
		et = bs
		goto s
	}
	kC = base.B2i32(bs < fC-fB)
	if bs < fC-fB {
		et = bs
		goto s
	}
	dD = bC
	b5 = kC
	cX = bs
	goto k
bG:
	m.StepsLeft = b - 1
	kF = m.T0[dy].(func(*base.Module, int32) int32)(m, bC)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		l = bC
		n = dy
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bt
		C = 20
		goto a
	}
	ar = kF
	goto bH
bI:
	kI = base.B2i32(ar == 0)
	if ar == 0 {
		dD = ar
		b5 = kI
		cX = bt
		goto k
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[65]))
	dz = kJ
	goto bJ
bK:
	m.StepsLeft = b - 1
	kL = m.T0[dz].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		l = ar
		n = dz
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bt
		C = 21
		goto a
	}
	eI = kL
	goto bL
bM:
	kO = 18698216
	kP = *(*int32)(unsafe.Add(a, _consts[66]))
	eJ = kP + eI
	*(*int32)(unsafe.Add(a, _consts[66])) = eJ
	kQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(kQ) < uint32(eJ) {
		goto eZ
	}
e0:
	kR = 18698252
	kS = *(*int32)(unsafe.Add(a, _consts[67]))
	bD = kS + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = bD
	gj = *(*int32)(unsafe.Add(a, _consts[77]))
	gk = base.B2i32(uint32(bD) <= uint32(gj))
	if uint32(bD) <= uint32(gj) {
		aT = ar
		dE = bD
		bE = gk
		ba = bt
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bD
	aT = ar
	dE = bD
	bE = gk
	ba = bt
	goto j
eZ:
	*(*int32)(unsafe.Add(a, _consts[76])) = eJ
	goto e0
bO:
	kU = *(*int32)(unsafe.Add(a, _consts[74]))
	dB = kU
	goto bP
bQ:
	m.StepsLeft = b - 1
	kW = m.T0[dB].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		l = dB
		n = dA
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eu
		C = 22
		goto a
	}
	dC = kW
	goto bR
bS:
	gm = kY
	goto bT
bU:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(gn)+32)) = 0
	aW = gn
	az = b5
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cX
	goto b
bV:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = gp
	hv = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = hv
	*(*int64)(unsafe.Add(a, uint32(aT))) = hv
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(gq)+32)) = aT
	dF = base.B2i32(h == gp)
	eK = gq
	goto bW
bX:
	if dF != 0 {
		dI = dF
		ca = eK
		cb = bE
		cc = E
		ae = ba
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(h)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	k4 = base.B2i32(b6 == 0)
	if b6 == 0 {
		dI = k4
		ca = b6
		cb = bE
		cc = E
		ae = ba
		goto l
	}
	k5 = *(*int32)(unsafe.Add(a, _consts[69]))
	k6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	gr = 2
	k7 = base.I32_div_s(k6+gr, gr)
	aj = k7 << 3
	b7 = b6
	b8 = k5
	goto bY
bZ:
	gs = k8
	goto b0
b1:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(k == 23) != 0 {
		goto e1
	}
	dG = b8
e2:
	lc = m.G1
	if dG != 0 {
		goto e3
	}
	gt = 1
e4:
	if gt == 0 {
		gv = dG
		ev = ba
		goto ca
	}
	eL = dG
	goto b2
e1:
	m.StepsLeft = b - 1
	la = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		l = aj
		n = b7
		o = i
		p = j
		q = b8
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = ba
		C = 23
		goto a
	}
	dG = la
	goto e2
e3:
	gt = lc
	goto e4
b3:
	cY = ba
	goto b4
b5:
	m.StepsLeft = b - 1
	lf = Fn1668(m, cY)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		l = aj
		n = b7
		o = i
		p = j
		q = eL
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = cY
		C = 24
		goto a
	}
	dH = lf
	goto b6
b7:
	gu = lh
	goto b8
cb:
	lj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(lj)+32))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	gw = 7
	gx = base.B2i32(aj == eN)
	if aj == eN {
		dI = gx
		ca = eM
		cb = gw
		cc = E
		ae = ev
		goto l
	}
	aW = gx
	az = eM
	N = gw
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = ev
	goto b
cc:
	gy = 0
	eO = base.B2i32(aj == gy)
	if eO == gy {
		goto e5
	}
e6:
	if eO == 0 {
		goto e7
	}
e8:
	ll = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = b9
	gA = gz
	gB = eO
	goto cd
e5:
	base.MemoryFill(m, b9, int32(0), aj)
	goto e6
e7:
	base.MemoryCopy(m, b9, b7, aj)
	goto e8
ce:
	ln = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dJ = base.B2i32(ln == 0)
	goto cf
cg:
	if dJ != 0 {
		gW = dJ
		gX = ca
		cf = cb
		W = cc
		X = F
		Y = G
		Z = H
		aa = I
		goto cz
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gC
	gD = gC
	gE = 0
	bf = h + 20
	goto ch
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lq = base.B2i32(gG <= as)
	if gG <= as {
		g3 = lq
		e1 = eP
		g4 = dK
		e2 = as
		e3 = eQ
		e4 = dL
		e5 = bf
		e6 = eR
		fE = ae
		goto c2
	}
	gH = as * 24
	eS = bf + gH
	lr = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	dM = lr
	dN = ls
	aU = eS
	bg = gH
	goto ck
cl:
	m.StepsLeft = b - 1
	lu = Fn2891(m, c, 0, dM, dN, e, e)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		l = dM
		n = dN
		o = i
		p = j
		q = dK
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = as
		y = aU
		z = dL
		A = bf
		B = bg
		D = ae
		C = 25
		goto a
	}
	bF = lu
	goto cm
cn:
	gI = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	gJ = 0
	dO = gI
	dP = base.B2i32(bF == gJ)
	cd = base.B2i32(gI == gJ)
	goto co
cp:
	if cd != 0 {
		dS = dO
		bH = dP
		bi = bF
		bI = cd
		goto m
	}
	if bF != 0 {
		dS = dO
		bH = dP
		bi = bF
		bI = cd
		goto m
	}
	goto cq
cs:
	lz = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dQ = lA
	dR = lz
	goto ct
cu:
	gM = 1
	m.StepsLeft = b - 1
	lC = Fn2891(m, c, gM, dQ, dR, e, e)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == gM {
		l = bG
		n = dQ
		o = i
		p = j
		q = dR
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = as
		y = aU
		z = eT
		A = bf
		B = bg
		D = ae
		C = 26
		goto a
	}
	bh = lC
	goto cv
cw:
	eU = 0
	eV = base.B2i32(bh == eU)
	ce = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	lF = base.B2i32(ce == eU)
	if ce == eU {
		dS = ce
		bH = eV
		bi = bh
		bI = lF
		goto m
	}
	gN = base.B2i32(bh == 0)
	if bh == 0 {
		bG = ce
		gK = eV
		gL = bh
		eT = gN
		goto cr
	}
	gO = ce
	gP = eV
	gQ = gN
	goto cx
cy:
	gR = 0
	gS = base.B2i32(bH == gR)
	if gS == gR {
		goto e9
	}
	eW = gS
	eX = bH
fa:
	gV = as + 1
	if bi != 0 {
		aW = eW
		az = eX
		N = bi
		O = gV
		P = aU
		Q = bI
		R = bf
		S = bg
		T = ae
		goto b
	}
	gF = eW
	eP = eX
	dK = bi
	as = gV
	eQ = aU
	dL = bI
	eR = bg
	goto ci
e9:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = bg + lH
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(gT)+20)) = uint16(gU)
	eW = gT
	eX = gU
	goto fa
cA:
	lJ = *(*int32)(unsafe.Add(a, _consts[69]))
	dT = 0
	cg = lJ
	goto cB
cC:
	gY = lK
	goto cD
cE:
	m.StepsLeft = b - 1
	lM = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		l = dT
		n = cg
		o = i
		p = j
		q = cf
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = ae
		C = 27
		goto a
	}
	dU = lM
	goto cF
cG:
	gZ = base.B2i32(dU == 0)
	if dU == 0 {
		ch = gZ
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = dT
	bj = gZ
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = ae
	ay = 7
	goto c
cH:
	lQ = *(*int32)(unsafe.Add(a, _consts[64]))
	dV = base.B2i32(lQ == 0)
	goto cI
cJ:
	if dV != 0 {
		g1 = dV
		cj = ch
		dZ = cf
		cZ = ae
		goto cW
	}
	lS = *(*int32)(unsafe.Add(a, _consts[70]))
	dW = lS
	goto cK
cL:
	m.StepsLeft = b - 1
	lU = m.T0[dW].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		l = dW
		n = ch
		o = i
		p = j
		q = cf
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = ae
		C = 28
		goto a
	}
	bJ = lU
	goto cM
cN:
	lX = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(lX) <= 43 {
		goto fb
	}
fc:
	fD = *(*int64)(unsafe.Add(a, _consts[72]))
	if fD <= 0 {
		ew = fD
		goto t
	}
	hx = base.I64_extend_i32_s(bJ)
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if fD-hx <= bQ {
		goto fd
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	ew = bQ
t:
	lY = *(*int32)(unsafe.Add(a, _consts[74]))
	dX = 0
	ci = lY
	bR = ew
	goto cO
fb:
	*(*int32)(unsafe.Add(a, _consts[71])) = 44
	goto fc
fd:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	hy = *(*int64)(unsafe.Add(a, _consts[75]))
	if hy == 0 {
		ew = bQ
		goto t
	}
	if bQ < hy-hx {
		ew = bQ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = 0
	bj = bJ
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = bQ
	ay = 7
	goto c
cP:
	m.StepsLeft = b - 1
	l4 = m.T0[ci].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		l = dX
		n = bJ
		o = i
		p = j
		q = ci
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = bR
		C = 29
		goto a
	}
	aV = l4
	goto cQ
cR:
	if aV != 0 {
		l7 = *(*int32)(unsafe.Add(a, _consts[65]))
		dY = l7
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = dX
	bj = aV
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = bR
	ay = 7
	goto c
cT:
	m.StepsLeft = b - 1
	l9 = m.T0[dY].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		l = dY
		n = aV
		o = i
		p = j
		q = ci
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = bR
		C = 30
		goto a
	}
	eY = l9
	goto cU
cV:
	mc = 18698216
	md = *(*int32)(unsafe.Add(a, _consts[66]))
	eZ = md + eY
	*(*int32)(unsafe.Add(a, _consts[66])) = eZ
	me = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(me) < uint32(eZ) {
		goto fe
	}
ff:
	mf = 18698252
	mg = *(*int32)(unsafe.Add(a, _consts[67]))
	e0 = mg + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = e0
	mh = *(*int32)(unsafe.Add(a, _consts[77]))
	g0 = base.B2i32(uint32(e0) <= uint32(mh))
	if g0 == 0 {
		goto fg
	}
fh:
	ak = aV
	e7 = aV
	e8 = g0
	e9 = W
	fa = X
	fb = Y
	fc = Z
	fd = aa
	fF = bR
	goto y
fe:
	*(*int32)(unsafe.Add(a, _consts[76])) = eZ
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[77])) = e0
	goto fh
cX:
	mj = *(*int32)(unsafe.Add(a, _consts[74]))
	d0 = mj
	goto cY
cZ:
	m.StepsLeft = b - 1
	ml = m.T0[d0].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		l = d0
		n = cj
		o = i
		p = j
		q = dZ
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = cZ
		C = 31
		goto a
	}
	d1 = ml
	goto c0
c1:
	if d1 != 0 {
		ak = d1
		e7 = cj
		e8 = dZ
		e9 = W
		fa = X
		fb = Y
		fc = Z
		fd = aa
		fF = cZ
		goto y
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	ab = g2
	bj = cj
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = cZ
	ay = 7
	goto c
c3:
	mp = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = mp
	bj = e1
	at = e2
	au = e3
	av = e4
	aw = e5
	ax = e6
	aO = fE
	ay = 0
	goto c
c4:
	g6 = e8
	goto c5
c6:
	if ay != 0 {
		aW = ab
		az = bj
		N = ay
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = aO
		goto b
	}
	ms = base.B2i32(ab == 0)
	if ab == 0 {
		aW = ab
		az = ms
		N = ay
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = aO
		goto b
	}
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fe
	mt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(mt))) = ab
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = fe
	n5 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = n5
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = ab
	mu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if mu != fe {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if mv != 0 {
		goto u
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if mw != 0 {
		goto u
	}
	ff = 4
	fg = 1284
fi:
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ck))) = ff
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ea = fg
	aA = ck
	al = i
	am = j
	fj = ff
	aB = k
	ac = d
	aC = f
	cm = e
	aD = c
	aE = g
	aF = h
	aG = at
	aH = au
	aI = av
	aJ = aw
	aK = ax
	aP = aO
	goto dK
u:
	ff = 9
	fg = 1283
	goto fi
c7:
	my = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d2 = my
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2815(m, d2)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		l = d2
		n = az
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 32
		goto a
	}
	goto da
db:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bK = g8
	d3 = base.B2i32(g8 == 0)
	goto dc
dd:
	if d3 != 0 {
		bL = d3
		goto dq
	}
	mD = *(*int32)(unsafe.Add(a, _consts[64]))
	d4 = base.B2i32(mD == 0)
	goto de
df:
	if d4 != 0 {
		hb = d4
		goto dl
	}
	mF = *(*int32)(unsafe.Add(a, _consts[65]))
	d5 = mF
	goto dg
dh:
	m.StepsLeft = b - 1
	mH = m.T0[d5].(func(*base.Module, int32) int32)(m, bK)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		l = bK
		n = d5
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 33
		goto a
	}
	fh = mH
	goto di
dj:
	mK = 18698216
	mL = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = mL - fh
	mM = 18698252
	mN = *(*int32)(unsafe.Add(a, _consts[67]))
	g9 = mN - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = g9
	ha = g9
	goto dk
dm:
	mP = *(*int32)(unsafe.Add(a, _consts[68]))
	d6 = mP
	goto dn
do:
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		l = bK
		n = d6
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 34
		goto a
	}
	goto dp
dr:
	mT = *(*int32)(unsafe.Add(a, _consts[64]))
	d7 = base.B2i32(mT == 0)
	goto ds
dt:
	if d7 != 0 {
		he = d7
		goto dz
	}
	mV = *(*int32)(unsafe.Add(a, _consts[65]))
	d8 = mV
	goto du
dv:
	m.StepsLeft = b - 1
	mX = m.T0[d8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		l = d8
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 35
		goto a
	}
	fi = mX
	goto dw
dx:
	m0 = 18698216
	m1 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = m1 - fi
	m2 = 18698252
	m3 = *(*int32)(unsafe.Add(a, _consts[67]))
	hc = m3 - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = hc
	hd = hc
	goto dy
dA:
	m5 = *(*int32)(unsafe.Add(a, _consts[68]))
	d9 = m5
	goto dB
dC:
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		l = d9
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 36
		goto a
	}
	goto dD
dE:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = m9
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn2874(m, cl)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		l = cl
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 37
		goto a
	}
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	if N != 0 {
		bk = cl
		bl = bL
		aX = i
		aY = j
		aL = N
		aZ = k
		U = d
		a0 = f
		bO = e
		aM = c
		a1 = g
		a2 = h
		a3 = O
		a4 = P
		a5 = Q
		a6 = R
		a7 = S
		bb = T
		goto d
	}
	goto dJ
dL:
	m.StepsLeft = b - 1
	ne = Fn2811(m, cm, ac, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		l = ea
		n = aA
		o = al
		p = am
		q = fj
		r = ac
		s = aC
		t = cm
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 38
		goto a
	}
	eb = ne
	goto dM
dN:
	hf = ng
	goto dO
dQ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+60)))
	hh = 0
	fk = base.B2i32(ni&1 == hh)
	if fk != hh {
		fl = fk
		goto dR
	}
	bk = fk
	bl = aA
	aX = al
	aY = am
	aL = 0
	aZ = aB
	U = ac
	a0 = aC
	bO = ed
	aM = aD
	a1 = aE
	a2 = aF
	a3 = aG
	a4 = aH
	a5 = aI
	a6 = aJ
	a7 = aK
	bb = aP
	goto d
dS:
	m.StepsLeft = b - 1
	nk = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, 17949700, ac, al)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		l = fl
		n = aA
		o = al
		p = am
		q = ec
		r = ac
		s = aC
		t = ed
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 39
		goto a
	}
	an = nk
	goto dT
dU:
	hi = 0
	hj = base.B2i32(an == hi)
	if hj != hi {
		fm = hj
		goto dV
	}
	nn = base.B2i32(an == 101)
	if an == 101 {
		goto fj
	}
	hk = an
fk:
	bk = nn
	bl = aA
	aX = al
	aY = am
	aL = hk
	aZ = aB
	U = ac
	a0 = aC
	bO = an
	aM = aD
	a1 = aE
	a2 = aF
	a3 = aG
	a4 = aH
	a5 = aI
	a6 = aJ
	a7 = aK
	bb = aP
	goto d
fj:
	hk = 0
	goto fk
dW:
	m.StepsLeft = b - 1
	np = Fn2814(m, ac)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		l = fm
		n = aA
		o = al
		p = am
		q = ec
		r = ac
		s = aC
		t = an
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 40
		goto a
	}
	bM = np
	goto dX
dY:
	hl = base.B2i32(bM == 0)
	if bM == 0 {
		hg = hl
		ec = bM
		ed = an
		goto dP
	}
	fn = hl
	goto dZ
d0:
	hm = cr
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn2874(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		l = cE
		n = cF
		o = cG
		p = cH
		q = cI
		r = bN
		s = cK
		t = cL
		u = cM
		v = cN
		w = cO
		x = cP
		y = cQ
		z = cR
		A = cS
		B = cT
		D = c2
		C = 41
		goto a
	}
	goto d3
d4:
	*(*int32)(unsafe.Add(a, uint32(bN)+52)) = 0
	goto d5
d6:
	ny = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = ny
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn2803(m, U)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		l = bk
		n = bl
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = ee
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 42
		goto a
	}
	goto d9
ea:
	nC = *(*int32)(unsafe.Add(a, uint32(ee)+24))
	ef = nC + 52
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ef)))
	ho = hn + 4
	if hn != U {
		ef = ho
		goto fl
	}
	nD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(ef))) = nD
	nE = *(*int32)(unsafe.Add(a, _consts[64]))
	eg = base.B2i32(nE == 0)
	fo = ef
	eh = ho
	goto eb
ec:
	if eg != 0 {
		hr = eg
		hs = eh
		goto ei
	}
	nG = *(*int32)(unsafe.Add(a, _consts[65]))
	ei = nG
	goto ed
ee:
	m.StepsLeft = b - 1
	nI = m.T0[ei].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		l = ei
		n = fo
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = eh
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 43
		goto a
	}
	fp = nI
	goto ef
eg:
	nL = 18698216
	nM = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = nM - fp
	nN = 18698252
	nO = *(*int32)(unsafe.Add(a, _consts[67]))
	hp = nO - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = hp
	hq = hp
	goto eh
ej:
	nQ = *(*int32)(unsafe.Add(a, _consts[68]))
	fq = nQ
	goto ek
el:
	m.StepsLeft = b - 1
	m.T0[fq].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		l = fq
		n = fo
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = hs
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 44
		goto a
	}
	goto em
en:
	m.G0 = ek + 16
	m.StepsLeft = b
	return ej
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, pp, pq, pr, ps, pt, E, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, pF, pG, pH, pI, ab, bp, h, g, aK, W, jU, jV, jW, dX int32
	var jX, jY, jZ, j0, q, pJ, pK, pL, pM, pN, pO, pP, Q, pQ, pR, ga int32
	var gb, gc, gd, o, d, pS, ge, gf, gg, j1, dY, gh, j2, gi, dZ, gj int32
	var ca, j3, cb, d0, j4, j5, j6, j7, j8, d1, d2, d3, d4, d5, d6, f int32
	var gk, e, dc, bq, F, a3, pT, pU, j9, pV, dd, ka, kb, kc, kd, ke int32
	var kf, kg, pW, kh, ki, d7, pX, gl, kj, pY, kk, pZ, d8, p0, kl, gm int32
	var km, p1, kn, p2, d9, p3, ko, gn, kp, p4, kq, p5, ea, p6, kr, ks int32
	var cc, gp, kt, p7, eb, gq, gr, p8, ku, kv, p9, qa, qb, qc, qd, kw int32
	var qe, qf, gs, kx, qg, qh, qi, qj, qk, ql, qm, ky, qn, qo, gt, qp int32
	var gu, gv, qq, kz, qr, qs, qt, qu, qv, qw, qx, qy, kA, qz, qA, qB int32
	var qC, qD, gw, gx, gy, gz, gA, qE, kB, kC, kD, y, t, z, A, B int32
	var C, qF, kE, a4, X, kF, ac, kG, R, qG, de, qH, ec, ad, K, L int32
	var df, a5, kH, qI, cd, qJ, kI, qK, dg, qL, qM, kJ, gB, gC, G, N int32
	var O, ce, a6, cf, ed, qN, kK, kL, kM, kN, kO, gD, gE, cg, ch, qO int32
	var gF, kP, ee, gG, kQ, gH, gI, kR, kS, qP, dh, br, gJ, k, gK, kT int32
	var qQ, aL, ef, kU, qR, qS, eg, qT, eh, gL, ei, aM, gM, qU, qV, ej int32
	var kV, kW, kX, gN, qW, kY, ci, cj, ck, a7, bs, di, gO, dj, gP, gQ int32
	var kZ, ek, el, em, en, k0, dk, aN, a8, a9, ba, gR, eo, gS, k1, k2 int32
	var k3, cl, bt, bu, cm, k4, k5, gT, k6, k7, gU, qX, k8, ep, Y, aO int32
	var dl, aP, T, aQ, aR, qY, gV, k9, la, lb, qZ, dm, eq, er, gW, q0 int32
	var q1, lc, q2, bb, q3, q4, q5, gX, q6, ld, dn, es, cn, q7, gY, co int32
	var bv, le, lf, lg, lh, et, cp, q8, gZ, li, q9, lj, cq, cr, do, ra int32
	var lk, rb, rc, rd, re, rf, rg, bw, rh, ri, rj, rk, rl, rm, rn, dp int32
	var g0, g1, g2, ll, eu, ev, ro, rp, rq, rr, rs, rt, ru, lm, rv, rw int32
	var g3, rx, ln, ry, rz, dq, rA, rB, rC, ew, lo, dr, g4, rD, lp, cs int32
	var g5, aS, g6, ex, lq, lr, ls, lt, lu, ey, bx, lv, lw, lx, ly, lz int32
	var g7, g8, g9, lA, lB, rE, rF, rG, rH, rI, rJ, by, rK, rL, rM, lC int32
	var rN, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, lD, lE, lF, hk, lG int32
	var hl, hm, lH, lI, hn, lJ, ho, hp, lK, lL, lM, lN, lO, lP, rO, ez int32
	var eA, hq, hr, eB, hs, eC, eD, ht, eE, lQ, lR, lS, hu, lT, hv, hw int32
	var lU, lV, eF, lW, hx, hy, lX, lY, lZ, l6, l7, l8, rP, ct, rQ, rR int32
	var rS, rT, rU, i, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int32
	var r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, ae, l9, af int32
	var eG, ma, ag, eH, l, eI, cu, bz, mb, Z, mc, bA, bB, bC, ds, bD int32
	var bE, bF, bG, bH, bI, hz, sk, sl, sm, sn, so, sp, sq, aa, sr, ss int32
	var eJ, md, bJ, hA, cv, cw, st, me, su, eK, eL, sv, mf, dt, sw, sx int32
	var sy, sz, sA, bK, sB, sC, sD, sE, sF, sG, sH, hB, du, hC, mg, mh int32
	var eM, eN, sI, sJ, sK, sL, sM, sN, sO, eO, sP, sQ, mi, eP, eQ, sR int32
	var sS, eR, sT, mj, mk, sU, sV, dv, sW, ml, eS, sX, mm, sY, mn, sZ int32
	var cx, s0, mo, s1, mp, hD, hE, s2, s3, s4, hF, s5, hG, hH, hI, hJ int32
	var hK, s6, s7, s8, s9, ta, tb, bL, tc, td, te, mq, tf, mr, ms, bM int32
	var tg, mt, hL, th, hM, dw, bc, bd, ti, tj, eT, tk, hN, tl, tm, p int32
	var tn, hO, to, tp, mu, dx, eU, hP, hQ, hR, tq, tr, ts, tt, tu, tv int32
	var tw, tx, mv, ty, tz, cy, mw, tA, dy, mx, eV, my, mz, mA, tB, tC int32
	var be, eW, tD, tE, mB, tF, hS, hT, tG, hU, mC, tH, mD, mE, tI, tJ int32
	var tK, tL, tM, tN, tO, tP, tQ, mF, eX, hV, dz, dA, tR, tS, mG, mH int32
	var hW, hX, dB, dC, tT, mI, eY, mJ, mK, eZ, e0, e1, tU, hY, hZ, h0 int32
	var h1, h2, h3, e2, tV, mL, tW, tX, tY, tZ, t0, mM, t1, t2, h4, mN int32
	var t3, t4, t5, t6, t7, t8, t9, mO, ua, ub, e3, uc, h5, h6, ud, mP int32
	var ue, uf, ug, uh, ui, uj, uk, ul, mQ, um, un, uo, up, uq, e4, e5 int32
	var e6, h7, cz, e7, e8, e9, fa, ur, fb, us, mR, h8, mS, mT, mU, mV int32
	var bf, h9, ia, mW, ib, mX, ic, mY, id, U, ie, mZ, ig, V, ih, s int32
	var ii, m0, ij, m1, ik, m2, il, m3, im, m4, in, cA, io, m5, ip, m6 int32
	var iq, m7, ir, m8, is, m9, it, na, iu, ut, iv, nb, nc, n, S, nd int32
	var ah, ne, ai, aj, ak, aT, r, P, aU, iw, nf, cB, ix, iy, dD, uu int32
	var fc, uv, ng, uw, ux, nh, ni, H, fd, dE, dF, uy, nj, uz, uA, uB int32
	var uC, uD, cC, uE, uF, uG, uH, uI, uJ, cD, cE, bN, aV, cF, bg, uK int32
	var uL, uM, uN, uO, uP, uQ, fe, uR, nk, uS, uT, nl, uU, uV, uW, uX int32
	var nm, uY, uZ, u0, nn, u1, iz, u2, u3, u4, u5, u6, u7, cG, u8, u9 int32
	var va, vb, vc, no, iA, al, iB, aW, bO, ff, fg, fh, np, iC, iD, iE int32
	var nq, iF, nr, iG, iH, iI, ns, nt, dG, nu, nv, aX, iJ, iK, nw, nx int32
	var iL, iM, vd, ny, nz, iN, nA, iO, nB, iP, fi, fj, ve, iQ, vf, nC int32
	var vg, nD, vh, nE, nF, fk, nG, nH, fl, nI, iR, nJ, iS, iT, vi, fm int32
	var vj, nK, vk, vl, nL, nM, I, fn, dH, dI, dJ, vm, nN, vn, vo, vp int32
	var vq, vr, cH, vs, vt, vu, vv, vw, vx, cI, cJ, bP, aY, cK, bh, vy int32
	var vz, vA, vB, vC, vD, vE, fo, vF, nO, vG, vH, nP, vI, vJ, vK, vL int32
	var nQ, vM, vN, vO, nR, vP, iU, vQ, vR, vS, vT, vU, vV, cL, vW, vX int32
	var vY, vZ, v0, nS, iV, am, iW, aZ, bQ, fp, fq, fr, nT, iX, iY, iZ int32
	var nU, i0, nV, i1, i2, i3, nW, nX, dK, nY, nZ, a0, i4, i5, n0, n1 int32
	var i6, i7, v1, n2, n3, i8, n4, i9, n5, ja, fs, ft, v2, jb, v3, n6 int32
	var v4, n7, v5, n8, n9, fu, oa, ob, fv, oc, fw, jc, fx, fy, fz, v6 int32
	var v7, od, oe, of, og, bi, fA, bj, bk, bl, v8, oh, oi, oj, fB, ok int32
	var jd, dL, je, dM, dN, v9, cM, wa, wb, wc, fC, wd, ol, fD, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, we, om, wf, wg, wh, wi, wj, on int32
	var wk, wl, jp, oo, wm, wn, wo, wp, wq, wr, ws, op, wt, wu, fE, wv int32
	var jq, jr, ww, oq, wx, wy, wz, wA, wB, wC, wD, wE, or, wF, wG, wH int32
	var wI, wJ, js, fF, fG, cN, fH, jt, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, wK, wL, os, ju, fX, wM, jv, jw, jx int32
	var bm, fY, jy, wN, wO, wP, cO, wQ, wR, wS, jz, ot, wT, jA, wU, ou int32
	var ov, ow, wV, ox, wW, oy, wX, wY, wZ, w0, w1, oz, w2, w3, jB, oA int32
	var w4, w5, w6, w7, w8, w9, xa, oB, xb, xc, fZ, xd, jC, jD, xe, oC int32
	var xf, xg, xh, xi, xj, xk, xl, xm, oD, xn, xo, xp, xq, xr, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, xs, xt, xu, xv, xw, xx, j, xy, xz, xA, oE int32
	var xB, oF, cP, cQ, cR, bR, cS, cT, cU, cV, cW, cX, bS, cY, cZ, c0 int32
	var c1, c2, xC, xD, xE, jE, xF, a1, f0, c3, c4, dO, dP, dQ, c5, c6 int32
	var dR, a2, c7, dS, dT, c8, dU, xG, oG, oH, oI, jF, xH, oJ, xI, xJ int32
	var xK, xL, xM, oK, xN, xO, f1, oL, xP, xQ, xR, xS, xT, xU, xV, oM int32
	var xW, xX, f2, xY, oN, jG, xZ, x0, c9, x1, oO, x2, oP, x3, x4, x5 int32
	var x6, x7, x8, oQ, x9, ya, yb, oR, yc, dV, yd, ye, yf, yg, yh, jH int32
	var yi, u, v, D, w, x, yj, da, db, bT, yk, yl, bn, bo, ym, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, yn int32
	var yo, yp, yq, yr, ys, J, yt, yu, yv int32
	var jI, oS, jJ, f3, dW, oT, f4, oU, yw, oV, oW, jK, oX, yx, oY, yy int64
	var f5, oZ, yz, o0, yA, o1, o2, f6, yB, jL, f7, o3, o4, jM, jN, jO int64
	var o5, yC, yD, o6, yE, yF, o7, o8, jP, o9, yG, yH, pa, f8, pb, yI int64
	var pc, pd, jQ, pe, jR, pf, yJ, yK, pg, yL, yM, ph, pi, jS, pj, yN int64
	var yO, pk, f9, pl, yP, pm, pn, jT, po int64
	c = 0
	pp = m.G1
	if pp == 2 {
		goto ak
	}
	ab = l0
	bp = l1
	h = l2
	g = l3
	aK = l4
	W = l5
	jU = c
	jV = c
	jW = c
	dX = c
	jX = c
	jY = c
	jZ = c
	j0 = c
	q = c
al:
	pJ = m.G1
	if pJ == 2 {
		goto am
	}
	Q = c
an:
	pQ = m.G1
	if pQ == 0 {
		goto ao
	}
	gc = jU
	gd = jV
	o = jW
	d = jX
ap:
	pS = m.G1
	if pS == 0 {
		goto aq
	}
	f = bp
	gk = gc
	e = gd
	dc = dX
	bq = jY
	F = jZ
	a3 = j0
ar:
	pT = m.G1
	if pT == 0 {
		goto as
	}
	eb = aK
	gq = gk
	gr = q
at:
	p8 = m.G1
	ku = 0
	if base.B2i32(p8 == ku)|base.B2i32(Q == ku) != 0 {
		goto au
	}
av:
	qD = m.G1
	if qD == 0 {
		goto aw
	}
	gw = f
	gx = eb
	gy = gq
	gz = o
	gA = gr
z:
	qE = m.G1
	if qE == 0 {
		goto ax
	}
	kC = gx
	kD = e
ay:
	y = gw
	t = kC
	z = gy
	A = kD
	B = gz
	C = gA
a:
	qF = m.G1
	if qF != 0 {
		goto az
	}
	kE = t - 2
aA:
	a4 = y
	X = t
	kF = z
	ac = A
	kG = B
	R = kE
aB:
	qG = m.G1
	if qG == 0 {
		goto aC
	}
	dh = ab
	br = a4
	gJ = kF
	k = ac
	gK = kG
	kT = dc
aD:
	qQ = m.G1
	if qQ == 0 {
		goto aE
	}
	ep = dh
	Y = br
	aO = W
	dl = gJ
	aP = gK
	T = kT
	aQ = bq
	aR = a3
aF:
	qY = m.G1
	if qY == 0 {
		goto aG
	}
	dm = ep
	eq = h
	er = g
	gW = X
aH:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(Q == 1) != 0 {
		goto aI
	}
	bb = er
aJ:
	q3 = m.G1
	if q3 == 0 {
		goto aK
	}
	lg = dm
	lh = eq
	et = bb
	cp = gW
aL:
	q8 = m.G1
	if q8 == 0 {
		goto aM
	}
	cq = lg
	cr = lh
	do = dl
aN:
	ra = m.G1
	if cr != 0 {
		goto aO
	}
	lk = 1
aP:
	if lk != 0 {
		goto aQ
	}
	ez = cq
	eA = Y
	hq = cr
	hr = et
	eB = cp
	hs = aO
	eC = do
	eD = k
	ht = aP
	eE = T
	lQ = c
	lR = c
	lS = c
	hu = d
	lT = c
	hv = aQ
	hw = Q
	lU = c
	lV = c
	eF = F
	lW = c
	hx = aR
	hy = R
	lX = c
	lY = c
	lZ = c
	l6 = c
	l7 = c
	l8 = c
aR:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(hw == 3) != 0 {
		goto aS
	}
	oF = hr
aT:
	cP = ez
	cQ = eA
	cR = hq
	bR = oF
	cS = eB
	cT = hs
	cU = eC
	cV = eD
	cW = ht
	cX = eE
	bS = hu
	cY = hv
	cZ = hw
	c0 = eF
	c1 = hx
	c2 = hy
j:
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(cZ == 4) != 0 {
		goto aU
	}
	jE = cW
aV:
	xF = m.G1
	if xF == 0 {
		bn = jE
		bo = bS
		goto e
	}
	a1 = cP
	f0 = cQ
	c3 = cR
	c4 = bR
	dO = cS
	dP = cT
	dQ = cU
	c5 = cV
	c6 = jE
	dR = cX
	a2 = bS
	c7 = cY
	dS = cZ
	dT = c0
	c8 = c1
	dU = c2
m:
	xG = m.G1
	if xG == 0 {
		goto aW
	}
	jF = f0
aX:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(dS == 5) != 0 {
		goto aY
	}
	dV = jF
aZ:
	yd = m.G1
	if yd == 0 {
		goto a0
	}
a1:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(dS == 6) != 0 {
		goto a2
	}
	jH = c6
a3:
	yi = m.G1
	if yi == 0 {
		bn = jH
		bo = a2
		goto e
	}
	u = c3
	v = c4
	D = c5
	w = jH
	x = a2
b:
	yj = m.G1
	if yj == 0 {
		goto a4
	}
a5:
	da = v
	db = w
	bT = x
k:
	yk = m.G1
	if yk == 0 {
		goto a6
	}
a7:
	bn = db
	bo = bT
e:
	ym = m.G1
	if ym == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 60
	pt = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(E)))
	pv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	px = *(*int32)(unsafe.Add(a, uint32(E)+16))
	py = *(*int32)(unsafe.Add(a, uint32(E)+20))
	pz = *(*int32)(unsafe.Add(a, uint32(E)+24))
	pA = *(*int32)(unsafe.Add(a, uint32(E)+28))
	pB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	pC = *(*int32)(unsafe.Add(a, uint32(E)+36))
	pD = *(*int32)(unsafe.Add(a, uint32(E)+40))
	pE = *(*int32)(unsafe.Add(a, uint32(E)+44))
	pF = *(*int32)(unsafe.Add(a, uint32(E)+48))
	pG = *(*int32)(unsafe.Add(a, uint32(E)+52))
	pH = *(*int32)(unsafe.Add(a, uint32(E)+56))
	pI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = pu
	bp = pI
	h = pv
	g = pw
	aK = px
	W = py
	jU = pz
	jV = pA
	jW = pB
	dX = pC
	jX = pD
	jY = pE
	jZ = pF
	j0 = pG
	q = pH
	goto al
f:
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = b9
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 4
	ys = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = b3
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = b5
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = b6
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = b7
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = b8
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv + 60
	m.StepsLeft = b
	return 0
am:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	Q = pP
	goto an
ao:
	pR = m.G0
	ga = pR - 16
	m.G0 = ga
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = gb
	gc = base.B2i32(ab == gb)
	gd = gb
	o = 2
	d = ga
	goto ap
aq:
	if gc != 0 {
		u = h
		v = g
		D = gd
		w = o
		x = d
		goto b
	}
	ge = 1
	gf = 8192
	if bp == 0 {
		goto A
	}
	if W&1 == 0 {
		goto A
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gg == 32 {
		goto B
	}
	if 4294967291 <= uint32(base.I32_extend8_s(gg)-14) {
		goto B
	}
	ca = bp
	j3 = gg
	cb = ab
	d0 = dX
a9:
	j4 = 0
	switch j3 - 43 {
	case 0:
		goto ba
	default:
		d1 = ca
		d2 = cb
		d3 = d0
		d4 = j4
		d5 = ge
		d6 = gf
	case 2:
		goto bb
	}
n:
	f = d1
	gk = base.B2i32(0 < aK)
	e = d2
	dc = d3
	bq = d4
	F = d5
	a3 = d6
	goto ar
A:
	d1 = bp
	d2 = ab
	d3 = dX
	d4 = 0
	d5 = ge
	d6 = gf
	goto n
B:
	j1 = ab + bp - 1
	dY = bp
	gh = ab
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dY == 1 {
		goto bc
	}
	j2 = 1
	gi = dY - j2
	dZ = gh + j2
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if gj == 32 {
		dY = gi
		gh = dZ
		goto C
	}
	if 4294967290 < uint32(base.I32_extend8_s(gj)-14) {
		dY = gi
		gh = dZ
		goto C
	}
	ca = gi
	j3 = gj
	cb = dZ
	d0 = j1
	goto a9
bc:
	u = h
	v = g
	D = j1
	w = o
	x = d
	goto b
bb:
	j6 = 1
	if ca == j6 {
		u = h
		v = g
		D = cb
		w = o
		x = d
		goto b
	}
	j7 = 1
	j8 = 0
	d1 = ca - j7
	d2 = cb + j7
	d3 = d0
	d4 = j6
	d5 = j8
	d6 = j8
	goto n
ba:
	if ca == 1 {
		u = h
		v = g
		D = cb
		w = o
		x = d
		goto b
	}
	j5 = 1
	d1 = ca - j5
	d2 = cb + j5
	d3 = d0
	d4 = j4
	d5 = ge
	d6 = gf
	goto n
as:
	if gk == 0 {
		goto bd
	}
	if W&4 == 0 {
		cc = aK
		goto o
	}
	if uint32(f) < 2 {
		cc = aK
		goto o
	}
	switch base.I32_rotl(aK-2, int32(31)) {
	case 0:
		goto be
	default:
		cc = aK
	case 3:
		goto bf
	case 4:
		goto bg
	case 7:
		goto bh
	}
o:
	gp = cc - 2
	kt = base.B2i32(35 <= uint32(gp))
	if kt == 0 {
		goto bi
	}
	eb = cc
	gq = kt
	gr = gp
	goto at
D:
	if -1 <= aK {
		goto bj
	}
	ks = 0 - aK
bk:
	cc = ks
	goto o
bd:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if pU != 48 {
		goto D
	}
	if f < 2 {
		goto D
	}
	j9 = 8
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	dd = pV - 66
	switch dd {
	case 0, 32:
		goto bl
	default:
		y = f
		t = j9
		z = dd
		A = e
		B = o
		C = q
		goto a
	case 2, 34:
	case 13, 45:
		goto bm
	case 22, 54:
		goto bn
	}
	if uint32(f) < 3 {
		goto bo
	}
	ke = 2
	y = f - ke
	t = 10
	z = dd
	A = e + ke
	B = o
	C = q
	goto a
bm:
	kc = base.B2i32(3 <= uint32(f))
	if kc == 0 {
		goto bp
	}
	kd = 2
	y = f - kd
	t = j9
	z = kc
	A = e + kd
	B = o
	C = q
	goto a
bl:
	kb = base.B2i32(3 <= uint32(f))
	if kb == 0 {
		goto bq
	}
	gw = f - 2
	gx = kb
	gy = dd
	gz = o
	gA = q
	goto z
bn:
	if !(uint32(f) < 3) {
		ka = 2
		y = f - ka
		t = 16
		z = dd
		A = e + ka
		B = o
		C = q
		goto a
	}
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bq:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bp:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bo:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bh:
	gn = 16
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p4 = base.B2i32(kp != 48)
	if kp != 48 {
		y = f
		t = gn
		z = p4
		A = e
		B = o
		C = q
		goto a
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p5 = base.B2i32(kq|32 != 120)
	if kq|32 != 120 {
		y = f
		t = gn
		z = p5
		A = e
		B = o
		C = q
		goto a
	}
	ea = 2
	p6 = base.B2i32(f == ea)
	if f == ea {
		u = h
		v = g
		D = e
		w = ea
		x = d
		goto b
	}
	kr = 2
	y = f - kr
	t = gn
	z = p6
	A = e + kr
	B = ea
	C = q
	goto a
bg:
	gm = 10
	km = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p1 = base.B2i32(km != 48)
	if km != 48 {
		y = f
		t = gm
		z = p1
		A = e
		B = o
		C = q
		goto a
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p2 = base.B2i32(kn|32 != 100)
	if kn|32 != 100 {
		y = f
		t = gm
		z = p2
		A = e
		B = o
		C = q
		goto a
	}
	d9 = 2
	p3 = base.B2i32(f == d9)
	if f == d9 {
		u = h
		v = g
		D = e
		w = d9
		x = d
		goto b
	}
	ko = 2
	y = f - ko
	t = gm
	z = p3
	A = e + ko
	B = d9
	C = q
	goto a
bf:
	gl = 8
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	pY = base.B2i32(kj != 48)
	if kj != 48 {
		y = f
		t = gl
		z = pY
		A = e
		B = o
		C = q
		goto a
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	pZ = base.B2i32(kk|32 != 111)
	if kk|32 != 111 {
		y = f
		t = gl
		z = pZ
		A = e
		B = o
		C = q
		goto a
	}
	d8 = 2
	p0 = base.B2i32(f == d8)
	if f == d8 {
		u = h
		v = g
		D = e
		w = d8
		x = d
		goto b
	}
	kl = 2
	y = f - kl
	t = gl
	z = p0
	A = e + kl
	B = d8
	C = q
	goto a
be:
	kf = 2
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	pW = base.B2i32(kg != 48)
	if kg != 48 {
		y = f
		t = kf
		z = pW
		A = e
		B = o
		C = q
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ki = base.B2i32(kh|32 != 98)
	if kh|32 != 98 {
		y = f
		t = kf
		z = ki
		A = e
		B = o
		C = q
		goto a
	}
	d7 = 2
	pX = base.B2i32(f == d7)
	if f == d7 {
		u = h
		v = g
		D = e
		w = d7
		x = d
		goto b
	}
	gw = f - 2
	gx = pX
	gy = ki
	gz = d7
	gA = q
	goto z
bj:
	ks = 10
	goto bk
bi:
	p7 = base.B2i32(f == 0)
	if f == 0 {
		u = h
		v = g
		D = e
		w = o
		x = d
		goto b
	}
	a4 = f
	X = cc
	kF = p7
	ac = e
	kG = o
	R = gp
	goto aB
au:
	kv = 0
	p9 = m.G1
	if p9 == 2 {
		goto br
	}
	gs = eb
	kx = kv
bs:
	qg = m.G1
	if qg == 2 {
		goto bt
	}
	ky = kv
bu:
	qn = m.G1
	if qn == 0 {
		goto bv
	}
	gu = gs
	gv = kx
bw:
	qq = m.G1
	kz = 0
	if base.B2i32(qq == kz)|base.B2i32(ky == kz) != 0 {
		goto bx
	}
by:
	qs = m.G1
	if qs == 0 {
		goto bz
	}
bA:
	qC = m.G1
	if qC == 1 {
		bU = ab
		bV = f
		bW = h
		bX = g
		bY = eb
		bZ = W
		b0 = gq
		b1 = e
		b2 = o
		b3 = dc
		b4 = d
		b5 = bq
		b6 = F
		b7 = a3
		b8 = gr
		b9 = 0
		goto f
	}
	goto av
br:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(kw)))
	qf = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	gs = qe
	kx = qf
	goto bs
bB:
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = 0
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 4
	qy = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = gu
	*(*int32)(unsafe.Add(a, uint32(kA)+4)) = gv
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 8
	goto bA
bt:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	ky = qm
	goto bu
bv:
	qo = m.G0
	gt = qo - 16
	m.G0 = gt
	*(*int32)(unsafe.Add(a, uint32(gt))) = gs
	qp = *(*int32)(unsafe.Add(a, _consts[78]))
	gu = qp
	gv = gt
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3992(m, gu, 16904959, gv)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto bB
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	kB = 2
	kC = kB
	kD = e + kB
	goto ay
az:
	kE = C
	goto aA
aC:
	de = ac - ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if qH != 48 {
		ce = a4
		a6 = ac
		cf = de
		ed = dc
		goto p
	}
	if a4 == 1 {
		ce = a4
		a6 = ac
		cf = de
		ed = dc
		goto p
	}
	ec = 0
	if ec <= a4 {
		goto bC
	}
	ad = ec
bD:
	if ac == ad {
		G = ac
		N = de
		O = ec
		goto c
	}
	K = ac
	L = de
	df = ec
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = K + 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if kH == 48 {
		goto bF
	}
	if W&2 == 0 {
		G = K
		N = L
		O = df
		goto c
	}
	if kH != 95 {
		G = K
		N = L
		O = df
		goto c
	}
	if df != 0 {
		G = K
		N = L
		O = df
		goto c
	}
	qK = base.B2i32(ad == a5)
	if ad == a5 {
		G = K
		N = L
		O = qK
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	qL = base.B2i32(dg == 0)
	if dg == 0 {
		G = K
		N = L
		O = qL
		goto c
	}
	qM = base.B2i32(dg == 32)
	if dg == 32 {
		G = K
		N = L
		O = qM
		goto c
	}
	kJ = 1
	if 4294967290 < uint32(base.I32_extend8_s(dg)-14) {
		G = K
		N = L
		O = kJ
		goto c
	}
	gB = L
	gC = kJ
bG:
	if a5 != ad {
		K = a5
		L = gB
		df = gC
		goto bE
	}
	G = ad
	N = gB
	O = gC
c:
	if ad == 0 {
		ce = a4
		a6 = G
		cf = N
		ed = O
		goto p
	}
	ce = ad - G
	a6 = G
	cf = N
	ed = O
p:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	kK = int32(*(*int8)(unsafe.Add(a, uint32(qN)+uint32(_consts[79]))))
	kL = 0
	if base.B2i32(kL <= kK)&base.B2i32(kK < X) == kL {
		goto bH
	}
	if g != 0 {
		goto bI
	}
bJ:
	kO = d + 12
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(kO))) = gD
	if ce != 0 {
		goto bK
	}
	kR = gD
	kS = gD
bL:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = kS
	qP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = kR
	br = ce
	gJ = qP
	k = a6
	gK = cf
	kT = ed
	goto aD
bC:
	ad = a4 + ac
	goto bD
bF:
	qI = base.B2i32(ad == a5)
	if ad == a5 {
		G = K
		N = L
		O = qI
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cd == 0 {
		G = K
		N = L
		O = cd
		goto c
	}
	if cd == 32 {
		G = K
		N = L
		O = cd
		goto c
	}
	qJ = base.B2i32(4294967290 < uint32(base.I32_extend8_s(cd)-14))
	if 4294967290 < uint32(base.I32_extend8_s(cd)-14) {
		G = K
		N = L
		O = qJ
		goto c
	}
	kI = L + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kI
	gB = kI
	gC = 0
	goto bG
bH:
	if cf != 0 {
		goto bM
	}
	kM = 2
bN:
	if h != 0 {
		goto bO
	}
	kN = 2
bP:
	u = h
	v = g
	D = a6
	w = kN
	x = d
	goto b
bM:
	kM = 1
	goto bN
bO:
	kN = kM
	goto bP
bI:
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	goto bJ
bK:
	gE = ce
	cg = 0
	ch = a6
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(qO)+uint32(_consts[79]))))
	if gF == -1 {
		goto bQ
	}
	if X <= gF {
		goto bR
	}
	kP = X * cg
	ee = kP + gF
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(X)*base.I64_extend_i32_u(cg))>>32) == 0)&base.B2i32(uint32(kP) <= uint32(ee)) == 0 {
		goto bS
	}
bT:
	gG = ch + 1
	if gE < 0 {
		cg = ee
		ch = gG
		goto E
	}
	kQ = gE - 1
	if kQ != 0 {
		gE = kQ
		cg = ee
		ch = gG
		goto E
	}
	gH = ee
	gI = gG
F:
	kR = gH
	kS = gI - a6
	goto bL
bQ:
	gH = cg
	gI = ch
	goto F
bR:
	gH = cg
	gI = ch
	goto F
bS:
	*(*int32)(unsafe.Add(a, uint32(kO))) = 1
	goto bT
aE:
	if gJ != 0 {
		kX = gK
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ef = aL + k
	kU = base.B2i32(aL == 0)
	if aL == 0 {
		goto H
	}
	if W&2 == 0 {
		goto H
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if qR == 95 {
		kX = kU
		goto G
	}
H:
	if h != 0 {
		goto bU
	}
bV:
	if g != 0 {
		goto bW
	}
bX:
	if h != 0 {
		a1 = dh
		f0 = br
		c3 = h
		c4 = g
		dO = X
		dP = W
		dQ = ef
		c5 = k
		c6 = kU
		dR = aL
		a2 = d
		c7 = bq
		dS = Q
		dT = F
		c8 = a3
		dU = R
		goto m
	}
	eg = 2
	qT = base.B2i32(aL == 0)
	if aL == 0 {
		bn = eg
		bo = d
		goto e
	}
	eh = br + k
	gL = base.B2i32(0 <= br)
	ei = qT
	aM = ef
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL == 0 {
		goto bY
	}
	qU = base.B2i32(uint32(eh) <= uint32(aM))
	if uint32(eh) <= uint32(aM) {
		a1 = dh
		f0 = qU
		c3 = ei
		c4 = g
		dO = eh
		dP = W
		dQ = aM
		c5 = gL
		c6 = eg
		dR = aL
		a2 = d
		c7 = bq
		dS = Q
		dT = F
		c8 = a3
		dU = R
		goto m
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ej = qV
bZ:
	kV = aM + 1
	kW = base.B2i32(ej&255 == 32)
	if ej&255 == 32 {
		ei = kW
		aM = kV
		goto I
	}
	if 4294967291 <= uint32(base.I32_extend8_s(ej)-14) {
		ei = kW
		aM = kV
		goto I
	}
	bn = eg
	bo = d
	goto e
G:
	if br == 0 {
		goto b0
	}
	if h != 0 {
		goto J
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if qW != 95 {
		goto J
	}
	da = g
	db = 2
	bT = d
	goto k
bU:
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	goto bV
bW:
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + qS
	goto bX
bY:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gM != 0 {
		ej = gM
		goto bZ
	}
	a1 = dh
	f0 = gM
	c3 = ei
	c4 = g
	dO = eh
	dP = W
	dQ = aM
	c5 = gL
	c6 = eg
	dR = aL
	a2 = d
	c7 = bq
	dS = Q
	dT = F
	c8 = a3
	dU = R
	goto m
K:
	if h != 0 {
		goto b1
	}
b2:
	if g != 0 {
		goto b3
	}
b4:
	k8 = X - 1
	ep = k8 & X
	Y = gU + k
	aO = k4
	dl = k8
	aP = k5
	T = gT
	aQ = k6
	aR = k7
	goto aF
b0:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gN
	k4 = W
	k5 = kX
	gT = gN
	k6 = bq
	k7 = a3
	gU = gN
	goto K
J:
	kY = 0
	ci = br
	cj = kY
	ck = k
	a7 = kY
	bs = k
	di = a3
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = ck + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if dj != 95 {
		goto b5
	}
	kZ = 95
	if cj&255 == 0 {
		ek = kZ
		el = a7
		em = bs
		en = di
		goto M
	}
	if h != 0 {
		cl = kZ
		bt = a7
		bu = bs
		cm = di
		goto g
	}
	da = g
	db = 2
	bT = d
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	k4 = cl
	k5 = ck
	gT = bt
	k6 = bu
	k7 = cm
	gU = bu - k
	goto K
l:
	if h != 0 {
		goto N
	}
	if aN&255 == 0 {
		goto N
	}
	da = g
	db = 2
	bT = d
	goto k
b6:
	dk = 0
	aN = ek
	a8 = el
	a9 = em
	ba = en
	goto l
M:
	if ci <= 0 {
		cj = ek
		ck = gO
		a7 = el
		bs = em
		di = en
		goto L
	}
	k0 = ci - 1
	if k0 != 0 {
		ci = k0
		cj = ek
		ck = gO
		a7 = el
		bs = em
		di = en
		goto L
	}
	goto b6
b5:
	if dj == 0 {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = di
		goto l
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(dj)+uint32(_consts[79]))))
	gQ = base.B2i32(gP < 0)
	if gP < 0 {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = gQ
		goto l
	}
	if X <= gP {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = gQ
		goto l
	}
	ek = 0
	el = a7 + 1
	em = gO
	en = gQ
	goto M
N:
	if dj == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	if h != 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	if dk == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	gR = dj
	eo = dk
	gS = ck + 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR&255 == 32 {
		goto O
	}
	if uint32(base.I32_extend8_s(gR)-9) <= 4 {
		goto O
	}
	u = h
	v = g
	D = k
	w = 2
	x = d
	goto b
b8:
	cl = aN
	bt = a8
	bu = a9
	cm = ba
	goto g
O:
	if 0 < eo {
		goto b9
	}
	k2 = eo
ca:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if k3 != 0 {
		gR = k3
		eo = k2
		gS = gS + 1
		goto b7
	}
	goto b8
b9:
	k1 = eo - 1
	if k1 == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	k2 = k1
	goto ca
b1:
	*(*int32)(unsafe.Add(a, uint32(h))) = gU + k
	goto b2
b3:
	qX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = gT + qX
	goto b4
aG:
	if ep != 0 {
		lg = ep
		lh = h
		et = g
		cp = X
		goto aL
	}
	gV = 32 - base.I32_clz(dl)
	k9 = 31
	la = 5
	lb = int32(uint32(T)>>(uint(la)%32)) * gV
	qZ = *(*int32)(unsafe.Add(a, _consts[80]))
	dm = gV
	eq = qZ
	er = int32(uint32(gV*(T&k9)+k9)>>(uint(la)%32)) + lb
	gW = lb
	goto aH
aI:
	m.StepsLeft = b - 1
	q1 = Fn3251(m, eq, er, F)
	a = m.M
	b = m.StepsLeft
	lc = 1
	q2 = m.G1
	if q2 == lc {
		bU = dm
		bV = Y
		bW = eq
		bX = er
		bY = gW
		bZ = aO
		b0 = dl
		b1 = k
		b2 = aP
		b3 = T
		b4 = d
		b5 = aQ
		b6 = F
		b7 = aR
		b8 = R
		b9 = lc
		goto f
	}
	bb = q1
	goto aJ
aK:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if q4&64 != 0 {
		goto cb
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	gX = q5
cc:
	q6 = base.B2i32(uint32(Y) <= uint32(k))
	if uint32(Y) <= uint32(k) {
		cP = dm
		cQ = Y
		cR = q6
		bR = bb
		cS = gX
		cT = aO
		cU = dl
		cV = k
		cW = aP
		cX = T
		bS = d
		cY = aQ
		cZ = Q
		c0 = F
		c1 = aR
		c2 = R
		goto j
	}
	ld = Y
	dn = gX
	es = 0
	jI = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = ld - 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	oS = int64(*(*int8)(unsafe.Add(a, uint32(q7)+uint32(_consts[79]))))
	if oS < 0 {
		co = dn
		bv = es
		f3 = jI
		goto P
	}
	jJ = oS<<(uint(base.I64_extend_i32_u(es))%64) | jI
	gY = dm + es
	if gY < 32 {
		co = dn
		bv = gY
		f3 = jJ
		goto P
	}
	*(*uint32)(unsafe.Add(a, uint32(dn))) = uint32(jJ)
	co = dn + 4
	bv = gY - 32
	f3 = int64(uint64(jJ) >> 32)
P:
	le = base.B2i32(uint32(k) < uint32(cn))
	if uint32(k) < uint32(cn) {
		ld = cn
		dn = co
		es = bv
		jI = f3
		goto cd
	}
	lf = base.B2i32(bv == 0)
	if bv == 0 {
		cP = lf
		cQ = cn
		cR = le
		bR = bb
		cS = co
		cT = aO
		cU = bv
		cV = k
		cW = aP
		cX = T
		bS = d
		cY = aQ
		cZ = Q
		c0 = F
		c1 = aR
		c2 = R
		goto j
	}
	*(*uint32)(unsafe.Add(a, uint32(co))) = uint32(f3)
	cP = lf
	cQ = cn
	cR = le
	bR = bb
	cS = co
	cT = aO
	cU = bv
	cV = k
	cW = aP
	cX = T
	bS = d
	cY = aQ
	cZ = Q
	c0 = F
	c1 = aR
	c2 = R
	goto j
cb:
	gX = bb + 12
	goto cc
aM:
	gZ = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[81])))
	li = 1
	q9 = base.I32_div_u_s(T+gZ-li, gZ)
	lj = q9 << (uint(li) % 32)
	cq = lj
	cr = base.B2i32(69 < uint32(lj))
	do = gZ
	goto aN
aO:
	lk = ra
	goto aP
aQ:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(Q == 2) != 0 {
		goto ce
	}
	ha = cq
	hb = Y
	hc = cr
	hd = et
	he = cp
	hf = aO
	hg = do
	hh = k
	hi = aP
	hj = T
	lD = c
	lE = c
	lF = c
	hk = d
	lG = c
	hl = aQ
	hm = Q
	lH = c
	lI = c
	hn = F
	lJ = c
	ho = aR
	hp = R
	lK = c
	lL = c
	lM = c
	lN = c
	lO = c
	lP = c
cf:
	rO = m.G1
	if rO == 0 {
		cP = ha
		cQ = hb
		cR = hc
		bR = hd
		cS = he
		cT = hf
		cU = hg
		cV = hh
		cW = hi
		cX = hj
		bS = hk
		cY = hl
		cZ = hm
		c0 = hn
		c1 = ho
		c2 = hp
		goto j
	}
	ez = ha
	eA = hb
	hq = hc
	hr = hd
	eB = he
	hs = hf
	eC = hg
	eD = hh
	ht = hi
	eE = hj
	lQ = lD
	lR = lE
	lS = lF
	hu = hk
	lT = lG
	hv = hl
	hw = hm
	lU = lH
	lV = lI
	eF = hn
	lW = lJ
	hx = ho
	hy = hp
	lX = lK
	lY = lL
	lZ = lM
	l6 = lN
	l7 = lO
	l8 = lP
	goto aR
ce:
	rc = m.G1
	if rc == 2 {
		goto cg
	}
	dp = cq
	g0 = cp
	g1 = F
	g2 = c
	ll = c
	eu = k
	ev = Y
ch:
	ro = m.G1
	if ro == 2 {
		goto ci
	}
	lm = 0
cj:
	rv = m.G1
	if rv == 0 {
		goto ck
	}
	g3 = ll
cl:
	rx = m.G1
	ln = 0
	if base.B2i32(rx == ln)|base.B2i32(lm == ln) != 0 {
		goto cm
	}
	dq = g2
cn:
	rA = m.G1
	if rA == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	rN = m.G1
	if rN == 1 {
		bU = cq
		bV = Y
		bW = cr
		bX = et
		bY = cp
		bZ = aO
		b0 = do
		b1 = k
		b2 = aP
		b3 = T
		b4 = d
		b5 = aQ
		b6 = F
		b7 = aR
		b8 = R
		b9 = 2
		goto f
	}
	ha = cq
	hb = Y
	hc = cr
	hd = lC
	he = cp
	hf = aO
	hg = do
	hh = k
	hi = aP
	hj = T
	lD = c
	lE = c
	lF = c
	hk = d
	lG = c
	hl = aQ
	hm = Q
	lH = c
	lI = c
	hn = F
	lJ = c
	ho = aR
	hp = R
	lK = c
	lL = c
	lM = c
	lN = c
	lO = c
	lP = c
	goto cf
cg:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 28
	rg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = *(*int32)(unsafe.Add(a, uint32(bw)))
	ri = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	rm = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	rn = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	dp = rk
	g0 = rl
	g1 = rh
	g2 = rn
	ll = rm
	eu = ri
	ev = rj
	goto ch
cp:
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = 0
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 4
	rJ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(by))) = g1
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = g0
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = g3
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = g2
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 28
	lC = 0
	goto Q
ci:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 4
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	lm = ru
	goto cj
ck:
	rw = *(*int32)(unsafe.Add(a, _consts[80]))
	g3 = rw
	goto cl
cm:
	m.StepsLeft = b - 1
	ry = Fn3251(m, g3, dp, g1)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		goto cp
	}
	dq = ry
	goto cn
co:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	if rB&64 != 0 {
		goto cq
	}
	rC = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	ew = rC
cr:
	if dp == 0 {
		goto R
	}
	lo = dp << 2
	if lo == 0 {
		goto R
	}
	base.MemoryFill(m, ew, int32(0), lo)
R:
	if uint32(eu) < uint32(ev) {
		goto cs
	}
ct:
	lC = dq
	goto Q
cq:
	ew = dq + 12
	goto cr
cs:
	dW = base.I64_extend_i32_s(g0)
	dr = 1
	g4 = eu
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	oT = int64(*(*int8)(unsafe.Add(a, uint32(rD)+uint32(_consts[79]))))
	if 0 <= oT {
		goto cv
	}
	lA = dr
cw:
	lB = g4 + 1
	if ev != lB {
		dr = lA
		g4 = lB
		goto cu
	}
	goto ct
cv:
	lp = 0
	cs = dr
	g5 = dr
	aS = lp
	g6 = lp
	f4 = oT
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cs) <= uint32(aS) {
		g8 = aS
		f6 = f4
		goto S
	}
	if (cs-aS)&3 != 0 {
		goto cy
	}
	ey = aS
	jK = f4
cz:
	if uint32(g6+(dr-1)-aS) < 3 {
		g8 = ey
		f6 = jK
		goto S
	}
	bx = ew + ey<<2
	lv = ey
	oX = jK
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yx = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	oY = dW*yx + oX
	*(*uint32)(unsafe.Add(a, uint32(bx))) = uint32(oY)
	lw = 4
	lx = bx + lw
	yy = int64(*(*uint32)(unsafe.Add(a, uint32(lx))))
	f5 = 32
	oZ = dW*yy + int64(uint64(oY)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(lx))) = uint32(oZ)
	ly = bx + 8
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(ly))))
	o0 = dW*yz + int64(uint64(oZ)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(ly))) = uint32(o0)
	lz = bx + 12
	yA = int64(*(*uint32)(unsafe.Add(a, uint32(lz))))
	o1 = dW*yA + int64(uint64(o0)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(lz))) = uint32(o1)
	o2 = int64(uint64(o1) >> (uint(f5) % 64))
	g7 = lv + lw
	if uint32(g7) < uint32(cs) {
		bx = bx + 16
		lv = g7
		oX = o2
		goto cA
	}
	g8 = g7
	f6 = o2
S:
	g9 = 1
	if f6 != 0 {
		cs = cs + g9
		g5 = g5 + g9
		aS = g8
		g6 = g6 + g9
		f4 = f6
		goto cx
	}
	lA = cs
	goto cw
cy:
	ex = ew + aS<<2
	lq = (g5 - aS) & 3
	lr = aS
	oU = f4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yw = int64(*(*uint32)(unsafe.Add(a, uint32(ex))))
	oV = dW*yw + oU
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(oV)
	ls = 1
	lt = lr + ls
	oW = int64(uint64(oV) >> 32)
	lu = lq - ls
	if lu != 0 {
		ex = ex + 4
		lq = lu
		lr = lt
		oU = oW
		goto cB
	}
	ey = lt
	jK = oW
	goto cz
aS:
	ct = 0
	rQ = m.G1
	if rQ == 2 {
		goto cC
	}
	ae = eA
	l9 = ct
	af = eE
	eG = ct
	ma = ct
	ag = eD
	eH = ct
	l = ez
	eI = ct
	cu = lQ
	bz = lR
	mb = lS
	Z = eC
	mc = ct
	bA = lU
	bB = lV
	bC = lW
	ds = eB
	bD = lX
	bE = lY
	bF = lZ
	bG = l6
	bH = l7
	bI = l8
	hz = eF
cD:
	sk = m.G1
	if sk == 2 {
		goto cE
	}
	aa = lT
cF:
	sr = m.G1
	if sr == 0 {
		goto cG
	}
	bJ = l9
	hA = ma
	cv = mb
	cw = mc
cH:
	st = m.G1
	if st == 0 {
		goto cI
	}
	eK = eG
	eL = hA
cJ:
	sv = m.G1
	mf = 0
	if base.B2i32(sv == mf)|base.B2i32(aa == mf) != 0 {
		goto cK
	}
	mr = eL
cL:
	ms = eK
	bM = mr
cM:
	tg = m.G1
	if tg == 0 {
		goto cN
	}
	hM = ms
	dw = eH
	bc = eI
	bd = cv
cO:
	ti = m.G1
	if ti == 0 {
		goto cP
	}
	eT = hM
cQ:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(aa == 1) != 0 {
		goto cR
	}
	p = bJ
cS:
	tn = m.G1
	if tn == 0 {
		goto cT
	}
	hP = eT
	hQ = dw
	hR = cu
cU:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(aa == 2) != 0 {
		goto cV
	}
cW:
	tQ = m.G1
	if tQ != 0 {
		goto cX
	}
	mF = p
cY:
	eX = p
	hV = hP
	dz = mF
	dA = hR
T:
	tR = m.G1
	if tR == 0 {
		goto cZ
	}
	hY = eX
	hZ = hV
	h0 = bM
	h1 = dz
	h2 = bc
	h3 = dA
	e2 = bd
c0:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(aa == 3) != 0 {
		goto c1
	}
c2:
	uq = m.G1
	if uq == 0 {
		goto c3
	}
	e4 = ae
	e5 = hY
	e6 = af
	h7 = hZ
	cz = h0
	e7 = h1
	e8 = h2
	e9 = h3
	fa = e2
U:
	ur = m.G1
	if ur != 0 {
		goto c4
	}
	fb = base.B2i32(3 <= uint32(l))
c5:
	us = m.G1
	if us == 0 {
		goto c6
	}
	mS = e4
	mT = fb
	mU = e8
	mV = bB
	bf = bH
c7:
	ia = mS
	ib = e5
	ic = e6
	id = h7
	ie = cz
	ig = mT
	ih = e7
	ii = mU
	ij = e9
	ik = bz
	il = fa
	im = Z
	in = bA
	io = mV
	ip = bC
	iq = bD
	ir = bE
	is = bF
	it = bG
	iu = bI
	h9 = ia
	mW = ib
	mX = ic
	mY = id
	U = ie
	mZ = ig
	V = ih
	s = ii
	m0 = ij
	m1 = ik
	m2 = il
	m3 = im
	m4 = in
	cA = io
	m5 = ip
	m6 = iq
	m7 = ir
	m8 = is
	m9 = it
	na = iu
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = m.G1
	if ut == 0 {
		goto c9
	}
	nb = h9
	nc = mW
	n = mX
	S = mY
	nd = mZ
	ah = m2
	ne = m3
	ai = m6
	aj = m7
	ak = m8
	aT = na
da:
	r = nb
	P = nc
	aU = nd
	iw = m0
	nf = m1
	cB = ne
	ix = m4
	iy = m5
	dD = m9
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uu = m.G1
	if uu != 0 {
		goto dc
	}
	fc = base.B2i32(uint32(r) < uint32(n))
dd:
	uv = m.G1
	if uv == 0 {
		goto de
	}
	H = iw
	fd = fc
	dE = ix
	dF = iy
df:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(aa == 4) != 0 {
		goto dg
	}
dh:
	vc = m.G1
	if vc == 0 {
		goto di
	}
	iR = H
	nJ = fd
	iS = dE
	iT = dF
dj:
	vi = m.G1
	if vi != 0 {
		goto dk
	}
	fm = base.B2i32(uint32(r) < uint32(s))
dl:
	vj = m.G1
	if vj == 0 {
		goto dm
	}
	I = iR
	fn = fm
	dH = iS
	dI = iT
	dJ = dD
dn:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(aa == 5) != 0 {
		goto do
	}
dp:
	v0 = m.G1
	if v0 == 0 {
		goto dq
	}
	fw = I
	jc = fn
	fx = dH
	fy = dI
	fz = dJ
dr:
	v6 = m.G1
	if v6 == 0 {
		goto ds
	}
	of = fw
	og = jc
dt:
	bi = of
	fA = og
	bj = fx
	bk = fy
	bl = fz
q:
	v8 = m.G1
	if v8 == 0 {
		goto du
	}
	jd = r
	dL = P
	je = aU
	dM = fA
	dN = cB
dv:
	v9 = m.G1
	if v9 != 0 {
		goto dw
	}
	cM = cA + 1
dx:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(aa == 6) != 0 {
		goto dy
	}
	fC = V
dz:
	wd = m.G1
	if wd == 0 {
		goto dA
	}
	fD = jd
	jf = dL
	jg = je
	jh = fC
	ji = bi
	jj = dM
	jk = dN
	jl = bj
	jm = cM
	jn = bk
	jo = bl
dB:
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(aa == 7) != 0 {
		goto dC
	}
dD:
	wJ = m.G1
	if wJ == 0 {
		goto dE
	}
	js = fD
	fF = jf
	fG = n
	cN = S
	fH = U
	jt = jg
	fI = jh
	fJ = s
	fK = ji
	fL = jj
	fM = ah
	fN = jk
	fO = jl
	fP = jm
	fQ = jn
	fR = ai
	fS = aj
	fT = ak
	fU = jo
	fV = bf
	fW = aT
V:
	wK = m.G1
	if wK == 0 {
		goto dF
	}
	bm = js
	fY = jt
	jy = l
dG:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(aa == 8) != 0 {
		goto dH
	}
	cO = fG
dI:
	wQ = m.G1
	if wQ == 0 {
		goto dJ
	}
	ox = fF
dK:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(aa == 9) != 0 {
		goto dL
	}
dM:
	xr = m.G1
	if xr == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	xB = m.G1
	if xB == 1 {
		bU = ez
		bV = eA
		bW = hq
		bX = hr
		bY = eB
		bZ = hs
		b0 = eC
		b1 = eD
		b2 = ht
		b3 = eE
		b4 = hu
		b5 = hv
		b6 = eF
		b7 = hx
		b8 = hy
		b9 = 3
		goto f
	}
	oF = oE
	goto aT
cC:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 100
	rU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(rU)))
	rV = *(*int32)(unsafe.Add(a, uint32(i)))
	rW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	r0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	r1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	r2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	r3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	r4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	r5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	r6 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	r7 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	r8 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	sa = *(*int32)(unsafe.Add(a, uint32(i)+68))
	sb = *(*int32)(unsafe.Add(a, uint32(i)+72))
	sc = *(*int32)(unsafe.Add(a, uint32(i)+76))
	sd = *(*int32)(unsafe.Add(a, uint32(i)+80))
	se = *(*int32)(unsafe.Add(a, uint32(i)+84))
	sf = *(*int32)(unsafe.Add(a, uint32(i)+88))
	sg = *(*int32)(unsafe.Add(a, uint32(i)+92))
	sh = *(*int32)(unsafe.Add(a, uint32(i)+96))
	si = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = sj
	l9 = r0
	af = rW
	eG = r2
	ma = r1
	ag = si
	eH = r3
	l = rX
	eI = r7
	cu = r4
	bz = r5
	mb = r6
	Z = rY
	mc = r9
	bA = r8
	bB = sa
	bC = sb
	ds = rZ
	bD = sc
	bE = sd
	bF = se
	bG = sf
	bH = sg
	bI = sh
	hz = rV
	goto cD
d:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = aJ
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hz
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ds
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aI
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 100
	oE = 0
	goto W
cE:
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn - 4
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	aa = sq
	goto cF
cG:
	ss = m.G0
	eJ = ss - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = 0
	md = l << 1
	bJ = eJ
	hA = base.B2i32(255 < uint32(md))
	cv = md
	cw = eJ
	goto cH
cI:
	if hA == 0 {
		goto dO
	}
	su = base.B2i32(1073741824 <= uint32(cv))
	if 1073741824 <= uint32(cv) {
		hY = bJ
		hZ = eG
		h0 = su
		h1 = eH
		h2 = eI
		h3 = cu
		e2 = cv
		goto c0
	}
	eK = l << 3
	eL = cw + 12
	goto cJ
dO:
	me = bJ - (l<<3+15)&-16
	m.G0 = me
	ms = eG
	bM = me
	goto cM
cK:
	dt = 0
	sw = m.G1
	if sw == 2 {
		goto dP
	}
	hB = eL
	du = eK
	hC = 1
	mg = dt
	mh = dt
	eM = dt
	eN = dt
dQ:
	sI = m.G1
	if sI == 2 {
		goto dR
	}
	eO = dt
dS:
	sP = m.G1
	if sP == 0 {
		goto dT
	}
	eP = mg
	eQ = mh
dU:
	sR = m.G1
	if sR == 0 {
		goto dV
	}
	eR = hB
dW:
	sT = m.G1
	mj = 0
	if base.B2i32(sT == mj)|base.B2i32(eO == mj) != 0 {
		goto dX
	}
dY:
	sV = m.G1
	if sV == 0 {
		goto dZ
	}
	dv = eR
d0:
	sW = m.G1
	if sW == 0 {
		goto d1
	}
	eS = eP
d2:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(eO == 1) != 0 {
		goto d3
	}
	cx = eS
d4:
	s0 = m.G1
	if s0 == 0 {
		goto d5
	}
	hD = eM
	hE = eN
d6:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(eO == 2) != 0 {
		goto d7
	}
	hF = dv
d8:
	s5 = m.G1
	if s5 == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	tf = m.G1
	if tf == 1 {
		an = ae
		ao = bJ
		ap = af
		aq = eK
		ar = eL
		as = ag
		at = eH
		au = l
		av = eI
		aw = cu
		ax = bz
		ay = cv
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 0
		goto d
	}
	mr = mq
	goto cL
dP:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 28
	sA = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = *(*int32)(unsafe.Add(a, uint32(bK)))
	sC = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	sF = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	sG = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	sH = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hB = sB
	du = sH
	hC = sC
	mg = sD
	mh = sE
	eM = sF
	eN = sG
	goto dQ
r:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = hK
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = hG
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = hH
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = hI
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = hJ
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 28
	mq = 0
	goto X
dR:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eO = sO
	goto dS
dT:
	sQ = m.G0
	mi = sQ - 16
	m.G0 = mi
	eP = base.B2i32(0 <= du)
	eQ = mi
	goto dU
dV:
	if eP != 0 {
		dv = hB
		goto d0
	}
	sS = *(*int32)(unsafe.Add(a, _consts[78]))
	eR = sS
	goto dW
dX:
	mk = 0
	m.StepsLeft = b - 1
	Fn3992(m, eR, 16965469, mk)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		hG = eR
		hH = eP
		hI = eM
		hJ = eN
		hK = mk
		goto r
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	ml = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = ml
	eS = ml
	goto d2
d3:
	mm = 0
	m.StepsLeft = b - 1
	sY = Fn4458(m, eS, mm, 32794, 1610612736, mm, 16)
	a = m.M
	b = m.StepsLeft
	mn = 1
	sZ = m.G1
	if sZ == mn {
		hG = dv
		hH = eS
		hI = eM
		hJ = eN
		hK = mn
		goto r
	}
	cx = sY
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	mo = cx + 12
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(mo))) = uint8(s1)
	mp = cx + 4
	*(*int64)(unsafe.Add(a, uint32(mp))) = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = cx
	hD = mo
	hE = mp
	goto d6
d7:
	m.StepsLeft = b - 1
	s3 = Fn4591(m, du)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		hG = dv
		hH = cx
		hI = hD
		hJ = hE
		hK = 2
		goto r
	}
	hF = s3
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(cx+8))) = du
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hC)
	m.G0 = eQ + 16
	mq = hF
	goto X
cN:
	mt = ds - 2
	hL = mt * 132
	th = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[82])))
	hM = hL
	dw = th
	bc = hL + 18698832
	bd = mt
	goto cO
cP:
	if dw != 0 {
		eX = bJ
		hV = hM
		dz = dw
		dA = cu
		goto T
	}
	tj = *(*int32)(unsafe.Add(a, _consts[80]))
	eT = tj
	goto cQ
cR:
	hN = 1
	m.StepsLeft = b - 1
	tl = Fn3251(m, eT, 2, hN)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == hN {
		an = ae
		ao = bJ
		ap = af
		aq = eT
		ar = bM
		as = ag
		at = dw
		au = l
		av = bc
		aw = cu
		ax = bz
		ay = bd
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = hN
		goto d
	}
	p = tl
	goto cS
cT:
	hO = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[81])))
	yB = *(*int64)(unsafe.Add(a, uint32(bd<<3)+uint32(_consts[83])))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if to&64 != 0 {
		goto ea
	}
	tp = *(*int32)(unsafe.Add(a, uint32(p+16)))
	mu = tp
eb:
	*(*int64)(unsafe.Add(a, uint32(mu))) = yB
	if p == 0 {
		goto Y
	}
	if p&3 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(bd*132)+uint32(_consts[84]))) = hO
	dx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dx != 0 {
		goto ec
	}
	eU = p
ed:
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	if dx != 0 {
		eX = p
		hV = eU
		dz = dx
		dA = hO
		goto T
	}
	hP = eU
	hQ = dx
	hR = hO
	goto cU
ea:
	mu = p + 12
	goto eb
ec:
	eU = dx
	goto ed
cV:
	tr = m.G1
	if tr == 2 {
		goto ee
	}
	mv = 0
ef:
	ty = m.G1
	if ty == 0 {
		goto eg
	}
eh:
	tH = m.G1
	mD = 0
	if base.B2i32(tH == mD)|base.B2i32(mv == mD) != 0 {
		goto ei
	}
ej:
	tJ = m.G1
	if tJ == 0 {
		goto ek
	}
Z:
	tP = m.G1
	if tP == 1 {
		an = ae
		ao = p
		ap = af
		aq = hP
		ar = bM
		as = ag
		at = hQ
		au = l
		av = bc
		aw = hR
		ax = bz
		ay = bd
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 2
		goto d
	}
	goto cW
el:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = mE
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	goto Z
ee:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	mv = tx
	goto ef
eg:
	tz = m.G0
	cy = tz - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = p
	if p == 0 {
		goto s
	}
	if p&3 != 0 {
		goto s
	}
	mw = *(*int32)(unsafe.Add(a, uint32(p)))
	if mw&30 != 2 {
		goto aa
	}
	if mw&4096 != 0 {
		goto s
	}
	tA = *(*int32)(unsafe.Add(a, uint32(p)))
	dy = tA
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = dy | 4096
	if mx == dy {
		goto aa
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if dy == eV {
		goto en
	}
	my = eV
eo:
	*(*int32)(unsafe.Add(a, uint32(p))) = my
	if dy != eV {
		dy = eV
		goto em
	}
aa:
	mz = *(*int32)(unsafe.Add(a, _consts[85]))
	if mz == 0 {
		goto ep
	}
	be = mz
eq:
	eW = *(*int32)(unsafe.Add(a, uint32(be+132)))
	tD = *(*int32)(unsafe.Add(a, uint32(be+136)))
	if eW != tD {
		goto er
	}
	mB = be + 128
	tF = *(*int32)(unsafe.Add(a, uint32(mB)))
	if eW != 0 {
		goto es
	}
	hS = 64
et:
	m.StepsLeft = b - 1
	hT = Fn9850(m, tF, hS<<2)
	a = m.M
	b = m.StepsLeft
	if hT == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(be+136))) = hS
	*(*int32)(unsafe.Add(a, uint32(mB))) = hT
	tG = *(*int32)(unsafe.Add(a, uint32(be+132)))
	hU = tG
	mC = hT
eu:
	*(*int32)(unsafe.Add(a, uint32(be+132))) = hU + 1
	*(*int32)(unsafe.Add(a, uint32(mC+hU<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = cy + 8
s:
	m.G0 = cy + 16
	goto Z
en:
	my = mx
	goto eo
ep:
	mA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = mA
	tB = *(*int32)(unsafe.Add(a, uint32(mA+28)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB+12)))
	be = tC
	goto eq
er:
	tE = *(*int32)(unsafe.Add(a, uint32(be+128)))
	hU = eW
	mC = tE
	goto eu
es:
	hS = eW << 1
	goto et
ei:
	mE = 0
	m.StepsLeft = b - 1
	Fn4012(m, 16778800, mE)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		goto el
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	mF = hQ
	goto cY
cZ:
	tS = base.B2i32(uint32(ae) <= uint32(ag))
	if uint32(ae) <= uint32(ag) {
		e4 = ae
		e5 = eX
		e6 = af
		h7 = tS
		cz = bM
		e7 = dz
		e8 = bc
		e9 = dA
		fa = bd
		goto U
	}
	if uint32(af) < uint32(Z) {
		goto ev
	}
	mG = Z
ew:
	mH = ae
	hW = mG
	hX = af
	dB = 0
	jL = 0
	f7 = 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = mH - 1
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	o3 = int64(*(*int8)(unsafe.Add(a, uint32(tT)+uint32(_consts[79]))))
	if o3 < 0 {
		eZ = hW
		e0 = hX
		e1 = dB
		jM = jL
		jN = f7
		goto ab
	}
	mI = 1
	eY = hX - mI
	o4 = f7*o3 + jL
	mJ = hW - mI
	if mJ != 0 {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(bM+dB<<2))) = o4
	if uint32(eY) < uint32(Z) {
		goto ez
	}
	mK = Z
eA:
	eZ = mK
	e0 = eY
	e1 = dB + 2
	jM = 0
	jN = 1
ab:
	tU = base.B2i32(uint32(ag) < uint32(dC))
	if uint32(ag) < uint32(dC) {
		mH = dC
		hW = eZ
		hX = e0
		dB = e1
		jL = jM
		f7 = jN
		goto ex
	}
	e4 = dC
	e5 = eZ
	e6 = e0
	h7 = tU
	cz = bM
	e7 = dz
	e8 = bc
	e9 = dA
	fa = e1
	goto U
ev:
	mG = af
	goto ew
ey:
	eZ = mJ
	e0 = eY
	e1 = dB
	jM = o4
	jN = f7 * base.I64_extend_i32_s(ds)
	goto ab
ez:
	mK = eY
	goto eA
c1:
	mL = 0
	tW = m.G1
	if tW == 2 {
		goto eB
	}
	h4 = e2
	mN = mL
eC:
	t3 = m.G1
	if t3 == 2 {
		goto eD
	}
	mO = mL
eE:
	ua = m.G1
	if ua == 0 {
		goto eF
	}
	h5 = h4
	h6 = mN
eG:
	ud = m.G1
	mP = 0
	if base.B2i32(ud == mP)|base.B2i32(mO == mP) != 0 {
		goto eH
	}
eI:
	uf = m.G1
	if uf == 0 {
		goto eJ
	}
eK:
	up = m.G1
	if up == 1 {
		an = ae
		ao = hY
		ap = af
		aq = hZ
		ar = h0
		as = ag
		at = h1
		au = l
		av = h2
		aw = h3
		ax = bz
		ay = e2
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 3
		goto d
	}
	goto c2
eB:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 8
	t0 = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(mM)))
	t2 = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	h4 = t1
	mN = t2
	goto eC
eL:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = 0
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 4
	ul = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = h5
	*(*int32)(unsafe.Add(a, uint32(mQ)+4)) = h6
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo + 8
	goto eK
eD:
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 - 4
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	mO = t9
	goto eE
eF:
	ub = m.G0
	e3 = ub - 16
	m.G0 = e3
	*(*int32)(unsafe.Add(a, uint32(e3))) = h4
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = 4
	uc = *(*int32)(unsafe.Add(a, _consts[78]))
	h5 = uc
	h6 = e3
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn3992(m, h5, 16958657, h6)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		goto eL
	}
	goto eI
eJ:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	fb = ag
	goto c5
c6:
	if fb != 0 {
		mR = 2
		h8 = l << (uint(mR) % 32)
		mS = cz + h8
		mT = h8
		mU = mR
		mV = 0
		bf = h8
		goto c7
	}
	js = e4
	fF = e5
	fG = e6
	cN = cz
	fH = cz
	jt = fb
	fI = e7
	fJ = e8
	fK = e9
	fL = bz
	fM = fa
	fN = Z
	fO = bA
	fP = bB
	fQ = bC
	fR = bD
	fS = bE
	fT = bF
	fU = bG
	fV = bH
	fW = bI
	goto V
c9:
	iv = 0
	nb = l
	nc = iv
	n = s << 1
	S = h9
	nd = bf
	ah = s << 3
	ne = iv
	ai = V + 12
	aj = U + s<<2
	ak = V + 16
	aT = iv - s
	goto da
dc:
	fc = nf
	goto dd
de:
	if fc != 0 {
		iR = iw
		nJ = fc
		iS = ix
		iT = iy
		goto dj
	}
	ng = *(*int32)(unsafe.Add(a, uint32(V)))
	if ng&16384 == 0 {
		goto eM
	}
	nh = int32(uint32(ng)>>15) & 511
	ni = ai
eN:
	H = P + S
	fd = ni
	dE = nh
	dF = P + aj
	goto df
eM:
	uw = *(*int32)(unsafe.Add(a, uint32(V+12)))
	ux = *(*int32)(unsafe.Add(a, uint32(ak)))
	nh = uw
	ni = ux
	goto eN
dg:
	nj = 0
	uz = m.G1
	if uz == 2 {
		goto eO
	}
	cD = H
	cE = n
	bN = fd
	aV = dE
	cF = dF
	bg = s
eP:
	uK = m.G1
	if uK == 2 {
		goto eQ
	}
	fe = nj
eR:
	uR = m.G1
	if uR != 0 {
		goto eS
	}
	nk = base.B2i32(uint32(bg) < uint32(aV))
eT:
	uS = m.G1
	if uS == 0 {
		goto eU
	}
eV:
	uT = m.G1
	nl = 0
	if base.B2i32(uT == nl)|base.B2i32(fe == nl) != 0 {
		goto eW
	}
eX:
	uV = m.G1
	if uV == 0 {
		goto h
	}
eY:
	uW = m.G1
	if base.B2i32(uW == 0)&base.B2i32(69 < uint32(bg)) != 0 {
		goto ac
	}
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(fe == 1) != 0 {
		goto eZ
	}
e0:
	uZ = m.G1
	if uZ == 0 {
		goto h
	}
ac:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(fe == 2) != 0 {
		goto e1
	}
h:
	vb = m.G1
	if vb == 1 {
		an = r
		ao = P
		ap = n
		aq = S
		ar = U
		as = aU
		at = V
		au = l
		av = s
		aw = H
		ax = fd
		ay = ah
		az = cB
		aA = dE
		aB = cA
		aC = dF
		aD = ai
		aE = aj
		aF = ak
		aG = dD
		aH = bf
		aI = aT
		aJ = 4
		goto d
	}
	goto dh
eO:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 24
	uD = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(uD)))
	uE = *(*int32)(unsafe.Add(a, uint32(cC)))
	uF = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	uI = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	uJ = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	cD = uE
	cE = uF
	bN = uG
	aV = uH
	cF = uI
	bg = uJ
	goto eP
t:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = iz
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = bg
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 24
	goto h
eQ:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	fe = uQ
	goto eR
eS:
	nk = nj
	goto eT
eU:
	if nk != 0 {
		goto eY
	}
	if 69 < uint32(aV) {
		goto ac
	}
	if bN != cF {
		goto e2
	}
	if aV == bg {
		m.StepsLeft = b - 1
		Fn3252(m, cD, cE, bN, aV)
		a = m.M
		b = m.StepsLeft
		goto h
	}
e2:
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn3342(m, cD, cE, bN, aV, cF, bg)
	a = m.M
	b = m.StepsLeft
	uU = m.G1
	if uU == 1 {
		iz = 0
		goto t
	}
	goto eX
eZ:
	m.StepsLeft = b - 1
	Fn3342(m, cD, cE, cF, bg, bN, aV)
	a = m.M
	b = m.StepsLeft
	nm = 1
	uY = m.G1
	if uY == nm {
		iz = nm
		goto t
	}
	goto e0
e1:
	nn = 0
	m.StepsLeft = b - 1
	Fn3253(m, cD, cE, bN, aV, cF, bg, nn, nn)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		iz = 2
		goto t
	}
	goto h
di:
	no = P + U
	iA = 0
	if uint32(n) <= uint32(s) {
		goto e3
	}
	al = n
	iB = no
	aW = s
	bO = H
e4:
	jO = base.I64_extend_i32_u(iA)
	if aW == 0 {
		f8 = jO
		goto ad
	}
	if aW != 1 {
		goto e5
	}
	nq = iA
	o9 = jO
e6:
	iF = nq << 2
	yG = int64(*(*uint32)(unsafe.Add(a, uint32(iF+bO))))
	yH = int64(*(*uint32)(unsafe.Add(a, uint32(iB+iF))))
	pa = yG + (o9 + yH)
	*(*uint32)(unsafe.Add(a, uint32(H+iF))) = uint32(pa)
	f8 = int64(uint64(pa) >> 32)
ad:
	if uint32(aW) < uint32(al) {
		goto e7
	}
	dG = aW
	jQ = f8
e8:
	if uint32(dG) < uint32(n) {
		goto e9
	}
	pe = jQ
fa:
	fl = base.B2i32(pe != 0)
u:
	nI = fl
fb:
	bi = H
	fA = nI
	bj = dE
	bk = dF
	bl = dD
	goto q
e3:
	al = s
	iB = H
	aW = n
	bO = no
	goto e4
e5:
	ff = iB
	fg = H
	fh = bO
	np = iA
	o5 = jO
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yC = int64(*(*uint32)(unsafe.Add(a, uint32(fh))))
	yD = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	o6 = yC + (o5 + yD)
	*(*uint32)(unsafe.Add(a, uint32(fg))) = uint32(o6)
	iC = 4
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(fh+iC))))
	yF = int64(*(*uint32)(unsafe.Add(a, uint32(ff+iC))))
	o7 = 32
	o8 = yE + (yF + int64(uint64(o6)>>(uint(o7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fg+iC))) = uint32(o8)
	jP = int64(uint64(o8) >> (uint(o7) % 64))
	iD = 8
	iE = np + 2
	if aW&-2 != iE {
		ff = ff + iD
		fg = fg + iD
		fh = fh + iD
		np = iE
		o5 = jP
		goto fc
	}
	if aW&1 == 0 {
		f8 = jP
		goto ad
	}
	nq = iE
	o9 = jP
	goto e6
v:
	iJ = 0
	if base.B2i32(H == bO)&base.B2i32(n == al) != 0 {
		fl = iJ
		goto u
	}
	if uint32(aX) < uint32(al) {
		goto fd
	}
	fk = aX
fe:
	if uint32(n) <= uint32(fk) {
		fl = iJ
		goto u
	}
	nG = (n - fk) << 2
	if nG == 0 {
		fl = iJ
		goto u
	}
	nH = 0
	base.MemoryFill(m, H+fk<<2, nH, nG)
	nI = nH
	goto fb
e7:
	nr = aW << 2
	iG = bO + nr
	iH = H + nr
	iI = aW
	pb = f8
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pb == 0 {
		aX = iI
		goto v
	}
	yI = int64(*(*uint32)(unsafe.Add(a, uint32(iG))))
	pc = yI + 1
	*(*uint32)(unsafe.Add(a, uint32(iH))) = uint32(pc)
	ns = 4
	pd = int64(uint64(pc) >> 32)
	nt = iI + 1
	if al != nt {
		iG = iG + ns
		iH = iH + ns
		iI = nt
		pb = pd
		goto ff
	}
	dG = al
	jQ = pd
	goto e8
e9:
	if jQ == 0 {
		aX = dG
		goto v
	}
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(H+dG<<2))) = nu
	nv = dG + nu
	if nv != n {
		aX = nv
		goto v
	}
	pe = 0
	goto fa
fd:
	iK = (al - aX) & 3
	if iK != 0 {
		goto fg
	}
	iN = aX
fh:
	if uint32(aX-al) <= 4294967292 {
		goto fi
	}
fj:
	fk = al
	goto fe
fg:
	nw = aX << 2
	nx = iK
	iL = bO + nw
	iM = H + nw
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = vd
	ny = 4
	nz = nx - 1
	if nz != 0 {
		nx = nz
		iL = iL + ny
		iM = iM + ny
		goto fk
	}
	iN = iK + aX
	goto fh
fi:
	nA = iN << 2
	iO = H
	nB = al - iN
	iP = bO
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = iO + nA
	fj = nA + iP
	ve = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ve
	iQ = 4
	vf = *(*int32)(unsafe.Add(a, uint32(fj+iQ)))
	*(*int32)(unsafe.Add(a, uint32(fi+iQ))) = vf
	nC = 8
	vg = *(*int32)(unsafe.Add(a, uint32(fj+nC)))
	*(*int32)(unsafe.Add(a, uint32(fi+nC))) = vg
	nD = 12
	vh = *(*int32)(unsafe.Add(a, uint32(fj+nD)))
	*(*int32)(unsafe.Add(a, uint32(fi+nD))) = vh
	nE = 16
	nF = nB - iQ
	if nF != 0 {
		iO = iO + nE
		nB = nF
		iP = iP + nE
		goto fl
	}
	goto fj
dk:
	fm = nJ
	goto dl
dm:
	if fm != 0 {
		fw = iR
		jc = fm
		fx = iS
		fy = iT
		fz = dD
		goto dr
	}
	nK = *(*int32)(unsafe.Add(a, uint32(V)))
	if nK&16384 == 0 {
		goto fm
	}
	nL = int32(uint32(nK)>>15) & 511
	nM = ai
fn:
	I = P + S
	fn = nM
	dH = nL
	dI = P + aj
	dJ = r + aT
	goto dn
fm:
	vk = *(*int32)(unsafe.Add(a, uint32(V+12)))
	vl = *(*int32)(unsafe.Add(a, uint32(ak)))
	nL = vk
	nM = vl
	goto fn
do:
	nN = 0
	vn = m.G1
	if vn == 2 {
		goto fo
	}
	cI = I
	cJ = r
	bP = fn
	aY = dH
	cK = dI
	bh = dJ
fp:
	vy = m.G1
	if vy == 2 {
		goto fq
	}
	fo = nN
fr:
	vF = m.G1
	if vF != 0 {
		goto fs
	}
	nO = base.B2i32(uint32(bh) < uint32(aY))
ft:
	vG = m.G1
	if vG == 0 {
		goto fu
	}
fv:
	vH = m.G1
	nP = 0
	if base.B2i32(vH == nP)|base.B2i32(fo == nP) != 0 {
		goto fw
	}
fx:
	vJ = m.G1
	if vJ == 0 {
		goto i
	}
fy:
	vK = m.G1
	if base.B2i32(vK == 0)&base.B2i32(69 < uint32(bh)) != 0 {
		goto ae
	}
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(fo == 1) != 0 {
		goto fz
	}
fA:
	vN = m.G1
	if vN == 0 {
		goto i
	}
ae:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(fo == 2) != 0 {
		goto fB
	}
i:
	vZ = m.G1
	if vZ == 1 {
		an = r
		ao = P
		ap = n
		aq = S
		ar = U
		as = aU
		at = V
		au = l
		av = s
		aw = I
		ax = fn
		ay = ah
		az = cB
		aA = dH
		aB = cA
		aC = dI
		aD = ai
		aE = aj
		aF = ak
		aG = dJ
		aH = bf
		aI = aT
		aJ = 5
		goto d
	}
	goto dp
fo:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 24
	vr = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = *(*int32)(unsafe.Add(a, uint32(cH)))
	vt = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	vv = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	vw = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	vx = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	cI = vs
	cJ = vt
	bP = vu
	aY = vv
	cK = vw
	bh = vx
	goto fp
w:
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = iU
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 4
	vV = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = bh
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 24
	goto i
fq:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 4
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	fo = vE
	goto fr
fs:
	nO = nN
	goto ft
fu:
	if nO != 0 {
		goto fy
	}
	if 69 < uint32(aY) {
		goto ae
	}
	if bP != cK {
		goto fC
	}
	if aY == bh {
		m.StepsLeft = b - 1
		Fn3252(m, cI, cJ, bP, aY)
		a = m.M
		b = m.StepsLeft
		goto i
	}
fC:
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn3342(m, cI, cJ, bP, aY, cK, bh)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		iU = 0
		goto w
	}
	goto fx
fz:
	m.StepsLeft = b - 1
	Fn3342(m, cI, cJ, cK, bh, bP, aY)
	a = m.M
	b = m.StepsLeft
	nQ = 1
	vM = m.G1
	if vM == nQ {
		iU = nQ
		goto w
	}
	goto fA
fB:
	nR = 0
	m.StepsLeft = b - 1
	Fn3253(m, cI, cJ, bP, aY, cK, bh, nR, nR)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		iU = 2
		goto w
	}
	goto i
dq:
	nS = P + U
	iV = 0
	if uint32(r) <= uint32(s) {
		goto fD
	}
	am = r
	iW = nS
	aZ = s
	bQ = I
fE:
	jR = base.I64_extend_i32_u(iV)
	if aZ == 0 {
		f9 = jR
		goto af
	}
	if aZ != 1 {
		goto fF
	}
	nU = iV
	pj = jR
fG:
	i0 = nU << 2
	yN = int64(*(*uint32)(unsafe.Add(a, uint32(i0+bQ))))
	yO = int64(*(*uint32)(unsafe.Add(a, uint32(iW+i0))))
	pk = yN + (pj + yO)
	*(*uint32)(unsafe.Add(a, uint32(I+i0))) = uint32(pk)
	f9 = int64(uint64(pk) >> 32)
af:
	if uint32(aZ) < uint32(am) {
		goto fH
	}
	dK = aZ
	jT = f9
fI:
	if uint32(dK) < uint32(r) {
		goto fJ
	}
	po = jT
fK:
	fv = base.B2i32(po != 0)
x:
	oc = fv
fL:
	bi = I
	fA = oc
	bj = dH
	bk = dI
	bl = dJ
	goto q
fD:
	am = s
	iW = I
	aZ = r
	bQ = nS
	goto fE
fF:
	fp = iW
	fq = I
	fr = bQ
	nT = iV
	pf = jR
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = int64(*(*uint32)(unsafe.Add(a, uint32(fr))))
	yK = int64(*(*uint32)(unsafe.Add(a, uint32(fp))))
	pg = yJ + (pf + yK)
	*(*uint32)(unsafe.Add(a, uint32(fq))) = uint32(pg)
	iX = 4
	yL = int64(*(*uint32)(unsafe.Add(a, uint32(fr+iX))))
	yM = int64(*(*uint32)(unsafe.Add(a, uint32(fp+iX))))
	ph = 32
	pi = yL + (yM + int64(uint64(pg)>>(uint(ph)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fq+iX))) = uint32(pi)
	jS = int64(uint64(pi) >> (uint(ph) % 64))
	iY = 8
	iZ = nT + 2
	if aZ&-2 != iZ {
		fp = fp + iY
		fq = fq + iY
		fr = fr + iY
		nT = iZ
		pf = jS
		goto fM
	}
	if aZ&1 == 0 {
		f9 = jS
		goto af
	}
	nU = iZ
	pj = jS
	goto fG
y:
	i4 = 0
	if base.B2i32(I == bQ)&base.B2i32(r == am) != 0 {
		fv = i4
		goto x
	}
	if uint32(a0) < uint32(am) {
		goto fN
	}
	fu = a0
fO:
	if uint32(r) <= uint32(fu) {
		fv = i4
		goto x
	}
	oa = (r - fu) << 2
	if oa == 0 {
		fv = i4
		goto x
	}
	ob = 0
	base.MemoryFill(m, I+fu<<2, ob, oa)
	oc = ob
	goto fL
fH:
	nV = aZ << 2
	i1 = bQ + nV
	i2 = I + nV
	i3 = aZ
	pl = f9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pl == 0 {
		a0 = i3
		goto y
	}
	yP = int64(*(*uint32)(unsafe.Add(a, uint32(i1))))
	pm = yP + 1
	*(*uint32)(unsafe.Add(a, uint32(i2))) = uint32(pm)
	nW = 4
	pn = int64(uint64(pm) >> 32)
	nX = i3 + 1
	if am != nX {
		i1 = i1 + nW
		i2 = i2 + nW
		i3 = nX
		pl = pn
		goto fP
	}
	dK = am
	jT = pn
	goto fI
fJ:
	if jT == 0 {
		a0 = dK
		goto y
	}
	nY = 1
	*(*int32)(unsafe.Add(a, uint32(I+dK<<2))) = nY
	nZ = dK + nY
	if nZ != r {
		a0 = nZ
		goto y
	}
	po = 0
	goto fK
fN:
	i5 = (am - a0) & 3
	if i5 != 0 {
		goto fQ
	}
	i8 = a0
fR:
	if uint32(a0-am) <= 4294967292 {
		goto fS
	}
fT:
	fu = am
	goto fO
fQ:
	n0 = a0 << 2
	n1 = i5
	i6 = bQ + n0
	i7 = I + n0
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = v1
	n2 = 4
	n3 = n1 - 1
	if n3 != 0 {
		n1 = n3
		i6 = i6 + n2
		i7 = i7 + n2
		goto fU
	}
	i8 = i5 + a0
	goto fR
fS:
	n4 = i8 << 2
	i9 = I
	n5 = am - i8
	ja = bQ
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = i9 + n4
	ft = n4 + ja
	v2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = v2
	jb = 4
	v3 = *(*int32)(unsafe.Add(a, uint32(ft+jb)))
	*(*int32)(unsafe.Add(a, uint32(fs+jb))) = v3
	n6 = 8
	v4 = *(*int32)(unsafe.Add(a, uint32(ft+n6)))
	*(*int32)(unsafe.Add(a, uint32(fs+n6))) = v4
	n7 = 12
	v5 = *(*int32)(unsafe.Add(a, uint32(ft+n7)))
	*(*int32)(unsafe.Add(a, uint32(fs+n7))) = v5
	n8 = 16
	n9 = n5 - jb
	if n9 != 0 {
		i9 = i9 + n8
		n5 = n9
		ja = ja + n8
		goto fV
	}
	goto fT
ds:
	if 1073741824 <= uint32(r) {
		fD = r
		jf = P
		jg = aU
		jh = V
		ji = fw
		jj = jc
		jk = cB
		jl = fx
		jm = cA
		jn = fy
		jo = fz
		goto dB
	}
	v7 = base.B2i32(aU == 0)
	if aU == 0 {
		bi = fw
		fA = v7
		bj = fx
		bk = fy
		bl = fz
		goto q
	}
	od = P + S
	oe = P + U
	base.MemoryCopy(m, od, oe, aU)
	of = oe
	og = od
	goto dt
du:
	oh = aU - ah
	oi = P + ah
	oj = r - n
	fB = n + cB
	ok = base.B2i32(uint32(fB) < uint32(l))
	if uint32(fB) < uint32(l) {
		r = oj
		P = oi
		aU = oh
		iw = bi
		nf = ok
		cB = fB
		ix = bj
		iy = bk
		dD = bl
		goto db
	}
	jd = oj
	dL = oi
	je = oh
	dM = ok
	dN = fB
	goto dv
dw:
	cM = cA
	goto dx
dy:
	m.StepsLeft = b - 1
	wb = Fn3283(m, ds, cM, 0)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		an = jd
		ao = dL
		ap = n
		aq = S
		ar = U
		as = je
		at = V
		au = l
		av = s
		aw = bi
		ax = dM
		ay = ah
		az = dN
		aA = bj
		aB = cM
		aC = bk
		aD = ai
		aE = aj
		aF = ak
		aG = bl
		aH = bf
		aI = aT
		aJ = 6
		goto d
	}
	fC = wb
	goto dz
dA:
	ol = base.B2i32(uint32(l) <= uint32(n))
	if uint32(l) <= uint32(n) {
		js = U
		fF = dL
		fG = n
		cN = S
		fH = S
		jt = ol
		fI = fC
		fJ = n
		fK = bi
		fL = dM
		fM = ah
		fN = dN
		fO = bj
		fP = cM
		fQ = bk
		fR = ai
		fS = aj
		fT = ak
		fU = bl
		fV = bf
		fW = aT
		goto V
	}
	ia = U
	ib = dL
	ic = n
	id = S
	ie = S
	ig = ol
	ih = fC
	ii = n
	ij = bi
	ik = dM
	il = ah
	im = dN
	in = bj
	io = cM
	ip = bk
	iq = ai
	ir = aj
	is = ak
	it = bl
	iu = aT
	h9 = ia
	mW = ib
	mX = ic
	mY = id
	U = ie
	mZ = ig
	V = ih
	s = ii
	m0 = ij
	m1 = ik
	m2 = il
	m3 = im
	m4 = in
	cA = io
	m5 = ip
	m6 = iq
	m7 = ir
	m8 = is
	m9 = it
	na = iu
	goto c8
dC:
	om = 0
	wf = m.G1
	if wf == 2 {
		goto fW
	}
	jp = 4
	oo = om
fX:
	wm = m.G1
	if wm == 2 {
		goto fY
	}
	op = om
fZ:
	wt = m.G1
	if wt == 0 {
		goto f0
	}
	jq = jp
	jr = oo
f1:
	ww = m.G1
	oq = 0
	if base.B2i32(ww == oq)|base.B2i32(op == oq) != 0 {
		goto f2
	}
f3:
	wy = m.G1
	if wy == 0 {
		goto f4
	}
f5:
	wI = m.G1
	if wI == 1 {
		an = fD
		ao = jf
		ap = n
		aq = S
		ar = U
		as = jg
		at = jh
		au = l
		av = s
		aw = ji
		ax = jj
		ay = ah
		az = jk
		aA = jl
		aB = jm
		aC = jn
		aD = ai
		aE = aj
		aF = ak
		aG = jo
		aH = bf
		aI = aT
		aJ = 7
		goto d
	}
	goto dD
fW:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 8
	wj = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(on)))
	wl = *(*int32)(unsafe.Add(a, uint32(on)+4))
	jp = wk
	oo = wl
	goto fX
f6:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = 0
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(or))) = jq
	*(*int32)(unsafe.Add(a, uint32(or)+4)) = jr
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 8
	goto f5
fY:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	op = ws
	goto fZ
f0:
	wu = m.G0
	fE = wu - 16
	m.G0 = fE
	*(*int32)(unsafe.Add(a, uint32(fE))) = jp
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = fD
	wv = *(*int32)(unsafe.Add(a, _consts[78]))
	jq = wv
	jr = fE
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn3992(m, jq, 16958657, jr)
	a = m.M
	b = m.StepsLeft
	wx = m.G1
	if wx == 1 {
		goto f6
	}
	goto f3
f4:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	wL = *(*int32)(unsafe.Add(a, _consts[80]))
	os = 0
	if l == os {
		jw = l
		jx = os
		goto ag
	}
	ju = cN + l<<2 - 4
	fX = l
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wM = *(*int32)(unsafe.Add(a, uint32(ju)))
	if wM != 0 {
		jw = fX
		jx = fX
		goto ag
	}
	jv = fX - 1
	if jv != 0 {
		ju = ju - 4
		fX = jv
		goto f7
	}
	jw = jv
	jx = 0
ag:
	bm = jx
	fY = wL
	jy = jw
	goto dG
dH:
	m.StepsLeft = b - 1
	wO = Fn3251(m, fY, bm, hz)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		an = bm
		ao = fF
		ap = fG
		aq = cN
		ar = fH
		as = fY
		at = fI
		au = jy
		av = fJ
		aw = fK
		ax = fL
		ay = fM
		az = fN
		aA = fO
		aB = fP
		aC = fQ
		aD = fR
		aE = fS
		aF = fT
		aG = fU
		aH = fV
		aI = fW
		aJ = 8
		goto d
	}
	cO = wO
	goto dI
dJ:
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	if wR&64 != 0 {
		goto f8
	}
	wS = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	jz = wS
f9:
	if uint32(bm) < 1073741824 {
		goto ga
	}
	ox = jz
	goto dK
f8:
	jz = cO + 12
	goto f9
ga:
	if bm == 0 {
		goto ah
	}
	ot = bm << 2
	if ot == 0 {
		goto ah
	}
	base.MemoryCopy(m, jz, cN, ot)
ah:
	wT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if wT != 0 {
		goto gb
	}
gc:
	m.G0 = cw + 16
	oE = cO
	goto W
gb:
	jA = cw + 12
	wU = *(*int32)(unsafe.Add(a, uint32(jA)))
	if wU == 0 {
		goto ai
	}
	ou = *(*int32)(unsafe.Add(a, uint32(jA)))
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(jA))) = ov
	if ou == ov {
		goto ai
	}
	ow = ou + 4
	wV = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int64)(unsafe.Add(a, uint32(ow))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, wV)
	a = m.M
	b = m.StepsLeft
ai:
	goto gc
dL:
	oy = 0
	wX = m.G1
	if wX == 2 {
		goto gd
	}
	jB = 4
	oA = oy
ge:
	w4 = m.G1
	if w4 == 2 {
		goto gf
	}
	oB = oy
gg:
	xb = m.G1
	if xb == 0 {
		goto gh
	}
	jC = jB
	jD = oA
gi:
	xe = m.G1
	oC = 0
	if base.B2i32(xe == oC)|base.B2i32(oB == oC) != 0 {
		goto gj
	}
gk:
	xg = m.G1
	if xg == 0 {
		goto gl
	}
gm:
	xq = m.G1
	if xq == 1 {
		an = bm
		ao = ox
		ap = cO
		aq = cN
		ar = fH
		as = fY
		at = fI
		au = jy
		av = fJ
		aw = fK
		ax = fL
		ay = fM
		az = fN
		aA = fO
		aB = fP
		aC = fQ
		aD = fR
		aE = fS
		aF = fT
		aG = fU
		aH = fV
		aI = fW
		aJ = 9
		goto d
	}
	goto dM
gd:
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 - 8
	w1 = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(w1)))
	w2 = *(*int32)(unsafe.Add(a, uint32(oz)))
	w3 = *(*int32)(unsafe.Add(a, uint32(oz)+4))
	jB = w2
	oA = w3
	goto ge
gn:
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = 0
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 4
	xm = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = jC
	*(*int32)(unsafe.Add(a, uint32(oD)+4)) = jD
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 8
	goto gm
gf:
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 - 4
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	oB = xa
	goto gg
gh:
	xc = m.G0
	fZ = xc - 16
	m.G0 = fZ
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jB
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = bm
	xd = *(*int32)(unsafe.Add(a, _consts[78]))
	jC = xd
	jD = fZ
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn3992(m, jC, 16958657, jD)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		goto gn
	}
	goto gk
gl:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	xD = Fn3266(m, bR)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		bU = cP
		bV = cQ
		bW = cR
		bX = bR
		bY = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = bS
		b5 = cY
		b6 = c0
		b7 = c1
		b8 = c2
		b9 = 4
		goto f
	}
	jE = xD
	goto aV
aW:
	oG = base.B2i32(1073741823 < uint32(a1))
	if oG != 0 {
		jF = oG
		goto aX
	}
	if c7 != 0 {
		oI = 1
		bn = oI - a1<<(uint(oI)%32)
		bo = a2
		goto e
	}
	oH = 1
	bn = a1<<(uint(oH)%32) | oH
	bo = a2
	goto e
aY:
	oJ = 0
	xI = m.G1
	if xI == 2 {
		goto gp
	}
	f1 = a1
	oL = oJ
gq:
	xP = m.G1
	if xP == 2 {
		goto gr
	}
	oM = oJ
gs:
	xW = m.G1
	if xW == 0 {
		goto gt
	}
	f2 = oL
gu:
	xY = m.G1
	oN = 0
	if base.B2i32(xY == oN)|base.B2i32(oM == oN) != 0 {
		goto gv
	}
	c9 = f2
gw:
	x1 = m.G1
	if x1 == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	yc = m.G1
	if yc == 1 {
		bU = a1
		bV = jF
		bW = c3
		bX = c4
		bY = dO
		bZ = dP
		b0 = dQ
		b1 = c5
		b2 = c6
		b3 = dR
		b4 = a2
		b5 = c7
		b6 = dT
		b7 = c8
		b8 = dU
		b9 = 5
		goto f
	}
	dV = oR
	goto aZ
gp:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 8
	xM = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(oK)))
	xO = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	f1 = xN
	oL = xO
	goto gq
gy:
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = 0
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 + 4
	x8 = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = f1
	*(*int32)(unsafe.Add(a, uint32(oQ)+4)) = f2
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 8
	oR = 0
	goto aj
gr:
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS - 4
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	oM = xV
	goto gs
gt:
	xX = *(*int32)(unsafe.Add(a, _consts[80]))
	f2 = xX
	goto gu
gv:
	jG = 1
	m.StepsLeft = b - 1
	xZ = Fn3251(m, f2, jG, jG)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == jG {
		goto gy
	}
	c9 = xZ
	goto gw
gx:
	oO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if oO&16384 != 0 {
		goto gz
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c9+16)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = f1
	oP = 1
gA:
	*(*int32)(unsafe.Add(a, uint32(c9+12))) = oP
	oR = c9
	goto aj
gz:
	*(*int32)(unsafe.Add(a, uint32(c9))) = oO&-16744449 | 32768
	oP = f1
	goto gA
a0:
	ye = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = c8 | ye&-8193
	goto a1
a2:
	m.StepsLeft = b - 1
	yg = Fn3266(m, dV)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		bU = a1
		bV = dV
		bW = c3
		bX = c4
		bY = dO
		bZ = dP
		b0 = dQ
		b1 = c5
		b2 = c6
		b3 = dR
		b4 = a2
		b5 = c7
		b6 = dT
		b7 = c8
		b8 = dU
		b9 = 6
		goto f
	}
	jH = yg
	goto a3
a4:
	if u == 0 {
		da = v
		db = w
		bT = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	goto a5
a6:
	if da == 0 {
		bn = db
		bo = bT
		goto e
	}
	yl = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(da))) = yl
	goto a7
a8:
	m.G0 = bo + 16
	m.StepsLeft = b
	return bn
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, nO, nP, nQ, nR, nS, N, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, K, bT, az, bU, bV int32
	var fP, fQ, hO, bW, aJ, hP, bX, bY, bZ, b0, b1, b2, b3, b4, cQ, od int32
	var oe, of, og, oh, oi, oj, e, ok, ol, hQ, om, cR, F, on, fR, hR int32
	var fS, oo, hS, fT, op, oq, or, os, ot, hT, ou, ov, hU, hV, ow, ox int32
	var oy, oz, oA, oB, oC, hW, oD, oE, hX, oF, cS, cT, oG, oH, hY, cU int32
	var oI, hZ, oJ, oK, h0, fU, oL, oM, oN, oO, oP, oQ, oR, h1, oS, oT int32
	var oU, h2, oV, af, oW, oX, oY, oZ, h3, aK, cV, o0, cW, o1, o2, cX int32
	var b5, b6, o3, o4, h4, o5, cY, o6, h5, o7, h6, h7, aL, cZ, c0, c1 int32
	var o8, h8, h9, ia, ib, fV, c2, c3, b7, o9, ic, pa, b8, fW, d, pb int32
	var id, pc, pd, pe, c4, pf, pg, fX, ph, c5, ie, ig, ih, ii, ij, h int32
	var ik, f, G, c, il, c6, fY, aM, aN, aO, I, aP, P, aQ, aR, pi int32
	var pj, pk, aS, c7, pl, fZ, im, in, f0, aT, pm, f1, pn, po, pp, pq int32
	var pr, io, ps, pt, ip, iq, pu, pv, pw, px, py, pz, pA, ir, pB, pC int32
	var is, pD, c8, c9, pE, pF, it, da, pG, iu, pH, pI, iv, f2, pJ, pK int32
	var pL, pM, pN, pO, pP, iw, pQ, pR, pS, ix, pT, ag, pU, pV, iy, pW int32
	var pX, iz, aU, db, pY, dc, pZ, p0, b9, dd, ca, p1, p2, p3, de, p4 int32
	var iA, p5, iB, iC, aV, df, dg, dh, iD, p6, iE, cb, cc, di, cd, p7 int32
	var dj, p8, iF, iG, U, iH, J, iI, dk, iJ, f3, at, ab, W, p9, f4 int32
	var qa, iK, iL, ce, X, cf, aW, qb, iM, f5, dl, qc, f6, iN, iO, f7 int32
	var aX, qd, f8, qe, qf, qg, qh, qi, iP, qj, qk, iQ, iR, ql, qm, qn int32
	var qo, qp, qq, qr, iS, qs, qt, iT, qu, dm, dn, qv, qw, iU, do, qx int32
	var iV, qy, qz, iW, f9, qA, qB, qC, qD, qE, qF, qG, iX, qH, qI, qJ int32
	var iY, qK, ah, qL, qM, qN, qO, iZ, aY, dp, qP, dq, qQ, qR, dr, cg int32
	var ch, qS, qT, qU, ds, qV, i0, qW, i1, i2, aZ, dt, du, dv, qX, i3 int32
	var i4, i5, i6, ga, gb, dw, dx, qY, qZ, q0, a0, aA, dy, q1, gc, i7 int32
	var i8, gd, a1, q2, ge, q3, q4, q5, q6, q7, i9, q8, q9, ja, jb, ra int32
	var rb, rc, rd, re, rf, rg, jc, rh, ri, jd, rj, dz, dA, rk, rl, je int32
	var dB, rm, jf, rn, ro, jg, gf, rp, rq, rr, rs, rt, ru, rv, jh, rw int32
	var rx, ry, ji, rz, ai, rA, rB, jj, rC, rD, jk, a2, dC, rE, dD, rF int32
	var rG, dE, ci, cj, rH, rI, rJ, dF, rK, jl, rL, jm, jn, a3, dG, dH int32
	var dI, jo, rM, jp, ck, a4, a5, a6, rN, rO, jq, rP, gg, jr, js, jt int32
	var ju, jv, jw, rQ, jx, dJ, cl, dK, a7, a8, a9, rR, dL, rS, gh, gi int32
	var jy, jz, gj, ba, rT, gk, rU, rV, rW, rX, rY, jA, rZ, r0, jB, jC int32
	var r1, r2, r3, r4, r5, r6, r7, jD, r8, r9, jE, sa, dM, dN, sb, sc int32
	var jF, dO, sd, jG, se, sf, jH, gl, sg, sh, si, sj, sk, sl, sm, jI int32
	var sn, so, sp, jJ, sq, aj, sr, ss, jK, st, jL, bb, dP, su, dQ, sv int32
	var sw, dR, cm, cn, sx, sy, sz, dS, sA, jM, sB, jN, jO, bc, dT, dU int32
	var dV, jP, sC, jQ, dW, dX, dY, dZ, d0, sD, gm, jR, d1, bd, co, aB int32
	var aC, A, B, C, D, sE, sF, gn, sG, gp, jS, jT, gq, be, sH, gr int32
	var sI, sJ, sK, sL, sM, jU, sN, sO, jV, jW, sP, sQ, sR, sS, sT, sU int32
	var sV, jX, sW, sX, jY, sY, d2, d3, sZ, s0, jZ, d4, s1, j0, s2, s3 int32
	var j1, gs, s4, s5, s6, s7, s8, s9, ta, j2, tb, tc, td, j3, te, ak int32
	var tf, tg, th, ti, j4, bf, d5, tj, d6, tk, tl, cp, d7, cq, tm, tn int32
	var to, d8, tp, j5, tq, j6, j7, bg, d9, ea, eb, tr, j8, j9, ka, kb int32
	var ec, gt, bh, ed, ts, tt, tu, tv, T, ee, tw, gu, gv, kc, kd, gw int32
	var bi, tx, gx, ty, tz, tA, tB, tC, ke, tD, tE, kf, kg, tF, tG, tH int32
	var tI, tJ, tK, tL, kh, tM, tN, ki, tO, ef, eg, tP, tQ, kj, eh, tR int32
	var kk, tS, tT, kl, gy, tU, tV, tW, tX, tY, tZ, t0, km, t1, t2, t3 int32
	var kn, t4, al, t5, t6, t7, t8, ko, bj, ei, t9, ej, ua, ub, ek, cr int32
	var cs, uc, ud, ue, el, uf, kp, ug, kq, kr, bk, em, en, eo, uh, ks int32
	var kt, ku, kv, gz, ac, H, ep, ui, kw, ad, eq, uj, kx, uk, ky, kz int32
	var ct, ul, kA, um, kB, kC, un, kD, gA, gB, er, gC, uo, up, uq, kE int32
	var Y, E, ur, us, ut, es, uu, uv, uw, g, ux, kF, gD, uy, kG, uz int32
	var uA, uB, uC, gE, uD, gF, kH, kI, gG, bl, uE, gH, uF, uG, uH, uI int32
	var uJ, kJ, uK, uL, kK, kL, uM, uN, uO, uP, uQ, uR, uS, kM, uT, uU int32
	var kN, uV, et, eu, uW, uX, kO, ev, uY, kP, uZ, u0, kQ, gI, u1, u2 int32
	var u3, u4, u5, u6, u7, kR, u8, u9, va, kS, vb, am, vc, vd, ve, vf int32
	var kT, bm, ew, vg, ex, vh, vi, cu, ey, cv, vj, vk, vl, ez, vm, kU int32
	var vn, kV, kW, bn, eA, eB, eC, vo, kX, kY, kZ, k0, aD, bo, au, eD int32
	var vp, vq, cw, vr, k1, vs, k2, vt, k3, vu, vv, vw, vx, vy, vz, vA int32
	var eE, vB, vC, vD, vE, vF, vG, vH, vI, k4, k5, vJ, vK, k6, vL, vM int32
	var vN, vO, vP, vQ, k7, vR, vS, vT, vU, vV, k8, vW, k9, aE, vX, vY int32
	var gJ, vZ, gK, la, lb, gL, bp, v0, gM, v1, v2, v3, v4, v5, lc, v6 int32
	var v7, ld, le, v8, v9, wa, wb, wc, wd, we, lf, wf, wg, lg, wh, eF int32
	var eG, wi, wj, lh, eH, wk, li, wl, wm, lj, gN, wn, wo, wp, wq, wr int32
	var ws, wt, lk, wu, wv, ww, ll, wx, an, wy, wz, wA, wB, lm, bq, eI int32
	var wC, eJ, wD, wE, cx, eK, cy, wF, wG, wH, eL, wI, ln, wJ, lo, lp int32
	var br, eM, eN, eO, wK, lq, lr, ls, lt, cz, cA, cB, eP, wL, wM, eQ int32
	var wN, lu, gO, wO, wP, wQ, wR, wS, cC, wT, wU, wV, wW, wX, Z, gP int32
	var cD, lv, lw, wY, wZ, w0, w1, w2, w3, w4, gQ, w5, lx, ly, lz, w6 int32
	var lA, gR, eR, w7, lB, w8, w9, gS, xa, lC, xb, xc, lD, lE, lF, lG int32
	var xd, xe, xf, xg, xh, xi, cE, xj, xk, xl, gT, xm, gU, xn, gV, bs int32
	var gW, ao, L, xo, lH, bt, xp, gX, lI, xq, bu, xr, lJ, xs, lK, lL int32
	var lM, lN, lO, xt, ae, eS, aa, xu, xv, gY, xw, xx, xy, xz, xA, lP int32
	var xB, xC, lQ, lR, xD, xE, xF, xG, xH, xI, xJ, lS, xK, xL, lT, xM int32
	var eT, eU, xN, xO, lU, eV, xP, lV, xQ, xR, lW, gZ, xS, xT, xU, xV int32
	var xW, xX, xY, lX, xZ, x0, x1, lY, x2, av, x3, x4, lZ, g0, g1, g2 int32
	var x5, x6, x7, l6, ap, eW, x8, eX, x9, g3, g4, ya, yb, bv, yc, eY int32
	var yd, ye, eZ, yf, yg, g5, yh, yi, yj, yk, yl, l7, ym, yn, l8, l9 int32
	var yo, yp, yq, yr, ys, yt, yu, ma, yv, yw, mb, yx, e0, e1, yy, yz int32
	var mc, e2, yA, md, yB, yC, me, g6, yD, yE, yF, yG, yH, yI, yJ, mf int32
	var yK, yL, yM, mg, yN, aw, yO, yP, mh, g7, g8, g9, yQ, yR, yS, mi int32
	var ha, e3, yT, hb, yU, mj, mk, ml, mm, e4, yV, yW, e5, yX, yY, hc int32
	var yZ, y0, y1, y2, y3, mn, y4, y5, mo, mp, y6, y7, y8, y9, za, zb int32
	var zc, mq, zd, ze, mr, zf, e6, e7, zg, zh, ms, e8, zi, mt, zj, zk int32
	var mu, hd, zl, zm, zn, zo, zp, zq, zr, mv, zs, zt, zu, mw, zv, ax int32
	var zw, zx, mx, he, hf, hg, zy, zz, zA, my, hh, e9, zB, hi, zC, mz int32
	var hj, hk, zD, zE, zF, mA, aF, V, aG, S, Q, zG, zH, mB, zI, mC int32
	var cF, hl, zJ, zK, zL, zM, mD, fa, bw, zN, hm, hn, zO, mE, zP, zQ int32
	var zR, zS, zT, mF, zU, zV, fb, mG, zW, zX, zY, zZ, z0, z1, z2, ho int32
	var z3, z4, cG, z5, mH, z6, mI, z7, z8, hp, z9, hq, Aa, Ab, mJ, Ac int32
	var mK, Ad, mL, mM, Ae, Af, Ag, Ah, Ai, Aj, mN, Ak, Al, Am, mO, An int32
	var bx, Ao, Ap, fc, Aq, hr, hs, mP, mQ, ht, by, Ar, hu, As, At, Au int32
	var Av, Aw, mR, Ax, Ay, mS, mT, Az, AA, AB, AC, AD, AE, AF, mU, AG int32
	var AH, mV, AI, fd, fe, AJ, AK, mW, ff, AL, mX, AM, AN, mY, hv, AO int32
	var AP, AQ, AR, AS, AT, AU, mZ, AV, AW, AX, m0, AY, aq, AZ, A0, A1 int32
	var A2, m1, bz, fg, A3, fh, A4, A5, fi, cH, cI, A6, A7, A8, fj, A9 int32
	var m2, Ba, m3, m4, bA, fk, fl, fm, Bb, m5, m6, m7, m8, hw, fn, fo int32
	var cJ, Bc, Bd, fp, Be, Bf, hx, cK, fq, bB, ay, Bg, Bh, hy, Bi, hz int32
	var m9, na, hA, bC, Bj, hB, Bk, Bl, Bm, Bn, Bo, nb, Bp, Bq, nc, nd int32
	var Br, Bs, Bt, Bu, Bv, Bw, Bx, ne, By, Bz, nf, BA, fr, fs, BB, BC int32
	var ng, ft, BD, nh, BE, BF, ni, hC, BG, BH, BI, BJ, BK, BL, BM, nj int32
	var BN, BO, BP, nk, BQ, ar, BR, BS, BT, BU, nl, bD, fu, BV, fv, BW int32
	var BX, cL, fw, cM, BY, BZ, B0, fx, B1, nm, B2, nn, no, bE, fy, fz int32
	var fA, B3, np, nq, nr, ns, bF, hD, bG, fB, B4, bH, B5, nt, nu, fC int32
	var hE, B6, B7, bI, fD, bJ, cN, aH, bK, bL, bM, bN, aI, bO, bP, B8 int32
	var B9, hF, Ca, hG, nv, nw, hH, bQ, Cb, hI, Cc, Cd, Ce, Cf, Cg, nx int32
	var Ch, Ci, ny, nz, Cj, Ck, Cl, Cm, Cn, Co, Cp, nA, Cq, Cr, nB, Cs int32
	var fE, fF, Ct, Cu, nC, fG, Cv, nD, Cw, Cx, nE, hJ, Cy, Cz, CA, CB int32
	var CC, CD, CE, nF, CF, CG, CH, nG, CI, as, CJ, CK, CL, CM, nH, bR int32
	var fH, CN, fI, CO, CP, cO, fJ, cP, CQ, CR, CS, fK, CT, nI, CU, nJ int32
	var nK, bS, fL, fM, fN, nL, CV, nM, hK, hL, hM, fO, CW, nN, hN, CX int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, CY, CZ, C0, C1, C2, C3, O, C4, C5, C6 int32
	var C7 int64
	_ = tt
	R = 0
	nO = m.G1
	if nO == 2 {
		goto aL
	}
	K = l0
	bT = l1
	az = l2
	bU = l3
	bV = l4
	fP = l5
	fQ = R
	hO = R
	bW = R
	aJ = R
	hP = R
	bX = R
	bY = R
	bZ = R
	b0 = R
	b1 = R
	b2 = R
	b3 = R
	b4 = R
	cQ = R
aM:
	od = m.G1
	if od == 2 {
		goto aN
	}
	e = R
aO:
	ok = m.G1
	if ok == 0 {
		goto aP
	}
	cR = hO
	F = hP
aQ:
	on = m.G1
	if on == 0 {
		goto aR
	}
	fS = cR
aS:
	oo = m.G1
	hS = 0
	if base.B2i32(oo == hS)|base.B2i32(e == hS) != 0 {
		goto aT
	}
	af = fS
aU:
	oW = m.G1
	if oW == 0 {
		goto aV
	}
	aK = fQ
	cV = b0
aW:
	o0 = m.G1
	if o0 == 0 {
		goto aX
	}
	cX = af
	b5 = aJ
	b6 = cV
aY:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(e == 1) != 0 {
		goto aZ
	}
	cY = cX
a0:
	o6 = m.G1
	if o6 == 0 {
		goto a1
	}
	h6 = aK
	h7 = cY
a2:
	aL = h6
	cZ = h7
	c0 = b5
	c1 = b6
d:
	o8 = m.G1
	if o8 != 0 {
		goto a3
	}
	h8 = K + 16
	if aL != 0 {
		goto a4
	}
	h9 = h8
a5:
	ia = h8
	ib = h9
a6:
	fV = ia
	c2 = c0
	c3 = c1
	b7 = ib
x:
	o9 = m.G1
	if o9 == 0 {
		goto a7
	}
	b8 = bV
	fW = fV
	d = cQ
a8:
	pb = m.G1
	if b8 != 0 {
		goto a9
	}
	id = 1
ba:
	if id == 0 {
		fX = b8
		goto y
	}
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(e == 2) != 0 {
		goto bb
	}
	c4 = b8
bc:
	pf = m.G1
	if pf == 0 {
		goto bd
	}
	fX = c4
y:
	ph = m.G1
	if ph == 0 {
		goto be
	}
	ih = fX
	ii = fW
	ij = bY
	h = c3
	ik = b1
	f = b3
bf:
	G = bT
	c = az
	il = ih
	c6 = b7
	fY = ii
	aM = bW
	aN = c2
	aO = bX
	I = ij
	aP = bZ
	P = ik
	aQ = b2
	aR = b4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = m.G1
	if pi == 0 {
		goto bh
	}
	aS = il
	c7 = fY
bi:
	pl = m.G1
	if pl == 0 {
		goto bj
	}
	f0 = c6
	aT = c7
bk:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(e == 3) != 0 {
		goto bl
	}
	ag = f0
bm:
	pU = m.G1
	if pU == 0 {
		goto bn
	}
	aU = aS
	db = aM
bo:
	pY = m.G1
	if pY == 0 {
		goto bp
	}
	b9 = ag
	dd = aT
	ca = db
bq:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(e == 4) != 0 {
		goto br
	}
	de = dd
bs:
	p4 = m.G1
	if p4 == 0 {
		goto bt
	}
	iB = aU
	iC = de
bu:
	aV = iB
	df = b9
	dg = iC
	dh = ca
e:
	if aV != 0 {
		goto bv
	}
	iD = h
bw:
	p6 = m.G1
	if p6 != 0 {
		goto bx
	}
	iE = iD
by:
	cb = iE
	cc = df
	di = dg
	cd = dh
f:
	p7 = m.G1
	if p7 == 0 {
		goto bz
	}
	iF = cb
	iG = di
	U = cd
	iH = aR
bA:
	J = iF
	iI = cc
	dk = iG
	iJ = aN
	f3 = aO
	at = aP
	ab = aQ
	W = iH
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = m.G1
	if p9 == 0 {
		goto bC
	}
	ce = iI
	X = dk
	cf = iJ
	aW = f3
bD:
	qb = m.G1
	if qb == 0 {
		goto bE
	}
	f5 = ce
	dl = cf
bF:
	qc = m.G1
	if qc == 0 {
		goto bG
	}
	f7 = f5
	aX = aW
bH:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(e == 5) != 0 {
		goto bI
	}
	ah = dl
bJ:
	qL = m.G1
	if qL == 0 {
		goto bK
	}
	aY = f7
	dp = at
bL:
	qP = m.G1
	if qP == 0 {
		goto bM
	}
	dr = ah
	cg = aX
	ch = dp
bN:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(e == 6) != 0 {
		goto bO
	}
	ds = dr
bP:
	qV = m.G1
	if qV == 0 {
		goto bQ
	}
	i1 = aY
	i2 = ds
bR:
	aZ = i1
	dt = i2
	du = cg
	dv = ch
g:
	qX = m.G1
	if qX != 0 {
		goto bS
	}
	i3 = J + 16
	if aZ != 0 {
		goto bT
	}
	i4 = i3
bU:
	i5 = i3
	i6 = i4
bV:
	ga = i5
	gb = du
	dw = dv
	dx = i6
z:
	qY = m.G1
	if qY == 0 {
		goto bW
	}
	a0 = dx
	aA = ga
	dy = gb
bX:
	q1 = m.G1
	if q1 == 0 {
		goto bY
	}
	gd = dy
	a1 = dw
bZ:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(e == 7) != 0 {
		goto b0
	}
	ai = gd
b1:
	rA = m.G1
	if rA == 0 {
		goto b2
	}
	a2 = a0
	dC = ab
b3:
	rE = m.G1
	if rE == 0 {
		goto b4
	}
	dE = ai
	ci = a1
	cj = dC
b5:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(e == 8) != 0 {
		goto b6
	}
	dF = dE
b7:
	rK = m.G1
	if rK == 0 {
		goto b8
	}
	jm = a2
	jn = dF
b9:
	a3 = jm
	dG = jn
	dH = ci
	dI = cj
h:
	if a3 != 0 {
		goto ca
	}
	jo = U
cb:
	rM = m.G1
	if rM != 0 {
		goto cc
	}
	jp = jo
cd:
	ck = jp
	a4 = dG
	a5 = dH
	a6 = dI
i:
	rN = m.G1
	if rN == 0 {
		goto ce
	}
	js = ck
	jt = aA
	ju = a4
	jv = a5
	jw = a6
cf:
	rQ = m.G1
	if rQ != 0 {
		goto cg
	}
	jx = 1
ch:
	dJ = js
	cl = jt
	dK = ju
	a7 = jv
	a8 = jw
	a9 = jx
A:
	rR = m.G1
	if rR != 0 {
		goto ci
	}
	dL = base.B2i32(dJ&65536 == 0)
cj:
	rS = m.G1
	if rS == 0 {
		goto ck
	}
	gj = dL
	ba = dK
cl:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 9) != 0 {
		goto cm
	}
	aj = cl
cn:
	sr = m.G1
	if sr == 0 {
		goto co
	}
	bb = gj
	dP = a7
cp:
	su = m.G1
	if su == 0 {
		goto cq
	}
	dR = aj
	cm = ba
	cn = dP
cr:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(e == 10) != 0 {
		goto cs
	}
	dS = dR
ct:
	sA = m.G1
	if sA == 0 {
		goto cu
	}
	jN = bb
	jO = dS
cv:
	bc = jN
	dT = jO
	dU = cm
	dV = cn
j:
	if bc != 0 {
		goto cw
	}
	jP = J + 16
cx:
	sC = m.G1
	if sC != 0 {
		goto cy
	}
	jQ = jP
cz:
	dW = bc
	dX = dT
	dY = dU
	dZ = dV
	d0 = jQ
B:
	sD = m.G1
	if sD == 0 {
		goto cA
	}
	jR = d0
cB:
	d1 = jR
	bd = dW
	co = X
	aB = U
	aC = dX
	A = dY
	B = dZ
	C = a8
	D = a9
k:
	sE = m.G1
	if sE == 0 {
		goto cC
	}
	gn = d1
cD:
	sG = m.G1
	if sG == 0 {
		goto cE
	}
	gq = gn
	be = co
cF:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(e == 11) != 0 {
		goto cG
	}
	ak = bd
cH:
	tf = m.G1
	if tf == 0 {
		goto cI
	}
	bf = gq
	d5 = aB
cJ:
	tj = m.G1
	if tj == 0 {
		goto cK
	}
	cp = ak
	d7 = be
	cq = d5
cL:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(e == 12) != 0 {
		goto cM
	}
	d8 = d7
cN:
	tp = m.G1
	if tp == 0 {
		goto cO
	}
	j6 = bf
	j7 = d8
cP:
	bg = j6
	d9 = cp
	ea = j7
	eb = cq
l:
	tr = m.G1
	if tr != 0 {
		goto cQ
	}
	j8 = G + 16
	if bg != 0 {
		goto cR
	}
	j9 = j8
cS:
	ka = j8
	kb = j9
cT:
	ec = d9
	gt = ka
	bh = eb
	ed = kb
C:
	ts = m.G1
	if ts == 0 {
		goto cU
	}
	T = ed
	ee = gt
cV:
	tw = m.G1
	if tw == 0 {
		goto cW
	}
	gw = ee
	bi = aC
cX:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(e == 13) != 0 {
		goto cY
	}
	al = gw
cZ:
	t5 = m.G1
	if t5 == 0 {
		goto c0
	}
	bj = ec
	ei = bh
c1:
	t9 = m.G1
	if t9 == 0 {
		goto c2
	}
	ek = al
	cr = ei
	cs = bi
c3:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(e == 14) != 0 {
		goto c4
	}
	el = ek
c5:
	uf = m.G1
	if uf == 0 {
		goto c6
	}
	kq = bj
	kr = el
c7:
	bk = kq
	em = kr
	en = cr
	eo = cs
m:
	uh = m.G1
	if uh != 0 {
		goto c8
	}
	ks = c + 16
	if bk != 0 {
		goto c9
	}
	kt = ks
da:
	ku = ks
	kv = kt
db:
	gz = ku
	ac = en
	H = eo
	ep = kv
D:
	ui = m.G1
	if ui == 0 {
		goto dc
	}
	ad = ep
	eq = gz
dd:
	uj = m.G1
	if uj == 0 {
		goto de
	}
	er = eq
	gC = P
df:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(e == 15) != 0 {
		goto dg
	}
dh:
	uq = m.G1
	if uq != 0 {
		goto di
	}
	kE = 1
dj:
	Y = er
	E = kE
b:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(e == 16) != 0 {
		goto dk
	}
	es = T
dl:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(e == 17) != 0 {
		goto dm
	}
	g = G
dn:
	ux = m.G1
	if ux == 0 {
		goto do
	}
	gD = es
dp:
	uy = m.G1
	kG = 0
	if f&base.B2i32(uy == kG) == kG {
		goto dq
	}
dr:
	uB = m.G1
	if uB == 0 {
		goto ds
	}
	gE = gD
dt:
	uD = m.G1
	if uD == 0 {
		goto du
	}
	gG = gE
	bl = Y
dv:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(e == 19) != 0 {
		goto dw
	}
	am = ad
dx:
	vc = m.G1
	if vc == 0 {
		goto dy
	}
	bm = gG
	ew = ac
dz:
	vg = m.G1
	if vg == 0 {
		goto dA
	}
	cu = am
	ey = bl
	cv = ew
dB:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(e == 20) != 0 {
		goto dC
	}
	ez = ey
dD:
	vm = m.G1
	if vm == 0 {
		goto dE
	}
	kV = bm
	kW = ez
dF:
	bn = kV
	eA = cu
	eB = kW
	eC = cv
n:
	vo = m.G1
	if vo != 0 {
		goto dG
	}
	kX = c + 16
	if bn != 0 {
		goto dH
	}
	kY = kX
dI:
	kZ = kX
	k0 = kY
dJ:
	aD = eA
	bo = kZ
	au = eC
	eD = k0
E:
	vp = m.G1
	if vp == 0 {
		goto dK
	}
	cw = eD
dL:
	vr = m.G1
	if cw != 0 {
		goto dM
	}
	k1 = 1
dN:
	if k1 != 0 {
		goto dO
	}
	gV = cw
	bs = aD
	gW = bo
	ao = au
	L = I
dP:
	xo = m.G1
	if xo == 0 {
		goto dQ
	}
	ae = gV
	eS = bs
	aa = gW
dR:
	xu = m.G1
	if xu|eS == 0 {
		ap = ao
		eW = ae + 16
		goto F
	}
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(e == 25) != 0 {
		goto dS
	}
	av = eS
dT:
	x3 = m.G1
	if x3 == 0 {
		goto dU
	}
	g2 = ao
dV:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(e == 26) != 0 {
		goto dW
	}
	l6 = av
dX:
	ap = g2
	eW = l6
F:
	x8 = m.G1
	if x8 == 0 {
		goto dY
	}
	eX = eW
dZ:
	x9 = m.G1
	if x9 == 0 {
		goto d0
	}
	g4 = eX
d1:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(e == 27) != 0 {
		goto d2
	}
d3:
	bv = g4
G:
	yc = m.G1
	if yc != 0 {
		goto d4
	}
	eY = base.B2i32(g == ae)
d5:
	yd = m.G1
	if yd == 0 {
		goto d6
	}
	eZ = eY
d7:
	yf = m.G1
	if yf|eZ == 0 {
		ha = bv
		e3 = g + 16
		goto H
	}
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(e == 28) != 0 {
		goto d8
	}
	aw = eZ
d9:
	yO = m.G1
	if yO == 0 {
		goto ea
	}
	g9 = bv
eb:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(e == 29) != 0 {
		goto ec
	}
	mi = aw
ed:
	ha = g9
	e3 = mi
H:
	yT = m.G1
	if yT == 0 {
		goto ee
	}
	mk = e3
	ml = ha
ef:
	mm = mk
	e4 = ml
eg:
	yV = m.G1
	if yV == 0 {
		goto eh
	}
	e5 = mm
ei:
	yX = m.G1
	if yX|e5 == 0 {
		hh = e4
		e9 = g + 16
		goto I
	}
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(e == 30) != 0 {
		goto ej
	}
	ax = e5
ek:
	zw = m.G1
	if zw == 0 {
		goto el
	}
	hg = e4
em:
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(e == 31) != 0 {
		goto en
	}
	my = ax
eo:
	hh = hg
	e9 = my
I:
	zB = m.G1
	if zB == 0 {
		goto ep
	}
	hj = e9
	hk = hh
eq:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(e == 32) != 0 {
		goto er
	}
	mA = hj
es:
	aF = mA
	V = hk
	aG = aa
	S = ap
	Q = L
c:
	zG = m.G1
	if zG == 0 {
		goto et
	}
	cF = aF
	hl = aG
eu:
	zJ = m.G1
	if zJ == 0 {
		goto ev
	}
ew:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(e == 33) != 0 {
		goto ex
	}
J:
	zM = m.G1
	if zM == 0 {
		goto ey
	}
	fa = cF
	bw = hl
ez:
	zN = m.G1
	if zN == 0 {
		goto eA
	}
	hn = fa
eB:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(e == 34) != 0 {
		goto eC
	}
	bx = hn
eD:
	Ao = m.G1
	if Ao == 0 {
		goto eE
	}
	fc = bw
eF:
	Aq = m.G1
	if Aq == 0 {
		goto eG
	}
	ht = fc
	by = H
eH:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(e == 35) != 0 {
		goto eI
	}
	aq = ht
eJ:
	AZ = m.G1
	if AZ == 0 {
		goto eK
	}
	bz = V
	fg = S
eL:
	A3 = m.G1
	if A3 == 0 {
		goto eM
	}
	fi = aq
	cH = fg
	cI = by
eN:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(e == 36) != 0 {
		goto eO
	}
	fj = fi
eP:
	A9 = m.G1
	if A9 == 0 {
		goto eQ
	}
	m3 = bz
	m4 = fj
eR:
	bA = m3
	fk = m4
	fl = cH
	fm = cI
o:
	Bb = m.G1
	if Bb != 0 {
		goto eS
	}
	m5 = c + 16
	if bA != 0 {
		goto eT
	}
	m6 = m5
eU:
	m7 = m5
	m8 = m6
eV:
	hw = m7
	fn = fl
	fo = fm
	cJ = m8
K:
	Bc = m.G1
	if Bc == 0 {
		goto eW
	}
	fp = hw
eX:
	Be = m.G1
	if base.B2i32(Be == 0)|base.B2i32(e == 37) != 0 {
		goto eY
	}
eZ:
	hx = bx
	cK = cJ
	fq = fp
	bB = fn
	ay = fo
L:
	Bg = m.G1
	if Bg == 0 {
		goto e0
	}
	hy = hx
e1:
	Bi = m.G1
	if Bi == 0 {
		goto e2
	}
	hA = hy
	bC = fq
e3:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(e == 38) != 0 {
		goto e4
	}
	ar = cK
e5:
	BR = m.G1
	if BR == 0 {
		goto e6
	}
	bD = hA
	fu = bB
e7:
	BV = m.G1
	if BV == 0 {
		goto e8
	}
	cL = ar
	fw = bC
	cM = fu
e9:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(e == 39) != 0 {
		goto fa
	}
	fx = fw
fb:
	B1 = m.G1
	if B1 == 0 {
		goto fc
	}
	nn = bD
	no = fx
fd:
	bE = nn
	fy = cL
	fz = no
	fA = cM
p:
	B3 = m.G1
	if B3 != 0 {
		goto fe
	}
	np = c + 16
	if bE != 0 {
		goto ff
	}
	nq = np
fg:
	nr = np
	ns = nq
fh:
	bF = fy
	hD = nr
	bG = fA
	fB = ns
M:
	B4 = m.G1
	if B4 == 0 {
		goto fi
	}
	fC = fB
	hE = hD
fj:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(e == 40) != 0 {
		goto fk
	}
fl:
	bI = g
	fD = fC
	bJ = bF
	cN = hE
	aH = bG
	bK = ay
	bL = A
	bM = Q
	bN = B
	aI = E
	bO = C
	bP = D
q:
	B8 = m.G1
	if B8 == 0 {
		goto fm
	}
	hF = fD
fn:
	Ca = m.G1
	if Ca == 0 {
		goto fo
	}
	hH = hF
	bQ = cN
fp:
	Cb = m.G1
	if base.B2i32(Cb == 0)|base.B2i32(e == 41) != 0 {
		goto fq
	}
	as = bJ
fr:
	CJ = m.G1
	if CJ == 0 {
		goto fs
	}
	bR = hH
	fH = aH
ft:
	CN = m.G1
	if CN == 0 {
		goto fu
	}
	cO = as
	fJ = bQ
	cP = fH
fv:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(e == 42) != 0 {
		goto fw
	}
	fK = fJ
fx:
	CT = m.G1
	if CT == 0 {
		goto fy
	}
	nJ = bR
	nK = fK
fz:
	bS = nJ
	fL = cO
	fM = nK
	fN = cP
r:
	if bS != 0 {
		goto fA
	}
	nL = c + 16
fB:
	CV = m.G1
	if CV != 0 {
		goto fC
	}
	nM = nL
fD:
	hK = fL
	hL = fM
	hM = fN
	fO = nM
N:
	CW = m.G1
	if CW == 0 {
		goto fE
	}
fF:
	hN = aI
O:
	CX = m.G1
	if CX == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 80
	nS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(N)))
	nU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(N)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(N)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(N)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(N)+28))
	n0 = *(*int32)(unsafe.Add(a, uint32(N)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(N)+36))
	n2 = *(*int32)(unsafe.Add(a, uint32(N)+40))
	n3 = *(*int32)(unsafe.Add(a, uint32(N)+44))
	n4 = *(*int32)(unsafe.Add(a, uint32(N)+48))
	n5 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	n6 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+60))
	n8 = *(*int32)(unsafe.Add(a, uint32(N)+64))
	n9 = *(*int32)(unsafe.Add(a, uint32(N)+68))
	oa = *(*int32)(unsafe.Add(a, uint32(N)+72))
	ob = *(*int32)(unsafe.Add(a, uint32(N)+76))
	oc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	K = nT
	bT = oc
	az = nU
	bU = nV
	bV = nW
	fP = nX
	fQ = nY
	hO = nZ
	bW = n0
	aJ = n1
	hP = n2
	bX = n3
	bY = n5
	bZ = n4
	b0 = n6
	b1 = n7
	b2 = n8
	b3 = n9
	b4 = oa
	cQ = ob
	goto aM
a:
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = z
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 + 4
	C3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = fP
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = y
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 + 80
	m.StepsLeft = b
	return 0
aN:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	e = oj
	goto aO
aP:
	ol = m.G0
	hQ = ol - 16
	m.G0 = hQ
	om = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cR = base.B2i32(om&1 == 0)
	F = hQ
	goto aQ
aR:
	if cR == 0 {
		goto fH
	}
	hR = cR
fI:
	fV = hR
	c2 = aJ
	c3 = b0
	b7 = K + 16
	goto x
fJ:
	fS = fR
	goto aS
fH:
	fR = *(*int32)(unsafe.Add(a, uint32(K+96)))
	if fR != 0 {
		goto fJ
	}
	hR = fR
	goto fI
aT:
	fT = 0
	op = m.G1
	if op == 2 {
		goto fK
	}
	hU = fT
	hV = fT
fL:
	ow = m.G1
	if ow == 2 {
		goto fM
	}
	hW = fT
fN:
	oD = m.G1
	if oD == 0 {
		goto fO
	}
	cS = hU
	cT = hV
fP:
	oG = m.G1
	if oG == 0 {
		goto fQ
	}
	cU = cS
fR:
	oI = m.G1
	hZ = 0
	if base.B2i32(oI == hZ)|base.B2i32(hW == hZ) != 0 {
		goto fS
	}
	h0 = cU
fT:
	fU = h0
P:
	oL = m.G1
	if oL == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oV = m.G1
	if oV == 1 {
		i = bT
		j = az
		k = bV
		l = fQ
		n = fS
		o = bW
		p = aJ
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = b4
		y = cQ
		z = 0
		goto a
	}
	af = h2
	goto aU
fK:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 8
	ot = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = *(*int32)(unsafe.Add(a, uint32(hT)))
	ov = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	hU = ou
	hV = ov
	goto fL
fV:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = cU
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = cT
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 8
	h2 = 0
	goto Q
fM:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hW = oC
	goto fN
fO:
	oE = m.G0
	hX = oE - 16
	m.G0 = hX
	oF = *(*int32)(unsafe.Add(a, _consts[86]))
	cS = oF
	cT = hX
	goto fP
fQ:
	if cS == 0 {
		goto fW
	}
	oH = *(*int32)(unsafe.Add(a, _consts[87]))
	if oH == 0 {
		fU = cS
		goto P
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = hY
	cU = hY
	goto fR
fW:
	fU = 18708096
	goto P
fS:
	m.StepsLeft = b - 1
	oJ = Fn8864(m, cU)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		goto fV
	}
	h0 = oJ
	goto fT
fU:
	m.G0 = cT + 16
	h2 = fU
	goto Q
aV:
	if af == 0 {
		goto R
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if oX != 0 {
		goto R
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if oY == 0 {
		fV = af
		c2 = aJ
		c3 = b0
		b7 = K + 16
		goto x
	}
R:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	h3 = 0
	aK = h3
	cV = base.B2i32(oZ&1 == h3)
	goto aW
aX:
	if cV != 0 {
		aL = aK
		cZ = af
		c0 = aJ
		c1 = cV
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K+96)))
	o1 = base.B2i32(cW == 0)
	if cW == 0 {
		aL = aK
		cZ = af
		c0 = cW
		c1 = o1
		goto d
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(af)))
	cX = o2
	b5 = cW
	b6 = F + 4
	goto aY
aZ:
	m.StepsLeft = b - 1
	o4 = Fn7463(m, b5, cX, b6)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	o5 = m.G1
	if o5 == h4 {
		i = bT
		j = az
		k = bV
		l = aK
		n = cX
		o = bW
		p = b5
		q = bX
		r = bY
		s = bZ
		t = b6
		u = b1
		v = b2
		w = b3
		x = b4
		y = cQ
		z = h4
		goto a
	}
	cY = o4
	goto a0
a1:
	h5 = base.B2i32(cY == 0)
	if cY == 0 {
		aL = aK
		cZ = h5
		c0 = b5
		c1 = b6
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h6 = o7
	h7 = h5
	goto a2
a3:
	ia = cZ
	ib = aL
	goto a6
a4:
	h9 = aL
	goto a5
a7:
	ic = b7 + 44
	pa = *(*int32)(unsafe.Add(a, uint32(ic)))
	b8 = base.B2i32(bV == 0)
	fW = ic
	d = pa
	goto a8
a9:
	id = pb
	goto ba
bb:
	m.StepsLeft = b - 1
	pd = Fn3434(m, K, az)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		i = bT
		j = az
		k = b8
		l = b7
		n = fW
		o = bW
		p = c2
		q = bX
		r = bY
		s = bZ
		t = c3
		u = b1
		v = b2
		w = b3
		x = b4
		y = d
		z = 2
		goto a
	}
	c4 = pd
	goto bc
bd:
	pg = base.B2i32(c4 == 0)
	if c4 == 0 {
		fX = pg
		goto y
	}
	hN = -1
	goto O
be:
	if az != 0 {
		c5 = 0
		ie = base.B2i32(K == c5)
		ig = base.B2i32(K&3 != c5)
		ih = ie
		ii = ig
		ij = c5
		h = K + 16
		ik = c5
		f = ie | ig
		goto bf
	}
	hN = 0
	goto O
bh:
	if bU == 0 {
		goto fX
	}
fY:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	aS = h
	c7 = base.B2i32(pk&1 == 0)
	goto bi
fX:
	pj = base.B2i32(G == d)
	if G == d {
		d1 = pj
		bd = c6
		co = fY
		aB = aM
		aC = aN
		A = aO
		B = aP
		C = aQ
		D = aR
		goto k
	}
	goto fY
bj:
	if c7 != 0 {
		cb = aS
		cc = c6
		di = c7
		cd = aM
		goto f
	}
	fZ = K + 96
	im = *(*int32)(unsafe.Add(a, uint32(fZ)))
	in = base.B2i32(im == 0)
	if im == 0 {
		cb = aS
		cc = in
		di = fZ
		cd = aM
		goto f
	}
	f0 = in
	aT = fZ
	goto bk
bl:
	f1 = 0
	pn = m.G1
	if pn == 2 {
		goto fZ
	}
	ip = f1
	iq = f1
f0:
	pu = m.G1
	if pu == 2 {
		goto f1
	}
	ir = f1
f2:
	pB = m.G1
	if pB == 0 {
		goto f3
	}
	c8 = ip
	c9 = iq
f4:
	pE = m.G1
	if pE == 0 {
		goto f5
	}
	da = c8
f6:
	pG = m.G1
	iu = 0
	if base.B2i32(pG == iu)|base.B2i32(ir == iu) != 0 {
		goto f7
	}
	iv = da
f8:
	f2 = iv
S:
	pJ = m.G1
	if pJ == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pT = m.G1
	if pT == 1 {
		i = G
		j = c
		k = aS
		l = f0
		n = aT
		o = aM
		p = aN
		q = aO
		r = I
		s = aP
		t = h
		u = P
		v = aQ
		w = f
		x = aR
		y = d
		z = 3
		goto a
	}
	ag = ix
	goto bm
fZ:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 8
	pr = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = *(*int32)(unsafe.Add(a, uint32(io)))
	pt = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ip = ps
	iq = pt
	goto f0
ga:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = da
	*(*int32)(unsafe.Add(a, uint32(iw)+4)) = c9
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 8
	ix = 0
	goto T
f1:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 4
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	ir = pA
	goto f2
f3:
	pC = m.G0
	is = pC - 16
	m.G0 = is
	pD = *(*int32)(unsafe.Add(a, _consts[86]))
	c8 = pD
	c9 = is
	goto f4
f5:
	if c8 == 0 {
		goto gb
	}
	pF = *(*int32)(unsafe.Add(a, _consts[87]))
	if pF == 0 {
		f2 = c8
		goto S
	}
	it = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = it
	da = it
	goto f6
gb:
	f2 = 18708096
	goto S
f7:
	m.StepsLeft = b - 1
	pH = Fn8864(m, da)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		goto ga
	}
	iv = pH
	goto f8
f9:
	m.G0 = c9 + 16
	ix = f2
	goto T
bn:
	if ag == 0 {
		goto U
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(ag+72))))
	if pV != 0 {
		goto U
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+73))))
	pW = base.B2i32(iy != 1)
	if iy != 1 {
		cb = aS
		cc = ag
		di = aT
		cd = pW
		goto f
	}
U:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	iz = 0
	aU = iz
	db = base.B2i32(pX&1 == iz)
	goto bo
bp:
	if db != 0 {
		aV = aU
		df = ag
		dg = aT
		dh = db
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aT)))
	pZ = base.B2i32(dc == 0)
	if dc == 0 {
		aV = aU
		df = ag
		dg = dc
		dh = pZ
		goto e
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	b9 = p0
	dd = dc
	ca = F + 4
	goto bq
br:
	m.StepsLeft = b - 1
	p2 = Fn7463(m, dd, b9, ca)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		i = G
		j = c
		k = aU
		l = b9
		n = dd
		o = ca
		p = aN
		q = aO
		r = I
		s = aP
		t = h
		u = P
		v = aQ
		w = f
		x = aR
		y = d
		z = 4
		goto a
	}
	de = p2
	goto bs
bt:
	iA = base.B2i32(de == 0)
	if de == 0 {
		aV = aU
		df = b9
		dg = iA
		dh = ca
		goto e
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iB = p5
	iC = iA
	goto bu
bv:
	iD = aV
	goto bw
bx:
	iE = aV
	goto by
bz:
	dj = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	p8 = base.B2i32(dj == 0)
	if dj == 0 {
		d1 = dj
		bd = cc
		co = p8
		aB = cd
		aC = aN
		A = aO
		B = aP
		C = aQ
		D = aR
		goto k
	}
	iF = dj
	iG = base.B2i32(K == G)
	U = c + 16
	iH = 0
	goto bA
bC:
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if bU == 0 {
		goto gc
	}
gd:
	iK = f4 & 31
	if G == J {
		goto ge
	}
	iL = dk
gf:
	ce = f4
	X = iL
	cf = iK
	aW = base.B2i32(iK == 2)
	goto bD
gc:
	qa = base.B2i32(J == d)
	if J == d {
		d1 = J
		bd = f4
		co = dk
		aB = U
		aC = qa
		A = f3
		B = at
		C = ab
		D = W
		goto k
	}
	goto gd
ge:
	iL = 1
	goto gf
bE:
	if aW != 0 {
		js = ce
		jt = cf
		ju = aW
		jv = at
		jw = ab
		goto cf
	}
	iM = base.B2i32(cf != 28)
	if cf != 28 {
		dJ = ce
		cl = iM
		dK = aW
		a7 = at
		a8 = ab
		a9 = W
		goto A
	}
	f5 = base.B2i32(ce&65536 == 0)
	dl = iM
	goto bF
bG:
	if f5 == 0 {
		goto gg
	}
	iO = aW
gh:
	ga = dl
	gb = iO
	dw = at
	dx = J + 16
	goto z
gi:
	f7 = iN
	aX = f6
	goto bH
gg:
	f6 = J + 96
	iN = *(*int32)(unsafe.Add(a, uint32(f6)))
	if iN != 0 {
		goto gi
	}
	iO = f6
	goto gh
bI:
	f8 = 0
	qe = m.G1
	if qe == 2 {
		goto gj
	}
	iQ = f8
	iR = f8
gk:
	ql = m.G1
	if ql == 2 {
		goto gl
	}
	iS = f8
gm:
	qs = m.G1
	if qs == 0 {
		goto gn
	}
	dm = iQ
	dn = iR
gp:
	qv = m.G1
	if qv == 0 {
		goto gq
	}
	do = dm
gr:
	qx = m.G1
	iV = 0
	if base.B2i32(qx == iV)|base.B2i32(iS == iV) != 0 {
		goto gs
	}
	iW = do
gt:
	f9 = iW
V:
	qA = m.G1
	if qA == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qK = m.G1
	if qK == 1 {
		i = G
		j = c
		k = J
		l = f7
		n = X
		o = U
		p = dl
		q = aX
		r = I
		s = at
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 5
		goto a
	}
	ah = iY
	goto bJ
gj:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 8
	qi = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(iP)))
	qk = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iQ = qj
	iR = qk
	goto gk
gv:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = do
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = dn
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 8
	iY = 0
	goto W
gl:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	iS = qr
	goto gm
gn:
	qt = m.G0
	iT = qt - 16
	m.G0 = iT
	qu = *(*int32)(unsafe.Add(a, _consts[86]))
	dm = qu
	dn = iT
	goto gp
gq:
	if dm == 0 {
		goto gw
	}
	qw = *(*int32)(unsafe.Add(a, _consts[87]))
	if qw == 0 {
		f9 = dm
		goto V
	}
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = iU
	do = iU
	goto gr
gw:
	f9 = 18708096
	goto V
gs:
	m.StepsLeft = b - 1
	qy = Fn8864(m, do)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		goto gv
	}
	iW = qy
	goto gt
gu:
	m.G0 = dn + 16
	iY = f9
	goto W
bK:
	if ah == 0 {
		goto X
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(ah+72))))
	if qM != 0 {
		goto X
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(ah+73))))
	if qN == 0 {
		ga = ah
		gb = aX
		dw = at
		dx = J + 16
		goto z
	}
X:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	iZ = 0
	aY = iZ
	dp = base.B2i32(qO&1 == iZ)
	goto bL
bM:
	if dp != 0 {
		aZ = aY
		dt = ah
		du = aX
		dv = dp
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aX)))
	qQ = base.B2i32(dq == 0)
	if dq == 0 {
		aZ = aY
		dt = ah
		du = dq
		dv = qQ
		goto g
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ah)))
	dr = qR
	cg = dq
	ch = F + 4
	goto bN
bO:
	m.StepsLeft = b - 1
	qT = Fn7463(m, cg, dr, ch)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		i = G
		j = c
		k = J
		l = aY
		n = X
		o = U
		p = dr
		q = cg
		r = I
		s = ch
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 6
		goto a
	}
	ds = qT
	goto bP
bQ:
	i0 = base.B2i32(ds == 0)
	if ds == 0 {
		aZ = aY
		dt = i0
		du = cg
		dv = ch
		goto g
	}
	qW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i1 = qW
	i2 = i0
	goto bR
bS:
	i5 = dt
	i6 = aZ
	goto bV
bT:
	i4 = aZ
	goto bU
bW:
	qZ = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a0 = U
	aA = qZ
	dy = base.B2i32(q0&1 == 0)
	goto bX
bY:
	if dy != 0 {
		ck = a0
		a4 = dy
		a5 = dw
		a6 = ab
		goto i
	}
	gc = c + 96
	i7 = *(*int32)(unsafe.Add(a, uint32(gc)))
	i8 = base.B2i32(i7 == 0)
	if i7 == 0 {
		ck = a0
		a4 = i8
		a5 = gc
		a6 = ab
		goto i
	}
	gd = i8
	a1 = gc
	goto bZ
b0:
	ge = 0
	q3 = m.G1
	if q3 == 2 {
		goto gx
	}
	ja = ge
	jb = ge
gy:
	ra = m.G1
	if ra == 2 {
		goto gz
	}
	jc = ge
gA:
	rh = m.G1
	if rh == 0 {
		goto gB
	}
	dz = ja
	dA = jb
gC:
	rk = m.G1
	if rk == 0 {
		goto gD
	}
	dB = dz
gE:
	rm = m.G1
	jf = 0
	if base.B2i32(rm == jf)|base.B2i32(jc == jf) != 0 {
		goto gF
	}
	jg = dB
gG:
	gf = jg
Y:
	rp = m.G1
	if rp == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rz = m.G1
	if rz == 1 {
		i = G
		j = c
		k = J
		l = a0
		n = X
		o = U
		p = aA
		q = gd
		r = I
		s = a1
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 7
		goto a
	}
	ai = ji
	goto b1
gx:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 8
	q7 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q8 = *(*int32)(unsafe.Add(a, uint32(i9)))
	q9 = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ja = q8
	jb = q9
	goto gy
gI:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = 0
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = dB
	*(*int32)(unsafe.Add(a, uint32(jh)+4)) = dA
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 8
	ji = 0
	goto Z
gz:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	jc = rg
	goto gA
gB:
	ri = m.G0
	jd = ri - 16
	m.G0 = jd
	rj = *(*int32)(unsafe.Add(a, _consts[86]))
	dz = rj
	dA = jd
	goto gC
gD:
	if dz == 0 {
		goto gJ
	}
	rl = *(*int32)(unsafe.Add(a, _consts[87]))
	if rl == 0 {
		gf = dz
		goto Y
	}
	je = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = je
	dB = je
	goto gE
gJ:
	gf = 18708096
	goto Y
gF:
	m.StepsLeft = b - 1
	rn = Fn8864(m, dB)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		goto gI
	}
	jg = rn
	goto gG
gH:
	m.G0 = dA + 16
	ji = gf
	goto Z
b2:
	if ai == 0 {
		goto aa
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ai+72))))
	if rB != 0 {
		goto aa
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+73))))
	rC = base.B2i32(jj != 1)
	if jj != 1 {
		ck = a0
		a4 = ai
		a5 = a1
		a6 = rC
		goto i
	}
aa:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jk = 0
	a2 = jk
	dC = base.B2i32(rD&1 == jk)
	goto b3
b4:
	if dC != 0 {
		a3 = a2
		dG = ai
		dH = a1
		dI = dC
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	rF = base.B2i32(dD == 0)
	if dD == 0 {
		a3 = a2
		dG = ai
		dH = dD
		dI = rF
		goto h
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	dE = rG
	ci = dD
	cj = F + 4
	goto b5
b6:
	m.StepsLeft = b - 1
	rI = Fn7463(m, ci, dE, cj)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		i = G
		j = c
		k = J
		l = a2
		n = X
		o = U
		p = aA
		q = dE
		r = I
		s = ci
		t = h
		u = P
		v = cj
		w = f
		x = W
		y = d
		z = 8
		goto a
	}
	dF = rI
	goto b7
b8:
	jl = base.B2i32(dF == 0)
	if dF == 0 {
		a3 = a2
		dG = jl
		dH = ci
		dI = cj
		goto h
	}
	rL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jm = rL
	jn = jl
	goto b9
ca:
	jo = a3
	goto cb
cc:
	jp = a3
	goto cd
ce:
	rO = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	jq = base.B2i32(aA == rO)
	if jq == 0 {
		goto gK
	}
	if X != 0 {
		goto gL
	}
	gg = G
gM:
	if W != 0 {
		goto gN
	}
	jr = gg
gO:
	bI = jr
	fD = gg
	bJ = jq
	cN = X
	aH = U
	bK = aA
	bL = a4
	bM = I
	bN = a5
	aI = P
	bO = a6
	bP = W
	goto q
gK:
	rP = *(*int32)(unsafe.Add(a, uint32(J)))
	dJ = rP
	cl = aA
	dK = a4
	a7 = a5
	a8 = a6
	a9 = W
	goto A
gL:
	gg = J
	goto gM
gN:
	jr = G
	goto gO
cg:
	jx = W
	goto ch
ci:
	dL = dJ
	goto cj
ck:
	if dL == 0 {
		goto gP
	}
	jy = dL
	jz = dK
gQ:
	dW = jy
	dX = cl
	dY = jz
	dZ = a7
	d0 = J + 16
	goto B
gR:
	gj = gi
	ba = gh
	goto cl
gP:
	gh = J + 96
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if gi != 0 {
		goto gR
	}
	jy = gi
	jz = gh
	goto gQ
cm:
	gk = 0
	rU = m.G1
	if rU == 2 {
		goto gS
	}
	jB = gk
	jC = gk
gT:
	r1 = m.G1
	if r1 == 2 {
		goto gU
	}
	jD = gk
gV:
	r8 = m.G1
	if r8 == 0 {
		goto gW
	}
	dM = jB
	dN = jC
gX:
	sb = m.G1
	if sb == 0 {
		goto gY
	}
	dO = dM
gZ:
	sd = m.G1
	jG = 0
	if base.B2i32(sd == jG)|base.B2i32(jD == jG) != 0 {
		goto g0
	}
	jH = dO
g1:
	gl = jH
ab:
	sg = m.G1
	if sg == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	sq = m.G1
	if sq == 1 {
		i = G
		j = c
		k = J
		l = gj
		n = X
		o = U
		p = cl
		q = ba
		r = I
		s = a7
		t = h
		u = P
		v = a8
		w = f
		x = a9
		y = d
		z = 9
		goto a
	}
	aj = jJ
	goto cn
gS:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 8
	rY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	r0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	jB = rZ
	jC = r0
	goto gT
g3:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = 0
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = dO
	*(*int32)(unsafe.Add(a, uint32(jI)+4)) = dN
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 8
	jJ = 0
	goto ac
gU:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	jD = r7
	goto gV
gW:
	r9 = m.G0
	jE = r9 - 16
	m.G0 = jE
	sa = *(*int32)(unsafe.Add(a, _consts[86]))
	dM = sa
	dN = jE
	goto gX
gY:
	if dM == 0 {
		goto g4
	}
	sc = *(*int32)(unsafe.Add(a, _consts[87]))
	if sc == 0 {
		gl = dM
		goto ab
	}
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = jF
	dO = jF
	goto gZ
g4:
	gl = 18708096
	goto ab
g0:
	m.StepsLeft = b - 1
	se = Fn8864(m, dO)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		goto g3
	}
	jH = se
	goto g1
g2:
	m.G0 = dN + 16
	jJ = gl
	goto ac
co:
	if aj == 0 {
		goto ad
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if ss != 0 {
		goto ad
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if jK == 0 {
		dW = jK
		dX = aj
		dY = ba
		dZ = a7
		d0 = J + 16
		goto B
	}
ad:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	jL = 0
	bb = jL
	dP = base.B2i32(st&1 == jL)
	goto cp
cq:
	if dP != 0 {
		bc = bb
		dT = aj
		dU = ba
		dV = dP
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	sv = base.B2i32(dQ == 0)
	if dQ == 0 {
		bc = bb
		dT = aj
		dU = dQ
		dV = sv
		goto j
	}
	sw = *(*int32)(unsafe.Add(a, uint32(aj)))
	dR = sw
	cm = dQ
	cn = F + 4
	goto cr
cs:
	m.StepsLeft = b - 1
	sy = Fn7463(m, cm, dR, cn)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		i = G
		j = c
		k = J
		l = bb
		n = X
		o = U
		p = dR
		q = cm
		r = I
		s = cn
		t = h
		u = P
		v = a8
		w = f
		x = a9
		y = d
		z = 10
		goto a
	}
	dS = sy
	goto ct
cu:
	jM = base.B2i32(dS == 0)
	if dS == 0 {
		bc = bb
		dT = jM
		dU = cm
		dV = cn
		goto j
	}
	sB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jN = sB
	jO = jM
	goto cv
cw:
	jP = bc
	goto cx
cy:
	jQ = J
	goto cz
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	if gm != 0 {
		J = gm
		iI = dW
		dk = X
		iJ = dX
		f3 = dY
		at = dZ
		ab = a8
		W = a9
		goto bB
	}
	jR = gm
	goto cB
cC:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	gn = base.B2i32(sF&1 == 0)
	goto cD
cE:
	if gn == 0 {
		goto g5
	}
	jT = co
g6:
	ec = bd
	gt = jT
	bh = aB
	ed = G + 16
	goto C
g7:
	gq = jS
	be = gp
	goto cF
g5:
	gp = G + 96
	jS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if jS != 0 {
		goto g7
	}
	jT = gp
	goto g6
cG:
	gr = 0
	sI = m.G1
	if sI == 2 {
		goto g8
	}
	jV = gr
	jW = gr
g9:
	sP = m.G1
	if sP == 2 {
		goto ha
	}
	jX = gr
hb:
	sW = m.G1
	if sW == 0 {
		goto hc
	}
	d2 = jV
	d3 = jW
hd:
	sZ = m.G1
	if sZ == 0 {
		goto he
	}
	d4 = d2
hf:
	s1 = m.G1
	j0 = 0
	if base.B2i32(s1 == j0)|base.B2i32(jX == j0) != 0 {
		goto hg
	}
	j1 = d4
hh:
	gs = j1
ae:
	s4 = m.G1
	if s4 == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	te = m.G1
	if te == 1 {
		i = G
		j = c
		k = gq
		l = bd
		n = be
		o = aB
		p = aC
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 11
		goto a
	}
	ak = j3
	goto cH
g8:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 8
	sM = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(sM)))
	sN = *(*int32)(unsafe.Add(a, uint32(jU)))
	sO = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	jV = sN
	jW = sO
	goto g9
hj:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = 0
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = d4
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = d3
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 8
	j3 = 0
	goto af
ha:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	jX = sV
	goto hb
hc:
	sX = m.G0
	jY = sX - 16
	m.G0 = jY
	sY = *(*int32)(unsafe.Add(a, _consts[86]))
	d2 = sY
	d3 = jY
	goto hd
he:
	if d2 == 0 {
		goto hk
	}
	s0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if s0 == 0 {
		gs = d2
		goto ae
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = jZ
	d4 = jZ
	goto hf
hk:
	gs = 18708096
	goto ae
hg:
	m.StepsLeft = b - 1
	s2 = Fn8864(m, d4)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		goto hj
	}
	j1 = s2
	goto hh
hi:
	m.G0 = d3 + 16
	j3 = gs
	goto af
cI:
	if ak == 0 {
		goto ag
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if tg != 0 {
		goto ag
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if th == 0 {
		ec = ak
		gt = be
		bh = aB
		ed = G + 16
		goto C
	}
ag:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	j4 = 0
	bf = j4
	d5 = base.B2i32(ti&1 == j4)
	goto cJ
cK:
	if d5 != 0 {
		bg = bf
		d9 = ak
		ea = be
		eb = d5
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(be)))
	tk = base.B2i32(d6 == 0)
	if d6 == 0 {
		bg = bf
		d9 = ak
		ea = d6
		eb = tk
		goto l
	}
	tl = *(*int32)(unsafe.Add(a, uint32(ak)))
	cp = tl
	d7 = d6
	cq = F + 4
	goto cL
cM:
	m.StepsLeft = b - 1
	tn = Fn7463(m, d7, cp, cq)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		i = G
		j = c
		k = bf
		l = cp
		n = d7
		o = cq
		p = aC
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 12
		goto a
	}
	d8 = tn
	goto cN
cO:
	j5 = base.B2i32(d8 == 0)
	if d8 == 0 {
		bg = bf
		d9 = cp
		ea = j5
		eb = cq
		goto l
	}
	tq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j6 = tq
	j7 = j5
	goto cP
cQ:
	ka = ea
	kb = bg
	goto cT
cR:
	j9 = bg
	goto cS
cU:
	tt = 18690656
	C7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[88])) = C7 + 1
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	tv = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	T = tv
	ee = base.B2i32(tu&1 == 0)
	goto cV
cW:
	if ee == 0 {
		goto hl
	}
	kc = ee
	kd = aC
hm:
	gz = kc
	ac = bh
	H = kd
	ep = c + 16
	goto D
hn:
	gw = gv
	bi = gu
	goto cX
hl:
	gu = c + 96
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv != 0 {
		goto hn
	}
	kc = gv
	kd = gu
	goto hm
cY:
	gx = 0
	ty = m.G1
	if ty == 2 {
		goto ho
	}
	kf = gx
	kg = gx
hp:
	tF = m.G1
	if tF == 2 {
		goto hq
	}
	kh = gx
hr:
	tM = m.G1
	if tM == 0 {
		goto hs
	}
	ef = kf
	eg = kg
ht:
	tP = m.G1
	if tP == 0 {
		goto hu
	}
	eh = ef
hv:
	tR = m.G1
	kk = 0
	if base.B2i32(tR == kk)|base.B2i32(kh == kk) != 0 {
		goto hw
	}
	kl = eh
hx:
	gy = kl
ah:
	tU = m.G1
	if tU == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	t4 = m.G1
	if t4 == 1 {
		i = G
		j = c
		k = T
		l = ec
		n = gw
		o = bh
		p = bi
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 13
		goto a
	}
	al = kn
	goto cZ
ho:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 8
	tC = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(tC)))
	tD = *(*int32)(unsafe.Add(a, uint32(ke)))
	tE = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	kf = tD
	kg = tE
	goto hp
hz:
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = 0
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 4
	t0 = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eh
	*(*int32)(unsafe.Add(a, uint32(km)+4)) = eg
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 8
	kn = 0
	goto ai
hq:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 4
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	kh = tL
	goto hr
hs:
	tN = m.G0
	ki = tN - 16
	m.G0 = ki
	tO = *(*int32)(unsafe.Add(a, _consts[86]))
	ef = tO
	eg = ki
	goto ht
hu:
	if ef == 0 {
		goto hA
	}
	tQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if tQ == 0 {
		gy = ef
		goto ah
	}
	kj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = kj
	eh = kj
	goto hv
hA:
	gy = 18708096
	goto ah
hw:
	m.StepsLeft = b - 1
	tS = Fn8864(m, eh)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto hz
	}
	kl = tS
	goto hx
hy:
	m.G0 = eg + 16
	kn = gy
	goto ai
c0:
	if al == 0 {
		goto aj
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(al+72))))
	if t6 != 0 {
		goto aj
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+73))))
	if t7 == 0 {
		gz = al
		ac = bh
		H = bi
		ep = c + 16
		goto D
	}
aj:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ko = 0
	bj = ko
	ei = base.B2i32(t8&1 == ko)
	goto c1
c2:
	if ei != 0 {
		bk = bj
		em = al
		en = ei
		eo = bi
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bi)))
	ua = base.B2i32(ej == 0)
	if ej == 0 {
		bk = bj
		em = al
		en = ua
		eo = ej
		goto m
	}
	ub = *(*int32)(unsafe.Add(a, uint32(al)))
	ek = ub
	cr = F + 4
	cs = ej
	goto c3
c4:
	m.StepsLeft = b - 1
	ud = Fn7463(m, cs, ek, cr)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		i = G
		j = c
		k = T
		l = bj
		n = ek
		o = cr
		p = cs
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 14
		goto a
	}
	el = ud
	goto c5
c6:
	kp = base.B2i32(el == 0)
	if el == 0 {
		bk = bj
		em = kp
		en = cr
		eo = cs
		goto m
	}
	ug = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kq = ug
	kr = kp
	goto c7
c8:
	ku = em
	kv = bk
	goto db
c9:
	kt = bk
	goto da
dc:
	kw = *(*int32)(unsafe.Add(a, uint32(ep+16)))
	ad = kw
	eq = base.B2i32(kw == 0)
	goto dd
de:
	if eq != 0 {
		Y = eq
		E = P
		goto b
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	uk = base.B2i32(kx == 0)
	if kx == 0 {
		Y = uk
		E = P
		goto b
	}
	ky = 0
	kz = base.B2i32(bU == ky)
	if kz == ky {
		goto hB
	}
	if f == 0 {
		goto hC
	}
	kD = P
hD:
	gA = kD
	gB = K
ak:
	er = gB
	gC = gA
	goto df
hB:
	ct = 1
	if fP != 0 {
		Y = kz
		E = ct
		goto b
	}
	ul = base.B2i32(T == 0)
	if T == 0 {
		Y = ul
		E = ct
		goto b
	}
	if T&3 != 0 {
		gA = ct
		gB = T
		goto ak
	}
	kA = *(*int32)(unsafe.Add(a, uint32(T)))
	um = base.B2i32(kA&31 == 3)
	if kA&31 == 3 {
		Y = um
		E = ct
		goto b
	}
	gA = ct
	gB = T
	goto ak
hC:
	kB = 1
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	un = base.B2i32(kC&31 == 3)
	if kC&31 == 3 {
		Y = un
		E = kB
		goto b
	}
	kD = kB
	goto hD
dg:
	m.StepsLeft = b - 1
	Fn7977(m, ad, 1824, er)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		i = G
		j = c
		k = T
		l = ad
		n = er
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = gC
		v = C
		w = f
		x = D
		y = d
		z = 15
		goto a
	}
	goto dh
di:
	kE = gC
	goto dj
dk:
	m.StepsLeft = b - 1
	us = Fn3427(m, c, T)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		i = G
		j = c
		k = T
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 16
		goto a
	}
	es = us
	goto dl
dm:
	m.StepsLeft = b - 1
	uv = Fn3402(m, G, es, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		i = G
		j = c
		k = es
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 17
		goto a
	}
	g = uv
	goto dn
do:
	kF = g + 68
	*(*int32)(unsafe.Add(a, uint32(kF))) = K
	gD = kF
	goto dp
dq:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e == 18) != 0 {
		goto hE
	}
hF:
	goto dr
hE:
	m.StepsLeft = b - 1
	Fn4466(m, g, K)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		i = g
		j = c
		k = gD
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 18
		goto a
	}
	goto hF
ds:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gE = base.B2i32(uC&1 == 0)
	goto dt
du:
	if gE == 0 {
		goto hG
	}
	kI = Y
hH:
	aD = ad
	bo = kI
	au = ac
	eD = c + 16
	goto E
hI:
	gG = kH
	bl = gF
	goto dv
hG:
	gF = c + 96
	kH = *(*int32)(unsafe.Add(a, uint32(gF)))
	if kH != 0 {
		goto hI
	}
	kI = gF
	goto hH
dw:
	gH = 0
	uF = m.G1
	if uF == 2 {
		goto hJ
	}
	kK = gH
	kL = gH
hK:
	uM = m.G1
	if uM == 2 {
		goto hL
	}
	kM = gH
hM:
	uT = m.G1
	if uT == 0 {
		goto hN
	}
	et = kK
	eu = kL
hO:
	uW = m.G1
	if uW == 0 {
		goto hP
	}
	ev = et
hQ:
	uY = m.G1
	kP = 0
	if base.B2i32(uY == kP)|base.B2i32(kM == kP) != 0 {
		goto hR
	}
	kQ = ev
hS:
	gI = kQ
al:
	u1 = m.G1
	if u1 == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	vb = m.G1
	if vb == 1 {
		i = g
		j = c
		k = gG
		l = ad
		n = bl
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 19
		goto a
	}
	am = kS
	goto dx
hJ:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 8
	uJ = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	uL = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	kK = uK
	kL = uL
	goto hK
hU:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = 0
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = ev
	*(*int32)(unsafe.Add(a, uint32(kR)+4)) = eu
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 8
	kS = 0
	goto am
hL:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 4
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	kM = uS
	goto hM
hN:
	uU = m.G0
	kN = uU - 16
	m.G0 = kN
	uV = *(*int32)(unsafe.Add(a, _consts[86]))
	et = uV
	eu = kN
	goto hO
hP:
	if et == 0 {
		goto hV
	}
	uX = *(*int32)(unsafe.Add(a, _consts[87]))
	if uX == 0 {
		gI = et
		goto al
	}
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = kO
	ev = kO
	goto hQ
hV:
	gI = 18708096
	goto al
hR:
	m.StepsLeft = b - 1
	uZ = Fn8864(m, ev)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto hU
	}
	kQ = uZ
	goto hS
hT:
	m.G0 = eu + 16
	kS = gI
	goto am
dy:
	if am == 0 {
		goto an
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if vd != 0 {
		goto an
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if ve == 0 {
		aD = am
		bo = bl
		au = ac
		eD = c + 16
		goto E
	}
an:
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	kT = 0
	bm = kT
	ew = base.B2i32(vf&1 == kT)
	goto dz
dA:
	if ew != 0 {
		bn = bm
		eA = am
		eB = bl
		eC = ew
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bl)))
	vh = base.B2i32(ex == 0)
	if ex == 0 {
		bn = bm
		eA = am
		eB = ex
		eC = vh
		goto n
	}
	vi = *(*int32)(unsafe.Add(a, uint32(am)))
	cu = vi
	ey = ex
	cv = F + 4
	goto dB
dC:
	m.StepsLeft = b - 1
	vk = Fn7463(m, ey, cu, cv)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		i = g
		j = c
		k = bm
		l = cu
		n = ey
		o = cv
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 20
		goto a
	}
	ez = vk
	goto dD
dE:
	kU = base.B2i32(ez == 0)
	if ez == 0 {
		bn = bm
		eA = cu
		eB = kU
		eC = cv
		goto n
	}
	vn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kV = vn
	kW = kU
	goto dF
dG:
	kZ = eB
	k0 = bn
	goto dJ
dH:
	kY = bn
	goto dI
dK:
	vq = *(*int32)(unsafe.Add(a, uint32(eD+44)))
	cw = base.B2i32(vq == c)
	goto dL
dM:
	k1 = vr
	goto dN
dO:
	vs = m.G1
	if I != 0 {
		goto hW
	}
	k2 = 1
hX:
	if k2 != 0 {
		goto hY
	}
	aE = I
hZ:
	vX = m.G1
	if vX == 0 {
		goto h0
	}
	gJ = cw
h1:
	vZ = m.G1
	if vZ == 0 {
		goto h2
	}
	gL = gJ
	bp = bo
h3:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(e == 22) != 0 {
		goto h4
	}
	an = aD
h5:
	wy = m.G1
	if wy == 0 {
		goto h6
	}
	bq = gL
	eI = au
h7:
	wC = m.G1
	if wC == 0 {
		goto h8
	}
	cx = an
	eK = bp
	cy = eI
h9:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(e == 23) != 0 {
		goto ia
	}
	eL = eK
ib:
	wI = m.G1
	if wI == 0 {
		goto ic
	}
	lo = bq
	lp = eL
id:
	br = lo
	eM = cx
	eN = lp
	eO = cy
s:
	wK = m.G1
	if wK != 0 {
		goto ie
	}
	lq = c + 16
	if br != 0 {
		goto ig
	}
	lr = lq
ih:
	ls = lq
	lt = lr
ii:
	cz = eM
	cA = ls
	cB = eO
	eP = lt
ao:
	wL = m.G1
	if wL == 0 {
		goto ij
	}
	eQ = eP
ik:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(e == 24) != 0 {
		goto il
	}
	gU = eQ
im:
	xn = m.G1
	if xn == 0 {
		aF = gU
		V = cz
		aG = cA
		S = cB
		Q = aE
		goto c
	}
	gV = gU
	bs = cz
	gW = cA
	ao = cB
	L = aE
	goto dP
hW:
	k2 = vs
	goto hX
hY:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(e == 21) != 0 {
		goto in
	}
	k9 = I
io:
	aE = k9
	goto hZ
in:
	k3 = 2
	vu = m.G1
	if vu == k3 {
		goto ip
	}
	eE = k3
iq:
	vB = m.G1
	vC = m.G1
	if vC == 2 {
		goto ir
	}
	k4 = 0
is:
	if base.B2i32(vB == 0)|base.B2i32(k4 == 0) != 0 {
		goto it
	}
	k6 = eE
iu:
	vL = m.G1
	if vL == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	vW = m.G1
	if vW == 1 {
		i = g
		j = c
		k = cw
		l = aD
		n = bo
		o = au
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 21
		goto a
	}
	k9 = k8
	goto io
ip:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	eE = vA
	goto iq
iw:
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = k5
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	k7 = 4
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ + k7
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = eE
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + k7
	k8 = 0
	goto ap
ir:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	k4 = vI
	goto is
it:
	k5 = 0
	m.StepsLeft = b - 1
	vJ = Fn3062(m, k5, eE)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		goto iw
	}
	k6 = vJ
	goto iu
iv:
	k8 = k6
	goto ap
h0:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gJ = base.B2i32(vY&1 == 0)
	goto h1
h2:
	if gJ == 0 {
		goto ix
	}
	lb = bo
iy:
	cz = aD
	cA = lb
	cB = au
	eP = c + 16
	goto ao
iz:
	gL = la
	bp = gK
	goto h3
ix:
	gK = c + 96
	la = *(*int32)(unsafe.Add(a, uint32(gK)))
	if la != 0 {
		goto iz
	}
	lb = gK
	goto iy
h4:
	gM = 0
	v1 = m.G1
	if v1 == 2 {
		goto iA
	}
	ld = gM
	le = gM
iB:
	v8 = m.G1
	if v8 == 2 {
		goto iC
	}
	lf = gM
iD:
	wf = m.G1
	if wf == 0 {
		goto iE
	}
	eF = ld
	eG = le
iF:
	wi = m.G1
	if wi == 0 {
		goto iG
	}
	eH = eF
iH:
	wk = m.G1
	li = 0
	if base.B2i32(wk == li)|base.B2i32(lf == li) != 0 {
		goto iI
	}
	lj = eH
iJ:
	gN = lj
aq:
	wn = m.G1
	if wn == 0 {
		goto iK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	wx = m.G1
	if wx == 1 {
		i = g
		j = c
		k = gL
		l = aD
		n = bp
		o = au
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 22
		goto a
	}
	an = ll
	goto h5
iA:
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 - 8
	v5 = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(v5)))
	v6 = *(*int32)(unsafe.Add(a, uint32(lc)))
	v7 = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	ld = v6
	le = v7
	goto iB
iL:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = 0
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = eH
	*(*int32)(unsafe.Add(a, uint32(lk)+4)) = eG
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 8
	ll = 0
	goto ar
iC:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	lf = we
	goto iD
iE:
	wg = m.G0
	lg = wg - 16
	m.G0 = lg
	wh = *(*int32)(unsafe.Add(a, _consts[86]))
	eF = wh
	eG = lg
	goto iF
iG:
	if eF == 0 {
		goto iM
	}
	wj = *(*int32)(unsafe.Add(a, _consts[87]))
	if wj == 0 {
		gN = eF
		goto aq
	}
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = lh
	eH = lh
	goto iH
iM:
	gN = 18708096
	goto aq
iI:
	m.StepsLeft = b - 1
	wl = Fn8864(m, eH)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		goto iL
	}
	lj = wl
	goto iJ
iK:
	m.G0 = eG + 16
	ll = gN
	goto ar
h6:
	if an == 0 {
		goto as
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(an+72))))
	if wz != 0 {
		goto as
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(an+73))))
	if wA == 0 {
		cz = an
		cA = bp
		cB = au
		eP = c + 16
		goto ao
	}
as:
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	lm = 0
	bq = lm
	eI = base.B2i32(wB&1 == lm)
	goto h7
h8:
	if eI != 0 {
		br = bq
		eM = an
		eN = bp
		eO = eI
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	wD = base.B2i32(eJ == 0)
	if eJ == 0 {
		br = bq
		eM = an
		eN = eJ
		eO = wD
		goto s
	}
	wE = *(*int32)(unsafe.Add(a, uint32(an)))
	cx = wE
	eK = eJ
	cy = F + 12
	goto h9
ia:
	m.StepsLeft = b - 1
	wG = Fn7463(m, eK, cx, cy)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		i = g
		j = c
		k = bq
		l = cx
		n = eK
		o = cy
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 23
		goto a
	}
	eL = wG
	goto ib
ic:
	ln = base.B2i32(eL == 0)
	if eL == 0 {
		br = bq
		eM = cx
		eN = ln
		eO = cy
		goto s
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lo = wJ
	lp = ln
	goto id
ie:
	ls = eN
	lt = br
	goto ii
ig:
	lr = br
	goto ih
ij:
	wM = *(*int32)(unsafe.Add(a, uint32(eP+44)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = wM
	eQ = F + 4
	goto ik
il:
	lu = 2
	gO = 0
	wO = m.G1
	if wO == lu {
		goto iN
	}
	Z = aE
	gP = eQ
	cD = lu
	lv = gO
	lw = gO
iO:
	wY = m.G1
	if wY == 2 {
		goto iP
	}
	gQ = gO
iQ:
	w5 = m.G1
	if w5 == 0 {
		goto iR
	}
	gR = lv
	eR = lw
iS:
	w7 = m.G1
	lB = 0
	if base.B2i32(w7 == lB)|base.B2i32(gQ == lB) != 0 {
		goto iT
	}
	gS = gR
iU:
	xa = m.G1
	if base.B2i32(xa == 0)|base.B2i32(gQ == 1) != 0 {
		goto iV
	}
iW:
	xc = m.G1
	if xc == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	xm = m.G1
	if xm == 1 {
		i = g
		j = c
		k = eQ
		l = cz
		n = cA
		o = cB
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 24
		goto a
	}
	gU = gT
	goto im
iN:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 20
	wS = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(wS)))
	wT = *(*int32)(unsafe.Add(a, uint32(cC)))
	wU = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	wW = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	wX = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	Z = wT
	gP = wU
	cD = wV
	lv = wX
	lw = wW
	goto iO
at:
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = lG
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh + 4
	xi = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Z
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = lF
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 20
	gT = 0
	goto t
iP:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	gQ = w4
	goto iQ
iR:
	lx = *(*int32)(unsafe.Add(a, uint32(Z)))
	ly = 0
	lz = base.B2i32(lx&8192 == ly)
	if lz == ly {
		goto iY
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	lA = w6
iZ:
	gR = lz
	eR = lA
	goto iS
iY:
	lA = int32(uint32(lx)>>15) & 127
	goto iZ
iT:
	m.StepsLeft = b - 1
	w8 = Fn3077(m, Z, cD)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		lF = gR
		lG = 0
		goto at
	}
	gS = w8
	goto iU
iV:
	m.StepsLeft = b - 1
	Fn3066(m, Z, eR, cD, gP, gS)
	a = m.M
	b = m.StepsLeft
	lC = 1
	xb = m.G1
	if xb == lC {
		lF = gS
		lG = lC
		goto at
	}
	goto iW
iX:
	lD = cD + eR
	lE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if lE&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(Z+12))) = lD
		gT = Z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lE&-4161537 | lD<<15
	gT = Z
	goto t
dQ:
	if L == 0 {
		goto i0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(L)))
	if lH&8192 == 0 {
		goto i1
	}
	bu = int32(uint32(lH)>>15) & 127
	xr = base.B2i32(uint32(bu) <= 1)
	if uint32(bu) <= 1 {
		aF = bu
		V = bs
		aG = xr
		S = ao
		Q = L
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(L+bu<<2+8)))
	xs = base.B2i32(lJ != c)
	if lJ != c {
		aF = bu
		V = bs
		aG = xs
		S = ao
		Q = L
		goto c
	}
	lK = bu
	lL = L + 12
i2:
	lM = 2
	lN = lK - lM
	lO = *(*int32)(unsafe.Add(a, uint32(lL+lN<<(uint(lM)%32))))
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	ae = lO
	eS = base.B2i32(xt&64 == 0)
	aa = lN
	goto dR
i0:
	aF = gV
	V = bs
	aG = gW
	S = ao
	Q = 0
	goto c
i1:
	bt = *(*int32)(unsafe.Add(a, uint32(L+12)))
	xp = base.B2i32(bt <= 1)
	if bt <= 1 {
		aF = bt
		V = bs
		aG = xp
		S = ao
		Q = L
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(L+20)))
	lI = *(*int32)(unsafe.Add(a, uint32(gX+bt<<2-4)))
	xq = base.B2i32(lI == c)
	if lI == c {
		lK = bt
		lL = gX
		goto i2
	}
	aF = bt
	V = gX
	aG = xq
	S = ao
	Q = L
	goto c
dS:
	gY = 0
	xw = m.G1
	if xw == 2 {
		goto i3
	}
	lQ = gY
	lR = gY
i4:
	xD = m.G1
	if xD == 2 {
		goto i5
	}
	lS = gY
i6:
	xK = m.G1
	if xK == 0 {
		goto i7
	}
	eT = lQ
	eU = lR
i8:
	xN = m.G1
	if xN == 0 {
		goto i9
	}
	eV = eT
ja:
	xP = m.G1
	lV = 0
	if base.B2i32(xP == lV)|base.B2i32(lS == lV) != 0 {
		goto jb
	}
	lW = eV
jc:
	gZ = lW
au:
	xS = m.G1
	if xS == 0 {
		goto jd
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	x2 = m.G1
	if x2 == 1 {
		i = g
		j = c
		k = ae
		l = eS
		n = aa
		o = ao
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 25
		goto a
	}
	av = lY
	goto dT
i3:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 8
	xA = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(xA)))
	xB = *(*int32)(unsafe.Add(a, uint32(lP)))
	xC = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	lQ = xB
	lR = xC
	goto i4
je:
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = 0
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX + 4
	xY = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = eV
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = eU
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 8
	lY = 0
	goto av
i5:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 4
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	lS = xJ
	goto i6
i7:
	xL = m.G0
	lT = xL - 16
	m.G0 = lT
	xM = *(*int32)(unsafe.Add(a, _consts[86]))
	eT = xM
	eU = lT
	goto i8
i9:
	if eT == 0 {
		goto jf
	}
	xO = *(*int32)(unsafe.Add(a, _consts[87]))
	if xO == 0 {
		gZ = eT
		goto au
	}
	lU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = lU
	eV = lU
	goto ja
jf:
	gZ = 18708096
	goto au
jb:
	m.StepsLeft = b - 1
	xQ = Fn8864(m, eV)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		goto je
	}
	lW = xQ
	goto jc
jd:
	m.G0 = eU + 16
	lY = gZ
	goto av
dU:
	x4 = base.B2i32(av == 0)
	if av == 0 {
		g1 = x4
		goto u
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(av+72))))
	if lZ != 0 {
		g1 = lZ
		goto u
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(av+73))))
	if g0 != 0 {
		g1 = g0
		goto u
	}
	ap = g0
	eW = ae + 16
	goto F
u:
	g2 = g1
	goto dV
dW:
	m.StepsLeft = b - 1
	x6 = Fn3391(m, ae, av)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		i = g
		j = c
		k = ae
		l = av
		n = aa
		o = g2
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 26
		goto a
	}
	l6 = x6
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(eW+44))) = g
	eX = base.B2i32(g == 0)
	goto dZ
d0:
	if eX != 0 {
		bv = eX
		goto G
	}
	g3 = g & 3
	if g3 != 0 {
		bv = g3
		goto G
	}
	g4 = g3
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn4466(m, ae, g)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		i = g
		j = c
		k = ae
		l = g4
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 27
		goto a
	}
	goto d3
d4:
	eY = ae
	goto d5
d6:
	if eY != 0 {
		mm = eY
		e4 = bv
		goto eg
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	eZ = base.B2i32(ye&64 == 0)
	goto d7
d8:
	g5 = 0
	yh = m.G1
	if yh == 2 {
		goto jg
	}
	l8 = g5
	l9 = g5
jh:
	yo = m.G1
	if yo == 2 {
		goto ji
	}
	ma = g5
jj:
	yv = m.G1
	if yv == 0 {
		goto jk
	}
	e0 = l8
	e1 = l9
jl:
	yy = m.G1
	if yy == 0 {
		goto jm
	}
	e2 = e0
jn:
	yA = m.G1
	md = 0
	if base.B2i32(yA == md)|base.B2i32(ma == md) != 0 {
		goto jo
	}
	me = e2
jp:
	g6 = me
aw:
	yD = m.G1
	if yD == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	yN = m.G1
	if yN == 1 {
		i = g
		j = c
		k = eZ
		l = bv
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 28
		goto a
	}
	aw = mg
	goto d9
jg:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 8
	yl = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = *(*int32)(unsafe.Add(a, uint32(l7)))
	yn = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = ym
	l9 = yn
	goto jh
jr:
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = 0
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 4
	yJ = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = e2
	*(*int32)(unsafe.Add(a, uint32(mf)+4)) = e1
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 8
	mg = 0
	goto ax
ji:
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr - 4
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	ma = yu
	goto jj
jk:
	yw = m.G0
	mb = yw - 16
	m.G0 = mb
	yx = *(*int32)(unsafe.Add(a, _consts[86]))
	e0 = yx
	e1 = mb
	goto jl
jm:
	if e0 == 0 {
		goto js
	}
	yz = *(*int32)(unsafe.Add(a, _consts[87]))
	if yz == 0 {
		g6 = e0
		goto aw
	}
	mc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = mc
	e2 = mc
	goto jn
js:
	g6 = 18708096
	goto aw
jo:
	m.StepsLeft = b - 1
	yB = Fn8864(m, e2)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		goto jr
	}
	me = yB
	goto jp
jq:
	m.G0 = e1 + 16
	mg = g6
	goto ax
ea:
	yP = base.B2i32(aw == 0)
	if aw == 0 {
		g8 = yP
		goto v
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aw+72))))
	if mh != 0 {
		g8 = mh
		goto v
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+73))))
	if g7 != 0 {
		g8 = g7
		goto v
	}
	ha = g7
	e3 = g + 16
	goto H
v:
	g9 = g8
	goto eb
ec:
	m.StepsLeft = b - 1
	yR = Fn3391(m, g, aw)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		i = g
		j = c
		k = aw
		l = g9
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 29
		goto a
	}
	mi = yR
	goto ed
ee:
	hb = e3 + 78
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	mj = yU | 4
	*(*uint8)(unsafe.Add(a, uint32(hb))) = uint8(mj)
	mk = hb
	ml = mj
	goto ef
eh:
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	e5 = base.B2i32(yW&64 == 0)
	goto ei
ej:
	hc = 0
	yZ = m.G1
	if yZ == 2 {
		goto jt
	}
	mo = hc
	mp = hc
ju:
	y6 = m.G1
	if y6 == 2 {
		goto jv
	}
	mq = hc
jw:
	zd = m.G1
	if zd == 0 {
		goto jx
	}
	e6 = mo
	e7 = mp
jy:
	zg = m.G1
	if zg == 0 {
		goto jz
	}
	e8 = e6
jA:
	zi = m.G1
	mt = 0
	if base.B2i32(zi == mt)|base.B2i32(mq == mt) != 0 {
		goto jB
	}
	mu = e8
jC:
	hd = mu
ay:
	zl = m.G1
	if zl == 0 {
		goto jD
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	zv = m.G1
	if zv == 1 {
		i = g
		j = c
		k = e5
		l = e4
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 30
		goto a
	}
	ax = mw
	goto ek
jt:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 8
	y3 = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = *(*int32)(unsafe.Add(a, uint32(mn)))
	y5 = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	mo = y4
	mp = y5
	goto ju
jE:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = 0
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = e8
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = e7
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 8
	mw = 0
	goto az
jv:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	mq = zc
	goto jw
jx:
	ze = m.G0
	mr = ze - 16
	m.G0 = mr
	zf = *(*int32)(unsafe.Add(a, _consts[86]))
	e6 = zf
	e7 = mr
	goto jy
jz:
	if e6 == 0 {
		goto jF
	}
	zh = *(*int32)(unsafe.Add(a, _consts[87]))
	if zh == 0 {
		hd = e6
		goto ay
	}
	ms = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ms
	e8 = ms
	goto jA
jF:
	hd = 18708096
	goto ay
jB:
	m.StepsLeft = b - 1
	zj = Fn8864(m, e8)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		goto jE
	}
	mu = zj
	goto jC
jD:
	m.G0 = e7 + 16
	mw = hd
	goto az
el:
	zx = base.B2i32(ax == 0)
	if ax == 0 {
		hf = zx
		goto w
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ax+72))))
	if mx != 0 {
		hf = mx
		goto w
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ax+73))))
	if he != 0 {
		hf = he
		goto w
	}
	hh = he
	e9 = g + 16
	goto I
w:
	hg = hf
	goto em
en:
	m.StepsLeft = b - 1
	zz = Fn3391(m, g, ax)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		i = g
		j = c
		k = ax
		l = hg
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 31
		goto a
	}
	my = zz
	goto eo
ep:
	hi = e9 + 78
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	mz = zC | 8
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(mz)
	hj = hi
	hk = mz
	goto eq
er:
	m.StepsLeft = b - 1
	zE = Fn3096(m, L, aa)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		i = g
		j = c
		k = hj
		l = hk
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 32
		goto a
	}
	mA = zE
	goto es
et:
	zH = *(*int32)(unsafe.Add(a, uint32(c)))
	mB = base.B2i32(zH&31 != 28)
	if mB == 0 {
		goto jG
	}
	mC = c
jH:
	cF = mC
	hl = mB
	goto eu
jG:
	zI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mC = zI
	goto jH
ev:
	switch cF {
	case 0, 10:
		goto J
	default:
	}
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn3397(m, cF, g)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		i = g
		j = c
		k = cF
		l = V
		n = hl
		o = S
		p = H
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 33
		goto a
	}
	goto J
ey:
	mD = *(*int32)(unsafe.Add(a, uint32(K)))
	fa = mD
	bw = base.B2i32(mD&31 != 3)
	goto ez
eA:
	if bw != 0 {
		hx = fa
		cK = V
		fq = bw
		bB = S
		ay = H
		goto L
	}
	hm = f | base.B2i32(fa&8192 == 0)
	if hm != 0 {
		hx = hm
		cK = V
		fq = bw
		bB = S
		ay = H
		goto L
	}
	hn = hm
	goto eB
eC:
	mE = 0
	zP = m.G1
	if zP == 2 {
		goto jI
	}
	fb = K
	mG = mE
jJ:
	zW = m.G1
	if zW == 2 {
		goto jK
	}
	ho = mE
jL:
	z3 = m.G1
	if z3 == 0 {
		goto jM
	}
	cG = mG
jN:
	z5 = m.G1
	if cG != 0 {
		goto jO
	}
	mH = 1
jP:
	if mH != 0 {
		goto jQ
	}
	hq = cG
jR:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(ho == 1) != 0 {
		goto jS
	}
	mK = fb
jT:
	Ad = m.G1
	if Ad == 0 {
		goto jU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	An = m.G1
	if An == 1 {
		i = g
		j = c
		k = hn
		l = V
		n = bw
		o = S
		p = H
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 34
		goto a
	}
	bx = mO
	goto eD
jI:
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS - 8
	zT = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = *(*int32)(unsafe.Add(a, uint32(mF)))
	zV = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	fb = zU
	mG = zV
	goto jJ
aB:
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = mM
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai + 4
	Aj = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = fb
	*(*int32)(unsafe.Add(a, uint32(mN)+4)) = mL
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am + 8
	mO = 0
	goto aA
jK:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 4
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	ho = z2
	goto jL
jM:
	z4 = *(*int32)(unsafe.Add(a, _consts[89]))
	cG = z4
	goto jN
jO:
	mH = z5
	goto jP
jQ:
	z6 = m.G1
	mI = 0
	if base.B2i32(z6 == mI)|base.B2i32(ho == mI) != 0 {
		goto jV
	}
	hp = cG
jW:
	z9 = m.G1
	if z9 == 0 {
		goto jX
	}
jY:
	hq = hp
	goto jR
jV:
	m.StepsLeft = b - 1
	z7 = Fn7938(m, 16912363, 17)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		mL = cG
		mM = 0
		goto aB
	}
	hp = z7
	goto jW
jX:
	*(*int32)(unsafe.Add(a, _consts[89])) = hp
	goto jY
jS:
	m.StepsLeft = b - 1
	Ab = Fn8486(m, fb, hq)
	a = m.M
	b = m.StepsLeft
	mJ = 1
	Ac = m.G1
	if Ac == mJ {
		mL = hq
		mM = mJ
		goto aB
	}
	mK = Ab
	goto jT
jU:
	mO = mK
	goto aA
eE:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fc = base.B2i32(Ap&1 == 0)
	goto eF
eG:
	if fc == 0 {
		goto jZ
	}
	mP = fc
	mQ = H
j0:
	hw = mP
	fn = S
	fo = mQ
	cJ = c + 16
	goto K
j1:
	ht = hs
	by = hr
	goto eH
jZ:
	hr = c + 96
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	if hs != 0 {
		goto j1
	}
	mP = hs
	mQ = hr
	goto j0
eI:
	hu = 0
	As = m.G1
	if As == 2 {
		goto j2
	}
	mS = hu
	mT = hu
j3:
	Az = m.G1
	if Az == 2 {
		goto j4
	}
	mU = hu
j5:
	AG = m.G1
	if AG == 0 {
		goto j6
	}
	fd = mS
	fe = mT
j7:
	AJ = m.G1
	if AJ == 0 {
		goto j8
	}
	ff = fd
j9:
	AL = m.G1
	mX = 0
	if base.B2i32(AL == mX)|base.B2i32(mU == mX) != 0 {
		goto ka
	}
	mY = ff
kb:
	hv = mY
aC:
	AO = m.G1
	if AO == 0 {
		goto kc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	AY = m.G1
	if AY == 1 {
		i = g
		j = c
		k = bx
		l = V
		n = ht
		o = S
		p = by
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 35
		goto a
	}
	aq = m0
	goto eJ
j2:
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av - 8
	Aw = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ax = *(*int32)(unsafe.Add(a, uint32(mR)))
	Ay = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = Ax
	mT = Ay
	goto j3
kd:
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = 0
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT + 4
	AU = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = ff
	*(*int32)(unsafe.Add(a, uint32(mZ)+4)) = fe
	AV = m.G2
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AV))) = AX + 8
	m0 = 0
	goto aD
j4:
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC - 4
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	mU = AF
	goto j5
j6:
	AH = m.G0
	mV = AH - 16
	m.G0 = mV
	AI = *(*int32)(unsafe.Add(a, _consts[86]))
	fd = AI
	fe = mV
	goto j7
j8:
	if fd == 0 {
		goto ke
	}
	AK = *(*int32)(unsafe.Add(a, _consts[87]))
	if AK == 0 {
		hv = fd
		goto aC
	}
	mW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = mW
	ff = mW
	goto j9
ke:
	hv = 18708096
	goto aC
ka:
	m.StepsLeft = b - 1
	AM = Fn8864(m, ff)
	a = m.M
	b = m.StepsLeft
	AN = m.G1
	if AN == 1 {
		goto kd
	}
	mY = AM
	goto kb
kc:
	m.G0 = fe + 16
	m0 = hv
	goto aD
eK:
	if aq == 0 {
		goto aE
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+72))))
	if A0 != 0 {
		goto aE
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+73))))
	if A1 == 0 {
		hw = aq
		fn = S
		fo = by
		cJ = c + 16
		goto K
	}
aE:
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m1 = 0
	bz = m1
	fg = base.B2i32(A2&1 == m1)
	goto eL
eM:
	if fg != 0 {
		bA = bz
		fk = aq
		fl = fg
		fm = by
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	A4 = base.B2i32(fh == 0)
	if fh == 0 {
		bA = bz
		fk = aq
		fl = A4
		fm = fh
		goto o
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	fi = A5
	cH = F + 4
	cI = fh
	goto eN
eO:
	m.StepsLeft = b - 1
	A7 = Fn7463(m, cI, fi, cH)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		i = g
		j = c
		k = bx
		l = bz
		n = fi
		o = cH
		p = cI
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 36
		goto a
	}
	fj = A7
	goto eP
eQ:
	m2 = base.B2i32(fj == 0)
	if fj == 0 {
		bA = bz
		fk = m2
		fl = cH
		fm = cI
		goto o
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m3 = Ba
	m4 = m2
	goto eR
eS:
	m7 = fk
	m8 = bA
	goto eV
eT:
	m6 = bA
	goto eU
eW:
	Bd = *(*int32)(unsafe.Add(a, uint32(cJ+16)))
	fp = Bd
	goto eX
eY:
	m.StepsLeft = b - 1
	Fn7977(m, fp, 1825, bx)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		i = g
		j = c
		k = bx
		l = cJ
		n = fp
		o = fn
		p = fo
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 37
		goto a
	}
	goto eZ
e0:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hy = base.B2i32(Bh&1 == 0)
	goto e1
e2:
	if hy == 0 {
		goto kf
	}
	na = fq
kg:
	bF = cK
	hD = na
	bG = bB
	fB = c + 16
	goto M
kh:
	hA = m9
	bC = hz
	goto e3
kf:
	hz = c + 96
	m9 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if m9 != 0 {
		goto kh
	}
	na = hz
	goto kg
e4:
	hB = 0
	Bk = m.G1
	if Bk == 2 {
		goto ki
	}
	nc = hB
	nd = hB
kj:
	Br = m.G1
	if Br == 2 {
		goto kk
	}
	ne = hB
kl:
	By = m.G1
	if By == 0 {
		goto km
	}
	fr = nc
	fs = nd
kn:
	BB = m.G1
	if BB == 0 {
		goto ko
	}
	ft = fr
kp:
	BD = m.G1
	nh = 0
	if base.B2i32(BD == nh)|base.B2i32(ne == nh) != 0 {
		goto kq
	}
	ni = ft
kr:
	hC = ni
aF:
	BG = m.G1
	if BG == 0 {
		goto ks
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	BQ = m.G1
	if BQ == 1 {
		i = g
		j = c
		k = hA
		l = cK
		n = bC
		o = bB
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 38
		goto a
	}
	ar = nk
	goto e5
ki:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 8
	Bo = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(nb)))
	Bq = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	nc = Bp
	nd = Bq
	goto kj
kt:
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = 0
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 4
	BM = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = ft
	*(*int32)(unsafe.Add(a, uint32(nj)+4)) = fs
	BN = m.G2
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = BP + 8
	nk = 0
	goto aG
kk:
	Bs = m.G2
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = Bu - 4
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	ne = Bx
	goto kl
km:
	Bz = m.G0
	nf = Bz - 16
	m.G0 = nf
	BA = *(*int32)(unsafe.Add(a, _consts[86]))
	fr = BA
	fs = nf
	goto kn
ko:
	if fr == 0 {
		goto ku
	}
	BC = *(*int32)(unsafe.Add(a, _consts[87]))
	if BC == 0 {
		hC = fr
		goto aF
	}
	ng = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = ng
	ft = ng
	goto kp
ku:
	hC = 18708096
	goto aF
kq:
	m.StepsLeft = b - 1
	BE = Fn8864(m, ft)
	a = m.M
	b = m.StepsLeft
	BF = m.G1
	if BF == 1 {
		goto kt
	}
	ni = BE
	goto kr
ks:
	m.G0 = fs + 16
	nk = hC
	goto aG
e6:
	if ar == 0 {
		goto aH
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(ar+72))))
	if BS != 0 {
		goto aH
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+73))))
	if BT == 0 {
		bF = ar
		hD = bC
		bG = bB
		fB = c + 16
		goto M
	}
aH:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	nl = 0
	bD = nl
	fu = base.B2i32(BU&1 == nl)
	goto e7
e8:
	if fu != 0 {
		bE = bD
		fy = ar
		fz = bC
		fA = fu
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bC)))
	BW = base.B2i32(fv == 0)
	if fv == 0 {
		bE = bD
		fy = ar
		fz = fv
		fA = BW
		goto p
	}
	BX = *(*int32)(unsafe.Add(a, uint32(ar)))
	cL = BX
	fw = fv
	cM = F + 4
	goto e9
fa:
	m.StepsLeft = b - 1
	BZ = Fn7463(m, fw, cL, cM)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		i = g
		j = c
		k = bD
		l = cL
		n = fw
		o = cM
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 39
		goto a
	}
	fx = BZ
	goto fb
fc:
	nm = base.B2i32(fx == 0)
	if fx == 0 {
		bE = bD
		fy = cL
		fz = nm
		fA = cM
		goto p
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nn = B2
	no = nm
	goto fd
fe:
	nr = fz
	ns = bE
	goto fh
ff:
	nq = bE
	goto fg
fi:
	bH = *(*int32)(unsafe.Add(a, uint32(fB+20)))
	B5 = base.B2i32(bH == 0)
	if bH == 0 {
		bI = g
		fD = bH
		bJ = bF
		cN = B5
		aH = bG
		bK = ay
		bL = A
		bM = Q
		bN = B
		aI = E
		bO = C
		bP = D
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	nu = base.B2i32(nt == 0)
	if nt == 0 {
		bI = g
		fD = bH
		bJ = bF
		cN = nu
		aH = bG
		bK = ay
		bL = A
		bM = Q
		bN = B
		aI = E
		bO = C
		bP = D
		goto q
	}
	fC = bH
	hE = nu
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn7977(m, fC, 1826, 0)
	a = m.M
	b = m.StepsLeft
	B7 = m.G1
	if B7 == 1 {
		i = g
		j = c
		k = fC
		l = bF
		n = hE
		o = bG
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 40
		goto a
	}
	goto fl
fm:
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hF = base.B2i32(B9&1 == 0)
	goto fn
fo:
	if hF == 0 {
		goto kv
	}
	nw = cN
kw:
	hK = bJ
	hL = nw
	hM = aH
	fO = c + 16
	goto N
kx:
	hH = nv
	bQ = hG
	goto fp
kv:
	hG = c + 96
	nv = *(*int32)(unsafe.Add(a, uint32(hG)))
	if nv != 0 {
		goto kx
	}
	nw = hG
	goto kw
fq:
	hI = 0
	Cc = m.G1
	if Cc == 2 {
		goto ky
	}
	ny = hI
	nz = hI
kz:
	Cj = m.G1
	if Cj == 2 {
		goto kA
	}
	nA = hI
kB:
	Cq = m.G1
	if Cq == 0 {
		goto kC
	}
	fE = ny
	fF = nz
kD:
	Ct = m.G1
	if Ct == 0 {
		goto kE
	}
	fG = fE
kF:
	Cv = m.G1
	nD = 0
	if base.B2i32(Cv == nD)|base.B2i32(nA == nD) != 0 {
		goto kG
	}
	nE = fG
kH:
	hJ = nE
aI:
	Cy = m.G1
	if Cy == 0 {
		goto kI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	CI = m.G1
	if CI == 1 {
		i = bI
		j = c
		k = hH
		l = bJ
		n = bQ
		o = aH
		p = bK
		q = bL
		r = bM
		s = bN
		t = h
		u = aI
		v = bO
		w = f
		x = bP
		y = d
		z = 41
		goto a
	}
	as = nG
	goto fr
ky:
	Cd = m.G2
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cf - 8
	Cg = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(Cg)))
	Ch = *(*int32)(unsafe.Add(a, uint32(nx)))
	Ci = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	ny = Ch
	nz = Ci
	goto kz
kJ:
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = 0
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 4
	CE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = fG
	*(*int32)(unsafe.Add(a, uint32(nF)+4)) = fF
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH + 8
	nG = 0
	goto aJ
kA:
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm - 4
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	nA = Cp
	goto kB
kC:
	Cr = m.G0
	nB = Cr - 16
	m.G0 = nB
	Cs = *(*int32)(unsafe.Add(a, _consts[86]))
	fE = Cs
	fF = nB
	goto kD
kE:
	if fE == 0 {
		goto kK
	}
	Cu = *(*int32)(unsafe.Add(a, _consts[87]))
	if Cu == 0 {
		hJ = fE
		goto aI
	}
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = nC
	fG = nC
	goto kF
kK:
	hJ = 18708096
	goto aI
kG:
	m.StepsLeft = b - 1
	Cw = Fn8864(m, fG)
	a = m.M
	b = m.StepsLeft
	Cx = m.G1
	if Cx == 1 {
		goto kJ
	}
	nE = Cw
	goto kH
kI:
	m.G0 = fF + 16
	nG = hJ
	goto aJ
fs:
	if as == 0 {
		goto aK
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(as+72))))
	if CK != 0 {
		goto aK
	}
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(as+73))))
	if CL == 0 {
		hK = as
		hL = bQ
		hM = aH
		fO = c + 16
		goto N
	}
aK:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	nH = 0
	bR = nH
	fH = base.B2i32(CM&1 == nH)
	goto ft
fu:
	if fH != 0 {
		bS = bR
		fL = as
		fM = bQ
		fN = fH
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	CO = base.B2i32(fI == 0)
	if fI == 0 {
		bS = bR
		fL = as
		fM = fI
		fN = CO
		goto r
	}
	CP = *(*int32)(unsafe.Add(a, uint32(as)))
	cO = CP
	fJ = fI
	cP = F + 4
	goto fv
fw:
	m.StepsLeft = b - 1
	CR = Fn7463(m, fJ, cO, cP)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		i = bI
		j = c
		k = bR
		l = cO
		n = fJ
		o = cP
		p = bK
		q = bL
		r = bM
		s = bN
		t = h
		u = aI
		v = bO
		w = f
		x = bP
		y = d
		z = 42
		goto a
	}
	fK = CR
	goto fx
fy:
	nI = base.B2i32(fK == 0)
	if fK == 0 {
		bS = bR
		fL = cO
		fM = nI
		fN = cP
		goto r
	}
	CU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nJ = CU
	nK = nI
	goto fz
fA:
	nL = bS
	goto fB
fC:
	nM = bS
	goto fD
fE:
	nN = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	if nN != 0 {
		G = bI
		c = nN
		il = fO
		c6 = hK
		fY = hL
		aM = hM
		aN = bK
		aO = bL
		I = bM
		aP = bN
		P = aI
		aQ = bO
		aR = bP
		goto bg
	}
	goto fF
fG:
	m.G0 = F + 16
	m.StepsLeft = b
	return hN
}
func Fn4592(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, iY, iZ, i0, i1, i2, O, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, B, gm, gn, gp, gq, gr, gs, gt, d4, d5, jd, je, jf, jg, jh int32
	var ji, jj, q, jk, jl, ad, d6, gu, d7, gv, gw, jm, aT, gx, jn, bB int32
	var d8, jo, jp, gy, jq, jr, js, jt, gz, ju, gA, jv, bC, d9, gB, jw int32
	var ea, gC, jx, gD, gE, y, D, c, al, bD, F, G, jy, gF, ae, gG int32
	var gH, gI, aU, U, ax, ay, eb, gJ, gK, bE, bF, jz, ec, ed, gL, ee int32
	var ef, jA, eg, eh, gM, ei, ej, ek, el, em, en, eo, jB, gN, jC, jD int32
	var jE, jF, jG, bG, jH, jI, jJ, jK, bH, gO, gP, gQ, jL, jM, jN, jO int32
	var jP, jQ, jR, ep, jS, jT, bI, gR, jU, jV, bJ, bK, eq, jW, gS, jX int32
	var jY, gT, jZ, j0, gU, er, es, j1, gV, j2, gW, j3, j4, gX, gY, gZ int32
	var j5, j6, j7, j8, j9, ka, bL, kb, kc, kd, ke, kf, kg, g0, H, az int32
	var E, r, p, kh, aA, ki, kj, g1, kk, kl, km, bM, kn, ko, kp, t int32
	var kq, g2, am, bN, kr, g3, ks, V, kt, g4, ku, kv, kw, kx, ky, kz int32
	var bO, bP, kA, kB, kC, v, w, x, kD, g5, z, u, kE, kF, kG, bQ int32
	var bR, kH, kI, et, bS, kJ, kK, bT, kL, kM, g6, kN, bU, bV, kO, kP int32
	var g7, bW, kQ, bX, kR, kS, kT, eu, kU, kV, bY, bZ, kW, kX, kY, aB int32
	var g8, b0, kZ, b1, k0, k1, k2, ev, k3, k4, b2, b3, k5, k6, k7, b4 int32
	var g9, b5, k8, b6, k9, ha, af, b7, la, hb, hc, lb, b8, lc, ld, le int32
	var b9, lf, ca, lg, lh, li, aV, hd, lj, lk, ll, cb, he, lm, ln, lo int32
	var hf, hg, an, hh, aW, hi, aC, hj, aD, aX, aE, lp, hk, ag, cc, lq int32
	var hl, lr, W, ls, hm, lt, lu, lv, lw, lx, ly, cd, ce, lz, lA, lB int32
	var aY, aZ, a0, lC, hn, ew, ho, hp, lD, cf, hq, ex, ey, ez, eA, eB int32
	var eC, lE, cg, lF, eD, lG, lH, lI, lJ, lK, a1, lL, lM, lN, lO, lP int32
	var hr, ao, aF, eE, ch, lQ, lR, lS, lT, lU, lV, lW, ci, lX, lY, hs int32
	var cj, lZ, ht, l1, l2, hu, l3, hv, eF, aG, l4, hw, l5, ap, a2, l6 int32
	var l7, ck, l8, hx, l9, ma, hy, mb, mc, md, eG, eH, me, mf, mg, eI int32
	var eJ, eK, eL, eM, eN, mh, mi, mj, mk, ml, mm, a3, mn, mo, mp, mq int32
	var mr, eO, hz, eP, eQ, eR, eS, eT, eU, ms, mt, cl, cm, mu, mv, mw int32
	var eV, hA, cn, co, cp, a4, cq, cr, mx, hB, hC, my, aH, cs, mz, ct int32
	var mA, mB, mC, hD, mD, cu, mE, mF, mG, aq, hE, hF, hG, cv, cw, cx int32
	var cy, mH, hH, mI, mJ, hI, mK, cz, X, a5, mL, mM, mN, mO, hJ, mP int32
	var mQ, cA, cB, mR, eW, mS, mT, mU, hK, a6, hL, ar, hM, eX, hN, a7 int32
	var aI, mV, hO, aJ, as, cC, mW, eY, mX, cD, Y, mY, hP, mZ, m0, m1 int32
	var m2, m3, m4, cE, cF, m5, m6, m7, a8, cG, a9, m8, hQ, cH, hR, hS int32
	var hT, hU, m9, hV, aK, eZ, e0, e1, e2, e3, na, nb, e4, nc, nd, ne int32
	var ah, e5, hW, e6, e7, hX, e8, e9, nf, fa, hY, ng, fb, cI, cJ, nh int32
	var ni, fc, nj, nk, nl, hZ, h0, at, h1, ba, aL, h2, h3, aM, bb, aN int32
	var nm, h4, ai, cK, nn, h5, no, Z, np, h6, nq, nr, ns, nt, nu, nv int32
	var cL, cM, nw, nx, ny, bc, bd, be, nz, h7, fd, h8, h9, nA, fe, ff int32
	var fg, fh, fi, fj, fk, fl, nB, nC, cN, cO, nD, nE, nF, fm, ia, ib int32
	var I, J, K, L, N, nG, ic, id, nH, A, cP, cQ, nI, nJ, nK, nL int32
	var nM, cR, cS, nN, nO, nP, nQ, nR, cT, cU, nS, nT, nU, nV, nW, cV int32
	var cW, nX, nY, nZ, n0, n1, cX, cY, n2, n3, n4, n5, n6, cZ, c0, n7 int32
	var n8, n9, oa, ob, c1, c2, oc, od, oe, of, og, c3, bf, oh, oi, oj int32
	var ok, ol, c4, c5, om, on, oo, fn, ie, fo, fp, fq, fr, fs, ft, op int32
	var oq, c6, c7, or, os, ot, bg, ig, ih, aj, c8, c9, da, db, dc, dd int32
	var de, ou, ov, df, bh, ow, ox, oy, ii, dg, dh, oz, oA, oB, bi, ij int32
	var ik, au, di, dj, dk, dl, dm, dn, do, oC, oD, dp, bj, oE, oF, oG int32
	var oH, dq, dr, oI, oJ, oK, bk, il, im, av, ds, dt, du, dv, dw, dx int32
	var dy, oL, oM, dz, bl, oN, oO, oP, oQ, dA, dB, oR, oS, oT, P, fu int32
	var fv, Q, aO, fw, dC, dD, dE, dF, dG, oU, oV, oW, oX, oY, oZ, o0 int32
	var o1, dH, o2, o3, o4, o5, o6, o7, o8, fx, o9, in, pa, pb, aP, pc int32
	var pd, pe, io, pf, ip, pg, iq, ir, ph, pi, pj, pk, pl, is, pm, pn int32
	var po, pp, pq, fy, pr, dI, ps, pt, pu, it, fz, dJ, pv, pw, px, bm int32
	var aw, aQ, bn, iu, iv, aR, aS, py, iw, dK, ak, pz, ix, pA, aa, pB int32
	var iy, pC, pD, pE, pF, pG, pH, dL, dM, pI, pJ, pK, bo, bp, bq, pL int32
	var iz, fA, iA, iB, iC, fB, fC, fD, fE, fF, fG, fH, pM, pN, dN, dO int32
	var pO, pP, pQ, fI, fJ, fK, br, fL, fM, fN, fO, fP, fQ, fR, pR, dP int32
	var pS, pT, pU, fS, fT, fU, bs, fV, fW, fX, fY, fZ, f0, f1, pV, dQ int32
	var pW, pX, pY, f2, f3, f4, bt, f5, f6, f7, f8, f9, ga, gb, pZ, dR int32
	var p0, p1, p2, bu, iD, bv, ab, dS, dT, dU, dV, dW, dX, dY, p3, p4 int32
	var dZ, p5, d0, p6, p7, p8, p9, qa, bw, qb, qc, qd, qe, qf, bx, R int32
	var iE, iF, iG, qg, qh, qi, qj, qk, ql, qm, iH, qn, qo, by, gc, qp int32
	var qq, d1, iI, qr, iJ, gd, ac, ge, gf, qs, iK, qt, qu, gg, qv, bz int32
	var iL, gh, qw, qx, iM, S, qy, qz, qA, qB, qC, qD, qE, bA, qF, qG int32
	var qH, iN, qI, d2, qJ, gi, gj, qK, qL, qM, gk, iO, iP, d3, iQ, iR int32
	var iS, iT, iU, iV, iW, qN, gl, qO, qP, s, qQ, d, e, f, g, h int32
	var i, j, k, l, n, o, qR, qS, qT, qU, qV, qW, T, qX, qY, qZ int32
	var iX int64
	C = 0
	iY = m.G1
	if iY == 2 {
		goto y
	}
	B = l0
	gm = C
	gn = C
	gp = C
	gq = C
	gr = C
	gs = C
	gt = C
	d4 = C
	d5 = C
z:
	jd = m.G1
	if jd == 2 {
		goto A
	}
	q = C
B:
	jk = m.G1
	if jk == 0 {
		goto C
	}
	y = gm
	D = gn
	c = gp
	al = gq
	bD = gr
	F = gs
	G = gt
D:
	jy = m.G1
	if jy == 0 {
		goto E
	}
	el = al
	em = bD
	en = d4
	eo = d5
F:
	jB = m.G1
	gN = 0
	if base.B2i32(jB == gN)|base.B2i32(q == gN) != 0 {
		goto G
	}
H:
	kf = m.G1
	if kf == 0 {
		goto I
	}
	g0 = D
J:
	H = g0
	az = el
	E = em
	r = en
	p = eo
d:
	kh = m.G1
	if kh != 0 {
		goto K
	}
	aA = H&31 - 4
L:
	ki = m.G1
	if ki == 0 {
		goto M
	}
N:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
P:
	kl = m.G1
	if kl == 0 {
		goto Q
	}
R:
	km = m.G1
	if km == 0 {
		goto S
	}
	bM = B
T:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(q == 2) != 0 {
		goto U
	}
V:
	kp = m.G1
	if kp == 0 {
		goto W
	}
	t = bM
X:
	kq = m.G1
	if kq == 0 {
		goto Y
	}
	am = H
	bN = aA
Z:
	kr = m.G1
	if kr == 0 {
		goto aa
	}
	V = bN
ab:
	kt = m.G1
	if V != 0 {
		goto ac
	}
	g4 = 1
ad:
	if g4 != 0 {
		goto ae
	}
af:
	kx = m.G1
	if kx == 0 {
		goto ag
	}
	bO = E
	bP = G
ah:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(q == 4) != 0 {
		goto ai
	}
aj:
	kC = m.G1
	if kC == 0 {
		goto ak
	}
al:
	v = V
	w = bO
	x = bP
h:
	kD = m.G1
	if kD == 0 {
		goto am
	}
	z = am
	u = F
an:
	kE = m.G1
	if kE == 0 {
		goto ao
	}
	bQ = y
	bR = z
ap:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(q == 5) != 0 {
		goto aq
	}
ar:
	et = bQ
	bS = bR
r:
	kJ = m.G1
	if kJ == 0 {
		goto as
	}
	bT = et
at:
	kL = m.G1
	if kL == 0 {
		goto au
	}
	bU = bT
	bV = bS
av:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(q == 6) != 0 {
		goto aw
	}
ax:
	g7 = bU
	bW = bV
ay:
	kQ = m.G1
	if kQ != 0 {
		goto az
	}
	bX = c + 88
aA:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(q == 7) != 0 {
		goto aB
	}
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bY = t
	bZ = bX
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(q == 8) != 0 {
		goto aF
	}
aG:
	kY = m.G1
	if kY == 0 {
		s = c
		goto b
	}
	aB = bY
	g8 = bZ
	b0 = bW
aH:
	kZ = m.G1
	if kZ == 0 {
		goto aI
	}
	b1 = g8
aJ:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(q == 9) != 0 {
		goto aK
	}
aL:
	k2 = m.G1
	if k2 == 0 {
		goto aM
	}
	b2 = aB
	b3 = b1
aN:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(q == 10) != 0 {
		goto aO
	}
aP:
	k7 = m.G1
	if k7 == 0 {
		s = c
		goto b
	}
	b4 = b2
	g9 = b3
	b5 = b0
aQ:
	k8 = m.G1
	if k8 != 0 {
		goto aR
	}
	b6 = base.B2i32(u&4096 == 0)
aS:
	k9 = m.G1
	if k9 == 0 {
		goto aT
	}
	af = b4
	b7 = b6
aU:
	la = m.G1
	if la == 0 {
		goto aV
	}
	b8 = b7
aW:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(q == 11) != 0 {
		goto aX
	}
aY:
	le = m.G1
	if le == 0 {
		s = c
		goto b
	}
	b9 = b8
i:
	lf = m.G1
	if lf != 0 {
		goto aZ
	}
	ca = c + 76
a0:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(q == 12) != 0 {
		goto a1
	}
a2:
	li = m.G1
	if li == 0 {
		s = c
		goto b
	}
	aV = af
	hd = ca
a3:
	lj = m.G1
	if lj == 0 {
		goto a4
	}
	hf = aV
	hg = hd
	an = b5
	hh = u
	aW = x
a5:
	hi = hf
	aC = hg
	hj = v
	aD = w
	aX = hh
	aE = r
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = m.G1
	if lp == 0 {
		goto a7
	}
	ag = hi
	cc = hj
a8:
	lq = m.G1
	if lq == 0 {
		goto a9
	}
	W = cc
ba:
	ls = m.G1
	if W != 0 {
		goto bb
	}
	hm = 1
bc:
	if hm != 0 {
		goto bd
	}
be:
	lw = m.G1
	if lw == 0 {
		goto bf
	}
	cd = aD
	ce = aE
bg:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(q == 14) != 0 {
		goto bh
	}
bi:
	lB = m.G1
	if lB == 0 {
		goto bj
	}
bk:
	aY = W
	aZ = cd
	a0 = ce
j:
	lC = m.G1
	if lC == 0 {
		goto bl
	}
	ho = aC
	hp = aX
bm:
	lD = m.G1
	if lD == 0 {
		s = c
		goto b
	}
	cf = ag
	hq = ho
	ex = an
	ey = aY
	ez = aZ
	eA = hp
	eB = aW
	eC = a0
bn:
	lE = m.G1
	if lE != 0 {
		goto bo
	}
	cg = c + 76
bp:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(q == 15) != 0 {
		goto bq
	}
br:
	mr = m.G1
	if mr == 0 {
		s = c
		goto b
	}
	eO = cf
	hz = cg
	eP = ex
	eQ = ey
	eR = ez
	eS = eA
	eT = eB
	eU = eC
bs:
	ms = m.G1
	if ms == 0 {
		goto bt
	}
	cl = eO
	cm = hz
bu:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(q == 16) != 0 {
		goto bv
	}
bw:
	mw = m.G1
	if mw == 0 {
		s = c
		goto b
	}
	eV = cl
	hA = cm
	cn = eP
	co = eQ
	cp = eR
	a4 = eS
	cq = eT
	cr = eU
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	aH = eV
	cs = hA
bz:
	mz = m.G1
	if mz == 0 {
		goto bA
	}
	ct = cs
bB:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(q == 17) != 0 {
		goto bC
	}
bD:
	mC = m.G1
	if mC == 0 {
		s = c
		goto b
	}
	hD = ct
bE:
	mD = m.G1
	if mD != 0 {
		goto bF
	}
	cu = c + 76
bG:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(q == 18) != 0 {
		goto bH
	}
bI:
	mG = m.G1
	if mG == 0 {
		s = c
		goto b
	}
	aq = aH
	hE = cu
	hF = cn
	hG = co
	cv = cp
	cw = a4
	cx = cq
	cy = cr
bJ:
	mH = m.G1
	if mH == 0 {
		goto bK
	}
	cz = hE
	X = hF
	a5 = hG
bL:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(q == 19) != 0 {
		goto bM
	}
bN:
	mN = m.G1
	if mN == 0 {
		goto bO
	}
	cA = aq
	cB = cz
bP:
	mR = m.G1
	if mR == 0 {
		goto bQ
	}
	hK = cA
	a6 = a5
	hL = cw
	ar = cx
bR:
	hM = hK
	eX = cB
	hN = cv
	a7 = hL
	aI = cy
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = m.G1
	if mV == 0 {
		goto bT
	}
	aJ = hM
	as = eX
	cC = hN
bU:
	mW = m.G1
	if mW == 0 {
		goto bV
	}
	cD = cC
	Y = a7
bW:
	mY = m.G1
	if Y != 0 {
		goto bX
	}
	hP = 1
bY:
	if hP != 0 {
		goto bZ
	}
b0:
	m2 = m.G1
	if m2 == 0 {
		goto b1
	}
	cE = cD
	cF = aI
b2:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(q == 21) != 0 {
		goto b3
	}
b4:
	m7 = m.G1
	if m7 == 0 {
		goto b5
	}
b6:
	a8 = cE
	cG = Y
	a9 = cF
k:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
	hS = aJ
	hT = as
	hU = cG
b8:
	m9 = m.G1
	if m9 == 0 {
		s = c
		goto b
	}
	hV = hS
	aK = hT
	eZ = a6
	e0 = a8
	e1 = hU
	e2 = ar
	e3 = a9
b9:
	na = m.G1
	if na == 0 {
		goto ca
	}
	e4 = hV
cb:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(q == 22) != 0 {
		goto cc
	}
cd:
	ne = m.G1
	if ne == 0 {
		s = c
		goto b
	}
	ah = e4
	e5 = aK
	hW = X
	e6 = eZ
	e7 = e0
	hX = e1
	e8 = e2
	e9 = e3
ce:
	nf = m.G1
	if nf == 0 {
		goto cf
	}
	cI = hW
	cJ = hX
cg:
	nh = m.G1
	if nh == 0 {
		goto ch
	}
	hZ = ah
	h0 = e5
	at = cI
	h1 = cJ
	ba = e8
ci:
	aL = hZ
	h2 = h0
	h3 = e6
	aM = e7
	bb = h1
	aN = e9
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = m.G1
	if nm == 0 {
		goto ck
	}
	ai = h2
	cK = h3
cl:
	nn = m.G1
	if nn == 0 {
		goto cm
	}
	Z = cK
cn:
	np = m.G1
	if Z != 0 {
		goto co
	}
	h6 = 1
cp:
	if h6 != 0 {
		goto cq
	}
cr:
	nt = m.G1
	if nt == 0 {
		goto cs
	}
	cL = aM
	cM = aN
ct:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(q == 24) != 0 {
		goto cu
	}
cv:
	ny = m.G1
	if ny == 0 {
		goto cw
	}
cx:
	bc = Z
	bd = cL
	be = cM
l:
	nz = m.G1
	if nz == 0 {
		goto cy
	}
	h8 = aL
	h9 = bb
cz:
	nA = m.G1
	if nA == 0 {
		s = c
		goto b
	}
	fe = h8
	ff = ai
	fg = at
	fh = bc
	fi = bd
	fj = h9
	fk = ba
	fl = be
cA:
	nB = m.G1
	if nB == 0 {
		goto cB
	}
	cN = fe
	cO = ff
cC:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(q == 25) != 0 {
		goto cD
	}
cE:
	nF = m.G1
	if nF == 0 {
		s = c
		goto b
	}
	fm = cN
	ia = cO
	ib = fg
	I = fh
	J = fi
	K = fj
	L = fk
	N = fl
cF:
	nG = m.G1
	if nG == 0 {
		goto cG
	}
	A = fm
	cP = ia
	cQ = ib
cH:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(q == 26) != 0 {
		goto cI
	}
cJ:
	nK = m.G1
	if nK == 0 {
		goto cK
	}
	cR = cP
	cS = cQ
cL:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(q == 27) != 0 {
		goto cM
	}
cN:
	nP = m.G1
	if nP == 0 {
		goto cO
	}
	cT = cR
	cU = cS
cP:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(q == 28) != 0 {
		goto cQ
	}
cR:
	nU = m.G1
	if nU == 0 {
		goto cS
	}
	cV = cT
	cW = cU
cT:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(q == 29) != 0 {
		goto cU
	}
cV:
	nZ = m.G1
	if nZ == 0 {
		goto cW
	}
	cX = cV
	cY = cW
cX:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(q == 30) != 0 {
		goto cY
	}
cZ:
	n4 = m.G1
	if n4 == 0 {
		goto c0
	}
	cZ = cX
	c0 = cY
c1:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(q == 31) != 0 {
		goto c2
	}
c3:
	n9 = m.G1
	if n9 == 0 {
		goto c4
	}
	c1 = cZ
	c2 = c0
c5:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(q == 32) != 0 {
		goto c6
	}
c7:
	oe = m.G1
	if oe == 0 {
		goto c8
	}
	c3 = c1
	bf = c2
c9:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(q == 33) != 0 {
		goto da
	}
db:
	oj = m.G1
	if oj == 0 {
		goto dc
	}
	c4 = A
	c5 = c3
dd:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(q == 34) != 0 {
		goto de
	}
df:
	oo = m.G1
	if oo == 0 {
		s = c
		goto b
	}
	fn = c4
	ie = c5
	fo = bf
	fp = I
	fq = J
	fr = K
	fs = L
	ft = N
dg:
	op = m.G1
	if op == 0 {
		goto dh
	}
	c6 = fn
	c7 = ie
di:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(q == 35) != 0 {
		goto dj
	}
dk:
	ot = m.G1
	if ot == 0 {
		s = c
		goto b
	}
	bg = c6
	ig = c7
	ih = fo
	aj = c
	c8 = q
	c9 = fp
	da = fq
	db = fr
	dc = fs
	dd = ft
	de = p
dl:
	ou = m.G1
	if ou == 0 {
		goto dm
	}
	df = ig
	bh = ih
dn:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(c8 == 36) != 0 {
		goto do
	}
dp:
	oy = m.G1
	if oy == 0 {
		goto dq
	}
	dg = bg
	dh = df
dr:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c8 == 37) != 0 {
		goto ds
	}
dt:
	oB = m.G1
	if oB == 0 {
		s = aj
		goto b
	}
	bi = dg
	ij = dh
	ik = bh
	au = aj
	di = c8
	dj = c9
	dk = da
	dl = db
	dm = dc
	dn = dd
	do = de
du:
	oC = m.G1
	if oC == 0 {
		goto dv
	}
	dp = ij
	bj = ik
dw:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(di == 38) != 0 {
		goto dx
	}
dy:
	oG = m.G1
	if oG == 0 {
		goto dz
	}
	dq = bi
	dr = dp
dA:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(di == 39) != 0 {
		goto dB
	}
dC:
	oK = m.G1
	if oK == 0 {
		s = au
		goto b
	}
	bk = dq
	il = dr
	im = bj
	av = au
	ds = di
	dt = dj
	du = dk
	dv = dl
	dw = dm
	dx = dn
	dy = do
dD:
	oL = m.G1
	if oL == 0 {
		goto dE
	}
	dz = il
	bl = im
dF:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(ds == 40) != 0 {
		goto dG
	}
dH:
	oP = m.G1
	if oP == 0 {
		goto dI
	}
	dA = bk
	dB = dz
dJ:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(ds == 41) != 0 {
		goto dK
	}
dL:
	oT = m.G1
	if oT == 0 {
		s = av
		goto b
	}
	P = dA
	fu = dB
	fv = bl
	Q = av
	aO = ds
	fw = dt
	dC = du
	dD = dv
	dE = dw
	dF = dx
	dG = dy
dM:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(aO == 42) != 0 {
		goto dN
	}
	dI = fv
dO:
	ps = m.G1
	if ps == 0 {
		goto dP
	}
	fz = fu
	dJ = fw
dQ:
	pv = m.G1
	if pv == 0 {
		goto dR
	}
	bm = dJ
	aw = dE
dS:
	aQ = fz
	bn = dI
	iu = dC
	iv = dD
	aR = dF
	aS = dG
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = m.G1
	if py == 0 {
		goto dU
	}
	dK = iu
	ak = iv
dV:
	pz = m.G1
	if pz == 0 {
		goto dW
	}
	aa = dK
dX:
	pB = m.G1
	if aa != 0 {
		goto dY
	}
	iy = 1
dZ:
	if iy != 0 {
		goto d0
	}
d1:
	pF = m.G1
	if pF == 0 {
		goto d2
	}
	dL = aR
	dM = aS
d3:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(aO == 44) != 0 {
		goto d4
	}
d5:
	pK = m.G1
	if pK == 0 {
		goto d6
	}
d7:
	bo = aa
	bp = dL
	bq = dM
m:
	pL = m.G1
	if pL == 0 {
		goto d8
	}
	iA = aQ
	iB = bn
d9:
	iC = iA
	fB = iB
	fC = bm
	fD = bo
	fE = ak
	fF = aw
	fG = bp
	fH = bq
ea:
	pM = m.G1
	if pM == 0 {
		goto eb
	}
	dN = P
	dO = iC
ec:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(aO == 45) != 0 {
		goto ed
	}
ee:
	pQ = m.G1
	if pQ == 0 {
		s = Q
		goto b
	}
	fI = dN
	fJ = dO
	fK = fB
	br = Q
	fL = aO
	fM = fC
	fN = fD
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
ef:
	pR = m.G1
	if pR == 0 {
		goto eg
	}
	dP = fI
eh:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(fL == 46) != 0 {
		goto ei
	}
ej:
	pU = m.G1
	if pU == 0 {
		goto ek
	}
	fS = dP
	fT = fJ
	fU = fK
	bs = br
	fV = fL
	fW = fM
	fX = fN
	fY = fO
	fZ = fP
	f0 = fQ
	f1 = fR
el:
	pV = m.G1
	if pV == 0 {
		goto em
	}
	dQ = fS
en:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(fV == 47) != 0 {
		goto eo
	}
ep:
	pY = m.G1
	if pY == 0 {
		goto eq
	}
	f2 = dQ
	f3 = fT
	f4 = fU
	bt = bs
	f5 = fV
	f6 = fW
	f7 = fX
	f8 = fY
	f9 = fZ
	ga = f0
	gb = f1
er:
	pZ = m.G1
	if pZ == 0 {
		goto es
	}
	dR = f2
et:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(f5 == 48) != 0 {
		goto eu
	}
ev:
	p2 = m.G1
	if p2 == 0 {
		goto ew
	}
	bu = dR
	iD = f3
	bv = f4
	ab = bt
	dS = f5
	dT = f6
	dU = f7
	dV = f8
	dW = f9
	dX = ga
	dY = gb
ex:
	p3 = m.G1
	if p3 == 0 {
		goto ey
	}
	dZ = iD
ez:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(dS == 49) != 0 {
		goto eA
	}
	d2 = dZ
eB:
	qJ = m.G1
	if qJ == 0 {
		goto eC
	}
	gj = bu
eD:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(dS == 50) != 0 {
		goto eE
	}
eF:
	qM = m.G1
	if qM == 0 {
		goto eG
	}
	gk = gj
	iO = d2
	iP = bv
	d3 = ab
	iQ = dS
	iR = dT
	iS = dU
	iT = dV
	iU = dW
	iV = dX
	iW = dY
eH:
	qN = m.G1
	if qN != 0 {
		goto eI
	}
	gl = d3 + 76
eJ:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(iQ == 51) != 0 {
		goto eK
	}
eL:
	s = d3
b:
	qQ = m.G1
	if qQ == 0 {
		goto eM
	}
eN:
	m.StepsLeft = b
	return
y:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 40
	i2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	i9 = *(*int32)(unsafe.Add(a, uint32(O)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(O)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(O)+36))
	jc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = i3
	gm = jc
	gn = i4
	gp = i5
	gq = i6
	gr = i7
	gs = i8
	gt = i9
	d4 = ja
	d5 = jb
	goto z
a:
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = o
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 4
	qW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = n
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 40
	m.StepsLeft = b
	return
A:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	q = jj
	goto B
C:
	jl = m.G0
	ad = jl - 96
	m.G0 = ad
	d6 = 0
	gu = *(*int32)(unsafe.Add(a, _consts[85]))
	if gu == d6 {
		goto eO
	}
	aT = gu
eP:
	gx = aT + 156
	if aT != 0 {
		goto eQ
	}
eR:
	bB = aT
	d8 = gx
s:
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if jo == 1 {
		goto eS
	}
eT:
	if bB == 0 {
		goto eU
	}
	gz = bB + 328
eV:
	ju = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = ju
eW:
	bC = d8
	d9 = gA
eX:
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = d9
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = bC
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gB != 0 {
		goto eY
	}
	ea = 0
eZ:
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(ad)+85)) = uint16(gC)
	*(*uint8)(unsafe.Add(a, uint32(ad)+87)) = uint8(gC)
	jx = ea & 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+84)) = uint8(jx)
	gD = *(*int32)(unsafe.Add(a, uint32(B)))
	gE = gD & 31
	y = ea
	D = gD
	c = ad
	al = gE
	bD = gE - 9
	F = bC
	G = d9
	goto D
e0:
	jv = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	bC = gx
	d9 = jv
	goto eX
eO:
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = d7
	gv = 156
	if d7 == 0 {
		bB = d6
		d8 = gv
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d7+28)))
	if gw == 0 {
		bB = d6
		d8 = gv
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(gw+12)))
	aT = jm
	goto eP
eQ:
	jn = *(*int32)(unsafe.Add(a, _consts[91]))
	if jn == 0 {
		goto e0
	}
	goto eR
eS:
	jp = *(*int32)(unsafe.Add(a, _consts[92]))
	gy = jp + 616
	jq = *(*int32)(unsafe.Add(a, uint32(gy)))
	if jq != 0 {
		gz = gy
		goto eV
	}
	goto eT
eU:
	jr = *(*int32)(unsafe.Add(a, _consts[92]))
	js = *(*int32)(unsafe.Add(a, uint32(jr+32)))
	jt = *(*int32)(unsafe.Add(a, uint32(js+328)))
	gA = jt
	goto eW
eY:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(gB+8))))
	ea = jw
	goto eZ
E:
	switch bD {
	case 0, 3:
		H = D
		az = al
		E = bD
		r = d4
		p = d5
		goto d
	default:
	}
	gF = 0
	ae = base.B2i32(B == gF) | base.B2i32(B&3 != gF)
	if ae != 0 {
		goto e1
	}
	aU = al
e2:
	U = base.B2i32(uint32(aU) < 4)
	if uint32(aU) < 4 {
		H = D
		az = al
		E = aU
		r = ae
		p = U
		goto d
	}
	ax = base.B2i32(aU != 26)
	if ax == 0 {
		goto e3
	}
	if ae != 0 {
		bE = ax
		bF = U
		goto f
	}
	if al != 26 {
		bE = ax
		bF = U
		goto f
	}
	if D&127002 == 53274 {
		bE = ax
		bF = U
		goto f
	}
	if D&131072 != 0 {
		goto e4
	}
	gK = 1610612736
e5:
	ec = ax
	ed = U
	gL = gK
e6:
	ee = gL & 67633151
	if ee != 0 {
		ei = ee
		ej = ec
		ek = ed
		goto n
	}
	H = D
	az = ee
	E = ec
	r = ae
	p = ed
	goto d
n:
	el = ei
	em = ej
	en = ae
	eo = ek
	goto F
t:
	gM = base.B2i32(eh&67633151 == 0)
	if eh&67633151 == 0 {
		H = D
		az = gM
		E = eg
		r = ae
		p = U
		goto d
	}
	ei = gM
	ej = eg
	ek = U
	goto n
o:
	jA = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eg = ef
	eh = jA
	goto t
f:
	jz = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ec = bE
	ed = bF
	gL = jz
	goto e6
e1:
	gG = base.I32_rotl(B, int32(31))
	gH = base.B2i32(5 < uint32(gG))
	if gH == 0 {
		goto e7
	}
e8:
	aU = B&1 | 20
	goto e2
e7:
	gI = int32(1) << (uint(gG) % 32) & 43
	if gI != 0 {
		bE = gI
		bF = gH
		goto f
	}
	goto e8
e3:
	if ae != 0 {
		ef = ax
		goto o
	}
	ay = base.B2i32(D&127007 != 53274)
	if ay == 0 {
		goto e9
	}
	if al != 26 {
		ef = ay
		goto o
	}
	if D&127002 == 53274 {
		ef = ay
		goto o
	}
	if D&131072 != 0 {
		goto fa
	}
	gJ = 1610612736
fb:
	eg = ay
	eh = gJ
	goto t
e9:
	eb = D & 131072
	if eb != 0 {
		ei = eb
		ej = ay
		ek = U
		goto n
	}
	H = D
	az = eb
	E = ay
	r = ae
	p = U
	goto d
fa:
	gJ = 1879048193
	goto fb
e4:
	gK = 1879048193
	goto e5
G:
	jC = m.G1
	if jC == 2 {
		goto fc
	}
	bH = B
	gO = C
	gP = C
	gQ = C
fd:
	jL = m.G1
	if jL == 2 {
		goto fe
	}
	ep = C
ff:
	jS = m.G1
	if jS == 0 {
		goto fg
	}
	bJ = gO
	bK = gP
	eq = gQ
fh:
	jW = m.G1
	gS = 0
	if base.B2i32(jW == gS)|base.B2i32(ep == gS) != 0 {
		goto fi
	}
	gT = bH
fj:
	jZ = m.G1
	if jZ == 0 {
		goto fk
	}
	er = gT
	es = bK
fl:
	j1 = m.G1
	if es != 0 {
		goto fm
	}
	gV = 1
fn:
	if gV != 0 {
		goto fo
	}
fp:
	j4 = m.G1
	if j4 == 0 {
		goto fq
	}
u:
	ke = m.G1
	if ke == 1 {
		d = B
		e = y
		f = D
		g = c
		h = el
		i = em
		j = F
		k = G
		l = en
		n = eo
		o = 0
		goto a
	}
	goto H
fc:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 16
	jG = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(bG)))
	jI = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = jH
	gO = jK
	gP = jI
	gQ = jJ
	goto fd
v:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = gZ
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = eq
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	goto u
fe:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	ep = jR
	goto ff
fg:
	jT = m.G0
	bI = jT - 16
	m.G0 = bI
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = gR
	jU = *(*int32)(unsafe.Add(a, _consts[85]))
	if jU != gR {
	}
	jV = *(*int32)(unsafe.Add(a, _consts[93]))
	bJ = bI
	bK = jV
	eq = bI + 12
	goto fh
fi:
	m.StepsLeft = b - 1
	jX = Fn7463(m, bK, bH, eq)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		gX = bH
		gY = bK
		gZ = 0
		goto v
	}
	gT = jX
	goto fj
fk:
	j0 = *(*int32)(unsafe.Add(a, _consts[85]))
	if j0 != 0 {
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	er = gU
	es = base.B2i32(gU == 0)
	goto fl
fm:
	gV = j1
	goto fn
fo:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(ep == 1) != 0 {
		goto fr
	}
fs:
	goto fp
fr:
	m.StepsLeft = b - 1
	Fn4510(m, er)
	a = m.M
	b = m.StepsLeft
	gW = 1
	j3 = m.G1
	if j3 == gW {
		gX = er
		gY = es
		gZ = gW
		goto v
	}
	goto fs
fq:
	m.G0 = bJ + 16
	goto u
I:
	kg = *(*int32)(unsafe.Add(a, uint32(B)))
	g0 = kg
	goto J
K:
	aA = az
	goto L
M:
	switch aA {
	case 0, 6:
		s = c
		goto b
	default:
		t = B
		goto X
	case 13, 17:
	case 22:
		gk = B
		iO = y
		iP = H
		d3 = c
		iQ = q
		iR = aA
		iS = E
		iT = F
		iU = G
		iV = r
		iW = p
		goto eH
	case 23:
		goto R
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4012(m, 16797898, 0)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	kk = m.G1
	if kk == g1 {
		d = B
		e = y
		f = H
		g = c
		h = aA
		i = E
		j = F
		k = G
		l = r
		n = p
		o = g1
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 27
	bM = c - -64
	goto T
U:
	m.StepsLeft = b - 1
	Fn4012(m, 16781922, bM)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		d = bM
		e = y
		f = H
		g = c
		h = aA
		i = E
		j = F
		k = G
		l = r
		n = p
		o = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	am = g2
	bN = base.B2i32(g2 == 0)
	goto Z
aa:
	if bN != 0 {
		v = bN
		w = E
		x = G
		goto h
	}
	g3 = am & 3
	if g3 != 0 {
		v = g3
		w = E
		x = G
		goto h
	}
	ks = *(*int32)(unsafe.Add(a, uint32(F)))
	V = ks
	goto ab
ac:
	g4 = kt
	goto ad
ae:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(q == 3) != 0 {
		goto ft
	}
fu:
	kw = m.G1
	if kw == 0 {
		v = V
		w = E
		x = G
		goto h
	}
	goto af
ft:
	m.StepsLeft = b - 1
	Fn4511(m, G, am)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		d = t
		e = y
		f = am
		g = c
		h = V
		i = E
		j = F
		k = G
		l = r
		n = p
		o = 3
		goto a
	}
	goto fu
ag:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(V+4)))
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	bO = kz
	bP = ky
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32, int32))(m, am, bO)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		d = t
		e = y
		f = am
		g = c
		h = V
		i = bO
		j = F
		k = bP
		l = r
		n = p
		o = 4
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	goto al
am:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	z = g5 & 31
	u = g5
	goto an
ao:
	switch z {
	case 0:
		fS = t
		fT = y
		fU = z
		bs = c
		fV = q
		fW = v
		fX = w
		fY = u
		fZ = x
		f0 = r
		f1 = p
		goto el
	case 1:
		ah = t
		e5 = y
		hW = z
		e6 = v
		e7 = w
		hX = u
		e8 = x
		e9 = r
		goto ce
	case 2:
	case 3:
		et = y
		bS = z
		goto r
	default:
		bu = t
		iD = y
		bv = z
		ab = c
		dS = q
		dT = v
		dU = w
		dV = u
		dW = x
		dX = r
		dY = p
		goto ex
	case 5:
		eV = t
		hA = y
		cn = z
		co = v
		cp = w
		a4 = u
		cq = x
		cr = r
		goto bx
	case 6:
		fn = t
		ie = y
		fo = z
		fp = v
		fq = w
		fr = u
		fs = x
		ft = r
		goto dg
	case 7:
		b4 = t
		g9 = y
		b5 = z
		goto aQ
	case 8:
		cf = t
		hq = y
		ex = z
		ey = v
		ez = w
		eA = u
		eB = x
		eC = r
		goto bn
	case 9:
		P = t
		fu = y
		fv = z
		Q = c
		aO = q
		fw = v
		dC = w
		dD = u
		dE = x
		dF = r
		dG = p
		goto dM
	case 11:
		fm = t
		ia = y
		ib = z
		I = v
		J = w
		K = u
		L = x
		N = r
		goto cF
	case 12:
		aq = t
		hE = y
		hF = z
		hG = v
		cv = w
		cw = u
		cx = x
		cy = r
		goto bJ
	case 13:
		bg = t
		ig = y
		ih = z
		aj = c
		c8 = q
		c9 = v
		da = w
		db = u
		dc = x
		dd = r
		de = p
		goto dl
	case 14:
		bk = t
		il = y
		im = z
		av = c
		ds = q
		dt = v
		du = w
		dv = u
		dw = x
		dx = r
		dy = p
		goto dD
	case 15:
		bi = t
		ij = y
		ik = z
		au = c
		di = q
		dj = v
		dk = w
		dl = u
		dm = x
		dn = r
		do = p
		goto du
	case 20:
		eO = t
		hz = y
		eP = z
		eQ = v
		eR = w
		eS = u
		eT = x
		eU = r
		goto bs
	case 28:
		aB = t
		g8 = y
		b0 = z
		goto aH
	case 29:
		f2 = t
		f3 = y
		f4 = z
		bt = c
		f5 = q
		f6 = v
		f7 = w
		f8 = u
		f9 = x
		ga = r
		gb = p
		goto er
	case 30:
		fI = t
		fJ = y
		fK = z
		br = c
		fL = q
		fM = v
		fN = w
		fO = u
		fP = x
		fQ = r
		fR = p
		goto ef
	}
	kF = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		et = kF
		bS = z
		goto r
	}
	kG = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bQ = c + 76
	bR = kG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4512(m, bQ, bR)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		d = t
		e = bQ
		f = bR
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 5
		goto a
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 76
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(t+94))))
	bT = base.B2i32(kK&32 == 0)
	goto at
au:
	if bT != 0 {
		g7 = bT
		bW = bS
		goto ay
	}
	kM = *(*int32)(unsafe.Add(a, uint32(t)))
	if kM&65536 != 0 {
		goto fv
	}
	g6 = 96
fw:
	kN = *(*int32)(unsafe.Add(a, uint32(g6+t)))
	bU = c + 76
	bV = kN
	goto av
fv:
	g6 = 104
	goto fw
aw:
	m.StepsLeft = b - 1
	Fn4512(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		d = t
		e = bU
		f = bV
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 6
		goto a
	}
	goto ax
az:
	bX = g7
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3392(m, t, 2554, bX)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d = t
		e = bX
		f = bW
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 7
		goto a
	}
	goto aC
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if eu == 0 {
		s = c
		goto b
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(eu+73))))
	if kU != 1 {
		s = c
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(eu)))
	bY = kV
	bZ = c + 76
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4512(m, bZ, bY)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		d = bY
		e = bZ
		f = bW
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 8
		goto a
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 76
	b1 = c + 88
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3392(m, aB, 2555, b1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		d = aB
		e = b1
		f = b0
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 9
		goto a
	}
	goto aL
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	if ev == 0 {
		s = c
		goto b
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+73))))
	if k3 != 1 {
		s = c
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ev)))
	b2 = k4
	b3 = c + 76
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4512(m, b3, b2)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		d = b2
		e = b3
		f = b0
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 10
		goto a
	}
	goto aP
aR:
	b6 = g9
	goto aS
aT:
	if b6 != 0 {
		aV = b4
		hd = b6
		goto a3
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	af = ha
	b7 = base.B2i32(ha == 0)
	goto aU
aV:
	if b7 != 0 {
		b9 = b7
		goto i
	}
	hb = af & 3
	if hb != 0 {
		b9 = hb
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	lb = base.B2i32(hc&31 != 7)
	if hc&31 != 7 {
		b9 = lb
		goto i
	}
	b8 = c + 76
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4512(m, b8, af)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		d = af
		e = b8
		f = b5
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 11
		goto a
	}
	goto aY
aZ:
	ca = b9
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4514(m, ca, af)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		d = af
		e = ca
		f = b5
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 12
		goto a
	}
	goto a2
a4:
	if u&8192 != 0 {
		goto fx
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	ll = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	cb = lk
	he = ll
fy:
	lm = base.B2i32(cb <= 0)
	if cb <= 0 {
		s = c
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hf = lm
	hg = he
	an = lo
	hh = cb
	aW = ln
	goto a5
fx:
	cb = int32(uint32(u)>>15) & 127
	he = aV + 12
	goto fy
a7:
	hk = *(*int32)(unsafe.Add(a, uint32(aC)))
	ag = hk
	cc = base.B2i32(hk == 0)
	goto a8
a9:
	if cc != 0 {
		aY = cc
		aZ = aD
		a0 = aE
		goto j
	}
	hl = ag & 3
	if hl != 0 {
		aY = hl
		aZ = aD
		a0 = aE
		goto j
	}
	lr = *(*int32)(unsafe.Add(a, uint32(an)))
	W = lr
	goto ba
bb:
	hm = ls
	goto bc
bd:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(q == 13) != 0 {
		goto fz
	}
fA:
	lv = m.G1
	if lv == 0 {
		aY = W
		aZ = aD
		a0 = aE
		goto j
	}
	goto be
fz:
	m.StepsLeft = b - 1
	Fn4511(m, aW, ag)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		d = ag
		e = aC
		f = an
		g = c
		h = W
		i = aD
		j = aX
		k = aW
		l = aE
		n = p
		o = 13
		goto a
	}
	goto fA
bf:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(W+4)))
	ly = *(*int32)(unsafe.Add(a, uint32(W)))
	cd = ly
	ce = lx
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[ce].(func(*base.Module, int32, int32))(m, ag, cd)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		d = ag
		e = aC
		f = an
		g = c
		h = W
		i = cd
		j = aX
		k = aW
		l = ce
		n = p
		o = 14
		goto a
	}
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(an))) = W
	goto bk
bl:
	hn = aC + 4
	ew = aX - 1
	if ew != 0 {
		hi = ag
		aC = hn
		hj = aY
		aD = aZ
		aX = ew
		aE = a0
		goto a6
	}
	ho = hn
	hp = ew
	goto bm
bo:
	cg = hq
	goto bp
bq:
	eD = 0
	lG = m.G1
	if lG == 2 {
		goto fB
	}
	hr = eD
	ao = cg
	aF = cf
	eE = eD
	ch = C
fC:
	lQ = m.G1
	if lQ == 2 {
		goto fD
	}
	ci = eD
fE:
	lX = m.G1
	if lX == 0 {
		goto fF
	}
	cj = hr
fG:
	lZ = m.G1
	ht = 0
	if base.B2i32(lZ == ht)|base.B2i32(ci == ht) != 0 {
		goto fH
	}
	hu = cj
fI:
	l3 = m.G1
	if l3 == 0 {
		goto fJ
	}
	eF = hu
	aG = aF
fK:
	l4 = m.G1
	if l4 == 0 {
		goto fL
	}
	ap = eF
	a2 = eE
fM:
	l6 = m.G1
	if l6 == 0 {
		goto fN
	}
	ck = ao
fO:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(ci == 1) != 0 {
		goto fP
	}
fQ:
	ma = m.G1
	if ma == 0 {
		goto e
	}
	hy = ck
fR:
	mb = m.G1
	if mb == 0 {
		goto fS
	}
	eG = hy
	eH = ch
fT:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(ci == 2) != 0 {
		goto fU
	}
fV:
	mg = m.G1
	if mg == 0 {
		goto fW
	}
e:
	mq = m.G1
	if mq == 1 {
		d = cf
		e = cg
		f = ex
		g = c
		h = ey
		i = ez
		j = eA
		k = eB
		l = eC
		n = p
		o = 15
		goto a
	}
	goto br
fB:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 20
	lK = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(a1)))
	lM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hr = lP
	ao = lL
	aF = lO
	eE = lM
	ch = lN
	goto fC
p:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = eN
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = eJ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = eM
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 20
	goto e
fD:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	ci = lW
	goto fE
fF:
	lY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if lY<<7>>31&6 != 0 {
		goto fX
	}
	hs = 2563
fY:
	cj = hs
	goto fG
fX:
	hs = 2562
	goto fY
fH:
	m.StepsLeft = b - 1
	l1 = Fn4732(m, aF, cj, ao)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		eI = cj
		eJ = ao
		eK = aF
		eL = eE
		eM = ch
		eN = 0
		goto p
	}
	hu = l1
	goto fI
fJ:
	hv = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	eF = base.B2i32(hv == 0)
	aG = hv
	goto fK
fL:
	if eF != 0 {
		goto e
	}
	if aG&3 != 0 {
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(hw)))
	ap = l5
	a2 = hw
	goto fM
fN:
	if ap != 0 {
		hy = ao
		goto fR
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ck = l7
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn4511(m, ck, aG)
	a = m.M
	b = m.StepsLeft
	hx = 1
	l9 = m.G1
	if l9 == hx {
		eI = ap
		eJ = ck
		eK = aG
		eL = a2
		eM = ch
		eN = hx
		goto p
	}
	goto fQ
fS:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	md = *(*int32)(unsafe.Add(a, uint32(ap)))
	eG = md
	eH = mc
	goto fT
fU:
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32, int32))(m, aG, eG)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		eI = ap
		eJ = eG
		eK = aG
		eL = a2
		eM = eH
		eN = 2
		goto p
	}
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ap
	goto e
bt:
	mt = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	cl = mt
	cm = c + 76
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4512(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		d = cl
		e = cm
		f = eP
		g = c
		h = eQ
		i = eR
		j = eS
		k = eT
		l = eU
		n = p
		o = 16
		goto a
	}
	goto bw
by:
	hB = 12288
	if a4&hB != hB {
		s = c
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+1)))
	aH = hC
	cs = my & 32
	goto bz
bA:
	if cs != 0 {
		hD = cs
		goto bE
	}
	ct = c + 76
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4514(m, ct, aH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		d = aH
		e = ct
		f = cn
		g = c
		h = co
		i = cp
		j = a4
		k = cq
		l = cr
		n = p
		o = 17
		goto a
	}
	goto bD
bF:
	cu = hD
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4512(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		d = aH
		e = cu
		f = cn
		g = c
		h = co
		i = cp
		j = a4
		k = cq
		l = cr
		n = p
		o = 18
		goto a
	}
	goto bI
bK:
	hH = aq + 20
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if mI&1 == 0 {
		goto fZ
	}
	hI = hH
f0:
	mK = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	cz = c + 76
	X = hI
	a5 = mK
	goto bL
fZ:
	mJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = mJ
	goto f0
bM:
	m.StepsLeft = b - 1
	Fn4512(m, cz, a5)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		d = aq
		e = cz
		f = X
		g = c
		h = a5
		i = cv
		j = cw
		k = cx
		l = cy
		n = p
		o = 19
		goto a
	}
	goto bN
bO:
	if X == 0 {
		s = c
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	hJ = mO & -2
	mP = *(*int32)(unsafe.Add(a, uint32(hJ+4)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ+61))))
	cA = base.B2i32(mQ&64 == 0)
	cB = mP
	goto bP
bQ:
	if cA != 0 {
		hV = cA
		aK = cB
		eZ = a5
		e0 = cv
		e1 = cw
		e2 = cx
		e3 = cy
		goto b9
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cB)))
	mS = base.B2i32(eW == -1)
	if eW == -1 {
		s = c
		goto b
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hK = mS
	a6 = mU
	hL = eW
	ar = mT
	goto bR
bT:
	hO = *(*int32)(unsafe.Add(a, uint32(X+a7)))
	aJ = eX
	as = hO
	cC = base.B2i32(hO == 0)
	goto bU
bV:
	if cC != 0 {
		a8 = cC
		cG = a7
		a9 = aI
		goto k
	}
	eY = as & 3
	if eY != 0 {
		a8 = eY
		cG = a7
		a9 = aI
		goto k
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ar)))
	cD = eY
	Y = mX
	goto bW
bX:
	hP = mY
	goto bY
bZ:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(q == 20) != 0 {
		goto f1
	}
f2:
	m1 = m.G1
	if m1 == 0 {
		a8 = cD
		cG = Y
		a9 = aI
		goto k
	}
	goto b0
f1:
	m.StepsLeft = b - 1
	Fn4511(m, a6, as)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		d = aJ
		e = as
		f = X
		g = c
		h = a6
		i = cD
		j = Y
		k = ar
		l = aI
		n = p
		o = 20
		goto a
	}
	goto f2
b1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	m4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	cE = m4
	cF = m3
	goto b2
b3:
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32, int32))(m, as, cE)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		d = aJ
		e = as
		f = X
		g = c
		h = a6
		i = cE
		j = Y
		k = ar
		l = cF
		n = p
		o = 21
		goto a
	}
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(ar))) = Y
	goto b6
b7:
	hQ = aJ + 4
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hR = base.B2i32(cH != -1)
	if cH != -1 {
		hM = hR
		eX = hQ
		hN = a8
		a7 = cH
		aI = a9
		goto bS
	}
	hS = hR
	hT = hQ
	hU = cH
	goto b8
ca:
	nb = base.B2i32(aK == 0)
	if aK == 0 {
		s = c
		goto b
	}
	e4 = nb
	goto cb
cc:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		d = e4
		e = aK
		f = X
		g = c
		h = eZ
		i = e0
		j = e1
		k = e2
		l = e3
		n = p
		o = 22
		goto a
	}
	goto cd
cf:
	if ah == 0 {
		goto g
	}
	if ah&3 != 0 {
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fa&31 != 26 {
		goto g
	}
	if fa&127002 == 53274 {
		goto g
	}
	if fa&131072 != 0 {
		goto f3
	}
	hY = 1610612736
f4:
	fb = hY
f5:
	cI = fb & 1610612736
	cJ = fb
	goto cg
g:
	ng = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	fb = ng
	goto f5
f3:
	hY = 1879048193
	goto f4
ch:
	if cI != 0 {
		fe = ah
		ff = e5
		fg = cI
		fh = e6
		fi = e7
		fj = cJ
		fk = e8
		fl = e9
		goto cA
	}
	ni = *(*int32)(unsafe.Add(a, _consts[94]))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ni+cJ&524287*20+16))))
	nj = base.B2i32(fc == 0)
	if fc == 0 {
		s = c
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hZ = ah + 12
	h0 = nj
	at = nl
	h1 = fc
	ba = nk
	goto ci
ck:
	h4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = h4
	cK = base.B2i32(h4 == 0)
	goto cl
cm:
	if cK != 0 {
		bc = cK
		bd = aM
		be = aN
		goto l
	}
	h5 = ai & 3
	if h5 != 0 {
		bc = h5
		bd = aM
		be = aN
		goto l
	}
	no = *(*int32)(unsafe.Add(a, uint32(at)))
	Z = no
	goto cn
co:
	h6 = np
	goto cp
cq:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(q == 23) != 0 {
		goto f6
	}
f7:
	ns = m.G1
	if ns == 0 {
		bc = Z
		bd = aM
		be = aN
		goto l
	}
	goto cr
f6:
	m.StepsLeft = b - 1
	Fn4511(m, ba, ai)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		d = aL
		e = ai
		f = at
		g = c
		h = Z
		i = aM
		j = bb
		k = ba
		l = aN
		n = p
		o = 23
		goto a
	}
	goto f7
cs:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	nv = *(*int32)(unsafe.Add(a, uint32(Z)))
	cL = nv
	cM = nu
	goto ct
cu:
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, ai, cL)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		d = aL
		e = ai
		f = at
		g = c
		h = Z
		i = cL
		j = bb
		k = ba
		l = cM
		n = p
		o = 24
		goto a
	}
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(at))) = Z
	goto cx
cy:
	h7 = aL + 4
	fd = bb - 1
	if fd != 0 {
		aL = h7
		h2 = ai
		h3 = bc
		aM = bd
		bb = fd
		aN = be
		goto cj
	}
	h8 = h7
	h9 = fd
	goto cz
cB:
	if ff&1 != 0 {
		s = c
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	cN = nC
	cO = c + 76
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4512(m, cO, cN)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		d = cN
		e = cO
		f = fg
		g = c
		h = fh
		i = fi
		j = fj
		k = fk
		l = fl
		n = p
		o = 25
		goto a
	}
	goto cE
cG:
	ic = fm + 12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if id == 0 {
		s = c
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(id)))
	A = ic
	cP = nH
	cQ = c + 76
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4512(m, cQ, cP)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		d = A
		e = cP
		f = cQ
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 26
		goto a
	}
	goto cJ
cK:
	nL = *(*int32)(unsafe.Add(a, uint32(A)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL+24)))
	cR = c + 76
	cS = nM
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4512(m, cR, cS)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		d = A
		e = cR
		f = cS
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 27
		goto a
	}
	goto cN
cO:
	nQ = *(*int32)(unsafe.Add(a, uint32(A)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ - -64)))
	cT = c + 76
	cU = nR
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4512(m, cT, cU)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		d = A
		e = cT
		f = cU
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 28
		goto a
	}
	goto cR
cS:
	nV = *(*int32)(unsafe.Add(a, uint32(A)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV+108)))
	cV = c + 76
	cW = nW
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn4512(m, cV, cW)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		d = A
		e = cV
		f = cW
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 29
		goto a
	}
	goto cV
cW:
	n0 = *(*int32)(unsafe.Add(a, uint32(A)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0+120)))
	cX = c + 76
	cY = n1
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4512(m, cX, cY)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		d = A
		e = cX
		f = cY
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 30
		goto a
	}
	goto cZ
c0:
	n5 = *(*int32)(unsafe.Add(a, uint32(A)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5+80)))
	cZ = c + 76
	c0 = n6
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn4512(m, cZ, c0)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		d = A
		e = cZ
		f = c0
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 31
		goto a
	}
	goto c3
c4:
	oa = *(*int32)(unsafe.Add(a, uint32(A)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa+124)))
	c1 = c + 76
	c2 = ob
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4512(m, c1, c2)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		d = A
		e = c1
		f = c2
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 32
		goto a
	}
	goto c7
c8:
	of = *(*int32)(unsafe.Add(a, uint32(A)))
	og = *(*int32)(unsafe.Add(a, uint32(of+128)))
	c3 = c + 76
	bf = og
	goto c9
da:
	m.StepsLeft = b - 1
	Fn4512(m, c3, bf)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		d = A
		e = c3
		f = bf
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 33
		goto a
	}
	goto db
dc:
	ok = *(*int32)(unsafe.Add(a, uint32(A)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok+144)))
	c4 = ol
	c5 = c + 76
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4512(m, c5, c4)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		d = c4
		e = c5
		f = bf
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 34
		goto a
	}
	goto df
dh:
	oq = *(*int32)(unsafe.Add(a, uint32(fn+12)))
	c6 = oq
	c7 = c + 76
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4512(m, c7, c6)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		d = c6
		e = c7
		f = fo
		g = c
		h = fp
		i = fq
		j = fr
		k = fs
		l = ft
		n = p
		o = 35
		goto a
	}
	goto dk
dm:
	ov = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	df = aj + 76
	bh = ov
	goto dn
do:
	m.StepsLeft = b - 1
	Fn4512(m, df, bh)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		d = bg
		e = df
		f = bh
		g = aj
		h = c9
		i = da
		j = db
		k = dc
		l = dd
		n = de
		o = 36
		goto a
	}
	goto dp
dq:
	ii = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	if ii == 0 {
		s = aj
		goto b
	}
	dg = ii
	dh = aj + 76
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn4512(m, dh, dg)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		d = dg
		e = dh
		f = bh
		g = aj
		h = c9
		i = da
		j = db
		k = dc
		l = dd
		n = de
		o = 37
		goto a
	}
	goto dt
dv:
	oD = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dp = au + 76
	bj = oD
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn4512(m, dp, bj)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		d = bi
		e = dp
		f = bj
		g = au
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = 38
		goto a
	}
	goto dy
dz:
	oH = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	dq = oH
	dr = au + 76
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn4512(m, dr, dq)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		d = dq
		e = dr
		f = bj
		g = au
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = 39
		goto a
	}
	goto dC
dE:
	oM = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	dz = av + 76
	bl = oM
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn4512(m, dz, bl)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		d = bk
		e = dz
		f = bl
		g = av
		h = dt
		i = du
		j = dv
		k = dw
		l = dx
		n = dy
		o = 40
		goto a
	}
	goto dH
dI:
	oQ = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	dA = oQ
	dB = av + 76
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4512(m, dB, dA)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		d = dA
		e = dB
		f = bl
		g = av
		h = dt
		i = du
		j = dv
		k = dw
		l = dx
		n = dy
		o = 41
		goto a
	}
	goto dL
dN:
	oV = m.G1
	if oV == 2 {
		goto f8
	}
	dH = P
f9:
	o2 = m.G1
	if o2 == 2 {
		goto ga
	}
	fx = 0
gb:
	o9 = m.G1
	in = 0
	if base.B2i32(o9 == in)|base.B2i32(fx == in) != 0 {
		goto gc
	}
	aP = dH
gd:
	pc = m.G1
	if base.B2i32(pc == 0)&(aP&1) != 0 {
		goto ge
	}
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(fx == 1) != 0 {
		goto gf
	}
	ip = aP
gg:
	pg = m.G1
	if pg == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pr = m.G1
	if pr == 1 {
		d = P
		e = fu
		f = fv
		g = Q
		h = fw
		i = dC
		j = dD
		k = dE
		l = dF
		n = dG
		o = 42
		goto a
	}
	dI = fy
	goto dO
f8:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	dH = o1
	goto f9
w:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = ir
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	is = 4
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + is
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = iq
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + is
	fy = 0
	goto q
ga:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	fx = o8
	goto gb
gc:
	m.StepsLeft = b - 1
	pa = Fn7895(m, dH)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		iq = dH
		ir = 0
		goto w
	}
	aP = pa
	goto gd
ge:
	fy = aP >> 1
	goto q
gf:
	m.StepsLeft = b - 1
	pe = Fn5900(m, aP)
	a = m.M
	b = m.StepsLeft
	io = 1
	pf = m.G1
	if pf == io {
		iq = aP
		ir = io
		goto w
	}
	ip = pe
	goto gg
gh:
	fy = ip
	goto q
dP:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1)))
	if pt&4064 != 0 {
		goto gi
	}
	pu = *(*int32)(unsafe.Add(a, uint32(P+20)))
	it = pu
gj:
	fz = it
	dJ = base.B2i32(dI <= 0)
	goto dQ
gi:
	it = P + 16
	goto gj
dR:
	if dJ != 0 {
		iC = fz
		fB = dI
		fC = dJ
		fD = dC
		fE = dD
		fF = dE
		fG = dF
		fH = dG
		goto ea
	}
	pw = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	px = *(*int32)(unsafe.Add(a, uint32(Q)+76))
	bm = px
	aw = pw
	goto dS
dU:
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dK = base.B2i32(iw == 0)
	ak = iw
	goto dV
dW:
	if dK != 0 {
		bo = dK
		bp = aR
		bq = aS
		goto m
	}
	ix = ak & 3
	if ix != 0 {
		bo = ix
		bp = aR
		bq = aS
		goto m
	}
	pA = *(*int32)(unsafe.Add(a, uint32(aw)))
	aa = pA
	goto dX
dY:
	iy = pB
	goto dZ
d0:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(aO == 43) != 0 {
		goto gk
	}
gl:
	pE = m.G1
	if pE == 0 {
		bo = aa
		bp = aR
		bq = aS
		goto m
	}
	goto d1
gk:
	m.StepsLeft = b - 1
	Fn4511(m, bm, ak)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		d = P
		e = aQ
		f = bn
		g = Q
		h = bm
		i = aa
		j = ak
		k = aw
		l = aR
		n = aS
		o = 43
		goto a
	}
	goto gl
d2:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	pH = *(*int32)(unsafe.Add(a, uint32(aa)))
	dL = pH
	dM = pG
	goto d3
d4:
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32, int32))(m, ak, dL)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		d = P
		e = aQ
		f = bn
		g = Q
		h = bm
		i = aa
		j = ak
		k = aw
		l = dL
		n = dM
		o = 44
		goto a
	}
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aa
	goto d7
d8:
	iz = aQ + 4
	fA = bn - 1
	if fA != 0 {
		aQ = iz
		bn = fA
		iu = bo
		iv = ak
		aR = bp
		aS = bq
		goto dT
	}
	iA = iz
	iB = fA
	goto d9
eb:
	pN = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dN = pN
	dO = Q + 76
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn4512(m, dO, dN)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		d = dN
		e = dO
		f = fB
		g = Q
		h = fC
		i = fD
		j = fE
		k = fF
		l = fG
		n = fH
		o = 45
		goto a
	}
	goto ee
eg:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = fI
	dP = br + 16
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4012(m, 16935465, dP)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		d = dP
		e = fJ
		f = fK
		g = br
		h = fM
		i = fN
		j = fO
		k = fP
		l = fQ
		n = fR
		o = 46
		goto a
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	*(*int32)(unsafe.Add(a, uint32(bs)+32)) = fS
	dQ = bs + 32
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4012(m, 16929002, dQ)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		d = dQ
		e = fT
		f = fU
		g = bs
		h = fW
		i = fX
		j = fY
		k = fZ
		l = f0
		n = f1
		o = 47
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	*(*int32)(unsafe.Add(a, uint32(bt)+48)) = f2
	dR = bt + 48
	goto et
eu:
	m.StepsLeft = b - 1
	Fn4012(m, 16929848, dR)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		d = dR
		e = f3
		f = f4
		g = bt
		h = f6
		i = f7
		j = f8
		k = f9
		l = ga
		n = gb
		o = 48
		goto a
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	p4 = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	dZ = p4
	goto ez
eA:
	d0 = 0
	p6 = m.G1
	if p6 == 2 {
		goto gm
	}
	bx = dZ
	R = bu
	iE = d0
	iF = d0
	iG = d0
gn:
	qg = m.G1
	if qg == 2 {
		goto gp
	}
	iH = d0
gq:
	qn = m.G1
	if qn == 0 {
		goto gr
	}
	by = iE
	gc = iF
gs:
	qp = m.G1
	if qp == 0 {
		goto gt
	}
	gd = bx
	ac = by
	ge = gc
	gf = iG
gu:
	qs = m.G1
	iK = 0
	if base.B2i32(qs == iK)|base.B2i32(iH == iK) != 0 {
		goto gv
	}
	gg = gd
gw:
	qv = m.G1
	if qv == 0 {
		goto gx
	}
	iM = ac
gy:
	S = iM
c:
	qy = m.G1
	if qy == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qI = m.G1
	if qI == 1 {
		d = bu
		e = dZ
		f = bv
		g = ab
		h = dT
		i = dU
		j = dV
		k = dW
		l = dX
		n = dY
		o = 49
		goto a
	}
	d2 = iN
	goto eB
gm:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 20
	qa = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(bw)))
	qc = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	bx = qb
	R = qc
	iE = qf
	iF = qd
	iG = qe
	goto gn
gA:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = 0
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = gd
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = ac
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 20
	iN = 0
	goto x
gp:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	iH = qm
	goto gq
gr:
	qo = *(*int32)(unsafe.Add(a, uint32(bx+536)))
	by = 0
	gc = base.B2i32(uint32(R) < uint32(qo))
	goto gs
gt:
	if gc != 0 {
		S = by
		goto c
	}
	if R&3 != 0 {
		S = by
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bx+540)))
	if uint32(qq) < uint32(R) {
		S = by
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bx+524)))
	iI = 0
	if d1 != 0 {
		goto gB
	}
	iJ = iI
gC:
	gd = d1
	ac = iI
	ge = d1 + 8
	gf = iJ
	goto gu
gB:
	qr = *(*int32)(unsafe.Add(a, uint32(d1)))
	iJ = qr
	goto gC
gv:
	m.StepsLeft = b - 1
	qt = Fn9820(m, R, ge, gf, 4, 2527)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		goto gA
	}
	gg = qt
	goto gw
gx:
	if gg == 0 {
		S = ac
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(gg)))
	if bz == 0 {
		S = ac
		goto c
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(bz+18))))
	if iL == 0 {
		S = ac
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if uint32(R) < uint32(gh) {
		S = ac
		goto c
	}
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(bz+16))))
	if uint32(qw*iL+gh) <= uint32(R) {
		S = ac
		goto c
	}
	iX = *(*int64)(unsafe.Add(a, uint32(bz+8)))
	if uint64(iX) <= uint64(iX*base.I64_extend_i32_u(R-gh)&281474976710655) {
		S = ac
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, uint32(R)))
	iM = int32(base.Ui32(int32(-1610612738)) >> (uint(qx) % 32))
	goto gy
gz:
	iN = S & 1
	goto x
eC:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv
	if d2 != 0 {
		goto gD
	}
	gi = 16797887
gE:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = gi
	gj = gi
	goto eD
gD:
	gi = 16798271
	goto gE
eE:
	m.StepsLeft = b - 1
	Fn4012(m, 16819487, ab)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		d = gj
		e = d2
		f = bv
		g = ab
		h = dT
		i = dU
		j = dV
		k = dW
		l = dX
		n = dY
		o = 50
		goto a
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	gl = iO
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn4960(m, gl, gk, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		d = gk
		e = gl
		f = iP
		g = d3
		h = iR
		i = iS
		j = iT
		k = iU
		l = iV
		n = iW
		o = 51
		goto a
	}
	goto eL
eM:
	m.G0 = s + 96
	goto eN
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, kp, kq, kr, ks, kt, W, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, bZ, cx, bI, c9 int32
	var gX, gY, gZ, d8, d9, g0, ea, g1, eb, ec, ed, ee, fk, ef, g2, g3 int32
	var fl, kP, kQ, kR, kS, kT, kU, kV, eg, kW, kX, fm, g4, fn, da, eh int32
	var db, ei, cy, dc, ej, kY, g5, g6, ek, kZ, g7, cz, k0, k1, k2, k3 int32
	var k4, b0, k5, k6, k7, k8, k9, la, lb, fo, dd, fp, g8, g9, el, em int32
	var lc, ld, le, lf, lg, lh, li, en, lj, lk, ha, eo, ep, ll, lm, eq int32
	var ln, hb, hc, lo, lp, de, lq, hd, er, lr, he, ls, hf, lt, cA, lu int32
	var hg, lv, hh, fq, fr, lw, lx, ly, fs, lz, ft, fu, fv, fw, fx, lA int32
	var lB, lC, lD, lE, lF, b1, lG, lH, lI, hi, lJ, hj, hk, fy, fz, lK int32
	var lL, hl, es, et, lM, hm, hn, fA, ho, hp, hq, hr, hs, ht, hu, hv int32
	var g, o, d, fB, aM, fC, c, df, R, k, T, p, f, e, t, h int32
	var q, i, r, l, n, j, lN, hw, hx, lO, lP, hy, lQ, cB, lR, lS int32
	var lT, fD, eu, lU, lV, lW, hz, bh, bJ, lX, aA, lY, hA, hB, hC, hD int32
	var fE, aC, ev, lZ, l4, fF, l5, hE, l6, l7, l8, b2, l9, ma, mb, ew int32
	var mc, md, me, hF, mf, hG, b3, hH, aw, mg, bK, mh, hI, mi, mj, fG int32
	var mk, hJ, ml, mm, mn, b4, mo, mp, mq, ex, mr, ms, mt, hK, mu, hL int32
	var ey, fH, fI, mv, hM, hN, fJ, aD, ez, mw, mx, fK, my, hO, mz, mA int32
	var mB, b5, mC, mD, mE, eA, mF, mG, mH, hP, mI, hQ, eB, eC, cC, mJ int32
	var mK, hR, hS, bi, bj, bk, mL, hT, az, cD, ax, hU, mM, hV, eD, hW int32
	var hX, mN, hY, aB, mO, mP, hZ, fL, cE, aE, eE, h0, mQ, h1, fM, mR int32
	var fN, mS, h2, mT, mU, mV, cF, mW, eF, mX, mY, eG, mZ, m0, m1, fO int32
	var m2, h3, m3, h4, h5, dg, fP, cG, m4, h6, h7, fQ, fR, m5, S, fS int32
	var b6, s, m6, h8, eH, ar, m7, h9, m8, m9, na, b7, nb, nc, nd, b8 int32
	var ne, nf, ng, be, nh, dh, ni, ia, fT, bL, nj, nk, nl, cH, nm, nn int32
	var no, eI, di, np, nq, nr, fU, ns, ib, ic, eJ, eK, nt, dj, nu, id int32
	var nv, fV, nw, ie, ig, ih, ii, aN, ij, bl, ik, nx, bM, bN, bm, il int32
	var im, in, bO, bP, bQ, bR, bS, fW, bf, fX, ny, io, ip, nz, nA, nB int32
	var cI, nC, nD, nE, eL, fY, nF, nG, nH, iq, dk, av, nI, cJ, nJ, ir int32
	var is, dl, nK, it, nL, nM, nN, b9, nO, nP, nQ, eM, nR, nS, nT, fZ int32
	var nU, eN, f0, nV, f1, iu, nW, iv, f2, iw, nX, ix, dm, ca, bn, nY int32
	var iy, f3, nZ, dn, do, dp, dq, cK, dr, ds, dt, du, n0, iz, f4, f5 int32
	var f6, f7, eO, f8, f9, ga, gb, n1, iA, bo, gc, cb, cL, gd, dv, cM int32
	var cN, cO, n2, ge, iB, gf, n3, gg, gh, gi, gj, gk, gl, iC, iD, gm int32
	var n4, iE, iF, iG, iH, iI, gn, iJ, iK, iL, n5, iM, iN, bp, aF, cc int32
	var gp, cd, bq, cP, cQ, dw, n6, gq, eP, n7, iO, n8, n9, oa, eQ, ob int32
	var iP, iQ, oc, eR, dx, od, oe, of, gr, og, iR, iS, iT, oh, gs, oi int32
	var iU, iV, iW, iX, gt, gu, gv, eS, ay, bT, aO, aP, bg, ce, oj, eT int32
	var gw, gx, dy, cR, cS, dz, ok, eU, eV, eW, eX, eY, ol, iY, gy, gz int32
	var cT, cU, cV, om, on, oo, cf, op, eZ, oq, or, dA, os, ot, ou, gA int32
	var ov, gB, iZ, ow, cg, ch, ci, cW, bU, e0, cj, e1, br, ck, bV, cl int32
	var cm, cn, co, cp, bs, cq, bt, cr, cs, ct, ox, i0, i1, dB, dC, cu int32
	var i2, e2, gC, aK, dD, dE, dF, dG, dH, cX, cY, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, oy, oz, e3, i3, gD, aG, gE, oA, oB, gF, oC, i4, oD int32
	var oE, oF, cZ, oG, e4, oH, oI, e5, oJ, oK, oL, gG, oM, i5, oN, i6 int32
	var i7, c0, bW, c1, oO, oP, i8, i9, gH, dQ, e6, oQ, bu, bv, aH, cv int32
	var aI, ja, as, e7, c2, bw, aQ, bx, aR, aS, by, bz, bA, bB, bC, bD int32
	var bE, bF, oR, jb, gI, oS, gJ, oT, jc, oU, oV, oW, c3, oX, oY, oZ int32
	var gK, e8, o0, o1, o2, jd, dR, gL, bG, o3, o4, je, jf, jg, jh, o5 int32
	var ji, gM, e9, fa, fb, o6, o7, fc, jj, gN, gO, aJ, o8, o9, gP, pa int32
	var jk, pb, pc, pd, c4, pe, fd, pf, pg, fe, ph, pi, pj, gQ, pk, jl int32
	var pl, jm, jn, ff, bX, bY, pm, pn, jo, jp, gR, gS, fg, po, jq, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, aL, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, pp, jr, dS, dT, dU, c5, dV, dW, dX, dY, dZ int32
	var c6, d0, d1, d2, d3, bH, d4, cw, d5, d6, c7, d7, c8, pq, fh, js int32
	var fi, jt, ju, jv, pr, gT, jw, ps, jx, jy, jz, jA, jB, jC, jD, X int32
	var Y, Z, at, U, aa, V, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, pt, jE, jF, jG, gU, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, fj, jY, jZ, pu, gV int32
	var pv, j0, j1, j2, pw, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, px, py, gW, pz, pA int32
	var pB, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, pC, pD, pE, pF, pG, pH, aq, pI, pJ int32
	var pK int32
	au = 0
	kp = m.G1
	if kp == 2 {
		goto z
	}
	bZ = l0
	cx = l1
	bI = l2
	c9 = l3
	gX = au
	gY = au
	gZ = au
	d8 = au
	d9 = au
	g0 = au
	ea = au
	g1 = au
	eb = au
	ec = au
	ed = au
	ee = au
	fk = au
	ef = au
	g2 = au
	g3 = au
	fl = au
A:
	kP = m.G1
	if kP == 2 {
		goto B
	}
	eg = au
C:
	kW = m.G1
	if kW == 0 {
		goto D
	}
	da = gX
	eh = gY
	db = gZ
	ei = g0
	cy = g1
	dc = g2
	ej = g3
E:
	kY = m.G1
	if kY == 0 {
		goto F
	}
	ek = da
G:
	kZ = m.G1
	g7 = 0
	if base.B2i32(kZ == g7)|base.B2i32(eg == g7) != 0 {
		goto H
	}
	hj = fk
I:
	hk = ek
	fy = ei
	fz = hj
J:
	lK = m.G1
	if lK == 0 {
		goto K
	}
	es = hk
	et = fl
L:
	lM = m.G1
	if lM == 0 {
		goto M
	}
	ho = c9
	hp = es
	hq = d9
	hr = fy
	hs = ea
	ht = cy
	hu = eb
	hv = ed
N:
	g = bZ
	o = cx
	d = bI
	fB = ho
	aM = hp
	fC = eh
	c = db
	df = d8
	R = hq
	k = eg
	T = hr
	p = hs
	f = ht
	e = hu
	t = ec
	h = hv
	q = ee
	i = fz
	r = ef
	l = dc
	n = ej
	j = et
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = m.G1
	if lN|f == 0 {
		goto P
	}
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	cB = fB
R:
	lR = m.G1
	if lR == 0 {
		goto S
	}
	fD = cB
	eu = fC
T:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
	hz = eu
V:
	bh = fD
	bJ = hz
W:
	lX = m.G1
	if lX != 0 {
		goto X
	}
	aA = base.B2i32(bJ == 92)
Y:
	lY = m.G1
	if lY == 0 {
		goto Z
	}
	hD = aM
aa:
	fE = bh
	aC = hD
	ev = bJ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = m.G1
	if lZ|f == 0 {
		goto ac
	}
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(k == 3) != 0 {
		goto ad
	}
	b2 = ev
ae:
	l9 = m.G1
	if l9 == 0 {
		goto af
	}
	ew = fE
ag:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(k == 4) != 0 {
		goto ah
	}
	hF = ew
ai:
	mf = m.G1
	if mf != 0 {
		goto aj
	}
	hG = aC + b2
ak:
	b3 = hF
	hH = b2
	aw = hG
al:
	mg = m.G1
	if mg != 0 {
		goto am
	}
	bK = b3 - 67
an:
	mh = m.G1
	if mh == 0 {
		goto ao
	}
ap:
	mi = m.G1
	if mi|f == 0 {
		goto aq
	}
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	b4 = bK
as:
	mo = m.G1
	if mo == 0 {
		goto at
	}
	ex = b3
au:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(k == 6) != 0 {
		goto av
	}
	hK = ex
aw:
	mu = m.G1
	if mu != 0 {
		goto ax
	}
	hL = aw + b4
ay:
	ey = hK
	fH = b4
	fI = hL
az:
	mv = m.G1
	if mv == 0 {
		goto aA
	}
	hN = ey
aB:
	fJ = hN
	aD = fI
	ez = fH
aC:
	mw = m.G1
	if mw|f == 0 {
		goto aD
	}
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(k == 7) != 0 {
		goto aE
	}
	b5 = ez
aF:
	mC = m.G1
	if mC == 0 {
		goto aG
	}
	eA = fJ
aH:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(k == 8) != 0 {
		goto aI
	}
	hP = eA
aJ:
	mI = m.G1
	if mI != 0 {
		goto aK
	}
	hQ = aD + b5
aL:
	eB = hP
	eC = b5
	cC = hQ
aM:
	mJ = m.G1
	if mJ == 0 {
		goto aN
	}
	hS = eB
aO:
	bi = hS
	bj = cC
	bk = eC
d:
	mL = m.G1
	if mL == 0 {
		goto aP
	}
	az = bi
	cD = bj
	ax = bk
	hU = aA
aQ:
	mM = m.G1
	if mM == 0 {
		goto aR
	}
	aB = hU
aS:
	mO = m.G1
	if mO == 0 {
		goto aT
	}
	cE = R
aU:
	aE = az
	eE = ax
	h0 = T
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = m.G1
	if mQ == 0 {
		goto aW
	}
	fM = h0
aX:
	mR = m.G1
	if mR|f == 0 {
		goto aY
	}
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(k == 9) != 0 {
		goto aZ
	}
	cF = fM
a0:
	mW = m.G1
	if mW != 0 {
		goto a1
	}
	eF = base.B2i32(cF <= 0)
a2:
	mX = m.G1
	if mX == 0 {
		goto a3
	}
	eG = eF
a4:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(k == 10) != 0 {
		goto a5
	}
	fO = eG
a6:
	m2 = m.G1
	if m2 == 0 {
		dg = fO
		fP = cF
		cG = aE + cF
		goto o
	}
	h3 = fO
a7:
	m3 = m.G1
	if m3 != 0 {
		goto a8
	}
	h4 = -1
	h5 = aE + 1
a9:
	dg = h4
	fP = cF
	cG = h5
o:
	m4 = m.G1
	if m4 == 0 {
		goto ba
	}
	fQ = dg
	fR = fP
bb:
	m5 = m.G1
	if m5 == 0 {
		goto bc
	}
	S = cG
	fS = fQ
	b6 = cE
	s = fR
bd:
	m6 = m.G1
	if m6 == 0 {
		goto be
	}
	eH = cD
	ar = fS
bf:
	m7 = m.G1
	if ar != 0 {
		goto bg
	}
	h9 = 1
bh:
	if h9 != 0 {
		goto bi
	}
	ib = eH
	ic = aB
	eJ = b6
	eK = t
bj:
	nt = m.G1
	if nt == 0 {
		goto bk
	}
	ig = ib
	ih = ic
	ii = eJ
bl:
	aN = ig
	ij = ih
	bl = ii
	ik = eK
bm:
	nx = m.G1
	if nx == 0 {
		goto bn
	}
	in = S
	bO = ij
	bP = bl
	bQ = ik
	bR = q
	bS = r
bo:
	fW = in
	bf = aN
	fX = ar
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = m.G1
	if ny|f == 0 {
		goto bq
	}
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(k == 15) != 0 {
		goto br
	}
	cI = fW
bs:
	nC = m.G1
	if nC == 0 {
		goto bt
	}
	eL = cI
	fY = fX
bu:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(k == 16) != 0 {
		goto bv
	}
	iq = eL
bw:
	dk = iq
	av = fY
bx:
	nI = m.G1
	if nI != 0 {
		goto by
	}
	cJ = base.B2i32(dk == 92)
bz:
	nJ = m.G1
	if nJ == 0 {
		goto bA
	}
	dl = dk
bB:
	nK = m.G1
	if dl != 0 {
		goto bC
	}
	it = 1
bD:
	if it == 0 {
		eN = dl
		f0 = cJ
		goto p
	}
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(k == 17) != 0 {
		goto bE
	}
	b9 = cJ
bF:
	nO = m.G1
	if nO == 0 {
		goto bG
	}
	eM = dl
bH:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(k == 18) != 0 {
		goto bI
	}
	fZ = eM
bJ:
	nU = m.G1
	if nU == 0 {
		dm = fZ
		ca = av
		bn = b9 + av
		goto e
	}
	eN = fZ
	f0 = b9
p:
	nV = m.G1
	if nV == 0 {
		dm = eN
		ca = av
		bn = av + 1
		goto e
	}
	f1 = eN
	iu = f0
bK:
	nW = m.G1
	if nW == 0 {
		goto bL
	}
	iv = f1
	f2 = iu
	iw = av
bM:
	nX = m.G1
	if nX != 0 {
		goto bN
	}
	ix = f2 + 1
bO:
	dm = iv
	ca = iw
	bn = ix
e:
	nY = m.G1
	if nY == 0 {
		goto bP
	}
	f3 = dm
bQ:
	nZ = m.G1
	if nZ == 0 {
		X = g
		Y = o
		Z = d
		at = f3
		U = bn
		aa = ca
		V = c
		ab = bO
		ac = bP
		ad = k
		ae = s
		af = p
		ag = f
		ah = e
		ai = bQ
		aj = h
		ak = bR
		al = i
		am = bS
		an = l
		ao = n
		ap = j
		goto b
	}
	dn = f3
	do = bn
	dp = ca
	dq = bO
	cK = bP
	dr = s
	ds = bQ
	dt = bR
	du = bS
f:
	n0 = m.G1
	if n0 == 0 {
		goto bR
	}
	f4 = dn
	f5 = do
	f6 = dp
	f7 = dq
	eO = cK
	f8 = dr
	f9 = ds
	ga = dt
	gb = du
bS:
	n1 = m.G1
	if n1 == 0 {
		goto bT
	}
	bo = f4
	gc = f5
	cb = f6
	cL = f7
	gd = eO
	dv = f8
	cM = f9
	cN = ga
	cO = gb
q:
	n2 = m.G1
	if n2 == 0 {
		goto bU
	}
	gg = bo
	gh = gc
	gi = cb
	gj = cL
	gk = gd
	gl = dv
	iC = cM
	iD = cN
	gm = cO
bV:
	n4 = m.G1
	if n4 == 0 {
		goto bW
	}
	iE = gg
	iF = gh
	iG = gi
	iH = gj
	iI = gk
	gn = gl
	iJ = iC
	iK = iD
	iL = gm
bX:
	n5 = m.G1
	if n5 == 0 {
		goto bY
	}
	iM = iJ
	iN = iK
bZ:
	bp = iE
	aF = iF
	cc = iG
	gp = iH
	cd = iI
	bq = gn
	cP = iM
	cQ = iN
	dw = iL
r:
	n6 = m.G1
	if n6 == 0 {
		goto b0
	}
	eP = gp
b1:
	n7 = m.G1
	if cc != 0 {
		goto b2
	}
	iO = 1
b3:
	if iO != 0 {
		goto b4
	}
	iR = cc
	iS = eP
	iT = cd
b5:
	oh = m.G1
	if oh == 0 {
		goto b6
	}
	iV = iR
	iW = iS
	iX = iT
b7:
	gt = iV
	gu = iW
	gv = iX
s:
	eS = aF
	ay = gt
	bT = gu
	aO = gv
	aP = cP
	bg = cQ
	ce = dw
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = m.G1
	if oj == 0 {
		goto b8
	}
	gy = eS
	gz = bT
	cT = aP
	cU = bg
	cV = ce
b9:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(k == 21) != 0 {
		goto ca
	}
	cf = gy
cb:
	op = m.G1
	if op != 0 {
		goto cc
	}
	eZ = base.B2i32(cf <= 0)
cd:
	oq = m.G1
	if oq == 0 {
		goto ce
	}
	dA = eZ
cf:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(k == 22) != 0 {
		goto cg
	}
	gA = aO
ch:
	ov = m.G1
	if ov == 0 {
		goto ci
	}
	gB = dA
	iZ = gA
cj:
	ow = m.G1
	if ow == 0 {
		goto ck
	}
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = cf
	e0 = ay
	cj = c
	e1 = gB
	br = iZ
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = cT
	cp = h
	bs = cU
	cq = i
	bt = cV
	cr = l
	cs = n
	ct = j
h:
	ox = m.G1
	if ox == 0 {
		goto cl
	}
	dB = cg
	dC = ch
	cu = ci
	i2 = cW
	e2 = bU
	gC = e0
	aK = cj
	dD = e1
	dE = br
	dF = ck
	dG = bV
	dH = cl
	cX = cm
	cY = cn
	dI = co
	dJ = cp
	dK = bs
	dL = cq
	dM = bt
	dN = cr
	dO = cs
	dP = ct
cm:
	oy = m.G1
	oz = m.G1
	if oz != 0 {
		goto cn
	}
	e3 = base.B2i32(uint32(aK) <= uint32(e2))
co:
	if e3 != 0 {
		goto cp
	}
	i3 = 1
cq:
	if i3 == 0 {
		gH = e3
		dQ = e2
		e6 = gC
		goto t
	}
	gD = e3
	aG = e2
	gE = gC
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = m.G1
	if oA|cX == 0 {
		goto cs
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(dF == 23) != 0 {
		goto ct
	}
	cZ = gE
cu:
	oG = m.G1
	if oG != 0 {
		goto cv
	}
	e4 = base.B2i32(cZ <= 0)
cw:
	oH = m.G1
	if oH == 0 {
		goto cx
	}
	e5 = e4
cy:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(dF == 24) != 0 {
		goto cz
	}
	gG = e5
cA:
	oM = m.G1
	if oM == 0 {
		goto cB
	}
	i5 = gG
cC:
	oN = m.G1
	if oN == 0 {
		goto cD
	}
	i6 = i5
	i7 = aG
cE:
	c0 = i6
	bW = i7
	c1 = cZ
i:
	oO = m.G1
	if oO == 0 {
		goto cF
	}
	i9 = c0
cG:
	gH = i9
	dQ = bW
	e6 = c1
t:
	oQ = m.G1
	if oQ == 0 {
		goto cH
	}
	bu = dB
	bv = dC
	aH = cu
	cv = gH
	aI = dQ
	ja = e6
	as = aK
	e7 = dD
	c2 = dE
	bw = dF
	aQ = dG
	bx = dH
	aR = cX
	aS = cY
	by = dI
	bz = dJ
	bA = dK
	bB = dL
	bC = dM
	bD = dN
	bE = dO
	bF = dP
cI:
	oR = m.G1
	if oR == 0 {
		goto cJ
	}
	gI = ja
cK:
	oS = m.G1
	if oS|aR == 0 {
		goto cL
	}
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(bw == 25) != 0 {
		goto cM
	}
	c3 = gI
cN:
	oX = m.G1
	if oX == 0 {
		goto cO
	}
	gK = c3
	e8 = e7
cP:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(bw == 26) != 0 {
		goto cQ
	}
	jd = c2
cR:
	dR = gK
	gL = e8
	bG = jd
cS:
	o3 = m.G1
	if o3 == 0 {
		goto cT
	}
	jf = dR
	jg = gL
	jh = bG
cU:
	o5 = m.G1
	if o5 != 0 {
		goto cV
	}
	ji = aI + 1
cW:
	gM = aI
	e9 = ji
	fa = jg
	fb = jh
cX:
	o6 = m.G1
	o7 = m.G1
	if o7 != 0 {
		goto cY
	}
	fc = base.B2i32(uint32(as) <= uint32(e9))
cZ:
	if fc != 0 {
		goto c0
	}
	jj = 1
c1:
	if jj == 0 {
		gR = fc
		gS = gM
		fg = e9
		goto u
	}
	gN = fc
	gO = gM
	aJ = e9
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = m.G1
	if o8|aR == 0 {
		goto c3
	}
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(bw == 27) != 0 {
		goto c4
	}
	c4 = gN
c5:
	pe = m.G1
	if pe != 0 {
		goto c6
	}
	fd = base.B2i32(c4 <= 0)
c7:
	pf = m.G1
	if pf == 0 {
		goto c8
	}
	fe = fd
c9:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(bw == 28) != 0 {
		goto da
	}
	gQ = fe
db:
	pk = m.G1
	if pk == 0 {
		goto dc
	}
	jl = gQ
dd:
	pl = m.G1
	if pl == 0 {
		goto de
	}
	jm = jl
	jn = aJ
df:
	ff = c4
	bX = jm
	bY = jn
j:
	pm = m.G1
	if pm == 0 {
		goto dg
	}
	jp = ff
dh:
	gR = jp
	gS = bX
	fg = bY
u:
	po = m.G1
	if po != 0 {
		goto di
	}
	jq = fg
dj:
	aT = bu
	aU = bv
	aV = aH
	aW = jq
	aX = gS
	aY = fg
	aZ = as
	a0 = fa
	a1 = fb
	a2 = bw
	aL = aQ
	a3 = bx
	a4 = aR
	a5 = aS
	a6 = by
	a7 = bz
	a8 = bA
	a9 = bB
	ba = bC
	bb = bD
	bc = bE
	bd = bF
c:
	pp = m.G1
	if pp != 0 {
		goto dk
	}
	jr = aL
dl:
	dS = aT
	dT = aU
	dU = aV
	c5 = aW
	dV = aX
	dW = aY
	dX = aZ
	dY = a1
	dZ = a2
	c6 = aL
	d0 = a3
	d1 = a4
	d2 = a5
	d3 = a6
	bH = a7
	d4 = a8
	cw = a9
	d5 = ba
	d6 = bb
	c7 = bc
	d7 = bd
	c8 = jr
k:
	pq = m.G1
	if pq == 0 {
		goto dm
	}
	jx = dV
	jy = dW
	jz = dY
	jA = c6
	jB = d3
	jC = bH
	jD = d4
dn:
	X = dS
	Y = dT
	Z = dU
	at = c5
	U = jx
	aa = jy
	V = dX
	ab = c8
	ac = jz
	ad = dZ
	ae = jA
	af = d0
	ag = d1
	ah = d2
	ai = jB
	aj = jC
	ak = jD
	al = cw
	am = d5
	an = d6
	ao = c7
	ap = d7
b:
	pt = m.G1
	if pt == 0 {
		goto do
	}
	jF = at
dp:
	jG = X
	gU = Y
	jH = Z
	jI = jF
	jJ = U
	jK = aa
	jL = V
	jM = ab
	jN = ac
	jO = ad
	jP = ae
	jQ = af
	jR = ag
	jS = ah
	jT = ai
	jU = aj
	jV = ak
	jW = al
	jX = am
	fj = an
	jY = ao
	jZ = ap
dq:
	pu = m.G1
	if pu == 0 {
		goto dr
	}
	j3 = jG
	j4 = gU
	j5 = jH
	j6 = jI
	j7 = jJ
	j8 = jK
	j9 = jL
	ka = jM
	kb = jN
	kc = jO
	kd = jP
	ke = jQ
	kf = jR
	kg = jS
	kh = jT
	ki = jU
	kj = jV
	kk = jW
	kl = jX
	km = fj
	kn = jY
	ko = jZ
ds:
	px = m.G1
	if px == 0 {
		goto dt
	}
	gW = j3
du:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(kc == 29) != 0 {
		goto dv
	}
dw:
	pB = m.G1
	if pB == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 84
	kt = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(W)))
	kv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ky = *(*int32)(unsafe.Add(a, uint32(W)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(W)+24))
	kA = *(*int32)(unsafe.Add(a, uint32(W)+28))
	kB = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(W)+36))
	kD = *(*int32)(unsafe.Add(a, uint32(W)+40))
	kE = *(*int32)(unsafe.Add(a, uint32(W)+44))
	kF = *(*int32)(unsafe.Add(a, uint32(W)+48))
	kG = *(*int32)(unsafe.Add(a, uint32(W)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(W)+56))
	kI = *(*int32)(unsafe.Add(a, uint32(W)+60))
	kJ = *(*int32)(unsafe.Add(a, uint32(W)+64))
	kK = *(*int32)(unsafe.Add(a, uint32(W)+68))
	kL = *(*int32)(unsafe.Add(a, uint32(W)+72))
	kM = *(*int32)(unsafe.Add(a, uint32(W)+76))
	kN = *(*int32)(unsafe.Add(a, uint32(W)+80))
	kO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bZ = ku
	cx = kO
	bI = kv
	c9 = kw
	gX = kx
	gY = ky
	gZ = kz
	d8 = kA
	d9 = kB
	g0 = kC
	ea = kD
	g1 = kE
	eb = kF
	ec = kG
	ed = kH
	ee = kI
	fk = kJ
	ef = kK
	g2 = kL
	g3 = kM
	fl = kN
	goto A
a:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = Q
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = P
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 84
	m.StepsLeft = b
	return 0
B:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	eg = kV
	goto C
D:
	kX = m.G0
	fm = kX - 16
	m.G0 = fm
	g4 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	fn = base.I32_div_u_s(int32(uint32(cx)>>1), g4)
	da = fm
	eh = g4
	db = bZ + cx
	ei = base.B2i32(8183 < uint32(fn))
	cy = int32(uint32(fn+8) >> 3)
	dc = fm
	ej = fn
	goto E
F:
	if ei != 0 {
		ek = dc + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = 0
	g5 = (cy + 15) & 1073741808
	g6 = da - g5
	m.G0 = g6
	hk = da
	fy = g5
	fz = g6
	goto J
H:
	cz = 0
	k0 = m.G1
	if k0 == 2 {
		goto dy
	}
	fo = ek
	dd = cy
	fp = cz
	g8 = cz
	g9 = cz
	el = cz
	em = cz
dz:
	lc = m.G1
	if lc == 2 {
		goto dA
	}
	en = cz
dB:
	lj = m.G1
	if lj == 0 {
		goto dC
	}
	eo = g8
	ep = g9
dD:
	ll = m.G1
	if ll == 0 {
		goto dE
	}
	eq = fo
dF:
	ln = m.G1
	hb = 0
	if base.B2i32(ln == hb)|base.B2i32(en == hb) != 0 {
		goto dG
	}
dH:
	lp = m.G1
	if lp == 0 {
		goto dI
	}
	de = eq
dJ:
	lq = m.G1
	if lq == 0 {
		goto dK
	}
	er = eo
dL:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(en == 1) != 0 {
		goto dM
	}
	cA = er
dN:
	lu = m.G1
	if lu == 0 {
		goto dO
	}
	fq = el
	fr = em
dP:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(en == 2) != 0 {
		goto dQ
	}
	fs = de
dR:
	lz = m.G1
	if lz == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lJ = m.G1
	if lJ == 1 {
		u = bZ
		v = cx
		w = bI
		x = c9
		y = ek
		z = eh
		A = db
		B = d8
		C = d9
		D = ei
		E = ea
		F = cy
		G = eb
		H = ec
		I = ed
		J = ee
		K = fk
		L = ef
		N = dc
		O = ej
		P = fl
		Q = 0
		goto a
	}
	hj = hi
	goto I
dy:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 28
	k4 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	la = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	lb = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	fo = k5
	dd = lb
	fp = k6
	g8 = k7
	g9 = k8
	el = k9
	em = la
	goto dz
l:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fx
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ft
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b1)+24)) = fw
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 28
	hi = 0
	goto v
dA:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	en = li
	goto dB
dC:
	lk = m.G0
	ha = lk - 16
	m.G0 = ha
	eo = base.B2i32(0 <= dd)
	ep = ha
	goto dD
dE:
	if eo != 0 {
		de = fo
		goto dJ
	}
	lm = *(*int32)(unsafe.Add(a, _consts[78]))
	eq = lm
	goto dF
dG:
	hc = 0
	m.StepsLeft = b - 1
	Fn3992(m, eq, 16965469, hc)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		ft = eq
		fu = eo
		fv = el
		fw = em
		fx = hc
		goto l
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = hd
	er = hd
	goto dL
dM:
	he = 0
	m.StepsLeft = b - 1
	ls = Fn4458(m, er, he, 32794, 1610612736, he, 16)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lt = m.G1
	if lt == hf {
		ft = de
		fu = er
		fv = el
		fw = em
		fx = hf
		goto l
	}
	cA = ls
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	hg = cA + 12
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(lv)
	hh = cA + 4
	*(*int64)(unsafe.Add(a, uint32(hh))) = 0
	*(*int32)(unsafe.Add(a, uint32(de))) = cA
	fq = hg
	fr = hh
	goto dP
dQ:
	m.StepsLeft = b - 1
	lx = Fn4591(m, dd)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		ft = de
		fu = cA
		fv = fq
		fw = fr
		fx = 2
		goto l
	}
	fs = lx
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(fp)
	m.G0 = ep + 16
	hi = fs
	goto v
K:
	if bI == 0 {
		goto dT
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bI+68)))
	hl = lL & 16777215
dU:
	es = base.B2i32(uint32(db) <= uint32(bZ))
	et = hl
	goto L
dT:
	hl = 0
	goto dU
M:
	if es != 0 {
		jG = bZ
		gU = cx
		jH = bI
		jI = c9
		jJ = es
		jK = eh
		jL = db
		jM = d8
		jN = d9
		jO = eg
		jP = fy
		jQ = ea
		jR = cy
		jS = eb
		jT = ec
		jU = ed
		jV = ee
		jW = fz
		jX = ef
		fj = dc
		jY = ej
		jZ = et
		goto dq
	}
	hm = 1
	hn = int32(uint32(c9) >> (uint(hm) % 32))
	fA = 0
	ho = hn
	hp = bZ
	hq = fA
	hr = hn & hm
	hs = fA
	ht = base.B2i32(2 < uint32(et))
	hu = bI + 20
	hv = fA
	goto N
P:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if 0 <= hw {
		goto dV
	}
	hx = -1
dW:
	bh = aM + 1
	bJ = hx
	goto W
dV:
	hx = hw
	goto dW
Q:
	m.StepsLeft = b - 1
	lP = Fn3608(m, aM, c, d)
	a = m.M
	b = m.StepsLeft
	hy = 1
	lQ = m.G1
	if lQ == hy {
		u = g
		v = o
		w = d
		x = fB
		y = aM
		z = fC
		A = c
		B = df
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = hy
		goto a
	}
	cB = lP
	goto R
S:
	lS = base.B2i32(cB <= 0)
	if cB <= 0 {
		f4 = cB
		f5 = aM
		f6 = lS
		f7 = df
		eO = R
		f8 = T
		f9 = t
		ga = q
		gb = r
		goto bS
	}
	lT = *(*int32)(unsafe.Add(a, uint32(e)))
	fD = cB + aM
	eu = lT
	goto T
U:
	m.StepsLeft = b - 1
	lV = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, aM, c, d)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		u = g
		v = o
		w = d
		x = fD
		y = aM
		z = eu
		A = c
		B = df
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 2
		goto a
	}
	hz = lV
	goto V
X:
	aA = df
	goto Y
Z:
	if aA == 0 {
		goto dX
	}
	if uint32(c) <= uint32(bh) {
		goto dY
	}
	hD = bh
	goto aa
dX:
	hA = base.B2i32(bJ != -1)
	if bJ != -1 {
		az = bh
		cD = aM
		ax = bJ
		hU = hA
		goto aQ
	}
	if R != 0 {
		goto dZ
	}
	hB = p
d0:
	X = g
	Y = o
	Z = d
	at = bh
	U = bh
	aa = bJ
	V = c
	ab = hA
	ac = R
	ad = k
	ae = T
	af = hB
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
dZ:
	hB = 0
	goto d0
dY:
	if R != 0 {
		goto d1
	}
	hC = p
d2:
	X = g
	Y = o
	Z = d
	at = bh
	U = bh
	aa = bJ
	V = c
	ab = aA
	ac = R
	ad = k
	ae = T
	af = hC
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
d1:
	hC = 0
	goto d2
ac:
	l4 = base.B2i32(uint32(c) <= uint32(aC))
	if uint32(c) <= uint32(aC) {
		bi = l4
		bj = aC
		bk = ev
		goto d
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	l5 = base.B2i32(0 <= fF)
	if 0 <= fF {
		goto d3
	}
	hE = -1
d4:
	b3 = hE
	hH = l5
	aw = aC + 1
	goto al
d3:
	hE = fF
	goto d4
ad:
	m.StepsLeft = b - 1
	l7 = Fn3608(m, aC, c, d)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		u = g
		v = o
		w = d
		x = fE
		y = aC
		z = ev
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 3
		goto a
	}
	b2 = l7
	goto ae
af:
	ma = base.B2i32(b2 <= 0)
	if b2 <= 0 {
		dn = ma
		do = aC
		dp = b2
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = mb
	goto ag
ah:
	m.StepsLeft = b - 1
	md = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, aC, c, d)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		u = g
		v = o
		w = d
		x = ew
		y = aC
		z = b2
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 4
		goto a
	}
	hF = md
	goto ai
aj:
	hG = aC
	goto ak
am:
	bK = hH
	goto an
ao:
	switch bK {
	case 0, 10:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		bi = b3
		bj = aw
		bk = bK
		goto d
	default:
	}
	hI = base.B2i32(b3 == 99)
	if b3 == 99 {
		fJ = hI
		aD = aw
		ez = bK
		goto aC
	}
	bi = hI
	bj = aw
	bk = bK
	goto d
aq:
	mj = base.B2i32(uint32(c) <= uint32(aw))
	if uint32(c) <= uint32(aw) {
		bi = mj
		bj = aw
		bk = bK
		goto d
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	mk = base.B2i32(0 <= fG)
	if 0 <= fG {
		goto d5
	}
	hJ = -1
d6:
	ey = hJ
	fH = mk
	fI = aw + 1
	goto az
d5:
	hJ = fG
	goto d6
ar:
	m.StepsLeft = b - 1
	mm = Fn3608(m, aw, c, d)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		u = g
		v = o
		w = d
		x = b3
		y = aw
		z = bK
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 5
		goto a
	}
	b4 = mm
	goto as
at:
	mp = base.B2i32(b4 <= 0)
	if b4 <= 0 {
		dn = mp
		do = aw
		dp = b4
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	ex = mq
	goto au
av:
	m.StepsLeft = b - 1
	ms = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, aw, c, d)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		u = g
		v = o
		w = d
		x = ex
		y = aw
		z = b4
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 6
		goto a
	}
	hK = ms
	goto aw
ax:
	hL = aw
	goto ay
aA:
	hM = base.B2i32(ey != 45)
	if ey != 45 {
		bi = hM
		bj = fI
		bk = fH
		goto d
	}
	hN = hM
	goto aB
aD:
	mx = base.B2i32(uint32(c) <= uint32(aD))
	if uint32(c) <= uint32(aD) {
		bi = mx
		bj = aD
		bk = ez
		goto d
	}
	fK = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	my = base.B2i32(0 <= fK)
	if 0 <= fK {
		goto d7
	}
	hO = -1
d8:
	eB = hO
	eC = my
	cC = aD + 1
	goto aM
d7:
	hO = fK
	goto d8
aE:
	m.StepsLeft = b - 1
	mA = Fn3608(m, aD, c, d)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		u = g
		v = o
		w = d
		x = fJ
		y = aD
		z = ez
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 7
		goto a
	}
	b5 = mA
	goto aF
aG:
	mD = base.B2i32(b5 <= 0)
	if b5 <= 0 {
		dn = mD
		do = aD
		dp = b5
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = mE
	goto aH
aI:
	m.StepsLeft = b - 1
	mG = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, aD, c, d)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		u = g
		v = o
		w = d
		x = eA
		y = aD
		z = b5
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 8
		goto a
	}
	hP = mG
	goto aJ
aK:
	hQ = aD
	goto aL
aN:
	mK = base.B2i32(eB != 92)
	if eB != 92 {
		bi = mK
		bj = cC
		bk = eC
		goto d
	}
	hR = base.B2i32(uint32(cC) < uint32(c))
	if uint32(cC) < uint32(c) {
		fE = hR
		aC = cC
		ev = eC
		goto ab
	}
	hS = hR
	goto aO
aP:
	if R != 0 {
		goto d9
	}
	hT = p
ea:
	X = g
	Y = o
	Z = d
	at = bi
	U = bj
	aa = bk
	V = c
	ab = aA
	ac = R
	ad = k
	ae = T
	af = hT
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
d9:
	hT = 0
	goto ea
aR:
	hV = 0
	eD = base.B2i32(R == hV)
	if eD != hV {
		aB = ax - 35
		goto aS
	}
	if ax == 91 {
		goto eb
	}
	if ax != 93 {
		goto w
	}
	if p != 0 {
		goto w
	}
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = eD
	ac = R - 1
	ad = k
	ae = T
	af = 0
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
eb:
	hW = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = eD
	ac = R + hW
	ad = k
	ae = T
	af = hW
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
w:
	if p == 1 {
		goto ec
	}
	hX = 0
ed:
	mN = base.B2i32(ax == 94)
	if ax == 94 {
		goto ee
	}
	hY = 0
ef:
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = mN
	V = c
	ab = eD
	ac = R
	ad = k
	ae = T
	af = hY
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
ec:
	hX = 2
	goto ed
ee:
	hY = hX
	goto ef
aT:
	switch aB {
	case 0:
		goto eg
	case 1, 2, 3, 4:
		bo = az
		gc = cD
		cb = ax
		cL = aB
		gd = R
		dv = T
		cM = t
		cN = q
		cO = r
		goto q
	case 5:
		S = az
		fS = ax
		b6 = R
		s = T
		goto bd
	default:
	}
	mP = base.B2i32(ax != 91)
	if ax != 91 {
		bo = az
		gc = mP
		cb = ax
		cL = aB
		gd = R
		dv = T
		cM = t
		cN = q
		cO = r
		goto q
	}
	hZ = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = aB
	ac = hZ
	ad = k
	ae = T
	af = hZ
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
eg:
	fL = 0
	if T != fL {
		cE = fL
		goto aU
	}
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = aB
	ac = fL
	ad = k
	ae = 0
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
aW:
	h1 = base.B2i32(uint32(aE) < uint32(c))
	if h1 != 0 {
		fM = h1
		goto aX
	}
	X = g
	Y = cD - g
	Z = d
	at = aE
	U = aE
	aa = eE
	V = c
	ab = aB
	ac = cE
	ad = k
	ae = 1
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
aY:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	mS = base.B2i32(0 <= fN)
	if 0 <= fN {
		goto eh
	}
	h2 = -1
ei:
	dg = h2
	fP = mS
	cG = aE + 1
	goto o
eh:
	h2 = fN
	goto ei
aZ:
	m.StepsLeft = b - 1
	mU = Fn3608(m, aE, c, d)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		u = g
		v = o
		w = d
		x = aE
		y = cD
		z = eE
		A = c
		B = aB
		C = cE
		D = fM
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 9
		goto a
	}
	cF = mU
	goto a0
a1:
	eF = eE
	goto a2
a3:
	if eF != 0 {
		h3 = eF
		goto a7
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)))
	eG = mY
	goto a4
a5:
	m.StepsLeft = b - 1
	m0 = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, aE, c, d)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		u = g
		v = o
		w = d
		x = aE
		y = cD
		z = eG
		A = c
		B = aB
		C = cE
		D = cF
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 10
		goto a
	}
	fO = m0
	goto a6
a8:
	h4 = h3
	h5 = aE
	goto a9
ba:
	h6 = 1
	h7 = base.B2i32(dg != 10)
	if dg != 10 {
		aE = cG
		eE = h7
		h0 = h6
		goto aV
	}
	fQ = h7
	fR = h6
	goto bb
bc:
	X = g
	Y = o
	Z = d
	at = cG
	U = cG
	aa = fQ
	V = c
	ab = aB
	ac = cE
	ad = k
	ae = fR
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
be:
	h8 = base.B2i32(uint32(c) <= uint32(S))
	if uint32(c) <= uint32(S) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = h8
		aY = fS
		aZ = c
		a0 = aB
		a1 = b6
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = t
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	eH = h8
	ar = base.B2i32(uint32(j) < 3)
	goto bf
bg:
	h9 = m7
	goto bh
bi:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 11) != 0 {
		goto ej
	}
	b7 = eH
ek:
	nb = m.G1
	if nb == 0 {
		goto el
	}
	b8 = aB
em:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(k == 12) != 0 {
		goto en
	}
	be = t
eo:
	nh = m.G1
	if nh == 0 {
		goto ep
	}
	fT = b7
	bL = b6
eq:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(k == 13) != 0 {
		goto er
	}
	cH = fT
es:
	nm = m.G1
	if nm == 0 {
		goto et
	}
	eI = cH
	di = b8
eu:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(k == 14) != 0 {
		goto ev
	}
	fU = bL
ew:
	ns = m.G1
	if ns == 0 {
		aN = eI
		ij = di
		bl = fU
		ik = be
		goto bm
	}
	ib = eI
	ic = di
	eJ = fU
	eK = be
	goto bj
ej:
	m.StepsLeft = b - 1
	m9 = Fn3608(m, S, c, d)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		u = g
		v = o
		w = d
		x = S
		y = eH
		z = ar
		A = c
		B = aB
		C = b6
		D = s
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 11
		goto a
	}
	b7 = m9
	goto ek
el:
	nc = base.B2i32(b7 <= 0)
	if b7 <= 0 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = b7
		aY = ar
		aZ = c
		a0 = nc
		a1 = b6
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = t
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = nd
	goto em
en:
	m.StepsLeft = b - 1
	nf = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, S, c, d)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		u = g
		v = o
		w = d
		x = S
		y = b7
		z = ar
		A = c
		B = b8
		C = b6
		D = s
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 12
		goto a
	}
	be = nf
	goto eo
ep:
	dh = S + b7
	ni = base.B2i32(uint32(c) <= uint32(dh))
	if uint32(c) <= uint32(dh) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ni
		aY = ar
		aZ = c
		a0 = b8
		a1 = dh
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	ia = base.B2i32(be != 63)
	if be != 63 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ia
		aY = ar
		aZ = c
		a0 = b8
		a1 = dh
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	fT = ia
	bL = dh
	goto eq
er:
	m.StepsLeft = b - 1
	nk = Fn3608(m, bL, c, d)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		u = g
		v = o
		w = d
		x = S
		y = fT
		z = ar
		A = c
		B = b8
		C = bL
		D = s
		E = p
		F = f
		G = e
		H = be
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 13
		goto a
	}
	cH = nk
	goto es
et:
	nn = base.B2i32(cH <= 0)
	if cH <= 0 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = cH
		aY = ar
		aZ = c
		a0 = nn
		a1 = bL
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	no = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = cH + bL
	di = no
	goto eu
ev:
	m.StepsLeft = b - 1
	nq = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, bL, c, d)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		u = g
		v = o
		w = d
		x = S
		y = eI
		z = ar
		A = c
		B = di
		C = bL
		D = s
		E = p
		F = f
		G = e
		H = be
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 14
		goto a
	}
	fU = nq
	goto ew
bk:
	dj = S + 1
	nu = base.B2i32(uint32(c) <= uint32(dj))
	if uint32(c) <= uint32(dj) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = dj
		aY = ar
		aZ = c
		a0 = nu
		a1 = eJ
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = eK
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	nv = base.B2i32(id != 63)
	if id != 63 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = dj
		aY = ar
		aZ = c
		a0 = nv
		a1 = eJ
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = eK
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	fV = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	nw = base.B2i32(0 <= fV)
	if 0 <= fV {
		goto ex
	}
	ie = -1
ey:
	ig = S + 2
	ih = nw
	ii = ie
	goto bl
ex:
	ie = fV
	goto ey
bn:
	bM = 0
	bN = 1
	bm = bl - 35
	switch bm {
	case 0:
	default:
		cg = g
		ch = o
		ci = d
		cW = S
		bU = aN
		e0 = ar
		cj = c
		e1 = bm
		br = bl
		ck = k
		bV = s
		cl = p
		cm = f
		cn = e
		co = bN
		cp = h
		bs = s
		cq = i
		bt = bM
		cr = l
		cs = n
		ct = j
		goto h
	case 4:
		dB = g
		dC = o
		cu = d
		i2 = S
		e2 = aN
		gC = ar
		aK = c
		dD = bm
		dE = bl
		dF = k
		dG = s
		dH = p
		cX = f
		cY = e
		dI = bN
		dJ = h
		dK = s
		dL = i
		dM = bM
		dN = l
		dO = n
		dP = j
		goto cm
	case 10:
		bp = S
		aF = aN
		cc = ar
		gp = bm
		cd = bl
		bq = s
		cP = bN
		cQ = s
		dw = bM
		goto r
	case 25:
		bu = g
		bv = o
		aH = d
		cv = S
		aI = aN
		ja = ar
		as = c
		e7 = bm
		c2 = bl
		bw = k
		aQ = s
		bx = p
		aR = f
		aS = e
		by = bN
		bz = h
		bA = s
		bB = i
		bC = bM
		bD = l
		bE = n
		bF = j
		goto cI
	case 62, 65, 70, 74, 82:
		iE = S
		iF = aN
		iG = ar
		iH = bm
		iI = bl
		gn = s
		iJ = bN
		iK = s
		iL = bM
		goto bX
	case 85:
		gg = S
		gh = aN
		gi = ar
		gj = bm
		gk = bl
		gl = s
		iC = bN
		iD = s
		gm = bM
		goto bV
	}
	il = 0
	im = base.B2i32(uint32(c) <= uint32(aN))
	if uint32(c) <= uint32(aN) {
		X = g
		Y = o
		Z = d
		at = im
		U = aN
		aa = ar
		V = c
		ab = bm
		ac = il
		ad = k
		ae = s
		af = p
		ag = f
		ah = e
		ai = bN
		aj = h
		ak = s
		al = i
		am = bM
		an = l
		ao = n
		ap = j
		goto b
	}
	in = im
	bO = bm
	bP = il
	bQ = bN
	bR = s
	bS = bM
	goto bo
bq:
	io = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if 0 <= io {
		goto ez
	}
	ip = -1
eA:
	dk = ip
	av = bf + 1
	goto bx
ez:
	ip = io
	goto eA
br:
	m.StepsLeft = b - 1
	nA = Fn3608(m, bf, c, d)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		u = g
		v = o
		w = d
		x = fW
		y = bf
		z = fX
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 15
		goto a
	}
	cI = nA
	goto bs
bt:
	nD = base.B2i32(cI <= 0)
	if cI <= 0 {
		iv = cI
		f2 = bf
		iw = nD
		goto bM
	}
	nE = *(*int32)(unsafe.Add(a, uint32(e)))
	eL = nE
	fY = cI + bf
	goto bu
bv:
	m.StepsLeft = b - 1
	nG = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, bf, c, d)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		u = g
		v = o
		w = d
		x = eL
		y = bf
		z = fY
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 16
		goto a
	}
	iq = nG
	goto bw
by:
	cJ = bf
	goto bz
bA:
	if cJ == 0 {
		goto eB
	}
	is = base.B2i32(uint32(av) < uint32(c))
	if is == 0 {
		dm = is
		ca = av
		bn = av
		goto e
	}
	dl = base.B2i32(f == 0)
	goto bB
eB:
	ir = base.B2i32(dk == 41)
	if dk == 41 {
		f1 = ir
		iu = cJ
		goto bK
	}
	dm = ir
	ca = av
	bn = av
	goto e
bC:
	it = nK
	goto bD
bE:
	m.StepsLeft = b - 1
	nM = Fn3608(m, av, c, d)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		u = g
		v = o
		w = d
		x = dl
		y = cJ
		z = av
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 17
		goto a
	}
	b9 = nM
	goto bF
bG:
	nP = base.B2i32(b9 <= 0)
	if b9 <= 0 {
		eN = nP
		f0 = b9
		goto p
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(e)))
	eM = nQ
	goto bH
bI:
	m.StepsLeft = b - 1
	nS = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, av, c, d)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		u = g
		v = o
		w = d
		x = eM
		y = b9
		z = av
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 18
		goto a
	}
	fZ = nS
	goto bJ
bL:
	X = g
	Y = o
	Z = d
	at = f1
	U = av
	aa = av
	V = c
	ab = bO
	ac = bP
	ad = k
	ae = s
	af = p
	ag = f
	ah = e
	ai = bQ
	aj = h
	ak = bR
	al = i
	am = bS
	an = l
	ao = n
	ap = j
	goto b
bN:
	ix = f2
	goto bO
bP:
	iy = base.B2i32(uint32(bn) < uint32(c))
	if uint32(bn) < uint32(c) {
		fW = iy
		bf = bn
		fX = ca
		goto bp
	}
	f3 = iy
	goto bQ
bR:
	if cK != 0 {
		goto eC
	}
	iz = p
eD:
	X = g
	Y = o
	Z = d
	at = dn
	U = do + 1
	aa = dp
	V = c
	ab = dq
	ac = cK
	ad = k
	ae = dr
	af = iz
	ag = f
	ah = e
	ai = ds
	aj = h
	ak = dt
	al = i
	am = du
	an = l
	ao = n
	ap = j
	goto b
eC:
	iz = 0
	goto eD
bT:
	if eO != 0 {
		goto eE
	}
	iA = p
eF:
	X = g
	Y = o
	Z = d
	at = f4
	U = f5 + 1
	aa = f6
	V = c
	ab = f7
	ac = eO
	ad = k
	ae = f8
	af = iA
	ag = f
	ah = e
	ai = f9
	aj = h
	ak = ga
	al = i
	am = gb
	an = l
	ao = n
	ap = j
	goto b
eE:
	iA = 0
	goto eF
bU:
	ge = 0
	if cb != 41 {
		goto eG
	}
	if h == 0 {
		goto eH
	}
	iB = 1
	gf = h - iB
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(gf)>>3)))))
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = int32(uint32(n3)>>(uint(gf&7)%32)) & iB
	af = p
	ag = f
	ah = e
	ai = cM
	aj = gf
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
eG:
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = dv
	af = p
	ag = f
	ah = e
	ai = cM
	aj = h
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
eH:
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = dv
	af = p
	ag = f
	ah = e
	ai = cM
	aj = h
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
bW:
	bp = gg
	aF = gh
	cc = gi
	gp = gj
	cd = gk
	bq = gl
	cP = 0
	cQ = 1
	dw = gm
	goto r
bY:
	iM = 0
	iN = gn
	goto bZ
b0:
	gq = base.B2i32(uint32(aF) < uint32(c))
	if gq != 0 {
		eP = gq
		goto b1
	}
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = aF
	e0 = cc
	cj = c
	e1 = gq
	br = cd
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = cP
	cp = h
	bs = cQ
	cq = i
	bt = 1
	cr = l
	cs = n
	ct = j
	goto h
b2:
	iO = n7
	goto b3
b4:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(k == 19) != 0 {
		goto eI
	}
	eQ = cc
eJ:
	ob = m.G1
	if ob == 0 {
		goto eK
	}
	eR = eQ
	dx = eP
eL:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(k == 20) != 0 {
		goto eM
	}
	gr = cd
eN:
	og = m.G1
	if og == 0 {
		gt = eR
		gu = dx
		gv = gr
		goto s
	}
	iR = eR
	iS = dx
	iT = gr
	goto b5
eI:
	m.StepsLeft = b - 1
	n9 = Fn3608(m, aF, c, d)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = aF
		z = cc
		A = c
		B = eP
		C = cd
		D = bq
		E = p
		F = f
		G = e
		H = cP
		I = h
		J = cQ
		K = i
		L = dw
		N = l
		O = n
		P = j
		Q = 19
		goto a
	}
	eQ = n9
	goto eJ
eK:
	iP = 0
	iQ = base.B2i32(iP < eQ)
	if iQ != iP {
		oc = *(*int32)(unsafe.Add(a, uint32(e)))
		eR = aF + eQ
		dx = oc
		goto eL
	}
	gt = aF + 1
	gu = iQ
	gv = -1
	goto s
eM:
	m.StepsLeft = b - 1
	oe = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, aF, c, d)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = aF
		z = eR
		A = c
		B = dx
		C = cd
		D = bq
		E = p
		F = f
		G = e
		H = cP
		I = h
		J = cQ
		K = i
		L = dw
		N = l
		O = n
		P = j
		Q = 20
		goto a
	}
	gr = oe
	goto eN
b6:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	oi = base.B2i32(0 <= gs)
	if 0 <= gs {
		goto eO
	}
	iU = -1
eP:
	iV = aF + 1
	iW = oi
	iX = iU
	goto b7
eO:
	iU = gs
	goto eP
b8:
	switch aO - 105 {
	case 0, 4:
		dy = bT
		cR = aP
		cS = bg
		dz = ce
		goto m
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto x
	case 15:
		goto eQ
	default:
	}
	if aO != 45 {
		goto x
	}
	dy = bT
	cR = 1
	cS = bg
	dz = ce
m:
	ok = base.B2i32(uint32(ay) < uint32(c))
	if uint32(ay) < uint32(c) {
		goto eR
	}
	eU = dy
	eV = cR
	eW = cS
	eX = 1
n:
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = ay
	e0 = ay
	cj = c
	e1 = eU
	br = aO
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = eV
	cp = h
	bs = eW
	cq = i
	bt = eX
	cr = l
	cs = n
	ct = j
	goto h
eR:
	if f == 0 {
		goto eS
	}
	gy = ok
	gz = dy
	cT = cR
	cU = cS
	cV = dz
	goto b9
x:
	eT = 1
	if aP != 0 {
		eU = bT
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	gw = aO - 97
	gx = base.B2i32(20 < uint32(gw))
	if 20 < uint32(gw) {
		eU = gx
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	if int32(1)<<(uint(gw)%32)&1048585 == 0 {
		eU = gx
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	dy = gx
	cR = 0
	cS = bg
	dz = eT
	goto m
eQ:
	dy = bT
	cR = aP
	cS = base.B2i32(aP == 0)
	dz = ce
	goto m
eS:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	ol = base.B2i32(0 <= eY)
	if 0 <= eY {
		goto eT
	}
	iY = -1
eU:
	eS = eY
	ay = ay + 1
	bT = ol
	aO = iY
	aP = cR
	bg = cS
	ce = dz
	goto g
eT:
	iY = eY
	goto eU
ca:
	m.StepsLeft = b - 1
	on = Fn3608(m, ay, c, d)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = gy
		z = ay
		A = c
		B = gz
		C = aO
		D = bq
		E = p
		F = f
		G = e
		H = cT
		I = h
		J = cU
		K = i
		L = cV
		N = l
		O = n
		P = j
		Q = 21
		goto a
	}
	cf = on
	goto cb
cc:
	eZ = gz
	goto cd
ce:
	if eZ != 0 {
		gB = eZ
		iZ = aO
		goto cj
	}
	or = *(*int32)(unsafe.Add(a, uint32(e)))
	dA = or
	goto cf
cg:
	m.StepsLeft = b - 1
	ot = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, ay, c, d)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = cf
		z = ay
		A = c
		B = dA
		C = aO
		D = bq
		E = p
		F = f
		G = e
		H = cT
		I = h
		J = cU
		K = i
		L = cV
		N = l
		O = n
		P = j
		Q = 22
		goto a
	}
	gA = ot
	goto ch
ci:
	eS = cf
	ay = cf + ay
	bT = dA
	aO = gA
	aP = cT
	bg = cU
	ce = cV
	goto g
ck:
	eS = cf
	ay = ay + 1
	bT = gB
	aO = -1
	aP = cT
	bg = cU
	ce = cV
	goto g
cl:
	i0 = base.B2i32(br != 58)
	if i0 == 0 {
		goto eV
	}
	i1 = base.B2i32(bt&base.B2i32(br == 41) == 0)
	if bt&base.B2i32(br == 41) == 0 {
		dS = cg
		dT = ch
		dU = ci
		c5 = cW
		dV = bU
		dW = i1
		dX = cj
		dY = br
		dZ = ck
		c6 = bV
		d0 = cl
		d1 = cm
		d2 = cn
		d3 = co
		bH = cp
		d4 = bs
		cw = cq
		d5 = bt
		d6 = cr
		c7 = cs
		d7 = ct
		c8 = bV
		goto k
	}
	X = cg
	Y = ch
	Z = ci
	at = cW
	U = bU
	aa = i1
	V = cj
	ab = bV
	ac = 0
	ad = ck
	ae = bs
	af = cl
	ag = cm
	ah = cn
	ai = co
	aj = cp
	ak = bs
	al = cq
	am = bt
	an = cr
	ao = cs
	ap = ct
	goto b
eV:
	dS = cg
	dT = ch
	dU = ci
	c5 = bU
	dV = bU
	dW = i0
	dX = cj
	dY = br
	dZ = ck
	c6 = bV
	d0 = cl
	d1 = cm
	d2 = cn
	d3 = co
	bH = cp
	d4 = bs
	cw = cq
	d5 = bt
	d6 = cr
	c7 = cs
	d7 = ct
	c8 = bs
	goto k
cn:
	e3 = i2
	goto co
cp:
	i3 = oy
	goto cq
cs:
	oB = base.B2i32(uint32(aK) <= uint32(aG))
	if uint32(aK) <= uint32(aG) {
		c0 = -1
		bW = aG
		c1 = oB
		goto i
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	oC = base.B2i32(0 <= gF)
	if 0 <= gF {
		goto eW
	}
	i4 = -1
eX:
	c0 = i4
	bW = aG + 1
	c1 = oC
	goto i
eW:
	i4 = gF
	goto eX
ct:
	m.StepsLeft = b - 1
	oE = Fn3608(m, aG, aK, cu)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		u = dB
		v = dC
		w = cu
		x = gD
		y = aG
		z = gE
		A = aK
		B = dD
		C = dE
		D = dG
		E = dH
		F = cX
		G = cY
		H = dI
		I = dJ
		J = dK
		K = dL
		L = dM
		N = dN
		O = dO
		P = dP
		Q = 23
		goto a
	}
	cZ = oE
	goto cu
cv:
	e4 = gD
	goto cw
cx:
	if e4 != 0 {
		i5 = e4
		goto cC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cY)))
	e5 = oI
	goto cy
cz:
	m.StepsLeft = b - 1
	oK = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, aG, aK, cu)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		u = dB
		v = dC
		w = cu
		x = e5
		y = aG
		z = cZ
		A = aK
		B = dD
		C = dE
		D = dG
		E = dH
		F = cX
		G = cY
		H = dI
		I = dJ
		J = dK
		K = dL
		L = dM
		N = dN
		O = dO
		P = dP
		Q = 24
		goto a
	}
	gG = oK
	goto cA
cB:
	c0 = gG
	bW = aG + cZ
	c1 = cZ
	goto i
cD:
	i6 = -1
	i7 = aG + 1
	goto cE
cF:
	oP = base.B2i32(c0 == 39)
	if c0 == 39 {
		gH = oP
		dQ = bW
		e6 = c1
		goto t
	}
	i8 = base.B2i32(uint32(bW) < uint32(aK))
	if uint32(bW) < uint32(aK) {
		gD = i8
		aG = bW
		gE = c1
		goto cr
	}
	i9 = i8
	goto cG
cH:
	aT = dB
	aU = dC
	aV = cu
	aW = dQ
	aX = dQ
	aY = e6
	aZ = aK
	a0 = dD
	a1 = dE
	a2 = dF
	aL = dG
	a3 = dH
	a4 = cX
	a5 = cY
	a6 = dI
	a7 = dJ
	a8 = dK
	a9 = dL
	ba = dM
	bb = dN
	bc = dO
	bd = dP
	goto c
cJ:
	jb = base.B2i32(uint32(as) <= uint32(aI))
	if uint32(as) <= uint32(aI) {
		aT = bu
		aU = bv
		aV = aH
		aW = cv
		aX = aI
		aY = jb
		aZ = as
		a0 = e7
		a1 = c2
		a2 = bw
		aL = aQ
		a3 = bx
		a4 = aR
		a5 = aS
		a6 = by
		a7 = bz
		a8 = bA
		a9 = bB
		ba = bC
		bb = bD
		bc = bE
		bd = bF
		goto c
	}
	gI = jb
	goto cK
cL:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	oT = base.B2i32(0 <= gJ)
	if 0 <= gJ {
		goto eY
	}
	jc = -1
eZ:
	dR = aI + 1
	gL = oT
	bG = jc
	goto cS
eY:
	jc = gJ
	goto eZ
cM:
	m.StepsLeft = b - 1
	oV = Fn3608(m, aI, as, aH)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		u = bu
		v = bv
		w = aH
		x = cv
		y = aI
		z = gI
		A = as
		B = e7
		C = c2
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 25
		goto a
	}
	c3 = oV
	goto cN
cO:
	oY = base.B2i32(c3 <= 0)
	if c3 <= 0 {
		jf = c3
		jg = oY
		jh = c2
		goto cU
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	gK = aI + c3
	e8 = oZ
	goto cP
cQ:
	m.StepsLeft = b - 1
	o1 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, aI, as, aH)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		u = bu
		v = bv
		w = aH
		x = cv
		y = aI
		z = gK
		A = as
		B = e8
		C = c2
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 26
		goto a
	}
	jd = o1
	goto cR
cT:
	o4 = base.B2i32(bG == 33)
	if bG == 33 {
		aT = bu
		aU = bv
		aV = aH
		aW = cv
		aX = o4
		aY = dR
		aZ = as
		a0 = gL
		a1 = bG
		a2 = bw
		aL = aQ
		a3 = bx
		a4 = aR
		a5 = aS
		a6 = by
		a7 = bz
		a8 = bA
		a9 = bB
		ba = bC
		bb = bD
		bc = bE
		bd = bF
		goto c
	}
	je = base.B2i32(bG == 61)
	if bG == 61 {
		dS = bu
		dT = bv
		dU = aH
		c5 = cv
		dV = je
		dW = dR
		dX = as
		dY = bG
		dZ = bw
		c6 = aQ
		d0 = bx
		d1 = aR
		d2 = aS
		d3 = by
		bH = bz
		d4 = bA
		cw = bB
		d5 = bC
		d6 = bD
		c7 = bE
		d7 = bF
		c8 = aQ
		goto k
	}
	gM = je
	e9 = dR
	fa = aQ
	fb = bG
	goto cX
cV:
	ji = jf
	goto cW
cY:
	fc = cv
	goto cZ
c0:
	jj = o6
	goto c1
c3:
	o9 = base.B2i32(uint32(as) <= uint32(aJ))
	if uint32(as) <= uint32(aJ) {
		ff = o9
		bX = -1
		bY = aJ
		goto j
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	pa = base.B2i32(0 <= gP)
	if 0 <= gP {
		goto e0
	}
	jk = -1
e1:
	ff = pa
	bX = jk
	bY = aJ + 1
	goto j
e0:
	jk = gP
	goto e1
c4:
	m.StepsLeft = b - 1
	pc = Fn3608(m, aJ, as, aH)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		u = bu
		v = bv
		w = aH
		x = gN
		y = gO
		z = aJ
		A = as
		B = fa
		C = fb
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 27
		goto a
	}
	c4 = pc
	goto c5
c6:
	fd = gO
	goto c7
c8:
	if fd != 0 {
		jl = fd
		goto dd
	}
	pg = *(*int32)(unsafe.Add(a, uint32(aS)))
	fe = pg
	goto c9
da:
	m.StepsLeft = b - 1
	pi = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, aJ, as, aH)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		u = bu
		v = bv
		w = aH
		x = c4
		y = fe
		z = aJ
		A = as
		B = fa
		C = fb
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 28
		goto a
	}
	gQ = pi
	goto db
dc:
	ff = c4
	bX = gQ
	bY = c4 + aJ
	goto j
de:
	jm = -1
	jn = aJ + 1
	goto df
dg:
	pn = base.B2i32(bX == 62)
	if bX == 62 {
		gR = pn
		gS = bX
		fg = bY
		goto u
	}
	jo = base.B2i32(uint32(bY) < uint32(as))
	if uint32(bY) < uint32(as) {
		gN = jo
		gO = bX
		aJ = bY
		goto c2
	}
	jp = jo
	goto dh
di:
	jq = gR
	goto dj
dk:
	jr = a0
	goto dl
dm:
	if uint32(c7) < uint32(bH) {
		j3 = dS
		j4 = dT
		j5 = dU
		j6 = c5
		j7 = dV
		j8 = dW
		j9 = dX
		ka = c8
		kb = dY
		kc = dZ
		kd = c6
		ke = d0
		kf = d1
		kg = d2
		kh = d3
		ki = bH
		kj = d4
		kk = cw
		kl = d5
		km = d6
		kn = c7
		ko = d7
		goto ds
	}
	fh = 0
	js = int32(uint32(bH) >> 3)
	fi = bH & 7
	jt = base.B2i32(fi == fh)
	if jt == fh {
		goto e2
	}
	gT = fh
	jw = jt
e3:
	ps = int32(int64(c6<<(uint(fi)%32)) | int64(gT))
	*(*uint8)(unsafe.Add(a, uint32(cw+js))) = uint8(ps)
	jx = c5
	jy = gT
	jz = fh
	jA = c8
	jB = fi
	jC = bH + 1
	jD = jw
	goto dn
e2:
	ju = -1
	jv = int32(int64(ju<<(uint(fi)%32)) ^ int64(ju))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(js+cw))))
	gT = jv & pr
	jw = jv
	goto e3
do:
	jE = base.B2i32(uint32(U) < uint32(V))
	if uint32(U) < uint32(V) {
		g = X
		o = Y
		d = Z
		fB = jE
		aM = U
		fC = aa
		c = V
		df = ab
		R = ac
		k = ad
		T = ae
		p = af
		f = ag
		e = ah
		t = ai
		h = aj
		q = ak
		i = al
		r = am
		l = an
		n = ao
		j = ap
		goto O
	}
	jF = jE
	goto dp
dr:
	gV = fj + 12
	pv = *(*int32)(unsafe.Add(a, uint32(gV)))
	if pv == 0 {
		goto y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(gV)))
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(gV))) = j1
	if j0 == j1 {
		goto y
	}
	j2 = j0 + 4
	pw = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, pw)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = fj + 16
	m.StepsLeft = b
	return gU
dt:
	py = *(*int32)(unsafe.Add(a, _consts[95]))
	gW = py
	goto du
dv:
	m.StepsLeft = b - 1
	Fn3992(m, gW, 16808784, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		u = gW
		v = j4
		w = j5
		x = j6
		y = j7
		z = j8
		A = j9
		B = ka
		C = kb
		D = kd
		E = ke
		F = kf
		G = kg
		H = kh
		I = ki
		J = kj
		K = kk
		L = kl
		N = km
		O = kn
		P = ko
		Q = 29
		goto a
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7953(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
}
