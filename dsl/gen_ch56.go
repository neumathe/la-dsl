package dsl

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"sort"
	"strings"
)

// 第 5、6 章（特征值、相似、二次型）题目的结构化生成器与表达式函数。
// 均按原始题单的构造方式反推：特征值/主元先定为小整数，再构造非对角的整数矩阵，
// 保证题目可用原题技巧（迹、秩、LDLᵀ 配方、顺序主子式等）手算。

func init() {
	registerMatrixGenerator("ch56_diag_f_bounded", genCh56DiagFBounded)
	registerMatrixGenerator("ch56_sym_nice_eigen", genCh56SymNiceEigen)
	registerMatrixGenerator("ch56_sim_cong", genCh56SimCong)
	registerMatrixGenerator("ch56_ldl", genCh56LDL)
	registerMatrixGenerator("ch56_ldl_param", genCh56LDLParam)
	registerMatrixGenerator("ch56_unimodular", genCh56Unimodular)
	registerMatrixGenerator("ch56_similar_repeated", genCh56SimilarRepeated)

	// ch56_meta(key)：读取生成器写入的 inst.Vars["_ch56_<key>"]。
	registerExprFunc("ch56_meta", func(inst *Instance, args []string) (interface{}, error) {
		if len(args) != 1 {
			return nil, errors.New("ch56_meta expects (key)")
		}
		key := "_ch56_" + strings.TrimSpace(args[0])
		v, ok := inst.Vars[key]
		if !ok {
			return nil, fmt.Errorf("ch56_meta: %s not found", key)
		}
		return v, nil
	})
	// ch56_poly2(A,i,b,c)：对角阵 A 的第 i 个对角元 λ 代入 λ²+bλ+c。
	registerExprFunc("ch56_poly2", func(inst *Instance, args []string) (interface{}, error) {
		if len(args) != 4 {
			return nil, errors.New("ch56_poly2 expects (A,i,b,c)")
		}
		A, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
		if !ok {
			return nil, errors.New("ch56_poly2: matrix not found")
		}
		i := mustAtoi(strings.TrimSpace(args[1]))
		b, c := int64(mustAtoi(strings.TrimSpace(args[2]))), int64(mustAtoi(strings.TrimSpace(args[3])))
		if i < 1 || i > A.R {
			return nil, errors.New("ch56_poly2: index out of range")
		}
		l := A.A[i-1][i-1]
		return l*l + b*l + c, nil
	})
	// ch56_mat(key,i,j)：读取生成器写入的整数矩阵 inst.Vars["_ch56_<key>"] 的 (i,j) 元（1-based）。
	registerExprFunc("ch56_mat", func(inst *Instance, args []string) (interface{}, error) {
		if len(args) != 3 {
			return nil, errors.New("ch56_mat expects (key,i,j)")
		}
		key := "_ch56_" + strings.TrimSpace(args[0])
		m, ok := inst.Vars[key].(*MatrixInt)
		if !ok {
			return nil, fmt.Errorf("ch56_mat: %s not found", key)
		}
		i, j := mustAtoi(strings.TrimSpace(args[1])), mustAtoi(strings.TrimSpace(args[2]))
		if i < 1 || i > m.R || j < 1 || j > m.C {
			return nil, errors.New("ch56_mat: index out of range")
		}
		return m.A[i-1][j-1], nil
	})
}

func ch56SetVar(inst *Instance, key string, v interface{}) {
	if inst.Vars == nil {
		inst.Vars = map[string]interface{}{}
	}
	inst.Vars[key] = v
}

func ch56Dot(x, y [3]int64) int64 { return x[0]*y[0] + x[1]*y[1] + x[2]*y[2] }

func ch56Cross(x, y [3]int64) [3]int64 {
	return [3]int64{x[1]*y[2] - x[2]*y[1], x[2]*y[0] - x[0]*y[2], x[0]*y[1] - x[1]*y[0]}
}

func ch56Primitive(x [3]int64) [3]int64 {
	g := gcdInt64(gcdInt64(abs64(x[0]), abs64(x[1])), abs64(x[2]))
	if g == 0 {
		return x
	}
	return [3]int64{x[0] / g, x[1] / g, x[2] / g}
}

func ch56NonzeroCount(x [3]int64) int {
	n := 0
	for _, e := range x {
		if e != 0 {
			n++
		}
	}
	return n
}

// ch56RandVec 随机整数向量，分量 ∈[-m,m]，至少 minNZ 个非零分量，且为本原向量。
func ch56RandVec(rng *rand.Rand, m int64, minNZ int) ([3]int64, bool) {
	for t := 0; t < 100; t++ {
		var v [3]int64
		for i := range v {
			v[i] = randIn(rng, -m, m)
		}
		if ch56NonzeroCount(v) < minNZ {
			continue
		}
		return ch56Primitive(v), true
	}
	return [3]int64{}, false
}

// ch56RandOrthogonal 随机取与 v 正交的非零小整数本原向量（分量 ∈[-2,2]）。
func ch56RandOrthogonal(rng *rand.Rand, v [3]int64) ([3]int64, bool) {
	var cands [][3]int64
	for a := int64(-2); a <= 2; a++ {
		for b := int64(-2); b <= 2; b++ {
			for c := int64(-2); c <= 2; c++ {
				u := [3]int64{a, b, c}
				if ch56NonzeroCount(u) == 0 || ch56Dot(u, v) != 0 || ch56Primitive(u) != u {
					continue
				}
				cands = append(cands, u)
			}
		}
	}
	if len(cands) == 0 {
		return [3]int64{}, false
	}
	return cands[rng.Intn(len(cands))], true
}

// ch56SymFromBasis 由正交整数基 u_i 与特征值 λ_i 计算 S=Σλ_i u_i u_iᵀ/|u_i|²；非整数时 ok=false。
func ch56SymFromBasis(us [3][3]int64, lams [3]int64) (*MatrixInt, bool) {
	n := [3]int64{ch56Dot(us[0], us[0]), ch56Dot(us[1], us[1]), ch56Dot(us[2], us[2])}
	N := n[0] * n[1] * n[2]
	S := NewMatrixInt(3, 3)
	for j := 0; j < 3; j++ {
		for k := 0; k < 3; k++ {
			var num int64
			for i := 0; i < 3; i++ {
				num += lams[i] * us[i][j] * us[i][k] * (N / n[i])
			}
			if num%N != 0 {
				return nil, false
			}
			S.A[j][k] = num / N
		}
	}
	return S, true
}

func ch56MaxAbs(m *MatrixInt) int64 {
	var me int64
	for _, row := range m.A {
		for _, x := range row {
			if abs64(x) > me {
				me = abs64(x)
			}
		}
	}
	return me
}

func ch56OffDiagNonzero(S *MatrixInt) int {
	n := 0
	for _, p := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
		if S.A[p[0]][p[1]] != 0 {
			n++
		}
	}
	return n
}

func ch56Bool(cfg map[string]interface{}, key string) bool {
	b, _ := cfg[key].(bool)
	return b
}

// genCh56DiagFBounded 对角阵 diag(λ1,λ2,λ3)，λ 两两不同且非零，
// 并要求 |∏(λ_i²+bλ_i+c)| ∈ [1, prod_max]（用于由特征值求 |f(A)| 的题）。
// 配置：min,max（默认 [-7,3]），b,c（默认 6,-2），prod_max（默认 1000）。
func genCh56DiagFBounded(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_diag_f_bounded: need 3×3")
	}
	cfg := v.Generator
	min, max := int64(defaultInt(cfg, "min", -7)), int64(defaultInt(cfg, "max", 3))
	b, c := int64(defaultInt(cfg, "b", 6)), int64(defaultInt(cfg, "c", -2))
	pmax := int64(defaultInt(cfg, "prod_max", 1000))
	for attempt := 0; attempt < 2000; attempt++ {
		l := [3]int64{randNonzeroIn(rng, min, max), randNonzeroIn(rng, min, max), randNonzeroIn(rng, min, max)}
		if l[0] == l[1] || l[0] == l[2] || l[1] == l[2] {
			continue
		}
		prod := int64(1)
		for _, x := range l {
			prod *= x*x + b*x + c
		}
		if prod == 0 || abs64(prod) > pmax {
			continue
		}
		m := NewMatrixInt(3, 3)
		for i := range l {
			m.A[i][i] = l[i]
		}
		return m, nil
	}
	return nil, errors.New("ch56_diag_f_bounded: failed")
}

// ch56NiceEigen 生成非对角整数对称阵 S 及其整数正交特征向量（Q 的列）与特征值（升序）。
//
//	mode=repeated：S=aE+k·vvᵀ，特征值 a（二重）与 a+k|v|²，需在二重特征空间内正交化；
//	mode=distinct：S=Σλ_i u_i u_iᵀ/|u_i|²，u_i 为整数正交基，λ 互异。
//
// 配置：lambda_min/lambda_max（a 或 λ 的范围），max_entry，vec_max（v/基向量分量范围），
// norm_max（repeated 时 |v|² 上限，默认 14），allow_zero（distinct 时是否允许零特征值）。
func ch56NiceEigen(rng *rand.Rand, cfg map[string]interface{}) (*MatrixInt, *MatrixInt, [3]int64, error) {
	mode, _ := cfg["mode"].(string)
	lmin, lmax := int64(defaultInt(cfg, "lambda_min", -6)), int64(defaultInt(cfg, "lambda_max", 6))
	maxEntry := int64(defaultInt(cfg, "max_entry", 15))
	vmax := int64(defaultInt(cfg, "vec_max", 2))
	normMax := int64(defaultInt(cfg, "norm_max", 14))
	allowZero := ch56Bool(cfg, "allow_zero")
	for attempt := 0; attempt < 3000; attempt++ {
		var us [3][3]int64
		var lams [3]int64
		switch mode {
		case "repeated":
			v, ok := ch56RandVec(rng, vmax, 2)
			if !ok || ch56Dot(v, v) > normMax {
				continue
			}
			u1, ok := ch56RandOrthogonal(rng, v)
			if !ok {
				continue
			}
			u2 := ch56Primitive(ch56Cross(v, u1))
			a := randIn(rng, lmin, lmax)
			k := int64(1)
			if rng.Intn(2) == 0 {
				k = -1
			}
			if a == 0 || a+k*ch56Dot(v, v) == 0 {
				continue
			}
			us = [3][3]int64{u1, u2, v}
			lams = [3]int64{a, a, a + k*ch56Dot(v, v)}
		case "distinct":
			u1, ok := ch56RandVec(rng, vmax, 2)
			if !ok {
				continue
			}
			u2, ok := ch56RandOrthogonal(rng, u1)
			if !ok {
				continue
			}
			u3 := ch56Primitive(ch56Cross(u1, u2))
			us = [3][3]int64{u1, u2, u3}
			for i := range lams {
				if allowZero {
					lams[i] = randIn(rng, lmin, lmax)
				} else {
					lams[i] = randNonzeroIn(rng, lmin, lmax)
				}
			}
			if lams[0] == lams[1] || lams[0] == lams[2] || lams[1] == lams[2] {
				continue
			}
		default:
			return nil, nil, lams, fmt.Errorf("ch56_sym_nice_eigen: unknown mode %q", mode)
		}
		S, ok := ch56SymFromBasis(us, lams)
		if !ok || ch56MaxAbs(S) > maxEntry || ch56OffDiagNonzero(S) < 2 {
			continue
		}
		// 按特征值升序排列（重特征值的两列保持相邻）。
		order := []int{0, 1, 2}
		sort.SliceStable(order, func(x, y int) bool { return lams[order[x]] < lams[order[y]] })
		Q := NewMatrixInt(3, 3)
		var sorted [3]int64
		for col, i := range order {
			sorted[col] = lams[i]
			for r := 0; r < 3; r++ {
				Q.A[r][col] = us[i][r]
			}
		}
		return S, Q, sorted, nil
	}
	return nil, nil, [3]int64{}, errors.New("ch56_sym_nice_eigen: failed")
}

func ch56DiagMatrix(l [3]int64) *MatrixInt {
	m := NewMatrixInt(3, 3)
	for i := range l {
		m.A[i][i] = l[i]
	}
	return m
}

// genCh56SymNiceEigen 见 ch56NiceEigen。写入与 symmetric_eigen_reverse_3x3 兼容的元数据
// （sym_eigenval / sym_eigenvec_comp 可直接使用）；param_t=true 时改为写入
// param_orthogonal_diag 兼容的元数据并返回 S33 置 0 的 Sbase（S33 为参数 t）。
func genCh56SymNiceEigen(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_sym_nice_eigen: need 3×3")
	}
	S, Q, lams, err := ch56NiceEigen(rng, v.Generator)
	if err != nil {
		return nil, err
	}
	if ch56Bool(v.Generator, "param_t") {
		// 打乱特征值顺序，使标准型给出的系数顺序不固定。
		perm := rng.Perm(3)
		Qp := NewMatrixInt(3, 3)
		var lp [3]int64
		for col, src := range perm {
			lp[col] = lams[src]
			for r := 0; r < 3; r++ {
				Qp.A[r][col] = Q.A[r][src]
			}
		}
		Sbase := copyMatrix(S)
		Sbase.A[2][2] = 0
		ch56SetVar(inst, "_param_Q", Qp)
		ch56SetVar(inst, "_param_Lambda", ch56DiagMatrix(lp))
		ch56SetVar(inst, "_param_lambda1", lp[0])
		ch56SetVar(inst, "_param_lambda2", lp[1])
		ch56SetVar(inst, "_param_lambda3", lp[2])
		ch56SetVar(inst, "_param_t_val", S.A[2][2])
		ch56SetVar(inst, "_param_Sbase", Sbase)
		ch56SetVar(inst, "_param_t_pos", []interface{}{float64(2), float64(2)})
		ch56SetVar(inst, "_ch56_trace_rest", S.A[0][0]+S.A[1][1])
		ch56SetVar(inst, "_ch56_lambda_sum", lp[0]+lp[1]+lp[2])
		return Sbase, nil
	}
	if mode, _ := v.Generator["mode"].(string); mode == "repeated" {
		// 二重特征值 a、单特征值 b 及 S-aE（秩 1，各行均为 v 的倍数）供解析使用。
		a, b, bcol := lams[1], lams[0], 0
		if lams[0] == lams[1] {
			b, bcol = lams[2], 2
		}
		SmaE := copyMatrix(S)
		for i := 0; i < 3; i++ {
			SmaE.A[i][i] -= a
		}
		ch56SetVar(inst, "_ch56_rep_a", a)
		ch56SetVar(inst, "_ch56_rep_b", b)
		ch56SetVar(inst, "_ch56_trS", S.A[0][0]+S.A[1][1]+S.A[2][2])
		ch56SetVar(inst, "_ch56_SmaE", SmaE)
		ch56SetVar(inst, "_ch56_v", fmt.Sprintf("(%d,%d,%d)^T", Q.A[0][bcol], Q.A[1][bcol], Q.A[2][bcol]))
	}
	ch56SetVar(inst, "_sym_eigen_Q", Q)
	ch56SetVar(inst, "_sym_eigen_Lambda", ch56DiagMatrix(lams))
	ch56SetVar(inst, "_sym_eigen_lambda1", lams[0])
	ch56SetVar(inst, "_sym_eigen_lambda2", lams[1])
	ch56SetVar(inst, "_sym_eigen_lambda3", lams[2])
	return S, nil
}

// genCh56SimCong 生成非对角对称阵 A（特征值互异、非零）与对角阵 B，三种情形各约 1/3：
// 相似且合同 / 合同不相似（惯性相同、特征值不同）/ 既不相似也不合同（惯性不同）。
// 写入 similarity_congruence_pair 兼容的元数据（_sc_B、_sc_is_similar、_sc_is_congruent）。
func genCh56SimCong(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_sim_cong: need 3×3")
	}
	cfg := map[string]interface{}{}
	for k, x := range v.Generator {
		cfg[k] = x
	}
	cfg["mode"] = "distinct"
	cfg["allow_zero"] = false
	S, _, lams, err := ch56NiceEigen(rng, cfg)
	if err != nil {
		return nil, err
	}
	lmin, lmax := int64(defaultInt(cfg, "lambda_min", -6)), int64(defaultInt(cfg, "lambda_max", 6))
	pos := 0
	for _, l := range lams {
		if l > 0 {
			pos++
		}
	}
	scenario := rng.Intn(3)
	var b [3]int64
	for t := 0; ; t++ {
		if t > 1000 {
			return nil, errors.New("ch56_sim_cong: failed to pick B")
		}
		switch scenario {
		case 0:
			p := rng.Perm(3)
			b = [3]int64{lams[p[0]], lams[p[1]], lams[p[2]]}
		case 1:
			// 与 A 同号的另一组特征值。
			for i, l := range lams {
				if l > 0 {
					b[i] = randIn(rng, 1, lmax)
				} else {
					b[i] = randIn(rng, lmin, -1)
				}
			}
			p := rng.Perm(3)
			b = [3]int64{b[p[0]], b[p[1]], b[p[2]]}
		default:
			for i := range b {
				b[i] = randNonzeroIn(rng, lmin, lmax)
			}
		}
		bpos := 0
		for _, x := range b {
			if x > 0 {
				bpos++
			}
		}
		similar := ch56SameMultiset(b, lams)
		congruent := bpos == pos
		ok := (scenario == 0 && similar) ||
			(scenario == 1 && congruent && !similar) ||
			(scenario == 2 && !congruent)
		if !ok {
			continue
		}
		var sim, cong int64
		if similar {
			sim = 1
		}
		if congruent {
			cong = 1
		}
		ch56SetVar(inst, "_sc_B", ch56DiagMatrix(b))
		ch56SetVar(inst, "_sc_is_similar", sim)
		ch56SetVar(inst, "_sc_is_congruent", cong)
		ch56SetVar(inst, "_ch56_sc_lambdas", fmt.Sprintf("%d,%d,%d", lams[0], lams[1], lams[2]))
		ch56SetVar(inst, "_ch56_sc_trA", S.A[0][0]+S.A[1][1]+S.A[2][2])
		ch56SetVar(inst, "_ch56_sc_trB", b[0]+b[1]+b[2])
		ch56SetVar(inst, "_ch56_sc_posA", int64(pos))
		ch56SetVar(inst, "_ch56_sc_posB", int64(bpos))
		return S, nil
	}
}

func ch56SameMultiset(a, b [3]int64) bool {
	x, y := a[:], b[:]
	xs := append([]int64(nil), x...)
	ys := append([]int64(nil), y...)
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	sort.Slice(ys, func(i, j int) bool { return ys[i] < ys[j] })
	return xs[0] == ys[0] && xs[1] == ys[1] && xs[2] == ys[2]
}

// ch56LDLBuild 由单位下三角 L 与 D=diag(d) 计算 S=LDLᵀ。
func ch56LDLBuild(l21, l31, l32 int64, d [3]int64) *MatrixInt {
	L := [3][3]int64{{1, 0, 0}, {l21, 1, 0}, {l31, l32, 1}}
	S := NewMatrixInt(3, 3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			var s int64
			for k := 0; k < 3; k++ {
				s += L[i][k] * d[k] * L[j][k]
			}
			S.A[i][j] = s
		}
	}
	return S
}

// ch56StoreLDL 写入 L、D、配方变换矩阵 C=(Lᵀ)⁻¹（x=Cy）及顺序主子式。
func ch56StoreLDL(inst *Instance, l21, l31, l32 int64, d [3]int64) {
	L := NewMatrixInt(3, 3)
	L.A[0] = []int64{1, 0, 0}
	L.A[1] = []int64{l21, 1, 0}
	L.A[2] = []int64{l31, l32, 1}
	// (Lᵀ)⁻¹ 为单位上三角：[[1,-l21,l21·l32-l31],[0,1,-l32],[0,0,1]]。
	C := NewMatrixInt(3, 3)
	C.A[0] = []int64{1, -l21, l21*l32 - l31}
	C.A[1] = []int64{0, 1, -l32}
	C.A[2] = []int64{0, 0, 1}
	ch56SetVar(inst, "_ch56_L", L)
	ch56SetVar(inst, "_ch56_C", C)
	ch56SetVar(inst, "_ch56_d1", d[0])
	ch56SetVar(inst, "_ch56_d2", d[1])
	ch56SetVar(inst, "_ch56_d3", d[2])
	ch56SetVar(inst, "_ch56_l21", l21)
	ch56SetVar(inst, "_ch56_l31", l31)
	ch56SetVar(inst, "_ch56_l32", l32)
	ch56SetVar(inst, "_ch56_m32", l32*d[1]) // 第二步配方后 x2 与 x3 交叉项系数的一半
	ch56SetVar(inst, "_ch56_delta1", d[0])
	ch56SetVar(inst, "_ch56_delta2", d[0]*d[1])
	ch56SetVar(inst, "_ch56_delta3", d[0]*d[1]*d[2])
}

// genCh56LDL S=LDLᵀ：L 单位下三角（严格下三角元 ∈[l_min,l_max] 且非零），|d_i|∈[1,d_max]。
// 配方法与顺序主子式都能得到整数：主元 d_i，Δ_k=d_1⋯d_k。
// 配置：sign=pos|neg|indef|random（random 时三种各 1/3），l_min,l_max（默认 [-3,3]），d_max（默认 5）。
func genCh56LDL(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_ldl: need 3×3")
	}
	cfg := v.Generator
	lmin, lmax := int64(defaultInt(cfg, "l_min", -3)), int64(defaultInt(cfg, "l_max", 3))
	dmax := int64(defaultInt(cfg, "d_max", 5))
	sign, _ := cfg["sign"].(string)
	if sign == "" || sign == "random" {
		sign = []string{"pos", "neg", "indef"}[rng.Intn(3)]
	}
	for attempt := 0; attempt < 500; attempt++ {
		var d [3]int64
		for i := range d {
			d[i] = randIn(rng, 1, dmax)
		}
		switch sign {
		case "neg":
			for i := range d {
				d[i] = -d[i]
			}
		case "indef":
			neg := 0
			for i := range d {
				if rng.Intn(2) == 0 {
					d[i] = -d[i]
					neg++
				}
			}
			if neg == 0 || neg == 3 {
				continue
			}
		case "pos":
		default:
			return nil, fmt.Errorf("ch56_ldl: unknown sign %q", sign)
		}
		l21, l31, l32 := randNonzeroIn(rng, lmin, lmax), randIn(rng, lmin, lmax), randNonzeroIn(rng, lmin, lmax)
		S := ch56LDLBuild(l21, l31, l32, d)
		if ch56OffDiagNonzero(S) < 3 {
			continue
		}
		ch56StoreLDL(inst, l21, l31, l32, d)
		return S, nil
	}
	return nil, errors.New("ch56_ldl: failed")
}

// genCh56LDLParam 正定参数题：S=LDLᵀ 但 S33 换成参数 t，d1,d2>0。
// Δ1=d1，Δ2=d1d2 与 t 无关，Δ3=d1d2(t-(l31²d1+l32²d2))，故 t>l31²d1+l32²d2（整数下界）。
// 返回 S33 置 0 的 Sbase，并写入 sylvester_range 兼容元数据（_sylvester_lower、_param_t_pos）。
// 配置：l_min,l_max（默认 [-4,4]），d1_max（默认 2），d2_max（默认 3）。
func genCh56LDLParam(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_ldl_param: need 3×3")
	}
	cfg := v.Generator
	lmin, lmax := int64(defaultInt(cfg, "l_min", -4)), int64(defaultInt(cfg, "l_max", 4))
	d1max, d2max := int64(defaultInt(cfg, "d1_max", 2)), int64(defaultInt(cfg, "d2_max", 3))
	for attempt := 0; attempt < 500; attempt++ {
		d := [3]int64{randIn(rng, 1, d1max), randIn(rng, 1, d2max), 1}
		l21, l31, l32 := randNonzeroIn(rng, lmin, lmax), randNonzeroIn(rng, lmin, lmax), randNonzeroIn(rng, lmin, lmax)
		S := ch56LDLBuild(l21, l31, l32, d)
		if ch56OffDiagNonzero(S) < 3 {
			continue
		}
		lower := l31*l31*d[0] + l32*l32*d[1]
		Sbase := copyMatrix(S)
		Sbase.A[2][2] = 0
		ch56StoreLDL(inst, l21, l31, l32, d)
		ch56SetVar(inst, "_ch56_lower", lower)
		ch56SetVar(inst, "_sylvester_Sbase", Sbase)
		ch56SetVar(inst, "_sylvester_lower", new(big.Rat).SetInt64(lower))
		ch56SetVar(inst, "_param_t_pos", []interface{}{float64(2), float64(2)})
		return Sbase, nil
	}
	return nil, errors.New("ch56_ldl_param: failed")
}

// genCh56Unimodular det=±1 的一般整数 3×3（初等变换累积），第一列至少两个非零分量。
// 配置：v_max（元素绝对值上限，默认 9）。
func genCh56Unimodular(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_unimodular: need 3×3")
	}
	vmax := int64(defaultInt(v.Generator, "v_max", 9))
	for attempt := 0; attempt < 500; attempt++ {
		M := randomUnimodular3x3FromElementary(rng, vmax)
		if M == nil || ch56MaxAbs(M) > vmax {
			continue
		}
		if ch56NonzeroCount([3]int64{M.A[0][0], M.A[1][0], M.A[2][0]}) < 2 {
			continue
		}
		return M, nil
	}
	return nil, errors.New("ch56_unimodular: failed")
}

// genCh56SimilarRepeated A=PΛP⁻¹，Λ=diag(a,b,a)，P 为 det=±1 的整数阵，A 为整数阵。
// 题面挖去 A21=x、A23=y、Λ33=z：由迹得 z=a，由 R(A-aE)=1（第 2 行与第 1 行成比例）求 x,y。
// 写入 _ch56_P、_ch56_a、_ch56_b、_ch56_ratio，以及判分用 _ch56_AmaE=A-aE、_ch56_AmbE=A-bE、_ch56_zero。
// 配置：lambda_min,lambda_max（默认 [-5,5]），p_max（P 元素上限，默认 3），max_entry（A 元素上限，默认 25）。
func genCh56SimilarRepeated(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch56_similar_repeated: need 3×3")
	}
	cfg := v.Generator
	lmin, lmax := int64(defaultInt(cfg, "lambda_min", -5)), int64(defaultInt(cfg, "lambda_max", 5))
	pmax := int64(defaultInt(cfg, "p_max", 3))
	maxEntry := int64(defaultInt(cfg, "max_entry", 25))
	for attempt := 0; attempt < 3000; attempt++ {
		P := randomUnimodular3x3FromElementary(rng, pmax)
		if P == nil || ch56MaxAbs(P) > pmax {
			continue
		}
		Pinv, err := inverseUnimodular3x3(P)
		if err != nil {
			continue
		}
		a, b := randNonzeroIn(rng, lmin, lmax), randNonzeroIn(rng, lmin, lmax)
		if a == b {
			continue
		}
		PL, _ := matrixMulInt(P, ch56DiagMatrix([3]int64{a, b, a}))
		A, _ := matrixMulInt(PL, Pinv)
		if ch56MaxAbs(A) > maxEntry {
			continue
		}
		// 与原题一致：A 各元均非零（含挖去的 x、y），且第 1 行可确定比例（A12≠0）。
		dense := true
		for _, row := range A.A {
			for _, x := range row {
				if x == 0 {
					dense = false
				}
			}
		}
		if !dense {
			continue
		}
		AmaE, AmbE := copyMatrix(A), copyMatrix(A)
		for i := 0; i < 3; i++ {
			AmaE.A[i][i] -= a
			AmbE.A[i][i] -= b
		}
		ch56SetVar(inst, "_ch56_P", P)
		ch56SetVar(inst, "_ch56_a", a)
		ch56SetVar(inst, "_ch56_b", b)
		ch56SetVar(inst, "_ch56_a11ma", A.A[0][0]-a)
		ch56SetVar(inst, "_ch56_a22ma", A.A[1][1]-a)
		ch56SetVar(inst, "_ch56_trA", A.A[0][0]+A.A[1][1]+A.A[2][2])
		ch56SetVar(inst, "_ch56_ratio", new(big.Rat).SetFrac64(A.A[1][1]-a, A.A[0][1]))
		ch56SetVar(inst, "_ch56_AmaE", AmaE)
		ch56SetVar(inst, "_ch56_AmbE", AmbE)
		ch56SetVar(inst, "_ch56_zero", NewVectorInt(3))
		ch56SetVar(inst, "_ch56_masked_A", ch56MaskedMatrixLatex(A))
		ch56SetVar(inst, "_ch56_masked_L", fmt.Sprintf(`\begin{bmatrix}%d&0&0\\0&%d&0\\0&0&z\end{bmatrix}`, a, b))
		return A, nil
	}
	return nil, errors.New("ch56_similar_repeated: failed")
}

func ch56MaskedMatrixLatex(A *MatrixInt) string {
	var rows []string
	for i := 0; i < 3; i++ {
		var cols []string
		for j := 0; j < 3; j++ {
			switch {
			case i == 1 && j == 0:
				cols = append(cols, "x")
			case i == 1 && j == 2:
				cols = append(cols, "y")
			default:
				cols = append(cols, fmt.Sprintf("%d", A.A[i][j]))
			}
		}
		rows = append(rows, strings.Join(cols, "&"))
	}
	return `\begin{bmatrix}` + strings.Join(rows, `\\`) + `\end{bmatrix}`
}

// inverseUnimodular3x3 整数 3×3、det=±1 的逆（伴随矩阵/行列式）。
func inverseUnimodular3x3(M *MatrixInt) (*MatrixInt, error) {
	a := M.A
	det := a[0][0]*(a[1][1]*a[2][2]-a[1][2]*a[2][1]) -
		a[0][1]*(a[1][0]*a[2][2]-a[1][2]*a[2][0]) +
		a[0][2]*(a[1][0]*a[2][1]-a[1][1]*a[2][0])
	if det != 1 && det != -1 {
		return nil, errors.New("not unimodular")
	}
	inv := NewMatrixInt(3, 3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			// inv[i][j] = cofactor(j,i)/det
			r0, r1 := (j+1)%3, (j+2)%3
			c0, c1 := (i+1)%3, (i+2)%3
			inv.A[i][j] = (a[r0][c0]*a[r1][c1] - a[r0][c1]*a[r1][c0]) * det
		}
	}
	return inv, nil
}
