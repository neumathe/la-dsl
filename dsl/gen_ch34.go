package dsl

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"sort"
	"strings"
)

// 第 3、4 章（向量组、线性方程组）结构化生成器与表达式函数。
// 原题数字均为「先定结构再反推题面」：L·U 构造保证行最简形为整数，组合系数 / 坐标先给定。

func init() {
	registerMatrixGenerator("ch34_rank_r_lu", genCh34RankRLU)
	registerMatrixGenerator("ch34_dep_coin_cols", genCh34DepCoinCols)
	registerMatrixGenerator("ch34_block_lower_3x3", genCh34BlockLower3x3)
	registerMatrixGenerator("ch34_abstract_dep_4x4", genCh34AbstractDep4x4)
	registerExprFunc("ch34_nullcomp", evalCh34NullComp)
	registerExprFunc("ch34_combo", evalCh34Combo)
	registerExprFunc("ch34_cols_title", evalCh34ColsTitle)
	registerExprFunc("ch34_rref_int", evalCh34RrefInt)
	registerExprFunc("ch34_free_zero", evalCh34FreeZero)
	registerExprFunc("ch34_gs_coef", evalCh34GSCoef)
}

// genCh34RankRLU 生成 m×n 矩阵 A=L·U：U 为行阶梯形（秩 r，主元列含第 1 列），L 为单位下三角。
// 主元取 1（pivot_unit，默认）时行最简形与基础解系均为整数，与原题构造一致。
// 配置：
//
//	rank_set     可选秩（默认 [2,3]）
//	pivot_cols   固定主元列（1-based，可选；默认随机且含第 1 列）
//	pivot_unit   主元是否为 1（默认 true；false 时主元取 [-3,3]\{0}）
//	u_min,u_max  U 中主元右侧元素范围（默认 [-3,3]）
//	l_min,l_max  L 严格下三角元素范围（默认 [-2,2]）
//	entry_max    A 元素绝对值上限（默认 30）
//	null_max     基础解系（行最简形读出）分量绝对值上限（默认 0 不检查）
//	l_first_nonzero 为 true 时 L 第 1 列全非零（每个方程都含 x_1，与原题一致）
//	no_parallel  为 true 时拒绝存在两行或两列成比例的矩阵（避免一眼看出秩）
//	echelon_var  若设置，把 U（A 的一个行阶梯形）写入实例变量，供解析展示
func genCh34RankRLU(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	m, n := v.Rows, v.Cols
	cfg := v.Generator
	ranks := interfaceToIntSlice(cfg["rank_set"])
	if len(ranks) == 0 {
		ranks = []int64{2, 3}
	}
	fixedPiv := interfaceToIntSlice(cfg["pivot_cols"])
	pivotUnit := true
	if b, ok := cfg["pivot_unit"].(bool); ok {
		pivotUnit = b
	}
	umin, umax := int64(defaultInt(cfg, "u_min", -3)), int64(defaultInt(cfg, "u_max", 3))
	lmin, lmax := int64(defaultInt(cfg, "l_min", -2)), int64(defaultInt(cfg, "l_max", 2))
	entryMax := int64(defaultInt(cfg, "entry_max", 30))
	nullMax := int64(defaultInt(cfg, "null_max", 0))
	noParallel := cfg["no_parallel"] == true
	lFirstNonzero := cfg["l_first_nonzero"] == true

	// 先定秩再重试，避免过滤条件使低秩被系统性淘汰。
	r := int(ranks[rng.Intn(len(ranks))])
	if len(fixedPiv) > 0 {
		r = len(fixedPiv)
	}
	if r < 1 || r > m || r > n {
		return nil, errors.New("ch34_rank_r_lu: bad rank")
	}
	for attempt := 0; attempt < 5000; attempt++ {
		piv := make([]int, 0, r)
		if len(fixedPiv) > 0 {
			for _, p := range fixedPiv {
				piv = append(piv, int(p)-1)
			}
		} else {
			piv = append(piv, 0)
			rest := rng.Perm(n - 1)[:r-1]
			for _, p := range rest {
				piv = append(piv, p+1)
			}
			sort.Ints(piv)
		}
		U := NewMatrixInt(m, n)
		for i, p := range piv {
			if pivotUnit {
				U.A[i][p] = 1
			} else {
				U.A[i][p] = randNonzeroIn(rng, -3, 3)
			}
			for j := p + 1; j < n; j++ {
				U.A[i][j] = randIn(rng, umin, umax)
			}
		}
		L := NewMatrixInt(m, m)
		for i := 0; i < m; i++ {
			L.A[i][i] = 1
			for k := 0; k < i; k++ {
				L.A[i][k] = randIn(rng, lmin, lmax)
			}
			if lFirstNonzero && i > 0 && L.A[i][0] == 0 {
				L.A[i][0] = randNonzeroIn(rng, lmin, lmax)
			}
		}
		A := NewMatrixInt(m, n)
		ok := true
		for i := 0; i < m && ok; i++ {
			nz := false
			for j := 0; j < n; j++ {
				var s int64
				for k := 0; k <= i; k++ {
					s += L.A[i][k] * U.A[k][j]
				}
				if abs64(s) > entryMax {
					ok = false
				}
				if s != 0 {
					nz = true
				}
				A.A[i][j] = s
			}
			if !nz {
				ok = false // 不出现全零方程
			}
		}
		for j := 0; j < n && ok; j++ {
			nz := false
			for i := 0; i < m; i++ {
				if A.A[i][j] != 0 {
					nz = true
				}
			}
			if !nz {
				ok = false // 不出现零向量列
			}
		}
		if !ok || matrixRankRat(A) != r {
			continue
		}
		if noParallel && hasParallelLines(A) {
			continue
		}
		if nullMax > 0 && !nullBasisWithin(A, nullMax) {
			continue
		}
		if name, ok := cfg["echelon_var"].(string); ok && name != "" && inst != nil {
			inst.Vars[name] = U
		}
		return A, nil
	}
	return nil, errors.New("ch34_rank_r_lu: failed")
}

func hasParallelLines(A *MatrixInt) bool {
	par := func(x, y []int64) bool {
		for i := range x {
			for j := i + 1; j < len(x); j++ {
				if x[i]*y[j]-x[j]*y[i] != 0 {
					return false
				}
			}
		}
		return true
	}
	for i := 0; i < A.R; i++ {
		for k := i + 1; k < A.R; k++ {
			if par(A.A[i], A.A[k]) {
				return true
			}
		}
	}
	col := func(j int) []int64 {
		c := make([]int64, A.R)
		for i := range c {
			c[i] = A.A[i][j]
		}
		return c
	}
	for j := 0; j < A.C; j++ {
		for k := j + 1; k < A.C; k++ {
			if par(col(j), col(k)) {
				return true
			}
		}
	}
	return false
}

func nullBasisWithin(A *MatrixInt, max int64) bool {
	basis, err := NullspaceBasisRational(A)
	if err != nil {
		return false
	}
	lim := big.NewInt(max)
	for _, vec := range basis {
		for _, x := range vec {
			if !x.IsInt() || new(big.Int).Abs(x.Num()).Cmp(lim) > 0 {
				return false
			}
		}
	}
	return true
}

// genCh34DepCoinCols m×n：一半概率最后一列 = 前面各列的非零整系数组合（线性相关），否则列满秩。
// 配置：min、max（前 n-1 列元素范围，默认 [-5,5]），k_min、k_max（组合系数，默认 [-3,3]，不取 0），entry_max（默认 30）。
func genCh34DepCoinCols(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	m, n := v.Rows, v.Cols
	cfg := v.Generator
	min, max := int64(defaultInt(cfg, "min", -5)), int64(defaultInt(cfg, "max", 5))
	kmin, kmax := int64(defaultInt(cfg, "k_min", -3)), int64(defaultInt(cfg, "k_max", 3))
	entryMax := int64(defaultInt(cfg, "entry_max", 30))
	dep := rng.Intn(2) == 0
	for attempt := 0; attempt < 2000; attempt++ {
		M := NewMatrixInt(m, n)
		for i := 0; i < m; i++ {
			for j := 0; j < n-1; j++ {
				M.A[i][j] = randIn(rng, min, max)
			}
		}
		if matrixRankRat(subCols(M, n-1)) != n-1 {
			continue
		}
		if dep {
			ks := make([]int64, n-1)
			for j := range ks {
				ks[j] = randNonzeroIn(rng, kmin, kmax)
			}
			ok := true
			for i := 0; i < m; i++ {
				var s int64
				for j := 0; j < n-1; j++ {
					s += ks[j] * M.A[i][j]
				}
				if abs64(s) > entryMax {
					ok = false
				}
				M.A[i][n-1] = s
			}
			if !ok {
				continue
			}
		} else {
			for i := 0; i < m; i++ {
				M.A[i][n-1] = randIn(rng, -entryMax/2, entryMax/2)
			}
			if matrixRankRat(M) != n {
				continue
			}
		}
		return M, nil
	}
	return nil, errors.New("ch34_dep_coin_cols: failed")
}

func subCols(M *MatrixInt, k int) *MatrixInt {
	S := NewMatrixInt(M.R, k)
	for i := 0; i < M.R; i++ {
		copy(S.A[i], M.A[i][:k])
	}
	return S
}

// genCh34BlockLower3x3 3×3 组合系数矩阵 C（列为 β_j 关于 α 的系数）：第 1 行为 (c,0,0)，
// 右下 2×2 块行列式非零，故 |C| = c·|块|，与原题 C=[[2,0,0],[1,-2,5],[3,6,5]] 同构。
// 配置：c_max（|c| 上限，默认 3），min、max（其余元素，默认 [-6,6]），block_det_max（默认 50）。
func genCh34BlockLower3x3(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch34_block_lower_3x3: need 3×3")
	}
	cfg := v.Generator
	cmax := int64(defaultInt(cfg, "c_max", 3))
	min, max := int64(defaultInt(cfg, "min", -6)), int64(defaultInt(cfg, "max", 6))
	dmax := int64(defaultInt(cfg, "block_det_max", 50))
	for attempt := 0; attempt < 2000; attempt++ {
		C := NewMatrixInt(3, 3)
		C.A[0][0] = randNonzeroIn(rng, -cmax, cmax)
		for i := 1; i < 3; i++ {
			for j := 0; j < 3; j++ {
				C.A[i][j] = randIn(rng, min, max)
			}
		}
		d := C.A[1][1]*C.A[2][2] - C.A[1][2]*C.A[2][1]
		if d == 0 || abs64(d) > dmax {
			continue
		}
		// 每个 β_j 至少含两项，避免题面退化
		if C.A[1][1] == 0 || C.A[2][2] == 0 || (C.A[1][0] == 0 && C.A[2][0] == 0) {
			continue
		}
		return C, nil
	}
	return nil, errors.New("ch34_block_lower_3x3: failed")
}

// genCh34AbstractDep4x4 4×4 [E₃ | c; 0]：表示「α₁,α₂,α₃ 无关、α₄=c₁α₁+c₂α₂+c₃α₃」的抽象题在坐标下的系数矩阵，
// Ax=β 与系数方程组同解，供仿射判分。配置：min、max（c 范围，默认 [-9,9]，不取 0）。
func genCh34AbstractDep4x4(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows != 4 || v.Cols != 4 {
		return nil, errors.New("ch34_abstract_dep_4x4: need 4×4")
	}
	min, max := int64(defaultInt(v.Generator, "min", -9)), int64(defaultInt(v.Generator, "max", 9))
	A := NewMatrixInt(4, 4)
	for i := 0; i < 3; i++ {
		A.A[i][i] = 1
		A.A[i][3] = randNonzeroIn(rng, min, max)
	}
	return A, nil
}

func ch34MatrixArg(inst *Instance, name string) (*MatrixInt, error) {
	vv, ok := inst.Vars[strings.TrimSpace(name)]
	if !ok {
		vv, ok = inst.Derived[strings.TrimSpace(name)]
	}
	if !ok {
		return nil, fmt.Errorf("unknown variable %s", name)
	}
	M, ok := vv.(*MatrixInt)
	if !ok {
		return nil, fmt.Errorf("%s: expects matrix, got %T", name, vv)
	}
	return M, nil
}

// evalCh34NullComp ch34_nullcomp(A,k,i)：行最简形基础解系第 k 个向量的第 i 分量；k 超出零度时为 0（对应「多余空填 0」）。
func evalCh34NullComp(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 3 {
		return nil, errors.New("ch34_nullcomp expects (A,k,i)")
	}
	A, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	k, i := mustAtoi(strings.TrimSpace(args[1])), mustAtoi(strings.TrimSpace(args[2]))
	if i < 1 || i > A.C {
		return nil, errors.New("ch34_nullcomp: i out of range")
	}
	basis, err := NullspaceBasisRational(A)
	if err != nil {
		return nil, err
	}
	if k < 1 || k > len(basis) {
		return big.NewRat(0, 1), nil
	}
	return basis[k-1][i-1], nil
}

// formatLinearCombo 将系数渲染为 c₁s_1+c₂s_2+…（省略 0 项与系数 1）。
func formatLinearCombo(coefs []int64, sym string) string {
	var b strings.Builder
	for j, c := range coefs {
		if c == 0 {
			continue
		}
		term := fmt.Sprintf("%s_%d", sym, j+1)
		switch {
		case b.Len() == 0 && c == 1:
			b.WriteString(term)
		case b.Len() == 0 && c == -1:
			b.WriteString("-" + term)
		case b.Len() == 0:
			fmt.Fprintf(&b, "%d%s", c, term)
		case c == 1:
			b.WriteString("+" + term)
		case c == -1:
			b.WriteString("-" + term)
		case c > 0:
			fmt.Fprintf(&b, "+%d%s", c, term)
		default:
			fmt.Fprintf(&b, "%d%s", c, term)
		}
	}
	if b.Len() == 0 {
		return "0"
	}
	return b.String()
}

// evalCh34Combo ch34_combo(M,j,sym)：把 M 第 j 列（M 为向量时取其本身，j 忽略）渲染为 sym 的线性组合 LaTeX，如 3\alpha_1-6\alpha_2。
func evalCh34Combo(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 3 {
		return nil, errors.New("ch34_combo expects (M,j,sym)")
	}
	if vv, ok := inst.Vars[strings.TrimSpace(args[0])].(*VectorInt); ok {
		return formatLinearCombo(vv.V, strings.TrimSpace(args[2])), nil
	}
	M, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	j := mustAtoi(strings.TrimSpace(args[1]))
	if j < 1 || j > M.C {
		return nil, errors.New("ch34_combo: j out of range")
	}
	coefs := make([]int64, M.R)
	for i := 0; i < M.R; i++ {
		coefs[i] = M.A[i][j-1]
	}
	return formatLinearCombo(coefs, strings.TrimSpace(args[2])), nil
}

// evalCh34ColsTitle ch34_cols_title(M,sym)：渲染「sym_1=(…)^T, sym_2=(…)^T, …」（M 的各列）。
func evalCh34ColsTitle(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 2 {
		return nil, errors.New("ch34_cols_title expects (M,sym)")
	}
	M, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	sym := strings.TrimSpace(args[1])
	parts := make([]string, M.C)
	for j := 0; j < M.C; j++ {
		comps := make([]string, M.R)
		for i := 0; i < M.R; i++ {
			comps[i] = fmt.Sprintf("%d", M.A[i][j])
		}
		parts[j] = fmt.Sprintf("%s_%d=(%s)^T", sym, j+1, strings.Join(comps, ","))
	}
	return strings.Join(parts, ",\\;"), nil
}

// evalCh34RrefInt ch34_rref_int(A)：A 的行最简形（构造保证为整数；含分数时报错）。
func evalCh34RrefInt(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("ch34_rref_int expects (A)")
	}
	A, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	R, err := RrefRatSafe(A)
	if err != nil {
		return nil, err
	}
	out := NewMatrixInt(A.R, A.C)
	for i := range R {
		for j, x := range R[i] {
			if !x.IsInt() {
				return nil, errors.New("ch34_rref_int: non-integer rref")
			}
			out.A[i][j] = x.Num().Int64()
		}
	}
	return out, nil
}

// evalCh34FreeZero ch34_free_zero(A,x)：把 x 在 A 的非主元列（自由变量）位置置 0，
// 使特解 η 恰为「自由变量取 0」从行最简形读出的那一个。
func evalCh34FreeZero(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 2 {
		return nil, errors.New("ch34_free_zero expects (A,x)")
	}
	A, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	x, ok := inst.Vars[strings.TrimSpace(args[1])].(*VectorInt)
	if !ok || x.N != A.C {
		return nil, errors.New("ch34_free_zero: bad vector")
	}
	out := NewVectorInt(x.N)
	for _, p := range columnPivotsRat(A) { // 1-based
		out.V[p-1] = x.V[p-1]
	}
	return out, nil
}

// evalCh34GSCoef ch34_gs_coef(V,i,j)：Gram–Schmidt 中 α_i 在 β_j 上的投影系数 ⟨α_i,β_j⟩/⟨β_j,β_j⟩。
func evalCh34GSCoef(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 3 {
		return nil, errors.New("ch34_gs_coef expects (V,i,j)")
	}
	V, err := ch34MatrixArg(inst, args[0])
	if err != nil {
		return nil, err
	}
	i, j := mustAtoi(strings.TrimSpace(args[1])), mustAtoi(strings.TrimSpace(args[2]))
	if i < 1 || i > V.C || j < 1 || j > V.C {
		return nil, errors.New("ch34_gs_coef: index out of range")
	}
	betas, err := GramSchmidtColsOrthogRat(V)
	if err != nil {
		return nil, err
	}
	num, den := big.NewRat(0, 1), big.NewRat(0, 1)
	for r := 0; r < V.R; r++ {
		a := new(big.Rat).SetInt64(V.A[r][i-1])
		num.Add(num, new(big.Rat).Mul(a, betas[j-1][r]))
		den.Add(den, new(big.Rat).Mul(betas[j-1][r], betas[j-1][r]))
	}
	if den.Sign() == 0 {
		return nil, errors.New("ch34_gs_coef: zero vector")
	}
	return num.Quo(num, den), nil
}
