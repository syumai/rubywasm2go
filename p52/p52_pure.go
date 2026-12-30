package p52

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p42"
	"math"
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
	Ak = Fn4463(m, f8, 8, 40)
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
	AC = Fn6973(m, 17211264, 107, lx)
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
	AF = Fn6077(m, aU)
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
	AI = 18684120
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
	Fn8806(m, em)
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
	Bh = Fn7939(m, 16858009, 5)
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
	Bm = Fn8625(m, eo, gc, qy, ax)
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
	BQ = Fn7621(m, gf, gg, ge)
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
	Fn3993(m, lM, 16910062, 0)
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
	Cy = Fn7621(m, gk, gl, gj)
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
	Fn3993(m, lW, 16910062, 0)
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
	Dg = Fn7621(m, gq, gr, gp)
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
	Fn3993(m, l7, 16910062, 0)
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
	DY = Fn7621(m, gv, gw, gu)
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
	Fn3993(m, mh, 16910062, 0)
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
	EG = Fn7621(m, gA, gB, gz)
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
	Fn3993(m, mr, 16910062, 0)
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
	Fo = Fn7621(m, gF, gG, gE)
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
	Fn3993(m, mB, 16910062, 0)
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
	F6 = Fn7621(m, gK, gL, gJ)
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
	Fn3993(m, mL, 16910062, 0)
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
	GO = Fn7621(m, gP, gQ, gO)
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
	Fn3993(m, mV, 16910062, 0)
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
	Hd = Fn7939(m, 16832027, 4)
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
	Hh = Fn7945(m, mX)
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
	HE = Fn7606(m, gW)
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
	Fn7610(m, gX)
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
	HP = Fn3281(m, gZ, gY, g0, 0, cI, 7)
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
	Fn3286(m, g1)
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
	H9 = Fn4775(m, c, eq, y)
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
	Ig = Fn7939(m, 16838059, 3)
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
	Ik = Fn7945(m, m2)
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
	IH = Fn7606(m, hd)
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
	Fn7610(m, he)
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
	IS = Fn3281(m, hg, hf, hh, 0, cL, 7)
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
	Fn3286(m, hi)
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
	Jc = Fn4775(m, c, ev, hp)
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
	Jj = Fn7939(m, 16781491, 4)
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
	Jn = Fn7945(m, m7)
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
	JK = Fn7606(m, hv)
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
	Fn7610(m, hw)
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
	JV = Fn3281(m, hy, hx, hz, 0, cO, 7)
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
	Fn3286(m, hA)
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
	Kf = Fn4775(m, c, eA, hH)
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
	Km = Fn7939(m, 16820343, 4)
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
	Kq = Fn7945(m, nc)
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
	KN = Fn7606(m, hN)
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
	Fn7610(m, hO)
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
	KY = Fn3281(m, hQ, hP, hR, 0, cR, 7)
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
	Fn3286(m, hS)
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
	Li = Fn4775(m, c, eG, hZ)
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
	Lp = Fn7939(m, 16844650, 3)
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
	Lt = Fn7945(m, nh)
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
	LQ = Fn7606(m, h5)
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
	Fn7610(m, h6)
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
	L2 = Fn3281(m, h8, h7, h9, 0, cU, 7)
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
	Fn3286(m, ia)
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
	Mr = Fn4775(m, c, eM, ii)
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
	My = Fn7939(m, 16908399, 3)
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
	MC = Fn7945(m, nm)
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
	MZ = Fn7606(m, io)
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
	Fn7610(m, ip)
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
	Na = Fn3281(m, ir, iq, is, 0, cX, 7)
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
	Fn3286(m, it)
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
	Nu = Fn4775(m, c, eS, iA)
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
	NB = Fn7939(m, 16840937, 12)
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
	NF = Fn7945(m, nr)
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
	N1 = Fn3287(m, cZ, 10, ug)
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
	N7 = Fn7939(m, 16958802, 2)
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
	Od = Fn3269(m, e4)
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
	Oh = Fn8625(m, 21, e3, un, e1)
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
	Ok = Fn6903(m, c1, iD)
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
	Oy = Fn4775(m, c, eY, iE)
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
	OE = Fn7939(m, 16875958, 4)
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
	OI = Fn7945(m, ny)
	a = m.M
	b = m.StepsLeft
	iF = OI
	goto gp
gq:
	m.StepsLeft = b - 1
	OK = Fn4775(m, c, iF, x)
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
	OQ = Fn7939(m, 16795616, 6)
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
	OU = Fn7945(m, nA)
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
	Fn4004(m, uv, 16843777, 0)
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
	O4 = Fn4775(m, c, c3, c4)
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
	Pb = Fn6973(m, 17211376, 65, uy)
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
	Pe = Fn6077(m, aV)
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
	Ph = 18684124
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
	Fn8806(m, fd)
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
	PQ = Fn7939(m, 16858009, 5)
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
	PV = Fn8625(m, ff, iL, uF, av)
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
	Qp = Fn7621(m, iO, iP, iN)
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
	Fn3993(m, nQ, 16910062, 0)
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
	Q7 = Fn7621(m, iT, iU, iS)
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
	Fn3993(m, n0, 16910062, 0)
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
	RP = Fn7621(m, iY, iZ, iX)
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
	Fn3993(m, oa, 16910062, 0)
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
	Sx = Fn7621(m, i3, i4, i2)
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
	Fn3993(m, ok, 16910062, 0)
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
	Tf = Fn7621(m, i8, i9, i7)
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
	Fn3993(m, ou, 16910062, 0)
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
	TB = Fn7939(m, 16820343, 4)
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
	TF = Fn7945(m, ow)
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
	T2 = Fn7606(m, jf)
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
	Fn7610(m, jg)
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
	Ud = Fn3281(m, ji, jh, jj, 0, dx, 7)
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
	Fn3286(m, jk)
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
	Ux = Fn4775(m, c, fh, dz)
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
	UD = Fn7939(m, 16844650, 3)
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
	UH = Fn7945(m, oB)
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
	U4 = Fn7606(m, jv)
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
	Fn7610(m, jw)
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
	Vf = Fn3281(m, jy, jx, jz, 0, dB, 7)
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
	Fn3286(m, jA)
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
	Vz = Fn4775(m, c, fm, H)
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
	VG = Fn7939(m, 16908399, 3)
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
	VK = Fn7945(m, oG)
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
	V7 = Fn7606(m, jM)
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
	Fn7610(m, jN)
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
	Wi = Fn3281(m, jP, jO, jQ, 0, dE, 7)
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
	Fn3286(m, jR)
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
	WC = Fn4775(m, c, fr, jY)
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
	WJ = Fn7939(m, 16840937, 12)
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
	WN = Fn7945(m, oL)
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
	W9 = Fn3287(m, dG, 10, wR)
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
	Xf = Fn7939(m, 16958802, 2)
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
	Xl = Fn3269(m, fC)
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
	Xp = Fn8625(m, 21, fB, wY, fz)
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
	Xs = Fn6903(m, dI, j1)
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
	XG = Fn4775(m, c, fw, j2)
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
	XM = Fn7939(m, 16875958, 4)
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
	XQ = Fn7945(m, oS)
	a = m.M
	b = m.StepsLeft
	j3 = XQ
	goto oR
oS:
	m.StepsLeft = b - 1
	XS = Fn4775(m, c, j3, C)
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
	XY = Fn7939(m, 16795616, 6)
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
	X2 = Fn7945(m, oU)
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
	Fn4004(m, w6, 16843777, 0)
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
	Yc = Fn4775(m, c, dK, dL)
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
	Yj = Fn6973(m, 17211456, 67, w9)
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
	Ym = Fn6077(m, aY)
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
	Yp = 18684128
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
	Fn8806(m, fL)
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
	YY = Fn7939(m, 16858009, 5)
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
	Y3 = Fn8625(m, aZ, j8, xg, F)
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
	Zw = Fn7621(m, kb, kc, ka)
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
	Fn3993(m, pb, 16910062, 0)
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
	aae = Fn7621(m, kg, kh, kf)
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
	Fn3993(m, pl, 16910062, 0)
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
	aaW = Fn7621(m, kl, km, kk)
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
	Fn3993(m, pv, 16910062, 0)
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
	abE = Fn7621(m, kq, kr, kp)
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
	Fn3993(m, pF, 16910062, 0)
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
	ab1 = Fn7939(m, 16838059, 3)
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
	ab5 = Fn7945(m, pH)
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
	acs = Fn7606(m, ky)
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
	Fn7610(m, kz)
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
	acD = Fn3281(m, kB, kA, kC, 0, d9, 7)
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
	Fn3286(m, kD)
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
	acX = Fn4775(m, c, fO, kK)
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
	ac4 = Fn7939(m, 16781491, 4)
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
	ac8 = Fn7945(m, pM)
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
	adv = Fn7606(m, kQ)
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
	Fn7610(m, kR)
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
	adG = Fn3281(m, kT, kS, kU, 0, ec, 7)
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
	Fn3286(m, kV)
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
	ad0 = Fn4775(m, c, fT, k2)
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
	ad7 = Fn7939(m, 16781491, 4)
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
	aeb = Fn7945(m, pR)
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
	aey = Fn7606(m, k8)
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
	Fn7610(m, k9)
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
	aeJ = Fn3281(m, lb, la, lc, 0, ef, 7)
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
	Fn3286(m, ld)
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
	ae3 = Fn4775(m, c, fZ, lk)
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
	ae9 = Fn7939(m, 16875958, 4)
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
	afd = Fn7945(m, pX)
	a = m.M
	b = m.StepsLeft
	ll = afd
	goto dr
ds:
	m.StepsLeft = b - 1
	aff = Fn4775(m, c, ll, E)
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
	afl = Fn7939(m, 16795616, 6)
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
	afp = Fn7945(m, pZ)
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
	Fn4004(m, zb, 16843777, 0)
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
	afz = Fn4775(m, c, ei, f5)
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
	Fn8653(m, p5, p4, zj, p0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16979411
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
	dp = Fn9848(m, 16)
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
	an = Fn9848(m, fC)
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
	ao = Fn9848(m, fD)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831810
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q0
	lP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16951765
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831810
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q2 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q2
	lW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16951765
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
	nH = Fn9848(m, ei)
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
	nG = Fn9851(m, eh, ei)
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
	nQ = Fn9848(m, eo)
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
	nP = Fn9851(m, cX, eo)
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
	n3 = Fn9848(m, ev)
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
	n2 = Fn9851(m, cZ, ev)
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
	os = Fn9848(m, eG)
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
	or = Fn9851(m, eF, eG)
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
	oY = Fn9848(m, eQ)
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
	oX = Fn9851(m, eP, eQ)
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
	ps = Fn9848(m, e7)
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
	pr = Fn9851(m, dc, e7)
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
	pE = Fn9848(m, fd)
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
	pD = Fn9851(m, de, fd)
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
	Fn9849(m, kk)
	a = m.M
	d = m.StepsLeft
	goto eF
eG:
	m.StepsLeft = d - 1
	Fn9849(m, kl)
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
	pU = Fn9848(m, fj)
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
	pT = Fn9851(m, br, fj)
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
	Fn9849(m, dl)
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
	Fn9849(m, dk)
	a = m.M
	d = m.StepsLeft
	b1 = dk
	goto j
fs:
	m.StepsLeft = d - 1
	Fn9753(m, 16846733, 16908871, 586, 16868552)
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
	Fn9849(m, kC)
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
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 16831810
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	rd = *(*int64)(unsafe.Add(a, uint32(aA)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rd
	qK = *(*int32)(unsafe.Add(a, uint32(aA)+152))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = qK
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16855479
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
	Fn9849(m, kJ)
	a = m.M
	d = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = d - 1
	Fn9849(m, kK)
	a = m.M
	d = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = d - 1
	Fn9849(m, kL)
	a = m.M
	d = m.StepsLeft
	goto b5
b7:
	m.G0 = fp + 160
	m.StepsLeft = d
	return fq
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a3 = bJ + 18538996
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
	a6 = av + 18538996
	if a6 == 0 {
		al = s
		am = av
		an = a6
		goto h
	}
	cL = av + 18538992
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
	fS = Fn7102(m, O, u, k)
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
	aI = H + 18538996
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
	ap = *(*int32)(unsafe.Add(a, uint32(bl+(H+18539000))))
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
	if bn+18112308 == 0 {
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
	base.MemoryCopy(m, bm+4, bn+18112312, dg)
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
	if K+18141728 == -8 {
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
	cy = ar + 18112308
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
	bj = R + 18112308
	f7 = base.B2i32(bj == 0)
	if bj == 0 {
		o = P
		w = R
		q = j
		x = bj
		y = f7
		goto b
	}
	aJ = R + 18112304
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
	g = bH + 18143164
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
	ho = Fn7102(m, ai, u, k)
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
	V = L + 18141728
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
	hS = Fn7102(m, a5, u, k)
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
	h = bR + 18143164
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
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 80709
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16838181
	eE = c - -64
	eF = 11
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, eE)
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
	oA = Fn2006(m, bw, f, eH, 0)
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
	oK = Fn1753(m, be)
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
	oR = Fn1754(m, be)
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
	oV = Fn1755(m, be)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 80765
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838181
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
	Fn1658(m, 11, 16913046, c)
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
	pe = Fn2013(m, aG, P, cZ, 0)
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
	pq = Fn1753(m, aS)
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
	px = Fn1754(m, aS)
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
	pB = Fn1755(m, aS)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 80794
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838181
	c7 = c + 16
	e1 = 11
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, c7)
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
	pV = Fn1753(m, aR)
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
	p2 = Fn1754(m, aR)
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
	p6 = Fn1755(m, aR)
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
	qh = Fn1753(m, aU)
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
	qo = Fn1754(m, aU)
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
	qs = Fn1755(m, aU)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 80828
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16838181
	de = c + 48
	ff = 11
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, de)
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
	qF = Fn2013(m, aN, fg, df, 0)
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
	qN = Fn1753(m, aI)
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
	qU = Fn1754(m, aI)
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
	qY = Fn1755(m, aI)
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
	Fn1719(m, hB)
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
	Fn1719(m, hG)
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
	sx = Fn1753(m, bg)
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
	sG = Fn1754(m, cs)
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
	sK = Fn1755(m, hO)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 80893
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16838181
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
	Fn1658(m, 11, 16913046, dz)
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
	tc = Fn1753(m, aY)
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
	tj = Fn1754(m, aY)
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
	tn = Fn1755(m, aY)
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
	tz = Fn2013(m, aK, bB, d, bC)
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
	tZ = Fn1753(m, bj)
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
	t8 = Fn1754(m, cA)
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
	uc = Fn1755(m, im)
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
	Fn1719(m, is)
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
	Fn1719(m, f2)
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
	vd = Fn1753(m, bc)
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
	vk = Fn1754(m, bc)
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
	vo = Fn1755(m, bc)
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
	vA = Fn2013(m, T, bk, f9, bd)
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
	vZ = Fn1753(m, bm)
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
	v8 = Fn1754(m, cK)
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
	wc = Fn1755(m, iS)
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
	Fn1719(m, iY)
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
	w2 = Fn2013(m, T, gg, d, bd)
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
	xs = Fn1753(m, bn)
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
	xB = Fn1754(m, cN)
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
	xF = Fn1755(m, i6)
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
	Fn1719(m, jc)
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
	Fn1719(m, gO)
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
	Fn1719(m, jf)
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
func Fn2532(m *base.Module, l0 int32, l1 int32) {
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
	oU = Fn1684(m, fZ, fl)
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
	pk = Fn2555(m, h, gG, g, eL, B, V, eM)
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
	p6 = Fn2555(m, f, hc, u, 128, hd, e3, e4)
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
	ql = Fn2555(m, f, aO, u, 2048, e8, e7, hl)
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
	qB = Fn2555(m, f, D, u, 0, fa, hn, fb)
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
	Fn1663(m, aQ, r)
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
	q1 = 18699368
	q2 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = q2 - jx
	q3 = 18699404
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
	Fn1725(m, cu, 16838122, 0)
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
	Fn1663(m, aR, E)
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
	ru = 18699368
	rv = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = rv - jB
	rw = 18699404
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
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	lM = Fn1858(m, b, 17, am, eH, eH)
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
	lV = Fn2289(m, b, 91, dp, ay, do, aF, -9)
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
	l9 = Fn1858(m, b, 14, bu, ad, bu)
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
	gZ = 18699784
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
	mm = Fn1858(m, b, 81, a3, ay, cm)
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
	mu = Fn1858(m, b, 72, g7, am, 0)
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
	mG = Fn1858(m, b, 60, bz, ad, hf)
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
	mW = Fn1858(m, b, 98, aw, cr, ag)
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
	nv = Fn1858(m, aG, dy, dz, dA, dB)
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
	nV = Fn1858(m, b, 128, an, ak, 0)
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
	n3 = Fn1858(m, b, 129, an, ag, ak)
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
	oi = Fn1858(m, b, 72, h6, cE, 0)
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
	ou = Fn2289(m, b, 98, dL, cG, al, dM, cG)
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
	o0 = Fn1858(m, aI, dO, dP, dQ, dR)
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
	pO = Fn1846(m, bd, dX, dY, dZ, d0, d1)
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
	d2 = 16921212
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
	qv = Fn1740(m, d4, d2, cK)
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
	qB = Fn2289(m, fy, 192, d5, fz, 0, fx, -7)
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
	qZ = Fn1858(m, cQ, 80, bj, bm, bl)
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
	rb = Fn1858(m, cT, 80, cU, aW, aV)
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
	rl = Fn1858(m, b, 12, cX, jh, jh)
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
	rB = Fn1858(m, b, 85, bo, bp, 0)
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
	rN = Fn1858(m, b, 98, aq, b3, aK)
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
	rY = Fn1858(m, b, 140, c8, aK, 0)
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
	sa = Fn1858(m, b, 82, b8, b7, 0)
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
	sj = Fn1858(m, b, 127, ah, ar, 0)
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
	sr = Fn1858(m, b, 98, G, aa, af)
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
	sW = Fn1858(m, aQ, ew, ex, ey, ez)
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
	ts = Fn1858(m, b, 62, cd, dk, 0)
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
	Fn2437(m, df, b, dh)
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
	tK = Fn1858(m, b, 68, dj, k4, k4)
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
func Fn2830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, pU, pV, pW, pX, pY, I, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, H int32
	var jQ, jR, dp, ej, jS, hC, hD, dq, bj, jT, bF, ay, az, bk, bu, jU int32
	var aA, bl, bv, aB, bw, aC, aD, qn, qo, qp, qq, qr, qs, qt, aE, qu int32
	var qv, jV, jW, hE, ek, J, qw, jX, jY, qx, jZ, qy, j0, hF, bx, T int32
	var qz, j1, qA, qB, U, qC, j2, fy, V, qD, j3, j4, j5, fz, fA, qE int32
	var j6, fB, hG, qF, j7, j8, dr, el, j9, em, ka, qG, kb, fC, ch, qH int32
	var qI, fD, qJ, qK, fE, qL, qM, kc, qN, hH, qO, qP, qQ, qR, qS, kd int32
	var ke, kf, hI, qT, qU, fF, qV, qW, qX, qY, kg, kh, en, qZ, ki, fG int32
	var kj, kk, kl, km, kn, fH, fI, fJ, fK, q0, q1, fL, q2, q3, fM, q4 int32
	var q5, q6, hJ, q7, q8, ko, q9, ra, kp, kq, kr, ks, hK, rb, rc, fN int32
	var rd, re, kt, ku, kv, kw, kx, rf, ky, eo, ep, eq, er, rg, rh, fO int32
	var ri, kz, hL, rj, kA, fP, kB, fQ, kC, hM, hN, fR, kD, es, et, kE int32
	var fS, kF, kG, kH, rk, hO, hP, rl, kI, kJ, kK, rm, hQ, hR, rn, kL int32
	var fT, fU, fV, kM, kN, hS, hT, hU, ro, hV, kO, rp, eu, ev, ew, ex int32
	var hW, kP, kQ, kR, kS, kT, hX, kU, kV, hY, hZ, kW, h0, kX, kY, kZ int32
	var h1, rq, rr, rs, fW, ds, ci, cj, ck, bY, cl, cm, bZ, cn, co, cp int32
	var b0, cq, rt, ru, rv, rw, ey, rx, k0, ry, k1, rz, rA, ez, rB, fX int32
	var k2, k3, k4, k5, k6, bG, O, k7, eA, eB, bm, cr, cs, ct, cu, cv int32
	var cw, bH, k8, k9, cx, bI, b1, la, b2, b3, lb, cy, cz, cA, rC, h2 int32
	var eC, cB, rD, rE, lc, ld, rF, rG, rH, eD, b4, le, h3, lf, rI, rJ int32
	var lg, rK, lh, rL, rM, li, dt, rN, lj, lk, ll, lm, rO, h4, eE, b5 int32
	var bn, b6, b7, rP, rQ, fY, rR, rS, rT, ln, fZ, eF, lo, lp, rU, rV int32
	var du, f0, eG, eH, rW, lq, lr, ls, lt, R, lu, cC, f1, by, c, aF int32
	var aV, bo, aW, bJ, ac, W, P, S, bz, X, aX, au, aY, aG, av, aH int32
	var ad, aN, rX, bK, h5, lv, lw, lx, h6, ly, eI, lz, f2, lA, h7, lB int32
	var lC, h8, f3, lD, lE, lF, lG, lH, lI, rY, lJ, bL, f4, Y, rZ, f5 int32
	var r0, r1, h9, ia, r2, r3, r4, f6, r5, cD, lK, lL, lM, lN, r6, aO int32
	var ib, r7, ic, r8, id, lO, bM, ie, lP, lQ, lR, ig, lS, eJ, lT, f7 int32
	var lU, ih, lV, lW, ii, f8, lX, lY, lZ, l1, l2, r9, l3, sa, eK, eL int32
	var l4, ij, cE, dv, sb, sc, sd, f9, se, l5, l6, l7, l8, l9, ma, mb int32
	var sf, mc, b8, bA, Q, bB, sg, sh, ga, si, gb, sj, sk, sl, md, me int32
	var cF, sm, sn, gc, so, mf, gd, mg, ik, sp, aP, mh, mi, mj, mk, ml int32
	var sq, eM, eN, il, ge, sr, im, in, ss, st, mm, mn, dw, io, gf, mo int32
	var su, mp, mq, sv, sw, sx, mr, gg, ms, mt, ip, iq, mu, sy, ir, mv int32
	var is, b9, sz, sA, sB, sC, sD, sE, sF, sG, mw, it, iu, gh, sH, eO int32
	var gi, gj, gk, sI, sJ, sK, mx, my, mz, gl, sL, iv, sM, aQ, mA, mB int32
	var mC, mD, mE, sN, eP, eQ, iw, gm, sO, ix, iy, sP, sQ, mF, mG, dx int32
	var iz, gn, mH, sR, mI, mJ, sS, sT, sU, mK, gp, mL, mM, iA, iB, mN int32
	var sV, iC, mO, iD, ca, sW, sX, sY, sZ, s0, s1, s2, s3, mP, iE, iF int32
	var iG, mQ, mR, mS, mT, mU, mV, gq, eR, eS, s4, mW, iH, s5, s6, dy int32
	var mX, eT, s7, mY, eU, eV, s8, iI, mZ, s9, m0, m1, aZ, m2, iJ, m3 int32
	var m4, m5, bN, iK, m6, m7, m8, iL, m9, eW, na, gr, nb, iM, nc, nd int32
	var iN, gs, ne, nf, ng, nh, ni, nj, ta, nk, bO, tb, eX, gt, cG, eY int32
	var gu, gv, eZ, tc, nl, nm, gw, gx, td, te, tf, iO, iP, tg, nn, no int32
	var dz, np, br, th, nq, nr, ti, gy, gz, iQ, tj, ns, nt, tk, nu, nv int32
	var nw, nx, ny, dA, nz, iR, iS, gA, cH, tl, nA, nB, iT, nC, gB, aI int32
	var tm, tn, to, bP, iU, nD, nE, nF, iV, nG, e0, nH, gC, nI, iW, nJ int32
	var nK, iX, gD, nL, nM, nN, nO, nP, nQ, tp, nR, bQ, dB, gE, bp, tq int32
	var tr, ts, bR, iY, nS, nT, nU, iZ, nV, e1, nW, gF, nX, i0, nY, nZ int32
	var i1, gG, n0, n1, n2, n3, n4, n5, tt, n6, bS, gH, n7, dC, i2, n8 int32
	var n9, tu, oa, ob, oc, od, oe, gI, gJ, gK, gL, dD, tv, gM, tw, tx int32
	var of, ty, og, oh, gN, gO, gP, gQ, gR, gS, tz, i3, gT, i4, gU, i5 int32
	var i6, i7, i8, tA, oi, oj, dE, gV, dF, dG, dH, dI, dJ, dK, tB, gW int32
	var tC, gX, i9, tD, tE, ja, jb, jc, jd, je, jf, jg, jh, tF, dL, gY int32
	var e2, cb, dM, dN, dO, dP, dQ, dR, dS, dT, cI, dU, cc, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, tG, gZ, ok, ol, om, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bT, c0, c1 int32
	var c2, c3, c4, c5, c6, tH, tI, g0, on, aw, c7, c8, bs, a0, Z, bq int32
	var a1, a2, aR, a3, cd, ae, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, tJ, g1, c9, tK, tL, tM, g2, tN, tO, g3, da, tP, g4, tQ int32
	var tR, tS, tT, oo, op, aa, tU, tV, g5, tW, tX, tY, tZ, e3, d5, e4 int32
	var t0, oq, t1, t2, t3, g6, t4, or, g7, t5, os, ot, g8, t6, t7, t8 int32
	var g9, t9, ou, ji, jj, jk, ua, ov, d6, jl, ub, uc, db, ow, ox, oy int32
	var oz, d7, oA, ud, oB, oC, oD, oE, e5, e6, e7, ue, uf, d, e8, e9 int32
	var d8, bU, L, aS, af, ax, ce, ag, ab, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, ug, uh, ui, dc, ha, uj, hb, oF, d9, hc int32
	var uk, oG, ul, um, un, uo, up, oH, oI, hd, he, jm, uq, ur, us, oJ int32
	var ut, uu, uv, oK, oL, ea, dd, de, df, bC, uw, ux, bg, uy, oM, uz int32
	var uA, uB, uC, uD, hf, uE, oN, oO, oP, cf, dg, oQ, jn, fa, uF, oR int32
	var uG, fb, bV, uH, uI, uJ, uK, bD, uL, uM, uN, oS, oT, oU, oV, fc int32
	var fd, fe, uO, uP, uQ, ff, fg, fh, fi, eb, uR, uS, oW, oX, hg, jo int32
	var aT, uT, jp, jq, jr, uU, oY, hh, js, jt, uV, oZ, o0, ec, fj, o1 int32
	var fk, o2, uW, o3, hi, dh, uX, uY, hj, uZ, u0, hk, u1, u2, u3, ju int32
	var u4, u5, u6, u7, u8, o4, o5, o6, jv, u9, va, hl, vb, vc, vd, ve int32
	var o7, o8, fl, vf, o9, hm, pa, pb, pc, pd, pe, hn, ho, hp, hq, vg int32
	var vh, hr, vi, vj, hs, vk, vl, vm, jw, vn, vo, pf, vp, vq, pg, ph int32
	var pi, pj, jx, vr, vs, ht, vt, vu, fm, fn, fo, fp, ed, fq, vv, vw int32
	var hu, vx, pk, pl, hv, jy, di, vy, pm, pn, jz, po, fr, jA, vz, vA int32
	var pp, jB, hw, vB, pq, dj, pr, ps, hx, vC, vD, vE, cg, hy, vF, vG int32
	var hz, vH, vI, vJ, jC, vK, vL, vM, vN, vO, pt, pu, pv, hA, vP, vQ int32
	var fs, vR, vS, vT, pw, vU, vV, px, py, ft, pz, pA, vW, jD, pB, pC int32
	var pD, pE, vX, pF, vY, pG, pH, vZ, v0, v1, fu, v2, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, v3, v4, v5, v6, v7, v8, K, v9, wa, wb int32
	var pI, wc, wd, aJ, aK, dk, dl, pJ, pK, pL, jE, bt, we, G, jF, pM int64
	var aU, jG, pN, pO, bE, fv, jH, hB, jI, ee, jJ, pP, ef, eg, dm, dn int64
	var bh, bi, fw, jK, jL, do, jM, wf, wg, wh, pQ, fx, bW, bX, jN, pR int64
	var pS, pT, wi, jO, jP, aL, aM, eh, ei, E, F int64
	_, _, _, _, _, _, _, _, _, _, _ = qP, qR, q8, q9, rJ, u5, u7, vo, vp, vL, vN
	N = 0
	pI = 0
	pU = m.G1
	if pU == 2 {
		goto F
	}
	H = l0
	jQ = N
	jR = N
	dp = N
	ej = N
	jS = N
	hC = N
	hD = N
	dq = N
	bj = N
	jT = N
	bF = N
	ay = N
	az = N
	bk = N
	bu = N
	jU = N
	aA = N
	bl = N
	bv = N
	aB = N
	bw = N
	aC = N
	aD = N
	aJ = pI
	aK = pI
G:
	qn = m.G1
	if qn == 2 {
		goto H
	}
	aE = N
I:
	qu = m.G1
	if qu == 0 {
		goto J
	}
	hE = jQ
	ek = jR
	J = jS
K:
	qw = m.G1
	if qw == 0 {
		goto L
	}
	hF = hE
	bx = jT
	T = jU
M:
	qz = m.G1
	j1 = 0
	if base.B2i32(qz == j1)|base.B2i32(aE == j1) != 0 {
		goto N
	}
	U = hC
O:
	qC = m.G1
	if qC == 0 {
		goto P
	}
	fy = hF
	V = hD
Q:
	qD = m.G1
	if qD == 0 {
		goto R
	}
	fz = fy
	fA = ek
S:
	qE = m.G1
	if qE == 0 {
		goto T
	}
	fB = fz
	hG = ej
U:
	qF = m.G1
	if qF == 0 {
		goto V
	}
	j7 = fB
	j8 = fA
W:
	dr = j7
	el = j8
	j9 = dp
	em = hG
	ka = dq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = m.G1
	if qG == 0 {
		goto Y
	}
	fC = j9
	ch = ka
Z:
	qH = m.G1
	if qH == 0 {
		goto aa
	}
	fD = fC
ab:
	qJ = m.G1
	if qJ == 0 {
		goto ac
	}
	fE = fD
ad:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(aE == 1) != 0 {
		goto ae
	}
	hH = em
af:
	qO = m.G1
	if qO == 0 {
		goto ag
	}
	ke = fE
ah:
	kf = ke
	hI = hH
ai:
	qT = m.G1
	if qT == 0 {
		goto aj
	}
	fF = kf
ak:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(aE == 2) != 0 {
		goto al
	}
am:
	qX = m.G1
	if qX == 0 {
		goto an
	}
	kg = hI
ao:
	kh = fF
	en = kg
ap:
	qZ = m.G1
	if qZ == 0 {
		goto aq
	}
	kk = dr
	kl = el
	km = kh
ar:
	kn = kk
	fH = kl
	fI = km
	fJ = en
	fK = ch
as:
	q0 = m.G1
	if q0 == 0 {
		goto at
	}
	fL = kn
au:
	q2 = m.G1
	if q2 == 0 {
		goto av
	}
	fM = fL
aw:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(aE == 3) != 0 {
		goto ax
	}
	hJ = fM
ay:
	q7 = m.G1
	if q7 == 0 {
		goto az
	}
	kq = hJ
	kr = fH
aA:
	ks = kq
	hK = kr
aB:
	rb = m.G1
	if rb == 0 {
		goto aC
	}
	fN = ks
aD:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(aE == 4) != 0 {
		goto aE
	}
aF:
	kt = fN
	ku = hK
	kv = fI
	kw = fJ
	kx = fK
aG:
	rf = m.G1
	if rf == 0 {
		goto aH
	}
aI:
	ky = kt
	eo = ku
	ep = kv
	eq = kw
	er = kx
aJ:
	rg = m.G1
	if rg == 0 {
		goto aK
	}
	fO = ky
aL:
	ri = m.G1
	if ri == 0 {
		goto aM
	}
	fW = fO
	ds = eo
	ci = ep
	cj = eq
	ck = V
	bY = er
	cl = bj
	cm = bx
	bZ = bF
	cn = bk
	co = bu
	cp = bl
	b0 = bv
	cq = bw
aN:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(aE == 5) != 0 {
		goto aO
	}
aP:
	rv = m.G1
	if rv == 0 {
		goto aQ
	}
	ey = fW
aR:
	rx = m.G1
	if ey != 0 {
		goto aS
	}
	k0 = 1
aT:
	if k0 == 0 {
		aw = H
		c7 = ey
		c8 = ds
		bs = ci
		a0 = cj
		Z = J
		bq = U
		a1 = aE
		a2 = ck
		aR = bY
		a3 = cl
		cd = cm
		ae = bZ
		a4 = ay
		a5 = az
		a6 = cn
		a7 = co
		a8 = T
		a9 = aA
		ba = cp
		bb = b0
		bc = aB
		bd = cq
		be = aC
		bf = aD
		bh = aJ
		bi = aK
		goto h
	}
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(aE == 6) != 0 {
		goto aU
	}
	ez = ey
aV:
	rB = m.G1
	if rB == 0 {
		goto aW
	}
	k3 = ez
	k4 = ds
	k5 = cp
	k6 = aD
aX:
	bG = H
	O = k3
	k7 = k4
	eA = ci
	eB = cj
	bm = J
	cr = U
	cs = aE
	ct = ck
	cu = bY
	cv = cl
	cw = cm
	bH = bZ
	k8 = ay
	k9 = az
	cx = cn
	bI = co
	b1 = T
	la = aA
	b2 = k5
	b3 = b0
	lb = aB
	cy = cq
	cz = aC
	cA = k6
	dk = aJ
	dl = aK
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = m.G1
	if rC == 0 {
		goto aZ
	}
	h4 = O
	eE = k7
	b5 = k8
	bn = k9
	b6 = la
	b7 = lb
a0:
	rP = m.G1
	if rP == 0 {
		goto a1
	}
	fY = h4
a2:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(cs == 7) != 0 {
		goto a3
	}
a4:
	rT = m.G1
	if rT == 0 {
		goto a5
	}
	du = fY
	f0 = eE
	eG = eA
	eH = eB
w:
	rW = m.G1
	if rW == 0 {
		goto a6
	}
	lr = f0
	ls = eG
	lt = cx
	pK = dk
	pL = dl
a7:
	R = bG
	lu = du
	cC = lr
	f1 = ls
	by = eH
	c = bm
	aF = cr
	aV = cs
	bo = ct
	aW = cu
	bJ = cv
	ac = cw
	W = bH
	P = b5
	S = bn
	bz = lt
	X = bI
	aX = b1
	au = b6
	aY = b2
	aG = b3
	av = b7
	aH = cy
	ad = cz
	aN = cA
	jE = pK
	bt = pL
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = m.G1
	if rX == 0 {
		goto a9
	}
	f4 = lu
	Y = f1
	G = jE
ba:
	rZ = m.G1
	if rZ == 0 {
		goto bb
	}
	f5 = f4
bc:
	r0 = m.G1
	if r0 == 0 {
		goto bd
	}
	ia = f5
be:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(aV == 8) != 0 {
		goto bf
	}
	f6 = ia
bg:
	r5 = m.G1
	if r5 == 0 {
		goto bh
	}
	lN = f6
bi:
	r6 = m.G1
	if r6 == 0 {
		goto bj
	}
	ij = lN
	cE = cC
	dv = by
bk:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(aV == 9) != 0 {
		goto bl
	}
	f9 = ij
bm:
	se = m.G1
	if se == 0 {
		goto bn
	}
	l9 = f9
	ma = cE
	mb = dv
bo:
	sf = m.G1
	if sf != 0 {
		goto bp
	}
	mc = Y + 2
bq:
	b8 = l9
	bA = ma
	Q = mc
	bB = mb
g:
	sg = m.G1
	if sg == 0 {
		goto br
	}
	ga = b8
bs:
	si = m.G1
	if si == 0 {
		goto bt
	}
	gb = ga
bu:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(aV == 10) != 0 {
		goto bv
	}
bw:
	sl = m.G1
	if sl != 0 {
		goto bx
	}
	md = 1
by:
	me = gb
	cF = md
bz:
	sm = m.G1
	if sm == 0 {
		goto bA
	}
	gc = me
bB:
	so = m.G1
	if so == 0 {
		goto bC
	}
	eO = gc
	gi = bA
	gj = bB
	gk = bJ
bD:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(aV == 11) != 0 {
		goto bE
	}
bF:
	sK = m.G1
	if sK == 0 {
		mV = eO
		gq = gi
		eR = gj
		eS = gk
		bE = bt
		goto bG
	}
	mx = eO
	my = gi
	mz = gj
	gl = gk
bH:
	sL = m.G1
	if sL == 0 {
		goto bI
	}
	mR = mx
	mS = my
	mT = mz
	mU = gl
	pO = bt
bJ:
	mV = mR
	gq = mS
	eR = mT
	eS = mU
	bE = pO
bG:
	s4 = m.G1
	if s4 == 0 {
		goto bK
	}
	iH = mV
bL:
	s5 = m.G1
	if s5 == 0 {
		goto bM
	}
	cG = iH
	eY = gq
	gu = eR
	gv = bo
	eZ = eS
bN:
	tc = m.G1
	if tc == 0 {
		goto bO
	}
	gw = cG
	gx = gu
	fv = bE
bP:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(aV == 12) != 0 {
		goto bQ
	}
bR:
	tf = m.G1
	if tf == 0 {
		goto bS
	}
	iO = gw
	iP = gx
	jH = fv
x:
	tg = m.G1
	if tg != 0 {
		goto bT
	}
	nn = eY + eZ
bU:
	no = iO
	dz = Q
	np = iP
	br = nn
	hB = jH
bV:
	th = m.G1
	if th == 0 {
		goto bW
	}
	gy = no
	gz = eY
	iQ = np
bX:
	tj = m.G1
	if tj == 0 {
		goto bY
	}
	ny = ac
	dA = ad
bZ:
	nz = gy
	iR = gz
	iS = iQ
	gA = gv
	cH = ny
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = m.G1
	if tl == 0 {
		goto b1
	}
	gI = nz
	gJ = iR
	gK = iS
	gL = gA
	dD = cH
b2:
	tv = m.G1
	if tv == 0 {
		goto b3
	}
	gM = gI
b4:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(aV == 13) != 0 {
		goto b5
	}
b6:
	of = gM
b7:
	ty = m.G1
	if ty == 0 {
		goto b8
	}
	oh = of
b9:
	gN = oh
	gO = gJ
	gP = gK
	gQ = gL
	gR = dD
	gS = dA
y:
	tz = m.G1
	if tz == 0 {
		goto ca
	}
	i3 = gN
	gT = gO
	i4 = dz
	gU = gP
	i5 = gQ
	i6 = br
	i7 = gR
	i8 = gS
	jI = hB
z:
	tA = m.G1
	if tA == 0 {
		goto cb
	}
	oi = i3
	oj = i4
cc:
	dE = oi
	gV = gT
	dF = oj
	dG = gU
	dH = i5
	dI = i6
	dJ = i7
	dK = i8
	ee = jI
n:
	tB = m.G1
	if tB == 0 {
		goto cd
	}
	gX = dE
	i9 = gV
ce:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(aV == 14) != 0 {
		goto cf
	}
cg:
	ja = gX
	jb = i9
	jc = dF
	jd = dG
	je = dH
	jf = dI
	jg = dJ
	jh = dK
	jJ = ee
A:
	tF = m.G1
	if tF != 0 {
		goto ch
	}
	pP = G
ci:
	dL = R
	gY = ja
	e2 = jb
	cb = jc
	dM = jd
	dN = c
	dO = aF
	dP = aV
	dQ = je
	dR = aW
	dS = jf
	dT = jg
	cI = W
	dU = P
	cc = S
	dV = cF
	dW = X
	dX = aX
	dY = au
	dZ = aY
	d0 = aG
	d1 = av
	d2 = aH
	d3 = jh
	d4 = aN
	ef = G
	eg = pP
o:
	tG = m.G1
	if tG == 0 {
		goto cj
	}
	ol = gY
	om = e2
ck:
	cJ = dL
	cK = ol
	cL = om
	cM = cb
	cN = dM
	cO = dN
	cP = dO
	cQ = dP
	cR = dQ
	cS = dR
	cT = dS
	cU = dT
	cV = cI
	cW = dU
	cX = cc
	cY = dV
	cZ = dW
	bT = dX
	c0 = dY
	c1 = dZ
	c2 = d0
	c3 = d1
	c4 = d2
	c5 = d3
	c6 = d4
	dm = ef
	dn = eg
i:
	tH = m.G1
	if tH == 0 {
		goto cl
	}
	on = cK
cm:
	aw = cJ
	c7 = on
	c8 = cL
	bs = cM
	a0 = cN
	Z = cO
	bq = cP
	a1 = cQ
	a2 = cR
	aR = cS
	a3 = cT
	cd = cU
	ae = cV
	a4 = cW
	a5 = cX
	a6 = cY
	a7 = cZ
	a8 = bT
	a9 = c0
	ba = c1
	bb = c2
	bc = c3
	bd = c4
	be = c5
	bf = c6
	bh = dm
	bi = dn
h:
	tJ = m.G1
	if tJ == 0 {
		goto cn
	}
	g1 = c7
	c9 = c8
co:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(a1 == 15) != 0 {
		goto cp
	}
cq:
	tM = m.G1
	if tM == 0 {
		goto cr
	}
	g3 = g1
	da = cd
cs:
	tP = m.G1
	if tP == 0 {
		goto ct
	}
	g4 = g3
cu:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(a1 == 16) != 0 {
		goto cv
	}
cw:
	tS = m.G1
	if tS == 0 {
		goto cx
	}
	oo = bq
cy:
	op = g4
	aa = oo
cz:
	tU = m.G1
	if tU == 0 {
		goto cA
	}
	g5 = op
cB:
	tW = m.G1
	if tW == 0 {
		goto cC
	}
	e3 = g5
	d5 = c9
	e4 = bs
cD:
	t0 = m.G1
	if e4 != 0 {
		goto cE
	}
	oq = 1
cF:
	if oq != 0 {
		goto cG
	}
	g7 = e4
cH:
	t5 = m.G1
	if t5 == 0 {
		goto cI
	}
	g8 = e3
	fw = bh
cJ:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(a1 == 18) != 0 {
		goto cK
	}
	g9 = d5
cL:
	t9 = m.G1
	if g9 != 0 {
		goto cM
	}
	ou = 1
cN:
	if ou == 0 {
		ov = g8
		d6 = g9
		jl = g7
		jL = fw
		goto cO
	}
	ji = g8
	jj = g9
	jk = g7
	jK = fw
cP:
	ua = m.G1
	if ua == 0 {
		goto cQ
	}
	ov = ji
	d6 = jj
	jl = jk
	jL = jK
cO:
	ub = m.G1
	if ub == 0 {
		goto cR
	}
	oC = ov
	oD = d6
	oE = jl
	pQ = jL
cS:
	e5 = oC
	e6 = oD
	e7 = oE
	fx = pQ
p:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(a1 == 19) != 0 {
		goto cT
	}
cU:
	d = aw
	e8 = e5
	e9 = e6
	d8 = e7
	bU = a0
	L = Z
	aS = aa
	af = a1
	ax = a2
	ce = aR
	ag = a3
	ab = da
	ah = ae
	ai = a4
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = a9
	ao = ba
	ap = bb
	aq = bc
	ar = bd
	as = be
	at = bf
	bW = fx
	bX = bi
j:
	ug = m.G1
	if ug == 0 {
		goto cV
	}
	dc = e8
	ha = e9
cW:
	uj = m.G1
	if uj == 0 {
		goto cX
	}
	d9 = ha
	hc = d8
cY:
	uk = m.G1
	if aS != 0 {
		goto cZ
	}
	oG = 1
c0:
	if oG != 0 {
		goto c1
	}
c2:
	uo = m.G1
	if uo == 0 {
		goto c3
	}
	hd = dc
	he = hc
	jm = bU
	jO = bW
	jP = bX
c4:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(af == 21) != 0 {
		goto c5
	}
	oJ = hd
c6:
	ut = m.G1
	if ut == 0 {
		goto c7
	}
	oK = oJ
	oL = aS
c8:
	ea = oK
	dd = d9
	de = he
	df = jm
	bC = oL
	aL = jO
	aM = jP
B:
	uw = m.G1
	if uw == 0 {
		goto c9
	}
	bg = ce
da:
	uy = m.G1
	if bC != 0 {
		goto db
	}
	oM = 1
dc:
	if oM != 0 {
		goto dd
	}
de:
	uC = m.G1
	if uC == 0 {
		goto df
	}
	hf = ea
dg:
	uE = m.G1
	if uE == 0 {
		goto dh
	}
	oO = hf
	oP = dd
di:
	cf = oO
	dg = oP
	oQ = de
	jn = df
	fa = bC
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uF = m.G1
	if uF == 0 {
		goto dk
	}
	fb = oQ
	bV = jn
dl:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(af == 23) != 0 {
		goto dm
	}
dn:
	uJ = m.G1
	if uJ == 0 {
		goto do
	}
	bD = fa
dp:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(af == 24) != 0 {
		goto dq
	}
dr:
	uN = m.G1
	if uN == 0 {
		goto ds
	}
	fc = cf
	fd = dg
	fe = fb
dt:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(af == 25) != 0 {
		goto du
	}
dv:
	uQ = m.G1
	if uQ == 0 {
		goto dw
	}
	ff = fc
	fg = fd
	fh = fe
	fi = bV
	eb = bD
q:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(af == 26) != 0 {
		goto dx
	}
dy:
	oW = ff
	oX = fg
	hg = fh
	jo = fi
	aT = eb
dz:
	uT = m.G1
	if uT == 0 {
		goto dA
	}
	hh = oW
	js = oX
	jt = jo
dB:
	uV = m.G1
	if uV == 0 {
		goto dC
	}
	oZ = hh
	o0 = js
dD:
	ec = oZ
	fj = o0
	o1 = hg
	fk = jt
	o2 = bg
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uW = m.G1
	if uW == 0 {
		goto dF
	}
	hi = o1
	dh = o2
dG:
	uX = m.G1
	if uX == 0 {
		goto dH
	}
	hj = hi
dI:
	uZ = m.G1
	if uZ == 0 {
		goto dJ
	}
	hk = hj
dK:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(af == 27) != 0 {
		goto dL
	}
	ju = fk
dM:
	u4 = m.G1
	if u4 == 0 {
		goto dN
	}
	o5 = hk
dO:
	o6 = o5
	jv = ju
dP:
	u9 = m.G1
	if u9 == 0 {
		goto dQ
	}
	hl = o6
dR:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(af == 28) != 0 {
		goto dS
	}
dT:
	vd = m.G1
	if vd == 0 {
		goto dU
	}
	o7 = jv
dV:
	o8 = hl
	fl = o7
dW:
	vf = m.G1
	if vf == 0 {
		goto dX
	}
	pb = ec
	pc = fj
	pd = o8
dY:
	pe = pb
	hn = pc
	ho = pd
	hp = fl
	hq = dh
dZ:
	vg = m.G1
	if vg == 0 {
		goto d0
	}
	hr = pe
d1:
	vi = m.G1
	if vi == 0 {
		goto d2
	}
	hs = hr
d3:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(af == 29) != 0 {
		goto d4
	}
	jw = hs
d5:
	vn = m.G1
	if vn == 0 {
		goto d6
	}
	ph = jw
	pi = hn
d7:
	pj = ph
	jx = pi
d8:
	vr = m.G1
	if vr == 0 {
		goto d9
	}
	ht = pj
ea:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(af == 30) != 0 {
		goto eb
	}
ec:
	fm = ht
	fn = jx
	fo = ho
	fp = hp
	ed = aT
	fq = hq
	eh = aL
	ei = aM
k:
	vv = m.G1
	if vv == 0 {
		goto ed
	}
	hu = fm
ee:
	vx = m.G1
	if vx == 0 {
		goto ef
	}
	hv = hu
	jy = fn
	di = ax
eg:
	vy = m.G1
	if vy == 0 {
		goto eh
	}
	pm = fp
ei:
	pn = hv
	jz = jy
	po = fo
	fr = pm
	jA = fq
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vz = m.G1
	if vz == 0 {
		goto ek
	}
	jB = pn
	hw = po
el:
	vB = m.G1
	if hw != 0 {
		goto em
	}
	pq = 1
en:
	if pq != 0 {
		goto eo
	}
	py = jB
	ft = jz
	pz = hw
	pA = jA
ep:
	vW = m.G1
	if vW == 0 {
		goto eq
	}
	pC = py
er:
	pD = pC
	pE = ft
es:
	vX = m.G1
	if vX == 0 {
		goto et
	}
	pH = pD
eu:
	vZ = m.G1
	if vZ == 0 {
		goto ev
	}
ew:
	fu = L
l:
	v2 = m.G1
	if v2 == 0 {
		goto ex
	}
ey:
	m.StepsLeft = b
	return
F:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 112
	pY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(I)))
	p0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	p3 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	p4 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	p5 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	p6 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	wc = *(*int64)(unsafe.Add(a, uint32(I)+36))
	p7 = *(*int32)(unsafe.Add(a, uint32(I)+44))
	p8 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	wd = *(*int64)(unsafe.Add(a, uint32(I)+52))
	p9 = *(*int32)(unsafe.Add(a, uint32(I)+60))
	qa = *(*int32)(unsafe.Add(a, uint32(I)+64))
	qb = *(*int32)(unsafe.Add(a, uint32(I)+68))
	qc = *(*int32)(unsafe.Add(a, uint32(I)+72))
	qd = *(*int32)(unsafe.Add(a, uint32(I)+76))
	qe = *(*int32)(unsafe.Add(a, uint32(I)+80))
	qf = *(*int32)(unsafe.Add(a, uint32(I)+84))
	qg = *(*int32)(unsafe.Add(a, uint32(I)+88))
	qh = *(*int32)(unsafe.Add(a, uint32(I)+92))
	qi = *(*int32)(unsafe.Add(a, uint32(I)+96))
	qj = *(*int32)(unsafe.Add(a, uint32(I)+100))
	qk = *(*int32)(unsafe.Add(a, uint32(I)+104))
	ql = *(*int32)(unsafe.Add(a, uint32(I)+108))
	qm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	H = pZ
	jQ = qm
	jR = p0
	dp = p1
	ej = p3
	jS = p2
	hC = p4
	hD = p5
	dq = p6
	bj = p7
	jT = p8
	bF = p9
	ay = qa
	az = qb
	bk = qc
	bu = qd
	jU = qe
	aA = qf
	bl = qg
	bv = qh
	aB = qi
	bw = qj
	aC = qk
	aD = ql
	aJ = wc
	aK = wd
	goto G
a:
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = D
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 + 4
	v8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(K)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(K)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = C
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb + 112
	m.StepsLeft = b
	return
H:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	aE = qt
	goto I
J:
	qv = m.G0
	jV = qv - 288
	m.G0 = jV
	jW = *(*int32)(unsafe.Add(a, uint32(H)+48))
	hE = jW
	ek = base.B2i32(jW == 0)
	J = jV
	goto K
L:
	if ek == 0 {
		goto ez
	}
	jX = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if jX == 0 {
		goto eA
	}
	jZ = jX
eB:
	qy = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j0
	hF = jZ
	bx = j0
	T = qy
	goto M
ez:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = hE
	fu = J
	goto l
eA:
	jY = *(*int32)(unsafe.Add(a, uint32(H)+36))
	qx = base.B2i32(jY == 0)
	if jY == 0 {
		fu = J
		goto l
	}
	jZ = qx
	goto eB
N:
	m.StepsLeft = b - 1
	qA = Fn2831(m, H)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		e = H
		f = hF
		g = ek
		h = dp
		i = ej
		j = J
		k = hC
		l = hD
		n = dq
		o = bj
		p = bx
		q = bF
		r = ay
		s = az
		t = bk
		u = bu
		v = T
		w = aA
		x = bl
		y = bv
		z = aB
		A = bw
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 0
		goto a
	}
	U = qA
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = U
	j2 = *(*int32)(unsafe.Add(a, uint32(H)+112))
	fy = base.B2i32(j2 == 0)
	V = j2
	goto Q
R:
	if fy != 0 {
		ky = fy
		eo = ek
		ep = dp
		eq = ej
		er = dq
		goto aJ
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(V)))
	j4 = 1
	j5 = j3 - j4
	*(*int32)(unsafe.Add(a, uint32(V))) = j5
	fz = base.B2i32(j4 < j3)
	fA = j5
	goto S
T:
	if fz != 0 {
		kt = fz
		ku = fA
		kv = dp
		kw = ej
		kx = dq
		goto aG
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	fB = base.B2i32(j6 <= 0)
	hG = j6
	goto U
V:
	if fB != 0 {
		kn = fB
		fH = fA
		fI = dp
		fJ = hG
		fK = dq
		goto as
	}
	j7 = V + 40
	j8 = 0
	goto W
Y:
	kb = *(*int32)(unsafe.Add(a, uint32(dr)))
	fC = base.B2i32(kb == 0)
	ch = kb
	goto Z
aa:
	if fC != 0 {
		kh = fC
		en = em
		goto ap
	}
	qI = *(*int32)(unsafe.Add(a, _consts[64]))
	fD = base.B2i32(qI == 0)
	goto ab
ac:
	if fD != 0 {
		kf = fD
		hI = em
		goto ai
	}
	qK = *(*int32)(unsafe.Add(a, _consts[65]))
	fE = qK
	goto ad
ae:
	m.StepsLeft = b - 1
	qM = m.T0[fE].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	b = m.StepsLeft
	kc = 1
	qN = m.G1
	if qN == kc {
		e = H
		f = dr
		g = el
		h = fE
		i = em
		j = J
		k = U
		l = V
		n = ch
		o = bj
		p = bx
		q = bF
		r = ay
		s = az
		t = bk
		u = bu
		v = T
		w = aA
		x = bl
		y = bv
		z = aB
		A = bw
		B = aC
		C = aD
		E = aJ
		F = aK
		D = kc
		goto a
	}
	hH = qM
	goto af
ag:
	qP = 18699368
	qQ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = qQ - hH
	qR = 18699404
	qS = *(*int32)(unsafe.Add(a, _consts[67]))
	kd = qS - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = kd
	ke = kd
	goto ah
aj:
	qU = *(*int32)(unsafe.Add(a, _consts[68]))
	fF = qU
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[fF].(func(*base.Module, int32))(m, ch)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		e = H
		f = dr
		g = el
		h = fF
		i = hI
		j = J
		k = U
		l = V
		n = ch
		o = bj
		p = bx
		q = bF
		r = ay
		s = az
		t = bk
		u = bu
		v = T
		w = aA
		x = bl
		y = bv
		z = aB
		A = bw
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 2
		goto a
	}
	goto am
an:
	qY = *(*int32)(unsafe.Add(a, uint32(V)+28))
	kg = qY
	goto ao
aq:
	ki = dr + 12
	fG = el + 1
	kj = base.B2i32(fG < en)
	if fG < en {
		dr = ki
		el = fG
		j9 = kj
		em = en
		ka = ch
		goto X
	}
	kk = ki
	kl = fG
	km = kj
	goto ar
at:
	q1 = *(*int32)(unsafe.Add(a, _consts[64]))
	fL = base.B2i32(q1 == 0)
	goto au
av:
	if fL != 0 {
		ks = fL
		hK = fH
		goto aB
	}
	q3 = *(*int32)(unsafe.Add(a, _consts[65]))
	fM = q3
	goto aw
ax:
	m.StepsLeft = b - 1
	q5 = m.T0[fM].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		e = H
		f = fM
		g = fH
		h = fI
		i = fJ
		j = J
		k = U
		l = V
		n = fK
		o = bj
		p = bx
		q = bF
		r = ay
		s = az
		t = bk
		u = bu
		v = T
		w = aA
		x = bl
		y = bv
		z = aB
		A = bw
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 3
		goto a
	}
	hJ = q5
	goto ay
az:
	q8 = 18699368
	ko = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ko - hJ
	q9 = 18699404
	ra = *(*int32)(unsafe.Add(a, _consts[67]))
	kp = ra - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = kp
	kq = kp
	kr = ko
	goto aA
aC:
	rc = *(*int32)(unsafe.Add(a, _consts[68]))
	fN = rc
	goto aD
aE:
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		e = H
		f = fN
		g = hK
		h = fI
		i = fJ
		j = J
		k = U
		l = V
		n = fK
		o = bj
		p = bx
		q = bF
		r = ay
		s = az
		t = bk
		u = bu
		v = T
		w = aA
		x = bl
		y = bv
		z = aB
		A = bw
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 4
		goto a
	}
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+112)) = 0
	goto aI
aK:
	rh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fO = base.B2i32(rh == 0)
	goto aL
aM:
	if fO != 0 {
		d = H
		e8 = fO
		e9 = eo
		d8 = ep
		bU = eq
		L = J
		aS = U
		af = aE
		ax = V
		ce = er
		ag = bj
		ab = bx
		ah = bF
		ai = ay
		aj = az
		ak = bk
		al = bu
		am = T
		an = aA
		ao = bl
		ap = bv
		aq = aB
		ar = bw
		as = aC
		at = aD
		bW = aJ
		bX = aK
		goto j
	}
	kz = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if kz != 0 {
		d = H
		e8 = kz
		e9 = eo
		d8 = ep
		bU = eq
		L = J
		aS = U
		af = aE
		ax = V
		ce = er
		ag = bj
		ab = bx
		ah = bF
		ai = ay
		aj = az
		ak = bk
		al = bu
		am = T
		an = aA
		ao = bl
		ap = bv
		aq = aB
		ar = bw
		as = aC
		at = aD
		bW = aJ
		bX = aK
		goto j
	}
	hL = H + 44
	rj = *(*int32)(unsafe.Add(a, uint32(U)+24))
	kA = base.B2i32(rj < 2000)
	if kA == 0 {
		goto eC
	}
	fP = 0
	base.MemoryFill(m, J+16, fP, int32(252))
	kB = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if fP < kB {
		goto eD
	}
	kP = V
	kQ = bj
	kR = fP
	kS = bk
	kT = bl
eE:
	hX = J + 16
	kU = -32
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = kU + 32
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	if hY == -1 {
		hX = hX + 4
		kU = kV
		goto eF
	}
	hZ = 0
	kW = kV
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = 1
	kX = kW + h0
	kY = int32(uint32(hY) >> (uint(hZ) % 32))
	kZ = kY & h0
	if kZ != 0 {
		hZ = hZ + h0
		kW = kX
		goto eG
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(H)))
	rq = *(*int32)(unsafe.Add(a, uint32(h1)+152))
	rr = *(*int32)(unsafe.Add(a, uint32(h1)+68))
	rs = *(*int32)(unsafe.Add(a, uint32(h1)+124))
	fW = J + 16
	ds = hY
	ci = kZ
	cj = kY
	ck = kP
	bY = kX
	cl = kQ
	cm = kR
	bZ = hL
	cn = kS
	co = rs
	cp = kT
	b0 = rq
	cq = rr
	goto aN
eC:
	*(*int32)(unsafe.Add(a, uint32(hL))) = 13
	d = H
	e8 = kA
	e9 = eo
	d8 = ep
	bU = eq
	L = J
	aS = U
	af = aE
	ax = V
	ce = er
	ag = bj
	ab = bx
	ah = hL
	ai = ay
	aj = az
	ak = bk
	al = bu
	am = T
	an = aA
	ao = bl
	ap = bv
	aq = aB
	ar = bw
	as = aC
	at = aD
	bW = aJ
	bX = aK
	goto j
eD:
	fQ = V
	kC = bj
	hM = fP
	hN = bk
	fR = bl
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = U + 32 + hM*12
	es = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	if es <= 0 {
		eu = fQ
		ev = kC
		ew = hN
		ex = fR
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(kD)+8))
	kE = 0
	if es != 1 {
		goto eI
	}
	kN = kE
	hS = fQ
	hT = hN
	hU = fR
eJ:
	ro = *(*int32)(unsafe.Add(a, uint32(et+kN*56)))
	hV = ro - 1
	if 1999 < uint32(hV) {
		eu = hS
		ev = et
		ew = hT
		ex = hU
		goto r
	}
	kO = J + 16 + int32(uint32(hV)>>3)&536870908
	rp = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = int32(int64(rp) | int64(int32(1)<<(uint(hV)%32)))
	eu = hS
	ev = et
	ew = hT
	ex = hU
r:
	hW = hM + 1
	if kB != hW {
		fQ = eu
		kC = ev
		hM = hW
		hN = ew
		fR = ex
		goto eH
	}
	kP = eu
	kQ = ev
	kR = hW
	kS = ew
	kT = ex
	goto eE
eI:
	fS = et
	kF = kE
	kG = fQ
	kH = fR
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = *(*int32)(unsafe.Add(a, uint32(fS)))
	hO = rk - 1
	if uint32(hO) <= 1999 {
		goto eL
	}
	kJ = kG
	kK = kH
eM:
	rm = *(*int32)(unsafe.Add(a, uint32(fS+56)))
	hQ = rm - 1
	if uint32(hQ) <= 1999 {
		goto eN
	}
	fT = kJ
	fU = kK
eO:
	fV = kF + 2
	kM = base.B2i32(es&2147483646 != fV)
	if es&2147483646 != fV {
		fS = fS + 112
		kF = fV
		kG = fT
		kH = fU
		goto eK
	}
	if es&1 == 0 {
		eu = fT
		ev = et
		ew = kM
		ex = fU
		goto r
	}
	kN = fV
	hS = fT
	hT = kM
	hU = fU
	goto eJ
eL:
	hP = J + 16 + int32(uint32(hO)>>3)&536870908
	rl = *(*int32)(unsafe.Add(a, uint32(hP)))
	kI = int32(1) << (uint(hO) % 32)
	*(*int32)(unsafe.Add(a, uint32(hP))) = int32(int64(kI) | int64(rl))
	kJ = hP
	kK = kI
	goto eM
eN:
	hR = J + 16 + int32(uint32(hQ)>>3)&536870908
	rn = *(*int32)(unsafe.Add(a, uint32(hR)))
	kL = int32(1) << (uint(hQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(hR))) = int32(int64(kL) | int64(rn))
	fT = hR
	fU = kL
	goto eO
aO:
	m.StepsLeft = b - 1
	Fn2933(m, H, fW, bY)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		e = H
		f = fW
		g = ds
		h = ci
		i = cj
		j = J
		k = U
		l = ck
		n = bY
		o = cl
		p = cm
		q = bZ
		r = ay
		s = az
		t = cn
		u = co
		v = T
		w = aA
		x = cp
		y = b0
		z = aB
		A = cq
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 5
		goto a
	}
	goto aP
aQ:
	rw = *(*int32)(unsafe.Add(a, uint32(H)+44))
	ey = rw
	goto aR
aS:
	k0 = rx
	goto aT
aU:
	k1 = 0
	m.StepsLeft = b - 1
	rz = Fn2934(m, T, k1, k1)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		e = H
		f = ey
		g = ds
		h = ci
		i = cj
		j = J
		k = U
		l = ck
		n = bY
		o = cl
		p = cm
		q = bZ
		r = ay
		s = az
		t = cn
		u = co
		v = T
		w = aA
		x = cp
		y = b0
		z = aB
		A = cq
		B = aC
		C = aD
		E = aJ
		F = aK
		D = 6
		goto a
	}
	ez = rz
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ez
	if ez != 0 {
		aw = H
		c7 = ez
		c8 = ds
		bs = ci
		a0 = cj
		Z = J
		bq = U
		a1 = aE
		a2 = ck
		aR = bY
		a3 = cl
		cd = cm
		ae = bZ
		a4 = ay
		a5 = az
		a6 = cn
		a7 = co
		a8 = T
		a9 = aA
		ba = cp
		bb = b0
		bc = aB
		bd = cq
		be = aC
		bf = aD
		bh = aJ
		bi = aK
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	k2 = base.B2i32(fX == 0)
	if fX == 0 {
		aw = H
		c7 = fX
		c8 = k2
		bs = ci
		a0 = cj
		Z = J
		bq = U
		a1 = aE
		a2 = ck
		aR = bY
		a3 = cl
		cd = cm
		ae = bZ
		a4 = ay
		a5 = az
		a6 = cn
		a7 = co
		a8 = T
		a9 = aA
		ba = cp
		bb = b0
		bc = aB
		bd = cq
		be = aC
		bf = aD
		bh = aJ
		bi = aK
		goto h
	}
	k3 = fX
	k4 = k2
	k5 = base.B2i32(b0 == 0)
	k6 = J + 28
	goto aX
aZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if eC == 0 {
		goto eP
	}
	cB = *(*int32)(unsafe.Add(a, uint32(O)+16))
	rD = *(*int32)(unsafe.Add(a, uint32(b1)))
	if rD == 1 {
		goto eQ
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	eD = cB + (eC ^ -1)
	b4 = rH + eD<<1
	if b4 <= 127 {
		goto eR
	}
	if 16384 <= uint32(b4) {
		goto eS
	}
	if eD != 0 {
		goto eT
	}
eU:
	rK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	lh = O + rK
	rL = b4 & 127
	*(*uint8)(unsafe.Add(a, uint32(lh)+1)) = uint8(rL)
	rM = int32(uint32(b4)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(rM)
	li = 2
eV:
	dt = cB + li - 1
m:
	rN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	lj = 0
	*(*uint16)(unsafe.Add(a, uint32(O)+24)) = uint16(lj)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = lj
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = dt
	lk = dt - rN
eW:
	ll = 40
	lm = O + ll
	rO = *(*int32)(unsafe.Add(a, uint32(O)+16))
	h4 = base.B2i32(b3 == 0)
	eE = lk
	b5 = lm + h2
	bn = rO - h2 - ll
	b6 = h2
	b7 = lm
	goto a0
eP:
	lk = 0
	goto eW
eQ:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if rE == 0 {
		dt = cB
		goto m
	}
	lc = 0
	*(*uint8)(unsafe.Add(a, uint32(cB+O))) = uint8(lc)
	ld = cB + 1
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+25)))
	if rF != lc {
		rG = 0
		*(*uint8)(unsafe.Add(a, uint32(ld+O))) = uint8(rG)
		dt = cB + 2
		goto m
	}
	dt = ld
	goto m
eR:
	*(*uint8)(unsafe.Add(a, uint32(eC+O))) = uint8(b4)
	dt = cB
	goto m
eS:
	if uint32(b4) < 268435456 {
		goto eX
	}
	le = 5
eY:
	if uint32(b4) < 2097152 {
		goto eZ
	}
	h3 = le
e0:
	if eD != 0 {
		goto e1
	}
e2:
	rI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	rJ = Fn2080(m, O+rI, base.I64_extend_i32_u(b4))
	a = m.M
	b = m.StepsLeft
	li = h3
	goto eV
eX:
	le = 4
	goto eY
eZ:
	h3 = 3
	goto e0
e1:
	lf = eC + O
	base.MemoryCopy(m, lf+h3, lf+1, eD)
	goto e2
eT:
	lg = eC + O
	base.MemoryCopy(m, lg+2, lg+1, eD)
	goto eU
a1:
	if h4 != 0 {
		fY = bm + 16
		goto a2
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	du = rQ
	f0 = eE
	eG = eA
	eH = eB
	goto w
a3:
	m.StepsLeft = b - 1
	Fn2936(m, bG, fY, b6, b7)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		e = bG
		f = fY
		g = eE
		h = eA
		i = eB
		j = bm
		k = cr
		l = ct
		n = cu
		o = cv
		p = cw
		q = bH
		r = b5
		s = bn
		t = cx
		u = bI
		v = b1
		w = b6
		x = b2
		y = b3
		z = b7
		A = cy
		B = cz
		C = cA
		E = dk
		F = dl
		D = 7
		goto a
	}
	goto a4
a5:
	ln = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	if ln != 0 {
		aw = bG
		c7 = ln
		c8 = eE
		bs = eA
		a0 = eB
		Z = bm
		bq = cr
		a1 = cs
		a2 = ct
		aR = cu
		a3 = cv
		cd = cw
		ae = bH
		a4 = b5
		a5 = bn
		a6 = cx
		a7 = bI
		a8 = b1
		a9 = b6
		ba = b2
		bb = b3
		bc = b7
		bd = cy
		be = cz
		bf = cA
		bh = dk
		bi = dl
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	eF = bn + fZ
	lo = *(*int32)(unsafe.Add(a, uint32(bm)+44))
	lp = base.B2i32(bI <= eF+lo)
	if bI <= eF+lo {
		du = 0
		f0 = eF
		eG = lp
		eH = fZ
		goto w
	}
	if bn != 0 {
		goto e3
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(bm)+32)) = eF
	rV = *(*int32)(unsafe.Add(a, uint32(bH)))
	cJ = bG
	cK = rV
	cL = eF
	cM = lp
	cN = fZ
	cO = bm
	cP = cr
	cQ = cs
	cR = ct
	cS = cu
	cT = cv
	cU = cw
	cV = bH
	cW = b5
	cX = bn
	cY = cx
	cZ = bI
	bT = b1
	c0 = b6
	c1 = b2
	c2 = b3
	c3 = b7
	c4 = cy
	c5 = cz
	c6 = cA
	dm = dk
	dn = dl
	goto i
e3:
	rU = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	base.MemoryCopy(m, fZ+rU, b5, bn)
	goto e4
a6:
	if du != 0 {
		cJ = bG
		cK = du
		cL = f0
		cM = eG
		cN = eH
		cO = bm
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = bH
		cW = b5
		cX = bn
		cY = cx
		cZ = bI
		bT = b1
		c0 = b6
		c1 = b2
		c2 = b3
		c3 = b7
		c4 = cy
		c5 = cz
		c6 = cA
		dm = dk
		dn = dl
		goto i
	}
	lq = base.B2i32(bn <= 0)
	if bn <= 0 {
		cJ = bG
		cK = du
		cL = lq
		cM = eG
		cN = eH
		cO = bm
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = bH
		cW = b5
		cX = bn
		cY = cx
		cZ = bI
		bT = b1
		c0 = b6
		c1 = b2
		c2 = b3
		c3 = b7
		c4 = cy
		c5 = cz
		c6 = cA
		dm = dk
		dn = dl
		goto i
	}
	pJ = 0
	lr = lq
	ls = 0
	lt = b2
	pK = pJ
	pL = pJ
	goto a7
a9:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bK = f1 + P
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if 0 <= h5 {
		goto e5
	}
	lv = 255
	lw = h5 & lv
	lx = int32(*(*int8)(unsafe.Add(a, uint32(bK)+1)))
	h6 = lx & lv
	if 0 <= lx {
		goto e6
	}
	ly = int32(*(*int8)(unsafe.Add(a, uint32(bK)+2)))
	eI = (ly&127 | lw<<14) & 2080895
	if 0 <= ly {
		goto e7
	}
	lz = int32(*(*int8)(unsafe.Add(a, uint32(bK)+3)))
	f2 = (h6<<14 | lz&127) & 2080895
	if 0 <= lz {
		goto e8
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	h7 = lA | eI<<14
	lB = base.I32_extend8_s(lA)
	if 0 <= lB {
		goto e9
	}
	lC = int32(*(*int8)(unsafe.Add(a, uint32(bK)+5)))
	h8 = lC&255 | f2<<14
	f3 = f2 | eI<<7
	if 0 <= lC {
		goto fa
	}
	lD = int32(*(*int8)(unsafe.Add(a, uint32(bK)+6)))
	lE = lD&255 | h7<<14
	if 0 <= lD {
		goto fb
	}
	lG = int32(*(*int8)(unsafe.Add(a, uint32(bK)+7)))
	lH = lG&255 | h8<<14
	lI = lE & 2080895
	if 0 <= lG {
		goto fc
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	lJ = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(lH<<8&532709120|(rY|lI<<(uint(lJ)%32))) | base.I64_extend_i32_u(int32(uint32(lB)>>3)&lJ|f3<<4)<<32
	bL = 9
b:
	we = *(*int64)(unsafe.Add(a, uint32(c)))
	f4 = base.B2i32(aG == 0)
	Y = bL + f1
	G = we + jE
	goto ba
e5:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(h5) & 255
	bL = 1
	goto b
e6:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(lw<<7&16256 | h6)
	bL = 2
	goto b
e7:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(eI | h6<<7&16256)
	bL = 3
	goto b
e8:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f2 | eI<<7)
	bL = 4
	goto b
e9:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(h7|f2<<7) | base.I64_extend_i32_u(int32(uint32(eI)>>18))<<32
	bL = 5
	goto b
fa:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(h8|h7<<7&266354560) | base.I64_extend_i32_u(int32(uint32(f3)>>18))<<32
	bL = 6
	goto b
fb:
	lF = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(lE&-266354561|h8<<(uint(lF)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(f3)>>11))<<32
	bL = lF
	goto b
fc:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(lH&-266354561|lI<<7) | base.I64_extend_i32_u(int32(uint32(f3)>>4))<<32
	bL = 8
	goto b
bb:
	if f4 != 0 {
		b8 = f4
		bA = cC
		Q = Y
		bB = by
		goto g
	}
	f5 = base.B2i32(aH != 1)
	goto bc
bd:
	if f5 != 0 {
		lN = f5
		goto bi
	}
	r1 = base.B2i32(S <= Y)
	if S <= Y {
		b8 = r1
		bA = cC
		Q = Y
		bB = by
		goto g
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+P))))
	if h9 != 0 {
		b8 = h9
		bA = cC
		Q = Y
		bB = by
		goto g
	}
	ia = h9
	goto be
bf:
	m.StepsLeft = b - 1
	r3 = Fn2937(m, R, aF, av, au, G)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		e = R
		f = ia
		g = cC
		h = Y
		i = by
		j = c
		k = aF
		l = bo
		n = aW
		o = bJ
		p = ac
		q = W
		r = P
		s = S
		t = bz
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = ad
		C = aN
		E = G
		F = bt
		D = 8
		goto a
	}
	f6 = r3
	goto bg
bh:
	if f6 != 0 {
		b8 = f6
		bA = cC
		Q = Y
		bB = by
		goto g
	}
	cD = Y + 1
	lK = base.B2i32(cD < S)
	if lK == 0 {
		goto fd
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(cD+P))))
	lM = base.B2i32(lL == 0)
	if lL == 0 {
		l9 = cD
		ma = lM
		mb = by
		goto bo
	}
	dL = R
	gY = cD
	e2 = lM
	cb = cD
	dM = by
	dN = c
	dO = aF
	dP = aV
	dQ = bo
	dR = aW
	dS = bJ
	dT = ac
	cI = W
	dU = P
	cc = S
	dV = bz
	dW = X
	dX = aX
	dY = au
	dZ = aY
	d0 = aG
	d1 = av
	d2 = aH
	d3 = ad
	d4 = aN
	ef = G
	eg = bt
	goto o
fd:
	dL = R
	gY = cD
	e2 = lK
	cb = cD
	dM = by
	dN = c
	dO = aF
	dP = aV
	dQ = bo
	dR = aW
	dS = bJ
	dT = ac
	cI = W
	dU = P
	cc = S
	dV = bz
	dW = X
	dX = aX
	dY = au
	dZ = aY
	d0 = aG
	d1 = av
	d2 = aH
	d3 = ad
	d4 = aN
	ef = G
	eg = bt
	goto o
bj:
	aO = Y + P
	ib = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	r7 = base.B2i32(0 <= ib)
	if 0 <= ib {
		eK = ib
		eL = r7
		goto s
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(aO)+1)))
	r8 = base.B2i32(0 <= ic)
	if 0 <= ic {
		eK = ic
		eL = r8
		goto s
	}
	id = int32(*(*int8)(unsafe.Add(a, uint32(aO)+2)))
	lO = base.B2i32(0 <= id)
	if 0 <= id {
		eK = id
		eL = lO
		goto s
	}
	bM = c + 280
	ie = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if 0 <= ie {
		goto fe
	}
	lP = 255
	lQ = ie & lP
	lR = int32(*(*int8)(unsafe.Add(a, uint32(aO)+1)))
	ig = lR & lP
	if 0 <= lR {
		goto ff
	}
	lS = int32(*(*int8)(unsafe.Add(a, uint32(aO)+2)))
	eJ = (lS&127 | lQ<<14) & 2080895
	if 0 <= lS {
		goto fg
	}
	lT = int32(*(*int8)(unsafe.Add(a, uint32(aO)+3)))
	f7 = (ig<<14 | lT&127) & 2080895
	if 0 <= lT {
		goto fh
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	ih = lU | eJ<<14
	lV = base.I32_extend8_s(lU)
	if 0 <= lV {
		goto fi
	}
	lW = int32(*(*int8)(unsafe.Add(a, uint32(aO)+5)))
	ii = lW&255 | f7<<14
	f8 = f7 | eJ<<7
	if 0 <= lW {
		goto fj
	}
	lX = int32(*(*int8)(unsafe.Add(a, uint32(aO)+6)))
	lY = lX&255 | ih<<14
	if 0 <= lX {
		goto fk
	}
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(aO)+7)))
	l1 = lZ&255 | ii<<14
	l2 = lY & 2080895
	if 0 <= lZ {
		goto fl
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	l3 = 15
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(l1<<8&532709120|(r9|l2<<(uint(l3)%32))) | base.I64_extend_i32_u(int32(uint32(lV)>>3)&l3|f8<<4)<<32
c:
	sa = *(*int32)(unsafe.Add(a, uint32(c)+280))
	eK = sa
	eL = lO
s:
	l4 = base.B2i32(eK&1 == 0)
	if eK&1 == 0 {
		b8 = l4
		bA = aO
		Q = Y
		bB = eL
		goto g
	}
	ij = l4
	cE = aO
	dv = eL
	goto bk
fe:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(ie) & 255
	goto c
ff:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(lQ<<7&16256 | ig)
	goto c
fg:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(eJ | ig<<7&16256)
	goto c
fh:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(f7 | eJ<<7)
	goto c
fi:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(ih|f7<<7) | base.I64_extend_i32_u(int32(uint32(eJ)>>18))<<32
	goto c
fj:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(ii|ih<<7&266354560) | base.I64_extend_i32_u(int32(uint32(f8)>>18))<<32
	goto c
fk:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(lY&-266354561|ii<<7&266354560) | base.I64_extend_i32_u(int32(uint32(f8)>>11))<<32
	goto c
fl:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(l1&-266354561|l2<<7) | base.I64_extend_i32_u(int32(uint32(f8)>>4))<<32
	goto c
bl:
	m.StepsLeft = b - 1
	sc = Fn2937(m, R, aF, av, au, G)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		e = R
		f = ij
		g = cE
		h = Y
		i = dv
		j = c
		k = aF
		l = bo
		n = aW
		o = bJ
		p = ac
		q = W
		r = P
		s = S
		t = bz
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = ad
		C = aN
		E = G
		F = bt
		D = 9
		goto a
	}
	f9 = sc
	goto bm
bn:
	if f9 != 0 {
		b8 = f9
		bA = cE
		Q = Y
		bB = dv
		goto g
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if l5 == 0 {
		goto fm
	}
	l8 = l5
fn:
	dL = R
	gY = l8
	e2 = cE
	cb = Y + 1
	dM = dv
	dN = c
	dO = aF
	dP = aV
	dQ = bo
	dR = aW
	dS = bJ
	dT = ac
	cI = W
	dU = P
	cc = S
	dV = bz
	dW = X
	dX = aX
	dY = au
	dZ = aY
	d0 = aG
	d1 = av
	d2 = aH
	d3 = ad
	d4 = aN
	ef = G
	eg = bt
	goto o
fm:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	l7 = base.B2i32(l6 != 1)
	if l6 != 1 {
		b8 = l7
		bA = cE
		Q = Y
		bB = dv
		goto g
	}
	l8 = l7
	goto fn
bp:
	mc = Y
	goto bq
br:
	sh = *(*int32)(unsafe.Add(a, uint32(W)))
	ga = bz | sh
	goto bs
bt:
	if ga != 0 {
		me = ga
		cF = bz
		goto bz
	}
	gb = c + 16
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn2936(m, R, gb, au, av)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		e = R
		f = gb
		g = bA
		h = Q
		i = bB
		j = c
		k = aF
		l = bo
		n = aW
		o = bJ
		p = ac
		q = W
		r = P
		s = S
		t = bz
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = ad
		C = aN
		E = G
		F = bt
		D = 10
		goto a
	}
	goto bw
bx:
	md = bz
	goto by
bA:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	gc = base.B2i32(sn == 0)
	goto bB
bC:
	if gc != 0 {
		mx = gc
		my = bA
		mz = bB
		gl = bJ
		goto bH
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mg = 8
	ik = int32(uint32(gd&65280) >> (uint(mg) % 32))
	sp = gd<<(uint(mg)%32) | ik
	*(*uint16)(unsafe.Add(a, uint32(mf))) = uint16(sp)
	aP = gd + mf
	mh = base.B2i32(127 < uint64(G))
	if mh == 0 {
		goto fo
	}
	mi = base.B2i32(16383 < uint64(G))
	if mi == 0 {
		goto fp
	}
	if uint64(G) <= 72057594037927935 {
		goto fq
	}
	*(*uint8)(unsafe.Add(a, uint32(aP)+8)) = uint8(G)
	is = base.I32_wrap_i64(G)
	b9 = 128
	sz = int32(uint32(is)>>8) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+7)) = uint8(sz)
	sA = int32(uint32(is)>>15) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+6)) = uint8(sA)
	sB = int32(uint32(is)>>22) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+5)) = uint8(sB)
	sC = base.I32_wrap_i64(int64(uint64(G)>>29)) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+4)) = uint8(sC)
	sD = base.I32_wrap_i64(int64(uint64(G)>>36)) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+3)) = uint8(sD)
	sE = base.I32_wrap_i64(int64(uint64(G)>>43)) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(sE)
	sF = base.I32_wrap_i64(int64(uint64(G)>>50)) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(sF)
	sG = base.I32_wrap_i64(int64(uint64(G)>>57)) | b9
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(sG)
	mw = 9
fr:
	it = mi
	iu = ik
	gh = mw
C:
	sH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(sH)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gd + gh
	eO = c + 16
	gi = gh
	gj = it
	gk = iu
	goto bD
fo:
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(G)
	it = mh
	iu = ik
	gh = 1
	goto C
fp:
	mj = base.I32_wrap_i64(G)
	mk = mj & 127
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(mk)
	ml = int32(uint32(mj)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ml)
	it = ml
	iu = mk
	gh = 2
	goto C
fq:
	sq = m.G0
	eM = sq - 16
	jF = G
	eN = 1
	il = eM + 3
	ge = 0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = base.I32_wrap_i64(jF) | 128
	*(*uint8)(unsafe.Add(a, uint32(ge+(eM+6)))) = uint8(sr)
	im = 1
	in = ge + im
	pM = int64(uint64(jF) >> 7)
	if pM != 0 {
		jF = pM
		eN = eN + im
		il = il + im
		ge = in
		goto fs
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+6)))
	st = ss & 127
	*(*uint8)(unsafe.Add(a, uint32(eM)+6)) = uint8(st)
	mm = eN & 3
	mn = 0
	if 4 <= uint32(eN) {
		goto ft
	}
	ms = ge
	mt = mn
fu:
	ip = aP + mt
	iq = eM + 6 + ms
	mu = mm
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	*(*uint8)(unsafe.Add(a, uint32(ip))) = uint8(sy)
	ir = 1
	mv = mu - ir
	if mv != 0 {
		ip = ip + ir
		iq = iq - ir
		mu = mv
		goto fv
	}
fw:
	mw = in
	goto fr
ft:
	dw = il
	io = mn
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = aP + io
	mo = 3
	su = int32(*(*uint8)(unsafe.Add(a, uint32(dw+mo))))
	*(*uint8)(unsafe.Add(a, uint32(gf))) = uint8(su)
	mp = 1
	mq = 2
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(dw+mq))))
	*(*uint8)(unsafe.Add(a, uint32(gf+mp))) = uint8(sv)
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(dw+mp))))
	*(*uint8)(unsafe.Add(a, uint32(gf+mq))) = uint8(sw)
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	*(*uint8)(unsafe.Add(a, uint32(gf+mo))) = uint8(sx)
	mr = 4
	gg = io + mr
	if eN&-4 != gg {
		dw = dw - mr
		io = gg
		goto fx
	}
	if mm == 0 {
		goto fw
	}
	ms = gg ^ -1 + in
	mt = gg
	goto fu
bE:
	m.StepsLeft = b - 1
	Fn2938(m, R, eO, G)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		e = R
		f = eO
		g = gi
		h = Q
		i = gj
		j = c
		k = aF
		l = bo
		n = aW
		o = gk
		p = ac
		q = W
		r = P
		s = S
		t = cF
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = ad
		C = aN
		E = G
		F = bt
		D = 11
		goto a
	}
	goto bF
bI:
	iv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = iv + sM
	aU = G - bt
	mA = base.B2i32(127 < uint64(aU))
	if mA == 0 {
		goto fy
	}
	mB = base.B2i32(16383 < uint64(aU))
	if mB == 0 {
		goto fz
	}
	if uint64(aU) <= 72057594037927935 {
		goto fA
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ)+8)) = uint8(aU)
	iD = base.I32_wrap_i64(aU)
	ca = 128
	sW = int32(uint32(iD)>>8) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+7)) = uint8(sW)
	sX = int32(uint32(iD)>>15) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+6)) = uint8(sX)
	sY = int32(uint32(iD)>>22) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+5)) = uint8(sY)
	sZ = base.I32_wrap_i64(int64(uint64(aU)>>29)) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(sZ)
	s0 = base.I32_wrap_i64(int64(uint64(aU)>>36)) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+3)) = uint8(s0)
	s1 = base.I32_wrap_i64(int64(uint64(aU)>>43)) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+2)) = uint8(s1)
	s2 = base.I32_wrap_i64(int64(uint64(aU)>>50)) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ)+1)) = uint8(s2)
	s3 = base.I32_wrap_i64(int64(uint64(aU)>>57)) | ca
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(s3)
	mP = 9
fB:
	iE = mB
	iF = gl
	iG = mP
D:
	mQ = iG + iv
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mQ
	mR = mQ
	mS = iv
	mT = iE
	mU = iF
	pO = aU
	goto bJ
fy:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aU)
	iE = mA
	iF = gl
	iG = 1
	goto D
fz:
	mC = base.I32_wrap_i64(aU)
	mD = mC & 127
	*(*uint8)(unsafe.Add(a, uint32(aQ)+1)) = uint8(mD)
	mE = int32(uint32(mC)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(mE)
	iE = mE
	iF = mD
	iG = 2
	goto D
fA:
	sN = m.G0
	eP = sN - 16
	jG = aU
	eQ = 1
	iw = eP + 3
	gm = 0
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = base.I32_wrap_i64(jG) | 128
	*(*uint8)(unsafe.Add(a, uint32(gm+(eP+6)))) = uint8(sO)
	ix = 1
	iy = gm + ix
	pN = int64(uint64(jG) >> 7)
	if pN != 0 {
		jG = pN
		eQ = eQ + ix
		iw = iw + ix
		gm = iy
		goto fC
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+6)))
	sQ = sP & 127
	*(*uint8)(unsafe.Add(a, uint32(eP)+6)) = uint8(sQ)
	mF = eQ & 3
	mG = 0
	if 4 <= uint32(eQ) {
		goto fD
	}
	mL = gm
	mM = mG
fE:
	iA = aQ + mM
	iB = eP + 6 + mL
	mN = mF
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(sV)
	iC = 1
	mO = mN - iC
	if mO != 0 {
		iA = iA + iC
		iB = iB - iC
		mN = mO
		goto fF
	}
fG:
	mP = iy
	goto fB
fD:
	dx = iw
	iz = mG
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = aQ + iz
	mH = 3
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(dx+mH))))
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(sR)
	mI = 1
	mJ = 2
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(dx+mJ))))
	*(*uint8)(unsafe.Add(a, uint32(gn+mI))) = uint8(sS)
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(dx+mI))))
	*(*uint8)(unsafe.Add(a, uint32(gn+mJ))) = uint8(sT)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	*(*uint8)(unsafe.Add(a, uint32(gn+mH))) = uint8(sU)
	mK = 4
	gp = iz + mK
	if eQ&-4 != gp {
		dx = dx - mK
		iz = gp
		goto fH
	}
	if mF == 0 {
		goto fG
	}
	mL = gp ^ -1 + iy
	mM = gp
	goto fE
bK:
	mW = *(*int32)(unsafe.Add(a, uint32(W)))
	if mW != 0 {
		aw = R
		c7 = mW
		c8 = gq
		bs = Q
		a0 = eR
		Z = c
		bq = aF
		a1 = aV
		a2 = bo
		aR = aW
		a3 = eS
		cd = ac
		ae = W
		a4 = P
		a5 = S
		a6 = cF
		a7 = X
		a8 = aX
		a9 = au
		ba = aY
		bb = aG
		bc = av
		bd = aH
		be = ad
		bf = aN
		bh = G
		bi = bE
		goto h
	}
	iH = base.B2i32(aH != 1)
	goto bL
bM:
	if iH == 0 {
		goto fI
	}
	aZ = Q + P
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	iJ = m2 & 255
	if 0 <= m2 {
		eX = iJ
		gt = 1
		goto t
	}
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+1)))
	m4 = m3 & 255
	if 0 <= m3 {
		goto fJ
	}
	m5 = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+2)))
	if 0 <= m5 {
		goto fK
	}
	bN = c + 280
	iK = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if 0 <= iK {
		goto fL
	}
	m6 = 255
	m7 = iK & m6
	m8 = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+1)))
	iL = m8 & m6
	if 0 <= m8 {
		goto fM
	}
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+2)))
	eW = (m9&127 | m7<<14) & 2080895
	if 0 <= m9 {
		goto fN
	}
	na = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+3)))
	gr = (iL<<14 | na&127) & 2080895
	if 0 <= na {
		goto fO
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	iM = nb | eW<<14
	nc = base.I32_extend8_s(nb)
	if 0 <= nc {
		goto fP
	}
	nd = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+5)))
	iN = nd&255 | gr<<14
	gs = gr | eW<<7
	if 0 <= nd {
		goto fQ
	}
	ne = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+6)))
	nf = ne&255 | iM<<14
	if 0 <= ne {
		goto fR
	}
	nh = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+7)))
	ni = nh&255 | iN<<14
	nj = nf & 2080895
	if 0 <= nh {
		goto fS
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	nk = 15
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(ni<<8&532709120|(ta|nj<<(uint(nk)%32))) | base.I64_extend_i32_u(int32(uint32(nc)>>3)&nk|gs<<4)<<32
	bO = 9
d:
	tb = *(*int32)(unsafe.Add(a, uint32(c)+280))
	eX = tb & 2147483647
	gt = bO
t:
	cG = eX
	eY = gt
	gu = base.B2i32(aG == 0)
	gv = aZ
	eZ = int32(uint32(eX) >> 1)
	goto bN
fI:
	if S <= Q {
		goto fT
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	if mX != 0 {
		dE = dy
		gV = mX
		dF = Q
		dG = eR
		dH = bo
		dI = eS
		dJ = ac
		dK = ad
		ee = bE
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s7 = 0
	*(*uint8)(unsafe.Add(a, uint32(eT+dy))) = uint8(s7)
	mY = 1
	eU = dy + mY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eU
	eV = Q + mY
	s8 = base.B2i32(S <= eV)
	if S <= eV {
		i3 = dy
		gT = eV
		i4 = Q
		gU = eU
		i5 = eT
		i6 = s8
		i7 = ac
		i8 = ad
		jI = bE
		goto z
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(eV+P))))
	if iI != 0 {
		i3 = dy
		gT = eV
		i4 = Q
		gU = eU
		i5 = eT
		i6 = iI
		i7 = ac
		i8 = ad
		jI = bE
		goto z
	}
	mZ = eU + eT
	s9 = 0
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(s9)
	m0 = 2
	m1 = dy + m0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = m1
	dE = m1
	gV = mZ
	dF = Q + m0
	dG = eU
	dH = eT
	dI = iI
	dJ = ac
	dK = ad
	ee = bE
	goto n
fT:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dE = s6
	gV = gq
	dF = Q
	dG = eR
	dH = bo
	dI = eS
	dJ = ac
	dK = ad
	ee = bE
	goto n
fJ:
	eX = m4 | iJ<<7&16256
	gt = 2
	goto t
fK:
	eX = m5 | (iJ<<14&2080768 | m4<<7&16256)
	gt = 3
	goto t
fL:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(iK) & 255
	bO = 1
	goto d
fM:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(m7<<7&16256 | iL)
	bO = 2
	goto d
fN:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(eW | iL<<7&16256)
	bO = 3
	goto d
fO:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(gr | eW<<7)
	bO = 4
	goto d
fP:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(iM|gr<<7) | base.I64_extend_i32_u(int32(uint32(eW)>>18))<<32
	bO = 5
	goto d
fQ:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(iN|iM<<7&266354560) | base.I64_extend_i32_u(int32(uint32(gs)>>18))<<32
	bO = 6
	goto d
fR:
	ng = 7
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(nf&-266354561|iN<<(uint(ng)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(gs)>>11))<<32
	bO = ng
	goto d
fS:
	*(*int64)(unsafe.Add(a, uint32(bN))) = base.I64_extend_i32_u(ni&-266354561|nj<<7) | base.I64_extend_i32_u(int32(uint32(gs)>>4))<<32
	bO = 8
	goto d
bO:
	if gu != 0 {
		iO = cG
		iP = gu
		jH = bE
		goto x
	}
	nl = base.B2i32(cG&1 == 0)
	if cG&1 == 0 {
		iO = cG
		iP = nl
		jH = bE
		goto x
	}
	nm = cG & -2
	gw = nm
	gx = nl
	fv = base.I64_extend_i32_u(nm)
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2822(m, W, aN, fv)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		e = R
		f = gw
		g = eY
		h = Q
		i = gx
		j = c
		k = aF
		l = gv
		n = aW
		o = eZ
		p = ac
		q = W
		r = P
		s = S
		t = cF
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = ad
		C = aN
		E = G
		F = fv
		D = 12
		goto a
	}
	goto bR
bS:
	no = gw
	dz = eY + Q
	np = gx
	br = eZ
	hB = fv
	goto bV
bT:
	nn = eZ
	goto bU
bW:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nr = br + nq
	ti = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gy = nr
	gz = nq
	iQ = base.B2i32(X < nr+ti)
	goto bX
bY:
	if iQ != 0 {
		ny = 0
		dA = dz + P
		goto bZ
	}
	ns = 0
	nt = base.B2i32(br == ns)
	if nt == ns {
		goto fU
	}
	nw = gz
	nx = nt
fV:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gy
	gN = gy
	gO = nw
	gP = nx
	gQ = gv
	gR = ac
	gS = ad
	goto y
fU:
	tk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nu = tk + gz
	nv = dz + P
	base.MemoryCopy(m, nu, nv, br)
	nw = nu
	nx = nv
	goto fV
b1:
	nA = *(*int32)(unsafe.Add(a, uint32(W)))
	if nA != 0 {
		gN = nA
		gO = iR
		gP = iS
		gQ = gA
		gR = cH
		gS = dA
		goto y
	}
	nB = br - cH
	iT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gB = X - (iT + nC)
	if nB <= gB {
		dC = nB
		i2 = gA
		goto E
	}
	aI = cH + dA
	tm = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if 0 <= tm {
		dB = 1
		goto u
	}
	tn = int32(*(*int8)(unsafe.Add(a, uint32(aI)+1)))
	if 0 <= tn {
		dB = 2
		goto u
	}
	to = int32(*(*int8)(unsafe.Add(a, uint32(aI)+2)))
	if 0 <= to {
		dB = 3
		goto u
	}
	bP = c + 280
	iU = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if 0 <= iU {
		goto fW
	}
	nD = 255
	nE = iU & nD
	nF = int32(*(*int8)(unsafe.Add(a, uint32(aI)+1)))
	iV = nF & nD
	if 0 <= nF {
		goto fX
	}
	nG = int32(*(*int8)(unsafe.Add(a, uint32(aI)+2)))
	e0 = (nG&127 | nE<<14) & 2080895
	if 0 <= nG {
		goto fY
	}
	nH = int32(*(*int8)(unsafe.Add(a, uint32(aI)+3)))
	gC = (iV<<14 | nH&127) & 2080895
	if 0 <= nH {
		goto fZ
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	iW = nI | e0<<14
	nJ = base.I32_extend8_s(nI)
	if 0 <= nJ {
		goto f0
	}
	nK = int32(*(*int8)(unsafe.Add(a, uint32(aI)+5)))
	iX = nK&255 | gC<<14
	gD = gC | e0<<7
	if 0 <= nK {
		goto f1
	}
	nL = int32(*(*int8)(unsafe.Add(a, uint32(aI)+6)))
	nM = nL&255 | iW<<14
	if 0 <= nL {
		goto f2
	}
	nO = int32(*(*int8)(unsafe.Add(a, uint32(aI)+7)))
	nP = nO&255 | iX<<14
	nQ = nM & 2080895
	if 0 <= nO {
		goto f3
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	nR = 15
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(nP<<8&532709120|(tp|nQ<<(uint(nR)%32))) | base.I64_extend_i32_u(int32(uint32(nJ)>>3)&nR|gD<<4)<<32
	bQ = 9
e:
	dB = bQ
u:
	if gB <= dB {
		goto f4
	}
	gE = dB
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = aI + gE
	tq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	if 0 <= tq {
		gH = 1
		goto v
	}
	tr = int32(*(*int8)(unsafe.Add(a, uint32(bp)+1)))
	if 0 <= tr {
		gH = 2
		goto v
	}
	ts = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	if 0 <= ts {
		gH = 3
		goto v
	}
	bR = c + 280
	iY = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	if 0 <= iY {
		goto f6
	}
	nS = 255
	nT = iY & nS
	nU = int32(*(*int8)(unsafe.Add(a, uint32(bp)+1)))
	iZ = nU & nS
	if 0 <= nU {
		goto f7
	}
	nV = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	e1 = (nV&127 | nT<<14) & 2080895
	if 0 <= nV {
		goto f8
	}
	nW = int32(*(*int8)(unsafe.Add(a, uint32(bp)+3)))
	gF = (iZ<<14 | nW&127) & 2080895
	if 0 <= nW {
		goto f9
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	i0 = nX | e1<<14
	nY = base.I32_extend8_s(nX)
	if 0 <= nY {
		goto ga
	}
	nZ = int32(*(*int8)(unsafe.Add(a, uint32(bp)+5)))
	i1 = nZ&255 | gF<<14
	gG = gF | e1<<7
	if 0 <= nZ {
		goto gb
	}
	n0 = int32(*(*int8)(unsafe.Add(a, uint32(bp)+6)))
	n1 = n0&255 | i0<<14
	if 0 <= n0 {
		goto gc
	}
	n3 = int32(*(*int8)(unsafe.Add(a, uint32(bp)+7)))
	n4 = n3&255 | i1<<14
	n5 = n1 & 2080895
	if 0 <= n3 {
		goto gd
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	n6 = 15
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(n4<<8&532709120|(tt|n5<<(uint(n6)%32))) | base.I64_extend_i32_u(int32(uint32(nY)>>3)&n6|gG<<4)<<32
	bS = 9
f:
	gH = bS
v:
	n7 = gE + gH
	if n7 <= gB {
		gE = n7
		goto f5
	}
	dC = gE
	i2 = aI
E:
	n8 = 0
	n9 = base.B2i32(dC == n8)
	if n9 == n8 {
		goto ge
	}
	oc = n9
	od = gB
gf:
	oe = dC + iT
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = oe
	gI = base.B2i32(oe+nC < X)
	gJ = oc
	gK = od
	gL = i2
	dD = dC + cH
	goto b2
fW:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(iU) & 255
	bQ = 1
	goto e
fX:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(nE<<7&16256 | iV)
	bQ = 2
	goto e
fY:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(e0 | iV<<7&16256)
	bQ = 3
	goto e
fZ:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(gC | e0<<7)
	bQ = 4
	goto e
f0:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(iW|gC<<7) | base.I64_extend_i32_u(int32(uint32(e0)>>18))<<32
	bQ = 5
	goto e
f1:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(iX|iW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(gD)>>18))<<32
	bQ = 6
	goto e
f2:
	nN = 7
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(nM&-266354561|iX<<(uint(nN)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(gD)>>11))<<32
	bQ = nN
	goto e
f3:
	*(*int64)(unsafe.Add(a, uint32(bP))) = base.I64_extend_i32_u(nP&-266354561|nQ<<7) | base.I64_extend_i32_u(int32(uint32(gD)>>4))<<32
	bQ = 8
	goto e
f4:
	dC = dB
	i2 = aI
	goto E
f6:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(iY) & 255
	bS = 1
	goto f
f7:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(nT<<7&16256 | iZ)
	bS = 2
	goto f
f8:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(e1 | iZ<<7&16256)
	bS = 3
	goto f
f9:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(gF | e1<<7)
	bS = 4
	goto f
ga:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(i0|gF<<7) | base.I64_extend_i32_u(int32(uint32(e1)>>18))<<32
	bS = 5
	goto f
gb:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(i1|i0<<7&266354560) | base.I64_extend_i32_u(int32(uint32(gG)>>18))<<32
	bS = 6
	goto f
gc:
	n2 = 7
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(n1&-266354561|i1<<(uint(n2)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(gG)>>11))<<32
	bS = n2
	goto f
gd:
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(n4&-266354561|n5<<7) | base.I64_extend_i32_u(int32(uint32(gG)>>4))<<32
	bS = 8
	goto f
ge:
	tu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oa = iT + tu
	ob = cH + dA
	base.MemoryCopy(m, oa, ob, dC)
	oc = oa
	od = ob
	goto gf
b3:
	if gI != 0 {
		of = gI
		goto b7
	}
	gM = c + 16
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2939(m, R, gM)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		e = R
		f = gM
		g = gJ
		h = dz
		i = gK
		j = c
		k = aF
		l = gL
		n = aW
		o = br
		p = dD
		q = W
		r = P
		s = S
		t = cF
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = dA
		C = aN
		E = G
		F = hB
		D = 13
		goto a
	}
	goto b6
b8:
	og = base.B2i32(dD < br)
	if dD < br {
		nz = og
		iR = gJ
		iS = gK
		gA = gL
		cH = dD
		goto b0
	}
	oh = og
	goto b9
ca:
	ja = gN
	jb = gO
	jc = dz + br
	jd = gP
	je = gQ
	jf = br
	jg = gR
	jh = gS
	jJ = hB
	goto A
cb:
	oi = gU
	oj = gT
	goto cc
cd:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tC = base.B2i32(gW+dE < X)
	if gW+dE < X {
		ja = tC
		jb = gW
		jc = dF
		jd = dG
		je = dH
		jf = dI
		jg = dJ
		jh = dK
		jJ = ee
		goto A
	}
	gX = c + 16
	i9 = gW
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2939(m, R, gX)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		e = R
		f = gX
		g = i9
		h = dF
		i = dG
		j = c
		k = aF
		l = dH
		n = aW
		o = dI
		p = dJ
		q = W
		r = P
		s = S
		t = cF
		u = X
		v = aX
		w = au
		x = aY
		y = aG
		z = av
		A = aH
		B = dK
		C = aN
		E = G
		F = ee
		D = 14
		goto a
	}
	goto cg
ch:
	pP = jJ
	goto ci
cj:
	gZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if gZ != 0 {
		cJ = dL
		cK = gZ
		cL = e2
		cM = cb
		cN = dM
		cO = dN
		cP = dO
		cQ = dP
		cR = dQ
		cS = dR
		cT = dS
		cU = dT
		cV = cI
		cW = dU
		cX = cc
		cY = dV
		cZ = dW
		bT = dX
		c0 = dY
		c1 = dZ
		c2 = d0
		c3 = d1
		c4 = d2
		c5 = d3
		c6 = d4
		dm = ef
		dn = eg
		goto i
	}
	ok = base.B2i32(cb < cc)
	if cb < cc {
		R = dL
		lu = gZ
		cC = ok
		f1 = cb
		by = dM
		c = dN
		aF = dO
		aV = dP
		bo = dQ
		aW = dR
		bJ = dS
		ac = dT
		W = cI
		P = dU
		S = cc
		bz = dV
		X = dW
		aX = dX
		au = dY
		aY = dZ
		aG = d0
		av = d1
		aH = d2
		ad = d3
		aN = d4
		jE = ef
		bt = eg
		goto a8
	}
	ol = gZ
	om = ok
	goto ck
cl:
	if cK != 0 {
		aw = cJ
		c7 = cK
		c8 = cL
		bs = cM
		a0 = cN
		Z = cO
		bq = cP
		a1 = cQ
		a2 = cR
		aR = cS
		a3 = cT
		cd = cU
		ae = cV
		a4 = cW
		a5 = cX
		a6 = cY
		a7 = cZ
		a8 = bT
		a9 = c0
		ba = c1
		bb = c2
		bc = c3
		bd = c4
		be = c5
		bf = c6
		bh = dm
		bi = dn
		goto h
	}
	tI = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(tI)+4))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = g0
	if g0 != 0 {
		bG = cJ
		O = g0
		k7 = cL
		eA = cM
		eB = cN
		bm = cO
		cr = cP
		cs = cQ
		ct = cR
		cu = cS
		cv = cT
		cw = cU
		bH = cV
		k8 = cW
		k9 = cX
		cx = cY
		bI = cZ
		b1 = bT
		la = c0
		b2 = c1
		b3 = c2
		lb = c3
		cy = c4
		cz = c5
		cA = c6
		dk = dm
		dl = dn
		goto aY
	}
	on = g0
	goto cm
cn:
	g1 = Z + 16
	c9 = Z + 8
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2940(m, aw, g1, c9)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		e = aw
		f = g1
		g = c9
		h = bs
		i = a0
		j = Z
		k = bq
		l = a2
		n = aR
		o = a3
		p = cd
		q = ae
		r = a4
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		E = bh
		F = bi
		D = 15
		goto a
	}
	goto cq
cr:
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	tN = base.B2i32(g2 <= 0)
	if g2 <= 0 {
		d = aw
		e8 = tN
		e9 = c9
		d8 = bs
		bU = a0
		L = Z
		aS = bq
		af = a1
		ax = a2
		ce = aR
		ag = a3
		ab = g2
		ah = ae
		ai = a4
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		ap = bb
		aq = bc
		ar = bd
		as = be
		at = bf
		bW = bh
		bX = bi
		goto j
	}
	tO = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	g3 = tO
	da = g2
	goto cs
ct:
	if g3 != 0 {
		op = g3
		aa = bq
		goto cz
	}
	g4 = Z + 12
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn2941(m, ae, g4)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		e = aw
		f = g4
		g = c9
		h = bs
		i = a0
		j = Z
		k = bq
		l = a2
		n = aR
		o = a3
		p = da
		q = ae
		r = a4
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		E = bh
		F = bi
		D = 16
		goto a
	}
	goto cw
cx:
	tT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	oo = tT
	goto cy
cA:
	tV = *(*int32)(unsafe.Add(a, uint32(ae)))
	g5 = tV
	goto cB
cC:
	if g5 != 0 {
		e5 = g5
		e6 = c9
		e7 = bs
		fx = bh
		goto p
	}
	tX = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	tY = *(*int32)(unsafe.Add(a, _consts[69]))
	tZ = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	e3 = tZ
	d5 = tX
	e4 = tY
	goto cD
cE:
	oq = t0
	goto cF
cG:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(a1 == 17) != 0 {
		goto gg
	}
	g6 = e4
gh:
	t4 = m.G1
	if g6 != 0 {
		goto gi
	}
	or = 1
gj:
	if or == 0 {
		ji = e3
		jj = d5
		jk = g6
		jK = bh
		goto cP
	}
	g7 = g6
	goto cH
gg:
	m.StepsLeft = b - 1
	t2 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	t3 = m.G1
	if t3 == 1 {
		e = aw
		f = e3
		g = d5
		h = e4
		i = a0
		j = Z
		k = aa
		l = a2
		n = aR
		o = a3
		p = da
		q = ae
		r = a4
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		E = bh
		F = bi
		D = 17
		goto a
	}
	g6 = t2
	goto gh
gi:
	or = t4
	goto gj
cI:
	os = 56
	ot = e3*os + os
	g8 = ot
	fw = base.I64_extend_i32_u(ot)
	goto cJ
cK:
	m.StepsLeft = b - 1
	t7 = Fn1672(m, d5, fw)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		e = aw
		f = g8
		g = d5
		h = g7
		i = a0
		j = Z
		k = aa
		l = a2
		n = aR
		o = a3
		p = da
		q = ae
		r = a4
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		E = fw
		F = bi
		D = 18
		goto a
	}
	g9 = t7
	goto cL
cM:
	ou = t9
	goto cN
cQ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 7
	e5 = ji
	e6 = jj
	e7 = jk
	fx = jK
	goto p
cR:
	uc = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	db = d6 + uc*56
	do = 0
	*(*int64)(unsafe.Add(a, uint32(db)+48)) = do
	*(*int64)(unsafe.Add(a, uint32(db)+40)) = do
	*(*int64)(unsafe.Add(a, uint32(db)+32)) = do
	*(*int64)(unsafe.Add(a, uint32(db)+24)) = do
	*(*int64)(unsafe.Add(a, uint32(db)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(db))) = do
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = d6
	ow = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ow != 0 {
		e5 = ow
		e6 = d6
		e7 = jl
		fx = jL
		goto p
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	oy = 1
	oz = ox + oy
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = oz
	d7 = d6 + ox*56
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = oy
	*(*int32)(unsafe.Add(a, uint32(d7))) = aR
	jM = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	oA = base.B2i32(jM == 0)
	if oA == 0 {
		goto gk
	}
gl:
	ud = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	oB = ud + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = oB
	oC = oB
	oD = oA
	oE = oz
	pQ = jM
	goto cS
gk:
	*(*int64)(unsafe.Add(a, uint32(d7)+16)) = jM
	wf = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(d7)+24)) = wf
	wg = int64(*(*int32)(unsafe.Add(a, uint32(aw)+40)))
	*(*int64)(unsafe.Add(a, uint32(d7)+48)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = wh + 1
	goto gl
cT:
	m.StepsLeft = b - 1
	Fn2942(m, aw, 0, aa)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		e = aw
		f = e5
		g = e6
		h = e7
		i = a0
		j = Z
		k = aa
		l = a2
		n = aR
		o = a3
		p = da
		q = ae
		r = a4
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		E = fx
		F = bi
		D = 19
		goto a
	}
	goto cU
cV:
	uh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ui = *(*int32)(unsafe.Add(a, uint32(d)))
	dc = ui
	ha = uh
	goto cW
cX:
	if ha != 0 {
		ea = dc
		dd = ha
		de = d8
		df = bU
		bC = aS
		aL = bW
		aM = bX
		goto B
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dc)+128))
	oF = base.B2i32(hb <= 0)
	if hb <= 0 {
		ea = dc
		dd = hb
		de = oF
		df = bU
		bC = aS
		aL = bW
		aM = bX
		goto B
	}
	d9 = hb
	hc = oF
	goto cY
cZ:
	oG = uk
	goto c0
c1:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(af == 20) != 0 {
		goto gm
	}
gn:
	un = m.G1
	if un == 0 {
		fm = dc
		fn = d9
		fo = hc
		fp = bU
		ed = aS
		fq = ce
		eh = bW
		ei = bX
		goto k
	}
	goto c2
gm:
	m.StepsLeft = b - 1
	Fn2834(m, d, 0)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		e = d
		f = dc
		g = d9
		h = hc
		i = bU
		j = L
		k = aS
		l = ax
		n = ce
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = bW
		F = bX
		D = 20
		goto a
	}
	goto gn
c3:
	jN = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	up = *(*int32)(unsafe.Add(a, uint32(d)+36))
	pR = jN + base.I64_extend_i32_s(ab+up)
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = pR
	oH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pS = base.I64_extend_i32_s(oH)
	pT = base.I64_div_u_s(pR, pS)
	oI = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	wi = base.I64_div_u_s(jN, pS)
	hd = oI * (base.I32_wrap_i64(pT-wi) * oH)
	he = L + 12
	jm = oI
	jO = jN
	jP = pT
	goto c4
c5:
	m.StepsLeft = b - 1
	ur = Fn2833(m, d, he, hd, d9)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		e = d
		f = hd
		g = d9
		h = he
		i = jm
		j = L
		k = aS
		l = ax
		n = ce
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = jO
		F = jP
		D = 21
		goto a
	}
	oJ = ur
	goto c6
c7:
	uu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(d)))
	oK = uv
	oL = uu
	goto c8
c9:
	ux = *(*int32)(unsafe.Add(a, uint32(ea)+132))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bC
	bg = ux
	goto da
db:
	oM = uy
	goto dc
dd:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(af == 22) != 0 {
		goto gp
	}
gq:
	uB = m.G1
	if uB == 0 {
		fm = ea
		fn = dd
		fo = de
		fp = df
		ed = bC
		fq = bg
		eh = aL
		ei = aM
		goto k
	}
	goto de
gp:
	m.StepsLeft = b - 1
	Fn2834(m, d, 0)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		e = d
		f = ea
		g = dd
		h = de
		i = df
		j = L
		k = bC
		l = ax
		n = bg
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 22
		goto a
	}
	goto gq
df:
	uD = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	hf = base.B2i32(uD <= 0)
	goto dg
dh:
	if hf != 0 {
		ff = hf
		fg = dd
		fh = de
		fi = df
		eb = bC
		goto q
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if oN != 0 {
		ff = oN
		fg = dd
		fh = de
		fi = df
		eb = bC
		goto q
	}
	oO = 1
	oP = 36
	goto di
dk:
	oR = *(*int32)(unsafe.Add(a, uint32(dg+fa)))
	uG = base.B2i32(oR < bg)
	if oR < bg {
		ff = cf
		fg = dg
		fh = uG
		fi = jn
		eb = fa
		goto q
	}
	fb = L + 16
	bV = cf - 1
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn2835(m, d, fb, bV, 0)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		e = d
		f = cf
		g = dg
		h = fb
		i = bV
		j = L
		k = fa
		l = ax
		n = bg
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 23
		goto a
	}
	goto dn
do:
	uK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bD = uK
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn2942(m, d, cf, bD)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == 1 {
		e = d
		f = cf
		g = dg
		h = fb
		i = bV
		j = L
		k = bD
		l = ax
		n = bg
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 24
		goto a
	}
	goto dr
ds:
	oS = dg + 12
	oT = cf + 1
	oU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	oV = base.B2i32(oU == 0)
	if oU == 0 {
		cf = oT
		dg = oS
		oQ = oV
		jn = bV
		fa = bD
		goto dj
	}
	fc = oT
	fd = oS
	fe = oV
	goto dt
du:
	m.StepsLeft = b - 1
	Fn2834(m, d, bD)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		e = d
		f = fc
		g = fd
		h = fe
		i = bV
		j = L
		k = bD
		l = ax
		n = bg
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 25
		goto a
	}
	goto dv
dw:
	if bD != 0 {
		oW = fc
		oX = fd
		hg = fe
		jo = bV
		aT = bD
		goto dz
	}
	fm = fc
	fn = fd
	fo = fe
	fp = bV
	ed = bD
	fq = bg
	eh = aL
	ei = aM
	goto k
dx:
	m.StepsLeft = b - 1
	Fn2834(m, d, eb)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		e = d
		f = ff
		g = fg
		h = fh
		i = fi
		j = L
		k = eb
		l = ax
		n = bg
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 26
		goto a
	}
	goto dy
dA:
	jp = *(*int32)(unsafe.Add(a, uint32(aT)))
	jq = 1
	jr = jp - jq
	*(*int32)(unsafe.Add(a, uint32(aT))) = jr
	uU = base.B2i32(jq < jp)
	if jq < jp {
		fm = uU
		fn = jr
		fo = hg
		fp = jo
		ed = aT
		fq = bg
		eh = aL
		ei = aM
		goto k
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	hh = base.B2i32(oY <= 0)
	js = jr
	jt = oY
	goto dB
dC:
	if hh != 0 {
		pe = hh
		hn = js
		ho = hg
		hp = jt
		hq = bg
		goto dZ
	}
	oZ = aT + 40
	o0 = 0
	goto dD
dF:
	o3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	hi = base.B2i32(o3 == 0)
	dh = o3
	goto dG
dH:
	if hi != 0 {
		o8 = hi
		fl = fk
		goto dW
	}
	uY = *(*int32)(unsafe.Add(a, _consts[64]))
	hj = base.B2i32(uY == 0)
	goto dI
dJ:
	if hj != 0 {
		o6 = hj
		jv = fk
		goto dP
	}
	u0 = *(*int32)(unsafe.Add(a, _consts[65]))
	hk = u0
	goto dK
dL:
	m.StepsLeft = b - 1
	u2 = m.T0[hk].(func(*base.Module, int32) int32)(m, dh)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		e = d
		f = ec
		g = fj
		h = hk
		i = fk
		j = L
		k = aT
		l = ax
		n = dh
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 27
		goto a
	}
	ju = u2
	goto dM
dN:
	u5 = 18699368
	u6 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = u6 - ju
	u7 = 18699404
	u8 = *(*int32)(unsafe.Add(a, _consts[67]))
	o4 = u8 - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = o4
	o5 = o4
	goto dO
dQ:
	va = *(*int32)(unsafe.Add(a, _consts[68]))
	hl = va
	goto dR
dS:
	m.StepsLeft = b - 1
	m.T0[hl].(func(*base.Module, int32))(m, dh)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		e = d
		f = ec
		g = fj
		h = hl
		i = jv
		j = L
		k = aT
		l = ax
		n = dh
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 28
		goto a
	}
	goto dT
dU:
	ve = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	o7 = ve
	goto dV
dX:
	o9 = ec + 12
	hm = fj + 1
	pa = base.B2i32(hm < fl)
	if hm < fl {
		ec = o9
		fj = hm
		o1 = pa
		fk = fl
		o2 = dh
		goto dE
	}
	pb = o9
	pc = hm
	pd = pa
	goto dY
d0:
	vh = *(*int32)(unsafe.Add(a, _consts[64]))
	hr = base.B2i32(vh == 0)
	goto d1
d2:
	if hr != 0 {
		pj = hr
		jx = hn
		goto d8
	}
	vj = *(*int32)(unsafe.Add(a, _consts[65]))
	hs = vj
	goto d3
d4:
	m.StepsLeft = b - 1
	vl = m.T0[hs].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		e = d
		f = hs
		g = hn
		h = ho
		i = hp
		j = L
		k = aT
		l = ax
		n = hq
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 29
		goto a
	}
	jw = vl
	goto d5
d6:
	vo = 18699368
	pf = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = pf - jw
	vp = 18699404
	vq = *(*int32)(unsafe.Add(a, _consts[67]))
	pg = vq - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = pg
	ph = pg
	pi = pf
	goto d7
d9:
	vs = *(*int32)(unsafe.Add(a, _consts[68]))
	ht = vs
	goto ea
eb:
	m.StepsLeft = b - 1
	m.T0[ht].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	vu = m.G1
	if vu == 1 {
		e = d
		f = ht
		g = jx
		h = ho
		i = hp
		j = L
		k = aT
		l = ax
		n = hq
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = aL
		F = aM
		D = 30
		goto a
	}
	goto ec
ed:
	vw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hu = vw
	goto ee
ef:
	if hu != 0 {
		pH = hu
		goto eu
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+12))
	hv = base.B2i32(pl <= 0)
	jy = pl
	di = pk
	goto eg
eh:
	if hv != 0 {
		pD = hv
		pE = jy
		goto es
	}
	pm = 0
	goto ei
ek:
	vA = *(*int32)(unsafe.Add(a, uint32(di)+20))
	pp = *(*int32)(unsafe.Add(a, uint32(vA+fr<<2)))
	jB = pp
	hw = base.B2i32(pp == 0)
	goto el
em:
	pq = vB
	goto en
eo:
	dj = jB
	pr = jz
	ps = hw
	hx = jA
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = m.G1
	if vC == 0 {
		goto gs
	}
	cg = pr
	hy = ps
gt:
	vF = m.G1
	if vF == 0 {
		goto gu
	}
	hz = hy
gv:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(af == 31) != 0 {
		goto gw
	}
	jC = hx
gx:
	vK = m.G1
	if vK == 0 {
		goto gy
	}
	pu = hz
gz:
	pv = pu
	hA = jC
gA:
	vP = m.G1
	if vP == 0 {
		goto gB
	}
	fs = pv
gC:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(af == 32) != 0 {
		goto gD
	}
gE:
	vT = m.G1
	if vT == 0 {
		goto gF
	}
	pw = dj
gG:
	vU = m.G1
	if vU != 0 {
		goto gH
	}
	vV = *(*int32)(unsafe.Add(a, uint32(di)+12))
	px = vV
gI:
	py = pw
	ft = px
	pz = fs
	pA = hA
	goto ep
gs:
	vD = *(*int32)(unsafe.Add(a, _consts[64]))
	vE = *(*int32)(unsafe.Add(a, uint32(dj)))
	cg = vE
	hy = base.B2i32(vD == 0)
	goto gt
gu:
	if hy != 0 {
		pv = hy
		hA = hx
		goto gA
	}
	vG = *(*int32)(unsafe.Add(a, _consts[65]))
	hz = vG
	goto gv
gw:
	m.StepsLeft = b - 1
	vI = m.T0[hz].(func(*base.Module, int32) int32)(m, dj)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		e = d
		f = dj
		g = cg
		h = hz
		i = fr
		j = L
		k = ed
		l = di
		n = hx
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = eh
		F = ei
		D = 31
		goto a
	}
	jC = vI
	goto gx
gy:
	vL = 18699368
	vM = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = vM - jC
	vN = 18699404
	vO = *(*int32)(unsafe.Add(a, _consts[67]))
	pt = vO - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = pt
	pu = pt
	goto gz
gB:
	vQ = *(*int32)(unsafe.Add(a, _consts[68]))
	fs = vQ
	goto gC
gD:
	m.StepsLeft = b - 1
	m.T0[fs].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		e = d
		f = dj
		g = cg
		h = fs
		i = fr
		j = L
		k = ed
		l = di
		n = hA
		o = ag
		p = ab
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		E = eh
		F = ei
		D = 32
		goto a
	}
	goto gE
gF:
	if cg != 0 {
		dj = cg
		pr = cg
		ps = fs
		hx = hA
		goto gr
	}
	pw = cg
	goto gG
gH:
	px = cg
	goto gI
eq:
	jD = fr + 1
	pB = base.B2i32(jD < ft)
	if jD < ft {
		pn = pB
		jz = ft
		po = pz
		fr = jD
		jA = pA
		goto ej
	}
	pC = pB
	goto er
et:
	pF = pE << 2
	if pF != 0 {
		goto gJ
	}
gK:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = pG
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = pG
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	fu = L
	goto l
gJ:
	vY = *(*int32)(unsafe.Add(a, uint32(di)+20))
	base.MemoryFill(m, vY, int32(0), pF)
	goto gK
ev:
	v0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v0 == 0 {
		goto gL
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pH
	goto ew
gL:
	v1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if v1 == 0 {
		fu = L
		goto l
	}
	goto gM
ex:
	m.G0 = fu + 288
	goto ey
}
func Fn2896(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2893(m, O, e)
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
	Fn2894(m, aK, O, hn, e)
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
	Fn2893(m, P, e)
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
	Fn2894(m, aM, P, lr, e)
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
	r1 = Fn1668(m)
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
	r6 = Fn1669(m, dS)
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
	sh = Fn2821(m, eK, aH, d, eL, eM)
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
	su = 18699368
	sv = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = sv - hQ
	sw = 18699404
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
	sH = Fn2908(m, eR, bf, b4, b3)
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
	sM = Fn2908(m, sL, e0, hY, eZ)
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
	sY = Fn1668(m)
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
	s2 = Fn1672(m, b5, a2)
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
	tc = Fn2080(m, e4, dW)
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
	th = Fn2080(m, e5, dX)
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
	tn = Fn2908(m, tm, h8, e7, e8)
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
	tE = 18699368
	tF = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = tF - ic
	tG = 18699404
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
	tY = 18699368
	tZ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = tZ - ig
	t0 = 18699404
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
	ug = Fn1668(m)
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
	uk = Fn1672(m, cg, a3)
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
	uB = Fn1668(m)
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
	uG = Fn1669(m, d1)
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
	vi = Fn2908(m, vh, o4, cn+8, o5)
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
	uP = Fn2908(m, oi, oj, i3, cj)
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
	uS = Fn2908(m, uQ, uR, i3, cj)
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
	uY = Fn2908(m, uW, uX, ov, ow)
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
	u7 = Fn2080(m, fP, d3)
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
	vc = Fn2080(m, fQ, d4)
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
	vt = 18699368
	vu = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = vu - jq
	vv = 18699404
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
func Fn4431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, kr, ks, kt, ku, kv, I, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, aa, g, f3, f4, f5, f6, f7, f8, f9, ca, ab int32
	var ac, ga, ad, kK, kL, kM, kN, kO, kP, kQ, h, kR, kS, gb, kT, kU int32
	var cb, kV, cc, kW, gc, cd, kX, ef, a9, gd, ge, gf, gg, eg, gh, gi int32
	var gj, eh, gk, gl, kY, bx, gm, kZ, ei, ej, by, c, d, e, k0, gn int32
	var ce, gp, k1, gq, gr, bz, cf, cg, gs, k2, ek, ch, ci, cj, el, em int32
	var k3, az, aA, en, k4, gt, k5, ck, cl, gu, cm, gv, k6, gw, k7, gx int32
	var gy, eo, ep, gz, eq, k8, k9, gA, gB, gC, er, aI, ba, bb, ap, bA int32
	var es, la, gD, cn, lb, lc, ld, le, lf, bB, lg, lh, li, lj, lk, bC int32
	var et, gE, gF, co, ll, lm, ln, lo, lp, lq, lr, cp, ls, lt, gG, bD int32
	var cq, lu, bE, lv, gH, gI, lw, lx, eu, ly, cr, gJ, lz, lA, cs, ct int32
	var lB, lC, gK, lD, gL, cu, gM, gN, lE, gO, ev, ew, lF, lG, cv, lH int32
	var lI, lJ, gP, gQ, lK, ex, ey, ez, eA, lL, lM, lN, lO, lP, lQ, bF int32
	var lR, lS, lT, gR, lU, f, lV, lW, cw, lX, cx, lY, lZ, l2, l3, l4 int32
	var bG, l5, l6, l7, l8, l9, bH, eB, gS, gT, cy, ma, mb, mc, md, me int32
	var mf, mg, cz, mh, mi, gU, cA, bI, mj, bJ, mk, gV, gW, ml, mm, eC int32
	var mn, cB, gX, mo, mp, cC, cD, mq, mr, gY, ms, gZ, cE, g0, g1, mt int32
	var g2, eD, eE, mu, mv, cF, mw, mx, my, g3, g4, mz, eF, eG, eH, eI int32
	var mA, mB, mC, mD, mE, mF, bK, mG, mH, mI, g5, g6, mJ, eJ, mK, mL int32
	var cG, aW, bc, cH, mM, mN, mO, aX, mP, g7, g8, eK, g9, mQ, ha, hb int32
	var cI, eL, eM, D, aB, af, ag, ah, cJ, mR, hc, mS, aY, aq, mT, eN int32
	var hd, mU, cK, y, mV, mW, mX, cL, mY, mZ, m0, m1, m2, m3, eO, m4 int32
	var m5, m6, bL, bM, cM, m7, m8, m9, na, nb, nc, nd, eP, ne, nf, he int32
	var ng, nh, hf, hg, ni, nj, eQ, nk, cN, nl, nm, hh, nn, hi, no, hj int32
	var hk, np, nq, nr, ns, nt, nu, eR, nv, nw, nx, eS, ny, ar, nz, hl int32
	var cO, nA, cP, nB, nC, nD, nE, nF, cQ, nG, nH, nI, nJ, cR, hm, hn int32
	var ho, nK, nL, nM, nN, nO, nP, nQ, hp, nR, hq, hr, eT, ai, eU, nS int32
	var eV, cS, eW, nT, hs, nU, nV, cT, nW, nX, ht, hu, nY, nZ, n0, n1 int32
	var n2, n3, n4, cU, n5, n6, n7, cV, n8, aZ, n9, oa, ob, eX, bN, oc int32
	var od, oe, hv, of, og, eY, bO, z, cW, oh, oi, cX, oj, ok, ol, bP int32
	var om, hw, hx, hy, hz, hA, eZ, aj, hB, bd, ak, on, be, oo, cY, op int32
	var cZ, oq, c0, or, e0, bf, hC, hD, hE, hF, e1, hG, hH, hI, e2, hJ int32
	var hK, os, bQ, hL, ot, ae, E, e3, A, ou, hM, ov, hN, ow, hO, ox int32
	var aw, oy, oz, oA, c1, oB, oC, aJ, c2, oD, hP, oE, oF, c3, oG, oH int32
	var bg, oI, hQ, oJ, oK, oL, e4, oM, e5, hR, hS, e6, c4, oN, oO, bh int32
	var hT, oP, e7, a0, oQ, oR, hU, c5, c6, hV, hW, hX, hY, hZ, bR, aK int32
	var bi, aL, aM, oS, oT, bj, oU, oV, oW, bS, oX, h0, oY, h1, ax, h2 int32
	var bT, h3, h4, bk, bl, bm, oZ, o0, h5, o1, h6, o2, c7, bU, c8, a1 int32
	var bV, o3, o4, o5, aN, o6, c9, h7, o7, h8, h9, ia, ib, J, ic, e8 int32
	var K, L, N, o8, id, ie, da, db, B, C, o9, ig, pa, bW, ay, pb int32
	var e9, pc, pd, dc, fa, pe, pf, pg, ph, pi, pj, fb, pk, pl, pm, bX int32
	var bY, dd, pn, po, pp, pq, pr, ps, pt, fc, pu, pv, ih, pw, px, ii int32
	var ij, py, pz, fd, pA, de, pB, pC, ik, pD, il, pE, im, in, pF, pG int32
	var pH, pI, pJ, pK, fe, pL, pM, pN, ff, pO, F, pP, pQ, df, pR, pS int32
	var pT, fg, pU, dg, pV, fh, pW, io, fi, pX, pY, pZ, fj, p0, dh, p1 int32
	var di, p2, p3, p4, p5, p6, dj, p7, p8, p9, qa, dk, ip, iq, ir, qb int32
	var qc, qd, qe, qf, qg, qh, is, qi, it, iu, fk, al, fl, qj, fm, dl int32
	var fn, qk, iv, ql, qm, dm, qn, qo, iw, ix, qp, qq, qr, qs, qt, qu int32
	var qv, dn, qw, qx, qy, do, qz, bZ, qA, iy, dp, qB, qC, qD, fo, b0 int32
	var qE, qF, qG, iz, qH, qI, iA, iB, fp, qJ, dq, iC, iD, iE, iF, fq int32
	var iG, b1, fr, qK, iH, iI, qL, iJ, iK, fs, dr, ft, fu, qM, qN, iL int32
	var fv, as, fw, G, ds, qO, dt, am, qP, iM, qQ, qR, fx, qS, iN, iO int32
	var iP, qT, iQ, fy, b2, qU, qV, qW, du, qX, qY, iR, qZ, dv, b3, q0 int32
	var q1, q2, q3, q4, q5, q6, q7, bn, q8, q9, ra, rb, rc, rd, re, iS int32
	var rf, rg, rh, ri, dw, rj, iT, rk, rl, iU, rm, rn, ro, rp, rq, rr int32
	var iV, rs, rt, ru, rv, rw, iW, rx, b4, ry, fz, iX, iY, a2, aC, aD int32
	var aE, at, rz, rA, fA, dx, dy, dz, fB, rB, rC, iZ, fC, dA, a3, dB int32
	var rD, rE, i0, b5, dC, rF, i1, rG, rH, rI, rJ, rK, rL, rM, rN, bo int32
	var rO, rP, rQ, rR, rS, rT, rU, i2, rV, rW, rX, rY, dD, rZ, i3, r0 int32
	var r1, i4, r2, r3, r4, r5, r6, r7, i5, r8, r9, sa, sb, sc, i6, sd int32
	var i7, i8, se, i9, b6, dE, sf, ja, sg, sh, si, sj, sk, sl, sm, sn int32
	var bp, so, sp, sq, sr, ss, st, su, jb, sv, sw, sx, sy, dF, sz, jc int32
	var sA, sB, jd, sC, sD, sE, sF, sG, sH, je, sI, sJ, sK, sL, sM, jf int32
	var sN, jg, jh, sO, fD, dG, ji, jj, sP, jk, jl, jm, jn, dH, dI, jo int32
	var dJ, dK, dL, dM, dN, sQ, jp, fE, fF, fG, fH, aF, fI, bq, br, bs int32
	var a4, sR, sS, sT, jq, sU, b7, a5, a6, bt, sV, sW, sX, sY, sZ, s0 int32
	var s1, s2, s3, bu, s4, s5, s6, s7, s8, s9, ta, jr, tb, tc, td, te int32
	var dO, tf, js, tg, th, jt, ti, tj, tk, tl, tm, tn, ju, to, tp, tq int32
	var tr, ts, jv, tt, dP, tu, jw, tv, tw, jx, jy, dQ, aG, tx, fJ, ty int32
	var tz, tA, dR, dS, dT, fK, dU, dV, dW, dX, dY, tB, tC, a7, aO, aP int32
	var aQ, aR, a8, aS, aT, aU, tD, tE, fL, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, tF, tG, jI, jJ, jK, O, P, an, au, av, ao, Q, R, H int32
	var S, T, U, V, W, X, tH, dZ, jL, jM, jN, jO, aH, jP, jQ, tI int32
	var jR, tJ, d0, b8, aV, tK, jS, tL, tM, tN, tO, tP, tQ, tR, tS, bv int32
	var tT, tU, tV, tW, tX, tY, tZ, jT, t0, t1, t2, t3, d1, t4, jU, t5 int32
	var t6, jV, t7, t8, t9, ua, ub, uc, jW, ud, ue, uf, ug, uh, jX, ui int32
	var jY, d2, uj, uk, jZ, d3, j0, j1, ul, um, un, uo, up, uq, ur, us int32
	var bw, ut, uu, uv, uw, ux, uy, uz, j2, uA, uB, uC, uD, fM, uE, j3 int32
	var uF, uG, uH, uI, uJ, uK, uL, uM, j4, uN, uO, uP, uQ, uR, uS, uT int32
	var d4, b9, uU, j5, j6, j7, d5, d6, fN, fO, fP, fQ, d7, fR, d8, d9 int32
	var ea, fS, fT, fU, fV, uV, j8, fW, fX, j9, ka, kb, kc, fY, kd, fZ int32
	var f0, f1, ke, kf, kg, kh, uW, uX, uY, f2, ki, eb, ec, kj, uZ, u0 int32
	var kk, ed, ee, u1, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, u2, u3, u4, u5, u6, u7, Y, u8, u9, va int32
	var vb, vc, kl, km, kn, ko, kp, kq int64
	_, _ = uF, uX
	Z = 0
	kr = m.G1
	if kr == 2 {
		goto O
	}
	aa = l0
	g = l1
	f3 = Z
	f4 = Z
	f5 = Z
	f6 = Z
	f7 = Z
	f8 = Z
	f9 = Z
	ca = Z
	ab = Z
	ac = Z
	ga = Z
	ad = Z
P:
	kK = m.G1
	if kK == 2 {
		goto Q
	}
	h = Z
R:
	kR = m.G1
	if kR == 0 {
		goto S
	}
	by = f4
	c = f8
	d = f9
	e = ga
T:
	k0 = m.G1
	if k0 == 0 {
		goto U
	}
	ch = f3
	ci = by
	cj = f5
	el = f6
	em = f7
V:
	k3 = m.G1
	if k3 == 0 {
		goto W
	}
	er = aa
	aI = ch
	ba = ci
	bb = cj
	ap = el
	bA = em
	es = ca
X:
	la = m.G1
	gD = 0
	if base.B2i32(la == gD)|base.B2i32(h == gD) != 0 {
		goto Y
	}
	f = es
Z:
	lV = m.G1
	if lV == 0 {
		goto aa
	}
	cw = er
ab:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 1) != 0 {
		goto ac
	}
	eJ = cw
ad:
	mK = m.G1
	if mK == 0 {
		goto ae
	}
	cG = eJ
	aW = ba
	bc = bb
	cH = bA
af:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
	aX = aI
ah:
	mP = m.G1
	if mP == 0 {
		goto ai
	}
	ha = cG
	hb = bc
aj:
	cI = ha
	eL = aX
	eM = aW
	D = hb
	aB = ap
	af = cH
	ag = ab
	ah = ac
	cJ = ad
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = m.G1
	if mR == 0 {
		goto ak
	}
	aY = eL
	aq = eM
al:
	mT = m.G1
	if mT == 0 {
		goto am
	}
	cK = cI
	y = cJ
an:
	mV = m.G1
	if mV == 0 {
		goto ao
	}
	cL = cK
ap:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(h == 3) != 0 {
		goto aq
	}
	ar = aY
ar:
	nz = m.G1
	if nz == 0 {
		goto as
	}
	cO = cL
at:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(h == 4) != 0 {
		goto au
	}
	aZ = aB
av:
	n9 = m.G1
	if n9 == 0 {
		goto aw
	}
	eX = cO
	bN = D
ax:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	hv = eX
az:
	of = m.G1
	if of == 0 {
		goto aA
	}
	eY = hv
	bO = ar
	z = bN
	cW = aZ
s:
	oh = m.G1
	if oh == 0 {
		goto aB
	}
	cX = eY
aC:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(h == 6) != 0 {
		goto aD
	}
	bP = cW
aE:
	om = m.G1
	if om == 0 {
		goto aF
	}
	hx = cX
	hy = ah
aG:
	hz = hx
	hA = bO
	eZ = aq
	aj = bP
	hB = af
	bd = ag
	ak = hy
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = m.G1
	if on == 0 {
		goto aI
	}
	ae = hz
	E = hA
	e3 = eZ
	A = hB
aJ:
	ou = m.G1
	if ou == 0 {
		goto aK
	}
	aw = e3
aL:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(h == 7) != 0 {
		goto aM
	}
	c1 = aj
aN:
	oB = m.G1
	if oB == 0 {
		goto aO
	}
	aJ = c1
	c2 = bd
aP:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 8) != 0 {
		goto aQ
	}
	c3 = c2
aR:
	oG = m.G1
	if oG == 0 {
		goto aS
	}
	bg = c3
aT:
	oI = m.G1
	if bg != 0 {
		goto aU
	}
	hQ = 1
aV:
	if hQ != 0 {
		goto aW
	}
	e6 = aw
	c4 = aJ
aX:
	oN = m.G1
	if oN == 0 {
		goto aY
	}
	bh = e6
	hT = c4
aZ:
	oP = m.G1
	if oP == 0 {
		goto a0
	}
	hW = ae
	hX = hT
	hY = bg
	hZ = ak
a1:
	bR = hW
	aK = bh
	bi = hX
	aL = hY
	aM = hZ
e:
	oS = m.G1
	if oS == 0 {
		goto a2
	}
	bj = bR
a3:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	bS = bi
a5:
	oX = m.G1
	if bS != 0 {
		goto a6
	}
	h0 = 1
a7:
	if h0 == 0 {
		hz = bj
		hA = E
		eZ = aK
		aj = bS
		hB = A
		bd = aL
		ak = aM
		goto aH
	}
	oY = m.G1
	if oY == 0 {
		fF = bj
		fG = E
		fH = aK
		aF = z
		fI = bS
		bq = A
		br = aL
		bs = aM
		a4 = y
		goto t
	}
	h1 = bj
	ax = E
	h2 = aK
	bT = z
	h3 = bS
	h4 = A
	bk = aL
	bl = aM
	bm = y
a8:
	oZ = m.G1
	if oZ == 0 {
		goto a9
	}
	c7 = h1
	bU = h2
	c8 = bT
	a1 = h3
	bV = h4
ba:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(h == 11) != 0 {
		goto bb
	}
	aN = c8
bc:
	o6 = m.G1
	if o6 == 0 {
		goto bd
	}
	h9 = c7
	ia = ax
	ib = bU
	J = aN
	ic = a1
	e8 = bV
	K = bk
	L = bl
	N = bm
be:
	o8 = m.G1
	if o8 == 0 {
		goto bf
	}
	da = h9
	db = ia
	B = ib
	C = ic
bg:
	o9 = m.G1
	if o9 == 0 {
		goto bh
	}
	bW = da
	ay = e8
bi:
	pb = m.G1
	if pb == 0 {
		goto bj
	}
	dc = bW
	fa = db
bk:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(h == 12) != 0 {
		goto bl
	}
	F = fa
bm:
	pP = m.G1
	if pP == 0 {
		goto bn
	}
	df = dc
bo:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(h == 13) != 0 {
		goto bp
	}
	fg = df
bq:
	pU = m.G1
	if pU != 0 {
		goto br
	}
	dg = base.B2i32(fg < 0)
bs:
	pV = m.G1
	if pV == 0 {
		goto bt
	}
	fh = dg
bu:
	pW = m.G1
	if pW|fh == 0 {
		goto bv
	}
	fi = fh
bw:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(h == 14) != 0 {
		goto bx
	}
	fj = fi
by:
	p0 = m.G1
	if p0 == 0 {
		goto bz
	}
	dh = fj
bA:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(h == 15) != 0 {
		goto bB
	}
	bZ = B
bC:
	qA = m.G1
	if qA == 0 {
		goto bD
	}
bE:
	iy = dh
	dp = bZ
bF:
	qB = m.G1
	if qB == 0 {
		goto bG
	}
	fo = iy
	b0 = J
bH:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(h == 16) != 0 {
		goto bI
	}
	iz = fo
bJ:
	qH = m.G1
	if qH == 0 {
		goto bK
	}
	iA = iz
	iB = dp
	fp = b0
bL:
	qJ = m.G1
	if qJ == 0 {
		goto bM
	}
	iD = iA
	iE = F
	iF = iB
bN:
	fq = iD
	iG = iE
	b1 = iF
	fr = fp
bO:
	qK = m.G1
	if qK == 0 {
		goto bP
	}
	iJ = fq
	iK = iG
bQ:
	fs = iJ
	dr = iK
	ft = b1
	fu = fr
u:
	qM = m.G1
	if qM == 0 {
		goto bR
	}
	iL = dr
bS:
	fv = fs
	as = iL
	fw = ft
	G = fu
	ds = ay
v:
	qO = m.G1
	if qO == 0 {
		goto bT
	}
	dt = fv
	am = fw
bU:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(h == 17) != 0 {
		goto bV
	}
	fx = dt
bW:
	qS = m.G1
	if qS == 0 {
		goto bX
	}
	fy = fx
	b2 = ds
bY:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(h == 18) != 0 {
		goto bZ
	}
	du = fy
b0:
	qX = m.G1
	if qX == 0 {
		goto b1
	}
	dv = du
	b3 = as
b2:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(h == 19) != 0 {
		goto b3
	}
	b4 = b2
b4:
	ry = m.G1
	if ry == 0 {
		goto b5
	}
	iY = dv
b6:
	a2 = iY
	aC = b3
	aD = am
	aE = G
	at = b4
c:
	rz = m.G1
	if rz == 0 {
		goto b7
	}
	fA = a2
	dx = aC
	dy = aD
	dz = aE
	fB = at
w:
	rB = m.G1
	if rB == 0 {
		goto b8
	}
	iZ = fA
	fC = dx
	dA = dy
	a3 = dz
	dB = fB
b9:
	rD = m.G1
	if rD == 0 {
		goto ca
	}
	b5 = iZ
	dC = fC
cb:
	rF = m.G1
	if b5 != 0 {
		goto cc
	}
	i1 = 1
cd:
	if i1 != 0 {
		goto ce
	}
	i8 = b5
cf:
	se = m.G1
	if se == 0 {
		goto cg
	}
	b6 = i8
	dE = dC
ch:
	sf = m.G1
	if b6 != 0 {
		goto ci
	}
	ja = 1
cj:
	if ja != 0 {
		goto ck
	}
	jh = b6
cl:
	sO = m.G1
	if sO == 0 {
		goto cm
	}
	jk = jh
	jl = dE
	jm = dA
cn:
	jn = jk
	dH = jl
	dI = jm
	jo = a3
	dJ = C
	dK = dB
	dL = K
	dM = L
	dN = N
co:
	sQ = m.G1
	if sQ == 0 {
		goto cp
	}
	fF = jn
	fG = dH
	fH = dI
	aF = jo
	fI = dJ
	bq = dK
	br = dL
	bs = dM
	a4 = dN
t:
	sR = m.G1
	if sR == 0 {
		goto cq
	}
	b7 = fF
	a5 = fG
	a6 = fH
	bt = fI
cr:
	sV = m.G1
	if sV|b7 == 0 {
		goto cs
	}
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(h == 22) != 0 {
		goto ct
	}
	dP = b7
cu:
	tu = m.G1
	if tu == 0 {
		goto cv
	}
	jx = dP
	jy = a5
cw:
	dQ = jx
	aG = jy
l:
	tx = m.G1
	if tx == 0 {
		goto cx
	}
	dR = dQ
	dS = aG
	dT = a6
	fK = aF
	dU = bt
	dV = bq
	dW = br
	dX = bs
	dY = a4
x:
	tB = m.G1
	if tB == 0 {
		goto cy
	}
	a7 = dR
	aO = dS
	aP = dT
	aQ = fK
	aR = dU
	a8 = dV
	aS = dW
	aT = dX
	aU = dY
d:
	tD = m.G1
	if tD == 0 {
		goto cz
	}
	fL = a7
	jz = aO
	jA = aP
	jB = aQ
	jC = aR
	jD = a8
	jE = f
	jF = aS
	jG = aT
	jH = aU
cA:
	tF = m.G1
	if tF == 0 {
		goto cB
	}
	jJ = fL
	jK = jE
cC:
	O = jJ
	P = g
	an = jz
	au = jA
	av = jB
	ao = jC
	Q = jD
	R = h
	H = c
	S = d
	T = jK
	U = jF
	V = jG
	W = e
	X = jH
b:
	tH = m.G1
	if tH == 0 {
		goto cD
	}
	jM = au
	jN = av
cE:
	jO = an
	aH = jM
	jP = jN
	jQ = ao
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = m.G1
	if tI == 0 {
		goto cG
	}
	d0 = jO
	b8 = jP
	aV = jQ
cH:
	tK = m.G1
	if b8 != 0 {
		goto cI
	}
	jS = 1
cJ:
	if jS != 0 {
		goto cK
	}
	d2 = b8
cL:
	uj = m.G1
	uk = m.G1
	if uk != 0 {
		goto cM
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	d3 = jZ
	j0 = base.B2i32(jZ == 0)
cN:
	if j0 != 0 {
		goto cO
	}
	j1 = 1
cP:
	if j1 != 0 {
		goto cQ
	}
cR:
	uT = m.G1
	if uT == 0 {
		goto cS
	}
	j5 = d3
	j6 = aH
	j7 = d2
cT:
	d5 = O
	d6 = P
	fN = j5
	fO = j6
	fP = j7
	fQ = aV
	d7 = Q
	fR = R
	d8 = H
	d9 = S
	ea = T
	fS = U
	fT = V
	fU = W
	fV = X
y:
	uV = m.G1
	j8 = 0
	if base.B2i32(uV == j8)&base.B2i32(ea < j8) != 0 {
		f2 = d5
		ki = d6
		eb = d7
		ec = d8
		kj = d9
		goto cU
	}
	fW = d5
	fX = d6
	j9 = fN
	ka = fO
	kb = fP
	kc = fQ
	fY = d7
	kd = fR
	fZ = d8
	f0 = d9
	f1 = ea
	ke = fS
	kf = fT
	kg = fU
	kh = fV
cV:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(kd == 25) != 0 {
		goto cW
	}
cX:
	f2 = fW
	ki = fX
	eb = fY
	ec = fZ
	kj = f0
cU:
	uZ = m.G1
	if uZ == 0 {
		goto cY
	}
	kk = eb
cZ:
	ed = kk
	ee = ec
m:
	u1 = m.G1
	if u1 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 56
	kv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(I)))
	kx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(I)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(I)+20))
	kB = *(*int32)(unsafe.Add(a, uint32(I)+24))
	kC = *(*int32)(unsafe.Add(a, uint32(I)+28))
	kD = *(*int32)(unsafe.Add(a, uint32(I)+32))
	kE = *(*int32)(unsafe.Add(a, uint32(I)+36))
	kF = *(*int32)(unsafe.Add(a, uint32(I)+40))
	kG = *(*int32)(unsafe.Add(a, uint32(I)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(I)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(I)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = kw
	g = kJ
	f3 = kx
	f4 = ky
	f5 = kz
	f6 = kA
	f7 = kB
	f8 = kC
	f9 = kD
	ca = kE
	ab = kF
	ac = kG
	ga = kH
	ad = kI
	goto P
a:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = x
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = w
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 56
	m.StepsLeft = b
	return 0
Q:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	h = kQ
	goto R
S:
	kS = m.G0
	gb = kS - 304
	m.G0 = gb
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if aa&3 == 0 {
		a9 = aa
		goto f
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if kU == 0 {
		goto c1
	}
	cb = aa + 1
	if cb&3 == 0 {
		a9 = cb
		goto f
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if kV == 0 {
		bx = cb
		goto g
	}
	cc = aa + 2
	if cc&3 == 0 {
		a9 = cc
		goto f
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if kW == 0 {
		bx = cc
		goto g
	}
	gc = 3
	cd = aa + gc
	if cd&gc == 0 {
		a9 = cd
		goto f
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if kX == 0 {
		bx = cd
		goto g
	}
	ef = aa + 4
	if ef&3 != 0 {
		bx = ef
		goto g
	}
	a9 = ef
f:
	gd = a9 - 5
	ge = a9 - 4
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = 4
	gg = gd + gf
	eg = ge + gf
	gh = *(*int32)(unsafe.Add(a, uint32(eg)))
	gi = -2139062144
	if (16843008-gh|gh)&gi == gi {
		gd = gg
		ge = eg
		goto c2
	}
	gj = gg
	eh = eg
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 1
	gl = gj + gk
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if kY != 0 {
		gj = gl
		eh = eh + gk
		goto c3
	}
	bx = gl
g:
	gm = bx - aa
c4:
	m.StepsLeft = b - 1
	kZ = Fn9840(m, aa)
	a = m.M
	b = m.StepsLeft
	ei = kZ + 1
	m.StepsLeft = b - 1
	ej = Fn9848(m, ei)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto z
	}
	if ei == 0 {
		goto z
	}
	base.MemoryCopy(m, ej, aa, ei)
z:
	by = gm
	c = gb
	d = ej
	e = kT
	goto T
c1:
	gm = 0
	goto c4
U:
	if d == 0 {
		goto c5
	}
	gn = d + by
	if uint32(gn) <= uint32(d) {
		bz = d
		goto A
	}
	ce = d
	gp = by
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if k1 != 47 {
		bz = ce
		goto A
	}
	gq = 1
	gr = gp - gq
	if gr != 0 {
		ce = ce + gq
		gp = gr
		goto c6
	}
	bz = gn
A:
	cf = by
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = cf + d
	if uint32(cg) <= uint32(bz) {
		goto c8
	}
	gs = cf - 1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+gs))))
	if k2 == 47 {
		cf = gs
		goto c7
	}
c8:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ek
	ch = bz
	ci = base.B2i32(bz == cg)
	cj = cf
	el = cg
	em = ek
	goto V
c5:
	ed = -1
	ee = c
	goto m
W:
	if ci != 0 {
		fL = aa
		jz = ch
		jA = ci
		jB = cj
		jC = el
		jD = em
		jE = ca
		jF = ab
		jG = ac
		jH = ad
		goto cA
	}
	az = cj
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = d + az
	if uint32(ch) < uint32(aA) {
		goto da
	}
	gt = az
db:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if k5 != 46 {
		eo = gt
		ep = ca
		goto B
	}
	ck = 0
	cl = -1
	gu = 28
	cm = aA + 1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	k6 = base.B2i32(gv == ck)
	if gv == ck {
		O = gu
		P = g
		an = cm
		au = az
		av = k6
		ao = aA
		Q = ck
		R = h
		H = c
		S = d
		T = cl
		U = ab
		V = ac
		W = e
		X = ad
		goto b
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	k7 = base.B2i32(gw != 46)
	if gw != 46 {
		eo = k7
		ep = cl
		goto B
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	gy = base.B2i32(gx == 0)
	if gx == 0 {
		O = gu
		P = g
		an = cm
		au = az
		av = gy
		ao = aA
		Q = ck
		R = h
		H = c
		S = d
		T = cl
		U = ab
		V = ac
		W = e
		X = ad
		goto b
	}
	eo = gy
	ep = cl
B:
	gz = base.B2i32(uint32(aA) <= uint32(d))
	if gz == 0 {
		goto dc
	}
	gB = gz
	gC = 16958561
dd:
	er = gB
	aI = gC
	ba = az
	bb = eo
	ap = aA
	bA = 0
	es = ep
	goto X
da:
	en = az - 1
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+en))))
	if k4 != 47 {
		az = en
		goto c9
	}
	gt = en
	goto db
dc:
	eq = 1
	k8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA-eq))) = uint8(k8)
	k9 = base.B2i32(az == eq)
	if az == eq {
		goto de
	}
	gA = d
df:
	gB = k9
	gC = gA
	goto dd
de:
	gA = 16952996
	goto df
Y:
	cn = 0
	lb = m.G1
	if lb == 2 {
		goto dg
	}
	bC = aI
	et = 134225920
	gE = cn
	gF = cn
	co = cn
dh:
	ll = m.G1
	if ll == 2 {
		goto di
	}
	cp = cn
dj:
	ls = m.G1
	if ls == 0 {
		goto dk
	}
	bD = gE
	cq = gF
dl:
	lu = m.G1
	if lu == 0 {
		goto dm
	}
	bE = cq
dn:
	lv = m.G1
	gH = 0
	if base.B2i32(lv == gH)|base.B2i32(cp == gH) != 0 {
		goto do
	}
	eu = bC
dp:
	ly = m.G1
	if ly == 0 {
		cu = eu
		gM = bE
		gN = co
		goto dq
	}
	cr = eu
	gJ = bE
dr:
	lz = m.G1
	if lz == 0 {
		goto ds
	}
	cs = gJ
	ct = co
dt:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(cp == 1) != 0 {
		goto du
	}
	gL = cr
dv:
	cu = gL
	gM = cs
	gN = ct
dq:
	lE = m.G1
	if lE == 0 {
		goto dw
	}
	ev = gM
	ew = gN
dx:
	lF = m.G1
	if lF == 0 {
		goto dy
	}
	cv = ev
dz:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(cp == 2) != 0 {
		goto dA
	}
	gP = cv
dB:
	gQ = gP
dC:
	lK = m.G1
	if lK == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lU = m.G1
	if lU == 1 {
		i = er
		j = g
		k = aI
		l = ba
		n = bb
		o = ap
		p = bA
		q = c
		r = d
		s = es
		t = ab
		u = ac
		v = e
		w = ad
		x = 0
		goto a
	}
	f = gR
	goto Z
dg:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 20
	lf = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(bB)))
	lh = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	li = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = lg
	et = lk
	gE = lh
	gF = li
	co = lj
	goto dh
n:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = eA
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = ez
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 20
	gR = 0
	goto C
di:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	cp = lr
	goto dj
dk:
	lt = m.G0
	gG = lt - 16
	m.G0 = gG
	bD = gG
	cq = 0
	goto dl
dm:
	if cq != 0 {
		cr = bC
		gJ = cq
		goto dr
	}
	bE = bD + 12
	goto dn
do:
	gI = 1
	m.StepsLeft = b - 1
	lw = Fn9729(m, bC, bE, 18890516, 18890520, gI)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == gI {
		ex = bC
		ey = bE
		ez = co
		eA = 0
		goto n
	}
	eu = lw
	goto dp
ds:
	lA = *(*int32)(unsafe.Add(a, _consts[70]))
	cs = bD + 12
	ct = lA
	goto dt
du:
	m.StepsLeft = b - 1
	lC = Fn9748(m, cr, cs, 18890516, ct)
	a = m.M
	b = m.StepsLeft
	gK = 1
	lD = m.G1
	if lD == gK {
		ex = cr
		ey = cs
		ez = ct
		eA = gK
		goto n
	}
	gL = lC
	goto dv
dw:
	gO = -1
	ev = gO
	ew = base.B2i32(cu != gO)
	goto dx
dy:
	if ew != 0 {
		lG = *(*int32)(unsafe.Add(a, _consts[71]))
		cv = lG
		goto dz
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 44
	gQ = ev
	goto dC
dA:
	m.StepsLeft = b - 1
	lI = Fn9719(m, cu, cv, et)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		ex = cu
		ey = cv
		ez = ew
		eA = 2
		goto n
	}
	gP = lI
	goto dB
dD:
	m.G0 = bD + 16
	gR = gQ
	goto C
aa:
	if !(f < 0) {
		cw = c + 8
		goto ab
	}
	lW = *(*int32)(unsafe.Add(a, _consts[72]))
	O = lW
	P = g
	an = aI
	au = ba
	av = bb
	ao = ap
	Q = bA
	R = h
	H = c
	S = d
	T = f
	U = ab
	V = ac
	W = e
	X = ad
	goto b
ac:
	cx = 0
	lY = m.G1
	if lY == 2 {
		goto dE
	}
	bH = 16952996
	eB = cw
	gS = cx
	gT = cx
	cy = cx
dF:
	ma = m.G1
	if ma == 2 {
		goto dG
	}
	cz = cx
dH:
	mh = m.G1
	if mh == 0 {
		goto dI
	}
	cA = gS
	bI = gT
dJ:
	mj = m.G1
	if mj == 0 {
		goto dK
	}
	bJ = cA
dL:
	mk = m.G1
	gV = 0
	if base.B2i32(mk == gV)|base.B2i32(cz == gV) != 0 {
		goto dM
	}
	eC = bH
dN:
	mn = m.G1
	if mn == 0 {
		cE = eC
		g0 = bJ
		g1 = cy
		goto dO
	}
	cB = eC
	gX = bJ
dP:
	mo = m.G1
	if mo == 0 {
		goto dQ
	}
	cC = gX
	cD = cy
dR:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(cz == 1) != 0 {
		goto dS
	}
	gZ = cB
dT:
	cE = gZ
	g0 = cC
	g1 = cD
dO:
	mt = m.G1
	if mt == 0 {
		goto dU
	}
	eD = g0
	eE = g1
dV:
	mu = m.G1
	if mu == 0 {
		goto dW
	}
	cF = eD
dX:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(cz == 2) != 0 {
		goto dY
	}
	g3 = cF
dZ:
	g4 = g3
d0:
	mz = m.G1
	if mz == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	g6 = 1
	mJ = m.G1
	if mJ == g6 {
		i = cw
		j = g
		k = aI
		l = ba
		n = bb
		o = ap
		p = bA
		q = c
		r = d
		s = f
		t = ab
		u = ac
		v = e
		w = ad
		x = g6
		goto a
	}
	eJ = g5
	goto ad
dE:
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 - 20
	l4 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = l5
	eB = l9
	gS = l6
	gT = l7
	cy = l8
	goto dF
o:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = eI
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = eF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = eH
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 20
	g5 = 0
	goto D
dG:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cz = mg
	goto dH
dI:
	mi = m.G0
	gU = mi - 16
	m.G0 = gU
	cA = 0
	bI = gU
	goto dJ
dK:
	if cA != 0 {
		cB = bH
		gX = cA
		goto dP
	}
	bJ = bI + 12
	goto dL
dM:
	gW = 1
	m.StepsLeft = b - 1
	ml = Fn9729(m, bH, bJ, 18890516, 18890520, gW)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == gW {
		eF = bH
		eG = bJ
		eH = cy
		eI = 0
		goto o
	}
	eC = ml
	goto dN
dQ:
	mp = *(*int32)(unsafe.Add(a, _consts[70]))
	cC = bI + 12
	cD = mp
	goto dR
dS:
	m.StepsLeft = b - 1
	mr = Fn9748(m, cB, cC, 18890516, cD)
	a = m.M
	b = m.StepsLeft
	gY = 1
	ms = m.G1
	if ms == gY {
		eF = cB
		eG = cC
		eH = cD
		eI = gY
		goto o
	}
	gZ = mr
	goto dT
dU:
	g2 = -1
	eD = g2
	eE = base.B2i32(cE != g2)
	goto dV
dW:
	if eE != 0 {
		mv = *(*int32)(unsafe.Add(a, _consts[71]))
		cF = mv
		goto dX
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 44
	g4 = eD
	goto d0
dY:
	m.StepsLeft = b - 1
	mx = Fn9721(m, cE, cF, eB, 0)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		eF = cE
		eG = cF
		eH = eE
		eI = 2
		goto o
	}
	g3 = mx
	goto dZ
d1:
	m.G0 = bI + 16
	g5 = g4
	goto D
ae:
	if !(eJ < 0) {
		cG = e & 1
		aW = c + 156
		bc = c + 8
		cH = 0
		goto af
	}
	mL = *(*int32)(unsafe.Add(a, _consts[72]))
	O = mL
	P = g
	an = aI
	au = ba
	av = bb
	ao = ap
	Q = 0
	R = h
	H = c
	S = d
	T = f
	U = ab
	V = ac
	W = e
	X = ad
	goto b
ag:
	m.StepsLeft = b - 1
	mN = Fn4447(m, f, ap, bc, aW, cG)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		i = cG
		j = g
		k = aI
		l = aW
		n = bc
		o = ap
		p = cH
		q = c
		r = d
		s = f
		t = ab
		u = ac
		v = e
		w = ad
		x = 2
		goto a
	}
	aX = mN
	goto ah
ai:
	g7 = 0
	g8 = base.B2i32(aX < g7)
	if g8 == g7 {
		goto d2
	}
	g9 = -1
	if aX != g9 {
		goto d3
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[72]))
	O = mQ
	P = g
	an = aX
	au = aW
	av = bc
	ao = ap
	Q = g9
	R = h
	H = c
	S = d
	T = f
	U = ab
	V = ac
	W = e
	X = ad
	goto b
d4:
	ha = g8
	hb = eK
	goto aj
d2:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if eK != 0 {
		goto d4
	}
	fW = 0
	fX = g
	j9 = aX
	ka = aW
	kb = eK
	kc = ap
	fY = cH
	kd = h
	fZ = c
	f0 = d
	f1 = f
	ke = ab
	kf = ac
	kg = e
	kh = ad
	goto cV
d3:
	O = 0
	P = g
	an = aX
	au = aW
	av = bc
	ao = ap
	Q = -2
	R = h
	H = c
	S = d
	T = f
	U = ab
	V = ac
	W = e
	X = ad
	goto b
ak:
	hc = D + 4
	mS = *(*int32)(unsafe.Add(a, uint32(hc)))
	aY = mS
	aq = hc
	goto al
am:
	if aY != 0 {
		h1 = cI
		ax = aY
		h2 = aq
		bT = D
		h3 = aB
		h4 = af
		bk = ag
		bl = ah
		bm = cJ
		goto a8
	}
	eN = D + 32
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if hd != 0 {
		h9 = hd
		ia = aY
		ib = aq
		J = D
		ic = aB
		e8 = af
		K = ag
		L = ah
		N = eN
		goto be
	}
	mU = *(*int32)(unsafe.Add(a, uint32(D)))
	cK = mU
	y = eN
	goto an
ao:
	if cK != 0 {
		eY = cK
		bO = aY
		z = D
		cW = aB
		goto s
	}
	mW = *(*int32)(unsafe.Add(a, uint32(D+8)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	cL = mX
	goto ap
aq:
	mZ = m.G1
	if mZ == 2 {
		goto d5
	}
	bL = cL
	bM = 16958561
	cM = 67117056
d6:
	m7 = m.G1
	if m7 == 2 {
		goto d7
	}
	eP = 0
d8:
	ne = m.G1
	nf = m.G1
	if nf != 0 {
		goto d9
	}
	he = base.B2i32(bL == -2)
ea:
	if ne|he == 0 {
		goto eb
	}
ec:
	nh = m.G1
	hf = 0
	if base.B2i32(nh == hf)|base.B2i32(eP == hf) != 0 {
		goto ed
	}
	eQ = bL
ee:
	nk = m.G1
	if nk == 0 {
		goto ef
	}
	cN = eQ
eg:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(eP == 1) != 0 {
		goto eh
	}
	hi = cN
ei:
	no = m.G1
	if no == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ny = m.G1
	if ny == 1 {
		i = cL
		j = g
		k = aY
		l = aq
		n = D
		o = aB
		p = af
		q = c
		r = d
		s = f
		t = ag
		u = ah
		v = e
		w = y
		x = 3
		goto a
	}
	ar = eS
	goto ar
d5:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 12
	m3 = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	m5 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bL = m4
	bM = m5
	cM = m6
	goto d6
E:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = hk
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 4
	nu = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = hj
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = cM
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 12
	eS = 0
	goto p
d7:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	eP = nd
	goto d8
d9:
	he = 0
	goto ea
eb:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if ng != 47 {
		cN = bL
		goto eg
	}
	goto ec
ed:
	hg = 0
	m.StepsLeft = b - 1
	ni = Fn9734(m, bM, cM, hg)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		hj = bL
		hk = hg
		goto E
	}
	eQ = ni
	goto ee
ef:
	eS = eQ
	goto p
eh:
	m.StepsLeft = b - 1
	nm = Fn9719(m, cN, bM, cM)
	a = m.M
	b = m.StepsLeft
	hh = 1
	nn = m.G1
	if nn == hh {
		hj = cN
		hk = hh
		goto E
	}
	hi = nm
	goto ei
ej:
	eS = hi
	goto p
as:
	hl = base.B2i32(ar < 0)
	if ar < 0 {
		a7 = hl
		aO = ar
		aP = aq
		aQ = D
		aR = aB
		a8 = af
		aS = ag
		aT = ah
		aU = y
		goto d
	}
	cO = hl
	goto at
au:
	cP = 0
	nB = m.G1
	if nB == 2 {
		goto ek
	}
	cR = ar
	hm = cP
	hn = cP
	ho = cP
el:
	nK = m.G1
	if nK == 2 {
		goto em
	}
	hp = cP
en:
	nR = m.G1
	if nR == 0 {
		goto eo
	}
	eT = hm
	ai = hn
	eU = ho
ep:
	nS = m.G1
	if nS == 0 {
		goto eq
	}
	cS = eT
	eW = eU
er:
	nT = m.G1
	hs = 0
	if base.B2i32(nT == hs)|base.B2i32(hp == hs) != 0 {
		goto es
	}
	cT = cS
et:
	nW = m.G1
	if nW == 0 {
		goto eu
	}
	ht = cT
ev:
	hu = ht
ew:
	nY = m.G1
	if nY == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n8 = m.G1
	if n8 == 1 {
		i = cO
		j = g
		k = ar
		l = aq
		n = D
		o = aB
		p = af
		q = c
		r = d
		s = f
		t = ag
		u = ah
		v = e
		w = y
		x = 4
		goto a
	}
	aZ = cV
	goto av
ek:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 16
	nF = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	nH = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = nG
	hm = nI
	hn = nH
	ho = nJ
	goto el
ey:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = eW
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 16
	cV = 0
	goto h
em:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 4
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	hp = nQ
	goto en
eo:
	m.StepsLeft = b - 1
	hq = Fn9848(m, 40)
	a = m.M
	b = m.StepsLeft
	hr = 0
	eT = hr
	ai = hq
	eU = base.B2i32(hq == hr)
	goto ep
eq:
	if eU != 0 {
		hu = eT
		goto ew
	}
	m.StepsLeft = b - 1
	eV = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = eV
	if eV != 0 {
		cS = eV
		eW = ai + 28
		goto er
	}
	m.StepsLeft = b - 1
	Fn9849(m, ai)
	a = m.M
	b = m.StepsLeft
	cV = 0
	goto h
es:
	m.StepsLeft = b - 1
	nU = Fn9714(m, cR, cS, 4096, 0, eW)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		goto ey
	}
	cT = nU
	goto et
eu:
	if cT == 0 {
		*(*int64)(unsafe.Add(a, uint32(ai)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(ai)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(ai))) = cR
		ht = ai
		goto ev
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	m.StepsLeft = b - 1
	Fn9849(m, nX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = cT
	cV = 0
	goto h
ex:
	cV = hu
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		eY = cO
		bO = ar
		z = D
		cW = aZ
		goto s
	}
	oa = 18890484
	ob = *(*int32)(unsafe.Add(a, _consts[72]))
	eX = oa
	bN = ob
	goto ax
ay:
	m.StepsLeft = b - 1
	od = Fn9709(m, ar)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		i = eX
		j = g
		k = ar
		l = aq
		n = bN
		o = aZ
		p = af
		q = c
		r = d
		s = f
		t = ag
		u = ah
		v = e
		w = y
		x = 5
		goto a
	}
	hv = od
	goto az
aA:
	og = 18890484
	*(*int32)(unsafe.Add(a, _consts[72])) = bN
	a7 = og
	aO = ar
	aP = aq
	aQ = bN
	aR = aZ
	a8 = af
	aS = ag
	aT = ah
	aU = y
	goto d
aB:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = oi
	goto aC
aD:
	m.StepsLeft = b - 1
	ok = Fn9685(m, cX)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		i = cX
		j = g
		k = bO
		l = aq
		n = z
		o = cW
		p = af
		q = c
		r = d
		s = f
		t = ag
		u = ah
		v = e
		w = y
		x = 6
		goto a
	}
	bP = ok
	goto aE
aF:
	hw = base.B2i32(bP == 0)
	if bP == 0 {
		fF = hw
		fG = bO
		fH = aq
		aF = z
		fI = bP
		bq = af
		br = ag
		bs = ah
		a4 = y
		goto t
	}
	hx = hw
	hy = 0
	goto aG
aI:
	be = aj + 9
	if be&3 == 0 {
		bf = be
		goto i
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if oo == 0 {
		goto ez
	}
	cY = aj + 10
	if cY&3 == 0 {
		bf = cY
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if op == 0 {
		bQ = cY
		goto j
	}
	cZ = aj + 11
	if cZ&3 == 0 {
		bf = cZ
		goto i
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if oq == 0 {
		bQ = cZ
		goto j
	}
	c0 = aj + 12
	if c0&3 == 0 {
		bf = c0
		goto i
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if or == 0 {
		bQ = c0
		goto j
	}
	e0 = aj + 13
	if e0&3 != 0 {
		bQ = e0
		goto j
	}
	bf = e0
i:
	hC = bf - 5
	hD = bf - 4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = 4
	hF = hC + hE
	e1 = hD + hE
	hG = *(*int32)(unsafe.Add(a, uint32(e1)))
	hH = -2139062144
	if (16843008-hG|hG)&hH == hH {
		hC = hF
		hD = e1
		goto eA
	}
	hI = hF
	e2 = e1
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = 1
	hK = hI + hJ
	os = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if os != 0 {
		hI = hK
		e2 = e2 + hJ
		goto eB
	}
	bQ = hK
j:
	hL = bQ - be
eC:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ae = hL
	E = be
	e3 = base.B2i32(ot != 46)
	A = eZ
	goto aJ
ez:
	hL = 0
	goto eC
aK:
	if e3 != 0 {
		goto F
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(aj+10))))
	if hM == 0 {
		goto eD
	}
	if hM != 46 {
		goto F
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aj+11))))
	if ov == 0 {
		bR = ae
		aK = A
		bi = aj
		aL = bd
		aM = ak
		goto e
	}
F:
	hN = *(*int32)(unsafe.Add(a, uint32(z)))
	if hN != 0 {
		goto eE
	}
	ow = *(*int32)(unsafe.Add(a, uint32(z+8)))
	hO = ow
eF:
	ox = *(*int32)(unsafe.Add(a, uint32(hO)))
	aw = ox
	goto aL
eD:
	bR = ae
	aK = A
	bi = aj
	aL = bd
	aM = ak
	goto e
eE:
	hO = hN
	goto eF
aM:
	m.StepsLeft = b - 1
	oz = Fn9706(m, aw, E, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		i = ae
		j = g
		k = E
		l = aw
		n = z
		o = aj
		p = A
		q = c
		r = d
		s = f
		t = bd
		u = ak
		v = e
		w = y
		x = 7
		goto a
	}
	c1 = oz
	goto aN
aO:
	if c1 != 0 {
		oC = *(*int32)(unsafe.Add(a, _consts[72]))
		aJ = oC
		c2 = c + 160
		goto aP
	}
	bR = ae
	aK = A
	bi = c1
	aL = bd
	aM = ak
	goto e
aQ:
	hP = 1
	m.StepsLeft = b - 1
	oE = Fn9727(m, aw, E, c2, hP)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == hP {
		i = ae
		j = g
		k = E
		l = aw
		n = z
		o = aJ
		p = A
		q = c
		r = d
		s = f
		t = c2
		u = ak
		v = e
		w = y
		x = 8
		goto a
	}
	c3 = oE
	goto aR
aS:
	if c3 < 0 {
		a7 = ae
		aO = E
		aP = aw
		aQ = z
		aR = aJ
		a8 = A
		aS = c3
		aT = ak
		aU = y
		goto d
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bg = base.B2i32(oH&61440 != 16384)
	goto aT
aU:
	hQ = oI
	goto aV
aW:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(h == 9) != 0 {
		goto eG
	}
	e4 = aw
eH:
	oM = m.G1
	if oM != 0 {
		goto eI
	}
	if e4 == 0 {
		goto eJ
	}
	m.StepsLeft = b - 1
	e5 = Fn9848(m, ae+5)
	a = m.M
	b = m.StepsLeft
	if e5 != 0 {
		bh = e5
		hT = aJ
		goto aZ
	}
	hR = e5
	hS = 48
eK:
	e6 = hR
	c4 = hS
	goto aX
eG:
	m.StepsLeft = b - 1
	oK = Fn9706(m, aw, E, 4)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		i = ae
		j = g
		k = E
		l = aw
		n = z
		o = aJ
		p = A
		q = c
		r = d
		s = f
		t = bg
		u = ak
		v = e
		w = y
		x = 9
		goto a
	}
	e4 = oK
	goto eH
eI:
	hR = e4
	hS = aJ
	goto eK
eJ:
	bR = ae
	aK = A
	bi = aJ
	aL = bg
	aM = ak
	goto e
aY:
	oO = 18890484
	*(*int32)(unsafe.Add(a, _consts[72])) = c4
	a7 = oO
	aO = E
	aP = e6
	aQ = z
	aR = c4
	a8 = A
	aS = bg
	aT = ak
	aU = y
	goto d
a0:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = e7
	a0 = ae + 1
	oQ = base.B2i32(a0 == e7)
	if a0 == e7 {
		c5 = oQ
		goto G
	}
	oR = base.B2i32(a0 == 0)
	if a0 == 0 {
		c5 = oR
		goto G
	}
	hU = bh + 4
	base.MemoryCopy(m, hU, E, a0)
	c5 = hU
G:
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	c6 = ae + ak + 33
	hV = base.B2i32(8388607 < uint32(c6))
	if 8388607 < uint32(c6) {
		dR = hV
		dS = E
		dT = bh
		fK = z
		dU = a0
		dV = A
		dW = c5
		dX = c6
		dY = y
		goto x
	}
	hW = hV
	hX = a0
	hY = c5
	hZ = c6
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	oT = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = oT
	goto a3
a4:
	m.StepsLeft = b - 1
	oV = Fn9685(m, bj)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		i = bj
		j = g
		k = E
		l = aK
		n = z
		o = bi
		p = A
		q = c
		r = d
		s = f
		t = aL
		u = aM
		v = e
		w = y
		x = 10
		goto a
	}
	bS = oV
	goto a5
a6:
	h0 = oX
	goto a7
a9:
	o0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(bT+4))) = o0
	h5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h5 != 0 {
		goto eL
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	h6 = o1
eM:
	o2 = *(*int32)(unsafe.Add(a, uint32(h6)))
	c7 = e & 1
	bU = c + 156
	c8 = ax + 4
	a1 = o2
	bV = c + 8
	goto ba
eL:
	h6 = h5
	goto eM
bb:
	m.StepsLeft = b - 1
	o4 = Fn4447(m, a1, c8, bV, bU, c7)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		i = c7
		j = g
		k = ax
		l = bU
		n = c8
		o = a1
		p = bV
		q = c
		r = d
		s = f
		t = bk
		u = bl
		v = e
		w = bm
		x = 11
		goto a
	}
	aN = o4
	goto bc
bd:
	if aN == -1 {
		o7 = 18890484
		h8 = *(*int32)(unsafe.Add(a, _consts[72]))
		m.StepsLeft = b - 1
		Fn9849(m, ax)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[72])) = h8
		a7 = o7
		aO = ax
		aP = bU
		aQ = h8
		aR = a1
		a8 = bV
		aS = bk
		aT = bl
		aU = bm
		goto d
	}
	m.StepsLeft = b - 1
	Fn9849(m, ax)
	a = m.M
	b = m.StepsLeft
	c9 = 0
	h7 = base.B2i32(c9 <= aN)
	if c9 <= aN {
		jn = c9
		dH = ax
		dI = h7
		jo = aN
		dJ = a1
		dK = 1
		dL = bk
		dM = bl
		dN = bm
		goto co
	}
	O = c9
	P = g
	an = ax
	au = h7
	av = aN
	ao = a1
	Q = aN
	R = h
	H = c
	S = d
	T = f
	U = bk
	V = bl
	W = e
	X = bm
	goto b
bf:
	id = J + 12
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	da = base.B2i32(ie == 0)
	db = f
	B = ie
	C = id
	goto bg
bh:
	if da != 0 {
		fv = da
		as = db
		fw = B
		G = J
		ds = e8
		goto v
	}
	ig = B + 8
	pa = *(*int32)(unsafe.Add(a, uint32(ig)))
	bW = pa
	ay = ig
	goto bi
bj:
	if bW != 0 {
		fq = bW
		iG = db
		b1 = B
		fr = J
		goto bO
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e9 != 0 {
		fs = bW
		dr = e9
		ft = B
		fu = J
		goto u
	}
	pc = *(*int32)(unsafe.Add(a, uint32(J+8)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	dc = pd
	fa = e9
	goto bk
bl:
	pf = m.G1
	if pf == 2 {
		goto eN
	}
	bX = dc
	bY = 16957739
	dd = 83894272
eO:
	pn = m.G1
	if pn == 2 {
		goto eP
	}
	fc = 0
eQ:
	pu = m.G1
	pv = m.G1
	if pv != 0 {
		goto eR
	}
	ih = base.B2i32(bX == -2)
eS:
	if pu|ih == 0 {
		goto eT
	}
eU:
	px = m.G1
	ii = 0
	if base.B2i32(px == ii)|base.B2i32(fc == ii) != 0 {
		goto eV
	}
	fd = bX
eW:
	pA = m.G1
	if pA == 0 {
		goto eX
	}
	de = fd
eY:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(fc == 1) != 0 {
		goto eZ
	}
	il = de
e0:
	pE = m.G1
	if pE == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pO = m.G1
	if pO == 1 {
		i = dc
		j = g
		k = fa
		l = B
		n = J
		o = C
		p = ay
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 12
		goto a
	}
	F = ff
	goto bm
eN:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 12
	pj = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(fb)))
	pl = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	bX = pk
	bY = pl
	dd = pm
	goto eO
H:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = in
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = im
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = dd
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 12
	ff = 0
	goto q
eP:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	fc = pt
	goto eQ
eR:
	ih = 0
	goto eS
eT:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if pw != 47 {
		de = bX
		goto eY
	}
	goto eU
eV:
	ij = 0
	m.StepsLeft = b - 1
	py = Fn9734(m, bY, dd, ij)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		im = bX
		in = ij
		goto H
	}
	fd = py
	goto eW
eX:
	ff = fd
	goto q
eZ:
	m.StepsLeft = b - 1
	pC = Fn9719(m, de, bY, dd)
	a = m.M
	b = m.StepsLeft
	ik = 1
	pD = m.G1
	if pD == ik {
		im = de
		in = ik
		goto H
	}
	il = pC
	goto e0
e1:
	ff = il
	goto q
bn:
	pQ = base.B2i32(F < 0)
	if F < 0 {
		fA = pQ
		dx = F
		dy = B
		dz = J
		fB = ay
		goto w
	}
	df = c + 160
	goto bo
bp:
	m.StepsLeft = b - 1
	pS = Fn9692(m, F, df)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		i = df
		j = g
		k = F
		l = B
		n = J
		o = C
		p = ay
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 13
		goto a
	}
	fg = pS
	goto bq
br:
	dg = fg
	goto bs
bt:
	if dg != 0 {
		iy = dg
		dp = B
		goto bF
	}
	vb = *(*int64)(unsafe.Add(a, uint32(B+16)))
	vc = *(*int64)(unsafe.Add(a, uint32(c)+160))
	fh = base.B2i32(vb != vc)
	goto bu
bv:
	kl = *(*int64)(unsafe.Add(a, uint32(B+24)))
	km = *(*int64)(unsafe.Add(a, uint32(c)+168))
	io = base.B2i32(kl == km)
	if kl == km {
		dh = io
		goto bA
	}
	fi = io
	goto bw
bx:
	m.StepsLeft = b - 1
	pY = Fn9709(m, F)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		i = fi
		j = g
		k = F
		l = B
		n = J
		o = C
		p = ay
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 14
		goto a
	}
	fj = pY
	goto by
bz:
	a2 = fj
	aC = F
	aD = B
	aE = J
	at = -2
	goto c
bB:
	di = 0
	p2 = m.G1
	if p2 == 2 {
		goto e2
	}
	dk = F
	ip = di
	iq = di
	ir = di
e3:
	qb = m.G1
	if qb == 2 {
		goto e4
	}
	is = di
e5:
	qi = m.G1
	if qi == 0 {
		goto e6
	}
	fk = ip
	al = iq
	fl = ir
e7:
	qj = m.G1
	if qj == 0 {
		goto e8
	}
	dl = fk
	fn = fl
e9:
	qk = m.G1
	iv = 0
	if base.B2i32(qk == iv)|base.B2i32(is == iv) != 0 {
		goto fa
	}
	dm = dl
fb:
	qn = m.G1
	if qn == 0 {
		goto fc
	}
	iw = dm
fd:
	ix = iw
fe:
	qp = m.G1
	if qp == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qz = m.G1
	if qz == 1 {
		i = dh
		j = g
		k = F
		l = B
		n = J
		o = C
		p = ay
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 15
		goto a
	}
	bZ = do
	goto bC
e2:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 16
	p6 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	p8 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = p7
	ip = p9
	iq = p8
	ir = qa
	goto e3
fg:
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = 0
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 4
	qv = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dk
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = fn
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 16
	do = 0
	goto k
e4:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	is = qh
	goto e5
e6:
	m.StepsLeft = b - 1
	it = Fn9848(m, 40)
	a = m.M
	b = m.StepsLeft
	iu = 0
	fk = iu
	al = it
	fl = base.B2i32(it == iu)
	goto e7
e8:
	if fl != 0 {
		ix = fk
		goto fe
	}
	m.StepsLeft = b - 1
	fm = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = fm
	if fm != 0 {
		dl = fm
		fn = al + 28
		goto e9
	}
	m.StepsLeft = b - 1
	Fn9849(m, al)
	a = m.M
	b = m.StepsLeft
	do = 0
	goto k
fa:
	m.StepsLeft = b - 1
	ql = Fn9714(m, dk, dl, 4096, 0, fn)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		goto fg
	}
	dm = ql
	goto fb
fc:
	if dm == 0 {
		*(*int64)(unsafe.Add(a, uint32(al)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(al)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(al))) = dk
		iw = al
		goto fd
	}
	qo = *(*int32)(unsafe.Add(a, uint32(al)+16))
	m.StepsLeft = b - 1
	Fn9849(m, qo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[72])) = dm
	do = 0
	goto k
ff:
	do = ix
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bZ
	if bZ != 0 {
		iA = dh
		iB = bZ
		fp = J
		goto bL
	}
	goto bE
bG:
	qC = 18890484
	qD = *(*int32)(unsafe.Add(a, _consts[72]))
	fo = qC
	b0 = qD
	goto bH
bI:
	m.StepsLeft = b - 1
	qF = Fn9709(m, F)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		i = fo
		j = g
		k = F
		l = dp
		n = b0
		o = C
		p = ay
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 16
		goto a
	}
	iz = qF
	goto bJ
bK:
	qI = 18890484
	*(*int32)(unsafe.Add(a, _consts[72])) = b0
	a2 = qI
	aC = F
	aD = dp
	aE = b0
	at = -1
	goto c
bM:
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	iC = base.B2i32(dq == 0)
	if dq == 0 {
		fv = iC
		as = f
		fw = dq
		G = fp
		ds = ay
		goto v
	}
	iD = iC
	iE = f
	iF = dq
	goto bN
bP:
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if iH != 0 {
		fs = fq
		dr = iH
		ft = b1
		fu = fr
		goto u
	}
	iI = b1 + 8
	qL = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = iI
	iK = qL
	goto bQ
bR:
	qN = *(*int32)(unsafe.Add(a, uint32(dr)))
	iL = qN
	goto bS
bT:
	dt = c + 160
	am = G + 33
	goto bU
bV:
	iM = 1
	m.StepsLeft = b - 1
	qQ = Fn9727(m, as, am, dt, iM)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == iM {
		i = dt
		j = g
		k = as
		l = am
		n = G
		o = C
		p = ds
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 17
		goto a
	}
	fx = qQ
	goto bW
bX:
	iN = 0
	iO = base.B2i32(iN <= fx)
	if iO == iN {
		goto fh
	}
	iP = -2
	kn = *(*int64)(unsafe.Add(a, uint32(G+16)))
	ko = *(*int64)(unsafe.Add(a, uint32(c)+160))
	qT = base.B2i32(kn != ko)
	if kn != ko {
		a2 = qT
		aC = as
		aD = am
		aE = G
		at = iP
		goto c
	}
	kp = *(*int64)(unsafe.Add(a, uint32(G+24)))
	kq = *(*int64)(unsafe.Add(a, uint32(c)+168))
	iQ = base.B2i32(kp != kq)
	if kp != kq {
		a2 = iQ
		aC = as
		aD = am
		aE = G
		at = iP
		goto c
	}
	fy = iQ
	b2 = -1
	goto bY
fh:
	a2 = iO
	aC = as
	aD = am
	aE = G
	at = -1
	goto c
bZ:
	m.StepsLeft = b - 1
	qV = Fn9706(m, as, am, 4)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		i = fy
		j = g
		k = as
		l = am
		n = G
		o = C
		p = b2
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 18
		goto a
	}
	du = qV
	goto b0
b1:
	qY = base.B2i32(du < 0)
	if du < 0 {
		a2 = qY
		aC = as
		aD = am
		aE = G
		at = b2
		goto c
	}
	iR = G + 8
	qZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	dv = qZ
	b3 = iR
	goto b2
b3:
	q1 = m.G1
	if q1 == 2 {
		goto fi
	}
	bn = dv
fj:
	q8 = m.G1
	if q8 == 2 {
		goto fk
	}
	iS = 0
fl:
	rf = m.G1
	if rf == 0 {
		goto fm
	}
	dw = bn
fn:
	rj = m.G1
	iT = 0
	if base.B2i32(rj == iT)|base.B2i32(iS == iT) != 0 {
		goto fo
	}
	iU = dw
fp:
	rm = m.G1
	if rm == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	rx = m.G1
	if rx == 1 {
		i = dv
		j = g
		k = b3
		l = am
		n = G
		o = C
		p = b2
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 19
		goto a
	}
	b4 = iW
	goto b4
fi:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	bn = q7
	goto fj
fr:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	iV = 4
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + iV
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = dw
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + iV
	iW = 0
	goto I
fk:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	iS = re
	goto fl
fm:
	rg = *(*int32)(unsafe.Add(a, uint32(bn)))
	rh = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	m.StepsLeft = b - 1
	Fn9849(m, rh)
	a = m.M
	b = m.StepsLeft
	ri = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	m.StepsLeft = b - 1
	Fn9849(m, ri)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bn)
	a = m.M
	b = m.StepsLeft
	dw = rg
	goto fn
fo:
	m.StepsLeft = b - 1
	rk = Fn9709(m, dw)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		goto fr
	}
	iU = rk
	goto fp
fq:
	iW = iU
	goto I
b5:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = fz
	iX = base.B2i32(fz <= b4)
	if fz <= b4 {
		iZ = iX
		fC = b3
		dA = am
		a3 = G
		dB = b4
		goto b9
	}
	iY = iX
	goto b6
b7:
	rA = base.B2i32(at == -1)
	if at == -1 {
		fA = rA
		dx = aC
		dy = aD
		dz = aE
		fB = at
		goto w
	}
	O = 0
	P = g
	an = aC
	au = aD
	av = aE
	ao = C
	Q = at
	R = h
	H = c
	S = d
	T = f
	U = K
	V = L
	W = e
	X = N
	goto b
b8:
	rC = *(*int32)(unsafe.Add(a, _consts[72]))
	O = rC
	P = g
	an = dx
	au = dy
	av = dz
	ao = C
	Q = -1
	R = h
	H = c
	S = d
	T = f
	U = K
	V = L
	W = e
	X = N
	goto b
ca:
	rE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = rE
	i0 = *(*int32)(unsafe.Add(a, uint32(fC)))
	b5 = base.B2i32(i0 == 0)
	dC = i0
	goto cb
cc:
	i1 = rF
	goto cd
ce:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(h == 20) != 0 {
		goto fs
	}
	i7 = b5
ft:
	i8 = i7
	goto cf
fs:
	rH = m.G1
	if rH == 2 {
		goto fu
	}
	bo = dC
fv:
	rO = m.G1
	if rO == 2 {
		goto fw
	}
	i2 = 0
fx:
	rV = m.G1
	if rV == 0 {
		goto fy
	}
	dD = bo
fz:
	rZ = m.G1
	i3 = 0
	if base.B2i32(rZ == i3)|base.B2i32(i2 == i3) != 0 {
		goto fA
	}
	i4 = dD
fB:
	r2 = m.G1
	if r2 == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	sd = m.G1
	if sd == 1 {
		i = b5
		j = g
		k = dC
		l = dA
		n = a3
		o = C
		p = dB
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 20
		goto a
	}
	i7 = i6
	goto ft
fu:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 4
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	bo = rN
	goto fv
fD:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = 0
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	i5 = 4
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + i5
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = dD
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + i5
	i6 = 0
	goto J
fw:
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR - 4
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	i2 = rU
	goto fx
fy:
	rW = *(*int32)(unsafe.Add(a, uint32(bo)))
	rX = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	m.StepsLeft = b - 1
	Fn9849(m, rX)
	a = m.M
	b = m.StepsLeft
	rY = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	m.StepsLeft = b - 1
	Fn9849(m, rY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bo)
	a = m.M
	b = m.StepsLeft
	dD = rW
	goto fz
fA:
	m.StepsLeft = b - 1
	r0 = Fn9709(m, dD)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == 1 {
		goto fD
	}
	i4 = r0
	goto fB
fC:
	i6 = i4
	goto J
cg:
	i9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b6 = base.B2i32(i9 == 0)
	dE = i9
	goto ch
ci:
	ja = sf
	goto cj
ck:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(h == 21) != 0 {
		goto fE
	}
	jg = b6
fF:
	jh = jg
	goto cl
fE:
	sh = m.G1
	if sh == 2 {
		goto fG
	}
	bp = dE
fH:
	so = m.G1
	if so == 2 {
		goto fI
	}
	jb = 0
fJ:
	sv = m.G1
	if sv == 0 {
		goto fK
	}
	dF = bp
fL:
	sz = m.G1
	jc = 0
	if base.B2i32(sz == jc)|base.B2i32(jb == jc) != 0 {
		goto fM
	}
	jd = dF
fN:
	sC = m.G1
	if sC == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	sN = m.G1
	if sN == 1 {
		i = b6
		j = g
		k = dE
		l = dA
		n = a3
		o = C
		p = dB
		q = c
		r = d
		s = f
		t = K
		u = L
		v = e
		w = N
		x = 21
		goto a
	}
	jg = jf
	goto fF
fG:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	bp = sn
	goto fH
fP:
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = 0
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	je = 4
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + je
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = dF
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + je
	jf = 0
	goto K
fI:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 4
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	jb = su
	goto fJ
fK:
	sw = *(*int32)(unsafe.Add(a, uint32(bp)))
	sx = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	m.StepsLeft = b - 1
	Fn9849(m, sx)
	a = m.M
	b = m.StepsLeft
	sy = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	m.StepsLeft = b - 1
	Fn9849(m, sy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bp)
	a = m.M
	b = m.StepsLeft
	dF = sw
	goto fL
fM:
	m.StepsLeft = b - 1
	sA = Fn9709(m, dF)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		goto fP
	}
	jd = sA
	goto fN
fO:
	jf = jd
	goto K
cm:
	fD = a3 + 4
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(fD)))
	ji = 0
	jj = base.B2i32(dG == ji)
	if jj != ji {
		m.StepsLeft = b - 1
		Fn9849(m, a3)
		a = m.M
		b = m.StepsLeft
		jk = jj
		jl = dG
		jm = fD
		goto cn
	}
	sP = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = sP
	m.StepsLeft = b - 1
	Fn9849(m, dG)
	a = m.M
	b = m.StepsLeft
	goto fQ
cp:
	jp = 0
	fE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if fE != 0 {
		cI = jp
		eL = dH
		eM = dI
		D = fE
		aB = dJ
		af = dK
		ag = dL
		ah = dM
		cJ = dN
		goto r
	}
	d5 = jp
	d6 = g
	fN = dH
	fO = dI
	fP = fE
	fQ = dJ
	d7 = dK
	fR = h
	d8 = c
	d9 = d
	ea = f
	fS = dL
	fT = dM
	fU = e
	fV = dN
	goto y
cq:
	sS = *(*int32)(unsafe.Add(a, uint32(aF)))
	sT = *(*int32)(unsafe.Add(a, _consts[72]))
	jq = aF + 8
	sU = *(*int32)(unsafe.Add(a, uint32(jq)))
	b7 = sU
	a5 = sT
	a6 = sS
	bt = jq
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(bt))) = a6
	dQ = b7
	aG = a5
	goto l
ct:
	sX = m.G1
	if sX == 2 {
		goto fR
	}
	bu = a6
fS:
	s4 = m.G1
	if s4 == 2 {
		goto fT
	}
	jr = 0
fU:
	tb = m.G1
	if tb == 0 {
		goto fV
	}
	dO = bu
fW:
	tf = m.G1
	js = 0
	if base.B2i32(tf == js)|base.B2i32(jr == js) != 0 {
		goto fX
	}
	jt = dO
fY:
	ti = m.G1
	if ti == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	tt = m.G1
	if tt == 1 {
		i = b7
		j = g
		k = a5
		l = a6
		n = aF
		o = bt
		p = bq
		q = c
		r = d
		s = f
		t = br
		u = bs
		v = e
		w = a4
		x = 22
		goto a
	}
	dP = jv
	goto cu
fR:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 4
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	bu = s3
	goto fS
f0:
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = 0
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	ju = 4
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + ju
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = dO
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + ju
	jv = 0
	goto L
fT:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 4
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	jr = ta
	goto fU
fV:
	tc = *(*int32)(unsafe.Add(a, uint32(bu)))
	td = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	m.StepsLeft = b - 1
	Fn9849(m, td)
	a = m.M
	b = m.StepsLeft
	te = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	m.StepsLeft = b - 1
	Fn9849(m, te)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bu)
	a = m.M
	b = m.StepsLeft
	dO = tc
	goto fW
fX:
	m.StepsLeft = b - 1
	tg = Fn9709(m, dO)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		goto f0
	}
	jt = tg
	goto fY
fZ:
	jv = jt
	goto L
cv:
	jw = base.B2i32(0 <= dP)
	if 0 <= dP {
		dQ = jw
		aG = a5
		goto l
	}
	if a5 != 0 {
		dQ = jw
		aG = a5
		goto l
	}
	tv = 18890484
	tw = *(*int32)(unsafe.Add(a, _consts[72]))
	jx = tv
	jy = tw
	goto cw
cx:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = fJ
	ty = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ty)
	tz = base.B2i32(aG == fJ)
	if aG == fJ {
		dR = tz
		dS = aG
		dT = a6
		fK = aF
		dU = bt
		dV = bq
		dW = br
		dX = bs
		dY = a4
		goto x
	}
	tA = 18890484
	*(*int32)(unsafe.Add(a, _consts[72])) = aG
	a7 = tA
	aO = aG
	aP = a6
	aQ = aF
	aR = bt
	a8 = bq
	aS = br
	aT = bs
	aU = a4
	goto d
cy:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cI = dR
	eL = dS
	eM = dT
	D = tC
	aB = dU
	af = dV
	ag = dW
	ah = dX
	cJ = dY
	goto r
cz:
	tE = *(*int32)(unsafe.Add(a, _consts[72]))
	O = tE
	P = g
	an = aO
	au = aP
	av = aQ
	ao = aR
	Q = -1
	R = h
	H = c
	S = d
	T = f
	U = aS
	V = aT
	W = e
	X = aU
	goto b
cB:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if tG != 0 {
		goto f1
	}
	jI = 44
f2:
	jJ = jI
	jK = -1
	goto cC
f1:
	jI = 10
	goto f2
cD:
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+156))
	jL = base.B2i32(dZ == 0)
	if dZ == 0 {
		d5 = O
		d6 = P
		fN = an
		fO = dZ
		fP = jL
		fQ = ao
		d7 = Q
		fR = R
		d8 = H
		d9 = S
		ea = T
		fS = U
		fT = V
		fU = W
		fV = X
		goto y
	}
	jM = dZ
	jN = jL
	goto cE
cG:
	jR = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	tJ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	d0 = jR
	b8 = base.B2i32(jR == 0)
	aV = tJ
	goto cH
cI:
	jS = tK
	goto cJ
cK:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(R == 23) != 0 {
		goto f3
	}
	jY = b8
f4:
	d2 = jY
	goto cL
f3:
	tM = m.G1
	if tM == 2 {
		goto f5
	}
	bv = d0
f6:
	tT = m.G1
	if tT == 2 {
		goto f7
	}
	jT = 0
f8:
	t0 = m.G1
	if t0 == 0 {
		goto f9
	}
	d1 = bv
ga:
	t4 = m.G1
	jU = 0
	if base.B2i32(t4 == jU)|base.B2i32(jT == jU) != 0 {
		goto gb
	}
	jV = d1
gc:
	t7 = m.G1
	if t7 == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ui = m.G1
	if ui == 1 {
		i = O
		j = P
		k = d0
		l = aH
		n = b8
		o = aV
		p = Q
		q = H
		r = S
		s = T
		t = U
		u = V
		v = W
		w = X
		x = 23
		goto a
	}
	jY = jX
	goto f4
f5:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	bv = tS
	goto f6
ge:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = 0
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	jW = 4
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + jW
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = d1
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + jW
	jX = 0
	goto M
f7:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 4
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	jT = tZ
	goto f8
f9:
	t1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	t2 = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	m.StepsLeft = b - 1
	Fn9849(m, t2)
	a = m.M
	b = m.StepsLeft
	t3 = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	m.StepsLeft = b - 1
	Fn9849(m, t3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bv)
	a = m.M
	b = m.StepsLeft
	d1 = t1
	goto ga
gb:
	m.StepsLeft = b - 1
	t5 = Fn9709(m, d1)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		goto ge
	}
	jV = t5
	goto gc
gd:
	jX = jV
	goto M
cM:
	d3 = d0
	j0 = d2
	goto cN
cO:
	j1 = uj
	goto cP
cQ:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(R == 24) != 0 {
		goto gf
	}
gg:
	goto cR
gf:
	um = m.G1
	if um == 2 {
		goto gh
	}
	bw = d3
gi:
	ut = m.G1
	if ut == 2 {
		goto gj
	}
	j2 = 0
gk:
	uA = m.G1
	if uA == 0 {
		goto gl
	}
	fM = bw
gm:
	uE = m.G1
	j3 = 0
	if base.B2i32(uE == j3)|base.B2i32(j2 == j3) != 0 {
		goto gn
	}
gp:
	uH = m.G1
	if uH == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uS = m.G1
	if uS == 1 {
		i = O
		j = P
		k = d3
		l = aH
		n = d2
		o = aV
		p = Q
		q = H
		r = S
		s = T
		t = U
		u = V
		v = W
		w = X
		x = 24
		goto a
	}
	goto gg
gh:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 4
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	bw = us
	goto gi
gq:
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = 0
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	j4 = 4
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM + j4
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = fM
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + j4
	goto N
gj:
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw - 4
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	j2 = uz
	goto gk
gl:
	uB = *(*int32)(unsafe.Add(a, uint32(bw)))
	uC = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.StepsLeft = b - 1
	Fn9849(m, uC)
	a = m.M
	b = m.StepsLeft
	uD = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	m.StepsLeft = b - 1
	Fn9849(m, uD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, bw)
	a = m.M
	b = m.StepsLeft
	fM = uB
	goto gm
gn:
	m.StepsLeft = b - 1
	uF = Fn9709(m, fM)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		goto gq
	}
	goto gp
cS:
	d4 = aH + 4
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if b9 != 0 {
		goto gs
	}
	m.StepsLeft = b - 1
	Fn9849(m, aH)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		jO = b9
		aH = aV
		jP = d4
		jQ = aV
		goto cF
	}
	j5 = b9
	j6 = aV
	j7 = d4
	goto cT
gs:
	uU = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = uU
	m.StepsLeft = b - 1
	Fn9849(m, b9)
	a = m.M
	b = m.StepsLeft
	goto gr
cW:
	m.StepsLeft = b - 1
	uX = Fn9709(m, f1)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		i = fW
		j = fX
		k = j9
		l = ka
		n = kb
		o = kc
		p = fY
		q = fZ
		r = f0
		s = f1
		t = ke
		u = kf
		v = kg
		w = kh
		x = 25
		goto a
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn9849(m, kj)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto gt
	}
	if eb != -2 {
		ed = eb
		ee = ec
		goto m
	}
	u0 = 1
	*(*uint8)(unsafe.Add(a, uint32(ki))) = uint8(u0)
	kk = -2
	goto cZ
gt:
	*(*int32)(unsafe.Add(a, _consts[72])) = f2
	ed = -1
	ee = ec
	goto m
c0:
	m.G0 = ee + 304
	m.StepsLeft = b
	return ed
}
func Fn4593(m *base.Module, l0 int32) {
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
	gu = *(*int32)(unsafe.Add(a, _consts[73]))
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
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	jn = *(*int32)(unsafe.Add(a, _consts[75]))
	if jn == 0 {
		goto e0
	}
	goto eR
eS:
	jp = *(*int32)(unsafe.Add(a, _consts[76]))
	gy = jp + 616
	jq = *(*int32)(unsafe.Add(a, uint32(gy)))
	if jq != 0 {
		gz = gy
		goto eV
	}
	goto eT
eU:
	jr = *(*int32)(unsafe.Add(a, _consts[76]))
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
	jU = *(*int32)(unsafe.Add(a, _consts[73]))
	if jU != gR {
	}
	jV = *(*int32)(unsafe.Add(a, _consts[77]))
	bJ = bI
	bK = jV
	eq = bI + 12
	goto fh
fi:
	m.StepsLeft = b - 1
	jX = Fn7464(m, bK, bH, eq)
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
	j0 = *(*int32)(unsafe.Add(a, _consts[73]))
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
	Fn4511(m, er)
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
	Fn4013(m, 16797898, 0)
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
	Fn4013(m, 16781922, bM)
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
	Fn4512(m, G, am)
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
	Fn4513(m, bQ, bR)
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
	Fn4513(m, bU, bV)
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
	Fn3393(m, t, 2555, bX)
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
	Fn4513(m, bZ, bY)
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
	Fn3393(m, aB, 2556, b1)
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
	Fn4513(m, b3, b2)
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
	Fn4513(m, b8, af)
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
	Fn4515(m, ca, af)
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
	Fn4512(m, aW, ag)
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
	hs = 2564
fY:
	cj = hs
	goto fG
fX:
	hs = 2563
	goto fY
fH:
	m.StepsLeft = b - 1
	l1 = Fn4733(m, aF, cj, ao)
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
	Fn4512(m, ck, aG)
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
	Fn4513(m, cm, cl)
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
	Fn4515(m, ct, aH)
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
	Fn4513(m, cu, aH)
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
	Fn4513(m, cz, a5)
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
	Fn4512(m, a6, as)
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
	ni = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn4512(m, ba, ai)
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
	Fn4513(m, cO, cN)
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
	Fn4513(m, cQ, cP)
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
	Fn4513(m, cR, cS)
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
	Fn4513(m, cT, cU)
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
	Fn4513(m, cV, cW)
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
	Fn4513(m, cX, cY)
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
	Fn4513(m, cZ, c0)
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
	Fn4513(m, c1, c2)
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
	Fn4513(m, c3, bf)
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
	Fn4513(m, c5, c4)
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
	Fn4513(m, c7, c6)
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
	Fn4513(m, df, bh)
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
	Fn4513(m, dh, dg)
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
	Fn4513(m, dp, bj)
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
	Fn4513(m, dr, dq)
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
	Fn4513(m, dz, bl)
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
	Fn4513(m, dB, dA)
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
	pa = Fn7896(m, dH)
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
	pe = Fn5901(m, aP)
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
	Fn4512(m, bm, ak)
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
	Fn4513(m, dO, dN)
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
	Fn4013(m, 16936501, dP)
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
	Fn4013(m, 16930029, dQ)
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
	Fn4013(m, 16930875, dR)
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
	qt = Fn9821(m, R, ge, gf, 4, 2528)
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
	Fn4013(m, 16819624, ab)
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
	Fn4961(m, gl, gk, 0)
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
func Fn6833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, nV, nW, nX, nY, nZ, aa, n0, n1, n2, n3, n4, n5, n6, n7, ab int32
	var ie, br, ig, ih, ii, ij, ik, n8, n9, oa, ob, oc, od, oe, c, of int32
	var og, il, oh, oi, eB, im, in, io, ip, ci, cj, aZ, a3, a4, r, oj int32
	var iq, ok, ir, eC, is, ol, om, ck, eD, on, oo, eE, it, op, iu, oq int32
	var or, cl, iv, iw, os, ix, cm, eF, ot, iy, bs, ou, ov, ow, ox, oy int32
	var a5, oz, oA, oB, oC, oD, oE, cn, eG, eH, eI, eJ, iz, oF, oG, oH int32
	var oI, oJ, oK, oL, iA, oM, oN, eK, oO, iB, oP, oQ, iC, oR, oS, oT int32
	var oU, oV, oW, oX, a6, oY, oZ, o0, iD, o1, eL, o2, iE, iF, o3, co int32
	var iG, iH, o4, eM, o5, eN, eO, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var eP, eQ, iR, eR, ai, aq, o6, o7, o8, eS, iS, aH, ar, aN, o9, pa int32
	var iT, pb, N, pc, eT, pd, pe, iU, iV, iW, pf, cp, pg, ph, pi, cq int32
	var pj, pk, cr, pl, iX, pm, pn, cs, po, iY, pp, pq, bt, pr, ps, iZ int32
	var i0, eU, eV, pt, i1, ct, eW, bu, pu, cu, cv, bv, i2, i3, i4, i5 int32
	var i6, pv, ac, a7, ad, eX, y, O, S, pw, eY, px, i7, py, pz, i8 int32
	var i9, ja, jb, bw, bx, pA, jc, pB, pC, pD, pE, pF, pG, pH, pI, cw int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, jd, je, pR, pS, jf, pT, pU, pV int32
	var pW, pX, pY, jg, pZ, p0, p1, p2, p3, jh, p4, eZ, p5, ji, jj, jk int32
	var p6, by, p7, jl, p8, p9, qa, qb, qc, qd, qe, qf, cx, qg, qh, qi int32
	var qj, qk, ql, qm, qn, jm, jn, qo, qp, jo, qq, qr, qs, qt, qu, qv int32
	var jp, qw, qx, qy, qz, qA, jq, qB, e0, qC, jr, js, jt, qD, qE, ju int32
	var e1, jv, qF, qG, cy, qH, qI, e2, jw, qJ, jx, qK, qL, cz, jy, jz int32
	var qM, jA, cA, e3, qN, bz, qO, qP, qQ, qR, qS, a8, qT, qU, qV, qW int32
	var qX, qY, cB, e4, e5, e6, e7, jB, qZ, q0, q1, q2, q3, q4, q5, jC int32
	var q6, q7, e8, q8, jD, q9, ra, jE, rb, rc, rd, re, rf, rg, rh, a9 int32
	var ri, rj, rk, jF, rl, e9, rm, jG, aO, rn, ro, jH, jI, jJ, jK, cC int32
	var cD, jL, rp, rq, cE, aD, rr, cF, rs, rt, ru, rv, rw, cG, rx, ry int32
	var rz, jM, jN, jO, rA, rB, rC, rD, rE, rF, rG, fa, rH, rI, fb, jP int32
	var rJ, cH, cI, fc, rK, jQ, rL, rM, aP, rN, fd, rO, rP, rQ, jR, rR int32
	var rS, jS, jT, jU, rT, rU, rV, rW, rX, rY, cJ, rZ, r0, r1, jV, r2 int32
	var as, r3, r4, r5, P, r6, fe, r7, r8, jW, jX, jY, r9, cK, sa, sb int32
	var sc, cL, sd, se, cM, sf, jZ, sg, sh, cN, si, j0, sj, sk, bA, sl int32
	var sm, j1, j2, ff, fg, sn, j3, j4, cO, bB, so, j5, j6, sp, G, at int32
	var bC, z, A, sq, fh, j7, sr, ss, bD, ba, st, j8, su, sv, sw, fi int32
	var sx, cP, sy, fj, sz, sA, sB, sC, sD, cQ, sE, sF, sG, sH, cR, fk int32
	var fl, fm, sI, sJ, sK, sL, sM, sN, sO, sP, j9, ka, sQ, sR, kb, sS int32
	var sT, sU, sV, sW, sX, sY, cS, sZ, s0, s1, kc, s2, bE, s3, fn, kd int32
	var aQ, bF, s4, ke, s5, s6, bG, s7, kf, s8, s9, ta, fo, tb, cT, tc int32
	var fp, td, te, tf, tg, th, cU, ti, tj, tk, tl, cV, fq, fr, fs, tm int32
	var tn, to, tp, tq, tr, ts, tt, kg, kh, tu, tv, ki, tw, tx, ty, tz int32
	var tA, tB, tC, cW, tD, tE, tF, kj, tG, bb, tH, ft, fu, kk, kl, bc int32
	var bH, tI, tJ, km, fv, kn, tK, tL, cX, tM, tN, fw, ko, tO, kp, tP int32
	var tQ, cY, kq, kr, tR, ks, cZ, fx, tS, bI, tT, tU, tV, tW, tX, bd int32
	var tY, tZ, t0, t1, t2, t3, c0, fy, fz, fA, fB, kt, t4, t5, t6, t7 int32
	var t8, t9, ua, ku, ub, uc, fC, ud, kv, ue, uf, kw, ug, uh, ui, uj int32
	var uk, ul, um, be, un, uo, up, kx, uq, fD, ur, ky, kz, us, c1, ut int32
	var fE, kA, fF, fG, fH, fI, c2, fJ, uu, uv, uw, fK, ux, fL, c3, fM int32
	var fN, uy, kB, aI, kC, aJ, bf, uz, kD, uA, uB, bJ, uC, kE, uD, uE int32
	var uF, fO, uG, c4, uH, fP, uI, uJ, uK, uL, uM, c5, uN, uO, uP, uQ int32
	var c6, fQ, fR, fS, uR, uS, uT, uU, uV, uW, uX, uY, kF, kG, uZ, u0 int32
	var kH, u1, u2, u3, u4, u5, u6, u7, c7, u8, u9, va, kI, vb, a0, vc int32
	var c8, vd, kJ, c9, fT, da, db, ve, kK, kL, T, kM, aj, fU, vf, vg int32
	var kN, fV, kO, vh, vi, dc, vj, vk, fW, kP, vl, kQ, vm, vn, dd, kR int32
	var kS, vo, kT, de, fX, vp, bK, vq, vr, vs, vt, vu, bg, vv, vw, vx int32
	var vy, vz, vA, df, fY, fZ, f0, f1, kU, vB, vC, vD, vE, vF, vG, vH int32
	var kV, vI, vJ, f2, vK, kW, vL, vM, kX, vN, vO, vP, vQ, vR, vS, vT int32
	var bh, vU, vV, vW, kY, vX, f3, vY, kZ, k0, k1, k2, dg, f4, ae, U int32
	var vZ, bL, v0, k3, v1, v2, H, v3, v4, v5, J, v6, f5, v7, v8, k4 int32
	var v9, wa, dh, wb, wc, wd, di, we, wf, dj, wg, k5, wh, wi, bM, wj int32
	var k6, wk, wl, dk, wm, bN, dl, wn, k7, k8, k9, dm, wo, bO, wp, la int32
	var wq, wr, f6, ws, lb, lc, ld, wt, le, lf, dn, do, wu, dp, wv, ww int32
	var lg, f7, lh, wx, wy, dq, wz, wA, f8, li, wB, lj, wC, wD, dr, lk int32
	var ll, wE, lm, ds, f9, wF, bP, wG, wH, wI, wJ, wK, bi, wL, wM, wN int32
	var wO, wP, wQ, dt, ga, gb, gc, gd, ln, wR, wS, wT, wU, wV, wW, wX int32
	var lo, wY, wZ, ge, w0, lp, w1, w2, lq, w3, w4, w5, w6, w7, w8, w9 int32
	var bj, xa, xb, xc, lr, xd, gf, xe, gg, ls, xf, lt, gh, gi, xg, lu int32
	var lv, lw, lx, ly, gj, gk, lz, gl, ak, au, xh, xi, xj, gm, lA, aK int32
	var av, aR, xk, xl, xm, Q, xn, gn, xo, xp, lB, lC, lD, xq, du, xr int32
	var xs, xt, dv, xu, xv, dw, xw, lE, xx, xy, dx, xz, lF, xA, xB, bQ int32
	var xC, xD, lG, lH, gp, gq, xE, lI, dy, gr, bR, xF, dz, dA, bS, lJ int32
	var lK, lL, lM, lN, xG, gs, gt, gu, gv, dB, gw, dC, xH, xI, xJ, gx int32
	var xK, lO, lP, gy, gz, aS, gA, gB, xL, xM, lQ, bT, dD, xN, lR, gC int32
	var xO, lS, gD, gE, dE, xP, xQ, xR, lT, lU, gF, gG, gH, aT, gI, xS int32
	var xT, lV, bU, dF, xU, lW, gJ, xV, lX, lY, dG, dH, xW, xX, xY, lZ int32
	var aU, gK, gL, gM, l1, gN, xZ, x0, l2, bV, dI, x1, l3, gO, x2, l4 int32
	var l5, dJ, dK, x3, x4, x5, l6, l7, gP, gQ, aV, gR, gS, x6, x7, l8 int32
	var bW, dL, x8, l9, gT, x9, ma, mb, dM, dN, ya, yb, yc, al, bX, aE int32
	var aF, aw, V, am, yd, bY, ye, mc, yf, yg, bZ, yh, md, yi, yj, yk int32
	var gU, yl, dO, ym, gV, yn, yo, yp, yq, yr, dP, ys, yt, yu, yv, dQ int32
	var gW, gX, gY, yw, yx, yy, yz, yA, yB, yC, yD, me, mf, yE, yF, mg int32
	var yG, yH, yI, yJ, yK, yL, yM, dR, yN, yO, yP, mh, yQ, a1, yR, gZ int32
	var mi, mj, mk, ml, dS, yS, yT, b0, yU, dT, yV, yW, yX, yY, yZ, dU int32
	var y0, y1, y2, y3, a2, mm, mn, mo, y4, y5, y6, y7, y8, y9, za, mp int32
	var zb, zc, g0, mq, b1, zd, ze, g1, dV, g2, g3, zf, mr, zg, zh, dW int32
	var zi, ms, zj, zk, g4, zl, zm, zn, zo, zp, zq, dX, zr, zs, zt, mt int32
	var zu, g5, zv, dY, zw, zx, zy, L, b2, bk, zz, zA, mu, g6, mv, zB int32
	var zC, dZ, zD, mw, mx, ax, d0, my, af, W, d1, zE, d2, zF, mz, zG int32
	var zH, K, zI, zJ, zK, I, zL, g7, zM, zN, zO, zP, d3, zQ, zR, zS int32
	var d4, zT, d5, zU, mA, zV, zW, b3, zX, mB, zY, zZ, d6, z0, d7, b4 int32
	var z1, mC, mD, mE, d8, b5, z2, d9, z3, mF, z4, z5, g8, z6, b6, b7 int32
	var g9, b8, z7, ea, z8, z9, mG, ha, mH, Aa, Ab, eb, Ac, Ad, hb, mI int32
	var Ae, mJ, Af, Ag, ec, mK, mL, Ah, mM, ed, hc, Ai, b9, Aj, Ak, Al int32
	var Am, An, bl, Ao, Ap, Aq, Ar, As, At, ee, hd, he, hf, hg, mN, Au int32
	var Av, Aw, Ax, Ay, Az, AA, mO, AB, AC, hh, AD, mP, AE, AF, mQ, AG int32
	var AH, AI, AJ, AK, AL, AM, bm, AN, AO, AP, mR, AQ, hi, AR, hj, hk int32
	var AS, mS, ef, hl, AT, mT, mU, mV, mW, mX, mY, hm, hn, mZ, ho, an int32
	var ay, AU, AV, AW, hp, m0, aL, az, aW, AX, AY, AZ, R, A0, hq, A1 int32
	var A2, m1, m2, m3, A3, eg, A4, A5, A6, eh, A7, ei, A8, m4, A9, Ba int32
	var ej, Bb, m5, Bc, Bd, ca, Be, Bf, m6, m7, hr, hs, Bg, m8, ek, ht int32
	var cb, Bh, el, em, cc, m9, na, nb, nc, nd, Bi, hu, hv, hw, en, hx int32
	var eo, hy, Bj, Bk, Bl, hz, Bm, ne, nf, hA, hB, hC, hD, aX, Bn, Bo int32
	var ng, cd, ep, Bp, nh, hE, Bq, ni, nj, eq, er, Br, Bs, Bt, nk, nl int32
	var hF, hG, aY, hH, hI, Bu, Bv, nm, ce, es, Bw, nn, hJ, Bx, no, np int32
	var et, eu, By, Bz, BA, hK, nq, nr, ns, nt, nu, nv, BB, BC, hL, nw int32
	var BD, nx, BE, BF, ev, BG, ny, ew, BH, cf, BI, BJ, BK, BL, BM, bn int32
	var BN, BO, BP, BQ, BR, BS, ex, hM, hN, hO, hP, nz, BT, BU, BV, BW int32
	var BX, BY, BZ, nA, B0, B1, hQ, B2, nB, B3, B4, nC, B5, B6, B7, B8 int32
	var B9, Ca, Cb, bo, Cc, Cd, Ce, nD, Cf, nE, x, Cg, d, e, f, g int32
	var h, i, j, k, Ch, Ci, Cj, Ck, Cl, Cm, ag, Cn, Co, Cp int32
	var hR, Cq, Cr, Cs, X, Y, Z, nF, ey, nG, nH, nI, hS, nJ, nK, nL int64
	var nM, ah, nN, ao, Ct, Cu, bp, nO, aA, cg, ch, nP, nQ, s, t, u int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, B, C, D, l int64
	var n, o int64
	var nR, Cv, Cw, aB, ap, ez, Cx, nS, bq, eA, Cy, nT, aC, nU, aG, Cz float64
	var h5, v, w, h6, h7, h8, h9, ia, ib, ic, id, E, F, p, q float64
	aM = 0
	hR = 0
	nR = float64(0)
	nV = m.G1
	if nV == 2 {
		goto ae
	}
	ab = l0
	ie = aM
	br = aM
	ig = aM
	ih = aM
	ii = aM
	ij = aM
	ik = aM
	X = hR
	Y = hR
	Z = hR
	aB = nR
	ap = nR
af:
	n8 = m.G1
	if n8 == 2 {
		goto ag
	}
	c = aM
ah:
	of = m.G1
	if of == 0 {
		goto ai
	}
	ci = ie
	cj = ig
	aZ = ih
	a3 = ii
	a4 = ij
	r = ik
aj:
	oj = m.G1
	if oj == 0 {
		goto ak
	}
	ck = ci
	eD = cj
al:
	on = m.G1
	if on == 0 {
		goto am
	}
	cm = ck
	eF = eD
an:
	ot = m.G1
	iy = 0
	if base.B2i32(ot == iy)|base.B2i32(c == iy) != 0 {
		goto ao
	}
	eL = cm
ap:
	o2 = m.G1
	if o2 == 0 {
		x = eL
		goto b
	}
	iE = eL
	iF = eF
aq:
	o3 = m.G1
	if o3 == 0 {
		goto ar
	}
	iK = ab
	iL = iE
	iM = iF
	iN = aZ
	iO = a3
	iP = a4
as:
	iQ = iK
	eP = iL
	eQ = br
	iR = iM
	eR = iN
	ai = iO
	aq = iP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = m.G1
	if o6 == 0 {
		goto au
	}
	aH = iQ
	ar = eP
	aN = iR
av:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(c == 1) != 0 {
		goto aw
	}
	N = eR
ax:
	pc = m.G1
	if pc != 0 {
		goto ay
	}
	eT = base.B2i32(N&1 == 0)
az:
	pd = m.G1
	if pd == 0 {
		goto aA
	}
	cp = eT
aB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(c == 2) != 0 {
		goto aC
	}
	cq = cp
aD:
	pj = m.G1
	if pj == 0 {
		goto aE
	}
	cr = cq
aF:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(c == 3) != 0 {
		goto aG
	}
	cs = cr
aH:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 4) != 0 {
		goto aI
	}
	bt = N
aJ:
	pr = m.G1
	if pr != 0 {
		goto aK
	}
	ps = base.B2i32(bt == 0)
	if bt == 0 {
		x = ar
		goto b
	}
	iZ = ps
	i0 = int32(uint32(bt) >> 31)
aL:
	eU = iZ
	eV = i0
p:
	pt = m.G1
	if pt != 0 {
		goto aM
	}
	i1 = aN
aN:
	ct = i1
	eW = eU
	bu = eV
aO:
	pu = m.G1
	if pu == 0 {
		goto aP
	}
	i3 = aH
	i4 = aN
	i5 = ai
	i6 = aq
aQ:
	pv = m.G1
	if pv == 0 {
		x = ct
		goto b
	}
	ac = i3
	a7 = ct
	ad = eW
	eX = i4
	y = bu
	O = i5
	S = i6
q:
	pw = m.G1
	if pw != 0 {
		goto aR
	}
	eY = base.B2i32(S == 0)
aS:
	px = m.G1
	if px == 0 {
		goto aT
	}
	bw = a7
	bx = eY
	ez = aB
aU:
	pA = m.G1
	if bw != 0 {
		goto aV
	}
	jc = 1
aW:
	if jc != 0 {
		goto aX
	}
	jk = bw
	bq = ez
aY:
	p6 = m.G1
	if p6 == 0 {
		goto aZ
	}
	by = jk
	eA = ap
a0:
	p7 = m.G1
	if by != 0 {
		goto a1
	}
	jl = 1
a2:
	if jl != 0 {
		goto a3
	}
	jt = by
	aC = eA
a4:
	qD = m.G1
	if qD == 0 {
		goto a5
	}
	cy = jt
a6:
	qH = m.G1
	if qH == 0 {
		goto a7
	}
	cA = cy
	e3 = bx
a8:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(c == 7) != 0 {
		goto a9
	}
	e9 = cA
ba:
	rm = m.G1
	if rm == 0 {
		x = e9
		goto b
	}
	jG = e9
	aO = e3
bb:
	rn = m.G1
	if rn == 0 {
		goto bc
	}
	jI = ac
	jJ = jG
	nK = X
	nL = Y
	nM = Z
bd:
	jK = jI
	cC = jJ
	cD = O
	jL = S
	ah = nK
	nN = nL
	ao = nM
	nU = bq
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = m.G1
	if rp == 0 {
		goto bf
	}
	cE = jK
	aD = jL
	aA = nN
	aG = nU
bg:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(c == 8) != 0 {
		goto bh
	}
	as = cC
bi:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(c == 9) != 0 {
		goto bj
	}
	P = cD
bk:
	r6 = m.G1
	if r6 != 0 {
		goto bl
	}
	fe = base.B2i32(P&1 == 0)
bm:
	r7 = m.G1
	if r7 == 0 {
		goto bn
	}
	cK = fe
bo:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(c == 10) != 0 {
		goto bp
	}
	cL = cK
bq:
	sd = m.G1
	if sd == 0 {
		goto br
	}
	cM = cL
bs:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(c == 11) != 0 {
		goto bt
	}
	cN = cM
bu:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(c == 12) != 0 {
		goto bv
	}
	bA = P
bw:
	sl = m.G1
	if sl != 0 {
		goto bx
	}
	sm = base.B2i32(bA == 0)
	if bA == 0 {
		x = as
		goto b
	}
	j1 = sm
	j2 = int32(uint32(bA) >> 31)
by:
	ff = j1
	fg = j2
r:
	sn = m.G1
	if sn != 0 {
		goto bz
	}
	j3 = aD
bA:
	j4 = ff
	cO = j3
	bB = fg
bB:
	so = m.G1
	if so == 0 {
		goto bC
	}
	j6 = j4
	nP = ah
	nQ = ao
bD:
	sp = m.G1
	if sp == 0 {
		x = cO
		goto b
	}
	G = j6
	at = cO
	bC = aO
	z = bB
	A = aD
	s = nP
	t = aA
	u = nQ
	v = aG
	w = aC
m:
	sq = m.G1
	if sq == 0 {
		goto bE
	}
	bD = ad
	ba = bC
bF:
	st = m.G1
	if bD != 0 {
		goto bG
	}
	j8 = 1
bH:
	if j8 != 0 {
		goto bI
	}
	cP = bD
bJ:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(c == 14) != 0 {
		goto bK
	}
	bE = cP
bL:
	s3 = m.G1
	if s3 == 0 {
		goto bM
	}
	kd = bE
bN:
	aQ = kd
	bF = ba
n:
	s4 = m.G1
	if s4 == 0 {
		goto bO
	}
	bG = bF
bP:
	s7 = m.G1
	if bG != 0 {
		goto bQ
	}
	kf = 1
bR:
	if kf != 0 {
		goto bS
	}
	cT = bG
bT:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(c == 16) != 0 {
		goto bU
	}
	bb = cT
bV:
	tH = m.G1
	if tH == 0 {
		goto bW
	}
	kk = aQ
	kl = bb
bX:
	bc = kk
	bH = kl
o:
	tI = m.G1
	if tI == 0 {
		goto bY
	}
	cX = at
bZ:
	tM = m.G1
	if tM == 0 {
		goto b0
	}
	cZ = cX
	fx = bH
b1:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(c == 17) != 0 {
		goto b2
	}
	fD = cZ
b3:
	ur = m.G1
	if ur == 0 {
		x = fD
		goto b
	}
	ky = fD
	kz = fx
b4:
	us = m.G1
	if us == 0 {
		goto b5
	}
	fI = G
	c2 = ky
	fJ = kz
b6:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(c == 18) != 0 {
		goto b7
	}
	fK = c2
b8:
	ux = m.G1
	if ux == 0 {
		x = fK
		goto b
	}
	fL = fI
	c3 = fK
	fM = bc
	fN = fJ
b9:
	uy = m.G1
	if uy == 0 {
		goto ca
	}
	kB = fN
cb:
	aI = fL
	kC = c3
	aJ = fM
	bf = kB
cc:
	uz = m.G1
	if uz == 0 {
		goto cd
	}
	bJ = kC
ce:
	uC = m.G1
	if bJ != 0 {
		goto cf
	}
	kE = 1
cg:
	if kE != 0 {
		goto ch
	}
	c4 = bJ
ci:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(c == 20) != 0 {
		goto cj
	}
	a0 = c4
ck:
	vc = m.G1
	if vc == 0 {
		goto cl
	}
	c9 = aI
	fT = a0
	da = aJ
	db = bf
s:
	ve = m.G1
	if ve == 0 {
		goto cm
	}
	kL = fT
cn:
	T = c9
	kM = kL
	aj = da
	fU = db
co:
	vf = m.G1
	if vf == 0 {
		goto cp
	}
	dc = kM
cq:
	vj = m.G1
	if vj == 0 {
		goto cr
	}
	de = dc
	fX = fU
cs:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(c == 21) != 0 {
		goto ct
	}
	f3 = de
cu:
	vY = m.G1
	if vY == 0 {
		x = f3
		goto b
	}
	kZ = f3
	k0 = fX
	k1 = z
cv:
	k2 = kZ
	dg = k0
	f4 = y
	ae = k1
	U = A
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = m.G1
	if vZ == 0 {
		goto cx
	}
	bL = k2
cy:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(c == 22) != 0 {
		goto cz
	}
	H = f4
cA:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(c == 23) != 0 {
		goto cB
	}
	J = bL
cC:
	v6 = m.G1
	if v6 != 0 {
		goto cD
	}
	f5 = base.B2i32(J&1 == 0)
cE:
	v7 = m.G1
	if v7 == 0 {
		goto cF
	}
	dh = f5
cG:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(c == 24) != 0 {
		goto cH
	}
	di = dh
cI:
	we = m.G1
	if we == 0 {
		goto cJ
	}
	dj = di
cK:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(c == 25) != 0 {
		goto cL
	}
	bM = dj
cM:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(c == 26) != 0 {
		goto cN
	}
	dk = J
cO:
	wm = m.G1
	if wm == 0 {
		goto cP
	}
	bN = dk
	dl = bM
t:
	wn = m.G1
	if wn == 0 {
		goto cQ
	}
	k8 = bN
cR:
	k9 = k8
	dm = dl
cS:
	wo = m.G1
	if wo == 0 {
		goto cT
	}
	bO = k9
cU:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(c == 27) != 0 {
		goto cV
	}
	f6 = ae
cW:
	ws = m.G1
	if ws == 0 {
		goto cX
	}
	lb = bO
	lc = dm
	ld = f6
cY:
	wt = m.G1
	if wt != 0 {
		goto cZ
	}
	le = 2
c0:
	lf = lc
	dn = ld
	do = le
c1:
	wu = m.G1
	if wu != 0 {
		goto c2
	}
	dp = base.B2i32(H&U&1 == 0)
c3:
	wv = m.G1
	if wv == 0 {
		goto c4
	}
	dq = dp
c5:
	wz = m.G1
	if wz == 0 {
		goto c6
	}
	ds = do
	f9 = dq
c7:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(c == 28) != 0 {
		goto c8
	}
	gf = ds
c9:
	xe = m.G1
	if xe == 0 {
		x = gf
		goto b
	}
	gg = gf
	ls = f9
da:
	xf = m.G1
	if xf == 0 {
		goto db
	}
	lv = T
	lw = dn
	lx = U
dc:
	ly = lv
	gj = gg
	gk = aj
	lz = ls
	gl = H
	ak = lw
	au = lx
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = m.G1
	if xh == 0 {
		goto de
	}
	aK = ly
	av = gj
	aR = lz
df:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(c == 29) != 0 {
		goto dg
	}
	Q = gl
dh:
	xn = m.G1
	if xn != 0 {
		goto di
	}
	gn = base.B2i32(Q&1 == 0)
dj:
	xo = m.G1
	if xo == 0 {
		goto dk
	}
	du = gn
dl:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(c == 30) != 0 {
		goto dm
	}
	dv = du
dn:
	xu = m.G1
	if xu == 0 {
		goto do
	}
	dw = dv
dp:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(c == 31) != 0 {
		goto dq
	}
	dx = dw
dr:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(c == 32) != 0 {
		goto ds
	}
	bQ = Q
dt:
	xC = m.G1
	if xC != 0 {
		goto du
	}
	xD = base.B2i32(bQ == 0)
	if bQ == 0 {
		x = av
		goto b
	}
	lG = xD
	lH = int32(uint32(bQ) >> 31)
dv:
	gp = lG
	gq = lH
u:
	xE = m.G1
	if xE != 0 {
		goto dw
	}
	lI = aR
dx:
	dy = lI
	gr = gp
	bR = gq
dy:
	xF = m.G1
	if xF == 0 {
		goto dz
	}
	lK = aK
	lL = aR
	lM = ak
	lN = au
dA:
	xG = m.G1
	if xG == 0 {
		x = dy
		goto b
	}
	gs = lK
	gt = dy
	gu = gr
	gv = lL
	dB = bR
	gw = lM
	dC = lN
dB:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(c == 33) != 0 {
		goto dC
	}
	gx = gt
dD:
	xK = m.G1
	if xK == 0 {
		x = gx
		goto b
	}
	lO = gs
	lP = gx
	gy = gu
	gz = gv
	aS = dB
	gA = gw
	gB = dC
	hT = s
	hU = t
	hV = u
	h6 = v
	h7 = w
dE:
	xL = m.G1
	if xL == 0 {
		goto dF
	}
	gE = lO
	dE = lP
dG:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(c == 34) != 0 {
		goto dH
	}
dI:
	xR = m.G1
	if xR == 0 {
		goto dJ
	}
	lT = gE
	lU = dE
	gF = gy
	gG = gz
	gH = aS
	aT = gA
	gI = gB
	hW = hT
	hX = hU
	hY = hV
	h8 = h6
	h9 = h7
dK:
	xS = m.G1
	if xS == 0 {
		goto dL
	}
	dG = lT
	dH = lU
dM:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(c == 35) != 0 {
		goto dN
	}
dO:
	xY = m.G1
	if xY == 0 {
		goto dP
	}
	lZ = dG
	aU = dH
	gK = gF
	gL = gG
	gM = gH
	l1 = aT
	gN = gI
	hZ = hW
	h0 = hX
	h1 = hY
	ia = h8
	ib = h9
dQ:
	xZ = m.G1
	if xZ == 0 {
		goto dR
	}
	dJ = lZ
	dK = l1
dS:
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(c == 36) != 0 {
		goto dT
	}
dU:
	x5 = m.G1
	if x5 == 0 {
		goto dV
	}
	l6 = dJ
	l7 = aU
	gP = gK
	gQ = gL
	aV = gM
	gR = dK
	gS = gN
	h2 = hZ
	h3 = h0
	h4 = h1
	ic = ia
	id = ib
dW:
	x6 = m.G1
	if x6 == 0 {
		goto dX
	}
	dM = l6
	dN = l7
dY:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(c == 37) != 0 {
		goto dZ
	}
d0:
	yc = m.G1
	if yc == 0 {
		goto d1
	}
	al = dM
	bX = dN
	aE = gP
	aF = gQ
	aw = aV
	V = gR
	am = gS
	B = h2
	C = h3
	D = h4
	E = ic
	F = id
c:
	yd = m.G1
	if yd != 0 {
		goto d2
	}
	bY = base.B2i32(am != 2)
d3:
	ye = m.G1
	if ye == 0 {
		goto d4
	}
	bZ = bY
d5:
	yh = m.G1
	if bZ != 0 {
		goto d6
	}
	md = 1
d7:
	if md != 0 {
		goto d8
	}
	dO = bZ
d9:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(c == 39) != 0 {
		goto ea
	}
	a1 = dO
eb:
	yR = m.G1
	if yR == 0 {
		goto ec
	}
	mj = a1
	mk = aF
ed:
	ml = mj
	dS = mk
ee:
	yS = m.G1
	if yS == 0 {
		goto ef
	}
	b0 = ml
eg:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(c == 40) != 0 {
		goto eh
	}
	g5 = al
ei:
	zv = m.G1
	if zv == 0 {
		goto ej
	}
	dY = g5
ek:
	zw = m.G1
	if base.B2i32(zw == 0)|base.B2i32(c == 41) != 0 {
		goto el
	}
em:
	zy = m.G1
	if zy == 0 {
		goto en
	}
	L = dY
	b2 = b0
	bk = dS
d:
	zz = m.G1
	if zz == 0 {
		goto eo
	}
	dZ = b2
ep:
	zD = m.G1
	if zD == 0 {
		goto eq
	}
	mw = dZ
	mx = aw
er:
	ax = mw
	d0 = aE
	my = bk
	af = mx
	W = V
	d1 = am
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = m.G1
	if zE == 0 {
		goto et
	}
	d2 = my
eu:
	zF = m.G1
	if base.B2i32(zF == 0)|base.B2i32(c == 42) != 0 {
		goto ev
	}
	K = d2
ew:
	zI = m.G1
	if base.B2i32(zI == 0)|base.B2i32(c == 43) != 0 {
		goto ex
	}
	I = d1
ey:
	zL = m.G1
	if zL != 0 {
		goto ez
	}
	g7 = base.B2i32(I&1 == 0)
eA:
	zM = m.G1
	if zM == 0 {
		goto eB
	}
	d3 = g7
eC:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(c == 44) != 0 {
		goto eD
	}
	d4 = d3
eE:
	zT = m.G1
	if zT == 0 {
		goto eF
	}
	d5 = d4
eG:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(c == 45) != 0 {
		goto eH
	}
	b3 = d5
eI:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(c == 46) != 0 {
		goto eJ
	}
	d6 = I
eK:
	z0 = m.G1
	if z0 == 0 {
		goto eL
	}
	d7 = b3
	b4 = d6
v:
	z1 = m.G1
	if z1 != 0 {
		goto eM
	}
	mC = base.B2i32(0 <= b4)
	if 0 <= b4 {
		b6 = ax
		b7 = d7
		g9 = af
		b8 = mC
		goto w
	}
	mD = mC
	mE = ax
eN:
	d8 = mD
	b5 = mE
eO:
	z2 = m.G1
	if z2 == 0 {
		goto eP
	}
	d9 = ax
eQ:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(c == 47) != 0 {
		goto eR
	}
	g8 = af
eS:
	z6 = m.G1
	if z6 == 0 {
		goto eT
	}
	b6 = d9
	b7 = b5
	g9 = g8
	b8 = d8
w:
	z7 = m.G1
	if z7 != 0 {
		goto eU
	}
	ea = base.B2i32(K&W&1 == 0)
eV:
	z8 = m.G1
	if z8 == 0 {
		goto eW
	}
	eb = ea
eX:
	Ac = m.G1
	if Ac == 0 {
		goto eY
	}
	ed = b6
	hc = K
eZ:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(c == 48) != 0 {
		goto e0
	}
	hi = ed
e1:
	AR = m.G1
	if AR == 0 {
		x = hi
		goto b
	}
	hj = hi
	hk = hc
e2:
	AS = m.G1
	if AS == 0 {
		goto e3
	}
	mU = L
	mV = hk
	mW = W
	mX = b8
e4:
	mY = mU
	hm = hj
	hn = b7
	mZ = mV
	ho = eb
	an = mW
	ay = mX
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AU = m.G1
	if AU == 0 {
		goto e6
	}
	aL = mY
	az = hm
	aW = mZ
e7:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 49) != 0 {
		goto e8
	}
	R = ho
e9:
	A0 = m.G1
	if A0 != 0 {
		goto fa
	}
	hq = base.B2i32(R&1 == 0)
fb:
	A1 = m.G1
	if A1 == 0 {
		goto fc
	}
	eg = hq
fd:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(c == 50) != 0 {
		goto fe
	}
	eh = eg
ff:
	A7 = m.G1
	if A7 == 0 {
		goto fg
	}
	ei = eh
fh:
	A8 = m.G1
	if base.B2i32(A8 == 0)|base.B2i32(c == 51) != 0 {
		goto fi
	}
	ej = ei
fj:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(c == 52) != 0 {
		goto fk
	}
	ca = R
fl:
	Be = m.G1
	if Be != 0 {
		goto fm
	}
	Bf = base.B2i32(ca == 0)
	if ca == 0 {
		x = az
		goto b
	}
	m6 = Bf
	m7 = int32(uint32(ca) >> 31)
fn:
	hr = m6
	hs = m7
x:
	Bg = m.G1
	if Bg != 0 {
		goto fo
	}
	m8 = aW
fp:
	ek = m8
	ht = hr
	cb = hs
fq:
	Bh = m.G1
	if Bh == 0 {
		goto fr
	}
	na = aL
	nb = aW
	nc = an
	nd = ay
fs:
	Bi = m.G1
	if Bi == 0 {
		x = ek
		goto b
	}
	hu = na
	hv = ek
	hw = ht
	en = nb
	hx = cb
	eo = nc
	hy = nd
ft:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(c == 53) != 0 {
		goto fu
	}
	hz = hv
fv:
	Bm = m.G1
	if Bm == 0 {
		x = hz
		goto b
	}
	ne = hu
	nf = hz
	hA = hw
	hB = en
	hC = hx
	hD = eo
	aX = hy
fw:
	Bn = m.G1
	if Bn == 0 {
		goto fx
	}
	eq = ne
	er = nf
fy:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(c == 54) != 0 {
		goto fz
	}
fA:
	Bt = m.G1
	if Bt == 0 {
		goto fB
	}
	nk = eq
	nl = er
	hF = hA
	hG = hB
	aY = hC
	hH = hD
	hI = aX
fC:
	Bu = m.G1
	if Bu == 0 {
		goto fD
	}
	et = nk
	eu = nl
fE:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(c == 55) != 0 {
		goto fF
	}
fG:
	BA = m.G1
	if BA == 0 {
		goto fH
	}
	hK = et
	nq = eu
	nr = hF
	ns = hG
	nt = aY
	nu = hH
	nv = hI
fI:
	BB = m.G1
	if BB == 0 {
		goto fJ
	}
	ew = nq
fK:
	BH = m.G1
	if base.B2i32(BH == 0)|base.B2i32(c == 56) != 0 {
		goto fL
	}
	nE = ew
fM:
	x = nE
b:
	Cg = m.G1
	if Cg == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 72
	nZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	n1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	Cq = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	Cr = *(*int64)(unsafe.Add(a, uint32(aa)+40))
	Cv = *(*float64)(unsafe.Add(a, uint32(aa)+48))
	Cs = *(*int64)(unsafe.Add(a, uint32(aa)+56))
	Cw = *(*float64)(unsafe.Add(a, uint32(aa)+64))
	n7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = n0
	ie = n7
	br = n2
	ig = n1
	ih = n3
	ii = n4
	ij = n5
	ik = n6
	X = Cq
	Y = Cr
	Z = Cs
	aB = Cv
	ap = Cw
	goto af
a:
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = k
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl + 4
	Cm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(ag)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(ag)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(ag)+64)) = q
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 72
	m.StepsLeft = b
	return 0
ag:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	c = oe
	goto ah
ai:
	og = m.G0
	il = og - 272
	m.G0 = il
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+1)))
	if oh&4064 != 0 {
		goto fO
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	eB = oi
fP:
	im = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	in = 1
	io = *(*int32)(unsafe.Add(a, uint32(eB)))
	ip = io & in
	ci = ip
	cj = base.B2i32(ip == 0)
	aZ = im & in
	a3 = im
	a4 = io
	r = il
	goto aj
fO:
	eB = ab + 16
	goto fP
ak:
	if cj != 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = cj
		y = aZ
		O = a3
		S = a4
		goto q
	}
	iq = base.B2i32(aZ == 0)
	if aZ == 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = iq
		y = aZ
		O = a3
		S = a4
		goto q
	}
	ok = m.G0
	ir = 16
	eC = ok - ir
	m.G0 = eC
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = is
	ol = *(*int32)(unsafe.Add(a, uint32(is+8)))
	m.StepsLeft = b - 1
	om = Fn8588(m, ol)
	a = m.M
	b = m.StepsLeft
	m.G0 = eC + ir
	ck = base.B2i32(om != 0)
	eD = iq
	goto al
am:
	if ck != 0 {
		iE = ck
		iF = eD
		goto aq
	}
	oo = m.G0
	eE = oo - 16
	m.G0 = eE
	it = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = it
	op = *(*int32)(unsafe.Add(a, uint32(it+8)))
	m.StepsLeft = b - 1
	iu = Fn8605(m, op)
	a = m.M
	b = m.StepsLeft
	if iu != 0 {
		goto fQ
	}
	cl = 0
fR:
	m.G0 = eE + 16
	iv = 0
	iw = base.B2i32(cl&1 == iv)
	if iw == iv {
		goto fS
	}
	m.StepsLeft = b - 1
	os = Fn7945(m, cl)
	a = m.M
	b = m.StepsLeft
	ix = os
fT:
	cm = ix
	eF = iw
	goto an
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(iu+8)))
	or = *(*int32)(unsafe.Add(a, uint32(oq+32)))
	cl = or
	goto fR
fS:
	ix = cl<<8 | 14
	goto fT
ao:
	bs = 0
	ou = m.G1
	if ou == 2 {
		goto fU
	}
	cn = ab
	eG = cm
	eH = bs
	eI = bs
	eJ = bs
	iz = bs
fV:
	oF = m.G1
	if oF == 2 {
		goto fW
	}
	iA = bs
fX:
	oM = m.G1
	if oM == 0 {
		goto fY
	}
	eK = iz
fZ:
	oO = m.G1
	iB = 0
	if base.B2i32(oO == iB)|base.B2i32(iA == iB) != 0 {
		goto f0
	}
	iC = cn
f1:
	oR = m.G1
	if oR == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o1 = m.G1
	if o1 == 1 {
		d = ab
		e = cm
		f = br
		g = eF
		h = aZ
		i = a3
		j = a4
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 0
		goto a
	}
	eL = iD
	goto ap
fU:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 24
	oy = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(a5)))
	oA = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	cn = oz
	eG = oA
	eH = oB
	eI = oC
	eJ = oD
	iz = oE
	goto fV
f3:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cn
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = eK
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 24
	iD = 0
	goto y
fW:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 4
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	iA = oL
	goto fX
fY:
	m.StepsLeft = b - 1
	oN = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	eK = oN
	goto fZ
f0:
	m.StepsLeft = b - 1
	oP = Fn3843(m, cn, eG, eH, eI, eJ, eK)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto f3
	}
	iC = oP
	goto f1
f2:
	iD = iC
	goto y
ar:
	co = 1
	iG = a3 >> (uint(co) % 32)
	iH = a4 >> (uint(co) % 32)
	o4 = base.B2i32(ab == 0)
	if ab == 0 {
		eN = co
		eO = o4
		goto z
	}
	eM = ab & 3
	if eM != 0 {
		eN = co
		eO = eM
		goto z
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	eN = int32(uint32(o5^-1) >> 31)
	eO = eM
z:
	iI = eN + iG
	iJ = base.B2i32(iH < iI)
	if iJ != 0 {
		iK = iJ
		iL = 2
		iM = eO
		iN = iG
		iO = iH - 1
		iP = iI
		goto as
	}
	x = 2
	goto b
au:
	if 0 <= ai^aq {
		goto f4
	}
	o8 = base.I32_div_s(ai+aq, int32(2))
	eS = o8
f5:
	iS = 1
	aH = eS
	ar = eS<<(uint(iS)%32) | iS
	aN = eP
	goto av
f4:
	o7 = base.I32_div_s(aq-ai, int32(2))
	eS = ai + o7
	goto f5
aw:
	m.StepsLeft = b - 1
	pa = Fn8777(m, ar)
	a = m.M
	b = m.StepsLeft
	iT = 1
	pb = m.G1
	if pb == iT {
		d = aH
		e = ar
		f = eQ
		g = aN
		h = eR
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = iT
		goto a
	}
	N = pa
	goto ax
ay:
	eT = eQ
	goto az
aA:
	if eT == 0 {
		goto f6
	}
	iU = base.B2i32(N != 6)
	if iU == 0 {
		goto f7
	}
	iV = 0
	iW = base.B2i32(4 <= uint32(N))
	if iW == iV {
		eU = iW
		eV = iV
		goto p
	}
	pf = *(*int32)(unsafe.Add(a, _consts[79]))
	cp = pf
	goto aB
f6:
	pe = base.B2i32(N == 1)
	if N == 1 {
		x = ar
		goto b
	}
	eU = pe
	eV = int32(uint32(N) >> 31)
	goto p
f7:
	ct = ar
	eW = iU
	bu = 1
	goto aO
aC:
	m.StepsLeft = b - 1
	ph = Fn6075(m, N, cp)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = aH
		e = ar
		f = cp
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 2
		goto a
	}
	cq = ph
	goto aD
aE:
	pk = base.B2i32(cq == 0)
	if cq == 0 {
		lO = aH
		lP = ar
		gy = pk
		gz = aN
		aS = N
		gA = ai
		gB = aq
		hT = X
		hU = Y
		hV = Z
		h6 = aB
		h7 = ap
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	cr = r + 16
	goto aF
aG:
	iX = 1
	m.StepsLeft = b - 1
	pm = Fn8625(m, N, 135, iX, cr)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == iX {
		d = aH
		e = ar
		f = cr
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 3
		goto a
	}
	cs = pm
	goto aH
aI:
	iY = 1
	m.StepsLeft = b - 1
	pp = Fn3263(m, cs, N, iY)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == iY {
		d = aH
		e = ar
		f = cs
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 4
		goto a
	}
	bt = pp
	goto aJ
aK:
	iZ = cs
	i0 = bt
	goto aL
aM:
	i1 = ar
	goto aN
aP:
	if bu != 0 {
		goto f8
	}
	cu = aH
f9:
	cv = cu + 1
	if bu != 0 {
		goto ga
	}
	bv = aq
gb:
	i2 = base.B2i32(cv < bv)
	if cv < bv {
		iQ = i2
		eP = ct
		eQ = eW
		iR = cv
		eR = bu
		ai = cu
		aq = bv
		goto at
	}
	i3 = i2
	i4 = cv
	i5 = cu
	i6 = bv
	goto aQ
f8:
	cu = ai
	goto f9
ga:
	bv = aH
	goto gb
aR:
	eY = eX
	goto aS
aT:
	if eY != 0 {
		goto A
	}
	if S&3 != 0 {
		goto A
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(S)))
	py = base.B2i32(i7&31 == 4)
	if i7&31 == 4 {
		jb = py
		goto gc
	}
A:
	pz = base.B2i32(O == 0)
	if O == 0 {
		G = ac
		at = a7
		bC = pz
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i8 = O & 3
	if i8 != 0 {
		G = ac
		at = a7
		bC = i8
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ja = base.B2i32(i9&31 != 4)
	if i9&31 != 4 {
		G = ac
		at = a7
		bC = ja
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	jb = ja
gc:
	bw = base.B2i32(S == 2)
	bx = jb
	ez = math.Float64frombits(uint64(0xfff0000000000000))
	goto aU
aV:
	jc = pA
	goto aW
aX:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(c == 5) != 0 {
		goto gd
	}
	eZ = bw
ge:
	p5 = m.G1
	if p5 != 0 {
		goto gf
	}
	ji = eZ + 12
	Cx = *(*float64)(unsafe.Add(a, uint32(ji)))
	jj = ji
	nS = Cx
gg:
	jk = jj
	bq = nS
	goto aY
gd:
	pC = m.G1
	if pC == 2 {
		goto gh
	}
	cw = S
gi:
	pJ = m.G1
	pK = m.G1
	if pK == 2 {
		goto gj
	}
	jd = 0
gk:
	if base.B2i32(pJ == 0)|base.B2i32(jd == 0) != 0 {
		goto gl
	}
	jf = cw
gm:
	pT = m.G1
	if pT == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p4 = m.G1
	if p4 == 1 {
		d = ac
		e = bw
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = ez
		q = ap
		k = 5
		goto a
	}
	eZ = jh
	goto ge
gh:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	cw = pI
	goto gi
gp:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	jg = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + jg
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = cw
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + jg
	jh = 0
	goto B
gj:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	jd = pQ
	goto gk
gl:
	je = 1
	m.StepsLeft = b - 1
	pR = Fn6111(m, cw, je)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == je {
		goto gp
	}
	jf = pR
	goto gm
gn:
	jh = jf
	goto B
gf:
	jj = eZ
	nS = ez
	goto gg
aZ:
	by = base.B2i32(O == 2)
	eA = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a0
a1:
	jl = p7
	goto a2
a3:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(c == 6) != 0 {
		goto gq
	}
	e0 = by
gr:
	qC = m.G1
	if qC != 0 {
		goto gs
	}
	jr = e0 + 12
	Cy = *(*float64)(unsafe.Add(a, uint32(jr)))
	js = jr
	nT = Cy
gt:
	jt = js
	aC = nT
	goto a4
gq:
	p9 = m.G1
	if p9 == 2 {
		goto gu
	}
	cx = O
gv:
	qg = m.G1
	qh = m.G1
	if qh == 2 {
		goto gw
	}
	jm = 0
gx:
	if base.B2i32(qg == 0)|base.B2i32(jm == 0) != 0 {
		goto gy
	}
	jo = cx
gz:
	qq = m.G1
	if qq == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qB = m.G1
	if qB == 1 {
		d = ac
		e = by
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = eA
		k = 6
		goto a
	}
	e0 = jq
	goto gr
gu:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 4
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	cx = qf
	goto gv
gB:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + jp
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = cx
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + jp
	jq = 0
	goto C
gw:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	jm = qn
	goto gx
gy:
	jn = 1
	m.StepsLeft = b - 1
	qo = Fn6111(m, cx, jn)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == jn {
		goto gB
	}
	jo = qo
	goto gz
gA:
	jq = jo
	goto C
gs:
	js = e0
	nT = eA
	goto gt
a5:
	qE = m.G0
	ju = 16
	e1 = qE - ju
	m.G0 = e1
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = jv
	qF = *(*int32)(unsafe.Add(a, uint32(jv+8)))
	m.StepsLeft = b - 1
	qG = Fn8588(m, qF)
	a = m.M
	b = m.StepsLeft
	m.G0 = e1 + ju
	cy = base.B2i32(qG != 0)
	goto a6
a7:
	if cy != 0 {
		jG = cy
		aO = bx
		goto bb
	}
	qI = m.G0
	e2 = qI - 16
	m.G0 = e2
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = jw
	qJ = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	m.StepsLeft = b - 1
	jx = Fn8605(m, qJ)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		goto gC
	}
	cz = 0
gD:
	m.G0 = e2 + 16
	jy = 0
	jz = base.B2i32(cz&1 == jy)
	if jz == jy {
		goto gE
	}
	m.StepsLeft = b - 1
	qM = Fn7945(m, cz)
	a = m.M
	b = m.StepsLeft
	jA = qM
gF:
	cA = jA
	e3 = jz
	goto a8
gC:
	qK = *(*int32)(unsafe.Add(a, uint32(jx+8)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK+32)))
	cz = qL
	goto gD
gE:
	jA = cz<<8 | 14
	goto gF
a9:
	bz = 0
	qO = m.G1
	if qO == 2 {
		goto gG
	}
	cB = ac
	e4 = cA
	e5 = bz
	e6 = bz
	e7 = bz
	jB = bz
gH:
	qZ = m.G1
	if qZ == 2 {
		goto gI
	}
	jC = bz
gJ:
	q6 = m.G1
	if q6 == 0 {
		goto gK
	}
	e8 = jB
gL:
	q8 = m.G1
	jD = 0
	if base.B2i32(q8 == jD)|base.B2i32(jC == jD) != 0 {
		goto gM
	}
	jE = cB
gN:
	rb = m.G1
	if rb == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rl = m.G1
	if rl == 1 {
		d = ac
		e = cA
		f = ad
		g = e3
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = aC
		k = 7
		goto a
	}
	e9 = jF
	goto ba
gG:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 24
	qS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(a8)))
	qU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	cB = qT
	e4 = qU
	e5 = qV
	e6 = qW
	e7 = qX
	jB = qY
	goto gH
gP:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = 0
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e7
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = e8
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 24
	jF = 0
	goto D
gI:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	jC = q5
	goto gJ
gK:
	m.StepsLeft = b - 1
	q7 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	e8 = q7
	goto gL
gM:
	m.StepsLeft = b - 1
	q9 = Fn3843(m, cB, e4, e5, e6, e7, e8)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto gP
	}
	jE = q9
	goto gN
gO:
	jF = jE
	goto D
bc:
	nF = base.I64_reinterpret_f64(bq) & 9223372036854775807
	if base.F64_lt(bq, float64(0)) != 0 {
		goto gQ
	}
	ey = nF
gR:
	nG = base.I64_reinterpret_f64(aC) & 9223372036854775807
	if base.F64_lt(aC, float64(0)) != 0 {
		goto gS
	}
	nH = nG
gT:
	nI = 1
	if ac == 0 {
		hS = nI
		goto E
	}
	if ac&3 != 0 {
		hS = nI
		goto E
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ac)))
	hS = base.I64_extend_i32_u(base.B2i32(0 <= ro))
E:
	nJ = hS + nH
	jH = base.B2i32(ey < nJ)
	if jH == 0 {
		goto gU
	}
	jI = jH
	jJ = 2
	nK = ey - 1
	nL = ey
	nM = nJ
	goto bd
gQ:
	ey = 0 - nF
	goto gR
gS:
	nH = 0 - nG
	goto gT
gU:
	x = 2
	goto b
bf:
	if 0 <= ah^ao {
		goto gV
	}
	Cu = base.I64_div_s(ah+ao, int64(2))
	bp = Cu
gW:
	rq = base.B2i32(bp < 0)
	if bp < 0 {
		goto gX
	}
	nO = bp
gY:
	cE = rq
	aD = cC
	aA = bp
	aG = base.F64_reinterpret_i64(nO)
	goto bg
gV:
	Ct = base.I64_div_s(ao-ah, int64(2))
	bp = ah + Ct
	goto gW
gX:
	nO = int64(-9223372036854775807-1) - bp
	goto gY
bh:
	cF = 0
	rs = m.G1
	if rs == 2 {
		goto gZ
	}
	h5 = aG
	jM = cF
	jN = cF
	jO = cF
g0:
	rA = m.G1
	if rA == 2 {
		goto g1
	}
	fa = cF
g2:
	rH = m.G1
	if rH == 0 {
		goto g3
	}
	cH = jM
	cI = jN
	fc = jO
g4:
	rK = m.G1
	jQ = 0
	if base.B2i32(rK == jQ)|base.B2i32(fa == jQ) != 0 {
		goto g5
	}
	aP = cH
g6:
	rN = m.G1
	if rN == 0 {
		goto g7
	}
	fd = cI
g8:
	rO = m.G1
	if rO == 0 {
		goto g9
	}
ha:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fa == 1) != 0 {
		goto hb
	}
e:
	rS = m.G1
	if rS == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	r2 = m.G1
	if r2 == 1 {
		d = cE
		e = cC
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 8
		goto a
	}
	as = jV
	goto bi
gZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 20
	rw = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(rw)))
	Cz = *(*float64)(unsafe.Add(a, uint32(cG)))
	rx = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	rz = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	h5 = Cz
	jM = rz
	jN = rx
	jO = ry
	goto g0
G:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = jU
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*float64)(unsafe.Add(a, uint32(cJ))) = h5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = jS
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = jT
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fc
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 20
	jV = 0
	goto F
g1:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	fa = rG
	goto g2
g3:
	rI = m.G0
	fb = rI - 16
	m.G0 = fb
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = jP
	rJ = *(*int32)(unsafe.Add(a, _consts[80]))
	cH = jP
	cI = rJ
	fc = fb
	goto g4
g5:
	m.StepsLeft = b - 1
	rL = Fn4462(m, cH, cI, 4, 20)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		jS = cH
		jT = cI
		jU = 0
		goto G
	}
	aP = rL
	goto g6
g7:
	*(*float64)(unsafe.Add(a, uint32(aP+12))) = h5
	fd = base.B2i32(aP == 0)
	goto g8
g9:
	if fd != 0 {
		goto e
	}
	if aP&3 != 0 {
		goto e
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if rP&8 != 0 {
		goto e
	}
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn8431(m, aP)
	a = m.M
	b = m.StepsLeft
	jR = 1
	rR = m.G1
	if rR == jR {
		jS = aP
		jT = fd
		jU = jR
		goto G
	}
	goto e
hc:
	m.G0 = fc + 16
	jV = aP
	goto F
bj:
	m.StepsLeft = b - 1
	r4 = Fn8777(m, as)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		d = cE
		e = as
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 9
		goto a
	}
	P = r4
	goto bk
bl:
	fe = cE
	goto bm
bn:
	if fe == 0 {
		goto hd
	}
	jW = base.B2i32(P != 6)
	if jW == 0 {
		goto he
	}
	jX = 0
	jY = base.B2i32(4 <= uint32(P))
	if jY == jX {
		ff = jY
		fg = jX
		goto r
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[79]))
	cK = r9
	goto bo
hd:
	r8 = base.B2i32(P == 1)
	if P == 1 {
		x = as
		goto b
	}
	ff = r8
	fg = int32(uint32(P) >> 31)
	goto r
he:
	j4 = jW
	cO = as
	bB = 1
	goto bB
bp:
	m.StepsLeft = b - 1
	sb = Fn6075(m, P, cK)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		d = cK
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 10
		goto a
	}
	cL = sb
	goto bq
br:
	se = base.B2i32(cL == 0)
	if cL == 0 {
		lT = se
		lU = as
		gF = ad
		gG = aO
		gH = y
		aT = P
		gI = aD
		hW = ah
		hX = aA
		hY = ao
		h8 = aG
		h9 = aC
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r)+256)) = 1
	cM = r + 256
	goto bs
bt:
	jZ = 1
	m.StepsLeft = b - 1
	sg = Fn8625(m, P, 135, jZ, cM)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == jZ {
		d = cM
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 11
		goto a
	}
	cN = sg
	goto bu
bv:
	j0 = 1
	m.StepsLeft = b - 1
	sj = Fn3263(m, cN, P, j0)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == j0 {
		d = cN
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 12
		goto a
	}
	bA = sj
	goto bw
bx:
	j1 = cN
	j2 = bA
	goto by
bz:
	j3 = as
	goto bA
bC:
	if bB != 0 {
		goto hf
	}
	cg = ao
hg:
	if bB != 0 {
		goto hh
	}
	ch = aA
hi:
	j5 = base.B2i32(ch+1 < cg)
	if ch+1 < cg {
		jK = j5
		cC = cO
		cD = bB
		jL = aD
		ah = ch
		nN = aA
		ao = cg
		nU = aG
		goto be
	}
	j6 = j5
	nP = ch
	nQ = cg
	goto bD
hf:
	cg = aA
	goto hg
hh:
	ch = ah
	goto hi
bE:
	if at != 0 {
		aQ = ad
		bF = bC
		goto n
	}
	fh = A & 2
	if A == 0 {
		goto H
	}
	if fh != 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(A)))
	sr = base.B2i32(j7&31 == 10)
	if j7&31 == 10 {
		aQ = sr
		bF = fh
		goto n
	}
H:
	ss = *(*int32)(unsafe.Add(a, _consts[81]))
	bD = ss
	ba = fh
	goto bF
bG:
	j8 = st
	goto bH
bI:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(c == 13) != 0 {
		goto hj
	}
	fi = bD
hk:
	sx = m.G1
	if sx == 0 {
		goto hl
	}
hm:
	cP = fi
	goto bJ
hj:
	m.StepsLeft = b - 1
	sv = Fn7939(m, 16938907, 8)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		d = G
		e = at
		f = bD
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 13
		goto a
	}
	fi = sv
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[81])) = fi
	goto hm
bK:
	fj = 0
	sz = m.G1
	if sz == 2 {
		goto hn
	}
	cR = A
	fk = cP
	fl = fj
	fm = fj
ho:
	sI = m.G1
	sJ = m.G1
	if sJ == 2 {
		goto hp
	}
	j9 = fj
hq:
	if base.B2i32(sI == 0)|base.B2i32(j9 == 0) != 0 {
		goto hr
	}
	kb = cR
hs:
	sS = m.G1
	if sS == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	s2 = m.G1
	if s2 == 1 {
		d = G
		e = at
		f = cP
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 14
		goto a
	}
	bE = kc
	goto bL
hn:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 16
	sD = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	sF = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = sE
	fk = sF
	fl = sG
	fm = sH
	goto ho
hu:
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = ka
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 4
	sY = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fm
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 16
	kc = 0
	goto I
hp:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	j9 = sP
	goto hq
hr:
	ka = 0
	m.StepsLeft = b - 1
	sQ = Fn8637(m, cR, fk, fl, fm, 10, ka)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		goto hu
	}
	kb = sQ
	goto hs
ht:
	kc = kb
	goto I
bM:
	if 10 < uint32(bE) {
		aQ = bE
		bF = ba
		goto n
	}
	fn = int32(1) << (uint(bE) % 32) & 1029
	if fn != 0 {
		aI = G
		kC = at
		aJ = fn
		bf = ba
		goto cc
	}
	kd = fn
	goto bN
bO:
	if y != 0 {
		bc = aQ
		bH = bF
		goto o
	}
	if z == 0 {
		goto J
	}
	if z&2 != 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(z)))
	s5 = base.B2i32(ke&31 == 10)
	if ke&31 == 10 {
		bc = aQ
		bH = s5
		goto o
	}
J:
	s6 = *(*int32)(unsafe.Add(a, _consts[81]))
	bG = s6
	goto bP
bQ:
	kf = s7
	goto bR
bS:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(c == 15) != 0 {
		goto hv
	}
	fo = bG
hw:
	tb = m.G1
	if tb == 0 {
		goto hx
	}
hy:
	cT = fo
	goto bT
hv:
	m.StepsLeft = b - 1
	s9 = Fn7939(m, 16938907, 8)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		d = G
		e = at
		f = aQ
		g = bG
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 15
		goto a
	}
	fo = s9
	goto hw
hx:
	*(*int32)(unsafe.Add(a, _consts[81])) = fo
	goto hy
bU:
	fp = 0
	td = m.G1
	if td == 2 {
		goto hz
	}
	cV = z
	fq = cT
	fr = fp
	fs = fp
hA:
	tm = m.G1
	tn = m.G1
	if tn == 2 {
		goto hB
	}
	kg = fp
hC:
	if base.B2i32(tm == 0)|base.B2i32(kg == 0) != 0 {
		goto hD
	}
	ki = cV
hE:
	tw = m.G1
	if tw == 0 {
		goto hF
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	tG = m.G1
	if tG == 1 {
		d = G
		e = at
		f = aQ
		g = cT
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 16
		goto a
	}
	bb = kj
	goto bV
hz:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 16
	th = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(cU)))
	tj = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = ti
	fq = tj
	fr = tk
	fs = tl
	goto hA
hG:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = kh
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 4
	tC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fs
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 16
	kj = 0
	goto K
hB:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 4
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	kg = tt
	goto hC
hD:
	kh = 0
	m.StepsLeft = b - 1
	tu = Fn8637(m, cV, fq, fr, fs, 10, kh)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto hG
	}
	ki = tu
	goto hE
hF:
	kj = ki
	goto K
bW:
	ft = base.B2i32(10 < uint32(bb))
	if 10 < uint32(bb) {
		bc = ft
		bH = bb
		goto o
	}
	fu = int32(1) << (uint(bb) % 32) & 1029
	if fu != 0 {
		fL = G
		c3 = at
		fM = ft
		fN = fu
		goto b9
	}
	kk = ft
	kl = fu
	goto bX
bY:
	tJ = m.G0
	km = 16
	fv = tJ - km
	m.G0 = fv
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = kn
	tK = *(*int32)(unsafe.Add(a, uint32(kn+8)))
	m.StepsLeft = b - 1
	tL = Fn8588(m, tK)
	a = m.M
	b = m.StepsLeft
	m.G0 = fv + km
	cX = base.B2i32(tL != 0)
	goto bZ
b0:
	if cX != 0 {
		ky = cX
		kz = bH
		goto b4
	}
	tN = m.G0
	fw = tN - 16
	m.G0 = fw
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = ko
	tO = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	m.StepsLeft = b - 1
	kp = Fn8605(m, tO)
	a = m.M
	b = m.StepsLeft
	if kp != 0 {
		goto hH
	}
	cY = 0
hI:
	m.G0 = fw + 16
	kq = 0
	kr = base.B2i32(cY&1 == kq)
	if kr == kq {
		goto hJ
	}
	m.StepsLeft = b - 1
	tR = Fn7945(m, cY)
	a = m.M
	b = m.StepsLeft
	ks = tR
hK:
	cZ = ks
	fx = kr
	goto b1
hH:
	tP = *(*int32)(unsafe.Add(a, uint32(kp+8)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP+32)))
	cY = tQ
	goto hI
hJ:
	ks = cY<<8 | 14
	goto hK
b2:
	bI = 0
	tT = m.G1
	if tT == 2 {
		goto hL
	}
	c0 = G
	fy = cZ
	fz = bI
	fA = bI
	fB = bI
	kt = bI
hM:
	t4 = m.G1
	if t4 == 2 {
		goto hN
	}
	ku = bI
hO:
	ub = m.G1
	if ub == 0 {
		goto hP
	}
	fC = kt
hQ:
	ud = m.G1
	kv = 0
	if base.B2i32(ud == kv)|base.B2i32(ku == kv) != 0 {
		goto hR
	}
	kw = c0
hS:
	ug = m.G1
	if ug == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	uq = m.G1
	if uq == 1 {
		d = G
		e = cZ
		f = bc
		g = fx
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 17
		goto a
	}
	fD = kx
	goto b3
hL:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 24
	tX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(tX)))
	tY = *(*int32)(unsafe.Add(a, uint32(bd)))
	tZ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	t2 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	t3 = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	c0 = tY
	fy = tZ
	fz = t0
	fA = t1
	fB = t2
	kt = t3
	goto hM
hU:
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = 0
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 4
	um = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c0
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = fC
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 24
	kx = 0
	goto L
hN:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ku = ua
	goto hO
hP:
	m.StepsLeft = b - 1
	uc = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	fC = uc
	goto hQ
hR:
	m.StepsLeft = b - 1
	ue = Fn3843(m, c0, fy, fz, fA, fB, fC)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		goto hU
	}
	kw = ue
	goto hS
hT:
	kx = kw
	goto L
b5:
	c1 = 0
	ut = base.B2i32(G == c1)
	if G == c1 {
		fF = G
		fG = c1
		fH = ut
		goto M
	}
	fE = G & 3
	if fE != 0 {
		fF = G
		fG = c1
		fH = fE
		goto M
	}
	kA = *(*int32)(unsafe.Add(a, uint32(G)))
	fF = kA
	fG = int32(uint32(kA) >> 31)
	fH = fE
M:
	fI = fF
	c2 = fG
	fJ = fH
	goto b6
b7:
	m.StepsLeft = b - 1
	uv = Fn6863(m, A, z, c2)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		d = fI
		e = c2
		f = bc
		g = fJ
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 18
		goto a
	}
	fK = uv
	goto b8
ca:
	if c3 != 0 {
		c9 = fL
		fT = c3
		da = fM
		db = fN
		goto s
	}
	kB = A & 2
	goto cb
cd:
	if A == 0 {
		goto N
	}
	if bf != 0 {
		goto N
	}
	kD = *(*int32)(unsafe.Add(a, uint32(A)))
	uA = base.B2i32(kD&31 == 10)
	if kD&31 == 10 {
		c9 = aI
		fT = uA
		da = aJ
		db = bf
		goto s
	}
N:
	uB = *(*int32)(unsafe.Add(a, _consts[81]))
	bJ = uB
	goto ce
cf:
	kE = uC
	goto cg
ch:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(c == 19) != 0 {
		goto hV
	}
	fO = bJ
hW:
	uG = m.G1
	if uG == 0 {
		goto hX
	}
hY:
	c4 = fO
	goto ci
hV:
	m.StepsLeft = b - 1
	uE = Fn7939(m, 16938907, 8)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		d = aI
		e = bJ
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 19
		goto a
	}
	fO = uE
	goto hW
hX:
	*(*int32)(unsafe.Add(a, _consts[81])) = fO
	goto hY
cj:
	fP = 0
	uI = m.G1
	if uI == 2 {
		goto hZ
	}
	c6 = A
	fQ = c4
	fR = fP
	fS = fP
h0:
	uR = m.G1
	uS = m.G1
	if uS == 2 {
		goto h1
	}
	kF = fP
h2:
	if base.B2i32(uR == 0)|base.B2i32(kF == 0) != 0 {
		goto h3
	}
	kH = c6
h4:
	u1 = m.G1
	if u1 == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	vb = m.G1
	if vb == 1 {
		d = aI
		e = c4
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 20
		goto a
	}
	a0 = kI
	goto ck
hZ:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 16
	uM = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(c5)))
	uO = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = uN
	fQ = uO
	fR = uP
	fS = uQ
	goto h0
h6:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = kG
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = fS
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 16
	kI = 0
	goto O
h1:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	kF = uY
	goto h2
h3:
	kG = 0
	m.StepsLeft = b - 1
	uZ = Fn8637(m, c6, fQ, fR, fS, 10, kG)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto h6
	}
	kH = uZ
	goto h4
h5:
	kI = kH
	goto O
cl:
	c8 = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		al = aI
		bX = a0
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	vd = base.B2i32(a0 == 10)
	if a0 == 10 {
		al = aI
		bX = vd
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kJ = base.B2i32(z == 2)
	if z == 2 {
		T = aI
		kM = kJ
		aj = aJ
		fU = c8
		goto co
	}
	al = aI
	bX = kJ
	aE = aJ
	aF = c8
	aw = y
	V = z
	am = A
	B = s
	C = t
	D = u
	E = v
	F = w
	goto c
cm:
	kK = base.B2i32(z != 2)
	if z != 2 {
		al = c9
		bX = kK
		aE = da
		aF = db
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kL = kK
	goto cn
cp:
	vg = m.G0
	kN = 16
	fV = vg - kN
	m.G0 = fV
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = kO
	vh = *(*int32)(unsafe.Add(a, uint32(kO+8)))
	m.StepsLeft = b - 1
	vi = Fn8588(m, vh)
	a = m.M
	b = m.StepsLeft
	m.G0 = fV + kN
	dc = base.B2i32(base.B2i32(vi != 0) == 0)
	goto cq
cr:
	if dc == 0 {
		goto h7
	}
	vk = m.G0
	fW = vk - 16
	m.G0 = fW
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = kP
	vl = *(*int32)(unsafe.Add(a, uint32(kP+8)))
	m.StepsLeft = b - 1
	kQ = Fn8605(m, vl)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		goto h8
	}
	dd = 0
h9:
	m.G0 = fW + 16
	kR = 0
	kS = base.B2i32(dd&1 == kR)
	if kS == kR {
		goto ia
	}
	m.StepsLeft = b - 1
	vo = Fn7945(m, dd)
	a = m.M
	b = m.StepsLeft
	kT = vo
ib:
	de = kT
	fX = kS
	goto cs
h7:
	kZ = dc
	k0 = fU
	k1 = 3
	goto cv
h8:
	vm = *(*int32)(unsafe.Add(a, uint32(kQ+8)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+32)))
	dd = vn
	goto h9
ia:
	kT = dd<<8 | 14
	goto ib
ct:
	bK = 0
	vq = m.G1
	if vq == 2 {
		goto ic
	}
	df = T
	fY = de
	fZ = bK
	f0 = bK
	f1 = bK
	kU = bK
id:
	vB = m.G1
	if vB == 2 {
		goto ie
	}
	kV = bK
ig:
	vI = m.G1
	if vI == 0 {
		goto ih
	}
	f2 = kU
ii:
	vK = m.G1
	kW = 0
	if base.B2i32(vK == kW)|base.B2i32(kV == kW) != 0 {
		goto ij
	}
	kX = df
ik:
	vN = m.G1
	if vN == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	vX = m.G1
	if vX == 1 {
		d = T
		e = de
		f = aj
		g = fX
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 21
		goto a
	}
	f3 = kY
	goto cu
ic:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 24
	vu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(bg)))
	vw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	vA = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	df = vv
	fY = vw
	fZ = vx
	f0 = vy
	f1 = vz
	kU = vA
	goto id
im:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 4
	vT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = f2
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 24
	kY = 0
	goto P
ie:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	kV = vH
	goto ig
ih:
	m.StepsLeft = b - 1
	vJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	f2 = vJ
	goto ii
ij:
	m.StepsLeft = b - 1
	vL = Fn3843(m, df, fY, fZ, f0, f1, f2)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		goto im
	}
	kX = vL
	goto ik
il:
	kY = kX
	goto P
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+224)) = ae
	bL = r + 224
	goto cy
cz:
	k3 = 1
	m.StepsLeft = b - 1
	v1 = Fn8625(m, U, 43, k3, bL)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == k3 {
		d = T
		e = bL
		f = aj
		g = dg
		h = f4
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 22
		goto a
	}
	H = v1
	goto cA
cB:
	m.StepsLeft = b - 1
	v4 = Fn8777(m, H)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		d = T
		e = bL
		f = aj
		g = dg
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 23
		goto a
	}
	J = v4
	goto cC
cD:
	f5 = dg
	goto cE
cF:
	if f5 == 0 {
		goto in
	}
	k4 = base.B2i32(J != 6)
	if k4 == 0 {
		lf = k4
		dn = ae
		do = H
		goto c1
	}
	v9 = base.B2i32(uint32(J) < 4)
	if uint32(J) < 4 {
		k9 = J
		dm = v9
		goto cS
	}
	wa = *(*int32)(unsafe.Add(a, _consts[79]))
	dh = wa
	goto cG
in:
	v8 = base.B2i32(J != 1)
	if J != 1 {
		bN = J
		dl = v8
		goto t
	}
	x = H
	goto b
cH:
	m.StepsLeft = b - 1
	wc = Fn6075(m, J, dh)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		d = T
		e = J
		f = aj
		g = dh
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 24
		goto a
	}
	di = wc
	goto cI
cJ:
	wf = base.B2i32(di == 0)
	if di == 0 {
		lZ = T
		aU = J
		gK = aj
		gL = wf
		gM = H
		l1 = ae
		gN = U
		hZ = s
		h0 = t
		h1 = u
		ia = v
		ib = w
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = 1
	dj = r + 208
	goto cK
cL:
	k5 = 1
	m.StepsLeft = b - 1
	wh = Fn8625(m, J, 135, k5, dj)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == k5 {
		d = T
		e = J
		f = aj
		g = dj
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 25
		goto a
	}
	bM = wh
	goto cM
cN:
	k6 = 1
	m.StepsLeft = b - 1
	wk = Fn3263(m, bM, J, k6)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == k6 {
		d = T
		e = J
		f = aj
		g = bM
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 26
		goto a
	}
	dk = wk
	goto cO
cP:
	if dk != 0 {
		bN = dk
		dl = bM
		goto t
	}
	x = H
	goto b
cQ:
	k7 = base.B2i32(bN < 0)
	if bN < 0 {
		lb = k7
		lc = dl
		ld = ae
		goto cY
	}
	k8 = k7
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = 5
	bO = r + 176
	goto cU
cV:
	la = 1
	m.StepsLeft = b - 1
	wq = Fn8625(m, ae, 42, la, bO)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == la {
		d = T
		e = bO
		f = aj
		g = dm
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 27
		goto a
	}
	f6 = wq
	goto cW
cX:
	k2 = bO
	dg = dm
	f4 = H
	ae = f6
	U = H
	goto cw
cZ:
	le = lb
	goto c0
c2:
	dp = lf
	goto c3
c4:
	if dp != 0 {
		gs = T
		gt = do
		gu = aj
		gv = dp
		dB = H
		gw = dn
		dC = U
		goto dB
	}
	ww = m.G0
	lg = 16
	f7 = ww - lg
	m.G0 = f7
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = lh
	wx = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	m.StepsLeft = b - 1
	wy = Fn8588(m, wx)
	a = m.M
	b = m.StepsLeft
	m.G0 = f7 + lg
	dq = base.B2i32(wy != 0)
	goto c5
c6:
	if dq != 0 {
		gg = do
		ls = dq
		goto da
	}
	wA = m.G0
	f8 = wA - 16
	m.G0 = f8
	li = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = li
	wB = *(*int32)(unsafe.Add(a, uint32(li+8)))
	m.StepsLeft = b - 1
	lj = Fn8605(m, wB)
	a = m.M
	b = m.StepsLeft
	if lj != 0 {
		goto io
	}
	dr = 0
ip:
	m.G0 = f8 + 16
	lk = 0
	ll = base.B2i32(dr&1 == lk)
	if ll == lk {
		goto iq
	}
	m.StepsLeft = b - 1
	wE = Fn7945(m, dr)
	a = m.M
	b = m.StepsLeft
	lm = wE
ir:
	ds = lm
	f9 = ll
	goto c7
io:
	wC = *(*int32)(unsafe.Add(a, uint32(lj+8)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC+32)))
	dr = wD
	goto ip
iq:
	lm = dr<<8 | 14
	goto ir
c8:
	bP = 0
	wG = m.G1
	if wG == 2 {
		goto is
	}
	dt = T
	ga = ds
	gb = bP
	gc = bP
	gd = bP
	ln = bP
it:
	wR = m.G1
	if wR == 2 {
		goto iu
	}
	lo = bP
iv:
	wY = m.G1
	if wY == 0 {
		goto iw
	}
	ge = ln
ix:
	w0 = m.G1
	lp = 0
	if base.B2i32(w0 == lp)|base.B2i32(lo == lp) != 0 {
		goto iy
	}
	lq = dt
iz:
	w3 = m.G1
	if w3 == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xd = m.G1
	if xd == 1 {
		d = T
		e = ds
		f = aj
		g = f9
		h = H
		i = dn
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 28
		goto a
	}
	gf = lr
	goto c9
is:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 24
	wK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = *(*int32)(unsafe.Add(a, uint32(bi)))
	wM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	wN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	wP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	wQ = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	dt = wL
	ga = wM
	gb = wN
	gc = wO
	gd = wP
	ln = wQ
	goto it
iB:
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = 0
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 4
	w9 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dt
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = ge
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 24
	lr = 0
	goto Q
iu:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 4
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	lo = wX
	goto iv
iw:
	m.StepsLeft = b - 1
	wZ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ge = wZ
	goto ix
iy:
	m.StepsLeft = b - 1
	w1 = Fn3843(m, dt, ga, gb, gc, gd, ge)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		goto iB
	}
	lq = w1
	goto iz
iA:
	lr = lq
	goto Q
db:
	lt = 1
	gh = U >> (uint(lt) % 32)
	gi = H >> (uint(lt) % 32)
	xg = base.B2i32(gi < gh)
	if gi < gh {
		x = gg
		goto b
	}
	lu = 1
	lv = xg
	lw = gh - lu
	lx = gi + lu
	goto dc
de:
	if 0 <= ak^au {
		goto iC
	}
	xj = base.I32_div_s(ak+au, int32(2))
	gm = xj
iD:
	lA = 1
	aK = gm
	av = gm<<(uint(lA)%32) | lA
	aR = gj
	goto df
iC:
	xi = base.I32_div_s(au-ak, int32(2))
	gm = ak + xi
	goto iD
dg:
	m.StepsLeft = b - 1
	xl = Fn8777(m, av)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		d = aK
		e = av
		f = gk
		g = aR
		h = gl
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 29
		goto a
	}
	Q = xl
	goto dh
di:
	gn = gk
	goto dj
dk:
	if gn == 0 {
		goto iE
	}
	lB = base.B2i32(Q != 6)
	if lB == 0 {
		goto iF
	}
	lC = 0
	lD = base.B2i32(4 <= uint32(Q))
	if lD == lC {
		gp = lD
		gq = lC
		goto u
	}
	xq = *(*int32)(unsafe.Add(a, _consts[79]))
	du = xq
	goto dl
iE:
	xp = base.B2i32(Q == 1)
	if Q == 1 {
		x = av
		goto b
	}
	gp = xp
	gq = int32(uint32(Q) >> 31)
	goto u
iF:
	dy = av
	gr = lB
	bR = 1
	goto dy
dm:
	m.StepsLeft = b - 1
	xs = Fn6075(m, Q, du)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		d = aK
		e = av
		f = du
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 30
		goto a
	}
	dv = xs
	goto dn
do:
	xv = base.B2i32(dv == 0)
	if dv == 0 {
		l6 = aK
		l7 = av
		gP = xv
		gQ = aR
		aV = Q
		gR = ak
		gS = au
		h2 = s
		h3 = t
		h4 = u
		ic = v
		id = w
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = 1
	dw = r + 160
	goto dp
dq:
	lE = 1
	m.StepsLeft = b - 1
	xx = Fn8625(m, Q, 135, lE, dw)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == lE {
		d = aK
		e = av
		f = dw
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 31
		goto a
	}
	dx = xx
	goto dr
ds:
	lF = 1
	m.StepsLeft = b - 1
	xA = Fn3263(m, dx, Q, lF)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == lF {
		d = aK
		e = av
		f = dx
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 32
		goto a
	}
	bQ = xA
	goto dt
du:
	lG = dx
	lH = bQ
	goto dv
dw:
	lI = av
	goto dx
dz:
	if bR != 0 {
		goto iG
	}
	dz = aK
iH:
	dA = dz + 1
	if bR != 0 {
		goto iI
	}
	bS = au
iJ:
	lJ = base.B2i32(dA < bS)
	if dA < bS {
		ly = lJ
		gj = dy
		gk = gr
		lz = dA
		gl = bR
		ak = dz
		au = bS
		goto dd
	}
	lK = lJ
	lL = dA
	lM = dz
	lN = bS
	goto dA
iG:
	dz = ak
	goto iH
iI:
	bS = aK
	goto iJ
dC:
	m.StepsLeft = b - 1
	xI = Fn6863(m, dC, dB, 0)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		d = gs
		e = gt
		f = gu
		g = gv
		h = dB
		i = gw
		j = dC
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 33
		goto a
	}
	gx = xI
	goto dD
dF:
	xM = *(*int32)(unsafe.Add(a, _consts[4]))
	if aS == 0 {
		goto R
	}
	if aS&3 != 0 {
		goto R
	}
	bT = aS + 4
f:
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD == 0 {
		goto iK
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if xN&8220 != 0 {
		goto iL
	}
	lS = dD
iM:
	gD = lS
iN:
	*(*int32)(unsafe.Add(a, uint32(r))) = gD
	gE = gD
	dE = xM
	goto dG
R:
	switch aS {
	case 0:
		bT = 18725124
		goto f
	default:
	case 2:
		goto iO
	case 6:
		goto iP
	}
	if aS&1 != 0 {
		goto iQ
	}
	lQ = 18726620
iR:
	bT = lQ
	goto f
iP:
	bT = 18725120
	goto f
iO:
	bT = 18725116
	goto f
iQ:
	lQ = 18725052
	goto iR
iK:
	gD = 0
	goto iN
iL:
	lR = dD
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(lR+20)))
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	if xO&8220 != 0 {
		lR = gC
		goto iS
	}
	lS = gC
	goto iM
dH:
	m.StepsLeft = b - 1
	Fn3993(m, dE, 16965530, r)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		d = gE
		e = dE
		f = gy
		g = gz
		h = aS
		i = gA
		j = gB
		l = hT
		n = hU
		o = hV
		p = h6
		q = h7
		k = 34
		goto a
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	xT = *(*int32)(unsafe.Add(a, _consts[4]))
	if aT == 0 {
		goto S
	}
	if aT&3 != 0 {
		goto S
	}
	bU = aT + 4
g:
	dF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dF == 0 {
		goto iT
	}
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if xU&8220 != 0 {
		goto iU
	}
	lX = dF
iV:
	lY = lX
iW:
	*(*int32)(unsafe.Add(a, uint32(r)+240)) = lY
	dG = r + 240
	dH = xT
	goto dM
S:
	switch aT {
	case 0:
		bU = 18725124
		goto g
	default:
	case 2:
		goto iX
	case 6:
		goto iY
	}
	if aT&1 != 0 {
		goto iZ
	}
	lV = 18726620
i0:
	bU = lV
	goto g
iY:
	bU = 18725120
	goto g
iX:
	bU = 18725116
	goto g
iZ:
	lV = 18725052
	goto i0
iT:
	lY = 0
	goto iW
iU:
	lW = dF
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(lW+20)))
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	if xV&8220 != 0 {
		lW = gJ
		goto i1
	}
	lX = gJ
	goto iV
dN:
	m.StepsLeft = b - 1
	Fn3993(m, dH, 16965530, dG)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		d = dG
		e = dH
		f = gF
		g = gG
		h = gH
		i = aT
		j = gI
		l = hW
		n = hX
		o = hY
		p = h8
		q = h9
		k = 35
		goto a
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	x0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if aU == 0 {
		goto T
	}
	if aU&3 != 0 {
		goto T
	}
	bV = aU + 4
h:
	dI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dI == 0 {
		goto i2
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(dI))))
	if x1&8220 != 0 {
		goto i3
	}
	l4 = dI
i4:
	l5 = l4
i5:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = l5
	dJ = r + 192
	dK = x0
	goto dS
T:
	switch aU {
	case 0:
		bV = 18725124
		goto h
	default:
	case 2:
		goto i6
	case 6:
		goto i7
	}
	if aU&1 != 0 {
		goto i8
	}
	l2 = 18726620
i9:
	bV = l2
	goto h
i7:
	bV = 18725120
	goto h
i6:
	bV = 18725116
	goto h
i8:
	l2 = 18725052
	goto i9
i2:
	l5 = 0
	goto i5
i3:
	l3 = dI
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if x2&8220 != 0 {
		l3 = gO
		goto ja
	}
	l4 = gO
	goto i4
dT:
	m.StepsLeft = b - 1
	Fn3993(m, dK, 16965530, dJ)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		d = dJ
		e = aU
		f = gK
		g = gL
		h = gM
		i = dK
		j = gN
		l = hZ
		n = h0
		o = h1
		p = ia
		q = ib
		k = 36
		goto a
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	x7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if aV == 0 {
		goto U
	}
	if aV&3 != 0 {
		goto U
	}
	bW = aV + 4
i:
	dL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dL == 0 {
		goto jb
	}
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if x8&8220 != 0 {
		goto jc
	}
	ma = dL
jd:
	mb = ma
je:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = mb
	dM = r + 144
	dN = x7
	goto dY
U:
	switch aV {
	case 0:
		bW = 18725124
		goto i
	default:
	case 2:
		goto jf
	case 6:
		goto jg
	}
	if aV&1 != 0 {
		goto jh
	}
	l8 = 18726620
ji:
	bW = l8
	goto i
jg:
	bW = 18725120
	goto i
jf:
	bW = 18725116
	goto i
jh:
	l8 = 18725052
	goto ji
jb:
	mb = 0
	goto je
jc:
	l9 = dL
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if x9&8220 != 0 {
		l9 = gT
		goto jj
	}
	ma = gT
	goto jd
dZ:
	m.StepsLeft = b - 1
	Fn3993(m, dN, 16965530, dM)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		d = dM
		e = dN
		f = gP
		g = gQ
		h = aV
		i = gR
		j = gS
		l = h2
		n = h3
		o = h4
		p = ic
		q = id
		k = 37
		goto a
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	bY = bX
	goto d3
d4:
	if bY != 0 {
		ml = bY
		dS = aF
		goto ee
	}
	if aw != 0 {
		L = al
		b2 = bY
		bk = aF
		goto d
	}
	if V == 0 {
		goto V
	}
	if V&2 != 0 {
		goto V
	}
	mc = *(*int32)(unsafe.Add(a, uint32(V)))
	yf = base.B2i32(mc&31 == 10)
	if mc&31 == 10 {
		L = al
		b2 = yf
		bk = aF
		goto d
	}
V:
	yg = *(*int32)(unsafe.Add(a, _consts[81]))
	bZ = yg
	goto d5
d6:
	md = yh
	goto d7
d8:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(c == 38) != 0 {
		goto jk
	}
	gU = bZ
jl:
	yl = m.G1
	if yl == 0 {
		goto jm
	}
jn:
	dO = gU
	goto d9
jk:
	m.StepsLeft = b - 1
	yj = Fn7939(m, 16938907, 8)
	a = m.M
	b = m.StepsLeft
	yk = m.G1
	if yk == 1 {
		d = al
		e = bZ
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 38
		goto a
	}
	gU = yj
	goto jl
jm:
	*(*int32)(unsafe.Add(a, _consts[81])) = gU
	goto jn
ea:
	gV = 0
	yn = m.G1
	if yn == 2 {
		goto jo
	}
	dQ = V
	gW = dO
	gX = gV
	gY = gV
jp:
	yw = m.G1
	yx = m.G1
	if yx == 2 {
		goto jq
	}
	me = gV
jr:
	if base.B2i32(yw == 0)|base.B2i32(me == 0) != 0 {
		goto js
	}
	mg = dQ
jt:
	yG = m.G1
	if yG == 0 {
		goto ju
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	yQ = m.G1
	if yQ == 1 {
		d = al
		e = dO
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 39
		goto a
	}
	a1 = mh
	goto eb
jo:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 16
	yr = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(dP)))
	yt = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yu = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	yv = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = ys
	gW = yt
	gX = yu
	gY = yv
	goto jp
jv:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = mf
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = gY
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 16
	mh = 0
	goto W
jq:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 4
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	me = yD
	goto jr
js:
	mf = 0
	m.StepsLeft = b - 1
	yE = Fn8637(m, dQ, gW, gX, gY, 10, mf)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		goto jv
	}
	mg = yE
	goto jt
ju:
	mh = mg
	goto W
ec:
	gZ = base.B2i32(10 < uint32(a1))
	if 10 < uint32(a1) {
		L = al
		b2 = a1
		bk = gZ
		goto d
	}
	mi = base.B2i32(int32(1)<<(uint(a1)%32)&1029 == 0)
	if int32(1)<<(uint(a1)%32)&1029 == 0 {
		L = al
		b2 = mi
		bk = gZ
		goto d
	}
	mj = mi
	mk = gZ
	goto ed
ef:
	yT = *(*int32)(unsafe.Add(a, _consts[4]))
	b0 = yT
	goto eg
eh:
	dT = 0
	yV = m.G1
	if yV == 2 {
		goto jw
	}
	a2 = am
	mm = dT
	mn = dT
	mo = dT
jx:
	y4 = m.G1
	if y4 == 2 {
		goto jy
	}
	mp = dT
jz:
	zb = m.G1
	if zb == 0 {
		goto jA
	}
	g1 = a2
	dV = mm
	g2 = mn
	g3 = mo
jB:
	zf = m.G1
	mr = 0
	if base.B2i32(zf == mr)|base.B2i32(mp == mr) != 0 {
		goto jC
	}
	dW = dV
jD:
	zi = m.G1
	if zi == 0 {
		goto jE
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zu = m.G1
	if zu == 1 {
		d = al
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 40
		goto a
	}
	g5 = mt
	goto ei
jw:
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY - 16
	yZ = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	y1 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	a2 = y0
	mm = y1
	mn = y3
	mo = y2
	goto jx
jF:
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = 0
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 4
	zq = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = g1
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = g2
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 16
	mt = 0
	goto X
jy:
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 - 4
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	mp = za
	goto jz
jA:
	zc = m.G0
	g0 = zc - 16
	m.G0 = g0
	if a2 == 0 {
		goto Y
	}
	if a2&3 != 0 {
		goto Y
	}
	b1 = a2 + 4
j:
	zd = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.StepsLeft = b - 1
	ze = Fn6056(m, zd)
	a = m.M
	b = m.StepsLeft
	g1 = 0
	dV = ze
	g2 = g0 + 15
	g3 = g0
	goto jB
Y:
	switch a2 {
	case 0:
		b1 = 18725124
		goto j
	default:
	case 2:
		goto jG
	case 6:
		goto jH
	}
	if a2&1 != 0 {
		goto jI
	}
	mq = 18726620
jJ:
	b1 = mq
	goto j
jH:
	b1 = 18725120
	goto j
jG:
	b1 = 18725116
	goto j
jI:
	mq = 18725052
	goto jJ
jC:
	m.StepsLeft = b - 1
	zg = Fn8430(m, dV, g2, 4644)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto jF
	}
	dW = zg
	goto jD
jE:
	if dW == 2 {
		g4 = g1
		goto Z
	}
	ms = dW + 16
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1)))
	if zj&32 == 0 {
		g4 = ms
		goto Z
	}
	zk = *(*int32)(unsafe.Add(a, uint32(ms)))
	g4 = zk
Z:
	m.G0 = g3 + 16
	mt = g4
	goto X
ej:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = g5
	dY = r + 128
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3993(m, b0, 16813273, dY)
	a = m.M
	b = m.StepsLeft
	zx = m.G1
	if zx == 1 {
		d = dY
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 41
		goto a
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	zA = m.G0
	mu = 16
	g6 = zA - mu
	m.G0 = g6
	mv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = mv
	zB = *(*int32)(unsafe.Add(a, uint32(mv+8)))
	m.StepsLeft = b - 1
	zC = Fn8588(m, zB)
	a = m.M
	b = m.StepsLeft
	m.G0 = g6 + mu
	dZ = base.B2i32(base.B2i32(zC != 0) == 0)
	goto ep
eq:
	if dZ != 0 {
		hK = L
		nq = dZ
		nr = aE
		ns = bk
		nt = aw
		nu = V
		nv = am
		goto fI
	}
	mw = 2
	mx = -1
	goto er
et:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = af
	d2 = r + 112
	goto eu
ev:
	mz = 1
	m.StepsLeft = b - 1
	zG = Fn8625(m, W, 43, mz, d2)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == mz {
		d = L
		e = ax
		f = d0
		g = d2
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 42
		goto a
	}
	K = zG
	goto ew
ex:
	m.StepsLeft = b - 1
	zJ = Fn8777(m, K)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		d = L
		e = ax
		f = d0
		g = K
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 43
		goto a
	}
	I = zJ
	goto ey
ez:
	g7 = d0
	goto eA
eB:
	if g7 == 0 {
		goto jK
	}
	if I == 6 {
		d8 = I
		b5 = K
		goto eO
	}
	zO = base.B2i32(uint32(I) < 4)
	if uint32(I) < 4 {
		b6 = ax
		b7 = zO
		g9 = af
		b8 = I
		goto w
	}
	zP = *(*int32)(unsafe.Add(a, _consts[79]))
	d3 = zP
	goto eC
jK:
	zN = base.B2i32(I != 1)
	if I != 1 {
		d7 = zN
		b4 = I
		goto v
	}
	x = K
	goto b
eD:
	m.StepsLeft = b - 1
	zR = Fn6075(m, I, d3)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		d = L
		e = ax
		f = d3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 44
		goto a
	}
	d4 = zR
	goto eE
eF:
	if d4 == 0 {
		ne = L
		nf = ax
		hA = d4
		hB = K
		hC = af
		hD = W
		aX = I
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 1
	d5 = r + 96
	goto eG
eH:
	mA = 1
	m.StepsLeft = b - 1
	zV = Fn8625(m, I, 135, mA, d5)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == mA {
		d = L
		e = ax
		f = d5
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 45
		goto a
	}
	b3 = zV
	goto eI
eJ:
	mB = 1
	m.StepsLeft = b - 1
	zY = Fn3263(m, b3, I, mB)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == mB {
		d = L
		e = ax
		f = b3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 46
		goto a
	}
	d6 = zY
	goto eK
eL:
	if d6 != 0 {
		d7 = b3
		b4 = d6
		goto v
	}
	x = K
	goto b
eM:
	mD = b4
	mE = d7
	goto eN
eP:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 5
	d9 = r + 32
	goto eQ
eR:
	mF = 1
	m.StepsLeft = b - 1
	z4 = Fn8625(m, af, 42, mF, d9)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == mF {
		d = L
		e = d9
		f = b5
		g = K
		h = af
		i = W
		j = d8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 47
		goto a
	}
	g8 = z4
	goto eS
eT:
	ax = b5
	d0 = b5
	my = K
	af = g8
	W = K
	d1 = d8
	goto es
eU:
	ea = g9
	goto eV
eW:
	if ea != 0 {
		hu = L
		hv = b6
		hw = b7
		en = K
		hx = ea
		eo = W
		hy = b8
		goto ft
	}
	z9 = m.G0
	mG = 16
	ha = z9 - mG
	m.G0 = ha
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = mH
	Aa = *(*int32)(unsafe.Add(a, uint32(mH+8)))
	m.StepsLeft = b - 1
	Ab = Fn8588(m, Aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = ha + mG
	eb = base.B2i32(Ab != 0)
	goto eX
eY:
	if eb != 0 {
		hj = b6
		hk = K
		goto e2
	}
	Ad = m.G0
	hb = Ad - 16
	m.G0 = hb
	mI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = mI
	Ae = *(*int32)(unsafe.Add(a, uint32(mI+8)))
	m.StepsLeft = b - 1
	mJ = Fn8605(m, Ae)
	a = m.M
	b = m.StepsLeft
	if mJ != 0 {
		goto jL
	}
	ec = 0
jM:
	m.G0 = hb + 16
	mK = 0
	mL = base.B2i32(ec&1 == mK)
	if mL == mK {
		goto jN
	}
	m.StepsLeft = b - 1
	Ah = Fn7945(m, ec)
	a = m.M
	b = m.StepsLeft
	mM = Ah
jO:
	ed = mM
	hc = mL
	goto eZ
jL:
	Af = *(*int32)(unsafe.Add(a, uint32(mJ+8)))
	Ag = *(*int32)(unsafe.Add(a, uint32(Af+32)))
	ec = Ag
	goto jM
jN:
	mM = ec<<8 | 14
	goto jO
e0:
	b9 = 0
	Aj = m.G1
	if Aj == 2 {
		goto jP
	}
	ee = L
	hd = ed
	he = b9
	hf = b9
	hg = b9
	mN = b9
jQ:
	Au = m.G1
	if Au == 2 {
		goto jR
	}
	mO = b9
jS:
	AB = m.G1
	if AB == 0 {
		goto jT
	}
	hh = mN
jU:
	AD = m.G1
	mP = 0
	if base.B2i32(AD == mP)|base.B2i32(mO == mP) != 0 {
		goto jV
	}
	mQ = ee
jW:
	AG = m.G1
	if AG == 0 {
		goto jX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	AQ = m.G1
	if AQ == 1 {
		d = L
		e = ed
		f = b7
		g = hc
		h = eb
		i = W
		j = b8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 48
		goto a
	}
	hi = mR
	goto e1
jP:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 24
	An = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(An)))
	Ao = *(*int32)(unsafe.Add(a, uint32(bl)))
	Ap = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Aq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Ar = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	As = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	At = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	ee = Ao
	hd = Ap
	he = Aq
	hf = Ar
	hg = As
	mN = At
	goto jQ
jY:
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = 0
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL + 4
	AM = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ee
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = hg
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = hh
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP + 24
	mR = 0
	goto aa
jR:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 4
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	mO = AA
	goto jS
jT:
	m.StepsLeft = b - 1
	AC = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	hh = AC
	goto jU
jV:
	m.StepsLeft = b - 1
	AE = Fn3843(m, ee, hd, he, hf, hg, hh)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == 1 {
		goto jY
	}
	mQ = AE
	goto jW
jX:
	mR = mQ
	goto aa
e3:
	mS = 1
	ef = hk >> (uint(mS) % 32)
	hl = W >> (uint(mS) % 32)
	AT = base.B2i32(hl < ef)
	if hl < ef {
		x = hj
		goto b
	}
	mT = 1
	mU = ef
	mV = AT
	mW = ef - mT
	mX = hl + mT
	goto e4
e6:
	if 0 <= an^ay {
		goto jZ
	}
	AW = base.I32_div_s(an+ay, int32(2))
	hp = AW
j0:
	m0 = 1
	aL = hp
	az = hp<<(uint(m0)%32) | m0
	aW = hm
	goto e7
jZ:
	AV = base.I32_div_s(ay-an, int32(2))
	hp = an + AV
	goto j0
e8:
	m.StepsLeft = b - 1
	AY = Fn8777(m, az)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		d = aL
		e = az
		f = hn
		g = aW
		h = ho
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 49
		goto a
	}
	R = AY
	goto e9
fa:
	hq = hn
	goto fb
fc:
	if hq == 0 {
		goto j1
	}
	m1 = base.B2i32(R != 6)
	if m1 == 0 {
		goto j2
	}
	m2 = 0
	m3 = base.B2i32(4 <= uint32(R))
	if m3 == m2 {
		hr = m3
		hs = m2
		goto x
	}
	A3 = *(*int32)(unsafe.Add(a, _consts[79]))
	eg = A3
	goto fd
j1:
	A2 = base.B2i32(R == 1)
	if R == 1 {
		x = az
		goto b
	}
	hr = A2
	hs = int32(uint32(R) >> 31)
	goto x
j2:
	ek = az
	ht = m1
	cb = 1
	goto fq
fe:
	m.StepsLeft = b - 1
	A5 = Fn6075(m, R, eg)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		d = aL
		e = az
		f = eg
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 50
		goto a
	}
	eh = A5
	goto ff
fg:
	if eh == 0 {
		nk = aL
		nl = az
		hF = eh
		hG = aW
		aY = R
		hH = an
		hI = ay
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 1
	ei = r - -64
	goto fh
fi:
	m4 = 1
	m.StepsLeft = b - 1
	A9 = Fn8625(m, R, 135, m4, ei)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == m4 {
		d = aL
		e = az
		f = ei
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 51
		goto a
	}
	ej = A9
	goto fj
fk:
	m5 = 1
	m.StepsLeft = b - 1
	Bc = Fn3263(m, ej, R, m5)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == m5 {
		d = aL
		e = az
		f = ej
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 52
		goto a
	}
	ca = Bc
	goto fl
fm:
	m6 = ej
	m7 = ca
	goto fn
fo:
	m8 = az
	goto fp
fr:
	if cb != 0 {
		goto j3
	}
	el = aL
j4:
	em = el + 1
	if cb != 0 {
		goto j5
	}
	cc = ay
j6:
	m9 = base.B2i32(em < cc)
	if em < cc {
		mY = m9
		hm = ek
		hn = ht
		mZ = em
		ho = cb
		an = el
		ay = cc
		goto e5
	}
	na = m9
	nb = em
	nc = el
	nd = cc
	goto fs
j3:
	el = an
	goto j4
j5:
	cc = aL
	goto j6
fu:
	m.StepsLeft = b - 1
	Bk = Fn6863(m, en, eo, 0)
	a = m.M
	b = m.StepsLeft
	Bl = m.G1
	if Bl == 1 {
		d = hu
		e = hv
		f = hw
		g = en
		h = hx
		i = eo
		j = hy
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 53
		goto a
	}
	hz = Bk
	goto fv
fx:
	Bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if aX == 0 {
		goto ab
	}
	if aX&3 != 0 {
		goto ab
	}
	cd = aX + 4
k:
	ep = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ep == 0 {
		goto j7
	}
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	if Bp&8220 != 0 {
		goto j8
	}
	ni = ep
j9:
	nj = ni
ka:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = nj
	eq = r + 80
	er = Bo
	goto fy
ab:
	switch aX {
	case 0:
		cd = 18725124
		goto k
	default:
	case 2:
		goto kb
	case 6:
		goto kc
	}
	if aX&1 != 0 {
		goto kd
	}
	ng = 18726620
ke:
	cd = ng
	goto k
kc:
	cd = 18725120
	goto k
kb:
	cd = 18725116
	goto k
kd:
	ng = 18725052
	goto ke
j7:
	nj = 0
	goto ka
j8:
	nh = ep
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(nh+20)))
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	if Bq&8220 != 0 {
		nh = hE
		goto kf
	}
	ni = hE
	goto j9
fz:
	m.StepsLeft = b - 1
	Fn3993(m, er, 16965530, eq)
	a = m.M
	b = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		d = eq
		e = er
		f = hA
		g = hB
		h = hC
		i = hD
		j = aX
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 54
		goto a
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	Bv = *(*int32)(unsafe.Add(a, _consts[4]))
	if aY == 0 {
		goto ac
	}
	if aY&3 != 0 {
		goto ac
	}
	ce = aY + 4
l:
	es = *(*int32)(unsafe.Add(a, uint32(ce)))
	if es == 0 {
		goto kg
	}
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if Bw&8220 != 0 {
		goto kh
	}
	no = es
ki:
	np = no
kj:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = np
	et = r + 48
	eu = Bv
	goto fE
ac:
	switch aY {
	case 0:
		ce = 18725124
		goto l
	default:
	case 2:
		goto kk
	case 6:
		goto kl
	}
	if aY&1 != 0 {
		goto km
	}
	nm = 18726620
kn:
	ce = nm
	goto l
kl:
	ce = 18725120
	goto l
kk:
	ce = 18725116
	goto l
km:
	nm = 18725052
	goto kn
kg:
	np = 0
	goto kj
kh:
	nn = es
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(nn+20)))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if Bx&8220 != 0 {
		nn = hJ
		goto ko
	}
	no = hJ
	goto ki
fF:
	m.StepsLeft = b - 1
	Fn3993(m, eu, 16965530, et)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		d = et
		e = eu
		f = hF
		g = hG
		h = aY
		i = hH
		j = hI
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 55
		goto a
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	BC = m.G0
	hL = BC - 16
	m.G0 = hL
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = nw
	BD = *(*int32)(unsafe.Add(a, uint32(nw+8)))
	m.StepsLeft = b - 1
	nx = Fn8605(m, BD)
	a = m.M
	b = m.StepsLeft
	if nx != 0 {
		goto kp
	}
	ev = 0
kq:
	m.G0 = hL + 16
	if ev&1 != 0 {
		goto kr
	}
	m.StepsLeft = b - 1
	BG = Fn7945(m, ev)
	a = m.M
	b = m.StepsLeft
	ny = BG
ks:
	ew = ny
	goto fK
kp:
	BE = *(*int32)(unsafe.Add(a, uint32(nx+8)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE+32)))
	ev = BF
	goto kq
kr:
	ny = ev<<8 | 14
	goto ks
fL:
	cf = 0
	BI = m.G1
	if BI == 2 {
		goto kt
	}
	ex = hK
	hM = ew
	hN = cf
	hO = cf
	hP = cf
	nz = cf
ku:
	BT = m.G1
	if BT == 2 {
		goto kv
	}
	nA = cf
kw:
	B0 = m.G1
	if B0 == 0 {
		goto kx
	}
	hQ = nz
ky:
	B2 = m.G1
	nB = 0
	if base.B2i32(B2 == nB)|base.B2i32(nA == nB) != 0 {
		goto kz
	}
	nC = ex
kA:
	B5 = m.G1
	if B5 == 0 {
		goto kB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cf = m.G1
	if Cf == 1 {
		d = hK
		e = ew
		f = nr
		g = ns
		h = nt
		i = nu
		j = nv
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 56
		goto a
	}
	nE = nD
	goto fM
kt:
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL - 24
	BM = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(BM)))
	BN = *(*int32)(unsafe.Add(a, uint32(bn)))
	BO = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	BQ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	BR = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	BS = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	ex = BN
	hM = BO
	hN = BP
	hO = BQ
	hP = BR
	nz = BS
	goto ku
kC:
	B6 = m.G2
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = 0
	B8 = m.G2
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = Ca + 4
	Cb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = hQ
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce + 24
	nD = 0
	goto ad
kv:
	BU = m.G2
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BW - 4
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	nA = BZ
	goto kw
kx:
	m.StepsLeft = b - 1
	B1 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	hQ = B1
	goto ky
kz:
	m.StepsLeft = b - 1
	B3 = Fn3843(m, ex, hM, hN, hO, hP, hQ)
	a = m.M
	b = m.StepsLeft
	B4 = m.G1
	if B4 == 1 {
		goto kC
	}
	nC = B3
	goto kA
kB:
	nD = nC
	goto ad
fN:
	m.G0 = r + 272
	m.StepsLeft = b
	return x
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, mD, mE, mF, mG, mH, z, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, gC, ex, iS int32
	var iT, iU, iV, iW, ey, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, m4, m5, m6, m7, m8, m9, na, jb, nb, nc, gD, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, gE, ez, jm, jn, jo, jp, gF, jq int32
	var gG, gH, jr, eA, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, nd int32
	var eB, ne, jD, jE, jF, n, e, f, g, i, o, d, j, p, gI, gJ int32
	var c, eC, q, r, s, aO, t, u, aP, v, w, x, nf, jG, ng, nh int32
	var cv, ni, dG, nj, eD, jH, jI, C, bu, bv, nk, jJ, nl, eE, nm, nn int32
	var jK, no, cw, np, eF, eG, jL, jM, jN, cx, cy, cz, aQ, nq, eH, jO int32
	var eI, jP, jQ, jR, gK, cA, dH, nr, gL, gM, gN, jS, gO, gP, gQ, ns int32
	var nt, jT, jU, nu, eJ, gR, cB, nv, gS, gT, nw, eK, eL, eM, nx, ny int32
	var nz, gU, nA, jV, eN, gV, eO, nB, eP, nC, bV, nD, nE, nF, nG, nH int32
	var aW, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, dI, jW, aM int32
	var jX, bW, eQ, jY, jZ, eR, j0, eS, j1, nU, nV, nW, nX, nY, nZ, n0 int32
	var cC, n1, n2, dJ, n3, eT, gW, j2, j3, gX, gY, bw, bx, eU, cD, n4 int32
	var gZ, eV, n5, j4, cE, g0, j5, n6, bX, n7, j6, n8, n9, eW, oa, ob int32
	var j7, j8, eX, j9, ka, kb, oc, kc, by, g1, eY, od, eZ, bY, oe, of int32
	var kd, og, g2, oh, oi, g3, oj, e0, ke, g4, g5, ok, ol, om, kf, on int32
	var kg, oo, kh, e1, op, e2, oq, g6, or, os, ot, ou, ov, cF, ow, ox int32
	var oy, oz, oA, oB, bZ, e3, g7, e4, ki, kj, oC, oD, oE, oF, oG, oH int32
	var oI, kk, oJ, oK, kl, e5, aR, oL, km, kn, oM, ko, g8, g9, ha, oN int32
	var kp, oO, oP, hb, oQ, oR, oS, hc, oT, oU, oV, oW, oX, oY, oZ, cG int32
	var o0, o1, o2, kq, o3, kr, o4, hd, o5, ks, o6, o7, o8, o9, kt, dK int32
	var pa, dL, dM, dN, dO, dP, pb, pc, pd, pe, pf, pg, aX, ph, pi, pj int32
	var ku, pk, e6, pl, pm, e7, he, kv, bI, cH, pn, po, pp, dQ, pq, e8 int32
	var cI, pr, cJ, ps, pt, pu, pv, pw, bn, px, py, pz, pA, pB, pC, pD int32
	var pE, pF, pG, bo, kw, kx, bz, hf, ky, e9, kz, hg, kA, pH, pI, pJ int32
	var pK, pL, pM, pN, kB, pO, pP, fa, hh, fb, kC, kD, cK, kE, kF, kG int32
	var kH, hi, cL, dR, pQ, hj, hk, hl, kI, hm, hn, kJ, kK, ho, kL, kM int32
	var hp, dS, pR, hq, fc, dT, dU, pS, pT, kN, pU, pV, hr, pW, hs, fd int32
	var kO, kP, kQ, kR, b0, kS, kT, kU, kV, ht, cM, dV, pX, hu, hv, hw int32
	var kW, hx, hy, hz, kX, kY, kZ, pY, k0, pZ, k1, fe, p0, p1, p2, p3 int32
	var p4, p5, p6, bp, p7, p8, p9, k2, qa, hA, qb, hB, k3, qc, k4, ff int32
	var qd, fg, qe, fh, qf, qg, qh, qi, qj, bJ, qk, ql, qm, qn, qo, qp int32
	var qq, qr, fi, hC, bA, fj, k5, k6, hD, k7, qs, qt, qu, qv, qw, qx int32
	var qy, k8, qz, qA, k9, la, lb, hE, hF, fk, dW, qB, hG, cN, dX, qC int32
	var hH, hI, hJ, lc, hK, hL, qD, fl, hM, qE, ld, qF, qG, le, qH, lf int32
	var fm, qI, qJ, qK, qL, qM, qN, qO, bK, qP, qQ, qR, lg, qS, fn, qT int32
	var qU, hN, hO, hP, hQ, fo, fp, hR, lh, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, qV, h7, li, cO, cP, cQ, b1, cR int32
	var cS, cT, fq, cU, cV, dY, bB, cW, cX, cY, cZ, b2, c0, c1, c2, c3 int32
	var c4, c5, qW, qX, fr, qY, qZ, q0, h8, q1, c6, bC, bD, b3, bL, c7 int32
	var bk, b4, c8, b5, fs, bE, dZ, c9, da, db, dc, dd, b6, de, b7, df int32
	var dg, q2, q3, ft, h9, dh, lj, q4, fu, q5, q6, ia, lk, ib, ic, fv int32
	var id, ie, ig, fw, ih, fx, q7, q8, q9, ii, ra, ao, k, y, A, D int32
	var I, l, b8, F, aS, ij, h, ik, bM, ap, aY, b9, bN, J, bO, aq int32
	var K, L, rb, ca, rc, ll, rd, lm, ln, fy, il, im, re, lo, bP, lp int32
	var lq, in, lr, rf, io, fz, bl, bq, rg, rh, ls, lt, lu, lv, ip, iq int32
	var bQ, ri, rj, rk, di, rl, lw, lx, d0, rm, rn, ir, is, it, ro, rp int32
	var rq, rr, iu, rs, d1, fA, fB, d2, rt, ly, lz, iv, iw, d3, ru, lA int32
	var lB, lC, ix, fC, iy, fD, rv, rw, fE, rx, lD, ry, rz, iz, rA, fF int32
	var d4, d5, dj, d6, rB, lE, lF, iA, lG, lH, aZ, lI, rC, lJ, lK, lL int32
	var lM, lN, bR, lO, aI, aN, aT, E, lP, rD, lQ, dk, aH, rE, dl, rF int32
	var rG, fG, dm, rH, fH, rI, lR, rJ, rK, lS, rL, lT, fI, d7, rM, lU int32
	var rN, rO, fJ, rP, rQ, iB, fK, rR, fL, fM, br, rS, lV, lW, iC, iD int32
	var iE, iF, lX, lY, lZ, rT, l9, iG, ma, mb, mc, rU, md, iH, dn, d8 int32
	var fN, rV, me, mf, iI, mg, mh, mi, rW, mj, a0, a1, a2, aU, a3, a4 int32
	var a5, bs, a6, a7, bm, aV, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, rX, fO, rY, mk, rZ, r0, iJ, r1, cb, do, dp, cc, dq, dr, ds int32
	var ml, bS, cd, iK, bT, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var r2, fP, r3, mm, r4, r5, mn, r6, iL, mo, fQ, fR, fS, d9, fT, fU int32
	var fV, mp, fW, fX, iM, ea, fY, eb, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, r7, f8, r8, mq, r9, sa, mr, sb, ms, f9, ga, gb, ec, gc, gd int32
	var ge, mt, gf, gg, iN, ed, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, sc, gt, sd, mu, se, sf, iO, sg, ee, ef, eg, dE, eh, ei, ej int32
	var iP, ek, el, gu, dF, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var sh, gv, si, mv, sj, sk, iQ, sl, ce, cf, bt, bU, bF, cg, bj, ch int32
	var ci, bG, gw, bH, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, sm int32
	var sn, so, sp, gx, sq, sr, N, G, ar, as, at, au, O, av, P, Q int32
	var H, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, ss, gy, st, mw int32
	var mx, my, mz, mA, mB, gz, su, iR, cu, gA, gB, sv, sw, mC, aJ, aK int32
	var sx, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, sy, sz, sA, sB, sC, sD, B, sE int32
	var sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int64
	var sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc int64
	var td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to int64
	_, _ = o6, sn
	aL = 0
	mD = m.G1
	if mD == 2 {
		goto L
	}
	gC = l0
	ex = l1
	iS = l2
	iT = l3
	iU = l4
	iV = l5
	iW = l6
	ey = l7
	iX = l8
	iY = aL
	iZ = aL
	i0 = aL
	i1 = aL
	i2 = aL
	i3 = aL
	i4 = aL
	i5 = aL
	i6 = aL
	i7 = aL
	i8 = aL
	i9 = aL
	ja = aL
M:
	m4 = m.G1
	if m4 == 2 {
		goto N
	}
	jb = aL
O:
	nb = m.G1
	if nb == 0 {
		goto P
	}
	jf = iZ
	jg = i0
	jh = i3
	ji = i6
	jj = i8
	jk = i9
	jl = ja
Q:
	gE = gC
	ez = ex
	jm = iS
	jn = iT
	jo = iU
	jp = iV
	gF = iW
	jq = ey
	gG = iX
	gH = iY
	jr = jf
	eA = jg
	js = i1
	jt = i2
	ju = jb
	jv = jh
	jw = i4
	jx = i5
	jy = ji
	jz = i7
	jA = jj
	jB = jk
	jC = jl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = m.G1
	if nd == 0 {
		goto S
	}
	jD = jq
	jE = jr
	jF = jt
T:
	n = gE
	e = ez
	f = jm
	g = jn
	i = jo
	o = jp
	d = gF
	j = jD
	p = gG
	gI = gH
	gJ = jE
	c = eA
	eC = js
	q = jF
	r = ju
	s = jv
	aO = jw
	t = jx
	u = jy
	aP = jz
	v = jA
	w = jB
	x = jC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = m.G1
	jG = 0
	if base.B2i32(nf == jG)|base.B2i32(r == jG) != 0 {
		goto V
	}
	cv = gI
W:
	ni = m.G1
	if ni == 0 {
		goto X
	}
	dG = gJ
Y:
	nj = m.G1
	if nj == 0 {
		goto Z
	}
	C = cv
	bu = dG
	bv = eC
aa:
	nk = m.G1
	if nk == 0 {
		goto ab
	}
	eE = bu
ac:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	cw = bv
ae:
	np = m.G1
	if np == 0 {
		goto af
	}
	cx = eE
	cy = cw
	cz = aO
	aQ = aP
ag:
	nq = m.G1
	if nq == 0 {
		goto ah
	}
	eJ = cx
	gR = cy
	cB = cz
ai:
	nv = m.G1
	if nv == 0 {
		goto aj
	}
	eK = C
	eL = eJ
	eM = gR
ak:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(r == 2) != 0 {
		goto al
	}
	gU = j
am:
	nA = m.G1
	if nA == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = gU
		P = p
		Q = eK
		H = c
		aw = eM
		ax = q
		ay = r
		az = s
		aA = cB
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	jV = gU
	eN = eK
	gV = eL
	eO = eM
an:
	nB = m.G1
	if nB != 0 {
		goto ao
	}
	eP = c + 12
ap:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(r == 3) != 0 {
		goto aq
	}
	e6 = eP
ar:
	pl = m.G1
	if pl == 0 {
		goto as
	}
	e7 = e6
	he = eN
	kv = gV
	bI = eO
	cH = cB
at:
	pn = m.G1
	if pn == 0 {
		goto au
	}
	dQ = kv
av:
	pq = m.G1
	if pq == 0 {
		goto aw
	}
	e8 = e7
	cI = he
ax:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(r == 4) != 0 {
		goto ay
	}
	hA = e8
az:
	qb = m.G1
	if qb == 0 {
		goto aA
	}
	k4 = hA
	ff = cI
aB:
	qd = m.G1
	if qd != 0 {
		goto aC
	}
	fg = c + 12
aD:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(r == 5) != 0 {
		goto aE
	}
	fn = fg
aF:
	qT = m.G1
	if qT == 0 {
		goto aG
	}
	hN = n
	hO = e
	hP = f
	hQ = g
	fo = i
	fp = o
	hR = d
	lh = fn
	hS = p
	hT = ff
	hU = dQ
	hV = c
	hW = bI
	hX = q
	hY = r
	hZ = s
	h0 = cH
	h1 = t
	h2 = u
	h3 = aQ
	h4 = v
	h5 = w
	h6 = x
aH:
	qV = m.G1
	if qV == 0 {
		goto aI
	}
	li = lh
aJ:
	cO = hN
	cP = hO
	cQ = hP
	b1 = hQ
	cR = fo
	cS = fp
	cT = hR
	fq = li
	cU = hS
	cV = hT
	dY = hU
	bB = hV
	cW = hW
	cX = hX
	cY = hY
	cZ = hZ
	b2 = h0
	c0 = h1
	c1 = h2
	c2 = h3
	c3 = h4
	c4 = h5
	c5 = h6
g:
	qW = m.G1
	if qW == 0 {
		goto aK
	}
	fr = fq
aL:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(cY == 6) != 0 {
		goto aM
	}
	h8 = fr
aN:
	q1 = m.G1
	if q1 == 0 {
		N = cO
		G = cP
		ar = cQ
		as = b1
		at = cR
		au = cS
		O = cT
		av = h8
		P = cU
		Q = cV
		H = bB
		aw = cW
		ax = cX
		ay = cY
		az = cZ
		aA = b2
		aB = c0
		aC = c1
		aD = c2
		aE = c3
		aF = c4
		aG = c5
		goto b
	}
	c6 = cO
	bC = cP
	bD = cQ
	b3 = b1
	bL = cR
	c7 = cS
	bk = cT
	b4 = h8
	c8 = cU
	b5 = cV
	fs = dY
	bE = bB
	dZ = cW
	c9 = cX
	da = cY
	db = cZ
	dc = b2
	dd = c0
	b6 = c1
	de = c2
	b7 = c3
	df = c4
	dg = c5
aO:
	q2 = m.G1
	if q2 == 0 {
		goto aP
	}
	ig = b4
	fw = b5
	ih = fs
	fx = dZ
aQ:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(da == 7) != 0 {
		goto aR
	}
	ii = ig
aS:
	ra = m.G1
	if ra == 0 {
		goto aT
	}
	ao = c6
	k = bC
	y = bD
	A = b3
	D = bL
	I = c7
	l = bk
	b8 = ii
	F = c8
	aS = fw
	ij = ih
	h = bE
	ik = fx
	bM = c9
	ap = da
	aY = db
	b9 = dc
	bN = dd
	J = b6
	bO = de
	aq = b7
	K = df
	L = dg
aU:
	rb = m.G1
	if rb == 0 {
		goto aV
	}
	fy = b8
	il = ij
	im = ik
aW:
	re = m.G1
	if re == 0 {
		goto aX
	}
	lo = fy
aY:
	bP = lo
	lp = il
	lq = im
	in = bM
	lr = b9
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = m.G1
	if rf == 0 {
		goto a0
	}
	fz = lp
	bl = lq
	bq = lr
a1:
	rg = m.G1
	if rg == 0 {
		goto a2
	}
	ip = bP
	iq = fz
	bQ = in
a3:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(ap == 8) != 0 {
		goto a4
	}
	di = ip
a5:
	rl = m.G1
	if rl == 0 {
		goto a6
	}
	ir = di
	is = iq
	it = bQ
a7:
	ro = m.G1
	if ro == 0 {
		goto a8
	}
a9:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(ap == 9) != 0 {
		goto ba
	}
	iu = ir
bb:
	rs = m.G1
	if rs == 0 {
		goto bc
	}
	d1 = iu
	fA = is
	fB = bl
	d2 = it
h:
	rt = m.G1
	if rt != 0 {
		goto bd
	}
	ly = d1 + d2
be:
	lz = fA
	iv = fB
	iw = d2
	d3 = ly
bf:
	ru = m.G1
	if ru == 0 {
		goto bg
	}
	lB = lz
bh:
	lC = d3
	ix = lB
	fC = iv
	iy = iw
	fD = bq
bi:
	rv = m.G1
	if rv == 0 {
		goto bj
	}
	fE = lC
bk:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(ap == 10) != 0 {
		goto bl
	}
	iz = fE
bm:
	rA = m.G1
	if rA == 0 {
		goto bn
	}
	fF = iz
	d4 = ix
	d5 = fC
	dj = iy
	d6 = fD
i:
	rB = m.G1
	if rB == 0 {
		goto bo
	}
	iA = fF
	lG = d4
	lH = d5
	aZ = dj
	lI = d6
bp:
	rC = m.G1
	if rC == 0 {
		goto bq
	}
	lK = iA
	lL = lG
	lM = lI
	lN = bN
br:
	bR = lK
	lO = aS
	aI = lL
	aN = lH
	aT = lM
	E = lN
	lP = bO
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = m.G1
	if rD == 0 {
		goto bt
	}
	dk = lO
	aH = lP
bu:
	rE = m.G1
	if rE == 0 {
		goto bv
	}
	fG = bR
	dm = dk
bw:
	rH = m.G1
	if rH == 0 {
		goto bx
	}
	fH = fG
by:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(ap == 11) != 0 {
		goto bz
	}
	lS = fH
bA:
	rL = m.G1
	if rL == 0 {
		goto bB
	}
	fI = lS
	d7 = aI
bC:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(ap == 12) != 0 {
		goto bD
	}
	fJ = fI
bE:
	rP = m.G1
	if rP == 0 {
		goto bF
	}
	iB = fJ
	fK = d7
bG:
	rR = m.G1
	if rR == 0 {
		goto bH
	}
	fL = iB
	fM = dm
	br = fK
q:
	rS = m.G1
	if rS == 0 {
		goto bI
	}
	iF = fL
	lX = fM
	lY = br
bJ:
	if iF != 0 {
		goto bK
	}
	lZ = 1
bL:
	rT = m.G1
	if rT != 0 {
		goto bM
	}
	l9 = lZ
bN:
	iG = iF
	ma = lX
	mb = lY
	mc = l9
bO:
	rU = m.G1
	if rU != 0 {
		goto bP
	}
	md = iG
bQ:
	iH = iG
	dn = md
	d8 = mb
	fN = mc
r:
	rV = m.G1
	if rV == 0 {
		goto bR
	}
	mg = iH
	mh = aN
	mi = aT
bS:
	rW = m.G1
	if rW != 0 {
		goto bT
	}
	mj = d8
bU:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = mg
	a6 = F
	a7 = dn
	bm = d8
	aV = h
	a8 = mh
	a9 = aZ
	ba = ap
	bb = mj
	bc = mi
	bd = fN
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
d:
	rX = m.G1
	if rX != 0 {
		goto bV
	}
	fO = aV + 11
bW:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(ba == 13) != 0 {
		goto bX
	}
	iJ = fO
bY:
	r1 = m.G1
	if r1 == 0 {
		N = a0
		G = a1
		ar = a2
		as = aU
		at = a3
		au = a4
		O = a5
		av = iJ
		P = a6
		Q = a7
		H = aV
		aw = a8
		ax = a9
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		goto b
	}
	cb = a0
	do = a1
	dp = a2
	cc = aU
	dq = a3
	dr = a4
	ds = a5
	ml = iJ
	bS = a6
	cd = a7
	iK = bm
	bT = aV
	dt = a8
	du = a9
	dv = ba
	dw = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
bZ:
	r2 = m.G1
	if r2 != 0 {
		goto b0
	}
	fP = bT + 11
b1:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(dv == 14) != 0 {
		goto b2
	}
	mn = fP
b3:
	r6 = m.G1
	if r6 == 0 {
		goto b4
	}
	fQ = cb
	fR = do
	fS = dp
	d9 = cc
	fT = dq
	fU = dr
	fV = ds
	mp = mn
	fW = bS
	fX = cd
	iM = iK
	ea = bT
	fY = dt
	eb = du
	fZ = dv
	f0 = dw
	f1 = dx
	f2 = dy
	f3 = dz
	f4 = dA
	f5 = dB
	f6 = dC
	f7 = dD
b5:
	r7 = m.G1
	if r7 != 0 {
		goto b6
	}
	f8 = ea + 11
b7:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(fZ == 15) != 0 {
		goto b8
	}
	mr = f8
b9:
	sb = m.G1
	if sb == 0 {
		goto ca
	}
	f9 = fQ
	ga = fR
	gb = fS
	ec = d9
	gc = fT
	gd = fU
	ge = fV
	mt = mr
	gf = fW
	gg = fX
	iN = iM
	ed = ea
	gh = fY
	gi = eb
	gj = fZ
	gk = f0
	gl = f1
	gm = f2
	gn = f3
	gp = f4
	gq = f5
	gr = f6
	gs = f7
cb:
	sc = m.G1
	if sc != 0 {
		goto cc
	}
	gt = ed + 11
cd:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(gj == 16) != 0 {
		goto ce
	}
	iO = gt
cf:
	sg = m.G1
	if sg == 0 {
		goto cg
	}
	ee = f9
	ef = ga
	eg = gb
	dE = ec
	eh = gc
	ei = gd
	ej = ge
	iP = iO
	ek = gf
	el = gg
	gu = iN
	dF = ed
	em = gh
	en = gi
	eo = gj
	ep = gk
	eq = gl
	er = gm
	es = gn
	et = gp
	eu = gq
	ev = gr
	ew = gs
s:
	sh = m.G1
	if sh != 0 {
		goto ch
	}
	gv = dF + 11
ci:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(eo == 17) != 0 {
		goto cj
	}
	iQ = gv
ck:
	sl = m.G1
	if sl == 0 {
		N = ee
		G = ef
		ar = eg
		as = dE
		at = eh
		au = ei
		O = ej
		av = iQ
		P = ek
		Q = el
		H = dF
		aw = em
		ax = en
		ay = eo
		az = ep
		aA = eq
		aB = er
		aC = es
		aD = et
		aE = eu
		aF = ev
		aG = ew
		goto b
	}
	ce = ee
	cf = ef
	bt = eg
	bU = dE
	bF = eh
	cg = ei
	bj = ej
	ch = iQ
	ci = ek
	bG = el
	gw = gu
	bH = dF
	cj = em
	ck = en
	cl = eo
	cm = ep
	cn = eq
	co = er
	cp = es
	cq = et
	cr = eu
	cs = ev
	ct = ew
j:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cl == 18) != 0 {
		goto cl
	}
cm:
	sp = m.G1
	if sp == 0 {
		goto cn
	}
	N = ce
	G = cf
	ar = bt
	as = bU
	at = bF
	au = cg
	O = bj
	av = ch
	P = ci
	Q = bG
	H = bH
	aw = cj
	ax = ck
	ay = cl
	az = cm
	aA = cn
	aB = co
	aC = cp
	aD = cq
	aE = cr
	aF = cs
	aG = ct
b:
	ss = m.G1
	if ss == 0 {
		goto co
	}
	mw = av
cp:
	mx = N
	my = O
	mz = mw
	mA = P
	mB = Q
	gz = H
cq:
	su = m.G1
	if su == 0 {
		goto cr
	}
	cu = my
	gA = mB
	gB = gz
k:
	sv = m.G1
	if sv == 0 {
		goto cs
	}
	mC = gA
ct:
	aJ = mC
	aK = gB
c:
	sx = m.G1
	if sx == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 88
	mH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(z)))
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(z)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	mP = *(*int32)(unsafe.Add(a, uint32(z)+32))
	mQ = *(*int32)(unsafe.Add(a, uint32(z)+36))
	mR = *(*int32)(unsafe.Add(a, uint32(z)+40))
	mS = *(*int32)(unsafe.Add(a, uint32(z)+44))
	mT = *(*int32)(unsafe.Add(a, uint32(z)+48))
	mU = *(*int32)(unsafe.Add(a, uint32(z)+52))
	mV = *(*int32)(unsafe.Add(a, uint32(z)+56))
	mW = *(*int32)(unsafe.Add(a, uint32(z)+60))
	mX = *(*int32)(unsafe.Add(a, uint32(z)+64))
	mY = *(*int32)(unsafe.Add(a, uint32(z)+68))
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+72))
	m0 = *(*int32)(unsafe.Add(a, uint32(z)+76))
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+80))
	m2 = *(*int32)(unsafe.Add(a, uint32(z)+84))
	m3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gC = mI
	ex = m3
	iS = mJ
	iT = mK
	iU = mL
	iV = mM
	iW = mN
	ey = mO
	iX = mP
	iY = mQ
	iZ = mR
	i0 = mS
	i1 = mT
	i2 = mU
	i3 = mV
	i4 = mW
	i5 = mX
	i6 = mY
	i7 = mZ
	i8 = m0
	i9 = m1
	ja = m2
	goto M
a:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = an
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = am
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 88
	m.StepsLeft = b
	return 0
N:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	jb = na
	goto O
P:
	nc = m.G0
	gD = nc - 16
	m.G0 = gD
	jc = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = jc
	jd = 1
	je = 2
	jf = jc
	jg = gD
	jh = jd
	ji = ey & je
	jj = ex - jd
	jk = ex - je
	jl = ey & -3
	goto Q
S:
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	ne = base.B2i32(uint32(ez) <= uint32(eB))
	if uint32(ez) <= uint32(eB) {
		mx = gE
		my = gF
		mz = eB
		mA = gG
		mB = gH
		gz = eA
		goto cq
	}
	jD = eB
	jE = ne
	jF = 0
	goto T
V:
	m.StepsLeft = b - 1
	ng = Fn3609(m, j, e, f)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = gI
		ab = gJ
		ac = c
		ad = eC
		ae = q
		af = s
		ag = aO
		ah = t
		ai = u
		aj = aP
		ak = v
		al = w
		am = x
		an = 0
		goto a
	}
	cv = ng
	goto W
X:
	if cv <= 0 {
		cu = d
		gA = cv
		gB = c
		goto k
	}
	dG = base.B2i32(cv != 1)
	goto Y
Z:
	if dG != 0 {
		ce = n
		cf = e
		bt = f
		bU = g
		bF = i
		cg = o
		bj = d
		ch = j
		ci = p
		bG = cv
		gw = dG
		bH = c
		cj = eC
		ck = q
		cl = r
		cm = s
		cn = aO
		co = t
		cp = u
		cq = aP
		cr = v
		cs = w
		ct = x
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	jH = base.I32_extend8_s(eD)
	if !(jH < 0) {
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(jH)
		jI = j + 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = jI
		C = jI
		bu = eD - 35
		bv = eD
		goto aa
	}
	ce = n
	cf = e
	bt = f
	bU = g
	bF = i
	cg = o
	bj = d
	ch = j
	ci = p
	bG = 1
	gw = dG
	bH = c
	cj = eD
	ck = q
	cl = r
	cm = s
	cn = aO
	co = t
	cp = u
	cq = aP
	cr = v
	cs = w
	ct = x
	goto j
ab:
	switch bu {
	case 0:
		c6 = n
		bC = e
		bD = f
		b3 = g
		bL = i
		c7 = o
		bk = d
		b4 = j
		c8 = p
		b5 = C
		fs = bu
		bE = c
		dZ = bv
		c9 = q
		da = r
		db = s
		dc = aO
		dd = t
		b6 = u
		de = aP
		b7 = v
		df = w
		dg = x
		goto aO
	default:
		a0 = n
		a1 = e
		a2 = f
		aU = g
		a3 = i
		a4 = o
		a5 = d
		bs = j
		a6 = p
		a7 = C
		bm = bu
		aV = c
		a8 = bv
		a9 = q
		ba = r
		bb = s
		bc = aO
		bd = t
		be = u
		bf = aP
		bg = v
		bh = w
		bi = x
		goto d
	case 5:
		ao = n
		k = e
		y = f
		A = g
		D = i
		I = o
		l = d
		b8 = j
		F = p
		aS = C
		ij = bu
		h = c
		ik = bv
		bM = q
		ap = r
		aY = s
		b9 = aO
		bN = t
		J = u
		bO = aP
		aq = v
		K = w
		L = x
		goto aU
	case 6:
		cb = n
		do = e
		dp = f
		cc = g
		dq = i
		dr = o
		ds = d
		ml = j
		bS = p
		cd = C
		iK = bu
		bT = c
		dt = bv
		du = q
		dv = r
		dw = s
		dx = aO
		dy = t
		dz = u
		dA = aP
		dB = v
		dC = w
		dD = x
		goto bZ
	case 56:
		f9 = n
		ga = e
		gb = f
		ec = g
		gc = i
		gd = o
		ge = d
		mt = j
		gf = p
		gg = C
		iN = bu
		ed = c
		gh = bv
		gi = q
		gj = r
		gk = s
		gl = aO
		gm = t
		gn = u
		gp = aP
		gq = v
		gr = w
		gs = x
		goto cb
	case 57:
	case 58:
		fQ = n
		fR = e
		fS = f
		d9 = g
		fT = i
		fU = o
		fV = d
		mp = j
		fW = p
		fX = C
		iM = bu
		ea = c
		fY = bv
		eb = q
		fZ = r
		f0 = s
		f1 = aO
		f2 = t
		f3 = u
		f4 = aP
		f5 = v
		f6 = w
		f7 = x
		goto b5
	}
	jJ = base.B2i32(e != C)
	if jJ != 0 {
		eE = jJ
		goto ac
	}
	nl = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(nl)
	sH = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sH
	sI = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = sI
	sJ = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(d))) = sJ
	aJ = -1
	aK = c
	goto c
ad:
	m.StepsLeft = b - 1
	nn = Fn3609(m, C, e, f)
	a = m.M
	b = m.StepsLeft
	jK = 1
	no = m.G1
	if no == jK {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = C
		ab = eE
		ac = c
		ad = bv
		ae = q
		af = s
		ag = aO
		ah = t
		ai = u
		aj = aP
		ak = v
		al = w
		am = x
		an = jK
		goto a
	}
	cw = nn
	goto ae
af:
	if cw <= 0 {
		cu = d
		gA = C
		gB = c
		goto k
	}
	if cw == 1 {
		goto cv
	}
	jL = aO
	jM = aP
cw:
	ce = n
	cf = e
	bt = f
	bU = g
	bF = i
	cg = o
	bj = d
	ch = j
	ci = p
	bG = cw + 1
	gw = eE
	bH = c
	cj = cw
	ck = q
	cl = r
	cm = s
	cn = jL
	co = t
	cp = u
	cq = jM
	cr = v
	cs = w
	ct = x
	goto j
cx:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(eG)
	jN = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jN
	cx = eF - 48
	cy = jN
	cz = eG
	aQ = eF
	goto ag
cv:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	eG = base.I32_extend8_s(eF)
	if 0 <= eG {
		goto cx
	}
	jL = eG
	jM = eF
	goto cw
ah:
	switch cx {
	case 0, 19, 29, 51, 72:
		jT = cy
		jU = cz
	case 1, 2, 3, 4, 5, 6, 7:
		goto cy
	default:
		cO = n
		cP = e
		cQ = f
		b1 = g
		cR = i
		cS = o
		cT = d
		fq = j
		cU = p
		cV = C
		dY = cx
		bB = c
		cW = cy
		cX = q
		cY = r
		cZ = s
		b2 = cz
		c0 = t
		c1 = u
		c2 = aQ
		c3 = v
		c4 = w
		c5 = x
		goto g
	case 32, 64:
		hN = n
		hO = e
		hP = f
		hQ = g
		fo = i
		fp = o
		hR = d
		lh = j
		hS = p
		hT = C
		hU = cx
		hV = c
		hW = cy
		hX = q
		hY = r
		hZ = s
		h0 = cz
		h1 = t
		h2 = u
		h3 = aQ
		h4 = v
		h5 = w
		h6 = x
		goto aH
	case 69:
		e7 = j
		he = C
		kv = cx
		bI = cy
		cH = cz
		goto at
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	nu = *(*int32)(unsafe.Add(a, _consts[86]))
	eJ = base.B2i32(f != nu)
	gR = jT
	cB = jU
	goto ai
cy:
	eH = e - C
	jO = 3
	if uint32(eH) < uint32(jO) {
		goto cA
	}
	eI = jO
cB:
	jP = c + 4
	jQ = 0
	if eI == jQ {
		goto cC
	}
	gK = eI
	cA = C
	dH = jQ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(nr)+uint32(_consts[87]))))
	if gL == -1 {
		gO = cA
		gP = dH
		goto u
	}
	if 7 < gL {
		gO = cA
		gP = dH
		goto u
	}
	gM = cA + 1
	gN = dH<<3 + gL
	if gK < 0 {
		cA = gM
		dH = gN
		goto t
	}
	jS = gK - 1
	if jS != 0 {
		gK = jS
		cA = gM
		dH = gN
		goto t
	}
	gO = gM
	gP = gN
u:
	*(*int32)(unsafe.Add(a, uint32(jP))) = gO - C
	gQ = gP
cD:
	ns = base.B2i32(127 < uint32(gQ))
	if 127 < uint32(gQ) {
		jT = eH
		jU = eI
		goto cz
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	cO = n
	cP = e
	cQ = f
	b1 = g
	cR = i
	cS = o
	cT = d
	fq = j
	cU = p
	cV = C
	dY = ns
	bB = c
	cW = eH
	cX = q
	cY = r
	cZ = s
	b2 = nt
	c0 = t
	c1 = u
	c2 = aQ
	c3 = v
	c4 = w
	c5 = x
	goto g
cA:
	eI = eH
	goto cB
cC:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR
	gQ = jR
	goto cD
aj:
	if eJ != 0 {
		jV = j
		eN = C
		gV = eJ
		eO = gR
		goto an
	}
	gS = -1
	m.StepsLeft = b - 1
	gT = Fn7055(m, c+12, e, d)
	a = m.M
	b = m.StepsLeft
	if gT == gS {
		aJ = gS
		aK = c
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(gT)
	nw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = gS
	eL = nw - j
	eM = gT
	goto ak
al:
	m.StepsLeft = b - 1
	ny = Fn7565(m, g, j, eL)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = eK
		ab = eL
		ac = c
		ad = eM
		ae = q
		af = s
		ag = cB
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 2
		goto a
	}
	gU = ny
	goto am
ao:
	eP = jV
	goto ap
aq:
	bV = 0
	nD = m.G1
	if nD == 2 {
		goto cE
	}
	dI = e
	jW = bV
	aM = d
	jX = bV
	bW = f
	eQ = g
	jY = bV
	jZ = bV
	eR = eP
	j0 = bV
	eS = i
	j1 = bV
cF:
	nU = m.G1
	if nU == 2 {
		goto cG
	}
	cC = bV
cH:
	n1 = m.G1
	if n1 == 0 {
		goto cI
	}
	gX = jW
	gY = jX
	bw = jY
	bx = jZ
	eU = j0
	cD = j1
cJ:
	n4 = m.G1
	if n4 == 0 {
		goto cK
	}
	gZ = gX
	eV = gY
cL:
	n5 = m.G1
	if n5 == 0 {
		goto cM
	}
	j4 = gZ
cN:
	cE = j4
	g0 = eV
	j5 = eU
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = m.G1
	if n6 != 0 {
		goto cP
	}
	bX = cE + bx
cQ:
	n7 = m.G1
	j6 = 0
	if base.B2i32(n7 == j6)|base.B2i32(cC == j6) != 0 {
		goto cR
	}
	eW = g0
cS:
	oa = m.G1
	if oa == 0 {
		goto cT
	}
	ka = cE
	kb = eW
cU:
	oc = m.G1
	if oc != 0 {
		goto cV
	}
	kc = cD
cW:
	by = kc
	g1 = kb
	eY = bX
v:
	od = m.G1
	if od == 0 {
		goto cX
	}
	eZ = dI
	bY = g1
cY:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(cC == 1) != 0 {
		goto cZ
	}
	g2 = eZ
c0:
	oh = m.G1
	if oh == 0 {
		goto c1
	}
	g3 = g2
c2:
	oj = m.G1
	if oj|g3 == 0 {
		goto c3
	}
	g4 = g3
	g5 = eY
c4:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(cC == 2) != 0 {
		goto c5
	}
	kf = g4
c6:
	on = m.G1
	if on == 0 {
		goto c7
	}
	kh = kf
	e1 = g5
c8:
	op = m.G1
	if op == 0 {
		goto c9
	}
	e2 = kh
da:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(cC == 3) != 0 {
		goto db
	}
	kr = e2
dc:
	o4 = m.G1
	if o4 != 0 {
		goto dd
	}
	hd = bw + 7
de:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(cC == 4) != 0 {
		goto df
	}
l:
	o8 = m.G1
	if o8 == 0 {
		goto dg
	}
	kt = bY
dh:
	dK = kt
f:
	pa = m.G1
	if pa == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pk = m.G1
	if pk == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = eP
		Z = p
		aa = eN
		ab = gV
		ac = c
		ad = eO
		ae = q
		af = s
		ag = cB
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 3
		goto a
	}
	e6 = ku
	goto ar
cE:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 48
	nH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(aW)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	nN = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	nO = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	nP = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	nQ = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	nR = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	nS = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	nT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dI = nT
	jW = nN
	aM = nM
	jX = nO
	bW = nJ
	eQ = nK
	jY = nP
	jZ = nQ
	eR = nI
	j0 = nR
	eS = nL
	j1 = nS
	goto cF
e:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = dP
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = eR
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = dM
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = dN
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(aX)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = dO
	*(*int32)(unsafe.Add(a, uint32(aX)+44)) = cD
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 48
	ku = 0
	goto w
cG:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	cC = n0
	goto cH
cI:
	n2 = m.G0
	dJ = n2 - 16
	m.G0 = dJ
	n3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = n3
	eT = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	gW = dJ - (eT+15)&-16
	m.G0 = gW
	if eT != 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	j2 = Fn7055(m, dJ+12, dI, aM)
	a = m.M
	b = m.StepsLeft
	j3 = -1
	gX = j2
	gY = j3
	bw = dJ
	bx = gW
	eU = base.B2i32(j2 == j3)
	cD = eT
	goto cJ
dj:
	base.MemoryFill(m, gW, int32(0), eT)
	goto dk
cK:
	if eU != 0 {
		dK = gY
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(gX)
	gZ = 1
	eV = base.B2i32(cD < 2)
	goto cL
cM:
	if eV != 0 {
		by = gZ
		g1 = eV
		eY = eU
		goto v
	}
	j4 = 1
	goto cN
cP:
	bX = j5
	goto cQ
cR:
	m.StepsLeft = b - 1
	n8 = Fn3609(m, bx, bX, bW)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		dL = dI
		dM = cE
		dN = g0
		dO = bX
		dP = 0
		goto e
	}
	eW = n8
	goto cS
cT:
	ob = base.B2i32(-2 < eW)
	if -2 < eW {
		by = cE
		g1 = ob
		eY = bX
		goto v
	}
	j7 = -1
	m.StepsLeft = b - 1
	j8 = Fn7055(m, bw+12, dI, aM)
	a = m.M
	b = m.StepsLeft
	if j8 == j7 {
		dK = j7
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(j8)
	eX = cE + 1
	j9 = base.B2i32(cD != eX)
	if cD != eX {
		cE = eX
		g0 = j9
		j5 = bX
		goto cO
	}
	ka = eX
	kb = j9
	goto cU
cV:
	kc = ka
	goto cW
cX:
	eZ = by + bx
	bY = -1
	goto cY
cZ:
	m.StepsLeft = b - 1
	of = Fn3609(m, bx, eZ, bW)
	a = m.M
	b = m.StepsLeft
	kd = 1
	og = m.G1
	if og == kd {
		dL = eZ
		dM = by
		dN = bY
		dO = eY
		dP = kd
		goto e
	}
	g2 = of
	goto c0
c1:
	if g2 != -1 {
		g3 = base.B2i32(1 < uint32(by))
		goto c2
	}
	oi = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+24)) = uint8(oi)
	sK = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = sK
	sL = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = sM
	dK = bY
	goto f
c3:
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	ke = base.B2i32(0 <= e0)
	if 0 <= e0 {
		kh = ke
		e1 = e0
		goto c8
	}
	g4 = ke
	g5 = e0
	goto c4
c5:
	m.StepsLeft = b - 1
	ol = Fn7565(m, eQ, bx, by)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		dL = g4
		dM = by
		dN = bY
		dO = g5
		dP = 2
		goto e
	}
	kf = ol
	goto c6
c7:
	kg = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kg == 0 {
		goto dl
	}
	if kg == bW {
		goto l
	}
	oo = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = oo
	sN = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = sN
	sO = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = sO
	sP = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = sP
	sQ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = sQ
	sR = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = sR
	dK = -1
	goto f
dl:
	*(*int32)(unsafe.Add(a, uint32(eS))) = bW
	goto l
c9:
	*(*int32)(unsafe.Add(a, uint32(bw))) = e1
	e2 = bw + 7
	goto da
db:
	g6 = 0
	or = m.G1
	if or == 2 {
		goto dm
	}
	bZ = e2
	e3 = 5
	g7 = 16915643
	e4 = bw
	ki = g6
	kj = g6
dn:
	oC = m.G1
	if oC == 2 {
		goto do
	}
	kk = g6
dp:
	oJ = m.G1
	if oJ == 0 {
		goto dq
	}
	e5 = ki
	aR = kj
dr:
	oL = m.G1
	if oL == 0 {
		goto ds
	}
	g9 = e3
	ha = e5
dt:
	oN = m.G1
	kp = 0
	if base.B2i32(oN == kp)|base.B2i32(kk == kp) != 0 {
		goto du
	}
	hb = ha
dv:
	oQ = m.G1
	if oQ == 0 {
		goto dw
	}
dx:
	hc = hb
x:
	oT = m.G1
	if oT == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o3 = m.G1
	if o3 == 1 {
		dL = e2
		dM = by
		dN = bY
		dO = e1
		dP = 3
		goto e
	}
	kr = kq
	goto dc
dm:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 24
	ov = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(cF)))
	ox = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	bZ = ow
	e3 = ox
	g7 = oy
	e4 = oz
	ki = oB
	kj = oA
	goto dn
dz:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bZ
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = ha
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 24
	kq = 0
	goto y
do:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	kk = oI
	goto dp
dq:
	oK = m.G0
	kl = oK - 32
	m.G0 = kl
	e5 = base.B2i32(bZ == 0)
	aR = kl
	goto dr
ds:
	if e5 == 0 {
		goto dA
	}
	kn = e5
dB:
	*(*int32)(unsafe.Add(a, uint32(aR))) = e4
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bZ
	oM = 520
	*(*uint16)(unsafe.Add(a, uint32(aR)+12)) = uint16(oM)
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = 4155
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = ko
	if bZ != 0 {
		goto dC
	}
	g8 = ko
dD:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = g8
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = g8
	g9 = aR + 4
	ha = kn
	goto dt
dA:
	km = -1
	if e3 <= 0 {
		hc = km
		goto x
	}
	kn = km
	goto dB
dC:
	g8 = e3 - 1
	goto dD
du:
	m.StepsLeft = b - 1
	oO = Fn7443(m, g9, g7, e4)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto dz
	}
	hb = oO
	goto dv
dw:
	if bZ == 0 {
		hc = hb
		goto x
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	oS = 0
	*(*uint8)(unsafe.Add(a, uint32(oR))) = uint8(oS)
	goto dx
dy:
	m.G0 = aR + 32
	kq = hc
	goto y
dd:
	hd = kr
	goto de
df:
	ks = 4
	m.StepsLeft = b - 1
	o6 = Fn7565(m, eQ, hd, ks)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		dL = hd
		dM = by
		dN = bY
		dO = e1
		dP = ks
		goto e
	}
	goto l
dg:
	o9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(eR))) = o9
	kt = 0
	goto dh
di:
	m.G0 = bw + 16
	ku = dK
	goto w
as:
	pm = base.B2i32(e6 == 0)
	if e6 == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = pm
		P = p
		Q = eN
		H = c
		aw = eO
		ax = q
		ay = r
		az = s
		aA = cB
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	aJ = -1
	aK = c
	goto c
au:
	if e != bI {
		pp = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
		dQ = base.B2i32(pp != 123)
		goto av
	}
	po = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(po)
	sS = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	sT = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = sT
	sU = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(d))) = sU
	aJ = -1
	aK = c
	goto c
aw:
	if dQ != 0 {
		k4 = e7
		ff = he
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7 + 3
	e8 = c + 12
	cI = -1
	goto ax
ay:
	cJ = 0
	ps = m.G1
	if ps == 2 {
		goto dE
	}
	bo = e
	kw = cJ
	kx = cJ
	bz = d
	hf = g
	ky = cJ
	e9 = e8
	kz = cJ
	hg = i
	kA = cJ
dF:
	pH = m.G1
	if pH == 2 {
		goto dG
	}
	kB = cJ
dH:
	pO = m.G1
	if pO == 0 {
		goto dI
	}
	ho = kw
	kL = kx
	kM = ky
	hp = kz
	dS = kA
dJ:
	pR = m.G1
	if pR == 0 {
		goto dK
	}
	hq = hp
dL:
	fc = ho
	dT = kL
	dU = kM
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = m.G1
	if base.B2i32(pS == 0)&base.B2i32(7 <= uint32(dU)) != 0 {
		goto dN
	}
	pT = m.G1
	kN = 0
	if base.B2i32(pT == kN)|base.B2i32(kB == kN) != 0 {
		goto dO
	}
	hr = fc
dP:
	pW = m.G1
	if pW == 0 {
		goto dQ
	}
	kY = hr
	kZ = dT
dR:
	pY = m.G1
	if pY == 0 {
		goto dS
	}
	k0 = kY
dT:
	pZ = m.G1
	if pZ != 0 {
		goto dU
	}
	sY = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(bz)+13)) = sY
	sZ = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = sZ
	s0 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(bz))) = s0
	k1 = -1
dV:
	fe = k1
m:
	p0 = m.G1
	if p0 == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qa = m.G1
	if qa == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = e8
		Z = p
		aa = cI
		ab = dQ
		ac = c
		ad = bI
		ae = q
		af = s
		ag = cH
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 4
		goto a
	}
	hA = k2
	goto az
dE:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 40
	pw = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(bn)))
	py = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	pD = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	pE = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	pF = *(*int32)(unsafe.Add(a, uint32(bn)+36))
	pG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = pG
	kw = pB
	kx = pC
	bz = pA
	hf = py
	ky = pD
	e9 = px
	kz = pF
	hg = pz
	kA = pE
	goto dF
dX:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = 0
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = e9
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bp)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(bp)+28)) = dU
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = dS
	*(*int32)(unsafe.Add(a, uint32(bp)+36)) = hq
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 40
	k2 = 0
	goto z
dG:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	kB = pN
	goto dH
dI:
	pP = m.G0
	fa = pP - 16
	m.G0 = fa
	hh = *(*int32)(unsafe.Add(a, uint32(e9)))
	if uint32(bo) <= uint32(hh) {
		cK = hh
		goto A
	}
	fb = hh
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	if base.B2i32(kC != 32)&base.B2i32(uint32(kC-14) < 4294967291) != 0 {
		cK = fb
		goto A
	}
	kD = fb + 1
	if kD != bo {
		fb = kD
		goto dY
	}
	cK = bo
A:
	kE = bo - cK
	kF = fa + 12
	kG = 0
	if kE == kG {
		goto dZ
	}
	hi = kE
	cL = cK
	dR = kG
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(pQ)+uint32(_consts[87]))))
	if hj == -1 {
		hm = cL
		hn = dR
		goto C
	}
	if 15 < hj {
		hm = cL
		hn = dR
		goto C
	}
	hk = cL + 1
	hl = dR<<4 + hj
	if hi < 0 {
		cL = hk
		dR = hl
		goto B
	}
	kI = hi - 1
	if kI != 0 {
		hi = kI
		cL = hk
		dR = hl
		goto B
	}
	hm = hk
	hn = hl
C:
	*(*int32)(unsafe.Add(a, uint32(kF))) = hm - cK
	kJ = hn
d0:
	kK = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	ho = kJ
	kL = cK
	kM = kK
	hp = base.B2i32(kK == 0)
	dS = fa
	goto dJ
dZ:
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH
	kJ = kH
	goto d0
dK:
	if hp != 0 {
		k0 = ho
		goto dT
	}
	hq = 0 - bo
	goto dL
dN:
	sV = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(bz)+14)) = sV
	sW = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = sW
	sX = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(bz))) = sX
	fe = -1
	goto m
dO:
	m.StepsLeft = b - 1
	pU = Fn7056(m, fc, hf, hg, bz)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		goto dX
	}
	hr = pU
	goto dP
dQ:
	if hr != 0 {
		fe = -1
		goto m
	}
	hs = dT + dU
	if uint32(bo) <= uint32(hs) {
		goto d1
	}
	fd = hs
	kO = dU + hq + dT
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = int32(*(*int8)(unsafe.Add(a, uint32(fd))))
	if kP == 32 {
		goto D
	}
	if 4294967291 <= uint32(kP-14) {
		goto D
	}
	b0 = fd
E:
	kS = bo - b0
	kT = dS + 12
	kU = 0
	if kS == kU {
		goto d3
	}
	ht = kS
	cM = b0
	dV = kU
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	hu = int32(*(*int8)(unsafe.Add(a, uint32(pX)+uint32(_consts[87]))))
	if hu == -1 {
		hx = cM
		hy = dV
		goto G
	}
	if 15 < hu {
		hx = cM
		hy = dV
		goto G
	}
	hv = cM + 1
	hw = dV<<4 + hu
	if ht < 0 {
		cM = hv
		dV = hw
		goto F
	}
	kW = ht - 1
	if kW != 0 {
		ht = kW
		cM = hv
		dV = hw
		goto F
	}
	hx = hv
	hy = hw
G:
	*(*int32)(unsafe.Add(a, uint32(kT))) = hx - b0
	hz = hy
d4:
	kX = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if kX != 0 {
		fc = hz
		dT = b0
		dU = kX
		goto dM
	}
	kY = hz
	kZ = b0
	goto dR
d1:
	b0 = hs
	goto E
d5:
	b0 = bo
	goto E
D:
	kQ = 1
	kR = kO + kQ
	if kR != 0 {
		fd = fd + kQ
		kO = kR
		goto d2
	}
	goto d5
d3:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV
	hz = kV
	goto d4
dS:
	*(*int32)(unsafe.Add(a, uint32(e9))) = kZ
	fe = 0
	goto m
dU:
	k1 = k0
	goto dV
dW:
	m.G0 = dS + 16
	k2 = fe
	goto z
aA:
	if hA != 0 {
		aJ = cI
		aK = c
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != hB {
		goto d6
	}
d7:
	s1 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+13)) = s1
	s2 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s2
	s3 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d))) = s3
	aJ = cI
	aK = c
	goto c
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB + 1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	qc = base.B2i32(k3 == 125)
	if k3 == 125 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = qc
		P = p
		Q = cI
		H = c
		aw = bI
		ax = q
		ay = r
		az = s
		aA = cH
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	goto d7
aC:
	fg = k4
	goto aD
aE:
	fh = 0
	qf = m.G1
	if qf == 2 {
		goto d8
	}
	fi = g
	hC = e
	bA = d
	fj = fg
	k5 = fh
	k6 = fh
	hD = i
	k7 = fh
d9:
	qs = m.G1
	if qs == 2 {
		goto ea
	}
	k8 = fh
eb:
	qz = m.G1
	if qz == 0 {
		goto ec
	}
	hE = hC
	hF = k5
	fk = k6
	dW = k7
ed:
	qB = m.G1
	if qB == 0 {
		goto ee
	}
	fl = hE
	hM = fk
ef:
	qE = m.G1
	ld = 0
	if base.B2i32(qE == ld)|base.B2i32(k8 == ld) != 0 {
		goto eg
	}
	le = fi
eh:
	qH = m.G1
	if qH == 0 {
		goto ei
	}
	lf = fl
ej:
	fm = lf
n:
	qI = m.G1
	if qI == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	qS = m.G1
	if qS == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = fg
		Z = p
		aa = ff
		ab = dQ
		ac = c
		ad = bI
		ae = q
		af = s
		ag = cH
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 5
		goto a
	}
	fn = lg
	goto aF
d8:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 32
	qj = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	qr = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	fi = qm
	hC = ql
	bA = qo
	fj = qk
	k5 = qr
	k6 = qq
	hD = qn
	k7 = qp
	goto d9
el:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = hM
	*(*int32)(unsafe.Add(a, uint32(bK)+28)) = hF
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 32
	lg = 0
	goto H
ea:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 4
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	k8 = qy
	goto eb
ec:
	qA = m.G0
	k9 = qA - 16
	m.G0 = k9
	la = *(*int32)(unsafe.Add(a, uint32(fj)))
	lb = la + 4
	hE = base.B2i32(uint32(lb) <= uint32(hC))
	hF = lb
	fk = la
	dW = k9
	goto ed
ee:
	if hE == 0 {
		goto em
	}
	hG = 4
	cN = fk
	dX = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	hH = int32(*(*int8)(unsafe.Add(a, uint32(qC)+uint32(_consts[87]))))
	if hH == -1 {
		hK = cN
		hL = dX
		goto J
	}
	if 15 < hH {
		hK = cN
		hL = dX
		goto J
	}
	hI = cN + 1
	hJ = dX<<4 + hH
	if hG < 0 {
		cN = hI
		dX = hJ
		goto I
	}
	lc = hG - 1
	if lc != 0 {
		hG = lc
		cN = hI
		dX = hJ
		goto I
	}
	hK = hI
	hL = hJ
J:
	*(*int32)(unsafe.Add(a, uint32(dW+12))) = hK - fk
	qD = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if qD != 4 {
		goto en
	}
	fl = -1
	hM = hL
	goto ef
em:
	s4 = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(bA)+15)) = s4
	s5 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = s5
	s6 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(bA))) = s6
	fm = -1
	goto n
en:
	s7 = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(bA)+15)) = s7
	s8 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = s8
	s9 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(bA))) = s9
	fm = -1
	goto n
eg:
	m.StepsLeft = b - 1
	qF = Fn7056(m, hM, fi, hD, bA)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		goto el
	}
	le = qF
	goto eh
ei:
	if le != 0 {
		fm = fl
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = hF
	lf = 0
	goto ej
ek:
	m.G0 = dW + 16
	lg = fm
	goto H
aG:
	qU = base.B2i32(fn == 0)
	if fn == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = qU
		P = p
		Q = ff
		H = c
		aw = bI
		ax = q
		ay = r
		az = s
		aA = cH
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	aJ = -1
	aK = c
	goto c
aI:
	h7 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if h7 != 0 {
		cO = hN
		cP = hO
		cQ = hP
		b1 = hQ
		cR = fo
		cS = fp
		cT = hR
		fq = h7
		cU = hS
		cV = hT
		dY = hU
		bB = hV
		cW = hW
		cX = hX
		cY = hY
		cZ = hZ
		b2 = h0
		c0 = h1
		c1 = h2
		c2 = h3
		c3 = h4
		c4 = h5
		c5 = h6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = 1
	li = h7
	goto aJ
aK:
	*(*uint8)(unsafe.Add(a, uint32(bB)+10)) = uint8(b2)
	qX = 92
	*(*uint8)(unsafe.Add(a, uint32(bB)+9)) = uint8(qX)
	fr = bB + 9
	goto aL
aM:
	m.StepsLeft = b - 1
	qZ = Fn7565(m, b1, fr, 2)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		R = cO
		S = cP
		T = cQ
		U = b1
		V = cR
		W = cS
		X = cT
		Y = fr
		Z = cU
		aa = cV
		ab = dY
		ac = bB
		ad = cW
		ae = cX
		af = cZ
		ag = b2
		ah = c0
		ai = c1
		aj = c2
		ak = c3
		al = c4
		am = c5
		an = 6
		goto a
	}
	h8 = qZ
	goto aN
aP:
	if b6 == 0 {
		ee = c6
		ef = bC
		eg = bD
		dE = b3
		eh = bL
		ei = c7
		ej = bk
		iP = b4
		ek = c8
		el = b5
		gu = fs
		dF = bE
		em = dZ
		en = c9
		eo = da
		ep = db
		eq = dc
		er = dd
		es = b6
		et = de
		eu = b7
		ev = df
		ew = dg
		goto s
	}
	if c9 != 0 {
		ee = c6
		ef = bC
		eg = bD
		dE = b3
		eh = bL
		ei = c7
		ej = bk
		iP = b4
		ek = c8
		el = b5
		gu = fs
		dF = bE
		em = dZ
		en = c9
		eo = da
		ep = db
		eq = dc
		er = dd
		es = b6
		et = de
		eu = b7
		ev = df
		ew = dg
		goto s
	}
	q3 = base.B2i32(uint32(bC) <= uint32(b5))
	if uint32(bC) <= uint32(b5) {
		ic = b4
		fv = b5
		id = q3
		ie = dZ
		goto o
	}
	ft = b4 + 2
	h9 = b7 - b4
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ft-1))))
	*(*uint8)(unsafe.Add(a, uint32(bE)+11)) = uint8(dh)
	lj = base.B2i32(dh == 10)
	if dh == 10 {
		ic = dh
		fv = ft
		id = lj
		ie = h9
		goto o
	}
	q4 = base.B2i32(0 <= base.I32_extend8_s(dh))
	if 0 <= base.I32_extend8_s(dh) {
		ia = q4
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fu == 0 {
		goto ep
	}
	q5 = base.B2i32(bD == fu)
	if bD == fu {
		ia = q5
		goto p
	}
	q6 = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = q6
	ta = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = ta
	tb = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = tb
	tc = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = tc
	td = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(bk))) = td
	aJ = -1
	aK = bE
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fv
	ig = ic
	fw = fv
	ih = id
	fx = ie
	goto aQ
eq:
	ic = ia
	fv = bC
	id = lj
	ie = ib
	goto o
p:
	lk = 1
	ib = h9 - lk
	if ib != 0 {
		ft = ft + lk
		h9 = ib
		goto eo
	}
	goto eq
ep:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bD
	ia = fu
	goto p
aR:
	m.StepsLeft = b - 1
	q8 = Fn7565(m, b3, 16975804, 4)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		R = c6
		S = bC
		T = bD
		U = b3
		V = bL
		W = c7
		X = bk
		Y = ig
		Z = c8
		aa = fw
		ab = ih
		ac = bE
		ad = fx
		ae = c9
		af = db
		ag = dc
		ah = dd
		ai = b6
		aj = de
		ak = b7
		al = df
		am = dg
		an = 7
		goto a
	}
	ii = q8
	goto aS
aT:
	N = c6
	G = bC
	ar = bD
	as = b3
	at = bL
	au = c7
	O = bk
	av = ii
	P = c8
	Q = fw
	H = bE
	aw = fx
	ax = 0
	ay = da
	az = db
	aA = dc
	aB = dd
	aC = b6
	aD = de
	aE = b7
	aF = df
	aG = dg
	goto b
aV:
	if bM != 0 {
		fF = b8
		d4 = ij
		d5 = ik
		dj = bM
		d6 = b9
		goto i
	}
	ca = b8 + 2
	rc = base.B2i32(uint32(k) <= uint32(ca))
	if uint32(k) <= uint32(ca) {
		fF = b8
		d4 = rc
		d5 = ca
		dj = bM
		d6 = b9
		goto i
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	rd = base.B2i32(ll != 63)
	if ll != 63 {
		fF = b8
		d4 = rd
		d5 = ca
		dj = bM
		d6 = b9
		goto i
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	ln = base.B2i32(lm != 35)
	if lm != 35 {
		iA = b8
		lG = ln
		lH = ca
		aZ = bM
		lI = b9
		goto bp
	}
	fy = base.B2i32(uint32(k) <= uint32(aS))
	il = ln
	im = ca
	goto aW
aX:
	if fy != 0 {
		lC = fy
		ix = il
		fC = im
		iy = bM
		fD = b9
		goto bi
	}
	lo = aS
	goto aY
a0:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(io)
	fz = base.B2i32(io != 92)
	bl = io
	bq = bP + 1
	goto a1
a2:
	if fz == 0 {
		goto er
	}
	rh = base.B2i32(bl == 41)
	if bl == 41 {
		ir = bP
		is = rh
		it = in
		goto a7
	}
	ls = base.B2i32(0 <= base.I32_extend8_s(bl))
	if 0 <= base.I32_extend8_s(bl) {
		lz = ls
		iv = bl
		iw = bP
		d3 = bq
		goto bf
	}
	lt = bq
	lu = ls
	lv = bP
es:
	ip = lt
	iq = lu
	bQ = lv
	goto a3
er:
	lt = bP
	lu = fz
	lv = bq
	goto es
a4:
	m.StepsLeft = b - 1
	rj = Fn3609(m, bQ, k, y)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = ip
		Z = F
		aa = aS
		ab = iq
		ac = h
		ad = bl
		ae = bQ
		af = aY
		ag = bq
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 8
		goto a
	}
	di = rj
	goto a5
a6:
	if di <= 0 {
		cu = l
		gA = aS
		gB = h
		goto k
	}
	lw = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	lx = base.B2i32(0 <= lw)
	if 0 <= lw {
		d1 = di
		fA = lx
		fB = bl
		d2 = bQ
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d0 == 0 {
		goto et
	}
	rm = base.B2i32(y == d0)
	if y == d0 {
		d1 = di
		fA = rm
		fB = d0
		d2 = bQ
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = rn
	te = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = te
	tf = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = tf
	tg = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = tg
	th = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(l))) = th
	aJ = -1
	aK = h
	goto c
et:
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	d1 = di
	fA = lx
	fB = d0
	d2 = bQ
	goto h
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bq
	goto a9
ba:
	m.StepsLeft = b - 1
	rq = Fn7565(m, A, 16975804, 4)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = ir
		Z = F
		aa = aS
		ab = is
		ac = h
		ad = bl
		ae = it
		af = aY
		ag = bq
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 9
		goto a
	}
	iu = rq
	goto bb
bc:
	N = ao
	G = k
	ar = y
	as = A
	at = D
	au = I
	O = l
	av = iu
	P = F
	Q = aS
	H = h
	aw = bl
	ax = 0
	ay = ap
	az = aY
	aA = bq
	aB = bN
	aC = J
	aD = bO
	aE = aq
	aF = K
	aG = L
	goto b
bd:
	ly = d1
	goto be
bg:
	lA = base.B2i32(uint32(d3) < uint32(k))
	if uint32(d3) < uint32(k) {
		bP = d3
		lp = lA
		lq = iv
		in = iw
		lr = bq
		goto aZ
	}
	lB = lA
	goto bh
bj:
	rw = 40
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(rw)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS
	fE = h + 11
	goto bk
bl:
	lD = 1
	m.StepsLeft = b - 1
	ry = Fn7565(m, A, fE, lD)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == lD {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fE
		Z = F
		aa = aS
		ab = ix
		ac = h
		ad = fC
		ae = iy
		af = aY
		ag = fD
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 10
		goto a
	}
	iz = ry
	goto bm
bn:
	N = ao
	G = k
	ar = y
	as = A
	at = D
	au = I
	O = l
	av = iz
	P = F
	Q = aS
	H = h
	aw = fC
	ax = 0
	ay = ap
	az = aY
	aA = fD
	aB = bN
	aC = J
	aD = bO
	aE = aq
	aF = K
	aG = L
	goto b
bo:
	lE = 0
	lF = base.B2i32(dj == lE) & base.B2i32(F != lE)
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = lF
	a6 = F
	a7 = aS
	bm = d4
	aV = h
	a8 = d5
	a9 = dj
	ba = ap
	bb = aY + lF
	bc = d6
	bd = bN
	be = J
	bf = bO
	bg = aq
	bh = K
	bi = L
	goto d
bq:
	lJ = 0
	lK = lJ
	lL = F + aY
	lM = K - iA
	lN = lJ
	goto br
bt:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dk = lQ - 105
	aH = lQ
	goto bu
bv:
	switch dk {
	case 0, 4:
		iG = bR
		ma = dk
		mb = aI
		mc = E
		goto bO
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		fL = bR
		fM = dk
		br = aI
		goto q
	case 15:
		iF = bR
		lX = dk
		lY = aI
		goto bJ
	default:
	}
	dl = 1
	switch aH - 41 {
	case 0, 17:
	default:
		fL = bR
		fM = dl
		br = aI
		goto q
	case 4:
		iH = bR
		dn = dl
		d8 = aI
		fN = E
		goto r
	}
	if E == 0 {
		goto eu
	}
	rF = base.B2i32(E != -1)
	if E != -1 {
		goto K
	}
	if J != 0 {
		goto K
	}
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = rF
	a6 = F
	a7 = dl
	bm = aI
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = aI
	bc = aT
	bd = E
	be = 0
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
eu:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = bR
	a6 = F
	a7 = dl
	bm = aI
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = aI
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
K:
	if E != 1 {
		goto ev
	}
	rG = base.B2i32(J == 0)
	if J != 0 {
		a0 = ao
		a1 = k
		a2 = y
		aU = A
		a3 = D
		a4 = I
		a5 = l
		bs = rG
		a6 = F
		a7 = dl
		bm = aI
		aV = h
		a8 = aN
		a9 = aZ
		ba = ap
		bb = aI
		bc = aT
		bd = E
		be = J
		bf = aH
		bg = aq
		bh = K
		bi = L
		goto d
	}
ev:
	fG = base.B2i32(aH != 58)
	dm = dl
	goto bw
bx:
	if fG != 0 {
		iB = fG
		fK = aI
		goto bG
	}
	fH = h + 11
	goto by
bz:
	lR = 1
	m.StepsLeft = b - 1
	rJ = Fn7565(m, A, fH, lR)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == lR {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fH
		Z = F
		aa = dm
		ab = aI
		ac = h
		ad = aN
		ae = aZ
		af = aY
		ag = aT
		ah = E
		ai = J
		aj = aH
		ak = aq
		al = K
		am = L
		an = 11
		goto a
	}
	lS = rJ
	goto bA
bB:
	if E == 1 {
		goto ew
	}
	lT = 0
ex:
	fI = L | lT
	d7 = h + 12
	goto bC
ew:
	lT = 2
	goto ex
bD:
	lU = 1
	m.StepsLeft = b - 1
	rN = Fn6967(m, d7, k, y, A, D, I, l, fI, lU)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == lU {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fI
		Z = F
		aa = dm
		ab = d7
		ac = h
		ad = aN
		ae = aZ
		af = aY
		ag = aT
		ah = E
		ai = J
		aj = aH
		ak = aq
		al = K
		am = L
		an = 12
		goto a
	}
	fJ = rN
	goto bE
bF:
	rQ = base.B2i32(0 <= fJ)
	if 0 <= fJ {
		gE = ao
		ez = k
		jm = y
		jn = A
		jo = D
		jp = I
		gF = l
		jq = rQ
		gG = F
		gH = dm
		jr = d7
		eA = h
		js = aN
		jt = aZ
		ju = ap
		jv = aY
		jw = aT
		jx = E
		jy = J
		jz = aH
		jA = aq
		jB = K
		jC = L
		goto R
	}
	aJ = -1
	aK = h
	goto c
bH:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iB
	a6 = F
	a7 = dm
	bm = fK
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = fK
	bc = aT
	bd = E
	be = base.B2i32(E == 1)
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
bI:
	lV = 0
	lW = base.B2i32(fL == lV)
	if lW == lV {
		goto ey
	}
	iC = aH - 97
	iD = base.B2i32(uint32(iC) <= 20)
	if iD == 0 {
		goto ez
	}
	iE = int32(1) << (uint(iC) % 32) & 1048585
	if iE == 0 {
		goto eA
	}
	iH = iE
	dn = 0
	d8 = br
	fN = E
	goto r
ey:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = lW
	a6 = F
	a7 = fM
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
ez:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iC
	a6 = F
	a7 = iD
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
eA:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iE
	a6 = F
	a7 = iD
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
bK:
	lZ = -1
	goto bL
bM:
	l9 = E
	goto bN
bP:
	md = ma
	goto bQ
bR:
	me = 1
	mf = aN + me
	iI = aT - me
	if iI != 0 {
		bR = dn
		lO = dn
		aI = d8
		aN = mf
		aT = iI
		E = fN
		lP = aH
		goto bs
	}
	mg = dn
	mh = mf
	mi = iI
	goto bS
bT:
	mj = aY
	goto bU
bV:
	fO = bs
	goto bW
bX:
	mk = 1
	m.StepsLeft = b - 1
	rZ = Fn7565(m, aU, fO, mk)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == mk {
		R = a0
		S = a1
		T = a2
		U = aU
		V = a3
		W = a4
		X = a5
		Y = fO
		Z = a6
		aa = a7
		ab = bm
		ac = aV
		ad = a8
		ae = a9
		af = bb
		ag = bc
		ah = bd
		ai = be
		aj = bf
		ak = bg
		al = bh
		am = bi
		an = 13
		goto a
	}
	iJ = rZ
	goto bY
b0:
	fP = ml
	goto b1
b2:
	mm = 1
	m.StepsLeft = b - 1
	r4 = Fn7565(m, cc, fP, mm)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == mm {
		R = cb
		S = do
		T = dp
		U = cc
		V = dq
		W = dr
		X = ds
		Y = fP
		Z = bS
		aa = cd
		ab = iK
		ac = bT
		ad = dt
		ae = du
		af = dw
		ag = dx
		ah = dy
		ai = dz
		aj = dA
		ak = dB
		al = dC
		am = dD
		an = 14
		goto a
	}
	mn = r4
	goto b3
b4:
	iL = base.B2i32(bS == 0)
	if bS == 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = du
		ay = dv
		az = dw
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	if du != 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = du
		ay = dv
		az = dw
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	mo = dw - 1
	if mo != 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = 0
		ay = dv
		az = mo
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd
	aJ = 0
	aK = bT
	goto c
b6:
	f8 = mp
	goto b7
b8:
	mq = 1
	m.StepsLeft = b - 1
	r9 = Fn7565(m, d9, f8, mq)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == mq {
		R = fQ
		S = fR
		T = fS
		U = d9
		V = fT
		W = fU
		X = fV
		Y = f8
		Z = fW
		aa = fX
		ab = iM
		ac = ea
		ad = fY
		ae = eb
		af = f0
		ag = f1
		ah = f2
		ai = f3
		aj = f4
		ak = f5
		al = f6
		am = f7
		an = 15
		goto a
	}
	mr = r9
	goto b9
ca:
	ms = base.B2i32(eb != 0)
	N = fQ
	G = fR
	ar = fS
	as = d9
	at = fT
	au = fU
	O = fV
	av = ms
	P = fW
	Q = fX
	H = ea
	aw = fY
	ax = eb - ms
	ay = fZ
	az = f0
	aA = f1
	aB = f2
	aC = f3
	aD = f4
	aE = f5
	aF = f6
	aG = f7
	goto b
cc:
	gt = mt
	goto cd
ce:
	mu = 1
	m.StepsLeft = b - 1
	se = Fn7565(m, ec, gt, mu)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == mu {
		R = f9
		S = ga
		T = gb
		U = ec
		V = gc
		W = gd
		X = ge
		Y = gt
		Z = gf
		aa = gg
		ab = iN
		ac = ed
		ad = gh
		ae = gi
		af = gk
		ag = gl
		ah = gm
		ai = gn
		aj = gp
		ak = gq
		al = gr
		am = gs
		an = 16
		goto a
	}
	iO = se
	goto cf
cg:
	N = f9
	G = ga
	ar = gb
	as = ec
	at = gc
	au = gd
	O = ge
	av = iO
	P = gf
	Q = gg
	H = ed
	aw = gh
	ax = gi + 1
	ay = gj
	az = gk
	aA = gl
	aB = gm
	aC = gn
	aD = gp
	aE = gq
	aF = gr
	aG = gs
	goto b
ch:
	gv = iP
	goto ci
cj:
	mv = 1
	m.StepsLeft = b - 1
	sj = Fn7565(m, dE, gv, mv)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == mv {
		R = ee
		S = ef
		T = eg
		U = dE
		V = eh
		W = ei
		X = ej
		Y = gv
		Z = ek
		aa = el
		ab = gu
		ac = dF
		ad = em
		ae = en
		af = ep
		ag = eq
		ah = er
		ai = es
		aj = et
		ak = eu
		al = ev
		am = ew
		an = 17
		goto a
	}
	iQ = sj
	goto ck
cl:
	m.StepsLeft = b - 1
	sn = Fn7565(m, bU, ch, bG)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		R = ce
		S = cf
		T = bt
		U = bU
		V = bF
		W = cg
		X = bj
		Y = ch
		Z = ci
		aa = bG
		ab = gw
		ac = bH
		ad = cj
		ae = ck
		af = cm
		ag = cn
		ah = co
		ai = cp
		aj = cq
		ak = cr
		al = cs
		am = ct
		an = 18
		goto a
	}
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = ch + bG
	gx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gx == 0 {
		goto eB
	}
	sq = base.B2i32(bt == gx)
	if bt == gx {
		N = ce
		G = cf
		ar = bt
		as = bU
		at = bF
		au = cg
		O = bj
		av = sq
		P = ci
		Q = bG
		H = bH
		aw = cj
		ax = ck
		ay = cl
		az = cm
		aA = cn
		aB = co
		aC = cp
		aD = cq
		aE = cr
		aF = cs
		aG = ct
		goto b
	}
	sr = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = sr
	ti = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = tj
	tk = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(bj))) = tl
	aJ = -1
	aK = bH
	goto c
eB:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bt
	N = ce
	G = cf
	ar = bt
	as = bU
	at = bF
	au = cg
	O = bj
	av = gx
	P = ci
	Q = bG
	H = bH
	aw = cj
	ax = ck
	ay = cl
	az = cm
	aA = cn
	aB = co
	aC = cp
	aD = cq
	aE = cr
	aF = cs
	aG = ct
	goto b
co:
	gy = *(*int32)(unsafe.Add(a, uint32(H)+12))
	st = base.B2i32(uint32(gy) < uint32(G))
	if uint32(gy) < uint32(G) {
		n = N
		e = G
		f = ar
		g = as
		i = at
		o = au
		d = O
		j = gy
		p = P
		gI = Q
		gJ = st
		c = H
		eC = aw
		q = ax
		r = ay
		s = az
		aO = aA
		t = aB
		u = aC
		aP = aD
		v = aE
		w = aF
		x = aG
		goto U
	}
	mw = gy
	goto cp
cr:
	iR = 0
	if mA == iR {
		aJ = iR
		aK = gz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz
	aJ = iR
	aK = gz
	goto c
cs:
	sw = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(cu)+24)) = sw
	tm = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(cu)+16)) = tm
	tn = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = tn
	to = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(cu))) = to
	mC = -1
	goto ct
cu:
	m.G0 = aK + 16
	m.StepsLeft = b
	return aJ
}
func Fn9203(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
