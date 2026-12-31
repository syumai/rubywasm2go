package p47

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p37"
	"math"
	"unsafe"
)

func Fn597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, A2, A3, A4, A5, A6, am, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf int32
	var Bg, Bh, Bi, an, rm, ew, b2, ai, mp, J, rn, af, at, L, ro, Bj int32
	var Bk, Bl, Bm, Bn, Bo, Bp, d, Bq, rp, rq, Br, b3, Bs, a0, Bt, Bu int32
	var Bv, Bw, rr, Bx, By, mq, Bz, rs, BA, mr, BB, BC, rt, b4, BD, BE int32
	var ru, BF, BG, rv, rw, ms, BH, BI, aT, BJ, ex, rx, gz, ry, mt, F int32
	var mu, BK, rz, rA, BL, BM, BN, BO, BP, BQ, BR, rB, BS, BT, BU, BV int32
	var BW, BX, BY, rC, BZ, B0, gA, B1, rD, B2, B3, mv, B4, B5, B6, B7 int32
	var B8, B9, rE, Ca, Cb, Cc, Cd, Ce, rF, Cf, c, Cg, Ch, b5, Ci, rG int32
	var Cj, rH, Ck, Cl, Cm, Cn, Co, gB, Cp, Cq, Cr, Cs, gC, mw, mx, rI int32
	var Ct, Cu, Cv, Cw, Cx, Cy, Cz, rJ, CA, CB, my, CC, rK, CD, CE, rL int32
	var CF, CG, CH, CI, CJ, CK, CL, gD, CM, CN, CO, rM, rN, CP, aU, CQ int32
	var CR, CS, rO, CT, CU, gE, gF, rP, mz, mA, CV, CW, CX, CY, CZ, C0 int32
	var C1, C2, ey, C3, C4, C5, C6, C7, C8, C9, rQ, Da, Db, rR, Dc, Dd int32
	var De, Df, Dg, Dh, rS, Di, Dj, Dk, Dl, Dm, Dn, mB, mC, gG, Do, Dp int32
	var Dq, ez, eA, Dr, rT, Ds, Dt, Du, mD, Dv, gH, Dw, ax, Dx, rU, Dy int32
	var Dz, D, DA, DB, a1, rV, DC, mE, DD, DE, DF, DG, DH, gI, DI, DJ int32
	var DK, DL, ay, N, rW, rX, DM, DN, DO, DP, DQ, DR, DS, mF, DT, rY int32
	var b6, a2, DU, DV, mG, mH, b7, DW, rZ, r0, mI, r1, DX, mJ, DY, mK int32
	var mL, DZ, D0, gJ, gK, mM, gL, D1, r2, D2, D3, r3, b8, b9, a3, ca int32
	var D4, r4, r5, r6, r7, D5, D6, mN, D7, r8, D8, D9, r9, sa, sb, sc int32
	var sd, Ea, Eb, Ec, Ed, Ee, Ef, gM, Eg, Eh, Ei, se, Ej, ao, Ek, sf int32
	var mO, El, Em, En, Eo, Ep, gN, Eq, Er, Es, Et, az, O, sg, sh, Eu int32
	var Ev, Ew, Ex, Ey, Ez, EA, mP, EB, si, cb, a4, EC, ED, mQ, mR, cc int32
	var EE, sj, sk, mS, sl, EF, mT, EG, mU, mV, EH, EI, gO, gP, mW, gQ int32
	var EJ, sm, EK, EL, sn, cd, ce, a5, cf, EM, so, sp, sq, sr, EN, EO int32
	var mX, EP, ss, EQ, ER, st, su, sv, sw, sx, ES, ET, EU, EV, EW, EX int32
	var gR, EY, EZ, E0, sy, E1, P, E2, mY, E3, E4, E5, E6, E7, gS, E8 int32
	var E9, Fa, Fb, aA, Q, sz, sA, Fc, Fd, Fe, Ff, Fg, Fh, Fi, mZ, Fj int32
	var sB, cg, a6, Fk, Fl, m0, m1, ch, Fm, sC, sD, m2, sE, Fn, m3, Fo int32
	var m4, m5, Fp, Fq, gT, gU, m6, gV, Fr, sF, Fs, Ft, sG, ci, cj, a7 int32
	var ck, Fu, sH, sI, sJ, sK, Fv, Fw, m7, Fx, sL, Fy, Fz, sM, sN, sO int32
	var sP, sQ, FA, FB, FC, FD, FE, FF, gW, FG, FH, FI, sR, FJ, G, FK int32
	var m8, FL, FM, FN, FO, FP, gX, FQ, FR, FS, FT, aB, R, sS, sT, FU int32
	var FV, FW, FX, FY, FZ, F0, m9, F1, sU, cl, a8, F2, F3, na, nb, cm int32
	var F4, sV, sW, nc, sX, F5, nd, F6, ne, nf, F7, F8, gY, gZ, ng, g0 int32
	var F9, sY, Ga, Gb, sZ, cn, co, a9, cp, Gc, s0, s1, s2, s3, Gd, Ge int32
	var nh, Gf, s4, Gg, Gh, s5, s6, s7, s8, s9, Gi, Gj, Gk, Gl, Gm, Gn int32
	var g1, Go, Gp, Gq, ta, Gr, w, Gs, ni, Gt, Gu, Gv, Gw, Gx, g2, Gy int32
	var Gz, GA, GB, aC, S, tb, tc, GC, GD, GE, GF, GG, GH, GI, nj, GJ int32
	var td, cq, ba, GK, GL, nk, nl, cr, GM, te, tf, nm, tg, GN, nn, GO int32
	var no, np, GP, GQ, g3, g4, nq, g5, GR, th, GS, GT, ti, cs, ct, bb int32
	var cu, GU, tj, tk, tl, tm, GV, GW, nr, GX, tn, GY, GZ, to, tp, tq int32
	var tr, ts, G3, G4, G5, G6, G7, G8, g6, G9, Ha, Hb, tt, Hc, t, Hd int32
	var ns, He, Hf, Hg, Hh, Hi, g7, Hj, Hk, Hl, Hm, aD, T, tu, tv, Hn int32
	var Ho, Hp, Hq, Hr, Hs, Ht, nt, Hu, tw, cv, bc, Hv, Hw, nu, nv, cw int32
	var Hx, tx, ty, nw, tz, Hy, nx, Hz, ny, nz, HA, HB, g8, g9, nA, ha int32
	var HC, tA, HD, HE, tB, cx, cy, bd, cz, HF, tC, tD, tE, tF, HG, HH int32
	var nB, HI, tG, HJ, HK, tH, tI, tJ, tK, tL, HL, HM, HN, HO, HP, HQ int32
	var hb, HR, HS, HT, tM, HU, u, HV, nC, HW, HX, HY, HZ, H0, hc, H1 int32
	var H2, H3, H4, aE, U, tN, tO, H5, H6, H7, H8, H9, Ia, Ib, nD, Ic int32
	var tP, cA, be, Id, Ie, nE, nF, cB, If, tQ, tR, nG, tS, Ig, nH, Ih int32
	var nI, nJ, Ii, Ij, hd, he, nK, hf, Ik, tT, Il, Im, tU, cC, cD, bf int32
	var cE, In, tV, tW, tX, tY, Io, Ip, nL, Iq, tZ, Ir, Is, t0, t1, t2 int32
	var t3, t4, It, Iu, Iv, Iw, Ix, Iy, hg, Iz, IA, IB, t5, IC, v, ID int32
	var nM, IE, IF, IG, IH, II, hh, IJ, IK, IL, IM, aF, V, t6, t7, IN int32
	var IO, IP, IQ, IR, IS, IT, nN, IU, t8, cF, bg, IV, IW, nO, nP, cG int32
	var IX, t9, ua, nQ, ub, IY, nR, IZ, nS, nT, I0, I1, hi, hj, nU, hk int32
	var I2, uc, I3, I4, ud, cH, cI, bh, cJ, I5, ue, uf, ug, uh, I6, I7 int32
	var nV, I8, ui, I9, Ja, uj, uk, ul, um, un, Jb, Jc, Jd, Je, Jf, Jg int32
	var hl, Jh, Ji, Jj, uo, Jk, x, Jl, Jm, eB, Jn, up, Jo, Jp, Jq, nW int32
	var Jr, nX, Js, Jt, eC, Ju, eD, Jv, Jw, Jx, Jy, Jz, cK, JA, JB, JC int32
	var JD, JE, JF, nY, cL, hm, uq, hn, ho, JG, JH, JI, JJ, JK, JL, JM int32
	var eE, JN, JO, hp, hq, bi, JP, ur, JQ, JR, us, JS, JT, hr, JU, ut int32
	var JV, JW, nZ, uu, JX, JY, uv, uw, JZ, hs, ht, hu, J0, J1, J2, eF int32
	var J3, n0, J4, J5, hv, J6, J7, J8, hw, J9, ux, hx, hy, hz, hA, hB int32
	var Ka, Kb, Kc, Kd, Ke, Kf, cM, Kg, Kh, Ki, uy, Kj, y, Kk, Kl, Km int32
	var uz, Kn, hC, Ko, Kp, eG, Kq, uA, Kr, Ks, Kt, n1, Ku, n2, Kv, Kw int32
	var eH, Kx, eI, Ky, Kz, KA, KB, KC, cN, KD, KE, KF, KG, KH, KI, n3 int32
	var cO, hD, uB, hE, hF, KJ, KK, KL, KM, KN, KO, KP, eJ, KQ, KR, hG int32
	var hH, bj, KS, uC, KT, KU, uD, KV, KW, hI, KX, uE, KY, KZ, n4, uF int32
	var K0, K1, uG, uH, K2, hJ, hK, hL, K3, K4, K5, eK, K6, n5, K7, K8 int32
	var hM, K9, La, Lb, hN, Lc, uI, hO, hP, hQ, hR, hS, Ld, Le, Lf, Lg int32
	var Lh, Li, cP, Lj, Lk, Ll, uJ, Lm, hT, Ln, Lo, Lp, uK, uL, B, Lq int32
	var hU, Lr, Ls, eL, Lt, uM, Lu, Lv, Lw, n6, Lx, n7, Ly, Lz, eM, LA int32
	var eN, LB, LC, LD, LE, LF, cQ, LG, LH, LI, LJ, LK, LL, n8, cR, hV int32
	var uN, hW, hX, LM, LN, LO, LP, LQ, LR, LS, eO, LT, LU, hY, hZ, bk int32
	var LV, uO, LW, LX, uP, LY, LZ, h0, L0, uQ, L2, L6, n9, uR, L9, Ma int32
	var uS, uT, Mb, h1, h2, h3, Mc, Md, Me, eP, Mf, oa, Mg, Mh, h4, Mi int32
	var Mj, Mk, h5, Ml, uU, h6, h7, h8, h9, ia, Mm, Mn, Mo, Mp, Mq, Mr int32
	var cS, Ms, Mt, Mu, uV, Mv, ib, Mw, Mx, My, uW, uX, eQ, Mz, ic, MA int32
	var MB, eR, MC, uY, MD, ME, MF, ob, MG, oc, MH, MI, eS, MJ, eT, MK int32
	var ML, MM, MN, MO, cT, MP, MQ, MR, MS, MT, MU, od, cU, id, uZ, ie int32
	var ig, MV, MW, MX, MY, MZ, M0, M1, eU, M2, M3, ih, ii, bl, M4, u0 int32
	var M5, M6, u1, M7, M8, ij, M9, u2, Na, Nb, oe, u3, Nc, Nd, u4, u5 int32
	var Ne, ik, il, im, Nf, Ng, Nh, eV, Ni, of, Nj, Nk, in, Nl, Nm, Nn int32
	var io, No, u6, ip, iq, ir, is, it, Np, Nq, Nr, Ns, Nt, Nu, cV, Nv int32
	var Nw, Nx, u7, Ny, iu, Nz, NA, NB, u8, u9, eW, NC, iv, ND, NE, eX int32
	var NF, va, NG, NH, NI, og, NJ, oh, NK, NL, eY, NM, eZ, NN, NO, NP int32
	var NQ, NR, cW, NS, NT, NU, NV, NW, NX, oi, cX, iw, vb, ix, iy, NY int32
	var NZ, N0, N1, N2, N3, N4, e0, N5, N6, iz, iA, bm, N7, vc, N8, N9 int32
	var vd, Oa, Ob, iB, Oc, ve, Od, Oe, oj, vf, Of, Og, vg, vh, Oh, iC int32
	var iD, iE, Oi, Oj, Ok, e1, Ol, ok, Om, On, iF, Oo, Op, Oq, iG, Or int32
	var vi, iH, iI, iJ, iK, iL, Os, Ot, Ou, Ov, Ow, Ox, cY, Oy, Oz, OA int32
	var vj, OB, iM, OC, OD, OE, vk, vl, e2, OF, iN, OG, OH, e3, OI, vm int32
	var OJ, OK, OL, ol, OM, om, ON, OO, e4, OP, e5, OQ, OR, OS, OT, OU int32
	var cZ, OV, OW, OX, OY, OZ, O0, on, c0, iO, vn, iP, iQ, O1, O2, O3 int32
	var O4, O5, O6, O7, e6, O8, O9, iR, iS, bn, Pa, vo, Pb, Pc, vp, Pd int32
	var Pe, iT, Pf, vq, Pg, Ph, oo, vr, Pi, Pj, vs, vt, Pk, iU, iV, iW int32
	var Pl, Pm, Pn, e7, Po, op, Pp, Pq, iX, Pr, Ps, Pt, iY, Pu, vu, iZ int32
	var i0, i1, i2, i3, Pv, Pw, Px, Py, Pz, PA, c1, PB, PC, PD, vv, PE int32
	var i4, PF, PG, PH, vw, vx, e8, PI, i5, PJ, PK, e9, PL, vy, PM, PN int32
	var PO, oq, PP, or, PQ, PR, fa, PS, fb, PT, PU, PV, PW, PX, fc, PY int32
	var PZ, P0, P1, P2, c2, os, vz, ot, ou, P3, P4, P5, P6, P7, P8, P9 int32
	var c3, Qa, Qb, vA, fd, Qc, vB, vC, Qd, Qe, c4, Qf, Qg, fe, Qh, vD int32
	var Qi, Qj, vE, Qk, ov, Ql, ff, Qm, vF, fg, vG, Qn, vH, Qo, Qp, Qq int32
	var vI, i6, Qr, Qs, vJ, Qt, Qu, i7, Qv, Qw, Qx, vK, Qy, fh, fi, fj int32
	var fk, Qz, QA, QB, QC, QD, QE, fl, QF, QG, QH, vL, QI, i8, QJ, QK int32
	var QL, vM, ow, c5, QM, QN, fm, QO, vN, QP, QQ, QR, ox, QS, oy, QT int32
	var QU, i9, QV, QW, QX, vO, QY, QZ, fn, Q0, vP, Q1, Q2, Q3, oz, Q4 int32
	var oA, Q5, Q6, c6, ja, bo, Q7, Q8, Q9, c7, Ra, Rb, c8, Rc, vQ, Rd int32
	var fo, Re, Rf, Rg, Rh, Ri, c9, Rj, Rk, Rl, Rm, Rn, Ro, bp, fp, jb int32
	var vR, vS, oB, Rp, Rq, Rr, Rs, Rt, Ru, Rv, fq, Rw, Rx, vT, Ry, Rz int32
	var oC, da, RA, RB, jc, RC, vU, RD, RE, fr, RF, RG, fs, RH, RI, vV int32
	var RJ, jd, RK, RL, RM, oD, RN, RO, RP, je, jf, jg, jh, ji, RQ, RR int32
	var RS, RT, RU, RV, db, RW, RX, RY, RZ, R0, R1, R2, oE, R3, ap, vW int32
	var jj, ft, aG, q, au, r, s, R4, R5, dc, R6, vX, R7, vY, R8, R9 int32
	var Sa, Sb, Sc, jk, Sd, Se, Sf, Sg, jl, oF, oG, vZ, Sh, Si, Sj, Sk int32
	var Sl, Sm, Sn, v0, So, Sp, oH, Sq, v1, Sr, Ss, v2, St, Su, Sv, Sw int32
	var Sx, Sy, Sz, jm, SA, SB, SC, v3, SD, aV, SE, SF, SG, v4, SH, SI int32
	var jn, jo, v5, oI, oJ, SJ, SK, SL, SM, SN, SO, SP, SQ, fu, SR, SS int32
	var ST, SU, SV, SW, SX, v6, SY, SZ, v7, S0, S1, S2, S3, S4, S5, v8 int32
	var S6, S7, S8, S9, Ta, Tb, oK, oL, jp, Tc, Td, Te, fv, fw, Tf, v9 int32
	var Tg, Th, Ti, oM, Tj, jq, Tk, av, Tl, wa, Tm, Tn, aj, To, Tp, aW int32
	var wb, Tq, oN, Tr, Ts, Tt, Tu, Tv, jr, Tw, Tx, Ty, Tz, aH, W, wc int32
	var wd, TA, TB, TC, TD, TE, TF, TG, oO, TH, we, dd, bq, TI, TJ, oP int32
	var oQ, de, TK, wf, wg, oR, wh, TL, oS, TM, oT, oU, TN, TO, js, jt int32
	var oV, ju, TP, wi, TQ, TR, wj, df, dg, br, dh, TS, wk, wl, wm, wn int32
	var TT, TU, oW, TV, wo, TW, TX, wp, wq, wr, ws, wt, TY, TZ, T0, T1 int32
	var T2, T3, jv, T4, T5, T6, wu, T7, aI, T8, wv, oX, T9, Ua, Ub, Uc int32
	var Ud, jw, Ue, Uf, Ug, Uh, aJ, X, ww, wx, Ui, Uj, Uk, Ul, Um, Un int32
	var Uo, oY, Up, wy, di, bs, Uq, Ur, oZ, o0, dj, Us, wz, wA, o1, wB int32
	var Ut, o2, Uu, o3, o4, Uv, Uw, jx, jy, o5, jz, Ux, wC, Uy, Uz, wD int32
	var dk, dl, bt, dm, UA, wE, wF, wG, wH, UB, UC, o6, UD, wI, UE, UF int32
	var wJ, wK, wL, wM, wN, UG, UH, UI, UJ, UK, UL, jA, UM, UN, UO, wO int32
	var UP, A, UQ, o7, UR, US, UT, UU, UV, jB, UW, UX, UY, UZ, aK, Y int32
	var wP, wQ, U0, U1, U2, U3, U4, U5, U6, o8, U7, wR, dn, bu, U8, U9 int32
	var o9, pa, do, Va, wS, wT, pb, wU, Vb, pc, Vc, pd, pe, Vd, Ve, jC int32
	var jD, pf, jE, Vf, wV, Vg, Vh, wW, dp, dq, bv, dr, Vi, wX, wY, wZ int32
	var w0, Vj, Vk, pg, Vl, w1, Vm, Vn, w2, w3, w4, w5, w6, Vo, Vp, Vq int32
	var Vr, Vs, Vt, jF, Vu, Vv, Vw, w7, Vx, ag, Vy, ph, Vz, VA, VB, VC int32
	var VD, jG, VE, VF, VG, VH, aL, Z, w8, w9, VI, VJ, VK, VL, VM, VN int32
	var VO, pi, VP, xa, ds, bw, VQ, VR, pj, pk, dt, VS, xb, xc, pl, xd int32
	var VT, pm, VU, pn, po, VV, VW, jH, jI, pp, jJ, VX, xe, VY, VZ, xf int32
	var du, dv, bx, dw, V0, xg, xh, xi, xj, V1, V2, pq, V3, xk, V4, V5 int32
	var xl, xm, xn, xo, xp, V6, V7, V8, V9, Wa, Wb, jK, Wc, Wd, We, xq int32
	var Wf, K, Wg, pr, Wh, Wi, Wj, Wk, Wl, jL, Wm, Wn, Wo, Wp, aM, aa int32
	var xr, xs, Wq, Wr, Ws, Wt, Wu, Wv, Ww, ps, Wx, xt, dx, by, Wy, Wz int32
	var pt, pu, dy, WA, xu, xv, pv, xw, WB, pw, WC, px, py, WD, WE, jM int32
	var jN, pz, jO, WF, xx, WG, WH, xy, dz, dA, bz, dB, WI, xz, xA, xB int32
	var xC, WJ, WK, pA, WL, xD, WM, WN, xE, xF, xG, xH, xI, WO, WP, WQ int32
	var WR, WS, WT, jP, WU, WV, WW, xJ, WX, C, WY, WZ, fx, W0, xK, W1 int32
	var W2, W3, pB, W4, pC, W5, W6, fy, W7, fz, W8, W9, Xa, Xb, Xc, dC int32
	var Xd, Xe, Xf, Xg, Xh, Xi, pD, dD, jQ, xL, jR, jS, Xj, Xk, Xl, Xm int32
	var Xn, Xo, Xp, fA, Xq, Xr, jT, jU, bA, Xs, xM, Xt, Xu, xN, Xv, Xw int32
	var jV, Xx, xO, Xy, Xz, pE, xP, XA, XB, xQ, xR, XC, jW, jX, jY, XD int32
	var XE, XF, fB, XG, pF, XH, XI, jZ, XJ, XK, XL, j0, XM, xS, j1, j2 int32
	var j3, j4, j5, XN, XO, XP, XQ, XR, XS, dE, XT, XU, XV, xT, XW, dF int32
	var XX, XY, XZ, xU, X0, X1, fC, X2, xV, X3, X4, X5, pG, X6, pH, X7 int32
	var X8, fD, X9, fE, Ya, Yb, Yc, Yd, Ye, dG, Yf, Yg, Yh, Yi, Yj, Yk int32
	var pI, dH, j6, xW, j7, j8, Yl, Ym, Yn, Yo, Yp, Yq, Yr, fF, Ys, Yt int32
	var j9, ka, bB, Yu, xX, Yv, Yw, xY, Yx, Yy, kb, Yz, xZ, YA, YB, pJ int32
	var x0, YC, YD, x1, x2, YE, kc, kd, ke, YF, YG, YH, fG, YI, pK, YJ int32
	var YK, kf, YL, YM, YN, kg, YO, x3, kh, ki, kj, kk, kl, YP, YQ, YR int32
	var YS, YT, YU, dI, YV, YW, YX, x4, YY, H, YZ, Y0, Y1, x5, Y2, km int32
	var Y3, Y4, fH, Y5, x6, Y6, Y7, Y8, pL, Y9, pM, Za, Zb, fI, Zc, fJ int32
	var Zd, Ze, Zf, Zg, Zh, dJ, Zi, Zj, Zk, Zl, Zm, Zn, pN, dK, kn, x7 int32
	var ko, kp, Zo, Zp, Zq, Zr, Zs, Zt, Zu, fK, Zv, Zw, kq, kr, bC, Zx int32
	var x8, Zy, Zz, x9, ZA, ZB, ks, ZC, ya, ZD, ZE, pO, yb, ZF, ZG, yc int32
	var yd, ZH, kt, ku, kv, ZI, ZJ, ZK, fL, ZL, pP, ZM, ZN, kw, ZO, ZP int32
	var ZQ, kx, ZR, ye, ky, kz, kA, kB, kC, ZS, ZT, ZU, ZV, ZW, ZX, dL int32
	var ZY, ZZ, Z0, yf, Z1, kD, Z2, Z3, Z4, yg, yh, aN, Z5, kE, Z6, Z7 int32
	var fM, Z8, yi, Z9, aaa, aab, pQ, aac, pR, aad, aae, fN, aaf, fO, aag, aah int32
	var aai, aaj, aak, fP, aal, aam, aan, aao, aap, dM, pS, yj, pT, pU, aaq, aar int32
	var aas, aat, aau, aav, aaw, dN, aax, aay, yk, fQ, aaz, yl, ym, aaA, aaB, dO int32
	var aaC, aaD, fR, aaE, yn, aaF, aaG, yo, aaH, pV, aaI, fS, aaJ, yp, fT, yq int32
	var aaK, yr, aaL, aaM, aaN, ys, kF, aaO, aaP, yt, aaQ, aaR, kG, aaS, aaT, aaU int32
	var yu, aaV, fU, fV, fW, fX, aaW, aaX, aaY, aaZ, aa0, aa1, fY, aa2, aa3, aa4 int32
	var yv, aa5, kH, aa6, aa7, aa8, yw, pW, dP, aa9, aba, fZ, abb, yx, abc, abd int32
	var abe, pX, abf, pY, abg, abh, kI, abi, abj, abk, yy, abl, abm, f0, abn, yz int32
	var abo, abp, abq, pZ, abr, p0, abs, abt, dQ, kJ, bD, abu, abv, abw, dR, abx int32
	var aby, dS, abz, yA, abA, f1, abB, abC, abD, abE, abF, dT, abG, abH, abI, abJ int32
	var abK, abL, bE, f2, kK, yB, yC, p1, abM, abN, abO, abP, abQ, abR, abS, f3 int32
	var abT, abU, yD, abV, abW, p2, dU, abX, abY, kL, abZ, yE, ab0, ab1, f4, ab2 int32
	var ab3, f5, ab4, ab5, yF, ab6, kM, ab7, ab8, ab9, p3, aca, acb, acc, kN, kO int32
	var kP, kQ, kR, acd, ace, acf, acg, ach, aci, dV, acj, ack, acl, acm, acn, aco int32
	var acp, p4, acq, aX, yG, kS, f6, aq, z, acr, acs, dW, act, yH, acu, yI int32
	var acv, acw, acx, acy, acz, kT, acA, acB, acC, acD, kU, p5, p6, yJ, acE, acF int32
	var acG, acH, acI, acJ, acK, yK, acL, acM, p7, acN, yL, acO, acP, yM, acQ, acR int32
	var acS, acT, acU, acV, acW, kV, acX, acY, acZ, yN, ac0, aY, ac1, ac2, ac3, yO int32
	var ac4, ac5, kW, kX, yP, p8, p9, ac6, ac7, ac8, ac9, ada, adb, adc, add, f7 int32
	var ade, adf, adg, adh, adi, adj, adk, yQ, adl, adm, yR, adn, ado, adp, adq, adr int32
	var ads, yS, adt, adu, adv, adw, adx, ady, qa, qb, aO, adz, adA, adB, f8, aZ int32
	var adC, yT, adD, adE, adF, qc, adG, kY, adH, adI, yU, adJ, adK, ak, adL, yV int32
	var qd, adM, qe, adN, adO, adP, adQ, adR, kZ, adS, adT, adU, adV, aP, ab, yW int32
	var yX, adW, adX, adY, adZ, ad0, ad1, ad2, qf, ad3, yY, dX, bF, ad4, ad5, qg int32
	var qh, dY, ad6, yZ, y0, qi, y1, ad7, qj, ad8, qk, ql, ad9, aea, k0, k1 int32
	var qm, k2, aeb, y2, aec, aed, y3, dZ, d0, bG, d1, aee, y4, y5, y6, y7 int32
	var aef, aeg, qn, aeh, y8, aei, aej, y9, za, zb, zc, zd, aek, ael, aem, aen int32
	var aeo, aep, k3, aeq, aer, aes, ze, aet, aw, aeu, zf, qo, aev, aew, aex, aey int32
	var aez, k4, aeA, aeB, aeC, aeD, aQ, ac, zg, zh, aeE, aeF, aeG, aeH, aeI, aeJ int32
	var aeK, qp, aeL, zi, d2, bH, aeM, aeN, qq, qr, d3, aeO, zj, zk, qs, zl int32
	var aeP, qt, aeQ, qu, qv, aeR, aeS, k5, k6, qw, k7, aeT, zm, aeU, aeV, zn int32
	var d4, d5, bI, d6, aeW, zo, zp, zq, zr, aeX, aeY, qx, aeZ, zs, ae0, ae1 int32
	var zt, zu, zv, zw, zx, ae2, ae3, ae4, ae5, ae6, ae7, k8, ae8, ae9, afa, zy int32
	var afb, ar, afc, qy, afd, afe, aff, afg, afh, k9, afi, afj, afk, afl, aR, ad int32
	var zz, zA, afm, afn, afo, afp, afq, afr, afs, qz, aft, zB, d7, bJ, afu, afv int32
	var qA, qB, d8, afw, zC, zD, qC, zE, afx, qD, afy, qE, qF, afz, afA, la int32
	var lb, qG, lc, afB, zF, afC, afD, zG, d9, ea, bK, eb, afE, zH, zI, zJ int32
	var zK, afF, afG, qH, afH, zL, afI, afJ, zM, zN, zO, zP, zQ, afK, afL, afM int32
	var afN, afO, afP, ld, afQ, afR, afS, zR, afT, I, afU, qI, afV, afW, afX, afY int32
	var afZ, le, af0, af1, af2, af3, aS, ae, zS, zT, af4, af5, af6, af7, af8, af9 int32
	var aga, qJ, agb, zU, ec, bL, agc, agd, qK, qL, ed, age, zV, zW, qM, zX int32
	var agf, qN, agg, qO, qP, agh, agi, lf, lg, qQ, lh, agj, zY, agk, agl, zZ int32
	var ee, ef, bM, eg, agm, z0, z1, z2, z3, agn, ago, qR, agp, z4, agq, agr int32
	var z5, z6, z7, z8, z9, ags, agt, agu, agv, agw, agx, li, agy, agz, agA, Aa int32
	var agB, E, agC, lj, agD, agE, f9, agF, Ab, agG, agH, agI, qS, agJ, qT, agK int32
	var agL, ga, agM, gb, agN, agO, agP, agQ, agR, eh, agS, agT, agU, agV, agW, agX int32
	var qU, ei, lk, Ac, ll, lm, agY, agZ, ag0, ag1, ag2, ag3, ag4, gc, ag5, ag6 int32
	var ln, lo, bN, ag7, Ad, ag8, ag9, Ae, aha, ahb, lp, ahc, Af, ahd, ahe, qV int32
	var Ag, ahf, ahg, Ah, Ai, ahh, lq, lr, ls, ahi, ahj, ahk, gd, ahl, qW, ahm int32
	var ahn, lt, aho, ahp, ahq, lu, ahr, Aj, lv, lw, lx, ly, lz, ahs, aht, ahu int32
	var ahv, ahw, ahx, ej, ahy, ahz, ahA, Ak, ahB, lA, ahC, ahD, ahE, Al, Am, ah int32
	var ahF, lB, ahG, ahH, ge, ahI, An, ahJ, ahK, ahL, qX, ahM, qY, ahN, ahO, gf int32
	var ahP, gg, ahQ, ahR, ahS, ahT, ahU, ek, ahV, ahW, ahX, ahY, ahZ, ah0, qZ, el int32
	var lC, Ao, lD, lE, ah1, ah2, ah3, ah4, ah5, ah6, ah7, gh, ah8, ah9, lF, lG int32
	var bO, aia, Ap, aib, aic, Aq, aid, aie, lH, aif, Ar, aig, aih, q0, As, aii int32
	var aij, At, Au, aik, lI, lJ, lK, ail, aim, ain, gi, aio, q1, aip, aiq, lL int32
	var air, ais, ait, lM, aiu, Av, lN, lO, lP, lQ, lR, aiv, aiw, aix, aiy, aiz int32
	var aiA, em, aiB, aiC, aiD, Aw, aiE, lS, aiF, aiG, aiH, Ax, Ay, gj, aiI, lT int32
	var aiJ, aiK, gk, aiL, Az, aiM, aiN, aiO, q2, aiP, q3, aiQ, aiR, gl, aiS, gm int32
	var aiT, aiU, aiV, aiW, aiX, en, aiY, aiZ, ai0, ai1, ai2, ai3, q4, eo, lU, AA int32
	var lV, lW, ai4, ai5, ai6, ai7, ai8, ai9, aja, gn, ajb, ajc, lX, lY, bP, ajd int32
	var AB, aje, ajf, AC, ajg, ajh, lZ, aji, AD, ajj, ajk, q5, AE, ajl, ajm, AF int32
	var AG, ajn, l1, l2, l3, ajo, ajp, ajq, gp, ajr, q6, ajs, ajt, l4, aju, ajv int32
	var ajw, l5, ajx, AH, l6, l7, l8, l9, ma, ajy, ajz, ajA, ajB, ajC, ajD, ep int32
	var ajE, ajF, ajG, AI, ajH, mb, ajI, ajJ, ajK, AJ, q7, eq, ajL, ajM, gq, ajN int32
	var AK, ajO, ajP, ajQ, q8, ajR, q9, ajS, ajT, mc, ajU, ajV, ajW, AL, ajX, ajY int32
	var gr, ajZ, AM, aj0, aj1, aj2, ra, aj3, rb, aj4, aj5, er, bQ, es, aj6, aj7 int32
	var aj8, gs, aj9, aka, akb, AN, AO, akc, gt, akd, ake, akf, akg, akh, et, aki int32
	var akj, akk, akl, akm, akn, bR, gu, md, AP, AQ, rc, ako, akp, akq, akr, aks int32
	var akt, aku, gv, akv, akw, AR, akx, aky, rd, eu, akz, akA, me, akB, AS, akC int32
	var akD, gw, akE, akF, gx, akG, akH, AT, akI, mf, akJ, akK, akL, re, akM, akN int32
	var akO, mg, mh, mi, mj, mk, akP, akQ, akR, akS, akT, akU, ev, akV, akW, akX int32
	var akY, akZ, ak0, ak1, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ak2, ml, ak3 int32
	var ak4, ak5, ak6, ak7, mm, ak8, ak9, ala, alb, rf, AU, AV, AW, alc, ald, ale int32
	var alf, alg, alh, ali, AX, alj, alk, rg, gy, all, b1, alm, aln, alo, alp, alq int32
	var alr, AY, als, alt, rh, alu, AZ, alv, ri, alw, mn, rj, rk, rl, alx, A0 int32
	var A1, aly, alz, alA, alB, alC, alD, alE, alF, mo, alG, alH, alI, alJ, alK, e int32
	var f, g, h, i, j, k, l, n, o, p, alL, alM, alN, alO, alP, alQ int32
	var as, alR, alS, alT int32
	_, _, _, _ = CU, SI, ac5, ak0
	al = 0
	A2 = m.G1
	if A2 == 2 {
		goto bf
	}
	an = l0
	rm = al
	ew = al
	b2 = al
	ai = al
	mp = al
	J = al
	rn = al
	af = al
	at = al
	L = al
	ro = al
bg:
	Bj = m.G1
	if Bj == 2 {
		goto bh
	}
	d = al
bi:
	Bq = m.G1
	if Bq == 0 {
		goto bj
	}
	mt = rm
	F = rn
	mu = ro
bk:
	BK = m.G1
	rz = 0
	if base.B2i32(BK == rz)|base.B2i32(d == rz) != 0 {
		goto bl
	}
	c = mp
bm:
	Cg = m.G1
	if Cg == 0 {
		goto bn
	}
	b5 = mt
bo:
	Ci = m.G1
	if b5 != 0 {
		goto bp
	}
	rG = 1
bq:
	if rG == 0 {
		mB = b5
		mC = ew
		gG = b2
		goto U
	}
	Cj = m.G1
	if base.B2i32(Cj == 0)|base.B2i32(d == 1) != 0 {
		goto br
	}
	aU = ew
bs:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(d == 2) != 0 {
		goto bt
	}
	rO = b5
bu:
	CT = m.G1
	if CT == 0 {
		goto bv
	}
	mz = rO
	mA = b2
bw:
	CV = m.G1
	if base.B2i32(CV == 0)|base.B2i32(d == 3) != 0 {
		goto bx
	}
by:
	mB = mz
	mC = aU
	gG = mA
U:
	Do = m.G1
	if Do == 0 {
		goto bz
	}
	ez = mB
	eA = mC
bA:
	Dr = m.G1
	if ez != 0 {
		goto bB
	}
	rT = 1
bC:
	if rT != 0 {
		goto bD
	}
	gH = ez
bE:
	Dw = m.G1
	if Dw == 0 {
		goto bF
	}
	ax = gG
bG:
	Dx = m.G1
	if base.B2i32(Dx == 0)|base.B2i32(d == 5) != 0 {
		goto bH
	}
	D = gH
bI:
	DA = m.G1
	DB = m.G1
	if DB != 0 {
		goto bJ
	}
	a1 = base.B2i32(D == 2)
bK:
	if a1 != 0 {
		goto bL
	}
	rV = 1
bM:
	if rV != 0 {
		goto bN
	}
	ap = an
	vW = D
	jj = a1
	ft = ax
	aG = ai
	q = J
	au = af
	r = at
	s = L
bO:
	R4 = m.G1
	if R4 == 0 {
		goto bP
	}
	dc = vW
bQ:
	R6 = m.G1
	if dc != 0 {
		goto bR
	}
	vX = 1
bS:
	if vX == 0 {
		oK = dc
		oL = jj
		jp = ft
		goto V
	}
	R7 = m.G1
	if base.B2i32(R7 == 0)|base.B2i32(d == 41) != 0 {
		goto bT
	}
	aV = jj
bU:
	SE = m.G1
	if base.B2i32(SE == 0)|base.B2i32(d == 42) != 0 {
		goto bV
	}
	v4 = dc
bW:
	SH = m.G1
	if SH == 0 {
		goto bX
	}
	oI = v4
	oJ = ft
bY:
	SJ = m.G1
	if base.B2i32(SJ == 0)|base.B2i32(d == 43) != 0 {
		goto bZ
	}
b0:
	oK = oI
	oL = aV
	jp = oJ
V:
	Tc = m.G1
	if Tc == 0 {
		goto b1
	}
	fv = oK
	fw = oL
b2:
	Tf = m.G1
	if fv != 0 {
		goto b3
	}
	v9 = 1
b4:
	if v9 != 0 {
		goto b5
	}
	jq = fv
b6:
	Tk = m.G1
	if Tk == 0 {
		goto b7
	}
	av = jp
b8:
	Tl = m.G1
	if base.B2i32(Tl == 0)|base.B2i32(d == 45) != 0 {
		goto b9
	}
	aj = jq
ca:
	To = m.G1
	Tp = m.G1
	if Tp != 0 {
		goto cb
	}
	aW = base.B2i32(aj == 2)
cc:
	if aW != 0 {
		goto cd
	}
	wb = 1
ce:
	if wb != 0 {
		goto cf
	}
	aX = ap
	yG = aj
	kS = aW
	f6 = av
	aq = aG
	z = au
cg:
	acr = m.G1
	if acr == 0 {
		goto ch
	}
	dW = yG
ci:
	act = m.G1
	if dW != 0 {
		goto cj
	}
	yH = 1
ck:
	if yH == 0 {
		qa = dW
		qb = kS
		aO = f6
		goto W
	}
	acu = m.G1
	if base.B2i32(acu == 0)|base.B2i32(d == 69) != 0 {
		goto cl
	}
	aY = kS
cm:
	ac1 = m.G1
	if base.B2i32(ac1 == 0)|base.B2i32(d == 70) != 0 {
		goto cn
	}
	yO = dW
co:
	ac4 = m.G1
	if ac4 == 0 {
		goto cp
	}
	p8 = yO
	p9 = f6
cq:
	ac6 = m.G1
	if base.B2i32(ac6 == 0)|base.B2i32(d == 71) != 0 {
		goto cr
	}
cs:
	qa = p8
	qb = aY
	aO = p9
W:
	adz = m.G1
	if adz == 0 {
		goto ct
	}
	f8 = qa
	aZ = qb
cu:
	adC = m.G1
	if f8 != 0 {
		goto cv
	}
	yT = 1
cw:
	if yT != 0 {
		goto cx
	}
	kY = f8
cy:
	adH = m.G1
	if adH == 0 {
		goto cz
	}
cA:
	adI = m.G1
	if base.B2i32(adI == 0)|base.B2i32(d == 73) != 0 {
		goto cB
	}
	ak = kY
cC:
	adL = m.G1
	if adL == 0 {
		goto cD
	}
	qd = aX
cE:
	adM = m.G1
	if base.B2i32(adM == 0)|base.B2i32(d == 74) != 0 {
		goto cF
	}
	aw = qd
cG:
	aeu = m.G1
	if base.B2i32(aeu == 0)|base.B2i32(d == 75) != 0 {
		goto cH
	}
	ar = aZ
cI:
	afc = m.G1
	if base.B2i32(afc == 0)|base.B2i32(d == 76) != 0 {
		goto cJ
	}
	I = aO
cK:
	afU = m.G1
	if base.B2i32(afU == 0)|base.B2i32(d == 77) != 0 {
		goto cL
	}
	E = ak
cM:
	agC = m.G1
	if agC != 0 {
		goto cN
	}
	lj = base.B2i32(aw == 2)
cO:
	agD = m.G1
	if agD == 0 {
		goto cP
	}
	f9 = lj
cQ:
	agF = m.G1
	if f9 != 0 {
		goto cR
	}
	Ab = 1
cS:
	if Ab != 0 {
		goto cT
	}
	qT = f9
cU:
	agK = m.G1
	if agK == 0 {
		goto cV
	}
	ga = qT
cW:
	agM = m.G1
	if base.B2i32(agM == 0)|base.B2i32(d == 79) != 0 {
		goto cX
	}
	lA = aw
cY:
	ahC = m.G1
	if base.B2i32(ahC == 0)|base.B2i32(d == 80) != 0 {
		goto cZ
	}
	Al = lA
c0:
	Am = Al
	ah = ga
c1:
	ahF = m.G1
	if ahF != 0 {
		goto c2
	}
	lB = base.B2i32(ar == 2)
c3:
	ahG = m.G1
	if ahG == 0 {
		goto c4
	}
	ge = lB
c5:
	ahI = m.G1
	if ge != 0 {
		goto c6
	}
	An = 1
c7:
	if An != 0 {
		goto c8
	}
	qY = ge
c9:
	ahN = m.G1
	if ahN == 0 {
		goto da
	}
	gf = qY
db:
	ahP = m.G1
	if base.B2i32(ahP == 0)|base.B2i32(d == 82) != 0 {
		goto dc
	}
	lS = ar
dd:
	aiF = m.G1
	if base.B2i32(aiF == 0)|base.B2i32(d == 83) != 0 {
		goto de
	}
	Ax = gf
df:
	Ay = Ax
	gj = lS
dg:
	aiI = m.G1
	if aiI != 0 {
		goto dh
	}
	lT = base.B2i32(I == 2)
di:
	aiJ = m.G1
	if aiJ == 0 {
		goto dj
	}
	gk = lT
dk:
	aiL = m.G1
	if gk != 0 {
		goto dl
	}
	Az = 1
dm:
	if Az != 0 {
		goto dn
	}
	q3 = gk
do:
	aiQ = m.G1
	if aiQ == 0 {
		goto dp
	}
	gl = q3
dq:
	aiS = m.G1
	if base.B2i32(aiS == 0)|base.B2i32(d == 85) != 0 {
		goto dr
	}
	mb = gj
ds:
	ajI = m.G1
	if base.B2i32(ajI == 0)|base.B2i32(d == 86) != 0 {
		goto dt
	}
	AJ = gl
du:
	q7 = AJ
	eq = mb
dv:
	ajL = m.G1
	if ajL == 0 {
		goto dw
	}
	gq = q7
dx:
	ajN = m.G1
	if gq != 0 {
		goto dy
	}
	AK = 1
dz:
	if AK != 0 {
		goto dA
	}
	q9 = gq
dB:
	ajS = m.G1
	if ajS == 0 {
		goto dC
	}
	mc = q9
dD:
	ajU = m.G1
	if base.B2i32(ajU == 0)|base.B2i32(d == 88) != 0 {
		goto dE
	}
	AL = mc
dF:
	ajX = m.G1
	if ajX == 0 {
		goto dG
	}
	gr = AL
dH:
	ajZ = m.G1
	if gr != 0 {
		goto dI
	}
	AM = 1
dJ:
	if AM != 0 {
		goto dK
	}
	rb = gr
dL:
	aj4 = m.G1
	if aj4 == 0 {
		goto dM
	}
	er = rb
	bQ = eq
	es = I
dN:
	aj6 = m.G1
	if base.B2i32(aj6 == 0)|base.B2i32(d == 90) != 0 {
		goto dO
	}
	gs = E
dP:
	aj9 = m.G1
	aka = m.G1
	if aka != 0 {
		goto dQ
	}
	akb = *(*int32)(unsafe.Add(a, uint32(F)+44))
	AN = base.B2i32(akb == 0)
dR:
	if AN != 0 {
		goto dS
	}
	AO = 1
dT:
	if AO != 0 {
		goto dU
	}
dV:
	akZ = m.G1
	if base.B2i32(akZ == 0)|base.B2i32(d == 92) != 0 {
		goto dW
	}
dX:
	bS = er
	bT = gs
	bU = bQ
	bV = es
	bW = ah
	bX = q
	bY = z
	bZ = r
	b0 = s
b:
	ak2 = m.G1
	if base.B2i32(ak2 == 0)|base.B2i32(d == 93) != 0 {
		goto dY
	}
dZ:
	alK = m.G1
	if alK == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 48
	A6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(A6)))
	A7 = *(*int32)(unsafe.Add(a, uint32(am)))
	A8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	A9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Ba = *(*int32)(unsafe.Add(a, uint32(am)+16))
	Bb = *(*int32)(unsafe.Add(a, uint32(am)+20))
	Bc = *(*int32)(unsafe.Add(a, uint32(am)+24))
	Bd = *(*int32)(unsafe.Add(a, uint32(am)+28))
	Be = *(*int32)(unsafe.Add(a, uint32(am)+32))
	Bf = *(*int32)(unsafe.Add(a, uint32(am)+36))
	Bg = *(*int32)(unsafe.Add(a, uint32(am)+40))
	Bh = *(*int32)(unsafe.Add(a, uint32(am)+44))
	Bi = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = A7
	rm = Bi
	ew = A8
	b2 = A9
	ai = Bb
	mp = Ba
	J = Bc
	rn = Bd
	af = Be
	at = Bf
	L = Bg
	ro = Bh
	goto bg
a:
	alL = m.G2
	alM = *(*int32)(unsafe.Add(a, uint32(alL)))
	*(*int32)(unsafe.Add(a, uint32(alM))) = p
	alN = m.G2
	alO = m.G2
	alP = *(*int32)(unsafe.Add(a, uint32(alO)))
	*(*int32)(unsafe.Add(a, uint32(alN))) = alP + 4
	alQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(alQ)))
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
	*(*int32)(unsafe.Add(a, uint32(as)+44)) = mu
	alR = m.G2
	alS = m.G2
	alT = *(*int32)(unsafe.Add(a, uint32(alS)))
	*(*int32)(unsafe.Add(a, uint32(alR))) = alT + 48
	m.StepsLeft = b
	return 0
bh:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 4
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	d = Bp
	goto bi
bj:
	rp = m.G0
	rq = rp - 48
	m.G0 = rq
	Br = m.G0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Br-16)+12)) = b3
	Bs = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	a0 = Bs
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if Bt != 0 {
		goto d2
	}
d3:
	Bv = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	if Bw&2147418113 == 1717960705 {
		goto d4
	}
	rr = a0 + 28
	Bx = *(*int32)(unsafe.Add(a, uint32(b3)))
	By = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	if uint32(rr) < uint32(Bx+By<<2) {
		a0 = rr
		goto d1
	}
N:
	rv = b3 + 68
d5:
	rw = 2
	ms = *(*int32)(unsafe.Add(a, uint32(rv)))
	if ms == 0 {
		aT = rw
		goto X
	}
	BH = *(*int32)(unsafe.Add(a, uint32(ms)))
	if BH&126976 != 8192 {
		aT = rw
		goto X
	}
	BI = *(*int32)(unsafe.Add(a, uint32(ms+12)))
	aT = BI
X:
	if aT == 0 {
		goto O
	}
	if aT&3 != 0 {
		goto O
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	ex = BJ
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = ex | 4096
	if rx == ex {
		goto O
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ex == gz {
		goto d7
	}
	ry = gz
d8:
	*(*int32)(unsafe.Add(a, uint32(aT))) = ry
	if ex != gz {
		ex = gz
		goto d6
	}
O:
	mt = rp
	F = rq
	mu = aT
	goto bk
Y:
	rv = b4 - 8
	goto d5
P:
	BD = *(*int32)(unsafe.Add(a, uint32(b3 - -64)))
	if BD == b4 {
		goto N
	}
	BE = *(*int32)(unsafe.Add(a, uint32(b4)))
	ru = 5
	if BE&ru != ru {
		goto Y
	}
	BF = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(BF)+1)))
	if BG&1 == 0 {
		goto Y
	}
	goto N
d4:
	BC = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	rt = *(*int32)(unsafe.Add(a, uint32(BC+4)))
	if rt == 0 {
		goto N
	}
	b4 = rt
	goto P
d9:
	mq = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	if Bz&2 != 0 {
		b4 = mq
		goto P
	}
	rs = mq
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BA = *(*int32)(unsafe.Add(a, uint32(rs-4)))
	mr = BA & -4
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if BB&2 == 0 {
		rs = mr
		goto ea
	}
	b4 = mr
	goto P
d2:
	Bu = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if Bu != 0 {
		goto d9
	}
	goto d3
d7:
	ry = rx
	goto d8
bl:
	rA = 0
	BL = m.G1
	if BL == 2 {
		goto eb
	}
	rB = rA
ec:
	BS = m.G1
	if BS == 2 {
		goto ed
	}
	rC = rA
ee:
	BZ = m.G1
	if BZ == 0 {
		goto ef
	}
	gA = rB
eg:
	B1 = m.G1
	rD = 0
	if base.B2i32(B1 == rD)|base.B2i32(rC == rD) != 0 {
		goto eh
	}
	mv = gA
ei:
	B4 = m.G1
	if B4 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Cf = m.G1
	if Cf == 1 {
		e = an
		f = mt
		g = ew
		h = b2
		i = ai
		j = mp
		k = J
		l = af
		n = at
		o = L
		p = 0
		goto a
	}
	c = rF
	goto bm
eb:
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO - 4
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	rB = BR
	goto ec
ek:
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B6))) = 0
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	rE = 4
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 + rE
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = gA
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce + rE
	rF = 0
	goto Z
ed:
	BT = m.G2
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BV - 4
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	rC = BY
	goto ee
ef:
	B0 = *(*int32)(unsafe.Add(a, _consts[1]))
	gA = B0
	goto eg
eh:
	m.StepsLeft = b - 1
	B2 = Fn5655(m, gA, 8, 40)
	a = m.M
	b = m.StepsLeft
	B3 = m.G1
	if B3 == 1 {
		goto ek
	}
	mv = B2
	goto ei
ej:
	*(*int64)(unsafe.Add(a, uint32(mv+12))) = 2
	rF = mv
	goto Z
bn:
	Ch = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = base.B2i32(Ch != 2)
	goto bo
bp:
	rG = Ci
	goto bq
br:
	rH = 0
	Ck = m.G1
	if Ck == 2 {
		goto el
	}
	gC = 25613728
	mw = 107
	mx = 1
	rI = rH
em:
	Ct = m.G1
	if Ct == 2 {
		goto en
	}
	rJ = rH
eo:
	CA = m.G1
	if CA == 0 {
		goto ep
	}
	my = rI
eq:
	CC = m.G1
	rK = 0
	if base.B2i32(CC == rK)|base.B2i32(rJ == rK) != 0 {
		goto er
	}
	rL = gC
es:
	CF = m.G1
	if CF == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rN = 1
	CP = m.G1
	if CP == rN {
		e = an
		f = b5
		g = ew
		h = b2
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = rN
		goto a
	}
	aU = rM
	goto bs
el:
	Cl = m.G2
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cl))) = Cn - 16
	Co = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cp = *(*int32)(unsafe.Add(a, uint32(gB)))
	Cq = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	Cr = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	Cs = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	gC = Cp
	mw = Cq
	mx = Cr
	rI = Cs
	goto em
eu:
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CH))) = 0
	CI = m.G2
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CK + 4
	CL = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gC
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = mw
	*(*int32)(unsafe.Add(a, uint32(gD)+8)) = mx
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = my
	CM = m.G2
	CN = m.G2
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CO + 16
	rM = 0
	goto aa
en:
	Cu = m.G2
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	*(*int32)(unsafe.Add(a, uint32(Cu))) = Cw - 4
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	rJ = Cz
	goto eo
ep:
	m.StepsLeft = b - 1
	CB = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	my = CB
	goto eq
er:
	m.StepsLeft = b - 1
	CD = Fn8834(m, gC, mw, my, mx)
	a = m.M
	b = m.StepsLeft
	CE = m.G1
	if CE == 1 {
		goto eu
	}
	rL = CD
	goto es
et:
	rM = rL
	goto aa
bt:
	m.StepsLeft = b - 1
	CR = Fn7669(m, aU)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		e = an
		f = b5
		g = aU
		h = b2
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 2
		goto a
	}
	rO = CR
	goto bu
bv:
	CU = 28477128
	gE = *(*int32)(unsafe.Add(a, _consts[2]))
	if gE == 2 {
		goto ev
	}
	gF = gE
ew:
	*(*int32)(unsafe.Add(a, _consts[2])) = gF
	rP = base.B2i32(gE != 2)
	if gE != 2 {
		mB = rP
		mC = aU
		gG = gF
		goto U
	}
	mz = rP
	mA = gF
	goto bw
ev:
	gF = aU
	goto ew
bx:
	CW = m.G1
	if CW == 2 {
		goto ex
	}
	ey = aU
ey:
	C3 = m.G1
	if C3 == 2 {
		goto ez
	}
	rQ = 0
eA:
	Da = m.G1
	if Da == 0 {
		goto eB
	}
eC:
	Db = m.G1
	rR = 0
	if base.B2i32(Db == rR)|base.B2i32(rQ == rR) != 0 {
		goto eD
	}
v:
	Dn = m.G1
	if Dn == 1 {
		e = an
		f = mz
		g = aU
		h = mA
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 3
		goto a
	}
	goto by
ex:
	CX = m.G2
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CX))) = CZ - 4
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	ey = C2
	goto ey
eE:
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(De))) = 0
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	rS = 4
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh + rS
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Dj))) = ey
	Dk = m.G2
	Dl = m.G2
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	*(*int32)(unsafe.Add(a, uint32(Dk))) = Dm + rS
	goto v
ez:
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 - 4
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	rQ = C9
	goto eA
eB:
	if ey == 0 {
		goto v
	}
	if ey&3 != 0 {
		goto v
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn11142(m, ey)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		goto eE
	}
	goto v
bz:
	Dp = *(*int32)(unsafe.Add(a, _consts[2]))
	Dq = *(*int32)(unsafe.Add(a, _consts[3]))
	ez = Dq
	eA = Dp
	goto bA
bB:
	rT = Dr
	goto bC
bD:
	Ds = m.G1
	if base.B2i32(Ds == 0)|base.B2i32(d == 4) != 0 {
		goto eF
	}
	mD = ez
eG:
	Dv = m.G1
	if Dv == 0 {
		goto eH
	}
eI:
	gH = mD
	goto bE
eF:
	m.StepsLeft = b - 1
	Dt = Fn10017(m, 25248248, 5)
	a = m.M
	b = m.StepsLeft
	Du = m.G1
	if Du == 1 {
		e = an
		f = ez
		g = eA
		h = gG
		i = ai
		j = c
		k = J
		l = af
		n = at
		o = L
		p = 4
		goto a
	}
	mD = Dt
	goto eG
eH:
	*(*int32)(unsafe.Add(a, _consts[3])) = mD
	goto eI
bF:
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = an
	ax = F + 32
	goto bG
bH:
	rU = 1
	m.StepsLeft = b - 1
	Dy = Fn10905(m, eA, gH, rU, ax)
	a = m.M
	b = m.StepsLeft
	Dz = m.G1
	if Dz == rU {
		e = an
		f = gH
		g = eA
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
	D = Dy
	goto bI
bJ:
	a1 = eA
	goto bK
bL:
	rV = DA
	goto bM
bN:
	DC = m.G1
	if base.B2i32(DC == 0)|base.B2i32(d == 6) != 0 {
		goto eJ
	}
	ao = at
eK:
	Ek = m.G1
	if base.B2i32(Ek == 0)|base.B2i32(d == 7) != 0 {
		goto eL
	}
	P = an
eM:
	E2 = m.G1
	if base.B2i32(E2 == 0)|base.B2i32(d == 8) != 0 {
		goto eN
	}
	G = a1
eO:
	FK = m.G1
	if base.B2i32(FK == 0)|base.B2i32(d == 9) != 0 {
		goto eP
	}
	w = ax
eQ:
	Gs = m.G1
	if base.B2i32(Gs == 0)|base.B2i32(d == 10) != 0 {
		goto eR
	}
	t = ai
eS:
	Hd = m.G1
	if base.B2i32(Hd == 0)|base.B2i32(d == 11) != 0 {
		goto eT
	}
	u = af
eU:
	HV = m.G1
	if base.B2i32(HV == 0)|base.B2i32(d == 12) != 0 {
		goto eV
	}
	v = L
eW:
	ID = m.G1
	if base.B2i32(ID == 0)|base.B2i32(d == 13) != 0 {
		goto eX
	}
	x = D
eY:
	Jl = m.G1
	if Jl == 0 {
		goto eZ
	}
	eB = J
e0:
	Jn = m.G1
	if eB != 0 {
		goto e1
	}
	up = 1
e2:
	if up != 0 {
		goto e3
	}
	nX = eB
e4:
	Js = m.G1
	if Js == 0 {
		goto e5
	}
	eC = nX
e6:
	Ju = m.G1
	if base.B2i32(Ju == 0)|base.B2i32(d == 15) != 0 {
		goto e7
	}
	y = ao
e8:
	Kk = m.G1
	if base.B2i32(Kk == 0)|base.B2i32(d == 16) != 0 {
		goto e9
	}
	uz = eC
fa:
	Kn = m.G1
	if Kn != 0 {
		goto fb
	}
	hC = base.B2i32(P == 2)
fc:
	Ko = m.G1
	if Ko == 0 {
		goto fd
	}
	eG = hC
fe:
	Kq = m.G1
	if eG != 0 {
		goto ff
	}
	uA = 1
fg:
	if uA != 0 {
		goto fh
	}
	n2 = eG
fi:
	Kv = m.G1
	if Kv == 0 {
		goto fj
	}
	eH = n2
fk:
	Kx = m.G1
	if base.B2i32(Kx == 0)|base.B2i32(d == 18) != 0 {
		goto fl
	}
	hT = P
fm:
	Ln = m.G1
	if base.B2i32(Ln == 0)|base.B2i32(d == 19) != 0 {
		goto fn
	}
	uK = hT
fo:
	uL = uK
	B = eH
fp:
	Lq = m.G1
	if Lq != 0 {
		goto fq
	}
	hU = base.B2i32(G == 2)
fr:
	Lr = m.G1
	if Lr == 0 {
		goto fs
	}
	eL = hU
ft:
	Lt = m.G1
	if eL != 0 {
		goto fu
	}
	uM = 1
fv:
	if uM != 0 {
		goto fw
	}
	n7 = eL
fx:
	Ly = m.G1
	if Ly == 0 {
		goto fy
	}
	eM = n7
fz:
	LA = m.G1
	if base.B2i32(LA == 0)|base.B2i32(d == 21) != 0 {
		goto fA
	}
	ib = G
fB:
	Mw = m.G1
	if base.B2i32(Mw == 0)|base.B2i32(d == 22) != 0 {
		goto fC
	}
	uW = eM
fD:
	uX = uW
	eQ = ib
fE:
	Mz = m.G1
	if Mz != 0 {
		goto fF
	}
	ic = base.B2i32(w == 2)
fG:
	MA = m.G1
	if MA == 0 {
		goto fH
	}
	eR = ic
fI:
	MC = m.G1
	if eR != 0 {
		goto fJ
	}
	uY = 1
fK:
	if uY != 0 {
		goto fL
	}
	oc = eR
fM:
	MH = m.G1
	if MH == 0 {
		goto fN
	}
	eS = oc
fO:
	MJ = m.G1
	if base.B2i32(MJ == 0)|base.B2i32(d == 24) != 0 {
		goto fP
	}
	iu = eQ
fQ:
	Nz = m.G1
	if base.B2i32(Nz == 0)|base.B2i32(d == 25) != 0 {
		goto fR
	}
	u8 = eS
fS:
	u9 = u8
	eW = iu
fT:
	NC = m.G1
	if NC != 0 {
		goto fU
	}
	iv = base.B2i32(t == 2)
fV:
	ND = m.G1
	if ND == 0 {
		goto fW
	}
	eX = iv
fX:
	NF = m.G1
	if eX != 0 {
		goto fY
	}
	va = 1
fZ:
	if va != 0 {
		goto f0
	}
	oh = eX
f1:
	NK = m.G1
	if NK == 0 {
		goto f2
	}
	eY = oh
f3:
	NM = m.G1
	if base.B2i32(NM == 0)|base.B2i32(d == 27) != 0 {
		goto f4
	}
	iM = eW
f5:
	OC = m.G1
	if base.B2i32(OC == 0)|base.B2i32(d == 28) != 0 {
		goto f6
	}
	vk = eY
f7:
	vl = vk
	e2 = iM
f8:
	OF = m.G1
	if OF != 0 {
		goto f9
	}
	iN = base.B2i32(u == 2)
ga:
	OG = m.G1
	if OG == 0 {
		goto gb
	}
	e3 = iN
gc:
	OI = m.G1
	if e3 != 0 {
		goto gd
	}
	vm = 1
ge:
	if vm != 0 {
		goto gf
	}
	om = e3
gg:
	ON = m.G1
	if ON == 0 {
		goto gh
	}
	e4 = om
gi:
	OP = m.G1
	if base.B2i32(OP == 0)|base.B2i32(d == 30) != 0 {
		goto gj
	}
	i4 = e2
gk:
	PF = m.G1
	if base.B2i32(PF == 0)|base.B2i32(d == 31) != 0 {
		goto gl
	}
	vw = e4
gm:
	vx = vw
	e8 = i4
gn:
	PI = m.G1
	if PI != 0 {
		goto gp
	}
	i5 = base.B2i32(v == 2)
gq:
	PJ = m.G1
	if PJ == 0 {
		goto gr
	}
	e9 = i5
gs:
	PL = m.G1
	if e9 != 0 {
		goto gt
	}
	vy = 1
gu:
	if vy != 0 {
		goto gv
	}
	or = e9
gw:
	PQ = m.G1
	if PQ == 0 {
		goto gx
	}
	fa = or
gy:
	PS = m.G1
	if base.B2i32(PS == 0)|base.B2i32(d == 33) != 0 {
		goto gz
	}
	i8 = e8
gA:
	QJ = m.G1
	if base.B2i32(QJ == 0)|base.B2i32(d == 34) != 0 {
		goto gB
	}
	vM = fa
gC:
	ow = vM
	c5 = i8
gD:
	QM = m.G1
	if QM == 0 {
		goto gE
	}
	fm = ow
gF:
	QO = m.G1
	if fm != 0 {
		goto gG
	}
	vN = 1
gH:
	if vN != 0 {
		goto gI
	}
	oy = fm
gJ:
	QT = m.G1
	if QT == 0 {
		goto gK
	}
	i9 = oy
gL:
	QV = m.G1
	if base.B2i32(QV == 0)|base.B2i32(d == 36) != 0 {
		goto gM
	}
	vO = i9
gN:
	QY = m.G1
	if QY == 0 {
		goto gO
	}
	fn = vO
gP:
	Q0 = m.G1
	if fn != 0 {
		goto gQ
	}
	vP = 1
gR:
	if vP != 0 {
		goto gS
	}
	oA = fn
gT:
	Q5 = m.G1
	if Q5 == 0 {
		goto gU
	}
	c6 = oA
	ja = c5
	bo = w
gV:
	Q7 = m.G1
	if base.B2i32(Q7 == 0)|base.B2i32(d == 38) != 0 {
		goto gW
	}
	c7 = x
gX:
	Ra = m.G1
	if Ra == 0 {
		goto gY
	}
	c8 = ja
gZ:
	Rc = m.G1
	if c8 != 0 {
		goto g0
	}
	vQ = 1
g1:
	if vQ != 0 {
		goto g2
	}
g3:
	R0 = m.G1
	if base.B2i32(R0 == 0)|base.B2i32(d == 40) != 0 {
		goto g4
	}
	oE = c6
g5:
	R3 = m.G1
	if R3 == 0 {
		bS = oE
		bT = c7
		bU = c8
		bV = bo
		bW = t
		bX = B
		bY = u
		bZ = y
		b0 = v
		goto b
	}
	ap = oE
	vW = c7
	jj = c8
	ft = bo
	aG = t
	q = B
	au = u
	r = y
	s = v
	goto bO
eJ:
	mE = 0
	DD = m.G1
	if DD == 2 {
		goto g6
	}
	ay = 1
	N = D
	rW = mE
	rX = mE
g7:
	DM = m.G1
	if DM == 2 {
		goto g8
	}
	mF = mE
g9:
	DT = m.G1
	if DT == 0 {
		goto ha
	}
	b6 = rW
	a2 = rX
hb:
	DU = m.G1
	if DU == 0 {
		goto hc
	}
	gJ = ay
	gK = N
	mM = b6
	gL = a2
hd:
	D1 = m.G1
	r2 = 0
	if base.B2i32(D1 == r2)|base.B2i32(mF == r2) != 0 {
		goto he
	}
	r3 = mM
hf:
	b8 = gJ
	b9 = gK
	a3 = r3
	ca = gL
c:
	D4 = m.G1
	if D4 == 0 {
		goto hg
	}
	r4 = b8
	r5 = b9
	r6 = a3
	r7 = ca
hh:
	D5 = m.G1
	if D5 == 0 {
		goto hi
	}
	mN = r4
hj:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(mF == 1) != 0 {
		goto hk
	}
hl:
	D9 = m.G1
	if D9 == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Ej = m.G1
	if Ej == 1 {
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
	ao = se
	goto eK
g6:
	DE = m.G2
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(DE))) = DG - 16
	DH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(DH)))
	DI = *(*int32)(unsafe.Add(a, uint32(gI)))
	DJ = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	DK = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	DL = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	ay = DI
	N = DL
	rW = DJ
	rX = DK
	goto g7
ac:
	Ea = m.G2
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = sd
	Ec = m.G2
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ec))) = Ee + 4
	Ef = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = r9
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = sa
	*(*int32)(unsafe.Add(a, uint32(gM)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = sc
	Eg = m.G2
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = Ei + 16
	se = 0
	goto ab
g8:
	DN = m.G2
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = DP - 4
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	mF = DS
	goto g9
ha:
	rY = 2
	b6 = rY
	a2 = base.B2i32(N == rY)
	goto hb
hc:
	if a2 != 0 {
		b8 = ay
		b9 = N
		a3 = b6
		ca = a2
		goto c
	}
	DV = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if DV == 0 {
		r4 = ay
		r5 = N
		r6 = b6
		r7 = a2
		goto hh
	}
	mG = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if mG <= ay {
		b8 = ay
		b9 = N
		a3 = b6
		ca = a2
		goto c
	}
	if ay < 0 {
		goto hn
	}
	b7 = ay
ho:
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if DW&32 == 0 {
		goto hp
	}
	r1 = 2
	DX = *(*int32)(unsafe.Add(a, uint32(N+44)))
	mJ = *(*int32)(unsafe.Add(a, uint32(DX+b7<<(uint(r1)%32))))
	if mJ == -1 {
		b8 = b7
		b9 = N
		a3 = r1
		ca = mJ
		goto c
	}
	DY = *(*int32)(unsafe.Add(a, uint32(N+48)))
	mK = mJ
	mL = DY
hq:
	DZ = *(*int32)(unsafe.Add(a, uint32(N+12)))
	D0 = *(*int32)(unsafe.Add(a, uint32(mL+b7<<2)))
	gJ = D0 - mK
	gK = DZ
	mM = mL
	gL = mK
	goto hd
hn:
	mH = ay + mG
	if mH <= 0 {
		b8 = mH
		b9 = N
		a3 = b6
		ca = a2
		goto c
	}
	b7 = mH
	goto ho
hp:
	rZ = 2
	r0 = N + 36
	mI = *(*int32)(unsafe.Add(a, uint32(r0+b7<<(uint(rZ)%32))))
	if mI == -1 {
		b8 = b7
		b9 = N
		a3 = rZ
		ca = mI
		goto c
	}
	mK = mI
	mL = r0 + mG<<2
	goto hq
he:
	m.StepsLeft = b - 1
	D2 = Fn9661(m, gK, gL, gJ)
	a = m.M
	b = m.StepsLeft
	D3 = m.G1
	if D3 == 1 {
		r9 = gJ
		sa = gK
		sb = mM
		sc = gL
		sd = 0
		goto ac
	}
	r3 = D2
	goto hf
hg:
	se = a3
	goto ab
hi:
	D6 = *(*int32)(unsafe.Add(a, _consts[4]))
	mN = D6
	goto hj
hk:
	m.StepsLeft = b - 1
	Fn5089(m, mN, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	r8 = 1
	D8 = m.G1
	if D8 == r8 {
		r9 = mN
		sa = r5
		sb = r6
		sc = r7
		sd = r8
		goto ac
	}
	goto hl
hm:
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	sf = 2
	mO = 0
	El = m.G1
	if El == sf {
		goto hr
	}
	az = sf
	O = D
	sg = mO
	sh = mO
hs:
	Eu = m.G1
	if Eu == 2 {
		goto ht
	}
	mP = mO
hu:
	EB = m.G1
	if EB == 0 {
		goto hv
	}
	cb = sg
	a4 = sh
hw:
	EC = m.G1
	if EC == 0 {
		goto hx
	}
	gO = az
	gP = O
	mW = cb
	gQ = a4
hy:
	EJ = m.G1
	sm = 0
	if base.B2i32(EJ == sm)|base.B2i32(mP == sm) != 0 {
		goto hz
	}
	sn = mW
hA:
	cd = gO
	ce = gP
	a5 = sn
	cf = gQ
d:
	EM = m.G1
	if EM == 0 {
		goto hB
	}
	so = cd
	sp = ce
	sq = a5
	sr = cf
hC:
	EN = m.G1
	if EN == 0 {
		goto hD
	}
	mX = so
hE:
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(mP == 1) != 0 {
		goto hF
	}
hG:
	ER = m.G1
	if ER == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	E1 = m.G1
	if E1 == 1 {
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
	P = sy
	goto eM
hr:
	Em = m.G2
	En = m.G2
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	*(*int32)(unsafe.Add(a, uint32(Em))) = Eo - 16
	Ep = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(Ep)))
	Eq = *(*int32)(unsafe.Add(a, uint32(gN)))
	Er = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	Es = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	Et = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	az = Eq
	O = Et
	sg = Er
	sh = Es
	goto hs
ae:
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ET))) = sx
	EU = m.G2
	EV = m.G2
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EU))) = EW + 4
	EX = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(EX)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = st
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = su
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = sv
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = sw
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 + 16
	sy = 0
	goto ad
ht:
	Ev = m.G2
	Ew = m.G2
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ex - 4
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	mP = EA
	goto hu
hv:
	si = 2
	cb = si
	a4 = base.B2i32(O == si)
	goto hw
hx:
	if a4 != 0 {
		cd = az
		ce = O
		a5 = cb
		cf = a4
		goto d
	}
	ED = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if ED == 0 {
		so = az
		sp = O
		sq = cb
		sr = a4
		goto hC
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if mQ <= az {
		cd = az
		ce = O
		a5 = cb
		cf = a4
		goto d
	}
	if az < 0 {
		goto hI
	}
	cc = az
hJ:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if EE&32 == 0 {
		goto hK
	}
	sl = 2
	EF = *(*int32)(unsafe.Add(a, uint32(O+44)))
	mT = *(*int32)(unsafe.Add(a, uint32(EF+cc<<(uint(sl)%32))))
	if mT == -1 {
		cd = cc
		ce = O
		a5 = sl
		cf = mT
		goto d
	}
	EG = *(*int32)(unsafe.Add(a, uint32(O+48)))
	mU = mT
	mV = EG
hL:
	EH = *(*int32)(unsafe.Add(a, uint32(O+12)))
	EI = *(*int32)(unsafe.Add(a, uint32(mV+cc<<2)))
	gO = EI - mU
	gP = EH
	mW = mV
	gQ = mU
	goto hy
hI:
	mR = az + mQ
	if mR <= 0 {
		cd = mR
		ce = O
		a5 = cb
		cf = a4
		goto d
	}
	cc = mR
	goto hJ
hK:
	sj = 2
	sk = O + 36
	mS = *(*int32)(unsafe.Add(a, uint32(sk+cc<<(uint(sj)%32))))
	if mS == -1 {
		cd = cc
		ce = O
		a5 = sj
		cf = mS
		goto d
	}
	mU = mS
	mV = sk + mQ<<2
	goto hL
hz:
	m.StepsLeft = b - 1
	EK = Fn9661(m, gP, gQ, gO)
	a = m.M
	b = m.StepsLeft
	EL = m.G1
	if EL == 1 {
		st = gO
		su = gP
		sv = mW
		sw = gQ
		sx = 0
		goto ae
	}
	sn = EK
	goto hA
hB:
	sy = a5
	goto ad
hD:
	EO = *(*int32)(unsafe.Add(a, _consts[4]))
	mX = EO
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn5089(m, mX, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	ss = 1
	EQ = m.G1
	if EQ == ss {
		st = mX
		su = sp
		sv = sq
		sw = sr
		sx = ss
		goto ae
	}
	goto hG
hH:
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	mY = 0
	E3 = m.G1
	if E3 == 2 {
		goto hM
	}
	aA = 3
	Q = D
	sz = mY
	sA = mY
hN:
	Fc = m.G1
	if Fc == 2 {
		goto hO
	}
	mZ = mY
hP:
	Fj = m.G1
	if Fj == 0 {
		goto hQ
	}
	cg = sz
	a6 = sA
hR:
	Fk = m.G1
	if Fk == 0 {
		goto hS
	}
	gT = aA
	gU = Q
	m6 = cg
	gV = a6
hT:
	Fr = m.G1
	sF = 0
	if base.B2i32(Fr == sF)|base.B2i32(mZ == sF) != 0 {
		goto hU
	}
	sG = m6
hV:
	ci = gT
	cj = gU
	a7 = sG
	ck = gV
e:
	Fu = m.G1
	if Fu == 0 {
		goto hW
	}
	sH = ci
	sI = cj
	sJ = a7
	sK = ck
hX:
	Fv = m.G1
	if Fv == 0 {
		goto hY
	}
	m7 = sH
hZ:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(mZ == 1) != 0 {
		goto h0
	}
h1:
	Fz = m.G1
	if Fz == 0 {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	FJ = m.G1
	if FJ == 1 {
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
	G = sR
	goto eO
hM:
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 - 16
	E7 = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(E7)))
	E8 = *(*int32)(unsafe.Add(a, uint32(gS)))
	E9 = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	Fa = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	Fb = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	aA = E8
	Q = Fb
	sz = E9
	sA = Fa
	goto hN
ag:
	FA = m.G2
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	*(*int32)(unsafe.Add(a, uint32(FB))) = sQ
	FC = m.G2
	FD = m.G2
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(FC))) = FE + 4
	FF = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = sM
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = sN
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = sO
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = sP
	FG = m.G2
	FH = m.G2
	FI = *(*int32)(unsafe.Add(a, uint32(FH)))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FI + 16
	sR = 0
	goto af
hO:
	Fd = m.G2
	Fe = m.G2
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(Fd))) = Ff - 4
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	mZ = Fi
	goto hP
hQ:
	sB = 2
	cg = sB
	a6 = base.B2i32(Q == sB)
	goto hR
hS:
	if a6 != 0 {
		ci = aA
		cj = Q
		a7 = cg
		ck = a6
		goto e
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	if Fl == 0 {
		sH = aA
		sI = Q
		sJ = cg
		sK = a6
		goto hX
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if m0 <= aA {
		ci = aA
		cj = Q
		a7 = cg
		ck = a6
		goto e
	}
	if aA < 0 {
		goto h3
	}
	ch = aA
h4:
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if Fm&32 == 0 {
		goto h5
	}
	sE = 2
	Fn = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	m3 = *(*int32)(unsafe.Add(a, uint32(Fn+ch<<(uint(sE)%32))))
	if m3 == -1 {
		ci = ch
		cj = Q
		a7 = sE
		ck = m3
		goto e
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	m4 = m3
	m5 = Fo
h6:
	Fp = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	Fq = *(*int32)(unsafe.Add(a, uint32(m5+ch<<2)))
	gT = Fq - m4
	gU = Fp
	m6 = m5
	gV = m4
	goto hT
h3:
	m1 = aA + m0
	if m1 <= 0 {
		ci = m1
		cj = Q
		a7 = cg
		ck = a6
		goto e
	}
	ch = m1
	goto h4
h5:
	sC = 2
	sD = Q + 36
	m2 = *(*int32)(unsafe.Add(a, uint32(sD+ch<<(uint(sC)%32))))
	if m2 == -1 {
		ci = ch
		cj = Q
		a7 = sC
		ck = m2
		goto e
	}
	m4 = m2
	m5 = sD + m0<<2
	goto h6
hU:
	m.StepsLeft = b - 1
	Fs = Fn9661(m, gU, gV, gT)
	a = m.M
	b = m.StepsLeft
	Ft = m.G1
	if Ft == 1 {
		sM = gT
		sN = gU
		sO = m6
		sP = gV
		sQ = 0
		goto ag
	}
	sG = Fs
	goto hV
hW:
	sR = a7
	goto af
hY:
	Fw = *(*int32)(unsafe.Add(a, _consts[4]))
	m7 = Fw
	goto hZ
h0:
	m.StepsLeft = b - 1
	Fn5089(m, m7, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	sL = 1
	Fy = m.G1
	if Fy == sL {
		sM = m7
		sN = sI
		sO = sJ
		sP = sK
		sQ = sL
		goto ag
	}
	goto h1
h2:
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m8 = 0
	FL = m.G1
	if FL == 2 {
		goto h7
	}
	aB = 4
	R = D
	sS = m8
	sT = m8
h8:
	FU = m.G1
	if FU == 2 {
		goto h9
	}
	m9 = m8
ia:
	F1 = m.G1
	if F1 == 0 {
		goto ib
	}
	cl = sS
	a8 = sT
ic:
	F2 = m.G1
	if F2 == 0 {
		goto id
	}
	gY = aB
	gZ = R
	ng = cl
	g0 = a8
ie:
	F9 = m.G1
	sY = 0
	if base.B2i32(F9 == sY)|base.B2i32(m9 == sY) != 0 {
		goto ig
	}
	sZ = ng
ih:
	cn = gY
	co = gZ
	a9 = sZ
	cp = g0
f:
	Gc = m.G1
	if Gc == 0 {
		goto ii
	}
	s0 = cn
	s1 = co
	s2 = a9
	s3 = cp
ij:
	Gd = m.G1
	if Gd == 0 {
		goto ik
	}
	nh = s0
il:
	Gf = m.G1
	if base.B2i32(Gf == 0)|base.B2i32(m9 == 1) != 0 {
		goto im
	}
in:
	Gh = m.G1
	if Gh == 0 {
		goto io
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Gr = m.G1
	if Gr == 1 {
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
	w = ta
	goto eQ
h7:
	FM = m.G2
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FO - 16
	FP = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(FP)))
	FQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	FR = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	FS = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	FT = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	aB = FQ
	R = FT
	sS = FR
	sT = FS
	goto h8
ai:
	Gi = m.G2
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = s9
	Gk = m.G2
	Gl = m.G2
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	*(*int32)(unsafe.Add(a, uint32(Gk))) = Gm + 4
	Gn = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(Gn)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = s5
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = s6
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = s7
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = s8
	Go = m.G2
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gq + 16
	ta = 0
	goto ah
h9:
	FV = m.G2
	FW = m.G2
	FX = *(*int32)(unsafe.Add(a, uint32(FW)))
	*(*int32)(unsafe.Add(a, uint32(FV))) = FX - 4
	FY = m.G2
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)))
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	m9 = F0
	goto ia
ib:
	sU = 2
	cl = sU
	a8 = base.B2i32(R == sU)
	goto ic
id:
	if a8 != 0 {
		cn = aB
		co = R
		a9 = cl
		cp = a8
		goto f
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if F3 == 0 {
		s0 = aB
		s1 = R
		s2 = cl
		s3 = a8
		goto ij
	}
	na = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if na <= aB {
		cn = aB
		co = R
		a9 = cl
		cp = a8
		goto f
	}
	if aB < 0 {
		goto ip
	}
	cm = aB
iq:
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if F4&32 == 0 {
		goto ir
	}
	sX = 2
	F5 = *(*int32)(unsafe.Add(a, uint32(R+44)))
	nd = *(*int32)(unsafe.Add(a, uint32(F5+cm<<(uint(sX)%32))))
	if nd == -1 {
		cn = cm
		co = R
		a9 = sX
		cp = nd
		goto f
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(R+48)))
	ne = nd
	nf = F6
is:
	F7 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	F8 = *(*int32)(unsafe.Add(a, uint32(nf+cm<<2)))
	gY = F8 - ne
	gZ = F7
	ng = nf
	g0 = ne
	goto ie
ip:
	nb = aB + na
	if nb <= 0 {
		cn = nb
		co = R
		a9 = cl
		cp = a8
		goto f
	}
	cm = nb
	goto iq
ir:
	sV = 2
	sW = R + 36
	nc = *(*int32)(unsafe.Add(a, uint32(sW+cm<<(uint(sV)%32))))
	if nc == -1 {
		cn = cm
		co = R
		a9 = sV
		cp = nc
		goto f
	}
	ne = nc
	nf = sW + na<<2
	goto is
ig:
	m.StepsLeft = b - 1
	Ga = Fn9661(m, gZ, g0, gY)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		s5 = gY
		s6 = gZ
		s7 = ng
		s8 = g0
		s9 = 0
		goto ai
	}
	sZ = Ga
	goto ih
ii:
	ta = a9
	goto ah
ik:
	Ge = *(*int32)(unsafe.Add(a, _consts[4]))
	nh = Ge
	goto il
im:
	m.StepsLeft = b - 1
	Fn5089(m, nh, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	s4 = 1
	Gg = m.G1
	if Gg == s4 {
		s5 = nh
		s6 = s1
		s7 = s2
		s8 = s3
		s9 = s4
		goto ai
	}
	goto in
io:
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	ni = 0
	Gt = m.G1
	if Gt == 2 {
		goto it
	}
	aC = 5
	S = D
	tb = ni
	tc = ni
iu:
	GC = m.G1
	if GC == 2 {
		goto iv
	}
	nj = ni
iw:
	GJ = m.G1
	if GJ == 0 {
		goto ix
	}
	cq = tb
	ba = tc
iy:
	GK = m.G1
	if GK == 0 {
		goto iz
	}
	g3 = aC
	g4 = S
	nq = cq
	g5 = ba
iA:
	GR = m.G1
	th = 0
	if base.B2i32(GR == th)|base.B2i32(nj == th) != 0 {
		goto iB
	}
	ti = nq
iC:
	cs = g3
	ct = g4
	bb = ti
	cu = g5
g:
	GU = m.G1
	if GU == 0 {
		goto iD
	}
	tj = cs
	tk = ct
	tl = bb
	tm = cu
iE:
	GV = m.G1
	if GV == 0 {
		goto iF
	}
	nr = tj
iG:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(nj == 1) != 0 {
		goto iH
	}
iI:
	GZ = m.G1
	if GZ == 0 {
		goto iJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Hc = m.G1
	if Hc == 1 {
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
	t = tt
	goto eS
it:
	Gu = m.G2
	Gv = m.G2
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)))
	*(*int32)(unsafe.Add(a, uint32(Gu))) = Gw - 16
	Gx = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(Gx)))
	Gy = *(*int32)(unsafe.Add(a, uint32(g2)))
	Gz = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	GA = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	GB = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	aC = Gy
	S = GB
	tb = Gz
	tc = GA
	goto iu
ak:
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(G4))) = ts
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 + 4
	G8 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(G8)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = to
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = tp
	*(*int32)(unsafe.Add(a, uint32(g6)+8)) = tq
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = tr
	G9 = m.G2
	Ha = m.G2
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = Hb + 16
	tt = 0
	goto aj
iv:
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF - 4
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	nj = GI
	goto iw
ix:
	td = 2
	cq = td
	ba = base.B2i32(S == td)
	goto iy
iz:
	if ba != 0 {
		cs = aC
		ct = S
		bb = cq
		cu = ba
		goto g
	}
	GL = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if GL == 0 {
		tj = aC
		tk = S
		tl = cq
		tm = ba
		goto iE
	}
	nk = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if nk <= aC {
		cs = aC
		ct = S
		bb = cq
		cu = ba
		goto g
	}
	if aC < 0 {
		goto iK
	}
	cr = aC
iL:
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if GM&32 == 0 {
		goto iM
	}
	tg = 2
	GN = *(*int32)(unsafe.Add(a, uint32(S+44)))
	nn = *(*int32)(unsafe.Add(a, uint32(GN+cr<<(uint(tg)%32))))
	if nn == -1 {
		cs = cr
		ct = S
		bb = tg
		cu = nn
		goto g
	}
	GO = *(*int32)(unsafe.Add(a, uint32(S+48)))
	no = nn
	np = GO
iN:
	GP = *(*int32)(unsafe.Add(a, uint32(S+12)))
	GQ = *(*int32)(unsafe.Add(a, uint32(np+cr<<2)))
	g3 = GQ - no
	g4 = GP
	nq = np
	g5 = no
	goto iA
iK:
	nl = aC + nk
	if nl <= 0 {
		cs = nl
		ct = S
		bb = cq
		cu = ba
		goto g
	}
	cr = nl
	goto iL
iM:
	te = 2
	tf = S + 36
	nm = *(*int32)(unsafe.Add(a, uint32(tf+cr<<(uint(te)%32))))
	if nm == -1 {
		cs = cr
		ct = S
		bb = te
		cu = nm
		goto g
	}
	no = nm
	np = tf + nk<<2
	goto iN
iB:
	m.StepsLeft = b - 1
	GS = Fn9661(m, g4, g5, g3)
	a = m.M
	b = m.StepsLeft
	GT = m.G1
	if GT == 1 {
		to = g3
		tp = g4
		tq = nq
		tr = g5
		ts = 0
		goto ak
	}
	ti = GS
	goto iC
iD:
	tt = bb
	goto aj
iF:
	GW = *(*int32)(unsafe.Add(a, _consts[4]))
	nr = GW
	goto iG
iH:
	m.StepsLeft = b - 1
	Fn5089(m, nr, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	tn = 1
	GY = m.G1
	if GY == tn {
		to = nr
		tp = tk
		tq = tl
		tr = tm
		ts = tn
		goto ak
	}
	goto iI
iJ:
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	ns = 0
	He = m.G1
	if He == 2 {
		goto iO
	}
	aD = 6
	T = D
	tu = ns
	tv = ns
iP:
	Hn = m.G1
	if Hn == 2 {
		goto iQ
	}
	nt = ns
iR:
	Hu = m.G1
	if Hu == 0 {
		goto iS
	}
	cv = tu
	bc = tv
iT:
	Hv = m.G1
	if Hv == 0 {
		goto iU
	}
	g8 = aD
	g9 = T
	nA = cv
	ha = bc
iV:
	HC = m.G1
	tA = 0
	if base.B2i32(HC == tA)|base.B2i32(nt == tA) != 0 {
		goto iW
	}
	tB = nA
iX:
	cx = g8
	cy = g9
	bd = tB
	cz = ha
h:
	HF = m.G1
	if HF == 0 {
		goto iY
	}
	tC = cx
	tD = cy
	tE = bd
	tF = cz
iZ:
	HG = m.G1
	if HG == 0 {
		goto i0
	}
	nB = tC
i1:
	HI = m.G1
	if base.B2i32(HI == 0)|base.B2i32(nt == 1) != 0 {
		goto i2
	}
i3:
	HK = m.G1
	if HK == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	HU = m.G1
	if HU == 1 {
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
	u = tM
	goto eU
iO:
	Hf = m.G2
	Hg = m.G2
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	*(*int32)(unsafe.Add(a, uint32(Hf))) = Hh - 16
	Hi = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(Hi)))
	Hj = *(*int32)(unsafe.Add(a, uint32(g7)))
	Hk = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	Hl = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	Hm = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	aD = Hj
	T = Hm
	tu = Hk
	tv = Hl
	goto iP
am:
	HL = m.G2
	HM = *(*int32)(unsafe.Add(a, uint32(HL)))
	*(*int32)(unsafe.Add(a, uint32(HM))) = tL
	HN = m.G2
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	*(*int32)(unsafe.Add(a, uint32(HN))) = HP + 4
	HQ = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(HQ)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = tH
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = tI
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = tJ
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = tK
	HR = m.G2
	HS = m.G2
	HT = *(*int32)(unsafe.Add(a, uint32(HS)))
	*(*int32)(unsafe.Add(a, uint32(HR))) = HT + 16
	tM = 0
	goto al
iQ:
	Ho = m.G2
	Hp = m.G2
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)))
	*(*int32)(unsafe.Add(a, uint32(Ho))) = Hq - 4
	Hr = m.G2
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
	nt = Ht
	goto iR
iS:
	tw = 2
	cv = tw
	bc = base.B2i32(T == tw)
	goto iT
iU:
	if bc != 0 {
		cx = aD
		cy = T
		bd = cv
		cz = bc
		goto h
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if Hw == 0 {
		tC = aD
		tD = T
		tE = cv
		tF = bc
		goto iZ
	}
	nu = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if nu <= aD {
		cx = aD
		cy = T
		bd = cv
		cz = bc
		goto h
	}
	if aD < 0 {
		goto i5
	}
	cw = aD
i6:
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if Hx&32 == 0 {
		goto i7
	}
	tz = 2
	Hy = *(*int32)(unsafe.Add(a, uint32(T+44)))
	nx = *(*int32)(unsafe.Add(a, uint32(Hy+cw<<(uint(tz)%32))))
	if nx == -1 {
		cx = cw
		cy = T
		bd = tz
		cz = nx
		goto h
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(T+48)))
	ny = nx
	nz = Hz
i8:
	HA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	HB = *(*int32)(unsafe.Add(a, uint32(nz+cw<<2)))
	g8 = HB - ny
	g9 = HA
	nA = nz
	ha = ny
	goto iV
i5:
	nv = aD + nu
	if nv <= 0 {
		cx = nv
		cy = T
		bd = cv
		cz = bc
		goto h
	}
	cw = nv
	goto i6
i7:
	tx = 2
	ty = T + 36
	nw = *(*int32)(unsafe.Add(a, uint32(ty+cw<<(uint(tx)%32))))
	if nw == -1 {
		cx = cw
		cy = T
		bd = tx
		cz = nw
		goto h
	}
	ny = nw
	nz = ty + nu<<2
	goto i8
iW:
	m.StepsLeft = b - 1
	HD = Fn9661(m, g9, ha, g8)
	a = m.M
	b = m.StepsLeft
	HE = m.G1
	if HE == 1 {
		tH = g8
		tI = g9
		tJ = nA
		tK = ha
		tL = 0
		goto am
	}
	tB = HD
	goto iX
iY:
	tM = bd
	goto al
i0:
	HH = *(*int32)(unsafe.Add(a, _consts[4]))
	nB = HH
	goto i1
i2:
	m.StepsLeft = b - 1
	Fn5089(m, nB, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	tG = 1
	HJ = m.G1
	if HJ == tG {
		tH = nB
		tI = tD
		tJ = tE
		tK = tF
		tL = tG
		goto am
	}
	goto i3
i4:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	nC = 0
	HW = m.G1
	if HW == 2 {
		goto i9
	}
	aE = 7
	U = D
	tN = nC
	tO = nC
ja:
	H5 = m.G1
	if H5 == 2 {
		goto jb
	}
	nD = nC
jc:
	Ic = m.G1
	if Ic == 0 {
		goto jd
	}
	cA = tN
	be = tO
je:
	Id = m.G1
	if Id == 0 {
		goto jf
	}
	hd = aE
	he = U
	nK = cA
	hf = be
jg:
	Ik = m.G1
	tT = 0
	if base.B2i32(Ik == tT)|base.B2i32(nD == tT) != 0 {
		goto jh
	}
	tU = nK
ji:
	cC = hd
	cD = he
	bf = tU
	cE = hf
i:
	In = m.G1
	if In == 0 {
		goto jj
	}
	tV = cC
	tW = cD
	tX = bf
	tY = cE
jk:
	Io = m.G1
	if Io == 0 {
		goto jl
	}
	nL = tV
jm:
	Iq = m.G1
	if base.B2i32(Iq == 0)|base.B2i32(nD == 1) != 0 {
		goto jn
	}
jo:
	Is = m.G1
	if Is == 0 {
		goto jp
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	IC = m.G1
	if IC == 1 {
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
	v = t5
	goto eW
i9:
	HX = m.G2
	HY = m.G2
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	*(*int32)(unsafe.Add(a, uint32(HX))) = HZ - 16
	H0 = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(H0)))
	H1 = *(*int32)(unsafe.Add(a, uint32(hc)))
	H2 = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	H3 = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	H4 = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	aE = H1
	U = H4
	tN = H2
	tO = H3
	goto ja
ao:
	It = m.G2
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	*(*int32)(unsafe.Add(a, uint32(Iu))) = t4
	Iv = m.G2
	Iw = m.G2
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	*(*int32)(unsafe.Add(a, uint32(Iv))) = Ix + 4
	Iy = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(Iy)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = t0
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = t1
	*(*int32)(unsafe.Add(a, uint32(hg)+8)) = t2
	*(*int32)(unsafe.Add(a, uint32(hg)+12)) = t3
	Iz = m.G2
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	*(*int32)(unsafe.Add(a, uint32(Iz))) = IB + 16
	t5 = 0
	goto an
jb:
	H6 = m.G2
	H7 = m.G2
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	*(*int32)(unsafe.Add(a, uint32(H6))) = H8 - 4
	H9 = m.G2
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)))
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	nD = Ib
	goto jc
jd:
	tP = 2
	cA = tP
	be = base.B2i32(U == tP)
	goto je
jf:
	if be != 0 {
		cC = aE
		cD = U
		bf = cA
		cE = be
		goto i
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if Ie == 0 {
		tV = aE
		tW = U
		tX = cA
		tY = be
		goto jk
	}
	nE = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if nE <= aE {
		cC = aE
		cD = U
		bf = cA
		cE = be
		goto i
	}
	if aE < 0 {
		goto jq
	}
	cB = aE
jr:
	If = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if If&32 == 0 {
		goto js
	}
	tS = 2
	Ig = *(*int32)(unsafe.Add(a, uint32(U+44)))
	nH = *(*int32)(unsafe.Add(a, uint32(Ig+cB<<(uint(tS)%32))))
	if nH == -1 {
		cC = cB
		cD = U
		bf = tS
		cE = nH
		goto i
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(U+48)))
	nI = nH
	nJ = Ih
jt:
	Ii = *(*int32)(unsafe.Add(a, uint32(U+12)))
	Ij = *(*int32)(unsafe.Add(a, uint32(nJ+cB<<2)))
	hd = Ij - nI
	he = Ii
	nK = nJ
	hf = nI
	goto jg
jq:
	nF = aE + nE
	if nF <= 0 {
		cC = nF
		cD = U
		bf = cA
		cE = be
		goto i
	}
	cB = nF
	goto jr
js:
	tQ = 2
	tR = U + 36
	nG = *(*int32)(unsafe.Add(a, uint32(tR+cB<<(uint(tQ)%32))))
	if nG == -1 {
		cC = cB
		cD = U
		bf = tQ
		cE = nG
		goto i
	}
	nI = nG
	nJ = tR + nE<<2
	goto jt
jh:
	m.StepsLeft = b - 1
	Il = Fn9661(m, he, hf, hd)
	a = m.M
	b = m.StepsLeft
	Im = m.G1
	if Im == 1 {
		t0 = hd
		t1 = he
		t2 = nK
		t3 = hf
		t4 = 0
		goto ao
	}
	tU = Il
	goto ji
jj:
	t5 = bf
	goto an
jl:
	Ip = *(*int32)(unsafe.Add(a, _consts[4]))
	nL = Ip
	goto jm
jn:
	m.StepsLeft = b - 1
	Fn5089(m, nL, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	tZ = 1
	Ir = m.G1
	if Ir == tZ {
		t0 = nL
		t1 = tW
		t2 = tX
		t3 = tY
		t4 = tZ
		goto ao
	}
	goto jo
jp:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	nM = 0
	IE = m.G1
	if IE == 2 {
		goto ju
	}
	aF = 8
	V = D
	t6 = nM
	t7 = nM
jv:
	IN = m.G1
	if IN == 2 {
		goto jw
	}
	nN = nM
jx:
	IU = m.G1
	if IU == 0 {
		goto jy
	}
	cF = t6
	bg = t7
jz:
	IV = m.G1
	if IV == 0 {
		goto jA
	}
	hi = aF
	hj = V
	nU = cF
	hk = bg
jB:
	I2 = m.G1
	uc = 0
	if base.B2i32(I2 == uc)|base.B2i32(nN == uc) != 0 {
		goto jC
	}
	ud = nU
jD:
	cH = hi
	cI = hj
	bh = ud
	cJ = hk
j:
	I5 = m.G1
	if I5 == 0 {
		goto jE
	}
	ue = cH
	uf = cI
	ug = bh
	uh = cJ
jF:
	I6 = m.G1
	if I6 == 0 {
		goto jG
	}
	nV = ue
jH:
	I8 = m.G1
	if base.B2i32(I8 == 0)|base.B2i32(nN == 1) != 0 {
		goto jI
	}
jJ:
	Ja = m.G1
	if Ja == 0 {
		goto jK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Jk = m.G1
	if Jk == 1 {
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
	x = uo
	goto eY
ju:
	IF = m.G2
	IG = m.G2
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	*(*int32)(unsafe.Add(a, uint32(IF))) = IH - 16
	II = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(II)))
	IJ = *(*int32)(unsafe.Add(a, uint32(hh)))
	IK = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	IL = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	IM = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	aF = IJ
	V = IM
	t6 = IK
	t7 = IL
	goto jv
aq:
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Jc))) = un
	Jd = m.G2
	Je = m.G2
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Jf + 4
	Jg = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(Jg)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = uj
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = uk
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = ul
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = um
	Jh = m.G2
	Ji = m.G2
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	*(*int32)(unsafe.Add(a, uint32(Jh))) = Jj + 16
	uo = 0
	goto ap
jw:
	IO = m.G2
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	*(*int32)(unsafe.Add(a, uint32(IO))) = IQ - 4
	IR = m.G2
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	nN = IT
	goto jx
jy:
	t8 = 2
	cF = t8
	bg = base.B2i32(V == t8)
	goto jz
jA:
	if bg != 0 {
		cH = aF
		cI = V
		bh = cF
		cJ = bg
		goto j
	}
	IW = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if IW == 0 {
		ue = aF
		uf = V
		ug = cF
		uh = bg
		goto jF
	}
	nO = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if nO <= aF {
		cH = aF
		cI = V
		bh = cF
		cJ = bg
		goto j
	}
	if aF < 0 {
		goto jL
	}
	cG = aF
jM:
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if IX&32 == 0 {
		goto jN
	}
	ub = 2
	IY = *(*int32)(unsafe.Add(a, uint32(V+44)))
	nR = *(*int32)(unsafe.Add(a, uint32(IY+cG<<(uint(ub)%32))))
	if nR == -1 {
		cH = cG
		cI = V
		bh = ub
		cJ = nR
		goto j
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(V+48)))
	nS = nR
	nT = IZ
jO:
	I0 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	I1 = *(*int32)(unsafe.Add(a, uint32(nT+cG<<2)))
	hi = I1 - nS
	hj = I0
	nU = nT
	hk = nS
	goto jB
jL:
	nP = aF + nO
	if nP <= 0 {
		cH = nP
		cI = V
		bh = cF
		cJ = bg
		goto j
	}
	cG = nP
	goto jM
jN:
	t9 = 2
	ua = V + 36
	nQ = *(*int32)(unsafe.Add(a, uint32(ua+cG<<(uint(t9)%32))))
	if nQ == -1 {
		cH = cG
		cI = V
		bh = t9
		cJ = nQ
		goto j
	}
	nS = nQ
	nT = ua + nO<<2
	goto jO
jC:
	m.StepsLeft = b - 1
	I3 = Fn9661(m, hj, hk, hi)
	a = m.M
	b = m.StepsLeft
	I4 = m.G1
	if I4 == 1 {
		uj = hi
		uk = hj
		ul = nU
		um = hk
		un = 0
		goto aq
	}
	ud = I3
	goto jD
jE:
	uo = bh
	goto ap
jG:
	I7 = *(*int32)(unsafe.Add(a, _consts[4]))
	nV = I7
	goto jH
jI:
	m.StepsLeft = b - 1
	Fn5089(m, nV, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	ui = 1
	I9 = m.G1
	if I9 == ui {
		uj = nV
		uk = uf
		ul = ug
		um = uh
		un = ui
		goto aq
	}
	goto jJ
jK:
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	Jm = *(*int32)(unsafe.Add(a, _consts[5]))
	eB = Jm
	goto e0
e1:
	up = Jn
	goto e2
e3:
	Jo = m.G1
	if base.B2i32(Jo == 0)|base.B2i32(d == 14) != 0 {
		goto jP
	}
	nW = eB
jQ:
	Jr = m.G1
	if Jr == 0 {
		goto jR
	}
jS:
	nX = nW
	goto e4
jP:
	m.StepsLeft = b - 1
	Jp = Fn10017(m, 25221345, 4)
	a = m.M
	b = m.StepsLeft
	Jq = m.G1
	if Jq == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eB
		l = u
		n = ao
		o = v
		p = 14
		goto a
	}
	nW = Jp
	goto jQ
jR:
	*(*int32)(unsafe.Add(a, _consts[5])) = nW
	goto jS
e5:
	m.StepsLeft = b - 1
	Jt = Fn10025(m, nX)
	a = m.M
	b = m.StepsLeft
	eC = Jt
	goto e6
e7:
	eD = 0
	Jv = m.G1
	if Jv == 2 {
		goto jT
	}
	nY = ao
	cL = 10
	hm = eD
	uq = eD
	hn = eD
	ho = eD
jU:
	JG = m.G1
	if JG == 2 {
		goto jV
	}
	eE = eD
jW:
	JN = m.G1
	if JN == 0 {
		goto jX
	}
	hq = nY
	bi = uq
jY:
	JP = m.G1
	ur = 0
	if base.B2i32(JP == ur)|base.B2i32(eE == ur) != 0 {
		goto jZ
	}
	us = hq
j0:
	JS = m.G1
	if JS == 0 {
		goto j1
	}
	hr = us
j2:
	JU = m.G1
	if base.B2i32(JU == 0)|base.B2i32(eE == 1) != 0 {
		goto j3
	}
j4:
	JW = m.G1
	if JW == 0 {
		goto j5
	}
	hs = hr
	ht = hn
	hu = ho
j6:
	J0 = m.G1
	if base.B2i32(J0 == 0)|base.B2i32(eE == 2) != 0 {
		goto j7
	}
	eF = hs
j8:
	J3 = m.G1
	if J3 != 0 {
		goto j9
	}
	n0 = base.B2i32(hm == 0)
ka:
	J4 = m.G1
	if J4 == 0 {
		goto kb
	}
	hv = eF
kc:
	J6 = m.G1
	if base.B2i32(J6 == 0)|base.B2i32(eE == 3) != 0 {
		goto kd
	}
ke:
	J8 = m.G1
	if J8 == 0 {
		goto kf
	}
	hw = hv
ar:
	J9 = m.G1
	if J9 == 0 {
		goto kg
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Kj = m.G1
	if Kj == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eC
		l = u
		n = ao
		o = v
		p = 15
		goto a
	}
	y = uy
	goto e8
jT:
	Jw = m.G2
	Jx = m.G2
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(Jw))) = Jy - 24
	Jz = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(Jz)))
	JA = *(*int32)(unsafe.Add(a, uint32(cK)))
	JB = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	JC = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	JD = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	JE = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	JF = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	nY = JA
	cL = JF
	hm = JB
	uq = JC
	hn = JD
	ho = JE
	goto jU
w:
	Ka = m.G2
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(Kb))) = hB
	Kc = m.G2
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = Ke + 4
	Kf = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(Kf)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = hx
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = hz
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = hA
	Kg = m.G2
	Kh = m.G2
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)))
	*(*int32)(unsafe.Add(a, uint32(Kg))) = Ki + 24
	uy = 0
	goto as
jV:
	JH = m.G2
	JI = m.G2
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JH))) = JJ - 4
	JK = m.G2
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	eE = JM
	goto jW
jX:
	JO = m.G0
	hp = JO - 16
	m.G0 = hp
	*(*int32)(unsafe.Add(a, uint32(hp)+12)) = nY
	hq = hp + 12
	bi = hp
	goto jY
jZ:
	m.StepsLeft = b - 1
	JQ = Fn9639(m, hq)
	a = m.M
	b = m.StepsLeft
	JR = m.G1
	if JR == 1 {
		hx = hq
		hy = cL
		hz = hn
		hA = ho
		hB = 0
		goto w
	}
	us = JQ
	goto j0
j1:
	JT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	hr = JT
	goto j2
j3:
	m.StepsLeft = b - 1
	Fn9644(m, hr)
	a = m.M
	b = m.StepsLeft
	ut = 1
	JV = m.G1
	if JV == ut {
		hx = hr
		hy = cL
		hz = hn
		hA = ho
		hB = ut
		goto w
	}
	goto j4
j5:
	nZ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	uu = nZ + 16
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+1)))
	if JX&32 != 0 {
		goto kh
	}
	uv = uu
ki:
	if hm != 0 {
		goto kj
	}
	uw = bi + 8
kk:
	JZ = *(*int32)(unsafe.Add(a, uint32(nZ+12)))
	hs = JZ
	ht = uv
	hu = uw
	goto j6
kh:
	JY = *(*int32)(unsafe.Add(a, uint32(uu)))
	uv = JY
	goto ki
kj:
	uw = 0
	goto kk
j7:
	m.StepsLeft = b - 1
	J1 = Fn4260(m, ht, hs, hu, 0, cL, 7)
	a = m.M
	b = m.StepsLeft
	J2 = m.G1
	if J2 == 1 {
		hx = hs
		hy = cL
		hz = ht
		hA = hu
		hB = 2
		goto w
	}
	eF = J1
	goto j8
j9:
	n0 = cL
	goto ka
kb:
	if n0 != 0 {
		hw = eF
		goto ar
	}
	if eF != 2 {
		hw = eF
		goto ar
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	hv = J5
	goto kc
kd:
	m.StepsLeft = b - 1
	Fn4267(m, hv)
	a = m.M
	b = m.StepsLeft
	J7 = m.G1
	if J7 == 1 {
		hx = hv
		hy = n0
		hz = ht
		hA = hu
		hB = 3
		goto w
	}
	goto ke
kf:
	base.Wasm_trap_unreachable()
	for {
	}
kg:
	m.G0 = bi + 16
	if hw == 2 {
		goto kl
	}
	ux = hw
km:
	uy = ux
	goto as
kl:
	ux = 1
	goto km
e9:
	m.StepsLeft = b - 1
	Kl = Fn6057(m, c, eC, y)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eC
		l = u
		n = y
		o = v
		p = 16
		goto a
	}
	uz = Kl
	goto fa
fb:
	hC = uz
	goto fc
fd:
	if hC != 0 {
		uL = P
		B = hC
		goto fp
	}
	Kp = *(*int32)(unsafe.Add(a, _consts[6]))
	eG = Kp
	goto fe
ff:
	uA = Kq
	goto fg
fh:
	Kr = m.G1
	if base.B2i32(Kr == 0)|base.B2i32(d == 17) != 0 {
		goto kn
	}
	n1 = eG
ko:
	Ku = m.G1
	if Ku == 0 {
		goto kp
	}
kq:
	n2 = n1
	goto fi
kn:
	m.StepsLeft = b - 1
	Ks = Fn10017(m, 25228237, 3)
	a = m.M
	b = m.StepsLeft
	Kt = m.G1
	if Kt == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eG
		l = u
		n = y
		o = v
		p = 17
		goto a
	}
	n1 = Ks
	goto ko
kp:
	*(*int32)(unsafe.Add(a, _consts[6])) = n1
	goto kq
fj:
	m.StepsLeft = b - 1
	Kw = Fn10025(m, n2)
	a = m.M
	b = m.StepsLeft
	eH = Kw
	goto fk
fl:
	eI = 0
	Ky = m.G1
	if Ky == 2 {
		goto kr
	}
	n3 = P
	cO = 10
	hD = eI
	uB = eI
	hE = eI
	hF = eI
ks:
	KJ = m.G1
	if KJ == 2 {
		goto kt
	}
	eJ = eI
ku:
	KQ = m.G1
	if KQ == 0 {
		goto kv
	}
	hH = n3
	bj = uB
kw:
	KS = m.G1
	uC = 0
	if base.B2i32(KS == uC)|base.B2i32(eJ == uC) != 0 {
		goto kx
	}
	uD = hH
ky:
	KV = m.G1
	if KV == 0 {
		goto kz
	}
	hI = uD
kA:
	KX = m.G1
	if base.B2i32(KX == 0)|base.B2i32(eJ == 1) != 0 {
		goto kB
	}
kC:
	KZ = m.G1
	if KZ == 0 {
		goto kD
	}
	hJ = hI
	hK = hE
	hL = hF
kE:
	K3 = m.G1
	if base.B2i32(K3 == 0)|base.B2i32(eJ == 2) != 0 {
		goto kF
	}
	eK = hJ
kG:
	K6 = m.G1
	if K6 != 0 {
		goto kH
	}
	n5 = base.B2i32(hD == 0)
kI:
	K7 = m.G1
	if K7 == 0 {
		goto kJ
	}
	hM = eK
kK:
	K9 = m.G1
	if base.B2i32(K9 == 0)|base.B2i32(eJ == 3) != 0 {
		goto kL
	}
kM:
	Lb = m.G1
	if Lb == 0 {
		goto kN
	}
	hN = hM
at:
	Lc = m.G1
	if Lc == 0 {
		goto kO
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Lm = m.G1
	if Lm == 1 {
		e = P
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eH
		l = u
		n = y
		o = v
		p = 18
		goto a
	}
	hT = uJ
	goto fm
kr:
	Kz = m.G2
	KA = m.G2
	KB = *(*int32)(unsafe.Add(a, uint32(KA)))
	*(*int32)(unsafe.Add(a, uint32(Kz))) = KB - 24
	KC = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(KC)))
	KD = *(*int32)(unsafe.Add(a, uint32(cN)))
	KE = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	KF = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	KG = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	KH = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	KI = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	n3 = KD
	cO = KI
	hD = KE
	uB = KF
	hE = KG
	hF = KH
	goto ks
x:
	Ld = m.G2
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	*(*int32)(unsafe.Add(a, uint32(Le))) = hS
	Lf = m.G2
	Lg = m.G2
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)))
	*(*int32)(unsafe.Add(a, uint32(Lf))) = Lh + 4
	Li = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(Li)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = hO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = hD
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = hQ
	*(*int32)(unsafe.Add(a, uint32(cP)+20)) = hR
	Lj = m.G2
	Lk = m.G2
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)))
	*(*int32)(unsafe.Add(a, uint32(Lj))) = Ll + 24
	uJ = 0
	goto au
kt:
	KK = m.G2
	KL = m.G2
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	*(*int32)(unsafe.Add(a, uint32(KK))) = KM - 4
	KN = m.G2
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	KP = *(*int32)(unsafe.Add(a, uint32(KO)))
	eJ = KP
	goto ku
kv:
	KR = m.G0
	hG = KR - 16
	m.G0 = hG
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = n3
	hH = hG + 12
	bj = hG
	goto kw
kx:
	m.StepsLeft = b - 1
	KT = Fn9639(m, hH)
	a = m.M
	b = m.StepsLeft
	KU = m.G1
	if KU == 1 {
		hO = hH
		hP = cO
		hQ = hE
		hR = hF
		hS = 0
		goto x
	}
	uD = KT
	goto ky
kz:
	KW = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	hI = KW
	goto kA
kB:
	m.StepsLeft = b - 1
	Fn9644(m, hI)
	a = m.M
	b = m.StepsLeft
	uE = 1
	KY = m.G1
	if KY == uE {
		hO = hI
		hP = cO
		hQ = hE
		hR = hF
		hS = uE
		goto x
	}
	goto kC
kD:
	n4 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	uF = n4 + 16
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(n4)+1)))
	if K0&32 != 0 {
		goto kP
	}
	uG = uF
kQ:
	if hD != 0 {
		goto kR
	}
	uH = bj + 8
kS:
	K2 = *(*int32)(unsafe.Add(a, uint32(n4+12)))
	hJ = K2
	hK = uG
	hL = uH
	goto kE
kP:
	K1 = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = K1
	goto kQ
kR:
	uH = 0
	goto kS
kF:
	m.StepsLeft = b - 1
	K4 = Fn4260(m, hK, hJ, hL, 0, cO, 7)
	a = m.M
	b = m.StepsLeft
	K5 = m.G1
	if K5 == 1 {
		hO = hJ
		hP = cO
		hQ = hK
		hR = hL
		hS = 2
		goto x
	}
	eK = K4
	goto kG
kH:
	n5 = cO
	goto kI
kJ:
	if n5 != 0 {
		hN = eK
		goto at
	}
	if eK != 2 {
		hN = eK
		goto at
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	hM = K8
	goto kK
kL:
	m.StepsLeft = b - 1
	Fn4267(m, hM)
	a = m.M
	b = m.StepsLeft
	La = m.G1
	if La == 1 {
		hO = hM
		hP = n5
		hQ = hK
		hR = hL
		hS = 3
		goto x
	}
	goto kM
kN:
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	m.G0 = bj + 16
	if hN == 2 {
		goto kT
	}
	uI = hN
kU:
	uJ = uI
	goto au
kT:
	uI = 1
	goto kU
fn:
	m.StepsLeft = b - 1
	Lo = Fn6057(m, c, eH, hT)
	a = m.M
	b = m.StepsLeft
	Lp = m.G1
	if Lp == 1 {
		e = hT
		f = x
		g = G
		h = w
		i = t
		j = c
		k = eH
		l = u
		n = y
		o = v
		p = 19
		goto a
	}
	uK = Lo
	goto fo
fq:
	hU = uL
	goto fr
fs:
	if hU != 0 {
		uX = hU
		eQ = G
		goto fE
	}
	Ls = *(*int32)(unsafe.Add(a, _consts[7]))
	eL = Ls
	goto ft
fu:
	uM = Lt
	goto fv
fw:
	Lu = m.G1
	if base.B2i32(Lu == 0)|base.B2i32(d == 20) != 0 {
		goto kV
	}
	n6 = eL
kW:
	Lx = m.G1
	if Lx == 0 {
		goto kX
	}
kY:
	n7 = n6
	goto fx
kV:
	m.StepsLeft = b - 1
	Lv = Fn10017(m, 25170264, 4)
	a = m.M
	b = m.StepsLeft
	Lw = m.G1
	if Lw == 1 {
		e = eL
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
	n6 = Lv
	goto kW
kX:
	*(*int32)(unsafe.Add(a, _consts[7])) = n6
	goto kY
fy:
	m.StepsLeft = b - 1
	Lz = Fn10025(m, n7)
	a = m.M
	b = m.StepsLeft
	eM = Lz
	goto fz
fA:
	eN = 0
	LB = m.G1
	if LB == 2 {
		goto kZ
	}
	n8 = G
	cR = 10
	hV = eN
	uN = eN
	hW = eN
	hX = eN
k0:
	LM = m.G1
	if LM == 2 {
		goto k1
	}
	eO = eN
k2:
	LT = m.G1
	if LT == 0 {
		goto k3
	}
	hZ = n8
	bk = uN
k4:
	LV = m.G1
	uO = 0
	if base.B2i32(LV == uO)|base.B2i32(eO == uO) != 0 {
		goto k5
	}
	uP = hZ
k6:
	LY = m.G1
	if LY == 0 {
		goto k7
	}
	h0 = uP
k8:
	L0 = m.G1
	if base.B2i32(L0 == 0)|base.B2i32(eO == 1) != 0 {
		goto k9
	}
la:
	L6 = m.G1
	if L6 == 0 {
		goto lb
	}
	h1 = h0
	h2 = hW
	h3 = hX
lc:
	Mc = m.G1
	if base.B2i32(Mc == 0)|base.B2i32(eO == 2) != 0 {
		goto ld
	}
	eP = h1
le:
	Mf = m.G1
	if Mf != 0 {
		goto lf
	}
	oa = base.B2i32(hV == 0)
lg:
	Mg = m.G1
	if Mg == 0 {
		goto lh
	}
	h4 = eP
li:
	Mi = m.G1
	if base.B2i32(Mi == 0)|base.B2i32(eO == 3) != 0 {
		goto lj
	}
lk:
	Mk = m.G1
	if Mk == 0 {
		goto ll
	}
	h5 = h4
av:
	Ml = m.G1
	if Ml == 0 {
		goto lm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Mv = m.G1
	if Mv == 1 {
		e = eM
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
	ib = uV
	goto fB
kZ:
	LC = m.G2
	LD = m.G2
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	*(*int32)(unsafe.Add(a, uint32(LC))) = LE - 24
	LF = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(LF)))
	LG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	LH = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	LI = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	LJ = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	LK = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	LL = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	n8 = LG
	cR = LL
	hV = LH
	uN = LI
	hW = LJ
	hX = LK
	goto k0
y:
	Mm = m.G2
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)))
	*(*int32)(unsafe.Add(a, uint32(Mn))) = ia
	Mo = m.G2
	Mp = m.G2
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)))
	*(*int32)(unsafe.Add(a, uint32(Mo))) = Mq + 4
	Mr = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = h6
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = hV
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = h8
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = h9
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu + 24
	uV = 0
	goto aw
k1:
	LN = m.G2
	LO = m.G2
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	*(*int32)(unsafe.Add(a, uint32(LN))) = LP - 4
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	eO = LS
	goto k2
k3:
	LU = m.G0
	hY = LU - 16
	m.G0 = hY
	*(*int32)(unsafe.Add(a, uint32(hY)+12)) = n8
	hZ = hY + 12
	bk = hY
	goto k4
k5:
	m.StepsLeft = b - 1
	LW = Fn9639(m, hZ)
	a = m.M
	b = m.StepsLeft
	LX = m.G1
	if LX == 1 {
		h6 = hZ
		h7 = cR
		h8 = hW
		h9 = hX
		ia = 0
		goto y
	}
	uP = LW
	goto k6
k7:
	LZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	h0 = LZ
	goto k8
k9:
	m.StepsLeft = b - 1
	Fn9644(m, h0)
	a = m.M
	b = m.StepsLeft
	uQ = 1
	L2 = m.G1
	if L2 == uQ {
		h6 = h0
		h7 = cR
		h8 = hW
		h9 = hX
		ia = uQ
		goto y
	}
	goto la
lb:
	n9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	uR = n9 + 16
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(n9)+1)))
	if L9&32 != 0 {
		goto ln
	}
	uS = uR
lo:
	if hV != 0 {
		goto lp
	}
	uT = bk + 8
lq:
	Mb = *(*int32)(unsafe.Add(a, uint32(n9+12)))
	h1 = Mb
	h2 = uS
	h3 = uT
	goto lc
ln:
	Ma = *(*int32)(unsafe.Add(a, uint32(uR)))
	uS = Ma
	goto lo
lp:
	uT = 0
	goto lq
ld:
	m.StepsLeft = b - 1
	Md = Fn4260(m, h2, h1, h3, 0, cR, 7)
	a = m.M
	b = m.StepsLeft
	Me = m.G1
	if Me == 1 {
		h6 = h1
		h7 = cR
		h8 = h2
		h9 = h3
		ia = 2
		goto y
	}
	eP = Md
	goto le
lf:
	oa = cR
	goto lg
lh:
	if oa != 0 {
		h5 = eP
		goto av
	}
	if eP != 2 {
		h5 = eP
		goto av
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	h4 = Mh
	goto li
lj:
	m.StepsLeft = b - 1
	Fn4267(m, h4)
	a = m.M
	b = m.StepsLeft
	Mj = m.G1
	if Mj == 1 {
		h6 = h4
		h7 = oa
		h8 = h2
		h9 = h3
		ia = 3
		goto y
	}
	goto lk
ll:
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	m.G0 = bk + 16
	if h5 == 2 {
		goto lr
	}
	uU = h5
ls:
	uV = uU
	goto aw
lr:
	uU = 1
	goto ls
fC:
	m.StepsLeft = b - 1
	Mx = Fn6057(m, c, eM, ib)
	a = m.M
	b = m.StepsLeft
	My = m.G1
	if My == 1 {
		e = eM
		f = x
		g = ib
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
	uW = Mx
	goto fD
fF:
	ic = uX
	goto fG
fH:
	if ic != 0 {
		u9 = ic
		eW = eQ
		goto fT
	}
	MB = *(*int32)(unsafe.Add(a, _consts[8]))
	eR = MB
	goto fI
fJ:
	uY = MC
	goto fK
fL:
	MD = m.G1
	if base.B2i32(MD == 0)|base.B2i32(d == 23) != 0 {
		goto lt
	}
	ob = eR
lu:
	MG = m.G1
	if MG == 0 {
		goto lv
	}
lw:
	oc = ob
	goto fM
lt:
	m.StepsLeft = b - 1
	ME = Fn10017(m, 25209631, 4)
	a = m.M
	b = m.StepsLeft
	MF = m.G1
	if MF == 1 {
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
		p = 23
		goto a
	}
	ob = ME
	goto lu
lv:
	*(*int32)(unsafe.Add(a, _consts[8])) = ob
	goto lw
fN:
	m.StepsLeft = b - 1
	MI = Fn10025(m, oc)
	a = m.M
	b = m.StepsLeft
	eS = MI
	goto fO
fP:
	eT = 0
	MK = m.G1
	if MK == 2 {
		goto lx
	}
	od = w
	cU = 10
	id = eT
	uZ = eT
	ie = eT
	ig = eT
ly:
	MV = m.G1
	if MV == 2 {
		goto lz
	}
	eU = eT
lA:
	M2 = m.G1
	if M2 == 0 {
		goto lB
	}
	ii = od
	bl = uZ
lC:
	M4 = m.G1
	u0 = 0
	if base.B2i32(M4 == u0)|base.B2i32(eU == u0) != 0 {
		goto lD
	}
	u1 = ii
lE:
	M7 = m.G1
	if M7 == 0 {
		goto lF
	}
	ij = u1
lG:
	M9 = m.G1
	if base.B2i32(M9 == 0)|base.B2i32(eU == 1) != 0 {
		goto lH
	}
lI:
	Nb = m.G1
	if Nb == 0 {
		goto lJ
	}
	ik = ij
	il = ie
	im = ig
lK:
	Nf = m.G1
	if base.B2i32(Nf == 0)|base.B2i32(eU == 2) != 0 {
		goto lL
	}
	eV = ik
lM:
	Ni = m.G1
	if Ni != 0 {
		goto lN
	}
	of = base.B2i32(id == 0)
lO:
	Nj = m.G1
	if Nj == 0 {
		goto lP
	}
	in = eV
lQ:
	Nl = m.G1
	if base.B2i32(Nl == 0)|base.B2i32(eU == 3) != 0 {
		goto lR
	}
lS:
	Nn = m.G1
	if Nn == 0 {
		goto lT
	}
	io = in
ax:
	No = m.G1
	if No == 0 {
		goto lU
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Ny = m.G1
	if Ny == 1 {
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
		p = 24
		goto a
	}
	iu = u7
	goto fQ
lx:
	ML = m.G2
	MM = m.G2
	MN = *(*int32)(unsafe.Add(a, uint32(MM)))
	*(*int32)(unsafe.Add(a, uint32(ML))) = MN - 24
	MO = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(MO)))
	MP = *(*int32)(unsafe.Add(a, uint32(cT)))
	MQ = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	MR = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	MS = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	MT = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	MU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	od = MP
	cU = MU
	id = MQ
	uZ = MR
	ie = MS
	ig = MT
	goto ly
z:
	Np = m.G2
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	*(*int32)(unsafe.Add(a, uint32(Nq))) = it
	Nr = m.G2
	Ns = m.G2
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	*(*int32)(unsafe.Add(a, uint32(Nr))) = Nt + 4
	Nu = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(Nu)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ip
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = ir
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = is
	Nv = m.G2
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nv))) = Nx + 24
	u7 = 0
	goto ay
lz:
	MW = m.G2
	MX = m.G2
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	*(*int32)(unsafe.Add(a, uint32(MW))) = MY - 4
	MZ = m.G2
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)))
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	eU = M1
	goto lA
lB:
	M3 = m.G0
	ih = M3 - 16
	m.G0 = ih
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = od
	ii = ih + 12
	bl = ih
	goto lC
lD:
	m.StepsLeft = b - 1
	M5 = Fn9639(m, ii)
	a = m.M
	b = m.StepsLeft
	M6 = m.G1
	if M6 == 1 {
		ip = ii
		iq = cU
		ir = ie
		is = ig
		it = 0
		goto z
	}
	u1 = M5
	goto lE
lF:
	M8 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ij = M8
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn9644(m, ij)
	a = m.M
	b = m.StepsLeft
	u2 = 1
	Na = m.G1
	if Na == u2 {
		ip = ij
		iq = cU
		ir = ie
		is = ig
		it = u2
		goto z
	}
	goto lI
lJ:
	oe = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	u3 = oe + 16
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(oe)+1)))
	if Nc&32 != 0 {
		goto lV
	}
	u4 = u3
lW:
	if id != 0 {
		goto lX
	}
	u5 = bl + 8
lY:
	Ne = *(*int32)(unsafe.Add(a, uint32(oe+12)))
	ik = Ne
	il = u4
	im = u5
	goto lK
lV:
	Nd = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = Nd
	goto lW
lX:
	u5 = 0
	goto lY
lL:
	m.StepsLeft = b - 1
	Ng = Fn4260(m, il, ik, im, 0, cU, 7)
	a = m.M
	b = m.StepsLeft
	Nh = m.G1
	if Nh == 1 {
		ip = ik
		iq = cU
		ir = il
		is = im
		it = 2
		goto z
	}
	eV = Ng
	goto lM
lN:
	of = cU
	goto lO
lP:
	if of != 0 {
		io = eV
		goto ax
	}
	if eV != 2 {
		io = eV
		goto ax
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	in = Nk
	goto lQ
lR:
	m.StepsLeft = b - 1
	Fn4267(m, in)
	a = m.M
	b = m.StepsLeft
	Nm = m.G1
	if Nm == 1 {
		ip = in
		iq = of
		ir = il
		is = im
		it = 3
		goto z
	}
	goto lS
lT:
	base.Wasm_trap_unreachable()
	for {
	}
lU:
	m.G0 = bl + 16
	if io == 2 {
		goto lZ
	}
	u6 = io
l0:
	u7 = u6
	goto ay
lZ:
	u6 = 1
	goto l0
fR:
	m.StepsLeft = b - 1
	NA = Fn6057(m, c, eS, iu)
	a = m.M
	b = m.StepsLeft
	NB = m.G1
	if NB == 1 {
		e = eS
		f = x
		g = iu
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
	u8 = NA
	goto fS
fU:
	iv = u9
	goto fV
fW:
	if iv != 0 {
		vl = iv
		e2 = eW
		goto f8
	}
	NE = *(*int32)(unsafe.Add(a, _consts[9]))
	eX = NE
	goto fX
fY:
	va = NF
	goto fZ
f0:
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(d == 26) != 0 {
		goto l1
	}
	og = eX
l2:
	NJ = m.G1
	if NJ == 0 {
		goto l3
	}
l4:
	oh = og
	goto f1
l1:
	m.StepsLeft = b - 1
	NH = Fn10017(m, 25234828, 3)
	a = m.M
	b = m.StepsLeft
	NI = m.G1
	if NI == 1 {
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
		p = 26
		goto a
	}
	og = NH
	goto l2
l3:
	*(*int32)(unsafe.Add(a, _consts[9])) = og
	goto l4
f2:
	m.StepsLeft = b - 1
	NL = Fn10025(m, oh)
	a = m.M
	b = m.StepsLeft
	eY = NL
	goto f3
f4:
	eZ = 0
	NN = m.G1
	if NN == 2 {
		goto l5
	}
	oi = t
	cX = 10
	iw = eZ
	vb = eZ
	ix = eZ
	iy = eZ
l6:
	NY = m.G1
	if NY == 2 {
		goto l7
	}
	e0 = eZ
l8:
	N5 = m.G1
	if N5 == 0 {
		goto l9
	}
	iA = oi
	bm = vb
ma:
	N7 = m.G1
	vc = 0
	if base.B2i32(N7 == vc)|base.B2i32(e0 == vc) != 0 {
		goto mb
	}
	vd = iA
mc:
	Oa = m.G1
	if Oa == 0 {
		goto md
	}
	iB = vd
me:
	Oc = m.G1
	if base.B2i32(Oc == 0)|base.B2i32(e0 == 1) != 0 {
		goto mf
	}
mg:
	Oe = m.G1
	if Oe == 0 {
		goto mh
	}
	iC = iB
	iD = ix
	iE = iy
mi:
	Oi = m.G1
	if base.B2i32(Oi == 0)|base.B2i32(e0 == 2) != 0 {
		goto mj
	}
	e1 = iC
mk:
	Ol = m.G1
	if Ol != 0 {
		goto ml
	}
	ok = base.B2i32(iw == 0)
mm:
	Om = m.G1
	if Om == 0 {
		goto mn
	}
	iF = e1
mo:
	Oo = m.G1
	if base.B2i32(Oo == 0)|base.B2i32(e0 == 3) != 0 {
		goto mp
	}
mq:
	Oq = m.G1
	if Oq == 0 {
		goto mr
	}
	iG = iF
az:
	Or = m.G1
	if Or == 0 {
		goto ms
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	OB = m.G1
	if OB == 1 {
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
		p = 27
		goto a
	}
	iM = vj
	goto f5
l5:
	NO = m.G2
	NP = m.G2
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)))
	*(*int32)(unsafe.Add(a, uint32(NO))) = NQ - 24
	NR = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(NR)))
	NS = *(*int32)(unsafe.Add(a, uint32(cW)))
	NT = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	NU = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	NV = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	NW = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	NX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	oi = NS
	cX = NX
	iw = NT
	vb = NU
	ix = NV
	iy = NW
	goto l6
A:
	Os = m.G2
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)))
	*(*int32)(unsafe.Add(a, uint32(Ot))) = iL
	Ou = m.G2
	Ov = m.G2
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	*(*int32)(unsafe.Add(a, uint32(Ou))) = Ow + 4
	Ox = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(Ox)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = iH
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = iJ
	*(*int32)(unsafe.Add(a, uint32(cY)+20)) = iK
	Oy = m.G2
	Oz = m.G2
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)))
	*(*int32)(unsafe.Add(a, uint32(Oy))) = OA + 24
	vj = 0
	goto aA
l7:
	NZ = m.G2
	N0 = m.G2
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
	*(*int32)(unsafe.Add(a, uint32(NZ))) = N1 - 4
	N2 = m.G2
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)))
	e0 = N4
	goto l8
l9:
	N6 = m.G0
	iz = N6 - 16
	m.G0 = iz
	*(*int32)(unsafe.Add(a, uint32(iz)+12)) = oi
	iA = iz + 12
	bm = iz
	goto ma
mb:
	m.StepsLeft = b - 1
	N8 = Fn9639(m, iA)
	a = m.M
	b = m.StepsLeft
	N9 = m.G1
	if N9 == 1 {
		iH = iA
		iI = cX
		iJ = ix
		iK = iy
		iL = 0
		goto A
	}
	vd = N8
	goto mc
md:
	Ob = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	iB = Ob
	goto me
mf:
	m.StepsLeft = b - 1
	Fn9644(m, iB)
	a = m.M
	b = m.StepsLeft
	ve = 1
	Od = m.G1
	if Od == ve {
		iH = iB
		iI = cX
		iJ = ix
		iK = iy
		iL = ve
		goto A
	}
	goto mg
mh:
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	vf = oj + 16
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+1)))
	if Of&32 != 0 {
		goto mt
	}
	vg = vf
mu:
	if iw != 0 {
		goto mv
	}
	vh = bm + 8
mw:
	Oh = *(*int32)(unsafe.Add(a, uint32(oj+12)))
	iC = Oh
	iD = vg
	iE = vh
	goto mi
mt:
	Og = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = Og
	goto mu
mv:
	vh = 0
	goto mw
mj:
	m.StepsLeft = b - 1
	Oj = Fn4260(m, iD, iC, iE, 0, cX, 7)
	a = m.M
	b = m.StepsLeft
	Ok = m.G1
	if Ok == 1 {
		iH = iC
		iI = cX
		iJ = iD
		iK = iE
		iL = 2
		goto A
	}
	e1 = Oj
	goto mk
ml:
	ok = cX
	goto mm
mn:
	if ok != 0 {
		iG = e1
		goto az
	}
	if e1 != 2 {
		iG = e1
		goto az
	}
	On = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	iF = On
	goto mo
mp:
	m.StepsLeft = b - 1
	Fn4267(m, iF)
	a = m.M
	b = m.StepsLeft
	Op = m.G1
	if Op == 1 {
		iH = iF
		iI = ok
		iJ = iD
		iK = iE
		iL = 3
		goto A
	}
	goto mq
mr:
	base.Wasm_trap_unreachable()
	for {
	}
ms:
	m.G0 = bm + 16
	if iG == 2 {
		goto mx
	}
	vi = iG
my:
	vj = vi
	goto aA
mx:
	vi = 1
	goto my
f6:
	m.StepsLeft = b - 1
	OD = Fn6057(m, c, eY, iM)
	a = m.M
	b = m.StepsLeft
	OE = m.G1
	if OE == 1 {
		e = eY
		f = x
		g = iM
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
	vk = OD
	goto f7
f9:
	iN = vl
	goto ga
gb:
	if iN != 0 {
		vx = iN
		e8 = e2
		goto gn
	}
	OH = *(*int32)(unsafe.Add(a, _consts[10]))
	e3 = OH
	goto gc
gd:
	vm = OI
	goto ge
gf:
	OJ = m.G1
	if base.B2i32(OJ == 0)|base.B2i32(d == 29) != 0 {
		goto mz
	}
	ol = e3
mA:
	OM = m.G1
	if OM == 0 {
		goto mB
	}
mC:
	om = ol
	goto gg
mz:
	m.StepsLeft = b - 1
	OK = Fn10017(m, 25299045, 3)
	a = m.M
	b = m.StepsLeft
	OL = m.G1
	if OL == 1 {
		e = e3
		f = x
		g = e2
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
	ol = OK
	goto mA
mB:
	*(*int32)(unsafe.Add(a, _consts[10])) = ol
	goto mC
gh:
	m.StepsLeft = b - 1
	OO = Fn10025(m, om)
	a = m.M
	b = m.StepsLeft
	e4 = OO
	goto gi
gj:
	e5 = 0
	OQ = m.G1
	if OQ == 2 {
		goto mD
	}
	on = u
	c0 = 10
	iO = e5
	vn = e5
	iP = e5
	iQ = e5
mE:
	O1 = m.G1
	if O1 == 2 {
		goto mF
	}
	e6 = e5
mG:
	O8 = m.G1
	if O8 == 0 {
		goto mH
	}
	iS = on
	bn = vn
mI:
	Pa = m.G1
	vo = 0
	if base.B2i32(Pa == vo)|base.B2i32(e6 == vo) != 0 {
		goto mJ
	}
	vp = iS
mK:
	Pd = m.G1
	if Pd == 0 {
		goto mL
	}
	iT = vp
mM:
	Pf = m.G1
	if base.B2i32(Pf == 0)|base.B2i32(e6 == 1) != 0 {
		goto mN
	}
mO:
	Ph = m.G1
	if Ph == 0 {
		goto mP
	}
	iU = iT
	iV = iP
	iW = iQ
mQ:
	Pl = m.G1
	if base.B2i32(Pl == 0)|base.B2i32(e6 == 2) != 0 {
		goto mR
	}
	e7 = iU
mS:
	Po = m.G1
	if Po != 0 {
		goto mT
	}
	op = base.B2i32(iO == 0)
mU:
	Pp = m.G1
	if Pp == 0 {
		goto mV
	}
	iX = e7
mW:
	Pr = m.G1
	if base.B2i32(Pr == 0)|base.B2i32(e6 == 3) != 0 {
		goto mX
	}
mY:
	Pt = m.G1
	if Pt == 0 {
		goto mZ
	}
	iY = iX
aB:
	Pu = m.G1
	if Pu == 0 {
		goto m0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	PE = m.G1
	if PE == 1 {
		e = e4
		f = x
		g = e2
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
	i4 = vv
	goto gk
mD:
	OR = m.G2
	OS = m.G2
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	*(*int32)(unsafe.Add(a, uint32(OR))) = OT - 24
	OU = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(OU)))
	OV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	OW = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	OX = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	OY = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	OZ = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	O0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	on = OV
	c0 = O0
	iO = OW
	vn = OX
	iP = OY
	iQ = OZ
	goto mE
B:
	Pv = m.G2
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	*(*int32)(unsafe.Add(a, uint32(Pw))) = i3
	Px = m.G2
	Py = m.G2
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)))
	*(*int32)(unsafe.Add(a, uint32(Px))) = Pz + 4
	PA = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(PA)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = iZ
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = iO
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = i1
	*(*int32)(unsafe.Add(a, uint32(c1)+20)) = i2
	PB = m.G2
	PC = m.G2
	PD = *(*int32)(unsafe.Add(a, uint32(PC)))
	*(*int32)(unsafe.Add(a, uint32(PB))) = PD + 24
	vv = 0
	goto aC
mF:
	O2 = m.G2
	O3 = m.G2
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)))
	*(*int32)(unsafe.Add(a, uint32(O2))) = O4 - 4
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	e6 = O7
	goto mG
mH:
	O9 = m.G0
	iR = O9 - 16
	m.G0 = iR
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = on
	iS = iR + 12
	bn = iR
	goto mI
mJ:
	m.StepsLeft = b - 1
	Pb = Fn9639(m, iS)
	a = m.M
	b = m.StepsLeft
	Pc = m.G1
	if Pc == 1 {
		iZ = iS
		i0 = c0
		i1 = iP
		i2 = iQ
		i3 = 0
		goto B
	}
	vp = Pb
	goto mK
mL:
	Pe = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	iT = Pe
	goto mM
mN:
	m.StepsLeft = b - 1
	Fn9644(m, iT)
	a = m.M
	b = m.StepsLeft
	vq = 1
	Pg = m.G1
	if Pg == vq {
		iZ = iT
		i0 = c0
		i1 = iP
		i2 = iQ
		i3 = vq
		goto B
	}
	goto mO
mP:
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	vr = oo + 16
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+1)))
	if Pi&32 != 0 {
		goto m1
	}
	vs = vr
m2:
	if iO != 0 {
		goto m3
	}
	vt = bn + 8
m4:
	Pk = *(*int32)(unsafe.Add(a, uint32(oo+12)))
	iU = Pk
	iV = vs
	iW = vt
	goto mQ
m1:
	Pj = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = Pj
	goto m2
m3:
	vt = 0
	goto m4
mR:
	m.StepsLeft = b - 1
	Pm = Fn4260(m, iV, iU, iW, 0, c0, 7)
	a = m.M
	b = m.StepsLeft
	Pn = m.G1
	if Pn == 1 {
		iZ = iU
		i0 = c0
		i1 = iV
		i2 = iW
		i3 = 2
		goto B
	}
	e7 = Pm
	goto mS
mT:
	op = c0
	goto mU
mV:
	if op != 0 {
		iY = e7
		goto aB
	}
	if e7 != 2 {
		iY = e7
		goto aB
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	iX = Pq
	goto mW
mX:
	m.StepsLeft = b - 1
	Fn4267(m, iX)
	a = m.M
	b = m.StepsLeft
	Ps = m.G1
	if Ps == 1 {
		iZ = iX
		i0 = op
		i1 = iV
		i2 = iW
		i3 = 3
		goto B
	}
	goto mY
mZ:
	base.Wasm_trap_unreachable()
	for {
	}
m0:
	m.G0 = bn + 16
	if iY == 2 {
		goto m5
	}
	vu = iY
m6:
	vv = vu
	goto aC
m5:
	vu = 1
	goto m6
gl:
	m.StepsLeft = b - 1
	PG = Fn6057(m, c, e4, i4)
	a = m.M
	b = m.StepsLeft
	PH = m.G1
	if PH == 1 {
		e = e4
		f = x
		g = i4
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
	vw = PG
	goto gm
gp:
	i5 = vx
	goto gq
gr:
	if i5 != 0 {
		ow = i5
		c5 = e8
		goto gD
	}
	PK = *(*int32)(unsafe.Add(a, _consts[11]))
	e9 = PK
	goto gs
gt:
	vy = PL
	goto gu
gv:
	PM = m.G1
	if base.B2i32(PM == 0)|base.B2i32(d == 32) != 0 {
		goto m7
	}
	oq = e9
m8:
	PP = m.G1
	if PP == 0 {
		goto m9
	}
na:
	or = oq
	goto gw
m7:
	m.StepsLeft = b - 1
	PN = Fn10017(m, 25231115, 12)
	a = m.M
	b = m.StepsLeft
	PO = m.G1
	if PO == 1 {
		e = e9
		f = x
		g = e8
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
	oq = PN
	goto m8
m9:
	*(*int32)(unsafe.Add(a, _consts[11])) = oq
	goto na
gx:
	m.StepsLeft = b - 1
	PR = Fn10025(m, or)
	a = m.M
	b = m.StepsLeft
	fa = PR
	goto gy
gz:
	fb = 0
	PT = m.G1
	if PT == 2 {
		goto nb
	}
	c2 = v
	os = fb
	vz = fb
	ot = fb
	ou = fb
nc:
	P3 = m.G1
	if P3 == 2 {
		goto nd
	}
	c3 = fb
ne:
	Qa = m.G1
	if Qa == 0 {
		goto nf
	}
	fd = vz
ng:
	Qc = m.G1
	vB = 0
	if base.B2i32(Qc == vB)|base.B2i32(c3 == vB) != 0 {
		goto nh
	}
	c4 = ot
ni:
	Qf = m.G1
	if Qf == 0 {
		goto nj
	}
	fe = os
nk:
	Qh = m.G1
	if fe != 0 {
		goto nl
	}
	vD = 1
nm:
	if vD != 0 {
		goto nn
	}
	ff = fe
no:
	Qm = m.G1
	if Qm != 0 {
		goto np
	}
	vF = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	fg = vF
	vG = base.B2i32(vF+1073741824 < 0)
nq:
	Qn = m.G1
	if vG|Qn == 0 {
		goto nr
	}
	Qo = m.G1
	if base.B2i32(Qo == 0)|base.B2i32(c3 == 2) != 0 {
		goto ns
	}
	vI = fg
nt:
	i6 = vI
nu:
	Qr = m.G1
	if Qr == 0 {
		goto nv
	}
nw:
	Qs = m.G1
	if base.B2i32(Qs == 0)|base.B2i32(c3 == 3) != 0 {
		goto nx
	}
	i7 = i6
ny:
	Qv = m.G1
	if base.B2i32(Qv == 0)|base.B2i32(c3 == 4) != 0 {
		goto nz
	}
	vK = i7
nA:
	Qy = m.G1
	if Qy == 0 {
		goto nB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	QI = m.G1
	if QI == 1 {
		e = fa
		f = x
		g = e8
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
	i8 = vL
	goto gA
nb:
	PU = m.G2
	PV = m.G2
	PW = *(*int32)(unsafe.Add(a, uint32(PV)))
	*(*int32)(unsafe.Add(a, uint32(PU))) = PW - 20
	PX = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(PX)))
	PY = *(*int32)(unsafe.Add(a, uint32(fc)))
	PZ = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	P0 = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	P1 = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	P2 = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	c2 = PY
	os = P2
	vz = PZ
	ot = P0
	ou = P1
	goto nc
k:
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	*(*int32)(unsafe.Add(a, uint32(QA))) = fk
	QB = m.G2
	QC = m.G2
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(QB))) = QD + 4
	QE = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fh
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = ou
	QF = m.G2
	QG = m.G2
	QH = *(*int32)(unsafe.Add(a, uint32(QG)))
	*(*int32)(unsafe.Add(a, uint32(QF))) = QH + 20
	vL = 0
	goto aD
nd:
	P4 = m.G2
	P5 = m.G2
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)))
	*(*int32)(unsafe.Add(a, uint32(P4))) = P6 - 4
	P7 = m.G2
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)))
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)))
	c3 = P9
	goto ne
nf:
	Qb = m.G0
	vA = Qb - 16
	m.G0 = vA
	fd = vA
	goto ng
nh:
	vC = 0
	m.StepsLeft = b - 1
	Qd = Fn4268(m, c2, 10, vC)
	a = m.M
	b = m.StepsLeft
	Qe = m.G1
	if Qe == 1 {
		fh = c2
		fi = os
		fj = ot
		fk = vC
		goto k
	}
	c4 = Qd
	goto ni
nj:
	Qg = *(*int32)(unsafe.Add(a, _consts[12]))
	fe = Qg
	goto nk
nl:
	vD = Qh
	goto nm
nn:
	Qi = m.G1
	if base.B2i32(Qi == 0)|base.B2i32(c3 == 1) != 0 {
		goto nC
	}
	ov = fe
nD:
	Ql = m.G1
	if Ql == 0 {
		goto nE
	}
nF:
	ff = ov
	goto no
nC:
	m.StepsLeft = b - 1
	Qj = Fn10017(m, 25349708, 2)
	a = m.M
	b = m.StepsLeft
	vE = 1
	Qk = m.G1
	if Qk == vE {
		fh = c2
		fi = fe
		fj = c4
		fk = vE
		goto k
	}
	ov = Qj
	goto nD
nE:
	*(*int32)(unsafe.Add(a, _consts[12])) = ov
	goto nF
np:
	fg = c2
	vG = ou
	goto nq
nr:
	vH = 1
	i6 = fg<<(uint(vH)%32) | vH
	goto nu
ns:
	m.StepsLeft = b - 1
	Qp = Fn4247(m, fg)
	a = m.M
	b = m.StepsLeft
	Qq = m.G1
	if Qq == 1 {
		fh = fg
		fi = ff
		fj = c4
		fk = 2
		goto k
	}
	vI = Qp
	goto nt
nv:
	*(*int32)(unsafe.Add(a, uint32(fd))) = i6
	goto nw
nx:
	vJ = 1
	m.StepsLeft = b - 1
	Qt = Fn10905(m, 21, ff, vJ, fd)
	a = m.M
	b = m.StepsLeft
	Qu = m.G1
	if Qu == vJ {
		fh = i6
		fi = ff
		fj = c4
		fk = 3
		goto k
	}
	i7 = Qt
	goto ny
nz:
	m.StepsLeft = b - 1
	Qw = Fn8729(m, c4, i7)
	a = m.M
	b = m.StepsLeft
	Qx = m.G1
	if Qx == 1 {
		fh = i7
		fi = ff
		fj = c4
		fk = 4
		goto k
	}
	vK = Qw
	goto nA
nB:
	m.G0 = fd + 16
	vL = vK
	goto aD
gB:
	m.StepsLeft = b - 1
	QK = Fn6057(m, c, fa, i8)
	a = m.M
	b = m.StepsLeft
	QL = m.G1
	if QL == 1 {
		e = fa
		f = x
		g = i8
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
	vM = QK
	goto gC
gE:
	if x == 2 {
		bS = ow
		bT = x
		bU = c5
		bV = w
		bW = t
		bX = B
		bY = u
		bZ = y
		b0 = v
		goto b
	}
	QN = *(*int32)(unsafe.Add(a, _consts[13]))
	fm = QN
	goto gF
gG:
	vN = QO
	goto gH
gI:
	QP = m.G1
	if base.B2i32(QP == 0)|base.B2i32(d == 35) != 0 {
		goto nG
	}
	ox = fm
nH:
	QS = m.G1
	if QS == 0 {
		goto nI
	}
nJ:
	oy = ox
	goto gJ
nG:
	m.StepsLeft = b - 1
	QQ = Fn10017(m, 25266317, 4)
	a = m.M
	b = m.StepsLeft
	QR = m.G1
	if QR == 1 {
		e = fm
		f = x
		g = c5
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
	ox = QQ
	goto nH
nI:
	*(*int32)(unsafe.Add(a, _consts[13])) = ox
	goto nJ
gK:
	m.StepsLeft = b - 1
	QU = Fn10025(m, oy)
	a = m.M
	b = m.StepsLeft
	i9 = QU
	goto gL
gM:
	m.StepsLeft = b - 1
	QW = Fn6057(m, c, i9, x)
	a = m.M
	b = m.StepsLeft
	QX = m.G1
	if QX == 1 {
		e = i9
		f = x
		g = c5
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
	vO = QW
	goto gN
gO:
	QZ = *(*int32)(unsafe.Add(a, _consts[14]))
	fn = QZ
	goto gP
gQ:
	vP = Q0
	goto gR
gS:
	Q1 = m.G1
	if base.B2i32(Q1 == 0)|base.B2i32(d == 37) != 0 {
		goto nK
	}
	oz = fn
nL:
	Q4 = m.G1
	if Q4 == 0 {
		goto nM
	}
nN:
	oA = oz
	goto gT
nK:
	m.StepsLeft = b - 1
	Q2 = Fn10017(m, 25184640, 6)
	a = m.M
	b = m.StepsLeft
	Q3 = m.G1
	if Q3 == 1 {
		e = fn
		f = x
		g = c5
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
	oz = Q2
	goto nL
nM:
	*(*int32)(unsafe.Add(a, _consts[14])) = oz
	goto nN
gU:
	m.StepsLeft = b - 1
	Q6 = Fn10025(m, oA)
	a = m.M
	b = m.StepsLeft
	c6 = Q6
	ja = F + 44
	bo = F + 40
	goto gV
gW:
	m.StepsLeft = b - 1
	Q8 = Fn563(m, x, ja, bo)
	a = m.M
	b = m.StepsLeft
	Q9 = m.G1
	if Q9 == 1 {
		e = c6
		f = x
		g = ja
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
	c7 = Q8
	goto gX
gY:
	Rb = *(*int32)(unsafe.Add(a, uint32(F)+44))
	c8 = base.B2i32(Rb == 0)
	goto gZ
g0:
	vQ = Rc
	goto g1
g2:
	Rd = m.G1
	if base.B2i32(Rd == 0)|base.B2i32(d == 39) != 0 {
		goto nO
	}
nP:
	goto g3
nO:
	fo = 0
	Re = m.G1
	if Re == 2 {
		goto nQ
	}
	bp = 1
	fp = 25233955
	jb = fo
	vR = fo
	vS = fo
	oB = fo
nR:
	Rp = m.G1
	if Rp == 2 {
		goto nS
	}
	fq = fo
nT:
	Rw = m.G1
	if Rw == 0 {
		goto nU
	}
	oC = vR
	da = vS
nV:
	RA = m.G1
	if RA == 0 {
		goto nW
	}
	jc = oC
nX:
	RC = m.G1
	vU = 0
	if base.B2i32(RC == vU)|base.B2i32(fq == vU) != 0 {
		goto nY
	}
	fr = jc
nZ:
	RF = m.G1
	if RF == 0 {
		goto n0
	}
	fs = oB
n1:
	RH = m.G1
	if base.B2i32(RH == 0)|base.B2i32(fq == 1) != 0 {
		goto n2
	}
	jd = fp
n3:
	RK = m.G1
	if base.B2i32(RK == 0)|base.B2i32(fq == 2) != 0 {
		goto n4
	}
	oD = bp
n5:
	RN = m.G1
	if base.B2i32(RN == 0)|base.B2i32(fq == 3) != 0 {
		goto n6
	}
Q:
	RP = m.G1
	if RP == 0 {
		goto n7
	}
aE:
	RZ = m.G1
	if RZ == 1 {
		e = c6
		f = c7
		g = c8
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
	goto nP
nQ:
	Rf = m.G2
	Rg = m.G2
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)))
	*(*int32)(unsafe.Add(a, uint32(Rf))) = Rh - 24
	Ri = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(Ri)))
	Rj = *(*int32)(unsafe.Add(a, uint32(c9)))
	Rk = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	Rl = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	Rm = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	Rn = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	Ro = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bp = Rj
	fp = Ro
	jb = Rk
	vR = Rl
	vS = Rm
	oB = Rn
	goto nR
C:
	RQ = m.G2
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)))
	*(*int32)(unsafe.Add(a, uint32(RR))) = ji
	RS = m.G2
	RT = m.G2
	RU = *(*int32)(unsafe.Add(a, uint32(RT)))
	*(*int32)(unsafe.Add(a, uint32(RS))) = RU + 4
	RV = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(RV)))
	*(*int32)(unsafe.Add(a, uint32(db))) = je
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = jb
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = jg
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = jh
	RW = m.G2
	RX = m.G2
	RY = *(*int32)(unsafe.Add(a, uint32(RX)))
	*(*int32)(unsafe.Add(a, uint32(RW))) = RY + 24
	goto aE
nS:
	Rq = m.G2
	Rr = m.G2
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)))
	*(*int32)(unsafe.Add(a, uint32(Rq))) = Rs - 4
	Rt = m.G2
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)))
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)))
	fq = Rv
	goto nT
nU:
	Rx = m.G0
	vT = Rx - 16
	m.G0 = vT
	m.StepsLeft = b - 1
	Ry = Fn11047(m)
	a = m.M
	b = m.StepsLeft
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)))
	oC = base.B2i32(Rz == 2)
	da = vT
	goto nV
nW:
	if oC != 0 {
		goto Q
	}
	RB = *(*int32)(unsafe.Add(a, _consts[15]))
	if int32(uint32(RB)>>(uint(bp)%32))&1 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = jb
	jc = da + 12
	goto nX
nY:
	m.StepsLeft = b - 1
	RD = Fn11169(m, jc)
	a = m.M
	b = m.StepsLeft
	RE = m.G1
	if RE == 1 {
		je = bp
		jf = fp
		jg = jc
		jh = oB
		ji = 0
		goto C
	}
	fr = RD
	goto nZ
n0:
	RG = *(*int32)(unsafe.Add(a, uint32(da)+12))
	fs = RG
	goto n1
n2:
	m.StepsLeft = b - 1
	RI = Fn5097(m, 0, fr, fs, fp, jb)
	a = m.M
	b = m.StepsLeft
	vV = 1
	RJ = m.G1
	if RJ == vV {
		je = bp
		jf = fp
		jg = fr
		jh = fs
		ji = vV
		goto C
	}
	jd = RI
	goto n3
n4:
	m.StepsLeft = b - 1
	RL = Fn5103(m, bp)
	a = m.M
	b = m.StepsLeft
	RM = m.G1
	if RM == 1 {
		je = bp
		jf = jd
		jg = fr
		jh = fs
		ji = 2
		goto C
	}
	oD = RL
	goto n5
n6:
	m.StepsLeft = b - 1
	Fn5102(m, jd, oD)
	a = m.M
	b = m.StepsLeft
	RO = m.G1
	if RO == 1 {
		je = oD
		jf = jd
		jg = fr
		jh = fs
		ji = 3
		goto C
	}
	goto Q
n7:
	m.G0 = da + 16
	goto aE
g4:
	m.StepsLeft = b - 1
	R1 = Fn6057(m, c, c6, c7)
	a = m.M
	b = m.StepsLeft
	R2 = m.G1
	if R2 == 1 {
		e = c6
		f = c7
		g = c8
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
	oE = R1
	goto g5
bP:
	R5 = *(*int32)(unsafe.Add(a, _consts[16]))
	dc = base.B2i32(R5 != 2)
	goto bQ
bR:
	vX = R6
	goto bS
bT:
	vY = 0
	R8 = m.G1
	if R8 == 2 {
		goto n8
	}
	jl = 25613840
	oF = 65
	oG = 1
	vZ = vY
n9:
	Sh = m.G1
	if Sh == 2 {
		goto oa
	}
	v0 = vY
ob:
	So = m.G1
	if So == 0 {
		goto oc
	}
	oH = vZ
od:
	Sq = m.G1
	v1 = 0
	if base.B2i32(Sq == v1)|base.B2i32(v0 == v1) != 0 {
		goto oe
	}
	v2 = jl
of:
	St = m.G1
	if St == 0 {
		goto og
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	SD = m.G1
	if SD == 1 {
		e = ap
		f = dc
		g = jj
		h = ft
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 41
		goto a
	}
	aV = v3
	goto bU
n8:
	R9 = m.G2
	Sa = m.G2
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)))
	*(*int32)(unsafe.Add(a, uint32(R9))) = Sb - 16
	Sc = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(Sc)))
	Sd = *(*int32)(unsafe.Add(a, uint32(jk)))
	Se = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	Sf = *(*int32)(unsafe.Add(a, uint32(jk)+8))
	Sg = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	jl = Sd
	oF = Se
	oG = Sf
	vZ = Sg
	goto n9
oh:
	Su = m.G2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	*(*int32)(unsafe.Add(a, uint32(Sv))) = 0
	Sw = m.G2
	Sx = m.G2
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)))
	*(*int32)(unsafe.Add(a, uint32(Sw))) = Sy + 4
	Sz = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(Sz)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jl
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = oF
	*(*int32)(unsafe.Add(a, uint32(jm)+8)) = oG
	*(*int32)(unsafe.Add(a, uint32(jm)+12)) = oH
	SA = m.G2
	SB = m.G2
	SC = *(*int32)(unsafe.Add(a, uint32(SB)))
	*(*int32)(unsafe.Add(a, uint32(SA))) = SC + 16
	v3 = 0
	goto aF
oa:
	Si = m.G2
	Sj = m.G2
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj)))
	*(*int32)(unsafe.Add(a, uint32(Si))) = Sk - 4
	Sl = m.G2
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)))
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)))
	v0 = Sn
	goto ob
oc:
	m.StepsLeft = b - 1
	Sp = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	oH = Sp
	goto od
oe:
	m.StepsLeft = b - 1
	Sr = Fn8834(m, jl, oF, oH, oG)
	a = m.M
	b = m.StepsLeft
	Ss = m.G1
	if Ss == 1 {
		goto oh
	}
	v2 = Sr
	goto of
og:
	v3 = v2
	goto aF
bV:
	m.StepsLeft = b - 1
	SF = Fn7669(m, aV)
	a = m.M
	b = m.StepsLeft
	SG = m.G1
	if SG == 1 {
		e = ap
		f = dc
		g = aV
		h = ft
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 42
		goto a
	}
	v4 = SF
	goto bW
bX:
	SI = 28477132
	jn = *(*int32)(unsafe.Add(a, _consts[16]))
	if jn == 2 {
		goto oi
	}
	jo = jn
oj:
	*(*int32)(unsafe.Add(a, _consts[16])) = jo
	v5 = base.B2i32(jn != 2)
	if jn != 2 {
		oK = v5
		oL = aV
		jp = jo
		goto V
	}
	oI = v5
	oJ = jo
	goto bY
oi:
	jo = aV
	goto oj
bZ:
	SK = m.G1
	if SK == 2 {
		goto ok
	}
	fu = aV
ol:
	SR = m.G1
	if SR == 2 {
		goto om
	}
	v6 = 0
on:
	SY = m.G1
	if SY == 0 {
		goto oo
	}
op:
	SZ = m.G1
	v7 = 0
	if base.B2i32(SZ == v7)|base.B2i32(v6 == v7) != 0 {
		goto oq
	}
D:
	Tb = m.G1
	if Tb == 1 {
		e = ap
		f = oI
		g = aV
		h = oJ
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 43
		goto a
	}
	goto b0
ok:
	SL = m.G2
	SM = m.G2
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	*(*int32)(unsafe.Add(a, uint32(SL))) = SN - 4
	SO = m.G2
	SP = *(*int32)(unsafe.Add(a, uint32(SO)))
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)))
	fu = SQ
	goto ol
or:
	S1 = m.G2
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)))
	*(*int32)(unsafe.Add(a, uint32(S2))) = 0
	S3 = m.G2
	S4 = m.G2
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)))
	v8 = 4
	*(*int32)(unsafe.Add(a, uint32(S3))) = S5 + v8
	S6 = m.G2
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)))
	*(*int32)(unsafe.Add(a, uint32(S7))) = fu
	S8 = m.G2
	S9 = m.G2
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)))
	*(*int32)(unsafe.Add(a, uint32(S8))) = Ta + v8
	goto D
om:
	SS = m.G2
	ST = m.G2
	SU = *(*int32)(unsafe.Add(a, uint32(ST)))
	*(*int32)(unsafe.Add(a, uint32(SS))) = SU - 4
	SV = m.G2
	SW = *(*int32)(unsafe.Add(a, uint32(SV)))
	SX = *(*int32)(unsafe.Add(a, uint32(SW)))
	v6 = SX
	goto on
oo:
	if fu == 0 {
		goto D
	}
	if fu&3 != 0 {
		goto D
	}
	goto op
oq:
	m.StepsLeft = b - 1
	Fn11142(m, fu)
	a = m.M
	b = m.StepsLeft
	S0 = m.G1
	if S0 == 1 {
		goto or
	}
	goto D
b1:
	Td = *(*int32)(unsafe.Add(a, _consts[16]))
	Te = *(*int32)(unsafe.Add(a, _consts[3]))
	fv = Te
	fw = Td
	goto b2
b3:
	v9 = Tf
	goto b4
b5:
	Tg = m.G1
	if base.B2i32(Tg == 0)|base.B2i32(d == 44) != 0 {
		goto os
	}
	oM = fv
ot:
	Tj = m.G1
	if Tj == 0 {
		goto ou
	}
ov:
	jq = oM
	goto b6
os:
	m.StepsLeft = b - 1
	Th = Fn10017(m, 25248248, 5)
	a = m.M
	b = m.StepsLeft
	Ti = m.G1
	if Ti == 1 {
		e = ap
		f = fv
		g = fw
		h = jp
		i = aG
		j = c
		k = q
		l = au
		n = r
		o = s
		p = 44
		goto a
	}
	oM = Th
	goto ot
ou:
	*(*int32)(unsafe.Add(a, _consts[3])) = oM
	goto ov
b7:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ap
	av = F + 16
	goto b8
b9:
	wa = 1
	m.StepsLeft = b - 1
	Tm = Fn10905(m, fw, jq, wa, av)
	a = m.M
	b = m.StepsLeft
	Tn = m.G1
	if Tn == wa {
		e = ap
		f = jq
		g = fw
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
	aj = Tm
	goto ca
cb:
	aW = fw
	goto cc
cd:
	wb = To
	goto ce
cf:
	Tq = m.G1
	if base.B2i32(Tq == 0)|base.B2i32(d == 46) != 0 {
		goto ow
	}
	aI = aG
ox:
	T8 = m.G1
	if base.B2i32(T8 == 0)|base.B2i32(d == 47) != 0 {
		goto oy
	}
	A = au
oz:
	UQ = m.G1
	if base.B2i32(UQ == 0)|base.B2i32(d == 48) != 0 {
		goto oA
	}
	ag = ap
oB:
	Vy = m.G1
	if base.B2i32(Vy == 0)|base.B2i32(d == 49) != 0 {
		goto oC
	}
	K = aW
oD:
	Wg = m.G1
	if base.B2i32(Wg == 0)|base.B2i32(d == 50) != 0 {
		goto oE
	}
	C = aj
oF:
	WY = m.G1
	if WY == 0 {
		goto oG
	}
	fx = av
oH:
	W0 = m.G1
	if fx != 0 {
		goto oI
	}
	xK = 1
oJ:
	if xK != 0 {
		goto oK
	}
	pC = fx
oL:
	W5 = m.G1
	if W5 == 0 {
		goto oM
	}
	fy = pC
oN:
	W7 = m.G1
	if base.B2i32(W7 == 0)|base.B2i32(d == 52) != 0 {
		goto oO
	}
	dF = aI
oP:
	XX = m.G1
	if base.B2i32(XX == 0)|base.B2i32(d == 53) != 0 {
		goto oQ
	}
	xU = fy
oR:
	X0 = m.G1
	if X0 == 0 {
		goto oS
	}
	fC = xU
oT:
	X2 = m.G1
	if fC != 0 {
		goto oU
	}
	xV = 1
oV:
	if xV != 0 {
		goto oW
	}
	pH = fC
oX:
	X7 = m.G1
	if X7 == 0 {
		goto oY
	}
	fD = pH
oZ:
	X9 = m.G1
	if base.B2i32(X9 == 0)|base.B2i32(d == 55) != 0 {
		goto o0
	}
	H = dF
o1:
	YZ = m.G1
	if base.B2i32(YZ == 0)|base.B2i32(d == 56) != 0 {
		goto o2
	}
	x5 = fD
o3:
	Y2 = m.G1
	if Y2 != 0 {
		goto o4
	}
	km = base.B2i32(ag == 2)
o5:
	Y3 = m.G1
	if Y3 == 0 {
		goto o6
	}
	fH = km
o7:
	Y5 = m.G1
	if fH != 0 {
		goto o8
	}
	x6 = 1
o9:
	if x6 != 0 {
		goto pa
	}
	pM = fH
pb:
	Za = m.G1
	if Za == 0 {
		goto pc
	}
	fI = pM
pd:
	Zc = m.G1
	if base.B2i32(Zc == 0)|base.B2i32(d == 58) != 0 {
		goto pe
	}
	kD = ag
pf:
	Z2 = m.G1
	if base.B2i32(Z2 == 0)|base.B2i32(d == 59) != 0 {
		goto pg
	}
	yg = kD
ph:
	yh = yg
	aN = fI
pi:
	Z5 = m.G1
	if Z5 != 0 {
		goto pj
	}
	kE = base.B2i32(K == 2)
pk:
	Z6 = m.G1
	if Z6 == 0 {
		goto pl
	}
	fM = kE
pm:
	Z8 = m.G1
	if fM != 0 {
		goto pn
	}
	yi = 1
po:
	if yi != 0 {
		goto pp
	}
	pR = fM
pq:
	aad = m.G1
	if aad == 0 {
		goto pr
	}
	fN = pR
ps:
	aaf = m.G1
	if base.B2i32(aaf == 0)|base.B2i32(d == 61) != 0 {
		goto pt
	}
	kH = K
pu:
	aa6 = m.G1
	if base.B2i32(aa6 == 0)|base.B2i32(d == 62) != 0 {
		goto pv
	}
	yw = fN
pw:
	pW = yw
	dP = kH
px:
	aa9 = m.G1
	if aa9 == 0 {
		goto py
	}
	fZ = pW
pz:
	abb = m.G1
	if fZ != 0 {
		goto pA
	}
	yx = 1
pB:
	if yx != 0 {
		goto pC
	}
	pY = fZ
pD:
	abg = m.G1
	if abg == 0 {
		goto pE
	}
	kI = pY
pF:
	abi = m.G1
	if base.B2i32(abi == 0)|base.B2i32(d == 64) != 0 {
		goto pG
	}
	yy = kI
pH:
	abl = m.G1
	if abl == 0 {
		goto pI
	}
	f0 = yy
pJ:
	abn = m.G1
	if f0 != 0 {
		goto pK
	}
	yz = 1
pL:
	if yz != 0 {
		goto pM
	}
	p0 = f0
pN:
	abs = m.G1
	if abs == 0 {
		goto pO
	}
	dQ = p0
	kJ = dP
	bD = aN
pP:
	abu = m.G1
	if base.B2i32(abu == 0)|base.B2i32(d == 66) != 0 {
		goto pQ
	}
	dR = C
pR:
	abx = m.G1
	if abx == 0 {
		goto pS
	}
	dS = kJ
pT:
	abz = m.G1
	if dS != 0 {
		goto pU
	}
	yA = 1
pV:
	if yA != 0 {
		goto pW
	}
pX:
	acn = m.G1
	if base.B2i32(acn == 0)|base.B2i32(d == 68) != 0 {
		goto pY
	}
	p4 = dQ
pZ:
	acq = m.G1
	if acq == 0 {
		bS = p4
		bT = dR
		bU = dS
		bV = bD
		bW = H
		bX = q
		bY = A
		bZ = r
		b0 = s
		goto b
	}
	aX = p4
	yG = dR
	kS = dS
	f6 = bD
	aq = H
	z = A
	goto cg
ow:
	oN = 0
	Tr = m.G1
	if Tr == 2 {
		goto p0
	}
	aH = 1
	W = aj
	wc = oN
	wd = oN
p1:
	TA = m.G1
	if TA == 2 {
		goto p2
	}
	oO = oN
p3:
	TH = m.G1
	if TH == 0 {
		goto p4
	}
	dd = wc
	bq = wd
p5:
	TI = m.G1
	if TI == 0 {
		goto p6
	}
	js = aH
	jt = W
	oV = dd
	ju = bq
p7:
	TP = m.G1
	wi = 0
	if base.B2i32(TP == wi)|base.B2i32(oO == wi) != 0 {
		goto p8
	}
	wj = oV
p9:
	df = js
	dg = jt
	br = wj
	dh = ju
l:
	TS = m.G1
	if TS == 0 {
		goto qa
	}
	wk = df
	wl = dg
	wm = br
	wn = dh
qb:
	TT = m.G1
	if TT == 0 {
		goto qc
	}
	oW = wk
qd:
	TV = m.G1
	if base.B2i32(TV == 0)|base.B2i32(oO == 1) != 0 {
		goto qe
	}
qf:
	TX = m.G1
	if TX == 0 {
		goto qg
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	T7 = m.G1
	if T7 == 1 {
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
	aI = wu
	goto ox
p0:
	Ts = m.G2
	Tt = m.G2
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)))
	*(*int32)(unsafe.Add(a, uint32(Ts))) = Tu - 16
	Tv = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(Tv)))
	Tw = *(*int32)(unsafe.Add(a, uint32(jr)))
	Tx = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	Ty = *(*int32)(unsafe.Add(a, uint32(jr)+12))
	Tz = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	aH = Tw
	W = Tz
	wc = Tx
	wd = Ty
	goto p1
aH:
	TY = m.G2
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)))
	*(*int32)(unsafe.Add(a, uint32(TZ))) = wt
	T0 = m.G2
	T1 = m.G2
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)))
	*(*int32)(unsafe.Add(a, uint32(T0))) = T2 + 4
	T3 = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(T3)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = wp
	*(*int32)(unsafe.Add(a, uint32(jv)+4)) = wq
	*(*int32)(unsafe.Add(a, uint32(jv)+8)) = wr
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = ws
	T4 = m.G2
	T5 = m.G2
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)))
	*(*int32)(unsafe.Add(a, uint32(T4))) = T6 + 16
	wu = 0
	goto aG
p2:
	TB = m.G2
	TC = m.G2
	TD = *(*int32)(unsafe.Add(a, uint32(TC)))
	*(*int32)(unsafe.Add(a, uint32(TB))) = TD - 4
	TE = m.G2
	TF = *(*int32)(unsafe.Add(a, uint32(TE)))
	TG = *(*int32)(unsafe.Add(a, uint32(TF)))
	oO = TG
	goto p3
p4:
	we = 2
	dd = we
	bq = base.B2i32(W == we)
	goto p5
p6:
	if bq != 0 {
		df = aH
		dg = W
		br = dd
		dh = bq
		goto l
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if TJ == 0 {
		wk = aH
		wl = W
		wm = dd
		wn = bq
		goto qb
	}
	oP = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if oP <= aH {
		df = aH
		dg = W
		br = dd
		dh = bq
		goto l
	}
	if aH < 0 {
		goto qh
	}
	de = aH
qi:
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if TK&32 == 0 {
		goto qj
	}
	wh = 2
	TL = *(*int32)(unsafe.Add(a, uint32(W+44)))
	oS = *(*int32)(unsafe.Add(a, uint32(TL+de<<(uint(wh)%32))))
	if oS == -1 {
		df = de
		dg = W
		br = wh
		dh = oS
		goto l
	}
	TM = *(*int32)(unsafe.Add(a, uint32(W+48)))
	oT = oS
	oU = TM
qk:
	TN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	TO = *(*int32)(unsafe.Add(a, uint32(oU+de<<2)))
	js = TO - oT
	jt = TN
	oV = oU
	ju = oT
	goto p7
qh:
	oQ = aH + oP
	if oQ <= 0 {
		df = oQ
		dg = W
		br = dd
		dh = bq
		goto l
	}
	de = oQ
	goto qi
qj:
	wf = 2
	wg = W + 36
	oR = *(*int32)(unsafe.Add(a, uint32(wg+de<<(uint(wf)%32))))
	if oR == -1 {
		df = de
		dg = W
		br = wf
		dh = oR
		goto l
	}
	oT = oR
	oU = wg + oP<<2
	goto qk
p8:
	m.StepsLeft = b - 1
	TQ = Fn9661(m, jt, ju, js)
	a = m.M
	b = m.StepsLeft
	TR = m.G1
	if TR == 1 {
		wp = js
		wq = jt
		wr = oV
		ws = ju
		wt = 0
		goto aH
	}
	wj = TQ
	goto p9
qa:
	wu = br
	goto aG
qc:
	TU = *(*int32)(unsafe.Add(a, _consts[4]))
	oW = TU
	goto qd
qe:
	m.StepsLeft = b - 1
	Fn5089(m, oW, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	wo = 1
	TW = m.G1
	if TW == wo {
		wp = oW
		wq = wl
		wr = wm
		ws = wn
		wt = wo
		goto aH
	}
	goto qf
qg:
	base.Wasm_trap_unreachable()
	for {
	}
oy:
	wv = 2
	oX = 0
	T9 = m.G1
	if T9 == wv {
		goto ql
	}
	aJ = wv
	X = aj
	ww = oX
	wx = oX
qm:
	Ui = m.G1
	if Ui == 2 {
		goto qn
	}
	oY = oX
qo:
	Up = m.G1
	if Up == 0 {
		goto qp
	}
	di = ww
	bs = wx
qq:
	Uq = m.G1
	if Uq == 0 {
		goto qr
	}
	jx = aJ
	jy = X
	o5 = di
	jz = bs
qs:
	Ux = m.G1
	wC = 0
	if base.B2i32(Ux == wC)|base.B2i32(oY == wC) != 0 {
		goto qt
	}
	wD = o5
qu:
	dk = jx
	dl = jy
	bt = wD
	dm = jz
m:
	UA = m.G1
	if UA == 0 {
		goto qv
	}
	wE = dk
	wF = dl
	wG = bt
	wH = dm
qw:
	UB = m.G1
	if UB == 0 {
		goto qx
	}
	o6 = wE
qy:
	UD = m.G1
	if base.B2i32(UD == 0)|base.B2i32(oY == 1) != 0 {
		goto qz
	}
qA:
	UF = m.G1
	if UF == 0 {
		goto qB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	UP = m.G1
	if UP == 1 {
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
	A = wO
	goto oz
ql:
	Ua = m.G2
	Ub = m.G2
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)))
	*(*int32)(unsafe.Add(a, uint32(Ua))) = Uc - 16
	Ud = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(Ud)))
	Ue = *(*int32)(unsafe.Add(a, uint32(jw)))
	Uf = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	Ug = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	Uh = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	aJ = Ue
	X = Uh
	ww = Uf
	wx = Ug
	goto qm
aJ:
	UG = m.G2
	UH = *(*int32)(unsafe.Add(a, uint32(UG)))
	*(*int32)(unsafe.Add(a, uint32(UH))) = wN
	UI = m.G2
	UJ = m.G2
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)))
	*(*int32)(unsafe.Add(a, uint32(UI))) = UK + 4
	UL = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(UL)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = wJ
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = wK
	*(*int32)(unsafe.Add(a, uint32(jA)+8)) = wL
	*(*int32)(unsafe.Add(a, uint32(jA)+12)) = wM
	UM = m.G2
	UN = m.G2
	UO = *(*int32)(unsafe.Add(a, uint32(UN)))
	*(*int32)(unsafe.Add(a, uint32(UM))) = UO + 16
	wO = 0
	goto aI
qn:
	Uj = m.G2
	Uk = m.G2
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)))
	*(*int32)(unsafe.Add(a, uint32(Uj))) = Ul - 4
	Um = m.G2
	Un = *(*int32)(unsafe.Add(a, uint32(Um)))
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)))
	oY = Uo
	goto qo
qp:
	wy = 2
	di = wy
	bs = base.B2i32(X == wy)
	goto qq
qr:
	if bs != 0 {
		dk = aJ
		dl = X
		bt = di
		dm = bs
		goto m
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if Ur == 0 {
		wE = aJ
		wF = X
		wG = di
		wH = bs
		goto qw
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if oZ <= aJ {
		dk = aJ
		dl = X
		bt = di
		dm = bs
		goto m
	}
	if aJ < 0 {
		goto qC
	}
	dj = aJ
qD:
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if Us&32 == 0 {
		goto qE
	}
	wB = 2
	Ut = *(*int32)(unsafe.Add(a, uint32(X+44)))
	o2 = *(*int32)(unsafe.Add(a, uint32(Ut+dj<<(uint(wB)%32))))
	if o2 == -1 {
		dk = dj
		dl = X
		bt = wB
		dm = o2
		goto m
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(X+48)))
	o3 = o2
	o4 = Uu
qF:
	Uv = *(*int32)(unsafe.Add(a, uint32(X+12)))
	Uw = *(*int32)(unsafe.Add(a, uint32(o4+dj<<2)))
	jx = Uw - o3
	jy = Uv
	o5 = o4
	jz = o3
	goto qs
qC:
	o0 = aJ + oZ
	if o0 <= 0 {
		dk = o0
		dl = X
		bt = di
		dm = bs
		goto m
	}
	dj = o0
	goto qD
qE:
	wz = 2
	wA = X + 36
	o1 = *(*int32)(unsafe.Add(a, uint32(wA+dj<<(uint(wz)%32))))
	if o1 == -1 {
		dk = dj
		dl = X
		bt = wz
		dm = o1
		goto m
	}
	o3 = o1
	o4 = wA + oZ<<2
	goto qF
qt:
	m.StepsLeft = b - 1
	Uy = Fn9661(m, jy, jz, jx)
	a = m.M
	b = m.StepsLeft
	Uz = m.G1
	if Uz == 1 {
		wJ = jx
		wK = jy
		wL = o5
		wM = jz
		wN = 0
		goto aJ
	}
	wD = Uy
	goto qu
qv:
	wO = bt
	goto aI
qx:
	UC = *(*int32)(unsafe.Add(a, _consts[4]))
	o6 = UC
	goto qy
qz:
	m.StepsLeft = b - 1
	Fn5089(m, o6, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	wI = 1
	UE = m.G1
	if UE == wI {
		wJ = o6
		wK = wF
		wL = wG
		wM = wH
		wN = wI
		goto aJ
	}
	goto qA
qB:
	base.Wasm_trap_unreachable()
	for {
	}
oA:
	o7 = 0
	UR = m.G1
	if UR == 2 {
		goto qG
	}
	aK = 3
	Y = aj
	wP = o7
	wQ = o7
qH:
	U0 = m.G1
	if U0 == 2 {
		goto qI
	}
	o8 = o7
qJ:
	U7 = m.G1
	if U7 == 0 {
		goto qK
	}
	dn = wP
	bu = wQ
qL:
	U8 = m.G1
	if U8 == 0 {
		goto qM
	}
	jC = aK
	jD = Y
	pf = dn
	jE = bu
qN:
	Vf = m.G1
	wV = 0
	if base.B2i32(Vf == wV)|base.B2i32(o8 == wV) != 0 {
		goto qO
	}
	wW = pf
qP:
	dp = jC
	dq = jD
	bv = wW
	dr = jE
n:
	Vi = m.G1
	if Vi == 0 {
		goto qQ
	}
	wX = dp
	wY = dq
	wZ = bv
	w0 = dr
qR:
	Vj = m.G1
	if Vj == 0 {
		goto qS
	}
	pg = wX
qT:
	Vl = m.G1
	if base.B2i32(Vl == 0)|base.B2i32(o8 == 1) != 0 {
		goto qU
	}
qV:
	Vn = m.G1
	if Vn == 0 {
		goto qW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Vx = m.G1
	if Vx == 1 {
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
	ag = w7
	goto oB
qG:
	US = m.G2
	UT = m.G2
	UU = *(*int32)(unsafe.Add(a, uint32(UT)))
	*(*int32)(unsafe.Add(a, uint32(US))) = UU - 16
	UV = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(UV)))
	UW = *(*int32)(unsafe.Add(a, uint32(jB)))
	UX = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	UY = *(*int32)(unsafe.Add(a, uint32(jB)+12))
	UZ = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	aK = UW
	Y = UZ
	wP = UX
	wQ = UY
	goto qH
aL:
	Vo = m.G2
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)))
	*(*int32)(unsafe.Add(a, uint32(Vp))) = w6
	Vq = m.G2
	Vr = m.G2
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr)))
	*(*int32)(unsafe.Add(a, uint32(Vq))) = Vs + 4
	Vt = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(Vt)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = w2
	*(*int32)(unsafe.Add(a, uint32(jF)+4)) = w3
	*(*int32)(unsafe.Add(a, uint32(jF)+8)) = w4
	*(*int32)(unsafe.Add(a, uint32(jF)+12)) = w5
	Vu = m.G2
	Vv = m.G2
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)))
	*(*int32)(unsafe.Add(a, uint32(Vu))) = Vw + 16
	w7 = 0
	goto aK
qI:
	U1 = m.G2
	U2 = m.G2
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)))
	*(*int32)(unsafe.Add(a, uint32(U1))) = U3 - 4
	U4 = m.G2
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)))
	U6 = *(*int32)(unsafe.Add(a, uint32(U5)))
	o8 = U6
	goto qJ
qK:
	wR = 2
	dn = wR
	bu = base.B2i32(Y == wR)
	goto qL
qM:
	if bu != 0 {
		dp = aK
		dq = Y
		bv = dn
		dr = bu
		goto n
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if U9 == 0 {
		wX = aK
		wY = Y
		wZ = dn
		w0 = bu
		goto qR
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if o9 <= aK {
		dp = aK
		dq = Y
		bv = dn
		dr = bu
		goto n
	}
	if aK < 0 {
		goto qX
	}
	do = aK
qY:
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if Va&32 == 0 {
		goto qZ
	}
	wU = 2
	Vb = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	pc = *(*int32)(unsafe.Add(a, uint32(Vb+do<<(uint(wU)%32))))
	if pc == -1 {
		dp = do
		dq = Y
		bv = wU
		dr = pc
		goto n
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	pd = pc
	pe = Vc
q0:
	Vd = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Ve = *(*int32)(unsafe.Add(a, uint32(pe+do<<2)))
	jC = Ve - pd
	jD = Vd
	pf = pe
	jE = pd
	goto qN
qX:
	pa = aK + o9
	if pa <= 0 {
		dp = pa
		dq = Y
		bv = dn
		dr = bu
		goto n
	}
	do = pa
	goto qY
qZ:
	wS = 2
	wT = Y + 36
	pb = *(*int32)(unsafe.Add(a, uint32(wT+do<<(uint(wS)%32))))
	if pb == -1 {
		dp = do
		dq = Y
		bv = wS
		dr = pb
		goto n
	}
	pd = pb
	pe = wT + o9<<2
	goto q0
qO:
	m.StepsLeft = b - 1
	Vg = Fn9661(m, jD, jE, jC)
	a = m.M
	b = m.StepsLeft
	Vh = m.G1
	if Vh == 1 {
		w2 = jC
		w3 = jD
		w4 = pf
		w5 = jE
		w6 = 0
		goto aL
	}
	wW = Vg
	goto qP
qQ:
	w7 = bv
	goto aK
qS:
	Vk = *(*int32)(unsafe.Add(a, _consts[4]))
	pg = Vk
	goto qT
qU:
	m.StepsLeft = b - 1
	Fn5089(m, pg, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	w1 = 1
	Vm = m.G1
	if Vm == w1 {
		w2 = pg
		w3 = wY
		w4 = wZ
		w5 = w0
		w6 = w1
		goto aL
	}
	goto qV
qW:
	base.Wasm_trap_unreachable()
	for {
	}
oC:
	ph = 0
	Vz = m.G1
	if Vz == 2 {
		goto q1
	}
	aL = 4
	Z = aj
	w8 = ph
	w9 = ph
q2:
	VI = m.G1
	if VI == 2 {
		goto q3
	}
	pi = ph
q4:
	VP = m.G1
	if VP == 0 {
		goto q5
	}
	ds = w8
	bw = w9
q6:
	VQ = m.G1
	if VQ == 0 {
		goto q7
	}
	jH = aL
	jI = Z
	pp = ds
	jJ = bw
q8:
	VX = m.G1
	xe = 0
	if base.B2i32(VX == xe)|base.B2i32(pi == xe) != 0 {
		goto q9
	}
	xf = pp
ra:
	du = jH
	dv = jI
	bx = xf
	dw = jJ
o:
	V0 = m.G1
	if V0 == 0 {
		goto rb
	}
	xg = du
	xh = dv
	xi = bx
	xj = dw
rc:
	V1 = m.G1
	if V1 == 0 {
		goto rd
	}
	pq = xg
re:
	V3 = m.G1
	if base.B2i32(V3 == 0)|base.B2i32(pi == 1) != 0 {
		goto rf
	}
rg:
	V5 = m.G1
	if V5 == 0 {
		goto rh
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Wf = m.G1
	if Wf == 1 {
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
	K = xq
	goto oD
q1:
	VA = m.G2
	VB = m.G2
	VC = *(*int32)(unsafe.Add(a, uint32(VB)))
	*(*int32)(unsafe.Add(a, uint32(VA))) = VC - 16
	VD = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(VD)))
	VE = *(*int32)(unsafe.Add(a, uint32(jG)))
	VF = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	VG = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	VH = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	aL = VE
	Z = VH
	w8 = VF
	w9 = VG
	goto q2
aN:
	V6 = m.G2
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)))
	*(*int32)(unsafe.Add(a, uint32(V7))) = xp
	V8 = m.G2
	V9 = m.G2
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)))
	*(*int32)(unsafe.Add(a, uint32(V8))) = Wa + 4
	Wb = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(Wb)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = xl
	*(*int32)(unsafe.Add(a, uint32(jK)+4)) = xm
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = xn
	*(*int32)(unsafe.Add(a, uint32(jK)+12)) = xo
	Wc = m.G2
	Wd = m.G2
	We = *(*int32)(unsafe.Add(a, uint32(Wd)))
	*(*int32)(unsafe.Add(a, uint32(Wc))) = We + 16
	xq = 0
	goto aM
q3:
	VJ = m.G2
	VK = m.G2
	VL = *(*int32)(unsafe.Add(a, uint32(VK)))
	*(*int32)(unsafe.Add(a, uint32(VJ))) = VL - 4
	VM = m.G2
	VN = *(*int32)(unsafe.Add(a, uint32(VM)))
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	pi = VO
	goto q4
q5:
	xa = 2
	ds = xa
	bw = base.B2i32(Z == xa)
	goto q6
q7:
	if bw != 0 {
		du = aL
		dv = Z
		bx = ds
		dw = bw
		goto o
	}
	VR = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if VR == 0 {
		xg = aL
		xh = Z
		xi = ds
		xj = bw
		goto rc
	}
	pj = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if pj <= aL {
		du = aL
		dv = Z
		bx = ds
		dw = bw
		goto o
	}
	if aL < 0 {
		goto ri
	}
	dt = aL
rj:
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if VS&32 == 0 {
		goto rk
	}
	xd = 2
	VT = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	pm = *(*int32)(unsafe.Add(a, uint32(VT+dt<<(uint(xd)%32))))
	if pm == -1 {
		du = dt
		dv = Z
		bx = xd
		dw = pm
		goto o
	}
	VU = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	pn = pm
	po = VU
rl:
	VV = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	VW = *(*int32)(unsafe.Add(a, uint32(po+dt<<2)))
	jH = VW - pn
	jI = VV
	pp = po
	jJ = pn
	goto q8
ri:
	pk = aL + pj
	if pk <= 0 {
		du = pk
		dv = Z
		bx = ds
		dw = bw
		goto o
	}
	dt = pk
	goto rj
rk:
	xb = 2
	xc = Z + 36
	pl = *(*int32)(unsafe.Add(a, uint32(xc+dt<<(uint(xb)%32))))
	if pl == -1 {
		du = dt
		dv = Z
		bx = xb
		dw = pl
		goto o
	}
	pn = pl
	po = xc + pj<<2
	goto rl
q9:
	m.StepsLeft = b - 1
	VY = Fn9661(m, jI, jJ, jH)
	a = m.M
	b = m.StepsLeft
	VZ = m.G1
	if VZ == 1 {
		xl = jH
		xm = jI
		xn = pp
		xo = jJ
		xp = 0
		goto aN
	}
	xf = VY
	goto ra
rb:
	xq = bx
	goto aM
rd:
	V2 = *(*int32)(unsafe.Add(a, _consts[4]))
	pq = V2
	goto re
rf:
	m.StepsLeft = b - 1
	Fn5089(m, pq, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	xk = 1
	V4 = m.G1
	if V4 == xk {
		xl = pq
		xm = xh
		xn = xi
		xo = xj
		xp = xk
		goto aN
	}
	goto rg
rh:
	base.Wasm_trap_unreachable()
	for {
	}
oE:
	pr = 0
	Wh = m.G1
	if Wh == 2 {
		goto rm
	}
	aM = 5
	aa = aj
	xr = pr
	xs = pr
rn:
	Wq = m.G1
	if Wq == 2 {
		goto ro
	}
	ps = pr
rp:
	Wx = m.G1
	if Wx == 0 {
		goto rq
	}
	dx = xr
	by = xs
rr:
	Wy = m.G1
	if Wy == 0 {
		goto rs
	}
	jM = aM
	jN = aa
	pz = dx
	jO = by
rt:
	WF = m.G1
	xx = 0
	if base.B2i32(WF == xx)|base.B2i32(ps == xx) != 0 {
		goto ru
	}
	xy = pz
rv:
	dz = jM
	dA = jN
	bz = xy
	dB = jO
p:
	WI = m.G1
	if WI == 0 {
		goto rw
	}
	xz = dz
	xA = dA
	xB = bz
	xC = dB
rx:
	WJ = m.G1
	if WJ == 0 {
		goto ry
	}
	pA = xz
rz:
	WL = m.G1
	if base.B2i32(WL == 0)|base.B2i32(ps == 1) != 0 {
		goto rA
	}
rB:
	WN = m.G1
	if WN == 0 {
		goto rC
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	WX = m.G1
	if WX == 1 {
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
	C = xJ
	goto oF
rm:
	Wi = m.G2
	Wj = m.G2
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)))
	*(*int32)(unsafe.Add(a, uint32(Wi))) = Wk - 16
	Wl = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(Wl)))
	Wm = *(*int32)(unsafe.Add(a, uint32(jL)))
	Wn = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	Wo = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	Wp = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	aM = Wm
	aa = Wp
	xr = Wn
	xs = Wo
	goto rn
aP:
	WO = m.G2
	WP = *(*int32)(unsafe.Add(a, uint32(WO)))
	*(*int32)(unsafe.Add(a, uint32(WP))) = xI
	WQ = m.G2
	WR = m.G2
	WS = *(*int32)(unsafe.Add(a, uint32(WR)))
	*(*int32)(unsafe.Add(a, uint32(WQ))) = WS + 4
	WT = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(WT)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = xE
	*(*int32)(unsafe.Add(a, uint32(jP)+4)) = xF
	*(*int32)(unsafe.Add(a, uint32(jP)+8)) = xG
	*(*int32)(unsafe.Add(a, uint32(jP)+12)) = xH
	WU = m.G2
	WV = m.G2
	WW = *(*int32)(unsafe.Add(a, uint32(WV)))
	*(*int32)(unsafe.Add(a, uint32(WU))) = WW + 16
	xJ = 0
	goto aO
ro:
	Wr = m.G2
	Ws = m.G2
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	*(*int32)(unsafe.Add(a, uint32(Wr))) = Wt - 4
	Wu = m.G2
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)))
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	ps = Ww
	goto rp
rq:
	xt = 2
	dx = xt
	by = base.B2i32(aa == xt)
	goto rr
rs:
	if by != 0 {
		dz = aM
		dA = aa
		bz = dx
		dB = by
		goto p
	}
	Wz = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if Wz == 0 {
		xz = aM
		xA = aa
		xB = dx
		xC = by
		goto rx
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if pt <= aM {
		dz = aM
		dA = aa
		bz = dx
		dB = by
		goto p
	}
	if aM < 0 {
		goto rD
	}
	dy = aM
rE:
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if WA&32 == 0 {
		goto rF
	}
	xw = 2
	WB = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	pw = *(*int32)(unsafe.Add(a, uint32(WB+dy<<(uint(xw)%32))))
	if pw == -1 {
		dz = dy
		dA = aa
		bz = xw
		dB = pw
		goto p
	}
	WC = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	px = pw
	py = WC
rG:
	WD = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	WE = *(*int32)(unsafe.Add(a, uint32(py+dy<<2)))
	jM = WE - px
	jN = WD
	pz = py
	jO = px
	goto rt
rD:
	pu = aM + pt
	if pu <= 0 {
		dz = pu
		dA = aa
		bz = dx
		dB = by
		goto p
	}
	dy = pu
	goto rE
rF:
	xu = 2
	xv = aa + 36
	pv = *(*int32)(unsafe.Add(a, uint32(xv+dy<<(uint(xu)%32))))
	if pv == -1 {
		dz = dy
		dA = aa
		bz = xu
		dB = pv
		goto p
	}
	px = pv
	py = xv + pt<<2
	goto rG
ru:
	m.StepsLeft = b - 1
	WG = Fn9661(m, jN, jO, jM)
	a = m.M
	b = m.StepsLeft
	WH = m.G1
	if WH == 1 {
		xE = jM
		xF = jN
		xG = pz
		xH = jO
		xI = 0
		goto aP
	}
	xy = WG
	goto rv
rw:
	xJ = bz
	goto aO
ry:
	WK = *(*int32)(unsafe.Add(a, _consts[4]))
	pA = WK
	goto rz
rA:
	m.StepsLeft = b - 1
	Fn5089(m, pA, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	xD = 1
	WM = m.G1
	if WM == xD {
		xE = pA
		xF = xA
		xG = xB
		xH = xC
		xI = xD
		goto aP
	}
	goto rB
rC:
	base.Wasm_trap_unreachable()
	for {
	}
oG:
	WZ = *(*int32)(unsafe.Add(a, _consts[17]))
	fx = WZ
	goto oH
oI:
	xK = W0
	goto oJ
oK:
	W1 = m.G1
	if base.B2i32(W1 == 0)|base.B2i32(d == 51) != 0 {
		goto rH
	}
	pB = fx
rI:
	W4 = m.G1
	if W4 == 0 {
		goto rJ
	}
rK:
	pC = pB
	goto oL
rH:
	m.StepsLeft = b - 1
	W2 = Fn10017(m, 25209631, 4)
	a = m.M
	b = m.StepsLeft
	W3 = m.G1
	if W3 == 1 {
		e = ag
		f = C
		g = K
		h = fx
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 51
		goto a
	}
	pB = W2
	goto rI
rJ:
	*(*int32)(unsafe.Add(a, _consts[17])) = pB
	goto rK
oM:
	m.StepsLeft = b - 1
	W6 = Fn10025(m, pC)
	a = m.M
	b = m.StepsLeft
	fy = W6
	goto oN
oO:
	fz = 0
	W8 = m.G1
	if W8 == 2 {
		goto rL
	}
	pD = aI
	dD = 10
	jQ = fz
	xL = fz
	jR = fz
	jS = fz
rM:
	Xj = m.G1
	if Xj == 2 {
		goto rN
	}
	fA = fz
rO:
	Xq = m.G1
	if Xq == 0 {
		goto rP
	}
	jU = pD
	bA = xL
rQ:
	Xs = m.G1
	xM = 0
	if base.B2i32(Xs == xM)|base.B2i32(fA == xM) != 0 {
		goto rR
	}
	xN = jU
rS:
	Xv = m.G1
	if Xv == 0 {
		goto rT
	}
	jV = xN
rU:
	Xx = m.G1
	if base.B2i32(Xx == 0)|base.B2i32(fA == 1) != 0 {
		goto rV
	}
rW:
	Xz = m.G1
	if Xz == 0 {
		goto rX
	}
	jW = jV
	jX = jR
	jY = jS
rY:
	XD = m.G1
	if base.B2i32(XD == 0)|base.B2i32(fA == 2) != 0 {
		goto rZ
	}
	fB = jW
r0:
	XG = m.G1
	if XG != 0 {
		goto r1
	}
	pF = base.B2i32(jQ == 0)
r2:
	XH = m.G1
	if XH == 0 {
		goto r3
	}
	jZ = fB
r4:
	XJ = m.G1
	if base.B2i32(XJ == 0)|base.B2i32(fA == 3) != 0 {
		goto r5
	}
r6:
	XL = m.G1
	if XL == 0 {
		goto r7
	}
	j0 = jZ
aQ:
	XM = m.G1
	if XM == 0 {
		goto r8
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	XW = m.G1
	if XW == 1 {
		e = ag
		f = C
		g = K
		h = fy
		i = aI
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 52
		goto a
	}
	dF = xT
	goto oP
rL:
	W9 = m.G2
	Xa = m.G2
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)))
	*(*int32)(unsafe.Add(a, uint32(W9))) = Xb - 24
	Xc = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(Xc)))
	Xd = *(*int32)(unsafe.Add(a, uint32(dC)))
	Xe = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Xf = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	Xg = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	Xh = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	Xi = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	pD = Xd
	dD = Xi
	jQ = Xe
	xL = Xf
	jR = Xg
	jS = Xh
	goto rM
E:
	XN = m.G2
	XO = *(*int32)(unsafe.Add(a, uint32(XN)))
	*(*int32)(unsafe.Add(a, uint32(XO))) = j5
	XP = m.G2
	XQ = m.G2
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)))
	*(*int32)(unsafe.Add(a, uint32(XP))) = XR + 4
	XS = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(XS)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = j1
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = j2
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = jQ
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = j3
	*(*int32)(unsafe.Add(a, uint32(dE)+20)) = j4
	XT = m.G2
	XU = m.G2
	XV = *(*int32)(unsafe.Add(a, uint32(XU)))
	*(*int32)(unsafe.Add(a, uint32(XT))) = XV + 24
	xT = 0
	goto aR
rN:
	Xk = m.G2
	Xl = m.G2
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)))
	*(*int32)(unsafe.Add(a, uint32(Xk))) = Xm - 4
	Xn = m.G2
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)))
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)))
	fA = Xp
	goto rO
rP:
	Xr = m.G0
	jT = Xr - 16
	m.G0 = jT
	*(*int32)(unsafe.Add(a, uint32(jT)+12)) = pD
	jU = jT + 12
	bA = jT
	goto rQ
rR:
	m.StepsLeft = b - 1
	Xt = Fn9639(m, jU)
	a = m.M
	b = m.StepsLeft
	Xu = m.G1
	if Xu == 1 {
		j1 = jU
		j2 = dD
		j3 = jR
		j4 = jS
		j5 = 0
		goto E
	}
	xN = Xt
	goto rS
rT:
	Xw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jV = Xw
	goto rU
rV:
	m.StepsLeft = b - 1
	Fn9644(m, jV)
	a = m.M
	b = m.StepsLeft
	xO = 1
	Xy = m.G1
	if Xy == xO {
		j1 = jV
		j2 = dD
		j3 = jR
		j4 = jS
		j5 = xO
		goto E
	}
	goto rW
rX:
	pE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	xP = pE + 16
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(pE)+1)))
	if XA&32 != 0 {
		goto r9
	}
	xQ = xP
sa:
	if jQ != 0 {
		goto sb
	}
	xR = bA + 8
sc:
	XC = *(*int32)(unsafe.Add(a, uint32(pE+12)))
	jW = XC
	jX = xQ
	jY = xR
	goto rY
r9:
	XB = *(*int32)(unsafe.Add(a, uint32(xP)))
	xQ = XB
	goto sa
sb:
	xR = 0
	goto sc
rZ:
	m.StepsLeft = b - 1
	XE = Fn4260(m, jX, jW, jY, 0, dD, 7)
	a = m.M
	b = m.StepsLeft
	XF = m.G1
	if XF == 1 {
		j1 = jW
		j2 = dD
		j3 = jX
		j4 = jY
		j5 = 2
		goto E
	}
	fB = XE
	goto r0
r1:
	pF = dD
	goto r2
r3:
	if pF != 0 {
		j0 = fB
		goto aQ
	}
	if fB != 2 {
		j0 = fB
		goto aQ
	}
	XI = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jZ = XI
	goto r4
r5:
	m.StepsLeft = b - 1
	Fn4267(m, jZ)
	a = m.M
	b = m.StepsLeft
	XK = m.G1
	if XK == 1 {
		j1 = jZ
		j2 = pF
		j3 = jX
		j4 = jY
		j5 = 3
		goto E
	}
	goto r6
r7:
	base.Wasm_trap_unreachable()
	for {
	}
r8:
	m.G0 = bA + 16
	if j0 == 2 {
		goto sd
	}
	xS = j0
se:
	xT = xS
	goto aR
sd:
	xS = 1
	goto se
oQ:
	m.StepsLeft = b - 1
	XY = Fn6057(m, c, fy, dF)
	a = m.M
	b = m.StepsLeft
	XZ = m.G1
	if XZ == 1 {
		e = ag
		f = C
		g = K
		h = fy
		i = dF
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 53
		goto a
	}
	xU = XY
	goto oR
oS:
	X1 = *(*int32)(unsafe.Add(a, _consts[18]))
	fC = X1
	goto oT
oU:
	xV = X2
	goto oV
oW:
	X3 = m.G1
	if base.B2i32(X3 == 0)|base.B2i32(d == 54) != 0 {
		goto sf
	}
	pG = fC
sg:
	X6 = m.G1
	if X6 == 0 {
		goto sh
	}
si:
	pH = pG
	goto oX
sf:
	m.StepsLeft = b - 1
	X4 = Fn10017(m, 25234828, 3)
	a = m.M
	b = m.StepsLeft
	X5 = m.G1
	if X5 == 1 {
		e = ag
		f = C
		g = K
		h = fC
		i = dF
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 54
		goto a
	}
	pG = X4
	goto sg
sh:
	*(*int32)(unsafe.Add(a, _consts[18])) = pG
	goto si
oY:
	m.StepsLeft = b - 1
	X8 = Fn10025(m, pH)
	a = m.M
	b = m.StepsLeft
	fD = X8
	goto oZ
o0:
	fE = 0
	Ya = m.G1
	if Ya == 2 {
		goto sj
	}
	pI = A
	dH = 10
	j6 = fE
	xW = fE
	j7 = fE
	j8 = fE
sk:
	Yl = m.G1
	if Yl == 2 {
		goto sl
	}
	fF = fE
sm:
	Ys = m.G1
	if Ys == 0 {
		goto sn
	}
	ka = pI
	bB = xW
so:
	Yu = m.G1
	xX = 0
	if base.B2i32(Yu == xX)|base.B2i32(fF == xX) != 0 {
		goto sp
	}
	xY = ka
sq:
	Yx = m.G1
	if Yx == 0 {
		goto sr
	}
	kb = xY
ss:
	Yz = m.G1
	if base.B2i32(Yz == 0)|base.B2i32(fF == 1) != 0 {
		goto st
	}
su:
	YB = m.G1
	if YB == 0 {
		goto sv
	}
	kc = kb
	kd = j7
	ke = j8
sw:
	YF = m.G1
	if base.B2i32(YF == 0)|base.B2i32(fF == 2) != 0 {
		goto sx
	}
	fG = kc
sy:
	YI = m.G1
	if YI != 0 {
		goto sz
	}
	pK = base.B2i32(j6 == 0)
sA:
	YJ = m.G1
	if YJ == 0 {
		goto sB
	}
	kf = fG
sC:
	YL = m.G1
	if base.B2i32(YL == 0)|base.B2i32(fF == 3) != 0 {
		goto sD
	}
sE:
	YN = m.G1
	if YN == 0 {
		goto sF
	}
	kg = kf
aS:
	YO = m.G1
	if YO == 0 {
		goto sG
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	YY = m.G1
	if YY == 1 {
		e = ag
		f = C
		g = K
		h = fD
		i = dF
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 55
		goto a
	}
	H = x4
	goto o1
sj:
	Yb = m.G2
	Yc = m.G2
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)))
	*(*int32)(unsafe.Add(a, uint32(Yb))) = Yd - 24
	Ye = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(Ye)))
	Yf = *(*int32)(unsafe.Add(a, uint32(dG)))
	Yg = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	Yh = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	Yi = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	Yj = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	Yk = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	pI = Yf
	dH = Yk
	j6 = Yg
	xW = Yh
	j7 = Yi
	j8 = Yj
	goto sk
F:
	YP = m.G2
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)))
	*(*int32)(unsafe.Add(a, uint32(YQ))) = kl
	YR = m.G2
	YS = m.G2
	YT = *(*int32)(unsafe.Add(a, uint32(YS)))
	*(*int32)(unsafe.Add(a, uint32(YR))) = YT + 4
	YU = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(YU)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = kh
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = ki
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = j6
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = kj
	*(*int32)(unsafe.Add(a, uint32(dI)+20)) = kk
	YV = m.G2
	YW = m.G2
	YX = *(*int32)(unsafe.Add(a, uint32(YW)))
	*(*int32)(unsafe.Add(a, uint32(YV))) = YX + 24
	x4 = 0
	goto aT
sl:
	Ym = m.G2
	Yn = m.G2
	Yo = *(*int32)(unsafe.Add(a, uint32(Yn)))
	*(*int32)(unsafe.Add(a, uint32(Ym))) = Yo - 4
	Yp = m.G2
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)))
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	fF = Yr
	goto sm
sn:
	Yt = m.G0
	j9 = Yt - 16
	m.G0 = j9
	*(*int32)(unsafe.Add(a, uint32(j9)+12)) = pI
	ka = j9 + 12
	bB = j9
	goto so
sp:
	m.StepsLeft = b - 1
	Yv = Fn9639(m, ka)
	a = m.M
	b = m.StepsLeft
	Yw = m.G1
	if Yw == 1 {
		kh = ka
		ki = dH
		kj = j7
		kk = j8
		kl = 0
		goto F
	}
	xY = Yv
	goto sq
sr:
	Yy = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	kb = Yy
	goto ss
st:
	m.StepsLeft = b - 1
	Fn9644(m, kb)
	a = m.M
	b = m.StepsLeft
	xZ = 1
	YA = m.G1
	if YA == xZ {
		kh = kb
		ki = dH
		kj = j7
		kk = j8
		kl = xZ
		goto F
	}
	goto su
sv:
	pJ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	x0 = pJ + 16
	YC = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+1)))
	if YC&32 != 0 {
		goto sH
	}
	x1 = x0
sI:
	if j6 != 0 {
		goto sJ
	}
	x2 = bB + 8
sK:
	YE = *(*int32)(unsafe.Add(a, uint32(pJ+12)))
	kc = YE
	kd = x1
	ke = x2
	goto sw
sH:
	YD = *(*int32)(unsafe.Add(a, uint32(x0)))
	x1 = YD
	goto sI
sJ:
	x2 = 0
	goto sK
sx:
	m.StepsLeft = b - 1
	YG = Fn4260(m, kd, kc, ke, 0, dH, 7)
	a = m.M
	b = m.StepsLeft
	YH = m.G1
	if YH == 1 {
		kh = kc
		ki = dH
		kj = kd
		kk = ke
		kl = 2
		goto F
	}
	fG = YG
	goto sy
sz:
	pK = dH
	goto sA
sB:
	if pK != 0 {
		kg = fG
		goto aS
	}
	if fG != 2 {
		kg = fG
		goto aS
	}
	YK = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	kf = YK
	goto sC
sD:
	m.StepsLeft = b - 1
	Fn4267(m, kf)
	a = m.M
	b = m.StepsLeft
	YM = m.G1
	if YM == 1 {
		kh = kf
		ki = pK
		kj = kd
		kk = ke
		kl = 3
		goto F
	}
	goto sE
sF:
	base.Wasm_trap_unreachable()
	for {
	}
sG:
	m.G0 = bB + 16
	if kg == 2 {
		goto sL
	}
	x3 = kg
sM:
	x4 = x3
	goto aT
sL:
	x3 = 1
	goto sM
o2:
	m.StepsLeft = b - 1
	Y0 = Fn6057(m, c, fD, H)
	a = m.M
	b = m.StepsLeft
	Y1 = m.G1
	if Y1 == 1 {
		e = ag
		f = C
		g = K
		h = fD
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 56
		goto a
	}
	x5 = Y0
	goto o3
o4:
	km = x5
	goto o5
o6:
	if km != 0 {
		yh = ag
		aN = km
		goto pi
	}
	Y4 = *(*int32)(unsafe.Add(a, _consts[19]))
	fH = Y4
	goto o7
o8:
	x6 = Y5
	goto o9
pa:
	Y6 = m.G1
	if base.B2i32(Y6 == 0)|base.B2i32(d == 57) != 0 {
		goto sN
	}
	pL = fH
sO:
	Y9 = m.G1
	if Y9 == 0 {
		goto sP
	}
sQ:
	pM = pL
	goto pb
sN:
	m.StepsLeft = b - 1
	Y7 = Fn10017(m, 25299045, 3)
	a = m.M
	b = m.StepsLeft
	Y8 = m.G1
	if Y8 == 1 {
		e = ag
		f = C
		g = K
		h = fH
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 57
		goto a
	}
	pL = Y7
	goto sO
sP:
	*(*int32)(unsafe.Add(a, _consts[19])) = pL
	goto sQ
pc:
	m.StepsLeft = b - 1
	Zb = Fn10025(m, pM)
	a = m.M
	b = m.StepsLeft
	fI = Zb
	goto pd
pe:
	fJ = 0
	Zd = m.G1
	if Zd == 2 {
		goto sR
	}
	pN = ag
	dK = 10
	kn = fJ
	x7 = fJ
	ko = fJ
	kp = fJ
sS:
	Zo = m.G1
	if Zo == 2 {
		goto sT
	}
	fK = fJ
sU:
	Zv = m.G1
	if Zv == 0 {
		goto sV
	}
	kr = pN
	bC = x7
sW:
	Zx = m.G1
	x8 = 0
	if base.B2i32(Zx == x8)|base.B2i32(fK == x8) != 0 {
		goto sX
	}
	x9 = kr
sY:
	ZA = m.G1
	if ZA == 0 {
		goto sZ
	}
	ks = x9
s0:
	ZC = m.G1
	if base.B2i32(ZC == 0)|base.B2i32(fK == 1) != 0 {
		goto s1
	}
s2:
	ZE = m.G1
	if ZE == 0 {
		goto s3
	}
	kt = ks
	ku = ko
	kv = kp
s4:
	ZI = m.G1
	if base.B2i32(ZI == 0)|base.B2i32(fK == 2) != 0 {
		goto s5
	}
	fL = kt
s6:
	ZL = m.G1
	if ZL != 0 {
		goto s7
	}
	pP = base.B2i32(kn == 0)
s8:
	ZM = m.G1
	if ZM == 0 {
		goto s9
	}
	kw = fL
ta:
	ZO = m.G1
	if base.B2i32(ZO == 0)|base.B2i32(fK == 3) != 0 {
		goto tb
	}
tc:
	ZQ = m.G1
	if ZQ == 0 {
		goto td
	}
	kx = kw
aU:
	ZR = m.G1
	if ZR == 0 {
		goto te
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Z1 = m.G1
	if Z1 == 1 {
		e = ag
		f = C
		g = K
		h = fI
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 58
		goto a
	}
	kD = yf
	goto pf
sR:
	Ze = m.G2
	Zf = m.G2
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)))
	*(*int32)(unsafe.Add(a, uint32(Ze))) = Zg - 24
	Zh = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(Zh)))
	Zi = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Zj = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	Zk = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	Zl = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	Zm = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	Zn = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	pN = Zi
	dK = Zn
	kn = Zj
	x7 = Zk
	ko = Zl
	kp = Zm
	goto sS
G:
	ZS = m.G2
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)))
	*(*int32)(unsafe.Add(a, uint32(ZT))) = kC
	ZU = m.G2
	ZV = m.G2
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)))
	*(*int32)(unsafe.Add(a, uint32(ZU))) = ZW + 4
	ZX = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(ZX)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = ky
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = kn
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = kA
	*(*int32)(unsafe.Add(a, uint32(dL)+20)) = kB
	ZY = m.G2
	ZZ = m.G2
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	*(*int32)(unsafe.Add(a, uint32(ZY))) = Z0 + 24
	yf = 0
	goto aV
sT:
	Zp = m.G2
	Zq = m.G2
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)))
	*(*int32)(unsafe.Add(a, uint32(Zp))) = Zr - 4
	Zs = m.G2
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)))
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)))
	fK = Zu
	goto sU
sV:
	Zw = m.G0
	kq = Zw - 16
	m.G0 = kq
	*(*int32)(unsafe.Add(a, uint32(kq)+12)) = pN
	kr = kq + 12
	bC = kq
	goto sW
sX:
	m.StepsLeft = b - 1
	Zy = Fn9639(m, kr)
	a = m.M
	b = m.StepsLeft
	Zz = m.G1
	if Zz == 1 {
		ky = kr
		kz = dK
		kA = ko
		kB = kp
		kC = 0
		goto G
	}
	x9 = Zy
	goto sY
sZ:
	ZB = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ks = ZB
	goto s0
s1:
	m.StepsLeft = b - 1
	Fn9644(m, ks)
	a = m.M
	b = m.StepsLeft
	ya = 1
	ZD = m.G1
	if ZD == ya {
		ky = ks
		kz = dK
		kA = ko
		kB = kp
		kC = ya
		goto G
	}
	goto s2
s3:
	pO = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	yb = pO + 16
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(pO)+1)))
	if ZF&32 != 0 {
		goto tf
	}
	yc = yb
tg:
	if kn != 0 {
		goto th
	}
	yd = bC + 8
ti:
	ZH = *(*int32)(unsafe.Add(a, uint32(pO+12)))
	kt = ZH
	ku = yc
	kv = yd
	goto s4
tf:
	ZG = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = ZG
	goto tg
th:
	yd = 0
	goto ti
s5:
	m.StepsLeft = b - 1
	ZJ = Fn4260(m, ku, kt, kv, 0, dK, 7)
	a = m.M
	b = m.StepsLeft
	ZK = m.G1
	if ZK == 1 {
		ky = kt
		kz = dK
		kA = ku
		kB = kv
		kC = 2
		goto G
	}
	fL = ZJ
	goto s6
s7:
	pP = dK
	goto s8
s9:
	if pP != 0 {
		kx = fL
		goto aU
	}
	if fL != 2 {
		kx = fL
		goto aU
	}
	ZN = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	kw = ZN
	goto ta
tb:
	m.StepsLeft = b - 1
	Fn4267(m, kw)
	a = m.M
	b = m.StepsLeft
	ZP = m.G1
	if ZP == 1 {
		ky = kw
		kz = pP
		kA = ku
		kB = kv
		kC = 3
		goto G
	}
	goto tc
td:
	base.Wasm_trap_unreachable()
	for {
	}
te:
	m.G0 = bC + 16
	if kx == 2 {
		goto tj
	}
	ye = kx
tk:
	yf = ye
	goto aV
tj:
	ye = 1
	goto tk
pg:
	m.StepsLeft = b - 1
	Z3 = Fn6057(m, c, fI, kD)
	a = m.M
	b = m.StepsLeft
	Z4 = m.G1
	if Z4 == 1 {
		e = kD
		f = C
		g = K
		h = fI
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 59
		goto a
	}
	yg = Z3
	goto ph
pj:
	kE = yh
	goto pk
pl:
	if kE != 0 {
		pW = kE
		dP = K
		goto px
	}
	Z7 = *(*int32)(unsafe.Add(a, _consts[20]))
	fM = Z7
	goto pm
pn:
	yi = Z8
	goto po
pp:
	Z9 = m.G1
	if base.B2i32(Z9 == 0)|base.B2i32(d == 60) != 0 {
		goto tl
	}
	pQ = fM
tm:
	aac = m.G1
	if aac == 0 {
		goto tn
	}
to:
	pR = pQ
	goto pq
tl:
	m.StepsLeft = b - 1
	aaa = Fn10017(m, 25231115, 12)
	a = m.M
	b = m.StepsLeft
	aab = m.G1
	if aab == 1 {
		e = fM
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
	pQ = aaa
	goto tm
tn:
	*(*int32)(unsafe.Add(a, _consts[20])) = pQ
	goto to
pr:
	m.StepsLeft = b - 1
	aae = Fn10025(m, pR)
	a = m.M
	b = m.StepsLeft
	fN = aae
	goto ps
pt:
	fO = 0
	aag = m.G1
	if aag == 2 {
		goto tp
	}
	dM = K
	pS = fO
	yj = fO
	pT = fO
	pU = fO
tq:
	aaq = m.G1
	if aaq == 2 {
		goto tr
	}
	dN = fO
ts:
	aax = m.G1
	if aax == 0 {
		goto tt
	}
	fQ = yj
tu:
	aaz = m.G1
	yl = 0
	if base.B2i32(aaz == yl)|base.B2i32(dN == yl) != 0 {
		goto tv
	}
	dO = pT
tw:
	aaC = m.G1
	if aaC == 0 {
		goto tx
	}
	fR = pS
ty:
	aaE = m.G1
	if fR != 0 {
		goto tz
	}
	yn = 1
tA:
	if yn != 0 {
		goto tB
	}
	fS = fR
tC:
	aaJ = m.G1
	if aaJ != 0 {
		goto tD
	}
	yp = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	fT = yp
	yq = base.B2i32(yp+1073741824 < 0)
tE:
	aaK = m.G1
	if yq|aaK == 0 {
		goto tF
	}
	aaL = m.G1
	if base.B2i32(aaL == 0)|base.B2i32(dN == 2) != 0 {
		goto tG
	}
	ys = fT
tH:
	kF = ys
tI:
	aaO = m.G1
	if aaO == 0 {
		goto tJ
	}
tK:
	aaP = m.G1
	if base.B2i32(aaP == 0)|base.B2i32(dN == 3) != 0 {
		goto tL
	}
	kG = kF
tM:
	aaS = m.G1
	if base.B2i32(aaS == 0)|base.B2i32(dN == 4) != 0 {
		goto tN
	}
	yu = kG
tO:
	aaV = m.G1
	if aaV == 0 {
		goto tP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aa5 = m.G1
	if aa5 == 1 {
		e = fN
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
	kH = yv
	goto pu
tp:
	aah = m.G2
	aai = m.G2
	aaj = *(*int32)(unsafe.Add(a, uint32(aai)))
	*(*int32)(unsafe.Add(a, uint32(aah))) = aaj - 20
	aak = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(aak)))
	aal = *(*int32)(unsafe.Add(a, uint32(fP)))
	aam = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	aan = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	aao = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	aap = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	dM = aal
	pS = aap
	yj = aam
	pT = aan
	pU = aao
	goto tq
q:
	aaW = m.G2
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)))
	*(*int32)(unsafe.Add(a, uint32(aaX))) = fX
	aaY = m.G2
	aaZ = m.G2
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)))
	*(*int32)(unsafe.Add(a, uint32(aaY))) = aa0 + 4
	aa1 = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(aa1)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fU
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(fY)+16)) = pU
	aa2 = m.G2
	aa3 = m.G2
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)))
	*(*int32)(unsafe.Add(a, uint32(aa2))) = aa4 + 20
	yv = 0
	goto aW
tr:
	aar = m.G2
	aas = m.G2
	aat = *(*int32)(unsafe.Add(a, uint32(aas)))
	*(*int32)(unsafe.Add(a, uint32(aar))) = aat - 4
	aau = m.G2
	aav = *(*int32)(unsafe.Add(a, uint32(aau)))
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)))
	dN = aaw
	goto ts
tt:
	aay = m.G0
	yk = aay - 16
	m.G0 = yk
	fQ = yk
	goto tu
tv:
	ym = 0
	m.StepsLeft = b - 1
	aaA = Fn4268(m, dM, 10, ym)
	a = m.M
	b = m.StepsLeft
	aaB = m.G1
	if aaB == 1 {
		fU = dM
		fV = pS
		fW = pT
		fX = ym
		goto q
	}
	dO = aaA
	goto tw
tx:
	aaD = *(*int32)(unsafe.Add(a, _consts[12]))
	fR = aaD
	goto ty
tz:
	yn = aaE
	goto tA
tB:
	aaF = m.G1
	if base.B2i32(aaF == 0)|base.B2i32(dN == 1) != 0 {
		goto tQ
	}
	pV = fR
tR:
	aaI = m.G1
	if aaI == 0 {
		goto tS
	}
tT:
	fS = pV
	goto tC
tQ:
	m.StepsLeft = b - 1
	aaG = Fn10017(m, 25349708, 2)
	a = m.M
	b = m.StepsLeft
	yo = 1
	aaH = m.G1
	if aaH == yo {
		fU = dM
		fV = fR
		fW = dO
		fX = yo
		goto q
	}
	pV = aaG
	goto tR
tS:
	*(*int32)(unsafe.Add(a, _consts[12])) = pV
	goto tT
tD:
	fT = dM
	yq = pU
	goto tE
tF:
	yr = 1
	kF = fT<<(uint(yr)%32) | yr
	goto tI
tG:
	m.StepsLeft = b - 1
	aaM = Fn4247(m, fT)
	a = m.M
	b = m.StepsLeft
	aaN = m.G1
	if aaN == 1 {
		fU = fT
		fV = fS
		fW = dO
		fX = 2
		goto q
	}
	ys = aaM
	goto tH
tJ:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = kF
	goto tK
tL:
	yt = 1
	m.StepsLeft = b - 1
	aaQ = Fn10905(m, 21, fS, yt, fQ)
	a = m.M
	b = m.StepsLeft
	aaR = m.G1
	if aaR == yt {
		fU = kF
		fV = fS
		fW = dO
		fX = 3
		goto q
	}
	kG = aaQ
	goto tM
tN:
	m.StepsLeft = b - 1
	aaT = Fn8729(m, dO, kG)
	a = m.M
	b = m.StepsLeft
	aaU = m.G1
	if aaU == 1 {
		fU = kG
		fV = fS
		fW = dO
		fX = 4
		goto q
	}
	yu = aaT
	goto tO
tP:
	m.G0 = fQ + 16
	yv = yu
	goto aW
pv:
	m.StepsLeft = b - 1
	aa7 = Fn6057(m, c, fN, kH)
	a = m.M
	b = m.StepsLeft
	aa8 = m.G1
	if aa8 == 1 {
		e = fN
		f = C
		g = kH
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
	yw = aa7
	goto pw
py:
	if C == 2 {
		bS = pW
		bT = C
		bU = dP
		bV = aN
		bW = H
		bX = q
		bY = A
		bZ = r
		b0 = s
		goto b
	}
	aba = *(*int32)(unsafe.Add(a, _consts[21]))
	fZ = aba
	goto pz
pA:
	yx = abb
	goto pB
pC:
	abc = m.G1
	if base.B2i32(abc == 0)|base.B2i32(d == 63) != 0 {
		goto tU
	}
	pX = fZ
tV:
	abf = m.G1
	if abf == 0 {
		goto tW
	}
tX:
	pY = pX
	goto pD
tU:
	m.StepsLeft = b - 1
	abd = Fn10017(m, 25266317, 4)
	a = m.M
	b = m.StepsLeft
	abe = m.G1
	if abe == 1 {
		e = fZ
		f = C
		g = dP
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
	pX = abd
	goto tV
tW:
	*(*int32)(unsafe.Add(a, _consts[21])) = pX
	goto tX
pE:
	m.StepsLeft = b - 1
	abh = Fn10025(m, pY)
	a = m.M
	b = m.StepsLeft
	kI = abh
	goto pF
pG:
	m.StepsLeft = b - 1
	abj = Fn6057(m, c, kI, C)
	a = m.M
	b = m.StepsLeft
	abk = m.G1
	if abk == 1 {
		e = kI
		f = C
		g = dP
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
	yy = abj
	goto pH
pI:
	abm = *(*int32)(unsafe.Add(a, _consts[22]))
	f0 = abm
	goto pJ
pK:
	yz = abn
	goto pL
pM:
	abo = m.G1
	if base.B2i32(abo == 0)|base.B2i32(d == 65) != 0 {
		goto tY
	}
	pZ = f0
tZ:
	abr = m.G1
	if abr == 0 {
		goto t0
	}
t1:
	p0 = pZ
	goto pN
tY:
	m.StepsLeft = b - 1
	abp = Fn10017(m, 25184640, 6)
	a = m.M
	b = m.StepsLeft
	abq = m.G1
	if abq == 1 {
		e = f0
		f = C
		g = dP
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
	pZ = abp
	goto tZ
t0:
	*(*int32)(unsafe.Add(a, _consts[22])) = pZ
	goto t1
pO:
	m.StepsLeft = b - 1
	abt = Fn10025(m, p0)
	a = m.M
	b = m.StepsLeft
	dQ = abt
	kJ = F + 44
	bD = F + 40
	goto pP
pQ:
	m.StepsLeft = b - 1
	abv = Fn563(m, C, kJ, bD)
	a = m.M
	b = m.StepsLeft
	abw = m.G1
	if abw == 1 {
		e = dQ
		f = C
		g = kJ
		h = bD
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 66
		goto a
	}
	dR = abv
	goto pR
pS:
	aby = *(*int32)(unsafe.Add(a, uint32(F)+44))
	dS = base.B2i32(aby == 0)
	goto pT
pU:
	yA = abz
	goto pV
pW:
	abA = m.G1
	if base.B2i32(abA == 0)|base.B2i32(d == 67) != 0 {
		goto t2
	}
t3:
	goto pX
t2:
	f1 = 0
	abB = m.G1
	if abB == 2 {
		goto t4
	}
	bE = 1
	f2 = 25233955
	kK = f1
	yB = f1
	yC = f1
	p1 = f1
t5:
	abM = m.G1
	if abM == 2 {
		goto t6
	}
	f3 = f1
t7:
	abT = m.G1
	if abT == 0 {
		goto t8
	}
	p2 = yB
	dU = yC
t9:
	abX = m.G1
	if abX == 0 {
		goto ua
	}
	kL = p2
ub:
	abZ = m.G1
	yE = 0
	if base.B2i32(abZ == yE)|base.B2i32(f3 == yE) != 0 {
		goto uc
	}
	f4 = kL
ud:
	ab2 = m.G1
	if ab2 == 0 {
		goto ue
	}
	f5 = p1
uf:
	ab4 = m.G1
	if base.B2i32(ab4 == 0)|base.B2i32(f3 == 1) != 0 {
		goto ug
	}
	kM = f2
uh:
	ab7 = m.G1
	if base.B2i32(ab7 == 0)|base.B2i32(f3 == 2) != 0 {
		goto ui
	}
	p3 = bE
uj:
	aca = m.G1
	if base.B2i32(aca == 0)|base.B2i32(f3 == 3) != 0 {
		goto uk
	}
R:
	acc = m.G1
	if acc == 0 {
		goto ul
	}
aX:
	acm = m.G1
	if acm == 1 {
		e = dQ
		f = dR
		g = dS
		h = bD
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 67
		goto a
	}
	goto t3
t4:
	abC = m.G2
	abD = m.G2
	abE = *(*int32)(unsafe.Add(a, uint32(abD)))
	*(*int32)(unsafe.Add(a, uint32(abC))) = abE - 24
	abF = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(abF)))
	abG = *(*int32)(unsafe.Add(a, uint32(dT)))
	abH = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	abI = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	abJ = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	abK = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	abL = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bE = abG
	f2 = abL
	kK = abH
	yB = abI
	yC = abJ
	p1 = abK
	goto t5
H:
	acd = m.G2
	ace = *(*int32)(unsafe.Add(a, uint32(acd)))
	*(*int32)(unsafe.Add(a, uint32(ace))) = kR
	acf = m.G2
	acg = m.G2
	ach = *(*int32)(unsafe.Add(a, uint32(acg)))
	*(*int32)(unsafe.Add(a, uint32(acf))) = ach + 4
	aci = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(aci)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = kN
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = kO
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = kK
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = kP
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(dV)+20)) = kQ
	acj = m.G2
	ack = m.G2
	acl = *(*int32)(unsafe.Add(a, uint32(ack)))
	*(*int32)(unsafe.Add(a, uint32(acj))) = acl + 24
	goto aX
t6:
	abN = m.G2
	abO = m.G2
	abP = *(*int32)(unsafe.Add(a, uint32(abO)))
	*(*int32)(unsafe.Add(a, uint32(abN))) = abP - 4
	abQ = m.G2
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)))
	abS = *(*int32)(unsafe.Add(a, uint32(abR)))
	f3 = abS
	goto t7
t8:
	abU = m.G0
	yD = abU - 16
	m.G0 = yD
	m.StepsLeft = b - 1
	abV = Fn11047(m)
	a = m.M
	b = m.StepsLeft
	abW = *(*int32)(unsafe.Add(a, uint32(abV)))
	p2 = base.B2i32(abW == 2)
	dU = yD
	goto t9
ua:
	if p2 != 0 {
		goto R
	}
	abY = *(*int32)(unsafe.Add(a, _consts[15]))
	if int32(uint32(abY)>>(uint(bE)%32))&1 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = kK
	kL = dU + 12
	goto ub
uc:
	m.StepsLeft = b - 1
	ab0 = Fn11169(m, kL)
	a = m.M
	b = m.StepsLeft
	ab1 = m.G1
	if ab1 == 1 {
		kN = bE
		kO = f2
		kP = kL
		kQ = p1
		kR = 0
		goto H
	}
	f4 = ab0
	goto ud
ue:
	ab3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	f5 = ab3
	goto uf
ug:
	m.StepsLeft = b - 1
	ab5 = Fn5097(m, 0, f4, f5, f2, kK)
	a = m.M
	b = m.StepsLeft
	yF = 1
	ab6 = m.G1
	if ab6 == yF {
		kN = bE
		kO = f2
		kP = f4
		kQ = f5
		kR = yF
		goto H
	}
	kM = ab5
	goto uh
ui:
	m.StepsLeft = b - 1
	ab8 = Fn5103(m, bE)
	a = m.M
	b = m.StepsLeft
	ab9 = m.G1
	if ab9 == 1 {
		kN = bE
		kO = kM
		kP = f4
		kQ = f5
		kR = 2
		goto H
	}
	p3 = ab8
	goto uj
uk:
	m.StepsLeft = b - 1
	Fn5102(m, kM, p3)
	a = m.M
	b = m.StepsLeft
	acb = m.G1
	if acb == 1 {
		kN = p3
		kO = kM
		kP = f4
		kQ = f5
		kR = 3
		goto H
	}
	goto R
ul:
	m.G0 = dU + 16
	goto aX
pY:
	m.StepsLeft = b - 1
	aco = Fn6057(m, c, dQ, dR)
	a = m.M
	b = m.StepsLeft
	acp = m.G1
	if acp == 1 {
		e = dQ
		f = dR
		g = dS
		h = bD
		i = H
		j = c
		k = q
		l = A
		n = r
		o = s
		p = 68
		goto a
	}
	p4 = aco
	goto pZ
ch:
	acs = *(*int32)(unsafe.Add(a, _consts[23]))
	dW = base.B2i32(acs != 2)
	goto ci
cj:
	yH = act
	goto ck
cl:
	yI = 0
	acv = m.G1
	if acv == 2 {
		goto um
	}
	kU = 25613920
	p5 = 67
	p6 = 1
	yJ = yI
un:
	acE = m.G1
	if acE == 2 {
		goto uo
	}
	yK = yI
up:
	acL = m.G1
	if acL == 0 {
		goto uq
	}
	p7 = yJ
ur:
	acN = m.G1
	yL = 0
	if base.B2i32(acN == yL)|base.B2i32(yK == yL) != 0 {
		goto us
	}
	yM = kU
ut:
	acQ = m.G1
	if acQ == 0 {
		goto uu
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ac0 = m.G1
	if ac0 == 1 {
		e = aX
		f = dW
		g = kS
		h = f6
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 69
		goto a
	}
	aY = yN
	goto cm
um:
	acw = m.G2
	acx = m.G2
	acy = *(*int32)(unsafe.Add(a, uint32(acx)))
	*(*int32)(unsafe.Add(a, uint32(acw))) = acy - 16
	acz = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(acz)))
	acA = *(*int32)(unsafe.Add(a, uint32(kT)))
	acB = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	acC = *(*int32)(unsafe.Add(a, uint32(kT)+8))
	acD = *(*int32)(unsafe.Add(a, uint32(kT)+12))
	kU = acA
	p5 = acB
	p6 = acC
	yJ = acD
	goto un
uv:
	acR = m.G2
	acS = *(*int32)(unsafe.Add(a, uint32(acR)))
	*(*int32)(unsafe.Add(a, uint32(acS))) = 0
	acT = m.G2
	acU = m.G2
	acV = *(*int32)(unsafe.Add(a, uint32(acU)))
	*(*int32)(unsafe.Add(a, uint32(acT))) = acV + 4
	acW = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(acW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kU
	*(*int32)(unsafe.Add(a, uint32(kV)+4)) = p5
	*(*int32)(unsafe.Add(a, uint32(kV)+8)) = p6
	*(*int32)(unsafe.Add(a, uint32(kV)+12)) = p7
	acX = m.G2
	acY = m.G2
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)))
	*(*int32)(unsafe.Add(a, uint32(acX))) = acZ + 16
	yN = 0
	goto aY
uo:
	acF = m.G2
	acG = m.G2
	acH = *(*int32)(unsafe.Add(a, uint32(acG)))
	*(*int32)(unsafe.Add(a, uint32(acF))) = acH - 4
	acI = m.G2
	acJ = *(*int32)(unsafe.Add(a, uint32(acI)))
	acK = *(*int32)(unsafe.Add(a, uint32(acJ)))
	yK = acK
	goto up
uq:
	m.StepsLeft = b - 1
	acM = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	p7 = acM
	goto ur
us:
	m.StepsLeft = b - 1
	acO = Fn8834(m, kU, p5, p7, p6)
	a = m.M
	b = m.StepsLeft
	acP = m.G1
	if acP == 1 {
		goto uv
	}
	yM = acO
	goto ut
uu:
	yN = yM
	goto aY
cn:
	m.StepsLeft = b - 1
	ac2 = Fn7669(m, aY)
	a = m.M
	b = m.StepsLeft
	ac3 = m.G1
	if ac3 == 1 {
		e = aX
		f = dW
		g = aY
		h = f6
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 70
		goto a
	}
	yO = ac2
	goto co
cp:
	ac5 = 28477136
	kW = *(*int32)(unsafe.Add(a, _consts[23]))
	if kW == 2 {
		goto uw
	}
	kX = kW
ux:
	*(*int32)(unsafe.Add(a, _consts[23])) = kX
	yP = base.B2i32(kW != 2)
	if kW != 2 {
		qa = yP
		qb = aY
		aO = kX
		goto W
	}
	p8 = yP
	p9 = kX
	goto cq
uw:
	kX = aY
	goto ux
cr:
	ac7 = m.G1
	if ac7 == 2 {
		goto uy
	}
	f7 = aY
uz:
	ade = m.G1
	if ade == 2 {
		goto uA
	}
	yQ = 0
uB:
	adl = m.G1
	if adl == 0 {
		goto uC
	}
uD:
	adm = m.G1
	yR = 0
	if base.B2i32(adm == yR)|base.B2i32(yQ == yR) != 0 {
		goto uE
	}
I:
	ady = m.G1
	if ady == 1 {
		e = aX
		f = p8
		g = aY
		h = p9
		i = aq
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 71
		goto a
	}
	goto cs
uy:
	ac8 = m.G2
	ac9 = m.G2
	ada = *(*int32)(unsafe.Add(a, uint32(ac9)))
	*(*int32)(unsafe.Add(a, uint32(ac8))) = ada - 4
	adb = m.G2
	adc = *(*int32)(unsafe.Add(a, uint32(adb)))
	add = *(*int32)(unsafe.Add(a, uint32(adc)))
	f7 = add
	goto uz
uF:
	ado = m.G2
	adp = *(*int32)(unsafe.Add(a, uint32(ado)))
	*(*int32)(unsafe.Add(a, uint32(adp))) = 0
	adq = m.G2
	adr = m.G2
	ads = *(*int32)(unsafe.Add(a, uint32(adr)))
	yS = 4
	*(*int32)(unsafe.Add(a, uint32(adq))) = ads + yS
	adt = m.G2
	adu = *(*int32)(unsafe.Add(a, uint32(adt)))
	*(*int32)(unsafe.Add(a, uint32(adu))) = f7
	adv = m.G2
	adw = m.G2
	adx = *(*int32)(unsafe.Add(a, uint32(adw)))
	*(*int32)(unsafe.Add(a, uint32(adv))) = adx + yS
	goto I
uA:
	adf = m.G2
	adg = m.G2
	adh = *(*int32)(unsafe.Add(a, uint32(adg)))
	*(*int32)(unsafe.Add(a, uint32(adf))) = adh - 4
	adi = m.G2
	adj = *(*int32)(unsafe.Add(a, uint32(adi)))
	adk = *(*int32)(unsafe.Add(a, uint32(adj)))
	yQ = adk
	goto uB
uC:
	if f7 == 0 {
		goto I
	}
	if f7&3 != 0 {
		goto I
	}
	goto uD
uE:
	m.StepsLeft = b - 1
	Fn11142(m, f7)
	a = m.M
	b = m.StepsLeft
	adn = m.G1
	if adn == 1 {
		goto uF
	}
	goto I
ct:
	adA = *(*int32)(unsafe.Add(a, _consts[23]))
	adB = *(*int32)(unsafe.Add(a, _consts[3]))
	f8 = adB
	aZ = adA
	goto cu
cv:
	yT = adC
	goto cw
cx:
	adD = m.G1
	if base.B2i32(adD == 0)|base.B2i32(d == 72) != 0 {
		goto uG
	}
	qc = f8
uH:
	adG = m.G1
	if adG == 0 {
		goto uI
	}
uJ:
	kY = qc
	goto cy
uG:
	m.StepsLeft = b - 1
	adE = Fn10017(m, 25248248, 5)
	a = m.M
	b = m.StepsLeft
	adF = m.G1
	if adF == 1 {
		e = aX
		f = f8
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
	qc = adE
	goto uH
uI:
	*(*int32)(unsafe.Add(a, _consts[3])) = qc
	goto uJ
cz:
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	goto cA
cB:
	yU = 1
	m.StepsLeft = b - 1
	adJ = Fn10905(m, aZ, kY, yU, F)
	a = m.M
	b = m.StepsLeft
	adK = m.G1
	if adK == yU {
		e = aX
		f = kY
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
	ak = adJ
	goto cC
cD:
	yV = base.B2i32(ak == 2)
	if ak == 2 {
		bS = yV
		bT = ak
		bU = aZ
		bV = aO
		bW = aq
		bX = q
		bY = z
		bZ = r
		b0 = s
		goto b
	}
	qd = yV
	goto cE
cF:
	qe = 0
	adN = m.G1
	if adN == 2 {
		goto uK
	}
	aP = 1
	ab = ak
	yW = qe
	yX = qe
uL:
	adW = m.G1
	if adW == 2 {
		goto uM
	}
	qf = qe
uN:
	ad3 = m.G1
	if ad3 == 0 {
		goto uO
	}
	dX = yW
	bF = yX
uP:
	ad4 = m.G1
	if ad4 == 0 {
		goto uQ
	}
	k0 = aP
	k1 = ab
	qm = dX
	k2 = bF
uR:
	aeb = m.G1
	y2 = 0
	if base.B2i32(aeb == y2)|base.B2i32(qf == y2) != 0 {
		goto uS
	}
	y3 = qm
uT:
	dZ = k0
	d0 = k1
	bG = y3
	d1 = k2
r:
	aee = m.G1
	if aee == 0 {
		goto uU
	}
	y4 = dZ
	y5 = d0
	y6 = bG
	y7 = d1
uV:
	aef = m.G1
	if aef == 0 {
		goto uW
	}
	qn = y4
uX:
	aeh = m.G1
	if base.B2i32(aeh == 0)|base.B2i32(qf == 1) != 0 {
		goto uY
	}
uZ:
	aej = m.G1
	if aej == 0 {
		goto u0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	aet = m.G1
	if aet == 1 {
		e = qd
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
	aw = ze
	goto cG
uK:
	adO = m.G2
	adP = m.G2
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)))
	*(*int32)(unsafe.Add(a, uint32(adO))) = adQ - 16
	adR = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(adR)))
	adS = *(*int32)(unsafe.Add(a, uint32(kZ)))
	adT = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	adU = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	adV = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	aP = adS
	ab = adV
	yW = adT
	yX = adU
	goto uL
a0:
	aek = m.G2
	ael = *(*int32)(unsafe.Add(a, uint32(aek)))
	*(*int32)(unsafe.Add(a, uint32(ael))) = zd
	aem = m.G2
	aen = m.G2
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)))
	*(*int32)(unsafe.Add(a, uint32(aem))) = aeo + 4
	aep = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(aep)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = y9
	*(*int32)(unsafe.Add(a, uint32(k3)+4)) = za
	*(*int32)(unsafe.Add(a, uint32(k3)+8)) = zb
	*(*int32)(unsafe.Add(a, uint32(k3)+12)) = zc
	aeq = m.G2
	aer = m.G2
	aes = *(*int32)(unsafe.Add(a, uint32(aer)))
	*(*int32)(unsafe.Add(a, uint32(aeq))) = aes + 16
	ze = 0
	goto aZ
uM:
	adX = m.G2
	adY = m.G2
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)))
	*(*int32)(unsafe.Add(a, uint32(adX))) = adZ - 4
	ad0 = m.G2
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)))
	ad2 = *(*int32)(unsafe.Add(a, uint32(ad1)))
	qf = ad2
	goto uN
uO:
	yY = 2
	dX = yY
	bF = base.B2i32(ab == yY)
	goto uP
uQ:
	if bF != 0 {
		dZ = aP
		d0 = ab
		bG = dX
		d1 = bF
		goto r
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if ad5 == 0 {
		y4 = aP
		y5 = ab
		y6 = dX
		y7 = bF
		goto uV
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if qg <= aP {
		dZ = aP
		d0 = ab
		bG = dX
		d1 = bF
		goto r
	}
	if aP < 0 {
		goto u1
	}
	dY = aP
u2:
	ad6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if ad6&32 == 0 {
		goto u3
	}
	y1 = 2
	ad7 = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	qj = *(*int32)(unsafe.Add(a, uint32(ad7+dY<<(uint(y1)%32))))
	if qj == -1 {
		dZ = dY
		d0 = ab
		bG = y1
		d1 = qj
		goto r
	}
	ad8 = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	qk = qj
	ql = ad8
u4:
	ad9 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	aea = *(*int32)(unsafe.Add(a, uint32(ql+dY<<2)))
	k0 = aea - qk
	k1 = ad9
	qm = ql
	k2 = qk
	goto uR
u1:
	qh = aP + qg
	if qh <= 0 {
		dZ = qh
		d0 = ab
		bG = dX
		d1 = bF
		goto r
	}
	dY = qh
	goto u2
u3:
	yZ = 2
	y0 = ab + 36
	qi = *(*int32)(unsafe.Add(a, uint32(y0+dY<<(uint(yZ)%32))))
	if qi == -1 {
		dZ = dY
		d0 = ab
		bG = yZ
		d1 = qi
		goto r
	}
	qk = qi
	ql = y0 + qg<<2
	goto u4
uS:
	m.StepsLeft = b - 1
	aec = Fn9661(m, k1, k2, k0)
	a = m.M
	b = m.StepsLeft
	aed = m.G1
	if aed == 1 {
		y9 = k0
		za = k1
		zb = qm
		zc = k2
		zd = 0
		goto a0
	}
	y3 = aec
	goto uT
uU:
	ze = bG
	goto aZ
uW:
	aeg = *(*int32)(unsafe.Add(a, _consts[4]))
	qn = aeg
	goto uX
uY:
	m.StepsLeft = b - 1
	Fn5089(m, qn, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	y8 = 1
	aei = m.G1
	if aei == y8 {
		y9 = qn
		za = y5
		zb = y6
		zc = y7
		zd = y8
		goto a0
	}
	goto uZ
u0:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	zf = 2
	qo = 0
	aev = m.G1
	if aev == zf {
		goto u5
	}
	aQ = zf
	ac = ak
	zg = qo
	zh = qo
u6:
	aeE = m.G1
	if aeE == 2 {
		goto u7
	}
	qp = qo
u8:
	aeL = m.G1
	if aeL == 0 {
		goto u9
	}
	d2 = zg
	bH = zh
va:
	aeM = m.G1
	if aeM == 0 {
		goto vb
	}
	k5 = aQ
	k6 = ac
	qw = d2
	k7 = bH
vc:
	aeT = m.G1
	zm = 0
	if base.B2i32(aeT == zm)|base.B2i32(qp == zm) != 0 {
		goto vd
	}
	zn = qw
ve:
	d4 = k5
	d5 = k6
	bI = zn
	d6 = k7
s:
	aeW = m.G1
	if aeW == 0 {
		goto vf
	}
	zo = d4
	zp = d5
	zq = bI
	zr = d6
vg:
	aeX = m.G1
	if aeX == 0 {
		goto vh
	}
	qx = zo
vi:
	aeZ = m.G1
	if base.B2i32(aeZ == 0)|base.B2i32(qp == 1) != 0 {
		goto vj
	}
vk:
	ae1 = m.G1
	if ae1 == 0 {
		goto vl
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	afb = m.G1
	if afb == 1 {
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
	ar = zy
	goto cI
u5:
	aew = m.G2
	aex = m.G2
	aey = *(*int32)(unsafe.Add(a, uint32(aex)))
	*(*int32)(unsafe.Add(a, uint32(aew))) = aey - 16
	aez = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(aez)))
	aeA = *(*int32)(unsafe.Add(a, uint32(k4)))
	aeB = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	aeC = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	aeD = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	aQ = aeA
	ac = aeD
	zg = aeB
	zh = aeC
	goto u6
a2:
	ae2 = m.G2
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)))
	*(*int32)(unsafe.Add(a, uint32(ae3))) = zx
	ae4 = m.G2
	ae5 = m.G2
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)))
	*(*int32)(unsafe.Add(a, uint32(ae4))) = ae6 + 4
	ae7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(ae7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = zt
	*(*int32)(unsafe.Add(a, uint32(k8)+4)) = zu
	*(*int32)(unsafe.Add(a, uint32(k8)+8)) = zv
	*(*int32)(unsafe.Add(a, uint32(k8)+12)) = zw
	ae8 = m.G2
	ae9 = m.G2
	afa = *(*int32)(unsafe.Add(a, uint32(ae9)))
	*(*int32)(unsafe.Add(a, uint32(ae8))) = afa + 16
	zy = 0
	goto a1
u7:
	aeF = m.G2
	aeG = m.G2
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG)))
	*(*int32)(unsafe.Add(a, uint32(aeF))) = aeH - 4
	aeI = m.G2
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)))
	aeK = *(*int32)(unsafe.Add(a, uint32(aeJ)))
	qp = aeK
	goto u8
u9:
	zi = 2
	d2 = zi
	bH = base.B2i32(ac == zi)
	goto va
vb:
	if bH != 0 {
		d4 = aQ
		d5 = ac
		bI = d2
		d6 = bH
		goto s
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if aeN == 0 {
		zo = aQ
		zp = ac
		zq = d2
		zr = bH
		goto vg
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if qq <= aQ {
		d4 = aQ
		d5 = ac
		bI = d2
		d6 = bH
		goto s
	}
	if aQ < 0 {
		goto vm
	}
	d3 = aQ
vn:
	aeO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if aeO&32 == 0 {
		goto vo
	}
	zl = 2
	aeP = *(*int32)(unsafe.Add(a, uint32(ac+44)))
	qt = *(*int32)(unsafe.Add(a, uint32(aeP+d3<<(uint(zl)%32))))
	if qt == -1 {
		d4 = d3
		d5 = ac
		bI = zl
		d6 = qt
		goto s
	}
	aeQ = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	qu = qt
	qv = aeQ
vp:
	aeR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aeS = *(*int32)(unsafe.Add(a, uint32(qv+d3<<2)))
	k5 = aeS - qu
	k6 = aeR
	qw = qv
	k7 = qu
	goto vc
vm:
	qr = aQ + qq
	if qr <= 0 {
		d4 = qr
		d5 = ac
		bI = d2
		d6 = bH
		goto s
	}
	d3 = qr
	goto vn
vo:
	zj = 2
	zk = ac + 36
	qs = *(*int32)(unsafe.Add(a, uint32(zk+d3<<(uint(zj)%32))))
	if qs == -1 {
		d4 = d3
		d5 = ac
		bI = zj
		d6 = qs
		goto s
	}
	qu = qs
	qv = zk + qq<<2
	goto vp
vd:
	m.StepsLeft = b - 1
	aeU = Fn9661(m, k6, k7, k5)
	a = m.M
	b = m.StepsLeft
	aeV = m.G1
	if aeV == 1 {
		zt = k5
		zu = k6
		zv = qw
		zw = k7
		zx = 0
		goto a2
	}
	zn = aeU
	goto ve
vf:
	zy = bI
	goto a1
vh:
	aeY = *(*int32)(unsafe.Add(a, _consts[4]))
	qx = aeY
	goto vi
vj:
	m.StepsLeft = b - 1
	Fn5089(m, qx, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	zs = 1
	ae0 = m.G1
	if ae0 == zs {
		zt = qx
		zu = zp
		zv = zq
		zw = zr
		zx = zs
		goto a2
	}
	goto vk
vl:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	qy = 0
	afd = m.G1
	if afd == 2 {
		goto vq
	}
	aR = 3
	ad = ak
	zz = qy
	zA = qy
vr:
	afm = m.G1
	if afm == 2 {
		goto vs
	}
	qz = qy
vt:
	aft = m.G1
	if aft == 0 {
		goto vu
	}
	d7 = zz
	bJ = zA
vv:
	afu = m.G1
	if afu == 0 {
		goto vw
	}
	la = aR
	lb = ad
	qG = d7
	lc = bJ
vx:
	afB = m.G1
	zF = 0
	if base.B2i32(afB == zF)|base.B2i32(qz == zF) != 0 {
		goto vy
	}
	zG = qG
vz:
	d9 = la
	ea = lb
	bK = zG
	eb = lc
t:
	afE = m.G1
	if afE == 0 {
		goto vA
	}
	zH = d9
	zI = ea
	zJ = bK
	zK = eb
vB:
	afF = m.G1
	if afF == 0 {
		goto vC
	}
	qH = zH
vD:
	afH = m.G1
	if base.B2i32(afH == 0)|base.B2i32(qz == 1) != 0 {
		goto vE
	}
vF:
	afJ = m.G1
	if afJ == 0 {
		goto vG
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	afT = m.G1
	if afT == 1 {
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
	I = zR
	goto cK
vq:
	afe = m.G2
	aff = m.G2
	afg = *(*int32)(unsafe.Add(a, uint32(aff)))
	*(*int32)(unsafe.Add(a, uint32(afe))) = afg - 16
	afh = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(afh)))
	afi = *(*int32)(unsafe.Add(a, uint32(k9)))
	afj = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	afk = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	afl = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	aR = afi
	ad = afl
	zz = afj
	zA = afk
	goto vr
a4:
	afK = m.G2
	afL = *(*int32)(unsafe.Add(a, uint32(afK)))
	*(*int32)(unsafe.Add(a, uint32(afL))) = zQ
	afM = m.G2
	afN = m.G2
	afO = *(*int32)(unsafe.Add(a, uint32(afN)))
	*(*int32)(unsafe.Add(a, uint32(afM))) = afO + 4
	afP = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(afP)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = zM
	*(*int32)(unsafe.Add(a, uint32(ld)+4)) = zN
	*(*int32)(unsafe.Add(a, uint32(ld)+8)) = zO
	*(*int32)(unsafe.Add(a, uint32(ld)+12)) = zP
	afQ = m.G2
	afR = m.G2
	afS = *(*int32)(unsafe.Add(a, uint32(afR)))
	*(*int32)(unsafe.Add(a, uint32(afQ))) = afS + 16
	zR = 0
	goto a3
vs:
	afn = m.G2
	afo = m.G2
	afp = *(*int32)(unsafe.Add(a, uint32(afo)))
	*(*int32)(unsafe.Add(a, uint32(afn))) = afp - 4
	afq = m.G2
	afr = *(*int32)(unsafe.Add(a, uint32(afq)))
	afs = *(*int32)(unsafe.Add(a, uint32(afr)))
	qz = afs
	goto vt
vu:
	zB = 2
	d7 = zB
	bJ = base.B2i32(ad == zB)
	goto vv
vw:
	if bJ != 0 {
		d9 = aR
		ea = ad
		bK = d7
		eb = bJ
		goto t
	}
	afv = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	if afv == 0 {
		zH = aR
		zI = ad
		zJ = d7
		zK = bJ
		goto vB
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if qA <= aR {
		d9 = aR
		ea = ad
		bK = d7
		eb = bJ
		goto t
	}
	if aR < 0 {
		goto vH
	}
	d8 = aR
vI:
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if afw&32 == 0 {
		goto vJ
	}
	zE = 2
	afx = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	qD = *(*int32)(unsafe.Add(a, uint32(afx+d8<<(uint(zE)%32))))
	if qD == -1 {
		d9 = d8
		ea = ad
		bK = zE
		eb = qD
		goto t
	}
	afy = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	qE = qD
	qF = afy
vK:
	afz = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	afA = *(*int32)(unsafe.Add(a, uint32(qF+d8<<2)))
	la = afA - qE
	lb = afz
	qG = qF
	lc = qE
	goto vx
vH:
	qB = aR + qA
	if qB <= 0 {
		d9 = qB
		ea = ad
		bK = d7
		eb = bJ
		goto t
	}
	d8 = qB
	goto vI
vJ:
	zC = 2
	zD = ad + 36
	qC = *(*int32)(unsafe.Add(a, uint32(zD+d8<<(uint(zC)%32))))
	if qC == -1 {
		d9 = d8
		ea = ad
		bK = zC
		eb = qC
		goto t
	}
	qE = qC
	qF = zD + qA<<2
	goto vK
vy:
	m.StepsLeft = b - 1
	afC = Fn9661(m, lb, lc, la)
	a = m.M
	b = m.StepsLeft
	afD = m.G1
	if afD == 1 {
		zM = la
		zN = lb
		zO = qG
		zP = lc
		zQ = 0
		goto a4
	}
	zG = afC
	goto vz
vA:
	zR = bK
	goto a3
vC:
	afG = *(*int32)(unsafe.Add(a, _consts[4]))
	qH = afG
	goto vD
vE:
	m.StepsLeft = b - 1
	Fn5089(m, qH, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	zL = 1
	afI = m.G1
	if afI == zL {
		zM = qH
		zN = zI
		zO = zJ
		zP = zK
		zQ = zL
		goto a4
	}
	goto vF
vG:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	qI = 0
	afV = m.G1
	if afV == 2 {
		goto vL
	}
	aS = 4
	ae = ak
	zS = qI
	zT = qI
vM:
	af4 = m.G1
	if af4 == 2 {
		goto vN
	}
	qJ = qI
vO:
	agb = m.G1
	if agb == 0 {
		goto vP
	}
	ec = zS
	bL = zT
vQ:
	agc = m.G1
	if agc == 0 {
		goto vR
	}
	lf = aS
	lg = ae
	qQ = ec
	lh = bL
vS:
	agj = m.G1
	zY = 0
	if base.B2i32(agj == zY)|base.B2i32(qJ == zY) != 0 {
		goto vT
	}
	zZ = qQ
vU:
	ee = lf
	ef = lg
	bM = zZ
	eg = lh
u:
	agm = m.G1
	if agm == 0 {
		goto vV
	}
	z0 = ee
	z1 = ef
	z2 = bM
	z3 = eg
vW:
	agn = m.G1
	if agn == 0 {
		goto vX
	}
	qR = z0
vY:
	agp = m.G1
	if base.B2i32(agp == 0)|base.B2i32(qJ == 1) != 0 {
		goto vZ
	}
v0:
	agr = m.G1
	if agr == 0 {
		goto v1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	agB = m.G1
	if agB == 1 {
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
	E = Aa
	goto cM
vL:
	afW = m.G2
	afX = m.G2
	afY = *(*int32)(unsafe.Add(a, uint32(afX)))
	*(*int32)(unsafe.Add(a, uint32(afW))) = afY - 16
	afZ = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(afZ)))
	af0 = *(*int32)(unsafe.Add(a, uint32(le)))
	af1 = *(*int32)(unsafe.Add(a, uint32(le)+8))
	af2 = *(*int32)(unsafe.Add(a, uint32(le)+12))
	af3 = *(*int32)(unsafe.Add(a, uint32(le)+4))
	aS = af0
	ae = af3
	zS = af1
	zT = af2
	goto vM
a6:
	ags = m.G2
	agt = *(*int32)(unsafe.Add(a, uint32(ags)))
	*(*int32)(unsafe.Add(a, uint32(agt))) = z9
	agu = m.G2
	agv = m.G2
	agw = *(*int32)(unsafe.Add(a, uint32(agv)))
	*(*int32)(unsafe.Add(a, uint32(agu))) = agw + 4
	agx = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(agx)))
	*(*int32)(unsafe.Add(a, uint32(li))) = z5
	*(*int32)(unsafe.Add(a, uint32(li)+4)) = z6
	*(*int32)(unsafe.Add(a, uint32(li)+8)) = z7
	*(*int32)(unsafe.Add(a, uint32(li)+12)) = z8
	agy = m.G2
	agz = m.G2
	agA = *(*int32)(unsafe.Add(a, uint32(agz)))
	*(*int32)(unsafe.Add(a, uint32(agy))) = agA + 16
	Aa = 0
	goto a5
vN:
	af5 = m.G2
	af6 = m.G2
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)))
	*(*int32)(unsafe.Add(a, uint32(af5))) = af7 - 4
	af8 = m.G2
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)))
	aga = *(*int32)(unsafe.Add(a, uint32(af9)))
	qJ = aga
	goto vO
vP:
	zU = 2
	ec = zU
	bL = base.B2i32(ae == zU)
	goto vQ
vR:
	if bL != 0 {
		ee = aS
		ef = ae
		bM = ec
		eg = bL
		goto u
	}
	agd = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if agd == 0 {
		z0 = aS
		z1 = ae
		z2 = ec
		z3 = bL
		goto vW
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if qK <= aS {
		ee = aS
		ef = ae
		bM = ec
		eg = bL
		goto u
	}
	if aS < 0 {
		goto v2
	}
	ed = aS
v3:
	age = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if age&32 == 0 {
		goto v4
	}
	zX = 2
	agf = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	qN = *(*int32)(unsafe.Add(a, uint32(agf+ed<<(uint(zX)%32))))
	if qN == -1 {
		ee = ed
		ef = ae
		bM = zX
		eg = qN
		goto u
	}
	agg = *(*int32)(unsafe.Add(a, uint32(ae+48)))
	qO = qN
	qP = agg
v5:
	agh = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	agi = *(*int32)(unsafe.Add(a, uint32(qP+ed<<2)))
	lf = agi - qO
	lg = agh
	qQ = qP
	lh = qO
	goto vS
v2:
	qL = aS + qK
	if qL <= 0 {
		ee = qL
		ef = ae
		bM = ec
		eg = bL
		goto u
	}
	ed = qL
	goto v3
v4:
	zV = 2
	zW = ae + 36
	qM = *(*int32)(unsafe.Add(a, uint32(zW+ed<<(uint(zV)%32))))
	if qM == -1 {
		ee = ed
		ef = ae
		bM = zV
		eg = qM
		goto u
	}
	qO = qM
	qP = zW + qK<<2
	goto v5
vT:
	m.StepsLeft = b - 1
	agk = Fn9661(m, lg, lh, lf)
	a = m.M
	b = m.StepsLeft
	agl = m.G1
	if agl == 1 {
		z5 = lf
		z6 = lg
		z7 = qQ
		z8 = lh
		z9 = 0
		goto a6
	}
	zZ = agk
	goto vU
vV:
	Aa = bM
	goto a5
vX:
	ago = *(*int32)(unsafe.Add(a, _consts[4]))
	qR = ago
	goto vY
vZ:
	m.StepsLeft = b - 1
	Fn5089(m, qR, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	z4 = 1
	agq = m.G1
	if agq == z4 {
		z5 = qR
		z6 = z1
		z7 = z2
		z8 = z3
		z9 = z4
		goto a6
	}
	goto v0
v1:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	lj = aq
	goto cO
cP:
	if lj != 0 {
		Am = aw
		ah = lj
		goto c1
	}
	agE = *(*int32)(unsafe.Add(a, _consts[24]))
	f9 = agE
	goto cQ
cR:
	Ab = agF
	goto cS
cT:
	agG = m.G1
	if base.B2i32(agG == 0)|base.B2i32(d == 78) != 0 {
		goto v6
	}
	qS = f9
v7:
	agJ = m.G1
	if agJ == 0 {
		goto v8
	}
v9:
	qT = qS
	goto cU
v6:
	m.StepsLeft = b - 1
	agH = Fn10017(m, 25228237, 3)
	a = m.M
	b = m.StepsLeft
	agI = m.G1
	if agI == 1 {
		e = aw
		f = E
		g = ar
		h = I
		i = f9
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 78
		goto a
	}
	qS = agH
	goto v7
v8:
	*(*int32)(unsafe.Add(a, _consts[24])) = qS
	goto v9
cV:
	m.StepsLeft = b - 1
	agL = Fn10025(m, qT)
	a = m.M
	b = m.StepsLeft
	ga = agL
	goto cW
cX:
	gb = 0
	agN = m.G1
	if agN == 2 {
		goto wa
	}
	qU = aw
	ei = 10
	lk = gb
	Ac = gb
	ll = gb
	lm = gb
wb:
	agY = m.G1
	if agY == 2 {
		goto wc
	}
	gc = gb
wd:
	ag5 = m.G1
	if ag5 == 0 {
		goto we
	}
	lo = qU
	bN = Ac
wf:
	ag7 = m.G1
	Ad = 0
	if base.B2i32(ag7 == Ad)|base.B2i32(gc == Ad) != 0 {
		goto wg
	}
	Ae = lo
wh:
	aha = m.G1
	if aha == 0 {
		goto wi
	}
	lp = Ae
wj:
	ahc = m.G1
	if base.B2i32(ahc == 0)|base.B2i32(gc == 1) != 0 {
		goto wk
	}
wl:
	ahe = m.G1
	if ahe == 0 {
		goto wm
	}
	lq = lp
	lr = ll
	ls = lm
wn:
	ahi = m.G1
	if base.B2i32(ahi == 0)|base.B2i32(gc == 2) != 0 {
		goto wo
	}
	gd = lq
wp:
	ahl = m.G1
	if ahl != 0 {
		goto wq
	}
	qW = base.B2i32(lk == 0)
wr:
	ahm = m.G1
	if ahm == 0 {
		goto ws
	}
	lt = gd
wt:
	aho = m.G1
	if base.B2i32(aho == 0)|base.B2i32(gc == 3) != 0 {
		goto wu
	}
wv:
	ahq = m.G1
	if ahq == 0 {
		goto ww
	}
	lu = lt
a7:
	ahr = m.G1
	if ahr == 0 {
		goto wx
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ahB = m.G1
	if ahB == 1 {
		e = aw
		f = E
		g = ar
		h = I
		i = ga
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 79
		goto a
	}
	lA = Ak
	goto cY
wa:
	agO = m.G2
	agP = m.G2
	agQ = *(*int32)(unsafe.Add(a, uint32(agP)))
	*(*int32)(unsafe.Add(a, uint32(agO))) = agQ - 24
	agR = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(agR)))
	agS = *(*int32)(unsafe.Add(a, uint32(eh)))
	agT = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	agU = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	agV = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	agW = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	agX = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	qU = agS
	ei = agX
	lk = agT
	Ac = agU
	ll = agV
	lm = agW
	goto wb
J:
	ahs = m.G2
	aht = *(*int32)(unsafe.Add(a, uint32(ahs)))
	*(*int32)(unsafe.Add(a, uint32(aht))) = lz
	ahu = m.G2
	ahv = m.G2
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)))
	*(*int32)(unsafe.Add(a, uint32(ahu))) = ahw + 4
	ahx = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ahx)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = lv
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = lw
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = lk
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(ej)+16)) = lx
	*(*int32)(unsafe.Add(a, uint32(ej)+20)) = ly
	ahy = m.G2
	ahz = m.G2
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)))
	*(*int32)(unsafe.Add(a, uint32(ahy))) = ahA + 24
	Ak = 0
	goto a8
wc:
	agZ = m.G2
	ag0 = m.G2
	ag1 = *(*int32)(unsafe.Add(a, uint32(ag0)))
	*(*int32)(unsafe.Add(a, uint32(agZ))) = ag1 - 4
	ag2 = m.G2
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)))
	ag4 = *(*int32)(unsafe.Add(a, uint32(ag3)))
	gc = ag4
	goto wd
we:
	ag6 = m.G0
	ln = ag6 - 16
	m.G0 = ln
	*(*int32)(unsafe.Add(a, uint32(ln)+12)) = qU
	lo = ln + 12
	bN = ln
	goto wf
wg:
	m.StepsLeft = b - 1
	ag8 = Fn9639(m, lo)
	a = m.M
	b = m.StepsLeft
	ag9 = m.G1
	if ag9 == 1 {
		lv = lo
		lw = ei
		lx = ll
		ly = lm
		lz = 0
		goto J
	}
	Ae = ag8
	goto wh
wi:
	ahb = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	lp = ahb
	goto wj
wk:
	m.StepsLeft = b - 1
	Fn9644(m, lp)
	a = m.M
	b = m.StepsLeft
	Af = 1
	ahd = m.G1
	if ahd == Af {
		lv = lp
		lw = ei
		lx = ll
		ly = lm
		lz = Af
		goto J
	}
	goto wl
wm:
	qV = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Ag = qV + 16
	ahf = int32(*(*uint8)(unsafe.Add(a, uint32(qV)+1)))
	if ahf&32 != 0 {
		goto wy
	}
	Ah = Ag
wz:
	if lk != 0 {
		goto wA
	}
	Ai = bN + 8
wB:
	ahh = *(*int32)(unsafe.Add(a, uint32(qV+12)))
	lq = ahh
	lr = Ah
	ls = Ai
	goto wn
wy:
	ahg = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ah = ahg
	goto wz
wA:
	Ai = 0
	goto wB
wo:
	m.StepsLeft = b - 1
	ahj = Fn4260(m, lr, lq, ls, 0, ei, 7)
	a = m.M
	b = m.StepsLeft
	ahk = m.G1
	if ahk == 1 {
		lv = lq
		lw = ei
		lx = lr
		ly = ls
		lz = 2
		goto J
	}
	gd = ahj
	goto wp
wq:
	qW = ei
	goto wr
ws:
	if qW != 0 {
		lu = gd
		goto a7
	}
	if gd != 2 {
		lu = gd
		goto a7
	}
	ahn = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	lt = ahn
	goto wt
wu:
	m.StepsLeft = b - 1
	Fn4267(m, lt)
	a = m.M
	b = m.StepsLeft
	ahp = m.G1
	if ahp == 1 {
		lv = lt
		lw = qW
		lx = lr
		ly = ls
		lz = 3
		goto J
	}
	goto wv
ww:
	base.Wasm_trap_unreachable()
	for {
	}
wx:
	m.G0 = bN + 16
	if lu == 2 {
		goto wC
	}
	Aj = lu
wD:
	Ak = Aj
	goto a8
wC:
	Aj = 1
	goto wD
cZ:
	m.StepsLeft = b - 1
	ahD = Fn6057(m, c, ga, lA)
	a = m.M
	b = m.StepsLeft
	ahE = m.G1
	if ahE == 1 {
		e = lA
		f = E
		g = ar
		h = I
		i = ga
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 80
		goto a
	}
	Al = ahD
	goto c0
c2:
	lB = Am
	goto c3
c4:
	if lB != 0 {
		Ay = lB
		gj = ar
		goto dg
	}
	ahH = *(*int32)(unsafe.Add(a, _consts[25]))
	ge = ahH
	goto c5
c6:
	An = ahI
	goto c7
c8:
	ahJ = m.G1
	if base.B2i32(ahJ == 0)|base.B2i32(d == 81) != 0 {
		goto wE
	}
	qX = ge
wF:
	ahM = m.G1
	if ahM == 0 {
		goto wG
	}
wH:
	qY = qX
	goto c9
wE:
	m.StepsLeft = b - 1
	ahK = Fn10017(m, 25170264, 4)
	a = m.M
	b = m.StepsLeft
	ahL = m.G1
	if ahL == 1 {
		e = ge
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
	qX = ahK
	goto wF
wG:
	*(*int32)(unsafe.Add(a, _consts[25])) = qX
	goto wH
da:
	m.StepsLeft = b - 1
	ahO = Fn10025(m, qY)
	a = m.M
	b = m.StepsLeft
	gf = ahO
	goto db
dc:
	gg = 0
	ahQ = m.G1
	if ahQ == 2 {
		goto wI
	}
	qZ = ar
	el = 10
	lC = gg
	Ao = gg
	lD = gg
	lE = gg
wJ:
	ah1 = m.G1
	if ah1 == 2 {
		goto wK
	}
	gh = gg
wL:
	ah8 = m.G1
	if ah8 == 0 {
		goto wM
	}
	lG = qZ
	bO = Ao
wN:
	aia = m.G1
	Ap = 0
	if base.B2i32(aia == Ap)|base.B2i32(gh == Ap) != 0 {
		goto wO
	}
	Aq = lG
wP:
	aid = m.G1
	if aid == 0 {
		goto wQ
	}
	lH = Aq
wR:
	aif = m.G1
	if base.B2i32(aif == 0)|base.B2i32(gh == 1) != 0 {
		goto wS
	}
wT:
	aih = m.G1
	if aih == 0 {
		goto wU
	}
	lI = lH
	lJ = lD
	lK = lE
wV:
	ail = m.G1
	if base.B2i32(ail == 0)|base.B2i32(gh == 2) != 0 {
		goto wW
	}
	gi = lI
wX:
	aio = m.G1
	if aio != 0 {
		goto wY
	}
	q1 = base.B2i32(lC == 0)
wZ:
	aip = m.G1
	if aip == 0 {
		goto w0
	}
	lL = gi
w1:
	air = m.G1
	if base.B2i32(air == 0)|base.B2i32(gh == 3) != 0 {
		goto w2
	}
w3:
	ait = m.G1
	if ait == 0 {
		goto w4
	}
	lM = lL
a9:
	aiu = m.G1
	if aiu == 0 {
		goto w5
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aiE = m.G1
	if aiE == 1 {
		e = gf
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
	lS = Aw
	goto dd
wI:
	ahR = m.G2
	ahS = m.G2
	ahT = *(*int32)(unsafe.Add(a, uint32(ahS)))
	*(*int32)(unsafe.Add(a, uint32(ahR))) = ahT - 24
	ahU = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ahU)))
	ahV = *(*int32)(unsafe.Add(a, uint32(ek)))
	ahW = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	ahX = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	ahY = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	ahZ = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	ah0 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	qZ = ahV
	el = ah0
	lC = ahW
	Ao = ahX
	lD = ahY
	lE = ahZ
	goto wJ
K:
	aiv = m.G2
	aiw = *(*int32)(unsafe.Add(a, uint32(aiv)))
	*(*int32)(unsafe.Add(a, uint32(aiw))) = lR
	aix = m.G2
	aiy = m.G2
	aiz = *(*int32)(unsafe.Add(a, uint32(aiy)))
	*(*int32)(unsafe.Add(a, uint32(aix))) = aiz + 4
	aiA = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(aiA)))
	*(*int32)(unsafe.Add(a, uint32(em))) = lN
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = lO
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = lC
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(em)+16)) = lP
	*(*int32)(unsafe.Add(a, uint32(em)+20)) = lQ
	aiB = m.G2
	aiC = m.G2
	aiD = *(*int32)(unsafe.Add(a, uint32(aiC)))
	*(*int32)(unsafe.Add(a, uint32(aiB))) = aiD + 24
	Aw = 0
	goto ba
wK:
	ah2 = m.G2
	ah3 = m.G2
	ah4 = *(*int32)(unsafe.Add(a, uint32(ah3)))
	*(*int32)(unsafe.Add(a, uint32(ah2))) = ah4 - 4
	ah5 = m.G2
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)))
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)))
	gh = ah7
	goto wL
wM:
	ah9 = m.G0
	lF = ah9 - 16
	m.G0 = lF
	*(*int32)(unsafe.Add(a, uint32(lF)+12)) = qZ
	lG = lF + 12
	bO = lF
	goto wN
wO:
	m.StepsLeft = b - 1
	aib = Fn9639(m, lG)
	a = m.M
	b = m.StepsLeft
	aic = m.G1
	if aic == 1 {
		lN = lG
		lO = el
		lP = lD
		lQ = lE
		lR = 0
		goto K
	}
	Aq = aib
	goto wP
wQ:
	aie = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	lH = aie
	goto wR
wS:
	m.StepsLeft = b - 1
	Fn9644(m, lH)
	a = m.M
	b = m.StepsLeft
	Ar = 1
	aig = m.G1
	if aig == Ar {
		lN = lH
		lO = el
		lP = lD
		lQ = lE
		lR = Ar
		goto K
	}
	goto wT
wU:
	q0 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	As = q0 + 16
	aii = int32(*(*uint8)(unsafe.Add(a, uint32(q0)+1)))
	if aii&32 != 0 {
		goto w6
	}
	At = As
w7:
	if lC != 0 {
		goto w8
	}
	Au = bO + 8
w9:
	aik = *(*int32)(unsafe.Add(a, uint32(q0+12)))
	lI = aik
	lJ = At
	lK = Au
	goto wV
w6:
	aij = *(*int32)(unsafe.Add(a, uint32(As)))
	At = aij
	goto w7
w8:
	Au = 0
	goto w9
wW:
	m.StepsLeft = b - 1
	aim = Fn4260(m, lJ, lI, lK, 0, el, 7)
	a = m.M
	b = m.StepsLeft
	ain = m.G1
	if ain == 1 {
		lN = lI
		lO = el
		lP = lJ
		lQ = lK
		lR = 2
		goto K
	}
	gi = aim
	goto wX
wY:
	q1 = el
	goto wZ
w0:
	if q1 != 0 {
		lM = gi
		goto a9
	}
	if gi != 2 {
		lM = gi
		goto a9
	}
	aiq = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	lL = aiq
	goto w1
w2:
	m.StepsLeft = b - 1
	Fn4267(m, lL)
	a = m.M
	b = m.StepsLeft
	ais = m.G1
	if ais == 1 {
		lN = lL
		lO = q1
		lP = lJ
		lQ = lK
		lR = 3
		goto K
	}
	goto w3
w4:
	base.Wasm_trap_unreachable()
	for {
	}
w5:
	m.G0 = bO + 16
	if lM == 2 {
		goto xa
	}
	Av = lM
xb:
	Aw = Av
	goto ba
xa:
	Av = 1
	goto xb
de:
	m.StepsLeft = b - 1
	aiG = Fn6057(m, c, gf, lS)
	a = m.M
	b = m.StepsLeft
	aiH = m.G1
	if aiH == 1 {
		e = gf
		f = E
		g = lS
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
	Ax = aiG
	goto df
dh:
	lT = Ay
	goto di
dj:
	if lT != 0 {
		q7 = lT
		eq = gj
		goto dv
	}
	aiK = *(*int32)(unsafe.Add(a, _consts[26]))
	gk = aiK
	goto dk
dl:
	Az = aiL
	goto dm
dn:
	aiM = m.G1
	if base.B2i32(aiM == 0)|base.B2i32(d == 84) != 0 {
		goto xc
	}
	q2 = gk
xd:
	aiP = m.G1
	if aiP == 0 {
		goto xe
	}
xf:
	q3 = q2
	goto do
xc:
	m.StepsLeft = b - 1
	aiN = Fn10017(m, 25170264, 4)
	a = m.M
	b = m.StepsLeft
	aiO = m.G1
	if aiO == 1 {
		e = gk
		f = E
		g = gj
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
	q2 = aiN
	goto xd
xe:
	*(*int32)(unsafe.Add(a, _consts[26])) = q2
	goto xf
dp:
	m.StepsLeft = b - 1
	aiR = Fn10025(m, q3)
	a = m.M
	b = m.StepsLeft
	gl = aiR
	goto dq
dr:
	gm = 0
	aiT = m.G1
	if aiT == 2 {
		goto xg
	}
	q4 = I
	eo = 10
	lU = gm
	AA = gm
	lV = gm
	lW = gm
xh:
	ai4 = m.G1
	if ai4 == 2 {
		goto xi
	}
	gn = gm
xj:
	ajb = m.G1
	if ajb == 0 {
		goto xk
	}
	lY = q4
	bP = AA
xl:
	ajd = m.G1
	AB = 0
	if base.B2i32(ajd == AB)|base.B2i32(gn == AB) != 0 {
		goto xm
	}
	AC = lY
xn:
	ajg = m.G1
	if ajg == 0 {
		goto xo
	}
	lZ = AC
xp:
	aji = m.G1
	if base.B2i32(aji == 0)|base.B2i32(gn == 1) != 0 {
		goto xq
	}
xr:
	ajk = m.G1
	if ajk == 0 {
		goto xs
	}
	l1 = lZ
	l2 = lV
	l3 = lW
xt:
	ajo = m.G1
	if base.B2i32(ajo == 0)|base.B2i32(gn == 2) != 0 {
		goto xu
	}
	gp = l1
xv:
	ajr = m.G1
	if ajr != 0 {
		goto xw
	}
	q6 = base.B2i32(lU == 0)
xx:
	ajs = m.G1
	if ajs == 0 {
		goto xy
	}
	l4 = gp
xz:
	aju = m.G1
	if base.B2i32(aju == 0)|base.B2i32(gn == 3) != 0 {
		goto xA
	}
xB:
	ajw = m.G1
	if ajw == 0 {
		goto xC
	}
	l5 = l4
bb:
	ajx = m.G1
	if ajx == 0 {
		goto xD
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ajH = m.G1
	if ajH == 1 {
		e = gl
		f = E
		g = gj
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
	mb = AI
	goto ds
xg:
	aiU = m.G2
	aiV = m.G2
	aiW = *(*int32)(unsafe.Add(a, uint32(aiV)))
	*(*int32)(unsafe.Add(a, uint32(aiU))) = aiW - 24
	aiX = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(aiX)))
	aiY = *(*int32)(unsafe.Add(a, uint32(en)))
	aiZ = *(*int32)(unsafe.Add(a, uint32(en)+8))
	ai0 = *(*int32)(unsafe.Add(a, uint32(en)+12))
	ai1 = *(*int32)(unsafe.Add(a, uint32(en)+16))
	ai2 = *(*int32)(unsafe.Add(a, uint32(en)+20))
	ai3 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	q4 = aiY
	eo = ai3
	lU = aiZ
	AA = ai0
	lV = ai1
	lW = ai2
	goto xh
L:
	ajy = m.G2
	ajz = *(*int32)(unsafe.Add(a, uint32(ajy)))
	*(*int32)(unsafe.Add(a, uint32(ajz))) = ma
	ajA = m.G2
	ajB = m.G2
	ajC = *(*int32)(unsafe.Add(a, uint32(ajB)))
	*(*int32)(unsafe.Add(a, uint32(ajA))) = ajC + 4
	ajD = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(ajD)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l6
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = lU
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ep)+16)) = l8
	*(*int32)(unsafe.Add(a, uint32(ep)+20)) = l9
	ajE = m.G2
	ajF = m.G2
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)))
	*(*int32)(unsafe.Add(a, uint32(ajE))) = ajG + 24
	AI = 0
	goto bc
xi:
	ai5 = m.G2
	ai6 = m.G2
	ai7 = *(*int32)(unsafe.Add(a, uint32(ai6)))
	*(*int32)(unsafe.Add(a, uint32(ai5))) = ai7 - 4
	ai8 = m.G2
	ai9 = *(*int32)(unsafe.Add(a, uint32(ai8)))
	aja = *(*int32)(unsafe.Add(a, uint32(ai9)))
	gn = aja
	goto xj
xk:
	ajc = m.G0
	lX = ajc - 16
	m.G0 = lX
	*(*int32)(unsafe.Add(a, uint32(lX)+12)) = q4
	lY = lX + 12
	bP = lX
	goto xl
xm:
	m.StepsLeft = b - 1
	aje = Fn9639(m, lY)
	a = m.M
	b = m.StepsLeft
	ajf = m.G1
	if ajf == 1 {
		l6 = lY
		l7 = eo
		l8 = lV
		l9 = lW
		ma = 0
		goto L
	}
	AC = aje
	goto xn
xo:
	ajh = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	lZ = ajh
	goto xp
xq:
	m.StepsLeft = b - 1
	Fn9644(m, lZ)
	a = m.M
	b = m.StepsLeft
	AD = 1
	ajj = m.G1
	if ajj == AD {
		l6 = lZ
		l7 = eo
		l8 = lV
		l9 = lW
		ma = AD
		goto L
	}
	goto xr
xs:
	q5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	AE = q5 + 16
	ajl = int32(*(*uint8)(unsafe.Add(a, uint32(q5)+1)))
	if ajl&32 != 0 {
		goto xE
	}
	AF = AE
xF:
	if lU != 0 {
		goto xG
	}
	AG = bP + 8
xH:
	ajn = *(*int32)(unsafe.Add(a, uint32(q5+12)))
	l1 = ajn
	l2 = AF
	l3 = AG
	goto xt
xE:
	ajm = *(*int32)(unsafe.Add(a, uint32(AE)))
	AF = ajm
	goto xF
xG:
	AG = 0
	goto xH
xu:
	m.StepsLeft = b - 1
	ajp = Fn4260(m, l2, l1, l3, 0, eo, 7)
	a = m.M
	b = m.StepsLeft
	ajq = m.G1
	if ajq == 1 {
		l6 = l1
		l7 = eo
		l8 = l2
		l9 = l3
		ma = 2
		goto L
	}
	gp = ajp
	goto xv
xw:
	q6 = eo
	goto xx
xy:
	if q6 != 0 {
		l5 = gp
		goto bb
	}
	if gp != 2 {
		l5 = gp
		goto bb
	}
	ajt = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	l4 = ajt
	goto xz
xA:
	m.StepsLeft = b - 1
	Fn4267(m, l4)
	a = m.M
	b = m.StepsLeft
	ajv = m.G1
	if ajv == 1 {
		l6 = l4
		l7 = q6
		l8 = l2
		l9 = l3
		ma = 3
		goto L
	}
	goto xB
xC:
	base.Wasm_trap_unreachable()
	for {
	}
xD:
	m.G0 = bP + 16
	if l5 == 2 {
		goto xI
	}
	AH = l5
xJ:
	AI = AH
	goto bc
xI:
	AH = 1
	goto xJ
dt:
	m.StepsLeft = b - 1
	ajJ = Fn6057(m, c, gl, mb)
	a = m.M
	b = m.StepsLeft
	ajK = m.G1
	if ajK == 1 {
		e = gl
		f = E
		g = mb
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
	AJ = ajJ
	goto du
dw:
	if E == 2 {
		bS = q7
		bT = E
		bU = eq
		bV = I
		bW = ah
		bX = q
		bY = z
		bZ = r
		b0 = s
		goto b
	}
	ajM = *(*int32)(unsafe.Add(a, _consts[27]))
	gq = ajM
	goto dx
dy:
	AK = ajN
	goto dz
dA:
	ajO = m.G1
	if base.B2i32(ajO == 0)|base.B2i32(d == 87) != 0 {
		goto xK
	}
	q8 = gq
xL:
	ajR = m.G1
	if ajR == 0 {
		goto xM
	}
xN:
	q9 = q8
	goto dB
xK:
	m.StepsLeft = b - 1
	ajP = Fn10017(m, 25266317, 4)
	a = m.M
	b = m.StepsLeft
	ajQ = m.G1
	if ajQ == 1 {
		e = gq
		f = E
		g = eq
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
	q8 = ajP
	goto xL
xM:
	*(*int32)(unsafe.Add(a, _consts[27])) = q8
	goto xN
dC:
	m.StepsLeft = b - 1
	ajT = Fn10025(m, q9)
	a = m.M
	b = m.StepsLeft
	mc = ajT
	goto dD
dE:
	m.StepsLeft = b - 1
	ajV = Fn6057(m, c, mc, E)
	a = m.M
	b = m.StepsLeft
	ajW = m.G1
	if ajW == 1 {
		e = mc
		f = E
		g = eq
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
	AL = ajV
	goto dF
dG:
	ajY = *(*int32)(unsafe.Add(a, _consts[28]))
	gr = ajY
	goto dH
dI:
	AM = ajZ
	goto dJ
dK:
	aj0 = m.G1
	if base.B2i32(aj0 == 0)|base.B2i32(d == 89) != 0 {
		goto xO
	}
	ra = gr
xP:
	aj3 = m.G1
	if aj3 == 0 {
		goto xQ
	}
xR:
	rb = ra
	goto dL
xO:
	m.StepsLeft = b - 1
	aj1 = Fn10017(m, 25184640, 6)
	a = m.M
	b = m.StepsLeft
	aj2 = m.G1
	if aj2 == 1 {
		e = gr
		f = E
		g = eq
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
	ra = aj1
	goto xP
xQ:
	*(*int32)(unsafe.Add(a, _consts[28])) = ra
	goto xR
dM:
	m.StepsLeft = b - 1
	aj5 = Fn10025(m, rb)
	a = m.M
	b = m.StepsLeft
	er = aj5
	bQ = F + 44
	es = F + 40
	goto dN
dO:
	m.StepsLeft = b - 1
	aj7 = Fn563(m, E, bQ, es)
	a = m.M
	b = m.StepsLeft
	aj8 = m.G1
	if aj8 == 1 {
		e = er
		f = E
		g = bQ
		h = es
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 90
		goto a
	}
	gs = aj7
	goto dP
dQ:
	AN = bQ
	goto dR
dS:
	AO = aj9
	goto dT
dU:
	akc = m.G1
	if base.B2i32(akc == 0)|base.B2i32(d == 91) != 0 {
		goto xS
	}
xT:
	goto dV
xS:
	gt = 0
	akd = m.G1
	if akd == 2 {
		goto xU
	}
	bR = 1
	gu = 25233955
	md = gt
	AP = gt
	AQ = gt
	rc = gt
xV:
	ako = m.G1
	if ako == 2 {
		goto xW
	}
	gv = gt
xX:
	akv = m.G1
	if akv == 0 {
		goto xY
	}
	rd = AP
	eu = AQ
xZ:
	akz = m.G1
	if akz == 0 {
		goto x0
	}
	me = rd
x1:
	akB = m.G1
	AS = 0
	if base.B2i32(akB == AS)|base.B2i32(gv == AS) != 0 {
		goto x2
	}
	gw = me
x3:
	akE = m.G1
	if akE == 0 {
		goto x4
	}
	gx = rc
x5:
	akG = m.G1
	if base.B2i32(akG == 0)|base.B2i32(gv == 1) != 0 {
		goto x6
	}
	mf = gu
x7:
	akJ = m.G1
	if base.B2i32(akJ == 0)|base.B2i32(gv == 2) != 0 {
		goto x8
	}
	re = bR
x9:
	akM = m.G1
	if base.B2i32(akM == 0)|base.B2i32(gv == 3) != 0 {
		goto ya
	}
S:
	akO = m.G1
	if akO == 0 {
		goto yb
	}
bd:
	akY = m.G1
	if akY == 1 {
		e = er
		f = gs
		g = bQ
		h = es
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 91
		goto a
	}
	goto xT
xU:
	ake = m.G2
	akf = m.G2
	akg = *(*int32)(unsafe.Add(a, uint32(akf)))
	*(*int32)(unsafe.Add(a, uint32(ake))) = akg - 24
	akh = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(akh)))
	aki = *(*int32)(unsafe.Add(a, uint32(et)))
	akj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	akk = *(*int32)(unsafe.Add(a, uint32(et)+12))
	akl = *(*int32)(unsafe.Add(a, uint32(et)+16))
	akm = *(*int32)(unsafe.Add(a, uint32(et)+20))
	akn = *(*int32)(unsafe.Add(a, uint32(et)+4))
	bR = aki
	gu = akn
	md = akj
	AP = akk
	AQ = akl
	rc = akm
	goto xV
M:
	akP = m.G2
	akQ = *(*int32)(unsafe.Add(a, uint32(akP)))
	*(*int32)(unsafe.Add(a, uint32(akQ))) = mk
	akR = m.G2
	akS = m.G2
	akT = *(*int32)(unsafe.Add(a, uint32(akS)))
	*(*int32)(unsafe.Add(a, uint32(akR))) = akT + 4
	akU = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(akU)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = mg
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = mh
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = md
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = mi
	*(*int32)(unsafe.Add(a, uint32(ev)+16)) = eu
	*(*int32)(unsafe.Add(a, uint32(ev)+20)) = mj
	akV = m.G2
	akW = m.G2
	akX = *(*int32)(unsafe.Add(a, uint32(akW)))
	*(*int32)(unsafe.Add(a, uint32(akV))) = akX + 24
	goto bd
xW:
	akp = m.G2
	akq = m.G2
	akr = *(*int32)(unsafe.Add(a, uint32(akq)))
	*(*int32)(unsafe.Add(a, uint32(akp))) = akr - 4
	aks = m.G2
	akt = *(*int32)(unsafe.Add(a, uint32(aks)))
	aku = *(*int32)(unsafe.Add(a, uint32(akt)))
	gv = aku
	goto xX
xY:
	akw = m.G0
	AR = akw - 16
	m.G0 = AR
	m.StepsLeft = b - 1
	akx = Fn11047(m)
	a = m.M
	b = m.StepsLeft
	aky = *(*int32)(unsafe.Add(a, uint32(akx)))
	rd = base.B2i32(aky == 2)
	eu = AR
	goto xZ
x0:
	if rd != 0 {
		goto S
	}
	akA = *(*int32)(unsafe.Add(a, _consts[15]))
	if int32(uint32(akA)>>(uint(bR)%32))&1 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = md
	me = eu + 12
	goto x1
x2:
	m.StepsLeft = b - 1
	akC = Fn11169(m, me)
	a = m.M
	b = m.StepsLeft
	akD = m.G1
	if akD == 1 {
		mg = bR
		mh = gu
		mi = me
		mj = rc
		mk = 0
		goto M
	}
	gw = akC
	goto x3
x4:
	akF = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	gx = akF
	goto x5
x6:
	m.StepsLeft = b - 1
	akH = Fn5097(m, 0, gw, gx, gu, md)
	a = m.M
	b = m.StepsLeft
	AT = 1
	akI = m.G1
	if akI == AT {
		mg = bR
		mh = gu
		mi = gw
		mj = gx
		mk = AT
		goto M
	}
	mf = akH
	goto x7
x8:
	m.StepsLeft = b - 1
	akK = Fn5103(m, bR)
	a = m.M
	b = m.StepsLeft
	akL = m.G1
	if akL == 1 {
		mg = bR
		mh = mf
		mi = gw
		mj = gx
		mk = 2
		goto M
	}
	re = akK
	goto x9
ya:
	m.StepsLeft = b - 1
	Fn5102(m, mf, re)
	a = m.M
	b = m.StepsLeft
	akN = m.G1
	if akN == 1 {
		mg = re
		mh = mf
		mi = gw
		mj = gx
		mk = 3
		goto M
	}
	goto S
yb:
	m.G0 = eu + 16
	goto bd
dW:
	m.StepsLeft = b - 1
	ak0 = Fn6057(m, c, er, gs)
	a = m.M
	b = m.StepsLeft
	ak1 = m.G1
	if ak1 == 1 {
		e = er
		f = gs
		g = bQ
		h = es
		i = ah
		j = c
		k = q
		l = z
		n = r
		o = s
		p = 92
		goto a
	}
	goto dX
dY:
	ml = 0
	ak3 = m.G1
	if ak3 == 2 {
		goto yc
	}
	rf = mu
	AU = ml
	AV = ml
	AW = ml
yd:
	alc = m.G1
	if alc == 2 {
		goto ye
	}
	AX = ml
yf:
	alj = m.G1
	if alj == 0 {
		goto yg
	}
	rj = AU
	rk = AV
	rl = AW
yh:
	alx = m.G1
	A0 = 0
	if base.B2i32(alx == A0)|base.B2i32(AX == A0) != 0 {
		goto yi
	}
yj:
	alz = m.G1
	if alz == 0 {
		goto yk
	}
be:
	alJ = m.G1
	if alJ == 1 {
		e = bS
		f = bT
		g = bU
		h = bV
		i = bW
		j = c
		k = bX
		l = bY
		n = bZ
		o = b0
		p = 93
		goto a
	}
	goto dZ
yc:
	ak4 = m.G2
	ak5 = m.G2
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)))
	*(*int32)(unsafe.Add(a, uint32(ak4))) = ak6 - 16
	ak7 = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ak7)))
	ak8 = *(*int32)(unsafe.Add(a, uint32(mm)))
	ak9 = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	ala = *(*int32)(unsafe.Add(a, uint32(mm)+8))
	alb = *(*int32)(unsafe.Add(a, uint32(mm)+12))
	rf = ak8
	AU = ak9
	AV = alb
	AW = ala
	goto yd
yl:
	alA = m.G2
	alB = *(*int32)(unsafe.Add(a, uint32(alA)))
	*(*int32)(unsafe.Add(a, uint32(alB))) = 0
	alC = m.G2
	alD = m.G2
	alE = *(*int32)(unsafe.Add(a, uint32(alD)))
	*(*int32)(unsafe.Add(a, uint32(alC))) = alE + 4
	alF = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(alF)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = rf
	*(*int32)(unsafe.Add(a, uint32(mo)+4)) = rj
	*(*int32)(unsafe.Add(a, uint32(mo)+8)) = rl
	*(*int32)(unsafe.Add(a, uint32(mo)+12)) = rk
	alG = m.G2
	alH = m.G2
	alI = *(*int32)(unsafe.Add(a, uint32(alH)))
	*(*int32)(unsafe.Add(a, uint32(alG))) = alI + 16
	goto be
ye:
	ald = m.G2
	ale = m.G2
	alf = *(*int32)(unsafe.Add(a, uint32(ale)))
	*(*int32)(unsafe.Add(a, uint32(ald))) = alf - 4
	alg = m.G2
	alh = *(*int32)(unsafe.Add(a, uint32(alg)))
	ali = *(*int32)(unsafe.Add(a, uint32(alh)))
	AX = ali
	goto yf
yg:
	alk = m.G0
	rg = alk - 16
	m.G0 = rg
	gy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(rg)+12)) = gy
	all = *(*int32)(unsafe.Add(a, uint32(gy+8)))
	b1 = all
ym:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if alm != 0 {
		goto yn
	}
yo:
	alo = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	alp = *(*int32)(unsafe.Add(a, uint32(alo)))
	if alp&2147418113 == 1717960705 {
		goto yp
	}
	AY = b1 + 28
	als = *(*int32)(unsafe.Add(a, uint32(gy)))
	alt = *(*int32)(unsafe.Add(a, uint32(gy+4)))
	if uint32(AY) < uint32(als+alt<<2) {
		b1 = AY
		goto ym
	}
	mn = 0
T:
	rj = mn
	rk = gy
	rl = rg
	goto yh
yq:
	rh = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	alu = int32(*(*uint8)(unsafe.Add(a, uint32(rh))))
	if alu&2 != 0 {
		mn = rh
		goto T
	}
	AZ = rh
yr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alv = *(*int32)(unsafe.Add(a, uint32(AZ-4)))
	ri = alv & -4
	alw = int32(*(*uint8)(unsafe.Add(a, uint32(ri))))
	if alw&2 == 0 {
		AZ = ri
		goto yr
	}
	mn = ri
	goto T
yn:
	aln = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if aln != 0 {
		goto yq
	}
	goto yo
yp:
	alq = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	alr = *(*int32)(unsafe.Add(a, uint32(alq+4)))
	mn = alr
	goto T
yi:
	A1 = 1
	m.StepsLeft = b - 1
	Fn10946(m, rk, rj, A1, rf)
	a = m.M
	b = m.StepsLeft
	aly = m.G1
	if aly == A1 {
		goto yl
	}
	goto yj
yk:
	m.G0 = rl + 16
	goto be
d0:
	m.G0 = F + 48
	m.StepsLeft = b
	return c
}
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25338173
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 80709
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25228359
	eE = c - -64
	eF = 11
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2274(m, 11, 25303698, eE)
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
	oA = Fn2725(m, bw, f, eH, 0)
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
	oK = Fn2383(m, be)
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
	oR = Fn2384(m, be)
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
	oV = Fn2385(m, be)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338173
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 80765
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228359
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
	Fn2274(m, 11, 25303698, c)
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
	pe = Fn2733(m, aG, P, cZ, 0)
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
	pq = Fn2383(m, aS)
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
	px = Fn2384(m, aS)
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
	pB = Fn2385(m, aS)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25338173
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 80794
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25228359
	c7 = c + 16
	e1 = 11
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2274(m, 11, 25303698, c7)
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
	pV = Fn2383(m, aR)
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
	p2 = Fn2384(m, aR)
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
	p6 = Fn2385(m, aR)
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
	qh = Fn2383(m, aU)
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
	qo = Fn2384(m, aU)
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
	qs = Fn2385(m, aU)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25338173
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 80828
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25228359
	de = c + 48
	ff = 11
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2274(m, 11, 25303698, de)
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
	qF = Fn2733(m, aN, fg, df, 0)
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
	qN = Fn2383(m, aI)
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
	qU = Fn2384(m, aI)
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
	qY = Fn2385(m, aI)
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
	Fn2345(m, hB)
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
	Fn2345(m, hG)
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
	sj = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	bg = si
	ld = sj
	le = sk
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
	st = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+28)))
	su = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	fu = base.B2i32(st&4 == 0)
	cr = su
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
	sx = Fn2383(m, bg)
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
	sG = Fn2384(m, cs)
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
	sK = Fn2385(m, hO)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25338173
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 80893
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25228359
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
	Fn2274(m, 11, 25303698, dz)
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
	tc = Fn2383(m, aY)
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
	tj = Fn2384(m, aY)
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
	tn = Fn2385(m, aY)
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
	tz = Fn2733(m, aK, bB, d, bC)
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
	tL = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	bj = tK
	mj = tL
	mk = tM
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
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	tW = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	fU = base.B2i32(tV&4 == 0)
	cz = tW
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
	tZ = Fn2383(m, bj)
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
	t8 = Fn2384(m, cA)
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
	uc = Fn2385(m, im)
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
	Fn2345(m, is)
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
	Fn2345(m, f2)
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
	vd = Fn2383(m, bc)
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
	vk = Fn2384(m, bc)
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
	vo = Fn2385(m, bc)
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
	vt = *(*int32)(unsafe.Add(a, _consts[29]))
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
	vA = Fn2733(m, T, bk, f9, bd)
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
	vL = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	bm = vK
	m7 = vL
	m8 = vM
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
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	vW = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	gb = base.B2i32(vV&4 == 0)
	cJ = vW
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
	vZ = Fn2383(m, bm)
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
	v8 = Fn2384(m, cK)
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
	wc = Fn2385(m, iS)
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
	Fn2345(m, iY)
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
	wW = *(*int32)(unsafe.Add(a, _consts[29]))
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
	w2 = Fn2733(m, T, gg, d, bd)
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
	xe = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	bn = xd
	nu = xe
	nv = xf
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
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+28)))
	xp = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	gj = base.B2i32(xo&4 == 0)
	cM = xp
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
	xs = Fn2383(m, bn)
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
	xB = Fn2384(m, cN)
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
	xF = Fn2385(m, i6)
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
	Fn2345(m, jc)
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
	Fn2345(m, gO)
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
	Fn2345(m, jf)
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
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, km, kn, ko, kp, kq, D, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, d int32
	var aj, Z, T, C, fa, fb, fc, bI, aA, fd, av, fe, am, aw, ff, fg int32
	var fh, fi, bJ, fj, U, P, fk, kP, kQ, kR, kS, kT, kU, kV, i, kW int32
	var kX, fl, fm, fn, kY, kZ, dN, k0, k1, k2, k3, k4, b, bK, G, dO int32
	var ae, af, J, ao, aB, aX, dP, k5, k6, dQ, cC, k7, fo, bL, k8, k9 int32
	var la, lb, lc, aC, ld, le, lf, lg, lh, li, lj, aD, dR, cD, bM, fp int32
	var fq, dS, lk, ll, lm, ln, lo, lp, lq, dT, lr, ls, fr, lt, dU, cE int32
	var lu, lv, cF, lw, fs, lx, ly, dV, lz, lA, ft, lB, cG, dW, dX, lC int32
	var lD, fu, lE, lF, lG, fv, fw, fx, fy, fz, lH, lI, lJ, lK, lL, lM int32
	var aE, lN, lO, lP, lQ, lR, fA, lS, cH, lT, bN, lU, lV, lW, lX, lY int32
	var aF, lZ, l5, l6, l7, l8, l9, ma, aG, dY, cI, bO, fB, fC, dZ, mb int32
	var mc, md, me, mf, mg, mh, d0, mi, mj, fD, mk, d1, cJ, ml, mm, cK int32
	var mn, fE, mo, mp, d2, mq, mr, fF, ms, cL, d3, d4, mt, mu, fG, mv int32
	var mw, mx, fH, fI, fJ, fK, fL, my, mz, mA, mB, mC, mD, aH, mE, mF int32
	var mG, fM, mH, fN, mI, fO, aY, cM, mJ, mK, fP, mL, aZ, bP, ax, mM int32
	var fQ, mN, mO, mP, d5, mQ, fR, mR, fS, fT, a0, fU, fV, fW, fX, d6 int32
	var cN, fY, mS, fZ, mT, a1, bQ, mU, f0, mV, f1, mW, mX, d7, mY, f2 int32
	var mZ, f3, f4, bR, f5, f6, f7, f8, f9, ga, gb, m0, d8, m1, gc, m2 int32
	var a2, a3, cO, bS, m3, gd, m4, m5, m6, m7, m8, ge, gf, gg, gh, a4 int32
	var a5, d9, ea, aa, m9, na, bT, h, nb, gi, nc, gj, nd, ne, a6, a7 int32
	var bU, nf, gk, ng, gl, nh, ni, eb, nj, gm, nk, gn, bV, gp, gq, gr int32
	var bW, bX, bY, nl, nm, gs, aI, gt, nn, gu, no, gv, ec, np, aJ, aK int32
	var ed, nq, gw, ee, nr, gx, gy, gz, gA, gB, ef, ns, eg, gC, gD, eh int32
	var gE, gF, gG, gH, gI, f, ap, ay, aL, e, g, nt, nu, cP, nv, nw int32
	var gJ, gK, gL, nx, ei, ag, ah, ny, gM, nz, cQ, bZ, nA, gN, nB, ej int32
	var nC, nD, ek, nE, cR, nF, gO, nG, b0, nH, gP, gQ, a8, el, em, nI int32
	var gR, nJ, cS, a9, b1, nK, gS, nL, nM, nN, en, nO, cT, nP, gT, ba int32
	var gU, gV, gW, gX, nQ, eo, gY, gZ, nR, g0, nS, ep, g1, g2, nT, b2 int32
	var cU, b3, cV, nU, g3, nV, nW, nX, eq, nY, cW, nZ, g4, n0, bb, g5 int32
	var g6, g7, g8, g9, b4, n1, ha, n2, cX, cY, n3, hb, n4, n5, n6, er int32
	var n7, cZ, n8, hc, hd, bc, aq, c0, es, he, aM, hf, n9, hg, oa, b5 int32
	var c1, ob, hh, oc, od, oe, et, of, c2, og, hi, bd, hj, hk, hl, hm int32
	var hn, c3, oh, ho, eu, aN, c4, oi, hp, oj, be, b6, ok, hq, ol, hr int32
	var om, on, ev, oo, hs, op, ht, hu, bf, hv, hw, hx, hy, oq, hz, hA int32
	var or, hB, os, ot, b7, c5, bg, b8, ou, hC, ov, ow, ox, ew, oy, ex int32
	var oz, hD, hE, b9, hF, hG, hH, c6, c7, c8, c9, oA, hI, ey, ca, da int32
	var F, cb, K, oB, db, I, oC, hJ, hK, hL, dc, bh, hM, hN, oD, dd int32
	var oE, oF, oG, ez, cc, hO, hP, hQ, hR, hS, eA, hT, hU, oH, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cd, ce, cf, h9 int32
	var ia, ib, ic, id, oI, eB, ie, ig, oJ, de, bi, bj, cg, ch, oK, ih int32
	var oL, oM, oN, eC, oO, df, oP, ii, bk, ij, ik, il, eD, oQ, im, in int32
	var eE, dg, io, ip, iq, ir, is, it, V, aO, W, X, Q, R, S, oR int32
	var az, oS, iu, oT, ci, bl, oU, iv, oV, oW, oX, eF, oY, iw, oZ, ix int32
	var iy, bm, iz, iA, iB, iC, dh, iD, o0, iE, o1, cj, bn, o2, iF, o3 int32
	var o4, o5, eG, o6, iG, o7, iH, iI, bo, iJ, iK, iL, iM, iN, di, iO int32
	var o8, iP, o9, ck, bp, pa, iQ, pb, pc, pd, eH, pe, iR, pf, iS, iT int32
	var bq, iU, iV, iW, iX, dj, iY, pg, cl, ph, pi, iZ, pj, i0, aP, eI int32
	var pk, pl, dk, pm, pn, po, i1, pp, i2, pq, cm, br, pr, i3, ps, eJ int32
	var pt, pu, pv, pw, px, aQ, py, pz, pA, pB, pC, pD, pE, ar, dl, dm int32
	var dn, do, eK, i4, pF, pG, pH, pI, pJ, pK, pL, i5, pM, pN, i6, pO int32
	var dp, i7, i8, pP, i9, pQ, pR, eL, pS, dq, pT, pU, aR, eM, eN, pV int32
	var pW, pX, pY, ja, pZ, p0, p1, p2, p3, p4, p5, aS, p6, p7, p8, jb int32
	var p9, eO, qa, jc, qb, jd, bs, je, eP, jf, qc, jg, jh, qd, ji, jj int32
	var qe, jk, jl, jm, qf, as, cn, bt, ak, co, al, qg, jn, qh, qi, qj int32
	var eQ, qk, jo, ql, jp, bu, jq, jr, js, jt, qm, qn, qo, dr, ab, an int32
	var qp, bv, qq, ju, qr, qs, qt, eR, qu, ds, qv, qw, bw, cp, jv, qx int32
	var qy, bx, jw, qz, eS, qA, qB, qC, qD, qE, aT, qF, qG, qH, qI, qJ int32
	var qK, qL, at, dt, du, dv, dw, eT, jx, qM, qN, qO, qP, qQ, qR, qS int32
	var jy, qT, qU, jz, qV, dx, jA, jB, qW, jC, qX, qY, eU, qZ, dy, q0 int32
	var q1, aU, eV, eW, q2, q3, q4, q5, jD, q6, q7, q8, q9, ra, rb, rc int32
	var aV, rd, re, rf, jE, rg, eX, rh, dz, ri, rj, by, jF, eY, cq, jG int32
	var cr, cs, rk, rl, jH, rm, ct, bz, bA, rn, jI, ro, rp, rq, eZ, rr int32
	var dA, rs, rt, bB, jJ, jK, bC, dB, jL, dC, dD, ru, rv, rw, jM, rx int32
	var dE, bD, jN, jO, ry, jP, rz, rA, e0, rB, dF, rC, rD, cu, jQ, ac int32
	var L, Y, ad, N, O, rE, e1, rF, rG, e2, rH, e3, rI, jR, e4, rJ int32
	var rK, cv, bE, cw, rL, jS, rM, rN, rO, rP, rQ, jT, jU, jV, jW, jX int32
	var jY, rR, jZ, rS, rT, rU, dG, au, aW, ai, rV, cx, rW, j0, rX, rY int32
	var rZ, e5, r0, j1, r1, j2, bF, j3, j4, r2, r3, cy, j5, r4, r5, r6 int32
	var e6, r7, j6, r8, j7, bG, j8, j9, ka, dH, dI, r9, kb, dJ, cz, sa int32
	var kc, sb, cA, bH, sc, kd, sd, ke, se, sf, e7, sg, kf, sh, kg, cB int32
	var kh, ki, dK, e8, si, sj, e9, sk, sl, dL, dM, kj, kk, sm, sn, so int32
	var sp, sq, sr, ss, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, st, su, sv, sw, sx, sy, E, sz, sA, sB int32
	var kl int64
	_, _ = lD, mu
	H = 0
	km = m.G1
	if km == 2 {
		goto v
	}
	d = l0
	aj = l1
	Z = l2
	T = l3
	C = l4
	fa = H
	fb = H
	fc = H
	bI = H
	aA = H
	fd = H
	av = H
	fe = H
	am = H
	aw = H
	ff = H
	fg = H
	fh = H
	fi = H
	bJ = H
	fj = H
	U = H
	P = H
	fk = H
w:
	kP = m.G1
	if kP == 2 {
		goto x
	}
	i = H
y:
	kW = m.G1
	if kW == 0 {
		goto z
	}
	b = fa
	bK = fb
	G = fc
	dO = fd
	ae = fe
	af = ff
	J = fg
	ao = fh
	aB = fi
	aX = fj
	dP = fk
A:
	k5 = m.G1
	if k5 == 0 {
		goto B
	}
	cC = dO
C:
	k7 = m.G1
	fo = 0
	if base.B2i32(k7 == fo)|base.B2i32(i == fo) != 0 {
		goto D
	}
E:
	lR = m.G1
	if lR == 0 {
		fN = cC
		goto F
	}
	fA = cC
G:
	lS = m.G1
	if lS == 0 {
		goto H
	}
	cH = fA
I:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	fN = cH
F:
	mI = m.G1
	if mI == 0 {
		goto L
	}
	aY = bK
	cM = fN
M:
	mJ = m.G1
	if mJ == 0 {
		goto N
	}
	aZ = bI
	bP = cM
	ax = bJ
O:
	mM = m.G1
	if bP != 0 {
		goto P
	}
	fQ = 1
Q:
	if fQ != 0 {
		goto R
	}
	fR = bP
S:
	mR = m.G1
	if mR == 0 {
		goto T
	}
	fV = aZ
	fW = aA
	fX = fR
U:
	d6 = fV
	cN = fW
	fY = fX
V:
	mS = m.G1
	if mS == 0 {
		goto W
	}
	a1 = aY
	bQ = fY
X:
	mU = m.G1
	if bQ != 0 {
		goto Y
	}
	f0 = 1
Z:
	if f0 != 0 {
		goto aa
	}
	f2 = bQ
ab:
	mZ = m.G1
	if mZ == 0 {
		goto ac
	}
	f6 = a1
	f7 = cN
	f8 = f2
ad:
	f9 = f6
	ga = f7
	gb = f8
ae:
	m0 = m.G1
	if m0 == 0 {
		goto af
	}
	a2 = f9
	a3 = d6
	cO = ga
	bS = gb
ag:
	m3 = m.G1
	if bS != 0 {
		goto ah
	}
	gd = 1
ai:
	if gd != 0 {
		goto aj
	}
ak:
	m7 = m.G1
	if m7 == 0 {
		goto al
	}
	gg = cO
	gh = bS
am:
	a4 = a2
	a5 = a3
	d9 = gg
	ea = gh
	aa = ax
j:
	m9 = m.G1
	if m9 == 0 {
		goto an
	}
	bT = d9
	h = ea
ao:
	nb = m.G1
	if nb == 0 {
		goto ap
	}
	a6 = a4
	a7 = a5
	bU = bT
aq:
	nf = m.G1
	if bU != 0 {
		goto ar
	}
	gk = 1
as:
	if gk != 0 {
		goto at
	}
	gm = bU
au:
	nk = m.G1
	if nk == 0 {
		goto av
	}
	gq = a7
	gr = gm
aw:
	bW = a6
	bX = gq
	bY = gr
e:
	nl = m.G1
	if nl == 0 {
		goto ax
	}
	gs = bW
	aI = bX
	gt = bY
ay:
	nn = m.G1
	if nn == 0 {
		goto az
	}
	gF = gs
	gG = gt
	gH = av
	gI = aw
aA:
	f = T
	ap = gF
	ay = aI
	aL = gG
	e = gH
	g = gI
d:
	nt = m.G1
	if nt == 0 {
		goto aB
	}
	cP = aL
aC:
	nv = m.G1
	if nv == 0 {
		goto aD
	}
	ei = aj
	ag = ay
	ah = cP
aE:
	ny = m.G1
	if ny == 0 {
		goto aF
	}
	cQ = ei
	bZ = ap
aG:
	nA = m.G1
	if bZ != 0 {
		goto aH
	}
	gN = 1
aI:
	if gN != 0 {
		goto aJ
	}
	cR = cQ
aK:
	nF = m.G1
	if nF == 0 {
		goto aL
	}
	gP = bZ
	gQ = ae
aM:
	a8 = cR
	el = gP
	em = gQ
k:
	nI = m.G1
	if nI == 0 {
		goto aN
	}
	cS = el
	a9 = em
	b1 = am
aO:
	nK = m.G1
	if b1 != 0 {
		goto aP
	}
	gS = 1
aQ:
	if gS != 0 {
		goto aR
	}
	cT = cS
aS:
	nP = m.G1
	if nP == 0 {
		goto aT
	}
	gU = cT
	gV = b1
aU:
	gW = gU
	gX = gV
aV:
	nQ = m.G1
	if nQ == 0 {
		goto aW
	}
	b2 = a8
	cU = gW
	b3 = a9
	cV = gX
aX:
	nU = m.G1
	if b2 != 0 {
		goto aY
	}
	g3 = 1
aZ:
	if g3 != 0 {
		goto a0
	}
	cW = cV
a1:
	nZ = m.G1
	if nZ == 0 {
		goto a2
	}
	g6 = b2
	g7 = cU
a3:
	g8 = g6
	g9 = g7
	b4 = cW
a4:
	n1 = m.G1
	if n1 == 0 {
		goto a5
	}
	cX = g8
	cY = g9
a6:
	n3 = m.G1
	if cY != 0 {
		goto a7
	}
	hb = 1
a8:
	if hb != 0 {
		goto a9
	}
	cZ = cX
ba:
	n8 = m.G1
	if n8 == 0 {
		goto bb
	}
	aq = cZ
	c0 = cY
	es = ag
	he = ah
	aM = b3
	hf = b4
bc:
	n9 = m.G1
	if n9 == 0 {
		goto bd
	}
	b5 = he
	c1 = hf
be:
	ob = m.G1
	if b5 != 0 {
		goto bf
	}
	hh = 1
bg:
	if hh != 0 {
		goto bh
	}
	c2 = c1
bi:
	og = m.G1
	if og == 0 {
		goto bj
	}
	hk = c0
	hl = b5
bk:
	hm = hk
	hn = hl
	c3 = c2
bl:
	oh = m.G1
	if oh == 0 {
		goto bm
	}
	eu = hm
	aN = es
	c4 = hn
bn:
	oi = m.G1
	if oi == 0 {
		goto bo
	}
	be = eu
	b6 = c4
bp:
	ok = m.G1
	if b6 != 0 {
		goto bq
	}
	hq = 1
br:
	if hq != 0 {
		goto bs
	}
	hs = b6
bt:
	op = m.G1
	if op == 0 {
		goto bu
	}
	hv = be
	hw = hs
bv:
	hx = hv
	hy = hw
bw:
	oq = m.G1
	if oq == 0 {
		goto bx
	}
	b7 = aq
	c5 = hx
	bg = aN
	b8 = hy
by:
	ou = m.G1
	if b8 != 0 {
		goto bz
	}
	hC = 1
bA:
	if hC != 0 {
		goto bB
	}
	ex = b7
bC:
	oz = m.G1
	if oz == 0 {
		goto bD
	}
	hF = c5
	hG = bg
	hH = b8
bE:
	c6 = ex
	c7 = hF
	c8 = hG
	c9 = hH
f:
	oA = m.G1
	if oA != 0 {
		goto bF
	}
	hI = h
bG:
	ey = c6
	ca = c7
	da = c8
	F = hI
	cb = aM
	K = c3
l:
	oB = m.G1
	if oB == 0 {
		goto bH
	}
	db = ey
	I = U
bI:
	oC = m.G1
	if oC == 0 {
		goto bJ
	}
	h3 = db
	h4 = ca
	h5 = G
	h6 = da
	h7 = cb
	h8 = aa
bK:
	cd = h3
	ce = h4
	cf = h5
	h9 = h6
	ia = h7
	ib = J
	ic = h8
	id = P
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oI = m.G1
	if oI == 0 {
		goto bM
	}
	de = h9
	bi = ia
	bj = ib
	cg = ic
	ch = id
bN:
	oK = m.G1
	if ch != 0 {
		goto bO
	}
	ih = 1
bP:
	if ih != 0 {
		goto bQ
	}
	df = de
bR:
	oP = m.G1
	if oP == 0 {
		goto bS
	}
	ij = df
	ik = ch
bT:
	il = ij
	eD = ik
bU:
	oQ = m.G1
	if oQ == 0 {
		goto bV
	}
	ip = cd
	iq = ce
	ir = cf
	is = il
bW:
	it = ip
	V = iq
	aO = ir
	W = is
	X = bi
	Q = bj
	R = cg
	S = eD
bX:
	oR = m.G1
	if oR != 0 {
		goto bY
	}
	az = aX - 7
bZ:
	oS = m.G1
	if oS == 0 {
		goto b0
	}
	ci = az
	bl = aO
b1:
	oU = m.G1
	if ci != 0 {
		goto b2
	}
	iv = 1
b3:
	if iv != 0 {
		goto b4
	}
	iw = ci
b5:
	oZ = m.G1
	if oZ == 0 {
		goto b6
	}
	iz = iw
	iA = C
	iB = bl
b7:
	iC = iz
	dh = iA
	iD = iB
b8:
	o0 = m.G1
	if o0 == 0 {
		goto b9
	}
	cj = iC
	bn = iD
ca:
	o2 = m.G1
	if cj != 0 {
		goto cb
	}
	iF = 1
cc:
	if iF != 0 {
		goto cd
	}
	iG = cj
ce:
	o7 = m.G1
	if o7 == 0 {
		goto cf
	}
	iK = iG
	iL = dh
	iM = bn
cg:
	iN = iK
	di = iL
	iO = iM
ch:
	o8 = m.G1
	if o8 == 0 {
		goto ci
	}
	ck = iN
	bp = iO
cj:
	pa = m.G1
	if ck != 0 {
		goto ck
	}
	iQ = 1
cl:
	if iQ != 0 {
		goto cm
	}
	iR = ck
cn:
	pf = m.G1
	if pf == 0 {
		goto co
	}
	iU = iR
	iV = di
	iW = bp
cp:
	iX = iU
	dj = iV
	iY = iW
cq:
	pg = m.G1
	if pg == 0 {
		goto cr
	}
	i0 = iX
	aP = dj
	eI = iY
cs:
	pk = m.G1
	if pk == 0 {
		goto ct
	}
	dk = i0
cu:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(i == 17) != 0 {
		goto cv
	}
	i1 = dk
cw:
	pp = m.G1
	if pp == 0 {
		goto cx
	}
	cm = i1
	br = eI
cy:
	pr = m.G1
	if cm != 0 {
		goto cz
	}
	i3 = 1
cA:
	if i3 != 0 {
		goto cB
	}
	jc = cm
cC:
	qb = m.G1
	if qb == 0 {
		goto cD
	}
	je = jc
	eP = aP
	jf = br
cE:
	qc = m.G1
	if qc == 0 {
		goto cF
	}
	as = je
	cn = eP
	bt = V
	ak = jf
	co = W
	al = X
cG:
	qg = m.G1
	if cn != 0 {
		goto cH
	}
	jn = 1
cI:
	if jn != 0 {
		goto cJ
	}
	jo = cn
cK:
	ql = m.G1
	if ql == 0 {
		goto cL
	}
	jq = jo
	jr = bt
cM:
	js = jq
	jt = jr
cN:
	qm = m.G1
	if qm == 0 {
		goto cO
	}
	dr = js
	ab = jt
	an = co
cP:
	qp = m.G1
	if qp == 0 {
		goto cQ
	}
	bv = dr
cR:
	qq = m.G1
	if bv != 0 {
		goto cS
	}
	ju = 1
cT:
	if ju != 0 {
		goto cU
	}
	ds = as
cV:
	qv = m.G1
	if qv == 0 {
		goto cW
	}
	cp = ds
	jv = bv
cX:
	qx = m.G1
	qy = m.G1
	if qy != 0 {
		goto cY
	}
	bx = base.B2i32(ab < an)
cZ:
	if bx != 0 {
		goto c0
	}
	jw = 1
c1:
	if jw != 0 {
		goto c2
	}
	dz = cp
c3:
	ri = m.G1
	if ri == 0 {
		goto c4
	}
	jF = dz
	eY = bx
	cq = ab
	jG = ak
	cr = an
	cs = al
c5:
	rk = m.G1
	if rk == 0 {
		goto c6
	}
	ct = jF
	bz = eY
	bA = jG
c7:
	rn = m.G1
	if bz != 0 {
		goto c8
	}
	jI = 1
c9:
	if jI != 0 {
		goto da
	}
	dA = ct
db:
	rs = m.G1
	if rs == 0 {
		goto dc
	}
	jK = dA
	bC = bz
	dB = cq
	jL = bA
	dC = cr
	dD = cs
dd:
	ru = m.G1
	rv = m.G1
	if rv != 0 {
		goto de
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dE = jM
	bD = rw
	jN = base.B2i32(jM < rx)
df:
	if jN != 0 {
		goto dg
	}
	jO = 1
dh:
	if jO != 0 {
		goto di
	}
	dF = dE
dj:
	rC = m.G1
	if rC == 0 {
		goto dk
	}
	jQ = dF
dl:
	ac = jQ
	L = bC
	Y = dB
	ad = bD
	N = dC
	O = dD
b:
	rE = m.G1
	if rE == 0 {
		goto dm
	}
	cv = d
	bE = ac
	cw = ad
dn:
	rL = m.G1
	if cv != 0 {
		goto do
	}
	jS = 1
dp:
	if jS != 0 {
		goto dq
	}
dr:
	rP = m.G1
	if rP == 0 {
		goto ds
	}
	jV = cv
	jW = bE
dt:
	jX = jV
	jY = jW
du:
	rR = m.G1
	if rR == 0 {
		goto dv
	}
	dG = jX
	au = jY
	aW = Y
	ai = cw
dw:
	rV = m.G1
	if rV == 0 {
		goto dx
	}
	cx = dG
dy:
	rW = m.G1
	if cx != 0 {
		goto dz
	}
	j0 = 1
dA:
	if j0 != 0 {
		goto dB
	}
	j1 = cx
dC:
	r1 = m.G1
	if r1 == 0 {
		goto dD
	}
	j4 = j1
dE:
	r2 = m.G1
	r3 = m.G1
	if r3 != 0 {
		goto dF
	}
	cy = base.B2i32(ai < aW)
dG:
	if cy != 0 {
		goto dH
	}
	j5 = 1
dI:
	if j5 != 0 {
		goto dJ
	}
	j6 = cy
dK:
	r8 = m.G1
	if r8 == 0 {
		goto dL
	}
	j9 = j6
	ka = ai
dM:
	dH = j9
	dI = ka
g:
	r9 = m.G1
	if r9 == 0 {
		goto dN
	}
	dJ = dH
	cz = dI
dO:
	sa = m.G1
	if sa == 0 {
		goto dP
	}
	cA = dJ
	bH = au
dQ:
	sc = m.G1
	if cA != 0 {
		goto dR
	}
	kd = 1
dS:
	if kd != 0 {
		goto dT
	}
	kf = cA
dU:
	sh = m.G1
	if sh == 0 {
		goto dV
	}
	kh = kf
	ki = bH
dW:
	dK = kh
	e8 = ki
m:
	si = m.G1
	sj = m.G1
	if sj != 0 {
		goto dX
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(e9)+64))
	sl = *(*int32)(unsafe.Add(a, uint32(e9)+68))
	dL = ao ^ -1
	dM = e9
	kj = base.B2i32(0 <= sk+sl)
dY:
	if kj != 0 {
		goto dZ
	}
	kk = 1
d0:
	if kk != 0 {
		goto d1
	}
d2:
	sp = m.G1
	if sp == 0 {
		goto d3
	}
n:
	ss = m.G1
	if ss == 0 {
		goto d4
	}
d5:
	m.StepsLeft = c
	return
v:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 96
	kq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(D)))
	ks = *(*int32)(unsafe.Add(a, uint32(D)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kv = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(D)+24))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ky = *(*int32)(unsafe.Add(a, uint32(D)+32))
	kz = *(*int32)(unsafe.Add(a, uint32(D)+36))
	kA = *(*int32)(unsafe.Add(a, uint32(D)+40))
	kB = *(*int32)(unsafe.Add(a, uint32(D)+44))
	kC = *(*int32)(unsafe.Add(a, uint32(D)+48))
	kD = *(*int32)(unsafe.Add(a, uint32(D)+52))
	kE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	kF = *(*int32)(unsafe.Add(a, uint32(D)+60))
	kG = *(*int32)(unsafe.Add(a, uint32(D)+64))
	kH = *(*int32)(unsafe.Add(a, uint32(D)+68))
	kI = *(*int32)(unsafe.Add(a, uint32(D)+72))
	kJ = *(*int32)(unsafe.Add(a, uint32(D)+76))
	kK = *(*int32)(unsafe.Add(a, uint32(D)+80))
	kL = *(*int32)(unsafe.Add(a, uint32(D)+84))
	kM = *(*int32)(unsafe.Add(a, uint32(D)+88))
	kN = *(*int32)(unsafe.Add(a, uint32(D)+92))
	kO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = kr
	aj = kO
	Z = ks
	T = kt
	C = ku
	fa = kv
	fb = kw
	fc = kx
	bI = ky
	aA = kz
	fd = kA
	av = kB
	fe = kC
	am = kD
	aw = kE
	ff = kF
	fg = kG
	fh = kH
	fi = kI
	bJ = kJ
	fj = kK
	U = kL
	P = kM
	fk = kN
	goto w
a:
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(su))) = B
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 4
	sy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = aX
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+92)) = dP
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB + 96
	m.StepsLeft = c
	return
x:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	i = kV
	goto y
z:
	kX = m.G0
	fl = kX - 32
	m.G0 = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	fn = fm - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fn
	kY = *(*int32)(unsafe.Add(a, uint32(Z)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	k3 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = k4
	bK = dN
	G = kZ - dN
	dO = base.B2i32(dN == 0)
	ae = fn
	af = k1
	J = k0
	ao = k3
	aB = fl
	aX = k2
	dP = fm
	goto A
B:
	if dO == 0 {
		goto d6
	}
d7:
	if bK != 0 {
		goto d8
	}
	dQ = 25404842
d9:
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ
	cC = dQ
	goto C
d6:
	k6 = base.B2i32(G != 1)
	if G != 1 {
		fA = k6
		goto G
	}
	goto d7
d8:
	dQ = 25379550
	goto d9
D:
	bL = 0
	k8 = m.G1
	if k8 == 2 {
		goto ea
	}
	aD = d
	dR = bL
	cD = 25304768
	bM = aB
	fp = bL
	fq = bL
	dS = bL
eb:
	lk = m.G1
	if lk == 2 {
		goto ec
	}
	dT = bL
ed:
	lr = m.G1
	if lr == 0 {
		goto ee
	}
	dU = fp
	cE = fq
ef:
	lu = m.G1
	if lu == 0 {
		goto eg
	}
	cF = dU
eh:
	lw = m.G1
	fs = 0
	if base.B2i32(lw == fs)|base.B2i32(dT == fs) != 0 {
		goto ei
	}
	dV = bM
ej:
	lz = m.G1
	if lz == 0 {
		goto ek
	}
	cG = cD
	dW = cF
	dX = dS
el:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(dT == 1) != 0 {
		goto em
	}
en:
	lF = m.G1
	if lF == 0 {
		goto eo
	}
h:
	lG = m.G1
	if lG == 0 {
		goto ep
	}
o:
	lQ = m.G1
	if lQ == 1 {
		j = d
		k = aj
		l = T
		n = C
		o = bK
		p = G
		q = bI
		r = aA
		s = cC
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = bJ
		z = U
		A = P
		B = 0
		goto a
	}
	goto E
ea:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 28
	lc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aC)))
	le = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	li = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	lj = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = ld
	dR = lj
	cD = le
	bM = lf
	fp = lg
	fq = lh
	dS = li
	goto eb
p:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = fz
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = fy
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 28
	goto o
ec:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	dT = lq
	goto ed
ee:
	ls = m.G0
	fr = ls - 16
	m.G0 = fr
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+241)))
	dU = base.B2i32(lt != 2)
	cE = fr
	goto ef
eg:
	if dU != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = bM
	lv = *(*int32)(unsafe.Add(a, uint32(aD)))
	cF = lv
	goto eh
ei:
	m.StepsLeft = c - 1
	lx = Fn2370(m, cF, cD, bM)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		fv = cD
		fw = bM
		fx = cF
		fy = dS
		fz = 0
		goto p
	}
	dV = lx
	goto ej
ek:
	lA = *(*int32)(unsafe.Add(a, uint32(aD)+252))
	ft = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(ft)+108))
	cG = lB
	dW = ft
	dX = lA
	goto el
em:
	m.StepsLeft = c - 1
	lD = Fn3086(m, dW, 192, cG, dX, 0, dV, -7)
	a = m.M
	c = m.StepsLeft
	fu = 1
	lE = m.G1
	if lE == fu {
		fv = cG
		fw = dV
		fx = dW
		fy = dX
		fz = fu
		goto p
	}
	goto en
eo:
	if dR == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+252)) = cG
	goto h
ep:
	m.G0 = cE + 16
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = G
	cH = aB + 16
	goto I
J:
	bN = 0
	lU = m.G1
	if lU == 2 {
		goto eq
	}
	aG = d
	dY = bN
	cI = 25304799
	bO = cH
	fB = bN
	fC = bN
	dZ = bN
er:
	mb = m.G1
	if mb == 2 {
		goto es
	}
	d0 = bN
et:
	mi = m.G1
	if mi == 0 {
		goto eu
	}
	d1 = fB
	cJ = fC
ev:
	ml = m.G1
	if ml == 0 {
		goto ew
	}
	cK = d1
ex:
	mn = m.G1
	fE = 0
	if base.B2i32(mn == fE)|base.B2i32(d0 == fE) != 0 {
		goto ey
	}
	d2 = bO
ez:
	mq = m.G1
	if mq == 0 {
		goto eA
	}
	cL = cI
	d3 = cK
	d4 = dZ
eB:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d0 == 1) != 0 {
		goto eC
	}
eD:
	mw = m.G1
	if mw == 0 {
		goto eE
	}
i:
	mx = m.G1
	if mx == 0 {
		goto eF
	}
q:
	fM = 1
	mH = m.G1
	if mH == fM {
		j = d
		k = aj
		l = T
		n = C
		o = bK
		p = G
		q = bI
		r = aA
		s = cH
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = bJ
		z = U
		A = P
		B = fM
		goto a
	}
	goto K
eq:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 28
	lY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	l5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	l7 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	l9 = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = lZ
	dY = ma
	cI = l5
	bO = l6
	fB = l7
	fC = l8
	dZ = l9
	goto er
r:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = fL
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = fK
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 28
	goto q
es:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	d0 = mh
	goto et
eu:
	mj = m.G0
	fD = mj - 16
	m.G0 = fD
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+241)))
	d1 = base.B2i32(mk != 2)
	cJ = fD
	goto ev
ew:
	if d1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bO
	mm = *(*int32)(unsafe.Add(a, uint32(aG)))
	cK = mm
	goto ex
ey:
	m.StepsLeft = c - 1
	mo = Fn2370(m, cK, cI, bO)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		fH = cI
		fI = bO
		fJ = cK
		fK = dZ
		fL = 0
		goto r
	}
	d2 = mo
	goto ez
eA:
	mr = *(*int32)(unsafe.Add(a, uint32(aG)+252))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(fF)+108))
	cL = ms
	d3 = fF
	d4 = mr
	goto eB
eC:
	m.StepsLeft = c - 1
	mu = Fn3086(m, d3, 192, cL, d4, 0, d2, -7)
	a = m.M
	c = m.StepsLeft
	fG = 1
	mv = m.G1
	if mv == fG {
		fH = cL
		fI = d2
		fJ = d3
		fK = d4
		fL = fG
		goto r
	}
	goto eD
eE:
	if dY == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+252)) = cL
	goto i
eF:
	m.G0 = cJ + 16
	goto q
L:
	fO = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aY = fO
	cM = base.B2i32(fO == 0)
	goto M
N:
	if cM != 0 {
		a4 = aY
		a5 = bI
		d9 = aA
		ea = cM
		aa = bJ
		goto j
	}
	mK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aZ = fP
	bP = base.B2i32(fP < mL)
	ax = mK
	goto O
P:
	fQ = mM
	goto Q
R:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(i == 2) != 0 {
		goto eG
	}
	d5 = bP
eH:
	mQ = m.G1
	if mQ == 0 {
		d6 = aZ
		cN = aA
		fY = d5
		goto V
	}
	fR = d5
	goto S
eG:
	m.StepsLeft = c - 1
	mO = Fn2523(m, b, 10, ax, aY, 0)
	a = m.M
	c = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		j = d
		k = aj
		l = T
		n = C
		o = aY
		p = G
		q = aZ
		r = aA
		s = bP
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = ax
		z = U
		A = P
		B = 2
		goto a
	}
	d5 = mO
	goto eH
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	fS = aZ * 20
	fT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = fS + fT
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = fU
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a0))) = 10
	fV = a0
	fW = fS
	fX = fT
	goto U
W:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = fZ
	bQ = base.B2i32(fZ < mT)
	goto X
Y:
	f0 = mU
	goto Z
aa:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(i == 3) != 0 {
		goto eI
	}
	d7 = bQ
eJ:
	mY = m.G1
	if mY == 0 {
		f9 = a1
		ga = cN
		gb = d7
		goto ae
	}
	f2 = d7
	goto ab
eI:
	f1 = 0
	m.StepsLeft = c - 1
	mW = Fn2523(m, b, 9, f1, ao, f1)
	a = m.M
	c = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		j = d
		k = aj
		l = T
		n = C
		o = a1
		p = G
		q = d6
		r = cN
		s = bQ
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = ax
		z = U
		A = P
		B = 3
		goto a
	}
	d7 = mW
	goto eJ
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	f3 = a1 * 20
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = f3 + f4
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(bR))) = 9
	f6 = bR
	f7 = f3
	f8 = f4
	goto ad
af:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(d8)+68))
	m2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	a2 = d8
	a3 = m2 ^ -1
	cO = gc
	bS = base.B2i32(0 <= m1+gc)
	goto ag
ah:
	gd = m3
	goto ai
aj:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(i == 4) != 0 {
		goto eK
	}
eL:
	m6 = m.G1
	if m6 == 0 {
		a4 = a2
		a5 = a3
		d9 = cO
		ea = bS
		aa = ax
		goto j
	}
	goto ak
eK:
	m.StepsLeft = c - 1
	Fn3276(m, a2, b, a3)
	a = m.M
	c = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		j = d
		k = aj
		l = T
		n = C
		o = a2
		p = G
		q = a3
		r = cO
		s = bS
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = ax
		z = U
		A = P
		B = 4
		goto a
	}
	goto eL
al:
	m8 = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	ge = m8 + a3<<2
	gf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	gg = gf
	gh = ge
	goto am
an:
	na = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bT = aX - 7
	h = na
	goto ao
ap:
	switch bT {
	case 0, 4:
		bW = a4
		bX = a5
		bY = bT
		goto e
	case 1:
	default:
		gs = a4
		aI = a5
		gt = bT
		goto ay
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	nc = base.B2i32(gi == 0)
	if gi == 0 {
		bW = a4
		bX = a5
		bY = nc
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ne = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a6 = ne
	a7 = gj
	bU = base.B2i32(gj < nd)
	goto aq
ar:
	gk = nf
	goto as
at:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(i == 5) != 0 {
		goto eM
	}
	eb = bU
eN:
	nj = m.G1
	if nj == 0 {
		bW = a6
		bX = a7
		bY = eb
		goto e
	}
	gm = eb
	goto au
eM:
	gl = 0
	m.StepsLeft = c - 1
	nh = Fn2523(m, b, 76, gl, a6, gl)
	a = m.M
	c = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		j = d
		k = aj
		l = T
		n = C
		o = a6
		p = G
		q = a7
		r = bU
		s = h
		t = av
		u = ae
		v = am
		w = aw
		x = J
		y = aa
		z = U
		A = P
		B = 5
		goto a
	}
	eb = nh
	goto eN
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7 + 1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = gn + a7*20
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = gp
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(bV))) = 76
	gq = bV
	gr = gn
	goto aw
ax:
	nm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = T
	ap = bW
	ay = bX
	aL = bY
	e = nm
	g = 0
	goto d
az:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if gu == 0 {
		goto eO
	}
	ec = gu - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ec)
	np = *(*int32)(unsafe.Add(a, uint32(ec&255<<2+d)+132))
	aJ = ec
	aK = np
eP:
	ed = aX - 10
	switch ed {
	case 0, 2:
		goto eQ
	default:
	}
	gx = base.B2i32(T != 1)
	if gx == 0 {
		goto eR
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if T <= eg {
		goto eS
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gE = eh + T
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gE
	gF = eh
	gG = gE
	gH = eh + 1
	gI = aK
	goto aA
eO:
	no = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gv = no + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gv
	aJ = 0
	aK = gv
	goto eP
eQ:
	if aJ&255 != 0 {
		ee = aJ - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ee)
		nr = *(*int32)(unsafe.Add(a, uint32(ee&255<<2+d)+132))
		f = 0
		ap = ee
		ay = aI
		aL = ed
		e = nr
		g = aK
		goto d
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gw = nq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gw
	f = 0
	ap = aJ
	ay = aI
	aL = ed
	e = gw
	g = aK
	goto d
eR:
	if aJ&255 != 0 {
		gB = 1
		ef = aJ - gB
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ef)
		ns = *(*int32)(unsafe.Add(a, uint32(ef&255<<2+d)+132))
		f = gB
		ap = ef
		ay = aI
		aL = gx
		e = ns
		g = aK
		goto d
	}
	gy = 1
	gz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gA = gz + gy
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gA
	f = gy
	ap = aJ
	ay = aI
	aL = gz
	e = gA
	g = aK
	goto d
eS:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eg - T
	gC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gD = gC + T
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gD
	f = T
	ap = eg
	ay = aI
	aL = gD
	e = gC
	g = aK
	goto d
aB:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+32)))
	cP = base.B2i32(nu&1 == 0)
	goto aC
aD:
	if cP != 0 {
		aq = aj
		c0 = ap
		es = ay
		he = cP
		aM = ae
		hf = am
		goto bc
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gJ = 1
	gK = nw + gJ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = gL + gJ
	nx = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ei = nx
	ag = gK
	ah = gL
	goto aE
aF:
	if ei != 0 {
		gM = *(*int32)(unsafe.Add(a, uint32(b)+108))
		nz = *(*int32)(unsafe.Add(a, uint32(b)+112))
		cQ = gM
		bZ = base.B2i32(gM < nz)
		goto aG
	}
	a8 = 0
	el = ap
	em = ae
	goto k
aH:
	gN = nA
	goto aI
aJ:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(i == 6) != 0 {
		goto eT
	}
	ek = cQ
eU:
	nE = m.G1
	if nE == 0 {
		a8 = ek
		el = bZ
		em = ae
		goto k
	}
	cR = ek
	goto aK
eT:
	ej = 0
	m.StepsLeft = c - 1
	nC = Fn2523(m, b, 15, ej, ej, ej)
	a = m.M
	c = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		j = d
		k = cQ
		l = f
		n = C
		o = bZ
		p = G
		q = ag
		r = ah
		s = h
		t = e
		u = ae
		v = am
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 6
		goto a
	}
	ek = nC
	goto eU
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR + 1
	gO = cR * 20
	nG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b0 = gO + nG
	kl = 0
	*(*int64)(unsafe.Add(a, uint32(b0)+1)) = kl
	nH = 15
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(nH)
	*(*int64)(unsafe.Add(a, uint32(b0)+9)) = kl
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = 0
	gP = b0
	gQ = gO
	goto aM
aN:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cS = gR
	a9 = f + G + 1
	b1 = base.B2i32(gR < nJ)
	goto aO
aP:
	gS = nK
	goto aQ
aR:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(i == 7) != 0 {
		goto eV
	}
	en = cS
eW:
	nO = m.G1
	if nO == 0 {
		gW = en
		gX = b1
		goto aV
	}
	cT = en
	goto aS
eV:
	m.StepsLeft = c - 1
	nM = Fn2523(m, b, 122, ah, ag, a9)
	a = m.M
	c = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		j = d
		k = a8
		l = f
		n = C
		o = cS
		p = G
		q = ag
		r = ah
		s = h
		t = e
		u = a9
		v = b1
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 7
		goto a
	}
	en = nM
	goto eW
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT + 1
	gT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ba = gT + cT*20
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ba))) = 122
	gU = ba
	gV = gT
	goto aU
aW:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gY = 0
	gZ = base.B2i32(a8 == gY)
	if gZ == gY {
		goto eX
	}
	g1 = gZ
	g2 = a9
eY:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b2 = base.B2i32(eo < nT)
	cU = g1
	b3 = g2
	cV = eo
	goto aX
eX:
	nR = *(*int32)(unsafe.Add(a, uint32(b)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(nR)+83)))
	if g0 == 0 {
		goto eZ
	}
	ep = 28492824
e0:
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	g1 = ep
	g2 = g0
	goto eY
eZ:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ep = nS + a8*20
	goto e0
aY:
	g3 = nU
	goto aZ
a0:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(i == 8) != 0 {
		goto e1
	}
	eq = cV
e2:
	nY = m.G1
	if nY == 0 {
		g8 = b2
		g9 = cU
		b4 = eq
		goto a4
	}
	cW = eq
	goto a1
e1:
	m.StepsLeft = c - 1
	nW = Fn2523(m, b, 33, h, ao, 0)
	a = m.M
	c = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		j = d
		k = b2
		l = f
		n = C
		o = cU
		p = G
		q = ag
		r = ah
		s = h
		t = e
		u = b3
		v = cV
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 8
		goto a
	}
	eq = nW
	goto e2
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW + 1
	g4 = cW * 20
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = g4 + n0
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bb))) = 33
	g6 = bb
	g7 = g4
	goto a3
a5:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cX = ha
	cY = base.B2i32(ha < n2)
	goto a6
a7:
	hb = n3
	goto a8
a9:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(i == 9) != 0 {
		goto e3
	}
	er = cX
e4:
	n7 = m.G1
	if n7 == 0 {
		goto e5
	}
	cZ = er
	goto ba
e3:
	m.StepsLeft = c - 1
	n5 = Fn2523(m, b, 134, h, ag, ah)
	a = m.M
	c = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		j = d
		k = cX
		l = f
		n = C
		o = cY
		p = G
		q = ag
		r = ah
		s = h
		t = e
		u = b3
		v = b4
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 9
		goto a
	}
	er = n5
	goto e4
e5:
	ey = er
	ca = 0
	da = ag
	F = ah
	cb = b3
	K = b4
	goto l
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ + 1
	hc = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = hd + cZ*20
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = hc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bc))) = 134
	ey = bc
	ca = hc
	da = ag
	F = ah
	cb = hd
	K = b4
	goto l
bd:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = base.B2i32(hg < oa)
	c1 = hg
	goto be
bf:
	hh = ob
	goto bg
bh:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(i == 10) != 0 {
		goto e6
	}
	et = c1
e7:
	of = m.G1
	if of == 0 {
		hm = c0
		hn = b5
		c3 = et
		goto bl
	}
	c2 = et
	goto bi
e6:
	m.StepsLeft = c - 1
	od = Fn2523(m, b, 34, h, ao, 0)
	a = m.M
	c = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		j = d
		k = aq
		l = f
		n = C
		o = c0
		p = G
		q = es
		r = b5
		s = h
		t = e
		u = aM
		v = c1
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 10
		goto a
	}
	et = od
	goto e7
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2 + 1
	hi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bd = hi + c2*20
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = hj
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = hj
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bd))) = 34
	hk = bd
	hl = hi
	goto bk
bm:
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eu = 1
	aN = ho
	c4 = base.B2i32(ho <= 0)
	goto bn
bo:
	if c4 != 0 {
		c6 = aq
		c7 = eu
		c8 = aN
		c9 = c4
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	be = hp
	b6 = base.B2i32(hp < oj)
	goto bp
bq:
	hq = ok
	goto br
bs:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(i == 11) != 0 {
		goto e8
	}
	ev = b6
e9:
	oo = m.G1
	if oo == 0 {
		hx = be
		hy = ev
		goto bw
	}
	hs = ev
	goto bt
e8:
	hr = 1
	m.StepsLeft = c - 1
	om = Fn2523(m, b, 60, aN, aM, hr)
	a = m.M
	c = m.StepsLeft
	on = m.G1
	if on == hr {
		j = d
		k = aq
		l = f
		n = C
		o = be
		p = G
		q = aN
		r = b6
		s = h
		t = e
		u = aM
		v = c3
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 11
		goto a
	}
	ev = om
	goto e9
bu:
	ht = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + ht
	hu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bf = hu + be*20
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ht
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(bf))) = 60
	hv = bf
	hw = hu
	goto bv
bx:
	hz = 1
	hA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	or = base.B2i32(hA <= 0)
	if hA <= 0 {
		c6 = aq
		c7 = hz
		c8 = aN
		c9 = or
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	os = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ot = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b7 = ot
	c5 = hz
	bg = hB
	b8 = base.B2i32(hB < os)
	goto by
bz:
	hC = ou
	goto bA
bB:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(i == 12) != 0 {
		goto fa
	}
	ew = b7
fb:
	oy = m.G1
	if oy == 0 {
		c6 = ew
		c7 = c5
		c8 = bg
		c9 = b8
		goto f
	}
	ex = ew
	goto bC
fa:
	m.StepsLeft = c - 1
	ow = Fn2523(m, b, 87, b7, -1, 0)
	a = m.M
	c = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		j = d
		k = b7
		l = f
		n = C
		o = c5
		p = G
		q = bg
		r = b8
		s = h
		t = e
		u = aM
		v = c3
		w = g
		x = J
		y = aa
		z = U
		A = P
		B = 12
		goto a
	}
	ew = ow
	goto fb
bD:
	hD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg + hD
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = hE + bg*20
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(b9))) = 87
	hF = hD
	hG = b9
	hH = hE
	goto bE
bF:
	hI = c9
	goto bG
bH:
	db = base.B2i32(f <= 0)
	I = ca + G
	goto bI
bJ:
	if db != 0 {
		it = db
		V = ca
		aO = G
		W = da
		X = cb
		Q = J
		R = aa
		S = P
		goto bX
	}
	hJ = f & 3
	hK = I - 1
	hL = 0
	if 4 <= uint32(f) {
		goto fc
	}
	hP = hK
	hQ = hL
	hR = cb
	hS = aa
fd:
	eA = J + hQ<<4 + 20
	hT = hJ
	hU = hP
fe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	hV = base.B2i32(oH == 0)
	hW = hV + hU
	hX = hT - 1
	if hX != 0 {
		eA = eA + 16
		hT = hX
		hU = hW
		goto fe
	}
	hY = hW
	hZ = hV
	h0 = hR
	h1 = hS
ff:
	h2 = 4
	h3 = f + 1
	h4 = J + f<<(uint(h2)%32) + h2
	h5 = hY
	h6 = hZ
	h7 = h0
	h8 = h1
	goto bK
fc:
	dc = f & 2147483644
	bh = J + 68
	hM = hK
	hN = hL
fg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	dd = 0
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(bh-16))))
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(bh-32))))
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(bh-48))))
	ez = base.B2i32(oD == dd) + (base.B2i32(oE == dd) + (base.B2i32(oF == dd) + (base.B2i32(oG == dd) + hM)))
	cc = hN + 4
	hO = base.B2i32(dc != cc)
	if dc != cc {
		bh = bh - -64
		hM = ez
		hN = cc
		goto fg
	}
	if hJ == 0 {
		hY = ez
		hZ = cc
		h0 = dc
		h1 = hO
		goto ff
	}
	hP = ez
	hQ = cc
	hR = dc
	hS = hO
	goto fd
bM:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if eB != 0 {
		goto fh
	}
	ie = cf
fi:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = ig
	bi = ie
	bj = cd + e - 2
	cg = base.B2i32(eB == 0)
	ch = base.B2i32(ig < oJ)
	goto bN
fh:
	ie = eB - 1
	goto fi
bO:
	ih = oK
	goto bP
bQ:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 13) != 0 {
		goto fj
	}
	eC = de
fk:
	oO = m.G1
	if oO == 0 {
		il = eC
		eD = ch
		goto bU
	}
	df = eC
	goto bR
fj:
	m.StepsLeft = c - 1
	oM = Fn2523(m, b, 95, F, bi, bj)
	a = m.M
	c = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		j = d
		k = cd
		l = f
		n = C
		o = ce
		p = cf
		q = de
		r = F
		s = h
		t = e
		u = bi
		v = K
		w = g
		x = bj
		y = cg
		z = I
		A = ch
		B = 13
		goto a
	}
	eC = oM
	goto fk
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df + 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = ii + df*20
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bk))) = 95
	ij = bk
	ik = ii
	goto bT
bV:
	im = cf - cg
	in = ce - 16
	eE = 1
	dg = cd - eE
	io = base.B2i32(uint32(eE) < uint32(dg))
	if uint32(eE) < uint32(dg) {
		cd = dg
		ce = in
		cf = im
		h9 = io
		ia = bi
		ib = bj
		ic = cg
		id = eD
		goto bL
	}
	ip = dg
	iq = in
	ir = im
	is = io
	goto bW
bY:
	az = it
	goto bZ
b0:
	switch az {
	case 0:
		jF = az
		eY = C
		cq = V
		jG = aO
		cr = W
		cs = X
		goto c5
	case 1:
		ac = az
		L = C
		Y = V
		ad = aO
		N = W
		O = X
		goto b
	case 2:
		i0 = az
		aP = C
		eI = aO
		goto cs
	case 3, 5:
	default:
		jK = az
		bC = C
		dB = V
		jL = aO
		dC = W
		dD = X
		goto dd
	case 6:
		je = az
		eP = C
		jf = aO
		goto cE
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = base.B2i32(iu < oT)
	bl = iu
	goto b1
b2:
	iv = oU
	goto b3
b4:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(i == 14) != 0 {
		goto fl
	}
	eF = ci
fm:
	oY = m.G1
	if oY == 0 {
		iC = eF
		dh = C
		iD = bl
		goto b8
	}
	iw = eF
	goto b5
fl:
	m.StepsLeft = c - 1
	oW = Fn2523(m, b, 95, F, I, e)
	a = m.M
	c = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		j = d
		k = ci
		l = f
		n = C
		o = V
		p = bl
		q = W
		r = F
		s = h
		t = e
		u = X
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 14
		goto a
	}
	eF = oW
	goto fm
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl + 1
	ix = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iy = bl * 20
	bm = ix + iy
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bm))) = 95
	iz = ix
	iA = iy
	iB = bm
	goto b7
b9:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cj = base.B2i32(iE < o1)
	bn = iE
	goto ca
cb:
	iF = o2
	goto cc
cd:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(i == 15) != 0 {
		goto fn
	}
	eG = cj
fo:
	o6 = m.G1
	if o6 == 0 {
		iN = eG
		di = dh
		iO = bn
		goto ch
	}
	iG = eG
	goto ce
fn:
	m.StepsLeft = c - 1
	o4 = Fn2523(m, b, 128, af, g, 0)
	a = m.M
	c = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		j = d
		k = cj
		l = f
		n = dh
		o = V
		p = bn
		q = W
		r = F
		s = h
		t = e
		u = X
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 15
		goto a
	}
	eG = o4
	goto fo
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iI = bn * 20
	bo = iH + iI
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bo))) = 128
	iK = iH
	iL = iI
	iM = bo
	goto cg
ci:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = base.B2i32(iP < o9)
	bp = iP
	goto cj
ck:
	iQ = pa
	goto cl
cm:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(i == 16) != 0 {
		goto fp
	}
	eH = ck
fq:
	pe = m.G1
	if pe == 0 {
		iX = eH
		dj = di
		iY = bp
		goto cq
	}
	iR = eH
	goto cn
fp:
	m.StepsLeft = c - 1
	pc = Fn2523(m, b, 129, af, e, g)
	a = m.M
	c = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		j = d
		k = ck
		l = f
		n = di
		o = V
		p = bp
		q = W
		r = F
		s = h
		t = e
		u = X
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 16
		goto a
	}
	eH = pc
	goto fq
co:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	iS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iT = bp * 20
	bq = iS + iT
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bq))) = 129
	iU = iS
	iV = iT
	iW = bq
	goto cp
cr:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ph = base.B2i32(cl <= 0)
	if cl <= 0 {
		ac = ph
		L = dj
		Y = V
		ad = cl
		N = W
		O = X
		goto b
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iZ = pi + cl*20 - 18
	pj = 8
	*(*uint16)(unsafe.Add(a, uint32(iZ))) = uint16(pj)
	ac = iZ
	L = dj
	Y = V
	ad = cl
	N = W
	O = X
	goto b
ct:
	pl = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	dk = pl
	goto cu
cv:
	m.StepsLeft = c - 1
	pn = Fn3086(m, b, 98, e, f, g, dk, f)
	a = m.M
	c = m.StepsLeft
	po = m.G1
	if po == 1 {
		j = d
		k = dk
		l = f
		n = aP
		o = V
		p = eI
		q = W
		r = F
		s = h
		t = e
		u = X
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 17
		goto a
	}
	i1 = pn
	goto cw
cx:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cm = base.B2i32(i2 < pq)
	br = i2
	goto cy
cz:
	i3 = pr
	goto cA
cB:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(i == 18) != 0 {
		goto fr
	}
	eO = cm
fs:
	qa = m.G1
	if qa == 0 {
		ac = eO
		L = aP
		Y = V
		ad = br
		N = W
		O = X
		goto b
	}
	jc = eO
	goto cC
fr:
	eJ = 0
	pt = m.G1
	if pt == 2 {
		goto ft
	}
	ar = b
	dl = 140
	dm = af
	dn = g
	do = e
	eK = f
	i4 = eJ
fu:
	pF = m.G1
	if pF == 2 {
		goto fv
	}
	i5 = eJ
fw:
	pM = m.G1
	pN = m.G1
	if pN != 0 {
		goto fx
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	pO = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	dp = i6
	i7 = base.B2i32(i6 < pO)
fy:
	if i7 != 0 {
		goto fz
	}
	i8 = 1
fA:
	if i8 != 0 {
		goto fB
	}
	dq = dp
fC:
	pT = m.G1
	if pT == 0 {
		goto fD
	}
fE:
	eN = dq
fF:
	pV = m.G1
	if pV == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p9 = m.G1
	if p9 == 1 {
		j = d
		k = cm
		l = f
		n = aP
		o = V
		p = br
		q = W
		r = F
		s = h
		t = e
		u = X
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 18
		goto a
	}
	eO = jb
	goto fs
ft:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 28
	px = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(aQ)))
	pz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	pE = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	ar = py
	dl = pz
	dm = pA
	dn = pB
	do = pC
	eK = pD
	i4 = pE
	goto fu
fH:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = 0
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ar
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = eK
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = dp
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 28
	jb = 0
	goto s
fv:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	i5 = pL
	goto fw
fx:
	dp = i4
	i7 = eJ
	goto fy
fz:
	i8 = pM
	goto fA
fB:
	pP = m.G1
	i9 = 0
	if base.B2i32(pP == i9)|base.B2i32(i5 == i9) != 0 {
		goto fI
	}
	eL = dp
fJ:
	pS = m.G1
	if pS == 0 {
		eN = eL
		goto fF
	}
	dq = eL
	goto fC
fI:
	m.StepsLeft = c - 1
	pQ = Fn2523(m, ar, dl, dm, dn, do)
	a = m.M
	c = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		goto fH
	}
	eL = pQ
	goto fJ
fD:
	*(*int32)(unsafe.Add(a, uint32(ar)+108)) = dq + 1
	pU = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	aR = pU + dq*20
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = dm
	*(*uint16)(unsafe.Add(a, uint32(aR)+2)) = uint16(eM)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(eM)
	goto fE
fG:
	pW = *(*int32)(unsafe.Add(a, uint32(ar)))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+83)))
	if pX == 0 {
		goto fK
	}
fL:
	jb = eN
	goto s
fK:
	pY = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	ja = pY + eN*20
	*(*int32)(unsafe.Add(a, uint32(ja)+16)) = eK
	pZ = 253
	*(*uint8)(unsafe.Add(a, uint32(ja)+1)) = uint8(pZ)
	goto fL
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br + 1
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bs = jd + br*20
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bs))) = 64908
	ac = jd
	L = aP
	Y = V
	ad = bs
	N = W
	O = X
	goto b
cF:
	jg = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if jh == 0 {
		goto fM
	}
	jj = jh - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(jj)
	qe = *(*int32)(unsafe.Add(a, uint32(jj&255<<2+d)+132))
	jk = qe
fN:
	jl = int32(uint32(jg) >> 31)
	jm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	as = jk
	cn = base.B2i32(jm < qf)
	bt = jm
	ak = jg
	co = f - jl
	al = jl + e
	goto cG
fM:
	qd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ji = qd + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ji
	jk = ji
	goto fN
cH:
	jn = qg
	goto cI
cJ:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(i == 19) != 0 {
		goto fO
	}
	eQ = cn
fP:
	qk = m.G1
	if qk == 0 {
		js = eQ
		jt = bt
		goto cN
	}
	jo = eQ
	goto cK
fO:
	m.StepsLeft = c - 1
	qi = Fn2523(m, b, 98, al, co, as)
	a = m.M
	c = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		j = d
		k = as
		l = f
		n = cn
		o = bt
		p = ak
		q = co
		r = F
		s = h
		t = e
		u = al
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 19
		goto a
	}
	eQ = qi
	goto fP
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt + 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = jp + bt*20
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bu))) = 98
	jq = jp
	jr = bu
	goto cM
cO:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	qo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = base.B2i32(0 <= ak)
	ab = qo
	an = qn
	goto cP
cQ:
	if dr != 0 {
		cp = as
		jv = dr
		goto cX
	}
	bv = base.B2i32(ab < an)
	goto cR
cS:
	ju = qq
	goto cT
cU:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(i == 20) != 0 {
		goto fQ
	}
	eR = as
fR:
	qu = m.G1
	if qu == 0 {
		ac = eR
		L = bv
		Y = ab
		ad = ak
		N = an
		O = al
		goto b
	}
	ds = eR
	goto cV
fQ:
	m.StepsLeft = c - 1
	qs = Fn2523(m, b, 129, af, as, e)
	a = m.M
	c = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		j = d
		k = as
		l = f
		n = bv
		o = ab
		p = ak
		q = an
		r = F
		s = h
		t = e
		u = al
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 20
		goto a
	}
	eR = qs
	goto fR
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	qw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = qw + ab*20
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bw))) = 129
	ac = ds
	L = bv
	Y = ab
	ad = bw
	N = an
	O = al
	goto b
cY:
	bx = jv
	goto cZ
c0:
	jw = qx
	goto c1
c2:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(i == 21) != 0 {
		goto fS
	}
	eX = cp
fT:
	rh = m.G1
	if rh == 0 {
		ac = eX
		L = bx
		Y = ab
		ad = ak
		N = an
		O = al
		goto b
	}
	dz = eX
	goto c3
fS:
	eS = 0
	qA = m.G1
	if qA == 2 {
		goto fU
	}
	at = b
	dt = 140
	du = af
	dv = cp
	dw = e
	eT = ak
	jx = eS
fV:
	qM = m.G1
	if qM == 2 {
		goto fW
	}
	jy = eS
fX:
	qT = m.G1
	qU = m.G1
	if qU != 0 {
		goto fY
	}
	jz = *(*int32)(unsafe.Add(a, uint32(at)+108))
	qV = *(*int32)(unsafe.Add(a, uint32(at)+112))
	dx = jz
	jA = base.B2i32(jz < qV)
fZ:
	if jA != 0 {
		goto f0
	}
	jB = 1
f1:
	if jB != 0 {
		goto f2
	}
	dy = dx
f3:
	q0 = m.G1
	if q0 == 0 {
		goto f4
	}
f5:
	eW = dy
f6:
	q2 = m.G1
	if q2 == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	rg = m.G1
	if rg == 1 {
		j = d
		k = cp
		l = f
		n = bx
		o = ab
		p = ak
		q = an
		r = F
		s = h
		t = e
		u = al
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 21
		goto a
	}
	eX = jE
	goto fT
fU:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 28
	qE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(qE)))
	qF = *(*int32)(unsafe.Add(a, uint32(aT)))
	qG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	qJ = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	qK = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	qL = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	at = qF
	dt = qG
	du = qH
	dv = qI
	dw = qJ
	eT = qK
	jx = qL
	goto fV
f8:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = at
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = dx
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 28
	jE = 0
	goto t
fW:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	jy = qS
	goto fX
fY:
	dx = jx
	jA = eS
	goto fZ
f0:
	jB = qT
	goto f1
f2:
	qW = m.G1
	jC = 0
	if base.B2i32(qW == jC)|base.B2i32(jy == jC) != 0 {
		goto f9
	}
	eU = dx
ga:
	qZ = m.G1
	if qZ == 0 {
		eW = eU
		goto f6
	}
	dy = eU
	goto f3
f9:
	m.StepsLeft = c - 1
	qX = Fn2523(m, at, dt, du, dv, dw)
	a = m.M
	c = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		goto f8
	}
	eU = qX
	goto ga
f4:
	*(*int32)(unsafe.Add(a, uint32(at)+108)) = dy + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(at)+104))
	aU = q1 + dy*20
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = eV
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = du
	*(*uint16)(unsafe.Add(a, uint32(aU)+2)) = uint16(eV)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(eV)
	goto f5
f7:
	q3 = *(*int32)(unsafe.Add(a, uint32(at)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3)+83)))
	if q4 == 0 {
		goto gb
	}
gc:
	jE = eW
	goto t
gb:
	q5 = *(*int32)(unsafe.Add(a, uint32(at)+104))
	jD = q5 + eW*20
	*(*int32)(unsafe.Add(a, uint32(jD)+16)) = eT
	q6 = 253
	*(*uint8)(unsafe.Add(a, uint32(jD)+1)) = uint8(q6)
	goto gc
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	rj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = rj + ab*20
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(by))) = 64908
	ac = dz
	L = bx
	Y = by
	ad = ak
	N = an
	O = al
	goto b
c6:
	rl = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ct = rl
	bz = base.B2i32(jH < rm)
	bA = jH
	goto c7
c8:
	jI = rn
	goto c9
da:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(i == 22) != 0 {
		goto gd
	}
	eZ = ct
ge:
	rr = m.G1
	if rr == 0 {
		ac = eZ
		L = bz
		Y = cq
		ad = bA
		N = cr
		O = cs
		goto b
	}
	dA = eZ
	goto db
gd:
	m.StepsLeft = c - 1
	rp = Fn2523(m, b, 85, ct, f, 0)
	a = m.M
	c = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		j = d
		k = ct
		l = f
		n = bz
		o = cq
		p = bA
		q = cr
		r = F
		s = h
		t = e
		u = cs
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 22
		goto a
	}
	eZ = rp
	goto ge
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA + 1
	rt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = rt + bA*20
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = jJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bB))) = 85
	ac = dA
	L = bz
	Y = cq
	ad = bB
	N = cr
	O = cs
	goto b
de:
	dE = jK
	bD = jL
	jN = bC
	goto df
dg:
	jO = ru
	goto dh
di:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(i == 23) != 0 {
		goto gf
	}
	e0 = dE
gg:
	rB = m.G1
	if rB == 0 {
		ac = e0
		L = bC
		Y = dB
		ad = bD
		N = dC
		O = dD
		goto b
	}
	dF = e0
	goto dj
gf:
	jP = 0
	m.StepsLeft = c - 1
	rz = Fn2523(m, b, 12, bD, jP, jP)
	a = m.M
	c = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		j = d
		k = dE
		l = f
		n = bC
		o = dB
		p = bD
		q = dC
		r = F
		s = h
		t = e
		u = dD
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 23
		goto a
	}
	e0 = rz
	goto gg
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dF + 1
	rD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = rD + dF*20
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(cu))) = 12
	jQ = cu
	goto dl
dm:
	if g == 0 {
		goto u
	}
	if aX == 9 {
		goto gh
	}
	if e == 0 {
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(e2) {
		goto c
	}
	rH = e2 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(e2<<2+d)+132)) = e
c:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(e3) {
		goto u
	}
	rI = e3 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(rI)
	*(*int32)(unsafe.Add(a, uint32(e3<<2+d)+132)) = g
u:
	jR = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rJ = *(*int32)(unsafe.Add(a, uint32(e4)+64))
	rK = *(*int32)(unsafe.Add(a, uint32(e4)+68))
	cv = base.B2i32(jR <= rJ+rK)
	bE = jR - dP
	cw = e4
	goto dn
gh:
	if f == 1 {
		goto gi
	}
	rG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f <= rG {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	goto c
gi:
	if e == 0 {
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(e1) {
		goto c
	}
	rF = e1 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(rF)
	*(*int32)(unsafe.Add(a, uint32(e1<<2+d)+132)) = e
	goto c
do:
	jS = rL
	goto dp
dq:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(i == 24) != 0 {
		goto gj
	}
gk:
	rO = m.G1
	if rO == 0 {
		jX = cv
		jY = bE
		goto du
	}
	goto dr
gj:
	m.StepsLeft = c - 1
	Fn3276(m, cw, b, bE)
	a = m.M
	c = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		j = cv
		k = bE
		l = f
		n = L
		o = Y
		p = cw
		q = N
		r = F
		s = h
		t = e
		u = O
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 24
		goto a
	}
	goto gk
ds:
	rQ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	jT = rQ + bE<<2
	jU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	jV = jT
	jW = jU
	goto dt
dv:
	jZ = 1
	rS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	rT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+32)))
	dG = base.B2i32(rU&jZ == 0)
	au = K + jZ
	aW = rS
	ai = rT
	goto dw
dx:
	if dG != 0 {
		j4 = dG
		goto dE
	}
	cx = base.B2i32(ai < aW)
	goto dy
dz:
	j0 = rW
	goto dA
dB:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(i == 25) != 0 {
		goto gl
	}
	e5 = cx
gm:
	r0 = m.G1
	if r0 == 0 {
		dH = e5
		dI = ai
		goto g
	}
	j1 = e5
	goto dC
gl:
	m.StepsLeft = c - 1
	rY = Fn2523(m, b, 37, h, au, 0)
	a = m.M
	c = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		j = cx
		k = au
		l = f
		n = L
		o = aW
		p = ai
		q = N
		r = F
		s = h
		t = e
		u = O
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 25
		goto a
	}
	e5 = rY
	goto gm
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = j2 + ai*20
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = j3
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = j3
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bF))) = 37
	dH = j2
	dI = bF
	goto g
dF:
	cy = j4
	goto dG
dH:
	j5 = r2
	goto dI
dJ:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(i == 26) != 0 {
		goto gn
	}
	e6 = cy
gp:
	r7 = m.G1
	if r7 == 0 {
		dH = e6
		dI = ai
		goto g
	}
	j6 = e6
	goto dK
gn:
	m.StepsLeft = c - 1
	r5 = Fn2523(m, b, 39, h, au, 0)
	a = m.M
	c = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		j = cy
		k = au
		l = f
		n = L
		o = aW
		p = ai
		q = N
		r = F
		s = h
		t = e
		u = O
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 26
		goto a
	}
	e6 = r5
	goto gp
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = j7 + ai*20
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = j8
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = j8
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bG))) = 39
	j9 = j7
	ka = bG
	goto dM
dN:
	kb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dJ = base.B2i32(kb == 0)
	cz = kb
	goto dO
dP:
	if dJ != 0 {
		dK = dJ
		e8 = au
		goto m
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = base.B2i32(kc < sb)
	bH = kc
	goto dQ
dR:
	kd = sc
	goto dS
dT:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(i == 27) != 0 {
		goto gq
	}
	e7 = cA
gr:
	sg = m.G1
	if sg == 0 {
		dK = e7
		e8 = bH
		goto m
	}
	kf = e7
	goto dU
gq:
	ke = 0
	m.StepsLeft = c - 1
	se = Fn2523(m, b, 68, cz, ke, ke)
	a = m.M
	c = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		j = cA
		k = bH
		l = f
		n = L
		o = aW
		p = cz
		q = N
		r = F
		s = h
		t = e
		u = O
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 27
		goto a
	}
	e7 = se
	goto gr
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH + 1
	kg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = kg + bH*20
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(cB))) = 68
	kh = kg
	ki = cB
	goto dW
dX:
	dL = e8
	dM = cz
	kj = dK
	goto dY
dZ:
	kk = si
	goto d0
d1:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(i == 28) != 0 {
		goto gs
	}
gt:
	so = m.G1
	if so == 0 {
		goto n
	}
	goto d2
gs:
	m.StepsLeft = c - 1
	Fn3276(m, dM, b, dL)
	a = m.M
	c = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		j = dK
		k = dL
		l = f
		n = L
		o = aW
		p = dM
		q = N
		r = F
		s = h
		t = e
		u = O
		v = K
		w = g
		x = Q
		y = R
		z = I
		A = S
		B = 28
		goto a
	}
	goto gt
d3:
	sq = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	sr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(sq+dL<<2))) = sr
	goto n
d4:
	m.G0 = aB + 32
	goto d5
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, mp, mq, mr, ms, mt, d, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, b7, cW, bD, dW int32
	var ii, ij, ik, dX, dY, il, im, dZ, in, d0, d1, io, ip, d2, e4, d3 int32
	var d4, iq, ir, d5, is, it, e5, iu, iv, iw, e6, d6, d7, d8, d9, ea int32
	var eb, m5, m6, m7, m8, m9, na, nb, ec, nc, nd, ix, ne, iy, nf, gA int32
	var l, ct, ng, nh, ni, b1, iz, iA, nj, iB, gB, nk, iC, nl, nm, nn int32
	var no, np, iD, nq, nr, iE, iF, ns, e7, gC, cX, cY, cu, b8, ed, cZ int32
	var ee, ef, eg, eh, ei, nt, c0, nu, nv, iG, nw, iH, nx, ny, nz, nA int32
	var iI, nB, iJ, e8, gD, nC, iK, nD, nE, nF, nG, nH, nI, nJ, c1, nK int32
	var nL, nM, nN, nO, nP, nQ, iL, nR, nS, nT, nU, iM, nV, nW, iN, nX int32
	var nY, nZ, n0, n1, n2, iO, n3, n4, n5, n6, n7, iP, n8, gE, n9, ej int32
	var c2, ek, oa, ob, oc, iQ, od, iR, iS, e9, iT, oe, gF, of, fa, iU int32
	var iV, iW, gG, iX, iY, gH, og, iZ, i0, gI, gJ, fb, c3, gK, gL, oh int32
	var el, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, r, n, g int32
	var o, jd, e, c, je, c4, jf, N, c5, j, cv, B, t, s, C, bK int32
	var D, u, T, p, q, O, E, v, F, G, w, x, y, H, z, I int32
	var J, K, L, oi, jg, gM, i, oj, ok, ol, gN, jh, ji, om, jj, on int32
	var em, oo, op, jk, c6, gO, b9, oq, fc, jl, or, jm, gP, os, ot, jn int32
	var jo, ou, ov, en, fd, c7, eo, bE, ow, jp, ox, oy, oz, gQ, oA, jq int32
	var jr, oB, js, jt, ju, b2, oC, jv, jw, jx, gR, gS, bF, oD, bR, oE int32
	var gT, fe, jy, jz, jA, jB, ff, jC, fg, fh, gU, jD, gV, oF, oG, oH int32
	var jE, ep, fi, gW, oI, oJ, oK, jF, eq, er, es, jG, fj, gX, et, fk int32
	var fl, fm, oL, jH, jI, oM, oN, jJ, fn, eu, ev, ew, ex, ey, ez, gY int32
	var fo, ca, jK, jL, jM, gZ, jN, jO, jP, jQ, g0, oO, bG, cw, cx, cy int32
	var cb, cc, oP, oQ, eA, jR, jS, jT, g1, jU, jV, oR, jW, jX, oS, g2 int32
	var jY, jZ, j0, oT, oU, g3, oV, fp, fq, j1, j2, j3, j4, fr, g4, g5 int32
	var oW, cz, j5, oX, cd, oY, oZ, j6, o0, o1, g6, g7, fs, ft, fu, j7 int32
	var eB, eC, eD, j8, j9, ka, kb, kc, kd, o2, fv, ke, o3, kf, g8, o4 int32
	var kg, o5, o6, fw, o7, fx, o8, g9, fy, ha, hb, hc, hd, bH, o9, pa int32
	var kh, ac, ki, kj, kk, kl, ad, km, fz, fA, pb, he, ce, pc, pd, bL int32
	var P, pe, pf, c8, kn, pg, ko, ph, eE, pi, c9, kp, pj, kq, kr, ks int32
	var pk, eF, hf, pl, pm, fB, kt, ku, kv, kw, hg, kx, ky, pn, kz, po int32
	var pp, hh, fC, hi, hj, pq, hk, pr, kA, hl, hm, ps, kB, pt, pu, pv int32
	var pw, kC, px, py, eG, fD, pz, kD, hn, pA, ho, cA, da, fE, db, cf int32
	var b3, pB, eH, kE, kF, pC, hp, kG, fF, fG, pD, pE, pF, fH, pG, kH int32
	var eI, fI, eJ, pH, pI, pJ, eK, pK, kI, kJ, kK, hq, kL, pL, pM, pN int32
	var pO, fJ, dc, eL, eM, hr, hs, kM, kN, ht, pP, kO, bS, bM, bN, bT int32
	var Q, U, bO, V, W, pQ, pR, fK, fL, pS, hu, dd, kP, pT, pU, fM int32
	var fN, fO, fP, fQ, pV, pW, pX, hv, pY, pZ, kQ, kR, kS, p0, kT, kU int32
	var eN, hw, kV, hx, hy, p1, hz, p2, p3, p4, kW, p5, kX, kY, kZ, k0 int32
	var k1, cB, ae, af, X, cg, aS, aT, bP, aU, aV, p6, cC, k2, k3, k4 int32
	var p7, k5, k6, p8, k7, hA, p9, hB, qa, k8, k9, la, qb, hC, hD, qc int32
	var qd, lb, qe, qf, hE, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var qg, ln, lo, lp, lq, lr, ls, lt, eO, fR, fS, cD, fT, fU, bU, fV int32
	var fW, fX, ch, qh, hF, qi, lu, lv, cE, eP, qj, lw, qk, lx, fY, fZ int32
	var ly, lz, lA, f0, f1, ql, lB, lC, lD, lE, lF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, f2, qm, b4, b5, bI, cF, lG, bV, Y, hR int32
	var f3, lH, de, lI, df, dg, dh, di, R, dj, dk, ci, b6, dl, dm, dn int32
	var do, cj, dp, cG, dq, dr, ds, dt, cH, du, cI, cJ, cK, cL, qn, qo int32
	var lJ, qp, qq, qr, qs, eQ, cM, qt, qu, bW, lK, ag, bX, f4, qv, lL int32
	var lM, qw, cN, cO, cP, hS, lN, qx, qy, f5, f6, f7, ck, bY, qz, qA int32
	var qB, qC, lO, lP, qD, hT, qE, qF, qG, f8, qH, hU, lQ, lR, f9, hV int32
	var dv, qI, dw, lS, qJ, qK, lT, lU, lV, lW, ga, hW, eR, qL, gb, qM int32
	var qN, gc, qO, qP, dx, gd, eS, qQ, qR, hX, ge, lX, qS, gf, gg, gh int32
	var qT, qU, qV, gi, qW, qX, qY, lY, lZ, hY, hZ, h0, qZ, eT, eU, eV int32
	var eW, q0, q1, q2, l4, gj, gk, gl, gm, gn, q3, ah, ai, aj, ak, Z int32
	var bJ, al, am, an, ao, ap, aq, ar, as, at, aa, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, q4, q5, q6, eX, q7, cQ, cl, bQ, cR, aW, eY, k, dy, dz, dA int32
	var dB, dC, aX, dD, dE, ab, dF, dG, dH, dI, dJ, dK, cm, cn, dL, co int32
	var cp, dM, cq, cS, cT, cU, dN, dO, dP, dQ, dR, dS, q8, h1, q9, ra int32
	var rb, rc, rd, re, gp, rf, rg, rh, gq, ri, rj, eZ, rk, rl, rm, l5 int32
	var rn, ro, l6, rp, rq, h2, rr, rs, h3, rt, h4, h5, l7, l8, ru, rv int32
	var rw, rx, bZ, b0, ry, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, rz, rA, rB, rC, rD int32
	var rE, f, rF, rG, rH int32
	var l9, rI, rJ, e0, ma, rK, e1, mb, h6, mc, gr, h7, md, h8, me, h9 int64
	var gs, A, cr, mf, e2, rL, mg, ia, rM, mh, S, gt, ib, mi, gu, ic int64
	var mj, id, mk, gv, cs, ml, ie, mm, gw, gx, mn, ig, e3, gy, bA, mo int64
	var gz, ih, dT, dU, aQ, aR, dV, cV, bB, bC int64
	_ = rv
	h = 0
	l9 = 0
	mp = m.G1
	if mp == 2 {
		goto H
	}
	b7 = l0
	cW = l1
	bD = l2
	dW = l3
	ii = h
	ij = h
	ik = h
	dX = h
	dY = h
	il = h
	im = h
	dZ = h
	e0 = l9
	in = h
	d0 = h
	d1 = h
	io = h
	ip = h
	d2 = h
	e4 = h
	d3 = h
	d4 = h
	iq = h
	ir = h
	d5 = h
	is = h
	it = h
	e5 = h
	ma = l9
	iu = h
	iv = h
	iw = h
	e6 = h
	d6 = h
	d7 = h
	d8 = h
	d9 = h
	ea = h
	eb = h
I:
	m5 = m.G1
	if m5 == 2 {
		goto J
	}
	ec = h
K:
	nc = m.G1
	if nc == 0 {
		goto L
	}
	gA = ii
	l = io
	ct = ip
M:
	ng = m.G1
	if ng == 0 {
		goto N
	}
	e7 = gA
	gC = ij
	cX = ik
	cY = il
	cu = im
	b8 = in
	ed = iq
	cZ = ir
	ee = is
	ef = it
	e1 = ma
	eg = iu
	eh = iv
	ei = iw
O:
	nt = m.G1
	if nt == 0 {
		goto P
	}
	e8 = e7
	gD = gC
Q:
	nC = m.G1
	iK = 0
	if base.B2i32(nC == iK)|base.B2i32(ec == iK) != 0 {
		goto R
	}
	gE = gD
S:
	n9 = m.G1
	if n9 == 0 {
		iS = e8
		e9 = gE
		iT = cu
		goto T
	}
	ej = e8
	c2 = gE
	ek = cu
j:
	oa = m.G1
	if oa == 0 {
		goto U
	}
V:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(ec == 1) != 0 {
		goto W
	}
	iR = c2
X:
	iS = ej
	e9 = iR
	iT = ek
T:
	oe = m.G1
	if oe == 0 {
		goto Y
	}
	gI = iS
	gJ = cY
	fb = iT
	h9 = e0
	c3 = e4
	gK = e5
	gL = e6
Z:
	oh = m.G1
	if oh == 0 {
		goto aa
	}
	i4 = fb
	i5 = d1
	i6 = d3
	i7 = d6
	i8 = d7
	i9 = d8
	ja = d9
	jb = ea
	jc = eb
ab:
	r = b7
	n = cW
	g = bD
	o = dW
	jd = gI
	e = e9
	c = cX
	je = dX
	c4 = dY
	jf = gJ
	N = i4
	c5 = dZ
	gs = h9
	j = b8
	cv = d0
	B = i5
	t = l
	s = ct
	C = ec
	bK = d2
	D = c3
	u = i6
	T = d4
	p = ed
	q = cZ
	O = d5
	E = ee
	v = ef
	F = gK
	A = e1
	G = eg
	w = eh
	x = ei
	y = gL
	H = i7
	z = i8
	I = i9
	J = ja
	K = jb
	L = jc
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = m.G1
	if oi == 0 {
		goto ad
	}
	gM = jd
	i = jf
ae:
	oj = m.G1
	if oj == 0 {
		goto af
	}
	en = gM
	fd = je
	c7 = c4
	eo = c5
	e2 = gs
	bE = cv
ag:
	ow = m.G1
	if en != 0 {
		goto ah
	}
	jp = 1
ai:
	if jp != 0 {
		goto aj
	}
	ju = en
	b2 = eo
	ia = e2
ak:
	oC = m.G1
	if oC == 0 {
		goto al
	}
	gR = ju
	gS = fd
	S = ia
	bF = bK
am:
	oD = m.G1
	if oD == 0 {
		goto an
	}
	fy = gR
	ha = gS
	hb = c7
	hc = N
	hd = b2
	bH = O
ao:
	o9 = m.G1
	if o9 == 0 {
		goto ap
	}
	kh = hd
	ac = bF
aq:
	ki = fy
	kj = ha
	kk = hb
	kl = hc
	ad = kh
	km = bE
	fz = B
	fA = T
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = m.G1
	if pb == 0 {
		goto as
	}
	ho = ki
	cA = kj
	da = kk
	fE = kl
	db = km
	cf = fz
	b3 = fA
at:
	pB = m.G1
	if pB == 0 {
		goto au
	}
	fF = ho
	fG = fE
av:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(C == 3) != 0 {
		goto aw
	}
	fH = da
ax:
	pG = m.G1
	if fH != 0 {
		goto ay
	}
	kH = 1
az:
	if kH == 0 {
		kK = fF
		hq = fH
		kL = fG
		goto aA
	}
	eI = fF
	fI = fH
	eJ = fG
t:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(C == 4) != 0 {
		goto aB
	}
	eK = fI
aC:
	pK = m.G1
	if pK == 0 {
		goto aD
	}
	kJ = eI
aE:
	kK = kJ
	hq = eK
	kL = eJ
aA:
	pL = m.G1
	if pL == 0 {
		goto aF
	}
	bS = kK
	bM = cA
	bN = hq
	bT = kL
	Q = ad
	U = db
	bO = cf
	V = ac
	W = b3
c:
	pQ = m.G1
	if pQ == 0 {
		goto aG
	}
	fK = bS
	fL = bT
aH:
	pS = m.G1
	if pS == 0 {
		goto aI
	}
	fM = fK
	fN = bM
	fO = bN
	fP = fL
	fQ = bO
aJ:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(C == 5) != 0 {
		goto aK
	}
	hv = fM
aL:
	pY = m.G1
	if pY == 0 {
		goto aM
	}
	eN = hv
	hw = fN
	kV = fO
	hx = fP
	hy = fQ
aN:
	p1 = m.G1
	if p1 == 0 {
		goto aO
	}
	kX = eN
	kY = hw
	kZ = kV
	k0 = hx
	k1 = hy
aP:
	cB = kX
	ae = kY
	af = kZ
	X = k0
	cg = Q
	bA = S
	aS = U
	aT = k1
	bP = V
	aU = W
	aV = bH
e:
	p6 = m.G1
	if p6 == 0 {
		goto aQ
	}
	ld = cB
	le = ae
	lf = af
	lg = X
	lh = cg
	mo = bA
	li = aS
	lj = aT
	lk = bP
	ll = aU
	lm = aV
aR:
	qg = m.G1
	if qg != 0 {
		goto aS
	}
	ln = 0
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	lp = lo
	lq = ln
	lr = ln
	ls = e
	lt = lo
aT:
	eO = lp
	fR = lq
	fS = lf
	cD = lr
	fT = lh
	gz = mo
	fU = li
	bU = ls
	fV = lk
	fW = ll
	fX = lm
	ch = lt
k:
	qh = m.G1
	if qh != 0 {
		goto aU
	}
	if bU == 0 {
		cE = ch
		eP = i
		goto u
	}
	hF = int32(*(*int16)(unsafe.Add(a, uint32(bU)+8)))
	if hF <= 0 {
		goto aV
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+10)))
	lu = qi & 128
	if lu != 0 {
		goto aW
	}
	lv = ch - 20
aX:
	cE = lv
	eP = lu
u:
	if cD == 0 {
		fY = cE
		fZ = eP
		goto l
	}
	if bU == 0 {
		fY = cE
		fZ = eP
		goto l
	}
	qj = int32(*(*int16)(unsafe.Add(a, uint32(cD)+8)))
	if qj <= 0 {
		fY = cE
		fZ = eP
		goto l
	}
	lw = int32(*(*int16)(unsafe.Add(a, uint32(bU)+8)))
	qk = base.B2i32(0 < lw)
	if 0 < lw {
		goto aY
	}
	lx = cE
aZ:
	fY = lx
	fZ = qk
l:
	ly = base.I32_extend16_s(fY)
	lz = 10
	lA = 0
	f0 = base.I32_extend16_s(eO) - base.B2i32(cD != lA) - base.B2i32(bU != lA)
	if lz < ly {
		goto a0
	}
	f1 = lz
a1:
	ql = base.B2i32(f0 < f1)
	if f0 < f1 {
		goto a2
	}
	lB = f1
a3:
	lC = f0
	lD = fZ
	lE = ql
	lF = lB
a4:
	hG = lC
	hH = fR
	hI = fS
	hJ = lD
	hK = cD
	hL = lE
	ih = gz
	hM = fU
	hN = bU
	hO = fV
	hP = fW
	hQ = fX
	f2 = lF
v:
	qm = m.G1
	if qm == 0 {
		goto a5
	}
a6:
	b4 = r
	b5 = n
	bI = g
	cF = o
	lG = hG
	bV = f2
	Y = c
	hR = hH
	f3 = hI
	lH = hJ
	de = hK
	lI = hL
	dT = ih
	df = j
	dg = hM
	dh = hN
	di = t
	R = s
	dj = C
	dk = hO
	ci = D
	b6 = u
	dl = hP
	dm = p
	dn = q
	do = hQ
	cj = E
	dp = v
	cG = F
	dU = A
	dq = G
	dr = w
	ds = x
	dt = y
	cH = H
	du = z
	cI = I
	cJ = J
	cK = K
	cL = L
a7:
	qn = m.G1
	if qn == 0 {
		goto a8
	}
	f5 = lG
	f6 = hR
	f7 = f3
	ck = lH
	bY = lI
a9:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(dj == 6) != 0 {
		goto ba
	}
bb:
	qB = m.G1
	if qB == 0 {
		goto bc
	}
	hT = f5
bd:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(dj == 7) != 0 {
		goto be
	}
	f8 = hT
bf:
	qH = m.G1
	if qH == 0 {
		goto bg
	}
	f9 = bV
	hV = f6
	dv = f7
bh:
	qI = m.G1
	if qI == 0 {
		goto bi
	}
	ga = f9
	hW = hV
	eR = ck
bj:
	qL = m.G1
	if qL == 0 {
		goto bk
	}
	dx = ga
	gd = hW
	eS = dv
bl:
	qQ = m.G1
	if qQ == 0 {
		goto bm
	}
	gf = dx
	gg = gd
	gh = bY
bn:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(dj == 8) != 0 {
		goto bo
	}
	gi = gf
bp:
	qW = m.G1
	if qW == 0 {
		goto bq
	}
	lZ = gi
br:
	hY = lZ
	hZ = gg
	h0 = gh
w:
	qZ = m.G1
	if qZ == 0 {
		goto bs
	}
bt:
	eT = hY
	eU = hZ
	eV = eS
	eW = h0
m:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(dj == 9) != 0 {
		goto bu
	}
	l4 = eT
bv:
	gj = l4
	gk = eU
	gl = eV
	gm = eR
	gn = eW
n:
	q3 = m.G1
	if q3 == 0 {
		goto bw
	}
bx:
	ah = b4
	ai = b5
	aj = bI
	ak = cF
	Z = f8
	bJ = gj
	al = Y
	am = gk
	an = gl
	ao = gm
	ap = de
	aq = gn
	aQ = dT
	ar = df
	as = dg
	at = dh
	aa = di
	au = R
	av = dj
	aw = dk
	ax = ci
	ay = b6
	az = dl
	aA = dm
	aB = dn
	aC = do
	aD = cj
	aE = dp
	aF = cG
	aR = dU
	aG = dq
	aH = dr
	aI = ds
	aJ = dt
	aK = cH
	aL = du
	aM = cI
	aN = cJ
	aO = cK
	aP = cL
b:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(av == 10) != 0 {
		goto by
	}
	eX = bJ
bz:
	q7 = m.G1
	if q7 == 0 {
		goto bA
	}
bB:
	cQ = ah
	cl = ai
	bQ = aj
	cR = ak
	aW = Z
	eY = eX
	k = al
	dy = am
	dz = an
	dA = ao
	dB = ap
	dC = aq
	dV = aQ
	aX = ar
	dD = as
	dE = at
	ab = aa
	dF = au
	dG = av
	dH = aw
	dI = ax
	dJ = ay
	dK = az
	cm = aA
	cn = aB
	dL = aC
	co = aD
	cp = aE
	dM = aF
	cV = aR
	cq = aG
	cS = aH
	cT = aI
	cU = aJ
	dN = aK
	dO = aL
	dP = aM
	dQ = aN
	dR = aO
	dS = aP
i:
	q8 = m.G1
	if q8 == 0 {
		goto bC
	}
	gp = eY
bD:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(dG == 11) != 0 {
		goto bE
	}
	gq = aW
bF:
	ri = m.G1
	if ri == 0 {
		goto bG
	}
	h4 = cR
	h5 = gq
	l7 = gp
	l8 = dA
bH:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(dG == 12) != 0 {
		goto bI
	}
bJ:
	rx = m.G1
	if rx == 0 {
		goto bK
	}
bL:
	bZ = h5
	b0 = ab
d:
	ry = m.G1
	if ry == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 164
	mt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(d)))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	my = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	rI = *(*int64)(unsafe.Add(a, uint32(d)+48))
	mF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	mH = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	mL = *(*int32)(unsafe.Add(a, uint32(d)+80))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	mN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+92))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+96))
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	mR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mT = *(*int32)(unsafe.Add(a, uint32(d)+112))
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+116))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+124))
	mV = *(*int32)(unsafe.Add(a, uint32(d)+128))
	mW = *(*int32)(unsafe.Add(a, uint32(d)+132))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+136))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+140))
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = mu
	cW = m4
	bD = mv
	dW = mw
	ii = mx
	ij = my
	ik = mz
	dX = mA
	dY = mB
	il = mC
	im = mD
	dZ = mE
	e0 = rI
	in = mF
	d0 = mG
	d1 = mH
	io = mI
	ip = mJ
	d2 = mK
	e4 = mL
	d3 = mM
	d4 = mN
	iq = mO
	ir = mP
	d5 = mQ
	is = mR
	it = mS
	e5 = mT
	ma = rJ
	iu = mU
	iv = mV
	iw = mW
	e6 = mX
	d6 = mY
	d7 = mZ
	d8 = m0
	d9 = m1
	ea = m2
	eb = m3
	goto I
a:
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = bz
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 4
	rE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bm
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(f)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = bp
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = by
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 164
	m.StepsLeft = b
	return 0
J:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 4
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	ec = nb
	goto K
L:
	nd = m.G0
	ix = nd - 96
	m.G0 = ix
	ne = *(*int32)(unsafe.Add(a, uint32(b7)))
	iy = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(iy)+40))
	gA = base.B2i32(nf == 0)
	l = ix
	ct = iy
	goto M
N:
	if gA == 0 {
		goto bN
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ct)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(iz)
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(l))) = iA
	nj = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = nj
	iB = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	if iB&32 != 0 {
		goto bO
	}
	gB = 447
bP:
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+55)))
	if nk&4 != 0 {
		goto bQ
	}
	iC = gB
bR:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = iC
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+22)))
	rK = *(*int64)(unsafe.Add(a, uint32(b1)))
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+44)))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+46)))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+28)))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+26)))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+24)))
	nq = 257
	*(*uint16)(unsafe.Add(a, uint32(l)+25)) = uint16(nq)
	nr = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(nr+iD<<1))))
	iF = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(iF)+32)))
	e7 = iE
	gC = 65535
	cX = b1
	cY = iF
	cu = base.B2i32(iE == ns)
	b8 = iD
	ed = ni
	cZ = nm
	ee = nl
	ef = iB
	e1 = rK
	eg = nn
	eh = no
	ei = np
	goto O
bN:
	nh = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	bZ = nh
	b0 = l
	goto d
bO:
	gB = 24
	goto bP
bQ:
	iC = gB & 387
	goto bR
P:
	if cu != 0 {
		ej = e7
		c2 = gC
		ek = cu
		goto j
	}
	c0 = base.I32_extend16_s(e7)
	if 0 <= c0 {
		goto bS
	}
	nx = base.B2i32(c0 != -2)
	if c0 != -2 {
		ej = nx
		c2 = c0
		ek = cu
		goto j
	}
	ny = 65534
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(ny)
	nz = *(*int32)(unsafe.Add(a, uint32(bD)+40))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+b8<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = nA
	iI = b8 << 2
	nB = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+nB)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iJ
	e8 = iJ
	gD = iI
	goto Q
bS:
	nu = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(nu+c0*12)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(nv)
	iG = b8 << 2
	nw = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+nw)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iH
	ej = iH
	c2 = c0
	ek = iG
	goto j
R:
	nD = m.G1
	if nD == 2 {
		goto bT
	}
	c1 = l
bU:
	nK = m.G1
	if nK == 2 {
		goto bV
	}
	iL = 0
bW:
	nR = m.G1
	if nR == 0 {
		goto bX
	}
bY:
	nU = m.G1
	iM = 0
	if base.B2i32(nU == iM)|base.B2i32(iL == iM) != 0 {
		goto bZ
	}
	iN = c1
b0:
	nX = m.G1
	if nX == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	n8 = m.G1
	if n8 == 1 {
		aY = b7
		aZ = cW
		a0 = bD
		a1 = dW
		a2 = e8
		a3 = gD
		a4 = cX
		a5 = dX
		a6 = dY
		a7 = cY
		a8 = cu
		a9 = dZ
		bB = e0
		ba = b8
		bb = d0
		bc = d1
		bd = l
		be = ct
		bf = d2
		bg = e4
		bh = d3
		bi = d4
		bj = ed
		bk = cZ
		bl = d5
		bm = ee
		bn = ef
		bo = e5
		bC = e1
		bp = eg
		bq = eh
		br = ei
		bs = e6
		bt = d6
		bu = d7
		bv = d8
		bw = d9
		bx = ea
		by = eb
		bz = 0
		goto a
	}
	gE = iP
	goto S
bT:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	c1 = nJ
	goto bU
b2:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 0
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	iO = 4
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + iO
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = c1
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + iO
	iP = 0
	goto x
bV:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 4
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	iL = nQ
	goto bW
bX:
	nS = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	m.StepsLeft = b - 1
	nT = Fn3220(m, nS)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c1)+24)) = uint8(nT)
	goto bY
bZ:
	m.StepsLeft = b - 1
	nV = Fn3395(m, c1)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		goto b2
	}
	iN = nV
	goto b0
b1:
	iP = iN
	goto x
U:
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(c2)
	goto V
W:
	m.StepsLeft = b - 1
	oc = Fn3395(m, l)
	a = m.M
	b = m.StepsLeft
	iQ = 1
	od = m.G1
	if od == iQ {
		aY = b7
		aZ = cW
		a0 = bD
		a1 = dW
		a2 = ej
		a3 = c2
		a4 = cX
		a5 = dX
		a6 = dY
		a7 = cY
		a8 = ek
		a9 = dZ
		bB = e0
		ba = b8
		bb = d0
		bc = d1
		bd = l
		be = ct
		bf = d2
		bg = e4
		bh = d3
		bi = d4
		bj = ed
		bk = cZ
		bl = d5
		bm = ee
		bn = ef
		bo = e5
		bC = e1
		bp = eg
		bq = eh
		br = ei
		bs = e6
		bt = d6
		bu = d7
		bv = d8
		bw = d9
		bx = ea
		by = eb
		bz = iQ
		goto a
	}
	iR = oc
	goto X
Y:
	gF = 0
	*(*uint16)(unsafe.Add(a, uint32(cX)+18)) = uint16(gF)
	of = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(of))))
	if 11 <= fa {
		goto b3
	}
	iZ = cY
	me = e0
	i0 = gF
b4:
	gI = gF
	gJ = iZ
	fb = base.B2i32(e9 == 0)
	h9 = me
	c3 = i0
	gK = fa
	gL = cZ + 1
	goto Z
b3:
	mb = base.I64_extend_i32_u(fa) & 65535
	iU = 40
	if 256 <= uint32(fa) {
		goto b5
	}
	gG = iU
	gr = mb
b6:
	if 16 <= uint64(gr) {
		goto b7
	}
	gH = gG
	h8 = gr
b8:
	og = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(h8)&7<<1)+uint32(_consts[30]))))
	iZ = gH
	me = h8
	i0 = gH + og - 43
	goto b4
b5:
	iV = iU
	h6 = mb
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = int64(uint64(h6) >> 4)
	iW = iV + 40
	if 4095 < uint64(h6) {
		iV = iW
		h6 = mc
		goto b9
	}
	gG = iW
	gr = mc
	goto b6
b7:
	iX = gG
	h7 = gr
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = int64(uint64(h7) >> 1)
	iY = iX + 10
	if 31 < uint64(h7) {
		iX = iY
		h7 = md
		goto ca
	}
	gH = iY
	h8 = md
	goto b8
aa:
	if fb != 0 {
		cQ = b7
		cl = cW
		bQ = bD
		cR = dW
		aW = gI
		eY = e9
		k = cX
		dy = dX
		dz = dY
		dA = gJ
		dB = fb
		dC = dZ
		dV = h9
		aX = b8
		dD = d0
		dE = d1
		ab = l
		dF = ct
		dG = ec
		dH = d2
		dI = c3
		dJ = d3
		dK = d4
		cm = ed
		cn = cZ
		dL = d5
		co = ee
		cp = ef
		dM = gK
		cV = e1
		cq = eg
		cS = eh
		cT = ei
		cU = gL
		dN = d6
		dO = d7
		dP = d8
		dQ = d9
		dR = ea
		dS = eb
		goto i
	}
	el = base.I32_extend16_s(c3)
	i1 = 31
	i2 = 49
	i3 = 0
	i4 = i3
	i5 = i3
	i6 = el
	i7 = c3 + 1
	i8 = c3 & 65535
	i9 = el + i1
	ja = el + i2
	jb = el - i1
	jc = el - i2
	goto ab
ad:
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	gM = base.B2i32(jg == 256)
	i = jg
	goto ae
af:
	if gM == 0 {
		goto cb
	}
cc:
	ol = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gN = int32(*(*int16)(unsafe.Add(a, uint32(ol+j<<1))))
	jh = 0
	ji = base.B2i32(gN < jh)
	if ji == jh {
		goto cd
	}
	if gN == -1 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = 0
		bJ = e
		al = c
		am = ji
		an = c4
		ao = i
		ap = N
		aq = c5
		aQ = gs
		ar = j
		as = cv
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
y:
	em = 0
	cr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	mf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	oo = base.B2i32(cr&mf != 0)
	if cr&mf != 0 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = em
		bJ = e
		al = c
		am = oo
		an = c4
		ao = i
		ap = N
		aq = c5
		aQ = cr
		ar = j
		as = cv
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	if i == 16 {
		goto ce
	}
cf:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if c6&88 == 0 {
		gP = cv
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	oq = base.B2i32(b9&3 == 0)
	if b9&3 == 0 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = em
		bJ = e
		al = c
		am = gO
		an = c6
		ao = i
		ap = N
		aq = oq
		aQ = cr
		ar = j
		as = b9
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(gO)+36))
	or = base.B2i32(fc != jl)
	if fc != jl {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = em
		bJ = e
		al = c
		am = or
		an = c6
		ao = i
		ap = N
		aq = fc
		aQ = cr
		ar = j
		as = b9
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	if c6&24 == 0 {
		gP = b9
		goto z
	}
	jm = b9 & 2
	if jm != 0 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = em
		bJ = e
		al = c
		am = jm
		an = c6
		ao = i
		ap = N
		aq = fc
		aQ = cr
		ar = j
		as = b9
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	gP = b9
z:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	if os != 0 {
		goto cg
	}
ch:
	jn = 1
ci:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	ou = jn | jo
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(ou)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(j)
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	en = base.B2i32(uint32(q) < uint32(ov))
	fd = jo
	c7 = c6
	eo = q
	e2 = cr
	bE = gP
	goto ag
cb:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ok&128 == 0 {
		goto y
	}
	goto cc
cd:
	om = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(om)+4))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(jj+gN*12)+4)))
	if on&15 == 0 {
		goto y
	}
	ah = r
	ai = n
	aj = g
	ak = o
	Z = 0
	bJ = e
	al = c
	am = jj
	an = c4
	ao = i
	ap = N
	aq = c5
	aQ = gs
	ar = j
	as = cv
	at = B
	aa = t
	au = s
	av = C
	aw = bK
	ax = D
	ay = u
	az = T
	aA = p
	aB = q
	aC = O
	aD = E
	aE = v
	aF = F
	aR = A
	aG = G
	aH = w
	aI = x
	aJ = y
	aK = H
	aL = z
	aM = I
	aN = J
	aO = K
	aP = L
	goto b
ce:
	op = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	jk = op & 256
	if jk != 0 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = em
		bJ = e
		al = c
		am = jk
		an = c4
		ao = i
		ap = N
		aq = c5
		aQ = cr
		ar = j
		as = cv
		at = B
		aa = t
		au = s
		av = C
		aw = bK
		ax = D
		ay = u
		az = T
		aA = p
		aB = q
		aC = O
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	goto cf
cg:
	ot = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	if j == ot-1 {
		jn = 2
		goto ci
	}
	goto ch
ah:
	jp = ow
	goto ai
aj:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(C == 2) != 0 {
		goto cj
	}
	gQ = en
ck:
	oA = m.G1
	if oA != 0 {
		goto cl
	}
	jq = 0
	jr = base.B2i32(gQ == jq)
	if jr == jq {
		goto cm
	}
	rL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	js = jr
	mg = rL
	jt = oB
cn:
	ju = js
	b2 = jt
	ia = mg
	goto ak
cj:
	m.StepsLeft = b - 1
	oy = Fn3439(m, p, c, y)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		aY = r
		aZ = n
		a0 = g
		a1 = o
		a2 = en
		a3 = e
		a4 = c
		a5 = fd
		a6 = c7
		a7 = i
		a8 = N
		a9 = eo
		bB = e2
		ba = j
		bb = bE
		bc = B
		bd = t
		be = s
		bf = bK
		bg = D
		bh = u
		bi = T
		bj = p
		bk = q
		bl = O
		bm = E
		bn = v
		bo = F
		bC = A
		bp = G
		bq = w
		br = x
		bs = y
		bt = H
		bu = z
		bv = I
		bw = J
		bx = K
		by = L
		bz = 2
		goto a
	}
	gQ = oy
	goto ck
cl:
	js = gQ
	mg = e2
	jt = eo
	goto cn
cm:
	cQ = r
	cl = n
	bQ = g
	cR = o
	aW = 0
	eY = e
	k = c
	dy = fd
	dz = c7
	dA = i
	dB = N
	dC = eo
	dV = e2
	aX = j
	dD = bE
	dE = B
	ab = t
	dF = s
	dG = C
	dH = bK
	dI = D
	dJ = u
	dK = T
	cm = p
	cn = q
	dL = O
	co = E
	cp = v
	dM = F
	cV = A
	cq = G
	cS = w
	cT = x
	cU = y
	dN = H
	dO = z
	dP = I
	dQ = J
	dR = K
	dS = L
	goto i
al:
	jv = 1
	jw = b2 + jv
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(jw)
	jx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jx+b2<<2))) = e
	rM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	mh = (A | rM) & (ia ^ -1)
	*(*int64)(unsafe.Add(a, uint32(c))) = mh
	gR = jw
	gS = base.B2i32(i&jv == 0)
	S = mh
	bF = jx
	goto am
an:
	if gS == 0 {
		goto co
	}
	if i&130 != 0 {
		goto cp
	}
	if i&256 != 0 {
		goto cq
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)))
	fv = *(*int32)(unsafe.Add(a, uint32(o2)+12))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if ke == 176 {
		goto cr
	}
	kf = ke
cs:
	g8 = kf & 255
	if g8 != 177 {
		goto ct
	}
	kg = fv
cu:
	o5 = *(*int32)(unsafe.Add(a, uint32(kg)+20))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	fw = o6
cv:
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	fx = o7 - j
	o8 = base.B2i32(fw < fx)
	if fw < fx {
		goto cw
	}
	g9 = fx
cx:
	fy = base.B2i32(g9 < 2)
	ha = g8
	hb = fx
	hc = o8
	hd = 1
	bH = g9
	goto ao
co:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	if oE&16 != 0 {
		goto cy
	}
	ez = 0
	gY = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	fo = base.B2i32(gY == ez)
	if gY == ez {
		bG = ez
		cw = c7
		cx = fo
		cs = S
		cy = bE
		cb = bF
		cc = O
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(gY)))
	if ca == 0 {
		bG = ez
		cw = ca
		cx = fo
		cs = S
		cy = bE
		cb = bF
		cc = O
		goto g
	}
	gt = base.I64_extend_i32_s(ca)
	if 8 <= uint32(ca) {
		goto cz
	}
	if ca == 1 {
		bG = ez
		cw = ca
		cx = fo
		cs = gt
		cy = bE
		cb = bF
		cc = O
		goto g
	}
	jP = 40
	id = gt
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mk = id << 1
	jQ = jP - 10
	if uint64(id) < 4 {
		jP = jQ
		id = mk
		goto cA
	}
	g0 = jQ
	gv = mk
A:
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(gv)&7<<1)+uint32(_consts[30]))))
	bG = base.I32_extend16_s(oO + g0 - 10)
	cw = ca
	cx = fo
	cs = gv
	cy = bE
	cb = bF
	cc = O
g:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+55)))
	if oP&128 == 0 {
		fp = cx
		gy = cs
		fq = cy
		goto o
	}
	if u < 10 {
		fp = cx
		gy = cs
		fq = cy
		goto o
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(oQ+j<<1))))
	if 11 <= bG {
		goto cB
	}
	g2 = cw
	e3 = cs
	jY = 0
cC:
	jZ = eA - (bG + z)
	if (jY+jZ+10)&32768 == 0 {
		fp = jZ
		gy = e3
		fq = eA
		goto o
	}
	j0 = 0
	oT = base.B2i32(1 < o)
	if 1 < o {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = j0
		bJ = e
		al = c
		am = bG
		an = g2
		ao = i
		ap = N
		aq = oT
		aQ = e3
		ar = j
		as = eA
		at = B
		aa = t
		au = s
		av = C
		aw = cb
		ax = D
		ay = u
		az = bR
		aA = p
		aB = q
		aC = cc
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+122)))
	g3 = oU & 2
	if g3 != 0 {
		ah = r
		ai = n
		aj = g
		ak = o
		Z = j0
		bJ = e
		al = c
		am = bG
		an = g2
		ao = i
		ap = N
		aq = g3
		aQ = e3
		ar = j
		as = eA
		at = B
		aa = t
		au = s
		av = C
		aw = cb
		ax = D
		ay = u
		az = bR
		aA = p
		aB = q
		aC = cc
		aD = E
		aE = v
		aF = F
		aR = A
		aG = G
		aH = w
		aI = x
		aJ = y
		aK = H
		aL = z
		aM = I
		aN = J
		aO = K
		aP = L
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = oV | 1048576
	fp = g3
	gy = e3
	fq = eA
o:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j2 = j1 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j2
	cB = j1
	ae = bG
	af = j2
	X = N
	cg = fp
	bA = gy
	aS = fq
	aT = B
	bP = cb
	aU = bR
	aV = cc
	goto e
cy:
	gT = 46
	fe = gR & 65535
	jy = base.B2i32(uint32(fe) < 2)
	if uint32(fe) < 2 {
		bG = gT
		cw = c7
		cx = b2
		cs = S
		cy = bE
		cb = bF
		cc = jy
		goto g
	}
	if fe == 2 {
		goto cD
	}
	jA = 1
	jB = fe - jA
	ff = jB & -2
	jC = 0
	fg = bF
	fh = jC
	gU = gT
	jD = jC
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(fg)))
	if gV == 0 {
		ep = fh
		fi = gU
		goto B
	}
	oF = *(*int32)(unsafe.Add(a, uint32(gV)))
	if bR != oF {
		ep = fh
		fi = gU
		goto B
	}
	oG = *(*int32)(unsafe.Add(a, uint32(gV)+28))
	oH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if oG == oH {
		goto cF
	}
	jE = fh
cG:
	ep = jE
	fi = 0
B:
	gW = *(*int32)(unsafe.Add(a, uint32(fg+4)))
	if gW == 0 {
		eq = ep
		er = fi
		goto C
	}
	oI = *(*int32)(unsafe.Add(a, uint32(gW)))
	if bR != oI {
		eq = ep
		er = fi
		goto C
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(gW)+28))
	oK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if oJ == oK {
		goto cH
	}
	jF = ep
cI:
	eq = jF
	er = 0
C:
	es = jD + 2
	jG = base.B2i32(ff != es)
	if ff != es {
		fg = fg + 8
		fh = eq
		gU = er
		jD = es
		goto cE
	}
	if jB&jA == 0 {
		fn = eq
		eu = er
		ev = es
		ew = jG
		ex = bF
		ey = ff
		goto p
	}
	fj = eq
	gX = er
	et = es
	fk = jG
	fl = ff
cJ:
	fm = *(*int32)(unsafe.Add(a, uint32(bF+et<<2)))
	oL = base.B2i32(fm == 0)
	if fm == 0 {
		fn = fj
		eu = gX
		ev = et
		ew = fk
		ex = oL
		ey = fl
		goto p
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fm)))
	jI = base.B2i32(bR != jH)
	if bR != jH {
		fn = fj
		eu = gX
		ev = et
		ew = fk
		ex = jI
		ey = fl
		goto p
	}
	oM = *(*int32)(unsafe.Add(a, uint32(fm)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if oM == oN {
		goto cK
	}
	jJ = fj
cL:
	fn = jJ
	eu = 0
	ev = et
	ew = fk
	ex = jI
	ey = fl
p:
	if fn == 0 {
		bG = eu
		cw = ev
		cx = b2
		cs = S
		cy = ew
		cb = ex
		cc = ey
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(b2)
	ah = r
	ai = n
	aj = g
	ak = o
	Z = 0
	bJ = e
	al = c
	am = eu
	an = ev
	ao = i
	ap = N
	aq = b2
	aQ = S
	ar = j
	as = ew
	at = B
	aa = t
	au = s
	av = C
	aw = ex
	ax = D
	ay = u
	az = bR
	aA = p
	aB = q
	aC = ey
	aD = E
	aE = v
	aF = F
	aR = A
	aG = G
	aH = w
	aI = x
	aJ = y
	aK = H
	aL = z
	aM = I
	aN = J
	aO = K
	aP = L
	goto b
cD:
	jz = 0
	fj = jz
	gX = gT
	et = jz
	fk = bE
	fl = jy
	goto cJ
cF:
	jE = 1
	goto cG
cH:
	jF = 1
	goto cI
cK:
	jJ = 1
	goto cL
cz:
	jK = 40
	if 256 <= uint32(ca) {
		goto cM
	}
	gZ = jK
	gu = gt
cN:
	if uint64(gu) < 16 {
		g0 = gZ
		gv = gu
		goto A
	}
	jN = gZ
	ic = gu
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = int64(uint64(ic) >> 1)
	jO = jN + 10
	if 31 < uint64(ic) {
		jN = jO
		ic = mj
		goto cO
	}
	g0 = jO
	gv = mj
	goto A
cM:
	jL = jK
	ib = gt
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = int64(uint64(ib) >> 4)
	jM = jL + 40
	if 4095 < uint64(ib) {
		jL = jM
		ib = mi
		goto cP
	}
	gZ = jM
	gu = mi
	goto cN
cB:
	ml = base.I64_extend_i32_u(bG)
	jR = 40
	if 256 <= uint32(bG) {
		goto cQ
	}
	g1 = jR
	gw = ml
cR:
	if 16 <= uint64(gw) {
		goto cS
	}
	jW = g1
	jX = cw
	ig = gw
cT:
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ig)&7<<1)+uint32(_consts[30]))))
	g2 = jX
	e3 = ig
	jY = (oS + jW - 43) & 65535
	goto cC
cQ:
	jS = jR
	ie = ml
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = int64(uint64(ie) >> 4)
	jT = jS + 40
	if 4095 < uint64(ie) {
		jS = jT
		ie = mm
		goto cU
	}
	g1 = jT
	gw = mm
	goto cR
cS:
	jU = g1
	gx = gw
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = jU + 10
	oR = base.B2i32(31 < uint64(gx))
	mn = int64(uint64(gx) >> 1)
	if 31 < uint64(gx) {
		jU = jV
		gx = mn
		goto cV
	}
	jW = jV
	jX = oR
	ig = mn
	goto cT
cp:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j4 = 1
	fr = j3 | j4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fr
	g4 = 4097
	g5 = j << (uint(j4) % 32)
	oW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(g5+oW))))
	j5 = base.B2i32(cz == -1)
	if cz == -1 {
		fs = g4
		ft = j5
		fu = cz
		goto q
	}
	if o != 0 {
		eB = fr
		eC = j5
		eD = cz
		goto r
	}
	oX = base.B2i32(cz < 0)
	if cz < 0 {
		eB = fr
		eC = oX
		eD = cz
		goto r
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	oY = base.B2i32(j != cd-1)
	if j != cd-1 {
		eB = fr
		eC = oY
		eD = cd
		goto r
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+55)))
	j6 = oZ & 8
	if j6 != 0 {
		fs = g4
		ft = j6
		fu = cd
		goto q
	}
	o0 = base.B2i32(cd != 1)
	if cd != 1 {
		g7 = o0
		goto D
	}
	o1 = base.B2i32(i&2 == 0)
	if i&2 == 0 {
		g7 = o1
		goto D
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	if g6 != 0 {
		fs = g4
		ft = g6
		fu = cd
		goto q
	}
	g7 = g6
D:
	fs = 65537
	ft = g7
	fu = cd
q:
	j7 = fs | j3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j7
	eB = j7
	eC = ft
	eD = fu
r:
	j8 = 0
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+25)))
	ka = base.B2i32(uint32(j9) < 2)
	if uint32(j9) < 2 {
		cB = ka
		ae = j8
		af = eB
		X = N
		cg = eC
		bA = S
		aS = eD
		aT = B
		bP = g5
		aU = T
		aV = O
		goto e
	}
	kb = eB | 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kb
	cB = ka
	ae = j8
	af = kb
	X = N
	cg = eC
	bA = S
	aS = eD
	aT = B
	bP = g5
	aU = T
	aV = O
	goto e
cq:
	kc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kd = kc | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kd
	cB = kc
	ae = 0
	af = kd
	X = N
	cg = b2
	bA = S
	aS = bE
	aT = B
	bP = bF
	aU = T
	aV = O
	goto e
cr:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+2)))
	kf = o3
	goto cs
ct:
	if g8 != 139 {
		fw = 1
		goto cv
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	kg = o4
	goto cu
cw:
	g9 = fw
	goto cx
ap:
	if fy != 0 {
		bS = fy
		bM = ha
		bN = hb
		bT = hc
		Q = hd
		U = bE
		bO = B
		V = bF
		W = T
		goto c
	}
	pa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	kh = 1
	ac = pa
	goto aq
as:
	he = ad << 4
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	pc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(he+pd)+8))
	P = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if pe&16 != 0 {
		goto cW
	}
	c8 = P
cX:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	pg = base.B2i32(kn != 168)
	if kn != 168 {
		bS = P
		bM = c8
		bN = bL
		bT = pg
		Q = ad
		U = ce
		bO = fz
		V = ac
		W = fA
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	ph = base.B2i32(ac != ko)
	if ac != ko {
		bS = P
		bM = c8
		bN = bL
		bT = ph
		Q = ad
		U = ce
		bO = fz
		V = ac
		W = fA
		goto c
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+32)))
	pi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = ad + j
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(pi+c9<<1))))
	pj = base.B2i32(eE != kp)
	if eE != kp {
		bS = P
		bM = c8
		bN = bL
		bT = eE
		Q = ad
		U = ce
		bO = pj
		V = ac
		W = c9
		goto c
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(c9+kq))))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(j+kq))))
	pk = base.B2i32(kr != ks)
	if kr != ks {
		bS = P
		bM = c8
		bN = bL
		bT = eE
		Q = ad
		U = ce
		bO = pk
		V = ac
		W = c9
		goto c
	}
	eF = base.I32_extend16_s(eE)
	m.StepsLeft = b - 1
	hf = Fn3220(m, bL)
	a = m.M
	b = m.StepsLeft
	pl = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(he+pl)+8))
	m.StepsLeft = b - 1
	fB = Fn3220(m, pm)
	a = m.M
	b = m.StepsLeft
	if hf < 65 {
		goto E
	}
	if fB < 65 {
		goto E
	}
	kt = 67
	if 66 < uint32(fB) {
		goto cY
	}
	ku = 65
cZ:
	if 66 < uint32(hf) {
		goto c0
	}
	kv = ku
c1:
	hg = kv
c2:
	kx = 68
	if eF < 0 {
		hh = kx
		fC = eF
		goto F
	}
	ky = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pn = int32(*(*int16)(unsafe.Add(a, uint32(ky)+34)))
	if pn <= eF {
		hh = kx
		fC = eF
		goto F
	}
	kz = eF * 12
	po = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(kz+po)+5)))
	hh = pp
	fC = kz
F:
	hi = 255
	hj = hh & hi
	pq = base.B2i32(hj != hg&hi)
	if hj != hg&hi {
		bS = P
		bM = hj
		bN = bL
		bT = pq
		Q = ad
		U = ce
		bO = fC
		V = ac
		W = c9
		goto c
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if hk == 139 {
		eG = P
		fD = fC
		goto s
	}
	if hk == 176 {
		goto c3
	}
	kA = hk
c4:
	hl = kA & 255
	hm = base.B2i32(hl == 177)
	if hl == 177 {
		goto c5
	}
	if hl != 139 {
		eG = P
		fD = hm
		goto s
	}
	ps = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kB = ps
c6:
	pt = *(*int32)(unsafe.Add(a, uint32(kB)+20))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	if pu < 2 {
		eG = P
		fD = hm
		goto s
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if pv == 139 {
		goto c7
	}
	kC = P
c8:
	px = *(*int32)(unsafe.Add(a, uint32(kC)+20))
	py = *(*int32)(unsafe.Add(a, uint32(he+px)+8))
	eG = py
	fD = hm
s:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+5)))
	kD = pz & 4
	if kD != 0 {
		goto c9
	}
	hn = bL
da:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+5)))
	ho = eG
	cA = hn
	da = bL
	fE = base.B2i32(pA&2 == 0)
	db = kD
	cf = fD
	b3 = c9
	goto at
cW:
	pf = *(*int32)(unsafe.Add(a, uint32(P)+20))
	c8 = pf
	goto cX
E:
	if fB < 65 {
		goto db
	}
	kw = fB
dc:
	hg = kw | 64
	goto c2
cY:
	ku = kt
	goto cZ
c0:
	kv = kt
	goto c1
db:
	kw = hf
	goto dc
c3:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	kA = pr
	goto c4
c5:
	kB = P
	goto c6
c7:
	pw = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kC = pw
	goto c8
c9:
	hn = eG
	goto da
au:
	if fE == 0 {
		goto dd
	}
	if db != 0 {
		goto de
	}
	eH = ho
df:
	kE = 0
	kF = base.B2i32(eH == kE)
	if kF == kE {
		goto dg
	}
	kG = kF
dh:
	fF = eH
	fG = kG
	goto av
dd:
	eI = cA
	fI = da
	eJ = fE
	goto t
de:
	eH = da
	goto df
dg:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+5)))
	hp = pC & 2
	if hp != 0 {
		eI = eH
		fI = da
		eJ = hp
		goto t
	}
	kG = hp
	goto dh
aw:
	m.StepsLeft = b - 1
	pE = Fn2555(m, s, cA)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		aY = r
		aZ = n
		a0 = g
		a1 = o
		a2 = fF
		a3 = e
		a4 = c
		a5 = cA
		a6 = da
		a7 = i
		a8 = fG
		a9 = ad
		bB = S
		ba = j
		bb = db
		bc = cf
		bd = t
		be = s
		bf = ac
		bg = D
		bh = u
		bi = b3
		bj = p
		bk = q
		bl = bH
		bm = E
		bn = v
		bo = F
		bC = A
		bp = G
		bq = w
		br = x
		bs = y
		bt = H
		bu = z
		bv = I
		bw = J
		bx = K
		by = L
		bz = 3
		goto a
	}
	fH = pE
	goto ax
ay:
	kH = pG
	goto az
aB:
	m.StepsLeft = b - 1
	pI = Fn2555(m, s, eI)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		aY = r
		aZ = n
		a0 = g
		a1 = o
		a2 = eI
		a3 = e
		a4 = c
		a5 = cA
		a6 = fI
		a7 = i
		a8 = eJ
		a9 = ad
		bB = S
		ba = j
		bb = db
		bc = cf
		bd = t
		be = s
		bf = ac
		bg = D
		bh = u
		bi = b3
		bj = p
		bk = q
		bl = bH
		bm = E
		bn = v
		bo = F
		bC = A
		bp = G
		bq = w
		br = x
		bs = y
		bt = H
		bu = z
		bv = I
		bw = J
		bx = K
		by = L
		bz = 4
		goto a
	}
	eK = pI
	goto aC
aD:
	kI = base.B2i32(eK == 0)
	if eK == 0 {
		bS = kI
		bM = cA
		bN = eK
		bT = eJ
		Q = ad
		U = db
		bO = cf
		V = ac
		W = b3
		goto c
	}
	kJ = kI
	goto aE
aF:
	pM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	pN = *(*int32)(unsafe.Add(a, uint32(pM+b3<<2)))
	pO = *(*int32)(unsafe.Add(a, uint32(hq)))
	fJ = pN
	dc = pO
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	hr = base.B2i32(eL != eM)
	if hr == 0 {
		goto dj
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[31]))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[31]))))
	pP = base.B2i32(kN != ht)
	if kN != ht {
		bS = fJ
		bM = ht
		bN = dc
		bT = pP
		Q = ad
		U = eM
		bO = cf
		V = ac
		W = b3
		goto c
	}
dk:
	kO = 1
	fJ = fJ + kO
	dc = dc + kO
	goto di
dj:
	if eL != 0 {
		goto dk
	}
	hs = ad + 1
	kM = base.B2i32(bH != hs)
	if bH != hs {
		ki = kM
		kj = eL
		kk = dc
		kl = hr
		ad = hs
		km = eM
		fz = cf
		fA = b3
		goto ar
	}
	bS = kM
	bM = eL
	bN = dc
	bT = hr
	Q = bH
	U = eM
	bO = cf
	V = ac
	W = b3
	goto c
aG:
	pR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fK = pR
	fL = base.B2i32(i&36 == 0)
	goto aH
aI:
	if fL != 0 {
		eN = fK
		hw = bM
		kV = bN
		hx = fL
		hy = bO
		goto aN
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(Q)
	hu = fK | 34
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hu
	dd = 0
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	pT = base.B2i32(kP&1 == dd)
	if kP&1 == dd {
		cB = pT
		ae = dd
		af = hu
		X = e
		cg = Q
		bA = S
		aS = U
		aT = dd
		bP = V
		aU = W
		aV = bH
		goto e
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	fM = pU + 1
	fN = dd
	fO = hu
	fP = e
	fQ = dd
	goto aJ
aK:
	m.StepsLeft = b - 1
	pW = Fn3439(m, p, c, fM)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		aY = r
		aZ = n
		a0 = g
		a1 = o
		a2 = fM
		a3 = e
		a4 = c
		a5 = fN
		a6 = fO
		a7 = i
		a8 = fP
		a9 = Q
		bB = S
		ba = j
		bb = U
		bc = fQ
		bd = t
		be = s
		bf = V
		bg = D
		bh = u
		bi = W
		bj = p
		bk = q
		bl = bH
		bm = E
		bn = v
		bo = F
		bC = A
		bp = G
		bq = w
		br = x
		bs = y
		bt = H
		bu = z
		bv = I
		bw = J
		bx = K
		by = L
		bz = 5
		goto a
	}
	hv = pW
	goto aL
aM:
	if hv == 0 {
		pZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
		kQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
		kR = e + 48
		*(*int32)(unsafe.Add(a, uint32(pZ+kQ<<2))) = kR
		kS = 1
		p0 = kQ + kS
		*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(p0)
		kT = *(*int32)(unsafe.Add(a, uint32(c)+40))
		kU = kT | 16
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = kU
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(kS)
		cB = kT
		ae = 0
		af = kU
		X = e
		cg = Q
		bA = S
		aS = U
		aT = kR
		bP = V
		aU = W
		aV = bH
		goto e
	}
	cQ = r
	cl = n
	bQ = g
	cR = o
	aW = 0
	eY = e
	k = c
	dy = fN
	dz = fO
	dA = i
	dB = fP
	dC = Q
	dV = S
	aX = j
	dD = U
	dE = fQ
	ab = t
	dF = s
	dG = C
	dH = V
	dI = D
	dJ = u
	dK = W
	cm = p
	cn = q
	dL = bH
	co = E
	cp = v
	dM = F
	cV = A
	cq = G
	cS = w
	cT = x
	cU = y
	dN = H
	dO = z
	dP = I
	dQ = J
	dR = K
	dS = L
	goto i
aO:
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	hz = eN | 18
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hz
	p2 = base.B2i32(eN&32 == 0)
	if eN&32 == 0 {
		ld = p2
		le = hw
		lf = hz
		lg = hx
		lh = Q
		mo = S
		li = U
		lj = hy
		lk = V
		ll = W
		lm = bH
		goto aR
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	kW = p3 + p4<<2 - 8
	p5 = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = kW
	kY = 0
	kZ = hz
	k0 = p5
	k1 = e
	goto aP
aQ:
	if af&2 != 0 {
		goto dl
	}
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	k7 = p8 + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(k7)
	hA = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	p9 = base.B2i32(0 < hA)
	if 0 < hA {
		hC = p9
		hD = bP
		goto G
	}
	hB = j << 1
	qa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k8 = int32(*(*int16)(unsafe.Add(a, uint32(hB+qa))))
	k9 = base.B2i32(k8 < 0)
	if k8 < 0 {
		hC = k9
		hD = hB
		goto G
	}
	la = hA - ae
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	hG = la
	hH = ae
	hI = af
	hJ = i
	hK = X
	hL = k9
	ih = bA
	hM = aS
	hN = aT
	hO = hB
	hP = aU
	hQ = aV
	f2 = la + qb
	goto v
dl:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if X == 0 {
		goto dm
	}
	k2 = int32(*(*int16)(unsafe.Add(a, uint32(X)+8)))
	k3 = 0
	k4 = base.B2i32(k3 < k2)
	if k4 == k3 {
		goto dn
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+10)))
	k5 = p7 & 128
	if k5 != 0 {
		goto do
	}
	k6 = cC - 20
dp:
	eO = cC
	fR = ae
	fS = af
	cD = X
	fT = k5
	gz = bA
	fU = aS
	bU = aT
	fV = bP
	fW = aU
	fX = aV
	ch = k6
	goto k
dm:
	eO = cC
	fR = ae
	fS = af
	cD = 0
	fT = cg
	gz = bA
	fU = aS
	bU = aT
	fV = bP
	fW = aU
	fX = aV
	ch = cC
	goto k
dn:
	eO = cC
	fR = ae
	fS = af
	cD = X
	fT = k4
	gz = bA
	fU = aS
	bU = aT
	fV = bP
	fW = aU
	fX = aV
	ch = cC + k2
	goto k
do:
	k6 = cC
	goto dp
G:
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	qd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lb = qd + k7&65535<<1
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(lb))))
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(lb-2))))
	hE = qc + (qe - qf)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(hE)
	lc = base.B2i32(i&256 == 0)
	if i&256 == 0 {
		b4 = r
		b5 = n
		bI = g
		cF = o
		lG = lc
		bV = hE
		Y = c
		hR = ae
		f3 = af
		lH = i
		de = X
		lI = hC
		dT = bA
		df = j
		dg = aS
		dh = aT
		di = t
		R = s
		dj = C
		dk = hD
		ci = D
		b6 = u
		dl = aU
		dm = p
		dn = q
		do = aV
		cj = E
		dp = v
		cG = F
		dU = A
		dq = G
		dr = w
		ds = x
		dt = y
		cH = H
		du = z
		cI = I
		cJ = J
		cK = K
		cL = L
		goto a7
	}
	hG = lc
	hH = ae
	hI = af
	hJ = i
	hK = X
	hL = hC
	ih = bA
	hM = aS
	hN = aT
	hO = hD
	hP = aU
	hQ = aV
	f2 = hE + 10
	goto v
aS:
	lp = ld
	lq = le
	lr = lg
	ls = lj
	lt = e
	goto aT
aU:
	lC = eO
	lD = i
	lE = fT
	lF = ch
	goto a4
aV:
	cE = ch + hF
	eP = hF
	goto u
aW:
	lv = ch
	goto aX
aY:
	lx = cE - 20
	goto aZ
a0:
	f1 = ly
	goto a1
a2:
	lB = f0
	goto a3
a5:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(f2)
	goto a6
a8:
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+55)))
	lJ = 3
	if qo&lJ == lJ {
		goto dq
	}
	qp = int32(*(*int16)(unsafe.Add(a, uint32(bI)+48)))
	qq = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	qr = int32(*(*int16)(unsafe.Add(a, uint32(qq)+40)))
	qs = base.I32_div_s(qp*15, qr)
	eQ = qs + bV&65535 + 1
dr:
	cM = base.I32_extend16_s(eQ)
	if cM <= b6 {
		goto ds
	}
	if cJ < cM {
		bW = eQ
		goto h
	}
	if cI < cM {
		goto dt
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(cM-b6)+uint32(_consts[32]))))
	bW = qu + eQ
h:
	lK = f3 & 67109184
	if lK != 0 {
		cN = bW
		cO = f3
		cP = lK
		goto f
	}
	ag = base.I32_extend16_s(bW)
	bX = base.I32_extend16_s(bV + 16)
	f4 = base.B2i32(ag < bX)
	if f4 == 0 {
		goto du
	}
	if ag+49 < bX {
		goto dv
	}
	if ag+31 < bX {
		goto dw
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(bX-ag)+uint32(_consts[32]))))
	cN = bX + qw
	cO = ag
	cP = f4
f:
	hS = cF + hR
	lN = hS + bV
	*(*uint16)(unsafe.Add(a, uint32(Y)+22)) = uint16(lN)
	qx = cN + hS
	*(*uint16)(unsafe.Add(a, uint32(Y)+20)) = uint16(qx)
	qy = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	f5 = qy
	f6 = lN
	f7 = cO
	ck = hS
	bY = cP
	goto a9
dq:
	eQ = bV + 16
	goto dr
ds:
	if cM < cL {
		bW = ci
		goto h
	}
	if cM < cK {
		bW = cH
		goto h
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(b6-cM)+uint32(_consts[32]))))
	bW = ci + qt
	goto h
dt:
	bW = eQ + 1
	goto h
du:
	qv = base.B2i32(bX+49 < ag)
	if bX+49 < ag {
		cN = bW
		cO = ag
		cP = qv
		goto f
	}
	lL = base.B2i32(ag <= bX+31)
	if lL != 0 {
		lM = int32(*(*uint8)(unsafe.Add(a, uint32(ag-bX)+uint32(_consts[32]))))
		cN = lM + bW
		cO = ag
		cP = lM
		goto f
	}
	cN = bW + 1
	cO = ag
	cP = lL
	goto f
dv:
	cN = bX
	cO = ag
	cP = f4
	goto f
dw:
	cN = bV + 17
	cO = ag
	cP = f4
	goto f
ba:
	m.StepsLeft = b - 1
	Fn3465(m, f5, Y, cG)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		aY = b4
		aZ = b5
		a0 = bI
		a1 = cF
		a2 = f5
		a3 = bV
		a4 = Y
		a5 = f6
		a6 = f7
		a7 = ck
		a8 = de
		a9 = bY
		bB = dT
		ba = df
		bb = dg
		bc = dh
		bd = di
		be = R
		bf = dk
		bg = ci
		bh = b6
		bi = dl
		bj = dm
		bk = dn
		bl = do
		bm = cj
		bn = dp
		bo = cG
		bC = dU
		bp = dq
		bq = dr
		br = ds
		bs = dt
		bt = cH
		bu = du
		bv = cI
		bw = cJ
		bx = cK
		by = cL
		bz = 6
		goto a
	}
	goto bb
bc:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+15)))
	lO = 0
	lP = base.B2i32(qC&4 == lO)
	if lP == lO {
		goto dx
	}
dy:
	hT = lP
	goto bd
dx:
	qD = 0
	*(*uint16)(unsafe.Add(a, uint32(Y)+22)) = uint16(qD)
	goto dy
be:
	m.StepsLeft = b - 1
	qF = Fn3463(m, b4, Y)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		aY = b4
		aZ = b5
		a0 = bI
		a1 = cF
		a2 = hT
		a3 = bV
		a4 = Y
		a5 = f6
		a6 = f7
		a7 = ck
		a8 = de
		a9 = bY
		bB = dT
		ba = df
		bb = dg
		bc = dh
		bd = di
		be = R
		bf = dk
		bg = ci
		bh = b6
		bi = dl
		bj = dm
		bk = dn
		bl = do
		bm = cj
		bn = dp
		bo = cG
		bC = dU
		bp = dq
		bq = dr
		br = ds
		bs = dt
		bt = cH
		bu = du
		bv = cI
		bw = cJ
		bx = cK
		by = cL
		bz = 7
		goto a
	}
	f8 = qF
	goto bf
bg:
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	lQ = hU & 2
	if lQ != 0 {
		goto dz
	}
	lR = bV
dA:
	*(*uint16)(unsafe.Add(a, uint32(Y)+22)) = uint16(lR)
	f9 = hU & 16
	hV = lQ
	dv = hU
	goto bh
dz:
	lR = cj
	goto dA
bi:
	if f9 != 0 {
		gj = f9
		gk = hV
		gl = dv
		gm = ck
		gn = bY
		goto n
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+24)))
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+52)))
	qJ = base.B2i32(uint32(lS) <= uint32(dw))
	if uint32(lS) <= uint32(dw) {
		gj = dw
		gk = qJ
		gl = dv
		gm = ck
		gn = bY
		goto n
	}
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+50)))
	lT = base.B2i32(uint32(dw) < uint32(qK))
	if lT == 0 {
		goto dB
	}
	lW = lT
dC:
	ga = base.B2i32(uint32(dw) < 4)
	hW = lW
	eR = base.I32_extend16_s(ck)
	goto bj
dB:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+55)))
	lV = base.B2i32(lU&3 == 2)
	if lU&3 == 2 {
		gj = dw
		gk = lV
		gl = dv
		gm = ck
		gn = bY
		goto n
	}
	lW = lV
	goto dC
bk:
	if ga != 0 {
		eT = ga
		eU = hW
		eV = dv
		eW = bY
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(R)))
	qM = *(*int32)(unsafe.Add(a, uint32(gb)+320))
	if qM != 0 {
		goto dD
	}
dE:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+396))
	qO = base.B2i32(gc == 0)
	if gc == 0 {
		eT = gb
		eU = qO
		eV = gc
		eW = bY
		goto m
	}
	qP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dx = gb
	gd = base.B2i32(qP == 9)
	eS = gc
	goto bl
dD:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 9
	qN = *(*int32)(unsafe.Add(a, uint32(R)+40))
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = qN + 1
	goto dE
bm:
	if gd != 0 {
		hY = dx
		hZ = gd
		h0 = bY
		goto w
	}
	qR = *(*int32)(unsafe.Add(a, uint32(R)+104))
	hX = qR + 1
	*(*int32)(unsafe.Add(a, uint32(R)+104)) = hX
	ge = *(*int32)(unsafe.Add(a, uint32(dx)+404))
	lX = base.B2i32(uint32(hX) < uint32(ge))
	if uint32(hX) < uint32(ge) {
		eT = dx
		eU = lX
		eV = eS
		eW = ge
		goto m
	}
	qS = *(*int32)(unsafe.Add(a, uint32(dx)+400))
	gf = qS
	gg = lX
	gh = ge
	goto bn
bo:
	m.StepsLeft = b - 1
	qU = m.T0[eS].(func(*base.Module, int32) int32)(m, gf)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		aY = b4
		aZ = b5
		a0 = bI
		a1 = cF
		a2 = f8
		a3 = gf
		a4 = Y
		a5 = gg
		a6 = eS
		a7 = eR
		a8 = de
		a9 = gh
		bB = dT
		ba = df
		bb = dg
		bc = dh
		bd = di
		be = R
		bf = dk
		bg = ci
		bh = b6
		bi = dl
		bj = dm
		bk = dn
		bl = do
		bm = cj
		bn = dp
		bo = cG
		bC = dU
		bp = dq
		bq = dr
		br = ds
		bs = dt
		bt = cH
		bu = du
		bv = cI
		bw = cJ
		bx = cK
		by = cL
		bz = 8
		goto a
	}
	gi = qU
	goto bp
bq:
	qX = base.B2i32(gi == 0)
	if gi == 0 {
		hY = qX
		hZ = gg
		h0 = gh
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 9
	qY = *(*int32)(unsafe.Add(a, uint32(R)+40))
	lY = qY + 1
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = lY
	lZ = lY
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(R)+104)) = 0
	goto bt
bu:
	m.StepsLeft = b - 1
	q1 = Fn3467(m, b4, b5, bI, eR)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		aY = b4
		aZ = b5
		a0 = bI
		a1 = cF
		a2 = f8
		a3 = eT
		a4 = Y
		a5 = eU
		a6 = eV
		a7 = eR
		a8 = de
		a9 = eW
		bB = dT
		ba = df
		bb = dg
		bc = dh
		bd = di
		be = R
		bf = dk
		bg = ci
		bh = b6
		bi = dl
		bj = dm
		bk = dn
		bl = do
		bm = cj
		bn = dp
		bo = cG
		bC = dU
		bp = dq
		bq = dr
		br = ds
		bs = dt
		bt = cH
		bu = du
		bv = cI
		bw = cJ
		bx = cK
		by = cL
		bz = 9
		goto a
	}
	l4 = q1
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(Y)+22)) = uint16(cj)
	goto bx
by:
	m.StepsLeft = b - 1
	q5 = Fn3395(m, aa)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = Z
		a3 = bJ
		a4 = al
		a5 = am
		a6 = an
		a7 = ao
		a8 = ap
		a9 = aq
		bB = aQ
		ba = ar
		bb = as
		bc = at
		bd = aa
		be = au
		bf = aw
		bg = ax
		bh = ay
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bC = aR
		bp = aG
		bq = aH
		br = aI
		bs = aJ
		bt = aK
		bu = aL
		bv = aM
		bw = aN
		bx = aO
		by = aP
		bz = 10
		goto a
	}
	eX = q5
	goto bz
bA:
	if Z != 0 {
		cQ = ah
		cl = ai
		bQ = aj
		cR = ak
		aW = Z
		eY = eX
		k = al
		dy = am
		dz = an
		dA = ao
		dB = ap
		dC = aq
		dV = aQ
		aX = ar
		dD = as
		dE = at
		ab = aa
		dF = au
		dG = av
		dH = aw
		dI = ax
		dJ = ay
		dK = az
		cm = aA
		cn = aB
		dL = aC
		co = aD
		cp = aE
		dM = aF
		cV = aR
		cq = aG
		cS = aH
		cT = aI
		cU = aJ
		dN = aK
		dO = aL
		dP = aM
		dQ = aN
		dR = aO
		dS = aP
		goto i
	}
	if eX != 0 {
		r = ah
		n = ai
		g = aj
		o = ak
		jd = Z
		e = eX
		c = al
		je = am
		c4 = an
		jf = ao
		N = ap
		c5 = aq
		gs = aQ
		j = ar
		cv = as
		B = at
		t = aa
		s = au
		C = av
		bK = aw
		D = ax
		u = ay
		T = az
		p = aA
		q = aB
		O = aC
		E = aD
		v = aE
		F = aF
		A = aR
		G = aG
		w = aH
		x = aI
		y = aJ
		H = aK
		z = aL
		I = aM
		J = aN
		K = aO
		L = aP
		goto ac
	}
	goto bB
bC:
	*(*uint16)(unsafe.Add(a, uint32(k)+46)) = uint16(cq)
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cS)
	*(*uint16)(unsafe.Add(a, uint32(k)+26)) = uint16(cT)
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(k))) = cV
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = cp
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(cn)
	*(*uint16)(unsafe.Add(a, uint32(k)+22)) = uint16(co)
	if aX != cq {
		bZ = aW
		b0 = ab
		goto d
	}
	h1 = aX + 1
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+50)))
	if uint32(q9) <= uint32(h1) {
		bZ = aW
		b0 = ab
		goto d
	}
	if aX != cn {
		bZ = aW
		b0 = ab
		goto d
	}
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+55)))
	if ra&192 != 128 {
		bZ = aW
		b0 = ab
		goto d
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+121)))
	if rb&64 != 0 {
		bZ = aW
		b0 = ab
		goto d
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	rd = int32(*(*int16)(unsafe.Add(a, uint32(rc+h1<<1))))
	if rd < 42 {
		bZ = aW
		b0 = ab
		goto d
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+15)))
	if re&4 != 0 {
		bZ = aW
		b0 = ab
		goto d
	}
	gp = h1
	goto bD
bE:
	m.StepsLeft = b - 1
	rg = Fn3439(m, cm, k, cU)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		aY = cQ
		aZ = cl
		a0 = bQ
		a1 = cR
		a2 = aW
		a3 = gp
		a4 = k
		a5 = dy
		a6 = dz
		a7 = dA
		a8 = dB
		a9 = dC
		bB = dV
		ba = aX
		bb = dD
		bc = dE
		bd = ab
		be = dF
		bf = dH
		bg = dI
		bh = dJ
		bi = dK
		bj = cm
		bk = cn
		bl = dL
		bm = co
		bn = cp
		bo = dM
		bC = cV
		bp = cq
		bq = cS
		br = cT
		bs = cU
		bt = dN
		bu = dO
		bv = dP
		bw = dQ
		bx = dR
		by = dS
		bz = 11
		goto a
	}
	gq = rg
	goto bF
bG:
	if gq != 0 {
		bZ = gq
		b0 = ab
		goto d
	}
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	eZ = 1
	rk = rj + eZ
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(rk)
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(k)+46)))
	rm = rl + eZ
	*(*uint16)(unsafe.Add(a, uint32(k)+46)) = uint16(rm)
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+44)))
	rn = l5 + eZ
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(rn)
	ro = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ro | 32768
	l6 = 0
	rp = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(rp+l5<<2))) = l6
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+22)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(h2+aX<<(uint(eZ)%32)))))
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(h2+gp<<(uint(eZ)%32)))))
	h3 = rr - rs
	rt = rq - h3
	*(*uint16)(unsafe.Add(a, uint32(k)+22)) = uint16(rt)
	h4 = base.I32_extend16_s(cR + h3 + 5)
	h5 = l6
	l7 = h3
	l8 = h2
	goto bH
bI:
	m.StepsLeft = b - 1
	rv = Fn3467(m, cQ, cl, bQ, h4)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		aY = cQ
		aZ = cl
		a0 = bQ
		a1 = h4
		a2 = h5
		a3 = l7
		a4 = k
		a5 = dy
		a6 = dz
		a7 = l8
		a8 = dB
		a9 = dC
		bB = dV
		ba = aX
		bb = dD
		bc = dE
		bd = ab
		be = dF
		bf = dH
		bg = dI
		bh = dJ
		bi = dK
		bj = cm
		bk = cn
		bl = dL
		bm = co
		bn = cp
		bo = dM
		bC = cV
		bp = cq
		bq = cS
		br = cT
		bs = cU
		bt = dN
		bu = dO
		bv = dP
		bw = dQ
		bx = dR
		by = dS
		bz = 12
		goto a
	}
	goto bJ
bK:
	*(*uint16)(unsafe.Add(a, uint32(k)+46)) = uint16(aX)
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(aX)
	*(*uint16)(unsafe.Add(a, uint32(k)+22)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = cp
	goto bL
bM:
	m.G0 = b0 + 96
	m.StepsLeft = b
	return bZ
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, lo, lp, lq, lr, ls, U, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, z, hh, bR, hi, hj, hk, hl, hm, e9, X, P, v int32
	var cR, lG, lH, lI, lJ, lK, lL, lM, w, lN, lO, bS, lP, lQ, aZ, hn int32
	var fa, c, aO, bT, d, a0, lR, bU, ho, lS, lT, hp, fb, fc, fd, fe int32
	var lU, hq, hr, lV, lW, hs, aP, bV, ag, lX, ht, aF, cS, lY, cT, cU int32
	var lZ, hu, hv, l3, ff, fg, fh, fi, l4, fj, l5, l6, hw, bW, ah, Y int32
	var l7, hx, l8, cV, x, l9, fk, ma, mb, cW, cX, mc, hy, md, me, hz int32
	var mf, mg, mh, bX, fl, Q, mi, hA, mj, mk, ml, fm, mm, hB, hC, mn int32
	var hD, bY, hE, fn, cY, fo, fp, fq, cZ, hF, c0, c1, hG, a1, c2, mo int32
	var mp, mq, a2, mr, ms, al, mt, mu, mv, ax, mw, c3, mx, my, mz, hH int32
	var hI, hJ, hK, fr, c4, mA, hL, hM, hN, hO, hP, hQ, hR, mB, c5, c6 int32
	var bZ, b0, mC, mD, mE, mF, c7, mG, hS, mH, b1, mI, mJ, mK, mL, mM int32
	var b2, mN, mO, mP, mQ, mR, b3, hT, hU, hV, hW, mS, mT, mU, mV, mW int32
	var mX, mY, hX, mZ, fs, m0, hY, hZ, h0, h1, h2, c8, m1, h3, h4, c9 int32
	var aG, da, m2, m3, m4, ft, m5, m6, db, fu, m7, h5, m8, h6, m9, h7 int32
	var na, h8, nb, nc, nd, ne, nf, ng, b4, nh, ni, nj, nk, nl, fv, h9 int32
	var ia, fw, nm, fx, ib, nn, dc, fy, dd, de, no, np, nq, ic, id, df int32
	var fz, b5, dg, dh, nr, ie, ig, fA, b6, B, ns, a3, b7, a4, fB, b8 int32
	var di, fC, fD, ih, nt, b9, dj, fE, fF, fG, ii, nu, ij, ik, il, fH int32
	var im, in, io, ip, a5, ca, cb, dk, A, cc, cd, nv, iq, nw, nx, ny int32
	var aH, nz, ce, cf, nA, nB, ir, nC, nD, nE, fI, nF, ai, nG, is, nH int32
	var nI, it, iu, nJ, iv, dl, fJ, nK, nL, nM, iw, ix, dm, nN, nO, iy int32
	var dn, a6, nP, nQ, fK, nR, nS, nT, do, aI, R, aJ, aK, Z, nU, nV int32
	var nW, cg, nX, iz, iA, nY, nZ, fL, n0, dp, iB, dq, fM, n1, n2, n3 int32
	var iC, dr, n4, ch, n5, iD, fN, iE, iF, a7, ay, n6, n7, n8, ds, az int32
	var n9, iG, oa, ob, iH, oc, od, dt, oe, of, du, og, oh, oi, fO, oj int32
	var ok, ol, om, on, iI, iJ, iK, fP, oo, op, dv, oq, or, os, aQ, iL int32
	var iM, ot, ou, iN, iO, iP, iQ, ov, ow, dw, dx, ci, dy, ox, oy, oz int32
	var aR, oA, oB, oC, dz, oD, dA, oE, iR, dB, oF, fQ, a8, iS, iT, iU int32
	var iV, fR, iW, iX, iY, fS, iZ, i0, oG, cj, fT, i1, fU, a9, oH, oI int32
	var oJ, aA, oK, oL, i2, fV, oM, ck, cl, oN, oO, fW, oP, oQ, oR, oS int32
	var oT, dC, oU, oV, oW, oX, fX, fY, cm, i3, oY, oZ, o0, o1, o2, o3 int32
	var o4, i4, o5, o6, fZ, f0, o7, i5, o8, o9, i6, pa, pb, pc, pd, pe int32
	var pf, pg, dD, ph, pi, pj, i7, pk, f1, pl, i8, f2, f3, pm, pn, dE int32
	var f4, dF, dG, dH, dI, dJ, dK, po, dL, pp, i9, pq, pr, ps, pt, pu int32
	var dM, pv, pw, px, py, f5, f6, cn, ja, pz, pA, pB, pC, pD, pE, pF int32
	var jb, pG, pH, f7, f8, pI, jc, pJ, pK, jd, pL, pM, pN, pO, pP, pQ int32
	var pR, dN, pS, pT, pU, je, pV, f9, pW, dO, dP, dQ, dR, dS, co, dT int32
	var dU, pX, pY, jf, pZ, p0, p1, p2, p3, dV, p4, p5, p6, p7, ga, gb int32
	var cp, jg, p8, p9, qa, qb, qc, qd, qe, jh, qf, qg, gc, gd, qh, ji int32
	var qi, qj, jj, qk, ql, qm, qn, qo, qp, qq, dW, qr, qs, qt, jk, qu int32
	var jl, ge, dX, jm, gf, gg, gh, gi, gj, qv, ba, gk, gl, ac, aj, gm int32
	var bb, aS, cq, bc, cr, cs, dY, bd, qw, gn, jn, jo, dZ, gp, d0, qx int32
	var qy, qz, aL, qA, qB, ct, jp, jq, qC, d1, jr, js, gq, gr, gs, gt int32
	var qD, gu, qE, qF, qG, qH, qI, d2, qJ, qK, qL, qM, gv, gw, cu, jt int32
	var qN, qO, qP, qQ, qR, qS, qT, ju, qU, qV, gx, gy, qW, jv, qX, qY int32
	var jw, qZ, q0, q1, q2, q3, q4, q5, d3, q6, q7, q8, jx, q9, gz, ra int32
	var jy, d4, cv, d5, aT, rb, jz, d6, am, jA, rc, jB, rd, jC, re, gA int32
	var jD, rf, rg, jE, rh, ri, rj, gB, jF, d7, jG, jH, d8, d9, jI, ea int32
	var rk, rl, gC, gD, rm, jJ, jK, jL, jM, jN, jO, jP, jQ, F, gE, aU int32
	var e, gF, be, G, y, bf, C, aB, aM, H, D, rn, jR, eb, ec, ro int32
	var aV, rp, rq, rr, rs, rt, bg, ed, ru, rv, ee, rw, rx, ry, gG, rz int32
	var rA, jS, rB, rC, jT, jU, jV, jW, gH, rD, rE, ef, rF, rG, gI, eg int32
	var bh, rH, rI, gJ, eh, cw, jX, gK, gL, ei, gM, jY, ej, rJ, rK, rL int32
	var jZ, gN, ek, rM, rN, rO, j0, el, gO, gP, j1, j2, gQ, em, rP, j3 int32
	var rQ, j4, cx, en, eo, ep, j5, j6, j7, j8, rR, j9, rS, rT, ka, kb int32
	var rU, eq, er, cy, cz, aW, bi, bj, rV, cA, rW, kc, rX, rY, es, rZ int32
	var kd, ke, kf, r0, kg, cB, et, r1, kh, ki, kj, bk, kk, bl, gR, r2 int32
	var r3, r4, r5, eu, r6, ev, cC, r7, r8, r9, ew, sa, kl, km, gS, sb int32
	var kn, ex, ko, kp, kq, kr, ks, kt, ku, kv, sc, sd, ey, I, cD, N int32
	var cE, S, T, se, sf, sg, kw, sh, kx, ky, si, kz, cF, cG, aa, kA int32
	var kB, sj, sk, sl, sm, gT, kC, kD, bm, sn, so, sp, gU, sq, sr, ss int32
	var ez, st, kE, su, sv, gV, sw, eA, kF, eB, gW, sx, sy, sz, kG, eC int32
	var sA, cH, sB, kH, gX, kI, kJ, cI, cJ, sC, kK, O, eD, sD, sE, sF int32
	var kL, sG, kM, sH, cK, sI, kN, sJ, sK, sL, sM, sN, eE, sO, sP, eF int32
	var sQ, sR, sS, gY, sT, sU, sV, sW, sX, kO, kP, kQ, sY, sZ, eG, s0 int32
	var s1, aX, s2, gZ, s3, s4, s5, s6, s7, eH, s8, s9, ta, tb, g0, g1 int32
	var cL, kR, tc, td, te, tf, tg, th, ti, kS, tj, tk, g2, g3, tl, kT int32
	var tm, tn, kU, to, tp, tq, tr, ts, tt, tu, eI, tv, tw, tx, kV, ty int32
	var g4, tz, kW, eJ, tA, kX, eK, tB, kY, tC, tD, tE, tF, tG, eL, tH int32
	var tI, tJ, tK, g5, g6, cM, kZ, tL, tM, tN, tO, tP, tQ, tR, k0, tS int32
	var tT, g7, g8, tU, k1, tV, tW, k2, tX, tY, tZ, t0, t1, t2, t3, eM int32
	var t4, t5, t6, k3, t7, k4, eN, g9, t8, eO, eP, eQ, eR, eS, eT, eU int32
	var cN, eV, eW, eX, eY, eZ, e0, t9, ua, k5, bn, aN, bo, bp, cO, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, ub, k6, k7, ad, e1, an, J, k8 int32
	var ao, ap, ak, aq, ar, as, at, au, av, uc, ud, cP, ue, k9, uf, ug int32
	var la, uh, ha, K, bz, ui, uj, uk, ul, um, un, lb, lc, e2, uo, up int32
	var uq, cQ, ur, us, e3, ut, uu, e4, uv, uw, ux, hb, uy, uz, uA, uB int32
	var uC, ld, le, lf, hc, uD, uE, e5, uF, uG, aC, bA, V, bB, bC, bD int32
	var bE, aD, bF, bG, bH, bI, bJ, bK, uH, uI, uJ, lg, bL, uK, bM, bN int32
	var hd, lh, uL, li, uM, ab, uN, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, uO, uP, uQ, uR, uS, uT, W, uU, uV, uW int32
	var uX, E, uY, uZ, u0, lj, ae, lk, aE, ll, he, lm, ln, hf, aY, e6 int64
	var e7, hg, bO, L, e8, bP, aw, bQ, u int64
	_, _, _, _, _, _, _, _ = ok, om, rA, rB, sU, sW, uz, uB
	af = 0
	lo = m.G1
	if lo == 2 {
		goto K
	}
	z = l0
	hh = l1
	bR = l2
	hi = af
	hj = af
	hk = af
	hl = af
	hm = af
	e9 = af
	X = af
	E = 0
	P = af
	v = af
	cR = af
L:
	lG = m.G1
	if lG == 2 {
		goto M
	}
	w = af
N:
	lN = m.G1
	if lN == 0 {
		goto O
	}
	fa = hh
	c = hi
	aO = hj
	bT = hk
	d = hl
	a0 = hm
P:
	lR = m.G1
	if lR == 0 {
		goto Q
	}
	fc = fa
	fd = bT
	fe = e9
R:
	lU = m.G1
	hq = 0
	if base.B2i32(lU == hq)|base.B2i32(w == hq) != 0 {
		goto S
	}
	hs = fc
T:
	aP = hs
	bV = fd
	ag = fe
k:
	lX = m.G1
	if lX == 0 {
		goto U
	}
	aF = bR
	cS = aO
V:
	lY = m.G1
	if lY == 0 {
		goto W
	}
	fh = cS
	fi = bV
X:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(w == 1) != 0 {
		goto Y
	}
	hw = a0
Z:
	bW = fh
	ah = fi
	Y = hw
l:
	l7 = m.G1
	if l7 == 0 {
		goto aa
	}
	cV = aP
	x = cR
ab:
	l9 = m.G1
	if l9 == 0 {
		goto ac
	}
	bX = cV
	fl = aF
	Q = bW
ad:
	mi = m.G1
	if bX != 0 {
		goto ae
	}
	hA = 1
af:
	if hA != 0 {
		goto ag
	}
	hC = bX
ah:
	mn = m.G1
	if mn == 0 {
		goto ai
	}
	a1 = hC
	c2 = fl
aj:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(w == 3) != 0 {
		goto ak
	}
	a2 = c2
al:
	mr = m.G1
	if mr == 0 {
		goto am
	}
	al = ag
an:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(w == 4) != 0 {
		goto ao
	}
	ax = ah
ap:
	mw = m.G1
	if mw != 0 {
		goto aq
	}
	c3 = base.B2i32(ax == 0)
ar:
	mx = m.G1
	if mx == 0 {
		goto as
	}
	c5 = c3
	c6 = a2
	bZ = Y
	b0 = X
at:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(w == 5) != 0 {
		goto au
	}
av:
	mE = m.G1
	if mE == 0 {
		goto aw
	}
	c7 = c5
ax:
	mG = m.G1
	if c7 != 0 {
		goto ay
	}
	hS = 1
az:
	if hS != 0 {
		goto aA
	}
aB:
	nl = m.G1
	if nl == 0 {
		goto aC
	}
	dc = c7
	fy = c6
	dd = bZ
	de = b0
aD:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(w == 7) != 0 {
		goto aE
	}
aF:
	nq = m.G1
	if nq == 0 {
		goto aG
	}
	ic = dc
	id = fy
	df = Q
	fz = ax
	b5 = dd
	dg = al
	dh = de
aH:
	nr = m.G1
	if nr == 0 {
		goto aI
	}
	fA = ic
	b6 = id
	B = P
aJ:
	ns = m.G1
	if ns == 0 {
		goto aK
	}
	a5 = fA
	ca = b6
	cb = df
	dk = fz
	A = b5
	cc = dg
	cd = dh
aL:
	nv = m.G1
	if a5 != 0 {
		goto aM
	}
	iq = 1
aN:
	if iq != 0 {
		goto aO
	}
	cf = dk
aP:
	nA = m.G1
	if nA == 0 {
		goto aQ
	}
	ae = E
aR:
	nB = m.G1
	if cf != 0 {
		goto aS
	}
	ir = 1
aT:
	if ir != 0 {
		goto aU
	}
	ai = cf
aV:
	nG = m.G1
	if nG == 0 {
		goto aW
	}
	fJ = a5
aX:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(w == 10) != 0 {
		goto aY
	}
	iw = ai
aZ:
	ix = fJ
	dm = iw
a0:
	nN = m.G1
	if nN == 0 {
		goto a1
	}
	iy = ix
a2:
	dn = iy
	a6 = dm
	aE = ae
m:
	nP = m.G1
	if nP == 0 {
		goto a3
	}
	do = dn
	aI = ca
	R = cb
	aJ = a6
	aK = cc
	Z = cd
a4:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(w == 11) != 0 {
		goto a5
	}
	cg = do
a6:
	nX = m.G1
	if nX == 0 {
		goto a7
	}
	dq = cg
	fM = aI
a8:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(w == 12) != 0 {
		goto a9
	}
ba:
	n3 = m.G1
	if n3 == 0 {
		goto bb
	}
	iE = dq
	iF = fM
bc:
	a7 = iE
	ay = iF
c:
	n6 = m.G1
	if n6 == 0 {
		goto bd
	}
	ds = z
	az = a7
be:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(w == 13) != 0 {
		goto bf
	}
	iH = ds
bg:
	oc = m.G1
	if oc == 0 {
		goto bh
	}
	dt = iH
bi:
	oe = m.G1
	if oe == 0 {
		goto bj
	}
	du = dt
bk:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(w == 14) != 0 {
		goto bl
	}
	fO = ay
bm:
	oj = m.G1
	if oj == 0 {
		goto bn
	}
	iJ = du
bo:
	iK = iJ
	fP = fO
bp:
	oo = m.G1
	if oo == 0 {
		goto bq
	}
	dv = iK
br:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(w == 15) != 0 {
		goto bs
	}
bt:
	os = m.G1
	if os == 0 {
		ab = d
		goto b
	}
	aQ = dv
	iL = az
	iM = fP
bu:
	ot = m.G1
	if ot == 0 {
		goto bv
	}
	dw = iL
	dx = iM
	ci = aJ
	dy = aK
	hf = aE
bw:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(w == 16) != 0 {
		goto bx
	}
	aR = dx
by:
	oA = m.G1
	if oA == 0 {
		goto bz
	}
	fU = dw
	a9 = dy
	aY = hf
bA:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(w == 17) != 0 {
		goto bB
	}
	aA = fU
bC:
	oK = m.G1
	if oK == 0 {
		goto bD
	}
	ck = ci
	cl = a9
bE:
	oN = m.G1
	if oN == 0 {
		goto bF
	}
bG:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(w == 18) != 0 {
		goto bH
	}
	f1 = aA
bI:
	pl = m.G1
	if pl == 0 {
		goto bJ
	}
	i8 = aR
bK:
	f2 = f1
	f3 = i8
bL:
	pm = m.G1
	if pm == 0 {
		goto bM
	}
	dE = aQ
	f4 = f2
	dF = f3
	dG = R
	dH = ck
	dI = A
	dJ = cl
	dK = Z
	e6 = aY
bN:
	po = m.G1
	if po == 0 {
		goto bO
	}
	dL = f4
bP:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(w == 19) != 0 {
		goto bQ
	}
	f9 = dL
bR:
	pW = m.G1
	if pW == 0 {
		ge = dE
		dX = f9
		jm = dF
		gf = dG
		gg = dH
		gh = dI
		gi = dJ
		gj = dK
		hg = e6
		goto bS
	}
	dO = dE
	dP = f9
	dQ = dF
	dR = dG
	dS = dH
	co = dI
	dT = dJ
	dU = dK
	e7 = e6
v:
	pX = m.G1
	if pX == 0 {
		goto bT
	}
bU:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(w == 20) != 0 {
		goto bV
	}
	jl = dP
bW:
	ge = dO
	dX = jl
	jm = dQ
	gf = dR
	gg = dS
	gh = co
	gi = dT
	gj = dU
	hg = e7
bS:
	qv = m.G1
	if qv == 0 {
		goto bX
	}
	ba = ge
	gk = dX
	gl = jm
	ac = c
	aj = gf
	gm = gg
	bb = w
	aS = d
	cq = gh
	bc = gi
	cr = gj
	bO = hg
	cs = B
	dY = v
	bd = x
w:
	qw = m.G1
	if qw == 0 {
		goto bY
	}
	dZ = gk
	gp = gl
	d0 = gm
bZ:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(bb == 21) != 0 {
		goto b0
	}
	aL = dZ
b1:
	qA = m.G1
	if qA == 0 {
		goto b2
	}
b3:
	qB = m.G1
	if qB == 0 {
		goto b4
	}
	gq = aL
	gr = gp
	gs = d0
	gt = dY
b5:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(bb == 22) != 0 {
		goto b6
	}
	gz = gq
b7:
	ra = m.G1
	if ra == 0 {
		goto b8
	}
	jy = gr
b9:
	d4 = gz
	cv = jy
	d5 = gs
	aT = gt
n:
	rb = m.G1
	if rb == 0 {
		goto ca
	}
	jL = d4
	jM = cv
	jN = d5
	jO = cq
	jP = cr
	jQ = cs
cb:
	F = ba
	gE = jL
	aU = jM
	e = ac
	gF = aj
	be = jN
	G = bb
	y = aS
	bf = jO
	C = bc
	aB = jP
	L = bO
	aM = jQ
	H = aT
	D = bd
x:
	rn = m.G1
	if rn == 0 {
		goto cc
	}
	eb = gE
	ec = gF
cd:
	ro = m.G1
	if ro == 0 {
		goto ce
	}
	bg = eb
	ed = ec
cf:
	ru = m.G1
	if ru == 0 {
		goto cg
	}
	ee = ed
ch:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(G == 23) != 0 {
		goto ci
	}
	gG = ee
cj:
	rz = m.G1
	if rz == 0 {
		goto ck
	}
	jU = gG
	jV = be
cl:
	jW = jU
	gH = jV
cm:
	rD = m.G1
	if rD == 0 {
		goto cn
	}
	ef = jW
co:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(G == 24) != 0 {
		goto cp
	}
cq:
	gI = bg
	eg = ef
	bh = gH
cr:
	rH = m.G1
	if rH == 0 {
		goto cs
	}
	eq = gI
	er = aU
	cy = eg
	cz = bh
	aW = bf
	bi = aB
	bj = aM
ct:
	rV = m.G1
	if rV == 0 {
		goto cu
	}
	cA = eq
cv:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(G == 25) != 0 {
		goto cw
	}
	es = er
cx:
	rZ = m.G1
	if es != 0 {
		goto cy
	}
	kd = 1
cz:
	if kd == 0 {
		ey = cA
		I = es
		cD = cy
		N = cz
		cE = aW
		S = bi
		T = bj
		goto o
	}
	ke = cA
	kf = es
cA:
	r0 = m.G1
	if r0 == 0 {
		goto cB
	}
	cB = ke
	et = kf
cC:
	r1 = m.G1
	if r1 == 0 {
		goto cD
	}
	ki = cB
	kj = cy
cE:
	bk = ki
	kk = et
	bl = kj
	gR = cz
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = m.G1
	if r2 == 0 {
		goto cG
	}
	eu = kk
cH:
	r6 = m.G1
	if r6 == 0 {
		goto cI
	}
	ev = eu
	cC = gR
cJ:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(G == 26) != 0 {
		goto cK
	}
	ew = ev
cL:
	sa = m.G1
	if ew != 0 {
		goto cM
	}
	kl = 1
cN:
	if kl == 0 {
		ey = bk
		I = ew
		cD = bl
		N = cC
		cE = aW
		S = bi
		T = bj
		goto o
	}
	km = ew
	gS = cC
cO:
	sb = m.G1
	if sb == 0 {
		goto cP
	}
	kp = bk
	kq = km
	kr = bl
cQ:
	ks = kp
	kt = kq
	ku = kr
	kv = gS
cR:
	sc = m.G1
	if sc == 0 {
		goto cS
	}
	ey = ks
	I = kt
	cD = ku
	N = kv
	cE = aW
	S = bi
	T = bj
o:
	se = m.G1
	sf = m.G1
	if sf != 0 {
		goto cT
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	kw = sg & 8
	if kw != 0 {
		eO = F
		eP = kw
		eQ = I
		eR = e
		eS = cD
		eT = N
		eU = G
		cN = y
		eV = cE
		eW = C
		eX = S
		e8 = L
		eY = T
		eZ = H
		e0 = D
		goto p
	}
	sh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kx = sh - 1
	ky = kx << 4
	si = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(ky+si)+4))
	cF = kx
	cG = ky
	aa = kz
	kA = base.B2i32(kz == 0)
cU:
	if kA != 0 {
		goto cV
	}
	kB = 1
cW:
	if kB != 0 {
		goto cX
	}
	bm = cG
cY:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(G == 28) != 0 {
		goto cZ
	}
c0:
	sp = m.G1
	if sp == 0 {
		goto c1
	}
	gU = cF
c2:
	sq = m.G1
	if sq == 0 {
		goto c3
	}
	ez = gU
c4:
	st = m.G1
	if st == 0 {
		goto c5
	}
	eB = ez
	gW = bm
c6:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(G == 29) != 0 {
		goto c7
	}
c8:
	sz = m.G1
	if sz == 0 {
		goto c9
	}
	kI = eB
	kJ = gW
da:
	cI = kI
	cJ = kJ
f:
	sC = m.G1
	if sC == 0 {
		goto db
	}
	O = cI
	eD = cJ
dc:
	sD = m.G1
	if sD == 0 {
		goto dd
	}
	cK = eD
de:
	sI = m.G1
	if cK != 0 {
		goto df
	}
	kN = 1
dg:
	if kN != 0 {
		goto dh
	}
di:
	sM = m.G1
	if sM == 0 {
		goto dj
	}
	eE = cK
dk:
	sO = m.G1
	if sO == 0 {
		goto dl
	}
	eF = eE
dm:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(G == 31) != 0 {
		goto dn
	}
	gY = eF
do:
	sT = m.G1
	if sT == 0 {
		goto dp
	}
	kP = gY
dq:
	kQ = kP
dr:
	sY = m.G1
	if sY == 0 {
		goto ds
	}
	eG = kQ
dt:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(G == 32) != 0 {
		goto du
	}
dv:
	aX = eG
g:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(G == 33) != 0 {
		goto dw
	}
	g4 = O
dx:
	tz = m.G1
	if tz == 0 {
		eN = g4
		g9 = aX
		goto dy
	}
	kW = g4
	eJ = aX
dz:
	tA = m.G1
	if tA == 0 {
		goto dA
	}
	eK = kW
dB:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(G == 34) != 0 {
		goto dC
	}
	k4 = eK
dD:
	eN = k4
	g9 = eJ
dy:
	t8 = m.G1
	if t8 == 0 {
		goto dE
	}
	eO = F
	eP = eN
	eQ = I
	eR = e
	eS = g9
	eT = N
	eU = G
	cN = y
	eV = aa
	eW = C
	eX = S
	e8 = L
	eY = T
	eZ = H
	e0 = D
p:
	t9 = m.G1
	if t9 == 0 {
		goto dF
	}
	k5 = eP
dG:
	bn = eO
	aN = k5
	bo = eQ
	bp = eR
	cO = eS
	bq = eT
	br = eU
	bs = cN
	bt = eV
	bu = eW
	bv = eX
	bP = e8
	bw = eY
	bx = eZ
	by = e0
h:
	ub = m.G1
	if ub == 0 {
		goto dH
	}
	k7 = cO
dI:
	ad = bn
	e1 = aN
	an = bo
	J = bp
	k8 = k7
	ao = bq
	ap = br
	ak = bs
	aq = bt
	ar = bu
	as = bv
	aw = bP
	at = bw
	au = bx
	av = by
dJ:
	uc = m.G1
	if uc == 0 {
		goto dK
	}
	cP = k8
dL:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(ap == 35) != 0 {
		goto dM
	}
	la = e1
dN:
	uh = m.G1
	if uh == 0 {
		goto dO
	}
	K = la
	bz = cP
dP:
	ui = m.G1
	if ui == 0 {
		goto dQ
	}
	e2 = bz
dR:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(ap == 36) != 0 {
		goto dS
	}
dT:
	uq = m.G1
	if uq == 0 {
		aC = ad
		bA = K
		V = an
		bB = J
		bC = e2
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bQ = aw
		bI = at
		bJ = au
		bK = av
		goto d
	}
	cQ = e2
y:
	ur = m.G1
	if ur == 0 {
		goto dU
	}
	e3 = J
dV:
	ut = m.G1
	if ut == 0 {
		goto dW
	}
	e4 = e3
dX:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(ap == 37) != 0 {
		goto dY
	}
	hb = cQ
dZ:
	uy = m.G1
	if uy == 0 {
		goto d0
	}
	le = e4
d1:
	lf = le
	hc = hb
d2:
	uD = m.G1
	if uD == 0 {
		goto d3
	}
	e5 = lf
d4:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(ap == 38) != 0 {
		goto d5
	}
d6:
	aC = ad
	bA = K
	V = an
	bB = e5
	bC = hc
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bQ = aw
	bI = at
	bJ = au
	bK = av
d:
	uH = m.G1
	if uH == 0 {
		goto d7
	}
	hd = bA
	lh = V
d8:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(bE == 39) != 0 {
		goto d9
	}
ea:
	ab = aD
b:
	uN = m.G1
	if uN == 0 {
		goto eb
	}
ec:
	m.StepsLeft = b
	return
K:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 60
	ls = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(U)))
	lu = *(*int32)(unsafe.Add(a, uint32(U)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(U)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(U)+24))
	lz = *(*int32)(unsafe.Add(a, uint32(U)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(U)+32))
	lB = *(*int32)(unsafe.Add(a, uint32(U)+36))
	uX = *(*int64)(unsafe.Add(a, uint32(U)+40))
	lC = *(*int32)(unsafe.Add(a, uint32(U)+48))
	lD = *(*int32)(unsafe.Add(a, uint32(U)+52))
	lE = *(*int32)(unsafe.Add(a, uint32(U)+56))
	lF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z = lt
	hh = lF
	bR = lu
	hi = lv
	hj = lw
	hk = lx
	hl = ly
	hm = lz
	e9 = lA
	X = lB
	E = uX
	P = lC
	v = lD
	cR = lE
	goto L
a:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = t
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = s
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 60
	m.StepsLeft = b
	return
M:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	w = lM
	goto N
O:
	lO = m.G0
	bS = lO + -64
	m.G0 = bS
	lP = *(*int32)(unsafe.Add(a, uint32(z)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+20))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+48)) = aZ
	hn = *(*int32)(unsafe.Add(a, uint32(bR)))
	fa = aZ
	c = lQ
	aO = hn
	bT = base.B2i32(hn == aZ)
	d = bS
	a0 = aZ
	goto P
Q:
	if bT != 0 {
		aP = fa
		bV = bT
		ag = e9
		goto k
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	ho = 514
	if bU&ho != ho {
		goto ed
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+18)))
	if lS == 1 {
		lT = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		aP = lT
		bV = bT
		ag = bU
		goto k
	}
ed:
	hp = 0
	fb = bU & 1
	if fb != 0 {
		aP = hp
		bV = fb
		ag = bU
		goto k
	}
	fc = hp
	fd = fb
	fe = bU
	goto R
S:
	hr = 1
	m.StepsLeft = b - 1
	lV = Fn2301(m, aO, hr)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == hr {
		f = z
		g = fc
		h = bR
		i = c
		j = aO
		k = fd
		l = d
		n = a0
		o = fe
		p = X
		u = E
		q = P
		r = v
		s = cR
		t = 0
		goto a
	}
	hs = lV
	goto T
U:
	ht = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aF = ht
	cS = base.B2i32(ht == 0)
	goto V
W:
	if cS != 0 {
		bW = cS
		ah = bV
		Y = a0
		goto l
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+16)))
	cU = 514
	lZ = base.B2i32(cT&cU != cU)
	if cT&cU != cU {
		ff = lZ
		goto z
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	hv = base.B2i32(hu != 1)
	if hu != 1 {
		ff = hv
		goto z
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bW = cT
	ah = hv
	Y = l3
	goto l
z:
	fg = cT & 1
	if fg != 0 {
		bW = fg
		ah = ff
		Y = a0
		goto l
	}
	fh = fg
	fi = ff
	goto X
Y:
	fj = 1
	m.StepsLeft = b - 1
	l5 = Fn2301(m, aF, fj)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == fj {
		f = z
		g = aP
		h = aF
		i = c
		j = fh
		k = fi
		l = d
		n = a0
		o = ag
		p = X
		u = E
		q = P
		r = v
		s = cR
		t = fj
		goto a
	}
	hw = l5
	goto Z
aa:
	if aP != 0 {
		goto ee
	}
	hx = 25404842
ef:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cV = base.B2i32(l8&8 == 0)
	x = hx
	goto ab
ee:
	hx = aP
	goto ef
ac:
	if cV != 0 {
		ic = cV
		id = aF
		df = bW
		fz = ah
		b5 = Y
		dg = ag
		dh = X
		goto aH
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fk
	ma = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	cW = ma + mb<<4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	mc = base.B2i32(cX == fk)
	if cX == fk {
		hz = mc
		goto A
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+8)))
	md = base.B2i32(hy == 0)
	if hy == 0 {
		hz = md
		goto A
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = me
	bo = 5
	bp = c
	cO = cW
	bq = ah
	br = w
	bs = d
	bt = Y
	bu = ag
	bv = X
	bP = E
	bw = P
	bx = v
	by = x
	goto h
A:
	mf = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	if mf == 0 {
		mh = *(*int32)(unsafe.Add(a, _consts[33]))
		bX = mh
		fl = hz
		Q = cW
		goto ad
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = mg
	bo = 5
	bp = c
	cO = cW
	bq = ah
	br = w
	bs = d
	bt = Y
	bu = ag
	bv = X
	bP = E
	bw = P
	bx = v
	by = x
	goto h
ae:
	hA = mi
	goto af
ag:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(w == 2) != 0 {
		goto eg
	}
	fm = bX
eh:
	mm = m.G1
	if fm != 0 {
		goto ei
	}
	hB = 1
ej:
	if hB == 0 {
		ab = d
		goto b
	}
	hC = fm
	goto ah
eg:
	m.StepsLeft = b - 1
	mk = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		f = z
		g = bX
		h = fl
		i = c
		j = Q
		k = ah
		l = d
		n = Y
		o = ag
		p = X
		u = E
		q = P
		r = v
		s = x
		t = 2
		goto a
	}
	fm = mk
	goto eh
ei:
	hB = mm
	goto ej
ai:
	hD = *(*int32)(unsafe.Add(a, _consts[34]))
	if hD == 0 {
		ab = d
		goto b
	}
	bY = hD
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cY == 0 {
		c0 = fn
		c1 = cY
		goto q
	}
	if fn != cY {
		c0 = fn
		c1 = cY
		goto q
	}
	fo = 25300429
	fp = hE + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if cZ == 0 {
		c0 = fq
		c1 = cZ
		goto q
	}
	hF = 1
	if fq == cZ {
		fo = fo + hF
		fp = fp + hF
		goto el
	}
	c0 = fq
	c1 = cZ
q:
	if c1-c0 == 0 {
		goto em
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if hG != 0 {
		bY = hG
		goto ek
	}
	ab = d
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bY
	a1 = bY
	c2 = d + 52
	goto aj
ak:
	m.StepsLeft = b - 1
	mp = Fn2520(m, a1, 27741436, c, c2, 0, 256)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		f = z
		g = a1
		h = c2
		i = c
		j = Q
		k = ah
		l = d
		n = Y
		o = ag
		p = X
		u = E
		q = P
		r = v
		s = x
		t = 3
		goto a
	}
	a2 = mp
	goto al
am:
	if a2 != 0 {
		eO = z
		eP = a1
		eQ = a2
		eR = c
		eS = Q
		eT = ah
		eU = w
		cN = d
		eV = Y
		eW = ag
		eX = X
		e8 = E
		eY = P
		eZ = v
		e0 = x
		goto p
	}
	ms = *(*int32)(unsafe.Add(a, uint32(d)+52))
	al = ms
	goto an
ao:
	m.StepsLeft = b - 1
	mu = Fn2598(m, c, al)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		f = z
		g = a1
		h = a2
		i = c
		j = Q
		k = ah
		l = d
		n = Y
		o = al
		p = X
		u = E
		q = P
		r = v
		s = x
		t = 4
		goto a
	}
	ax = mu
	goto ap
aq:
	c3 = a1
	goto ar
as:
	if c3 != 0 {
		dc = c3
		fy = a2
		dd = Y
		de = X
		goto aD
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(mz)+48))
	hI = 0
	hJ = base.B2i32(hH == hI)
	if hJ == hI {
		goto en
	}
	hP = hJ
	hQ = Y
	hR = X
eo:
	mB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c5 = mB
	c6 = hP
	bZ = hQ
	b0 = hR
	goto at
en:
	hK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fr = hH
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(c4)+28))
	hL = base.B2i32(hK != mA)
	if hL == 0 {
		goto eq
	}
	hN = hL
er:
	hO = *(*int32)(unsafe.Add(a, uint32(fr)))
	if hO != 0 {
		fr = hO
		goto ep
	}
	hP = c4
	hQ = hK
	hR = hN
	goto eo
eq:
	hM = *(*int32)(unsafe.Add(a, uint32(c4)+24))
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = hM
	hN = hM
	goto er
au:
	m.StepsLeft = b - 1
	Fn2417(m, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		f = z
		g = c5
		h = c6
		i = c
		j = Q
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		u = E
		q = P
		r = v
		s = x
		t = 5
		goto a
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = al
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	c7 = mF
	goto ax
ay:
	hS = mG
	goto az
aA:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(w == 6) != 0 {
		goto es
	}
et:
	goto aB
es:
	b1 = 0
	mI = m.G1
	if mI == 2 {
		goto eu
	}
	b3 = c
	hT = b1
	hU = b1
	hV = b1
	hW = b1
ev:
	mS = m.G1
	if mS == 2 {
		goto ew
	}
	hX = b1
ex:
	mZ = m.G1
	if mZ == 0 {
		goto ey
	}
	hY = hU
	hZ = hW
ez:
	h0 = hT
	h1 = hY
	h2 = hV
	c8 = hZ
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = m.G1
	if m1 == 0 {
		goto eB
	}
	c9 = h0
	aG = h1
	da = h2
eC:
	m2 = m.G1
	if m2 == 0 {
		goto eD
	}
	ft = da
eE:
	m5 = m.G1
	if m5|ft == 0 {
		goto eF
	}
	fu = ft
eG:
	m7 = m.G1
	h5 = 0
	if base.B2i32(m7 == h5)|base.B2i32(hX == h5) != 0 {
		goto eH
	}
eI:
	h6 = fu
eJ:
	m9 = m.G1
	if m9 == 0 {
		goto eK
	}
eL:
	h7 = h6
eM:
	na = m.G1
	if na == 0 {
		goto eN
	}
r:
	nk = m.G1
	if nk == 1 {
		f = z
		g = c7
		h = c6
		i = c
		j = Q
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		u = E
		q = P
		r = v
		s = x
		t = 6
		goto a
	}
	goto et
eu:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 20
	mM = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(b2)))
	mO = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	b3 = mN
	hT = mR
	hU = mO
	hV = mP
	hW = mQ
	goto ev
eO:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = c9
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 20
	goto r
ew:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	hX = mY
	goto ex
ey:
	fs = *(*int32)(unsafe.Add(a, uint32(b3)+420))
	m0 = base.B2i32(fs == 0)
	if fs == 0 {
		goto r
	}
	hY = m0
	hZ = fs
	goto ez
eB:
	h3 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	c9 = h3
	aG = h4
	da = base.B2i32(h4 == 0)
	goto eC
eD:
	if da != 0 {
		h7 = da
		goto eM
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = m3 | 16384
	m4 = *(*int32)(unsafe.Add(a, uint32(b3)+552))
	ft = m4
	goto eE
eF:
	m6 = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	db = m6 - 1
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = db
	if db != 0 {
		h6 = db
		goto eJ
	}
	fu = db
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn2277(m, b3, aG)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		goto eO
	}
	goto eI
eK:
	*(*int32)(unsafe.Add(a, uint32(c9)+20)) = 0
	goto eL
eN:
	h8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if h8 != 0 {
		h0 = c9
		h1 = aG
		h2 = h7
		c8 = h8
		goto eA
	}
	goto r
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = 0
	ia = base.B2i32(fv == h9)
	if ia == h9 {
		goto eP
	}
	ib = fv
eQ:
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(nn)
	ba = z
	gk = ib
	gl = ia
	ac = c
	aj = Q
	gm = ax
	bb = w
	aS = d
	cq = bZ
	bc = c + 91
	cr = b0
	bO = E
	cs = P
	dY = v
	bd = x
	goto w
eP:
	fw = fv
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = 2
	*(*uint8)(unsafe.Add(a, uint32(fw)+152)) = uint8(nm)
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	if fx != 0 {
		fw = fx
		goto eR
	}
	ib = fx
	goto eQ
aE:
	m.StepsLeft = b - 1
	Fn2417(m, al)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f = z
		g = dc
		h = fy
		i = c
		j = Q
		k = ax
		l = d
		n = dd
		o = al
		p = de
		u = E
		q = P
		r = v
		s = x
		t = 7
		goto a
	}
	goto aF
aG:
	eO = z
	eP = dc
	eQ = 7
	eR = c
	eS = Q
	eT = ax
	eU = w
	cN = d
	eV = dd
	eW = al
	eX = de
	e8 = E
	eY = P
	eZ = v
	e0 = x
	goto p
aI:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fA = ig
	b6 = base.B2i32(ig+2 <= ie)
	B = ie
	goto aJ
aK:
	if b6 != 0 {
		dE = z
		f4 = fA
		dF = b6
		dG = df
		dH = fz
		dI = b5
		dJ = dg
		dK = dh
		e6 = E
		goto bN
	}
	if b5 != 0 {
		goto eS
	}
	a3 = 25404842
eT:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < B {
		goto eU
	}
	im = b6
	in = df
	io = dg
	ip = dh
eV:
	a5 = base.B2i32(b7 != c+484)
	ca = im
	cb = in
	dk = b7
	A = a3
	cc = io
	cd = ip
	goto aL
eS:
	a3 = b5
	goto eT
eU:
	a4 = 0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b7+a4<<4)))
	b8 = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b8+fB))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b8+a3))))
	if di == fC {
		goto eY
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+uint32(_consts[31]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[31]))))
	nt = base.B2i32(fD != ih)
	if fD != ih {
		goto eZ
	}
e0:
	b8 = b8 + 1
	goto eX
e1:
	im = ij
	in = ik
	io = il
	ip = fH
	goto eV
eZ:
	if a4 != 0 {
		ij = nt
		ik = fD
		il = fB
		goto B
	}
	b9 = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[36]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b9+a3))))
	fF = base.B2i32(dj != fE)
	if fF == 0 {
		goto e3
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[31]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[31]))))
	nu = base.B2i32(fG != ii)
	if fG != ii {
		ij = nu
		ik = fG
		il = fF
		goto B
	}
e4:
	b9 = b9 + 1
	goto e2
eY:
	if di != 0 {
		goto e0
	}
	dO = z
	dP = b8
	dQ = di
	dR = fC
	dS = b7
	co = a3
	dT = fB
	dU = a4
	e7 = E
	goto v
B:
	fH = a4 + 1
	if B != fH {
		a4 = fH
		goto eW
	}
	goto e1
e3:
	if dj != 0 {
		goto e4
	}
	dO = z
	dP = b9
	dQ = dj
	dR = fE
	dS = b7
	co = a3
	dT = fF
	dU = a4
	e7 = E
	goto v
aM:
	iq = nv
	goto aN
aO:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(w == 8) != 0 {
		goto e5
	}
	aH = dk
e6:
	nz = m.G1
	if nz == 0 {
		goto e7
	}
	cf = aH
	goto aP
e5:
	m.StepsLeft = b - 1
	nx = Fn2308(m, c, 48)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		f = z
		g = a5
		h = ca
		i = c
		j = cb
		k = dk
		l = d
		n = A
		o = cc
		p = cd
		u = E
		q = B
		r = v
		s = x
		t = 8
		goto a
	}
	aH = nx
	goto e6
e7:
	if aH == 0 {
		ab = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uY = *(*int64)(unsafe.Add(a, uint32(ce)+24))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = u0
	lj = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = lj
	dn = ce
	a6 = aH
	aE = lj
	goto m
aQ:
	ae = base.I64_extend_i32_s(B)<<4 + 16
	goto aR
aS:
	ir = nB
	goto aT
aU:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(w == 9) != 0 {
		goto e8
	}
	fI = cf
e9:
	nF = m.G1
	if nF == 0 {
		ix = a5
		dm = fI
		goto a0
	}
	ai = fI
	goto aV
e8:
	m.StepsLeft = b - 1
	nD = Fn2308(m, c, ae)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = z
		g = a5
		h = ca
		i = c
		j = cb
		k = cf
		l = d
		n = A
		o = cc
		p = cd
		u = ae
		q = B
		r = v
		s = x
		t = 9
		goto a
	}
	fI = nD
	goto e9
aW:
	is = *(*int32)(unsafe.Add(a, uint32(c)+380))
	nH = base.B2i32(uint32(is) <= uint32(ai))
	if uint32(is) <= uint32(ai) {
		dl = nH
		goto s
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(nI) <= uint32(ai) {
		goto fa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+376))
	nJ = base.B2i32(uint32(ai) < uint32(iu))
	if uint32(ai) < uint32(iu) {
		dl = nJ
		goto s
	}
	lk = int64(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	iv = base.B2i32(uint64(ae) <= uint64(lk))
	if uint64(ae) <= uint64(lk) {
		dn = iv
		a6 = ai
		aE = ae
		goto m
	}
	dl = iv
s:
	fJ = dl
	goto aX
fa:
	it = base.B2i32(129 <= uint64(ae))
	if 129 <= uint64(ae) {
		dl = it
		goto s
	}
	dn = it
	a6 = ai
	aE = ae
	goto m
aY:
	m.StepsLeft = b - 1
	nL = Fn2309(m, c, ai, ae)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		f = z
		g = fJ
		h = ca
		i = c
		j = cb
		k = ai
		l = d
		n = A
		o = cc
		p = cd
		u = ae
		q = B
		r = v
		s = x
		t = 10
		goto a
	}
	iw = nL
	goto aZ
a1:
	nO = base.B2i32(dm == 0)
	if dm == 0 {
		ab = d
		goto b
	}
	iy = nO
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fK = a6 + nQ<<4
	ll = 0
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = ll
	*(*int64)(unsafe.Add(a, uint32(fK))) = ll
	nR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(c)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+16))
	do = nT
	aI = d + 52
	R = fK
	aJ = d + 44
	aK = d + 60
	Z = d + 56
	goto a4
a5:
	m.StepsLeft = b - 1
	nV = Fn2597(m, do, x, aI, aJ, aK, Z)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		f = z
		g = do
		h = aI
		i = c
		j = R
		k = aJ
		l = d
		n = A
		o = aK
		p = Z
		u = aE
		q = B
		r = v
		s = x
		t = 11
		goto a
	}
	cg = nV
	goto a6
a7:
	switch cg {
	case 0:
		aQ = z
		iL = cg
		iM = aI
		goto bu
	default:
		a7 = cg
		ay = aI
		goto c
	case 7:
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if iz != 0 {
		a7 = iz
		ay = aI
		goto c
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if iA != 0 {
		a7 = iA
		ay = aI
		goto c
	}
	nY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(nY)
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < nZ {
		goto fb
	}
fc:
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(fL)
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = n0 + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+288))
	iB = base.B2i32(dp == fL)
	if dp == fL {
		a7 = dp
		ay = iB
		goto c
	}
	dq = dp
	fM = iB
	goto a8
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto fc
a9:
	m.StepsLeft = b - 1
	Fn2352(m, dq, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		f = z
		g = dq
		h = fM
		i = c
		j = R
		k = aJ
		l = d
		n = A
		o = aK
		p = Z
		u = aE
		q = B
		r = v
		s = x
		t = 12
		goto a
	}
	goto ba
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(iC)+12)) = 7
	dr = *(*int32)(unsafe.Add(a, uint32(iC)+164))
	n4 = base.B2i32(dr == 0)
	if dr == 0 {
		a7 = dr
		ay = n4
		goto c
	}
	ch = dr
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = 7
	n5 = *(*int32)(unsafe.Add(a, uint32(ch)+40))
	iD = n5 + 1
	*(*int32)(unsafe.Add(a, uint32(ch)+40)) = iD
	fN = *(*int32)(unsafe.Add(a, uint32(ch)+164))
	if fN != 0 {
		ch = fN
		goto fd
	}
	iE = fN
	iF = iD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 1
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	n8 = *(*int32)(unsafe.Add(a, uint32(z)))
	ds = n8
	az = n7
	goto be
bf:
	iG = 1
	m.StepsLeft = b - 1
	oa = Fn2356(m, ds, az, -1, iG, -1)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == iG {
		f = ds
		g = az
		h = ay
		i = c
		j = R
		k = aJ
		l = d
		n = A
		o = aK
		p = Z
		u = aE
		q = B
		r = v
		s = x
		t = 13
		goto a
	}
	iH = oa
	goto bg
bh:
	if az == 0 {
		ab = d
		goto b
	}
	od = *(*int32)(unsafe.Add(a, _consts[37]))
	dt = base.B2i32(od == 0)
	goto bi
bj:
	if dt != 0 {
		iK = dt
		fP = ay
		goto bp
	}
	of = *(*int32)(unsafe.Add(a, _consts[38]))
	du = of
	goto bk
bl:
	m.StepsLeft = b - 1
	oh = m.T0[du].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		f = du
		g = az
		h = ay
		i = c
		j = R
		k = aJ
		l = d
		n = A
		o = aK
		p = Z
		u = aE
		q = B
		r = v
		s = x
		t = 14
		goto a
	}
	fO = oh
	goto bm
bn:
	ok = 28492408
	ol = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ol - fO
	om = 28492444
	on = *(*int32)(unsafe.Add(a, _consts[40]))
	iI = on - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = iI
	iJ = iI
	goto bo
bq:
	op = *(*int32)(unsafe.Add(a, _consts[41]))
	dv = op
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[dv].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		f = dv
		g = az
		h = fP
		i = c
		j = R
		k = aJ
		l = d
		n = A
		o = aK
		p = Z
		u = aE
		q = B
		r = v
		s = x
		t = 15
		goto a
	}
	goto bt
bv:
	he = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if he&137438953472 == 0 {
		goto fe
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lm = he & 68719476736
	if lm == 0 {
		goto ff
	}
	iO = iN
fg:
	ln = lm
	iP = iO
fh:
	iQ = iP | 256
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iQ
	ov = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ow = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dw = iQ
	dx = ow
	ci = ov
	dy = R + 4
	hf = ln
	goto bw
fe:
	ou = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ln = he
	iP = ou&-8 | 1
	goto fh
ff:
	iO = iN & -5
	goto fg
bx:
	m.StepsLeft = b - 1
	oy = Fn2520(m, dx, ci, c, dy, 0, dw)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		f = aQ
		g = dw
		h = dx
		i = c
		j = R
		k = ci
		l = d
		n = A
		o = dy
		p = Z
		u = hf
		q = B
		r = v
		s = x
		t = 16
		goto a
	}
	aR = oy
	goto by
bz:
	oB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oB + 1
	if A&3 == 0 {
		a8 = A
		goto i
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if oC == 0 {
		goto fi
	}
	dz = A + 1
	if dz&3 == 0 {
		a8 = dz
		goto i
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if oD == 0 {
		cj = dz
		goto j
	}
	dA = A + 2
	if dA&3 == 0 {
		a8 = dA
		goto i
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if oE == 0 {
		cj = dA
		goto j
	}
	iR = 3
	dB = A + iR
	if dB&iR == 0 {
		a8 = dB
		goto i
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if oF == 0 {
		cj = dB
		goto j
	}
	fQ = A + 4
	if fQ&3 != 0 {
		cj = fQ
		goto j
	}
	a8 = fQ
i:
	iS = a8 - 5
	iT = a8 - 4
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = 4
	iV = iS + iU
	fR = iT + iU
	iW = *(*int32)(unsafe.Add(a, uint32(fR)))
	iX = -2139062144
	if (16843008-iW|iW)&iX == iX {
		iS = iV
		iT = fR
		goto fj
	}
	iY = iV
	fS = fR
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = 1
	i0 = iY + iZ
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if oG != 0 {
		iY = i0
		fS = fS + iZ
		goto fk
	}
	cj = i0
j:
	fT = cj - A
fl:
	i1 = fT + 1
	fU = fT
	a9 = i1
	aY = base.I64_extend_i32_u(i1)
	goto bA
fi:
	fT = 0
	goto fl
bB:
	m.StepsLeft = b - 1
	oI = Fn2308(m, c, aY)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		f = aQ
		g = fU
		h = aR
		i = c
		j = R
		k = ci
		l = d
		n = A
		o = a9
		p = Z
		u = aY
		q = B
		r = v
		s = x
		t = 17
		goto a
	}
	aA = oI
	goto bC
bD:
	oL = base.B2i32(aA == 0)
	if aA == 0 {
		fV = oL
		goto C
	}
	i2 = base.B2i32(a9 == 0)
	if a9 == 0 {
		fV = i2
		goto C
	}
	base.MemoryCopy(m, aA, A, a9)
	fV = i2
C:
	oM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(oM)
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	ck = fV
	cl = c + 91
	goto bE
bF:
	switch aR {
	case 0:
		ba = aQ
		gk = aA
		gl = aR
		ac = c
		aj = R
		gm = ck
		bb = w
		aS = d
		cq = A
		bc = cl
		cr = Z
		bO = aY
		cs = B
		dY = v
		bd = x
		goto w
	default:
		f2 = aA
		f3 = aR
		goto bL
	case 19:
	}
	goto bG
bH:
	fW = 0
	oP = m.G1
	if oP == 2 {
		goto fm
	}
	fX = c
	fY = 25293132
	cm = fW
	i3 = fW
fn:
	oY = m.G1
	if oY == 2 {
		goto fo
	}
	i4 = fW
fp:
	o5 = m.G1
	if o5 == 0 {
		goto fq
	}
	f0 = i3
fr:
	o7 = m.G1
	i5 = 0
	if base.B2i32(o7 == i5)|base.B2i32(i4 == i5) != 0 {
		goto fs
	}
	i6 = cm
ft:
	pa = m.G1
	if pa == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pk = m.G1
	if pk == 1 {
		f = aQ
		g = aA
		h = aR
		i = c
		j = R
		k = ck
		l = d
		n = A
		o = cl
		p = Z
		u = aY
		q = B
		r = v
		s = x
		t = 18
		goto a
	}
	f1 = i7
	goto bI
fm:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 16
	oT = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(dC)))
	oV = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	fX = oU
	fY = oV
	cm = oW
	i3 = oX
	goto fn
fv:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = 0
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fX
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = f0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 16
	i7 = 0
	goto D
fo:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	i4 = o4
	goto fp
fq:
	o6 = m.G0
	fZ = o6 - 16
	m.G0 = fZ
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = cm
	f0 = fZ
	goto fr
fs:
	m.StepsLeft = b - 1
	o8 = Fn2370(m, fX, fY, cm)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto fv
	}
	i6 = o8
	goto ft
fu:
	m.G0 = f0 + 16
	i7 = i6
	goto D
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f1
	i8 = 1
	goto bK
bM:
	pn = 3
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(pn)
	F = aQ
	gE = f2
	aU = f3
	e = c
	gF = R
	be = ck
	G = w
	y = d
	bf = A
	C = cl
	aB = Z
	L = aY
	aM = B
	H = v
	D = x
	goto x
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f4
	dL = d + 32
	goto bP
bQ:
	i9 = 0
	pq = m.G1
	if pq == 2 {
		goto fw
	}
	f5 = c
	f6 = 25295794
	cn = dL
	ja = i9
fx:
	pz = m.G1
	if pz == 2 {
		goto fy
	}
	jb = i9
fz:
	pG = m.G1
	if pG == 0 {
		goto fA
	}
	f8 = ja
fB:
	pI = m.G1
	jc = 0
	if base.B2i32(pI == jc)|base.B2i32(jb == jc) != 0 {
		goto fC
	}
	jd = cn
fD:
	pL = m.G1
	if pL == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pV = m.G1
	if pV == 1 {
		f = dE
		g = dL
		h = dF
		i = c
		j = dG
		k = dH
		l = d
		n = dI
		o = dJ
		p = dK
		u = e6
		q = B
		r = v
		s = x
		t = 19
		goto a
	}
	f9 = je
	goto bR
fw:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 16
	pu = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(pu)))
	pv = *(*int32)(unsafe.Add(a, uint32(dM)))
	pw = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	px = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	py = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	f5 = pv
	f6 = pw
	cn = px
	ja = py
	goto fx
fF:
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = 0
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 4
	pR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = f5
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = f8
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 16
	je = 0
	goto E
fy:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	jb = pF
	goto fz
fA:
	pH = m.G0
	f7 = pH - 16
	m.G0 = f7
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = cn
	f8 = f7
	goto fB
fC:
	m.StepsLeft = b - 1
	pJ = Fn2370(m, f5, f6, cn)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		goto fF
	}
	jd = pJ
	goto fD
fE:
	m.G0 = f8 + 16
	je = jd
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	goto bU
bV:
	jf = 0
	pZ = m.G1
	if pZ == 2 {
		goto fG
	}
	ga = c
	gb = 25262554
	cp = d
	jg = jf
fH:
	p8 = m.G1
	if p8 == 2 {
		goto fI
	}
	jh = jf
fJ:
	qf = m.G1
	if qf == 0 {
		goto fK
	}
	gd = jg
fL:
	qh = m.G1
	ji = 0
	if base.B2i32(qh == ji)|base.B2i32(jh == ji) != 0 {
		goto fM
	}
	jj = cp
fN:
	qk = m.G1
	if qk == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qu = m.G1
	if qu == 1 {
		f = dO
		g = dP
		h = dQ
		i = c
		j = dR
		k = dS
		l = d
		n = co
		o = dT
		p = dU
		u = e7
		q = B
		r = v
		s = x
		t = 20
		goto a
	}
	jl = jk
	goto bW
fG:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 16
	p3 = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	p5 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	ga = p4
	gb = p5
	cp = p6
	jg = p7
	goto fH
fP:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = 0
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ga
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = gd
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 16
	jk = 0
	goto F
fI:
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb - 4
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	jh = qe
	goto fJ
fK:
	qg = m.G0
	gc = qg - 16
	m.G0 = gc
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = cp
	gd = gc
	goto fL
fM:
	m.StepsLeft = b - 1
	qi = Fn2370(m, ga, gb, cp)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		goto fP
	}
	jj = qi
	goto fN
fO:
	m.G0 = gd + 16
	jk = jj
	goto F
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dX
	bn = ge
	aN = dX
	bo = 0
	bp = c
	cO = gf
	bq = gg
	br = w
	bs = d
	bt = gh
	bu = gi
	bv = gj
	bP = hg
	bw = B
	bx = v
	by = x
	goto h
bY:
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(jn)+4)) = jo
	dZ = gn
	gp = jn
	d0 = jo
	goto bZ
b0:
	m.StepsLeft = b - 1
	qy = Fn2598(m, ac, dZ)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		f = ba
		g = dZ
		h = gp
		i = ac
		j = aj
		k = d0
		l = aS
		n = cq
		o = bc
		p = cr
		u = bO
		q = cs
		r = dY
		s = bd
		t = 21
		goto a
	}
	aL = qy
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aL
	goto b3
b4:
	if aL == 0 {
		goto fQ
	}
	ct = 0
	jp = 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+76)))
	qC = base.B2i32(jq == ct)
	if jq == ct {
		d4 = aL
		cv = ct
		d5 = qC
		aT = jp
		goto n
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+80)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+77)))
	js = base.B2i32(d1 == jr)
	if d1 == jr {
		d4 = js
		cv = ct
		d5 = d1
		aT = jp
		goto n
	}
	gq = js
	gr = ct
	gs = d1
	gt = 0
	goto b5
fQ:
	d4 = aL
	cv = 7
	d5 = d0
	aT = 0
	goto n
b6:
	gu = 0
	qE = m.G1
	if qE == 2 {
		goto fR
	}
	gv = ac
	gw = 25263898
	cu = gu
	jt = gu
fS:
	qN = m.G1
	if qN == 2 {
		goto fT
	}
	ju = gu
fU:
	qU = m.G1
	if qU == 0 {
		goto fV
	}
	gy = jt
fW:
	qW = m.G1
	jv = 0
	if base.B2i32(qW == jv)|base.B2i32(ju == jv) != 0 {
		goto fX
	}
	jw = cu
fY:
	qZ = m.G1
	if qZ == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q9 = m.G1
	if q9 == 1 {
		f = ba
		g = gq
		h = gr
		i = ac
		j = aj
		k = gs
		l = aS
		n = cq
		o = bc
		p = cr
		u = bO
		q = cs
		r = gt
		s = bd
		t = 22
		goto a
	}
	gz = jx
	goto b7
fR:
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH - 16
	qI = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(qI)))
	qJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	qK = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	gv = qJ
	gw = qK
	cu = qL
	jt = qM
	goto fS
f0:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = 0
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = gv
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = gy
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 16
	jx = 0
	goto G
fT:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	ju = qT
	goto fU
fV:
	qV = m.G0
	gx = qV - 16
	m.G0 = gx
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = cu
	gy = gx
	goto fW
fX:
	m.StepsLeft = b - 1
	qX = Fn2370(m, gv, gw, cu)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		goto f0
	}
	jw = qX
	goto fY
fZ:
	m.G0 = gy + 16
	jx = jw
	goto G
b8:
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = gz
	jy = 1
	goto b9
ca:
	jz = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d6)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	if jA != 0 {
		goto H
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	jB = *(*int32)(unsafe.Add(a, uint32(am)+232))
	if jB != 0 {
		goto f1
	}
f2:
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(rc)
H:
	jC = 0
	re = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(re)+4))
	if gA != 0 {
		goto f3
	}
	jE = jC
f4:
	rh = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = rh
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(d6)+24)))
	rj = ri&65523 | jE
	*(*uint16)(unsafe.Add(a, uint32(d6)+24)) = uint16(rj)
	gB = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	jF = 0
	if jA != 0 {
		goto f5
	}
	if gB&8 != 0 {
		goto f6
	}
	d7 = 2
f7:
	if gB&16 != 0 {
		goto f8
	}
	jG = d7 << 2
f9:
	jH = d7
	d8 = 0
	d9 = 1
	jI = jG | d7
ga:
	*(*uint8)(unsafe.Add(a, uint32(am)+11)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(jH)
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(d9)
	*(*uint8)(unsafe.Add(a, uint32(am)+7)) = uint8(d8)
	rk = 3
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(rk)
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+21)))
	gC = rl & 254
	gD = gC | base.B2i32(gB&32 == ea)
	*(*uint8)(unsafe.Add(a, uint32(am)+21)) = uint8(gD)
	rm = base.B2i32(aT == ea)
	if aT == ea {
		F = ba
		gE = rm
		aU = cv
		e = ac
		gF = aj
		be = gD
		G = bb
		y = aS
		bf = gC
		C = bc
		aB = d8
		L = bO
		aM = d9
		H = aT
		D = bd
		goto x
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jJ != 0 {
		goto gb
	}
	jK = 7
gc:
	jL = jJ
	jM = jK
	jN = gD
	jO = gC
	jP = d8
	jQ = d9
	goto cb
f1:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+43)))
	if rd == 2 {
		goto H
	}
	goto f2
f3:
	jD = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = rf
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(jD)+24)))
	jE = rg & 12
	goto f4
f5:
	jH = jF
	d8 = 1
	d9 = jC
	jI = jF
	goto ga
f6:
	d7 = 3
	goto f7
f8:
	jG = 12
	goto f9
gb:
	jK = 0
	goto gc
cc:
	jR = *(*int32)(unsafe.Add(a, uint32(y)+60))
	eb = jR
	ec = base.B2i32(jR == 0)
	goto cd
ce:
	if ec != 0 {
		gI = eb
		eg = ec
		bh = be
		goto cr
	}
	aV = eb - 4
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	if rp != 0 {
		goto t
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	if rq != 0 {
		goto t
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	if rr != 0 {
		goto t
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if rs == 0 {
		goto ge
	}
t:
	aV = aV - 1
	goto gd
ge:
	rt = *(*int32)(unsafe.Add(a, _consts[37]))
	bg = aV
	ed = base.B2i32(rt == 0)
	goto cf
cg:
	if ed != 0 {
		jW = ed
		gH = be
		goto cm
	}
	rv = *(*int32)(unsafe.Add(a, _consts[38]))
	ee = rv
	goto ch
ci:
	m.StepsLeft = b - 1
	rx = m.T0[ee].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ee
		k = be
		l = y
		n = bf
		o = C
		p = aB
		u = L
		q = aM
		r = H
		s = D
		t = 23
		goto a
	}
	gG = rx
	goto cj
ck:
	rA = 28492408
	jS = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = jS - gG
	rB = 28492444
	rC = *(*int32)(unsafe.Add(a, _consts[40]))
	jT = rC - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = jT
	jU = jT
	jV = jS
	goto cl
cn:
	rE = *(*int32)(unsafe.Add(a, _consts[41]))
	ef = rE
	goto co
cp:
	m.StepsLeft = b - 1
	m.T0[ef].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ef
		k = gH
		l = y
		n = bf
		o = C
		p = aB
		u = L
		q = aM
		r = H
		s = D
		t = 24
		goto a
	}
	goto cq
cs:
	if aU != 0 {
		ey = gI
		I = aU
		cD = eg
		N = bh
		cE = bf
		S = aB
		T = aM
		goto o
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if rI == 0 {
		goto gf
	}
	j5 = eg
	j6 = bh
	j7 = aB
	j8 = aM
gg:
	rR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(rR)
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j9 & -17
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	if rS&8 != 0 {
		ab = y
		goto b
	}
	rT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(rT)+12))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(kb)
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+78)))
	eq = rU & 1
	er = kb
	cy = j5
	cz = j6
	aW = j9
	bi = j7
	bj = j8
	goto ct
gf:
	gJ = 1
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eh <= 0 {
		cx = gJ
		en = bh
		eo = aB
		ep = aM
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jX = 0
	if eh != 1 {
		goto gh
	}
	gP = gJ
	j1 = bh
	j2 = jX
	gQ = aB
gi:
	em = *(*int32)(unsafe.Add(a, uint32(cw+j2<<4)+4))
	if em == 0 {
		cx = gP
		en = j1
		eo = gQ
		ep = cw
		goto u
	}
	rP = *(*int32)(unsafe.Add(a, uint32(em)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(rP)+4)) = j3
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(em)+9)))
	if rQ != 0 {
		goto gj
	}
	j4 = gP
gk:
	cx = j4
	en = j3
	eo = gQ
	ep = cw
u:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cx)
	j5 = cx
	j6 = en
	j7 = eo
	j8 = ep
	goto gg
gh:
	gK = eh & 1
	gL = eh & 2147483646
	ei = cw + 20
	gM = gJ
	jY = jX
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei-16)))
	if ej != 0 {
		goto gm
	}
	gN = gM
gn:
	ek = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ek != 0 {
		goto gp
	}
	el = gN
gq:
	gO = jY + 2
	if gO != gL {
		ei = ei + 32
		gM = el
		jY = gO
		goto gl
	}
	if gK == 0 {
		cx = el
		en = gL
		eo = gK
		ep = cw
		goto u
	}
	gP = el
	j1 = gL
	j2 = gO
	gQ = gK
	goto gi
gm:
	rJ = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(rJ)+4)) = rK
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+9)))
	if rL != 0 {
		goto gr
	}
	jZ = gM
gs:
	gN = jZ
	goto gn
gr:
	jZ = 0
	goto gs
gp:
	rM = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(rM)+4)) = rN
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+9)))
	if rO != 0 {
		goto gt
	}
	j0 = gN
gu:
	el = j0
	goto gq
gt:
	j0 = 0
	goto gu
gj:
	j4 = 0
	goto gk
cu:
	if eq != 0 {
		ke = eq
		kf = er
		goto cA
	}
	cA = y + 48
	goto cv
cw:
	kc = 0
	m.StepsLeft = b - 1
	rX = Fn2514(m, e, kc, cA, kc)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		f = F
		g = cA
		h = er
		i = e
		j = cy
		k = cz
		l = y
		n = aW
		o = C
		p = bi
		u = L
		q = bj
		r = H
		s = D
		t = 25
		goto a
	}
	es = rX
	goto cx
cy:
	kd = rZ
	goto cz
cB:
	kg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cB = kg
	et = base.B2i32(kg < 2)
	goto cC
cD:
	if et != 0 {
		ks = cB
		kt = et
		ku = cy
		kv = cz
		goto cR
	}
	kh = 4
	ki = cB<<(uint(kh)%32) - kh
	kj = cB + 1
	goto cE
cG:
	r3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3+bk)))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(r4)+78)))
	eu = r5 & 1
	goto cH
cI:
	if eu != 0 {
		km = eu
		gS = gR
		goto cO
	}
	ev = bl - 2
	cC = y + 48
	goto cJ
cK:
	m.StepsLeft = b - 1
	r8 = Fn2514(m, e, ev, cC, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		f = F
		g = bk
		h = ev
		i = e
		j = bl
		k = cC
		l = y
		n = aW
		o = C
		p = bi
		u = L
		q = bj
		r = H
		s = D
		t = 26
		goto a
	}
	ew = r8
	goto cL
cM:
	kl = sa
	goto cN
cP:
	kn = bk - 16
	ex = bl - 1
	ko = base.B2i32(2 < uint32(ex))
	if 2 < uint32(ex) {
		bk = kn
		kk = ko
		bl = ex
		gR = gS
		goto cF
	}
	kp = kn
	kq = ko
	kr = ex
	goto cQ
cS:
	if aW&1 != 0 {
		ab = y
		goto b
	}
	sd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = sd & -2
	ab = y
	goto b
cT:
	cF = ey
	cG = cD
	aa = cE
	kA = N
	goto cU
cV:
	kB = se
	goto cW
cX:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(G == 27) != 0 {
		goto gv
	}
gw:
	sl = m.G1
	if sl == 0 {
		goto gx
	}
	kD = cG
gy:
	bm = kD
	goto cY
gv:
	m.StepsLeft = b - 1
	Fn2417(m, aa)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		f = F
		g = cF
		h = I
		i = e
		j = cG
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 27
		goto a
	}
	goto gw
gx:
	sm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gT = sm + cG
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = kC
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = kC
	kD = gT
	goto gy
cZ:
	m.StepsLeft = b - 1
	Fn2381(m, e)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		f = F
		g = cF
		h = I
		i = e
		j = bm
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 28
		goto a
	}
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cF
	gU = base.B2i32(I == 3082)
	goto c2
c3:
	if gU == 0 {
		goto gz
	}
gA:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ez = ss
	goto c4
gz:
	sr = base.B2i32(I != 7)
	if I != 7 {
		kW = sr
		eJ = bm
		goto dz
	}
	goto gA
c5:
	if ez != 0 {
		cI = ez
		cJ = bm
		goto f
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if kE != 0 {
		cI = kE
		cJ = bm
		goto f
	}
	su = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(su)
	sv = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < sv {
		goto gB
	}
gC:
	gV = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(gV)
	sw = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = sw + 1
	eA = *(*int32)(unsafe.Add(a, uint32(e)+288))
	kF = base.B2i32(eA == gV)
	if eA == gV {
		cI = eA
		cJ = kF
		goto f
	}
	eB = eA
	gW = kF
	goto c6
gB:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto gC
c7:
	m.StepsLeft = b - 1
	Fn2352(m, eB, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		f = F
		g = eB
		h = I
		i = e
		j = gW
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 29
		goto a
	}
	goto c8
c9:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(kG)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(kG)+164))
	sA = base.B2i32(eC == 0)
	if eC == 0 {
		cI = eC
		cJ = sA
		goto f
	}
	cH = eC
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = 7
	sB = *(*int32)(unsafe.Add(a, uint32(cH)+40))
	kH = sB + 1
	*(*int32)(unsafe.Add(a, uint32(cH)+40)) = kH
	gX = *(*int32)(unsafe.Add(a, uint32(cH)+164))
	if gX != 0 {
		cH = gX
		goto gD
	}
	kI = gX
	kJ = kH
	goto da
db:
	kK = *(*int32)(unsafe.Add(a, uint32(y)+48))
	O = kK
	eD = base.B2i32(kK == 0)
	goto dc
dd:
	if eD != 0 {
		aX = eD
		goto g
	}
	sE = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(sE) <= uint32(O) {
		goto gE
	}
	sF = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(sF) <= uint32(O) {
		goto gF
	}
	sG = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(O) < uint32(sG)) {
		kM = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(O))) = kM
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = O
		aX = kM
		goto g
	}
gE:
	sH = *(*int32)(unsafe.Add(a, uint32(e)+552))
	cK = base.B2i32(sH == 0)
	goto de
gF:
	kL = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(O))) = kL
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = O
	aX = kL
	goto g
df:
	kN = sI
	goto dg
dh:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(G == 30) != 0 {
		goto gG
	}
gH:
	sL = m.G1
	if sL == 0 {
		aX = cK
		goto g
	}
	goto di
gG:
	m.StepsLeft = b - 1
	Fn2280(m, e, O)
	a = m.M
	b = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		f = F
		g = O
		h = I
		i = e
		j = cK
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 30
		goto a
	}
	goto gH
dj:
	sN = *(*int32)(unsafe.Add(a, _consts[37]))
	eE = base.B2i32(sN == 0)
	goto dk
dl:
	if eE != 0 {
		kQ = eE
		goto dr
	}
	sP = *(*int32)(unsafe.Add(a, _consts[38]))
	eF = sP
	goto dm
dn:
	m.StepsLeft = b - 1
	sR = m.T0[eF].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		f = F
		g = O
		h = I
		i = e
		j = eF
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 31
		goto a
	}
	gY = sR
	goto do
dp:
	sU = 28492408
	sV = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = sV - gY
	sW = 28492444
	sX = *(*int32)(unsafe.Add(a, _consts[40]))
	kO = sX - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = kO
	kP = kO
	goto dq
ds:
	sZ = *(*int32)(unsafe.Add(a, _consts[41]))
	eG = sZ
	goto dt
du:
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		f = F
		g = O
		h = I
		i = e
		j = eG
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 32
		goto a
	}
	goto dv
dw:
	gZ = 0
	s3 = m.G1
	if s3 == 2 {
		goto gI
	}
	g0 = e
	g1 = 25167801
	cL = gZ
	kR = gZ
gJ:
	tc = m.G1
	if tc == 2 {
		goto gK
	}
	kS = gZ
gL:
	tj = m.G1
	if tj == 0 {
		goto gM
	}
	g3 = kR
gN:
	tl = m.G1
	kT = 0
	if base.B2i32(tl == kT)|base.B2i32(kS == kT) != 0 {
		goto gO
	}
	kU = cL
gP:
	to = m.G1
	if to == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ty = m.G1
	if ty == 1 {
		f = F
		g = O
		h = I
		i = e
		j = aX
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 33
		goto a
	}
	g4 = kV
	goto dx
gI:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 16
	s7 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(s7)))
	s8 = *(*int32)(unsafe.Add(a, uint32(eH)))
	s9 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	g0 = s8
	g1 = s9
	cL = ta
	kR = tb
	goto gJ
gR:
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = 0
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 4
	tu = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = g0
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = g3
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 16
	kV = 0
	goto I
gK:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	kS = ti
	goto gL
gM:
	tk = m.G0
	g2 = tk - 16
	m.G0 = g2
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = cL
	g3 = g2
	goto gN
gO:
	m.StepsLeft = b - 1
	tm = Fn2370(m, g0, g1, cL)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		goto gR
	}
	kU = tm
	goto gP
gQ:
	m.G0 = g3 + 16
	kV = kU
	goto I
dA:
	kX = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if kX != 0 {
		ad = F
		e1 = kX
		an = I
		J = e
		k8 = eJ
		ao = N
		ap = G
		ak = y
		aq = aa
		ar = C
		as = S
		aw = L
		at = T
		au = H
		av = D
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = D
	eK = y + 16
	goto dB
dC:
	kY = 0
	tC = m.G1
	if tC == 2 {
		goto gS
	}
	g5 = e
	g6 = 25206595
	cM = eK
	kZ = kY
gT:
	tL = m.G1
	if tL == 2 {
		goto gU
	}
	k0 = kY
gV:
	tS = m.G1
	if tS == 0 {
		goto gW
	}
	g8 = kZ
gX:
	tU = m.G1
	k1 = 0
	if base.B2i32(tU == k1)|base.B2i32(k0 == k1) != 0 {
		goto gY
	}
	k2 = cM
gZ:
	tX = m.G1
	if tX == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	t7 = m.G1
	if t7 == 1 {
		f = F
		g = eK
		h = I
		i = e
		j = eJ
		k = N
		l = y
		n = aa
		o = C
		p = S
		u = L
		q = T
		r = H
		s = D
		t = 34
		goto a
	}
	k4 = k3
	goto dD
gS:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 16
	tG = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(eL)))
	tI = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	g5 = tH
	g6 = tI
	cM = tJ
	kZ = tK
	goto gT
g1:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = 0
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = g5
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = g8
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 16
	k3 = 0
	goto J
gU:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	k0 = tR
	goto gV
gW:
	tT = m.G0
	g7 = tT - 16
	m.G0 = g7
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = cM
	g8 = g7
	goto gX
gY:
	m.StepsLeft = b - 1
	tV = Fn2370(m, g5, g6, cM)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		goto g1
	}
	k2 = tV
	goto gZ
g0:
	m.G0 = g8 + 16
	k3 = k2
	goto J
dE:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = eN
	bn = F
	aN = eN
	bo = I
	bp = e
	cO = g9
	bq = N
	br = G
	bs = y
	bt = aa
	bu = C
	bv = S
	bP = L
	bw = T
	bx = H
	by = D
	goto h
dF:
	ua = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	k5 = ua
	goto dG
dH:
	k6 = base.B2i32(aN == 0)
	if aN == 0 {
		aC = bn
		bA = aN
		V = bo
		bB = bp
		bC = k6
		bD = bq
		bE = br
		aD = bs
		bF = bt
		bG = bu
		bH = bv
		bQ = bP
		bI = bw
		bJ = bx
		bK = by
		goto d
	}
	k7 = k6
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = 1
	ud = *(*int32)(unsafe.Add(a, uint32(ad)))
	cP = ud
	goto dL
dM:
	k9 = 1
	m.StepsLeft = b - 1
	uf = Fn2356(m, cP, e1, -1, k9, -1)
	a = m.M
	b = m.StepsLeft
	ug = m.G1
	if ug == k9 {
		f = ad
		g = e1
		h = an
		i = J
		j = cP
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		u = aw
		q = at
		r = au
		s = av
		t = 35
		goto a
	}
	la = uf
	goto dN
dO:
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if ha == 0 {
		aC = ad
		bA = ha
		V = an
		bB = J
		bC = cP
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bQ = aw
		bI = at
		bJ = au
		bK = av
		goto d
	}
	K = ha
	bz = base.B2i32(J == 0)
	goto dP
dQ:
	if bz != 0 {
		cQ = bz
		goto y
	}
	uj = *(*int32)(unsafe.Add(a, uint32(J)+380))
	if uint32(uj) <= uint32(K) {
		goto g2
	}
	uk = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(uk) <= uint32(K) {
		goto g3
	}
	um = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if !(uint32(K) < uint32(um)) {
		un = *(*int32)(unsafe.Add(a, uint32(J)+360))
		*(*int32)(unsafe.Add(a, uint32(K))) = un
		*(*int32)(unsafe.Add(a, uint32(J)+360)) = K
		aC = ad
		bA = K
		V = an
		bB = J
		bC = bz
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bQ = aw
		bI = at
		bJ = au
		bK = av
		goto d
	}
g2:
	lb = *(*int32)(unsafe.Add(a, uint32(J)+552))
	lc = base.B2i32(lb == 0)
	if lb == 0 {
		cQ = lc
		goto y
	}
	e2 = lc
	goto dR
g3:
	ul = *(*int32)(unsafe.Add(a, uint32(J)+368))
	*(*int32)(unsafe.Add(a, uint32(K))) = ul
	*(*int32)(unsafe.Add(a, uint32(J)+368)) = K
	aC = ad
	bA = K
	V = an
	bB = J
	bC = bz
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bQ = aw
	bI = at
	bJ = au
	bK = av
	goto d
dS:
	m.StepsLeft = b - 1
	Fn2280(m, J, K)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		f = ad
		g = K
		h = an
		i = J
		j = e2
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		u = aw
		q = at
		r = au
		s = av
		t = 36
		goto a
	}
	goto dT
dU:
	us = *(*int32)(unsafe.Add(a, _consts[37]))
	e3 = base.B2i32(us == 0)
	goto dV
dW:
	if e3 != 0 {
		lf = e3
		hc = cQ
		goto d2
	}
	uu = *(*int32)(unsafe.Add(a, _consts[38]))
	e4 = uu
	goto dX
dY:
	m.StepsLeft = b - 1
	uw = m.T0[e4].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		f = ad
		g = K
		h = an
		i = e4
		j = cQ
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		u = aw
		q = at
		r = au
		s = av
		t = 37
		goto a
	}
	hb = uw
	goto dZ
d0:
	uz = 28492408
	uA = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = uA - hb
	uB = 28492444
	uC = *(*int32)(unsafe.Add(a, _consts[40]))
	ld = uC - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = ld
	le = ld
	goto d1
d3:
	uE = *(*int32)(unsafe.Add(a, _consts[41]))
	e5 = uE
	goto d4
d5:
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		f = ad
		g = K
		h = an
		i = e5
		j = hc
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		u = aw
		q = at
		r = au
		s = av
		t = 38
		goto a
	}
	goto d6
d7:
	if V == 0 {
		ab = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = V
	uI = *(*int32)(unsafe.Add(a, uint32(aC)))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(uI)+16)))
	if uJ&1 == 0 {
		ab = aD
		goto b
	}
	switch V - 100 {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	if V == 516 {
		bM = 25317875
		bN = V
		goto e
	}
	lg = 25213579
	bL = V & 255
	if 28 < uint32(bL) {
		bM = lg
		bN = bL
		goto e
	}
	if int32(1)<<(uint(bL)%32)&21037060 != 0 {
		bM = lg
		bN = bL
		goto e
	}
	uK = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[42])))
	bM = uK
	bN = bL
e:
	hd = bM
	lh = bN
	goto d8
g5:
	bM = 25271913
	bN = V
	goto e
g4:
	bM = 25271891
	bN = V
	goto e
d9:
	li = 1
	m.StepsLeft = b - 1
	Fn2441(m, aC, hd, -1, li, 0)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == li {
		f = aC
		g = hd
		h = lh
		i = bB
		j = bC
		k = bD
		l = aD
		n = bF
		o = bG
		p = bH
		u = bQ
		q = bI
		r = bJ
		s = bK
		t = 39
		goto a
	}
	goto ea
eb:
	m.G0 = ab - -64
	goto ec
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, qw, qx, qy, qz, qA, G, qB, qC, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, qM, qN, qO, qP, qQ, gI, gJ, j3, j4, gK, j5, j6, j7, gL int32
	var j8, j9, ka, kb, kc, kd, ke, qR, qS, qT, qU, qV, qW, qX, kf, qY int32
	var qZ, kg, gM, ec, gN, q0, kh, ki, gO, gP, gQ, kj, kk, kl, km, kn int32
	var gR, ed, ko, q1, kp, kq, kr, q2, ks, kt, ku, kv, kw, kx, ky, kz int32
	var gS, gT, cC, kA, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, q3, kB, kC, kD, kE, aI, au, g7, kF, g8, g9, ha, L, hb, av int32
	var aw, aJ, kG, hc, am, ax, hd, q4, kH, q5, ee, W, q6, kI, ay, kJ int32
	var kK, he, ef, hf, an, hg, q7, kL, q8, eg, az, q9, hh, hi, hj, hk int32
	var kM, kN, kO, kP, hl, cD, kQ, kR, kS, kT, kU, kV, kW, bS, kX, kY int32
	var eh, ra, kZ, rb, O, hm, ei, rc, k0, k1, cE, ej, k2, k3, k4, rd int32
	var cF, ek, el, re, k5, rf, k6, k7, rg, rh, ri, rj, aK, em, a6, rk int32
	var hn, rl, rm, k8, k9, rn, ro, en, la, eo, rp, lb, lc, ld, cG, cH int32
	var cI, rq, ho, rr, le, lf, ep, a7, cJ, cK, rs, hp, lg, rt, hq, hr int32
	var hs, ru, lh, li, lj, lk, ht, cL, hu, ll, lm, ln, hv, hw, bT, aL int32
	var rv, cM, rw, hx, lo, hy, lp, lq, rx, P, cN, eq, bU, ry, lr, rz int32
	var ls, rA, rB, rC, rD, aM, er, a8, rE, lt, rF, rG, lu, lv, rH, rI int32
	var es, lw, et, rJ, lx, ly, lz, cO, cP, a9, rK, hz, eu, hA, lA, lB int32
	var cQ, bV, bW, bX, bY, bZ, rL, ev, lC, lD, lE, lF, rM, rN, lG, b0 int32
	var lH, ew, b1, ex, ey, ez, eA, rO, eB, lI, lJ, hB, rP, lK, lL, hC int32
	var cR, lM, hD, lN, hE, lO, lP, lQ, hF, lR, lS, lT, lU, lV, lW, lX int32
	var rQ, hG, rR, lY, lZ, l2, l3, l4, l5, E, hH, cS, aN, aO, hI, aA int32
	var eC, d, h, H, aB, i, aC, F, aD, rS, rT, l6, l7, l8, hJ, ao int32
	var c, rU, rV, rW, l9, rX, rY, ma, mb, rZ, r0, b2, cT, cU, r1, mc int32
	var r2, r3, r4, eD, r5, md, eE, r6, me, hK, r7, r8, r9, cV, sa, sb int32
	var sc, mf, eF, eG, hL, f, sd, mg, mh, mi, mj, eH, hM, hN, se, mk int32
	var ml, mm, cW, mn, X, mo, hO, ba, bb, ap, bc, sf, hP, mp, sg, eI int32
	var eJ, sh, mq, eK, eL, eM, si, sj, sk, bd, sl, sm, be, Y, sn, so int32
	var sp, eN, sq, sr, eO, ss, st, su, hQ, sv, sw, sx, sy, sz, mr, ms int32
	var mt, eP, sA, sB, cX, sC, sD, sE, hR, mu, sF, sG, mv, mw, hS, mx int32
	var my, sH, hT, mz, mA, mB, mC, mD, mE, eQ, mF, eR, bf, bg, sI, aE int32
	var b3, b4, sJ, mG, mH, mI, sK, mJ, mK, mL, eS, eT, mM, mN, mO, mP int32
	var mQ, mR, mS, hU, mT, mU, mV, mW, mX, mY, mZ, aq, sL, aF, g, hV int32
	var eU, eV, eW, eX, aP, sM, m0, m1, eY, hW, m2, m3, hX, ab, eZ, hY int32
	var m4, sN, e0, sO, m5, m6, sP, m7, sQ, sR, cY, cZ, e1, m8, m9, na int32
	var nb, hZ, h0, h1, bh, bi, sS, sT, nc, sU, nd, e2, c0, bj, sV, ne int32
	var sW, sX, c1, b5, sY, nf, sZ, s0, s1, e3, s2, ng, c2, s3, s4, s5 int32
	var c3, s6, nh, ni, s7, h2, s8, h3, nj, s9, ta, tb, e4, nk, tc, td int32
	var te, h4, tf, nl, nm, tg, e5, nn, th, ti, tj, h5, tk, tl, no, np int32
	var nq, h6, h7, c4, tm, tn, ar, e6, to, h8, e7, e8, tp, nr, tq, ns int32
	var nt, h9, nu, nv, bk, bl, bm, bn, bo, bp, bq, br, bs, tr, nw, c5 int32
	var b6, b7, c6, ac, b8, c7, ad, ae, ts, tt, nx, e9, ia, as, tu, ny int32
	var nz, nA, bt, c8, b9, ib, tv, tw, fa, tx, fb, ty, tz, fc, ca, tA int32
	var tB, fd, tC, tD, tE, ic, tF, tG, tH, tI, tJ, nB, nC, nD, id, tK int32
	var tL, fe, tM, tN, tO, tP, nE, ie, cb, ff, tQ, nF, fg, nG, nH, nI int32
	var nJ, nK, c9, cc, cd, ce, tR, fh, tS, tT, fi, tU, tV, fj, tW, tX int32
	var tY, ig, tZ, t0, t1, t2, t3, nL, nM, nN, ih, t4, t5, fk, t6, t7 int32
	var nO, fl, t8, nP, nQ, bu, nR, nS, ii, nT, N, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, t9, da, ij, db, ua, ub, nU, fm, at, fn, bF int32
	var cf, uc, ud, nV, ue, uf, dc, cg, ug, nW, uh, ui, uj, fo, uk, nX int32
	var ik, ul, um, un, ch, uo, nY, up, nZ, n0, n1, il, im, uq, ur, n2 int32
	var n3, in, dd, de, df, dg, bG, dh, di, dj, dk, fp, dl, dm, dn, do int32
	var dp, dq, us, n4, n5, io, ip, ut, iq, fq, ir, fr, is, it, iu, iv int32
	var iw, fs, ix, iy, iz, iA, iB, iC, iD, uu, ft, fu, fv, fw, fx, iE int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, uv, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, fJ, iP, iQ, iR, iS, iT, iU, uw, n6, n7 int32
	var dr, Z, ds, ci, aQ, V, bH, bI, bJ, S, af, aR, aS, I, aT, ag int32
	var aU, ux, n8, iV, dt, uy, n9, fK, aV, uz, uA, du, ah, uB, oa, uC int32
	var uD, uE, fL, uF, ob, iW, uG, uH, uI, uJ, fM, uK, oc, od, uL, oe int32
	var uM, fN, uN, of, og, uO, oh, iX, uP, oi, K, iY, iZ, i0, dv, uQ int32
	var aG, i1, oj, dw, ok, ol, cj, i2, i3, i4, uR, uS, uT, uU, i5, uV int32
	var om, on, oo, op, oq, or, os, ot, dx, fO, dy, dz, uW, i6, ou, ov int32
	var ow, dA, aW, uX, ox, oy, uY, uZ, u0, u1, ck, dB, oz, bK, oA, oB int32
	var aa, u2, u3, i7, oC, u4, u5, u6, fP, oD, u7, u8, u9, i8, va, oE int32
	var oF, vb, fQ, oG, vc, vd, ve, i9, vf, vg, bL, ja, oH, oI, cl, oJ int32
	var cm, vh, oK, oL, oM, oN, oO, oP, fR, oQ, jb, jc, oR, oS, oT, oU int32
	var jd, oV, je, oW, vi, jf, oX, oY, oZ, jg, o0, o1, o2, o3, o4, o5 int32
	var jh, fS, fT, fU, fV, fW, cn, vj, o6, o7, vk, o8, o9, pa, pb, pc int32
	var pd, vl, vm, dC, fX, ji, fY, jj, jk, jl, jm, jn, jo, jp, vn, vo int32
	var fZ, vp, vq, f0, vr, vs, vt, jq, vu, vv, vw, vx, vy, pe, pf, pg int32
	var vz, vA, f1, vB, vC, ph, vD, dD, pi, pj, f2, f3, f4, vE, vF, pk int32
	var f5, pl, pm, f6, f7, jr, vG, pn, po, js, vH, pp, vI, pq, pr, ps int32
	var pt, pu, vJ, pv, jt, ju, f8, jv, vK, vL, pw, dE, px, py, pz, pA int32
	var dF, dG, co, dH, vM, jw, jx, vN, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, vO, vP, vQ, vR, vS, vT, J int32
	var vU, vV, vW int32
	var jy, vX, vY, vZ, pB, f9, pC, dI, pD, dJ, ga, gb, v0, pE, pF, pG int64
	var pH, jz, jA, jB, jC, jD, aX, e, gc, pI, dK, dL, dM, dN, pJ, jE int64
	var gd, ge, cp, aY, pK, dO, dP, dQ, pL, dR, gf, gg, pM, aZ, gh, cq int64
	var a0, pN, bM, v1, pO, cr, cs, gi, gj, gk, pP, pQ, T, a1, U, dS int64
	var gl, jF, v2, aH, pR, dT, pS, pT, gm, gn, jG, v3, pU, pV, jH, dU int64
	var ct, bN, v4, dV, pW, gp, jI, pX, pY, pZ, p0, gq, jJ, Q, gr, p1 int64
	var jK, gs, p2, a2, cu, p3, p4, jL, p5, p6, dW, p7, dX, cv, cw, bO int64
	var bP, bQ, ai, aj, ak, gt, gu, bR, gv, p8, a3, cx, p9, qa, dY, dZ int64
	var d0, jM, jN, jO, gw, gx, gy, jP, jQ, jR, al, a4, a5, d1, jS, jT int64
	var qb, gz, jU, v5, qc, qd, qe, d2, v6, qf, qg, cy, jV, v7, v8, cz int64
	var gA, v9, jW, qh, jX, cA, wa, jY, qi, qj, d3, qk, d4, jZ, d5, gB int64
	var d6, cB, d7, gC, d8, d9, j0, ql, qm, ea, eb, qn, qo, qp, wb, qq int64
	var wc, gD, gE, gF, wd, qr, qs, qt, gG, j1, j2, gH, qu, qv, we, B int64
	var C, D int64
	_, _, _, _, _, _, _, _ = sw, sy, tG, tI, t0, t2, vv, vx
	R = 0
	jy = 0
	qw = m.G1
	if qw == 2 {
		goto I
	}
	gI = l0
	gJ = l1
	j3 = R
	j4 = R
	gK = R
	j5 = R
	pB = jy
	j6 = R
	f9 = jy
	j7 = R
	gL = R
	j8 = R
	j9 = R
	ka = R
	kb = R
	kc = R
	kd = R
	ke = R
	pC = jy
J:
	qR = m.G1
	if qR == 2 {
		goto K
	}
	kf = R
L:
	qY = m.G1
	if qY == 0 {
		goto M
	}
	ks = j3
	kt = j4
	ku = gK
	pG = pB
	pH = f9
	kv = j7
	kw = gL
	kx = j8
	ky = j9
	kz = kd
N:
	gS = gI
	gT = gJ
	cC = ks
	kA = kt
	gU = ku
	gV = j5
	jz = pG
	gW = j6
	jA = pH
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
	jB = pC
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = m.G1
	if q3 == 0 {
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
	jC = jz
	ha = gW
	jD = jA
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
	aX = jB
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q4 = m.G1
	if q4 == 0 {
		goto S
	}
	ee = kF
	W = kG
T:
	q6 = m.G1
	if q6 == 0 {
		goto U
	}
	kI = hb
	ay = hd
V:
	kJ = g7
	kK = ee
	he = g8
	ef = g9
	e = jC
	hf = ha
	gc = jD
	an = kI
	hg = hc
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = m.G1
	if q7 == 0 {
		goto X
	}
	eg = kJ
	az = kK
Y:
	q9 = m.G1
	if q9 == 0 {
		goto Z
	}
	kS = eg
	kT = he
	kU = hf
	pJ = gc
	kV = hg
aa:
	kW = kS
	bS = kT
	kX = ef
	kY = kU
	jE = pJ
	eh = kV
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ra = m.G1
	if ra == 0 {
		goto ac
	}
	O = kW
	hm = kX
	ei = kY
ad:
	rc = m.G1
	if rc == 0 {
		goto ae
	}
	cF = hm
	ek = ei
	ge = jE
	el = eh
af:
	re = m.G1
	if cF != 0 {
		goto ag
	}
	k5 = 1
ah:
	if k5 != 0 {
		goto ai
	}
aj:
	ri = m.G1
	if ri == 0 {
		goto ak
	}
	aK = cF
al:
	em = ek
	cp = ge
	a6 = el
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(aJ == 1) != 0 {
		goto am
	}
an:
	rm = m.G1
	if rm == 0 {
		goto ao
	}
	lc = em
	pK = cp
	ld = a6
ap:
	cG = aK
	cH = lc
	dO = pK
	cI = ld
c:
	rq = m.G1
	if rq == 0 {
		goto aq
	}
	le = O
	lf = cG
ar:
	ep = le
	a7 = lf
	cJ = cH
	dP = dO
	cK = cI
l:
	rs = m.G1
	if rs|a7 == 0 {
		goto as
	}
	lg = bS
at:
	rt = m.G1
	if rt == 0 {
		goto au
	}
	ln = ep
	hv = lg
	hw = a7
	bT = cJ
	pM = dP
	aL = cK
av:
	rv = m.G1
	if rv == 0 {
		goto aw
	}
	P = ln
	cN = az
	eq = hv
	bU = hw
	gh = pM
ax:
	ry = m.G1
	if cN != 0 {
		goto ay
	}
	lr = 1
az:
	if lr != 0 {
		goto aA
	}
aB:
	rC = m.G1
	if rC == 0 {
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
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(aJ == 3) != 0 {
		goto aE
	}
aF:
	rG = m.G1
	if rG == 0 {
		goto aG
	}
	ly = er
	lz = a8
	pN = cq
aH:
	cO = aM
	cP = ly
	a9 = lz
	bM = pN
d:
	rK = m.G1
	if rK == 0 {
		goto aI
	}
	lA = cO
	lB = cP
	pO = e
aJ:
	cQ = P
	bV = lA
	bW = lB
	bX = bU
	cr = pO
	bY = a9
	cs = bM
	bZ = aL
e:
	rL = m.G1
	if rL == 0 {
		goto aK
	}
	lE = cQ
	lF = an
aL:
	rM = m.G1
	if rM == 0 {
		goto aM
	}
	lG = lE
aN:
	b0 = lG
	lH = bV
	ew = bW
	b1 = bX
	gi = cr
	ex = bY
	gj = cs
	ey = lF
	ez = bZ
	eA = ay
aO:
	rO = m.G1
	if rO == 0 {
		goto aP
	}
	lJ = lH
	hB = am
aQ:
	rP = m.G1
	if rP == 0 {
		goto aR
	}
	lL = lJ
aS:
	hC = aI
	cR = au
	lM = b0
	hD = lL
	lN = ew
	hE = b1
	gk = gi
	lO = ex
	pP = gj
	lP = L
	lQ = ey
	hF = av
	lR = aw
	lS = aJ
	lT = W
	lU = ez
	lV = hB
	lW = ax
	lX = eA
	pQ = aX
aT:
	rQ = m.G1
	if rQ == 0 {
		goto aU
	}
	lZ = hC
	l2 = lR
	l3 = lU
	l4 = lW
aV:
	l5 = lZ
	E = cR
	hH = lM
	cS = hD
	aN = lN
	aO = hE
	T = gk
	hI = lO
	a1 = pP
	aA = lP
	eC = lQ
	d = hF
	h = l2
	H = lS
	aB = lT
	i = l3
	aC = lV
	F = l4
	aD = lX
	U = pQ
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rS = m.G1
	if rS == 0 {
		goto aX
	}
	hJ = l5
	ao = hH
	c = hI
aY:
	rU = m.G1
	if rU == 0 {
		goto aZ
	}
	b2 = hJ
	cT = cS
	cU = eC
a0:
	r1 = m.G1
	if cT != 0 {
		goto a1
	}
	mc = 1
a2:
	if mc != 0 {
		goto a3
	}
	eE = cT
a4:
	r6 = m.G1
	if r6 == 0 {
		goto a5
	}
	hK = ao
	dS = a1
a6:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(H == 5) != 0 {
		goto a7
	}
	cV = cU
a8:
	sa = m.G1
	if sa == 0 {
		goto a9
	}
	mf = hK
ba:
	eF = b2
	eG = mf
	hL = eE
	gl = dS
	f = cV
n:
	sd = m.G1
	if sd == 0 {
		goto bb
	}
	eH = eG
	hM = hL
	hN = aN
bc:
	se = m.G1
	if se == 0 {
		goto bd
	}
	ml = hM
	mm = aC
be:
	cW = eF
	mn = eH
	X = ml
	mo = hN
	hO = aO
	jF = gl
	ba = aA
	bb = aB
	ap = mm
	bc = aD
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = m.G1
	if sf == 0 {
		goto bg
	}
	eI = mn
	eJ = mo
bh:
	sh = m.G1
	if sh == 0 {
		goto bi
	}
	eK = eI
	eL = eJ
	eM = hO
	aH = jF
bj:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(H == 6) != 0 {
		goto bk
	}
	bd = eM
bl:
	sl = m.G1
	if sl == 0 {
		goto bm
	}
	be = eK
	Y = eL
bn:
	sn = m.G1
	if sn == 0 {
		goto bo
	}
	eN = cW
bp:
	sq = m.G1
	if sq == 0 {
		goto bq
	}
	eO = eN
br:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(H == 7) != 0 {
		goto bs
	}
	hQ = be
bt:
	sv = m.G1
	if sv == 0 {
		goto bu
	}
	ms = eO
bv:
	mt = ms
	eP = hQ
bw:
	sA = m.G1
	if sA == 0 {
		goto bx
	}
	cX = mt
by:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(H == 8) != 0 {
		goto bz
	}
bA:
	sE = m.G1
	if sE == 0 {
		c5 = cX
		b6 = eP
		b7 = X
		c6 = Y
		ac = bd
		ai = T
		aj = aH
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ak = U
		goto f
	}
	hR = cX
	mu = eP
bB:
	sF = m.G1
	if sF == 0 {
		goto bC
	}
	mw = hR
	hS = mu
	mx = Y
	my = bd
	pR = aH
bD:
	sH = m.G1
	if sH != 0 {
		goto bE
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS+36)))
	mz = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mA
	mB = hT
	mC = mz
	mD = mA
	mE = 0
bF:
	eQ = mw
	mF = mB
	eR = mC
	bf = mD
	dT = pR
	bg = mE
bG:
	sI = m.G1
	if sI == 0 {
		goto bH
	}
	mN = mF
	mO = X
	mP = eR
	mQ = bb
	mR = ap
	mS = bc
bI:
	hU = eQ
	mT = mN
	mU = mO
	mV = mP
	mW = bf
	pT = dT
	mX = bg
	mY = mQ
	mZ = mR
	aq = mS
bJ:
	sL = m.G1
	if sL == 0 {
		goto bK
	}
	aF = mW
	g = mX
bL:
	hV = hU
	eU = mT
	eV = mU
	eW = mV
	gm = T
	gn = pT
	eX = mY
	aP = mZ
	jG = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sM = m.G1
	if sM == 0 {
		goto bM
	}
	hZ = hV
	h0 = eU
	h1 = eV
	bh = eW
	gq = gm
	jJ = gn
	bi = eX
	Q = jG
bN:
	sS = m.G1
	if sS == 0 {
		goto bO
	}
	e2 = hZ
	c0 = h0
	bj = h1
	jK = jJ
bP:
	sV = m.G1
	if sV == 0 {
		goto bQ
	}
	c1 = e2
	b5 = c0
	a2 = gq
	cu = jK
bR:
	sY = m.G1
	if c1 != 0 {
		goto bS
	}
	nf = 1
bT:
	if nf == 0 {
		c2 = c1
		goto p
	}
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(H == 9) != 0 {
		goto bU
	}
	e3 = c1
bV:
	s2 = m.G1
	if s2 == 0 {
		goto bW
	}
	c2 = e3
p:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(H == 10) != 0 {
		goto bX
	}
	c3 = b5
bY:
	s6 = m.G1
	if s6 == 0 {
		goto bZ
	}
b0:
	nh = c2
	ni = c3
	p3 = a2
	p4 = cu
b1:
	s7 = m.G1
	if s7 == 0 {
		goto b2
	}
	no = nh
	np = bh
b3:
	nq = no
	h6 = ni
	h7 = bj
	c4 = np
	cv = p3
	cw = p4
b4:
	tm = m.G1
	if tm == 0 {
		goto b5
	}
	bk = nq
	bl = h6
	bm = h7
	bn = c4
	bo = aF
	bO = cv
	bP = cw
	bp = g
	bq = bi
	br = aP
	bs = aq
	bQ = Q
b:
	tr = m.G1
	if tr != 0 {
		goto b6
	}
	nw = 0
b7:
	c5 = bk
	b6 = bl
	b7 = bm
	c6 = bn
	ac = nw
	ai = bO
	aj = bP
	b8 = bp
	c7 = bq
	ad = br
	ae = bs
	ak = bQ
f:
	ts = m.G1
	if ts == 0 {
		goto b8
	}
	e9 = c5
	ia = c6
	as = c7
b9:
	tu = m.G1
	if tu == 0 {
		goto ca
	}
	ny = b6
	nz = b7
cb:
	nA = e9
	bt = ny
	c8 = nz
	b9 = ia
	ib = b8
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = m.G1
	if tv == 0 {
		goto cd
	}
	fa = nA
ce:
	tx = m.G1
	if tx == 0 {
		goto cf
	}
	fc = fa
	ca = ib
cg:
	tA = m.G1
	if tA == 0 {
		goto ch
	}
	fd = fc
ci:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(H == 11) != 0 {
		goto cj
	}
	ic = b9
ck:
	tF = m.G1
	if tF == 0 {
		goto cl
	}
	nC = fd
cm:
	nD = nC
	id = ic
cn:
	tK = m.G1
	if tK == 0 {
		goto co
	}
	fe = nD
cp:
	tM = m.G1
	if base.B2i32(tM == 0)|base.B2i32(H == 12) != 0 {
		goto cq
	}
cr:
	tO = m.G1
	if tO == 0 {
		goto cs
	}
	nE = id
ct:
	ie = fe
	cb = nE
	ff = ca
q:
	tQ = m.G1
	if tQ == 0 {
		goto cu
	}
	nH = ie
	nI = bt
	nJ = c8
cv:
	nK = nH
	c9 = nI
	cc = nJ
	cd = cb
	ce = ff
cw:
	tR = m.G1
	if tR != 0 {
		goto cx
	}
	fh = base.B2i32(f == d+32)
cy:
	tS = m.G1
	if tS == 0 {
		goto cz
	}
	fi = fh
cA:
	tU = m.G1
	if tU == 0 {
		goto cB
	}
	fj = fi
cC:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(H == 13) != 0 {
		goto cD
	}
	ig = c9
cE:
	tZ = m.G1
	if tZ == 0 {
		goto cF
	}
	nM = fj
cG:
	nN = nM
	ih = ig
cH:
	t4 = m.G1
	if t4 == 0 {
		goto cI
	}
	fk = nN
cJ:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(H == 14) != 0 {
		goto cK
	}
cL:
	nO = fk
	fl = ih
cM:
	t8 = m.G1
	if t8 == 0 {
		goto cN
	}
	nQ = nO
	bu = E
	nR = fl
	nS = cc
	ii = cd
	nT = ac
	gt = ai
	N = c
	gu = aj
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
	bR = ak
cO:
	t9 = m.G1
	if t9 == 0 {
		goto cP
	}
	fm = nQ
	at = nR
	fn = nS
	bF = ii
	cf = nT
cQ:
	uc = m.G1
	if uc == 0 {
		goto cR
	}
	dc = fm
	cg = fn
	a3 = gt
	cx = gu
cS:
	ug = m.G1
	if dc != 0 {
		goto cT
	}
	nW = 1
cU:
	if nW != 0 {
		goto cV
	}
	ik = dc
cW:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(bz == 16) != 0 {
		goto cX
	}
	ch = cg
cY:
	uo = m.G1
	if uo != 0 {
		goto cZ
	}
	nY = base.B2i32(ch == 0)
	if ch == 0 {
		iF = nY
		iG = bu
		iH = at
		iI = ch
		iJ = bF
		iK = cf
		jP = a3
		iL = N
		jQ = cx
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
		jR = bR
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ch
	*(*uint32)(unsafe.Add(a, uint32(N)+12)) = uint32(a3)
	up = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nZ = nY
	n0 = up
c0:
	n1 = nZ
	il = ch
	p9 = a3
	qa = cx
	im = n0
c1:
	uq = m.G1
	if uq == 0 {
		goto c2
	}
	n3 = n1
c3:
	in = n3
	dd = bu
	de = at
	df = il
	dg = bF
	bG = cf
	dY = p9
	dh = N
	dZ = qa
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
	d0 = bR
s:
	us = m.G1
	if us == 0 {
		goto c4
	}
	io = in
	ip = fp
c5:
	ut = m.G1
	if ut == 0 {
		dr = io
		Z = dd
		ds = de
		ci = df
		aQ = dg
		V = bG
		al = dY
		bH = dh
		a4 = dZ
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
		a5 = d0
		goto g
	}
	iq = io
	fq = dd
	ir = de
	fr = df
	is = dg
	it = bG
	jM = dY
	iu = dh
	jN = dZ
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
	jO = d0
t:
	uu = m.G1
	if uu == 0 {
		goto c6
	}
	ft = iq
	fu = fq
	fv = ir
	fw = fr
	fx = is
	iE = it
	gw = jM
	fy = iu
	gx = jN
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
	gy = jO
u:
	uv = m.G1
	if uv == 0 {
		goto c7
	}
	iF = ft
	iG = fu
	iH = fv
	iI = fw
	iJ = fx
	iK = iE
	jP = gw
	iL = fy
	jQ = gx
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
	jR = gy
r:
	uw = m.G1
	if uw == 0 {
		goto c8
	}
	n6 = iK
	n7 = fJ
c9:
	dr = iF
	Z = iG
	ds = iH
	ci = iI
	aQ = iJ
	V = n6
	al = jP
	bH = iL
	a4 = jQ
	bI = iM
	bJ = iN
	S = iO
	af = n7
	aR = iP
	aS = iQ
	I = iR
	aT = iS
	ag = iT
	aU = iU
	a5 = jR
g:
	ux = m.G1
	if ux == 0 {
		goto da
	}
	iV = dr
	dt = ds
db:
	uy = m.G1
	if uy == 0 {
		goto dc
	}
	fK = iV
	aV = ci
dd:
	uz = m.G1
	if uz == 0 {
		goto de
	}
	du = fK
	ah = dt
df:
	uB = m.G1
	if du != 0 {
		goto dg
	}
	oa = 1
dh:
	if oa != 0 {
		goto di
	}
	iW = du
dj:
	uG = m.G1
	if uG != 0 {
		goto dk
	}
	d1 = base.I64_extend_i32_u(ah)
dl:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(aR == 18) != 0 {
		goto dm
	}
	fM = iW
dn:
	uK = m.G1
	if fM != 0 {
		goto do
	}
	oc = 1
dp:
	if oc == 0 {
		fN = fM
		jT = d1
		goto dq
	}
	od = fM
	jS = d1
dr:
	uL = m.G1
	if uL == 0 {
		goto ds
	}
	fN = od
	jT = jS
dq:
	uN = m.G1
	if uN == 0 {
		goto dt
	}
	oh = fN
	iX = ah
	qb = jT
du:
	uP = m.G1
	if uP == 0 {
		goto dv
	}
	oi = oh
dw:
	K = oi
	iY = iX
	iZ = aV
	i0 = V
	gz = qb
	dv = af
v:
	uQ = m.G1
	if uQ == 0 {
		goto dx
	}
	dC = iY
	fX = iZ
	ji = aQ
	fY = i0
	gG = al
	jj = bH
	j1 = gz
	jk = bI
	jl = bJ
	jm = dv
	jn = aS
	jo = aT
	jp = aU
	j2 = a5
dy:
	vn = m.G1
	if vn == 0 {
		goto dz
	}
	fZ = fX
dA:
	vp = m.G1
	if vp == 0 {
		goto dB
	}
	f0 = fZ
dC:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(aR == 19) != 0 {
		goto dD
	}
	jq = f0
dE:
	vu = m.G1
	if vu == 0 {
		goto dF
	}
	pf = jq
dG:
	pg = pf
dH:
	vz = m.G1
	if vz == 0 {
		goto dI
	}
	f1 = pg
dJ:
	vB = m.G1
	if base.B2i32(vB == 0)|base.B2i32(aR == 20) != 0 {
		goto dK
	}
dL:
	ph = f1
dM:
	vD = m.G1
	if vD == 0 {
		goto dN
	}
	pi = ph
	pj = fY
dO:
	f2 = dC
	f3 = pi
	f4 = pj
	gH = gG
i:
	vE = m.G1
	if vE == 0 {
		goto dP
	}
	pk = f2
dQ:
	f5 = Z
	pl = pk
	pm = f3
	f6 = f4
	qu = gH
	f7 = S
	jr = I
dR:
	vG = m.G1
	if vG == 0 {
		goto dS
	}
	pq = f5
	pr = pm
	ps = f6
	qv = qu
	pt = f7
	pu = jr
dT:
	vJ = m.G1
	if vJ == 0 {
		goto dU
	}
	pz = pr
	pA = ps
dV:
	dF = pq
	dG = pz
	co = pA
	dH = pt
h:
	vM = m.G1
	if vM == 0 {
		goto dW
	}
dX:
	jw = co
	jx = dH
w:
	vN = m.G1
	if vN == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 88
	qA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(G)))
	qC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	qF = *(*int32)(unsafe.Add(a, uint32(G)+20))
	vX = *(*int64)(unsafe.Add(a, uint32(G)+24))
	qG = *(*int32)(unsafe.Add(a, uint32(G)+32))
	vY = *(*int64)(unsafe.Add(a, uint32(G)+36))
	qH = *(*int32)(unsafe.Add(a, uint32(G)+44))
	qI = *(*int32)(unsafe.Add(a, uint32(G)+48))
	qJ = *(*int32)(unsafe.Add(a, uint32(G)+52))
	qK = *(*int32)(unsafe.Add(a, uint32(G)+56))
	qL = *(*int32)(unsafe.Add(a, uint32(G)+60))
	qM = *(*int32)(unsafe.Add(a, uint32(G)+64))
	qN = *(*int32)(unsafe.Add(a, uint32(G)+68))
	qO = *(*int32)(unsafe.Add(a, uint32(G)+72))
	qP = *(*int32)(unsafe.Add(a, uint32(G)+76))
	vZ = *(*int64)(unsafe.Add(a, uint32(G)+80))
	qQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gI = qB
	gJ = qQ
	j3 = qC
	j4 = qD
	gK = qE
	j5 = qF
	pB = vX
	j6 = qG
	f9 = vY
	j7 = qH
	gL = qI
	j8 = qJ
	j9 = qK
	ka = qL
	kb = qM
	kc = qN
	kd = qO
	ke = qP
	pC = vZ
	goto J
a:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = A
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 4
	vT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(vT)))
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
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 88
	m.StepsLeft = b
	return 0
K:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	kf = qX
	goto L
M:
	qZ = m.G0
	kg = qZ - 224
	m.G0 = kg
	gM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(gJ)+32))
	gN = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(gN)+40))
	kh = 0
	ki = base.B2i32(q0 == kh)
	if ki == kh {
		goto dZ
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(gN)+36))
	v0 = *(*int64)(unsafe.Add(a, uint32(q1)))
	kp = ki
	kq = gK
	pE = v0
	pF = f9
	kr = gL
d0:
	q2 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ks = q2
	kt = kp
	ku = kq
	pG = pE
	pH = pF
	kv = gM
	kw = kr
	kx = kg
	ky = ec
	kz = ec + 12
	goto N
dZ:
	gO = gN + 20
	gP = 0
	dI = 0
	pD = f9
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
		gb = pD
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
		pD = gb
		goto d1
	}
	kp = gR
	kq = ed
	pE = ga
	pF = gb
	kr = kj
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
		lM = cC
		hD = kB
		lN = gU
		hE = gV
		gk = jz
		lO = gW
		pP = jA
		lP = gX
		lQ = gY
		hF = gZ
		lR = g0
		lS = g1
		lT = g2
		lU = g3
		lV = g4
		lW = g5
		lX = g6
		pQ = jB
		goto aT
	}
	kC = kB
	kD = 1
	kE = 0
	goto Q
S:
	kH = *(*int32)(unsafe.Add(a, uint32(ax+am<<2)))
	q5 = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	ee = base.B2i32(q5 <= 0)
	W = kH
	goto T
U:
	if ee != 0 {
		b0 = g7
		lH = ee
		ew = g8
		b1 = g9
		gi = jC
		ex = ha
		gj = jD
		ey = hb
		ez = hc
		eA = hd
		goto aO
	}
	kI = 0
	ay = W + 20
	goto V
X:
	kL = ay + an*24
	q8 = *(*int32)(unsafe.Add(a, uint32(kL)+20))
	eg = base.B2i32(q8 == 0)
	az = kL
	goto Y
Z:
	if eg != 0 {
		ln = eg
		hv = he
		hw = ef
		bT = hf
		pM = gc
		aL = hg
		goto av
	}
	hh = az
	hi = 0
	pI = gc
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
		dM = pI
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
		pI = dM
		dK = dN
		goto d4
	}
	kR = base.B2i32(e == dN)
	if e == dN {
		cQ = kR
		bV = az
		bW = hl
		bX = ef
		cr = e
		bY = cD
		cs = dM
		bZ = hk
		goto e
	}
	kS = kR
	kT = az
	kU = cD
	pJ = dM
	kV = hk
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
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+16)))
	O = kZ
	hm = 0
	ei = rb
	goto ad
ae:
	if ei != 0 {
		ep = O
		a7 = hm
		cJ = ei
		dP = jE
		cK = eh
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
	rd = *(*int32)(unsafe.Add(a, uint32(O)+52))
	cF = rd
	ek = k3
	ge = gd
	el = k4
	goto af
d7:
	cE = 0
	ej = base.B2i32(e < gd)
	k2 = base.B2i32(ej&base.B2i32(L != cE) == cE)
	if ej&base.B2i32(L != cE) == cE {
		ep = O
		a7 = cE
		cJ = k2
		dP = gd
		cK = ej
		goto l
	}
	k3 = k2
	k4 = ej
	goto d8
ag:
	k5 = re
	goto ah
ai:
	rf = m.G1
	k6 = 0
	if base.B2i32(rf == k6)|base.B2i32(aJ == k6) != 0 {
		goto d9
	}
ea:
	rh = m.G1
	if rh == 0 {
		cG = cF
		cH = ek
		dO = ge
		cI = el
		goto c
	}
	goto aj
d9:
	k7 = 1
	m.StepsLeft = b - 1
	Fn3810(m, O, k7, e)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == k7 {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = cF
		B = e
		q = ek
		C = ge
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = el
		x = am
		y = ax
		z = ay
		D = aX
		A = 0
		goto a
	}
	goto ea
ak:
	rj = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aK = rj
	goto al
am:
	hn = 1
	m.StepsLeft = b - 1
	Fn3811(m, aK, O, hn, e)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == hn {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = aK
		B = e
		q = em
		C = cp
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = a6
		x = am
		y = ax
		z = ay
		D = aX
		A = hn
		goto a
	}
	goto an
ao:
	k8 = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if k8 != 0 {
		cG = aK
		cH = k8
		dO = cp
		cI = a6
		goto c
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if k9 != 0 {
		cG = aK
		cH = k9
		dO = cp
		cI = a6
		goto c
	}
	rn = *(*int32)(unsafe.Add(a, uint32(O)+72))
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(rn)+4)))
	aY = *(*int64)(unsafe.Add(a, uint32(ro*104+O)+168))
	en = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if en == 0 {
		goto eb
	}
	eo = a6
ec:
	rp = base.B2i32(en == 0)
	if en == 0 {
		em = rp
		cp = aY
		a6 = eo
		goto k
	}
	lb = base.B2i32(e < aY)
	if e < aY {
		em = lb
		cp = aY
		a6 = eo
		goto k
	}
	lc = lb
	pK = aY
	ld = eo
	goto ap
eb:
	la = base.B2i32(e <= aY)
	if e <= aY {
		cG = aK
		cH = en
		dO = aY
		cI = la
		goto c
	}
	eo = la
	goto ec
aq:
	ho = *(*int32)(unsafe.Add(a, uint32(O)+28))
	rr = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	*(*int32)(unsafe.Add(a, uint32(ho)+44)) = 0
	le = ho
	lf = rr
	goto ar
as:
	hp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if hp != 0 {
		kW = ep
		bS = hp
		kX = a7
		kY = cJ
		jE = dP
		eh = cK
		goto ab
	}
	lg = hp
	goto at
au:
	if a7 == 0 {
		goto ed
	}
	lm = a7
ee:
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 1
	jw = lm
	jx = av
	goto w
ed:
	hq = az
	hr = 0
	dQ = 0
	pL = dP
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if ru != 0 {
		ht = hs
		cL = hr
		gf = dQ
		gg = pL
		goto z
	}
	dR = *(*int64)(unsafe.Add(a, uint32(hs)))
	lh = 0
	li = base.B2i32(hr == lh)
	if li == lh {
		goto eg
	}
	lk = li
eh:
	ht = lk
	cL = 1
	gf = dR
	gg = dR
z:
	hu = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	if hu != 0 {
		hq = hu
		hr = cL
		dQ = gf
		pL = gg
		goto ef
	}
	ll = 0
	if cL != 0 {
		cQ = ht
		bV = hu
		bW = cL
		bX = ll
		cr = gf
		bY = cJ
		cs = gg
		bZ = cK
		goto e
	}
	lm = ll
	goto ee
eg:
	lj = base.B2i32(L == base.B2i32(dR < dQ))
	if L == base.B2i32(dR < dQ) {
		ht = lj
		cL = 1
		gf = dQ
		gg = dR
		goto z
	}
	lk = lj
	goto eh
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(cM)))
	rw = base.B2i32(aZ == e)
	if aZ == e {
		cQ = cM
		bV = rw
		bW = hv
		bX = hw
		cr = e
		bY = bT
		cs = aZ
		bZ = aL
		goto e
	}
	hx = 0
	lo = base.B2i32(aZ < e)
	if lo&base.B2i32(L == hx) != 0 {
		lq = lo
		goto A
	}
	hy = base.B2i32(e < aZ)
	lp = hy & base.B2i32(L != 0)
	if lp != 0 {
		lq = hy
		goto A
	}
	cQ = cM
	bV = lp
	bW = hy
	bX = hx
	cr = aZ
	bY = bT
	cs = aZ
	bZ = aL
	goto e
A:
	rx = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	P = cM
	cN = rx
	eq = lq
	bU = hx
	gh = aZ
	goto ax
ay:
	lr = ry
	goto az
aA:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(aJ == 2) != 0 {
		goto ei
	}
ej:
	rB = m.G1
	if rB == 0 {
		cO = cN
		cP = eq
		a9 = bT
		bM = gh
		goto d
	}
	goto aB
ei:
	ls = 1
	m.StepsLeft = b - 1
	Fn3810(m, P, ls, e)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == ls {
		j = aI
		k = au
		l = P
		n = cN
		o = eq
		p = bU
		B = e
		q = bT
		C = gh
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		D = aX
		A = 2
		goto a
	}
	goto ej
aC:
	rD = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aM = rD
	goto aD
aE:
	lt = 1
	m.StepsLeft = b - 1
	Fn3811(m, aM, P, lt, e)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == lt {
		j = aI
		k = au
		l = P
		n = aM
		o = er
		p = bU
		B = e
		q = a8
		C = cq
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		D = aX
		A = 3
		goto a
	}
	goto aF
aG:
	lu = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	if lu != 0 {
		cO = aM
		cP = lu
		a9 = a8
		bM = cq
		goto d
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if lv != 0 {
		cO = aM
		cP = lv
		a9 = a8
		bM = cq
		goto d
	}
	rH = *(*int32)(unsafe.Add(a, uint32(P)+72))
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(rH)+4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(rI*104+P)+168))
	es = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if es == 0 {
		goto ek
	}
	et = a8
el:
	rJ = base.B2i32(es == 0)
	if es == 0 {
		er = rJ
		a8 = et
		cq = a0
		goto m
	}
	lx = base.B2i32(e < a0)
	if e < a0 {
		er = lx
		a8 = et
		cq = a0
		goto m
	}
	ly = lx
	lz = et
	pN = a0
	goto aH
ek:
	lw = base.B2i32(e <= a0)
	if e <= a0 {
		cO = aM
		cP = es
		a9 = lw
		bM = a0
		goto d
	}
	et = lw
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
		jM = e
		iu = a9
		jN = bM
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
		jM = e
		iu = a9
		jN = bM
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
		jO = aX
		goto t
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(P)))
	lA = eu
	lB = hA
	pO = v1
	goto aJ
aK:
	ev = an + 1
	lC = *(*int32)(unsafe.Add(a, uint32(W)+16))
	lD = base.B2i32(ev < lC)
	if ev < lC {
		kJ = lD
		kK = bV
		he = bW
		ef = bX
		e = cr
		hf = bY
		gc = cs
		an = ev
		hg = bZ
		goto W
	}
	lE = lD
	lF = ev
	goto aL
aM:
	rN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lG = rN
	goto aN
aP:
	eB = am + 1
	lI = base.B2i32(eB < b0)
	if eB < b0 {
		g7 = b0
		kF = lI
		g8 = ew
		g9 = b1
		jC = gi
		ha = ex
		jD = gj
		hb = ey
		kG = W
		hc = ez
		am = eB
		hd = eA
		goto R
	}
	lJ = lI
	hB = eB
	goto aQ
aR:
	lK = base.B2i32(b1 == 0)
	if b1 == 0 {
		gS = aI
		gT = au
		cC = b0
		kA = lK
		gU = ew
		gV = b1
		jz = gi
		gW = ex
		jA = gj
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
		jB = aX
		goto O
	}
	lL = lK
	goto aS
aU:
	*(*int64)(unsafe.Add(a, uint32(cR)+24)) = gk
	hG = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	rR = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(rR)+68))
	if lY != 0 {
		pq = cR
		pr = hD
		ps = hE
		qv = gk
		pt = hF
		pu = hG
		goto dT
	}
	lZ = lY
	l2 = 0
	l3 = hG
	l4 = hG + 12
	goto aV
aX:
	rT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l6 = base.B2i32(h < rT)
	if l6 != 0 {
		l7 = *(*int32)(unsafe.Add(a, uint32(F+h<<2)))
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)+16))
		hJ = base.B2i32(1 < l8)
		ao = l8
		c = l7
		goto aY
	}
	dr = l6
	Z = E
	ds = hH
	ci = cS
	aQ = aN
	V = 0
	al = T
	bH = hI
	a4 = a1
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
	a5 = U
	goto g
aZ:
	if hJ == 0 {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	mb = d + 32
	rZ = base.B2i32(uint32(ao) < 5)
	if uint32(ao) < 5 {
		eF = ma
		eG = ao
		hL = rZ
		gl = a1
		f = mb
		goto n
	}
	r0 = *(*int32)(unsafe.Add(a, _consts[33]))
	b2 = ma
	cT = r0
	cU = mb
	goto a0
em:
	rV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if rV != 0 {
		goto B
	}
	rW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if rW != 0 {
		goto B
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	rX = base.B2i32(l9 == 0)
	if l9 == 0 {
		nQ = rX
		bu = E
		nR = ao
		nS = cS
		ii = aN
		nT = aO
		gt = T
		N = c
		gu = a1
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
		bR = U
		goto cO
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eF = rY
	eG = ao
	hL = cS
	gl = a1
	f = d + 32
	goto n
a1:
	mc = r1
	goto a2
a3:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(H == 4) != 0 {
		goto en
	}
	eD = cT
eo:
	r5 = m.G1
	if eD != 0 {
		goto ep
	}
	md = 1
eq:
	if md == 0 {
		ft = b2
		fu = E
		fv = ao
		fw = eD
		fx = aN
		iE = aO
		gw = T
		fy = c
		gx = a1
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
		gy = U
		goto u
	}
	eE = eD
	goto a4
en:
	m.StepsLeft = b - 1
	r3 = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		j = b2
		k = E
		l = ao
		n = cT
		o = aN
		p = aO
		B = T
		q = c
		C = a1
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		D = U
		A = 4
		goto a
	}
	eD = r3
	goto eo
ep:
	md = r5
	goto eq
a5:
	me = ao * 24
	hK = me
	dS = base.I64_extend_i32_u(me)
	goto a6
a7:
	m.StepsLeft = b - 1
	r8 = Fn2292(m, dS)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		j = b2
		k = E
		l = hK
		n = eE
		o = aN
		p = aO
		B = T
		q = c
		C = dS
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		D = U
		A = 5
		goto a
	}
	cV = r8
	goto a8
a9:
	sb = base.B2i32(cV == 0)
	if cV == 0 {
		ft = b2
		fu = E
		fv = sb
		fw = eE
		fx = aN
		iE = aO
		gw = T
		fy = c
		gx = dS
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
		gy = U
		goto u
	}
	sc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = sc
	goto ba
bb:
	mg = eG * 24
	mh = 0
	mi = base.B2i32(mg == mh)
	if mi == mh {
		goto er
	}
es:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eH = base.B2i32(mj <= 0)
	hM = mi
	hN = mj
	goto bc
er:
	base.MemoryFill(m, f, int32(0), mg)
	goto es
bd:
	if eH != 0 {
		hU = eF
		mT = eH
		mU = hM
		mV = hN
		mW = aO
		pT = gl
		mX = aA
		mY = aB
		mZ = aC
		aq = aD
		goto bJ
	}
	mk = 0
	ml = mk
	mm = mk
	goto be
bg:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hP
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hP
	mp = X + c
	sg = *(*int32)(unsafe.Add(a, uint32(mp+40)))
	eI = mp
	eJ = base.B2i32(sg == hP)
	goto bh
bi:
	if eJ != 0 {
		mw = cW
		hS = eI
		mx = eJ
		my = hO
		pR = jF
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	mq = 20
	v2 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	eK = eI + mq
	eL = d + 16
	eM = d + mq
	aH = v2
	goto bj
bk:
	m.StepsLeft = b - 1
	sj = Fn3727(m, eK, aH, d, eL, eM)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		j = cW
		k = E
		l = eK
		n = X
		o = eL
		p = eM
		B = T
		q = c
		C = aH
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		D = U
		A = 6
		goto a
	}
	bd = sj
	goto bl
bm:
	sm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = base.B2i32(bd == 0)
	Y = sm
	goto bn
bo:
	if be != 0 {
		hR = cW
		mu = be
		goto bB
	}
	so = base.B2i32(Y == 0)
	if Y == 0 {
		c5 = so
		b6 = be
		b7 = X
		c6 = Y
		ac = bd
		ai = T
		aj = aH
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ak = U
		goto f
	}
	sp = *(*int32)(unsafe.Add(a, _consts[37]))
	eN = base.B2i32(sp == 0)
	goto bp
bq:
	if eN != 0 {
		mt = eN
		eP = be
		goto bw
	}
	sr = *(*int32)(unsafe.Add(a, _consts[38]))
	eO = sr
	goto br
bs:
	m.StepsLeft = b - 1
	st = m.T0[eO].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		j = eO
		k = E
		l = be
		n = X
		o = Y
		p = bd
		B = T
		q = c
		C = aH
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		D = U
		A = 7
		goto a
	}
	hQ = st
	goto bt
bu:
	sw = 28492408
	sx = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = sx - hQ
	sy = 28492444
	sz = *(*int32)(unsafe.Add(a, _consts[40]))
	mr = sz - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = mr
	ms = mr
	goto bv
bx:
	sB = *(*int32)(unsafe.Add(a, _consts[41]))
	cX = sB
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		j = cX
		k = E
		l = eP
		n = X
		o = Y
		p = bd
		B = T
		q = c
		C = aH
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		D = U
		A = 8
		goto a
	}
	goto bA
bC:
	sG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	eQ = hR
	mF = mv
	eR = Y
	bf = sG
	dT = aH
	bg = base.B2i32(Y == mv)
	goto bG
bE:
	mB = hS
	mC = mx
	mD = my
	mE = ba
	goto bF
bH:
	aE = X + f
	*(*int32)(unsafe.Add(a, uint32(aE))) = eR
	b3 = aE + 16
	pS = 0
	*(*int64)(unsafe.Add(a, uint32(b3))) = pS
	b4 = aE + 8
	*(*int64)(unsafe.Add(a, uint32(b4))) = pS
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = bf
	m.StepsLeft = b - 1
	sJ = Fn3825(m, eR, bf, b4, b3)
	a = m.M
	b = m.StepsLeft
	mG = 0
	mH = base.B2i32(sJ == mG)
	if mH == mG {
		goto et
	}
	mJ = aE + 12
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(bg)
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aE+13))))
	if mK != 0 {
		bk = eQ
		bl = mK
		bm = X
		bn = mJ
		bo = bf
		bO = T
		bP = dT
		bp = bg
		bq = b3
		br = ap
		bs = b4
		bQ = U
		goto b
	}
	mL = X + 24
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = ap + 1
	mM = base.B2i32(eT < eS)
	if eT < eS {
		cW = eQ
		mn = mM
		X = mL
		mo = eS
		hO = bf
		jF = dT
		ba = bg
		bb = b3
		ap = eT
		bc = b4
		goto bf
	}
	mN = mM
	mO = mL
	mP = eS
	mQ = b3
	mR = eT
	mS = b4
	goto bI
et:
	*(*uint8)(unsafe.Add(a, uint32(aE+12))) = uint8(bg)
	mI = aE + 13
	sK = 1
	*(*uint8)(unsafe.Add(a, uint32(mI))) = uint8(sK)
	bk = mI
	bl = aE
	bm = X
	bn = mH
	bo = bf
	bO = T
	bP = dT
	bp = bg
	bq = b3
	br = ap
	bs = b4
	bQ = U
	goto b
bK:
	aF = hU & 255
	g = c + 4
	goto bL
bM:
	v3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	m0 = eU
	m1 = eV
	eY = eW
	pU = gm
	pV = gn
	hW = eX
	jH = v3
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eY {
		goto ev
	}
	m8 = m0
	m9 = m1
	na = eY
	pY = pU
	pZ = pV
	nb = hW
	p0 = jH
ew:
	hZ = base.B2i32(aF == 0)
	h0 = m8
	h1 = m9
	bh = na
	gq = pY
	jJ = pZ
	bi = nb
	Q = p0
	goto bN
ev:
	m2 = 1
	m3 = eY
	dU = 0
	hX = hW
	ct = jH
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = dU + ct
	ab = f + base.I32_wrap_i64(dU)*24
	v4 = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if bN != v4 {
		goto ey
	}
	cY = m2
	cZ = m3
	e1 = hX
	gp = ct
ez:
	jI = base.I64_extend_i32_s(cZ)
	pX = dU + 1
	if pX < jI {
		m2 = cY
		m3 = cZ
		dU = pX
		hX = e1
		ct = gp
		goto ex
	}
	if cY == 0 {
		m0 = ab
		m1 = cY
		eY = cZ
		pU = bN
		pV = jI
		hW = e1
		jH = gp
		goto eu
	}
	m8 = ab
	m9 = cY
	na = cZ
	pY = bN
	pZ = jI
	nb = e1
	p0 = gp
	goto ew
ey:
	eZ = ab + 16
	hY = ab + 8
	m4 = hX
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if bN <= dV {
		goto eB
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ab)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	sO = Fn3825(m, sN, e0, hY, eZ)
	a = m.M
	b = m.StepsLeft
	m5 = 0
	m6 = base.B2i32(sO == m5)
	if m6 == m5 {
		goto eC
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+13)))
	sQ = base.B2i32(m7 == 0)
	if m7 == 0 {
		m4 = e0
		goto eA
	}
	bk = sQ
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bO = bN
	bP = dV
	bp = g
	bq = e0
	br = aP
	bs = aq
	bQ = ct
	goto b
eB:
	if bN < dV {
		goto eD
	}
	pW = ct
eE:
	sR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = 0
	cZ = sR
	e1 = m4
	gp = pW
	goto ez
eC:
	sP = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+13)) = uint8(sP)
	bk = m6
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bO = bN
	bP = dV
	bp = g
	bq = e0
	br = aP
	bs = aq
	bQ = ct
	goto b
eD:
	pW = dV - dU
	goto eE
bO:
	if hZ == 0 {
		goto eF
	}
	p1 = jJ
eG:
	nc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nd = sU + 15
	e2 = base.B2i32(uint32(nd) <= uint32(nc))
	c0 = nc
	bj = nd
	jK = p1
	goto bP
eF:
	gr = Q & 2147483647
	sT = base.B2i32(gr != 0)
	if gr != 0 {
		nq = sT
		h6 = h0
		h7 = h1
		c4 = bh
		cv = gq
		cw = gr
		goto b4
	}
	p1 = gr
	goto eG
bQ:
	if e2 != 0 {
		nh = e2
		ni = c0
		p3 = gq
		p4 = jK
		goto b1
	}
	if c0 != 0 {
		goto eH
	}
	ne = 64
eI:
	gs = base.I64_extend_i32_s(ne)
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = gs << 1
	if uint64(gs) < uint64(base.I64_extend_i32_u(bj)) {
		gs = p2
		goto eJ
	}
	sW = *(*int32)(unsafe.Add(a, uint32(g)))
	sX = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = sX
	b5 = sW
	a2 = gs
	cu = p2
	goto bR
eH:
	ne = c0
	goto eI
bS:
	nf = sY
	goto bT
bU:
	m.StepsLeft = b - 1
	s0 = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		j = c1
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		B = a2
		q = c
		C = cu
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		D = Q
		A = 9
		goto a
	}
	e3 = s0
	goto bV
bW:
	ng = base.B2i32(e3 == 0)
	if e3 == 0 {
		c2 = ng
		goto p
	}
	c5 = ng
	b6 = b5
	b7 = bj
	c6 = bh
	ac = 7
	ai = a2
	aj = cu
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ak = Q
	goto f
bX:
	m.StepsLeft = b - 1
	s4 = Fn2295(m, b5, a2)
	a = m.M
	b = m.StepsLeft
	s5 = m.G1
	if s5 == 1 {
		j = c2
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		B = a2
		q = c
		C = cu
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		D = Q
		A = 10
		goto a
	}
	c3 = s4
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
	ai = a2
	aj = cu
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ak = Q
	goto f
b2:
	h2 = d + 24
	jL = *(*int64)(unsafe.Add(a, uint32(h2)))
	if jL <= Q {
		goto eK
	}
eL:
	tl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = h2
	np = tl
	goto b3
eK:
	p5 = 9223372032559808512
	p6 = Q & p5
	if p6 == jL&p5 {
		goto eM
	}
	h3 = 1
	nj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nj + h3
	s9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(nj+s9))) = uint8(h3)
	ta = *(*int32)(unsafe.Add(a, uint32(g)))
	tb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = ta + tb
	dW = Q >> 32
	if uint64(dW) <= 127 {
		goto eN
	}
	if uint64(dW) <= 16383 {
		goto eO
	}
	m.StepsLeft = b - 1
	te = Fn3786(m, e4, dW)
	a = m.M
	b = m.StepsLeft
	h4 = te
C:
	tf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nl = tf + h4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nl
	nm = nl
	p7 = p6
eP:
	tg = *(*int32)(unsafe.Add(a, uint32(g)))
	e5 = tg + nm
	dX = Q - p7 + 2
	if uint64(dX) <= 127 {
		goto eQ
	}
	if uint64(dX) <= 16383 {
		goto eR
	}
	m.StepsLeft = b - 1
	tj = Fn3786(m, e5, dX)
	a = m.M
	b = m.StepsLeft
	h5 = tj
D:
	*(*int64)(unsafe.Add(a, uint32(h2))) = Q
	tk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = tk + h5
	goto eL
eM:
	s8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = s8
	p7 = jL
	goto eP
eN:
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(dW)
	h4 = h3
	goto C
eO:
	nk = base.I32_wrap_i64(dW)
	tc = nk & 127
	*(*uint8)(unsafe.Add(a, uint32(e4)+1)) = uint8(tc)
	td = int32(uint32(nk)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(td)
	h4 = 2
	goto C
eQ:
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(dX)
	h5 = 1
	goto D
eR:
	nn = base.I32_wrap_i64(dX)
	th = nn & 127
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(th)
	ti = int32(uint32(nn)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(ti)
	h5 = 2
	goto D
b5:
	tn = base.B2i32(c4 <= 0)
	if c4 <= 0 {
		hV = tn
		eU = h6
		eV = h7
		eW = c4
		gm = cv
		gn = cw
		eX = bi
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
	to = *(*int32)(unsafe.Add(a, uint32(ar)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	e7 = ar + 8
	e8 = ar + 16
	m.StepsLeft = b - 1
	tp = Fn3825(m, to, h8, e7, e8)
	a = m.M
	b = m.StepsLeft
	if tp != 0 {
		goto eT
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ar+13))))
	if ns != 0 {
		bk = ns
		bl = ar
		bm = e6
		bn = h8
		bo = aF
		bO = cv
		bP = cw
		bp = g
		bq = e7
		br = e8
		bs = aq
		bQ = Q
		goto b
	}
	nt = ar + 24
	h9 = e6 + 1
	nu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nv = base.B2i32(nu <= h9)
	if nv == 0 {
		ar = nt
		e6 = h9
		goto eS
	}
	hV = nv
	eU = nt
	eV = h9
	eW = nu
	gm = cv
	gn = cw
	eX = e7
	aP = e8
	jG = Q
	goto o
eT:
	nr = ar + 13
	tq = 1
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tq)
	bk = nr
	bl = ar
	bm = e6
	bn = h8
	bo = aF
	bO = cv
	bP = cw
	bp = g
	bq = e7
	br = e8
	bs = aq
	bQ = Q
	goto b
b6:
	nw = bo
	goto b7
b8:
	tt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e9 = base.B2i32(nx <= 0)
	ia = nx
	as = tt
	goto b9
ca:
	if e9 != 0 {
		nK = e9
		c9 = b6
		cc = b7
		cd = ia
		ce = b8
		goto cw
	}
	ny = f
	nz = 0
	goto cb
cd:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(bt+12))))
	fa = base.B2i32(tw == 0)
	goto ce
cf:
	if fa != 0 {
		ie = fa
		cb = b9
		ff = ib
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	ty = base.B2i32(fb == 0)
	if fb == 0 {
		ie = ty
		cb = b9
		ff = fb
		goto q
	}
	tz = *(*int32)(unsafe.Add(a, _consts[37]))
	fc = base.B2i32(tz == 0)
	ca = fb
	goto cg
ch:
	if fc != 0 {
		nD = fc
		id = b9
		goto cn
	}
	tB = *(*int32)(unsafe.Add(a, _consts[38]))
	fd = tB
	goto ci
cj:
	m.StepsLeft = b - 1
	tD = m.T0[fd].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		j = fd
		k = E
		l = bt
		n = c8
		o = b9
		p = ac
		B = ai
		q = c
		C = aj
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		D = ak
		A = 11
		goto a
	}
	ic = tD
	goto ck
cl:
	tG = 28492408
	tH = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = tH - ic
	tI = 28492444
	tJ = *(*int32)(unsafe.Add(a, _consts[40]))
	nB = tJ - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = nB
	nC = nB
	goto cm
co:
	tL = *(*int32)(unsafe.Add(a, _consts[41]))
	fe = tL
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		j = fe
		k = E
		l = bt
		n = c8
		o = id
		p = ac
		B = ai
		q = c
		C = aj
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		D = ak
		A = 12
		goto a
	}
	goto cr
cs:
	tP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nE = tP
	goto ct
cu:
	nF = bt + 24
	fg = c8 + 1
	nG = base.B2i32(fg < cb)
	if fg < cb {
		nA = nG
		bt = nF
		c8 = fg
		b9 = cb
		ib = ff
		goto cc
	}
	nH = nG
	nI = nF
	nJ = fg
	goto cv
cx:
	fh = nK
	goto cy
cz:
	if fh != 0 {
		nO = fh
		fl = c9
		goto cM
	}
	tT = *(*int32)(unsafe.Add(a, _consts[37]))
	fi = base.B2i32(tT == 0)
	goto cA
cB:
	if fi != 0 {
		nN = fi
		ih = c9
		goto cH
	}
	tV = *(*int32)(unsafe.Add(a, _consts[38]))
	fj = tV
	goto cC
cD:
	m.StepsLeft = b - 1
	tX = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		j = fj
		k = E
		l = c9
		n = cc
		o = cd
		p = ac
		B = ai
		q = c
		C = aj
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		D = ak
		A = 13
		goto a
	}
	ig = tX
	goto cE
cF:
	t0 = 28492408
	t1 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = t1 - ig
	t2 = 28492444
	t3 = *(*int32)(unsafe.Add(a, _consts[40]))
	nL = t3 - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = nL
	nM = nL
	goto cG
cI:
	t5 = *(*int32)(unsafe.Add(a, _consts[41]))
	fk = t5
	goto cJ
cK:
	m.StepsLeft = b - 1
	m.T0[fk].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		j = fk
		k = E
		l = ih
		n = cc
		o = cd
		p = ac
		B = ai
		q = c
		C = aj
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		D = ak
		A = 14
		goto a
	}
	goto cL
cN:
	nP = base.B2i32(0 < as)
	if 0 < as {
		in = nP
		dd = E
		de = fl
		df = cc
		dg = cd
		bG = ac
		dY = ai
		dh = c
		dZ = aj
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
		d0 = ak
		goto s
	}
	dr = nP
	Z = E
	ds = fl
	ci = cc
	aQ = cd
	V = ac
	al = ai
	bH = c
	a4 = aj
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
	a5 = ak
	goto g
cP:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = da
	ij = *(*int32)(unsafe.Add(a, uint32(N)+36))
	db = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	ua = base.B2i32(db == da)
	if db == da {
		in = ua
		dd = bu
		de = db
		df = ij
		dg = ii
		bG = da
		dY = gt
		dh = N
		dZ = gu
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
		d0 = bR
		goto s
	}
	ub = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = base.B2i32(uint32(nU) < uint32(db))
	at = db
	fn = nU
	bF = ub
	cf = da
	goto cQ
cR:
	if fm == 0 {
		goto eU
	}
	if fn != 0 {
		goto eV
	}
	nV = 64
eW:
	gv = base.I64_extend_i32_s(nV)
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = gv << 1
	if uint64(gv) < uint64(base.I64_extend_i32_u(at)) {
		gv = p8
		goto eX
	}
	ue = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uf = *(*int32)(unsafe.Add(a, _consts[33]))
	dc = uf
	cg = ue
	a3 = gv
	cx = p8
	goto cS
eU:
	ud = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n1 = fm
	il = ud
	p9 = gt
	qa = gu
	im = 0
	goto c1
eV:
	nV = fn
	goto eW
cT:
	nW = ug
	goto cU
cV:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(bz == 15) != 0 {
		goto eY
	}
	fo = dc
eZ:
	uk = m.G1
	if fo != 0 {
		goto e0
	}
	nX = 1
e1:
	if nX == 0 {
		iF = fo
		iG = bu
		iH = at
		iI = cg
		iJ = bF
		iK = cf
		jP = a3
		iL = N
		jQ = cx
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
		jR = bR
		goto r
	}
	ik = fo
	goto cW
eY:
	m.StepsLeft = b - 1
	ui = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		j = dc
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		B = a3
		q = N
		C = cx
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		D = bR
		A = 15
		goto a
	}
	fo = ui
	goto eZ
e0:
	nX = uk
	goto e1
cX:
	m.StepsLeft = b - 1
	um = Fn2295(m, cg, a3)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		j = ik
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		B = a3
		q = N
		C = cx
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		D = bR
		A = 16
		goto a
	}
	ch = um
	goto cY
cZ:
	nZ = ik
	n0 = bv
	goto c0
c2:
	if at != 0 {
		goto e2
	}
e3:
	ur = *(*int32)(unsafe.Add(a, uint32(N)+8))
	n2 = at + ur
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n2
	n3 = n2
	goto c3
e2:
	base.MemoryCopy(m, il+im, bF, at)
	goto e3
c4:
	n4 = fp + 1
	n5 = base.B2i32(bG == 0)
	if bG == 0 {
		l5 = n5
		E = dd
		hH = de
		cS = df
		aN = dg
		aO = bG
		T = dY
		hI = dh
		a1 = dZ
		aA = di
		eC = dj
		d = dk
		h = n4
		H = dl
		aB = dm
		i = dn
		aC = do
		F = dp
		aD = dq
		U = d0
		goto aW
	}
	io = n5
	ip = n4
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
	al = gw
	bH = fy
	a4 = gx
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
	a5 = gy
	goto g
c8:
	n6 = 7
	n7 = fJ + 1
	goto c9
da:
	n8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iV = base.B2i32(af != n8)
	dt = n8
	goto db
dc:
	if iV != 0 {
		f5 = Z
		pl = dt
		pm = ci
		f6 = V
		qu = al
		f7 = S
		jr = I
		goto dR
	}
	n9 = 0
	if af == 1 {
		dF = Z
		dG = n9
		co = V
		dH = S
		goto h
	}
	fK = base.B2i32(af < 5)
	aV = n9
	goto dd
de:
	if fK != 0 {
		oh = fK
		iX = dt
		qb = a4
		goto du
	}
	if V != 0 {
		f2 = dt
		f3 = aV
		f4 = V
		gH = al
		goto i
	}
	uA = *(*int32)(unsafe.Add(a, _consts[33]))
	du = uA
	ah = af * 48
	goto df
dg:
	oa = uB
	goto dh
di:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(aR == 17) != 0 {
		goto e4
	}
	fL = du
e5:
	uF = m.G1
	if fL != 0 {
		goto e6
	}
	ob = 1
e7:
	if ob == 0 {
		od = fL
		jS = a4
		goto dr
	}
	iW = fL
	goto dj
e4:
	m.StepsLeft = b - 1
	uD = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		j = du
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		B = al
		q = bH
		C = a4
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		D = a5
		A = 17
		goto a
	}
	fL = uD
	goto e5
e6:
	ob = uF
	goto e7
dk:
	d1 = a4
	goto dl
dm:
	m.StepsLeft = b - 1
	uI = Fn2292(m, d1)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		j = iW
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		B = al
		q = bH
		C = d1
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		D = a5
		A = 18
		goto a
	}
	fM = uI
	goto dn
do:
	oc = uK
	goto dp
ds:
	oe = 7
	if ah != 0 {
		f2 = ah
		f3 = aV
		f4 = oe
		gH = al
		goto i
	}
	uM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = 0
	iY = ah
	iZ = aV
	i0 = oe
	gz = jS
	dv = uM
	goto v
dt:
	of = 0
	og = base.B2i32(ah == of)
	if og == of {
		goto e8
	}
e9:
	uO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = fN
	iY = ah
	iZ = og
	i0 = V
	gz = jT
	dv = uO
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
	oi = S + 32
	goto dw
dx:
	if 0 < dv {
		goto fa
	}
	om = aQ
	on = aS
	oo = aT
	op = aU
fb:
	oq = K + 24
	or = K + 168
	os = K + 32
	ot = om
	qe = gz
	dx = dv
	fO = on
	dy = oo
	dz = op
	d2 = a5
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v6 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	i6 = uW
	ou = ot
	qf = qe
	qg = v6
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i6 <= 0 {
		o5 = ou
		qq = qf
		goto E
	}
	ov = i6
	ow = 1
	dA = 0
	cy = qg
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dA*48 + K
	jV = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	v7 = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	uX = *(*int32)(unsafe.Add(a, uint32(ag+dA<<2)))
	v8 = int64(*(*int32)(unsafe.Add(a, uint32(uX)+16)))
	cz = cy - (v7 + v8)
	if base.B2i32(jV <= cy)&base.B2i32(cz <= jV) == 0 {
		goto ff
	}
	ck = ov
	dB = ow
	jX = cy
fg:
	oz = dA + 1
	if oz < ck {
		ov = ck
		ow = dB
		dA = oz
		cy = jX
		goto fe
	}
	if dB == 0 {
		i6 = ck
		ou = dB
		qf = cz
		qg = jX
		goto fd
	}
	if ck <= 0 {
		o5 = dB
		qq = cz
		goto E
	}
	bK = os
	oA = ck
	oB = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(bK-16)))
	aa = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	u2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if u2 != 0 {
		goto fi
	}
fj:
	jY = *(*int64)(unsafe.Add(a, uint32(bK)))
	if jY <= cA {
		goto fk
	}
fl:
	vg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bL = vg
fm:
	ja = oB + 1
	if ja < bL {
		bK = bK + 48
		oA = bL
		oB = ja
		goto fh
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if bL <= 0 {
		goto fn
	}
	oH = bL & 3
	oI = 0
	if uint32(bL) < 4 {
		goto fo
	}
	cl = oI
	oJ = 0
	cm = or
	d5 = jZ
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int64)(unsafe.Add(a, uint32(cm-144)))
	vh = base.B2i32(gB < d5)
	if gB < d5 {
		goto fq
	}
	d6 = d5
fr:
	cB = *(*int64)(unsafe.Add(a, uint32(cm-96)))
	oK = base.B2i32(cB < d6)
	if cB < d6 {
		goto fs
	}
	d7 = d6
ft:
	gC = *(*int64)(unsafe.Add(a, uint32(cm-48)))
	oL = base.B2i32(gC < d7)
	if gC < d7 {
		goto fu
	}
	d8 = d7
fv:
	d9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	oM = base.B2i32(d9 < d8)
	if d9 < d8 {
		goto fw
	}
	j0 = d8
fx:
	if gB < d5 {
		goto fy
	}
	oN = oJ
fz:
	if cB < d6 {
		goto fA
	}
	oO = oN
fB:
	if gC < d7 {
		goto fC
	}
	oP = oO
fD:
	if d9 < d8 {
		goto fE
	}
	fR = oP
fF:
	oQ = cm + 192
	jb = cl + 4
	if bL&2147483644 != jb {
		cl = jb
		oJ = fR
		cm = oQ
		d5 = j0
		goto fp
	}
	if oH == 0 {
		jg = fR
		o0 = oQ
		qo = d9
		o1 = oM
		o2 = vh
		o3 = oL
		o4 = oK
		qp = cB
		goto fG
	}
	jc = jb
	oR = fR
	ql = j0
	oS = oM
	oT = oL
	oU = oK
	qm = cB
fH:
	jd = jc
	oV = oR
	je = oq + jc*48
	oW = oH
	ea = ql
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int64)(unsafe.Add(a, uint32(je)))
	vi = base.B2i32(eb < ea)
	if eb < ea {
		goto fJ
	}
	qn = ea
fK:
	if eb < ea {
		goto fL
	}
	jf = oV
fM:
	oX = je + 48
	oY = 1
	oZ = oW - oY
	if oZ != 0 {
		jd = jd + oY
		oV = jf
		je = oX
		oW = oZ
		ea = qn
		goto fI
	}
	jg = jf
	o0 = oX
	qo = eb
	o1 = oS
	o2 = vi
	o3 = oT
	o4 = oU
	qp = qm
fG:
	wb = *(*int64)(unsafe.Add(a, uint32(jg*48+K)+24))
	jh = jg
	fS = o0
	gD = wb
	gE = qo
	fT = o1
	fU = o2
	fV = o3
	fW = o4
	gF = qp
F:
	cn = jh*48 + K
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = gD
	vj = *(*int32)(unsafe.Add(a, uint32(cn)))
	o6 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	o7 = cn + 24
	m.StepsLeft = b - 1
	vk = Fn3825(m, vj, o6, cn+8, o7)
	a = m.M
	b = m.StepsLeft
	if vk != 0 {
		goto fN
	}
fO:
	wd = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if wd != 4611686018427387904 {
		ot = fS
		qe = gE
		dx = fT
		fO = fU
		dy = fV
		dz = fW
		d2 = gF
		goto fc
	}
	o8 = fS
	o9 = o6
	qr = gD
	qs = gE
	pa = fT
	pb = fU
	pc = fV
	pd = fW
	qt = gF
fP:
	vl = *(*int32)(unsafe.Add(a, uint32(K)+40))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+4))
	dC = vm
	fX = base.B2i32(S+32 == K)
	ji = o8
	fY = o9
	gG = qr
	jj = os
	j1 = qs
	jk = oq
	jl = or
	jm = pa
	jn = pb
	jo = pc
	jp = pd
	j2 = qt
	goto dy
fa:
	aG = K
	i1 = ag
	oj = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i1)))
	ok = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	cj = aG + 24
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(cj))) = jU
	i2 = aG + 16
	*(*int64)(unsafe.Add(a, uint32(i2))) = jU
	i3 = aG + 8
	*(*int64)(unsafe.Add(a, uint32(i3))) = jU
	i4 = aG + 4
	*(*int32)(unsafe.Add(a, uint32(i4))) = ol
	*(*int32)(unsafe.Add(a, uint32(aG))) = ok
	m.StepsLeft = b - 1
	uR = Fn3825(m, ok, ol, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uR == 0 {
		goto fR
	}
	qc = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(cj))) = qc
	qd = qc
fS:
	*(*int64)(unsafe.Add(a, uint32(i2))) = qd
	uS = *(*int32)(unsafe.Add(a, uint32(aG)))
	uT = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.StepsLeft = b - 1
	uU = Fn3825(m, uS, uT, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uU != 0 {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG+40))) = dw + 4
	i5 = oj + 1
	uV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if i5 < uV {
		aG = aG + 48
		i1 = i1 + 4
		oj = i5
		goto fQ
	}
	om = dw
	on = i5
	oo = i4
	op = i2
	goto fb
fR:
	v5 = *(*int64)(unsafe.Add(a, uint32(cj)))
	qd = v5
	goto fS
fT:
	*(*int64)(unsafe.Add(a, uint32(cj))) = 4611686018427387904
	goto fU
E:
	wc = *(*int64)(unsafe.Add(a, uint32(K)+24))
	jh = 0
	fS = o5
	gD = wc
	gE = qq
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gF = d2
	goto F
ff:
	ox = aW + 8
	oy = aW + 24
	gA = jV
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz <= gA {
		goto fW
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = v9
	uY = *(*int32)(unsafe.Add(a, uint32(aW)))
	uZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	u0 = Fn3825(m, uY, uZ, ox, oy)
	a = m.M
	b = m.StepsLeft
	if u0 != 0 {
		goto fX
	}
fY:
	jW = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if jW != 4611686018427387904 {
		gA = jW
		goto fV
	}
	o8 = ox
	o9 = dA
	qr = jW
	qs = cz
	pa = dx
	pb = fO
	pc = dy
	pd = dz
	qt = d2
	goto fP
fW:
	if cy < gA {
		goto fZ
	}
	qh = cy
f0:
	u1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ck = u1
	dB = 0
	jX = qh
	goto fg
fX:
	*(*int64)(unsafe.Add(a, uint32(oy))) = 4611686018427387904
	goto fY
fZ:
	qh = gA
	goto f0
fi:
	wa = *(*int64)(unsafe.Add(a, uint32(bK)))
	if wa == cA {
		bL = oA
		goto fm
	}
	goto fj
fk:
	qi = 9223372032559808512
	qj = cA & qi
	if qj == jY&qi {
		goto f1
	}
	i7 = 1
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oC + i7
	u4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*uint8)(unsafe.Add(a, uint32(oC+u4))) = uint8(i7)
	u5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	u6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fP = u5 + u6
	d3 = cA >> 32
	if uint64(d3) <= 127 {
		goto f2
	}
	if uint64(d3) <= 16383 {
		goto f3
	}
	m.StepsLeft = b - 1
	u9 = Fn3786(m, fP, d3)
	a = m.M
	b = m.StepsLeft
	i8 = u9
G:
	va = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oE = va + i8
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oE
	oF = oE
	qk = qj
f4:
	vb = *(*int32)(unsafe.Add(a, uint32(aa)))
	fQ = vb + oF
	d4 = cA - qk + 2
	if uint64(d4) <= 127 {
		goto f5
	}
	if uint64(d4) <= 16383 {
		goto f6
	}
	m.StepsLeft = b - 1
	ve = Fn3786(m, fQ, d4)
	a = m.M
	b = m.StepsLeft
	i9 = ve
H:
	*(*int64)(unsafe.Add(a, uint32(bK))) = cA
	vf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = vf + i9
	goto fl
f1:
	u3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oF = u3
	qk = jY
	goto f4
f2:
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(d3)
	i8 = i7
	goto G
f3:
	oD = base.I32_wrap_i64(d3)
	u7 = oD & 127
	*(*uint8)(unsafe.Add(a, uint32(fP)+1)) = uint8(u7)
	u8 = int32(uint32(oD)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(u8)
	i8 = 2
	goto G
f5:
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(d4)
	i9 = 1
	goto H
f6:
	oG = base.I32_wrap_i64(d4)
	vc = oG & 127
	*(*uint8)(unsafe.Add(a, uint32(fQ)+1)) = uint8(vc)
	vd = int32(uint32(oG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(vd)
	i9 = 2
	goto H
fn:
	jh = 0
	fS = ja
	gD = jZ
	gE = cz
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gF = d2
	goto F
fo:
	jc = oI
	oR = 0
	ql = jZ
	oS = dx
	oT = dy
	oU = dz
	qm = d2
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
	oN = cl
	goto fz
fA:
	oO = cl + 1
	goto fB
fC:
	oP = cl + 2
	goto fD
fE:
	fR = cl + 3
	goto fF
fJ:
	qn = eb
	goto fK
fL:
	jf = jd
	goto fM
fN:
	*(*int64)(unsafe.Add(a, uint32(o7))) = 4611686018427387904
	goto fO
dz:
	if fX != 0 {
		ph = fX
		goto dM
	}
	vo = *(*int32)(unsafe.Add(a, _consts[37]))
	fZ = base.B2i32(vo == 0)
	goto dA
dB:
	if fZ != 0 {
		pg = fZ
		goto dH
	}
	vq = *(*int32)(unsafe.Add(a, _consts[38]))
	f0 = vq
	goto dC
dD:
	m.StepsLeft = b - 1
	vs = m.T0[f0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		j = K
		k = Z
		l = dC
		n = f0
		o = ji
		p = fY
		B = gG
		q = jj
		C = j1
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
		D = j2
		A = 19
		goto a
	}
	jq = vs
	goto dE
dF:
	vv = 28492408
	vw = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = vw - jq
	vx = 28492444
	vy = *(*int32)(unsafe.Add(a, _consts[40]))
	pe = vy - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = pe
	pf = pe
	goto dG
dI:
	vA = *(*int32)(unsafe.Add(a, _consts[41]))
	f1 = vA
	goto dJ
dK:
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		j = K
		k = Z
		l = dC
		n = f1
		o = ji
		p = fY
		B = gG
		q = jj
		C = j1
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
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
	pi = dD
	pj = dD
	goto dO
dP:
	vF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	pk = vF
	goto dQ
dS:
	pn = 1
	if pl <= 0 {
		dF = f5
		dG = pn
		co = f6
		dH = f7
		goto h
	}
	po = 0
	js = ag
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(vH)+8)) = 0
	pp = po + 1
	vI = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	if pp < vI {
		po = pp
		js = js + 4
		goto f7
	}
	dF = f5
	dG = pn
	co = f6
	dH = f7
	goto h
dU:
	pv = 0
	jt = *(*int32)(unsafe.Add(a, uint32(pu)+12))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pv
	ju = jt + 20
	f8 = pv
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+16)))
	if vK != 0 {
		dE = f8
		goto j
	}
	we = *(*int64)(unsafe.Add(a, uint32(jv)))
	if we != qv {
		dE = f8
		goto j
	}
	vL = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	if vL <= 0 {
		dE = f8
		goto j
	}
	pw = 1
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pw
	dE = pw
j:
	px = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	if px != 0 {
		ju = px
		f8 = dE
		goto f8
	}
	py = 0
	pz = base.B2i32(dE == py)
	pA = py
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dG & base.B2i32(co == 0)
	goto dX
dY:
	m.G0 = jx + 224
	m.StepsLeft = b
	return jw
}
func Fn8025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, hp, hq, hr, hs, ht, E, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, c, dW, dX, an, bu, az, dY, aj int32
	var ao, H, D, aG, dZ, A, aH, B, z, hL, hM, hN, hO, hP, hQ, hR int32
	var e, hS, cx, hT, hU, cy, hV, hW, hX, bv, cz, hY, d0, hZ, bw, bx int32
	var cA, cB, h0, h1, d1, d2, d3, cC, by, bz, h2, d4, d5, h3, h4, bA int32
	var h5, h6, d6, d7, aA, d8, h7, aX, cD, h8, h9, bB, d9, ia, ea, eb int32
	var ec, ed, ee, ef, aY, aZ, a0, ap, ib, ic, id, eg, eh, ei, ej, ie int32
	var cE, ig, ek, el, em, ih, en, at, ii, ij, bC, ik, il, eo, a1, ep int32
	var im, in, io, eq, er, es, bD, ip, et, eu, iq, ev, ew, ex, aP, au int32
	var cF, ey, ir, is, it, bE, iu, bF, ez, iv, eA, cG, cH, cI, cJ, cK int32
	var cL, aB, cM, iw, ix, eB, iy, bG, iz, eC, eD, bH, iA, cN, iB, eE int32
	var cO, cP, eF, iC, a2, iD, iE, bI, iF, eG, eH, eI, a3, eJ, iG, eK int32
	var iH, eL, iI, cQ, a4, iJ, iK, bJ, iL, cR, iM, iN, iO, iP, iQ, cS int32
	var iR, iS, iT, bK, cT, cU, iU, iV, iW, iX, iY, iZ, i0, i1, eM, eN int32
	var i2, i3, eO, i4, i5, i6, i7, i8, i9, ja, cV, jb, jc, jd, eP, je int32
	var eQ, eR, a5, jf, jg, cW, cX, jh, cY, ji, jj, jk, jl, jm, cZ, jn int32
	var jo, jp, aI, eS, eT, jq, jr, js, jt, ju, jv, jw, c0, jx, jy, eU int32
	var c1, bL, jz, jA, bM, jB, eV, jC, jD, c2, jE, jF, bN, jG, eW, jH int32
	var jI, c3, jJ, eX, eY, eZ, e0, jK, jL, jM, jN, jO, jP, c4, jQ, jR int32
	var jS, jT, jU, c5, c6, jV, e1, jW, c7, a6, jX, jY, bO, jZ, e2, j0 int32
	var j1, ag, j2, j3, e3, e4, e5, f, j4, j5, j6, e6, aQ, bP, av, C int32
	var j7, j8, a7, j9, e7, ka, e8, kb, kc, c8, kd, aJ, ke, e9, kf, bQ int32
	var aK, kg, kh, ki, Z, kj, kk, fa, c9, fb, kl, bR, aw, da, km, kn int32
	var ko, P, kp, db, fc, fd, kq, kr, bS, bT, bU, ks, kt, ku, U, kv int32
	var kw, fe, ff, fg, dc, dd, kx, ky, kz, fh, kA, kB, fi, bV, de, a8 int32
	var bW, a9, ax, ak, I, kC, df, kD, kE, ba, kF, fj, kG, kH, kI, dg int32
	var kJ, bX, kK, fk, kL, bY, bb, kM, kN, kO, aa, kP, kQ, fl, dh, fm int32
	var kR, bZ, ay, di, kS, kT, kU, d, kV, fn, fo, fp, fq, kW, fr, dj int32
	var aR, aS, kX, kY, bc, kZ, fs, k0, k1, k2, dk, k3, bd, k4, k5, be int32
	var k6, ft, k7, k8, k9, dl, la, aq, lb, fu, lc, b0, ac, ld, le, lf int32
	var ab, lg, lh, dm, dn, li, Q, do, b1, lj, lk, ll, J, lm, dp, fv int32
	var fw, ln, lo, b2, dq, dr, lp, lq, lr, V, ls, lt, fx, fy, fz, lu int32
	var ds, b3, bf, lv, fA, lw, lx, ly, dt, lz, aT, lA, lB, b4, lC, fB int32
	var lD, lE, R, lF, fC, lG, du, lH, dv, b5, b6, lI, lJ, lK, W, lL int32
	var lM, fD, fE, fF, dw, dx, lN, lO, lP, fG, lQ, lR, fH, dy, bg, b7 int32
	var bh, b8, bi, aC, aL, ad, lS, lT, bj, fI, lU, fJ, lV, lW, lX, lY int32
	var lZ, dz, l1, l2, l3, b9, dA, fK, l4, l5, l6, l7, l8, l9, ma, fL int32
	var mb, mc, dB, md, fM, fN, me, mf, fO, mg, mh, mi, mj, mk, ml, mm int32
	var dC, mn, mo, mp, fP, mq, bk, mr, fQ, ms, ca, ae, mt, mu, mv, S int32
	var mw, mx, fR, dD, fS, X, bl, cb, my, mz, mA, dE, mB, mC, cc, mD int32
	var mE, mF, F, mG, fT, fU, fV, fW, fX, mH, fY, mI, cd, dF, aU, aD int32
	var aM, mJ, mK, mL, af, mM, fZ, f0, mN, f1, f2, mO, f3, mP, mQ, ce int32
	var bm, aV, aW, mR, mS, mT, N, mU, dG, f4, f5, f6, f7, mV, mW, mX int32
	var cf, cg, ch, mY, mZ, m0, O, m1, f8, m2, f9, ga, m3, gb, gc, m4 int32
	var gd, m5, ci, cj, bn, dH, m6, m7, m8, T, m9, dI, ge, gf, dJ, gg int32
	var dK, gh, gi, na, nb, gj, gk, gl, gm, gn, gp, gq, dL, gr, ck, cl int32
	var cm, cn, co, cp, cq, cr, nc, gs, nd, cs, bo, ne, nf, ng, Y, nh int32
	var ni, dM, gt, nj, ct, bp, nk, nl, nm, K, nn, dN, gu, no, gv, gw int32
	var gx, gy, cu, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, np, nq int32
	var dO, dP, nr, ns, nt, gK, nu, dQ, nv, gL, gM, nw, nx, ny, nz, gN int32
	var nA, nB, nC, nD, nE, dR, nF, gO, nG, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, nH, nI, nJ, nK, nL, nM, G int32
	var nN, nO, nP int32
	var gP, nQ, nR, ar, as, gQ, nS, nT, gR, gS, gT, aN, aO, gU, gV, bq int64
	var br, gW, gX, gY, aE, aF, gZ, g0, g1, g2, ah, ai, g3, g4, g5, g6 int64
	var bs, bt, g7, g8, g9, al, am, ha, hb, hc, nU, nV, nW, hd, he, nX int64
	var nY, hf, hg, dS, dT, hh, hi, hj, cv, cw, hk, dU, dV, hl, hm, hn int64
	var ho, x, y int64
	L = 0
	gP = 0
	hp = m.G1
	if hp == 2 {
		goto s
	}
	c = l0
	dW = L
	dX = L
	an = L
	bu = L
	az = L
	dY = L
	ar = gP
	as = gP
	aj = L
	ao = L
	H = L
	D = L
	aG = L
	dZ = L
	A = L
	aH = L
	B = L
	z = L
t:
	hL = m.G1
	if hL == 2 {
		goto u
	}
	e = L
v:
	hS = m.G1
	if hS == 0 {
		goto w
	}
	bw = dW
	bx = dX
	cA = dY
	cB = dZ
x:
	h0 = m.G1
	if h0 == 0 {
		goto y
	}
	by = bw
	bz = cA
z:
	h2 = m.G1
	d4 = 0
	if base.B2i32(h2 == d4)|base.B2i32(e == d4) != 0 {
		goto A
	}
	bA = bx
B:
	h5 = m.G1
	if h5 == 0 {
		goto C
	}
	d6 = bA
D:
	d7 = by
	aA = d6
	d8 = bz
E:
	h7 = m.G1
	if h7 == 0 {
		goto F
	}
	ec = d7
	ed = aA
	ee = bu
	ef = d8
G:
	aY = ec
	aZ = ed
	a0 = ee
	ap = ef
c:
	ib = m.G1
	if ib == 0 {
		goto H
	}
	cK = aY
	cL = aZ
	aB = a0
	cM = ap
I:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	bG = cM
K:
	iz = m.G1
	if iz == 0 {
		goto L
	}
	a3 = cK
	eJ = cL
M:
	iG = m.G1
	if iG == 0 {
		goto N
	}
	cQ = eJ
	a4 = bG
O:
	iJ = m.G1
	if iJ == 0 {
		goto P
	}
	bJ = cQ
Q:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	eQ = a4
S:
	eR = bJ
	a5 = eQ
T:
	jf = m.G1
	if jf == 0 {
		goto U
	}
	cX = eR
V:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	jU = m.G1
	if jU == 0 {
		goto Y
	}
	c5 = cX
	c6 = a5
h:
	jV = m.G1
	if jV == 0 {
		goto Z
	}
	c7 = c5
	a6 = c6
aa:
	jX = m.G1
	if jX == 0 {
		goto ab
	}
	bO = c7
ac:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	ag = a6
ae:
	j2 = m.G1
	if j2 == 0 {
		goto af
	}
	e5 = bO
	f = ag
ag:
	j4 = m.G1
	if j4 == 0 {
		goto ah
	}
	aQ = a3
	bP = e5
	av = aG
	C = aH
ai:
	j7 = m.G1
	if j7 == 0 {
		goto aj
	}
	a7 = az
ak:
	j9 = m.G1
	if a7 != 0 {
		goto al
	}
	e7 = 1
am:
	if e7 != 0 {
		goto an
	}
	aJ = a7
ao:
	ke = m.G1
	if ke == 0 {
		goto ap
	}
	bQ = bP
	aK = aB
aq:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	Z = aQ
as:
	kj = m.G1
	if kj == 0 {
		goto at
	}
	bR = bQ
	aw = an
	aN = ar
	aO = as
	da = ao
au:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
	P = bR
aw:
	kp = m.G1
	if kp == 0 {
		goto ax
	}
	bS = Z
	bT = aj
	bU = da
ay:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	U = bS
aA:
	kv = m.G1
	if kv == 0 {
		goto aB
	}
	dc = P
	dd = aK
aC:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 9) != 0 {
		goto aD
	}
	fh = av
aE:
	kA = m.G1
	if kA == 0 {
		goto aF
	}
	fi = dc
aG:
	bV = U
	de = fi
	a8 = aw
	bW = dd
	a9 = aJ
	bq = aN
	br = aO
	ax = bT
	ak = bU
	I = fh
aH:
	kC = m.G1
	if kC != 0 {
		goto aI
	}
	df = de & 2
aJ:
	kD = m.G1
	if kD == 0 {
		goto aK
	}
	ba = df
aL:
	kF = m.G1
	if ba != 0 {
		goto aM
	}
	fj = 1
aN:
	if fj != 0 {
		goto aO
	}
	bX = ba
aP:
	kK = m.G1
	if kK == 0 {
		goto aQ
	}
	bY = bV
	bb = bW
aR:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	aa = bY
aT:
	kP = m.G1
	if kP == 0 {
		goto aU
	}
	bZ = bX
	ay = a8
	di = a9
	aE = bq
	aF = br
aV:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	d = bZ
aX:
	kV = m.G1
	if kV == 0 {
		goto aY
	}
	dj = aa
	aR = bb
	aS = di
aZ:
	kX = m.G1
	if kX == 0 {
		goto a0
	}
	bc = dj
a1:
	kZ = m.G1
	if bc != 0 {
		goto a2
	}
	fs = 1
a3:
	if fs != 0 {
		goto a4
	}
	bd = bc
a5:
	k4 = m.G1
	if k4 == 0 {
		goto a6
	}
	be = H
a7:
	k6 = m.G1
	if be != 0 {
		goto a8
	}
	ft = 1
a9:
	if ft != 0 {
		goto ba
	}
	aq = be
bb:
	lb = m.G1
	if lb == 0 {
		goto bc
	}
	b0 = aR
	ac = ax
bd:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 15) != 0 {
		goto be
	}
	ab = b0
bf:
	lg = m.G1
	if lg == 0 {
		goto bg
	}
	Q = bd
	do = ay
	b1 = aS
	ah = aE
	ai = aF
bh:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(e == 16) != 0 {
		goto bi
	}
	J = do
bj:
	lm = m.G1
	if lm == 0 {
		goto bk
	}
	b2 = ab
	dq = b1
	dr = ak
bl:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(e == 17) != 0 {
		goto bm
	}
	V = dq
bn:
	ls = m.G1
	if ls == 0 {
		goto bo
	}
	ds = b2
	b3 = dr
	bf = D
bp:
	lv = m.G1
	if bf != 0 {
		goto bq
	}
	fA = 1
br:
	if fA != 0 {
		goto bs
	}
	aT = bf
bt:
	lA = m.G1
	if lA == 0 {
		goto bu
	}
	b4 = ds
bv:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(e == 19) != 0 {
		goto bw
	}
	R = b4
bx:
	lF = m.G1
	if lF == 0 {
		goto by
	}
	dv = J
	b5 = V
	b6 = b3
bz:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(e == 20) != 0 {
		goto bA
	}
	W = dv
bB:
	lL = m.G1
	if lL == 0 {
		goto bC
	}
	dw = R
	dx = b5
bD:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 21) != 0 {
		goto bE
	}
	fG = I
bF:
	lQ = m.G1
	if lQ == 0 {
		goto bG
	}
	fH = Q
bH:
	dy = fH
	bg = W
	b7 = dw
	bh = dx
	bs = ah
	bt = ai
	b8 = ac
	bi = b6
	aC = aq
	aL = aT
	ad = fG
bI:
	lS = m.G1
	lT = m.G1
	if lT != 0 {
		goto bJ
	}
	bj = base.B2i32(dy&4 == 0)
bK:
	if bj != 0 {
		goto bL
	}
	fI = 1
bM:
	if fI != 0 {
		goto bN
	}
	gq = bj
	dL = bg
	gr = b7
	ck = bh
	dS = bs
	dT = bt
	cl = b8
	cm = bi
	cn = aC
	co = aL
	cp = A
	cq = B
	cr = z
bO:
	nc = m.G1
	if nc == 0 {
		goto bP
	}
	cs = gq
	bo = gr
bQ:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 30) != 0 {
		goto bR
	}
	Y = cs
bS:
	nh = m.G1
	if nh == 0 {
		goto bT
	}
	ct = d
	bp = dL
	cv = dS
	cw = dT
bU:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 31) != 0 {
		goto bV
	}
	K = ct
bW:
	nn = m.G1
	if nn == 0 {
		goto bX
	}
	gw = Y
	gx = bo
	hl = cv
	hm = cw
bY:
	gy = gw
	cu = K
	gz = bp
	gA = gx
	gB = ck
	hn = hl
	ho = hm
	gC = cl
	gD = cm
	gE = cn
	gF = co
	gG = ad
	gH = cp
	gI = cq
	gJ = cr
bZ:
	np = m.G1
	if np == 0 {
		goto b0
	}
	dO = gy
	dP = gA
b1:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(e == 32) != 0 {
		goto b2
	}
	gK = cu
b3:
	nu = m.G1
	if nu == 0 {
		goto b4
	}
b5:
	dR = f
i:
	nF = m.G1
	if nF == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 84
	ht = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(E)))
	hv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(E)+24))
	nQ = *(*int64)(unsafe.Add(a, uint32(E)+28))
	nR = *(*int64)(unsafe.Add(a, uint32(E)+36))
	hA = *(*int32)(unsafe.Add(a, uint32(E)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(E)+52))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hE = *(*int32)(unsafe.Add(a, uint32(E)+60))
	hF = *(*int32)(unsafe.Add(a, uint32(E)+64))
	hG = *(*int32)(unsafe.Add(a, uint32(E)+68))
	hH = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+76))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+80))
	hK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = hu
	dW = hK
	dX = hv
	an = hx
	bu = hw
	az = hy
	dY = hz
	ar = nQ
	as = nR
	aj = hA
	ao = hB
	H = hC
	D = hD
	aG = hE
	dZ = hF
	A = hG
	aH = hH
	B = hI
	z = hJ
	goto t
a:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = w
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(G)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = v
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 84
	m.StepsLeft = b
	return 0
u:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	e = hR
	goto v
w:
	cx = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if hT != 0 {
		bv = cx
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if hU == 2 {
		bv = cx
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+148)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if hV != 45 {
		goto j
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if hW != 101 {
		goto j
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+2)))
	if hX == 0 {
		bv = cx
		goto e
	}
j:
	bv = 4
e:
	cz = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if cz != 0 {
		goto b7
	}
b8:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bw = base.B2i32(uint32(hZ) <= uint32(d0))
	bx = d0
	cA = cz
	cB = bv
	goto x
b7:
	hY = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(hY+12))) = cz
	goto b8
y:
	if bw != 0 {
		cC = bw
		goto k
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	d1 = h1 & 64
	if d1 != 0 {
		cC = d1
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	d3 = base.B2i32(uint32(d2) < 2)
	if uint32(d2) < 2 {
		d7 = d3
		aA = bx
		d8 = cA
		goto E
	}
	cC = d3
k:
	by = cC
	bz = -1
	goto z
A:
	d5 = 0
	m.StepsLeft = b - 1
	h3 = Fn8051(m, c, d5)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		g = by
		h = bx
		i = an
		j = bu
		k = az
		l = bz
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = aG
		s = A
		t = aH
		u = B
		v = z
		w = d5
		goto a
	}
	bA = h3
	goto B
C:
	if bA != 0 {
		aY = by
		aZ = bA
		a0 = bu
		ap = bz
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	d6 = h6
	goto D
F:
	aX = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aX
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	h8 = base.B2i32(cD != 13)
	if cD != 13 {
		aY = aX
		aZ = aA
		a0 = h8
		ap = cD
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bB = base.B2i32(uint32(aX) < uint32(h9))
	if bB == 0 {
		goto b9
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ia = base.B2i32(d9 != 10)
	if d9 != 10 {
		aY = ia
		aZ = aA
		a0 = bB
		ap = 13
		goto c
	}
	ea = c + 40
	eb = aA + 2
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	ec = ea
	ed = eb
	ee = bB
	ef = 10
	goto G
b9:
	aY = aX
	aZ = aA
	a0 = bB
	ap = 13
	goto c
H:
	ic = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if ic != 0 {
		goto ca
	}
	id = m.G0
	eg = *(*int32)(unsafe.Add(a, _consts[43]))
	if eg != 0 {
		cE = eg
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(id-16)+12)) = eh
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(eh+28)))
	if ej == ei {
		cE = ei
		goto l
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	cE = ie
l:
	ig = *(*int32)(unsafe.Add(a, uint32(cE+312)))
	if ig&-3 != 0 {
		goto cb
	}
	ek = 0
cc:
	el = ek
cd:
	em = c + 240
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	en = ih & -2049
	at = el | en
	*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(at)
	ii = base.B2i32(ap == -1)
	if ap == -1 {
		cG = ii
		cH = at
		cI = en
		cJ = ap
		goto m
	}
	if ap != 35 {
		goto ce
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ik = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(ik) <= uint32(bC) {
		aP = at
		au = bC
		goto b
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if il == 33 {
		goto cf
	}
	eo = at
cg:
	aP = eo
	au = bC
b:
	cF = au - 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = cF
	ey = c + 240
	ir = aP & 65471
	*(*uint16)(unsafe.Add(a, uint32(ey))) = uint16(ir)
	is = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(cF) <= uint32(is) {
		bF = au
		goto f
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if it != 10 {
		bF = au
		goto f
	}
	bE = au - 2
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if iu != 13 {
		bF = bE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bE
	bF = bE
f:
	ez = c + 156
	iv = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eA = *(*int32)(unsafe.Add(a, uint32(iv+4)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	cG = eA
	cH = ez
	cI = ey
	cJ = bF
m:
	cK = cG
	cL = cH
	aB = cI
	cM = cJ
	goto I
ca:
	el = 0
	goto cd
cb:
	ek = 2048
	goto cc
ch:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ep = a1 + 1
	im = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(im) <= uint32(ep) {
		aP = at
		au = a1
		goto b
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if in != 187 {
		aP = at
		au = a1
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if io != 191 {
		aP = at
		au = a1
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+156))) = eq
	er = c + 40
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bD = es + 2
	*(*int32)(unsafe.Add(a, uint32(er))) = bD
	ip = *(*int32)(unsafe.Add(a, uint32(c+264)))
	et = 0
	eu = base.B2i32(ip == et)
	if eu == et {
		goto ci
	}
	ew = eu
cj:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bD
	ex = c + 36
	*(*int32)(unsafe.Add(a, uint32(ex))) = bD
	cG = ew
	cH = ex
	cI = es
	cJ = bD
	goto m
ce:
	if ap == 239 {
		goto ch
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aP = at
	au = ij
	goto b
cf:
	eo = at | 512
	goto cg
ci:
	iq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ev = iq + 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = eq
	ew = ev
	goto cj
J:
	m.StepsLeft = b - 1
	ix = Fn7821(m, c)
	a = m.M
	b = m.StepsLeft
	eB = 1
	iy = m.G1
	if iy == eB {
		g = cK
		h = cL
		i = an
		j = aB
		k = az
		l = cM
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = aG
		s = A
		t = aH
		u = B
		v = z
		w = eB
		goto a
	}
	bG = ix
	goto K
L:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(c+264))) = eC
	eD = c + 8
	bH = *(*int32)(unsafe.Add(a, uint32(eD)))
	iA = m.G0
	cN = iA - 16
	m.G0 = cN
	if bH == eC {
		goto g
	}
	iB = *(*int32)(unsafe.Add(a, _consts[45]))
	if iB != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn12764(m, bH)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = cN + 16
	eG = c + 44
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	*(*int32)(unsafe.Add(a, uint32(eD))) = eH
	eI = c + 36
	*(*int64)(unsafe.Add(a, uint32(eI))) = 0
	a3 = eG
	eJ = eI
	goto M
ck:
	eE = *(*int32)(unsafe.Add(a, _consts[43]))
	if eE == 0 {
		goto cl
	}
	a2 = eE
cm:
	if a2 == 0 {
		bI = a2
		goto d
	}
	iD = *(*int32)(unsafe.Add(a, _consts[46]))
	if iD != 0 {
		bI = a2
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	m.StepsLeft = b - 1
	Fn5753(m, iE, bH)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	m.StepsLeft = b - 1
	iF = Fn5635(m, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5753(m, iF, bH)
	a = m.M
	b = m.StepsLeft
	goto g
cl:
	m.StepsLeft = b - 1
	cO = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cO
	cP = 0
	if cO == cP {
		bI = cP
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cO+28)))
	if eF == 0 {
		bI = cP
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eF+12)))
	a2 = iC
	goto cm
N:
	if bG == 0 {
		goto cn
	}
co:
	eL = c + 260
	iI = *(*int32)(unsafe.Add(a, uint32(eL)))
	cQ = eL
	a4 = iI
	goto O
cn:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	iH = base.B2i32(eK&16 == 0)
	if eK&16 == 0 {
		c5 = iH
		c6 = bG
		goto h
	}
	goto co
P:
	if a4 != 0 {
		eR = cQ
		a5 = a4
		goto T
	}
	iK = *(*int32)(unsafe.Add(a, _consts[47]))
	bJ = iK
	goto Q
R:
	cR = 0
	iM = m.G1
	if iM == 2 {
		goto cp
	}
	bK = cR
	cT = cR
	cU = bJ
cq:
	iU = m.G1
	iV = m.G1
	if iV == 2 {
		goto cr
	}
	eM = cR
cs:
	if base.B2i32(iU == 0)|base.B2i32(eM == 0) != 0 {
		goto ct
	}
	eO = bK
cu:
	i4 = m.G1
	if i4 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	je = m.G1
	if je == 1 {
		g = a3
		h = bJ
		i = an
		j = aB
		k = az
		l = a4
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = aG
		s = A
		t = aH
		u = B
		v = z
		w = 2
		goto a
	}
	eQ = eP
	goto S
cp:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 12
	iQ = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(cS)))
	iS = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	bK = iR
	cT = iS
	cU = iT
	goto cq
cw:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = eN
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bK
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = cU
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 12
	eP = 0
	goto n
cr:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	eM = i1
	goto cs
ct:
	eN = 0
	m.StepsLeft = b - 1
	i2 = Fn7679(m, bK, cT, cU, eN)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cw
	}
	eO = i2
	goto cu
cv:
	eP = eO
	goto n
U:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	cW = jg & 16
	if cW != 0 {
		c5 = cW
		c6 = a5
		goto h
	}
	cX = cW
	goto V
W:
	cY = 0
	ji = m.G1
	if ji == 2 {
		goto cx
	}
	aI = a5
	eS = cY
	eT = cY
cy:
	jq = m.G1
	if jq == 2 {
		goto cz
	}
	c0 = cY
cA:
	jx = m.G1
	if jx == 0 {
		goto cB
	}
	c1 = eS
	bL = eT
cC:
	jz = m.G1
	if jz == 0 {
		goto cD
	}
	bM = c1
cE:
	jB = m.G1
	eV = 0
	if base.B2i32(jB == eV)|base.B2i32(c0 == eV) != 0 {
		goto cF
	}
	c2 = bM
cG:
	jE = m.G1
	if jE == 0 {
		goto cH
	}
	bN = aI
cI:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(c0 == 1) != 0 {
		goto cJ
	}
cK:
	jI = m.G1
	if jI == 0 {
		goto cL
	}
	c3 = bN
o:
	jJ = m.G1
	if jJ == 0 {
		goto cM
	}
p:
	jT = m.G1
	if jT == 1 {
		g = a3
		h = cX
		i = an
		j = aB
		k = az
		l = a5
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = aG
		s = A
		t = aH
		u = B
		v = z
		w = 3
		goto a
	}
	goto X
cx:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 12
	jm = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jo = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aI = jn
	eS = jp
	eT = jo
	goto cy
q:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = e0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = eY
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = bL
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 12
	goto p
cz:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	c0 = jw
	goto cA
cB:
	jy = m.G0
	eU = jy - 16
	m.G0 = eU
	c1 = base.B2i32(aI == 2)
	bL = eU
	goto cC
cD:
	if c1 != 0 {
		c3 = aI
		goto o
	}
	jA = *(*int32)(unsafe.Add(a, _consts[48]))
	bM = jA
	goto cE
cF:
	m.StepsLeft = b - 1
	jC = Fn7665(m, aI, bM)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		eY = aI
		eZ = bM
		e0 = 0
		goto q
	}
	c2 = jC
	goto cG
cH:
	if c2 != 0 {
		c3 = aI
		goto o
	}
	jF = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = jF
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5089(m, bN, 25377904, 0)
	a = m.M
	b = m.StepsLeft
	eW = 1
	jH = m.G1
	if jH == eW {
		eY = bN
		eZ = c2
		e0 = eW
		goto q
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	eX = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(eX+76))) = c3
	m.G0 = bL + 16
	goto p
Y:
	m.StepsLeft = b
	return 0
Z:
	e1 = c + 232
	jW = *(*int32)(unsafe.Add(a, uint32(e1)))
	c7 = e1
	a6 = jW
	goto aa
ab:
	if a6 != 0 {
		e5 = c7
		f = a6
		goto ag
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bO = jY
	goto ac
ad:
	e2 = 4
	m.StepsLeft = b - 1
	j0 = Fn7433(m, bO, 95, 24, e2)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		g = a3
		h = bO
		i = an
		j = aB
		k = az
		l = a6
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = aG
		s = A
		t = aH
		u = B
		v = z
		w = e2
		goto a
	}
	ag = j0
	goto ae
af:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(ag+4))) = gQ
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = gQ
	*(*int32)(unsafe.Add(a, uint32(ag+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = 24320
	nS = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = nS
	nT = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(ag+4))) = nT
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j3 & 32767
	e3 = c + 208
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ag+20))) = e4
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4 + 1
	dR = ag
	goto i
ah:
	j5 = *(*int32)(unsafe.Add(a, uint32(c+276)))
	j6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	aQ = base.B2i32(e6&1 == 0)
	bP = e6
	av = j6
	C = j5
	goto ai
aj:
	if aQ != 0 {
		bV = aQ
		de = bP
		a8 = an
		bW = aB
		a9 = az
		bq = ar
		br = as
		ax = aj
		ak = ao
		I = av
		goto aH
	}
	j8 = *(*int32)(unsafe.Add(a, _consts[51]))
	a7 = j8
	goto ak
al:
	e7 = j9
	goto am
an:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(e == 5) != 0 {
		goto cN
	}
	c8 = a7
cO:
	kd = m.G1
	if kd == 0 {
		goto cP
	}
cQ:
	aJ = c8
	goto ao
cN:
	e8 = 5
	m.StepsLeft = b - 1
	kb = Fn10017(m, 25177776, e8)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = aQ
		h = bP
		i = an
		j = aB
		k = a7
		l = f
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = av
		s = A
		t = C
		u = B
		v = z
		w = e8
		goto a
	}
	c8 = kb
	goto cO
cP:
	*(*int32)(unsafe.Add(a, _consts[51])) = c8
	goto cQ
ap:
	e9 = c + 204
	kf = *(*int32)(unsafe.Add(a, uint32(e9)))
	bQ = kf
	aK = e9
	goto aq
ar:
	m.StepsLeft = b - 1
	kh = Fn7433(m, bQ, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		g = aQ
		h = bQ
		i = an
		j = aK
		k = aJ
		l = f
		x = ar
		y = as
		n = aj
		o = ao
		p = H
		q = D
		r = av
		s = A
		t = C
		u = B
		v = z
		w = 6
		goto a
	}
	Z = kh
	goto as
at:
	gR = 0
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = gR
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = gR
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = 12800
	gS = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = gS
	gT = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = gT
	*(*int32)(unsafe.Add(a, uint32(Z+24))) = 4087
	kk = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = kk&32767 | 32768
	fa = Z + 20
	c9 = c + 208
	fb = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	*(*int32)(unsafe.Add(a, uint32(c9))) = fb + 1
	kl = *(*int32)(unsafe.Add(a, uint32(aK)))
	bR = kl
	aw = c9
	aN = gS
	aO = gT
	da = fa
	goto au
av:
	m.StepsLeft = b - 1
	kn = Fn7433(m, bR, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = Z
		h = bR
		i = aw
		j = aK
		k = aJ
		l = f
		x = aN
		y = aO
		n = aj
		o = da
		p = H
		q = D
		r = av
		s = A
		t = C
		u = B
		v = z
		w = 7
		goto a
	}
	P = kn
	goto aw
ax:
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(P+4))) = gU
	*(*int64)(unsafe.Add(a, uint32(P+12))) = gU
	*(*int32)(unsafe.Add(a, uint32(P+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(P))) = 11008
	*(*int64)(unsafe.Add(a, uint32(P+12))) = aN
	*(*int64)(unsafe.Add(a, uint32(P+4))) = aO
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = db + fc
	*(*int32)(unsafe.Add(a, uint32(P+28))) = fc
	fd = P + 24
	*(*int32)(unsafe.Add(a, uint32(fd))) = Z
	*(*int32)(unsafe.Add(a, uint32(P+32))) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = kq&32767 | 32768
	*(*int32)(unsafe.Add(a, uint32(P+20))) = db
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	bS = kr
	bT = db
	bU = fd
	goto ay
az:
	m.StepsLeft = b - 1
	kt = Fn7433(m, bS, 38, 32, 4)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		g = bS
		h = P
		i = aw
		j = aK
		k = aJ
		l = f
		x = aN
		y = aO
		n = bT
		o = bU
		p = H
		q = D
		r = av
		s = A
		t = C
		u = B
		v = z
		w = 8
		goto a
	}
	U = kt
	goto aA
aB:
	gV = 0
	*(*int64)(unsafe.Add(a, uint32(U+4))) = gV
	*(*int64)(unsafe.Add(a, uint32(U+12))) = gV
	*(*int32)(unsafe.Add(a, uint32(U+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(U))) = 9728
	*(*int64)(unsafe.Add(a, uint32(U+12))) = aN
	*(*int64)(unsafe.Add(a, uint32(U+4))) = aO
	*(*int32)(unsafe.Add(a, uint32(U+28))) = P
	*(*int32)(unsafe.Add(a, uint32(U+24))) = aJ
	kw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = kw&32767 | 32768
	fe = U + 20
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg
	dc = fg
	dd = fe
	goto aC
aD:
	m.StepsLeft = b - 1
	ky = Fn7836(m, c, av, U)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		g = U
		h = dc
		i = aw
		j = dd
		k = aJ
		l = f
		x = aN
		y = aO
		n = bT
		o = bU
		p = H
		q = D
		r = av
		s = A
		t = C
		u = B
		v = z
		w = 9
		goto a
	}
	fh = ky
	goto aE
aF:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	fi = kB
	goto aG
aI:
	df = de
	goto aJ
aK:
	if df != 0 {
		kE = *(*int32)(unsafe.Add(a, _consts[54]))
		ba = kE
		goto aL
	}
	gy = bV
	cu = I
	gz = a8
	gA = bW
	gB = a9
	hn = bq
	ho = br
	gC = ax
	gD = ak
	gE = H
	gF = D
	gG = I
	gH = A
	gI = B
	gJ = z
	goto bZ
aM:
	fj = kF
	goto aN
aO:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(e == 10) != 0 {
		goto cR
	}
	dg = ba
cS:
	kJ = m.G1
	if kJ == 0 {
		goto cT
	}
cU:
	bX = dg
	goto aP
cR:
	m.StepsLeft = b - 1
	kH = Fn10017(m, 25343897, 2)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		g = bV
		h = ba
		i = a8
		j = bW
		k = a9
		l = f
		x = bq
		y = br
		n = ax
		o = ak
		p = H
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 10
		goto a
	}
	dg = kH
	goto cS
cT:
	*(*int32)(unsafe.Add(a, _consts[54])) = dg
	goto cU
aQ:
	fk = c + 204
	kL = *(*int32)(unsafe.Add(a, uint32(fk)))
	bY = kL
	bb = fk
	goto aR
aS:
	m.StepsLeft = b - 1
	kN = Fn7433(m, bY, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		g = bY
		h = bX
		i = a8
		j = bb
		k = a9
		l = f
		x = bq
		y = br
		n = ax
		o = ak
		p = H
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 11
		goto a
	}
	aa = kN
	goto aT
aU:
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(aa+4))) = gW
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = gW
	*(*int32)(unsafe.Add(a, uint32(aa+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12800
	gX = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = gX
	gY = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(aa+4))) = gY
	*(*int32)(unsafe.Add(a, uint32(aa+24))) = bX
	kQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = kQ&32767 | 32768
	fl = aa + 20
	dh = c + 208
	fm = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	*(*int32)(unsafe.Add(a, uint32(dh))) = fm + 1
	kR = *(*int32)(unsafe.Add(a, uint32(bb)))
	bZ = kR
	ay = dh
	di = fl
	aE = gX
	aF = gY
	goto aV
aW:
	m.StepsLeft = b - 1
	kT = Fn7433(m, bZ, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = aa
		h = bZ
		i = ay
		j = bb
		k = di
		l = f
		x = aE
		y = aF
		n = ax
		o = ak
		p = H
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 12
		goto a
	}
	d = kT
	goto aX
aY:
	gZ = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = gZ
	*(*int64)(unsafe.Add(a, uint32(d+12))) = gZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aE
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aF
	fn = *(*int32)(unsafe.Add(a, uint32(ay)))
	fo = 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fn + fo
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = fp
	fq = d + 24
	*(*int32)(unsafe.Add(a, uint32(fq))) = aa
	kW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = kW&32767 | 32768
	*(*int32)(unsafe.Add(a, uint32(d+20))) = fn
	*(*int32)(unsafe.Add(a, uint32(d+28))) = fo
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	dj = fr
	aR = base.B2i32(fr&8 == fp)
	aS = fq
	goto aZ
a0:
	if aR != 0 {
		dy = dj
		bg = ay
		b7 = aR
		bh = aS
		bs = aE
		bt = aF
		b8 = ax
		bi = ak
		aC = H
		aL = D
		ad = I
		goto bI
	}
	kY = *(*int32)(unsafe.Add(a, _consts[55]))
	bc = kY
	goto a1
a2:
	fs = kZ
	goto a3
a4:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(e == 13) != 0 {
		goto cV
	}
	dk = bc
cW:
	k3 = m.G1
	if k3 == 0 {
		goto cX
	}
cY:
	bd = dk
	goto a5
cV:
	m.StepsLeft = b - 1
	k1 = Fn10017(m, 25334279, 2)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		g = bc
		h = d
		i = ay
		j = aR
		k = aS
		l = f
		x = aE
		y = aF
		n = ax
		o = ak
		p = H
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 13
		goto a
	}
	dk = k1
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[55])) = dk
	goto cY
a6:
	k5 = *(*int32)(unsafe.Add(a, _consts[56]))
	be = k5
	goto a7
a8:
	ft = k6
	goto a9
ba:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 14) != 0 {
		goto cZ
	}
	dl = be
c0:
	la = m.G1
	if la == 0 {
		goto c1
	}
c2:
	aq = dl
	goto bb
cZ:
	m.StepsLeft = b - 1
	k8 = Fn10017(m, 25319639, 2)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		g = bd
		h = d
		i = ay
		j = aR
		k = aS
		l = f
		x = aE
		y = aF
		n = ax
		o = ak
		p = be
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 14
		goto a
	}
	dl = k8
	goto c0
c1:
	*(*int32)(unsafe.Add(a, _consts[56])) = dl
	goto c2
bc:
	fu = c + 204
	lc = *(*int32)(unsafe.Add(a, uint32(fu)))
	b0 = lc
	ac = fu
	goto bd
be:
	m.StepsLeft = b - 1
	le = Fn7433(m, b0, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = bd
		h = d
		i = ay
		j = b0
		k = aS
		l = f
		x = aE
		y = aF
		n = ac
		o = ak
		p = aq
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 15
		goto a
	}
	ab = le
	goto bf
bg:
	g0 = 0
	*(*int64)(unsafe.Add(a, uint32(ab+4))) = g0
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = g0
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = 12800
	g1 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = g1
	g2 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(ab+4))) = g2
	*(*int32)(unsafe.Add(a, uint32(ab+24))) = bd
	lh = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = lh&32767 | 32768
	dm = c + 208
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = dn
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn + 1
	li = *(*int32)(unsafe.Add(a, uint32(ac)))
	Q = dm
	do = dn
	b1 = li
	ah = g1
	ai = g2
	goto bh
bi:
	m.StepsLeft = b - 1
	lk = Fn7433(m, b1, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		g = Q
		h = d
		i = do
		j = ab
		k = b1
		l = f
		x = ah
		y = ai
		n = ac
		o = ak
		p = aq
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 16
		goto a
	}
	J = lk
	goto bj
bk:
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(J+4))) = g3
	*(*int64)(unsafe.Add(a, uint32(J+12))) = g3
	*(*int32)(unsafe.Add(a, uint32(J+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = 11008
	*(*int64)(unsafe.Add(a, uint32(J+12))) = ah
	*(*int64)(unsafe.Add(a, uint32(J+4))) = ai
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	fv = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp + fv
	*(*int32)(unsafe.Add(a, uint32(J+28))) = fv
	fw = J + 24
	*(*int32)(unsafe.Add(a, uint32(fw))) = ab
	*(*int32)(unsafe.Add(a, uint32(J+32))) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ln&32767 | 32768
	*(*int32)(unsafe.Add(a, uint32(J+20))) = dp
	lo = *(*int32)(unsafe.Add(a, uint32(ac)))
	b2 = lo
	dq = dp
	dr = fw
	goto bl
bm:
	m.StepsLeft = b - 1
	lq = Fn7433(m, b2, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		g = Q
		h = d
		i = J
		j = b2
		k = dq
		l = f
		x = ah
		y = ai
		n = ac
		o = dr
		p = aq
		q = D
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 17
		goto a
	}
	V = lq
	goto bn
bo:
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(V+4))) = g4
	*(*int64)(unsafe.Add(a, uint32(V+12))) = g4
	*(*int32)(unsafe.Add(a, uint32(V+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(V))) = 12800
	*(*int64)(unsafe.Add(a, uint32(V+12))) = ah
	*(*int64)(unsafe.Add(a, uint32(V+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(V+24))) = 4087
	lt = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = lt&32767 | 32768
	fx = V + 20
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	lu = *(*int32)(unsafe.Add(a, _consts[57]))
	ds = fz
	b3 = fx
	bf = lu
	goto bp
bq:
	fA = lv
	goto br
bs:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e == 18) != 0 {
		goto c3
	}
	dt = bf
c4:
	lz = m.G1
	if lz == 0 {
		goto c5
	}
c6:
	aT = dt
	goto bt
c3:
	m.StepsLeft = b - 1
	lx = Fn10017(m, 25183558, 5)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		g = Q
		h = d
		i = J
		j = ds
		k = V
		l = f
		x = ah
		y = ai
		n = ac
		o = b3
		p = aq
		q = bf
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 18
		goto a
	}
	dt = lx
	goto c4
c5:
	*(*int32)(unsafe.Add(a, _consts[57])) = dt
	goto c6
bu:
	lB = *(*int32)(unsafe.Add(a, uint32(ac)))
	b4 = lB
	goto bv
bw:
	fB = 36
	m.StepsLeft = b - 1
	lD = Fn7433(m, b4, fB, fB, 4)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		g = Q
		h = d
		i = J
		j = b4
		k = V
		l = f
		x = ah
		y = ai
		n = ac
		o = b3
		p = aq
		q = aT
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 19
		goto a
	}
	R = lD
	goto bx
by:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(R+4))) = g5
	*(*int64)(unsafe.Add(a, uint32(R+12))) = g5
	*(*int32)(unsafe.Add(a, uint32(R+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(R))) = 9216
	*(*int64)(unsafe.Add(a, uint32(R+12))) = ah
	*(*int64)(unsafe.Add(a, uint32(R+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(R+32))) = J
	*(*int32)(unsafe.Add(a, uint32(R+28))) = aT
	fC = R + 24
	*(*int32)(unsafe.Add(a, uint32(fC))) = V
	lG = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = lG&32767 | 32768
	du = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R+20))) = du
	*(*int32)(unsafe.Add(a, uint32(Q))) = du + 1
	lH = *(*int32)(unsafe.Add(a, uint32(ac)))
	dv = du
	b5 = lH
	b6 = fC
	goto bz
bA:
	m.StepsLeft = b - 1
	lJ = Fn7433(m, b5, 27, 32, 4)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		g = Q
		h = d
		i = dv
		j = R
		k = b5
		l = f
		x = ah
		y = ai
		n = ac
		o = b6
		p = aq
		q = aT
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 20
		goto a
	}
	W = lJ
	goto bB
bC:
	g6 = 0
	*(*int64)(unsafe.Add(a, uint32(W+4))) = g6
	*(*int64)(unsafe.Add(a, uint32(W+12))) = g6
	*(*int32)(unsafe.Add(a, uint32(W+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = 6912
	*(*int64)(unsafe.Add(a, uint32(W+12))) = ah
	*(*int64)(unsafe.Add(a, uint32(W+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(W+28))) = R
	*(*int32)(unsafe.Add(a, uint32(W+24))) = aq
	lM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = lM&32767 | 32768
	fD = W + 20
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fF
	dw = fF
	dx = fD
	goto bD
bE:
	m.StepsLeft = b - 1
	lO = Fn7836(m, c, W, I)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		g = Q
		h = d
		i = W
		j = dw
		k = dx
		l = f
		x = ah
		y = ai
		n = ac
		o = b6
		p = aq
		q = aT
		r = I
		s = A
		t = C
		u = B
		v = z
		w = 21
		goto a
	}
	fG = lO
	goto bF
bG:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	fH = lR
	goto bH
bJ:
	bj = dy
	goto bK
bL:
	fI = lS
	goto bM
bN:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(e == 22) != 0 {
		goto c7
	}
	bk = bj
c8:
	mr = m.G1
	if mr == 0 {
		goto c9
	}
	ca = b7
	ae = b8
da:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(e == 23) != 0 {
		goto db
	}
	S = bg
dc:
	mw = m.G1
	if mw == 0 {
		goto dd
	}
	X = ca
	bl = bh
	al = bs
	am = bt
	cb = bi
de:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(e == 24) != 0 {
		goto df
	}
	dE = bk
dg:
	mB = m.G1
	if mB == 0 {
		goto dh
	}
	cc = dE
di:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(e == 25) != 0 {
		goto dj
	}
	F = cc
dk:
	mG = m.G1
	if mG == 0 {
		goto dl
	}
	cd = bl
	dF = cb
	aU = aL
	aD = A
	aM = B
dm:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 26) != 0 {
		goto dn
	}
	af = cd
do:
	mM = m.G1
	if mM == 0 {
		goto dp
	}
	ce = S
	bm = dF
	aV = aC
	aW = z
dq:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 27) != 0 {
		goto dr
	}
	N = ce
ds:
	mU = m.G1
	if mU == 0 {
		goto dt
	}
	cf = af
	cg = aV
	ch = aU
du:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(e == 28) != 0 {
		goto dv
	}
	O = N
dw:
	m1 = m.G1
	if m1 == 0 {
		goto dx
	}
	ci = F
	cj = X
	bn = cf
	dH = bm
dy:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 29) != 0 {
		goto dz
	}
	T = ci
dA:
	m9 = m.G1
	if m9 == 0 {
		goto dB
	}
	gl = T
	gm = cj
	gn = bn
	hg = al
	gp = ae
dC:
	gq = gl
	dL = O
	gr = gm
	ck = gn
	dS = hg
	dT = am
	cl = gp
	cm = dH
	cn = cg
	co = ch
	cp = aD
	cq = aM
	cr = aW
	goto bO
c7:
	fJ = 0
	lV = m.G1
	if lV == 2 {
		goto dD
	}
	b9 = 25223053
	dA = 5
	fK = fJ
dE:
	l4 = m.G1
	if l4 == 2 {
		goto dF
	}
	fL = fJ
dG:
	mb = m.G1
	if mb == 0 {
		goto dH
	}
	dB = fK
dI:
	md = m.G1
	fM = 0
	if base.B2i32(md == fM)|base.B2i32(fL == fM) != 0 {
		goto dJ
	}
	fO = b9
dK:
	mg = m.G1
	if mg == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mq = m.G1
	if mq == 1 {
		g = bj
		h = d
		i = bg
		j = b7
		k = bh
		l = f
		x = bs
		y = bt
		n = b8
		o = bi
		p = aC
		q = aL
		r = ad
		s = A
		t = C
		u = B
		v = z
		w = 22
		goto a
	}
	bk = fP
	goto c8
dD:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 12
	lZ = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l1 = *(*int32)(unsafe.Add(a, uint32(dz)))
	l2 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	l3 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	b9 = l1
	dA = l2
	fK = l3
	goto dE
dM:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = fN
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = b9
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dB
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	fP = 0
	goto r
dF:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	fL = ma
	goto dG
dH:
	mc = *(*int32)(unsafe.Add(a, _consts[58]))
	dB = mc
	goto dI
dJ:
	fN = 0
	m.StepsLeft = b - 1
	me = Fn9575(m, dB, b9, dA, fN)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		goto dM
	}
	fO = me
	goto dK
dL:
	fP = fO
	goto r
c9:
	fQ = c + 204
	ms = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ca = ms
	ae = fQ
	goto da
db:
	m.StepsLeft = b - 1
	mu = Fn7433(m, ca, 101, 28, 4)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		g = bk
		h = d
		i = bg
		j = ca
		k = bh
		l = f
		x = bs
		y = bt
		n = ae
		o = bi
		p = aC
		q = aL
		r = ad
		s = A
		t = C
		u = B
		v = z
		w = 23
		goto a
	}
	S = mu
	goto dc
dd:
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(S+4))) = g7
	*(*int64)(unsafe.Add(a, uint32(S+12))) = g7
	*(*int32)(unsafe.Add(a, uint32(S+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(S))) = 25856
	g8 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(S+12))) = g8
	g9 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(S+4))) = g9
	mx = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = mx&32767 | 32768
	fR = S + 20
	dD = c + 208
	fS = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	*(*int32)(unsafe.Add(a, uint32(dD))) = fS + 1
	X = dD
	bl = S + 24
	al = g8
	am = g9
	cb = fR
	goto de
df:
	m.StepsLeft = b - 1
	mz = Fn7818(m, c, bk)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		g = bk
		h = d
		i = S
		j = X
		k = bl
		l = f
		x = al
		y = am
		n = ae
		o = cb
		p = aC
		q = aL
		r = ad
		s = A
		t = C
		u = B
		v = z
		w = 24
		goto a
	}
	dE = mz
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(bl))) = dE
	mC = *(*int32)(unsafe.Add(a, uint32(ae)))
	cc = mC
	goto di
dj:
	m.StepsLeft = b - 1
	mE = Fn7433(m, cc, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = cc
		h = d
		i = S
		j = X
		k = bl
		l = f
		x = al
		y = am
		n = ae
		o = cb
		p = aC
		q = aL
		r = ad
		s = A
		t = C
		u = B
		v = z
		w = 25
		goto a
	}
	F = mE
	goto dk
dl:
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(F+4))) = ha
	*(*int64)(unsafe.Add(a, uint32(F+12))) = ha
	*(*int32)(unsafe.Add(a, uint32(F+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(F))) = 11008
	fT = F + 12
	*(*int64)(unsafe.Add(a, uint32(fT))) = al
	*(*int64)(unsafe.Add(a, uint32(F+4))) = am
	fU = *(*int32)(unsafe.Add(a, uint32(X)))
	fV = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU + fV
	fW = F + 28
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV
	*(*int32)(unsafe.Add(a, uint32(F+24))) = S
	fX = F + 32
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = mH&32767 | 32768
	fY = F + 20
	*(*int32)(unsafe.Add(a, uint32(fY))) = fU
	mI = *(*int32)(unsafe.Add(a, uint32(ae)))
	cd = mI
	dF = fY
	aU = fW
	aD = fX
	aM = fT
	goto dm
dn:
	m.StepsLeft = b - 1
	mK = Fn7433(m, cd, 96, 24, 4)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = F
		h = d
		i = S
		j = X
		k = cd
		l = f
		x = al
		y = am
		n = ae
		o = dF
		p = aC
		q = aU
		r = ad
		s = aD
		t = C
		u = aM
		v = z
		w = 26
		goto a
	}
	af = mK
	goto do
dp:
	hb = 0
	*(*int64)(unsafe.Add(a, uint32(af+4))) = hb
	*(*int64)(unsafe.Add(a, uint32(af+12))) = hb
	*(*int32)(unsafe.Add(a, uint32(af+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(af))) = 24576
	fZ = af + 12
	*(*int64)(unsafe.Add(a, uint32(fZ))) = al
	f0 = af + 4
	*(*int64)(unsafe.Add(a, uint32(f0))) = am
	mN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = mN&32767 | 32768
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(af+20))) = f1
	*(*int32)(unsafe.Add(a, uint32(X))) = f1 + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if f2 != 0 {
		goto dN
	}
	f3 = F
dO:
	mP = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = mP + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	ce = mQ
	bm = f3
	aV = f0
	aW = fZ
	goto dq
dN:
	mO = *(*int32)(unsafe.Add(a, uint32(f2+28)))
	f3 = mO
	goto dO
dr:
	m.StepsLeft = b - 1
	mS = Fn7433(m, ce, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		g = F
		h = d
		i = ce
		j = X
		k = af
		l = f
		x = al
		y = am
		n = ae
		o = bm
		p = aV
		q = aU
		r = ad
		s = aD
		t = C
		u = aM
		v = aW
		w = 27
		goto a
	}
	N = mS
	goto ds
dt:
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(N+4))) = hc
	*(*int64)(unsafe.Add(a, uint32(N+12))) = hc
	*(*int32)(unsafe.Add(a, uint32(N+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(N))) = 11008
	nU = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(N+12))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(N+4))) = nV
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG + f4
	f5 = 32
	*(*int32)(unsafe.Add(a, uint32(N+f5))) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	f7 = 28
	*(*int32)(unsafe.Add(a, uint32(N+f7))) = f4
	*(*int32)(unsafe.Add(a, uint32(bm+f5))) = N
	*(*int32)(unsafe.Add(a, uint32(N+24))) = af
	*(*int32)(unsafe.Add(a, uint32(N+20))) = dG
	mV = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = mV&32767 | f6<<15
	mW = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(mW+f7))) = N
	nW = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = nW
	mX = *(*int32)(unsafe.Add(a, uint32(ae)))
	cf = mX
	cg = f6
	ch = dG
	goto du
dv:
	m.StepsLeft = b - 1
	mZ = Fn7433(m, cf, 45, 32, 4)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		g = F
		h = d
		i = N
		j = X
		k = cf
		l = f
		x = al
		y = am
		n = ae
		o = bm
		p = cg
		q = ch
		r = ad
		s = aD
		t = C
		u = aM
		v = aW
		w = 28
		goto a
	}
	O = mZ
	goto dw
dx:
	hd = 0
	*(*int64)(unsafe.Add(a, uint32(O+4))) = hd
	*(*int64)(unsafe.Add(a, uint32(O+12))) = hd
	*(*int32)(unsafe.Add(a, uint32(O+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(O))) = 11520
	*(*int64)(unsafe.Add(a, uint32(O+12))) = al
	f8 = O + 4
	*(*int64)(unsafe.Add(a, uint32(f8))) = am
	*(*int32)(unsafe.Add(a, uint32(O+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(O+24))) = F
	m2 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = m2&32767 | 32768
	f9 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(O+20))) = f9
	*(*int32)(unsafe.Add(a, uint32(X))) = f9 + 1
	ga = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ga != 0 {
		goto dP
	}
	gb = d
dQ:
	gc = d + 28
	m4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = m4 + 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	m5 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ci = m5
	cj = gb
	bn = f8
	dH = gd
	goto dy
dP:
	m3 = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	gb = m3
	goto dQ
dz:
	m.StepsLeft = b - 1
	m7 = Fn7433(m, ci, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		g = ci
		h = d
		i = O
		j = cj
		k = bn
		l = f
		x = al
		y = am
		n = ae
		o = dH
		p = cg
		q = ch
		r = ad
		s = aD
		t = C
		u = aM
		v = aW
		w = 29
		goto a
	}
	T = m7
	goto dA
dB:
	he = 0
	*(*int64)(unsafe.Add(a, uint32(T+4))) = he
	*(*int64)(unsafe.Add(a, uint32(T+12))) = he
	*(*int32)(unsafe.Add(a, uint32(T+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(T))) = 11008
	dI = 12
	nX = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(T+dI))) = nX
	ge = 4
	nY = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(T+ge))) = nY
	gf = c + 208
	dJ = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = dJ + gg
	dK = 32
	*(*int32)(unsafe.Add(a, uint32(T+dK))) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(O+ge)))
	gi = 28
	*(*int32)(unsafe.Add(a, uint32(T+gi))) = gg
	*(*int32)(unsafe.Add(a, uint32(cj+dK))) = T
	*(*int32)(unsafe.Add(a, uint32(T+24))) = O
	*(*int32)(unsafe.Add(a, uint32(T+20))) = dJ
	na = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = na&32767 | gh<<15
	nb = *(*int32)(unsafe.Add(a, uint32(d+dK)))
	*(*int32)(unsafe.Add(a, uint32(nb+gi))) = T
	gj = d + dI
	gk = O + dI
	hf = *(*int64)(unsafe.Add(a, uint32(gk)))
	*(*int64)(unsafe.Add(a, uint32(gj))) = hf
	gl = gj
	gm = gk
	gn = dJ
	hg = hf
	gp = gh
	goto dC
bP:
	gs = c + 204
	nd = *(*int32)(unsafe.Add(a, uint32(gs)))
	cs = nd
	bo = gs
	goto bQ
bR:
	m.StepsLeft = b - 1
	nf = Fn7433(m, cs, 38, 32, 4)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		g = cs
		h = d
		i = dL
		j = bo
		k = ck
		l = f
		x = dS
		y = dT
		n = cl
		o = cm
		p = cn
		q = co
		r = ad
		s = cp
		t = C
		u = cq
		v = cr
		w = 30
		goto a
	}
	Y = nf
	goto bS
bT:
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(Y+4))) = hh
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = hh
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = 9728
	hi = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = hi
	hj = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(Y+4))) = hj
	*(*int32)(unsafe.Add(a, uint32(Y+28))) = d
	*(*int32)(unsafe.Add(a, uint32(Y+24))) = 3137
	ni = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ni&32767 | 32768
	dM = c + 208
	gt = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = gt
	*(*int32)(unsafe.Add(a, uint32(dM))) = gt + 1
	nj = *(*int32)(unsafe.Add(a, uint32(bo)))
	ct = nj
	bp = dM
	cv = hi
	cw = hj
	goto bU
bV:
	m.StepsLeft = b - 1
	nl = Fn7433(m, ct, 9, 68, 4)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		g = Y
		h = ct
		i = bp
		j = bo
		k = ck
		l = f
		x = cv
		y = cw
		n = cl
		o = cm
		p = cn
		q = co
		r = ad
		s = cp
		t = C
		u = cq
		v = cr
		w = 31
		goto a
	}
	K = nl
	goto bW
bX:
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(K+4))) = hk
	*(*int64)(unsafe.Add(a, uint32(K+12))) = hk
	*(*int32)(unsafe.Add(a, uint32(K+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = 2304
	*(*int64)(unsafe.Add(a, uint32(K+12))) = cv
	*(*int64)(unsafe.Add(a, uint32(K+4))) = cw
	dN = *(*int32)(unsafe.Add(a, uint32(bp)))
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dN + gu
	*(*int32)(unsafe.Add(a, uint32(K+32))) = gu
	*(*int32)(unsafe.Add(a, uint32(K+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(K+24))) = Y
	no = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = no&32767 | 32768
	*(*int32)(unsafe.Add(a, uint32(K+20))) = dN
	dU = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(K+36))) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(K+44))) = dV
	*(*int64)(unsafe.Add(a, uint32(K+52))) = dU
	gv = K + 60
	*(*int64)(unsafe.Add(a, uint32(gv))) = dV
	gw = gv
	gx = dN
	hl = dU
	hm = dV
	goto bY
b0:
	nq = *(*int32)(unsafe.Add(a, uint32(c+228)))
	dO = f + 28
	dP = nq
	goto b1
b2:
	m.StepsLeft = b - 1
	ns = Fn7836(m, c, dP, cu)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		g = dO
		h = cu
		i = gz
		j = dP
		k = gB
		l = f
		x = hn
		y = ho
		n = gC
		o = gD
		p = gE
		q = gF
		r = gG
		s = gH
		t = C
		u = gI
		v = gJ
		w = 32
		goto a
	}
	gK = ns
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(dO))) = gK
	dQ = c + 204
	nv = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gL = 20
	gM = nv + gL
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	ny = nw&252 | nx&3
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(ny)
	nz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gN = nz + gL
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	nB = cB | nA&243
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(nB)
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	if nC&32 == 0 {
		dR = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+276))) = 0
	nD = *(*int32)(unsafe.Add(a, uint32(dQ)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nE+12))) = C
	goto b5
b6:
	gO = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(gO+8))) = dR
	nG = *(*int32)(unsafe.Add(a, uint32(c+140)))
	*(*int32)(unsafe.Add(a, uint32(gO+16))) = nG
	m.StepsLeft = b
	return 1
}
func Fn8642(m *base.Module, l0 int32) int32 {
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
	aB = nR
	Z = hR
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
	nU = bq
	ao = nM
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
	v = aG
	u = nQ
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
	h6 = v
	hV = u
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
	h8 = h6
	hY = hV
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
	ia = h8
	h1 = hY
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
	ic = ia
	h4 = h1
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
	E = ic
	D = h4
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
	aB = Cv
	Z = Cs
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
	m.StepsLeft = b - 1
	is = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = is
	ol = *(*int32)(unsafe.Add(a, uint32(is+8)))
	m.StepsLeft = b - 1
	om = Fn10852(m, ol)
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
	m.StepsLeft = b - 1
	it = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = it
	op = *(*int32)(unsafe.Add(a, uint32(it+8)))
	m.StepsLeft = b - 1
	iu = Fn10876(m, op)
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
	os = Fn10025(m, cl)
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
		p = aB
		o = Z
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
	oN = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	eK = oN
	goto fZ
f0:
	m.StepsLeft = b - 1
	oP = Fn4923(m, cn, eG, eH, eI, eJ, eK)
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
	pa = Fn11104(m, ar)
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
		p = aB
		o = Z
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
	pf = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ph = Fn7665(m, N, cp)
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
		p = aB
		o = Z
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
		h6 = aB
		hV = Z
		h7 = ap
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	cr = r + 16
	goto aF
aG:
	iX = 1
	m.StepsLeft = b - 1
	pm = Fn10905(m, N, 135, iX, cr)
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
		p = aB
		o = Z
		q = ap
		k = 3
		goto a
	}
	cs = pm
	goto aH
aI:
	iY = 1
	m.StepsLeft = b - 1
	pp = Fn4241(m, cs, N, iY)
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
		p = aB
		o = Z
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
		v = aB
		u = Z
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
		v = aB
		u = Z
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
		v = aB
		u = Z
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
		p = ez
		o = Z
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
	pR = Fn7708(m, cw, je)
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
		p = bq
		o = Z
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
	qo = Fn7708(m, cx, jn)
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
	m.StepsLeft = b - 1
	jv = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = jv
	qF = *(*int32)(unsafe.Add(a, uint32(jv+8)))
	m.StepsLeft = b - 1
	qG = Fn10852(m, qF)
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
	m.StepsLeft = b - 1
	jw = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = jw
	qJ = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	m.StepsLeft = b - 1
	jx = Fn10876(m, qJ)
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
	qM = Fn10025(m, cz)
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
		p = bq
		o = Z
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
	q7 = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	e8 = q7
	goto gL
gM:
	m.StepsLeft = b - 1
	q9 = Fn4923(m, cB, e4, e5, e6, e7, e8)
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
		p = aG
		o = ao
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
	m.StepsLeft = b - 1
	jP = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = jP
	rJ = *(*int32)(unsafe.Add(a, _consts[60]))
	cH = jP
	cI = rJ
	fc = fb
	goto g4
g5:
	m.StepsLeft = b - 1
	rL = Fn5654(m, cH, cI, 4, 20)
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
	Fn10631(m, aP)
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
	r4 = Fn11104(m, as)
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
		p = aG
		o = ao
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
	r9 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	sb = Fn7665(m, P, cK)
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
		p = aG
		o = ao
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
		h8 = aG
		hY = ao
		h9 = aC
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r)+256)) = 1
	cM = r + 256
	goto bs
bt:
	jZ = 1
	m.StepsLeft = b - 1
	sg = Fn10905(m, P, 135, jZ, cM)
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
		p = aG
		o = ao
		q = aC
		k = 11
		goto a
	}
	cN = sg
	goto bu
bv:
	j0 = 1
	m.StepsLeft = b - 1
	sj = Fn4241(m, cN, P, j0)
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
		p = aG
		o = ao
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
		nU = aG
		ao = cg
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
	ss = *(*int32)(unsafe.Add(a, _consts[61]))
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
	sv = Fn10017(m, 25329740, 8)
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
		p = v
		o = u
		q = w
		k = 13
		goto a
	}
	fi = sv
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[61])) = fi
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
		p = v
		o = u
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
	sQ = Fn10920(m, cR, fk, fl, fm, 10, ka)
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
	s6 = *(*int32)(unsafe.Add(a, _consts[61]))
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
	s9 = Fn10017(m, 25329740, 8)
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
		p = v
		o = u
		q = w
		k = 15
		goto a
	}
	fo = s9
	goto hw
hx:
	*(*int32)(unsafe.Add(a, _consts[61])) = fo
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
		p = v
		o = u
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
	tu = Fn10920(m, cV, fq, fr, fs, 10, kh)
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
	m.StepsLeft = b - 1
	kn = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = kn
	tK = *(*int32)(unsafe.Add(a, uint32(kn+8)))
	m.StepsLeft = b - 1
	tL = Fn10852(m, tK)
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
	m.StepsLeft = b - 1
	ko = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = ko
	tO = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	m.StepsLeft = b - 1
	kp = Fn10876(m, tO)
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
	tR = Fn10025(m, cY)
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
		p = v
		o = u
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
	uc = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	fC = uc
	goto hQ
hR:
	m.StepsLeft = b - 1
	ue = Fn4923(m, c0, fy, fz, fA, fB, fC)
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
	uv = Fn8675(m, A, z, c2)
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
		p = v
		o = u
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
	uB = *(*int32)(unsafe.Add(a, _consts[61]))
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
	uE = Fn10017(m, 25329740, 8)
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
		p = v
		o = u
		q = w
		k = 19
		goto a
	}
	fO = uE
	goto hW
hX:
	*(*int32)(unsafe.Add(a, _consts[61])) = fO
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
		p = v
		o = u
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
	uZ = Fn10920(m, c6, fQ, fR, fS, 10, kG)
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
		E = v
		D = u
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
		E = v
		D = u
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
	E = v
	D = u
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
		E = v
		D = u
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
	m.StepsLeft = b - 1
	kO = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = kO
	vh = *(*int32)(unsafe.Add(a, uint32(kO+8)))
	m.StepsLeft = b - 1
	vi = Fn10852(m, vh)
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
	m.StepsLeft = b - 1
	kP = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = kP
	vl = *(*int32)(unsafe.Add(a, uint32(kP+8)))
	m.StepsLeft = b - 1
	kQ = Fn10876(m, vl)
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
	vo = Fn10025(m, dd)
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
		p = v
		o = u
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
	vJ = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	f2 = vJ
	goto ii
ij:
	m.StepsLeft = b - 1
	vL = Fn4923(m, df, fY, fZ, f0, f1, f2)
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
	v1 = Fn10905(m, U, 43, k3, bL)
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
		p = v
		o = u
		q = w
		k = 22
		goto a
	}
	H = v1
	goto cA
cB:
	m.StepsLeft = b - 1
	v4 = Fn11104(m, H)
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
		p = v
		o = u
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
	wa = *(*int32)(unsafe.Add(a, _consts[59]))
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
	wc = Fn7665(m, J, dh)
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
		p = v
		o = u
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
		ia = v
		h1 = u
		ib = w
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = 1
	dj = r + 208
	goto cK
cL:
	k5 = 1
	m.StepsLeft = b - 1
	wh = Fn10905(m, J, 135, k5, dj)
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
		p = v
		o = u
		q = w
		k = 25
		goto a
	}
	bM = wh
	goto cM
cN:
	k6 = 1
	m.StepsLeft = b - 1
	wk = Fn4241(m, bM, J, k6)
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
		p = v
		o = u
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
	wq = Fn10905(m, ae, 42, la, bO)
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
		p = v
		o = u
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
	m.StepsLeft = b - 1
	lh = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = lh
	wx = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	m.StepsLeft = b - 1
	wy = Fn10852(m, wx)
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
	m.StepsLeft = b - 1
	li = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = li
	wB = *(*int32)(unsafe.Add(a, uint32(li+8)))
	m.StepsLeft = b - 1
	lj = Fn10876(m, wB)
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
	wE = Fn10025(m, dr)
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
		p = v
		o = u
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
	wZ = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	ge = wZ
	goto ix
iy:
	m.StepsLeft = b - 1
	w1 = Fn4923(m, dt, ga, gb, gc, gd, ge)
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
	xl = Fn11104(m, av)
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
		p = v
		o = u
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
	xq = *(*int32)(unsafe.Add(a, _consts[59]))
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
	xs = Fn7665(m, Q, du)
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
		p = v
		o = u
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
		ic = v
		h4 = u
		id = w
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = 1
	dw = r + 160
	goto dp
dq:
	lE = 1
	m.StepsLeft = b - 1
	xx = Fn10905(m, Q, 135, lE, dw)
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
		p = v
		o = u
		q = w
		k = 31
		goto a
	}
	dx = xx
	goto dr
ds:
	lF = 1
	m.StepsLeft = b - 1
	xA = Fn4241(m, dx, Q, lF)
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
		p = v
		o = u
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
	xI = Fn8675(m, dC, dB, 0)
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
		p = v
		o = u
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
		bT = 28518292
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
	lQ = 28519772
iR:
	bT = lQ
	goto f
iP:
	bT = 28518288
	goto f
iO:
	bT = 28518284
	goto f
iQ:
	lQ = 28518220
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
	Fn5089(m, dE, 25356451, r)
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
		p = h6
		o = hV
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
		bU = 28518292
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
	lV = 28519772
i0:
	bU = lV
	goto g
iY:
	bU = 28518288
	goto g
iX:
	bU = 28518284
	goto g
iZ:
	lV = 28518220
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
	Fn5089(m, dH, 25356451, dG)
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
		p = h8
		o = hY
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
		bV = 28518292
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
	l2 = 28519772
i9:
	bV = l2
	goto h
i7:
	bV = 28518288
	goto h
i6:
	bV = 28518284
	goto h
i8:
	l2 = 28518220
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
	Fn5089(m, dK, 25356451, dJ)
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
		p = ia
		o = h1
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
		bW = 28518292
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
	l8 = 28519772
ji:
	bW = l8
	goto i
jg:
	bW = 28518288
	goto i
jf:
	bW = 28518284
	goto i
jh:
	l8 = 28518220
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
	Fn5089(m, dN, 25356451, dM)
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
		p = ic
		o = h4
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
	yg = *(*int32)(unsafe.Add(a, _consts[61]))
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
	yj = Fn10017(m, 25329740, 8)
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
		p = E
		o = D
		q = F
		k = 38
		goto a
	}
	gU = yj
	goto jl
jm:
	*(*int32)(unsafe.Add(a, _consts[61])) = gU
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
		p = E
		o = D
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
	yE = Fn10920(m, dQ, gW, gX, gY, 10, mf)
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
		p = E
		o = D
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
	ze = Fn7645(m, zd)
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
		b1 = 28518292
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
	mq = 28519772
jJ:
	b1 = mq
	goto j
jH:
	b1 = 28518288
	goto j
jG:
	b1 = 28518284
	goto j
jI:
	mq = 28518220
	goto jJ
jC:
	m.StepsLeft = b - 1
	zg = Fn10630(m, dV, g2, 4971)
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
	Fn5089(m, b0, 25202468, dY)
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
		p = E
		o = D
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
	m.StepsLeft = b - 1
	mv = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = mv
	zB = *(*int32)(unsafe.Add(a, uint32(mv+8)))
	m.StepsLeft = b - 1
	zC = Fn10852(m, zB)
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
	zG = Fn10905(m, W, 43, mz, d2)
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
		p = E
		o = D
		q = F
		k = 42
		goto a
	}
	K = zG
	goto ew
ex:
	m.StepsLeft = b - 1
	zJ = Fn11104(m, K)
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
		p = E
		o = D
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
	zP = *(*int32)(unsafe.Add(a, _consts[59]))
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
	zR = Fn7665(m, I, d3)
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
		p = E
		o = D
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
	zV = Fn10905(m, I, 135, mA, d5)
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
		p = E
		o = D
		q = F
		k = 45
		goto a
	}
	b3 = zV
	goto eI
eJ:
	mB = 1
	m.StepsLeft = b - 1
	zY = Fn4241(m, b3, I, mB)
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
		p = E
		o = D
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
	z4 = Fn10905(m, af, 42, mF, d9)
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
		p = E
		o = D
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
	m.StepsLeft = b - 1
	mH = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = mH
	Aa = *(*int32)(unsafe.Add(a, uint32(mH+8)))
	m.StepsLeft = b - 1
	Ab = Fn10852(m, Aa)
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
	m.StepsLeft = b - 1
	mI = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = mI
	Ae = *(*int32)(unsafe.Add(a, uint32(mI+8)))
	m.StepsLeft = b - 1
	mJ = Fn10876(m, Ae)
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
	Ah = Fn10025(m, ec)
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
		p = E
		o = D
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
	AC = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	hh = AC
	goto jU
jV:
	m.StepsLeft = b - 1
	AE = Fn4923(m, ee, hd, he, hf, hg, hh)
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
	AY = Fn11104(m, az)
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
		p = E
		o = D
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
	A3 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	A5 = Fn7665(m, R, eg)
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
		p = E
		o = D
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
	A9 = Fn10905(m, R, 135, m4, ei)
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
		p = E
		o = D
		q = F
		k = 51
		goto a
	}
	ej = A9
	goto fj
fk:
	m5 = 1
	m.StepsLeft = b - 1
	Bc = Fn4241(m, ej, R, m5)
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
		p = E
		o = D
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
	Bk = Fn8675(m, en, eo, 0)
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
		p = E
		o = D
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
		cd = 28518292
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
	ng = 28519772
ke:
	cd = ng
	goto k
kc:
	cd = 28518288
	goto k
kb:
	cd = 28518284
	goto k
kd:
	ng = 28518220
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
	Fn5089(m, er, 25356451, eq)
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
		p = E
		o = D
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
		ce = 28518292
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
	nm = 28519772
kn:
	ce = nm
	goto l
kl:
	ce = 28518288
	goto l
kk:
	ce = 28518284
	goto l
km:
	nm = 28518220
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
	Fn5089(m, eu, 25356451, et)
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
		p = E
		o = D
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
	m.StepsLeft = b - 1
	nw = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = nw
	BD = *(*int32)(unsafe.Add(a, uint32(nw+8)))
	m.StepsLeft = b - 1
	nx = Fn10876(m, BD)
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
	BG = Fn10025(m, ev)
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
		p = E
		o = D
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
	B1 = Fn5300(m)
	a = m.M
	b = m.StepsLeft
	hQ = B1
	goto ky
kz:
	m.StepsLeft = b - 1
	B3 = Fn4923(m, ex, hM, hN, hO, hP, hQ)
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
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, k3, k4, k5, k6, k7, ai, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, f, j, i, Z, E, F, h, J int32
	var hs, ht, cB, hu, dJ, dK, dL, dM, cC, lp, lq, lr, ls, lt, lu, lv int32
	var k, lw, lx, hv, fN, c, ly, lz, fO, hw, cD, hx, hy, hz, hA, hB int32
	var lA, hC, hD, hE, lB, hF, hG, lC, lD, fP, dN, fQ, dO, dP, hH, fR int32
	var dQ, hI, dR, bv, b6, fS, hJ, hK, dS, hL, fT, hM, hN, fU, fV, hO int32
	var hP, hQ, fW, dT, dU, dV, dW, dX, dY, fX, dZ, I, fY, bR, aW, aX int32
	var aj, G, lE, aY, lF, hR, hS, fZ, hT, lG, f0, f1, d0, f2, lH, hU int32
	var lI, bS, b7, d1, lJ, hV, hW, lK, lL, ak, lM, hX, lN, d2, bw, lO int32
	var lP, hY, lQ, d3, lR, hZ, lS, d4, cE, lT, h0, lU, lV, aH, lW, lX int32
	var h1, h2, lY, d5, cF, cG, lZ, l8, l9, f3, ma, d6, mb, h3, mc, cH int32
	var d7, cI, d8, md, me, h4, mf, mg, mh, h5, mi, mj, h6, d9, f4, f5 int32
	var mk, ea, ml, mm, mn, f6, h7, mo, h8, bT, bU, bV, aO, mp, mq, h9 int32
	var eb, ia, cJ, cK, cL, cM, mr, f7, f8, f9, bx, by, bz, bA, bB, ms int32
	var ib, mt, ga, ic, cN, bW, b8, mu, gb, mv, mw, aP, mx, my, ec, mz int32
	var aQ, al, ed, aB, bC, ee, ef, eg, bD, mA, id, ie, mB, cO, aZ, eh int32
	var bX, mC, cP, mD, ei, ig, mE, ej, ek, gc, mF, mG, mH, ih, mI, mJ int32
	var ii, bY, b9, gd, mK, ij, ik, el, mL, em, cQ, en, il, mM, im, in int32
	var ca, eo, ep, mN, io, mO, eq, er, es, mP, mQ, mR, ip, cR, iq, ge int32
	var mS, mT, cS, cT, bh, bZ, gf, cU, et, cV, cW, cX, cY, mU, ir, is int32
	var it, mV, iu, iv, iw, g, d, H, e, aI, ar, aa, ab, am, ac, ad int32
	var mW, gg, eu, cZ, mX, ev, mY, mZ, ew, m0, m1, m2, ix, iy, b0, m3 int32
	var iz, m4, iA, c0, aR, m5, ex, iB, m6, iC, gh, iD, iE, iF, iG, iH int32
	var iI, bi, bj, bk, iJ, bl, iK, c1, ey, iL, ez, m7, eA, a0, c2, m8 int32
	var m9, na, eB, nb, nc, c3, nd, iM, gi, ne, eC, gj, eD, gk, b1, nf int32
	var iN, cb, iO, eE, eF, ng, c4, aw, nh, ni, nj, bE, nk, nl, gl, iP int32
	var nm, eG, eH, eI, nn, no, iQ, np, nq, nr, iR, iS, eJ, ns, eK, iT int32
	var iU, iV, iW, iX, iY, cc, eL, eM, eN, nt, iZ, gm, nu, i0, c5, i1 int32
	var gn, gp, gq, gr, i2, gs, gt, nv, eO, i3, i4, i5, i6, i7, cd, i8 int32
	var c6, c7, c8, c9, ce, da, eP, nw, eQ, aq, nx, ny, nz, eR, nA, gu int32
	var i9, ja, jb, as, aC, aD, aE, jc, cf, db, gv, jd, cg, nB, dc, aJ int32
	var nC, nD, nE, bF, nF, nG, gw, je, nH, eS, dd, eT, nI, nJ, jf, nK int32
	var nL, nM, jg, jh, eU, nN, nO, eV, gx, nP, ji, jj, ch, jk, jl, af int32
	var gy, nQ, nR, nS, eW, an, L, nT, jm, nU, eX, aK, nV, nW, nX, eY int32
	var nY, nZ, jn, n0, eZ, e0, n1, n2, jo, n3, n4, n5, jp, jq, gz, n6 int32
	var e1, n7, n8, e2, b2, n9, oa, ob, e3, oc, od, oe, e4, of, og, oh int32
	var e5, oi, jr, js, e6, bG, bm, oj, ok, e7, ol, om, on, e8, oo, op int32
	var gA, jt, oq, de, df, e9, or, ju, os, ot, ou, fa, ov, jv, ow, gB int32
	var jw, jx, gC, gD, ox, dg, dh, di, dj, dk, oy, jy, jz, ci, jA, fb int32
	var cj, fc, oz, jB, gE, gF, oA, jC, ck, fd, fe, ff, cl, cm, fg, gG int32
	var cn, ao, oB, oC, fh, oD, fi, fj, oE, jD, oF, fk, fl, oG, oH, oI int32
	var jE, jF, jG, ax, oJ, gH, gI, oK, jH, oL, oM, fm, fn, co, cp, ay int32
	var oN, jI, jJ, bn, bo, bp, jK, bH, jL, jM, jN, oO, gJ, jO, fo, a1 int32
	var dl, fp, oP, oQ, oR, fq, oS, gK, gL, oT, fr, fs, gM, oU, jP, gN int32
	var bI, ft, oV, oW, fu, oX, oY, oZ, a2, o0, dm, o1, o2, o3, bq, o4 int32
	var o5, jQ, jR, jS, jT, jU, cq, fv, fw, o6, jV, gO, o7, gP, dn, gQ int32
	var cr, cs, do, dp, dq, o8, fx, dr, o9, pa, pb, fy, pc, jW, jX, jY int32
	var jZ, ct, j0, j1, j2, j3, cu, cv, cw, pd, b3, b4, j4, bJ, gR, fz int32
	var pe, pf, fA, pg, ph, pi, aS, pj, ds, pk, pl, pm, a3, pn, po, j5 int32
	var gS, gT, pp, gU, gV, a4, gW, gX, gY, gZ, a5, g0, a6, a7, pq, a8 int32
	var a9, j6, cx, dt, g1, j7, pr, du, ag, ps, pt, pu, bK, pv, pw, g2 int32
	var j8, px, fB, fC, fD, py, pz, j9, pA, pB, pC, ka, kb, cy, pD, fE int32
	var kc, g3, bL, b5, pE, cz, pF, pG, pH, br, pI, pJ, K, N, O, P int32
	var Q, R, S, ah, T, U, V, W, X, Y, pK, g4, pL, pM, pN, ba int32
	var aL, bb, aT, aU, at, bc, aM, aF, aN, ae, bd, be, az, bf, bg, pO int32
	var pP, pQ, pR, bM, kd, g5, ke, g6, kf, pS, g7, pT, pU, pV, fF, kg int32
	var g8, kh, ki, kj, kk, pW, fG, dv, g9, fH, ha, hb, pX, dw, hc, fI int32
	var kl, km, hd, fJ, kn, dx, bN, cA, he, ko, kp, kq, fK, kr, hf, ks int32
	var kt, ku, hg, hh, kv, kw, kx, ky, hi, dy, dz, dA, dB, dC, dD, dE int32
	var pY, hj, hk, kz, kA, kB, kC, kD, kE, pZ, hl, p0, p1, p2, p3, p4 int32
	var kF, p5, p6, dF, kG, p7, p8, p9, qa, qb, qc, qd, hm, qe, qf, kH int32
	var dG, kI, qg, qh, kJ, qi, qj, qk, ql, hn, qm, kK, qn, qo, kL, kM int32
	var qp, qq, qr, qs, qt, qu, kN, qv, qw, qx, qy, qz, bO, bP, bQ, aA int32
	var qA, qB, qC, qD, kO, dH, kP, kQ, kR, ho, kS, qE, kT, qF, qG, qH int32
	var hp, kU, qI, bs, bt, bu, aG, qJ, qK, qL, qM, dI, kV, kW, kX, hq int32
	var kY, qN, kZ, qO, qP, qQ, hr, k0, qR, k1, au, av, qS, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, qT int32
	var qU, qV, qW, qX, qY, ap, qZ, q0, q1 int32
	var k2, fL, fM int64
	aV = 0
	k3 = m.G1
	if k3 == 2 {
		goto t
	}
	f = l0
	j = l1
	i = l2
	Z = l3
	E = l4
	F = l5
	h = l6
	J = l7
	hs = aV
	ht = aV
	cB = aV
	hu = aV
	dJ = aV
	dK = aV
	dL = aV
	dM = aV
	cC = aV
u:
	lp = m.G1
	if lp == 2 {
		goto v
	}
	k = aV
w:
	lw = m.G1
	if lw == 0 {
		goto x
	}
	fN = hs
	c = hu
y:
	ly = m.G1
	if ly == 0 {
		goto z
	}
	dZ = fN
	I = ht
	fY = cB
	bR = dJ
	aW = dK
	aX = dL
	aj = dM
	G = cC
A:
	lE = m.G1
	if lE == 0 {
		goto B
	}
	f1 = dZ
	d0 = fY
	f2 = bR
C:
	lH = m.G1
	if lH == 0 {
		goto D
	}
	bS = f1
	b7 = d0
	d1 = f2
E:
	lJ = m.G1
	hV = 0
	if base.B2i32(lJ == hV)|base.B2i32(k == hV) != 0 {
		goto F
	}
	ak = d1
G:
	lM = m.G1
	if lM == 0 {
		goto H
	}
	d2 = aW
	bw = aX
I:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	d3 = d2
K:
	lR = m.G1
	if lR == 0 {
		goto L
	}
	d4 = bS
	cE = d3
M:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	aH = d4
O:
	lW = m.G1
	if lW == 0 {
		goto P
	}
	d5 = b7
	cF = cE
	cG = bw
Q:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(k == 3) != 0 {
		goto R
	}
	f3 = d5
S:
	ma = m.G1
	if ma == 0 {
		goto T
	}
	cH = f3
	d7 = cF
	cI = cG
	d8 = aj
U:
	md = m.G1
	if md|d8 == 0 {
		goto V
	}
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(k == 4) != 0 {
		goto W
	}
	h5 = d7
X:
	mi = m.G1
	if mi == 0 {
		goto Y
	}
	h6 = cH
Z:
	d9 = h6
	f4 = h5
	f5 = d8
aa:
	mk = m.G1
	if mk != 0 {
		goto ab
	}
	ea = aH + f4
ac:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
	f6 = d9
ae:
	if f6 == 10 {
		goto af
	}
	h7 = ak
ag:
	mo = m.G1
	if mo != 0 {
		goto ah
	}
	h8 = h7
ai:
	bT = ea
	bU = cI
	bV = f5
	aO = h8
k:
	mp = m.G1
	if mp == 0 {
		goto aj
	}
	eb = aH
	ia = aO
	cJ = ak
	cK = bT
	cL = bU
	cM = bV
ak:
	mr = m.G1
	if mr == 0 {
		goto al
	}
	f9 = eb
	bx = ia
	by = cJ
	bz = cK
	bA = cL
	bB = cM
o:
	ms = m.G1
	if ms == 0 {
		goto am
	}
	cN = j
	bW = i
	b8 = f9
an:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(k == 6) != 0 {
		goto ao
	}
	aP = I
ap:
	mx = m.G1
	if mx == 0 {
		goto aq
	}
	aQ = cN
	al = bW
	ed = b8
	aB = aP
	bC = bx
	ee = by
	ef = bz
	eg = bA
	bD = bB
l:
	mA = m.G1
	if mA == 0 {
		goto ar
	}
	cO = ed
	aZ = ee
	eh = ef
	bX = eg
as:
	mC = m.G1
	if mC == 0 {
		goto at
	}
	cP = eh
au:
	mD = m.G1
	if mD == 0 {
		goto av
	}
	ej = E
	ek = cO
	gc = bC
aw:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(k == 7) != 0 {
		goto ax
	}
	ih = ej
ay:
	mI = m.G1
	if mI == 0 {
		goto az
	}
	ii = ek
aA:
	bY = ih
	b9 = ii
	gd = gc
p:
	mK = m.G1
	if mK == 0 {
		goto aB
	}
	em = bY
	cQ = b9
	en = gd
	il = cP
aC:
	mM = m.G1
	if mM == 0 {
		goto aD
	}
	ca = F
	eo = en
	ep = il
aE:
	mN = m.G1
	if mN == 0 {
		goto aF
	}
	eq = em
	er = cQ
	es = eo
aG:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(k == 8) != 0 {
		goto aH
	}
	ip = eq
aI:
	cR = ip
	iq = er
	ge = es
aJ:
	mS = m.G1
	if mS == 0 {
		goto aK
	}
	cS = aQ
	cT = al
	bh = cR
	bZ = ca
	gf = iq
	cU = aB
	et = ge
	cV = aZ
	cW = ep
	cX = bX
	cY = bD
q:
	mU = m.G1
	if mU == 0 {
		goto aL
	}
	iv = bZ
	iw = gf
aM:
	g = cS
	d = cT
	H = bh
	e = iv
	aI = iw
	ar = cU
	aa = et
	ab = cV
	am = cW
	ac = cX
	ad = cY
d:
	mW = m.G1
	if mW == 0 {
		goto aN
	}
	eu = Z
	cZ = aI
aO:
	mX = m.G1
	if mX == 0 {
		goto aP
	}
	ev = eu
aQ:
	mY = m.G1
	if mY == 0 {
		goto aR
	}
	ew = ev
aS:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(k == 9) != 0 {
		goto aT
	}
	ix = cZ
aU:
	iy = ew
	b0 = ix
aV:
	m3 = m.G1
	if m3 == 0 {
		goto aW
	}
	c0 = iy
	aR = ar
aX:
	m5 = m.G1
	if m5 == 0 {
		goto aY
	}
	iH = c0
	iI = J
	bi = ab
	bj = am
	bk = ac
aZ:
	iJ = iH
	bl = H
	iK = iI
	c1 = b0
	ey = aR
	iL = aa
	ez = ad
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = m.G1
	if m7 == 0 {
		goto a1
	}
	eA = iJ
	a0 = iK
	c2 = iL
a2:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 10) != 0 {
		goto a3
	}
	eB = eA
a4:
	nb = m.G1
	if nb == 0 {
		goto a5
	}
	eC = eB
	gj = bl
	eD = ey
	gk = c2
	b1 = ez
a6:
	nf = m.G1
	if nf|eC == 0 {
		goto a7
	}
	iN = eC
	cb = gj
	iO = c1
	eE = eD
	eF = gk
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = m.G1
	if ng == 0 {
		goto a9
	}
	c4 = iN
	aw = iO
ba:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(k == 11) != 0 {
		goto bb
	}
	bE = eE
bc:
	nk = m.G1
	if nk == 0 {
		goto bd
	}
	eG = c4
	eH = bE
	eI = eF
be:
	nn = m.G1
	if nn|eG == 0 {
		goto bf
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(k == 12) != 0 {
		goto bg
	}
	iR = eI
bh:
	iS = eG
	eJ = iR
bi:
	ns = m.G1
	if ns == 0 {
		goto bj
	}
	iV = iS
	iW = cb
	iX = eH
bk:
	iY = iV
	cc = iW
	eL = aw
	eM = iX
	eN = eJ
bl:
	nt = m.G1
	if nt == 0 {
		goto bm
	}
	gm = iY
bn:
	nu = m.G1
	if nu == 0 {
		K = g
		N = d
		O = gm
		P = cc
		Q = e
		R = a0
		S = eL
		ah = eM
		T = eN
		U = bi
		V = bj
		W = bk
		X = b1
		Y = G
		goto b
	}
	i0 = gm
	c5 = cc
	i1 = a0
	gn = eL
	gp = eM
	gq = eN
	gr = bi
	i2 = bj
	gs = bk
	gt = b1
bo:
	nv = m.G1
	if nv == 0 {
		goto bp
	}
	i4 = i0
	i5 = i1
	i6 = i2
bq:
	i7 = i4
	cd = c5
	i8 = i5
	c6 = gn
	c7 = gp
	c8 = gq
	c9 = gr
	ce = i6
	da = gs
	eP = gt
br:
	nw = m.G1
	if nw == 0 {
		goto bs
	}
	eQ = i7
	aq = i8
bt:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(k == 13) != 0 {
		goto bu
	}
	eR = eQ
bv:
	nA = m.G1
	if nA == 0 {
		goto bw
	}
	jb = eR
	as = c9
	aC = da
	aD = eP
	aE = G
bx:
	jc = jb
	cf = cd
	db = c6
	gv = c7
	jd = c8
	cg = ce
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = m.G1
	if nB == 0 {
		goto bz
	}
	dc = jc
	aJ = jd
bA:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(k == 14) != 0 {
		goto bB
	}
	bF = gv
bC:
	nF = m.G1
	if nF == 0 {
		goto bD
	}
	eS = dc
	dd = db
	eT = bF
bE:
	nI = m.G1
	if nI|eS == 0 {
		goto bF
	}
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(k == 15) != 0 {
		goto bG
	}
	jg = eT
bH:
	jh = eS
	eU = jg
bI:
	nN = m.G1
	if nN == 0 {
		goto bJ
	}
	eV = jh
	gx = cf
bK:
	nP = m.G1
	if eV != 0 {
		goto bL
	}
	ji = 1
bM:
	if ji != 0 {
		goto bN
	}
	jz = eV
	ci = gx
	jA = dd
	fb = eU
	cj = aJ
	fc = cg
bO:
	oz = m.G1
	if oz == 0 {
		goto bP
	}
	gE = jz
	gF = jA
bQ:
	oA = m.G1
	if oA == 0 {
		K = g
		N = d
		O = gE
		P = ci
		Q = e
		R = aq
		S = gF
		ah = fb
		T = cj
		U = as
		V = fc
		W = aC
		X = aD
		Y = aE
		goto b
	}
	jC = gE
	ck = ci
	fd = aq
	fe = gF
	ff = fb
	cl = cj
	cm = as
	fg = fc
	gG = aC
	cn = aD
	ao = aE
bR:
	oB = m.G1
	if oB == 0 {
		goto bS
	}
	fh = jC
bT:
	oD = m.G1
	if oD == 0 {
		goto bU
	}
	fi = fh
	fj = gG
bV:
	oE = m.G1
	if oE == 0 {
		goto bW
	}
	fk = fi
	fl = ff
bX:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(k == 22) != 0 {
		goto bY
	}
	jE = fj
bZ:
	jF = fk
	jG = fl
	ax = jE
b0:
	oJ = m.G1
	if oJ == 0 {
		goto b1
	}
	fm = jF
	fn = fd
	co = fe
	cp = jG
	ay = fg
b2:
	oN = m.G1
	if oN == 0 {
		goto b3
	}
	jJ = fm
	bn = cl
	bo = cm
	bp = cn
b4:
	jK = jJ
	bH = ck
	jL = fn
	jM = co
	jN = cp
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = m.G1
	if oO == 0 {
		goto b6
	}
	fo = jK
	a1 = jL
	dl = jM
	fp = jN
b7:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(k == 23) != 0 {
		goto b8
	}
	fq = fo
b9:
	oS = m.G1
	if oS == 0 {
		goto ca
	}
	fr = fq
	fs = dl
	gM = fp
cb:
	oU = m.G1
	if oU|fr == 0 {
		goto cc
	}
	jP = fr
	gN = bH
	bI = fs
	ft = gM
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = m.G1
	if oV == 0 {
		goto ce
	}
	fu = jP
cf:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(k == 24) != 0 {
		goto cg
	}
	a2 = gN
ch:
	o0 = m.G1
	if o0 != 0 {
		goto ci
	}
	dm = c + 16
cj:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(k == 25) != 0 {
		goto ck
	}
	bq = ft
cl:
	o4 = m.G1
	if o4 == 0 {
		goto cm
	}
	jS = dm
	jT = bI
cn:
	jU = jS
	cq = a2
	fv = jT
	fw = bq
co:
	o6 = m.G1
	if o6 == 0 {
		goto cp
	}
	gO = jU
cq:
	o7 = m.G1
	if o7 == 0 {
		K = g
		N = d
		O = gO
		P = cq
		Q = e
		R = a1
		S = fv
		ah = fw
		T = bn
		U = bo
		V = ay
		W = ax
		X = bp
		Y = ao
		goto b
	}
	gP = gO
	dn = cq
	gQ = a1
	cr = fv
	cs = fw
	do = bn
	dp = bo
	dq = bp
cr:
	o8 = m.G1
	if o8 == 0 {
		goto cs
	}
	fx = gP
	dr = gQ
ct:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(k == 26) != 0 {
		goto cu
	}
	fy = fx
cv:
	pc = m.G1
	if pc == 0 {
		goto cw
	}
	jX = fy
cx:
	jY = jX
	jZ = dn
	ct = dr
	j0 = cr
	j1 = cs
	j2 = do
	j3 = dp
	cu = ay
	cv = ax
	cw = dq
cy:
	pd = m.G1
	if pd == 0 {
		goto cz
	}
	b3 = j2
	b4 = j3
cA:
	j4 = jY
	bJ = jZ
	gR = j0
	fz = j1
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = m.G1
	if pe == 0 {
		goto cC
	}
	fA = j4
cD:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(k == 27) != 0 {
		goto cE
	}
	aS = gR
cF:
	pj = m.G1
	if pj != 0 {
		goto cG
	}
	ds = c + 16
cH:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(k == 28) != 0 {
		goto cI
	}
	a3 = fz
cJ:
	pn = m.G1
	if pn == 0 {
		goto cK
	}
	gS = ds
	gT = bJ
cL:
	pp = m.G1
	if pp == 0 {
		K = g
		N = d
		O = gS
		P = gT
		Q = e
		R = ct
		S = aS
		ah = a3
		T = b3
		U = b4
		V = cu
		W = cv
		X = cw
		Y = ao
		goto b
	}
	gU = gS
	gV = gT
	a4 = ct
	gW = aS
	gX = a3
	gY = b3
	gZ = b4
	a5 = cu
	g0 = cv
	a6 = cw
	a7 = ao
r:
	pq = m.G1
	if pq == 0 {
		goto cM
	}
	a8 = gZ
	a9 = g0
cN:
	j6 = gU
	cx = gV
	dt = gW
	g1 = gX
	j7 = gY
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = m.G1
	if pr == 0 {
		goto cP
	}
	du = j6
	ag = j7
cQ:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(k == 29) != 0 {
		goto cR
	}
	bK = g1
cS:
	pv = m.G1
	if pv == 0 {
		goto cT
	}
	fB = du
	fC = dt
	fD = bK
cU:
	py = m.G1
	if py|fB == 0 {
		goto cV
	}
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(k == 30) != 0 {
		goto cW
	}
	ka = fD
cX:
	kb = fB
	cy = ka
cY:
	pD = m.G1
	if pD == 0 {
		goto cZ
	}
	g3 = kb
	bL = cx
	b5 = fC
c0:
	pE = m.G1
	if pE == 0 {
		goto c1
	}
	cz = g3
c2:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(k == 31) != 0 {
		goto c3
	}
	br = cy
c4:
	pI = m.G1
	if pI == 0 {
		goto c5
	}
c6:
	K = g
	N = d
	O = cz
	P = bL
	Q = e
	R = a4
	S = b5
	ah = br
	T = ag
	U = a8
	V = a5
	W = a9
	X = a6
	Y = a7
b:
	pK = m.G1
	if pK == 0 {
		goto c7
	}
	ba = K
	aL = N
	bb = O
	aT = P
	aU = Q
	at = h
	bc = R
	aM = S
	aF = ah
	aN = T
	ae = c
	bd = U
	be = V
	az = W
	bf = X
	bg = Y
e:
	pO = m.G1
	if pO == 0 {
		goto c8
	}
	hj = f
	hk = ba
	kz = aL
	kA = aT
	kB = aM
	kC = aN
	kD = bd
	kE = az
c9:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(k == 32) != 0 {
		goto da
	}
db:
	qz = m.G1
	if qz == 0 {
		goto dc
	}
	bO = hk
	bP = aU
	bQ = aF
	aA = ae
g:
	qA = m.G1
	if qA == 0 {
		goto dd
	}
	bs = bO
	bt = bP
	bu = bQ
	aG = aA
f:
	qJ = m.G1
	if qJ == 0 {
		goto de
	}
	k1 = bu
df:
	au = k1
	av = aG
c:
	qS = m.G1
	if qS == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 68
	k7 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	la = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	le = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	lg = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	lh = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	li = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	lj = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	lk = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	ll = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	lm = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	ln = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	lo = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f = k8
	j = lo
	i = k9
	Z = la
	E = lb
	F = lc
	h = ld
	J = le
	hs = lf
	ht = lh
	cB = lg
	hu = li
	dJ = lj
	dK = lk
	dL = ll
	dM = lm
	cC = ln
	goto u
a:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = D
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(ap)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(ap)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = C
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 68
	m.StepsLeft = b
	return 0
v:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	k = lv
	goto w
x:
	lx = m.G0
	hv = lx - 96
	m.G0 = hv
	fN = base.B2i32(h == 0)
	c = hv
	goto y
z:
	if fN != 0 {
		dT = cB
		dU = dJ
		dV = dK
		dW = dL
		dX = dM
		dY = cC
		goto m
	}
	lz = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fO = lz + 1
	hw = 4
	if fO <= hw {
		goto dh
	}
	cD = fO
di:
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	if hx == 0 {
		goto dj
	}
	if cD <= hx {
		goto dk
	}
	hB = h + 8
	lA = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = cD << 2
	m.StepsLeft = b - 1
	hD = Fn12767(m, lA, hC)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD
	hE = h + 12
	lB = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.StepsLeft = b - 1
	hF = Fn12767(m, lB, hC)
	a = m.M
	b = m.StepsLeft
	if hF == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
dl:
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
dk:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = fO
	fP = 0
dm:
	if fP != 0 {
		au = fP
		av = c
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if dN <= 0 {
		dT = cB
		dU = dJ
		dV = dK
		dW = dL
		dX = dM
		dY = cC
		goto m
	}
	fQ = dN & 3
	dO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	hH = 0
	if 4 <= uint32(dN) {
		goto dn
	}
	hL = cB
	fT = hH
	hM = cC
do:
	hN = fT << 2
	fU = hN + dO
	fV = dP + hN
	hO = fQ
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = hP
	*(*int32)(unsafe.Add(a, uint32(fU))) = hP
	hQ = 4
	fW = hO - 1
	if fW != 0 {
		fU = fU + hQ
		fV = fV + hQ
		hO = fW
		goto dp
	}
	dT = hL
	dU = fW
	dV = dO
	dW = fT
	dX = dP
	dY = hM
m:
	fX = -1
	if uint32(i) < uint32(E) {
		au = fX
		av = c
		goto c
	}
	if uint32(E) < uint32(j) {
		au = fX
		av = c
		goto c
	}
	dZ = base.B2i32(uint32(i) <= uint32(j))
	I = fX
	fY = dT
	bR = dU
	aW = dV
	aX = dW
	aj = dX
	G = dY
	goto A
dh:
	cD = hw
	goto di
h:
	hG = h + 8
	lC = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.StepsLeft = b - 1
	Fn12764(m, lC)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	m.StepsLeft = b - 1
	Fn12764(m, lD)
	a = m.M
	b = m.StepsLeft
	k2 = 0
	*(*int64)(unsafe.Add(a, uint32(hG))) = k2
	*(*int64)(unsafe.Add(a, uint32(h))) = k2
	fP = -5
	goto dm
dj:
	hy = cD << 2
	m.StepsLeft = b - 1
	hz = Fn12761(m, hy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h+8))) = hz
	m.StepsLeft = b - 1
	hA = Fn12761(m, hy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h+12))) = hA
	if hz == 0 {
		goto h
	}
	if hA != 0 {
		goto dl
	}
	goto h
dn:
	fR = dN & 2147483644
	dQ = 0
	hI = hH
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ + dP
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = bv
	b6 = dQ + dO
	*(*int32)(unsafe.Add(a, uint32(b6))) = bv
	fS = 4
	*(*int32)(unsafe.Add(a, uint32(dR+fS))) = bv
	*(*int32)(unsafe.Add(a, uint32(b6+fS))) = bv
	hJ = 8
	*(*int32)(unsafe.Add(a, uint32(dR+hJ))) = bv
	*(*int32)(unsafe.Add(a, uint32(b6+hJ))) = bv
	hK = 12
	*(*int32)(unsafe.Add(a, uint32(dR+hK))) = bv
	*(*int32)(unsafe.Add(a, uint32(b6+hK))) = bv
	dS = hI + fS
	if fR != dS {
		dQ = dQ + 16
		hI = dS
		goto dq
	}
	if fQ == 0 {
		dT = b6
		dU = fQ
		dV = dO
		dW = dS
		dX = dP
		dY = fR
		goto m
	}
	hL = b6
	fT = dS
	hM = fR
	goto do
B:
	if dZ != 0 {
		f9 = dZ
		bx = fY
		by = bR
		bz = aW
		bA = aX
		bB = aj
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+84)))
	lF = base.B2i32(aY == 0)
	if aY == 0 {
		f9 = aY
		bx = lF
		by = bR
		bz = aW
		bA = aX
		bB = aj
		goto o
	}
	hR = aY & 4
	if hR != 0 {
		cS = j
		cT = i
		bh = E
		bZ = F
		gf = aY
		cU = I
		et = hR
		cV = bR
		cW = aW
		cX = aX
		cY = aj
		goto q
	}
	hS = 0
	fZ = base.B2i32(aY&1 == hS)
	if fZ == hS {
		goto dr
	}
	f0 = aY & 8
	if f0 != 0 {
		aQ = j
		al = i
		ed = aY
		aB = I
		bC = i
		ee = f0
		ef = aW
		eg = aX
		bD = aj
		goto l
	}
	f1 = aY
	d0 = base.B2i32(aY&16 == 0)
	f2 = f0
	goto C
dr:
	hT = base.B2i32(uint32(F) <= uint32(E))
	if hT == 0 {
		goto ds
	}
	lG = base.B2i32(base.B2i32(uint32(j) < uint32(F)) == 0)
	if base.B2i32(uint32(j) < uint32(F)) == 0 {
		g = j
		d = i
		H = j
		e = j
		aI = lG
		ar = I
		aa = fZ
		ab = bR
		am = aW
		ac = aX
		ad = aj
		goto d
	}
	au = I
	av = c
	goto c
ds:
	if j != E {
		au = I
		av = c
		goto c
	}
	g = j
	d = i
	H = E
	e = j + 1
	aI = hT
	ar = I
	aa = fZ
	ab = bR
	am = aW
	ac = aX
	ad = aj
	goto d
D:
	if d0 != 0 {
		eb = f1
		ia = d0
		cJ = f2
		cK = aW
		cL = aX
		cM = aj
		goto ak
	}
	hU = f + 60
	lI = *(*int32)(unsafe.Add(a, uint32(hU)))
	bS = hU
	b7 = i
	d1 = lI
	goto E
F:
	hW = 1
	m.StepsLeft = b - 1
	lK = Fn8983(m, d1, j, i, i, hW)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == hW {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = bS
		v = I
		w = b7
		x = c
		y = d1
		z = aW
		A = aX
		B = aj
		C = G
		D = 0
		goto a
	}
	ak = lK
	goto G
H:
	hX = *(*int32)(unsafe.Add(a, uint32(bS)))
	lN = *(*int32)(unsafe.Add(a, uint32(hX+16)))
	d2 = lN
	bw = hX
	goto I
J:
	m.StepsLeft = b - 1
	lP = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, ak, i, bw)
	a = m.M
	b = m.StepsLeft
	hY = 1
	lQ = m.G1
	if lQ == hY {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = bS
		v = I
		w = b7
		x = c
		y = ak
		z = d2
		A = bw
		B = aj
		C = G
		D = hY
		goto a
	}
	d3 = lP
	goto K
L:
	hZ = base.B2i32(d3 == 0)
	if d3 == 0 {
		aQ = j
		al = i
		ed = bS
		aB = I
		bC = b7
		ee = ak
		ef = hZ
		eg = bw
		bD = aj
		goto l
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bS)))
	d4 = lS
	cE = hZ
	goto M
N:
	h0 = 1
	m.StepsLeft = b - 1
	lU = Fn8983(m, d4, j, ak, i, h0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == h0 {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = d4
		v = I
		w = b7
		x = c
		y = ak
		z = cE
		A = bw
		B = aj
		C = G
		D = 2
		goto a
	}
	aH = lU
	goto O
P:
	if aH == 0 {
		bT = cE
		bU = bw
		bV = aj
		aO = ak
		goto k
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(f+54))))
	if lX&1 == 0 {
		bT = cE
		bU = bw
		bV = aj
		aO = ak
		goto k
	}
	h1 = f + 60
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	lY = *(*int32)(unsafe.Add(a, uint32(h2+20)))
	d5 = h2
	cF = lY
	cG = h1
	goto Q
R:
	m.StepsLeft = b - 1
	l8 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, aH, i, d5)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = aH
		v = I
		w = d5
		x = c
		y = ak
		z = cF
		A = cG
		B = aj
		C = G
		D = 3
		goto a
	}
	f3 = l8
	goto S
T:
	if f3 != 13 {
		bT = cF
		bU = cG
		bV = aj
		aO = ak
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	mb = *(*int32)(unsafe.Add(a, uint32(d6+20)))
	h3 = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	mc = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	cH = d6
	d7 = h3
	cI = mb
	d8 = base.B2i32(h3 != mc)
	goto U
V:
	me = base.B2i32(uint32(aH) < uint32(i))
	if uint32(aH) < uint32(i) {
		goto dt
	}
	h4 = 0
du:
	d9 = cH
	f4 = h4
	f5 = me
	goto aa
dt:
	h4 = d7
	goto du
W:
	m.StepsLeft = b - 1
	mg = Fn8978(m, aH, i, cH)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = aH
		v = I
		w = cH
		x = c
		y = ak
		z = d7
		A = cI
		B = d8
		C = G
		D = 4
		goto a
	}
	h5 = mg
	goto X
Y:
	mj = *(*int32)(unsafe.Add(a, uint32(f+60)))
	h6 = mj
	goto Z
ab:
	ea = f4
	goto ac
ad:
	m.StepsLeft = b - 1
	mm = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, ea, i, d9)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		l = f
		n = j
		o = i
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = aH
		v = I
		w = d9
		x = c
		y = ak
		z = ea
		A = cI
		B = f5
		C = G
		D = 5
		goto a
	}
	f6 = mm
	goto ae
af:
	h7 = aH
	goto ag
ah:
	h8 = f6
	goto ai
aj:
	mq = base.B2i32(uint32(aO) <= uint32(j))
	if uint32(aO) <= uint32(j) {
		g = j
		d = i
		H = E
		e = F
		aI = mq
		ar = I
		aa = aO
		ab = ak
		am = bT
		ac = bU
		ad = bV
		goto d
	}
	h9 = base.B2i32(uint32(E) <= uint32(aO))
	if uint32(E) <= uint32(aO) {
		aQ = j
		al = i
		ed = h9
		aB = I
		bC = aO
		ee = ak
		ef = bT
		eg = bU
		bD = bV
		goto l
	}
	g = j
	d = i
	H = E
	e = F
	aI = h9
	ar = I
	aa = aO
	ab = ak
	am = bT
	ac = bU
	ad = bV
	goto d
al:
	f7 = base.B2i32(uint32(F) <= uint32(E))
	if uint32(F) <= uint32(E) {
		g = j
		d = i
		H = E
		e = F
		aI = eb
		ar = I
		aa = f7
		ab = cJ
		am = cK
		ac = cL
		ad = cM
		goto d
	}
	f8 = eb & 32768
	if f8 != 0 {
		cS = j
		cT = i
		bh = E
		bZ = F
		gf = f8
		cU = I
		et = f7
		cV = cJ
		cW = cK
		cX = cL
		cY = cM
		goto q
	}
	g = j
	d = i
	H = E
	e = F
	aI = f8
	ar = I
	aa = f7
	ab = cJ
	am = cK
	ac = cL
	ad = cM
	goto d
am:
	ib = base.B2i32(j != i)
	if j != i {
		g = j
		d = i
		H = E
		e = F
		aI = ib
		ar = I
		aa = bx
		ab = by
		am = bz
		ac = bA
		ad = bB
		goto d
	}
	mt = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if mt != 0 {
		au = I
		av = c
		goto c
	}
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fL
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	ga = 27871592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ic
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fL
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = fL
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = fL
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ic
	cN = ga
	bW = c + 16
	b8 = ib
	goto an
ao:
	gb = 27871592
	m.StepsLeft = b - 1
	mv = Fn9027(m, f, gb, gb, gb, 0, bW)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		l = f
		n = cN
		o = bW
		p = Z
		q = E
		r = F
		s = h
		t = J
		u = b8
		v = I
		w = bx
		x = c
		y = by
		z = bz
		A = bA
		B = bB
		C = G
		D = 6
		goto a
	}
	aP = mv
	goto ap
aq:
	if aP == -23 {
		bO = cN
		bP = F
		bQ = aP
		aA = c
		goto g
	}
	if aP == -1 {
		K = cN
		N = bW
		O = Z
		P = E
		Q = F
		R = J
		S = b8
		ah = aP
		T = bx
		U = by
		V = bz
		W = bA
		X = bB
		Y = G
		goto b
	}
	my = base.B2i32(aP < 0)
	if aP < 0 {
		ba = my
		aL = bW
		bb = Z
		aT = E
		aU = F
		at = h
		bc = J
		aM = b8
		aF = aP
		aN = bx
		ae = c
		bd = by
		be = bz
		az = bA
		bf = bB
		bg = G
		goto e
	}
	ec = 27871592
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if mz&16 != 0 {
		K = ec
		N = bW
		O = Z
		P = E
		Q = ec
		R = J
		S = b8
		ah = aP
		T = bx
		U = by
		V = bz
		W = bA
		X = bB
		Y = G
		goto b
	}
	bs = ec
	bt = ec
	bu = aP
	aG = c
	goto f
ar:
	id = *(*int32)(unsafe.Add(a, uint32(f+88)))
	ie = al - aQ
	if uint32(ie) < uint32(id) {
		au = aB
		av = c
		goto c
	}
	mB = *(*int32)(unsafe.Add(a, uint32(f+92)))
	cO = id
	aZ = mB
	eh = base.B2i32(uint32(F) <= uint32(E))
	bX = ie
	goto as
at:
	if eh != 0 {
		em = E
		cQ = cO
		en = bC
		il = eh
		goto aC
	}
	cP = base.B2i32(uint32(bC-E) <= uint32(aZ))
	goto au
av:
	if cP != 0 {
		bY = E
		b9 = cO
		gd = bC
		goto p
	}
	ei = bC - aZ
	ig = base.B2i32(uint32(al) <= uint32(ei))
	if uint32(al) <= uint32(ei) {
		bY = ei
		b9 = cO
		gd = ig
		goto p
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f+60)))
	ej = ei
	ek = mE
	gc = ig
	goto aw
ax:
	m.StepsLeft = b - 1
	mG = Fn8980(m, ek, aQ, ej, al)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		l = f
		n = aQ
		o = al
		p = Z
		q = ej
		r = F
		s = h
		t = J
		u = ek
		v = aB
		w = gc
		x = c
		y = aZ
		z = cP
		A = bX
		B = bD
		C = G
		D = 7
		goto a
	}
	ih = mG
	goto ay
az:
	mJ = *(*int32)(unsafe.Add(a, uint32(f+88)))
	ii = mJ
	goto aA
aB:
	ij = base.B2i32(uint32(b9) <= uint32(al-F+1))
	if ij == 0 {
		goto dv
	}
	el = F
dw:
	mL = base.B2i32(uint32(bY) <= uint32(el))
	if uint32(bY) <= uint32(el) {
		g = aQ
		d = al
		H = bY
		e = el
		aI = mL
		ar = aB
		aa = ij
		ab = aZ
		am = cP
		ac = bX
		ad = bD
		goto d
	}
	au = aB
	av = c
	goto c
dv:
	if uint32(bX+1) < uint32(b9) {
		au = aB
		av = c
		goto c
	}
	ik = al - b9 + 1
	if uint32(ik) <= uint32(bY) {
		au = aB
		av = c
		goto c
	}
	el = ik
	goto dw
aD:
	im = en - aZ
	if uint32(aZ) < uint32(en-F) {
		goto dx
	}
	in = F
dy:
	ca = in
	eo = base.B2i32(uint32(cQ) <= uint32(al-em))
	ep = im
	goto aE
dx:
	in = im
	goto dy
aF:
	if eo != 0 {
		cR = em
		iq = cQ
		ge = eo
		goto aJ
	}
	io = *(*int32)(unsafe.Add(a, uint32(f+60)))
	mO = *(*int32)(unsafe.Add(a, uint32(io+56)))
	eq = al - cQ
	er = io
	es = mO
	goto aG
aH:
	m.StepsLeft = b - 1
	mQ = m.T0[es].(func(*base.Module, int32, int32, int32, int32) int32)(m, aQ, eq, al, er)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		l = f
		n = aQ
		o = al
		p = Z
		q = eq
		r = ca
		s = h
		t = J
		u = er
		v = aB
		w = es
		x = c
		y = aZ
		z = ep
		A = bX
		B = bD
		C = G
		D = 8
		goto a
	}
	ip = mQ
	goto aI
aK:
	mT = base.B2i32(uint32(ca) <= uint32(cR))
	if uint32(ca) <= uint32(cR) {
		g = aQ
		d = al
		H = cR
		e = ca
		aI = mT
		ar = aB
		aa = ge
		ab = aZ
		am = ep
		ac = bX
		ad = bD
		goto d
	}
	au = aB
	av = c
	goto c
aL:
	ir = base.B2i32(uint32(bh) < uint32(bZ))
	if ir == 0 {
		goto dz
	}
	is = base.B2i32(uint32(Z) <= uint32(bh))
	if is == 0 {
		goto dA
	}
	iv = bh + 1
	iw = is
	goto aM
dz:
	g = cS
	d = cT
	H = bh
	e = bh
	aI = ir
	ar = cU
	aa = et
	ab = cV
	am = cW
	ac = cX
	ad = cY
	goto d
dA:
	it = Z + 1
	mV = base.B2i32(uint32(Z) < uint32(bZ))
	if uint32(Z) < uint32(bZ) {
		goto dB
	}
	iu = bZ
dC:
	g = cS
	d = cT
	H = bh
	e = iu
	aI = it
	ar = cU
	aa = mV
	ab = cV
	am = cW
	ac = cX
	ad = cY
	goto d
dB:
	iu = it
	goto dC
aN:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gg
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fM
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = gg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	eu = base.B2i32(uint32(e) <= uint32(H))
	cZ = gg
	goto aO
aP:
	if eu != 0 {
		jC = eu
		ck = H
		fd = J
		fe = cZ
		ff = ar
		cl = aa
		cm = ab
		fg = am
		gG = ac
		cn = ad
		ao = G
		goto bR
	}
	ev = base.B2i32(uint32(H) <= uint32(g))
	goto aQ
aR:
	if ev != 0 {
		iy = ev
		b0 = cZ
		goto aV
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(f+60)))
	ew = mZ
	goto aS
aT:
	m.StepsLeft = b - 1
	m1 = Fn8982(m, ew, g, H, d)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		l = f
		n = g
		o = d
		p = ew
		q = H
		r = e
		s = h
		t = J
		u = cZ
		v = ar
		w = aa
		x = c
		y = ab
		z = am
		A = ac
		B = ad
		C = G
		D = 9
		goto a
	}
	ix = m1
	goto aU
aW:
	iz = *(*int32)(unsafe.Add(a, uint32(f+76)))
	m4 = base.B2i32(iz == 0)
	if iz == 0 {
		gU = m4
		gV = H
		a4 = J
		gW = b0
		gX = ar
		gY = aa
		gZ = ab
		a5 = am
		g0 = ac
		a6 = ad
		a7 = G
		goto r
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f+376)))
	c0 = iA + 1
	aR = iA
	goto aX
aY:
	switch c0 {
	case 0:
		i0 = c0
		c5 = H
		i1 = J
		gn = b0
		gp = aR
		gq = aa
		gr = ab
		i2 = am
		gs = ac
		gt = ad
		goto bo
	case 1:
		goto dD
	default:
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if d-H < m6 {
		K = g
		N = d
		O = c0
		P = H
		Q = e
		R = J
		S = b0
		ah = aR
		T = aa
		U = ab
		V = am
		W = ac
		X = ad
		Y = G
		goto b
	}
	iC = base.B2i32(uint32(d-e) < uint32(aR))
	if uint32(d-e) < uint32(aR) {
		goto dE
	}
	gh = e + aR
dF:
	iD = base.B2i32(aR == -1)
	if aR == -1 {
		i7 = iD
		cd = H
		i8 = iC
		c6 = b0
		c7 = aR
		c8 = aa
		c9 = ab
		ce = gh
		da = ac
		eP = ad
		goto br
	}
	iE = iD
	iF = iC
	iG = gh
dG:
	iH = iE
	iI = iF
	bi = f + 60
	bj = iG
	bk = f + 52
	goto aZ
dD:
	ex = *(*int32)(unsafe.Add(a, uint32(f+80)))
	iB = base.B2i32(ex <= d-H)
	if ex <= d-H {
		iE = iB
		iF = ex
		iG = e
		goto dG
	}
	K = g
	N = d
	O = iB
	P = H
	Q = e
	R = ex
	S = b0
	ah = aR
	T = aa
	U = ab
	V = e
	W = ac
	X = ad
	Y = G
	goto b
dE:
	gh = d
	goto dF
a1:
	eA = c + 12
	a0 = c + 8
	c2 = c + 4
	goto a2
a3:
	m.StepsLeft = b - 1
	m9 = Fn9037(m, f, g, d, bl, bj, eA, a0, c2)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		l = f
		n = g
		o = d
		p = eA
		q = bl
		r = e
		s = h
		t = a0
		u = c1
		v = ey
		w = c2
		x = c
		y = bi
		z = bj
		A = bk
		B = ez
		C = G
		D = 10
		goto a
	}
	eB = m9
	goto a4
a5:
	if eB == 0 {
		K = g
		N = d
		O = eB
		P = bl
		Q = e
		R = a0
		S = c1
		ah = ey
		T = c2
		U = bi
		V = bj
		W = bk
		X = ez
		Y = G
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nd = base.B2i32(uint32(bl) < uint32(c3))
	if uint32(bl) < uint32(c3) {
		goto dH
	}
	iM = c1
dI:
	if uint32(bl) < uint32(c3) {
		goto dJ
	}
	gi = bl
dK:
	ne = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = base.B2i32(uint32(gi) <= uint32(ne))
	gj = gi
	eD = iM
	gk = c3
	b1 = nd
	goto a6
dH:
	iM = nc
	goto dI
dJ:
	gi = c3
	goto dK
a7:
	iY = eC
	cc = gj
	eL = eD
	eM = eD
	eN = gk
	goto bl
a9:
	c4 = c + 16
	aw = cb
	goto ba
bb:
	m.StepsLeft = b - 1
	ni = Fn9027(m, f, g, d, aw, eE, c4)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		l = f
		n = g
		o = d
		p = c4
		q = cb
		r = e
		s = h
		t = a0
		u = aw
		v = eE
		w = eF
		x = c
		y = bi
		z = bj
		A = bk
		B = b1
		C = G
		D = 11
		goto a
	}
	bE = ni
	goto bc
bd:
	if bE == -1 {
		goto dL
	}
	if bE == -23 {
		bO = g
		bP = e
		bQ = bE
		aA = c
		goto g
	}
	if bE < 0 {
		ba = g
		aL = d
		bb = c4
		aT = cb
		aU = e
		at = h
		bc = a0
		aM = aw
		aF = bE
		aN = eF
		ae = c
		bd = bi
		be = bj
		az = bk
		bf = b1
		bg = G
		goto e
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if nl&16 == 0 {
		bs = g
		bt = aw
		bu = bE
		aG = c
		goto f
	}
dL:
	gl = *(*int32)(unsafe.Add(a, uint32(bi)))
	iP = *(*int32)(unsafe.Add(a, uint32(gl+8)))
	nm = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	eG = base.B2i32(iP != nm)
	eH = gl
	eI = iP
	goto be
bf:
	no = base.B2i32(uint32(aw) < uint32(d))
	if uint32(aw) < uint32(d) {
		goto dM
	}
	iQ = 0
dN:
	iS = no
	eJ = iQ
	goto bi
dM:
	iQ = eI
	goto dN
bg:
	m.StepsLeft = b - 1
	nq = Fn8978(m, aw, d, eH)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		l = f
		n = g
		o = d
		p = eG
		q = cb
		r = e
		s = h
		t = a0
		u = aw
		v = eH
		w = eI
		x = c
		y = bi
		z = bj
		A = bk
		B = b1
		C = G
		D = 12
		goto a
	}
	iR = nq
	goto bh
bj:
	eK = aw + eJ
	iT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iU = base.B2i32(uint32(eK) <= uint32(iT))
	if uint32(eK) <= uint32(iT) {
		iN = iU
		cb = eK
		iO = aw
		eE = aw
		eF = eJ
		goto a8
	}
	iV = iU
	iW = eK
	iX = aw
	goto bk
bm:
	iZ = base.B2i32(uint32(cc) < uint32(e))
	if uint32(cc) < uint32(e) {
		iJ = iZ
		bl = cc
		iK = a0
		c1 = eL
		ey = eM
		iL = eN
		ez = b1
		goto a0
	}
	gm = iZ
	goto bn
bp:
	eO = *(*int32)(unsafe.Add(a, uint32(f+80)))
	i3 = base.B2i32(d-c5 < eO)
	if d-c5 < eO {
		K = g
		N = d
		O = i3
		P = c5
		Q = e
		R = eO
		S = gn
		ah = gp
		T = gq
		U = gr
		V = d
		W = gs
		X = gt
		Y = G
		goto b
	}
	i4 = i3
	i5 = eO
	i6 = d
	goto bq
bs:
	eQ = c + 12
	aq = c + 8
	goto bt
bu:
	m.StepsLeft = b - 1
	ny = Fn9037(m, f, g, d, cd, ce, eQ, aq, 0)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		l = f
		n = g
		o = d
		p = eQ
		q = cd
		r = e
		s = h
		t = aq
		u = c6
		v = c7
		w = c8
		x = c
		y = c9
		z = ce
		A = da
		B = eP
		C = G
		D = 13
		goto a
	}
	eR = ny
	goto bv
bw:
	if eR == 0 {
		K = g
		N = d
		O = eR
		P = cd
		Q = e
		R = aq
		S = c6
		ah = c7
		T = c8
		U = c9
		V = ce
		W = da
		X = eP
		Y = G
		goto b
	}
	gu = f + 85
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	ja = base.B2i32(i9&64 == 0)
	if i9&64 == 0 {
		gU = ja
		gV = cd
		a4 = aq
		gW = c6
		gX = c7
		gY = c8
		gZ = c9
		a5 = ce
		g0 = da
		a6 = gu
		a7 = G
		goto r
	}
	jb = ja
	as = f + 60
	aC = f + 54
	aD = gu
	aE = f + 52
	goto bx
bz:
	dc = c + 16
	aJ = cf
	goto bA
bB:
	m.StepsLeft = b - 1
	nD = Fn9027(m, f, g, d, aJ, db, dc)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		l = f
		n = g
		o = d
		p = dc
		q = cf
		r = e
		s = h
		t = aq
		u = db
		v = gv
		w = aJ
		x = c
		y = as
		z = cg
		A = aC
		B = aD
		C = aE
		D = 14
		goto a
	}
	bF = nD
	goto bC
bD:
	if bF == -1 {
		goto dO
	}
	if bF == -23 {
		bO = g
		bP = e
		bQ = bF
		aA = c
		goto g
	}
	if bF < 0 {
		ba = g
		aL = d
		bb = dc
		aT = cf
		aU = e
		at = h
		bc = aq
		aM = db
		aF = bF
		aN = aJ
		ae = c
		bd = as
		be = cg
		az = aC
		bf = aD
		bg = aE
		goto e
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if nG&16 == 0 {
		bs = g
		bt = aJ
		bu = bF
		aG = c
		goto f
	}
dO:
	gw = *(*int32)(unsafe.Add(a, uint32(as)))
	je = *(*int32)(unsafe.Add(a, uint32(gw+8)))
	nH = *(*int32)(unsafe.Add(a, uint32(gw+12)))
	eS = base.B2i32(je != nH)
	dd = je
	eT = gw
	goto bE
bF:
	nJ = base.B2i32(uint32(aJ) < uint32(d))
	if uint32(aJ) < uint32(d) {
		goto dP
	}
	jf = 0
dQ:
	jh = nJ
	eU = jf
	goto bI
dP:
	jf = dd
	goto dQ
bG:
	m.StepsLeft = b - 1
	nL = Fn8978(m, aJ, d, eT)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		l = f
		n = g
		o = d
		p = eS
		q = cf
		r = e
		s = h
		t = aq
		u = dd
		v = eT
		w = aJ
		x = c
		y = as
		z = cg
		A = aC
		B = aD
		C = aE
		D = 15
		goto a
	}
	jg = nL
	goto bH
bJ:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	eV = nO & 24
	gx = eU + aJ
	goto bK
bL:
	ji = nP
	goto bM
bN:
	jj = eV
	ch = gx
	jk = dd
	jl = eU
	af = aJ
	gy = cg
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = m.G1
	if nQ == 0 {
		goto dS
	}
	eW = jj
	an = jk
	L = jl
dT:
	nT = m.G1
	if nT == 0 {
		goto dU
	}
	eX = eW
	aK = gy
dV:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(k == 16) != 0 {
		goto dW
	}
	eY = eX
dX:
	nY = m.G1
	if nY == 0 {
		goto dY
	}
	eZ = eY
	e0 = ch
dZ:
	n1 = m.G1
	if n1|eZ == 0 {
		goto d0
	}
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(k == 17) != 0 {
		goto d1
	}
	jp = e0
d2:
	jq = eZ
	gz = jp
d3:
	n6 = m.G1
	if n6 == 0 {
		goto d4
	}
	e2 = jq
	b2 = gz
d5:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(k == 18) != 0 {
		goto d6
	}
	e3 = e2
d7:
	oc = m.G1
	if oc == 0 {
		goto d8
	}
	e4 = e3
d9:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(k == 19) != 0 {
		goto ea
	}
	e5 = e4
eb:
	oi = m.G1
	if oi == 0 {
		goto ec
	}
	js = e5
ed:
	e6 = js
	bG = b2
	bm = aK
n:
	oj = m.G1
	if oj == 0 {
		goto ee
	}
	e7 = e6
ef:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(k == 20) != 0 {
		goto eg
	}
	e8 = e7
eh:
	oo = m.G1
	if oo == 0 {
		goto ei
	}
	de = e8
	df = L
	e9 = af
ej:
	or = m.G1
	if de != 0 {
		goto ek
	}
	ju = 1
el:
	if ju != 0 {
		goto em
	}
	jv = de
en:
	ow = m.G1
	if ow != 0 {
		goto eo
	}
	if uint32(an) < uint32(d) {
		goto ep
	}
	gB = 0
eq:
	jw = gB
	jx = an + gB
er:
	gC = jw
	gD = jx
es:
	ox = m.G1
	if ox == 0 {
		goto et
	}
	dg = gC
	dh = gD
	di = df
	dj = e9
	dk = bm
i:
	oy = m.G1
	if oy != 0 {
		goto eu
	}
	jy = an
ev:
	jz = dg
	ci = jy
	jA = an
	fb = di
	cj = dj
	fc = dk
	goto bO
dS:
	nR = *(*int32)(unsafe.Add(a, uint32(as)))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	eW = base.B2i32(nS&1 == 0)
	an = ch
	L = nR
	goto dT
dU:
	if eW != 0 {
		e6 = eW
		bG = ch
		bm = gy
		goto n
	}
	jm = L + 20
	nU = *(*int32)(unsafe.Add(a, uint32(jm)))
	eX = nU
	aK = jm
	goto dV
dW:
	m.StepsLeft = b - 1
	nW = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, af, d, L)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		l = f
		n = g
		o = d
		p = eX
		q = ch
		r = e
		s = h
		t = aq
		u = an
		v = L
		w = af
		x = c
		y = as
		z = aK
		A = aC
		B = aD
		C = aE
		D = 16
		goto a
	}
	eY = nW
	goto dX
dY:
	nZ = base.B2i32(eY == 10)
	if eY == 10 {
		dg = nZ
		dh = ch
		di = L
		dj = af
		dk = aK
		goto i
	}
	jn = *(*int32)(unsafe.Add(a, uint32(L+8)))
	n0 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	eZ = base.B2i32(jn != n0)
	e0 = jn
	goto dZ
d0:
	n2 = base.B2i32(uint32(af) < uint32(d))
	if uint32(af) < uint32(d) {
		goto ew
	}
	jo = 0
ex:
	jq = n2
	gz = jo
	goto d3
ew:
	jo = e0
	goto ex
d1:
	m.StepsLeft = b - 1
	n4 = Fn8978(m, af, d, L)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		l = f
		n = g
		o = d
		p = eZ
		q = e0
		r = e
		s = h
		t = aq
		u = an
		v = L
		w = af
		x = c
		y = as
		z = aK
		A = aC
		B = aD
		C = aE
		D = 17
		goto a
	}
	jp = n4
	goto d2
d4:
	e1 = gz + af
	n7 = base.B2i32(uint32(d) <= uint32(e1))
	if uint32(d) <= uint32(e1) {
		e6 = n7
		bG = e1
		bm = aK
		goto n
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	e2 = n8
	b2 = e1
	goto d5
d6:
	m.StepsLeft = b - 1
	oa = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, af, d, L)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		l = f
		n = g
		o = d
		p = e2
		q = b2
		r = e
		s = h
		t = aq
		u = an
		v = L
		w = af
		x = c
		y = as
		z = aK
		A = aC
		B = aD
		C = aE
		D = 18
		goto a
	}
	e3 = oa
	goto d7
d8:
	od = base.B2i32(e3 != 13)
	if e3 != 13 {
		e6 = od
		bG = b2
		bm = aK
		goto n
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aK)))
	e4 = oe
	goto d9
ea:
	m.StepsLeft = b - 1
	og = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, b2, d, L)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		l = f
		n = g
		o = d
		p = e4
		q = b2
		r = e
		s = h
		t = aq
		u = an
		v = L
		w = af
		x = c
		y = as
		z = aK
		A = aC
		B = aD
		C = aE
		D = 19
		goto a
	}
	e5 = og
	goto eb
ec:
	jr = base.B2i32(e5 == 10)
	if e5 == 10 {
		dg = jr
		dh = b2
		di = L
		dj = af
		dk = aK
		goto i
	}
	js = jr
	goto ed
ee:
	ok = *(*int32)(unsafe.Add(a, uint32(L+16)))
	e7 = ok
	goto ef
eg:
	m.StepsLeft = b - 1
	om = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, af, d, L)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = f
		n = g
		o = d
		p = e7
		q = bG
		r = e
		s = h
		t = aq
		u = an
		v = L
		w = af
		x = c
		y = as
		z = bm
		A = aC
		B = aD
		C = aE
		D = 20
		goto a
	}
	e8 = om
	goto eh
ei:
	if e8 != 0 {
		dg = e8
		dh = bG
		di = L
		dj = af
		dk = bm
		goto i
	}
	op = base.B2i32(uint32(e) <= uint32(an))
	if uint32(e) <= uint32(an) {
		dg = op
		dh = bG
		di = L
		dj = af
		dk = bm
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	jt = *(*int32)(unsafe.Add(a, uint32(gA+8)))
	oq = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	de = base.B2i32(jt == oq)
	df = gA
	e9 = jt
	goto ej
ek:
	ju = or
	goto el
em:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(k == 21) != 0 {
		goto ey
	}
	fa = de
ez:
	ov = m.G1
	if ov == 0 {
		gC = fa
		gD = fa + an
		goto es
	}
	jv = fa
	goto en
ey:
	m.StepsLeft = b - 1
	ot = Fn8978(m, an, d, df)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		l = f
		n = g
		o = d
		p = de
		q = bG
		r = e
		s = h
		t = aq
		u = an
		v = df
		w = e9
		x = c
		y = as
		z = bm
		A = aC
		B = aD
		C = aE
		D = 21
		goto a
	}
	fa = ot
	goto ez
eo:
	jw = jv
	jx = bG
	goto er
ep:
	gB = e9
	goto eq
et:
	jj = gC
	ch = gD
	jk = an
	jl = df
	af = an
	gy = bm
	goto dR
eu:
	jy = dh
	goto ev
bP:
	jB = base.B2i32(uint32(ci) < uint32(e))
	if uint32(ci) < uint32(e) {
		jc = jB
		cf = ci
		db = cj
		gv = fb
		jd = cj
		cg = fc
		goto by
	}
	gE = jB
	gF = cj
	goto bQ
bS:
	oC = *(*int32)(unsafe.Add(a, uint32(f+76)))
	fh = base.B2i32(oC == 0)
	goto bT
bU:
	if fh != 0 {
		jY = fh
		jZ = ck
		ct = fd
		j0 = fe
		j1 = ff
		j2 = cl
		j3 = cm
		cu = fg
		cv = gG
		cw = cn
		goto cy
	}
	fi = base.B2i32(uint32(d) <= uint32(e))
	fj = d
	goto bV
bW:
	if fi != 0 {
		jF = fi
		jG = ff
		ax = fj
		goto b0
	}
	jD = *(*int32)(unsafe.Add(a, uint32(f+60)))
	oF = *(*int32)(unsafe.Add(a, uint32(jD+56)))
	fk = oF
	fl = jD
	goto bX
bY:
	m.StepsLeft = b - 1
	oH = m.T0[fk].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, e, d, fl)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		l = f
		n = g
		o = d
		p = fk
		q = ck
		r = e
		s = h
		t = fd
		u = fe
		v = fl
		w = cl
		x = c
		y = cm
		z = fg
		A = fj
		B = cn
		C = ao
		D = 22
		goto a
	}
	jE = oH
	goto bZ
b1:
	gH = *(*int32)(unsafe.Add(a, uint32(f+372)))
	gI = d - e
	oK = base.B2i32(uint32(gH) < uint32(gI))
	if uint32(gH) < uint32(gI) {
		goto eA
	}
	jH = d
eB:
	oL = *(*int32)(unsafe.Add(a, uint32(f+80)))
	oM = *(*int32)(unsafe.Add(a, uint32(f+376)))
	fm = base.B2i32(oM == -1)
	fn = oK
	co = gI
	cp = oL
	ay = jH
	goto b2
eA:
	jH = gH + e
	goto eB
b3:
	if fm != 0 {
		gP = fm
		dn = ck
		gQ = fn
		cr = co
		cs = cp
		do = cl
		dp = cm
		dq = cn
		goto cr
	}
	jI = base.B2i32(co < cp)
	if co < cp {
		K = g
		N = d
		O = jI
		P = ck
		Q = e
		R = fn
		S = co
		ah = cp
		T = cl
		U = cm
		V = ay
		W = ax
		X = cn
		Y = ao
		goto b
	}
	jJ = jI
	bn = f + 60
	bo = f + 52
	bp = f + 376
	goto b4
b6:
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(gJ) < uint32(d-bH) {
		goto eC
	}
	jO = d
eD:
	fo = jO
	a1 = c + 12
	dl = c + 8
	fp = gJ
	goto b7
eC:
	jO = gJ + bH
	goto eD
b8:
	m.StepsLeft = b - 1
	oQ = Fn9038(m, f, g, d, fo, ay, ax, a1, dl)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		l = f
		n = g
		o = d
		p = fo
		q = bH
		r = e
		s = h
		t = a1
		u = dl
		v = fp
		w = bn
		x = c
		y = bo
		z = ay
		A = ax
		B = bp
		C = ao
		D = 23
		goto a
	}
	fq = oQ
	goto b9
ca:
	if fq == 0 {
		K = g
		N = d
		O = fq
		P = bH
		Q = e
		R = a1
		S = dl
		ah = fp
		T = bn
		U = bo
		V = ay
		W = ax
		X = bp
		Y = ao
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(gK) < uint32(bH) {
		goto eE
	}
	gL = bH
eF:
	oT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = base.B2i32(uint32(oT) <= uint32(gL))
	fs = gL
	gM = gK
	goto cb
eE:
	gL = gK
	goto eF
cc:
	jU = fr
	cq = fs
	fv = fs
	fw = gM
	goto co
ce:
	oW = *(*int32)(unsafe.Add(a, uint32(bn)))
	fu = oW
	goto cf
cg:
	m.StepsLeft = b - 1
	oY = Fn8982(m, fu, g, bI, d)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		l = f
		n = g
		o = d
		p = fu
		q = gN
		r = e
		s = h
		t = a1
		u = bI
		v = ft
		w = bn
		x = c
		y = bo
		z = ay
		A = ax
		B = bp
		C = ao
		D = 24
		goto a
	}
	a2 = oY
	goto ch
ci:
	dm = fu
	goto cj
ck:
	m.StepsLeft = b - 1
	o2 = Fn9027(m, f, g, d, bI, a2, dm)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == 1 {
		l = f
		n = g
		o = d
		p = dm
		q = a2
		r = e
		s = h
		t = a1
		u = bI
		v = ft
		w = bn
		x = c
		y = bo
		z = ay
		A = ax
		B = bp
		C = ao
		D = 25
		goto a
	}
	bq = o2
	goto cl
cm:
	if bq == -1 {
		goto eG
	}
	if bq == -23 {
		bO = g
		bP = e
		bQ = bq
		aA = c
		goto g
	}
	if bq < 0 {
		ba = g
		aL = d
		bb = dm
		aT = a2
		aU = e
		at = h
		bc = a1
		aM = bI
		aF = bq
		aN = bn
		ae = c
		bd = bo
		be = ay
		az = ax
		bf = bp
		bg = ao
		goto e
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if o5&16 == 0 {
		bs = g
		bt = bI
		bu = bq
		aG = c
		goto f
	}
eG:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jR = base.B2i32(uint32(jQ) <= uint32(a2))
	if uint32(jQ) <= uint32(a2) {
		jP = jR
		gN = a2
		bI = a2
		ft = bq
		goto cd
	}
	jS = jR
	jT = a2
	goto cn
cp:
	jV = base.B2i32(uint32(e) <= uint32(cq))
	if uint32(e) <= uint32(cq) {
		jK = jV
		bH = cq
		jL = a1
		jM = fv
		jN = fw
		goto b5
	}
	gO = jV
	goto cq
cs:
	if cr < cs {
		K = g
		N = d
		O = gP
		P = dn
		Q = e
		R = gQ
		S = cr
		ah = cs
		T = do
		U = dp
		V = ay
		W = ax
		X = dq
		Y = ao
		goto b
	}
	fx = c + 12
	dr = c + 8
	goto ct
cu:
	m.StepsLeft = b - 1
	pa = Fn9038(m, f, g, d, d, ay, ax, fx, dr)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		l = f
		n = g
		o = d
		p = fx
		q = dn
		r = e
		s = h
		t = dr
		u = cr
		v = cs
		w = do
		x = c
		y = dp
		z = ay
		A = ax
		B = dq
		C = ao
		D = 26
		goto a
	}
	fy = pa
	goto cv
cw:
	jW = base.B2i32(fy == 0)
	if fy == 0 {
		K = g
		N = d
		O = jW
		P = dn
		Q = e
		R = dr
		S = cr
		ah = cs
		T = do
		U = dp
		V = ay
		W = ax
		X = dq
		Y = ao
		goto b
	}
	jX = jW
	goto cx
cz:
	b3 = f + 60
	b4 = f + 52
	goto cA
cC:
	pf = *(*int32)(unsafe.Add(a, uint32(b3)))
	fA = pf
	goto cD
cE:
	m.StepsLeft = b - 1
	ph = Fn8982(m, fA, g, bJ, d)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		l = f
		n = g
		o = d
		p = fA
		q = bJ
		r = e
		s = h
		t = ct
		u = gR
		v = fz
		w = b3
		x = c
		y = b4
		z = cu
		A = cv
		B = cw
		C = ao
		D = 27
		goto a
	}
	aS = ph
	goto cF
cG:
	ds = fA
	goto cH
cI:
	m.StepsLeft = b - 1
	pl = Fn9027(m, f, g, d, bJ, aS, ds)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		l = f
		n = g
		o = d
		p = ds
		q = bJ
		r = e
		s = h
		t = ct
		u = aS
		v = fz
		w = b3
		x = c
		y = b4
		z = cu
		A = cv
		B = cw
		C = ao
		D = 28
		goto a
	}
	a3 = pl
	goto cJ
cK:
	if a3 == -1 {
		goto eH
	}
	if a3 == -23 {
		bO = g
		bP = e
		bQ = a3
		aA = c
		goto g
	}
	if a3 < 0 {
		ba = g
		aL = d
		bb = ds
		aT = bJ
		aU = e
		at = h
		bc = ct
		aM = aS
		aF = a3
		aN = b3
		ae = c
		bd = b4
		be = cu
		az = cv
		bf = cw
		bg = ao
		goto e
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if po&16 == 0 {
		bs = g
		bt = bJ
		bu = a3
		aG = c
		goto f
	}
eH:
	j5 = base.B2i32(uint32(e) <= uint32(aS))
	if uint32(e) <= uint32(aS) {
		j4 = j5
		bJ = aS
		gR = aS
		fz = a3
		goto cB
	}
	gS = j5
	gT = aS
	goto cL
cM:
	a8 = f + 60
	a9 = f + 52
	goto cN
cP:
	du = c + 16
	ag = cx
	goto cQ
cR:
	m.StepsLeft = b - 1
	pt = Fn9027(m, f, g, d, ag, dt, du)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		l = f
		n = g
		o = d
		p = du
		q = cx
		r = e
		s = h
		t = a4
		u = dt
		v = g1
		w = ag
		x = c
		y = a8
		z = a5
		A = a9
		B = a6
		C = a7
		D = 29
		goto a
	}
	bK = pt
	goto cS
cT:
	if bK == -1 {
		goto eI
	}
	if bK == -23 {
		bO = g
		bP = e
		bQ = bK
		aA = c
		goto g
	}
	if bK < 0 {
		ba = g
		aL = d
		bb = du
		aT = cx
		aU = e
		at = h
		bc = a4
		aM = dt
		aF = bK
		aN = ag
		ae = c
		bd = a8
		be = a5
		az = a9
		bf = a6
		bg = a7
		goto e
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if pw&16 == 0 {
		bs = g
		bt = ag
		bu = bK
		aG = c
		goto f
	}
eI:
	g2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j8 = *(*int32)(unsafe.Add(a, uint32(g2+8)))
	px = *(*int32)(unsafe.Add(a, uint32(g2+12)))
	fB = base.B2i32(j8 != px)
	fC = j8
	fD = g2
	goto cU
cV:
	pz = base.B2i32(uint32(ag) < uint32(d))
	if uint32(ag) < uint32(d) {
		goto eJ
	}
	j9 = 0
eK:
	kb = pz
	cy = j9
	goto cY
eJ:
	j9 = fC
	goto eK
cW:
	m.StepsLeft = b - 1
	pB = Fn8978(m, ag, d, fD)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		l = f
		n = g
		o = d
		p = fB
		q = cx
		r = e
		s = h
		t = a4
		u = fC
		v = fD
		w = ag
		x = c
		y = a8
		z = a5
		A = a9
		B = a6
		C = a7
		D = 30
		goto a
	}
	ka = pB
	goto cX
cZ:
	fE = cy + ag
	kc = base.B2i32(uint32(fE) < uint32(e))
	if uint32(fE) < uint32(e) {
		j6 = kc
		cx = fE
		dt = ag
		g1 = cy
		j7 = ag
		goto cO
	}
	g3 = kc
	bL = fE
	b5 = ag
	goto c0
c1:
	if bL != e {
		K = g
		N = d
		O = g3
		P = bL
		Q = e
		R = a4
		S = b5
		ah = cy
		T = ag
		U = a8
		V = a5
		W = a9
		X = a6
		Y = a7
		goto b
	}
	cz = c + 16
	goto c2
c3:
	m.StepsLeft = b - 1
	pG = Fn9027(m, f, g, d, bL, b5, cz)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		l = f
		n = g
		o = d
		p = cz
		q = bL
		r = e
		s = h
		t = a4
		u = b5
		v = cy
		w = ag
		x = c
		y = a8
		z = a5
		A = a9
		B = a6
		C = a7
		D = 31
		goto a
	}
	br = pG
	goto c4
c5:
	if br == -23 {
		bO = g
		bP = e
		bQ = br
		aA = c
		goto g
	}
	if br == -1 {
		K = g
		N = d
		O = cz
		P = bL
		Q = e
		R = a4
		S = b5
		ah = br
		T = ag
		U = a8
		V = a5
		W = a9
		X = a6
		Y = a7
		goto b
	}
	if br < 0 {
		ba = g
		aL = d
		bb = cz
		aT = bL
		aU = e
		at = h
		bc = a4
		aM = b5
		aF = br
		aN = ag
		ae = c
		bd = a8
		be = a5
		az = a9
		bf = a6
		bg = a7
		goto e
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if pJ&16 == 0 {
		bs = g
		bt = e
		bu = br
		aG = c
		goto f
	}
	goto c6
c7:
	g4 = -1
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if pL&16 == 0 {
		ba = K
		aL = N
		bb = O
		aT = P
		aU = Q
		at = h
		bc = R
		aM = S
		aF = g4
		aN = T
		ae = c
		bd = U
		be = V
		az = W
		bf = X
		bg = Y
		goto e
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pM < 0 {
		ba = K
		aL = N
		bb = O
		aT = P
		aU = Q
		at = h
		bc = R
		aM = S
		aF = g4
		aN = T
		ae = c
		bd = U
		be = V
		az = W
		bf = X
		bg = Y
		goto e
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = K
	bt = pN
	bu = g4
	aG = c
	goto f
c8:
	pP = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	Fn12765(m, pP)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int32)(unsafe.Add(a, uint32(ae)+76))
	m.StepsLeft = b - 1
	Fn12765(m, pQ)
	a = m.M
	b = m.StepsLeft
	pR = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	m.StepsLeft = b - 1
	Fn12765(m, pR)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if bM != 0 {
		goto eL
	}
	fG = aL
	dv = aT
	g9 = aM
	fH = aN
eM:
	*(*int64)(unsafe.Add(a, uint32(ae)+84)) = 0
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ha
	hb = base.B2i32(at == ha)
	if at == ha {
		dy = hb
		dz = fG
		dA = dv
		dB = g9
		dC = fH
		dD = bM
		dE = az
		goto j
	}
	pX = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if pX&32 == 0 {
		dy = hb
		dz = fG
		dA = dv
		dB = g9
		dC = fH
		dD = bM
		dE = az
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if dw <= 0 {
		dy = hb
		dz = fG
		dA = dv
		dB = dw
		dC = fH
		dD = bM
		dE = az
		goto j
	}
	hc = dw & 3
	fI = *(*int32)(unsafe.Add(a, uint32(at+8)))
	kl = *(*int32)(unsafe.Add(a, uint32(at+12)))
	km = 0
	if 4 <= uint32(dw) {
		goto eN
	}
	kr = dv
	hf = km
	ks = az
eO:
	kt = hf << 2
	ku = hc
	hg = kt + kl
	hh = fI + kt
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = kv
	*(*int32)(unsafe.Add(a, uint32(hh))) = kv
	kw = 4
	kx = hg + kw
	ky = hh + kw
	hi = ku - 1
	if hi != 0 {
		ku = hi
		hg = kx
		hh = ky
		goto eP
	}
	dy = fI
	dz = hi
	dA = kr
	dB = kx
	dC = ky
	dD = hf
	dE = ks
j:
	if aF != -1100 {
		au = aF
		av = ae
		goto c
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	hj = pY
	hk = dy
	kz = dz
	kA = dA
	kB = dB
	kC = dC
	kD = dD
	kE = dE
	goto c9
eL:
	kd = bM + 4
	g5 = *(*int32)(unsafe.Add(a, uint32(kd)))
	if g5 != 0 {
		goto eQ
	}
	kh = aL
	ki = g5
	kj = aM
	kk = aN
eR:
	pW = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.StepsLeft = b - 1
	Fn12765(m, pW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12765(m, bM)
	a = m.M
	b = m.StepsLeft
	fG = kh
	dv = ki
	g9 = kj
	fH = kk
	goto eM
eQ:
	ke = g5
	g6 = 12
	kf = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bM)))
	g7 = g6 + pS
	pT = *(*int32)(unsafe.Add(a, uint32(g7-12)))
	if 0 <= pT {
		goto eT
	}
	fF = ke
eU:
	kg = g6 + 16
	g8 = kf + 1
	if uint32(g8) < uint32(fF) {
		ke = fF
		g6 = kg
		kf = g8
		goto eS
	}
	kh = g7
	ki = fF
	kj = kg
	kk = g8
	goto eR
eT:
	pU = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.StepsLeft = b - 1
	Fn12765(m, pU)
	a = m.M
	b = m.StepsLeft
	pV = *(*int32)(unsafe.Add(a, uint32(kd)))
	fF = pV
	goto eU
eN:
	hd = dw & 2147483644
	fJ = 0
	kn = km
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = kl + fJ
	bN = -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = bN
	cA = fI + fJ
	*(*int32)(unsafe.Add(a, uint32(cA))) = bN
	he = 4
	*(*int32)(unsafe.Add(a, uint32(dx+he))) = bN
	*(*int32)(unsafe.Add(a, uint32(cA+he))) = bN
	ko = 8
	*(*int32)(unsafe.Add(a, uint32(dx+ko))) = bN
	*(*int32)(unsafe.Add(a, uint32(cA+ko))) = bN
	kp = 12
	*(*int32)(unsafe.Add(a, uint32(dx+kp))) = bN
	*(*int32)(unsafe.Add(a, uint32(cA+kp))) = bN
	kq = fJ + 16
	fK = kn + he
	if hd != fK {
		fJ = kq
		kn = fK
		goto eV
	}
	if hc == 0 {
		dy = fI
		dz = hc
		dA = cA
		dB = kq
		dC = dx
		dD = fK
		dE = hd
		goto j
	}
	kr = cA
	hf = fK
	ks = hd
	goto eO
da:
	hl = 0
	p0 = m.G1
	if p0 == 2 {
		goto eW
	}
	dF = hj
	kG = hl
eX:
	p7 = m.G1
	if p7 == 2 {
		goto eY
	}
	hm = hl
eZ:
	qe = m.G1
	if qe == 0 {
		goto e0
	}
	dG = kG
	kI = hl
e1:
	qg = m.G1
	if qg == 0 {
		goto e2
	}
e3:
	qh = m.G1
	kJ = 0
	if base.B2i32(qh == kJ)|base.B2i32(hm == kJ) != 0 {
		goto e4
	}
e5:
	qj = m.G1
	if qj == 0 {
		goto e6
	}
e7:
	qk = m.G1
	if qk == 0 {
		goto e8
	}
	hn = dG
e9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(hm == 1) != 0 {
		goto fa
	}
fb:
	qo = m.G1
	if qo == 0 {
		goto fc
	}
fd:
	qy = m.G1
	if qy == 1 {
		l = hj
		n = hk
		o = kz
		p = bb
		q = kA
		r = aU
		s = at
		t = bc
		u = kB
		v = aF
		w = kC
		x = ae
		y = kD
		z = be
		A = kE
		B = bf
		C = bg
		D = 32
		goto a
	}
	goto db
eW:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 8
	p4 = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(p4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(kF)))
	p6 = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	dF = p5
	kG = p6
	goto eX
s:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = kM
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = dF
	*(*int32)(unsafe.Add(a, uint32(kN)+4)) = kL
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 8
	goto fd
eY:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	hm = qd
	goto eZ
e0:
	qf = m.G0
	kH = qf - 16
	m.G0 = kH
	dG = kH
	kI = base.B2i32(4294967287 < uint32(dF-9))
	goto e1
e2:
	if kI != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn5119(m, 25296007, dG)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		kL = dG
		kM = 0
		goto s
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	m.StepsLeft = b - 1
	ql = Fn5273(m)
	a = m.M
	b = m.StepsLeft
	hn = ql
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn5298(m, hn, dF)
	a = m.M
	b = m.StepsLeft
	kK = 1
	qn = m.G1
	if qn == kK {
		kL = hn
		kM = kK
		goto s
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	qB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	Fn12765(m, qB)
	a = m.M
	b = m.StepsLeft
	qC = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	m.StepsLeft = b - 1
	Fn12765(m, qC)
	a = m.M
	b = m.StepsLeft
	qD = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	m.StepsLeft = b - 1
	Fn12765(m, qD)
	a = m.M
	b = m.StepsLeft
	kO = -23
	dH = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if dH == 0 {
		au = kO
		av = aA
		goto c
	}
	kP = dH + 4
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	if kQ != 0 {
		goto fe
	}
ff:
	qI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.StepsLeft = b - 1
	Fn12765(m, qI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12765(m, dH)
	a = m.M
	b = m.StepsLeft
	au = kO
	av = aA
	goto c
fe:
	kR = kQ
	ho = 12
	kS = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dH)))
	kT = ho + qE
	qF = *(*int32)(unsafe.Add(a, uint32(kT-12)))
	if 0 <= qF {
		goto fh
	}
	hp = kR
fi:
	kU = kS + 1
	if uint32(kU) < uint32(hp) {
		kR = hp
		ho = ho + 16
		kS = kU
		goto fg
	}
	goto ff
fh:
	qG = *(*int32)(unsafe.Add(a, uint32(kT)))
	m.StepsLeft = b - 1
	Fn12765(m, qG)
	a = m.M
	b = m.StepsLeft
	qH = *(*int32)(unsafe.Add(a, uint32(kP)))
	hp = qH
	goto fi
de:
	qK = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.StepsLeft = b - 1
	Fn12765(m, qK)
	a = m.M
	b = m.StepsLeft
	qL = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	m.StepsLeft = b - 1
	Fn12765(m, qL)
	a = m.M
	b = m.StepsLeft
	qM = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	m.StepsLeft = b - 1
	Fn12765(m, qM)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if dI != 0 {
		goto fj
	}
fk:
	k1 = bt - bs
	goto df
fj:
	kV = dI + 4
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if kW != 0 {
		goto fl
	}
fm:
	qR = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.StepsLeft = b - 1
	Fn12765(m, qR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12765(m, dI)
	a = m.M
	b = m.StepsLeft
	goto fk
fl:
	kX = 0
	hq = 12
	kY = kW
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dI)))
	kZ = hq + qN
	qO = *(*int32)(unsafe.Add(a, uint32(kZ-12)))
	if 0 <= qO {
		goto fo
	}
	hr = kY
fp:
	k0 = kX + 1
	if uint32(k0) < uint32(hr) {
		kX = k0
		hq = hq + 16
		kY = hr
		goto fn
	}
	goto fm
fo:
	qP = *(*int32)(unsafe.Add(a, uint32(kZ)))
	m.StepsLeft = b - 1
	Fn12765(m, qP)
	a = m.M
	b = m.StepsLeft
	qQ = *(*int32)(unsafe.Add(a, uint32(kV)))
	hr = qQ
	goto fp
dg:
	m.G0 = av + 96
	m.StepsLeft = b
	return au
}
func Fn12135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, mk, ml, mm, mn, mo, K, mp, mq, mr, ms, mt, mu, mv, mw, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, H, bH, dd, hI, hJ int32
	var hK, fl, a6, a7, fm, a8, L, N, A, B, C, D, E, F, G, mJ int32
	var mK, mL, mM, mN, mO, mP, e, mQ, mR, hL, hM, mS, mT, b, de, a9 int32
	var mU, hN, mV, mW, hO, hP, bn, bo, bp, mX, hQ, hR, mY, cg, bI, mZ int32
	var ch, m0, m1, hS, m2, fn, m3, df, dg, m4, m5, m6, fo, fp, m7, fq int32
	var m8, m9, na, nb, nc, bJ, nd, ne, nf, ng, nh, ni, ap, fr, ci, fs int32
	var ft, hT, nj, nk, nl, nm, nn, no, np, fu, nq, hU, fv, cj, nr, hV int32
	var fw, ns, hW, nt, nu, hX, nv, hY, nw, fx, fy, fz, fA, nx, hZ, ny int32
	var nz, h0, h1, h2, h3, h4, nA, nB, nC, nD, nE, nF, bK, nG, nH, nI int32
	var nJ, h5, h6, nK, h7, nL, h8, h9, ia, ib, ic, id, nM, fB, ie, nN int32
	var dh, di, dj, bL, bM, bN, bO, dk, bP, nO, ig, fC, nP, nQ, nR, nS int32
	var nT, ax, nU, nV, nW, nX, nY, nZ, n0, n1, n2, dl, fD, fE, fF, fG int32
	var fH, fI, fJ, ih, n3, n4, n5, n6, n7, n8, n9, ii, oa, ij, bq, ik int32
	var ob, oc, fK, il, im, dm, od, in, oe, of, io, aq, og, oh, oi, oj int32
	var ok, ol, om, on, ay, oo, op, oq, ip, or, bQ, os, ot, ou, dn, ck int32
	var br, ov, iq, ow, ox, oy, oz, oA, fL, oB, oC, oD, do, cl, dp, oE int32
	var oF, oG, oH, oI, oJ, oK, ir, oL, oM, is, oN, it, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, fM, oX, oY, oZ, o0, o1, iu, o2, iv, iw, ix int32
	var o3, fN, fO, iy, iz, iA, iB, iC, fP, fQ, o4, iD, bs, dq, iE, bR int32
	var cm, cn, co, cp, af, o5, dr, o6, o7, cq, o8, iF, iG, iH, iI, fR int32
	var o9, pa, pb, iJ, iK, iL, pc, iM, fS, fT, iN, fU, pd, iO, pe, cr int32
	var cs, ct, ds, cu, cv, cw, dt, du, pf, iP, fV, pg, ph, pi, pj, pk int32
	var az, pl, pm, pn, po, pp, pq, pr, ps, pt, dv, fW, fX, fY, fZ, f0 int32
	var f1, f2, iQ, pu, pv, pw, px, py, pz, pA, iR, pB, iS, bt, iT, pC int32
	var pD, f3, iU, iV, dw, pE, iW, pF, pG, iX, ar, pH, pI, pJ, pK, pL int32
	var pM, pN, pO, aA, pP, pQ, pR, iY, pS, f4, pT, J, ba, f5, iZ, f6 int32
	var cx, bb, bc, bd, pU, i0, dx, bS, pV, pW, pX, V, pY, dy, pZ, p0 int32
	var dz, p1, bT, i1, i2, i3, i4, i5, i6, i7, dA, dB, f7, dC, p2, i8 int32
	var p3, p4, p5, i9, p6, p7, ja, p8, dD, dE, dF, dG, p9, qa, qb, jb int32
	var jc, jd, je, dH, jf, qc, jg, qd, jh, qe, f8, ji, jj, jk, jl, qf int32
	var jm, jn, dI, dJ, dK, dL, bU, bV, bW, bX, bY, bZ, qg, jo, f9, qh int32
	var qi, qj, qk, ql, aB, qm, qn, qo, qp, qq, qr, qs, qt, qu, dM, ga int32
	var gb, gc, gd, ge, gf, gg, jp, qv, qw, qx, qy, qz, qA, qB, jq, qC int32
	var jr, bu, js, qD, qE, gh, jt, ju, dN, qF, jv, qG, qH, jw, as, qI int32
	var qJ, qK, qL, qM, qN, qO, qP, aC, qQ, qR, qS, jx, qT, cy, qU, qV int32
	var qW, jy, jz, qX, jA, jB, jC, b0, cz, cA, dO, qY, jD, qZ, q0, dP int32
	var q1, q2, q3, ah, be, gi, bf, ai, gj, bg, gk, bh, bi, bj, bk, q4 int32
	var jE, q5, gl, cB, cC, q6, dQ, q7, q8, q9, gm, ra, rb, dR, jF, rc int32
	var jG, jH, jI, cD, jJ, b1, rd, jK, jL, jM, cE, cF, re, rf, rg, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, rh, I, aD, gn, dS int32
	var gp, gq, gr, gs, R, gt, gu, gv, ri, bv, aE, S, T, U, dT, dU int32
	var bw, bl, rj, bx, rk, jZ, gw, gx, rl, rm, rn, ag, ro, rp, rq, cG int32
	var rr, j0, rs, rt, ru, dV, rv, j1, rw, j2, dW, rx, cH, dX, j3, gy int32
	var j4, cI, dY, dZ, ry, rz, rA, bm, cJ, aj, ak, rB, j5, j6, j7, j8 int32
	var d0, d1, rC, rD, j9, rE, ka, d2, d3, cK, by, b2, rF, rG, rH, b3 int32
	var b4, rI, kb, rJ, rK, d4, rL, gz, d5, d6, d7, d8, d9, rM, rN, rO int32
	var kc, kd, ke, kf, gA, rP, kg, rQ, ea, eb, ec, ed, rR, rS, rT, kh int32
	var ki, kj, kk, kl, ee, ef, rU, km, cL, cM, eg, rV, rW, rX, gB, rY int32
	var kn, ko, kp, kq, kr, gC, eh, gD, gE, rZ, gF, r0, ks, d, X, kt int32
	var ku, gG, cN, gH, gI, P, cO, gJ, cP, r1, kv, r2, cQ, ei, r3, kw int32
	var kx, r4, ky, r5, cR, b5, bz, bA, bB, r6, r7, r8, kz, r9, gK, sa int32
	var kA, kB, kC, kD, sb, kE, kF, kG, sc, kH, kI, b6, ej, cS, cT, cU int32
	var W, Y, Z, aa, ab, ac, ad, ae, sd, gL, se, sf, sg, sh, si, aF int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ek, gM, gN, gO, gP, gQ, gR int32
	var gS, kJ, ss, st, su, sv, sw, sx, sy, kK, sz, kL, bC, kM, sA, sB int32
	var gT, kN, kO, el, sC, kP, sD, sE, kQ, at, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, aG, sN, sO, sP, kR, sQ, em, sR, sS, sT, sU, kS, kT, sV int32
	var kU, kV, sW, kW, kX, sX, kY, kZ, en, cV, eo, cW, al, am, an, ao int32
	var sY, gU, sZ, s0, s1, s2, s3, aH, s4, s5, s6, s7, s8, s9, ta, tb int32
	var tc, ep, gV, gW, gX, gY, gZ, g0, g1, k0, td, te, tf, tg, th, ti int32
	var tj, k1, tk, k2, bD, k3, tl, tm, g2, k4, k5, eq, tn, k6, to, tp int32
	var k7, au, tq, tr, ts, tt, tu, tv, tw, tx, aI, ty, tz, tA, k8, tB int32
	var aJ, tC, g3, k9, g4, cX, aK, tD, la, lb, er, tE, tF, lc, cY, tG int32
	var ld, le, lf, lg, cZ, tH, tI, tJ, tK, c0, tL, lh, tM, tN, tO, tP int32
	var li, tQ, es, et, eu, ev, tR, tS, tT, lj, lk, ll, lm, ln, ew, tU int32
	var lo, c1, c2, ex, tV, tW, tX, g5, tY, g6, lp, lq, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, tZ, t0, ey, b7, t1, lr int32
	var t2, t3, t4, t5, t6, hl, t7, t8, t9, ez, c3, eA, ua, ub, uc, ud int32
	var ue, uf, ug, ls, uh, ui, lt, uj, lu, uk, ul, um, un, uo, up, uq int32
	var ur, us, hm, ut, uu, uv, uw, ux, lv, eB, lw, bE, bF, eC, eD, c4 int32
	var eE, c5, b8, b9, ca, cb, cc, cd, ce, cf, uy, lx, c6, c7, uz, uA int32
	var ly, uB, lz, c8, c9, da, db, eF, uC, uD, uE, eG, eH, eI, eJ, eK int32
	var uF, uG, uH, lA, lB, lC, lD, hn, uI, lE, uJ, eL, eM, eN, eO, uK int32
	var uL, uM, lF, lG, ho, hp, hq, hr, aL, hs, uN, lH, uO, lI, lJ, lK int32
	var uP, ht, hu, lL, lM, lN, lO, lP, eP, hv, eQ, lQ, uQ, lR, lS, uR int32
	var lT, uS, uT, lU, uU, lV, lW, lX, eR, eS, eT, eU, eV, eW, eX, hw int32
	var eY, hx, uV, hy, uW, uX, uY, uZ, u0, aM, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, eZ, hz, hA, hB, hC, hD, hE, hF, lY, va, vb, vc, vd int32
	var ve, vf, vg, lZ, vh, l3, bG, l4, vi, vj, hG, l5, l6, e0, vk, l7 int32
	var vl, vm, l8, av, vn, vo, vp, vq, vr, vs, vt, vu, aN, vv, vw, vx int32
	var l9, vy, ma, aO, aP, aQ, aw, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, vz, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, vA, mb, vB, vC, vD, vE int32
	var vF, vG, vH, mc, vI, vJ, vK, vL, vM, vN, vO, md, vP, vQ, hH, vR int32
	var me, mf, vS, vT, vU, vV, vW, vX, vY, vZ, mg, v0, v1, v2, v3, v4 int32
	var v5, v6, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, v7, v8, v9, wa, wb, wc, O, wd, we, wf int32
	var wg, mh, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu int64
	var wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, mi int64
	var mj, wK, dc, wL, wM, wN, wO, wP, wQ, wR, wS, fk, wT, wU, wV, wW int64
	var wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa int64
	_ = vS
	Q = 0
	mk = m.G1
	if mk == 2 {
		goto B
	}
	H = l0
	bH = l1
	dd = l2
	hI = Q
	hJ = Q
	hK = Q
	fl = Q
	a6 = Q
	a7 = Q
	fm = Q
	a8 = Q
	L = Q
	N = Q
	A = Q
	B = Q
	C = Q
	D = Q
	E = Q
	F = Q
	G = Q
C:
	mJ = m.G1
	if mJ == 2 {
		goto D
	}
	e = Q
E:
	mQ = m.G1
	if mQ == 0 {
		goto F
	}
	b = hI
	de = hJ
	a9 = hK
G:
	mU = m.G1
	hN = 0
	if base.B2i32(mU == hN)|base.B2i32(e == hN) != 0 {
		goto H
	}
I:
	mW = m.G1
	if mW == 0 {
		goto J
	}
	bn = de
	bo = fl
	bp = fm
K:
	mX = m.G1
	if mX == 0 {
		goto L
	}
	cg = bH
	bI = dd
M:
	mZ = m.G1
	if mZ == 0 {
		goto N
	}
	ch = cg
O:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
	fn = bn
Q:
	m3 = m.G1
	if m3 == 0 {
		aO = H
		aP = ch
		aQ = bI
		aw = fn
		aR = a9
		aS = bo
		aT = a6
		aU = a7
		aV = bp
		aW = a8
		aX = L
		aY = N
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	df = ch
	dg = fn
R:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	m6 = m.G1
	if m6 == 0 {
		h5 = df
		h6 = dg
		goto U
	}
	fo = df
	fp = dg
V:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	h5 = fo
	h6 = fp
U:
	nK = m.G1
	if nK == 0 {
		goto Y
	}
	dh = h5
	di = bI
	dj = h6
	bL = a9
	bM = bo
	bN = a6
	bO = a7
	dk = bp
	bP = a8
Z:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
	bQ = dj
ab:
	os = m.G1
	if os == 0 {
		goto ac
	}
	dn = dh
	ck = di
	br = dk
ad:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	o1 = m.G1
	if o1 == 0 {
		goto ag
	}
	bs = dn
	dq = ck
	iE = bQ
	bR = bL
	cm = bM
	cn = bN
	co = bO
	cp = br
	af = bP
ah:
	o5 = m.G1
	if o5 != 0 {
		goto ai
	}
	dr = base.B2i32(bR&1 == 0)
aj:
	o6 = m.G1
	if o6 == 0 {
		goto ak
	}
	cq = dr
al:
	o8 = m.G1
	if o8 == 0 {
		goto am
	}
	fR = dq
an:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	pb = m.G1
	if pb == 0 {
		goto aq
	}
	cr = H
	cs = bs
	ct = fR
	ds = cq
	cu = bR
	cv = cm
	cw = cn
	dt = co
	du = cp
ar:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	f4 = ds
at:
	pT = m.G1
	if pT == 0 {
		aO = cr
		aP = cs
		aQ = ct
		aw = f4
		aR = cu
		aS = cv
		aT = cw
		aU = dt
		aV = du
		aW = af
		aX = L
		aY = N
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	J = cr
	ba = cs
	f5 = ct
	iZ = f4
	f6 = cu
	cx = cv
	bb = cw
	bc = dt
	bd = du
au:
	pU = m.G1
	if pU == 0 {
		goto av
	}
	dx = f5
	bS = iZ
aw:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	V = f6
ay:
	pY = m.G1
	if pY != 0 {
		goto az
	}
	dy = base.B2i32(V == 0)
aA:
	pZ = m.G1
	if pZ == 0 {
		goto aB
	}
	dz = dy
aC:
	p1 = m.G1
	if p1 == 0 {
		goto aD
	}
	dA = ba
	dB = dz
	f7 = bS
	dC = cx
aE:
	p2 = m.G1
	if dA != 0 {
		goto aF
	}
	i8 = 1
aG:
	if i8 != 0 {
		goto aH
	}
aI:
	p7 = m.G1
	if p7 == 0 {
		goto aJ
	}
	dD = dA
	dE = dB
	dF = f7
	dG = dC
aK:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	qb = m.G1
	if qb == 0 {
		goto aN
	}
	jc = dD
aO:
	jd = jc
	je = dE
	dH = dF
	jf = dG
aP:
	qc = m.G1
	if qc == 0 {
		goto aQ
	}
	dI = jd
	dJ = je
	dK = dH
	dL = jf
	bU = bb
	bV = bc
	bW = bd
	bX = af
	bY = L
	bZ = N
aR:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	cy = dK
aT:
	qU = m.G1
	if qU == 0 {
		goto aU
	}
	b0 = dI
	cz = dJ
	cA = V
	dO = dL
aV:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	dP = J
aX:
	q1 = m.G1
	if q1 == 0 {
		goto aY
	}
	ah = dP
	be = b0
	gi = cz
	bf = cy
	ai = cA
	gj = dO
	bg = bU
	gk = bV
	bh = bW
	bi = bX
	bj = bY
	bk = bZ
f:
	q4 = m.G1
	if q4 == 0 {
		goto aZ
	}
	gl = gi
	cB = gj
	cC = gk
a0:
	q6 = m.G1
	if q6 == 0 {
		goto a1
	}
	dQ = gl
a2:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
	gm = dQ
a4:
	ra = m.G1
	if ra == 0 {
		goto a5
	}
	jG = gm
	jH = cB
	jI = cC
a6:
	cD = jG
	jJ = jH
	b1 = jI
a7:
	rd = m.G1
	if rd == 0 {
		goto a8
	}
	cE = cD
	cF = jJ
a9:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(e == 14) != 0 {
		goto ba
	}
bb:
	rg = m.G1
	if rg == 0 {
		I = ah
		aD = be
		gn = cE
		dS = bf
		gp = ai
		gq = cF
		gr = bg
		gs = b1
		R = bh
		gt = bi
		gu = bj
		gv = bk
		goto g
	}
	jN = ah
	jO = be
	jP = cE
	jQ = bf
	jR = ai
	jS = cF
	jT = bg
	jU = b1
	jV = bh
	jW = bi
	jX = bj
	jY = bk
bc:
	rh = m.G1
	if rh == 0 {
		goto bd
	}
be:
	I = jN
	aD = jO
	gn = jP
	dS = jQ
	gp = jR
	gq = jS
	gr = jT
	gs = jU
	R = jV
	gt = jW
	gu = jX
	gv = jY
g:
	ri = m.G1
	if ri == 0 {
		goto bf
	}
	bv = gn
	aE = gq
	S = gs
	T = gt
	U = gu
bg:
	dT = dS
	dU = gp
	bw = gr
	bl = gv
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rj = m.G1
	if rj == 0 {
		goto bh
	}
	gw = dT
	gx = dU
bi:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
	ag = gw
bk:
	ro = m.G1
	if ro == 0 {
		goto bl
	}
	cG = gx
bm:
	rr = m.G1
	if cG != 0 {
		goto bn
	}
	j0 = 1
bo:
	if j0 == 0 {
		dW = cG
		goto h
	}
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
	dV = cG
bq:
	rv = m.G1
	if rv == 0 {
		goto br
	}
	j2 = dV
bs:
	dW = j2
h:
	rx = m.G1
	if rx == 0 {
		goto bt
	}
	cI = dW
	dY = bw
	dZ = bl
bu:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(e == 17) != 0 {
		goto bv
	}
bw:
	rA = m.G1
	if rA == 0 {
		dT = ag
		dU = cI
		bw = dY
		bl = dZ
		goto c
	}
	bm = ag
	cJ = cI
	aj = dY
	ak = dZ
i:
	rB = m.G1
	if rB == 0 {
		goto bx
	}
	d0 = aD
	d1 = bv
by:
	rC = m.G1
	if rC == 0 {
		goto bz
	}
	d2 = d0
	d3 = d1
	cK = bm
	by = cJ
	b2 = aE
bA:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(e == 18) != 0 {
		goto bB
	}
bC:
	rH = m.G1
	if rH == 0 {
		goto bD
	}
	b3 = d2
	b4 = d3
bE:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(e == 19) != 0 {
		goto bF
	}
	d4 = cK
bG:
	rL = m.G1
	if rL == 0 {
		goto bH
	}
	d5 = b3
	d6 = b4
	d7 = d4
	d8 = by
	d9 = b2
bI:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	rO = m.G1
	if rO == 0 {
		kj = d5
		kk = d6
		kl = d7
		ee = d8
		ef = d9
		goto bL
	}
	kc = d5
	kd = d6
	ke = d7
	kf = d8
	gA = d9
bM:
	rP = m.G1
	if rP == 0 {
		goto bN
	}
	ea = kc
	eb = kd
	ec = ke
	ed = kf
bO:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(e == 21) != 0 {
		goto bP
	}
bQ:
	rT = m.G1
	if rT == 0 {
		goto bR
	}
	ki = ea
bS:
	kj = ki
	kk = eb
	kl = ec
	ee = ed
	ef = gA
bL:
	rU = m.G1
	if rU == 0 {
		goto bT
	}
	cL = kj
	cM = kk
	eg = kl
bU:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(e == 22) != 0 {
		goto bV
	}
	gB = eg
bW:
	rY = m.G1
	if rY == 0 {
		goto bX
	}
	kp = I
bY:
	kq = kp
	kr = cL
	gC = cM
	eh = gB
	gD = ee
	gE = ef
bZ:
	rZ = m.G1
	if rZ == 0 {
		goto b0
	}
	d = kq
	X = kr
	kt = gC
	ku = eh
	gG = gD
	cN = gE
	gH = aj
	gI = S
	P = R
	cO = T
	gJ = U
	cP = ak
b1:
	r1 = m.G1
	if r1 == 0 {
		goto b2
	}
	cQ = kt
	ei = ku
b3:
	r3 = m.G1
	if r3 == 0 {
		goto b4
	}
	cR = ei
	b5 = gG
	bz = gH
	bA = gI
	bB = gJ
b5:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(e == 23) != 0 {
		goto b6
	}
b7:
	r8 = m.G1
	if r8 == 0 {
		goto b8
	}
	b6 = cQ
	ej = cR
	cS = b5
	cT = cN
	cU = cO
	W = cP
	Y = A
	Z = B
	aa = C
	ab = D
	ac = E
	ad = F
	ae = G
b9:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(e == 24) != 0 {
		goto ca
	}
	em = ej
cb:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(e == 25) != 0 {
		goto cc
	}
cd:
	sT = m.G1
	if sT == 0 {
		goto ce
	}
	en = b6
	cV = em
	eo = cS
	cW = cT
	al = bz
	am = bA
	an = cU
	ao = bB
cf:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(e == 26) != 0 {
		goto cg
	}
	aJ = eo
ch:
	tC = m.G1
	if tC == 0 {
		goto ci
	}
	g4 = en
	cX = cV
	aK = cW
cj:
	tD = m.G1
	if tD == 0 {
		goto ck
	}
	er = g4
cl:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(e == 27) != 0 {
		goto cm
	}
cn:
	lc = er
	cY = cX
co:
	tG = m.G1
	if tG == 0 {
		goto cp
	}
	cZ = lc
cq:
	tH = m.G1
	if base.B2i32(tH == 0)|base.B2i32(e == 28) != 0 {
		goto cr
	}
cs:
	tJ = m.G1
	if tJ == 0 {
		goto ct
	}
	c0 = X
cu:
	tL = m.G1
	if c0 != 0 {
		goto cv
	}
	lh = 1
cw:
	if lh != 0 {
		goto cx
	}
cy:
	tP = m.G1
	if tP == 0 {
		goto cz
	}
	es = c0
	et = cZ
	eu = cY
	ev = aJ
cA:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(e == 30) != 0 {
		goto cB
	}
cC:
	tT = m.G1
	if tT == 0 {
		goto cD
	}
	lk = es
cE:
	ll = lk
	lm = et
	ln = eu
	ew = ev
cF:
	tU = m.G1
	if tU == 0 {
		goto cG
	}
	c1 = ll
	c2 = lm
	ex = ln
cH:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(e == 31) != 0 {
		goto cI
	}
	g5 = ex
cJ:
	tY = m.G1
	if tY == 0 {
		aO = d
		aP = c1
		aQ = c2
		aw = g5
		aR = ew
		aS = aK
		aT = al
		aU = am
		aV = P
		aW = an
		aX = ao
		aY = W
		aZ = Y
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto b
	}
	g6 = c1
	lp = c2
	lq = g5
	g7 = ew
	g8 = aK
	g9 = al
	ha = am
	hb = an
	hc = ao
	hd = W
	he = Y
	hf = Z
	hg = aa
	hh = ab
	hi = ac
	hj = ad
	hk = ae
cK:
	tZ = m.G1
	if tZ == 0 {
		goto cL
	}
	ey = lp
	b7 = lq
cM:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(e == 32) != 0 {
		goto cN
	}
cO:
	ux = m.G1
	if ux != 0 {
		goto cP
	}
	lv = b7
cQ:
	eB = g6
	lw = ey
	bE = b7
	bF = lv
	eC = g8
	eD = g9
	c4 = ha
	eE = hb
	c5 = hc
	b8 = hd
	b9 = he
	ca = hf
	cb = hg
	cc = hh
	cd = hi
	ce = hj
	cf = hk
cR:
	uy = m.G1
	if uy == 0 {
		goto cS
	}
	c6 = eB
	c7 = lw
cT:
	uz = m.G1
	if uz == 0 {
		goto cU
	}
	c8 = c6
	c9 = c7
	da = eC
	db = eD
	eF = eE
cV:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
cX:
	uE = m.G1
	if uE == 0 {
		goto cY
	}
	eG = c8
	eH = c9
	eI = da
	eJ = db
	eK = eF
cZ:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(e == 34) != 0 {
		goto c0
	}
c1:
	uH = m.G1
	if uH == 0 {
		ho = eG
		hp = eH
		hq = eI
		hr = eJ
		aL = P
		hs = eK
		goto j
	}
	lA = eG
	lB = eH
	lC = eI
	lD = eJ
	hn = eK
c2:
	uI = m.G1
	if uI == 0 {
		goto c3
	}
	eL = lA
	eM = lB
	eN = lC
	eO = lD
c4:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(e == 35) != 0 {
		goto c5
	}
c6:
	uM = m.G1
	if uM == 0 {
		goto c7
	}
	lG = eM
c8:
	ho = eL
	hp = lG
	hq = eN
	hr = eO
	aL = P
	hs = hn
j:
	uN = m.G1
	if uN == 0 {
		goto c9
	}
	eR = d
	eS = ho
	eT = hp
	eU = bE
	eV = bF
	eW = hq
	eX = hr
	hw = c4
	eY = hs
	hx = c5
da:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(e == 36) != 0 {
		goto db
	}
	ma = eU
dc:
	aO = eR
	aP = eS
	aQ = eT
	aw = ma
	aR = eV
	aS = eW
	aT = eX
	aU = hw
	aV = aL
	aW = eY
	aX = hx
	aY = b8
	aZ = b9
	a0 = ca
	a1 = cb
	a2 = cc
	a3 = cd
	a4 = ce
	a5 = cf
b:
	vz = m.G1
	if vz == 0 {
		goto dd
	}
	e1 = aO
	e2 = aP
	e3 = aQ
	e4 = aw
	e5 = aR
	e6 = aS
	e7 = aT
	e8 = aU
	e9 = aV
	fa = aW
	fb = aX
	fc = aY
	fd = aZ
	fe = a0
	ff = a1
	fg = a2
	fh = a3
	fi = a4
	fj = a5
d:
	vA = m.G1
	if base.B2i32(vA == 0)|base.B2i32(e == 37) != 0 {
		goto de
	}
df:
	v6 = m.G1
	if v6 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 80
	mo = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(K)))
	mq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(K)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(K)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(K)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(K)+28))
	mw = *(*int32)(unsafe.Add(a, uint32(K)+32))
	mx = *(*int32)(unsafe.Add(a, uint32(K)+36))
	my = *(*int32)(unsafe.Add(a, uint32(K)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(K)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(K)+48))
	mB = *(*int32)(unsafe.Add(a, uint32(K)+52))
	mC = *(*int32)(unsafe.Add(a, uint32(K)+56))
	mD = *(*int32)(unsafe.Add(a, uint32(K)+60))
	mE = *(*int32)(unsafe.Add(a, uint32(K)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(K)+68))
	mG = *(*int32)(unsafe.Add(a, uint32(K)+72))
	mH = *(*int32)(unsafe.Add(a, uint32(K)+76))
	mI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	H = mp
	bH = mI
	dd = mq
	hI = mr
	hJ = ms
	hK = mt
	fl = mu
	a6 = mv
	a7 = mw
	fm = mx
	a8 = my
	L = mz
	N = mA
	A = mB
	B = mC
	C = mD
	D = mE
	E = mF
	F = mG
	G = mH
	goto C
a:
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = z
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb + 4
	wc = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = y
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf + 80
	m.StepsLeft = c
	return 0
D:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	e = mP
	goto E
F:
	mR = m.G0
	hL = mR - 320
	m.G0 = hL
	hM = *(*int32)(unsafe.Add(a, uint32(H+112)))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+8)))
	mT = *(*int32)(unsafe.Add(a, uint32(hM)))
	b = hL
	de = mT
	a9 = mS
	goto G
H:
	m.StepsLeft = c - 1
	Fn12007(m, H)
	a = m.M
	c = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		f = H
		g = bH
		h = dd
		i = de
		j = a9
		k = fl
		l = a6
		n = a7
		o = fm
		p = a8
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 0
		goto a
	}
	goto I
J:
	hO = *(*int32)(unsafe.Add(a, uint32(H+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hO
	hP = H + 184
	wg = *(*int64)(unsafe.Add(a, uint32(hP)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wg
	bn = base.B2i32(de == 6)
	bo = hO
	bp = hP
	goto K
L:
	if bn != 0 {
		bs = bH
		dq = dd
		iE = bn
		bR = a9
		cm = bo
		cn = a6
		co = a7
		cp = bp
		af = a8
		goto ah
	}
	hQ = H + 44
	if bH != 0 {
		goto dh
	}
	hR = 2
di:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	mY = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cg = mY - 6
	bI = hQ
	goto M
dh:
	hR = bH
	goto di
N:
	switch cg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 20, 35, 39, 57, 63, 65, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118, 122:
		df = cg
		dg = bn
		goto R
	default:
		fo = cg
		fp = bn
		goto V
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	}
	ch = b + 272
	goto O
P:
	m.StepsLeft = c - 1
	m1 = Fn12205(m, H, ch, 0)
	a = m.M
	c = m.StepsLeft
	hS = 1
	m2 = m.G1
	if m2 == hS {
		f = H
		g = ch
		h = bI
		i = bn
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = hS
		goto a
	}
	fn = m1
	goto Q
S:
	m.StepsLeft = c - 1
	Fn12007(m, H)
	a = m.M
	c = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		f = H
		g = df
		h = bI
		i = dg
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 2
		goto a
	}
	goto T
W:
	fq = 0
	m8 = m.G1
	if m8 == 2 {
		goto dj
	}
	ap = H
	fr = 69
	ci = 124
	fs = 275
	ft = fq
	hT = fq
dk:
	nj = m.G1
	if nj == 2 {
		goto dl
	}
	fu = fq
dm:
	nq = m.G1
	if nq == 0 {
		goto dn
	}
	fv = fr
	cj = hT
do:
	nr = m.G1
	if nr|fv == 0 {
		goto dp
	}
	fw = fv
dq:
	ns = m.G1
	hW = 0
	if base.B2i32(ns == hW)|base.B2i32(fu == hW) != 0 {
		goto dr
	}
ds:
	nu = m.G1
	if nu == 0 {
		goto e
	}
	hX = fw
dt:
	nv = m.G1
	if nv == 0 {
		goto du
	}
	fx = hX
	fy = ci
	fz = ft
	fA = cj
dv:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(fu == 1) != 0 {
		goto dw
	}
dx:
	nz = m.G1
	if nz == 0 {
		goto dy
	}
e:
	nJ = m.G1
	if nJ == 1 {
		f = H
		g = fo
		h = bI
		i = fp
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 3
		goto a
	}
	goto X
dj:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 24
	nc = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	ap = nd
	fr = ne
	ci = nf
	fs = ng
	ft = ni
	hT = nh
	goto dk
k:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = h4
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fs
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = h3
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = h2
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 24
	goto e
dl:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	fu = np
	goto dm
dn:
	hU = *(*int32)(unsafe.Add(a, uint32(ap+196)))
	fv = base.B2i32(hU == fr)
	cj = hU
	goto do
dp:
	hV = base.B2i32(ci != cj)
	if ci != cj {
		hX = hV
		goto dt
	}
	fw = hV
	goto dq
dr:
	m.StepsLeft = c - 1
	Fn12007(m, ap)
	a = m.M
	c = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		h0 = fw
		h1 = ci
		h2 = ft
		h3 = cj
		h4 = 0
		goto k
	}
	goto ds
du:
	hY = *(*int32)(unsafe.Add(a, uint32(ap+192)))
	nw = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	fx = hY
	fy = ap + 4
	fz = hY - nw
	fA = ap + 276
	goto dv
dw:
	m.StepsLeft = c - 1
	Fn11702(m, fy, fA, fz, 0, fs)
	a = m.M
	c = m.StepsLeft
	hZ = 1
	ny = m.G1
	if ny == hZ {
		h0 = fx
		h1 = fy
		h2 = fz
		h3 = fA
		h4 = hZ
		goto k
	}
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(ap+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+188))) = fx
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 27899720
	h7 = H + 28
	nL = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = nL + 1
	*(*int32)(unsafe.Add(a, uint32(h7))) = h8
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mh
	h9 = H + 192
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = H + 188
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ia - ic
	id = *(*int32)(unsafe.Add(a, uint32(H+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ic - id
	nM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = nM - fB
	ie = fB - id
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ia - fB
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ie
	nN = *(*int32)(unsafe.Add(a, uint32(H)))
	wh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wk
	dh = h8
	di = ib
	dj = nN
	bL = h9
	bM = b + 240
	bN = b + 232
	bO = b + 216
	dk = b + 208
	bP = b + 224
	goto Z
aa:
	ig = 2
	fC = 0
	nP = m.G1
	if nP == ig {
		goto dz
	}
	dl = dj
	fD = dh
	fE = ig
	fF = bM
	fG = bN
	fH = bP
	fI = bO
	fJ = dk
	ih = fC
dA:
	n3 = m.G1
	if n3 == 2 {
		goto dB
	}
	ii = fC
dC:
	oa = m.G1
	if oa == 0 {
		goto dD
	}
	bq = ih
	ik = fC
dE:
	ob = m.G1
	if ob == 0 {
		goto dF
	}
dG:
	od = m.G1
	in = 0
	if base.B2i32(od == in)|base.B2i32(ii == in) != 0 {
		goto dH
	}
	io = bq
dI:
	aq = io
dJ:
	og = m.G1
	if og == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	or = m.G1
	if or == 1 {
		f = H
		g = dh
		h = di
		i = dj
		j = bL
		k = bM
		l = bN
		n = bO
		o = dk
		p = bP
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 4
		goto a
	}
	bQ = ip
	goto ab
dz:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 36
	nT = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(ax)))
	nV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	n1 = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	n2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dl = nU
	fD = n2
	fE = nV
	fF = nW
	fG = nX
	fH = nY
	fI = nZ
	fJ = n0
	ih = n1
	goto dA
dL:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = 0
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dl
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = fG
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = fH
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = fI
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = fJ
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = bq
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 36
	ip = 0
	goto l
dB:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	ii = n9
	goto dC
dD:
	ij = *(*int32)(unsafe.Add(a, uint32(dl)))
	bq = ij
	ik = base.B2i32(ij == 0)
	goto dE
dF:
	if ik != 0 {
		goto m
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	fK = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	il = oc - fK
	im = bq + fK
	dm = (-12 - im) & 3
	if uint32(il) < uint32(dm) {
		goto m
	}
	if !(uint32(il-dm) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bq+8))) = dm + fK + 48
		aq = dm + (im + 12)
		goto dJ
	}
m:
	goto dG
dH:
	m.StepsLeft = c - 1
	oe = Fn11636(m, dl, 48, 4)
	a = m.M
	c = m.StepsLeft
	of = m.G1
	if of == 1 {
		goto dL
	}
	io = oe
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(fE)
	oh = 144
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(oh)
	wl = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = wp
	ip = aq
	goto l
ac:
	ot = *(*int32)(unsafe.Add(a, uint32(di)))
	ou = *(*int32)(unsafe.Add(a, uint32(bL)))
	dn = ot
	ck = ou
	br = bQ + 40
	goto ad
ae:
	iq = 0
	ow = m.G1
	if ow == 2 {
		goto dM
	}
	do = br
	cl = dn
	dp = ck
dN:
	oE = m.G1
	if oE == 2 {
		goto dO
	}
	ir = iq
dP:
	oL = m.G1
	oM = m.G1
	if oM != 0 {
		goto dQ
	}
	is = base.B2i32(uint32(cl) <= uint32(dp))
dR:
	if base.B2i32(oL == 0)&is == 0 {
		goto dS
	}
dT:
	oQ = m.G1
	if oQ == 0 {
		goto dU
	}
n:
	o0 = m.G1
	if o0 == 1 {
		f = H
		g = dn
		h = ck
		i = bQ
		j = bL
		k = bM
		l = bN
		n = bO
		o = br
		p = bP
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 5
		goto a
	}
	goto af
dM:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 12
	oA = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(fL)))
	oC = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	do = oB
	cl = oC
	dp = oD
	goto dN
dV:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = 0
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = do
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = dp
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	goto n
dO:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	ir = oK
	goto dP
dQ:
	is = iq
	goto dR
dS:
	oN = m.G1
	it = 0
	if base.B2i32(oN == it)|base.B2i32(ir == it) != 0 {
		goto dW
	}
dX:
	oP = m.G1
	if oP == 0 {
		goto dY
	}
	goto dT
dW:
	m.StepsLeft = c - 1
	Fn12610(m, 25283726, 25299198, 10, 25183221)
	a = m.M
	c = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		goto dV
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(do))) = cl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dp - cl
	goto n
ag:
	iu = *(*int32)(unsafe.Add(a, uint32(H+456)))
	if iu != 0 {
		goto dZ
	}
	iw = 0
	ix = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if ix == iw {
		goto d0
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(br)))
	fN = o3
	fO = ix - 1
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iy = int32(*(*int8)(unsafe.Add(a, uint32(fN))))
	iz = 0
	if iy < iz {
		goto d2
	}
	iA = 1
	if fO != 0 {
		fN = fN + iA
		fO = fO - iA
		goto d1
	}
d2:
	iB = base.B2i32(iz <= iy)
d3:
	if iB != 0 {
		goto d4
	}
	iC = iw
d5:
	fP = iC
o:
	fQ = bQ + 2
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	iD = fP | o4
	*(*uint16)(unsafe.Add(a, uint32(fQ))) = uint16(iD)
	aO = iD
	aP = fQ
	aQ = ck
	aw = bQ
	aR = bL
	aS = bM
	aT = bN
	aU = bO
	aV = br
	aW = bP
	aX = L
	aY = N
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
dZ:
	if iu == 27891536 {
		fP = 4
		goto o
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(H+336)))
	if o2 == 27891548 {
		goto d6
	}
	iv = 0
d7:
	fP = iv
	goto o
d6:
	iv = 8
	goto d7
d0:
	iB = 1
	goto d3
d4:
	iC = 16
	goto d5
ai:
	dr = iE
	goto aj
ak:
	if dr != 0 {
		d = H
		X = bs
		kt = dq
		ku = dr
		gG = bR
		cN = cm
		gH = cn
		gI = co
		P = cp
		cO = af
		gJ = L
		cP = N
		goto b1
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cq = base.B2i32(o7 != 155)
	goto al
am:
	if cq != 0 {
		J = H
		ba = bs
		f5 = dq
		iZ = cq
		f6 = bR
		cx = cm
		bb = cn
		bc = co
		bd = cp
		goto au
	}
	iF = 0
	iG = base.B2i32(bs == iF)
	if iG == iF {
		goto d8
	}
	iI = iG
d9:
	fR = iI
	goto an
d8:
	iH = H + 44
	*(*int32)(unsafe.Add(a, uint32(iH))) = bs
	iI = iH
	goto d9
ao:
	m.StepsLeft = c - 1
	Fn12007(m, H)
	a = m.M
	c = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		f = H
		g = bs
		h = fR
		i = cq
		j = bR
		k = cm
		l = cn
		n = co
		o = cp
		p = af
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 6
		goto a
	}
	goto ap
aq:
	iJ = *(*int32)(unsafe.Add(a, uint32(H+188)))
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 27899720
	iL = H + 28
	pc = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = pc + 1
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	fS = *(*int32)(unsafe.Add(a, uint32(H+192)))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fS - fT
	iN = *(*int32)(unsafe.Add(a, uint32(H+172)))
	fU = fT - iN
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fU
	pd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = pd - fT
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iK
	iO = iJ - iN
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fS - iJ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iO
	pe = *(*int32)(unsafe.Add(a, uint32(H)))
	wq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = wu
	cr = pe
	cs = b + 40
	ct = b + 32
	ds = b + 24
	cu = iM
	cv = b + 16
	cw = b + 8
	dt = fU
	du = fS
	goto ar
as:
	iP = 2
	fV = 0
	pg = m.G1
	if pg == iP {
		goto ea
	}
	dv = cr
	fW = cu
	fX = iP
	fY = cs
	fZ = ct
	f0 = ds
	f1 = cv
	f2 = cw
	iQ = fV
eb:
	pu = m.G1
	if pu == 2 {
		goto ec
	}
	iR = fV
ed:
	pB = m.G1
	if pB == 0 {
		goto ee
	}
	bt = iQ
	iT = fV
ef:
	pC = m.G1
	if pC == 0 {
		goto eg
	}
eh:
	pE = m.G1
	iW = 0
	if base.B2i32(pE == iW)|base.B2i32(iR == iW) != 0 {
		goto ei
	}
	iX = bt
ej:
	ar = iX
ek:
	pH = m.G1
	if pH == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pS = m.G1
	if pS == 1 {
		f = cr
		g = cs
		h = ct
		i = ds
		j = cu
		k = cv
		l = cw
		n = dt
		o = du
		p = af
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 7
		goto a
	}
	f4 = iY
	goto at
ea:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 36
	pk = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = *(*int32)(unsafe.Add(a, uint32(az)))
	pm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pn = *(*int32)(unsafe.Add(a, uint32(az)+12))
	po = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pp = *(*int32)(unsafe.Add(a, uint32(az)+20))
	pq = *(*int32)(unsafe.Add(a, uint32(az)+24))
	pr = *(*int32)(unsafe.Add(a, uint32(az)+28))
	ps = *(*int32)(unsafe.Add(a, uint32(az)+32))
	pt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dv = pl
	fW = pt
	fX = pm
	fY = pn
	fZ = po
	f0 = pp
	f1 = pq
	f2 = pr
	iQ = ps
	goto eb
em:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = f0
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = f1
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = f2
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bt
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 36
	iY = 0
	goto p
ec:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 4
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	iR = pA
	goto ed
ee:
	iS = *(*int32)(unsafe.Add(a, uint32(dv)))
	bt = iS
	iT = base.B2i32(iS == 0)
	goto ef
eg:
	if iT != 0 {
		goto q
	}
	pD = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	iU = pD - f3
	iV = bt + f3
	dw = (-12 - iV) & 3
	if uint32(iU) < uint32(dw) {
		goto q
	}
	if !(uint32(iU-dw) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bt+8))) = dw + f3 + 48
		ar = dw + (iV + 12)
		goto ek
	}
q:
	goto eh
ei:
	m.StepsLeft = c - 1
	pF = Fn11636(m, dv, 48, 4)
	a = m.M
	c = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto em
	}
	iX = pF
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fW
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(fX)
	pI = 144
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(pI)
	wv = *(*int64)(unsafe.Add(a, uint32(f2)))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(fY)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = wz
	iY = ar
	goto p
av:
	i0 = f5 + 1
	dx = i0 & 65535
	bS = i0
	goto aw
ax:
	m.StepsLeft = c - 1
	pW = Fn12128(m, J, dx)
	a = m.M
	c = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		f = J
		g = ba
		h = dx
		i = bS
		j = f6
		k = cx
		l = bb
		n = bc
		o = bd
		p = af
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 8
		goto a
	}
	V = pW
	goto ay
az:
	dy = dx
	goto aA
aB:
	if dy != 0 {
		jN = J
		jO = ba
		jP = dy
		jQ = bS
		jR = V
		jS = cx
		jT = bb
		jU = bc
		jV = bd
		jW = af
		jX = L
		jY = N
		goto bc
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	dz = base.B2i32(p0 != 142)
	goto aC
aD:
	if dz != 0 {
		ah = J
		be = ba
		gi = dz
		bf = bS
		ai = V
		gj = cx
		bg = bb
		gk = bc
		bh = bd
		bi = af
		bj = L
		bk = N
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J+196)))
	i1 = base.B2i32(bT == 155)
	if i1 == 0 {
		goto en
	}
	i3 = i1
eo:
	i4 = 0
	i5 = base.B2i32(ba == i4)
	if i5 == i4 {
		goto ep
	}
	i7 = i5
eq:
	dA = base.B2i32(bT != 155)
	dB = bT
	f7 = i7
	dC = i3
	goto aE
en:
	i2 = base.B2i32(bT != 1)
	if bT != 1 {
		ah = J
		be = ba
		gi = bT
		bf = bS
		ai = V
		gj = i2
		bg = bb
		gk = bc
		bh = bd
		bi = af
		bj = L
		bk = N
		goto f
	}
	i3 = i2
	goto eo
ep:
	i6 = J + 44
	*(*int32)(unsafe.Add(a, uint32(i6))) = ba
	i7 = i6
	goto eq
aF:
	i8 = p2
	goto aG
aH:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(e == 9) != 0 {
		goto er
	}
es:
	p5 = m.G1
	if p5 == 0 {
		goto et
	}
	goto aI
er:
	m.StepsLeft = c - 1
	Fn12007(m, J)
	a = m.M
	c = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		f = J
		g = dA
		h = dB
		i = f7
		j = V
		k = dC
		l = bb
		n = bc
		o = bd
		p = af
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 9
		goto a
	}
	goto es
et:
	i9 = J + 188
	p6 = *(*int32)(unsafe.Add(a, uint32(i9)))
	jd = i9
	je = dB
	dH = p6
	jf = dC
	goto aP
aJ:
	ja = *(*int32)(unsafe.Add(a, uint32(J+192)))
	p8 = *(*int32)(unsafe.Add(a, uint32(J+172)))
	dD = J + 4
	dE = J + 276
	dF = ja
	dG = ja - p8
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn11702(m, dD, dE, dG, 0, 277)
	a = m.M
	c = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		f = J
		g = dD
		h = dE
		i = dF
		j = V
		k = dG
		l = bb
		n = bc
		o = bd
		p = af
		q = L
		r = N
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(J+184))) = 0
	jb = J + 188
	*(*int32)(unsafe.Add(a, uint32(jb))) = dF
	jc = jb
	goto aO
aQ:
	jg = J + 28
	qd = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = qd + 1
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	qe = *(*int32)(unsafe.Add(a, uint32(b)+280))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = qe - f8
	ji = J + 172
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = f8 - jj
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(J+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jl - f8
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jl - dH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dH - jj
	qf = *(*int32)(unsafe.Add(a, uint32(J)))
	wA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wB
	jm = V + 24
	wC = *(*int64)(unsafe.Add(a, uint32(jm)))
	wD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wC
	jn = V + 40
	wE = *(*int64)(unsafe.Add(a, uint32(jn)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wE
	dI = jm
	dJ = ji
	dK = qf
	dL = b + 80
	bU = b + 72
	bV = jn
	bW = jh
	bX = b - -64
	bY = b + 56
	bZ = b + 48
	goto aR
aS:
	jo = 2
	f9 = 0
	qh = m.G1
	if qh == jo {
		goto eu
	}
	dM = dK
	ga = bW
	gb = jo
	gc = dL
	gd = bU
	ge = bX
	gf = bY
	gg = bZ
	jp = f9
ev:
	qv = m.G1
	if qv == 2 {
		goto ew
	}
	jq = f9
ex:
	qC = m.G1
	if qC == 0 {
		goto ey
	}
	bu = jp
	js = f9
ez:
	qD = m.G1
	if qD == 0 {
		goto eA
	}
eB:
	qF = m.G1
	jv = 0
	if base.B2i32(qF == jv)|base.B2i32(jq == jv) != 0 {
		goto eC
	}
	jw = bu
eD:
	as = jw
eE:
	qI = m.G1
	if qI == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qT = m.G1
	if qT == 1 {
		f = J
		g = dI
		h = dJ
		i = dK
		j = V
		k = dL
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 11
		goto a
	}
	cy = jx
	goto aT
eu:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 36
	ql = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(aB)))
	qn = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	qs = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	qt = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	qu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dM = qm
	ga = qu
	gb = qn
	gc = qo
	gd = qp
	ge = qq
	gf = qr
	gg = qs
	jp = qt
	goto ev
eG:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = 0
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = ge
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = gf
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = gg
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = bu
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 36
	jx = 0
	goto r
ew:
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy - 4
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	jq = qB
	goto ex
ey:
	jr = *(*int32)(unsafe.Add(a, uint32(dM)))
	bu = jr
	js = base.B2i32(jr == 0)
	goto ez
eA:
	if js != 0 {
		goto s
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	gh = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	jt = qE - gh
	ju = bu + gh
	dN = (-12 - ju) & 3
	if uint32(jt) < uint32(dN) {
		goto s
	}
	if !(uint32(jt-dN) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bu+8))) = dN + gh + 48
		as = dN + (ju + 12)
		goto eE
	}
s:
	goto eB
eC:
	m.StepsLeft = c - 1
	qG = Fn11636(m, dM, 48, 4)
	a = m.M
	c = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto eG
	}
	jw = qG
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ga
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(gb)
	qJ = 144
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(qJ)
	wF = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(gd)))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wJ
	jx = as
	goto r
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 69
	qV = *(*int32)(unsafe.Add(a, uint32(dI)))
	qW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	jy = qV + qW
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jy
	jz = 28
	qX = *(*int32)(unsafe.Add(a, uint32(V+jz)))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qX + jy
	jA = 27891560
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	if jB&4 != 0 {
		goto eH
	}
	jC = jA & (jB << (uint(jz) % 32) >> 31)
eI:
	b0 = cy + 2
	cz = jC
	cA = b + 256
	dO = jA
	goto aV
eH:
	jC = 27891536
	goto eI
aW:
	jD = 1
	m.StepsLeft = c - 1
	qZ = Fn12183(m, J, cz, cA, bV, jD)
	a = m.M
	c = m.StepsLeft
	q0 = m.G1
	if q0 == jD {
		f = J
		g = b0
		h = cz
		i = cy
		j = cA
		k = dO
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 12
		goto a
	}
	dP = qZ
	goto aX
aY:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	q3 = q2 | dP
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(q3)
	aO = dP
	aP = b0
	aQ = cz
	aw = cy
	aR = cA
	aS = dO
	aT = bU
	aU = bV
	aV = bW
	aW = bX
	aX = bY
	aY = bZ
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
aZ:
	mi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mi
	jE = 1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+486))))
	gl = 0
	cB = base.B2i32(q5 != jE)
	cC = jE
	goto a0
a1:
	if cB != 0 {
		cD = gl
		jJ = cB
		b1 = cC
		goto a7
	}
	dQ = b + 264
	goto a2
a3:
	m.StepsLeft = c - 1
	q8 = Fn12181(m, ah, ai, dQ)
	a = m.M
	c = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		f = ah
		g = be
		h = dQ
		i = bf
		j = ai
		k = cB
		l = bg
		n = cC
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 13
		goto a
	}
	gm = q8
	goto a4
a5:
	if gm == 2 {
		goto eJ
	}
eK:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jF = base.B2i32(dR == -1)
	if dR == -1 {
		e1 = ah
		e2 = be
		e3 = dR
		e4 = bf
		e5 = ai
		e6 = jF
		e7 = bg
		e8 = cC
		e9 = bh
		fa = bi
		fb = bj
		fc = bk
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	rc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jG = rc
	jH = jF
	jI = dR + 1
	goto a6
eJ:
	rb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(rb)
	goto eK
a8:
	jK = 0
	jL = base.B2i32(cD&31 == jK)
	if jL != jK {
		cE = ah + 156
		cF = b + 256
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b1
	jM = cD + 4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jM
	I = ah
	aD = be
	gn = jM
	dS = bf
	gp = ai
	gq = jL
	gr = bg
	gs = b1
	R = bh
	gt = bi
	gu = bj
	gv = bk
	goto g
ba:
	m.StepsLeft = c - 1
	Fn11744(m, cE, cF, ai)
	a = m.M
	c = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		f = ah
		g = be
		h = cE
		i = bf
		j = ai
		k = cF
		l = bg
		n = b1
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 14
		goto a
	}
	goto bb
bd:
	mj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mj
	goto be
bf:
	bv = I + 196
	aE = b + 264
	S = dS & 65535
	T = I + 156
	U = I + 486
	goto bg
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	rk = base.B2i32(bx == 1)
	if bx == 1 {
		bm = bx
		cJ = rk
		aj = bw
		ak = bl
		goto i
	}
	jZ = base.B2i32(bx == 155)
	if bx == 155 {
		bm = bx
		cJ = jZ
		aj = bw
		ak = bl
		goto i
	}
	gw = bx
	gx = jZ
	goto bi
bj:
	m.StepsLeft = c - 1
	rm = Fn12128(m, I, S)
	a = m.M
	c = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		f = I
		g = aD
		h = bv
		i = gw
		j = gx
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 15
		goto a
	}
	ag = rm
	goto bk
bl:
	rp = base.B2i32(ag == 0)
	if ag == 0 {
		dT = ag
		dU = rp
		goto c
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cG = base.B2i32(rq != 1)
	goto bm
bn:
	j0 = rr
	goto bo
bp:
	m.StepsLeft = c - 1
	rt = Fn12181(m, I, ag, aE)
	a = m.M
	c = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cG
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 16
		goto a
	}
	dV = rt
	goto bq
br:
	j1 = base.B2i32(dV != 2)
	if dV != 2 {
		dW = j1
		goto h
	}
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(rw)
	j2 = j1
	goto bs
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH == -1 {
		e1 = I
		e2 = aD
		e3 = bv
		e4 = ag
		e5 = dW
		e6 = aE
		e7 = cH
		e8 = S
		e9 = R
		fa = T
		fb = U
		fc = bl
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	j3 = 0
	gy = base.B2i32(dX&31 == j3)
	if gy != j3 {
		cI = b + 256
		dY = cH
		dZ = gy
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX + 4
	j4 = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = j4
	dT = j4
	dU = dX
	bw = cH
	bl = gy
	goto c
bv:
	m.StepsLeft = c - 1
	Fn11744(m, T, cI, ag)
	a = m.M
	c = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cI
		k = aE
		l = dY
		n = S
		o = R
		p = T
		q = U
		r = dZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 17
		goto a
	}
	goto bw
bx:
	j5 = 0
	j6 = base.B2i32(aD == j5)
	if j6 == j5 {
		goto eL
	}
	j8 = j6
eM:
	d0 = base.B2i32(bm == 155)
	d1 = j8
	goto by
eL:
	j7 = I + 44
	*(*int32)(unsafe.Add(a, uint32(j7))) = aD
	j8 = j7
	goto eM
bz:
	if d0 != 0 {
		d5 = d0
		d6 = d1
		d7 = bm
		d8 = cJ
		d9 = aE
		goto bI
	}
	rD = base.B2i32(bm != 1)
	if bm != 1 {
		kc = rD
		kd = d1
		ke = bm
		kf = cJ
		gA = aE
		goto bM
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	rE = *(*int32)(unsafe.Add(a, uint32(I+172)))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+280))
	d2 = I + 4
	d3 = I + 276
	cK = ka - j9
	by = j9 - rE
	b2 = ka
	goto bA
bB:
	m.StepsLeft = c - 1
	Fn11702(m, d2, d3, by, cK, 277)
	a = m.M
	c = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		f = I
		g = d2
		h = d3
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 18
		goto a
	}
	goto bC
bD:
	b3 = b + 272
	b4 = b + 256
	goto bE
bF:
	kb = 0
	m.StepsLeft = c - 1
	rJ = Fn12184(m, I, b3, kb, b4, kb)
	a = m.M
	c = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		f = I
		g = b3
		h = b4
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 19
		goto a
	}
	d4 = rJ
	goto bG
bH:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if gz != 0 {
		kq = gz
		kr = b3
		gC = b4
		eh = d4
		gD = by
		gE = b2
		goto bZ
	}
	aO = gz
	aP = b3
	aQ = b4
	aw = d4
	aR = by
	aS = b2
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
bJ:
	m.StepsLeft = c - 1
	Fn12007(m, I)
	a = m.M
	c = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		f = I
		g = d5
		h = d6
		i = d7
		j = d8
		k = d9
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 20
		goto a
	}
	goto bK
bN:
	kg = *(*int32)(unsafe.Add(a, uint32(I+192)))
	rQ = *(*int32)(unsafe.Add(a, uint32(I+172)))
	ea = I + 4
	eb = I + 276
	ec = kg
	ed = kg - rQ
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn11702(m, ea, eb, ed, 0, 277)
	a = m.M
	c = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		f = I
		g = ea
		h = eb
		i = ec
		j = ed
		k = gA
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 21
		goto a
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(I+184))) = 0
	kh = I + 188
	*(*int32)(unsafe.Add(a, uint32(kh))) = ec
	ki = kh
	goto bS
bT:
	km = b + 272
	cL = km
	cM = km
	eg = b + 256
	goto bU
bV:
	m.StepsLeft = c - 1
	rW = Fn12184(m, I, cL, cM, eg, R)
	a = m.M
	c = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		f = I
		g = cL
		h = cM
		i = eg
		j = ee
		k = ef
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 22
		goto a
	}
	gB = rW
	goto bW
bX:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	ko = base.B2i32(kn != 1)
	if kn != 1 {
		aO = ko
		aP = cL
		aQ = cM
		aw = gB
		aR = ee
		aS = ef
		aT = aj
		aU = S
		aV = R
		aW = T
		aX = U
		aY = ak
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	kp = ko
	goto bY
b0:
	gF = eh + 2
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(gF))))
	ks = r0 & 65533
	*(*uint16)(unsafe.Add(a, uint32(gF))) = uint16(ks)
	aO = gF
	aP = ks
	aQ = gC
	aw = eh
	aR = gD
	aS = gE
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
b2:
	kv = d + 196
	r2 = *(*int32)(unsafe.Add(a, uint32(kv)))
	cQ = kv
	ei = base.B2i32(r2 != 154)
	goto b3
b4:
	if ei != 0 {
		g6 = X
		lp = cQ
		lq = ei
		g7 = gG
		g8 = cN
		g9 = gH
		ha = gI
		hb = cO
		hc = gJ
		hd = cP
		he = A
		hf = B
		hg = C
		hh = D
		hi = E
		hj = F
		hk = G
		goto cK
	}
	kw = d + 416
	wK = *(*int64)(unsafe.Add(a, uint32(kw)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wK
	kx = d + 200
	r4 = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = d + 204
	r5 = *(*int32)(unsafe.Add(a, uint32(ky)))
	cR = r5
	b5 = r4
	bz = ky
	bA = kw
	bB = kx
	goto b5
b6:
	m.StepsLeft = c - 1
	Fn12007(m, d)
	a = m.M
	c = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		f = d
		g = X
		h = cQ
		i = cR
		j = b5
		k = cN
		l = bz
		n = bA
		o = P
		p = cO
		q = bB
		r = cP
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 23
		goto a
	}
	goto b7
b8:
	kz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	r9 = base.B2i32(kz != 154)
	if kz != 154 {
		eB = X
		lw = r9
		bE = cR
		bF = b5
		eC = cN
		eD = bz
		c4 = bA
		eE = cO
		c5 = bB
		b8 = cP
		b9 = A
		ca = B
		cb = C
		cc = D
		cd = E
		ce = F
		cf = G
		goto cR
	}
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	gK = d + 28
	sa = *(*int32)(unsafe.Add(a, uint32(gK)))
	kA = 1
	kB = sa + kA
	*(*int32)(unsafe.Add(a, uint32(gK))) = kB
	kC = cR - b5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kC
	kD = d + 172
	sb = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = b5 - sb
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kC
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	kF = d + 477
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	sc = *(*int32)(unsafe.Add(a, uint32(d)))
	wL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dc
	wM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	wN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wN
	if kG == kA {
		goto eN
	}
	kH = 0
eO:
	if kG == 255 {
		goto eP
	}
	kI = kH
eQ:
	b6 = gK
	ej = kI
	cS = kF
	cT = kB
	cU = kD
	W = d + 156
	Y = sc
	Z = b + 248
	aa = b + 160
	ab = b + 152
	ac = b + 144
	ad = b + 136
	ae = b + 128
	goto b9
eN:
	kH = 18
	goto eO
eP:
	kI = 32
	goto eQ
ca:
	gL = 0
	se = m.G1
	if se == 2 {
		goto eR
	}
	ek = Y
	gM = cT
	gN = ej
	gO = aa
	gP = ab
	gQ = ac
	gR = ad
	gS = ae
	kJ = gL
eS:
	ss = m.G1
	if ss == 2 {
		goto eT
	}
	kK = gL
eU:
	sz = m.G1
	if sz == 0 {
		goto eV
	}
	bC = kJ
	kM = gL
eW:
	sA = m.G1
	if sA == 0 {
		goto eX
	}
eY:
	sC = m.G1
	kP = 0
	if base.B2i32(sC == kP)|base.B2i32(kK == kP) != 0 {
		goto eZ
	}
	kQ = bC
e0:
	at = kQ
e1:
	sF = m.G1
	if sF == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sQ = m.G1
	if sQ == 1 {
		f = d
		g = X
		h = b6
		i = ej
		j = cS
		k = cT
		l = bz
		n = bA
		o = P
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 24
		goto a
	}
	em = kR
	goto cb
eR:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 36
	si = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(aF)))
	sk = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	sl = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	sn = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	so = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	sp = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	sq = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	sr = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ek = sj
	gM = sr
	gN = sk
	gO = sl
	gP = sm
	gQ = sn
	gR = so
	gS = sp
	kJ = sq
	goto eS
e3:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = 0
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = gP
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = gS
	*(*int32)(unsafe.Add(a, uint32(aG)+32)) = bC
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 36
	kR = 0
	goto t
eT:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 4
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	kK = sy
	goto eU
eV:
	kL = *(*int32)(unsafe.Add(a, uint32(ek)))
	bC = kL
	kM = base.B2i32(kL == 0)
	goto eW
eX:
	if kM != 0 {
		goto u
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	kN = sB - gT
	kO = bC + gT
	el = (-12 - kO) & 3
	if uint32(kN) < uint32(el) {
		goto u
	}
	if !(uint32(kN-el) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bC+8))) = el + gT + 48
		at = el + (kO + 12)
		goto e1
	}
u:
	goto eY
eZ:
	m.StepsLeft = c - 1
	sD = Fn11636(m, ek, 48, 4)
	a = m.M
	c = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		goto e3
	}
	kQ = sD
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gM
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(gN)
	sG = 142
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(sG)
	wO = *(*int64)(unsafe.Add(a, uint32(gS)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(gP)))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(gO)))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = wS
	kR = at
	goto t
cc:
	m.StepsLeft = c - 1
	Fn11744(m, W, Z, em)
	a = m.M
	c = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		f = d
		g = X
		h = b6
		i = em
		j = cS
		k = cT
		l = bz
		n = bA
		o = P
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 25
		goto a
	}
	goto cd
ce:
	sU = *(*int32)(unsafe.Add(a, uint32(b6)))
	kS = 1
	kT = sU + kS
	*(*int32)(unsafe.Add(a, uint32(b6))) = kT
	sV = *(*int32)(unsafe.Add(a, uint32(bz)))
	kU = *(*int32)(unsafe.Add(a, uint32(bB)))
	kV = sV - kU
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kV
	sW = *(*int32)(unsafe.Add(a, uint32(cU)))
	kW = kU - sW
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kW
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fk
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	sX = *(*int32)(unsafe.Add(a, uint32(d)))
	wT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	wU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	wV = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wV
	if kX == kS {
		goto e4
	}
	kY = 0
e5:
	if kX == 255 {
		goto e6
	}
	kZ = kY
e7:
	en = kZ
	cV = b + 120
	eo = sX
	cW = kT
	al = b + 112
	am = b + 96
	an = b + 104
	ao = b + 88
	goto cf
e4:
	kY = 18
	goto e5
e6:
	kZ = 32
	goto e7
cg:
	gU = 0
	sZ = m.G1
	if sZ == 2 {
		goto e8
	}
	ep = eo
	gV = cW
	gW = en
	gX = cV
	gY = al
	gZ = an
	g0 = am
	g1 = ao
	k0 = gU
e9:
	td = m.G1
	if td == 2 {
		goto fa
	}
	k1 = gU
fb:
	tk = m.G1
	if tk == 0 {
		goto fc
	}
	bD = k0
	k3 = gU
fd:
	tl = m.G1
	if tl == 0 {
		goto fe
	}
ff:
	tn = m.G1
	k6 = 0
	if base.B2i32(tn == k6)|base.B2i32(k1 == k6) != 0 {
		goto fg
	}
	k7 = bD
fh:
	au = k7
fi:
	tq = m.G1
	if tq == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	tB = m.G1
	if tB == 1 {
		f = d
		g = X
		h = en
		i = cV
		j = eo
		k = cW
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 26
		goto a
	}
	aJ = k8
	goto ch
e8:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 36
	s3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s5 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	s6 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	ta = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	tb = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	tc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ep = s4
	gV = tc
	gW = s5
	gX = s6
	gY = s7
	gZ = s8
	g0 = s9
	g1 = ta
	k0 = tb
	goto e9
fk:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = 0
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = gZ
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = g0
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = g1
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = bD
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 36
	k8 = 0
	goto v
fa:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 4
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	k1 = tj
	goto fb
fc:
	k2 = *(*int32)(unsafe.Add(a, uint32(ep)))
	bD = k2
	k3 = base.B2i32(k2 == 0)
	goto fd
fe:
	if k3 != 0 {
		goto w
	}
	tm = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	k4 = tm - g2
	k5 = bD + g2
	eq = (-12 - k5) & 3
	if uint32(k4) < uint32(eq) {
		goto w
	}
	if !(uint32(k4-eq) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bD+8))) = eq + g2 + 48
		au = eq + (k5 + 12)
		goto fi
	}
w:
	goto ff
fg:
	m.StepsLeft = c - 1
	to = Fn11636(m, ep, 48, 4)
	a = m.M
	c = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		goto fk
	}
	k7 = to
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = gV
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(gW)
	tr = 142
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(tr)
	wW = *(*int64)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(g0)))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = w0
	k8 = au
	goto v
ci:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if g3 == -1 {
		e1 = d
		e2 = X
		e3 = g3
		e4 = cV
		e5 = aJ
		e6 = cW
		e7 = al
		e8 = am
		e9 = P
		fa = an
		fb = ao
		fc = W
		fd = Y
		fe = Z
		ff = aa
		fg = ab
		fh = ac
		fi = ad
		fj = ae
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	g4 = g3
	cX = k9
	aK = base.B2i32(k9&31 == 0)
	goto cj
ck:
	if aK != 0 {
		er = b + 248
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = aJ
	la = cX + 4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = la
	lb = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lb
	lc = lb
	cY = la
	goto co
cm:
	m.StepsLeft = c - 1
	Fn11744(m, W, er, aJ)
	a = m.M
	c = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		f = d
		g = X
		h = er
		i = cX
		j = aJ
		k = aK
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 27
		goto a
	}
	goto cn
cp:
	ld = 0
	le = base.B2i32(X == ld)
	if le == ld {
		goto fl
	}
	lg = le
fm:
	cZ = lg
	goto cq
fl:
	lf = d + 44
	*(*int32)(unsafe.Add(a, uint32(lf))) = X
	lg = lf
	goto fm
cr:
	m.StepsLeft = c - 1
	Fn12007(m, d)
	a = m.M
	c = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		f = d
		g = X
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 28
		goto a
	}
	goto cs
ct:
	tK = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c0 = base.B2i32(tK != 155)
	goto cu
cv:
	lh = tL
	goto cw
cx:
	tM = m.G1
	if base.B2i32(tM == 0)|base.B2i32(e == 29) != 0 {
		goto fn
	}
fo:
	tO = m.G1
	if tO == 0 {
		ll = c0
		lm = cZ
		ln = cY
		ew = aJ
		goto cF
	}
	goto cy
fn:
	m.StepsLeft = c - 1
	Fn12007(m, d)
	a = m.M
	c = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		f = d
		g = c0
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 29
		goto a
	}
	goto fo
cz:
	li = *(*int32)(unsafe.Add(a, uint32(d+192)))
	tQ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	es = d + 4
	et = d + 276
	eu = li
	ev = li - tQ
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn11702(m, es, et, ev, 0, 276)
	a = m.M
	c = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		f = d
		g = es
		h = et
		i = eu
		j = ev
		k = aK
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 30
		goto a
	}
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lj = d + 188
	*(*int32)(unsafe.Add(a, uint32(lj))) = eu
	lk = lj
	goto cE
cG:
	lo = b + 272
	c1 = lo
	c2 = lo
	ex = b + 248
	goto cH
cI:
	m.StepsLeft = c - 1
	tW = Fn12184(m, d, c1, c2, ex, P)
	a = m.M
	c = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		f = d
		g = c1
		h = c2
		i = ex
		j = ew
		k = aK
		l = al
		n = am
		o = P
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 31
		goto a
	}
	g5 = tW
	goto cJ
cL:
	t0 = *(*int32)(unsafe.Add(a, uint32(d+192)))
	ey = b + 288
	b7 = t0
	goto cM
cN:
	lr = 0
	t2 = m.G1
	if t2 == 2 {
		goto fp
	}
	ez = ey
	c3 = b7
	eA = b7
fq:
	ua = m.G1
	if ua == 2 {
		goto fr
	}
	ls = lr
fs:
	uh = m.G1
	ui = m.G1
	if ui != 0 {
		goto ft
	}
	lt = base.B2i32(uint32(c3) <= uint32(eA))
fu:
	if base.B2i32(uh == 0)&lt == 0 {
		goto fv
	}
fw:
	um = m.G1
	if um == 0 {
		goto fx
	}
x:
	uw = m.G1
	if uw == 1 {
		f = d
		g = g6
		h = ey
		i = b7
		j = g7
		k = g8
		l = g9
		n = ha
		o = P
		p = hb
		q = hc
		r = hd
		s = he
		t = hf
		u = hg
		v = hh
		w = hi
		x = hj
		y = hk
		z = 32
		goto a
	}
	goto cO
fp:
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 - 12
	t6 = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(t6)))
	t7 = *(*int32)(unsafe.Add(a, uint32(hl)))
	t8 = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	ez = t7
	c3 = t8
	eA = t9
	goto fq
fy:
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = 0
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 4
	us = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ez
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(hm)+8)) = eA
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv + 12
	goto x
fr:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 4
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	ls = ug
	goto fs
ft:
	lt = lr
	goto fu
fv:
	uj = m.G1
	lu = 0
	if base.B2i32(uj == lu)|base.B2i32(ls == lu) != 0 {
		goto fz
	}
fA:
	ul = m.G1
	if ul == 0 {
		goto fB
	}
	goto fw
fz:
	m.StepsLeft = c - 1
	Fn12610(m, 25283726, 25299198, 10, 25183221)
	a = m.M
	c = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		goto fy
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(ez))) = c3
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = eA - c3
	goto x
cP:
	lv = g7
	goto cQ
cS:
	if eB != 0 {
		goto fC
	}
fD:
	lx = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c6 = lx
	c7 = base.B2i32(lx == 155)
	goto cT
fC:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = eB
	goto fD
cU:
	if c7 != 0 {
		eG = c6
		eH = c7
		eI = eC
		eJ = eD
		eK = eE
		goto cZ
	}
	uA = base.B2i32(c6 != 1)
	if c6 != 1 {
		lA = uA
		lB = c7
		lC = eC
		lD = eD
		hn = eE
		goto c2
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uB = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	c8 = lz - ly
	c9 = d + 4
	da = d + 276
	db = ly - uB
	eF = lz
	goto cV
cW:
	m.StepsLeft = c - 1
	Fn11702(m, c9, da, db, c8, 276)
	a = m.M
	c = m.StepsLeft
	uD = m.G1
	if uD == 1 {
		f = d
		g = c8
		h = c9
		i = bE
		j = bF
		k = da
		l = db
		n = c4
		o = P
		p = eF
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 33
		goto a
	}
	goto cX
cY:
	ho = c8
	hp = c9
	hq = da
	hr = db
	aL = 0
	hs = eF
	goto j
c0:
	m.StepsLeft = c - 1
	Fn12007(m, d)
	a = m.M
	c = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		f = d
		g = eG
		h = eH
		i = bE
		j = bF
		k = eI
		l = eJ
		n = c4
		o = P
		p = eK
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 34
		goto a
	}
	goto c1
c3:
	lE = *(*int32)(unsafe.Add(a, uint32(d+192)))
	uJ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	eL = lE
	eM = d + 4
	eN = d + 276
	eO = lE - uJ
	goto c4
c5:
	m.StepsLeft = c - 1
	Fn11702(m, eM, eN, eO, 0, 276)
	a = m.M
	c = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		f = d
		g = eL
		h = eM
		i = bE
		j = bF
		k = eN
		l = eO
		n = c4
		o = P
		p = hn
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 35
		goto a
	}
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lF = d + 188
	*(*int32)(unsafe.Add(a, uint32(lF))) = eL
	lG = lF
	goto c8
c9:
	lH = *(*int32)(unsafe.Add(a, uint32(d+456)))
	if lH != 0 {
		goto fE
	}
	lJ = 0
	lK = *(*int32)(unsafe.Add(a, uint32(b+292)))
	if lK == lJ {
		goto fF
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b+288)))
	ht = uP
	hu = lK - 1
fG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lL = int32(*(*int8)(unsafe.Add(a, uint32(ht))))
	lM = 0
	if lL < lM {
		goto fH
	}
	lN = 1
	if hu != 0 {
		ht = ht + lN
		hu = hu - lN
		goto fG
	}
fH:
	lO = base.B2i32(lM <= lL)
fI:
	if lO != 0 {
		goto fJ
	}
	lP = lJ
fK:
	eP = lP
y:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eQ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lQ = hv - eQ
	if aL != 0 {
		goto fL
	}
	lR = bE
fM:
	lS = d + 28
	uR = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = uR + 1
	*(*int32)(unsafe.Add(a, uint32(lS))) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lR - hv
	uS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = uS - hv
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bE - bF
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bF - eQ
	uT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 0 {
		goto fN
	}
	uU = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lV = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	lW = uU - lV
	lX = lV - eQ
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lX
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w5
	eR = uT
	eS = eP | 2
	eT = b + 200
	eU = b + 192
	eV = b + 184
	eW = lT
	eX = b + 176
	hw = eQ
	eY = b + 168
	hx = eP
	goto da
fE:
	if lH == 27891536 {
		eP = 4
		goto y
	}
	uO = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if uO == 27891548 {
		goto fP
	}
	lI = 0
fQ:
	eP = lI
	goto y
fP:
	lI = 8
	goto fQ
fF:
	lO = 1
	goto fI
fJ:
	lP = 16
	goto fK
fL:
	uQ = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lR = uQ
	goto fM
fN:
	lU = 0
	lW = lU
	lX = lU
	goto fO
db:
	hy = 0
	uW = m.G1
	if uW == 2 {
		goto fR
	}
	eZ = eR
	hz = eW
	hA = eS
	hB = eT
	hC = eU
	hD = eV
	hE = eX
	hF = eY
	lY = hy
fS:
	va = m.G1
	if va == 2 {
		goto fT
	}
	lZ = hy
fU:
	vh = m.G1
	if vh == 0 {
		goto fV
	}
	bG = lY
	l4 = hy
fW:
	vi = m.G1
	if vi == 0 {
		goto fX
	}
fY:
	vk = m.G1
	l7 = 0
	if base.B2i32(vk == l7)|base.B2i32(lZ == l7) != 0 {
		goto fZ
	}
	l8 = bG
f0:
	av = l8
f1:
	vn = m.G1
	if vn == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	vy = m.G1
	if vy == 1 {
		f = eR
		g = eS
		h = eT
		i = eU
		j = eV
		k = eW
		l = eX
		n = hw
		o = aL
		p = eY
		q = hx
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 36
		goto a
	}
	ma = l9
	goto dc
fR:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 36
	u0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(u0)))
	u1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	u2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	u4 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	u5 = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	u6 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	u7 = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	u8 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	u9 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eZ = u1
	hz = u9
	hA = u2
	hB = u3
	hC = u4
	hD = u5
	hE = u6
	hF = u7
	lY = u8
	goto fS
f3:
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = 0
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 4
	vu = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = hC
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = hD
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = hE
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = hF
	*(*int32)(unsafe.Add(a, uint32(aN)+32)) = bG
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 36
	l9 = 0
	goto z
fT:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	lZ = vg
	goto fU
fV:
	l3 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bG = l3
	l4 = base.B2i32(l3 == 0)
	goto fW
fX:
	if l4 != 0 {
		goto A
	}
	vj = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	hG = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	l5 = vj - hG
	l6 = bG + hG
	e0 = (-12 - l6) & 3
	if uint32(l5) < uint32(e0) {
		goto A
	}
	if !(uint32(l5-e0) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bG+8))) = e0 + hG + 48
		av = e0 + (l6 + 12)
		goto f1
	}
A:
	goto fY
fZ:
	m.StepsLeft = c - 1
	vl = Fn11636(m, eZ, 48, 4)
	a = m.M
	c = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		goto f3
	}
	l8 = vl
	goto f0
f2:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hz
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(hA)
	vo = 144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(vo)
	w6 = *(*int64)(unsafe.Add(a, uint32(hF)))
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(hC)))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(hB)))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = xa
	l9 = av
	goto z
dd:
	m.G0 = b + 320
	m.StepsLeft = c
	return aw
de:
	mb = 0
	vB = m.G1
	if vB == 2 {
		goto f4
	}
	mc = mb
f5:
	vI = m.G1
	if vI == 2 {
		goto f6
	}
	md = mb
f7:
	vP = m.G1
	if vP == 0 {
		goto f8
	}
	hH = mc
f9:
	vR = m.G1
	me = 0
	if base.B2i32(vR == me)|base.B2i32(md == me) != 0 {
		goto ga
	}
gb:
	vU = m.G1
	if vU == 0 {
		goto gc
	}
gd:
	v5 = m.G1
	if v5 == 1 {
		f = e1
		g = e2
		h = e3
		i = e4
		j = e5
		k = e6
		l = e7
		n = e8
		o = e9
		p = fa
		q = fb
		r = fc
		s = fd
		t = fe
		u = ff
		v = fg
		w = fh
		x = fi
		y = fj
		z = 37
		goto a
	}
	goto df
f4:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	mc = vH
	goto f5
ge:
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = 0
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	mg = 4
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ + mg
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = hH
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + mg
	goto gd
f6:
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL - 4
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	md = vO
	goto f7
f8:
	vQ = *(*int32)(unsafe.Add(a, _consts[62]))
	hH = vQ
	goto f9
ga:
	mf = 1
	m.StepsLeft = c - 1
	vS = Fn12706(m, 25393986, 33, mf, hH)
	a = m.M
	c = m.StepsLeft
	vT = m.G1
	if vT == mf {
		goto ge
	}
	goto gb
gc:
	m.StepsLeft = c - 1
	Fn12553(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hm, hn, ho, hp, hq, R, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, bk, cl, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, hD int32
	var hE, hF, hG, hH, hI, hJ, eU, hK, hL, eV, bl, cm, hM, eW, eX, eY int32
	var d, j, e, eZ, e0, S, h, T, i, c, U, f, g, hN, hO, P int32
	var Q, hP, e1, e2, e3, e4, hQ, O, ap, bm, ac, cn, hR, e5, hS, bn int32
	var aa, hT, e6, hU, e7, hV, aq, co, hW, e8, hX, hY, ar, hZ, e9, cp int32
	var cq, as, fa, at, h0, h1, bo, h2, h3, fb, h4, bp, h5, h6, cr, cs int32
	var ct, fc, fd, h7, fe, cu, h8, h9, ff, fg, fh, cv, ab, ad, ia, fi int32
	var aQ, au, ib, fj, ic, id, ie, aR, ig, ih, fk, ii, fl, cw, aS, aT int32
	var aU, av, ij, fm, fn, bq, cx, ik, il, im, aV, in, io, ae, fo, fp int32
	var cy, cz, cA, ip, fq, iq, fr, ir, br, cB, is, fs, ft, aW, fu, fv int32
	var cC, it, fw, iu, iv, aX, bs, aw, iw, fx, ix, fy, fz, iy, iz, iA int32
	var iB, iC, iD, cD, iE, iF, iG, cE, ax, cF, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, fA, fB, iP, iQ, fC, iR, iS, iT, iU, iV, iW, iX, cG, iY int32
	var iZ, i0, i1, fD, cH, cI, i2, cJ, fE, fF, fG, fH, cK, bt, bu, cL int32
	var ay, i3, i4, i5, ag, i6, i7, aY, i8, fI, fJ, aZ, a0, fK, i9, ja int32
	var jb, bv, jc, jd, je, cM, jf, fL, bw, fM, ah, fN, fO, fP, cN, fQ int32
	var jg, fR, jh, cO, bx, ji, cP, cQ, fS, fT, fU, az, fV, aA, fW, ai int32
	var aj, aB, jj, jk, a1, jl, jm, by, jn, jo, jp, a2, jq, fX, cR, bz int32
	var fY, fZ, f0, f1, f2, f3, cS, cT, cU, cV, jr, js, ak, f4, f5, f6 int32
	var cW, cX, f7, jt, f8, ju, cY, bA, jv, cZ, c0, f9, ga, gb, aC, gc int32
	var aD, gd, al, am, aE, jw, jx, a3, jy, jz, bB, jA, jB, jC, a4, jD int32
	var ge, c1, bC, gf, gg, gh, gi, gj, gk, c2, c3, c4, c5, jE, jF, c6 int32
	var c7, c8, c9, da, db, dc, jG, jH, dd, de, df, dg, dh, di, dj, jI int32
	var jJ, aF, af, a5, gl, dk, dl, a6, dm, a7, aG, a8, aH, a9, jK, jL int32
	var gm, jM, gn, gp, gq, gr, gs, ba, gt, dn, jN, do, bD, gu, jO, jP int32
	var bE, bF, dp, bG, jQ, jR, jS, aI, jT, gv, gw, jU, bb, bH, bc, gx int32
	var gy, bI, bd, bJ, bK, an, bL, bM, bN, jV, dq, jW, gz, gA, gB, bO int32
	var dr, bP, jX, jY, jZ, aJ, j0, gC, gD, j1, be, bQ, bf, gE, gF, bR int32
	var bg, bS, bT, ao, bU, bV, bW, j2, ds, j3, gG, gH, gI, bX, dt, bY int32
	var j4, j5, j6, aK, j7, gJ, gK, j8, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, j9, ka, V, bZ, dH, gL, gM, gN, gO, b0, b1 int32
	var aL, b2, b3, b4, kb, gP, b5, kc, kd, ke, b6, dI, kf, dJ, gQ, kg int32
	var gR, dK, dL, bh, gS, gT, dM, aM, b7, dN, dO, dP, kh, dQ, ki, kj int32
	var kk, kl, km, kn, ko, dR, kp, kq, kr, ks, dS, kt, ku, gU, gV, kv int32
	var kw, gW, gX, kx, gY, ky, kz, kA, gZ, kB, kC, g0, kD, kE, kF, kG int32
	var kH, kI, kJ, b8, b9, ca, cb, cc, cd, bi, bj, ce, cf, cg, ch, ci int32
	var kK, g1, kL, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var kM, g2, kN, kO, kP, kQ, kR, kS, kT, g3, kU, kV, kW, kX, kY, kZ int32
	var k0, g4, k1, k2, aN, d6, k3, g5, k4, k5, k6, k7, k8, k9, la, lb int32
	var g6, lc, ld, le, lf, lg, lh, li, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, lj, g7, lk, ll, lm, ln, lo, lp, lq, g8, lr int32
	var ls, lt, lu, lv, lw, lx, g9, ly, lz, aO, ek, lA, ha, lB, lC, lD int32
	var lE, lF, lG, lH, lI, hb, lJ, lK, lL, lM, lN, lO, lP, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, lQ, hc, lR, lS, lT, lU int32
	var lV, lW, lX, hd, lY, lZ, l3, l4, l5, l6, l7, he, l8, l9, aP, ey int32
	var ma, hf, mb, mc, md, me, mf, mg, mh, mi, hg, mj, mk, ml, mm, mn int32
	var mo, mp, ez, cj, eA, ck, eB, eC, eD, eE, eF, eG, eH, eI, eJ, mq int32
	var hh, mr, ms, hi, hj, q, r, k, s, t, u, v, w, l, x, y int32
	var z, n, mt, hk, o, p, mu, hl, X, Y, mv, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, mw, mx, my, mz, mA, mB, W, mC int32
	var mD, mE int32
	_, _, _ = k4, lB, mb
	Z = 0
	hm = m.G1
	if hm == 2 {
		goto l
	}
	bk = l0
	cl = l1
	eK = l2
	eL = Z
	eM = Z
	eN = Z
	eO = Z
	eP = Z
	eQ = Z
	eR = Z
	eS = Z
	eT = Z
m:
	hD = m.G1
	if hD == 2 {
		goto n
	}
	eU = Z
o:
	hK = m.G1
	if hK == 0 {
		goto p
	}
	bl = eL
	cm = eQ
q:
	hM = m.G1
	if hM == 0 {
		goto r
	}
	eW = eO
	eX = eS
	eY = eT
s:
	d = bk
	j = cl
	e = eK
	eZ = bl
	e0 = eM
	S = eN
	h = eW
	T = eP
	i = eU
	c = cm
	U = eR
	f = eX
	g = eY
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = m.G1
	if hN == 0 {
		goto u
	}
	P = eZ
	Q = e0
v:
	hP = m.G1
	if hP == 0 {
		goto w
	}
	O = P
	ap = Q
	bm = S
	ac = T
	cn = U
x:
	hR = m.G1
	if hR == 0 {
		goto y
	}
	bn = bm
	aa = cn
z:
	hT = m.G1
	if hT == 0 {
		goto A
	}
	aq = j
	co = bn
B:
	hW = m.G1
	e8 = 0
	if base.B2i32(hW == e8)|base.B2i32(i == e8) != 0 {
		goto C
	}
	ar = co
D:
	hZ = m.G1
	if hZ == 0 {
		goto E
	}
	cp = aq
	cq = ap
	as = ar
e:
	fa = cp
	at = cq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = m.G1
	if h0 == 0 {
		goto G
	}
	bo = fa
H:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	bp = bo
J:
	h5 = m.G1
	if h5 == 0 {
		goto K
	}
	ct = bp
	fc = at
L:
	fd = 0
	h7 = m.G1
	if h7 == fd {
		cv = ct
		ab = as
		ad = fd
		goto f
	}
	fe = ct
	cu = fc
M:
	h8 = m.G1
	if h8 != 0 {
		goto N
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ff = base.B2i32(uint32(h9) <= 3)
	if ff == 0 {
		q = d
		r = e
		k = O
		s = cu
		t = as
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	fg = ff
	fh = 1
O:
	cv = fg
	ab = as
	ad = fh
f:
	ia = m.G1
	if ia == 0 {
		goto P
	}
	aQ = cv
	au = ac
Q:
	ib = m.G1
	if au != 0 {
		goto R
	}
	fj = 1
S:
	if fj != 0 {
		goto T
	}
	fk = aQ
U:
	ii = m.G1
	if ii == 0 {
		goto V
	}
	cw = fk
	aS = ad
	aT = ab
	aU = au
	av = aa
W:
	ij = m.G1
	if ij == 0 {
		goto X
	}
	bq = cw
	cx = O
Y:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	aV = cx
aa:
	in = m.G1
	if in == 0 {
		goto ab
	}
	ae = bq
	fo = aV
	fp = aS
	cy = aT
	cz = aU
	cA = av
ac:
	ip = m.G1
	if ip == 0 {
		goto ad
	}
	br = fo
	cB = fp
ae:
	is = m.G1
	if br != 0 {
		goto af
	}
	fs = 1
ag:
	if fs != 0 {
		goto ah
	}
	cK = br
	bt = cB
	bu = cy
	cL = cz
	ay = cA
ai:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	ag = cL
ak:
	i6 = m.G1
	if i6 == 0 {
		goto al
	}
	fI = cK
	fJ = bt
am:
	aZ = fI
	a0 = fJ
	fK = bu
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto ao
	}
	bv = fK
ap:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
	cM = bv
ar:
	jf = m.G1
	if jf == 0 {
		goto as
	}
	ah = ae
	fN = aZ
	fO = a0
	fP = cM
	cN = ag
	fQ = ay
at:
	jg = m.G1
	if jg == 0 {
		goto au
	}
	fT = fN
	fU = fO
	az = fP
	fV = cN
	aA = fQ
av:
	fW = fT
	ai = fU
	aj = h
	aB = fV
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = m.G1
	if jj == 0 {
		goto ax
	}
	by = fW
ay:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(i == 7) != 0 {
		goto az
	}
	a2 = by
aA:
	jq = m.G1
	if jq == 0 {
		goto aB
	}
	f0 = a2
	f1 = ai
	f2 = aj
	f3 = aB
aC:
	cS = f0
	cT = f1
	cU = f2
	cV = f3
aD:
	jr = m.G1
	if jr == 0 {
		goto aE
	}
	ak = ah
	f4 = cS
	f5 = cT
	f6 = az
	cW = cU
	cX = cV
	f7 = aA
aF:
	jt = m.G1
	if jt == 0 {
		goto aG
	}
	ga = f4
	gb = f5
	aC = f6
	gc = cX
	aD = f7
aH:
	gd = ga
	al = gb
	am = cW
	aE = gc
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if jw == 0 {
		goto aJ
	}
	bB = gd
aK:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(i == 8) != 0 {
		goto aL
	}
	a4 = bB
aM:
	jD = m.G1
	if jD == 0 {
		goto aN
	}
	gh = a4
	gi = al
	gj = am
	gk = aE
aO:
	c2 = gh
	c3 = gi
	c4 = gj
	c5 = gk
aP:
	jE = m.G1
	if jE == 0 {
		goto aQ
	}
	c6 = ak
	c7 = c2
	c8 = c3
	c9 = aC
	da = c4
	db = c5
	dc = aD
aR:
	jG = m.G1
	if jG == 0 {
		goto aS
	}
	dd = c6
	de = c7
	df = c8
	dg = c9
	dh = da
	di = db
	dj = dc
aT:
	jI = m.G1
	if jI == 0 {
		goto aU
	}
	aF = d
	af = dd
	a5 = e
	gl = de
	dk = df
	dl = dg
	a6 = dh
	dm = di
	a7 = i
	aG = c
	a8 = dj
	aH = f
	a9 = g
aV:
	jK = m.G1
	if jK == 0 {
		goto aW
	}
	gp = gl
	gq = dk
	gr = dm
aX:
	gs = gp
	ba = gq
	gt = dl
	dn = gr
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = m.G1
	if jN == 0 {
		goto aZ
	}
	bE = gs
	bF = ba
	dp = gt
	bG = dn
a0:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(a7 == 9) != 0 {
		goto a1
	}
	aI = bE
a2:
	jT = m.G1
	if jT == 0 {
		goto a3
	}
	gw = dp
a4:
	jU = m.G1
	if jU == 0 {
		X = aI
		Y = aG
		goto d
	}
	bb = aF
	bH = af
	bc = a5
	gx = aI
	gy = bF
	bI = gw
	bd = a6
	bJ = bG
	bK = a7
	an = aG
	bL = a8
	bM = aH
	bN = a9
a5:
	jV = m.G1
	if jV == 0 {
		goto a6
	}
	bO = bH
	dr = gx
	bP = gy
a7:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bK == 10) != 0 {
		goto a8
	}
	aJ = bP
a9:
	j0 = m.G1
	if j0 == 0 {
		goto ba
	}
	be = bb
	bQ = bO
	bf = bc
	gE = dr
	gF = aJ
	bR = bI
	bg = bd
	bS = bJ
	bT = bK
	ao = an
	bU = bL
	bV = bM
	bW = bN
bb:
	j2 = m.G1
	if j2 == 0 {
		goto bc
	}
	bX = bQ
	dt = gE
	bY = gF
bd:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(bT == 11) != 0 {
		goto be
	}
	aK = bY
bf:
	j7 = m.G1
	if j7 == 0 {
		goto bg
	}
	du = be
	dv = bX
	dw = bf
	dx = dt
	dy = aK
	dz = bR
	dA = bg
	dB = bS
	dC = bT
	dD = ao
	dE = bU
	dF = bV
	dG = bW
bh:
	j9 = m.G1
	if j9 == 0 {
		goto bi
	}
	V = du
	bZ = dv
	dH = dw
	gL = dx
	gM = dy
	gN = dz
	gO = dA
	b0 = dB
	b1 = dC
	aL = dD
	b2 = dE
	b3 = dF
	b4 = dG
bj:
	kb = m.G1
	if kb == 0 {
		goto bk
	}
	dM = bZ
	aM = dH
	b7 = gL
	dN = gM
	dO = gN
	dP = gO
bl:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(b1 == 12) != 0 {
		goto bm
	}
bn:
	kJ = m.G1
	if kJ == 0 {
		o = b7
		p = aL
		goto a
	}
	b8 = V
	b9 = dM
	ca = aM
	cb = b7
	cc = dN
	cd = dO
	bi = dP
	bj = b0
	ce = b1
	cf = aL
	cg = b2
	ch = b3
	ci = b4
g:
	kK = m.G1
	if kK == 0 {
		goto bo
	}
	dT = b8
	dU = b9
	dV = ca
	dW = cb
	dX = cc
	dY = cd
	dZ = bi
	d0 = bj
	d1 = ce
	d2 = cf
	d3 = cg
	d4 = ch
	d5 = ci
bp:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d1 == 13) != 0 {
		goto bq
	}
br:
	li = m.G1
	if li == 0 {
		goto bs
	}
	d7 = dT
	d8 = dU
	d9 = dV
	ea = dW
	eb = dX
	ec = dY
	ed = dZ
	ee = d0
	ef = d1
	eg = d2
	eh = d3
	ei = d4
	ej = d5
bt:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(ef == 14) != 0 {
		goto bu
	}
bv:
	lP = m.G1
	if lP == 0 {
		goto bw
	}
	el = d7
	em = d8
	en = d9
	eo = ea
	ep = eb
	eq = ec
	er = ed
	es = ee
	et = ef
	eu = eg
	ev = eh
	ew = ei
	ex = ej
bx:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(et == 15) != 0 {
		goto by
	}
bz:
	mp = m.G1
	if mp == 0 {
		goto bA
	}
	ez = el
	cj = em
	eA = en
	ck = eo
	eB = ep
	eC = eq
	eD = er
	eE = es
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
h:
	mq = m.G1
	if mq != 0 {
		goto bB
	}
	hh = ck << 2
	mr = *(*int32)(unsafe.Add(a, uint32(cj+20)))
	ms = *(*int32)(unsafe.Add(a, uint32(hh+mr-4)))
	hi = hh
	hj = ms
bC:
	q = ez
	r = eA
	k = hi
	s = eB
	t = eC
	u = eD
	v = eE
	w = eF
	l = eG
	x = eH
	y = eI
	z = eJ
	n = hj
b:
	mt = m.G1
	if n != 0 {
		goto bD
	}
	hk = 1
bE:
	if hk == 0 {
		d = q
		j = n
		e = r
		eZ = k
		e0 = s
		S = t
		h = u
		T = v
		i = w
		c = l
		U = x
		f = y
		g = z
		goto t
	}
	o = k
	p = l
a:
	mu = m.G1
	if mu != 0 {
		goto bF
	}
	hl = 0
bG:
	X = hl
	Y = p
d:
	mv = m.G1
	if mv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 48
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
	hz = *(*int32)(unsafe.Add(a, uint32(R)+36))
	hA = *(*int32)(unsafe.Add(a, uint32(R)+40))
	hB = *(*int32)(unsafe.Add(a, uint32(R)+44))
	hC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bk = hr
	cl = hC
	eK = hs
	eL = ht
	eM = hu
	eN = hv
	eO = hw
	eP = hx
	eQ = hy
	eR = hz
	eS = hA
	eT = hB
	goto m
c:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = N
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = L
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 48
	m.StepsLeft = b
	return 0
n:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	eU = hJ
	goto o
p:
	hL = m.G0
	eV = hL - 16
	m.G0 = eV
	bl = base.B2i32(cl == 0)
	cm = eV
	goto q
r:
	if bl != 0 {
		o = bl
		p = cm
		goto a
	}
	eW = 0
	eX = bk + 472
	eY = bk + 16
	goto s
u:
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	P = 0
	Q = hO - 11
	goto v
w:
	switch Q {
	case 0:
	default:
		X = P
		Y = c
		goto d
	case 6, 91, 96, 114, 121, 122:
		goto bI
	case 13:
		ak = j
		f4 = P
		f5 = Q
		f6 = S
		cW = h
		cX = T
		f7 = U
		goto aF
	case 14:
		ah = j
		fN = P
		fO = Q
		fP = S
		cN = T
		fQ = U
		goto at
	case 36:
		du = d
		dv = j
		dw = e
		dx = P
		dy = Q
		dz = S
		dA = h
		dB = T
		dC = i
		dD = c
		dE = U
		dF = f
		dG = g
		goto bh
	case 39:
		c6 = j
		c7 = P
		c8 = Q
		c9 = S
		da = h
		db = T
		dc = U
		goto aR
	case 57:
		bb = d
		bH = j
		bc = e
		gx = P
		gy = Q
		bI = S
		bd = h
		bJ = T
		bK = i
		an = c
		bL = U
		bM = f
		bN = g
		goto a5
	case 88:
		V = d
		bZ = j
		dH = e
		gL = P
		gM = Q
		gN = S
		gO = h
		b0 = T
		b1 = i
		aL = c
		b2 = U
		b3 = f
		b4 = g
		goto bj
	case 106:
		dd = j
		de = P
		df = Q
		dg = S
		dh = h
		di = T
		dj = U
		goto aT
	case 118:
		ae = j
		fo = P
		fp = Q
		cy = S
		cz = T
		cA = U
		goto ac
	case 130:
		aF = d
		af = j
		a5 = e
		gl = P
		dk = Q
		dl = S
		a6 = h
		dm = T
		a7 = i
		aG = c
		a8 = U
		aH = f
		a9 = g
		goto aV
	case 136:
		be = d
		bQ = j
		bf = e
		gE = P
		gF = Q
		bR = S
		bg = h
		bS = T
		bT = i
		ao = c
		bU = U
		bV = f
		bW = g
		goto bb
	}
	e2 = j + 28
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = j + 36
	hQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	O = hQ
	ap = e3
	bm = base.B2i32(e3 == 0)
	ac = e2
	cn = e4
	goto x
bI:
	if h != 0 {
		goto bJ
	}
	e1 = j
bK:
	X = e1
	Y = c
	goto d
bJ:
	e1 = h
	goto bK
y:
	if bm != 0 {
		cw = j
		aS = ap
		aT = bm
		aU = ac
		av = cn
		goto W
	}
	e5 = j + 32
	hS = *(*int32)(unsafe.Add(a, uint32(e5)))
	bn = base.B2i32(hS == 0)
	aa = e5
	goto z
A:
	if bn == 0 {
		goto bL
	}
	e7 = bn
bM:
	hV = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aq = hV
	co = e7
	goto B
bL:
	e6 = 0
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 3 < uint32(hU) {
		cp = j
		cq = ap
		as = e6
		goto e
	}
	e7 = e6
	goto bM
C:
	m.StepsLeft = b - 1
	hX = Fn12149(m, d, aq, e)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		A = d
		B = aq
		C = e
		D = O
		E = ap
		F = co
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = 0
		goto c
	}
	ar = hX
	goto D
E:
	if ar == 0 {
		q = d
		r = e
		k = O
		s = ap
		t = ar
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if e9 != 0 {
		cp = aq
		cq = e9
		as = ar
		goto e
	}
	cv = aq
	ab = ar
	ad = 0
	goto f
G:
	h1 = *(*int32)(unsafe.Add(a, uint32(at+52)))
	bo = h1
	goto H
I:
	m.StepsLeft = b - 1
	h3 = Fn12149(m, d, bo, e)
	a = m.M
	b = m.StepsLeft
	fb = 1
	h4 = m.G1
	if h4 == fb {
		A = d
		B = bo
		C = e
		D = O
		E = at
		F = as
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = fb
		goto c
	}
	bp = h3
	goto J
K:
	h6 = base.B2i32(bp == 0)
	if bp == 0 {
		fe = h6
		cu = at
		goto M
	}
	cr = at + 56
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs != 0 {
		fa = cr
		at = cs
		goto F
	}
	ct = cr
	fc = cs
	goto L
N:
	fg = fe
	fh = cu
	goto O
P:
	fi = *(*int32)(unsafe.Add(a, uint32(aa)))
	aQ = fi
	au = base.B2i32(fi == 0)
	goto Q
R:
	fj = ib
	goto S
T:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(i == 2) != 0 {
		goto bN
	}
	aR = aQ
bO:
	ig = m.G1
	if ig == 0 {
		goto bP
	}
	fk = aR
	goto U
bN:
	m.StepsLeft = b - 1
	id = Fn12149(m, d, aQ, e)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		A = d
		B = aQ
		C = e
		D = O
		E = ad
		F = ab
		G = h
		H = au
		I = c
		J = aa
		K = f
		L = g
		N = 2
		goto c
	}
	aR = id
	goto bO
bP:
	if aR == 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if ad|base.B2i32(3 < uint32(ih)) != 0 {
		goto bQ
	}
	if h != 0 {
		X = h
		Y = c
		goto d
	}
	if ab != 0 {
		X = ab
		Y = c
		goto d
	}
	X = aR
	Y = c
	goto d
bQ:
	X = aR
	Y = c
	goto d
V:
	if ad|base.B2i32(ab == 0) != 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	if h != 0 {
		goto bR
	}
	fl = ab
bS:
	X = fl
	Y = c
	goto d
bR:
	fl = h
	goto bS
X:
	fm = *(*int32)(unsafe.Add(a, uint32(cw+24)))
	fn = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = e
		k = fn
		s = aS
		t = aT
		u = h
		v = aU
		w = i
		l = c
		x = av
		y = f
		z = g
		n = fm
		goto b
	}
	bq = fm
	cx = fn
	goto Y
Z:
	m.StepsLeft = b - 1
	il = Fn12149(m, d, bq, e)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		A = d
		B = bq
		C = e
		D = cx
		E = aS
		F = aT
		G = h
		H = aU
		I = c
		J = av
		K = f
		L = g
		N = 3
		goto c
	}
	aV = il
	goto aa
ab:
	if aV != 0 {
		X = aV
		Y = c
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(av)))
	q = d
	r = e
	k = aV
	s = aS
	t = aT
	u = h
	v = aU
	w = i
	l = c
	x = av
	y = f
	z = g
	n = io
	goto b
ad:
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	iq = base.B2i32(uint32(fq) < 2)
	if uint32(fq) < 2 {
		o = iq
		p = c
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	br = base.B2i32(ir != 129)
	cB = fr
	goto ae
af:
	fs = is
	goto ag
ah:
	ft = br
	aW = cB
	fu = cy
	fv = cz
	cC = cA
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if it == 0 {
		goto bU
	}
	aX = ft
	bs = fu
	aw = fv
bV:
	iw = m.G1
	if iw|bs == 0 {
		goto bW
	}
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(i == 4) != 0 {
		goto bX
	}
bY:
	fD = aX
	cH = bs
	cI = cC
bZ:
	i2 = m.G1
	if i2 == 0 {
		goto b0
	}
	fG = fD
	fH = aW
b1:
	cK = fG
	bt = fH
	bu = cH
	cL = aw
	ay = cI
	goto ai
bU:
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	aX = iv
	bs = base.B2i32(uint32(iu) <= uint32(fw))
	aw = fw
	goto bV
bW:
	fx = aw << 2
	ix = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fy = fx + ix
	*(*int32)(unsafe.Add(a, uint32(fy))) = aX
	fz = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	fD = fz
	cH = fy
	cI = fx
	goto bZ
bX:
	iz = m.G1
	if iz == 2 {
		goto b2
	}
	cE = g
	ax = c
	cF = aX
b3:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto b4
	}
	fA = 0
b5:
	if base.B2i32(iH == 0)|base.B2i32(fA == 0) != 0 {
		goto b6
	}
b7:
	iQ = m.G1
	if iQ == 0 {
		goto b8
	}
i:
	i1 = m.G1
	if i1 == 1 {
		A = d
		B = ae
		C = e
		D = aX
		E = aW
		F = bs
		G = h
		H = aw
		I = c
		J = cC
		K = f
		L = g
		N = 4
		goto c
	}
	goto bY
b2:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(cD)))
	iF = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = iE
	ax = iF
	cF = iG
	goto b3
b9:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = 0
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cF
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	goto i
b4:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	fA = iO
	goto b5
b6:
	fB = 1
	m.StepsLeft = b - 1
	Fn11739(m, cE, ax, fB)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == fB {
		goto b9
	}
	goto b7
b8:
	fC = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC + 1
	iR = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	*(*int32)(unsafe.Add(a, uint32(iR+fC<<2))) = cF
	goto i
b0:
	cJ = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	fF = base.B2i32(fE == 129)
	if fE == 129 {
		ft = fF
		aW = cJ
		fu = cH
		fv = aw
		cC = cI
		goto bT
	}
	fG = fF
	fH = cJ
	goto b1
aj:
	m.StepsLeft = b - 1
	i4 = Fn12149(m, d, bt, e)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		A = d
		B = ae
		C = e
		D = cK
		E = bt
		F = bu
		G = h
		H = cL
		I = c
		J = ay
		K = f
		L = g
		N = 5
		goto c
	}
	ag = i4
	goto ak
al:
	i7 = base.B2i32(ag == 0)
	if ag == 0 {
		o = i7
		p = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	i8 = base.B2i32(aY == 0)
	if aY == 0 {
		b8 = d
		b9 = ae
		ca = e
		cb = aY
		cc = i8
		cd = bu
		bi = h
		bj = ag
		ce = i
		cf = c
		cg = ay
		ch = f
		ci = g
		goto g
	}
	fI = aY
	fJ = aY<<2 - 4
	goto am
ao:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(ja+a0)))
	bv = jb
	goto ap
aq:
	m.StepsLeft = b - 1
	jd = Fn12149(m, d, bv, e)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		A = d
		B = ae
		C = e
		D = aZ
		E = a0
		F = bv
		G = h
		H = ag
		I = c
		J = ay
		K = f
		L = g
		N = 6
		goto c
	}
	cM = jd
	goto ar
as:
	if cM == 0 {
		o = aZ
		p = c
		goto a
	}
	fL = a0 - 4
	bw = aZ - 1
	fM = base.B2i32(bw == 0)
	if bw == 0 {
		b8 = d
		b9 = ae
		ca = e
		cb = bw
		cc = fL
		cd = fM
		bi = h
		bj = ag
		ce = i
		cf = c
		cg = ay
		ch = f
		ci = g
		goto g
	}
	aZ = bw
	a0 = fL
	fK = fM
	goto an
au:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	jh = base.B2i32(uint32(fR) < 4)
	if uint32(fR) < 4 {
		o = jh
		p = c
		goto a
	}
	cO = ah + 28
	bx = *(*int32)(unsafe.Add(a, uint32(cO)))
	ji = base.B2i32(bx == 0)
	if bx == 0 {
		o = ji
		p = c
		goto a
	}
	cP = ah + 20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		q = d
		r = e
		k = cQ
		s = bx
		t = cO
		u = h
		v = cN
		w = i
		l = c
		x = cP
		y = f
		z = g
		n = bx
		goto b
	}
	fS = 0
	fT = cQ
	fU = fS
	az = cO
	fV = fS
	aA = cP
	goto av
ax:
	jk = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai+jk)))
	if a1 == 0 {
		cS = a1
		cT = ai
		cU = aj
		cV = aB
		goto aD
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if jl != 149 {
		dT = d
		dU = ah
		dV = e
		dW = a1
		dX = ai
		dY = az
		dZ = aj
		d0 = aB
		d1 = i
		d2 = c
		d3 = aA
		d4 = f
		d5 = g
		goto bp
	}
	jm = *(*int32)(unsafe.Add(a, uint32(a1+40)))
	by = jm
	goto ay
az:
	m.StepsLeft = b - 1
	jo = Fn12149(m, d, by, e)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		A = d
		B = ah
		C = e
		D = by
		E = ai
		F = az
		G = aj
		H = aB
		I = c
		J = aA
		K = f
		L = g
		N = 7
		goto c
	}
	a2 = jo
	goto aA
aB:
	if a2 == 0 {
		o = a2
		p = c
		goto a
	}
	fX = ai + 4
	if aj != 0 {
		goto ca
	}
	cR = a2
cb:
	bz = aB + 1
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	fZ = base.B2i32(uint32(bz) < uint32(fY))
	if uint32(bz) < uint32(fY) {
		fW = fZ
		ai = fX
		aj = cR
		aB = bz
		goto aw
	}
	f0 = fZ
	f1 = fX
	f2 = cR
	f3 = bz
	goto aC
ca:
	cR = aj
	goto cb
aE:
	js = *(*int32)(unsafe.Add(a, uint32(az)))
	q = d
	r = e
	k = cS
	s = cT
	t = az
	u = cU
	v = cV
	w = i
	l = c
	x = aA
	y = f
	z = g
	n = js
	goto b
aG:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ju = base.B2i32(uint32(f8) < 4)
	if uint32(f8) < 4 {
		o = ju
		p = c
		goto a
	}
	cY = ak + 28
	bA = *(*int32)(unsafe.Add(a, uint32(cY)))
	jv = base.B2i32(bA == 0)
	if bA == 0 {
		o = jv
		p = c
		goto a
	}
	cZ = ak + 20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 0 {
		q = d
		r = e
		k = c0
		s = bA
		t = cY
		u = cW
		v = cX
		w = i
		l = c
		x = cZ
		y = f
		z = g
		n = bA
		goto b
	}
	f9 = 0
	ga = c0
	gb = f9
	aC = cY
	gc = f9
	aD = cZ
	goto aH
aJ:
	jx = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al+jx)))
	if a3 == 0 {
		c2 = a3
		c3 = al
		c4 = am
		c5 = aE
		goto aP
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if jy != 72 {
		d7 = d
		d8 = ak
		d9 = e
		ea = a3
		eb = al
		ec = aC
		ed = am
		ee = aE
		ef = i
		eg = c
		eh = aD
		ei = f
		ej = g
		goto bt
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a3+20)))
	bB = jz
	goto aK
aL:
	m.StepsLeft = b - 1
	jB = Fn12149(m, d, bB, e)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		A = d
		B = ak
		C = e
		D = bB
		E = al
		F = aC
		G = am
		H = aE
		I = c
		J = aD
		K = f
		L = g
		N = 8
		goto c
	}
	a4 = jB
	goto aM
aN:
	if a4 == 0 {
		o = a4
		p = c
		goto a
	}
	ge = al + 4
	if am != 0 {
		goto cc
	}
	c1 = a4
cd:
	bC = aE + 1
	gf = *(*int32)(unsafe.Add(a, uint32(aD)))
	gg = base.B2i32(uint32(bC) < uint32(gf))
	if uint32(bC) < uint32(gf) {
		gd = gg
		al = ge
		am = c1
		aE = bC
		goto aI
	}
	gh = gg
	gi = ge
	gj = c1
	gk = bC
	goto aO
cc:
	c1 = am
	goto cd
aQ:
	jF = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = d
	r = e
	k = c2
	s = c3
	t = aC
	u = c4
	v = c5
	w = i
	l = c
	x = aD
	y = f
	z = g
	n = jF
	goto b
aS:
	jH = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	q = d
	r = e
	k = c7
	s = c8
	t = c9
	u = da
	v = db
	w = i
	l = c
	x = dc
	y = f
	z = g
	n = jH
	goto b
aU:
	jJ = *(*int32)(unsafe.Add(a, uint32(dd+16)))
	q = d
	r = e
	k = de
	s = df
	t = dg
	u = dh
	v = di
	w = i
	l = c
	x = dj
	y = f
	z = g
	n = jJ
	goto b
aW:
	jL = *(*int32)(unsafe.Add(a, uint32(aH)))
	gm = base.B2i32(3 < uint32(jL))
	if gm != 0 {
		gn = 0
		gp = gm
		gq = gn
		gr = gn
		goto aX
	}
	jM = *(*int32)(unsafe.Add(a, uint32(af+16)))
	ez = aF
	cj = af
	eA = a5
	ck = jM
	eB = dk
	eC = dl
	eD = a6
	eE = dm
	eF = a7
	eG = aG
	eH = a8
	eI = aH
	eJ = a9
	goto h
aZ:
	do = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bD = dn + 1
	gu = base.B2i32(uint32(do) <= uint32(bD))
	if uint32(do) <= uint32(bD) {
		ez = aF
		cj = af
		eA = a5
		ck = do
		eB = ba
		eC = gu
		eD = a6
		eE = bD
		eF = a7
		eG = aG
		eH = a8
		eI = aH
		eJ = a9
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(af+20)))
	jP = *(*int32)(unsafe.Add(a, uint32(ba+jO)))
	bE = jP
	bF = ba + 4
	dp = gu
	bG = bD
	goto a0
a1:
	m.StepsLeft = b - 1
	jR = Fn12149(m, aF, bE, 0)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		A = aF
		B = af
		C = a5
		D = bE
		E = bF
		F = dp
		G = a6
		H = bG
		I = aG
		J = a8
		K = aH
		L = a9
		N = 9
		goto c
	}
	aI = jR
	goto a2
a3:
	gv = base.B2i32(aI == 0)
	if aI == 0 {
		gs = aI
		ba = bF
		gt = gv
		dn = bG
		goto aY
	}
	gw = gv
	goto a4
a6:
	dq = *(*int32)(unsafe.Add(a, uint32(bH+36)))
	jW = base.B2i32(dq == 0)
	if dq == 0 {
		o = jW
		p = an
		goto a
	}
	gz = bH + 40
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = base.B2i32(gA == 0)
	if gA == 0 {
		o = gB
		p = an
		goto a
	}
	bO = gz
	dr = gB
	bP = dq
	goto a7
a8:
	m.StepsLeft = b - 1
	jY = Fn12149(m, bb, bP, bc)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		A = bb
		B = bO
		C = bc
		D = dr
		E = bP
		F = bI
		G = bd
		H = bJ
		I = an
		J = bL
		K = bM
		L = bN
		N = 10
		goto c
	}
	aJ = jY
	goto a9
ba:
	gC = base.B2i32(aJ == 0)
	if aJ == 0 {
		o = gC
		p = an
		goto a
	}
	if bd != 0 {
		goto ce
	}
	gD = aJ
cf:
	j1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	q = bb
	r = bc
	k = gC
	s = aJ
	t = bI
	u = gD
	v = bJ
	w = bK
	l = an
	x = bL
	y = bM
	z = bN
	n = j1
	goto b
ce:
	gD = bd
	goto cf
bc:
	ds = *(*int32)(unsafe.Add(a, uint32(bQ+36)))
	j3 = base.B2i32(ds == 0)
	if ds == 0 {
		o = j3
		p = ao
		goto a
	}
	gG = bQ + 40
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = base.B2i32(gH == 0)
	if gH == 0 {
		o = gI
		p = ao
		goto a
	}
	bX = gG
	dt = gI
	bY = ds
	goto bd
be:
	m.StepsLeft = b - 1
	j5 = Fn12149(m, be, bY, bf)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		A = be
		B = bX
		C = bf
		D = dt
		E = bY
		F = bR
		G = bg
		H = bS
		I = ao
		J = bU
		K = bV
		L = bW
		N = 11
		goto c
	}
	aK = j5
	goto bf
bg:
	gJ = base.B2i32(aK == 0)
	if aK == 0 {
		o = gJ
		p = ao
		goto a
	}
	if bg != 0 {
		goto cg
	}
	gK = aK
ch:
	j8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	q = be
	r = bf
	k = gJ
	s = aK
	t = bR
	u = gK
	v = bS
	w = bT
	l = ao
	x = bU
	y = bV
	z = bW
	n = j8
	goto b
cg:
	gK = bg
	goto ch
bi:
	ka = *(*int32)(unsafe.Add(a, uint32(dv+24)))
	q = du
	r = dw
	k = dx
	s = dy
	t = dz
	u = dA
	v = dB
	w = dC
	l = dD
	x = dE
	y = dF
	z = dG
	n = ka
	goto b
bk:
	gP = 0
	if dH == gP {
		X = gP
		Y = aL
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	kc = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(b5) < uint32(kc) {
		goto ci
	}
	b6 = 0
cj:
	dI = *(*int32)(unsafe.Add(a, uint32(V+288)))
	kf = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dJ = base.B2i32(uint32(b6) < uint32(kf))
	if dJ == 0 {
		goto ck
	}
	dK = dI
	dL = b6
	bh = -1
cl:
	gS = *(*int32)(unsafe.Add(a, uint32(bZ+20)))
	gT = base.B2i32(bh != gS)
	if bh != gS {
		el = V
		em = gT
		en = b5
		eo = dK
		ep = dL
		eq = dJ
		er = bh
		es = b0
		et = b1
		eu = aL
		ev = b2
		ew = b3
		ex = b4
		goto bx
	}
	dM = gT
	aM = b5
	b7 = dK
	dN = dL
	dO = dJ
	dP = bh
	goto bl
ci:
	kd = *(*int32)(unsafe.Add(a, uint32(V+304)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+b5<<2)))
	b6 = ke
	goto cj
ck:
	gQ = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	kg = *(*int32)(unsafe.Add(a, uint32(V+292)))
	gR = *(*int32)(unsafe.Add(a, uint32(kg+b6*24+16)))
	dK = gQ
	dL = gR
	bh = gQ - gR
	goto cl
bm:
	dQ = 0
	ki = m.G1
	if ki == 2 {
		goto cm
	}
	dR = dQ
cn:
	kp = m.G1
	if kp != 0 {
		goto co
	}
	kq = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(aM) < uint32(kq) {
		goto cp
	}
	dS = dQ
cq:
	kt = *(*int32)(unsafe.Add(a, uint32(V+288)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt+12)))
	gU = dS
	gV = base.B2i32(uint32(dS) < uint32(ku))
cr:
	kv = m.G1
	if gV|kv == 0 {
		goto cs
	}
	kx = m.G1
	gY = 0
	if base.B2i32(kx == gY)|base.B2i32(dR == gY) != 0 {
		goto ct
	}
cu:
	kz = m.G1
	if kz == 0 {
		goto cv
	}
cw:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(dR == 1) != 0 {
		goto cx
	}
cy:
	kC = m.G1
	if kC == 0 {
		goto cz
	}
j:
	kI = m.G1
	if kI == 1 {
		A = V
		B = dM
		C = aM
		D = b7
		E = dN
		F = dO
		G = dP
		H = b0
		I = aL
		J = b2
		K = b3
		L = b4
		N = 12
		goto c
	}
	goto bn
k:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = g0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	goto j
cm:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	dR = ko
	goto cn
co:
	gU = dQ
	gV = aM
	goto cr
cp:
	kr = *(*int32)(unsafe.Add(a, uint32(V+304)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+aM<<2)))
	dS = ks
	goto cq
cs:
	kw = *(*int32)(unsafe.Add(a, uint32(V+292)))
	gW = kw + gU*24
	gX = *(*int32)(unsafe.Add(a, uint32(gW+12)))
	if gX == -1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(gW+12))) = gX + 1
	goto j
ct:
	m.StepsLeft = b - 1
	Fn12610(m, 25214738, 25299469, 947, 25185724)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		g0 = 0
		goto k
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	Fn12610(m, 25350821, 25299469, 959, 25294556)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	kB = m.G1
	if kB == gZ {
		g0 = gZ
		goto k
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if bi != 0 {
		goto cA
	}
	g1 = bj
cB:
	kL = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	q = b8
	r = ca
	k = cb
	s = cc
	t = cd
	u = g1
	v = bj
	w = ce
	l = cf
	x = cg
	y = ch
	z = ci
	n = kL
	goto b
cA:
	g1 = bi
	goto cB
bq:
	g2 = 0
	kN = m.G1
	if kN == 2 {
		goto cC
	}
	g3 = g2
cD:
	kU = m.G1
	if kU == 2 {
		goto cE
	}
	g4 = g2
cF:
	k1 = m.G1
	if k1 == 0 {
		goto cG
	}
	d6 = g3
cH:
	k3 = m.G1
	g5 = 0
	if base.B2i32(k3 == g5)|base.B2i32(g4 == g5) != 0 {
		goto cI
	}
cJ:
	k6 = m.G1
	if k6 == 0 {
		goto cK
	}
cL:
	lh = m.G1
	if lh == 1 {
		A = dT
		B = dU
		C = dV
		D = dW
		E = dX
		F = dY
		G = dZ
		H = d0
		I = d2
		J = d3
		K = d4
		L = d5
		N = 13
		goto c
	}
	goto br
cC:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	g3 = kT
	goto cD
cM:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = 0
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	g6 = 4
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + g6
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = d6
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + g6
	goto cL
cE:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	g4 = k0
	goto cF
cG:
	k2 = m.G0
	aN = k2 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 1176
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 25232853
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(aN))) = 25364060
	d6 = aN
	goto cH
cI:
	m.StepsLeft = b - 1
	k4 = Fn12700(m, 28487056, 25402865, d6)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto cM
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn12553(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	g7 = 0
	lk = m.G1
	if lk == 2 {
		goto cN
	}
	g8 = g7
cO:
	lr = m.G1
	if lr == 2 {
		goto cP
	}
	g9 = g7
cQ:
	ly = m.G1
	if ly == 0 {
		goto cR
	}
	ek = g8
cS:
	lA = m.G1
	ha = 0
	if base.B2i32(lA == ha)|base.B2i32(g9 == ha) != 0 {
		goto cT
	}
cU:
	lD = m.G1
	if lD == 0 {
		goto cV
	}
cW:
	lO = m.G1
	if lO == 1 {
		A = d7
		B = d8
		C = d9
		D = ea
		E = eb
		F = ec
		G = ed
		H = ee
		I = eg
		J = eh
		K = ei
		L = ej
		N = 14
		goto c
	}
	goto bv
cN:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	g8 = lq
	goto cO
cX:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = 0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	hb = 4
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + hb
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = ek
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + hb
	goto cW
cP:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	g9 = lx
	goto cQ
cR:
	lz = m.G0
	aO = lz - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 1198
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 25232853
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(aO))) = 25364002
	ek = aO
	goto cS
cT:
	m.StepsLeft = b - 1
	lB = Fn12700(m, 28487056, 25402865, ek)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		goto cX
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn12553(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	hc = 0
	lR = m.G1
	if lR == 2 {
		goto cY
	}
	hd = hc
cZ:
	lY = m.G1
	if lY == 2 {
		goto c0
	}
	he = hc
c1:
	l8 = m.G1
	if l8 == 0 {
		goto c2
	}
	ey = hd
c3:
	ma = m.G1
	hf = 0
	if base.B2i32(ma == hf)|base.B2i32(he == hf) != 0 {
		goto c4
	}
c5:
	md = m.G1
	if md == 0 {
		goto c6
	}
c7:
	mo = m.G1
	if mo == 1 {
		A = el
		B = em
		C = en
		D = eo
		E = ep
		F = eq
		G = er
		H = es
		I = eu
		J = ev
		K = ew
		L = ex
		N = 15
		goto c
	}
	goto bz
cY:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	hd = lX
	goto cZ
c8:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = 0
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	hg = 4
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + hg
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = ey
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + hg
	goto c7
c0:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	he = l7
	goto c1
c2:
	l9 = m.G0
	aP = l9 - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 1281
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 25232853
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25246115
	ey = aP
	goto c3
c4:
	m.StepsLeft = b - 1
	mb = Fn12700(m, 28487056, 25402865, ey)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		goto c8
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn12553(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hi = ck
	hj = cj
	goto bC
bD:
	hk = mt
	goto bE
bF:
	hl = o
	goto bG
bH:
	m.G0 = Y + 16
	m.StepsLeft = b
	return X
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aS, nx, ny, nz, nA, nB, Y, nC, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var nL, b, x, O, P, Q, il, im, in, H, I, nM, nN, nO, nP, nQ int32
	var nR, nS, d, nT, nU, io, ip, nV, R, e, D, nW, nX, iq, nY, nZ int32
	var ir, is, n0, n1, cI, aT, e7, aU, n2, n3, it, n4, cJ, cK, cL, cM int32
	var n5, n6, n7, n8, n9, oa, cN, ob, oc, od, oe, cO, e8, e9, fa, of int32
	var og, oh, oi, oj, ok, ol, om, iu, iv, on, oo, iw, op, oq, or, os int32
	var ot, ou, ov, cP, ow, ox, oy, ix, iy, oz, fb, oA, iz, iA, iB, E int32
	var fc, cQ, at, oB, oC, oD, oE, fd, iC, oF, fe, ff, fg, oG, oH, oI int32
	var iD, fh, oJ, iE, oK, iF, cR, cS, fi, fj, oL, oM, iG, iH, au, iI int32
	var oN, oO, iJ, iK, oP, iL, av, cT, aw, oQ, iM, oR, oS, oT, oU, oV int32
	var iN, oW, oX, cU, bz, oY, oZ, o0, o1, o2, o3, o4, iO, o5, o6, iP int32
	var o7, o8, iQ, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, iR, pj, pk int32
	var pl, iS, pm, cV, pn, po, aV, pp, pq, iT, pr, bA, ps, pt, pu, cW int32
	var pv, cX, cY, pw, px, fk, cZ, py, c0, pz, pA, pB, fl, pC, bB, iU int32
	var af, aW, S, ag, ah, ai, pD, iV, fm, pE, pF, pG, pH, bC, pI, iW int32
	var pJ, pK, pL, c1, c2, pM, pN, pO, fn, pP, c3, iX, c4, pQ, aX, pR int32
	var pS, pT, t, pU, pV, c5, pW, iY, pX, pY, pZ, c6, p0, c7, p1, p2 int32
	var p3, p4, p5, ax, p6, p7, p8, p9, qa, qb, qc, Z, fo, fp, c8, fq int32
	var iZ, fr, qd, qe, qf, qg, qh, qi, qj, fs, qk, i0, c9, ft, ql, i1 int32
	var qm, i2, qn, qo, qp, i3, i4, qq, qr, fu, fv, fw, fx, qs, i5, qt int32
	var qu, qv, i6, i7, i8, i9, ja, qw, qx, qy, qz, qA, qB, ay, qC, qD int32
	var qE, qF, qG, qH, fy, qI, qJ, fz, jb, qK, jc, jd, je, qL, qM, qN int32
	var fA, jf, qO, jg, jh, ji, qP, da, db, fB, qQ, qR, qS, fC, qT, J int32
	var jj, jk, B, F, fD, y, C, qU, jl, qV, qW, jm, z, fE, qX, qY int32
	var qZ, jn, K, aY, q0, q1, jo, bD, q2, q3, q4, bE, q5, q6, q7, fF int32
	var q8, dc, fG, dd, q9, ra, rb, fH, rc, jp, jq, de, rd, bF, df, re int32
	var rf, rg, rh, az, aj, fI, ri, rj, rk, jr, js, fJ, dg, rl, jt, rm int32
	var ju, dh, di, rn, bG, ro, rp, rq, rr, rs, ak, rt, ru, rv, rw, rx int32
	var ry, rz, rA, aZ, dj, fK, dk, jv, jw, jx, jy, rB, rC, rD, rE, rF int32
	var rG, rH, fL, rI, rJ, fM, rK, jz, rL, rM, bH, fN, a0, dl, fO, rN int32
	var jA, rO, rP, fP, fQ, fR, fS, rQ, jB, rR, rS, jC, jD, jE, jF, jG int32
	var rT, rU, rV, rW, rX, rY, al, rZ, r0, r1, r2, r3, jH, r4, r5, r6 int32
	var r7, r8, jI, r9, sa, a1, fT, sb, sc, sd, se, sf, sg, sh, fU, si int32
	var sj, sk, jJ, jK, sl, jL, jM, sm, sn, jN, so, fV, sp, jO, sq, jP int32
	var jQ, sr, ss, st, su, sv, sw, jR, sx, sy, sz, sA, sB, jS, sC, jT int32
	var dm, dn, fW, sD, fX, sE, sF, sG, sH, sI, fY, sJ, sK, sL, do, jU int32
	var jV, sM, sN, sO, sP, sQ, sR, sS, jW, sT, sU, a2, jX, sV, jY, sW int32
	var dp, fZ, dq, sX, jZ, f0, sY, sZ, j0, s0, s1, s2, s3, s4, s5, s6 int32
	var f1, s7, s8, s9, j1, ta, j2, bI, a3, bJ, tb, j3, dr, a4, a5, tc int32
	var ds, td, j4, dt, te, tf, tg, th, ti, aA, tj, tk, tl, tm, tn, to int32
	var tp, aa, f2, f3, du, f4, j5, f5, tq, tr, ts, tt, tu, tv, tw, f6 int32
	var tx, j6, dv, f7, ty, j7, tz, j8, tA, tB, tC, j9, ka, tD, tE, f8 int32
	var f9, ga, gb, tF, kb, tG, tH, tI, kc, kd, ke, kf, kg, tJ, tK, tL int32
	var tM, tN, tO, aB, tP, tQ, tR, tS, tT, bK, bL, tU, dw, tV, tW, tX int32
	var tY, tZ, a6, t0, t1, t2, t3, t4, t5, bM, dx, dy, kh, ki, kj, t6 int32
	var t7, t8, t9, ua, ub, uc, kk, ud, dz, A, kl, ue, km, kn, ko, kp int32
	var gc, kq, kr, uf, ks, ug, dA, gd, ge, dB, gf, gg, uh, kt, dC, ui int32
	var uj, ku, uk, ul, um, un, uo, up, uq, a7, ur, us, ut, kv, uu, gh int32
	var uv, dD, kw, dE, a8, bN, uw, a9, ux, uy, uz, am, uA, uB, dF, uC int32
	var kx, uD, uE, uF, dG, uG, ky, dH, uH, uI, uJ, uK, uL, aC, uM, uN int32
	var uO, uP, uQ, uR, uS, ab, gi, gj, dI, gk, kz, gl, uT, uU, uV, uW int32
	var uX, uY, uZ, gm, u0, kA, dJ, gn, u1, kB, u2, kC, u3, u4, u5, kD int32
	var kE, u6, u7, gp, gq, gr, gs, u8, kF, u9, va, vb, kG, kH, kI, kJ int32
	var kK, vc, vd, ve, vf, vg, vh, aD, vi, vj, vk, vl, vm, gt, kL, vn int32
	var gu, gv, vo, gw, kM, vp, kN, kO, kP, kQ, kR, kS, kT, kU, gx, kV int32
	var kW, kX, vq, kY, dK, bO, bP, an, bQ, aE, aF, vr, kZ, gy, vs, vt int32
	var vu, vv, dL, vw, bR, bS, vx, vy, vz, vA, k0, k1, vB, gz, k2, vC int32
	var vD, dM, bT, ba, bU, bV, bW, vE, vF, vG, vH, dN, vI, gA, vJ, vK int32
	var vL, vM, vN, gB, vO, vP, vQ, dO, k3, k4, vR, vS, vT, vU, vV, vW int32
	var vX, k5, vY, vZ, bb, k6, v0, k7, v1, dP, gC, dQ, v2, k8, gD, v3 int32
	var v4, k9, v5, v6, v7, v8, v9, wa, wb, gE, wc, wd, we, la, wf, lb int32
	var lc, gF, gG, gH, gI, dR, wg, dS, wh, wi, wj, gJ, wk, ld, dT, dU int32
	var gK, bX, le, bc, bd, wl, lf, be, dV, bf, wm, wn, wo, aG, gL, wp int32
	var lg, bY, wq, lh, wr, ws, gM, gN, li, wt, gO, bZ, bg, b0, wu, wv int32
	var ww, wx, wy, dW, dX, wz, dY, dZ, wA, wB, wC, wD, lj, lk, gP, d0 int32
	var wE, d1, wF, wG, wH, gQ, wI, gR, gS, gT, ac, u, w, r, s, wJ int32
	var wK, wL, wM, ll, lm, L, G, q, wN, wO, wP, wQ, wR, wS, bh, wT int32
	var ln, wU, d2, wV, wW, wX, wY, wZ, bi, w0, w1, w2, w3, w4, w5, b1 int32
	var d3, gU, lo, lp, lq, w6, w7, w8, w9, xa, xb, xc, lr, xd, xe, bj int32
	var ls, bk, gV, xf, xg, gW, lt, gX, gY, d4, gZ, g0, xh, lu, xi, xj int32
	var xk, xl, xm, xn, xo, xp, bl, xq, xr, xs, xt, xu, xv, xw, lv, d5 int32
	var xx, d6, xy, g1, xz, xA, xB, xC, xD, b2, xE, xF, xG, xH, xI, b3 int32
	var d7, b4, lw, lx, xJ, xK, xL, xM, xN, xO, xP, ly, xQ, xR, T, lz int32
	var xS, lA, g2, xT, lB, xU, g3, xV, xW, xX, d8, g4, d9, g5, xY, lC int32
	var lD, xZ, x0, lE, x1, x2, x3, x4, x5, x6, x7, b5, x8, x9, ya, lF int32
	var yb, g6, yc, g7, b6, yd, ye, yf, b7, yg, yh, yi, ea, yj, g8, yk int32
	var yl, ym, yn, yo, b8, yp, yq, yr, ys, yt, b9, eb, ca, lG, lH, yu int32
	var yv, yw, yx, yy, yz, yA, lI, yB, yC, U, lJ, yD, lK, g9, yE, lL int32
	var yF, ha, yG, yH, yI, ec, hb, ed, hc, yJ, lM, lN, yK, yL, lO, yM int32
	var yN, yO, yP, yQ, yR, yS, cb, yT, yU, yV, lP, yW, hd, yX, he, ee int32
	var cc, yY, yZ, y0, cd, y1, y2, y3, ef, y4, hf, y5, y6, y7, y8, y9 int32
	var ce, za, zb, zc, zd, ze, cf, eg, cg, lQ, lR, zf, zg, zh, zi, zj int32
	var zk, zl, lS, zm, zn, V, lT, zo, lU, hg, zp, lV, zq, hh, zr, zs int32
	var zt, eh, hi, ei, hj, zu, lW, lX, zv, zw, lY, zx, zy, zz, zA, zB int32
	var zC, zD, ch, zE, zF, zG, lZ, zH, hk, zI, hl, ej, ci, zJ, zK, zL int32
	var cj, zM, zN, zO, ek, zP, hm, zQ, zR, zS, zT, zU, ck, zV, zW, zX int32
	var zY, zZ, cl, el, cm, l5, l6, z0, z1, z2, z3, z4, z5, z6, l7, z7 int32
	var z8, W, l8, z9, l9, hn, Aa, ma, Ab, ho, Ac, Ad, Ae, em, hp, en int32
	var hq, Af, mb, mc, Ag, Ah, md, Ai, Aj, Ak, Al, Am, An, Ao, cn, Ap int32
	var Aq, Ar, me, As, hr, At, mf, co, hs, Au, mg, mh, mi, mj, mk, Av int32
	var ht, ml, Aw, Ax, eo, ep, aH, bm, bn, bo, Ay, Az, AA, AB, cp, eq int32
	var AC, hu, AD, AE, AF, AG, AH, hv, AI, AJ, AK, er, mm, mn, AL, AM int32
	var AN, AO, AP, AQ, AR, mo, AS, AT, bp, mp, AU, mq, AV, es, hw, et int32
	var AW, mr, hx, AX, AY, ms, AZ, A0, A1, A2, A3, A4, A5, hy, A6, A7 int32
	var A8, mt, A9, eu, Ba, hz, Bb, Bc, Bd, Be, Bf, cq, Bg, Bh, Bi, Bj int32
	var Bk, cr, ev, cs, mu, mv, Bl, Bm, Bn, Bo, Bp, Bq, Br, mw, Bs, Bt int32
	var X, mx, Bu, my, hA, Bv, mz, Bw, hB, Bx, By, Bz, ew, hC, ex, hD int32
	var BA, mA, mB, BB, BC, mC, BD, BE, BF, BG, BH, BI, BJ, ct, BK, BL int32
	var BM, mD, BN, hE, BO, ao, mE, cu, ap, aq, cv, aI, aJ, BP, mF, hF int32
	var BQ, BR, BS, BT, cw, BU, mG, BV, BW, BX, BY, mH, BZ, ey, ez, eA int32
	var eB, B0, B1, B2, mI, mJ, mK, mL, eC, eD, B3, eE, eF, B4, B5, B6 int32
	var eG, B7, eH, B8, B9, Ca, hG, Cb, bq, mM, eI, br, aK, cx, cy, cz int32
	var Cc, mN, hH, Cd, Ce, Cf, eJ, Cg, Ch, Ci, eK, Cj, eL, Ck, Cl, Cm int32
	var hI, Cn, mO, mP, eM, mQ, mR, mS, eN, eO, Co, mT, mU, Cp, Cq, eP int32
	var eQ, eR, eS, cA, Cr, Cs, Ct, mV, mW, mX, mY, mZ, Cu, eT, eU, hJ int32
	var eV, hK, hL, Cv, cB, Cw, Cx, Cy, Cz, CA, bs, CB, CC, CD, CE, CF int32
	var CG, eW, hM, hN, hO, hP, m0, CH, CI, CJ, CK, CL, CM, CN, m1, CO int32
	var m2, aL, m3, CP, CQ, hQ, m4, m5, eX, CR, m6, CS, CT, m7, aM, CU int32
	var CV, CW, CX, CY, CZ, C0, C1, bt, C2, C3, C4, m8, C5, hR, C6, N int32
	var m9, bu, aN, cC, ar, bv, bw, bx, C7, na, hS, C8, C9, Da, eY, Db int32
	var hT, Dc, Dd, De, Df, Dg, aO, Dh, Di, Dj, Dk, Dl, Dm, Dn, as, cD int32
	var cE, eZ, cF, nb, nc, Do, Dp, Dq, Dr, Ds, Dt, Du, e0, Dv, Dw, hU int32
	var e1, hV, Dx, nd, Dy, Dz, DA, cG, DB, hW, DC, DD, cH, DE, hX, DF int32
	var DG, DH, hY, hZ, h0, h1, DI, DJ, DK, h2, h3, h4, h5, h6, h7, DL int32
	var DM, DN, DO, DP, DQ, aP, DR, DS, DT, ne, DU, by, DV, DW, e2, DX int32
	var nf, DY, DZ, D0, e3, D1, e4, D2, D3, D4, D5, D6, aQ, D7, D8, D9 int32
	var Ea, Eb, Ec, Ed, ad, h8, h9, e5, ia, ng, ib, Ee, Ef, Eg, Eh, Ei int32
	var Ej, Ek, ic, El, nh, e6, id, Em, ni, En, nj, Eo, Ep, Eq, nk, nl int32
	var Er, Es, ie, ig, ih, ii, Et, nm, Eu, Ev, Ew, nn, no, np, nq, nr int32
	var Ex, Ey, Ez, EA, EB, EC, aR, ED, EE, EF, EG, EH, ij, ik, EI, EJ int32
	var EK, ns, v, EL, f, g, h, i, j, k, l, n, o, p, EM, EN int32
	var EO, EP, EQ, ER, ae, ES, ET, EU int32
	var EV, EW, nt, nu, EX, EY, EZ, nv, E0, E1, E2, nw, E3, E4, E5, E6 int64
	var E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm int64
	var Fn int64
	aS = 0
	nx = m.G1
	if nx == 2 {
		goto M
	}
	b = l0
	x = l1
	O = l2
	P = l3
	Q = l4
	il = aS
	im = aS
	in = aS
	H = aS
	I = aS
N:
	nM = m.G1
	if nM == 2 {
		goto O
	}
	d = aS
P:
	nT = m.G1
	if nT == 0 {
		goto Q
	}
	R = il
	e = im
	D = in
R:
	nW = m.G1
	if nW == 0 {
		goto S
	}
T:
	nX = m.G1
	iq = 0
	if base.B2i32(nX == iq)|base.B2i32(d == iq) != 0 {
		goto U
	}
V:
	nZ = m.G1
	if nZ == 0 {
		goto W
	}
	cI = O
	aT = P
	e7 = Q
	aU = R
X:
	n2 = m.G1
	if n2 == 0 {
		goto Y
	}
	cJ = e7
	cK = D
	cL = H
	cM = I
Z:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	fb = cJ
ab:
	oA = m.G1
	if oA == 0 {
		goto ac
	}
	iA = cK
ad:
	iB = cI
	E = fb
	fc = iA
	cQ = cL
	at = cM
ae:
	oB = m.G1
	if oB == 0 {
		goto af
	}
	fe = iB
	ff = aT
	fg = aU
ag:
	oG = m.G1
	if oG == 0 {
		goto ah
	}
	cR = fe
	cS = ff
	fi = fg
	fj = fc
ai:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(d == 2) != 0 {
		goto aj
	}
ak:
	iG = cR
	iH = cS
	au = fi
	iI = fj
al:
	oN = m.G1
	if oN == 0 {
		goto am
	}
	av = iG
	cT = iH
	aw = iI
an:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(d == 3) != 0 {
		goto ao
	}
	cV = cT
ap:
	pn = m.G1
	if pn == 0 {
		goto aq
	}
	aV = cQ
ar:
	pp = m.G1
	if pp == 0 {
		goto as
	}
	bA = cV
at:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	cW = x
av:
	pv = m.G1
	if pv == 0 {
		goto aw
	}
	cX = cW
	cY = bA
ax:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(d == 5) != 0 {
		goto ay
	}
az:
	fk = cX
	cZ = cY
j:
	py = m.G1
	if py != 0 {
		goto aA
	}
	c0 = e + 32
aB:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(d == 6) != 0 {
		goto aC
	}
	fl = E
aD:
	pC = m.G1
	if pC == 0 {
		v = fl
		goto b
	}
	bB = c0
	iU = av
	af = cZ
	aW = fl
	S = au
	ag = aw
	ah = aV
	ai = at
aE:
	pD = m.G1
	if pD == 0 {
		goto aF
	}
	fm = iU
aG:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(d == 7) != 0 {
		goto aH
	}
aI:
	pG = m.G1
	if pG == 0 {
		goto aJ
	}
	bC = fm
aK:
	pI = m.G1
	if bC != 0 {
		goto aL
	}
	iW = 1
aM:
	if iW != 0 {
		goto aN
	}
	c3 = bB
	iX = bC
	c4 = aW
aO:
	pQ = m.G1
	if pQ != 0 {
		goto aP
	}
	aX = (c4 + 1) & 65535
aQ:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 10) != 0 {
		goto aR
	}
	t = c4
aS:
	pU = m.G1
	if pU == 0 {
		goto aT
	}
	c5 = c3
aU:
	pW = m.G1
	if c5 != 0 {
		goto aV
	}
	iY = 1
aW:
	if iY != 0 {
		goto aX
	}
aY:
	pZ = m.G1
	if pZ != 0 {
		goto aZ
	}
	c6 = e + 32
a0:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(d == 12) != 0 {
		goto a1
	}
a2:
	qG = m.G1
	if qG == 0 {
		goto a3
	}
	da = c6
	db = aX
	fB = S
a4:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(d == 13) != 0 {
		goto a5
	}
	fC = t
a6:
	qT = m.G1
	if qT == 0 {
		v = fC
		goto b
	}
	J = da
	jj = db
	jk = af
	B = fC
	F = fB
	fD = ag
	y = ah
	C = ai
a7:
	qU = m.G1
	if qU == 0 {
		goto a8
	}
	z = jj
	fE = jk
a9:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(d == 14) != 0 {
		goto ba
	}
bb:
	qZ = m.G1
	if qZ == 0 {
		goto bc
	}
	K = fE
	aY = fD
bd:
	q0 = m.G1
	if q0 == 0 {
		goto be
	}
	bD = aY
bf:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
bh:
	q4 = m.G1
	if q4 != 0 {
		goto bi
	}
	bE = b + 184
bj:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(d == 16) != 0 {
		goto bk
	}
	fF = F
bl:
	q8 = m.G1
	if q8 == 0 {
		bI = bE
		a3 = fF
		bJ = bD
		goto c
	}
	dc = bE
	fG = fF
	dd = bD
bm:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
	fH = fG
bo:
	rc = m.G1
	if rc == 0 {
		bI = dc
		a3 = fH
		bJ = dd
		goto c
	}
	jp = dc
	jq = fH
	de = dd
bp:
	rd = m.G1
	if rd == 0 {
		goto bq
	}
	bF = jp
	df = jq
br:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(d == 18) != 0 {
		goto bs
	}
bt:
	rg = m.G1
	if rg == 0 {
		goto bu
	}
	az = bF
	aj = df
	fI = de
k:
	ri = m.G1
	if ri == 0 {
		goto bv
	}
	di = fI
bw:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(d == 19) != 0 {
		goto bx
	}
by:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(d == 20) != 0 {
		goto bz
	}
bA:
	sB = m.G1
	if sB == 0 {
		goto bB
	}
	dm = az
	dn = aj
	fW = di
bC:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(d == 21) != 0 {
		goto bD
	}
	j2 = dn
bE:
	bI = dm
	a3 = j2
	bJ = fW
c:
	tb = m.G1
	if a3 != 0 {
		goto bF
	}
	j3 = 1
bG:
	if j3 == 0 {
		dD = J
		kw = bI
		dE = B
		a8 = a3
		bN = bJ
		goto bH
	}
	dr = bI
	a4 = a3
	a5 = bJ
l:
	tc = m.G1
	if tc != 0 {
		goto bI
	}
	ds = e + 32
bJ:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(d == 22) != 0 {
		goto bK
	}
bL:
	tT = m.G1
	if tT == 0 {
		goto bM
	}
	bK = ds
	bL = dr
bN:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(d == 23) != 0 {
		goto bO
	}
	gh = B
bP:
	uv = m.G1
	if uv == 0 {
		kT = bK
		kU = bL
		gx = gh
		kV = a4
		kW = a5
		kX = y
		goto bQ
	}
	dD = bK
	kw = bL
	dE = gh
	a8 = a4
	bN = a5
bH:
	uw = m.G1
	if uw != 0 {
		goto bR
	}
	a9 = (dE + 1) & 65535
bS:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(d == 24) != 0 {
		goto bT
	}
	am = dE
bU:
	uA = m.G1
	if uA == 0 {
		goto bV
	}
	dF = dD
bW:
	uC = m.G1
	if dF != 0 {
		goto bX
	}
	kx = 1
bY:
	if kx != 0 {
		goto bZ
	}
b0:
	uF = m.G1
	if uF != 0 {
		goto b1
	}
	dG = e + 32
b2:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(d == 26) != 0 {
		goto b3
	}
b4:
	vm = m.G1
	if vm == 0 {
		goto b5
	}
	kO = dG
	kP = a9
	kQ = a8
	kR = bN
	kS = y
b6:
	kT = kO
	kU = kP
	gx = am
	kV = kQ
	kW = kR
	kX = kS
bQ:
	vq = m.G1
	if vq == 0 {
		goto b7
	}
	kY = kT
	dK = z
	bO = kU
	bP = gx
	an = kV
	bQ = kW
	aE = kX
	aF = C
b8:
	vr = m.G1
	if vr == 0 {
		goto b9
	}
	gy = kY
ca:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(d == 27) != 0 {
		goto cb
	}
cc:
	vu = m.G1
	if vu == 0 {
		goto cd
	}
	dL = gy
ce:
	vw = m.G1
	if vw == 0 {
		goto cf
	}
	bR = dL
	bS = dK
cg:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(d == 28) != 0 {
		goto ch
	}
ci:
	vz = m.G1
	if vz == 0 {
		goto cj
	}
	k0 = bR
	k1 = bS
ck:
	vB = m.G1
	if vB == 0 {
		goto cl
	}
	dM = k0
	bT = k1
	ba = bO
	bU = bP
	bV = an
	bW = bQ
cm:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(d == 29) != 0 {
		goto cn
	}
co:
	vG = m.G1
	if vG == 0 {
		goto cp
	}
	dN = dM
cq:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(d == 30) != 0 {
		goto cr
	}
	lb = bU
cs:
	lc = dN
	gF = bT
	gG = ba
	gH = bV
	gI = bW
	dR = lb
ct:
	wg = m.G1
	if wg != 0 {
		goto cu
	}
	dS = e + 32
cv:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(d == 31) != 0 {
		goto cw
	}
	gJ = dR
cx:
	wk = m.G1
	if wk == 0 {
		v = gJ
		goto b
	}
	ld = dS
	dT = gF
	dU = gG
	gK = gJ
	bX = gH
	le = gI
	bc = aE
	bd = aF
cy:
	wl = m.G1
	if wl == 0 {
		goto cz
	}
	be = ld
	dV = gK
	bf = le
cA:
	wm = m.G1
	if base.B2i32(wm == 0)|base.B2i32(d == 32) != 0 {
		goto cB
	}
cC:
	wo = m.G1
	if wo == 0 {
		goto cD
	}
	gO = dT
	bZ = dU
	bg = dV
	b0 = bf
cE:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(d == 33) != 0 {
		goto cF
	}
cG:
	ww = m.G1
	if ww == 0 {
		goto cH
	}
	dW = gO
	dX = bX
cI:
	wz = m.G1
	if wz == 0 {
		goto cJ
	}
	dY = be
	dZ = dW
cK:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(d == 34) != 0 {
		goto cL
	}
cM:
	wC = m.G1
	if wC == 0 {
		goto cN
	}
	lj = dX
cO:
	lk = dY
	gP = dZ
	d0 = lj
cP:
	wE = m.G1
	if wE != 0 {
		goto cQ
	}
	d1 = e + 32
cR:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(d == 35) != 0 {
		goto cS
	}
	gQ = bg
cT:
	wI = m.G1
	if wI == 0 {
		v = gQ
		goto b
	}
	gR = d1
	gS = gP
	gT = bZ
	ac = gQ
	u = d0
	w = b0
	r = bc
	s = bd
cU:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(d == 36) != 0 {
		goto cV
	}
cW:
	wL = m.G1
	if wL == 0 {
		goto cX
	}
	L = gR
	G = gS
	q = gT
cY:
	wN = m.G1
	if wN == 0 {
		goto cZ
	}
c0:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(d == 37) != 0 {
		goto c1
	}
c2:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(d == 38) != 0 {
		goto c3
	}
	bh = ac
c4:
	wT = m.G1
	if bh != 0 {
		goto c5
	}
	ln = 1
c6:
	if ln != 0 {
		goto c7
	}
	d5 = bh
c8:
	xx = m.G1
	if xx != 0 {
		goto c9
	}
	d6 = e + 32
da:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(d == 41) != 0 {
		goto db
	}
	g6 = d5
dc:
	yc = m.G1
	if yc == 0 {
		v = g6
		goto b
	}
	g7 = d6
	b6 = g6
dd:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(d == 42) != 0 {
		goto de
	}
df:
	yf = m.G1
	if yf != 0 {
		goto dg
	}
	b7 = e + 32
dh:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(d == 43) != 0 {
		goto di
	}
	ea = G
dj:
	yj = m.G1
	if base.B2i32(yj == 0)|base.B2i32(d == 44) != 0 {
		goto dk
	}
	hd = b6
dl:
	yX = m.G1
	if yX == 0 {
		v = hd
		goto b
	}
	he = b7
	ee = ea
	cc = hd
dm:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(d == 45) != 0 {
		goto dn
	}
do:
	y0 = m.G1
	if y0 != 0 {
		goto dp
	}
	cd = e + 32
dq:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(d == 46) != 0 {
		goto dr
	}
	ef = ee
ds:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(d == 47) != 0 {
		goto dt
	}
	hk = cc
du:
	zI = m.G1
	if zI == 0 {
		v = hk
		goto b
	}
	hl = cd
	ej = ef
	ci = hk
dv:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(d == 48) != 0 {
		goto dw
	}
dx:
	zL = m.G1
	if zL != 0 {
		goto dy
	}
	cj = e + 32
dz:
	zM = m.G1
	if base.B2i32(zM == 0)|base.B2i32(d == 49) != 0 {
		goto dA
	}
	ek = ej
dB:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(d == 50) != 0 {
		goto dC
	}
	hr = ci
dD:
	At = m.G1
	if At == 0 {
		v = hr
		goto b
	}
	mf = cj
	co = ek
	hs = hr
dE:
	Au = m.G1
	if Au == 0 {
		goto dF
	}
	mh = mf
dG:
	mi = mh
	mj = co
	mk = hs
dH:
	Av = m.G1
	if Av == 0 {
		goto dI
	}
	eo = mi
	ep = mj
	aH = q
	bm = mk
	bn = u
	bo = w
dJ:
	Ay = m.G1
	if base.B2i32(Ay == 0)|base.B2i32(d == 51) != 0 {
		goto dK
	}
dL:
	AA = m.G1
	if AA == 0 {
		goto dM
	}
	cp = eo
	eq = ep
dN:
	AC = m.G1
	if base.B2i32(AC == 0)|base.B2i32(d == 52) != 0 {
		goto dO
	}
	eu = eq
dP:
	Ba = m.G1
	if base.B2i32(Ba == 0)|base.B2i32(d == 53) != 0 {
		goto dQ
	}
	hE = bm
dR:
	BO = m.G1
	if BO == 0 {
		v = hE
		goto b
	}
	ao = cp
	mE = eu
	cu = aH
	ap = hE
	aq = bn
	cv = bo
	aI = r
	aJ = s
dS:
	BP = m.G1
	if BP == 0 {
		goto dT
	}
	hF = mE
dU:
	BQ = m.G1
	if base.B2i32(BQ == 0)|base.B2i32(d == 54) != 0 {
		goto dV
	}
dW:
	BS = m.G1
	if BS == 0 {
		goto dX
	}
	cw = hF
dY:
	BU = m.G1
	if cw != 0 {
		goto dZ
	}
	mG = 1
d0:
	if mG != 0 {
		goto d1
	}
d2:
	BY = m.G1
	if BY == 0 {
		goto d3
	}
	ey = cw
	ez = cu
	eA = aq
	eB = cv
d4:
	B0 = m.G1
	if base.B2i32(B0 == 0)|base.B2i32(d == 56) != 0 {
		goto d5
	}
d6:
	B2 = m.G1
	if B2 == 0 {
		goto d7
	}
	mJ = ey
d8:
	mK = mJ
	mL = ez
	eC = eA
	eD = eB
d9:
	B3 = m.G1
	if B3 == 0 {
		goto ea
	}
	eE = mK
	eF = mL
eb:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(d == 57) != 0 {
		goto ec
	}
	eG = eE
ed:
	B7 = m.G1
	if B7 != 0 {
		goto ee
	}
	eH = (ap + 1) & 65535
ef:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(d == 58) != 0 {
		goto eg
	}
	hG = ap
eh:
	Cb = m.G1
	if Cb == 0 {
		v = hG
		goto b
	}
	bq = ao
	mM = eG
	eI = eH
	br = hG
	aK = eC
	cx = eD
	cy = aI
	cz = aJ
ei:
	Cc = m.G1
	if Cc == 0 {
		goto ej
	}
	hH = mM
ek:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(d == 59) != 0 {
		goto el
	}
em:
	Cf = m.G1
	if Cf != 0 {
		goto en
	}
	eJ = e + 32
eo:
	Cg = m.G1
	if base.B2i32(Cg == 0)|base.B2i32(d == 60) != 0 {
		goto ep
	}
	eK = eJ
eq:
	Cj = m.G1
	if Cj != 0 {
		goto er
	}
	eL = (br + 1) & 65535
es:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(d == 61) != 0 {
		goto et
	}
	hI = br
eu:
	Cn = m.G1
	if Cn == 0 {
		v = hI
		goto b
	}
	mO = bq
	mP = eK
	eM = eL
	mQ = hI
	mR = aK
	mS = cx
	eN = cy
	eO = cz
ev:
	Co = m.G1
	if Co == 0 {
		goto ew
	}
	eP = mO
	eQ = mP
	eR = mQ
	eS = mR
	cA = mS
ex:
	Cr = m.G1
	if base.B2i32(Cr == 0)|base.B2i32(d == 62) != 0 {
		goto ey
	}
ez:
	Ct = m.G1
	if Ct == 0 {
		goto eA
	}
	eT = b
	eU = eP
	hJ = eQ
	eV = eM
	hK = eR
	hL = eS
eB:
	Cv = m.G1
	if base.B2i32(Cv == 0)|base.B2i32(d == 63) != 0 {
		goto eC
	}
	hR = hK
eD:
	C6 = m.G1
	if C6 == 0 {
		v = hR
		goto b
	}
	N = eT
	m9 = eU
	bu = hJ
	aN = eV
	cC = hR
	ar = hL
	bv = cA
	bw = eN
	bx = eO
eE:
	C7 = m.G1
	if C7 == 0 {
		goto eF
	}
	hS = m9
eG:
	C8 = m.G1
	if base.B2i32(C8 == 0)|base.B2i32(d == 64) != 0 {
		goto eH
	}
eI:
	Da = m.G1
	if Da != 0 {
		goto eJ
	}
	eY = (cC + 1) & 65535
eK:
	Db = m.G1
	if base.B2i32(Db == 0)|base.B2i32(d == 65) != 0 {
		goto eL
	}
	by = cC
eM:
	DV = m.G1
	if DV == 0 {
		goto eN
	}
	e2 = eY
eO:
	DX = m.G1
	if e2 != 0 {
		goto eP
	}
	nf = 1
eQ:
	if nf != 0 {
		goto eR
	}
eS:
	D0 = m.G1
	if D0 != 0 {
		goto eT
	}
	e3 = e + 16
eU:
	D1 = m.G1
	if base.B2i32(D1 == 0)|base.B2i32(d == 67) != 0 {
		goto eV
	}
eW:
	EH = m.G1
	if EH == 0 {
		goto eX
	}
	ij = e3
	ik = bu
eY:
	EI = m.G1
	if base.B2i32(EI == 0)|base.B2i32(d == 68) != 0 {
		goto eZ
	}
	ns = by
e0:
	v = ns
b:
	EL = m.G1
	if EL == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 40
	nB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(Y)))
	nD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	nF = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	nH = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	nI = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	nJ = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	nK = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	nL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = nC
	x = nL
	O = nD
	P = nE
	Q = nF
	il = nG
	im = nH
	in = nI
	H = nJ
	I = nK
	goto N
a:
	EM = m.G2
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	*(*int32)(unsafe.Add(a, uint32(EN))) = p
	EO = m.G2
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(EO))) = EQ + 4
	ER = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ER)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = o
	ES = m.G2
	ET = m.G2
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	*(*int32)(unsafe.Add(a, uint32(ES))) = EU + 40
	m.StepsLeft = c
	return 0
O:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	d = nS
	goto P
Q:
	nU = m.G0
	io = nU - 48
	m.G0 = io
	ip = b + 196
	nV = *(*int32)(unsafe.Add(a, uint32(ip)))
	R = ip
	e = io
	D = nV - 32
	goto R
S:
	switch D {
	case 0:
		J = x
		jj = O
		jk = P
		B = Q
		F = R
		fD = D
		y = H
		C = I
		goto a7
	default:
		mO = x
		mP = O
		eM = P
		mQ = Q
		mR = R
		mS = D
		eN = H
		eO = I
		goto ev
	case 2:
		bB = x
		iU = O
		af = P
		aW = Q
		S = R
		ag = D
		ah = H
		ai = I
		goto aE
	case 6:
		gR = x
		gS = O
		gT = P
		ac = Q
		u = R
		w = D
		r = H
		s = I
		goto cU
	case 8, 27, 28, 29, 30, 36, 40, 41, 42, 43, 57, 63, 70, 72, 81, 82, 83, 95, 102, 103, 104, 105, 106, 113, 121, 124, 131, 137:
		ld = x
		dT = O
		dU = P
		gK = Q
		bX = R
		le = D
		bc = H
		bd = I
		goto cy
	case 13:
		bq = x
		mM = O
		eI = P
		br = Q
		aK = R
		cx = D
		cy = H
		cz = I
		goto ei
	case 37, 92:
	case 127:
		ao = x
		mE = O
		cu = P
		ap = Q
		aq = R
		cv = D
		aI = H
		aJ = I
		goto dS
	case 128, 129:
		kY = x
		dK = O
		bO = P
		bP = Q
		an = R
		bQ = D
		aE = H
		aF = I
		goto b8
	}
	goto T
U:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		f = b
		g = x
		h = O
		i = P
		j = Q
		k = R
		l = D
		n = H
		o = I
		p = 0
		goto a
	}
	goto V
W:
	ir = *(*int32)(unsafe.Add(a, uint32(b+188)))
	is = b + 32
	n0 = *(*int32)(unsafe.Add(a, uint32(is)))
	n1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	cI = is
	aT = n1
	e7 = base.B2i32(ir != n0)
	aU = ir
	goto X
Y:
	if e7 != 0 {
		goto e2
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if n3 == aT {
		it = b + 40
		n4 = *(*int32)(unsafe.Add(a, uint32(it)))
		iB = it
		E = n4
		fc = D
		cQ = H
		at = I
		goto ae
	}
e2:
	cJ = b + 4
	cK = b + 40
	cL = b + 364
	cM = aT - aU
	goto Z
aa:
	n6 = m.G1
	if n6 == 2 {
		goto e3
	}
	cO = cJ
	e8 = cL
	e9 = aU
	fa = cM
e4:
	of = m.G1
	og = m.G1
	if og == 2 {
		goto e5
	}
	iu = 0
e6:
	if base.B2i32(of == 0)|base.B2i32(iu == 0) != 0 {
		goto e7
	}
	iw = cO
e8:
	op = m.G1
	if op == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iy = 1
	oz = m.G1
	if oz == iy {
		f = b
		g = x
		h = cI
		i = aT
		j = cJ
		k = aU
		l = cK
		n = cL
		o = cM
		p = iy
		goto a
	}
	fb = ix
	goto ab
e3:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(cN)))
	oc = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	od = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = ob
	e8 = oc
	e9 = od
	fa = oe
	goto e4
fa:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = iv
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fa
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 16
	ix = 0
	goto m
e5:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	iu = om
	goto e6
e7:
	iv = 0
	m.StepsLeft = c - 1
	on = Fn11690(m, cO, e8, e9, fa, iv)
	a = m.M
	c = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		goto fa
	}
	iw = on
	goto e8
e9:
	ix = iw
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(cK))) = fb
	iz = b + 36
	*(*int32)(unsafe.Add(a, uint32(iz))) = aT
	*(*int32)(unsafe.Add(a, uint32(cI))) = aU
	iA = iz
	goto ad
af:
	oC = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(E) < uint32(oC) {
		goto fb
	}
	fd = 0
fc:
	iC = *(*int32)(unsafe.Add(a, uint32(b+288)))
	oF = *(*int32)(unsafe.Add(a, uint32(iC+12)))
	fe = base.B2i32(uint32(fd) < uint32(oF))
	ff = iC
	fg = fd
	goto ag
fb:
	oD = *(*int32)(unsafe.Add(a, uint32(b+304)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD+E<<2)))
	fd = oE
	goto fc
ah:
	if fe == 0 {
		goto fd
	}
fe:
	iE = *(*int32)(unsafe.Add(a, uint32(b+188)))
	oK = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iF = *(*int32)(unsafe.Add(a, uint32(b+192)))
	cR = iE - oK
	cS = iF - iE
	fi = 0
	fj = iF
	goto ai
fd:
	oH = *(*int32)(unsafe.Add(a, uint32(ff+8)))
	oI = *(*int32)(unsafe.Add(a, uint32(b+292)))
	iD = *(*int32)(unsafe.Add(a, uint32(oI+fg*24+16)))
	fh = oH - iD
	oJ = base.B2i32(fh != -1)
	if fh != -1 {
		iG = oJ
		iH = iD
		au = fh
		iI = fc
		goto al
	}
	goto fe
aj:
	m.StepsLeft = c - 1
	Fn11999(m, b, E, cR, cS, 0)
	a = m.M
	c = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		f = b
		g = x
		h = cR
		i = cS
		j = E
		k = fi
		l = fj
		n = cQ
		o = at
		p = 2
		goto a
	}
	goto ak
am:
	oO = *(*int32)(unsafe.Add(a, uint32(b+192)))
	iJ = *(*int32)(unsafe.Add(a, uint32(b+188)))
	iK = oO - iJ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iK
	oP = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iL = iJ - oP
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = iL
	av = iK
	cT = b + 364
	aw = iL
	goto an
ao:
	iM = 0
	oR = m.G1
	if oR == 2 {
		goto ff
	}
	cU = cT
	bz = E
fg:
	oY = m.G1
	if oY == 2 {
		goto fh
	}
	iO = iM
fi:
	o5 = m.G1
	o6 = m.G1
	if o6 != 0 {
		goto fj
	}
	iP = base.B2i32(bz == 0)
fk:
	if o5|iP == 0 {
		goto fl
	}
fm:
	o8 = m.G1
	iQ = 0
	if base.B2i32(o8 == iQ)|base.B2i32(iO == iQ) != 0 {
		goto fn
	}
fo:
	pa = m.G1
	if pa == 0 {
		goto fp
	}
fq:
	pb = m.G1
	if pb == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	pm = m.G1
	if pm == 1 {
		f = b
		g = x
		h = av
		i = cT
		j = E
		k = au
		l = aw
		n = cQ
		o = at
		p = 3
		goto a
	}
	cV = iS
	goto ap
ff:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 8
	oV = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(oV)))
	oW = *(*int32)(unsafe.Add(a, uint32(iN)))
	oX = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	cU = oW
	bz = oX
	goto fg
fs:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = 0
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = cU
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = bz
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 8
	iS = 0
	goto n
fh:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	iO = o4
	goto fi
fj:
	iP = iM
	goto fk
fl:
	o7 = *(*int32)(unsafe.Add(a, uint32(cU+8)))
	if uint32(bz) <= uint32(o7) {
		goto fq
	}
	goto fm
fn:
	m.StepsLeft = c - 1
	Fn12610(m, 25254621, 25299483, 310, 25182307)
	a = m.M
	c = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto fs
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	pc = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	iS = pc + bz<<3 - 8
	goto n
aq:
	po = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	aV = base.B2i32(po == 0)
	goto ar
as:
	if aV == 0 {
		goto ft
	}
fu:
	bA = b + 16
	goto at
ft:
	pq = *(*int32)(unsafe.Add(a, uint32(cV)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(pq))))
	pr = base.B2i32(iT == 95)
	if iT == 95 {
		fk = x
		cZ = pr
		goto j
	}
	goto fu
au:
	m.StepsLeft = c - 1
	pt = Fn11684(m, bA, x, E)
	a = m.M
	c = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		f = b
		g = x
		h = av
		i = bA
		j = E
		k = au
		l = aw
		n = aV
		o = at
		p = 4
		goto a
	}
	cW = pt
	goto av
aw:
	if cW != 0 {
		fk = cW
		cZ = bA
		goto j
	}
	cX = b + 4
	cY = b + 276
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn11702(m, cX, cY, aw, av, 221)
	a = m.M
	c = m.StepsLeft
	px = m.G1
	if px == 1 {
		f = b
		g = cX
		h = av
		i = cY
		j = E
		k = au
		l = aw
		n = aV
		o = at
		p = 5
		goto a
	}
	goto az
aA:
	c0 = fk
	goto aB
aC:
	m.StepsLeft = c - 1
	pA = Fn12159(m, b, c0, E, au)
	a = m.M
	c = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		f = b
		g = c0
		h = av
		i = cZ
		j = E
		k = au
		l = aw
		n = aV
		o = at
		p = 6
		goto a
	}
	fl = pA
	goto aD
aF:
	iV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = iV
	EV = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = EV
	fm = iV
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		f = b
		g = bB
		h = fm
		i = af
		j = aW
		k = S
		l = ag
		n = ah
		o = ai
		p = 7
		goto a
	}
	goto aI
aJ:
	pH = *(*int32)(unsafe.Add(a, uint32(S)))
	bC = base.B2i32(pH != 37)
	goto aK
aL:
	iW = pI
	goto aM
aN:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(d == 8) != 0 {
		goto fv
	}
fw:
	pL = m.G1
	if pL == 0 {
		goto fx
	}
	c1 = bB
	c2 = bC
fy:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 9) != 0 {
		goto fz
	}
	fn = aW
fA:
	pP = m.G1
	if pP == 0 {
		v = fn
		goto b
	}
	c3 = c1
	iX = c2
	c4 = fn
	goto aO
fv:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		f = b
		g = bB
		h = bC
		i = af
		j = aW
		k = S
		l = ag
		n = ah
		o = ai
		p = 8
		goto a
	}
	goto fw
fx:
	c1 = e + 32
	c2 = b + 184
	goto fy
fz:
	m.StepsLeft = c - 1
	pN = Fn12228(m, b, c1, 0, c2)
	a = m.M
	c = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		f = b
		g = c1
		h = c2
		i = af
		j = aW
		k = S
		l = ag
		n = ah
		o = ai
		p = 9
		goto a
	}
	fn = pN
	goto fA
aP:
	aX = iX
	goto aQ
aR:
	m.StepsLeft = c - 1
	pS = Fn12160(m, b, c3, 2, 223, aX)
	a = m.M
	c = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		f = b
		g = c3
		h = aX
		i = af
		j = c4
		k = S
		l = ag
		n = ah
		o = ai
		p = 10
		goto a
	}
	t = pS
	goto aS
aT:
	pV = *(*int32)(unsafe.Add(a, uint32(b+196)))
	c5 = base.B2i32(pV != 15)
	goto aU
aV:
	iY = pW
	goto aW
aX:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(d == 11) != 0 {
		goto fB
	}
fC:
	goto aY
fB:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		f = b
		g = c5
		h = aX
		i = af
		j = t
		k = S
		l = ag
		n = ah
		o = ai
		p = 11
		goto a
	}
	goto fC
aZ:
	c6 = c5
	goto a0
a1:
	c7 = 0
	p1 = m.G1
	if p1 == 2 {
		goto fD
	}
	Z = b
	fo = 37
	fp = 244
	c8 = c6
	fq = c7
	iZ = c7
	fr = c7
fE:
	qd = m.G1
	if qd == 2 {
		goto fF
	}
	fs = c7
fG:
	qk = m.G1
	if qk == 0 {
		goto fH
	}
	c9 = fo
	ft = iZ
fI:
	ql = m.G1
	if c9 != 0 {
		goto fJ
	}
	i1 = 1
fK:
	if i1 != 0 {
		goto fL
	}
fM:
	qp = m.G1
	if qp == 0 {
		goto fN
	}
	fu = c9
	fv = fq
	fw = ft
	fx = fr
fO:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(fs == 1) != 0 {
		goto fP
	}
fQ:
	qu = m.G1
	if qu == 0 {
		goto fR
	}
d:
	qF = m.G1
	if qF == 1 {
		f = b
		g = c6
		h = aX
		i = af
		j = t
		k = S
		l = ag
		n = ah
		o = ai
		p = 12
		goto a
	}
	goto a2
fD:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 28
	p5 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(p5)))
	p6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	p7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	p8 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	qa = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	qb = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	Z = p6
	fo = p7
	fp = p8
	c8 = p9
	fq = qc
	iZ = qa
	fr = qb
	goto fE
o:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = ja
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = i6
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = i8
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = i9
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = i7
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 28
	goto d
fF:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	fs = qj
	goto fG
fH:
	i0 = *(*int32)(unsafe.Add(a, uint32(Z+196)))
	c9 = base.B2i32(i0 != fo)
	ft = i0
	goto fI
fJ:
	i1 = ql
	goto fK
fL:
	qm = m.G1
	i2 = 0
	if base.B2i32(qm == i2)|base.B2i32(fs == i2) != 0 {
		goto fS
	}
fT:
	qo = m.G1
	if qo == 0 {
		goto d
	}
	goto fM
fS:
	m.StepsLeft = c - 1
	Fn12007(m, Z)
	a = m.M
	c = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		i6 = c9
		i7 = fq
		i8 = ft
		i9 = fr
		ja = 0
		goto o
	}
	goto fT
fN:
	i3 = 4
	i4 = *(*int32)(unsafe.Add(a, uint32(c8+i3)))
	qq = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	qr = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	fu = qr - i4
	fv = i4 - qq
	fw = Z + i3
	fx = Z + 276
	goto fO
fP:
	m.StepsLeft = c - 1
	Fn11702(m, fw, fx, fv, fu, fp)
	a = m.M
	c = m.StepsLeft
	i5 = 1
	qt = m.G1
	if qt == i5 {
		i6 = fu
		i7 = fv
		i8 = fw
		i9 = fx
		ja = i5
		goto o
	}
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(Z+184))) = 0
	qv = *(*int32)(unsafe.Add(a, uint32(Z+192)))
	*(*int32)(unsafe.Add(a, uint32(Z+188))) = qv
	goto d
a3:
	qH = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = qH
	EW = *(*int64)(unsafe.Add(a, uint32(b+184)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EW
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if fy != 53 {
		goto fU
	}
	qM = *(*int32)(unsafe.Add(a, uint32(t+40)))
	if qM == 0 {
		qN = *(*int32)(unsafe.Add(a, uint32(e)+40))
		fA = *(*int32)(unsafe.Add(a, uint32(e)+36))
		nu = 32
		jf = b + 172
		qO = *(*int32)(unsafe.Add(a, uint32(jf)))
		jg = fA - qO
		*(*int64)(unsafe.Add(a, uint32(t+36))) = base.I64_extend_i32_u(qN-fA)<<(uint(nu)%64) | base.I64_extend_i32_u(jg)
		jh = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(t+12))) = jh - fA
		*(*int32)(unsafe.Add(a, uint32(t+8))) = jg
		ji = *(*int32)(unsafe.Add(a, uint32(e)+20))
		qP = *(*int32)(unsafe.Add(a, uint32(jf)))
		*(*int64)(unsafe.Add(a, uint32(t+44))) = base.I64_extend_i32_u(jh-ji)<<(uint(nu)%64) | base.I64_extend_i32_u(ji-qP)
		v = t
		goto b
	}
p:
	da = e + 32
	db = e + 16
	fB = fy
	goto a4
fU:
	if fy != 7 {
		goto p
	}
	qI = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if qI != 0 {
		goto p
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	nt = 32
	jb = b + 172
	qK = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = fz - qK
	*(*int64)(unsafe.Add(a, uint32(t+40))) = base.I64_extend_i32_u(qJ-fz)<<(uint(nt)%64) | base.I64_extend_i32_u(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = jd - fz
	*(*int32)(unsafe.Add(a, uint32(t+8))) = jc
	je = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qL = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int64)(unsafe.Add(a, uint32(t+48))) = base.I64_extend_i32_u(jd-je)<<(uint(nt)%64) | base.I64_extend_i32_u(je-qL)
	v = t
	goto b
a5:
	m.StepsLeft = c - 1
	qR = Fn12228(m, b, da, t, db)
	a = m.M
	c = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		f = b
		g = da
		h = db
		i = af
		j = t
		k = fB
		l = ag
		n = ah
		o = ai
		p = 13
		goto a
	}
	fC = qR
	goto a6
a8:
	jl = b + 487
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(qW)
	jm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = jm
	EX = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = EX
	z = qV
	fE = jm
	goto a9
ba:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		f = b
		g = J
		h = z
		i = fE
		j = B
		k = F
		l = fD
		n = y
		o = C
		p = 14
		goto a
	}
	goto bb
bc:
	jn = *(*int32)(unsafe.Add(a, uint32(F)))
	K = jn
	aY = jn - 153
	goto bd
be:
	switch aY {
	case 0:
		jp = K
		jq = F
		de = aY
		goto bp
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		az = K
		aj = F
		fI = aY
		goto k
	case 13:
		dc = K
		fG = F
		dd = aY
		goto bm
	default:
	}
	q1 = base.B2i32(K == 2)
	if K == 2 {
		dr = K
		a4 = F
		a5 = q1
		goto l
	}
	jo = base.B2i32(K != 116)
	if K != 116 {
		az = K
		aj = F
		fI = jo
		goto k
	}
	bD = jo
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		f = b
		g = J
		h = z
		i = K
		j = B
		k = F
		l = bD
		n = y
		o = C
		p = 15
		goto a
	}
	goto bh
bi:
	bE = K
	goto bj
bk:
	m.StepsLeft = c - 1
	q6 = Fn12208(m, b, bE)
	a = m.M
	c = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		f = b
		g = J
		h = z
		i = bE
		j = B
		k = F
		l = bD
		n = y
		o = C
		p = 16
		goto a
	}
	fF = q6
	goto bl
bn:
	m.StepsLeft = c - 1
	ra = Fn12223(m, b, J)
	a = m.M
	c = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		f = b
		g = J
		h = z
		i = dc
		j = B
		k = fG
		l = dd
		n = y
		o = C
		p = 17
		goto a
	}
	fH = ra
	goto bo
bq:
	bF = e + 16
	df = (B + 1) & 65535
	goto br
bs:
	m.StepsLeft = c - 1
	Fn12047(m, bF, b, 52, 6, 238, df)
	a = m.M
	c = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		f = b
		g = J
		h = z
		i = bF
		j = B
		k = df
		l = de
		n = y
		o = C
		p = 18
		goto a
	}
	goto bt
bu:
	rh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = bF
	a3 = rh
	bJ = de
	goto c
bv:
	rj = *(*int32)(unsafe.Add(a, uint32(b+316)))
	rk = *(*int32)(unsafe.Add(a, uint32(b+320)))
	jr = rj + rk<<3
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	if js != 0 {
		goto fV
	}
fW:
	dh = 0
fX:
	if dh != 0 {
		dr = az
		a4 = aj
		a5 = dh
		goto l
	}
	di = dh
	goto bw
fV:
	fJ = js
	dg = jr + 5
fY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if rl != 0 {
		goto q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 31 < uint32(jt) {
		goto q
	}
	rm = *(*int32)(unsafe.Add(a, uint32(fJ<<2)+uint32(_consts[63])))
	if int32(uint32(rm)>>(uint(jt)%32))&1 != 0 {
		dh = fJ
		goto fX
	}
q:
	ju = *(*int32)(unsafe.Add(a, uint32(dg-13)))
	if ju != 0 {
		fJ = ju
		dg = dg - 8
		goto fY
	}
	goto fW
bx:
	bG = 0
	ro = m.G1
	if ro == 2 {
		goto fZ
	}
	aZ = b
	dj = aj
	fK = 235
	dk = az
	jv = bG
	jw = bG
	jx = bG
	jy = bG
f0:
	rB = m.G1
	if rB == 2 {
		goto f1
	}
	fL = bG
f2:
	rI = m.G1
	if rI == 0 {
		goto f3
	}
	bH = dj
	fN = jv
	a0 = jw
	dl = jx
	fO = jy
f4:
	rN = m.G1
	jA = 0
	if base.B2i32(rN == jA)|base.B2i32(fL == jA) != 0 {
		goto f5
	}
f6:
	rP = m.G1
	if rP == 0 {
		goto f7
	}
	fP = aZ
	fQ = bH
	fR = dk
	fS = dl
f8:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fL == 1) != 0 {
		goto f9
	}
ga:
	rS = m.G1
	if rS == 0 {
		goto gb
	}
r:
	r2 = m.G1
	if r2 == 1 {
		f = b
		g = J
		h = z
		i = az
		j = B
		k = aj
		l = di
		n = y
		o = C
		p = 19
		goto a
	}
	goto by
fZ:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 32
	rs = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(rs)))
	rt = *(*int32)(unsafe.Add(a, uint32(ak)))
	ru = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	rw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	rx = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ry = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	rz = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	rA = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	aZ = rt
	dj = ru
	fK = rv
	dk = rw
	jv = rA
	jw = rx
	jx = ry
	jy = rz
	goto f0
s:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = jG
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = jC
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = jF
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = fO
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = fN
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 32
	goto r
f1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	fL = rH
	goto f2
f3:
	rJ = m.G0
	fM = rJ - 16
	m.G0 = fM
	rK = *(*int32)(unsafe.Add(a, uint32(aZ+172)))
	jz = 8
	rL = *(*int32)(unsafe.Add(a, uint32(dj+jz)))
	rM = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	bH = rM
	fN = fM + jz
	a0 = fM
	dl = rK
	fO = rL
	goto f4
f5:
	m.StepsLeft = c - 1
	Fn12316(m, fN, dk)
	a = m.M
	c = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		jC = aZ
		jD = bH
		jE = dk
		jF = dl
		jG = 0
		goto s
	}
	goto f6
f7:
	EY = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(a0))) = EY
	fP = aZ + 276
	fQ = fO - bH
	fR = aZ + 4
	fS = bH - dl
	goto f8
f9:
	m.StepsLeft = c - 1
	Fn11708(m, fR, fP, fS, fQ, fK, a0)
	a = m.M
	c = m.StepsLeft
	jB = 1
	rR = m.G1
	if rR == jB {
		jC = fP
		jD = fQ
		jE = fR
		jF = fS
		jG = jB
		goto s
	}
	goto ga
gb:
	m.G0 = a0 + 16
	goto r
bz:
	jH = 0
	r4 = m.G1
	if r4 == 2 {
		goto gc
	}
	a1 = b
	fT = B
gd:
	sb = m.G1
	if sb == 2 {
		goto ge
	}
	fU = jH
gf:
	si = m.G1
	sj = m.G1
	if sj != 0 {
		goto gg
	}
	sk = *(*int32)(unsafe.Add(a, uint32(a1+196)))
	jJ = base.B2i32(sk != 68)
gh:
	if jJ != 0 {
		goto gi
	}
	jK = 1
gj:
	if jK != 0 {
		goto gk
	}
	fV = a1
gl:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(fU == 1) != 0 {
		goto gm
	}
e:
	sA = m.G1
	if sA == 1 {
		f = b
		g = J
		h = z
		i = az
		j = B
		k = aj
		l = di
		n = y
		o = C
		p = 20
		goto a
	}
	goto bA
gc:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 8
	r8 = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(r8)))
	r9 = *(*int32)(unsafe.Add(a, uint32(jI)))
	sa = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	a1 = r9
	fT = sa
	goto gd
t:
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = jQ
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 4
	sw = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jP
	*(*int32)(unsafe.Add(a, uint32(jR)+4)) = fT
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 8
	goto e
ge:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	fU = sh
	goto gf
gg:
	jJ = jH
	goto gh
gi:
	jK = si
	goto gj
gk:
	sl = m.G1
	jL = 0
	if base.B2i32(sl == jL)|base.B2i32(fU == jL) != 0 {
		goto gn
	}
	jN = a1
gp:
	so = m.G1
	if so == 0 {
		goto e
	}
	fV = jN
	goto gl
gn:
	jM = 0
	m.StepsLeft = c - 1
	sm = Fn12049(m, a1, fT, jM)
	a = m.M
	c = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		jP = a1
		jQ = jM
		goto t
	}
	jN = sm
	goto gp
gm:
	m.StepsLeft = c - 1
	Fn12007(m, fV)
	a = m.M
	c = m.StepsLeft
	jO = 1
	sq = m.G1
	if sq == jO {
		jP = fV
		jQ = jO
		goto t
	}
	goto e
bB:
	jS = *(*int32)(unsafe.Add(a, uint32(b+188)))
	sC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	jT = *(*int32)(unsafe.Add(a, uint32(b+192)))
	dm = jS - sC
	dn = jT - jS
	fW = jT
	goto bC
bD:
	fX = 0
	sE = m.G1
	if sE == 2 {
		goto gq
	}
	do = b
	jU = fX
	jV = fX
gr:
	sM = m.G1
	if sM == 2 {
		goto gs
	}
	jW = fX
gt:
	sT = m.G1
	if sT == 0 {
		goto gu
	}
	dp = do
	fZ = jU
	dq = jV
gv:
	sX = m.G1
	jZ = 0
	if base.B2i32(sX == jZ)|base.B2i32(jW == jZ) != 0 {
		goto gw
	}
	j0 = dp
gx:
	s0 = m.G1
	if s0 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ta = m.G1
	if ta == 1 {
		f = b
		g = J
		h = z
		i = dm
		j = B
		k = dn
		l = fW
		n = y
		o = C
		p = 21
		goto a
	}
	j2 = j1
	goto bE
gq:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 12
	sI = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(sI)))
	sJ = *(*int32)(unsafe.Add(a, uint32(fY)))
	sK = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	do = sJ
	jU = sL
	jV = sK
	goto gr
gz:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = f0
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = dp
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = fZ
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 12
	j1 = 0
	goto u
gs:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 4
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	jW = sS
	goto gt
gu:
	sU = m.G0
	a2 = sU - 16
	m.G0 = a2
	jX = do + 28
	sV = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = sV + 1
	*(*int32)(unsafe.Add(a, uint32(jX))) = jY
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dm
	sW = *(*int32)(unsafe.Add(a, uint32(do)))
	EZ = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a2))) = EZ
	dp = sW
	fZ = jY
	dq = a2
	goto gv
gw:
	f0 = 0
	m.StepsLeft = c - 1
	sY = Fn11797(m, dp, fZ, f0, dq, f0)
	a = m.M
	c = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		goto gz
	}
	j0 = sY
	goto gx
gy:
	m.G0 = dq + 16
	j1 = j0
	goto u
bF:
	j3 = tb
	goto bG
bI:
	ds = J
	goto bJ
bK:
	j4 = 2
	dt = 0
	te = m.G1
	if te == j4 {
		goto gA
	}
	aa = b
	f2 = j4
	f3 = 243
	du = ds
	f4 = dt
	j5 = dt
	f5 = dt
gB:
	tq = m.G1
	if tq == 2 {
		goto gC
	}
	f6 = dt
gD:
	tx = m.G1
	if tx == 0 {
		goto gE
	}
	dv = f2
	f7 = j5
gF:
	ty = m.G1
	if dv != 0 {
		goto gG
	}
	j7 = 1
gH:
	if j7 != 0 {
		goto gI
	}
gJ:
	tC = m.G1
	if tC == 0 {
		goto gK
	}
	f8 = dv
	f9 = f4
	ga = f7
	gb = f5
gL:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(f6 == 1) != 0 {
		goto gM
	}
gN:
	tH = m.G1
	if tH == 0 {
		goto gO
	}
f:
	tS = m.G1
	if tS == 1 {
		f = b
		g = ds
		h = z
		i = dr
		j = B
		k = a4
		l = a5
		n = y
		o = C
		p = 22
		goto a
	}
	goto bL
gA:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 28
	ti = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = *(*int32)(unsafe.Add(a, uint32(aA)))
	tk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	tm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	tn = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	to = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	tp = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	aa = tj
	f2 = tk
	f3 = tl
	du = tm
	f4 = tp
	j5 = tn
	f5 = to
	goto gB
v:
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = kg
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 4
	tO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = kc
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ke
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = kf
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = kd
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 28
	goto f
gC:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 4
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	f6 = tw
	goto gD
gE:
	j6 = *(*int32)(unsafe.Add(a, uint32(aa+196)))
	dv = base.B2i32(j6 != f2)
	f7 = j6
	goto gF
gG:
	j7 = ty
	goto gH
gI:
	tz = m.G1
	j8 = 0
	if base.B2i32(tz == j8)|base.B2i32(f6 == j8) != 0 {
		goto gP
	}
gQ:
	tB = m.G1
	if tB == 0 {
		goto f
	}
	goto gJ
gP:
	m.StepsLeft = c - 1
	Fn12007(m, aa)
	a = m.M
	c = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		kc = dv
		kd = f4
		ke = f7
		kf = f5
		kg = 0
		goto v
	}
	goto gQ
gK:
	j9 = 4
	ka = *(*int32)(unsafe.Add(a, uint32(du+j9)))
	tD = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	tE = *(*int32)(unsafe.Add(a, uint32(du+8)))
	f8 = tE - ka
	f9 = ka - tD
	ga = aa + j9
	gb = aa + 276
	goto gL
gM:
	m.StepsLeft = c - 1
	Fn11702(m, ga, gb, f9, f8, f3)
	a = m.M
	c = m.StepsLeft
	kb = 1
	tG = m.G1
	if tG == kb {
		kc = f8
		kd = f9
		ke = ga
		kf = gb
		kg = kb
		goto v
	}
	goto gN
gO:
	*(*int32)(unsafe.Add(a, uint32(aa+184))) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(aa+192)))
	*(*int32)(unsafe.Add(a, uint32(aa+188))) = tI
	goto f
bM:
	bK = e + 32
	bL = b + 184
	goto bN
bO:
	dw = 0
	tV = m.G1
	if tV == 2 {
		goto gR
	}
	bM = b
	dx = bK
	dy = bL
	kh = dw
	ki = dw
	kj = dw
gS:
	t6 = m.G1
	if t6 == 2 {
		goto gT
	}
	kk = dw
gU:
	ud = m.G1
	if ud == 0 {
		goto gV
	}
	dA = bM
	gd = dx
	ge = dy
	dB = kh
	gf = ki
	gg = kj
gW:
	uh = m.G1
	kt = 0
	if base.B2i32(uh == kt)|base.B2i32(kk == kt) != 0 {
		goto gX
	}
	ku = dA
gY:
	uk = m.G1
	if uk == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	uu = m.G1
	if uu == 1 {
		f = b
		g = bK
		h = z
		i = bL
		j = B
		k = a4
		l = a5
		n = y
		o = C
		p = 23
		goto a
	}
	gh = kv
	goto bP
gR:
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 24
	tZ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t1 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	t3 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	t5 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	bM = t0
	dx = t5
	dy = t1
	kh = t2
	ki = t3
	kj = t4
	goto gS
g0:
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = dC
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 4
	uq = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dA
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = gg
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 24
	kv = 0
	goto w
gT:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 4
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	kk = uc
	goto gU
gV:
	dz = m.G0
	A = dz + -64
	m.G0 = A
	kl = bM + 28
	ue = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = ue + 1
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	kn = 8
	ko = *(*int32)(unsafe.Add(a, uint32(dy+kn)))
	kp = 4
	gc = *(*int32)(unsafe.Add(a, uint32(dx+kp)))
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = ko - gc
	kq = *(*int32)(unsafe.Add(a, uint32(bM+172)))
	kr = gc - kq
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = kr
	uf = *(*int32)(unsafe.Add(a, uint32(dx+kn)))
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = uf - gc
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(dy+kp)))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = ko - ks
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ks - kq
	nv = 0
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = nv
	ug = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = nv
	E0 = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A))) = E2
	dA = ug
	gd = dz + -40
	ge = dz + -48
	dB = A
	gf = dz + -56
	gg = km
	goto gW
gX:
	dC = 0
	m.StepsLeft = c - 1
	ui = Fn11811(m, dA, gg, dC, gd, dC, ge, dC, gf, dB)
	a = m.M
	c = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		goto g0
	}
	ku = ui
	goto gY
gZ:
	m.G0 = dB - -64
	kv = ku
	goto w
bR:
	a9 = kw
	goto bS
bT:
	m.StepsLeft = c - 1
	uy = Fn12222(m, b, dD, a8, a9)
	a = m.M
	c = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		f = b
		g = dD
		h = z
		i = a9
		j = dE
		k = a8
		l = bN
		n = y
		o = C
		p = 24
		goto a
	}
	am = uy
	goto bU
bV:
	uB = *(*int32)(unsafe.Add(a, uint32(b+196)))
	dF = base.B2i32(uB != 15)
	goto bW
bX:
	kx = uC
	goto bY
bZ:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(d == 25) != 0 {
		goto g1
	}
g2:
	goto b0
g1:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		f = b
		g = dF
		h = z
		i = a9
		j = am
		k = a8
		l = bN
		n = y
		o = C
		p = 25
		goto a
	}
	goto g2
b1:
	dG = dF
	goto b2
b3:
	ky = 2
	dH = 0
	uH = m.G1
	if uH == ky {
		goto g3
	}
	ab = b
	gi = ky
	gj = 243
	dI = dG
	gk = dH
	kz = dH
	gl = dH
g4:
	uT = m.G1
	if uT == 2 {
		goto g5
	}
	gm = dH
g6:
	u0 = m.G1
	if u0 == 0 {
		goto g7
	}
	dJ = gi
	gn = kz
g8:
	u1 = m.G1
	if dJ != 0 {
		goto g9
	}
	kB = 1
ha:
	if kB != 0 {
		goto hb
	}
hc:
	u5 = m.G1
	if u5 == 0 {
		goto hd
	}
	gp = dJ
	gq = gk
	gr = gn
	gs = gl
he:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(gm == 1) != 0 {
		goto hf
	}
hg:
	va = m.G1
	if va == 0 {
		goto hh
	}
g:
	vl = m.G1
	if vl == 1 {
		f = b
		g = dG
		h = z
		i = a9
		j = am
		k = a8
		l = bN
		n = y
		o = C
		p = 26
		goto a
	}
	goto b4
g3:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 28
	uL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(aC)))
	uN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	uQ = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	ab = uM
	gi = uN
	gj = uO
	dI = uP
	gk = uS
	kz = uQ
	gl = uR
	goto g4
x:
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = kK
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg + 4
	vh = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ab
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = kI
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = kJ
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = kH
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 28
	goto g
g5:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	gm = uZ
	goto g6
g7:
	kA = *(*int32)(unsafe.Add(a, uint32(ab+196)))
	dJ = base.B2i32(kA != gi)
	gn = kA
	goto g8
g9:
	kB = u1
	goto ha
hb:
	u2 = m.G1
	kC = 0
	if base.B2i32(u2 == kC)|base.B2i32(gm == kC) != 0 {
		goto hi
	}
hj:
	u4 = m.G1
	if u4 == 0 {
		goto g
	}
	goto hc
hi:
	m.StepsLeft = c - 1
	Fn12007(m, ab)
	a = m.M
	c = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		kG = dJ
		kH = gk
		kI = gn
		kJ = gl
		kK = 0
		goto x
	}
	goto hj
hd:
	kD = 4
	kE = *(*int32)(unsafe.Add(a, uint32(dI+kD)))
	u6 = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	u7 = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	gp = u7 - kE
	gq = kE - u6
	gr = ab + kD
	gs = ab + 276
	goto he
hf:
	m.StepsLeft = c - 1
	Fn11702(m, gr, gs, gq, gp, gj)
	a = m.M
	c = m.StepsLeft
	kF = 1
	u9 = m.G1
	if u9 == kF {
		kG = gp
		kH = gq
		kI = gr
		kJ = gs
		kK = kF
		goto x
	}
	goto hg
hh:
	*(*int32)(unsafe.Add(a, uint32(ab+184))) = 0
	vb = *(*int32)(unsafe.Add(a, uint32(ab+192)))
	*(*int32)(unsafe.Add(a, uint32(ab+188))) = vb
	goto g
b5:
	gt = *(*int32)(unsafe.Add(a, uint32(b+188)))
	kL = *(*int32)(unsafe.Add(a, uint32(b+192)))
	vn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	nw = 32
	gv = b + 172
	vo = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = gu - vo
	*(*int64)(unsafe.Add(a, uint32(am+32))) = base.I64_extend_i32_u(vn-gu)<<(uint(nw)%64) | base.I64_extend_i32_u(gw)
	*(*int32)(unsafe.Add(a, uint32(am+12))) = kL - gu
	*(*int32)(unsafe.Add(a, uint32(am+8))) = gw
	kM = am + 40
	vp = *(*int32)(unsafe.Add(a, uint32(gv)))
	kN = gt - vp
	*(*int64)(unsafe.Add(a, uint32(kM))) = base.I64_extend_i32_u(kL-gt)<<(uint(nw)%64) | base.I64_extend_i32_u(kN)
	kO = kM
	kP = kN
	kQ = gt
	kR = gv
	kS = gw
	goto b6
b7:
	*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(z)
	v = gx
	goto b
b9:
	kZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = kZ
	E3 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E3
	gy = kZ
	goto ca
cb:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		f = b
		g = gy
		h = dK
		i = bO
		j = bP
		k = an
		l = bQ
		n = aE
		o = aF
		p = 27
		goto a
	}
	goto cc
cd:
	vv = *(*int32)(unsafe.Add(a, uint32(an)))
	dL = vv - 40
	goto ce
cf:
	switch dL {
	case 0, 19, 20, 21, 22, 28, 32, 33, 34, 35, 49, 55, 62, 64, 73, 74, 75, 87, 94, 95, 96, 97, 98, 105, 113, 116, 123, 129:
	default:
		k0 = dL
		k1 = dK
		goto ck
	}
	bR = e + 16
	bS = (bP + 1) & 65535
	goto cg
ch:
	m.StepsLeft = c - 1
	Fn12047(m, bR, b, 52, 4, 231, bS)
	a = m.M
	c = m.StepsLeft
	vy = m.G1
	if vy == 1 {
		f = b
		g = bR
		h = bS
		i = bO
		j = bP
		k = an
		l = bQ
		n = aE
		o = aF
		p = 28
		goto a
	}
	goto ci
cj:
	vA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	lc = bR
	gF = bS
	gG = bO
	gH = an
	gI = bQ
	dR = vA
	goto ct
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	k2 = b + 172
	vC = *(*int32)(unsafe.Add(a, uint32(k2)))
	vD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dM = b + 4
	bT = b + 276
	ba = vD - gz
	bU = gz
	bV = k2
	bW = gz - vC
	goto cm
cn:
	m.StepsLeft = c - 1
	Fn11702(m, dM, bT, bW, ba, 231)
	a = m.M
	c = m.StepsLeft
	vF = m.G1
	if vF == 1 {
		f = b
		g = dM
		h = bT
		i = ba
		j = bU
		k = bV
		l = bW
		n = aE
		o = aF
		p = 29
		goto a
	}
	goto co
cp:
	vH = *(*int32)(unsafe.Add(a, uint32(bV)))
	dN = bU - vH
	goto cq
cr:
	gA = 0
	vJ = m.G1
	if vJ == 2 {
		goto hk
	}
	dO = b
	k3 = gA
	k4 = gA
hl:
	vR = m.G1
	if vR == 2 {
		goto hm
	}
	k5 = gA
hn:
	vY = m.G1
	if vY == 0 {
		goto ho
	}
	dP = dO
	gC = k3
	dQ = k4
hp:
	v2 = m.G1
	k8 = 0
	if base.B2i32(v2 == k8)|base.B2i32(k5 == k8) != 0 {
		goto hq
	}
	k9 = dP
hr:
	v5 = m.G1
	if v5 == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wf = m.G1
	if wf == 1 {
		f = b
		g = dN
		h = bT
		i = ba
		j = bU
		k = bV
		l = bW
		n = aE
		o = aF
		p = 30
		goto a
	}
	lb = la
	goto cs
hk:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 12
	vN = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = *(*int32)(unsafe.Add(a, uint32(gB)))
	vP = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	dO = vO
	k3 = vQ
	k4 = vP
	goto hl
ht:
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = gD
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa + 4
	wb = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = dP
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = gC
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 12
	la = 0
	goto y
hm:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	k5 = vX
	goto hn
ho:
	vZ = m.G0
	bb = vZ - 16
	m.G0 = bb
	k6 = dO + 28
	v0 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = v0 + 1
	*(*int32)(unsafe.Add(a, uint32(k6))) = k7
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = dN
	v1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	E4 = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(bb))) = E4
	dP = v1
	gC = k7
	dQ = bb
	goto hp
hq:
	gD = 0
	m.StepsLeft = c - 1
	v3 = Fn11797(m, dP, gC, gD, dQ, gD)
	a = m.M
	c = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		goto ht
	}
	k9 = v3
	goto hr
hs:
	m.G0 = dQ + 16
	la = k9
	goto y
cu:
	dS = lc
	goto cv
cw:
	m.StepsLeft = c - 1
	wi = Fn12071(m, b, 0, dS, dR)
	a = m.M
	c = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		f = b
		g = dS
		h = gF
		i = gG
		j = dR
		k = gH
		l = gI
		n = aE
		o = aF
		p = 31
		goto a
	}
	gJ = wi
	goto cx
cz:
	lf = gK + 1
	be = lf
	dV = lf & 65535
	bf = e + 32
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn12047(m, bf, b, 52, dT, dU, dV)
	a = m.M
	c = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		f = b
		g = be
		h = dT
		i = dU
		j = dV
		k = bX
		l = bf
		n = bc
		o = bd
		p = 32
		goto a
	}
	goto cC
cD:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if gL == 87 {
		goto hu
	}
	if gL != 144 {
		gM = gL
		gN = bf
		goto z
	}
	wp = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	if wp != 0 {
		goto hv
	}
	lg = 1
hw:
	bY = lg
hx:
	wq = *(*int32)(unsafe.Add(a, uint32(aG+36)))
	if bY != wq {
		gM = bY
		gN = bf
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	wr = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(bY+(lh+wr)-1))))
	if ws == 58 {
		v = aG
		goto b
	}
	gM = bY
	gN = lh
z:
	li = *(*int32)(unsafe.Add(a, uint32(bX)))
	wt = base.B2i32(1 < uint32(li-47))
	if 1 < uint32(li-47) {
		v = aG
		goto b
	}
	gO = wt
	bZ = gM
	bg = aG
	b0 = gN
	goto cE
hu:
	bY = 2
	goto hx
hv:
	lg = 2
	goto hw
cF:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		f = b
		g = be
		h = gO
		i = bZ
		j = bg
		k = bX
		l = b0
		n = bc
		o = bd
		p = 33
		goto a
	}
	goto cG
cH:
	wx = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = wx
	E5 = *(*int64)(unsafe.Add(a, uint32(b+184)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E5
	wy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	dW = wy - 40
	dX = 0
	goto cI
cJ:
	switch dW {
	case 0, 19, 20, 21, 22, 28, 32, 33, 34, 35, 49, 55, 62, 64, 73, 74, 75, 87, 94, 95, 96, 97, 98, 105, 113, 116, 123, 129:
	default:
		lk = be
		gP = dW
		d0 = dX
		goto cP
	}
	dY = be & 65535
	dZ = e + 16
	goto cK
cL:
	m.StepsLeft = c - 1
	Fn12047(m, dZ, b, 52, 4, 231, dY)
	a = m.M
	c = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		f = b
		g = dY
		h = dZ
		i = bZ
		j = bg
		k = dX
		l = b0
		n = bc
		o = bd
		p = 34
		goto a
	}
	goto cM
cN:
	wD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	lj = wD
	goto cO
cQ:
	d1 = lk
	goto cR
cS:
	m.StepsLeft = c - 1
	wG = Fn12071(m, b, bg, d1, d0)
	a = m.M
	c = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		f = b
		g = d1
		h = gP
		i = bZ
		j = bg
		k = d0
		l = b0
		n = bc
		o = bd
		p = 35
		goto a
	}
	gQ = wG
	goto cT
cV:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		f = b
		g = gR
		h = gS
		i = gT
		j = ac
		k = u
		l = w
		n = r
		o = s
		p = 36
		goto a
	}
	goto cW
cX:
	wM = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = wM
	ll = b + 184
	E6 = *(*int64)(unsafe.Add(a, uint32(ll)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E6
	lm = *(*int32)(unsafe.Add(a, uint32(u)))
	L = lm - 41
	G = lm
	q = ll
	goto cY
cZ:
	switch L {
	case 0:
		he = L
		ee = G
		cc = ac
		goto dm
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 29:
		mi = L
		mj = G
		mk = ac
		goto dH
	case 22:
		hl = L
		ej = G
		ci = ac
		goto dv
	case 28:
	case 30:
		g7 = L
		b6 = ac
		goto dd
	default:
		mf = L
		co = G
		hs = ac
		goto dE
	}
	goto c0
c1:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		f = b
		g = L
		h = G
		i = q
		j = ac
		k = u
		l = w
		n = r
		o = s
		p = 37
		goto a
	}
	goto c2
c3:
	m.StepsLeft = c - 1
	wR = Fn12077(m, b, q)
	a = m.M
	c = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		f = b
		g = L
		h = G
		i = q
		j = ac
		k = u
		l = w
		n = r
		o = s
		p = 38
		goto a
	}
	bh = wR
	goto c4
c5:
	ln = wT
	goto c6
c7:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(d == 39) != 0 {
		goto hy
	}
hz:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(d == 40) != 0 {
		goto hA
	}
	lv = bh
hB:
	d5 = lv
	goto c8
hy:
	d2 = 0
	wV = m.G1
	if wV == 2 {
		goto hC
	}
	b1 = b
	d3 = q
	gU = 194
	lo = d2
	lp = d2
	lq = d2
hD:
	w6 = m.G1
	if w6 == 2 {
		goto hE
	}
	lr = d2
hF:
	xd = m.G1
	if xd == 0 {
		goto hG
	}
	gX = b1
	gY = d3
	d4 = lo
	gZ = lp
	g0 = lq
hH:
	xh = m.G1
	lu = 0
	if base.B2i32(xh == lu)|base.B2i32(lr == lu) != 0 {
		goto hI
	}
hJ:
	xj = m.G1
	if xj == 0 {
		goto hK
	}
A:
	xt = m.G1
	if xt == 1 {
		f = b
		g = L
		h = G
		i = q
		j = bh
		k = u
		l = w
		n = r
		o = s
		p = 39
		goto a
	}
	goto hz
hC:
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY - 24
	wZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	w1 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	w3 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	w4 = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	w5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	b1 = w0
	d3 = w5
	gU = w1
	lo = w2
	lp = w3
	lq = w4
	goto hD
hL:
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = 0
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 4
	xp = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = gX
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = gZ
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = g0
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 24
	goto A
hE:
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 - 4
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	lr = xc
	goto hF
hG:
	xe = m.G0
	bj = xe - 16
	m.G0 = bj
	ls = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	gV = ls - bk
	xf = *(*int32)(unsafe.Add(a, uint32(b1+172)))
	if bk == ls {
		goto hM
	}
	m.StepsLeft = c - 1
	xg = Fn11925(m, bk, 0, gV)
	a = m.M
	c = m.StepsLeft
	gW = xg
hN:
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bk
	if gW != 0 {
		goto hO
	}
	lt = gV
hP:
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = lt
	E7 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bj))) = E7
	gX = b1 + 276
	gY = b1 + 4
	d4 = bj
	gZ = gV
	g0 = bk - xf
	goto hH
hM:
	gW = 0
	goto hN
hO:
	lt = gW - bk
	goto hP
hI:
	m.StepsLeft = c - 1
	Fn11708(m, gY, gX, g0, gZ, gU, d4)
	a = m.M
	c = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		goto hL
	}
	goto hJ
hK:
	m.G0 = d4 + 16
	goto A
hA:
	m.StepsLeft = c - 1
	xv = Fn12230(m, b, q)
	a = m.M
	c = m.StepsLeft
	xw = m.G1
	if xw == 1 {
		f = b
		g = L
		h = G
		i = q
		j = bh
		k = u
		l = w
		n = r
		o = s
		p = 40
		goto a
	}
	lv = xv
	goto hB
c9:
	d6 = L
	goto da
db:
	g1 = 0
	xz = m.G1
	if xz == 2 {
		goto hQ
	}
	b3 = b
	d7 = d6
	b4 = d5
	lw = g1
	lx = g1
hR:
	xJ = m.G1
	if xJ == 2 {
		goto hS
	}
	ly = g1
hT:
	xQ = m.G1
	if xQ == 0 {
		goto hU
	}
	d8 = b3
	g4 = d7
	d9 = lw
	g5 = lx
hV:
	xY = m.G1
	lC = 0
	if base.B2i32(xY == lC)|base.B2i32(ly == lC) != 0 {
		goto hW
	}
	lE = d8
hX:
	x1 = m.G1
	if x1 == 0 {
		goto hY
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	yb = m.G1
	if yb == 1 {
		f = b
		g = d6
		h = G
		i = q
		j = d5
		k = u
		l = w
		n = r
		o = s
		p = 41
		goto a
	}
	g6 = lF
	goto dc
hQ:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 20
	xD = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(xD)))
	xE = *(*int32)(unsafe.Add(a, uint32(b2)))
	xF = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	xH = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	xI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = xE
	d7 = xI
	b4 = xF
	lw = xG
	lx = xH
	goto hR
hZ:
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = lD
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 4
	x7 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = d8
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = g5
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 20
	lF = 0
	goto B
hS:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 4
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	ly = xP
	goto hT
hU:
	xR = m.G0
	T = xR - 32
	m.G0 = T
	lz = b3 + 28
	xS = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = xS + 1
	*(*int32)(unsafe.Add(a, uint32(lz))) = lA
	g2 = 8
	xT = *(*int32)(unsafe.Add(a, uint32(d7+g2)))
	lB = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = xT - lB
	xU = *(*int32)(unsafe.Add(a, uint32(b3+172)))
	g3 = lB - xU
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = g3
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = g3
	xV = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	xW = *(*int32)(unsafe.Add(a, uint32(b4+g2)))
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = xV + xW - g3
	xX = *(*int32)(unsafe.Add(a, uint32(b3)))
	E8 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = E9
	d8 = xX
	g4 = T + g2
	d9 = T
	g5 = lA
	goto hV
hW:
	lD = 0
	m.StepsLeft = c - 1
	xZ = Fn11860(m, d8, g5, lD, g4, b4, d9)
	a = m.M
	c = m.StepsLeft
	x0 = m.G1
	if x0 == 1 {
		goto hZ
	}
	lE = xZ
	goto hX
hY:
	m.G0 = d9 + 32
	lF = lE
	goto B
de:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		f = b
		g = g7
		h = G
		i = q
		j = b6
		k = u
		l = w
		n = r
		o = s
		p = 42
		goto a
	}
	goto df
dg:
	b7 = g7
	goto dh
di:
	m.StepsLeft = c - 1
	yh = Fn12086(m, b, q)
	a = m.M
	c = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		f = b
		g = b7
		h = G
		i = q
		j = b6
		k = u
		l = w
		n = r
		o = s
		p = 43
		goto a
	}
	ea = yh
	goto dj
dk:
	g8 = 0
	yk = m.G1
	if yk == 2 {
		goto h0
	}
	b9 = b
	eb = b7
	ca = ea
	lG = g8
	lH = g8
h1:
	yu = m.G1
	if yu == 2 {
		goto h2
	}
	lI = g8
h3:
	yB = m.G1
	if yB == 0 {
		goto h4
	}
	ec = b9
	hb = eb
	ed = lG
	hc = lH
h5:
	yJ = m.G1
	lM = 0
	if base.B2i32(yJ == lM)|base.B2i32(lI == lM) != 0 {
		goto h6
	}
	lO = ec
h7:
	yM = m.G1
	if yM == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	yW = m.G1
	if yW == 1 {
		f = b
		g = b7
		h = ea
		i = q
		j = b6
		k = u
		l = w
		n = r
		o = s
		p = 44
		goto a
	}
	hd = lP
	goto dl
h0:
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn - 20
	yo = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(yo)))
	yp = *(*int32)(unsafe.Add(a, uint32(b8)))
	yq = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	yr = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ys = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	yt = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = yp
	eb = yt
	ca = yq
	lG = yr
	lH = ys
	goto h1
h9:
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = lN
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 4
	yS = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ec
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = hc
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV + 20
	lP = 0
	goto C
h2:
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx - 4
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	lI = yA
	goto h3
h4:
	yC = m.G0
	U = yC - 32
	m.G0 = U
	lJ = b9 + 28
	yD = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = yD + 1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK
	g9 = 8
	yE = *(*int32)(unsafe.Add(a, uint32(eb+g9)))
	lL = *(*int32)(unsafe.Add(a, uint32(eb+4)))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = yE - lL
	yF = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	ha = lL - yF
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = ha
	yG = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	yH = *(*int32)(unsafe.Add(a, uint32(ca+g9)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = yG + yH - ha
	yI = *(*int32)(unsafe.Add(a, uint32(b9)))
	Fa = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(U))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = Fb
	ec = yI
	hb = U + g9
	ed = U
	hc = lK
	goto h5
h6:
	lN = 0
	m.StepsLeft = c - 1
	yK = Fn11860(m, ec, hc, lN, hb, ca, ed)
	a = m.M
	c = m.StepsLeft
	yL = m.G1
	if yL == 1 {
		goto h9
	}
	lO = yK
	goto h7
h8:
	m.G0 = ed + 32
	lP = lO
	goto C
dn:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		f = b
		g = he
		h = ee
		i = q
		j = cc
		k = u
		l = w
		n = r
		o = s
		p = 45
		goto a
	}
	goto do
dp:
	cd = he
	goto dq
dr:
	m.StepsLeft = c - 1
	y2 = Fn12081(m, b, q)
	a = m.M
	c = m.StepsLeft
	y3 = m.G1
	if y3 == 1 {
		f = b
		g = cd
		h = ee
		i = q
		j = cc
		k = u
		l = w
		n = r
		o = s
		p = 46
		goto a
	}
	ef = y2
	goto ds
dt:
	hf = 0
	y5 = m.G1
	if y5 == 2 {
		goto ia
	}
	cf = b
	eg = cd
	cg = ef
	lQ = hf
	lR = hf
ib:
	zf = m.G1
	if zf == 2 {
		goto ic
	}
	lS = hf
id:
	zm = m.G1
	if zm == 0 {
		goto ie
	}
	eh = cf
	hi = eg
	ei = lQ
	hj = lR
ig:
	zu = m.G1
	lW = 0
	if base.B2i32(zu == lW)|base.B2i32(lS == lW) != 0 {
		goto ih
	}
	lY = eh
ii:
	zx = m.G1
	if zx == 0 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	zH = m.G1
	if zH == 1 {
		f = b
		g = cd
		h = ef
		i = q
		j = cc
		k = u
		l = w
		n = r
		o = s
		p = 47
		goto a
	}
	hk = lZ
	goto du
ia:
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 - 20
	y9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(y9)))
	za = *(*int32)(unsafe.Add(a, uint32(ce)))
	zb = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	zc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	zd = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	ze = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cf = za
	eg = ze
	cg = zb
	lQ = zc
	lR = zd
	goto ib
ik:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = lX
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = eh
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = hj
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 20
	lZ = 0
	goto D
ic:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 4
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	lS = zl
	goto id
ie:
	zn = m.G0
	V = zn - 32
	m.G0 = V
	lT = cf + 28
	zo = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = zo + 1
	*(*int32)(unsafe.Add(a, uint32(lT))) = lU
	hg = 8
	zp = *(*int32)(unsafe.Add(a, uint32(eg+hg)))
	lV = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = zp - lV
	zq = *(*int32)(unsafe.Add(a, uint32(cf+172)))
	hh = lV - zq
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = hh
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = hh
	zr = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	zs = *(*int32)(unsafe.Add(a, uint32(cg+hg)))
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = zr + zs - hh
	zt = *(*int32)(unsafe.Add(a, uint32(cf)))
	Fc = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(V))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = Fd
	eh = zt
	hi = V + hg
	ei = V
	hj = lU
	goto ig
ih:
	lX = 0
	m.StepsLeft = c - 1
	zv = Fn11860(m, eh, hj, lX, hi, cg, ei)
	a = m.M
	c = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		goto ik
	}
	lY = zv
	goto ii
ij:
	m.G0 = ei + 32
	lZ = lY
	goto D
dw:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		f = b
		g = hl
		h = ej
		i = q
		j = ci
		k = u
		l = w
		n = r
		o = s
		p = 48
		goto a
	}
	goto dx
dy:
	cj = hl
	goto dz
dA:
	m.StepsLeft = c - 1
	zN = Fn12084(m, b, q)
	a = m.M
	c = m.StepsLeft
	zO = m.G1
	if zO == 1 {
		f = b
		g = cj
		h = ej
		i = q
		j = ci
		k = u
		l = w
		n = r
		o = s
		p = 49
		goto a
	}
	ek = zN
	goto dB
dC:
	hm = 0
	zQ = m.G1
	if zQ == 2 {
		goto il
	}
	cl = b
	el = cj
	cm = ek
	l5 = hm
	l6 = hm
im:
	z0 = m.G1
	if z0 == 2 {
		goto in
	}
	l7 = hm
io:
	z7 = m.G1
	if z7 == 0 {
		goto ip
	}
	em = cl
	hp = el
	en = l5
	hq = l6
iq:
	Af = m.G1
	mb = 0
	if base.B2i32(Af == mb)|base.B2i32(l7 == mb) != 0 {
		goto ir
	}
	md = em
is:
	Ai = m.G1
	if Ai == 0 {
		goto it
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	As = m.G1
	if As == 1 {
		f = b
		g = cj
		h = ek
		i = q
		j = ci
		k = u
		l = w
		n = r
		o = s
		p = 50
		goto a
	}
	hr = me
	goto dD
il:
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT - 20
	zU = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(zU)))
	zV = *(*int32)(unsafe.Add(a, uint32(ck)))
	zW = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	zY = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	zZ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = zV
	el = zZ
	cm = zW
	l5 = zX
	l6 = zY
	goto im
iu:
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = mc
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An + 4
	Ao = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = em
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = hq
	Ap = m.G2
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Ar + 20
	me = 0
	goto E
in:
	z1 = m.G2
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = z3 - 4
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	l7 = z6
	goto io
ip:
	z8 = m.G0
	W = z8 - 32
	m.G0 = W
	l8 = cl + 28
	z9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = z9 + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = l9
	hn = 8
	Aa = *(*int32)(unsafe.Add(a, uint32(el+hn)))
	ma = *(*int32)(unsafe.Add(a, uint32(el+4)))
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = Aa - ma
	Ab = *(*int32)(unsafe.Add(a, uint32(cl+172)))
	ho = ma - Ab
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ho
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = ho
	Ac = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	Ad = *(*int32)(unsafe.Add(a, uint32(cm+hn)))
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = Ac + Ad - ho
	Ae = *(*int32)(unsafe.Add(a, uint32(cl)))
	Fe = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = Ff
	em = Ae
	hp = W + hn
	en = W
	hq = l9
	goto iq
ir:
	mc = 0
	m.StepsLeft = c - 1
	Ag = Fn11860(m, em, hq, mc, hp, cm, en)
	a = m.M
	c = m.StepsLeft
	Ah = m.G1
	if Ah == 1 {
		goto iu
	}
	md = Ag
	goto is
it:
	m.G0 = en + 32
	me = md
	goto E
dF:
	mg = base.B2i32(co == 130)
	if co == 130 {
		N = b
		m9 = mg
		bu = co
		aN = q
		cC = hs
		ar = u
		bv = w
		bw = r
		bx = s
		goto eE
	}
	mh = mg
	goto dG
dI:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ml = b + 172
	Aw = *(*int32)(unsafe.Add(a, uint32(ml)))
	Ax = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eo = b + 4
	ep = b + 276
	aH = Ax - ht
	bm = ht
	bn = ml
	bo = ht - Aw
	goto dJ
dK:
	m.StepsLeft = c - 1
	Fn11702(m, eo, ep, bo, aH, 229)
	a = m.M
	c = m.StepsLeft
	Az = m.G1
	if Az == 1 {
		f = b
		g = eo
		h = ep
		i = aH
		j = bm
		k = bn
		l = bo
		n = r
		o = s
		p = 51
		goto a
	}
	goto dL
dM:
	AB = *(*int32)(unsafe.Add(a, uint32(bn)))
	cp = e + 32
	eq = bm - AB
	goto dN
dO:
	hu = 0
	AD = m.G1
	if AD == 2 {
		goto iv
	}
	er = b
	mm = hu
	mn = hu
iw:
	AL = m.G1
	if AL == 2 {
		goto ix
	}
	mo = hu
iy:
	AS = m.G1
	if AS == 0 {
		goto iz
	}
	es = er
	hw = mm
	et = mn
iA:
	AW = m.G1
	mr = 0
	if base.B2i32(AW == mr)|base.B2i32(mo == mr) != 0 {
		goto iB
	}
	ms = es
iC:
	AZ = m.G1
	if AZ == 0 {
		goto iD
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	A9 = m.G1
	if A9 == 1 {
		f = b
		g = cp
		h = eq
		i = aH
		j = bm
		k = bn
		l = bo
		n = r
		o = s
		p = 52
		goto a
	}
	eu = mt
	goto dP
iv:
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG - 12
	AH = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(AH)))
	AI = *(*int32)(unsafe.Add(a, uint32(hv)))
	AJ = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	AK = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	er = AI
	mm = AK
	mn = AJ
	goto iw
iE:
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = hx
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + 4
	A5 = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = es
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = hw
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 12
	mt = 0
	goto F
ix:
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO - 4
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	mo = AR
	goto iy
iz:
	AT = m.G0
	bp = AT - 16
	m.G0 = bp
	mp = er + 28
	AU = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = AU + 1
	*(*int32)(unsafe.Add(a, uint32(mp))) = mq
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = eq
	AV = *(*int32)(unsafe.Add(a, uint32(er)))
	Fg = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(bp))) = Fg
	es = AV
	hw = mq
	et = bp
	goto iA
iB:
	hx = 0
	m.StepsLeft = c - 1
	AX = Fn11797(m, es, hw, hx, et, hx)
	a = m.M
	c = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		goto iE
	}
	ms = AX
	goto iC
iD:
	m.G0 = et + 16
	mt = ms
	goto F
dQ:
	hz = 0
	Bb = m.G1
	if Bb == 2 {
		goto iF
	}
	cr = b
	ev = cp
	cs = eu
	mu = hz
	mv = hz
iG:
	Bl = m.G1
	if Bl == 2 {
		goto iH
	}
	mw = hz
iI:
	Bs = m.G1
	if Bs == 0 {
		goto iJ
	}
	ew = cr
	hC = ev
	ex = mu
	hD = mv
iK:
	BA = m.G1
	mA = 0
	if base.B2i32(BA == mA)|base.B2i32(mw == mA) != 0 {
		goto iL
	}
	mC = ew
iM:
	BD = m.G1
	if BD == 0 {
		goto iN
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	BN = m.G1
	if BN == 1 {
		f = b
		g = cp
		h = eu
		i = aH
		j = bm
		k = bn
		l = bo
		n = r
		o = s
		p = 53
		goto a
	}
	hE = mD
	goto dR
iF:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 20
	Bf = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bg = *(*int32)(unsafe.Add(a, uint32(cq)))
	Bh = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Bj = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	Bk = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	cr = Bg
	ev = Bk
	cs = Bh
	mu = Bi
	mv = Bj
	goto iG
iO:
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = mB
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI + 4
	BJ = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = hD
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 20
	mD = 0
	goto G
iH:
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo - 4
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	mw = Br
	goto iI
iJ:
	Bt = m.G0
	X = Bt - 32
	m.G0 = X
	mx = cr + 28
	Bu = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = Bu + 1
	*(*int32)(unsafe.Add(a, uint32(mx))) = my
	hA = 8
	Bv = *(*int32)(unsafe.Add(a, uint32(ev+hA)))
	mz = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = Bv - mz
	Bw = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	hB = mz - Bw
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = hB
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = hB
	Bx = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	By = *(*int32)(unsafe.Add(a, uint32(cs+hA)))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Bx + By - hB
	Bz = *(*int32)(unsafe.Add(a, uint32(cr)))
	Fh = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(X))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = Fi
	ew = Bz
	hC = X + hA
	ex = X
	hD = my
	goto iK
iL:
	mB = 0
	m.StepsLeft = c - 1
	BB = Fn11860(m, ew, hD, mB, hC, cs, ex)
	a = m.M
	c = m.StepsLeft
	BC = m.G1
	if BC == 1 {
		goto iO
	}
	mC = BB
	goto iM
iN:
	m.G0 = ex + 32
	mD = mC
	goto G
dT:
	mF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mF
	Fj = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Fj
	hF = mF
	goto dU
dV:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	BR = m.G1
	if BR == 1 {
		f = b
		g = ao
		h = hF
		i = cu
		j = ap
		k = aq
		l = cv
		n = aI
		o = aJ
		p = 54
		goto a
	}
	goto dW
dX:
	BT = *(*int32)(unsafe.Add(a, uint32(aq)))
	cw = base.B2i32(BT != 45)
	goto dY
dZ:
	mG = BU
	goto d0
d1:
	BV = m.G1
	if base.B2i32(BV == 0)|base.B2i32(d == 55) != 0 {
		goto iP
	}
iQ:
	BX = m.G1
	if BX == 0 {
		mK = cw
		mL = cu
		eC = aq
		eD = cv
		goto d9
	}
	goto d2
iP:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		f = b
		g = ao
		h = cw
		i = cu
		j = ap
		k = aq
		l = cv
		n = aI
		o = aJ
		p = 55
		goto a
	}
	goto iQ
d3:
	mH = *(*int32)(unsafe.Add(a, uint32(b+192)))
	BZ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ey = b + 4
	ez = b + 276
	eA = mH
	eB = mH - BZ
	goto d4
d5:
	m.StepsLeft = c - 1
	Fn11702(m, ey, ez, eB, 0, 60)
	a = m.M
	c = m.StepsLeft
	B1 = m.G1
	if B1 == 1 {
		f = b
		g = ao
		h = ey
		i = ez
		j = ap
		k = eA
		l = eB
		n = aI
		o = aJ
		p = 56
		goto a
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	mI = b + 188
	*(*int32)(unsafe.Add(a, uint32(mI))) = eA
	mJ = mI
	goto d8
ea:
	eE = e + 32
	eF = b + 184
	goto eb
ec:
	m.StepsLeft = c - 1
	B5 = Fn12167(m, b, 0, eE, eF)
	a = m.M
	c = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		f = b
		g = ao
		h = eE
		i = eF
		j = ap
		k = eC
		l = eD
		n = aI
		o = aJ
		p = 57
		goto a
	}
	eG = B5
	goto ed
ee:
	eH = eF
	goto ef
eg:
	m.StepsLeft = c - 1
	B9 = Fn12232(m, b, ao, eG, eH)
	a = m.M
	c = m.StepsLeft
	Ca = m.G1
	if Ca == 1 {
		f = b
		g = ao
		h = eG
		i = eH
		j = ap
		k = eC
		l = eD
		n = aI
		o = aJ
		p = 58
		goto a
	}
	hG = B9
	goto eh
ej:
	mN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mN
	Fk = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Fk
	hH = mN
	goto ek
el:
	m.StepsLeft = c - 1
	Fn12007(m, b)
	a = m.M
	c = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = b
		g = bq
		h = hH
		i = eI
		j = br
		k = aK
		l = cx
		n = cy
		o = cz
		p = 59
		goto a
	}
	goto em
en:
	eJ = hH
	goto eo
ep:
	m.StepsLeft = c - 1
	Ch = Fn12179(m, b, eJ)
	a = m.M
	c = m.StepsLeft
	Ci = m.G1
	if Ci == 1 {
		f = b
		g = bq
		h = eJ
		i = eI
		j = br
		k = aK
		l = cx
		n = cy
		o = cz
		p = 60
		goto a
	}
	eK = Ch
	goto eq
er:
	eL = eI
	goto es
et:
	m.StepsLeft = c - 1
	Cl = Fn12232(m, b, bq, eK, eL)
	a = m.M
	c = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = b
		g = bq
		h = eK
		i = eL
		j = br
		k = aK
		l = cx
		n = cy
		o = cz
		p = 61
		goto a
	}
	hI = Cl
	goto eu
ew:
	mT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	mU = b + 172
	Cp = *(*int32)(unsafe.Add(a, uint32(mU)))
	Cq = *(*int32)(unsafe.Add(a, uint32(b+204)))
	eP = b + 4
	eQ = b + 276
	eR = Cq - mT
	eS = mU
	cA = mT - Cp
	goto ex
ey:
	m.StepsLeft = c - 1
	Fn11702(m, eP, eQ, cA, eR, eM)
	a = m.M
	c = m.StepsLeft
	Cs = m.G1
	if Cs == 1 {
		f = b
		g = eP
		h = eQ
		i = eM
		j = eR
		k = eS
		l = cA
		n = eN
		o = eO
		p = 62
		goto a
	}
	goto ez
eA:
	mV = *(*int32)(unsafe.Add(a, uint32(eS)))
	mW = *(*int32)(unsafe.Add(a, uint32(b+192)))
	mX = b + 28
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = mY + 1
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = mW - mV
	Cu = *(*int32)(unsafe.Add(a, uint32(b)))
	Fl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Fl
	eT = Cu
	eU = e + 8
	hJ = mY
	eV = mZ
	hK = mV
	hL = mW
	goto eB
eC:
	cB = 0
	Cw = m.G1
	if Cw == 2 {
		goto iR
	}
	eW = eT
	hM = eV
	hN = cB
	hO = eU
	hP = cB
	m0 = cB
iS:
	CH = m.G1
	if CH == 2 {
		goto iT
	}
	m1 = cB
iU:
	CO = m.G1
	if CO == 0 {
		goto iV
	}
	aL = m0
	m3 = cB
iW:
	CP = m.G1
	if CP == 0 {
		goto iX
	}
iY:
	CR = m.G1
	m6 = 0
	if base.B2i32(CR == m6)|base.B2i32(m1 == m6) != 0 {
		goto iZ
	}
	m7 = aL
i0:
	aM = m7
i1:
	CU = m.G1
	if CU == 0 {
		goto i2
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	C5 = m.G1
	if C5 == 1 {
		f = eT
		g = eU
		h = hJ
		i = eV
		j = hK
		k = hL
		l = cA
		n = eN
		o = eO
		p = 63
		goto a
	}
	hR = m8
	goto eD
iR:
	Cx = m.G2
	Cy = m.G2
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = Cz - 24
	CA = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(CA)))
	CB = *(*int32)(unsafe.Add(a, uint32(bs)))
	CC = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	CD = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	CE = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	CF = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	CG = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	eW = CB
	hM = CG
	hN = CC
	hO = CD
	hP = CE
	m0 = CF
	goto iS
i3:
	CW = m.G2
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CX))) = 0
	CY = m.G2
	CZ = m.G2
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	*(*int32)(unsafe.Add(a, uint32(CY))) = C0 + 4
	C1 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eW
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = aL
	C2 = m.G2
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C2))) = C4 + 24
	m8 = 0
	goto H
iT:
	CI = m.G2
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CK - 4
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	m1 = CN
	goto iU
iV:
	m2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	aL = m2
	m3 = base.B2i32(m2 == 0)
	goto iW
iX:
	if m3 != 0 {
		goto I
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m4 = CQ - hQ
	m5 = aL + hQ
	eX = (-12 - m5) & 3
	if uint32(m4) < uint32(eX) {
		goto I
	}
	if !(uint32(m4-eX) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aL+8))) = eX + hQ + 20
		aM = eX + (m5 + 12)
		goto i1
	}
I:
	goto iY
iZ:
	m.StepsLeft = c - 1
	CS = Fn11636(m, eW, 20, 4)
	a = m.M
	c = m.StepsLeft
	CT = m.G1
	if CT == 1 {
		goto i3
	}
	m7 = CS
	goto i0
i2:
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = hM
	*(*uint16)(unsafe.Add(a, uint32(aM)+2)) = uint16(hN)
	CV = 51
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(CV)
	Fm = *(*int64)(unsafe.Add(a, uint32(hO)))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = Fm
	m8 = aM
	goto H
eF:
	na = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = na
	Fn = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Fn
	hS = na
	goto eG
eH:
	m.StepsLeft = c - 1
	Fn12007(m, N)
	a = m.M
	c = m.StepsLeft
	C9 = m.G1
	if C9 == 1 {
		f = N
		g = hS
		h = bu
		i = aN
		j = cC
		k = ar
		l = bv
		n = bw
		o = bx
		p = 64
		goto a
	}
	goto eI
eJ:
	eY = hS
	goto eK
eL:
	hT = 0
	Dc = m.G1
	if Dc == 2 {
		goto i4
	}
	as = N
	cD = 8
	cE = 5
	eZ = 229
	cF = eY
	nb = hT
	nc = hT
i5:
	Do = m.G1
	if Do == 2 {
		goto i6
	}
	e0 = hT
i7:
	Dv = m.G1
	if Dv == 0 {
		goto i8
	}
	e1 = nb
	hV = nc
i9:
	Dx = m.G1
	nd = 0
	if base.B2i32(Dx == nd)|base.B2i32(e0 == nd) != 0 {
		goto ja
	}
jb:
	Dz = m.G1
	if Dz == 0 {
		goto jc
	}
	cG = eZ
jd:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(e0 == 1) != 0 {
		goto je
	}
	cH = cF
jf:
	DE = m.G1
	if DE != 0 {
		goto jg
	}
	hX = base.B2i32(cH == 0)
jh:
	DF = m.G1
	if DF == 0 {
		goto ji
	}
	hY = as
	hZ = hX
	h0 = cE
	h1 = cH
jj:
	DI = m.G1
	if base.B2i32(DI == 0)|base.B2i32(e0 == 2) != 0 {
		goto jk
	}
J:
	DK = m.G1
	if DK == 0 {
		goto jl
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	DU = m.G1
	if DU == 1 {
		f = N
		g = eY
		h = bu
		i = aN
		j = cC
		k = ar
		l = bv
		n = bw
		o = bx
		p = 65
		goto a
	}
	by = ne
	goto eM
i4:
	Dd = m.G2
	De = m.G2
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	*(*int32)(unsafe.Add(a, uint32(Dd))) = Df - 28
	Dg = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(Dg)))
	Dh = *(*int32)(unsafe.Add(a, uint32(aO)))
	Di = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	Dj = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Dk = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	Dl = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	Dm = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	Dn = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	as = Dh
	cD = Dn
	cE = Di
	eZ = Dj
	cF = Dk
	nb = Dl
	nc = Dm
	goto i5
h:
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = h7
	DN = m.G2
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = DP + 4
	DQ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = h2
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = h3
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = h4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = h5
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = h6
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = e1
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = hV
	DR = m.G2
	DS = m.G2
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = DT + 28
	ne = 0
	goto K
i6:
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr - 4
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	e0 = Du
	goto i7
i8:
	Dw = m.G0
	hU = Dw - 16
	m.G0 = hU
	e1 = hU
	hV = hU + 8
	goto i9
ja:
	m.StepsLeft = c - 1
	Fn12047(m, hV, as, cD, cE, eZ, cF)
	a = m.M
	c = m.StepsLeft
	Dy = m.G1
	if Dy == 1 {
		h2 = as
		h3 = cD
		h4 = cE
		h5 = eZ
		h6 = cF
		h7 = 0
		goto h
	}
	goto jb
jc:
	DA = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	cG = DA
	goto jd
je:
	hW = 1
	m.StepsLeft = c - 1
	DC = Fn12149(m, as, cG, hW)
	a = m.M
	c = m.StepsLeft
	DD = m.G1
	if DD == hW {
		h2 = as
		h3 = cD
		h4 = cE
		h5 = cG
		h6 = cF
		h7 = hW
		goto h
	}
	cH = DC
	goto jf
jg:
	hX = cD
	goto jh
ji:
	if hX != 0 {
		goto J
	}
	DG = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	DH = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	hY = as + 276
	hZ = as + 4
	h0 = DG
	h1 = DH
	goto jj
jk:
	m.StepsLeft = c - 1
	Fn11702(m, hZ, hY, h0, h1, 295)
	a = m.M
	c = m.StepsLeft
	DJ = m.G1
	if DJ == 1 {
		h2 = hY
		h3 = hZ
		h4 = h0
		h5 = cG
		h6 = h1
		h7 = 2
		goto h
	}
	goto J
jl:
	m.G0 = e1 + 16
	ne = cG
	goto K
eN:
	DW = *(*int32)(unsafe.Add(a, uint32(N+196)))
	e2 = base.B2i32(DW != 15)
	goto eO
eP:
	nf = DX
	goto eQ
eR:
	DY = m.G1
	if base.B2i32(DY == 0)|base.B2i32(d == 66) != 0 {
		goto jm
	}
jn:
	goto eS
jm:
	m.StepsLeft = c - 1
	Fn12007(m, N)
	a = m.M
	c = m.StepsLeft
	DZ = m.G1
	if DZ == 1 {
		f = N
		g = e2
		h = bu
		i = aN
		j = by
		k = ar
		l = bv
		n = bw
		o = bx
		p = 66
		goto a
	}
	goto jn
eT:
	e3 = e2
	goto eU
eV:
	e4 = 0
	D2 = m.G1
	if D2 == 2 {
		goto jo
	}
	ad = N
	h8 = 17
	h9 = 245
	e5 = e3
	ia = e4
	ng = e4
	ib = e4
jp:
	Ee = m.G1
	if Ee == 2 {
		goto jq
	}
	ic = e4
jr:
	El = m.G1
	if El == 0 {
		goto js
	}
	e6 = h8
	id = ng
jt:
	Em = m.G1
	if e6 != 0 {
		goto ju
	}
	ni = 1
jv:
	if ni != 0 {
		goto jw
	}
jx:
	Eq = m.G1
	if Eq == 0 {
		goto jy
	}
	ie = e6
	ig = ia
	ih = id
	ii = ib
jz:
	Et = m.G1
	if base.B2i32(Et == 0)|base.B2i32(ic == 1) != 0 {
		goto jA
	}
jB:
	Ev = m.G1
	if Ev == 0 {
		goto jC
	}
i:
	EG = m.G1
	if EG == 1 {
		f = N
		g = e3
		h = bu
		i = aN
		j = by
		k = ar
		l = bv
		n = bw
		o = bx
		p = 67
		goto a
	}
	goto eW
jo:
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 - 28
	D6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(D6)))
	D7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	D8 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	D9 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Ea = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Eb = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	Ec = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	Ed = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	ad = D7
	h8 = D8
	h9 = D9
	e5 = Ea
	ia = Ed
	ng = Eb
	ib = Ec
	goto jp
L:
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ey))) = nr
	Ez = m.G2
	EA = m.G2
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	*(*int32)(unsafe.Add(a, uint32(Ez))) = EB + 4
	EC = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ad
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = nn
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = h9
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = np
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = nq
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = no
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF + 28
	goto i
jq:
	Ef = m.G2
	Eg = m.G2
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	*(*int32)(unsafe.Add(a, uint32(Ef))) = Eh - 4
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	ic = Ek
	goto jr
js:
	nh = *(*int32)(unsafe.Add(a, uint32(ad+196)))
	e6 = base.B2i32(nh != h8)
	id = nh
	goto jt
ju:
	ni = Em
	goto jv
jw:
	En = m.G1
	nj = 0
	if base.B2i32(En == nj)|base.B2i32(ic == nj) != 0 {
		goto jD
	}
jE:
	Ep = m.G1
	if Ep == 0 {
		goto i
	}
	goto jx
jD:
	m.StepsLeft = c - 1
	Fn12007(m, ad)
	a = m.M
	c = m.StepsLeft
	Eo = m.G1
	if Eo == 1 {
		nn = e6
		no = ia
		np = id
		nq = ib
		nr = 0
		goto L
	}
	goto jE
jy:
	nk = 4
	nl = *(*int32)(unsafe.Add(a, uint32(e5+nk)))
	Er = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	Es = *(*int32)(unsafe.Add(a, uint32(e5+8)))
	ie = Es - nl
	ig = nl - Er
	ih = ad + nk
	ii = ad + 276
	goto jz
jA:
	m.StepsLeft = c - 1
	Fn11702(m, ih, ii, ig, ie, h9)
	a = m.M
	c = m.StepsLeft
	nm = 1
	Eu = m.G1
	if Eu == nm {
		nn = ie
		no = ig
		np = ih
		nq = ii
		nr = nm
		goto L
	}
	goto jB
jC:
	*(*int32)(unsafe.Add(a, uint32(ad+184))) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(ad+192)))
	*(*int32)(unsafe.Add(a, uint32(ad+188))) = Ew
	goto i
eX:
	ij = e + 32
	ik = e + 16
	goto eY
eZ:
	m.StepsLeft = c - 1
	EJ = Fn12233(m, N, by, ij, ik, aN)
	a = m.M
	c = m.StepsLeft
	EK = m.G1
	if EK == 1 {
		f = N
		g = ij
		h = ik
		i = aN
		j = by
		k = ar
		l = bv
		n = bw
		o = bx
		p = 68
		goto a
	}
	ns = EJ
	goto e0
e1:
	m.G0 = e + 48
	m.StepsLeft = c
	return v
}
